package main

import (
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

func TestDiscoveryKeepsAVCenterAndAHyperVConnectionAtOnce(t *testing.T) {
	var v vmConnFields
	vc := vmConnTestInventory("vc.example.com", "vCenter Server", "vm-1")
	v.setActive(vmConnection{server: "vc.example.com", account: "admin@vsphere.local", password: "secret", inventory: vc, plan: &vmPlan{Server: "vc.example.com"}, outputFolder: `C:\Out\VMware_vc`})
	if got := v.activeConn().kind(); got != vmConnKindVSphere {
		t.Fatalf("kind %q", got)
	}
	// A Hyper-V read moves the vCenter connection aside instead of dropping it.
	if dropped := v.makeRoomFor(vmConnKindHyperV); !dropped.empty() {
		t.Fatalf("dropped %+v", dropped)
	}
	if v.inventory != nil || v.password != "" || v.other == nil || v.other.password != "secret" {
		t.Fatalf("after makeRoomFor: active %+v other %+v", v.activeConn(), v.other)
	}
	hv := vmConnTestInventory("HV-HOST01", hypervServerType, "hv-1")
	v.setActive(vmConnection{server: "HV-HOST01", inventory: hv, plan: &vmPlan{Server: "HV-HOST01"}})

	// Plans and rollback still find the vSphere sign-in.
	if c, ok := v.vsphereSignIn("VC.example.com"); !ok || c.password != "secret" || c.account != "admin@vsphere.local" {
		t.Fatalf("vsphereSignIn %+v %v", c, ok)
	}
	if _, ok := v.vsphereSignIn("other.example.com"); ok {
		t.Fatal("a sign-in for another server")
	}
	if v.inventoryFor("vc.example.com") != vc || v.inventoryFor("hv-host01") != hv || v.inventoryFor("nope") != nil {
		t.Fatal("inventoryFor")
	}
	if v.inventoryHolding("vm-1") != vc || v.inventoryHolding("hv-1") != hv {
		t.Fatal("inventoryHolding")
	}
	v.markVMPoweredOff("vm-1")
	if vc.VMs[0].PowerState != "poweredOff" || vc.VMs[0].ToolsRunning {
		t.Fatal("markVMPoweredOff did not reach the waiting inventory")
	}
	list := v.connections()
	if len(list) != 2 || !list[0].Active || list[0].Kind != vmConnKindHyperV || list[1].Kind != vmConnKindVSphere || !list[1].SignedIn || list[1].VMs != 1 {
		t.Fatalf("connections %+v", list)
	}

	// Switching swaps them without a read; the serial tells the page.
	serial := v.inventorySerial
	if !v.switchTo("VC.EXAMPLE.COM") {
		t.Fatal("switchTo")
	}
	if v.inventory != vc || v.password != "secret" || v.outputFolder != `C:\Out\VMware_vc` || v.other == nil || v.other.inventory != hv || v.inventorySerial == serial {
		t.Fatalf("after switch: active %+v other %+v", v.activeConn(), v.other)
	}
	if v.switchTo("nope") {
		t.Fatal("switched to a server that is not open")
	}

	// Reading another Hyper-V host while vCenter is active drops the old
	// Hyper-V connection only.
	dropped := v.makeRoomFor(vmConnKindHyperV)
	if dropped.inventory != hv || v.other == nil || v.other.inventory != vc {
		t.Fatalf("dropped %+v other %+v", dropped, v.other)
	}

	// A sign-in of the same kind keeps the active connection in place.
	v.setActive(vmConnection{server: "HV-HOST02", inventory: vmConnTestInventory("HV-HOST02", hypervServerType)})
	if dropped := v.makeRoomFor(vmConnKindHyperV); !dropped.empty() || v.inventory == nil {
		t.Fatal("same kind moved aside")
	}

	// Forget promotes the waiting connection.
	v.forgetActive()
	if v.inventory != vc || v.other != nil {
		t.Fatalf("after forget: %+v %+v", v.activeConn(), v.other)
	}
	v.forgetActive()
	if !v.activeConn().empty() || len(v.connections()) != 0 {
		t.Fatal("not empty after forgetting both")
	}
}

func TestFailedSignInBringsTheWaitingConnectionBack(t *testing.T) {
	var v vmConnFields
	hv := vmConnTestInventory("HV-HOST01", hypervServerType)
	v.setActive(vmConnection{server: "HV-HOST01", inventory: hv})
	v.makeRoomFor(vmConnKindVSphere)
	// The sign-in is reading: server and account are set, no inventory yet.
	v.server, v.account, v.password = "vc.example.com", "root", "bad"
	if got := v.activeConn().kind(); got != vmConnKindVSphere {
		t.Fatalf("kind while reading %q", got)
	}
	if !v.restoreWaitingIfEmpty() || v.inventory != hv || v.other != nil || v.password != "" {
		t.Fatalf("after failure: %+v %+v", v.activeConn(), v.other)
	}
	if v.restoreWaitingIfEmpty() {
		t.Fatal("restored with an inventory open")
	}
}

func TestDiscoveryRemembersAVCenterAndAHyperVServer(t *testing.T) {
	path := t.TempDir() + "/discovery-last.json"
	last := newDiscoveryLast(path)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	if err := last.Note("vc.example.com", "admin@vsphere.local", `C:\Out\VMware_vc`, false, now); err != nil {
		t.Fatal(err)
	}
	if err := last.Note("HV-HOST01", "", `C:\Out\HyperV_HV-HOST01`, true, now); err != nil {
		t.Fatal(err)
	}
	got := newDiscoveryLast(path).Last()
	if got.Server != "HV-HOST01" || !got.HyperV || got.Also == nil || got.Also.Server != "vc.example.com" || got.Also.User != "admin@vsphere.local" || got.Also.HyperV {
		t.Fatalf("both not kept: %+v %+v", got, got.Also)
	}
	// Reading vCenter again swaps them; another vCenter replaces the old.
	_ = last.Note("vc.example.com", "admin@vsphere.local", `C:\Out\VMware_vc`, false, now)
	if got = last.Last(); got.Server != "vc.example.com" || got.Also == nil || got.Also.Server != "HV-HOST01" {
		t.Fatalf("swap: %+v %+v", got, got.Also)
	}
	_ = last.Note("vc2.example.com", "root", `C:\Out\VMware_vc2`, false, now)
	if got = last.Last(); got.Server != "vc2.example.com" || got.Also == nil || got.Also.Server != "HV-HOST01" {
		t.Fatalf("replace: %+v %+v", got, got.Also)
	}
	// Forgetting the open one opens the other next time.
	_ = last.Forget("vc2.example.com")
	if got = last.Last(); got.Server != "HV-HOST01" || !got.HyperV || got.Also != nil {
		t.Fatalf("forget: %+v %+v", got, got.Also)
	}
	_ = last.Note("vc.example.com", "admin@vsphere.local", "", false, now)
	_ = last.Forget("HV-HOST01")
	if got = last.Last(); got.Server != "vc.example.com" || got.Also != nil {
		t.Fatalf("forget the waiting one: %+v %+v", got, got.Also)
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
