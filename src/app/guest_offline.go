package main

// Fix up without an account (2026-12-01, owner: "rolle dit back for now
// since i can't log in", "i think it's got a local only admin account that I
// don't have"). The automatic fix-up reaches Windows in the new VM through
// PowerShell Direct, which needs an administrator account of that Windows.
// When nobody has one, the fix-up runs offline instead: the new Hyper-V VM is
// shut down through its shutdown integration service (never turned off), its
// Windows disk is mounted on the Hyper-V host, the guest engine, the fix-up
// plan and the recorded settings are written into
// %ProgramData%\Server Inventory and Migration Manager\Guest-Migration\Offline
// together with a one-time startup script of the VM's own local Group Policy
// (scripts.ini, so it runs as SYSTEM at the next start before anyone signs
// in), the disk is dismounted and the VM started. The startup script runs
// the engine's AutoFixup, puts the local Group Policy files back as they
// were, removes the engine and the scripts, and reports its result to the
// host through Hyper-V's data exchange (KVP), which the host reads.
//
// Nothing is installed: no service, no scheduled task, no program, no
// account and no password is created or changed. The host side only mounts
// a disk the application created; it refuses a disk whose signature clashes
// with a disk of the host (Windows would re-sign it) and a Windows volume it
// cannot read (BitLocker).

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	guestOfflinePrefix = "SIMM-OFFLINE "
	// guestOfflineKVPName is the data exchange item the startup script
	// writes in the guest (HKLM\SOFTWARE\Microsoft\Virtual Machine\Guest,
	// which the host reads as GuestExchangeItems; the Auto key belongs to the
	// integration services and a value written there never reached the host).
	guestOfflineKVPName = "SIMM-OfflineFixup"
	// guestOfflineFolder is where the files land inside the VM.
	guestOfflineFolder = `ProgramData\Server Inventory and Migration Manager\Guest-Migration\Offline`
	// guestOfflineKVPLimit keeps the guest's report within what data
	// exchange carries (2048 bytes of UTF-16 data).
	guestOfflineKVPLimit = 900
	// guestOfflineVia is how the fix-up board names the route.
	guestOfflineVia = "Offline from the Hyper-V host"
)

// guestOfflineInput is everything the host script writes into the VM.
type guestOfflineInput struct {
	VMID    string
	VMName  string
	Run     string // one-time ID of this fix-up, matched in the report
	Engine  []byte // Migrate-VmGuest.ps1
	Plan    []byte // the AutoFixup plan (guestAutoFixPlanWith)
	Capture []byte // the recorded settings, used only when the VM has none
	// ShutdownMinutes is how long the guest has to shut down.
	ShutdownMinutes int
	Report          string // fmt pattern that prints one line
}

// guestOfflineStage is the host script's answer.
type guestOfflineStage struct {
	Found    bool   `json:"found"`
	State    string `json:"state"`
	Disk     string `json:"disk"`
	Volume   string `json:"volume"`
	Windows  string `json:"windows"`
	Started  bool   `json:"started"`
	Error    string `json:"error"`
	Step     string `json:"step"`
	Replaced bool   `json:"replaced"`
	// NoWindows is true when Windows in the VM was not running (no
	// heartbeat), so nothing was changed.
	NoWindows bool `json:"noWindows"`
	// RepairLog is the end of Windows Startup Repair's SrtTrail.txt read
	// from the VM's disk, and RepairAt when it was last written.
	RepairLog string `json:"repairLog"`
	RepairAt  string `json:"repairAt"`
}

// guestOfflineRepairCause picks Startup Repair's own words for why Windows
// did not start out of SrtTrail.txt: the lines after its last "Root cause
// found" heading. It returns "" when the log names none.
func guestOfflineRepairCause(log string) string {
	log = strings.ReplaceAll(log, "\r", "")
	i := strings.LastIndex(strings.ToLower(log), "root cause found:")
	if i < 0 {
		return ""
	}
	var parts []string
	for _, line := range strings.Split(log[i:], "\n")[1:] {
		line = strings.TrimSpace(line)
		if line == "" || strings.Trim(line, "-") == "" {
			if len(parts) > 0 {
				break
			}
			continue
		}
		if strings.HasSuffix(line, ":") && len(parts) > 0 {
			break
		}
		parts = append(parts, line)
		if len(parts) == 3 {
			break
		}
	}
	return strings.Join(parts, " ")
}

