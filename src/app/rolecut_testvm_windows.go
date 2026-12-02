//go:build windows

package main

import (
	"context"
	"errors"
	"strings"
	"time"
)

// AfterTestStarted runs the SQL Server checks inside a plan VM's new test
// VM (rolecut_testvm.go). They only read; the test VM is isolated and runs
// on differencing disks.
func (h *cxPlanHooks) AfterTestStarted(plan mbPlan, vm mbVM, test mbTest) {
	h.a.startTestRoleChecks(plan, vm, test)
}

func (a *application) startTestRoleChecks(plan mbPlan, vm mbVM, test mbTest) {
	r, ok := a.roleVMFor(vm.Name)
	if !ok {
		return
	}
	runner, _ := a.mbRunner()
	if runner == nil {
		return
	}
	roles := rcTestRoles(r.roles)
	now := time.Now().UTC()
	status := rcStatus{VM: test.Name, TestOf: vm.Name, PlanID: plan.ID, VMID: vm.ID, HyperVID: test.VMID, Plan: plan.Name, Roles: roles, State: rcWaiting, Started: now,
		Message: "Checking that SQL Server comes up on the test VM " + test.Name + " before " + vm.Name + " is cut over."}
	if len(roles) == 0 {
		if rcHas(r.roles, rcRoleDC) {
			a.vmwareLogFor(vm.Name, "The domain controller is not checked on its isolated test VM: replication and dcdiag need the network.")
		}
		return
	}
	finish := func(state, message string) {
		status.State, status.Message, status.Finished = state, message, time.Now().UTC()
		a.roleChecks.Set(status)
		a.vmwareLogFor(vm.Name, "%s", message)
		a.noteTestCheck(status)
	}
	if test.VMID == "" {
		finish(rcFailed, "The test VM "+test.Name+"'s ID was not recorded, so SQL Server was not checked on it. Use Test VM console (it finds the test VM), then Run the checks on the test VM.")
		return
	}
	host, err := a.guestFixHostFor(test.Name, test.VMID, mbHANode(&plan))
	r.vm.Name, r.roles = test.Name, roles
	r.before = nil
	var target guestTarget
	if err == nil {
		target, err = a.guestAutoTarget(r.machine, test.VMID, host)
	}
	if err == nil && (target.User == "" || target.password == "") {
		finish(rcAccount, "SQL Server was not checked on the test VM "+test.Name+": the checks need an account that is an administrator in "+vm.Name+". Enter it here (a domain account signs in on the isolated test VM only if Windows has it cached; .\\Administrator always works), then Run the checks on the test VM.")
		return
	}
	if err != nil {
		var msg *userMsg
		if errors.As(err, &msg) {
			finish(rcFailed, "SQL Server was not checked on the test VM "+test.Name+": "+msg.Say+". "+msg.Do+".")
			return
		}
		finish(rcFailed, "SQL Server was not checked on the test VM "+test.Name+": "+strings.TrimSuffix(err.Error(), ".")+".")
		return
	}
	a.roleChecks.Set(status)
	a.noteTestCheck(status)
	a.vmwareLogFor(vm.Name, "Checking SQL Server on the test VM %s (read only).", test.Name)
	go a.runRoleChecks(r, target, status)
}

// noteTestCheck puts a test VM's check on its plan VM.
func (a *application) noteTestCheck(status rcStatus) {
	if status.TestOf == "" {
		return
	}
	if runner, _ := a.mbRunner(); runner != nil {
		runner.SetTestCheck(status.PlanID, status.VMID, rcTestCheckFrom(&status))
	}
}

// runTestRoleChecksAgain is Run the checks on the test VM.
func (a *application) runTestRoleChecksAgain(planID, vmID string) error {
	runner, loadErr := a.mbRunner()
	if runner == nil {
		return &userMsg{Say: loadErr}
	}
	plan, vm, test, err := runner.TestOfVM(planID, vmID)
	if err != nil {
		return err
	}
	if a.roleChecks.Busy(test.Name) {
		return &userMsg{Say: "SQL Server is being checked on " + test.Name + " now", Do: "Wait for the checks to finish"}
	}
	if test.VMID == "" {
		_, _, _ = runner.FindTest(context.Background(), planID, vmID)
		plan, vm, test, err = runner.TestOfVM(planID, vmID)
		if err != nil {
			return err
		}
	}
	a.startTestRoleChecks(plan, vm, test)
	return nil
}
