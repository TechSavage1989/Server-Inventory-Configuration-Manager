package main

// Validation of a Hyper-V build plan, the ordered steps and the PowerShell
// each step runs (see hvbuild.go).

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	hvBuildMaxNodes = 16
	// hvBuildHere is the step target meaning this computer (the admin
	// computer running the application).
	hvBuildHere = ""
)

// Where a step runs.
const (
	hvWhereEach    = "each"    // every node, through PowerShell remoting
	hvWhereFirst   = "first"   // the first node only
	hvWhereHere    = "here"    // this computer, with the signed-in account
	hvWhereRestart = "restart" // nodes that wait for a restart
)

type hvBuildStepInfo struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Where  string `json:"where"`
	// Missing says what the plan still needs before the step can run.
	Missing string `json:"missing"`
	// Depends lists the earlier steps this one needs applied first; the
	// page shows "Waits for step N" while one of them is not done.
	Depends []string `json:"depends,omitempty"`
}

// hvBuildCheckIPv4CIDR checks "10.0.0.11/24".
func hvBuildCheckIPv4CIDR(value string) (string, error) {
	// The mask may be typed in full or as a prefix length (parseIPv4WithMask);
	// the plan keeps address/prefix.
	value = strings.TrimSpace(value)
	address, ones, err := parseIPv4WithMask(value)
	if err != nil {
		return "", err
	}
	ip := net.ParseIP(address)
	network := ip.Mask(net.CIDRMask(ones, 32))
	if ones < 8 || ones > 30 || ip.Equal(network) {
		return "", fmt.Errorf("%q is not a usable host address", value)
	}
	return ip.To4().String() + "/" + strconv.Itoa(ones), nil
}

func hvBuildCheckIPv4(value string) (string, error) {
	ip := net.ParseIP(strings.TrimSpace(value))
	if ip == nil || ip.To4() == nil || ip.IsUnspecified() || ip.IsLoopback() {
		return "", fmt.Errorf("%q is not an IPv4 address", value)
	}
	return ip.To4().String(), nil
}

// hvBuildCheckPortal checks address:port (port defaults to 3260).
func hvBuildCheckPortal(value string) (string, error) {
	value = strings.TrimSpace(value)
	host, port := value, "3260"
	if index := strings.LastIndex(value, ":"); index > 0 {
		host, port = value[:index], value[index+1:]
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return "", fmt.Errorf("the iSCSI portal %q has no valid port", value)
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.To4() == nil {
			return "", fmt.Errorf("type the iSCSI portal %q as an IPv4 address or a DNS name", value)
		}
		host = ip.To4().String()
	} else if !hvRemoteNodePattern.MatchString(host) {
		return "", fmt.Errorf("the iSCSI portal %q is not an address or DNS name", value)
	}
	return host + ":" + strconv.Itoa(number), nil
}

func hvBuildSplitPortal(portal string) (string, int) {
	index := strings.LastIndex(portal, ":")
	number, _ := strconv.Atoi(portal[index+1:])
	return portal[:index], number
}

func hvBuildCheckVLAN(value, what string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	if hvBuildVLAN(value) == "" {
		return "", fmt.Errorf("%s: VLAN %q must be a number from 1 to 4094", what, value)
	}
	return hvBuildVLAN(value), nil
}

