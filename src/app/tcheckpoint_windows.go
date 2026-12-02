//go:build windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

// checkpointNewVMs says whether cutovers on this computer checkpoint new
// VMs before their first start (Help > Settings, Recovery points).
func (a *application) checkpointNewVMs() bool {
	return a.checkpointNewVMsFor(nil)
}

// checkpointNewVMsFor uses a plan's own setting when it has one.
func (a *application) checkpointNewVMsFor(own *vmPointPolicy) bool {
	a.mu.Lock()
	computer := a.pointPolicy
	a.mu.Unlock()
	return !vmPointPolicyFor(own, computer).NoCheckpoint
}

func (a *application) tcHours() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.pointPolicy.tcHours()
}

func (a *application) tcStoreNow() *tcStore {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.targetCheckpoints == nil {
		path := ""
		if a.update.appDataRoot != "" {
			path = filepath.Join(a.update.appDataRoot, "Rollback", "target-checkpoints.json")
		}
		a.targetCheckpoints = newTCStore(path)
	}
	return a.targetCheckpoints
}

// tcRun runs one of the checkpoint scripts on this host or the VM's node.
func (a *application) tcRun(ctx context.Context, host, id, name, script string, log func(string)) ([]string, error) {
	if log == nil {
		log = func(string) {}
	}
	return (&rbWindowsOps{a: a}).runHyperV(ctx, &rbRecord{New: rbNew{Kind: "hyperv", Host: host, ID: id, Name: name}}, script, log)
}

// recordFirstStartCheckpoint records the checkpoint the creation script
// took before the VM's first start, and returns the note for the move.
func (a *application) recordFirstStartCheckpoint(plan *vmHyperVPlan, hyperVID, host string) []string {
	if plan == nil || !plan.Checkpoint || plan.CheckpointResult == "" || hyperVID == "" {
		return nil
	}
	id, problem := tcParseKept([]string{plan.CheckpointResult})
	now := time.Now().UTC()
	record := tcRecord{VM: plan.Name, HyperVID: hyperVID, Host: host, CheckpointID: id, Name: tcFirstStartName, Why: "first start", Created: now, RemoveAfter: now.Add(time.Duration(a.tcHours()) * time.Hour)}
	if id == "" {
		a.vmwareLogFor(plan.Name, "No checkpoint was taken before the first start: %s", problem)
		return []string{tcNote(record, problem)}
	}
	if err := a.tcStoreNow().Add(record); err != nil {
		a.vmwareLogFor(plan.Name, "The checkpoint before the first start could not be recorded: %s", err.Error())
	}
	a.vmwareLogFor(plan.Name, "Checkpoint %q taken before the first start (kept until %s).", tcFirstStartName, uiWhen(record.RemoveAfter))
	return []string{tcNote(record, "")}
}

// checkpointBeforeFixup checkpoints a VM before Fix up now when no kept
// checkpoint of it is recorded. A failure is logged and the fix-up goes on.
func (a *application) checkpointBeforeFixup(name, hyperVID, host string) {
	if hyperVID == "" || !a.checkpointNewVMs() {
		return
	}
	store := a.tcStoreNow()
	if _, ok := store.KeptFor(hyperVID); ok {
		return
	}
	now := time.Now().UTC()
	record := tcRecord{VM: name, HyperVID: hyperVID, Host: host, Name: tcFixupName, Why: "fix-up", Created: now, RemoveAfter: now.Add(time.Duration(a.tcHours()) * time.Hour)}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	lines, err := a.tcRun(ctx, host, hyperVID, name, tcTakeScript(record), func(text string) { a.vmwareLogFor(name, "%s", text) })
	id, _ := tcParseKept(lines)
	if err != nil || id == "" {
		why := "no checkpoint was reported"
		if err != nil {
			why = err.Error()
		}
		a.vmwareLogFor(name, "No checkpoint was taken before the fix-up (%s); the fix-up goes on.", why)
		return
	}
	record.CheckpointID = id
	store.Add(record)
	a.vmwareLogFor(name, "Checkpoint %q taken before the fix-up (kept until %s).", tcFixupName, uiWhen(record.RemoveAfter))
}

// removeDueCheckpoints removes checkpoints whose time is up. It runs from
// the plan scheduler while the application is open.
func (a *application) removeDueCheckpoints() {
	store := a.tcStoreNow()
	fixState := func(vm string) string {
		if status := a.fixups.Get(vm); status != nil {
			return status.State
		}
		return ""
	}
	for _, due := range store.Due(time.Now(), fixState) {
		a.tcRemove(due.ID, "its time was up")
	}
}

