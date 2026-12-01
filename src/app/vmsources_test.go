package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSourcesMergeOpenSavedAndRecorded(t *testing.T) {
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	open := []vmConnectionState{
		{Server: "vc.example.com", Kind: vmConnKindVSphere, Active: true, SignedIn: true, VMs: 40, Hosts: 3},
		{Server: "hvclu.example.com", Kind: vmConnKindHyperV, VMs: 12, Hosts: 2},
	}
	saved := []vmSavedInventory{
		{Folder: `C:\Out\VMware_vc.example.com`, Server: "VC.example.com", ServerType: "vCenter Server", CollectedAt: now.Add(-time.Hour), VMs: 40},
		{Folder: `C:\Out\VMware_vc.example.com_old`, Server: "vc.example.com", ServerType: "vCenter Server", CollectedAt: now.Add(-48 * time.Hour), VMs: 38},
		{Folder: `C:\Out\VMware_esx2.example.com`, Server: "esx2.example.com", ServerType: "ESXi host", CollectedAt: now.Add(-24 * time.Hour), VMs: 5},
		{Folder: `C:\Out\VMware_esx3.example.com`, Server: "esx3.example.com", ServerType: "ESXi host", CollectedAt: now.Add(-2 * time.Hour), VMs: 7},
	}
	recorded := []hostArchiveSummary{
		{Kind: "host", Platform: hostArchiveVSphere, Server: "vc.example.com", Status: "present", LastSeen: now},
		{Kind: "host", Platform: hostArchiveVSphere, Server: "vc.example.com", Status: "removed", LastSeen: now},
		{Kind: "cluster", Platform: hostArchiveVSphere, Server: "vc.example.com", Status: "present", LastSeen: now},
		{Kind: "host", Platform: hostArchiveHyperV, Server: "hv-old.example.com", Status: "removed", LastSeen: now.Add(-72 * time.Hour)},
		{Kind: "host", Platform: hostArchiveVSphere, Server: "vc2.example.com", Status: "present", LastSeen: now.Add(-time.Hour)},
	}
	list := vmBuildSources(open, saved, recorded)
	want := []string{"vsphere:vc.example.com", "hyperv:hvclu.example.com", "vsphere:esx3.example.com", "vsphere:esx2.example.com", "vsphere:vc2.example.com", "hyperv:hv-old.example.com"}
	if len(list) != len(want) {
		t.Fatalf("got %d sources: %+v", len(list), list)
	}
	for i, k := range want {
		if list[i].Key != k {
			t.Fatalf("source %d is %s, want %s", i, list[i].Key, k)
		}
	}
	vc := list[0]
	if !vc.Open || !vc.Active || !vc.Saved || vc.Folder != `C:\Out\VMware_vc.example.com` || vc.Recorded != 2 || vc.Removed != 1 {
		t.Fatalf("vCenter entry: %+v", vc)
	}
	if list[2].Open || !list[2].Saved || list[2].VMs != 7 {
		t.Fatalf("saved entry: %+v", list[2])
	}
	if list[4].Saved || list[4].Recorded != 1 || list[4].ReadAt == "" {
		t.Fatalf("recorded-only entry: %+v", list[4])
	}
	if !vmSourceFolderAllowed(`c:\out\vmware_esx2.example.com\`, saved) || vmSourceFolderAllowed(`C:\Windows`, saved) || vmSourceFolderAllowed("", saved) {
		t.Fatal("folder check")
	}
}

func TestSavedInventoryHeaderIsReadAndCached(t *testing.T) {
	dir := t.TempDir()
	folder := filepath.Join(dir, "VMware_vc.example.com")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	body := `{"schema":1,"server":"vc.example.com","serverType":"vCenter Server","collectedAt":"2026-12-01T08:00:00Z","vms":[{},{},{}],"hosts":[{}]}`
	if err := os.WriteFile(filepath.Join(folder, vmInventoryFile), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(dir, "VMware_bad")
	_ = os.MkdirAll(bad, 0o755)
	_ = os.WriteFile(filepath.Join(bad, vmInventoryFile), []byte(`{"schema":2}`), 0o644)
	list := vmSavedInventoriesIn(append(hostArchiveScanFolders(dir), folder))
	if len(list) != 1 || list[0].Server != "vc.example.com" || list[0].VMs != 3 || list[0].Hosts != 1 || list[0].Folder != folder {
		t.Fatalf("saved: %+v", list)
	}
	if again := vmSavedInventoriesIn([]string{folder}); len(again) != 1 || again[0].VMs != 3 {
		t.Fatalf("cached: %+v", again)
	}
}
