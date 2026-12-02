package main

// Environment reports (2026-12-02, owner: "must be able to export a report of
// the new environment and hosts and servers, and not just a report of the
// connected clusters and hosts and servers as if they are going to be
// migrated"). They describe each environment open in Discovery as it runs
// now: the new Hyper-V cluster after the move as much as a vCenter before it.
// As-built adds what the move did to each VM (the plan that moved it, when,
// its fix-up and role checks, its last backup), so it serves as handover
// documentation. Everything comes from the last read of each server; nothing
// is read or changed to write them. License keys stay masked.

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// srEnvsFor is the open environments the report covers: the one chosen in
// the options (every one when none is), and for a customer only those
// labelled with it.
func srEnvsFor(in srInput) []*vmInventory {
	out := []*vmInventory{}
	for _, inv := range in.Inventories {
		if inv == nil {
			continue
		}
		if in.Options.Environment != "" && !strings.EqualFold(inv.Server, in.Options.Environment) {
			continue
		}
		cust := in.EnvCustomers[strings.ToLower(inv.Server)]
		if cust == "" {
			cust = inv.Customer
		}
		switch {
		case in.Customer == "":
		case in.Customer == asCustomerNone:
			if cust != "" {
				continue
			}
		default:
			if !strings.EqualFold(cust, in.Customer) {
				continue
			}
		}
		out = append(out, inv)
	}
	return out
}

func srEnvHyperV(inv *vmInventory) bool { return inv.ServerType == hypervServerType }

func srEnvTitle(inv *vmInventory) string {
	kind := inv.ServerType
	if kind == "" {
		kind = inv.Product
	}
	if kind == "" {
		return inv.Server
	}
	return inv.Server + " (" + kind + ")"
}

// srEnvSection is a part of one environment, grouped under the
// environment's name (its cluster or vCenter) rather than repeating the
// address it was read through in every title.
func srEnvSection(s *srScope, inv *vmInventory, part, title string) srSection {
	return srSection{ID: srAnchor("env-"+part+"-", inv.Server), Part: part, Title: title, Level: 1, Group: s.envLabel[inv]}
}

func srYesNo(on bool) string {
	if on {
		return "On"
	}
	return "Off"
}

func srPct(part, whole float64) int {
	if whole <= 0 {
		return 0
	}
	return int(part*100/whole + 0.5)
}

func srMemMB(mb int64) string { return vmFormatBytes(mb << 20) }

func srHostState(h vmHost) (string, string) {
	switch {
	case h.ReadError != "" || strings.EqualFold(h.ConnectionState, "notResponding"):
		return "Not answering", srBad
	case strings.EqualFold(h.ConnectionState, "disconnected"):
		return "Disconnected", srBad
	case h.Maintenance:
		return "Maintenance mode", srWarn
	case strings.EqualFold(h.PowerState, "poweredOff") || strings.EqualFold(h.PowerState, "standBy"):
		return "Off", srWarn
	}
	return "Up", srGood
}

func srPowerText(vm vmMachine) string {
	switch {
	case vm.Template:
		return "Template"
	case strings.EqualFold(vm.PowerState, "poweredOn"):
		return "On"
	case strings.EqualFold(vm.PowerState, "suspended"):
		return "Suspended"
	}
	return "Off"
}

func srVMOn(vm vmMachine) bool { return !vm.Template && strings.EqualFold(vm.PowerState, "poweredOn") }

// srVMAddresses lists a VM's guest addresses, with masks where known.
func srVMAddresses(vm vmMachine) string {
	seen, out := map[string]bool{}, []string{}
	add := func(a string) {
		a = strings.TrimSpace(a)
		plain := a
		if i := strings.Index(a, "/"); i > 0 {
			plain = a[:i]
		}
		if a == "" || seen[plain] || strings.HasPrefix(strings.ToLower(plain), "fe80") {
			return
		}
		seen[plain] = true
		out = append(out, ipMaskText(a))
	}
	for _, n := range vm.NICs {
		for _, a := range n.StaticAddresses {
			add(a)
		}
	}
	for _, n := range vm.NICs {
		for _, a := range n.IPAddresses {
			add(a)
		}
	}
	add(vm.IPAddress)
	return strings.Join(out, ", ")
}

func srVMOS(vm vmMachine) string {
	if vm.GuestOSRunning != "" {
		return vm.GuestOSRunning
	}
	return vm.GuestOS
}

// srMoved is what the migration did for one VM of an environment.
type srMoved struct {
	plan, vm string
	at       time.Time
	ok       bool
}

// srMovedFor finds the migration plan VM or roll back record whose new VM
// is this one (by Hyper-V ID, else by name).
func srMovedFor(s *srScope, vm vmMachine) srMoved {
	for _, pv := range s.planVMs {
		if pv.VM.CutOver.IsZero() || pv.VM.RolledBack != nil {
			continue
		}
		if (pv.VM.HyperVID != "" && strings.EqualFold(pv.VM.HyperVID, vm.ID)) || strings.EqualFold(pv.VM.Name, vm.Name) {
			return srMoved{plan: pv.Plan.Name, vm: pv.VM.Name, at: pv.VM.CutOver, ok: true}
		}
	}
	for _, r := range s.in.Rollbacks {
		if r.State == rbStateDone {
			continue
		}
		if (r.New.ID != "" && strings.EqualFold(r.New.ID, vm.ID)) || strings.EqualFold(r.New.Name, vm.Name) {
			return srMoved{plan: r.Plan, vm: r.Name, at: r.CutoverAt, ok: true}
		}
	}
	return srMoved{}
}

// srBackupFor finds the backup coverage of a VM by its new or old name.
func srBackupFor(s *srScope, names ...string) *bcRow {
	for i := range s.in.Backups {
		b := &s.in.Backups[i]
		for _, n := range names {
			if n != "" && (strings.EqualFold(b.VM.NewName, n) || strings.EqualFold(b.VM.Name, n)) {
				return b
			}
		}
	}
	return nil
}

func srCheckTone(status string) string {
	switch status {
	case "pass":
		return srGood
	case "warn":
		return srWarn
	case "fail":
		return srBad
	}
	return ""
}

func srVMRoles(s *srScope, vm vmMachine) []string {
	if lxIsLinux(vm) {
		return nil
	}
	setting := ""
	for _, pv := range s.planVMs {
		if strings.EqualFold(pv.VM.Name, vm.Name) {
			if len(pv.VM.Roles) > 0 {
				return pv.VM.Roles
			}
			setting = pv.VM.Role
		}
	}
	roles, _ := rcRolesFor(vm, setting)
	return roles
}

