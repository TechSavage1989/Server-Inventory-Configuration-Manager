package main

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type mbRBFakeTarget struct {
	*mbFakeTarget
	mu        sync.Mutex
	deleted   []string
	rescanned [][]string
	deleteErr error
}

func (f *mbRBFakeTarget) DeleteNewVM(ctx context.Context, plan *mbPlan, vm *mbVM, id, name, host string, copies []string, log func(string)) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.deleteErr != nil {
		return f.deleteErr
	}
	f.deleted = append(f.deleted, id+"|"+name)
	return nil
}

func (f *mbRBFakeTarget) RescanCopies(ctx context.Context, plan *mbPlan, vm *mbVM, progress func(int), log func(string)) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rescanned = append(f.rescanned, append([]string(nil), vm.Disks...))
	progress(50)
	return nil
}

func mbWaitRB(t *testing.T, runner *mbRunner, plan, vmID string) mbVM {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		runner.mu.Lock()
		p, _ := runner.planLocked(plan)
		vm := *mbFindVM(p, vmID)
		var rb *mbRollback
		if vm.RolledBack != nil {
			copy := *vm.RolledBack
			rb = &copy
		}
		runner.mu.Unlock()
		if rb != nil && rb.Step == "" {
			vm.RolledBack = rb
			return vm
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the rollback action did not finish")
	return mbVM{}
}

// A rollback shows on the plan VM and in All jobs and servers, holds its
// syncs and cutover, and Migrate again deletes the new VM, rescans the
// copies and syncs again.
func TestRolledBackPlanVMShowsAndMigratesAgain(t *testing.T) {
	fake := &mbFakeTarget{}
	target := &mbRBFakeTarget{mbFakeTarget: fake}
	runner, now := mbTestRunner(t, fake)
	runner.target = target
	againCh := make(chan string, 4)
	runner.onAgain = func(vm string) { againCh <- vm }
	plan, _ := runner.Create("Wave 1", "vc.example.com", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2}, mbVMs("app01"))
	runner.Sweep()
	_ = runner.ScheduleCutover(plan.ID, []string{"vm-app01"}, *now)
	runner.Sweep()
	runner.mu.Lock()
	p, _ := runner.planLocked(plan.ID)
	vm := mbFindVM(p, "vm-app01")
	if vm.State != mbDone || vm.HyperVID == "" {
		runner.mu.Unlock()
		t.Fatalf("not cut over: %+v", vm)
	}
	newID := vm.HyperVID
	runner.mu.Unlock()

	if runner.MarkRolledBack("Other plan", newID, "app01", "", "x", false, *now) {
		t.Fatal("another plan's rollback was taken")
	}
	if !runner.MarkRolledBack("wave 1", newID, "app01", "HV02", "app01 is rolled back.", false, *now) {
		t.Fatal("the plan VM was not found")
	}
	plans, _, _ := runner.View()
	row := asPlanRow(plans[0], plans[0].VMs[0], *now)
	if row.State != asRolledBack || !strings.Contains(row.Reason, "Migrate again") || len(row.Actions) != 0 {
		t.Fatalf("row %+v", row)
	}
	if row.RolledBack == nil || row.RolledBack.NewID != newID || row.Percent != -1 {
		t.Fatalf("the row does not carry the rollback: %+v", row)
	}
	// While Migrate again checks the copies, All jobs and servers shows the
	// same step and progress as the plan row.
	busy := plans[0].VMs[0]
	rb := *busy.RolledBack
	rb.Step, rb.Percent = mbRBStepAgain, 40
	busy.RolledBack = &rb
	if row := asPlanRow(plans[0], busy, *now); row.RolledBack == nil || row.RolledBack.Step != mbRBStepAgain || row.Percent != 40 {
		t.Fatalf("the running step is not on the row: %+v", row)
	}
	if plans[0].VMs[0].RolledBack.Step != "" {
		t.Fatal("the row changed the plan's rollback")
	}
	runner.mu.Lock()
	if why := mbCanCutOver(mbFindVM(p, "vm-app01")); !strings.Contains(why, "rolled back") {
		t.Fatalf("cutover allowed: %q", why)
	}
	runner.mu.Unlock()
	if err := runner.BeginHA(plan.ID, "vm-app01", true); err == nil {
		t.Fatal("a rolled-back VM was made highly available")
	}

	if err := runner.BeginRollbackAction(plan.ID, "vm-app01", true); err != nil {
		t.Fatal(err)
	}
	got := mbWaitRB(t, runner, plan.ID, "vm-app01")
	if got.RolledBack.Error != "" || got.RolledBack.Again.IsZero() || got.RolledBack.Deleted.IsZero() {
		t.Fatalf("rollback %+v", got.RolledBack)
	}
	if got.State != mbReady || got.HyperVID != "" || !got.SyncNow || !got.Seeded {
		t.Fatalf("vm %+v", got)
	}
	if len(target.deleted) != 1 || target.deleted[0] != newID+"|app01" || len(target.rescanned) != 1 {
		t.Fatalf("deleted %v rescanned %v", target.deleted, target.rescanned)
	}
	// onAgain runs just after the VM is updated, so wait for it.
	select {
	case again := <-againCh:
		if again != "app01" {
			t.Fatalf("the fix-up board was told about %q", again)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the fix-up board was not told")
	}
	plans, _, _ = runner.View()
	if row := asPlanRow(plans[0], plans[0].VMs[0], *now); row.State == asRolledBack {
		t.Fatalf("still rolled back: %+v", row)
	}
	if err := runner.BeginRollbackAction(plan.ID, "vm-app01", true); err == nil {
		t.Fatal("Migrate again ran twice")
	}
}

// Delete the new VM alone keeps the VM rolled back; a failure is kept and
// can be tried again.
func TestRolledBackPlanVMDeletesTheNewVM(t *testing.T) {
	fake := &mbFakeTarget{}
	target := &mbRBFakeTarget{mbFakeTarget: fake, deleteErr: errors.New("app01 is Running. Shut it down first; nothing was removed.")}
	runner, now := mbTestRunner(t, fake)
	runner.target = target
	plan, _ := runner.Create("Wave 1", "vc.example.com", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2}, mbVMs("app01"))
	runner.Sweep()
	_ = runner.ScheduleCutover(plan.ID, []string{"vm-app01"}, *now)
	runner.Sweep()
	plans, _, _ := runner.View()
	runner.MarkRolledBack("Wave 1", plans[0].VMs[0].HyperVID, "app01", "", "done", false, *now)
	_ = runner.BeginRollbackAction(plan.ID, "vm-app01", false)
	got := mbWaitRB(t, runner, plan.ID, "vm-app01")
	if !strings.Contains(got.RolledBack.Error, "Shut it down") || !got.RolledBack.Deleted.IsZero() {
		t.Fatalf("%+v", got.RolledBack)
	}
	target.mu.Lock()
	target.deleteErr = nil
	target.mu.Unlock()
	_ = runner.BeginRollbackAction(plan.ID, "vm-app01", false)
	got = mbWaitRB(t, runner, plan.ID, "vm-app01")
	if got.RolledBack.Deleted.IsZero() || got.State != mbDone || !mbRolledBackHeld(&got) {
		t.Fatalf("%+v %+v", got, got.RolledBack)
	}
	if err := runner.BeginRollbackAction(plan.ID, "vm-app01", false); err == nil {
		t.Fatal("deleted twice")
	}
}

