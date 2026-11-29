package main

// Build Hyper-V hosts: storage connections and adapter names.
//
// A field review (2026-11-29: Windows Server 2025 nodes, a two-controller
// ALUA iSCSI array on two iSCSI subnets, one existing cluster node and new
// nodes joining it) found that the storage step built a joining node with
// weaker and different settings than the node built by hand:
//   - it forced the MPIO global default policy to round robin, which on
//     ALUA arrays sends I/O down the non-optimized paths as well;
//   - it connected once per initiator address without naming the portal,
//     so two initiators and two controllers per subnet gave two sessions
//     instead of four, and both could land on one controller;
//   - a node registered on the array before its domain join saw no LUNs,
//     because the join changes Windows' default initiator name.
// The rules here are generic: one or several iSCSI subnets, routed iSCSI,
// one or several controllers, Fibre Channel, MPIO on or off, standalone
// hosts and clusters.

import (
	"fmt"
	"net"
	"strings"
)

// hvBuildISCSIPair is one iSCSI path: an initiator address of the node and
// a target portal it connects to.
type hvBuildISCSIPair struct {
	Initiator string
	Portal    string
	Port      int
	// Routed is true when the portal shares a subnet with none of the
	// node's initiators, so it is paired with every initiator.
	Routed bool
}

// hvBuildISCSIPortal is a target portal and the initiator address its
// discovery goes out from ("" lets Windows choose).
type hvBuildISCSIPortal struct {
	Address string
	Port    int
	Via     string
	Routed  bool
}

// hvBuildISCSIPairs pairs each initiator address of node (its storage
// adapters' addresses, with their prefix lengths) with every portal in the
// same IPv4 subnet; a portal in no initiator's subnet is routed and paired
// with every initiator. A node with no storage addresses gets no pairs
// (Windows chooses the path, as before 3.3.9). Pairs are in portal order,
// then initiator order.
func hvBuildISCSIPairs(node hvBuildNode, portals []string) ([]hvBuildISCSIPair, []hvBuildISCSIPortal) {
	type initiator struct {
		address string
		network *net.IPNet
	}
	initiators := []initiator{}
	for _, nic := range node.Storage {
		ip, network, err := net.ParseCIDR(strings.TrimSpace(nic.IP))
		if err != nil || ip.To4() == nil {
			continue
		}
		known := false
		for _, item := range initiators {
			known = known || item.address == ip.String()
		}
		if !known {
			initiators = append(initiators, initiator{address: ip.String(), network: network})
		}
	}
	pairs := []hvBuildISCSIPair{}
	list := []hvBuildISCSIPortal{}
	for _, portal := range portals {
		host, port := hvBuildSplitPortal(portal)
		entry := hvBuildISCSIPortal{Address: host, Port: port}
		ip := net.ParseIP(host)
		same := []string{}
		for _, item := range initiators {
			if ip != nil && item.network.Contains(ip) {
				same = append(same, item.address)
			}
		}
		if len(same) > 0 {
			entry.Via = same[0]
		} else if len(initiators) > 0 {
			entry.Routed = true
			for _, item := range initiators {
				same = append(same, item.address)
			}
		}
		for _, address := range same {
			pairs = append(pairs, hvBuildISCSIPair{Initiator: address, Portal: host, Port: port, Routed: entry.Routed})
		}
		list = append(list, entry)
	}
	return pairs, list
}

// hvBuildISCSIPlan is what the storage step connects on one node: the
// pairs (cut to one when MPIO is off and the plan keeps one path per
// target) and the notes that explain it.
func hvBuildISCSIPlan(plan hvBuildPlan, node hvBuildNode) ([]hvBuildISCSIPair, []hvBuildISCSIPortal, []string) {
	pairs, portals := hvBuildISCSIPairs(node, plan.Storage.Portals)
	notes := []string{}
	routed := []string{}
	for _, portal := range portals {
		if portal.Routed {
			routed = append(routed, fmt.Sprintf("%s:%d", portal.Address, portal.Port))
		}
	}
	if len(routed) > 0 {
		notes = append(notes, "The portal(s) "+strings.Join(routed, ", ")+" are in no subnet of this node's iSCSI addresses, so they are reached through a router and paired with every iSCSI address.")
	}
	if !plan.Storage.MPIO && len(pairs) > 1 {
		if plan.Storage.AllPathsWithoutMPIO {
			notes = append(notes, fmt.Sprintf("Multipath I/O is off but %d paths per target are connected: without MPIO Windows sees each LUN once per path, which can corrupt data. Turn on MPIO, or connect one path per target.", len(pairs)))
		} else {
			notes = append(notes, fmt.Sprintf("Multipath I/O is off, so one path per target is connected (%s to %s); the other %d would show each LUN twice. Turn on MPIO to use every path.", pairs[0].Initiator, pairs[0].Portal, len(pairs)-1))
			pairs = pairs[:1]
		}
	}
	return pairs, portals, notes
}

