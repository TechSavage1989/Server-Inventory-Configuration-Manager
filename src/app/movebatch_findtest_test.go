package main

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// mbFinderTarget is the fake target plus the test VM finder: the host holds
// one test VM, found with the state it is in.
type mbFinderTarget struct {
	*mbFakeTarget
	startErr error
	hostID   string
	state    string
	finds    []string
}

func (f *mbFinderTarget) StartTest(ctx context.Context, plan *mbPlan, vm *mbVM, log func(string)) (*mbTest, error) {
	f.mbFakeTarget.StartTest(ctx, plan, vm, log)
	if f.startErr != nil {
		// The VM was made but its ID never came back.
		return &mbTest{Name: vm.Name + "-TEST", Folder: `C:\Copies\` + vm.Name, Children: []string{`C:\Copies\` + vm.Name + `\Test cutovers\` + vm.Name + `-TEST\test-0-disk0.vhdx`}}, f.startErr
	}
	return &mbTest{Name: vm.Name + "-TEST", VMID: f.hostID}, nil
}

func (f *mbFinderTarget) FindTest(ctx context.Context, plan *mbPlan, vm *mbVM) (string, string, error) {
	f.finds = append(f.finds, vm.Test.VMID)
	return f.hostID, f.state, nil
}

func (f *mbFinderTarget) StartTestVM(ctx context.Context, plan *mbPlan, vm *mbVM) (string, error) {
	if vm.Test.VMID != f.hostID {
		return "", errors.New("wrong VM")
	}
	f.state = "Running"
	return f.state, nil
}

func TestPlanFindsAndStartsATestVMWhoseCreationStoppedPartWay(t *testing.T) {
	const id = "66666666-2222-3333-4444-555555555555"
	target := &mbFinderTarget{mbFakeTarget: &mbFakeTarget{}, startErr: errors.New("the test VM was not made: Start-VM failed"), hostID: id, state: "Off"}
	runner, _ := mbTestRunner(t, target.mbFakeTarget)
	runner.target = target
	plan, err := runner.Create("Wave", "vc1", mbSettings{SyncMinutes: 60, Concurrency: 1}, []mbVM{{ID: "vm-1", Name: "APP01"}})
	if err != nil {
		t.Fatal(err)
	}
	runner.mu.Lock()
	vm := mbFindVM(runner.plans[0], "vm-1")
	vm.State, vm.Seeded, vm.CopyFolder, vm.Disks = mbReady, true, `C:\Copies\APP01`, []string{`C:\Copies\APP01\disk0.vhdx`}
	runner.mu.Unlock()

	if err := runner.StartTest(context.Background(), plan.ID, "vm-1"); err == nil || !strings.Contains(err.Error(), "Start-VM failed") {
		t.Fatalf("start error %v", err)
	}
	runner.mu.Lock()
	vm = mbFindVM(runner.plans[0], "vm-1")
	if vm.State != mbTesting || vm.Test == nil || vm.Test.VMID != id || !strings.Contains(vm.Test.Error, "Start-VM failed") {
		runner.mu.Unlock()
		t.Fatalf("the failed test was not kept with the found ID and its reason: %+v %+v", vm.State, vm.Test)
	}
	runner.mu.Unlock()

	found, state, err := runner.FindTest(context.Background(), plan.ID, "vm-1")
	if err != nil || found != id || state != "Off" {
		t.Fatalf("find %q %q %v", found, state, err)
	}
	if state, err = runner.StartTestVM(context.Background(), plan.ID, "vm-1"); err != nil || state != "Running" {
		t.Fatalf("start %q %v", state, err)
	}
	runner.mu.Lock()
	if e := mbFindVM(runner.plans[0], "vm-1").Test.Error; e != "" {
		t.Fatalf("a started test VM keeps its old error %q", e)
	}
	runner.mu.Unlock()
}

func TestPlanEndTestLooksForATestVMWithoutAnID(t *testing.T) {
	const id = "66666666-2222-3333-4444-555555555555"
	target := &mbFinderTarget{mbFakeTarget: &mbFakeTarget{}, hostID: id, state: "Off"}
	runner, _ := mbTestRunner(t, target.mbFakeTarget)
	runner.target = target
	plan, err := runner.Create("Wave", "vc1", mbSettings{SyncMinutes: 60, Concurrency: 1}, []mbVM{{ID: "vm-1", Name: "APP01"}})
	if err != nil {
		t.Fatal(err)
	}
	runner.mu.Lock()
	vm := mbFindVM(runner.plans[0], "vm-1")
	vm.State, vm.Test = mbTesting, &mbTest{Name: "APP01-TEST", Folder: `C:\Copies\APP01`, Children: []string{`C:\x.vhdx`}}
	runner.mu.Unlock()
	if err := runner.EndTest(context.Background(), plan.ID, "vm-1"); err != nil {
		t.Fatal(err)
	}
	if len(target.finds) == 0 || target.finds[0] != "" {
		t.Fatalf("End test did not look for the VM first: %v", target.finds)
	}
}

func TestFindTestScriptTakesOnlyTheTestsOwnVM(t *testing.T) {
	test := &mbTest{Name: "APP'01-TEST", Folder: `C:\Copies\APP01`, Children: []string{`C:\Copies\APP01\Test cutovers\APP'01-TEST\test-0-disk0.vhdx`}}
	script := mbFindTestScript(test, mbTestRoot(nil, test))
	for _, want := range []string{
		"Hyper-V\\Get-VM -Name 'APP''01-TEST'",
		"$root = 'C:\\Copies\\APP01\\Test cutovers'",
		"$want -notcontains $_",
		"StartsWith($root",
		"SIMM-TESTSTATE",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("script lacks %q:\n%s", want, script)
		}
	}
	for _, never := range []string{"Remove-VM", "Stop-VM", "Start-VM", "Set-VM", "New-VM"} {
		if strings.Contains(script, never) {
			t.Fatalf("the find script must only read, found %s", never)
		}
	}
	test.VMID = "66666666-2222-3333-4444-555555555555"
	if script := mbFindTestScript(test, mbTestRoot(nil, test)); !strings.Contains(script, "Get-VM -Id '66666666-2222-3333-4444-555555555555'") || !strings.Contains(script, "$_.Name -eq 'APP''01-TEST'") {
		t.Fatalf("recorded ID script:\n%s", script)
	}
	start := mbStartTestScript(test)
	if !strings.Contains(start, "Get-VM -Id '66666666") || !strings.Contains(start, "-ne 'APP''01-TEST'") || strings.Contains(start, "Remove-VM") || strings.Contains(start, "-Force") {
		t.Fatalf("start script:\n%s", start)
	}
	id, state := mbFoundTest([]string{"SIMM-TESTSTATE Off", " 66666666-2222-3333-4444-555555555555 ", ""})
	if id != "66666666-2222-3333-4444-555555555555" || state != "Off" {
		t.Fatalf("parsed %q %q", id, state)
	}
	if id, _ := mbFoundTest([]string{"WARNING: something"}); id != "" {
		t.Fatalf("a warning was taken as an ID")
	}
}

// End test with no recorded ID must be a valid script that removes no VM:
// 3.4.0 replaced only the start of the Get-VM line and left
// "$vm = $null -ErrorAction SilentlyContinue", which PowerShell refused.
func TestEndTestScriptWithoutAnIDRemovesNoVM(t *testing.T) {
	test := &mbTest{Name: "APP01-TEST", Folder: `C:\Copies\APP01`, Copies: []string{"disk0.vhdx"}, Children: []string{`C:\Copies\APP01\Test cutovers\APP01-TEST\test-0-disk0.vhdx`}}
	script := mbEndTestScript(test)
	if strings.Contains(script, "$null -ErrorAction") || !strings.Contains(script, "$vm = $null\n") || strings.Contains(script, "Get-VM -Id") {
		t.Fatalf("end script without an ID:\n%s", script)
	}
	test.VMID = "66666666-2222-3333-4444-555555555555"
	if script := mbEndTestScript(test); !strings.Contains(script, "Get-VM -Id '66666666-2222-3333-4444-555555555555' -ErrorAction SilentlyContinue") || strings.Contains(script, "Get-VM -Name") {
		t.Fatalf("end script with an ID:\n%s", script)
	}
}

// mbTestScriptsForParsing are every script a plan's test steps send to a
// Hyper-V host, for the Windows PowerShell parser check.
func mbTestScriptsForParsing(t *testing.T) map[string]string {
	t.Helper()
	plan, err := vmHyperVPlanFor(identityVM(), nil, vmHyperVOptions{Folder: `D:\c\Test cutovers`, Disks: []string{`D:\c\Test cutovers\APP01-TEST\test-0-disk1.vhdx`}, Start: true})
	if err != nil {
		t.Fatal(err)
	}
	plan.Name = "APP'01-TEST"
	remote := *plan
	remote.Remote = true
	scripts := map[string]string{
		"start-local":  replFailoverScript(plan, `D:\c`, []string{"disk1.vhdx"}, []string{`D:\c\Test cutovers\APP01-TEST\test-0-disk1.vhdx`}),
		"start-remote": replFailoverScript(&remote, `D:\c`, []string{"disk1.vhdx"}, []string{`D:\c\Test cutovers\APP01-TEST\test-0-disk1.vhdx`}),
	}
	test := &mbTest{Name: "APP'01-TEST", Folder: `D:\c`, Copies: []string{"disk1.vhdx"}, Children: []string{`D:\c\Test cutovers\APP'01-TEST\test-0-disk1.vhdx`}}
	scripts["end-noid"] = mbEndTestScript(test)
	scripts["find-noid"] = mbFindTestScript(test, mbTestRoot(nil, test))
	test.VMID = "66666666-2222-3333-4444-555555555555"
	scripts["end-id"] = mbEndTestScript(test)
	scripts["find-id"] = mbFindTestScript(test, mbTestRoot(nil, test))
	scripts["start-vm"] = mbStartTestScript(test)
	scripts["ha-node"] = mbHAScript("APP'01", "66666666-2222-3333-4444-555555555555", true, "HV'02", "[Console]::Out.WriteLine(%s)")
	scripts["ha-here"] = mbHAScript("APP'01", "66666666-2222-3333-4444-555555555555", false, "", "Write-Output (%s)")
	scripts["leftover-local"] = mbLeftoverFindScript("APP'01", []string{`D:\c\APP'01\disk1.vhdx`}, "[Console]::Out.WriteLine(%s)")
	scripts["leftover-remote"] = mbLeftoverFindScript("APP'01", []string{`D:\c\APP'01\disk1.vhdx`}, "Write-Output (%s)")
	return scripts
}
