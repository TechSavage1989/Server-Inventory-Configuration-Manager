package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// hvBuildTestInventory is a synthetic two-host VMware cluster: vSwitch0 with
// management and VM port groups, vSwitch1 with vMotion, vSwitch2 with only
// iSCSI VMkernel ports, a software iSCSI adapter with two portals, and two
// shared VMFS datastores.
func hvBuildTestInventory() *vmInventory {
	host := func(name, mgmt string) vmHost {
		return vmHost{Name: name, Datacenter: "DC1", Cluster: "Prod", Cores: 32, MemoryBytes: 512 << 30, Details: &vmHostDetails{
			DNSServers: []string{"192.0.2.10"}, NTPServers: []string{"time.example.com"},
			Switches: []vmHostSwitch{
				{Name: "vSwitch0", Kind: "Standard", MTU: 1500, Uplinks: []string{"vmnic0", "vmnic1"}, Portgroups: []string{"Management Network", "VM Network", "Servers-20"}},
				{Name: "vSwitch1", Kind: "Standard", MTU: 9000, Uplinks: []string{"vmnic2", "vmnic3"}, Portgroups: []string{"vMotion"}},
				{Name: "vSwitch2", Kind: "Standard", MTU: 9000, Uplinks: []string{"vmnic4", "vmnic5"}, Portgroups: []string{"iSCSI-A", "iSCSI-B"}},
			},
			VMkernel: []vmHostVMkernel{
				{Device: "vmk0", Portgroup: "Management Network", IP: mgmt, Services: []string{"management"}},
				{Device: "vmk1", Portgroup: "vMotion", IP: "10.0.30.11", Services: []string{"vmotion"}, VLAN: "30"},
				{Device: "vmk2", Portgroup: "iSCSI-A", IP: "10.0.40.11", Services: []string{}},
			},
			StorageAdapters: []vmHostAdapter{{Device: "vmhba64", Kind: "iSCSI (software)", Identifier: "iqn.1998-01.com.vmware:" + name, SendTargets: []string{"10.0.40.5:3260", "10.0.41.5:3260"}}},
			LUNs:            []vmHostLUN{{CanonicalName: "naa.1", Type: "disk", Vendor: "EXAMPLE", Model: "Array LUN", CapacityBytes: 2 << 40}},
		}}
	}
	return &vmInventory{
		Server: "vcenter.example.com", Datacenters: []string{"DC1"},
		Clusters: []vmCluster{{Name: "Prod", Datacenter: "DC1", Hosts: 2, HA: true, DRS: true, EVCMode: "intel-broadwell"}},
		Hosts:    []vmHost{host("esx02.example.com", "192.0.2.22"), host("esx01.example.com", "192.0.2.21")},
		Datastores: []vmDatastore{
			{Name: "SAN-01", Datacenter: "DC1", Type: "VMFS", CapacityBytes: 4 << 40, FreeBytes: 1 << 40, Shared: true, VMCount: 12, Hosts: []string{"esx01.example.com", "esx02.example.com"}},
			{Name: "Other", Datacenter: "DC1", Type: "VMFS", CapacityBytes: 1 << 40, FreeBytes: 1 << 39, Shared: true, Hosts: []string{"esx09.example.com"}},
			{Name: "NFS-ISO", Datacenter: "DC1", Type: "NFS", CapacityBytes: 1 << 40, FreeBytes: 1 << 40, Shared: true, Hosts: []string{"esx01.example.com"}},
		},
		Networks: []vmNetwork{
			{Name: "VM Network", Datacenter: "DC1", Kind: "Standard", Switch: "vSwitch0", VLAN: "0", VMCount: 4},
			{Name: "Servers-20", Datacenter: "DC1", Kind: "Standard", Switch: "vSwitch0", VLAN: "20", VMCount: 9},
		},
	}
}

// hvBuildTestPlan is the suggested plan with everything the operator types.
func hvBuildTestPlan(t *testing.T) hvBuildPlan {
	t.Helper()
	plan, err := hvBuildSuggest(hvBuildTestInventory(), "Prod")
	if err != nil {
		t.Fatal(err)
	}
	for index := range plan.Nodes {
		number := string(rune('1' + index))
		plan.Nodes[index].Name = "HV" + number + ".example.com"
		plan.Nodes[index].Switches = map[string][]string{"SET-vSwitch0": {"SLOT 1 Port 1", "SLOT 1 Port 2"}, "SET-vSwitch1": {"SLOT 2 Port 1", "SLOT 2 Port 2"}}
		plan.Nodes[index].HostIPs = map[string]string{"LiveMigration": "10.0.30.2" + number + "/24", "Cluster": "10.0.31.2" + number + "/24"}
		plan.Nodes[index].Storage = []hvBuildNodeNIC{{Adapter: "SLOT 3 Port 1", IP: "10.0.40.2" + number + "/24"}, {Adapter: "SLOT 3 Port 2", IP: "10.0.41.2" + number + "/24"}}
	}
	plan.Cluster.Name = "HVCLU01"
	plan.Cluster.Addresses = []string{"192.0.2.30"}
	plan.Storage.Disks = []hvBuildDisk{
		{UniqueID: "60002AC0000000000000000000012345", Label: "CSV-SAN-01", FileSystem: "ReFS", Use: "csv", Datastore: "SAN-01"},
		{UniqueID: "60002AC0000000000000000000012346", Label: "Witness", Use: "witness"},
	}
	plan.Settings.VHDPath = `C:\ClusterStorage\Volume1\Hyper-V`
	checked, err := hvBuildCheckPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	return checked
}