// srNoEnvironment is the report when no environment is open.
func srNoEnvironment(doc *srDoc, s *srScope) {
	text := "No vCenter, ESXi host or Hyper-V host or cluster is open in Discovery, so there is nothing to describe yet. Open one in Discovery, or connect one in the report's options, then write this report again."
	if s.in.Options.Environment != "" {
		text = "The environment " + s.in.Options.Environment + " is not open in Discovery now. Open it there, or choose another in the report's options, then write this report again."
	} else if len(s.in.Inventories) > 0 && s.in.Customer != "" {
		text = "No environment open in Discovery is labelled with this customer. Label one from Discovery's Customer button, or choose every customer, then write this report again."
	}
	doc.Sections = []srSection{{ID: "none", Title: "No environment", Level: 1, Blocks: []srBlock{{Kind: "note", Text: text}}}}
}

func srBuildEnvironment(doc *srDoc, s *srScope, kind string) {
	doc.Facts = doc.Facts[:len(doc.Facts)-1] // the servers and VMs count belongs to migration reports
	if len(s.envs) == 0 {
		srNoEnvironment(doc, s)
		return
	}
	names := []string{}
	hosts, vms := 0, 0
	for _, inv := range s.envs {
		names = append(names, srEnvTitle(inv))
		hosts += len(inv.Hosts)
		vms += len(inv.VMs)
	}
	doc.Facts = append(doc.Facts, [2]string{"Environments", strings.Join(names, "; ")}, [2]string{"Hosts", fmt.Sprint(hosts)}, [2]string{"VMs", fmt.Sprint(vms)})
	if len(s.envLeft) > 0 {
		left := []string{}
		for _, inv := range s.envLeft {
			left = append(left, inv.Server)
		}
		doc.Facts = append(doc.Facts, [2]string{"Also open, included above", strings.Join(left, "; ") + " (the same hosts, read another way)"})
	}
	doc.GroupNotes = map[string]string{}
	doc.GroupTiles = map[string][]srTile{}
	for _, inv := range s.envs {
		doc.GroupNotes[s.envLabel[inv]] = srEnvGroupNote(inv)
		doc.GroupTiles[s.envLabel[inv]] = srEnvTiles([]*vmInventory{inv})
	}
	if len(s.envs) == 1 {
		doc.Subtitle = srEnvTitle(s.envs[0])
		if s.who != "" {
			doc.Subtitle += " for " + s.who
		}
		doc.Facts = append(doc.Facts, [2]string{"Read at", srWhen(s.envs[0].CollectedAt)})
	}
	for _, inv := range s.envs {
		switch kind {
		case srKindAsBuilt:
			srEnvAsBuilt(doc, s, inv)
		case srKindCapacity:
			srEnvCapacity(doc, s, inv)
		case srKindHardware:
			srEnvHardware(doc, s, inv)
		case srKindStorage:
			srEnvStorage(doc, s, inv)
		case srKindNetwork:
			srEnvNetwork(doc, s, inv)
		case srKindLicensing:
			srEnvLicensing(doc, s, inv)
		}
	}
	if len(doc.Tiles) == 0 {
		doc.Tiles = srEnvTiles(s.envs)
	}
}

// --- As-built ---------------------------------------------------------------

