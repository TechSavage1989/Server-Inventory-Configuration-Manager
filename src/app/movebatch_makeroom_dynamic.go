package main

// Make room with Dynamic Memory (2026-12-02, owner after
// MCHCDentalSQL-Replacement could not start on either node: "i don't
// understand how there is so little memory for this vm. all these vms fit
// between 2 VMware hosts before"). VMware lets VMs share memory they do not
// use; Hyper-V gives a VM with fixed memory all of it while it runs. When no
// node has room, mbPlanDynamic works out which other running Windows VMs on
// one node could switch to Dynamic Memory and how much that frees: each is
// suggested a startup of half its memory (never below what its Windows
// needs), a minimum of half that and its current memory as the maximum, so
// it can grow back when it needs to. SQL Servers, Exchange, domain
// controllers, VMs a plan marks as either, guests that did not report
// Windows and VMs that already use Dynamic Memory are left as they are, each
// with why. Hyper-V turns on Dynamic Memory only while a VM is off, so each
// switched VM is shut down from inside Windows (never turned off), switched
// and started again, one at a time; the dialog says so and lets the operator
// choose the VMs and change every value before one confirmation (the plan's
// name, rule 55). The run reads the nodes again, refuses a changed list,
// stops at the first VM that fails (and starts that VM again when it shut
// it down), reads the nodes again and cuts the VM over on the node it made
// room on.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// mbDynMinVMMB is the smallest VM Make room switches: a smaller one frees
// too little to be worth a restart.
const mbDynMinVMMB = 4096

// mbDynFloorMB is the least minimum memory Make room suggests.
const mbDynFloorMB = 1024

// mbDynChange is one VM that could switch to Dynamic Memory.
type mbDynChange struct {
	VM        string `json:"vm"`
	ID        string `json:"id"`
	Node      string `json:"node"`
	OS        string `json:"os,omitempty"`
	MemoryMB  int64  `json:"memoryMB"`
	StartupMB int64  `json:"startupMB"`
	MinMB     int64  `json:"minMB"`
	MaxMB     int64  `json:"maxMB"`
	GainMB    int64  `json:"gainMB"`
	// GuestMinMB is the least startup memory its Windows should get.
	GuestMinMB int64 `json:"guestMinMB"`
	Clustered  bool  `json:"clustered,omitempty"`
	// Chosen is true for the VMs the suggestion switches.
	Chosen bool `json:"chosen,omitempty"`
}

// mbDynLeft is a running VM of the node left on fixed memory, and why.
type mbDynLeft struct {
	VM  string `json:"vm"`
	Why string `json:"why"`
}

// mbDynPlan is a suggestion to switch VMs of Node to Dynamic Memory.
type mbDynPlan struct {
	Node string `json:"node"`
	// NeedMB is the memory the VM needs free to start, with the headroom a
	// start takes; AvailableMB what Node has free now.
	NeedMB      int64         `json:"needMB"`
	AvailableMB int64         `json:"availableMB"`
	Changes     []mbDynChange `json:"changes"`
	Left        []mbDynLeft   `json:"left,omitempty"`
	AfterMB     int64         `json:"afterMB"`
	Hash        string        `json:"hash"`
	Why         string        `json:"why"`
}

// mbDynPick is the operator's choice for one VM.
type mbDynPick struct {
	ID        string `json:"id"`
	StartupMB int64  `json:"startupMB"`
	MinMB     int64  `json:"minMB"`
}

// mbDynamicTarget switches one running VM to Dynamic Memory (Windows only).
type mbDynamicTarget interface {
	SwitchDynamic(ctx context.Context, plan *mbPlan, change mbDynChange) error
}

var errMBDynamicChanged = errors.New("the Hyper-V hosts changed since you looked; check the VMs again and confirm")

func mbRound512Up(mb int64) int64 {
	return (mb + 511) / 512 * 512
}

func mbRound512Down(mb int64) int64 {
	return mb / 512 * 512
}

// mbDynGuest is a running VM as the sizing helpers see it.
func mbDynGuest(v mbRunningVM) vmMachine {
	return vmMachine{Name: v.Name, GuestOS: v.OS}
}

