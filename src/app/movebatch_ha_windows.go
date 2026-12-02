//go:build windows

package main

// The Windows side of making a plan's new VMs highly available
// (movebatch_ha.go). A local plan runs the cluster script here (this
// computer is the Hyper-V host); a plan run from an admin computer runs it
// on the node through PowerShell remoting and, when that fails, again here
// with this computer's own Windows account against the cluster, because a
// remoting session cannot pass the sign-in on to the other nodes and CredSSP
// is never used.

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
)

// mbHANode is where a plan's new VMs live: the plan's node, else its host.
func mbHANode(plan *mbPlan) string {
	if plan.Settings.Node != "" {
		return plan.Settings.Node
	}
	return plan.Settings.RemoteHost
}

func (t *mbHostTarget) ClusterRole(ctx context.Context, plan *mbPlan, vm *mbVM, add bool, log func(string)) (mbHA, error) {
	if vm.HyperVID == "" {
		return mbHA{}, errors.New("the new VM's ID was not recorded")
	}
	if !mbRemote(plan) {
		out, err := vmRunPowerShell(mbHAScript(vm.Name, vm.HyperVID, add, "", "[Console]::Out.WriteLine(%s)"))
		reply, perr := mbHAParse(strings.Split(out, "\n"))
		if perr != nil {
			if err != nil {
				return mbHA{}, err
			}
			return mbHA{}, perr
		}
		return mbHAFromReply(reply, add, t.a.computerName, time.Now()), nil
	}
	hv, err := t.remoteHV(plan)
	if err != nil {
		return mbHA{}, err
	}
	node, err := t.planVMNodeNow(ctx, plan, vm, vm.HyperVID, "", log)
	if err != nil {
		return mbHA{State: mbHAFailed, At: time.Now().UTC(), Message: err.Error(), Detail: err.Error()}, nil
	}
	var created struct {
		Lines []string `json:"lines"`
	}
	first := mbHA{}
	if err = t.a.runHVRemote(ctx, node, hv.user, hv.password, "Create", mbHAScript(vm.Name, vm.HyperVID, add, "", "Write-Output (%s)"), &created); err == nil {
		var reply mbHAReply
		if reply, err = mbHAParse(created.Lines); err == nil {
			first = mbHAFromReply(reply, add, node, time.Now())
			if first.State != mbHAFailed {
				return first, nil
			}
		}
	}
	if err != nil {
		first = mbHA{State: mbHAFailed, At: time.Now().UTC(), Message: err.Error(), Detail: node + ": " + err.Error()}
	}
	if ctx.Err() != nil {
		return first, nil
	}
	// Try again from this computer with its own sign-in, against the
	// cluster the node belongs to.
	log("Adding the role on " + node + " did not work (" + first.Message + "); trying from this computer with your Windows account.")
	out, runErr := vmRunPowerShell(mbHAScript(vm.Name, vm.HyperVID, add, node, "[Console]::Out.WriteLine(%s)"))
	reply, perr := mbHAParse(strings.Split(out, "\n"))
	if perr != nil {
		text := perr.Error()
		if runErr != nil {
			text = runErr.Error()
		}
		second := mbHA{State: mbHAFailed, At: time.Now().UTC(), Message: first.Message, Detail: t.a.computerName + ": " + text}
		return mbHAMerge(first, second), nil
	}
	return mbHAMerge(first, mbHAFromReply(reply, add, t.a.computerName, time.Now())), nil
}

var mbHAChecking sync.Mutex

// recheckPlanHA checks, without changing anything, the cluster role of
// cut-over VMs of highly available plans that were never checked (cut over
// by an older version) and VMs whose check was left running.
func (a *application) recheckPlanHA() {
	runner, _ := a.mbRunner()
	if runner == nil || !mbHAChecking.TryLock() {
		return
	}
	defer mbHAChecking.Unlock()
	for _, due := range runner.HADue() {
		if a.planHATried(due) {
			continue
		}
		_ = runner.BeginHA(due.Plan, due.VMID, false)
	}
}

var mbHATries = struct {
	sync.Mutex
	at map[string]time.Time
}{at: map[string]time.Time{}}

// planHATried spaces out quiet checks of one VM (a host not connected yet
// answers nothing), ten minutes apart.
func (a *application) planHATried(due mbHADue) bool {
	mbHATries.Lock()
	defer mbHATries.Unlock()
	key := due.Plan + "|" + due.VMID
	if at, ok := mbHATries.at[key]; ok && time.Since(at) < 10*time.Minute {
		return true
	}
	mbHATries.at[key] = time.Now()
	return false
}
