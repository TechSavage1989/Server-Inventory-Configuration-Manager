package main

import (
	"encoding/base64"
	"errors"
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
	// The guest must write where the host reads: the Guest key arrives as
	// GuestExchangeItems; a value under Auto never reaches the host.
	if !strings.Contains(runner, `HKLM:\SOFTWARE\Microsoft\Virtual Machine\Guest'`) || strings.Contains(runner, `Virtual Machine\Auto`) {
		t.Fatal("the runner does not report through the guest data exchange key")
	}
	if !strings.Contains(poll, "GuestExchangeItems") || !strings.Contains(poll, "GuestIntrinsicExchangeItems") {
		t.Fatal("the poll does not read the guest's data exchange items")
	}
	if !strings.Contains(runner, "$report.running = $true; Send-Report") {
		t.Fatal("the runner does not report that it started")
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
	if _, _, _, ok := guestOfflineResult(`{"run":"0123456789abcdef","ok":false,"running":true,"cleaned":false}`, run); ok {
		t.Fatal("the started report was taken as the result")
	}
	if !guestOfflineStarted(`{"run":"0123456789abcdef","running":true}`, run) || guestOfflineStarted(`{"run":"ffffffffffffffff","running":true}`, run) || guestOfflineStarted(`{"run":"0123456789abcdef","ok":true}`, run) {
		t.Fatal("the started report was not recognised")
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

func TestOfflineFixupRefusesAVMWhoseWindowsIsNotRunning(t *testing.T) {
	script := guestOfflineStageScript(guestOfflineInput{VMID: "11111111-2222-3333-4444-555555555555", VMName: "DESK01", Run: "r1", Engine: []byte("x"), Plan: []byte(`{"adapters":[]}`), ShutdownMinutes: 10, Report: "Write-Output (%s)"})
	for _, want := range []string{"$vm.Heartbeat -notmatch '^Ok'", "$of.noWindows = $true", "NonInteractive", "SrtTrail.txt", "$of.repairLog"} {
		if !strings.Contains(script, want) {
			t.Fatalf("the stage script lacks %q", want)
		}
	}
	if strings.Index(script, "Heartbeat -notmatch") > strings.Index(script, "Hyper-V\\Stop-VM") {
		t.Fatal("the heartbeat must be checked before Stop-VM")
	}
	if strings.Contains(script, "-TurnOff") || strings.Contains(script, "Stop-VM -VM $vm -Force") {
		t.Fatal("the fix-up must never turn a VM off")
	}
}

func TestOfflineRepairCauseReadsStartupRepairsOwnWords(t *testing.T) {
	log := "Startup Repair diagnosis and repair log\r\n---------------------------\r\nNumber of repair attempts: 1\r\n\r\nSession details\r\n---------------------------\r\nSystem Disk = \\Device\\Harddisk0\r\n\r\nRoot cause found:\r\n---------------------------\r\nBoot critical file c:\\windows\\system32\\drivers\\vsepflt.sys is corrupt.\r\n\r\nRepair action: File repair\r\nResult: Failed. Error code =  0x2\r\n"
	if got := guestOfflineRepairCause(log); got != `Boot critical file c:\windows\system32\drivers\vsepflt.sys is corrupt.` {
		t.Fatalf("cause = %q", got)
	}
	if got := guestOfflineRepairCause("Root cause found:\n---------------------------\nNo root cause found.\n"); got != "No root cause found." {
		t.Fatalf("cause = %q", got)
	}
	if guestOfflineRepairCause("nothing here") != "" {
		t.Fatal("a log without a root cause gives none")
	}
}

func TestGuestNotOnHostErrorSaysWhichNodeToPick(t *testing.T) {
	raw := errors.New(`Hyper-V was unable to find a virtual machine with name "MCHCAI".`)
	got := guestNotOnHostError(guestTarget{Mode: "direct", VM: "MCHCAI"}, "HV-HOST01", raw).Error()
	if !strings.Contains(got, "MCHCAI is not on this Hyper-V host (HV-HOST01)") || !strings.Contains(got, "connected Hyper-V host or cluster") {
		t.Fatal(got)
	}
	if got := guestNotOnHostError(guestTarget{Mode: "hostdirect", VM: "MCHCAI", Host: "HV-HOST01"}, "", raw).Error(); !strings.Contains(got, "is not on HV-HOST01") {
		t.Fatal(got)
	}
	other := errors.New("access is denied")
	if guestNotOnHostError(guestTarget{Mode: "direct", VM: "x"}, "", other) != other || guestNotOnHostError(guestTarget{Mode: "winrm"}, "", raw) != raw {
		t.Fatal("an unrelated error was changed")
	}
}
