//go:build windows

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type replUnreadInstallBody struct{ t *testing.T }

func (b replUnreadInstallBody) Read([]byte) (int, error) {
	b.t.Fatal("a refused remote installation must not even read its hosts or credentials")
	return 0, nil
}

func TestRemoteAgentInstallEndpointRefusesBeforeReadingCredentials(t *testing.T) {
	// No replication console or storage is initialized. A refusal must precede
	// their setup, all payload parsing, and every remote-service operation.
	a := &application{token: "local-setup-test"}
	request := httptest.NewRequest(http.MethodPost, "/api/repl/push?token=local-setup-test", replUnreadInstallBody{t})
	response := httptest.NewRecorder()
	a.handleReplPush(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("remote install status = %d, want 403: %s", response.Code, response.Body.String())
	}
	var result struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || result.OK || result.Error != replRemoteInstallDisabled {
		t.Fatalf("remote install must explain local setup: %+v, %v", result, err)
	}
	if a.repl.console != nil || a.repl.pushing {
		t.Fatal("a refused install must leave the console and existing agents untouched")
	}
}

func TestRemoteAgentInstallEndpointStillRequiresAuthorization(t *testing.T) {
	a := &application{token: "local-setup-test"}
	request := httptest.NewRequest(http.MethodPost, "/api/repl/push", replUnreadInstallBody{t})
	response := httptest.NewRecorder()
	a.handleReplPush(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("an unauthenticated call was accepted: %d", response.Code)
	}
}
