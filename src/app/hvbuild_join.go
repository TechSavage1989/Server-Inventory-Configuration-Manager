package main

// Build Hyper-V hosts with Hyper-V that already exists (2026-11-27, owner:
// "add VMware hosts to an already existing, or previously created Hyper-V
// cluster, or generate a cluster from a VMware environment, adding it to and
// configuring existing Hyper-V hosts for it").
//
// Read existing (Build-HyperVHost.ps1 -Mode ReadExisting) reads one Hyper-V
// host, or a failover cluster through one of its nodes, and changes nothing.
// hvBuildAdopt then makes the plan match it: its switches (names, adapters,
// load balancing, jumbo frames), its host adapters (names, switches, VLANs),
// its storage (iSCSI portals, MPIO, arrays) and its live migration settings.
// For a cluster the plan joins it (Cluster.Join): the cluster step only adds
// the plan's nodes to it and refuses to create one, and steps that would
// change the cluster itself (quorum, cluster networks) are left out. For a
// standalone host the host becomes a node of a new cluster; its steps then
// list nothing to change.
//
// A node can wait (Later): an ESXi host still running VMs in a rolling
// conversion. Steps, reads and the cluster leave waiting nodes out until the
// operator marks the node ready, so one plan covers every host and each host
// joins as it is converted.

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// hvStrings reads a JSON string list that PowerShell may have written as a
// single string or null.
type hvStrings []string

func (s *hvStrings) UnmarshalJSON(data []byte) error {
	var list []string
	if err := json.Unmarshal(data, &list); err == nil {
		*s = list
		return nil
	}
	var single string
	if err := json.Unmarshal(data, &single); err == nil {
		if single == "" {
			*s = hvStrings{}
		} else {
			*s = hvStrings{single}
		}
		return nil
	}
	*s = hvStrings{}
	return nil
}

// hvInts reads a JSON number list that PowerShell may have written as a
// single number or null.
type hvInts []int

func (s *hvInts) UnmarshalJSON(data []byte) error {
	var list []int
	if err := json.Unmarshal(data, &list); err == nil {
		*s = list
		return nil
	}
	var single int
	if err := json.Unmarshal(data, &single); err == nil {
		*s = hvInts{single}
		return nil
	}
	*s = hvInts{}
	return nil
}

// hvBuildTemplateSwitch is a virtual switch as an existing host has it.
type hvBuildTemplateSwitch struct {
	Name          string    `json:"name"`
	Type          string    `json:"type"`
	Embedded      bool      `json:"embedded"`
	Team          bool      `json:"team"`
	Adapters      hvStrings `json:"adapters"`
	SpeedsMb      hvInts    `json:"speedsMb"`
	LoadBalancing string    `json:"loadBalancing"`
	ManagementOS  bool      `json:"managementOs"`
	Jumbo         bool      `json:"jumbo"`
}

// hvBuildTemplateNIC is a host network adapter (vEthernet) of an existing
// host.
type hvBuildTemplateNIC struct {
	Name    string    `json:"name"`
	Switch  string    `json:"switch"`
	VLAN    string    `json:"vlan"`
	IPs     hvStrings `json:"ips"`
	Gateway bool      `json:"gateway"`
}

type hvBuildTemplateStorage struct {
	Initiator string    `json:"initiator"`
	Portals   hvStrings `json:"portals"`
	Targets   hvStrings `json:"targets"`
	MPIO      bool      `json:"mpio"`
	FC        bool      `json:"fc"`
	// LoadBalance is the host's MPIO global default load balancing policy
	// as Get-MSDSMGlobalDefaultLoadBalancePolicy shows it ("None" when no
	// default is set; "" when it was not read).
	LoadBalance string `json:"loadBalance"`
	Arrays      []struct {
		Vendor  string `json:"vendor"`
		Product string `json:"product"`
	} `json:"arrays"`
	Adapters []struct {
		Adapter string `json:"adapter"`
		IP      string `json:"ip"`
	} `json:"adapters"`
}

type hvBuildTemplateHost struct {
	MigrationEnabled  bool      `json:"migrationEnabled"`
	Auth              string    `json:"auth"`
	Max               int       `json:"max"`
	MaxStorage        int       `json:"maxStorage"`
	Performance       string    `json:"performance"`
	VMPath            string    `json:"vmPath"`
	VHDPath           string    `json:"vhdPath"`
	UseAnyNetwork     bool      `json:"useAnyNetwork"`
	MigrationNetworks hvStrings `json:"migrationNetworks"`
	// EnhancedSession and NumaSpanning are "on", "off" or "" (not read, from
	// a version before 3.3.8 or a Hyper-V without the setting).
	EnhancedSession string `json:"enhancedSession"`
	NumaSpanning    string `json:"numaSpanning"`
	MACMin          string `json:"macMin"`
	MACMax          string `json:"macMax"`
	// PowerPlan is the active power plan's GUID.
	PowerPlan string `json:"powerPlan"`
}

