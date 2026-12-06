package main

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestKerberosNameUsesOnlyAForwardConfirmedDNSName(t *testing.T) {
	oldAddr, oldHost := kerberosLookupAddr, kerberosLookupHost
	defer func() {
		kerberosLookupAddr, kerberosLookupHost = oldAddr, oldHost
		kerberosNamesMu.Lock()
		kerberosNames = map[string]kerberosNameEntry{}
		kerberosNamesMu.Unlock()
	}()
	kerberosNamesMu.Lock()
	kerberosNames = map[string]kerberosNameEntry{}
	kerberosNamesMu.Unlock()
	ptr := map[string][]string{"192.0.2.10": {"dc01.example.com."}, "192.0.2.11": {"old.example.com."}}
	fwd := map[string][]string{"dc01.example.com": {"192.0.2.10"}, "old.example.com": {"192.0.2.99"}}
	kerberosLookupAddr = func(_ context.Context, a string) ([]string, error) {
		if n, ok := ptr[a]; ok {
			return n, nil
		}
		return nil, errors.New("no PTR")
	}
	kerberosLookupHost = func(_ context.Context, n string) ([]string, error) {
		if a, ok := fwd[n]; ok {
			return a, nil
		}
		return nil, errors.New("no A")
	}
	cases := map[string]string{
		"192.0.2.10":       "dc01.example.com",
		"192.0.2.11":       "192.0.2.11", // stale PTR: forward lookup points elsewhere
		"192.0.2.12":       "192.0.2.12", // no PTR
		"dc01":             "dc01",
		"127.0.0.1":        "127.0.0.1",
		" srv.example.com": "srv.example.com",
	}
	for in, want := range cases {
		if got := kerberosName(in); got != want {
			t.Errorf("kerberosName(%q) = %q, want %q", in, got, want)
		}
	}
	if !kerberosIsAddress("192.0.2.1") || kerberosIsAddress("dc01.example.com") {
		t.Fatal("kerberosIsAddress is wrong")
	}
}

// TestRemoteReadsStartNoShellAndUseKerberos guards rule 185: the collector
// that remote reads run inside a server starts no cmd.exe or Windows Script
// Host (winrm.cmd did) and compiles nothing into the user's temp folder, and
// the scripts that read other servers ask for Kerberos and refuse an address.
func TestRemoteReadsStartNoShellAndUseKerberos(t *testing.T) {
	collector, err := os.ReadFile("Export-ServerInventory.ps1")
	if err != nil {
		t.Fatal(err)
	}
	lines := []string{}
	for _, line := range strings.Split(strings.ToLower(string(collector)), "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "#") {
			lines = append(lines, line)
		}
	}
	text := strings.Join(lines, "\n")
	for _, bad := range []string{"winrm.cmd", "cscript", "wscript", "add-type -typedefinition", "add-type -language"} {
		if strings.Contains(text, bad) {
			t.Errorf("Export-ServerInventory.ps1 contains %q", bad)
		}
	}
	for _, name := range []string{"Test-RolePreflight.ps1", "Invoke-RemoteDiscovery.ps1"} {
		body, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		s := string(body)
		if !strings.Contains(s, "Authentication = 'Kerberos'") || strings.Count(s, "Get-KerberosRemoting") < 2 {
			t.Errorf("%s does not ask for Kerberos", name)
		}
	}
}
