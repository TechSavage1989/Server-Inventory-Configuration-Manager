package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewVMIsCheckpointedBeforeItsFirstStartOnly(t *testing.T) {
	vm := vmMachine{Name: "APP01", CPUs: 2, MemoryMB: 4096, Disks: []vmDisk{{Label: "Hard disk 1"}}}
	plan, err := vmHyperVPlanFor(vm, nil, vmHyperVOptions{Folder: `D:\VMs`, Disks: []string{`D:\Copies\APP01\disk0.vhdx`}, Start: true, Checkpoint: true})
	if err != nil {
		t.Fatal(err)
	}
	script := plan.Script()
	cp, start := strings.Index(script, "Hyper-V\\Checkpoint-VM"), strings.Index(script, "Hyper-V\\Start-VM")
	if cp < 0 || start < 0 || cp > start {
		t.Fatalf("the checkpoint must come just before the first start:\n%s", script)
	}
	if !strings.Contains(script, tcFirstStartName) {
		t.Fatal("the checkpoint carries this application's name")
	}
	off, _ := vmHyperVPlanFor(vm, nil, vmHyperVOptions{Folder: `D:\VMs`, Disks: []string{`D:\Copies\APP01\disk0.vhdx`}, Start: false, Checkpoint: true})
	if strings.Contains(off.Script(), "Checkpoint-VM") {
		t.Fatal("a VM that is not started gets no checkpoint")
	}
	test := replFailoverScriptWith(plan, `D:\Copies`, []string{"disk0.vhdx"}, []string{`D:\Copies\Test failovers\APP01-TEST\disk0.vhdx`}, false)
	if strings.Contains(test, "Checkpoint-VM") {
		t.Fatal("a test VM is never checkpointed")
	}
	plan.noteReport(tcKept + " 0b9a1d2e-1111-2222-3333-444455556666")
	if id, problem := tcParseKept([]string{plan.CheckpointResult}); id != "0b9a1d2e-1111-2222-3333-444455556666" || problem != "" {
		t.Fatalf("parsed %q %q", id, problem)
	}
	if _, problem := tcParseKept([]string{tcFailed + " The operation is not supported."}); problem != "The operation is not supported." {
		t.Fatal("a refused checkpoint keeps its reason")
	}
}

func TestCheckpointScriptsTouchOnlyTheRecordedCheckpoint(t *testing.T) {
	r := tcRecord{VM: "APP01", HyperVID: "11111111-2222-3333-4444-555555555555", CheckpointID: "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee", Name: tcFirstStartName}
	for name, script := range map[string]string{"restore": tcRestoreScript(r), "remove": tcRemoveScript(r)} {
		for _, must := range []string{"Get-VM -Id '" + r.HyperVID + "'", "$vm.Name -ne 'APP01'", "[string]$_.Id -eq '" + r.CheckpointID + "'", "$_.Name -eq '" + tcFirstStartName + "'", "TC-GONE"} {
			if !strings.Contains(script, must) {
				t.Fatalf("%s script lacks %q:\n%s", name, must, script)
			}
		}
		if strings.Contains(script, "-TurnOff") || strings.Contains(script, "Remove-VM ") {
			t.Fatalf("%s script must never turn a VM off or remove it", name)
		}
	}
	restore := tcRestoreScript(r)
	if strings.Index(restore, "Stop-VM") > strings.Index(restore, "Restore-VMSnapshot") || !strings.Contains(restore, "did not shut down within ten minutes") {
		t.Fatal("going back shuts the guest down first and stops when it does not")
	}
	take := tcTakeScript(tcRecord{VM: "APP01", HyperVID: r.HyperVID, Name: tcFixupName})
	if !strings.Contains(take, "Checkpoint-VM -VM $vm -SnapshotName '"+tcFixupName+"'") || strings.Contains(take, "Get-VMSnapshot") {
		t.Fatalf("take script:\n%s", take)
	}
}

func TestCheckpointsAreRemovedOnlyWhenDueAndTheFixupIsSettled(t *testing.T) {
	path := filepath.Join(t.TempDir(), "target-checkpoints.json")
	store := newTCStore(path)
	now := time.Date(2026, 11, 30, 10, 42, 0, 0, time.UTC)
	store.now = func() time.Time { return now }
	for _, vm := range []string{"DONE01", "FAIL01", "RUN01", "LATER01"} {
		after := now.Add(-time.Minute)
		if vm == "LATER01" {
			after = now.Add(time.Hour)
		}
		store.Add(tcRecord{ID: vm, VM: vm, HyperVID: vm, CheckpointID: "x", Name: tcFirstStartName, Created: now.Add(-72 * time.Hour), RemoveAfter: after})
	}
	states := map[string]string{"DONE01": guestFixDone, "FAIL01": guestFixFailed, "RUN01": guestFixRunning}
	due := store.Due(now, func(vm string) string { return states[vm] })
	if len(due) != 1 || due[0].VM != "DONE01" {
		t.Fatalf("only a settled, due checkpoint is removed: %+v", due)
	}
	if _, err := store.Begin("DONE01", "removing"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Begin("DONE01", "going back"); err == nil {
		t.Fatal("one action at a time on a checkpoint")
	}
	if len(store.Due(now, func(string) string { return "" })) != 2 {
		t.Fatal("a busy checkpoint is not due again")
	}
	store.End("DONE01", func(r *tcRecord) { r.State = tcStateRemoved })
	if _, err := store.Begin("DONE01", "going back"); err == nil {
		t.Fatal("a removed checkpoint cannot be restored")
	}
	reopened := newTCStore(path)
	if r, ok := reopened.KeptFor("LATER01"); !ok || r.State != tcStateKept {
		t.Fatal("the records survive a restart")
	}
	if _, ok := reopened.KeptFor("DONE01"); ok {
		t.Fatal("a removed checkpoint is not kept")
	}
}

// Checkpoint names are plain words; checkpoints taken before 3.4.10 keep
// their short names in Hyper-V, are still found by them and shown plainly.
func TestCheckpointNamesArePlainWords(t *testing.T) {
	for _, name := range []string{tcFirstStartName, tcFixupName} {
		if strings.Contains(name, "SIMM") || len(name) > 100 {
			t.Fatalf("name %q", name)
		}
	}
	if tcLabel(tcOldFirstStartName) != tcFirstStartName || tcLabel(tcOldFixupName) != tcFixupName || tcLabel("Mine") != "Mine" {
		t.Fatal("old names are not shown plainly")
	}
	old := tcRecord{VM: "APP01", HyperVID: "4f6c1d6e-2b1a-4c55-9d3e-0f1e2d3c4b5a", CheckpointID: "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee", Name: tcOldFirstStartName, RemoveAfter: time.Now()}
	if note := tcNote(old, ""); strings.Contains(note, "SIMM") || !strings.Contains(note, tcFirstStartName) {
		t.Fatalf("note %q", note)
	}
	if script := tcFindVM(old); !strings.Contains(script, "$_.Name -eq '"+tcOldFirstStartName+"'") {
		t.Fatal("an old checkpoint is no longer found by its real name")
	}
}
