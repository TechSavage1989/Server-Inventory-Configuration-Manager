package main

import (
	"encoding/base64"
	"regexp"
	"strings"
	"testing"
)

func guestOfflineTestInput() guestOfflineInput {
	return guestOfflineInput{VMID: "11111111-2222-3333-4444-555555555555", VMName: "o'brien-app", Run: "0123456789abcdef", Engine: []byte("# engine"), Plan: []byte(`{"auto":{},"adapters":[]}`), Capture: []byte("\xef\xbb\xbf{}"), Report: "Write-Output (%s)"}
}

func TestOfflineFixupScriptsQuoteValuesAndChangeNoAccount(t *testing.T) {
	in := guestOfflineTestInput()
	if err := guestOfflineCheck(in); err != nil {
		t.Fatal(err)
	}
	stage := guestOfflineStageScript(in)
	runner := guestOfflineRunnerScript(in.Run)
	poll := guestOfflinePollScript(in.VMID, in.VMName, "Write-Output (%s)")
	for _, want := range []string{"$ofName = 'o''brien-app'", "Hyper-V\\Stop-VM -VM $vm -Confirm:$false", "Dismount-VHD", "Hyper-V\\Start-VM", "{42B5FAAE-6536-11D2-AE5A-0000F87571E3}{40B6664F-4972-11D1-A7CA-0000F87571E3}", "Write-Output ('SIMM-OFFLINE '", "Signature", "BitLocker"} {
		if !strings.Contains(stage, want) {
			t.Fatalf("stage script lacks %q", want)
		}
	}
	// The runner and the command land on the disk as base64 of themselves.
	if !strings.Contains(stage, base64.StdEncoding.EncodeToString([]byte(runner))) || !strings.Contains(stage, base64.StdEncoding.EncodeToString([]byte(guestOfflineCmd))) {
		t.Fatal("the runner or its command is not written")
	}
	all := stage + runner + poll + guestOfflineCmd
	for _, banned := range []string{"-TurnOff", "Remove-VM", "New-LocalUser", "Set-LocalUser", "net user", "net.exe", "Add-LocalGroupMember", "\\config\\SAM", "schtasks", "Register-ScheduledTask", "New-Service", "sc.exe", "EncodedCommand", "Bypass", "Invoke-WmiMethod", "Win32_Process", "CredSSP", "reg.exe load", "vssadmin"} {
		if strings.Contains(all, banned) {
			t.Fatalf("an offline fix-up script contains %q", banned)
		}
	}
	if !strings.Contains(guestOfflineCmd, "-ExecutionPolicy RemoteSigned -File") {
		t.Fatal("the startup command does not use RemoteSigned")
	}
	if !regexp.MustCompile(`Restore-Policy`).MatchString(runner) || !strings.Contains(runner, guestOfflineKVPName) {
		t.Fatal("the runner does not put the policy back or report")
	}
	bad := in
	bad.VMID = "x"
	if guestOfflineCheck(bad) == nil {
		t.Fatal("a bad ID was accepted")
	}
	bad = in
	bad.Plan = []byte("{")
	if guestOfflineCheck(bad) == nil {
		t.Fatal("a bad plan was accepted")
	}
}

func TestOfflineFixupResultFollowsTheGuestsReport(t *testing.T) {
	run := "0123456789abcdef"
	if _, _, _, ok := guestOfflineResult(`{"run":"ffffffffffffffff","ok":true,"net":true,"cleaned":true}`, run); ok {
		t.Fatal("another run's report was taken")
	}
	if _, _, _, ok := guestOfflineResult("", run); ok {
		t.Fatal("no report was taken")
	}
	report, state, message, ok := guestOfflineResult(`{"run":"0123456789abcdef","ok":true,"net":true,"cleaned":true,"steps":[["IP settings","done","Put back 10.0.0.5"],["Activation","warning","Not activated yet"]]}`, run)
	if !ok || message != "" || state != guestFixDone || len(report.Steps) != 2 {
		t.Fatalf("%v %q %q %+v", ok, state, message, report)
	}
	_, state, _, _ = guestOfflineResult(`{"run":"0123456789abcdef","ok":true,"net":false,"cleaned":true}`, run)
	if state != guestFixFailed {
		t.Fatalf("network not put back gave %q", state)
	}
	report, state, _, _ = guestOfflineResult(`{"run":"0123456789abcdef","ok":true,"net":true,"cleaned":false}`, run)
	if state != guestFixWarning || report.Steps[len(report.Steps)-1].Step != "Startup script" {
		t.Fatalf("an uncleaned run gave %q", state)
	}
	_, state, message, _ = guestOfflineResult(`{"run":"0123456789abcdef","ok":false,"error":"boom","cleaned":true}`, run)
	if state != guestFixFailed || message != "boom" {
		t.Fatalf("%q %q", state, message)
	}
	var stage guestOfflineStage
	if err := guestOfflineParse([]string{"noise", `SIMM-OFFLINE {"found":true,"started":true,"disk":"D:\\a.vhdx"}`}, &stage); err != nil || !stage.Started {
		t.Fatalf("%+v %v", stage, err)
	}
	if guestOfflineParse([]string{"nothing"}, &stage) == nil {
		t.Fatal("no answer was accepted")
	}
	if !guestOfflineAccountRefused("The user name or password is incorrect.") || guestOfflineAccountRefused("The VM is off") {
		t.Fatal("account refusal not recognised")
	}
}
