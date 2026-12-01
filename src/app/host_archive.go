package main

// The host archive (2026-12-01, owner: "I need a way to retain info and
// details of removed hosts to continue a plan between software restarts
// throughout the project"). An MSP converting ESXi hosts to Hyper-V on the
// same hardware removes each host from vCenter, wipes it and rebuilds it.
// From then on no discovery read knows the host, and a discovery folder's
// History keeps only its newest reads. So every host and cluster any read
// (vCenter, ESXi or Hyper-V) has ever shown is kept here, in its own file
// under LocalAppData "Host-Archive": hardware, firmware, NICs and MACs,
// addresses, VLANs, switches, VMkernel ports, storage adapters and LUNs,
// the datastores and networks it used, and its settings, as the last read
// that saw it reported them.
//
// A record is never pruned. Closing a Discovery tab, Forget, History
// pruning and deleting a discovery folder leave it alone; only Delete
// record moves it to Host-Archive\Deleted. A host a later complete read of
// the same server no longer lists is shown as Removed (with when it was
// last seen); one the read lists but cannot reach is Offline. Opening an
// older saved inventory never makes a newer record older.
//
// Records only describe. Build Hyper-V hosts drafts a plan from them
// (hostArchiveInventory turns records back into an inventory, so every
// draft rule applies unchanged) and finds a rebuilt server's former ESXi
// layout among them by MAC address. Nothing here reads or changes a host.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// hostArchiveSchema is the record file format.
const hostArchiveSchema = 1

// hostArchiveMaxVMNames caps the VM names kept per host.
const hostArchiveMaxVMNames = 500

// Platforms and kinds of records.
const (
	hostArchiveVSphere = "vsphere"
	hostArchiveHyperV  = "hyperv"
	hostArchiveHost    = "host"
	hostArchiveCluster = "cluster"
)

// Record statuses (derived on every listing, never stored).
const (
	hostArchivePresent = "present"
	hostArchiveOffline = "offline"
	hostArchiveRemoved = "removed"
)

// hostArchiveRecord is one host or cluster as the newest read that showed
// it reported it.
type hostArchiveRecord struct {
	Schema     int    `json:"schema"`
	Key        string `json:"key"`
	Kind       string `json:"kind"`
	Platform   string `json:"platform"`
	Server     string `json:"server"`
	ServerType string `json:"serverType"`
	Product    string `json:"product,omitempty"`
	Datacenter string `json:"datacenter,omitempty"`
	Cluster    string `json:"cluster,omitempty"`
	Name       string `json:"name"`
	// FirstSeen and LastSeen are the read times (the inventory's
	// CollectedAt) of the oldest and newest reads that listed it.
	FirstSeen time.Time `json:"firstSeen"`
	LastSeen  time.Time `json:"lastSeen"`
	ReadBy    string    `json:"readBy,omitempty"`
	// Host is the full host entry (with Details) of a host record.
	Host *vmHost `json:"host,omitempty"`
	// ClusterInfo and Members describe a cluster record.
	ClusterInfo *vmCluster `json:"clusterInfo,omitempty"`
	Members     []string   `json:"members,omitempty"`
	// What the host or cluster used: the datastores it mounted, the
	// networks of its datacenter, its distributed switches, and the VMs it
	// ran at that read.
	Datastores []vmDatastore         `json:"datastores"`
	Networks   []vmNetwork           `json:"networks"`
	Switches   []vmDistributedSwitch `json:"switches,omitempty"`
	VMNames    []string              `json:"vmNames,omitempty"`
}

// hostArchiveServer is the newest complete read of one server.
type hostArchiveServer struct {
	Server   string    `json:"server"`
	Platform string    `json:"platform"`
	LastRead time.Time `json:"lastRead"`
}

