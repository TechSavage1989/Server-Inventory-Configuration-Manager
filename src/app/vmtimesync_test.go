package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func timeSyncVM(name string) vmMachine {
	vm := identityVM()
	vm.Name, vm.GuestOS = name, "Microsoft Windows Server 2022 (64-bit)"
	return vm
}

func TestCutoverTurnsTimeSyncOffOnlyForDomainControllers(t *testing.T) {
	options := vmHyperVOptions{Disks: []string{`D:\Copies\disk1.vhdx`}, Start: true}
	plan, err := vmHyperVPlanFor(timeSyncVM("DC01"), nil, options)
	if err != nil {
		t.Fatal(err)
	}
	if !plan.TimeSyncOff || plan.TimeSyncWhy == "" {
		t.Fatalf("a VM named like a domain controller must get the step: %+v", plan)
	}
	script := plan.Script()
	was, off, start := strings.Index(script, vmTimeSyncWas), strings.Index(script, `Hyper-V\Disable-VMIntegrationService`), strings.Index(script, `Hyper-V\Start-VM`)
	if was < 0 || off < 0 || was > off || off > start {
		t.Fatalf("the state must be reported, then the service turned off, before the VM starts:\n%s", script)
	}
	if !strings.Contains(script, vmTimeSyncServiceID) || strings.Contains(script, "'Time Synchronization'") {
		t.Fatal("the service is found by its ID, because its name is localized")
	}
	if strings.Index(script, vmTimeSyncWas) < strings.Index(script, "} catch {") {
		t.Fatal("the step runs after the VM is created, so a refusal never fails the move")
	}

	// A check that found a domain controller wins over the name.
	checked := timeSyncVM("SRV07")
	checked.Preflight = &vmPreflight{Facts: &vmPreflightFacts{DC: &vmPreflightDC{IsDC: true}}}
	if plan, _ = vmHyperVPlanFor(checked, nil, options); !plan.TimeSyncOff {
		t.Fatal("a checked domain controller must get the step")
	}

	// Never another VM, and never when the operator unticked it.
	if plan, _ = vmHyperVPlanFor(timeSyncVM("APP01"), nil, options); plan.TimeSyncOff || strings.Contains(plan.Script(), "Disable-VMIntegrationService") {
		t.Fatal("a VM that is not a domain controller keeps time synchronization")
	}
	keep := options
	keep.KeepTimeSync = true
	if plan, _ = vmHyperVPlanFor(timeSyncVM("DC01"), nil, keep); plan.TimeSyncOff || strings.Contains(plan.Script(), "Disable-VMIntegrationService") {
		t.Fatal("unticked must leave time synchronization alone")
	}
}

func TestTimeSyncNotesSaveThePreviousState(t *testing.T) {
	plan, _ := vmHyperVPlanFor(timeSyncVM("DC01"), nil, vmHyperVOptions{Disks: []string{`D:\Copies\disk1.vhdx`}})
	folder := filepath.Join(t.TempDir(), "Move")
	if notes := plan.CreationNotes("id", folder); len(notes) != 0 {
		t.Fatalf("no report, no note: %q", notes)
	}
	plan.noteReport(vmTimeSyncWas + " True")
	plan.noteReport(vmTimeSyncOff)
	notes := plan.CreationNotes("1b2c", folder)
	if len(notes) != 1 || !strings.Contains(notes[0], "turned off") || !strings.Contains(notes[0], "w32tm /query /source") {
		t.Fatalf("notes %q", notes)
	}
	files, _ := filepath.Glob(filepath.Join(folder, "DC01-*-timesync.json"))
	if len(files) != 1 {
		t.Fatalf("record files %v", files)
	}
	data, _ := os.ReadFile(files[0])
	var record vmTimeSyncRecord
	if json.Unmarshal(data, &record) != nil || record.WasEnabled != "True" || record.Result != "off" || record.HyperVID != "1b2c" || !strings.Contains(record.ToPutItBack, "Enable-VMIntegrationService") {
		t.Fatalf("record %s", data)
	}

	failed, _ := vmHyperVPlanFor(timeSyncVM("DC02"), nil, vmHyperVOptions{Disks: []string{`D:\Copies\disk1.vhdx`}})
	failed.noteReport(vmTimeSyncFailed + " Access is denied.")
	notes = failed.TimeSyncNotes("", "")
	if len(notes) != 1 || !strings.Contains(notes[0], "could not be turned off") || !strings.Contains(notes[0], "Access is denied.") {
		t.Fatalf("notes %q", notes)
	}
}
