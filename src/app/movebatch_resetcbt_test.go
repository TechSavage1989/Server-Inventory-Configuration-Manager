package main

import (
	"context"
	"crypto/tls"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vmware/govmomi/find"
	"github.com/vmware/govmomi/property"
	"github.com/vmware/govmomi/simulator"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/types"
)

type rcResetTarget struct {
	*rcFullReadTarget
	mu    sync.Mutex
	reset []bool
}

func (f *rcResetTarget) Round(ctx context.Context, plan *mbPlan, vm *mbVM, cutover bool, throttle *vmThrottle, progress func(string, vmCopyProgress), log func(string)) (*vmMoveResult, error) {
	f.mu.Lock()
	f.reset = append(f.reset, vmResetCBTFrom(ctx))
	f.mu.Unlock()
	return f.rcFullReadTarget.Round(ctx, plan, vm, cutover, throttle, progress, log)
}

// TestResetChangeTrackingReadsEveryBlockOnce: the operator's reset reaches
// the next round with a full read, and the round after it trusts change
// tracking again.
func TestResetChangeTrackingReadsEveryBlockOnce(t *testing.T) {
	target := &rcResetTarget{rcFullReadTarget: &rcFullReadTarget{mbFakeTarget: &mbFakeTarget{}}}
	runner := newMBRunner(filepath.Join(t.TempDir(), "plans.json"), target)
	now := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	runner.now = func() time.Time { return now }
	if err := runner.Load(); err != nil {
		t.Fatal(err)
	}
	plan, err := runner.Create("P", "vc", mbSettings{SyncMinutes: 60, Concurrency: 4}, mbVMs("app01"))
	if err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	if err := runner.ResetCBT(plan.ID, []string{"vm-app01"}); err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	if why := target.last("app01"); !strings.Contains(why, "reset") {
		t.Fatalf("the round after a reset reads every block, got %q", why)
	}
	now = now.Add(2 * time.Hour)
	runner.Sweep()
	if why := target.last("app01"); why != "" {
		t.Fatalf("the next round trusts change tracking again, got %q", why)
	}
	if len(target.reset) != 3 || target.reset[0] || !target.reset[1] || target.reset[2] {
		t.Fatalf("only the round after the request resets: %v", target.reset)
	}
	if err := runner.ResetCBT(plan.ID, []string{"vm-missing"}); err == nil {
		t.Fatal("a VM not in the plan is refused")
	}
}

// TestResetChangeTrackingOnVSphere turns tracking off and on again on a
// running simulated VM, leaving no snapshot behind and a record first.
func TestResetChangeTrackingOnVSphere(t *testing.T) {
	model := simulator.VPX()
	model.Machine = 1
	defer model.Remove()
	if err := model.Create(); err != nil {
		t.Fatal(err)
	}
	model.Service.TLS = new(tls.Config)
	server := model.Service.NewServer()
	defer server.Close()
	user := server.URL.User.Username()
	password, _ := server.URL.User.Password()
	ctx := context.Background()
	session, err := openVSphereSession(ctx, vmConnectOptions{Server: server.URL.Host, User: user, Password: password, insecureForTest: true}, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	defer session.logout()
	finder := find.NewFinder(session.client, true)
	datacenter, _ := finder.DefaultDatacenter(ctx)
	finder.SetDatacenter(datacenter)
	machines, err := finder.VirtualMachineList(ctx, "*")
	if err != nil || len(machines) == 0 {
		t.Fatal(err)
	}
	vm := machines[0]
	task, _ := vm.Reconfigure(ctx, types.VirtualMachineConfigSpec{ChangeTrackingEnabled: types.NewBool(true)})
	if err := task.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	var machine mo.VirtualMachine
	collector := property.DefaultCollector(session.client)
	if err := collector.RetrieveOne(ctx, vm.Reference(), []string{"name", "config", "runtime.powerState", "snapshot"}, &machine); err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	var lines []string
	if err := vmResetChangeTracking(ctx, vm, machine, folder, func(s string) { lines = append(lines, s) }); err != nil {
		t.Fatal(err)
	}
	var after mo.VirtualMachine
	if err := collector.RetrieveOne(ctx, vm.Reference(), []string{"config", "snapshot"}, &after); err != nil {
		t.Fatal(err)
	}
	if after.Config.ChangeTrackingEnabled == nil || !*after.Config.ChangeTrackingEnabled {
		t.Fatal("change tracking must be on again after the reset")
	}
	if after.Snapshot != nil && len(after.Snapshot.RootSnapshotList) > 0 {
		t.Fatalf("the reset must leave no snapshot: %+v", after.Snapshot.RootSnapshotList)
	}
	records, _ := filepath.Glob(filepath.Join(folder, "*resetcbt*"))
	if len(records) == 0 {
		t.Fatal("a record of the VM is saved before the reset")
	}
	if !strings.Contains(strings.Join(lines, "\n"), "turning it off") {
		t.Fatalf("the steps are logged: %v", lines)
	}
}