// hostArchiveSummary is one record as the page lists it.
type hostArchiveSummary struct {
	Key          string    `json:"key"`
	Kind         string    `json:"kind"`
	Platform     string    `json:"platform"`
	Server       string    `json:"server"`
	ServerType   string    `json:"serverType"`
	Datacenter   string    `json:"datacenter,omitempty"`
	Cluster      string    `json:"cluster,omitempty"`
	Name         string    `json:"name"`
	Status       string    `json:"status"`
	Why          string    `json:"why,omitempty"`
	FirstSeen    time.Time `json:"firstSeen"`
	LastSeen     time.Time `json:"lastSeen"`
	ServerRead   time.Time `json:"serverRead,omitempty"`
	ManagementIP string    `json:"managementIp,omitempty"`
	Model        string    `json:"model,omitempty"`
	Serial       string    `json:"serial,omitempty"`
	Version      string    `json:"version,omitempty"`
	CPU          string    `json:"cpu,omitempty"`
	MemoryBytes  int64     `json:"memoryBytes,omitempty"`
	NICs         int       `json:"nics"`
	MACs         []string  `json:"macs,omitempty"`
	VLANs        []string  `json:"vlans,omitempty"`
	Datastores   int       `json:"datastores"`
	VMs          int       `json:"vms"`
	Members      []string  `json:"members,omitempty"`
	// Buildable is true for a host record Build Hyper-V hosts can draft
	// from: any Hyper-V host, or an ESXi host whose adapters were read.
	Buildable bool `json:"buildable"`
	// HostName is the host's own DNS name when it was read by address.
	HostName string `json:"hostName,omitempty"`
	// NICsRead is false when the read that made the record did not list
	// physical adapters (Hyper-V reads before 3.4.9), so 0 means unknown.
	NICsRead bool `json:"nicsRead"`
	// Also lists the other records of the same machine or cluster (read
	// through another server, by address or by name), shown in this row.
	Also []hostArchiveAlias `json:"also,omitempty"`
}

// hostArchive is the store. Its folder holds servers.json and one file per
// record under Records.
type hostArchive struct {
	mu      sync.Mutex
	folder  string
	servers map[string]hostArchiveServer
	loaded  bool
	// serial changes on every write, so the page knows to ask again.
	serial int
}

func newHostArchive(folder string) *hostArchive {
	return &hostArchive{folder: folder, servers: map[string]hostArchiveServer{}}
}

// hostArchivePlatformOf is the platform of an inventory.
func hostArchivePlatformOf(inventory *vmInventory) string {
	if inventory != nil && strings.EqualFold(inventory.ServerType, hypervServerType) {
		return hostArchiveHyperV
	}
	return hostArchiveVSphere
}

// hostArchiveKey names one record: platform, server, kind and name, lower
// case.
func hostArchiveKey(platform, server, kind, datacenter, name string) string {
	parts := []string{platform, strings.TrimSpace(server), kind}
	if kind == hostArchiveCluster {
		parts = append(parts, strings.TrimSpace(datacenter))
	}
	parts = append(parts, strings.TrimSpace(name))
	return strings.ToLower(strings.Join(parts, "|"))
}

func hostArchiveServerKey(platform, server string) string {
	return strings.ToLower(platform + "|" + strings.TrimSpace(server))
}

// hostArchiveFileName is a record's file name: a hash of its key, so any
// server or host name is safe on disk.
func hostArchiveFileName(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:12]) + ".json"
}

// hostArchiveComplete reports whether a read lists every host of its
// server, so hosts it lacks can be called removed. A Hyper-V read of one
// cluster node only (Read every node unticked) does not.
func hostArchiveComplete(inventory *vmInventory) bool {
	if inventory == nil || inventory.CollectedAt.IsZero() {
		return false
	}
	if hostArchivePlatformOf(inventory) == hostArchiveHyperV {
		for _, warning := range inventory.Warnings {
			if strings.Contains(warning, "Only its own VMs were read") || strings.Contains(warning, "only that node was read") {
				return false
			}
		}
	}
	return true
}

