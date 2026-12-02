package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func mbDynamicNodes() []mbNodeRoom {
	return []mbNodeRoom{
		{Name: "HV-HOST01", State: "Up", AvailableMB: 8 * 1024, TotalMB: 128 * 1024, CPUs: 32, VMs: []mbRunningVM{
			{Name: "APP01", ID: "a1", MemoryMB: 16 * 1024, Clustered: true, OS: "Windows Server 2022 Standard"},
			{Name: "APP02", ID: "a2", MemoryMB: 32 * 1024, Clustered: true, OS: "Windows Server 2019 Datacenter"},
			{Name: "SQL02", ID: "s2", MemoryMB: 64 * 1024, Clustered: true, OS: "Windows Server 2019 Standard"},
			{Name: "DC01", ID: "d1", MemoryMB: 8 * 1024, Clustered: true, OS: "Windows Server 2022 Standard"},
			{Name: "LNX01", ID: "l1", MemoryMB: 16 * 1024, Clustered: true, OS: "Ubuntu 22.04"},
			{Name: "QUIET01", ID: "q1", MemoryMB: 16 * 1024, Clustered: true},
			{Name: "DYN01", ID: "y1", MemoryMB: 16 * 1024, Clustered: true, OS: "Windows Server 2022", Dynamic: true},
			{Name: "TINY01", ID: "t1", MemoryMB: 2048, Clustered: true, OS: "Windows Server 2022"},
			{Name: "PRINT01", ID: "p1", MemoryMB: 12 * 1024, Clustered: true, OS: "Windows Server 2022"},
		}},
	}
}

// SQL Servers, domain controllers, VMs a plan marks, guests that did not
// report Windows, Linux, VMs already dynamic and small VMs stay as they are,
// each with why; the rest get a startup of half their memory.
func TestDynamicMemoryLeavesRolesAndUnknownGuestsAlone(t *testing.T) {
	in := mbPlaceInput{Planned: "HV-HOST01", NeedMB: 20 * 1024, Nodes: mbDynamicNodes(), KeepStatic: map[string]string{"p1": "A plan marks it as a SQL Server, so it stays on fixed memory."}}
	p, why := mbPlanDynamic("SQL01", "", in)
	if p == nil {
		t.Fatal(why)
	}
	got := map[string]mbDynChange{}
	for _, c := range p.Changes {
		got[c.VM] = c
	}
	if len(got) != 2 || got["APP01"].VM == "" || got["APP02"].VM == "" {
		t.Fatalf("candidates %+v", p.Changes)
	}
	if c := got["APP02"]; c.StartupMB != 16*1024 || c.MinMB != 8*1024 || c.MaxMB != 32*1024 || c.GainMB != 16*1024 {
		t.Fatalf("values %+v", c)
	}
	left := map[string]string{}
	for _, l := range p.Left {
		left[l.VM] = l.Why
	}
	for vm, want := range map[string]string{"SQL02": "SQL Server", "DC01": "Domain controllers", "LNX01": "Only Windows", "QUIET01": "did not report", "DYN01": "already uses", "TINY01": "too little", "PRINT01": "A plan marks it"} {
		if !strings.Contains(left[vm], want) {
			t.Fatalf("%s left with %q, want %q", vm, left[vm], want)
		}
	}
	// Need 20 GB plus headroom (about 22.3 GB) with 8 GB free: APP02's
	// 16 GB covers it alone, so only it is chosen.
	chosen := []string{}
	for _, c := range p.Changes {
		if c.Chosen {
			chosen = append(chosen, c.VM)
		}
	}
	if strings.Join(chosen, ",") != "APP02" || p.AfterMB != 24*1024 || p.Hash == "" || !strings.Contains(p.Why, "APP02") {
		t.Fatalf("chosen %v plan %+v", chosen, p)
	}
	// More than every VM can free says so.
	in.NeedMB = 60 * 1024
	if p, why := mbPlanDynamic("SQL01", "", in); p != nil || !strings.Contains(why, "short after switching") {
		t.Fatalf("%+v %q", p, why)
	}
	// Placement offers it beside the other ways.
	in.NeedMB = 20 * 1024
	pl := mbDecidePlacement("SQL01", "", in, time.Now())
	if pl.Chosen != "" || pl.Dynamic == nil {
		t.Fatalf("%+v", pl)
	}
}

