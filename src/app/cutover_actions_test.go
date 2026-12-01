package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func cxSampleVM() vmMachine {
	return vmMachine{ID: "vm-42", Name: "APP01", GuestHostName: "app01.corp.example.com", NICs: []vmNIC{
		{Label: "Network adapter 1", MAC: "00:50:56:aa:bb:01", StaticAddresses: []string{"192.0.2.10/24"}, DNSSuffix: "corp.example.com"},
		{Label: "Network adapter 2", MAC: "00:50:56:aa:bb:02", IPAddresses: []string{"10.20.0.10"}},
	}}
}

func TestCutoverActionsCheckTidiesAndRefusesBadValues(t *testing.T) {
	good := &cxSettings{DNS: cxDNSSettings{Enabled: true, Server: "dc01.corp.example.com", Zone: "Corp.Example.com."}, PreScript: `C:\Scripts\before.ps1`, PostScript: `\\share\scripts\after.cmd`,
		VMs: []cxVM{{VMID: "vm-42", Name: "APP01", Address: "198.51.100.10 255.255.255.0", Gateway: "198.51.100.1", DNSServers: []string{"198.51.100.5", ""}, Services: []string{" W3SVC ", "", "MSSQL$SQLEXPRESS"}, Command: "iisreset /restart"}}}
	if err := cxCheck(good); err != nil {
		t.Fatal(err)
	}
	vm := good.VMs[0]
	if vm.Address != "198.51.100.10/24" || vm.NIC != 1 || len(vm.DNSServers) != 1 || strings.Join(vm.Services, ",") != "W3SVC,MSSQL$SQLEXPRESS" || good.DNS.Zone != "corp.example.com" {
		t.Fatalf("not tidied: %+v %+v", vm, good.DNS)
	}
	bad := map[string]cxSettings{
		"relative script": {PreScript: `scripts\before.ps1`},
		"script type":     {PostScript: `C:\Scripts\after.vbs`},
		"no dns server":   {DNS: cxDNSSettings{Enabled: true}},
		"gateway outside": {VMs: []cxVM{{VMID: "a", Address: "198.51.100.10/24", Gateway: "198.51.101.1"}}},
		"gateway alone":   {VMs: []cxVM{{VMID: "a", Gateway: "198.51.100.1"}}},
		"bad mask":        {VMs: []cxVM{{VMID: "a", Address: "198.51.100.10/255.0.255.0"}}},
		"two lines":       {VMs: []cxVM{{VMID: "a", Command: "net stop x\nformat c:"}}},
		"service name":    {VMs: []cxVM{{VMID: "a", Services: []string{"bad;name"}}}},
		"twice":           {VMs: []cxVM{{VMID: "a"}, {VMID: "A"}}},
		"long script":     {ScriptMinutes: cxScriptMax + 1},
	}
	for name, settings := range bad {
		s := settings
		if err := cxCheck(&s); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if !cxEmpty(&cxSettings{VMs: []cxVM{{VMID: "a"}}}) || cxEmpty(&cxSettings{PostScript: `C:\a.ps1`}) {
		t.Error("cxEmpty is wrong")
	}
}

// The fix-up plan carries the new address by the old guest's MAC, the
// services in order and the command; a VM with no actions gets the plan as
// before.
func TestFixUpPlanCarriesTheCutoverActions(t *testing.T) {
	vm := cxSampleVM()
	plain, _ := guestAutoFixPlan(vm, guestAutoFixDefaults())
	same, err := guestAutoFixPlanWith(vm, guestAutoFixDefaults(), cxGuestExtra{})
	if err != nil || string(same) != string(plain) {
		t.Fatalf("a VM without actions changed its plan: %s", same)
	}
	actions := &cxVM{VMID: vm.ID, NIC: 1, Address: "198.51.100.10/24", Gateway: "198.51.100.1", DNSServers: []string{"198.51.100.5"}, Services: []string{"W3SVC", "WAS"}, Command: "iisreset"}
	extra, err := cxGuestExtraFor(vm, actions)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := guestAutoFixPlanWith(vm, guestAutoFixDefaults(), extra)
	if err != nil {
		t.Fatal(err)
	}
	var plan struct {
		ReIP     []cxGuestReIP   `json:"reip"`
		Services []string        `json:"services"`
		Command  *cxGuestCommand `json:"command"`
		Adapters []any           `json:"adapters"`
	}
	if err := json.Unmarshal(raw, &plan); err != nil {
		t.Fatal(err)
	}
	if len(plan.ReIP) != 1 || plan.ReIP[0].Capture != guestMACFromVMware("00:50:56:aa:bb:01") || plan.ReIP[0].Address != "198.51.100.10" || plan.ReIP[0].Prefix != 24 || plan.ReIP[0].Gateway != "198.51.100.1" {
		t.Fatalf("re-IP: %+v", plan.ReIP)
	}
	if strings.Join(plan.Services, ",") != "W3SVC,WAS" || plan.Command == nil || plan.Command.Seconds != cxCommandDefault*60 || len(plan.Adapters) != 2 {
		t.Fatalf("plan: %s", raw)
	}
	if _, err := cxGuestExtraFor(vm, &cxVM{VMID: vm.ID, NIC: 5, Address: "198.51.100.10/24"}); err == nil {
		t.Error("an adapter the VM lacks was accepted")
	}
}

func TestDNSItemUsesTheGuestNameAndZone(t *testing.T) {
	vm := cxSampleVM()
	item, why := cxDNSItemFor(vm, &cxVM{NIC: 1, Address: "198.51.100.10/24"}, cxDNSSettings{})
	if why != "" || item.Name != "app01" || item.Zone != "corp.example.com" || item.Old != "192.0.2.10" || item.New != "198.51.100.10" {
		t.Fatalf("%+v %s", item, why)
	}
	item, _ = cxDNSItemFor(vm, &cxVM{NIC: 1, Address: "198.51.100.10/24", HostName: "web"}, cxDNSSettings{Zone: "example.net"})
	if item.Name != "web" || item.Zone != "example.net" {
		t.Fatalf("typed name: %+v", item)
	}
	if _, why := cxDNSItemFor(vm, &cxVM{NIC: 1}, cxDNSSettings{}); why == "" {
		t.Error("a VM keeping its address got a DNS change")
	}
	if _, why := cxDNSItemFor(vm, &cxVM{NIC: 1, Address: "192.0.2.10/24"}, cxDNSSettings{}); why == "" {
		t.Error("the same address got a DNS change")
	}
	nozone := vmMachine{ID: "x", Name: "X", GuestHostName: "x", NICs: []vmNIC{{MAC: "00:50:56:00:00:01", IPAddresses: []string{"192.0.2.7"}}}}
	if _, why := cxDNSItemFor(nozone, &cxVM{NIC: 1, Address: "198.51.100.7/24"}, cxDNSSettings{}); !strings.Contains(why, "zone") {
		t.Errorf("no zone: %q", why)
	}
}

// The change list adds the new record before removing the old one, leaves
// records of other hosts alone, and its hash changes when DNS does.
func TestDNSPlanMovesOnlyThisHostsRecords(t *testing.T) {
	item := cxDNSItem{Key: "vm-42", VM: "APP01", Name: "app01", Zone: "corp.example.com", Old: "192.0.2.10", New: "198.51.100.10"}
	read := cxDNSRead{Key: "vm-42", ZoneFound: true, A: []string{"192.0.2.10", "192.0.2.99"},
		OldReverse: "2.0.192.in-addr.arpa", OldPtrName: "10", OldPtr: []string{"app01.corp.example.com.", "alias.corp.example.com"},
		NewReverse: "100.51.198.in-addr.arpa", NewPtrName: "10"}
	p := cxDNSPlan(item, read)
	got := []string{}
	for _, c := range p.Changes {
		got = append(got, c.Op+" "+c.Type+" "+c.Data)
	}
	if strings.Join(got, "; ") != "add A 198.51.100.10; remove A 192.0.2.10; add PTR app01.corp.example.com; remove PTR app01.corp.example.com" {
		t.Fatalf("changes: %v", got)
	}
	if len(p.Notes) != 2 || p.Block != "" || p.Hash == "" {
		t.Fatalf("notes %v block %q", p.Notes, p.Block)
	}
	read.A = []string{"198.51.100.10"}
	moved := cxDNSPlan(item, read)
	if moved.Hash == p.Hash || len(moved.Changes) != 2 {
		t.Fatalf("hash did not follow DNS: %+v", moved.Changes)
	}
	done := cxDNSPlan(item, cxDNSRead{ZoneFound: true, A: []string{"198.51.100.10"}, NewReverse: "100.51.198.in-addr.arpa", NewPtrName: "10", NewPtr: []string{"app01.corp.example.com"}})
	if len(done.Changes) != 0 || !strings.Contains(strings.Join(done.Notes, " "), "already points") {
		t.Fatalf("met: %+v", done)
	}
	if b := cxDNSPlan(item, cxDNSRead{}); b.Block == "" || len(b.Changes) != 0 {
		t.Fatal("a missing zone was not refused")
	}
	norev := cxDNSPlan(item, cxDNSRead{ZoneFound: true, A: []string{"192.0.2.10"}})
	for _, c := range norev.Changes {
		if c.Type == "PTR" {
			t.Fatal("a PTR record was planned with no reverse zone")
		}
	}
	// Undo removes what was added and adds back what was removed, adds
	// first, and only for changes that were made.
	applied := append([]cxDNSChange(nil), p.Changes...)
	for index := range applied {
		applied[index].State = "done"
	}
	applied[3].State = "skipped"
	undo := cxDNSUndo(applied)
	got = got[:0]
	for _, c := range undo {
		got = append(got, c.Op+" "+c.Type+" "+c.Data)
	}
	if strings.Join(got, "; ") != "add A 192.0.2.10; remove PTR app01.corp.example.com; remove A 198.51.100.10" {
		t.Fatalf("undo: %v", got)
	}
}

func TestCutoverBoardMarksInterruptedStepsFailed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cutover-actions.json")
	var board cxBoard
	if err := board.Open(path); err != nil {
		t.Fatal(err)
	}
	s := &cxSettings{DNS: cxDNSSettings{Enabled: true, Server: "dc01"}, PreScript: `C:\a.ps1`, PostScript: `C:\b.ps1`}
	vm := cxVM{VMID: "vm-42", Name: "APP01", Address: "198.51.100.10/24"}
	steps := cxStepsFor(s, vm, true)
	if len(steps) != 3 || steps[0].State != cxRunning || steps[1].Key != cxStepDNS {
		t.Fatalf("steps: %+v", steps)
	}
	if len(cxStepsFor(s, cxVM{VMID: "x"}, false)) != 2 {
		t.Fatal("a VM keeping its address got a DNS step")
	}
	board.Start(cxStatus{VM: "APP01", VMID: "vm-42", Settings: *s, Steps: steps})
	board.SetStep("APP01", cxStepPre, cxDone, "finished", strings.Repeat("x", 5000))
	if got := board.Get("app01"); got == nil || got.Steps[0].State != cxDone || len(got.Steps[0].Output) > 4010 {
		t.Fatalf("%+v", got)
	}
	var again cxBoard
	if err := again.Open(path); err != nil {
		t.Fatal(err)
	}
	got := again.Get("APP01")
	if got == nil || got.Steps[1].State != cxFailed || got.Steps[0].State != cxDone || got.Settings.PreScript != `C:\a.ps1` {
		t.Fatalf("reloaded: %+v", got)
	}
	data, _ := os.ReadFile(path)
	if strings.Contains(string(data), "password") {
		t.Fatal("the board holds a secret")
	}
}

