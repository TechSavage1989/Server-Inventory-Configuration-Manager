package main

// Where a new VM starts (2026-12-01, owner after MATCHC-DC01's cutover
// stopped because HV-HOST02 had 5.2 GB free and the VM needs 16 GB, while
// the copies sat on a Cluster Shared Volume any node could start them from:
// "the migration software should automatically pick the best host, and it
// should be able to provide info regarding the requirements and such if
// needed"; "if the vm disk is on the cluster storage already, why cant the
// vm be spun up on any host?").
//
// Before a cutover touches the source, the plan reads every node that could
// start the new VM (ReadPlacement, read only: each node's available memory,
// logical processors and the VMs running there) and mbDecidePlacement picks
// one:
//
//   - the node the operator chose for this VM (mbVM.Node), when it has room;
//   - otherwise the plan's node, when it has room (nothing changes for the
//     usual case);
//   - otherwise the node with the most memory available that has room, but
//     only when the copies are on storage every node reaches (a Cluster
//     Shared Volume): disks on one node's own drive start only there.
//
// When no node has room the cutover does not start and nothing changes; the
// row says what the VM needs and what each node has free, and offers
// **Start on <node> instead** for a node that fits only the choice the
// operator pinned. The choice stays the operator's: Choose where it starts
// sets a node or Automatic (mbRunner.SetNode) at any time before cutover.
// Copies are still made through the plan's node; only the new VM is created
// on the chosen one (mbVM.StartedOn), so the copy records never move.

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// mbNodeRoom is what one node has free, read just now.
type mbNodeRoom struct {
	Name  string `json:"name"`
	State string `json:"state,omitempty"`
	// AvailableMB is memory a starting VM can be given: the lower of what
	// Windows calls available (free and standby) and what Hyper-V's own
	// memory balancer says it can give out (mbAvailableMemoryPS); TotalMB
	// the node's physical memory.
	AvailableMB int64 `json:"availableMB"`
	// WindowsMB and HyperVMB are those two readings (0 when not read).
	WindowsMB int64 `json:"windowsMB,omitempty"`
	HyperVMB  int64 `json:"hypervMB,omitempty"`
	TotalMB   int64 `json:"totalMB,omitempty"`
	// CPUs is the node's logical processors; a VM cannot be given more.
	CPUs         int `json:"cpus,omitempty"`
	RunningVMs   int `json:"runningVMs"`
	RunningVCPUs int `json:"runningVCPUs"`
	// Error is why the node could not be read; such a node is never chosen.
	Error string `json:"error,omitempty"`
	// Guardians are the thumbprints of the node's Shielded VM local
	// certificates that have their private key; GuardiansRead is false
	// when the store could not be read.
	Guardians     []string `json:"guardians,omitempty"`
	GuardiansRead bool     `json:"guardiansRead,omitempty"`
	// VMs are the node's running VMs, which Make room may live migrate
	// (movebatch_rebalance.go).
	VMs []mbRunningVM `json:"vms,omitempty"`
	// Fits and Why are filled by mbDecidePlacement.
	Fits bool   `json:"fits"`
	Why  string `json:"why,omitempty"`
}

// mbPlaceInput is what a target reads for one VM.
type mbPlaceInput struct {
	// Planned is the node the plan creates its VMs on.
	Planned string
	// CanMove is true when the copies are on storage every node reaches;
	// CanMoveWhy says why not otherwise.
	CanMove    bool
	CanMoveWhy string
	NeedMB     int64
	NeedCPUs   int
	// MinMB is the least memory the guest should get (mbGuestMinMB) and
	// MinWhat what needs it; used to warn about Start with less memory.
	MinMB   int64
	MinWhat string
	// SourceMB is the memory the VM had on the source; DynamicOK is false
	// for guests that keep their own memory (mbKeepsOwnMemory), and
	// DynMinMB the least memory dynamic memory may take it to (what the
	// guest needs, mbGuestMinMB).
	SourceMB  int64
	DynamicOK bool
	DynMinMB  int64
	// VTPM is true for a VM that gets a virtual TPM on Hyper-V: it starts
	// only on a node whose Shielded VM local certificates every other node
	// holds (mbVTPMProblems).
	VTPM bool
	// Storage names the volume holding the copies and its free space.
	Storage     string
	StorageFree uint64
	Nodes       []mbNodeRoom
	// KeepStatic names VMs plans mark as SQL Server or domain
	// controllers (lower case Hyper-V ID or name, to why), which Make room
	// never switches to Dynamic Memory (movebatch_makeroom_dynamic.go).
	KeepStatic map[string]string
}