func TestHVBuildSuggestsSwitchesStorageAndClusterFromVMware(t *testing.T) {
	plan, err := hvBuildSuggest(hvBuildTestInventory(), "Prod")
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Nodes) != 2 || plan.Nodes[0].ESXi != "esx01.example.com" || plan.Nodes[0].Name != "" {
		t.Fatalf("nodes = %+v", plan.Nodes)
	}
	if len(plan.Switches) != 2 || plan.Switches[0].Name != "SET-vSwitch0" || !plan.Switches[0].ManagementOS || plan.Switches[1].Name != "SET-vSwitch1" || plan.Switches[1].MTU != 9000 || plan.Switches[1].ManagementOS {
		t.Fatalf("switches = %+v (vSwitch2 carries only iSCSI and must not become a SET switch)", plan.Switches)
	}
	if len(plan.HostNICs) != 2 || plan.HostNICs[0].Name != "LiveMigration" || plan.HostNICs[0].Switch != "SET-vSwitch1" || plan.HostNICs[0].VLAN != "30" || plan.HostNICs[1].Role != "cluster" {
		t.Fatalf("host adapters = %+v", plan.HostNICs)
	}
	if len(plan.Networks) != 2 || plan.Networks[1].Portgroup != "Servers-20" || plan.Networks[1].Switch != "SET-vSwitch0" || plan.Networks[1].VLAN != "20" || plan.Networks[0].VLAN != "" {
		t.Fatalf("networks = %+v", plan.Networks)
	}
	if plan.Storage.Kind != "iscsi" || !plan.Storage.MPIO || !plan.Storage.Jumbo || strings.Join(plan.Storage.Portals, ",") != "10.0.40.5:3260,10.0.41.5:3260" {
		t.Fatalf("storage = %+v", plan.Storage)
	}
	if len(plan.Sizing) != 2 || plan.Sizing[1].Datastore != "SAN-01" || plan.Sizing[1].Label != "CSV-SAN-01" || plan.Sizing[1].SuggestedBytes != 3840<<30 || plan.Sizing[0].Note == "" {
		t.Fatalf("sizing = %+v (Other is not on these hosts; SAN-01 holds 3 TiB, +25%% is 3.75 TiB)", plan.Sizing)
	}
	if !plan.Cluster.Enabled || plan.Cluster.Witness != "disk" || plan.Name != "Prod" {
		t.Fatalf("cluster = %+v name %q", plan.Cluster, plan.Name)
	}
	notes := strings.Join(plan.Notes, " ")
	for _, want := range []string{"intel-broadwell", "VM load balancing", "192.0.2.10", "initiator name"} {
		if !strings.Contains(notes, want) {
			t.Fatalf("notes do not mention %q: %s", want, notes)
		}
	}
	if _, err := hvBuildSuggest(hvBuildTestInventory(), "Nope"); err == nil {
		t.Fatal("a cluster that does not exist was planned")
	}
	if _, err := hvBuildSuggest(nil, ""); err == nil {
		t.Fatal("a plan was made without an inventory")
	}
}

