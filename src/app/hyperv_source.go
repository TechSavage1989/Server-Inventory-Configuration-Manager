package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Hyper-V as a migration source (phase 4 step 2). Read-HyperVHost.ps1 reads
// a host through the root\virtualization\v2 CIM namespace and returns the
// report below; hypervInventoryFromReport turns it into the same vmInventory
// a vCenter read produces, so readiness, plans, waves, runbooks and the
// Environment view work unchanged. Nothing on the host is changed. Disks are
// copied with the Disk converter, which reads .avhdx checkpoint chains.

const (
	vmSourceVMware    = ""
	vmSourceHyperV    = "hyperv"
	hypervServerType  = "Hyper-V host"
	hypervReadScript  = "Read-HyperVHost.ps1"
	hypervNetworkKind = "Hyper-V virtual switch"
	hypervReportLimit = 256 << 20
)

type hypervReport struct {
	Host     hypervHostReport     `json:"host"`
	Switches []hypervSwitchReport `json:"switches"`
	VMs      []hypervVMReport     `json:"vms"`
	Warnings []string             `json:"warnings"`
	// The other nodes of the host's failover cluster, each read with the
	// same account (2026-11-30, owner: "why is host 2 not showing?"), and
	// every clustered VM role with its owner node.
	Nodes      []hypervNodeReport      `json:"nodes"`
	ClusterVMs []hypervClusterVMReport `json:"clusterVMs"`
	// NodesRead is true once the script listed the cluster's nodes.
	NodesRead bool `json:"clusterNodesRead"`
}

type hypervNodeReport struct {
	Name      string               `json:"name"`
	State     string               `json:"state"`
	Addresses []string             `json:"addresses"`
	OK        bool                 `json:"ok"`
	Error     string               `json:"error"`
	Host      hypervHostReport     `json:"host"`
	Switches  []hypervSwitchReport `json:"switches"`
	VMs       []hypervVMReport     `json:"vms"`
}

type hypervClusterVMReport struct {
	Name      string `json:"name"`
	OwnerNode string `json:"ownerNode"`
	State     int    `json:"state"`
}

type hypervHostReport struct {
	Name         string `json:"name"`
	ComputerName string `json:"computerName"`
	IsLocal      bool   `json:"isLocal"`
	// ReachedAs is the name or address a cluster node answered on.
	ReachedAs   string               `json:"reachedAs"`
	Account     string               `json:"account"`
	DNSName     string               `json:"dnsName"`
	Domain      string               `json:"domain"`
	Cluster     string               `json:"cluster"`
	Vendor      string               `json:"vendor"`
	Model       string               `json:"model"`
	CPUModel    string               `json:"cpuModel"`
	CPUMhz      int                  `json:"cpuMhz"`
	Sockets     int                  `json:"sockets"`
	Cores       int                  `json:"cores"`
	Threads     int                  `json:"threads"`
	MemoryBytes int64                `json:"memoryBytes"`
	OSName      string               `json:"osName"`
	OSVersion   string               `json:"osVersion"`
	OSBuild     string               `json:"osBuild"`
	Volumes     []hypervVolumeReport `json:"volumes"`
	// Read only, for the host's Summary (Read-HyperVHost.ps1).
	SerialNumber     string   `json:"serialNumber"`
	BIOSVendor       string   `json:"biosVendor"`
	BIOSVersion      string   `json:"biosVersion"`
	BIOSDate         string   `json:"biosDate"`
	BootTime         string   `json:"bootTime"`
	ManagementIP     string   `json:"managementIp"`
	ManagementMask   string   `json:"managementMask"`
	DefaultGateway   string   `json:"defaultGateway"`
	DNSServers       []string `json:"dnsServers"`
	VMPath           string   `json:"vmPath"`
	VHDPath          string   `json:"vhdPath"`
	EnhancedSession  string   `json:"enhancedSession"`
	NUMASpanning     string   `json:"numaSpanning"`
	LiveMigration    string   `json:"liveMigration"`
	LiveMigrationMax int      `json:"liveMigrationMax"`
	// PhysicalNICs are the host's physical adapters with the switch each
	// belongs to (directly or through a team).
	PhysicalNICs []hypervPhysicalNICReport `json:"physicalNics"`
}

type hypervVolumeReport struct {
	Name          string `json:"name"`
	Label         string `json:"label"`
	FileSystem    string `json:"fileSystem"`
	CapacityBytes int64  `json:"capacityBytes"`
	FreeBytes     int64  `json:"freeBytes"`
}

