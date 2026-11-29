package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Shielded VM local certificates (2026-11-29, owner: a VM with a virtual
// TPM would not live migrate to HV-HOST02 because its UntrustedGuardian
// certificates were only on HV-HOST01). Hyper-V protects every virtual TPM
// with the encryption and signing certificates in the computer's "Shielded
// VM Local Certificates" store; a vTPM VM starts or arrives only where the
// certificates of the host that made it are, with their private keys. Read
// nodes lists them and the VMs with a virtual TPM; the svmcerts step copies
// each missing certificate between the plan's computers in both directions.

// hvBuildShieldedCert is one certificate of that store as read.
type hvBuildShieldedCert struct {
	Thumbprint    string `json:"thumbprint"`
	Subject       string `json:"subject"`
	HasPrivateKey bool   `json:"hasPrivateKey"`
	NotAfter      string `json:"notAfter"`
}

const hvBuildSVMStoreName = "Shielded VM Local Certificates"

var hvBuildThumbprintPattern = regexp.MustCompile(`^[0-9A-F]{40}$`)

// hvBuildCleanShieldedCerts keeps well-formed certificates, at most 64.
func hvBuildCleanShieldedCerts(list []hvBuildShieldedCert) []hvBuildShieldedCert {
	out := []hvBuildShieldedCert{}
	for _, cert := range list {
		cert.Thumbprint = strings.ToUpper(strings.TrimSpace(cert.Thumbprint))
		if !hvBuildThumbprintPattern.MatchString(cert.Thumbprint) {
			continue
		}
		cert.Subject = hvBuildCleanText(cert.Subject, 300)
		cert.NotAfter = hvBuildCleanText(cert.NotAfter, 20)
		out = append(out, cert)
		if len(out) == 64 {
			break
		}
	}
	return out
}

// hvBuildCleanNames keeps non-empty printable names, at most max.
func hvBuildCleanNames(list []string, max int) hvStrings {
	out := hvStrings{}
	for _, name := range list {
		if name = hvBuildCleanText(name, 200); name != "" {
			out = append(out, name)
		}
		if len(out) == max {
			break
		}
	}
	return out
}

func hvBuildCleanText(text string, max int) string {
	text = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, strings.TrimSpace(text))
	if len(text) > max {
		text = text[:max]
	}
	return text
}

// hvBuildSVMComputers are the computers that share the certificates: the
// existing cluster members, then every node that is not waiting, once
// each.
func hvBuildSVMComputers(plan hvBuildPlan) []string {
	active := hvBuildActive(plan)
	names, seen := []string{}, map[string]bool{}
	for _, name := range append(hvBuildMembers(plan), hvBuildNodeNames(active)...) {
		key := hvBuildShort(name)
		if strings.TrimSpace(name) == "" || seen[key] {
			continue
		}
		seen[key] = true
		names = append(names, strings.TrimSpace(name))
	}
	return names
}

