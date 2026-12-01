package main

import (
	"strings"
	"testing"
	"time"
)

func TestSizeOnHyperVChangesOnlyTheNewVM(t *testing.T) {
	m := vmMachine{Name: "MATCHC-DC01", GuestOS: "Microsoft Windows Server 2022 (64-bit)", MemoryMB: 16384, CPUs: 8, CoresPerSocket: 8}
	if _, err := mbCheckSize(mbSize{MemoryMB: 100}); err == nil {
		t.Fatal("100 MB was taken")
	}
	if _, err := mbCheckSize(mbSize{CPUs: 999}); err == nil {
		t.Fatal("999 processors were taken")
	}
	s, err := mbCheckSize(mbSize{MemoryMB: 8191, CPUs: 4, Dynamic: true})
	if err != nil || s.MemoryMB != 8192 {
		t.Fatalf("%v %+v", err, s)
	}
	sized, dyn := mbSized(m, &s)
	if sized.MemoryMB != 8192 || sized.CPUs != 4 || sized.CoresPerSocket != 4 || dyn == nil || dyn.MinMB != 4096 || dyn.MaxMB != 16384 {
		t.Fatalf("%+v %+v", sized, dyn)
	}
	if m.MemoryMB != 16384 {
		t.Fatal("the source was changed")
	}
	plan, err := mbHyperVPlanFor(m, &mbVM{Size: &s}, nil, vmHyperVOptions{Disks: []string{`C:\VMs\dc01.vhdx`}})
	if err != nil {
		t.Fatal(err)
	}
	script := plan.Script()
	for _, want := range []string{"-MemoryStartupBytes 8589934592", "-Count 4", "-DynamicMemoryEnabled $true -MinimumBytes 4294967296 -StartupBytes 8589934592 -MaximumBytes 17179869184"} {
		if !strings.Contains(script, want) {
			t.Fatalf("script lacks %q", want)
		}
	}
	// No size keeps the source and fixed memory.
	plan, _ = mbHyperVPlanFor(m, &mbVM{}, nil, vmHyperVOptions{Disks: []string{`C:\VMs\dc01.vhdx`}})
	if !strings.Contains(plan.Script(), "-DynamicMemoryEnabled $false") || plan.MemoryBytes != 16384<<20 || plan.CPUs != 8 {
		t.Fatalf("%+v", plan)
	}
}

func TestSizeWarningsSayWhatTheGuestNeeds(t *testing.T) {
	dc := vmMachine{Name: "DC01", GuestOS: "Microsoft Windows Server 2019 (64-bit)", MemoryMB: 8192, CPUs: 4}
	w := strings.Join(mbSizeWarnings(dc, &mbSize{MemoryMB: 2048, CPUs: 2}), " ")
	for _, want := range []string{"2.0 GB is below the 4.0 GB a domain controller needs", "It had 8.0 GB on VMware", "It had 4 processors"} {
		if !strings.Contains(w, want) {
			t.Fatalf("%q lacks %q", w, want)
		}
	}
	if w := mbSizeWarnings(dc, &mbSize{MemoryMB: 6144}); strings.Contains(strings.Join(w, " "), "needs") {
		t.Fatalf("warned at 6 GB: %v", w)
	}
	win11 := vmMachine{Name: "DESK01", GuestOS: "Microsoft Windows 11 (64-bit)", MemoryMB: 8192, CPUs: 2}
	if w := strings.Join(mbSizeWarnings(win11, &mbSize{MemoryMB: 3072}), " "); !strings.Contains(w, "Windows 11") {
		t.Fatal(w)
	}
	sql := vmMachine{Name: "APPSQL01", GuestOS: "Microsoft Windows Server 2022 (64-bit)", MemoryMB: 32768, CPUs: 8}
	if w := strings.Join(mbSizeWarnings(sql, &mbSize{MemoryMB: 16384, Dynamic: true}), " "); !strings.Contains(w, "fixed amount") {
		t.Fatal(w)
	}
	if mbSizeWarnings(sql, nil) != nil {
		t.Fatal("warned with no size")
	}
}

// No node has room: the reading offers the most memory a node can give.
func TestPlacementOffersStartingWithLessMemory(t *testing.T) {
	in := mbPlaceInput{Planned: "HV-HOST02", CanMove: true, NeedMB: 64 * 1024, MinMB: 4096, MinWhat: "a domain controller", Nodes: mbRoomNodes()}
	p := mbDecidePlacement("DC01", "", in, time.Now())
	if p.Chosen != "" || p.FitMB != 36*1024 || p.FitNode != "HV-HOST01" || !strings.Contains(p.Why, "would start on HV-HOST01 with 36.0 GB") || p.FitWarn != "" {
		t.Fatalf("%+v", p)
	}
	// Copies on one node's drive: only that node's memory counts, less what
	// a start takes on top (mbMemoryHeadroomMB): 5.2 GB free gives 3 GB.
	in.MinMB, in.CanMove, in.NeedMB = 2048, false, 16*1024
	p = mbDecidePlacement("DC01", "", in, time.Now())
	if p.FitNode != "HV-HOST02" || p.FitMB != 3*1024 || p.FitWarn != "" {
		t.Fatalf("%+v", p)
	}
	in.MinMB = 8192
	if p := mbDecidePlacement("DC01", "", in, time.Now()); !strings.Contains(p.FitWarn, "below the 8.0 GB a domain controller needs") {
		t.Fatalf("%+v", p)
	}
}

func TestSetSizeOnAPlanVM(t *testing.T) {
	fake := &mbFakeTarget{}
	runner, now := mbTestRunner(t, fake)
	plan, _ := runner.Create("Wave 1", "vc", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2, StartVMs: true}, mbVMs("app01"))
	if _, err := runner.SetSize(plan.ID, []string{"vm-app01"}, mbSize{MemoryMB: 10}); err == nil {
		t.Fatal("a bad size was taken")
	}
	if _, err := runner.SetSize(plan.ID, []string{"vm-app01"}, mbSize{MemoryMB: 4096, CPUs: 2}); err != nil {
		t.Fatal(err)
	}
	if vm := mbSnapshotVM(runner, plan.ID, "vm-app01"); vm.Size == nil || vm.Size.MemoryMB != 4096 || vm.Size.CPUs != 2 {
		t.Fatalf("%+v", vm.Size)
	}
	if _, err := runner.SetSize(plan.ID, []string{"vm-app01"}, mbSize{}); err != nil {
		t.Fatal(err)
	}
	if vm := mbSnapshotVM(runner, plan.ID, "vm-app01"); vm.Size != nil {
		t.Fatalf("%+v", vm.Size)
	}
	runner.Sweep()
	_ = runner.ScheduleCutover(plan.ID, []string{"vm-app01"}, *now)
	runner.Sweep()
	if _, err := runner.SetSize(plan.ID, []string{"vm-app01"}, mbSize{MemoryMB: 4096}); err == nil || !strings.Contains(err.Error(), "already cut over") {
		t.Fatalf("changed a cut-over VM: %v", err)
	}
}
