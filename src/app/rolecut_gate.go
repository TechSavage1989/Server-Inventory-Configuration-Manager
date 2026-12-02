package main

// Before the cutover of a SQL Server or domain controller of a migration
// plan, the old server is checked again (read only, the SQL Server and DC
// check of rule 56) and the cutover does not start while it fails: a
// perfect copy of a server whose databases are not online, that has no
// recent backup, or whose directory does not replicate does not help
// (owner's SQL Server and domain controller spec, section 4). Nothing is
// changed on the source by the check; a blocked cutover changes nothing.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// errMBRoleGate stops a cutover whose old server did not pass its checks.
var errMBRoleGate = errors.New("the old server did not pass its checks before the cutover")

// rcGate is the result of the check before a cutover.
type rcGate struct {
	CheckedAt time.Time `json:"checkedAt"`
	// Computer is the old server checked.
	Computer string `json:"computer,omitempty"`
	// Blocks are the reasons the cutover does not start, each with what to
	// do; Notes are items to look at that do not stop it.
	Blocks []string `json:"blocks,omitempty"`
	Notes  []string `json:"notes,omitempty"`
	// Skipped says why nothing was checked ("" when it was).
	Skipped string `json:"skipped,omitempty"`
	// Running is set while a check asked for by hand runs.
	Running bool `json:"running,omitempty"`
	// Test is set when the cutover waits for SQL Server checks on a test VM
	// rather than for the old server's checks (rolecut_testvm.go).
	Test bool `json:"test,omitempty"`
}

// Passed says whether the cutover may start.
func (g *rcGate) Passed() bool { return g != nil && len(g.Blocks) == 0 }

// mbRoleGateTarget checks a plan VM's old server before its cutover.
type mbRoleGateTarget interface {
	CheckBeforeCutover(ctx context.Context, plan *mbPlan, vm *mbVM, roles []string, log func(string)) (*vmPreflight, string, error)
}

// rcGateWanted says whether a VM's cutover waits for the check: it has a
// role, the plan did not turn the check off and the operator did not choose
// to cut over without it this time.
func rcGateWanted(plan *mbPlan, vm *mbVM, roles []string) bool {
	return len(roles) > 0 && !plan.Settings.SkipRoleGate && vm.GateOverride.IsZero()
}

// rcJudgeGate turns the old server's check into reasons the cutover does not
// start and notes. checked is nil when it could not run (err says why).
func rcJudgeGate(roles []string, checked *vmPreflight, err error, now time.Time) rcGate {
	gate := rcGate{CheckedAt: now.UTC()}
	if checked != nil {
		gate.Computer = checked.Computer
	}
	if err != nil || checked == nil || checked.Error != "" {
		why := ""
		switch {
		case err != nil:
			why = err.Error()
		case checked != nil:
			why = preflightErrorSummary(checked.Computer, checked.Via, checked.Error)
		default:
			why = "it gave no result"
		}
		gate.Blocks = append(gate.Blocks, "The old server could not be checked before the cutover: "+strings.TrimSuffix(why, ".")+". Make sure it answers PowerShell remoting and the account is an administrator there, then check again, or cut over without these checks.")
		return gate
	}
	wantSQL, wantDC := false, false
	for _, role := range roles {
		wantSQL = wantSQL || role == rcRoleSQL
		wantDC = wantDC || role == rcRoleDC
	}
	for _, f := range preflightFindings(checked) {
		line := f.Message
		if f.Action != "" {
			line += " " + f.Action
		}
		switch {
		case f.Severity == vmSeverityBlocker:
			gate.Blocks = append(gate.Blocks, line)
		case !wantSQL && strings.HasPrefix(f.Code, "sql-"), !wantDC && strings.HasPrefix(f.Code, "dc-"):
		case f.Code == "sql-offline", f.Code == "sql-backup", f.Code == "sql-stopped", f.Code == "sql-query":
			// The spec's SQL Server gates: every database online, a recent
			// full backup, and a check that could read them.
			gate.Blocks = append(gate.Blocks, line)
		case f.Code == "sql-none" && wantSQL:
			gate.Notes = append(gate.Notes, "No SQL Server instance was found on the old server, though this VM is set as a SQL Server.")
		case f.Code == "dc-not-dc" && wantDC:
			gate.Notes = append(gate.Notes, "The old server is not a domain controller, though this VM is set as one.")
		case f.Severity == vmSeverityWarning:
			gate.Notes = append(gate.Notes, line)
		}
	}
	return gate
}

