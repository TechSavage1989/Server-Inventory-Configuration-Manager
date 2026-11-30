package main

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
	"time"
)

// hvCheckTestPlan is a join of one new node to a cluster with one existing
// member, iSCSI over two subnets with MPIO and jumbo frames.
func hvCheckTestPlan() hvBuildPlan {
	return hvBuildPlan{
		Name: "Join",
		Nodes: []hvBuildNode{{
			Name:     "HV-HOST02",
			Switches: map[string][]string{"VM": {"NIC1", "NIC2"}},
			Storage:  []hvBuildNodeNIC{{Adapter: "ISCSI-A", IP: "10.0.20.12/24"}, {Adapter: "ISCSI-B", IP: "10.0.21.12/24"}},
			HostIPs:  map[string]string{"LiveMigration": "10.0.30.12/24"},
			HostAdapters: map[string]string{
				"LiveMigration": "LM-1",
			},
			ManagementIP: "192.0.2.12/24",
		}},
		Storage:  hvBuildStorage{Kind: "iscsi", MPIO: true, Jumbo: true, Portals: []string{"10.0.20.50:3260", "10.0.21.50:3260"}},
		Cluster:  hvBuildCluster{Enabled: true, Join: true, Name: "HVCL01", Addresses: []string{"192.0.2.20/24"}},
		Settings: hvBuildSettings{MigrationAuth: "Kerberos", MaxMigrations: 2, MaxStorageMigrations: 2, Performance: "Compression", EnhancedSession: "on", NumaSpanning: "on", PowerPlan: "high"},
	}
}