// hvBuildISCSIPairText describes the planned sessions of one node, for the
// step's detail and the page.
func hvBuildISCSIPairText(pairs []hvBuildISCSIPair) string {
	if len(pairs) == 0 {
		return "one session per target; Windows chooses the path (no iSCSI adapters are listed)"
	}
	parts := []string{}
	for _, pair := range pairs {
		parts = append(parts, pair.Initiator+" to "+pair.Portal)
	}
	return fmt.Sprintf("%d session(s) per target: %s", len(pairs), strings.Join(parts, ", "))
}

// hvBuildAdapterRef returns the name a chosen adapter of node has once the
// network step ran, and its MAC address when it is renamed (the scripts
// find it by MAC, so they work before and after the rename).
func hvBuildAdapterRef(node hvBuildNode, name string) (string, string) {
	for _, entry := range node.AdapterNames {
		if strings.EqualFold(entry.Name, name) || (entry.From != "" && strings.EqualFold(entry.From, name)) {
			return entry.Name, entry.MAC
		}
	}
	return name, ""
}

// hvBuildAdapterRefs is a PowerShell list of @{ name; mac } for names.
func hvBuildAdapterRefs(node hvBuildNode, names []string) string {
	items := []string{}
	for _, name := range names {
		wanted, mac := hvBuildAdapterRef(node, name)
		items = append(items, fmt.Sprintf("@{ name = %s; mac = %s }", vmPSQuote(wanted), vmPSQuote(mac)))
	}
	return "@(" + strings.Join(items, ", ") + ")"
}

// hvBuildRenameScript renames the node's adapters by MAC address. It runs
// first in the network step, so later steps use the new names.
func hvBuildRenameScript(node hvBuildNode) string {
	if len(node.AdapterNames) == 0 {
		return ""
	}
	var s strings.Builder
	seen := map[string]string{}
	macs := map[string]bool{}
	items := []string{}
	for _, entry := range node.AdapterNames {
		key := strings.ToLower(entry.Name)
		if other, ok := seen[key]; ok && other != entry.MAC {
			fmt.Fprintf(&s, "Block %s\n", vmPSQuote(fmt.Sprintf("Two adapters (%s and %s) would both be named %s. Give each its own name in step 2.", other, entry.MAC, entry.Name)))
			continue
		}
		if macs[entry.MAC] {
			fmt.Fprintf(&s, "Block %s\n", vmPSQuote(fmt.Sprintf("The adapter %s is given two names. Keep one in step 2.", entry.MAC)))
			continue
		}
		seen[key], macs[entry.MAC] = entry.MAC, true
		items = append(items, fmt.Sprintf("@{ mac = %s; name = %s }", vmPSQuote(entry.MAC), vmPSQuote(entry.Name)))
	}
	fmt.Fprintf(&s, `
foreach ($r in @(%s)) {
    $adapter = Find-AdapterByMac $r.mac
    if (-not $adapter) { Block ('No physical adapter has the MAC address ' + $r.mac + ' (to be named ' + $r.name + '). Read nodes again and check the adapter names.'); continue }
    if ([string]$adapter.Name -eq $r.name) { Note ('The adapter ' + $r.mac + ' is already named ' + $r.name + '.'); continue }
    $other = Get-NetAdapter -Name $r.name -ErrorAction SilentlyContinue
    if ($other) { Block ('Another adapter (' + [string]$other.InterfaceDescription + ') is already named ' + $r.name + '. Choose another name for ' + $r.mac + ', or rename that adapter first.'); continue }
    Plan-Change ('Rename the adapter ' + [string]$adapter.Name + ' (' + $r.mac + ') to ' + $r.name) { param($x) $a = Find-AdapterByMac $x.mac; Rename-NetAdapter -Name $a.Name -NewName $x.name } @{ mac = $r.mac; name = $r.name }
}
`, strings.Join(items, ", "))
	return s.String()
}

