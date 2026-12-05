package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Role checks after a cutover (rolecut.go, AGENTS rule 145): once the new VM
// of a SQL Server or domain controller is fixed up, Migrate-VmGuest.ps1
// -Mode RoleCheck reads (read-only) whether its roles came up, through the
// same PowerShell Direct path as the fix-up. The VM is not Done, and its old
// VMware VM keeps its name, until they pass.

// RolesOf is a plan VM's roles from the inventory (the SQL Server and DC
// check, else its name) and the operator's setting. Linux VMs get none.
func (t *mbHostTarget) RolesOf(plan *mbPlan, vm *mbVM) ([]string, string) {
	_, m, err := t.machine(plan, vm)
	if err != nil {
		return rcRolesFor(vmMachine{Name: vm.Name}, vm.Role)
	}
	if lxIsLinux(m) {
		return nil, ""
	}
	return rcRolesFor(m, vm.Role)
}

// decoratePlanRoles fills each plan VM's roles for the page.
func (a *application) decoratePlanRoles(plans []mbPlanView) {
	t := &mbHostTarget{a: a}
	for i := range plans {
		plan := &mbPlan{ID: plans[i].ID, Name: plans[i].Name, Server: plans[i].Server, Settings: plans[i].Settings}
		for j := range plans[i].VMs {
			vm := plans[i].VMs[j].mbVM
			plans[i].VMs[j].Roles, plans[i].VMs[j].RoleWhy = t.RolesOf(plan, &vm)
			if _, m, err := t.machine(plan, &vm); err == nil {
				plans[i].VMs[j].Found = vmRoleBadges(m, vm.Role)
				if m.BIOSUUID != "" || m.BIOSSerial != "" {
					plans[i].VMs[j].IdentityWhy = vmIdentityFitWhy(m)
				}
			} else if vm.Role != "" {
				plans[i].VMs[j].Found = vmRoleBadges(vmMachine{Name: vm.Name}, vm.Role)
			}
		}
	}
}

// roleVM is the plan VM a fix-up name belongs to, with its roles and the
// source's facts from its last SQL Server and DC check.
type roleVM struct {
	plan    mbPlan
	vm      mbVM
	machine vmMachine
	roles   []string
	before  *vmPreflightFacts
}

func (a *application) roleVMFor(name string) (roleVM, bool) {
	a.mu.Lock()
	runner := a.plans.runner
	a.mu.Unlock()
	if runner == nil {
		return roleVM{}, false
	}
	plan, vm, ok := runner.VMByName(name)
	if !ok {
		return roleVM{}, false
	}
	t := &mbHostTarget{a: a}
	out := roleVM{plan: plan, vm: vm, machine: vmMachine{ID: vm.ID, Name: vm.Name}}
	if _, m, err := t.machine(&plan, &vm); err == nil {
		out.machine = m
		if m.Preflight != nil {
			out.before = m.Preflight.Facts
		}
	}
	out.roles, _ = t.RolesOf(&plan, &vm)
	return out, true
}

// roleChecksHoldSource says why the old VM of a fixed-up VM keeps its name
// for now ("" when it may be renamed): a SQL Server or domain controller is
// renamed only once its role checks passed, so it stays the obvious way back
// until the new VM is known to work.
//
// A plan's rollback window holds it too (movebatch_window.go), for any VM.
func (a *application) roleChecksHoldSource(name string) string {
	if runner, _ := a.mbRunner(); runner != nil {
		if why := runner.RenameWindowHold(name); why != "" {
			return why
		}
	}
	r, ok := a.roleVMFor(name)
	if !ok || len(r.roles) == 0 {
		return ""
	}
	if rcGatesDone(a.roleChecks.Get(name)) {
		return ""
	}
	return "The old VM keeps its name until the role checks of " + name + " pass, so it stays the way back."
}

