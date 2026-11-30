package main

// ESXi network layouts kept in a Build Hyper-V hosts plan. An ESXi host that
// is rebuilt with Windows is first removed from vCenter, and from then on
// no inventory read knows which of its ports carried management and VMs,
// vMotion or iSCSI, or which addresses it had. So every time a plan meets a
// host in an open inventory (drafting, saving, Save this host's layout now,
// or an earlier inventory in a discovery folder's History when a read node
// matches none) the host's layout is copied into the plan: each physical
// adapter's MAC, speed and link and the switch and port groups it is an
// uplink of, each VMkernel port's port group, address and VLAN, and the
// software iSCSI adapter with the VMkernel ports bound to it. After the
// rebuild the read node is matched to its layout by MAC address (or by the
// management address it kept), and the page fills its switch ports, iSCSI
// adapters and live migration adapter from it.
//
// vSphere does not list iSCSI port bindings among the properties discovery
// reads, so a VMkernel port counts as bound to iSCSI when it is neither
// management nor vMotion and either its subnet holds one of the host's
// iSCSI portals or its port group is named for iSCSI. The layout says so
// (ISCSIInferred).
//
// Layouts only describe; nothing here changes ESXi or the nodes. They are
// left out of hvBuildRevision, so refreshing one never invalidates a
// preview.

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
)

// hvBuildMaxLayouts caps the layouts one plan keeps.
const hvBuildMaxLayouts = 64

// hvBuildLayoutNIC is one physical adapter (vmnic) of an ESXi host.
type hvBuildLayoutNIC struct {
	Device  string `json:"device"`
	MAC     string `json:"mac"`
	SpeedMb int    `json:"speedMb"`
	// Link is false when ESXi reported no link speed (cable or switch port
	// down).
	Link bool `json:"link"`
	// Switch is the standard or distributed switch the adapter is an uplink
	// of, and Portgroups that switch's port groups.
	Switch     string   `json:"switch,omitempty"`
	Portgroups []string `json:"portgroups,omitempty"`
	// Roles are what the switch carries: management, vm, vmotion, iscsi,
	// storage (another VMkernel port), or none for an adapter in no switch.
	Roles []string `json:"roles,omitempty"`
}

// hvBuildLayoutVMK is one VMkernel port of an ESXi host.
type hvBuildLayoutVMK struct {
	Device    string `json:"device"`
	Portgroup string `json:"portgroup"`
	Switch    string `json:"switch,omitempty"`
	// IP is the address with its prefix length (10.10.100.12/24); empty for
	// DHCP or an address that could not be read.
	IP   string `json:"ip,omitempty"`
	VLAN string `json:"vlan,omitempty"`
	// Role is management, vmotion, iscsi or storage.
	Role string `json:"role"`
	DHCP bool   `json:"dhcp,omitempty"`
}

// hvBuildESXiLayout is the network layout of one ESXi host as vCenter or
// ESXi reported it.
type hvBuildESXiLayout struct {
	Host         string             `json:"host"`
	Server       string             `json:"server,omitempty"`
	Cluster      string             `json:"cluster,omitempty"`
	ManagementIP string             `json:"managementIp,omitempty"`
	Gateway      string             `json:"gateway,omitempty"`
	NICs         []hvBuildLayoutNIC `json:"nics"`
	VMkernel     []hvBuildLayoutVMK `json:"vmkernel"`
	// ISCSIAdapter is the software (or dependent) iSCSI adapter, such as
	// vmhba64, and ISCSIPortals the portals it was configured with.
	ISCSIAdapter  string   `json:"iscsiAdapter,omitempty"`
	ISCSIPortals  []string `json:"iscsiPortals,omitempty"`
	ISCSIInferred bool     `json:"iscsiInferred,omitempty"`
	// DNSServers and SearchDomains are the host's DNS settings, so a hands-off
	// first boot (hvbuild_firstboot.go) gives the rebuilt server the same.
	DNSServers    []string `json:"dnsServers,omitempty"`
	SearchDomains []string `json:"searchDomains,omitempty"`
	// SavedAt is when vCenter reported this layout (the inventory's read
	// time); From is "inventory", or "history" for an earlier inventory
	// found in a discovery folder's History.
	SavedAt time.Time `json:"savedAt"`
	From    string    `json:"from,omitempty"`
}

