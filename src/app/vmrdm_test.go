package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vmware/govmomi/vim25/types"
)

func rdmDevices() []types.BaseVirtualDevice {
	unit := func(n int32) *int32 { return &n }
	controller := &types.VirtualLsiLogicSASController{VirtualSCSIController: types.VirtualSCSIController{VirtualController: types.VirtualController{VirtualDevice: types.VirtualDevice{Key: 1000}}}}
	disk := func(key int32, label string, backing types.BaseVirtualDeviceBackingInfo) types.BaseVirtualDevice {
		return &types.VirtualDisk{VirtualDevice: types.VirtualDevice{Key: key, ControllerKey: 1000, UnitNumber: unit(key - 2000), Backing: backing, DeviceInfo: &types.Description{Label: label}}, CapacityInBytes: 10 << 30}
	}
	return []types.BaseVirtualDevice{controller,
		disk(2000, "Hard disk 1", &types.VirtualDiskFlatVer2BackingInfo{VirtualDeviceFileBackingInfo: types.VirtualDeviceFileBackingInfo{FileName: "[ds1] app/app.vmdk"}, ChangeId: "52 a/1"}),
		disk(2001, "Hard disk 2", &types.VirtualDiskRawDiskMappingVer1BackingInfo{VirtualDeviceFileBackingInfo: types.VirtualDeviceFileBackingInfo{FileName: "[ds1] app/app_1.vmdk"}, CompatibilityMode: string(types.VirtualDiskCompatibilityModeVirtualMode), ChangeId: "52 b/7"}),
		disk(2002, "Hard disk 3", &types.VirtualDiskRawDiskMappingVer1BackingInfo{VirtualDeviceFileBackingInfo: types.VirtualDeviceFileBackingInfo{FileName: "[ds1] app/app_2.vmdk"}, CompatibilityMode: string(types.VirtualDiskCompatibilityModePhysicalMode)}),
	}
}