func (a *application) tcRemove(id, why string) error {
	store := a.tcStoreNow()
	record, err := store.Begin(id, "removing")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	lines, err := a.tcRun(ctx, record.Host, record.HyperVID, record.VM, tcRemoveScript(record), func(text string) { a.vmwareLogFor(record.VM, "%s", text) })
	outcome := tcOutcome(lines)
	store.End(id, func(r *tcRecord) {
		switch {
		case err != nil:
			r.Note = "Not removed yet: " + err.Error()
		case outcome == "TC-GONE":
			r.State, r.Note = tcStateGone, "The checkpoint was no longer on the VM; it was removed outside this application."
		default:
			r.State, r.Note = tcStateRemoved, "Removed ("+why+"); Hyper-V merged it into the VM's disks."
		}
	})
	if err != nil {
		a.vmwareLogFor(record.VM, "The checkpoint %q could not be removed: %s", tcLabel(record.Name), err.Error())
		return err
	}
	a.vmwareLogFor(record.VM, "The checkpoint %q was removed (%s).", tcLabel(record.Name), why)
	return nil
}

func (a *application) tcRestore(id string) error {
	store := a.tcStoreNow()
	record, err := store.Begin(id, "going back")
	if err != nil {
		return err
	}
	if !a.beginCriticalOperation() {
		store.End(id, nil)
		return errors.New("an update is being installed")
	}
	go func() {
		defer a.endCriticalOperation()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		a.vmwareLogFor(record.VM, "Going back to the checkpoint %q.", tcLabel(record.Name))
		lines, err := a.tcRun(ctx, record.Host, record.HyperVID, record.VM, tcRestoreScript(record), func(text string) { a.vmwareLogFor(record.VM, "%s", text) })
		outcome := tcOutcome(lines)
		now := time.Now().UTC()
		store.End(id, func(r *tcRecord) {
			switch {
			case err != nil:
				r.Note = "Going back failed: " + err.Error()
			case outcome == "TC-GONE":
				r.State, r.Note = tcStateGone, "The checkpoint was no longer on the VM, so nothing was changed."
			default:
				r.State, r.Restored = tcStateRestored, now
				r.Note = "Went back to it " + uiWhen(now) + " and started the VM again."
				// It stays until its time is up again, counted from now.
				if minimum := now.Add(time.Duration(a.tcHours()) * time.Hour); r.RemoveAfter.Before(minimum) {
					r.RemoveAfter = minimum
				}
			}
		})
		if err != nil {
			a.vmwareLogFor(record.VM, "Going back to the checkpoint %q failed: %s", tcLabel(record.Name), err.Error())
			return
		}
		if outcome == "TC-RESTORED" {
			a.vmwareLogFor(record.VM, "Went back to the checkpoint %q and started %s again.", tcLabel(record.Name), record.VM)
			a.fixups.Set(guestFixStatus{VM: record.VM, HyperVID: record.HyperVID, Host: record.Host, Via: "checkpoint", State: guestFixFailed,
				Message: "Went back to the checkpoint " + tcLabel(record.Name) + " at " + uiClock(now) + ", so the fix-up has to run again. Use Fix up now.", Started: now, Finished: now})
		}
	}()
	return nil
}

func (a *application) handleTargetCheckpoints(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	store := a.tcStoreNow()
	if request.Method == http.MethodGet {
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "checkpoints": store.List()})
		return
	}
	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "GET or POST is required."})
		return
	}
	var input struct {
		Action  string `json:"action"`
		ID      string `json:"id"`
		Confirm string `json:"confirm"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(response, request.Body, 8*1024))
	if err := decoder.Decode(&input); err != nil || decoder.Decode(new(any)) != io.EOF {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "The request could not be read."})
		return
	}
	record, ok := store.Get(input.ID)
	if !ok {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "That checkpoint is not recorded here."})
		return
	}
	var err error
	switch input.Action {
	case "restore":
		if !strings.EqualFold(strings.TrimSpace(input.Confirm), record.VM) {
			err = errors.New("confirm with the VM's name, " + record.VM)
			break
		}
		err = a.tcRestore(record.ID)
	case "remove":
		go a.tcRemove(record.ID, "removed by hand")
	default:
		err = errors.New("unknown action")
	}
	if err != nil {
		message := err.Error()
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": strings.ToUpper(message[:1]) + message[1:] + "."})
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "checkpoints": store.List()})
}

// targetCheckpointsLocked lists the records for the state response; the
// caller holds a.mu, so the store is read only when it is already open.
func (a *application) targetCheckpointsLocked() []tcRecord {
	if a.targetCheckpoints == nil {
		return []tcRecord{}
	}
	return a.targetCheckpoints.List()
}

// runTargetCheckpoints opens the records and removes checkpoints whose
// time is up, every ten minutes while the application is open.
func (a *application) runTargetCheckpoints() {
	a.tcStoreNow()
	for {
		a.removeDueCheckpoints()
		time.Sleep(10 * time.Minute)
	}
}
