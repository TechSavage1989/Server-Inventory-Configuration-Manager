package main

// A rolled-back VM in a migration plan (2026-12-01, owner after rolling
// DESK2107VM1 back: "how does the job and plan handle when a VM is rolled
// back. there is no obvious signifier that it has occured, not a retry
// migration option or anything"). Roll back (rollback.go) turns the new VM
// off and starts the old one; the plan row then said Cut over and the
// rollback's last line sent the operator to Hyper-V Manager and Move VMs.
// Now the plan keeps the rollback on the VM (mbVM.RolledBack), All jobs and
// servers shows it as Rolled back, and the row offers:
//
//   - Delete the new VM: removes the rolled-back Hyper-V VM (by its ID and
//     name, only while it is off) and its failover cluster role, and the
//     checkpoint files it ran on, never the plan's copies.
//   - Migrate again: deletes the new VM when it still exists, rebuilds the
//     copy records from what the copies hold (the new VM may have written to
//     them), then the plan syncs the running old VM again; each sync sends
//     only the chunks that differ.
//
// While a VM is rolled back and not migrating again, nothing copies into its
// copies (the new VM may still run on them) and it cannot be cut over.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// mbRollback is a rollback of a plan VM's cutover.
type mbRollback struct {
	At      time.Time `json:"at"`
	Message string    `json:"message,omitempty"`
	// Partial is true when the rollback stopped part way (see Message).
	Partial bool `json:"partial,omitempty"`
	// The new VM the rollback turned off.
	NewID   string `json:"newId,omitempty"`
	NewName string `json:"newName,omitempty"`
	Host    string `json:"host,omitempty"`
	// Deleted is when Delete the new VM (or Migrate again) removed it.
	Deleted time.Time `json:"deleted,omitempty"`
	// Step is the running action: delete, again (deleting, then checking
	// the copies), or "" when nothing runs. Error is the last failure.
	Step    string `json:"step,omitempty"`
	Percent int    `json:"percent,omitempty"`
	Error   string `json:"error,omitempty"`
	// Again is when Migrate again finished preparing; the VM syncs again.
	Again time.Time `json:"again,omitempty"`
	// SourceCheck is the SQL Server and DC check of the old server after
	// the rollback (movebatch_sourcecheck.go), for a VM with such a role.
	SourceCheck *rcGate `json:"sourceCheck,omitempty"`
}

const (
	mbRBStepDelete = "delete"
	mbRBStepAgain  = "again"
)

// mbRollbackTarget can delete a rolled-back VM and check a plan VM's copies.
type mbRollbackTarget interface {
	// DeleteNewVM removes the Hyper-V VM with this ID, only while it is off
	// and still has this name, its cluster role and the differencing files
	// it ran on; never the copies (copies are the files listed).
	DeleteNewVM(ctx context.Context, plan *mbPlan, vm *mbVM, id, name, host string, copies []string, log func(string)) error
	// RescanCopies rebuilds each copy's record from what the copy holds.
	RescanCopies(ctx context.Context, plan *mbPlan, vm *mbVM, progress func(percent int), log func(string)) error
}

// mbRolledBackHeld reports whether a VM is rolled back and not migrating
// again: no round, test or cutover runs for it.
func mbRolledBackHeld(vm *mbVM) bool {
	return vm.RolledBack != nil && vm.RolledBack.Again.IsZero()
}

// mbRollbackText is the plan row's and All jobs and servers' reason.
func mbRollbackText(rb *mbRollback) string {
	text := "Rolled back " + uiWhen(rb.At) + ": the old VM runs again"
	if rb.Partial {
		text = "Rolled back in part " + uiWhen(rb.At)
	}
	switch {
	case rb.Step == mbRBStepDelete:
		return text + ". Deleting the new VM."
	case rb.Step == mbRBStepAgain:
		return text + ". Preparing to migrate again: deleting the new VM, then checking the copies."
	case !rb.Deleted.IsZero():
		text += " and the new VM was deleted"
	default:
		text += " and the new VM " + rb.NewName + " is off for review"
	}
	text += ". Migrate again keeps the copies and sends only what changed."
	if rb.Error != "" {
		text += " Last try failed: " + rb.Error
	}
	return text
}

