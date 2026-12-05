package main

import (
	"strings"
	"testing"

	"github.com/vmware/govmomi/vim25/types"
)

func TestVMwareSerialFollowsTheBIOSUUID(t *testing.T) {
	uuid := "421c5e6f-0a1b-2c3d-4e5f-60718293a4b5"
	if got, want := vmwareSerialFor(uuid, nil), "VMware-42 1c 5e 6f 0a 1b 2c 3d-4e 5f 60 71 82 93 a4 b5"; got != want {
		t.Fatalf("serial %q, want %q", got, want)
	}
	if got := vmwareSerialFor(uuid, map[string]string{"SMBIOS.useShortSerialNumber": "TRUE"}); got != "VMware-421c5e6f0a1b2c3d4e5f60718293a4b5" {
		t.Fatalf("short serial %q", got)
	}
	if got := vmwareSerialFor(uuid, map[string]string{"serialNumber": " ABC123 "}); got != "ABC123" {
		t.Fatalf("own serial %q", got)
	}
	if got := vmwareSerialFor("", nil); got != "" {
		t.Fatalf("no UUID gave %q", got)
	}
	values := vmExtraConfigValues([]types.BaseOptionValue{&types.OptionValue{Key: "serialNumber", Value: "X1"}, &types.OptionValue{Key: "n", Value: int32(4)}, nil})
	if values["serialNumber"] != "X1" || len(values) != 1 {
		t.Fatalf("extra config %v", values)
	}
}

func TestBIOSGUIDAndSerialAreCheckedBeforeUse(t *testing.T) {
	for in, want := range map[string]string{
		"421c5e6f-0a1b-2c3d-4e5f-60718293a4b5":                 "{421C5E6F-0A1B-2C3D-4E5F-60718293A4B5}",
		"{421C5E6F-0A1B-2C3D-4E5F-60718293A4B5}":               "{421C5E6F-0A1B-2C3D-4E5F-60718293A4B5}",
		"00000000-0000-0000-0000-000000000000":                 "",
		"FFFFFFFF-FFFF-FFFF-FFFF-FFFFFFFFFFFF":                 "",
		"not-a-uuid":                                           "",
		"421c5e6f-0a1b-2c3d-4e5f-60718293a4b5'; Remove-Item x": "",
	} {
		if got := vmBIOSGUIDText(in); got != want {
			t.Errorf("%q gave %q, want %q", in, got, want)
		}
	}
	if vmCleanBIOSSerial("VMware-42 1c") != "VMware-42 1c" || vmCleanBIOSSerial(strings.Repeat("x", 65)) != "" || vmCleanBIOSSerial("a\nb") != "" {
		t.Fatal("serial check")
	}
}

func identityVM() vmMachine {
	return vmMachine{Name: "APP01", CPUs: 2, MemoryMB: 4096, Firmware: "efi",
		BIOSUUID: "421c5e6f-0a1b-2c3d-4e5f-60718293a4b5", BIOSSerial: "VMware-42 1c 5e 6f 0a 1b 2c 3d-4e 5f 60 71 82 93 a4 b5",
		Disks: []vmDisk{{Label: "Hard disk 1"}}, NICs: []vmNIC{{Label: "Network adapter 1", Network: "LAN", MAC: "00:50:56:aa:bb:cc"}}}
}

// fittingIdentityVM is a VMware VM whose serialNumber setting gives it a
// serial number Hyper-V can take, so its whole identity carries over.
func fittingIdentityVM() vmMachine {
	vm := identityVM()
	vm.BIOSSerial = "SRV-APP01-0042"
	return vm
}