// hvBuildCheckPlan checks every value of a plan that is being saved. Missing
// values are allowed while the plan is drafted (hvBuildSteps says what each
// step still needs); values that are present must be valid.
func hvBuildCheckPlan(plan hvBuildPlan) (hvBuildPlan, error) {
	plan.Schema = hvBuildSchema
	plan.Name = strings.TrimSpace(plan.Name)
	if !hvBuildNamePattern.MatchString(plan.Name) {
		return plan, errors.New("give the plan a name (letters, digits, spaces, . _ - and parentheses)")
	}
	if len(plan.Nodes) == 0 || len(plan.Nodes) > hvBuildMaxNodes {
		return plan, fmt.Errorf("a plan has 1 to %d nodes", hvBuildMaxNodes)
	}
	switchNames := map[string]bool{}
	for index := range plan.Switches {
		sw := &plan.Switches[index]
		sw.Name = strings.TrimSpace(sw.Name)
		if !hvBuildNamePattern.MatchString(sw.Name) {
			return plan, fmt.Errorf("switch name %q is not valid", sw.Name)
		}
		if switchNames[strings.ToLower(sw.Name)] {
			return plan, fmt.Errorf("two switches are named %s", sw.Name)
		}
		switchNames[strings.ToLower(sw.Name)] = true
		var err error
		if sw.ManagementVLAN, err = hvBuildCheckVLAN(sw.ManagementVLAN, sw.Name+" management"); err != nil {
			return plan, err
		}
		if sw.ManagementVLAN != "" && !sw.ManagementOS {
			sw.ManagementVLAN = ""
		}
		if sw.SourceVLAN, err = hvBuildCheckVLAN(sw.SourceVLAN, sw.Name); err != nil {
			sw.SourceVLAN = ""
		}
		speeds := []int{}
		for _, speed := range sw.UplinkSpeedsMb {
			if speed > 0 && speed <= 1000000 && len(speeds) < 16 {
				speeds = append(speeds, speed)
			}
		}
		sw.UplinkSpeedsMb = speeds
		if sw.LoadBalancing != "Dynamic" {
			sw.LoadBalancing = "HyperVPort"
		}
		if sw.MTU != 9000 {
			sw.MTU = 1500
		}
	}
	if len(plan.Switches) == 0 {
		return plan, errors.New("a Hyper-V host needs at least one virtual switch")
	}
	nicNames := map[string]bool{}
	physicalNICs := map[string]bool{}
	for index := range plan.HostNICs {
		nic := &plan.HostNICs[index]
		nic.Name = strings.TrimSpace(nic.Name)
		if !hvBuildNamePattern.MatchString(nic.Name) {
			return plan, fmt.Errorf("host adapter name %q is not valid", nic.Name)
		}
		if nicNames[strings.ToLower(nic.Name)] || switchNames[strings.ToLower(nic.Name)] {
			return plan, fmt.Errorf("the name %s is used twice; each switch and host adapter needs its own name", nic.Name)
		}
		nicNames[strings.ToLower(nic.Name)] = true
		nic.Switch = strings.TrimSpace(nic.Switch)
		if nic.Switch == "" {
			physicalNICs[strings.ToLower(nic.Name)] = true
			if strings.TrimSpace(nic.VLAN) != "" {
				return plan, fmt.Errorf("host adapter %s is a physical adapter, so it takes no VLAN here: set the VLAN on its switch port", nic.Name)
			}
		} else if !switchNames[strings.ToLower(nic.Switch)] {
			return plan, fmt.Errorf("host adapter %s is on a switch the plan does not have", nic.Name)
		}
		if nic.Role != "livemigration" && nic.Role != "cluster" && nic.Role != "storage" {
			return plan, fmt.Errorf("host adapter %s needs a role: live migration, cluster or storage", nic.Name)
		}
		var err error
		if nic.VLAN, err = hvBuildCheckVLAN(nic.VLAN, nic.Name); err != nil {
			return plan, err
		}
	}
	nodeNames := map[string]bool{}
	for index := range plan.Nodes {
		node := &plan.Nodes[index]
		node.Name = strings.TrimSpace(node.Name)
		if node.Name != "" {
			if !hvRemoteNodePattern.MatchString(node.Name) {
				return plan, fmt.Errorf("node name %q is not a valid computer or DNS name", node.Name)
			}
			short := strings.ToLower(strings.SplitN(node.Name, ".", 2)[0])
			if nodeNames[short] {
				return plan, fmt.Errorf("node %s is listed twice", node.Name)
			}
			nodeNames[short] = true
		}
		used := map[string]string{}
		clean := map[string][]string{}
		for name, adapters := range node.Switches {
			if !switchNames[strings.ToLower(name)] {
				continue
			}
			list := []string{}
			for _, adapter := range adapters {
				adapter = strings.TrimSpace(adapter)
				if adapter == "" {
					continue
				}
				if !hvBuildAdapterPattern.MatchString(adapter) {
					return plan, fmt.Errorf("adapter name %q on %s is not valid", adapter, hvBuildNodeLabel(*node, index))
				}
				if owner, ok := used[strings.ToLower(adapter)]; ok {
					return plan, fmt.Errorf("adapter %s on %s is chosen for both %s and %s", adapter, hvBuildNodeLabel(*node, index), owner, name)
				}
				used[strings.ToLower(adapter)] = name
				list = append(list, adapter)
			}
			clean[name] = list
		}
		node.Switches = clean
		hostAdapters := map[string]string{}
		for name, adapter := range node.HostAdapters {
			adapter = strings.TrimSpace(adapter)
			if !physicalNICs[strings.ToLower(name)] || adapter == "" {
				continue
			}
			if !hvBuildAdapterPattern.MatchString(adapter) {
				return plan, fmt.Errorf("adapter name %q on %s is not valid", adapter, hvBuildNodeLabel(*node, index))
			}
			if owner, ok := used[strings.ToLower(adapter)]; ok {
				return plan, fmt.Errorf("adapter %s on %s is chosen for both %s and %s", adapter, hvBuildNodeLabel(*node, index), owner, name)
			}
			used[strings.ToLower(adapter)] = name
			hostAdapters[name] = adapter
		}
		node.HostAdapters = nil
		if len(hostAdapters) > 0 {
			node.HostAdapters = hostAdapters
		}
		ips := map[string]string{}
		for name, value := range node.HostIPs {
			if !nicNames[strings.ToLower(name)] || strings.TrimSpace(value) == "" {
				continue
			}
			ip, err := hvBuildCheckIPv4CIDR(value)
			if err != nil {
				return plan, fmt.Errorf("%s on %s: %v", name, hvBuildNodeLabel(*node, index), err)
			}
			ips[name] = ip
		}
		node.HostIPs = ips
		nics := map[string][]hvBuildSourceNIC{}
		for name, list := range node.SourceNICs {
			if !switchNames[strings.ToLower(name)] {
				continue
			}
			clean := []hvBuildSourceNIC{}
			for _, nic := range list {
				if len(clean) < 32 && hvBuildMACPattern.MatchString(nic.MAC) && len(nic.Device) <= 64 && hvBuildAdapterPattern.MatchString(vmNonEmpty(nic.Device, "x")) {
					nic.MAC = hvBuildNormalMAC(nic.MAC)
					clean = append(clean, nic)
				}
			}
			nics[name] = clean
		}
		node.SourceNICs = nics
		if net.ParseIP(node.ManagementIP) == nil {
			node.ManagementIP = ""
		}
		storage := []hvBuildNodeNIC{}
		for _, nic := range node.Storage {
			nic.Adapter = strings.TrimSpace(nic.Adapter)
			if nic.Adapter == "" {
				continue
			}
			if !hvBuildAdapterPattern.MatchString(nic.Adapter) {
				return plan, fmt.Errorf("storage adapter name %q is not valid", nic.Adapter)
			}
			if owner, ok := used[strings.ToLower(nic.Adapter)]; ok {
				return plan, fmt.Errorf("adapter %s on %s is chosen for both %s and iSCSI storage", nic.Adapter, hvBuildNodeLabel(*node, index), owner)
			}
			used[strings.ToLower(nic.Adapter)] = "iSCSI storage"
			if strings.TrimSpace(nic.IP) != "" {
				ip, err := hvBuildCheckIPv4CIDR(nic.IP)
				if err != nil {
					return plan, fmt.Errorf("storage adapter %s on %s: %v", nic.Adapter, hvBuildNodeLabel(*node, index), err)
				}
				nic.IP = ip
			}
			storage = append(storage, nic)
		}
		node.Storage = storage
		node.Suggested = hvBuildCleanSuggested(node.Suggested)
		iscsi := []string{}
		for _, ip := range node.SourceISCSI {
			if clean, err := hvBuildCheckIPv4CIDR(ip); err == nil && len(iscsi) < 8 {
				iscsi = append(iscsi, clean)
			}
		}
		node.SourceISCSI = iscsi
		node.Initiator = strings.TrimSpace(node.Initiator)
		if node.Initiator != "" && !hvBuildIQNPattern.MatchString(node.Initiator) {
			return plan, fmt.Errorf("the iSCSI initiator name %q on %s is not valid: use iqn.yyyy-mm.reverse.domain[:name] or eui. and 16 hexadecimal digits, or leave it empty to keep the node's own", node.Initiator, hvBuildNodeLabel(*node, index))
		}
		names := []hvBuildAdapterName{}
		for _, entry := range node.AdapterNames {
			entry.Name = strings.TrimSpace(entry.Name)
			entry.From = strings.TrimSpace(entry.From)
			if entry.Name == "" {
				continue
			}
			if !hvBuildMACPattern.MatchString(entry.MAC) {
				return plan, fmt.Errorf("adapter name %s on %s needs the adapter's MAC address (read the node first)", entry.Name, hvBuildNodeLabel(*node, index))
			}
			if !hvBuildAdapterPattern.MatchString(entry.Name) || (entry.From != "" && !hvBuildAdapterPattern.MatchString(entry.From)) {
				return plan, fmt.Errorf("adapter name %q on %s is not valid", entry.Name, hvBuildNodeLabel(*node, index))
			}
			entry.MAC = hvBuildNormalMAC(entry.MAC)
			if len(names) < 32 {
				names = append(names, entry)
			}
		}
		node.AdapterNames = names
	}
	for index := range plan.Networks {
		network := &plan.Networks[index]
		if network.Switch != "" && !switchNames[strings.ToLower(network.Switch)] {
			return plan, fmt.Errorf("port group %s goes to a switch the plan does not have", network.Portgroup)
		}
		var err error
		if network.VLAN, err = hvBuildCheckVLAN(network.VLAN, network.Portgroup); err != nil {
			return plan, err
		}
	}
	storage := &plan.Storage
	switch storage.Kind {
	case "iscsi", "fc":
	default:
		storage.Kind = "none"
	}
	portals := []string{}
	for _, portal := range storage.Portals {
		if strings.TrimSpace(portal) == "" {
			continue
		}
		clean, err := hvBuildCheckPortal(portal)
		if err != nil {
			return plan, err
		}
		portals = hvBuildAddUnique(portals, clean)
	}
	storage.Portals = portals
	storage.TargetFilter = strings.TrimSpace(storage.TargetFilter)
	if !hvBuildFilterPattern.MatchString(storage.TargetFilter) {
		return plan, errors.New("the target name filter may hold only letters, digits and : . _ -")
	}
	for _, array := range storage.Arrays {
		if !hvBuildArrayPattern.MatchString(array.Vendor) || !hvBuildArrayPattern.MatchString(array.Product) {
			return plan, fmt.Errorf("array %q %q: vendor and product are up to 16 letters, digits, spaces and . _ -", array.Vendor, array.Product)
		}
	}
	storage.LoadBalance = strings.TrimSpace(storage.LoadBalance)
	if storage.LoadBalance != "" {
		policy, ok := hvBuildLoadBalancePolicies[strings.ToUpper(storage.LoadBalance)]
		if !ok {
			return plan, fmt.Errorf("the MPIO default policy %q is not one Windows accepts: leave it empty (Windows' default), or choose None, FOO, RR, LQD or LB", storage.LoadBalance)
		}
		storage.LoadBalance = policy
	}
	labels := map[string]bool{}
	ids := map[string]bool{}
	witnessDisks := 0
	for index := range storage.Disks {
		disk := &storage.Disks[index]
		disk.UniqueID = strings.TrimSpace(disk.UniqueID)
		disk.Label = strings.TrimSpace(disk.Label)
		if !hvBuildDiskIDPattern.MatchString(disk.UniqueID) {
			return plan, errors.New("choose each disk from the first node's disk list")
		}
		if ids[strings.ToLower(disk.UniqueID)] {
			return plan, errors.New("a disk is chosen twice")
		}
		ids[strings.ToLower(disk.UniqueID)] = true
		if !hvBuildNamePattern.MatchString(disk.Label) || len(disk.Label) > 32 {
			return plan, fmt.Errorf("disk label %q is not valid (up to 32 letters, digits, spaces and . _ -)", disk.Label)
		}
		if labels[strings.ToLower(disk.Label)] {
			return plan, fmt.Errorf("two disks are labelled %s", disk.Label)
		}
		labels[strings.ToLower(disk.Label)] = true
		if disk.FileSystem != "NTFS" {
			disk.FileSystem = "ReFS"
		}
		switch disk.Use {
		case "csv", "volume":
		case "witness":
			witnessDisks++
			disk.FileSystem = "NTFS"
		default:
			disk.Use = "csv"
		}
		if !plan.Cluster.Enabled && disk.Use != "volume" {
			disk.Use = "volume"
		}
	}
	if witnessDisks > 1 {
		return plan, errors.New("choose one witness disk")
	}
	cluster := &plan.Cluster
	if len(plan.Nodes) > 1 || cluster.Join {
		cluster.Enabled = true
	}
	cluster.Name = strings.TrimSpace(cluster.Name)
	if cluster.Join && cluster.Name == "" {
		return plan, errors.New("type the name of the cluster the nodes join, or read it in step 1")
	}
	if cluster.Name != "" {
		if !hvBuildClusterPattern.MatchString(cluster.Name) || strings.Trim(cluster.Name, "0123456789") == "" {
			return plan, errors.New("the cluster name is its computer name in Active Directory: up to 15 letters, digits and hyphens, not only digits")
		}
	}
	addresses := []string{}
	for _, address := range cluster.Addresses {
		if strings.TrimSpace(address) == "" {
			continue
		}
		clean, err := hvBuildCheckIPv4(address)
		if err != nil {
			return plan, fmt.Errorf("cluster address: %v", err)
		}
		addresses = hvBuildAddUnique(addresses, clean)
	}
	cluster.Addresses = addresses
	switch cluster.Witness {
	case "disk", "fileshare", "cloud", "none":
	default:
		cluster.Witness = "fileshare"
	}
	cluster.WitnessShare = strings.TrimSpace(cluster.WitnessShare)
	if cluster.WitnessShare != "" && !hvBuildSharePattern.MatchString(cluster.WitnessShare) {
		return plan, errors.New("type the witness share as \\\\server\\share")
	}
	cluster.TestDisk = strings.TrimSpace(cluster.TestDisk)
	if cluster.TestDisk != "" {
		if !cluster.Enabled {
			cluster.TestDisk = ""
		} else if !hvBuildDiskIDPattern.MatchString(cluster.TestDisk) {
			return plan, errors.New("choose the test disk from the first node's disk list")
		} else if ids[strings.ToLower(cluster.TestDisk)] {
			return plan, errors.New("the test disk is also chosen as a Cluster Shared Volume, witness or volume: choose a spare disk that nothing else uses")
		}
	}
	cluster.CertBackup = strings.TrimSpace(cluster.CertBackup)
	if cluster.CertBackup != "" {
		clean, err := cleanOutputRootChoice(cluster.CertBackup)
		if err != nil {
			return plan, errors.New("the certificate backup folder: " + err.Error())
		}
		cluster.CertBackup = clean
	}
	cluster.CloudAccount = strings.ToLower(strings.TrimSpace(cluster.CloudAccount))
	if cluster.CloudAccount != "" && !hvBuildAccountPattern.MatchString(cluster.CloudAccount) {
		return plan, errors.New("the Azure storage account name is 3 to 24 lowercase letters and digits")
	}
	settings := &plan.Settings
	if settings.MigrationAuth != "CredSSP" {
		settings.MigrationAuth = "Kerberos"
	}
	if settings.MaxMigrations < 1 || settings.MaxMigrations > 16 {
		settings.MaxMigrations = 2
	}
	if settings.MaxStorageMigrations < 1 || settings.MaxStorageMigrations > 16 {
		settings.MaxStorageMigrations = 2
	}
	switch settings.Performance {
	case "SMB", "TCPIP":
	default:
		settings.Performance = "Compression"
	}
	for _, path := range []*string{&settings.VMPath, &settings.VHDPath} {
		if strings.TrimSpace(*path) == "" {
			*path = ""
			continue
		}
		clean, err := hvRemoteCheckLocalPath(*path)
		if err != nil {
			return plan, fmt.Errorf("default folder: %v", err)
		}
		*path = clean
	}
	if err := hvBuildCheckSettings(&plan); err != nil {
		return plan, err
	}
	if plan.Notes == nil {
		plan.Notes = []string{}
	}
	plan.Suggested = hvBuildCleanSuggested(plan.Suggested)
	if existing := plan.Existing; existing != nil {
		members := []hvBuildMember{}
		for _, member := range existing.Members {
			if hvRemoteNodePattern.MatchString(member.Name) && len(members) < 64 {
				members = append(members, member)
			}
		}
		existing.Members = members
		if existing.Kind != "join" {
			existing.Kind = "takein"
		}
		ips := map[string]string{}
		for name, ip := range existing.HostIPs {
			if clean, err := hvBuildCheckIPv4CIDR(ip); err == nil && nicNames[strings.ToLower(name)] {
				ips[name] = clean
			}
		}
		existing.HostIPs = ips
		adapters := []hvBuildExistingAdapter{}
		for _, adapter := range existing.Adapters {
			if hvBuildAdapterPattern.MatchString(adapter.Name) && len(adapter.Role) <= 80 && len(adapters) < 64 {
				if clean, err := hvBuildCheckIPv4CIDR(adapter.IP); err == nil {
					adapter.IP = clean
				} else {
					adapter.IP = ""
				}
				adapters = append(adapters, adapter)
			}
		}
		existing.Adapters = adapters
		if !hvBuildIQNPattern.MatchString(existing.Initiator) {
			existing.Initiator = ""
		}
		existing.LoadBalance = hvBuildLoadBalancePolicies[strings.ToUpper(existing.LoadBalance)]
		vlans := map[string]string{}
		for name, vlan := range existing.ManagementVLANs {
			if clean, err := hvBuildCheckVLAN(vlan, name); err == nil && switchNames[strings.ToLower(name)] {
				vlans[name] = clean
			}
		}
		existing.ManagementVLANs = vlans
		existing.AdapterSettings = hvBuildCleanAdapterSettings(existing.AdapterSettings)
	}
	for index := range plan.Nodes {
		computer := strings.TrimSpace(plan.Nodes[index].Computer)
		if !hvRemoteNodePattern.MatchString(computer) {
			computer = ""
		}
		plan.Nodes[index].Computer = computer
	}
	plan.Layouts = hvBuildCleanLayouts(plan.Layouts)
	// A ready node that names the ESXi host it replaces takes that host's
	// waiting placeholder in.
	hvBuildFoldPlaceholders(&plan)
	plan.UpdatedAt = time.Now().UTC()
	hvBuildCleanFirstBoots(&plan)
	return plan, nil
}

// hvBuildLoadBalancePolicies are the values Set-MSDSMGlobalDefaultLoadBalancePolicy
// accepts, by upper case.
var hvBuildLoadBalancePolicies = map[string]string{"NONE": "None", "FOO": "FOO", "RR": "RR", "LQD": "LQD", "LB": "LB"}

// hvBuildIQNPattern is an iSCSI qualified name (RFC 3720 iqn. or eui.).
var hvBuildIQNPattern = regexp.MustCompile(`(?i)^(iqn\.[0-9]{4}-[0-9]{2}\.[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*(:[a-z0-9.:_-]{1,200})?|eui\.[0-9a-f]{16})$`)

func hvBuildNodeLabel(node hvBuildNode, index int) string {
	if node.Name == "" {
		return fmt.Sprintf("node %d", index+1)
	}
	// Once read, a node shows by its Windows name, with the ESXi host it
	// replaces and the name or address it was typed as:
	// "HV-HOST02 (was VMHOST002, 192.168.120.33)".
	base, extras := node.Name, []string{}
	if node.Computer != "" && hvBuildNameKey(node.Computer) != hvBuildNameKey(node.Name) {
		base = node.Computer
	}
	if node.ESXi != "" && !node.Later && hvBuildNameKey(node.ESXi) != hvBuildNameKey(base) {
		extras = append(extras, "was "+node.ESXi)
	}
	if base != node.Name {
		extras = append(extras, node.Name)
	}
	if len(extras) == 0 {
		return base
	}
	return base + " (" + strings.Join(extras, ", ") + ")"
}

// hvBuildNameKey compares computer names by their first label and
// addresses whole (hvBuildShort would make every 192.168.x.y "192").
func hvBuildNameKey(name string) string {
	name = strings.TrimSpace(name)
	if net.ParseIP(name) != nil {
		return name
	}
	return hvBuildShort(name)
}

