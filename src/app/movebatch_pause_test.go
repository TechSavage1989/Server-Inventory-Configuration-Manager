package main

import (
	"strings"
	"testing"
	"time"
)

// Pausing one VM holds only that VM, resuming one VM of a paused plan
// resumes only that VM, and an overdue scheduled cutover says why it has
// not started (owner, 2026-12-01: "i thought i paused a single vm").
func TestPlanPausesOneVMAndShowsAnOverdueCutover(t *testing.T) {
	target := &mbFakeTarget{}
	runner, now := mbTestRunner(t, target)
	plan, err := runner.Create("P", "vc", mbSettings{Concurrency: 2}, mbVMs("app01", "app02"))
	if err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	if len(target.rounds) != 2 {
		t.Fatalf("both VMs should seed, got %v", target.rounds)
	}
	changed, err := runner.SetVMPaused(plan.ID, []string{"vm-app01"}, true)
	if err != nil || strings.Join(changed, ",") != "app01" {
		t.Fatalf("pause one VM: %v %v", changed, err)
	}
	if _, err := runner.SyncRequest(plan.ID, nil); err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	if strings.Join(target.rounds[2:], ",") != "app02" {
		t.Fatalf("only app02 may sync while app01 is paused, got %v", target.rounds)
	}

	at := now.Add(10 * time.Minute)
	if err := runner.ScheduleCutover(plan.ID, []string{"vm-app01", "vm-app02"}, at); err != nil {
		t.Fatal(err)
	}
	warn, _ := runner.PauseWarning(plan.ID)
	if !strings.Contains(warn, "2 scheduled cutovers") {
		t.Fatalf("pause warning %q", warn)
	}
	if err := runner.SetPaused(plan.ID, true); err != nil {
		t.Fatal(err)
	}
	*now = at.Add(5 * time.Minute)
	runner.Sweep()
	if len(target.created) != 0 {
		t.Fatalf("a paused plan must not cut over: %v", target.created)
	}
	views, _, _ := runner.View()
	if views[0].Cutovers != 2 || views[0].PausedVMs != 1 {
		t.Fatalf("counts %d %d", views[0].Cutovers, views[0].PausedVMs)
	}
	for _, v := range views[0].VMs {
		if !strings.Contains(v.CutoverBlocked, "the whole plan P is paused") {
			t.Fatalf("%s overdue text %q", v.Name, v.CutoverBlocked)
		}
	}

	// Resume and cut over app02 only: the plan's pause becomes a pause of app01.
	if err := runner.ResumeCutover(plan.ID, "vm-app02"); err != nil {
		t.Fatal(err)
	}
	p := runner.plans[0]
	if p.Paused || !mbFindVM(p, "vm-app01").Paused || mbFindVM(p, "vm-app02").Paused {
		t.Fatalf("only app02 should run: plan %v app01 %v app02 %v", p.Paused, mbFindVM(p, "vm-app01").Paused, mbFindVM(p, "vm-app02").Paused)
	}
	runner.Sweep()
	if strings.Join(target.created, ",") != "app02" {
		t.Fatalf("only app02 should cut over, got %v", target.created)
	}
	views, _, _ = runner.View()
	for _, v := range views[0].VMs {
		if v.Name == "app01" && !strings.Contains(v.CutoverBlocked, "app01 is paused") {
			t.Fatalf("app01 overdue text %q", v.CutoverBlocked)
		}
	}
	if err := runner.ResumeCutover(plan.ID, "vm-app02"); err == nil {
		t.Fatal("a cut-over VM must not be resumed for a cutover again")
	}
}

func TestPlanCutoverOverdueOnlyAfterGrace(t *testing.T) {
	now := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	plan := &mbPlan{Name: "P"}
	vm := &mbVM{Name: "a", Seeded: true, CutoverAt: now.Add(-time.Minute)}
	if got := mbCutoverOverdue(plan, vm, now, ""); got != "" {
		t.Fatalf("within the grace %q", got)
	}
	vm.CutoverAt = now.Add(-10 * time.Minute)
	if got := mbCutoverOverdue(plan, vm, now, ""); got != "" {
		t.Fatalf("nothing holds it, the next sweep runs it: %q", got)
	}
	if got := mbCutoverOverdue(plan, vm, now, "Sign in to vc again."); !strings.HasSuffix(got, "Sign in to vc again.") {
		t.Fatalf("ready reason %q", got)
	}
	vm.State = mbDone
	if got := mbCutoverOverdue(plan, vm, now, "x"); got != "" {
		t.Fatalf("done %q", got)
	}
}

// Pausing one VM stops its running round at once, as pausing the plan does
// (owner, 2026-12-02: "i pressed pause, but it's still syncing"); the
// stopped round is not a failure and nothing syncs until it is resumed.
// StopCopyRounds (Stop copies and install) stops every round and Hold keeps
// new ones from starting until Unhold.
func TestPausingOneVMStopsItsRunningRound(t *testing.T) {
	hold := make(chan struct{})
	defer close(hold)
	target := &mbFakeTarget{block: map[string]chan struct{}{"app01": hold}}
	runner, _ := mbTestRunner(t, target)
	plan, err := runner.Create("P", "vc", mbSettings{SyncMinutes: 5, Concurrency: 2}, mbVMs("app01"))
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { runner.Sweep(); close(done) }()
	waitRunning := func(n int) {
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			runner.mu.Lock()
			r := runner.running
			runner.mu.Unlock()
			if r == n {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatalf("running never reached %d", n)
	}
	waitRunning(1)
	if r, _ := runner.CopyActivity(); r != 1 {
		t.Fatalf("one round runs, got %d", r)
	}
	if _, err := runner.SetVMPaused(plan.ID, []string{"vm-app01"}, true); err != nil {
		t.Fatal(err)
	}
	views, _, _ := runner.View()
	if l := views[0].VMs[0].Live; l != nil && l.Stopping != "pause" {
		t.Fatalf("the row says it is pausing: %+v", l)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("pausing one VM must stop its round")
	}
	vm := mbFindVM(runner.plans[0], "vm-app01")
	if vm.State == mbFailed || vm.Failures != 0 || vm.SyncNow {
		t.Fatalf("a paused round is not a failure and is not asked for again: %+v", vm)
	}
	runner.Sweep()
	if len(target.rounds) != 0 {
		t.Fatalf("a paused VM does not sync: %v", target.rounds)
	}

	// Stop copies and install: every running round stops, and none starts while held.
	if _, err := runner.SetVMPaused(plan.ID, []string{"vm-app01"}, false); err != nil {
		t.Fatal(err)
	}
	done = make(chan struct{})
	go func() { runner.Sweep(); close(done) }()
	waitRunning(1)
	// The sweep counts the round as running a moment before it registers the
	// round's stop function, so ask until the round is there to stop.
	var stopped, cutting []string
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		if stopped, cutting = runner.StopCopyRounds(); len(stopped) != 0 || len(cutting) != 0 {
			break
		}
	}
	if strings.Join(stopped, ",") != "app01" || len(cutting) != 0 {
		t.Fatalf("stop copies: %v %v", stopped, cutting)
	}
	runner.Hold("An update is being installed.")
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Stop copies must stop the round")
	}
	if vm := mbFindVM(runner.plans[0], "vm-app01"); vm.State == mbFailed || !vm.SyncNow {
		t.Fatalf("a round stopped for the update carries on after it: %+v", vm)
	}
	runner.Sweep()
	if len(target.rounds) != 0 {
		t.Fatalf("nothing starts while held: %v", target.rounds)
	}
	runner.Unhold()
}
