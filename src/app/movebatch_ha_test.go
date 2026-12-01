package main

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// mbHAFakeTarget answers the cluster step like a cluster would.
type mbHAFakeTarget struct {
	*mbFakeTarget
	mu      sync.Mutex
	calls   []string
	present map[string]bool
	addErr  string
	reach   error
}

func (f *mbHAFakeTarget) ClusterRole(ctx context.Context, plan *mbPlan, vm *mbVM, add bool, log func(string)) (mbHA, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	kind := "check"
	if add {
		kind = "add"
	}
	f.calls = append(f.calls, kind+":"+vm.Name)
	if f.reach != nil {
		return mbHA{}, f.reach
	}
	reply := mbHAReply{Cluster: "CL01", Present: f.present[vm.Name]}
	if !reply.Present && add {
		if f.addErr != "" {
			reply.Error, reply.Step = f.addErr, "add"
		} else {
			f.present[vm.Name] = true
			reply.Present, reply.Added, reply.Group, reply.Owner, reply.State = true, true, vm.Name, "HV02", "Online"
		}
	}
	return mbHAFromReply(reply, add, "HV02", time.Now()), nil
}

func mbWaitHA(t *testing.T, runner *mbRunner, plan, vmID string) *mbHA {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		runner.mu.Lock()
		p, _ := runner.planLocked(plan)
		vm := mbFindVM(p, vmID)
		var ha *mbHA
		if vm.HA != nil && vm.HA.State != mbHARunning {
			copy := *vm.HA
			ha = &copy
		}
		runner.mu.Unlock()
		if ha != nil {
			return ha
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the cluster step did not finish")
	return nil
}

// A highly available plan adds the new VM to the cluster right after the
// cutover, whatever the fix-up does, and keeps the result on the VM.
func TestPlanCutoverMakesTheNewVMHighlyAvailable(t *testing.T) {
	fake := &mbFakeTarget{}
	target := &mbHAFakeTarget{mbFakeTarget: fake, present: map[string]bool{}}
	runner, now := mbTestRunner(t, fake)
	runner.target = target
	plan, err := runner.Create("HA", "vc.example.com", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2, Cluster: true}, mbVMs("app01"))
	if err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	if err := runner.ScheduleCutover(plan.ID, []string{"vm-app01"}, *now); err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	ha := mbWaitHA(t, runner, plan.ID, "vm-app01")
	if ha.State != mbHAAdded || !ha.AddedNow || ha.Cluster != "CL01" || ha.Owner != "HV02" {
		t.Fatalf("ha = %+v", ha)
	}
	if strings.Join(target.calls, ",") != "add:app01" {
		t.Fatalf("calls %v", target.calls)
	}
	// Check again only reads.
	if err := runner.BeginHA(plan.ID, "vm-app01", false); err != nil {
		t.Fatal(err)
	}
	if ha := mbWaitHA(t, runner, plan.ID, "vm-app01"); ha.State != mbHAAdded || ha.AddedNow {
		t.Fatalf("check again = %+v", ha)
	}
}

// A failure is kept with its explanation and Windows' words, and Make
// highly available tries again.
func TestPlanClusterRoleFailureIsShownAndCanBeRetried(t *testing.T) {
	fake := &mbFakeTarget{}
	target := &mbHAFakeTarget{mbFakeTarget: fake, present: map[string]bool{}, addErr: "Access is denied."}
	runner, now := mbTestRunner(t, fake)
	runner.target = target
	plan, _ := runner.Create("HA", "vc.example.com", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2, Cluster: true}, mbVMs("app01"))
	runner.Sweep()
	_ = runner.ScheduleCutover(plan.ID, []string{"vm-app01"}, *now)
	runner.Sweep()
	ha := mbWaitHA(t, runner, plan.ID, "vm-app01")
	if ha.State != mbHAFailed || !strings.Contains(ha.Message, "refused by the cluster") || !strings.Contains(ha.Detail, "Access is denied.") {
		t.Fatalf("ha = %+v", ha)
	}
	target.mu.Lock()
	target.addErr = ""
	target.mu.Unlock()
	if err := runner.BeginHA(plan.ID, "vm-app01", true); err != nil {
		t.Fatal(err)
	}
	if ha := mbWaitHA(t, runner, plan.ID, "vm-app01"); ha.State != mbHAAdded {
		t.Fatalf("retry = %+v", ha)
	}
}

