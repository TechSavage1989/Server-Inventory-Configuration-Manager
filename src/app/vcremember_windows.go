//go:build windows

package main

import (
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var vcRememberInit sync.Mutex

// vcRememberStore is this application's remembered vCenter sign-ins.
func (a *application) vcRememberStore() *vcRemember {
	vcRememberInit.Lock()
	defer vcRememberInit.Unlock()
	if a.vcRemember == nil {
		a.vcRemember = newVCRemember(filepath.Join(a.update.settingsDir, "vcenter-signins.json"), replSeal, replUnseal)
	}
	return a.vcRemember
}

// handleVCRemember shows, turns on or off, and forgets remembered sign-ins.
// It never returns a password.
func (a *application) handleVCRemember(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	store := a.vcRememberStore()
	switch request.Method {
	case http.MethodGet:
	case http.MethodPost:
		var input struct {
			Enabled *bool  `json:"enabled"`
			Forget  string `json:"forget"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(response, request.Body, 16*1024))
		if err := decoder.Decode(&input); err != nil || decoder.Decode(new(any)) != io.EOF {
			writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "The request was invalid."})
			return
		}
		var err error
		switch {
		case input.Enabled != nil:
			err = store.SetEnabled(*input.Enabled)
		case strings.TrimSpace(input.Forget) != "":
			err = store.Forget(input.Forget, "")
		default:
			writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Nothing to change."})
			return
		}
		if err != nil {
			writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "The remembered sign-ins could not be saved. Check access to the application settings folder."})
			return
		}
	default:
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "GET or POST is required."})
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "remember": store.View()})
}

// vcAutoSignInEvery is how often a plan waiting for a remembered sign-in is
// signed in again when the last try could not reach the server.
const vcAutoSignInEvery = 5 * time.Minute

// runVCAutoSignIn signs migration plans in again with a remembered sign-in
// after the application starts, and retries while the server cannot be
// reached. It never replaces a session or an inventory the operator opened.
func (a *application) runVCAutoSignIn() {
	tried := map[string]time.Time{}
	a.loadRememberedGuest()
	a.reopenLastDiscovery()
	go a.fillHostArchive()
	go a.runRoleDetection()
	time.Sleep(5 * time.Second)
	for {
		a.mu.Lock()
		closing := a.closing || a.installing
		a.mu.Unlock()
		if closing {
			return
		}
		a.tryVCAutoSignIn(tried, time.Now())
		a.connectWaitingPlanHosts()
		a.kicks.Wait(waitKickKey("signin", ""), 20*time.Second)
	}
}

func (a *application) tryVCAutoSignIn(tried map[string]time.Time, now time.Time) {
	store := a.vcRememberStore()
	if !store.Enabled() {
		return
	}
	a.mu.Lock()
	runner := a.plans.runner
	// Every server signs in in its own tab (rule 102): a server whose
	// sign-in is held is skipped, and a sign-in for a server not shown
	// reads into a waiting tab, leaving the page as it is.
	busy := a.vmware.action != ""
	held := map[string]bool{}
	for _, c := range a.vmware.all() {
		if c.kind() == vmConnKindVSphere && c.password != "" {
			held[strings.ToLower(vmConnServer(c))] = true
		}
	}
	openTabs := []string{}
	for _, c := range a.vmware.connections() {
		if c.Kind == vmConnKindVSphere && !c.SignedIn {
			openTabs = append(openTabs, c.Server)
		}
	}
	a.mu.Unlock()
	if runner == nil || busy {
		return
	}
	// Plans that wait come first; then the server Discovery read last and
	// every other vCenter or ESXi tab open, once each per start, so their
	// tools work without typing the password again.
	lastServer, _ := a.discoveryLastServer()
	_, lastTried := tried["last:"+strings.ToLower(lastServer)]
	waiting := runner.WaitingServers()
	candidates := discoveryAutoServers(waiting, lastServer, lastTried)
	for _, server := range openTabs {
		if _, done := tried["last:"+strings.ToLower(server)]; !done {
			candidates = append(candidates, server)
		}
	}
	for _, server := range candidates {
		if held[strings.ToLower(server)] {
			continue
		}
		if !store.Has(server) || now.Sub(tried[strings.ToLower(server)]) < vcAutoSignInEvery {
			continue
		}
		user, password, thumbprint, ok := store.Get(server)
		if !ok {
			store.Forget(server, "The remembered sign-in for "+server+" could not be read on this computer, so it was forgotten. Sign in again.")
			continue
		}
		endpoint, err := vmServerURL(server)
		if err != nil {
			continue
		}
		tried[strings.ToLower(server)] = now
		thumbprint = discoveryThumbprint("", "", a.discoveryLastStore().Trusted(server), thumbprint)
		if status, _ := a.startVMwareConnect(endpoint, user, password, thumbprint, true); status == 0 {
			tried["last:"+strings.ToLower(server)] = now
		}
		return
	}
}

// vcRememberHint adds what a remembered sign-in is doing to a plan's
// sign-in reason.
func (a *application) vcRememberHint(server string) string {
	store := a.vcRememberStore()
	if notice := store.Notice(server); notice != "" {
		return " " + notice
	}
	if store.Has(server) {
		return " The remembered sign-in is used as soon as " + server + " answers."
	}
	return ""
}

// discoveryLastServer is the vCenter or ESXi host Discovery fills in and
// signs in to again: the one read last, or, for an installation that was
// updated from a version without that record, the only remembered one.
func (a *application) discoveryLastServer() (server, user string) {
	if last := a.discoveryLastStore().Last(); last.Server != "" {
		if last.HyperV {
			if last.Also != nil && !last.Also.HyperV {
				return last.Also.Server, last.Also.User
			}
			return "", ""
		}
		return last.Server, last.User
	}
	only := []vcRememberListItem{}
	for _, entry := range a.vcRememberStore().View().Entries {
		if entry.Kind == "" {
			only = append(only, entry)
		}
	}
	if len(only) == 1 {
		return only[0].Server, only[0].User
	}
	return "", ""
}