// hvBuildRevision identifies a plan's content: an approval is only valid for
// the revision it was previewed with.
func hvBuildRevision(plan hvBuildPlan) string {
	plan.UpdatedAt = time.Time{}
	// Layouts, computer names and first boot settings change no step's
	// script.
	plan.Layouts = nil
	plan.FirstBoot = nil
	nodes := append([]hvBuildNode{}, plan.Nodes...)
	for index := range nodes {
		nodes[index].Computer = ""
	}
	plan.Nodes = nodes
	data, _ := json.Marshal(plan)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// hvBuildChangeHash is the SHA-256 of a step's change list, as the step
// script computes it: the lines joined with a line feed, UTF-8.
func hvBuildChangeHash(changes []string) string {
	sum := sha256.Sum256([]byte(strings.Join(changes, "\n")))
	return hex.EncodeToString(sum[:])
}

func hvBuildRoleNames() map[string]string {
	return map[string]string{"livemigration": "live migration", "cluster": "cluster", "storage": "storage"}
}

// hvBuildSteps lists the plan's steps in the order they run.
func hvBuildSteps(full hvBuildPlan) []hvBuildStepInfo {
	steps := []hvBuildStepInfo{}
	add := func(id, title, detail, where, missing string) {
		steps = append(steps, hvBuildStepInfo{ID: id, Title: title, Detail: detail, Where: where, Missing: missing})
	}
	// Steps work on the nodes that are ready; waiting nodes join later.
	plan := hvBuildActive(full)
	nodesMissing := ""
	if len(plan.Nodes) == 0 {
		nodesMissing = "Every node still waits to be converted: mark the next one ready in step 2."
	}
	for index, node := range plan.Nodes {
		if node.Name == "" {
			nodesMissing = fmt.Sprintf("Type the name of node %d.", index+1)
			break
		}
	}
	join := plan.Cluster.Join
	waiting := len(full.Nodes) - len(plan.Nodes)
	clustered := plan.Cluster.Enabled
	if clustered {
		add("localtools", "Cluster tools on this computer", "The Failover Cluster Module for Windows PowerShell, which the cluster steps use from here.", hvWhereHere, "")
	}
	roles := "Hyper-V and its PowerShell module"
	if !plan.SkipManagementTools {
		roles += " and Hyper-V Manager"
	}
	if clustered {
		roles += ", Failover Clustering"
		if !plan.SkipManagementTools {
			roles += " and Failover Cluster Manager"
		}
	}
	if plan.Storage.MPIO && plan.Storage.Kind != "none" {
		roles += ", Multipath I/O"
	}
	add("roles", "Install roles", roles+".", hvWhereEach, nodesMissing)
	add("restart", "Restart nodes that need it", "Only nodes that wait for a restart after installing roles; one at a time.", hvWhereRestart, nodesMissing)
	networkMissing := nodesMissing
	if networkMissing == "" {
		for index, node := range plan.Nodes {
			for _, sw := range plan.Switches {
				if len(node.Switches[sw.Name]) == 0 {
					networkMissing = fmt.Sprintf("Choose the physical adapters for %s on %s.", sw.Name, hvBuildNodeLabel(node, index))
					break
				}
			}
			for _, nic := range plan.HostNICs {
				if networkMissing == "" && nic.Switch == "" && node.HostAdapters[nic.Name] == "" {
					networkMissing = fmt.Sprintf("Choose %s's physical adapter for %s.", hvBuildNodeLabel(node, index), nic.Name)
				}
				if networkMissing == "" && node.HostIPs[nic.Name] == "" {
					networkMissing = fmt.Sprintf("Type %s's address on %s.", hvBuildNodeLabel(node, index), nic.Name)
				}
			}
			if networkMissing != "" {
				break
			}
		}
	}
	add("network", "Virtual switches and host adapters", hvBuildNetworkSummary(plan), hvWhereEach, networkMissing)
	if plan.Storage.Kind != "none" {
		missing := nodesMissing
		if missing == "" && plan.Storage.Kind == "iscsi" && len(plan.Storage.Portals) == 0 {
			missing = "Type the array's iSCSI portal addresses."
		}
		if missing == "" && plan.Storage.Kind == "iscsi" {
			for index, node := range plan.Nodes {
				for _, nic := range node.Storage {
					if nic.IP == "" {
						missing = fmt.Sprintf("Type the address of storage adapter %s on %s.", nic.Adapter, hvBuildNodeLabel(node, index))
					}
				}
			}
		}
		detail := "Fibre Channel: Microsoft MPIO claims the array's disks."
		if plan.Storage.Kind == "iscsi" {
			detail = "iSCSI: the initiator service, the portals " + strings.Join(plan.Storage.Portals, ", ") + " and persistent sessions"
			if plan.Storage.MPIO {
				detail += " with multipath"
			}
			detail += "."
			for _, node := range plan.Nodes {
				pairs, _, _ := hvBuildISCSIPlan(plan, node)
				if len(pairs) > 0 {
					detail += " " + vmNonEmpty(node.Name, "A node") + ": " + hvBuildISCSIPairText(pairs) + "."
				}
			}
			if plan.Storage.MPIO {
				if plan.Storage.LoadBalance == "" {
					detail += " The MPIO default policy is left as Windows has it."
				} else {
					detail += " MPIO default policy " + plan.Storage.LoadBalance + "."
				}
			}
		}
		add("storage", "Connect storage", detail, hvWhereEach, missing)
	}
	if len(plan.Storage.Disks) > 0 {
		add("disks", "Prepare disks", fmt.Sprintf("Initialize and format %d empty disk(s) on the first node. Disks that hold partitions are never changed.", len(plan.Storage.Disks)), hvWhereFirst, nodesMissing)
	}
	if clustered {
		clusterMissing := nodesMissing
		if clusterMissing == "" && !join && len(full.Nodes) < 2 {
			clusterMissing = "A failover cluster needs at least two nodes."
		}
		validateDetail := "Runs Microsoft's cluster validation and saves its report. Changes nothing."
		if members := hvBuildMembers(plan); join && len(members) > 0 {
			validateDetail = "Runs Microsoft's cluster validation on " + strings.Join(members, ", ") + " and the new nodes, without the Storage tests, and saves its report. Changes nothing."
		}
		if plan.Cluster.TestDisk != "" {
			validateDetail += " Then runs the Storage tests on the spare test disk only."
		}
		compareTitle, compareDetail := "Compare the nodes", "Reads every node's BIOS, processors, Windows update level and time zone and lists what differs, with the fix. Changes nothing."
		if members := hvBuildMembers(plan); len(members) > 0 {
			compareTitle = "Compare with existing nodes"
			compareDetail = "Reads the BIOS, processors, Windows update level and time zone of " + strings.Join(members, ", ") + " and the new nodes and lists what differs, with the fix. Changes nothing."
		}
		add("compare", compareTitle, compareDetail, hvWhereHere, clusterMissing)
		add("validate", "Validate the cluster", validateDetail, hvWhereHere, clusterMissing)
		add("svmcerts", "Copy Shielded VM local certificates", "Copies the certificates that protect VMs with a virtual TPM between "+strings.Join(hvBuildSVMComputers(plan), ", ")+", in both directions, so those VMs can start and live migrate on every node. The private keys travel only inside the encrypted WinRM sessions; no file is left on any computer.", hvWhereHere, clusterMissing)
		if clusterMissing == "" && plan.Cluster.Name == "" {
			clusterMissing = "Type the cluster name."
		}
		if clusterMissing == "" && !join && len(plan.Cluster.Addresses) == 0 {
			clusterMissing = "Type the cluster's IP address."
		}
		if join {
			add("cluster", "Join the cluster", "Adds "+strings.Join(hvBuildNodeNames(plan), ", ")+" to "+vmNonEmpty(plan.Cluster.Name, "the cluster")+" without storage. Never creates a cluster or changes its quorum, networks or volumes.", hvWhereHere, clusterMissing)
		} else {
			detail := "Creates " + vmNonEmpty(plan.Cluster.Name, "the cluster") + " without storage, or adds missing nodes to it."
			if waiting > 0 {
				detail += fmt.Sprintf(" The %d node(s) still waiting join it when they are ready.", waiting)
			}
			add("cluster", "Create the cluster", detail, hvWhereHere, clusterMissing)
		}
		csvCount := 0
		for _, disk := range plan.Storage.Disks {
			if disk.Use == "csv" || disk.Use == "witness" {
				csvCount++
			}
		}
		if csvCount > 0 {
			add("csv", "Cluster Shared Volumes", "Adds the prepared disks to the cluster and makes them Cluster Shared Volumes.", hvWhereHere, clusterMissing)
		}
		quorumMissing := clusterMissing
		if quorumMissing == "" {
			switch plan.Cluster.Witness {
			case "disk":
				if !hvBuildHasWitnessDisk(plan) {
					quorumMissing = "Choose a small disk as the witness disk, or another witness."
				}
			case "fileshare":
				if plan.Cluster.WitnessShare == "" {
					quorumMissing = "Type the witness share."
				}
			case "cloud":
				if plan.Cluster.CloudAccount == "" {
					quorumMissing = "Type the Azure storage account for the cloud witness."
				}
			}
		}
		if !join {
			add("quorum", "Quorum witness", hvBuildWitnessText(plan.Cluster), hvWhereHere, quorumMissing)
			add("clusternetworks", "Cluster networks", "Names the cluster networks after the host adapters, sets their roles and keeps live migration on its own network.", hvWhereHere, clusterMissing)
		}
	}
	settingsMissing := nodesMissing
	if len(hvBuildSettingsComputers(plan)) > 0 && len(full.SettingsHosts) > 0 {
		// Existing hosts take the settings even while the plan's own nodes
		// still wait for names or for their turn.
		settingsMissing = ""
	}
	add("hostsettings", "Host settings", hvBuildSettingsSummary(plan), hvWhereEach, settingsMissing)
	has := map[string]bool{}
	for _, step := range steps {
		has[step.ID] = true
	}
	for index := range steps {
		steps[index].Depends = hvBuildDependsAmong(steps[index].ID, has)
	}
	return steps
}

func hvBuildHasWitnessDisk(plan hvBuildPlan) bool {
	for _, disk := range plan.Storage.Disks {
		if disk.Use == "witness" {
			return true
		}
	}
	return false
}

func hvBuildWitnessText(cluster hvBuildCluster) string {
	switch cluster.Witness {
	case "disk":
		return "A disk witness on the shared storage."
	case "fileshare":
		return "A file share witness at " + vmNonEmpty(cluster.WitnessShare, "a share") + "."
	case "cloud":
		return "A cloud witness in Azure storage account " + vmNonEmpty(cluster.CloudAccount, "(not set)") + "."
	}
	return "No witness (node majority only, not recommended)."
}

func hvBuildNetworkSummary(plan hvBuildPlan) string {
	parts := []string{}
	for _, sw := range plan.Switches {
		parts = append(parts, sw.Name)
	}
	text := "Switches " + strings.Join(parts, ", ")
	if len(plan.HostNICs) > 0 {
		names := []string{}
		for _, nic := range plan.HostNICs {
			names = append(names, nic.Name)
		}
		text += "; host adapters " + strings.Join(names, ", ")
	}
	return text + "."
}

// hvBuildStepByID returns a step of the plan.
func hvBuildStepByID(plan hvBuildPlan, id string) (hvBuildStepInfo, bool) {
	if hvBuildISCSIStepNode(id) != "" {
		return hvBuildISCSIStep(plan, id)
	}
	if hvBuildISCSIDedupeNode(id) != "" {
		return hvBuildISCSIDedupeStep(plan, id)
	}
	if strings.HasPrefix(id, hvBuildLMTestPrefix) {
		return hvBuildLMTestStep(plan, id)
	}
	if hvBuildUpdatesNode(id) != "" {
		return hvBuildUpdatesStep(plan, id)
	}
	if hvBuildMgmtToolsNode(id) != "" {
		return hvBuildMgmtToolsStep(plan, id)
	}
	for _, step := range hvBuildSteps(plan) {
		if step.ID == id {
			return step, true
		}
	}
	return hvBuildStepInfo{}, false
}

// hvBuildStepComputers lists where a step runs: node names, or hvBuildHere.
func hvBuildStepComputers(plan hvBuildPlan, step hvBuildStepInfo) []string {
	if step.ID == "hostsettings" {
		return hvBuildSettingsComputers(plan)
	}
	if name := hvBuildUpdatesNode(step.ID); name != "" {
		// Install updates runs on that one computer: a node or a host of
		// SettingsHosts.
		return []string{name}
	}
	if name := hvBuildMgmtToolsNode(step.ID); name != "" {
		// Install management tools runs on that one computer: a node, an
		// existing member or a host of SettingsHosts.
		if computer, _, found := hvBuildMgmtToolsComputer(plan, name); found {
			return []string{computer}
		}
		return []string{}
	}
	if name := hvBuildISCSIStepNode(step.ID) + hvBuildISCSIDedupeNode(step.ID); name != "" {
		// The per-node iSCSI steps run on that node only.
		if node, found := hvBuildNodeByName(hvBuildActive(plan), name); found {
			return []string{node.Name}
		}
		return []string{}
	}
	plan = hvBuildActive(plan)
	if len(plan.Nodes) == 0 && step.Where != hvWhereHere {
		return []string{}
	}
	switch step.Where {
	case hvWhereHere:
		return []string{hvBuildHere}
	case hvWhereFirst:
		return []string{plan.Nodes[0].Name}
	}
	names := []string{}
	for _, node := range plan.Nodes {
		names = append(names, node.Name)
	}
	return names
}

func hvBuildNodeByName(plan hvBuildPlan, name string) (hvBuildNode, bool) {
	for _, node := range plan.Nodes {
		if strings.EqualFold(node.Name, name) {
			return node, true
		}
	}
	return hvBuildNode{}, false
}

func psList(values []string) string {
	quoted := []string{}
	for _, value := range values {
		quoted = append(quoted, vmPSQuote(value))
	}
	return "@(" + strings.Join(quoted, ", ") + ")"
}

func psBool(value bool) string {
	if value {
		return "$true"
	}
	return "$false"
}

// hvBuildPrelude starts every step script. Plan-Change records a change and
// the script block that makes it; Note records a fact or something left as
// it is; Block records why the step cannot run on this computer.
const hvBuildPrelude = `param([bool]$Apply = $false, [string]$Approved = '', $Secrets = $null)
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
$WarningPreference = 'SilentlyContinue'
$plan = New-Object System.Collections.ArrayList
$notes = New-Object System.Collections.ArrayList
$blocks = New-Object System.Collections.ArrayList
$met = New-Object System.Collections.ArrayList
$state = @{ restart = $false; report = ''; warnings = @(); storageReport = ''; storageWarnings = @(); liveMigration = $null }
function Plan-Change { param([string]$Text, [scriptblock]$Do, $Argument = $null) [void]$plan.Add(@{ text = $Text; do = $Do; arg = $Argument }) }
function Note { param([string]$Text) [void]$notes.Add($Text) }
function Block { param([string]$Text) [void]$blocks.Add($Text) }
# Met records something already as the plan wants it: never a block.
function Met { param([string]$Text) [void]$met.Add($Text) }
$after = New-Object System.Collections.ArrayList
$reports = New-Object System.Collections.ArrayList
function After-Apply { param([scriptblock]$Do) [void]$after.Add($Do) }
function Report { param([string]$Text) [void]$reports.Add($Text) }
function Test-RestartPending {
    foreach ($key in @('HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\RebootPending', 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired')) {
        if (Test-Path -LiteralPath $key) { return $true }
    }
    return $false
}
function Get-Build { return [int]([Environment]::OSVersion.Version.Build) }
function Test-HasAddress { param([string]$Alias, [string]$Address)
    return [bool](Get-NetIPAddress -InterfaceAlias $Alias -AddressFamily IPv4 -ErrorAction SilentlyContinue | Where-Object { $_.IPAddress -eq $Address })
}
function Set-StaticAddress { param($x)
    Set-NetIPInterface -InterfaceAlias $x.alias -Dhcp Disabled
    New-NetIPAddress -InterfaceAlias $x.alias -IPAddress $x.ip -PrefixLength $x.prefix | Out-Null
    Set-DnsClient -InterfaceAlias $x.alias -RegisterThisConnectionsAddress $false
}
# The host's management adapter on a switch, found by switch (Hyper-V names
# it after the switch, but nothing here depends on that): the one named after
# the switch, else the one that holds the default route, else the only one.
# A switch just created may list it only after a few seconds.
function Find-ManagementAdapter { param([string]$Switch, [int]$Seconds = 30)
    $until = (Get-Date).AddSeconds($Seconds)
    while ($true) {
        $vnics = @(Hyper-V\Get-VMNetworkAdapter -ManagementOS -SwitchName $Switch -ErrorAction SilentlyContinue)
        if ($vnics.Count -gt 0) {
            $pick = $vnics | Where-Object { $_.Name -eq $Switch } | Select-Object -First 1
            if (-not $pick) {
                $routed = @(Get-NetRoute -DestinationPrefix '0.0.0.0/0' -ErrorAction SilentlyContinue | ForEach-Object { [string]$_.InterfaceAlias })
                $pick = $vnics | Where-Object { $routed -contains ('vEthernet (' + $_.Name + ')') } | Select-Object -First 1
            }
            if (-not $pick -and $vnics.Count -eq 1) { $pick = $vnics[0] }
            if ($pick) { return $pick }
        }
        if ((Get-Date) -ge $until) { return $null }
        Start-Sleep -Seconds 2
    }
}
# Tags the management adapter of a switch. On failure it says plainly what
# state the node is in and the exact command that finishes it.
function Set-ManagementVlan { param([string]$Switch, [int]$Vlan, [int]$Seconds = 30)
    $vnic = Find-ManagementAdapter $Switch $Seconds
    $name = $Switch
    if ($vnic) { $name = [string]$vnic.Name }
    $fix = "Hyper-V\Set-VMNetworkAdapterVlan -ManagementOS -VMNetworkAdapterName '" + $name.Replace("'", "''") + "' -Access -VlanId " + $Vlan
    $why = ''
    if (-not $vnic) { $why = 'no host network adapter appeared on the switch within ' + $Seconds + ' seconds' }
    else {
        try { Hyper-V\Set-VMNetworkAdapterVlan -VMNetworkAdapter $vnic -Access -VlanId $Vlan -ErrorAction Stop; return }
        catch { $why = $_.Exception.Message }
    }
    throw ('The management adapter on ' + $Switch + ' was not tagged with VLAN ' + $Vlan + ' (' + $why + '), so the node''s address is on the switch untagged. Do not change the switch ports to tagged-only until it is tagged. Preview this step again to tag it, or run this at the node''s console: ' + $fix)
}
function Get-JumboValue { param([string]$Name)
    $property = Get-NetAdapterAdvancedProperty -Name $Name -RegistryKeyword '*JumboPacket' -ErrorAction SilentlyContinue
    if (-not $property) { return -1 }
    return [int]([string]$property.RegistryValue)
}
`

// hvBuildVLANNumber is a management switch's VLAN as a number for the
// script (0 when untagged).
func hvBuildVLANNumber(sw hvBuildSwitch) int {
	if !sw.ManagementOS {
		return 0
	}
	number, err := strconv.Atoi(strings.TrimSpace(sw.ManagementVLAN))
	if err != nil || number < 1 || number > 4094 {
		return 0
	}
	return number
}

// hvBuildEpilogue checks the approval and makes the changes in order,
// stopping at the first failure, then writes the result as one JSON line.
const hvBuildEpilogue = `
$texts = @($plan | ForEach-Object { [string]$_.text })
$sha = [System.Security.Cryptography.SHA256]::Create()
$hash = (($sha.ComputeHash([System.Text.Encoding]::UTF8.GetBytes(($texts -join [string][char]10))) | ForEach-Object { $_.ToString('x2') }) -join '')
$result = @{ computer = [string]$env:COMPUTERNAME; changes = $texts; notes = @($notes); met = @($met); blocks = @($blocks); hash = $hash; applied = @(); skipped = @(); refused = ''; error = ''; restart = $false; report = ''; warnings = @() }
if ($Apply) {
    if ($blocks.Count -gt 0) {
        $result.refused = 'Nothing was changed: fix what is listed first.'
    } elseif ($hash -ne $Approved) {
        $result.refused = 'Nothing was changed: what this step would change is no longer what you approved. Preview it again.'
    } else {
        $applied = New-Object System.Collections.ArrayList
        $index = 0
        foreach ($item in $plan) {
            # Progress lines (SIMM-STEP) reach the application while the step
            # runs; they never change what is approved or applied.
            Write-Output ('SIMM-STEP ' + (ConvertTo-Json -InputObject @{ i = $index; state = 'running' } -Compress))
            $before = [bool]$state.restart
            try {
                $out = @(& $item.do $item.arg)
                $text = ''
                try { $text = (($out | Where-Object { $_ -ne $null } | Out-String -Width 160).Trim()) } catch { }
                if ($text.Length -gt 1500) { $text = $text.Substring(0, 1500) + ' ...' }
                [void]$applied.Add($item.text)
                Write-Output ('SIMM-STEP ' + (ConvertTo-Json -InputObject @{ i = $index; state = 'done'; output = $text; restart = ([bool]$state.restart -and -not $before) } -Compress))
            } catch {
                $result.error = $item.text + ': ' + $_.Exception.Message
                Write-Output ('SIMM-STEP ' + (ConvertTo-Json -InputObject @{ i = $index; state = 'failed'; error = [string]$_.Exception.Message } -Compress))
                # The changes after a failed one are not run, and say so.
                $result.skipped = @($texts | Select-Object -Skip ($applied.Count + 1))
                break
            }
            $index++
        }
        $result.applied = @($applied)
        # Checks after a run with no failure; they change nothing.
        if (-not $result.error) { foreach ($check in $after) { try { & $check | Out-Null } catch { [void]$reports.Add('A check after applying failed: ' + $_.Exception.Message) } } }
    }
}
$result.restart = [bool]($state.restart -or (Test-RestartPending))
$result.report = [string]$state.report
$result.warnings = @(@($state.warnings) + @($reports) | ForEach-Object { [string]$_ })
$result.storageReport = [string]$state.storageReport
$result.storageWarnings = @($state.storageWarnings | ForEach-Object { [string]$_ })
$result.liveMigration = $state.liveMigration
ConvertTo-Json -InputObject $result -Depth 5 -Compress
`

// hvBuildScript returns the script of one step for one computer (a node
// name, or hvBuildHere).
func hvBuildScript(plan hvBuildPlan, stepID, computer string) (string, error) {
	step, ok := hvBuildStepByID(plan, stepID)
	if !ok {
		return "", errors.New("that step is not part of this plan")
	}
	if step.Missing != "" {
		return "", errors.New(step.Missing)
	}
	full := plan
	plan = hvBuildActive(plan)
	if name := hvBuildISCSIStepNode(stepID); name != "" {
		if !strings.EqualFold(name, computer) {
			return "", fmt.Errorf("this step runs only on %s", name)
		}
		return hvBuildPrelude + hvBuildStoragePrelude + hvBuildISCSIServiceScript() + hvBuildEpilogue, nil
	}
	if name := hvBuildISCSIDedupeNode(stepID); name != "" {
		if !strings.EqualFold(name, computer) {
			return "", fmt.Errorf("this step runs only on %s", name)
		}
		return hvBuildPrelude + hvBuildStoragePrelude + hvBuildISCSIDedupeScript() + hvBuildEpilogue, nil
	}
	if name := hvBuildUpdatesNode(step.ID); name != "" {
		if !strings.EqualFold(name, computer) {
			return "", fmt.Errorf("this step runs only on %s", name)
		}
		return hvBuildPrelude + hvBuildUpdatesScript(full.Settings.UpdatePackage) + hvBuildEpilogue, nil
	}
	if name := hvBuildMgmtToolsNode(step.ID); name != "" {
		if !strings.EqualFold(name, computer) {
			return "", fmt.Errorf("this step runs only on %s", name)
		}
		return hvBuildPrelude + hvBuildMgmtToolsScript(full, computer) + hvBuildEpilogue, nil
	}
	if strings.HasPrefix(stepID, hvBuildLMTestPrefix) {
		if computer != hvBuildHere {
			return "", errors.New("the live migration test runs on this computer")
		}
		node, vm := hvBuildLMTestParts(step.ID)
		return hvBuildPrelude + hvBuildLMTestScript(full, node, vm) + hvBuildEpilogue, nil
	}
	var body string
	switch stepID {
	case "localtools":
		body = hvBuildLocalToolsScript()
	case "roles":
		body = hvBuildRolesScript(plan)
	case "restart":
		body = hvBuildRestartScript()
	case "network":
		node, found := hvBuildNodeByName(plan, computer)
		if !found {
			return "", fmt.Errorf("%s is not a node of this plan", computer)
		}
		body = hvBuildNetworkScript(plan, node)
	case "storage":
		node, found := hvBuildNodeByName(plan, computer)
		if !found {
			return "", fmt.Errorf("%s is not a node of this plan", computer)
		}
		body = hvBuildStorageScript(plan, node)
	case "disks":
		body = hvBuildDisksScript(plan)
	case "compare":
		body = hvBuildCompareScript(full)
	case "validate":
		body = hvBuildValidateScript(plan)
	case "svmcerts":
		body = hvBuildSVMCertScript(plan)
	case "cluster":
		body = hvBuildClusterScript(plan)
	case "csv":
		body = hvBuildCSVScript(plan)
	case "quorum":
		body = hvBuildQuorumScript(plan)
	case "clusternetworks":
		body = hvBuildClusterNetworksScript(plan)
	case "hostsettings":
		known := false
		for _, name := range hvBuildSettingsComputers(full) {
			known = known || hvBuildShort(name) == hvBuildShort(computer)
		}
		if !known {
			return "", fmt.Errorf("%s does not take this plan's host settings", computer)
		}
		body = hvBuildHostSettingsScript(full, computer)
	default:
		return "", errors.New("that step is not part of this plan")
	}
	return hvBuildPrelude + hvBuildStoragePrelude + body + hvBuildEpilogue, nil
}

func hvBuildLocalToolsScript() string {
	return `
$admin = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
Note ('The cluster steps run on this computer (' + $env:COMPUTERNAME + ') with your Windows account ' + [Security.Principal.WindowsIdentity]::GetCurrent().Name + ', which must be an administrator on every node and allowed to create the cluster''s computer object in Active Directory (or use a prestaged one).')
if (Get-Module -ListAvailable -Name FailoverClusters) {
    Note 'The Failover Cluster Module for Windows PowerShell is installed here.'
} elseif (Get-Command Install-WindowsFeature -ErrorAction SilentlyContinue) {
    if (-not $admin) { Block 'Run the application as administrator to install the cluster module on this computer.' }
    Plan-Change 'Install the Windows feature Failover Cluster Module for Windows PowerShell (RSAT-Clustering-PowerShell) on this computer' { Install-WindowsFeature -Name RSAT-Clustering-PowerShell | Out-Null }
} elseif (Get-Command Add-WindowsCapability -ErrorAction SilentlyContinue) {
    if (-not $admin) { Block 'Run the application as administrator to add the cluster tools on this computer.' }
    Plan-Change 'Add the optional feature RSAT: Failover Clustering Tools on this computer (Windows downloads it from Windows Update or your update server)' { Add-WindowsCapability -Online -Name 'Rsat.FailoverCluster.Management.Tools~~~~0.0.1.0' | Out-Null }
} else {
    Block 'This computer cannot install the Failover Cluster Module for Windows PowerShell. Run the cluster steps from Windows Server 2012 R2 or later, or Windows 10 1809 or later.'
}
$system = Get-WmiObject -Class Win32_ComputerSystem
if (-not $system.PartOfDomain) { Block 'This computer is not in a domain. Run the cluster steps from a computer in the nodes'' domain.' }
`
}

func hvBuildRolesScript(plan hvBuildPlan) string {
	features := []string{"Hyper-V", "Hyper-V-PowerShell"}
	if plan.Cluster.Enabled {
		features = append(features, "Failover-Clustering", "RSAT-Clustering-PowerShell")
	}
	if plan.Storage.MPIO && plan.Storage.Kind != "none" {
		features = append(features, "Multipath-IO")
	}
	// The management tools go with the roles (Hyper-V Manager, Failover
	// Cluster Manager) unless the plan leaves them out.
	tools := hvBuildMgmtToolsFor(plan, plan.Cluster.Enabled)
	for _, tool := range tools {
		if tool.GUI {
			features = append(features, tool.Name)
		}
	}
	return `
if (-not (Get-Command Get-WindowsFeature -ErrorAction SilentlyContinue)) { Block 'This is not Windows Server: Hyper-V hosts must run Windows Server 2012 R2 or later (Install-WindowsFeature is missing).' }
else {
    $os = Get-WmiObject -Class Win32_OperatingSystem
    if ([int]$os.BuildNumber -lt 9600) { Block ($os.Caption + ' is older than Windows Server 2012 R2.') }
    $system = Get-WmiObject -Class Win32_ComputerSystem
    $cpu = @(Get-WmiObject -Class Win32_Processor)[0]
    if (-not $system.HypervisorPresent -and $cpu -and -not $cpu.VirtualizationFirmwareEnabled) { Block 'Hardware virtualization is turned off in this server''s firmware (BIOS/UEFI). Turn on Intel VT-x or AMD-V and restart.' }
` + func() string {
		if plan.Cluster.Enabled {
			return "    if (-not $system.PartOfDomain) { Block 'This node is not joined to a domain. Join every node to the same Active Directory domain before creating a failover cluster.' }\n"
		}
		return ""
	}() + hvBuildFeatureInstallScript(features, hvBuildMgmtToolNames(tools, true)) + `}
`
}

func hvBuildRestartScript() string {
	return `
if (Test-RestartPending) {
    Plan-Change ('Restart ' + $env:COMPUTERNAME + ' (it waits for a restart to finish installing)') { $state.restart = $true }
} else {
    $pending = @(Get-WindowsFeature -ErrorAction SilentlyContinue | Where-Object { [string]$_.InstallState -eq 'InstallPending' })
    if ($pending.Count -gt 0) { Plan-Change ('Restart ' + $env:COMPUTERNAME + ' to finish installing ' + (($pending | ForEach-Object { $_.DisplayName }) -join ', ')) { $state.restart = $true } }
    else { Note 'No restart is needed.' }
}
`
}

func hvBuildNetworkScript(plan hvBuildPlan, node hvBuildNode) string {
	var s strings.Builder
	// Adapter names come first: later changes and later steps use them.
	s.WriteString(hvBuildRenameScript(node))
	s.WriteString(`
if (-not (Get-Command -Module Hyper-V -Name New-VMSwitch -ErrorAction SilentlyContinue)) { Block 'Install roles first: the Hyper-V module is missing (and restart the node).' }
else {
$build = Get-Build
`)
	for _, sw := range plan.Switches {
		adapters := node.Switches[sw.Name]
		fmt.Fprintf(&s, `
$swName = %s
$refs = %s
$shown = @($refs | ForEach-Object { $_.name })
$wanted = @(Resolve-Adapters $refs)
$existing = Hyper-V\Get-VMSwitch -Name $swName -ErrorAction SilentlyContinue
if ($existing) {
    $have = @($existing.NetAdapterInterfaceDescriptions) + @($existing.NetAdapterInterfaceDescription) | Where-Object { $_ }
    $want = @($wanted | ForEach-Object { $a = Get-NetAdapter -Name $_ -ErrorAction SilentlyContinue; if ($a) { $a.InterfaceDescription } })
    $missing = @($want | Where-Object { $have -notcontains $_ })
    if ($missing.Count -gt 0) { Note ('Switch ' + $swName + ' already exists with other adapters (' + ($have -join ', ') + '); it is left as it is.') }
    else { Met ('Switch ' + $swName + ' already exists on ' + ($wanted -join ', ') + '.') }
} else {
    $ok = $true
    foreach ($adapterName in $wanted) {
        $adapter = Get-NetAdapter -Name $adapterName -Physical -ErrorAction SilentlyContinue
        if (-not $adapter) { Block ('There is no physical adapter named ' + $adapterName + '.'); $ok = $false; continue }
        $binding = Get-NetAdapterBinding -Name $adapterName -ComponentID vms_pp -ErrorAction SilentlyContinue
        if ($binding -and $binding.Enabled) { Block ($adapterName + ' already belongs to another virtual switch.'); $ok = $false }
        if (Get-NetLbfoTeamMember -Name $adapterName -ErrorAction SilentlyContinue) { Block ($adapterName + ' is a member of a NIC team.'); $ok = $false }
        if ([string]$adapter.Status -ne 'Up') { Note ($adapterName + ' is ' + [string]$adapter.Status + ' (no link): check its cable and switch port.') }
    }
    # Cabling: a switch on adapters with no link would cut the node off
    # (or carry nothing), and SET teams only adapters of one speed.
    $up = @($wanted | ForEach-Object { Get-NetAdapter -Name $_ -Physical -ErrorAction SilentlyContinue } | Where-Object { [string]$_.Status -eq 'Up' })
    if ($ok -and $wanted.Count -gt 0 -and $up.Count -eq 0) { Block ('None of ' + ($wanted -join ', ') + ' has a link. Connect the cables (or choose the connected ports in step 2), then preview again.'); $ok = $false }
    $speeds = @($up | ForEach-Object { [uint64]$_.Speed } | Sort-Object -Unique)
    if ($ok -and $build -ge 14393 -and $speeds.Count -gt 1) { Block ('Switch Embedded Teaming needs adapters of one speed; ' + (($up | ForEach-Object { $_.Name + ' ' + $_.LinkSpeed }) -join ', ') + '. Choose matching ports in step 2.'); $ok = $false }
    if ($ok) {
        $x = @{ name = $swName; refs = $refs; mgmt = %s; lb = %s; untag = @(); vlan = %d }
        # The management VLAN is set in the same change that creates the
        # switch, so the node's address never sits untagged on it.
        $tagText = $(if ($x.mgmt -and $x.vlan -gt 0) { ' and tag its management adapter with VLAN ' + $x.vlan + ' at once' } else { '' })
        # A hands-off first boot tags the management port itself so the node
        # answers before it has a switch; that tag moves to the switch's
        # management adapter in the same change. Any other VLAN ID set on a
        # member adapter is reported and left alone.
        $firstBoot = $null
        $firstBootPath = Join-Path $env:WINDIR 'Setup\Scripts\SIMM-FirstBoot.json'
        if (Test-Path -LiteralPath $firstBootPath) { try { $firstBoot = Get-Content -LiteralPath $firstBootPath -Raw | ConvertFrom-Json } catch { $firstBoot = $null } }
        foreach ($adapterName in $wanted) {
            $tag = Get-NetAdapterAdvancedProperty -Name $adapterName -RegistryKeyword 'VlanID' -ErrorAction SilentlyContinue
            if (-not $tag -or [string]$tag.RegistryValue -eq '' -or [string]$tag.RegistryValue -eq '0') { continue }
            $member = Get-NetAdapter -Name $adapterName -Physical -ErrorAction SilentlyContinue
            if ($member -and $firstBoot -and [string]$firstBoot.vlanOnPort -eq [string]$member.MacAddress -and $x.mgmt -and $x.vlan -gt 0) { $x.untag += @([string]$member.MacAddress); $tagText += ' (the VLAN ID first boot set on ' + $adapterName + ' is cleared, because the management adapter carries it now)' }
            else { Note ($adapterName + ' has VLAN ID ' + [string]$tag.RegistryValue + ' set on the adapter itself. A switch member should carry no VLAN ID of its own (VMs on other VLANs would not work); clear it in the adapter''s Advanced properties once the node is reached through the switch.') }
        }
        if ($build -ge 14393) {
            Plan-Change ('Create the Switch Embedded Teaming switch ' + $swName + ' on ' + ($shown -join ', ') + ' (load balancing ' + $x.lb + $(if ($x.mgmt) { ', the host keeps a network adapter on it' } else { '' }) + ')' + $tagText) {
                param($x)
                Hyper-V\New-VMSwitch -Name $x.name -NetAdapterName @(Resolve-Adapters $x.refs) -EnableEmbeddedTeaming $true -AllowManagementOS $x.mgmt -MinimumBandwidthMode Weight | Out-Null
                if ($x.mgmt -and $x.vlan -gt 0) { Set-ManagementVlan $x.name $x.vlan 30 }
                foreach ($m in @($x.untag)) { $port = Get-NetAdapter -Physical -ErrorAction SilentlyContinue | Where-Object { $_.MacAddress -eq $m } | Select-Object -First 1; if ($port) { Set-NetAdapterAdvancedProperty -Name $port.Name -RegistryKeyword 'VlanID' -RegistryValue '0' } }
                Hyper-V\Set-VMSwitchTeam -Name $x.name -LoadBalancingAlgorithm $x.lb
            } $x
        } elseif ($wanted.Count -gt 1) {
            Plan-Change ('Create the NIC team Team-' + $swName + ' on ' + ($shown -join ', ') + ' (switch independent, dynamic) and the switch ' + $swName + ' on it' + $(if ($x.mgmt) { ', the host keeps a network adapter on it' } else { '' }) + $tagText) {
                param($x)
                New-NetLbfoTeam -Name ('Team-' + $x.name) -TeamMembers @(Resolve-Adapters $x.refs) -TeamingMode SwitchIndependent -LoadBalancingAlgorithm Dynamic -Confirm:$false | Out-Null
                Hyper-V\New-VMSwitch -Name $x.name -NetAdapterName ('Team-' + $x.name) -AllowManagementOS $x.mgmt -MinimumBandwidthMode Weight | Out-Null
                if ($x.mgmt -and $x.vlan -gt 0) { Set-ManagementVlan $x.name $x.vlan 30 }
                foreach ($m in @($x.untag)) { $port = Get-NetAdapter -Physical -ErrorAction SilentlyContinue | Where-Object { $_.MacAddress -eq $m } | Select-Object -First 1; if ($port) { Set-NetAdapterAdvancedProperty -Name $port.Name -RegistryKeyword 'VlanID' -RegistryValue '0' } }
            } $x
        } else {
            Plan-Change ('Create the switch ' + $swName + ' on ' + $shown[0] + $(if ($x.mgmt) { ', the host keeps a network adapter on it' } else { '' }) + $tagText) {
                param($x)
                Hyper-V\New-VMSwitch -Name $x.name -NetAdapterName @(Resolve-Adapters $x.refs)[0] -AllowManagementOS $x.mgmt -MinimumBandwidthMode Weight | Out-Null
                if ($x.mgmt -and $x.vlan -gt 0) { Set-ManagementVlan $x.name $x.vlan 30 }
                foreach ($m in @($x.untag)) { $port = Get-NetAdapter -Physical -ErrorAction SilentlyContinue | Where-Object { $_.MacAddress -eq $m } | Select-Object -First 1; if ($port) { Set-NetAdapterAdvancedProperty -Name $port.Name -RegistryKeyword 'VlanID' -RegistryValue '0' } }
            } $x
        }
        if ($x.mgmt) {
            $holds = @(Get-NetIPAddress -AddressFamily IPv4 -ErrorAction SilentlyContinue | Where-Object { $wanted -contains $_.InterfaceAlias -and $_.PrefixOrigin -ne 'WellKnown' })
            if ($holds.Count -gt 0) { Note ('Hyper-V moves this node''s address ' + (($holds | ForEach-Object { $_.IPAddress }) -join ', ') + ' to vEthernet (' + $swName + '): the remote session drops for a few seconds (longer if the management VLAN changes too). Afterwards the application waits for this node to answer over WinRM again and checks its address, gateway, DNS and the cluster''s address.') }
        }
    }
}
`, vmPSQuote(sw.Name), hvBuildAdapterRefs(node, adapters), psBool(sw.ManagementOS), vmPSQuote(sw.LoadBalancing), hvBuildVLANNumber(sw))
		if sw.ManagementOS && sw.ManagementVLAN != "" {
			fmt.Fprintf(&s, `
if (-not $existing) {
    Note ('After this change the node''s management traffic is tagged with VLAN ' + %[2]s + ': every port of ' + %[1]s + ' must carry VLAN ' + %[2]s + ' tagged, and a port the node reaches untagged now must be changed at the same time, or the node loses its connection during this step.')
} else {
    # The switch exists (made earlier, or by hand): find its management
    # adapter by switch, never by an assumed name.
    $mgmtVnic = Find-ManagementAdapter %[1]s 0
    $vlan = $null
    if ($mgmtVnic) { $vlan = Hyper-V\Get-VMNetworkAdapterVlan -VMNetworkAdapter $mgmtVnic -ErrorAction SilentlyContinue }
    if (-not $mgmtVnic) { Note ('Switch ' + %[1]s + ' has no host network adapter, so there is no management adapter to tag with VLAN ' + %[2]s + '.') }
    elseif (-not $vlan -or [string]$vlan.OperationMode -ne 'Access' -or [int]$vlan.AccessVlanId -ne %[2]s) {
        Note ('After this change the node''s management traffic is tagged with VLAN ' + %[2]s + ': every port of ' + %[1]s + ' must carry VLAN ' + %[2]s + ' tagged, and a port the node reaches untagged now must be changed at the same time, or the node loses its connection during this step.')
        Plan-Change ('Tag the host''s management adapter ' + $mgmtVnic.Name + ' on ' + %[1]s + ' with VLAN ' + %[2]s + ' (the switch ports must be trunks that carry it)') { param($x) Set-ManagementVlan $x.name $x.vlan 30 } @{ name = %[1]s; vlan = %[2]s }
    }
}
`, vmPSQuote(sw.Name), sw.ManagementVLAN)
		}
		if sw.MTU == 9000 {
			fmt.Fprintf(&s, `
foreach ($ref in %s) {
    $adapterName = Resolve-AdapterName $ref.name $ref.mac
    $value = Get-JumboValue $adapterName
    if ($value -ge 0 -and $value -lt 9000) { Plan-Change ('Turn on jumbo frames (9014) on ' + $ref.name) { param($r) Set-NetAdapterAdvancedProperty -Name (Resolve-AdapterName $r.name $r.mac) -RegistryKeyword '*JumboPacket' -RegistryValue 9014 } $ref }
    elseif ($value -lt 0) { Note ($ref.name + ' has no jumbo frame setting.') }
}
`, hvBuildAdapterRefs(node, adapters))
		}
	}
	for _, nic := range plan.HostNICs {
		ip := node.HostIPs[nic.Name]
		address, prefix := ip, "24"
		if slash := strings.Index(ip, "/"); slash > 0 {
			address, prefix = ip[:slash], ip[slash+1:]
		}
		if nic.Switch == "" {
			// A physical adapter of its own: only its address is set.
			wanted, mac := hvBuildAdapterRef(node, node.HostAdapters[nic.Name])
			fmt.Fprintf(&s, `
$adapterName = Resolve-AdapterName %[1]s %[5]s
$adapter = Get-NetAdapter -Name $adapterName -Physical -ErrorAction SilentlyContinue
if (-not $adapter) { Block ('There is no physical adapter named ' + %[1]s + ' for ' + %[6]s + '.') }
else {
    $binding = Get-NetAdapterBinding -Name $adapterName -ComponentID vms_pp -ErrorAction SilentlyContinue
    if ($binding -and $binding.Enabled) { Block ($adapterName + ' belongs to a virtual switch; ' + %[6]s + ' needs an adapter of its own.') }
    elseif (-not (Test-HasAddress $adapterName %[2]s)) { Plan-Change ('Give ' + $adapterName + ' the address ' + %[2]s + ' / %[4]s (/%[3]s) for ' + %[6]s + ' (' + %[7]s + '), not registered in DNS') { param($x) Set-StaticAddress $x } @{ alias = $adapterName; ip = %[2]s; prefix = %[3]s } }
    if ([string]$adapter.Status -ne 'Up') { Note ($adapterName + ' has no link (' + [string]$adapter.Status + '); check its cable and switch port.') }
}
`, vmPSQuote(wanted), vmPSQuote(address), prefix, hvBuildMaskOf(prefix), vmPSQuote(mac), vmPSQuote(nic.Name), vmPSQuote(hvBuildRoleNames()[nic.Role]))
			continue
		}
		jumbo := false
		for _, sw := range plan.Switches {
			if strings.EqualFold(sw.Name, nic.Switch) && sw.MTU == 9000 {
				jumbo = true
			}
		}
		fmt.Fprintf(&s, `
$nicName = %[1]s
$alias = 'vEthernet (' + $nicName + ')'
$vnic = Hyper-V\Get-VMNetworkAdapter -ManagementOS -Name $nicName -ErrorAction SilentlyContinue
if (-not $vnic) {
    Plan-Change ('Add the host network adapter ' + $nicName + ' (' + %[3]s + ') on switch ' + %[2]s) { param($x) Hyper-V\Add-VMNetworkAdapter -ManagementOS -Name $x.name -SwitchName $x.switch } @{ name = $nicName; switch = %[2]s }
} elseif ($vnic.SwitchName -ne %[2]s) {
    Note ('Host adapter ' + $nicName + ' already exists on switch ' + $vnic.SwitchName + '; it is left as it is.')
}
`, vmPSQuote(nic.Name), vmPSQuote(nic.Switch), vmPSQuote(hvBuildRoleNames()[nic.Role]))
		if nic.VLAN != "" {
			fmt.Fprintf(&s, `
$vlan = $null
if ($vnic) { $vlan = Hyper-V\Get-VMNetworkAdapterVlan -ManagementOS -VMNetworkAdapterName $nicName -ErrorAction SilentlyContinue }
if (-not $vlan -or [int]$vlan.AccessVlanId -ne %[1]s) { Plan-Change ('Put ' + $nicName + ' on VLAN %[1]s') { param($x) Hyper-V\Set-VMNetworkAdapterVlan -ManagementOS -VMNetworkAdapterName $x -Access -VlanId %[1]s } $nicName }
`, nic.VLAN)
		}
		fmt.Fprintf(&s, `
if (-not (Test-HasAddress $alias %[1]s)) { Plan-Change ('Give ' + $alias + ' the address ' + %[1]s + ' / %[3]s (/%[2]s), not registered in DNS') { param($x) Set-StaticAddress $x } @{ alias = $alias; ip = %[1]s; prefix = %[2]s } }
`, vmPSQuote(address), prefix, hvBuildMaskOf(prefix))
		if jumbo {
			s.WriteString(`
$value = -1
if ($vnic) { $value = Get-JumboValue $alias }
if ($value -lt 9000) { Plan-Change ('Turn on jumbo frames (9014) on ' + $alias) { param($n) Set-NetAdapterAdvancedProperty -Name $n -RegistryKeyword '*JumboPacket' -RegistryValue 9014 } $alias }
`)
		}
	}
	s.WriteString(hvBuildMatchAdaptersScript(plan, node))
	s.WriteString("}\n")
	return s.String()
}

func hvBuildDisksScript(plan hvBuildPlan) string {
	var s strings.Builder
	s.WriteString(`
$disks = @(Get-Disk)
`)
	for _, disk := range plan.Storage.Disks {
		letter := "$false"
		if disk.Use == "volume" {
			letter = "$true"
		}
		fmt.Fprintf(&s, `
$x = @{ id = %[1]s; label = %[2]s; fs = %[3]s; letter = %[4]s }
$disk = $disks | Where-Object { $_.UniqueId -eq $x.id } | Select-Object -First 1
if (-not $disk) { Block ('Disk ' + $x.label + ' (' + $x.id + ') is not visible on this node: connect storage first, then read the nodes again.') }
elseif ($disk.IsBoot -or $disk.IsSystem) { Block ('Disk ' + $disk.Number + ' holds Windows; it is never changed.') }
elseif ($disk.IsClustered) { Met ('Disk ' + $x.label + ' is already a cluster disk.') }
elseif ([string]$disk.PartitionStyle -eq 'RAW') {
    $size = [math]::Round($disk.Size / 1GB)
    Plan-Change ('Initialize disk ' + $disk.Number + ' (' + $disk.FriendlyName + ', ' + $size + ' GB) as GPT and format it ' + $x.fs + ' with the label ' + $x.label + $(if ($x.letter) { ' and a drive letter' } else { '' })) {
        param($x)
        $d = Get-Disk | Where-Object { $_.UniqueId -eq $x.id } | Select-Object -First 1
        if ([string]$d.PartitionStyle -ne 'RAW') { throw 'The disk is no longer empty; it was not changed.' }
        if ($d.IsOffline) { Set-Disk -Number $d.Number -IsOffline $false }
        if ($d.IsReadOnly) { Set-Disk -Number $d.Number -IsReadOnly $false }
        Initialize-Disk -Number $d.Number -PartitionStyle GPT
        if ($x.letter) { $p = New-Partition -DiskNumber $d.Number -UseMaximumSize -AssignDriveLetter } else { $p = New-Partition -DiskNumber $d.Number -UseMaximumSize }
        Format-Volume -Partition $p -FileSystem $x.fs -NewFileSystemLabel $x.label -AllocationUnitSize 65536 -Confirm:$false | Out-Null
    } $x
} else {
    $labelled = @(Get-Partition -DiskNumber $disk.Number -ErrorAction SilentlyContinue | Get-Volume -ErrorAction SilentlyContinue | Where-Object { $_.FileSystemLabel -eq $x.label })
    if ($labelled.Count -gt 0) { Met ('Disk ' + $disk.Number + ' is already formatted as ' + $x.label + '.') }
    else { Block ('Disk ' + $disk.Number + ' (' + $disk.FriendlyName + ') already holds partitions and is never changed. Choose an empty disk.') }
}
`, vmPSQuote(disk.UniqueID), vmPSQuote(disk.Label), vmPSQuote(disk.FileSystem), letter)
	}
	return s.String()
}

// hvBuildClusterHeader starts every cluster step: it runs on this computer
// with the cluster module.
func hvBuildClusterHeader() string {
	return `
if (-not (Get-Module -ListAvailable -Name FailoverClusters)) { Block 'Run Cluster tools on this computer first: the Failover Cluster Module for Windows PowerShell is missing here.' }
else {
Import-Module FailoverClusters
Note ('Runs on this computer (' + $env:COMPUTERNAME + ') with your Windows account ' + [Security.Principal.WindowsIdentity]::GetCurrent().Name + '.')
`
}

func hvBuildNodeNames(plan hvBuildPlan) []string {
	names := []string{}
	for _, node := range plan.Nodes {
		names = append(names, node.Name)
	}
	return names
}

func hvBuildValidateScript(plan hvBuildPlan) string {
	return hvBuildClusterHeader() + hvBuildReadyScript(plan, "validation") + fmt.Sprintf(`
$nodes = %[1]s
$include = @('Inventory', 'Network', 'System Configuration', 'Hyper-V Configuration')
$exists = $null
try { $exists = Get-Cluster -Name %[2]s -ErrorAction Stop } catch { }
$withStorage = %[3]s
if ($withStorage -and $exists) { Note 'The cluster already exists, so the Storage tests are left out: they would take its disks offline.'; $withStorage = $false }
if ($withStorage) { $include += 'Storage' }
$text = 'Run cluster validation on ' + ($nodes -join ', ') + ' (' + ($include -join ', ') + ')'
if ($withStorage) { $text += '. The Storage tests take the shared disks offline briefly' }
Plan-Change $text {
    param($x)
    $name = Join-Path $env:TEMP ('Cluster-Validation-' + (Get-Date -Format 'yyyyMMdd-HHmmss'))
    $warnings = @()
    $report = Test-Cluster -Node $x.nodes -Include $x.include -ReportName $name -WarningVariable warnings -WarningAction SilentlyContinue
    $state.report = [string]$report.FullName
    $state.warnings = @($warnings | ForEach-Object { [string]$_ })
} @{ nodes = $nodes; include = $include }
# Optional: the Storage tests on one spare disk only. Its reservations are
# tested on every node without touching a cluster disk, CSV or witness.
$testDisk = %[4]s
if ($testDisk -and $withStorage) { Note 'The Storage tests already run on every available disk, so the test disk is not tested separately.' }
elseif ($testDisk) {
    $fine = $true
    $size = [uint64]0
    foreach ($node in $nodes) {
        $found = @()
        try { $found = @(Get-Disk -CimSession $node -ErrorAction Stop | Where-Object { [string]$_.UniqueId -eq $testDisk }) }
        catch { Block ('The disks of ' + $node + ' could not be read: ' + $_.Exception.Message); $fine = $false; continue }
        if ($found.Count -eq 0) { Block ('The test disk ' + $testDisk + ' is not visible on ' + $node + '. Present it to every node on the array, then preview again.'); $fine = $false; continue }
        if ($found.Count -gt 1) { Block ('More than one disk on ' + $node + ' has the ID ' + $testDisk + '.'); $fine = $false; continue }
        $disk = $found[0]
        $size = [uint64]$disk.Size
        if ($disk.IsClustered -and $exists) { Note ('The test disk is now a cluster disk on ' + $node + ', so it is not tested again: the cluster already exists.'); $fine = $false; break }
        if ($disk.IsClustered) { Block ('The test disk is a cluster disk, Cluster Shared Volume or witness on ' + $node + '. Choose a spare disk the cluster does not use.'); $fine = $false; continue }
        if ($disk.IsBoot -or $disk.IsSystem) { Block ('The test disk is the Windows disk of ' + $node + '.'); $fine = $false; continue }
        $partitions = @()
        if ([string]$disk.PartitionStyle -ne 'RAW') { $partitions = @(Get-Partition -CimSession $node -DiskNumber $disk.Number -ErrorAction SilentlyContinue | Where-Object { [string]$_.Type -ne 'Reserved' }) }
        if ($partitions.Count -gt 0) { Block ('The test disk holds ' + $partitions.Count + ' partition(s) on ' + $node + '. Only an empty disk is tested.'); $fine = $false }
    }
    if ($fine) {
        Plan-Change ('Run the Storage validation tests on the test disk ' + $testDisk + ' only (' + [Math]::Round($size / 1GB, 1) + ' GB) on ' + ($nodes -join ', ') + '. No other disk is passed to the tests') {
            param($x)
            $only = @(Get-Disk -CimSession $x.nodes[0] -ErrorAction Stop | Where-Object { [string]$_.UniqueId -eq $x.disk })
            if ($only.Count -ne 1) { throw 'The test disk is no longer visible; nothing was tested.' }
            $name = Join-Path $env:TEMP ('Cluster-Storage-Validation-' + (Get-Date -Format 'yyyyMMdd-HHmmss'))
            $warnings = @()
            $report = Test-Cluster -Node $x.nodes -Include 'Storage' -Disk $only[0] -ReportName $name -WarningVariable warnings -WarningAction SilentlyContinue
            $state.storageReport = [string]$report.FullName
            $state.storageWarnings = @($warnings | ForEach-Object { [string]$_ })
        } @{ nodes = $nodes; disk = $testDisk }
    }
}
}
`, psList(append(hvBuildMembers(plan), hvBuildNodeNames(plan)...)), vmPSQuote(vmNonEmpty(plan.Cluster.Name, "-")), psBool(plan.Cluster.StorageTests && !plan.Cluster.Join), vmPSQuote(plan.Cluster.TestDisk))
}

func hvBuildClusterScript(plan hvBuildPlan) string {
	ready := hvBuildReadyScript(plan, "creating the cluster")
	if plan.Cluster.Join {
		ready = hvBuildReadyScript(plan, "joining "+vmNonEmpty(plan.Cluster.Name, "the cluster"))
	}
	// Nodes already in the cluster are found first: their step is done, so
	// the readiness check leaves them out and they are never blocked.
	members := fmt.Sprintf(`
$clusterName = %[1]s
$nodes = %[2]s
$addresses = %[3]s
$short = { param($n) $t = ([string]$n).Trim().ToLower(); if ($t -match '^\d{1,3}(\.\d{1,3}){3}$') { return $t }; return $t.Split('.')[0] }
$exists = $null
try { $exists = Get-Cluster -Name $clusterName -ErrorAction Stop } catch { }
$members = @()
if ($exists) { $members = @(Get-ClusterNode -Cluster $clusterName -ErrorAction SilentlyContinue | ForEach-Object { & $short $_.Name }) }
$readySkip = @()
$memberOf = @{}
foreach ($node in $nodes) {
    $other = $null
    if ($members -notcontains (& $short $node)) { try { $other = Get-Cluster -Name $node -ErrorAction Stop } catch { } }
    if ($members -contains (& $short $node) -or ($other -and (& $short $other.Name) -eq (& $short $clusterName))) { $readySkip += $node; $memberOf[$node] = '' }
    elseif ($other) { $memberOf[$node] = [string]$other.Name }
}
`, vmPSQuote(plan.Cluster.Name), psList(hvBuildNodeNames(plan)), psList(plan.Cluster.Addresses))
	return hvBuildClusterHeader() + members + ready + hvBuildSVMJoinWarning(plan) + fmt.Sprintf(`
if (-not $exists -and -not %[1]s) { Note ('Your account must be allowed to create the computer object ' + $clusterName + ' in Active Directory, or it must be prestaged and disabled.') }
if ($exists) {
    Note ('Cluster ' + $clusterName + ' exists with nodes ' + ($members -join ', ') + '.')
    foreach ($node in $nodes) {
        if ($readySkip -contains $node) { Met ('Already a member: ' + $node + ' is a node of cluster ' + $clusterName + '.'); continue }
        if ($memberOf[$node]) { Block ($node + ' is already in another cluster, ' + $memberOf[$node] + '. Remove it from that cluster first; a node belongs to one cluster only.'); continue }
        Plan-Change ('Add node ' + $node + ' to cluster ' + $clusterName + ' without adding storage') { param($x) Add-ClusterNode -Cluster $x.cluster -Name $x.node -NoStorage | Out-Null } @{ cluster = $clusterName; node = $node }
    }
} elseif (%[1]s) {
    Block ('Cluster ' + $clusterName + ' was not found from this computer. Nothing is created: check that this computer is in the cluster''s domain and read the cluster again in step 1.')
} else {
    foreach ($node in $nodes) {
        if ($memberOf[$node]) { Block ($node + ' is already in another cluster, ' + $memberOf[$node] + '. Remove it from that cluster first; a node belongs to one cluster only.') }
    }
    Plan-Change ('Create the failover cluster ' + $clusterName + ' with ' + ($nodes -join ', ') + ' at ' + ($addresses -join ', ') + ', without storage') {
        param($x)
        New-Cluster -Name $x.cluster -Node $x.nodes -StaticAddress $x.addresses -NoStorage | Out-Null
    } @{ cluster = $clusterName; nodes = $nodes; addresses = $addresses }
}
}
`, psBool(plan.Cluster.Join))
}

func hvBuildCSVScript(plan hvBuildPlan) string {
	var s strings.Builder
	s.WriteString(hvBuildClusterHeader())
	fmt.Fprintf(&s, `
$clusterName = %s
$firstNode = %s
$cim = $null
try { $cim = New-CimSession -ComputerName $firstNode -ErrorAction Stop } catch { Block ('Could not read the disks of ' + $firstNode + ': ' + $_.Exception.Message) }
$available = @()
try { $available = @(Get-ClusterAvailableDisk -Cluster $clusterName -ErrorAction Stop) } catch { Block ('Could not read cluster ' + $clusterName + ': ' + $_.Exception.Message) }
$resources = @(Get-ClusterResource -Cluster $clusterName -ErrorAction SilentlyContinue)
$shared = @(Get-ClusterSharedVolume -Cluster $clusterName -ErrorAction SilentlyContinue | ForEach-Object { $_.Name })
$plain = { param($v) ([string]$v).Trim('{', '}').ToLower() }
`, vmPSQuote(plan.Cluster.Name), vmPSQuote(plan.Nodes[0].Name))
	for _, disk := range plan.Storage.Disks {
		if disk.Use != "csv" && disk.Use != "witness" {
			continue
		}
		fmt.Fprintf(&s, `
$x = @{ cluster = $clusterName; id = %[1]s; label = %[2]s; csv = %[3]s }
if ($cim) {
    $resource = $resources | Where-Object { $_.Name -eq $x.label -and [string]$_.ResourceType -eq 'Physical Disk' }
    if (-not $resource) {
        $disk = Get-Disk -CimSession $cim | Where-Object { $_.UniqueId -eq $x.id } | Select-Object -First 1
        if (-not $disk) { Block ('Disk ' + $x.label + ' is not visible on ' + $firstNode + '.') }
        elseif ([string]$disk.PartitionStyle -eq 'RAW') { Block ('Disk ' + $x.label + ' is not prepared yet: run Prepare disks first.') }
        else {
            $match = @($available | Where-Object { (& $plain $_.Id) -eq (& $plain $disk.Guid) -or ($disk.Signature -and (& $plain $_.Id) -eq ([string]$disk.Signature).ToLower()) })
            if ($match.Count -eq 0) { $match = @($available | Where-Object { [uint64]$_.Size -eq [uint64]$disk.Size }) }
            if ($match.Count -ne 1) { Block ('The cluster does not offer disk ' + $x.label + ' (' + [math]::Round($disk.Size / 1GB) + ' GB) as an available disk. It must be visible to every node.') }
            else {
                $x.guid = $match[0].Id
                Plan-Change ('Add disk ' + $x.label + ' (' + [math]::Round($disk.Size / 1GB) + ' GB) to cluster ' + $x.cluster + ' as ' + $x.label) {
                    param($x)
                    $added = Get-ClusterAvailableDisk -Cluster $x.cluster | Where-Object { $_.Id -eq $x.guid } | Add-ClusterDisk
                    $added.Name = $x.label
                } $x
                if ($x.csv) { Plan-Change ('Make ' + $x.label + ' a Cluster Shared Volume') { param($x) Add-ClusterSharedVolume -Cluster $x.cluster -Name $x.label | Out-Null } $x }
            }
        }
    } elseif ($x.csv -and $shared -notcontains $x.label) {
        Plan-Change ('Make cluster disk ' + $x.label + ' a Cluster Shared Volume') { param($x) Add-ClusterSharedVolume -Cluster $x.cluster -Name $x.label | Out-Null } $x
    } elseif ($x.csv) {
        $path = @(Get-ClusterSharedVolume -Cluster $clusterName -Name $x.label | ForEach-Object { $_.SharedVolumeInfo } | ForEach-Object { $_.FriendlyVolumeName })
        Note ($x.label + ' is a Cluster Shared Volume at ' + ($path -join ', ') + '.')
    } else {
        Note ($x.label + ' is a cluster disk.')
    }
}
`, vmPSQuote(disk.UniqueID), vmPSQuote(disk.Label), psBool(disk.Use == "csv"))
	}
	s.WriteString("if ($cim) { Remove-CimSession -CimSession $cim }\n}\n")
	return s.String()
}

func hvBuildQuorumScript(plan hvBuildPlan) string {
	var s strings.Builder
	s.WriteString(hvBuildClusterHeader())
	fmt.Fprintf(&s, `
$clusterName = %s
$quorum = $null
try { $quorum = Get-ClusterQuorum -Cluster $clusterName -ErrorAction Stop } catch { Block ('Could not read cluster ' + $clusterName + ': ' + $_.Exception.Message) }
$current = ''
if ($quorum -and $quorum.QuorumResource) { $current = [string]$quorum.QuorumResource.Name }
`, vmPSQuote(plan.Cluster.Name))
	switch plan.Cluster.Witness {
	case "disk":
		label := ""
		for _, disk := range plan.Storage.Disks {
			if disk.Use == "witness" {
				label = disk.Label
			}
		}
		fmt.Fprintf(&s, `
if ($quorum) {
    $resource = Get-ClusterResource -Cluster $clusterName -Name %[1]s -ErrorAction SilentlyContinue
    if (-not $resource) { Block 'Run Cluster Shared Volumes first: the witness disk is not a cluster disk yet.' }
    elseif ($current -eq %[1]s) { Met ('The disk witness is ' + %[1]s + '.') }
    else { Plan-Change ('Use cluster disk ' + %[1]s + ' as the disk witness') { param($x) Set-ClusterQuorum -Cluster $x.cluster -DiskWitness $x.disk | Out-Null } @{ cluster = $clusterName; disk = %[1]s } }
}
`, vmPSQuote(label))
	case "fileshare":
		fmt.Fprintf(&s, `
if ($quorum) {
    $path = ''
    $witness = Get-ClusterResource -Cluster $clusterName -ErrorAction SilentlyContinue | Where-Object { [string]$_.ResourceType -eq 'File Share Witness' } | Select-Object -First 1
    if ($witness) { $path = [string]($witness | Get-ClusterParameter -Name SharePath).Value }
    if ($path -eq %[1]s) { Met ('The file share witness is ' + $path + '.') }
    else { Plan-Change ('Use the file share witness ' + %[1]s + ' (the cluster''s computer account ' + $clusterName + '$ needs Full Control of the share and folder)') { param($x) Set-ClusterQuorum -Cluster $x.cluster -FileShareWitness $x.path | Out-Null } @{ cluster = $clusterName; path = %[1]s } }
}
`, vmPSQuote(plan.Cluster.WitnessShare))
	case "cloud":
		fmt.Fprintf(&s, `
if ($quorum) {
    $account = ''
    $witness = Get-ClusterResource -Cluster $clusterName -ErrorAction SilentlyContinue | Where-Object { [string]$_.ResourceType -eq 'Cloud Witness' } | Select-Object -First 1
    if ($witness) { $account = [string]($witness | Get-ClusterParameter -Name AccountName).Value }
    if ($account -eq %[1]s) { Met ('The cloud witness uses storage account ' + $account + '.') }
    elseif (-not $Secrets -or -not $Secrets.cloudKey) { Block 'Type the storage account''s access key (it is used for this step only and never saved).' }
    elseif ((Get-Build) -lt 14393) { Block 'A cloud witness needs Windows Server 2016 or later.' }
    else { Plan-Change ('Use a cloud witness in Azure storage account ' + %[1]s) { param($x) Set-ClusterQuorum -Cluster $x.cluster -CloudWitness -AccountName $x.account -AccessKey $Secrets.cloudKey | Out-Null } @{ cluster = $clusterName; account = %[1]s } }
}
`, vmPSQuote(plan.Cluster.CloudAccount))
	default:
		s.WriteString(`
if ($quorum) {
    if (-not $current) { Note 'The cluster uses node majority with no witness.' }
    else { Plan-Change ('Remove the witness ' + $current + ' from the quorum (node majority only, not recommended)') { param($x) Set-ClusterQuorum -Cluster $x -NoWitness | Out-Null } $clusterName }
}
`)
	}
	s.WriteString("}\n")
	return s.String()
}

// hvBuildMaskOf gives the dotted subnet mask of a prefix length typed as
// text, for the change list (masks are shown in full, netmask.go).
func hvBuildMaskOf(prefix string) string {
	n, err := strconv.Atoi(prefix)
	if err != nil {
		return ""
	}
	return ipv4MaskText(n)
}

// hvBuildSubnet returns the network of an address/prefix as text.
func hvBuildSubnet(cidr string) (string, string) {
	_, network, err := net.ParseCIDR(cidr)
	if err != nil {
		return "", ""
	}
	return network.IP.String(), net.IP(network.Mask).String()
}

func hvBuildClusterNetworksScript(plan hvBuildPlan) string {
	var s strings.Builder
	s.WriteString(hvBuildClusterHeader())
	wanted := []string{}
	first := plan.Nodes[0]
	for _, nic := range plan.HostNICs {
		address, mask := hvBuildSubnet(first.HostIPs[nic.Name])
		if address == "" {
			continue
		}
		role := 1
		name := nic.Name
		if nic.Role == "storage" {
			role = 0
		}
		wanted = append(wanted, fmt.Sprintf("@{ address = %s; mask = %s; name = %s; role = %d; migration = %s }", vmPSQuote(address), vmPSQuote(mask), vmPSQuote(name), role, psBool(nic.Role == "livemigration")))
	}
	for _, nic := range first.Storage {
		address, mask := hvBuildSubnet(nic.IP)
		if address == "" {
			continue
		}
		wanted = append(wanted, fmt.Sprintf("@{ address = %s; mask = %s; name = %s; role = 0; migration = $false }", vmPSQuote(address), vmPSQuote(mask), vmPSQuote("iSCSI-"+hvBuildCleanName(nic.Adapter))))
	}
	fmt.Fprintf(&s, `
$clusterName = %[1]s
$wanted = @(%[2]s)
$networks = @()
try { $networks = @(Get-ClusterNetwork -Cluster $clusterName -ErrorAction Stop) } catch { Block ('Could not read cluster ' + $clusterName + ': ' + $_.Exception.Message) }
$roleText = @{ 0 = 'none (no cluster traffic)'; 1 = 'cluster only'; 3 = 'cluster and client' }
$migrationIds = @()
$usedNames = @($networks | ForEach-Object { $_.Name })
foreach ($want in $wanted) {
    $network = $networks | Where-Object { $_.Address -eq $want.address -and $_.AddressMask -eq $want.mask } | Select-Object -First 1
    if (-not $network) { Note ('No cluster network uses ' + $want.address + ' / ' + $want.mask + ' (for ' + $want.name + ') yet.'); continue }
    if ($want.migration) { $migrationIds += [string]$network.Id }
    $x = @{ cluster = $clusterName; address = $want.address; mask = $want.mask; name = $want.name; role = $want.role }
    if ($network.Name -ne $want.name) {
        if ($usedNames -contains $want.name) { Note ('Another cluster network is already named ' + $want.name + '; ' + $network.Name + ' keeps its name.') }
        else { Plan-Change ('Rename cluster network ' + $network.Name + ' (' + $want.address + ') to ' + $want.name) { param($x) $n = Get-ClusterNetwork -Cluster $x.cluster | Where-Object { $_.Address -eq $x.address -and $_.AddressMask -eq $x.mask }; $n.Name = $x.name } $x }
    }
    if ([int]$network.Role -ne $want.role) {
        Plan-Change ('Set the role of cluster network ' + $want.name + ' to ' + $roleText[[int]$want.role]) { param($x) $n = Get-ClusterNetwork -Cluster $x.cluster | Where-Object { $_.Address -eq $x.address -and $_.AddressMask -eq $x.mask }; $n.Role = $x.role } $x
    }
}
if ($networks.Count -gt 0 -and $migrationIds.Count -gt 0) {
    $exclude = @($networks | Where-Object { $migrationIds -notcontains [string]$_.Id } | ForEach-Object { [string]$_.Id } | Sort-Object)
    $type = Get-ClusterResourceType -Cluster $clusterName -Name 'Virtual Machine' -ErrorAction SilentlyContinue
    if (-not $type) { Block 'The cluster has no Virtual Machine resource type: install Hyper-V on every node first.' }
    else {
        $current = @(([string]($type | Get-ClusterParameter -Name MigrationExcludeNetworks).Value).Split(';') | Where-Object { $_ } | Sort-Object)
        if (($current -join ';') -ne ($exclude -join ';')) {
            $names = @($networks | Where-Object { $migrationIds -contains [string]$_.Id } | ForEach-Object { $_.Name })
            Plan-Change ('Live migrate only over ' + ($names -join ', ') + ' (the other cluster networks are excluded)') { param($x) Get-ClusterResourceType -Cluster $x.cluster -Name 'Virtual Machine' | Set-ClusterParameter -Name MigrationExcludeNetworks -Value ($x.exclude -join ';') } @{ cluster = $clusterName; exclude = $exclude }
        } else { Note 'Live migration already uses only its own network.' }
    }
} elseif ($migrationIds.Count -eq 0) { Note 'The plan has no live migration adapter, so live migration may use any cluster network.' }
}
`, vmPSQuote(plan.Cluster.Name), strings.Join(wanted, "; "))
	return s.String()
}

func hvBuildHostSettingsScript(plan hvBuildPlan, computer string) string {
	var s strings.Builder
	// Live migration networks come from the plan's own nodes; an existing
	// host outside them keeps its own.
	_, isNode := hvBuildNodeByName(hvBuildActive(plan), computer)
	settings := plan.Settings
	subnets := []string{}
	for _, nic := range plan.HostNICs {
		if nic.Role != "livemigration" || len(plan.Nodes) == 0 {
			continue
		}
		address, mask := hvBuildSubnet(plan.Nodes[0].HostIPs[nic.Name])
		if address != "" {
			ones, _ := net.IPMask(net.ParseIP(mask).To4()).Size()
			subnets = append(subnets, fmt.Sprintf("%s/%d", address, ones))
		}
	}
	fmt.Fprintf(&s, `
if (-not (Get-Command -Module Hyper-V -Name Get-VMHost -ErrorAction SilentlyContinue)) { Block 'Install roles first: the Hyper-V module is missing (and restart the node).' }
else {
$vmHost = Hyper-V\Get-VMHost
$x = @{ auth = %[1]s; max = %[2]d; storage = %[3]d; performance = %[4]s }
if (-not $vmHost.VirtualMachineMigrationEnabled) { Plan-Change 'Turn on live migration' { Hyper-V\Enable-VMMigration } }
if ([string]$vmHost.VirtualMachineMigrationAuthenticationType -ne $x.auth) { Plan-Change ('Use ' + $x.auth + ' authentication for live migration') { param($x) Hyper-V\Set-VMHost -VirtualMachineMigrationAuthenticationType $x.auth } $x }
if ([int]$vmHost.MaximumVirtualMachineMigrations -ne $x.max) { Plan-Change ('Allow ' + $x.max + ' simultaneous live migrations') { param($x) Hyper-V\Set-VMHost -MaximumVirtualMachineMigrations $x.max } $x }
if ([int]$vmHost.MaximumStorageMigrations -ne $x.storage) { Plan-Change ('Allow ' + $x.storage + ' simultaneous storage migrations') { param($x) Hyper-V\Set-VMHost -MaximumStorageMigrations $x.storage } $x }
if ($vmHost.PSObject.Properties['VirtualMachineMigrationPerformanceOption'] -and [string]$vmHost.VirtualMachineMigrationPerformanceOption -ne $x.performance) { Plan-Change ('Use ' + $x.performance + ' for live migration traffic') { param($x) Hyper-V\Set-VMHost -VirtualMachineMigrationPerformanceOption $x.performance } $x }
`, vmPSQuote(settings.MigrationAuth), settings.MaxMigrations, settings.MaxStorageMigrations, vmPSQuote(settings.Performance))
	if settings.MigrationAuth == "Kerberos" {
		s.WriteString("Note 'Kerberos live migration outside the cluster needs constrained delegation for each node in Active Directory (Microsoft Virtual System Migration Service and cifs). Moves inside a failover cluster do not.'\n")
	}
	if !plan.Cluster.Enabled && isNode && len(subnets) > 0 {
		fmt.Fprintf(&s, `
$subnets = %s
if ($vmHost.UseAnyNetworkForMigration) { Plan-Change 'Live migrate only over the chosen networks' { Hyper-V\Set-VMHost -UseAnyNetworkForMigration $false } }
$have = @(Hyper-V\Get-VMMigrationNetwork -ErrorAction SilentlyContinue | ForEach-Object { $_.Subnet })
foreach ($subnet in $subnets) { if ($have -notcontains $subnet) { Plan-Change ('Add ' + $subnet + ' as a live migration network') { param($n) Hyper-V\Add-VMMigrationNetwork $n } $subnet } }
`, psList(subnets))
	}
	for _, folder := range []struct{ path, property, flag, what string }{
		{settings.VHDPath, "VirtualHardDiskPath", "VirtualHardDiskPath", "virtual hard disk"},
		{settings.VMPath, "VirtualMachinePath", "VirtualMachinePath", "virtual machine"},
	} {
		if folder.path == "" {
			continue
		}
		fmt.Fprintf(&s, `
$folder = %[1]s
if (-not (Test-Path -LiteralPath $folder -PathType Container)) { Plan-Change ('Create the folder ' + $folder) { param($p) New-Item -ItemType Directory -Path $p -Force | Out-Null } $folder }
if ([string]$vmHost.%[2]s -ne $folder) { Plan-Change ('Make ' + $folder + ' the default %[4]s folder') { param($p) Hyper-V\Set-VMHost -%[3]s $p } $folder }
`, vmPSQuote(folder.path), folder.property, folder.flag, folder.what)
	}
	s.WriteString(hvBuildMoreSettingsScript(plan, computer))
	s.WriteString("}\n")
	return s.String()
}

// hvBuildNetworkMap returns the plan's VM networks as the migration plan's
// network map entries (port group to switch and VLAN).
func hvBuildNetworkMap(plan hvBuildPlan) map[string]vmNetworkMap {
	out := map[string]vmNetworkMap{}
	for _, network := range plan.Networks {
		if network.Switch == "" {
			continue
		}
		out[strings.ToLower(network.Portgroup)] = vmNetworkMap{Source: network.Portgroup, SourceVLAN: network.SourceVLAN, TargetName: network.Switch, TargetVLAN: network.VLAN}
	}
	return out
}

// hvBuildApplyNetworkMap writes the plan's VM networks into a migration
// plan's network map, for the port groups the migration plan lists.
func hvBuildApplyNetworkMap(build hvBuildPlan, migration vmPlan) (vmPlan, int) {
	mapping := hvBuildNetworkMap(build)
	changed := 0
	for index := range migration.Networks {
		entry, ok := mapping[strings.ToLower(migration.Networks[index].Source)]
		if !ok {
			continue
		}
		if migration.Networks[index].TargetName != entry.TargetName || migration.Networks[index].TargetVLAN != entry.TargetVLAN {
			migration.Networks[index].TargetName = entry.TargetName
			migration.Networks[index].TargetVLAN = entry.TargetVLAN
			changed++
		}
	}
	return migration, changed
}