// startRoleChecksAfterFixup starts the role checks of a fixed-up plan VM
// with roles. It is called when a fix-up ends.
func (a *application) startRoleChecksAfterFixup(f guestFixStatus) {
	if f.State != guestFixDone && f.State != guestFixWarning {
		return
	}
	r, ok := a.roleVMFor(f.VM)
	if !ok || len(r.roles) == 0 || r.vm.State != mbDone {
		return
	}
	hyperVID, host := f.HyperVID, f.Host
	if hyperVID == "" {
		hyperVID = r.vm.HyperVID
	}
	_ = a.startRoleChecks(r, hyperVID, host)
}

// startRoleChecks runs a VM's role checks in the background.
func (a *application) startRoleChecks(r roleVM, hyperVID, host string) error {
	name := r.vm.Name
	if a.roleChecks.Busy(name) {
		return errors.New("the role checks of " + name + " are already running")
	}
	now := time.Now().UTC()
	status := rcStatus{VM: name, HyperVID: hyperVID, Host: host, Plan: r.plan.Name, Roles: r.roles, State: rcWaiting, Message: "Checking that " + rcRoleNames(r.roles) + " came up on " + name + ".", Started: now}
	if before := a.roleChecks.Get(name); before != nil {
		status.SQLMemory = before.SQLMemory
	}
	// Reach the VM on the node it runs on now, not where it was created.
	where, err := a.guestFixHostFor(name, hyperVID, host)
	var target guestTarget
	if err == nil {
		status.Host = where
		target, err = a.guestAutoTarget(r.machine, hyperVID, where)
	}
	if err == nil && (target.User == "" || target.password == "") {
		status.State, status.Finished = rcAccount, now
		status.Message = "The role checks of " + name + " need an account that is an administrator in " + name + ". Enter it here, then use Run the role checks."
		a.roleChecks.Set(status)
		return nil
	}
	if err != nil {
		// Not reaching the VM is not a failed check (rcUnreached).
		status.State, status.Finished = rcUnreached, now
		var msg *userMsg
		if errors.As(err, &msg) {
			status.Message = "Couldn't run the role checks on " + name + ": " + msg.Say + ". " + msg.Do + ". This is not a failed check; use Check again, or Mark as checked by hand."
		} else {
			status.Message = rcUnreachedMessage(name, r.roles, err.Error())
		}
		a.roleChecks.Set(status)
		return err
	}
	a.roleChecks.Set(status)
	a.vmwareLogFor(name, "Checking %s on %s.", rcRoleNames(r.roles), name)
	go a.runRoleChecks(r, target, status)
	return nil
}

