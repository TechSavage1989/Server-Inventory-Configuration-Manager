//go:build windows

package main

// Runs the Linux guest fix-up (linux_fixup.go) from the page and after a
// cutover. The Linux account (user, password, the SSH host key the operator
// trusted and the address) stays in memory until Forget or exit, never in
// logs, files or the state response (user names only). A run on a VM before
// its cutover (Prepare) is what lets the fix-up after the cutover sign in by
// itself: the new VM boots from the same disk, so it answers with the same
// host key at the same static address.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

type lxAccount struct {
	User     string
	password string
	HostKey  string
	Address  string
	Port     int
}

type lxRunView struct {
	Key        string             `json:"key"`
	VM         string             `json:"vm,omitempty"`
	Address    string             `json:"address"`
	Mode       string             `json:"mode"`
	ModeTitle  string             `json:"modeTitle"`
	State      string             `json:"state"`
	Message    string             `json:"message"`
	Steps      []guestAutoFixStep `json:"steps,omitempty"`
	Restarting bool               `json:"restarting,omitempty"`
	Started    time.Time          `json:"started"`
	Finished   time.Time          `json:"finished,omitempty"`
}

type lxAccountView struct {
	Key     string `json:"key"`
	User    string `json:"user"`
	Address string `json:"address"`
	HostKey string `json:"hostKey"`
}

type lxStateResponse struct {
	Accounts []lxAccountView `json:"accounts"`
	Runs     []lxRunView     `json:"runs"`
}

// linuxFixRuntime is the page's Linux fix-up state; a.mu guards it.
type linuxFixRuntime struct {
	accounts map[string]lxAccount
	runs     map[string]*lxRunView
}

func lxKey(vm, address string) string {
	if strings.TrimSpace(vm) != "" {
		return "vm:" + strings.ToLower(strings.TrimSpace(vm))
	}
	return "host:" + strings.ToLower(strings.TrimSpace(address))
}

func (a *application) lxStateLocked() lxStateResponse {
	state := lxStateResponse{Accounts: []lxAccountView{}, Runs: []lxRunView{}}
	for key, account := range a.linuxFix.accounts {
		state.Accounts = append(state.Accounts, lxAccountView{Key: key, User: account.User, Address: account.Address, HostKey: account.HostKey})
	}
	for _, run := range a.linuxFix.runs {
		copied := *run
		copied.Steps = append([]guestAutoFixStep(nil), run.Steps...)
		state.Runs = append(state.Runs, copied)
	}
	sort.Slice(state.Accounts, func(i, j int) bool { return state.Accounts[i].Key < state.Accounts[j].Key })
	sort.Slice(state.Runs, func(i, j int) bool { return state.Runs[i].Started.After(state.Runs[j].Started) })
	return state
}

func (a *application) lxSetRun(run lxRunView) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.linuxFix.runs == nil {
		a.linuxFix.runs = map[string]*lxRunView{}
	}
	copied := run
	a.linuxFix.runs[run.Key] = &copied
}

func (a *application) lxUpdateRun(key string, change func(*lxRunView)) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if run := a.linuxFix.runs[key]; run != nil {
		change(run)
	}
}

// lxFindVM finds a VM by name in the inventories open in Discovery, the one
// on screen first.
func (a *application) lxFindVM(name string) *vmMachine {
	a.mu.Lock()
	defer a.mu.Unlock()
	if strings.TrimSpace(name) == "" {
		return nil
	}
	for _, inventory := range a.vmware.inventories() {
		if inventory == nil {
			continue
		}
		for index := range inventory.VMs {
			if strings.EqualFold(inventory.VMs[index].Name, strings.TrimSpace(name)) {
				vm := inventory.VMs[index]
				return &vm
			}
		}
	}
	return nil
}

var lxHostPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.:-]{0,252}$`)

func (a *application) handleLinuxFix(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	fail := func(status int, message string) {
		writeJSON(response, status, map[string]any{"ok": false, "error": message})
	}
	if request.Method == http.MethodGet {
		a.mu.Lock()
		state := a.lxStateLocked()
		a.mu.Unlock()
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "linuxFix": state})
		return
	}
	var input struct {
		Action         string `json:"action"`
		VM             string `json:"vm"`
		Address        string `json:"address"`
		Port           int    `json:"port"`
		User           string `json:"user"`
		Password       string `json:"password"`
		HostKey        string `json:"hostKey"`
		Mode           string `json:"mode"`
		Disk           string `json:"disk"`
		RemoveTools    bool   `json:"removeTools"`
		InstallDaemons bool   `json:"installDaemons"`
		Restart        bool   `json:"restart"`
		Confirm        string `json:"confirm"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	input.VM, input.Address, input.User = strings.TrimSpace(input.VM), strings.TrimSpace(input.Address), strings.TrimSpace(input.User)
	key := lxKey(input.VM, input.Address)
	switch input.Action {
	case "forget":
		a.mu.Lock()
		delete(a.linuxFix.accounts, key)
		a.mu.Unlock()
		writeJSON(response, http.StatusOK, map[string]any{"ok": true})
		return
	case "run":
	default:
		fail(http.StatusBadRequest, "Unknown action.")
		return
	}
	if !lxHostPattern.MatchString(input.Address) {
		fail(http.StatusBadRequest, "Type the Linux machine's address or DNS name.")
		return
	}
	if input.Port < 0 || input.Port > 65535 {
		fail(http.StatusBadRequest, "The SSH port is not valid.")
		return
	}
	options := lxFixupOptions{Mode: input.Mode, VM: input.VM, Disk: strings.TrimSpace(input.Disk), RemoveTools: input.RemoveTools, InstallDaemons: input.InstallDaemons, Restart: input.Restart}
	vm := a.lxFindVM(input.VM)
	if vm != nil {
		options.VM = vm.Name
		if options.Mode != lxModeUndo {
			options.NICs = lxNICsFor(*vm, nil)
		}
	}
	if err := options.validate(); err != nil {
		fail(http.StatusBadRequest, strings.ToUpper(err.Error()[:1])+err.Error()[1:]+".")
		return
	}
	expected := input.Address
	if input.VM != "" {
		expected = input.VM
	}
	if lxModeChanges(options.Mode) && !strings.EqualFold(strings.TrimSpace(input.Confirm), expected) {
		fail(http.StatusBadRequest, "Confirm the fix-up of "+expected+" first.")
		return
	}
	a.mu.Lock()
	held := a.linuxFix.accounts[key]
	if run := a.linuxFix.runs[key]; run != nil && (run.State == guestFixRunning || run.State == guestFixWaiting) {
		a.mu.Unlock()
		fail(http.StatusConflict, "A fix-up of "+expected+" is still running.")
		return
	}
	a.mu.Unlock()
	target := replSSHTarget{Host: input.Address, Port: input.Port, User: input.User, Password: input.Password, HostKey: strings.TrimSpace(input.HostKey)}
	if target.Password == "" && strings.EqualFold(held.User, target.User) && strings.EqualFold(held.Address, target.Host) {
		target.Password = held.password
	}
	if target.HostKey == "" && strings.EqualFold(held.Address, target.Host) {
		target.HostKey = held.HostKey
	}
	if target.Password == "" || len(target.Password) > 1024 {
		fail(http.StatusBadRequest, "Type the account's password.")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	client, err := replSSHDial(ctx, target)
	cancel()
	if err != nil {
		var untrusted *replUntrustedHostKey
		if errors.As(err, &untrusted) {
			writeJSON(response, http.StatusOK, map[string]any{"ok": false, "error": err.Error(), "hostKey": untrusted.Fingerprint, "changed": untrusted.Changed})
			return
		}
		fail(http.StatusBadGateway, replSSHScrub(err.Error(), target.Password))
		return
	}
	critical := lxModeChanges(options.Mode)
	if critical && !a.beginCriticalOperation() {
		client.Close()
		fail(http.StatusConflict, "An update is being installed.")
		return
	}
	a.mu.Lock()
	if a.linuxFix.accounts == nil {
		a.linuxFix.accounts = map[string]lxAccount{}
	}
	a.linuxFix.accounts[key] = lxAccount{User: target.User, password: target.Password, HostKey: target.HostKey, Address: target.Host, Port: target.Port}
	a.mu.Unlock()
	now := time.Now().UTC()
	a.lxSetRun(lxRunView{Key: key, VM: options.VM, Address: target.Host, Mode: options.Mode, ModeTitle: lxModeTitle[options.Mode], State: guestFixRunning, Message: lxModeTitle[options.Mode] + ": running on " + target.Host + ".", Started: now})
	fixup := options.VM != "" && (options.Mode == lxModeFixup || options.Mode == lxModeOffline)
	if fixup {
		a.fixups.Set(guestFixStatus{VM: options.VM, Via: "SSH to " + target.Host, State: guestFixRunning, Message: "Fixing up " + options.VM + " over SSH.", Started: now})
	}
	go func() {
		if critical {
			defer a.endCriticalOperation()
		}
		defer client.Close()
		a.lxRunOn(client, target, key, options, fixup)
	}()
	writeJSON(response, http.StatusAccepted, map[string]any{"ok": true})
}

