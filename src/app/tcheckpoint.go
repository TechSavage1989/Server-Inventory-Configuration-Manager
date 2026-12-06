package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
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
	// tcDefaultWarnHours is when a checkpoint still kept becomes a warning
	// (Help > Settings, Recovery points): a checkpoint of a VM that has run
	// in production loses everything since if it is applied, and it stops
	// application-aware backups (owner, 2026-12-06).
	tcDefaultWarnHours = 24
	// tcSettle is how long a new VM with no fix-up and no role checks runs
	// (with Windows answering its heartbeat) before its first-start
	// checkpoint is removed.
	tcSettle = time.Hour
)

// tcHours is the latest time a checkpoint was kept before 3.5.16
// (CheckpointHours, 0 for the default). Rollback versions still read it.
func (p vmPointPolicy) tcHours() int {
	if p.CheckpointHours <= 0 {
		return tcDefaultHours
	}
	return p.CheckpointHours
}

// tcWarnHours is when a kept checkpoint becomes a warning
// (CheckpointWarnHours, 0 for the default).
func (p vmPointPolicy) tcWarnHours() int {
	if p.CheckpointWarnHours <= 0 {
		return tcDefaultWarnHours
	}
	return p.CheckpointWarnHours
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
	// Hold says why a kept checkpoint is not removed yet (the fix-up or
	// role checks have not passed, Windows does not answer); the sweep
	// writes it.
	Hold string `json:"hold,omitempty"`
	// Adopted is set for a checkpoint of this application's name found on
	// a VM this application made, which no record named (a cutover whose
	// VM could not start, from a version that lost the record).
	Adopted bool `json:"adopted,omitempty"`
	// RemovedAt is when the removal was confirmed: the checkpoint gone and
	// the VM's disks back on their .vhdx files.
	RemovedAt time.Time `json:"removedAt,omitempty"`
	// Busy is set while a go back or removal runs, Percent with Hyper-V's
	// merge progress (-1 while it reports none), and Old once the
	// checkpoint is past the warning age (none saved).
	Busy    string `json:"busy,omitempty"`
	Percent int    `json:"percent,omitempty"`
	Old     bool   `json:"old,omitempty"`
}

// tcKeptState says whether a record's checkpoint is still on its VM.
func tcKeptState(state string) bool { return state == tcStateKept || state == tcStateRestored }

// tcStore keeps the records in LocalAppData Rollback\target-checkpoints.json.
type tcStore struct {
	mu       sync.Mutex
	path     string
	items    []tcRecord
	busy     map[string]string
	percent  map[string]int
	warnHrs  int
	now      func() time.Time
	scan     *tcScanView
	scanning bool
}

func newTCStore(path string) *tcStore {
	s := &tcStore{path: path, busy: map[string]string{}, percent: map[string]int{}, now: time.Now}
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
	now := s.now()
	for _, r := range s.items {
		s.decorateLocked(&r, now)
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
			s.decorateLocked(&r, s.now())
			return r, true
		}
	}
	return tcRecord{}, false
}

// decorateLocked adds what is not saved: what runs, the merge progress
// and whether the checkpoint is past the warning age.
func (s *tcStore) decorateLocked(r *tcRecord, now time.Time) {
	r.Busy = s.busy[r.ID]
	if p, ok := s.percent[r.ID]; ok && r.Busy != "" {
		r.Percent = p
	}
	r.Old = tcKeptState(r.State) && !r.Created.IsZero() && now.Sub(r.Created) >= time.Duration(s.warnHours())*time.Hour
}

func (s *tcStore) warnHours() int {
	if s.warnHrs <= 0 {
		return tcDefaultWarnHours
	}
	return s.warnHrs
}

// SetWarnHours sets the warning age (Help > Settings).
func (s *tcStore) SetWarnHours(hours int) {
	s.mu.Lock()
	s.warnHrs = hours
	s.mu.Unlock()
}