func hvCheckTestNode(name string) *hvCheckNode {
	return &hvCheckNode{
		Computer: name, Reached: true,
		Identity: hvCheckIdentity{Name: name, Domain: "corp.example.com", PartOfDomain: true, Caption: "Microsoft Windows Server 2025 Datacenter", Edition: "ServerDatacenter", Build: 26100, UBR: 2894, TimeZone: "Eastern Standard Time", Manufacturer: "Example", Model: "R750", BIOSVersion: "2.19.1", CPUModel: "Xeon Gold 6338", Sockets: 2, Cores: 64, Logical: 128, HyperThreading: true, VBS: 0, BootTime: "2026-11-29T10:00:00"},
		ISCSI: hvCheckISCSI{ServicePresent: true, ServiceStatus: "Running", StartType: "Auto", Initiator: "iqn.1991-05.com.microsoft:" + strings.ToLower(name) + ".corp.example.com", Port: true,
			Sessions: []hvCheckISCSISession{
				{Target: "iqn.array:a", InitiatorIP: "10.0.20.12", TargetIP: "10.0.20.50", TargetPort: 3260, Connected: true, Persistent: true},
				{Target: "iqn.array:a", InitiatorIP: "10.0.21.12", TargetIP: "10.0.21.50", TargetPort: 3260, Connected: true, Persistent: true},
			},
			Logins: []hvCheckISCSILogin{
				{Target: "iqn.array:a", TargetIP: "10.0.20.50", TargetPort: 3260, InitiatorIP: "10.0.20.12"},
				{Target: "iqn.array:a", TargetIP: "10.0.21.50", TargetPort: 3260, InitiatorIP: "10.0.21.12"},
			}},
		Adapters: []hvCheckNIC{
			{Name: "NIC1", MAC: "00-15-5D-00-00-01", Status: "Up", SpeedMb: 25000, Jumbo: 9014, MTU: 9000, SwitchBound: true, Switch: "VM"},
			{Name: "NIC2", MAC: "00-15-5D-00-00-02", Status: "Up", SpeedMb: 25000, Jumbo: 9014, MTU: 9000, SwitchBound: true, Switch: "VM"},
			{Name: "ISCSI-A", MAC: "00-15-5D-00-00-03", Status: "Up", SpeedMb: 10000, IPs: []string{"10.0.20.12/24"}, Jumbo: 9014, MTU: 9000},
			{Name: "ISCSI-B", MAC: "00-15-5D-00-00-04", Status: "Up", SpeedMb: 10000, IPs: []string{"10.0.21.12/24"}, Jumbo: 9014, MTU: 9000},
			{Name: "LM-1", MAC: "00-15-5D-00-00-05", Status: "Up", SpeedMb: 10000, IPs: []string{"10.0.30.12/24"}, Jumbo: 9014, MTU: 9000},
		},
		Reach: hvCheckReach{Adapter: "vEthernet (VM)", Expected: "192.0.2.12", Held: true, Address: "192.0.2.12/24", Gateway: "192.0.2.1", GatewayOK: true, Domain: "corp.example.com", DNSServers: []string{"192.0.2.5"}, SRVRecords: []string{"dc01.corp.example.com"}, DCs: []hvCheckReachable{{Name: "dc01.corp.example.com", OK: true}}},
		Pings: []hvCheckPing{{From: "10.0.20.12", To: "10.0.20.50", Size: 8972, OK: true}},
		Disks: []hvCheckDisk{
			{Number: 0, Name: "BOSS", Bus: "SATA", Boot: true, System: true, SizeBytes: 480e9},
			{Number: 1, Name: "ARRAY LUN", Bus: "iSCSI", UniqueID: "600A0B80", SizeBytes: 4e12, Clustered: true},
		},
		MPIO: hvCheckMPIO{Installed: true, Disks: []hvCheckMPIODisk{{Name: "MPIO Disk0", UniqueID: "600A0B80", DSM: "Microsoft DSM", Policy: "Round Robin", Paths: 2, States: []string{"Active/Optimized", "Active/Unoptimized"}}}},
		Host: &hvCheckHost{VMPath: `C:\ClusterStorage\Volume1`, VHDPath: `C:\ClusterStorage\Volume1`, MigrationOn: true, Auth: "Kerberos", Performance: "Compression", Max: 2, MaxStorage: 2, NUMASpanning: "on", EnhancedSession: "on", PowerPlan: hvHighPerformancePlan},
		ShieldedCerts: []hvBuildShieldedCert{
			{Thumbprint: "AAAA", Subject: "CN=Shielded VM Encryption Certificate (UntrustedGuardian) (HV-HOST01)", HasPrivateKey: true},
			{Thumbprint: "BBBB", Subject: "CN=Shielded VM Signing Certificate (UntrustedGuardian) (HV-HOST01)", HasPrivateKey: true},
		},
		ClusterUser: true,
		Tools:       hvCheckTools{Features: map[string]string{"Hyper-V": "Installed", "Hyper-V-Tools": "Installed", "Hyper-V-PowerShell": "Installed", "Failover-Clustering": "Installed", "RSAT-Clustering-Mgmt": "Installed", "RSAT-Clustering-PowerShell": "Installed"}},
	}
}

func hvCheckTestInput() *hvCheckInput {
	return &hvCheckInput{
		Plan:    hvCheckTestPlan(),
		Members: []string{"HV-HOST01"},
		Nodes:   map[string]*hvCheckNode{"HV-HOST01": hvCheckTestNode("HV-HOST01"), "HV-HOST02": hvCheckTestNode("HV-HOST02")},
		Now:     time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC),
	}
}

func hvCheckRun(t *testing.T, id string, in *hvCheckInput) []hvCheckResult {
	t.Helper()
	for _, def := range hvCheckCatalog() {
		if def.ID == id {
			return hvRunChecks([]hvCheckDef{def}, in)
		}
	}
	t.Fatalf("no check %s", id)
	return nil
}

// hvCheckOne finds the result for a target and item.
func hvCheckOne(t *testing.T, results []hvCheckResult, target, item string) hvCheckResult {
	t.Helper()
	for _, r := range results {
		if r.Target == target && (item == "" || strings.HasPrefix(r.Item, item)) {
			return r
		}
	}
	t.Fatalf("no result for %s %s in %+v", target, item, results)
	return hvCheckResult{}
}

