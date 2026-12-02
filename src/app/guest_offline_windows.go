//go:build windows

package main

// The Windows side of Fix up without an account (guest_offline.go): the
// host scripts run here when this computer holds the VM, or on the
// connected Hyper-V host's node through PowerShell remoting.

import (
	"context"
	"errors"
	"fmt"
	"net"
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
	user, password := a.hostAccountLocked(host)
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
		a.localCluster()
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
		cause := ""
		if stage.RepairLog != "" {
			log("Windows Startup Repair's log on " + vm.Name + "'s disk (SrtTrail.txt, written " + stage.RepairAt + "):\n" + stage.RepairLog)
			if c := guestOfflineRepairCause(stage.RepairLog); c != "" {
				cause = " Windows' own repair log says why it did not start: " + c + "."
			}
		}
		if err == nil && stage.Error != "" {
			err = errors.New(stage.Error)
		}
		if err != nil {
			if stage.NoWindows {
				finish(guestFixFailed, err.Error(), nil)
			} else {
				finish(guestFixFailed, vm.Name+" was not fixed up offline: "+err.Error()+cause, nil)
			}
			return
		}
		if cause != "" {
			log(strings.TrimSpace(cause))
		}
		log("Wrote the fix-up into " + vm.Name + " (" + stage.Disk + ") and started it. Waiting for its report through Hyper-V data exchange.")
		a.fixups.Set(guestFixStatus{VM: vm.Name, HyperVID: hyperVID, Host: host, Via: guestOfflineVia, State: guestFixWaiting, Message: vm.Name + " is starting; the fix-up runs before anyone signs in and reports back here.", Started: now, WaitUntil: time.Now().UTC().Add(guestOfflineWait)})
		deadline := time.Now().Add(guestOfflineWait)
		last := ""
		for time.Now().Before(deadline) {
			a.kicks.Wait(waitKickKey("fixup", vm.Name), guestOfflinePollEvery)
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
			case poll.State == "Running" && guestOfflineStarted(poll.Value, run):
				last = fmt.Sprintf("Windows has been running for %d s; the fix-up has started inside it and has not finished yet", poll.Uptime)
			case poll.State != "Running":
				last = vm.Name + " is " + poll.State
			case !poll.KVP:
				last = "Hyper-V data exchange is not available for " + vm.Name
			default:
				last = fmt.Sprintf("Windows has been running for %d s; no report yet", poll.Uptime)
			}
			a.fixups.Tried(vm.Name, last)
		}
		finish(guestFixFailed, vm.Name+" did not report its offline fix-up within "+fmt.Sprint(int(guestOfflineWait/time.Minute))+" minutes ("+last+"). Open its console: the fix-up keeps its log in C:\\ProgramData\\Server Inventory and Migration Manager\\Guest-Migration\\Guest-Migration.log. A domain policy that turns off local Group Policy, or turned-off Data exchange, stops it. If the log shows it finished, use Mark as fixed up.", nil)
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

// guestFixFindVM finds the old VM a fix-up needs: in a tab open in
// Discovery, else in the read saved on this computer of the server the
// migration plan came from (guest_fixsource.go). It returns the message to
// show when neither has it.
func (a *application) guestFixFindVM(name string) (*vmMachine, error) {
	if vm := a.guestFixVMFor(name); vm != nil {
		return vm, nil
	}
	sources := a.plansRunner().FixSources(name)
	last := a.discoveryLastStore().Last()
	root := a.vmwareOutputRoot()
	tried := map[string]bool{}
	for _, source := range sources {
		for _, folder := range guestFixSavedFolders(last, root, source.Server, safeName(source.Server)) {
			if tried[strings.ToLower(folder)] {
				continue
			}
			tried[strings.ToLower(folder)] = true
			inventory, err := readVMwareInventoryFolder(folder)
			if err != nil || !strings.EqualFold(inventory.Server, source.Server) {
				continue
			}
			if vm := guestFixPickVM(inventory, source.VMID, name); vm != nil {
				a.vmwareLogFor(vm.Name, "Using the read of %s saved in %s for %s's network adapters and IP settings, because no tab in Discovery has it open.", inventory.Server, folder, vm.Name)
				return vm, nil
			}
		}
	}
	return nil, guestFixNotFound(strings.TrimSpace(name), sources)
}

