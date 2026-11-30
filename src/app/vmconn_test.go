package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func vmConnTestInventory(server, serverType string, vmIDs ...string) *vmInventory {
	inv := &vmInventory{Server: server, ServerType: serverType, CollectedAt: time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)}
	for _, id := range vmIDs {
		inv.VMs = append(inv.VMs, vmMachine{ID: id, Name: id, PowerState: "poweredOn", ToolsRunning: true})
	}
	return inv
}

func TestDiscoveryKeepsAnyNumberOfConnectionsInTabs(t *testing.T) {
	var v vmConnFields
	vc := vmConnTestInventory("vc.example.com", "vCenter Server", "vm-1")
	v.setActive(vmConnection{server: "vc.example.com", account: "admin@vsphere.local", password: "secret", inventory: vc, plan: &vmPlan{Server: "vc.example.com"}, outputFolder: `C:\Out\VMware_vc`})
	if got := v.activeConn().kind(); got != vmConnKindVSphere {
		t.Fatalf("kind %q", got)
	}
	// A second vCenter opens in its own tab: the first waits with its sign-in.
	if !v.bringForward("vc2.example.com", vmConnKindVSphere) {
		t.Fatal("a new server was not new")
	}
	if v.inventory != nil || v.password != "" || len(v.others) != 1 || v.others[0].password != "secret" {
		t.Fatalf("after bringForward: active %+v others %+v", v.activeConn(), v.others)
	}
	vc2 := vmConnTestInventory("vc2.example.com", "vCenter Server", "vm-2")
	v.server, v.account, v.password, v.inventory, v.plan = "vc2.example.com", "root", "pw2", vc2, &vmPlan{Server: "vc2.example.com"}
	// Then two Hyper-V hosts.
	v.bringForward("HV-HOST01", vmConnKindHyperV)
	hv := vmConnTestInventory("HV-HOST01", hypervServerType, "hv-1")
	v.server, v.inventory, v.plan = "HV-HOST01", hv, &vmPlan{Server: "HV-HOST01"}
	v.bringForward("hv-host02.example.com", vmConnKindHyperV)
	hv2 := vmConnTestInventory("HV-HOST02", hypervServerType, "hv-2")
	v.server, v.inventory = "HV-HOST02", hv2
	if v.count() != 4 {
		t.Fatalf("count %d", v.count())
	}

	// Plans and rollback find each server's own sign-in.
	if c, ok := v.vsphereSignIn("VC.example.com"); !ok || c.password != "secret" || c.account != "admin@vsphere.local" {
		t.Fatalf("vsphereSignIn %+v %v", c, ok)
	}
	if c, ok := v.vsphereSignIn("vc2.example.com"); !ok || c.password != "pw2" {
		t.Fatalf("vsphereSignIn vc2 %+v %v", c, ok)
	}
	if _, ok := v.vsphereSignIn("other.example.com"); ok {
		t.Fatal("a sign-in for another server")
	}
	if v.inventoryFor("vc.example.com") != vc || v.inventoryFor("vc2.example.com") != vc2 || v.inventoryFor("hv-host01") != hv || v.inventoryFor("nope") != nil {
		t.Fatal("inventoryFor")
	}
	if v.inventoryHolding("vm-1") != vc || v.inventoryHolding("hv-2") != hv2 {
		t.Fatal("inventoryHolding")
	}
	v.markVMPoweredOff("vm-1")
	if vc.VMs[0].PowerState != "poweredOff" || vc.VMs[0].ToolsRunning {
		t.Fatal("markVMPoweredOff did not reach the waiting inventory")
	}
	// Tabs keep the order they were opened in; only one is shown.
	list := v.connections()
	if len(list) != 4 || list[0].Server != "vc.example.com" || list[1].Server != "vc2.example.com" || list[2].Server != "HV-HOST01" || list[3].Server != "HV-HOST02" || !list[3].Active || list[0].Active || !list[0].SignedIn {
		t.Fatalf("connections %+v", list)
	}

	// Switching shows another tab without a read and keeps the order.
	serial := v.inventorySerial
	if !v.switchTo("VC.EXAMPLE.COM") {
		t.Fatal("switchTo")
	}
	if v.inventory != vc || v.password != "secret" || v.outputFolder != `C:\Out\VMware_vc` || len(v.others) != 3 || v.inventorySerial == serial {
		t.Fatalf("after switch: active %+v others %+v", v.activeConn(), v.others)
	}
	if list = v.connections(); list[0].Server != "vc.example.com" || !list[0].Active || list[3].Active {
		t.Fatalf("order after switch %+v", list)
	}
	if v.switchTo("nope") {
		t.Fatal("switched to a server that is not open")
	}
	// A Hyper-V host read by its short name comes forward, not a new tab.
	if v.bringForward("hv-host01.example.com", vmConnKindHyperV) || v.inventory != hv {
		t.Fatal("same Hyper-V host opened a new tab")
	}
	// A read of the tab shown refreshes it in place.
	if v.bringForward("HV-HOST01", vmConnKindHyperV) || v.count() != 4 {
		t.Fatal("refresh moved the tab")
	}

	// Closing a waiting tab leaves the one shown alone.
	if !v.closeWaiting("vc2.example.com") || v.inventory != hv || v.count() != 3 {
		t.Fatalf("closeWaiting: %+v", v.connections())
	}
	// Closing the shown tab shows the one before it.
	v.forgetActive()
	if v.inventory != vc {
		t.Fatalf("after forget: %+v", v.activeConn())
	}
	v.forgetActive()
	if v.inventory != hv2 {
		t.Fatalf("after second forget: %+v", v.activeConn())
	}
	v.forgetActive()
	if !v.activeConn().empty() || len(v.connections()) != 0 {
		t.Fatal("not empty after closing every tab")
	}
}

