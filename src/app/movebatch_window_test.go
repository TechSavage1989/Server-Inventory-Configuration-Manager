package main

import (
	"strings"
	"testing"
	"time"
)

// TestRollbackWindowHoldsTheOldVMsName: a plan with a window keeps the old
// VM's own name until the window after the cutover ends, never offers the
// rename meanwhile, lists the VM once when it ends, and a plan without one
// (or that never renames) holds nothing.
func TestRollbackWindowHoldsTheOldVMsName(t *testing.T) {
	if mbCheckRenameWindow(-1) == nil || mbCheckRenameWindow(mbMaxRenameAfterHours+1) == nil || mbCheckRenameWindow(48) != nil {
		t.Fatal("the window is 0 to 30 days")
	}
	runner, now := mbTestRunner(t, &mbFakeTarget{})
	plan, err := runner.Create("Wave 1", "vc.example.com", mbSettings{SyncMinutes: 30, Concurrency: 1, DisconnectSource: true, FixUp: true, StartVMs: true, RenameAfterHours: 48}, mbVMs("SQL01"))
	if err != nil {
		t.Fatal(err)
	}
	runner.mu.Lock()
	vm := plan.VMs[0]
	vm.State = mbCutting
	runner.mu.Unlock()
	if why := runner.RenameWindowHold("SQL01"); !strings.Contains(why, "rollback window") || !strings.Contains(why, uiWhen(now.Add(48*time.Hour))) {
		t.Fatalf("a VM cutting over is held from now: %q", why)
	}
	runner.mu.Lock()
	vm.State, vm.CutOver = mbDone, now.Add(-time.Hour)
	runner.mu.Unlock()
	if runner.RenameWindowHold("SQL01") == "" || len(runner.RenameWindowsEnded()) != 0 {
		t.Fatal("inside the window the name is held and nothing is due")
	}
	if err := runner.SetOldVM(plan.ID, vm.ID, vmOldVMRead{Name: "SQL01", PowerState: "poweredOff", Adapters: 1, Connecting: 1}); err != nil {
		t.Fatal(err)
	}
	views, _, _ := runner.View()
	old := views[0].VMs[0].OldVM
	if old == nil || old.Fix != mbOldVMFixName(true, false) || !strings.Contains(mbOldVMLinesText(old.Lines), "keeps its own name until") {
		t.Fatalf("only the disconnect is offered while the window holds the name: %+v", old)
	}
	*now = now.Add(48 * time.Hour)
	if why := runner.RenameWindowHold("SQL01"); why != "" {
		t.Fatalf("the window ended: %q", why)
	}
	ended := runner.RenameWindowsEnded()
	if len(ended) != 1 || ended[0].Name != "SQL01" || !ended[0].FixUp {
		t.Fatalf("the ended window is listed: %+v", ended)
	}
	runner.TriedRename(ended[0].Key)
	if len(runner.RenameWindowsEnded()) != 0 {
		t.Fatal("a window's rename is tried once")
	}
	if err := runner.SetOldVM(plan.ID, vm.ID, vmOldVMRead{Name: "SQL01", PowerState: "poweredOff", Adapters: 1}); err != nil {
		t.Fatal(err)
	}
	views, _, _ = runner.View()
	if old := views[0].VMs[0].OldVM; old.Fix != mbOldVMFixName(false, true) {
		t.Fatalf("after the window the rename is offered: %+v", old)
	}

	none := mbSettings{RenameAfterHours: 0}
	if !mbRenameWindowEnds(none, &mbVM{CutOver: *now}, *now).IsZero() {
		t.Fatal("no window, no hold")
	}
	if !mbRenameWindowEnds(mbSettings{RenameAfterHours: 24, KeepSourceName: true}, &mbVM{CutOver: *now}, *now).IsZero() {
		t.Fatal("a plan that never renames has no window")
	}
}

// TestRolledBackVMHasNoRenameWindow: a rolled-back VM's old VM is running
// again and is never renamed by a window.
func TestRolledBackVMHasNoRenameWindow(t *testing.T) {
	runner, now := mbTestRunner(t, &mbFakeTarget{})
	plan, err := runner.Create("Wave 1", "vc.example.com", mbSettings{SyncMinutes: 30, Concurrency: 1, RenameAfterHours: 24}, mbVMs("APP01"))
	if err != nil {
		t.Fatal(err)
	}
	runner.mu.Lock()
	vm := plan.VMs[0]
	vm.State, vm.CutOver, vm.RolledBack = mbDone, now.Add(-48*time.Hour), &mbRollback{}
	runner.mu.Unlock()
	if runner.RenameWindowHold("APP01") != "" || len(runner.RenameWindowsEnded()) != 0 {
		t.Fatal("a rolled-back VM is left alone")
	}
}
