package main

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"
)

// mbSeenTarget records the settings each VM's cutover was given.
type mbSeenTarget struct {
	mbFakeTarget
	seenMu sync.Mutex
	seen   map[string]mbSettings
}

func (f *mbSeenTarget) Create(ctx context.Context, plan *mbPlan, vm *mbVM, result *vmMoveResult, log func(string)) (string, []string, error) {
	f.seenMu.Lock()
	f.seen[vm.Name] = plan.Settings
	f.seenMu.Unlock()
	return f.mbFakeTarget.Create(ctx, plan, vm, result, log)
}

func TestVMOverridesChangeOnlyThatVMsCutover(t *testing.T) {
	target := &mbSeenTarget{seen: map[string]mbSettings{}}
	runner := newMBRunner(t.TempDir()+"/plans.json", target)
	now := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	runner.now = func() time.Time { return now }
	if err := runner.Load(); err != nil {
		t.Fatal(err)
	}
	plan, err := runner.Create("Dental", "vc.example.com", mbSettings{SyncMinutes: 30, Concurrency: 2, KeepMAC: true, StartVMs: true}, mbVMs("DESK01", "SQL01"))
	if err != nil {
		t.Fatal(err)
	}
	// Same as the plan: nothing is kept, so the VM follows the plan.
	f := false
	if _, err := runner.SetOverrides(plan.ID, []string{"vm-DESK01"}, mbOverrides{NewIdentity: &f}); err != nil {
		t.Fatal(err)
	}
	if v := runner.plans[0].VMs[0]; v.Overrides != nil {
		t.Fatalf("a value equal to the plan's was kept: %+v", v.Overrides)
	}
	yes, ten := true, 10
	if _, err := runner.SetOverrides(plan.ID, []string{"vm-DESK01"}, mbOverrides{NewIdentity: &yes, SyncMinutes: &ten}); err != nil {
		t.Fatal(err)
	}
	bad := 1
	if _, err := runner.SetOverrides(plan.ID, []string{"vm-DESK01"}, mbOverrides{SyncMinutes: &bad}); err == nil {
		t.Fatal("a 1-minute sync was taken")
	}
	// The sync interval is the VM's own.
	desk, sql := runner.plans[0].VMs[0], runner.plans[0].VMs[1]
	desk.LastAttempt, sql.LastAttempt = now, now
	if got := mbNextSync(runner.plans[0], desk).Sub(now); got != 10*time.Minute {
		t.Fatalf("DESK01 syncs after %v", got)
	}
	if got := mbNextSync(runner.plans[0], sql).Sub(now); got != 30*time.Minute {
		t.Fatalf("SQL01 syncs after %v", got)
	}
	desk.LastAttempt, sql.LastAttempt = time.Time{}, time.Time{}
	runner.Sweep()
	if err := runner.ScheduleCutoverAt(plan.ID, []string{"vm-DESK01", "vm-SQL01"}, now, time.Time{}); err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	runner.Sweep()
	if s, ok := target.seen["DESK01"]; !ok || !s.NewIdentity || !s.KeepMAC {
		t.Fatalf("DESK01 cut over with %+v (%v)", s, ok)
	}
	if s, ok := target.seen["SQL01"]; !ok || s.NewIdentity {
		t.Fatalf("SQL01 cut over with %+v (%v)", s, ok)
	}
	if runner.plans[0].Settings.NewIdentity {
		t.Fatal("the plan's own setting changed")
	}
	// A VM cut over keeps what its cutover used; putting it back is allowed.
	if _, err := runner.SetOverrides(plan.ID, []string{"vm-DESK01"}, mbOverrides{KeepMAC: &f}); err == nil || !strings.Contains(err.Error(), "already cut over") {
		t.Fatalf("changed a cut-over VM: %v", err)
	}
	if _, err := runner.SetOverrides(plan.ID, []string{"vm-DESK01"}, mbOverrides{}); err != nil {
		t.Fatal(err)
	}
	// Saved and read back.
	again := newMBRunner(runner.path, target)
	if err := again.Load(); err != nil {
		t.Fatal(err)
	}
	if again.plans[0].VMs[0].Overrides != nil {
		t.Fatal("reset was not saved")
	}
}

func TestVMOverridesListWhatIsOwn(t *testing.T) {
	yes, sw := true, ""
	o := &mbOverrides{Cluster: &yes, TestSwitch: &sw}
	if got := strings.Join(o.Keys(), ","); got != "cluster,testSwitch" {
		t.Fatal(got)
	}
	s := mbSettingsFor(mbSettings{TestSwitch: "Lab", Cluster: false}, &mbVM{Overrides: o})
	if !s.Cluster || s.TestSwitch != "" {
		t.Fatalf("%+v", s)
	}
	var none *mbOverrides
	if !none.Empty() || len(mbOverrideKeys) != len(mbOverrideLabels) {
		t.Fatal("keys and labels differ")
	}
}
