//go:build windows

package main

// Migration plans run from an admin computer against another Hyper-V host
// or failover cluster (mbSettings.RemoteHost). Every round is Move VMs'
// remote round (hvRemoteRound: the node's administrative share with the
// account connected in Move VMs), every VM is created by the same remote
// creation script (rule 39), and test cutovers run the same differencing
// disk scripts as on the host, through PowerShell remoting.

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// mbRemoteReadyLocked says why a remote plan cannot run now, or "".
// Caller holds a.mu.
func (a *application) mbRemoteReadyLocked(plan *mbPlan) string {
	inventory := a.vmware.inventoryFor(plan.Server)
	if inventory == nil {
		return "Read " + plan.Server + " in Discovery to let this plan copy." + a.vcRememberHint(plan.Server)
	}
	if strings.EqualFold(inventory.ServerType, hypervServerType) {
		return "A plan run against another Hyper-V host moves VMware VMs only."
	}
	if _, signedIn := a.vmware.vsphereSignIn(plan.Server); !signedIn {
		return "Sign in to " + plan.Server + " in Discovery again: the password is kept only while the application runs." + a.vcRememberHint(plan.Server)
	}
	if a.hvRemote.info == nil || !strings.EqualFold(a.hvRemote.host, plan.Settings.RemoteHost) {
		return a.hvRemoteWaitLocked(plan.Settings.RemoteHost)
	}
	if a.installing || a.closing {
		return "The application is closing or installing an update."
	}
	return ""
}

// remoteHV returns the connection to the plan's host.
func (t *mbHostTarget) remoteHV(plan *mbPlan) (hvRemoteRuntime, error) {
	a := t.a
	a.mu.Lock()
	defer a.mu.Unlock()
	hv := a.hvRemote
	if hv.info == nil || !strings.EqualFold(hv.host, plan.Settings.RemoteHost) {
		return hvRemoteRuntime{}, errors.New("the connection to the Hyper-V host " + plan.Settings.RemoteHost + " is gone (it is kept only while the application runs); it connects again by itself, or connect on the plan's row")
	}
	return hv, nil
}

// remotePlace checks the node and folders for one VM.
func (t *mbHostTarget) remotePlace(plan *mbPlan, vm *mbVM, info *hvRemoteInfo, cutover bool) (node, copyLocal, vmLocal, copyAdmin string, err error) {
	return t.remotePlaceOn(plan, vm, info, cutover, plan.Settings.Node)
}

// remotePlaceOn is remotePlace for the node the new VM is created on, which
// a cutover may choose (movebatch_place.go); copies always go through the
// plan's node.
func (t *mbHostTarget) remotePlaceOn(plan *mbPlan, vm *mbVM, info *hvRemoteInfo, cutover bool, onNode string) (node, copyLocal, vmLocal, copyAdmin string, err error) {
	folder := vm.CopyFolder
	if folder == "" {
		if folder, err = mbRemoteCopyFolder(plan.Settings.CopyRoot, info.VHDPath, vm.Name); err != nil {
			return
		}
	}
	return hvRemotePlanMove(info, vm.Name, hvRemoteMoveChoice{Node: onNode, CopyFolder: folder, VMFolder: plan.Settings.VMFolder, Cluster: mbSettingsFor(plan.Settings, vm).Cluster, Cutover: cutover})
}

// remoteDraft plans the Hyper-V VM with the paths it will get, so a switch
// the host lacks is refused before the guest is shut down.
func (t *mbHostTarget) remoteDraft(plan *mbPlan, inventory *vmInventory, m vmMachine, vm *mbVM, info *hvRemoteInfo, vmLocal string, disks []string, log func(string)) (*vmHyperVPlan, []vmNetwork, vmHyperVOptions, error) {
	a := t.a
	a.mu.Lock()
	switches, networks := vmMoveNetworkMap(inventory, a.vmware.plan)
	a.mu.Unlock()
	switches, notes := vmAutoSwitches(switches, m, hvRemoteSwitchNames(info))
	if log != nil {
		for _, note := range notes {
			log(note)
		}
	}
	options := vmHyperVOptions{Folder: vmLocal, Disks: disks, Switches: switches, KeepMAC: mbSettingsFor(plan.Settings, vm).KeepMAC, Start: mbSettingsFor(plan.Settings, vm).StartVMs, ClusterRole: mbSettingsFor(plan.Settings, vm).Cluster, KeepIdentity: !mbSettingsFor(plan.Settings, vm).NewIdentity, KeepTimeSync: mbSettingsFor(plan.Settings, vm).KeepTimeSync, Checkpoint: t.a.checkpointNewVMsFor(plan.Settings.Points),
		LeavePhysicalRDM: mbLeavesRDM(vm), PassThrough: vm.PassThrough}
	draft, err := mbHyperVPlanFor(m, vm, networks, options)
	if err != nil {
		return nil, nil, options, err
	}
	if err := hvRemoteCheckSwitches(info, draft); err != nil {
		return nil, nil, options, err
	}
	return draft, networks, options, nil
}

