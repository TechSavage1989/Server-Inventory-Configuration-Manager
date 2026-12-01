package main

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"
)

// mbLOFakeTarget answers FindLeftover with info until DeleteNewVM removes it.
type mbLOFakeTarget struct {
	*mbRBFakeTarget
	lmu   sync.Mutex
	info  mbLeftoverInfo
	finds int
}

func (f *mbLOFakeTarget) FindLeftover(ctx context.Context, plan *mbPlan, vm *mbVM) (mbLeftoverInfo, error) {
	f.lmu.Lock()
	defer f.lmu.Unlock()
	f.finds++
	return f.info, nil
}

func (f *mbLOFakeTarget) DeleteNewVM(ctx context.Context, plan *mbPlan, vm *mbVM, id, name, host string, copies []string, log func(string)) error {
	if err := f.mbRBFakeTarget.DeleteNewVM(ctx, plan, vm, id, name, host, copies, log); err != nil {
		return err
	}
	f.lmu.Lock()
	f.info = mbLeftoverInfo{Host: host}
	f.lmu.Unlock()
	return nil
}

func mbLOOurs(name string) mbLeftoverInfo {
	return mbLeftoverInfo{Found: true, Count: 1, ID: "aaaaaaaa-1111-2222-3333-444444444444", Name: name, State: "Off", Host: "HV02",
		Notes:       "Moved from VMware by Server Inventory and Migration Manager on 2026-11-30.",
		Created:     "2026-11-30T22:17:20Z",
		Disks:       []mbLeftoverDisk{{Path: `D:\Copies\` + name + `\disk1_ABC.avhdx`, OnCopy: true}},
		Checkpoints: []string{"SIMM before first start"}}
}

func TestJudgeLeftoverOnlyCleansItsOwnOffVM(t *testing.T) {
	plan := &mbPlan{Name: "P"}
	vm := &mbVM{Name: "app01"}
	now := time.Date(2026, 11, 30, 23, 0, 0, 0, time.UTC)
	if lo := mbJudgeLeftover(plan, vm, mbLeftoverInfo{Host: "HV02"}, now); lo != nil {
		t.Fatalf("nothing found but %+v", lo)
	}
	lo := mbJudgeLeftover(plan, vm, mbLOOurs("app01"), now)
	if lo == nil || !lo.Ours || !lo.CanClean || lo.Direct || !strings.Contains(lo.Why, "nothing was changed") {
		t.Fatalf("ours %+v", lo)
	}
	cases := map[string]func(i *mbLeftoverInfo){
		"not ours":   func(i *mbLeftoverInfo) { i.Notes = "Production SQL" },
		"other disk": func(i *mbLeftoverInfo) { i.Disks = append(i.Disks, mbLeftoverDisk{Path: `E:\other.vhdx`}) },
		"no disks":   func(i *mbLeftoverInfo) { i.Disks = nil },
		"running":    func(i *mbLeftoverInfo) { i.State = "Running" },
		"two":        func(i *mbLeftoverInfo) { i.Count = 2 },
		"elsewhere":  func(i *mbLeftoverInfo) { i.Found, i.Elsewhere = false, "HV01" },
	}
	for name, change := range cases {
		info := mbLOOurs("app01")
		change(&info)
		lo := mbJudgeLeftover(plan, vm, info, now)
		if lo == nil || lo.CanClean || lo.Why == "" || lo.Detail == "" {
			t.Fatalf("%s: %+v", name, lo)
		}
	}
	// The recorded ID is enough without notes; a disk that is a copy itself
	// asks for the copies to be checked.
	info := mbLOOurs("app01")
	info.Notes = ""
	info.Disks = []mbLeftoverDisk{{Path: `D:\Copies\app01\disk1.vhdx`, Copy: true}}
	vm.HyperVID = strings.ToUpper(info.ID)
	if lo := mbJudgeLeftover(plan, vm, info, now); lo == nil || !lo.CanClean || !lo.Direct || !strings.Contains(lo.Detail, "recorded") {
		t.Fatalf("recorded %+v", lo)
	}
}

// A leftover VM stops the cutover before the source is touched, is not a
// failure and is not retried; Clean up and cut over again removes it and
// cuts over.
func TestLeftoverVMStopsTheCutoverAndCleanUpCutsOver(t *testing.T) {
	fake := &mbFakeTarget{}
	target := &mbLOFakeTarget{mbRBFakeTarget: &mbRBFakeTarget{mbFakeTarget: fake}, info: mbLOOurs("app01")}
	runner, now := mbTestRunner(t, fake)
	runner.target = target
	plan, _ := runner.Create("Wave 1", "vc.example.com", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2}, mbVMs("app01"))
	runner.Sweep()
	_ = runner.ScheduleCutover(plan.ID, []string{"vm-app01"}, *now)
	runner.Sweep()
	runner.mu.Lock()
	p, _ := runner.planLocked(plan.ID)
	vm := *mbFindVM(p, "vm-app01")
	runner.mu.Unlock()
	if len(fake.cutovers) != 0 || len(fake.created) != 0 {
		t.Fatalf("the source was touched: %v %v", fake.cutovers, fake.created)
	}
	if vm.State != mbReady || vm.Error != "" || vm.Failures != 0 || !vm.CutoverAt.IsZero() || vm.Leftover == nil || !vm.Leftover.CanClean {
		t.Fatalf("vm %+v leftover %+v", vm, vm.Leftover)
	}
	plans, _, _ := runner.View()
	row := asPlanRow(plans[0], plans[0].VMs[0], *now)
	if row.State != asFailed || row.Leftover == nil || !strings.Contains(row.Reason, "earlier cutover left") {
		t.Fatalf("row %+v", row)
	}
	// Not tried again by itself.
	runner.Sweep()
	if len(fake.cutovers) != 0 {
		t.Fatal("the cutover was retried by itself")
	}

	if err := runner.BeginLeftoverCleanup(plan.ID, "vm-app01"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		fake.mu.Lock()
		done := len(fake.created) == 1
		fake.mu.Unlock()
		if done {
			break
		}
		if time.Now().After(deadline) {
			runner.mu.Lock()
			t.Fatalf("not cut over: %+v %+v", mbFindVM(p, "vm-app01"), mbFindVM(p, "vm-app01").Leftover)
		}
		time.Sleep(10 * time.Millisecond)
	}
	runner.mu.Lock()
	got := *mbFindVM(p, "vm-app01")
	runner.mu.Unlock()
	if got.State != mbDone || got.Leftover != nil || len(target.deleted) != 1 || len(target.rescanned) != 0 {
		t.Fatalf("vm %+v deleted %v rescanned %v", got, target.deleted, target.rescanned)
	}
}

// A VM this application did not make is never removed.
func TestLeftoverCleanUpNeverRemovesAnotherVM(t *testing.T) {
	fake := &mbFakeTarget{}
	info := mbLOOurs("app01")
	info.Notes = "Someone else's VM"
	target := &mbLOFakeTarget{mbRBFakeTarget: &mbRBFakeTarget{mbFakeTarget: fake}, info: info}
	runner, now := mbTestRunner(t, fake)
	runner.target = target
	plan, _ := runner.Create("Wave 1", "vc", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2}, mbVMs("app01"))
	runner.Sweep()
	if err := runner.BeginLeftoverCleanup(plan.ID, "vm-app01"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		runner.mu.Lock()
		p, _ := runner.planLocked(plan.ID)
		lo := mbFindVM(p, "vm-app01").Leftover
		var step, failed string
		if lo != nil {
			step, failed = lo.Step, lo.Error
		}
		runner.mu.Unlock()
		if step == "" && failed != "" {
			if !strings.Contains(failed, "did not make") {
				t.Fatalf("error %q", failed)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the clean-up did not stop")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(target.deleted) != 0 || len(fake.cutovers) != 0 {
		t.Fatalf("deleted %v cutovers %v", target.deleted, fake.cutovers)
	}
}

// Check again clears a name-taken failure once the VM is gone.
func TestCheckLeftoverClearsANameTakenFailure(t *testing.T) {
	fake := &mbFakeTarget{}
	target := &mbLOFakeTarget{mbRBFakeTarget: &mbRBFakeTarget{mbFakeTarget: fake}}
	runner, now := mbTestRunner(t, fake)
	runner.target = target
	plan, _ := runner.Create("Wave 1", "vc", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2}, mbVMs("app01"))
	runner.Sweep()
	runner.mu.Lock()
	p, _ := runner.planLocked(plan.ID)
	vm := mbFindVM(p, "vm-app01")
	vm.State, vm.Error = mbFailed, "a VM named app01 now exists on the Hyper-V host; nothing was shut down"
	vm.Leftover = &mbLeftover{Name: "app01", Why: "x"}
	runner.mu.Unlock()
	lo, err := runner.CheckLeftover(context.Background(), plan.ID, "vm-app01")
	if err != nil || lo != nil {
		t.Fatalf("%+v %v", lo, err)
	}
	runner.mu.Lock()
	defer runner.mu.Unlock()
	if vm.State != mbReady || vm.Error != "" || vm.Leftover != nil {
		t.Fatalf("%+v", vm)
	}
}

func TestLeftoverParseReadsTheLastAnswer(t *testing.T) {
	info, err := mbLeftoverParse([]string{"noise", mbLOPrefix + `{"found":true,"count":1,"id":"x","state":"Off","disks":[{"path":"a.avhdx","onCopy":true}]}`, ""})
	if err != nil || !info.Found || info.ID != "x" || len(info.Disks) != 1 || !info.Disks[0].OnCopy {
		t.Fatalf("%+v %v", info, err)
	}
	if _, err := mbLeftoverParse([]string{"nothing"}); err == nil {
		t.Fatal("no answer was accepted")
	}
	s := mbLeftoverFindScript("APP'01", []string{`D:\c\disk1.vhdx`}, "[Console]::Out.WriteLine(%s)")
	for _, bad := range []string{"Remove-", "Stop-VM", "Set-VM", "Merge-"} {
		if strings.Contains(s, bad) {
			t.Fatalf("the find script changes things: %s", bad)
		}
	}
	if !strings.Contains(s, "'APP''01'") {
		t.Fatal("the name is not quoted")
	}
}
