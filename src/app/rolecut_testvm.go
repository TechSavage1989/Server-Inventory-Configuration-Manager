package main

// SQL Server checks on the test VM (owner, 2026-12-02: "make sure that
// issues with sql like before can be sniffed and snuffed out before it needs
// to be in production"). When a migration plan's test VM of a SQL Server
// starts, the same read-only role checks that run after the cutover run
// inside the test VM through PowerShell Direct (it runs on differencing
// disks of the copies and is isolated, so nothing reaches production). The
// cutover of a SQL Server does not start until such a check passed in the
// last rcTestFreshFor, unless the operator cuts over without the checks or
// the plan does not check SQL Servers before the cutover. A domain
// controller is not checked on its isolated test VM: replication and
// dcdiag need the network.

import (
	"fmt"
	"strings"
	"time"
)

// rcTestFreshFor is how long a passed test check lets the cutover start.
const rcTestFreshFor = 7 * 24 * time.Hour

// rcTestCheck is the result of the role checks on a plan VM's test VM.
type rcTestCheck struct {
	TestVM   string    `json:"testVm"`
	State    string    `json:"state"` // rcStatus states, or rcSkipped
	Message  string    `json:"message"`
	Started  time.Time `json:"started"`
	Finished time.Time `json:"finished,omitempty"`
}

// Passed says whether the checks on the test VM passed (items to look at
// count as passed).
func (c *rcTestCheck) Passed() bool {
	return c != nil && (c.State == rcPassed || c.State == rcWarning)
}

// rcTestRoles is the roles checked on a test VM: SQL Server only.
func rcTestRoles(roles []string) []string {
	if rcHas(roles, rcRoleSQL) {
		return []string{rcRoleSQL}
	}
	return nil
}

// rcTestCheckFrom is the plan VM's summary of a finished or running role
// check of its test VM.
func rcTestCheckFrom(s *rcStatus) *rcTestCheck {
	if s == nil {
		return nil
	}
	return &rcTestCheck{TestVM: s.VM, State: s.State, Message: s.Message, Started: s.Started, Finished: s.Finished}
}

// rcTestGateBlock is why a SQL Server's cutover must wait for a test
// ("" when it may start): no passed test check in the last rcTestFreshFor.
// A VM copied only at its cutover cannot be tested first.
func rcTestGateBlock(vm *mbVM, roles []string, now time.Time) string {
	if vm == nil || !rcHas(roles, rcRoleSQL) || vm.Method == mbMethodOffline {
		return ""
	}
	c := vm.TestCheck
	const end = " Use Test, let its SQL Server checks pass, then End test, or cut over without the checks."
	switch {
	case c == nil:
		return "SQL Server has not been checked on a test VM of " + vm.Name + " yet, so its cutover waits." + end
	case c.State == rcWaiting || c.State == rcRunning:
		return "The SQL Server checks on the test VM " + c.TestVM + " are still running, so the cutover waits for them."
	case !c.Passed():
		return "The SQL Server checks on the test VM " + c.TestVM + " did not pass: " + strings.TrimSuffix(c.Message, ".") + "." + end
	case now.Sub(c.Finished) > rcTestFreshFor:
		return fmt.Sprintf("SQL Server last passed its checks on a test VM %d days ago, so the cutover waits for a newer test.", int(now.Sub(c.Finished).Hours()/24)) + end
	}
	return ""
}

// SetTestCheck records the role checks of a plan VM's test VM.
func (r *mbRunner) SetTestCheck(planID, vmID string, c *rcTestCheck) {
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(planID)
	if err != nil {
		return
	}
	if vm := mbFindVM(plan, vmID); vm != nil {
		vm.TestCheck = c
		if c != nil && c.Passed() && vm.Gate != nil && vm.Gate.Test {
			// The cutover waited only for this; it can be cut over now.
			vm.Gate = nil
		}
		r.saveLocked()
	}
}

// TestStillRuns says whether a plan VM still has the test VM named test, so
// checks of a test VM that was ended stop.
func (r *mbRunner) TestStillRuns(planID, vmID, test string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(planID)
	if err != nil {
		return false
	}
	vm := mbFindVM(plan, vmID)
	return vm != nil && vm.Test != nil && strings.EqualFold(vm.Test.Name, test)
}

// mbTestHook is told when a plan VM's test VM started (the application
// runs the SQL Server checks inside it).
type mbTestHook interface {
	AfterTestStarted(plan mbPlan, vm mbVM, test mbTest)
}

// TestOfVM returns a plan VM (with its plan's per-VM settings) and its
// running test VM.
func (r *mbRunner) TestOfVM(planID, vmID string) (mbPlan, mbVM, mbTest, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(planID)
	if err != nil {
		return mbPlan{}, mbVM{}, mbTest{}, err
	}
	vm := mbFindVM(plan, vmID)
	if vm == nil {
		return mbPlan{}, mbVM{}, mbTest{}, &userMsg{Say: "That VM is no longer in the plan " + plan.Name, Do: "Refresh the list"}
	}
	if vm.Test == nil {
		return mbPlan{}, mbVM{}, mbTest{}, &userMsg{Say: vm.Name + " has no test VM running", Do: "Use Test first, then run the checks on its test VM"}
	}
	return mbPlanFor(plan, vm), *vm, *vm.Test, nil
}
