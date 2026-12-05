//go:build windows

package main

import "testing"

func TestValidateManifest(t *testing.T) {
	manifest := &updateManifest{
		SchemaVersion: 1,
		AppID:         applicationID,
		Version:       "3.2.1",
		ReleaseURL:    "https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/tag/v3.2.1",
		Asset: updateAsset{
			Name:   stableExecutableName,
			URL:    "https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager/releases/download/v3.2.1/Server-Inventory-Configuration-Manager.exe",
			SHA256: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			Size:   1024,
		},
	}
	if err := validateManifest(manifest); err != nil {
		t.Fatalf("valid manifest rejected: %v", err)
	}

	bad := *manifest
	bad.AppID = "Other-App"
	if err := validateManifest(&bad); err == nil {
		t.Fatal("wrong app identity was accepted")
	}

	bad = *manifest
	bad.Asset.URL = "http://example.com/update.exe"
	if err := validateManifest(&bad); err == nil {
		t.Fatal("non-HTTPS update URL was accepted")
	}

	bad = *manifest
	bad.Asset.Name = "wrong.exe"
	if err := validateManifest(&bad); err == nil {
		t.Fatal("wrong update asset name was accepted")
	}

	// After the move to the TechSavageWorks organization, GitHub reports the
	// new owner; both owners are accepted, nobody else, and one manifest
	// names one owner.
	moved := *manifest
	moved.ReleaseURL = "https://github.com/TechSavageWorks/Server-Inventory-Configuration-Manager/releases/tag/v3.2.1"
	moved.Asset.URL = "https://github.com/TechSavageWorks/Server-Inventory-Configuration-Manager/releases/download/v3.2.1/Server-Inventory-Configuration-Manager.exe"
	if err := validateManifest(&moved); err != nil {
		t.Fatalf("manifest from the TechSavageWorks organization rejected: %v", err)
	}
	for _, owner := range []string{"evil", "techsavageworks", "TechSavageWorks-evil"} {
		bad = moved
		bad.ReleaseURL = "https://github.com/" + owner + "/Server-Inventory-Configuration-Manager/releases/tag/v3.2.1"
		bad.Asset.URL = "https://github.com/" + owner + "/Server-Inventory-Configuration-Manager/releases/download/v3.2.1/Server-Inventory-Configuration-Manager.exe"
		if err := validateManifest(&bad); err == nil {
			t.Fatalf("manifest from owner %q was accepted", owner)
		}
	}
	bad = moved
	bad.Asset.URL = manifest.Asset.URL
	if err := validateManifest(&bad); err == nil {
		t.Fatal("a manifest mixing both owners was accepted")
	}
}

func TestBinaryIdentityMarker(t *testing.T) {
	want := binaryIdentityPrefix + appVersion + "|"
	if binaryIdentityMarker != want {
		t.Fatalf("binary identity marker %q want %q", binaryIdentityMarker, want)
	}
}
