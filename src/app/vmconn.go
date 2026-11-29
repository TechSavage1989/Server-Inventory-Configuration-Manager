package main

import "strings"

// Two Discovery connections at once (rule 91). Discovery keeps one vCenter or
// ESXi connection and one Hyper-V host or cluster connection. The one being
// reviewed is the active connection, held in vmwareRuntime's own fields as
// before, so every tool that reads a.vmware.inventory works on what the
// operator has open. The other kind waits in vmwareRuntime.other with its
// inventory, plan, report paths and, for vSphere, its sign-in, so switching
// back needs no new read. Migration plans, rollback, the old-VM checks and
// the consoles find the vSphere sign-in in either place (vsphereConn), so a
// plan keeps copying while the operator reviews the Hyper-V side.

const (
	vmConnKindVSphere = "vsphere"
	vmConnKindHyperV  = "hyperv"
)

// vmConnFields is embedded in vmwareRuntime: the active connection's fields
// (promoted, so a.vmware.server and the rest read as before) and the waiting
// connection.
type vmConnFields struct {
	server          string
	account         string
	password        string
	thumbprint      string
	certificate     *vmCertificateError
	inventory       *vmInventory
	inventorySerial uint64
	outputFolder    string
	reportPath      string
	runbookPath     string
	planCSVPath     string
	plan            *vmPlan
	// other is the connection of the other kind, waiting while this one
	// is reviewed.
	other *vmConnection
}

// vmConnection is one Discovery connection.
type vmConnection struct {
	server, account, password, thumbprint string
	inventory                             *vmInventory
	plan                                  *vmPlan
	outputFolder, reportPath              string
	runbookPath, planCSVPath              string
}

// kind is vmConnKindHyperV for a Hyper-V inventory, vmConnKindVSphere for
// any other connection (also while a vCenter sign-in is still reading), or
// "" when nothing is open.
func (c vmConnection) kind() string {
	if c.inventory != nil {
		if strings.EqualFold(c.inventory.ServerType, hypervServerType) {
			return vmConnKindHyperV
		}
		return vmConnKindVSphere
	}
	if c.server != "" {
		return vmConnKindVSphere
	}
	return ""
}

func (c vmConnection) empty() bool { return c.server == "" && c.inventory == nil }

// activeConn is the connection being reviewed.
func (v *vmConnFields) activeConn() vmConnection {
	return vmConnection{
		server: v.server, account: v.account, password: v.password, thumbprint: v.thumbprint,
		inventory: v.inventory, plan: v.plan,
		outputFolder: v.outputFolder, reportPath: v.reportPath, runbookPath: v.runbookPath, planCSVPath: v.planCSVPath,
	}
}

// setActive makes c the connection being reviewed. The page reads the
// inventory again because the serial changes.
func (v *vmConnFields) setActive(c vmConnection) {
	v.server, v.account, v.password, v.thumbprint = c.server, c.account, c.password, c.thumbprint
	v.inventory, v.plan = c.inventory, c.plan
	v.outputFolder, v.reportPath, v.runbookPath, v.planCSVPath = c.outputFolder, c.reportPath, c.runbookPath, c.planCSVPath
	v.certificate = nil
	v.inventorySerial++
}

// makeRoomFor gets the active slot ready for a connection of kind: when the
// active connection is the other kind it waits in v.other (replacing what
// waited there, which is of kind), and the active slot is emptied. It
// returns the connection that was dropped, if any. A connection of the same
// kind stays active, so the caller replaces or refreshes it as before.
func (v *vmConnFields) makeRoomFor(kind string) (dropped vmConnection) {
	active := v.activeConn()
	if active.empty() || active.kind() == kind {
		return vmConnection{}
	}
	if v.other != nil {
		dropped = *v.other
	}
	parked := active
	v.other = &parked
	v.setActive(vmConnection{})
	return dropped
}

