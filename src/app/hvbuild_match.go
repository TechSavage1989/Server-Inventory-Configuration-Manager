package main

import (
	"fmt"
	"html"
	"regexp"
	"sort"
	"strings"
)

// Joining a cluster (2026-11-29, owner's second node): validation flagged the
// live migration network's MTU and the unused second LM port's DHCP and name,
// because the new node's adapters were left as Windows installed them, and a
// much older BIOS and a missing cumulative update only showed up as "the
// test reported warnings". This file makes the new node's adapters match the
// existing node's by default, compares the nodes' firmware, processors,
// update level and time zone before Validate and Join, and explains each
// validation finding in plain words.

// hvBuildAdapterSetting is one physical adapter of an existing node as Read
// existing found it.
type hvBuildAdapterSetting struct {
	Name    string `json:"name"`
	MAC     string `json:"mac,omitempty"`
	SpeedMb int    `json:"speedMb,omitempty"`
	// Jumbo is the adapter's *JumboPacket value (-1 when the driver has no
	// such setting), MTU the IPv4 interface's MTU (0 when not read).
	Jumbo int `json:"jumbo"`
	MTU   int `json:"mtu,omitempty"`
	// DHCP is true while the adapter's IPv4 interface uses DHCP; HasIP when
	// it holds an address (not 169.254).
	DHCP  bool `json:"dhcp"`
	HasIP bool `json:"hasIp"`
	// VLAN is the adapter's own VLAN ID setting (0 none).
	VLAN int `json:"vlan,omitempty"`
	// Switch is true for a member of a virtual switch, Gateway for the
	// adapter that holds the default route.
	Switch  bool `json:"switch,omitempty"`
	Gateway bool `json:"gateway,omitempty"`
}

// hvBuildCleanAdapterSettings keeps valid entries, at most 64.
func hvBuildCleanAdapterSettings(list []hvBuildAdapterSetting) []hvBuildAdapterSetting {
	out := []hvBuildAdapterSetting{}
	seen := map[string]bool{}
	for _, item := range list {
		key := strings.ToLower(item.Name)
		if !hvBuildAdapterPattern.MatchString(item.Name) || seen[key] || len(out) >= 64 {
			continue
		}
		seen[key] = true
		if item.Jumbo < -1 || item.Jumbo > 65535 {
			item.Jumbo = -1
		}
		if item.MTU < 0 || item.MTU > 65535 {
			item.MTU = 0
		}
		if item.VLAN < 0 || item.VLAN > 4094 {
			item.VLAN = 0
		}
		item.MAC = hvBuildMACKey(item.MAC)
		out = append(out, item)
	}
	return out
}

// hvBuildUnusedAdapters are the existing node's adapters that are named but
// carry nothing: not in a switch, no address, not the gateway, and not one
// of the roles already listed, so a new node's spare port can take the same
// name (a second live migration port kept for later, for example).
func hvBuildUnusedAdapters(settings []hvBuildAdapterSetting, listed []hvBuildExistingAdapter) []hvBuildExistingAdapter {
	known := map[string]bool{}
	for _, adapter := range listed {
		known[strings.ToLower(adapter.Name)] = true
	}
	out := []hvBuildExistingAdapter{}
	for _, item := range settings {
		if item.Switch || item.HasIP || item.Gateway || known[strings.ToLower(item.Name)] {
			continue
		}
		out = append(out, hvBuildExistingAdapter{Name: item.Name, Role: "unused", SpeedMb: item.SpeedMb})
	}
	return out
}

// hvBuildMatchTargets lists, for a node, the existing node's adapter
// settings whose name this node's adapter has or will have after the
// rename, with the adapter's name and MAC address for Resolve-AdapterName.
func hvBuildMatchTargets(plan hvBuildPlan, node hvBuildNode) []hvBuildAdapterSetting {
	if plan.Existing == nil || plan.SkipAdapterMatch {
		return nil
	}
	out := []hvBuildAdapterSetting{}
	for _, item := range plan.Existing.AdapterSettings {
		target := item
		target.MAC = ""
		for _, entry := range node.AdapterNames {
			if strings.EqualFold(entry.Name, item.Name) {
				target.MAC = entry.MAC
			}
		}
		out = append(out, target)
	}
	return out
}

