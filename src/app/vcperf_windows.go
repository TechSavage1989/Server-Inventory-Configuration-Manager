//go:build windows

package main

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"
)

var vcPerfOnce sync.Once

// vcPerfWatchFor returns the application's one vSphere utilization watch
// (rule 93), started the first time the page asks. It is separate from the
// Hyper-V watch so both connections of Discovery (rule 91) can be watched.
func (a *application) vcPerfWatchFor() *hvPerfWatch {
	vcPerfOnce.Do(func() {
		watch := newHVPerfWatch(a.runVCPerf)
		watch.interval = vcPerfInterval
		a.mu.Lock()
		a.vcPerf = watch
		a.mu.Unlock()
		go func() {
			ticker := time.NewTicker(30 * time.Second)
			defer ticker.Stop()
			for range ticker.C {
				watch.StopIfIdle()
			}
		}()
	})
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.vcPerf
}

// runVCPerf reads server with the vCenter or ESXi sign-in Discovery holds
// for it (active or waiting); it never asks for or keeps a password of its
// own.
func (a *application) runVCPerf(ctx context.Context, server string, _ hvPerfAccount, emit func(string)) error {
	options, ok := a.vSphereOptionsFor(server)
	if !ok {
		options = vmConnectOptions{Server: server}
	}
	return vcPerfRun(ctx, options, vcPerfInterval, vcPerfMaxRun, emit)
}

// handleVCPerf serves the live utilization of the vCenter or ESXi host
// open in Discovery: GET ?server= keeps its watch running and returns it.
// Read only, so it is not a critical operation and runs beside every other
// step.
func (a *application) handleVCPerf(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method != http.MethodGet {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "Use GET."})
		return
	}
	server := strings.TrimSpace(request.URL.Query().Get("server"))
	a.mu.Lock()
	conn, open := a.vmware.vsphereConn()
	a.mu.Unlock()
	if !open || server == "" || !strings.EqualFold(conn.server, server) {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Open the vCenter or ESXi host in Discovery first."})
		return
	}
	view := a.vcPerfWatchFor().Poll(conn.server)
	view.Account = conn.account
	writeJSON(response, http.StatusOK, view)
}
