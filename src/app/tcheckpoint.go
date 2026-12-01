package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Target checkpoints (rule 106): before a new Hyper-V VM first starts after
// a cutover, and before a Fix up now on a VM that has none, this
// application takes a checkpoint of it and records the checkpoint by ID and
// name. Go back restores exactly that checkpoint (the VM is shut down
// through its guest first, never turned off) and starts the VM again; the
// checkpoint is removed by itself once its time is up and the VM's fix-up
// is not waiting, running or failed. Nothing else is ever restored or
// removed: a checkpoint is touched only when its ID, its name and its VM's
// ID and name all still match the record.

const (
	// The checkpoint names people see in Hyper-V Manager (2026-12-01,
	// owner: "idk what SIMM before start is"). Versions before 3.4.10 used
	// tcOldFirstStartName and tcOldFixupName; records keep the name the
	// checkpoint really has, so those are still found, and tcLabel shows
	// them in plain words.
	tcFirstStartName    = "Before first start (Server Inventory and Migration Manager)"
	tcFixupName         = "Before fix-up (Server Inventory and Migration Manager)"
	tcOldFirstStartName = "SIMM before first start"
	tcOldFixupName      = "SIMM before fix-up"
	// tcKept and tcFailed are the creation script's report lines.
	tcKept   = "CHECKPOINT-KEPT"
	tcFailed = "CHECKPOINT-FAILED"

	tcStateKept     = "kept"
	tcStateRestored = "restored" // went back to it; it is still kept
	tcStateRemoved  = "removed"
	tcStateGone     = "gone" // removed outside this application
	tcStateFailed   = "failed"

	tcDefaultHours = 72
	tcMaxHours     = 720
	tcShutdownWait = 10 * time.Minute
)

// tcHours is how long a checkpoint is kept (CheckpointHours, 0 for the
// default).
func (p vmPointPolicy) tcHours() int {
	if p.CheckpointHours <= 0 {
		return tcDefaultHours
	}
	return p.CheckpointHours
}

type tcRecord struct {
	ID           string    `json:"id"`
	VM           string    `json:"vm"`
	HyperVID     string    `json:"hyperVId"`
	Host         string    `json:"host,omitempty"`
	CheckpointID string    `json:"checkpointId"`
	Name         string    `json:"name"`
	Why          string    `json:"why"`
	Created      time.Time `json:"created"`
	RemoveAfter  time.Time `json:"removeAfter"`
	State        string    `json:"state"`
	Note         string    `json:"note,omitempty"`
	Updated      time.Time `json:"updated,omitempty"`
	Restored     time.Time `json:"restored,omitempty"`
	// Busy is set while a go back or removal runs (not saved).
	Busy string `json:"busy,omitempty"`
}

// tcStore keeps the records in LocalAppData Rollback\target-checkpoints.json.
type tcStore struct {
	mu    sync.Mutex
	path  string
	items []tcRecord
	busy  map[string]string
	now   func() time.Time
}

func newTCStore(path string) *tcStore {
	s := &tcStore{path: path, busy: map[string]string{}, now: time.Now}
	if data, err := os.ReadFile(path); err == nil {
		json.Unmarshal(data, &s.items)
	}
	return s
}

func (s *tcStore) saveLocked() error {
	if s.path == "" {
		return nil
	}
	// Records of removed checkpoints are kept 30 days for the log's sake.
	cut := s.now().Add(-30 * 24 * time.Hour)
	kept := s.items[:0]
	for _, r := range s.items {
		if (r.State == tcStateRemoved || r.State == tcStateGone) && r.Updated.Before(cut) {
			continue
		}
		kept = append(kept, r)
	}
	s.items = kept
	data, err := json.MarshalIndent(s.items, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	return replWriteFileAtomic(s.path, data)
}

// Add records a checkpoint just taken.
func (s *tcStore) Add(r tcRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.ID == "" {
		r.ID = fmt.Sprintf("tc-%d", s.now().UnixNano())
	}
	r.State, r.Updated = tcStateKept, s.now().UTC()
	s.items = append(s.items, r)
	return s.saveLocked()
}

// List returns the records, newest first, with what runs on them now.
func (s *tcStore) List() []tcRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]tcRecord, 0, len(s.items))
	for _, r := range s.items {
		r.Busy = s.busy[r.ID]
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
	return out
}