// mbPlacement is the last reading of where a VM can start, kept on the VM.
type mbPlacement struct {
	Checked  time.Time `json:"checked"`
	NeedMB   int64     `json:"needMB"`
	NeedCPUs int       `json:"needCPUs,omitempty"`
	Planned  string    `json:"planned,omitempty"`
	// Chosen is the node the VM starts on, "" when none has room now.
	Chosen string `json:"chosen,omitempty"`
	// Pinned is true when Chosen (or the node without room) is the
	// operator's own choice.
	Pinned      bool   `json:"pinned,omitempty"`
	CanMove     bool   `json:"canMove"`
	CanMoveWhy  string `json:"canMoveWhy,omitempty"`
	Storage     string `json:"storage,omitempty"`
	StorageFree uint64 `json:"storageFree,omitempty"`
	// Others lists nodes with room other than Chosen, best first, so the
	// row can offer them ("Start on HV-HOST01 instead").
	Others []string     `json:"others,omitempty"`
	Nodes  []mbNodeRoom `json:"nodes"`
	// Why is one line in plain words; Detail what each node has free.
	Why    string `json:"why"`
	Detail string `json:"detail,omitempty"`
	// FitMB is the most memory a node with free room can give the VM now
	// (mbFitMB), offered as Start with less memory when nothing fits;
	// FitNode is that node and FitWarn says what the smaller size takes
	// away.
	FitMB   int64  `json:"fitMB,omitempty"`
	FitNode string `json:"fitNode,omitempty"`
	FitWarn string `json:"fitWarn,omitempty"`
	// FitDynamic offers Turn on Dynamic Memory: the VM starts with FitMB
	// and may grow to FitMaxMB or drop to FitMinMB. Not offered for guests
	// that keep their own memory.
	FitDynamic bool  `json:"fitDynamic,omitempty"`
	FitMinMB   int64 `json:"fitMinMB,omitempty"`
	FitMaxMB   int64 `json:"fitMaxMB,omitempty"`
	// Rebalance is a set of live migrations that would make room on one
	// node (movebatch_rebalance.go); RebalanceWhy says why none can.
	Rebalance    *mbRebalance `json:"rebalance,omitempty"`
	RebalanceWhy string       `json:"rebalanceWhy,omitempty"`
	// Dynamic suggests switching other VMs of one node to Dynamic Memory
	// (movebatch_makeroom_dynamic.go); DynamicWhy says why that cannot make room.
	Dynamic    *mbDynPlan `json:"dynamic,omitempty"`
	DynamicWhy string     `json:"dynamicWhy,omitempty"`
}

// errMBNoRoom stops a cutover before it changes anything.
var errMBNoRoom = errors.New("no Hyper-V host has room to start the new VM")

// mbSameNode compares node names by their first label.
func mbSameNode(a, b string) bool {
	short := func(name string) string {
		name = strings.TrimSpace(name)
		if mbLooksLikeAddress(name) {
			return strings.ToLower(name)
		}
		return strings.ToLower(strings.SplitN(name, ".", 2)[0])
	}
	return short(a) != "" && short(a) == short(b)
}

func mbLooksLikeAddress(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if !(r == '.' || r == ':' || r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F') {
			return false
		}
	}
	return strings.ContainsAny(name, ".:") && strings.IndexFunc(name, func(r rune) bool { return r >= '0' && r <= '9' }) >= 0
}

