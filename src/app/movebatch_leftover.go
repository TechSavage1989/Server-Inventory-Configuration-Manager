package main

// A VM left by an earlier cutover (2026-12-01, owner on MCHCDentalSQL-
// Replacement: the cutover failed with "a VM named ... now exists on the
// Hyper-V host" because an earlier attempt had made that VM, off, with its
// "SIMM before first start" checkpoint, and the row said "It is retried on
// its own"; owner: "i need these kinds of situations to be streamlined and
// not require specific technical knowledge to resolve").
//
// Before a cutover changes anything on the source, the plan looks for a VM
// of the new VM's name on the Hyper-V host (FindLeftover, read only). When
// one is there the cutover does not start, nothing counts as a failure, and
// the row explains what it found and whether it is this application's own:
// its ID is the one the plan recorded, or its notes say this application
// moved it, and every disk it has is one of this VM's copies or a
// checkpoint file on top of one. Only such a VM, and only while it is off,
// is offered **Clean up and cut over again** (BeginLeftoverCleanup): read it
// again (same ID, still ours, still off), remove its cluster role and the
// VM by its ID, discard the checkpoint files it ran on (never merged into
// the copies, never the copies themselves), check the copies when the VM
// ran on them directly (each record rebuilt from what the copy holds, so
// the final round sends what differs), then cut over at once; the cutover
// copies the last changes and verifies every disk as always. A VM that is
// not ours, or not off, is never touched: the row says why.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// mbLeftoverInfo is what the host has under the new VM's name.
type mbLeftoverInfo struct {
	Found bool   `json:"found"`
	ID    string `json:"id"`
	Name  string `json:"name"`
	State string `json:"state"`
	Notes string `json:"notes"`
	// Created is the VM's creation time as the host reports it (RFC 3339).
	Created   string `json:"created"`
	Clustered bool   `json:"clustered"`
	// Count is how many VMs on the host have the name.
	Count int `json:"count"`
	// Elsewhere names the cluster node that owns a clustered role of this
	// name when the host itself has no such VM.
	Elsewhere string `json:"elsewhere"`
	// ElsewhereID is the Hyper-V ID of that clustered role's VM, when the
	// cluster could say.
	ElsewhereID string           `json:"elsewhereId"`
	Disks       []mbLeftoverDisk `json:"disks"`
	Checkpoints []string         `json:"checkpoints"`
	Host        string           `json:"host"`
	Error       string           `json:"error"`
	// AvailableMB is the host's available memory (free and standby), 0
	// when it could not be read.
	AvailableMB int64 `json:"availableMB"`
}

type mbLeftoverDisk struct {
	Path string `json:"path"`
	// Copy is true when the disk is one of the copies itself; OnCopy when
	// it is a checkpoint (differencing) file whose chain ends in one.
	Copy   bool `json:"copy"`
	OnCopy bool `json:"onCopy"`
}

// mbLeftover is a VM found under the new VM's name, kept on the plan VM.
type mbLeftover struct {
	Found   time.Time `json:"found"`
	ID      string    `json:"id,omitempty"`
	Name    string    `json:"name"`
	Host    string    `json:"host,omitempty"`
	State   string    `json:"state,omitempty"`
	Created string    `json:"created,omitempty"`
	// Ours is true when it is this application's VM on this VM's copies;
	// CanClean when Clean up and cut over again may remove it now.
	Ours     bool `json:"ours"`
	CanClean bool `json:"canClean"`
	// Direct is true when a disk is a copy itself (the VM may have written
	// to it), so the copies are checked before the cutover.
	Direct bool `json:"direct,omitempty"`
	// FromCutover is true when the cutover that just ran made this VM and
	// then failed; CreateError is why (shown in place of "an earlier
	// cutover left", which hid the real reason and invited a loop).
	FromCutover bool   `json:"fromCutover,omitempty"`
	CreateError string `json:"createError,omitempty"`
	// Adoptable is true when Use this VM and finish the cutover is offered:
	// this application's VM (by ID) on this VM's copies, made by a cutover
	// that failed (this one, or one recorded before 3.4.14 as "an earlier
	// cutover left" and since started by hand).
	Adoptable   bool     `json:"adoptable,omitempty"`
	Clustered   bool     `json:"clustered,omitempty"`
	Checkpoints []string `json:"checkpoints,omitempty"`
	// Why is the one-line reason; Detail says how it was recognised and
	// what the clean-up does.
	Why    string `json:"why"`
	Detail string `json:"detail,omitempty"`
	// Step is the running clean-up step (check, delete, copies, "" when
	// none), Percent its progress, Error its last failure.
	Step    string `json:"step,omitempty"`
	Percent int    `json:"percent,omitempty"`
	Error   string `json:"error,omitempty"`
}