type cxFakeHooks struct {
	calls int
	err   error
}

func (h *cxFakeHooks) BeforeCutover(ctx context.Context, plan *mbPlan, vm *mbVM, log func(string)) error {
	h.calls++
	return h.err
}

// A failed script before cutover stops it before the guest is shut down,
// and the cutover is not retried by itself.
func TestPlanScriptBeforeCutoverCanStopIt(t *testing.T) {
	target := &mbFakeTarget{}
	runner, now := mbTestRunner(t, target)
	hooks := &cxFakeHooks{err: errors.New("ended with exit code 2")}
	runner.hooks = hooks
	settings := mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 1, CutoverActions: &cxSettings{PreScript: `C:\Scripts\drain.ps1`, VMs: []cxVM{{VMID: "vm-app01", Name: "app01", Services: []string{"W3SVC"}}, {VMID: "vm-gone", Name: "gone"}}}}
	plan, err := runner.Create("Hooks", "vc.example.com", settings, mbVMs("app01"))
	if err != nil {
		t.Fatal(err)
	}
	if got := plan.Settings.CutoverActions.VMs; len(got) != 1 {
		t.Fatalf("actions for a VM outside the plan were kept: %+v", got)
	}
	runner.Sweep()
	*now = now.Add(time.Minute)
	if err := runner.ScheduleCutover(plan.ID, []string{"vm-app01"}, *now); err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	if hooks.calls != 1 || len(target.cutovers) != 0 {
		t.Fatalf("hook calls %d, cutovers %v", hooks.calls, target.cutovers)
	}
	views, _, _ := runner.View()
	vm := views[0].VMs[0]
	if vm.State != mbFailed || !strings.Contains(vm.Error, "nothing was changed on the source") || !vm.CutoverAt.IsZero() {
		t.Fatalf("%+v", vm)
	}
	// Settings saved from the form keep the actions; SetCutoverActions
	// changes them and refuses a VM outside the plan.
	if err := runner.Update(plan.ID, mbSettings{SyncMinutes: 30, Concurrency: 1}); err != nil {
		t.Fatal(err)
	}
	views, _, _ = runner.View()
	if views[0].Settings.CutoverActions == nil || views[0].Settings.CutoverActions.PreScript == "" {
		t.Fatal("saving the settings dropped the cutover actions")
	}
	if err := runner.SetCutoverActions(plan.ID, &cxSettings{VMs: []cxVM{{VMID: "vm-other"}}}); err == nil {
		t.Fatal("a VM outside the plan was accepted")
	}
	hooks.err = nil
	if err := runner.SetCutoverActions(plan.ID, &cxSettings{}); err != nil {
		t.Fatal(err)
	}
	views, _, _ = runner.View()
	if views[0].Settings.CutoverActions != nil {
		t.Fatal("empty actions were kept")
	}
}