// hostArchiveRecordsFrom makes the records one inventory holds.
func hostArchiveRecordsFrom(inventory *vmInventory) []hostArchiveRecord {
	if inventory == nil || strings.TrimSpace(inventory.Server) == "" {
		return nil
	}
	platform := hostArchivePlatformOf(inventory)
	at := inventory.CollectedAt
	base := hostArchiveRecord{Schema: hostArchiveSchema, Platform: platform, Server: inventory.Server, ServerType: inventory.ServerType, Product: inventory.Product, FirstSeen: at, LastSeen: at, ReadBy: inventory.CollectedBy}
	records := []hostArchiveRecord{}
	for index := range inventory.Hosts {
		host := inventory.Hosts[index]
		if strings.TrimSpace(host.Name) == "" {
			continue
		}
		record := base
		record.Kind, record.Name, record.Datacenter, record.Cluster = hostArchiveHost, host.Name, host.Datacenter, host.Cluster
		record.Key = hostArchiveKey(platform, inventory.Server, hostArchiveHost, host.Datacenter, host.Name)
		copied := host
		record.Host = &copied
		record.Datastores = hostArchiveDatastoresOf(inventory, []string{host.Name}, host.Datacenter)
		record.Networks = hostArchiveNetworksOf(inventory, host.Datacenter)
		record.Switches = hostArchiveSwitchesOf(inventory, []string{host.Name})
		record.VMNames = hostArchiveVMsOf(inventory, []string{host.Name})
		records = append(records, record)
	}
	for index := range inventory.Clusters {
		cluster := inventory.Clusters[index]
		if strings.TrimSpace(cluster.Name) == "" {
			continue
		}
		record := base
		record.Kind, record.Name, record.Datacenter, record.Cluster = hostArchiveCluster, cluster.Name, cluster.Datacenter, cluster.Name
		record.Key = hostArchiveKey(platform, inventory.Server, hostArchiveCluster, cluster.Datacenter, cluster.Name)
		copied := cluster
		record.ClusterInfo = &copied
		members := []string{}
		for _, host := range inventory.Hosts {
			if strings.EqualFold(host.Cluster, cluster.Name) && (cluster.Datacenter == "" || strings.EqualFold(host.Datacenter, cluster.Datacenter)) {
				members = append(members, host.Name)
			}
		}
		sort.Slice(members, func(i, j int) bool { return strings.ToLower(members[i]) < strings.ToLower(members[j]) })
		record.Members = members
		record.Datastores = hostArchiveDatastoresOf(inventory, members, cluster.Datacenter)
		record.Networks = hostArchiveNetworksOf(inventory, cluster.Datacenter)
		record.Switches = hostArchiveSwitchesOf(inventory, members)
		record.VMNames = hostArchiveVMsOf(inventory, members)
		records = append(records, record)
	}
	return records
}

func hostArchiveNamed(names []string, name string) bool {
	for _, n := range names {
		if strings.EqualFold(n, name) {
			return true
		}
	}
	return false
}

// hostArchiveDatastoresOf lists the datastores the hosts mount; an older
// inventory without mount lists gives its datacenter's datastores.
func hostArchiveDatastoresOf(inventory *vmInventory, hosts []string, datacenter string) []vmDatastore {
	out := []vmDatastore{}
	for _, store := range inventory.Datastores {
		if len(store.Hosts) == 0 {
			if datacenter == "" || store.Datacenter == "" || strings.EqualFold(store.Datacenter, datacenter) {
				out = append(out, store)
			}
			continue
		}
		for _, host := range store.Hosts {
			if hostArchiveNamed(hosts, host) {
				out = append(out, store)
				break
			}
		}
	}
	return out
}

func hostArchiveNetworksOf(inventory *vmInventory, datacenter string) []vmNetwork {
	out := []vmNetwork{}
	for _, network := range inventory.Networks {
		if datacenter == "" || network.Datacenter == "" || strings.EqualFold(network.Datacenter, datacenter) {
			out = append(out, network)
		}
	}
	return out
}