// mbDynEligible says whether a running VM may be switched, and why not.
// keep names VMs plans mark as SQL Server or domain controllers (by lower
// case Hyper-V ID or name).
func mbDynEligible(v mbRunningVM, keep map[string]string) (bool, string) {
	m := mbDynGuest(v)
	os := strings.ToLower(v.OS)
	switch {
	case v.Dynamic:
		return false, "It already uses Dynamic Memory."
	case keep[strings.ToLower(v.ID)] != "":
		return false, keep[strings.ToLower(v.ID)]
	case keep[strings.ToLower(v.Name)] != "":
		return false, keep[strings.ToLower(v.Name)]
	case strings.TrimSpace(v.OS) == "":
		return false, "Windows inside it did not report its version to Hyper-V, so it is left as it is."
	case !strings.Contains(os, "windows"):
		return false, "Only Windows VMs are switched; it runs " + v.OS + "."
	case mbKeepsOwnMemory(m):
		return false, "SQL Server and Exchange manage their own memory, so they stay on fixed memory."
	}
	if dc, _ := rbDomainController(m); dc {
		return false, "Domain controllers stay on fixed memory."
	}
	if v.MemoryMB < mbDynMinVMMB {
		return false, fmt.Sprintf("It has %s, so switching it frees too little to be worth a restart.", vmMemText(v.MemoryMB))
	}
	start, _, _, guest := mbDynSuggest(v)
	if start >= v.MemoryMB {
		return false, fmt.Sprintf("Its Windows needs about %s to start, so switching it frees nothing.", vmMemText(guest))
	}
	return true, ""
}

// mbDynSuggest suggests startup, minimum and maximum memory for a VM, and
// the least startup its Windows should get.
func mbDynSuggest(v mbRunningVM) (startup, min, max, guest int64) {
	guest, _ = mbGuestMinMB(mbDynGuest(v))
	if guest <= 0 {
		guest = 2048
	}
	startup = mbRound512Up(v.MemoryMB / 2)
	if startup < guest {
		startup = guest
	}
	min = mbRound512Down(startup / 2)
	if min < mbDynFloorMB {
		min = mbDynFloorMB
	}
	if min > startup {
		min = startup
	}
	return startup, min, v.MemoryMB, guest
}

