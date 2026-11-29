//go:build windows

package main

// Reading and finishing the old VM after a migration plan's cutover (see
// movebatch_oldvm.go). Reads run in the background while the application
// holds a vSphere session to the plan's server; the fix runs only when the
// operator asks for it on the plan row.

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// mbOldVMLoopEvery is how often the background check looks for old VMs due
// to be read.
const mbOldVMLoopEvery = time.Minute

var mbOldVMReading sync.Mutex

// vSphereOptionsFor returns the held vSphere session's options when it is
// for server, or ok false.
func (a *application) vSphereOptionsFor(server string) (vmConnectOptions, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.vmware.password == "" || !strings.EqualFold(a.vmware.server, server) {
		return vmConnectOptions{}, false
	}
	return vmConnectOptions{Server: a.vmware.server, User: a.vmware.account, Password: a.vmware.password, Thumbprint: a.vmware.thumbprint, UserAgent: displayName + " " + appVersion, AppVersion: appVersion}, true
}

// runOldVMChecks reads due old VMs every minute while the application runs.
func (a *application) runOldVMChecks() {
	ticker := time.NewTicker(mbOldVMLoopEvery)
	defer ticker.Stop()
	for range ticker.C {
		a.mu.Lock()
		closing := a.closing
		a.mu.Unlock()
		if closing {
			return
		}
		a.recheckOldVMs(false)
	}
}

// recheckOldVMs reads the old VMs of the plans of the signed-in vSphere
// server that are due (all cut-over ones with force) and records what they
// look like now.
func (a *application) recheckOldVMs(force bool) {
	runner, _ := a.mbRunner()
	if runner == nil {
		return
	}
	a.mu.Lock()
	server := a.vmware.server
	a.mu.Unlock()
	options, ok := a.vSphereOptionsFor(server)
	if !ok {
		return
	}
	defer func() { options.Password = "" }()
	if !mbOldVMReading.TryLock() {
		return
	}
	defer mbOldVMReading.Unlock()
	due := runner.OldVMsDue(server, force)
	if len(due) == 0 {
		return
	}
	ids := []string{}
	for _, check := range due {
		ids = append(ids, check.VMID)
	}
	reads, err := vmReadOldVMs(context.Background(), options, ids, nil)
	if err != nil {
		a.vmwareLog("Plan: the old VMs could not be read again: %v", err)
	}
	for _, check := range due {
		if read, found := reads[check.VMID]; found {
			if err := runner.SetOldVM(check.Plan, check.VMID, read); err != nil {
				a.vmwareLog("Plan: %s: %v", check.Name, err)
			}
		}
	}
}

// fixPlanOldVM finishes what the plan chose for a cut-over VM's old VM:
// its adapters set to not connect and the MIGRATED name and note, each only
// when the plan chose it and it is not true yet. The old VM must be off. The
// records go on the cutover's rollback record so Roll back puts them back.
func (a *application) fixPlanOldVM(planID, vmID string) error {
	runner, loadErr := a.mbRunner()
	if runner == nil {
		return errors.New(loadErr)
	}
	target, err := runner.OldVMTarget(planID, vmID)
	if err != nil {
		return err
	}
	options, ok := a.vSphereOptionsFor(target.Server)
	if !ok {
		return errors.New("sign in to " + target.Server + " in Discovery first")
	}
	defer func() { options.Password = "" }()
	if !a.beginCriticalOperation() {
		return errors.New("an update is being installed")
	}
	defer a.endCriticalOperation()
	mbOldVMReading.Lock()
	defer mbOldVMReading.Unlock()
	log := func(text string) { a.vmwareLogFor(target.Name, "%s", text) }
	ctx := context.Background()
	reads, err := vmReadOldVMs(ctx, options, []string{vmID}, nil)
	if err != nil {
		return err
	}
	read := reads[vmID]
	if read.Missing {
		_ = runner.SetOldVM(planID, vmID, read)
		return errors.New("the old VM is no longer in vCenter")
	}
	if read.PowerState != "poweredOff" {
		_ = runner.SetOldVM(planID, vmID, read)
		return errors.New("the old VM is running; shut it down in vSphere first")
	}
	records := filepath.Join(a.vmwareRoot(), safeName(strings.ToLower(target.Server)), "Move")
	a.mu.Lock()
	store := a.rbStoreLocked()
	a.mu.Unlock()
	note := func(update func(r *rbRecord)) {
		list, listErr := store.List()
		if listErr != nil {
			return
		}
		for i := range list {
			if list[i].Source.Kind == "vmware" && list[i].Source.VMID == vmID && strings.EqualFold(list[i].Source.Server, target.Server) {
				if _, err := store.Update(list[i].ID, func(r *rbRecord) error { update(r); return nil }); err == nil {
					a.rbRefresh()
				}
				return
			}
		}
	}
	var failures []string
	if target.Settings.DisconnectSource && read.Connecting > 0 {
		changed, file, err := vmDisconnectSourceAdaptersRecord(ctx, options, vmID, read.Name, records, log)
		switch {
		case err != nil:
			failures = append(failures, "the adapters were not disconnected: "+err.Error())
		case changed > 0:
			log("The old VM's network adapters were set to not connect.")
			note(func(r *rbRecord) {
				if r.Source.AdapterRecord == "" {
					r.Source.AdapterRecord = file
				}
			})
		}
	}
	if !target.Settings.KeepSourceName && read.Name == target.Name && !vmOldVMRenamed(read.Name) {
		where := target.Settings.Node
		if where == "" {
			where = target.Settings.RemoteHost
		}
		if where == "" {
			where = "Hyper-V host " + a.computerName
		}
		newName, file, err := vmMarkSourceMigrated(ctx, options, vmID, target.Name, where, records, log)
		if err != nil {
			failures = append(failures, err.Error())
		} else {
			log("The old VM was renamed " + newName + " and given a note saying it was migrated.")
			note(func(r *rbRecord) {
				if r.Source.NameRecord == "" {
					r.Source.NameRecord = file
				}
			})
			if a.fixups.Get(target.Name) != nil {
				a.fixups.NoteStep(target.Name, guestAutoFixStep{Step: fxRenameStep, Status: "done", Message: "The old VM was renamed " + newName + " and given a note saying it was migrated. Roll back renames it back."})
			}
		}
	}
	if again, err := vmReadOldVMs(ctx, options, []string{vmID}, nil); err == nil {
		_ = runner.SetOldVM(planID, vmID, again[vmID])
	}
	if len(failures) > 0 {
		return errors.New(strings.Join(failures, "; "))
	}
	return nil
}