// MarkRolledBack records a finished rollback on the plan VM the new VM
// belongs to (found by the plan's name and the new VM's ID). It reports
// whether a plan VM was found.
func (r *mbRunner) MarkRolledBack(planName, newID, newName, host, message string, partial bool, at time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.markRolledBackLocked(planName, newID, newName, host, message, partial, at, false)
}

// markRolledBackLocked marks the plan VM; with onlyNew it leaves a VM that
// already carries a rollback (or Migrate again) as it is.
func (r *mbRunner) markRolledBackLocked(planName, newID, newName, host, message string, partial bool, at time.Time, onlyNew bool) bool {
	for _, plan := range r.plans {
		if !strings.EqualFold(plan.Name, planName) {
			continue
		}
		for _, vm := range plan.VMs {
			if newID == "" || !strings.EqualFold(vm.HyperVID, newID) {
				continue
			}
			if onlyNew && vm.RolledBack != nil {
				return false
			}
			vm.RolledBack = &mbRollback{At: at.UTC(), Message: message, Partial: partial, NewID: vm.HyperVID, NewName: newName, Host: host}
			vm.CutoverAt = time.Time{}
			vm.HA = nil
			r.logFor(vm.Name, "Rolled back: "+message)
			_ = r.saveLocked()
			return true
		}
	}
	return false
}

// mbRollbackMarks says whether a rollback record belongs on a plan VM: a
// move of a plan VM to this host or a remote node that finished, or stopped
// part way after the new VM was read back off.
func mbRollbackMarks(rec rbRecord) bool {
	return rec.Plan != "" && rec.New.ID != "" && (rec.Method == rbMethodMove || rec.Method == rbMethodHVRemote) &&
		(rec.State == rbStateDone || rec.State == rbStatePartial && rbNewIsOff(rec))
}

// CatchUpRollbacks marks plan VMs rolled back by an earlier version, which
// left them showing Cut over (DESK2107VM1 on 3.4.9). A VM that already
// carries a rollback, or was cut over again to a new VM, is left alone. It
// returns the names of the VMs it marked.
func (r *mbRunner) CatchUpRollbacks(list []rbRecord) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var marked []string
	for _, rec := range list {
		if !mbRollbackMarks(rec) {
			continue
		}
		at := rec.Finished
		if at.IsZero() {
			at = rec.Started
		}
		if r.markRolledBackLocked(rec.Plan, rec.New.ID, rec.New.Name, rec.New.Host, rec.Message, rec.State != rbStateDone, at, true) {
			marked = append(marked, rec.Name)
		}
	}
	return marked
}

// BeginRollbackAction starts Delete the new VM (again false) or Migrate
// again (again true) for a rolled-back plan VM.
func (r *mbRunner) BeginRollbackAction(id, vmID string, again bool) error {
	target, ok := r.target.(mbRollbackTarget)
	if !ok {
		return errors.New("this computer cannot delete Hyper-V VMs")
	}
	r.mu.Lock()
	plan, err := r.planLocked(id)
	if err != nil {
		r.mu.Unlock()
		return err
	}
	vm := mbFindVM(plan, vmID)
	switch {
	case vm == nil:
		err = errors.New("the VM is no longer in the plan")
	case vm.RolledBack == nil || !vm.RolledBack.Again.IsZero():
		err = fmt.Errorf("%s is not rolled back", vm.Name)
	case vm.RolledBack.Step != "":
		err = fmt.Errorf("%s is busy: %s", vm.Name, mbRollbackText(vm.RolledBack))
	case mbDiagBusy(vm) || mbBootTestHolds(vm):
		err = fmt.Errorf("%s is being checked (Diagnose start problem); try again when that ends, or remove its boot test VM", vm.Name)
	case !again && !vm.RolledBack.Deleted.IsZero():
		err = fmt.Errorf("the new VM of %s was already deleted", vm.Name)
	case again && (!vm.Seeded || len(vm.Disks) == 0) && !mbOffline(vm):
		err = fmt.Errorf("%s has no copies to sync into; remove it from the plan and add it again", vm.Name)
	}
	if err != nil {
		r.mu.Unlock()
		return err
	}
	step := mbRBStepDelete
	if again {
		step = mbRBStepAgain
	}
	vm.RolledBack.Step, vm.RolledBack.Error, vm.RolledBack.Percent = step, "", 0
	_ = r.saveLocked()
	planCopy, vmCopy, rb := *plan, *vm, *vm.RolledBack
	vmCopy.Disks = append([]string(nil), vm.Disks...)
	r.mu.Unlock()
	go r.runRollbackAction(target, &planCopy, &vmCopy, rb, again)
	return nil
}