func (a *application) runRoleChecks(r roleVM, target guestTarget, status rcStatus) {
	name := r.vm.Name
	defer func() { target.password = "" }()
	deadline := time.Now().Add(rcSettleFor)
	status.Deadline, status.MaxTries = deadline.UTC(), rcMaxTries
	checkdb := false
	for {
		if status.TestOf != "" {
			if runner, _ := a.mbRunner(); runner == nil || !runner.TestStillRuns(status.PlanID, status.VMID, name) {
				status.State, status.Step, status.Finished = rcSkipped, "", time.Now().UTC()
				status.Message = "The test VM " + name + " was ended before its checks finished, so " + status.TestOf + " was not checked; test it again before the cutover."
				a.roleChecks.Set(status)
				a.noteTestCheck(status)
				return
			}
		}
		status.Tries++
		status.State, status.NextAt = rcRunning, time.Time{}
		status.Step, status.StepAt = rcStepReach, time.Now().UTC()
		if checkdb {
			status.Step = rcStepCheckDB
		} else {
			status.Message = fmt.Sprintf("Try %d of up to %d: reading %s inside Windows on %s (services, the error log and databases).", status.Tries, rcMaxTries, rcRoleNames(r.roles), name)
		}
		a.roleChecks.Set(status)
		plan, _ := json.Marshal(map[string]any{"roles": r.roles, "checkdb": checkdb})
		raw, err := a.runGuestRemoteWith(target, "RoleCheck", plan, guestRemoteExtra{WaitSeconds: 600, VMID: status.HyperVID, LogVM: name})
		var checks []rcCheck
		settled := true
		if err == nil {
			var facts rcFacts
			if err = json.Unmarshal(raw, &facts); err != nil {
				err = errors.New("the role check result could not be read")
			} else {
				status.Raw = raw
				checks, settled = rcJudge(r.roles, facts, r.before)
				if rcHas(r.roles, rcRoleSQL) {
					checks = append(checks, rcJudgeSQLMemory(facts, status.SQLMemory, r.machine.MemoryMB, rcOthersPass(checks))...)
				}
			}
		}
		if err != nil {
			if strings.Contains(err.Error(), "refused the account") {
				status.State, status.Finished = rcAccount, time.Now().UTC()
				status.RefusedUser = target.User
				status.Message = "Windows in " + name + " refused the guest administrator account " + target.User + rcReachedThrough(target) + ", so its roles were not checked. Check the password held here (Forget, then type it again), or enter another account that is an administrator in " + name + ", then use Run the role checks." + rcWindowsSaid(err.Error())
				a.roleChecks.Set(status)
				a.vmwareLogFor(name, "%s", status.Message)
				a.noteTestCheck(status)
				return
			}
			checks = []rcCheck{{Name: rcReachCheck, State: "fail", Expected: "Windows answers", Found: err.Error()}}
			settled = false
		}
		status.Checks = checks
		// CHECKDB of the system databases runs once SQL Server has settled.
		if settled && rcHas(r.roles, rcRoleSQL) && !checkdb && rcSQLReadyForCheckDB(checks) {
			checkdb = true
			status.Message = "Running DBCC CHECKDB (physical) on master, msdb and model in " + name + "."
			continue
		}
		if settled || time.Now().After(deadline) {
			status.State, status.Message = rcOutcome(name, checks)
			if !settled && rcOnlyUnreached(checks) {
				// Windows never answered: the roles were not checked, which
				// is not the same as a role that failed.
				status.State, status.TimedOut = rcUnreached, true
				status.Message = rcUnreachedMessage(name, r.roles, checks[len(checks)-1].Found)
			} else if !settled {
				status.TimedOut = true
				status.Message = rcTimedOut(status.Message, status.Tries)
			}
			status.Step, status.Waiting, status.NextAt = "", nil, time.Time{}
			status.Finished = time.Now().UTC()
			a.roleChecks.Set(status)
			a.vmwareLogFor(name, "%s", status.Message)
			for _, c := range checks {
				if c.State != "pass" {
					a.vmwareLogFor(name, "Role check %s: %s (expected %s, found %s). %s", c.Name, strings.ToUpper(c.State), c.Expected, c.Found, c.Why)
				}
			}
			if status.TestOf != "" {
				a.noteTestCheck(status)
				return
			}
			a.vmLogFiles().Act(vmAction{VM: name, Action: "Role checks", By: "Application", Result: map[bool]string{true: vmActionDone, false: vmActionFailed}[rcGatesDone(&status)], Text: status.Message, Where: r.plan.Name})
			if rcGatesDone(&status) {
				a.markSourceAfterFixup(name)
			}
			return
		}
		now := time.Now().UTC()
		status.State, status.Step, status.StepAt = rcWaiting, rcStepWait, now
		status.NextAt = now.Add(rcRetryEvery)
		if status.NextAt.After(deadline) {
			status.NextAt = deadline.UTC()
		}
		status.Waiting = rcStillStarting(checks)
		status.Message = rcWaitMessage(name, status.Tries, status.Waiting, status.NextAt, deadline)
		a.roleChecks.Set(status)
		a.vmwareLogFor(name, "%s", status.Message)
		a.noteTestCheck(status)
		a.kicks.Wait(waitKickKey("rolecheck", name), rcRetryEvery)
	}
}