// hvBuildTemplate is what Read existing found on one Hyper-V host.
type hvBuildTemplate struct {
	Computer     string                  `json:"computer"`
	DNSName      string                  `json:"dnsName"`
	Caption      string                  `json:"caption"`
	Build        int                     `json:"build"`
	Domain       string                  `json:"domain"`
	PartOfDomain bool                    `json:"partOfDomain"`
	HyperV       bool                    `json:"hyperV"`
	Switches     []hvBuildTemplateSwitch `json:"switches"`
	HostNICs     []hvBuildTemplateNIC    `json:"hostNics"`
	Storage      hvBuildTemplateStorage  `json:"storage"`
	Host         *hvBuildTemplateHost    `json:"host"`
	Cluster      string                  `json:"cluster"`
	Warnings     hvStrings               `json:"warnings"`
	// MACs and Addresses are the host's physical MAC addresses and IPv4
	// addresses (3.3.8 and later), which match it to the ESXi host it was
	// rebuilt from (hvBuildRebuiltFrom).
	MACs      hvStrings `json:"macs"`
	Addresses hvStrings `json:"addresses"`
	// PhysicalNICs are the host's physical adapters that carry an IPv4
	// address themselves (3.3.9 and later): live migration and cluster
	// traffic often use one, with no host adapter on a switch.
	PhysicalNICs []hvBuildTemplatePhysical `json:"physicalNics"`
	// AdapterSettings are every physical adapter's jumbo frame, MTU, DHCP
	// and VLAN settings (3.3.15 and later).
	AdapterSettings []hvBuildAdapterSetting `json:"adapterSettings"`
	// ShieldedCerts and VTPMVMs are the host's Shielded VM local
	// certificates and its VMs with a virtual TPM (3.3.16 and later).
	ShieldedCerts []hvBuildShieldedCert `json:"shieldedCerts"`
	VTPMVMs       hvStrings             `json:"vtpmVMs"`
}

// hvBuildTemplatePhysical is one physical adapter of an existing host that
// has its own address.
type hvBuildTemplatePhysical struct {
	Name    string    `json:"name"`
	IPs     hvStrings `json:"ips"`
	SpeedMb int       `json:"speedMb"`
	Gateway bool      `json:"gateway"`
	// Switch is true when the adapter belongs to a virtual switch.
	Switch bool `json:"switch"`
}

type hvBuildClusterNetwork struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Mask    string `json:"mask"`
	Role    int    `json:"role"`
	// Migration is true when live migration may use the network (it is not
	// in the cluster's MigrationExcludeNetworks).
	Migration bool `json:"migration"`
}

type hvBuildClusterCSV struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	SizeBytes uint64 `json:"sizeBytes"`
	FreeBytes uint64 `json:"freeBytes"`
}

type hvBuildMember struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

// hvBuildClusterFacts is what Read existing found about a failover cluster.
type hvBuildClusterFacts struct {
	Name             string                  `json:"name"`
	Domain           string                  `json:"domain"`
	Nodes            []hvBuildMember         `json:"nodes"`
	Addresses        hvStrings               `json:"addresses"`
	WitnessType      string                  `json:"witnessType"`
	Witness          string                  `json:"witness"`
	WitnessPath      string                  `json:"witnessPath"`
	Networks         []hvBuildClusterNetwork `json:"networks"`
	MigrationExclude hvStrings               `json:"migrationExclude"`
	// MigrationOrder is the cluster's live migration network order
	// (network IDs, MigrationNetworkOrder), first choice first.
	MigrationOrder hvStrings           `json:"migrationOrder"`
	CSVs           []hvBuildClusterCSV `json:"csvs"`
	VMs            int                 `json:"vms"`
}

// hvBuildExistingRead is one Read existing result.
type hvBuildExistingRead struct {
	// Kind is join (an existing cluster) or takein (standalone hosts that
	// become a new cluster).
	Kind string `json:"kind"`
	// Names are the names the operator typed; the first was read.
	Names    []string             `json:"names"`
	ReadFrom string               `json:"readFrom"`
	Template *hvBuildTemplate     `json:"template"`
	Cluster  *hvBuildClusterFacts `json:"cluster"`
	At       time.Time            `json:"at"`
}

// hvBuildExisting is the plan's record of the Hyper-V it was matched to,
// shown in the plan and used for validation (Members).
type hvBuildExisting struct {
	Kind     string              `json:"kind"`
	Name     string              `json:"name"`
	ReadFrom string              `json:"readFrom"`
	Members  []hvBuildMember     `json:"members"`
	Witness  string              `json:"witness"`
	CSVs     []hvBuildClusterCSV `json:"csvs"`
	// HostIPs are the read node's addresses on each host adapter, so
	// addresses for new nodes can be suggested in the same subnets.
	HostIPs map[string]string `json:"hostIps,omitempty"`
	ReadAt  time.Time         `json:"readAt"`
	// Adapters are the read node's physical adapter names by what they are
	// used for, so new nodes' adapters can be named the same way.
	Adapters []hvBuildExistingAdapter `json:"adapters,omitempty"`
	// Initiator is the read node's iSCSI initiator name, for reference.
	Initiator string `json:"initiator,omitempty"`
	// LoadBalance is the read node's MPIO default policy ("None" when
	// Windows' default is in place).
	LoadBalance string `json:"loadBalance,omitempty"`
	// ManagementVLANs is the VLAN of the read node's management host
	// adapter per switch ("" untagged), as Get-VMNetworkAdapterVlan
	// -ManagementOS shows it, so new nodes are tagged the same way.
	ManagementVLANs map[string]string `json:"managementVlans,omitempty"`
	// AdapterSettings are the read node's physical adapters with their jumbo
	// frame, MTU, DHCP and VLAN settings, which new nodes match by name.
	AdapterSettings []hvBuildAdapterSetting `json:"adapterSettings,omitempty"`
	// ShieldedCerts and VTPMVMs are the read node's Shielded VM local
	// certificates and VMs with a virtual TPM, so the page can warn when a
	// new node lacks them.
	ShieldedCerts []hvBuildShieldedCert `json:"shieldedCerts,omitempty"`
	VTPMVMs       hvStrings             `json:"vtpmVMs,omitempty"`
}

