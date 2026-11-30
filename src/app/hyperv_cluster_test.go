package main

import (
	"strings"
	"testing"
	"time"
)

// A cluster read by its own address (192.0.2.45): the node that answered,
// one more node read with the same account, and a third node that did not
// answer. Synthetic data shaped like Read-HyperVHost.ps1's output.
const hypervClusterFixture = `{"ok":true,"error":"","result":{
 "host":{"name":"192.0.2.45","computerName":"NODE01","isLocal":false,"account":"EXAMPLE\\admin","cluster":"CLU01","cores":32,"memoryBytes":1000,"osName":"Windows Server 2022",
  "volumes":[{"name":"C:","fileSystem":"NTFS","capacityBytes":100,"freeBytes":50},{"name":"C:\\ClusterStorage\\Volume1","fileSystem":"CSVFS","capacityBytes":1000,"freeBytes":500}]},
 "switches":[{"id":"s1","name":"SET"}],
 "vms":[{"id":"11111111-1111-1111-1111-111111111111","name":"APP01","enabledState":2,"generation":2,
   "disks":[{"path":"C:\\ClusterStorage\\Volume1\\APP01.vhdx","controller":"SCSI","maxInternalSize":10,"fileSize":5},{"path":"C:\\VMs\\APP01-local.vhdx","controller":"SCSI","maxInternalSize":10,"fileSize":5}],
   "nics":[{"name":"Network Adapter","mac":"00155D000001","switch":"SET","connected":true,"vlan":120}]}],
 "clusterNodesRead":true,
 "nodes":[
  {"name":"NODE02","state":"up","addresses":["192.0.2.33"],"ok":true,
   "host":{"name":"NODE02","computerName":"NODE02","reachedAs":"192.0.2.33","cluster":"CLU01","cores":32,"memoryBytes":1000,
    "volumes":[{"name":"C:","fileSystem":"NTFS","capacityBytes":100,"freeBytes":40},{"name":"C:\\ClusterStorage\\Volume1","fileSystem":"CSVFS","capacityBytes":1000,"freeBytes":500}]},
   "switches":[{"id":"s2","name":"SET"}],
   "vms":[{"id":"22222222-2222-2222-2222-222222222222","name":"PRINT01","enabledState":2,"generation":2,
     "disks":[{"path":"C:\\ClusterStorage\\Volume1\\PRINT01.vhdx","controller":"SCSI","maxInternalSize":10,"fileSize":5},{"path":"C:\\VMs\\PRINT01-local.vhdx","controller":"SCSI","maxInternalSize":10,"fileSize":5}],
     "nics":[{"name":"Network Adapter","mac":"00155D000002","switch":"SET","connected":true,"vlan":120}]}]},
  {"name":"NODE03","state":"up","addresses":["192.0.2.34"],"ok":false,"error":"Could not connect to NODE03: WinRM cannot complete the operation."}],
 "clusterVMs":[{"name":"APP01","ownerNode":"NODE01","state":0},{"name":"PRINT01","ownerNode":"NODE02","state":0},{"name":"DB01","ownerNode":"NODE03","state":0}],
 "warnings":[]}}`

