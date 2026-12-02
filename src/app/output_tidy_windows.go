//go:build windows

package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/sys/windows"
)

// One output folder (2026-12-02). The default is a folder of its own in
// Documents, never the Desktop itself; an installation that still has the
// Desktop saved as its output folder (the old default) is moved to the new
// default at start, and the earlier output on the Desktop, or in any folder
// the operator moved away from, can be moved in with one click
// (/api/output-root/tidy).

// outputTidyOldFile keeps the folders the operator moved away from, so their
// earlier output can still be moved in after a restart. A separate file, so
// rollback versions never rewrite settings.json.
const outputTidyOldFile = "output-earlier.json"

var outputTidyMu sync.Mutex

func knownFolder(id *windows.KNOWNFOLDERID) string {
	path, err := windows.KnownFolderPath(id, 0)
	if err != nil {
		return ""
	}
	return path
}

// desktopFolder is this Windows account's Desktop (OneDrive-redirected
// included), or "".
func desktopFolder() string {
	if path := knownFolder(windows.FOLDERID_Desktop); path != "" {
		return path
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, "Desktop")
	}
	return ""
}

// outputRootIsDesktop says whether root is the Desktop itself (the default
// before 3.5.2), not a folder in it the operator chose.
func outputRootIsDesktop(root string) bool {
	if outputTidySame(root, desktopFolder()) {
		return true
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return outputTidySame(root, filepath.Join(home, "Desktop"))
	}
	return false
}

func (a *application) outputTidyOldPath() string {
	return filepath.Join(filepath.Dir(a.update.settingsPath), outputTidyOldFile)
}

// outputTidySources are the folders earlier output may be in: the Desktop
// and every folder the operator moved the output folder away from.
func (a *application) outputTidySources(root string) []string {
	list := []string{}
	add := func(p string) {
		if strings.TrimSpace(p) == "" || outputTidySame(p, root) {
			return
		}
		for _, have := range list {
			if outputTidySame(have, p) {
				return
			}
		}
		list = append(list, p)
	}
	add(desktopFolder())
	outputTidyMu.Lock()
	defer outputTidyMu.Unlock()
	if raw, err := os.ReadFile(a.outputTidyOldPath()); err == nil && len(raw) < 64*1024 {
		var saved struct {
			Folders []string `json:"folders"`
		}
		if json.Unmarshal(raw, &saved) == nil {
			for _, f := range saved.Folders {
				add(f)
			}
		}
	}
	return list
}

// noteOutputMovedFrom remembers old so its earlier output is offered.
func (a *application) noteOutputMovedFrom(old string) {
	if strings.TrimSpace(old) == "" || outputRootIsDesktop(old) {
		return
	}
	outputTidyMu.Lock()
	defer outputTidyMu.Unlock()
	var saved struct {
		Schema  int      `json:"schema"`
		Folders []string `json:"folders"`
	}
	if raw, err := os.ReadFile(a.outputTidyOldPath()); err == nil && len(raw) < 64*1024 {
		_ = json.Unmarshal(raw, &saved)
	}
	folders := []string{old}
	for _, f := range saved.Folders {
		if !outputTidySame(f, old) && len(folders) < 8 {
			folders = append(folders, f)
		}
	}
	saved.Schema, saved.Folders = 1, folders
	raw, err := json.MarshalIndent(saved, "", "  ")
	if err != nil {
		return
	}
	path := a.outputTidyOldPath()
	if os.WriteFile(path+".tmp", raw, 0o644) == nil {
		_ = atomicReplaceFile(path+".tmp", path)
	}
}

// moveOutputOffDesktop changes an output folder that is the Desktop itself
// to the default folder and saves it where both settings files keep it.
// Called once at start, before anything is written.
func (a *application) moveOutputOffDesktop() {
	a.mu.Lock()
	current := a.defaultOutputRoot
	if !outputRootIsDesktop(current) {
		a.mu.Unlock()
		return
	}
	root := defaultOutputRoot()
	if outputRootIsDesktop(root) || os.MkdirAll(root, 0o755) != nil {
		a.mu.Unlock()
		return
	}
	a.defaultOutputRoot = root
	if a.collectionPreferences != nil {
		options := a.collectionPreferences.Options
		options.OutputRoot = root
		_ = a.saveCollectionPreferences(options)
	}
	a.mu.Unlock()
	a.saveApplicationSettings(root)
}

