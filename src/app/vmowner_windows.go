//go:build windows

package main

import (
	"context"
	"strings"
	"time"
)

// vmOwnerLimit bounds one lookup of where a VM runs.
const vmOwnerLimit = 2 * time.Minute

// vmOwnerNode returns the Hyper-V computer that holds the VM with this ID
// now (AGENTS rule 160): "" for this computer, else the node's name. hint
// is the host recorded for it and is asked first; then this computer, the
// Up nodes of this computer's cluster and of the connected Hyper-V host or
// cluster. When no computer that answered has the VM, hint is returned
// unchanged so the step itself reports the VM as gone. log is told when the
// VM moved.
func (a *application) vmOwnerNode(ctx context.Context, id, name, hint string, log func(string)) (string, error) {
	if id == "" {
		return hint, nil
	}
	self := []string{}
	if vmHyperVHere() {
		self = append(self, "")
	}
	local := vmOwnerUpNodes(a.localCluster().Nodes)
	a.mu.Lock()
	remote := []string{}
	if info := a.hvRemote.info; info != nil {
		remote = append(remote, a.hvRemote.host)
		remote = append(remote, vmOwnerUpNodes(info.Nodes)...)
	}
	a.mu.Unlock()
	first := []string{a.vmOwnerLocal(hint)}
	candidates := a.vmOwnerNormalize(vmOwnerCandidates(first, self, local, remote))
	return a.vmOwnerPick(ctx, id, name, hint, candidates, func(ctx context.Context, node string) ([]string, error) {
		return a.runHostScript(ctx, node, vmOwnerScript(id, a.guestOfflineReport(node)))
	}, log)
}

// vmOwnerLocal turns this computer's own name into "".
func (a *application) vmOwnerLocal(host string) string {
	if mbSameNode(host, a.computerName) {
		return ""
	}
	return host
}

func (a *application) vmOwnerPick(ctx context.Context, id, name, hint string, candidates []string, run func(ctx context.Context, node string) ([]string, error), log func(string)) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, vmOwnerLimit)
	defer cancel()
	result, err := vmOwnerResolve(ctx, name, candidates, run)
	if err != nil {
		return hint, err
	}
	if !result.Found {
		return hint, nil
	}
	node := a.vmOwnerLocal(result.Node)
	if log != nil && !vmOwnerSame(node, a.vmOwnerLocal(hint)) {
		where := node
		if where == "" {
			where = "this computer (" + a.computerName + ")"
		}
		was := hint
		if a.vmOwnerLocal(hint) == "" {
			was = "this computer"
		}
		log(name + " runs on " + where + " now, not " + vmNonEmpty(was, "the host recorded for it") + ", so this step runs there.")
	}
	return node, nil
}

// vmOwnerNormalize writes this computer as "" and drops repeats.
func (a *application) vmOwnerNormalize(candidates []string) []string {
	mapped := make([]string, 0, len(candidates))
	for _, c := range candidates {
		mapped = append(mapped, a.vmOwnerLocal(c))
	}
	return vmOwnerCandidates(mapped)
}

// vmOwnerSame compares hosts by short name; "" is this computer.
func vmOwnerSame(a, b string) bool {
	if a == "" || b == "" {
		return a == b
	}
	return mbSameNode(a, b)
}

