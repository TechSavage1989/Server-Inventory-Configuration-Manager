package main

import (
	"strings"
	"testing"
)

// Install roles installs Hyper-V Manager and Failover Cluster Manager with
// the roles unless the plan leaves them out (2026-11-30: a built node had
// neither).
func TestHVBuildRolesInstallManagementTools(t *testing.T) {
	plan := hvCheckTestPlan()
	script := hvBuildRolesScript(plan)
	for _, name := range []string{"'Hyper-V'", "'Hyper-V-PowerShell'", "'Hyper-V-Tools'", "'Failover-Clustering'", "'RSAT-Clustering-PowerShell'", "'RSAT-Clustering-Mgmt'"} {
		if !strings.Contains(script, name) {
			t.Errorf("Install roles does not install %s", name)
		}
	}
	if !strings.Contains(script, "Server Core") {
		t.Error("Install roles does not handle Server Core")
	}
	plan.SkipManagementTools = true
	script = hvBuildRolesScript(plan)
	if strings.Contains(script, "'Hyper-V-Tools'") || strings.Contains(script, "'RSAT-Clustering-Mgmt'") {
		t.Error("Install roles installs the GUI tools although the plan leaves them out")
	}
	if !strings.Contains(script, "'RSAT-Clustering-PowerShell'") {
		t.Error("the PowerShell modules must always be installed")
	}
	plan.SkipManagementTools = false
	plan.Cluster.Enabled = false
	if strings.Contains(hvBuildRolesScript(plan), "RSAT-Clustering") {
		t.Error("a standalone host gets cluster tools")
	}
	for _, step := range hvBuildSteps(hvCheckTestPlan()) {
		if step.ID == "roles" && !strings.Contains(step.Detail, "Hyper-V Manager") {
			t.Errorf("the roles step does not say it installs Hyper-V Manager: %s", step.Detail)
		}
	}
}

func TestHVCheckFindsMissingManagementToolsAndOffersTheFix(t *testing.T) {
	in := hvCheckTestInput()
	n := in.Nodes["HV-HOST02"]
	n.Tools.Features["Hyper-V-Tools"] = "Available"
	n.Tools.Features["RSAT-Clustering-Mgmt"] = "Available"
	results := hvCheckRun(t, "mgmt-tools", in)
	r := hvCheckOne(t, results, "HV-HOST02", "Hyper-V Manager")
	if r.Status != hvCheckWarn || r.FixID != hvFixMgmtTools || r.Node != "HV-HOST02" {
		t.Fatalf("missing Hyper-V Manager: %+v", r)
	}
	if c := hvCheckOne(t, results, "HV-HOST02", "Failover Cluster Manager"); c.Status != hvCheckWarn {
		t.Fatalf("missing Failover Cluster Manager: %+v", c)
	}
	if p := hvCheckOne(t, results, "HV-HOST01", "Hyper-V Manager"); p.Status != hvCheckPass {
		t.Fatalf("installed tools: %+v", p)
	}
	// Server Core cannot have the desktop tools.
	n.Tools.ServerCore = true
	results = hvCheckRun(t, "mgmt-tools", in)
	if s := hvCheckOne(t, results, "HV-HOST02", "Hyper-V Manager"); s.Status != hvCheckSkip {
		t.Fatalf("Server Core: %+v", s)
	}
	// A computer that did not answer is a Fail, never a pass.
	in.Nodes["HV-HOST02"] = &hvCheckNode{Computer: "HV-HOST02"}
	if u := hvCheckOne(t, hvCheckRun(t, "mgmt-tools", in), "HV-HOST02", "Reached"); u.Status != hvCheckFail {
		t.Fatalf("unreached: %+v", u)
	}
}

// The Fix is a per-node step for a plan node or an existing member that
// installs only the tools, on that computer only.
func TestHVBuildManagementToolsStepRunsOnOneComputer(t *testing.T) {
	plan := hvCheckTestPlan()
	plan.Existing = &hvBuildExisting{Kind: "cluster", Name: "HVCL01", Members: []hvBuildMember{{Name: "HV-HOST01"}}}
	for _, name := range []string{"HV-HOST02", "HV-HOST01"} {
		step, ok := hvBuildStepByID(plan, hvBuildMgmtToolsStepPrefix+name)
		if !ok || step.Missing != "" {
			t.Fatalf("%s: %+v %v", name, step, ok)
		}
		if got := hvBuildStepComputers(plan, step); len(got) != 1 || got[0] != name {
			t.Fatalf("%s runs on %v", name, got)
		}
		script, err := hvBuildScript(plan, step.ID, name)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"'Hyper-V-Tools'", "'RSAT-Clustering-Mgmt'", "Install-WindowsFeature -Name $n"} {
			if !strings.Contains(script, want) {
				t.Errorf("%s: script lacks %s", name, want)
			}
		}
		for _, bad := range []string{"Uninstall-WindowsFeature", "Remove-WindowsFeature", "Restart-Computer", "'Hyper-V', "} {
			if strings.Contains(script, bad) {
				t.Errorf("%s: script contains %s", name, bad)
			}
		}
		if _, err := hvBuildScript(plan, step.ID, "OTHER"); err == nil {
			t.Errorf("%s: the step ran on another computer", name)
		}
	}
	if _, ok := hvBuildStepByID(plan, hvBuildMgmtToolsStepPrefix+"STRANGER"); ok {
		t.Error("a computer outside the plan got the step")
	}
	// The plan's tick still lets the Fix install the tools when asked.
	plan.SkipManagementTools = true
	script, _ := hvBuildScript(plan, hvBuildMgmtToolsStepPrefix+"HV-HOST02", "HV-HOST02")
	if !strings.Contains(script, "'Hyper-V-Tools'") {
		t.Error("the Fix leaves the GUI tool out")
	}
}
