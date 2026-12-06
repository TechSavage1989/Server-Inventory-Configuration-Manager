//go:build windows

package main

// Migration plans on the Hyper-V host (see movebatch.go): the target that
// copies and creates VMs on this computer, and /api/plans.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type mbRuntime struct {
	runner  *mbRunner
	loadErr string
	// testing is set while a test VM is made or removed.
	testing bool
	// copying is what a sweep copies or cuts over now (nil when idle). It
	// does not hold the VMware action, so Discovery reads and collections
	// still run; steps that change VMs or the session wait for it.
	copying *mbClaim
}

// startPlans loads the plans and starts their scheduler, so scheduled
// copies and cutovers run whether or not the tool is open.
func (a *application) startPlans() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.plans.runner != nil {
		return
	}
	// The cluster this computer belongs to, so steps that reach a plan's
	// VM on another node accept it after a restart (local_cluster_windows.go).
	go a.localCluster()
	if a.update.appDataRoot != "" {
		if err := a.fixups.Open(filepath.Join(a.vmwareRoot(), "fixups.json")); err != nil {
			a.appendVMwareLogLocked(uiLogStamp(time.Now()) + " The saved fix-up results could not be read: " + err.Error())
		}
	}
	a.fixups.OnEnded(func(f guestFixStatus) {
		result := map[string]string{guestFixDone: vmActionDone, guestFixWarning: vmActionDone, guestFixFailed: vmActionFailed}[f.State]
		text := f.Message
		if f.State == guestFixWarning {
			text = "Finished with steps to check. " + text
		}
		a.vmLogFiles().Act(vmAction{VM: f.VM, Action: "Fix up", By: "Application", Result: result, Text: text})
		go a.startRoleChecksAfterFixup(f)
		// The first-start checkpoint may be removed now (tcheckpoint_cleanup.go).
		a.kicks.Kick(waitKickKey(tcKickSweep, ""))
	})
	if a.update.appDataRoot != "" {
		if err := a.roleChecks.Open(filepath.Join(a.vmwareRoot(), "role-checks.json")); err != nil {
			a.appendVMwareLogLocked(uiLogStamp(time.Now()) + " The saved role checks could not be read: " + err.Error())
		}
	}
	runner := newMBRunner(filepath.Join(a.vmwareRoot(), "migration-plans.json"), &mbHostTarget{a: a})
	runner.log = func(text string) { a.vmwareLog("Plan: %s", text) }
	runner.logVM = func(vm, text string) { a.vmLogFiles().Write(vm, text) }
	runner.act = func(vm, plan, result, text string) {
		a.vmLogFiles().Act(vmAction{VM: vm, Action: "Cutover", By: "Migration plan", Result: result, Text: text, Where: plan})
	}
	runner.ready = a.mbReady
	runner.wake = func(plan *mbPlan) {
		if mbRemote(plan) {
			a.notePlanHostWaiting(plan.Settings.RemoteHost)
			a.connectPlanHostAgain(plan.Settings.RemoteHost, true)
		}
	}
	runner.guard = a.prodGuard
	runner.hooks = &cxPlanHooks{a: a}
	runner.onAgain = func(vm string) { a.fixups.Forget(vm) }
	if a.update.appDataRoot != "" {
		if err := a.cutovers.Open(filepath.Join(a.vmwareRoot(), "cutover-actions.json")); err != nil {
			a.appendVMwareLogLocked(uiLogStamp(time.Now()) + " The saved cutover actions could not be read: " + err.Error())
		}
	}
	runner.locate = func(plan *mbPlan, vm *mbVM) pgSlotKeys {
		_, m, err := (&mbHostTarget{a: a}).machine(plan, vm)
		if err != nil {
			return pgSlotKeys{}
		}
		target := a.computerName
		if mbRemote(plan) {
			target = plan.Settings.Node
			if target == "" {
				target = plan.Settings.RemoteHost
			}
		}
		return pgSlotKeysFor(m, target)
	}
	runner.claim = func(claim mbClaim) (func(), string) {
		if !a.beginCriticalOperation() {
			return nil, "An update is being installed."
		}
		a.mu.Lock()
		reason := a.planCopyRefusalLocked()
		if reason == "" {
			a.plans.copying = &claim
		}
		a.mu.Unlock()
		if reason != "" {
			a.endCriticalOperation()
			return nil, reason
		}
		return func() {
			a.mu.Lock()
			a.plans.copying = nil
			a.mu.Unlock()
			a.endCriticalOperation()
		}, ""
	}
	runner.reclaim = func(claim mbClaim) {
		a.mu.Lock()
		if a.plans.copying != nil {
			a.plans.copying = &claim
		}
		a.mu.Unlock()
	}
	if err := runner.Load(); err != nil {
		a.plans.loadErr = err.Error()
	}
	a.plans.runner = runner
	if a.update.appDataRoot != "" {
		go a.catchUpPlanRollbacks(runner)
	}
	go runner.Loop(context.Background())
	go a.runVCAutoSignIn()
	go a.runOldVMChecks()
	go a.runTargetCheckpoints()
}

// catchUpPlanRollbacks marks plan VMs rolled back before the plan kept
// rollbacks (rule 127), so they no longer show Cut over.
func (a *application) catchUpPlanRollbacks(runner *mbRunner) {
	a.mu.Lock()
	a.rbStoreLocked()
	list := append([]rbRecord(nil), a.rollback.list...)
	a.mu.Unlock()
	for _, name := range runner.CatchUpRollbacks(list) {
		a.vmwareLog("%s was rolled back earlier; its migration plan now shows it as rolled back.", name)
	}
	a.fillPlanNewVMIDs(runner, list)
}

// fillPlanNewVMIDs gives cut-over plan VMs with no new VM ID recorded the
// one their cutover's rollback record (newest first, not rolled back) or
// their fix-up kept, so their consoles open from every list.
func (a *application) fillPlanNewVMIDs(runner *mbRunner, list []rbRecord) {
	find := func(planName, vmName string) (mbNewVMRef, bool) {
		var best *rbRecord
		for i := range list {
			rec := &list[i]
			if rec.New.Kind != "hyperv" || rec.New.ID == "" || !strings.EqualFold(rec.Plan, planName) ||
				!(strings.EqualFold(rec.Name, vmName) || strings.EqualFold(rec.New.Name, vmName)) ||
				rec.State == rbStateDone || rec.State == rbStatePartial {
				continue
			}
			if best == nil || rec.CutoverAt.After(best.CutoverAt) {
				best = rec
			}
		}
		if best != nil {
			return mbNewVMRef{ID: best.New.ID, From: "its cutover's rollback record"}, true
		}
		if fix := a.fixups.Get(vmName); fix != nil && fix.HyperVID != "" {
			return mbNewVMRef{ID: fix.HyperVID, From: "its fix-up"}, true
		}
		return mbNewVMRef{}, false
	}
	for _, name := range runner.FillNewVMIDs(find) {
		a.vmwareLog("%s: the new Hyper-V VM's ID was recorded again, so its console opens from Migration plans and All jobs and servers.", name)
	}
}

