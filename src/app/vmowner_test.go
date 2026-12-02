package main

import (
	"context"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestVMOwnerScriptOnlyReadsAndReportsBothWays(t *testing.T) {
	id := "11111111-2222-3333-4444-555555555555"
	for _, report := range []string{"[Console]::Out.WriteLine(%s)", "Write-Output (%s)"} {
		script := vmOwnerScript(id, report)
		if !strings.Contains(script, vmPSQuote(id)) {
			t.Fatal("the VM's ID is not quoted into the script")
		}
		if !strings.Contains(script, strings.Replace(report, "%s", "'"+vmOwnerPrefix+"'", 1)[:12]) {
			t.Fatalf("the answer is not written with %q", report)
		}
		if strings.Contains(script, "%s") {
			t.Fatal("the report pattern was left in the script")
		}
		for _, bad := range []string{"Stop-VM", "Start-VM", "Move-", "Remove-", "Set-", "Add-", "New-", "Invoke-Command", "-TurnOff"} {
			if strings.Contains(script, bad) {
				t.Fatalf("the lookup must only read, but it holds %s", bad)
			}
		}
		if regexp.MustCompile(`(^|[^\\])Get-VM\b`).MatchString(strings.ReplaceAll(script, "-Name Get-VM", "")) {
			t.Fatal("Get-VM must name its module (rule 78)")
		}
	}
}

func TestVMOwnerParse(t *testing.T) {
	answer, err := vmOwnerParse([]string{"noise", vmOwnerPrefix + `{"computer":"HV-HOST02","here":false,"node":"HV-HOST01","state":"Online","cluster":"CL1","error":""}`, ""})
	if err != nil || answer.Node != "HV-HOST01" || answer.Cluster != "CL1" || answer.Here {
		t.Fatalf("parse: %+v %v", answer, err)
	}
	if _, err := vmOwnerParse([]string{"nothing"}); err == nil {
		t.Fatal("no answer must be an error")
	}
	if _, err := vmOwnerParse([]string{vmOwnerPrefix + "{broken"}); err == nil {
		t.Fatal("a broken answer must be an error")
	}
}

func TestVMOwnerCandidatesKeepOrderAndDropRepeats(t *testing.T) {
	got := vmOwnerCandidates([]string{"HV-HOST01.corp.example.com"}, []string{""}, []string{"hv-host01", "HV-HOST02", ""}, []string{"HV-HOST02.corp.example.com", "192.0.2.33"})
	want := []string{"HV-HOST01.corp.example.com", "", "HV-HOST02", "192.0.2.33"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("candidates %q, want %q", got, want)
	}
	if up := vmOwnerUpNodes([]hvRemoteNode{{Name: "A", State: "Up"}, {Name: "B", State: "Down"}, {Name: "C"}}); strings.Join(up, ",") != "A,C" {
		t.Fatalf("up nodes %q", up)
	}
}

func ownerReply(computer string, here bool, node, cluster, errText string) []string {
	j := `{"computer":"` + computer + `","here":` + map[bool]string{true: "true", false: "false"}[here] + `,"node":"` + node + `","state":"Running","cluster":"` + cluster + `","error":"` + errText + `"}`
	return []string{vmOwnerPrefix + j}
}

func TestVMOwnerResolveFindsTheNodeThatRunsTheVMNow(t *testing.T) {
	ctx := context.Background()
	// The recorded node no longer has it; its cluster names the owner.
	asked := []string{}
	result, err := vmOwnerResolve(ctx, "SQL01", []string{"HV-HOST01", "", "HV-HOST02"}, func(_ context.Context, node string) ([]string, error) {
		asked = append(asked, node)
		return ownerReply("HV-HOST01", false, "HV-HOST02", "CL1", ""), nil
	})
	if err != nil || !result.Found || result.Node != "HV-HOST02" || len(asked) != 1 {
		t.Fatalf("cluster answer: %+v %v asked %q", result, err, asked)
	}

	// The recorded node is down: the next computer answers that it holds it.
	result, err = vmOwnerResolve(ctx, "SQL01", []string{"HV-HOST01", "HV-HOST02"}, func(_ context.Context, node string) ([]string, error) {
		if node == "HV-HOST01" {
			return nil, errors.New("WinRM cannot complete the operation")
		}
		return ownerReply("HV-HOST02", true, "", "", ""), nil
	})
	if err != nil || result.Node != "HV-HOST02" || len(result.Failures) != 1 {
		t.Fatalf("down node: %+v %v", result, err)
	}

	// This computer holds it: "" stays "".
	result, err = vmOwnerResolve(ctx, "SQL01", []string{""}, func(context.Context, string) ([]string, error) {
		return ownerReply("HV-HOST01", true, "", "", ""), nil
	})
	if err != nil || !result.Found || result.Node != "" {
		t.Fatalf("this computer: %+v %v", result, err)
	}
	// This computer's cluster names this computer: still "".
	result, _ = vmOwnerResolve(ctx, "SQL01", []string{""}, func(context.Context, string) ([]string, error) {
		return ownerReply("HV-HOST01", false, "hv-host01.corp.example.com", "CL1", ""), nil
	})
	if result.Node != "" {
		t.Fatalf("own name from the cluster must be this computer, got %q", result.Node)
	}

	// Nobody has it: not found, no error, so the step reports the VM gone.
	result, err = vmOwnerResolve(ctx, "SQL01", []string{"A", "B"}, func(context.Context, string) ([]string, error) {
		return ownerReply("X", false, "", "CL1", ""), nil
	})
	if err != nil || result.Found || result.Answered != 2 {
		t.Fatalf("gone: %+v %v", result, err)
	}

	// Nobody answers: a plain message with every reason under Details.
	_, err = vmOwnerResolve(ctx, "SQL01", []string{"A", ""}, func(_ context.Context, node string) ([]string, error) {
		return []string{"Access is denied."}, errors.New("exit status 1")
	})
	var msg *userMsg
	if !errors.As(err, &msg) || !strings.Contains(msg.Say, "SQL01") || !strings.Contains(msg.Details, "A: exit status 1") || !strings.Contains(msg.Details, "this computer: exit status 1") {
		t.Fatalf("unreachable: %v", err)
	}
}

// Every Windows step that acts on a Hyper-V VM by its ID asks where it runs
// when it starts (AGENTS rule 160). New code that acts on a VM should go
// through one of these.
func TestVMStepsAskWhereTheVMRunsNow(t *testing.T) {
	checks := []struct{ file, function, call string }{
		{"guest_remote_windows.go", "func (a *application) runGuestRemoteOptions(", "a.guestTargetOnOwner("},
		{"rollback_windows.go", "func (o *rbWindowsOps) runHyperV(", "a.vmOwnerNode("},
		{"rollback_windows.go", "func (o *rbWindowsOps) StartSource(", "hypervSourceHostNow("},
		{"rollback_windows.go", "func (a *application) hypervMarkSource(", "hypervSourceHostNow("},
		{"rollback_windows.go", "func (a *application) hypervUnmarkSource(", "hypervSourceHostNow("},
		{"tcheckpoint_windows.go", "func (a *application) tcRun(", "runHyperV("},
		{"movebatch_ha_windows.go", "func (t *mbHostTarget) ClusterRole(", "planVMNodeNow("},
		{"movebatch_rollback_windows.go", "func (t *mbHostTarget) DeleteNewVM(", "planVMNodeNow("},
		{"movebatch_diagnose_windows.go", "func (t *mbHostTarget) DiagRead(", "diagNodeNow("},
		{"movebatch_diagnose_windows.go", "func (t *mbHostTarget) DiagTurnOff(", "diagNodeNow("},
		{"movebatch_diagnose_windows.go", "func (t *mbHostTarget) DiagNewIdentity(", "diagNodeNow("},
		{"guest_offline_windows.go", "func (a *application) guestFixHostFor(", "a.vmOwnerNode("},
	}
	for _, c := range checks {
		data, err := os.ReadFile(c.file)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		start := strings.Index(text, c.function)
		if start < 0 {
			t.Fatalf("%s: %s not found", c.file, c.function)
		}
		body := text[start:]
		if end := strings.Index(body[1:], "\nfunc "); end > 0 {
			body = body[:end+1]
		}
		if !strings.Contains(body, c.call) {
			t.Errorf("%s %s must ask where the VM runs now (%s)", c.file, c.function, c.call)
		}
	}
	data, _ := os.ReadFile("tcheckpoint_windows.go")
	if !strings.Contains(string(data), "ID: id, Name: name") {
		t.Error("tcRun must pass the VM's ID so runHyperV can find its node")
	}
}
