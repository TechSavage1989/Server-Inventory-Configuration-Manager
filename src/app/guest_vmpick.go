package main

import (
	"sort"
	"strings"
	"time"
)

// guestVMChoice is one Hyper-V VM Prepare and fix up offers in its VM list
// (2026-11-28, owner: "can it not discover and let you pick already
// existing or cut over vms?"). VMs this application cut over come first,
// newest first, labelled with what cut them over; then the VMs the host
// reports. Typing a name still works.
type guestVMChoice struct {
	Name    string    `json:"name"`
	ID      string    `json:"id,omitempty"`
	State   string    `json:"state,omitempty"`
	Host    string    `json:"host,omitempty"`
	CutOver time.Time `json:"cutOver,omitempty"`
	Via     string    `json:"via,omitempty"`
	// Fix is the VM's fix-up state when one is recorded.
	Fix string `json:"fix,omitempty"`
}

// guestVMChoices joins the cut-over VMs of the migration plans and the
// fix-up board with the VMs the host lists. host is the connected remote
// host for hostdirect ("" for this host); a plan VM created on another node
// of a remote plan is still listed (it may have moved).
func guestVMChoices(hostVMs []guestVMChoice, plans []mbPlanView, fixes []guestFixStatus, remote bool) []guestVMChoice {
	byName := map[string]int{}
	out := []guestVMChoice{}
	add := func(choice guestVMChoice) {
		key := strings.ToLower(strings.TrimSpace(choice.Name))
		if key == "" {
			return
		}
		if at, ok := byName[key]; ok {
			existing := &out[at]
			if existing.ID == "" {
				existing.ID = choice.ID
			}
			if existing.State == "" {
				existing.State = choice.State
			}
			if existing.Host == "" {
				existing.Host = choice.Host
			}
			if existing.CutOver.IsZero() {
				existing.CutOver = choice.CutOver
			}
			if existing.Via == "" {
				existing.Via = choice.Via
			}
			if existing.Fix == "" {
				existing.Fix = choice.Fix
			}
			return
		}
		byName[key] = len(out)
		out = append(out, choice)
	}
	fixOf := map[string]guestFixStatus{}
	for _, f := range fixes {
		fixOf[strings.ToLower(f.VM)] = f
	}
	cut := []guestVMChoice{}
	for _, plan := range plans {
		if (plan.Settings.RemoteHost != "") != remote {
			continue
		}
		for _, vm := range plan.VMs {
			if vm.State != mbDone || vm.HyperVID == "" {
				continue
			}
			choice := guestVMChoice{Name: vm.Name, ID: vm.HyperVID, CutOver: vm.CutOver, Via: "Migration plan " + plan.Name}
			if remote {
				choice.Host = plan.Settings.Node
			}
			if f, ok := fixOf[strings.ToLower(vm.Name)]; ok {
				choice.Fix = f.State
			}
			cut = append(cut, choice)
		}
	}
	for _, f := range fixes {
		if f.HyperVID == "" || (f.Host != "") != remote {
			continue
		}
		cut = append(cut, guestVMChoice{Name: f.VM, ID: f.HyperVID, Host: f.Host, CutOver: f.Started, Via: "Move VMs", Fix: f.State})
	}
	sort.SliceStable(cut, func(i, j int) bool { return cut[i].CutOver.After(cut[j].CutOver) })
	for _, c := range cut {
		add(c)
	}
	rest := append([]guestVMChoice(nil), hostVMs...)
	sort.SliceStable(rest, func(i, j int) bool { return strings.ToLower(rest[i].Name) < strings.ToLower(rest[j].Name) })
	for _, c := range rest {
		add(c)
	}
	return out
}