// handleRoleChecks is /api/rolecheck: GET ?vm= returns one VM's checks with
// the raw facts (the evidence); POST {vm} runs them again. Both only read the
// VM.
func (a *application) handleRoleChecks(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method == http.MethodGet {
		name := strings.TrimSpace(request.URL.Query().Get("vm"))
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "check": a.roleChecks.Get(name)})
		return
	}
	var input struct {
		VM       string `json:"vm"`
		Action   string `json:"action"`
		Instance string `json:"instance"`
		ToMB     int64  `json:"toMB"`
		Confirm  string `json:"confirm"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	name := strings.TrimSpace(input.VM)
	if input.Action == "sqlmemory" {
		a.handleSQLMemoryFix(response, name, input.Instance, input.ToMB, input.Confirm)
		return
	}
	if input.Action == "markByHand" {
		a.handleRoleChecksByHand(response, name, input.Confirm)
		return
	}
	r, ok := a.roleVMFor(name)
	if !ok || r.vm.State != mbDone {
		writeUserError(response, http.StatusBadRequest, &userMsg{Say: name + " is not a cut-over VM of a migration plan", Do: "Role checks run on a VM once its cutover is done"})
		return
	}
	if len(r.roles) == 0 {
		writeUserError(response, http.StatusBadRequest, &userMsg{Say: name + " is not set as a SQL Server or domain controller", Do: "Set its role in the plan's details, then run the checks"})
		return
	}
	host := ""
	hyperVID := r.vm.HyperVID
	if fix := a.fixups.Get(name); fix != nil {
		host = fix.Host
		if fix.HyperVID != "" {
			hyperVID = fix.HyperVID
		}
	}
	if err := a.startRoleChecks(r, hyperVID, host); err != nil {
		writeUserError(response, http.StatusConflict, &userMsg{Say: "The role checks did not start: " + err.Error(), Do: "Check the guest administrator account under Fix up and try again"})
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "check": a.roleChecks.Get(name)})
}

// handleSQLMemoryFix sets one SQL Server instance's maximum memory on a
// cut-over VM to the value its role checks offered, then checks again.
func (a *application) handleSQLMemoryFix(response http.ResponseWriter, name, instance string, toMB int64, confirm string) {
	if !strings.EqualFold(strings.TrimSpace(confirm), name) {
		writeUserError(response, http.StatusBadRequest, &userMsg{Say: "Confirm with the VM's name", Do: "Type or tick the confirmation for " + name + ", then try again"})
		return
	}
	status := a.roleChecks.Get(name)
	fix := rcFindFix(status, instance, toMB)
	if fix == nil {
		writeUserError(response, http.StatusConflict, &userMsg{Say: "The role checks of " + name + " no longer offer that change", Do: "Run the role checks again, then use the change they offer"})
		return
	}
	if a.roleChecks.Busy(name) {
		writeUserError(response, http.StatusConflict, &userMsg{Say: "The role checks of " + name + " are running", Do: "Wait for them to finish, then try again"})
		return
	}
	r, ok := a.roleVMFor(name)
	if !ok || r.vm.State != mbDone {
		writeUserError(response, http.StatusBadRequest, &userMsg{Say: name + " is not a cut-over VM of a migration plan", Do: "The change is offered once its cutover is done"})
		return
	}
	target, err := a.guestAutoTarget(r.machine, status.HyperVID, status.Host)
	if err == nil && (target.User == "" || target.password == "") {
		err = errors.New("the guest administrator account is not held; enter it under Fix up")
	}
	if err != nil {
		writeUserError(response, http.StatusConflict, &userMsg{Say: "SQL Server's maximum memory was not changed: " + err.Error(), Do: "Enter the guest administrator account under Fix up and try again"})
		return
	}
	plan, _ := json.Marshal(map[string]any{"instance": fix.Instance, "maxMB": fix.ToMB, "expectMB": fix.FromMB})
	mode, wait := "SqlMemory", 300
	if fix.Restart {
		if !rcOthersPass(status.Checks) {
			writeUserError(response, http.StatusConflict, &userMsg{Say: "SQL Server was not restarted because another role check of " + name + " failed", Do: "Fix that first, run the role checks again, then try again"})
			return
		}
		mode, wait = "SqlMemoryRestart", 1200
		plan, _ = json.Marshal(map[string]any{"instance": fix.Instance, "maxMB": fix.ToMB, "expectMB": fix.FromMB, "mode": fix.Mode})
		a.vmwareLogFor(name, "Restarting SQL Server %s once in single-user mode to set its maximum memory, as confirmed.", fix.Instance)
	}
	raw, err := a.runGuestRemoteWith(target, mode, plan, guestRemoteExtra{WaitSeconds: wait, VMID: status.HyperVID, LogVM: name})
	target.password = ""
	var result struct {
		OldMB   int64  `json:"oldMB"`
		NewMB   int64  `json:"newMB"`
		Changed *bool  `json:"changed"`
		Note    string `json:"note"`
	}
	if err == nil && json.Unmarshal(raw, &result) != nil {
		err = errors.New("the result could not be read")
	}
	if err != nil {
		a.vmwareLogFor(name, "SQL Server %s maximum memory was not changed: %v", fix.Instance, err)
		a.vmLogFiles().Act(vmAction{VM: name, Action: "Set SQL Server maximum memory", By: a.signedInAccount, Result: vmActionFailed, Text: err.Error(), Where: r.plan.Name})
		writeUserError(response, http.StatusConflict, &userMsg{Say: "SQL Server's maximum memory was not changed", Do: "Read the reason under Details; nothing was changed on " + name, Details: err.Error()})
		return
	}
	text := fmt.Sprintf("SQL Server %s maximum memory changed from %s to %s.", fix.Instance, rcMB(result.OldMB), rcMB(result.NewMB))
	if result.Changed != nil && !*result.Changed {
		text = fmt.Sprintf("SQL Server %s maximum memory is %s, so it was left as it is; SQL Server was restarted normally.", fix.Instance, rcMB(result.OldMB))
	} else if fix.Restart {
		text += " SQL Server was restarted normally again."
	}
	a.vmwareLogFor(name, "%s", text)
	a.vmLogFiles().Act(vmAction{VM: name, Action: "Set SQL Server maximum memory", By: a.signedInAccount, Result: vmActionDone, Text: text, Where: r.plan.Name})
	if result.Changed == nil || *result.Changed {
		status.SQLMemory = rcNoteSQLMemory(status.SQLMemory, fix.Instance, result.OldMB, result.NewMB, time.Now().UTC())
	}
	a.roleChecks.Set(*status)
	_ = a.startRoleChecks(r, status.HyperVID, status.Host)
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "message": text, "check": a.roleChecks.Get(name)})
}

// handleRoleChecksByHand is Mark as checked by hand: the operator checked
// the roles themselves, so the VM counts as done and its old VM may be
// renamed. It changes nothing in the VM. Confirmed with the VM's name.
func (a *application) handleRoleChecksByHand(response http.ResponseWriter, name, confirm string) {
	r, ok := a.roleVMFor(name)
	if !ok || r.vm.State != mbDone {
		writeUserError(response, http.StatusBadRequest, &userMsg{Say: name + " is not a cut-over VM of a migration plan", Do: "Mark it once its cutover is done"})
		return
	}
	if !strings.EqualFold(strings.TrimSpace(confirm), name) {
		writeUserError(response, http.StatusBadRequest, &userMsg{Say: "The VM's name was not confirmed", Do: "Confirm " + name + " and try again"})
		return
	}
	if a.roleChecks.Busy(name) {
		writeUserError(response, http.StatusConflict, &userMsg{Say: "The role checks of " + name + " are running now", Do: "Wait for them to finish, or mark it by hand after they do"})
		return
	}
	a.mu.Lock()
	by := a.signedInAccount
	a.mu.Unlock()
	status := rcMarkedByHand(a.roleChecks.Get(name), name, by, time.Now().UTC())
	if len(status.Roles) == 0 {
		status.Roles, status.Plan = r.roles, r.plan.Name
	}
	a.roleChecks.Set(status)
	a.vmwareLogFor(name, "%s", status.Message)
	a.vmLogFiles().Act(vmAction{VM: name, Action: "Role checks marked as checked by hand", By: by, Result: vmActionDone, Text: status.Message, Where: r.plan.Name})
	go a.markSourceAfterFixup(name)
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "check": a.roleChecks.Get(name)})
}