// Windows 11 never starts below 4 GB.
func TestDynamicMemorySuggestionKeepsWhatWindowsNeeds(t *testing.T) {
	start, min, max, guest := mbDynSuggest(mbRunningVM{Name: "DESK01", MemoryMB: 6 * 1024, OS: "Windows 11 Pro"})
	if start != 4096 || min != 2048 || max != 6*1024 || guest != 4096 {
		t.Fatalf("%d %d %d %d", start, min, max, guest)
	}
	if ok, why := mbDynEligible(mbRunningVM{Name: "DESK02", MemoryMB: 4096, OS: "Windows 11 Pro"}, nil); ok || !strings.Contains(why, "frees nothing") {
		t.Fatalf("%v %q", ok, why)
	}
}

func TestDynamicMemoryPicksAreChecked(t *testing.T) {
	p, _ := mbPlanDynamic("SQL01", "", mbPlaceInput{Planned: "HV-HOST01", NeedMB: 20 * 1024, Nodes: mbDynamicNodes()})
	if _, err := mbDynApplyPicks(*p, nil); err == nil {
		t.Fatal("took no VMs")
	}
	if _, err := mbDynApplyPicks(*p, []mbDynPick{{ID: "s2", StartupMB: 4096, MinMB: 2048}}); err == nil {
		t.Fatal("took a SQL Server")
	}
	if _, err := mbDynApplyPicks(*p, []mbDynPick{{ID: "a2", StartupMB: 32 * 1024, MinMB: 2048}}); err == nil || !strings.Contains(err.Error(), "frees nothing") {
		t.Fatalf("took a startup that frees nothing: %v", err)
	}
	if _, err := mbDynApplyPicks(*p, []mbDynPick{{ID: "a2", StartupMB: 2048, MinMB: 4096}}); err == nil {
		t.Fatal("took a minimum above the startup")
	}
	if _, err := mbDynApplyPicks(*p, []mbDynPick{{ID: "a1", StartupMB: 8 * 1024, MinMB: 4096}}); err == nil || !strings.Contains(err.Error(), "more is needed") {
		t.Fatalf("took too little: %v", err)
	}
	got, err := mbDynApplyPicks(*p, []mbDynPick{{ID: "a1", StartupMB: 4096, MinMB: 2048}, {ID: "a2", StartupMB: 20 * 1024, MinMB: 8192}})
	if err != nil || len(got) != 2 || got[1].GainMB != 12*1024 || got[1].MaxMB != 32*1024 {
		t.Fatalf("%v %+v", err, got)
	}
}

type mbDynamicFake struct {
	*mbPlaceFakeTarget
	switched []string
	fail     string
}

func (f *mbDynamicFake) SwitchDynamic(ctx context.Context, plan *mbPlan, c mbDynChange) error {
	if c.VM == f.fail {
		return errors.New("Windows in it does not answer Hyper-V's heartbeat")
	}
	f.switched = append(f.switched, c.VM)
	for i := range f.in.Nodes {
		if mbSameNode(f.in.Nodes[i].Name, c.Node) {
			f.in.Nodes[i].AvailableMB += c.MemoryMB - c.StartupMB
			for j := range f.in.Nodes[i].VMs {
				if f.in.Nodes[i].VMs[j].ID == c.ID {
					f.in.Nodes[i].VMs[j].Dynamic = true
					f.in.Nodes[i].VMs[j].MemoryMB = c.StartupMB
				}
			}
		}
	}
	return nil
}

