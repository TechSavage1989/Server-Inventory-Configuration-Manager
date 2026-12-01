package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The host archive keeps every host and cluster ever read (owner
// 2026-12-01: "retain info and details of removed hosts to continue a plan
// between software restarts throughout the project").

func haVC(at time.Time, hosts ...vmHost) *vmInventory {
	return &vmInventory{Schema: 1, Server: "vc.example.com", ServerType: "vCenter Server", CollectedAt: at, CollectedBy: "EXAMPLE\\admin",
		Datacenters: []string{"DC1"}, Clusters: []vmCluster{{Name: "Prod", Datacenter: "DC1", Hosts: len(hosts)}}, Hosts: hosts,
		Datastores: []vmDatastore{{Name: "LUN01", Datacenter: "DC1", Type: "VMFS", CapacityBytes: 2 << 40, Hosts: []string{"VMHOST002", "VMHOST003"}}},
		Networks:   []vmNetwork{{Name: "VM Network", Datacenter: "DC1"}},
		VMs:        []vmMachine{{ID: "vm-1", Name: "APP01", Host: "VMHOST002", Datacenter: "DC1"}}}
}

func haSummary(t *testing.T, list []hostArchiveSummary, name string) hostArchiveSummary {
	t.Helper()
	for _, s := range list {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("%s is not in the archive: %+v", name, list)
	return hostArchiveSummary{}
}

func TestHostArchiveKeepsRemovedHostsAcrossRestarts(t *testing.T) {
	dir := t.TempDir()
	t0 := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	store := newHostArchive(dir)
	if n, err := store.Ingest(haVC(t0, hvLayoutHost42("VMHOST002", "192.0.2.33", 2), hvLayoutHost42("VMHOST003", "192.0.2.34", 3))); err != nil || n == 0 {
		t.Fatalf("ingest = %d %v", n, err)
	}
	list := store.List()
	if len(list) != 3 {
		t.Fatalf("want two hosts and a cluster, got %+v", list)
	}
	h2 := haSummary(t, list, "VMHOST002")
	if h2.Status != hostArchivePresent || !h2.Buildable || h2.NICs != 6 || h2.ManagementIP != "192.0.2.33" || h2.VMs != 1 || h2.Cluster != "Prod" {
		t.Fatalf("VMHOST002 = %+v", h2)
	}
	if c := haSummary(t, list, "Prod"); c.Kind != hostArchiveCluster || c.Buildable || len(c.Members) != 2 {
		t.Fatalf("cluster = %+v", c)
	}

	// VMHOST002 is removed from vCenter: the next read lacks it.
	t1 := t0.Add(2 * time.Hour)
	if _, err := store.Ingest(haVC(t1, hvLayoutHost42("VMHOST003", "192.0.2.34", 3))); err != nil {
		t.Fatal(err)
	}
	// An older inventory opened later never replaces newer data.
	stale := hvLayoutHost42("VMHOST003", "192.0.2.99", 3)
	if _, err := store.Ingest(haVC(t0.Add(-time.Hour), stale)); err != nil {
		t.Fatal(err)
	}

	// A restart reads the same archive back.
	again := newHostArchive(dir)
	list = again.List()
	h2 = haSummary(t, list, "VMHOST002")
	if h2.Status != hostArchiveRemoved || !strings.Contains(h2.Why, "Not listed") || !h2.LastSeen.Equal(t0) {
		t.Fatalf("removed host = %+v", h2)
	}
	h3 := haSummary(t, list, "VMHOST003")
	if h3.Status != hostArchivePresent || h3.ManagementIP != "192.0.2.34" || !h3.LastSeen.Equal(t1) || !h3.FirstSeen.Equal(t0.Add(-time.Hour)) {
		t.Fatalf("present host = %+v", h3)
	}

	// The removed host's whole record is still there.
	records, err := again.Get([]string{h2.Key})
	if err != nil || records[0].Host == nil || records[0].Host.Details == nil || len(records[0].Host.Details.VMkernel) != 4 || len(records[0].Datastores) != 1 {
		t.Fatalf("record = %+v %v", records, err)
	}
	if _, err := again.Get([]string{"no|such"}); err == nil {
		t.Fatal("an unknown key must be refused")
	}

	// A host that stops answering is offline, not removed.
	down := hvLayoutHost42("VMHOST003", "192.0.2.34", 3)
	down.ConnectionState = "notResponding"
	again.Ingest(haVC(t1.Add(time.Hour), down))
	if s := haSummary(t, again.List(), "VMHOST003"); s.Status != hostArchiveOffline {
		t.Fatalf("not responding = %+v", s)
	}

	// Delete moves the file aside and takes it off the list.
	if err := again.Delete(h2.Key); err != nil {
		t.Fatal(err)
	}
	for _, s := range again.List() {
		if s.Name == "VMHOST002" {
			t.Fatal("deleted record still listed")
		}
	}
	deleted, _ := os.ReadDir(filepath.Join(dir, "Deleted"))
	if len(deleted) != 1 {
		t.Fatalf("deleted folder = %v", deleted)
	}
	// Nothing in the archive holds a secret field.
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			data, _ := os.ReadFile(path)
			if strings.Contains(strings.ToLower(string(data)), "password") {
				t.Fatalf("%s mentions a password", path)
			}
		}
		return nil
	})
}

