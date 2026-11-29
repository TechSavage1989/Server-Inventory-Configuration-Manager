package main

import (
	"strings"
	"testing"
	"time"
)

var bcCutover = time.Date(2026, 11, 29, 14, 0, 0, 0, time.UTC)

func bcTestVM() bcVM {
	return bcVM{Key: "rec-1", Name: "APP01", NewName: "APP01", NewKind: "hyperv", SourceKind: "vmware", CutoverAt: bcCutover, Hostname: "app01.corp.example.com", IPs: []string{"10.0.0.11"}, MACs: []string{"00:50:56:AA:BB:11"}, BIOSUUID: "4210aaaa-0000-0000-0000-000000000001", BIOSSerial: "VMware-42 10 aa aa", OtherNames: []string{vmMigratedName("APP01")}}
}

func bcSnap(resources []acResource, plans []acPlan, statuses map[string]acStatus) *acSnapshot {
	if statuses == nil {
		statuses = map[string]acStatus{}
	}
	return &acSnapshot{Resources: resources, Plans: plans, Statuses: statuses}
}

func bcRun(id string, at time.Time) acStatus {
	return acStatus{ResourceID: id, Policies: []acPolicyRun{{LastSuccess: at}}}
}

func TestBackupCoveragePassesWhenTheNewVMIsBackedUpAfterTheCutover(t *testing.T) {
	snap := bcSnap([]acResource{
		{ID: "r-vmw", Name: vmMigratedName("APP01"), Kind: acKindVMware},
		{ID: "r-hv", Name: "APP01", Kind: acKindHyperV, CreatedAt: bcCutover.Add(time.Hour)},
	}, []acPlan{{ID: "p1", Name: "Gold servers", Enabled: true, Resources: []string{"r-vmw", "r-hv"}}},
		map[string]acStatus{"r-vmw": bcRun("r-vmw", bcCutover.Add(-10*time.Hour)), "r-hv": bcRun("r-hv", bcCutover.Add(12*time.Hour))})
	row := bcCoverage(snap, bcTestVM(), bcCutover.Add(20*time.Hour))
	if row.Check.Status != hvCheckPass || len(row.Fixes) != 0 {
		t.Fatalf("check: %+v fixes %+v", row.Check, row.Fixes)
	}
	if len(row.SourceCover) != 1 || row.SourceCover[0].ResourceID != "r-vmw" || len(row.NewCover) != 1 || row.NewCover[0].ResourceID != "r-hv" {
		t.Fatalf("cover: %+v / %+v", row.SourceCover, row.NewCover)
	}
	if !row.LastBefore.Equal(bcCutover.Add(-10*time.Hour)) || !row.LastSuccess.Equal(bcCutover.Add(12*time.Hour)) {
		t.Fatalf("times: %v %v", row.LastBefore, row.LastSuccess)
	}
	if row.Check.ID != bcCheckCoverage || row.Check.Target != "APP01" || row.Check.Expected == "" || len(row.Check.Evidence) < 2 {
		t.Fatalf("result shape: %+v", row.Check)
	}
}

func TestBackupCoverageOffersTheSourcePlanForAnUncoveredHyperVVM(t *testing.T) {
	snap := bcSnap([]acResource{
		{ID: "r-vmw", Name: "APP01", Kind: acKindVMware},
		{ID: "r-hv", Name: "APP01", Kind: acKindHyperV},
	}, []acPlan{
		{ID: "p1", Name: "Gold servers", Enabled: true, Resources: []string{"r-vmw"}},
		{ID: "p2", Name: "Old weekly", Enabled: false, Resources: []string{"r-vmw"}},
	}, nil)
	row := bcCoverage(snap, bcTestVM(), bcCutover.Add(time.Hour))
	if row.Check.Status != hvCheckFail || row.Check.FixID != bcFixAddToPlan {
		t.Fatalf("check: %+v", row.Check)
	}
	if len(row.Fixes) != 1 || row.Fixes[0].PlanID != "p1" || row.Fixes[0].ResourceID != "r-hv" {
		t.Fatalf("only the enabled source plan is offered, for the Hyper-V VM: %+v", row.Fixes)
	}
}

func TestBackupCoverageFailsWhenTheOnlyPlanIsDisabled(t *testing.T) {
	snap := bcSnap([]acResource{{ID: "r-hv", Name: "APP01", Kind: acKindHyperV}}, []acPlan{{ID: "p2", Name: "Old weekly", Enabled: false, Resources: []string{"r-hv"}}}, nil)
	row := bcCoverage(snap, bcTestVM(), bcCutover.Add(time.Hour))
	if row.Check.Status != hvCheckFail || !strings.Contains(row.Check.Actual, "only in disabled plan") || !strings.Contains(strings.Join(row.Problems, " "), "only plan is disabled") {
		t.Fatalf("disabled plan: %+v %v", row.Check, row.Problems)
	}
	if len(row.Fixes) != 0 {
		t.Fatalf("a disabled plan was offered: %+v", row.Fixes)
	}
}

