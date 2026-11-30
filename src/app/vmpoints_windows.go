//go:build windows

package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

func init() { vmPointsFree = vmFreeSpace }

// pointOptionsFor is the recovery point setting for a plan's rounds (its
// own when set) or, with nil, for everything else this computer copies.
func (a *application) pointOptionsFor(own *vmPointPolicy, log func(string)) *vmPointOptions {
	a.mu.Lock()
	computer := a.pointPolicy
	a.mu.Unlock()
	return &vmPointOptions{Policy: vmPointPolicyFor(own, computer), Log: log}
}

func (a *application) handleRecoveryPoints(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	switch request.Method {
	case http.MethodGet:
		a.mu.Lock()
		policy := a.pointPolicy
		a.mu.Unlock()
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "recoveryPoints": policy, "defaults": vmDefaultPointPolicy()})
		return
	case http.MethodPost:
	default:
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "GET or POST is required."})
		return
	}
	policy := vmDefaultPointPolicy()
	decoder := json.NewDecoder(http.MaxBytesReader(response, request.Body, 8*1024))
	if err := decoder.Decode(&policy); err != nil || decoder.Decode(new(any)) != io.EOF {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "The settings could not be read."})
		return
	}
	if err := policy.Validate(); err != nil {
		message := err.Error()
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": strings.ToUpper(message[:1]) + message[1:] + "."})
		return
	}
	if err := saveVMPointPolicy(a.update.settingsDir, policy); err != nil {
		writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "The settings could not be saved. Check access to the application settings folder."})
		return
	}
	a.mu.Lock()
	a.pointPolicy = policy
	receiver := a.vmReceive.receiver
	a.mu.Unlock()
	if receiver != nil {
		receiver.SetPoints(&vmPointOptions{Policy: policy, Log: func(text string) { a.vmwareLog("%s", text); vmAppendLogLine(a.vmReceiverLogPath(), text) }})
	}
	a.vmwareLog("Recovery point settings saved: keep %d earlier points, at most %d hours, keep %d%% and %d GB free, at most %d%% of each disk.", policy.Keep, policy.MaxHours, policy.MinFreePercent, policy.MinFreeGB, policy.MaxPercent)
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "recoveryPoints": policy})
}