// mbNodeFits says whether a node can start a VM that needs needMB of memory
// and cpus processors, and why not. The memory counts the headroom a start
// takes on top of the VM's own (mbMemoryHeadroomMB).
func mbNodeFits(n mbNodeRoom, needMB int64, cpus int) (bool, string) {
	switch {
	case n.Error != "":
		return false, "could not be read: " + n.Error
	case n.State != "" && !strings.EqualFold(n.State, "Up"):
		return false, "is " + strings.ToLower(n.State) + " in the cluster"
	case cpus > 0 && n.CPUs > 0 && n.CPUs < cpus:
		return false, fmt.Sprintf("has %d logical processors and the VM is given %d", n.CPUs, cpus)
	case needMB > 0 && n.AvailableMB < needMB+mbMemoryHeadroomMB(needMB):
		return false, fmt.Sprintf("has %s of memory free (starting it takes about %s)", vmMemText(n.AvailableMB), vmMemText(needMB+mbMemoryHeadroomMB(needMB)))
	}
	return true, ""
}

// mbNodeLine is one node in plain words.
func mbNodeLine(n mbNodeRoom) string {
	if n.Error != "" {
		return n.Name + " could not be read (" + n.Error + ")"
	}
	parts := []string{fmt.Sprintf("%s free", vmMemText(n.AvailableMB))}
	if n.TotalMB > 0 {
		parts[0] = fmt.Sprintf("%s of %s memory free", vmMemText(n.AvailableMB), vmMemText(n.TotalMB))
	} else {
		parts[0] += " memory"
	}
	if n.HyperVMB > 0 && n.WindowsMB > n.HyperVMB+1024 {
		parts[0] += fmt.Sprintf(" (Hyper-V can give out %s; Windows counts %s available, including file cache and memory kept for the host)", vmMemText(n.HyperVMB), vmMemText(n.WindowsMB))
	}
	if n.CPUs > 0 {
		parts = append(parts, fmt.Sprintf("%d logical processors with %d virtual processors in use by %d running VMs", n.CPUs, n.RunningVCPUs, n.RunningVMs))
	}
	line := n.Name + ": " + strings.Join(parts, ", ")
	if n.State != "" && !strings.EqualFold(n.State, "Up") {
		line += " (" + strings.ToLower(n.State) + ")"
	}
	return line
}

// mbDecidePlacement picks the node a VM starts on. pinned is the
// operator's choice ("" is automatic).
func mbDecidePlacement(vmName, pinned string, in mbPlaceInput, now time.Time) mbPlacement {
	p := mbDecidePlacementOnly(vmName, pinned, in, now)
	if p.Chosen == "" {
		p.Rebalance, p.RebalanceWhy = mbPlanRebalance(vmName, pinned, in)
		p.Dynamic, p.DynamicWhy = mbPlanDynamic(vmName, pinned, in)
		p.FitMB, p.FitNode = mbFitMB(in)
		if p.FitMB > 0 {
			p.Why += fmt.Sprintf(" It would start on %s with %s of memory.", p.FitNode, vmMemText(p.FitMB))
			if in.MinMB > 0 && p.FitMB < in.MinMB {
				p.FitWarn = fmt.Sprintf("%s is below the %s %s needs to run well; it may be slow or fail to start.", vmMemText(p.FitMB), vmMemText(in.MinMB), in.MinWhat)
			}
			if in.DynamicOK && in.SourceMB > p.FitMB {
				p.FitDynamic = true
				p.FitMinMB, p.FitMaxMB = p.FitMB/2, in.SourceMB
				if p.FitMinMB < mbSizeMinMB {
					p.FitMinMB = mbSizeMinMB
				}
				if in.DynMinMB > p.FitMinMB {
					p.FitMinMB = in.DynMinMB
				}
				if p.FitMinMB > p.FitMB {
					p.FitMinMB = p.FitMB
				}
			}
		}
	}
	return p
}