// hvBuildMatchAdaptersScript makes the node's adapters that share a name
// with one of the existing node's match its jumbo frame setting, its VLAN
// ID and (for a spare port with no address) DHCP off. An adapter that is
// not there, holds this node's default route, or has no such setting is
// left alone with a note. Nothing is removed.
func hvBuildMatchAdaptersScript(plan hvBuildPlan, node hvBuildNode) string {
	targets := hvBuildMatchTargets(plan, node)
	if len(targets) == 0 {
		return ""
	}
	from := "the existing node"
	if plan.Existing.ReadFrom != "" {
		from = plan.Existing.ReadFrom
	}
	items := []string{}
	for _, item := range targets {
		items = append(items, fmt.Sprintf("@{ name = %s; mac = %s; jumbo = %d; dhcp = %s; hasIp = %s; vlan = %d; mtu = %d }",
			vmPSQuote(item.Name), vmPSQuote(item.MAC), item.Jumbo, psBool(item.DHCP), psBool(item.HasIP), item.VLAN, item.MTU))
	}
	return fmt.Sprintf(`
# Adapter settings of %[2]s, matched by adapter name (after the rename).
$matchFrom = %[2]s
$plannedAddress = @(%[3]s)
foreach ($m in @(%[1]s)) {
    $adapterName = Resolve-AdapterName $m.name $m.mac
    $adapter = Get-NetAdapter -Name $adapterName -Physical -ErrorAction SilentlyContinue
    if (-not $adapter) { continue }
    $routed = [bool](Get-NetRoute -InterfaceIndex $adapter.ifIndex -DestinationPrefix '0.0.0.0/0' -ErrorAction SilentlyContinue)
    if ($m.jumbo -ge 0) {
        $value = Get-JumboValue $adapterName
        if ($value -lt 0) { Note ($m.name + ' has no jumbo frame setting, so it cannot match ' + $matchFrom + ' (' + $m.jumbo + ').') }
        elseif ($value -ne $m.jumbo) {
            $text = 'Set jumbo frames on ' + $m.name + ' to ' + $m.jumbo + ' like ' + $matchFrom + ' (now ' + $value + ')'
            if ($routed) { $text += '; the adapter resets its link for a few seconds' }
            Plan-Change $text { param($x) Set-NetAdapterAdvancedProperty -Name (Resolve-AdapterName $x.name $x.mac) -RegistryKeyword '*JumboPacket' -RegistryValue ([string]$x.jumbo) } $m
        }
    }
    if ($routed) { Note ($m.name + ' holds this node''s default route, so its DHCP and VLAN settings are left as they are.'); continue }
    $vlanProperty = Get-NetAdapterAdvancedProperty -Name $adapterName -RegistryKeyword 'VlanID' -ErrorAction SilentlyContinue
    if ($vlanProperty -and [int]([string]$vlanProperty.RegistryValue) -ne $m.vlan) {
        Plan-Change ('Set the VLAN ID of ' + $m.name + ' to ' + $m.vlan + ' like ' + $matchFrom + ' (now ' + [string]$vlanProperty.RegistryValue + ')') { param($x) Set-NetAdapterAdvancedProperty -Name (Resolve-AdapterName $x.name $x.mac) -RegistryKeyword 'VlanID' -RegistryValue ([string]$x.vlan) } $m
    } elseif (-not $vlanProperty -and $m.vlan -gt 0) { Note ($m.name + ' has no VLAN ID setting; ' + $matchFrom + ' tags it with VLAN ' + $m.vlan + '. Set it on the switch port instead.') }
    if (-not $m.dhcp -and -not $m.hasIp -and $plannedAddress -notcontains $m.name.ToLower()) {
        $ipInterface = Get-NetIPInterface -InterfaceIndex $adapter.ifIndex -AddressFamily IPv4 -ErrorAction SilentlyContinue
        if ($ipInterface -and [string]$ipInterface.Dhcp -eq 'Enabled') {
            Plan-Change ('Turn off DHCP on ' + $m.name + ' like ' + $matchFrom + ' (a spare port with no address there)') { param($x) $a = Get-NetAdapter -Name (Resolve-AdapterName $x.name $x.mac) -Physical; Set-NetIPInterface -InterfaceIndex $a.ifIndex -AddressFamily IPv4 -Dhcp Disabled } $m
        }
    }
}
`, strings.Join(items, ", "), vmPSQuote(from), hvBuildPlannedAddressNames(plan, node))
}