// lxRunOn runs one fix-up on a connected machine, keeping the page's run,
// the VM's log and (for a fix-up) the VM's fix-up status up to date.
func (a *application) lxRunOn(client *ssh.Client, target replSSHTarget, key string, options lxFixupOptions, fixup bool) {
	logName := options.VM
	if logName == "" {
		logName = target.Host
	}
	a.vmwareLogFor(logName, "Linux fix-up (%s) of %s over SSH as %s.", lxModeTitle[options.Mode], target.Host, target.User)
	ctx, cancel := context.WithTimeout(context.Background(), lxFixupLimit)
	defer cancel()
	result, err := lxRun(ctx, client, target, options, func(step guestAutoFixStep) {
		a.vmwareLogFor(logName, "%s: %s: %s", step.Step, step.Status, step.Message)
		a.lxUpdateRun(key, func(run *lxRunView) {
			run.Steps = append(run.Steps, step)
			run.Message = step.Step + ": " + step.Message
		})
		if fixup {
			a.fixupAddStep(options.VM, step)
		}
	}, func(line string) { a.vmwareLogFor(logName, "%s", line) })
	state, message := result.State, result.Message
	if err != nil {
		state, message = guestFixFailed, logName+": "+strings.ToLower(lxModeTitle[options.Mode])+" did not run: "+replSSHScrub(err.Error(), target.Password)
	}
	a.vmwareLogFor(logName, "%s", message)
	a.lxUpdateRun(key, func(run *lxRunView) {
		run.State, run.Message, run.Finished, run.Restarting = state, message, time.Now().UTC(), result.Restarting
		run.Steps = result.Steps
	})
	if fixup {
		status := guestFixStatus{VM: options.VM, Via: "SSH to " + target.Host, State: state, Message: message, Steps: result.Steps, Finished: time.Now().UTC()}
		if previous := a.fixups.Get(options.VM); previous != nil {
			status.Started, status.HyperVID, status.Host = previous.Started, previous.HyperVID, previous.Host
		}
		a.fixups.Set(status)
		if state == guestFixDone || state == guestFixWarning {
			a.markSourceAfterFixup(options.VM)
		}
		// The cutover actions that follow the fix-up (rule 119); only steps
		// still pending run, so a second fix-up does not repeat them.
		a.cxRunAfter(options.VM, status.HyperVID, state)
	}
}

// fixupAddStep adds one finished step to a running fix-up's status.
func (a *application) fixupAddStep(vm string, step guestAutoFixStep) {
	current := a.fixups.Get(vm)
	if current == nil {
		return
	}
	updated := *current
	updated.Steps = append(append([]guestAutoFixStep(nil), current.Steps...), step)
	updated.Message = step.Step + ": " + step.Message
	a.fixups.Set(updated)
}