func mbDecidePlacementOnly(vmName, pinned string, in mbPlaceInput, now time.Time) mbPlacement {
	p := mbPlacement{Checked: now.UTC(), NeedMB: in.NeedMB, NeedCPUs: in.NeedCPUs, Planned: in.Planned, CanMove: in.CanMove, CanMoveWhy: in.CanMoveWhy, Storage: in.Storage, StorageFree: in.StorageFree}
	nodes := append([]mbNodeRoom(nil), in.Nodes...)
	certs := mbVTPMProblems(in)
	certSkipped := []string{}
	for i := range nodes {
		nodes[i].Fits, nodes[i].Why = mbNodeFits(nodes[i], in.NeedMB, in.NeedCPUs)
		if why := mbVTPMProblemFor(certs, nodes[i].Name); why != "" && nodes[i].Fits {
			nodes[i].Fits, nodes[i].Why = false, why
			certSkipped = append(certSkipped, nodes[i].Name+" is skipped: it "+why+".")
		}
	}
	find := func(name string) *mbNodeRoom {
		for i := range nodes {
			if mbSameNode(nodes[i].Name, name) {
				return &nodes[i]
			}
		}
		return nil
	}
	// Nodes with room, most memory available first, then the fewest
	// virtual processors per logical processor.
	fitting := []mbNodeRoom{}
	for _, n := range nodes {
		if n.Fits {
			fitting = append(fitting, n)
		}
	}
	sort.SliceStable(fitting, func(i, j int) bool {
		if fitting[i].AvailableMB != fitting[j].AvailableMB {
			return fitting[i].AvailableMB > fitting[j].AvailableMB
		}
		li := float64(fitting[i].RunningVCPUs) / float64(max1(fitting[i].CPUs))
		lj := float64(fitting[j].RunningVCPUs) / float64(max1(fitting[j].CPUs))
		return li < lj
	})
	p.Nodes = nodes
	need := vmMemText(in.NeedMB)
	if in.NeedCPUs > 0 {
		need += fmt.Sprintf(" of memory and %d processors", in.NeedCPUs)
	} else {
		need += " of memory"
	}
	lines := []string{vmName + " needs " + need + "."}
	for _, n := range nodes {
		lines = append(lines, mbNodeLine(n)+".")
	}
	if in.Storage != "" {
		line := "Its disks are on " + in.Storage
		if in.StorageFree > 0 {
			line += " (" + vmFormatBytes(int64(in.StorageFree)) + " free)"
		}
		if in.CanMove {
			line += ", which every node reaches."
		} else {
			line += "."
		}
		lines = append(lines, line)
	}
	if !in.CanMove && in.CanMoveWhy != "" {
		lines = append(lines, in.CanMoveWhy)
	}
	if len(certSkipped) > 0 {
		lines = append(lines, vmName+" has a virtual TPM.")
		lines = append(lines, certSkipped...)
		lines = append(lines, mbVTPMFix)
	}
	p.Detail = strings.Join(lines, " ")
	others := func(except string) []string {
		out := []string{}
		for _, n := range fitting {
			if !mbSameNode(n.Name, except) && (in.CanMove || mbSameNode(n.Name, in.Planned)) {
				out = append(out, n.Name)
			}
		}
		return out
	}
	if pinned != "" {
		p.Pinned = true
		n := find(pinned)
		switch {
		case n == nil:
			p.Others = others("")
			p.Why = fmt.Sprintf("You chose %s for %s, but it is not one of the nodes that could be read now, so the cutover did not start and nothing was changed.", pinned, vmName)
		case !in.CanMove && !mbSameNode(pinned, in.Planned):
			p.Others = others("")
			p.Why = fmt.Sprintf("You chose %s for %s, but its copies are where only %s reaches, so the cutover did not start and nothing was changed.", n.Name, vmName, in.Planned)
		case !n.Fits:
			p.Others = others(n.Name)
			p.Why = fmt.Sprintf("You chose %s for %s, but it %s and the VM needs %s, so the cutover did not start and nothing was changed.", n.Name, vmName, n.Why, need)
			if mbVTPMProblemFor(certs, n.Name) != "" {
				p.Why = fmt.Sprintf("You chose %s for %s, which has a virtual TPM, but it %s, so the cutover did not start and nothing was changed. %s", n.Name, vmName, n.Why, mbVTPMFix)
			}
		default:
			p.Chosen = n.Name
			p.Others = others(n.Name)
			p.Why = fmt.Sprintf("%s starts on %s, as you chose (%s memory free).", vmName, n.Name, vmMemText(n.AvailableMB))
		}
		if p.Chosen == "" && len(p.Others) > 0 {
			p.Why += " " + p.Others[0] + " has room."
		}
		return p
	}
	if planned := find(in.Planned); planned != nil && planned.Fits {
		p.Chosen = planned.Name
		p.Others = others(planned.Name)
		p.Why = fmt.Sprintf("%s starts on %s (%s memory free).", vmName, planned.Name, vmMemText(planned.AvailableMB))
		return p
	} else if planned == nil && in.Planned != "" && len(nodes) == 1 && nodes[0].Fits && !in.CanMove {
		// A standalone host read under another name.
		p.Chosen = nodes[0].Name
		p.Why = fmt.Sprintf("%s starts on %s (%s memory free).", vmName, nodes[0].Name, vmMemText(nodes[0].AvailableMB))
		return p
	}
	plannedText := in.Planned
	if planned := find(in.Planned); planned != nil {
		plannedText = planned.Name + " " + planned.Why
	} else if plannedText != "" {
		plannedText += " could not be read"
	}
	if in.CanMove {
		if len(fitting) > 0 {
			best := fitting[0]
			p.Chosen = best.Name
			p.Others = others(best.Name)
			p.Why = fmt.Sprintf("%s starts on %s, which has room (%s memory free): %s and the VM needs %s.", vmName, best.Name, vmMemText(best.AvailableMB), plannedText, need)
			return p
		}
		p.Why = fmt.Sprintf("No node has room to start %s now (it needs %s), so the cutover did not start and nothing was changed. Free memory on a node by moving or shutting down other VMs there, then cut over again.", vmName, need)
		if len(certSkipped) > 0 {
			p.Why = fmt.Sprintf("%s has a virtual TPM, and no node with room holds Shielded VM local certificates that every other node also has, so the cutover did not start and nothing was changed. %s", vmName, mbVTPMFix)
		}
		return p
	}
	p.Why = fmt.Sprintf("%s cannot start: %s and the VM needs %s, so the cutover did not start and nothing was changed. Free memory there by moving or shutting down other VMs, then cut over again.", vmName, plannedText, need)
	if planned := find(in.Planned); planned != nil && mbVTPMProblemFor(certs, planned.Name) != "" {
		p.Why = fmt.Sprintf("%s has a virtual TPM and cannot start: %s, so the cutover did not start and nothing was changed. %s", vmName, plannedText, mbVTPMFix)
	}
	return p
}