type rbFakeDNSOps struct {
	rbFakeOps
	dnsErr error
}

func (f *rbFakeDNSOps) RestoreDNS(ctx context.Context, rec *rbRecord, log func(string)) (int, error) {
	f.calls = append(f.calls, "dns")
	return 2, f.dnsErr
}

// Roll back puts DNS back after the new VM is off and before the old VM
// starts; a DNS failure still starts the old VM and says so.
func TestRollbackPutsTheDNSRecordsBack(t *testing.T) {
	rec := rbSample()
	rec.DNSRecord = `C:\records\APP01-dns.json`
	options := rbOptions{TurnOff: true, Reconnect: true, Start: true}
	ops := &rbFakeDNSOps{rbFakeOps: rbFakeOps{state: "off"}}
	ended := rbRun(context.Background(), rec, options, ops, nil)
	if strings.Join(ops.calls, ",") != "stop,state,reconnect,dns,start" || ended.State != rbStateDone {
		t.Fatalf("%v %s", ops.calls, ended.State)
	}
	ops = &rbFakeDNSOps{rbFakeOps: rbFakeOps{state: "off"}, dnsErr: errors.New("access denied")}
	ended = rbRun(context.Background(), rec, options, ops, nil)
	if strings.Join(ops.calls, ",") != "stop,state,reconnect,dns,start" || ended.State != rbStatePartial || !strings.Contains(ended.Message, "DNS") {
		t.Fatalf("%v %s %s", ops.calls, ended.State, ended.Message)
	}
	// Operations without DNS mark it for doing by hand.
	plain := &rbFakeOps{state: "off"}
	ended = rbRun(context.Background(), rec, options, plain, nil)
	manual := false
	for _, step := range ended.Steps {
		manual = manual || (step.Key == "dns" && step.State == rbStepManual)
	}
	if !manual {
		t.Fatalf("%+v", ended.Steps)
	}
}

