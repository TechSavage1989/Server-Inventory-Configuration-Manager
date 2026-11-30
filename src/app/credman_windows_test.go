//go:build windows

package main

import "testing"

func TestCredentialManagerKeepsAndRemovesAConnectorPassword(t *testing.T) {
	store := winCredStore{}
	host := "simm-test-switch.example.com"
	t.Cleanup(func() { _ = store.Delete("switch", host) })
	if err := store.Save("switch", host, "manager", "pässwörd-Ω-1"); err != nil {
		t.Fatal(err)
	}
	user, password, ok, err := store.Load("switch", host)
	if err != nil || !ok || user != "manager" || password != "pässwörd-Ω-1" {
		t.Fatalf("load %q %q %v %v", user, password, ok, err)
	}
	if err := store.Delete("switch", host); err != nil {
		t.Fatal(err)
	}
	if _, _, ok, err := store.Load("switch", host); ok || err != nil {
		t.Fatalf("after delete %v %v", ok, err)
	}
	if err := store.Delete("switch", host); err != nil {
		t.Fatalf("a second delete: %v", err)
	}
}