func max1(n int) int {
	if n < 1 {
		return 1
	}
	return n
}

// mbCheckNode checks a node name the operator chose ("" is automatic).
func mbCheckNode(node string) error {
	node = strings.TrimSpace(node)
	if node != "" && !hvRemoteNodePattern.MatchString(node) {
		return errors.New("choose a node from the list")
	}
	return nil
}

// SetNode sets where a VM starts ("" is automatic). It changes nothing on
// any host.
func (r *mbRunner) SetNode(id string, vmIDs []string, node string) ([]string, error) {
	node = strings.TrimSpace(node)
	if err := mbCheckNode(node); err != nil {
		return nil, err
	}
	if len(vmIDs) == 0 {
		return nil, errors.New("choose the VMs")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return nil, err
	}
	chosen := []*mbVM{}
	for _, vmID := range vmIDs {
		vm := mbFindVM(plan, vmID)
		if vm == nil {
			return nil, errors.New("a chosen VM is no longer in the plan")
		}
		switch vm.State {
		case mbDone:
			return nil, errors.New(vm.Name + " is already cut over; live migrate it in the cluster to move it")
		case mbCutting:
			return nil, errors.New(vm.Name + " is being cut over")
		}
		chosen = append(chosen, vm)
	}
	names := []string{}
	for _, vm := range chosen {
		vm.Node = node
		names = append(names, vm.Name)
		where := "the best node at cutover"
		if node != "" {
			where = node
		}
		r.logFor(vm.Name, "Starts on "+where+" (chosen in the plan).")
	}
	return names, r.saveLocked()
}