func TestCutoverEngineReIPsAndRunsServicesAndCommand(t *testing.T) {
	raw, err := os.ReadFile("Migrate-VmGuest.ps1")
	if err != nil {
		t.Fatal(err)
	}
	code := string(raw)
	for _, want := range []string{"ConvertTo-NewAddressConfig", "$plan.reip", "Restart-Service -Name $service.Name -Force", "Invoke-CutoverCommand", "-NoNewWindow"} {
		if !strings.Contains(code, want) {
			t.Errorf("Migrate-VmGuest.ps1 lacks %s", want)
		}
	}
	dns, err := os.ReadFile("Update-CutoverDns.ps1")
	if err != nil {
		t.Fatal(err)
	}
	text := string(dns)
	for _, never := range []string{"Remove-DnsServerZone", "Remove-DnsServerResourceRecord -ZoneName $r.zone -Name $r.name -Force", "CredSSP", "EncodedCommand", "Bypass", "Start-Process", "New-Service", "Register-ScheduledTask", "Win32_Process"} {
		if strings.Contains(text, never) {
			t.Errorf("Update-CutoverDns.ps1 uses %s", never)
		}
	}
	for _, want := range []string{"Invoke-Command -ComputerName", "-RecordData", "[Console]::In.ReadLine()"} {
		if !strings.Contains(text, want) {
			t.Errorf("Update-CutoverDns.ps1 lacks %s", want)
		}
	}
}