const (
	mbLOStepCheck  = "check"
	mbLOStepDelete = "delete"
	mbLOStepCopies = "copies"
)

// errMBLeftover stops a cutover before it changes anything.
var errMBLeftover = errors.New("a VM of this name is already on the Hyper-V host")

// mbLeftoverTarget can look for a VM left under the new VM's name.
type mbLeftoverTarget interface {
	FindLeftover(ctx context.Context, plan *mbPlan, vm *mbVM) (mbLeftoverInfo, error)
}

// mbMemoryTarget says how much memory the new VM is given.
type mbMemoryTarget interface {
	MemoryNeedMB(plan *mbPlan, vm *mbVM) (int64, error)
}

// mbMemoryShort is why a cutover must not start: the new VM is started at
// cutover and the host it is created on has less memory available than the
// VM is given, so it could not start after the source is shut down. "" when
// it fits or either figure is unknown.
func mbMemoryShort(plan *mbPlan, vm *mbVM, needMB int64, info mbLeftoverInfo) string {
	if !mbSettingsFor(plan.Settings, vm).StartVMs || needMB <= 0 || info.AvailableMB <= 0 || info.AvailableMB >= needMB+mbMemoryHeadroomMB(needMB) {
		return ""
	}
	host := info.Host
	if host == "" {
		host = "the Hyper-V host"
	}
	return fmt.Sprintf("The cutover did not start and nothing was changed: %s has %s of memory available and %s is given %s, which needs about %s free to start once Hyper-V's own share is counted, so the new VM could not start. Free memory on %s (move or shut down other VMs there) or give the VM less memory, then cut over again.",
		host, vmMemText(info.AvailableMB), vm.Name, vmMemText(needMB), vmMemText(needMB+mbMemoryHeadroomMB(needMB)), host)
}

// mbMemoryHeadroomMB is what a VM needs on top of its own memory to start:
// Hyper-V's per-VM overhead and the share of available memory (standby
// cache, the host's reserve) it cannot hand to a new VM. DESK2107VM1
// (2026-12-01) passed a check of available memory against its 16 GB alone
// and then failed to start with "Not enough memory in the system".
func mbMemoryHeadroomMB(needMB int64) int64 {
	return 1024 + needMB/16
}

func vmMemText(mb int64) string {
	if mb >= 1024 {
		return fmt.Sprintf("%.1f GB", float64(mb)/1024)
	}
	return fmt.Sprintf("%d MB", mb)
}

// mbLeftoverOurNote is true for notes this application writes on a VM it
// creates (vmHyperVPlan's default and the migration plan's own).
func mbLeftoverOurNote(notes string) bool {
	n := strings.TrimSpace(notes)
	return strings.HasPrefix(n, "Moved ") && strings.Contains(n, "Server Inventory and Migration Manager")
}