// hvBuildLayoutFromHost copies one host's network layout. It reports false
// when the inventory has no physical adapters for the host (a host that was
// not read with full discovery, or one vCenter no longer reaches).
func hvBuildLayoutFromHost(host vmHost, server string, at time.Time) (hvBuildESXiLayout, bool) {
	details := host.Details
	if details == nil || len(details.PhysicalNICs) == 0 {
		return hvBuildESXiLayout{}, false
	}
	layout := hvBuildESXiLayout{Host: host.Name, Server: server, Cluster: host.Cluster, ManagementIP: details.ManagementIP, Gateway: details.DefaultGateway, NICs: []hvBuildLayoutNIC{}, VMkernel: []hvBuildLayoutVMK{}, SavedAt: at, From: "inventory"}
	for _, dns := range details.DNSServers {
		if ip := net.ParseIP(strings.TrimSpace(dns)).To4(); ip != nil {
			layout.DNSServers = hvBuildAddUnique(layout.DNSServers, ip.String())
		}
	}
	for _, domain := range details.SearchDomains {
		layout.SearchDomains = hvBuildAddUnique(layout.SearchDomains, strings.TrimSpace(domain))
	}
	// Portals and the iSCSI adapter.
	portals := []string{}
	for _, adapter := range details.StorageAdapters {
		if !strings.Contains(strings.ToLower(adapter.Kind), "iscsi") {
			continue
		}
		if layout.ISCSIAdapter == "" || strings.Contains(strings.ToLower(adapter.Model), "software") {
			layout.ISCSIAdapter = strings.TrimSpace(adapter.Device + " " + hvBuildParen(adapter.Model))
		}
		for _, target := range adapter.SendTargets {
			portals = hvBuildAddUnique(portals, target)
		}
		for _, target := range adapter.StaticTargets {
			if at := strings.LastIndex(target, "@"); at >= 0 {
				portals = hvBuildAddUnique(portals, target[at+1:])
			}
		}
	}
	layout.ISCSIPortals = portals
	portalIPs := []net.IP{}
	for _, portal := range portals {
		host, _ := hvBuildSplitPortal(portal)
		if ip := net.ParseIP(host).To4(); ip != nil {
			portalIPs = append(portalIPs, ip)
		}
	}
	switchOf := func(portgroup string) string {
		for _, sw := range details.Switches {
			if hvBuildContains(sw.Portgroups, portgroup) {
				return sw.Name
			}
		}
		return ""
	}
	roles := map[string][]string{}
	vmkPortgroups := map[string]bool{}
	for _, vmk := range details.VMkernel {
		item := hvBuildLayoutVMK{Device: vmk.Device, Portgroup: vmk.Portgroup, Switch: switchOf(vmk.Portgroup), VLAN: hvBuildVLAN(vmk.VLAN), DHCP: vmk.DHCP}
		if ip := net.ParseIP(strings.TrimSpace(vmk.IP)).To4(); ip != nil {
			if bits := hvBuildMaskBits(vmk.Mask); bits > 0 && bits < 32 {
				item.IP = ip.String() + "/" + strconv.Itoa(bits)
			}
		}
		switch {
		case vmContains(vmk.Services, "management"):
			item.Role = "management"
		case vmContains(vmk.Services, "vmotion"):
			item.Role = "vmotion"
		case hvBuildInPortalSubnet(item.IP, portalIPs) || strings.Contains(strings.ToLower(vmk.Portgroup), "iscsi"):
			item.Role = "iscsi"
			layout.ISCSIInferred = true
		default:
			item.Role = "storage"
		}
		layout.VMkernel = append(layout.VMkernel, item)
		vmkPortgroups[strings.ToLower(vmk.Portgroup)] = true
		if item.Switch != "" {
			roles[strings.ToLower(item.Switch)] = hvBuildAddUnique(roles[strings.ToLower(item.Switch)], item.Role)
		}
	}
	for _, sw := range details.Switches {
		for _, portgroup := range sw.Portgroups {
			if !vmkPortgroups[strings.ToLower(portgroup)] {
				roles[strings.ToLower(sw.Name)] = hvBuildAddUnique(roles[strings.ToLower(sw.Name)], "vm")
			}
		}
	}
	for _, nic := range details.PhysicalNICs {
		item := hvBuildLayoutNIC{Device: nic.Device, SpeedMb: nic.SpeedMb, Link: nic.SpeedMb > 0, Switch: nic.Switch}
		if hvBuildMACPattern.MatchString(nic.MAC) {
			item.MAC = hvBuildNormalMAC(nic.MAC)
		}
		if nic.Switch != "" {
			for _, sw := range details.Switches {
				if strings.EqualFold(sw.Name, nic.Switch) {
					item.Portgroups = append([]string{}, sw.Portgroups...)
				}
			}
			item.Roles = append([]string{}, roles[strings.ToLower(nic.Switch)]...)
		}
		if len(item.Roles) == 0 {
			item.Roles = []string{"none"}
		}
		layout.NICs = append(layout.NICs, item)
	}
	sort.Slice(layout.NICs, func(i, j int) bool { return hvBuildDeviceLess(layout.NICs[i].Device, layout.NICs[j].Device) })
	return layout, true
}