func TestHVBuildCheckPlanRefusesBadValues(t *testing.T) {
	good := hvBuildTestPlan(t)
	cases := map[string]func(*hvBuildPlan){
		"address":          func(p *hvBuildPlan) { p.Nodes[0].HostIPs["LiveMigration"] = "10.0.30.21" },
		"network address":  func(p *hvBuildPlan) { p.Nodes[0].HostIPs["LiveMigration"] = "10.0.30.0/24" },
		"adapter twice":    func(p *hvBuildPlan) { p.Nodes[0].Switches["SET-vSwitch1"] = []string{"SLOT 1 Port 1"} },
		"adapter storage":  func(p *hvBuildPlan) { p.Nodes[1].Storage[0].Adapter = "SLOT 2 Port 1" },
		"adapter quote":    func(p *hvBuildPlan) { p.Nodes[0].Switches["SET-vSwitch0"] = []string{"NIC'1"} },
		"node name":        func(p *hvBuildPlan) { p.Nodes[0].Name = "HV1;calc" },
		"node twice":       func(p *hvBuildPlan) { p.Nodes[1].Name = "hv1" },
		"cluster name":     func(p *hvBuildPlan) { p.Cluster.Name = "A-very-long-cluster-name" },
		"cluster digits":   func(p *hvBuildPlan) { p.Cluster.Name = "12345" },
		"cluster address":  func(p *hvBuildPlan) { p.Cluster.Addresses = []string{"192.0.2.300"} },
		"share":            func(p *hvBuildPlan) { p.Cluster.WitnessShare = `C:\Witness` },
		"vlan":             func(p *hvBuildPlan) { p.HostNICs[0].VLAN = "5000" },
		"portal":           func(p *hvBuildPlan) { p.Storage.Portals = []string{"10.0.40.5:99999"} },
		"disk twice":       func(p *hvBuildPlan) { p.Storage.Disks[1].UniqueID = p.Storage.Disks[0].UniqueID },
		"label":            func(p *hvBuildPlan) { p.Storage.Disks[0].Label = "CSV'01" },
		"two witnesses":    func(p *hvBuildPlan) { p.Storage.Disks[0].Use = "witness" },
		"folder":           func(p *hvBuildPlan) { p.Settings.VMPath = `C:\Windows\VMs` },
		"switch twice":     func(p *hvBuildPlan) { p.Switches[1].Name = p.Switches[0].Name },
		"nic on no switch": func(p *hvBuildPlan) { p.HostNICs[0].Switch = "Missing" },
		"filter":           func(p *hvBuildPlan) { p.Storage.TargetFilter = "a' + (calc)" },
	}
	for name, change := range cases {
		plan := good
		plan.Nodes = append([]hvBuildNode(nil), good.Nodes...)
		for index := range plan.Nodes {
			node := &plan.Nodes[index]
			switches := map[string][]string{}
			for key, value := range node.Switches {
				switches[key] = append([]string(nil), value...)
			}
			node.Switches = switches
			ips := map[string]string{}
			for key, value := range node.HostIPs {
				ips[key] = value
			}
			node.HostIPs = ips
			node.Storage = append([]hvBuildNodeNIC(nil), node.Storage...)
		}
		plan.HostNICs = append([]hvBuildHostNIC(nil), good.HostNICs...)
		plan.Switches = append([]hvBuildSwitch(nil), good.Switches...)
		plan.Storage.Disks = append([]hvBuildDisk(nil), good.Storage.Disks...)
		change(&plan)
		if _, err := hvBuildCheckPlan(plan); err == nil {
			t.Errorf("%s: a bad value was accepted", name)
		}
	}
}

func TestHVBuildStepsRunInOrderAndSayWhatIsMissing(t *testing.T) {
	plan := hvBuildTestPlan(t)
	ids := []string{}
	for _, step := range hvBuildSteps(plan) {
		ids = append(ids, step.ID)
		if step.Missing != "" {
			t.Fatalf("%s is missing %q in a complete plan", step.ID, step.Missing)
		}
	}
	if strings.Join(ids, ",") != "localtools,roles,restart,network,storage,disks,compare,validate,svmcerts,cluster,csv,quorum,clusternetworks,hostsettings" {
		t.Fatalf("steps = %v", ids)
	}
	draft, _ := hvBuildSuggest(hvBuildTestInventory(), "Prod")
	draft.Name = "Draft"
	draft, err := hvBuildCheckPlan(draft)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range hvBuildSteps(draft) {
		if step.ID == "roles" && !strings.Contains(step.Missing, "node 1") {
			t.Fatalf("roles step without node names: %q", step.Missing)
		}
		if _, err := hvBuildScript(draft, step.ID, ""); step.Missing != "" && err == nil {
			t.Fatalf("%s produced a script while it is missing %q", step.ID, step.Missing)
		}
	}
	// One standalone host: no cluster steps, disks become volumes.
	single := hvBuildTestPlan(t)
	single.Nodes = single.Nodes[:1]
	single.Cluster.Enabled = false
	single, err = hvBuildCheckPlan(single)
	if err != nil {
		t.Fatal(err)
	}
	ids = ids[:0]
	for _, step := range hvBuildSteps(single) {
		ids = append(ids, step.ID)
	}
	if strings.Join(ids, ",") != "roles,restart,network,storage,disks,hostsettings" || single.Storage.Disks[0].Use != "volume" {
		t.Fatalf("standalone steps = %v, disk use %q", ids, single.Storage.Disks[0].Use)
	}
	script, err := hvBuildScript(single, "hostsettings", single.Nodes[0].Name)
	if err != nil || !strings.Contains(script, "Add-VMMigrationNetwork") || !strings.Contains(script, "'10.0.30.0/24'") {
		t.Fatalf("a standalone host's live migration network is not set: %v\n%s", err, script)
	}
}