func TestBackupCoverageCountsAnAgentInsideTheVMAndNeverAddsAHostPlanBesideIt(t *testing.T) {
	agent := acResource{ID: "r-agent", Name: "SOMETHING-ELSE", Kind: acKindAgent, MACs: []string{"00:50:56:AA:BB:11"}}
	hv := acResource{ID: "r-hv", Name: "APP01", Kind: acKindHyperV}
	vmw := acResource{ID: "r-vmw", Name: "APP01", Kind: acKindVMware}
	// The agent's plan moves with it: covered, no fix.
	snap := bcSnap([]acResource{agent, hv, vmw}, []acPlan{{ID: "p1", Name: "Agents", Enabled: true, Resources: []string{"r-agent"}}, {ID: "p3", Name: "VMware hosts", Enabled: true, Resources: []string{"r-vmw"}}},
		map[string]acStatus{"r-agent": bcRun("r-agent", bcCutover.Add(10*time.Hour))})
	row := bcCoverage(snap, bcTestVM(), bcCutover.Add(20*time.Hour))
	if row.Check.Status != hvCheckPass || len(row.Fixes) != 0 {
		t.Fatalf("agent coverage: %+v %+v", row.Check, row.Fixes)
	}
	found := false
	for _, m := range row.Matches {
		if m.Resource.ID == "r-agent" && m.Side == "agent" && strings.Contains(m.By, "MAC") {
			found = true
		}
	}
	if !found {
		t.Fatalf("agent not matched by MAC: %+v", row.Matches)
	}
	// An agent with no plan: still no host-level plan offered.
	snap.Plans = []acPlan{{ID: "p3", Name: "VMware hosts", Enabled: true, Resources: []string{"r-vmw"}}}
	row = bcCoverage(snap, bcTestVM(), bcCutover.Add(20*time.Hour))
	if row.Check.Status != hvCheckFail || len(row.Fixes) != 0 || !strings.Contains(strings.Join(row.Problems, " "), "twice") {
		t.Fatalf("agent without plan: %+v %+v %v", row.Check, row.Fixes, row.Problems)
	}
	// Agent and host-level plan both active: backed up twice.
	snap.Plans = []acPlan{{ID: "p1", Name: "Agents", Enabled: true, Resources: []string{"r-agent"}}, {ID: "p4", Name: "Hyper-V", Enabled: true, Resources: []string{"r-hv"}}}
	row = bcCoverage(snap, bcTestVM(), bcCutover.Add(20*time.Hour))
	if row.Check.Status != hvCheckWarn || !strings.Contains(strings.Join(row.Problems, " "), "Backed up twice") {
		t.Fatalf("twice: %+v %v", row.Check, row.Problems)
	}
}

func TestBackupCoverageWarnsUntilTheFirstBackupAndSaysWhenTheHyperVVMIsMissing(t *testing.T) {
	snap := bcSnap([]acResource{{ID: "r-hv", Name: "APP01", Kind: acKindHyperV}}, []acPlan{{ID: "p1", Name: "Gold", Enabled: true, Resources: []string{"r-hv"}}}, nil)
	row := bcCoverage(snap, bcTestVM(), bcCutover.Add(time.Hour))
	if row.Check.Status != hvCheckWarn {
		t.Fatalf("no backup yet: %+v", row.Check)
	}
	snap = bcSnap([]acResource{{ID: "r-vmw", Name: "APP01", Kind: acKindVMware}}, []acPlan{{ID: "p1", Name: "Gold", Enabled: true, Resources: []string{"r-vmw"}}}, nil)
	row = bcCoverage(snap, bcTestVM(), bcCutover.Add(time.Hour))
	if row.Check.Status != hvCheckFail || len(row.Fixes) != 0 || !strings.Contains(strings.Join(row.Problems, " "), "Register the Hyper-V host") {
		t.Fatalf("missing Hyper-V VM: %+v %v", row.Check, row.Problems)
	}
}

func TestBackupCoverageSidesForAHyperVToHyperVMove(t *testing.T) {
	v := bcTestVM()
	v.SourceKind = "hyperv"
	snap := bcSnap([]acResource{
		{ID: "old", Name: "APP01", Kind: acKindHyperV, CreatedAt: bcCutover.AddDate(-1, 0, 0)},
		{ID: "new", Name: "APP01", Kind: acKindHyperV, CreatedAt: bcCutover.Add(2 * time.Hour)},
	}, []acPlan{{ID: "p1", Name: "Gold", Enabled: true, Resources: []string{"old"}}}, nil)
	row := bcCoverage(snap, v, bcCutover.Add(3*time.Hour))
	if len(row.Fixes) != 1 || row.Fixes[0].ResourceID != "new" {
		t.Fatalf("same-kind sides by registration time: %+v %+v", row.Matches, row.Fixes)
	}
}

