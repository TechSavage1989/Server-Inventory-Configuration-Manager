//go:build windows

package main

// /api/support/bundle: Help > Export support bundle (support_bundle.go).
// POST starts writing the bundle in the background; GET returns its
// progress. It only reads, so it is not a critical operation.

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

type supportRuntime struct {
	running   bool
	progress  supportProgress
	path      string
	err       string
	files     int
	startedAt time.Time
	endedAt   time.Time
}

func (a *application) supportView() map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.support
	view := map[string]any{"ok": true, "running": s.running, "step": s.progress.Step, "done": s.progress.Done, "total": s.progress.Total, "path": s.path, "error": s.err, "files": s.files}
	if !s.startedAt.IsZero() {
		view["startedAt"] = s.startedAt
	}
	if !s.endedAt.IsZero() {
		view["endedAt"] = s.endedAt
	}
	return view
}

func (a *application) handleSupportBundle(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method == http.MethodGet {
		writeJSON(response, http.StatusOK, a.supportView())
		return
	}
	var input struct{}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	folder := filepath.Join(a.vmwareOutputRoot(), "Support")
	a.mu.Lock()
	if a.support.running {
		a.mu.Unlock()
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": errSupportRunning.Error()})
		return
	}
	now := time.Now()
	a.support = supportRuntime{running: true, startedAt: now, progress: supportProgress{Step: "Starting"}}
	a.mu.Unlock()
	go a.runSupportBundle(folder, now)
	writeJSON(response, http.StatusOK, a.supportView())
}

func (a *application) runSupportBundle(folder string, now time.Time) {
	progress := func(p supportProgress) {
		a.mu.Lock()
		a.support.progress = p
		a.mu.Unlock()
	}
	finish := func(path string, files int, err error) {
		a.mu.Lock()
		a.support.running, a.support.endedAt, a.support.files = false, time.Now(), files
		if err != nil {
			a.support.err, a.support.path = err.Error(), ""
		} else {
			a.support.path = path
		}
		a.mu.Unlock()
	}
	defer func() {
		if r := recover(); r != nil {
			finish("", 0, errSupportFailed)
		}
	}()
	progress(supportProgress{Step: "Reading the application's state"})
	computer, _ := os.Hostname()
	about := map[string]any{
		"application": displayName, "appVersion": appVersion, "collectorVersion": collectorVersion,
		"computer": computer, "os": runtime.GOOS, "arch": runtime.GOARCH, "processors": runtime.NumCPU(),
		"written": now.Format(time.RFC3339), "administrator": a.admin,
	}
	extra := []supportEntry{}
	if raw, err := json.MarshalIndent(about, "", "  "); err == nil {
		extra = append(extra, supportEntry{Name: "about.json", Data: raw})
	}
	if raw, err := json.Marshal(a.snapshot(0)); err == nil {
		extra = append(extra, supportEntry{Name: "state.json", Data: raw})
	}
	rows, summary, _, _ := a.asRows()
	if raw, err := json.Marshal(map[string]any{"rows": rows, "summary": summary}); err == nil {
		extra = append(extra, supportEntry{Name: "servers.json", Data: raw})
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		finish("", 0, err)
		return
	}
	target := filepath.Join(folder, supportFileName(computer, now))
	files, err := supportBuild(target, a.update.appDataRoot, extra, now, progress)
	finish(target, files, err)
}