func TestHostArchiveHyperVNodeReadDoesNotRemoveOtherNodes(t *testing.T) {
	store := newHostArchive(t.TempDir())
	t0 := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	hv := func(at time.Time, warnings []string, names ...string) *vmInventory {
		inv := &vmInventory{Schema: 1, Server: "192.0.2.45", ServerType: hypervServerType, CollectedAt: at, Datacenters: []string{"192.0.2.45"}, Clusters: []vmCluster{{Name: "HVCL01", Datacenter: "192.0.2.45"}}, Warnings: warnings}
		for _, name := range names {
			inv.Hosts = append(inv.Hosts, vmHost{Name: name, Datacenter: "192.0.2.45", Cluster: "HVCL01", ConnectionState: "connected"})
		}
		return inv
	}
	store.Ingest(hv(t0, nil, "HVNODE01", "HVNODE02"))
	store.Ingest(hv(t0.Add(time.Hour), []string{"HVNODE01 is a member of cluster HVCL01; only that node was read."}, "HVNODE01"))
	list := store.List()
	if s := haSummary(t, list, "HVNODE02"); s.Status != hostArchivePresent || s.Platform != hostArchiveHyperV || !s.Buildable {
		t.Fatalf("a one-node read must not remove the other node: %+v", s)
	}
	records, _ := store.Get([]string{haSummary(t, list, "HVNODE01").Key})
	if _, err := hostArchiveInventory(records); err == nil {
		t.Fatal("a Hyper-V record must not be drafted from")
	}
}