func srEnvAsBuilt(doc *srDoc, s *srScope, inv *vmInventory) {
	hv := srEnvHyperV(inv)
	on, moved, up := 0, 0, 0
	for _, vm := range inv.VMs {
		if srVMOn(vm) {
			on++
		}
		if srMovedFor(s, vm).ok {
			moved++
		}
	}
	for _, h := range inv.Hosts {
		if _, tone := srHostState(h); tone == srGood {
			up++
		}
	}
	vmTable := srAnchor("asbuilt-vms-", inv.Server)
	hostTable := srAnchor("asbuilt-hosts-", inv.Server)
	if len(s.envs) == 1 {
		doc.Tiles = []srTile{{Value: fmt.Sprint(len(inv.Hosts)), Label: "Hosts", Detail: fmt.Sprintf("%d up", up), Table: hostTable}, {Value: fmt.Sprint(len(inv.VMs)), Label: "VMs", Detail: fmt.Sprintf("%d running", on), Table: vmTable}, {Value: fmt.Sprint(moved), Label: "Moved here", Tone: srGood, Table: vmTable, Filter: "tone:" + srGood}, {Value: fmt.Sprint(len(inv.Datastores)), Label: srWord(hv, "Datastores", "Volumes and CSVs")}}
	}
	over := srEnvSection(s, inv, "overview", "Overview")
	product := strings.TrimSpace(inv.Product + " " + inv.Build)
	pairs := [][2]string{{"Server", inv.Server}, {"Kind", inv.ServerType}}
	if product != "" {
		pairs = append(pairs, [2]string{"Product", product})
	}
	pairs = append(pairs, [2]string{"Read at", srWhen(inv.CollectedAt)})
	if inv.CollectedBy != "" {
		pairs = append(pairs, [2]string{"Read by", inv.CollectedBy})
	}
	if c := s.in.EnvCustomers[strings.ToLower(inv.Server)]; c != "" {
		pairs = append(pairs, [2]string{"Customer or site", c})
	}
	pairs = append(pairs, [2]string{"Clusters", fmt.Sprint(len(inv.Clusters))}, [2]string{"Hosts", fmt.Sprintf("%d (%d up)", len(inv.Hosts), up)}, [2]string{"VMs", fmt.Sprintf("%d (%d running, %d moved here by this application)", len(inv.VMs), on, moved)}, [2]string{srWord(hv, "Datastores", "Volumes and CSVs"), fmt.Sprint(len(inv.Datastores))}, [2]string{"Networks", fmt.Sprint(len(inv.Networks))})
	over.Blocks = []srBlock{{Kind: "kv", Pairs: pairs}}
	if chart := srVMsPerHostChart(inv); chart != nil {
		over.Blocks = append(over.Blocks, srBlock{Kind: "chart", Chart: chart})
	}
	if len(inv.Warnings) > 0 {
		over.Blocks = append(over.Blocks, srBlock{Kind: "note", Text: "The read noted: " + strings.Join(inv.Warnings, " ")})
	}
	doc.Sections = append(doc.Sections, over)

	if len(inv.Clusters) > 0 {
		sec := srEnvSection(s, inv, "clusters", "Clusters")
		t := &srTable{ID: srAnchor("asbuilt-clusters-", inv.Server), Columns: []string{"Cluster", "Hosts", "Cores", "Memory", srWord(hv, "HA", "Failover"), srWord(hv, "DRS", "Load balancing"), "Notes"}, Weights: []int{22, 8, 8, 12, 12, 14, 24}}
		for _, c := range inv.Clusters {
			notes := []string{}
			if c.EVCMode != "" {
				notes = append(notes, "EVC "+c.EVCMode)
			}
			if c.VSAN {
				notes = append(notes, "vSAN")
			}
			if c.DRSBehavior != "" {
				notes = append(notes, "DRS "+c.DRSBehavior)
			}
			t.Rows = append(t.Rows, srRow{Group: map[string]string{"cluster": c.Name}, Cells: []srCell{{Text: c.Name, Sub: c.Datacenter, Bold: true}, {Text: fmt.Sprint(c.Hosts)}, {Text: fmt.Sprint(c.CPUCores)}, {Text: vmFormatBytes(c.MemoryBytes)}, {Text: srYesNo(c.HA || hv)}, {Text: srYesNo(c.DRS)}, {Text: strings.Join(notes, ", ")}}})
		}
		sec.Blocks = []srBlock{{Kind: "table", Table: t}}
		doc.Sections = append(doc.Sections, sec)
	}

	hostSec := srEnvSection(s, inv, "hosts", "Hosts")
	hostSec.Wide = true
	ht := &srTable{ID: hostTable, Columns: []string{"Host", "Cluster", "State", "Version", "Model", "Processors", "Memory", "VMs", "Management address"}, Weights: []int{14, 11, 9, 12, 13, 12, 8, 5, 16}, Empty: "The read lists no hosts."}
	for _, h := range inv.Hosts {
		state, tone := srHostState(h)
		mgmt := ""
		if h.Details != nil {
			mgmt = ipMaskText(h.Details.ManagementIP)
		}
		if mgmt == "" && len(h.Addresses) > 0 {
			mgmt = strings.Join(h.Addresses, ", ")
		}
		ht.Rows = append(ht.Rows, srRow{Tone: "tone:" + tone, Group: map[string]string{"cluster": h.Cluster, "host": h.Name, "state": state}, Cells: []srCell{{Text: h.Name, Bold: true}, {Text: h.Cluster}, {Text: state, Tone: tone}, {Text: h.Version, Sub: h.Build}, {Text: strings.TrimSpace(h.Vendor + " " + h.Model)}, {Text: fmt.Sprintf("%d x %d cores", h.Sockets, srCoresPer(h)), Sub: h.CPUModel}, {Text: vmFormatBytes(h.MemoryBytes)}, {Text: fmt.Sprint(srHostVMs(inv, h))}, {Text: mgmt}}})
	}
	hostSec.Blocks = []srBlock{{Kind: "table", Table: ht}}
	doc.Sections = append(doc.Sections, hostSec)

	storeSec := srEnvSection(s, inv, "storage", srWord(hv, "Datastores", "Volumes and Cluster Shared Volumes"))
	storeSec.Blocks = []srBlock{{Kind: "table", Table: srDatastoreTable(srAnchor("asbuilt-ds-", inv.Server), inv)}}
	doc.Sections = append(doc.Sections, storeSec)

	netSec := srEnvSection(s, inv, "networks", srWord(hv, "Networks", "Networks and virtual switches"))
	netSec.Blocks = []srBlock{{Kind: "table", Table: srNetworkTable(srAnchor("asbuilt-net-", inv.Server), inv)}}
	doc.Sections = append(doc.Sections, netSec)

	vmSec := srEnvSection(s, inv, "vms", "VMs")
	vmSec.Wide = true
	vmSec.Lead = "Moved here names the migration plan that moved the VM and when. Last backup comes from Backups and identity when it is signed in."
	vt := &srTable{ID: vmTable, Columns: []string{"VM", "Host", "Power", "vCPU", "Memory", "Storage", "Addresses", "Operating system", "Role", "Moved here", "Last backup"}, Weights: []int{11, 9, 5, 4, 6, 8, 14, 12, 7, 13, 11}, Empty: "The read lists no VMs."}
	vms := append([]vmMachine{}, inv.VMs...)
	sort.SliceStable(vms, func(i, j int) bool { return strings.ToLower(vms[i].Name) < strings.ToLower(vms[j].Name) })
	for _, vm := range vms {
		mv := srMovedFor(s, vm)
		movedText, tone := "", ""
		if mv.ok {
			movedText, tone = srWhen(mv.at), srGood
		}
		backup, backupTone := "", ""
		if b := srBackupFor(s, vm.Name, mv.vm); b != nil {
			backup, backupTone = srWhen(b.LastSuccess), srCheckTone(b.Check.Status)
			if backup == "" {
				backup = "None yet"
			}
		}
		roles := srVMRoles(s, vm)
		mem := srMemMB(vm.MemoryMB)
		if vm.DynamicMemory {
			mem += " dynamic"
		}
		storage := vmFormatBytes(vm.UsedBytes)
		if vm.ProvisionedBytes > 0 {
			storage += " of " + vmFormatBytes(vm.ProvisionedBytes)
		}
		ds := ""
		if len(vm.Disks) > 0 {
			ds = vm.Disks[0].Datastore
		}
		net := ""
		if len(vm.NICs) > 0 {
			net = vm.NICs[0].Network
		}
		vt.Rows = append(vt.Rows, srRow{Tone: "tone:" + tone, Group: map[string]string{"host": vm.Host, "cluster": vm.Cluster, "power": srPowerText(vm), "os": srVMOS(vm), "role": srRoleNames(roles), "datastore": ds, "network": net, "plan": mv.plan, "vm": vm.Name}, When: mv.at,
			Cells: []srCell{{Text: vm.Name, Bold: true}, {Text: vm.Host}, {Text: srPowerText(vm)}, {Text: fmt.Sprint(vm.CPUs)}, {Text: mem}, {Text: storage}, {Text: srVMAddresses(vm)}, {Text: srVMOS(vm)}, {Text: srRoleNames(roles)}, {Text: movedText, Sub: mv.plan, Tone: tone}, {Text: backup, Tone: backupTone}}})
	}
	vmSec.Blocks = []srBlock{{Kind: "table", Table: vt}}
	doc.Sections = append(doc.Sections, vmSec)
}

func srWord(hyperv bool, vsphere, hypervWord string) string {
	if hyperv {
		return hypervWord
	}
	return vsphere
}

func srCoresPer(h vmHost) int {
	if h.Sockets > 0 {
		return h.Cores / h.Sockets
	}
	return h.Cores
}

// srHostVMs counts the VMs the read places on a host.
func srHostVMs(inv *vmInventory, h vmHost) int {
	n := 0
	for _, vm := range inv.VMs {
		if strings.EqualFold(vm.Host, h.Name) {
			n++
		}
	}
	if n == 0 {
		return h.VMCount
	}
	return n
}

func srVMsPerHostChart(inv *vmInventory) *srChart {
	if len(inv.Hosts) < 2 {
		return nil
	}
	c := &srChart{ID: srAnchor("vmsperhost-", inv.Server), Title: "VMs per host"}
	for _, h := range inv.Hosts {
		n := srHostVMs(inv, h)
		c.Bars = append(c.Bars, srBar{Label: h.Name, Value: float64(n), Text: fmt.Sprintf("%d VMs", n)})
	}
	return c
}