// hvBuildStorageScript connects the node to the plan's storage.
func hvBuildStorageScript(plan hvBuildPlan, node hvBuildNode) string {
	var s strings.Builder
	storage := plan.Storage
	if storage.Kind == "iscsi" {
		pairs, portals, notes := hvBuildISCSIPlan(plan, node)
		fmt.Fprintf(&s, `
$service = Get-WmiObject -Class Win32_Service -Filter "Name='MSiSCSI'"
if (-not $service) { Block 'The Microsoft iSCSI Initiator service is missing.' }
elseif ($service.State -eq 'Running') {
    Note 'The Microsoft iSCSI Initiator service is already running.'
    if ($service.StartMode -ne 'Auto') { Plan-Change 'Set the Microsoft iSCSI Initiator service to start automatically (it is already running), so the iSCSI sessions come back after a restart' { Set-Service -Name MSiSCSI -StartupType Automatic } }
} else {
    Plan-Change 'Start the Microsoft iSCSI Initiator service and start it automatically' { Set-Service -Name MSiSCSI -StartupType Automatic; Start-Service -Name MSiSCSI }
}
$running = $service -and $service.State -eq 'Running'
$system = Get-WmiObject -Class Win32_ComputerSystem
if (%[1]s -and -not $system.PartOfDomain) { Block 'This node is not joined to the domain yet. Join it first, then Read nodes again and register the iSCSI initiator name it shows on the array: joining a domain changes Windows'' default initiator name, so a name registered before the join sees no LUNs.' }
$iqn = [string](@(Get-InitiatorPort -ErrorAction SilentlyContinue | Where-Object { [string]$_.ConnectionType -eq 'iSCSI' } | ForEach-Object { [string]$_.NodeAddress }) | Select-Object -First 1)
$wantedIqn = %[2]s
$shownIqn = $iqn
if ($wantedIqn -and $iqn -ne $wantedIqn) {
    if ($iqn) {
        $shownIqn = $wantedIqn
        Plan-Change ('Change this node''s iSCSI initiator name from ' + $iqn + ' to ' + $wantedIqn + ' (the name registered on the array), before connecting') { param($x) Set-InitiatorPort -NodeAddress $x.from -NewNodeAddress $x.to | Out-Null } @{ from = $iqn; to = $wantedIqn }
    } elseif (-not $running) {
        Note ('The initiator name is changed to ' + $wantedIqn + ' once the iSCSI service runs: preview this step again after applying it.')
    } else {
        Block 'This node''s iSCSI initiator name cannot be read, so it cannot be changed.'
    }
}
if ($shownIqn) { Note ('iSCSI initiator name: ' + $shownIqn + '. On the array, give exactly this name access to the LUNs (in the same host or host group as the other nodes).') }
`, psBool(plan.Cluster.Enabled), vmPSQuote(node.Initiator))
		for _, note := range notes {
			fmt.Fprintf(&s, "Note %s\n", vmPSQuote(note))
		}
		s.WriteString("$pending = $false\n")
		for _, nic := range node.Storage {
			address, prefix := nic.IP, "24"
			if slash := strings.Index(nic.IP, "/"); slash > 0 {
				address, prefix = nic.IP[:slash], nic.IP[slash+1:]
			}
			wanted, mac := hvBuildAdapterRef(node, nic.Adapter)
			fmt.Fprintf(&s, `
$adapterName = Resolve-AdapterName %[1]s %[5]s
$adapter = Get-NetAdapter -Name $adapterName -Physical -ErrorAction SilentlyContinue
if (-not $adapter) { Block ('There is no physical adapter named ' + %[1]s + '.') }
else {
    $binding = Get-NetAdapterBinding -Name $adapterName -ComponentID vms_pp -ErrorAction SilentlyContinue
    if ($binding -and $binding.Enabled) { Block ($adapterName + ' belongs to a virtual switch; iSCSI needs its own adapters.') }
    if (-not (Test-HasAddress $adapterName %[2]s)) { $pending = $true; Plan-Change ('Give ' + $adapterName + ' the address ' + %[2]s + ' / %[4]s (/%[3]s) for iSCSI, not registered in DNS') { param($x) Set-StaticAddress $x } @{ alias = $adapterName; ip = %[2]s; prefix = %[3]s } }
`, vmPSQuote(wanted), vmPSQuote(address), prefix, hvBuildMaskOf(prefix), vmPSQuote(mac))
			if storage.Jumbo {
				s.WriteString(`    $value = Get-JumboValue $adapterName
    if ($value -ge 0 -and $value -lt 9000) { Plan-Change ('Turn on jumbo frames (9014) on ' + $adapterName) { param($n) Set-NetAdapterAdvancedProperty -Name $n -RegistryKeyword '*JumboPacket' -RegistryValue 9014 } $adapterName }
`)
			}
			s.WriteString("}\n")
		}
		portalItems := []string{}
		for _, portal := range portals {
			portalItems = append(portalItems, fmt.Sprintf("@{ address = %s; port = %d; via = %s }", vmPSQuote(portal.Address), portal.Port, vmPSQuote(portal.Via)))
		}
		pairItems := []string{}
		for _, pair := range pairs {
			pairItems = append(pairItems, fmt.Sprintf("@{ initiator = %s; portal = %s; port = %d }", vmPSQuote(pair.Initiator), vmPSQuote(pair.Portal), pair.Port))
		}
		fmt.Fprintf(&s, `
$portals = @(%[1]s)
$pairs = @(%[2]s)
$filter = %[3]s
$multipath = %[4]s
$expected = [Math]::Max(1, $pairs.Count)
Note (%[5]s + '.')
# Each portal must answer on its port from this node before anything is
# connected (a TCP connect, nothing sent).
$tcpOpen = { param($a, $p) $c = New-Object System.Net.Sockets.TcpClient; try { $r = $c.BeginConnect($a, $p, $null, $null); [bool]($r.AsyncWaitHandle.WaitOne(3000) -and $c.Connected) } catch { $false } finally { $c.Close() } }
$answered = 0
foreach ($portal in $portals) {
    if (& $tcpOpen $portal.address $portal.port) { $answered++; continue }
    if ($pending) { Note ('The iSCSI portal ' + $portal.address + ':' + $portal.port + ' does not answer from this node yet; preview again once its iSCSI addresses are set.') }
    else { Note ('The iSCSI portal ' + $portal.address + ':' + $portal.port + ' does not answer from this node: check the cabling, the VLAN on the switch ports and the array''s portal address.') }
}
if ($portals.Count -gt 0 -and $answered -eq 0 -and -not $pending) { Block 'No iSCSI portal answers from this node. Check the cabling, the switch port VLANs and the iSCSI addresses, then preview again.' }
$known = @()
if ($running) { $known = @(Get-IscsiTargetPortal -ErrorAction SilentlyContinue) }
$allKnown = $true
foreach ($portal in $portals) {
    if (-not ($known | Where-Object { $_.TargetPortalAddress -eq $portal.address -and [int]$_.TargetPortalPortNumber -eq $portal.port })) {
        $allKnown = $false
        $text = 'Add the iSCSI target portal ' + $portal.address + ':' + $portal.port
        if ($portal.via) { $text += ' (discovery from ' + $portal.via + ')' }
        Plan-Change $text { param($p) $a = @{ TargetPortalAddress = $p.address; TargetPortalPortNumber = $p.port }; if ($p.via) { $a.InitiatorPortalAddress = $p.via }; New-IscsiTargetPortal @a | Out-Null } $portal
    }
}
$persistent = @{ ok = $false; list = @() }
if ($running) { $persistent = Get-PersistentLogins }
if ($running -and -not $persistent.ok) { Note ('The persistent iSCSI logins could not be read (' + $persistent.error + '); a path is connected only where it has no session.') }
# Logins are counted per path (target, target portal and initiator address
# or port). The entries are hashtables, so they are grouped by a script
# block: Group-Object -Property cannot read a hashtable's keys and put every
# login in one group (3.3.12 reported 4 logins of one path for 4 paths).
$loginGroups = @($persistent.list | Group-Object -Property { [string]$_['key'] })
$extraGroups = @($loginGroups | Where-Object { $_.Count -gt 1 })
if ($running -and $persistent.ok -and $persistent.list.Count -gt 0 -and $extraGroups.Count -eq 0) {
    Note ([string]$persistent.list.Count + ' persistent iSCSI login(s), one per path' + $(if ($pairs.Count -gt 0) { ' (' + $pairs.Count + ' path(s) planned per target)' } else { '' }) + '.')
}
foreach ($group in $extraGroups) {
    $first = $group.Group[0]
    $from = $(if ($first.initiator) { ' from ' + $first.initiator } elseif ($first.portNumber) { ' from initiator port ' + $first.portNumber } else { '' })
    # Only the extra logins are named for removal; the first of a path is
    # always kept.
    $commands = @($group.Group | Select-Object -Skip 1 | ForEach-Object { 'iscsicli RemovePersistentTarget ' + $_.instance + ' ' + $_.target + ' ' + $_.portNumber + ' ' + $_.portal + ' ' + $_.socket })
    Note ('Duplicate persistent logins: ' + $group.Count + ' to ' + $first.target + ' at ' + $first.portal + $from + ' (one is planned); each extra one becomes another path after a restart. Nothing is removed here. To remove the extra one(s) by hand, keeping one: ' + ($commands -join ' ; '))
}
$connect = {
    param($x)
    $existing = @(Get-IscsiTarget -NodeAddress $x.target -ErrorAction SilentlyContinue | Get-IscsiConnection -ErrorAction SilentlyContinue)
    if ($x.initiator) {
        if ($existing | Where-Object { $_.InitiatorAddress -eq $x.initiator -and $_.TargetAddress -eq $x.portal }) { return }
        if (Test-PersistentLogin (Get-PersistentLogins) $x.target $x.portal $x.initiator $x.perPortal) { return }
        Connect-IscsiTarget -NodeAddress $x.target -InitiatorPortalAddress $x.initiator -TargetPortalAddress $x.portal -TargetPortalPortNumber $x.port -IsPersistent $true -IsMultipathEnabled $x.multipath | Out-Null
    } else {
        if ($existing.Count -gt 0) { return }
        Connect-IscsiTarget -NodeAddress $x.target -IsPersistent $true -IsMultipathEnabled $x.multipath | Out-Null
    }
}
if ($running -and $allKnown) {
    $targets = @(Get-IscsiTarget -ErrorAction SilentlyContinue | Where-Object { -not $filter -or $_.NodeAddress -like ('*' + $filter + '*') })
    if ($targets.Count -eq 0) { Note ('The portals list no targets for this node yet: give its initiator name ' + $shownIqn + ' access to the LUNs on the array, then preview again.') }
    Note ('Expected sessions: ' + $expected + ' per target, ' + ($expected * $targets.Count) + ' for ' + $targets.Count + ' target(s).')
    foreach ($target in $targets) {
        $connections = @(Get-IscsiConnection -IscsiTarget $target -ErrorAction SilentlyContinue)
        if ($pairs.Count -eq 0) {
            if ($connections.Count -gt 0) { continue }
            if (@($persistent.list | Where-Object { $_.target -eq $target.NodeAddress }).Count -gt 0) { Note ($target.NodeAddress + ' has a persistent login; Windows connects it when the node starts.'); continue }
            $text = 'Connect to iSCSI target ' + $target.NodeAddress + ' (persistent'
            if ($multipath) { $text += ', multipath' }
            Plan-Change ($text + ')') $connect @{ target = $target.NodeAddress; initiator = ''; portal = ''; port = 0; multipath = $multipath }
            continue
        }
        foreach ($pair in $pairs) {
            if ($connections | Where-Object { $_.InitiatorAddress -eq $pair.initiator -and $_.TargetAddress -eq $pair.portal }) { continue }
            $perPortal = @($pairs | Where-Object { $_.portal -eq $pair.portal }).Count
            if (Test-PersistentLogin $persistent $target.NodeAddress $pair.portal $pair.initiator $perPortal) {
                Note ($target.NodeAddress + ': a persistent login from ' + $pair.initiator + ' to ' + $pair.portal + ' exists but is not connected now. No second one is added; Windows connects it when the node starts.')
                continue
            }
            $text = 'Connect to iSCSI target ' + $target.NodeAddress + ' from ' + $pair.initiator + ' to portal ' + $pair.portal + ':' + $pair.port + ' (persistent'
            if ($multipath) { $text += ', multipath' }
            Plan-Change ($text + ')') $connect @{ target = $target.NodeAddress; initiator = $pair.initiator; portal = $pair.portal; port = $pair.port; multipath = $multipath; perPortal = $perPortal }
        }
    }
    if ($targets.Count -gt 0 -and @(Get-IscsiConnection -ErrorAction SilentlyContinue).Count -gt 0 -and @(Get-Disk -ErrorAction SilentlyContinue | Where-Object { [string]$_.BusType -eq 'iSCSI' }).Count -eq 0) {
        Note ('The targets are connected but list no LUNs. The most likely cause: the array does not have this node''s initiator name ' + $shownIqn + ' in the right host or host group.')
    }
} else {
    $text = 'Connect to every target the portals list'
    if ($filter) { $text += ' whose name contains ' + $filter }
    if ($pairs.Count -gt 0) { $text += ', on ' + $pairs.Count + ' path(s): ' + (($pairs | ForEach-Object { $_.initiator + ' to ' + $_.portal }) -join ', ') }
    $text += ' (persistent'
    if ($multipath) { $text += ', multipath' }
    Plan-Change ($text + ')') {
        param($x)
        Update-IscsiTarget -ErrorAction SilentlyContinue | Out-Null
        foreach ($target in @(Get-IscsiTarget | Where-Object { -not $x.filter -or $_.NodeAddress -like ('*' + $x.filter + '*') })) {
            if ($x.pairs.Count -eq 0) { & $x.connect @{ target = $target.NodeAddress; initiator = ''; portal = ''; port = 0; multipath = $x.multipath }; continue }
            foreach ($pair in $x.pairs) { & $x.connect @{ target = $target.NodeAddress; initiator = $pair.initiator; portal = $pair.portal; port = $pair.port; multipath = $x.multipath; perPortal = @($x.pairs | Where-Object { $_.portal -eq $pair.portal }).Count } }
        }
    } @{ filter = $filter; pairs = $pairs; multipath = $multipath; connect = $connect }
}
# After applying: report targets with fewer sessions than planned, and no LUNs.
After-Apply {
    $targets = @(Get-IscsiTarget -ErrorAction SilentlyContinue | Where-Object { -not $filter -or $_.NodeAddress -like ('*' + $filter + '*') })
    foreach ($target in $targets) {
        $count = @(Get-IscsiConnection -IscsiTarget $target -ErrorAction SilentlyContinue).Count
        if ($count -lt $expected) { Report ($target.NodeAddress + ' has ' + $count + ' session(s); the plan expects ' + $expected + '. Check that every portal answers from every iSCSI address.') }
    }
    if ($targets.Count -gt 0 -and @(Get-Disk -ErrorAction SilentlyContinue | Where-Object { [string]$_.BusType -eq 'iSCSI' }).Count -eq 0) {
        Report ('The targets list no LUNs for this node. The most likely cause: the array does not have its initiator name ' + $shownIqn + ' in the right host or host group.')
    }
}
`, strings.Join(portalItems, "; "), strings.Join(pairItems, "; "), vmPSQuote(storage.TargetFilter), psBool(storage.MPIO), vmPSQuote("Planned: "+hvBuildISCSIPairText(pairs)))
	} else {
		s.WriteString(`
$wwpn = @(Get-InitiatorPort -ErrorAction SilentlyContinue | Where-Object { [string]$_.ConnectionType -eq 'Fibre Channel' } | ForEach-Object { $_.PortAddress })
if ($wwpn.Count -gt 0) { Note ('This node''s Fibre Channel ports (WWPN) are ' + ($wwpn -join ', ') + '. Zone them to the array and present the LUNs to them.') }
else { Note 'No Fibre Channel ports were found on this node.' }
`)
	}
	if storage.MPIO {
		s.WriteString(`
if (-not (Get-Command Get-MSDSMAutomaticClaimSettings -ErrorAction SilentlyContinue)) { Block 'Install roles first: Multipath I/O is not installed (and restart the node).' }
else {
`)
		if storage.Kind == "iscsi" {
			s.WriteString(`    $claim = Get-MSDSMAutomaticClaimSettings
    if (-not $claim['iSCSI']) { Plan-Change 'Let Microsoft MPIO claim iSCSI disks (takes effect after a restart)' { Enable-MSDSMAutomaticClaim -BusType iSCSI -Confirm:$false | Out-Null; $state.restart = $true } }
`)
		}
		for _, array := range storage.Arrays {
			fmt.Fprintf(&s, `    if (-not (Get-MSDSMSupportedHW | Where-Object { $_.VendorId.Trim() -eq %[1]s -and $_.ProductId.Trim() -eq %[2]s })) { Plan-Change ('Let Microsoft MPIO claim ' + %[1]s + ' ' + %[2]s + ' disks (takes effect after a restart)') { param($x) New-MSDSMSupportedHW -VendorId $x.vendor -ProductId $x.product | Out-Null; $state.restart = $true } @{ vendor = %[1]s; product = %[2]s } }
`, vmPSQuote(array.Vendor), vmPSQuote(array.Product))
		}
		fmt.Fprintf(&s, `    $policy = %s
    $currentPolicy = [string](Get-MSDSMGlobalDefaultLoadBalancePolicy)
    if ($policy) {
        if ($currentPolicy -ne $policy) { Plan-Change ('Set the MPIO default load balancing policy to ' + $policy + ' (it is ' + $currentPolicy + ' now)') { param($p) Set-MSDSMGlobalDefaultLoadBalancePolicy -Policy $p } $policy }
        else { Note ('The MPIO default load balancing policy is ' + $policy + ' already.') }
    } else {
        Note ('The MPIO default load balancing policy is left as it is (' + $currentPolicy + '): the Microsoft DSM then picks a policy for each disk, which on ALUA arrays keeps I/O on the optimized paths.')
    }
    Show-MpioDisks
}
`, vmPSQuote(storage.LoadBalance))
	}
	return s.String()
}