// guestFixLocateScript says where a Hyper-V VM runs, read only: HERE when
// this computer has it, NODE <name> when this computer's failover cluster
// gives it to another node, else NOTFOUND.
func guestFixLocateScript(id string) string {
	return `$ErrorActionPreference = 'Stop'
$id = ` + vmPSQuote(id) + `
try { if (Hyper-V\Get-VM -Id $id -ErrorAction SilentlyContinue) { [Console]::Out.WriteLine('HERE'); return } } catch { }
try {
    Import-Module FailoverClusters -ErrorAction Stop
    foreach ($r in @(FailoverClusters\Get-ClusterResource -ErrorAction Stop | Where-Object { [string]$_.ResourceType -eq 'Virtual Machine' })) {
        $p = $r | FailoverClusters\Get-ClusterParameter -Name VmID -ErrorAction SilentlyContinue
        if ($p -and ([string]$p.Value) -eq $id) { [Console]::Out.WriteLine('NODE ' + [string]$r.OwnerNode.Name); return }
    }
} catch { }
[Console]::Out.WriteLine('NOTFOUND')
`
}

// guestFixHostFor works out which Hyper-V computer runs the new VM and
// makes sure this computer can reach it. A VM of this computer's cluster
// that runs on another node is reached through that node; when that node is
// not connected yet it is connected by itself with the remembered account
// or this Windows sign-in, and the fix-up carries on. Only when that cannot
// work is the message returned, with a button that connects.
func (a *application) guestFixHostFor(name, hyperVID, host string) (string, error) {
	host = strings.TrimSpace(host)
	if host != "" && !strings.EqualFold(host, a.computerName) {
		// The host recorded at the cutover may be out of date: a cluster
		// moves VMs between nodes (failover, Make room, live migration), and
		// PowerShell Direct reaches a VM only on the node it runs on now.
		if hyperVID != "" && vmHyperVHere() {
			if where, _ := a.guestLocate(hyperVID); where == "HERE" {
				a.vmwareLogFor(name, "%s now runs on this computer, not %s, so it is reached here.", name, host)
				return "", nil
			} else if node := strings.TrimSpace(strings.TrimPrefix(where, "NODE ")); strings.HasPrefix(where, "NODE ") && node != "" && vmShortHost(node) != vmShortHost(host) {
				if vmShortHost(node) == vmShortHost(a.computerName) {
					return "", nil
				}
				a.vmwareLogFor(name, "%s now runs on %s, not %s, so it is reached there.", name, node, host)
				host = node
			}
		}
		return host, a.guestFixReach(name, host)
	}
	if !vmHyperVHere() {
		return host, &userMsg{Say: "This computer is not a Hyper-V host, and " + name + "'s Hyper-V host is not known", Do: "Open this application on the Hyper-V host that runs " + name + ", or connect to that host in Move VMs"}
	}
	where, err := a.guestLocate(hyperVID)
	switch {
	case where == "HERE":
		return "", nil
	case strings.HasPrefix(where, "NODE "):
		node := strings.TrimSpace(strings.TrimPrefix(where, "NODE "))
		if node == "" || strings.EqualFold(node, a.computerName) || strings.EqualFold(vmShortHost(node), vmShortHost(a.computerName)) {
			return "", nil
		}
		a.vmwareLogFor(name, "%s runs on %s, so it is reached there.", name, node)
		return node, a.guestFixReach(name, node)
	case err != nil && where == "":
		return "", &userMsg{Say: "This computer could not look up where " + name + " runs", Do: "Try again; if it keeps failing, open this application on the Hyper-V host that runs " + name, Details: err.Error()}
	}
	return "", &userMsg{Say: name + " is not on this Hyper-V host or its cluster", Do: "Open this application on the Hyper-V host that runs " + name + ", or connect to that host in Move VMs", Fix: &userFix{Label: "Open Move VMs", Action: "tool", Tool: "movevms"}}
}

