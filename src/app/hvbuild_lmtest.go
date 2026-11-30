package main

// The live migration test (check 16, rule 96): an approved step that live
// migrates one running clustered VM the operator chose to a node of the plan
// and back again, pinging it all the time, and reports each way. It is the
// only build step that moves a VM; it changes no setting of the VM, the
// nodes or the cluster. Untagged so the script and the check are tested
// everywhere.

import (
	"encoding/json"
	"fmt"
	"strings"
)

const hvBuildLMTestPrefix = "lmtest:"

// hvBuildLMTestParts splits "lmtest:<node>|<vm>".
func hvBuildLMTestParts(id string) (node, vm string) {
	if !strings.HasPrefix(id, hvBuildLMTestPrefix) {
		return "", ""
	}
	rest := strings.TrimPrefix(id, hvBuildLMTestPrefix)
	at := strings.Index(rest, "|")
	if at <= 0 || at == len(rest)-1 {
		return "", ""
	}
	return strings.TrimSpace(rest[:at]), strings.TrimSpace(rest[at+1:])
}

// hvBuildLMTestID names the test of one VM to one node.
func hvBuildLMTestID(node, vm string) string {
	return hvBuildLMTestPrefix + node + "|" + vm
}

// hvCheckGateKey is the step a gate names: the per-node and per-VM steps
// share one key.
func hvCheckGateKey(step string) string {
	if strings.HasPrefix(step, hvBuildLMTestPrefix) {
		return "lmtest"
	}
	return step
}

// hvBuildLMTestStep is the step for one VM and node; it is offered in
// Verify, never in the step list.
func hvBuildLMTestStep(full hvBuildPlan, id string) (hvBuildStepInfo, bool) {
	nodeName, vm := hvBuildLMTestParts(id)
	if nodeName == "" || len([]rune(vm)) > 128 || strings.ContainsAny(vm, "\r\n") {
		return hvBuildStepInfo{}, false
	}
	node, found := hvBuildNodeByName(hvBuildActive(full), nodeName)
	if !found {
		return hvBuildStepInfo{}, false
	}
	step := hvBuildStepInfo{
		ID:     hvBuildLMTestID(node.Name, vm),
		Title:  "Live migration test: " + vm + " to " + node.Name + " and back",
		Detail: "Live migrates the running VM " + vm + " to " + node.Name + ", then back to the node it runs on now, pinging it every half second, and reports how long each move took and how many replies were missed. Nothing else changes.",
		Where:  hvWhereHere,
	}
	if !full.Cluster.Enabled || strings.TrimSpace(full.Cluster.Name) == "" {
		step.Missing = "The plan has no cluster."
	}
	return step, true
}