func TestDiscoveryRefusesMoreThanTheTabLimit(t *testing.T) {
	var v vmConnFields
	for i := 0; i < vmMaxConnections; i++ {
		server := "vc" + string(rune('a'+i)) + ".example.com"
		v.bringForward(server, vmConnKindVSphere)
		v.server, v.inventory = server, vmConnTestInventory(server, "vCenter Server")
	}
	if v.roomFor("new.example.com", vmConnKindVSphere) == "" {
		t.Fatal("no limit")
	}
	if v.roomFor("vca.example.com", vmConnKindVSphere) != "" {
		t.Fatal("refused a refresh of an open tab")
	}
}

func TestFailedSignInBringsTheWaitingConnectionBack(t *testing.T) {
	var v vmConnFields
	hv := vmConnTestInventory("HV-HOST01", hypervServerType)
	v.setActive(vmConnection{server: "HV-HOST01", inventory: hv})
	v.bringForward("vc.example.com", vmConnKindVSphere)
	// The sign-in is reading: server and account are set, no inventory yet.
	v.server, v.account, v.password = "vc.example.com", "root", "bad"
	if got := v.activeConn().kind(); got != vmConnKindVSphere {
		t.Fatalf("kind while reading %q", got)
	}
	if !v.restoreWaitingIfEmpty() || v.inventory != hv || len(v.others) != 0 || v.password != "" {
		t.Fatalf("after failure: %+v %+v", v.activeConn(), v.others)
	}
	if v.restoreWaitingIfEmpty() {
		t.Fatal("restored with an inventory open")
	}
}