// hvBuildPlannedAddressNames lists (lower case, PowerShell) the adapters
// the plan gives an address: physical host adapters and iSCSI adapters.
// Set-StaticAddress turns DHCP off on those itself.
func hvBuildPlannedAddressNames(plan hvBuildPlan, node hvBuildNode) string {
	names := []string{}
	add := func(name string) {
		if name == "" {
			return
		}
		wanted, _ := hvBuildAdapterRef(node, name)
		names = append(names, vmPSQuote(strings.ToLower(wanted)))
	}
	for _, nic := range plan.HostNICs {
		if nic.Switch == "" {
			add(node.HostAdapters[nic.Name])
		}
	}
	for _, item := range node.Storage {
		add(item.Adapter)
	}
	return strings.Join(names, ", ")
}

// hvBuildCompareComputers are the computers the compare step reads: the
// existing cluster members first (one of them is the reference), then the
// plan's ready nodes.
func hvBuildCompareComputers(plan hvBuildPlan) []string {
	out := []string{}
	seen := map[string]bool{}
	add := func(name string) {
		key := hvBuildShort(name)
		if name == "" || seen[key] {
			return
		}
		seen[key] = true
		out = append(out, name)
	}
	for _, member := range hvBuildMembers(plan) {
		add(member)
	}
	for _, node := range hvBuildActive(plan).Nodes {
		add(node.Name)
	}
	return out
}