func TestHyperVClusterReadListsEveryNode(t *testing.T) {
	report, err := parseHypervResult([]byte(hypervClusterFixture))
	if err != nil {
		t.Fatal(err)
	}
	inventory := hypervInventoryFromReport(*report, false, time.Date(2026, 11, 30, 7, 0, 0, 0, time.UTC), "test")
	if inventory.Server != "192.0.2.45" || len(inventory.Clusters) != 1 || inventory.Clusters[0].Hosts != 3 || inventory.Clusters[0].CPUCores != 64 {
		t.Fatalf("cluster: %+v %+v", inventory.Server, inventory.Clusters)
	}
	if len(inventory.Hosts) != 3 || inventory.Hosts[0].Name != "NODE01" || inventory.Hosts[1].Name != "NODE02" || inventory.Hosts[2].Name != "NODE03" {
		t.Fatalf("hosts: %+v", inventory.Hosts)
	}
	if inventory.Hosts[0].Reach != "NODE01" || inventory.Hosts[1].Reach != "192.0.2.33" {
		t.Fatalf("a node is reached by its own name or the address it answered on, never the cluster's address: %q %q", inventory.Hosts[0].Reach, inventory.Hosts[1].Reach)
	}
	if down := inventory.Hosts[2]; down.ConnectionState != "notResponding" || !strings.Contains(down.ReadError, "WinRM") || len(down.Addresses) != 1 {
		t.Fatalf("node not read: %+v", down)
	}
	if len(inventory.VMs) != 2 || inventory.VMs[0].Host != "NODE01" || inventory.VMs[1].Host != "NODE02" || inventory.VMs[1].Cluster != "CLU01" {
		t.Fatalf("VMs: %+v", inventory.VMs)
	}
	if got := hypervHostOf(inventory, inventory.VMs[1]); got != "192.0.2.33" {
		t.Fatalf("PRINT01 runs on %q", got)
	}
	print := inventory.VMs[1]
	if print.Disks[0].Datastore != `C:\ClusterStorage\Volume1` || print.Disks[1].Datastore != "C: on NODE02" || print.Disks[1].LocalPath != `\\192.0.2.33\C$\VMs\PRINT01-local.vhdx` {
		t.Fatalf("disks: %+v", print.Disks)
	}
	stores := map[string]vmDatastore{}
	for _, store := range inventory.Datastores {
		stores[store.Name] = store
	}
	csv := stores[`C:\ClusterStorage\Volume1`]
	if csv.Type != "CSV" || csv.VMCount != 2 || len(csv.Hosts) != 2 || stores["C: on NODE01"].Type != "NTFS" || stores["C: on NODE02"].FreeBytes != 40 {
		t.Fatalf("datastores: %+v", inventory.Datastores)
	}
	if len(inventory.Networks) != 2 { // SET and SET (VLAN 120), shared by both nodes
		t.Fatalf("networks: %+v", inventory.Networks)
	}
	text := strings.Join(inventory.Warnings, "\n")
	if !strings.Contains(text, "NODE03 owns DB01") || strings.Contains(text, "Only its own VMs") {
		t.Fatalf("warnings: %s", text)
	}
}

func TestHyperVClusterReadOfOneNodeSaysSo(t *testing.T) {
	report := hypervReport{Host: hypervHostReport{Name: "NODE01", ComputerName: "NODE01", Cluster: "CLU01"}}
	inventory := hypervInventoryFromReport(report, false, time.Now(), "test")
	if !strings.Contains(strings.Join(inventory.Warnings, " "), "Read every node of its cluster") {
		t.Fatalf("warnings: %v", inventory.Warnings)
	}
	// A host that is not clustered keeps the name it was read by.
	single := hypervInventoryFromReport(hypervReport{Host: hypervHostReport{Name: "192.0.2.10", ComputerName: "HV10"}}, false, time.Now(), "test")
	if single.Hosts[0].Name != "192.0.2.10" || hypervHostOf(single, vmMachine{Host: "192.0.2.10"}) != "192.0.2.10" {
		t.Fatalf("single host: %+v", single.Hosts)
	}
	if hypervSourceHost("192.0.2.45", "") != "192.0.2.45" || hypervSourceHost("192.0.2.45", "NODE02") != "NODE02" {
		t.Fatal("source host")
	}
}

func TestSavedOneNodeReadIsReworded(t *testing.T) {
	inventory := vmInventory{ServerType: hypervServerType, Warnings: []string{"This host is a member of failover cluster MCHC. Only its own VMs were read; read each cluster node to see every VM.", "Other."}}
	hypervUpdateOldWarnings(&inventory)
	if inventory.Warnings[0] != hypervOneNodeWarning("MCHC") || inventory.Warnings[1] != "Other." {
		t.Fatalf("warnings: %v", inventory.Warnings)
	}
}
