package main

// First-start checkpoints are removed as a step of their own (owner,
// 2026-12-06: MCHCDentalSQL-Replacement kept "Before first start" for four
// days, its .avhdx grew and Acronis refused application-aware backups).
// The sweep removes a recorded checkpoint once the VM's fix-up and role
// checks pass (or, with neither, once it ran an hour with Windows
// answering), follows Hyper-V's merge and marks it removed only when the
// checkpoint is gone and the VM's disks are back on .vhdx files. The scan
// lists every checkpoint on every Hyper-V host and node this application
// reaches, adopts this application's own checkpoints on VMs it made that no
// record named, and reports every other checkpoint without offering to
// remove it.

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// tcReadyInput is what the sweep knows about one kept checkpoint's VM.
type tcReadyInput struct {
	Record     tcRecord
	Fix        *guestFixStatus
	Roles      []string
	RoleCheck  *rcStatus
	RolledBack bool
	Now        time.Time
}

// Modes of a removal.
const (
	tcModeRunning  = "running"  // the VM runs with Windows answering; merged live
	tcModeRollback = "rollback" // the VM was rolled back; applied, then removed while off
)

// tcJudgeReady says whether a kept checkpoint may be removed now, how, and
// when not, why it waits (shown on the VM's row).
func tcJudgeReady(in tcReadyInput) (mode, hold string) {
	r := in.Record
	if in.RolledBack {
		return tcModeRollback, ""
	}
	fix := in.Fix
	// A fix-up that started before this checkpoint belongs to an earlier
	// VM of the same name (a migration done again): it says nothing here.
	if fix != nil && !r.Created.IsZero() && fix.Started.Before(r.Created.Add(-time.Minute)) {
		fix = nil
	}
	if fix == nil {
		if in.Now.Sub(r.Created) < tcSettle {
			return "", "Removed once the new VM has run for an hour with Windows answering (" + uiClock(r.Created.Add(tcSettle)) + ")."
		}
		return tcModeRunning, ""
	}
	switch fix.State {
	case guestFixWaiting, guestFixRunning:
		return "", "Removed once the fix-up finishes and passes."
	case guestFixFailed:
		return "", "The fix-up failed, so the checkpoint is kept for Go back. Fix up now or Mark as fixed up, and it is removed after."
	}
	if len(in.Roles) > 0 && !rcGatesDone(in.RoleCheck) {
		if in.RoleCheck != nil && (in.RoleCheck.State == rcFailed) {
			return "", "The role checks failed, so the checkpoint is kept for Go back. Once they pass, or are marked checked by hand, it is removed."
		}
		return "", "Removed once the " + rcRoleWords(in.Roles) + " checks pass."
	}
	return tcModeRunning, ""
}

// rcRoleWords names roles in plain words for a hold.
func rcRoleWords(roles []string) string {
	words := []string{}
	for _, role := range roles {
		switch role {
		case "sql":
			words = append(words, "SQL Server")
		case "dc":
			words = append(words, "domain controller")
		default:
			words = append(words, role)
		}
	}
	if len(words) == 0 {
		return "role"
	}
	return strings.Join(words, " and ")
}

// tcOursName says whether a checkpoint name is one this application gives.
func tcOursName(name string) bool {
	switch name {
	case tcFirstStartName, tcOldFirstStartName, tcFixupName, tcOldFixupName:
		return true
	}
	return false
}

const tcScanPrefix = "SIMM-TCSCAN "

// tcScanScript lists, without changing anything, every VM on the computer
// it runs on that has a checkpoint or a disk on an .avhdx file. report is
// the report style of the place it runs ("[Console]::Out.WriteLine(%s)" on
// this computer, "Write-Output (%s)" through remoting).
func tcScanScript(report string) string {
	var s strings.Builder
	s.WriteString("$ErrorActionPreference = 'Stop'\nImport-Module Hyper-V\n$out = @()\n")
	s.WriteString("foreach ($vm in @(Hyper-V\\Get-VM)) {\n")
	s.WriteString("  $cps = @(Hyper-V\\Get-VMSnapshot -VM $vm -ErrorAction SilentlyContinue | ForEach-Object { @{ id = [string]$_.Id; name = [string]$_.Name; created = $_.CreationTime.ToUniversalTime().ToString('o'); type = [string]$_.SnapshotType } })\n")
	s.WriteString("  $av = @(Hyper-V\\Get-VMHardDiskDrive -VM $vm -ErrorAction SilentlyContinue | Where-Object { [string]$_.Path -like '*.avhdx' } | ForEach-Object { [string]$_.Path })\n")
	s.WriteString("  if ($cps.Count -gt 0 -or $av.Count -gt 0) { $out += @{ id = [string]$vm.Id; name = [string]$vm.Name; state = [string]$vm.State; checkpoints = $cps; avhdx = $av } }\n")
	s.WriteString("}\n")
	fmt.Fprintf(&s, report+"\n", "'"+tcScanPrefix+"' + (@{ computer = $env:COMPUTERNAME; vms = $out } | ConvertTo-Json -Depth 5 -Compress)")
	return s.String()
}