func TestDiscoveryRemembersEveryOpenTab(t *testing.T) {
	path := t.TempDir() + "/discovery-last.json"
	last := newDiscoveryLast(path)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	_ = last.Note("vc.example.com", "admin@vsphere.local", `C:\Out\VMware_vc`, false, now)
	_ = last.Note("HV-HOST01", "", `C:\Out\HyperV_HV-HOST01`, true, now)
	_ = last.Note("vc2.example.com", "root", `C:\Out\VMware_vc2`, false, now)
	_ = last.Note("HV-HOST02", "", `C:\Out\HyperV_HV-HOST02`, true, now)
	got := newDiscoveryLast(path).Last()
	if got.Server != "HV-HOST02" || len(got.Open) != 3 || got.Open[0].Server != "vc.example.com" || got.Open[2].Server != "vc2.example.com" || got.Open[0].User != "admin@vsphere.local" {
		t.Fatalf("not kept: %+v", got)
	}
	// Older versions read Also: the newest tab of the other kind.
	if got.Also == nil || got.Also.Server != "vc2.example.com" || got.Also.HyperV {
		t.Fatalf("also %+v", got.Also)
	}
	// Reading an open one again moves it to the end without a duplicate.
	_ = last.Note("vc.example.com", "", "", false, now)
	if got = last.Last(); got.Server != "vc.example.com" || got.User != "admin@vsphere.local" || got.Folder != `C:\Out\VMware_vc` || len(got.Open) != 3 {
		t.Fatalf("again: %+v", got)
	}
	// Closing a waiting tab keeps the trust; Forget drops it.
	_ = last.Trust("vc2.example.com", strings.Repeat("AB", 32))
	_ = last.Close("vc2.example.com", false)
	if got = last.Last(); len(got.Open) != 2 || last.Trusted("vc2.example.com") == "" {
		t.Fatalf("close: %+v", got)
	}
	_ = last.Forget("vc.example.com")
	if got = last.Last(); got.Server != "HV-HOST02" || len(got.Open) != 1 || got.Open[0].Server != "HV-HOST01" {
		t.Fatalf("forget: %+v", got)
	}
	// A file from a version with only Also opens both.
	old := t.TempDir() + "/old.json"
	_ = os.WriteFile(old, []byte(`{"schema":1,"server":"HV-HOST01","hyperV":true,"folder":"C:\\x","also":{"server":"vc.example.com","folder":"C:\\y"}}`), 0o644)
	if got = newDiscoveryLast(old).Last(); len(got.Open) != 1 || got.Open[0].Server != "vc.example.com" {
		t.Fatalf("old file: %+v", got)
	}
}

func TestEachConnectionCountsItsOwnReadiness(t *testing.T) {
	inv := vmConnTestInventory("vc.example.com", "vCenter Server", "a", "b", "c", "d", "e")
	set := func(i int, target, status string, findings ...vmFinding) {
		inv.VMs[i].Readiness = append(inv.VMs[i].Readiness, vmReadiness{Target: target, Status: status, Findings: findings})
	}
	set(0, vmTargetHyperV, vmStatusReady)
	set(1, vmTargetHyperV, vmStatusBlocked)
	set(2, vmTargetHyperV, vmStatusReview, vmFinding{Code: "vmtools", Severity: vmSeverityWarning})
	set(3, vmTargetHyperV, vmStatusSkip)
	set(4, "scale", vmStatusReady) // no Hyper-V readiness: counted as review
	plan := &vmPlan{Server: "vc.example.com", VMs: []vmPlanVM{{ID: "c", Acknowledged: []string{vmTargetHyperV + ":vmtools"}}}}
	got := vmConnStateOf(vmConnection{server: "vc.example.com", inventory: inv, plan: plan}, true)
	if got.Target != vmTargetHyperV || got.Ready != 2 || got.Blocked != 1 || got.Review != 1 || got.Skip != 1 {
		t.Fatalf("counts %+v", got)
	}
	plan.Target = "scale"
	got = vmConnStateOf(vmConnection{server: "vc.example.com", inventory: inv, plan: plan}, false)
	if got.Target != "scale" || got.Ready != 1 || got.Review != 4 {
		t.Fatalf("scale counts %+v", got)
	}
}