// waiting is the connection not being reviewed, or nil.
func (v *vmConnFields) waiting() *vmConnection { return v.other }

// connOfKind returns the connection of kind, active or waiting.
func (v *vmConnFields) connOfKind(kind string) (vmConnection, bool) {
	if active := v.activeConn(); !active.empty() && active.kind() == kind {
		return active, true
	}
	if v.other != nil && v.other.kind() == kind {
		return *v.other, true
	}
	return vmConnection{}, false
}

// vsphereConn is the vCenter or ESXi connection, active or waiting.
func (v *vmConnFields) vsphereConn() (vmConnection, bool) {
	return v.connOfKind(vmConnKindVSphere)
}

// vsphereSignIn is the vSphere sign-in held for server (empty password when
// none is held). Migration plans, rollback and consoles use it whichever
// connection is being reviewed.
func (v *vmConnFields) vsphereSignIn(server string) (vmConnection, bool) {
	c, ok := v.vsphereConn()
	if !ok || c.password == "" || (server != "" && !strings.EqualFold(c.server, server)) {
		return vmConnection{}, false
	}
	return c, true
}

// inventoryFor is the inventory of server, active first, then waiting.
func (v *vmConnFields) inventoryFor(server string) *vmInventory {
	if v.inventory != nil && (server == "" || strings.EqualFold(v.inventory.Server, server)) {
		return v.inventory
	}
	if v.other != nil && v.other.inventory != nil && (server == "" || strings.EqualFold(v.other.inventory.Server, server)) {
		return v.other.inventory
	}
	return nil
}

// inventories lists every open inventory, the active one first.
func (v *vmConnFields) inventories() []*vmInventory {
	list := []*vmInventory{}
	if v.inventory != nil {
		list = append(list, v.inventory)
	}
	if v.other != nil && v.other.inventory != nil {
		list = append(list, v.other.inventory)
	}
	return list
}

// inventoryHolding is the open inventory that has a VM with this ID.
func (v *vmConnFields) inventoryHolding(vmID string) *vmInventory {
	for _, inventory := range v.inventories() {
		for index := range inventory.VMs {
			if inventory.VMs[index].ID == vmID {
				return inventory
			}
		}
	}
	return nil
}

// markVMPoweredOff records that a VM was shut down by a cutover, in
// whichever open inventory holds it.
func (v *vmConnFields) markVMPoweredOff(vmID string) {
	for _, inventory := range v.inventories() {
		for index := range inventory.VMs {
			if inventory.VMs[index].ID == vmID {
				inventory.VMs[index].PowerState, inventory.VMs[index].ToolsRunning = "poweredOff", false
			}
		}
	}
}

// switchTo makes the waiting connection whose server is server the active
// one, and the active one waits. It reports whether it switched.
func (v *vmConnFields) switchTo(server string) bool {
	if v.other == nil || !strings.EqualFold(vmConnServer(*v.other), server) {
		return false
	}
	next := *v.other
	active := v.activeConn()
	if active.empty() {
		v.other = nil
	} else {
		v.other = &active
	}
	v.setActive(next)
	return true
}

// forgetActive forgets the active connection; the waiting one, if any,
// becomes active.
func (v *vmConnFields) forgetActive() {
	next := vmConnection{}
	if v.other != nil {
		next = *v.other
		v.other = nil
	}
	v.setActive(next)
}

// restoreWaitingIfEmpty makes the waiting connection active again when the
// active slot holds nothing usable (a sign-in that failed after the Hyper-V
// side was moved aside for it).
func (v *vmConnFields) restoreWaitingIfEmpty() bool {
	if v.inventory != nil || v.other == nil {
		return false
	}
	next := *v.other
	v.other = nil
	v.setActive(next)
	return true
}

func vmConnServer(c vmConnection) string {
	if c.inventory != nil {
		return c.inventory.Server
	}
	return c.server
}