// guestOfflinePoll is what the host reads from the VM's data exchange.
type guestOfflinePoll struct {
	Found  bool   `json:"found"`
	State  string `json:"state"`
	Value  string `json:"value"`
	KVP    bool   `json:"kvp"`
	Error  string `json:"error"`
	Uptime int64  `json:"uptime"`
}

// guestOfflineCompact is the guest's report, short enough for data exchange.
type guestOfflineCompact struct {
	Run        string     `json:"run"`
	OK         bool       `json:"ok"`
	Error      string     `json:"error,omitempty"`
	NetworkOK  bool       `json:"net"`
	Restarting bool       `json:"restart"`
	Computer   string     `json:"computer,omitempty"`
	Steps      [][]string `json:"steps,omitempty"` // step, status, message
	Cleaned    bool       `json:"cleaned"`
	// Running marks the early report the guest sends as soon as the startup
	// script starts, so the host can tell "started" from "never ran".
	Running bool `json:"running,omitempty"`
}

// guestOfflineStarted says whether the value is this run's early report:
// the fix-up has started inside Windows and has not finished yet.
func guestOfflineStarted(value, run string) bool {
	var compact guestOfflineCompact
	if strings.TrimSpace(value) == "" || json.Unmarshal([]byte(value), &compact) != nil {
		return false
	}
	return compact.Run == run && compact.Running
}

func guestOfflineNewRun() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// guestOfflineCheck refuses input the scripts could not use safely.
func guestOfflineCheck(in guestOfflineInput) error {
	switch {
	case !vmHyperVIDPattern.MatchString(in.VMID):
		return errors.New("the new VM's Hyper-V ID is not known")
	case strings.TrimSpace(in.VMName) == "":
		return errors.New("the new VM's name is not known")
	case len(in.Run) != 16:
		return errors.New("the fix-up has no run ID")
	case len(in.Engine) == 0:
		return errors.New("the guest engine is missing")
	case len(in.Plan) == 0 || !json.Valid(in.Plan):
		return errors.New("the fix-up plan could not be made")
	case len(in.Capture) > 0 && !json.Valid(bytes.TrimPrefix(in.Capture, []byte("\xef\xbb\xbf"))):
		return errors.New("the recorded settings could not be read")
	}
	return nil
}

func guestOfflineB64(data []byte) string {
	return vmPSQuote(base64.StdEncoding.EncodeToString(data))
}

