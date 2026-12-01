package main

// Size on Hyper-V (2026-12-01, owner: "i'd like the option of reducing
// memory or CPU during the migration for VMs that may need to be made
// smaller to fit the resources"). A migration plan VM can be given less (or
// more) memory, dynamic memory and a different number of processors on
// Hyper-V (mbVM.Size). Nothing changes on the VMware VM: the size is used
// only when this application creates the Hyper-V VM (production and test)
// and when it works out whether a node has room (mbSized). Empty values keep
// the source's sizes. mbSizeWarnings says in plain words when a size goes
// below what the guest's Windows or Linux, a domain controller or SQL
// Server needs, or below what the VM had.

import (
	"errors"
	"fmt"
	"strings"
)

// mbSize is the Hyper-V size of a plan VM; zero values keep the source's.
type mbSize struct {
	MemoryMB int64 `json:"memoryMB,omitempty"`
	CPUs     int   `json:"cpus,omitempty"`
	// Dynamic turns on Hyper-V dynamic memory: the VM starts with
	// MemoryMB, may drop to half of it (at least 512 MB) when idle and may
	// grow to the memory it had on the source.
	Dynamic bool `json:"dynamic,omitempty"`
	// MinMB and MaxMB are the dynamic memory range the operator chose; 0
	// uses mbDynamicRange's default for the VM's role.
	MinMB int64 `json:"minMB,omitempty"`
	MaxMB int64 `json:"maxMB,omitempty"`
}

const (
	mbSizeMinMB   = 512
	mbSizeMaxMB   = 12 << 20 // 12 TB, Hyper-V's limit for a generation 2 VM
	mbSizeMaxCPUs = 240
)

func (s *mbSize) empty() bool {
	return s == nil || (s.MemoryMB == 0 && s.CPUs == 0 && !s.Dynamic && s.MinMB == 0 && s.MaxMB == 0)
}

// mbCheckSize checks a size the operator typed. Memory is rounded up to an
// even number of MB, as Hyper-V needs.
func mbCheckSize(s mbSize) (mbSize, error) {
	if s.MemoryMB != 0 && (s.MemoryMB < mbSizeMinMB || s.MemoryMB > mbSizeMaxMB) {
		return s, fmt.Errorf("give the VM between %s and 12 TB of memory", vmMemText(mbSizeMinMB))
	}
	if s.CPUs < 0 || s.CPUs > mbSizeMaxCPUs {
		return s, fmt.Errorf("give the VM between 1 and %d processors", mbSizeMaxCPUs)
	}
	if !s.Dynamic {
		s.MinMB, s.MaxMB = 0, 0
	}
	if s.MinMB != 0 && (s.MinMB < mbSizeMinMB || s.MinMB > mbSizeMaxMB) {
		return s, fmt.Errorf("give dynamic memory a minimum between %s and 12 TB", vmMemText(mbSizeMinMB))
	}
	if s.MaxMB != 0 && (s.MaxMB < mbSizeMinMB || s.MaxMB > mbSizeMaxMB) {
		return s, fmt.Errorf("give dynamic memory a maximum between %s and 12 TB", vmMemText(mbSizeMinMB))
	}
	if s.MemoryMB > 0 && s.MinMB > s.MemoryMB {
		return s, errors.New("the minimum memory is above the startup memory: make it the same or less")
	}
	if s.MemoryMB > 0 && s.MaxMB > 0 && s.MaxMB < s.MemoryMB {
		return s, errors.New("the maximum memory is below the startup memory: make it the same or more")
	}
	if s.MinMB > 0 && s.MaxMB > 0 && s.MinMB > s.MaxMB {
		return s, errors.New("the minimum memory is above the maximum")
	}
	s.MemoryMB += s.MemoryMB % 2
	s.MinMB += s.MinMB % 2
	s.MaxMB += s.MaxMB % 2
	return s, nil
}

// vmDynamicMemory is the dynamic memory range of a new Hyper-V VM.
type vmDynamicMemory struct {
	MinMB int64
	MaxMB int64
}

// mbSized is the VM as it is created on Hyper-V: the source with the plan's
// size, plus the dynamic memory range when it is on.
func mbSized(m vmMachine, s *mbSize) (vmMachine, *vmDynamicMemory) {
	if s.empty() {
		return m, nil
	}
	source := m.MemoryMB
	if s.MemoryMB > 0 {
		m.MemoryMB = s.MemoryMB
	}
	if s.CPUs > 0 {
		m.CPUs = s.CPUs
		if m.CoresPerSocket > m.CPUs {
			m.CoresPerSocket = m.CPUs
		}
	}
	if !s.Dynamic {
		return m, nil
	}
	min, max := mbDynamicRange(m.MemoryMB, source, m)
	if s.MinMB > 0 {
		min = s.MinMB
	}
	if s.MaxMB > 0 {
		max = s.MaxMB
	}
	if min > m.MemoryMB {
		min = m.MemoryMB
	}
	if max < m.MemoryMB {
		max = m.MemoryMB
	}
	dyn := &vmDynamicMemory{MinMB: min + min%2, MaxMB: max + max%2}
	return m, dyn
}

