//go:build windows

package main

import (
	"net/http"
	"path/filepath"
	"strings"
	"sync"
)

var hostArchiveInit sync.Mutex

// hostArchiveStore is the application's host archive under LocalAppData
// "Host-Archive" (host_archive.go).
func (a *application) hostArchiveStore() *hostArchive {
	hostArchiveInit.Lock()
	defer hostArchiveInit.Unlock()
	if a.hostArchive == nil {
		a.hostArchive = newHostArchive(filepath.Join(a.update.appDataRoot, "Host-Archive"))
	}
	return a.hostArchive
}

// archiveInventory keeps the hosts and clusters an inventory lists. It runs
// in the background so a read is never held up; a failure is only logged.
func (a *application) archiveInventory(inventory *vmInventory) {
	if inventory == nil {
		return
	}
	copied := *inventory
	go func() {
		if _, err := a.hostArchiveStore().Ingest(&copied); err != nil {
			a.vmwareLog("The hosts of %s could not all be kept in the host archive: %s", copied.Server, err.Error())
		}
	}()
}

// fillHostArchive keeps what every discovery folder already on this
// computer holds (each inventory and its History), once per start, so hosts
// removed before the archive existed are in it too.
func (a *application) fillHostArchive() {
	folders := hostArchiveScanFolders(a.vmwareOutputRoot())
	last := a.discoveryLastStore().Last()
	if last.Folder != "" {
		folders = append(folders, last.Folder)
	}
	for _, open := range last.Open {
		if open.Folder != "" {
			folders = append(folders, open.Folder)
		}
	}
	a.mu.Lock()
	folders = append(folders, a.vmware.outputFolders()...)
	a.mu.Unlock()
	if n := a.hostArchiveStore().IngestFolders(folders); n > 0 {
		a.vmwareLog("The host archive kept %d host and cluster records from earlier discovery reads.", n)
	}
}

// handleHostArchive lists the archive (GET), shows one record (GET ?key=),
// fills it again from the discovery folders (POST action scan) or deletes
// one record (POST action delete, confirmed with the record's name). It
// only reads and writes files under LocalAppData.
func (a *application) handleHostArchive(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	store := a.hostArchiveStore()
	if request.Method == http.MethodGet {
		if key := strings.TrimSpace(request.URL.Query().Get("key")); key != "" {
			records, err := store.Get([]string{key})
			if err != nil {
				writeJSON(response, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(response, http.StatusOK, map[string]any{"ok": true, "record": records[0]})
			return
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "records": store.List(), "serial": store.Serial()})
		return
	}
	var input struct {
		Action  string `json:"action"`
		Key     string `json:"key"`
		Confirm string `json:"confirm"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	switch input.Action {
	case "scan":
		a.fillHostArchive()
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "records": store.List(), "serial": store.Serial()})
	case "delete":
		records, err := store.Get([]string{input.Key})
		if err != nil {
			writeJSON(response, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		if !strings.EqualFold(strings.TrimSpace(input.Confirm), records[0].Name) {
			writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Confirm deleting the record of " + records[0].Name + " first."})
			return
		}
		if err := store.Delete(input.Key); err != nil {
			writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		a.vmwareLog("The host archive record of %s (%s) was deleted; it was moved to Host-Archive\\Deleted.", records[0].Name, records[0].Server)
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "records": store.List(), "serial": store.Serial()})
	default:
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Unknown action."})
	}
}