// guestOfflineRunnerScript is the PowerShell the VM runs once at its next
// start, as SYSTEM, from its local Group Policy.
func guestOfflineRunnerScript(run string) string {
	return `# Server Inventory and Migration Manager: one-time fix-up after a move.
# Runs once at start from the local Group Policy, then puts that policy back
# as it was and removes itself. It changes no account and no password.
$ErrorActionPreference = 'Stop'
$run = ` + vmPSQuote(run) + `
$offline = Join-Path $env:ProgramData 'Server Inventory and Migration Manager\Guest-Migration\Offline'
$work = Split-Path -Parent $offline
$report = @{ run = $run; ok = $false; net = $false; restart = $false; computer = [string]$env:COMPUTERNAME; steps = @(); cleaned = $false }
function Send-Report {
    $text = ''
    for ($keep = 400; $keep -ge 40; $keep = [int]($keep / 2)) {
        $copy = @{}; foreach ($k in $report.Keys) { $copy[$k] = $report[$k] }
        $copy.steps = @($report.steps | ForEach-Object { , @([string]$_[0], [string]$_[1], $(if (([string]$_[2]).Length -gt $keep) { ([string]$_[2]).Substring(0, $keep) + '...' } else { [string]$_[2] })) })
        if ($copy.error -and ([string]$copy.error).Length -gt $keep) { $copy.error = ([string]$copy.error).Substring(0, $keep) + '...' }
        $text = $copy | ConvertTo-Json -Compress -Depth 5
        if ($text.Length -le ` + fmt.Sprint(guestOfflineKVPLimit) + `) { break }
    }
    try {
        $key = 'HKLM:\SOFTWARE\Microsoft\Virtual Machine\Guest'
        if (-not (Test-Path -LiteralPath $key)) { New-Item -Path $key -Force | Out-Null }
        New-ItemProperty -LiteralPath $key -Name '` + guestOfflineKVPName + `' -Value $text -PropertyType String -Force | Out-Null
    } catch { }
    try { [IO.File]::WriteAllText((Join-Path $work ('Offline-Fixup-' + $run + '.json')), $text) } catch { }
}
function Restore-Policy {
    $gp = Join-Path $env:SystemRoot 'System32\GroupPolicy'
    $saved = Join-Path $offline 'Policy'
    foreach ($name in @('Machine\Scripts\scripts.ini', 'gpt.ini')) {
        $target = Join-Path $gp $name
        $copy = Join-Path $saved ($name.Replace('\', '_'))
        if (Test-Path -LiteralPath $copy) {
            $text = [IO.File]::ReadAllText($copy)
            if ($name -eq 'gpt.ini') {
                # Keep the version moving forward so Windows reads the policy again.
                $now = 0
                try { if ((Get-Content -LiteralPath $target -Raw) -match '(?im)^\s*Version\s*=\s*(\d+)') { $now = [int64]$Matches[1] } } catch { }
                if ($text -match '(?im)^\s*Version\s*=\s*(\d+)') { $text = [regex]::Replace($text, '(?im)^(\s*Version\s*=\s*)\d+', ('${1}' + ($now + 1))) }
            }
            [IO.File]::WriteAllText($target, $text, [Text.Encoding]::Unicode)
        } elseif (Test-Path -LiteralPath $target) {
            if ($name -eq 'gpt.ini') {
                $text = [IO.File]::ReadAllText($target)
                $text = [regex]::Replace($text, '(?im)^\s*gPCMachineExtensionNames\s*=.*\r?\n?', '')
                [IO.File]::WriteAllText($target, $text, [Text.Encoding]::Unicode)
            } else { Remove-Item -LiteralPath $target -Force }
        }
    }
}
try {
    $done = Join-Path $offline ('done-' + $run)
    if (-not (Test-Path -LiteralPath $done)) {
        [IO.File]::WriteAllText($done, (Get-Date).ToString('o'))
        # Tell the host at once that the fix-up has started.
        $report.running = $true; Send-Report; $report.Remove('running')
        $capture = Join-Path $offline 'Guest-Capture.json'
        if ((Test-Path -LiteralPath $capture) -and -not (Test-Path -LiteralPath (Join-Path $work 'Guest-Capture.json'))) { Copy-Item -LiteralPath $capture -Destination (Join-Path $work 'Guest-Capture.json') }
        # The new virtual network adapters appear a little after start.
        $plan = (Get-Content -LiteralPath (Join-Path $offline 'Plan.json') -Raw) | ConvertFrom-Json
        $macs = @($plan.adapters | ForEach-Object { ([string]$_.mac).Replace('-', '').Replace(':', '').ToUpper() } | Where-Object { $_ })
        for ($i = 0; $i -lt 36; $i++) {
            $seen = @(Get-NetAdapter -ErrorAction SilentlyContinue | ForEach-Object { ([string]$_.MacAddress).Replace('-', '').ToUpper() })
            if ($seen.Count -gt 0 -and @($macs | Where-Object { $seen -notcontains $_ }).Count -eq 0) { break }
            Start-Sleep -Seconds 5
        }
        $result = Join-Path $offline 'Result.json'
        & (Join-Path $offline 'Migrate-VmGuest.ps1') -Mode AutoFixup -WorkPath $work -ResultPath $result -PlanPath (Join-Path $offline 'Plan.json') -ExportPath $offline -Embedded | Out-Null
        $answer = (Get-Content -LiteralPath $result -Raw) | ConvertFrom-Json
        if ($answer.ok) {
            $report.ok = $true
            $report.net = [bool]$answer.result.NetworkOk
            $report.restart = [bool]$answer.result.Restarting
            $report.steps = @($answer.result.Steps | ForEach-Object { , @([string]$_.Step, [string]$_.Status, [string]$_.Message) })
        } else { $report.error = [string]$answer.error }
    } else { $report.error = 'The one-time fix-up had already run at an earlier start.' }
} catch { $report.error = $_.Exception.Message }
try {
    Restore-Policy
    foreach ($file in @('Migrate-VmGuest.ps1', 'Run-OfflineFixup.cmd', 'Plan.json', 'Guest-Capture.json')) { Remove-Item -LiteralPath (Join-Path $offline $file) -Force -ErrorAction SilentlyContinue }
    $report.cleaned = $true
} catch { if (-not $report.error) { $report.error = 'The local Group Policy could not be put back: ' + $_.Exception.Message } }
Send-Report
Remove-Item -LiteralPath $MyInvocation.MyCommand.Path -Force -ErrorAction SilentlyContinue
`
}