// hvBuildLMTestScript is the step's script on this computer. The preview
// reads the VM and the cluster and lists one change; the change moves the
// VM there and back and keeps the result in $state.liveMigration.
func hvBuildLMTestScript(plan hvBuildPlan, node, vm string) string {
	return fmt.Sprintf(`
$clusterName = %s
$vmName = %s
$to = %s
Import-Module FailoverClusters -ErrorAction Stop
$group = Get-ClusterGroup -Cluster $clusterName -Name $vmName -ErrorAction SilentlyContinue
$up = @(Get-ClusterNode -Cluster $clusterName -ErrorAction SilentlyContinue | Where-Object { [string]$_.State -eq 'Up' } | ForEach-Object { [string]$_.Name })
if (-not $group) { Block ('The cluster ' + $clusterName + ' has no role named ' + $vmName + '.') }
elseif ([string]$group.GroupType -ne 'VirtualMachine') { Block ($vmName + ' is not a virtual machine role.') }
elseif ([string]$group.State -ne 'Online') { Block ($vmName + ' is ' + [string]$group.State + '. The test moves a running VM; start it first.') }
elseif (-not ($up | Where-Object { $_ -ieq $to })) { Block ($to + ' is not an Up node of ' + $clusterName + '. Join it to the cluster first.') }
else {
    $from = [string]$group.OwnerNode.Name
    if ($from -ieq $to) {
        $other = @($up | Where-Object { $_ -ine $to })
        if ($other.Count -eq 0) { Block ($vmName + ' already runs on ' + $to + ' and the cluster has no other Up node to move it to.') }
        else { Note ($vmName + ' already runs on ' + $to + ', so the test moves it to ' + $other[0] + ' and back.'); $to = $other[0] }
    }
    $address = ''
    $resource = Get-ClusterResource -Cluster $clusterName -ErrorAction SilentlyContinue | Where-Object { [string]$_.OwnerGroup -eq $vmName -and [string]$_.ResourceType -eq 'Virtual Machine' } | Select-Object -First 1
    if ($resource) {
        try {
            $vmId = [string](Get-ClusterParameter -InputObject $resource -Name VmID -ErrorAction Stop).Value
            $vmObject = Hyper-V\Get-VM -ComputerName $from -Id $vmId -ErrorAction Stop
            $address = [string](@($vmObject.NetworkAdapters | ForEach-Object { $_.IPAddresses } | Where-Object { $_ -match '^\d+\.\d+\.\d+\.\d+$' -and $_ -notmatch '^169\.254\.' }) | Select-Object -First 1)
        } catch { }
    }
    if (-not $address) { Note ('Hyper-V reports no IPv4 address for ' + $vmName + ' (integration services), so the test moves it without watching its replies.') }
    if ($blocks.Count -eq 0) {
        Plan-Change ('Live migrate ' + $vmName + ' from ' + $from + ' to ' + $to + ', then back to ' + $from + $(if ($address) { ', pinging ' + $address } else { '' })) { param($x) Invoke-LiveMigrationTest $x } @{ cluster = $clusterName; vm = $vmName; from = $from; to = $to; address = $address }
    }
}
function Invoke-LiveMigrationTest { param($x)
    $legs = New-Object System.Collections.ArrayList
    $state.liveMigration = @{ vm = $x.vm; address = $x.address; legs = $legs }
    foreach ($leg in @(@($x.from, $x.to), @($x.to, $x.from))) {
        $source = [string]$leg[0]; $target = [string]$leg[1]
        $started = Get-Date
        $item = @{ from = $source; to = $target; ok = $false; seconds = 0; sent = 0; lost = 0; longestGapMs = 0; error = ''; event = '' }
        [void]$legs.Add($item)
        $ping = New-Object System.Net.NetworkInformation.Ping
        $lastReply = $started
        $moveError = ''
        try { Move-ClusterVirtualMachineRole -Cluster $x.cluster -Name $x.vm -Node $target -MigrationType Live -Wait 0 -ErrorAction Stop | Out-Null } catch { $moveError = $_.Exception.Message }
        $until = $started.AddMinutes(15)
        while (-not $moveError) {
            if ($x.address) {
                $item.sent++
                $reply = $null
                try { $reply = $ping.Send($x.address, 400) } catch { }
                $now = Get-Date
                if ($reply -and [string]$reply.Status -eq 'Success') { $lastReply = $now }
                else { $item.lost++; $gap = [int]($now - $lastReply).TotalMilliseconds; if ($gap -gt $item.longestGapMs) { $item.longestGapMs = $gap } }
            }
            $group = Get-ClusterGroup -Cluster $x.cluster -Name $x.vm -ErrorAction SilentlyContinue
            $owner = ''; $groupState = ''
            if ($group) { $owner = [string]$group.OwnerNode.Name; $groupState = [string]$group.State }
            if ($owner -ieq $target -and $groupState -eq 'Online') { $item.ok = $true; break }
            if ($groupState -eq 'Failed') { $moveError = $x.vm + ' failed during the move.'; break }
            if (($owner -ieq $source) -and $groupState -eq 'Online' -and ((Get-Date) - $started).TotalSeconds -gt 20) {
                $pending = @(Get-ClusterResource -Cluster $x.cluster -ErrorAction SilentlyContinue | Where-Object { [string]$_.OwnerGroup -eq $x.vm -and [string]$_.State -match 'Pending' })
                if ($pending.Count -eq 0) { $moveError = $x.vm + ' is still on ' + $source + ': the live migration did not complete.'; break }
            }
            if ((Get-Date) -gt $until) { $moveError = 'The move did not finish within 15 minutes.'; break }
            Start-Sleep -Milliseconds 500
        }
        $item.seconds = [int]((Get-Date) - $started).TotalSeconds
        if (-not $item.ok) {
            $item.error = $moveError
            try {
                $events = @(Get-WinEvent -ComputerName $source -FilterHashtable @{ LogName = 'Microsoft-Windows-Hyper-V-High-Availability-Admin'; Id = 21502; StartTime = $started.AddSeconds(-5) } -MaxEvents 3 -ErrorAction Stop)
                if ($events.Count -gt 0) { $item.event = [string]$events[0].Message }
            } catch { }
            break
        }
    }
    $done = @($legs | Where-Object { $_.ok }).Count
    if ($done -lt 2) { throw ('The live migration test stopped: ' + $legs[$legs.Count - 1].error) }
    'Moved ' + $x.vm + ' both ways.'
}
`, vmPSQuote(plan.Cluster.Name), vmPSQuote(vm), vmPSQuote(node))
}

// hvCheckLMResult is what the test reported.
type hvCheckLMResult struct {
	VM      string         `json:"vm"`
	Address string         `json:"address"`
	Legs    []hvCheckLMLeg `json:"legs"`
}

type hvCheckLMLeg struct {
	From         string `json:"from"`
	To           string `json:"to"`
	OK           bool   `json:"ok"`
	Seconds      int    `json:"seconds"`
	Sent         int    `json:"sent"`
	Lost         int    `json:"lost"`
	LongestGapMs int    `json:"longestGapMs"`
	Error        string `json:"error"`
	Event        string `json:"event"`
}

// hvCheckDecodeLM reads a step's liveMigration output; nothing gives nil.
func hvCheckDecodeLM(raw json.RawMessage) *hvCheckLMResult {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	result := &hvCheckLMResult{}
	if json.Unmarshal(raw, result) != nil || result.VM == "" {
		return nil
	}
	return result
}