func hostArchiveSwitchesOf(inventory *vmInventory, hosts []string) []vmDistributedSwitch {
	out := []vmDistributedSwitch{}
	for _, sw := range inventory.Switches {
		for _, host := range sw.Hosts {
			if hostArchiveNamed(hosts, host) {
				out = append(out, sw)
				break
			}
		}
	}
	return out
}

func hostArchiveVMsOf(inventory *vmInventory, hosts []string) []string {
	out := []string{}
	for _, vm := range inventory.VMs {
		if hostArchiveNamed(hosts, vm.Host) && len(out) < hostArchiveMaxVMNames {
			out = append(out, vm.Name)
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i]) < strings.ToLower(out[j]) })
	return out
}

func (h *hostArchive) recordsFolder() string { return filepath.Join(h.folder, "Records") }

func (h *hostArchive) loadLocked() {
	if h.loaded {
		return
	}
	h.loaded = true
	data, err := os.ReadFile(filepath.Join(h.folder, "servers.json"))
	if err != nil {
		return
	}
	var list []hostArchiveServer
	if json.Unmarshal(data, &list) != nil {
		return
	}
	for _, s := range list {
		if strings.TrimSpace(s.Server) != "" && s.Platform != "" {
			h.servers[hostArchiveServerKey(s.Platform, s.Server)] = s
		}
	}
}

func hostArchiveWriteFile(path string, value any) error {
	raw, err := json.MarshalIndent(value, "", " ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func (h *hostArchive) saveServersLocked() error {
	list := []hostArchiveServer{}
	for _, s := range h.servers {
		list = append(list, s)
	}
	sort.Slice(list, func(i, j int) bool {
		return strings.ToLower(list[i].Platform+list[i].Server) < strings.ToLower(list[j].Platform+list[j].Server)
	})
	return hostArchiveWriteFile(filepath.Join(h.folder, "servers.json"), list)
}

func (h *hostArchive) readRecordLocked(key string) (*hostArchiveRecord, error) {
	data, err := os.ReadFile(filepath.Join(h.recordsFolder(), hostArchiveFileName(key)))
	if err != nil {
		return nil, err
	}
	var record hostArchiveRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, err
	}
	if record.Key != key {
		return nil, errors.New("the record does not match its file")
	}
	return &record, nil
}