func hvBuildParen(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	return "(" + text + ")"
}

// hvBuildDeviceLess orders vmnic2 before vmnic10.
func hvBuildDeviceLess(a, b string) bool {
	trim := func(s string) (string, int) {
		end := len(s)
		for end > 0 && s[end-1] >= '0' && s[end-1] <= '9' {
			end--
		}
		number, err := strconv.Atoi(s[end:])
		if err != nil {
			number = -1
		}
		return strings.ToLower(s[:end]), number
	}
	pa, na := trim(a)
	pb, nb := trim(b)
	if pa != pb {
		return pa < pb
	}
	return na < nb
}

func hvBuildInPortalSubnet(cidr string, portals []net.IP) bool {
	_, network, err := net.ParseCIDR(cidr)
	if err != nil {
		return false
	}
	for _, ip := range portals {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

// hvBuildLayoutsFromInventory copies the layouts of the inventory's hosts in
// cluster (every host when cluster is empty).
func hvBuildLayoutsFromInventory(inventory *vmInventory, cluster string) []hvBuildESXiLayout {
	layouts := []hvBuildESXiLayout{}
	if inventory == nil || strings.EqualFold(inventory.ServerType, hypervServerType) {
		return layouts
	}
	for _, host := range hvBuildSourceHosts(inventory, cluster) {
		if layout, ok := hvBuildLayoutFromHost(host, inventory.Server, inventory.CollectedAt); ok {
			layouts = append(layouts, layout)
		}
	}
	return layouts
}

// hvBuildSameLayout compares two layouts without their save time and origin.
func hvBuildSameLayout(a, b hvBuildESXiLayout) bool {
	a.SavedAt, b.SavedAt, a.From, b.From = time.Time{}, time.Time{}, "", ""
	return reflect.DeepEqual(a, b)
}

// hvBuildMergeLayouts puts fresh layouts into a plan's list: a host's layout
// is replaced only when it changed, and is never replaced by an older one.
// It reports whether anything changed.
func hvBuildMergeLayouts(existing, fresh []hvBuildESXiLayout) ([]hvBuildESXiLayout, bool) {
	result := append([]hvBuildESXiLayout{}, existing...)
	changed := false
	for _, layout := range fresh {
		found := -1
		for index := range result {
			if strings.EqualFold(result[index].Host, layout.Host) {
				found = index
			}
		}
		switch {
		case found < 0:
			if len(result) >= hvBuildMaxLayouts {
				continue
			}
			result = append(result, layout)
			changed = true
		case hvBuildSameLayout(result[found], layout):
		case !layout.SavedAt.IsZero() && layout.SavedAt.Before(result[found].SavedAt):
		default:
			result[found] = layout
			changed = true
		}
	}
	sort.Slice(result, func(i, j int) bool { return strings.ToLower(result[i].Host) < strings.ToLower(result[j].Host) })
	return result, changed
}

// hvBuildCleanLayouts keeps a saved plan's layouts within bounds.
func hvBuildCleanLayouts(layouts []hvBuildESXiLayout) []hvBuildESXiLayout {
	clean := []hvBuildESXiLayout{}
	seen := map[string]bool{}
	for _, layout := range layouts {
		layout.Host = strings.TrimSpace(layout.Host)
		key := strings.ToLower(layout.Host)
		if layout.Host == "" || len(layout.Host) > 253 || seen[key] || len(clean) >= hvBuildMaxLayouts || len(layout.NICs) > 64 || len(layout.VMkernel) > 64 {
			continue
		}
		seen[key] = true
		if layout.NICs == nil {
			layout.NICs = []hvBuildLayoutNIC{}
		}
		if layout.VMkernel == nil {
			layout.VMkernel = []hvBuildLayoutVMK{}
		}
		clean = append(clean, layout)
	}
	return clean
}

// hvBuildLayoutFor is the saved layout of an ESXi host, or nil.
func hvBuildLayoutFor(plan hvBuildPlan, host string) *hvBuildESXiLayout {
	if strings.TrimSpace(host) == "" {
		return nil
	}
	for index := range plan.Layouts {
		if strings.EqualFold(plan.Layouts[index].Host, host) {
			return &plan.Layouts[index]
		}
	}
	return nil
}

// hvBuildReadIdentity is what a node read says about the server: its
// computer name, its physical MAC addresses and its IPv4 addresses.
type hvBuildReadIdentity struct {
	Computer string
	MACs     []string
	IPs      []string
}

// hvBuildLayoutMatch is a layout a read node matches, and why.
type hvBuildLayoutMatch struct {
	Host string `json:"host"`
	Why  string `json:"why"`
}

// hvBuildMatchLayouts lists the layouts whose ESXi host the read server was
// rebuilt from: the same physical MAC address, or (when no MAC matches any
// layout) the management address the host had under ESXi.
func hvBuildMatchLayouts(layouts []hvBuildESXiLayout, read hvBuildReadIdentity) []hvBuildLayoutMatch {
	macs := map[string]bool{}
	for _, mac := range read.MACs {
		if key := hvBuildMACKey(mac); key != "" {
			macs[key] = true
		}
	}
	matches := []hvBuildLayoutMatch{}
	for _, layout := range layouts {
		same := []string{}
		for _, nic := range layout.NICs {
			if key := hvBuildMACKey(nic.MAC); key != "" && macs[key] {
				same = append(same, nic.Device)
			}
		}
		if len(same) > 0 {
			matches = append(matches, hvBuildLayoutMatch{Host: layout.Host, Why: "same network adapters (" + strings.Join(same, ", ") + ")"})
		}
	}
	if len(matches) > 0 {
		return matches
	}
	for _, layout := range layouts {
		ip := strings.SplitN(layout.ManagementIP, "/", 2)[0]
		if ip == "" {
			continue
		}
		for _, address := range read.IPs {
			if strings.SplitN(address, "/", 2)[0] == ip {
				matches = append(matches, hvBuildLayoutMatch{Host: layout.Host, Why: "management address " + ip})
				break
			}
		}
	}
	return matches
}

// hvBuildAttachReads links read nodes to the ESXi hosts they were rebuilt
// from and records their Windows computer names. reads is keyed by node
// name. A node that matches exactly one layout and replaces no other host
// gets that host; a waiting placeholder node for the same host (Still ESXi)
// is folded into it, keeping the placeholder's ESXi details. A node that
// matches several layouts is left for the operator to choose (returned in
// ambiguous). It returns notes for the plan's status line.
func hvBuildAttachReads(plan *hvBuildPlan, reads map[string]hvBuildReadIdentity) (notes []string, ambiguous map[string][]hvBuildLayoutMatch) {
	ambiguous = map[string][]hvBuildLayoutMatch{}
	for index := 0; index < len(plan.Nodes); index++ {
		node := &plan.Nodes[index]
		if node.Later || node.Name == "" {
			continue
		}
		read, ok := reads[node.Name]
		if !ok {
			continue
		}
		if read.Computer != "" && hvBuildNameKey(read.Computer) != hvBuildNameKey(node.Name) {
			node.Computer = read.Computer
		} else {
			node.Computer = ""
		}
		if plan.NoVMware {
			continue
		}
		matches := hvBuildMatchLayouts(plan.Layouts, read)
		if len(matches) == 0 {
			continue
		}
		if node.ESXi != "" {
			if hvBuildLayoutFor(*plan, node.ESXi) != nil {
				for _, match := range matches {
					if strings.EqualFold(match.Host, node.ESXi) {
						matches = []hvBuildLayoutMatch{match}
					}
				}
			}
			if len(matches) == 1 && strings.EqualFold(matches[0].Host, node.ESXi) {
				continue
			}
			if hvBuildLayoutFor(*plan, node.ESXi) != nil {
				// The operator (or the draft) said which host this is;
				// a different match is only mentioned.
				names := []string{}
				for _, match := range matches {
					names = append(names, match.Host)
				}
				notes = append(notes, hvBuildNodeLabel(*node, index)+" is set to replace "+node.ESXi+", but its network adapters match "+strings.Join(names, ", ")+". Check which ESXi host it was.")
				continue
			}
		}
		if len(matches) > 1 {
			ambiguous[node.Name] = matches
			continue
		}
		host := matches[0].Host
		taken := false
		for other := range plan.Nodes {
			if other != index && !plan.Nodes[other].Later && strings.EqualFold(plan.Nodes[other].ESXi, host) && plan.Nodes[other].Name != "" {
				taken = true
			}
		}
		if taken {
			notes = append(notes, hvBuildNodeLabel(*node, index)+" matches "+host+" ("+matches[0].Why+"), which another node already replaces. Check which ESXi host it was.")
			continue
		}
		node.ESXi = host
		notes = append(notes, hvBuildNodeLabel(*node, index)+" was "+host+" under ESXi ("+matches[0].Why+"): its saved ESXi layout fills in its ports and addresses.")
		index = hvBuildFoldInto(plan, index)
	}
	return notes, ambiguous
}

// hvBuildFoldInto folds every waiting placeholder for the ESXi host the
// node at index replaces into that node (its former management, vMotion and
// iSCSI addresses and ESXi adapters), so a rebuilt host added with Add node
// and matched to its host is one node. It returns the node's new index.
func hvBuildFoldInto(plan *hvBuildPlan, index int) int {
	host := plan.Nodes[index].ESXi
	if host == "" || plan.Nodes[index].Later {
		return index
	}
	for other := 0; other < len(plan.Nodes); other++ {
		placeholder := plan.Nodes[other]
		if other == index || !placeholder.Later || !strings.EqualFold(placeholder.ESXi, host) {
			continue
		}
		node := &plan.Nodes[index]
		if node.ManagementIP == "" {
			node.ManagementIP = placeholder.ManagementIP
		}
		if len(node.SourceNICs) == 0 && len(placeholder.SourceNICs) > 0 {
			node.SourceNICs = placeholder.SourceNICs
		}
		if len(node.SourceISCSI) == 0 {
			node.SourceISCSI = placeholder.SourceISCSI
		}
		for name, ip := range placeholder.HostIPs {
			if node.HostIPs == nil {
				node.HostIPs = map[string]string{}
			}
			if node.HostIPs[name] == "" {
				node.HostIPs[name] = ip
			}
		}
		plan.Nodes = append(plan.Nodes[:other], plan.Nodes[other+1:]...)
		if other < index {
			index--
		}
		other--
	}
	return index
}

// hvBuildFoldPlaceholders folds placeholders for every ready node that names
// its ESXi host (the operator chose it in Replaces).
func hvBuildFoldPlaceholders(plan *hvBuildPlan) {
	for index := 0; index < len(plan.Nodes); index++ {
		index = hvBuildFoldInto(plan, index)
	}
}

// hvBuildLayoutsFromHistory looks through discovery folders (each folder's
// current inventory and its History) for ESXi hosts a read server matches,
// newest inventory first, and returns their layouts marked "history". It
// is how a host removed from vCenter before any plan saw it is still found.
func hvBuildLayoutsFromHistory(folders []string, reads []hvBuildReadIdentity, skip []hvBuildESXiLayout) []hvBuildESXiLayout {
	type candidate struct {
		path string
		at   time.Time
	}
	files := []candidate{}
	seenFile := map[string]bool{}
	for _, folder := range folders {
		if strings.TrimSpace(folder) == "" {
			continue
		}
		paths := []string{filepath.Join(folder, vmInventoryFile)}
		if entries, err := os.ReadDir(filepath.Join(folder, "History")); err == nil {
			for _, entry := range entries {
				if !entry.IsDir() && strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
					paths = append(paths, filepath.Join(folder, "History", entry.Name()))
				}
			}
		}
		for _, path := range paths {
			info, err := os.Stat(path)
			if err != nil || seenFile[strings.ToLower(path)] || info.Size() > 256<<20 {
				continue
			}
			seenFile[strings.ToLower(path)] = true
			files = append(files, candidate{path: path, at: info.ModTime()})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].at.After(files[j].at) })
	found := []hvBuildESXiLayout{}
	known := func(host string) bool {
		for _, layout := range append(append([]hvBuildESXiLayout{}, skip...), found...) {
			if strings.EqualFold(layout.Host, host) {
				return true
			}
		}
		return false
	}
	for _, file := range files {
		if len(found) >= len(reads) {
			break
		}
		data, err := os.ReadFile(file.path)
		if err != nil {
			continue
		}
		var inventory vmInventory
		if json.Unmarshal(data, &inventory) != nil || strings.EqualFold(inventory.ServerType, hypervServerType) {
			continue
		}
		layouts := hvBuildLayoutsFromInventory(&inventory, "")
		for _, read := range reads {
			for _, match := range hvBuildMatchLayouts(layouts, read) {
				if known(match.Host) || !strings.HasPrefix(match.Why, "same network adapters") {
					continue
				}
				for _, layout := range layouts {
					if strings.EqualFold(layout.Host, match.Host) {
						layout.From = "history"
						found = append(found, layout)
					}
				}
			}
		}
	}
	return found
}

