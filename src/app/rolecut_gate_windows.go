package main

import (
	"context"
	"errors"
	"time"
)

// CheckBeforeCutover runs the SQL Server and DC check (Test-RolePreflight.ps1,
// read only) on a plan VM's old server through PowerShell remoting with the
// account held for those checks, else this computer's Windows account. The
// result is also kept as the VM's readiness check, as a check from Discovery
// is. skipped says why nothing was checked.
func (t *mbHostTarget) CheckBeforeCutover(ctx context.Context, plan *mbPlan, vm *mbVM, roles []string, log func(string)) (*vmPreflight, string, error) {
	_, m, err := t.machine(plan, vm)
	if err != nil {
		return nil, "", err
	}
	if m.PowerState != "" && m.PowerState != "poweredOn" {
		return nil, "The old server was off when its server was last read, so it was not checked before the cutover.", nil
	}
	check, err := t.checkOldServer(plan, m, roles, log)
	return check, "", err
}

// CheckSourceAfterRollback runs the same check on the old server after a
// rollback started it again.
func (t *mbHostTarget) CheckSourceAfterRollback(ctx context.Context, plan *mbPlan, vm *mbVM, roles []string, log func(string)) (*vmPreflight, error) {
	_, m, err := t.machine(plan, vm)
	if err != nil {
		return nil, err
	}
	check, err := t.checkOldServer(plan, m, roles, log)
	if err == nil && check != nil && check.Error != "" {
		return check, nil
	}
	return check, err
}

func (t *mbHostTarget) checkOldServer(plan *mbPlan, m vmMachine, roles []string, log func(string)) (*vmPreflight, error) {
	a := t.a
	computer := preflightComputerFor(m)
	if computer == "" {
		return nil, errors.New("its computer name and address are not known; read its server again in Discovery while it runs")
	}
	checks := []string{}
	for _, role := range roles {
		switch role {
		case rcRoleSQL:
			checks = append(checks, preflightCheckSQL)
		case rcRoleDC:
			checks = append(checks, preflightCheckDC)
		}
	}
	checks = normalizePreflightChecks(checks)
	a.mu.Lock()
	user, password := a.preflight.user, a.preflight.password
	a.mu.Unlock()
	item := preflightItemState{ID: m.ID, Name: m.Name, Computer: computer, Via: "winrm"}
	check := &vmPreflight{CheckedAt: time.Now().UTC(), Computer: computer, Via: item.Via, Checks: checks}
	facts, runErr := a.runPreflightScript(item, checks, user, password)
	password = ""
	if runErr != nil {
		check.Error = runErr.Error()
		check.ErrorSummary = preflightErrorSummary(check.Computer, check.Via, check.Error)
	} else {
		check.Facts = facts
	}
	check.Summary = preflightFacts(check)
	a.noteRoleScan(plan.Server, m.ID, "", vmRoleScanFrom(computer, item.Via, facts, runErr, time.Now()))
	saved := a.loadPreflightStore(plan.Server)
	saved[m.ID] = check
	if err := a.savePreflightStore(plan.Server, saved); err != nil {
		log("The check could not be saved with the VM's readiness: " + err.Error())
	}
	a.mu.Lock()
	if inventory := a.vmware.inventoryFor(plan.Server); inventory != nil {
		if applyPreflightResults(inventory, map[string]*vmPreflight{m.ID: check}, time.Now()) > 0 {
			a.vmware.inventorySerial++
		}
	}
	a.mu.Unlock()
	return check, nil
}