func srDatastoreTable(id string, inv *vmInventory) *srTable {
	t := &srTable{ID: id, Columns: []string{"Name", "Type", "Size", "Free", "Free %", "Shared by", "VMs"}, Weights: []int{24, 10, 11, 11, 9, 25, 10}, Empty: "The read lists no storage."}
	for _, d := range inv.Datastores {
		pct := srPct(float64(d.FreeBytes), float64(d.CapacityBytes))
		tone := srGood
		switch {
		case !d.Accessible:
			tone = srBad
		case pct < 5:
			tone = srBad
		case pct < 15:
			tone = srWarn
		}
		shared := "This host only"
		if d.Shared || len(d.Hosts) > 1 {
			shared = fmt.Sprintf("%d hosts", len(d.Hosts))
			if len(d.Hosts) == 0 {
				shared = "Shared"
			}
		}
		free := fmt.Sprintf("%d%%", pct)
		if !d.Accessible {
			free = "Not reachable"
		}
		t.Rows = append(t.Rows, srRow{Tone: "tone:" + tone, Group: map[string]string{"datastore": d.Name}, Cells: []srCell{{Text: d.Name, Bold: true}, {Text: d.Type}, {Text: vmFormatBytes(d.CapacityBytes)}, {Text: vmFormatBytes(d.FreeBytes)}, {Text: free, Tone: tone}, {Text: shared, Sub: strings.Join(d.Hosts, ", ")}, {Text: fmt.Sprint(d.VMCount)}}})
	}
	return t
}

func srNetworkTable(id string, inv *vmInventory) *srTable {
	t := &srTable{ID: id, Columns: []string{"Network", "Kind", "Switch", "VLAN", "VMs"}, Weights: []int{30, 16, 26, 14, 14}, Empty: "The read lists no networks."}
	used := srVMsPerNetwork(inv)
	for _, n := range inv.Networks {
		count := n.VMCount
		if count == 0 {
			count = used[n.Name]
		}
		vlan := n.VLAN
		if vlan == "" || vlan == "0" {
			vlan = "None (untagged)"
		}
		t.Rows = append(t.Rows, srRow{Group: map[string]string{"network": n.Name}, Cells: []srCell{{Text: n.Name, Bold: true}, {Text: n.Kind}, {Text: n.Switch}, {Text: vlan}, {Text: fmt.Sprint(count)}}})
	}
	return t
}

// srVMsPerNetwork counts the VMs with an adapter on each network, by name.
func srVMsPerNetwork(inv *vmInventory) map[string]int {
	out := map[string]int{}
	for _, vm := range inv.VMs {
		seen := map[string]bool{}
		for _, n := range vm.NICs {
			if n.Network != "" && !seen[n.Network] {
				seen[n.Network] = true
				out[n.Network]++
			}
		}
	}
	return out
}

// srNetworkChart is the VMs on each network, busiest first.
func srNetworkChart(id string, inv *vmInventory) *srChart {
	used := srVMsPerNetwork(inv)
	c := &srChart{ID: id, Title: "VMs on each network", Unit: "VMs"}
	for _, n := range inv.Networks {
		v := used[n.Name]
		if n.VMCount > v {
			v = n.VMCount
		}
		if v == 0 {
			continue
		}
		label := n.Name
		if n.VLAN != "" && n.VLAN != "0" {
			label += " (VLAN " + n.VLAN + ")"
		}
		c.Bars = append(c.Bars, srBar{Label: label, Value: float64(v), Text: fmt.Sprintf("%d VMs", v)})
	}
	sort.SliceStable(c.Bars, func(i, j int) bool { return c.Bars[i].Value > c.Bars[j].Value })
	if len(c.Bars) > 12 {
		c.Bars = c.Bars[:12]
	}
	return c
}

// --- Capacity ---------------------------------------------------------------

type srCap struct {
	name                  string
	hosts, cores, threads int
	memory, largest       int64
	vcpu, vmsOn           int
	memGiven              int64
}