// SetPlacement keeps a reading of where a VM can start.
func (r *mbRunner) SetPlacement(id, vmID string, p mbPlacement) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return err
	}
	vm := mbFindVM(plan, vmID)
	if vm == nil {
		return errors.New("the VM is no longer in the plan")
	}
	vm.Placement = &p
	return r.saveLocked()
}

// mbPlaceTarget reads, without changing anything, what each node that could
// start a VM has free.
type mbPlaceTarget interface {
	ReadPlacement(ctx context.Context, plan *mbPlan, vm *mbVM) (mbPlaceInput, error)
}

// Placement reads where a VM can start now and keeps the reading (read
// only on every host).
func (r *mbRunner) Placement(ctx context.Context, id, vmID string) (mbPlacement, error) {
	reader, ok := r.target.(mbPlaceTarget)
	if !ok {
		return mbPlacement{}, errors.New("this plan's target cannot be read for room")
	}
	r.mu.Lock()
	plan, err := r.planLocked(id)
	if err != nil {
		r.mu.Unlock()
		return mbPlacement{}, err
	}
	vm := mbFindVM(plan, vmID)
	if vm == nil {
		r.mu.Unlock()
		return mbPlacement{}, errors.New("the VM is no longer in the plan")
	}
	snapshot, vmCopy := mbPlanFor(plan, vm), *vm
	keep := r.keepStaticLocked()
	r.mu.Unlock()
	in, err := reader.ReadPlacement(ctx, &snapshot, &vmCopy)
	if err != nil {
		return mbPlacement{}, err
	}
	in.KeepStatic = keep
	p := mbDecidePlacement(vmCopy.Name, vmCopy.Node, in, r.now())
	return p, r.SetPlacement(id, vmID, p)
}

// placeCutover reads where the VM can start before a cutover. ok is false
// when the target cannot say (the plan then keeps its older memory check).
func (r *mbRunner) placeCutover(plan *mbPlan, vm *mbVM, log func(string)) (mbPlacement, bool) {
	reader, ok := r.target.(mbPlaceTarget)
	if !ok {
		return mbPlacement{}, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	in, err := reader.ReadPlacement(ctx, plan, vm)
	if err != nil {
		log("Could not read which Hyper-V host has room for " + vm.Name + ": " + err.Error())
		return mbPlacement{}, false
	}
	if len(in.Nodes) == 0 {
		return mbPlacement{}, false
	}
	r.mu.Lock()
	in.KeepStatic = r.keepStaticLocked()
	r.mu.Unlock()
	return mbDecidePlacement(vm.Name, vm.Node, in, r.now()), true
}

// mbAvailableMemoryPS is PowerShell that sets target.availableMB (and
// windowsMB, hypervMB) to the memory a starting VM can be given. Windows'
// available memory counts the file cache and the memory Hyper-V keeps back
// for the host, so on its own it said HV-HOST02 had room for a 53 GB VM
// that Hyper-V then could not start (2026-12-02). Hyper-V's Dynamic Memory
// Balancer reports what it can actually give out; the lower of the two is
// used. It only reads. onError runs with the exception in $_ when Windows'
// figure cannot be read.
func mbAvailableMemoryPS(target, onError string) string {
	return `try { $memWin = [int64]([double](Get-CimInstance -ClassName Win32_PerfRawData_PerfOS_Memory -ErrorAction Stop).AvailableBytes / 1MB); ` + target + `.availableMB = $memWin; ` + target + `.windowsMB = $memWin } catch { ` + onError + ` }
try {
    $memBal = @(Get-CimInstance -ClassName Win32_PerfFormattedData_BalancerStats_HyperVDynamicMemoryBalancer -ErrorAction Stop | Where-Object { [string]$_.Name -eq 'System Balancer' })
    if ($memBal.Count -eq 1 -and $memBal[0].AvailableMemory -ne $null) {
        $memHv = [int64]$memBal[0].AvailableMemory
        if ($memHv -lt 0) { $memHv = 0 }
        ` + target + `.hypervMB = $memHv
        if (` + target + `.availableMB -le 0 -or $memHv -lt ` + target + `.availableMB) { ` + target + `.availableMB = $memHv }
    }
} catch { }
`
}
