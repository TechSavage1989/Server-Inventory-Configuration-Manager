//go:build windows

package main

// Alerts (rule 106): the Windows side. /api/alerts serves the settings
// (without secrets), the event list, the plans a rule can name and what was
// sent; save replaces the settings (secrets sealed with DPAPI for the current
// Windows user), test sends one test message to a saved channel, oauth signs
// in with Microsoft or Google. The watcher reads the All jobs and servers
// rows every 30 seconds while alerts are on and sends what changed. Nothing
// here is a critical operation.

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const alWatchEvery = 30 * time.Second

var alRT struct {
	once    sync.Once
	manager *alManager
	sender  *alNetSender
}

func (a *application) alertManager() *alManager {
	alRT.once.Do(func() {
		alVersion = appVersion
		computer, _ := os.Hostname()
		alRT.sender = newAlNetSender(computer)
		settingsDir := a.update.settingsDir
		dataDir := ""
		if a.update.appDataRoot != "" {
			dataDir = filepath.Join(a.update.appDataRoot, "Alerts")
		}
		alRT.manager = newAlManager(settingsDir, dataDir, replSeal, replUnseal, alRT.sender)
		alRT.manager.logf = a.vmwareLog
	})
	return alRT.manager
}

// alertEmit sends one event that did not come from the rows (verification).
func (a *application) alertEmit(ev alEvent) {
	m := a.alertManager()
	if m.Enabled() {
		m.Emit(ev)
	}
}

// startAlerts runs the watcher while the application is open.
func (a *application) startAlerts() {
	m := a.alertManager()
	time.Sleep(20 * time.Second)
	for {
		a.mu.Lock()
		closing := a.closing
		a.mu.Unlock()
		if closing {
			return
		}
		if m.Enabled() {
			rows, _, _, _ := a.asRows()
			m.Observe(rows)
		}
		m.Tick()
		time.Sleep(alWatchEvery)
	}
}

type alPlanChoice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (a *application) handleAlerts(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	fail := func(status int, message string) {
		writeJSON(response, status, map[string]any{"ok": false, "error": message})
	}
	m := a.alertManager()
	path := strings.TrimSuffix(strings.TrimPrefix(request.URL.Path, "/api/alerts"), "/")
	if path == "" {
		if request.Method != http.MethodGet {
			fail(http.StatusMethodNotAllowed, "Use GET.")
			return
		}
		plans := []alPlanChoice{}
		if runner, _ := a.mbRunner(); runner != nil {
			views, _, _ := runner.View()
			for _, p := range views {
				plans = append(plans, alPlanChoice{ID: p.ID, Name: p.Name})
			}
		}
		computer, _ := os.Hostname()
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "alerts": m.View(), "plans": plans, "computer": computer, "redirect": map[string]string{alAuthMicrosoft: alRedirectURI(alAuthMicrosoft), alAuthGoogle: alRedirectURI(alAuthGoogle)}})
		return
	}
	if request.Method != http.MethodPost {
		fail(http.StatusMethodNotAllowed, "Use POST.")
		return
	}
	switch path {
	case "/save":
		var input alSettingsInput
		if !decodeVMwareRequest(response, request, &input) {
			return
		}
		wasOn := m.Enabled()
		if err := m.Save(input); err != nil {
			fail(http.StatusBadRequest, err.Error())
			return
		}
		if !wasOn && input.Enabled {
			// What was already so when alerts were turned on is not sent.
			m.Reset()
			a.vmwareLog("Alerts: turned on.")
		} else if wasOn && !input.Enabled {
			a.vmwareLog("Alerts: turned off.")
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "alerts": m.View()})
	case "/test":
		var input struct {
			Channel string `json:"channel"`
		}
		if !decodeVMwareRequest(response, request, &input) {
			return
		}
		if err := m.SendTest(input.Channel); err != nil {
			writeJSON(response, http.StatusBadGateway, map[string]any{"ok": false, "error": "The test was not sent: " + err.Error(), "alerts": m.View()})
			return
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "alerts": m.View()})
	case "/oauth":
		var input struct {
			Channel string `json:"channel"`
		}
		if !decodeVMwareRequest(response, request, &input) {
			return
		}
		status, err := m.StartOAuth(input.Channel, alRT.sender, func(target string) error {
			allowForegroundHandoff()
			return shellOpen(target)
		})
		if err != nil {
			fail(http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "oauth": status})
	case "/oauth/cancel":
		m.CancelOAuth()
		writeJSON(response, http.StatusOK, map[string]any{"ok": true})
	case "/history/clear":
		m.ClearHistory()
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "alerts": m.View()})
	default:
		fail(http.StatusNotFound, "Not found.")
	}
}
