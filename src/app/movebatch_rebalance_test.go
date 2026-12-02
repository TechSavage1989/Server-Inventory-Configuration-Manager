package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func mbRebalanceNodes() []mbNodeRoom {
	return []mbNodeRoom{
		{Name: "HV-HOST01", State: "Up", AvailableMB: 30 * 1024, TotalMB: 128 * 1024, CPUs: 32, VMs: []mbRunningVM{
			{Name: "APP01", ID: "a1", MemoryMB: 8 * 1024, CPUs: 2, Clustered: true},
			{Name: "APP02", ID: "a2", MemoryMB: 16 * 1024, CPUs: 4, Clustered: true},
			{Name: "LOCAL01", ID: "l1", MemoryMB: 32 * 1024, CPUs: 4, Clustered: false},
		}},
		{Name: "HV-HOST02", State: "Up", AvailableMB: 60 * 1024, TotalMB: 128 * 1024, CPUs: 32, VMs: []mbRunningVM{
			{Name: "WEB01", ID: "w1", MemoryMB: 4 * 1024, CPUs: 2, Clustered: true},
		}},
	}
}

// The owner's cluster on 2026-12-02: 8.0 and 58.2 GB free, 64 GB needed.
// Together the nodes have less than one node would need, so the planner
// says so at once.
func TestRebalanceSaysWhenTheClusterIsShortInTotal(t *testing.T) {
	nodes := []mbNodeRoom{
		{Name: "HV-HOST01", State: "Up", AvailableMB: 8192, CPUs: 32, VMs: []mbRunningVM{{Name: "DC01", ID: "d1", MemoryMB: 4096, Clustered: true}}},
		{Name: "HV-HOST02", State: "Up", AvailableMB: 59597, CPUs: 32, VMs: []mbRunningVM{{Name: "AI01", ID: "x1", MemoryMB: 8192, Clustered: true}}},
	}
	in := mbPlaceInput{Planned: "HV-HOST01", CanMove: true, NeedMB: 64 * 1024, Nodes: nodes}
	p := mbDecidePlacement("SQL01", "", in, time.Now())
	if p.Chosen != "" || p.Rebalance != nil {
		t.Fatalf("%+v", p)
	}
	if !strings.Contains(p.RebalanceWhy, "all the nodes together have") || !strings.Contains(p.RebalanceWhy, "SQL01") {
		t.Fatalf("why %q", p.RebalanceWhy)
	}
}

// One move that covers the shortfall wins over several.
func TestRebalanceMovesTheSmallestVMThatMakesRoom(t *testing.T) {
	in := mbPlaceInput{Planned: "HV-HOST01", CanMove: false, NeedMB: 40 * 1024, Nodes: mbRebalanceNodes()}
	r, why := mbPlanRebalance("SQL01", "", in)
	if r == nil {
		t.Fatal(why)
	}
	if r.Node != "HV-HOST01" || len(r.Moves) != 1 || r.Moves[0].VM != "APP02" || r.Moves[0].To != "HV-HOST02" || r.Hash == "" {
		t.Fatalf("%+v", r)
	}
	if r.Nodes[0].AfterMB != 46*1024 || r.Nodes[1].AfterMB != 44*1024 {
		t.Fatalf("after %+v", r.Nodes)
	}
	// Unclustered VMs are never moved: the 32 GB VM cannot help.
	in.NeedMB = 48 * 1024
	if r, why := mbPlanRebalance("SQL01", "", in); r == nil || len(r.Moves) != 2 {
		t.Fatalf("%v %q", r, why)
	} else {
		for _, m := range r.Moves {
			if m.VM == "LOCAL01" {
				t.Fatal("moved an unclustered VM")
			}
		}
	}
	in.NeedMB = 70 * 1024
	if r, why := mbPlanRebalance("SQL01", "", in); r != nil || !strings.Contains(why, "short after moving") {
		t.Fatalf("%v %q", r, why)
	}
}

// A VM with a virtual TPM goes only where its node's certificates are.
func TestRebalanceKeepsVTPMVMsWhereTheirCertificatesAre(t *testing.T) {
	nodes := mbRebalanceNodes()
	nodes[0].VMs = []mbRunningVM{{Name: "DESK01", ID: "v1", MemoryMB: 16 * 1024, Clustered: true, VTPM: true}}
	nodes[0].Guardians, nodes[0].GuardiansRead = []string{"AA"}, true
	nodes[1].GuardiansRead = true
	in := mbPlaceInput{Planned: "HV-HOST01", CanMove: false, NeedMB: 40 * 1024, Nodes: nodes}
	if r, _ := mbPlanRebalance("SQL01", "", in); r != nil {
		t.Fatalf("moved a vTPM VM to a node without its certificates: %+v", r)
	}
	nodes[1].Guardians = []string{"aa"}
	if r, why := mbPlanRebalance("SQL01", "", in); r == nil || r.Moves[0].VM != "DESK01" {
		t.Fatalf("%v %q", r, why)
	}
}

