//go:build windows

package main

// HTTP handlers of the switch and array connectors (rule 96). The manager
// itself (netconn.go) is untagged and tested on Linux; this file only wires
// it to Windows Credential Manager, the settings folder, Build Hyper-V
// hosts' plan and the check engine.

import (
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
)

var connOnce sync.Once

// connectors returns the application's connector manager, made once.
func (a *application) connectors() *connManager {
	connOnce.Do(func() {
		m := newConnManager(filepath.Join(a.update.settingsDir, "connectors.json"), winCredStore{})
		m.joinFor = a.sanJoinFor
		m.register()
		a.netconn = m
	})
	return a.netconn
}

// sanJoinFor builds the SAN join request for a node of the open Build
// Hyper-V hosts plan, named by its label as check 11 shows it.
func (a *application) sanJoinFor(label string) (sanJoinRequest, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.hvBuild.plan == nil {
		return sanJoinRequest{}, errors.New("Open the plan in Build Hyper-V hosts first.")
	}
	plan := hvBuildActive(*a.hvBuild.plan)
	reference := []string{}
	if plan.Existing != nil && plan.Existing.Initiator != "" {
		reference = append(reference, plan.Existing.Initiator)
	}
	for index, node := range plan.Nodes {
		if !strings.EqualFold(hvBuildNodeLabel(node, index), label) && !strings.EqualFold(node.Name, label) {
			continue
		}
		req := sanJoinRequest{Reference: reference, Node: node.Name}
		if node.Computer != "" {
			req.Node = node.Computer
		}
		initiator := node.Initiator
		if a.hvBuild.facts != nil {
			for _, key := range []string{node.Name, node.Computer} {
				if read, ok := a.hvBuild.facts.Nodes[key]; ok && read.Facts != nil && read.Facts.Initiator != "" {
					initiator = read.Facts.Initiator
				}
			}
		}
		if initiator == "" {
			return sanJoinRequest{}, errors.New("The node's iSCSI initiator name is not known yet. Read nodes first, or start its iSCSI service.")
		}
		req.Initiators = []string{initiator}
		if len(reference) == 0 {
			return sanJoinRequest{}, errors.New("No existing node's initiator name is known. Read the existing cluster first.")
		}
		return req, nil
	}
	return sanJoinRequest{}, errors.New("That node is not in the open plan.")
}

// handleNetconn serves /api/netconn/* and /api/san/*.
func (a *application) handleNetconn(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	var req connRequest
	if request.Method == http.MethodPost {
		request.Body = http.MaxBytesReader(response, request.Body, 64<<10)
		if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
			writeJSON(response, http.StatusBadRequest, connAnswer{Error: "The request could not be read."})
			return
		}
	} else if !strings.HasSuffix(request.URL.Path, "/state") {
		writeJSON(response, http.StatusMethodNotAllowed, connAnswer{Error: "Use POST."})
		return
	}
	path := request.URL.Path
	// Applying join steps changes the array: closing and update install
	// wait for it.
	if path == "/api/san/apply" && req.Hash != "" {
		if !a.beginCriticalOperation() {
			writeJSON(response, http.StatusConflict, connAnswer{Error: "An update is being installed."})
			return
		}
		defer a.endCriticalOperation()
	}
	answer := a.connectors().serve(request.Context(), path, req)
	status := http.StatusOK
	if !answer.OK {
		// The page reads the trust fingerprint or thumbprint from the body.
		status = http.StatusBadRequest
	}
	writeJSON(response, status, answer)
}
