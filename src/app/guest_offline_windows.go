//go:build windows

package main

// The Windows side of Fix up without an account (guest_offline.go): the
// host scripts run here when this computer holds the VM, or on the
// connected Hyper-V host's node through PowerShell remoting.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

const (
	// guestOfflineWait is how long the host waits for the guest's report
	// after it started the VM.
	guestOfflineWait      = 30 * time.Minute
	guestOfflinePollEvery = 20 * time.Second
)

// runHostScript runs a generated script on the Hyper-V host: here from a
// file (the scripts are too long for a command line), or on host through
// PowerShell remoting with the connected host's account.
func (a *application) runHostScript(ctx context.Context, host, script string) ([]string, error) {
	if host == "" || strings.EqualFold(host, a.computerName) {
		runtimeRoot := filepath.Join(a.update.appDataRoot, "Runtime")
		if err := os.MkdirAll(runtimeRoot, 0700); err != nil {
			return nil, err
		}
		directory, err := os.MkdirTemp(runtimeRoot, "HostScript-")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(directory)
		path := filepath.Join(directory, "Host-Step.ps1")
		if err := os.WriteFile(path, []byte(script), 0600); err != nil {
			return nil, err
		}
		command := exec.CommandContext(ctx, powershellPath(), "-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "RemoteSigned", "-File", path)
		command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
		out, err := command.CombinedOutput()
		lines := strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n")
		if err != nil {
			if parseErr := guestOfflineParse(lines, &struct{}{}); parseErr == nil {
				return lines, nil
			}
			return lines, fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
		}
		return lines, nil
	}
	a.mu.Lock()
	user, password := a.hvRemote.user, a.hvRemote.password
	a.mu.Unlock()
	var result struct {
		Lines []string `json:"lines"`
	}
	err := a.runHVRemote(ctx, host, user, password, "Create", script, &result)
	return result.Lines, err
}

// guestOfflineReport returns the print pattern for where the script runs.
func (a *application) guestOfflineReport(host string) string {
	if host == "" || strings.EqualFold(host, a.computerName) {
		return "[Console]::Out.WriteLine(%s)"
	}
	return "Write-Output (%s)"
}

// startOfflineFixup fixes a new VM up without a guest account, in the
// background. The VM is shut down through Windows, so it is a critical
// operation until the VM runs again.
func (a *application) startOfflineFixup(vm vmMachine, hyperVID, host string) error {
	if !vmHyperVIDPattern.MatchString(hyperVID) {
		return errors.New("the new VM's Hyper-V ID is not known")
	}
	if lxIsLinux(vm) {
		return errors.New(vm.Name + " runs Linux; use A Linux machine, over SSH in Prepare and fix up")
	}
	if host == "" && !vmHyperVHere() {
		return errors.New("this computer is not a Hyper-V host")
	}
	if host != "" && !strings.EqualFold(host, a.computerName) {
		a.mu.Lock()
		err := a.guestCheckHostLocked(host)
		a.mu.Unlock()
		if err != nil {
			return err
		}
	}
	plan, err := guestAutoFixPlanWith(vm, guestAutoFixDefaults(), a.cxGuestExtra(vm, hyperVID))
	if err != nil {
		return err
	}
	plan = guestAddIdentityCheck(plan, hyperVID)
	engine, err := embeddedPayloads.ReadFile(guestEngineName)
	if err != nil {
		return err
	}
	var capture []byte
	if path, _, _ := a.guestKeptCapture(vm.Name); path != "" {
		capture, _ = os.ReadFile(path)
	}
	run := guestOfflineNewRun()
	input := guestOfflineInput{VMID: hyperVID, VMName: vm.Name, Run: run, Engine: engine, Plan: plan, Capture: capture, ShutdownMinutes: 10, Report: a.guestOfflineReport(host)}
	if err := guestOfflineCheck(input); err != nil {
		return err
	}
	if previous := a.fixups.Get(vm.Name); previous != nil && (previous.State == guestFixWaiting || previous.State == guestFixRunning) {
		return errors.New("the fix-up of " + vm.Name + " is still running")
	}
	if !a.beginCriticalOperation() {
		return errors.New("an update is being installed")
	}
	now := time.Now().UTC()
	a.fixups.Set(guestFixStatus{VM: vm.Name, HyperVID: hyperVID, Host: host, Via: guestOfflineVia, State: guestFixRunning, Message: "Shutting " + vm.Name + " down through Windows to write the fix-up onto its disk.", Started: now})
	go func() {
		defer a.endCriticalOperation()
		log := func(text string) { a.vmwareLogFor(vm.Name, "%s", text) }
		finish := func(state, message string, report *guestAutoFixReport) {
			status := guestFixStatus{VM: vm.Name, HyperVID: hyperVID, Host: host, Via: guestOfflineVia, State: state, Message: message, Started: now, Finished: time.Now().UTC()}
			if report != nil {
				status.Steps = report.Steps
			}
			a.fixups.Set(status)
			log(message)
			if state == guestFixDone || state == guestFixWarning {
				a.markSourceAfterFixup(vm.Name)
			}
			a.cxRunAfter(vm.Name, hyperVID, state)
		}
		a.checkpointBeforeFixup(vm.Name, hyperVID, host)
		log("Fixing up " + vm.Name + " without a guest account: shutting it down through Windows, writing a one-time startup fix-up onto its disk from the Hyper-V host, then starting it.")
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
		lines, err := a.runHostScript(ctx, host, guestOfflineStageScript(input))
		cancel()
		var stage guestOfflineStage
		if parseErr := guestOfflineParse(lines, &stage); parseErr != nil && err == nil {
			err = parseErr
		}
		if err == nil && stage.Error != "" {
			err = errors.New(stage.Error)
		}
		if err != nil {
			finish(guestFixFailed, vm.Name+" was not fixed up offline: "+err.Error(), nil)
			return
		}
		log("Wrote the fix-up into " + vm.Name + " (" + stage.Disk + ") and started it. Waiting for its report through Hyper-V data exchange.")
		a.fixups.Set(guestFixStatus{VM: vm.Name, HyperVID: hyperVID, Host: host, Via: guestOfflineVia, State: guestFixWaiting, Message: vm.Name + " is starting; the fix-up runs before anyone signs in and reports back here.", Started: now, WaitUntil: time.Now().UTC().Add(guestOfflineWait)})
		deadline := time.Now().Add(guestOfflineWait)
		last := ""
		for time.Now().Before(deadline) {
			time.Sleep(guestOfflinePollEvery)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			lines, err := a.runHostScript(ctx, host, guestOfflinePollScript(hyperVID, vm.Name, a.guestOfflineReport(host)))
			cancel()
			var poll guestOfflinePoll
			if err == nil {
				err = guestOfflineParse(lines, &poll)
			}
			if err != nil {
				last = err.Error()
				continue
			}
			if !poll.Found {
				finish(guestFixFailed, "The VM "+vm.Name+" with the ID the cutover recorded is no longer on the host; its offline fix-up result is unknown.", nil)
				return
			}
			report, state, message, ok := guestOfflineResult(poll.Value, run)
			if ok {
				if message != "" {
					finish(state, vm.Name+" was not fixed up offline: "+message+".", nil)
				} else {
					finish(state, guestFixSummary(vm.Name, state, report), report)
				}
				return
			}
			switch {
			case poll.State != "Running":
				last = vm.Name + " is " + poll.State
			case !poll.KVP:
				last = "Hyper-V data exchange is not available for " + vm.Name
			default:
				last = fmt.Sprintf("Windows has been running for %d s; no report yet", poll.Uptime)
			}
			a.fixups.Tried(vm.Name, last)
		}
		finish(guestFixFailed, vm.Name+" did not report its offline fix-up within "+fmt.Sprint(int(guestOfflineWait/time.Minute))+" minutes ("+last+"). Open its console: the fix-up keeps its log in C:\\ProgramData\\Server Inventory and Migration Manager\\Guest-Migration\\Guest-Migration.log. A domain policy that turns off local Group Policy, or turned-off Data exchange, stops it.", nil)
	}()
	return nil
}

// guestFixVMFor finds a VM by name in any inventory open in Discovery,
// the one shown first.
func (a *application) guestFixVMFor(name string) *vmMachine {
	a.mu.Lock()
	defer a.mu.Unlock()
	inventories := []*vmInventory{a.vmware.inventory}
	for _, c := range a.vmware.waiting() {
		inventories = append(inventories, c.inventory)
	}
	for _, inventory := range inventories {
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

// planFixUpOffline says whether the migration plan named plan fixes new VMs
// up from the host when no guest account is held.
func (a *application) planFixUpOffline(plan string) bool {
	a.mu.Lock()
	runner := a.plans.runner
	a.mu.Unlock()
	return runner.FixUpOffline(plan)
}
