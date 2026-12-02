package main

// Make room on the cluster (2026-12-02, owner after MCHCDentalSQL-Replacement's
// cutover stopped because no node had 64 GB free: "id like for automated
// management of the hosts to be a feature when this happens to allow vms to
// fit"). When no Hyper-V node has room for a new VM, mbPlanRebalance works out
// whether live migrating other running, clustered VMs between the nodes frees
// enough memory on one node that could start it, with the fewest moves. The
// row shows the moves and what each node has after them; on one confirmation
// (the plan's name, rule 55) Rebalance reads the nodes again, refuses a plan
// that changed, live migrates each VM with Move-ClusterVirtualMachineRole
// (only roles that are running and still on the node the plan read, never a
// quick or offline move, never a VM that is not clustered, nothing stopped or
// removed), reads the nodes again and cuts the VM over on the node it made
// room on. A move that fails stops the rest; VMs already moved keep running
// where they went. When no set of moves can make room the row says why in
// plain words beside the other ways (less memory, another node).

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

// mbRunningVM is one running VM of a node, read with the node's room.
type mbRunningVM struct {
	Name      string `json:"name"`
	ID        string `json:"id"`
	MemoryMB  int64  `json:"memoryMB"`
	CPUs      int    `json:"cpus,omitempty"`
	Clustered bool   `json:"clustered"`
	VTPM      bool   `json:"vtpm,omitempty"`
	// Dynamic is true when the VM already uses Dynamic Memory; StartupMB
	// is its startup memory and OS the operating system Windows reported
	// to Hyper-V ("" when the guest did not say), for Make room's switch
	// to Dynamic Memory (movebatch_makeroom_dynamic.go).
	Dynamic   bool   `json:"dynamic,omitempty"`
	StartupMB int64  `json:"startupMB,omitempty"`
	OS        string `json:"os,omitempty"`
}

// mbRebalanceMove is one live migration of the plan.
type mbRebalanceMove struct {
	VM       string `json:"vm"`
	ID       string `json:"id"`
	From     string `json:"from"`
	To       string `json:"to"`
	MemoryMB int64  `json:"memoryMB"`
}

// mbRebalanceNode is what one node has free before and after the moves.
type mbRebalanceNode struct {
	Name     string `json:"name"`
	BeforeMB int64  `json:"beforeMB"`
	AfterMB  int64  `json:"afterMB"`
}

// mbRebalance is a plan of live migrations that makes room on Node.
type mbRebalance struct {
	Node   string            `json:"node"`
	NeedMB int64             `json:"needMB"`
	Moves  []mbRebalanceMove `json:"moves"`
	Nodes  []mbRebalanceNode `json:"nodes"`
	Hash   string            `json:"hash"`
	Why    string            `json:"why"`
}

// mbRebalanceRun is the state of a Make room run on a plan VM.
type mbRebalanceRun struct {
	// Kind is "" for live migrations and "dynamic" for switching VMs to
	// Dynamic Memory (movebatch_makeroom_dynamic.go).
	Kind    string    `json:"kind,omitempty"`
	State   string    `json:"state"` // running, done, failed
	Started time.Time `json:"started"`
	Ended   time.Time `json:"ended,omitempty"`
	Done    int       `json:"done"`
	Total   int       `json:"total"`
	Step    string    `json:"step,omitempty"`
	Message string    `json:"message,omitempty"`
	Error   string    `json:"error,omitempty"`
}

// mbRebalanceTarget live migrates one clustered VM role (Windows only).
type mbRebalanceTarget interface {
	LiveMigrate(ctx context.Context, plan *mbPlan, move mbRebalanceMove) error
}

