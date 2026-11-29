package main

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A test failover holds the copies: a round meets the hold, the job waits
// without failing or alerting, and after the hold is released the next round
// catches up. Every copy records the round it came from.
func TestReplicationWaitsWhileTheCopiesAreHeldForATestFailover(t *testing.T) {
	agent, platform, clock, receiver, folder := replTestSetup(t)
	view, err := agent.SaveJob(replTestSpec(receiver))
	if err != nil {
		t.Fatal(err)
	}
	id := view.Spec.ID
	agent.Tick()
	view = replWaitIdle(t, agent, id)
	copies, err := replListCopies(folder, receiver.Busy, nil)
	if err != nil || len(copies) != 2 {
		t.Fatalf("copies %+v %v", copies, err)
	}
	if err := replCheckCopies(copies); err != nil {
		t.Fatal(err)
	}
	if copies[0].Job != id || !copies[0].RecoveryPoint.Equal(view.Status.RecoveryPoint) {
		t.Fatalf("the copy does not name its round: %+v", copies[0])
	}
	names := []string{"APP01-disk0.vhdx", "APP01-disk1.vhdx"}
	if err := receiver.Hold(names, "test failover APP01-TEST"); err != nil {
		t.Fatal(err)
	}
	platform.disks["0"][3<<20] ^= 0xff
	for i := 0; i < 4; i++ {
		clock.Add(16 * time.Minute)
		agent.Tick()
		view = replWaitIdle(t, agent, id)
	}
	if view.Status.State != replStateHeld || view.Status.Failures != 0 || view.Status.Rounds != 1 {
		t.Fatalf("held: %+v", view.Status)
	}
	for _, alert := range agent.Alerts() {
		if !alert.Cleared {
			t.Fatalf("a held job raised an alert: %+v", alert)
		}
	}
	if !strings.Contains(view.Status.LastError, "test failover APP01-TEST") {
		t.Fatal("the hold reason is not shown")
	}
	receiver.Release(names)
	clock.Add(3 * time.Minute)
	agent.Tick()
	view = replWaitIdle(t, agent, id)
	if view.Status.State != replStateIdle || view.Status.Rounds != 2 || view.Status.Disks[0].Changed != 1 {
		t.Fatalf("after the test: %+v", view.Status)
	}
	if !bytes.Equal(vmReadVHDX(t, filepath.Join(folder, "APP01-disk0.vhdx")), platform.disks["0"]) {
		t.Fatal("the copy did not catch up after the test")
	}
}

func TestFailoverRefusesMixedUnfinishedOrBusyCopies(t *testing.T) {
	good := replCopyInfo{Name: "a.vhdx", Complete: true, Round: "j@2026-11-25T12:00:00Z"}
	for _, c := range []struct {
		other replCopyInfo
		want  string
	}{
		{replCopyInfo{Name: "b.vhdx", Complete: true, Round: "j@2026-11-25T12:05:00Z"}, "different replication rounds"},
		{replCopyInfo{Name: "b.vhdx", Complete: false, Round: good.Round}, "not a finished copy"},
		{replCopyInfo{Name: "b.vhdx", Complete: true, Round: good.Round, Busy: true}, "being received"},
		{replCopyInfo{Name: "b.vhdx", Complete: true, Round: good.Round, Held: "test failover X"}, "already in use"},
	} {
		if err := replCheckCopies([]replCopyInfo{good, c.other}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: %v", c.other, err)
		}
	}
	if err := replCheckCopies([]replCopyInfo{good, {Name: "b.vhdx", Complete: true, Round: good.Round}}); err != nil {
		t.Fatal(err)
	}
}