// Progress keeps what a running removal reports: its step and Hyper-V's
// merge percentage (-1 when it reports none).
func (s *tcStore) Progress(id, step string, percent int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.busy[id] == "" {
		return
	}
	s.busy[id] = step
	s.percent[id] = percent
}

// SetHold stores why a kept checkpoint waits, saved only when it changes.
func (s *tcStore) SetHold(id, hold string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.items {
		if s.items[i].ID == id && s.items[i].Hold != hold {
			s.items[i].Hold = hold
			s.saveLocked()
		}
	}
}

// ForVM lists the records of one VM (by Hyper-V ID), newest first.
func (s *tcStore) ForVM(hyperVID string) []tcRecord {
	out := []tcRecord{}
	for _, r := range s.List() {
		if strings.EqualFold(r.HyperVID, hyperVID) {
			out = append(out, r)
		}
	}
	return out
}

// HasCheckpoint says whether a checkpoint ID is recorded (in any state).
func (s *tcStore) HasCheckpoint(checkpointID string) (tcRecord, bool) {
	for _, r := range s.List() {
		if checkpointID != "" && strings.EqualFold(r.CheckpointID, checkpointID) {
			return r, true
		}
	}
	return tcRecord{}, false
}

// Adopt records a checkpoint of this application's name found on a VM
// this application made, unless that checkpoint is recorded already. It
// returns the record and whether it was new.
func (s *tcStore) Adopt(r tcRecord) (tcRecord, bool) {
	s.mu.Lock()
	for _, existing := range s.items {
		if strings.EqualFold(existing.CheckpointID, r.CheckpointID) {
			if !tcKeptState(existing.State) {
				// It was marked removed or gone, yet it is on the VM: kept again.
				for i := range s.items {
					if s.items[i].ID == existing.ID {
						s.items[i].State, s.items[i].Note, s.items[i].Updated = tcStateKept, "Found on the VM again.", s.now().UTC()
						existing = s.items[i]
					}
				}
				s.saveLocked()
			}
			s.mu.Unlock()
			return existing, false
		}
	}
	s.mu.Unlock()
	r.Adopted = true
	s.Add(r)
	got, _ := s.HasCheckpoint(r.CheckpointID)
	return got, true
}

