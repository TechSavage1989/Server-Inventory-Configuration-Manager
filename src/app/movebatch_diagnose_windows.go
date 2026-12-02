//go:build windows

package main

// The Windows side of Diagnose start problem (movebatch_diagnose.go). Every
// script runs where the new VM is: here, another node of this computer's
// cluster, or the node of a plan run from an admin computer
// (runPlanHostScriptOn). The boot test is the plan's own test VM path
// (StartTest with bootTest set) and is removed through the same end-test
// script, by its ID and name.

import (
	"context"
	"errors"
	"strings"
	"time"
)

// diagNode is the node the new VM was found on last, else where the plan
// started it.
func diagNode(plan *mbPlan, vm *mbVM) string {
	if d := vm.Diag; d != nil && d.Facts != nil {
		if d.Facts.Found && d.Facts.Host != "" {
			return d.Facts.Host
		}
		if d.Facts.Elsewhere != "" {
			return d.Facts.Elsewhere
		}
	}
	return mbVMNode(plan, vm)
}

// diagNodeNow asks where the new VM runs now (AGENTS rule 160), starting
// from the node it was found on last.
func (t *mbHostTarget) diagNodeNow(ctx context.Context, plan *mbPlan, vm *mbVM, id string) (string, error) {
	return t.planVMNodeNow(ctx, plan, vm, id, diagNode(plan, vm), nil)
}

func (t *mbHostTarget) diagRun(ctx context.Context, plan *mbPlan, node string, script func(report string) string) ([]string, error) {
	lines, runErr, err := t.runPlanHostScriptOn(ctx, plan, node, script)
	if err != nil {
		return lines, err
	}
	return lines, runErr
}

func (t *mbHostTarget) DiagRead(ctx context.Context, plan *mbPlan, vm *mbVM, id string, readDisk bool) (mbDiagFacts, error) {
	read := func(node string) (mbDiagFacts, error) {
		lines, runErr := t.diagRun(ctx, plan, node, func(report string) string { return mbDiagScript(id, readDisk, report) })
		facts, err := mbDiagParse(lines)
		if err != nil && runErr != nil {
			return facts, runErr
		}
		return facts, err
	}
	node, err := t.diagNodeNow(ctx, plan, vm, id)
	if err != nil {
		return mbDiagFacts{}, err
	}
	facts, err := read(node)
	if err == nil && !facts.Found && facts.Elsewhere != "" && !mbSameNode(facts.Elsewhere, node) {
		// The cluster gives the VM's role to another node: read it there.
		if there, err2 := read(facts.Elsewhere); err2 == nil {
			return there, nil
		}
	}
	return facts, err
}

func (t *mbHostTarget) DiagTurnOff(ctx context.Context, plan *mbPlan, vm *mbVM, id string) error {
	node, err := t.diagNodeNow(ctx, plan, vm, id)
	if err != nil {
		return err
	}
	_, err = t.diagRun(ctx, plan, node, func(string) string { return mbDiagTurnOffScript(id, mbDiagVMName(vm)) })
	return err
}

func (t *mbHostTarget) DiagNewIdentity(ctx context.Context, plan *mbPlan, vm *mbVM, id, guid, serial string) ([]string, error) {
	node, err := t.diagNodeNow(ctx, plan, vm, id)
	if err != nil {
		return nil, err
	}
	return t.diagRun(ctx, plan, node, func(report string) string {
		return mbDiagIdentityScript(id, mbDiagVMName(vm), guid, serial, report)
	})
}

func (t *mbHostTarget) BootTestStart(ctx context.Context, plan *mbPlan, vm *mbVM, log func(string)) (*mbBootTest, error) {
	test := *vm
	test.bootTest = true
	test.Test = nil
	test.testPoint = time.Time{}
	made, err := t.StartTest(ctx, plan, &test, log)
	if made == nil {
		return nil, err
	}
	bt := &mbBootTest{Name: made.Name, VMID: made.VMID, Folder: made.Folder, Copies: made.Copies, Children: made.Children, Started: made.Started}
	if mbRemote(plan) {
		bt.Node = mbHANode(plan)
	}
	return bt, err
}

func (t *mbHostTarget) BootTestState(ctx context.Context, plan *mbPlan, bt *mbBootTest) (string, string, error) {
	if bt.VMID == "" {
		return "", "", errors.New("the boot test VM has no recorded ID")
	}
	lines, runErr := t.diagRun(ctx, plan, bt.Node, func(report string) string { return mbBootTestStateScript(bt, report) })
	state, heartbeat, err := mbBootTestStateParse(lines)
	if err != nil && runErr != nil {
		return "", "", runErr
	}
	return state, heartbeat, err
}

func (t *mbHostTarget) BootTestEnd(ctx context.Context, plan *mbPlan, bt *mbBootTest, log func(string)) error {
	test := &mbTest{Name: bt.Name, VMID: bt.VMID, Folder: bt.Folder, Copies: bt.Copies, Children: bt.Children}
	log("Removing the boot test VM " + bt.Name + " and its child disks.")
	_, err := t.diagRun(ctx, plan, bt.Node, func(string) string { return mbEndTestScript(test) })
	return err
}

// diagMachine finds the plan VM's source VM for a boot test: the old VM
// is usually renamed MIGRATED after the cutover, and its server may not be
// open in Discovery any more, so it is found by ID in any open tab, then in
// the saved reads of the plan's server.
func (a *application) diagMachine(plan *mbPlan, vm *mbVM) (vmMachine, error) {
	a.mu.Lock()
	inventory := a.vmware.inventoryFor(plan.Server)
	a.mu.Unlock()
	if m := guestFixPickVM(inventory, vm.ID, vm.Name); m != nil {
		return *m, nil
	}
	last := a.discoveryLastStore().Last()
	for _, folder := range guestFixSavedFolders(last, a.vmwareOutputRoot(), plan.Server, safeName(plan.Server)) {
		saved, err := readVMwareInventoryFolder(folder)
		if err != nil || !strings.EqualFold(saved.Server, plan.Server) {
			continue
		}
		if m := guestFixPickVM(saved, vm.ID, vm.Name); m != nil {
			return *m, nil
		}
	}
	return vmMachine{}, errors.New("the old VM's settings were not found: read " + plan.Server + " again in Discovery, then run the boot test again")
}