func TestFirstBackupCheckRunsTheNextMorning(t *testing.T) {
	loc := time.FixedZone("ET", -5*3600)
	cases := map[string]string{
		"2026-11-29T14:00:00-05:00": "2026-11-30T08:00:00-05:00",
		"2026-11-29T23:30:00-05:00": "2026-11-30T08:00:00-05:00",
		"2026-11-30T02:00:00-05:00": "2026-11-30T08:00:00-05:00",
		"2026-11-30T05:00:00-05:00": "2026-12-01T08:00:00-05:00",
	}
	for in, want := range cases {
		at, _ := time.Parse(time.RFC3339, in)
		if got := bcFirstRunDue(at, loc).Format(time.RFC3339); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
	list, changed := bcScheduleFirstRuns(nil, []bcVM{bcTestVM()}, loc)
	if !changed || len(list) != 1 || list[0].Key != "rec-1" {
		t.Fatalf("schedule: %+v", list)
	}
	if _, changed = bcScheduleFirstRuns(list, []bcVM{bcTestVM()}, loc); changed {
		t.Fatal("a cutover was scheduled twice")
	}
	view := &bcSourceView{FirstRuns: list, Coverage: []bcRow{{VM: bcTestVM(), LastSuccess: bcCutover.Add(-time.Hour)}}}
	if r := bcFirstRunChecks(view, bcCutover.Add(time.Hour)); len(r) != 1 || r[0].Status != hvCheckSkip {
		t.Fatalf("before it is due: %+v", r)
	}
	if r := bcFirstRunChecks(view, list[0].Due.Add(time.Minute)); len(r) != 1 || r[0].Status != hvCheckFail {
		t.Fatalf("no backup by morning: %+v", r)
	}
	view.Coverage[0].LastSuccess = bcCutover.Add(10 * time.Hour)
	if r := bcFirstRunChecks(view, list[0].Due.Add(time.Minute)); len(r) != 1 || r[0].Status != hvCheckPass {
		t.Fatalf("backed up by morning: %+v", r)
	}
}

func TestIdentityMapExplainsOldAndNewRecords(t *testing.T) {
	snap := bcSnap([]acResource{
		{ID: "r-vmw", Name: "APP01", Kind: acKindVMware},
		{ID: "r-hv", Name: "APP01", Kind: acKindHyperV},
	}, nil, nil)
	devices := []idDevice{
		{Name: "APP01", LastSeen: bcCutover.Add(-time.Hour)},
		{Name: "APP01-2", Hostname: "app01", LastSeen: bcCutover.Add(5 * time.Hour)},
		{Name: "DB01", Serial: "nothing", LastSeen: bcCutover},
	}
	row := idMap(snap, devices, bcTestVM(), bcCutover.Add(6*time.Hour))
	if row.Check.Status != hvCheckWarn {
		t.Fatalf("duplicates: %+v", row.Check)
	}
	notes := strings.Join(row.Notes, " ")
	if !strings.Contains(notes, "old vmware vm record") || !strings.Contains(notes, "stopped reporting before the cutover") || !strings.Contains(notes, "BIOS UUID") {
		t.Fatalf("notes: %s", notes)
	}
	rmm := 0
	for _, e := range row.Entries {
		if e.Source == "RMM" {
			rmm++
		}
	}
	if rmm != 2 {
		t.Fatalf("DB01 matched or a device was missed: %+v", row.Entries)
	}
	// One of each: pass.
	row = idMap(bcSnap([]acResource{{ID: "r-hv", Name: "APP01", Kind: acKindHyperV}}, nil, nil), devices[1:2], bcTestVM(), bcCutover.Add(6*time.Hour))
	if row.Check.Status != hvCheckPass {
		t.Fatalf("single records: %+v %v", row.Check, row.Notes)
	}
	// Matched by BIOS serial alone.
	if by := idMatchDevice(bcTestVM(), idDevice{Name: "X", Serial: "VMware-42 10 AA AA"}); !strings.Contains(by, "serial") {
		t.Fatalf("serial match: %q", by)
	}
}

func TestBackupChecksRunThroughTheCheckEngine(t *testing.T) {
	v := bcTestVM()
	snap := bcSnap([]acResource{{ID: "r-hv", Name: "APP01", Kind: acKindHyperV}}, nil, nil)
	view := &bcSourceView{Coverage: bcCoverageAll(snap, []bcVM{v}, bcCutover), Identity: idMapAll(snap, nil, []bcVM{v}, bcCutover)}
	in := &hvCheckInput{Sources: map[string]any{bcCheckSource: view}, Errors: map[string]string{}, Now: bcCutover}
	results := hvRunChecks(hvChecksFor("watch", hvCheckPost), in)
	ids := map[string]string{}
	for _, r := range results {
		ids[r.ID] = r.Status
	}
	if ids[bcCheckCoverage] != hvCheckFail || ids[idCheckDuplicate] != hvCheckPass {
		t.Fatalf("results: %+v", results)
	}
	in = &hvCheckInput{Sources: map[string]any{}, Errors: map[string]string{bcCheckSource: "not set up"}, Now: bcCutover}
	for _, r := range hvRunChecks(hvChecksFor("watch", hvCheckPost), in) {
		if (r.ID == bcCheckCoverage || r.ID == idCheckDuplicate || r.ID == bcCheckFirstRun) && r.Status != hvCheckSkip {
			t.Fatalf("without Acronis set up: %+v", r)
		}
	}
	if fix := hvCheckFixes()[bcFixAddToPlan]; fix.Kind != "endpoint" || fix.Endpoint == "" {
		t.Fatalf("fix: %+v", fix)
	}
}

func TestBcVMFromRecordTakesAddressesAndIdentityFromTheInventory(t *testing.T) {
	rec := rbRecord{ID: "r1", Name: "APP01", CutoverAt: bcCutover, Source: rbSource{Kind: "vmware", Name: "APP01"}, New: rbNew{Kind: "hyperv", Name: "APP01"}}
	vm := &vmMachine{Name: "APP01", GuestHostName: "app01.corp.example.com", IPAddress: "10.0.0.11", BIOSUUID: "u", BIOSSerial: "s", NICs: []vmNIC{{MAC: "00:50:56:aa:bb:11", IPAddresses: []string{"10.0.0.11", "fe80::1", "10.0.1.11"}}}}
	v := bcVMFromRecord(rec, vm)
	if strings.Join(v.IPs, ",") != "10.0.0.11,10.0.1.11" || strings.Join(v.MACs, ",") != "00:50:56:AA:BB:11" || v.Hostname == "" || v.BIOSUUID != "u" {
		t.Fatalf("vm: %+v", v)
	}
	if !bcVMNameMatches(v, vmMigratedName("APP01")) {
		t.Fatal("the MIGRATED name is not matched")
	}
}

func TestBackupFixIsPreviewedAndBoundToItsHash(t *testing.T) {
	gold := bcFix{ID: "backup.addtoplan", PlanID: "p-gold", PlanName: "Gold servers", ResourceID: "r-hv", ResourceName: "APP01"}
	silver := bcFix{ID: "backup.addtoplan", PlanID: "p-silver", PlanName: "Silver", ResourceID: "r-hv", ResourceName: "APP01"}
	rows := []bcRow{
		{VM: bcVM{Key: "rb-1", NewName: "APP01"}, Fixes: []bcFix{gold}},
		{VM: bcVM{Key: "rb-2", NewName: "SQL01"}, Fixes: []bcFix{gold, silver}},
		{VM: bcVM{Key: "rb-3", NewName: "WEB01"}},
	}
	key, fix, err := bcFindFix(rows, "", "app01", "", "")
	if err != nil || key != "rb-1" || fix.PlanID != "p-gold" {
		t.Fatalf("target lookup = %q %+v %v", key, fix, err)
	}
	if _, _, err := bcFindFix(rows, "rb-2", "", "", ""); err == nil {
		t.Fatal("two plans must not be guessed")
	}
	if _, fix, err := bcFindFix(rows, "rb-2", "", "p-silver", "r-hv"); err != nil || fix.PlanID != "p-silver" {
		t.Fatalf("explicit plan = %+v %v", fix, err)
	}
	if _, _, err := bcFindFix(rows, "rb-3", "", "", ""); err == nil {
		t.Fatal("a VM with no fix must be refused")
	}
	if _, _, err := bcFindFix(rows, "", "", "", ""); err == nil {
		t.Fatal("a request naming no VM must be refused")
	}
	p := bcPreviewFix("rb-1", gold)
	if p.Hash != bcFixHash("rb-1", gold) || p.Expected != "APP01" || len(p.Steps) == 0 {
		t.Fatalf("preview = %+v", p)
	}
	if bcFixHash("rb-1", gold) == bcFixHash("rb-1", silver) || bcFixHash("rb-1", gold) == bcFixHash("rb-2", gold) {
		t.Fatal("the hash must bind the VM and the plan")
	}
}