// mbReady says why a plan's work cannot run now, or "".
func (a *application) mbReady(plan *mbPlan) string {
	if mbRemote(plan) {
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.mbRemoteReadyLocked(plan)
	}
	if !vmHyperVHere() {
		return "This computer is not a Hyper-V host. Migration plans run on the Hyper-V host that will run the VMs."
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	inventory := a.vmware.inventoryFor(plan.Server)
	if inventory == nil {
		return "Read " + plan.Server + " in Discovery to let this plan copy." + a.vcRememberHint(plan.Server)
	}
	if _, signedIn := a.vmware.vsphereSignIn(plan.Server); !strings.EqualFold(inventory.ServerType, hypervServerType) && !signedIn {
		return "Sign in to " + plan.Server + " in Discovery again: the password is kept only while the application runs." + a.vcRememberHint(plan.Server)
	}
	if a.installing || a.closing {
		return "The application is closing or installing an update."
	}
	return ""
}

type mbHostTarget struct{ a *application }

// machine finds the plan VM in the live inventory, by ID and name.
func (t *mbHostTarget) machine(plan *mbPlan, vm *mbVM) (*vmInventory, vmMachine, error) {
	a := t.a
	if vm.bootTest {
		m, err := a.diagMachine(plan, vm)
		return nil, m, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	inventory := a.vmware.inventoryFor(plan.Server)
	if inventory == nil {
		return nil, vmMachine{}, errors.New("the inventory of " + plan.Server + " is not open")
	}
	for _, m := range inventory.VMs {
		if m.ID == vm.ID {
			if m.Name != vm.Name {
				return nil, vmMachine{}, fmt.Errorf("the VM with this ID is now called %q; take it out of the plan and add it again", m.Name)
			}
			return inventory, m, nil
		}
	}
	return nil, vmMachine{}, errors.New("the VM was not found when its server was last read; read the server again in Discovery")
}

// MemoryNeedMB is the memory the new VM is given (the source's, as
// vmHyperVPlanFor sets it).
func (t *mbHostTarget) MemoryNeedMB(plan *mbPlan, vm *mbVM) (int64, error) {
	_, m, err := t.machine(plan, vm)
	if err != nil {
		return 0, err
	}
	m, _ = mbSized(m, vm.Size)
	return int64(m.MemoryMB), nil
}

func (t *mbHostTarget) Check(plan *mbPlan, vm *mbVM) error {
	_, m, err := t.machine(plan, vm)
	if err != nil {
		return err
	}
	if role := vmInfrastructureRole(m); role != "" || m.Template {
		return errors.New("this VM is not moved")
	}
	if mbRemote(plan) {
		if err := t.remoteCheck(plan, vm, m); err != nil {
			return err
		}
	}
	if vmDisksEncrypted(m) {
		return errors.New("the VM's disks are encrypted; decrypt it first (Decrypt in New migration's Review, or Prepare on VMware in Move VMs)")
	}
	if r := assessVM(m, vmTargetHyperV, time.Now()); r.Status == vmStatusBlocked {
		reason := ""
		for _, f := range r.Findings {
			if f.Severity == vmSeverityBlocker && !(f.Code == "rdm-physical" && mbLeavesRDM(vm)) {
				reason = f.Message
				break
			}
		}
		if reason != "" {
			return errors.New(reason + " (see its details in Discovery)")
		}
	}
	return nil
}

func (t *mbHostTarget) copyFolder(plan *mbPlan, vm *mbVM) string {
	if vm.CopyFolder != "" {
		return vm.CopyFolder
	}
	root := plan.Settings.CopyRoot
	if root == "" {
		t.a.mu.Lock()
		root = t.a.vmwareCopyRootLocked()
		t.a.mu.Unlock()
	}
	return filepath.Join(root, safeName(vm.Name))
}

func (t *mbHostTarget) Round(ctx context.Context, plan *mbPlan, vm *mbVM, cutover bool, throttle *vmThrottle, progress func(string, vmCopyProgress), log func(string)) (*vmMoveResult, error) {
	a := t.a
	ctx = vmWithPlan(vmWithPoints(ctx, a.pointOptionsFor(plan.Settings.Points, log)), plan.ID)
	inventory, m, err := t.machine(plan, vm)
	if err != nil {
		return nil, err
	}
	if mbRemote(plan) {
		return t.remoteRound(ctx, plan, vm, inventory, m, cutover, throttle, progress, log)
	}
	ctx = vmWithLeavePhysicalRDM(ctx, mbLeavesRDM(vm))
	folder := t.copyFolder(plan, vm)
	if !filepath.IsAbs(folder) || (migrateProtectedFolder(folder) != "" && !vmHostDefaultAllowed(folder)) {
		return nil, errors.New("choose a full path for the copied disks outside Windows, Program Files and profile folders")
	}
	if mbSettingsFor(plan.Settings, vm).Cluster && (!vmOnClusterStorage(folder) || (plan.Settings.VMFolder != "" && !vmOnClusterStorage(plan.Settings.VMFolder))) {
		return nil, errors.New("a highly available VM must keep its disks and configuration on a Cluster Shared Volume (" + vmClusterStorageRoot() + "\\...)")
	}
	if !vm.Seeded && m.UsedBytes > 0 {
		need := uint64(float64(m.UsedBytes)*1.05) + 1<<30
		if have := vmFolderBytes(folder); have < need {
			need -= have
			if free, _, ok := vmFreeSpace(folder); ok && free < need {
				return nil, fmt.Errorf("there is not enough free space in %s: about %s is needed and %s is free", folder, vmFormatBytes(int64(need)), vmFormatBytes(int64(free)))
			}
		}
	}
	vm.CopyFolder = folder
	a.mu.Lock()
	connect := a.vmware.connectFor(plan.Server)
	a.mu.Unlock()
	board, prefix := a.moveProgress(ctx, m, folder)
	result, err := a.runMoveRound(ctx, inventory, m, connect,
		vmMoveRequest{VMID: m.ID, Name: m.Name, Datacenter: m.Datacenter, CopyFolder: folder, Quiesce: mbSettingsFor(plan.Settings, vm).Quiesce, Cutover: cutover, EjectMedia: mbSettingsFor(plan.Settings, vm).EjectMedia,
			RecordFolder: filepath.Join(a.vmwareRoot(), safeName(strings.ToLower(plan.Server)), "Move"), Throttle: throttle, Stage: vmStageFrom(ctx),
			Progress: func(disk string, p vmCopyProgress) { board(disk, p); progress(disk, p) }}, log)
	a.copyTransfers().EndRunning(prefix, err, errors.Is(err, context.Canceled), err == nil && cutover)
	if result != nil && result.ShutDown {
		a.mu.Lock()
		a.vmware.markVMPoweredOff(m.ID)
		a.vmware.inventorySerial++
		a.mu.Unlock()
	}
	return result, err
}

func (t *mbHostTarget) Create(ctx context.Context, plan *mbPlan, vm *mbVM, result *vmMoveResult, log func(string)) (string, []string, error) {
	a := t.a
	inventory, m, err := t.machine(plan, vm)
	if err != nil {
		return "", nil, err
	}
	if mbRemote(plan) {
		return t.remoteCreate(ctx, plan, vm, inventory, m, result, log)
	}
	a.mu.Lock()
	switches, networks := vmMoveNetworkMap(inventory, a.vmware.planFor(plan.Server))
	signIn := a.vmware.connectFor(plan.Server)
	server, user, password, thumbprint := signIn.Server, signIn.User, signIn.Password, signIn.Thumbprint
	a.mu.Unlock()
	switches, switchNotes := vmAutoSwitches(switches, m, vmHostSwitches())
	for _, note := range switchNotes {
		log(note)
	}
	hyperV, err := mbHyperVPlanFor(m, vm, networks, vmHyperVOptions{Folder: plan.Settings.VMFolder, Disks: result.Disks, Switches: switches, KeepMAC: mbSettingsFor(plan.Settings, vm).KeepMAC, Start: mbSettingsFor(plan.Settings, vm).StartVMs, ClusterRole: mbSettingsFor(plan.Settings, vm).Cluster, KeepIdentity: !mbSettingsFor(plan.Settings, vm).NewIdentity, KeepTimeSync: mbSettingsFor(plan.Settings, vm).KeepTimeSync, Checkpoint: a.checkpointNewVMsFor(plan.Settings.Points),
		LeavePhysicalRDM: mbLeavesRDM(vm), PassThrough: vm.PassThrough})
	if err != nil {
		return "", nil, err
	}
	hyperV.Notes = "Moved by the migration plan " + plan.Name + " in Server Inventory and Migration Manager."
	for _, warning := range hyperV.Warnings {
		log(warning)
	}
	// A VM whose copies are on a Cluster Shared Volume may start on another
	// node of this computer's cluster (placement chose it): it is created
	// there with this computer's own Windows account (one hop).
	node := ""
	if vm.StartedOn != "" && !mbSameNode(vm.StartedOn, a.computerName) {
		if !localClusterHas(a.localCluster(), vm.StartedOn) {
			return "", nil, errors.New(vm.StartedOn + " is not a node of this computer's failover cluster; choose where it starts again")
		}
		node = vm.StartedOn
	}
	var id string
	if node == "" {
		log("Creating the Hyper-V VM " + m.Name + ".")
		id, err = vmCreateHyperVVM(hyperV)
	} else {
		log("Creating the Hyper-V VM " + m.Name + " on " + node + ".")
		hyperV.Remote = true
		var created struct {
			Lines []string `json:"lines"`
		}
		if err = a.runHVRemote(ctx, node, "", "", "Create", hyperV.Script(), &created); err == nil {
			id, err = hvRemoteCreatedID(created.Lines, hyperV)
		}
	}
	if err != nil {
		return "", nil, err
	}
	notes := []string{}
	if hyperV.ClusterResult != "" {
		notes = append(notes, hyperV.ClusterResult)
	}
	if node != "" {
		notes = append(notes, "Created on "+node+".")
	}
	notes = append(notes, hyperV.CreationNotes(id, filepath.Join(a.vmwareRoot(), safeName(strings.ToLower(plan.Server)), "Move"))...)
	a.cxBeginAfterCutover(plan, m, id, node, filepath.Join(a.vmwareRoot(), safeName(strings.ToLower(plan.Server)), "Move"))
	notes = append(notes, a.recordFirstStartCheckpoint(hyperV, id, node)...)
	notes = append(notes, a.afterCutover(ctx, m, id, node, mbSettingsFor(plan.Settings, vm).StartVMs, mbSettingsFor(plan.Settings, vm).DisconnectSource, mbSettingsFor(plan.Settings, vm).KeepSourceName, mbSettingsFor(plan.Settings, vm).FixUp,
		vmConnectOptions{Server: server, User: user, Password: password, Thumbprint: thumbprint, UserAgent: displayName + " " + appVersion, AppVersion: appVersion},
		filepath.Join(a.vmwareRoot(), safeName(strings.ToLower(plan.Server)), "Move"), plan.Name, log)...)
	return id, notes, nil
}

func mbTestName(vm *mbVM) string {
	if vm.bootTest {
		return mbBootTestName(vm)
	}
	return vm.Name + "-TEST"
}

func (t *mbHostTarget) StartTest(ctx context.Context, plan *mbPlan, vm *mbVM, log func(string)) (*mbTest, error) {
	_, m, err := t.machine(plan, vm)
	if err != nil {
		return nil, err
	}
	if vm.CopyFolder == "" || len(vm.Disks) == 0 {
		return nil, errors.New("the VM has no finished copy yet")
	}
	if mbRemote(plan) {
		return t.remoteStartTest(ctx, plan, vm, m, log)
	}
	name := mbTestName(vm)
	testRoot := filepath.Join(vm.CopyFolder, "Test cutovers")
	var built []string
	if !vm.testPoint.IsZero() {
		var err error
		if built, err = mbBuildPointChildren(vm, testRoot, name, func(disk string) (string, error) { return disk, nil }, func(local string) (string, error) { return local, nil }, log); err != nil {
			return nil, err
		}
	}
	copies, children := []string{}, []string{}
	for index, disk := range vm.Disks {
		if !strings.EqualFold(filepath.Dir(disk), vm.CopyFolder) {
			return nil, fmt.Errorf("%s is not in the VM's copy folder", disk)
		}
		copies = append(copies, filepath.Base(disk))
		children = append(children, filepath.Join(testRoot, name, fmt.Sprintf("test-%d-%s", index, filepath.Base(disk))))
	}
	switches := map[string]string{}
	for _, nic := range m.NICs {
		switches[nic.Network] = mbTestSwitch(plan, vm)
	}
	hyperV, err := mbHyperVPlanFor(m, vm, nil, vmHyperVOptions{Folder: testRoot, Disks: children, Switches: switches, Start: true, LeavePhysicalRDM: mbLeavesRDM(vm)})
	if err != nil {
		return nil, err
	}
	hyperV.Name = name
	hyperV.Notes = "Test cutover from the migration plan " + plan.Name + ". Ending the test in Server Inventory and Migration Manager removes this VM and its test disks; the copies are not changed."
	for index := range hyperV.Adapters {
		hyperV.Adapters[index].VLAN, hyperV.Adapters[index].MAC = 0, ""
	}
	mbPlainBootTest(hyperV, plan, vm)
	test := &mbTest{Name: name, Folder: vm.CopyFolder, Copies: copies, Children: children, Started: time.Now().UTC()}
	log("Making the test VM " + name + " on differencing disks.")
	out, err := vmRunPowerShell(replFailoverScriptWith(hyperV, vm.CopyFolder, copies, children, built != nil))
	if err != nil {
		// The test disks may exist: keep the record so End test removes them.
		return test, errors.New("the test VM was not made: " + err.Error() + ". End the test to remove what was made")
	}
	id := strings.TrimSpace(out[strings.LastIndexAny(out, "\r\n")+1:])
	if !vmHyperVIDPattern.MatchString(id) {
		return test, errors.New("Hyper-V did not return the test VM's ID: " + out + ". End the test to remove what was made")
	}
	test.VMID = id
	return test, nil
}

func (t *mbHostTarget) EndTest(ctx context.Context, plan *mbPlan, vm *mbVM, log func(string)) error {
	if mbRemote(plan) {
		return t.remoteEndTest(ctx, plan, vm, log)
	}
	test := vm.Test
	script := mbEndTestScript(test)
	log("Removing the test VM " + test.Name + " and its test disks.")
	if _, err := vmRunPowerShell(script); err != nil {
		return errors.New("the test VM was not removed: " + err.Error())
	}
	return nil
}

func (a *application) mbRunner() (*mbRunner, string) {
	a.startPlans()
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.plans.runner, a.plans.loadErr
}

func (a *application) handlePlans(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	runner, loadErr := a.mbRunner()
	fail := func(status int, message string) {
		writeJSON(response, status, map[string]any{"ok": false, "error": message})
	}
	if request.Method == http.MethodGet {
		plans, sweeping, blocked := runner.View()
		a.decoratePlanRoles(plans)
		a.mu.Lock()
		inventory := a.vmware.inventory
		info := map[string]any{"open": inventory != nil}
		waves := map[string]int{}
		if inventory != nil {
			info["server"], info["serverType"] = inventory.Server, inventory.ServerType
			_, signedIn := a.vmware.vsphereSignIn(inventory.Server)
			info["live"] = strings.EqualFold(inventory.ServerType, hypervServerType) || signedIn
			if a.vmware.plan != nil {
				for _, p := range a.vmware.plan.VMs {
					waves[p.ID] = p.Wave
				}
			}
		}
		testing := a.plans.testing
		a.mu.Unlock()
		state := map[string]any{"ok": true, "plans": plans, "sweeping": sweeping, "blocked": blocked, "hyperVHere": vmHyperVHere(), "inventory": info, "waves": waves, "testing": testing, "cutovers": a.cutovers.List()}
		if loadErr != "" {
			state["error"] = "The saved plans could not be read: " + loadErr
		}
		if request.URL.Query().Get("switches") == "1" && vmHyperVHere() {
			if switches, err := replHyperVSwitches(); err == nil {
				state["switches"] = switches
			}
		}
		writeJSON(response, http.StatusOK, state)
		return
	}
	var input struct {
		Action   string     `json:"action"`
		ID       string     `json:"id"`
		Name     string     `json:"name"`
		Settings mbSettings `json:"settings"`
		VMIDs    []string   `json:"vmIds"`
		// Methods gives a VM's copy method on create (mbVM.Method);
		// Method is the one the "method" action sets.
		Methods map[string]string `json:"methods"`
		Method  string            `json:"method"`
		Role    string            `json:"role"`
		// CutoverActions are the ones the "cutoverActions" action sets.
		CutoverActions *cxSettings `json:"cutoverActions"`
		// RDMs gives a VM's physical RDM choice on create (mbVM.RDM and
		// PassThrough); RDM and PassThrough are what the "rdm" action sets.
		RDMs        map[string]mbRDMChoice `json:"rdms"`
		RDM         string                 `json:"rdm"`
		PassThrough map[string]int         `json:"passThrough"`
		At          string                 `json:"at"`
		Confirm     string                 `json:"confirm"`
		// Point is a recovery point (RFC 3339) for test and cutover; empty
		// is the newest copy.
		Point string `json:"point"`
		// Node is the node the "setNode" and "startOn" actions choose ("" is
		// automatic, movebatch_place.go).
		Node string `json:"node"`
		// RebalanceHash is the Make room plan the operator confirmed
		// (movebatch_rebalance.go).
		RebalanceHash string `json:"rebalanceHash"`
		// DynamicHash and Dynamic are the Make room with Dynamic Memory
		// list the operator confirmed and the VMs and values chosen in it.
		DynamicHash string      `json:"dynamicHash"`
		Dynamic     []mbDynPick `json:"dynamic"`
		// Waves gives a VM's wave on create, from an imported list; a VM
		// without one keeps its wave from Plan and runbook.
		Waves map[string]int `json:"waves"`
		// Path is the list importList reads (plan_csv.go).
		Path string `json:"path"`
		// Sizes gives a VM's Hyper-V size on create; Size is what the
		// "setSize", "sizeInfo" and "startSmaller" actions use, and Server
		// names the inventory "sizeInfo" reads when there is no plan yet
		// (movebatch_size.go).
		Sizes  map[string]mbSize `json:"sizes"`
		Size   *mbSize           `json:"size"`
		Server string            `json:"server"`
		// Overrides are the plan settings the "overrides" action gives the
		// chosen VMs; nil follows the plan again (movebatch_overrides.go).
		Overrides *mbOverrides `json:"overrides"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	if loadErr != "" {
		fail(http.StatusInternalServerError, "The saved plans could not be read: "+loadErr)
		return
	}
	if label := vmPlanActionName(input.Action, input.At); label != "" && len(input.VMIDs) > 0 {
		// Recent actions (vmactions.go): what the operator asked for, by whom,
		// and whether it was accepted.
		rec := &vmActionRecorder{ResponseWriter: response}
		response = rec
		defer a.recordPlanAction(runner, input.ID, input.VMIDs, label, input.At, input.Method, rec)
	}
	planName := func() string {
		plans, _, _ := runner.View()
		for _, p := range plans {
			if p.ID == input.ID {
				return p.Name
			}
		}
		return ""
	}
	confirmed := func() bool {
		name := planName()
		return name != "" && strings.EqualFold(strings.TrimSpace(input.Confirm), name)
	}
	var err error
	point := time.Time{}
	if strings.TrimSpace(input.Point) != "" {
		if point, err = time.Parse(time.RFC3339, strings.TrimSpace(input.Point)); err != nil {
			fail(http.StatusBadRequest, "Choose a recovery point from the list.")
			return
		}
	}
	switch input.Action {
	case "create":
		remote := strings.TrimSpace(input.Settings.RemoteHost) != ""
		if remote {
			a.mu.Lock()
			hvHost, connected := a.hvRemote.host, a.hvRemote.info != nil
			a.mu.Unlock()
			if !connected || !strings.EqualFold(hvHost, strings.TrimSpace(input.Settings.RemoteHost)) {
				fail(http.StatusBadRequest, "Connect to the Hyper-V host or cluster "+input.Settings.RemoteHost+" first.")
				return
			}
		}
		if !remote && !vmHyperVHere() {
			fail(http.StatusBadRequest, "This computer is not a Hyper-V host. Run the application on the Hyper-V host that will run the VMs: plans copy the disks and create the VMs on the computer running them.")
			return
		}
		a.mu.Lock()
		inventory := a.vmware.inventory
		waves := map[string]int{}
		if a.vmware.plan != nil {
			for _, p := range a.vmware.plan.VMs {
				waves[p.ID] = p.Wave
			}
		}
		a.mu.Unlock()
		if inventory == nil {
			fail(http.StatusBadRequest, "Read vCenter, ESXi or a Hyper-V host in Discovery first.")
			return
		}
		if why := a.mbReady(&mbPlan{Server: inventory.Server, Settings: input.Settings}); why != "" {
			fail(http.StatusBadRequest, why)
			return
		}
		byID := map[string]vmMachine{}
		for _, m := range inventory.VMs {
			byID[m.ID] = m
		}
		vms := []mbVM{}
		for _, id := range input.VMIDs {
			m, ok := byID[id]
			if !ok {
				fail(http.StatusBadRequest, "A chosen VM was not found when its server was last read. Read the server again in Discovery, then try again.")
				return
			}
			wave := waves[m.ID]
			if w, ok := input.Waves[m.ID]; ok && w >= 0 && w <= mbCSVMaxWave {
				wave = w
			}
			choice := input.RDMs[m.ID]
			vm := mbVM{ID: m.ID, Name: m.Name, Wave: wave, Method: input.Methods[m.ID], RDM: choice.Mode, PassThrough: choice.PassThrough}
			if size, ok := input.Sizes[m.ID]; ok && !size.empty() {
				checked, sizeErr := mbCheckSize(size)
				if sizeErr != nil {
					fail(http.StatusBadRequest, m.Name+": "+sizeErr.Error())
					return
				}
				vm.Size = &checked
			}
			vms = append(vms, vm)
		}
		var plan *mbPlan
		plan, err = runner.Create(input.Name, inventory.Server, input.Settings, vms)
		if err == nil {
			writeJSON(response, http.StatusOK, map[string]any{"ok": true, "id": plan.ID})
			go runner.Sweep()
			return
		}
	case "importList":
		// Reads a list of VMs for the new plan form; it changes nothing.
		data, readErr := mbReadPlanList(input.Path)
		if readErr != nil {
			fail(http.StatusBadRequest, readErr.Error())
			return
		}
		inPlans := map[string]string{}
		plans, _, _ := runner.View()
		for _, p := range plans {
			for _, v := range p.VMs {
				inPlans[v.ID] = p.Name
			}
		}
		a.mu.Lock()
		inventory := a.vmware.inventory
		a.mu.Unlock()
		result, listErr := mbPlanCSV(data, inventory, inPlans)
		if listErr != nil {
			fail(http.StatusBadRequest, listErr.Error())
			return
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "list": result})
		return
	case "update":
		err = runner.Update(input.ID, input.Settings)
	case "pause", "resume":
		if input.Action == "pause" {
			warning, werr := runner.PauseWarning(input.ID)
			if werr != nil {
				fail(http.StatusBadRequest, werr.Error())
				return
			}
			if warning != "" && !confirmed() {
				fail(http.StatusBadRequest, warning+" Confirm with the plan's name to pause it.")
				return
			}
		}
		err = runner.SetPaused(input.ID, input.Action == "pause")
		if err == nil && input.Action == "resume" {
			go runner.Sweep()
		}
	case "pauseVMs", "resumeVMs":
		// One VM or a few, never the rest of the plan (movebatch_pause.go).
		var names []string
		names, err = runner.SetVMPaused(input.ID, input.VMIDs, input.Action == "pauseVMs")
		if err == nil {
			if input.Action == "resumeVMs" {
				go runner.Sweep()
			}
			writeJSON(response, http.StatusOK, map[string]any{"ok": true, "changed": names})
			return
		}
	case "resumeCutover":
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		if !confirmed() {
			fail(http.StatusBadRequest, "Confirm with the plan's name: the VM's guest is shut down now, its last changes are copied and the Hyper-V VM is created.")
			return
		}
		err = runner.ResumeCutover(input.ID, input.VMIDs[0])
		if err == nil {
			go runner.Sweep()
		}
	case "sync":
		var answer mbSyncAnswer
		answer, err = runner.SyncRequest(input.ID, input.VMIDs)
		if err == nil {
			go runner.Sweep()
			writeJSON(response, http.StatusOK, map[string]any{"ok": true, "sync": answer})
			return
		}
	case "cutover":
		if !confirmed() {
			fail(http.StatusBadRequest, "Type the plan's name to confirm the cutover: each chosen VM's guest is shut down, its last changes are copied and the Hyper-V VM is created.")
			return
		}
		at := time.Now()
		if strings.TrimSpace(input.At) != "" && input.At != "now" {
			if at, err = time.Parse(time.RFC3339, input.At); err != nil {
				fail(http.StatusBadRequest, "Choose a valid cutover time.")
				return
			}
			if at.Before(time.Now().Add(-time.Minute)) {
				fail(http.StatusBadRequest, "The cutover time has passed; choose a later one, or Cut over now.")
				return
			}
		}
		err = runner.ScheduleCutoverAt(input.ID, input.VMIDs, at, point)
		if err == nil {
			go runner.Sweep()
		}
	case "role":
		err = runner.SetRole(input.ID, input.VMIDs, input.Role)
	case "overrides":
		// A VM's own settings; nothing changes on any host or VM now.
		o := mbOverrides{}
		if input.Overrides != nil {
			o = *input.Overrides
		}
		var names []string
		if names, err = runner.SetOverrides(input.ID, input.VMIDs, o); err == nil {
			writeJSON(response, http.StatusOK, map[string]any{"ok": true, "changed": names})
			return
		}
	case "method":
		err = runner.SetMethod(input.ID, input.VMIDs, input.Method)
		if err == nil {
			go runner.Sweep()
		}
	case "rdm":
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		err = runner.SetRDM(input.ID, input.VMIDs[0], input.RDM, input.PassThrough)
	case "placement":
		// Where a VM can start: what each node has free now (read only).
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		var p mbPlacement
		p, err = runner.Placement(ctx, input.ID, input.VMIDs[0])
		cancel()
		if err == nil {
			writeJSON(response, http.StatusOK, map[string]any{"ok": true, "placement": p})
			return
		}
	case "sizeInfo":
		// What a VM has on the source and what a size takes away; nothing
		// is changed (movebatch_size.go).
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		server, vmID := input.Server, input.VMIDs[0]
		if input.ID != "" {
			var planVM mbVM
			if server, planVM, err = runner.VMFor(input.ID, vmID); err != nil {
				break
			}
			if input.Size == nil {
				input.Size = planVM.Size
			}
		}
		a.mu.Lock()
		inventory := a.vmware.inventoryFor(server)
		var m *vmMachine
		if inventory != nil {
			for i := range inventory.VMs {
				if inventory.VMs[i].ID == vmID {
					copyM := inventory.VMs[i]
					m = &copyM
				}
			}
		}
		a.mu.Unlock()
		if m == nil {
			fail(http.StatusBadRequest, "The VM is not on a server shown in Discovery. Read "+vmNonEmpty(server, "its server")+" again in Discovery.")
			return
		}
		size := input.Size
		if size != nil {
			checked, sizeErr := mbCheckSize(*size)
			if sizeErr != nil {
				fail(http.StatusBadRequest, sizeErr.Error())
				return
			}
			size = &checked
		}
		minMB, minWhat := mbGuestMinMB(*m)
		start := m.MemoryMB
		if size != nil && size.MemoryMB > 0 {
			start = size.MemoryMB
		}
		dynMin, dynMax := mbDynamicRange(start, m.MemoryMB, *m)
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "source": map[string]any{"memoryMB": m.MemoryMB, "cpus": m.CPUs}, "size": size, "minMB": minMB, "minWhat": minWhat, "warnings": mbSizeWarnings(*m, size), "text": mbSizeText(*m, size), "dynamic": map[string]any{"minMB": dynMin, "maxMB": dynMax, "fixed": mbKeepsOwnMemory(*m)}})
		return
	case "setSize":
		// Size on Hyper-V; nothing changes on any host or the VMware VM.
		size := mbSize{}
		if input.Size != nil {
			size = *input.Size
		}
		var names []string
		names, err = runner.SetSize(input.ID, input.VMIDs, size)
		if err == nil {
			writeJSON(response, http.StatusOK, map[string]any{"ok": true, "changed": names})
			return
		}
	case "startSmaller":
		// Start with less memory: the VM's Hyper-V memory becomes the size
		// that fits, then it cuts over now. Confirmed with the plan's name.
		if len(input.VMIDs) != 1 || input.Size == nil || input.Size.MemoryMB <= 0 {
			fail(http.StatusBadRequest, "Choose one VM and the memory it starts with.")
			return
		}
		if !confirmed() {
			fail(http.StatusBadRequest, "Confirm with the plan's name: the VM's guest is shut down now, its last changes are copied and the Hyper-V VM is created with "+vmMemText(input.Size.MemoryMB)+" of memory.")
			return
		}
		var current mbVM
		if _, current, err = runner.VMFor(input.ID, input.VMIDs[0]); err != nil {
			break
		}
		size := mbSize{MemoryMB: input.Size.MemoryMB}
		if current.Size != nil {
			size.CPUs, size.Dynamic = current.Size.CPUs, current.Size.Dynamic
		}
		if input.Size.Dynamic {
			// Turn on Dynamic Memory: starts with what fits, grows to the
			// range the placement offered.
			size.Dynamic, size.MinMB, size.MaxMB = true, input.Size.MinMB, input.Size.MaxMB
		}
		if _, err = runner.SetSize(input.ID, input.VMIDs, size); err == nil && strings.TrimSpace(input.Node) != "" {
			_, err = runner.SetNode(input.ID, input.VMIDs, input.Node)
		}
		if err == nil {
			if err = runner.ScheduleCutoverAt(input.ID, input.VMIDs, time.Now(), time.Time{}); err == nil {
				go runner.Sweep()
			}
		}
	case "setNode":
		var names []string
		names, err = runner.SetNode(input.ID, input.VMIDs, input.Node)
		if err == nil {
			writeJSON(response, http.StatusOK, map[string]any{"ok": true, "changed": names})
			return
		}
	case "rebalance":
		// Make room: live migrate other clustered VMs so one node has room,
		// then cut over there. Without the plan's hash it only reads.
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		if input.RebalanceHash == "" || !confirmed() {
			ctx, cancel := context.WithTimeout(request.Context(), 2*time.Minute)
			p, perr := runner.Placement(ctx, input.ID, input.VMIDs[0])
			cancel()
			if perr != nil {
				err = perr
				break
			}
			writeJSON(response, http.StatusOK, map[string]any{"ok": true, "placement": p})
			return
		}
		ctx, cancel := context.WithTimeout(request.Context(), 2*time.Minute)
		plan, berr := runner.BeginRebalance(ctx, input.ID, input.VMIDs[0], input.RebalanceHash)
		cancel()
		if errors.Is(berr, errMBRebalanceChanged) {
			writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": berr.Error(), "rebalance": plan})
			return
		}
		if berr != nil {
			err = berr
			break
		}
		if plan == nil {
			// It fits now without moving anything: cut over where it fits.
			if err = runner.ScheduleCutoverAt(input.ID, input.VMIDs, time.Now(), time.Time{}); err == nil {
				go runner.Sweep()
			}
			break
		}
		go runner.RunRebalance(input.ID, input.VMIDs[0], *plan)
	case "dynamicMemory":
		// Make room by switching other running Windows VMs of one node to
		// Dynamic Memory, then cut over there. Without the list's hash and
		// the plan's name it only reads.
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		if input.DynamicHash == "" || !confirmed() {
			ctx, cancel := context.WithTimeout(request.Context(), 2*time.Minute)
			p, perr := runner.Placement(ctx, input.ID, input.VMIDs[0])
			cancel()
			if perr != nil {
				err = perr
				break
			}
			writeJSON(response, http.StatusOK, map[string]any{"ok": true, "placement": p})
			return
		}
		ctx, cancel := context.WithTimeout(request.Context(), 2*time.Minute)
		plan, changes, berr := runner.BeginDynamic(ctx, input.ID, input.VMIDs[0], input.DynamicHash, input.Dynamic)
		cancel()
		if errors.Is(berr, errMBDynamicChanged) {
			writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": berr.Error(), "dynamic": plan})
			return
		}
		if berr != nil {
			err = berr
			break
		}
		if plan == nil {
			if err = runner.ScheduleCutoverAt(input.ID, input.VMIDs, time.Now(), time.Time{}); err == nil {
				go runner.Sweep()
			}
			break
		}
		go runner.RunDynamic(input.ID, input.VMIDs[0], *plan, changes)
	case "startOn":
		// Start on <node> instead: choose the node, then cut over now. The
		// plan's name is confirmed as for any cutover (rule 55).
		if len(input.VMIDs) != 1 || strings.TrimSpace(input.Node) == "" {
			fail(http.StatusBadRequest, "Choose one VM and the node it starts on.")
			return
		}
		if !confirmed() {
			fail(http.StatusBadRequest, "Confirm with the plan's name: the VM's guest is shut down now, its last changes are copied and the Hyper-V VM is created on "+input.Node+".")
			return
		}
		if _, err = runner.SetNode(input.ID, input.VMIDs, input.Node); err == nil {
			if err = runner.ScheduleCutoverAt(input.ID, input.VMIDs, time.Now(), time.Time{}); err == nil {
				go runner.Sweep()
			}
		}
	case "cancelCutover":
		err = runner.ScheduleCutover(input.ID, input.VMIDs, time.Time{})
	case "markTested":
		err = runner.MarkTested(input.ID, input.VMIDs)
	case "checkGate":
		// Check the old server of a SQL Server or domain controller again,
		// read only (rolecut_gate.go).
		err = runner.CheckGateNow(input.ID, input.VMIDs)
	case "testChecks":
		// Run the SQL Server checks on the VM's test VM again (read only,
		// rolecut_testvm.go).
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		err = a.runTestRoleChecksAgain(input.ID, input.VMIDs[0])
	case "cutoverNoChecks":
		if !confirmed() {
			fail(http.StatusBadRequest, "Confirm with the plan's name: the VM's guest is shut down now and it is cut over without checking its old server first.")
			return
		}
		if err = runner.CutOverWithoutChecks(input.ID, input.VMIDs, input.Confirm); err == nil {
			go runner.Sweep()
		}
	case "checkSource":
		// Reads the rolled-back VM's old server again (SQL Server and DC
		// checks, read only).
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		err = runner.CheckSourceNow(input.ID, input.VMIDs[0])
	case "resetCBT":
		// Turns the VMware VM's change tracking off and on again in its next
		// round, which reads every block (movebatch_resetcbt.go).
		if !confirmed() {
			fail(http.StatusBadRequest, "Confirm with the plan's name: change tracking is turned off and on again on the VMware VM and every block is read in its next round.")
			return
		}
		if err = runner.ResetCBT(input.ID, input.VMIDs); err == nil {
			go runner.Sweep()
		}
	case "cutoverActions":
		if input.CutoverActions == nil {
			input.CutoverActions = &cxSettings{}
		}
		err = runner.SetCutoverActions(input.ID, input.CutoverActions)
	case "verify", "stopVerify":
		// Read the VM's copies back against their records and write a pass
		// or fail report (movebatch_verify.go); nothing is changed.
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		if input.Action == "stopVerify" {
			if !stopPlanVerify(input.ID, input.VMIDs[0]) {
				err = errors.New("that VM's copy is not being verified")
			}
		} else {
			err = a.startPlanVerify(runner, input.ID, input.VMIDs[0])
		}
	case "oldvm":
		// Disconnect and rename now: finish what the plan chose for a
		// cut-over VM's old VM (movebatch_oldvm_windows.go).
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		if err = a.fixPlanOldVM(input.ID, input.VMIDs[0]); err != nil {
			fail(http.StatusBadRequest, strings.ToUpper(err.Error()[:1])+err.Error()[1:]+".")
			return
		}
	case "checkOldVM":
		// Read one cut-over VM's old VM from vCenter now and say what came
		// of it (movebatch_oldvm_windows.go). Changes nothing.
		if len(input.VMIDs) != 1 {
			go a.recheckOldVMs(true)
			break
		}
		message, checkErr := a.checkPlanOldVM(input.ID, input.VMIDs[0])
		if checkErr != nil {
			if m, ok := checkErr.(*userMsg); ok {
				writeUserError(response, http.StatusBadRequest, m)
				return
			}
			fail(http.StatusBadRequest, strings.ToUpper(checkErr.Error()[:1])+checkErr.Error()[1:]+".")
			return
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "message": message})
		return
	case "ha", "checkHA":
		// Make highly available (or Check again): read the VM's failover
		// cluster role and, for ha, add it when it is missing
		// (movebatch_ha.go). Nothing else on the cluster changes.
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		err = runner.BeginHA(input.ID, input.VMIDs[0], input.Action == "ha")
	case "deleteNewVM", "migrateAgain":
		// A rolled-back VM (movebatch_rollback.go): delete the new Hyper-V VM,
		// or delete it and sync the old VM into the kept copies again. The
		// VM's name is confirmed in the chosen style (rule 55).
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		name := ""
		plans, _, _ := runner.View()
		for _, p := range plans {
			if p.ID == input.ID {
				for _, v := range p.VMs {
					if v.ID == input.VMIDs[0] {
						name = v.Name
					}
				}
			}
		}
		if name == "" || !strings.EqualFold(strings.TrimSpace(input.Confirm), name) {
			fail(http.StatusBadRequest, "Confirm with the VM's name.")
			return
		}
		err = runner.BeginRollbackAction(input.ID, input.VMIDs[0], input.Action == "migrateAgain")
	case "diagnose", "diagBootTest", "diagEndBootTest", "diagTurnOff", "diagNewIdentity":
		// Diagnose start problem (movebatch_diagnose.go). Checking and the
		// boot test change nothing on the new VM or the copies; turning a
		// VM whose Windows is not running off and giving it its own
		// hardware ID are confirmed with the VM's name (rule 55).
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		if input.Action == "diagTurnOff" || input.Action == "diagNewIdentity" {
			name := ""
			plans, _, _ := runner.View()
			for _, p := range plans {
				if p.ID == input.ID {
					for _, v := range p.VMs {
						if v.ID == input.VMIDs[0] {
							name = v.Name
						}
					}
				}
			}
			if name == "" || !strings.EqualFold(strings.TrimSpace(input.Confirm), name) {
				fail(http.StatusBadRequest, "Confirm with the VM's name.")
				return
			}
		}
		switch input.Action {
		case "diagnose":
			err = runner.BeginDiagnose(input.ID, input.VMIDs[0])
		case "diagBootTest":
			err = runner.BeginBootTest(input.ID, input.VMIDs[0])
		case "diagEndBootTest":
			err = runner.BeginEndBootTest(input.ID, input.VMIDs[0])
		case "diagTurnOff":
			err = runner.BeginDiagTurnOff(input.ID, input.VMIDs[0])
		case "diagNewIdentity":
			err = runner.BeginDiagIdentity(input.ID, input.VMIDs[0])
		}
	case "checkLeftover":
		// Look for a VM under the new VM's name now (read only,
		// movebatch_leftover.go).
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		var lo *mbLeftover
		lo, err = runner.CheckLeftover(ctx, input.ID, input.VMIDs[0])
		cancel()
		if err == nil {
			writeJSON(response, http.StatusOK, map[string]any{"ok": true, "leftover": lo})
			return
		}
	case "cleanupCutover":
		// Clean up and cut over again: remove the VM an earlier cutover
		// left (only this application's own, off, on this VM's copies),
		// then cut over. The VM's name is confirmed in the chosen style
		// (rule 55).
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		name := ""
		plans, _, _ := runner.View()
		for _, p := range plans {
			if p.ID == input.ID {
				for _, v := range p.VMs {
					if v.ID == input.VMIDs[0] {
						name = v.Name
					}
				}
			}
		}
		if name == "" || !strings.EqualFold(strings.TrimSpace(input.Confirm), name) {
			fail(http.StatusBadRequest, "Confirm with the VM's name: the VM an earlier cutover left is removed and the VM is cut over.")
			return
		}
		err = runner.BeginLeftoverCleanup(input.ID, input.VMIDs[0])
	case "adoptLeftover":
		// Use this VM and finish the cutover: the VM the last cutover made
		// (it failed only after the VM existed) becomes the new VM once the
		// host reads the same ID (movebatch_adopt.go). The VM's name is
		// confirmed in the chosen style (rule 55).
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		name := ""
		plans, _, _ := runner.View()
		for _, p := range plans {
			if p.ID == input.ID {
				for _, v := range p.VMs {
					if v.ID == input.VMIDs[0] {
						name = v.Name
					}
				}
			}
		}
		if name == "" || !strings.EqualFold(strings.TrimSpace(input.Confirm), name) {
			fail(http.StatusBadRequest, "Confirm with the VM's name: the VM the cutover made is used as the new VM.")
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		err = runner.AdoptLeftover(ctx, input.ID, input.VMIDs[0])
		cancel()
	case "findTest":
		// Look for a test VM whose ID was not recorded (read only), so its
		// console opens and End test removes it by ID.
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		var found, state string
		found, state, err = runner.FindTest(ctx, input.ID, input.VMIDs[0])
		cancel()
		if err == nil {
			writeJSON(response, http.StatusOK, map[string]any{"ok": true, "vmId": found, "state": state})
			return
		}
	case "startTestVM":
		// Start the plan's own test VM when its creation stopped before
		// Start-VM; checked by ID and name.
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		var state string
		state, err = runner.StartTestVM(ctx, input.ID, input.VMIDs[0])
		cancel()
		if err == nil {
			writeJSON(response, http.StatusOK, map[string]any{"ok": true, "state": state})
			return
		}
	case "test", "endTest":
		if len(input.VMIDs) != 1 {
			fail(http.StatusBadRequest, "Choose one VM.")
			return
		}
		if !vmHyperVHere() && !runner.IsRemote(input.ID) {
			fail(http.StatusBadRequest, "Test cutovers run on the Hyper-V host that holds the copies.")
			return
		}
		if !a.beginCriticalOperation() {
			fail(http.StatusConflict, "An update is being installed.")
			return
		}
		a.mu.Lock()
		if a.plans.testing || a.closing {
			a.mu.Unlock()
			a.endCriticalOperation()
			fail(http.StatusConflict, "Another test step is running, or the application is closing.")
			return
		}
		a.plans.testing = true
		a.mu.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		if input.Action == "test" {
			err = runner.StartTestAt(ctx, input.ID, input.VMIDs[0], point)
		} else {
			err = runner.EndTest(ctx, input.ID, input.VMIDs[0])
		}
		cancel()
		a.mu.Lock()
		a.plans.testing = false
		a.mu.Unlock()
		a.endCriticalOperation()
	case "remove":
		if len(input.VMIDs) == 0 {
			fail(http.StatusBadRequest, "Choose the VMs to take out of the plan.")
			return
		}
		if err = runner.Remove(input.ID, input.VMIDs); err == nil {
			a.forgetMoveTransfers(input.VMIDs)
		}
	case "delete":
		if !confirmed() {
			fail(http.StatusBadRequest, "Type the plan's name to delete it. Copied disks and created VMs are left in place.")
			return
		}
		ids := []string{}
		views, _, _ := runner.View()
		for _, plan := range views {
			if plan.ID == input.ID {
				for _, vm := range plan.VMs {
					ids = append(ids, vm.ID)
				}
			}
		}
		if err = runner.Remove(input.ID, nil); err == nil {
			a.forgetMoveTransfers(ids)
		}
	default:
		fail(http.StatusBadRequest, "Unknown action.")
		return
	}
	if err != nil {
		fail(http.StatusBadRequest, strings.TrimSuffix(err.Error(), ".")+".")
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true})
}

// FindTest reads the test VM on this host or the plan's node (read only,
// mbFindTestScript).
func (t *mbHostTarget) FindTest(ctx context.Context, plan *mbPlan, vm *mbVM) (string, string, error) {
	if vm.Test == nil || vm.Test.Name == "" || (vm.Test.VMID == "" && len(vm.Test.Children) == 0) {
		return "", "", nil
	}
	lines, err := t.testScript(ctx, plan, mbFindTestScript(vm.Test, mbTestRoot(plan, vm.Test)))
	if err != nil {
		return "", "", err
	}
	id, state := mbFoundTest(lines)
	return id, state, nil
}

// StartTestVM starts the recorded test VM when it is off.
func (t *mbHostTarget) StartTestVM(ctx context.Context, plan *mbPlan, vm *mbVM) (string, error) {
	lines, err := t.testScript(ctx, plan, mbStartTestScript(vm.Test))
	if err != nil {
		return "", err
	}
	_, state := mbFoundTest(lines)
	return state, nil
}

// testScript runs a test script on this host, or on the plan's node through
// the remote connection.
func (t *mbHostTarget) testScript(ctx context.Context, plan *mbPlan, script string) ([]string, error) {
	if mbRemote(plan) {
		return t.remoteTestScript(ctx, plan, script)
	}
	out, err := vmRunPowerShell(script)
	if err != nil {
		return nil, err
	}
	return strings.Split(out, "\n"), nil
}

// vmActionRecorder keeps the status and error of a response so the action
// can be recorded with its result.
type vmActionRecorder struct {
	http.ResponseWriter
	status int
	body   []byte
}

func (r *vmActionRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *vmActionRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	if len(r.body) < 4096 {
		r.body = append(r.body, b...)
	}
	return r.ResponseWriter.Write(b)
}

// recordPlanAction keeps one line per VM the action named.
func (a *application) recordPlanAction(runner *mbRunner, planID string, vmIDs []string, label, at, method string, rec *vmActionRecorder) {
	plans, _, _ := runner.View()
	where, names := "", map[string]string{}
	for _, p := range plans {
		if p.ID == planID {
			where = p.Name
			for _, vm := range p.VMs {
				names[vm.ID] = vm.Name
			}
		}
	}
	result, text := vmActionDone, ""
	if rec.status >= 300 {
		var answer struct {
			Error string `json:"error"`
		}
		json.Unmarshal(rec.body, &answer)
		result, text = vmActionFailed, answer.Error
	} else {
		switch {
		case label == "Schedule cutover":
			if t, err := time.Parse(time.RFC3339, at); err == nil {
				text = "Cutover at " + uiWhen(t)
			}
			result = vmActionStarted
		case label == "Cut over now" || label == "Sync now":
			result = vmActionStarted
		case label == "Change copy method":
			text = "Copy method: " + map[string]string{"": "live, while it runs", mbMethodOffline: "at cutover, while shut down"}[method]
		}
	}
	logs := a.vmLogFiles()
	a.mu.Lock()
	by := a.signedInAccount
	a.mu.Unlock()
	for _, id := range vmIDs {
		name := names[id]
		if name == "" {
			name = id
		}
		logs.Act(vmAction{VM: name, Action: label, By: by, Result: result, Text: text, Where: where})
	}
}

// mbReadPlanList reads a CSV or text list of VMs chosen with Browse.
func mbReadPlanList(path string) ([]byte, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errors.New("Choose the list of VMs (a CSV file) first.")
	}
	if !filepath.IsAbs(path) {
		return nil, errors.New("Choose the list with Browse, or type its full path.")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, errors.New("The list could not be opened: " + err.Error())
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, mbCSVMaxBytes+1))
	if err != nil {
		return nil, errors.New("The list could not be read: " + err.Error())
	}
	if len(data) > mbCSVMaxBytes {
		return nil, errors.New("The list is larger than 2 MB. Split it into several lists.")
	}
	return data, nil
}