// mbDynamicRange is the default dynamic memory range for a VM that starts
// with start MB and had source MB: down to half of the startup memory, but
// never below 512 MB or what the guest's operating system and role need
// (mbGuestMinMB), and up to what it had on the source.
func mbDynamicRange(start, source int64, m vmMachine) (int64, int64) {
	if start < mbSizeMinMB {
		start = mbSizeMinMB
	}
	min := start / 2
	if min < mbSizeMinMB {
		min = mbSizeMinMB
	}
	if need, _ := mbGuestMinMB(m); need > min {
		min = need
	}
	if min > start {
		min = start
	}
	max := source
	if max < start {
		max = start
	}
	return min + min%2, max + max%2
}

// mbKeepsOwnMemory is true for guests that manage their own memory (SQL
// Server, Exchange) and should get a fixed amount rather than dynamic
// memory.
func mbKeepsOwnMemory(m vmMachine) bool {
	return mbLooksSQL(m) || strings.Contains(strings.ToLower(m.Name), "exch")
}

// mbGuestMinMB is the least memory the guest should get, and what needs
// it, from its operating system and role. 0 when nothing is known.
func mbGuestMinMB(m vmMachine) (int64, string) {
	os := strings.ToLower(m.GuestOS + " " + m.GuestOSRunning + " " + m.GuestID)
	min, what := int64(0), ""
	set := func(mb int64, text string) {
		if mb > min {
			min, what = mb, text
		}
	}
	switch {
	case strings.Contains(os, "windows 11") || strings.Contains(os, "windows11"):
		set(4096, "Windows 11")
	case strings.Contains(os, "windows 10") || strings.Contains(os, "windows9"):
		set(2048, "Windows 10")
	case strings.Contains(os, "2025") || strings.Contains(os, "2022") || strings.Contains(os, "2019") || strings.Contains(os, "2016") || strings.Contains(os, "srvnext") || strings.Contains(os, "windows2019") || strings.Contains(os, "windows2022"):
		set(2048, "Windows Server with the desktop")
	case strings.Contains(os, "2012") || strings.Contains(os, "2008") || strings.Contains(os, "windows 7") || strings.Contains(os, "windows 8"):
		set(1024, "this Windows version")
	case strings.Contains(os, "win"):
		set(2048, "Windows")
	case strings.TrimSpace(os) != "":
		set(1024, "the guest operating system")
	}
	if dc, _ := rbDomainController(m); dc {
		set(4096, "a domain controller")
	}
	if mbLooksSQL(m) {
		set(4096, "SQL Server")
	}
	return min, what
}

// mbSizeWarnings says in plain words what a size takes away. The size is
// still allowed: the operator decides.
func mbSizeWarnings(m vmMachine, s *mbSize) []string {
	if s.empty() {
		return nil
	}
	sized, dyn := mbSized(m, s)
	out := []string{}
	if min, what := mbGuestMinMB(m); min > 0 && sized.MemoryMB < min {
		out = append(out, fmt.Sprintf("%s is below the %s %s needs to run well; it may be slow, page heavily or fail to start.", vmMemText(sized.MemoryMB), vmMemText(min), what))
	} else if dyn != nil && min > 0 && dyn.MinMB < min {
		out = append(out, fmt.Sprintf("Dynamic memory may take it down to %s when idle, below the %s %s needs.", vmMemText(dyn.MinMB), vmMemText(min), what))
	}
	if m.MemoryMB > 0 && sized.MemoryMB < m.MemoryMB {
		out = append(out, fmt.Sprintf("It had %s on VMware; programs that used that memory will page to disk.", vmMemText(m.MemoryMB)))
	}
	if m.CPUs > 0 && sized.CPUs < m.CPUs {
		out = append(out, fmt.Sprintf("It had %d processors on VMware; busy times will be slower with %d.", m.CPUs, sized.CPUs))
	}
	if dyn != nil && mbKeepsOwnMemory(m) {
		out = append(out, "SQL Server and Exchange keep their own memory: give them a fixed amount rather than dynamic memory.")
	}
	return out
}

