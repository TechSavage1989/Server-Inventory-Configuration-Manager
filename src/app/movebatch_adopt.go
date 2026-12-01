package main

import (
	"context"
	"errors"
	"strings"
	"time"
)

// Use this VM and finish the cutover (2026-12-01, DESK2107VM1): a cutover
// built the whole new VM (disks, cluster role, checkpoint) and only its
// start failed, there for lack of memory. Clean up and cut over again made
// the same VM again and failed the same way. Once the operator has made
// room (or moved the off VM to another node and started it there), this
// takes that VM as the cutover's result, with every after-cutover step a
// successful cutover runs.

// mbAdoptTarget runs what follows a successful cutover for a VM made by a
// cutover that failed after the VM existed.
type mbAdoptTarget interface {
	AfterAdopt(ctx context.Context, plan *mbPlan, vm *mbVM, id, node string, running bool, log func(string)) []string
}

// mbAdoptable is "" when the VM's leftover may be taken as its new VM, else
// why not.
func mbAdoptable(vm *mbVM) string {
	lo := vm.Leftover
	switch {
	case lo == nil:
		return "no new VM is recorded for " + vm.Name
	case mbLeftoverBusy(vm):
		return vm.Name + " is being cleaned up"
	case !lo.Ours || lo.ID == "" || (!lo.FromCutover && vm.CutoverFailed.IsZero()):
		return "only a VM the last cutover of " + vm.Name + " made can be used; this one was not made by it"
	case vm.State == mbCopying || vm.State == mbCutting:
		return vm.Name + " is busy; try again when it finishes"
	}
	return ""
}

// AdoptLeftover reads the host again and, when the same VM (by its ID) is
// still there, on this host or another node of the cluster, records it as
// the cutover's new VM. It changes nothing on the host itself: the
// after-cutover steps (old VM's adapters and name, rollback record, fix-up,
// high availability) run as after any cutover.
func (r *mbRunner) AdoptLeftover(ctx context.Context, id, vmID string) error {
	finder, ok := r.target.(mbLeftoverTarget)
	if !ok {
		return errors.New("this computer cannot look at Hyper-V VMs")
	}
	r.mu.Lock()
	plan, err := r.planLocked(id)
	if err != nil {
		r.mu.Unlock()
		return err
	}
	vm := mbFindVM(plan, vmID)
	if vm == nil {
		r.mu.Unlock()
		return errors.New("the VM is no longer in the plan")
	}
	if why := mbAdoptable(vm); why != "" {
		r.mu.Unlock()
		return errors.New(why)
	}
	want := vm.Leftover.ID
	planCopy, vmCopy := *plan, *vm
	vmCopy.Disks = append([]string(nil), vm.Disks...)
	r.mu.Unlock()
	info, err := finder.FindLeftover(ctx, &planCopy, &vmCopy)
	if err != nil {
		return errors.New("the Hyper-V host could not be read: " + err.Error())
	}
	node, running := "", false
	switch {
	case info.Found && info.Count == 1 && strings.EqualFold(info.ID, want):
		running = strings.EqualFold(info.State, "Running")
	case !info.Found && info.Elsewhere != "" && strings.EqualFold(info.ElsewhereID, want):
		node, running = info.Elsewhere, true
	case !info.Found && info.Elsewhere != "":
		return errors.New("the cluster role " + vmCopy.Name + " is on " + info.Elsewhere + " but its VM could not be matched to the one the cutover made, so nothing was recorded")
	case info.Found:
		return errors.New("the VM named " + vmCopy.Name + " on " + info.Host + " is not the one the cutover made (its ID differs), so nothing was recorded")
	default:
		return errors.New("the VM " + vmCopy.Name + " the cutover made is no longer on the Hyper-V host or in its cluster, so nothing was recorded; cut over again")
	}
	r.mu.Lock()
	plan, err = r.planLocked(id)
	if err == nil {
		vm = mbFindVM(plan, vmID)
	}
	if err != nil || vm == nil {
		r.mu.Unlock()
		return errors.New("the VM is no longer in the plan")
	}
	if why := mbAdoptable(vm); why != "" || !strings.EqualFold(vm.Leftover.ID, want) {
		r.mu.Unlock()
		if why == "" {
			why = "the plan changed while the host was read"
		}
		return errors.New(why)
	}
	now := r.now().UTC()
	reason := vm.Leftover.CreateError
	vm.State, vm.HyperVID, vm.CutOver, vm.CutoverAt, vm.Failures = mbDone, want, now, time.Time{}, 0
	vm.Leftover, vm.CutoverFailed, vm.Error, vm.CutoverPoint = nil, time.Time{}, "", time.Time{}
	where := "this host"
	if node != "" {
		where = node
	}
	note := now.Local().Format("2006-01-02 15:04") + ": the VM the cutover made is used as the new VM (on " + where + ")"
	if !running {
		note += "; it is not running yet, so start it"
	}
	vm.Notes = append(vm.Notes, note+".")
	if _, ok := r.target.(mbHATarget); ok && mbHAWanted(plan, vm) {
		r.beginHALocked(plan, vm, true)
	}
	_ = r.saveLocked()
	planCopy, vmCopy = *plan, *vm
	r.mu.Unlock()
	r.logFor(vmCopy.Name, "The cutover's new VM "+want+" is used as the new VM on "+where+" (it had failed to finish: "+reason+").")
	r.record(vmCopy.Name, planCopy.Name, vmActionDone, "Used the VM the cutover made as the new VM.")
	if after, ok := r.target.(mbAdoptTarget); ok {
		go func() {
			notes := after.AfterAdopt(context.Background(), &planCopy, &vmCopy, want, node, running, func(text string) { r.logFor(vmCopy.Name, text) })
			if len(notes) == 0 {
				return
			}
			r.mu.Lock()
			defer r.mu.Unlock()
			if p, err := r.planLocked(id); err == nil {
				if v := mbFindVM(p, vmID); v != nil {
					v.Notes = append(v.Notes, notes...)
					_ = r.saveLocked()
				}
			}
		}()
	}
	return nil
}
