package main

import (
	"os"
	"strings"
	"testing"
)

func TestHVBuildISCSIStateFromTheRead(t *testing.T) {
	stopped := &hvBuildISCSIService{Present: true, Status: "Stopped", StartType: "Manual"}
	running := &hvBuildISCSIService{Present: true, Status: "Running", StartType: "Automatic"}
	cases := []struct {
		name            string
		read            hvBuildISCSIRead
		state, expected string
		warns           bool
	}{
		{"service stopped, no port", hvBuildISCSIRead{Service: stopped, DNSHostName: "HV02", Computer: "HV02", Domain: "corp.example.com", PartOfDomain: true}, hvBuildISCSIStopped, "iqn.1991-05.com.microsoft:hv02.corp.example.com", false},
		{"service running, port present", hvBuildISCSIRead{Service: running, PortFound: true, Initiator: "iqn.1991-05.com.microsoft:hv02.corp.example.com", Computer: "HV02"}, hvBuildISCSINamed, "", false},
		{"service running, no port", hvBuildISCSIRead{Service: running, Computer: "HV02"}, hvBuildISCSINoPort, "", true},
		{"Get-InitiatorPort throws", hvBuildISCSIRead{Service: running, PortError: "Access is denied.", Computer: "HV02"}, hvBuildISCSIError, "", true},
		{"service stopped and Get-InitiatorPort throws", hvBuildISCSIRead{Service: stopped, PortError: "The service is not running.", Computer: "HV02"}, hvBuildISCSIStopped, "iqn.1991-05.com.microsoft:hv02", false},
		{"no service", hvBuildISCSIRead{Service: &hvBuildISCSIService{}, Computer: "HV02"}, hvBuildISCSIMissing, "", true},
	}
	for _, c := range cases {
		state, expected, warning := hvBuildISCSIState(c.read)
		if state != c.state || expected != c.expected || (warning != "") != c.warns {
			t.Errorf("%s: state %q expected %q warning %q", c.name, state, expected, warning)
		}
		if c.state == hvBuildISCSIError && !strings.Contains(warning, "Access is denied.") {
			t.Errorf("%s: the error is not in the warning: %q", c.name, warning)
		}
	}
}

func TestHVBuildExpectedInitiatorNameFollowsMicrosoftsDefault(t *testing.T) {
	if got := hvBuildExpectedIQN("HV-NODE02", "HV-NODE02", "Corp.Example.COM", true); got != "iqn.1991-05.com.microsoft:hv-node02.corp.example.com" {
		t.Fatalf("domain-joined node: %q", got)
	}
	if got := hvBuildExpectedIQN("HV-NODE02", "HV-NODE02", "WORKGROUP", false); got != "iqn.1991-05.com.microsoft:hv-node02" {
		t.Fatalf("workgroup node: %q", got)
	}
	if got := hvBuildExpectedIQN("", "HV-NODE03", "corp.example.com", true); got != "iqn.1991-05.com.microsoft:hv-node03.corp.example.com" {
		t.Fatalf("computer name fallback: %q", got)
	}
	for _, got := range []string{hvBuildExpectedIQN("Hv01", "", "Ex.Com", true), hvBuildExpectedIQN("HV01", "", "", false)} {
		if got != strings.ToLower(got) || !strings.HasPrefix(got, hvBuildMicrosoftIQNPrefix) || !hvBuildIQNPattern.MatchString(got) {
			t.Fatalf("%q is not a lower-case Microsoft name", got)
		}
	}
}

func TestHVBuildISCSIServiceStepIsOneChangeOnOneNode(t *testing.T) {
	plan := hvBuildFieldPlan(t)
	if plan.Storage.Kind != "iscsi" {
		t.Fatalf("storage kind %q", plan.Storage.Kind)
	}
	node := plan.Nodes[1].Name
	id := hvBuildISCSIStepPrefix + node
	for _, step := range hvBuildSteps(plan) {
		if strings.HasPrefix(step.ID, hvBuildISCSIStepPrefix) {
			t.Fatal("the per-node iSCSI step is in the plan's step list")
		}
	}
	step, ok := hvBuildStepByID(plan, id)
	if !ok || step.Missing != "" {
		t.Fatalf("step %+v %v", step, ok)
	}
	computers := hvBuildStepComputers(plan, step)
	if len(computers) != 1 || computers[0] != node {
		t.Fatalf("the step runs on %v, not only %s", computers, node)
	}
	script, err := hvBuildScript(plan, id, node)
	if err != nil {
		t.Fatal(err)
	}
	body := strings.TrimPrefix(script, hvBuildPrelude+hvBuildStoragePrelude)
	if n := strings.Count(body, "Plan-Change "); n != 1 {
		t.Fatalf("the step lists %d changes", n)
	}
	if !strings.Contains(body, "Plan-Change '"+hvBuildISCSIStartText+"' { Set-Service -Name MSiSCSI -StartupType Automatic; Start-Service -Name MSiSCSI }") {
		t.Fatalf("the change is not the service start:\n%s", body)
	}
	if !strings.Contains(body, "already running and starts automatically. Nothing to change.") {
		t.Fatal("a running service is not left alone")
	}
	if _, err := hvBuildScript(plan, id, plan.Nodes[0].Name); err == nil {
		t.Fatal("the step was written for another node")
	}
	if _, ok := hvBuildStepByID(plan, hvBuildISCSIStepPrefix+"NOT-A-NODE"); ok {
		t.Fatal("a computer outside the plan got the step")
	}
	fc := plan
	fc.Storage.Kind = "fc"
	if step, _ := hvBuildStepByID(fc, id); step.Missing == "" {
		t.Fatal("a Fibre Channel plan offers the iSCSI service step")
	}
}

func TestHVBuildReadNodesNeverStartsOrChangesAService(t *testing.T) {
	data, err := os.ReadFile("Build-HyperVHost.ps1")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	// Changes come only from the step scripts Go writes; the engine's read
	// blocks must not change anything.
	for _, forbidden := range []string{"Start-Service", "Set-Service", "Restart-Service", "Stop-Service", "Set-InitiatorPort", ".StartService(", ".ChangeStartMode(", "sc.exe", "net start"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("Build-HyperVHost.ps1 contains %s", forbidden)
		}
	}
	if !strings.Contains(text, "iscsiService") || !strings.Contains(text, "iscsiError") {
		t.Fatal("the read does not report the iSCSI service and error")
	}
}

func TestHVBuildStorageStepSaysTheServiceIsAlreadyRunning(t *testing.T) {
	plan := hvBuildFieldPlan(t)
	script, err := hvBuildScript(plan, "storage", plan.Nodes[0].Name)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(script, "elseif ($service.State -eq 'Running') {\n    Note 'The Microsoft iSCSI Initiator service is already running.'") {
		t.Fatal("the storage step does not report a running service")
	}
}