type mbRebalanceFake struct {
	*mbPlaceFakeTarget
	moved []string
	fail  string
}

func (f *mbRebalanceFake) LiveMigrate(ctx context.Context, plan *mbPlan, move mbRebalanceMove) error {
	if move.VM == f.fail {
		return errors.New("the move was refused")
	}
	f.moved = append(f.moved, move.VM+">"+move.To)
	for i := range f.in.Nodes {
		if mbSameNode(f.in.Nodes[i].Name, move.From) {
			f.in.Nodes[i].AvailableMB += move.MemoryMB
		}
		if mbSameNode(f.in.Nodes[i].Name, move.To) {
			f.in.Nodes[i].AvailableMB -= move.MemoryMB
		}
	}
	return nil
}

// Begin refuses a plan that changed; Run moves the VMs and cuts over on the
// node it made room on. A failed move stops the rest.
func TestRebalanceMovesThenCutsOver(t *testing.T) {
	fake := &mbFakeTarget{}
	place := &mbPlaceFakeTarget{mbFakeTarget: fake, in: mbPlaceInput{Planned: "HV-HOST01", CanMove: false, NeedMB: 40 * 1024, Nodes: mbRebalanceNodes()}}
	target := &mbRebalanceFake{mbPlaceFakeTarget: place}
	runner, now := mbTestRunner(t, fake)
	runner.target = target
	plan, _ := runner.Create("Wave 1", "vc", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2, StartVMs: true}, mbVMs("sql01"))
	runner.Sweep()
	p, err := runner.Placement(context.Background(), plan.ID, "vm-sql01")
	if err != nil || p.Rebalance == nil {
		t.Fatalf("%v %+v", err, p)
	}
	if _, err := runner.BeginRebalance(context.Background(), plan.ID, "vm-sql01", "stale"); !errors.Is(err, errMBRebalanceChanged) {
		t.Fatalf("took a stale plan: %v", err)
	}
	r, err := runner.BeginRebalance(context.Background(), plan.ID, "vm-sql01", p.Rebalance.Hash)
	if err != nil || r == nil {
		t.Fatalf("%v %+v", err, r)
	}
	runner.RunRebalance(plan.ID, "vm-sql01", *r)
	vm := mbSnapshotVM(runner, plan.ID, "vm-sql01")
	if len(target.moved) != 1 || vm.Rebalance == nil || vm.Rebalance.State != "done" || vm.Node != "HV-HOST01" || vm.CutoverAt.IsZero() {
		t.Fatalf("moved %v vm %+v run %+v", target.moved, vm, vm.Rebalance)
	}
	// A failed move stops and says so.
	target.in.Nodes = mbRebalanceNodes()
	target.fail = "APP02"
	runner2, now2 := mbTestRunner(t, fake)
	runner2.target = target
	plan2, _ := runner2.Create("Wave 2", "vc", mbSettings{StartAt: *now2, SyncMinutes: 30, Concurrency: 2, StartVMs: true}, mbVMs("sql02"))
	p2, _ := runner2.Placement(context.Background(), plan2.ID, "vm-sql02")
	runner2.RunRebalance(plan2.ID, "vm-sql02", *p2.Rebalance)
	vm2 := mbSnapshotVM(runner2, plan2.ID, "vm-sql02")
	if vm2.Rebalance == nil || vm2.Rebalance.State != "failed" || !strings.Contains(vm2.Rebalance.Error, "refused") {
		t.Fatalf("%+v", vm2.Rebalance)
	}
}

func TestLiveMigrateScriptOnlyMovesLive(t *testing.T) {
	s := mbLiveMigrateScript(mbRebalanceMove{VM: "A'B", ID: "ABC", From: "N1", To: "N2"}, "", "Write-Output (%s)")
	for _, want := range []string{"-MigrationType Live", "'abc'", "Get-Cluster -Name", "OwnerNode"} {
		if !strings.Contains(s, want) && !(want == "Get-Cluster -Name" && strings.Contains(s, "Get-Cluster -ErrorAction")) {
			t.Fatalf("script lacks %q", want)
		}
	}
	for _, bad := range []string{"Quick", "Stop-VM", "Remove-", "-Force", "TurnOff"} {
		if strings.Contains(s, bad) {
			t.Fatalf("script has %q", bad)
		}
	}
}