// Begin refuses a changed list; Run switches the VMs and cuts over on the
// node it made room on. A VM that fails stops the rest.
func TestDynamicMemorySwitchesThenCutsOver(t *testing.T) {
	fake := &mbFakeTarget{}
	place := &mbPlaceFakeTarget{mbFakeTarget: fake, in: mbPlaceInput{Planned: "HV-HOST01", NeedMB: 20 * 1024, Nodes: mbDynamicNodes()}}
	target := &mbDynamicFake{mbPlaceFakeTarget: place}
	runner, now := mbTestRunner(t, fake)
	runner.target = target
	plan, _ := runner.Create("Wave 1", "vc", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2, StartVMs: true}, mbVMs("sql01"))
	runner.Sweep()
	p, err := runner.Placement(context.Background(), plan.ID, "vm-sql01")
	if err != nil || p.Dynamic == nil {
		t.Fatalf("%v %+v", err, p)
	}
	picks := []mbDynPick{{ID: "a2", StartupMB: 16 * 1024, MinMB: 8 * 1024}}
	if _, _, err := runner.BeginDynamic(context.Background(), plan.ID, "vm-sql01", "stale", picks); !errors.Is(err, errMBDynamicChanged) {
		t.Fatalf("took a stale list: %v", err)
	}
	d, changes, err := runner.BeginDynamic(context.Background(), plan.ID, "vm-sql01", p.Dynamic.Hash, picks)
	if err != nil || d == nil || len(changes) != 1 {
		t.Fatalf("%v %+v", err, changes)
	}
	runner.RunDynamic(plan.ID, "vm-sql01", *d, changes)
	vm := mbSnapshotVM(runner, plan.ID, "vm-sql01")
	if strings.Join(target.switched, ",") != "APP02" || vm.Rebalance == nil || vm.Rebalance.Kind != "dynamic" || vm.Rebalance.State != "done" || vm.CutoverAt.IsZero() || !strings.Contains(vm.Rebalance.Message, "Dynamic Memory") {
		t.Fatalf("switched %v run %+v", target.switched, vm.Rebalance)
	}
	// A VM that fails stops the run and says so.
	target.in.Nodes = mbDynamicNodes()
	target.fail = "APP02"
	runner2, now2 := mbTestRunner(t, fake)
	runner2.target = target
	plan2, _ := runner2.Create("Wave 2", "vc", mbSettings{StartAt: *now2, SyncMinutes: 30, Concurrency: 2, StartVMs: true}, mbVMs("sql02x"))
	p2, _ := runner2.Placement(context.Background(), plan2.ID, "vm-sql02x")
	_, ch2, err := runner2.BeginDynamic(context.Background(), plan2.ID, "vm-sql02x", p2.Dynamic.Hash, []mbDynPick{{ID: "a2", StartupMB: 8192, MinMB: 4096}, {ID: "a1", StartupMB: 8192, MinMB: 4096}})
	if err != nil {
		t.Fatal(err)
	}
	runner2.RunDynamic(plan2.ID, "vm-sql02x", *p2.Dynamic, ch2)
	vm2 := mbSnapshotVM(runner2, plan2.ID, "vm-sql02x")
	if vm2.Rebalance == nil || vm2.Rebalance.State != "failed" || !strings.Contains(vm2.Rebalance.Error, "heartbeat") || len(target.switched) != 1 {
		t.Fatalf("%+v %v", vm2.Rebalance, target.switched)
	}
}

// A plan's SQL Server or domain controller is never offered.
func TestDynamicMemoryKeepsPlanRolesStatic(t *testing.T) {
	fake := &mbFakeTarget{}
	runner, now := mbTestRunner(t, fake)
	plan, _ := runner.Create("Wave 1", "vc", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2}, mbVMs("app02"))
	if err := runner.SetRole(plan.ID, []string{"vm-app02"}, rcRoleSQL); err != nil {
		t.Fatal(err)
	}
	runner.mu.Lock()
	keep := runner.keepStaticLocked()
	runner.mu.Unlock()
	if !strings.Contains(keep["app02"], "SQL Server") {
		t.Fatalf("%v", keep)
	}
}

func TestDynamicMemoryScriptNeverTurnsAVMOff(t *testing.T) {
	s := mbDynamicScript(mbDynChange{VM: "A'B", ID: "ABC", Node: "N1", MemoryMB: 32768, StartupMB: 16384, MinMB: 8192, MaxMB: 32768}, "Write-Output (%s)")
	for _, want := range []string{"'abc'", "'A''B'", "Heartbeat", "Set-VMMemory -VM $vm -DynamicMemoryEnabled $true", "[int64]16384 * 1MB", "Start-ClusterGroup", "Hyper-V\\Start-VM", "if ($dmStopped)"} {
		if !strings.Contains(s, want) {
			t.Fatalf("script lacks %q", want)
		}
	}
	for _, bad := range []string{"TurnOff", "Remove-", "Stop-ClusterGroup", "Restart-"} {
		if strings.Contains(s, bad) {
			t.Fatalf("script has %q", bad)
		}
	}
}
