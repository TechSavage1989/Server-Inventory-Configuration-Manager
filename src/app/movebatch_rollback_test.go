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
		rb := vm.RolledBack
		runner.mu.Unlock()
		if rb != nil && rb.Step == "" {
			copy := *rb
			vm.RolledBack = &copy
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
	again := ""
	runner.onAgain = func(vm string) { again = vm }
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
	if again != "app01" {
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