// Get returns one record.
func (s *tcStore) Get(id string) (tcRecord, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.items {
		if r.ID == id {
			r.Busy = s.busy[id]
			return r, true
		}
	}
	return tcRecord{}, false
}

// KeptFor finds the kept checkpoint of a VM (by Hyper-V ID).
func (s *tcStore) KeptFor(hyperVID string) (tcRecord, bool) {
	for _, r := range s.List() {
		if strings.EqualFold(r.HyperVID, hyperVID) && (r.State == tcStateKept || r.State == tcStateRestored) {
			return r, true
		}
	}
	return tcRecord{}, false
}

// Begin marks a record busy; only one action runs on a record at a time.
func (s *tcStore) Begin(id, what string) (tcRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.busy[id] != "" {
		return tcRecord{}, errors.New("the checkpoint is busy: " + s.busy[id])
	}
	for _, r := range s.items {
		if r.ID == id {
			if r.State != tcStateKept && r.State != tcStateRestored {
				return tcRecord{}, errors.New("the checkpoint " + tcLabel(r.Name) + " of " + r.VM + " is no longer kept")
			}
			s.busy[id] = what
			return r, nil
		}
	}
	return tcRecord{}, errors.New("that checkpoint is not recorded here")
}

// End finishes an action and stores its outcome.
func (s *tcStore) End(id string, change func(*tcRecord)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.busy, id)
	for i := range s.items {
		if s.items[i].ID == id {
			if change != nil {
				change(&s.items[i])
			}
			s.items[i].Updated = s.now().UTC()
		}
	}
	s.saveLocked()
}

// Due lists kept checkpoints whose time is up. fixState gives the VM's
// fix-up state; a checkpoint stays while its fix-up waits, runs or failed.
func (s *tcStore) Due(now time.Time, fixState func(vm string) string) []tcRecord {
	out := []tcRecord{}
	for _, r := range s.List() {
		if (r.State != tcStateKept && r.State != tcStateRestored) || r.Busy != "" || now.Before(r.RemoveAfter) {
			continue
		}
		switch fixState(r.VM) {
		case guestFixWaiting, guestFixRunning, guestFixFailed:
			continue
		}
		out = append(out, r)
	}
	return out
}

// tcParseKept reads the creation script's checkpoint report.
func tcParseKept(lines []string) (id, problem string) {
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		switch {
		case strings.HasPrefix(line, tcKept):
			id = strings.TrimSpace(strings.TrimPrefix(line, tcKept))
		case strings.HasPrefix(line, tcFailed):
			problem = strings.TrimSpace(strings.TrimPrefix(line, tcFailed))
		}
	}
	return id, problem
}

// tcCheckpointScript is the creation script's step that takes the first
// start checkpoint of the VM it just made (still off), in the script's own
// report style. A host that refuses leaves the VM without one and the move
// goes on.
func tcCheckpointScript(report string) string {
	return "try { $simmCp = Hyper-V\\Checkpoint-VM -VM $vm -SnapshotName " + vmPSQuote(tcFirstStartName) + " -Passthru -ErrorAction Stop; " +
		fmt.Sprintf(report, "'"+tcKept+" ' + [string]$simmCp.Id") + " } catch { " +
		fmt.Sprintf(report, "'"+tcFailed+" ' + $_.Exception.Message") + " }\n"
}