// hvBuildCompareScript reads each computer's BIOS, processors, Windows build
// and latest update, and time zone over CIM (WinRM) and reports every
// difference from the first computer with what to do. It changes nothing.
func hvBuildCompareScript(plan hvBuildPlan) string {
	computers := hvBuildCompareComputers(plan)
	list := []string{}
	for _, name := range computers {
		list = append(list, vmPSQuote(name))
	}
	return fmt.Sprintf(`
Note ('Runs on this computer (' + $env:COMPUTERNAME + ') with your Windows account ' + [Security.Principal.WindowsIdentity]::GetCurrent().Name + ' and only reads.')
$computers = @(%s)
$facts = New-Object System.Collections.ArrayList
foreach ($computer in $computers) {
    $cim = $null
    try {
        $cim = New-CimSession -ComputerName $computer -ErrorAction Stop
        $bios = Get-CimInstance -CimSession $cim -ClassName Win32_BIOS -ErrorAction Stop | Select-Object -First 1
        $system = Get-CimInstance -CimSession $cim -ClassName Win32_ComputerSystem -ErrorAction Stop
        $cpus = @(Get-CimInstance -CimSession $cim -ClassName Win32_Processor -ErrorAction Stop)
        $os = Get-CimInstance -CimSession $cim -ClassName Win32_OperatingSystem -ErrorAction Stop
        $zone = Get-CimInstance -CimSession $cim -ClassName Win32_TimeZone -ErrorAction Stop
        $ubr = 0
        try { $r = Invoke-CimMethod -CimSession $cim -ClassName StdRegProv -MethodName GetDWORDValue -Arguments @{ hDefKey = [uint32]2147483650; sSubKeyName = 'SOFTWARE\Microsoft\Windows NT\CurrentVersion'; sValueName = 'UBR' } -ErrorAction Stop; if ($r.ReturnValue -eq 0) { $ubr = [int]$r.uValue } } catch { }
        $kb = ''
        try {
            $fixes = @(Get-CimInstance -CimSession $cim -ClassName Win32_QuickFixEngineering -ErrorAction Stop | Where-Object { [string]$_.Description -match 'Update' })
            $latest = $fixes | Sort-Object -Property @{ Expression = { try { [datetime]$_.InstalledOn } catch { [datetime]::MinValue } } } | Select-Object -Last 1
            if ($latest) { $kb = [string]$latest.HotFixID }
        } catch { }
        $cpu = $cpus | Select-Object -First 1
        [void]$facts.Add(@{
            computer = $computer; ok = $true
            bios = ([string]$bios.Manufacturer + ' ' + [string]$bios.SMBIOSBIOSVersion).Trim()
            model = ([string]$system.Manufacturer + ' ' + [string]$system.Model).Trim()
            cpu = ([string]$cpu.Name).Trim(); sockets = $cpus.Count; cores = [int](($cpus | Measure-Object -Property NumberOfCores -Sum).Sum)
            slat = [bool]$cpu.SecondLevelAddressTranslationExtensions; vtx = [bool]$cpu.VirtualizationFirmwareEnabled
            build = ([string]$os.BuildNumber + $(if ($ubr) { '.' + $ubr } else { '' })); kb = $kb
            zone = [string]$zone.Caption; bias = [int]$zone.Bias
        })
    } catch {
        [void]$facts.Add(@{ computer = $computer; ok = $false; error = $_.Exception.Message })
    } finally { if ($cim) { Remove-CimSession -CimSession $cim -ErrorAction SilentlyContinue } }
}
$readable = @($facts | Where-Object { $_.ok })
foreach ($f in $facts) {
    if (-not $f.ok) { Report ($f.computer + ' could not be read for the comparison: ' + $f.error + '. Check that WinRM answers from this computer, then preview again.'); continue }
    Note ($f.computer + ': ' + $f.model + ', BIOS ' + $f.bios + ', ' + $f.sockets + ' x ' + $f.cpu + ' (' + $f.cores + ' cores), Windows build ' + $f.build + $(if ($f.kb) { ' (latest update ' + $f.kb + ')' } else { '' }) + ', time zone ' + $f.zone)
}
if ($readable.Count -ge 2) {
    $ref = $readable[0]
    foreach ($f in @($readable | Select-Object -Skip 1)) {
        if ($f.bios -ne $ref.bios) { Report ('BIOS differs: ' + $f.computer + ' has ' + $f.bios + ', ' + $ref.computer + ' has ' + $ref.bios + '. An older BIOS can offer fewer processor virtualization features and lower what the whole cluster offers VMs. Update the firmware to the same version before joining.') }
        if ($f.cpu -ne $ref.cpu) { Report ('Processors differ: ' + $f.computer + ' has ' + $f.cpu + ', ' + $ref.computer + ' has ' + $ref.cpu + '. Live migration between different processors needs processor compatibility mode on each VM (set while the VM is off).') }
        if ($f.slat -ne $ref.slat -or $f.vtx -ne $ref.vtx) { Report ('Processor virtualization features differ on ' + $f.computer + ' (second level address translation ' + $f.slat + ', virtualization in firmware ' + $f.vtx + '; ' + $ref.computer + ': ' + $ref.slat + ', ' + $ref.vtx + '). Turn on virtualization in the BIOS and update it to match.') }
        if ($f.build -ne $ref.build -or ($f.kb -and $ref.kb -and $f.kb -ne $ref.kb)) { Report ('Update level differs: ' + $f.computer + ' is on build ' + $f.build + $(if ($f.kb) { ' (' + $f.kb + ')' } else { '' }) + ', ' + $ref.computer + ' on ' + $ref.build + $(if ($ref.kb) { ' (' + $ref.kb + ')' } else { '' }) + '. Install the same cumulative update on every node and restart before joining.') }
        if ($f.bias -ne $ref.bias -or $f.zone -ne $ref.zone) { Report ('Time zone differs: ' + $f.computer + ' is set to ' + $f.zone + ', ' + $ref.computer + ' to ' + $ref.zone + '. Set the same time zone on every node (Settings > Time & language, or tzutil /s) before joining.') }
    }
    if (@($readable | Select-Object -Skip 1 | Where-Object { $_.bios -ne $ref.bios -or $_.cpu -ne $ref.cpu -or $_.build -ne $ref.build -or $_.zone -ne $ref.zone }).Count -eq 0) { Note ('Every node matches ' + $ref.computer + ': BIOS, processors, update level and time zone.') }
}
`, strings.Join(list, ", "))
}

// hvBuildFinding is one validation report finding in plain words.
type hvBuildFinding struct {
	pattern *regexp.Regexp
	text    string
}