func TestHVCheckHealthyJoinPassesEveryCheck(t *testing.T) {
	in := hvCheckTestInput()
	in.ValidationReport = `<html><body><div class="success">Validation passed</div></body></html>`
	in.Cluster = &hvCheckCluster{Name: "HVCL01", Nodes: []hvCheckClusterNode{{Name: "HV-HOST01", State: "Up"}, {Name: "HV-HOST02", State: "Up"}},
		Networks: []hvCheckClusterNet{{Name: "Management", Role: 3, State: "Up"}},
		Groups:   []hvCheckClusterGroup{{Name: "Cluster Group", State: "Online", Owner: "HV-HOST01"}},
		CSVs:     []hvCheckClusterCSV{{Name: "HV-CSV01", State: "Online", Owner: "HV-HOST01", PerNode: map[string]string{"HV-HOST01": "Direct", "HV-HOST02": "Direct"}}},
		Quorum:   hvCheckClusterQuorum{Type: "NodeAndDiskMajority", Resource: "Witness", State: "Online"}}
	in.BootBefore = map[string]string{"HV-HOST02": "2026-11-29T09:00:00"}
	results := hvRunChecks(hvChecksFor(hvCheckStepAll, ""), in)
	for _, r := range results {
		if r.Status == hvCheckFail || r.Status == hvCheckWarn {
			t.Errorf("%s", hvCheckLine(r))
		}
	}
	if len(results) < 30 {
		t.Fatalf("only %d results", len(results))
	}
}

func TestHVCheckFindsAPIPAAndWrongAddresses(t *testing.T) {
	in := hvCheckTestInput()
	n := in.Nodes["HV-HOST02"]
	n.Adapters[2].IPs = nil
	n.Adapters[2].APIPA = []string{"169.254.10.4"}
	n.Adapters[2].DHCP = true
	n.Adapters[3].Jumbo = 1514
	n.Adapters = append(n.Adapters, hvCheckNIC{Name: "LM-2", MAC: "00-15-5D-00-00-06", Status: "Up", APIPA: []string{"169.254.1.1"}})
	results := hvCheckRun(t, "adapters", in)
	a := hvCheckOne(t, results, "HV-HOST02", "ISCSI-A")
	if a.Status != hvCheckFail || a.FixID != hvFixStorage || !strings.Contains(strings.Join(a.Evidence, " "), "APIPA") {
		t.Fatalf("APIPA: %+v", a)
	}
	if b := hvCheckOne(t, results, "HV-HOST02", "ISCSI-B"); b.Status != hvCheckFail || !strings.Contains(strings.Join(b.Evidence, " "), "jumbo") {
		t.Fatalf("jumbo: %+v", b)
	}
	if spare := hvCheckOne(t, results, "HV-HOST02", "LM-2"); spare.Status != hvCheckWarn {
		t.Fatalf("spare APIPA port: %+v", spare)
	}
	// A planned adapter renamed by MAC is still found.
	in = hvCheckTestInput()
	in.Plan.Nodes[0].AdapterNames = []hvBuildAdapterName{{MAC: "00:15:5d:00:00:05", Name: "LiveMig", From: "LM-1"}}
	in.Nodes["HV-HOST02"].Adapters[4].Name = "Ethernet 5"
	if r := hvCheckOne(t, hvCheckRun(t, "adapters", in), "HV-HOST02", "LM-1"); r.Status != hvCheckPass {
		t.Fatalf("rename by MAC: %+v", r)
	}
}

