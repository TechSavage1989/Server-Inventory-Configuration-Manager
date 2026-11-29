//go:build windows

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// After a restart Discovery opens the inventory it had open, fills the
// server and user, and a read with an empty password field uses the
// remembered sign-in of the same user (never another user's).
func TestDiscoveryReopensTheLastInventoryAndUsesTheRememberedSignIn(t *testing.T) {
	a := testApp(t)
	folder := t.TempDir()
	inventory := &vmInventory{Schema: 1, Server: "vc01.example.com", ServerType: "vCenter Server", CollectedAt: time.Now()}
	if _, err := writeVMwareInventoryOutputs(folder, inventory); err != nil {
		t.Fatal(err)
	}
	if err := a.discoveryLastStore().Note("vc01.example.com", "reader@vsphere.local", folder, false, time.Now()); err != nil {
		t.Fatal(err)
	}
	a.reopenLastDiscovery()
	a.mu.Lock()
	open, password, status := a.vmware.inventory, a.vmware.password, a.vmware.status
	a.mu.Unlock()
	if open == nil || open.Server != "vc01.example.com" || password != "" || status != "connected" {
		t.Fatalf("the last inventory was not opened: %+v status %q", open, status)
	}
	if server, user := a.discoveryLastServer(); server != "vc01.example.com" || user != "reader@vsphere.local" {
		t.Fatalf("last server %q user %q", server, user)
	}
	// It never replaces what is already open.
	if err := a.discoveryLastStore().Note("other.example.com", "", t.TempDir(), false, time.Now()); err != nil {
		t.Fatal(err)
	}
	a.reopenLastDiscovery()
	a.mu.Lock()
	still := a.vmware.inventory.Server
	a.mu.Unlock()
	if still != "vc01.example.com" {
		t.Fatalf("the open inventory was replaced by %q", still)
	}

	post := func(body string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/api/vmware/connect", strings.NewReader(body))
		request.Header.Set("X-App-Token", a.token)
		recorder := httptest.NewRecorder()
		a.handleVMwareConnect(recorder, request)
		return recorder
	}
	// Nothing remembered: an empty password is asked for.
	if r := post(`{"server":"vc01.example.com","user":"reader@vsphere.local","password":""}`); r.Code != http.StatusBadRequest || !strings.Contains(r.Body.String(), "Type the password") {
		t.Fatalf("empty password without a remembered sign-in: %d %s", r.Code, r.Body.String())
	}
	store := a.vcRememberStore()
	if err := store.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	if err := store.Remember("vc01.example.com", "reader@vsphere.local", "synthetic-Pass-1", "", time.Now()); err != nil {
		t.Fatal(err)
	}
	// Another user never gets the remembered password.
	if r := post(`{"server":"vc01.example.com","user":"other@vsphere.local","password":""}`); r.Code != http.StatusBadRequest {
		t.Fatalf("another user used the remembered sign-in: %d %s", r.Code, r.Body.String())
	}
	// With no record of the last server, the only remembered one is offered.
	_ = a.discoveryLastStore().Forget("")
	if server, user := a.discoveryLastServer(); server != "vc01.example.com" || user != "reader@vsphere.local" {
		t.Fatalf("the only remembered server was not offered: %q %q", server, user)
	}
}