type hypervSwitchReport struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Type is External, Internal or Private, from the switch's own ports;
	// empty in reads made before it was recorded.
	Type         string   `json:"type"`
	ManagementOS bool     `json:"managementOs"`
	Uplinks      []string `json:"uplinks"`
	Team         string   `json:"team"`
}

// hypervPhysicalNICReport is one physical adapter of the host.
type hypervPhysicalNICReport struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	MAC         string `json:"mac"`
	SpeedMb     int    `json:"speedMb"`
	Switch      string `json:"switch"`
}

type hypervVMReport struct {
	ID                 string                 `json:"id"`
	Name               string                 `json:"name"`
	EnabledState       int                    `json:"enabledState"`
	Generation         int                    `json:"generation"`
	Version            string                 `json:"version"`
	SecureBoot         bool                   `json:"secureBoot"`
	TPM                bool                   `json:"tpm"`
	Shielded           bool                   `json:"shielded"`
	CPUs               int                    `json:"cpus"`
	MemoryMB           int64                  `json:"memoryMB"`
	DynamicMemory      bool                   `json:"dynamicMemory"`
	MemoryLimitMB      int64                  `json:"memoryLimitMB"`
	Notes              string                 `json:"notes"`
	ConfigurationRoot  string                 `json:"configurationRoot"`
	BIOSGUID           string                 `json:"biosGuid"`
	BIOSSerial         string                 `json:"biosSerial"`
	GuestOS            string                 `json:"guestOs"`
	GuestOSVersion     string                 `json:"guestOsVersion"`
	GuestHostName      string                 `json:"guestHostName"`
	IntegrationVersion string                 `json:"integrationVersion"`
	Heartbeat          string                 `json:"heartbeat"`
	Checkpoints        []hypervCheckpointInfo `json:"checkpoints"`
	Disks              []hypervDiskReport     `json:"disks"`
	NICs               []hypervNICReport      `json:"nics"`
	Media              []string               `json:"media"`
}

type hypervCheckpointInfo struct {
	Name    string `json:"name"`
	Created string `json:"created"`
	Type    string `json:"type"`
}

type hypervDiskReport struct {
	Path             string `json:"path"`
	Controller       string `json:"controller"`
	ControllerNumber string `json:"controllerNumber"`
	Location         string `json:"location"`
	Shared           bool   `json:"shared"`
	Passthrough      bool   `json:"passthrough"`
	HostDisk         string `json:"hostDisk"`
	Format           string `json:"format"`
	Type             string `json:"type"`
	MaxInternalSize  int64  `json:"maxInternalSize"`
	FileSize         int64  `json:"fileSize"`
	ParentPath       string `json:"parentPath"`
	Error            string `json:"error"`
}

type hypervNICReport struct {
	Name      string   `json:"name"`
	MAC       string   `json:"mac"`
	StaticMAC bool     `json:"staticMac"`
	Legacy    bool     `json:"legacy"`
	Switch    string   `json:"switch"`
	Connected bool     `json:"connected"`
	VLAN      int      `json:"vlan"`
	Addresses []string `json:"addresses"`
	// Subnets holds each address's mask (dotted for IPv4), in the same order.
	Subnets []string `json:"subnets,omitempty"`
	// Gateways and DNS lists the guest reports through Hyper-V's data
	// exchange (Msvm_GuestNetworkAdapterConfiguration).
	Gateways   []string `json:"gateways,omitempty"`
	DNS        []string `json:"dns,omitempty"`
	DHCP       bool     `json:"dhcp"`
	GuestKnown bool     `json:"guestKnown"`
}

// hypervPowerState maps Msvm_ComputerSystem.EnabledState to the vSphere
// names the rest of the application uses.
func hypervPowerState(state int) string {
	switch state {
	case 2, 10: // Enabled, Starting/Resetting
		return "poweredOn"
	case 3: // Disabled
		return "poweredOff"
	case 6, 9, 32768, 32769, 32776, 32777: // Saved, Paused and their transitions
		return "suspended"
	}
	return "unknown"
}

// hypervMAC formats Hyper-V's bare 12-digit MAC with colons.
func hypervMAC(value string) string {
	value = strings.ToLower(strings.NewReplacer("-", "", ":", "").Replace(strings.TrimSpace(value)))
	if len(value) != 12 {
		return value
	}
	parts := make([]string, 6)
	for index := range parts {
		parts[index] = value[index*2 : index*2+2]
	}
	return strings.Join(parts, ":")
}

