//go:build windows

package main

// Runs the automatic fix-up (guest_autofix.go) after a cutover: on this
// Hyper-V host through PowerShell Direct, or on a node of the connected
// remote host or cluster through PowerShell remoting to that node, which then
// uses PowerShell Direct. Nothing is copied into the guest and no service or
// task is created (Invoke-GuestRemote.ps1); the account reaches PowerShell
// only on standard input.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// guestAutoAccount is the guest administrator account for the automatic
// fix-up. The password is never written anywhere.
type guestAutoAccount struct {
	user     string
	password string
}

type guestAutoState struct {
	User        string `json:"user"`
	HasPassword bool   `json:"hasPassword"`
	// Remembered is true when the account is kept sealed on this computer
	// (Remember sign-ins in Help > Settings); Notice says why it was
	// forgotten.
	Remembered bool   `json:"remembered,omitempty"`
	RememberOn bool   `json:"rememberOn,omitempty"`
	Notice     string `json:"notice,omitempty"`
}

// guestAutoStateLocked is the guest account as the page sees it: never the
// password. Caller holds a.mu.
func (a *application) guestAutoStateLocked() guestAutoState {
	store := a.vcRememberStore()
	return guestAutoState{User: a.guestAuto.user, HasPassword: a.guestAuto.password != "", Remembered: store.Has(vcRememberGuestKey), RememberOn: store.Enabled(), Notice: store.Notice(vcRememberGuestKey)}
}

func validGuestAccountName(user string) bool {
	user = strings.TrimSpace(user)
	return user != "" && len(user) <= 256 && !strings.ContainsAny(user, "\x00\r\n\"/[]:;|=,+*?<>")
}