func (t *mbHostTarget) remoteDisks(m vmMachine, vm *mbVM, copyLocal string) []string {
	count := len(vmCopiedDisks(m, mbLeavesRDM(vm)))
	if count == 0 {
		count = 1
	}
	disks := make([]string, count)
	for index := range disks {
		disks[index] = strings.TrimRight(copyLocal, `\`) + `\` + vmReplicaFileName(m.Name, index)
	}
	return disks
}

func (t *mbHostTarget) remoteCheck(plan *mbPlan, vm *mbVM, m vmMachine) error {
	if m.Source == vmSourceHyperV {
		return errors.New("a plan run against another Hyper-V host moves VMware VMs only; run the plan on the target host for a Hyper-V VM")
	}
	hv, err := t.remoteHV(plan)
	if err != nil {
		return err
	}
	if vm.State == "" || vm.State == mbWaiting {
		if hvRemoteNameUsed(hv.info, vm.Name) {
			return errors.New("a VM named " + vm.Name + " already exists on " + vmNonEmpty(hv.info.Cluster, hv.info.Computer))
		}
	}
	_, copyLocal, vmLocal, _, err := t.remotePlace(plan, vm, hv.info, false)
	if err != nil {
		return err
	}
	t.a.mu.Lock()
	inventory := t.a.vmware.inventoryFor(plan.Server)
	t.a.mu.Unlock()
	_, _, _, err = t.remoteDraft(plan, inventory, m, vm, hv.info, vmLocal, t.remoteDisks(m, vm, copyLocal), nil)
	return err
}

func (t *mbHostTarget) remoteRound(ctx context.Context, plan *mbPlan, vm *mbVM, inventory *vmInventory, m vmMachine, cutover bool, throttle *vmThrottle, progress func(string, vmCopyProgress), log func(string)) (*vmMoveResult, error) {
	a := t.a
	if m.Source == vmSourceHyperV {
		return nil, errors.New("a plan run against another Hyper-V host moves VMware VMs only")
	}
	hv, err := t.remoteHV(plan)
	if err != nil {
		return nil, err
	}
	node, copyLocal, vmLocal, copyAdmin, err := t.remotePlace(plan, vm, hv.info, cutover)
	if err != nil {
		return nil, err
	}
	if cutover {
		if _, _, _, err := t.remoteDraft(plan, inventory, m, vm, hv.info, vmLocal, t.remoteDisks(m, vm, copyLocal), nil); err != nil {
			return nil, fmt.Errorf("%v; nothing was shut down", err)
		}
	}
	need := uint64(0)
	if !vm.Seeded && m.UsedBytes > 0 {
		need = uint64(float64(m.UsedBytes)*1.05) + 1<<30
	}
	vm.CopyFolder = copyLocal
	a.mu.Lock()
	connect := a.vmware.connectFor(plan.Server)
	a.mu.Unlock()
	ctx = vmWithLeavePhysicalRDM(ctx, mbLeavesRDM(vm))
	result, err := a.hvRemoteRound(ctx, hv, m, node, copyLocal, copyAdmin, cutover, mbSettingsFor(plan.Settings, vm).Quiesce && !cutover, mbSettingsFor(plan.Settings, vm).EjectMedia, need, false, vmReceiverLink{}, nil, copyLocal+" on "+node, connect, throttle, progress, log)
	connect.Password = ""
	if result != nil {
		result.Host = node
		if result.ShutDown {
			a.mu.Lock()
			a.vmware.markVMPoweredOff(m.ID)
			a.vmware.inventorySerial++
			a.mu.Unlock()
		}
	}
	return result, err
}

func (t *mbHostTarget) remoteCreate(ctx context.Context, plan *mbPlan, vm *mbVM, inventory *vmInventory, m vmMachine, result *vmMoveResult, log func(string)) (string, []string, error) {
	a := t.a
	hv, err := t.remoteHV(plan)
	if err != nil {
		return "", nil, err
	}
	onNode := plan.Settings.Node
	if vm.StartedOn != "" {
		onNode = vm.StartedOn
	}
	node, _, vmLocal, _, err := t.remotePlaceOn(plan, vm, hv.info, true, onNode)
	if err != nil {
		return "", nil, err
	}
	_, networks, options, err := t.remoteDraft(plan, inventory, m, vm, hv.info, vmLocal, result.Disks, log)
	if err != nil {
		return "", nil, err
	}
	if err := a.hvRemoteCreateVM(ctx, hv, m, node, networks, options, result, log); err != nil {
		return "", nil, err
	}
	notes := []string{}
	if result.HyperV != nil {
		result.HyperV.Notes = "Moved by the migration plan " + plan.Name + " in Server Inventory and Migration Manager."
		if result.HyperV.ClusterResult != "" {
			notes = append(notes, result.HyperV.ClusterResult)
		}
		notes = append(notes, result.HyperV.CreationNotes(result.HyperVID, filepath.Join(a.vmwareRoot(), safeName(strings.ToLower(plan.Server)), "Move"))...)
		notes = append(notes, a.recordFirstStartCheckpoint(result.HyperV, result.HyperVID, node)...)
	}
	a.mu.Lock()
	connect := a.vmware.connectFor(plan.Server)
	a.mu.Unlock()
	notes = append(notes, "Created on "+node+".")
	a.cxBeginAfterCutover(plan, m, result.HyperVID, node, filepath.Join(a.vmwareRoot(), safeName(strings.ToLower(plan.Server)), "Move"))
	notes = append(notes, a.afterCutover(ctx, m, result.HyperVID, node, mbSettingsFor(plan.Settings, vm).StartVMs, mbSettingsFor(plan.Settings, vm).DisconnectSource, mbSettingsFor(plan.Settings, vm).KeepSourceName, mbSettingsFor(plan.Settings, vm).FixUp, connect,
		filepath.Join(a.vmwareRoot(), safeName(strings.ToLower(plan.Server)), "Move"), plan.Name, log)...)
	return result.HyperVID, notes, nil
}

// remoteTestPlan is the test VM's plan: differencing children under the
// copy folder, adapters on the test switch or disconnected, no VLAN or MAC.
func (t *mbHostTarget) remoteTestPlan(plan *mbPlan, vm *mbVM, m vmMachine, info *hvRemoteInfo, children []string, testRoot string) (*vmHyperVPlan, error) {
	switches := map[string]string{}
	for _, nic := range m.NICs {
		switches[nic.Network] = mbSettingsFor(plan.Settings, vm).TestSwitch
	}
	hyperV, err := mbHyperVPlanFor(m, vm, nil, vmHyperVOptions{Folder: testRoot, Disks: children, Switches: switches, Start: true, LeavePhysicalRDM: mbLeavesRDM(vm)})
	if err != nil {
		return nil, err
	}
	hyperV.Name = mbTestName(vm)
	hyperV.Remote = true
	hyperV.Notes = "Test cutover from the migration plan " + plan.Name + ". Ending the test in Server Inventory and Migration Manager removes this VM and its test disks; the copies are not changed."
	for index := range hyperV.Adapters {
		hyperV.Adapters[index].VLAN, hyperV.Adapters[index].MAC = 0, ""
	}
	if mbSettingsFor(plan.Settings, vm).TestSwitch != "" {
		if err := hvRemoteCheckSwitches(info, hyperV); err != nil {
			return nil, err
		}
	}
	return hyperV, nil
}

func (t *mbHostTarget) remoteStartTest(ctx context.Context, plan *mbPlan, vm *mbVM, m vmMachine, log func(string)) (*mbTest, error) {
	hv, err := t.remoteHV(plan)
	if err != nil {
		return nil, err
	}
	node, err := hvRemoteNodeFor(hv.info, plan.Settings.Node)
	if err != nil {
		return nil, err
	}
	name := mbTestName(vm)
	if hvRemoteNameUsed(hv.info, name) {
		return nil, errors.New("a VM named " + name + " already exists on the Hyper-V host; nothing was changed")
	}
	folder := strings.TrimRight(vm.CopyFolder, `\`)
	testRoot := folder + `\Test cutovers`
	copies, children := []string{}, []string{}
	for index, disk := range vm.Disks {
		cut := strings.LastIndex(disk, `\`)
		if cut < 0 || !strings.EqualFold(disk[:cut], folder) {
			return nil, fmt.Errorf("%s is not in the VM's copy folder", disk)
		}
		copies = append(copies, disk[cut+1:])
		children = append(children, fmt.Sprintf(`%s\%s\test-%d-%s`, testRoot, name, index, disk[cut+1:]))
	}
	hyperV, err := t.remoteTestPlan(plan, vm, m, hv.info, children, testRoot)
	if err != nil {
		return nil, err
	}
	prebuilt := false
	if !vm.testPoint.IsZero() {
		err := t.withCopies(plan, vm, func(_ []string, reach func(string) (string, error)) error {
			_, err := mbBuildPointChildren(vm, testRoot, name, reach, reach, log)
			return err
		})
		if err != nil {
			return nil, err
		}
		prebuilt = true
	}
	test := &mbTest{Name: name, Folder: folder, Copies: copies, Children: children, Started: time.Now().UTC()}
	log("Making the test VM " + name + " on differencing disks on " + node + ".")
	var created struct {
		Lines []string `json:"lines"`
	}
	if err := t.a.runHVRemote(ctx, node, hv.user, hv.password, "Create", replFailoverScriptWith(hyperV, folder, copies, children, prebuilt), &created); err != nil {
		return test, errors.New("the test VM was not made: " + err.Error() + ". End the test to remove what was made")
	}
	id, err := hvRemoteCreatedID(created.Lines, hyperV)
	if err != nil {
		return test, errors.New(err.Error() + ". End the test to remove what was made")
	}
	test.VMID = id
	return test, nil
}

func (t *mbHostTarget) remoteEndTest(ctx context.Context, plan *mbPlan, vm *mbVM, log func(string)) error {
	hv, err := t.remoteHV(plan)
	if err != nil {
		return err
	}
	node, err := hvRemoteNodeFor(hv.info, plan.Settings.Node)
	if err != nil {
		return err
	}
	test := vm.Test
	log("Removing the test VM " + test.Name + " and its test disks on " + node + ".")
	var ended struct {
		Lines []string `json:"lines"`
	}
	if err := t.a.runHVRemote(ctx, node, hv.user, hv.password, "Create", hvRemoteEndTestScript(test), &ended); err != nil {
		return errors.New("the test VM was not removed: " + err.Error())
	}
	return nil
}

// hvRemoteTestScript makes the test disks and the test VM on the node.
func hvRemoteTestScript(hyperV *vmHyperVPlan, folder string, copies, children []string) string {
	return replFailoverScript(hyperV, folder, copies, children)
}

// hvRemoteEndTestScript removes the test VM by its recorded ID and name and
// its test disks; with no recorded ID it removes no VM (never by name).
func hvRemoteEndTestScript(test *mbTest) string {
	return mbEndTestScript(test)
}

func (t *mbHostTarget) remoteTestScript(ctx context.Context, plan *mbPlan, script string) ([]string, error) {
	hv, err := t.remoteHV(plan)
	if err != nil {
		return nil, err
	}
	node, err := hvRemoteNodeFor(hv.info, plan.Settings.Node)
	if err != nil {
		return nil, err
	}
	var out struct {
		Lines []string `json:"lines"`
	}
	if err := t.a.runHVRemote(ctx, node, hv.user, hv.password, "Create", script, &out); err != nil {
		return nil, err
	}
	return out.Lines, nil
}