// mbSizeText says the size in plain words.
func mbSizeText(m vmMachine, s *mbSize) string {
	sized, dyn := mbSized(m, s)
	text := fmt.Sprintf("%s of memory and %d processors", vmMemText(sized.MemoryMB), max1(sized.CPUs))
	if dyn != nil {
		text = fmt.Sprintf("%s of memory at startup (dynamic, %s to %s) and %d processors", vmMemText(sized.MemoryMB), vmMemText(dyn.MinMB), vmMemText(dyn.MaxMB), max1(sized.CPUs))
	}
	return text
}

// SetSize sets the Hyper-V size of plan VMs. It changes nothing on any
// host or on the VMware VM.
func (r *mbRunner) SetSize(id string, vmIDs []string, size mbSize) ([]string, error) {
	size, err := mbCheckSize(size)
	if err != nil {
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
			return nil, errors.New(vm.Name + " is already cut over; change its size in Hyper-V Manager while it is off")
		case mbCutting:
			return nil, errors.New(vm.Name + " is being cut over")
		}
		chosen = append(chosen, vm)
	}
	names := []string{}
	for _, vm := range chosen {
		if size.empty() {
			vm.Size = nil
			r.logFor(vm.Name, "Size on Hyper-V: the same as on VMware (chosen in the plan).")
		} else {
			copySize := size
			vm.Size = &copySize
			parts := []string{}
			if size.MemoryMB > 0 {
				parts = append(parts, vmMemText(size.MemoryMB)+" of memory")
			}
			if size.Dynamic {
				parts = append(parts, "dynamic memory")
			}
			if size.CPUs > 0 {
				parts = append(parts, fmt.Sprintf("%d processors", size.CPUs))
			}
			r.logFor(vm.Name, "Size on Hyper-V: "+strings.Join(parts, ", ")+" (chosen in the plan; the VMware VM is not changed).")
		}
		// A reading made for the old size no longer says whether it fits.
		vm.Placement = nil
		names = append(names, vm.Name)
	}
	return names, r.saveLocked()
}

// mbFitMB is the most memory, in whole GB, a node that could start the VM
// can give it now, keeping 512 MB back; node is that node. 0 when none
// can give at least 1 GB or the VM's current size already fits.
func mbFitMB(in mbPlaceInput) (int64, string) {
	best, node := int64(0), ""
	certs := mbVTPMProblems(in)
	for _, n := range in.Nodes {
		if n.Error != "" || (n.State != "" && !strings.EqualFold(n.State, "Up")) || mbVTPMProblemFor(certs, n.Name) != "" {
			continue
		}
		if in.NeedCPUs > 0 && n.CPUs > 0 && n.CPUs < in.NeedCPUs {
			continue
		}
		if !in.CanMove && in.Planned != "" && !mbSameNode(n.Name, in.Planned) && len(in.Nodes) > 1 {
			continue
		}
		// The largest whole GB that still leaves the start's headroom:
		// fit + 1024 + fit/16 <= available.
		fit := (n.AvailableMB - 1024) * 16 / 17 / 1024 * 1024
		if fit > best {
			best, node = fit, n.Name
		}
	}
	if best < 1024 || best >= in.NeedMB {
		return 0, ""
	}
	return best, node
}

// mbHyperVPlanFor is vmHyperVPlanFor with the plan VM's Hyper-V size.
func mbHyperVPlanFor(m vmMachine, vm *mbVM, networks []vmNetwork, options vmHyperVOptions) (*vmHyperVPlan, error) {
	sized, dyn := mbSized(m, vm.Size)
	options.Dynamic = dyn
	plan, err := vmHyperVPlanFor(sized, networks, options)
	if err == nil && !vm.Size.empty() {
		plan.Warnings = append(plan.Warnings, "Size on Hyper-V: "+mbSizeText(m, vm.Size)+" (VMware: "+mbSizeText(m, nil)+").")
	}
	return plan, err
}

// VMFor returns a copy of a plan VM and the plan's server.
func (r *mbRunner) VMFor(id, vmID string) (string, mbVM, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return "", mbVM{}, err
	}
	vm := mbFindVM(plan, vmID)
	if vm == nil {
		return "", mbVM{}, errors.New("the VM is no longer in the plan")
	}
	return plan.Server, *vm, nil
}

// mbLooksSQL is true when a check found SQL Server or the name says so.
func mbLooksSQL(m vmMachine) bool {
	return m.Preflight.sqlServer() || strings.Contains(strings.ToLower(m.Name), "sql")
}

// mbMBText is vmMemText, or "" for 0.
func mbMBText(mb int64) string {
	if mb <= 0 {
		return ""
	}
	return vmMemText(mb)
}