func TestCutoverGivesTheNewVMTheOldIdentity(t *testing.T) {
	plan, err := vmHyperVPlanFor(fittingIdentityVM(), nil, vmHyperVOptions{Disks: []string{`D:\Copies\APP01\disk1.vhdx`}, Switches: map[string]string{"LAN": "External"}, KeepMAC: true, KeepIdentity: true})
	if err != nil {
		t.Fatal(err)
	}
	if plan.BIOSGUID != "{6F5E1C42-1B0A-3D2C-4E5F-60718293A4B5}" || plan.BIOSSerial == "" || plan.Adapters[0].MAC != "005056AABBCC" {
		t.Fatalf("plan %+v", plan)
	}
	script := plan.Script()
	for _, want := range []string{"'BIOSGUID' '{6F5E1C42-1B0A-3D2C-4E5F-60718293A4B5}'", "'BIOSSerialNumber' 'SRV-APP01-0042'", "ModifySystemSettings($settings.GetText(1))", vmIdentityKept, vmIdentityFailed} {
		if !strings.Contains(script, want) {
			t.Fatalf("script lacks %q:\n%s", want, script)
		}
	}
	// The identity is set while the new VM is still off: before any start.
	plan.Start = true
	script = plan.Script()
	if strings.Index(script, "Set-SimmIdentity 'BIOS UUID'") > strings.Index(script, "Hyper-V\\Start-VM") {
		t.Fatal("the identity must be set before the VM starts")
	}
	if strings.Index(script, "Set-SimmIdentity 'BIOS UUID'") < strings.Index(script, "} catch {") {
		t.Fatal("the identity must run after the VM is created, outside the creation's try")
	}

	plan.noteReport(vmIdentityKept + " BIOS UUID {6F5E1C42-1B0A-3D2C-4E5F-60718293A4B5}")
	plan.noteReport(vmIdentityFailed + " BIOS serial number: The parameter is incorrect.")
	plan.noteReport(vmClusterRoleAdded)
	notes := plan.IdentityNotes()
	if plan.ClusterResult != vmClusterRoleAdded || len(notes) != 2 || !strings.Contains(notes[0], "kept the old VM's BIOS UUID") || !strings.Contains(notes[1], "BIOS serial number: The parameter is incorrect. was not given") {
		t.Fatalf("notes %q, cluster %q", notes, plan.ClusterResult)
	}
}

func TestNewIdentityWhenUntickedOrUnknown(t *testing.T) {
	plan, err := vmHyperVPlanFor(identityVM(), nil, vmHyperVOptions{Disks: []string{`D:\c\disk1.vhdx`}})
	if err != nil {
		t.Fatal(err)
	}
	if plan.BIOSGUID != "" || plan.BIOSSerial != "" || strings.Contains(plan.Script(), "Set-SimmIdentity") {
		t.Fatal("unticked must leave the identity to Hyper-V")
	}
	old := identityVM()
	old.BIOSUUID, old.BIOSSerial = "", ""
	plan, err = vmHyperVPlanFor(old, nil, vmHyperVOptions{Disks: []string{`D:\c\disk1.vhdx`}, KeepIdentity: true})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plan.Script(), "Set-SimmIdentity") || len(plan.Warnings) == 0 || !strings.Contains(plan.Warnings[len(plan.Warnings)-1], "read its server again in Discovery") {
		t.Fatalf("an older inventory must warn and keep Hyper-V's values: %q", plan.Warnings)
	}
}

func TestTestVMsNeverGetTheOldIdentity(t *testing.T) {
	plan, err := vmHyperVPlanFor(identityVM(), nil, vmHyperVOptions{Disks: []string{`D:\c\disk1.vhdx`}, KeepIdentity: true})
	if err != nil {
		t.Fatal(err)
	}
	script := replFailoverScript(plan, `D:\c`, []string{"disk1.vhdx"}, []string{`D:\c\Test cutovers\APP01-TEST\test-0-disk1.vhdx`})
	if strings.Contains(script, "BIOSGUID") || strings.Contains(script, "BIOSSerialNumber") {
		t.Fatal("a test VM runs beside the source and must keep a new identity")
	}
}