// guestLocate asks this Hyper-V host where the VM with that ID runs now:
// "HERE", "NODE <name>" (a node of this computer's cluster) or "NOTFOUND".
// It only reads.
func (a *application) guestLocate(hyperVID string) (string, error) {
	if hyperVID == "" {
		return "", errors.New("the VM's Hyper-V ID is not known")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	lines, err := a.runHostScript(ctx, "", guestFixLocateScript(hyperVID))
	cancel()
	where := ""
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "HERE" || line == "NOTFOUND" || strings.HasPrefix(line, "NODE ") {
			where = line
		}
	}
	return where, err
}

// vmShortHost is a computer's name without its domain (an address stays
// whole).
func vmShortHost(name string) string {
	name = strings.TrimSpace(name)
	if net.ParseIP(name) != nil {
		return strings.ToLower(name)
	}
	if dot := strings.Index(name, "."); dot > 0 {
		name = name[:dot]
	}
	return strings.ToLower(name)
}

// guestFixReach makes sure node is the connected Hyper-V host or one of its
// cluster nodes, connecting it by itself when nothing else is connected.
func (a *application) guestFixReach(name, node string) error {
	a.localCluster()
	a.mu.Lock()
	err := a.guestCheckHostLocked(node)
	held := a.hvRemote.info != nil
	heldHost := a.hvRemote.host
	a.mu.Unlock()
	if err == nil {
		return nil
	}
	connect := &userFix{Label: "Connect to " + node, Action: "hvconnect", Host: node}
	if held {
		return &userMsg{Say: name + " runs on " + node + ", but this computer is connected to " + heldHost + " instead", Do: "Connect to " + node + ", then try again", Fix: connect}
	}
	user, password := "", ""
	store := a.vcRememberStore()
	lastUser, recorded := a.hvRemoteLastStore().User(node)
	switch hvRemoteAutoChoice(store.Has(hvRememberKey(node)), lastUser, recorded) {
	case hvAutoRemembered:
		user, password, _, _ = store.Get(hvRememberKey(node))
	case hvAutoCurrent:
	default:
		return &userMsg{Say: name + " runs on " + node + ", which is not connected", Do: "Connect to " + node + " with the account you used last time, then try again", Fix: connect}
	}
	choice := hvAutoCurrent
	if user != "" {
		choice = hvAutoRemembered
	}
	if status, _ := a.startHVRemoteConnect(node, user, password, choice); status != 0 {
		return &userMsg{Say: name + " runs on " + node + ", which is not connected, and another step is running", Do: "Wait for it to finish, then try again", Fix: connect}
	}
	password = ""
	deadline := time.Now().Add(3 * time.Minute)
	for time.Now().Before(deadline) {
		time.Sleep(time.Second)
		a.mu.Lock()
		running := a.vmware.action == "hvconnect"
		err = a.guestCheckHostLocked(node)
		failed := a.hvRemote.message
		a.mu.Unlock()
		if err == nil {
			return nil
		}
		if !running {
			return &userMsg{Say: name + " runs on " + node + ", and this computer could not connect to it", Do: "Connect to " + node + " with an account that is an administrator there, then try again", Fix: connect, Details: failed}
		}
	}
	return &userMsg{Say: name + " runs on " + node + ", and connecting to it is taking a while", Do: "Try again in a minute", Fix: connect}
}

// planFixUpOffline says whether the migration plan named plan fixes new VMs
// up from the host when no guest account is held.
func (a *application) planFixUpOffline(plan, vmName string) bool {
	a.mu.Lock()
	runner := a.plans.runner
	a.mu.Unlock()
	return runner.FixUpOffline(plan, vmName)
}