func TestHVCheckTaggedOnlyManagementPortIsUnreachable(t *testing.T) {
	// A node left untagged on a port that now carries only tagged frames
	// keeps its address but reaches nothing.
	in := hvCheckTestInput()
	r := &in.Nodes["HV-HOST02"].Reach
	r.GatewayOK = false
	r.SRVRecords = nil
	r.SRVError = "DNS name does not exist"
	r.DCs = nil
	results := hvCheckRun(t, "management", in)
	if g := hvCheckOne(t, results, "HV-HOST02", "Default gateway"); g.Status != hvCheckWarn {
		t.Fatalf("gateway: %+v", g)
	}
	if d := hvCheckOne(t, results, "HV-HOST02", "Domain controllers"); d.Status != hvCheckFail {
		t.Fatalf("dcs: %+v", d)
	}
}

func TestHVCheckFindsDuplicateAndMissingLogins(t *testing.T) {
	in := hvCheckTestInput()
	s := &in.Nodes["HV-HOST02"].ISCSI
	s.Logins = append(s.Logins, s.Logins[0])
	s.Sessions = s.Sessions[:1]
	results := hvCheckRun(t, "iscsi-paths", in)
	dup := hvCheckOne(t, results, "HV-HOST02", "Path 10.0.20.12 to 10.0.20.50")
	if dup.Status != hvCheckWarn || dup.FixID != hvFixISCSIDedupe {
		t.Fatalf("duplicate: %+v", dup)
	}
	missing := hvCheckOne(t, results, "HV-HOST02", "Path 10.0.21.12 to 10.0.21.50")
	if missing.Status != hvCheckFail || missing.FixID != hvFixStorage {
		t.Fatalf("missing: %+v", missing)
	}
}

func TestHVCheckISCSIServiceStoppedOffersTheStartStep(t *testing.T) {
	in := hvCheckTestInput()
	s := &in.Nodes["HV-HOST02"].ISCSI
	s.ServiceStatus, s.StartType, s.Initiator = "Stopped", "Manual", ""
	results := hvCheckRun(t, "iscsi-name", in)
	if r := hvCheckOne(t, results, "HV-HOST02", "iSCSI service"); r.Status != hvCheckFail || r.FixID != hvFixISCSIService {
		t.Fatalf("service: %+v", r)
	}
	if fix := hvCheckFixes()[hvFixISCSIService]; fix.Step != "iscsiservice:%s" {
		t.Fatalf("fix: %+v", fix)
	}
}

func TestHVCheckDiskSeenTwiceAndPathDown(t *testing.T) {
	in := hvCheckTestInput()
	n := in.Nodes["HV-HOST02"]
	n.Disks = append(n.Disks, hvCheckDisk{Number: 2, Name: "ARRAY LUN", Bus: "iSCSI", UniqueID: "600A0B80", SizeBytes: 4e12, Offline: true})
	if r := hvCheckOne(t, hvCheckRun(t, "disks", in), "HV-HOST02", "ARRAY LUN"); r.Status != hvCheckFail || !strings.Contains(r.Actual, "2 times") {
		t.Fatalf("seen twice: %+v", r)
	}
	n.MPIO.Disks[0].States = []string{"Active/Optimized", "Failed"}
	if r := hvCheckOne(t, hvCheckRun(t, "mpio", in), "HV-HOST02", "MPIO Disk0"); r.Status != hvCheckFail {
		t.Fatalf("path down: %+v", r)
	}
	n.MPIO.Disks[0].States = []string{"Active/Optimized"}
	n.MPIO.Disks[0].Paths = 1
	if r := hvCheckOne(t, hvCheckRun(t, "mpio", in), "HV-HOST02", "MPIO Disk0"); r.Status != hvCheckFail {
		t.Fatalf("too few paths: %+v", r)
	}
	n.MPIO.Installed = false
	if r := hvCheckOne(t, hvCheckRun(t, "mpio", in), "HV-HOST02", "Multipath"); r.Status != hvCheckFail || r.FixID != hvFixStorage {
		t.Fatalf("mpio missing: %+v", r)
	}
}

