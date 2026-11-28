package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The fix-up board survives a restart (2026-11-28: after the update to
// 3.3.3, MATCHC-DC02's row said Done although its fix-up had failed), and a
// fix-up still running when the application closed is marked failed.
func TestGuestFixBoardIsSavedAndInterruptedFixUpsAreFailed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "VMware", "fixups.json")
	var board guestFixBoard
	if err := board.Open(path); err != nil {
		t.Fatal(err)
	}
	started := time.Date(2026, 11, 28, 8, 45, 0, 0, time.UTC)
	board.Set(guestFixStatus{VM: "DC02", HyperVID: "11111111-2222-3333-4444-555555555555", State: guestFixFailed, Message: "DC02 was not fixed up: no answer.", Started: started})
	board.Set(guestFixStatus{VM: "APP01", State: guestFixWaiting, Message: "Waiting for Windows in APP01 to start.", Started: started})
	board.Update("APP01", guestFixRunning, "Windows answers; fixing up APP01.")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "fixing up APP01") || strings.Contains(strings.ToLower(string(data)), "password") {
		t.Fatalf("saved board: %s", data)
	}

	var again guestFixBoard
	if err := again.Open(path); err != nil {
		t.Fatal(err)
	}
	if f := again.Get("dc02"); f == nil || f.State != guestFixFailed || f.HyperVID == "" {
		t.Fatalf("a failed fix-up must still read failed after a restart: %+v", f)
	}
	f := again.Get("APP01")
	if f == nil || f.State != guestFixFailed || !strings.Contains(f.Message, "stopped when this application closed") || f.Finished.IsZero() {
		t.Fatalf("a fix-up running at close must read failed: %+v", f)
	}
	if again.Busy() {
		t.Fatal("nothing runs after a restart, so closing and updates must not wait")
	}
	data, _ = os.ReadFile(path)
	if strings.Contains(string(data), `"state": "running"`) {
		t.Fatalf("the interrupted state must be saved too: %s", data)
	}
}

func TestGuestFixBoardOpenWithoutAFileStartsEmpty(t *testing.T) {
	var board guestFixBoard
	if err := board.Open(filepath.Join(t.TempDir(), "fixups.json")); err != nil {
		t.Fatal(err)
	}
	if len(board.List()) != 0 {
		t.Fatal("an empty board was expected")
	}
}

