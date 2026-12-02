package main

import (
	"context"
	"strings"
	"testing"
	"time"
)

func mbRoomNodes() []mbNodeRoom {
	return []mbNodeRoom{
		{Name: "HV-HOST01", State: "Up", AvailableMB: 40 * 1024, TotalMB: 256 * 1024, CPUs: 32, RunningVMs: 6, RunningVCPUs: 20},
		{Name: "HV-HOST02", State: "Up", AvailableMB: 5325, TotalMB: 128 * 1024, CPUs: 32, RunningVMs: 9, RunningVCPUs: 30},
	}
}

// The owner's case: HV-HOST02 is short of memory, the copies are on a CSV,
// so the VM starts on HV-HOST01; the explanation says what it needs and what
// each node has free.
func TestPlacementPicksANodeWithRoomOnSharedStorage(t *testing.T) {
	in := mbPlaceInput{Planned: "HV-HOST02", CanMove: true, NeedMB: 16 * 1024, NeedCPUs: 4, Storage: "HV-CSV01", StorageFree: 2 << 40, Nodes: mbRoomNodes()}
	p := mbDecidePlacement("MATCHC-DC01", "", in, time.Now())
	if p.Chosen != "HV-HOST01" || p.Pinned {
		t.Fatalf("chose %q: %+v", p.Chosen, p)
	}
	for _, want := range []string{"HV-HOST01", "HV-HOST02 has 5.2 GB of memory free", "16.0 GB of memory and 4 processors"} {
		if !strings.Contains(p.Why, want) {
			t.Fatalf("why %q lacks %q", p.Why, want)
		}
	}
	for _, want := range []string{"HV-HOST02: 5.2 GB of 128.0 GB memory free", "32 logical processors", "HV-CSV01", "every node reaches"} {
		if !strings.Contains(p.Detail, want) {
			t.Fatalf("detail %q lacks %q", p.Detail, want)
		}
	}
	// With room on the planned node nothing changes.
	in.Nodes[1].AvailableMB = 64 * 1024
	if p := mbDecidePlacement("MATCHC-DC01", "", in, time.Now()); p.Chosen != "HV-HOST02" || len(p.Others) != 1 || p.Others[0] != "HV-HOST01" {
		t.Fatalf("did not keep the planned node: %+v", p)
	}
}

// Copies on one node's own drive start only there.
func TestPlacementKeepsCopiesOnLocalStorageOnTheirNode(t *testing.T) {
	in := mbPlaceInput{Planned: "HV-HOST02", CanMove: false, CanMoveWhy: "Its copies are on HV-HOST02's own drive.", NeedMB: 16 * 1024, Nodes: mbRoomNodes()}
	p := mbDecidePlacement("DC01", "", in, time.Now())
	if p.Chosen != "" || len(p.Others) != 0 || !strings.Contains(p.Why, "nothing was changed") || !strings.Contains(p.Detail, "own drive") {
		t.Fatalf("%+v", p)
	}
}

// No node with room: nothing starts, and the reason names the need.
func TestPlacementWithNoRoomAnywhere(t *testing.T) {
	nodes := mbRoomNodes()
	nodes[0].AvailableMB = 8 * 1024
	in := mbPlaceInput{Planned: "HV-HOST02", CanMove: true, NeedMB: 16 * 1024, Nodes: nodes}
	p := mbDecidePlacement("DC01", "", in, time.Now())
	if p.Chosen != "" || !strings.Contains(p.Why, "No node has room") || !strings.Contains(p.Why, "16.0 GB") {
		t.Fatalf("%+v", p)
	}
	// A node that could not be read or is down is never chosen.
	nodes[0].AvailableMB = 64 * 1024
	nodes[0].Error = "access denied"
	if p := mbDecidePlacement("DC01", "", mbPlaceInput{Planned: "HV-HOST02", CanMove: true, NeedMB: 16 * 1024, Nodes: nodes}, time.Now()); p.Chosen != "" {
		t.Fatalf("chose an unread node: %+v", p)
	}
	nodes[0].Error, nodes[0].State = "", "Paused"
	if p := mbDecidePlacement("DC01", "", mbPlaceInput{Planned: "HV-HOST02", CanMove: true, NeedMB: 16 * 1024, Nodes: nodes}, time.Now()); p.Chosen != "" {
		t.Fatalf("chose a paused node: %+v", p)
	}
	// Too few logical processors.
	nodes[0].State, nodes[0].CPUs = "Up", 2
	if p := mbDecidePlacement("DC01", "", mbPlaceInput{Planned: "HV-HOST02", CanMove: true, NeedMB: 16 * 1024, NeedCPUs: 4, Nodes: nodes}, time.Now()); p.Chosen != "" {
		t.Fatalf("chose a node with too few processors: %+v", p)
	}
}

// The operator's choice wins when it has room, and when it has none the
// cutover stops and the node with room is offered.
func TestPlacementFollowsTheOperatorsChoice(t *testing.T) {
	in := mbPlaceInput{Planned: "HV-HOST02", CanMove: true, NeedMB: 4 * 1024, Nodes: mbRoomNodes()}
	if p := mbDecidePlacement("APP01", "hv-host01.example.com", in, time.Now()); p.Chosen != "HV-HOST01" || !p.Pinned {
		t.Fatalf("%+v", p)
	}
	in.NeedMB = 16 * 1024
	p := mbDecidePlacement("APP01", "HV-HOST02", in, time.Now())
	if p.Chosen != "" || !p.Pinned || len(p.Others) != 1 || p.Others[0] != "HV-HOST01" || !strings.Contains(p.Why, "You chose HV-HOST02") {
		t.Fatalf("%+v", p)
	}
	if p := mbDecidePlacement("APP01", "HV-HOST09", in, time.Now()); p.Chosen != "" {
		t.Fatalf("chose an unknown node: %+v", p)
	}
}