func TestHVCheckMissingGuardianCertificate(t *testing.T) {
	in := hvCheckTestInput()
	in.Nodes["HV-HOST02"].ShieldedCerts = nil
	results := hvCheckRun(t, "svm-certs", in)
	if r := hvCheckOne(t, results, "HV-HOST02", "Certificates"); r.Status != hvCheckWarn || r.FixID != hvFixSVMCerts {
		t.Fatalf("no vTPM VMs yet: %+v", r)
	}
	in.Nodes["HV-HOST01"].VTPMVMs = []string{"APP01"}
	if r := hvCheckOne(t, hvCheckRun(t, "svm-certs", in), "HV-HOST02", "Certificates"); r.Status != hvCheckFail || !strings.Contains(strings.Join(r.Evidence, " "), "APP01") {
		t.Fatalf("vTPM VM: %+v", r)
	}
}

func TestHVCheckRedirectedCSVAndClusterProblems(t *testing.T) {
	in := hvCheckTestInput()
	in.Nodes["HV-HOST02"].ClusterUser = false
	in.Cluster = &hvCheckCluster{Name: "HVCL01", Nodes: []hvCheckClusterNode{{Name: "HV-HOST01", State: "Up"}, {Name: "HV-HOST02", State: "Paused"}},
		Networks: []hvCheckClusterNet{{Name: "LiveMigration", Role: 1, State: "Partitioned"}},
		Groups:   []hvCheckClusterGroup{{Name: "APP01", State: "Failed", Owner: "HV-HOST02"}, {Name: "Available Storage", State: "Offline"}},
		CSVs:     []hvCheckClusterCSV{{Name: "HV-CSV01", State: "Online", Owner: "HV-HOST01", PerNode: map[string]string{"HV-HOST01": "Direct", "HV-HOST02": "FileSystemRedirected"}}},
		Quorum:   hvCheckClusterQuorum{Type: "NodeMajority"}}
	results := hvCheckRun(t, "cluster-health", in)
	want := map[string]string{"Node HV-HOST02": hvCheckWarn, "Network LiveMigration": hvCheckFail, "Role APP01": hvCheckFail, "Role Available Storage": hvCheckPass, "CSV HV-CSV01": hvCheckFail, "Quorum": hvCheckWarn}
	for item, status := range want {
		if r := hvCheckOne(t, results, "HVCL01", item); r.Status != status {
			t.Errorf("%s: %+v", item, r)
		}
	}
	if r := hvCheckOne(t, results, "HV-HOST02", "CLIUSR"); r.Status != hvCheckWarn {
		t.Fatalf("cliusr: %+v", r)
	}
	if r := hvCheckOne(t, results, "HVCL01", "CSV"); !strings.Contains(strings.Join(r.Evidence, " "), "HV-HOST02: FileSystemRedirected") {
		t.Fatalf("redirected evidence: %+v", r)
	}
}

func TestHVCheckValidationReportWithFailures(t *testing.T) {
	in := hvCheckTestInput()
	in.ValidationReport = `<html><body><table>
<tr><td class="warn">The nodes have different software update levels. KB5046617 is missing on HV-HOST02.</td></tr>
<tr><td class="error">Network interfaces HV-HOST01 - LM and HV-HOST02 - LM-1 are on the same cluster network, yet address 10.0.30.12 is not reachable from 10.0.30.11 using UDP on port 3343.</td></tr>
</table></body></html>`
	results := hvCheckRun(t, "validation", in)
	if len(results) < 2 {
		t.Fatalf("results: %+v", results)
	}
	for _, r := range results {
		if r.Status != hvCheckFail || len(r.Evidence) == 0 {
			t.Fatalf("finding: %+v", r)
		}
	}
	if !strings.Contains(strings.Join(results[0].Evidence, " "), "The report says") {
		t.Fatalf("report text kept: %+v", results[0])
	}
}

