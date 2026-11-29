package main

import (
	"strings"
	"testing"
)

// The existing node's adapter settings, the compare step and the plain
// validation findings (2026-11-29: the second node's LM ports, BIOS and
// update level differed from the first node's).

func hvBuildMatchTestPlan(t *testing.T) hvBuildPlan {
	t.Helper()
	inventory := vmRollingTestInventory()
	inventory.Hosts[0].ConnectionState = "connected"
	inventory.Hosts[1].ConnectionState = "connected"
	drafted, err := hvBuildSuggestFor(inventory, "Prod", true, nil)
	if err != nil {
		t.Fatal(err)
	}
	read := hvBuildTestCluster()
	read.Template.AdapterSettings = []hvBuildAdapterSetting{
		{Name: "NIC1", MAC: "00-15-5D-00-00-01", SpeedMb: 10000, Jumbo: 9014, MTU: 9000, Switch: true},
		{Name: "LM-1", MAC: "00-15-5D-00-00-03", SpeedMb: 10000, Jumbo: 9014, MTU: 9000, HasIP: true},
		{Name: "LM-2", MAC: "00-15-5D-00-00-04", SpeedMb: 10000, Jumbo: 9014, MTU: 9000},
		{Name: "Mgmt", MAC: "00-15-5D-00-00-05", SpeedMb: 1000, Jumbo: -1, DHCP: true, HasIP: true, Gateway: true},
		{Name: "bad\nname", Jumbo: 1},
	}
	drafted.Nodes[2].Name = "hv-host01"
	plan, err := hvBuildAdopt(&drafted, read)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func TestHVBuildJoiningNodesMatchTheExistingNodesAdapters(t *testing.T) {
	plan := hvBuildMatchTestPlan(t)
	if plan.Existing == nil || len(plan.Existing.AdapterSettings) != 4 {
		t.Fatalf("adapter settings = %+v", plan.Existing)
	}
	unused := 0
	for _, adapter := range plan.Existing.Adapters {
		if adapter.Role == "unused" {
			unused++
			if adapter.Name != "LM-2" {
				t.Fatalf("only the spare port with no address is unused: %+v", adapter)
			}
		}
	}
	if unused != 1 {
		t.Fatalf("LM-2 is offered as a name for a spare port: %+v", plan.Existing.Adapters)
	}
	node := plan.Nodes[0]
	node.AdapterNames = []hvBuildAdapterName{{MAC: "00-15-5D-AA-00-04", Name: "LM-2", From: "NIC3"}}
	plan.Nodes[0] = node
	script := hvBuildNetworkScript(plan, node)
	for _, want := range []string{
		"@{ name = 'LM-2'; mac = '00-15-5D-AA-00-04'; jumbo = 9014; dhcp = $false; hasIp = $false; vlan = 0; mtu = 9000 }",
		"Set jumbo frames on ' + $m.name + ' to ' + $m.jumbo + ' like ' + $matchFrom",
		"Turn off DHCP on ' + $m.name",
		"holds this node''s default route, so its DHCP and VLAN settings are left as they are",
		"-RegistryKeyword 'VlanID'",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("network script misses %q", want)
		}
	}
	for _, forbidden := range []string{"Remove-", "Disable-NetAdapter", "Rename-NetAdapter -Name $m"} {
		if strings.Contains(hvBuildMatchAdaptersScript(plan, node), forbidden) {
			t.Fatalf("matching must not %q", forbidden)
		}
	}
	plan.SkipAdapterMatch = true
	if strings.Contains(hvBuildNetworkScript(plan, node), "$matchFrom") {
		t.Fatal("an operator who unticks matching gets no matching changes")
	}
	// The setting survives a save and is checked.
	plan.SkipAdapterMatch = false
	plan.Existing.AdapterSettings = append(plan.Existing.AdapterSettings, hvBuildAdapterSetting{Name: "X", Jumbo: 99999, VLAN: 5000})
	clean := hvBuildCleanAdapterSettings(plan.Existing.AdapterSettings)
	if last := clean[len(clean)-1]; last.Jumbo != -1 || last.VLAN != 0 {
		t.Fatalf("out-of-range settings are dropped: %+v", last)
	}
}