// mbJudgeLeftover decides what a found VM is. It returns nil when the host
// has no VM of the name.
func mbJudgeLeftover(plan *mbPlan, vm *mbVM, info mbLeftoverInfo, now time.Time) *mbLeftover {
	name := vm.Name
	if !info.Found && info.Elsewhere == "" {
		return nil
	}
	lo := &mbLeftover{Found: now.UTC(), ID: info.ID, Name: name, Host: info.Host, State: info.State, Created: info.Created, Clustered: info.Clustered, Checkpoints: info.Checkpoints}
	if !info.Found {
		lo.Why = fmt.Sprintf("A clustered VM named %s runs on %s, so the cutover did not start and nothing was changed.", name, info.Elsewhere)
		lo.Detail = "This application looks only at " + info.Host + ", where the plan creates the new VM, and does not remove a VM it cannot check. If it is a VM an earlier cutover made, it can be cleaned up once it is on " + info.Host + "."
		return lo
	}
	if info.Count > 1 {
		lo.Why = fmt.Sprintf("%d VMs named %s are on %s, so the cutover did not start and nothing was changed.", info.Count, name, info.Host)
		lo.Detail = "This application cannot tell which is which, so it leaves them all alone. Rename or remove the ones not wanted, then Check again."
		return lo
	}
	recorded := vm.HyperVID != "" && strings.EqualFold(info.ID, vm.HyperVID) ||
		vm.RolledBack != nil && vm.RolledBack.NewID != "" && strings.EqualFold(info.ID, vm.RolledBack.NewID)
	byNote := mbLeftoverOurNote(info.Notes)
	onCopies := len(info.Disks) > 0
	for _, d := range info.Disks {
		if !d.Copy && !d.OnCopy {
			onCopies = false
		}
		if d.Copy {
			lo.Direct = true
		}
	}
	made := ""
	if t, err := time.Parse(time.RFC3339, info.Created); err == nil {
		made = ", made " + uiWhen(t)
	}
	state := strings.ToLower(info.State)
	if state == "" {
		state = "in an unknown state"
	}
	switch {
	case !recorded && !byNote:
		lo.Why = fmt.Sprintf("A VM named %s that this application did not make is on %s, so the cutover did not start and nothing was changed.", name, info.Host)
		lo.Detail = "It has neither the ID this plan recorded nor this application's notes, so it is left alone. If it should not be there, remove or rename it; otherwise choose another name for the new VM. Then Check again."
		return lo
	case !onCopies:
		lo.Why = fmt.Sprintf("A VM named %s is on %s with disks that are not this plan's copies, so the cutover did not start and nothing was changed.", name, info.Host)
		lo.Detail = "Its notes say this application moved it, but some of its disks are not " + name + "'s copies (or their checkpoint files), so it may be a VM made by another move. It is left alone."
		return lo
	}
	lo.Ours = true
	how := "its notes say this application moved it"
	if recorded {
		how = "it has the ID this plan recorded"
	}
	ran := "It ran on checkpoint files over the copies"
	if len(info.Checkpoints) > 0 {
		ran = "Its checkpoint " + strings.Join(info.Checkpoints, ", ") + " was taken before it started, so anything it did is in checkpoint files"
	}
	if lo.Direct {
		ran = "It used the copies directly, so they may have changed"
	}
	if state != "off" {
		lo.Why = fmt.Sprintf("An earlier cutover left the Hyper-V VM %s on %s and it is %s, so the cutover did not start and nothing was changed.", name, info.Host, state)
		lo.Detail = "It is this application's own VM (" + how + ", and its disks are this plan's copies), but it is not off, so it may be in use and is left alone. " + ran + ". If it should not run, shut it down and press Check again; Clean up and cut over again is then offered."
		return lo
	}
	lo.CanClean = true
	lo.Why = fmt.Sprintf("An earlier cutover left the Hyper-V VM %s (off%s) on %s, so this cutover did not start and nothing was changed.", name, made, info.Host)
	detail := "It is this application's own VM: " + how + ", and its disks are this plan's copies. " + ran + ". Clean up and cut over again removes that VM"
	if info.Clustered || mbSettingsFor(plan.Settings, vm).Cluster {
		detail += " and its failover cluster role"
	}
	if lo.Direct {
		detail += ", checks the copies so only what differs is copied, then cuts over."
	} else {
		detail += " and discards those checkpoint files (they are not merged, so the copies stay as the plan made them), then cuts over."
	}
	detail += " The cutover copies the last changes and verifies every disk as always."
	lo.Detail = detail
	return lo
}