// A virtual-mode RDM is copied like a disk (marked so the round skips the
// datastore read); a physical-mode one is refused with the ways out, or
// left out when the plan says so.
func TestReplicaDisksCopyVirtualRDMsAndLeavePhysicalOnesOutOnRequest(t *testing.T) {
	if _, err := vmReplicaDisks(rdmDevices()); err == nil || !strings.Contains(err.Error(), "Hard disk 3 is a physical-mode raw device mapping") || !strings.Contains(err.Error(), "Replicate servers") {
		t.Fatalf("physical RDM: %v", err)
	}
	disks, err := vmReplicaDisksWith(rdmDevices(), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(disks) != 2 || disks[0].rdm != "" || disks[1].rdm != "virtual" || disks[1].file != "[ds1] app/app_1.vmdk" || disks[1].changeID != "52 b/7" || disks[1].slot != "VirtualLsiLogicSASController0:1" {
		t.Fatalf("disks %+v", disks)
	}
	// A snapshot's delta on top of the mapping copies the mapping.
	frozen := rdmDevices()
	frozen[2].(*types.VirtualDisk).Backing = &types.VirtualDiskRawDiskMappingVer1BackingInfo{VirtualDeviceFileBackingInfo: types.VirtualDeviceFileBackingInfo{FileName: "[ds1] app/app_1-000001.vmdk"}, CompatibilityMode: string(types.VirtualDiskCompatibilityModeVirtualMode),
		Parent: &types.VirtualDiskRawDiskMappingVer1BackingInfo{VirtualDeviceFileBackingInfo: types.VirtualDeviceFileBackingInfo{FileName: "[ds1] app/app_1.vmdk"}}}
	got, err := vmFrozenReplicaDisksWith(frozen, disks, true, nil)
	if err != nil || got[1].file != "[ds1] app/app_1.vmdk" || got[1].changeID != "52 b/7" || got[1].rdm != "virtual" {
		t.Fatalf("frozen %+v %v", got, err)
	}
	if !vmLeavePhysicalRDMFrom(vmWithLeavePhysicalRDM(context.Background(), true)) || vmLeavePhysicalRDMFrom(vmWithLeavePhysicalRDM(context.Background(), false)) {
		t.Fatal("context flag")
	}
}

func rdmVM() vmMachine {
	return vmMachine{Name: "APP01", Firmware: "efi", CPUs: 2, MemoryMB: 4096, Disks: []vmDisk{
		{Label: "Hard disk 1", CapacityBytes: 40 << 30, BootCandidate: true},
		{Label: "Hard disk 2", CapacityBytes: 10 << 30, RDM: "virtual"},
		{Label: "Hard disk 3", CapacityBytes: 500 << 30, RDM: "physical"},
		{Label: "Hard disk 4", CapacityBytes: 200 << 30, RDM: "physical"},
	}}
}

// Physical RDMs left out: the copies match the other disks, a pass-through
// host disk is checked before the VM is made and attached after its VHDX
// files, and an RDM without one is a warning.
func TestHyperVPlanPassesThroughThePhysicalRDMsLeftOut(t *testing.T) {
	vm := rdmVM()
	copies := []string{`D:\c\APP01-disk0.vhdx`, `D:\c\APP01-disk1.vhdx`}
	if _, err := vmHyperVPlanFor(vm, nil, vmHyperVOptions{Disks: copies}); err == nil || !strings.Contains(err.Error(), "4 disks to copy but 2") {
		t.Fatalf("without leaving out: %v", err)
	}
	plan, err := vmHyperVPlanFor(vm, nil, vmHyperVOptions{Disks: copies, LeavePhysicalRDM: true, PassThrough: map[string]int{"Hard disk 3": 5}, ClusterRole: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Disks) != 2 || len(plan.PassThrough) != 1 || plan.PassThrough[0] != (vmHyperVPassThrough{Label: "Hard disk 3", Disk: 5, Bytes: 500 << 30}) {
		t.Fatalf("plan %+v", plan)
	}
	warnings := strings.Join(plan.Warnings, " ")
	if !strings.Contains(warnings, "Hard disk 4 is a physical-mode raw device mapping that was left out") || !strings.Contains(warnings, "cluster disk") {
		t.Fatalf("warnings %s", warnings)
	}
	script := plan.Script()
	check := strings.Index(script, "Get-Disk -Number 5")
	create := strings.Index(script, "New-VM")
	add := strings.Index(script, "Add-VMHardDiskDrive -VM $vm -ControllerType SCSI -DiskNumber 5")
	if check < 0 || create < 0 || add < 0 || check > create || add < create || !strings.Contains(script, "IsOffline") || !strings.Contains(script, "IsBoot -or $pt.IsSystem") || !strings.Contains(script, "5368709120") {
		t.Fatalf("script order %d %d %d:\n%s", check, create, add, script)
	}
	// A pass-through label that is not a physical RDM is refused.
	if _, err := vmHyperVPlanFor(vm, nil, vmHyperVOptions{Disks: copies, LeavePhysicalRDM: true, PassThrough: map[string]int{"Hard disk 2": 5}}); err == nil {
		t.Fatal("accepted a virtual RDM as pass-through")
	}
	for _, bad := range []struct {
		mode string
		pt   map[string]int
	}{{"keep", nil}, {"", map[string]int{"Hard disk 3": 1}}, {mbRDMLeave, map[string]int{"Hard disk 3": -1}}, {mbRDMLeave, map[string]int{"Hard disk 3": 2, "Hard disk 4": 2}}, {mbRDMLeave, map[string]int{" ": 2}}} {
		if mbCheckRDM(bad.mode, bad.pt) == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
}

// Readiness: a virtual RDM is information for Hyper-V; a physical one still
// blocks with the ways out.
func TestReadinessExplainsRDMsForHyperV(t *testing.T) {
	r := assessVM(rdmVM(), vmTargetHyperV, time.Now())
	codes := vmFindingCodes(&r)
	if codes["rdm-virtual"] != vmSeverityInfo || codes["rdm-physical"] != vmSeverityBlocker {
		t.Fatalf("codes %v", codes)
	}
	for _, f := range r.Findings {
		if f.Code == "rdm-physical" && !strings.Contains(f.Action, "pass the LUN through") {
			t.Fatalf("action %q", f.Action)
		}
	}
}

// A plan VM's RDM choice can change only before its first copy.
func TestPlanRDMChoiceChangesOnlyBeforeTheFirstCopy(t *testing.T) {
	r := newMBRunner(filepath.Join(t.TempDir(), "plans.json"), nil)
	plan := &mbPlan{ID: "p1", Name: "Wave", VMs: []*mbVM{{ID: "vm-1", Name: "APP01", State: mbWaiting}}}
	r.plans = []*mbPlan{plan}
	if err := r.SetRDM("p1", "vm-1", mbRDMLeave, map[string]int{"Hard disk 3": 4}); err != nil {
		t.Fatal(err)
	}
	if vm := plan.VMs[0]; vm.RDM != mbRDMLeave || vm.PassThrough["Hard disk 3"] != 4 {
		t.Fatalf("vm %+v", vm)
	}
	plan.VMs[0].Seeded, plan.VMs[0].State = true, mbReady
	if err := r.SetRDM("p1", "vm-1", "", nil); err == nil || !strings.Contains(err.Error(), "already has copies") {
		t.Fatalf("changed after a copy: %v", err)
	}
	if err := r.SetRDM("p1", "vm-1", mbRDMLeave, map[string]int{"Hard disk 3": 6}); err != nil || plan.VMs[0].PassThrough["Hard disk 3"] != 6 {
		t.Fatalf("pass-through change: %v", err)
	}
}
