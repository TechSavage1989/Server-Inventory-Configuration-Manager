package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Fixtures for rebuilding an ESXi host as a Hyper-V node (2026-11-29, field
// build of a second node): a host with four uplinks and two iSCSI ports, a
// host with two ports and a tagged management VLAN, and a Fibre Channel host.

func hvLayoutMAC(host, port int) string {
	return "00:50:56:0" + string(rune('0'+host)) + ":00:0" + string(rune('0'+port))
}

// hvLayoutHost42 has vmnic0-3 (two vSwitches) and vmnic4-5 for iSCSI.
func hvLayoutHost42(name, mgmt string, number int) vmHost {
	nics := []vmHostNIC{}
	for port := 0; port < 6; port++ {
		sw := "vSwitch0"
		if port >= 2 && port < 4 {
			sw = "vSwitch1"
		}
		if port == 4 {
			sw = "vSwitch2"
		}
		if port == 5 {
			sw = "vSwitch3"
		}
		nics = append(nics, vmHostNIC{Device: "vmnic" + string(rune('0'+port)), MAC: hvLayoutMAC(number, port), SpeedMb: 10000, Switch: sw})
	}
	return vmHost{Name: name, Datacenter: "DC1", Cluster: "Prod", Cores: 32, MemoryBytes: 512 << 30, ConnectionState: "connected", Details: &vmHostDetails{
		ManagementIP: mgmt, DefaultGateway: "192.0.2.1",
		PhysicalNICs: nics,
		Switches: []vmHostSwitch{
			{Name: "vSwitch0", Uplinks: []string{"vmnic0", "vmnic1"}, Portgroups: []string{"Management Network", "VM Network"}},
			{Name: "vSwitch1", Uplinks: []string{"vmnic2", "vmnic3"}, Portgroups: []string{"vMotion"}},
			{Name: "vSwitch2", Uplinks: []string{"vmnic4"}, Portgroups: []string{"iSCSI-A"}},
			{Name: "vSwitch3", Uplinks: []string{"vmnic5"}, Portgroups: []string{"iSCSI-B"}},
		},
		VMkernel: []vmHostVMkernel{
			{Device: "vmk0", Portgroup: "Management Network", IP: mgmt, Mask: "255.255.255.0", Services: []string{"management"}},
			{Device: "vmk1", Portgroup: "vMotion", IP: "10.0.30.1" + string(rune('0'+number)), Mask: "255.255.255.0", Services: []string{"vmotion"}, VLAN: "30"},
			{Device: "vmk2", Portgroup: "iSCSI-A", IP: "10.0.40.1" + string(rune('0'+number)), Mask: "255.255.255.0"},
			{Device: "vmk3", Portgroup: "iSCSI-B", IP: "10.0.41.1" + string(rune('0'+number)), Mask: "255.255.255.0"},
		},
		StorageAdapters: []vmHostAdapter{{Device: "vmhba64", Kind: "iSCSI", Model: "iSCSI Software Adapter", SendTargets: []string{"10.0.40.5:3260", "10.0.41.5:3260"}}},
	}}
}

// hvLayoutHost2 has two ports and management tagged with VLAN 120.
func hvLayoutHost2(name, mgmt string, number int) vmHost {
	return vmHost{Name: name, Datacenter: "DC1", Cluster: "Small", ConnectionState: "connected", Details: &vmHostDetails{
		ManagementIP: mgmt,
		PhysicalNICs: []vmHostNIC{{Device: "vmnic0", MAC: hvLayoutMAC(number, 0), SpeedMb: 1000, Switch: "vSwitch0"}, {Device: "vmnic1", MAC: hvLayoutMAC(number, 1), SpeedMb: 0, Switch: "vSwitch0"}},
		Switches:     []vmHostSwitch{{Name: "vSwitch0", Uplinks: []string{"vmnic0", "vmnic1"}, Portgroups: []string{"Management Network", "VM Network"}}},
		VMkernel:     []vmHostVMkernel{{Device: "vmk0", Portgroup: "Management Network", IP: mgmt, Mask: "255.255.254.0", VLAN: "120", Services: []string{"management", "vmotion"}}},
	}}
}

// hvLayoutHostFC has two uplinks and Fibre Channel storage only.
func hvLayoutHostFC(name, mgmt string, number int) vmHost {
	host := hvLayoutHost2(name, mgmt, number)
	host.Details.VMkernel[0].VLAN = ""
	host.Details.StorageAdapters = []vmHostAdapter{{Device: "vmhba1", Kind: "Fibre Channel", Model: "QLogic", Identifier: "20:00:00:00:00:00:00:01"}}
	return host
}

func TestHVBuildWindowsOnlyPlanAndExplicitHostImport(t *testing.T) {
	host := hvLayoutHost42("ESX01", "192.0.2.10", 1)
	inventory := &vmInventory{Server: "vc.example.com", Hosts: []vmHost{host, hvLayoutHost2("ESX02", "192.0.2.11", 2)}}
	inventory.Networks = []vmNetwork{{Name: "VM Network"}, {Name: "Other port group"}}
	inventory.Datastores = []vmDatastore{{Name: "Local storage", Hosts: []string{"ESX01"}}, {Name: "Other storage", Hosts: []string{"ESX02"}}}
	selected, err := hvBuildSingleHostInventory(inventory, "esx01")
	if err != nil {
		t.Fatal(err)
	}
	if len(selected.Networks) != 1 || selected.Networks[0].Name != "VM Network" || len(selected.Datastores) != 1 || selected.Datastores[0].Name != "Local storage" {
		t.Fatalf("standalone network and storage scope: %+v %+v", selected.Networks, selected.Datastores)
	}
	draft, err := hvBuildSuggest(selected, "")
	if err != nil || len(draft.Nodes) != 1 || len(draft.Layouts) != 1 || draft.Cluster.Enabled || len(inventory.Hosts) != 2 {
		t.Fatalf("standalone import = %+v, err = %v", draft, err)
	}
	if _, err := hvBuildSingleHostInventory(inventory, "missing"); err == nil {
		t.Fatal("an unavailable host must not draft the entire inventory")
	}
	manual := hvBuildPlan{NoVMware: true, Nodes: []hvBuildNode{{Name: "192.0.2.10"}}, Layouts: draft.Layouts}
	reads := map[string]hvBuildReadIdentity{"192.0.2.10": {Computer: "HV01", MACs: []string{hvLayoutMAC(1, 0)}}}
	notes, ambiguous := hvBuildAttachReads(&manual, reads)
	if manual.Nodes[0].Computer != "HV01" || manual.Nodes[0].ESXi != "" || len(notes)+len(ambiguous) != 0 {
		t.Fatalf("Windows-only read = %+v, %v, %v", manual.Nodes[0], notes, ambiguous)
	}
	raw, err := json.Marshal(manual)
	var reopened hvBuildPlan
	if err != nil || json.Unmarshal(raw, &reopened) != nil || !reopened.NoVMware {
		t.Fatal("a reopened Windows-only plan must keep its source choice")
	}
}

func TestHVBuildSavesEachESXiHostLayout(t *testing.T) {
	at := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	layout, ok := hvBuildLayoutFromHost(hvLayoutHost42("VMHOST002.example.com", "192.0.2.33", 2), "vcenter.example.com", at)
	if !ok {
		t.Fatal("no layout")
	}
	if len(layout.NICs) != 6 || layout.NICs[0].MAC != "00-50-56-02-00-00" || layout.NICs[4].Switch != "vSwitch2" {
		t.Fatalf("nics = %+v", layout.NICs)
	}
	roles := map[string]hvBuildLayoutVMK{}
	for _, vmk := range layout.VMkernel {
		roles[vmk.Role] = vmk
	}
	if roles["management"].IP != "192.0.2.33/24" || roles["vmotion"].IP != "10.0.30.12/24" || roles["vmotion"].VLAN != "30" || roles["iscsi"].Switch == "" {
		t.Fatalf("vmkernel = %+v", layout.VMkernel)
	}
	if !strings.Contains(layout.ISCSIAdapter, "vmhba64") || len(layout.ISCSIPortals) != 2 {
		t.Fatalf("iscsi = %q %v", layout.ISCSIAdapter, layout.ISCSIPortals)
	}
	if !hvBuildContains(layout.NICs[0].Roles, "management") || !hvBuildContains(layout.NICs[0].Roles, "vm") || !hvBuildContains(layout.NICs[2].Roles, "vmotion") || !hvBuildContains(layout.NICs[4].Roles, "iscsi") {
		t.Fatalf("nic roles = %+v", layout.NICs)
	}

	two, _ := hvBuildLayoutFromHost(hvLayoutHost2("esx-small1", "192.168.120.33", 3), "esx-small1", at)
	if two.VMkernel[0].VLAN != "120" || two.VMkernel[0].IP != "192.168.120.33/23" || two.VMkernel[0].Role != "management" || two.NICs[1].Link {
		t.Fatalf("two-port layout = %+v", two)
	}
	fc, _ := hvBuildLayoutFromHost(hvLayoutHostFC("esx-fc1", "192.0.2.50", 4), "vc", at)
	if fc.ISCSIAdapter != "" || len(fc.ISCSIPortals) != 0 {
		t.Fatalf("Fibre Channel host has no iSCSI: %+v", fc)
	}
	// A host without network details is not saved.
	if _, ok := hvBuildLayoutFromHost(vmHost{Name: "bare"}, "vc", at); ok {
		t.Fatal("a host without details must give no layout")
	}
}

func TestHVBuildLayoutSurvivesRemovalFromVCenter(t *testing.T) {
	old := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	first, _ := hvBuildLayoutFromHost(hvLayoutHost42("VMHOST002", "192.0.2.33", 2), "vc", old)
	other, _ := hvBuildLayoutFromHost(hvLayoutHost42("VMHOST003", "192.0.2.34", 3), "vc", old)
	merged, changed := hvBuildMergeLayouts(nil, []hvBuildESXiLayout{first, other})
	if !changed || len(merged) != 2 {
		t.Fatalf("merged = %d %v", len(merged), changed)
	}
	// VMHOST002 left vCenter: a later read without it keeps its layout.
	later, _ := hvBuildLayoutFromHost(hvLayoutHost42("VMHOST003", "192.0.2.34", 3), "vc", old.Add(time.Hour))
	merged, changed = hvBuildMergeLayouts(merged, []hvBuildESXiLayout{later})
	if changed || len(merged) != 2 || hvBuildLayoutFor(hvBuildPlan{Layouts: merged}, "vmhost002") == nil {
		t.Fatalf("an unchanged read must keep both layouts: %d %v", len(merged), changed)
	}
	// An older layout never replaces a newer one; a changed newer one does.
	stale := first
	stale.SavedAt = old.Add(-time.Hour)
	stale.ManagementIP = "192.0.2.99"
	merged, _ = hvBuildMergeLayouts(merged, []hvBuildESXiLayout{stale})
	if hvBuildLayoutFor(hvBuildPlan{Layouts: merged}, "VMHOST002").ManagementIP != "192.0.2.33" {
		t.Fatal("an older layout replaced a newer one")
	}

	plan := hvBuildPlan{Layouts: merged, Nodes: []hvBuildNode{{Name: "192.168.120.35"}}}
	hosts := hvBuildReplaceableHosts(plan, &vmInventory{Server: "vc", Hosts: []vmHost{hvLayoutHost42("VMHOST003", "192.0.2.34", 3)}})
	found := map[string]hvBuildSourceHost{}
	for _, host := range hosts {
		found[host.Name] = host
	}
	if h := found["VMHOST002"]; h.InVCenter || !h.LayoutSaved || h.ManagementIP != "192.0.2.33" {
		t.Fatalf("removed host = %+v", h)
	}
	if h := found["VMHOST003"]; !h.InVCenter || !h.LayoutSaved {
		t.Fatalf("host in vCenter = %+v", h)
	}

	// The plan keeps layouts through a save and a reload.
	data, _ := json.Marshal(plan)
	var back hvBuildPlan
	if err := json.Unmarshal(data, &back); err != nil || len(hvBuildCleanLayouts(back.Layouts)) != 2 {
		t.Fatalf("layouts lost in JSON: %v", err)
	}
	// Layouts describe; they never change a step's approval.
	bare := plan
	bare.Layouts = nil
	if hvBuildRevision(bare) != hvBuildRevision(plan) {
		t.Fatal("layouts must not change the plan revision")
	}
}

func TestHVBuildMatchesARebuiltServerToItsESXiHost(t *testing.T) {
	at := time.Now()
	l2, _ := hvBuildLayoutFromHost(hvLayoutHost42("VMHOST002", "192.0.2.33", 2), "vc", at)
	l3, _ := hvBuildLayoutFromHost(hvLayoutHost42("VMHOST003", "192.0.2.34", 3), "vc", at)
	layouts := []hvBuildESXiLayout{l2, l3}
	// The rebuilt server reports the MACs of VMHOST002's ports.
	read := hvBuildReadIdentity{Computer: "HV-HOST02", MACs: []string{"00-50-56-02-00-04", "00-50-56-02-00-00"}, IPs: []string{"192.168.1.50/24"}}
	matches := hvBuildMatchLayouts(layouts, read)
	if len(matches) != 1 || matches[0].Host != "VMHOST002" || !strings.Contains(matches[0].Why, "vmnic0") {
		t.Fatalf("matches = %+v", matches)
	}
	// No MAC matches (new adapters): the former management address does.
	byIP := hvBuildMatchLayouts(layouts, hvBuildReadIdentity{IPs: []string{"192.0.2.34/24"}})
	if len(byIP) != 1 || byIP[0].Host != "VMHOST003" {
		t.Fatalf("by address = %+v", byIP)
	}
	// MACs of two hosts: ambiguous, the operator chooses.
	both := hvBuildMatchLayouts(layouts, hvBuildReadIdentity{MACs: []string{"00-50-56-02-00-00", "00-50-56-03-00-01"}})
	if len(both) != 2 {
		t.Fatalf("both = %+v", both)
	}

	// The node typed by its address is attached, named by Windows, and the
	// waiting placeholder for VMHOST002 is folded into it.
	plan := hvBuildPlan{Layouts: layouts, Nodes: []hvBuildNode{
		{Name: "HV-HOST01", Computer: ""},
		{Name: "VMHOST002", ESXi: "VMHOST002", Later: true, ManagementIP: "192.0.2.33", HostIPs: map[string]string{"LiveMigration": "10.0.30.12/24"}},
		{Name: "192.168.1.50"},
		{Name: "192.168.1.51"},
	}}
	notes, ambiguous := hvBuildAttachReads(&plan, map[string]hvBuildReadIdentity{
		"192.168.1.50": read,
		"192.168.1.51": {Computer: "HV-HOST09", MACs: []string{"00-50-56-02-00-01", "00-50-56-03-00-01"}},
	})
	if len(plan.Nodes) != 3 {
		t.Fatalf("placeholder not folded: %+v", plan.Nodes)
	}
	var node hvBuildNode
	for _, n := range plan.Nodes {
		if n.Name == "192.168.1.50" {
			node = n
		}
	}
	if node.ESXi != "VMHOST002" || node.Computer != "HV-HOST02" || node.HostIPs["LiveMigration"] != "10.0.30.12/24" || node.ManagementIP != "192.0.2.33" {
		t.Fatalf("attached node = %+v", node)
	}
	if label := hvBuildNodeLabel(node, 1); label != "HV-HOST02 (was VMHOST002, 192.168.1.50)" {
		t.Fatalf("label = %q", label)
	}
	if len(ambiguous["192.168.1.51"]) != 2 || len(notes) == 0 {
		t.Fatalf("ambiguous = %+v notes = %v", ambiguous, notes)
	}
	if hvBuildNameKey("192.168.1.50") == hvBuildNameKey("192.168.1.51") || hvBuildNameKey("hv-host02.example.com") != hvBuildNameKey("HV-HOST02") {
		t.Fatal("name keys must keep addresses whole and compare names by first label")
	}
}

func TestHVBuildFindsAHostRemovedBeforeAnyPlanSawIt(t *testing.T) {
	dir := t.TempDir()
	history := filepath.Join(dir, "History")
	if err := os.MkdirAll(history, 0o755); err != nil {
		t.Fatal(err)
	}
	inventory := vmInventory{Server: "vc", Hosts: []vmHost{hvLayoutHost2("esx-small1", "192.168.120.33", 3)}}
	data, _ := json.Marshal(inventory)
	if err := os.WriteFile(filepath.Join(history, "VMware-Inventory-20261128.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	found := hvBuildLayoutsFromHistory([]string{dir}, []hvBuildReadIdentity{{MACs: []string{hvLayoutMAC(3, 1)}}}, nil)
	if len(found) != 1 || found[0].Host != "esx-small1" || found[0].From != "history" {
		t.Fatalf("history layouts = %+v", found)
	}
	if again := hvBuildLayoutsFromHistory([]string{dir}, []hvBuildReadIdentity{{MACs: []string{hvLayoutMAC(3, 1)}}}, found); len(again) != 0 {
		t.Fatalf("a layout already in the plan must be skipped: %+v", again)
	}
}

func TestHVBuildValidateAndJoinWaitForTheNode(t *testing.T) {
	plan := hvBuildTestPlan(t)
	steps := hvBuildSteps(plan)
	byID := map[string]hvBuildStepInfo{}
	for _, step := range steps {
		byID[step.ID] = step
	}
	if got := strings.Join(byID["validate"].Depends, ","); !strings.Contains(got, "roles") || !strings.Contains(got, "network") || !strings.Contains(got, "storage") || !strings.Contains(got, "disks") {
		t.Fatalf("validate depends = %s", got)
	}
	if got := strings.Join(byID["cluster"].Depends, ","); !strings.Contains(got, "validate") {
		t.Fatalf("cluster depends = %s", got)
	}
	if len(byID["roles"].Depends) != 0 {
		t.Fatalf("roles depends on nothing: %v", byID["roles"].Depends)
	}
	if !strings.HasPrefix(hvBuildWaitsFor(plan, "roles"), "Waits for step ") {
		t.Fatalf("waits = %q", hvBuildWaitsFor(plan, "roles"))
	}
	script, err := hvBuildScript(plan, "validate", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Failover-Clustering", "RebootPending", "Hyper-V\\Get-VMSwitch", "Get-VMNetworkAdapter -ManagementOS", "Get-IscsiSession", "Waits for step", "Block "} {
		if !strings.Contains(script, want) {
			t.Fatalf("validate script misses %q", want)
		}
	}
	join := plan
	join.Cluster.Join = true
	joinScript, err := hvBuildScript(join, "cluster", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(joinScript, "Get-ClusterSharedVolume") || !strings.Contains(joinScript, "joining") {
		t.Fatal("the join script must check the cluster's disks are visible on the node")
	}
	for _, forbidden := range []string{"Start-Service", "Set-Service", "CredSSP", "-EncodedCommand"} {
		if strings.Contains(script+joinScript, forbidden) {
			t.Fatalf("readiness script contains %q", forbidden)
		}
	}
}

func TestHVBuildLiveProgressFollowsEachChange(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	step := hvBuildStepInfo{ID: "network", Title: "Virtual switches and host adapters"}
	live := newHVBuildLive(step, []string{"HV2"}, map[string][]string{"HV2": {"Create SET switch SETswitch", "Add host adapter LM"}}, map[string]string{"HV2": "HV-HOST02 (was VMHOST002)"}, now)
	live.Begin("HV2")
	if text, ok := live.Line("HV2", `SIMM-STEP {"i":0,"state":"running"}`, now); !ok || !strings.Contains(text, "Create SET switch") {
		t.Fatalf("running line = %q %v", text, ok)
	}
	if live.Runs[0].Items[0].State != "running" || live.Runs[0].Items[1].State != "pending" {
		t.Fatalf("items = %+v", live.Runs[0].Items)
	}
	text, _ := live.Line("HV2", `SIMM-STEP {"i":0,"state":"done","output":"Name : SETswitch","restart":true}`, now.Add(5*time.Second))
	if !strings.Contains(text, "needs a restart") || !strings.Contains(text, "    Name : SETswitch") || !live.Runs[0].Items[0].Restart {
		t.Fatalf("done line = %q", text)
	}
	live.Line("HV2", `SIMM-STEP {"i":1,"state":"running"}`, now)
	if plain, ok := live.Line("HV2", "a plain line", now); ok || plain != "a plain line" {
		t.Fatal("plain lines pass through")
	}
	if _, ok := live.Line("HV2", "SIMM-STEP {broken", now); !ok {
		t.Fatal("a broken progress line is swallowed, not shown raw")
	}
	live.Finish("HV2", "failed", "The connection dropped.", now.Add(time.Minute))
	item := live.Runs[0].Items[1]
	if live.Runs[0].Items[0].State != "done" {
		t.Fatal("a finished change stays done")
	}
	if item.State != "failed" || item.Error != "The connection dropped." || live.Runs[0].State != "failed" {
		t.Fatalf("after finish = %+v", live.Runs[0])
	}
	if len(live.Log) < 4 {
		t.Fatalf("log = %v", live.Log)
	}
}

func TestHVBuildVerifyAdviceNamesTheTeamPortsAndVLAN(t *testing.T) {
	plan := hvBuildPlan{Switches: []hvBuildSwitch{{Name: "SETswitch", ManagementOS: true, ManagementVLAN: "120"}}}
	node := hvBuildNode{Name: "192.168.120.35", Computer: "HV-HOST02", Switches: map[string][]string{"SETswitch": {"NIC2", "NIC1"}}}
	result := &hvBuildVerifyResult{Computer: node.Name, Reachable: false, Waited: 300}
	hvBuildVerifyAdvice(result, plan, node)
	if result.OK || !strings.Contains(result.Advice, "HV-HOST02 did not answer over WinRM within 5 minutes") || !strings.Contains(result.Advice, "NIC1, NIC2") || !strings.Contains(result.Advice, "tagged with VLAN 120") {
		t.Fatalf("advice = %q", result.Advice)
	}
	plan.Switches[0].ManagementVLAN = ""
	result = &hvBuildVerifyResult{Reachable: true, Checks: []hvBuildVerifyCheck{{Name: "gateway", OK: false, Detail: "The gateway 192.168.120.1 does not answer"}, {Name: "address", OK: true}}}
	hvBuildVerifyAdvice(result, plan, node)
	if result.OK || !strings.Contains(result.Advice, "untagged") || !strings.Contains(result.Advice, "gateway 192.168.120.1") {
		t.Fatalf("untagged advice = %q", result.Advice)
	}
	result = &hvBuildVerifyResult{Reachable: true, Checks: []hvBuildVerifyCheck{{OK: true}}}
	hvBuildVerifyAdvice(result, plan, node)
	if !result.OK || result.Advice != "" {
		t.Fatalf("a good check gives no advice: %+v", result)
	}
	if !hvBuildManagementMoves(plan) || hvBuildManagementSwitch(plan).Name != "SETswitch" {
		t.Fatal("management switch not found")
	}
}

func TestHVBuildJoinSuggestsTheClusterManagementVLAN(t *testing.T) {
	read := hvBuildTestCluster()
	read.Template.HostNICs[0].VLAN = "120"
	drafted := hvBuildPlan{Name: "Join", Cluster: hvBuildCluster{Enabled: true}}
	plan, err := hvBuildAdopt(&drafted, read)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Existing == nil || plan.Existing.ManagementVLANs["SETswitch"] != "120" {
		t.Fatalf("existing = %+v", plan.Existing)
	}
	// Untagged management is recorded as such, so the page can say so.
	read = hvBuildTestCluster()
	plan, err = hvBuildAdopt(&drafted, read)
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := plan.Existing.ManagementVLANs["SETswitch"]; !ok || v != "" {
		t.Fatalf("untagged = %q %v", v, ok)
	}
}
