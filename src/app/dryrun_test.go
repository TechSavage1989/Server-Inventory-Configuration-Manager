package main

import (
	"strings"
	"testing"
)

func drSampleInventory() *vmInventory {
	gib := int64(1 << 30)
	return &vmInventory{Server: "vc.example.com",
		Datastores: []vmDatastore{{Name: "DS1", Datacenter: "DC", CapacityBytes: 1000 * gib, FreeBytes: 60 * gib}, {Name: "DS2", Datacenter: "DC", CapacityBytes: 2000 * gib, FreeBytes: 1500 * gib}},
		VMs: []vmMachine{
			{ID: "vm-1", Name: "APP01", Datacenter: "DC", UsedBytes: 100 * gib, Disks: []vmDisk{{Datastore: "DS1", CapacityBytes: 200 * gib}}},
			{ID: "vm-2", Name: "SQL01", Datacenter: "DC", UsedBytes: 400 * gib, Disks: []vmDisk{{Datastore: "DS2", CapacityBytes: 500 * gib}}},
			{ID: "vm-3", Name: "DESK01", Datacenter: "DC", ProvisionedBytes: 50 * gib, Disks: []vmDisk{{Datastore: "DS2", CapacityBytes: 50 * gib}}},
		}}
}

// Without history the dry run assumes a rate and change and says so; it
// spreads the first copies over the lanes and flags room it lacks.
func TestDryRunEstimatesWithAssumptions(t *testing.T) {
	gib := int64(1 << 30)
	in := drInput{Server: "vc.example.com", VMIDs: []string{"vm-1", "vm-2", "vm-3", "vm-missing"}, SyncMinutes: 60, Concurrency: 2, FixUp: true}
	r, err := drEstimate(in, drSampleInventory(), drHistory{change: map[string]int64{}}, 400*gib, vmThrottleSchedule{}, defaultPGSettings())
	if err != nil {
		t.Fatal(err)
	}
	if r.RateMeasured || r.Rate != drAssumedRate || len(r.VMs) != 3 || len(r.Assumptions) < 2 {
		t.Fatalf("%+v", r)
	}
	// SQL01 alone on one lane; APP01 and DESK01 on the other.
	sql := drSeconds(400*gib, drAssumedRate)
	if r.SeedSeconds != sql || r.SeedBytes != 550*gib {
		t.Fatalf("seed %d bytes %d, want %d", r.SeedSeconds, r.SeedBytes, sql)
	}
	if r.CopyOK || !strings.Contains(strings.Join(r.Warnings, " "), "copy folder") {
		t.Fatalf("not enough room was not flagged: %v", r.Warnings)
	}
	if !strings.Contains(strings.Join(r.Warnings, " "), "DS1") || strings.Contains(strings.Join(r.Warnings, " "), "DS2 has") {
		t.Fatalf("datastores: %v", r.Warnings)
	}
	if !strings.Contains(strings.Join(r.Warnings, " "), "vm-missing") {
		t.Fatal("a VM not in the inventory was not named")
	}
	for _, vm := range r.VMs {
		if vm.Name == "DESK01" && (vm.UsedBytes != 50*gib || vm.Note == "") {
			t.Fatalf("unknown used size: %+v", vm)
		}
		if vm.CutoverSeconds <= int64((drShutdown + drCreate + drFixUp).Seconds()) {
			t.Fatalf("cutover too short: %+v", vm)
		}
	}
}

// Measured rounds replace the assumptions, a limit slows the copies, and a
// VM copied at its cutover adds no seed and a long cutover.
func TestDryRunUsesMeasuredRoundsAndLimits(t *testing.T) {
	gib := int64(1 << 30)
	plans := []*mbPlan{{Settings: mbSettings{SyncMinutes: 30}, VMs: []*mbVM{
		{ID: "vm-1", Seeded: true, Rounds: 4, LastMode: "changed", LastRead: 2 * gib, LastSeconds: 100},
		{ID: "other", LastRead: 10 * gib, LastSeconds: 200},
		{ID: "tiny", LastRead: 1 << 20, LastSeconds: 600},
	}}}
	history := drHistoryFrom(plans)
	if len(history.rates) != 2 || history.change["vm-1"] != 2*gib*48 {
		t.Fatalf("%+v", history)
	}
	in := drInput{VMIDs: []string{"vm-1", "vm-2"}, Methods: map[string]string{"vm-2": mbMethodOffline}, SyncMinutes: 60, Concurrency: 2}
	r, err := drEstimate(in, drSampleInventory(), history, -1, vmThrottleSchedule{LimitMbps: 400}, defaultPGSettings())
	if err != nil {
		t.Fatal(err)
	}
	if !r.RateMeasured || r.RateFrom != 2 || r.LimitMbps != 400 || !r.CopyOK {
		t.Fatalf("%+v", r)
	}
	lane := float64(400) * 1000 * 1000 / 8 / 2
	var app, sql drVM
	for _, vm := range r.VMs {
		if vm.ID == "vm-1" {
			app = vm
		} else {
			sql = vm
		}
	}
	if !app.ChangeMeasured || app.SeedSeconds != drSeconds(100*gib, lane) {
		t.Fatalf("app: %+v", app)
	}
	if sql.SeedSeconds != 0 || sql.SyncBytes != 0 || sql.CutoverSeconds <= app.CutoverSeconds || r.SeedBytes != 100*gib {
		t.Fatalf("offline: %+v total %d", sql, r.SeedBytes)
	}
	if limit := drLimitMbps(vmThrottleSchedule{LimitMbps: 400, BusinessMbps: 100}, vmThrottleSchedule{LimitMbps: 200}); limit != 100 {
		t.Fatalf("limit %d", limit)
	}
	if _, err := drEstimate(drInput{}, drSampleInventory(), history, -1, vmThrottleSchedule{}, defaultPGSettings()); err == nil {
		t.Fatal("no VMs was accepted")
	}
}