func TestHVBuildComparesTheNodesBeforeValidateAndChangesNothing(t *testing.T) {
	plan := hvBuildMatchTestPlan(t)
	for index := range plan.Nodes {
		plan.Nodes[index].Later = false
		if plan.Nodes[index].Name == "" {
			plan.Nodes[index].Name = "HV-NEW" + string(rune('1'+index)) + ".example.com"
		}
	}
	ids := []string{}
	for _, step := range hvBuildSteps(plan) {
		ids = append(ids, step.ID)
	}
	joined := strings.Join(ids, ",")
	if !strings.Contains(joined, "compare,validate") {
		t.Fatalf("compare runs right before validate: %s", joined)
	}
	step, _ := hvBuildStepByID(plan, "compare")
	if step.Title != "Compare with existing nodes" || step.Where != hvWhereHere {
		t.Fatalf("step = %+v", step)
	}
	computers := hvBuildCompareComputers(plan)
	if len(computers) == 0 || computers[0] != "HV-HOST01" {
		t.Fatalf("the existing node is the reference: %v", computers)
	}
	script, err := hvBuildScript(plan, "compare", ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Win32_BIOS", "Win32_Processor", "Win32_QuickFixEngineering", "Win32_TimeZone", "'UBR'", "BIOS differs", "Update level differs", "Time zone differs", "Processors differ"} {
		if !strings.Contains(script, want) {
			t.Fatalf("compare script misses %q", want)
		}
	}
	body := hvBuildCompareScript(plan)
	if strings.Contains(body, "Plan-Change") || strings.Contains(body, "Set-") || strings.Contains(body, "Invoke-Command") {
		t.Fatal("the compare step only reads")
	}
}

func TestHVBuildExplainsValidationFindingsInPlainWords(t *testing.T) {
	report := `<html><body><table>
<tr><td><a href="#a">Validate Network Communication</a></td><td><div class="warn">Warning</div></td></tr>
</table>
<div class="warn">Adding node HV-HOST02 would lower the processor virtualization capabilities of the cluster.</div>
<div class="warn">The software update levels of the nodes are not consistent: KB5044284 is missing on HV-HOST02.</div>
<div class="warn">Network interfaces HV-HOST01 - LM-1 and HV-HOST02 - LM-1 have different MTU values.</div>
<div class="warn">Network interfaces HV-HOST01 - LM-2 and HV-HOST02 - NIC3 have DHCP enabled settings that are not the same.</div>
<span class="warn">The account CLIUSR is not a member of the Users group on HV-HOST02.</span>
<div class="error">Something nobody has seen before &amp; more.</div>
<div class="warn">Adding node HV-HOST03 would lower the processor virtualization capabilities of the cluster.</div>
</body></html>`
	lines := hvBuildExplainValidation(report)
	text := strings.Join(lines, "\n")
	for _, want := range []string{
		"lower the processor features the cluster offers VMs",
		"Install the same cumulative update on every node",
		"same Jumbo Packet value",
		"DHCP on one node",
		"CLIUSR is not in the local Users group on the new node. The cluster normally creates this account when the node joins",
		"Something nobody has seen before & more. Open the validation report",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("findings miss %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "\nWarning") || strings.HasPrefix(text, "Warning") {
		t.Fatalf("status words are not findings:\n%s", text)
	}
	if strings.Count(text, "lower the processor features") != 1 {
		t.Fatalf("one explanation per kind of finding:\n%s", text)
	}
	kept := hvBuildKeepSpecificWarnings([]string{"Test Result: ClusterConditionallyApproved. Testing has completed for the tests you selected. You should review the warnings in the Report.", "A check after applying failed: x"})
	if len(kept) != 1 || !strings.HasPrefix(kept[0], "A check after") {
		t.Fatalf("kept = %v", kept)
	}
}
