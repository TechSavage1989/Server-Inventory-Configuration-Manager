package main

import (
	"net/http"
	"strings"
)

// handleCheckNow is the Check now button of a waiting step (waitkick.go):
// it ends that step's wait so it asks again at once. It changes nothing
// itself and is not a critical operation.
func (a *application) handleCheckNow(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	var input struct {
		Kind string `json:"kind"`
		Name string `json:"name"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	kind := strings.TrimSpace(input.Kind)
	name := strings.TrimSpace(input.Name)
	asked, message := false, ""
	switch kind {
	case "fixup":
		fix := a.fixups.Get(name)
		if fix == nil || fix.State != guestFixWaiting {
			message = "Nothing is waiting for " + name + " now."
			break
		}
		asked = a.kicks.Kick(waitKickKey(kind, name))
		message = checkNowText(name, asked, fix.Via)
	case "rolecheck":
		if !a.roleChecks.Busy(name) {
			message = "Nothing is waiting for " + name + " now."
			break
		}
		asked = a.kicks.Kick(waitKickKey(kind, name))
		message = "Checking the roles of " + name + " again now."
		if !asked {
			message = "The role checks of " + name + " are running; their result shows here in a moment."
		}
	case "signin":
		asked = a.kicks.Kick(waitKickKey(kind, ""))
		message = "Signing in and connecting again now."
		if !asked {
			message = "A sign-in is already being tried; its result shows here in a moment."
		}
	default:
		writeUserError(response, http.StatusBadRequest, &userMsg{Say: "This step has no Check now", Do: "Refresh the page and try again"})
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "asked": asked, "message": message})
}