// hvBuildExistingAdapter is a physical adapter of the existing node: Role
// is "switch:<name>" or "iscsi".
type hvBuildExistingAdapter struct {
	Name    string `json:"name"`
	Role    string `json:"role"`
	SpeedMb int    `json:"speedMb,omitempty"`
	// IP is an iSCSI adapter's address with its prefix, so the new node's
	// adapter in the same subnet takes its name.
	IP string `json:"ip,omitempty"`
}

// hvBuildCleanSuggested keeps the keys of values the page filled in by
// itself (a re-read may change them; a value the operator set is never in
// the list, so it is never replaced).
func hvBuildCleanSuggested(keys []string) []string {
	clean := []string{}
	seen := map[string]bool{}
	for _, key := range keys {
		key = strings.TrimSpace(key)
		if key == "" || len(key) > 200 || seen[key] || len(clean) >= 128 || strings.ContainsAny(key, "\x00\r\n") {
			continue
		}
		seen[key] = true
		clean = append(clean, key)
	}
	return clean
}

// hvBuildActive is the plan without its waiting nodes: what steps, reads
// and scripts work on.
func hvBuildActive(plan hvBuildPlan) hvBuildPlan {
	nodes := []hvBuildNode{}
	for _, node := range plan.Nodes {
		if !node.Later {
			nodes = append(nodes, node)
		}
	}
	plan.Nodes = nodes
	return plan
}

// hvBuildMembers lists the existing cluster's member names.
func hvBuildMembers(plan hvBuildPlan) []string {
	names := []string{}
	if plan.Existing == nil || !plan.Cluster.Join {
		return names
	}
	for _, member := range plan.Existing.Members {
		if member.Name != "" {
			names = append(names, member.Name)
		}
	}
	return names
}

func hvBuildShort(name string) string {
	return strings.ToLower(strings.SplitN(strings.TrimSpace(name), ".", 2)[0])
}

// hvBuildSameNode reports whether a node is the given computer.
// hvBuildRebuiltFrom reports whether a drafted node is the ESXi host the read
// Hyper-V host was rebuilt from: a physical MAC address ESXi used, or the
// management address ESXi had, is now the Hyper-V host's.
func hvBuildRebuiltFrom(node hvBuildNode, t *hvBuildTemplate) bool {
	return hvBuildRebuiltWhy(node, t) != ""
}

func hvBuildRebuiltWhy(node hvBuildNode, t *hvBuildTemplate) string {
	if t == nil || node.ESXi == "" {
		return ""
	}
	macs := map[string]bool{}
	for _, mac := range t.MACs {
		macs[hvBuildMACKey(mac)] = true
	}
	for _, list := range node.SourceNICs {
		for _, nic := range list {
			if mac := hvBuildMACKey(nic.MAC); mac != "" && macs[mac] {
				return "network adapters"
			}
		}
	}
	if node.ManagementIP != "" {
		ip := strings.SplitN(node.ManagementIP, "/", 2)[0]
		for _, address := range t.Addresses {
			if strings.SplitN(address, "/", 2)[0] == ip {
				return "management address " + ip
			}
		}
		for _, nic := range t.HostNICs {
			for _, address := range nic.IPs {
				if strings.SplitN(address, "/", 2)[0] == ip {
					return "management address " + ip
				}
			}
		}
	}
	return ""
}

func hvBuildMACKey(mac string) string {
	clean := strings.ToUpper(strings.NewReplacer(":", "", "-", "", ".", "").Replace(strings.TrimSpace(mac)))
	if len(clean) != 12 {
		return ""
	}
	return clean
}

func hvBuildSameNode(node hvBuildNode, computer string) bool {
	short := hvBuildShort(computer)
	if short == "" {
		return false
	}
	return hvBuildShort(node.Name) == short || (node.ESXi != "" && net.ParseIP(node.ESXi) == nil && hvBuildShort(node.ESXi) == short)
}

func hvBuildRoleOf(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "migr") || strings.Contains(lower, "vmotion") || lower == "lm" || strings.HasPrefix(lower, "lm-") || strings.HasPrefix(lower, "lm_"):
		return "livemigration"
	case strings.Contains(lower, "iscsi") || strings.Contains(lower, "storage") || strings.Contains(lower, "smb"):
		return "storage"
	}
	return "cluster"
}

// hvBuildIPv4 returns the first IPv4 address with a prefix of a list.
func hvBuildIPv4(values []string) string {
	for _, value := range values {
		if clean, err := hvBuildCheckIPv4CIDR(value); err == nil {
			return clean
		}
	}
	return ""
}

func hvBuildSubnetKey(cidr string) string {
	_, network, err := net.ParseCIDR(cidr)
	if err != nil {
		return ""
	}
	return network.String()
}