type mbPlaceFakeTarget struct {
	*mbFakeTarget
	in    mbPlaceInput
	reads int
}

func (f *mbPlaceFakeTarget) ReadPlacement(ctx context.Context, plan *mbPlan, vm *mbVM) (mbPlaceInput, error) {
	f.reads++
	return f.in, nil
}

// A cutover reads the nodes before it touches the source: with no room it
// stops with the explanation; with room on another node the new VM is
// created there and the choice is kept.
func TestCutoverStartsOnTheNodeWithRoom(t *testing.T) {
	fake := &mbFakeTarget{}
	target := &mbPlaceFakeTarget{mbFakeTarget: fake, in: mbPlaceInput{Planned: "HV-HOST02", CanMove: true, NeedMB: 64 * 1024, Nodes: mbRoomNodes()}}
	runner, now := mbTestRunner(t, fake)
	runner.target = target
	plan, _ := runner.Create("Wave 1", "vc", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2, StartVMs: true}, mbVMs("dc01"))
	runner.Sweep()
	_ = runner.ScheduleCutover(plan.ID, []string{"vm-dc01"}, *now)
	runner.Sweep()
	vm := mbSnapshotVM(runner, plan.ID, "vm-dc01")
	if len(fake.cutovers) != 0 || vm.State != mbFailed || vm.Placement == nil || vm.Placement.Chosen != "" || !strings.Contains(vm.Error, "No node has room") {
		t.Fatalf("cutovers %v vm %+v", fake.cutovers, vm)
	}
	target.in.NeedMB = 16 * 1024
	_ = runner.ScheduleCutover(plan.ID, []string{"vm-dc01"}, *now)
	runner.Sweep()
	vm = mbSnapshotVM(runner, plan.ID, "vm-dc01")
	if len(fake.created) != 1 || vm.State != mbDone || vm.StartedOn != "HV-HOST01" || vm.Placement.Chosen != "HV-HOST01" {
		t.Fatalf("created %v vm %+v", fake.created, vm)
	}
}

// Choose where it starts: a node or automatic, never for a VM cut over.
func TestSetNodeKeepsTheOperatorsChoice(t *testing.T) {
	fake := &mbFakeTarget{}
	target := &mbPlaceFakeTarget{mbFakeTarget: fake, in: mbPlaceInput{Planned: "HV-HOST02", CanMove: true, NeedMB: 1024, Nodes: mbRoomNodes()}}
	runner, now := mbTestRunner(t, fake)
	runner.target = target
	plan, _ := runner.Create("Wave 1", "vc", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2, StartVMs: true}, mbVMs("app01"))
	if _, err := runner.SetNode(plan.ID, []string{"vm-app01"}, "bad node!"); err == nil {
		t.Fatal("a bad name was taken")
	}
	if _, err := runner.SetNode(plan.ID, []string{"vm-app01"}, "HV-HOST01"); err != nil {
		t.Fatal(err)
	}
	p, err := runner.Placement(context.Background(), plan.ID, "vm-app01")
	if err != nil || p.Chosen != "HV-HOST01" || !p.Pinned {
		t.Fatalf("%v %+v", err, p)
	}
	if vm := mbSnapshotVM(runner, plan.ID, "vm-app01"); vm.Node != "HV-HOST01" || vm.Placement == nil {
		t.Fatalf("%+v", vm)
	}
	if _, err := runner.SetNode(plan.ID, []string{"vm-app01"}, ""); err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	_ = runner.ScheduleCutover(plan.ID, []string{"vm-app01"}, *now)
	runner.Sweep()
	if _, err := runner.SetNode(plan.ID, []string{"vm-app01"}, "HV-HOST01"); err == nil || !strings.Contains(err.Error(), "already cut over") {
		t.Fatalf("changed a cut-over VM: %v", err)
	}
}

func mbSnapshotVM(runner *mbRunner, planID, vmID string) mbVM {
	runner.mu.Lock()
	defer runner.mu.Unlock()
	p, _ := runner.planLocked(planID)
	return *mbFindVM(p, vmID)
}

// TestRoomUsesWhatHyperVCanGiveOut: the room and leftover scripts read
// Hyper-V's own Dynamic Memory Balancer figure as well as Windows' and use
// the lower, so a node whose file cache made Windows count 60 GB available
// while Hyper-V could give out 48 GB has no room for a 53 GB VM (the
// MCHCDentalSQL-Replacement cutover, 2026-12-02).
func TestRoomUsesWhatHyperVCanGiveOut(t *testing.T) {
	for _, script := range []string{mbAvailableMemoryPS("$room", ""), mbLeftoverFindScript("SQL01", nil, "")} {
		if !strings.Contains(script, "Win32_PerfFormattedData_BalancerStats_HyperVDynamicMemoryBalancer") || !strings.Contains(script, "Win32_PerfRawData_PerfOS_Memory") || !strings.Contains(script, "$memHv -lt") {
			t.Fatalf("both figures are read and the lower kept:\n%s", script)
		}
	}
	node := mbNodeRoom{Name: "HV-HOST02", AvailableMB: 48 * 1024, WindowsMB: 60 * 1024, HyperVMB: 48 * 1024, TotalMB: 256 * 1024}
	if ok, why := mbNodeFits(node, 54272, 4); ok || !strings.Contains(why, "48.0 GB") {
		t.Fatalf("a 53 GB VM does not fit what Hyper-V can give out: %v %q", ok, why)
	}
	if line := mbNodeLine(node); !strings.Contains(line, "Hyper-V can give out 48.0 GB") || !strings.Contains(line, "60.0 GB available") {
		t.Fatalf("the node line says why: %q", line)
	}
}
