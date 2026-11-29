package main

import (
	"os"
	"strings"
	"testing"
)

// Fixes from building a second node live (2026-11-29): the management VLAN
// failed right after the switch was created and left the address untagged,
// the persistent-login warning counted every login of a target as one path,
// and the restart was watched over DCOM and reported as done though the node
// never restarted.

func TestHVBuildTagsTheManagementAdapterWhenItCreatesTheSwitch(t *testing.T) {
	plan := hvBuildTestPlan(t)
	found := false
	for index := range plan.Switches {
		if plan.Switches[index].ManagementOS {
			plan.Switches[index].ManagementVLAN = "120"
			found = true
		}
	}
	if !found {
		t.Fatal("the test plan has no management switch")
	}
	script, err := hvBuildScript(plan, "network", plan.Nodes[0].Name)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"vlan = 120 }",
		"if ($x.mgmt -and $x.vlan -gt 0) { Set-ManagementVlan $x.name $x.vlan 30 }",
		"Hyper-V\\Get-VMNetworkAdapter -ManagementOS -SwitchName $Switch",
		"Hyper-V\\Set-VMNetworkAdapterVlan -VMNetworkAdapter $vnic -Access -VlanId $Vlan",
		"Do not change the switch ports to tagged-only until it is tagged",
		"Find-ManagementAdapter",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("network script misses %q", want)
		}
	}
	// The adapter is never looked up by an assumed name any more.
	if strings.Contains(script, "-VMNetworkAdapterName $x.name") {
		t.Fatal("the management adapter is still found by an assumed name")
	}
	// An untagged management switch gets no tagging.
	for index := range plan.Switches {
		plan.Switches[index].ManagementVLAN = ""
	}
	untagged, _ := hvBuildScript(plan, "network", plan.Nodes[0].Name)
	if !strings.Contains(untagged, "vlan = 0 }") || strings.Contains(untagged, "Plan-Change ('Tag the host") {
		t.Fatal("an untagged switch must not be tagged")
	}
	if hvBuildVLANNumber(hvBuildSwitch{ManagementOS: true, ManagementVLAN: "4095"}) != 0 || hvBuildVLANNumber(hvBuildSwitch{ManagementVLAN: "12"}) != 0 || hvBuildVLANNumber(hvBuildSwitch{ManagementOS: true, ManagementVLAN: " 7 "}) != 7 {
		t.Fatal("VLAN numbers")
	}
}

func TestHVBuildListsTheChangesAFailureLeftUndone(t *testing.T) {
	if !strings.Contains(hvBuildEpilogue, "$result.skipped = @($texts | Select-Object -Skip ($applied.Count + 1))") {
		t.Fatal("a failed change must list the changes after it as not run")
	}
}

func TestHVBuildCountsPersistentLoginsPerPath(t *testing.T) {
	plan := hvBuildTestPlan(t)
	script, err := hvBuildScript(plan, "storage", plan.Nodes[0].Name)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Group-Object -Property { [string]$_['key'] }",
		"one per path",
		"Select-Object -Skip 1 | ForEach-Object { 'iscsicli RemovePersistentTarget '",
		"Test-PersistentLogin (Get-PersistentLogins) $x.target $x.portal $x.initiator $x.perPortal",
		"if ($PerPortal -gt 0 -and $same.Count -ge $PerPortal) { return $true }",
		"'port' + $number",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("storage script misses %q", want)
		}
	}
	// Grouping hashtables by a property name puts every login in one group.
	if strings.Contains(script, "Group-Object -Property key") {
		t.Fatal("logins are grouped by a property name again")
	}
	// The step still removes nothing itself.
	if strings.Contains(script, "& $iscsicli @('RemovePersistentTarget'") || strings.Contains(script, "Remove-IscsiTargetPortal") {
		t.Fatal("the storage step must never remove a login")
	}
}

func TestHVBuildRestartsOverWinRMAndConfirmsTheBootTime(t *testing.T) {
	data, err := os.ReadFile("Build-HyperVHost.ps1")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{
		"function Restart-NodeOverWinRM",
		"New-CimSession @session",
		"LastBootUpTime",
		"shutdown.exe /r /t 5",
		"if ($boot -gt $before.AddSeconds(1))",
		"Restart it yourself, then preview this step again.",
		"$restartResult = Restart-NodeOverWinRM $computer",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("engine misses %q", want)
		}
	}
	// Restart-Computer -Wait watches the boot time over DCOM, which a new
	// server's firewall blocks.
	if strings.Contains(text, "Restart-Computer @") {
		t.Fatal("the engine still restarts with Restart-Computer")
	}
	for _, forbidden := range []string{"Start-Service", "Set-Service", "CredSSP", "-EncodedCommand"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("engine contains %q", forbidden)
		}
	}
}

func TestHVBuildRemovesOnlyExtraPersistentLoginsAfterApproval(t *testing.T) {
	plan := hvBuildTestPlan(t)
	name := plan.Nodes[0].Name
	step, ok := hvBuildStepByID(plan, hvBuildISCSIDedupePrefix+name)
	if !ok || step.Missing != "" || !strings.Contains(step.Title, name) {
		t.Fatalf("step = %+v %v", step, ok)
	}
	if computers := hvBuildStepComputers(plan, step); len(computers) != 1 || computers[0] != name {
		t.Fatalf("the step runs on that node only: %v", computers)
	}
	if _, err := hvBuildScript(plan, step.ID, plan.Nodes[1].Name); err == nil {
		t.Fatal("the step must refuse another node")
	}
	script, err := hvBuildScript(plan, step.ID, name)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Group-Object -Property { [string]$_['key'] }",
		"Select-Object -Skip 1",
		"if ($now.Count -le 1) { throw",
		"'RemovePersistentTarget'",
		"one per path. Nothing to remove.",
		"Block ('The persistent iSCSI logins could not be read",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("dedupe script misses %q", want)
		}
	}
	// It is never one of the plan's ordinary steps.
	for _, s := range hvBuildSteps(plan) {
		if strings.HasPrefix(s.ID, hvBuildISCSIDedupePrefix) {
			t.Fatal("the removal step must not be in the step list")
		}
	}
	fc := plan
	fc.Storage.Kind = "fc"
	if step, _ := hvBuildStepByID(fc, hvBuildISCSIDedupePrefix+name); step.Missing == "" {
		t.Fatal("Fibre Channel plans have no iSCSI logins to remove")
	}
}