// mbLeftoverFromThisCutover rewrites a VM found right after a failed
// creation: the cutover did run (the source is shut down), it made this VM
// and the creation stopped for createErr. Clean up and cut over again makes
// it again from the same copies, so it fails the same way until the cause
// is fixed; the reason is therefore the first thing said.
func mbLeftoverFromThisCutover(lo *mbLeftover, createErr error) {
	if lo == nil || createErr == nil {
		return
	}
	reason := strings.TrimSpace(createErr.Error())
	lo.FromCutover, lo.CreateError = true, reason
	if !lo.Ours {
		return
	}
	host := lo.Host
	if host == "" {
		host = "the Hyper-V host"
	}
	lo.Why = fmt.Sprintf("The cutover made the new VM %s on %s but could not finish it.", lo.Name, host)
	if mbStartFailedForMemory(reason) {
		lo.Why = fmt.Sprintf("The cutover made the new VM %s on %s, but %s did not have enough free memory to start it.", lo.Name, host, host)
		lo.Detail = "Everything else is done: the disks are copied and verified, the VM is created and the source VM is shut down, so nothing is lost. " +
			"Make room for it (move or shut down another VM on " + host + ", or move this VM's role to a node with free memory in Failover Cluster Manager) and start it, then press Use this VM and finish the cutover. " +
			"Clean up and cut over again would make the same VM again and stop the same way until there is room. To go back instead, start the source VM again."
		return
	}
	lo.Detail = "The source VM is shut down and its last changes are copied and verified, so nothing is lost. " +
		"If the VM only needs a step finished by hand (the reason is shown above), do it and press Use this VM and finish the cutover. " +
		"Clean up and cut over again removes this unfinished VM and makes it again from the same copies; if the reason is still true it stops the same way, so fix that first. " +
		"To go back instead, start the source VM again."
}

// mbStartFailedForMemory is a creation that stopped at Start-VM for lack
// of memory on the host.
func mbStartFailedForMemory(text string) bool {
	t := strings.ToLower(text)
	return strings.Contains(t, "not enough memory") || strings.Contains(t, "0x8007000e") || strings.Contains(t, "outofmemory")
}

// mbLeftoverText is the plan row's and All jobs and servers' line.
func mbLeftoverText(lo *mbLeftover) string {
	switch lo.Step {
	case mbLOStepCheck:
		return "Cleaning up: checking the VM " + lo.Name + " again."
	case mbLOStepDelete:
		return "Cleaning up: removing the VM " + lo.Name + " an earlier cutover left."
	case mbLOStepCopies:
		return fmt.Sprintf("Cleaning up: checking the copies (%d%%).", lo.Percent)
	}
	text := lo.Why
	if lo.Error != "" {
		text += " Clean-up failed: " + lo.Error
	}
	return text
}

// mbLeftoverBusy is true while a clean-up runs.
func mbLeftoverBusy(vm *mbVM) bool { return vm.Leftover != nil && vm.Leftover.Step != "" }

// CheckLeftover looks for a VM under the new VM's name now (read only) and
// keeps what it found on the plan VM.
func (r *mbRunner) CheckLeftover(ctx context.Context, id, vmID string) (*mbLeftover, error) {
	target, ok := r.target.(mbLeftoverTarget)
	if !ok {
		return nil, errors.New("this computer cannot look at Hyper-V VMs")
	}
	r.mu.Lock()
	plan, err := r.planLocked(id)
	if err != nil {
		r.mu.Unlock()
		return nil, err
	}
	vm := mbFindVM(plan, vmID)
	if vm == nil {
		r.mu.Unlock()
		return nil, errors.New("the VM is no longer in the plan")
	}
	if mbLeftoverBusy(vm) {
		lo := *vm.Leftover
		r.mu.Unlock()
		return &lo, nil
	}
	planCopy, vmCopy := *plan, *vm
	vmCopy.Disks = append([]string(nil), vm.Disks...)
	r.mu.Unlock()
	info, err := target.FindLeftover(ctx, &planCopy, &vmCopy)
	if err != nil {
		return nil, err
	}
	lo := mbJudgeLeftover(&planCopy, &vmCopy, info, r.now())
	r.mu.Lock()
	defer r.mu.Unlock()
	if plan, err = r.planLocked(id); err != nil {
		return nil, err
	}
	if vm = mbFindVM(plan, vmID); vm == nil || mbLeftoverBusy(vm) {
		return lo, nil
	}
	vm.Leftover = lo
	mbMarkAdoptable(vm, lo)
	if lo == nil {
		r.logFor(vm.Name, "No VM named "+vm.Name+" is on the Hyper-V host any more; it can be cut over.")
		if vm.State == mbFailed && mbNameTakenError(vm.Error) {
			vm.State, vm.Error = mbReadyOrWaiting(vm), ""
		}
	}
	_ = r.saveLocked()
	return lo, nil
}