// guestOfflineCmd starts the runner; Group Policy runs it as SYSTEM.
const guestOfflineCmd = "@echo off\r\n\"%SystemRoot%\\System32\\WindowsPowerShell\\v1.0\\powershell.exe\" -NoLogo -NoProfile -NonInteractive -ExecutionPolicy RemoteSigned -File \"%ProgramData%\\Server Inventory and Migration Manager\\Guest-Migration\\Offline\\Run-OfflineFixup.ps1\"\r\nexit /b 0\r\n"

// guestOfflineStageScript shuts the VM down through its shutdown integration
// service, mounts its Windows disk, writes the files and the one-time startup
// script, dismounts the disk (always) and starts the VM. It runs on the
// Hyper-V host that holds the VM.
func guestOfflineStageScript(in guestOfflineInput) string {
	minutes := in.ShutdownMinutes
	if minutes < 1 || minutes > 30 {
		minutes = 10
	}
	b := &strings.Builder{}
	fmt.Fprintf(b, "$ErrorActionPreference = 'Stop'\n$ofId = %s\n$ofName = %s\n$ofMinutes = %d\n", vmPSQuote(in.VMID), vmPSQuote(in.VMName), minutes)
	fmt.Fprintf(b, "$ofFiles = [ordered]@{ 'Migrate-VmGuest.ps1' = %s; 'Plan.json' = %s; 'Run-OfflineFixup.ps1' = %s; 'Run-OfflineFixup.cmd' = %s }\n",
		guestOfflineB64(in.Engine), guestOfflineB64(in.Plan), guestOfflineB64([]byte(guestOfflineRunnerScript(in.Run))), guestOfflineB64([]byte(guestOfflineCmd)))
	if len(in.Capture) > 0 {
		fmt.Fprintf(b, "$ofFiles['Guest-Capture.json'] = %s\n", guestOfflineB64(in.Capture))
	}
	b.WriteString(`$of = @{ found = $false; state = ''; disk = ''; volume = ''; windows = ''; started = $false; error = ''; step = 'find'; replaced = $false; noWindows = $false; repairLog = ''; repairAt = '' }
$mounted = @(); $paths = @()
function Merge-ExtensionNames([string]$value, [string]$pair) {
    $items = @([regex]::Matches($value, '\[[^\]]*\]') | ForEach-Object { $_.Value })
    if ($items -notcontains $pair) { $items += $pair }
    return (@($items | Sort-Object -Unique) -join '')
}
try {
    Import-Module Hyper-V -ErrorAction Stop
    $vm = Hyper-V\Get-VM -Id $ofId -ErrorAction SilentlyContinue
    if (-not $vm) { throw ('No VM with the ID the cutover recorded is on this host; nothing was changed.') }
    if ($vm.Name -ne $ofName) { throw ('The VM with that ID is now named ' + $vm.Name + ', not ' + $ofName + '; nothing was changed.') }
    $of.found = $true
    # The engine matches adapters by the MAC addresses Hyper-V gave them.
    $planObj = [Text.Encoding]::UTF8.GetString([Convert]::FromBase64String($ofFiles['Plan.json'])) | ConvertFrom-Json
    $hostAdapters = @(Hyper-V\Get-VMNetworkAdapter -VM $vm)
    foreach ($entry in @($planObj.adapters)) {
        $match = @($hostAdapters | Where-Object { [string]$_.Name -eq [string]$entry.hostAdapter }) | Select-Object -First 1
        if ($match -and ([string]$match.MacAddress -replace '0', '')) { $entry | Add-Member -NotePropertyName mac -NotePropertyValue ([string]$match.MacAddress) -Force }
    }
    $ofFiles['Plan.json'] = [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes(($planObj | ConvertTo-Json -Depth 10)))
    $of.step = 'shutdown'
    if ([string]$vm.State -ne 'Off') {
        if ([string]$vm.State -ne 'Running') { throw ($ofName + ' is ' + [string]$vm.State + '. Start it or turn it off first; nothing was changed.') }
        # Without a heartbeat, Windows is not running (often a startup repair
        # screen) and Stop-VM would ask whether to turn the VM off, which a
        # script cannot answer. The fix-up never turns a VM off. A VM just
        # started (the automatic fix-up runs right after a cutover starts it)
        # gets up to five minutes for Windows to answer first.
        $hbUntil = (Get-Date).AddMinutes(5)
        while ([string]$vm.Heartbeat -notmatch '^Ok' -and [string]$vm.State -eq 'Running' -and (Get-Date) -lt $hbUntil) {
            Start-Sleep -Seconds 5
            $vm = Hyper-V\Get-VM -Id $ofId -ErrorAction Stop
        }
        if ([string]$vm.Heartbeat -notmatch '^Ok') {
            $of.noWindows = $true
            throw ('Windows is not running in ' + $ofName + ': Hyper-V got no heartbeat from it for five minutes (' + [string]$vm.Heartbeat + '), so it is most likely stuck on a startup repair screen. A fix-up cannot help until Windows starts, and nothing was changed. Roll it back, or turn it off and run Fix up without an account again to read why Windows did not start.')
        }
        try { Hyper-V\Stop-VM -VM $vm -Confirm:$false -ErrorAction Stop }
        catch {
            if ($_.Exception.Message -match 'NonInteractive') { $of.noWindows = $true; throw ('Hyper-V could not shut ' + $ofName + ' down through Windows, so Windows is most likely not running (a startup repair screen). Nothing was changed. Roll it back, or turn it off and run Fix up without an account again.') }
            throw
        }
        $deadline = (Get-Date).AddMinutes($ofMinutes)
        while ((Get-Date) -lt $deadline -and [string](Hyper-V\Get-VM -Id $ofId).State -ne 'Off') { Start-Sleep -Seconds 5 }
        if ([string](Hyper-V\Get-VM -Id $ofId).State -ne 'Off') { throw ('Windows in ' + $ofName + ' did not shut down within ' + $ofMinutes + ' minutes; it was left running and nothing was changed.') }
    }
    $of.step = 'mount'
    $drives = @(Hyper-V\Get-VMHardDiskDrive -VM (Hyper-V\Get-VM -Id $ofId) | Sort-Object ControllerType, ControllerNumber, ControllerLocation)
    if ($drives.Count -eq 0) { throw ($ofName + ' has no virtual hard disk.') }
    $windowsRoot = ''
    foreach ($drive in $drives) {
        $path = [string]$drive.Path
        if (-not $path) { continue }
        $image = Hyper-V\Mount-VHD -Path $path -PassThru -ErrorAction Stop
        $mounted += $path
        $disk = $image | Get-Disk
        if ($disk.IsOffline) {
            if ([string]$disk.OfflineReason -match 'Signature|Collision|4') { throw ('The disk ' + $path + ' has the same signature as a disk of this host; Windows would change it and the VM would not start. Nothing was changed.') }
            Set-Disk -Number $disk.Number -IsOffline $false -ErrorAction Stop
        }
        if ($disk.IsReadOnly) { Set-Disk -Number $disk.Number -IsReadOnly $false -ErrorAction Stop }
        foreach ($part in @(Get-Partition -DiskNumber $disk.Number -ErrorAction SilentlyContinue)) {
            if ($part.Size -lt 2GB) { continue }
            $folder = Join-Path $env:TEMP ('SIMM-Offline-' + [guid]::NewGuid().ToString('N'))
            New-Item -ItemType Directory -Path $folder -Force | Out-Null
            try { Add-PartitionAccessPath -DiskNumber $disk.Number -PartitionNumber $part.PartitionNumber -AccessPath ($folder + '\') -ErrorAction Stop } catch { Remove-Item -LiteralPath $folder -Force -ErrorAction SilentlyContinue; continue }
            $paths += ,@($disk.Number, $part.PartitionNumber, $folder)
            if (Test-Path -LiteralPath (Join-Path $folder 'Windows\System32\config\SYSTEM')) {
                $windowsRoot = $folder; $of.disk = $path; $of.volume = [string]$part.PartitionNumber
                # Windows Startup Repair writes why Windows did not start here; it is only read.
                $srt = Join-Path $folder 'Windows\System32\LogFiles\Srt\SrtTrail.txt'
                if (Test-Path -LiteralPath $srt) {
                    try {
                        $item = Get-Item -LiteralPath $srt
                        $text = [IO.File]::ReadAllText($srt)
                        if ($text.Length -gt 6000) { $text = $text.Substring($text.Length - 6000) }
                        $of.repairLog = $text; $of.repairAt = $item.LastWriteTimeUtc.ToString('o')
                    } catch { }
                }
                break
            }
        }
        if ($windowsRoot) { break }
    }
    if (-not $windowsRoot) { throw ('No Windows folder was found on the disks of ' + $ofName + '. A volume protected by BitLocker cannot be read from the host. Nothing was changed.') }
    $of.windows = $windowsRoot
    $of.step = 'write'
    $target = Join-Path $windowsRoot '` + guestOfflineFolder + `'
    $saved = Join-Path $target 'Policy'
    if (Test-Path -LiteralPath (Join-Path $target 'Run-OfflineFixup.ps1')) { $of.replaced = $true }
    New-Item -ItemType Directory -Path $saved -Force | Out-Null
    foreach ($name in $ofFiles.Keys) { [IO.File]::WriteAllBytes((Join-Path $target $name), [Convert]::FromBase64String($ofFiles[$name])) }
    $gp = Join-Path $windowsRoot 'Windows\System32\GroupPolicy'
    $scripts = Join-Path $gp 'Machine\Scripts'
    New-Item -ItemType Directory -Path (Join-Path $scripts 'Startup') -Force | Out-Null
    $ini = Join-Path $scripts 'scripts.ini'
    $gpt = Join-Path $gp 'gpt.ini'
    # The originals are kept once, so a second offline fix-up still puts
    # back the policy as it was before the first.
    foreach ($pair in @(@($ini, 'Machine_Scripts_scripts.ini'), @($gpt, 'gpt.ini'))) {
        $copy = Join-Path $saved $pair[1]
        if ((Test-Path -LiteralPath $pair[0]) -and -not (Test-Path -LiteralPath $copy) -and -not $of.replaced) { Copy-Item -LiteralPath $pair[0] -Destination $copy -Force }
    }
    $command = '%ProgramData%\Server Inventory and Migration Manager\Guest-Migration\Offline\Run-OfflineFixup.cmd'
    $lines = @()
    if (Test-Path -LiteralPath $ini) { $lines = @([IO.File]::ReadAllLines($ini)) }
    if (-not (@($lines) -match 'Run-OfflineFixup\.cmd')) {
        $out = New-Object System.Collections.ArrayList
        $section = ''; $index = 0; $added = $false
        foreach ($line in $lines) {
            if ($line -match '^\s*\[(.+)\]\s*$') {
                if ($section -eq 'Startup' -and -not $added) { [void]$out.Add($index.ToString() + 'CmdLine=' + $command); [void]$out.Add($index.ToString() + 'Parameters='); $added = $true }
                $section = $Matches[1]
            } elseif ($section -eq 'Startup' -and $line -match '^\s*(\d+)CmdLine') { $index = [Math]::Max($index, [int]$Matches[1] + 1) }
            [void]$out.Add($line)
        }
        if ($section -eq 'Startup' -and -not $added) { [void]$out.Add($index.ToString() + 'CmdLine=' + $command); [void]$out.Add($index.ToString() + 'Parameters='); $added = $true }
        if (-not $added) { [void]$out.Add('[Startup]'); [void]$out.Add('0CmdLine=' + $command); [void]$out.Add('0Parameters=') }
        [IO.File]::WriteAllLines($ini, [string[]]$out.ToArray(), [Text.Encoding]::Unicode)
    }
    $text = "[General]` + "`r`n" + `"
    if (Test-Path -LiteralPath $gpt) { $text = [IO.File]::ReadAllText($gpt) }
    $version = 0
    if ($text -match '(?im)^\s*Version\s*=\s*(\d+)') { $version = [int64]$Matches[1] }
    $user = [int64][Math]::Floor($version / 65536); $machine = $version % 65536
    $next = $user * 65536 + (($machine + 1) % 65536)
    if ($text -match '(?im)^\s*Version\s*=') { $text = [regex]::Replace($text, '(?im)^(\s*Version\s*=\s*)\d+', ('${1}' + $next)) } else { $text = $text.TrimEnd() + "` + "`r`n" + `Version=" + $next + "` + "`r`n" + `" }
    $pair = '[{42B5FAAE-6536-11D2-AE5A-0000F87571E3}{40B6664F-4972-11D1-A7CA-0000F87571E3}]'
    if ($text -match '(?im)^\s*gPCMachineExtensionNames\s*=\s*(.*)$') {
        $merged = Merge-ExtensionNames $Matches[1].Trim() $pair
        $text = [regex]::Replace($text, '(?im)^(\s*gPCMachineExtensionNames\s*=\s*).*$', ('${1}' + $merged.Replace('$', '$$')))
    } else { $text = $text.TrimEnd() + "` + "`r`n" + `gPCMachineExtensionNames=" + $pair + "` + "`r`n" + `" }
    [IO.File]::WriteAllText($gpt, $text, [Text.Encoding]::Unicode)
} catch { $of.error = $_.Exception.Message }
finally {
    foreach ($p in $paths) { try { Remove-PartitionAccessPath -DiskNumber $p[0] -PartitionNumber $p[1] -AccessPath ($p[2] + '\') -ErrorAction Stop } catch { }; Remove-Item -LiteralPath $p[2] -Force -ErrorAction SilentlyContinue }
    foreach ($path in $mounted) { try { Hyper-V\Dismount-VHD -Path $path -ErrorAction Stop } catch { if (-not $of.error) { $of.error = 'The disk ' + $path + ' could not be dismounted: ' + $_.Exception.Message } } }
}
if (-not $of.error) {
    try { $of.step = 'start'; Hyper-V\Start-VM -VM (Hyper-V\Get-VM -Id $ofId) -ErrorAction Stop; $of.started = $true } catch { $of.error = 'The fix-up was written into ' + $ofName + ', but it did not start: ' + $_.Exception.Message + '. Start it and the fix-up runs.' }
}
try { $of.state = [string](Hyper-V\Get-VM -Id $ofId).State } catch { }
`)
	fmt.Fprintf(b, in.Report+"\n", "'"+guestOfflinePrefix+"' + ($of | ConvertTo-Json -Compress)")
	return b.String()
}

