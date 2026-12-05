package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestUpdateTempNameStaysBesideTheExecutable(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "Server-Inventory-Configuration-Manager.exe")
	got := updateTempName(target, "update", 4321)
	want := filepath.Join(dir, ".Server-Inventory-Configuration-Manager.update-4321.tmp.exe")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestUpdateTempLeftoversFindsOnlyOurFinishedTempFiles(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "Server-Inventory-Configuration-Manager.exe")
	files := []string{
		"Server-Inventory-Configuration-Manager.exe",
		".Server-Inventory-Configuration-Manager.update-101.tmp.exe",
		".Server-Inventory-Configuration-Manager.rollback-102.tmp.exe",
		".server-inventory-configuration-manager.UPDATE-103.TMP.EXE",
		".Server-Inventory-Configuration-Manager.update-200.tmp.exe", // helper still running
		".Other-App.update-104.tmp.exe",
		".Server-Inventory-Configuration-Manager.update-abc.tmp.exe",
		"Server-Inventory-Configuration-Manager.update-105.tmp.exe",
		".Server-Inventory-Configuration-Manager.update-106.tmp.exe.lnk",
		"notes.txt",
	}
	for _, name := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, ".Server-Inventory-Configuration-Manager.update-107.tmp.exe"), 0o755); err != nil {
		t.Fatal(err)
	}
	got := updateTempLeftovers(target, func(pid int) bool { return pid == 200 })
	want := []string{
		filepath.Join(dir, ".Server-Inventory-Configuration-Manager.rollback-102.tmp.exe"),
		filepath.Join(dir, ".Server-Inventory-Configuration-Manager.update-101.tmp.exe"),
		filepath.Join(dir, ".server-inventory-configuration-manager.UPDATE-103.TMP.EXE"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("leftovers:\n got %q\nwant %q", got, want)
	}
}