// hvCheckLMExplain turns Hyper-V's event 21502 (or the move's error) into
// the cause and what fixes it.
func hvCheckLMExplain(text string) string {
	lower := strings.ToLower(text)
	switch {
	case strings.Contains(lower, "processor") || strings.Contains(lower, "incompatible") && strings.Contains(lower, "hardware"):
		return "The processors of the two nodes differ in what they offer the VM. Turn on processor compatibility for the VM while it is off, or use matching processors (check 1 compares them)."
	case strings.Contains(lower, "switch"):
		return "The VM's virtual switch is missing on the destination node. Every node needs a switch with the same name (Network step)."
	case strings.Contains(lower, "memory"):
		return "The destination node does not have enough free memory for the VM."
	case strings.Contains(lower, "key protector") || strings.Contains(lower, "shielded") || strings.Contains(lower, "guardian") || strings.Contains(lower, "tpm"):
		return "The VM has a virtual TPM and the destination lacks the Shielded VM local certificates (check 13). Copy them with the Copy Shielded VM local certificates step."
	case strings.Contains(lower, "authenticat") || strings.Contains(lower, "kerberos") || strings.Contains(lower, "credssp") || strings.Contains(lower, "access is denied") || strings.Contains(lower, "0x8009030e"):
		return "The nodes could not sign in to each other for the move. Check the live migration sign-in setting (Kerberos needs the nodes in the same domain) in Host settings (check 12)."
	case strings.Contains(lower, "network") || strings.Contains(lower, "connect") || strings.Contains(lower, "timed out"):
		return "The nodes could not reach each other on the live migration networks. Check the cluster networks allowed for live migration and the jumbo frame path (checks 7 and 15)."
	case strings.Contains(lower, "version") || strings.Contains(lower, "configuration version"):
		return "The VM's configuration version is newer than the destination node supports, or the nodes run different Windows versions (check 1)."
	case strings.Contains(lower, "storage") || strings.Contains(lower, "file") || strings.Contains(lower, "path"):
		return "The destination node cannot open the VM's files. Keep VM files on a Cluster Shared Volume every node reaches (check 15)."
	}
	return "Hyper-V gave the reason above. Fix it and run the test again."
}

// hvCheckLMTestGap is how long replies may stop during a move before the
// test asks for review: a live migration's switch-over usually loses one or
// two pings.
const hvCheckLMTestGap = 2000

func hvCheckLiveMigration(in *hvCheckInput) []hvCheckResult {
	lm := in.LiveMigration
	if lm == nil {
		// Nothing ran: no result, so Verify everything keeps the last test.
		return nil
	}
	out := []hvCheckResult{}
	for _, leg := range lm.Legs {
		item := lm.VM + ": " + leg.From + " to " + leg.To
		expected := "Moves while running"
		if lm.Address != "" {
			expected += fmt.Sprintf(", replies stop for less than %.0f s", float64(hvCheckLMTestGap)/1000)
		}
		evidence := []string{fmt.Sprintf("Took %d s.", leg.Seconds)}
		if lm.Address != "" {
			evidence = append(evidence, fmt.Sprintf("Pinged %s %d times, %d without a reply, longest gap %.1f s.", lm.Address, leg.Sent, leg.Lost, float64(leg.LongestGapMs)/1000))
		} else {
			evidence = append(evidence, "Hyper-V reported no IPv4 address for the VM, so its replies were not watched.")
		}
		switch {
		case !leg.OK:
			reason := hvCheckEmpty(leg.Event, leg.Error)
			evidence = append(evidence, "Hyper-V: "+reason, hvCheckLMExplain(reason))
			out = append(out, hvCheckR("cluster", item, hvCheckFail, expected, "Did not move: "+leg.Error, hvFixGuidance, evidence...))
		case lm.Address != "" && leg.LongestGapMs >= hvCheckLMTestGap:
			evidence = append(evidence, "A live migration normally loses at most a ping or two at the switch-over. A longer gap points to a slow live migration network or a VM that changes memory faster than it can be copied.")
			out = append(out, hvCheckR("cluster", item, hvCheckWarn, expected, fmt.Sprintf("Moved; replies stopped for %.1f s", float64(leg.LongestGapMs)/1000), hvFixGuidance, evidence...))
		default:
			out = append(out, hvCheckR("cluster", item, hvCheckPass, expected, "Moved", "", evidence...))
		}
	}
	if len(lm.Legs) == 1 && lm.Legs[0].OK {
		out = append(out, hvCheckR("cluster", lm.VM+": back", hvCheckFail, "Moves back", "Not tried", hvFixGuidance))
	}
	return out
}

func init() {
	hvRegisterCheck(hvCheckDef{ID: "live-migration", Number: 16, Title: "Live migration test",
		Gates: []hvCheckGate{{Step: "lmtest", Phase: hvCheckPost}}, Run: hvCheckLiveMigration})
}