// handleGuestAuto keeps the account (POST), forgets it (/forget) or runs the
// fix-up again for one VM (/run).
func (a *application) handleGuestAuto(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	fail := func(status int, message string) {
		writeJSON(response, status, map[string]any{"ok": false, "error": message})
	}
	switch strings.TrimPrefix(request.URL.Path, "/api/vmware/guest-auto") {
	case "", "/":
		var input struct {
			User     string `json:"user"`
			Password string `json:"password"`
			// Remember turns on Remember sign-ins (Help > Settings) first.
			Remember bool `json:"remember"`
		}
		if !decodeVMwareRequest(response, request, &input) {
			return
		}
		user := strings.TrimSpace(input.User)
		// A user name with a slash is DOMAIN\user; ':' and the rest stay out.
		if !validGuestAccountName(strings.ReplaceAll(user, `\`, "")) {
			fail(http.StatusBadRequest, `Type the guest administrator account, for example .\Administrator or EXAMPLE\admin.`)
			return
		}
		a.mu.Lock()
		password := input.Password
		if password == "" && strings.EqualFold(user, a.guestAuto.user) {
			password = a.guestAuto.password
		}
		if password == "" || len(password) > 256 {
			a.mu.Unlock()
			fail(http.StatusBadRequest, "Type the account's password.")
			return
		}
		a.guestAuto = guestAutoAccount{user: user, password: password}
		a.mu.Unlock()
		a.vmwareLog("The new VMs will be fixed up after each cutover with the account %s.", user)
		// With Remember sign-ins on (Help > Settings), the account is kept
		// sealed for this Windows user like vCenter sign-ins.
		store := a.vcRememberStore()
		if input.Remember && !store.Enabled() {
			if err := store.SetEnabled(true); err != nil {
				a.vmwareLog("Remember sign-ins could not be turned on: %s", err.Error())
			}
		}
		if store.Enabled() {
			if err := store.Remember(vcRememberGuestKey, user, password, "", time.Now()); err != nil {
				a.vmwareLog("The guest administrator account could not be remembered: %s", err.Error())
			}
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "user": user})
	case "/forget":
		if !decodeVMwareRequest(response, request, nil) {
			return
		}
		a.mu.Lock()
		a.guestAuto = guestAutoAccount{}
		a.mu.Unlock()
		a.vcRememberStore().Forget(vcRememberGuestKey, "")
		writeJSON(response, http.StatusOK, map[string]any{"ok": true})
	case "/run":
		var input struct {
			VM       string `json:"vm"`
			HyperVID string `json:"hyperVId"`
			Host     string `json:"host"`
		}
		if !decodeVMwareRequest(response, request, &input) {
			return
		}
		if !vmHyperVIDPattern.MatchString(input.HyperVID) {
			writeUserError(response, http.StatusBadRequest, &userMsg{Say: "This application did not record which Hyper-V VM is the new " + strings.TrimSpace(input.VM), Do: "Fix it up from Prepare and fix up, where you pick the VM", Fix: &userFix{Label: "Open Prepare and fix up", Action: "tool", Tool: "guest"}})
			return
		}
		vm, err := a.guestFixFindVM(input.VM)
		if err != nil {
			writeUserError(response, http.StatusBadRequest, err)
			return
		}
		if input.Host, err = a.guestFixHostFor(vm.Name, input.HyperVID, input.Host); err != nil {
			writeUserError(response, http.StatusBadRequest, err)
			return
		}
		if previous := a.fixups.Get(vm.Name); previous != nil && (previous.State == guestFixWaiting || previous.State == guestFixRunning) {
			fail(http.StatusConflict, "The fix-up of "+vm.Name+" is still running.")
			return
		}
		if err := a.startAutoFixup(*vm, input.HyperVID, strings.TrimSpace(input.Host), true); err != nil {
			fail(http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(response, http.StatusAccepted, map[string]any{"ok": true})
	case "/offline":
		// Fix up without an account (guest_offline.go): the VM is shut
		// down through Windows and fixed up from the host.
		var input struct {
			VM       string `json:"vm"`
			HyperVID string `json:"hyperVId"`
			Host     string `json:"host"`
			Confirm  string `json:"confirm"`
		}
		if !decodeVMwareRequest(response, request, &input) {
			return
		}
		if !strings.EqualFold(strings.TrimSpace(input.Confirm), strings.TrimSpace(input.VM)) {
			fail(http.StatusBadRequest, "Confirm with the VM's name.")
			return
		}
		if !vmHyperVIDPattern.MatchString(input.HyperVID) {
			writeUserError(response, http.StatusBadRequest, &userMsg{Say: "This application did not record which Hyper-V VM is the new " + strings.TrimSpace(input.VM), Do: "Fix it up from Prepare and fix up, where you pick the VM", Fix: &userFix{Label: "Open Prepare and fix up", Action: "tool", Tool: "guest"}})
			return
		}
		vm, err := a.guestFixFindVM(input.VM)
		if err != nil {
			writeUserError(response, http.StatusBadRequest, err)
			return
		}
		host, err := a.guestFixHostFor(vm.Name, input.HyperVID, input.Host)
		if err != nil {
			writeUserError(response, http.StatusBadRequest, err)
			return
		}
		if err := a.startOfflineFixup(*vm, input.HyperVID, host); err != nil {
			writeUserError(response, http.StatusBadRequest, err)
			return
		}
		a.vmLogFiles().Act(vmAction{VM: vm.Name, Action: "Fix up without an account", By: a.signedInAccount, Result: vmActionStarted, Text: "Shut down through Windows and fixed up from the Hyper-V host."})
		writeJSON(response, http.StatusAccepted, map[string]any{"ok": true})
	case "/mark":
		// Mark as fixed up: the operator finished the fix-up by hand. Only
		// the status changes; nothing is done to any VM.
		var input struct {
			VM       string `json:"vm"`
			HyperVID string `json:"hyperVId"`
			Host     string `json:"host"`
		}
		if !decodeVMwareRequest(response, request, &input) {
			return
		}
		if err := a.fixups.MarkByHand(input.VM, input.HyperVID, input.Host, time.Now()); err != nil {
			fail(http.StatusBadRequest, strings.ToUpper(err.Error()[:1])+err.Error()[1:]+".")
			return
		}
		a.vmwareLogFor(strings.TrimSpace(input.VM), "%s marked as fixed up by hand.", strings.TrimSpace(input.VM))
		a.mu.Lock()
		by := a.signedInAccount
		a.mu.Unlock()
		a.vmLogFiles().Act(vmAction{VM: strings.TrimSpace(input.VM), Action: "Mark as fixed up", By: by, Result: vmActionDone, Text: "Recorded as fixed up by hand; nothing was changed on the VM."})
		go a.markSourceAfterFixup(strings.TrimSpace(input.VM))
		writeJSON(response, http.StatusOK, map[string]any{"ok": true})
	case "/rename-source":
		// Rename the old VM: the step a finished fix-up runs, again after
		// signing in to vCenter.
		var input struct {
			VM string `json:"vm"`
		}
		if !decodeVMwareRequest(response, request, &input) {
			return
		}
		if fix := a.fixups.Get(input.VM); fix == nil || (fix.State != guestFixDone && fix.State != guestFixWarning) {
			fail(http.StatusBadRequest, "The old VM is renamed once the new VM is fixed up.")
			return
		}
		go a.markSourceAfterFixup(strings.TrimSpace(input.VM))
		writeJSON(response, http.StatusAccepted, map[string]any{"ok": true})
	case "/identity":
		// Give a VM moved earlier the old VMware VM's BIOS UUID, serial
		// number and MAC addresses (vmidentity.go). Only while the new VM is
		// off and vSphere reports the old VM off just now.
		var input struct {
			VM       string `json:"vm"`
			ID       string `json:"id"`
			Mode     string `json:"mode"`
			Host     string `json:"host"`
			SourceID string `json:"sourceId"`
			Confirm  string `json:"confirm"`
		}
		if !decodeVMwareRequest(response, request, &input) {
			return
		}
		name := strings.TrimSpace(input.VM)
		if name == "" || strings.TrimSpace(input.Confirm) != name {
			fail(http.StatusBadRequest, "Confirm with the VM's name.")
			return
		}
		if input.ID != "" && !vmHyperVIDTextPattern.MatchString(input.ID) {
			fail(http.StatusBadRequest, "That is not a Hyper-V VM ID.")
			return
		}
		a.mu.Lock()
		inventory := a.vmware.inventory
		old, err := vmIdentitySourceFor(inventory, name, strings.TrimSpace(input.SourceID))
		hv := a.hvRemote
		if err == nil && input.Mode == "hostdirect" {
			err = a.guestCheckHostLocked(input.Host)
		}
		server := ""
		if inventory != nil {
			server = inventory.Server
		}
		a.mu.Unlock()
		if err == nil && input.Mode != "hostdirect" && !vmHyperVHere() {
			err = errors.New("This computer is not a Hyper-V host. Run this on the host that runs the VM, or choose the connected Hyper-V host.")
		}
		if err != nil {
			fail(http.StatusBadRequest, err.Error())
			return
		}
		options, ok := a.vSphereOptionsFor(server)
		if !ok {
			fail(http.StatusBadRequest, "Sign in to "+server+" in Discovery first: the old VM's power state is read live before anything changes.")
			return
		}
		reads, readErr := vmReadOldVMs(request.Context(), options, []string{old.ID}, nil)
		options.Password = ""
		if readErr != nil {
			fail(http.StatusBadGateway, "The old VM could not be read from vSphere, so nothing was changed: "+readErr.Error())
			return
		}
		read, found := reads[old.ID]
		if err := vmIdentityOldIsOff(read, found); err != nil {
			fail(http.StatusConflict, err.Error())
			return
		}
		a.vmwareLogFor(name, "Giving %s the old VMware VM's BIOS UUID, serial number and MAC addresses.", name)
		var lines []string
		if input.Mode == "hostdirect" {
			var created struct {
				Lines []string `json:"lines"`
			}
			err = a.runHVRemote(request.Context(), input.Host, hv.user, hv.password, "Create", vmIdentityApplyScript(name, input.ID, old, true), &created)
			lines = created.Lines
		} else {
			var out string
			out, err = vmRunPowerShell(vmIdentityApplyScript(name, input.ID, old, false))
			lines = strings.Split(out, "\n")
		}
		if err != nil {
			a.vmwareLogFor(name, "The identity was not changed: %v", err)
			fail(http.StatusBadRequest, err.Error())
			return
		}
		plan := &vmHyperVPlan{BIOSGUID: vmIdentityGUIDFor(old), BIOSSerial: vmCleanBIOSSerial(old.BIOSSerial)}
		for _, line := range lines {
			plan.noteReport(line)
		}
		noteIdentityExpected(input.ID, plan.KeptIdentity())
		notes := plan.IdentityNotes()
		for _, note := range notes {
			a.vmwareLogFor(name, "%s", note)
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "notes": notes})
	default:
		fail(http.StatusNotFound, "Not found.")
	}
}

// loadRememberedGuest puts the remembered guest administrator account in
// memory when the application starts, unless one was typed already.
func (a *application) loadRememberedGuest() {
	store := a.vcRememberStore()
	if !store.Has(vcRememberGuestKey) {
		return
	}
	user, password, _, ok := store.Get(vcRememberGuestKey)
	if !ok {
		store.Forget(vcRememberGuestKey, "The remembered guest administrator account could not be read on this computer, so it was forgotten. Type it again.")
		return
	}
	a.mu.Lock()
	if a.guestAuto.password == "" {
		a.guestAuto = guestAutoAccount{user: user, password: password}
	}
	a.mu.Unlock()
}

// forgetRefusedGuest forgets a remembered guest account a new VM refused.
func (a *application) forgetRefusedGuest(user, message string) {
	if !strings.Contains(message, "refused the account") {
		return
	}
	store := a.vcRememberStore()
	if remembered, _, _, ok := store.Get(vcRememberGuestKey); ok && strings.EqualFold(remembered, user) {
		store.Forget(vcRememberGuestKey, "The remembered guest administrator account "+user+" was refused by a new VM, so it was forgotten. Type it again.")
	}
}

// guestAutoTarget is where the fix-up reaches the new VM: PowerShell Direct
// here, or through the connected remote host's node.
func (a *application) guestAutoTarget(vm vmMachine, hyperVID, host string) (guestTarget, error) {
	a.mu.Lock()
	account := a.guestAuto
	a.mu.Unlock()
	target := guestTarget{Mode: "direct", VM: vm.Name, User: account.user, password: account.password}
	if host != "" && !strings.EqualFold(host, a.computerName) {
		a.localCluster()
		a.mu.Lock()
		err := a.guestCheckHostLocked(host)
		a.mu.Unlock()
		if err != nil {
			return target, err
		}
		target.Mode, target.Host = "hostdirect", host
	} else if !vmHyperVHere() {
		return target, errors.New("this computer is not a Hyper-V host")
	}
	return target, nil
}

// afterCutover runs what follows a successful cutover: the old VMware VM's
// adapters set to not connect (so its address is never used twice), the
// rollback record (rollback_windows.go, with the adapters' record so Roll
// back puts them back exactly), then the automatic fix-up of the new VM in
// the background. plan names the migration plan ("" for Move VMs). It
// returns notes for the move result; nothing here fails the cutover.
func (a *application) afterCutover(ctx context.Context, vm vmMachine, hyperVID, host string, started, disconnect, keepName, fixUp bool, options vmConnectOptions, recordFolder, plan string, log func(string)) []string {
	notes := []string{}
	adapterRecord, nameRecord := "", ""
	defer func() { a.recordVMCutover(vm, hyperVID, host, plan, adapterRecord, nameRecord, keepName) }()
	if disconnect && vm.Source != vmSourceHyperV {
		changed, record, err := vmDisconnectSourceAdaptersRecord(ctx, options, vm.ID, vm.Name, recordFolder, log)
		adapterRecord = record
		switch {
		case err != nil && strings.Contains(err.Error(), "not powered off"):
			notes = append(notes, vmSourceRunningAgain)
		case err != nil:
			notes = append(notes, "The old VM's network adapters were not disconnected: "+err.Error()+".")
		case changed > 0:
			notes = append(notes, fmt.Sprintf("The old VM's %d network adapter(s) were set to not connect.", changed))
		}
	}
	holdName := ""
	if r, ok := a.roleVMFor(vm.Name); ok && len(r.roles) > 0 && !keepName && vm.Source != vmSourceHyperV {
		// A SQL Server or domain controller keeps its name until its role
		// checks pass (rolecut_windows.go renames it then).
		holdName = "The old VM keeps its name until the role checks of " + vm.Name + " pass, so it stays the way back."
		notes = append(notes, holdName)
	}
	if !keepName && vm.Source != vmSourceHyperV && holdName == "" {
		target := host
		if target == "" {
			target = "Hyper-V host " + a.computerName
		}
		newName, record, err := vmMarkSourceMigrated(ctx, options, vm.ID, vm.Name, target, recordFolder, log)
		nameRecord = record
		if err != nil && strings.Contains(err.Error(), "not powered off") {
			if len(notes) == 0 || notes[len(notes)-1] != vmSourceRunningAgain {
				notes = append(notes, vmSourceRunningAgain)
			}
		} else if err != nil {
			notes = append(notes, "The old VM was not renamed: "+err.Error()+".")
		} else {
			notes = append(notes, "The old VM was renamed "+newName+" and given a note saying it was migrated.")
		}
	}
	for _, note := range notes {
		log(note)
	}
	if !fixUp {
		go a.cxRunAfter(vm.Name, hyperVID, "off")
		return notes
	}
	if lxIsLinux(vm) {
		// A Linux guest is fixed up over SSH (linux_fixup_windows.go).
		a.startLinuxAfterCutover(vm, hyperVID, host, started)
		return notes
	}
	a.mu.Lock()
	user := a.guestAuto.user
	a.mu.Unlock()
	if ok, _ := guestAutoFixWanted(vm, started, user); !ok && started && a.planFixUpOffline(plan, vm.Name) {
		if err := a.startOfflineFixup(vm, hyperVID, host); err == nil {
			log("No guest account is held, so " + vm.Name + " is fixed up from the Hyper-V host: it is shut down through Windows once and the fix-up runs at its next start.")
			return notes
		} else {
			log("The fix-up from the Hyper-V host could not start: " + err.Error() + ".")
		}
	}
	if ok, why := guestAutoFixWanted(vm, started, user); !ok {
		a.fixups.Set(guestFixStatus{VM: vm.Name, HyperVID: hyperVID, Host: host, Via: "PowerShell Direct", State: guestFixSkipped, Message: why, Started: time.Now().UTC(), Finished: time.Now().UTC()})
		log(why)
		go a.cxRunAfter(vm.Name, hyperVID, guestFixSkipped)
		return append(notes, why)
	}
	if err := a.startAutoFixup(vm, hyperVID, host, false); err != nil {
		message := "The new VM was not fixed up: " + err.Error() + ". Use Prepare and fix up."
		a.fixups.Set(guestFixStatus{VM: vm.Name, HyperVID: hyperVID, Host: host, Via: "PowerShell Direct", State: guestFixFailed, Message: message, Started: time.Now().UTC(), Finished: time.Now().UTC()})
		log(message)
		go a.cxRunAfter(vm.Name, hyperVID, guestFixFailed)
		return append(notes, message)
	}
	// The fix-up's own status (a.fixups, saved) says how it went; a note
	// here would stay on the plan row after it finished.
	if vm.Source == vmSourceHyperV {
		log("Fixing up " + vm.Name + " once Windows has started (IP settings, hidden adapters, disks, activation).")
	} else {
		log("Fixing up " + vm.Name + " once Windows has started (IP settings, hidden adapters, disks, VMware Tools, activation).")
	}
	return notes
}

// startAutoFixup starts the fix-up of one new VM in the background. again is
// true for Fix up now, which does not wait as long for the VM.
func (a *application) startAutoFixup(vm vmMachine, hyperVID, host string, again bool) error {
	target, err := a.guestAutoTarget(vm, hyperVID, host)
	if err != nil {
		return err
	}
	if target.User == "" || target.password == "" {
		return errors.New("enter the guest administrator account first")
	}
	plan, err := guestAutoFixPlanWith(vm, guestAutoFixDefaults(), a.cxGuestExtra(vm, hyperVID))
	if err != nil {
		return err
	}
	plan = guestAddIdentityCheck(plan, hyperVID)
	if !a.beginCriticalOperation() {
		return errors.New("an update is being installed")
	}
	via := "PowerShell Direct on this host"
	if target.Mode == "hostdirect" {
		via = "PowerShell Direct through " + target.Host
	}
	wait := guestAutoFixWait
	if again {
		wait = 3 * time.Minute
	}
	now := time.Now().UTC()
	a.fixups.Set(guestFixStatus{VM: vm.Name, HyperVID: hyperVID, Host: host, Via: via, State: guestFixWaiting, Message: "Waiting for Windows in " + vm.Name + " to start.", Started: now, WaitUntil: now.Add(wait)})
	go func() {
		defer a.endCriticalOperation()
		if again {
			// Fix up now: a checkpoint first, when none is kept (tcheckpoint.go).
			a.checkpointBeforeFixup(vm.Name, hyperVID, host)
		}
		a.vmwareLogFor(vm.Name, "Fixing up %s through %s once Windows answers.", vm.Name, via)
		raw, err := a.runGuestRemoteWith(target, "AutoFixup", plan, guestRemoteExtra{WaitSeconds: int(wait / time.Second), VMID: hyperVID, Started: func() {
			a.fixups.Update(vm.Name, guestFixRunning, "Windows answers; fixing up "+vm.Name+".")
		}, Waiting: func(reason string) { a.fixups.Tried(vm.Name, reason) }, LogVM: vm.Name})
		target.password = ""
		var report *guestAutoFixReport
		state := guestFixFailed
		if err == nil {
			report, state, err = guestAutoFixParse(raw)
		}
		if err == nil {
			state = guestFixStaticNotPutBack(vm, report, state)
		}
		message := ""
		if err != nil {
			message = vm.Name + " was not fixed up: " + err.Error() + ". Use Prepare and fix up for this VM (A VM on this Hyper-V host, or on the connected host)."
			a.forgetRefusedGuest(target.User, err.Error())
		} else {
			message = guestFixSummary(vm.Name, state, report)
		}
		status := guestFixStatus{VM: vm.Name, HyperVID: hyperVID, Host: host, Via: via, State: state, Message: message, Finished: time.Now().UTC()}
		if previous := a.fixups.Get(vm.Name); previous != nil {
			status.Started = previous.Started
		}
		if report != nil {
			status.Steps = report.Steps
		}
		a.fixups.Set(status)
		a.vmwareLogFor(vm.Name, "%s", message)
		if state == guestFixDone || state == guestFixWarning {
			a.markSourceAfterFixup(vm.Name)
		}
		a.cxRunAfter(vm.Name, hyperVID, state)
		if delay, ok := guestFixActivationCheckAfter(report, state); ok {
			go a.checkActivationLater(vm, hyperVID, host, status.Finished, delay)
		}
	}()
	return nil
}

// checkActivationLater checks Windows activation in a fixed-up VM once more,
// after the restart that finishes removing VMware Tools or a while after an
// activation that did not happen yet, and puts the answer on the VM's
// fix-up. It runs only the engine's activation step (every other step off),
// through the same PowerShell Direct path and held guest account; the wait
// before it is not a critical operation, so closing never waits for it.
func (a *application) checkActivationLater(vm vmMachine, hyperVID, host string, finished time.Time, delay time.Duration) {
	time.Sleep(delay)
	note := func(status, message string) bool {
		return a.fixups.WithActivation(vm.Name, finished, guestAutoFixStep{Step: guestFixActivationStep, Status: status, Message: message})
	}
	if current := a.fixups.Get(vm.Name); current == nil || !current.Finished.Equal(finished) {
		return
	}
	target, err := a.guestAutoTarget(vm, hyperVID, host)
	if err == nil && (target.User == "" || target.password == "") {
		err = errors.New("no guest account is held now")
	}
	if err != nil {
		note(guestFixStepNote, "Activation was not checked again: "+err.Error()+". Windows keeps trying to activate by itself; Prepare and fix up shows its activation.")
		return
	}
	plan, err := guestAutoFixPlan(vm, guestFixActivationOnly())
	if err != nil || !a.beginCriticalOperation() {
		return
	}
	defer a.endCriticalOperation()
	if !note(guestFixStepNote, "Checking activation again now that Windows has restarted.") {
		return
	}
	a.vmwareLogFor(vm.Name, "Checking Windows activation in %s again.", vm.Name)
	raw, err := a.runGuestRemoteWith(target, "AutoFixup", plan, guestRemoteExtra{WaitSeconds: 600, VMID: hyperVID, LogVM: vm.Name})
	target.password = ""
	var step *guestAutoFixStep
	if err == nil {
		var report *guestAutoFixReport
		if report, _, err = guestAutoFixParse(raw); err == nil {
			for index := range report.Steps {
				if report.Steps[index].Step == guestFixActivationStep {
					step = &report.Steps[index]
				}
			}
		}
	}
	if step == nil {
		reason := "the VM did not answer"
		if err != nil {
			reason = err.Error()
		}
		note(guestFixStepNote, "Activation could not be checked again ("+reason+"). Windows keeps trying to activate by itself; Prepare and fix up shows its activation.")
		a.vmwareLogFor(vm.Name, "Activation in %s could not be checked again: %s", vm.Name, reason)
		return
	}
	note(step.Status, step.Message)
	a.vmwareLogFor(vm.Name, "Activation in %s after the restart: %s", vm.Name, step.Message)
}

// guestRemoteExtra are the options only the automatic fix-up uses.
type guestRemoteExtra struct {
	WaitSeconds int
	VMID        string
	// Started is called once the guest engine starts inside the VM.
	Started func()
	// Waiting is called with Windows' answer each time the wait for the
	// VM logs a try that did not get in.
	Waiting func(reason string)
	// LogVM also writes every line to this VM's own log.
	LogVM string
}

func (a *application) runGuestRemoteWith(target guestTarget, mode string, plan []byte, extra guestRemoteExtra) (json.RawMessage, error) {
	return a.runGuestRemoteOptions(target, mode, plan, extra)
}