// A VM with no log file of its own gets what this computer still records,
// never an empty dialog (MATCHC-DC02 was cut over by 3.3.2).
func TestVMLogHistoryShowsWhatIsRecordedForAVMWithNoLogFile(t *testing.T) {
	cut := time.Date(2026, 11, 28, 8, 45, 0, 0, time.UTC)
	plans := []mbPlanView{{Name: "Migration 1", VMs: []mbVMView{{mbVM: mbVM{Name: "DC02", State: mbDone, Rounds: 7, LastSync: cut, CutOver: cut, HyperVID: "11111111-2222-3333-4444-555555555555",
		Notes: []string{"The old VM's 1 network adapter(s) were set to not connect."}}}}}}
	fix := &guestFixStatus{VM: "DC02", State: guestFixFailed, Message: "DC02 was not fixed up.", Started: cut}
	text := vmLogHistory("DC02", plans, fix, "2026-11-28 03:44:00 Plan: DC02 cutover starts.\n2026-11-28 03:44:01 Plan: APP01 synced.")
	for _, want := range []string{"No log file has been kept for DC02", "Migration plan Migration 1: state done, 7 copy round(s).", "Cut over. New Hyper-V VM ID 1111", "network adapter(s)", "Fix-up: failed. DC02 was not fixed up.", "DC02 cutover starts"} {
		if !strings.Contains(text, want) {
			t.Errorf("history lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "APP01") {
		t.Errorf("lines about other VMs must stay out:\n%s", text)
	}
	if empty := vmLogHistory("NEW01", nil, nil, ""); !strings.Contains(empty, "Nothing else about NEW01 is recorded") {
		t.Errorf("unknown VM: %s", empty)
	}
}

// A cut-over row is never flagged for its copy's age, and a VM whose name
// says it was already migrated is not offered as Not configured.
func TestAllServersCutOverRowsHaveNoSyncAgeAndMigratedVMsAreLeftOut(t *testing.T) {
	now := time.Date(2026, 11, 28, 17, 29, 0, 0, time.UTC)
	in := asTestInput(now)
	in.Plans[0].VMs = append(in.Plans[0].VMs, mbVMView{mbVM: mbVM{ID: "vm-40", Name: "DC02", Wave: 1, State: mbDone, Seeded: true, LastSync: now.Add(-9 * time.Hour), CutOver: now.Add(-9 * time.Hour)}})
	in.Inventory.VMs = append(in.Inventory.VMs, vmMachine{ID: "vm-41", Name: "MATCHC-Print - MIGRATED! Do not power on", PowerState: "poweredOff"}, vmMachine{ID: "vm-40", Name: "DC02"})
	rows, _ := asBuild(in)
	byName := asByName(rows)
	dc := byName["DC02"]
	if dc.State != asCutOver || dc.LagSeconds != -1 || dc.LimitMins != 0 || dc.Overdue {
		t.Fatalf("cut-over row: %+v", dc)
	}
	if _, ok := byName["MATCHC-Print - MIGRATED! Do not power on"]; ok {
		t.Fatal("an already migrated VM must not be listed as Not configured")
	}
	if byName["NEW01"].State != asNotConfigured {
		t.Fatal("other VMs nothing moves stay listed")
	}
}

// Prepare and fix up's VM list puts the VMs this application cut over
// first, newest first, then the host's VMs, each name once.
func TestGuestVMChoicesListCutOverVMsFirst(t *testing.T) {
	early, late := time.Date(2026, 11, 27, 3, 0, 0, 0, time.UTC), time.Date(2026, 11, 28, 3, 45, 0, 0, time.UTC)
	plans := []mbPlanView{
		{Name: "Here", VMs: []mbVMView{
			{mbVM: mbVM{Name: "DC02", State: mbDone, HyperVID: "id-dc02", CutOver: late}},
			{mbVM: mbVM{Name: "APP01", State: mbReady}},
		}},
		{Name: "Remote", Settings: mbSettings{RemoteHost: "hv-cluster", Node: "HV02"}, VMs: []mbVMView{{mbVM: mbVM{Name: "FAR01", State: mbDone, HyperVID: "id-far", CutOver: late}}}},
	}
	fixes := []guestFixStatus{{VM: "OLD01", HyperVID: "id-old", State: guestFixDone, Started: early}, {VM: "DC02", HyperVID: "id-dc02", State: guestFixFailed, Started: late}}
	host := []guestVMChoice{{Name: "zeta", State: "Running"}, {Name: "dc02", ID: "id-dc02", State: "Running"}, {Name: "Alpha", State: "Off"}}
	got := guestVMChoices(host, plans, fixes, false)
	names := []string{}
	for _, c := range got {
		names = append(names, c.Name)
	}
	if strings.Join(names, ",") != "DC02,OLD01,Alpha,zeta" {
		t.Fatalf("order: %v", names)
	}
	if got[0].Via != "Migration plan Here" || got[0].Fix != guestFixFailed || got[0].State != "Running" || got[1].Via != "Move VMs" {
		t.Fatalf("labels: %+v", got[:2])
	}
	remote := guestVMChoices([]guestVMChoice{{Name: "B1", Host: "HV01"}}, plans, fixes, true)
	if len(remote) != 2 || remote[0].Name != "FAR01" || remote[0].Host != "HV02" {
		t.Fatalf("remote: %+v", remote)
	}
}

func TestManualFixUpStepsAndMarkByHandUpdateTheStatus(t *testing.T) {
	board := &guestFixBoard{}
	path := filepath.Join(t.TempDir(), "fixups.json")
	if err := board.Open(path); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	board.Set(guestFixStatus{VM: "MATCHC-DC02", HyperVID: "6f1c7a3e-1b2c-4d5e-8f90-0a1b2c3d4e51", State: guestFixFailed, Message: guestFixInterrupted("MATCHC-DC02"), Started: at})
	// Status and capture do not count; an unknown step is refused.
	if board.NoteManual("MATCHC-DC02", "status", "Read.", at) || board.NoteManual("MATCHC-DC02", "capture", "x", at) {
		t.Fatal("a read step was recorded")
	}
	// Another step is listed and leaves the state failed.
	if !board.NoteManual("MATCHC-DC02", "remove-tools", "VMware Tools was removed.", at.Add(time.Minute)) {
		t.Fatal("remove-tools not recorded")
	}
	if got := board.Get("matchc-dc02"); got.State != guestFixFailed || len(got.Steps) != 1 || got.Via != "Prepare and fix up" || !strings.Contains(got.Message, "Mark as fixed up") {
		t.Fatalf("after tools %+v", got)
	}
	// Putting the IP settings back marks it done, and survives a restart.
	board.NoteManual("MATCHC-DC02", "apply", "Put back the IP settings.", at.Add(2*time.Minute))
	again := &guestFixBoard{}
	if err := again.Open(path); err != nil {
		t.Fatal(err)
	}
	got := again.Get("MATCHC-DC02")
	if got.State != guestFixDone || len(got.Steps) != 2 || got.HyperVID == "" || !strings.Contains(got.Message, "ip settings") {
		t.Fatalf("after apply %+v", got)
	}
	// A VM with no record gets one; running fix-ups are left alone.
	board.NoteManual("APP02", "activate", "Activated.", at)
	if got := board.Get("APP02"); got == nil || got.State != guestFixSkipped {
		t.Fatalf("new %+v", got)
	}
	board.Set(guestFixStatus{VM: "APP03", State: guestFixRunning, Started: at})
	if board.NoteManual("APP03", "apply", "x", at) || board.MarkByHand("APP03", "", "", at) == nil {
		t.Fatal("a running fix-up was overwritten")
	}
	// Mark as fixed up: done, by hand, ID kept.
	if err := board.MarkByHand("APP04", "6f1c7a3e-1b2c-4d5e-8f90-0a1b2c3d4e52", "HV02", at); err != nil {
		t.Fatal(err)
	}
	if got := board.Get("APP04"); got.State != guestFixDone || got.Via != "by hand" || got.Host != "HV02" || got.HyperVID == "" || !strings.HasPrefix(got.Message, "Marked as fixed up by hand") {
		t.Fatalf("mark %+v", got)
	}
	if board.MarkByHand("  ", "", "", at) == nil {
		t.Fatal("an empty name was marked")
	}
}

func TestGuestFixTargetVMNamesOnlyVMs(t *testing.T) {
	board := &guestFixBoard{}
	board.Set(guestFixStatus{VM: "APP01", State: guestFixFailed})
	cases := map[guestTarget]string{
		{Mode: "direct", VM: " DC02 "}:                 "DC02",
		{Mode: "hostdirect", VM: "DC03"}:               "DC03",
		{Mode: "winrm", Computer: "app01.example.com"}: "APP01",
		{Mode: "winrm", Computer: "other.example.com"}: "",
		{Mode: "winrm", Computer: "192.0.2.10"}:        "",
		{Mode: "local"}:                                "",
	}
	for target, want := range cases {
		got := guestFixTargetVM(target, board.Get)
		if !strings.EqualFold(got, want) {
			t.Fatalf("%+v gives %q, want %q", target, got, want)
		}
	}
}

func TestFinishedFixUpRenamesOnlyAnOldVMwareVMNotRenamedYet(t *testing.T) {
	base := rbRecord{ID: "a", Name: "MATCHC-DC02", State: rbStateReady, Source: rbSource{Kind: "vmware", Server: "vc01.example.com", VMID: "vm-42", Name: "MATCHC-DC02"}, New: rbNew{Kind: "hyperv", ID: "x", Name: "MATCHC-DC02"}}
	if rec, why := fxRenameCandidate([]rbRecord{base}, "matchc-dc02"); rec == nil || why != "" || rec.Source.VMID != "vm-42" {
		t.Fatalf("a 3.3.2 cutover is renamed: %v %q", rec, why)
	}
	for name, change := range map[string]func(*rbRecord){
		"renamed at cutover": func(r *rbRecord) { r.Source.NameRecord = `C:\x-name.json` },
		"kept its name":      func(r *rbRecord) { r.Source.KeepName = true },
		"agent job":          func(r *rbRecord) { r.Source.Kind, r.Source.VMID = "agent", "" },
		"rolled back":        func(r *rbRecord) { r.State = rbStateDone },
	} {
		rec := base
		change(&rec)
		if got, why := fxRenameCandidate([]rbRecord{rec}, "MATCHC-DC02"); got != nil || why != "" {
			t.Fatalf("%s: %v %q", name, got, why)
		}
	}
	// A Hyper-V source is renamed too (on its host, through Move-HyperVVM.ps1).
	hyperv := base
	hyperv.Source.Kind, hyperv.Source.VMID = "hyperv", "6f1c7a3e-1b2c-4d5e-8f90-0a1b2c3d4e51"
	if got, _ := fxRenameCandidate([]rbRecord{hyperv}, "MATCHC-DC02"); got == nil {
		t.Fatal("a Hyper-V source was not renamed")
	}
	// The newest cutover decides; an unknown VM is reported.
	older := base
	older.ID, older.Source.NameRecord = "b", ""
	newer := base
	newer.Source.NameRecord = "x"
	if got, _ := fxRenameCandidate([]rbRecord{newer, older}, "MATCHC-DC02"); got != nil {
		t.Fatal("an older record was used")
	}
	if got, why := fxRenameCandidate(nil, "APP09"); got != nil || !strings.Contains(why, "Rename it by hand") {
		t.Fatalf("unknown %q", why)
	}
	// NoteStep replaces the step and keeps the state.
	board := &guestFixBoard{}
	board.Set(guestFixStatus{VM: "MATCHC-DC02", State: guestFixDone, Message: "Fixed up.", Steps: []guestAutoFixStep{{Step: "IP settings", Status: "done"}}})
	board.NoteStep("MATCHC-DC02", guestAutoFixStep{Step: fxRenameStep, Status: "warning", Message: "sign in"})
	board.NoteStep("MATCHC-DC02", guestAutoFixStep{Step: fxRenameStep, Status: "done", Message: "renamed"})
	got := board.Get("MATCHC-DC02")
	if got.State != guestFixDone || len(got.Steps) != 2 || got.Steps[1].Message != "renamed" {
		t.Fatalf("%+v", got)
	}
	board.NoteStep("NOBODY", guestAutoFixStep{Step: fxRenameStep})
	if board.Get("NOBODY") != nil {
		t.Fatal("a step made a status")
	}
}

// Activation never holds a fix-up up (2026-11-28, owner on DESK21-CPA01: "I
// don't want the activation to hold things up or require manual
// intervention"): a VM that could not activate yet is fixed up with a note,
// a board saved by 3.3.3 is worked out again, and activation is checked once
// more after the restart and put on the VM.
func TestActivationIsANoteAndIsCheckedAgainAfterTheRestart(t *testing.T) {
	raw := `{"NetworkOk":true,"Restarting":true,"Steps":[{"Step":"IP settings","Status":"done","Message":"Put back"},{"Step":"Activation","Status":"warning","Message":"Windows could not activate: no internet."},{"Step":"Restart","Status":"done","Message":"Windows restarts in one minute."}]}`
	report, state, err := guestAutoFixParse(json.RawMessage(raw))
	if err != nil || state != guestFixDone {
		t.Fatalf("state %s %v", state, err)
	}
	if report.Steps[1].Status != guestFixStepNote || !strings.Contains(report.Steps[1].Message, "keeps trying") {
		t.Fatalf("activation step: %+v", report.Steps[1])
	}
	if summary := guestFixSummary("CPA01", state, report); !strings.Contains(summary, "not activated yet") {
		t.Fatalf("summary: %s", summary)
	}
	if delay, ok := guestFixActivationCheckAfter(report, state); !ok || delay != 3*time.Minute {
		t.Fatalf("after a restart activation is checked again: %v %v", delay, ok)
	}
	report.Restarting = false
	if delay, ok := guestFixActivationCheckAfter(report, state); !ok || delay != 15*time.Minute {
		t.Fatalf("an activation still to come is checked again: %v %v", delay, ok)
	}
	activated := &guestAutoFixReport{NetworkOk: true, Steps: []guestAutoFixStep{{Step: "Activation", Status: "skipped", Message: "Windows is activated (Retail)."}}}
	if _, ok := guestFixActivationCheckAfter(activated, guestFixDone); ok {
		t.Fatal("an activated VM needs no second check")
	}
	if _, ok := guestFixActivationCheckAfter(report, guestFixFailed); ok {
		t.Fatal("a failed fix-up is not checked again by itself")
	}
	if plan, _ := guestAutoFixPlan(vmMachine{Name: "CPA01"}, guestFixActivationOnly()); !strings.Contains(string(plan), `"activate":true`) || strings.Contains(string(plan), `"network":true`) || strings.Contains(string(plan), `"restart":true`) {
		t.Fatalf("the second check runs activation only: %s", plan)
	}

	// A board saved by 3.3.3 with "Fixed up, check the steps" for activation.
	path := filepath.Join(t.TempDir(), "fixups.json")
	finished := time.Date(2026, 11, 28, 18, 14, 0, 0, time.UTC)
	saved := `[{"vm":"CPA01","via":"PowerShell Direct on this host","state":"warning","message":"CPA01 is fixed up; check the steps marked below.","steps":[{"step":"IP settings","status":"done","message":"DHCP"},{"step":"Activation","status":"warning","message":"Windows could not activate."},{"step":"Restart","status":"done","message":"Windows restarts in one minute."}],"started":"2026-11-28T18:00:00Z","finished":"2026-11-28T18:14:00Z"},` +
		`{"vm":"APP02","via":"PowerShell Direct on this host","state":"warning","message":"APP02 is fixed up; check the steps marked below.","steps":[{"step":"Disks","status":"warning","message":"A disk stayed offline."},{"step":"Activation","status":"warning","message":"Windows could not activate."}],"started":"2026-11-28T18:00:00Z","finished":"2026-11-28T18:14:00Z"}]`
	if err := os.WriteFile(path, []byte(saved), 0o600); err != nil {
		t.Fatal(err)
	}
	var board guestFixBoard
	if err := board.Open(path); err != nil {
		t.Fatal(err)
	}
	cpa := board.Get("CPA01")
	if cpa.State != guestFixDone || !strings.Contains(cpa.Message, "not activated yet") || strings.Contains(cpa.Message, "one minute") {
		t.Fatalf("saved activation warning: %+v", cpa)
	}
	if app := board.Get("APP02"); app.State != guestFixWarning || app.Steps[1].Status != guestFixStepNote {
		t.Fatalf("another warning still asks to check the steps: %+v", app)
	}

	// The second check: a newer fix-up meanwhile is left alone, the answer
	// lands on the VM.
	if board.WithActivation("CPA01", finished.Add(time.Minute), guestAutoFixStep{Step: "Activation", Status: "done", Message: "x"}) {
		t.Fatal("a check for an older fix-up must not change a newer one")
	}
	if !board.WithActivation("CPA01", finished, guestAutoFixStep{Step: "Activation", Status: "done", Message: "Windows activation: Licensed (Retail)."}) {
		t.Fatal("the check result was not recorded")
	}
	cpa = board.Get("CPA01")
	if cpa.State != guestFixDone || !strings.Contains(cpa.Message, "activation are done") || cpa.Steps[len(cpa.Steps)-1].Message != "Windows activation: Licensed (Retail)." {
		t.Fatalf("after the check: %+v", cpa)
	}
	board.WithActivation("CPA01", finished, guestAutoFixStep{Step: "Activation", Status: "warning", Message: "Windows could not activate."})
	if cpa = board.Get("CPA01"); cpa.State != guestFixDone {
		t.Fatalf("a second failed activation is still only a note: %+v", cpa)
	}
}