func TestHostArchiveDraftsBuildHyperVHostsFromRemovedHosts(t *testing.T) {
	store := newHostArchive(t.TempDir())
	t0 := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	store.Ingest(haVC(t0, hvLayoutHost42("VMHOST002", "192.0.2.33", 2), hvLayoutHost42("VMHOST003", "192.0.2.34", 3)))
	store.Ingest(haVC(t0.Add(time.Hour), hvLayoutHost42("VMHOST003", "192.0.2.34", 3)))
	other := haVC(t0, hvLayoutHost2("esx-other", "198.51.100.5", 4))
	other.Server = "esx-other.example.com"
	other.ServerType = "ESXi host"
	store.Ingest(other)
	list := store.List()
	removed, present, foreign := haSummary(t, list, "VMHOST002"), haSummary(t, list, "VMHOST003"), haSummary(t, list, "esx-other")

	records, err := store.Get([]string{removed.Key, present.Key})
	if err != nil {
		t.Fatal(err)
	}
	inventory, err := hostArchiveInventory(records)
	if err != nil || len(inventory.Hosts) != 2 || inventory.Server != "vc.example.com" || len(inventory.Clusters) != 1 || inventory.Clusters[0].Hosts != 2 {
		t.Fatalf("inventory = %+v %v", inventory, err)
	}
	plan, err := hvBuildSuggestFor(inventory, "", false, nil)
	if err != nil || len(plan.Nodes) != 2 {
		t.Fatalf("draft = %d nodes %v", len(plan.Nodes), err)
	}
	single, err := hvBuildSingleHostInventory(inventory, "VMHOST002")
	if err != nil || len(single.Hosts) != 1 {
		t.Fatalf("single = %v", err)
	}
	mixed, _ := store.Get([]string{removed.Key, foreign.Key})
	if _, err := hostArchiveInventory(mixed); err == nil || !strings.Contains(err.Error(), "one vCenter or ESXi server") {
		t.Fatalf("mixed servers must be refused: %v", err)
	}

	// The removed host's layout feeds a saved plan and a rebuilt server.
	all := store.Records()
	layouts := hostArchiveLayouts(all, "vc.example.com", "")
	if len(layouts) != 2 {
		t.Fatalf("layouts = %+v", layouts)
	}
	found := hvBuildLayoutsFromArchive(all, []hvBuildReadIdentity{{Computer: "HV-HOST02", MACs: []string{hvLayoutMAC(2, 1)}}}, nil)
	if len(found) != 1 || found[0].Host != "VMHOST002" || found[0].From != "archive" {
		t.Fatalf("archive layouts = %+v", found)
	}
	if again := hvBuildLayoutsFromArchive(all, []hvBuildReadIdentity{{MACs: []string{hvLayoutMAC(2, 1)}}}, found); len(again) != 0 {
		t.Fatalf("a layout already in the plan must be skipped: %+v", again)
	}
}

func TestHostArchiveFillsFromDiscoveryFolders(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, "VMware_vc.example.com")
	if err := os.MkdirAll(filepath.Join(folder, "History"), 0o700); err != nil {
		t.Fatal(err)
	}
	t0 := time.Date(2026, 11, 20, 8, 0, 0, 0, time.UTC)
	write := func(path string, inv *vmInventory) {
		data, _ := json.Marshal(inv)
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(folder, "History", "VMware-Inventory_20261120_080000.json"), haVC(t0, hvLayoutHost42("VMHOST001", "192.0.2.32", 1), hvLayoutHost42("VMHOST003", "192.0.2.34", 3)))
	write(filepath.Join(folder, vmInventoryFile), haVC(t0.Add(48*time.Hour), hvLayoutHost42("VMHOST003", "192.0.2.34", 3)))
	os.WriteFile(filepath.Join(folder, "History", "broken.json"), []byte("{"), 0o600)
	os.MkdirAll(filepath.Join(root, "Unrelated"), 0o700)

	folders := hostArchiveScanFolders(root)
	if len(folders) != 1 {
		t.Fatalf("folders = %v", folders)
	}
	store := newHostArchive(t.TempDir())
	if n := store.IngestFolders(append(folders, folder, "")); n == 0 {
		t.Fatal("nothing was kept")
	}
	if s := haSummary(t, store.List(), "VMHOST001"); s.Status != hostArchiveRemoved {
		t.Fatalf("a host only in History = %+v", s)
	}
	if n := store.IngestFolders(folders); n != 0 {
		t.Fatalf("a second fill must change nothing, wrote %d", n)
	}
}