// VMs cut over before this version (no HA recorded) are due for a quiet
// check; a host not reachable yet leaves them unchecked, never failed.
func TestPlanClusterRoleOfEarlierCutoversIsCheckedQuietly(t *testing.T) {
	fake := &mbFakeTarget{}
	target := &mbHAFakeTarget{mbFakeTarget: fake, present: map[string]bool{}, reach: errors.New("the connection to the Hyper-V host is gone")}
	runner, now := mbTestRunner(t, fake)
	runner.target = target
	plan, _ := runner.Create("HA", "vc.example.com", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2, Cluster: true}, mbVMs("app01", "app02"))
	runner.mu.Lock()
	p, _ := runner.planLocked(plan.ID)
	p.VMs[0].State, p.VMs[0].HyperVID = mbDone, "11111111-2222-3333-4444-555555555555"
	runner.mu.Unlock()
	due := runner.HADue()
	if len(due) != 1 || due[0].Name != "app01" {
		t.Fatalf("due %v", due)
	}
	if err := runner.BeginHA(plan.ID, "vm-app02", true); err == nil {
		t.Fatal("a VM not cut over was accepted")
	}
	_ = runner.BeginHA(plan.ID, "vm-app01", false)
	deadline := time.Now().Add(5 * time.Second)
	for {
		runner.mu.Lock()
		state := p.VMs[0].HA
		runner.mu.Unlock()
		if state == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("still %+v", state)
		}
		time.Sleep(10 * time.Millisecond)
	}
	target.mu.Lock()
	target.reach = nil
	target.mu.Unlock()
	_ = runner.BeginHA(plan.ID, "vm-app01", false)
	if ha := mbWaitHA(t, runner, plan.ID, "vm-app01"); ha.State != mbHAMissing {
		t.Fatalf("check = %+v", ha)
	}
	// Plans that are not highly available never ask.
	plain, _ := runner.Create("Plain", "vc.example.com", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2}, mbVMs("app03"))
	runner.mu.Lock()
	q, _ := runner.planLocked(plain.ID)
	q.VMs[0].State, q.VMs[0].HyperVID = mbDone, "x"
	runner.mu.Unlock()
	for _, d := range runner.HADue() {
		if d.Name == "app03" {
			t.Fatal("a plan that is not highly available was checked")
		}
	}
}

func TestClusterRoleScriptQuotesValuesAndOnlyAddsTheRole(t *testing.T) {
	script := mbHAScript("o'brien", "AAAA-1", true, "HV02", "Write-Output (%s)")
	for _, want := range []string{"$haName = 'o''brien'", "$haId = 'aaaa-1'", "$haCluster = 'HV02'", "Add-ClusterVirtualMachineRole @haArgs -VirtualMachine $haName", "Write-Output ('SIMM-HA '"} {
		if !strings.Contains(script, want) {
			t.Fatalf("script lacks %q:\n%s", want, script)
		}
	}
	if !strings.Contains(script, "Get-Cluster -Name $haCluster") || strings.Contains(script, "Get-Cluster @haArgs") {
		t.Fatal("Get-Cluster must take the node as -Name: it has no -Cluster, and Windows Server 2025 bound it to ClusterSet")
	}
	for _, banned := range []string{"Remove-", "Stop-VM", "Move-", "Set-Cluster", "Start-VM", "-Force"} {
		if strings.Contains(script, banned) {
			t.Fatalf("script contains %q", banned)
		}
	}
	if strings.Contains(mbHAScript("a", "b", false, "", "x(%s)"), "Add-ClusterVirtualMachineRole @haArgs") && !strings.Contains(mbHAScript("a", "b", false, "", "x(%s)"), "$haAdd = $false") {
		t.Fatal("a check-only script would add the role")
	}
	reply, err := mbHAParse([]string{"noise", `SIMM-HA {"present":true,"group":"app01","owner":"HV01","cluster":"CL01","state":"Online"}`})
	if err != nil || !reply.Present || reply.Owner != "HV01" {
		t.Fatalf("%+v %v", reply, err)
	}
	if _, err := mbHAParse([]string{"nothing"}); err == nil {
		t.Fatal("no answer was accepted")
	}
	if !strings.Contains(mbHAExplain("module", "The specified module 'FailoverClusters' was not loaded", "HV02"), "RSAT-Clustering-PowerShell") {
		t.Fatal("missing module not explained")
	}
	if !strings.Contains(mbHAExplain("add", "The VM is not located on clustered storage", "HV02"), "Cluster Shared Volume") {
		t.Fatal("storage not explained")
	}
	merged := mbHAMerge(mbHA{State: mbHAFailed, Detail: "HV02: denied"}, mbHA{State: mbHAFailed, Detail: "ADMIN: denied too"})
	if !strings.Contains(merged.Detail, "HV02: denied") || !strings.Contains(merged.Detail, "ADMIN: denied too") {
		t.Fatalf("detail %q", merged.Detail)
	}
}

// A role read while the cluster showed it Offline (the VM still off, or
// started outside the cluster, DESK2107VM1 2026-12-01) is read again, so the
// row never keeps an old Offline; an Online role is left alone.
func TestPlanClusterRoleReadOfflineIsReadAgain(t *testing.T) {
	fake := &mbFakeTarget{}
	runner, now := mbTestRunner(t, fake)
	runner.target = &mbHAFakeTarget{mbFakeTarget: fake, present: map[string]bool{}}
	plan, _ := runner.Create("HA", "vc.example.com", mbSettings{StartAt: *now, SyncMinutes: 30, Concurrency: 2, Cluster: true}, mbVMs("app01", "app02"))
	runner.mu.Lock()
	p, _ := runner.planLocked(plan.ID)
	at := now.Add(-5 * time.Minute)
	for i, status := range []string{"Offline", "Online"} {
		p.VMs[i].State, p.VMs[i].HyperVID = mbDone, "11111111-2222-3333-4444-55555555555"+string(rune('0'+i))
		p.VMs[i].HA = &mbHA{State: mbHAAdded, Status: status, At: at, Cluster: "CL01", Owner: "HV01"}
	}
	runner.mu.Unlock()
	due := runner.HADue()
	if len(due) != 1 || due[0].Name != "app01" {
		t.Fatalf("due %v", due)
	}
	runner.mu.Lock()
	p.VMs[0].HA.At = *now
	runner.mu.Unlock()
	if due := runner.HADue(); len(due) != 0 {
		t.Fatalf("read again at once: %v", due)
	}
}