// outputTidyFolders lists what earlier output each old folder holds.
type outputTidyFolder struct {
	Folder string           `json:"folder"`
	Items  []outputTidyItem `json:"items"`
	Error  string           `json:"error,omitempty"`
}

func (a *application) outputTidyScan() (string, []outputTidyFolder) {
	root := a.vmwareOutputRoot()
	out := []outputTidyFolder{}
	for _, from := range a.outputTidySources(root) {
		items, err := outputTidyList(from, root)
		if err != nil {
			if !os.IsNotExist(err) {
				out = append(out, outputTidyFolder{Folder: from, Items: []outputTidyItem{}, Error: "That folder could not be read: " + err.Error()})
			}
			continue
		}
		if len(items) > 0 {
			out = append(out, outputTidyFolder{Folder: from, Items: items})
		}
	}
	return root, out
}

// outputTidyBusyLocked says why earlier output cannot move now, or "".
// Caller holds a.mu.
func (a *application) outputTidyBusyLocked(names []string) string {
	switch {
	case a.state.Running:
		return "A collection is running. Move the earlier output when it finishes."
	case a.vmware.action != "":
		return "A step is running (" + vmActionName(a.vmware.action) + "). Move the earlier output when it finishes."
	case a.restoreBusyLocked(), a.migrateBusyLocked(), a.convertBusyLocked():
		return "A restore, file share move or disk conversion is running. Move the earlier output when it finishes."
	}
	if a.plans.copying != nil {
		for _, name := range names {
			if strings.EqualFold(name, "VMware-Copies") {
				return "A migration plan is copying, and VMware-Copies may hold its copies. Move the other items now and that one when the copies finish."
			}
		}
	}
	return ""
}

// handleOutputTidy lists (GET) or moves (POST {from, names}) earlier output.
func (a *application) handleOutputTidy(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method == http.MethodGet {
		root, folders := a.outputTidyScan()
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "outputRoot": root, "folders": folders})
		return
	}
	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "Use GET or POST."})
		return
	}
	var input struct {
		From  string   `json:"from"`
		Names []string `json:"names"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	root, folders := a.outputTidyScan()
	allowed := false
	for _, f := range folders {
		if outputTidySame(f.Folder, input.From) {
			allowed, input.From = true, f.Folder
		}
	}
	if !allowed || len(input.Names) == 0 || len(input.Names) > 500 {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Nothing to move from that folder. Press Check again to list it again."})
		return
	}
	a.mu.Lock()
	if why := a.outputTidyBusyLocked(input.Names); why != "" {
		a.mu.Unlock()
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": why})
		return
	}
	// Hold the VMware steps while files move, so nothing is written into a
	// folder being moved.
	a.vmware.action = "tidy"
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		if a.vmware.action == "tidy" {
			a.vmware.action = ""
		}
		a.mu.Unlock()
	}()
	result, err := outputTidyMove(input.From, root, input.Names, func(oldPath, newPath string) {
		a.mu.Lock()
		a.vmware.remapFolders(oldPath, newPath)
		a.hvBuild.folder = outputTidyRemap(a.hvBuild.folder, oldPath, newPath)
		a.mu.Unlock()
		_ = a.discoveryLastStore().Remap(oldPath, newPath)
	})
	if err != nil {
		writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "The earlier output could not be moved: " + err.Error()})
		return
	}
	a.vmwareLog("Moved %d item(s) of earlier output from %s into %s.", len(result.Moved), input.From, root)
	_, folders = a.outputTidyScan()
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "outputRoot": root, "result": result, "folders": folders})
}

// documentsFolder is this Windows account's Documents folder, or "".
func documentsFolder() string { return knownFolder(windows.FOLDERID_Documents) }