// guestOfflinePollScript reads the VM's state and the data exchange item
// the startup script writes. It only reads.
func guestOfflinePollScript(id, name, report string) string {
	b := &strings.Builder{}
	fmt.Fprintf(b, "$ErrorActionPreference = 'Stop'\n$ofId = %s\n$ofName = %s\n", vmPSQuote(id), vmPSQuote(name))
	b.WriteString(`$of = @{ found = $false; state = ''; value = ''; kvp = $false; error = ''; uptime = 0 }
try {
    Import-Module Hyper-V -ErrorAction Stop
    $vm = Hyper-V\Get-VM -Id $ofId -ErrorAction SilentlyContinue
    if ($vm -and $vm.Name -eq $ofName) {
        $of.found = $true; $of.state = [string]$vm.State; $of.uptime = [int64]$vm.Uptime.TotalSeconds
        $kvp = Get-CimInstance -Namespace root\virtualization\v2 -ClassName Msvm_KvpExchangeComponent -Filter ("SystemName='" + $ofId.ToUpper() + "'") -ErrorAction SilentlyContinue
        if (-not $kvp) { $kvp = Get-CimInstance -Namespace root\virtualization\v2 -ClassName Msvm_KvpExchangeComponent -Filter ("SystemName='" + $ofId + "'") -ErrorAction SilentlyContinue }
        if ($kvp) {
            $of.kvp = $true
            # Guest-written values arrive as GuestExchangeItems. Builds before
            # 3.4.18 wrote to the Auto key, so the intrinsic items are read too.
            foreach ($item in @(@($kvp.GuestExchangeItems) + @($kvp.GuestIntrinsicExchangeItems) | Where-Object { $_ })) {
                $x = [xml]$item
                $n = ($x.INSTANCE.PROPERTY | Where-Object { $_.NAME -eq 'Name' }).VALUE
                if ($n -eq '` + guestOfflineKVPName + `') { $of.value = [string](($x.INSTANCE.PROPERTY | Where-Object { $_.NAME -eq 'Data' }).VALUE) }
            }
        }
    }
} catch { $of.error = $_.Exception.Message }
`)
	fmt.Fprintf(b, report+"\n", "'"+guestOfflinePrefix+"' + ($of | ConvertTo-Json -Compress)")
	return b.String()
}