func srEnvCapacity(doc *srDoc, s *srScope, inv *vmInventory) {
	groups, order := map[string]*srCap{}, []string{}
	hostCap := map[string]*srCap{}
	for _, h := range inv.Hosts {
		key := h.Cluster
		if key == "" {
			key = "Standalone hosts"
		}
		g := groups[key]
		if g == nil {
			g = &srCap{name: key}
			groups[key] = g
			order = append(order, key)
		}
		if _, tone := srHostState(h); tone == srBad {
			continue
		}
		g.hosts++
		g.cores += h.Cores
		g.threads += h.Threads
		g.memory += h.MemoryBytes
		if h.MemoryBytes > g.largest {
			g.largest = h.MemoryBytes
		}
		hostCap[strings.ToLower(h.Name)] = &srCap{name: h.Name, cores: h.Cores, threads: h.Threads, memory: h.MemoryBytes}
	}
	hostCluster := map[string]string{}
	for _, h := range inv.Hosts {
		k := h.Cluster
		if k == "" {
			k = "Standalone hosts"
		}
		hostCluster[strings.ToLower(h.Name)] = k
	}
	for _, vm := range inv.VMs {
		if !srVMOn(vm) {
			continue
		}
		if g := groups[hostCluster[strings.ToLower(vm.Host)]]; g != nil {
			g.vcpu += vm.CPUs
			g.vmsOn++
			g.memGiven += vm.MemoryMB << 20
		}
		if h := hostCap[strings.ToLower(vm.Host)]; h != nil {
			h.vcpu += vm.CPUs
			h.vmsOn++
			h.memGiven += vm.MemoryMB << 20
		}
	}
	sec := srEnvSection(s, inv, "clusters", "Clusters and hosts together")
	sec.Lead = "Running VMs only. Can lose a host says whether the running VMs' memory still fits when the largest host is down."
	ct := &srTable{ID: srAnchor("cap-groups-", inv.Server), Columns: []string{"Cluster", "Hosts", "vCPU per core", "Memory given", "Can lose a host", "Running VMs"}, Weights: []int{24, 8, 16, 22, 18, 12}}
	totalCores, totalVCPU := 0, 0
	var totalMem, totalGiven int64
	n1Bad := 0
	for _, key := range order {
		g := groups[key]
		totalCores += g.cores
		totalVCPU += g.vcpu
		totalMem += g.memory
		totalGiven += g.memGiven
		ratio := "-"
		if g.cores > 0 {
			ratio = fmt.Sprintf("%.1f : 1", float64(g.vcpu)/float64(g.cores))
		}
		memPct := srPct(float64(g.memGiven), float64(g.memory))
		memTone := srGood
		if memPct > 90 {
			memTone = srBad
		} else if memPct > 75 {
			memTone = srWarn
		}
		n1, n1Tone := "Yes", srGood
		if g.hosts < 2 {
			n1, n1Tone = "Only one host", srWarn
		} else if g.memGiven > g.memory-g.largest {
			n1, n1Tone = fmt.Sprintf("No: short by %s", vmFormatBytes(g.memGiven-(g.memory-g.largest))), srBad
			n1Bad++
		}
		ct.Rows = append(ct.Rows, srRow{Tone: "tone:" + n1Tone, Group: map[string]string{"cluster": key}, Cells: []srCell{{Text: key, Bold: true}, {Text: fmt.Sprint(g.hosts)}, {Text: ratio, Sub: fmt.Sprintf("%d vCPU on %d cores", g.vcpu, g.cores)}, {Text: fmt.Sprintf("%d%%", memPct), Sub: vmFormatBytes(g.memGiven) + " of " + vmFormatBytes(g.memory), Tone: memTone}, {Text: n1, Tone: n1Tone}, {Text: fmt.Sprint(g.vmsOn)}}})
	}
	sec.Blocks = []srBlock{{Kind: "table", Table: ct}}
	doc.Sections = append(doc.Sections, sec)

	hostSec := srEnvSection(s, inv, "hosts", "Each host")
	hostSec.Wide = true
	ht := &srTable{ID: srAnchor("cap-hosts-", inv.Server), Columns: []string{"Host", "Cluster", "Cores", "Running VMs", "vCPU per core", "Memory given", "Processor use", "Memory use"}, Weights: []int{16, 14, 8, 10, 12, 16, 12, 12}}
	memChart := &srChart{ID: srAnchor("cap-mem-", inv.Server), Title: "Memory given to running VMs, by host"}
	for _, h := range inv.Hosts {
		c := hostCap[strings.ToLower(h.Name)]
		state, tone := srHostState(h)
		if c == nil {
			ht.Rows = append(ht.Rows, srRow{Tone: "tone:" + tone, Cells: []srCell{{Text: h.Name, Bold: true}, {Text: h.Cluster}, {Text: state, Tone: tone}, {}, {}, {}, {}, {}}})
			continue
		}
		ratio := "-"
		if c.cores > 0 {
			ratio = fmt.Sprintf("%.1f : 1", float64(c.vcpu)/float64(c.cores))
		}
		pct := srPct(float64(c.memGiven), float64(c.memory))
		mtone := srGood
		if pct > 95 {
			mtone = srBad
		} else if pct > 80 {
			mtone = srWarn
		}
		cpuUse, memUse := "", ""
		if h.Details != nil && (h.Details.CPUUsagePercent > 0 || h.Details.MemUsagePercent > 0) {
			cpuUse, memUse = fmt.Sprintf("%d%%", h.Details.CPUUsagePercent), fmt.Sprintf("%d%%", h.Details.MemUsagePercent)
		}
		ht.Rows = append(ht.Rows, srRow{Tone: "tone:" + mtone, Group: map[string]string{"cluster": h.Cluster, "host": h.Name}, Cells: []srCell{{Text: h.Name, Bold: true}, {Text: h.Cluster}, {Text: fmt.Sprint(c.cores)}, {Text: fmt.Sprint(c.vmsOn)}, {Text: ratio}, {Text: fmt.Sprintf("%d%%", pct), Sub: vmFormatBytes(c.memGiven) + " of " + vmFormatBytes(c.memory), Tone: mtone}, {Text: cpuUse}, {Text: memUse}}})
		memChart.Bars = append(memChart.Bars, srBar{Label: h.Name, Value: float64(c.memGiven), Max: float64(c.memory), Text: fmt.Sprintf("%d%% of %s", pct, vmFormatBytes(c.memory)), Tone: mtone})
	}
	hostSec.Blocks = []srBlock{{Kind: "table", Table: ht}}
	if len(memChart.Bars) > 0 {
		hostSec.Blocks = append([]srBlock{{Kind: "chart", Chart: memChart}}, hostSec.Blocks...)
	}
	if h := inv.Hosts; len(h) > 0 && h[0].Details != nil && h[0].Details.CPUUsagePercent > 0 {
		hostSec.Blocks = append(hostSec.Blocks, srBlock{Kind: "note", Text: "Processor and memory use are what the hosts reported when they were read."})
	}
	doc.Sections = append(doc.Sections, hostSec)

	storeSec := srEnvSection(s, inv, "storage", "Storage")
	var capB, freeB int64
	dsChart := &srChart{ID: srAnchor("cap-ds-", inv.Server), Title: "Storage used", Unit: "GB"}
	for _, d := range inv.Datastores {
		capB += d.CapacityBytes
		freeB += d.FreeBytes
		used := d.CapacityBytes - d.FreeBytes
		pct := srPct(float64(used), float64(d.CapacityBytes))
		tone := srGood
		if pct > 95 {
			tone = srBad
		} else if pct > 85 {
			tone = srWarn
		}
		dsChart.Bars = append(dsChart.Bars, srBar{Label: d.Name, Value: float64(used), Max: float64(d.CapacityBytes), Text: fmt.Sprintf("%d%% of %s", pct, vmFormatBytes(d.CapacityBytes)), Tone: tone})
	}
	storeSec.Blocks = []srBlock{{Kind: "table", Table: srDatastoreTable(srAnchor("cap-dst-", inv.Server), inv)}}
	if len(dsChart.Bars) > 0 {
		storeSec.Blocks = append([]srBlock{{Kind: "chart", Chart: dsChart}}, storeSec.Blocks...)
	}
	doc.Sections = append(doc.Sections, storeSec)

	if len(s.envs) == 1 {
		ratio := "-"
		if totalCores > 0 {
			ratio = fmt.Sprintf("%.1f : 1", float64(totalVCPU)/float64(totalCores))
		}
		n1 := srTile{Value: "Yes", Label: "Can lose a host", Tone: srGood, Table: ct.ID}
		if n1Bad > 0 {
			n1 = srTile{Value: fmt.Sprint(n1Bad), Label: "Clusters that cannot lose a host", Tone: srBad, Table: ct.ID, Filter: "tone:" + srBad}
		}
		doc.Tiles = []srTile{{Value: ratio, Label: "vCPU per core", Table: ht.ID}, {Value: fmt.Sprintf("%d%%", srPct(float64(totalGiven), float64(totalMem))), Label: "Memory given", Detail: vmFormatBytes(totalGiven) + " of " + vmFormatBytes(totalMem), Table: ht.ID}, {Value: fmt.Sprintf("%d%%", srPct(float64(capB-freeB), float64(capB))), Label: "Storage used", Detail: vmFormatBytes(freeB) + " free"}, n1}
	}
}

// --- Hardware ---------------------------------------------------------------