// hvBuildAdopt makes a plan match an existing Hyper-V cluster or host.
// base is a plan drafted from VMware (or nil for none). For kind join the
// read must be a cluster; for takein it must be a host that is not in one.
func hvBuildAdopt(base *hvBuildPlan, read hvBuildExistingRead) (hvBuildPlan, error) {
	t := read.Template
	if t == nil {
		return hvBuildPlan{}, errors.New("read the existing Hyper-V first")
	}
	if !t.HyperV {
		return hvBuildPlan{}, fmt.Errorf("%s does not run Hyper-V (its Hyper-V PowerShell module is missing)", vmNonEmpty(t.Computer, read.ReadFrom))
	}
	join := read.Kind == "join"
	if join && read.Cluster == nil {
		if t.Cluster != "" {
			return hvBuildPlan{}, fmt.Errorf("%s is in cluster %s, but the cluster could not be read: install the Failover Cluster Module for Windows PowerShell on this computer or on that node, then read it again", t.Computer, t.Cluster)
		}
		return hvBuildPlan{}, fmt.Errorf("%s is not in a failover cluster. Choose \"A new cluster with Hyper-V hosts I already have\" to make one with it", t.Computer)
	}
	if !join && (read.Cluster != nil || t.Cluster != "") {
		return hvBuildPlan{}, fmt.Errorf("%s is already in cluster %s. Choose \"Add hosts to an existing Hyper-V cluster\" to add nodes to it", t.Computer, vmNonEmpty(t.Cluster, read.Cluster.Name))
	}
	plan := hvBuildPlan{Schema: hvBuildSchema, Notes: []string{}, Settings: hvBuildSettings{MigrationAuth: "Kerberos", MaxMigrations: 2, MaxStorageMigrations: 2, Performance: "Compression"}}
	if base != nil {
		plan = *base
		if plan.Notes == nil {
			plan.Notes = []string{}
		}
	}
	notes := []string{}

	// Switches: the existing host's external switches, in place of the
	// drafted ones. Each drafted switch maps to one of them.
	switches := []hvBuildSwitch{}
	for _, sw := range t.Switches {
		if !strings.EqualFold(sw.Type, "External") || !hvBuildNamePattern.MatchString(sw.Name) {
			if sw.Name != "" && !strings.EqualFold(sw.Type, "External") {
				notes = append(notes, fmt.Sprintf("%s has the %s switch %s; make it on the new nodes by hand if VMs use it.", t.Computer, strings.ToLower(sw.Type), sw.Name))
			}
			continue
		}
		lb := "HyperVPort"
		if strings.EqualFold(sw.LoadBalancing, "Dynamic") {
			lb = "Dynamic"
		}
		mtu := 1500
		if sw.Jumbo {
			mtu = 9000
		}
		speeds := []int{}
		for _, speed := range sw.SpeedsMb {
			if speed > 0 {
				speeds = append(speeds, speed)
			}
		}
		uplinks := len(sw.Adapters)
		if uplinks == 0 {
			uplinks = len(speeds)
		}
		switches = append(switches, hvBuildSwitch{Name: sw.Name, From: []string{}, ManagementOS: sw.ManagementOS, LoadBalancing: lb, MTU: mtu, Uplinks: uplinks, UplinkSpeedsMb: speeds, Existing: true})
		if !sw.Embedded && t.Build >= 14393 {
			kind := "a single adapter"
			if sw.Team {
				kind = "an LBFO team"
			}
			notes = append(notes, fmt.Sprintf("%s's switch %s is on %s; new nodes on Windows Server 2016 or later get a Switch Embedded Teaming switch of the same name.", t.Computer, sw.Name, kind))
		}
	}
	if len(switches) == 0 {
		return hvBuildPlan{}, fmt.Errorf("%s has no external virtual switch to match", t.Computer)
	}
	switchMap := map[string]string{}
	for _, sw := range plan.Switches {
		target := hvBuildMatchSwitch(sw, switches)
		switchMap[sw.Name] = target
		for index := range switches {
			if switches[index].Name == target {
				for _, from := range sw.From {
					switches[index].From = hvBuildAddUnique(switches[index].From, from)
				}
				if len(switches[index].UplinkSpeedsMb) == 0 {
					switches[index].UplinkSpeedsMb = sw.UplinkSpeedsMb
				}
			}
		}
	}
	for index := range plan.Nodes {
		node := &plan.Nodes[index]
		adapters := map[string][]string{}
		sources := map[string][]hvBuildSourceNIC{}
		for name, list := range node.Switches {
			target := switchMap[name]
			if target == "" {
				continue
			}
			for _, adapter := range list {
				adapters[target] = hvBuildAddUnique(adapters[target], adapter)
			}
		}
		for name, list := range node.SourceNICs {
			if target := switchMap[name]; target != "" {
				sources[target] = append(sources[target], list...)
			}
		}
		for _, sw := range switches {
			if adapters[sw.Name] == nil {
				adapters[sw.Name] = []string{}
			}
		}
		node.Switches = adapters
		if node.SourceNICs != nil {
			node.SourceNICs = sources
		}
	}
	for index := range plan.Networks {
		if target := switchMap[plan.Networks[index].Switch]; target != "" {
			plan.Networks[index].Switch = target
		} else if plan.Networks[index].Switch != "" {
			plan.Networks[index].Switch = switches[0].Name
		}
	}
	plan.Switches = switches

	// Host adapters: the existing host's, but not its management adapter.
	clusterNets := []hvBuildClusterNetwork{}
	if read.Cluster != nil {
		clusterNets = read.Cluster.Networks
	}
	migrationSubnets := map[string]bool{}
	if t.Host != nil {
		for _, subnet := range t.Host.MigrationNetworks {
			if _, network, err := net.ParseCIDR(subnet); err == nil {
				migrationSubnets[network.String()] = true
			}
		}
	}
	nics := []hvBuildHostNIC{}
	templateIPs := map[string]string{}
	for _, nic := range t.HostNICs {
		ip := hvBuildIPv4(nic.IPs)
		if nic.Gateway || strings.EqualFold(nic.Name, nic.Switch) || !hvBuildNamePattern.MatchString(nic.Name) {
			continue
		}
		known := false
		for _, sw := range switches {
			if strings.EqualFold(sw.Name, nic.Switch) {
				known = true
			}
		}
		if !known {
			continue
		}
		role := hvBuildRoleOf(nic.Name)
		subnet := hvBuildSubnetKey(ip)
		if migrationSubnets[subnet] {
			role = "livemigration"
		}
		for _, network := range clusterNets {
			if subnet == "" || hvBuildSubnetKey(network.Address+"/"+strconv.Itoa(hvBuildMaskBits(network.Mask))) != subnet {
				continue
			}
			switch {
			case network.Role == 0:
				role = "storage"
			case network.Migration && role != "storage" && len(clusterNets) > 1 && hvBuildOnlyMigration(clusterNets, network):
				role = "livemigration"
			}
		}
		vlan, err := hvBuildCheckVLAN(nic.VLAN, nic.Name)
		if err != nil {
			vlan = ""
		}
		nics = append(nics, hvBuildHostNIC{Name: nic.Name, Switch: nic.Switch, VLAN: vlan, Role: role})
		templateIPs[nic.Name] = ip
	}
	// Physical adapters with their own address: many clusters carry live
	// migration (and cluster traffic) on one, with no host adapter on a
	// switch. The cluster network it is in says what it is for.
	physicalOf := map[string]string{}
	physicalSpeed := map[string]int{}
	{
		iscsi := map[string]bool{}
		for _, adapter := range t.Storage.Adapters {
			iscsi[strings.ToLower(adapter.Adapter)] = true
		}
		type candidate struct {
			name, adapter, ip, role string
			speed                   int
			migration, hinted       bool
		}
		candidates := []candidate{}
		taken := map[string]bool{}
		for _, sw := range switches {
			taken[strings.ToLower(sw.Name)] = true
		}
		for _, nic := range nics {
			taken[strings.ToLower(nic.Name)] = true
		}
		for _, p := range t.PhysicalNICs {
			ip := hvBuildIPv4(p.IPs)
			subnet := hvBuildSubnetKey(ip)
			if p.Gateway || p.Switch || subnet == "" || iscsi[strings.ToLower(p.Name)] || !hvBuildAdapterPattern.MatchString(p.Name) {
				continue
			}
			item := candidate{adapter: p.Name, ip: ip, speed: p.SpeedMb}
			if read.Cluster != nil {
				var network *hvBuildClusterNetwork
				for index := range clusterNets {
					if hvBuildSubnetKey(clusterNets[index].Address+"/"+strconv.Itoa(hvBuildMaskBits(clusterNets[index].Mask))) == subnet {
						network = &clusterNets[index]
					}
				}
				// Role 1 is cluster communication only; 0 is not used by
				// the cluster (iSCSI) and 3 also serves clients.
				if network == nil || network.Role != 1 {
					continue
				}
				item.name, item.migration = network.Name, network.Migration
				item.hinted = network.Migration && (hvBuildRoleOf(network.Name) == "livemigration" || (len(read.Cluster.MigrationOrder) > 0 && read.Cluster.MigrationOrder[0] == network.ID))
			} else {
				item.migration = migrationSubnets[subnet] || hvBuildRoleOf(p.Name) == "livemigration"
				item.hinted = item.migration
				if !item.migration {
					continue
				}
			}
			if !hvBuildNamePattern.MatchString(item.name) || taken[strings.ToLower(item.name)] {
				item.name = p.Name
			}
			if !hvBuildNamePattern.MatchString(item.name) || taken[strings.ToLower(item.name)] {
				continue
			}
			taken[strings.ToLower(item.name)] = true
			candidates = append(candidates, item)
		}
		anyHinted := false
		for _, item := range candidates {
			anyHinted = anyHinted || item.hinted
		}
		for _, item := range candidates {
			role := "cluster"
			if item.hinted || (item.migration && !anyHinted) {
				role = "livemigration"
				anyHinted = true
			}
			nics = append(nics, hvBuildHostNIC{Name: item.name, Role: role})
			templateIPs[item.name] = item.ip
			physicalOf[item.name] = item.adapter
			physicalSpeed[item.name] = item.speed
			notes = append(notes, fmt.Sprintf("%s carries %s on its physical adapter %s (%s), not on a virtual switch. Each new node needs an adapter of its own for %s with an address in that subnet.", t.Computer, hvBuildRoleNames()[role], item.adapter, ipMaskText(item.ip), item.name))
		}
		for _, network := range clusterNets {
			if strings.TrimSpace(network.Address) == "" && network.Name != "" {
				notes = append(notes, fmt.Sprintf("Cluster network %s has no address, so the cluster cannot use it and nothing is drafted for it. Give its adapters an address on every node, or turn off the adapters that are not used, so cluster validation does not warn about them.", network.Name))
			}
		}
	}
	nicMap := map[string]string{}
	for _, old := range plan.HostNICs {
		for _, nic := range nics {
			if strings.EqualFold(nic.Name, old.Name) {
				nicMap[old.Name] = nic.Name
			}
		}
		if nicMap[old.Name] != "" {
			continue
		}
		for _, nic := range nics {
			taken := false
			for _, used := range nicMap {
				if used == nic.Name {
					taken = true
				}
			}
			if nic.Role == old.Role && !taken {
				nicMap[old.Name] = nic.Name
				break
			}
		}
		if nicMap[old.Name] == "" && len(plan.Nodes) > 0 {
			notes = append(notes, fmt.Sprintf("The existing nodes have no %s adapter like the drafted %s (neither a host adapter on a virtual switch nor a physical adapter in a cluster network), so it is left out.", hvBuildRoleNames()[old.Role], old.Name))
		}
	}
	for index := range plan.Nodes {
		node := &plan.Nodes[index]
		ips := map[string]string{}
		for name, ip := range node.HostIPs {
			target := nicMap[name]
			if target == "" || ip == "" {
				continue
			}
			// An address drafted from VMware is kept only when it is in
			// the subnet the existing nodes use for this adapter.
			if theirs := templateIPs[target]; theirs != "" && hvBuildSubnetKey(theirs) != hvBuildSubnetKey(ip) {
				notes = append(notes, fmt.Sprintf("%s: the address %s drafted for %s is not in the existing nodes' subnet (%s), so it is left out and a free address there is suggested.", hvBuildNodeLabel(*node, index), ipMaskText(ip), target, ipMaskText(theirs)))
				continue
			}
			ips[target] = ip
		}
		node.HostIPs = ips
	}
	for index := range nics {
		nics[index].From = ""
		for old, target := range nicMap {
			if target == nics[index].Name {
				for _, drafted := range plan.HostNICs {
					if drafted.Name == old {
						nics[index].From = drafted.From
					}
				}
			}
		}
	}
	plan.HostNICs = nics

	// Storage: what the existing host is connected to.
	storage := t.Storage
	switch {
	case len(storage.Portals) > 0:
		portals := []string{}
		for _, portal := range storage.Portals {
			if clean, err := hvBuildCheckPortal(portal); err == nil {
				portals = hvBuildAddUnique(portals, clean)
			}
		}
		plan.Storage.Kind, plan.Storage.Portals, plan.Storage.MPIO = "iscsi", portals, storage.MPIO
		plan.Storage.LoadBalance = hvBuildAdoptLoadBalance(storage.LoadBalance, storage.MPIO, t.Computer, &notes)
		if !storage.MPIO {
			notes = append(notes, t.Computer+" uses iSCSI without Multipath I/O; the new nodes match it.")
		}
		if storage.Initiator != "" {
			notes = append(notes, "Give each new node's iSCSI initiator name (shown after Read nodes) access to the same LUNs as "+t.Computer+" ("+storage.Initiator+") on the array.")
		}
	case storage.FC:
		plan.Storage.Kind, plan.Storage.MPIO = "fc", storage.MPIO
		plan.Storage.LoadBalance = hvBuildAdoptLoadBalance(storage.LoadBalance, storage.MPIO, t.Computer, &notes)
		arrays := []hvBuildArray{}
		for _, array := range storage.Arrays {
			item := hvBuildArray{Vendor: strings.TrimSpace(array.Vendor), Product: strings.TrimSpace(array.Product)}
			if hvBuildArrayPattern.MatchString(item.Vendor) && hvBuildArrayPattern.MatchString(item.Product) {
				arrays = append(arrays, item)
			}
		}
		if len(arrays) > 0 {
			plan.Storage.Arrays = arrays
		}
		notes = append(notes, "Zone each new node's Fibre Channel ports (WWPNs shown after Read nodes) to the same LUNs as "+t.Computer+".")
	default:
		plan.Storage.Kind, plan.Storage.MPIO, plan.Storage.Portals = "none", false, nil
		plan.Storage.LoadBalance = ""
		notes = append(notes, t.Computer+" uses no iSCSI or Fibre Channel storage; storage is left as it is.")
	}
	if plan.Storage.Portals == nil {
		plan.Storage.Portals = []string{}
	}
	if plan.Storage.Arrays == nil {
		plan.Storage.Arrays = []hvBuildArray{}
	}
	plan.Storage.Disks = []hvBuildDisk{}

	// Live migration and default folders.
	if h := t.Host; h != nil {
		settings := hvBuildRecommendedSettings()
		settings.MaxMigrations, settings.MaxStorageMigrations, settings.Performance = h.Max, h.MaxStorage, h.Performance
		// NUMA spanning follows the host read, so every node of the cluster
		// places memory the same way; the enhanced session mode policy and
		// the power plan keep the recommended values.
		if numa := hvBuildOnOff(h.NumaSpanning); numa != "" {
			settings.NumaSpanning = numa
		}
		if strings.EqualFold(h.Auth, "CredSSP") {
			settings.MigrationAuth = "CredSSP"
		}
		if settings.MaxMigrations < 1 || settings.MaxMigrations > 16 {
			settings.MaxMigrations = 2
		}
		if settings.MaxStorageMigrations < 1 || settings.MaxStorageMigrations > 16 {
			settings.MaxStorageMigrations = 2
		}
		switch strings.ToUpper(settings.Performance) {
		case "SMB":
			settings.Performance = "SMB"
		case "TCPIP":
			settings.Performance = "TCPIP"
		default:
			settings.Performance = "Compression"
		}
		if clean, err := hvRemoteCheckLocalPath(h.VMPath); err == nil {
			settings.VMPath = clean
		}
		if clean, err := hvRemoteCheckLocalPath(h.VHDPath); err == nil {
			settings.VHDPath = clean
		}
		plan.Settings = settings
		plan.Suggested = append(plan.Suggested, hvBuildSettingKeys...)
	}

	existing := &hvBuildExisting{Kind: read.Kind, Name: t.Computer, ReadFrom: vmNonEmpty(read.ReadFrom, t.Computer), Members: []hvBuildMember{}, CSVs: []hvBuildClusterCSV{}, ReadAt: read.At}
	if join {
		c := read.Cluster
		existing.Name = c.Name
		for _, member := range c.Nodes {
			if hvRemoteNodePattern.MatchString(member.Name) {
				existing.Members = append(existing.Members, member)
			}
		}
		existing.CSVs = append(existing.CSVs, c.CSVs...)
		existing.Witness = hvBuildWitnessFacts(c)
		plan.Cluster.Enabled, plan.Cluster.Join = true, true
		plan.Cluster.Name = c.Name
		plan.Cluster.Addresses = []string{}
		for _, address := range c.Addresses {
			if clean, err := hvBuildCheckIPv4(address); err == nil {
				plan.Cluster.Addresses = hvBuildAddUnique(plan.Cluster.Addresses, clean)
			}
		}
		plan.Cluster.StorageTests = false
		// Nodes already in the cluster are not built again.
		kept := []hvBuildNode{}
		for _, node := range plan.Nodes {
			member := ""
			for _, item := range existing.Members {
				if hvBuildSameNode(node, item.Name) {
					member = item.Name
				}
			}
			if member == "" && hvBuildRebuiltFrom(node, t) {
				member = t.Computer
				notes = append(notes, fmt.Sprintf("%s was rebuilt as %s (same %s), which is already in cluster %s, so it is left out of the plan.", node.ESXi, t.Computer, hvBuildRebuiltWhy(node, t), c.Name))
				continue
			}
			if member != "" {
				notes = append(notes, fmt.Sprintf("%s is already a node of cluster %s, so it is left out of the plan.", vmNonEmpty(node.Name, node.ESXi), c.Name))
				continue
			}
			kept = append(kept, node)
		}
		plan.Nodes = kept
		if len(plan.Nodes) == 0 {
			plan.Nodes = []hvBuildNode{{Switches: map[string][]string{}, HostIPs: map[string]string{}, Storage: []hvBuildNodeNIC{}}}
			for _, sw := range plan.Switches {
				plan.Nodes[0].Switches[sw.Name] = []string{}
			}
		}
		if plan.Name == "" || base == nil || plan.Name == hvBuildCleanName(plan.SourceCluster) {
			plan.Name = "Join " + c.Name
		}
		if len(c.CSVs) > 0 {
			names := []string{}
			for _, csv := range c.CSVs {
				names = append(names, csv.Name)
			}
			notes = append(notes, fmt.Sprintf("Cluster %s keeps its Cluster Shared Volumes (%s) and its %s; joining adds nodes only.", c.Name, strings.Join(names, ", "), vmNonEmpty(strings.ToLower(existing.Witness), "quorum")))
		}
	} else {
		// The host becomes the plan's first node, configured as it is.
		host := hvBuildNode{Name: vmNonEmpty(t.DNSName, t.Computer), ExistingHost: true, Switches: map[string][]string{}, HostIPs: map[string]string{}, Storage: []hvBuildNodeNIC{}}
		if len(read.Names) > 0 && hvRemoteNodePattern.MatchString(read.Names[0]) && hvBuildShort(read.Names[0]) == hvBuildShort(t.Computer) {
			host.Name = read.Names[0]
		}
		for _, sw := range t.Switches {
			for _, target := range plan.Switches {
				if target.Name == sw.Name {
					host.Switches[sw.Name] = append([]string{}, sw.Adapters...)
				}
			}
		}
		for _, nic := range plan.HostNICs {
			if ip := templateIPs[nic.Name]; ip != "" {
				host.HostIPs[nic.Name] = ip
			}
			if adapter := physicalOf[nic.Name]; adapter != "" {
				if host.HostAdapters == nil {
					host.HostAdapters = map[string]string{}
				}
				host.HostAdapters[nic.Name] = adapter
			}
		}
		for _, adapter := range storage.Adapters {
			if hvBuildAdapterPattern.MatchString(adapter.Adapter) {
				ip, _ := hvBuildCheckIPv4CIDR(adapter.IP)
				host.Storage = append(host.Storage, hvBuildNodeNIC{Adapter: adapter.Adapter, IP: ip})
			}
		}
		nodes := []hvBuildNode{host}
		extras := []string{}
		if len(read.Names) > 1 {
			extras = read.Names[1:]
		}
		for _, extra := range extras {
			if !hvRemoteNodePattern.MatchString(extra) {
				continue
			}
			node := hvBuildNode{Name: extra, ExistingHost: true, Switches: map[string][]string{}, HostIPs: map[string]string{}, Storage: []hvBuildNodeNIC{}}
			for _, sw := range plan.Switches {
				node.Switches[sw.Name] = []string{}
			}
			nodes = append(nodes, node)
		}
		for _, node := range plan.Nodes {
			taken := false
			for _, item := range nodes {
				if hvBuildSameNode(node, item.Name) {
					taken = true
				}
			}
			if !taken && hvBuildRebuiltFrom(node, t) {
				taken = true
				notes = append(notes, fmt.Sprintf("%s was rebuilt as %s (same %s), so the plan takes %s in instead of building it again.", node.ESXi, t.Computer, hvBuildRebuiltWhy(node, t), t.Computer))
			}
			if !taken && (node.Name != "" || node.ESXi != "") {
				nodes = append(nodes, node)
			}
		}
		if len(nodes) > hvBuildMaxNodes {
			nodes = nodes[:hvBuildMaxNodes]
		}
		plan.Nodes = nodes
		plan.Cluster.Join = false
		plan.Cluster.Enabled = len(plan.Nodes) > 1
		if plan.Cluster.Witness == "" {
			plan.Cluster.Witness = "fileshare"
		}
		if plan.Name == "" {
			plan.Name = hvBuildCleanName(t.Computer)
		}
		notes = append(notes, fmt.Sprintf("%s is already a Hyper-V host: the plan uses its switches, host adapters, storage and live migration settings, so its own steps list nothing to change, and the other nodes are built to match it.", t.Computer))
	}
	for _, warning := range t.Warnings {
		notes = append(notes, t.Computer+": "+warning)
	}
	existing.HostIPs = map[string]string{}
	for _, nic := range plan.HostNICs {
		if ip := templateIPs[nic.Name]; ip != "" {
			existing.HostIPs[nic.Name] = ip
		}
	}
	existing.Initiator = storage.Initiator
	existing.LoadBalance = storage.LoadBalance
	existing.ManagementVLANs = map[string]string{}
	for _, nic := range t.HostNICs {
		if !nic.Gateway {
			continue
		}
		for _, sw := range plan.Switches {
			if strings.EqualFold(sw.Name, nic.Switch) && sw.ManagementOS {
				vlan, err := hvBuildCheckVLAN(nic.VLAN, nic.Name)
				if err == nil {
					existing.ManagementVLANs[sw.Name] = vlan
				}
			}
		}
	}
	for _, sw := range t.Switches {
		for index, name := range sw.Adapters {
			if !hvBuildAdapterPattern.MatchString(name) || len(existing.Adapters) >= 64 {
				continue
			}
			speed := 0
			if index < len(sw.SpeedsMb) {
				speed = sw.SpeedsMb[index]
			}
			existing.Adapters = append(existing.Adapters, hvBuildExistingAdapter{Name: name, Role: "switch:" + sw.Name, SpeedMb: speed})
		}
	}
	for _, nic := range plan.HostNICs {
		if adapter := physicalOf[nic.Name]; adapter != "" && len(existing.Adapters) < 64 {
			existing.Adapters = append(existing.Adapters, hvBuildExistingAdapter{Name: adapter, Role: "host:" + nic.Name, SpeedMb: physicalSpeed[nic.Name], IP: templateIPs[nic.Name]})
		}
	}
	for _, adapter := range storage.Adapters {
		if hvBuildAdapterPattern.MatchString(adapter.Adapter) && len(existing.Adapters) < 64 {
			ip, _ := hvBuildCheckIPv4CIDR(adapter.IP)
			existing.Adapters = append(existing.Adapters, hvBuildExistingAdapter{Name: adapter.Adapter, Role: "iscsi", IP: ip})
		}
	}
	existing.AdapterSettings = hvBuildCleanAdapterSettings(t.AdapterSettings)
	existing.ShieldedCerts, existing.VTPMVMs = hvBuildCleanShieldedCerts(t.ShieldedCerts), hvBuildCleanNames(t.VTPMVMs, 200)
	for _, unused := range hvBuildUnusedAdapters(existing.AdapterSettings, existing.Adapters) {
		if len(existing.Adapters) < 64 {
			existing.Adapters = append(existing.Adapters, unused)
		}
	}
	plan.Existing = existing
	plan.Notes = append(notes, plan.Notes...)
	return plan, nil
}