type tcScanCp struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Created string `json:"created"`
	Type    string `json:"type"`
}

type tcScanVM struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	State       string           `json:"state"`
	Checkpoints dxList[tcScanCp] `json:"checkpoints"`
	AVHDX       dxList[string]   `json:"avhdx"`
}

type tcScanAnswer struct {
	Computer string           `json:"computer"`
	VMs      dxList[tcScanVM] `json:"vms"`
}

func tcParseScan(lines []string) (tcScanAnswer, bool) {
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if strings.HasPrefix(line, tcScanPrefix) {
			var a tcScanAnswer
			if json.Unmarshal([]byte(strings.TrimPrefix(line, tcScanPrefix)), &a) == nil {
				return a, true
			}
		}
	}
	return tcScanAnswer{}, false
}

// tcFinding is one checkpoint (or one VM on .avhdx files with none).
type tcFinding struct {
	Computer     string    `json:"computer"`
	VM           string    `json:"vm"`
	VMID         string    `json:"vmId"`
	VMState      string    `json:"vmState,omitempty"`
	CheckpointID string    `json:"checkpointId,omitempty"`
	Name         string    `json:"name,omitempty"`
	Type         string    `json:"type,omitempty"`
	Created      time.Time `json:"created,omitempty"`
	Owned        bool      `json:"owned"`
	RecordID     string    `json:"recordId,omitempty"`
	Old          bool      `json:"old,omitempty"`
	AVHDX        []string  `json:"avhdx,omitempty"`
	Status       string    `json:"status"`
	Note         string    `json:"note"`
}

// tcScanView is the latest scan.
type tcScanView struct {
	At        time.Time         `json:"at,omitempty"`
	Computers []string          `json:"computers"`
	Errors    map[string]string `json:"errors,omitempty"`
	Findings  []tcFinding       `json:"findings"`
	Running   bool              `json:"running,omitempty"`
}

// tcScanResult is what tcJudgeScan works out: the view, checkpoints to
// adopt, and records whose checkpoint is no longer on its VM.
type tcScanResult struct {
	View  tcScanView
	Adopt []tcRecord
	Gone  []string
}

// tcJudgeScan turns the answers into findings. known maps the Hyper-V IDs
// (lower case) of VMs this application made to their names: only there is
// an unrecorded checkpoint of this application's name adopted. Nothing a
// record does not name is ever offered for removal.
func tcJudgeScan(answers []tcScanAnswer, errs map[string]string, records []tcRecord, known map[string]string, now time.Time, warnHours int) tcScanResult {
	if warnHours <= 0 {
		warnHours = tcDefaultWarnHours
	}
	warn := time.Duration(warnHours) * time.Hour
	byCp := map[string]tcRecord{}
	for _, r := range records {
		if r.CheckpointID != "" {
			byCp[strings.ToLower(r.CheckpointID)] = r
		}
	}
	res := tcScanResult{View: tcScanView{At: now.UTC(), Errors: errs, Findings: []tcFinding{}}}
	seenVM := map[string]map[string]bool{}
	for _, answer := range answers {
		res.View.Computers = append(res.View.Computers, answer.Computer)
		for _, vm := range answer.VMs {
			vmKey := strings.ToLower(vm.ID)
			if seenVM[vmKey] == nil {
				seenVM[vmKey] = map[string]bool{}
			}
			for _, cp := range vm.Checkpoints {
				seenVM[vmKey][strings.ToLower(cp.ID)] = true
				f := tcFinding{Computer: answer.Computer, VM: vm.Name, VMID: vm.ID, VMState: vm.State, CheckpointID: cp.ID, Name: cp.Name, Type: cp.Type, AVHDX: []string(vm.AVHDX)}
				if t, err := time.Parse(time.RFC3339, cp.Created); err == nil {
					f.Created = t
				}
				f.Old = !f.Created.IsZero() && now.Sub(f.Created) >= warn
				if r, ok := byCp[strings.ToLower(cp.ID)]; ok && strings.EqualFold(r.HyperVID, vm.ID) {
					f.Owned, f.RecordID = true, r.ID
				} else if name, ok := known[vmKey]; ok && tcOursName(cp.Name) {
					why := "first start"
					if cp.Name == tcFixupName || cp.Name == tcOldFixupName {
						why = "fix-up"
					}
					res.Adopt = append(res.Adopt, tcRecord{VM: firstNonEmpty(vm.Name, name), HyperVID: vm.ID, Host: answer.Computer, CheckpointID: cp.ID, Name: cp.Name, Why: why, Created: f.Created, Note: "Found on the VM; no record named it."})
					f.Owned = true
				}
				age := ""
				if !f.Created.IsZero() {
					age = " for " + tcAge(now.Sub(f.Created))
				}
				switch {
				case f.Owned && f.Old:
					f.Status = hvCheckFail
					f.Note = "Made by this application and kept" + age + ". It is now a data-loss risk if applied, and it blocks application-aware backups. Remove it."
				case f.Owned:
					f.Status = hvCheckWarn
					f.Note = "Made by this application" + age + "; removed once the VM's checks pass."
				case f.Old:
					f.Status = hvCheckWarn
					f.Note = "Not made by this application, kept" + age + ". Listed only: remove it in Hyper-V Manager if it is no longer needed."
				default:
					f.Status = hvCheckPass
					f.Note = "Not made by this application. Listed only."
				}
				if tcOursName(cp.Name) && !f.Owned {
					f.Note = "Named like this application's checkpoints, but on a VM this application did not make, so it is only reported."
				}
				res.View.Findings = append(res.View.Findings, f)
			}
			if len(vm.Checkpoints) == 0 && len(vm.AVHDX) > 0 {
				res.View.Findings = append(res.View.Findings, tcFinding{Computer: answer.Computer, VM: vm.Name, VMID: vm.ID, VMState: vm.State, AVHDX: []string(vm.AVHDX), Status: hvCheckWarn,
					Note: "Runs on .avhdx files with no checkpoint left: Hyper-V may still be merging, or a checkpoint's disks were left behind."})
			}
		}
	}
	// A kept record whose VM was found without its checkpoint: removed
	// outside this application.
	for _, r := range records {
		if !tcKeptState(r.State) || r.CheckpointID == "" {
			continue
		}
		if cps, ok := seenVM[strings.ToLower(r.HyperVID)]; ok && !cps[strings.ToLower(r.CheckpointID)] {
			res.Gone = append(res.Gone, r.ID)
		}
	}
	sort.SliceStable(res.View.Findings, func(i, j int) bool {
		rank := map[string]int{hvCheckFail: 0, hvCheckWarn: 1, hvCheckPass: 2}
		a, b := res.View.Findings[i], res.View.Findings[j]
		if rank[a.Status] != rank[b.Status] {
			return rank[a.Status] < rank[b.Status]
		}
		return a.Created.Before(b.Created)
	})
	sort.Strings(res.View.Computers)
	return res
}

