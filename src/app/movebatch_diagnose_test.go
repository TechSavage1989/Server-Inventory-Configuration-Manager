package main

import (
	"context"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// mbDiagFake answers Diagnose start problem's host calls.
type mbDiagFake struct {
	*mbFakeTarget
	dmu        sync.Mutex
	facts      mbDiagFacts
	turnedOff  int
	bootState  string
	bootHB     string
	bootEnded  int
	identities []string
	reads      []bool
}

func (f *mbDiagFake) DiagRead(ctx context.Context, plan *mbPlan, vm *mbVM, id string, readDisk bool) (mbDiagFacts, error) {
	f.dmu.Lock()
	defer f.dmu.Unlock()
	f.reads = append(f.reads, readDisk)
	return f.facts, nil
}

func (f *mbDiagFake) DiagTurnOff(ctx context.Context, plan *mbPlan, vm *mbVM, id string) error {
	f.dmu.Lock()
	defer f.dmu.Unlock()
	f.turnedOff++
	f.facts.State, f.facts.Heartbeat, f.facts.UptimeSeconds = "Off", "", 0
	f.facts.Disk = &mbDiagDisk{Path: `C:\ClusterStorage\Volume1\Copies\app01\disk0_X.avhdx`, Windows: true,
		Drivers: map[string]mbDiagDriver{"storvsc": {Start: 0, FileExists: true}, "vmbus": {Start: 0, FileExists: true}}}
	return nil
}

func (f *mbDiagFake) BootTestStart(ctx context.Context, plan *mbPlan, vm *mbVM, log func(string)) (*mbBootTest, error) {
	return &mbBootTest{Name: mbBootTestName(vm), VMID: "bbbbbbbb-1111-2222-3333-444444444444", Folder: vm.CopyFolder, Copies: []string{"disk0.vhdx"}, Children: []string{vm.CopyFolder + `\Test cutovers\x`}, Started: time.Now()}, nil
}

func (f *mbDiagFake) BootTestState(ctx context.Context, plan *mbPlan, bt *mbBootTest) (string, string, error) {
	return f.bootState, f.bootHB, nil
}

func (f *mbDiagFake) BootTestEnd(ctx context.Context, plan *mbPlan, bt *mbBootTest, log func(string)) error {
	f.dmu.Lock()
	f.bootEnded++
	f.dmu.Unlock()
	return nil
}

func (f *mbDiagFake) DiagNewIdentity(ctx context.Context, plan *mbPlan, vm *mbVM, id, guid, serial string) ([]string, error) {
	f.dmu.Lock()
	defer f.dmu.Unlock()
	f.identities = append(f.identities, guid+" "+serial)
	f.facts.BIOSGUID = guid
	return []string{vmIdentityKept + " BIOS UUID " + guid, vmIdentityKept + " BIOS serial number " + serial}, nil
}

func mbDiagWait(t *testing.T, r *mbRunner, planID, vmID string) *mbVM {
	t.Helper()
	for i := 0; i < 400; i++ {
		r.mu.Lock()
		p, _ := r.planLocked(planID)
		vm := mbFindVM(p, vmID)
		busy := mbDiagBusy(vm)
		copyVM := *vm
		if vm.Diag != nil {
			d := *vm.Diag
			copyVM.Diag = &d
		}
		r.mu.Unlock()
		if !busy {
			return &copyVM
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("the diagnosis did not end")
	return nil
}

func mbDiagFinds(d *mbDiag, code string) *mbDiagFinding {
	for i := range d.Findings {
		if d.Findings[i].Code == code {
			return &d.Findings[i]
		}
	}
	return nil
}

// A cut-over VM that stays at Automatic Repair is found as not starting,
// turned off only on request, its disk read, then a boot test shows the
// copy starts as a plain VM and the fix is its own hardware ID.
func TestDiagnoseAVMThatDoesNotStart(t *testing.T) {
	fake := &mbFakeTarget{}
	target := &mbDiagFake{mbFakeTarget: fake, facts: mbDiagFacts{Found: true, ID: "x", Name: "app01", State: "Running", Heartbeat: "NoContact", UptimeSeconds: 900, Host: "HV02", Generation: 2, BIOSGUID: "{4238D4B6-0090-3E75-1234-1234567890AB}"}}
	runner, now := mbTestRunner(t, fake)
	runner.target = target
	runner.diagPoll = time.Millisecond
	plan, _ := runner.Create("Wave 1", "vc.example.com", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2}, mbVMs("app01"))
	runner.Sweep()
	if err := runner.BeginDiagnose(plan.ID, "vm-app01"); err == nil || !strings.Contains(err.Error(), "after its cutover") {
		t.Fatalf("a VM not cut over was checked: %v", err)
	}
	_ = runner.ScheduleCutover(plan.ID, []string{"vm-app01"}, *now)
	runner.Sweep()

	if err := runner.BeginDiagnose(plan.ID, "vm-app01"); err != nil {
		t.Fatal(err)
	}
	vm := mbDiagWait(t, runner, plan.ID, "vm-app01")
	if vm.Diag.Level != "fail" || !strings.Contains(vm.Diag.Headline, "Windows has not started") {
		t.Fatalf("headline %q (%s)", vm.Diag.Headline, vm.Diag.Level)
	}
	if f := mbDiagFinds(vm.Diag, "nostart"); f == nil || f.Fix != "turnOff" {
		t.Fatalf("no turn-off fix: %+v", vm.Diag.Findings)
	}
	if f := mbDiagFinds(vm.Diag, "boottest-offer"); f == nil || !strings.Contains(f.Evidence, "BIOS UUID") {
		t.Fatalf("the boot test is not offered with the difference: %+v", vm.Diag.Findings)
	}

	// Windows answering or a VM just started is never turned off.
	runner.mu.Lock()
	p, _ := runner.planLocked(plan.ID)
	live := mbFindVM(p, "vm-app01")
	live.Diag.Facts.Heartbeat = "OkApplicationsUnknown"
	runner.mu.Unlock()
	if err := runner.BeginDiagTurnOff(plan.ID, "vm-app01"); err == nil || !strings.Contains(err.Error(), "not turned off") {
		t.Fatalf("a running Windows was turned off: %v", err)
	}
	runner.mu.Lock()
	live.Diag.Facts.Heartbeat = "NoContact"
	runner.mu.Unlock()
	if err := runner.BeginDiagTurnOff(plan.ID, "vm-app01"); err != nil {
		t.Fatal(err)
	}
	vm = mbDiagWait(t, runner, plan.ID, "vm-app01")
	if target.turnedOff != 1 || vm.Diag.Facts.Disk == nil || !vm.Diag.Facts.Disk.Windows {
		t.Fatalf("turn off and disk read: %d %+v", target.turnedOff, vm.Diag.Facts.Disk)
	}

	// While a boot test is there nothing syncs or cuts over.
	target.bootState, target.bootHB = "Running", "OkApplicationsHealthy"
	if err := runner.BeginBootTest(plan.ID, "vm-app01"); err != nil {
		t.Fatal(err)
	}
	vm = mbDiagWait(t, runner, plan.ID, "vm-app01")
	bt := vm.Diag.BootTest
	if bt == nil || bt.Result != "booted" || !bt.Removed || target.bootEnded != 1 {
		t.Fatalf("boot test %+v ended %d", bt, target.bootEnded)
	}
	f := mbDiagFinds(vm.Diag, "boottest-booted")
	if f == nil || f.Fix != "newIdentity" || vm.Diag.Headline != f.Say {
		t.Fatalf("booted finding %+v, headline %q", f, vm.Diag.Headline)
	}
	if err := runner.BeginBootTest(plan.ID, "vm-app01"); err != nil {
		t.Fatalf("a second boot test after the first was removed: %v", err)
	}
	_ = mbDiagWait(t, runner, plan.ID, "vm-app01")

	if err := runner.BeginDiagIdentity(plan.ID, "vm-app01"); err != nil {
		t.Fatal(err)
	}
	vm = mbDiagWait(t, runner, plan.ID, "vm-app01")
	if len(target.identities) != 1 || vm.Diag.Identity == "" || mbDiagFinds(vm.Diag, "identity-new") == nil {
		t.Fatalf("identity %v %+v", target.identities, vm.Diag)
	}
	if f := mbDiagFinds(vm.Diag, "boottest-booted"); f == nil || f.Fix != "rollback" {
		t.Fatalf("after a new ID the fix is Roll back: %+v", f)
	}
}

// A boot test left on the copies holds syncs, cutovers, tests and Migrate
// again, and an interrupted one stays recorded for removal.
func TestBootTestHoldsTheCopies(t *testing.T) {
	vm := &mbVM{Name: "app01", State: mbReady, Seeded: true, Diag: &mbDiag{BootTest: &mbBootTest{Name: "app01-BOOTTEST"}}}
	if why := mbSyncSkipReason(vm); !strings.Contains(why, "being checked") {
		t.Fatalf("sync: %q", why)
	}
	if why := mbCanCutOver(vm); !strings.Contains(why, "being checked") {
		t.Fatalf("cutover: %q", why)
	}
	plan := &mbPlan{VMs: []*mbVM{vm}}
	if due := mbDue([]*mbPlan{plan}, time.Now().Add(time.Hour), 4, nil); len(due) != 0 {
		t.Fatalf("due: %+v", due)
	}
	vm.Diag.Step = mbDiagStepWatch
	mbDiagInterrupted([]*mbPlan{plan})
	if vm.Diag.Step != "" || vm.Diag.BootTest.Result != "error" || vm.Diag.BootTest.Removed {
		t.Fatalf("interrupted %+v", vm.Diag.BootTest)
	}
	mbDiagJudge(plan, &mbVM{Name: "app01", State: mbDone}, vm.Diag)
}

// The disk checks name a missing filter and a storage driver that does not
// load at boot, and never blame a third-party filter that loads.
func TestDiagnoseDiskFindings(t *testing.T) {
	plan := &mbPlan{Settings: mbSettings{NewIdentity: true}}
	vm := &mbVM{Name: "app01", State: mbDone, CutOver: time.Date(2026, 12, 2, 3, 0, 0, 0, time.UTC), Volumes: []vmVolumeInfo{{Disk: 1, Partition: 3, Kind: vmVolBitLocker}}}
	disk := &mbDiagDisk{Windows: true,
		SrtTrail:  &mbDiagFile{Time: "2026-12-02T03:20:00Z"},
		SrtCauses: []string{"Boot critical file d:\\windows\\system32\\drivers\\storvsc.sys is corrupt."},
		Hiberfil:  &mbDiagFile{Time: "2026-12-01T22:00:00Z"},
		System:    &mbDiagFile{Time: "2026-12-02T02:58:00Z"},
		Drivers: map[string]mbDiagDriver{
			"storvsc": {Start: 3, File: `System32\drivers\storvsc.sys`, FileExists: true},
			"vmbus":   {Start: 0, FileExists: true},
			"fltsrv":  {Start: 0, File: `System32\drivers\fltsrv.sys`, FileExists: true},
			"ghost":   {Start: -1},
		},
		Filters: map[string]mbDiagFilters{"disk": {Upper: []string{"partmgr", "fltsrv"}}, "volume": {Upper: []string{"volsnap", "ghost"}}},
	}
	d := &mbDiag{Facts: &mbDiagFacts{Found: true, State: "Off", Disk: disk}}
	mbDiagJudge(plan, vm, d)
	for code, level := range map[string]string{"srt-cause": "fail", "driver-start": "fail", "filter-missing": "fail", "filter-third": "info", "hiberfil": "warn", "bitlocker": "warn", "times": "info"} {
		f := mbDiagFinds(d, code)
		if f == nil || f.Level != level {
			t.Fatalf("%s: %+v (all %+v)", code, f, d.Findings)
		}
	}
	if f := mbDiagFinds(d, "filter-third"); !strings.Contains(f.Say, "Acronis") || !strings.Contains(f.Evidence, "not a cause") {
		t.Fatalf("fltsrv: %+v", f)
	}
	if d.Level != "fail" || !strings.HasPrefix(d.Headline, "Startup Repair found the cause") {
		t.Fatalf("headline %q", d.Headline)
	}
	// A clean disk says so.
	clean := &mbDiag{Facts: &mbDiagFacts{Found: true, State: "Off", Disk: &mbDiagDisk{Windows: true, Drivers: map[string]mbDiagDriver{"storvsc": {Start: 0, FileExists: true}}}}}
	mbDiagJudge(plan, &mbVM{Name: "app01", State: mbDone}, clean)
	if !strings.HasPrefix(clean.Headline, "Nothing on the disk stops Windows starting") {
		t.Fatalf("clean headline %q", clean.Headline)
	}
}

func TestDiagnoseScriptsOnlyReadAndNewIdentityLooksLikeHyperVs(t *testing.T) {
	script := mbDiagScript("AAAA-1", true, "[Console]::Out.WriteLine(%s)")
	for _, want := range []string{"-ReadOnly", "-NoDriveLetter", "Dismount-VHD", "reg.exe\" unload", "Remove-Item -LiteralPath $temp", "Hyper-V\\Get-VM -Id $dgId", "'aaaa-1'"} {
		if !strings.Contains(script, want) {
			t.Fatalf("diagnosis script lacks %q", want)
		}
	}
	for _, never := range []string{"Set-ItemProperty", "Remove-ItemProperty", "-TurnOff", "Start-VM", "Set-VM ", "New-ItemProperty", "Set-Content"} {
		if strings.Contains(script, never) {
			t.Fatalf("diagnosis script changes something: %q", never)
		}
	}
	off := mbDiagTurnOffScript("AAAA-1", "app01")
	if !strings.Contains(off, "Heartbeat") || !strings.Contains(off, "Uptime.TotalSeconds -lt 180") || !strings.Contains(off, "$vm.Name -ne 'app01'") {
		t.Fatalf("turn off script: %s", off)
	}
	id := mbDiagIdentityScript("AAAA-1", "app01", "{G}", "S", "[Console]::Out.WriteLine(%s)")
	if !strings.Contains(id, "-ne 'Off'") || !strings.Contains(id, "Set-SimmIdentity 'BIOS UUID' 'BIOSGUID' '{G}'") {
		t.Fatalf("identity script: %s", id)
	}
	for i := 0; i < 20; i++ {
		guid, serial, err := mbDiagNewIdentity()
		if err != nil {
			t.Fatal(err)
		}
		if !regexp.MustCompile(`^\{[0-9A-F]{8}-[0-9A-F]{4}-4[0-9A-F]{3}-[89AB][0-9A-F]{3}-[0-9A-F]{12}\}$`).MatchString(guid) {
			t.Fatalf("guid %s", guid)
		}
		if len(serial) > vmHyperVSerialLimit || !regexp.MustCompile(`^(\d{4}-){6}\d{2}$`).MatchString(serial) {
			t.Fatalf("serial %s", serial)
		}
	}
	facts, err := mbDiagParse([]string{"noise", mbDiagPrefix + `{"found":true,"name":"app01","state":"Off","disk":{"windows":true,"drivers":{"storvsc":{"start":0,"fileExists":true}},"filters":{"disk":{"upper":["partmgr"],"lower":[]}}}}`})
	if err != nil || !facts.Found || facts.Disk.Drivers["storvsc"].Start != 0 || facts.Disk.Filters["disk"].Upper[0] != "partmgr" {
		t.Fatalf("parse %+v %v", facts, err)
	}
}