// hvBuildFindings explain the validation findings met so far; anything else
// is shown as the report words it, with a pointer to the report.
var hvBuildFindings = []hvBuildFinding{
	{regexp.MustCompile(`(?i)lower the processor|processor (virtualization )?(compatibility|capabilit)`), "Adding this node would lower the processor features the cluster offers VMs, usually because its BIOS or processor is older. Update its BIOS/firmware to the existing nodes' version (Compare with existing nodes shows both), then validate again. If the processors really differ, VMs need processor compatibility mode to live migrate."},
	{regexp.MustCompile(`(?i)software update|same updates|update level|missing.*update`), "The nodes do not have the same Windows updates. Install the same cumulative update on every node, restart, then validate again."},
	{regexp.MustCompile(`(?i)\bMTU\b|jumbo`), "Adapters on one network use different MTU (jumbo frame) settings on different nodes. Give every node's adapters on that network the same Jumbo Packet value (the network step does this when it matches the existing nodes' adapter settings), then validate again."},
	{regexp.MustCompile(`(?i)DHCP`), "Adapters on one network use DHCP on one node and a static address (or DHCP off) on another. Set them the same way on every node, including spare ports, then validate again."},
	{regexp.MustCompile(`(?i)CLIUSR`), "CLIUSR is not in the local Users group on the new node. The cluster normally creates this account when the node joins, so validate again after joining. If it is still flagged then, add CLIUSR to the local Users group."},
	{regexp.MustCompile(`(?i)time zone`), "The nodes are set to different time zones. Set the same time zone on every node, then validate again."},
	{regexp.MustCompile(`(?i)driver.*(differ|version|not the same)|(differ|different).*driver`), "Some devices use different driver versions on different nodes. Install the same driver (and firmware) versions on every node, then validate again."},
	{regexp.MustCompile(`(?i)(pending|requires a) (reboot|restart)|restart is pending`), "A node is waiting for a restart. Restart it (Restart nodes that need it), then validate again."},
	{regexp.MustCompile(`(?i)single point of failure|only one pair of network|one network interface`), "The nodes reach each other over a single network path, which is a single point of failure. Give the cluster a second network (another host adapter or physical port on another subnet), then validate again."},
	{regexp.MustCompile(`(?i)unsigned driver|not signed`), "A driver is not signed. Replace it with a signed driver from the hardware vendor if you can; validation reports it but the cluster still works."},
	{regexp.MustCompile(`(?i)(service pack|operating system).*(differ|not the same)|different (operating system|editions?)`), "The nodes run different Windows versions or editions. Every node needs the same version and edition before it can join."},
	{regexp.MustCompile(`(?i)page ?file|memory dump`), "The page file or memory dump setting differs between nodes. Set them the same way so a crash dump can be written on every node."},
}

var hvBuildReportWarn = regexp.MustCompile(`(?is)<(div|span|td|p)[^>]*class="?[^">]*\b(warn|error|fail)[^">]*"?[^>]*>(.*?)</(div|span|td|p)>`)
var hvBuildReportTag = regexp.MustCompile(`(?s)<[^>]*>`)
var hvBuildReportStatus = regexp.MustCompile(`(?i)^(warning|warnings|failed|failure|error|success|not applicable|canceled|cancelled)\.?$`)

// hvBuildExplainValidation turns a cluster validation report (the .htm file
// Test-Cluster writes) into plain-language lines with the fix, at most 30.
// It only reads the text.
func hvBuildExplainValidation(report string) []string {
	found := []string{}
	for _, match := range hvBuildReportWarn.FindAllStringSubmatch(report, -1) {
		text := strings.Join(strings.Fields(html.UnescapeString(hvBuildReportTag.ReplaceAllString(match[3], " "))), " ")
		if text == "" || hvBuildReportStatus.MatchString(text) || len(text) > 1200 {
			continue
		}
		found = append(found, text)
	}
	out := []string{}
	seen := map[string]bool{}
	for _, text := range found {
		line := ""
		for _, finding := range hvBuildFindings {
			if finding.pattern.MatchString(text) {
				line = finding.text + " (The report says: " + hvBuildClip(text, 300) + ")"
				if seen[finding.text] {
					line = ""
					text = ""
				}
				seen[finding.text] = true
				break
			}
		}
		if text == "" {
			continue
		}
		if line == "" {
			if seen[text] {
				continue
			}
			seen[text] = true
			line = hvBuildClip(text, 400) + " Open the validation report for the test it belongs to."
		}
		out = append(out, line)
		if len(out) >= 30 {
			break
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.Contains(out[i], "(The report says:") && !strings.Contains(out[j], "(The report says:")
	})
	return out
}

// hvBuildKeepSpecificWarnings drops Test-Cluster's own summary lines ("the
// test reported warnings, review the report") once the findings are listed.
func hvBuildKeepSpecificWarnings(lines []string) []string {
	out := []string{}
	for _, line := range lines {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "review the warnings") || strings.Contains(lower, "test result:") || strings.Contains(lower, "review the report") {
			continue
		}
		out = append(out, line)
	}
	return out
}