func TestHVCheckRestartThatDidNotHappen(t *testing.T) {
	in := hvCheckTestInput()
	in.BootBefore = map[string]string{"HV-HOST02": "2026-11-29T10:00:00"}
	r := hvCheckOne(t, hvCheckRun(t, "restart", in), "HV-HOST02", "Boot time")
	if r.Status != hvCheckFail || r.FixID != hvFixRestart {
		t.Fatalf("restart: %+v", r)
	}
	in.Nodes["HV-HOST02"].Identity.BootTime = "2026-11-29T10:06:12"
	if r := hvCheckOne(t, hvCheckRun(t, "restart", in), "HV-HOST02", "Boot time"); r.Status != hvCheckPass {
		t.Fatalf("restarted: %+v", r)
	}
}

func TestHVCheckComparesWithTheExistingNode(t *testing.T) {
	in := hvCheckTestInput()
	n := in.Nodes["HV-HOST02"]
	n.Identity.TimeZone = "Pacific Standard Time"
	n.Identity.UBR = 1742
	n.Identity.BIOSVersion = "2.12.2"
	n.Host.EnhancedSession = "off"
	n.Host.PowerPlan = "381b4222-f694-41f0-9685-ff5bb260df2e"
	id := hvCheckRun(t, "identity", in)
	if r := hvCheckOne(t, id, "HV-HOST02", "Time zone"); r.Status != hvCheckWarn || r.FixID != hvFixTimeZone || r.Expected != "Eastern Standard Time" {
		t.Fatalf("time zone: %+v", r)
	}
	if r := hvCheckOne(t, id, "HV-HOST02", "Firmware"); r.Status != hvCheckWarn {
		t.Fatalf("firmware: %+v", r)
	}
	if r := hvCheckOne(t, hvCheckRun(t, "updates", in), "HV-HOST02", "Update level"); r.Status != hvCheckWarn || r.Expected != "26100.2894" {
		t.Fatalf("updates: %+v", r)
	}
	hs := hvCheckRun(t, "host-settings", in)
	if r := hvCheckOne(t, hs, "HV-HOST02", "Enhanced session"); r.Status != hvCheckWarn || r.FixID != hvFixHostSettings {
		t.Fatalf("enhanced: %+v", r)
	}
	if r := hvCheckOne(t, hs, "HV-HOST02", "Power plan"); r.Status != hvCheckWarn || r.Actual != "Balanced" {
		t.Fatalf("power: %+v", r)
	}
	// A computer that does not answer is a Fail, never a silent pass.
	in.Nodes["HV-HOST02"] = &hvCheckNode{Computer: "HV-HOST02", Error: "WinRM cannot complete the operation"}
	if r := hvCheckOne(t, hvCheckRun(t, "identity", in), "HV-HOST02", "Reached"); r.Status != hvCheckFail {
		t.Fatalf("unreached: %+v", r)
	}
}

func TestHVCheckJumboPingFailure(t *testing.T) {
	in := hvCheckTestInput()
	in.Nodes["HV-HOST02"].Pings = []hvCheckPing{{From: "10.0.20.12", To: "10.0.20.50", Size: 8972, OK: false, Note: "Packet needs to be fragmented but DF set."}}
	r := hvCheckOne(t, hvCheckRun(t, "jumbo", in), "HV-HOST02", "Path")
	if r.Status != hvCheckFail || !strings.Contains(strings.Join(r.Evidence, " "), "-f -l 8972") {
		t.Fatalf("jumbo ping: %+v", r)
	}
}