// startLinuxAfterCutover starts the fix-up of a Linux VM after its cutover,
// over SSH with the account held from an earlier run on that VM (Prepare).
func (a *application) startLinuxAfterCutover(vm vmMachine, hyperVID, host string, started bool) string {
	key := lxKey(vm.Name, "")
	a.mu.Lock()
	account, held := a.linuxFix.accounts[key]
	a.mu.Unlock()
	nics := lxNICsFor(vm, nil)
	now := time.Now().UTC()
	skip := func(why string) string {
		a.fixups.Set(guestFixStatus{VM: vm.Name, HyperVID: hyperVID, Host: host, Via: "SSH", State: guestFixSkipped, Message: why, Started: now, Finished: now})
		a.vmwareLogFor(vm.Name, "%s", why)
		// The cutover actions after the fix-up (DNS, the script) still run.
		go a.cxRunAfter(vm.Name, hyperVID, guestFixSkipped)
		return why
	}
	switch {
	case !started:
		return skip("The new VM was left off, so it was not fixed up. Start it, then fix it up in Prepare and fix up (Linux machine over SSH).")
	case !held || account.password == "" || account.HostKey == "":
		return skip(vm.Name + " runs Linux and no Linux account was used for it before the cutover, so it was not fixed up. In Prepare and fix up, run Fix up after the cutover over SSH (or Prepare before the next cutover, so this runs by itself).")
	}
	address := account.Address
	if first := lxFirstAddress(nics); first != "" && address == "" {
		address = first
	}
	target := replSSHTarget{Host: address, Port: account.Port, User: account.User, Password: account.password, HostKey: account.HostKey}
	options := lxFixupOptions{Mode: lxModeFixup, VM: vm.Name, NICs: nics, RemoveTools: true, InstallDaemons: true, Restart: true}
	if err := options.validate(); err != nil {
		return skip(vm.Name + " was not fixed up: " + err.Error() + ".")
	}
	if !a.beginCriticalOperation() {
		return skip(vm.Name + " was not fixed up: an update is being installed.")
	}
	a.fixups.Set(guestFixStatus{VM: vm.Name, HyperVID: hyperVID, Host: host, Via: "SSH to " + address, State: guestFixWaiting, Message: "Waiting for Linux in " + vm.Name + " to answer on SSH at " + address + ".", Started: now, WaitUntil: now.Add(lxFixupWait)})
	a.lxSetRun(lxRunView{Key: key, VM: vm.Name, Address: address, Mode: lxModeFixup, ModeTitle: lxModeTitle[lxModeFixup], State: guestFixWaiting, Message: "Waiting for " + vm.Name + " to answer on SSH.", Started: now})
	go func() {
		defer a.endCriticalOperation()
		a.vmwareLogFor(vm.Name, "Fixing up %s over SSH at %s once Linux answers.", vm.Name, address)
		ctx, cancel := context.WithTimeout(context.Background(), lxFixupWait+time.Minute)
		client, err := lxDialUntil(ctx, target, lxFixupWait, lxFixupRetry, func(answer string) { a.fixups.Tried(vm.Name, answer) }, func(d time.Duration) { a.kicks.Wait(waitKickKey("fixup", vm.Name), d) })
		cancel()
		if err != nil {
			message := vm.Name + " was not fixed up: " + replSSHScrub(err.Error(), target.Password) + ". Fix it up in Prepare and fix up (Linux machine over SSH), or offline on a helper computer."
			a.fixups.Update(vm.Name, guestFixFailed, message)
			a.lxUpdateRun(key, func(run *lxRunView) { run.State, run.Message, run.Finished = guestFixFailed, message, time.Now().UTC() })
			a.vmwareLogFor(vm.Name, "%s", message)
			a.cxRunAfter(vm.Name, hyperVID, guestFixFailed)
			return
		}
		defer client.Close()
		a.fixups.Update(vm.Name, guestFixRunning, "Linux answers; fixing up "+vm.Name+".")
		a.lxUpdateRun(key, func(run *lxRunView) { run.State = guestFixRunning })
		a.lxRunOn(client, target, key, options, true)
	}()
	return fmt.Sprintf("Fixing up %s over SSH at %s once Linux answers.", vm.Name, address)
}
