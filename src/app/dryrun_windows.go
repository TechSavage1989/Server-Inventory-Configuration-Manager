//go:build windows

package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// handleDryRun serves /api/plans/dryrun: New migration's estimate before a
// plan starts (dryrun.go). It reads only what this application already
// holds and the copy folder's free space; it copies and changes nothing.
func (a *application) handleDryRun(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	var input drInput
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	runner, _ := a.mbRunner()
	a.mu.Lock()
	inventory := a.vmware.inventoryFor(input.Server)
	if inventory == nil {
		inventory = a.vmware.inventory
	}
	folder := strings.TrimSpace(input.CopyRoot)
	remote := strings.TrimSpace(input.RemoteHost) != ""
	if folder == "" && !remote {
		folder = a.vmwareCopyRootLocked()
	}
	a.mu.Unlock()
	free := int64(-1)
	where := folder
	if remote && folder != "" {
		node := vmNonEmpty(strings.TrimSpace(input.Node), strings.TrimSpace(input.RemoteHost))
		if share, err := hvRemoteAdminPath(node, folder); err == nil {
			where = share
		} else {
			where = ""
		}
	}
	for probe := where; probe != ""; {
		if _, err := os.Stat(probe); err == nil {
			if available, _, ok := vmFreeSpace(probe); ok {
				free = int64(available)
			}
			break
		}
		parent := filepath.Dir(probe)
		if parent == probe {
			break
		}
		probe = parent
	}
	pg := a.prodGuard.Settings()
	history := drHistory{change: map[string]int64{}}
	if runner != nil {
		history = runner.dryHistory()
	}
	input.CopyRoot = folder
	result, err := drEstimate(input, inventory, history, free, pg.Bandwidth, pg)
	if err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": strings.ToUpper(err.Error()[:1]) + err.Error()[1:] + "."})
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "dryRun": result})
}