// rcGateText is the plan VM's message for a blocked cutover.
func rcGateText(g *rcGate) string {
	if g == nil || len(g.Blocks) == 0 {
		return ""
	}
	if g.Computer == "" && len(g.Blocks) == 1 && strings.Contains(g.Blocks[0], "test VM") {
		return "The cutover did not start and nothing was changed. " + g.Blocks[0]
	}
	return fmt.Sprintf("The cutover did not start and nothing was changed: the old server did not pass %s before the cutover. %s", vmPlural(len(g.Blocks), "check", "checks"), strings.Join(g.Blocks, " "))
}

// checkGate runs the check before a cutover; ok is false when the cutover
// must not start (the reason is on vm.Gate).
func (r *mbRunner) checkGate(plan *mbPlan, vm *mbVM, log func(string)) (*rcGate, bool) {
	roles := r.rolesOf(plan, vm)
	if !rcGateWanted(plan, vm, roles) {
		if len(roles) > 0 && !vm.GateOverride.IsZero() {
			log("Cutting over without the checks of the old server, as chosen.")
		}
		return nil, true
	}
	if why := rcTestGateBlock(vm, roles, r.now()); why != "" {
		gate := rcGate{CheckedAt: r.now().UTC(), Blocks: []string{why}, Test: true}
		log(rcGateText(&gate))
		return &gate, false
	}
	target, ok := r.target.(mbRoleGateTarget)
	if !ok {
		return nil, true
	}
	log("Checking the old server before the cutover (read only): " + rcRoleNames(roles) + ".")
	checked, skipped, err := target.CheckBeforeCutover(context.Background(), plan, vm, roles, log)
	if skipped != "" {
		log(skipped)
		return &rcGate{CheckedAt: r.now().UTC(), Skipped: skipped}, true
	}
	gate := rcJudgeGate(roles, checked, err, r.now())
	if gate.Passed() {
		log(fmt.Sprintf("The old server passed its checks before the cutover%s.", map[bool]string{true: " with " + vmPlural(len(gate.Notes), "item", "items") + " to look at", false: ""}[len(gate.Notes) > 0]))
	} else {
		log(rcGateText(&gate))
	}
	return &gate, gate.Passed()
}

// CheckGateNow checks the old servers of plan VMs that are not cut over,
// read only, in the background, so a blocked cutover can be checked again
// before it is tried.
func (r *mbRunner) CheckGateNow(id string, ids []string) error {
	if len(ids) == 0 {
		return errors.New("choose the VMs")
	}
	r.mu.Lock()
	plan, err := r.planLocked(id)
	if err != nil {
		r.mu.Unlock()
		return err
	}
	var work []*mbVM
	for _, vmID := range ids {
		vm := mbFindVM(plan, vmID)
		if vm == nil {
			r.mu.Unlock()
			return errors.New("a VM is not in this plan")
		}
		if vm.State == mbDone || vm.State == mbCutting {
			r.mu.Unlock()
			return fmt.Errorf("%s is already cut over or cutting over", vm.Name)
		}
		if vm.Gate != nil && vm.Gate.Running {
			continue
		}
		vm.Gate = &rcGate{Running: true, CheckedAt: r.now().UTC()}
		work = append(work, vm)
	}
	snapshot := *plan
	copies := make([]mbVM, len(work))
	for i, vm := range work {
		copies[i] = *vm
	}
	r.saveLocked()
	r.mu.Unlock()
	go func() {
		for i := range copies {
			vmCopy := copies[i]
			vmCopy.GateOverride = time.Time{}
			gate, _ := r.checkGate(&snapshot, &vmCopy, func(text string) { r.logFor(vmCopy.Name, text) })
			r.mu.Lock()
			if p, err := r.planLocked(snapshot.ID); err == nil {
				if vm := mbFindVM(p, vmCopy.ID); vm != nil {
					vm.Gate = gate
					if gate == nil {
						vm.Gate = &rcGate{CheckedAt: r.now().UTC(), Skipped: "This VM is not set as a SQL Server or domain controller, or the plan does not check them before the cutover."}
					}
				}
				r.saveLocked()
			}
			r.mu.Unlock()
		}
	}()
	return nil
}

// CutOverWithoutChecks starts a VM's cutover now without the check of its
// old server, once (the choice is cleared when the cutover ends).
func (r *mbRunner) CutOverWithoutChecks(id string, ids []string, confirm string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return err
	}
	if confirm != plan.Name {
		return errors.New("confirm with the plan's name")
	}
	if len(ids) != 1 {
		return errors.New("choose one VM")
	}
	vm := mbFindVM(plan, ids[0])
	if vm == nil {
		return errors.New("the VM is not in this plan")
	}
	if why := mbCanCutOver(vm); why != "" {
		return errors.New(why)
	}
	vm.GateOverride = r.now().UTC()
	vm.CutoverAt = r.now().UTC()
	r.logFor(vm.Name, "Cutting over now without the checks of the old server, as chosen.")
	return r.saveLocked()
}