func TestAMovedVMGetsTheOldIdentityOnlyWhileBothAreOff(t *testing.T) {
	long := identityVM()
	long.ID = "vm-9"
	if _, err := vmIdentitySourceFor(&vmInventory{VMs: []vmMachine{long}}, "APP01", ""); err == nil || !strings.Contains(err.Error(), "cannot carry over in full") {
		t.Fatalf("VMware's 54-character serial must be refused, not shortened: %v", err)
	}
	old := fittingIdentityVM()
	old.ID = "vm-42"
	inventory := &vmInventory{Server: "vcenter.example.com", VMs: []vmMachine{old, {Name: "OTHER", ID: "vm-7"}}}
	if _, err := vmIdentitySourceFor(nil, "APP01", ""); err == nil {
		t.Fatal("no inventory must be refused")
	}
	found, err := vmIdentitySourceFor(inventory, "app01", "")
	if err != nil || found.ID != "vm-42" {
		t.Fatalf("found %+v, %v", found, err)
	}
	if _, err := vmIdentitySourceFor(inventory, "APP01", "vm-7"); err == nil || !strings.Contains(err.Error(), "read vCenter again") {
		t.Fatalf("a VM without a BIOS UUID must be refused: %v", err)
	}
	hv := old
	hv.Source = vmSourceHyperV
	if _, err := vmIdentitySourceFor(&vmInventory{VMs: []vmMachine{hv}}, "APP01", ""); err == nil {
		t.Fatal("a Hyper-V source must be refused here")
	}
	if vmIdentityOldIsOff(vmOldVMRead{Name: "APP01", PowerState: "poweredOn"}, true) == nil || vmIdentityOldIsOff(vmOldVMRead{}, false) == nil {
		t.Fatal("a running or unread old VM must be refused")
	}
	if vmIdentityOldIsOff(vmOldVMRead{Name: "APP01", PowerState: "poweredOff"}, true) != nil || vmIdentityOldIsOff(vmOldVMRead{Missing: true}, true) != nil {
		t.Fatal("an old VM that is off or gone is fine")
	}
	old.NICs = append(old.NICs, vmNIC{Label: "Network adapter 2", MAC: "not a mac"}, vmNIC{Label: "Network adapter 3", MAC: "00-50-56-11-22-33"})
	script := vmIdentityApplyScript("APP01", "6F1C2A90-0000-4C1E-9D7A-000000000001", old, true)
	for _, want := range []string{
		"Hyper-V\\Get-VM -Name 'APP01'",
		"$vm.Id.ToString() -ne '6f1c2a90-0000-4c1e-9d7a-000000000001'",
		"[string]$vm.State -ne 'Off'",
		"-Name 'Network Adapter 1'", "-StaticMacAddress '005056AABBCC'",
		"-Name 'Network Adapter 3'", "-StaticMacAddress '005056112233'",
		"'BIOSGUID' '{6F5E1C42-1B0A-3D2C-4E5F-60718293A4B5}'",
		"Write-Output (",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("script lacks %q:\n%s", want, script)
		}
	}
	if strings.Contains(script, "Network Adapter 2'") || strings.Contains(script, "Start-VM") || strings.Contains(script, "Remove-") {
		t.Fatalf("script must skip a bad MAC and start or remove nothing:\n%s", script)
	}
	if strings.Index(script, "-ne 'Off'") > strings.Index(script, "Set-VMNetworkAdapter") {
		t.Fatal("the off check must come before any change")
	}
}

// MCHCAI (2026-12-01): vSphere lists config.uuid 4222257c-4105-de5c-...,
// Windows on VMware showed it byte-swapped, and the cutover wrote vSphere's
// form, so the guest reported a new UUID and the RMM listed the VM twice.
func TestTheNewVMGetsTheUUIDAsTheGuestSawIt(t *testing.T) {
	// Microsoft's documented example: raw bytes 42 38 d4 b6 00 90 3e 75 ...
	// show in Windows as B6D43842-9000-753E-9406-B310EAFA2B1E.
	if got := vmGuestUUIDFromVSphere("4238d4b6-0090-3e75-9406-b310eafa2b1e"); got != "{B6D43842-9000-753E-9406-B310EAFA2B1E}" {
		t.Fatalf("got %q", got)
	}
	if got := vmGuestUUIDFromVSphere("4222257c-4105-de5c-ef84-3fe2af960ab1"); got != "{7C252242-0541-5CDE-EF84-3FE2AF960AB1}" {
		t.Fatalf("got %q", got)
	}
	if vmGuestUUIDFromVSphere("") != "" || vmGuestUUIDFromVSphere("00000000-0000-0000-0000-000000000000") != "" {
		t.Fatal("no UUID must give none")
	}
	// A Hyper-V source's BIOSGUID is already what its guest shows.
	hv := identityVM()
	hv.Source, hv.BIOSUUID = vmSourceHyperV, "6F5E1C42-1B0A-3D2C-4E5F-60718293A4B5"
	if got := vmIdentityGUIDFor(hv); got != "{6F5E1C42-1B0A-3D2C-4E5F-60718293A4B5}" {
		t.Fatalf("Hyper-V source got %q", got)
	}
	// Give a moved VM the old identity uses the same form.
	script := vmIdentityApplyScript("APP01", "", identityVM(), false)
	if !strings.Contains(script, "'{6F5E1C42-1B0A-3D2C-4E5F-60718293A4B5}'") {
		t.Fatalf("apply script:\n%s", script)
	}
}