// The facts the PowerShell writes decode into hvCheckNode; field names
// must stay matched.
func TestHVCheckFactsDecodeFromTheScriptsJSON(t *testing.T) {
	raw := `{"computer":"HV-HOST02","reached":true,"identity":{"name":"HV-HOST02","build":26100,"ubr":2894,"vbs":-1,"timeZone":"Eastern Standard Time","bootTime":"2026-11-29T10:00:00"},
"iscsi":{"servicePresent":true,"serviceStatus":"Running","startType":"Auto","initiator":"iqn.x","port":true,"sessions":[{"target":"t","initiatorIp":"10.0.20.12","targetIp":"10.0.20.50","targetPort":3260,"connected":true,"persistent":true}],"logins":[{"target":"t","targetIp":"10.0.20.50","targetPort":3260,"initiatorIp":"10.0.20.12","port":""}]},
"adapters":[{"name":"NIC1","mac":"00-15-5D-00-00-01","status":"Up","speedMb":25000,"ips":["10.0.20.12/24"],"apipa":[],"dhcp":false,"mtu":9000,"jumbo":9014,"vlan":0,"switch":"","switchBound":false,"gateway":false}],
"reach":{"adapter":"vEthernet (VM)","expected":"192.0.2.12","held":true,"address":"192.0.2.12/24","gateway":"192.0.2.1","gatewayOk":true,"dcs":[{"name":"dc01","ok":true}]},
"pings":[{"from":"10.0.20.12","to":"10.0.20.50","size":8972,"ok":true}],
"disks":[{"number":1,"uniqueId":"600A","bus":"iSCSI","sizeBytes":4000000000000}],
"mpio":{"installed":true,"policy":"RR","disks":[{"name":"MPIO Disk0","dsm":"Microsoft DSM","paths":2,"states":["Active/Optimized","Active/Unoptimized"]}]},
"host":{"vmPath":"C:\\VMs","migrationOn":true,"auth":"Kerberos","max":2,"powerPlan":"8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c"},
"shieldedCerts":[{"thumbprint":"AAAA","hasPrivateKey":true}],"vtpmVMs":["APP01"],"clusterUser":true,"cluster":"HVCL01"}`
	var node hvCheckNode
	if err := json.Unmarshal([]byte(raw), &node); err != nil {
		t.Fatal(err)
	}
	if node.Identity.UBR != 2894 || node.Identity.VBS != -1 || len(node.ISCSI.Sessions) != 1 || node.Adapters[0].Jumbo != 9014 || !node.Reach.Held || node.MPIO.Disks[0].Paths != 2 || node.Host.Max != 2 || !node.ShieldedCerts[0].HasPrivateKey || node.VTPMVMs[0] != "APP01" {
		t.Fatalf("decoded %+v", node)
	}
}

// The Check scripts only read: every cmdlet they call has a reading verb
// (or is one of the few named helpers), and they never start a service,
// restart, change a setting or call a changing method.
func TestHVCheckScriptsOnlyRead(t *testing.T) {
	plan := hvCheckTestPlan()
	scripts := []string{hvCheckScript(hvCheckWantFor(plan, plan.Nodes[0])), hvCheckScript(hvCheckWant{Computer: "HV-HOST01"}), hvCheckClusterScript("HVCL01"), hvCheckClusterScript(".")}
	verb := regexp.MustCompile(`\b([A-Z][a-z]+)-([A-Z][A-Za-z]+)\b`)
	reading := map[string]bool{"Get": true, "Test": true, "Select": true, "Where": true, "ForEach": true, "Sort": true, "Group": true, "Measure": true, "Import": true, "ConvertTo": true, "ConvertFrom": true, "Resolve": true, "Join": true}
	named := map[string]bool{"New-Object": true, "Invoke-Quiet": true, "Try-Read": true, "Multi-Path": true, "Multipath-IO": true, "Build-HyperVHost": true, "Failover-Clustering": true, "Clustering-Mgmt": true, "Clustering-PowerShell": true}
	for _, script := range scripts {
		for _, match := range verb.FindAllStringSubmatch(script, -1) {
			if !reading[match[1]] && !named[match[0]] {
				t.Errorf("the check script calls %s", match[0])
			}
		}
		for _, forbidden := range []string{"Invoke-CimMethod", "InvokeMethod", "Start-Service", "Set-Service", "Restart-", "shutdown", "Remove-", "Set-", "Enable-", "Disable-", "Add-", "Connect-", "tzutil", "mpclaim -r", "-n -i", "iscsicli RemovePersistentTarget", "iscsicli AddTarget"} {
			if strings.Contains(script, forbidden) {
				t.Errorf("the check script contains %q", forbidden)
			}
		}
	}
}
