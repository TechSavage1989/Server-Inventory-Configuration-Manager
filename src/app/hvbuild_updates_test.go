package main

import (
	"strings"
	"testing"
)

func TestHVBuildInstallUpdatesStep(t *testing.T) {
	for path, ok := range map[string]bool{
		`D:\Updates\windows11.0-kb5044284-x64.msu`: true, `\\files\updates\kb.cab`: true, "": true,
		`kb.msu`: false, `D:\Updates\kb.exe`: false, `D:\..\kb.msu`: false, `D:\Updates\k"b.msu`: false,
	} {
		if err := hvBuildCheckUpdatePackage(path); (err == nil) != ok {
			t.Errorf("%q: %v", path, err)
		}
	}
	plan := hvCheckTestPlan()
	step, found := hvBuildStepByID(plan, "updates:hv-host02")
	if !found || step.Missing == "" || !strings.Contains(step.Missing, "remote session") {
		t.Fatalf("without a package: %+v %v", step, found)
	}
	if _, found := hvBuildStepByID(plan, "updates:OTHER"); found {
		t.Fatal("a computer outside the plan is accepted")
	}
	plan.Settings.UpdatePackage = `D:\Updates\windows-kb'1.msu`
	step, _ = hvBuildStepByID(plan, "updates:HV-HOST02")
	if step.Missing != "" || step.ID != "updates:HV-HOST02" {
		t.Fatalf("step %+v", step)
	}
	if got := hvBuildStepComputers(plan, step); len(got) != 1 || got[0] != "HV-HOST02" {
		t.Fatalf("computers %v", got)
	}
	if _, err := hvBuildScript(plan, step.ID, "HV-HOST01"); err == nil {
		t.Fatal("the step ran on another node")
	}
	script, err := hvBuildScript(plan, step.ID, "HV-HOST02")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Add-WindowsPackage -Online -PackagePath $x -NoRestart", `Updates\windows-kb''1.msu'`, "$isCab = $false", "Get-Build) -lt 17763"} {
		if !strings.Contains(script, want) {
			t.Errorf("script lacks %q", want)
		}
	}
	body := hvBuildUpdatesScript(plan.Settings.UpdatePackage)
	for _, bad := range []string{"Restart-Computer", "Remove-", "Start-Process", "Register-ScheduledTask", "wusa", "Microsoft.Update.Session"} {
		if strings.Contains(body, bad) {
			t.Errorf("script contains %q", bad)
		}
	}
	plan.Settings.UpdatePackage = `C:\x.exe`
	if hvBuildCheckSettings(&plan) == nil {
		t.Fatal("a package that is not .msu or .cab was saved")
	}
}

func TestHVCheckUpdatesFixNamesTheNode(t *testing.T) {
	in := hvCheckTestInput()
	in.Nodes["HV-HOST02"].Identity.UBR--
	for _, r := range hvRunChecks(hvChecksFor("restart", hvCheckPre), in) {
		if r.Status == hvCheckWarn && r.Item == "Update level" {
			if r.FixID != hvFixUpdates || r.Node == "" {
				t.Fatalf("fix %+v", r)
			}
			if fix := hvCheckFixes()[hvFixUpdates]; fix.Kind != "step" || fix.Step != "updates:%s" {
				t.Fatalf("fix entry %+v", fix)
			}
			return
		}
	}
	t.Fatal("no update-level warning")
}