func srEnvHardware(doc *srDoc, s *srScope, inv *vmInventory) {
	sec := srEnvSection(s, inv, "hosts", "Hosts")
	sec.Wide = true
	t := &srTable{ID: srAnchor("hw-hosts-", inv.Server), Columns: []string{"Host", "Model", "Serial number", "BIOS", "Processors", "Memory", "Version", "Certificate ends"}, Weights: []int{13, 15, 12, 15, 17, 7, 11, 10}}
	models := map[string]int{}
	for _, h := range inv.Hosts {
		d := h.Details
		if d == nil {
			d = &vmHostDetails{}
		}
		bios := strings.TrimSpace(d.BIOSVendor + " " + d.BIOSVersion)
		model := strings.TrimSpace(h.Vendor + " " + h.Model)
		models[model]++
		t.Rows = append(t.Rows, srRow{Group: map[string]string{"cluster": h.Cluster, "host": h.Name}, Cells: []srCell{{Text: h.Name, Bold: true, Sub: h.Cluster}, {Text: model}, {Text: d.SerialNumber, Sub: d.AssetTag}, {Text: bios, Sub: d.BIOSDate}, {Text: fmt.Sprintf("%d sockets, %d cores, %d threads", h.Sockets, h.Cores, h.Threads), Sub: h.CPUModel}, {Text: vmFormatBytes(h.MemoryBytes)}, {Text: h.Version, Sub: h.Build}, {Text: d.CertificateExpiry}}})
	}
	sec.Blocks = []srBlock{{Kind: "table", Table: t}}
	if len(models) > 1 || srBIOSDiffer(inv) {
		sec.Blocks = append(sec.Blocks, srBlock{Kind: "note", Text: "The hosts differ in model or BIOS version. Hosts of one cluster normally match, so live migration and support stay simple."})
	}
	doc.Sections = append(doc.Sections, sec)

	nicSec := srEnvSection(s, inv, "nics", "Network adapters")
	nicSec.Wide = true
	nt := &srTable{ID: srAnchor("hw-nics-", inv.Server), Columns: []string{"Host", "Adapter", "Speed", "MAC address", "Driver", "Firmware", "Switch"}, Weights: []int{14, 10, 10, 16, 16, 18, 16}, Empty: "The read lists no network adapters."}
	stSec := srEnvSection(s, inv, "adapters", "Storage adapters")
	stSec.Wide = true
	st := &srTable{ID: srAnchor("hw-hba-", inv.Server), Columns: []string{"Host", "Adapter", "Kind", "Model", "Driver", "State", "Identifier"}, Weights: []int{14, 9, 9, 20, 12, 9, 27}, Empty: "The read lists no storage adapters."}
	for _, h := range inv.Hosts {
		if h.Details == nil {
			continue
		}
		for _, n := range h.Details.PhysicalNICs {
			speed, tone := "Down", srWarn
			if n.SpeedMb > 0 {
				speed, tone = srSpeedText(n.SpeedMb), ""
			}
			nt.Rows = append(nt.Rows, srRow{Tone: "tone:" + tone, Group: map[string]string{"host": h.Name}, Cells: []srCell{{Text: h.Name, Bold: true}, {Text: n.Device, Sub: n.PCI}, {Text: speed, Tone: tone}, {Text: n.MAC}, {Text: n.Driver}, {Text: n.Firmware}, {Text: n.Switch}}})
		}
		for _, a := range h.Details.StorageAdapters {
			st.Rows = append(st.Rows, srRow{Group: map[string]string{"host": h.Name}, Cells: []srCell{{Text: h.Name, Bold: true}, {Text: a.Device, Sub: a.PCI}, {Text: a.Kind}, {Text: a.Model}, {Text: a.Driver}, {Text: a.Status}, {Text: a.Identifier}}})
		}
	}
	nicSec.Blocks = []srBlock{{Kind: "table", Table: nt}}
	stSec.Blocks = []srBlock{{Kind: "table", Table: st}}
	doc.Sections = append(doc.Sections, nicSec, stSec)
	if len(s.envs) == 1 {
		doc.Tiles = []srTile{{Value: fmt.Sprint(len(inv.Hosts)), Label: "Hosts", Table: t.ID}, {Value: fmt.Sprint(len(models)), Label: "Models"}, {Value: fmt.Sprint(len(nt.Rows)), Label: "Network adapters", Table: nt.ID}, {Value: fmt.Sprint(len(st.Rows)), Label: "Storage adapters", Table: st.ID}}
	}
}

func srBIOSDiffer(inv *vmInventory) bool {
	seen := map[string]bool{}
	for _, h := range inv.Hosts {
		if h.Details != nil && h.Details.BIOSVersion != "" {
			seen[h.Model+"|"+h.Details.BIOSVersion] = true
		}
	}
	return len(seen) > 1
}

func srSpeedText(mb int) string {
	if mb >= 1000 {
		if mb%1000 == 0 {
			return fmt.Sprintf("%d Gb/s", mb/1000)
		}
		return fmt.Sprintf("%.1f Gb/s", float64(mb)/1000)
	}
	return fmt.Sprintf("%d Mb/s", mb)
}

// --- Storage ----------------------------------------------------------------

func srEnvStorage(doc *srDoc, s *srScope, inv *vmInventory) {
	hv := srEnvHyperV(inv)
	dsSec := srEnvSection(s, inv, "storage", srWord(hv, "Datastores", "Volumes and Cluster Shared Volumes"))
	dst := srDatastoreTable(srAnchor("st-ds-", inv.Server), inv)
	chart := &srChart{ID: srAnchor("st-chart-", inv.Server), Title: "Space used"}
	var capB, freeB int64
	low := 0
	for _, d := range inv.Datastores {
		capB += d.CapacityBytes
		freeB += d.FreeBytes
		used := d.CapacityBytes - d.FreeBytes
		pct := srPct(float64(used), float64(d.CapacityBytes))
		tone := srGood
		if pct > 95 {
			tone = srBad
			low++
		} else if pct > 85 {
			tone = srWarn
			low++
		}
		chart.Bars = append(chart.Bars, srBar{Label: d.Name, Value: float64(used), Max: float64(d.CapacityBytes), Text: fmt.Sprintf("%d%% of %s", pct, vmFormatBytes(d.CapacityBytes)), Tone: tone})
	}
	dsSec.Blocks = []srBlock{{Kind: "table", Table: dst}}
	if len(chart.Bars) > 0 {
		dsSec.Blocks = append([]srBlock{{Kind: "chart", Chart: chart}}, dsSec.Blocks...)
	}
	doc.Sections = append(doc.Sections, dsSec)

	lunSec := srEnvSection(s, inv, "luns", "Disks and LUNs")
	lunSec.Wide = true
	lt := &srTable{ID: srAnchor("st-luns-", inv.Server), Columns: []string{"Host", "Disk", "Vendor and model", "Size", "Kind", "State"}, Weights: []int{14, 34, 18, 10, 12, 12}, Empty: "The read lists no disks or LUNs."}
	isSec := srEnvSection(s, inv, "iscsi", "iSCSI targets")
	it := &srTable{ID: srAnchor("st-iscsi-", inv.Server), Columns: []string{"Host", "Adapter", "Discovery addresses", "Static targets"}, Weights: []int{16, 16, 34, 34}, Empty: "No host uses iSCSI."}
	for _, h := range inv.Hosts {
		if h.Details == nil {
			continue
		}
		for _, l := range h.Details.LUNs {
			kind := "Shared"
			if l.Local {
				kind = "Local"
			}
			if l.SSD {
				kind += ", SSD"
			}
			tone := ""
			if l.State != "" && !strings.EqualFold(l.State, "ok") && !strings.EqualFold(l.State, "online") {
				tone = srWarn
			}
			lt.Rows = append(lt.Rows, srRow{Tone: "tone:" + tone, Group: map[string]string{"host": h.Name}, Cells: []srCell{{Text: h.Name, Bold: true}, {Text: srFirstNonEmpty(l.DisplayName, l.CanonicalName), Sub: l.CanonicalName}, {Text: strings.TrimSpace(l.Vendor + " " + l.Model)}, {Text: vmFormatBytes(l.CapacityBytes)}, {Text: kind}, {Text: l.State, Tone: tone}}})
		}
		for _, a := range h.Details.StorageAdapters {
			if len(a.SendTargets) == 0 && len(a.StaticTargets) == 0 {
				continue
			}
			it.Rows = append(it.Rows, srRow{Group: map[string]string{"host": h.Name}, Cells: []srCell{{Text: h.Name, Bold: true}, {Text: a.Device, Sub: a.Identifier}, {Text: strings.Join(a.SendTargets, ", ")}, {Text: strings.Join(a.StaticTargets, ", ")}}})
		}
	}
	lunSec.Blocks = []srBlock{{Kind: "table", Table: lt}}
	isSec.Blocks = []srBlock{{Kind: "table", Table: it}}
	doc.Sections = append(doc.Sections, lunSec, isSec)

	diskSec := srEnvSection(s, inv, "vmdisks", "VM disks")
	diskSec.Wide = true
	dt := &srTable{ID: srAnchor("st-vmdisks-", inv.Server), Columns: []string{"VM", "Disk", "Size", srWord(hv, "Datastore", "Volume"), "Provisioning", "File"}, Weights: []int{14, 10, 8, 14, 12, 42}, Empty: "The read lists no VM disks."}
	for _, vm := range inv.VMs {
		for _, d := range vm.Disks {
			file := d.File
			if d.LocalPath != "" {
				file = d.LocalPath
			}
			prov := d.Provisioning
			if d.RDM != "" {
				prov = "Raw device mapping (" + d.RDM + ")"
			}
			if d.Format != "" && prov == "" {
				prov = d.Format
			}
			dt.Rows = append(dt.Rows, srRow{Group: map[string]string{"vm": vm.Name, "host": vm.Host, "datastore": d.Datastore}, Cells: []srCell{{Text: vm.Name, Bold: true}, {Text: d.Label}, {Text: vmFormatBytes(d.CapacityBytes)}, {Text: d.Datastore}, {Text: prov}, {Text: file}}})
		}
	}
	diskSec.Blocks = []srBlock{{Kind: "table", Table: dt}}
	doc.Sections = append(doc.Sections, diskSec)
	if len(s.envs) == 1 {
		tone := srGood
		if low > 0 {
			tone = srWarn
		}
		doc.Tiles = []srTile{{Value: vmFormatBytes(capB), Label: "Total size", Table: dst.ID}, {Value: vmFormatBytes(freeB), Label: "Free", Detail: fmt.Sprintf("%d%%", srPct(float64(freeB), float64(capB))), Table: dst.ID}, {Value: fmt.Sprint(low), Label: "Nearly full", Tone: tone, Table: dst.ID, Filter: "tone:" + srWarn}, {Value: fmt.Sprint(len(dt.Rows)), Label: "VM disks", Table: dt.ID}}
	}
}

