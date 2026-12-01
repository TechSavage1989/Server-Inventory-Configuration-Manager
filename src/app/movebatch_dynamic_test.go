package main

import (
	"strings"
	"testing"
	"time"
)

// Dynamic memory gets a range around its startup memory: half of it, never
// below what the guest needs, up to the VMware size.
func TestDynamicMemoryRangeAndChecks(t *testing.T) {
	m := vmMachine{Name: "APP01", MemoryMB: 16384, GuestOS: "Microsoft Windows Server 2022 (64-bit)"}
	if min, max := mbDynamicRange(8192, 16384, m); min != 4096 || max != 16384 {
		t.Fatalf("range %d to %d", min, max)
	}
	if min, max := mbDynamicRange(2048, 1024, m); min != 2048 || max != 2048 {
		t.Fatalf("small range %d to %d", min, max)
	}
	if s, err := mbCheckSize(mbSize{MemoryMB: 8192, MinMB: 9000}); err != nil || s.MinMB != 0 {
		t.Fatalf("a range without dynamic memory must be dropped: %+v %v", s, err)
	}
	for _, bad := range []mbSize{
		{MemoryMB: 8192, Dynamic: true, MinMB: 9000},
		{MemoryMB: 8192, Dynamic: true, MaxMB: 4096},
		{Dynamic: true, MinMB: 8192, MaxMB: 4096},
		{MemoryMB: 8192, Dynamic: true, MinMB: 100},
	} {
		if _, err := mbCheckSize(bad); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
	sized, dyn := mbSized(m, &mbSize{MemoryMB: 8192, Dynamic: true, MinMB: 4096, MaxMB: 12288})
	if sized.MemoryMB != 8192 || dyn == nil || dyn.MinMB != 4096 || dyn.MaxMB != 12288 {
		t.Fatalf("sized %+v %+v", sized, dyn)
	}
}

// With no node that has room, placement offers dynamic memory for a VM that
// can take it, starting with what fits and growing to the VMware size, but
// never for SQL Server or Exchange.
func TestPlacementOffersDynamicMemoryWhenNothingFits(t *testing.T) {
	nodes := mbRoomNodes()
	nodes[0].AvailableMB = 10 * 1024
	in := mbPlaceInput{Planned: "HV-HOST02", CanMove: true, NeedMB: 16 * 1024, SourceMB: 16 * 1024, DynamicOK: true, DynMinMB: 2048, Nodes: nodes}
	p := mbDecidePlacement("APP01", "", in, time.Now())
	if p.Chosen != "" || p.FitMB == 0 || !p.FitDynamic || p.FitMaxMB != 16*1024 || p.FitMinMB < 2048 || p.FitMinMB > p.FitMB {
		t.Fatalf("%+v", p)
	}
	in.DynamicOK = false
	if p := mbDecidePlacement("SQL01", "", in, time.Now()); p.FitDynamic {
		t.Fatalf("offered dynamic memory to SQL Server: %+v", p)
	}
	if !mbKeepsOwnMemory(vmMachine{Name: "EXCH01"}) || mbKeepsOwnMemory(vmMachine{Name: "APP01"}) {
		t.Fatal("mbKeepsOwnMemory")
	}
	if text := mbSizeText(vmMachine{Name: "APP01", MemoryMB: 16384, CPUs: 4}, &mbSize{MemoryMB: 8192, Dynamic: true, MinMB: 4096, MaxMB: 16384}); !strings.Contains(text, "dynamic") {
		t.Fatalf("size text %q", text)
	}
}
