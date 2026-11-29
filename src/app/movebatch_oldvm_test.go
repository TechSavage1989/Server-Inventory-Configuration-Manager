package main

import (
	"context"
	"crypto/tls"
	"strings"
	"testing"
	"time"

	"github.com/vmware/govmomi/find"
	"github.com/vmware/govmomi/object"
	"github.com/vmware/govmomi/simulator"
	"github.com/vmware/govmomi/vim25/types"
)

func TestOldVMReportFollowsWhatVCenterSaysNow(t *testing.T) {
	now := time.Date(2026, 11, 29, 4, 0, 0, 0, time.UTC)
	both := mbSettings{DisconnectSource: true}
	name := "EPICHyperspaceLocal"
	// The owner's case: renamed by a fix-up after the cutover, off, adapters
	// still connecting.
	r := mbOldVMReport(name, both, vmOldVMRead{Name: vmMigratedName(name), PowerState: "poweredOff", Adapters: 1, Connecting: 1}, now)
	if r.Fix != "Disconnect the old VM's network now" || !r.Pending {
		t.Fatalf("a renamed VM still connecting needs only the disconnect: %+v", r)
	}
	text := mbOldVMLinesText(r.Lines)
	if strings.Contains(text, "not renamed") || !strings.Contains(text, "called "+vmMigratedName(name)) {
		t.Fatalf("lines must say it is renamed: %s", text)
	}
	r = mbOldVMReport(name, both, vmOldVMRead{Name: vmMigratedName(name), PowerState: "poweredOff", Adapters: 1}, now)
	if r.Fix != "" || r.Pending {
		t.Fatalf("nothing left to do: %+v", r)
	}
	for _, line := range r.Lines {
		if line.Warn {
			t.Fatalf("no warning when everything is done: %+v", r.Lines)
		}
	}
	r = mbOldVMReport(name, both, vmOldVMRead{Name: name, PowerState: "poweredOff", Adapters: 2, Connecting: 2}, now)
	if r.Fix != "Disconnect and rename the old VM now" {
		t.Fatalf("both are offered: %+v", r)
	}
	r = mbOldVMReport(name, both, vmOldVMRead{Name: name, PowerState: "poweredOn", Adapters: 2, Connecting: 2}, now)
	if r.Fix != "" || !r.Pending || !r.Lines[0].Warn || !strings.Contains(r.Lines[0].Text, "running") {
		t.Fatalf("a running old VM is a warning and no fix: %+v", r)
	}
	r = mbOldVMReport(name, mbSettings{KeepSourceName: true}, vmOldVMRead{Name: name, PowerState: "poweredOff", Adapters: 1, Connecting: 1}, now)
	if r.Fix != "" || r.Pending {
		t.Fatalf("the plan chose neither: %+v", r)
	}
	r = mbOldVMReport(name, mbSettings{}, vmOldVMRead{Name: "EPIC-old", PowerState: "poweredOff"}, now)
	if r.Fix != "" || !strings.Contains(mbOldVMLinesText(r.Lines), "renamed outside") {
		t.Fatalf("a VM renamed by hand is not renamed again: %+v", r)
	}
	r = mbOldVMReport(name, both, vmOldVMRead{Missing: true}, now)
	if r.Fix != "" || !r.Missing {
		t.Fatalf("missing: %+v", r)
	}
}

