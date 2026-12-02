//go:build windows

package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// roleDetectRuntime is the automatic server role detection (vmroles.go).
// It holds no account: it uses the one held for the SQL Server and DC
// checks, else this computer's Windows account.
type roleDetectRuntime struct {
	// running are the VM IDs being read now; wanted are VMs asked for
	// with Detect roles again.
	running map[string]bool
	wanted  map[string]bool
}

// roleDetectState is what the page sees.
type roleDetectState struct {
	Enabled bool     `json:"enabled"`
	Running []string `json:"running"`
}

func (a *application) roleDetectStateLocked() roleDetectState {
	out := roleDetectState{Enabled: !a.uiSettings.NoRoleDetect, Running: []string{}}
	for id := range a.roleDetect.running {
		out.Running = append(out.Running, id)
	}
	return out
}

func (a *application) roleStorePath(server string) string {
	return filepath.Join(a.vmwareRoot(), safeName(strings.ToLower(server)), "roles.json")
}

var roleStoreMu sync.Mutex

func (a *application) loadRoleStore(server string) map[string]*vmRoleScan {
	saved := map[string]*vmRoleScan{}
	data, err := os.ReadFile(a.roleStorePath(server))
	if err != nil || len(data) > 32<<20 {
		return saved
	}
	_ = json.Unmarshal(stripUTF8BOM(data), &saved)
	return saved
}

// noteRoleScan keeps one scan in roles.json and on the open inventory.
func (a *application) noteRoleScan(server, vmID, name string, scan *vmRoleScan) {
	if scan == nil || server == "" || vmID == "" {
		return
	}
	roleStoreMu.Lock()
	saved := a.loadRoleStore(server)
	saved[vmID] = mergeRoleScan(saved[vmID], scan)
	path := a.roleStorePath(server)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err == nil {
		if data, err := json.MarshalIndent(saved, "", "  "); err == nil {
			if os.WriteFile(path+".tmp", data, 0600) == nil {
				_ = atomicReplaceFile(path+".tmp", path)
			}
		}
	}
	kept := saved[vmID]
	roleStoreMu.Unlock()
	a.mu.Lock()
	if inventory := a.vmware.inventoryFor(server); inventory != nil {
		if applyRoleScans(inventory, map[string]*vmRoleScan{vmID: kept}) > 0 {
			a.vmware.inventorySerial++
		}
	}
	a.mu.Unlock()
	if name != "" {
		a.vmwareLogFor(name, "%s: %s", name, vmRoleScanSummary(scan))
	}
}

// applySavedRoleScans puts this server's saved role scans on a newly read
// or opened inventory.
func (a *application) applySavedRoleScans(inventory *vmInventory) {
	if inventory == nil {
		return
	}
	roleStoreMu.Lock()
	saved := a.loadRoleStore(inventory.Server)
	roleStoreMu.Unlock()
	applyRoleScans(inventory, saved)
}

type roleDetectItem struct {
	server string
	item   preflightItemState
}

// runRoleDetection reads, every minute while the application is open,
// which server roles each running Windows VM of the open Discovery tabs
// runs, two at a time, read only (Test-RolePreflight.ps1's roles check over
// PowerShell remoting). It waits while SQL Server and DC checks run.
func (a *application) runRoleDetection() {
	time.Sleep(30 * time.Second)
	for {
		a.mu.Lock()
		closing := a.closing || a.installing
		enabled := !a.uiSettings.NoRoleDetect
		busy := a.preflight.running
		a.mu.Unlock()
		if closing {
			return
		}
		if (enabled || a.roleDetectWanted()) && !busy {
			a.detectRolesOnce(time.Now())
		}
		a.kicks.Wait(waitKickKey("roles", ""), time.Minute)
	}
}

func (a *application) roleDetectWanted() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.roleDetect.wanted) > 0
}

func (a *application) detectRolesOnce(now time.Time) {
	a.mu.Lock()
	if a.roleDetect.running == nil {
		a.roleDetect.running = map[string]bool{}
	}
	enabled := !a.uiSettings.NoRoleDetect
	items := []roleDetectItem{}
	for _, inventory := range a.vmware.inventories() {
		if inventory == nil {
			continue
		}
		for _, vm := range inventory.VMs {
			if len(items) >= vmRoleAutoMax {
				break
			}
			wanted := a.roleDetect.wanted[vm.ID]
			if a.roleDetect.running[vm.ID] || (!wanted && !(enabled && vmRoleDue(vm, now))) {
				continue
			}
			computer := preflightComputerFor(vm)
			if computer == "" {
				delete(a.roleDetect.wanted, vm.ID)
				continue
			}
			delete(a.roleDetect.wanted, vm.ID)
			a.roleDetect.running[vm.ID] = true
			items = append(items, roleDetectItem{server: inventory.Server, item: preflightItemState{ID: vm.ID, Name: vm.Name, Computer: computer, Via: "winrm"}})
		}
	}
	user, password := a.preflight.user, a.preflight.password
	a.mu.Unlock()
	if len(items) == 0 {
		return
	}
	work := make(chan roleDetectItem)
	var group sync.WaitGroup
	for worker := 0; worker < 2; worker++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for next := range work {
				facts, err := a.runPreflightScript(next.item, []string{preflightCheckRoles}, user, password)
				a.noteRoleScan(next.server, next.item.ID, next.item.Name, vmRoleScanFrom(next.item.Computer, next.item.Via, facts, err, time.Now()))
				a.mu.Lock()
				delete(a.roleDetect.running, next.item.ID)
				a.mu.Unlock()
			}
		}()
	}
	for _, next := range items {
		a.mu.Lock()
		stop := a.closing || a.installing
		a.mu.Unlock()
		if stop {
			a.mu.Lock()
			delete(a.roleDetect.running, next.item.ID)
			a.mu.Unlock()
			continue
		}
		work <- next
	}
	close(work)
	group.Wait()
	password = ""
}

// handleRoleDetect asks for VMs to be read again now (POST {ids}). It
// changes nothing on any server.
func (a *application) handleRoleDetect(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method == http.MethodGet {
		a.mu.Lock()
		state := a.roleDetectStateLocked()
		a.mu.Unlock()
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "roleDetect": state})
		return
	}
	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "GET or POST is required."})
		return
	}
	var body struct {
		IDs []string `json:"ids"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(response, request.Body, 64*1024))
	if err := decoder.Decode(&body); err != nil || decoder.Decode(new(any)) != io.EOF {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "The request could not be read."})
		return
	}
	a.mu.Lock()
	if a.roleDetect.wanted == nil {
		a.roleDetect.wanted = map[string]bool{}
	}
	asked, unknown := 0, 0
	for _, id := range body.IDs {
		if asked+unknown >= vmRoleAutoMax {
			break
		}
		found := false
		for _, inventory := range a.vmware.inventories() {
			if inventory == nil {
				continue
			}
			for _, vm := range inventory.VMs {
				if vm.ID == id {
					found = preflightComputerFor(vm) != ""
				}
			}
		}
		if !found {
			unknown++
			continue
		}
		a.roleDetect.wanted[id] = true
		asked++
	}
	state := a.roleDetectStateLocked()
	a.mu.Unlock()
	if asked == 0 {
		writeUserError(response, http.StatusBadRequest, &userMsg{Say: "Those VMs have no computer name or address to reach.", Do: "Read the server again in Discovery while the VM runs with VMware Tools or Hyper-V integration services."})
		return
	}
	a.kicks.Kick(waitKickKey("roles", ""))
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "asked": asked, "roleDetect": state})
}