// --- Networks ---------------------------------------------------------------

func srEnvNetwork(doc *srDoc, s *srScope, inv *vmInventory) {
	hv := srEnvHyperV(inv)
	netSec := srEnvSection(s, inv, "networks", "Networks and VLANs")
	nt := srNetworkTable(srAnchor("nw-nets-", inv.Server), inv)
	netSec.Blocks = []srBlock{{Kind: "chart", Chart: srNetworkChart(srAnchor("nw-chart-", inv.Server), inv)}, {Kind: "table", Table: nt}}
	doc.Sections = append(doc.Sections, netSec)

	hostSec := srEnvSection(s, inv, "hostnet", "Host addresses, DNS and time")
	hostSec.Wide = true
	ht := &srTable{ID: srAnchor("nw-hosts-", inv.Server), Columns: []string{"Host", "Management address", "Gateway", "DNS servers", "Domain", "Time servers"}, Weights: []int{14, 22, 14, 20, 14, 16}}
	swSec := srEnvSection(s, inv, "switches", srWord(hv, "Host switches", "Virtual switches"))
	swSec.Wide = true
	st := &srTable{ID: srAnchor("nw-switches-", inv.Server), Columns: []string{"Host", "Switch", "Kind", "MTU", "Uplinks", srWord(hv, "Port groups", "Networks")}, Weights: []int{14, 16, 10, 7, 20, 33}, Empty: "The read lists no host switches."}
	vkSec := srEnvSection(s, inv, "hostadapters", srWord(hv, "VMkernel adapters", "Host adapters"))
	vkSec.Wide = true
	vt := &srTable{ID: srAnchor("nw-vmk-", inv.Server), Columns: []string{"Host", "Adapter", srWord(hv, "Port group", "Switch"), "Address", "VLAN", "MTU", "Used for"}, Weights: []int{13, 9, 16, 26, 8, 7, 21}, Empty: "The read lists no host adapters."}
	for _, h := range inv.Hosts {
		d := h.Details
		if d == nil {
			ht.Rows = append(ht.Rows, srRow{Cells: []srCell{{Text: h.Name, Bold: true}, {Text: strings.Join(h.Addresses, ", ")}, {}, {}, {}, {}}})
			continue
		}
		ntp := strings.Join(d.NTPServers, ", ")
		tone := ""
		if len(d.NTPServers) > 0 && !d.NTPRunning && !hv {
			ntp += " (not running)"
			tone = srWarn
		}
		ht.Rows = append(ht.Rows, srRow{Tone: "tone:" + tone, Group: map[string]string{"host": h.Name, "cluster": h.Cluster}, Cells: []srCell{{Text: h.Name, Bold: true}, {Text: ipMaskText(d.ManagementIP)}, {Text: d.DefaultGateway}, {Text: strings.Join(d.DNSServers, ", ")}, {Text: d.Domain}, {Text: ntp, Tone: tone}}})
		for _, sw := range d.Switches {
			st.Rows = append(st.Rows, srRow{Group: map[string]string{"host": h.Name}, Cells: []srCell{{Text: h.Name, Bold: true}, {Text: sw.Name}, {Text: sw.Kind}, {Text: srIntText(sw.MTU)}, {Text: strings.Join(sw.Uplinks, ", ")}, {Text: strings.Join(sw.Portgroups, ", ")}}})
		}
		for _, k := range d.VMkernel {
			addr := k.IP
			if k.Mask != "" && k.IP != "" {
				addr = k.IP + " / " + k.Mask
			}
			if k.DHCP {
				addr += " (DHCP)"
			}
			vlan := k.VLAN
			if vlan == "" || vlan == "0" {
				vlan = "None"
			}
			vt.Rows = append(vt.Rows, srRow{Group: map[string]string{"host": h.Name, "network": k.Portgroup}, Cells: []srCell{{Text: h.Name, Bold: true}, {Text: k.Device, Sub: k.MAC}, {Text: k.Portgroup}, {Text: addr}, {Text: vlan}, {Text: srIntText(k.MTU)}, {Text: strings.Join(k.Services, ", ")}}})
		}
	}
	hostSec.Blocks = []srBlock{{Kind: "table", Table: ht}}
	swSec.Blocks = []srBlock{{Kind: "table", Table: st}}
	vkSec.Blocks = []srBlock{{Kind: "table", Table: vt}}
	doc.Sections = append(doc.Sections, hostSec, swSec, vkSec)

	vmSec := srEnvSection(s, inv, "vmnics", "VM network adapters")
	vmSec.Wide = true
	at := &srTable{ID: srAnchor("nw-vmnics-", inv.Server), Columns: []string{"VM", "Adapter", "Network", "MAC address", "Connected", "Addresses", "Gateway and DNS"}, Weights: []int{13, 10, 14, 13, 9, 23, 18}, Empty: "The read lists no VM network adapters."}
	disconnected := 0
	for _, vm := range inv.VMs {
		for _, n := range vm.NICs {
			conn, tone := "Yes", ""
			if !n.Connected {
				conn, tone = "No", srWarn
				disconnected++
			}
			addrs := n.StaticAddresses
			if len(addrs) == 0 {
				addrs = n.IPAddresses
			}
			kind := ""
			if n.DHCP {
				kind = "DHCP"
			} else if n.Static || len(n.StaticAddresses) > 0 {
				kind = "Static"
			}
			gw := strings.Join(n.Gateways, ", ")
			if len(n.DNSServers) > 0 {
				gw = strings.TrimSpace(gw + " DNS " + strings.Join(n.DNSServers, ", "))
			}
			mac := n.MAC
			if n.ManualMAC {
				mac += " (set by hand)"
			}
			at.Rows = append(at.Rows, srRow{Tone: "tone:" + tone, Group: map[string]string{"vm": vm.Name, "host": vm.Host, "network": n.Network}, Cells: []srCell{{Text: vm.Name, Bold: true}, {Text: n.Label, Sub: n.AdapterType}, {Text: n.Network}, {Text: mac}, {Text: conn, Tone: tone}, {Text: strings.Join(ipMaskList(addrs), ", "), Sub: kind}, {Text: gw}}})
		}
	}
	vmSec.Blocks = []srBlock{{Kind: "table", Table: at}}
	doc.Sections = append(doc.Sections, vmSec)
	if len(s.envs) == 1 {
		vlans := map[string]bool{}
		for _, n := range inv.Networks {
			if n.VLAN != "" && n.VLAN != "0" {
				vlans[n.VLAN] = true
			}
		}
		tone := ""
		if disconnected > 0 {
			tone = srWarn
		}
		doc.Tiles = []srTile{{Value: fmt.Sprint(len(inv.Networks)), Label: "Networks", Table: nt.ID}, {Value: fmt.Sprint(len(vlans)), Label: "VLANs"}, {Value: fmt.Sprint(len(at.Rows)), Label: "VM adapters", Table: at.ID}, {Value: fmt.Sprint(disconnected), Label: "Not connected", Tone: tone, Table: at.ID, Filter: "tone:" + srWarn}}
	}
}