func mbRebalanceHash(r mbRebalance) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s\n", strings.ToLower(r.Node))
	for _, m := range r.Moves {
		fmt.Fprintf(h, "%s|%s|%s\n", strings.ToLower(m.ID), strings.ToLower(m.From), strings.ToLower(m.To))
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// mbNodeUsable is a node that answered and is up.
func mbNodeUsable(n mbNodeRoom) bool {
	return n.Error == "" && (n.State == "" || strings.EqualFold(n.State, "Up"))
}

// mbHoldsAll says whether dst holds every Shielded VM local certificate src
// holds (a VM with a virtual TPM runs only where its certificates are).
func mbHoldsAll(dst, src mbNodeRoom) bool {
	if !dst.GuardiansRead || !src.GuardiansRead {
		return false
	}
	have := map[string]bool{}
	for _, t := range dst.Guardians {
		have[vmNormalizeThumbprintPlain(t)] = true
	}
	for _, t := range src.Guardians {
		if !have[vmNormalizeThumbprintPlain(t)] {
			return false
		}
	}
	return true
}

// mbPlanRebalance works out live migrations that free enough memory on one
// node to start vmName. pinned limits the node to the operator's choice. It
// returns nil and the reason when no moves can make room.
func mbPlanRebalance(vmName, pinned string, in mbPlaceInput) (*mbRebalance, string) {
	if in.NeedMB <= 0 {
		return nil, ""
	}
	need := in.NeedMB + mbMemoryHeadroomMB(in.NeedMB)
	usable := []mbNodeRoom{}
	for _, n := range in.Nodes {
		if mbNodeUsable(n) {
			usable = append(usable, n)
		}
	}
	if len(usable) < 2 {
		return nil, "Moving other VMs cannot make room: only one Hyper-V host could be read, and live migration needs another node to move them to."
	}
	certs := mbVTPMProblems(in)
	var total int64
	for _, n := range usable {
		total += n.AvailableMB
	}
	type pick struct {
		r     *mbRebalance
		moved int64
	}
	var best *pick
	reasons := []string{}
	for _, t := range usable {
		switch {
		case pinned != "" && !mbSameNode(t.Name, pinned):
			continue
		case pinned == "" && !in.CanMove && !mbSameNode(t.Name, in.Planned):
			continue
		case in.NeedCPUs > 0 && t.CPUs > 0 && t.CPUs < in.NeedCPUs:
			reasons = append(reasons, fmt.Sprintf("%s has %d logical processors and the VM is given %d.", t.Name, t.CPUs, in.NeedCPUs))
			continue
		case mbVTPMProblemFor(certs, t.Name) != "":
			reasons = append(reasons, t.Name+" "+mbVTPMProblemFor(certs, t.Name)+".")
			continue
		}
		deficit := need - t.AvailableMB
		if deficit <= 0 {
			continue // it already fits; placement chooses it
		}
		free := map[string]int64{}
		for _, d := range usable {
			free[strings.ToLower(d.Name)] = d.AvailableMB
		}
		dests := func(v mbRunningVM) []mbNodeRoom {
			out := []mbNodeRoom{}
			for _, d := range usable {
				if mbSameNode(d.Name, t.Name) {
					continue
				}
				if v.CPUs > 0 && d.CPUs > 0 && d.CPUs < v.CPUs {
					continue
				}
				if v.VTPM && !mbHoldsAll(d, t) {
					continue
				}
				if free[strings.ToLower(d.Name)] < v.MemoryMB+mbMemoryHeadroomMB(v.MemoryMB) {
					continue
				}
				out = append(out, d)
			}
			sort.SliceStable(out, func(i, j int) bool {
				return free[strings.ToLower(out[i].Name)] > free[strings.ToLower(out[j].Name)]
			})
			return out
		}
		movable := []mbRunningVM{}
		for _, v := range t.VMs {
			if v.Clustered && v.MemoryMB > 0 && !strings.EqualFold(v.Name, vmName) {
				movable = append(movable, v)
			}
		}
		if len(movable) == 0 {
			reasons = append(reasons, t.Name+" has no running clustered VMs to live migrate.")
			continue
		}
		moves := []mbRebalanceMove{}
		assign := func(v mbRunningVM) bool {
			ds := dests(v)
			if len(ds) == 0 {
				return false
			}
			d := ds[0]
			free[strings.ToLower(d.Name)] -= v.MemoryMB
			deficit -= v.MemoryMB
			moves = append(moves, mbRebalanceMove{VM: v.Name, ID: v.ID, From: t.Name, To: d.Name, MemoryMB: v.MemoryMB})
			return true
		}
		// One VM that covers it, the smallest such; else the largest first.
		sort.SliceStable(movable, func(i, j int) bool { return movable[i].MemoryMB < movable[j].MemoryMB })
		single := false
		for _, v := range movable {
			if v.MemoryMB >= deficit && len(dests(v)) > 0 {
				single = assign(v)
				break
			}
		}
		if !single {
			for i := len(movable) - 1; i >= 0 && deficit > 0; i-- {
				assign(movable[i])
			}
		}
		if deficit > 0 {
			reasons = append(reasons, fmt.Sprintf("%s would still be %s short after moving every clustered VM the other nodes can take.", t.Name, vmMemText(deficit)))
			continue
		}
		var moved int64
		for _, m := range moves {
			moved += m.MemoryMB
		}
		r := &mbRebalance{Node: t.Name, NeedMB: in.NeedMB, Moves: moves}
		for _, d := range usable {
			after := free[strings.ToLower(d.Name)]
			if mbSameNode(d.Name, t.Name) {
				after = d.AvailableMB + moved
			}
			r.Nodes = append(r.Nodes, mbRebalanceNode{Name: d.Name, BeforeMB: d.AvailableMB, AfterMB: after})
		}
		if best == nil || len(moves) < len(best.r.Moves) || len(moves) == len(best.r.Moves) && moved < best.moved {
			best = &pick{r: r, moved: moved}
		}
	}
	if best == nil {
		why := fmt.Sprintf("Moving other VMs cannot make room for %s: it needs about %s free on one node.", vmName, vmMemText(need))
		if total < need {
			why = fmt.Sprintf("Moving other VMs cannot make room: all the nodes together have %s free and %s needs about %s on one node.", vmMemText(total), vmName, vmMemText(need))
		}
		if len(reasons) > 0 {
			why += " " + strings.Join(reasons, " ")
		}
		return nil, why
	}
	r := best.r
	names := []string{}
	for _, m := range r.Moves {
		names = append(names, fmt.Sprintf("%s (%s) to %s", m.VM, vmMemText(m.MemoryMB), m.To))
	}
	verb := "Live migrating"
	r.Why = fmt.Sprintf("%s %s frees enough memory on %s to start %s (%s free after the moves, %s needed). The VMs keep running while they move.", verb, strings.Join(names, ", "), r.Node, vmName, vmMemText(r.Nodes[mbRebalanceIndex(r, r.Node)].AfterMB), vmMemText(need))
	r.Hash = mbRebalanceHash(*r)
	return r, ""
}

func mbRebalanceIndex(r *mbRebalance, node string) int {
	for i, n := range r.Nodes {
		if mbSameNode(n.Name, node) {
			return i
		}
	}
	return 0
}

// BeginRebalance checks a Make room request against a fresh reading of the
// nodes and marks the VM as making room. It returns the new plan when the
// hosts changed since the operator looked (hash differs).
func (r *mbRunner) BeginRebalance(ctx context.Context, id, vmID, hash string) (*mbRebalance, error) {
	if _, ok := r.target.(mbRebalanceTarget); !ok {
		return nil, errors.New("this plan's Hyper-V host cannot live migrate VMs from here")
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
	switch {
	case vm.State == mbDone:
		r.mu.Unlock()
		return nil, errors.New(vm.Name + " is already cut over")
	case vm.State == mbCutting:
		r.mu.Unlock()
		return nil, errors.New(vm.Name + " is being cut over")
	case vm.Rebalance != nil && vm.Rebalance.State == "running":
		r.mu.Unlock()
		return nil, errors.New("room is already being made for " + vm.Name)
	}
	r.mu.Unlock()
	p, err := r.Placement(ctx, id, vmID)
	if err != nil {
		return nil, err
	}
	if p.Chosen != "" {
		return nil, nil // it fits now; the caller cuts over on p.Chosen
	}
	if p.Rebalance == nil {
		why := p.RebalanceWhy
		if why == "" {
			why = "Moving other VMs cannot make room now."
		}
		return nil, errors.New(why)
	}
	if hash != p.Rebalance.Hash {
		return p.Rebalance, errMBRebalanceChanged
	}
	return p.Rebalance, nil
}

const mbLMPrefix = "SIMM-LM "

var errMBRebalanceChanged = errors.New("the Hyper-V hosts changed since you looked; check the new moves and confirm again")

// RunRebalance live migrates the moves one after another, then cuts the VM
// over on the node it made room on. It runs in the background.
func (r *mbRunner) RunRebalance(id, vmID string, plan mbRebalance) {
	target := r.target.(mbRebalanceTarget)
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
	vm.Rebalance = &mbRebalanceRun{State: "running", Started: r.now().UTC(), Total: len(plan.Moves)}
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
	r.logFor(name, "Making room on "+plan.Node+": "+plan.Why)
	for i, m := range plan.Moves {
		step := fmt.Sprintf("Moving %s to %s (%d of %d)", m.VM, m.To, i+1, len(plan.Moves))
		set(func(run *mbRebalanceRun) { run.Step = step })
		r.logFor(name, step+".")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		err := target.LiveMigrate(ctx, &snapshot, m)
		cancel()
		if err != nil {
			msg := fmt.Sprintf("live migrating %s to %s failed: %s", m.VM, m.To, err.Error())
			if i > 0 {
				msg += fmt.Sprintf(" The %d VMs moved before it keep running where they went.", i)
			}
			fail(msg)
			return
		}
		r.logFor(name, m.VM+" now runs on "+m.To+".")
		set(func(run *mbRebalanceRun) { run.Done = i + 1 })
	}
	r.makeRoomFinish(id, vmID, plan.Node, name, fmt.Sprintf("Made room on {node} by moving %d VMs; %s is cutting over there now.", len(plan.Moves), name), "The VMs that moved keep running where they went.", set, fail)
}

// makeRoomFinish reads the nodes again after Make room changed them, then
// cuts the VM over on the node that has room. done is the message with {node}
// for that node; kept says what stays as it is when no node has room yet.
func (r *mbRunner) makeRoomFinish(id, vmID, node, name, done, kept string, set func(func(run *mbRebalanceRun)), fail func(string)) {
	set(func(run *mbRebalanceRun) { run.Step = "Reading the nodes again" })
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	got, err := r.Placement(ctx, id, vmID)
	cancel()
	if err != nil {
		fail("the nodes could not be read again: " + err.Error())
		return
	}
	if got.Chosen == "" {
		fail(fmt.Sprintf("no node has room yet (%s). %s", got.Why, kept))
		return
	}
	if !mbSameNode(got.Chosen, node) {
		node = got.Chosen
	}
	if _, err := r.SetNode(id, []string{vmID}, node); err != nil {
		fail(err.Error())
		return
	}
	if err := r.ScheduleCutoverAt(id, []string{vmID}, r.now(), time.Time{}); err != nil {
		fail(err.Error())
		return
	}
	msg := strings.ReplaceAll(done, "{node}", node)
	r.logFor(name, msg)
	set(func(run *mbRebalanceRun) {
		run.State, run.Ended, run.Step, run.Message = "done", r.now().UTC(), "", msg
	})
	go r.Sweep()
}

// mbRebalanceInterrupted marks Make room runs left running by a stopped
// application as failed. Caller holds r.mu.
func mbRebalanceInterrupted(plans []*mbPlan) {
	for _, plan := range plans {
		for _, vm := range plan.VMs {
			if vm.Rebalance != nil && vm.Rebalance.State == "running" {
				vm.Rebalance.State, vm.Rebalance.Step = "failed", ""
				vm.Rebalance.Error = "the application stopped before it finished; VMs already moved keep running where they went. Try again."
			}
		}
	}
}

// mbLiveMigrateScript finds the cluster role holding the VM by its ID,
// checks it runs on move.From and live migrates it to move.To.
func mbLiveMigrateScript(move mbRebalanceMove, cluster, report string) string {
	var s strings.Builder
	line := func(format string, args ...interface{}) { fmt.Fprintf(&s, format+"\n", args...) }
	line("$ErrorActionPreference = 'Stop'")
	line("$lmId = %s", vmPSQuote(strings.ToLower(move.ID)))
	line("$lmFrom = %s", vmPSQuote(move.From))
	line("$lmTo = %s", vmPSQuote(move.To))
	line("$lmCluster = %s", vmPSQuote(cluster))
	line("$r = @{ owner = ''; error = '' }")
	line("function Short([string]$n) { if ($n -match '^[0-9.:]+$') { return $n.ToLower() }; return ($n.Split('.')[0]).ToLower() }")
	line("try {")
	line("  Import-Module FailoverClusters -ErrorAction Stop")
	line("  if ($lmCluster) { $clu = FailoverClusters\\Get-Cluster -Name $lmCluster -ErrorAction Stop } else { $clu = FailoverClusters\\Get-Cluster -ErrorAction Stop }")
	line("  $ca = @{ Cluster = [string]$clu.Name }")
	line("  $role = $null")
	line("  foreach ($res in @(FailoverClusters\\Get-ClusterResource @ca -ErrorAction Stop)) {")
	line("    if ([string]$res.ResourceType -notlike 'Virtual Machine') { continue }")
	line("    $v = ''")
	line("    try { $v = [string]((FailoverClusters\\Get-ClusterParameter -InputObject $res -Name VmID -ErrorAction Stop).Value) } catch { }")
	line("    if ($v -and $v.ToLower() -eq $lmId) { $role = $res; break }")
	line("  }")
	line("  if (-not $role) { throw 'This VM is not a clustered role, so it cannot be live migrated.' }")
	line("  $group = $role.OwnerGroup")
	line("  if ([string]$group.State -ne 'Online') { throw ('The VM''s role is ' + [string]$group.State + ', not running; only running VMs are moved.') }")
	line("  if ((Short ([string]$group.OwnerNode)) -ne (Short $lmFrom)) { throw ('The VM now runs on ' + [string]$group.OwnerNode + ', not ' + $lmFrom + '; read the nodes again.') }")
	line("  FailoverClusters\\Move-ClusterVirtualMachineRole @ca -Name ([string]$group.Name) -Node $lmTo -MigrationType Live -ErrorAction Stop | Out-Null")
	line("  $after = FailoverClusters\\Get-ClusterGroup @ca -Name ([string]$group.Name) -ErrorAction Stop")
	line("  $r.owner = [string]$after.OwnerNode")
	line("} catch { $r.error = [string]$_.Exception.Message }")
	line(report, "'"+mbLMPrefix+"' + (ConvertTo-Json -InputObject (New-Object PSObject -Property $r) -Compress)")
	return s.String()
}