func guestOfflineParse(lines []string, into any) error {
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if strings.HasPrefix(line, guestOfflinePrefix) {
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, guestOfflinePrefix)), into); err != nil {
				return fmt.Errorf("the host's answer could not be read: %w", err)
			}
			return nil
		}
	}
	return errors.New("the host gave no answer")
}

// guestOfflineResult turns the guest's report into the fix-up board's state
// through the same rules as a fix-up over PowerShell Direct. ok is false
// while the value belongs to another run.
func guestOfflineResult(value, run string) (report *guestAutoFixReport, state, message string, ok bool) {
	if strings.TrimSpace(value) == "" || !utf8.ValidString(value) {
		return nil, "", "", false
	}
	var compact guestOfflineCompact
	if json.Unmarshal([]byte(value), &compact) != nil || compact.Run != run || compact.Running {
		return nil, "", "", false
	}
	if !compact.OK {
		why := compact.Error
		if why == "" {
			why = "the engine gave no result"
		}
		if !compact.Cleaned {
			why += ". The one-time startup script may still be in the VM's local Group Policy"
		}
		return nil, guestFixFailed, why, true
	}
	full := guestAutoFixReport{Computer: compact.Computer, Platform: "Hyper-V", NetworkOk: compact.NetworkOK, Restarting: compact.Restarting}
	for _, s := range compact.Steps {
		if len(s) == 3 {
			full.Steps = append(full.Steps, guestAutoFixStep{Step: s[0], Status: s[1], Message: s[2]})
		}
	}
	raw, _ := json.Marshal(full)
	parsed, state, err := guestAutoFixParse(raw)
	if err != nil {
		return nil, guestFixFailed, err.Error(), true
	}
	if !compact.Cleaned {
		parsed.Steps = append(parsed.Steps, guestAutoFixStep{Step: "Startup script", Status: "warning", Message: "The local Group Policy could not be put back as it was; check Machine\\Scripts\\scripts.ini in the VM."})
		if state == guestFixDone {
			state = guestFixWarning
		}
	}
	return parsed, state, "", true
}

// guestOfflineAccountRefused says whether a fix-up error means Windows in
// the VM refused the account (or none was held), the case the offline
// fix-up answers.
func guestOfflineAccountRefused(message string) bool {
	m := strings.ToLower(message)
	for _, s := range []string{"refused the account", "user name or password is incorrect", "logon failure", "access is denied", "no guest administrator account", "enter the guest administrator account", "credential"} {
		if strings.Contains(m, s) {
			return true
		}
	}
	return false
}