func TestPlanRowReplacesStaleOldVMNotesWithAReading(t *testing.T) {
	runner, now := mbTestRunner(t, &mbFakeTarget{})
	plan, err := runner.Create("Wave 1", "vc.example.com", mbSettings{SyncMinutes: 30, Concurrency: 1, DisconnectSource: true}, mbVMs("EPIC"))
	if err != nil {
		t.Fatal(err)
	}
	runner.mu.Lock()
	vm := plan.VMs[0]
	vm.State, vm.CutOver = mbDone, now.Add(-time.Hour)
	vm.Notes = []string{"CLUSTER-ROLE-ADDED",
		"The old VM's network adapters were not disconnected: the VM is not powered off; its adapters were not changed.",
		"The old VM was not renamed: the VM is not powered off; it was not renamed.", vmSourceRunningAgain}
	runner.mu.Unlock()
	if due := runner.OldVMsDue("VC.example.com", false); len(due) != 1 || due[0].VMID != vm.ID {
		t.Fatalf("a cut-over VM never read is due: %+v", due)
	}
	if due := runner.OldVMsDue("other.example.com", false); len(due) != 0 {
		t.Fatalf("another server's plans are not read: %+v", due)
	}
	if err := runner.SetOldVM(plan.ID, vm.ID, vmOldVMRead{Name: vmMigratedName("EPIC"), PowerState: "poweredOff", Adapters: 1, Connecting: 1}); err != nil {
		t.Fatal(err)
	}
	views, _, _ := runner.View()
	got := views[0].VMs[0]
	if strings.Join(got.Notes, "|") != "CLUSTER-ROLE-ADDED" {
		t.Fatalf("the cutover's old-VM notes must go: %q", got.Notes)
	}
	if got.OldVM == nil || got.OldVM.Fix == "" {
		t.Fatalf("the reading must be on the row: %+v", got.OldVM)
	}
	if due := runner.OldVMsDue("vc.example.com", false); len(due) != 0 {
		t.Fatalf("just read: %+v", due)
	}
	*now = now.Add(mbOldVMCheckEvery)
	if due := runner.OldVMsDue("vc.example.com", false); len(due) != 1 {
		t.Fatal("a pending old VM is read again after mbOldVMCheckEvery")
	}
	if err := runner.SetOldVM(plan.ID, vm.ID, vmOldVMRead{Name: vmMigratedName("EPIC"), PowerState: "poweredOff", Adapters: 1}); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(mbOldVMCheckEvery)
	if due := runner.OldVMsDue("vc.example.com", false); len(due) != 0 {
		t.Fatal("a settled old VM is read only every few hours")
	}
	if due := runner.OldVMsDue("vc.example.com", true); len(due) != 1 {
		t.Fatal("Check again reads it at once")
	}
	if _, err := runner.OldVMTarget(plan.ID, vm.ID); err != nil {
		t.Fatal(err)
	}
	again := newMBRunner(runner.path, &mbFakeTarget{})
	if err := again.Load(); err != nil {
		t.Fatal(err)
	}
	views, _, _ = again.View()
	if views[0].VMs[0].OldVM == nil || views[0].VMs[0].OldVM.Pending {
		t.Fatalf("the reading is saved: %+v", views[0].VMs[0].OldVM)
	}
}

func TestOldVMReadAndDisconnectAfterAHandRenameAgainstSimulator(t *testing.T) {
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
	options := vmConnectOptions{Server: server.URL.Host, User: user, Password: password, insecureForTest: true}
	ctx := context.Background()
	session, err := openVSphereSession(ctx, options, func(string) {})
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
	id := vm.Reference().Value
	name, _ := vm.ObjectName(ctx)
	reads, err := vmReadOldVMs(ctx, options, []string{id, "vm-does-not-exist"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r := reads[id]; r.Name != name || r.PowerState != "poweredOn" || r.Adapters == 0 || r.Connecting != r.Adapters {
		t.Fatalf("read %+v", r)
	}
	if !reads["vm-does-not-exist"].Missing {
		t.Fatalf("a deleted VM is missing: %+v", reads["vm-does-not-exist"])
	}
	wait := func(task *object.Task, err error) {
		t.Helper()
		if err == nil {
			err = task.Wait(ctx)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	wait(vm.PowerOff(ctx))
	wait(vm.Reconfigure(ctx, types.VirtualMachineConfigSpec{Name: vmMigratedName(name)}))
	reads, _ = vmReadOldVMs(ctx, options, []string{id}, nil)
	report := mbOldVMReport(name, mbSettings{DisconnectSource: true}, reads[id], time.Now())
	if report.Fix != "Disconnect the old VM's network now" {
		t.Fatalf("the hand-renamed VM needs only the disconnect: %+v", report)
	}
	// fixPlanOldVM disconnects under the name the VM has now.
	if changed, _, err := vmDisconnectSourceAdaptersRecord(ctx, options, id, reads[id].Name, t.TempDir(), nil); err != nil || changed == 0 {
		t.Fatalf("changed %d: %v", changed, err)
	}
	reads, _ = vmReadOldVMs(ctx, options, []string{id}, nil)
	if report := mbOldVMReport(name, mbSettings{DisconnectSource: true}, reads[id], time.Now()); report.Pending || reads[id].Connecting != 0 {
		t.Fatalf("nothing left after the disconnect: %+v %+v", report, reads[id])
	}
}