func TestHostArchiveDraftsBuildHyperVHostsFromRecordedHyperVHosts(t *testing.T) {
	store := newHostArchive(t.TempDir())
	t0 := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	node := func(name, ip string) vmHost {
		return vmHost{Name: name, Datacenter: "192.0.2.45", Cluster: "HVCL01", ConnectionState: "connected", Cores: 32, MemoryBytes: 384 << 30, Details: &vmHostDetails{
			ManagementIP: ip, DefaultGateway: "192.0.2.1", DNSServers: []string{"192.0.2.10"},
			HyperV: &vmHostHyperV{VMPath: `C:\ClusterStorage\Volume1\Hyper-V`, VHDPath: `C:\ClusterStorage\Volume1\Hyper-V\Disks`, EnhancedSession: "Off", NUMASpanning: "On"}}}
	}
	inv := &vmInventory{Schema: 1, Server: "192.0.2.45", ServerType: hypervServerType, CollectedAt: t0, Datacenters: []string{"192.0.2.45"},
		Clusters:   []vmCluster{{Name: "HVCL01", Datacenter: "192.0.2.45", Hosts: 2}},
		Hosts:      []vmHost{node("HV-NODE01", "192.0.2.31/24"), node("HV-NODE02", "192.0.2.32/24")},
		Networks:   []vmNetwork{{Name: "ConvergedSwitch", Datacenter: "192.0.2.45", Switch: "ConvergedSwitch", VMCount: 2}, {Name: "ConvergedSwitch (VLAN 20)", Datacenter: "192.0.2.45", Switch: "ConvergedSwitch", VLAN: "20", VMCount: 3}, {Name: "Isolated", Datacenter: "192.0.2.45", Switch: "Isolated"}},
		Datastores: []vmDatastore{{Name: "Volume1", Datacenter: "192.0.2.45", Type: "CSV", CapacityBytes: 4 << 40, FreeBytes: 1 << 40, VMCount: 5, Hosts: []string{"HV-NODE01", "HV-NODE02"}}, {Name: "C: on HV-NODE01", Datacenter: "192.0.2.45", Type: "NTFS", CapacityBytes: 500 << 30, Hosts: []string{"HV-NODE01"}}}}
	store.Ingest(inv)
	list := store.List()
	n1, n2 := haSummary(t, list, "HV-NODE01"), haSummary(t, list, "HV-NODE02")
	if !n1.Buildable {
		t.Fatalf("a recorded Hyper-V host can be drafted from: %+v", n1)
	}
	records, _ := store.Get([]string{n1.Key, n2.Key})
	plan, err := hvBuildSuggestFromHyperV(records, "")
	if err != nil {
		t.Fatal(err)
	}
	if !plan.NoVMware || plan.Source != "192.0.2.45" || len(plan.Nodes) != 2 || plan.Nodes[0].Name != "HV-NODE01" || plan.Nodes[0].ManagementIP != "192.0.2.31/24" {
		t.Fatalf("nodes = %+v", plan.Nodes)
	}
	if len(plan.Switches) != 2 || plan.Switches[0].Name != "ConvergedSwitch" || !plan.Switches[0].ManagementOS || plan.Switches[1].ManagementOS {
		t.Fatalf("switches = %+v", plan.Switches)
	}
	vlan20 := false
	for _, network := range plan.Networks {
		if network.VLAN == "20" && network.Switch == "ConvergedSwitch" {
			vlan20 = true
		}
	}
	if !vlan20 || len(plan.Networks) != 3 {
		t.Fatalf("networks = %+v", plan.Networks)
	}
	if !plan.Cluster.Enabled || plan.Cluster.Name != "HVCL01" || plan.Cluster.Witness != "disk" || len(plan.Sizing) != 1 || plan.Sizing[0].Datastore != "Volume1" {
		t.Fatalf("cluster %+v sizing %+v", plan.Cluster, plan.Sizing)
	}
	if plan.Settings.EnhancedSession != "off" || plan.Settings.NumaSpanning != "on" || !strings.Contains(plan.Settings.VMPath, "Volume1") {
		t.Fatalf("settings = %+v", plan.Settings)
	}
	if _, err := hvBuildCheckPlan(plan); err != nil {
		t.Fatalf("the draft must be a valid plan: %v", err)
	}
	one, err := hvBuildSuggestFromHyperV(records, "hv-node02.example.com")
	if err != nil || len(one.Nodes) != 1 || one.Nodes[0].Name != "HV-NODE02" || one.Cluster.Enabled {
		t.Fatalf("single = %+v %v", one.Nodes, err)
	}
	esx := newHostArchive(t.TempDir())
	esx.Ingest(haVC(t0, hvLayoutHost42("VMHOST002", "192.0.2.33", 2)))
	mixed := append(records, esx.Records()...)
	if _, err := hvBuildSuggestFromHyperV(mixed, ""); err == nil {
		t.Fatal("ESXi and Hyper-V records must not be mixed")
	}
}