// mbNameTakenError is a cutover refused because the new VM's name is used.
func mbNameTakenError(text string) bool {
	return strings.Contains(text, "now exists on the Hyper-V host") || strings.Contains(text, "already exists on this host") || strings.Contains(text, "already on the Hyper-V host")
}

// mbReadyOrWaiting is the state of a VM that is not copying or cut over.
func mbReadyOrWaiting(vm *mbVM) string {
	if vm.Seeded {
		return mbReady
	}
	return mbWaiting
}

// BeginLeftoverCleanup starts Clean up and cut over again for one VM. It
// works whether or not a leftover was found before: it always reads the
// host again first and removes only a VM mbJudgeLeftover allows.
func (r *mbRunner) BeginLeftoverCleanup(id, vmID string) error {
	finder, ok := r.target.(mbLeftoverTarget)
	deleter, ok2 := r.target.(mbRollbackTarget)
	if !ok || !ok2 {
		return errors.New("this computer cannot remove Hyper-V VMs")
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
	case mbLeftoverBusy(vm):
		err = errors.New(vm.Name + " is already being cleaned up")
	case vm.State == mbCopying:
		err = errors.New(vm.Name + " is copying; try again when the round ends")
	case mbVerifyRunning(vm):
		err = errors.New(vm.Name + "'s copies are being verified; try again when that ends")
	default:
		if why := mbCanCutOver(vm); why != "" {
			err = errors.New(why)
		}
	}
	if err != nil {
		r.mu.Unlock()
		return err
	}
	if vm.Leftover == nil {
		vm.Leftover = &mbLeftover{Name: vm.Name, Found: r.now().UTC()}
	}
	vm.Leftover.Step, vm.Leftover.Percent, vm.Leftover.Error = mbLOStepCheck, 0, ""
	vm.CutoverAt = time.Time{}
	_ = r.saveLocked()
	planCopy, vmCopy := *plan, *vm
	vmCopy.Disks = append([]string(nil), vm.Disks...)
	r.mu.Unlock()
	go r.runLeftoverCleanup(finder, deleter, &planCopy, &vmCopy)
	return nil
}

