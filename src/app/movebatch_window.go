package main

// The rollback window (rule 145): a migration plan can keep each old VM's
// own name for a number of hours after its cutover, on top of the role
// checks, so the old VM stays the obvious way back while the new VM proves
// itself. The adapter disconnect is not held; only the MIGRATED rename
// waits. Nothing is renamed by this file: once a window ends the
// application renames through the same path a finished fix-up uses
// (markSourceAfterFixup), which saves the record first and puts it on the
// cutover's rollback record so Roll back renames it back.

import (
	"fmt"
	"time"
)

// mbMaxRenameAfterHours is the longest rollback window a plan can keep (30
// days, the same span old VMs are read again for, mbOldVMCheckFor).
const mbMaxRenameAfterHours = 720

// mbCheckRenameWindow refuses a window outside 0 to 30 days.
func mbCheckRenameWindow(hours int) error {
	if hours < 0 || hours > mbMaxRenameAfterHours {
		return fmt.Errorf("keep the old VM's name for 0 to %d hours after the cutover", mbMaxRenameAfterHours)
	}
	return nil
}

// mbRenameWindowEnds is when the old VM of vm may be renamed MIGRATED,
// or zero when the plan keeps no window (or never renames). A VM still
// cutting over counts from now.
func mbRenameWindowEnds(s mbSettings, vm *mbVM, now time.Time) time.Time {
	if s.RenameAfterHours <= 0 || s.KeepSourceName || vm == nil {
		return time.Time{}
	}
	from := vm.CutOver
	if from.IsZero() {
		from = now
	}
	return from.Add(time.Duration(s.RenameAfterHours) * time.Hour)
}

// mbRenameWindowText says why the old VM keeps its name for now.
func mbRenameWindowText(end time.Time) string {
	return "The old VM keeps its name until " + uiWhen(end) + ", the end of this plan's rollback window, so it stays the way back."
}

// RenameWindowHold says why the old VM of the plan VM named name keeps its
// name ("" when the window, if any, is over).
func (r *mbRunner) RenameWindowHold(name string) string {
	plan, vm, ok := r.VMByName(name)
	if !ok || (vm.State != mbDone && vm.State != mbCutting) || vm.RolledBack != nil {
		return ""
	}
	now := r.now()
	end := mbRenameWindowEnds(mbSettingsFor(plan.Settings, &vm), &vm, now)
	if end.IsZero() || !end.After(now) {
		return ""
	}
	return mbRenameWindowText(end)
}

// mbWindowEnded is a cut-over VM whose rollback window is over and whose
// old VM has not been renamed yet.
type mbWindowEnded struct {
	Key   string
	Name  string
	FixUp bool
}

// RenameWindowsEnded lists the cut-over VMs whose rollback window ended
// and whose old VM may still need its MIGRATED name. Each is listed until
// TriedRename is called for it.
func (r *mbRunner) RenameWindowsEnded() []mbWindowEnded {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	out := []mbWindowEnded{}
	for _, plan := range r.plans {
		for _, vm := range plan.VMs {
			if vm.State != mbDone || vm.RolledBack != nil || vm.CutOver.IsZero() {
				continue
			}
			s := mbSettingsFor(plan.Settings, vm)
			end := mbRenameWindowEnds(s, vm, now)
			if end.IsZero() || end.After(now) {
				continue
			}
			if vm.OldVM != nil && (vm.OldVM.Missing || vmOldVMRenamed(vm.OldVM.Name)) {
				continue
			}
			key := plan.ID + "|" + vm.ID + "|" + vm.CutOver.UTC().Format(time.RFC3339)
			if r.windowTried[key] {
				continue
			}
			out = append(out, mbWindowEnded{Key: key, Name: vm.Name, FixUp: s.FixUp && s.StartVMs})
		}
	}
	return out
}

// TriedRename marks a window's rename as started, so it is tried once per
// run of the application (Rename the old VM is there after that).
func (r *mbRunner) TriedRename(key string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.windowTried == nil {
		r.windowTried = map[string]bool{}
	}
	r.windowTried[key] = true
}