// Ingest keeps every host and cluster an inventory lists. A record newer
// than the inventory is left as it is (only its first-seen time can move
// back), so opening an older saved inventory never replaces newer data.
// It reports how many records it wrote.
func (h *hostArchive) Ingest(inventory *vmInventory) (int, error) {
	if inventory == nil || inventory.CollectedAt.IsZero() {
		return 0, nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.loadLocked()
	written := 0
	var firstErr error
	for _, record := range hostArchiveRecordsFrom(inventory) {
		old, err := h.readRecordLocked(record.Key)
		if err == nil && old != nil {
			if !old.LastSeen.Before(record.LastSeen) {
				if old.FirstSeen.IsZero() || record.FirstSeen.Before(old.FirstSeen) {
					old.FirstSeen = record.FirstSeen
					if err := hostArchiveWriteFile(filepath.Join(h.recordsFolder(), hostArchiveFileName(old.Key)), old); err != nil && firstErr == nil {
						firstErr = err
					}
					written++
				}
				continue
			}
			if !old.FirstSeen.IsZero() && old.FirstSeen.Before(record.FirstSeen) {
				record.FirstSeen = old.FirstSeen
			}
		}
		if err := hostArchiveWriteFile(filepath.Join(h.recordsFolder(), hostArchiveFileName(record.Key)), record); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		written++
	}
	if hostArchiveComplete(inventory) {
		platform := hostArchivePlatformOf(inventory)
		key := hostArchiveServerKey(platform, inventory.Server)
		if current, ok := h.servers[key]; !ok || current.LastRead.Before(inventory.CollectedAt) {
			h.servers[key] = hostArchiveServer{Server: inventory.Server, Platform: platform, LastRead: inventory.CollectedAt}
			if err := h.saveServersLocked(); err != nil && firstErr == nil {
				firstErr = err
			}
			written++
		}
	}
	if written > 0 {
		h.serial++
	}
	return written, firstErr
}

// allLocked reads every record, newest first.
func (h *hostArchive) allLocked() []hostArchiveRecord {
	h.loadLocked()
	out := []hostArchiveRecord{}
	entries, err := os.ReadDir(h.recordsFolder())
	if err != nil {
		return out
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(h.recordsFolder(), entry.Name()))
		if err != nil {
			continue
		}
		var record hostArchiveRecord
		if json.Unmarshal(data, &record) != nil || record.Key == "" || hostArchiveFileName(record.Key) != entry.Name() {
			continue
		}
		out = append(out, record)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Platform != out[j].Platform {
			return out[i].Platform < out[j].Platform
		}
		if !strings.EqualFold(out[i].Server, out[j].Server) {
			return strings.ToLower(out[i].Server) < strings.ToLower(out[j].Server)
		}
		if out[i].Kind != out[j].Kind {
			return out[i].Kind == hostArchiveCluster
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

// Records returns every record.
func (h *hostArchive) Records() []hostArchiveRecord {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.allLocked()
}

// Get returns the records with these keys, in the order asked; a key with
// no record is an error.
func (h *hostArchive) Get(keys []string) ([]hostArchiveRecord, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.loadLocked()
	out := []hostArchiveRecord{}
	for _, key := range keys {
		record, err := h.readRecordLocked(strings.ToLower(strings.TrimSpace(key)))
		if err != nil {
			return nil, errors.New("a recorded host was not found; it may have been deleted")
		}
		out = append(out, *record)
	}
	return out, nil
}

// Delete moves a record, with the other records shown in its row, to
// Host-Archive\Deleted. It is the only way a record leaves the archive.
func (h *hostArchive) Delete(key string) error {
	key = strings.ToLower(strings.TrimSpace(key))
	h.mu.Lock()
	defer h.mu.Unlock()
	h.loadLocked()
	if _, err := h.readRecordLocked(key); err != nil {
		return errors.New("that record is not in the archive")
	}
	deleted := filepath.Join(h.folder, "Deleted")
	if err := os.MkdirAll(deleted, 0o700); err != nil {
		return err
	}
	stamp := time.Now().UTC().Format("20060102T150405Z")
	for _, k := range hostArchiveGroupKeys(h.allLocked(), key) {
		name := hostArchiveFileName(k)
		target := filepath.Join(deleted, strings.TrimSuffix(name, ".json")+"-"+stamp+".json")
		if err := os.Rename(filepath.Join(h.recordsFolder(), name), target); err != nil {
			h.serial++
			return err
		}
	}
	h.serial++
	return nil
}

// Serial changes whenever a record is written or deleted.
func (h *hostArchive) Serial() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.serial
}

// hostArchiveStatusOf says whether a record's host or cluster is still
// listed by the newest complete read of its server.
func hostArchiveStatusOf(record hostArchiveRecord, servers map[string]hostArchiveServer) (string, string, time.Time) {
	server, ok := servers[hostArchiveServerKey(record.Platform, record.Server)]
	if ok && record.LastSeen.Before(server.LastRead) {
		return hostArchiveRemoved, "Not listed by the read of " + record.Server + " on " + server.LastRead.Local().Format("2006-01-02 15:04") + "; last seen " + record.LastSeen.Local().Format("2006-01-02 15:04") + ".", server.LastRead
	}
	if record.Host != nil {
		state := strings.ToLower(record.Host.ConnectionState)
		if record.Host.ReadError != "" || state == "notresponding" || state == "disconnected" {
			why := "The last read listed it but could not reach it"
			if record.Host.ReadError != "" {
				why += ": " + record.Host.ReadError
			} else {
				why += " (" + record.Host.ConnectionState + ")."
			}
			return hostArchiveOffline, why, server.LastRead
		}
	}
	return hostArchivePresent, "", server.LastRead
}

// hostArchiveSummarize turns a record into its list entry.
func hostArchiveSummarize(record hostArchiveRecord, servers map[string]hostArchiveServer) hostArchiveSummary {
	status, why, read := hostArchiveStatusOf(record, servers)
	s := hostArchiveSummary{Key: record.Key, Kind: record.Kind, Platform: record.Platform, Server: record.Server, ServerType: record.ServerType, Datacenter: record.Datacenter, Cluster: record.Cluster, Name: record.Name,
		Status: status, Why: why, FirstSeen: record.FirstSeen, LastSeen: record.LastSeen, ServerRead: read, Datastores: len(record.Datastores), VMs: len(record.VMNames), Members: record.Members}
	if host := record.Host; host != nil {
		s.Model = strings.TrimSpace(host.Vendor + " " + host.Model)
		s.Version = strings.TrimSpace(host.Version + " " + host.Build)
		s.CPU = host.CPUModel
		s.MemoryBytes = host.MemoryBytes
		if d := host.Details; d != nil {
			s.Serial = d.SerialNumber
			s.ManagementIP = vmHostManagementIP(d)
			if s.ManagementIP == "" {
				// Hyper-V hosts (and ESXi reads without VMkernel ports)
				// carry the management address itself.
				s.ManagementIP = strings.TrimSpace(d.ManagementIP)
			}
			s.NICs = len(d.PhysicalNICs)
			s.NICsRead = len(d.PhysicalNICs) > 0 || record.Platform == hostArchiveVSphere
			if full := hostArchiveFullName(d.HostName, d.Domain); full != "" && !strings.EqualFold(full, record.Name) {
				s.HostName = full
			} else if name := strings.TrimSpace(d.HostName); name != "" && hostArchiveIsAddress(record.Name) {
				s.HostName = name
			}
			for _, nic := range d.PhysicalNICs {
				if nic.MAC != "" {
					s.MACs = append(s.MACs, strings.ToLower(nic.MAC))
				}
			}
			vlans := map[string]bool{}
			for _, vmk := range d.VMkernel {
				if v := strings.TrimSpace(vmk.VLAN); v != "" && v != "0" {
					vlans[v] = true
				}
			}
			groups := map[string]bool{}
			for _, sw := range d.Switches {
				for _, group := range sw.Portgroups {
					groups[strings.ToLower(group)] = true
				}
			}
			for _, network := range record.Networks {
				if v := strings.TrimSpace(network.VLAN); groups[strings.ToLower(network.Name)] && v != "" && v != "0" {
					vlans[v] = true
				}
			}
			for v := range vlans {
				s.VLANs = append(s.VLANs, v)
			}
			sort.Strings(s.VLANs)
		}
		s.Buildable = record.Platform == hostArchiveHyperV || (host.Details != nil && len(host.Details.PhysicalNICs) > 0)
	}
	if record.ClusterInfo != nil {
		s.MemoryBytes = record.ClusterInfo.MemoryBytes
	}
	return s
}

// List returns one entry per machine or cluster: the records of one
// machine read through several servers, by address or by name, are one row
// (hostArchiveGroups).
func (h *hostArchive) List() []hostArchiveSummary {
	h.mu.Lock()
	defer h.mu.Unlock()
	return hostArchiveListOf(h.allLocked(), h.servers)
}

func hostArchiveListOf(records []hostArchiveRecord, servers map[string]hostArchiveServer) []hostArchiveSummary {
	out := []hostArchiveSummary{}
	for _, group := range hostArchiveGroups(records) {
		summaries := make([]hostArchiveSummary, 0, len(group))
		for _, index := range group {
			summaries = append(summaries, hostArchiveSummarize(records[index], servers))
		}
		out = append(out, hostArchiveMergeSummaries(summaries))
	}
	return out
}

// hostArchiveInventory turns host records (and the clusters they belong to)
// back into one inventory, so Build Hyper-V hosts drafts from them exactly
// as from an open read. Records of different servers or platforms are
// refused: a plan has one source.
func hostArchiveInventory(records []hostArchiveRecord) (*vmInventory, error) {
	hosts := []hostArchiveRecord{}
	for _, record := range records {
		if record.Kind == hostArchiveCluster {
			continue
		}
		hosts = append(hosts, record)
	}
	if len(hosts) == 0 {
		return nil, errors.New("choose at least one recorded host")
	}
	first := hosts[0]
	if first.Platform != hostArchiveVSphere {
		return nil, errors.New("only recorded ESXi hosts can be drafted from; " + first.Name + " is a Hyper-V host")
	}
	inventory := &vmInventory{Schema: 1, Server: first.Server, ServerType: first.ServerType, Product: first.Product, CollectedAt: first.LastSeen, CollectedBy: first.ReadBy, Datacenters: []string{}, Clusters: []vmCluster{}, Hosts: []vmHost{}, Datastores: []vmDatastore{}, Networks: []vmNetwork{}, VMs: []vmMachine{}, Warnings: []string{}}
	seenDC, seenCluster, seenStore, seenNet, seenSwitch := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, record := range hosts {
		if record.Platform != first.Platform || !strings.EqualFold(record.Server, first.Server) {
			return nil, errors.New("choose recorded hosts of one vCenter or ESXi server: " + record.Name + " was read from " + record.Server + ", " + first.Name + " from " + first.Server)
		}
		if record.Host == nil {
			continue
		}
		if record.LastSeen.After(inventory.CollectedAt) {
			inventory.CollectedAt = record.LastSeen
		}
		inventory.Hosts = append(inventory.Hosts, *record.Host)
		if dc := record.Host.Datacenter; dc != "" && !seenDC[strings.ToLower(dc)] {
			seenDC[strings.ToLower(dc)] = true
			inventory.Datacenters = append(inventory.Datacenters, dc)
		}
		for _, store := range record.Datastores {
			key := strings.ToLower(store.Datacenter + "\x00" + store.Name)
			if !seenStore[key] {
				seenStore[key] = true
				inventory.Datastores = append(inventory.Datastores, store)
			}
		}
		for _, network := range record.Networks {
			key := strings.ToLower(network.Datacenter + "\x00" + network.Name)
			if !seenNet[key] {
				seenNet[key] = true
				inventory.Networks = append(inventory.Networks, network)
			}
		}
		for _, sw := range record.Switches {
			key := strings.ToLower(sw.Datacenter + "\x00" + sw.Name)
			if !seenSwitch[key] {
				seenSwitch[key] = true
				inventory.Switches = append(inventory.Switches, sw)
			}
		}
	}
	if len(inventory.Hosts) == 0 {
		return nil, errors.New("the chosen records hold no host details")
	}
	for _, record := range records {
		if record.Kind == hostArchiveCluster && record.ClusterInfo != nil && strings.EqualFold(record.Server, first.Server) {
			key := strings.ToLower(record.Datacenter + "\x00" + record.Name)
			if !seenCluster[key] {
				seenCluster[key] = true
				inventory.Clusters = append(inventory.Clusters, *record.ClusterInfo)
			}
		}
	}
	for _, host := range inventory.Hosts {
		if host.Cluster == "" {
			continue
		}
		key := strings.ToLower(host.Datacenter + "\x00" + host.Cluster)
		if !seenCluster[key] {
			seenCluster[key] = true
			inventory.Clusters = append(inventory.Clusters, vmCluster{Name: host.Cluster, Datacenter: host.Datacenter})
		}
	}
	for index := range inventory.Clusters {
		count := 0
		for _, host := range inventory.Hosts {
			if strings.EqualFold(host.Cluster, inventory.Clusters[index].Name) {
				count++
			}
		}
		inventory.Clusters[index].Hosts = count
	}
	return inventory, nil
}

// hostArchiveLayouts is the ESXi network layout of every recorded vSphere
// host (of one server when server is not empty, of one cluster when
// cluster is not empty), for Build Hyper-V hosts.
func hostArchiveLayouts(records []hostArchiveRecord, server, cluster string) []hvBuildESXiLayout {
	out := []hvBuildESXiLayout{}
	for _, record := range records {
		if record.Kind != hostArchiveHost || record.Platform != hostArchiveVSphere || record.Host == nil {
			continue
		}
		if server != "" && !strings.EqualFold(record.Server, server) {
			continue
		}
		if cluster != "" && !strings.EqualFold(record.Host.Cluster, cluster) {
			continue
		}
		if layout, ok := hvBuildLayoutFromHost(*record.Host, record.Server, record.LastSeen); ok {
			layout.From = "archive"
			out = append(out, layout)
		}
	}
	return out
}

// hvBuildLayoutsFromArchive finds, among recorded hosts of any server, the
// layouts whose network adapters a read server has (by MAC address), for
// hosts the plan does not know yet.
func hvBuildLayoutsFromArchive(records []hostArchiveRecord, reads []hvBuildReadIdentity, skip []hvBuildESXiLayout) []hvBuildESXiLayout {
	layouts := hostArchiveLayouts(records, "", "")
	found := []hvBuildESXiLayout{}
	known := func(host string) bool {
		for _, layout := range append(append([]hvBuildESXiLayout{}, skip...), found...) {
			if strings.EqualFold(layout.Host, host) {
				return true
			}
		}
		return false
	}
	for _, read := range reads {
		for _, match := range hvBuildMatchLayouts(layouts, read) {
			if known(match.Host) || !strings.HasPrefix(match.Why, "same network adapters") {
				continue
			}
			for _, layout := range layouts {
				if strings.EqualFold(layout.Host, match.Host) {
					found = append(found, layout)
					break
				}
			}
		}
	}
	return found
}

// hostArchiveScanFolders lists the discovery folders under an output root
// (VMware_* and HyperV_*, with or without a time), for filling the archive
// from reads made before it existed.
func hostArchiveScanFolders(root string) []string {
	out := []string{}
	entries, err := os.ReadDir(root)
	if err != nil {
		return out
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() && (strings.HasPrefix(name, "VMware_") || strings.HasPrefix(name, "HyperV_")) {
			out = append(out, filepath.Join(root, name))
		}
	}
	return out
}

// IngestFolders keeps what each discovery folder's inventory and History
// hold. Folders and files that cannot be read are skipped.
func (h *hostArchive) IngestFolders(folders []string) int {
	seen := map[string]bool{}
	total := 0
	for _, folder := range folders {
		if strings.TrimSpace(folder) == "" || seen[strings.ToLower(filepath.Clean(folder))] {
			continue
		}
		seen[strings.ToLower(filepath.Clean(folder))] = true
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
			if err != nil || info.Size() > 256<<20 {
				continue
			}
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			var inventory vmInventory
			if json.Unmarshal(data, &inventory) != nil {
				continue
			}
			if n, _ := h.Ingest(&inventory); n > 0 {
				total += n
			}
		}
	}
	return total
}

// hostArchiveSentence turns an archive error into a sentence for the page.
func hostArchiveSentence(err error) string {
	text := strings.TrimSpace(err.Error())
	if text == "" {
		return "The recorded hosts could not be used."
	}
	text = strings.ToUpper(text[:1]) + text[1:]
	if !strings.HasSuffix(text, ".") {
		text += "."
	}
	return text
}
