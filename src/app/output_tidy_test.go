package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOutputTidyListsOnlyThisApplicationsOutput(t *testing.T) {
	cases := map[string]bool{
		"VMware_192.168.120.35":                     true,
		"HyperV_HV-HOST01":                          true,
		"HyperV-Build_Cluster_20261201_101010":      true,
		"Verification":                              true,
		"Support":                                   true,
		"Status-Reports":                            true,
		"BitLocker-Keys_20261201_101010":            true,
		"SRV01_ServerInventory_20261201_101010":     true,
		"SRV01_ServerInventory_20261201_101010.zip": true,
		"SRV01_ServerInventory_20261201_101010_0A1B2C3D.zip.sha256.txt": true,
		"VMwareDC02 Fixup.txt":   false,
		"SrtTrail-DESK.txt":      false,
		"Microsoft Edge.lnk":     false,
		"VMware-view":            false,
		"Comparison_notes":       false,
		"Verification notes.txt": false,
	}
	for name, want := range cases {
		if got := outputTidyWhat(name) != ""; got != want {
			t.Errorf("%q recognised = %v, want %v", name, got, want)
		}
	}
}

func TestOutputTidyMovesAndMergesWithoutReplacing(t *testing.T) {
	base := t.TempDir()
	desktop := filepath.Join(base, "Desktop")
	root := filepath.Join(base, "Documents", "Out")
	write := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(desktop, "VMware_vc01", "VMware-Inventory.json"), "old")
	write(filepath.Join(desktop, "VMware_vc01", "History", "a.json"), "h")
	write(filepath.Join(desktop, "Verification", "Plan", "r.html"), "v")
	write(filepath.Join(desktop, "notes.txt"), "mine")
	// The output folder already has a newer read of vc01.
	write(filepath.Join(root, "VMware_vc01", "VMware-Inventory.json"), "new")

	items, err := outputTidyList(desktop, root)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].Name != "Verification" || items[1].Name != "VMware_vc01" || !items[1].Exists {
		t.Fatalf("items = %+v", items)
	}
	var remapped [][2]string
	result, err := outputTidyMove(desktop, root, []string{"VMware_vc01", "Verification", "notes.txt", `..\x`}, func(o, n string) { remapped = append(remapped, [2]string{o, n}) })
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Moved) != 1 || result.Moved[0] != "Verification" || len(remapped) != 1 {
		t.Fatalf("moved = %+v remapped %v", result, remapped)
	}
	if len(result.Left) != 1 || filepath.Base(result.Left[0]) != "VMware-Inventory.json" || len(result.Failed) != 2 {
		t.Fatalf("left/failed = %+v", result)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "VMware_vc01", "VMware-Inventory.json")); string(b) != "new" {
		t.Fatalf("existing file was replaced: %q", b)
	}
	if _, err := os.Stat(filepath.Join(root, "VMware_vc01", "History", "a.json")); err != nil {
		t.Fatal("history was not merged in")
	}
	if b, _ := os.ReadFile(filepath.Join(desktop, "VMware_vc01", "VMware-Inventory.json")); string(b) != "old" {
		t.Fatal("the item left behind was lost")
	}
	if _, err := os.Stat(filepath.Join(desktop, "notes.txt")); err != nil {
		t.Fatal("a file the application did not write was touched")
	}
	if _, err := os.Stat(filepath.Join(root, "Verification", "Plan", "r.html")); err != nil {
		t.Fatal("Verification was not moved")
	}
}

func TestOutputTidyNeverListsTheOutputFolderItself(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "VMware_reports")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	items, err := outputTidyList(base, root)
	if err != nil || len(items) != 0 {
		t.Fatalf("items = %+v, %v", items, err)
	}
	if got, _ := outputTidyList(root, root); len(got) != 0 {
		t.Fatal("the output folder listed itself")
	}
}

func TestOutputTidyRemap(t *testing.T) {
	old := filepath.Join("C:", "Users", "a", "Desktop", "VMware_vc01")
	neu := filepath.Join("D:", "Out", "VMware_vc01")
	if got := outputTidyRemap(filepath.Join(old, "r.html"), old, neu); got != filepath.Join(neu, "r.html") {
		t.Fatalf("got %q", got)
	}
	if got := outputTidyRemap(old, old, neu); got != neu {
		t.Fatalf("got %q", got)
	}
	other := filepath.Join("C:", "Users", "a", "Desktop", "VMware_vc010")
	if got := outputTidyRemap(other, old, neu); got != other {
		t.Fatalf("a sibling with a longer name moved: %q", got)
	}
}