// hypervVolumeFor names the host volume (or SMB share) that holds a path,
// which stands in for a datastore.
func hypervVolumeFor(path string, volumes []hypervVolumeReport) string {
	clean := strings.TrimRight(strings.ReplaceAll(path, "/", `\`), `\`)
	if strings.HasPrefix(clean, `\\`) {
		parts := strings.SplitN(strings.TrimPrefix(clean, `\\`), `\`, 3)
		if len(parts) >= 2 {
			return `\\` + parts[0] + `\` + parts[1]
		}
		return clean
	}
	best := ""
	for _, volume := range volumes {
		name := strings.TrimRight(volume.Name, `\`)
		if name == "" {
			continue
		}
		lower, prefix := strings.ToLower(clean), strings.ToLower(name)
		if (lower == prefix || strings.HasPrefix(lower, prefix+`\`)) && len(name) > len(best) {
			best = name
		}
	}
	if best != "" {
		return best
	}
	if len(clean) >= 2 && clean[1] == ':' {
		return strings.ToUpper(clean[:2])
	}
	return ""
}

// hypervReachablePath gives the path this computer opens a host's disk
// through: the path itself on the host, the administrative share
// \\host\D$\... from elsewhere, or the SMB path unchanged.
func hypervReachablePath(path, host string, local bool) string {
	path = strings.TrimSpace(path)
	if path == "" || local || strings.HasPrefix(path, `\\`) {
		return path
	}
	if len(path) >= 3 && path[1] == ':' && (path[2] == '\\' || path[2] == '/') {
		drive := strings.ToUpper(path[:1])
		if drive[0] >= 'A' && drive[0] <= 'Z' {
			return `\\` + host + `\` + drive + `$\` + strings.ReplaceAll(path[3:], "/", `\`)
		}
	}
	return path
}

func hypervDiskProvisioning(disk hypervDiskReport) string {
	switch disk.Type {
	case "2":
		return "fixed"
	case "3":
		return "dynamic"
	case "4":
		return "differencing"
	}
	return ""
}

func hypervDiskLabel(disk hypervDiskReport, index int) string {
	if disk.Controller == "" {
		return fmt.Sprintf("Hard drive %d", index+1)
	}
	label := "Hard drive on " + disk.Controller + " controller"
	if disk.ControllerNumber != "" {
		label += " " + disk.ControllerNumber
	}
	if disk.Location != "" {
		label += " location " + disk.Location
	}
	return label
}

func hypervAtoi(value string) int {
	number := 0
	fmt.Sscanf(strings.TrimSpace(value), "%d", &number)
	return number
}

// hypervInventoryFromReport converts the script's report. local is true
// when the host read was asked for as this computer, so disk paths open
// directly; otherwise they open through administrative shares. A cluster
// member's report also holds the cluster's other nodes, each a host of the
// same cluster; a node that could not be read is listed with why.
func hypervInventoryFromReport(report hypervReport, local bool, now time.Time, version string) *vmInventory {
	host := report.Host
	server := vmNonEmpty(strings.TrimSpace(host.Name), "Hyper-V host")
	dcName := server
	inventory := &vmInventory{
		Schema:      1,
		Server:      server,
		ServerType:  hypervServerType,
		Product:     vmNonEmpty(host.OSName, "Microsoft Hyper-V"),
		APIVersion:  host.OSVersion,
		Build:       host.OSBuild,
		CollectedAt: now.UTC(),
		CollectedBy: host.Account,
		Datacenters: []string{dcName},
		Clusters:    []vmCluster{},
		Datastores:  []vmDatastore{},
		Networks:    []vmNetwork{},
		VMs:         []vmMachine{},
		Warnings:    append([]string{}, report.Warnings...),
		AppVersion:  version,
	}
	type hostPart struct {
		host     hypervHostReport
		switches []hypervSwitchReport
		vms      []hypervVMReport
		local    bool
	}
	parts := []hostPart{{host: host, switches: report.Switches, vms: report.VMs, local: local || host.IsLocal}}
	failed := []hypervNodeReport{}
	for _, node := range report.Nodes {
		if !node.OK {
			failed = append(failed, node)
			continue
		}
		parts = append(parts, hostPart{host: node.Host, switches: node.Switches, vms: node.VMs, local: node.Host.IsLocal})
	}
	multi := len(parts) > 1 || len(failed) > 0
	// The name each host is listed under: its own computer name when the
	// read was by address or by the cluster's name, so every node shows as
	// itself, not as the address typed.
	nameOf := func(h hypervHostReport) string {
		if multi || host.Cluster != "" {
			return vmNonEmpty(strings.TrimSpace(h.ComputerName), vmNonEmpty(strings.TrimSpace(h.Name), "Hyper-V host"))
		}
		return vmNonEmpty(strings.TrimSpace(h.Name), "Hyper-V host")
	}
	if host.Cluster != "" {
		cluster := vmCluster{Name: host.Cluster, Datacenter: dcName}
		for _, part := range parts {
			cluster.Hosts++
			cluster.CPUCores += part.host.Cores
			cluster.MemoryBytes += part.host.MemoryBytes
		}
		cluster.Hosts += len(failed)
		inventory.Clusters = append(inventory.Clusters, cluster)
	}

	datastores := map[string]*vmDatastore{}
	datastoreOrder := []string{}
	// A volume that is not shared (C:, D:) is named after its host when more
	// than one host is read, so two nodes' C: drives stay apart.
	storeName := func(name string) string { return name }
	addDatastore := func(name, owner string, volumes []hypervVolumeReport) *vmDatastore {
		key := strings.ToLower(name)
		if existing, ok := datastores[key]; ok {
			if !vmContainsFold(existing.Hosts, owner) {
				existing.Hosts = append(existing.Hosts, owner)
			}
			return existing
		}
		store := &vmDatastore{Name: name, Datacenter: dcName, Type: "SMB", Accessible: true, Shared: true, Hosts: []string{owner}}
		volume := strings.TrimSuffix(name, " on "+owner)
		for _, candidate := range volumes {
			if strings.EqualFold(strings.TrimRight(candidate.Name, `\`), volume) {
				store.Type = vmNonEmpty(candidate.FileSystem, "Volume")
				store.CapacityBytes, store.FreeBytes = candidate.CapacityBytes, candidate.FreeBytes
				store.Shared = strings.Contains(strings.ToLower(volume), `\clusterstorage\`)
				if store.Shared {
					store.Type = "CSV"
				}
			}
		}
		datastores[key] = store
		datastoreOrder = append(datastoreOrder, key)
		return store
	}
	networks := map[string]*vmNetwork{}
	networkOrder := []string{}
	addNetwork := func(name string, vlan int, owner string) *vmNetwork {
		label := name
		if vlan > 0 {
			label = fmt.Sprintf("%s (VLAN %d)", name, vlan)
		}
		key := strings.ToLower(label)
		if existing, ok := networks[key]; ok {
			return existing
		}
		network := &vmNetwork{Name: label, Datacenter: dcName, Kind: hypervNetworkKind, Switch: name}
		if vlan > 0 {
			network.VLAN = fmt.Sprint(vlan)
		}
		networks[key] = network
		networkOrder = append(networkOrder, key)
		return network
	}
	for _, part := range parts {
		host := part.host
		hostName := nameOf(host)
		partLocal := part.local
		// Disks of a remote host open through that host's administrative
		// shares, by the name it was reached under.
		// A cluster's own name or address moves between nodes, so each
		// node is reached by its own name, or the address it answered on.
		reach := vmNonEmpty(strings.TrimSpace(host.ReachedAs), vmNonEmpty(strings.TrimSpace(host.Name), hostName))
		if host.Cluster != "" {
			reach = vmNonEmpty(strings.TrimSpace(host.ReachedAs), hostName)
		}
		if multi {
			storeName = func(name string) string {
				if name == "" || strings.HasPrefix(name, `\\`) || strings.Contains(strings.ToLower(name), `\clusterstorage\`) {
					return name
				}
				return name + " on " + hostName
			}
		}
		inventory.Hosts = append(inventory.Hosts, vmHost{
			Name: hostName, Datacenter: dcName, Cluster: host.Cluster, Vendor: host.Vendor, Model: host.Model, CPUModel: host.CPUModel,
			Sockets: host.Sockets, Cores: host.Cores, Threads: host.Threads, CPUMhz: host.CPUMhz, MemoryBytes: host.MemoryBytes,
			Version: vmNonEmpty(host.OSName, "Windows"), Build: host.OSBuild, ConnectionState: "connected", PowerState: "poweredOn", VMCount: len(part.vms),
			Details: hypervHostDetailsWith(host, part.switches), Reach: reach,
		})
		for _, sw := range part.switches {
			if strings.TrimSpace(sw.Name) != "" {
				addNetwork(sw.Name, 0, hostName)
			}
		}
		for _, source := range part.vms {
			vm := vmMachine{
				Name: vmNonEmpty(source.Name, source.ID), ID: source.ID, InstanceUUID: source.ID,
				BIOSUUID: strings.Trim(source.BIOSGUID, "{}"), BIOSSerial: source.BIOSSerial,
				Datacenter: dcName, Cluster: host.Cluster, Host: hostName,
				PowerState: hypervPowerState(source.EnabledState), GuestOS: source.GuestOS, GuestOSRunning: source.GuestOS,
				GuestHostName: source.GuestHostName, CPUs: source.CPUs, CoresPerSocket: 0, MemoryMB: source.MemoryMB,
				SecureBoot: source.SecureBoot, VTPM: source.TPM, Encrypted: source.Shielded,
				Disks: []vmDisk{}, NICs: []vmNIC{}, Snapshots: []vmSnapshot{}, ConnectedMedia: []string{}, Passthrough: []string{}, GuestDisks: []vmGuestDisk{},
				Source: vmSourceHyperV, Generation: source.Generation, ConfigVersion: source.Version,
				IntegrationServices: source.Heartbeat, IntegrationVersion: source.IntegrationVersion, DynamicMemory: source.DynamicMemory,
			}
			if source.Generation >= 2 {
				vm.Firmware = "efi"
			} else {
				vm.Firmware = "bios"
			}
			if source.Version != "" {
				vm.HardwareVersion = "Hyper-V " + source.Version
			}
			if strings.Contains(strings.ToLower(source.GuestOS), "windows") && strings.HasPrefix(source.GuestOSVersion, "6.") {
				vm.GuestID = "windows"
			}
			bootSet := false
			for index, disk := range source.Disks {
				entry := vmDisk{
					Label: hypervDiskLabel(disk, index), Controller: disk.Controller, Bus: hypervAtoi(disk.ControllerNumber), Unit: hypervAtoi(disk.Location),
					CapacityBytes: disk.MaxInternalSize, File: disk.Path, Provisioning: hypervDiskProvisioning(disk), Mode: "persistent", Sharing: "sharingNone",
				}
				if disk.Passthrough {
					entry.RDM = "physical"
					entry.Label += " (pass-through disk " + vmNonEmpty(disk.HostDisk, "of the host") + ")"
				} else {
					entry.Datastore = storeName(hypervVolumeFor(disk.Path, host.Volumes))
					entry.LocalPath = hypervReachablePath(disk.Path, reach, partLocal)
					entry.ParentPath = disk.ParentPath
					entry.Format = strings.TrimPrefix(strings.ToLower(filepath.Ext(strings.ReplaceAll(disk.Path, `\`, "/"))), ".")
				}
				if disk.Shared {
					entry.Sharing = "sharingMultiWriter"
				}
				if disk.Error != "" {
					inventory.Warnings = append(inventory.Warnings, source.Name+": "+disk.Path+": "+disk.Error)
				}
				if !bootSet && ((source.Generation < 2 && strings.EqualFold(disk.Controller, "IDE")) || source.Generation >= 2) {
					entry.BootCandidate, bootSet = true, true
				}
				if entry.Datastore != "" {
					store := addDatastore(entry.Datastore, hostName, host.Volumes)
					store.ProvisionedBytes += disk.MaxInternalSize
				}
				vm.ProvisionedBytes += disk.MaxInternalSize
				vm.UsedBytes += disk.FileSize
				vm.Disks = append(vm.Disks, entry)
			}
			if !bootSet && len(vm.Disks) > 0 {
				vm.Disks[0].BootCandidate = true
			}
			counted := map[string]bool{}
			for _, disk := range vm.Disks {
				if disk.Datastore != "" && !counted[strings.ToLower(disk.Datastore)] {
					counted[strings.ToLower(disk.Datastore)] = true
					datastores[strings.ToLower(disk.Datastore)].VMCount++
				}
			}
			seenNetworks := map[string]bool{}
			for index, nic := range source.NICs {
				adapter := vmNonEmpty(nic.Name, fmt.Sprintf("Network adapter %d", index+1))
				kind := "Synthetic"
				if nic.Legacy {
					kind = "Legacy (emulated)"
				}
				entry := vmNIC{Label: adapter, AdapterType: kind, MAC: hypervMAC(nic.MAC), ManualMAC: nic.StaticMAC, Connected: nic.Connected && nic.Switch != "",
					IPAddresses: hypervAddressList(nic), Static: nic.GuestKnown && !nic.DHCP, GuestKnown: nic.GuestKnown}
				hypervNoteGuestSettings(&entry, nic)
				if nic.Switch != "" {
					network := addNetwork(nic.Switch, nic.VLAN, hostName)
					entry.Network = network.Name
					if !seenNetworks[strings.ToLower(network.Name)] {
						seenNetworks[strings.ToLower(network.Name)] = true
						network.VMCount++
					}
				}
				if vm.IPAddress == "" {
					for _, address := range nic.Addresses {
						if !strings.Contains(address, ":") {
							vm.IPAddress = address
							break
						}
					}
				}
				vm.NICs = append(vm.NICs, entry)
			}
			for _, checkpoint := range source.Checkpoints {
				created, _ := time.Parse(time.RFC3339Nano, checkpoint.Created)
				vm.Snapshots = append(vm.Snapshots, vmSnapshot{Name: checkpoint.Name, Created: created})
			}
			sort.SliceStable(vm.Snapshots, func(i, j int) bool { return vm.Snapshots[i].Created.Before(vm.Snapshots[j].Created) })
			for index := range vm.Snapshots {
				vm.Snapshots[index].Depth = index + 1
			}
			vm.ConnectedMedia = append(vm.ConnectedMedia, source.Media...)
			inventory.VMs = append(inventory.VMs, vm)
		}
	}
	for _, node := range failed {
		state := "notResponding"
		if node.State == "down" {
			state = "disconnected"
		}
		inventory.Hosts = append(inventory.Hosts, vmHost{Name: vmNonEmpty(node.Name, "Cluster node"), Datacenter: dcName, Cluster: host.Cluster, Version: "Windows",
			ConnectionState: state, PowerState: "unknown", ReadError: vmNonEmpty(node.Error, "It could not be read."), Addresses: node.Addresses})
		owned := []string{}
		for _, vm := range report.ClusterVMs {
			if hypervSameHost(vm.OwnerNode, node.Name) {
				owned = append(owned, vm.Name)
			}
		}
		if len(owned) > 0 {
			sort.Strings(owned)
			inventory.Warnings = append(inventory.Warnings, fmt.Sprintf("%s owns %s, which are not listed until it is read.", node.Name, strings.Join(owned, ", ")))
		}
	}
	if host.Cluster != "" && !report.NodesRead {
		// A read made with -SkipClusterNodes, or by a version that read
		// only one node.
		inventory.Warnings = append(inventory.Warnings, hypervOneNodeWarning(host.Cluster))
	}
	sort.SliceStable(inventory.VMs, func(i, j int) bool {
		return strings.ToLower(inventory.VMs[i].Name) < strings.ToLower(inventory.VMs[j].Name)
	})
	for _, key := range datastoreOrder {
		inventory.Datastores = append(inventory.Datastores, *datastores[key])
	}
	for _, key := range networkOrder {
		inventory.Networks = append(inventory.Networks, *networks[key])
	}
	assessInventory(inventory, now)
	return inventory
}

// parseHypervResult reads the script's result envelope.
func parseHypervResult(data []byte) (*hypervReport, error) {
	var envelope struct {
		OK     bool            `json:"ok"`
		Error  string          `json:"error"`
		Result json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), &envelope); err != nil {
		return nil, fmt.Errorf("the Hyper-V host's report could not be read: %v", err)
	}
	if !envelope.OK {
		return nil, fmt.Errorf("%s", vmNonEmpty(envelope.Error, "The Hyper-V host could not be read."))
	}
	var report hypervReport
	if err := json.Unmarshal(envelope.Result, &report); err != nil {
		return nil, fmt.Errorf("the Hyper-V host's report could not be read: %v", err)
	}
	return &report, nil
}

// hypervAddressList pairs each guest address with its subnet so the
// inventory shows it with its mask, as VMware's does (netmask.go).
func hypervAddressList(nic hypervNICReport) []string {
	out := make([]string, 0, len(nic.Addresses))
	for i, address := range nic.Addresses {
		mask := ""
		if i < len(nic.Subnets) {
			mask = nic.Subnets[i]
		}
		out = append(out, ipCIDRText(address, mask))
	}
	return out
}

// hypervNoteGuestSettings fills what the guest reported about an adapter's
// settings (2026-11-29, coordinator for the owner: no-touch moves carry the
// IP settings of Hyper-V VMs too), so vmGuestCaptureFromInventory can record
// them without running anything in the VM. Hyper-V does not say how an
// address was set, so only IPv4 addresses of an adapter with DHCP off count
// as static: an IPv6 address may come from router advertisements and is left
// to the new adapter. Gateways and DNS servers are kept the same way.
func hypervNoteGuestSettings(entry *vmNIC, nic hypervNICReport) {
	if !nic.GuestKnown {
		return
	}
	entry.MACInGuest = hypervMAC(nic.MAC)
	entry.DHCP = nic.DHCP
	if nic.DHCP {
		return
	}
	for _, text := range hypervAddressList(nic) {
		ip, _, err := net.ParseCIDR(text)
		if err != nil || ip.To4() == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
			continue
		}
		entry.StaticAddresses = append(entry.StaticAddresses, text)
	}
	for _, hop := range nic.Gateways {
		if ip := net.ParseIP(strings.TrimSpace(hop)); ip != nil && ip.To4() != nil && !ip.IsUnspecified() {
			entry.Gateways = append(entry.Gateways, ip.String())
		}
	}
	for _, server := range nic.DNS {
		if ip := net.ParseIP(strings.TrimSpace(server)); ip != nil && ip.To4() != nil && !ip.IsUnspecified() {
			entry.DNSServers = append(entry.DNSServers, ip.String())
		}
	}
}

// hypervHostDetails gives a Hyper-V host the same Summary facts an ESXi host
// has: firmware, last boot, the management address (address/prefix, shown
// with its dotted mask) and the host's Hyper-V settings.
// hypervHostDetailsWith adds the host's switches (type, uplinks, team) and
// physical adapters to its details, so a recorded host prefills Build
// Hyper-V hosts' switches and adapters.
func hypervHostDetailsWith(host hypervHostReport, switches []hypervSwitchReport) *vmHostDetails {
	details := hypervHostDetails(host)
	nics := []vmHostNIC{}
	for _, nic := range host.PhysicalNICs {
		name := strings.TrimSpace(nic.Name)
		if name == "" {
			continue
		}
		mac := ""
		if hex := strings.ToUpper(strings.Map(func(r rune) rune {
			if strings.ContainsRune("0123456789abcdefABCDEF", r) {
				return r
			}
			return -1
		}, nic.MAC)); len(hex) == 12 {
			parts := []string{}
			for i := 0; i < 12; i += 2 {
				parts = append(parts, hex[i:i+2])
			}
			mac = strings.Join(parts, ":")
		}
		nics = append(nics, vmHostNIC{Device: name, Driver: strings.TrimSpace(nic.Description), MAC: mac, SpeedMb: nic.SpeedMb, Duplex: true, Switch: strings.TrimSpace(nic.Switch)})
	}
	typed := []vmHostSwitch{}
	for _, sw := range switches {
		if strings.TrimSpace(sw.Name) == "" || sw.Type == "" {
			continue
		}
		uplinks := []string{}
		for _, uplink := range sw.Uplinks {
			if strings.TrimSpace(uplink) != "" {
				uplinks = append(uplinks, strings.TrimSpace(uplink))
			}
		}
		kind := sw.Type
		if sw.Team != "" {
			kind += ", team " + sw.Team
		}
		if sw.ManagementOS {
			kind += ", shared with the host"
		}
		typed = append(typed, vmHostSwitch{Name: strings.TrimSpace(sw.Name), Kind: kind, Uplinks: uplinks, Portgroups: []string{}})
	}
	if len(nics) == 0 && len(typed) == 0 {
		return details
	}
	if details == nil {
		details = &vmHostDetails{}
	}
	details.PhysicalNICs = nics
	details.Switches = typed
	return details
}

// hypervSwitchType is External, Internal or Private from a recorded
// switch's kind text (hypervHostDetailsWith), or "" when unknown.
func hypervSwitchType(kind string) string {
	for _, t := range []string{"External", "Internal", "Private"} {
		if strings.HasPrefix(kind, t) {
			return t
		}
	}
	return ""
}

func hypervHostDetails(host hypervHostReport) *vmHostDetails {
	details := &vmHostDetails{
		SerialNumber: strings.TrimSpace(host.SerialNumber), BIOSVendor: strings.TrimSpace(host.BIOSVendor), BIOSVersion: strings.TrimSpace(host.BIOSVersion), BIOSDate: host.BIOSDate,
		BootTime: host.BootTime, HostName: host.DNSName, Domain: host.Domain, DefaultGateway: host.DefaultGateway, DNSServers: host.DNSServers,
	}
	if ip := strings.TrimSpace(host.ManagementIP); ip != "" {
		details.ManagementIP = ip
		if prefix, ok := hypervMaskPrefix(host.ManagementMask); ok {
			details.ManagementIP = ip + "/" + strconv.Itoa(prefix)
		}
	}
	settings := &vmHostHyperV{VMPath: host.VMPath, VHDPath: host.VHDPath, EnhancedSession: hypervOnOff(host.EnhancedSession), NUMASpanning: hypervOnOff(host.NUMASpanning), LiveMigration: hypervOnOff(host.LiveMigration), LiveMigrationMax: host.LiveMigrationMax}
	if *settings != (vmHostHyperV{}) {
		details.HyperV = settings
	}
	if details.SerialNumber == "" && details.BIOSVersion == "" && details.BootTime == "" && details.ManagementIP == "" && details.HyperV == nil {
		return nil
	}
	return details
}

func hypervOnOff(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true":
		return "On"
	case "false":
		return "Off"
	}
	return ""
}

// hypervMaskPrefix turns a dotted IPv4 mask into its prefix length; a mask
// whose bits are not contiguous is refused.
func hypervMaskPrefix(mask string) (int, bool) {
	ip := net.ParseIP(strings.TrimSpace(mask)).To4()
	if ip == nil {
		return 0, false
	}
	ones, bits := net.IPMask(ip).Size()
	if bits == 0 {
		return 0, false
	}
	return ones, true
}

// hypervSameHost compares two names of a Hyper-V host, full or short.
func hypervSameHost(a, b string) bool {
	if strings.EqualFold(a, b) {
		return true
	}
	if strings.Trim(a, "0123456789.") == "" || strings.Trim(b, "0123456789.") == "" {
		return false
	}
	return strings.EqualFold(strings.SplitN(a, ".", 2)[0], strings.SplitN(b, ".", 2)[0])
}

func vmContainsFold(list []string, value string) bool {
	for _, item := range list {
		if strings.EqualFold(item, value) {
			return true
		}
	}
	return false
}

// hypervHostOf names the Hyper-V computer that runs a VM of an inventory:
// its node, reached as the read reached it, or the inventory's server for
// an inventory read before nodes were read one by one.
func hypervHostOf(inventory *vmInventory, vm vmMachine) string {
	if inventory == nil {
		return vm.Host
	}
	for _, host := range inventory.Hosts {
		if strings.EqualFold(host.Name, vm.Host) && host.Name != "" {
			return vmNonEmpty(host.Reach, host.Name)
		}
	}
	return vmNonEmpty(vm.Host, inventory.Server)
}

// hypervSourceHost is the Hyper-V computer of a recorded source VM: its
// node when recorded, else the server it was read from.
func hypervSourceHost(server, host string) string {
	return vmNonEmpty(strings.TrimSpace(host), server)
}

// hypervOneNodeWarning is the warning of a read of one cluster node.
func hypervOneNodeWarning(cluster string) string {
	return "This host is a member of failover cluster " + cluster + ". Only its own VMs were read; read it again with Read every node of its cluster ticked to see every VM."
}

// hypervUpdateOldWarnings rewords the one-node warning of an inventory read
// before every node of a cluster was read (3.4.0 and older), so a saved
// inventory opened again says how to read the whole cluster.
func hypervUpdateOldWarnings(inventory *vmInventory) {
	if inventory == nil || inventory.ServerType != hypervServerType {
		return
	}
	const old = ". Only its own VMs were read; read each cluster node to see every VM."
	for i, warning := range inventory.Warnings {
		if strings.HasSuffix(warning, old) && strings.HasPrefix(warning, "This host is a member of failover cluster ") {
			cluster := strings.TrimSuffix(strings.TrimPrefix(warning, "This host is a member of failover cluster "), old)
			inventory.Warnings[i] = hypervOneNodeWarning(cluster)
		}
	}
}