func TestFailoverPlansTestDisksAndRemovesOnlyThem(t *testing.T) {
	folder, tests := `D:\Received`, `D:\Received\Test failovers`
	request := replFailoverRequest{Mode: "test", Name: "APP01-TEST", Copies: []string{"APP01-disk0.vhdx", "APP01 o'disk1.vhdx"}, Generation: 2, CPUs: 4, MemoryMB: 8191, SecureBoot: "linux", Start: true}
	plan, children, err := replFailoverPlan(request, folder, tests)
	if err != nil {
		t.Fatal(err)
	}
	if len(children) != 2 || plan.Disks[0] != children[0] || plan.MemoryBytes != 8192<<20 || plan.SecureBootTemplate != "MicrosoftUEFICertificateAuthority" {
		t.Fatalf("plan %+v %v", plan, children)
	}
	if plan.Adapters[0].Switch != "" {
		t.Fatal("a test VM without a chosen switch must stay disconnected")
	}
	script := replFailoverScript(plan, folder, request.Copies, children)
	for _, want := range []string{"-Differencing", "-ParentPath " + vmPSQuote(filepath.Join(folder, "APP01 o'disk1.vhdx")), "already exists", "Test failover from replicated copies", "Start-VM"} {
		if !strings.Contains(script, want) {
			t.Errorf("the script lacks %q:\n%s", want, script)
		}
	}
	if strings.Index(script, "New-VHD") > strings.Index(script, "New-VM") {
		t.Fatal("the test disks must exist before the VM")
	}
	end := replFailoverEndScript(replFailover{Name: "APP01-TEST", VMID: "6f1d4c3a-0000-4000-8000-000000000001", Copies: request.Copies, Children: children}, folder)
	for _, want := range []string{"Get-VM -Id", "-ne 'APP01-TEST'", "'Differencing'", "Stop-VM -VM $vm -TurnOff"} {
		if !strings.Contains(end, want) {
			t.Errorf("the end script lacks %q:\n%s", want, end)
		}
	}
	for _, line := range strings.Split(end, "\n") {
		if strings.Contains(line, "Remove-Item") && strings.Contains(line, "Received\\APP01") && !strings.Contains(line, "Test failovers") {
			t.Fatalf("the end script removes a copy: %s", line)
		}
	}
	clustered := request
	clustered.Cluster = true
	if plan, _, _ := replFailoverPlan(clustered, folder, tests); plan.ClusterRole || strings.Contains(plan.Script(), "Add-ClusterVirtualMachineRole") {
		t.Fatal("a test VM must never join the cluster")
	}
	production := request
	production.Mode = "production"
	plan, children, err = replFailoverPlan(production, folder, tests)
	if err != nil || len(children) != 0 || plan.Disks[0] != filepath.Join(folder, "APP01-disk0.vhdx") || plan.ClusterRole {
		t.Fatalf("production %+v %v", plan, err)
	}
	production.Adapters = 3
	if plan, _, _ := replFailoverPlan(production, folder, tests); len(plan.Adapters) != 3 || plan.Adapters[2].Label != "Network Adapter 3" {
		t.Fatalf("adapters %+v", plan.Adapters)
	}
	// Each adapter can have its own switch and VLAN.
	production.Networks = []replAdapterNetwork{{Switch: "LAN", VLAN: 20}, {Switch: "Backup", VLAN: 0}, {Switch: "", VLAN: 30}}
	plan, _, err = replFailoverPlan(production, folder, tests)
	if err != nil || plan.Adapters[0].Switch != "LAN" || plan.Adapters[0].VLAN != 20 || plan.Adapters[1].Switch != "Backup" || plan.Adapters[2].Switch != "" || plan.Adapters[2].VLAN != 30 {
		t.Fatalf("per-adapter networks %+v %v", plan.Adapters, err)
	}
	if got := replTestSwitches(production); strings.Join(got, ",") != "LAN,Backup" {
		t.Fatalf("switches %v", got)
	}
	production.Networks = production.Networks[:2]
	if _, _, err := replFailoverPlan(production, folder, tests); err == nil {
		t.Fatal("two networks for three adapters were accepted")
	}
	production.Networks = []replAdapterNetwork{{Switch: "LAN", VLAN: 5000}, {}, {}}
	if _, _, err := replFailoverPlan(production, folder, tests); err == nil {
		t.Fatal("VLAN 5000 was accepted")
	}
	production.Networks = nil
	test := request
	test.Networks = []replAdapterNetwork{{Switch: ""}, {Switch: "LAN"}}
	test.Adapters = 2
	if replTestNetworkRiskOn(test, "LAN", "External") == nil {
		t.Fatal("a test VM's second adapter on an external switch was not refused")
	}
	production.Adapters = 9
	if _, _, err := replFailoverPlan(production, folder, tests); err == nil {
		t.Fatal("nine adapters were accepted")
	}
	production.Adapters = 0
	production.Cluster = true
	if plan, _, _ := replFailoverPlan(production, folder, tests); !plan.ClusterRole || !strings.Contains(replFailoverScript(plan, folder, production.Copies, nil), "Add-ClusterVirtualMachineRole") {
		t.Fatal("a production VM asked to be highly available is not added to the cluster")
	}
	for _, bad := range []replFailoverRequest{
		{Mode: "test", Name: "", Copies: request.Copies, Generation: 2, CPUs: 2, MemoryMB: 2048},
		{Mode: "test", Name: "X", Copies: []string{`..\x.vhdx`}, Generation: 2, CPUs: 2, MemoryMB: 2048},
		{Mode: "test", Name: "X", Copies: []string{"a.vhdx", "A.vhdx"}, Generation: 2, CPUs: 2, MemoryMB: 2048},
		{Mode: "live", Name: "X", Copies: request.Copies, Generation: 2, CPUs: 2, MemoryMB: 2048},
		{Mode: "test", Name: "X';Remove-VM", Copies: request.Copies, Generation: 2, CPUs: 2, MemoryMB: 2048},
	} {
		if _, _, err := replFailoverPlan(bad, folder, tests); err == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestFailoverDetectsUEFICopies(t *testing.T) {
	folder := t.TempDir()
	for name, gpt := range map[string]bool{"bios.vhdx": false, "uefi.vhdx": true} {
		disk, err := createVHDX(filepath.Join(folder, name), 64<<20)
		if err != nil {
			t.Fatal(err)
		}
		sector := make([]byte, 512)
		if gpt {
			copy(sector, "EFI PART")
		}
		if _, err := disk.WriteAt(sector, 512); err != nil {
			t.Fatal(err)
		}
		disk.Close()
		if err := saveVMCopyState(&vmCopyState{Version: 1, Target: filepath.Join(folder, name), Size: 64 << 20, ChunkSize: 4 << 20, Hashes: make([]string, 16), Complete: true}); err != nil {
			t.Fatal(err)
		}
	}
	copies, err := replListCopies(folder, nil, nil)
	if err != nil || len(copies) != 2 || copies[0].Generation != 1 || copies[1].Generation != 2 {
		t.Fatalf("%+v %v", copies, err)
	}
}

// A failback job compares the receiver's disks with the source in its first
// round.
func TestFailbackJobRescansTheReceiverFirst(t *testing.T) {
	agent, _, _, receiver, _ := replTestSetup(t)
	spec := replTestSpec(receiver)
	spec.RescanFirst = true
	view, err := agent.SaveJob(spec)
	if err != nil {
		t.Fatal(err)
	}
	if !view.Status.RescanNext {
		t.Fatal("a failback job must rescan the receiver in its first round")
	}
	agent.Tick()
	view = replWaitIdle(t, agent, view.Spec.ID)
	if view.Status.State != replStateIdle || view.Status.RescanNext {
		t.Fatalf("after the first round: %+v", view.Status)
	}
}

// A test failover on a platform clones the receiver VM, so the job must
// pause with the receiver's disks at one whole recovery point: never in the
// middle of a round.
func TestReplicationPausesAtAWholeRecoveryPoint(t *testing.T) {
	agent, platform, clock, receiver, _ := replTestSetup(t)
	view, err := agent.SaveJob(replTestSpec(receiver))
	if err != nil {
		t.Fatal(err)
	}
	id := view.Spec.ID
	agent.Tick()
	view = replWaitIdle(t, agent, id)
	if !view.Status.Consistent || view.Status.Rounds != 1 {
		t.Fatalf("after a round: %+v", view.Status)
	}
	// Idle and consistent: pauses at once.
	if err := agent.Action(id, "pause-consistent"); err != nil {
		t.Fatal(err)
	}
	view = replWaitIdle(t, agent, id)
	if view.Status.State != replStatePaused || !view.Status.Consistent || view.Status.PauseAfterRound {
		t.Fatalf("idle pause: %+v", view.Status)
	}
	if err := agent.Action(id, "resume"); err != nil {
		t.Fatal(err)
	}
	// While a round runs: the round finishes, then the job pauses.
	platform.gate = make(chan struct{})
	platform.disks["0"][5<<20] ^= 0xff
	clock.Add(6 * time.Minute)
	agent.Tick()
	agent.mu.Lock()
	running, consistent := agent.jobs[id].running, agent.jobs[id].status.Consistent
	agent.mu.Unlock()
	if !running || consistent {
		t.Fatalf("a running round must not count as consistent (running %v, consistent %v)", running, consistent)
	}
	if err := agent.Action(id, "pause-consistent"); err != nil {
		t.Fatal(err)
	}
	close(platform.gate)
	view = replWaitIdle(t, agent, id)
	if view.Status.State != replStatePaused || !view.Status.Consistent || view.Status.Rounds != 2 || view.Status.Disks[0].Changed != 1 {
		t.Fatalf("pause after round: %+v", view.Status)
	}
	clock.Add(30 * time.Minute)
	agent.Tick()
	view = replWaitIdle(t, agent, id)
	if view.Status.Rounds != 2 {
		t.Fatal("a paused job ran a round")
	}
	// A failed round leaves the disks inconsistent: the pause waits for a
	// round that finishes.
	if err := agent.Action(id, "resume"); err != nil {
		t.Fatal(err)
	}
	platform.gate = nil
	platform.openFail = errors.New("VSS is busy")
	clock.Add(6 * time.Minute)
	agent.Tick()
	view = replWaitIdle(t, agent, id)
	if view.Status.Consistent {
		t.Fatal("a failed round counted as consistent")
	}
	if err := agent.Action(id, "pause-consistent"); err != nil {
		t.Fatal(err)
	}
	view = replWaitIdle(t, agent, id)
	if view.Status.State == replStatePaused || !view.Status.PauseAfterRound {
		t.Fatalf("paused on an inconsistent copy: %+v", view.Status)
	}
	platform.openFail = nil
	agent.Tick()
	view = replWaitIdle(t, agent, id)
	if view.Status.State != replStatePaused || !view.Status.Consistent || view.Status.Rounds != 3 {
		t.Fatalf("pause after the retried round: %+v", view.Status)
	}
}
