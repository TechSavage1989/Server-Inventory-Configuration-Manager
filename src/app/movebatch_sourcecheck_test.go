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

// rcSourceTarget answers the check after a rollback: errors first (the old
// server is still starting), then a result.
type rcSourceTarget struct {
	*rcFullReadTarget
	mu     sync.Mutex
	errs   []error
	result *vmPreflight
	tries  int
}

func (f *rcSourceTarget) CheckSourceAfterRollback(ctx context.Context, plan *mbPlan, vm *mbVM, roles []string, log func(string)) (*vmPreflight, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.tries++
	if len(f.errs) > 0 {
		err := f.errs[0]
		f.errs = f.errs[1:]
		return nil, err
	}
	return f.result, nil
}

// TestOldServerIsCheckedAfterARollback: a rolled-back SQL Server's old
// server is tried while it starts, then its result is kept on the rollback;
// a VM without a role is not checked.
func TestOldServerIsCheckedAfterARollback(t *testing.T) {
	target := &rcSourceTarget{rcFullReadTarget: &rcFullReadTarget{mbFakeTarget: &mbFakeTarget{}, roles: map[string][]string{"dental": {rcRoleSQL}}},
		errs: []error{errors.New("WinRM cannot complete the operation"), errors.New("WinRM cannot complete the operation")}, result: rcHealthySQL()}
	runner := newMBRunner(filepath.Join(t.TempDir(), "plans.json"), target)
	now := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	runner.now = func() time.Time { return now }
	if err := runner.Load(); err != nil {
		t.Fatal(err)
	}
	plan, err := runner.Create("P", "vc", mbSettings{SyncMinutes: 60, Concurrency: 4}, mbVMs("dental", "app01"))
	if err != nil {
		t.Fatal(err)
	}
	runner.mu.Lock()
	for i, vm := range plan.VMs {
		vm.State, vm.HyperVID = mbDone, []string{"id-dental", "id-app01"}[i]
	}
	runner.mu.Unlock()
	for _, id := range []string{"id-dental", "id-app01"} {
		if !runner.MarkRolledBack("P", id, "x", "HV01", "Rolled back.", false, now) {
			t.Fatal("not marked")
		}
	}
	waits := 0
	runner.CheckSourceAfterRollback("P", "id-dental", func(time.Duration) bool { waits++; return true })
	if target.tries != 3 || waits != 2 {
		t.Fatalf("the old server is tried while it starts: %d tries, %d waits", target.tries, waits)
	}
	var dental, app *mbVM
	for _, v := range plan.VMs {
		switch v.Name {
		case "dental":
			dental = v
		case "app01":
			app = v
		}
	}
	if dental == nil || dental.RolledBack.SourceCheck == nil || !dental.RolledBack.SourceCheck.Passed() || dental.RolledBack.SourceCheck.Running {
		t.Fatalf("the result is kept on the rollback: %+v", dental)
	}
	runner.CheckSourceAfterRollback("P", "id-app01", nil)
	if target.tries != 3 || app.RolledBack.SourceCheck != nil {
		t.Fatalf("a VM without a role is not checked: %d", target.tries)
	}
	// An old server that never answers: tried until the limit, then a block.
	target.errs = make([]error, mbSourceCheckTries+5)
	for i := range target.errs {
		target.errs[i] = errors.New("WinRM cannot complete the operation")
	}
	target.tries = 0
	runner.CheckSourceAfterRollback("P", "id-dental", func(time.Duration) bool { return true })
	if target.tries != mbSourceCheckTries {
		t.Fatalf("tries stop at the limit: %d", target.tries)
	}
	if sc := dental.RolledBack.SourceCheck; sc.Passed() || !strings.Contains(sc.Blocks[0], "after the rollback") {
		t.Fatalf("an old server that never answers is a failed check: %+v", sc)
	}
	if err := runner.CheckSourceNow(plan.ID, "vm-app01"); err != nil {
		t.Fatalf("a rolled-back VM can be checked again: %v", err)
	}
}
