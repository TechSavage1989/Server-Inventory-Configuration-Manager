package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDiscoveryRemembersTheLastServerAndTrustedCertificatesWithoutAPassword(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Settings", "discovery-last.json")
	thumb := strings.TrimSuffix(strings.Repeat("AB:", 32), ":")
	d := newDiscoveryLast(path)
	if last := d.Last(); last.Server != "" {
		t.Fatalf("a new store has a last server: %+v", last)
	}
	now := time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)
	if err := d.Note("vc01.example.com", "reader@vsphere.local", `C:\Out\VMware_vc01.example.com`, false, now); err != nil {
		t.Fatal(err)
	}
	if err := d.Trust("VC01.example.com", strings.ToLower(strings.ReplaceAll(thumb, ":", ""))); err != nil {
		t.Fatal(err)
	}
	// A saved inventory names no user: the recorded one is kept.
	if err := d.Note("VC01.example.com", "", "", false, now); err != nil {
		t.Fatal(err)
	}
	again := newDiscoveryLast(path)
	last := again.Last()
	if last.Server != "VC01.example.com" || last.User != "reader@vsphere.local" || last.Folder != `C:\Out\VMware_vc01.example.com` {
		t.Fatalf("last = %+v", last)
	}
	if got := again.Trusted("vc01.example.com"); got != thumb {
		t.Fatalf("trusted = %q, want %q", got, thumb)
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(strings.ToLower(string(raw)), "password") {
		t.Fatalf("the file names a password: %s", raw)
	}
	// Another server replaces the last one but keeps the first one's trust.
	if err := again.Note("hv01", "", `C:\Out\HyperV_hv01`, true, now); err != nil {
		t.Fatal(err)
	}
	if last := again.Last(); last.Server != "hv01" || last.User != "" || !last.HyperV {
		t.Fatalf("last = %+v", last)
	}
	if again.Trusted("vc01.example.com") == "" {
		t.Fatal("trust in the first server was dropped")
	}
	if err := again.Forget("vc01.example.com"); err != nil {
		t.Fatal(err)
	}
	if again.Trusted("vc01.example.com") != "" || again.Last().Server != "hv01" {
		t.Fatal("Forget of another server changed the wrong things")
	}
	if err := again.Forget(""); err != nil {
		t.Fatal(err)
	}
	if newDiscoveryLast(path).Last().Server != "" {
		t.Fatal("Forget kept the last server")
	}
	// A damaged file and a bad thumbprint are ignored.
	os.WriteFile(path, []byte(`{"schema":1,"server":"x","trusted":{"x":"nonsense"}}`), 0o644)
	if newDiscoveryLast(path).Trusted("x") != "" {
		t.Fatal("a bad thumbprint was kept")
	}
	os.WriteFile(path, []byte(`{`), 0o644)
	if newDiscoveryLast(path).Last().Server != "" {
		t.Fatal("a damaged file was read")
	}
}

func TestDiscoverySignInUsesWhatIsRemembered(t *testing.T) {
	if got := discoveryThumbprint("", "", "T", "R"); got != "T" {
		t.Fatalf("thumbprint = %q", got)
	}
	if got := discoveryThumbprint("S", "X", "T", "R"); got != "S" {
		t.Fatalf("thumbprint = %q", got)
	}
	if got := discoveryThumbprint("", "", "", "R"); got != "R" {
		t.Fatalf("thumbprint = %q", got)
	}
	if got := discoveryPassword("typed", "u", "u", "s", "u", "r"); got != "typed" {
		t.Fatalf("password = %q", got)
	}
	if got := discoveryPassword("", "Admin@vsphere.local", "", "", "admin@VSPHERE.local", "r"); got != "r" {
		t.Fatalf("remembered password not used: %q", got)
	}
	if got := discoveryPassword("", "other", "", "", "admin", "r"); got != "" {
		t.Fatalf("another user's remembered password was used: %q", got)
	}
	if got := discoveryPassword("", "u", "u", "s", "u", "r"); got != "s" {
		t.Fatalf("password = %q", got)
	}
	if got := discoveryAutoServers([]string{"a"}, "b", false); len(got) != 2 || got[1] != "b" {
		t.Fatalf("servers = %v", got)
	}
	if got := discoveryAutoServers([]string{"a"}, "A", false); len(got) != 1 {
		t.Fatalf("servers = %v", got)
	}
	if got := discoveryAutoServers(nil, "b", true); len(got) != 0 {
		t.Fatalf("servers = %v", got)
	}
}