func mbDynHash(p mbDynPlan) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s\n", strings.ToLower(p.Node))
	ids := []string{}
	for _, c := range p.Changes {
		ids = append(ids, fmt.Sprintf("%s|%d", strings.ToLower(c.ID), c.MemoryMB))
	}
	sort.Strings(ids)
	for _, id := range ids {
		fmt.Fprintln(h, id)
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// mbPlanDynamic works out which running VMs of one node could switch to
// Dynamic Memory to make room for vmName. It returns nil and the reason
// when switching cannot make room.
func mbPlanDynamic(vmName, pinned string, in mbPlaceInput) (*mbDynPlan, string) {
	if in.NeedMB <= 0 {
		return nil, ""
	}
	need := in.NeedMB + mbMemoryHeadroomMB(in.NeedMB)
	certs := mbVTPMProblems(in)
	var best *mbDynPlan
	bestGain := int64(0)
	reasons := []string{}
	for _, t := range in.Nodes {
		switch {
		case !mbNodeUsable(t):
			continue
		case pinned != "" && !mbSameNode(t.Name, pinned):
			continue
		case pinned == "" && !in.CanMove && !mbSameNode(t.Name, in.Planned):
			continue
		case in.NeedCPUs > 0 && t.CPUs > 0 && t.CPUs < in.NeedCPUs:
			continue
		case mbVTPMProblemFor(certs, t.Name) != "":
			continue
		}
		deficit := need - t.AvailableMB
		if deficit <= 0 {
			continue
		}
		plan := &mbDynPlan{Node: t.Name, NeedMB: need, AvailableMB: t.AvailableMB}
		for _, v := range t.VMs {
			if strings.EqualFold(v.Name, vmName) || v.MemoryMB <= 0 {
				continue
			}
			if ok, why := mbDynEligible(v, in.KeepStatic); !ok {
				plan.Left = append(plan.Left, mbDynLeft{VM: v.Name, Why: why})
				continue
			}
			start, min, max, guest := mbDynSuggest(v)
			plan.Changes = append(plan.Changes, mbDynChange{VM: v.Name, ID: v.ID, Node: t.Name, OS: v.OS, MemoryMB: v.MemoryMB, StartupMB: start, MinMB: min, MaxMB: max, GainMB: v.MemoryMB - start, GuestMinMB: guest, Clustered: v.Clustered})
		}
		if len(plan.Changes) == 0 {
			reasons = append(reasons, t.Name+" has no running Windows VM that can switch.")
			continue
		}
		var all int64
		for _, c := range plan.Changes {
			all += c.GainMB
		}
		if all < deficit {
			reasons = append(reasons, fmt.Sprintf("%s would still be %s short after switching every VM that can switch.", t.Name, vmMemText(deficit-all)))
			continue
		}
		// One VM that covers it, the smallest such; else the largest first.
		sort.SliceStable(plan.Changes, func(i, j int) bool { return plan.Changes[i].GainMB < plan.Changes[j].GainMB })
		var gain int64
		chosen := 0
		for i := range plan.Changes {
			if plan.Changes[i].GainMB >= deficit {
				plan.Changes[i].Chosen = true
				gain, chosen = plan.Changes[i].GainMB, 1
				break
			}
		}
		if chosen == 0 {
			for i := len(plan.Changes) - 1; i >= 0 && gain < deficit; i-- {
				plan.Changes[i].Chosen = true
				gain += plan.Changes[i].GainMB
				chosen++
			}
		}
		// Chosen VMs first, largest gain first, then the others.
		sort.SliceStable(plan.Changes, func(i, j int) bool {
			if plan.Changes[i].Chosen != plan.Changes[j].Chosen {
				return plan.Changes[i].Chosen
			}
			return plan.Changes[i].GainMB > plan.Changes[j].GainMB
		})
		plan.AfterMB = t.AvailableMB + gain
		if best == nil || chosen < mbDynChosen(best) || chosen == mbDynChosen(best) && gain < bestGain {
			best, bestGain = plan, gain
		}
	}
	if best == nil {
		why := fmt.Sprintf("Switching other VMs to Dynamic Memory cannot make room for %s: it needs about %s free on one node.", vmName, vmMemText(need))
		if len(reasons) > 0 {
			why += " " + strings.Join(reasons, " ")
		}
		return nil, why
	}
	names := []string{}
	for _, c := range best.Changes {
		if c.Chosen {
			names = append(names, fmt.Sprintf("%s (%s, starting with %s)", c.VM, vmMemText(c.MemoryMB), vmMemText(c.StartupMB)))
		}
	}
	best.Why = fmt.Sprintf("Switching %s to Dynamic Memory frees about %s on %s to start %s (%s needed). Each is shut down from inside Windows, switched and started again, one at a time.", strings.Join(names, ", "), vmMemText(bestGain), best.Node, vmName, vmMemText(need))
	best.Hash = mbDynHash(*best)
	return best, ""
}

func mbDynChosen(p *mbDynPlan) int {
	n := 0
	for _, c := range p.Changes {
		if c.Chosen {
			n++
		}
	}
	return n
}

// mbDynApplyPicks checks the operator's choices against the plan and returns
// the changes to make, in the order given.
func mbDynApplyPicks(plan mbDynPlan, picks []mbDynPick) ([]mbDynChange, error) {
	if len(picks) == 0 {
		return nil, errors.New("choose at least one VM to switch")
	}
	byID := map[string]mbDynChange{}
	for _, c := range plan.Changes {
		byID[strings.ToLower(c.ID)] = c
	}
	out := []mbDynChange{}
	seen := map[string]bool{}
	var gain int64
	for _, p := range picks {
		c, ok := byID[strings.ToLower(p.ID)]
		if !ok {
			return nil, errors.New("one of the chosen VMs can no longer be switched; check the VMs again")
		}
		if seen[strings.ToLower(p.ID)] {
			continue
		}
		seen[strings.ToLower(p.ID)] = true
		start, min := p.StartupMB/2*2, p.MinMB/2*2
		switch {
		case min < mbSizeMinMB:
			return nil, fmt.Errorf("%s: the minimum must be at least %s", c.VM, vmMemText(mbSizeMinMB))
		case start < min:
			return nil, fmt.Errorf("%s: the startup memory cannot be below the minimum", c.VM)
		case start >= c.MemoryMB:
			return nil, fmt.Errorf("%s: the startup memory must be less than the %s it has now, or switching frees nothing", c.VM, vmMemText(c.MemoryMB))
		}
		c.StartupMB, c.MinMB, c.MaxMB, c.GainMB, c.Chosen = start, min, c.MemoryMB, c.MemoryMB-start, true
		gain += c.GainMB
		out = append(out, c)
	}
	if short := plan.NeedMB - plan.AvailableMB - gain; short > 0 {
		return nil, fmt.Errorf("these changes free %s on %s; %s more is needed. Choose more VMs or lower their startup memory", vmMemText(gain), plan.Node, vmMemText(short))
	}
	return out, nil
}

// keepStaticLocked names the VMs plans mark as SQL Server or domain
// controllers, by lower case Hyper-V ID and name. Caller holds r.mu.
func (r *mbRunner) keepStaticLocked() map[string]string {
	keep := map[string]string{}
	for _, plan := range r.plans {
		for _, vm := range plan.VMs {
			if vm.Role == "" || vm.Role == rcRoleNone {
				continue
			}
			why := "A plan marks it as " + rcRoleNames(strings.Split(vm.Role, ",")) + ", so it stays on fixed memory."
			keep[strings.ToLower(vm.Name)] = why
			if vm.HyperVID != "" {
				keep[strings.ToLower(vm.HyperVID)] = why
			}
		}
	}
	return keep
}

// BeginDynamic checks a Make room with Dynamic Memory request against a
// fresh reading of the nodes. It returns the new plan when the hosts
// changed since the operator looked, and nil changes when the VM fits now.
func (r *mbRunner) BeginDynamic(ctx context.Context, id, vmID, hash string, picks []mbDynPick) (*mbDynPlan, []mbDynChange, error) {
	if _, ok := r.target.(mbDynamicTarget); !ok {
		return nil, nil, errors.New("this plan's Hyper-V host cannot change VMs' memory from here")
	}
	r.mu.Lock()
	plan, err := r.planLocked(id)
	if err != nil {
		r.mu.Unlock()
		return nil, nil, err
	}
	vm := mbFindVM(plan, vmID)
	if vm == nil {
		r.mu.Unlock()
		return nil, nil, errors.New("the VM is no longer in the plan")
	}
	switch {
	case vm.State == mbDone:
		r.mu.Unlock()
		return nil, nil, errors.New(vm.Name + " is already cut over")
	case vm.State == mbCutting:
		r.mu.Unlock()
		return nil, nil, errors.New(vm.Name + " is being cut over")
	case vm.Rebalance != nil && vm.Rebalance.State == "running":
		r.mu.Unlock()
		return nil, nil, errors.New("room is already being made for " + vm.Name)
	}
	r.mu.Unlock()
	p, err := r.Placement(ctx, id, vmID)
	if err != nil {
		return nil, nil, err
	}
	if p.Chosen != "" {
		return nil, nil, nil
	}
	if p.Dynamic == nil {
		why := p.DynamicWhy
		if why == "" {
			why = "Switching other VMs to Dynamic Memory cannot make room now."
		}
		return nil, nil, errors.New(why)
	}
	if hash != p.Dynamic.Hash {
		return p.Dynamic, nil, errMBDynamicChanged
	}
	changes, err := mbDynApplyPicks(*p.Dynamic, picks)
	if err != nil {
		return nil, nil, err
	}
	return p.Dynamic, changes, nil
}

// RunDynamic switches the VMs one after another, then cuts the VM over on
// the node it made room on. It runs in the background.
func (r *mbRunner) RunDynamic(id, vmID string, plan mbDynPlan, changes []mbDynChange) {
	target := r.target.(mbDynamicTarget)
	r.mu.Lock()
	p, err := r.planLocked(id)
	if err != nil {
		r.mu.Unlock()
		return
	}
	vm := mbFindVM(p, vmID)
	if vm == nil {
		r.mu.Unlock()
		return
	}
	name := vm.Name
	vm.Rebalance = &mbRebalanceRun{Kind: "dynamic", State: "running", Started: r.now().UTC(), Total: len(changes)}
	snapshot := *p
	_ = r.saveLocked()
	r.mu.Unlock()
	set := func(f func(run *mbRebalanceRun)) {
		r.mu.Lock()
		defer r.mu.Unlock()
		if p, err := r.planLocked(id); err == nil {
			if vm := mbFindVM(p, vmID); vm != nil && vm.Rebalance != nil {
				f(vm.Rebalance)
				_ = r.saveLocked()
			}
		}
	}
	fail := func(msg string) {
		r.logFor(name, "Making room did not finish: "+msg)
		set(func(run *mbRebalanceRun) {
			run.State, run.Ended, run.Step, run.Error = "failed", r.now().UTC(), "", msg
		})
	}
	r.logFor(name, fmt.Sprintf("Making room on %s by switching %d VMs to Dynamic Memory.", plan.Node, len(changes)))
	for i, c := range changes {
		step := fmt.Sprintf("Switching %s to Dynamic Memory (%d of %d)", c.VM, i+1, len(changes))
		set(func(run *mbRebalanceRun) { run.Step = step })
		r.logFor(name, fmt.Sprintf("%s: startup %s, minimum %s, maximum %s.", step, vmMemText(c.StartupMB), vmMemText(c.MinMB), vmMemText(c.MaxMB)))
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Minute)
		err := target.SwitchDynamic(ctx, &snapshot, c)
		cancel()
		if err != nil {
			msg := fmt.Sprintf("switching %s to Dynamic Memory failed: %s", c.VM, err.Error())
			if i > 0 {
				msg += fmt.Sprintf(" The %d VMs switched before it keep Dynamic Memory.", i)
			}
			fail(msg)
			return
		}
		r.logFor(name, c.VM+" now uses Dynamic Memory and is running again.")
		set(func(run *mbRebalanceRun) { run.Done = i + 1 })
	}
	r.makeRoomFinish(id, vmID, plan.Node, name, fmt.Sprintf("Made room on {node} by switching %d VMs to Dynamic Memory; %s is cutting over there now.", len(changes), name), "The VMs that switched keep Dynamic Memory.", set, fail)
}