// tcFindVM is the common start of the scripts below: the VM by ID and
// name, and the checkpoint by ID and name on that VM.
func tcFindVM(r tcRecord) string {
	var s strings.Builder
	s.WriteString("$ErrorActionPreference = 'Stop'\nImport-Module Hyper-V\n")
	fmt.Fprintf(&s, "$vm = Hyper-V\\Get-VM -Id %s -ErrorAction SilentlyContinue\n", vmPSQuote(r.HyperVID))
	s.WriteString("if (-not $vm) { throw ('The VM is not on ' + $env:COMPUTERNAME + ': it was removed, or it runs on another node of the cluster.') }\n")
	fmt.Fprintf(&s, "if ($vm.Name -ne %s) { throw ('The VM with this ID is now named ' + $vm.Name + '; nothing was changed.') }\n", vmPSQuote(r.VM))
	if r.CheckpointID != "" {
		fmt.Fprintf(&s, "$cp = @(Hyper-V\\Get-VMSnapshot -VM $vm | Where-Object { [string]$_.Id -eq %s -and $_.Name -eq %s })\n", vmPSQuote(r.CheckpointID), vmPSQuote(r.Name))
		s.WriteString("if ($cp.Count -ne 1) { Write-Output 'TC-GONE'; return }\n$cp = $cp[0]\n")
	}
	return s.String()
}

// tcTakeScript checkpoints a VM (running or not) before Fix up now.
func tcTakeScript(r tcRecord) string {
	r.CheckpointID = ""
	s := tcFindVM(r)
	s += fmt.Sprintf("$cp = Hyper-V\\Checkpoint-VM -VM $vm -SnapshotName %s -Passthru -ErrorAction Stop\n", vmPSQuote(r.Name))
	s += "Write-Output ('" + tcKept + " ' + [string]$cp.Id)\n"
	return s
}

// tcRestoreScript goes back to the checkpoint: the guest is asked to shut
// down (Stop-VM without -TurnOff), the checkpoint is applied once the VM is
// off, and the VM is started again. A VM that does not shut down within
// ten minutes is left running and unchanged.
func tcRestoreScript(r tcRecord) string {
	s := tcFindVM(r)
	s += "if ($vm.State -ne 'Off') {\n"
	s += "  Write-Output ('Asking Windows in ' + $vm.Name + ' to shut down.')\n"
	s += "  Hyper-V\\Stop-VM -VM $vm -Force -AsJob | Out-Null\n"
	s += fmt.Sprintf("  $deadline = (Get-Date).AddSeconds(%d)\n", int(tcShutdownWait/time.Second))
	s += "  while ((Get-Date) -lt $deadline -and (Hyper-V\\Get-VM -Id $vm.Id).State -ne 'Off') { Start-Sleep -Seconds 5 }\n"
	s += "  if ((Hyper-V\\Get-VM -Id $vm.Id).State -ne 'Off') { throw ($vm.Name + ' did not shut down within ten minutes; it was not turned off and nothing was changed. Shut it down from its console, then go back again.') }\n"
	s += "}\n"
	s += "Hyper-V\\Restore-VMSnapshot -VMSnapshot $cp -Confirm:$false\n"
	s += "Write-Output ('Went back to the checkpoint ' + $cp.Name + '.')\n"
	s += "Hyper-V\\Start-VM -VM $vm\n"
	s += "Write-Output 'TC-RESTORED'\n"
	return s
}

// tcRemoveScript removes the checkpoint; Hyper-V merges it into the disks
// while the VM runs.
func tcRemoveScript(r tcRecord) string {
	s := tcFindVM(r)
	s += "Hyper-V\\Remove-VMSnapshot -VMSnapshot $cp -Confirm:$false\n"
	s += "Write-Output 'TC-REMOVED'\n"
	return s
}

// tcOutcome reads the TC- line of a script's output.
func tcOutcome(lines []string) string {
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		switch line {
		case "TC-GONE", "TC-RESTORED", "TC-REMOVED":
			return line
		}
	}
	return ""
}

// tcLabel is a checkpoint name in plain words: the old short names become
// the current ones.
func tcLabel(name string) string {
	switch name {
	case tcOldFirstStartName:
		return tcFirstStartName
	case tcOldFixupName:
		return tcFixupName
	}
	return name
}

// tcNote is the note a cutover adds about its checkpoint.
func tcNote(r tcRecord, problem string) string {
	if problem != "" {
		return "No checkpoint was taken before the new VM's first start (" + problem + "), so there is no checkpoint to go back to."
	}
	return "Checkpoint \"" + tcLabel(r.Name) + "\" was taken before the new VM's first start; Go back to it from this VM's row until " + r.RemoveAfter.Local().Format("2006-01-02 15:04") + ", when it is removed by itself."
}
