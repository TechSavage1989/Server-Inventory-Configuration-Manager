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
	return a.vmware.signInFor(server)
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
		a.renameAfterWindows()
		a.recheckPlanHA()
	}
}

// renameAfterWindows gives the old VM of each cut-over VM whose rollback
// window ended its MIGRATED name, through the same path a finished fix-up
// uses (role checks still hold it). A VM whose fix-up has not finished is
// left to the fix-up, which renames it when it ends.
func (a *application) renameAfterWindows() {
	runner, _ := a.mbRunner()
	if runner == nil {
		return
	}
	for _, ended := range runner.RenameWindowsEnded() {
		if ended.FixUp {
			if f := a.fixups.Get(ended.Name); f == nil || (f.State != guestFixDone && f.State != guestFixWarning) {
				continue
			}
		}
		runner.TriedRename(ended.Key)
		a.vmwareLogFor(ended.Name, "The rollback window ended; renaming the old VM MIGRATED - DO NOT POWER ON.")
		go a.markSourceAfterFixup(ended.Name)
	}
}

// recheckOldVMs reads the old VMs that are due (all cut-over ones with
// force) of every plan whose vSphere server this application holds a
// sign-in to, in any Discovery tab, and records what they look like now.
// It used to read only the server of the tab Discovery showed, so with a
// Hyper-V tab in front nothing was read.
func (a *application) recheckOldVMs(force bool) {
	runner, _ := a.mbRunner()
	if runner == nil {
		return
	}
	if !mbOldVMReading.TryLock() {
		return
	}
	defer mbOldVMReading.Unlock()
	byServer := map[string][]mbOldVMCheck{}
	order := []string{}
	for _, check := range runner.OldVMsDue("", force) {
		key := strings.ToLower(check.Server)
		if _, ok := byServer[key]; !ok {
			order = append(order, key)
		}
		byServer[key] = append(byServer[key], check)
	}
	for _, key := range order {
		due := byServer[key]
		if _, err := a.readPlanOldVMs(runner, due); err != nil {
			a.vmwareLog("Plan: the old VMs on %s could not be read again: %v", due[0].Server, err)
		}
	}
}

// readPlanOldVMs reads the old VMs of checks, all on one vSphere server,
// and records each reading. It answers why nothing was read when there is
// no sign-in to that server.
func (a *application) readPlanOldVMs(runner *mbRunner, due []mbOldVMCheck) (map[string]vmOldVMRead, error) {
	if len(due) == 0 {
		return nil, nil
	}
	server := due[0].Server
	options, ok := a.vSphereOptionsFor(server)
	if !ok {
		return nil, errMBOldVMNoSignIn
	}
	defer func() { options.Password = "" }()
	ids := []string{}
	for _, check := range due {
		ids = append(ids, check.VMID)
	}
	reads, err := vmReadOldVMs(context.Background(), options, ids, nil)
	for _, check := range due {
		if read, found := reads[check.VMID]; found {
			if setErr := runner.SetOldVM(check.Plan, check.VMID, read); setErr != nil {
				a.vmwareLog("Plan: %s: %v", check.Name, setErr)
			}
		}
	}
	return reads, err
}

var errMBOldVMNoSignIn = errors.New("no sign-in")

// checkPlanOldVM is Check the old VM on a plan row: it reads that one old
// VM now and answers in plain words, instead of starting a background read
// that said nothing when it could not run.
func (a *application) checkPlanOldVM(planID, vmID string) (string, error) {
	runner, loadErr := a.mbRunner()
	if runner == nil {
		return "", errors.New(loadErr)
	}
	target, err := runner.OldVMTarget(planID, vmID)
	if err != nil {
		return "", err
	}
	mbOldVMReading.Lock()
	defer mbOldVMReading.Unlock()
	reads, err := a.readPlanOldVMs(runner, []mbOldVMCheck{target})
	switch {
	case err == errMBOldVMNoSignIn:
		return "", &userMsg{Say: "The old VM was not checked: this computer is not signed in to " + target.Server + ".", Do: "Sign in to " + target.Server + " (Discovery, or Sign in and sync on the plan), then check again."}
	case err != nil:
		return "", &userMsg{Say: "The old VM could not be read from " + target.Server + ".", Do: "Check that " + target.Server + " answers, then check again.", Details: err.Error()}
	}
	read, found := reads[vmID]
	if !found {
		return "", &userMsg{Say: target.Server + " gave no answer about " + target.Name + "'s old VM.", Do: "Check again in a minute."}
	}
	if read.Missing {
		return target.Name + ": the old VM is no longer in " + target.Server + ".", nil
	}
	return target.Name + ": the old VM was read from " + target.Server + " just now.", nil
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
	held := runner.RenameWindowHold(target.Name)
	if held != "" && !target.Settings.KeepSourceName && read.Name == target.Name {
		log(held)
	}
	if !target.Settings.KeepSourceName && held == "" && read.Name == target.Name && !vmOldVMRenamed(read.Name) {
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
