package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// rcGateTarget answers the check before a cutover with a set result.
type rcGateTarget struct {
	*rcFullReadTarget
	mu      sync.Mutex
	result  *vmPreflight
	err     error
	checked int
}

func (f *rcGateTarget) CheckBeforeCutover(ctx context.Context, plan *mbPlan, vm *mbVM, roles []string, log func(string)) (*vmPreflight, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.checked++
	return f.result, "", f.err
}

func rcHealthySQL() *vmPreflight {
	return &vmPreflight{Computer: "DENTAL", Via: "winrm", Facts: &vmPreflightFacts{Computer: "DENTAL", SQL: &vmPreflightSQL{Checked: true, Instances: []vmPreflightInstance{{
		Name: "MSSQLSERVER", ServiceState: "Running",
		Databases: []vmPreflightDatabase{{Name: "master", Recovery: "SIMPLE", State: "ONLINE", FullAgeHours: 10}, {Name: "Dental", Recovery: "SIMPLE", State: "ONLINE", FullAgeHours: 10}},
	}}}}}
}

func TestGateJudgesTheOldServer(t *testing.T) {
	now := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	if g := rcJudgeGate([]string{rcRoleSQL}, rcHealthySQL(), nil, now); !g.Passed() {
		t.Fatalf("a healthy SQL Server passes: %+v", g)
	}
	offline := rcHealthySQL()
	offline.Facts.SQL.Instances[0].Databases[1].State = "RECOVERY_PENDING"
	if g := rcJudgeGate([]string{rcRoleSQL}, offline, nil, now); g.Passed() || !strings.Contains(strings.Join(g.Blocks, " "), "Dental") {
		t.Fatalf("a database that is not online blocks: %+v", g)
	}
	old := rcHealthySQL()
	old.Facts.SQL.Instances[0].Databases[1].FullAgeHours = 400
	if g := rcJudgeGate([]string{rcRoleSQL}, old, nil, now); g.Passed() {
		t.Fatalf("no recent full backup blocks: %+v", g)
	}
	if g := rcJudgeGate([]string{rcRoleDC}, old, nil, now); !g.Passed() {
		t.Fatalf("SQL Server findings do not block a VM set only as a domain controller: %+v", g)
	}
	if g := rcJudgeGate([]string{rcRoleSQL}, nil, errors.New("WinRM cannot complete the operation"), now); g.Passed() || !strings.Contains(g.Blocks[0], "could not be checked") {
		t.Fatalf("an old server that cannot be checked blocks: %+v", g)
	}
}

func rcGateRunner(t *testing.T, target *rcGateTarget, settings mbSettings) (*mbRunner, *mbPlan, time.Time) {
	t.Helper()
	runner := newMBRunner(filepath.Join(t.TempDir(), "plans.json"), target)
	now := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	runner.now = func() time.Time { return now }
	if err := runner.Load(); err != nil {
		t.Fatal(err)
	}
	settings.SyncMinutes, settings.Concurrency = 60, 4
	plan, err := runner.Create("P", "vc", settings, mbVMs("dental"))
	if err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	runner.SetTestCheck(plan.ID, "vm-dental", &rcTestCheck{TestVM: "dental-TEST", State: rcPassed, Finished: now})
	return runner, plan, now
}

func rcGateVM(runner *mbRunner, planID string) mbVM {
	runner.mu.Lock()
	defer runner.mu.Unlock()
	plan, _ := runner.planLocked(planID)
	return *mbFindVM(plan, "vm-dental")
}

// TestBlockedGateChangesNothing: a SQL Server whose old server fails its
// checks is not shut down or copied; cutting over without the checks works.
func TestBlockedGateChangesNothing(t *testing.T) {
	bad := rcHealthySQL()
	bad.Facts.SQL.Instances[0].Databases[1].State = "SUSPECT"
	target := &rcGateTarget{rcFullReadTarget: &rcFullReadTarget{mbFakeTarget: &mbFakeTarget{}, roles: map[string][]string{"dental": {rcRoleSQL}}}, result: bad}
	runner, plan, now := rcGateRunner(t, target, mbSettings{})
	rounds := len(target.why["dental"])
	if err := runner.ScheduleCutover(plan.ID, []string{"vm-dental"}, now); err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	vm := rcGateVM(runner, plan.ID)
	if target.checked != 1 || len(target.why["dental"]) != rounds {
		t.Fatalf("the cutover must stop before any round: checked %d, rounds %d to %d", target.checked, rounds, len(target.why["dental"]))
	}
	if vm.State == mbDone || vm.State == mbFailed || !vm.CutoverAt.IsZero() || vm.Gate == nil || vm.Gate.Passed() {
		t.Fatalf("a blocked cutover is not a failure, is not tried again and keeps the reason: %+v", vm)
	}
	if err := runner.CutOverWithoutChecks(plan.ID, []string{"vm-dental"}, "wrong"); err == nil {
		t.Fatal("cutting over without the checks needs the plan's name")
	}
	if err := runner.CutOverWithoutChecks(plan.ID, []string{"vm-dental"}, "P"); err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	vm = rcGateVM(runner, plan.ID)
	if vm.State != mbDone || target.checked != 1 || !vm.GateOverride.IsZero() {
		t.Fatalf("cut over without the checks once: state %s, checked %d, override %v", vm.State, target.checked, vm.GateOverride)
	}
}

func TestPassedGateCutsOverAndTheSettingTurnsItOff(t *testing.T) {
	target := &rcGateTarget{rcFullReadTarget: &rcFullReadTarget{mbFakeTarget: &mbFakeTarget{}, roles: map[string][]string{"dental": {rcRoleSQL}}}, result: rcHealthySQL()}
	runner, plan, now := rcGateRunner(t, target, mbSettings{})
	if err := runner.ScheduleCutover(plan.ID, []string{"vm-dental"}, now); err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	if vm := rcGateVM(runner, plan.ID); vm.State != mbDone || vm.Gate == nil || !vm.Gate.Passed() || target.checked != 1 {
		t.Fatalf("a passed check cuts over: %+v", vm)
	}
	off := &rcGateTarget{rcFullReadTarget: &rcFullReadTarget{mbFakeTarget: &mbFakeTarget{}, roles: map[string][]string{"dental": {rcRoleSQL}}}, err: errors.New("unreachable")}
	runner, plan, now = rcGateRunner(t, off, mbSettings{SkipRoleGate: true})
	if err := runner.ScheduleCutover(plan.ID, []string{"vm-dental"}, now); err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	if vm := rcGateVM(runner, plan.ID); vm.State != mbDone || off.checked != 0 {
		t.Fatalf("with the check turned off the cutover runs without it: %s %d", vm.State, off.checked)
	}
}
