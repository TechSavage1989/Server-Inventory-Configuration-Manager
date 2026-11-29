package main

// Readiness of the plan's nodes before cluster validation and joining
// (2026-11-29, field build of a second node: Validate and Join offered "1
// change to review" while the new node had no roles, switches or storage).
// The generated block runs on the admin computer, reads each new node over
// PowerShell remoting and blocks the step with the step that is still
// missing, so the collapsed row names it. It only reads.

import (
	"fmt"
	"strings"
)

// hvBuildStepNumbers numbers the plan's steps as the page shows them.
func hvBuildStepNumbers(plan hvBuildPlan) map[string]int {
	numbers := map[string]int{}
	for index, step := range hvBuildSteps(plan) {
		numbers[step.ID] = index + 1
	}
	return numbers
}

// hvBuildWaitsFor is "Waits for step N (Title)" for a step of the plan, or
// "" when the plan has no such step.
func hvBuildWaitsFor(plan hvBuildPlan, id string) string {
	for index, step := range hvBuildSteps(plan) {
		if step.ID == id {
			return fmt.Sprintf("Waits for step %d (%s)", index+1, step.Title)
		}
	}
	return ""
}

// hvBuildStepDepends lists the earlier steps a step needs applied first.
func hvBuildStepDepends(plan hvBuildPlan, id string) []string {
	has := map[string]bool{}
	for _, step := range hvBuildSteps(plan) {
		has[step.ID] = true
	}
	return hvBuildDependsAmong(id, has)
}

func hvBuildDependsAmong(id string, has map[string]bool) []string {
	pick := func(ids ...string) []string {
		out := []string{}
		for _, candidate := range ids {
			if has[candidate] && candidate != id {
				out = append(out, candidate)
			}
		}
		return out
	}
	switch id {
	case "restart":
		return pick("roles")
	case "network", "hostsettings":
		return pick("roles", "restart")
	case "storage":
		return pick("roles", "restart", "network")
	case "disks":
		return pick("roles", "restart", "network", "storage")
	case "validate":
		return pick("localtools", "roles", "restart", "network", "storage", "disks")
	case "cluster":
		return pick("localtools", "roles", "restart", "network", "storage", "disks", "validate")
	case "svmcerts":
		return pick("localtools", "roles", "restart")
	case "csv", "quorum", "clusternetworks":
		return pick("localtools", "cluster")
	}
	return []string{}
}

