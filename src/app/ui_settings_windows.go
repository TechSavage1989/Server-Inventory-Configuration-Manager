//go:build windows

package main

import (
	"encoding/json"
	"io"
	"net/http"
)

// handleUISettings saves interface settings (how changing actions are
// confirmed). The current values are part of every state response.
func (a *application) handleUISettings(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST is required."})
		return
	}
	a.mu.Lock()
	settings := a.uiSettings // a request that names only one setting keeps the others
	a.mu.Unlock()
	decoder := json.NewDecoder(http.MaxBytesReader(response, request.Body, 16*1024))
	if err := decoder.Decode(&settings); err != nil || decoder.Decode(new(any)) != io.EOF {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "The settings could not be read."})
		return
	}
	if err := validateUISettings(&settings); err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := saveUISettings(a.update.settingsDir, settings); err != nil {
		writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "The settings could not be saved. Check access to the application settings folder."})
		return
	}
	a.uiSettings = settings
	setUITimeFormat(settings.TimeFormat)
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "ui": settings})
}

// handleUIPlace returns (GET) or replaces (POST) the remembered places of the
// interface: the last tab, tool, inventory position and scroll of each screen.
func (a *application) handleUIPlace(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method == http.MethodGet {
		a.mu.Lock()
		place := loadUIPlace(a.update.settingsDir)
		a.mu.Unlock()
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "place": place})
		return
	}
	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "GET or POST is required."})
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(response, request.Body, uiPlaceLimit+1))
	if err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "The remembered places are too large."})
		return
	}
	a.mu.Lock()
	err = saveUIPlace(a.update.settingsDir, data)
	a.mu.Unlock()
	if err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true})
}