const mbDMPrefix = "SIMM-DM "

// mbDynamicScript shuts one running VM down from inside Windows, turns on
// Dynamic Memory and starts it again. It refuses a VM that is not the one
// read (ID and name), not running, already dynamic or whose Windows does
// not answer the heartbeat, and starts the VM again whenever it shut it
// down. It never turns a VM off.
func mbDynamicScript(c mbDynChange, report string) string {
	var s strings.Builder
	line := func(format string, args ...interface{}) { fmt.Fprintf(&s, format+"\n", args...) }
	line("$ErrorActionPreference = 'Stop'")
	line("$dmId = %s", vmPSQuote(strings.ToLower(c.ID)))
	line("$dmName = %s", vmPSQuote(c.VM))
	line("$dmStart = [int64]%d * 1MB", c.StartupMB)
	line("$dmMin = [int64]%d * 1MB", c.MinMB)
	line("$dmMax = [int64]%d * 1MB", c.MaxMB)
	line("$r = @{ error = ''; note = ''; assignedMB = 0; started = $false }")
	line("$dmStopped = $false")
	line("$vm = $null")
	line("try {")
	line("  Import-Module Hyper-V -ErrorAction Stop")
	line("  $vm = Hyper-V\\Get-VM -Id $dmId -ErrorAction Stop")
	line("  if ([string]$vm.Name -ne $dmName) { throw ('The VM is now named ' + [string]$vm.Name + ', not ' + $dmName + '; nothing was changed. Check the VMs again.') }")
	line("  if ([string]$vm.State -ne 'Running') { throw ('It is ' + [string]$vm.State + ', not running; nothing was changed.') }")
	line("  if ($vm.DynamicMemoryEnabled) { throw 'It already uses Dynamic Memory; nothing was changed.' }")
	line("  if ([string]$vm.Heartbeat -notmatch '^Ok') { throw ('Windows in it does not answer Hyper-V''s heartbeat (' + [string]$vm.Heartbeat + '), so it was not shut down and nothing was changed.') }")
	line("  Hyper-V\\Stop-VM -VM $vm -Force -AsJob | Out-Null")
	line("  $dmStopped = $true")
	line("  $until = (Get-Date).AddMinutes(10)")
	line("  do { Start-Sleep -Seconds 5; $vm = Hyper-V\\Get-VM -Id $dmId -ErrorAction Stop } while ([string]$vm.State -ne 'Off' -and (Get-Date) -lt $until)")
	line("  if ([string]$vm.State -ne 'Off') { $dmStopped = $false; throw ('Windows did not shut down within 10 minutes (it is ' + [string]$vm.State + '); its memory was not changed. If it shuts down later, start it again.') }")
	line("  Hyper-V\\Set-VMMemory -VM $vm -DynamicMemoryEnabled $true -MinimumBytes $dmMin -StartupBytes $dmStart -MaximumBytes $dmMax -Buffer 20 -ErrorAction Stop")
	line("  if ($vm.IsClustered) {")
	line("    try { Import-Module FailoverClusters -ErrorAction Stop; FailoverClusters\\Update-ClusterVirtualMachineConfiguration -VMId $vm.Id -ErrorAction Stop | Out-Null } catch { $r.note = 'The cluster''s copy of its settings was not refreshed: ' + $_.Exception.Message }")
	line("  }")
	line("} catch { $r.error = [string]$_.Exception.Message }")
	line("if ($dmStopped) {")
	line("  try {")
	line("    $group = $null")
	line("    if ($vm.IsClustered) {")
	line("      try {")
	line("        foreach ($res in @(FailoverClusters\\Get-ClusterResource -ErrorAction Stop)) {")
	line("          if ([string]$res.ResourceType -notlike 'Virtual Machine') { continue }")
	line("          $v = ''")
	line("          try { $v = [string]((FailoverClusters\\Get-ClusterParameter -InputObject $res -Name VmID -ErrorAction Stop).Value) } catch { }")
	line("          if ($v -and $v.ToLower() -eq $dmId) { $group = $res.OwnerGroup; break }")
	line("        }")
	line("      } catch { }")
	line("    }")
	line("    if ($group) { FailoverClusters\\Start-ClusterGroup -Name ([string]$group.Name) -ErrorAction Stop | Out-Null } else { Hyper-V\\Start-VM -VM $vm -ErrorAction Stop }")
	line("    $until = (Get-Date).AddMinutes(5)")
	line("    do { Start-Sleep -Seconds 5; $vm = Hyper-V\\Get-VM -Id $dmId -ErrorAction Stop } while ([string]$vm.Heartbeat -notmatch '^Ok' -and (Get-Date) -lt $until)")
	line("    $r.started = $true")
	line("    $r.assignedMB = [int64]([double]$vm.MemoryAssigned / 1MB)")
	line("    if ([string]$vm.Heartbeat -notmatch '^Ok') { $r.note = (($r.note + ' Windows had not answered Hyper-V''s heartbeat five minutes after it started.').Trim()) }")
	line("  } catch { $r.error = (($r.error + ' It was shut down but could not be started again: ' + $_.Exception.Message + ' Start it in Failover Cluster Manager or Hyper-V Manager.').Trim()) }")
	line("}")
	line(report, "'"+mbDMPrefix+"' + (ConvertTo-Json -InputObject (New-Object PSObject -Property $r) -Compress)")
	return s.String()
}
