package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFixUpFindsTheOldVMFromThePlansSavedRead(t *testing.T) {
	r := &mbRunner{}
	r.plans = []*mbPlan{
		{Name: "Wave A", Server: "vc01.example.com", Settings: mbSettings{RemoteHost: "hvcl01.example.com", Node: "HV-HOST02"}, VMs: []*mbVM{{ID: "vm-12", Name: "DC01", HyperVID: "11111111-2222-3333-4444-555555555555", CutOver: time.Now()}}},
		{Name: "Wave B", Server: "vc02.example.com", VMs: []*mbVM{{ID: "vm-3", Name: "dc01"}}},
	}
	sources := r.FixSources(" DC01 ")
	if len(sources) != 2 || sources[0].Plan != "Wave A" || sources[0].Host != "HV-HOST02" || sources[1].Host != "" {
		t.Fatalf("sources: %#v", sources)
	}
	root := filepath.Join("C:", "Reports")
	last := discoveryLastFile{Server: "vc01.example.com", Folder: filepath.Join(root, "VMware_vc01")}
	folders := guestFixSavedFolders(last, root, "VC01.example.com", "vc01.example.com")
	if len(folders) != 3 || folders[0] != filepath.Join(root, "VMware_vc01") || !strings.HasSuffix(folders[2], "HyperV_vc01.example.com") {
		t.Fatalf("folders: %v", folders)
	}
	inventory := &vmInventory{VMs: []vmMachine{{ID: "vm-12", Name: "MIGRATED - DO NOT POWER ON - DC01"}, {ID: "vm-9", Name: "APP01"}}}
	if vm := guestFixPickVM(inventory, "vm-12", "DC01"); vm == nil || vm.Name != "DC01" {
		t.Fatalf("by ID: %#v", vm)
	}
	if vm := guestFixPickVM(inventory, "", "app01"); vm == nil || vm.ID != "vm-9" {
		t.Fatalf("by name: %#v", vm)
	}
	if guestFixPickVM(inventory, "vm-0", "NOPE") != nil {
		t.Fatal("an unknown VM was found")
	}
	msg := guestFixNotFound("DC01", sources)
	if !strings.Contains(msg.Say, "vc01.example.com") || msg.Fix == nil || msg.Fix.Tool != "environment" {
		t.Fatalf("not found: %#v", msg)
	}
	if generic := guestFixNotFound("DC01", nil); generic.Fix == nil || strings.Contains(generic.Text(), "inventory") {
		t.Fatalf("generic: %#v", generic)
	}
}