func srIntText(n int) string {
	if n <= 0 {
		return ""
	}
	return fmt.Sprint(n)
}

// --- Licensing --------------------------------------------------------------

func srEnvLicensing(doc *srDoc, s *srScope, inv *vmInventory) {
	sec := srEnvSection(s, inv, "licenses", "Licenses")
	sec.Wide = true
	t := &srTable{ID: srAnchor("lic-", inv.Server), Columns: []string{"License", "Edition", "Key", "Used", "Ends", "Assigned to"}, Weights: []int{20, 16, 20, 12, 12, 20}, Empty: "This environment reports no licenses."}
	if srEnvHyperV(inv) {
		t.Empty = "Hyper-V reports no licenses: Windows Server licensing is per host and is read inside Windows, not by this read."
	}
	chart := &srChart{ID: srAnchor("lic-chart-", inv.Server), Title: "Licenses used"}
	soon, over := 0, 0
	for _, l := range inv.Licenses {
		used := ""
		tone := srGood
		if l.Total > 0 {
			used = fmt.Sprintf("%d of %d %s", l.Used, l.Total, l.Unit)
			if l.Used > l.Total {
				tone = srBad
				over++
			}
			chart.Bars = append(chart.Bars, srBar{Label: l.Name, Value: float64(l.Used), Max: float64(l.Total), Text: used, Tone: tone})
		} else if l.Used > 0 {
			used = fmt.Sprintf("%d %s", l.Used, l.Unit)
		}
		ends, endTone := l.Expires, ""
		if ends == "" {
			ends = "Does not end"
		} else if t2, err := time.ParseInLocation("2006-01-02", l.Expires, time.Local); err == nil {
			switch {
			case t2.Before(s.in.Now):
				ends, endTone = "Ended "+ends, srBad
			case t2.Before(s.in.Now.AddDate(0, 0, 60)):
				endTone = srWarn
				soon++
			}
		}
		if endTone == srBad {
			tone = srBad
		} else if endTone == srWarn && tone == srGood {
			tone = srWarn
		}
		t.Rows = append(t.Rows, srRow{Tone: "tone:" + tone, Cells: []srCell{{Text: l.Name, Bold: true, Sub: l.Product}, {Text: l.Edition, Sub: l.Version}, {Text: vmMaskLicenseKey(l.Key)}, {Text: used, Tone: tone}, {Text: ends, Tone: endTone}, {Text: strings.Join(l.AssignedTo, ", ")}}})
	}
	sec.Blocks = []srBlock{{Kind: "table", Table: t}}
	if len(chart.Bars) > 0 {
		sec.Blocks = append([]srBlock{{Kind: "chart", Chart: chart}}, sec.Blocks...)
	}
	doc.Sections = append(doc.Sections, sec)

	hostSec := srEnvSection(s, inv, "hostlicenses", "Each host's license")
	ht := &srTable{ID: srAnchor("lic-hosts-", inv.Server), Columns: []string{"Host", "Version", "License"}, Weights: []int{30, 30, 40}}
	for _, h := range inv.Hosts {
		lic := ""
		if h.License != nil {
			lic = strings.TrimSpace(h.License.Name + " " + vmMaskLicenseKey(h.License.Key))
		}
		ht.Rows = append(ht.Rows, srRow{Group: map[string]string{"host": h.Name, "cluster": h.Cluster}, Cells: []srCell{{Text: h.Name, Bold: true}, {Text: h.Version, Sub: h.Build}, {Text: lic}}})
	}
	hostSec.Blocks = []srBlock{{Kind: "table", Table: ht}}
	doc.Sections = append(doc.Sections, hostSec)
	if len(s.envs) == 1 {
		doc.Tiles = []srTile{{Value: fmt.Sprint(len(inv.Licenses)), Label: "Licenses", Table: t.ID}, {Value: fmt.Sprint(soon), Label: "End within 60 days", Tone: srWarn, Table: t.ID, Filter: "tone:" + srWarn}, {Value: fmt.Sprint(over), Label: "Over their limit", Tone: srBad, Table: t.ID, Filter: "tone:" + srBad}}
	}
}