func TestHVBuildScriptsQuoteValuesAndNeverRemoveAnything(t *testing.T) {
	plan := hvBuildTestPlan(t)
	dump := os.Getenv("SIMM_HVBUILD_DUMP")
	for _, step := range hvBuildSteps(plan) {
		for _, computer := range hvBuildStepComputers(plan, step) {
			script, err := hvBuildScript(plan, step.ID, computer)
			if err != nil {
				t.Fatalf("%s on %q: %v", step.ID, computer, err)
			}
			if !strings.HasPrefix(script, "param([bool]$Apply") || !strings.Contains(script, "$hash -ne $Approved") || !strings.HasSuffix(strings.TrimSpace(script), "-Depth 5 -Compress") {
				t.Fatalf("%s is missing the approval check", step.ID)
			}
			if strings.Contains(script, "`") {
				t.Fatalf("%s contains a backtick", step.ID)
			}
			for _, forbidden := range []string{"Remove-VMSwitch", "Remove-NetIPAddress", "Clear-Disk", "Remove-Partition", "Remove-Cluster", "Remove-VMNetworkAdapter", "Remove-IscsiTargetPortal", "Disconnect-IscsiTarget", "Invoke-Expression", "-EncodedCommand", "Start-Process", "Register-ScheduledTask", "New-Service", "CredSSP -Role"} {
				if strings.Contains(script, forbidden) {
					t.Fatalf("%s contains %s", step.ID, forbidden)
				}
			}
			if dump != "" {
				name := step.ID
				if computer != "" {
					name += "-" + strings.SplitN(computer, ".", 2)[0]
				}
				if err := os.WriteFile(filepath.Join(dump, name+".ps1"), []byte(script), 0600); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	network, _ := hvBuildScript(plan, "network", "HV2.example.com")
	for _, want := range []string{"'SET-vSwitch0'", "@{ name = 'SLOT 1 Port 1'; mac = '' }, @{ name = 'SLOT 1 Port 2'; mac = '' }", "-EnableEmbeddedTeaming $true", "New-NetLbfoTeam", "'10.0.30.22'", "-VlanId 30", "*JumboPacket"} {
		if !strings.Contains(network, want) {
			t.Fatalf("the network script for HV2 lacks %s", want)
		}
	}
	if strings.Contains(network, "10.0.30.21") {
		t.Fatal("HV2's network script holds HV1's address")
	}
	storage, _ := hvBuildScript(plan, "storage", "HV1.example.com")
	for _, want := range []string{"address = '10.0.40.5'; port = 3260", "'10.0.40.21'", "Enable-MSDSMAutomaticClaim -BusType iSCSI", "IsMultipathEnabled"} {
		if !strings.Contains(storage, want) {
			t.Fatalf("the storage script lacks %s", want)
		}
	}
	disks, _ := hvBuildScript(plan, "disks", "HV1.example.com")
	if !strings.Contains(disks, "already holds partitions and is never changed") || !strings.Contains(disks, "IsBoot -or $disk.IsSystem") {
		t.Fatal("the disk script does not protect disks with data")
	}
	cluster, _ := hvBuildScript(plan, "cluster", "")
	if !strings.Contains(cluster, "-NoStorage") || !strings.Contains(cluster, "'HVCLU01'") || !strings.Contains(cluster, "@('192.0.2.30')") {
		t.Fatal("the cluster script is wrong")
	}
	// A value with every PowerShell quote character stays one literal.
	if quoted := vmPSQuote("a'b’c"); quoted != "'a''b’’c'" {
		t.Fatalf("quoted = %s", quoted)
	}
}

func TestHVBuildChangeHashMatchesTheScript(t *testing.T) {
	empty := sha256.Sum256(nil)
	if hvBuildChangeHash(nil) != hex.EncodeToString(empty[:]) {
		t.Fatal("the hash of no changes is wrong")
	}
	two := sha256.Sum256([]byte("Install A\nInstall B"))
	if hvBuildChangeHash([]string{"Install A", "Install B"}) != hex.EncodeToString(two[:]) {
		t.Fatal("changes are not joined with a line feed")
	}
	plan := hvBuildTestPlan(t)
	revision := hvBuildRevision(plan)
	plan.Nodes[0].HostIPs["Cluster"] = "10.0.31.99/24"
	if hvBuildRevision(plan) == revision {
		t.Fatal("a changed plan kept its revision, so an old approval would still count")
	}
}

func TestHVBuildWritesTheNetworkMapForMoveVMs(t *testing.T) {
	build := hvBuildTestPlan(t)
	inventory := hvBuildTestInventory()
	migration := defaultVMPlan(inventory)
	updated, changed := hvBuildApplyNetworkMap(build, migration)
	if changed != 2 {
		t.Fatalf("changed = %d", changed)
	}
	for _, network := range updated.Networks {
		if network.Source == "Servers-20" && (network.TargetName != "SET-vSwitch0" || network.TargetVLAN != "20") {
			t.Fatalf("Servers-20 maps to %+v", network)
		}
	}
	if _, again := hvBuildApplyNetworkMap(build, updated); again != 0 {
		t.Fatal("writing the same map again changed it")
	}
}

// hvBuildFieldPlan is the build the 2026-11-29 field review described, with
// example names: two nodes, two iSCSI subnets, two array controllers with a
// portal in each subnet, MPIO on.
func hvBuildFieldPlan(t *testing.T) hvBuildPlan {
	t.Helper()
	plan := hvBuildTestPlan(t)
	plan.Storage.Portals = []string{"198.51.100.5:3260", "198.51.100.6:3260", "203.0.113.5:3260", "203.0.113.6:3260"}
	for index := range plan.Nodes {
		host := 21 + index
		plan.Nodes[index].Storage = []hvBuildNodeNIC{
			{Adapter: "SLOT 3 Port 1", IP: "198.51.100." + strconv.Itoa(host) + "/24"},
			{Adapter: "SLOT 3 Port 2", IP: "203.0.113." + strconv.Itoa(host) + "/24"},
		}
	}
	plan, err := hvBuildCheckPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

// hvBuildPhysicalLMPlan is the field plan with live migration on a physical
// adapter of its own on each node.
func hvBuildPhysicalLMPlan(t *testing.T) hvBuildPlan {
	t.Helper()
	plan := hvBuildFieldPlan(t)
	plan.HostNICs = append(plan.HostNICs, hvBuildHostNIC{Name: "LM-Physical", Role: "livemigration"})
	for index := range plan.Nodes {
		plan.Nodes[index].HostAdapters = map[string]string{"LM-Physical": "SLOT 4 Port 1"}
		plan.Nodes[index].HostIPs["LM-Physical"] = "192.0.2." + strconv.Itoa(121+index) + "/25"
	}
	plan, err := hvBuildCheckPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func TestHVBuildPhysicalHostAdapterOnlyGetsItsAddress(t *testing.T) {
	plan := hvBuildPhysicalLMPlan(t)
	script, err := hvBuildScript(plan, "network", "HV1.example.com")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Resolve-AdapterName 'SLOT 4 Port 1'", "'192.0.2.121' + ' / 255.255.255.128 (/25)", "for ' + 'LM-Physical'"} {
		if !strings.Contains(script, want) {
			t.Fatalf("the network script lacks %q", want)
		}
	}
	bad := plan
	bad.HostNICs = append([]hvBuildHostNIC{}, plan.HostNICs...)
	bad.HostNICs[len(bad.HostNICs)-1].VLAN = "30"
	if _, err := hvBuildCheckPlan(bad); err == nil || !strings.Contains(err.Error(), "takes no VLAN") {
		t.Fatalf("a VLAN on a physical host adapter must be refused: %v", err)
	}
}

func hvBuildCount(text, part string) int { return strings.Count(text, part) }

func TestHVBuildLeavesTheMPIOPolicyUnlessThePlanSetsIt(t *testing.T) {
	plan := hvBuildFieldPlan(t)
	if plan.Storage.LoadBalance != "" {
		t.Fatalf("a new plan sets the MPIO policy %q", plan.Storage.LoadBalance)
	}
	script, err := hvBuildScript(plan, "storage", "HV1.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(script, "$policy = ''") || !strings.Contains(script, "Show-MpioDisks") || !strings.Contains(script, "is left as it is") {
		t.Fatal("the default plan does not leave the MPIO policy alone")
	}
	// The cmdlet is only reached behind "if ($policy)", which is empty.
	if strings.Contains(script, "-Policy RR") {
		t.Fatal("round robin is still forced")
	}
	for _, value := range []string{"rr", "LQD", "None", "FOO", "lb"} {
		set := plan
		set.Storage.LoadBalance = value
		set, err := hvBuildCheckPlan(set)
		if err != nil {
			t.Fatalf("%s was refused: %v", value, err)
		}
		script, _ := hvBuildScript(set, "storage", "HV1.example.com")
		if !strings.Contains(script, "$policy = "+vmPSQuote(hvBuildLoadBalancePolicies[strings.ToUpper(value)])) || !strings.Contains(script, "Set-MSDSMGlobalDefaultLoadBalancePolicy -Policy $p") {
			t.Fatalf("%s is not set by the script", value)
		}
	}
	for _, value := range []string{"RoundRobin", "RR; Stop-Computer", "'"} {
		bad := plan
		bad.Storage.LoadBalance = value
		if _, err := hvBuildCheckPlan(bad); err == nil {
			t.Fatalf("the policy %q was accepted", value)
		}
	}
	steps := hvBuildSteps(plan)
	for _, step := range steps {
		if step.ID == "storage" && (!strings.Contains(step.Detail, "4 session(s) per target") || !strings.Contains(step.Detail, "left as Windows has it")) {
			t.Fatalf("storage detail = %q", step.Detail)
		}
	}
}

func TestHVBuildPairsEveryInitiatorWithThePortalsOfItsSubnet(t *testing.T) {
	plan := hvBuildFieldPlan(t)
	node := plan.Nodes[0]
	pairs, portals := hvBuildISCSIPairs(node, plan.Storage.Portals)
	got := []string{}
	for _, pair := range pairs {
		got = append(got, pair.Initiator+">"+pair.Portal)
		if pair.Routed {
			t.Fatalf("%+v is not routed", pair)
		}
	}
	first := strings.SplitN(node.Storage[0].IP, "/", 2)[0]
	second := strings.SplitN(node.Storage[1].IP, "/", 2)[0]
	want := first + ">198.51.100.5," + first + ">198.51.100.6," + second + ">203.0.113.5," + second + ">203.0.113.6"
	if strings.Join(got, ",") != want {
		t.Fatalf("pairs = %v, want %s", got, want)
	}
	if portals[0].Via != first || portals[2].Via != second {
		t.Fatalf("discovery goes out from %+v", portals)
	}
	// One subnet, four portals: four pairs from the one initiator.
	one := node
	one.Storage = []hvBuildNodeNIC{{Adapter: "A", IP: "198.51.100.21/24"}}
	pairs, _ = hvBuildISCSIPairs(one, []string{"198.51.100.5:3260", "198.51.100.6:3260", "198.51.100.7:3260", "198.51.100.8:3260"})
	if len(pairs) != 4 {
		t.Fatalf("one subnet, four portals: %d pairs", len(pairs))
	}
	// The prefix decides the subnet: a /25 initiator does not reach .200.
	narrow := node
	narrow.Storage = []hvBuildNodeNIC{{Adapter: "A", IP: "198.51.100.21/25"}, {Adapter: "B", IP: "198.51.100.221/25"}}
	pairs, _ = hvBuildISCSIPairs(narrow, []string{"198.51.100.5:3260", "198.51.100.200:3260"})
	if len(pairs) != 2 || pairs[0].Initiator != "198.51.100.21" || pairs[1].Initiator != "198.51.100.221" {
		t.Fatalf("/25 pairs = %+v", pairs)
	}
	// A routed portal is paired with every initiator, with a note.
	routed := plan
	routed.Storage.Portals = []string{"192.0.2.200:3260"}
	pairs, _, notes := hvBuildISCSIPlan(routed, node)
	if len(pairs) != 2 || !pairs[0].Routed || len(notes) != 1 || !strings.Contains(notes[0], "router") {
		t.Fatalf("routed pairs = %+v, notes %q", pairs, notes)
	}
	script, _ := hvBuildScript(routed, "storage", node.Name)
	if !strings.Contains(script, "reached through a router") {
		t.Fatal("the routed portal has no note in the script")
	}
	// No storage adapters: Windows chooses, as before.
	none := plan
	none.Nodes = append([]hvBuildNode(nil), plan.Nodes...)
	none.Nodes[0].Storage = nil
	pairs, _, _ = hvBuildISCSIPlan(none, none.Nodes[0])
	script, _ = hvBuildScript(none, "storage", node.Name)
	if len(pairs) != 0 || !strings.Contains(script, "$pairs = @()") || !strings.Contains(script, "Connect-IscsiTarget -NodeAddress $x.target -IsPersistent $true") {
		t.Fatal("a node without iSCSI adapters lost the unbound connect")
	}
}

func TestHVBuildStorageScriptConnectsEachPathOnceAndRemovesNothing(t *testing.T) {
	plan := hvBuildFieldPlan(t)
	script, err := hvBuildScript(plan, "storage", "HV1.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if hvBuildCount(script, "@{ initiator = '") != 4 {
		t.Fatalf("the script lists %d pairs, want 4", hvBuildCount(script, "@{ initiator = '"))
	}
	// Every bound connect names the portal; the one unbound connect is the
	// branch for nodes without iSCSI adapters.
	bound := "Connect-IscsiTarget -NodeAddress $x.target -InitiatorPortalAddress $x.initiator -TargetPortalAddress $x.portal -TargetPortalPortNumber $x.port -IsPersistent $true -IsMultipathEnabled $x.multipath"
	if hvBuildCount(script, "Connect-IscsiTarget ") != 2 || hvBuildCount(script, bound) != 1 {
		t.Fatal("a connect does not name its initiator and portal")
	}
	for _, want := range []string{
		"$_.InitiatorAddress -eq $pair.initiator -and $_.TargetAddress -eq $pair.portal",    // existing sessions by pair
		"Test-PersistentLogin $persistent $target.NodeAddress $pair.portal $pair.initiator", // persistent logins by pair
		"Test-PersistentLogin (Get-PersistentLogins) $x.target $x.portal $x.initiator",      // and again when applying
		"MSiSCSIInitiator_PersistentLoginClass", "ListPersistentTargets", "iscsicli RemovePersistentTarget",
		"$a.InitiatorPortalAddress = $p.via", "via = '198.51.100.21'", "via = '203.0.113.21'",
		"'Expected sessions: '", "After-Apply {", "the plan expects",
		"give exactly this name access", "does not have this node''s initiator name",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("the storage script lacks %s", want)
		}
	}
	for _, forbidden := range []string{"Unregister-IscsiSession", "Disconnect-IscsiTarget", "Remove-IscsiTargetPortal", "Remove-MSDSMSupportedHW", "Disable-MSDSMAutomaticClaim", "mpclaim -u", "'-u'", "iscsicli.exe RemovePersistentTarget", "Remove-NetAdapter", "Remove-Item"} {
		if strings.Contains(script, forbidden) {
			t.Fatalf("the storage script contains %s", forbidden)
		}
	}
	// The manual removal command is only text in a note, never run.
	if hvBuildCount(script, "RemovePersistentTarget") != 1 {
		t.Fatal("RemovePersistentTarget appears outside the one note")
	}
	// MPIO off: one path per target unless the plan asks for all.
	off := plan
	off.Storage.MPIO = false
	pairs, _, notes := hvBuildISCSIPlan(off, off.Nodes[0])
	if len(pairs) != 1 || len(notes) != 1 || !strings.Contains(notes[0], "one path per target") {
		t.Fatalf("MPIO off: %d pairs, notes %q", len(pairs), notes)
	}
	off.Storage.AllPathsWithoutMPIO = true
	pairs, _, notes = hvBuildISCSIPlan(off, off.Nodes[0])
	if len(pairs) != 4 || len(notes) != 1 || !strings.Contains(notes[0], "Turn on MPIO") {
		t.Fatalf("MPIO off, all paths: %d pairs, notes %q", len(pairs), notes)
	}
	script, _ = hvBuildScript(off, "storage", "HV1.example.com")
	if strings.Contains(script, "Get-MSDSMGlobalDefaultLoadBalancePolicy") || !strings.Contains(script, "$multipath = $false") {
		t.Fatal("MPIO off still touches MPIO")
	}
	// Fibre Channel keeps the MPIO part and has no iSCSI.
	fc := plan
	fc.Storage.Kind, fc.Storage.Portals, fc.Storage.Arrays = "fc", nil, []hvBuildArray{{Vendor: "EXAMPLE", Product: "Array LUN"}}
	fc, err = hvBuildCheckPlan(fc)
	if err != nil {
		t.Fatal(err)
	}
	script, _ = hvBuildScript(fc, "storage", "HV1.example.com")
	if strings.Contains(script, "Connect-IscsiTarget -NodeAddress $x.target -Init") && !strings.Contains(script, "$wwpn") {
		t.Fatal("the Fibre Channel script is wrong")
	}
	if !strings.Contains(script, "New-MSDSMSupportedHW") || strings.Contains(script, "-Policy RR") {
		t.Fatal("the Fibre Channel script lost its claim or forces a policy")
	}
}

func TestHVBuildInitiatorNameAndTheDomainJoin(t *testing.T) {
	plan := hvBuildFieldPlan(t)
	script, _ := hvBuildScript(plan, "storage", "HV1.example.com")
	if !strings.Contains(script, "if ($true -and -not $system.PartOfDomain) { Block 'This node is not joined to the domain yet.") {
		t.Fatal("a clustered node outside the domain does not block the storage step")
	}
	single := plan
	single.Nodes = plan.Nodes[:1]
	single.Cluster = hvBuildCluster{}
	single, err := hvBuildCheckPlan(single)
	if err != nil {
		t.Fatal(err)
	}
	script, _ = hvBuildScript(single, "storage", "HV1.example.com")
	if !strings.Contains(script, "if ($false -and -not $system.PartOfDomain)") {
		t.Fatal("a standalone host is blocked for not being in a domain")
	}
	named := plan
	named.Nodes = append([]hvBuildNode(nil), plan.Nodes...)
	named.Nodes[0].Initiator = "iqn.2000-01.com.example:node1"
	named, err = hvBuildCheckPlan(named)
	if err != nil {
		t.Fatal(err)
	}
	script, _ = hvBuildScript(named, "storage", "HV1.example.com")
	set := strings.Index(script, "Set-InitiatorPort -NodeAddress $x.from -NewNodeAddress $x.to")
	connect := strings.Index(script, "Connect-IscsiTarget ")
	portal := strings.Index(script, "New-IscsiTargetPortal @a")
	if set < 0 || set > connect || set > portal || !strings.Contains(script, "$wantedIqn = 'iqn.2000-01.com.example:node1'") {
		t.Fatal("the initiator name is not set before the portals and connects")
	}
	for _, good := range []string{"iqn.1991-05.com.microsoft:node1.example.com", "IQN.2000-01.com.example", "eui.02004567A425678D"} {
		ok := plan
		ok.Nodes = append([]hvBuildNode(nil), plan.Nodes...)
		ok.Nodes[0].Initiator = good
		if _, err := hvBuildCheckPlan(ok); err != nil {
			t.Fatalf("%s was refused: %v", good, err)
		}
	}
	for _, bad := range []string{"node1", "iqn.2000-1.com.example:x", "iqn.2000-01.com.example:it's", "iqn.2000-01.com.example:a b", "eui.123", "iqn.2000-01.:x"} {
		no := plan
		no.Nodes = append([]hvBuildNode(nil), plan.Nodes...)
		no.Nodes[0].Initiator = bad
		if _, err := hvBuildCheckPlan(no); err == nil {
			t.Fatalf("the initiator name %q was accepted", bad)
		}
	}
}

func TestHVBuildRenamesAdaptersByMACFirst(t *testing.T) {
	plan := hvBuildFieldPlan(t)
	plan.Nodes = append([]hvBuildNode(nil), plan.Nodes...)
	plan.Nodes[0].AdapterNames = []hvBuildAdapterName{
		{MAC: "00:11:22:33:44:01", Name: "Mgmt's 1", From: "SLOT 1 Port 1"},
		{MAC: "00-11-22-33-44-02", Name: "iSCSI-A", From: "SLOT 3 Port 1"},
		{MAC: "00-11-22-33-44-03", Name: "", From: "SLOT 3 Port 2"},
	}
	plan.Nodes[0].AdapterNames[0].Name = "Mgmt 1"
	plan, err := hvBuildCheckPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Nodes[0].AdapterNames) != 2 || plan.Nodes[0].AdapterNames[0].MAC != "00-11-22-33-44-01" {
		t.Fatalf("names = %+v", plan.Nodes[0].AdapterNames)
	}
	network, _ := hvBuildScript(plan, "network", "HV1.example.com")
	rename := strings.Index(network, "Rename-NetAdapter -Name $a.Name -NewName $x.name")
	if rename < 0 || rename > strings.Index(network, "Hyper-V\\New-VMSwitch") || rename > strings.Index(network, "Set-StaticAddress $x }") {
		t.Fatal("the rename does not come before the switches and addresses")
	}
	for _, want := range []string{"@{ mac = '00-11-22-33-44-01'; name = 'Mgmt 1' }", "@{ name = 'Mgmt 1'; mac = '00-11-22-33-44-01' }, @{ name = 'SLOT 1 Port 2'; mac = '' }", "No physical adapter has the MAC address", "is already named ' + $r.name + '. Choose another name", "-NetAdapterName @(Resolve-Adapters $x.refs)"} {
		if !strings.Contains(network, want) {
			t.Fatalf("the network script lacks %s", want)
		}
	}
	storage, _ := hvBuildScript(plan, "storage", "HV1.example.com")
	if !strings.Contains(storage, "Resolve-AdapterName 'iSCSI-A' '00-11-22-33-44-02'") || strings.Contains(storage, "Rename-NetAdapter") {
		t.Fatal("the storage step does not find the renamed adapter by MAC")
	}
	// Two adapters with one name, and one adapter with two names, block.
	twice := plan
	twice.Nodes = append([]hvBuildNode(nil), plan.Nodes...)
	twice.Nodes[0].AdapterNames = []hvBuildAdapterName{{MAC: "00-11-22-33-44-01", Name: "Same"}, {MAC: "00-11-22-33-44-02", Name: "same"}, {MAC: "00-11-22-33-44-01", Name: "Other"}}
	network, _ = hvBuildScript(twice, "network", "HV1.example.com")
	if !strings.Contains(network, "Block 'Two adapters (00-11-22-33-44-01 and 00-11-22-33-44-02) would both be named same.") || !strings.Contains(network, "is given two names") {
		t.Fatal("duplicate names do not block the network step")
	}
	// Names are quoted and checked.
	quoted := plan
	quoted.Nodes = append([]hvBuildNode(nil), plan.Nodes...)
	quoted.Nodes[0].AdapterNames = []hvBuildAdapterName{{MAC: "00-11-22-33-44-01", Name: "a'; Restart-Computer; '"}}
	if _, err := hvBuildCheckPlan(quoted); err == nil {
		t.Fatal("an adapter name with a quote was accepted")
	}
	quoted.Nodes[0].AdapterNames = []hvBuildAdapterName{{MAC: "not a mac", Name: "Fine"}}
	if _, err := hvBuildCheckPlan(quoted); err == nil {
		t.Fatal("a name without a MAC address was accepted")
	}
	if hvBuildRenameScript(hvBuildNode{}) != "" {
		t.Fatal("a node without names gets a rename section")
	}
}

func TestHVBuildValidatesStorageOnTheTestDiskOnly(t *testing.T) {
	plan := hvBuildFieldPlan(t)
	plan.Cluster.TestDisk = plan.Storage.Disks[0].UniqueID
	if _, err := hvBuildCheckPlan(plan); err == nil {
		t.Fatal("a disk chosen as CSV or witness was accepted as the test disk")
	}
	plan.Cluster.TestDisk = "600A0B80EXAMPLE0000000000000000FF"
	plan.Cluster.StorageTests = false
	plan, err := hvBuildCheckPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	script, _ := hvBuildScript(plan, "validate", "")
	for _, want := range []string{"$testDisk = '600A0B80EXAMPLE0000000000000000FF'", "Test-Cluster -Node $x.nodes -Include 'Storage' -Disk $only[0]", "if ($only.Count -ne 1) { throw", "$disk.IsClustered", "is not visible on", "Only an empty disk is tested", "$state.storageReport", "@('Inventory', 'Network', 'System Configuration', 'Hyper-V Configuration')"} {
		if !strings.Contains(script, want) {
			t.Fatalf("the validate script lacks %s", want)
		}
	}
	if hvBuildCount(script, " -Disk ") != 1 || strings.Contains(script, "-Force") {
		t.Fatal("validation passes another disk, or forces one offline")
	}
	plain := plan
	plain.Cluster.TestDisk = ""
	script, _ = hvBuildScript(plain, "validate", "")
	if !strings.Contains(script, "$testDisk = ''") {
		t.Fatal("a plan without a test disk still names one")
	}
}