// hvBuildReadyScript is the PowerShell that blocks Validate and Join while a
// new node is not ready. It needs $short from the caller's script or makes
// its own.
func hvBuildReadyScript(plan hvBuildPlan, what string) string {
	active := hvBuildActive(plan)
	if len(active.Nodes) == 0 {
		return ""
	}
	waits := func(id string) string {
		text := hvBuildWaitsFor(plan, id)
		if text == "" {
			return "Waits for an earlier step"
		}
		return text
	}
	var s strings.Builder
	s.WriteString("\n# Readiness of each new node (read only).\n$readyWants = @(\n")
	for _, node := range active.Nodes {
		switches := []string{}
		for _, sw := range plan.Switches {
			switches = append(switches, sw.Name)
		}
		vnics, addresses := []string{}, []string{}
		for _, nic := range plan.HostNICs {
			if nic.Switch != "" {
				vnics = append(vnics, nic.Name)
			} else if ip := strings.SplitN(node.HostIPs[nic.Name], "/", 2)[0]; ip != "" {
				addresses = append(addresses, ip)
			}
		}
		sessions := 0
		if plan.Storage.Kind == "iscsi" && len(plan.Storage.Portals) > 0 {
			pairs, _, _ := hvBuildISCSIPlan(plan, node)
			sessions = len(pairs)
			if sessions == 0 {
				sessions = 1
			}
		}
		fmt.Fprintf(&s, "    @{ node = %s; label = %s; switches = %s; vnics = %s; addresses = %s; sessions = %d; filter = %s }\n",
			vmPSQuote(node.Name), vmPSQuote(hvBuildNodeLabel(node, 0)), psList(switches), psList(vnics), psList(addresses), sessions, vmPSQuote(plan.Storage.TargetFilter))
	}
	s.WriteString(")\n")
	disks := []string{}
	if !plan.Cluster.Join {
		for _, disk := range plan.Storage.Disks {
			if disk.UniqueID != "" && (disk.Use == "csv" || disk.Use == "witness") {
				disks = append(disks, disk.UniqueID)
			}
		}
	}
	fmt.Fprintf(&s, `$readyWhat = %s
$readyJoin = %s
$readyCluster = %s
$readyPlanDisks = %s
$readyRoles = %s
$readyNetwork = %s
$readyStorage = %s
$readyDisks = %s
$readCheck = {
    param($want)
    $ErrorActionPreference = 'Stop'
    $r = @{ clustering = ''; hyperv = ''; pending = $false; switches = @(); vnics = @(); addresses = @(); sessions = @(); disks = @() }
    foreach ($name in @('Failover-Clustering', 'Hyper-V')) {
        $f = Get-WindowsFeature -Name $name -ErrorAction SilentlyContinue
        $value = ''; if ($f) { $value = [string]$f.InstallState }
        if ($name -eq 'Hyper-V') { $r.hyperv = $value } else { $r.clustering = $value }
    }
    $r.pending = [bool]((Test-Path 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\RebootPending') -or (Test-Path 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired'))
    if (Get-Command -Module Hyper-V -Name Get-VMSwitch -ErrorAction SilentlyContinue) {
        $r.switches = @(Hyper-V\Get-VMSwitch -ErrorAction SilentlyContinue | ForEach-Object { [string]$_.Name })
        $r.vnics = @(Hyper-V\Get-VMNetworkAdapter -ManagementOS -ErrorAction SilentlyContinue | ForEach-Object { [string]$_.Name })
    }
    $r.addresses = @(Get-NetIPAddress -AddressFamily IPv4 -ErrorAction SilentlyContinue | ForEach-Object { [string]$_.IPAddress })
    if (Get-Command -Name Get-IscsiSession -ErrorAction SilentlyContinue) {
        $r.sessions = @(Get-IscsiSession -ErrorAction SilentlyContinue | Where-Object { $_.IsConnected } | ForEach-Object { [string]$_.TargetNodeAddress })
    }
    $r.disks = @(Get-Disk -ErrorAction SilentlyContinue | ForEach-Object { @{ id = [string]$_.UniqueId; guid = ([string]$_.Guid).Trim('{}').ToLower(); signature = [string]$_.Signature } })
    ConvertTo-Json -InputObject $r -Depth 4 -Compress
}
# The cluster's own disks (CSVs and the witness), when joining.
$clusterDisks = @()
if ($readyJoin) {
    try {
        $resources = @(Get-ClusterResource -Cluster $readyCluster -ErrorAction Stop | Where-Object { [string]$_.ResourceType -eq 'Physical Disk' }) + @(Get-ClusterSharedVolume -Cluster $readyCluster -ErrorAction SilentlyContinue)
        foreach ($res in $resources) {
            $guid = ''; $sig = ''
            try { $guid = ([string](Get-ClusterParameter -InputObject $res -Name DiskIdGuid -ErrorAction Stop).Value).Trim('{}').ToLower() } catch { }
            try { $sig = [string][uint32](Get-ClusterParameter -InputObject $res -Name DiskSignature -ErrorAction Stop).Value } catch { }
            if (($guid -and $guid -ne '00000000-0000-0000-0000-000000000000') -or ($sig -and $sig -ne '0')) { $clusterDisks += @{ name = [string]$res.Name; guid = $guid; signature = $sig } }
        }
    } catch { Note ('The disks of cluster ' + $readyCluster + ' could not be read, so the new nodes are not checked for them: ' + $_.Exception.Message) }
}
if (-not (Test-Path variable:readySkip)) { $readySkip = @() }
foreach ($want in $readyWants) {
    $node = $want.node; $label = $want.label
    # A node already in the cluster has nothing to wait for here.
    if (@($readySkip) -contains $node) { continue }
    try { $facts = ConvertFrom-Json -InputObject ([string](Invoke-Command -ComputerName $node -ScriptBlock $readCheck -ArgumentList $want -ErrorAction Stop | Select-Object -Last 1)) }
    catch { Block ($label + ' could not be checked before ' + $readyWhat + ': ' + $_.Exception.Message); continue }
    if ([string]$facts.clustering -ne 'Installed' -or [string]$facts.hyperv -ne 'Installed') {
        $missing = @(); if ([string]$facts.hyperv -ne 'Installed') { $missing += 'Hyper-V' }; if ([string]$facts.clustering -ne 'Installed') { $missing += 'Failover Clustering' }
        $how = ' is not installed'; if ([string]$facts.clustering -eq 'InstallPending' -or [string]$facts.hyperv -eq 'InstallPending') { $how = ' waits for a restart' }
        Block ($readyRoles + ': ' + $label + ': ' + ($missing -join ' and ') + $how + '.')
        continue
    }
    if ($facts.pending) { Block ($readyRoles + ': ' + $label + ' waits for a restart.'); continue }
    $gone = @($want.switches | Where-Object { @($facts.switches) -notcontains $_ })
    $goneNics = @($want.vnics | Where-Object { @($facts.vnics) -notcontains $_ })
    $goneIps = @($want.addresses | Where-Object { @($facts.addresses) -notcontains $_ })
    if ($gone.Count -or $goneNics.Count -or $goneIps.Count) {
        $parts = @(); if ($gone.Count) { $parts += ('switch ' + ($gone -join ', ')) }; if ($goneNics.Count) { $parts += ('host adapter ' + ($goneNics -join ', ')) }; if ($goneIps.Count) { $parts += ('address ' + ($goneIps -join ', ')) }
        Block ($readyNetwork + ': ' + $label + ' has no ' + ($parts -join ', ') + ' yet.')
        continue
    }
    if ([int]$want.sessions -gt 0) {
        $targets = @($facts.sessions | Where-Object { -not $want.filter -or $_ -like ('*' + $want.filter + '*') })
        if ($targets.Count -eq 0) { Block ($readyStorage + ': ' + $label + ' has no iSCSI session connected.'); continue }
        $low = @($targets | Group-Object | Where-Object { $_.Count -lt [int]$want.sessions } | ForEach-Object { $_.Name + ' (' + $_.Count + ')' })
        if ($low.Count) { Block ($readyStorage + ': ' + $label + ' has fewer than ' + $want.sessions + ' sessions to ' + ($low -join ', ') + '.'); continue }
    }
    $seen = @($facts.disks)
    $absent = @()
    foreach ($disk in $clusterDisks) {
        if (-not @($seen | Where-Object { ($disk.guid -and $_.guid -eq $disk.guid) -or ($disk.signature -and $disk.signature -ne '0' -and $_.signature -eq $disk.signature) }).Count) { $absent += $disk.name }
    }
    foreach ($id in $readyPlanDisks) { if (-not @($seen | Where-Object { $_.id -eq $id }).Count) { $absent += $id } }
    if ($absent.Count) { Block ($readyDisks + ': ' + $label + ' does not see the cluster disk(s) ' + ($absent -join ', ') + '. Present them to it on the array.'); continue }
    Note ($label + ' is ready: roles installed, no restart waiting, switches and host adapters in place' + $(if ([int]$want.sessions -gt 0) { ', iSCSI sessions connected' } else { '' }) + $(if ($clusterDisks.Count -or $readyPlanDisks.Count) { ', the cluster disks visible' } else { '' }) + '.')
}
`, vmPSQuote(what), psBool(plan.Cluster.Join), vmPSQuote(vmNonEmpty(plan.Cluster.Name, "-")), psList(disks),
		vmPSQuote(waits("roles")), vmPSQuote(waits("network")), vmPSQuote(waitsStorage(plan, waits)), vmPSQuote(waitsStorage(plan, waits)))
	return s.String()
}

func waitsStorage(plan hvBuildPlan, waits func(string) string) string {
	if plan.Storage.Kind == "none" {
		return "Waits for the storage to be connected outside this tool"
	}
	return waits("storage")
}