func (r *mbRunner) runLeftoverCleanup(finder mbLeftoverTarget, deleter mbRollbackTarget, plan *mbPlan, vm *mbVM) {
	log := func(text string) { r.logFor(vm.Name, text) }
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Hour)
	defer cancel()
	set := func(change func(*mbVM)) {
		r.mu.Lock()
		defer r.mu.Unlock()
		p, err := r.planLocked(plan.ID)
		if err != nil {
			return
		}
		if v := mbFindVM(p, vm.ID); v != nil && v.Leftover != nil {
			change(v)
			_ = r.saveLocked()
		}
	}
	step := func(name string) { set(func(v *mbVM) { v.Leftover.Step, v.Leftover.Percent = name, 0 }) }
	err := func() error {
		info, err := finder.FindLeftover(ctx, plan, vm)
		if err != nil {
			return errors.New("the Hyper-V host could not be read: " + err.Error())
		}
		lo := mbJudgeLeftover(plan, vm, info, r.now())
		if lo == nil {
			log("No VM named " + vm.Name + " is on the Hyper-V host now; cutting over.")
			return nil
		}
		set(func(v *mbVM) {
			step, pct := v.Leftover.Step, v.Leftover.Percent
			*v.Leftover = *lo
			v.Leftover.Step, v.Leftover.Percent = step, pct
		})
		if !lo.CanClean {
			return errors.New(lo.Why + " " + lo.Detail)
		}
		step(mbLOStepDelete)
		log("Removing the VM " + vm.Name + " (" + lo.ID + ") an earlier cutover left on " + lo.Host + "; its checkpoint files are discarded, the copies are kept.")
		p := *plan
		if lo.Clustered {
			p.Settings.Cluster = true
		}
		if err := deleter.DeleteNewVM(ctx, &p, vm, lo.ID, vm.Name, lo.Host, vm.Disks, log); err != nil {
			return err
		}
		r.record(vm.Name, plan.Name, vmActionDone, "Removed the VM "+vm.Name+" an earlier cutover left.")
		if len(vm.Disks) > 0 {
			step(mbLOStepCopies)
			log("Checking the copies: the removed VM ran on them or on a checkpoint of them, so each copy's record is rebuilt from what it holds. The cutover then copies only what differs.")
			if err := deleter.RescanCopies(ctx, plan, vm, func(percent int) {
				set(func(v *mbVM) { v.Leftover.Percent = percent })
			}, log); err != nil {
				return errors.New("the copies could not be checked: " + err.Error())
			}
		}
		return nil
	}()
	if err != nil {
		set(func(v *mbVM) { v.Leftover.Step, v.Leftover.Percent, v.Leftover.Error = "", 0, err.Error() })
		log("Clean up and cut over again stopped: " + err.Error())
		r.record(vm.Name, plan.Name, vmActionFailed, "Clean up and cut over again stopped: "+err.Error())
		return
	}
	r.mu.Lock()
	if p, perr := r.planLocked(plan.ID); perr == nil {
		if v := mbFindVM(p, vm.ID); v != nil {
			v.Leftover = nil
			if v.State == mbFailed {
				v.State = mbReadyOrWaiting(v)
			}
			v.Error, v.Failures = "", 0
			v.CutoverAt, v.CutoverPoint = r.now().UTC(), time.Time{}
			_ = r.saveLocked()
		}
	}
	r.mu.Unlock()
	log("Cleaned up; cutting over now.")
	go r.Sweep()
}

// mbLeftoverInterrupted marks clean-ups left running by a stopped
// application as stopped. Caller holds r.mu.
func mbLeftoverInterrupted(plans []*mbPlan) {
	for _, plan := range plans {
		for _, vm := range plan.VMs {
			if mbLeftoverBusy(vm) {
				vm.Leftover.Step, vm.Leftover.Percent = "", 0
				vm.Leftover.Error = "the application stopped before it finished; try again"
			}
		}
	}
}

// mbLOPrefix starts the find script's answer line.
const mbLOPrefix = "SIMM-LO "

