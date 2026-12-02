package main

import (
	"fmt"
	"sort"
	"strings"
)

// Discovery connections (rules 91 and 101). Discovery keeps any number of
// vCenter, ESXi and Hyper-V host or cluster connections open, each in its
// own tab, grouped by platform on the page. The one being reviewed is the
// active connection, held in vmwareRuntime's own fields as before, so every
// tool that reads a.vmware.inventory works on what the operator has open.
// The others wait in vmwareRuntime.others with their inventory, plan,
// report paths and, for vSphere, their sign-in, so switching back needs no
// new read. Migration plans, rollback, the old-VM checks and the consoles
// find each server's sign-in and inventory wherever it waits (signInFor,
// inventoryFor), so a plan keeps copying with its own session while the
// operator reads, opens or reviews any other server.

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
	// order places the active connection's tab among the others; tabs
	// keep their places when another one is shown.
	order uint64
	// others are the connections waiting while the active one is
	// reviewed, in no particular order (connections sorts them).
	others []vmConnection
	// lastOrder hands out tab places; parked is the server shown before
	// the active one, which a failed first sign-in shows again.
	lastOrder uint64
	parked    string
}

// vmMaxConnections is how many connections Discovery keeps open at once.
const vmMaxConnections = 16

// vmConnection is one Discovery connection.
type vmConnection struct {
	server, account, password, thumbprint string
	inventory                             *vmInventory
	plan                                  *vmPlan
	outputFolder, reportPath              string
	runbookPath, planCSVPath              string
	order                                 uint64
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

// activeConn is the connection being reviewed. A connection that has no
// tab place yet gets the next one.
func (v *vmConnFields) activeConn() vmConnection {
	c := vmConnection{
		server: v.server, account: v.account, password: v.password, thumbprint: v.thumbprint,
		inventory: v.inventory, plan: v.plan,
		outputFolder: v.outputFolder, reportPath: v.reportPath, runbookPath: v.runbookPath, planCSVPath: v.planCSVPath,
	}
	if !c.empty() && v.order == 0 {
		v.lastOrder++
		v.order = v.lastOrder
	}
	c.order = v.order
	return c
}

// setActive makes c the connection being reviewed. The page reads the
// inventory again because the serial changes.
func (v *vmConnFields) setActive(c vmConnection) {
	v.server, v.account, v.password, v.thumbprint = c.server, c.account, c.password, c.thumbprint
	v.inventory, v.plan = c.inventory, c.plan
	v.outputFolder, v.reportPath, v.runbookPath, v.planCSVPath = c.outputFolder, c.reportPath, c.runbookPath, c.planCSVPath
	v.order = c.order
	if c.empty() {
		v.order = 0
	}
	v.certificate = nil
	v.inventorySerial++
}

// vmConnMatches is true when c is the connection of server and kind ("" is
// any kind). A Hyper-V host matches by its short name too (read by its
// full name once and by its short name later).
func vmConnMatches(c vmConnection, server, kind string) bool {
	server = strings.TrimSpace(server)
	if c.empty() || server == "" || (kind != "" && c.kind() != kind) {
		return false
	}
	if strings.EqualFold(vmConnServer(c), server) || strings.EqualFold(c.server, server) {
		return true
	}
	return c.kind() == vmConnKindHyperV && (hypervSameHost(vmConnServer(c), server) || hypervSameHost(c.server, server))
}

// waitingIndex is the place in v.others of server's connection, or -1.
func (v *vmConnFields) waitingIndex(server, kind string) int {
	for i := range v.others {
		if vmConnMatches(v.others[i], server, kind) {
			return i
		}
	}
	return -1
}

// isOpen is true when server (of kind, "" for any) is open, shown or not.
func (v *vmConnFields) isOpen(server, kind string) bool {
	return vmConnMatches(v.activeConn(), server, kind) || v.waitingIndex(server, kind) >= 0
}

// count is how many connections are open.
func (v *vmConnFields) count() int {
	n := len(v.others)
	if !v.activeConn().empty() {
		n++
	}
	return n
}

// roomFor says why server cannot be opened as a new tab, or "".
func (v *vmConnFields) roomFor(server, kind string) string {
	if v.isOpen(server, kind) || v.count() < vmMaxConnections {
		return ""
	}
	return fmt.Sprintf("Discovery already has %d connections open. Close a tab you no longer need, then read %s.", vmMaxConnections, vmNonEmpty(server, "the server"))
}

// parkActive moves the active connection aside, keeping its tab. A
// connection that holds nothing to come back to (a sign-in that never
// read) is dropped.
func (v *vmConnFields) parkActive() {
	active := v.activeConn()
	if !active.empty() && (active.inventory != nil || active.password != "") {
		v.others = append(v.others, active)
		v.parked = vmConnServer(active)
	}
	v.setActive(vmConnection{})
}

// bringForward makes the active slot the place for server's connection:
// its tab is shown when it is open (the active one waits), otherwise the
// active connection waits and the slot is emptied for a new one. It reports
// whether the connection is new.
func (v *vmConnFields) bringForward(server, kind string) bool {
	if vmConnMatches(v.activeConn(), server, kind) {
		return false
	}
	if i := v.waitingIndex(server, kind); i >= 0 {
		v.switchToIndex(i)
		return false
	}
	v.parkActive()
	return true
}

// keepWaiting puts c beside the active connection, replacing the waiting
// connection of the same server (whose tab place it keeps).
func (v *vmConnFields) keepWaiting(c vmConnection) {
	if i := v.waitingIndex(vmConnServer(c), c.kind()); i >= 0 {
		c.order = v.others[i].order
		v.others[i] = c
		return
	}
	v.lastOrder++
	c.order = v.lastOrder
	v.others = append(v.others, c)
}

// waiting lists the connections not being reviewed.
func (v *vmConnFields) waiting() []vmConnection { return v.others }

// all lists every open connection, the active one first.
func (v *vmConnFields) all() []vmConnection {
	list := []vmConnection{}
	if active := v.activeConn(); !active.empty() {
		list = append(list, active)
	}
	return append(list, v.others...)
}

// vsphereConnFor is server's vCenter or ESXi connection, shown or waiting.
func (v *vmConnFields) vsphereConnFor(server string) (vmConnection, bool) {
	for _, c := range v.all() {
		if vmConnMatches(c, server, vmConnKindVSphere) {
			return c, true
		}
	}
	return vmConnection{}, false
}

// vsphereSignIn is the vSphere sign-in held for server. With server "" it
// is the one shown when it is signed in, else the first one signed in.
// Migration plans, rollback and consoles use it whichever connection is
// being reviewed.
func (v *vmConnFields) vsphereSignIn(server string) (vmConnection, bool) {
	for _, c := range v.all() {
		if c.kind() == vmConnKindVSphere && c.password != "" && (server == "" || vmConnMatches(c, server, vmConnKindVSphere)) {
			return c, true
		}
	}
	return vmConnection{}, false
}

// inventoryFor is the inventory of server, active first, then waiting;
// with server "" the active one, else the first open.
func (v *vmConnFields) inventoryFor(server string) *vmInventory {
	for _, c := range v.all() {
		if c.inventory != nil && (server == "" || strings.EqualFold(c.inventory.Server, server)) {
			return c.inventory
		}
	}
	return nil
}

// inventories lists every open inventory, the active one first.
func (v *vmConnFields) inventories() []*vmInventory {
	list := []*vmInventory{}
	for _, c := range v.all() {
		if c.inventory != nil {
			list = append(list, c.inventory)
		}
	}
	return list
}

// outputFolders lists the discovery folders of every open connection.
func (v *vmConnFields) outputFolders() []string {
	list := []string{}
	for _, c := range v.all() {
		if c.outputFolder != "" {
			list = append(list, c.outputFolder)
		}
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

func (v *vmConnFields) switchToIndex(i int) {
	next := v.others[i]
	v.others = append(v.others[:i:i], v.others[i+1:]...)
	v.parkActive()
	v.setActive(next)
}

// switchTo makes the waiting connection whose server is server the active
// one, and the active one waits. It reports whether it switched.
func (v *vmConnFields) switchTo(server string) bool {
	i := v.waitingIndex(server, "")
	if i < 0 {
		return false
	}
	v.switchToIndex(i)
	return true
}

// closeWaiting closes the tab of a connection that is not shown.
func (v *vmConnFields) closeWaiting(server string) bool {
	i := v.waitingIndex(server, "")
	if i < 0 {
		return false
	}
	v.others = append(v.others[:i:i], v.others[i+1:]...)
	return true
}

// forgetActive closes the active connection's tab; the tab beside it (the
// one before it, else the one after), if any, is shown.
func (v *vmConnFields) forgetActive() {
	order, before, after := v.order, -1, -1
	for i, c := range v.others {
		if c.order < order && (before < 0 || c.order > v.others[before].order) {
			before = i
		}
		if c.order >= order && (after < 0 || c.order < v.others[after].order) {
			after = i
		}
	}
	best := before
	if best < 0 {
		best = after
	}
	if best < 0 {
		v.setActive(vmConnection{})
		return
	}
	next := v.others[best]
	v.others = append(v.others[:best:best], v.others[best+1:]...)
	v.setActive(next)
}

// restoreWaitingIfEmpty shows again the connection that was shown before a
// first sign-in when that sign-in failed (the active slot holds no
// inventory).
func (v *vmConnFields) restoreWaitingIfEmpty() bool {
	if v.inventory != nil || len(v.others) == 0 {
		return false
	}
	i := v.waitingIndex(v.parked, "")
	if i < 0 {
		return false
	}
	next := v.others[i]
	v.others = append(v.others[:i:i], v.others[i+1:]...)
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

// connections lists the open connections for the page in tab order.
func (v *vmConnFields) connections() []vmConnectionState {
	list := []vmConnectionState{}
	conns := v.all()
	sort.SliceStable(conns, func(i, j int) bool { return conns[i].order < conns[j].order })
	activeOrder := v.order
	for _, c := range conns {
		list = append(list, vmConnStateOf(c, c.order == activeOrder && !v.activeConn().empty()))
	}
	return list
}

// planFor is the migration plan (network map, waves) of server's
// inventory, active first, then waiting.
func (v *vmConnFields) planFor(server string) *vmPlan {
	for _, c := range v.all() {
		if c.inventory != nil && strings.EqualFold(c.inventory.Server, server) {
			return c.plan
		}
	}
	return nil
}

// remapFolders moves every file path of every connection at or under
// oldPath to its place under newPath.
func (v *vmConnFields) remapFolders(oldPath, newPath string) {
	fix := func(c *vmConnection) {
		c.outputFolder = outputTidyRemap(c.outputFolder, oldPath, newPath)
		c.reportPath = outputTidyRemap(c.reportPath, oldPath, newPath)
		c.runbookPath = outputTidyRemap(c.runbookPath, oldPath, newPath)
		c.planCSVPath = outputTidyRemap(c.planCSVPath, oldPath, newPath)
	}
	v.outputFolder = outputTidyRemap(v.outputFolder, oldPath, newPath)
	v.reportPath = outputTidyRemap(v.reportPath, oldPath, newPath)
	v.runbookPath = outputTidyRemap(v.runbookPath, oldPath, newPath)
	v.planCSVPath = outputTidyRemap(v.planCSVPath, oldPath, newPath)
	for i := range v.others {
		fix(&v.others[i])
	}
}