// planVMNodeNow is mbVMNode asked again of the cluster: the node that holds
// the plan VM's new Hyper-V VM now, reached the way the plan reaches its
// host (this computer's account for this computer's cluster, the connected
// host's account for a remote plan).
func (t *mbHostTarget) planVMNodeNow(ctx context.Context, plan *mbPlan, vm *mbVM, id, hint string, log func(string)) (string, error) {
	recorded := hint
	if recorded == "" {
		recorded = mbVMNode(plan, vm)
	}
	if id == "" {
		return recorded, nil
	}
	lists := [][]string{{recorded}, {mbHANode(plan)}}
	if mbRemote(plan) {
		if hv, err := t.remoteHV(plan); err == nil && hv.info != nil {
			lists = append(lists, vmOwnerUpNodes(hv.info.Nodes))
		}
	} else {
		lists = append(lists, []string{""}, vmOwnerUpNodes(t.a.localCluster().Nodes))
	}
	candidates := []string{}
	for _, c := range t.a.vmOwnerNormalize(vmOwnerCandidates(lists...)) {
		if mbRemote(plan) && c == "" {
			continue
		}
		candidates = append(candidates, c)
	}
	name := ""
	if vm != nil {
		name = vm.Name
	}
	return t.a.vmOwnerPick(ctx, id, name, recorded, candidates, func(ctx context.Context, node string) ([]string, error) {
		lines, runErr, err := t.runPlanHostScriptOn(ctx, plan, node, func(report string) string { return vmOwnerScript(id, report) })
		if err != nil {
			return nil, err
		}
		return lines, runErr
	}, log)
}

// guestTargetOnOwner points a PowerShell Direct target at the node that runs
// the VM now (AGENTS rule 160). PowerShell Direct reaches a VM only on the
// Hyper-V computer that holds it, so a fix-up, role check or any guest step
// started on the node recorded at the cutover fails once the cluster moved
// the VM. A node that is not connected yet is connected the way fix-ups
// connect one (guestFixReach), or the answer says how.
func (a *application) guestTargetOnOwner(target guestTarget, vmid, logVM string) (guestTarget, error) {
	if (target.Mode != "direct" && target.Mode != "hostdirect") || !vmHyperVIDPattern.MatchString(vmid) {
		return target, nil
	}
	hint := ""
	if target.Mode == "hostdirect" {
		hint = target.Host
	}
	log := func(text string) {
		if logVM != "" {
			a.vmwareLogFor(logVM, "%s", text)
		} else {
			a.vmwareLog("%s", text)
		}
	}
	node, err := a.vmOwnerNode(context.Background(), vmid, target.VM, hint, log)
	if err != nil {
		return target, err
	}
	if vmOwnerSame(node, a.vmOwnerLocal(hint)) {
		return target, nil
	}
	if node == "" {
		target.Mode, target.Host = "direct", ""
		return target, nil
	}
	if err := a.guestFixReach(target.VM, node); err != nil {
		return target, err
	}
	target.Mode, target.Host = "hostdirect", node
	return target, nil
}

// hypervSourceHostNow is the Hyper-V computer that holds an old Hyper-V VM
// now: the host recorded at the cutover, else any other host of the same
// read that has a VM with its ID (Move-HyperVVM.ps1 State, read only). A
// cluster may have moved the old VM since the cutover.
func (a *application) hypervSourceHostNow(ctx context.Context, rec *rbRecord, log func(string)) *hypervScriptHost {
	recorded := hypervSourceHost(rec.Source.Server, rec.Source.Host)
	candidates := []string{recorded}
	a.mu.Lock()
	if inventory := a.vmware.inventoryFor(rec.Source.Server); inventory != nil {
		for _, host := range inventory.Hosts {
			if host.ConnectionState == "" || strings.EqualFold(host.ConnectionState, "connected") {
				candidates = append(candidates, vmNonEmpty(host.Reach, host.Name))
			}
		}
	}
	a.mu.Unlock()
	list := vmOwnerCandidates(candidates)
	for i, candidate := range list {
		if candidate == "" {
			continue
		}
		host := a.hypervHostFor(candidate, log)
		if len(list) == 1 {
			return host
		}
		var state struct {
			Name string `json:"name"`
		}
		probe, cancel := context.WithTimeout(ctx, vmOwnerLimit)
		err := host.run(probe, "State", rec.Source.VMID, nil, &state)
		cancel()
		if err == nil && state.Name != "" {
			if i > 0 && log != nil {
				log(rec.Source.Name + " runs on " + candidate + " now, not " + recorded + ", so this step runs there.")
			}
			return host
		}
	}
	return a.hypervHostFor(recorded, log)
}