// hvBuildStoragePrelude holds the storage helpers every step script gets
// (read only: Get-CimInstance, iscsicli ListPersistentTargets, mpclaim -s).
const hvBuildStoragePrelude = `function Find-AdapterByMac { param([string]$Mac)
    return Get-NetAdapter -Physical -ErrorAction SilentlyContinue | Where-Object { ([string]$_.MacAddress).ToUpper().Replace(':', '-') -eq $Mac } | Select-Object -First 1
}
function Resolve-AdapterName { param([string]$Name, [string]$Mac)
    if ($Mac) { $a = Find-AdapterByMac $Mac; if ($a) { return [string]$a.Name } }
    return $Name
}
function Resolve-Adapters { param($Refs) return @($Refs | ForEach-Object { Resolve-AdapterName $_.name $_.mac }) }
function Invoke-Quiet { param([string]$Path, [string[]]$Arguments)
    $ErrorActionPreference = 'Continue'
    return @(& $Path @Arguments 2>$null | ForEach-Object { [string]$_ })
}
function ConvertTo-IPv4Candidates { param($Value)
    $out = @()
    try {
        if ($Value.TextAddress) { $out += [string]$Value.TextAddress }
        if ($Value.IpV4Address) {
            $b = [BitConverter]::GetBytes([uint32]$Value.IpV4Address)
            $out += ('{0}.{1}.{2}.{3}' -f $b[0], $b[1], $b[2], $b[3])
            $out += ('{0}.{1}.{2}.{3}' -f $b[3], $b[2], $b[1], $b[0])
        }
    } catch { }
    return $out
}
function Get-PersistentLogins {
    $list = New-Object System.Collections.ArrayList
    try {
        $portalIPs = @{}
        foreach ($info in @(Get-CimInstance -Namespace root\wmi -ClassName MSiSCSI_PortalInfoClass -ErrorAction Stop)) {
            foreach ($portal in @($info.PortalInformation)) { $portalIPs[[string]$portal.Index] = @(ConvertTo-IPv4Candidates $portal.IPAddr) }
        }
        foreach ($login in @(Get-CimInstance -Namespace root\wmi -ClassName MSiSCSIInitiator_PersistentLoginClass -ErrorAction Stop)) {
            $number = [string]$login.InitiatorPortNumber
            $ips = @()
            if ($portalIPs.ContainsKey($number)) { $ips = @($portalIPs[$number]) }
            $portalAddress = [string]$login.TargetPortal.Address
            $initiator = [string]($ips | Select-Object -First 1)
            [void]$list.Add(@{ target = [string]$login.TargetName; portal = $portalAddress; socket = [string]$login.TargetPortal.Port; initiators = $ips; initiator = $initiator; instance = [string]$login.InitiatorInstance; portNumber = $number; key = ([string]$login.TargetName + '|' + $portalAddress + '|' + $(if ($initiator) { $initiator } else { 'port' + $number })) })
        }
        return @{ ok = $true; list = @($list); error = '' }
    } catch { $cimError = $_.Exception.Message }
    # Fallback: iscsicli lists the logins without the initiator address.
    $iscsicli = Join-Path $env:SystemRoot 'System32\iscsicli.exe'
    if (-not (Test-Path -LiteralPath $iscsicli)) { return @{ ok = $false; list = @(); error = $cimError } }
    $current = $null
    foreach ($line in (Invoke-Quiet $iscsicli @('ListPersistentTargets'))) {
        if ($line -match '^\s*Target Name\s*:\s*(.+?)\s*$') { if ($current) { [void]$list.Add($current) }; $current = @{ target = $Matches[1]; portal = ''; socket = ''; initiators = @(); initiator = ''; instance = ''; portNumber = '' }; continue }
        if (-not $current) { continue }
        if ($line -match '^\s*Address and Socket\s*:\s*(\S+)\s+(\d+)') { $current.portal = $Matches[1]; $current.socket = $Matches[2] }
        elseif ($line -match '^\s*Initiator Name\s*:\s*(.+?)\s*$') { $current.instance = $Matches[1] }
        elseif ($line -match '^\s*Port Number\s*:\s*(.+?)\s*$') { $current.portNumber = $Matches[1] }
    }
    if ($current) { [void]$list.Add($current) }
    foreach ($item in $list) { $item.key = $item.target + '|' + $item.portal + '|port' + $item.portNumber }
    return @{ ok = $true; list = @($list); error = '' }
}
# A persistent login covers a path when it is to the same target and portal
# from the same initiator address, or names no initiator address (Windows
# chooses one, so no second login is added for that portal).
# When the initiator address of a login cannot be matched (its initiator port
# lists no address this node reports), no login is added to a target portal
# that already has as many logins as the plan has paths to it.
function Test-PersistentLogin { param($Logins, [string]$Target, [string]$Portal, [string]$Initiator, [int]$PerPortal = 0)
    $same = @($Logins.list | Where-Object { $_.target -eq $Target -and $_.portal -eq $Portal })
    foreach ($login in $same) {
        if (@($login.initiators).Count -eq 0 -or @($login.initiators) -contains $Initiator) { return $true }
    }
    if ($PerPortal -gt 0 -and $same.Count -ge $PerPortal) { return $true }
    return $false
}
function Show-MpioDisks {
    $mpclaim = Join-Path $env:SystemRoot 'System32\mpclaim.exe'
    if (-not (Test-Path -LiteralPath $mpclaim)) { return }
    try {
        $numbers = @((Invoke-Quiet $mpclaim @('-s', '-d')) | ForEach-Object { if ($_ -match '^\s*MPIO Disk(\d+)') { $Matches[1] } } | Select-Object -Unique -First 32)
        if ($numbers.Count -eq 0) { Note 'Microsoft MPIO has claimed no disks on this node yet.'; return }
        foreach ($number in $numbers) {
            $lines = Invoke-Quiet $mpclaim @('-s', '-d', [string]$number)
            $head = [string]($lines | Where-Object { $_ -match '^\s*MPIO Disk' } | Select-Object -First 1)
            $states = @($lines | ForEach-Object { if ($_ -match '^\s*[0-9a-fA-F]{8,16}\s+(\S+)') { $Matches[1] } })
            $summary = (@($states | Group-Object | ForEach-Object { [string]$_.Count + ' ' + $_.Name }) -join ', ')
            Note ('MPIO ' + $head.Trim() + $(if ($summary) { '; paths: ' + $summary } else { '' }))
        }
    } catch { Note ('The MPIO disks could not be listed: ' + $_.Exception.Message) }
}
`