// A Linux VM keeps its recorded address: its Windows-only actions are left
// out and nothing else of its own is lost.
func TestLinuxVMsDropOnlyTheWindowsOnlyCutoverActions(t *testing.T) {
	vm := cxVM{VMID: "vm-9", Name: "lin01", NIC: 1, Address: "10.0.20.15/24", Gateway: "10.0.20.1", DNSServers: []string{"10.0.0.10"}, HostName: "lin01.example.com", Services: []string{"nginx"}, Command: "echo hi", CommandMinutes: 3}
	if !cxDropWindowsOnly(&vm) {
		t.Fatal("a Linux VM with a new address and services must report what was left out")
	}
	if vm.Address != "" || vm.Gateway != "" || vm.DNSServers != nil || vm.Services != nil || vm.Command != "" || vm.NIC != 0 || vm.CommandMinutes != 0 {
		t.Fatalf("Windows-only actions were kept: %+v", vm)
	}
	if vm.VMID != "vm-9" || vm.HostName != "lin01.example.com" {
		t.Fatalf("the VM's own name and ID must stay: %+v", vm)
	}
	if cxDropWindowsOnly(&vm) {
		t.Fatal("nothing is left to drop the second time")
	}
	s := &cxSettings{DNS: cxDNSSettings{Enabled: true, Server: "dc01"}, PostScript: `C:\Scripts\after.cmd`}
	steps := cxStepsFor(s, vm, false)
	if len(steps) != 1 || steps[0].Key != cxStepPost {
		t.Fatalf("a Linux VM moves no DNS records but still runs the script after cutover: %+v", steps)
	}
}