// hvBuildSourceHost is an ESXi host a rebuilt node can replace: in the open
// inventory, or only in the plan's saved layouts once removed from vCenter.
type hvBuildSourceHost struct {
	Name         string    `json:"name"`
	ManagementIP string    `json:"managementIp,omitempty"`
	InVCenter    bool      `json:"inVCenter"`
	LayoutSaved  bool      `json:"layoutSaved"`
	SavedAt      time.Time `json:"savedAt,omitempty"`
}

// hvBuildReplaceableHosts lists the ESXi hosts of the plan's VMware cluster
// that are in the open inventory and every host with a saved layout, so a
// host removed from vCenter can still be picked as the one a rebuilt node
// replaces.
func hvBuildReplaceableHosts(plan hvBuildPlan, inventory *vmInventory) []hvBuildSourceHost {
	out := []hvBuildSourceHost{}
	index := map[string]int{}
	add := func(name string) *hvBuildSourceHost {
		key := strings.ToLower(name)
		if at, ok := index[key]; ok {
			return &out[at]
		}
		index[key] = len(out)
		out = append(out, hvBuildSourceHost{Name: name})
		return &out[len(out)-1]
	}
	if inventory != nil && !strings.EqualFold(inventory.ServerType, hypervServerType) {
		for _, host := range hvBuildSourceHosts(inventory, plan.SourceCluster) {
			entry := add(host.Name)
			entry.InVCenter = true
			if host.Details != nil {
				entry.ManagementIP = vmHostManagementIP(host.Details)
			}
		}
	}
	for _, node := range plan.Nodes {
		if node.ESXi != "" {
			entry := add(node.ESXi)
			if entry.ManagementIP == "" {
				entry.ManagementIP = node.ManagementIP
			}
		}
	}
	for _, layout := range plan.Layouts {
		entry := add(layout.Host)
		entry.LayoutSaved, entry.SavedAt = true, layout.SavedAt
		if entry.ManagementIP == "" {
			entry.ManagementIP = layout.ManagementIP
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return hvBuildDeviceLess(strings.ToLower(out[i].Name), strings.ToLower(out[j].Name))
	})
	return out
}
