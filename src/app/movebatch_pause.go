package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Pausing one VM or the whole plan, and saying when a scheduled cutover is
// held up (owner, 2026-12-01: "i thought i paused a single vm"; a paused
// plan held MCHCAI's cutover for hours with nothing on screen saying so).

// mbCutoverGrace is how long after its time a cutover may take to start
// before the row calls it overdue (a sweep runs every minute).
const mbCutoverGrace = 2 * time.Minute

// mbPauseCounts counts a plan's VMs with a cutover still to run and the
// VMs paused by themselves.
func mbPauseCounts(plan *mbPlan) (cutovers, paused int) {
	for _, vm := range plan.VMs {
		if vm.State == mbDone {
			continue
		}
		if !vm.CutoverAt.IsZero() && vm.State != mbCutting {
			cutovers++
		}
		if vm.Paused {
			paused++
		}
	}
	return cutovers, paused
}

// mbCutoverOverdue says why a VM's cutover, whose time passed more than
// mbCutoverGrace ago, has not started; "" when no cutover is overdue or
// nothing holds it (it starts at the next sweep). ready is the plan's own
// reason it cannot copy now (a missing sign-in or host connection).
func mbCutoverOverdue(plan *mbPlan, vm *mbVM, now time.Time, ready string) string {
	if vm.CutoverAt.IsZero() || vm.State == mbDone || vm.State == mbCutting || now.Sub(vm.CutoverAt) < mbCutoverGrace {
		return ""
	}
	when := "Its cutover was due at " + vm.CutoverAt.Local().Format("2006-01-02 15:04") + " and has not started: "
	switch {
	case plan.Paused:
		return when + "the whole plan " + plan.Name + " is paused."
	case vm.Paused:
		return when + vm.Name + " is paused."
	case mbLeftoverBusy(vm) || vm.Leftover != nil:
		return when + "a VM named " + vm.Name + " is on the Hyper-V host."
	case vm.Test != nil || vm.State == mbTesting:
		return when + "its test VM is still running. End the test first."
	case mbVerifyRunning(vm):
		return when + "its copies are being verified."
	case strings.TrimSpace(ready) != "":
		return when + strings.TrimSpace(ready)
	case !vm.Seeded && !mbOffline(vm):
		return when + "its first copy has not finished."
	}
	return ""
}

// SetVMPaused pauses or resumes the given VMs of a plan (all of them when
// ids is empty) and leaves the others as they are. Resuming a VM of a
// paused plan resumes only that VM: the plan's pause becomes a pause of
// each of its other VMs, so they stay held. A round already running for a
// VM finishes; a running cutover is never stopped. It returns the names of
// the VMs it changed.
func (r *mbRunner) SetVMPaused(id string, ids []string, paused bool) ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return nil, err
	}
	want := map[string]bool{}
	for _, v := range ids {
		if mbFindVM(plan, v) == nil {
			return nil, errors.New("a chosen VM is no longer in the plan")
		}
		want[v] = true
	}
	all := len(want) == 0
	if !paused && plan.Paused && !all {
		plan.Paused = false
		for _, vm := range plan.VMs {
			if !want[vm.ID] && vm.State != mbDone {
				vm.Paused = true
			}
		}
	}
	changed := []string{}
	for _, vm := range plan.VMs {
		if !all && !want[vm.ID] {
			continue
		}
		if vm.State == mbDone || vm.Paused == paused {
			continue
		}
		vm.Paused = paused
		if !paused {
			vm.Waiting = ""
		}
		changed = append(changed, vm.Name)
	}
	if !paused && all && plan.Paused {
		plan.Paused = false
	}
	if err := r.saveLocked(); err != nil {
		return nil, err
	}
	if !paused && r.wake != nil {
		r.wake(plan)
	}
	return changed, nil
}

// ResumeCutover lets one VM's overdue cutover start now: it resumes that
// VM alone (rule above) and keeps its scheduled time, which has passed, so
// the next sweep cuts it over. It refuses a VM with no cutover scheduled.
func (r *mbRunner) ResumeCutover(id, vmID string) error {
	r.mu.Lock()
	plan, err := r.planLocked(id)
	if err != nil {
		r.mu.Unlock()
		return err
	}
	vm := mbFindVM(plan, vmID)
	switch {
	case vm == nil:
		r.mu.Unlock()
		return errors.New("the VM is no longer in the plan")
	case vm.CutoverAt.IsZero():
		r.mu.Unlock()
		return errors.New(vm.Name + " has no cutover scheduled; use Cut over")
	case vm.State == mbDone || vm.State == mbCutting:
		r.mu.Unlock()
		return errors.New(vm.Name + " is already cut over or being cut over")
	}
	if why := mbCanCutOver(vm); why != "" {
		r.mu.Unlock()
		return errors.New(why)
	}
	if vm.CutoverAt.After(r.now()) {
		vm.CutoverAt = r.now()
	}
	r.mu.Unlock()
	_, err = r.SetVMPaused(id, []string{vmID}, false)
	return err
}

// mbPausePlanWarning says what pausing the whole plan holds back; the
// pause is then confirmed with the plan's name.
func mbPausePlanWarning(plan *mbPlan) string {
	cutovers, _ := mbPauseCounts(plan)
	if cutovers == 0 {
		return ""
	}
	return fmt.Sprintf("Pausing the whole plan %s also holds %d scheduled cutover%s: they do not start while it is paused, and one whose time passes starts as soon as the plan is resumed.", plan.Name, cutovers, map[bool]string{true: "", false: "s"}[cutovers == 1])
}

// PauseWarning says what pausing the whole plan would hold, or "".
func (r *mbRunner) PauseWarning(id string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return "", err
	}
	return mbPausePlanWarning(plan), nil
}
