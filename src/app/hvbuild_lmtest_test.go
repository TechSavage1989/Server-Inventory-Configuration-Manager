package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHVBuildLiveMigrationTestStepAndScript(t *testing.T) {
	plan := hvCheckTestPlan()
	if node, vm := hvBuildLMTestParts("lmtest:HV-HOST02|APP 01"); node != "HV-HOST02" || vm != "APP 01" {
		t.Fatalf("parts %q %q", node, vm)
	}
	for _, bad := range []string{"lmtest:", "lmtest:|vm", "lmtest:HV-HOST02|", "storage"} {
		if node, _ := hvBuildLMTestParts(bad); node != "" {
			t.Errorf("%q parsed", bad)
		}
	}
	if _, ok := hvBuildStepByID(plan, "lmtest:NOT-A-NODE|APP01"); ok {
		t.Fatal("a node outside the plan is accepted")
	}
	step, ok := hvBuildStepByID(plan, "lmtest:hv-host02|O'Brien VM")
	if !ok || step.Where != hvWhereHere || step.Missing != "" {
		t.Fatalf("step %+v %v", step, ok)
	}
	if hvCheckGateKey(step.ID) != "lmtest" || len(hvChecksFor(hvCheckGateKey(step.ID), hvCheckPost)) != 1 {
		t.Fatal("check 16 is not gated after the test")
	}
	if _, err := hvBuildScript(plan, step.ID, "HV-HOST02"); err == nil {
		t.Fatal("the test may run only on this computer")
	}
	script, err := hvBuildScript(plan, step.ID, hvBuildHere)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"'O''Brien VM'", "Move-ClusterVirtualMachineRole", "-MigrationType Live", "Hyper-V\\Get-VM", "Id = 21502", "$result.liveMigration = $state.liveMigration"} {
		if !strings.Contains(script, want) {
			t.Errorf("script lacks %q", want)
		}
	}
	body := hvBuildLMTestScript(plan, "HV-HOST02", "APP01")
	for _, bad := range []string{"Remove-", "Stop-VM", "Set-VM", "Restart-", "Set-Cluster", "-Force", "Start-Job", "Start-Process"} {
		if strings.Contains(body, bad) {
			t.Errorf("script contains %q", bad)
		}
	}
	plan.Cluster.Enabled = false
	if step, _ := hvBuildStepByID(plan, "lmtest:HV-HOST02|APP01"); step.Missing == "" {
		t.Fatal("a plan without a cluster offers the test")
	}
}

func TestHVCheckLiveMigrationResults(t *testing.T) {
	in := hvCheckTestInput()
	if got := hvCheckLiveMigration(in); got != nil {
		t.Fatal("no test means no result, so Verify everything keeps the last one")
	}
	raw, _ := json.Marshal(map[string]any{"vm": "APP01", "address": "10.0.10.50", "legs": []map[string]any{
		{"from": "HV-HOST01", "to": "HV-HOST02", "ok": true, "seconds": 14, "sent": 28, "lost": 1, "longestGapMs": 900},
		{"from": "HV-HOST02", "to": "HV-HOST01", "ok": true, "seconds": 40, "sent": 80, "lost": 9, "longestGapMs": 4500},
	}})
	in.LiveMigration = hvCheckDecodeLM(raw)
	got := hvRunChecks(hvChecksFor("lmtest", hvCheckPost), in)
	if len(got) != 2 || got[0].Status != hvCheckPass || got[1].Status != hvCheckWarn || got[0].Number != 16 {
		t.Fatalf("results %+v", got)
	}
	if !strings.Contains(strings.Join(got[1].Evidence, " "), "longest gap 4.5 s") {
		t.Fatalf("evidence %v", got[1].Evidence)
	}
	in.LiveMigration = &hvCheckLMResult{VM: "APP01", Legs: []hvCheckLMLeg{{From: "HV-HOST01", To: "HV-HOST02", Error: "APP01 is still on HV-HOST01: the live migration did not complete.", Event: "Live migration of 'Virtual Machine APP01' failed. Virtual machine migration operation for 'APP01' failed at migration destination 'HV-HOST02'. The virtual machine cannot be moved to the destination computer. The hardware on the destination computer is not compatible with the hardware requirements of this virtual machine. ... processor"}}}
	got = hvCheckLiveMigration(in)
	if len(got) != 1 || got[0].Status != hvCheckFail || !strings.Contains(strings.Join(got[0].Evidence, " "), "processor compatibility") {
		t.Fatalf("failure %+v", got)
	}
	for text, want := range map[string]string{
		"Could not find Ethernet switch 'SETswitch'":                  "virtual switch",
		"The key protector could not be unwrapped":                    "Shielded VM",
		"Failed to authenticate the connection at the source host":    "sign in",
		"The operation timed out while connecting to the destination": "live migration networks",
	} {
		if !strings.Contains(hvCheckLMExplain(text), want) {
			t.Errorf("%q explained as %q", text, hvCheckLMExplain(text))
		}
	}
	if hvCheckDecodeLM(json.RawMessage("null")) != nil || hvCheckDecodeLM(nil) != nil {
		t.Fatal("empty output decoded")
	}
}