// mbLeftoverFindScript reads the VMs named name on the host it runs on (and,
// when there is none, the failover cluster's roles of that name). It only
// reads. For each disk it says whether it is one of the copies or a
// differencing file whose chain ends in one. report formats the answer.
func mbLeftoverFindScript(name string, copies []string, report string) string {
	b := &strings.Builder{}
	quoted := []string{}
	for _, c := range copies {
		quoted = append(quoted, vmPSQuote(strings.ToLower(c)))
	}
	fmt.Fprintf(b, "$ErrorActionPreference = 'Stop'\n$loName = %s\n$loCopies = @(%s)\n", vmPSQuote(name), strings.Join(quoted, ", "))
	b.WriteString(`$lo = @{ found = $false; id = ''; name = $loName; state = ''; notes = ''; created = ''; clustered = $false; count = 0; elsewhere = ''; elsewhereId = ''; disks = @(); checkpoints = @(); host = [string]$env:COMPUTERNAME; error = ''; availableMB = 0 }
try { $lo.availableMB = [int64]([double](Get-CimInstance -ClassName Win32_PerfRawData_PerfOS_Memory -ErrorAction Stop).AvailableBytes / 1MB) } catch { }
try {
    Import-Module Hyper-V -ErrorAction Stop
    $vms = @(Hyper-V\Get-VM -Name $loName -ErrorAction SilentlyContinue | Where-Object { $_.Name -eq $loName })
    $lo.count = $vms.Count
    if ($vms.Count -ge 1) {
        $vm = $vms[0]
        $lo.found = $true
        $lo.id = $vm.Id.ToString()
        $lo.state = [string]$vm.State
        $lo.notes = [string]$vm.Notes
        try { $lo.created = $vm.CreationTime.ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ') } catch { }
        try { $lo.clustered = [bool]$vm.IsClustered } catch { }
        $lo.checkpoints = @(Hyper-V\Get-VMSnapshot -VM $vm -ErrorAction SilentlyContinue | ForEach-Object { [string]$_.Name })
        foreach ($drive in @(Hyper-V\Get-VMHardDiskDrive -VM $vm)) {
            $path = [string]$drive.Path
            $d = @{ path = $path; copy = $false; onCopy = $false }
            if ($path -and $loCopies -contains $path.ToLower()) {
                $d.copy = $true
            } elseif ($path) {
                $chain = $path
                for ($i = 0; $i -lt 64 -and $chain; $i++) {
                    $info = Hyper-V\Get-VHD -Path $chain -ErrorAction SilentlyContinue
                    if (-not $info -or -not $info.ParentPath) { break }
                    $chain = [string]$info.ParentPath
                    if ($loCopies -contains $chain.ToLower()) { $d.onCopy = $true; break }
                }
            }
            $lo.disks += $d
        }
    } else {
        try {
            Import-Module FailoverClusters -ErrorAction Stop
            $group = FailoverClusters\Get-ClusterGroup -Name $loName -ErrorAction SilentlyContinue
            if ($group) {
                $lo.elsewhere = [string]$group.OwnerNode.Name
                try {
                    $res = @($group | FailoverClusters\Get-ClusterResource -ErrorAction Stop | Where-Object { [string]$_.ResourceType.Name -eq 'Virtual Machine' })
                    if ($res.Count -eq 1) { $lo.elsewhereId = [string]($res[0] | FailoverClusters\Get-ClusterParameter -Name VmID -ErrorAction Stop).Value }
                } catch { }
            }
        } catch { }
    }
} catch { $lo.error = $_.Exception.Message }
`)
	fmt.Fprintf(b, report+"\n", "'"+mbLOPrefix+"' + ($lo | ConvertTo-Json -Compress -Depth 4)")
	return b.String()
}

// mbLeftoverParse reads the find script's answer from its output lines.
func mbLeftoverParse(lines []string) (mbLeftoverInfo, error) {
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, mbLOPrefix) {
			continue
		}
		var info mbLeftoverInfo
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, mbLOPrefix)), &info); err != nil {
			return info, fmt.Errorf("the host's answer could not be read: %w", err)
		}
		if info.Error != "" {
			return info, errors.New(info.Error)
		}
		return info, nil
	}
	return mbLeftoverInfo{}, errors.New("the host gave no answer")
}

// mbUncheckedLeftover stands for a new VM that a failed cutover may have
// made but the host could not be read to check. It holds the copies: a sync
// would change the disks under that VM, so nothing writes to them until
// Check again reads the host. It never allows a clean-up by itself.
func mbUncheckedLeftover(plan *mbPlan, vm *mbVM, now time.Time) *mbLeftover {
	host := plan.Settings.Node
	if host == "" {
		host = plan.Settings.RemoteHost
	}
	return &mbLeftover{
		Found:  now.UTC(),
		Name:   vm.Name,
		Host:   host,
		Why:    "The new VM may have been made before the cutover failed, and the Hyper-V host could not be checked, so " + vm.Name + " does not sync until Check again reads the host.",
		Detail: "A sync writes to the copies the new VM would run on, and Hyper-V then refuses the VM's disks. Check again only reads the host; when no VM of this name is there, syncs carry on.",
	}
}

// mbMarkAdoptable sets lo.Adoptable for the VM it belongs to.
func mbMarkAdoptable(vm *mbVM, lo *mbLeftover) {
	if lo == nil {
		return
	}
	lo.Adoptable = lo.Ours && lo.ID != "" && (lo.FromCutover || !vm.CutoverFailed.IsZero())
}

// mbMarkAdoptableAll sets Adoptable on every recorded leftover, so a VM
// saved by an older version gets the button without being read again.
func mbMarkAdoptableAll(plans []*mbPlan) {
	for _, plan := range plans {
		for _, vm := range plan.VMs {
			mbMarkAdoptable(vm, vm.Leftover)
		}
	}
}