func TestTheFixUpChecksTheIdentityTheCutoverGave(t *testing.T) {
	plan, err := vmHyperVPlanFor(fittingIdentityVM(), nil, vmHyperVOptions{Disks: []string{`D:\c\disk1.vhdx`}, KeepIdentity: true})
	if err != nil {
		t.Fatal(err)
	}
	plan.noteReport(vmIdentityKept + " BIOS UUID " + plan.BIOSGUID)
	plan.noteReport(vmIdentityFailed + " BIOS serial number: The parameter is incorrect.")
	notes := plan.CreationNotes("AAAA-1111", "")
	if !strings.Contains(strings.Join(notes, " "), "keeps the value Hyper-V chose") {
		t.Fatalf("a refused serial must say so: %q", notes)
	}
	base, _ := guestAutoFixPlan(identityVM(), guestAutoFixDefaults())
	withCheck := string(guestAddIdentityCheck(base, "{aaaa-1111}"))
	if !strings.Contains(withCheck, `"identity":{"uuid":"6F5E1C42-1B0A-3D2C-4E5F-60718293A4B5"}`) {
		t.Fatalf("the fix-up plan must ask for the kept UUID only: %s", withCheck)
	}
	if got := string(guestAddIdentityCheck(base, "other")); got != string(base) {
		t.Fatalf("a VM given no identity gets no check: %s", got)
	}
}

// James, 2026-12-05: "make it only an option for compatible migrations".
// VMware's own serial numbers (54 characters) never fit Hyper-V's 32, so a
// VMware VM keeps no part of its identity (half of one still shows up as a
// new machine) and is never given a shortened serial number; a VM whose whole
// identity fits keeps it.
func TestOnlyAWholeIdentityCarriesOver(t *testing.T) {
	if why := vmIdentityFitWhy(identityVM()); !strings.Contains(why, "54 characters") || !strings.Contains(why, "at most 32") {
		t.Fatalf("VMware's default serial must not fit: %q", why)
	}
	plan, err := vmHyperVPlanFor(identityVM(), nil, vmHyperVOptions{Disks: []string{`D:\c\disk1.vhdx`}, KeepIdentity: true})
	if err != nil {
		t.Fatal(err)
	}
	if plan.BIOSGUID != "" || plan.BIOSSerial != "" || strings.Contains(plan.Script(), "Set-SimmIdentity") {
		t.Fatalf("a VM whose identity does not fit must keep none of it: %+v", plan)
	}
	if !strings.Contains(strings.Join(plan.Warnings, " "), "gets its own BIOS UUID and serial number") {
		t.Fatalf("the plan must say why: %q", plan.Warnings)
	}
	for serial, fits := range map[string]bool{
		strings.Repeat("A", 32): true,
		strings.Repeat("A", 33): false,
		"":                      true,
		"bad\x01serial":         false,
	} {
		vm := identityVM()
		vm.BIOSSerial = serial
		if got := vmIdentityFitWhy(vm) == ""; got != fits {
			t.Errorf("serial %q: fits %v, want %v", serial, got, fits)
		}
		plan, err := vmHyperVPlanFor(vm, nil, vmHyperVOptions{Disks: []string{`D:\c\disk1.vhdx`}, KeepIdentity: true})
		if err != nil {
			t.Fatal(err)
		}
		if fits && (plan.BIOSGUID == "" || plan.BIOSSerial != strings.TrimSpace(serial)) || !fits && (plan.BIOSGUID != "" || plan.BIOSSerial != "") {
			t.Errorf("serial %q: plan kept %q %q", serial, plan.BIOSGUID, plan.BIOSSerial)
		}
	}
	// A Hyper-V source's serial number (30 characters) carries over whole.
	hv := identityVM()
	hv.Source, hv.BIOSUUID, hv.BIOSSerial = vmSourceHyperV, "6F5E1C42-1B0A-3D2C-4E5F-60718293A4B5", "1234-5678-9012-3456-7890-1234-56"
	if why := vmIdentityFitWhy(hv); why != "" {
		t.Fatalf("a Hyper-V source must fit: %q", why)
	}
}