func (r *mbRunner) runRollbackAction(target mbRollbackTarget, plan *mbPlan, vm *mbVM, rb mbRollback, again bool) {
	log := func(text string) { r.logFor(vm.Name, text) }
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Hour)
	defer cancel()
	var err error
	if rb.Deleted.IsZero() && rb.NewID != "" {
		log("Deleting the rolled-back VM " + rb.NewName + " (" + rb.NewID + "); the copies are kept.")
		if err = target.DeleteNewVM(ctx, plan, vm, rb.NewID, rb.NewName, rb.Host, vm.Disks, log); err == nil {
			r.update(plan.ID, vm.ID, func(v *mbVM) { v.RolledBack.Deleted = r.now().UTC() })
			log("Deleted the new VM " + rb.NewName + ".")
			r.record(vm.Name, plan.Name, vmActionDone, "Deleted the rolled-back new VM "+rb.NewName+".")
		}
	}
	// Check the copies after Delete the new VM too, not only for Migrate
	// again: removing a VM that ran on a checkpoint of the copies can leave
	// its writes in them, and a later changed-block sync would never see
	// those (DESK2107VM1, 2026-12-02: the cutover's check then failed at the
	// first 4 MB, again and again).
	if err == nil && len(vm.Disks) > 0 {
		log("Checking the copies: the new VM may have written to them, so each copy's record is rebuilt from what it holds. The next sync then sends only what differs.")
		err = target.RescanCopies(ctx, plan, vm, func(percent int) {
			r.update(plan.ID, vm.ID, func(v *mbVM) { v.RolledBack.Percent = percent })
		}, log)
	}
	r.update(plan.ID, vm.ID, func(v *mbVM) {
		v.RolledBack.Step, v.RolledBack.Percent = "", 0
		if err != nil {
			v.RolledBack.Error = err.Error()
			return
		}
		v.RolledBack.Error = ""
		if !again {
			return
		}
		v.RolledBack.Again = r.now().UTC()
		v.State, v.HyperVID, v.CutOver, v.CutoverAt, v.Error = mbReady, "", time.Time{}, time.Time{}, ""
		v.HA, v.OldVM, v.Test, v.Points, v.UsableAt, v.CutoverPoint = nil, nil, nil, nil, time.Time{}, time.Time{}
		v.Failures, v.Held, v.Waiting = 0, "", ""
		if mbOffline(v) {
			v.Seeded = false
		}
		v.SyncNow = !mbOffline(v)
		v.Notes = nil
	})
	if err != nil {
		what := "Deleting the new VM"
		if again {
			what = "Migrate again"
		}
		log(what + " failed: " + err.Error())
		r.record(vm.Name, plan.Name, vmActionFailed, what+" failed: "+err.Error())
		return
	}
	if again {
		log("Migrating again: the plan syncs the running old VM into the kept copies, then it can be tested and cut over as before.")
		r.record(vm.Name, plan.Name, vmActionDone, "Migrate again: the copies were checked and syncs start again.")
		if r.onAgain != nil {
			r.onAgain(vm.Name)
		}
	}
}

// update changes one VM under the lock and saves.
func (r *mbRunner) update(id, vmID string, change func(*mbVM)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return
	}
	if vm := mbFindVM(plan, vmID); vm != nil && vm.RolledBack != nil {
		change(vm)
		_ = r.saveLocked()
	}
}

// mbRollbackInterrupted marks rollback actions left running by a stopped
// application as failed. Caller holds r.mu.
func mbRollbackInterrupted(plans []*mbPlan) {
	for _, plan := range plans {
		for _, vm := range plan.VMs {
			if vm.RolledBack != nil && vm.RolledBack.Step != "" {
				vm.RolledBack.Step, vm.RolledBack.Percent = "", 0
				vm.RolledBack.Error = "the application stopped before it finished; try again"
			}
		}
	}
}