// MarkVMGone marks every kept checkpoint of a VM that was removed (Delete
// the new VM, a leftover's clean-up): Hyper-V removed its checkpoints with
// it.
func (s *tcStore) MarkVMGone(hyperVID, why string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := false
	for i := range s.items {
		if strings.EqualFold(s.items[i].HyperVID, hyperVID) && tcKeptState(s.items[i].State) {
			s.items[i].State, s.items[i].Note, s.items[i].Updated, s.items[i].Hold = tcStateGone, why, s.now().UTC(), ""
			changed = true
		}
	}
	if changed {
		s.saveLocked()
	}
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
			if !tcKeptState(r.State) {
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
	delete(s.percent, id)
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

// Due lists kept checkpoints that are not busy, with what ready says about
// each: whether it may be removed now and, when not, why it waits.
func (s *tcStore) Due(now time.Time, ready func(r tcRecord) (bool, string)) []tcRecord {
	out := []tcRecord{}
	for _, r := range s.List() {
		if !tcKeptState(r.State) || r.Busy != "" {
			continue
		}
		ok, hold := ready(r)
		s.SetHold(r.ID, hold)
		if ok {
			out = append(out, r)
		}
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
// goes on. A checkpoint of that name already on the VM is reported instead
// of a second one, so checkpoints never stack.
func tcCheckpointScript(report string) string {
	return "try { $simmCp = @(Hyper-V\\Get-VMSnapshot -VM $vm -ErrorAction SilentlyContinue | Where-Object { $_.Name -eq " + vmPSQuote(tcFirstStartName) + " -or $_.Name -eq " + vmPSQuote(tcOldFirstStartName) + " }) | Select-Object -First 1; " +
		"if (-not $simmCp) { $simmCp = Hyper-V\\Checkpoint-VM -VM $vm -SnapshotName " + vmPSQuote(tcFirstStartName) + " -Passthru -ErrorAction Stop }; " +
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
// while the VM runs. With needHeartbeat (the automatic removal) it removes
// nothing unless the VM runs and Windows answers its heartbeat, and says
// why with TC-WAIT. The merge is followed with tcMergeScript.
func tcRemoveScript(r tcRecord, needHeartbeat bool) string {
	s := tcFindVM(r)
	if needHeartbeat {
		s += "if ([string]$vm.State -ne 'Running') { Write-Output ('TC-WAIT ' + $vm.Name + ' is ' + [string]$vm.State + ', not running.'); return }\n"
		s += "if ([string]$vm.Heartbeat -notlike 'Ok*') { Write-Output ('TC-WAIT Windows in ' + $vm.Name + ' does not answer its heartbeat yet.'); return }\n"
	}
	s += "Hyper-V\\Remove-VMSnapshot -VMSnapshot $cp -Confirm:$false\n"
	s += "Write-Output 'TC-REMOVING'\n"
	return s
}

// tcRollbackScript is the removal after Roll back: the new VM must be off;
// a first-start checkpoint is applied first, so the VM and its copies are
// as they were before Windows first ran on Hyper-V, then it is removed. A
// fix-up checkpoint is only removed.
func tcRollbackScript(r tcRecord) string {
	s := tcFindVM(r)
	s += "if ([string]$vm.State -ne 'Off') { Write-Output ('TC-WAIT ' + $vm.Name + ' is ' + [string]$vm.State + '; it is turned back to its checkpoint only while it is off.'); return }\n"
	if r.Name == tcFirstStartName || r.Name == tcOldFirstStartName {
		s += "Hyper-V\\Restore-VMSnapshot -VMSnapshot $cp -Confirm:$false\n"
		s += "Write-Output ('Turned ' + $vm.Name + ' back to the checkpoint ' + $cp.Name + '.')\n"
		s += "$cp = @(Hyper-V\\Get-VMSnapshot -VM $vm | Where-Object { [string]$_.Id -eq " + vmPSQuote(r.CheckpointID) + " })[0]\n"
	}
	s += "Hyper-V\\Remove-VMSnapshot -VMSnapshot $cp -Confirm:$false\n"
	s += "Write-Output 'TC-REMOVING'\n"
	return s
}

// tcMergeScript reads, without changing anything, whether the checkpoint
// is still on the VM, how many checkpoints the VM has, the files its disks
// use and what Hyper-V says it is doing (its merge percentage).
func tcMergeScript(r tcRecord) string {
	find := r
	find.CheckpointID = ""
	s := tcFindVM(find)
	s += fmt.Sprintf("$all = @(Hyper-V\\Get-VMSnapshot -VM $vm -ErrorAction SilentlyContinue)\n$mine = @($all | Where-Object { [string]$_.Id -eq %s })\n", vmPSQuote(r.CheckpointID))
	s += "$paths = @(Hyper-V\\Get-VMHardDiskDrive -VM $vm | ForEach-Object { [string]$_.Path })\n"
	s += "$v = Hyper-V\\Get-VM -Id $vm.Id\n"
	s += "Write-Output ('" + tcMergePrefix + "' + (@{ present = ($mine.Count -gt 0); others = ($all.Count - $mine.Count); paths = $paths; status = [string]$v.Status; state = [string]$v.State } | ConvertTo-Json -Compress))\n"
	return s
}

const tcMergePrefix = "TC-MERGE "

// tcMergeState is tcMergeScript's answer.
type tcMergeState struct {
	Present bool           `json:"present"`
	Others  int            `json:"others"`
	Paths   dxList[string] `json:"paths"`
	Status  string         `json:"status"`
	State   string         `json:"state"`
}

func tcParseMerge(lines []string) (tcMergeState, bool) {
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if strings.HasPrefix(line, tcMergePrefix) {
			var m tcMergeState
			if json.Unmarshal([]byte(strings.TrimPrefix(line, tcMergePrefix)), &m) == nil {
				return m, true
			}
		}
	}
	return tcMergeState{}, false
}

// Done says whether the removal is finished: the checkpoint is gone and,
// unless other checkpoints remain, no disk runs on an .avhdx file any more.
func (m tcMergeState) Done() bool {
	if m.Present {
		return false
	}
	if m.Others > 0 {
		return true
	}
	return len(m.AVHDX()) == 0
}

// AVHDX lists the disk files that are differencing disks of a checkpoint.
func (m tcMergeState) AVHDX() []string {
	out := []string{}
	for _, p := range m.Paths {
		if strings.HasSuffix(strings.ToLower(strings.TrimSpace(p)), ".avhdx") {
			out = append(out, p)
		}
	}
	return out
}

var tcPercentPattern = regexp.MustCompile(`(\d{1,3})\s*%`)

// Percent is the merge percentage Hyper-V shows in the VM's status
// ("Merging disks (45%)"), -1 when it shows none.
func (m tcMergeState) Percent() int {
	if match := tcPercentPattern.FindStringSubmatch(m.Status); match != nil {
		if n, err := strconv.Atoi(match[1]); err == nil && n <= 100 {
			return n
		}
	}
	return -1
}

// tcWaitReason reads a TC-WAIT line.
func tcWaitReason(lines []string) string {
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "TC-WAIT ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "TC-WAIT "))
		}
	}
	return ""
}

// tcOutcome reads the TC- line of a script's output.
func tcOutcome(lines []string) string {
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		switch line {
		case "TC-GONE", "TC-RESTORED", "TC-REMOVED", "TC-REMOVING":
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
	return "Checkpoint \"" + tcLabel(r.Name) + "\" was taken before the new VM's first start; Go back to it from this VM's row until the fix-up and checks pass, when it is removed by itself."
}

// BeginScan marks a scan running; only one runs at a time.
func (s *tcStore) BeginScan() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.scanning {
		return false
	}
	s.scanning = true
	return true
}

// EndScan keeps a scan's result, adopts this application's unrecorded
// checkpoints and marks records whose checkpoint was found gone.
func (s *tcStore) EndScan(res *tcScanResult) {
	if res != nil {
		for _, r := range res.Adopt {
			s.Adopt(r)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scanning = false
	if res == nil {
		return
	}
	view := res.View
	s.scan = &view
	gone := map[string]bool{}
	for _, id := range res.Gone {
		gone[id] = true
	}
	changed := false
	for i := range s.items {
		if gone[s.items[i].ID] && tcKeptState(s.items[i].State) && s.busy[s.items[i].ID] == "" {
			s.items[i].State, s.items[i].Note, s.items[i].Hold, s.items[i].Updated = tcStateGone, "The checkpoint was no longer on the VM; it was removed outside this application.", "", s.now().UTC()
			changed = true
		}
	}
	// Findings of this application's own checkpoints carry their record.
	for i := range s.scan.Findings {
		f := &s.scan.Findings[i]
		if f.CheckpointID == "" || f.RecordID != "" {
			continue
		}
		for _, r := range s.items {
			if strings.EqualFold(r.CheckpointID, f.CheckpointID) {
				f.RecordID, f.Owned = r.ID, true
			}
		}
	}
	if changed {
		s.saveLocked()
	}
}

// Scan returns the latest scan (nil before the first one).
func (s *tcStore) Scan() *tcScanView {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.scan == nil {
		if s.scanning {
			return &tcScanView{Running: true, Findings: []tcFinding{}}
		}
		return nil
	}
	view := *s.scan
	view.Running = s.scanning
	return &view
}