// tcAge is an age in plain words.
func tcAge(d time.Duration) string {
	switch {
	case d >= 48*time.Hour:
		return fmt.Sprintf("%d days", int(d/(24*time.Hour)))
	case d >= 2*time.Hour:
		return fmt.Sprintf("%d hours", int(d/time.Hour))
	case d >= 2*time.Minute:
		return fmt.Sprintf("%d minutes", int(d/time.Minute))
	}
	return "a moment"
}

// The Leftover checkpoints check (check 64) reads the latest scan through
// the "checkpoints" check source, which the Windows side registers.
const (
	tcCheckID     = "leftover-checkpoints"
	tcCheckSource = "checkpoints"
)

func tcCheckResults(view *tcScanView, now time.Time) []hvCheckResult {
	if view == nil {
		return nil
	}
	out := []hvCheckResult{}
	for computer, problem := range view.Errors {
		out = append(out, hvCheckResult{ID: tcCheckID, Target: computer, Item: "Checkpoints", Status: hvCheckFail, Expected: "The host answers", Actual: "Not read: " + problem, Evidence: []string{}})
	}
	for _, f := range view.Findings {
		item := f.VM
		actual := f.Note
		if f.Name != "" {
			item = f.VM + ": " + tcLabel(f.Name)
		}
		evidence := []string{}
		if f.CheckpointID != "" {
			evidence = append(evidence, "Checkpoint ID "+f.CheckpointID)
		}
		if !f.Created.IsZero() {
			evidence = append(evidence, "Taken "+uiWhen(f.Created))
		}
		for _, p := range f.AVHDX {
			evidence = append(evidence, "Disk on "+p)
		}
		out = append(out, hvCheckResult{ID: tcCheckID, Target: f.Computer, Item: item, Status: f.Status, Expected: "No checkpoint of a migrated VM left behind", Actual: actual, Evidence: evidence})
	}
	if len(out) == 0 {
		out = append(out, hvCheckResult{ID: tcCheckID, Target: strings.Join(view.Computers, ", "), Item: "Checkpoints", Status: hvCheckPass, Expected: "No checkpoint of a migrated VM left behind", Actual: "No checkpoints and no .avhdx disks", Evidence: []string{}})
	}
	return out
}

func init() {
	gates := []hvCheckGate{{Step: hvCheckStepWatch, Phase: hvCheckPost}, {Step: "cutover", Phase: hvCheckPost}}
	hvRegisterCheck(hvCheckDef{ID: tcCheckID, Number: 64, Title: "Leftover checkpoints", Gates: gates, Needs: []string{tcCheckSource}, Run: func(in *hvCheckInput) []hvCheckResult {
		if in == nil || in.Sources == nil {
			return nil
		}
		view, _ := in.Sources[tcCheckSource].(*tcScanView)
		return tcCheckResults(view, in.Now)
	}})
}