// vmRescanCopyFile rebuilds one copy's record from what the VHDX holds now
// (reached through path, which may be an administrative share). The record's
// own fields other than the hashes are kept; recovery points are dropped,
// because they no longer match the copy.
func vmRescanCopyFile(ctx context.Context, path string, progress func(done, total int)) error {
	state, err := loadVMCopyState(path)
	if err != nil {
		return fmt.Errorf("%s has no copy record this version can read: %w", path, err)
	}
	disk, err := openVHDX(path, true)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	defer disk.Close()
	if disk.Size() != state.Size {
		return fmt.Errorf("%s no longer matches its copy record", path)
	}
	if err := vmRescanHashes(ctx, disk, state, progress); err != nil {
		return err
	}
	_ = vmDropCopyPoints(path)
	kept := state.Target
	state.Target = path
	err = saveVMCopyState(state)
	if kept != path {
		// The record keeps naming the copy the way rounds open it.
		state.Target = kept
		err = saveVMCopyStateAt(path, state)
	}
	return err
}

// saveVMCopyStateAt writes a record next to path whatever Target it names.
func saveVMCopyStateAt(path string, state *vmCopyState) error {
	state.Updated = time.Now().UTC()
	raw, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	name := vmCopyStatePath(path)
	if err := os.WriteFile(name+".tmp", raw, 0600); err != nil {
		return err
	}
	return os.Rename(name+".tmp", name)
}

// vmRescanCopyFiles rescans every copy, reporting one percentage for all.
func vmRescanCopyFiles(ctx context.Context, paths []string, progress func(percent int)) error {
	last := -1
	for i, path := range paths {
		err := vmRescanCopyFile(ctx, path, func(done, total int) {
			if total <= 0 || progress == nil {
				return
			}
			percent := (i*100 + done*100/total) / len(paths)
			if percent != last {
				last = percent
				progress(percent)
			}
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// record keeps one action of a rolled-back VM when actions are recorded.
func (r *mbRunner) record(vm, plan, result, text string) {
	if r.act != nil {
		r.act(vm, plan, result, text)
	}
}

// FixUpOffline says whether the plan with this name fixes new VMs up from
// the Hyper-V host when no guest account is held. With vmName, that VM's
// own setting counts (movebatch_overrides.go).
func (r *mbRunner) FixUpOffline(planName string, vmName ...string) bool {
	if r == nil || strings.TrimSpace(planName) == "" {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, plan := range r.plans {
		if strings.EqualFold(plan.Name, planName) {
			s := plan.Settings
			for _, vm := range plan.VMs {
				if len(vmName) > 0 && strings.EqualFold(vm.Name, vmName[0]) {
					s = mbSettingsFor(plan.Settings, vm)
				}
			}
			return s.FixUp && s.FixUpOffline
		}
	}
	return false
}

// mbNewVMRef is where a cut-over plan VM's new Hyper-V VM was recorded
// outside the plan (a cutover's rollback record or its fix-up).
type mbNewVMRef struct {
	ID, From string
}

// FillNewVMIDs gives a cut-over plan VM that has no new VM ID recorded
// the ID its rollback record or fix-up kept, so every list offers its new
// VM's console (2026-12-02: MATCHC-DC01 showed only Open plan and Log in
// All jobs and servers). find answers by plan name and VM name. It
// returns the names of the VMs it filled.
func (r *mbRunner) FillNewVMIDs(find func(planName, vmName string) (mbNewVMRef, bool)) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var filled []string
	for _, plan := range r.plans {
		for _, vm := range plan.VMs {
			if vm.State != mbDone || vm.HyperVID != "" || vm.RolledBack != nil {
				continue
			}
			ref, ok := find(plan.Name, vm.Name)
			if !ok || !vmHyperVIDPattern.MatchString(strings.Trim(ref.ID, "{}")) {
				continue
			}
			vm.HyperVID = strings.Trim(ref.ID, "{}")
			r.logFor(vm.Name, "The new Hyper-V VM's ID was taken from "+ref.From+", so its console opens from every list.")
			filled = append(filled, vm.Name)
		}
	}
	if len(filled) > 0 {
		_ = r.saveLocked()
	}
	return filled
}