// A Hyper-V read that recorded switch types and adapters drafts only the
// external switches, with their uplink count and the adapters' MACs.
func TestHostArchiveDraftsRecordedHyperVSwitchesAndAdapters(t *testing.T) {
	report := hypervHostReport{Name: "HV-NODE01", ManagementIP: "192.0.2.31", ManagementMask: "255.255.255.0", PhysicalNICs: []hypervPhysicalNICReport{
		{Name: "NIC1", Description: "Example 25GbE #1", MAC: "00-15-5D-00-00-01", SpeedMb: 25000, Switch: "ConvergedSwitch"},
		{Name: "NIC2", Description: "Example 25GbE #2", MAC: "00155d000002", SpeedMb: 25000, Switch: "ConvergedSwitch"},
		{Name: "NIC3", Description: "Example 1GbE", MAC: "00:15:5D:00:00:03", SpeedMb: 1000},
	}}
	switches := []hypervSwitchReport{
		{ID: "a", Name: "ConvergedSwitch", Type: "External", ManagementOS: true, Uplinks: []string{"NIC1", "NIC2"}},
		{ID: "b", Name: "Isolated", Type: "Private"},
		{ID: "c", Name: "Legacy"},
	}
	details := hypervHostDetailsWith(report, switches)
	if details == nil || len(details.PhysicalNICs) != 3 || details.PhysicalNICs[1].MAC != "00:15:5D:00:00:02" || len(details.Switches) != 2 || hypervSwitchType(details.Switches[0].Kind) != "External" || hypervSwitchType(details.Switches[1].Kind) != "Private" {
		t.Fatalf("details = %+v", details)
	}
	if old := hypervHostDetailsWith(hypervHostReport{Name: "X"}, []hypervSwitchReport{{Name: "S"}}); old != nil {
		t.Fatalf("an older read without switch types keeps no details: %+v", old)
	}
	host := vmHost{Name: "HV-NODE01", Datacenter: "192.0.2.45", ConnectionState: "connected", Details: details}
	inv := &vmInventory{Schema: 1, Server: "192.0.2.45", ServerType: hypervServerType, CollectedAt: time.Now(), Datacenters: []string{"192.0.2.45"}, Hosts: []vmHost{host},
		Networks: []vmNetwork{{Name: "ConvergedSwitch", Datacenter: "192.0.2.45", Switch: "ConvergedSwitch", VMCount: 2}, {Name: "Isolated", Datacenter: "192.0.2.45", Switch: "Isolated", VMCount: 1}}}
	store := newHostArchive(t.TempDir())
	store.Ingest(inv)
	plan, err := hvBuildSuggestFromHyperV(store.Records(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Switches) != 1 || plan.Switches[0].Name != "ConvergedSwitch" || !plan.Switches[0].ManagementOS || plan.Switches[0].Uplinks != 2 || len(plan.Switches[0].UplinkSpeedsMb) != 2 {
		t.Fatalf("switches = %+v", plan.Switches)
	}
	if len(plan.Networks) != 1 {
		t.Fatalf("networks on a private switch are left out: %+v", plan.Networks)
	}
	nics := plan.Nodes[0].SourceNICs["ConvergedSwitch"]
	if len(nics) != 2 || nics[0].Device != "NIC1" || nics[1].SpeedMb != 25000 {
		t.Fatalf("source NICs = %+v", plan.Nodes[0].SourceNICs)
	}
	if !strings.Contains(strings.Join(plan.Notes, " "), "Isolated (private)") {
		t.Fatalf("notes = %v", plan.Notes)
	}
	if _, err := hvBuildCheckPlan(plan); err != nil {
		t.Fatalf("the draft must be a valid plan: %v", err)
	}
}