// vmConnectionState is one connection as the page shows it (no password).
type vmConnectionState struct {
	Server      string `json:"server"`
	Kind        string `json:"kind"`
	ServerType  string `json:"serverType"`
	Product     string `json:"product"`
	Account     string `json:"account"`
	SignedIn    bool   `json:"signedIn"`
	Active      bool   `json:"active"`
	VMs         int    `json:"vms"`
	Hosts       int    `json:"hosts"`
	CollectedAt string `json:"collectedAt"`
	// Target and the readiness counts give each connection's tab its own
	// summary (Discovery's connection tabs), counted for its own plan's
	// target with acknowledged review items as ready, as the page counts.
	Target  string `json:"target"`
	Ready   int    `json:"ready"`
	Review  int    `json:"review"`
	Blocked int    `json:"blocked"`
	Skip    int    `json:"skip"`
}

func vmConnStateOf(c vmConnection, active bool) vmConnectionState {
	state := vmConnectionState{Server: vmConnServer(c), Kind: c.kind(), Account: c.account, SignedIn: c.password != "", Active: active}
	if c.inventory != nil {
		state.ServerType, state.Product = c.inventory.ServerType, c.inventory.Product
		state.VMs, state.Hosts = len(c.inventory.VMs), len(c.inventory.Hosts)
		if !c.inventory.CollectedAt.IsZero() {
			state.CollectedAt = c.inventory.CollectedAt.UTC().Format("2006-01-02T15:04:05Z")
		}
		vmConnCountReadiness(&state, c.inventory, c.plan)
	}
	return state
}

// vmConnCountReadiness counts a connection's VMs by readiness for its plan's
// target (Hyper-V when it has no plan).
func vmConnCountReadiness(state *vmConnectionState, inv *vmInventory, plan *vmPlan) {
	target, acks := vmTargetHyperV, map[string]vmPlanVM{}
	if plan != nil {
		if plan.Target != "" {
			target = plan.Target
		}
		for _, item := range plan.VMs {
			acks[item.ID] = item
		}
	}
	state.Target = target
	for i := range inv.VMs {
		vm := &inv.VMs[i]
		status := vmStatusReview
		for j := range vm.Readiness {
			r := &vm.Readiness[j]
			if r.Target != target {
				continue
			}
			status = r.Status
			if item, ok := acks[vm.ID]; ok && vmAcknowledgedReady(r, item) {
				status = vmStatusReady
			}
			break
		}
		switch status {
		case vmStatusReady:
			state.Ready++
		case vmStatusBlocked:
			state.Blocked++
		case vmStatusSkip:
			state.Skip++
		default:
			state.Review++
		}
	}
}

// connections lists the open connections for the page, the active first.
func (v *vmConnFields) connections() []vmConnectionState {
	list := []vmConnectionState{}
	if active := v.activeConn(); !active.empty() {
		list = append(list, vmConnStateOf(active, true))
	}
	if v.other != nil && !v.other.empty() {
		list = append(list, vmConnStateOf(*v.other, false))
	}
	return list
}

// planFor is the migration plan (network map, waves) of server's inventory,
// active first, then waiting.
func (v *vmConnFields) planFor(server string) *vmPlan {
	if v.inventory != nil && strings.EqualFold(v.inventory.Server, server) {
		return v.plan
	}
	if v.other != nil && v.other.inventory != nil && strings.EqualFold(v.other.inventory.Server, server) {
		return v.other.plan
	}
	return nil
}

// bringForward makes the active slot the place for a connection of kind:
// the waiting connection of that kind comes forward (the active one waits),
// or the active connection of the other kind moves aside. It returns the
// connection that was dropped, if any.
func (v *vmConnFields) bringForward(kind string) vmConnection {
	if v.other != nil && v.other.kind() == kind {
		v.switchTo(vmConnServer(*v.other))
		return vmConnection{}
	}
	return v.makeRoomFor(kind)
}