// hvBuildOnlyMigration reports whether network is the one network live
// migration may use (every other network is excluded).
func hvBuildOnlyMigration(networks []hvBuildClusterNetwork, network hvBuildClusterNetwork) bool {
	allowed := 0
	for _, item := range networks {
		if item.Migration {
			allowed++
		}
	}
	return allowed == 1 && network.Migration
}

func hvBuildWitnessFacts(c *hvBuildClusterFacts) string {
	switch strings.ToLower(c.WitnessType) {
	case "physical disk":
		return "Disk witness " + c.Witness
	case "file share witness":
		return "File share witness " + vmNonEmpty(c.WitnessPath, c.Witness)
	case "cloud witness":
		return "Cloud witness " + vmNonEmpty(c.WitnessPath, c.Witness)
	case "":
		return "No witness"
	}
	return c.WitnessType + " " + c.Witness
}

// hvBuildMatchSwitch picks the existing switch a drafted switch becomes:
// the same name, the same name without SET-, the only one, the one that
// keeps the management address, or the first.
func hvBuildMatchSwitch(sw hvBuildSwitch, existing []hvBuildSwitch) string {
	plain := func(name string) string {
		name = strings.ToLower(strings.TrimSpace(name))
		return strings.TrimPrefix(name, "set-")
	}
	for _, item := range existing {
		if strings.EqualFold(item.Name, sw.Name) {
			return item.Name
		}
	}
	for _, item := range existing {
		if plain(item.Name) == plain(sw.Name) {
			return item.Name
		}
		for _, from := range sw.From {
			if plain(item.Name) == plain(from) {
				return item.Name
			}
		}
	}
	if len(existing) == 1 {
		return existing[0].Name
	}
	for _, item := range existing {
		if item.ManagementOS == sw.ManagementOS {
			return item.Name
		}
	}
	return existing[0].Name
}

// hvBuildNextNode is the first waiting node, or -1.
func hvBuildNextNode(plan hvBuildPlan) int {
	for index, node := range plan.Nodes {
		if node.Later {
			return index
		}
	}
	return -1
}

// hvBuildAdoptLoadBalance is the MPIO default policy new nodes get so they
// match the host that was read: its explicit policy, or "" (Windows'
// default, left alone) when it has none set.
func hvBuildAdoptLoadBalance(read string, mpio bool, computer string, notes *[]string) string {
	if !mpio {
		return ""
	}
	policy := hvBuildLoadBalancePolicies[strings.ToUpper(strings.TrimSpace(read))]
	if policy == "" || policy == "None" {
		*notes = append(*notes, computer+" leaves the MPIO default load balancing policy to Windows, so the new nodes leave it too (the Microsoft DSM picks an ALUA-aware policy per disk).")
		return ""
	}
	*notes = append(*notes, fmt.Sprintf("%s has the MPIO default load balancing policy %s; the new nodes get the same.", computer, policy))
	return policy
}
