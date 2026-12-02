package main

// After a migration plan VM with a SQL Server or domain controller role is
// rolled back, its old server is checked again once it answers (read only,
// the same SQL Server and DC check as before a cutover), so the operator sees
// whether the old server came back healthy (owner's SQL Server and domain
// controller spec, section 7). It changes nothing anywhere.

import (
	"context"
	"fmt"
	"strings"
	"time"
)

const (
	// mbSourceCheckTries and mbSourceCheckEvery: the old server is tried
	// every minute for 20 minutes while it starts.
	mbSourceCheckTries = 20
	mbSourceCheckEvery = time.Minute
)

// mbSourceCheckTarget checks a plan VM's old server after a rollback,
// whatever power state its server was last read with.
type mbSourceCheckTarget interface {
	CheckSourceAfterRollback(ctx context.Context, plan *mbPlan, vm *mbVM, roles []string, log func(string)) (*vmPreflight, error)
}

// rcJudgeSource is rcJudgeGate's result worded for a rollback.
func rcJudgeSource(roles []string, checked *vmPreflight, err error, now time.Time) rcGate {
	if err != nil || checked == nil || checked.Error != "" {
		why := "it gave no result"
		if err != nil {
			why = err.Error()
		} else if checked != nil && checked.Error != "" {
			why = preflightErrorSummary(checked.Computer, checked.Via, checked.Error)
		}
		gate := rcGate{CheckedAt: now.UTC()}
		if checked != nil {
			gate.Computer = checked.Computer
		}
		gate.Blocks = []string{"The old server could not be checked after the rollback: " + strings.TrimSuffix(why, ".") + ". Make sure it is running and answers PowerShell remoting, then check again."}
		return gate
	}
	return rcJudgeGate(roles, checked, nil, now)
}

// CheckSourceAfterRollback checks the old server of the plan VM whose new
// VM newID was rolled back, trying while it starts. wait sleeps between
// tries and returns false to stop. It returns at once for a VM without a
// role.
func (r *mbRunner) CheckSourceAfterRollback(planName, newID string, wait func(time.Duration) bool) {
	target, ok := r.target.(mbSourceCheckTarget)
	if !ok {
		return
	}
	r.mu.Lock()
	var plan *mbPlan
	var vm *mbVM
	for _, p := range r.plans {
		if !strings.EqualFold(p.Name, planName) {
			continue
		}
		for _, v := range p.VMs {
			if newID != "" && strings.EqualFold(v.HyperVID, newID) && v.RolledBack != nil {
				plan, vm = p, v
			}
		}
	}
	if vm == nil {
		r.mu.Unlock()
		return
	}
	planCopy, vmCopy := *plan, *vm
	name := vm.Name
	r.mu.Unlock()
	roles := r.rolesOf(&planCopy, &vmCopy)
	if len(roles) == 0 {
		return
	}
	r.mu.Lock()
	if vm.RolledBack != nil {
		vm.RolledBack.SourceCheck = &rcGate{CheckedAt: r.now().UTC(), Running: true}
		_ = r.saveLocked()
	}
	r.mu.Unlock()
	r.logFor(name, "Checking the old server after the rollback (read only): "+rcRoleNames(roles)+".")
	var gate rcGate
	for try := 1; ; try++ {
		checked, err := target.CheckSourceAfterRollback(context.Background(), &planCopy, &vmCopy, roles, func(s string) { r.logFor(name, s) })
		gate = rcJudgeSource(roles, checked, err, r.now())
		unreachable := err != nil || checked == nil || checked.Error != ""
		if !unreachable || try >= mbSourceCheckTries || wait == nil || !wait(mbSourceCheckEvery) {
			break
		}
	}
	switch {
	case !gate.Passed():
		r.logFor(name, fmt.Sprintf("After the rollback the old server did not pass %s: %s", vmPlural(len(gate.Blocks), "check", "checks"), strings.Join(gate.Blocks, " ")))
	case len(gate.Notes) > 0:
		r.logFor(name, fmt.Sprintf("After the rollback the old server passed its checks, with %s to look at.", vmPlural(len(gate.Notes), "item", "items")))
	default:
		r.logFor(name, "After the rollback the old server passed its checks.")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.plans {
		if p.ID != planCopy.ID {
			continue
		}
		for _, v := range p.VMs {
			if v.ID == vmCopy.ID && v.RolledBack != nil {
				v.RolledBack.SourceCheck = &gate
				_ = r.saveLocked()
			}
		}
	}
}

// CheckSourceNow checks a rolled-back plan VM's old server again, once, in
// the background.
func (r *mbRunner) CheckSourceNow(id, vmID string) error {
	r.mu.Lock()
	plan, err := r.planLocked(id)
	if err != nil {
		r.mu.Unlock()
		return err
	}
	vm := mbFindVM(plan, vmID)
	if vm == nil || vm.RolledBack == nil {
		r.mu.Unlock()
		return fmt.Errorf("that VM is not rolled back")
	}
	if vm.RolledBack.SourceCheck != nil && vm.RolledBack.SourceCheck.Running {
		r.mu.Unlock()
		return fmt.Errorf("%s's old server is being checked now", vm.Name)
	}
	name, newID := plan.Name, vm.HyperVID
	r.mu.Unlock()
	go r.CheckSourceAfterRollback(name, newID, nil)
	return nil
}