// hvBuildSVMMissing says, from what Read nodes found, which computers lack
// a certificate another one has with its private key ("" when nothing is
// missing or nothing is known yet).
func hvBuildSVMMissing(have map[string][]hvBuildShieldedCert) string {
	owners := map[string]string{}
	computers := []string{}
	for computer, certs := range have {
		computers = append(computers, computer)
		for _, cert := range certs {
			if cert.HasPrivateKey && owners[cert.Thumbprint] == "" {
				owners[cert.Thumbprint] = computer
			}
		}
	}
	sort.Strings(computers)
	lines := []string{}
	for _, computer := range computers {
		count := 0
		for thumb := range owners {
			found := false
			for _, cert := range have[computer] {
				found = found || (cert.Thumbprint == thumb && cert.HasPrivateKey)
			}
			if !found {
				count++
			}
		}
		if count > 0 {
			lines = append(lines, fmt.Sprintf("%s lacks %d", computer, count))
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "Shielded VM local certificates differ: " + strings.Join(lines, ", ") + ". VMs with a virtual TPM cannot start or live migrate where their host's certificates are missing: run Copy Shielded VM local certificates."
}

// hvBuildSVMReadScript is the script block that reads one computer's
// certificates and vTPM VMs. It only reads.
const hvBuildSVMReadScript = `{
    $path = 'Cert:\LocalMachine\Shielded VM Local Certificates'
    $list = @()
    $store = [bool](Test-Path -LiteralPath $path)
    if ($store) { $list = @(Get-ChildItem -LiteralPath $path | ForEach-Object { @{ thumb = [string]$_.Thumbprint; subject = [string]$_.Subject; key = [bool]$_.HasPrivateKey; until = $_.NotAfter.ToString('yyyy-MM-dd') } }) }
    $vtpm = @()
    if (Get-Command -Module Hyper-V -Name Get-VMSecurity -ErrorAction SilentlyContinue) {
        $vtpm = @(Hyper-V\Get-VM -ErrorAction SilentlyContinue | Where-Object { $security = Hyper-V\Get-VMSecurity -VM $_ -ErrorAction SilentlyContinue; $security -and $security.TpmEnabled } | ForEach-Object { [string]$_.Name })
    }
    ConvertTo-Json -InputObject @{ store = $store; certs = $list; vtpm = $vtpm } -Depth 4 -Compress
}`

// hvBuildSVMCertScript copies every Shielded VM local certificate that one
// computer has with its private key to each computer of the plan that lacks
// it, in both directions. It runs on this computer with the signed-in
// account: the certificate is exported from the source into memory with a
// random one-time password, carried inside the encrypted WinRM sessions and
// imported on the target, where the store is created if missing and the
// private key is checked. No PFX file is written on any computer, so there
// is none to delete. A backup, when a folder is chosen, writes one PFX per
// certificate to this computer under the password the operator typed, and
// never replaces a file.
func hvBuildSVMCertScript(plan hvBuildPlan) string {
	list := []string{}
	for _, name := range hvBuildSVMComputers(plan) {
		list = append(list, vmPSQuote(name))
	}
	return fmt.Sprintf(`
Note ('Runs on this computer (' + $env:COMPUTERNAME + ') with your Windows account ' + [Security.Principal.WindowsIdentity]::GetCurrent().Name + '. Each certificate travels with a one-time password inside the encrypted WinRM sessions and is never written to a file on any computer.')
$svmComputers = @(%[1]s)
$svmBackup = %[2]s
$svmRead = %[3]s
function Copy-ShieldedCertificate { param($x)
    $pw = [Guid]::NewGuid().ToString('N') + [Guid]::NewGuid().ToString('N')
    $data = Invoke-Command -ComputerName $x.from -ArgumentList $x.thumb, $pw -ErrorAction Stop -ScriptBlock {
        param($thumb, $pw)
        $store = New-Object System.Security.Cryptography.X509Certificates.X509Store('Shielded VM Local Certificates', 'LocalMachine')
        $store.Open('ReadOnly, OpenExistingOnly')
        try {
            $cert = @($store.Certificates | Where-Object { $_.Thumbprint -eq $thumb }) | Select-Object -First 1
            if (-not $cert) { throw ('The certificate ' + $thumb + ' is no longer on ' + $env:COMPUTERNAME + '.') }
            if (-not $cert.HasPrivateKey) { throw ('The certificate ' + $thumb + ' has no private key on ' + $env:COMPUTERNAME + '.') }
            try { [Convert]::ToBase64String($cert.Export('Pfx', $pw)) } catch { throw ('Windows on ' + $env:COMPUTERNAME + ' does not allow the private key of ' + $thumb + ' to be exported: ' + $_.Exception.Message) }
        } finally { $store.Close() }
    }
    Invoke-Command -ComputerName $x.to -ArgumentList $x.thumb, ([string]$data), $pw -ErrorAction Stop -ScriptBlock {
        param($thumb, $data, $pw)
        $flags = [System.Security.Cryptography.X509Certificates.X509KeyStorageFlags]'MachineKeySet, PersistKeySet, Exportable'
        $collection = New-Object System.Security.Cryptography.X509Certificates.X509Certificate2Collection
        $collection.Import([Convert]::FromBase64String($data), $pw, $flags)
        $wanted = @($collection | Where-Object { $_.Thumbprint -eq $thumb })
        if ($wanted.Count -ne 1) { throw ('The copy of ' + $thumb + ' did not hold that certificate.') }
        # Opening the store for writing creates it when it is missing.
        $store = New-Object System.Security.Cryptography.X509Certificates.X509Store('Shielded VM Local Certificates', 'LocalMachine')
        $store.Open('ReadWrite')
        try { $store.Add($wanted[0]) } finally { $store.Close() }
        $check = New-Object System.Security.Cryptography.X509Certificates.X509Store('Shielded VM Local Certificates', 'LocalMachine')
        $check.Open('ReadOnly, OpenExistingOnly')
        try { $found = @($check.Certificates | Where-Object { $_.Thumbprint -eq $thumb }) } finally { $check.Close() }
        if ($found.Count -eq 0 -or -not $found[0].HasPrivateKey) { throw ('The certificate ' + $thumb + ' was added on ' + $env:COMPUTERNAME + ' but Windows does not show its private key.') }
    }
}
function Save-ShieldedCertificateBackup { param($x)
    if (-not $Secrets -or -not $Secrets.certKey) { throw 'Type the backup password first.' }
    if (Test-Path -LiteralPath $x.path) { throw ('The backup file ' + $x.path + ' already exists; it is never replaced.') }
    $data = Invoke-Command -ComputerName $x.from -ArgumentList $x.thumb, $Secrets.certKey -ErrorAction Stop -ScriptBlock {
        param($thumb, $pw)
        $store = New-Object System.Security.Cryptography.X509Certificates.X509Store('Shielded VM Local Certificates', 'LocalMachine')
        $store.Open('ReadOnly, OpenExistingOnly')
        try {
            $cert = @($store.Certificates | Where-Object { $_.Thumbprint -eq $thumb }) | Select-Object -First 1
            if (-not $cert -or -not $cert.HasPrivateKey) { throw ('The certificate ' + $thumb + ' with its private key is no longer on ' + $env:COMPUTERNAME + '.') }
            [Convert]::ToBase64String($cert.Export('Pfx', $pw))
        } finally { $store.Close() }
    }
    if (-not (Test-Path -LiteralPath $x.folder)) { New-Item -ItemType Directory -Path $x.folder | Out-Null }
    $stream = New-Object System.IO.FileStream($x.path, [System.IO.FileMode]::CreateNew, [System.IO.FileAccess]::Write)
    try { $bytes = [Convert]::FromBase64String([string]$data); $stream.Write($bytes, 0, $bytes.Length) } finally { $stream.Close() }
}
$svmSeen = @{}
foreach ($computer in $svmComputers) {
    try { $svmSeen[$computer] = ConvertFrom-Json -InputObject ([string](Invoke-Command -ComputerName $computer -ScriptBlock $svmRead -ErrorAction Stop | Select-Object -Last 1)) }
    catch { Block ('Could not read the Shielded VM local certificates of ' + $computer + ': ' + $_.Exception.Message) }
}
if ($blocks.Count -eq 0) {
    $owners = @{}
    foreach ($computer in $svmComputers) {
        $f = $svmSeen[$computer]
        $mine = @($f.certs | Where-Object { $_ -and $_.thumb })
        $vtpm = @($f.vtpm | Where-Object { $_ })
        Note ($computer + ': ' + $mine.Count + ' Shielded VM local certificate(s)' + $(if ($mine.Count) { ' (' + (($mine | ForEach-Object { $_.thumb + $(if ($_.key) { '' } else { ' without its private key' }) }) -join ', ') + ')' } else { '' }) + '; ' + $(if ($vtpm.Count) { 'VMs with a virtual TPM: ' + ($vtpm -join ', ') } else { 'no VM with a virtual TPM' }) + '.')
        foreach ($cert in $mine) { if ($cert.key -and -not $owners.ContainsKey([string]$cert.thumb)) { $owners[[string]$cert.thumb] = @{ from = $computer; subject = [string]$cert.subject; until = [string]$cert.until } } }
    }
    if ($owners.Count -eq 0) { Met 'No computer of this plan has Shielded VM local certificates yet, so there is nothing to copy. Hyper-V makes them when a VM first gets a virtual TPM: preview this step again then, before that VM moves to another node.' }
    $copies = 0
    foreach ($thumb in @($owners.Keys | Sort-Object)) {
        $o = $owners[$thumb]
        foreach ($computer in $svmComputers) {
            $has = @($svmSeen[$computer].certs | Where-Object { $_ -and $_.thumb -eq $thumb -and $_.key })
            if ($has.Count) { continue }
            $copies++
            $creates = $(if ($svmSeen[$computer].store) { '' } else { ', creating its Shielded VM Local Certificates store' })
            Plan-Change ('Copy ' + $o.subject + ' (' + $thumb + ', valid until ' + $o.until + ') with its private key from ' + $o.from + ' to ' + $computer + $creates) { param($x) Copy-ShieldedCertificate $x } @{ thumb = $thumb; from = $o.from; to = $computer }
        }
    }
    if ($owners.Count -gt 0 -and $copies -eq 0) { Met ('Every computer already has the same ' + $owners.Count + ' Shielded VM local certificate(s) with their private keys.') }
    if ($svmBackup -and $owners.Count -gt 0) {
        if (-not $Secrets -or -not $Secrets.certKey) { Block 'Type a password for the backup (it protects the backup files, stays in memory only and is never saved), or clear the backup folder.' }
        else {
            foreach ($thumb in @($owners.Keys | Sort-Object)) {
                $o = $owners[$thumb]
                $path = Join-Path $svmBackup ($o.from.Split('.')[0] + '-' + $thumb + '.pfx')
                if (Test-Path -LiteralPath $path) { Met ('The backup ' + $path + ' already exists.'); continue }
                Plan-Change ('Save a backup of ' + $thumb + ' from ' + $o.from + ' to ' + $path + ', protected by the password you typed') { param($x) Save-ShieldedCertificateBackup $x } @{ thumb = $thumb; from = $o.from; folder = $svmBackup; path = $path }
            }
        }
    }
}
`, strings.Join(list, ", "), vmPSQuote(plan.Cluster.CertBackup), hvBuildSVMReadScript)
}

// hvBuildSVMJoinWarning is added to the join and create step: it reads the
// certificates of every computer (read only) and notes, before the change,
// when they differ.
func hvBuildSVMJoinWarning(plan hvBuildPlan) string {
	list := []string{}
	for _, name := range hvBuildSVMComputers(plan) {
		list = append(list, vmPSQuote(name))
	}
	return fmt.Sprintf(`
# Shielded VM local certificates on every computer (read only).
$svmRead = %[2]s
$svmThumbs = @{}
$svmBy = @{}
foreach ($computer in @(%[1]s)) {
    try { $f = ConvertFrom-Json -InputObject ([string](Invoke-Command -ComputerName $computer -ScriptBlock $svmRead -ErrorAction Stop | Select-Object -Last 1)) } catch { continue }
    $svmBy[$computer] = @($f.certs | Where-Object { $_ -and $_.key } | ForEach-Object { [string]$_.thumb })
    foreach ($t in $svmBy[$computer]) { $svmThumbs[$t] = $true }
}
$svmLack = @($svmBy.Keys | Sort-Object | Where-Object { $have = $svmBy[$_]; @($svmThumbs.Keys | Where-Object { $have -notcontains $_ }).Count -gt 0 })
if ($svmLack.Count) { Note ('Warning: ' + ($svmLack -join ', ') + ' lack Shielded VM local certificates another node has. VMs with a virtual TPM cannot start or live migrate there until you run Copy Shielded VM local certificates.') }
`, strings.Join(list, ", "), hvBuildSVMReadScript)
}

// hvBuildKeys are the secrets a step may need, each passed only to its own
// step: the cloud witness key and the certificate backup password.
type hvBuildKeys struct {
	cloud string
	cert  string
}