// The rescan rebuilds a copy's record from what the copy holds, so a sync
// after the new VM wrote to it rewrites exactly those chunks.
func TestRescanCopyAfterTheNewVMWroteToIt(t *testing.T) {
	size := int64(40 << 20)
	data := vmTestDiskBytes(size)
	source := &vmBytesSource{data: data, name: "[DS01] app01/app01.vmdk"}
	target := filepath.Join(t.TempDir(), "app01.vhdx")
	if _, err := vmCopyDisk(context.Background(), source, target, vmCopyOptions{ChunkSize: 1 << 20}); err != nil {
		t.Fatal(err)
	}
	disk, err := openVHDX(target, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := disk.WriteAt(bytes.Repeat([]byte{0x5a}, 4096), 3<<20); err != nil {
		t.Fatal(err)
	}
	disk.Close()
	var last int
	if err := vmRescanCopyFiles(context.Background(), []string{target}, func(p int) { last = p }); err != nil {
		t.Fatal(err)
	}
	if last != 100 {
		t.Fatalf("progress %d", last)
	}
	state, _ := loadVMCopyState(target)
	if state.ChangeID != "" || state.Complete || state.Target != target {
		t.Fatalf("state %+v", state)
	}
	result, err := vmCopyDisk(context.Background(), source, target, vmCopyOptions{ChunkSize: 1 << 20, Verify: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.ChangedChunks) != 1 {
		t.Fatalf("changed chunks %v", result.ChangedChunks)
	}
	if !bytes.Equal(vmReadVHDX(t, target), data) {
		t.Fatal("the copy differs from the source")
	}
}

// A VM rolled back by an earlier version (DESK2107VM1 on 3.4.9) still shows
// Cut over; the plan marks it rolled back when it loads, once, and never
// a VM that is already marked or was cut over again to another new VM.
func TestPlanCatchesUpRollbacksMadeBeforeItKeptThem(t *testing.T) {
	fake := &mbFakeTarget{}
	runner, now := mbTestRunner(t, fake)
	plan, _ := runner.Create("Wave 1", "vc.example.com", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2}, mbVMs("app01", "app02"))
	runner.Sweep()
	_ = runner.ScheduleCutover(plan.ID, []string{"vm-app01", "vm-app02"}, *now)
	runner.Sweep()
	runner.mu.Lock()
	p, _ := runner.planLocked(plan.ID)
	id1, id2 := mbFindVM(p, "vm-app01").HyperVID, mbFindVM(p, "vm-app02").HyperVID
	runner.mu.Unlock()
	if id1 == "" || id2 == "" {
		t.Fatal("not cut over")
	}
	finished := now.Add(-time.Hour)
	done := rbRecord{Name: "app01", Plan: "Wave 1", Method: rbMethodMove, New: rbNew{Kind: "hyperv", ID: id1, Name: "app01"}, State: rbStateDone, Message: "Rolled back.", Finished: finished}
	failed := rbRecord{Name: "app02", Plan: "Wave 1", Method: rbMethodMove, New: rbNew{Kind: "hyperv", ID: id2, Name: "app02"}, State: rbStateFailed}
	other := rbRecord{Name: "app02", Plan: "Wave 1", Method: rbMethodMove, New: rbNew{Kind: "hyperv", ID: "older-vm", Name: "app02"}, State: rbStateDone}
	marked := runner.CatchUpRollbacks([]rbRecord{done, failed, other})
	if len(marked) != 1 || marked[0] != "app01" {
		t.Fatalf("marked %v", marked)
	}
	plans, _, _ := runner.View()
	for _, vm := range plans[0].VMs {
		row := asPlanRow(plans[0], vm, *now)
		switch vm.Name {
		case "app01":
			if row.State != asRolledBack || vm.RolledBack == nil || !vm.RolledBack.At.Equal(finished.UTC()) {
				t.Fatalf("app01 %+v %+v", row, vm.RolledBack)
			}
		case "app02":
			if row.State == asRolledBack {
				t.Fatal("a failed rollback marked the VM")
			}
		}
	}
	if again := runner.CatchUpRollbacks([]rbRecord{done}); len(again) != 0 {
		t.Fatalf("marked twice: %v", again)
	}
}

// A cut-over plan VM whose new VM ID was not recorded (MATCHC-DC01 on
// 3.5.1 offered no console in All jobs and servers) gets the ID its
// cutover's record kept, and then offers the New VM console.
func TestCutOverPlanVMWithoutAnIDGetsItsNewVMConsole(t *testing.T) {
	fake := &mbFakeTarget{}
	runner, now := mbTestRunner(t, fake)
	plan, _ := runner.Create("Wave 1", "vc.example.com", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2}, mbVMs("dc01", "app02"))
	runner.Sweep()
	_ = runner.ScheduleCutover(plan.ID, []string{"vm-dc01", "vm-app02"}, *now)
	runner.Sweep()
	runner.mu.Lock()
	p, _ := runner.planLocked(plan.ID)
	for _, vm := range p.VMs {
		vm.HyperVID = ""
	}
	runner.mu.Unlock()
	consoles := func() map[string][]asConsole {
		plans, _, _ := runner.View()
		out := map[string][]asConsole{}
		for _, vm := range plans[0].VMs {
			row := asPlanRow(plans[0], vm, *now)
			out[vm.Name] = asConsolesFor(row, asInput{Plans: plans})
		}
		return out
	}
	if c := consoles(); len(c["dc01"]) != 0 {
		t.Fatalf("a VM with no ID offered %+v", c["dc01"])
	}
	const id = "0f6f5b3c-1d2e-4a5b-9c8d-7e6f5a4b3c2d"
	filled := runner.FillNewVMIDs(func(planName, vmName string) (mbNewVMRef, bool) {
		if planName == "Wave 1" && vmName == "dc01" {
			return mbNewVMRef{ID: "{" + id + "}", From: "a test"}, true
		}
		if vmName == "app02" {
			return mbNewVMRef{ID: "not-a-guid", From: "a test"}, true
		}
		return mbNewVMRef{}, false
	})
	if len(filled) != 1 || filled[0] != "dc01" {
		t.Fatalf("filled %v", filled)
	}
	c := consoles()
	if len(c["dc01"]) != 1 || c["dc01"][0].Label != "New VM" || c["dc01"][0].Target.ID != id || c["dc01"][0].Target.Platform != "hyperv" {
		t.Fatalf("dc01 consoles %+v", c["dc01"])
	}
	if len(c["app02"]) != 0 {
		t.Fatalf("an ID that is not a GUID was used: %+v", c["app02"])
	}
	if again := runner.FillNewVMIDs(func(string, string) (mbNewVMRef, bool) { return mbNewVMRef{ID: id}, true }); len(again) != 1 || again[0] != "app02" {
		t.Fatalf("second fill %v", again)
	}
}
