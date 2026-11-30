package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// mbPointsFake is a plan target whose copies keep recovery points.
type mbPointsFake struct {
	mbFakeTarget
	points   []vmVMPoint
	reverted []time.Time
	order    []string
	dropped  int
	testAt   []time.Time
}

func (f *mbPointsFake) Points(ctx context.Context, plan *mbPlan, vm *mbVM) ([]vmVMPoint, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]vmVMPoint(nil), f.points...), nil
}

func (f *mbPointsFake) Revert(ctx context.Context, plan *mbPlan, vm *mbVM, at time.Time, log func(string)) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reverted = append(f.reverted, at)
	f.order = append(f.order, "revert")
	return nil
}

func (f *mbPointsFake) DropPoints(ctx context.Context, plan *mbPlan, vm *mbVM) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.dropped++
	return nil
}

func (f *mbPointsFake) Create(ctx context.Context, plan *mbPlan, vm *mbVM, result *vmMoveResult, log func(string)) (string, []string, error) {
	f.mu.Lock()
	f.order = append(f.order, "create")
	f.mu.Unlock()
	return f.mbFakeTarget.Create(ctx, plan, vm, result, log)
}

func (f *mbPointsFake) StartTest(ctx context.Context, plan *mbPlan, vm *mbVM, log func(string)) (*mbTest, error) {
	f.mu.Lock()
	f.testAt = append(f.testAt, vm.testPoint)
	f.mu.Unlock()
	return f.mbFakeTarget.StartTest(ctx, plan, vm, log)
}

func mbPointsRunner(t *testing.T) (*mbRunner, *mbPointsFake, *time.Time, *mbPlan) {
	t.Helper()
	target := &mbPointsFake{}
	runner := newMBRunner(t.TempDir()+"/plans.json", target)
	now := time.Date(2026, 11, 26, 10, 42, 0, 0, time.UTC)
	runner.now = func() time.Time { return now }
	if err := runner.Load(); err != nil {
		t.Fatal(err)
	}
	early := now.Add(-2 * time.Hour)
	target.points = []vmVMPoint{{At: now, Latest: true, Seqs: []int{0}}, {At: early, Bytes: 4 << 20, Seqs: []int{3}}}
	plan, err := runner.Create("P", "vc", mbSettings{SyncMinutes: 15}, mbVMs("app01"))
	if err != nil {
		t.Fatal(err)
	}
	return runner, target, &now, plan
}

func TestPlanRecordsRecoveryPointsAndTheUsableCopy(t *testing.T) {
	runner, _, now, plan := mbPointsRunner(t)
	runner.Sweep()
	vm := mbFindVM(runner.plans[0], "vm-app01")
	if len(vm.Points) != 2 || !vm.UsableAt.Equal(*now) {
		t.Fatalf("points %+v usable %v", vm.Points, vm.UsableAt)
	}
	views, _, _ := runner.View()
	if len(views[0].VMs[0].Points) != 2 {
		t.Fatal("the view must carry the points for the badge and pickers")
	}
	_ = plan
}

func TestPlanTestsAtAnEarlierPointAndRefusesUnknownOnes(t *testing.T) {
	runner, target, now, plan := mbPointsRunner(t)
	runner.Sweep()
	if err := runner.StartTestAt(context.Background(), plan.ID, "vm-app01", now.Add(-5*time.Hour)); err == nil || !strings.Contains(err.Error(), "no longer kept") {
		t.Fatalf("an unknown point must be refused, got %v", err)
	}
	early := now.Add(-2 * time.Hour)
	if err := runner.StartTestAt(context.Background(), plan.ID, "vm-app01", early); err != nil {
		t.Fatal(err)
	}
	if len(target.testAt) != 1 || !target.testAt[0].Equal(early) {
		t.Fatalf("the target must be asked for the point, got %v", target.testAt)
	}
	if got := mbFindVM(runner.plans[0], "vm-app01").Test.Point; !got.Equal(early) {
		t.Fatalf("the test records its point, got %v", got)
	}
	if err := runner.EndTest(context.Background(), plan.ID, "vm-app01"); err != nil {
		t.Fatal(err)
	}
	// The newest point is the usual test.
	if err := runner.StartTestAt(context.Background(), plan.ID, "vm-app01", *now); err != nil {
		t.Fatal(err)
	}
	if !target.testAt[1].IsZero() {
		t.Fatal("the newest point must be tested from the copies themselves")
	}
}

func TestPlanTestsAFailedVMAtAKeptPoint(t *testing.T) {
	runner, target, now, plan := mbPointsRunner(t)
	runner.Sweep()
	target.fail = map[string]error{"app01": errors.New("round stopped")}
	*now = now.Add(time.Hour)
	runner.SyncNow(plan.ID, []string{"vm-app01"})
	runner.Sweep()
	vm := mbFindVM(runner.plans[0], "vm-app01")
	if vm.State != mbFailed {
		t.Fatalf("state %s", vm.State)
	}
	if err := runner.StartTest(context.Background(), plan.ID, "vm-app01"); err == nil {
		t.Fatal("a failed VM is tested only at a chosen point")
	}
	if err := runner.StartTestAt(context.Background(), plan.ID, "vm-app01", vm.Points[0].At); err != nil {
		t.Fatal(err)
	}
}

func TestPlanCutsOverToAnEarlierPointThenDropsPoints(t *testing.T) {
	runner, target, now, plan := mbPointsRunner(t)
	runner.Sweep()
	early := now.Add(-2 * time.Hour)
	if err := runner.ScheduleCutoverAt(plan.ID, []string{"vm-app01", "vm-app01"}, *now, early); err == nil {
		t.Fatal("an earlier point is for one VM at a time")
	}
	if err := runner.ScheduleCutoverAt(plan.ID, []string{"vm-app01"}, *now, early); err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	if strings.Join(target.order, ",") != "revert,create" || !target.reverted[0].Equal(early) {
		t.Fatalf("the copies go back before the VM is created: %v %v", target.order, target.reverted)
	}
	vm := mbFindVM(runner.plans[0], "vm-app01")
	if vm.State != mbDone || target.dropped != 1 || len(vm.Points) != 0 || !vm.CutoverPoint.IsZero() {
		t.Fatalf("after cutover: state %s dropped %d points %v", vm.State, target.dropped, vm.Points)
	}
	found := false
	for _, n := range vm.Notes {
		found = found || strings.Contains(n, "recovery point")
	}
	if !found {
		t.Fatalf("the cutover says which point it started from: %v", vm.Notes)
	}
}
