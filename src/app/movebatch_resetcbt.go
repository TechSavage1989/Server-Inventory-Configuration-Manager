package main

// Reset change tracking and full copy (rule 145, stage 2): the operator asks
// for a VM's changed block tracking to be reset when it may be wrong. The
// next round turns tracking off and on again on the VMware VM (with one
// snapshot of this application's own taken and removed in between while it
// runs, VMware's documented way to make the change take effect) and reads
// every block, so only chunks that differ are written. A Hyper-V source keeps
// its tracking and is read in full.

import (
	"context"
	"errors"
	"fmt"
)

const rcUntrustedReset = "change tracking is being reset at your request, so every block is read"

type vmResetCBTKey struct{}

// vmWithResetCBT asks the VMware round to reset the VM's change tracking.
func vmWithResetCBT(ctx context.Context, reset bool) context.Context {
	if !reset {
		return ctx
	}
	return context.WithValue(ctx, vmResetCBTKey{}, true)
}

func vmResetCBTFrom(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	reset, _ := ctx.Value(vmResetCBTKey{}).(bool)
	return reset
}

// ResetCBT marks the chosen VMs so their next round resets change tracking
// and reads every block, and asks for that round now.
func (r *mbRunner) ResetCBT(id string, ids []string) error {
	if len(ids) == 0 {
		return errors.New("choose the VMs")
	}
	r.mu.Lock()
	plan, err := r.planLocked(id)
	if err != nil {
		r.mu.Unlock()
		return err
	}
	chosen := []*mbVM{}
	for _, vmID := range ids {
		vm := mbFindVM(plan, vmID)
		if vm == nil {
			r.mu.Unlock()
			return errors.New("a chosen VM is no longer in the plan")
		}
		switch vm.State {
		case mbDone:
			r.mu.Unlock()
			return errors.New(vm.Name + " is already cut over")
		case mbCutting:
			r.mu.Unlock()
			return errors.New(vm.Name + " is being cut over")
		case mbCopying:
			r.mu.Unlock()
			return errors.New(vm.Name + " is being copied; reset it when the round ends")
		case mbTesting:
			r.mu.Unlock()
			return errors.New(vm.Name + " has a test VM running; end the test first")
		}
		chosen = append(chosen, vm)
	}
	for _, vm := range chosen {
		vm.ResetCBT = true
		vm.CBTUntrusted = rcUntrustedReset
		if vm.Method != mbMethodOffline {
			vm.SyncNow = true
		}
		if vm.State == mbFailed {
			vm.State, vm.Error = mbWaiting, ""
			if vm.Seeded {
				vm.State = mbReady
			}
		}
		r.logFor(vm.Name, fmt.Sprintf("Change tracking will be reset and every block read in the next round (plan %s).", plan.Name))
	}
	err = r.saveLocked()
	if !plan.Paused && r.wake != nil {
		r.wake(plan)
	}
	r.mu.Unlock()
	return err
}
