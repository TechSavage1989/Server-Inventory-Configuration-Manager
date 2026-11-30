//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// handleMigrationProfiles serves /api/profiles: GET lists the saved defaults,
// POST {action:"save", profile} or {action:"delete", name} changes them.
func (a *application) handleMigrationProfiles(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if request.Method == http.MethodGet {
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "profiles": loadMigrationProfiles(a.update.settingsDir)})
		return
	}
	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "GET or POST is required."})
		return
	}
	var input struct {
		Action  string           `json:"action"`
		Name    string           `json:"name"`
		Profile migrationProfile `json:"profile"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(response, request.Body, 128*1024))
	if err := decoder.Decode(&input); err != nil || decoder.Decode(new(any)) != io.EOF {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "The defaults could not be read."})
		return
	}
	list := loadMigrationProfiles(a.update.settingsDir)
	switch input.Action {
	case "save":
		next, err := putMigrationProfile(list, input.Profile)
		if err != nil {
			writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		list = next
	case "export":
		// A template is one saved profile in a file of its own, to use the
		// same settings on another computer (plan_csv.go).
		var chosen *migrationProfile
		for i := range list {
			if strings.EqualFold(list[i].Name, strings.TrimSpace(input.Name)) {
				chosen = &list[i]
			}
		}
		if chosen == nil {
			writeJSON(response, http.StatusNotFound, map[string]any{"ok": false, "error": "Those defaults no longer exist."})
			return
		}
		data, err := encodeMigrationTemplate(*chosen)
		if err != nil {
			writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		path, ok, err := a.profileFileDialog(true, chosen.Name)
		if err != nil || !ok {
			writeJSON(response, http.StatusOK, map[string]any{"ok": err == nil, "cancelled": err == nil, "error": errText(err), "profiles": list})
			return
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "The template could not be saved: " + err.Error()})
			return
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "path": path, "profiles": list})
		return
	case "import":
		path, ok, err := a.profileFileDialog(false, "")
		if err != nil || !ok {
			writeJSON(response, http.StatusOK, map[string]any{"ok": err == nil, "cancelled": err == nil, "error": errText(err), "profiles": list})
			return
		}
		file, err := os.Open(path)
		if err != nil {
			writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "The template could not be opened: " + err.Error()})
			return
		}
		data, err := io.ReadAll(io.LimitReader(file, migrationTemplateN+1))
		file.Close()
		if err != nil {
			writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "The template could not be read: " + err.Error()})
			return
		}
		profile, err := decodeMigrationTemplate(data)
		if err != nil {
			writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		profile.Name = migrationTemplateName(list, profile.Name)
		next, err := putMigrationProfile(list, profile)
		if err != nil {
			writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		if err := saveMigrationProfiles(a.update.settingsDir, next); err != nil {
			writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "The defaults could not be saved. Check access to the application settings folder."})
			return
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "imported": profile.Name, "path": filepath.Base(path), "profiles": next})
		return
	case "delete":
		next, found := deleteMigrationProfile(list, input.Name)
		if !found {
			writeJSON(response, http.StatusNotFound, map[string]any{"ok": false, "error": "Those defaults no longer exist."})
			return
		}
		list = next
	default:
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Unknown action."})
		return
	}
	if err := saveMigrationProfiles(a.update.settingsDir, list); err != nil {
		writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "The defaults could not be saved. Check access to the application settings folder."})
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "profiles": list})
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// profileFileDialog asks where to save a template or which one to open,
// with Windows' own boxes. It runs without the application lock held,
// as a folder dialog does, and blocks closing and update install meanwhile.
func (a *application) profileFileDialog(save bool, name string) (string, bool, error) {
	a.mu.Unlock()
	defer a.mu.Lock()
	if !a.beginCriticalOperation() {
		return "", false, errors.New("An update is being installed.")
	}
	defer a.endCriticalOperation()
	home, _ := os.UserHomeDir()
	filter := "Migration templates (*.json)\x00*.json\x00All files (*.*)\x00*.*\x00\x00"
	if save {
		return chooseSaveFile("Save the defaults as a template", filter, filepath.Join(home, "Documents"), vmLogFileName(name)+".simm-template.json", "json")
	}
	return chooseFile("Open a migration template", filter, filepath.Join(home, "Documents"))
}
