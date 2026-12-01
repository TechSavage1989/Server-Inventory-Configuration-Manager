package main

import (
	"path/filepath"
	"strings"
)

// Finding the old VM behind a fix-up (2026-12-01, owner on 3.4.12: Fix up
// MATCHC-DC01 without an account said "That VM is not in an inventory open
// now", with nothing about what that meant or what to do). The fix-up needs
// the old VM's adapters and recorded IP settings, which come from the
// vCenter or Hyper-V read the migration plan was made from. When no tab in
// Discovery holds that VM, the plan names the server and the read saved on
// this computer still has it.

// mbFixSource is a migration plan VM a fix-up may be for.
type mbFixSource struct {
	Plan     string
	Server   string
	VMID     string
	HyperVID string
	// Host is the Hyper-V node a remote plan runs on ("" for this
	// computer).
	Host string
}

// FixSources lists the plan VMs named name (any plan), newest cutover
// first.
func (r *mbRunner) FixSources(name string) []mbFixSource {
	name = strings.TrimSpace(name)
	if r == nil || name == "" {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	list := []mbFixSource{}
	for _, plan := range r.plans {
		for _, vm := range plan.VMs {
			if !strings.EqualFold(vm.Name, name) {
				continue
			}
			host := strings.TrimSpace(plan.Settings.RemoteHost)
			if node := strings.TrimSpace(plan.Settings.Node); node != "" && host != "" {
				host = node
			}
			source := mbFixSource{Plan: plan.Name, Server: plan.Server, VMID: vm.ID, HyperVID: vm.HyperVID, Host: host}
			if !vm.CutOver.IsZero() {
				list = append([]mbFixSource{source}, list...)
			} else {
				list = append(list, source)
			}
		}
	}
	return list
}

// guestFixSavedFolders lists the discovery folders on this computer that
// may hold server's saved read: the folders Discovery last had open for it,
// then the usual VMware_<safe> and HyperV_<safe> under the output folder
// (safe is the server's name as a folder name).
func guestFixSavedFolders(last discoveryLastFile, outputRoot, server, safe string) []string {
	server = strings.TrimSpace(server)
	if server == "" {
		return nil
	}
	seen := map[string]bool{}
	folders := []string{}
	add := func(folder string) {
		folder = strings.TrimSpace(folder)
		if folder == "" {
			return
		}
		key := strings.ToLower(filepath.Clean(folder))
		if seen[key] {
			return
		}
		seen[key] = true
		folders = append(folders, filepath.Clean(folder))
	}
	if strings.EqualFold(last.Server, server) {
		add(last.Folder)
	}
	for _, c := range last.Open {
		if strings.EqualFold(c.Server, server) {
			add(c.Folder)
		}
	}
	if last.Also != nil && strings.EqualFold(last.Also.Server, server) {
		add(last.Also.Folder)
	}
	if strings.TrimSpace(outputRoot) != "" {
		add(filepath.Join(outputRoot, "VMware_"+safe))
		add(filepath.Join(outputRoot, "HyperV_"+safe))
	}
	return folders
}

// guestFixPickVM finds the plan's VM in a read: by its ID first (a VM can
// be renamed MIGRATED after the cutover), then by name.
func guestFixPickVM(inventory *vmInventory, id, name string) *vmMachine {
	if inventory == nil {
		return nil
	}
	if id != "" {
		for index := range inventory.VMs {
			if strings.EqualFold(inventory.VMs[index].ID, id) {
				vm := inventory.VMs[index]
				vm.Name = name
				return &vm
			}
		}
	}
	for index := range inventory.VMs {
		if strings.EqualFold(inventory.VMs[index].Name, strings.TrimSpace(name)) {
			vm := inventory.VMs[index]
			return &vm
		}
	}
	return nil
}

// guestFixNotFound is the message when no read on this computer has the
// VM: the server it came from is named, and the button opens Discovery.
func guestFixNotFound(name string, sources []mbFixSource) *userMsg {
	server := ""
	if len(sources) > 0 {
		server = sources[0].Server
	}
	if server == "" {
		return &userMsg{
			Say: "This computer has no record of " + name + "'s old VM, so its network adapters and IP settings are not known",
			Do:  "Open the vCenter or Hyper-V host it came from in Discovery, then try again",
			Fix: &userFix{Label: "Open Discovery", Action: "tool", Tool: "environment"},
		}
	}
	return &userMsg{
		Say: "This computer has no saved read of " + server + " with " + name + " in it, so the old VM's network adapters and IP settings are not known",
		Do:  "Read " + server + " in Discovery, then try again",
		Fix: &userFix{Label: "Open " + server + " in Discovery", Action: "tool", Tool: "environment", Host: server},
	}
}
