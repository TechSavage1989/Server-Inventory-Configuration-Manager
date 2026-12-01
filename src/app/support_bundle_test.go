package main

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSupportBundleKeepsLogsAndLeavesSecretsOut(t *testing.T) {
	root := t.TempDir()
	write := func(rel, text string) {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("Logs/VMware.log", "2026-11-30 10:00:01 Round of APP01 started\n2026-11-30 10:00:05 Round of APP01 failed: copy refused\nconnect with password: Hunter2!x\n")
	write("Logs/VMs/APP01.log", "2026-11-30 09:00:00 Cut over APP01. Product key ABCDE-12345-FGHIJ-67890-KLMNO\n")
	write("Settings/interface.json", `{"confirmStyle":"tick","password":"S3cret!","nested":{"agentKey":"k-123","note":"Bearer abcdefghijklmnop"},"list":[{"token":"t"}]}`)
	write("Settings/vcenter-signins.json", `{"sealed":"AAAA"}`)
	write("Settings/alerts.json", `{"channels":[{"sealed":"ALERT-SECRET-STORE"}]}`)
	write("VMware/Receiver/identity.json", `{"code":"ABCDEFGHIJKLMNOPQRST"}`)
	write("VMware/recovery-keys/export.txt", "OPAQUE-RECOVERY-DATA")
	write("HyperV-Build/FirstBoot-Temp/djoin-42/domain.txt", "OPAQUE-DOMAIN-JOIN-DATA")
	write("Replication/agents.json", `{"key":"x"}`)
	write("Backups/rmm-devices.json", `[]`)
	write("Restore-Rollback/nps.xml", "<secret/>")
	write("Runtime/profile.json", `{}`)
	write("Migrations/SRV/bitlocker-keys.txt", "123456-123456")
	write("VMware/vc01/plan.bin", "binary")
	write("Logs/actions.jsonl", "{\"action\":\"Sync now\",\"password\":\"ACTION-SECRET\"}\n{\"action\":\"Cut over now\"}\n")

	target := filepath.Join(t.TempDir(), supportFileName("ADMIN 01", time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)))
	if !strings.HasPrefix(filepath.Base(target), "SIMM-Support-ADMIN-01-20261130-") {
		t.Fatalf("name %s", target)
	}
	steps := 0
	extra := []supportEntry{{Name: "state.json", Data: []byte(`{"vmware":{"password":"pw","user":"admin@example.com"}}`)}}
	files, err := supportBuild(target, root, extra, time.Now(), func(p supportProgress) { steps++ })
	if err != nil {
		t.Fatal(err)
	}
	if files != 4 || steps < 4 {
		t.Fatalf("files %d, steps %d", files, steps)
	}
	if _, err := supportBuild(target, root, nil, time.Now(), nil); err == nil {
		t.Fatal("an existing bundle was replaced")
	}
	zr, err := zip.OpenReader(target)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	content := map[string]string{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		data, _ := io.ReadAll(rc)
		rc.Close()
		content[f.Name] = string(data)
	}
	for _, want := range []string{"LocalAppData/Logs/VMware.log", "LocalAppData/Logs/VMs/APP01.log", "LocalAppData/Logs/actions.jsonl", "LocalAppData/Settings/interface.json", "state.json", "last-errors.txt", "README.txt"} {
		if _, ok := content[want]; !ok {
			t.Fatalf("missing %s; have %v", want, content)
		}
	}
	all := ""
	for name, text := range content {
		all += name + "\n" + text + "\n"
	}
	for _, bad := range []string{"Hunter2", "S3cret", "k-123", "abcdefghijklmnop", `"t"`, "AAAA", "ALERT-SECRET-STORE", "OPAQUE-RECOVERY-DATA", "OPAQUE-DOMAIN-JOIN-DATA", "ACTION-SECRET", "ABCDEFGHIJKLMNOPQRST", "ABCDE-12345", "123456-123456", "<secret/>", "binary", `"pw"`} {
		if strings.Contains(all, bad) {
			t.Fatalf("bundle holds %q", bad)
		}
	}
	if !strings.Contains(content["state.json"], "admin@example.com") || !strings.Contains(content["LocalAppData/Settings/interface.json"], `"confirmStyle": "tick"`) {
		t.Fatal("ordinary values were removed")
	}
	if !strings.Contains(content["last-errors.txt"], "failed: copy refused") || strings.Contains(content["last-errors.txt"], "started") {
		t.Fatalf("last errors: %s", content["last-errors.txt"])
	}
	readme := content["README.txt"]
	for _, want := range []string{"vcenter-signins.json: may hold", "alerts.json: may hold", "FirstBoot-Temp: may hold", "recovery-keys: may hold", "identity.json: may hold", "agents.json: may hold", "bitlocker-keys.txt: may hold"} {
		if !strings.Contains(readme, want) {
			t.Fatalf("readme does not say %q:\n%s", want, readme)
		}
	}
}

func TestSupportBundleKeepsOnlyTheEndOfALargeLog(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "Logs", "big.log")
	os.MkdirAll(filepath.Dir(path), 0o755)
	line := strings.Repeat("x", 99) + "\n"
	f, _ := os.Create(path)
	for i := 0; i < (supportFileLimit/len(line))+1000; i++ {
		f.WriteString(line)
	}
	f.WriteString("2026-11-30 last line\n")
	f.Close()
	target := filepath.Join(t.TempDir(), "b.zip")
	if _, err := supportBuild(target, root, nil, time.Now(), nil); err != nil {
		t.Fatal(err)
	}
	zr, _ := zip.OpenReader(target)
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name == "LocalAppData/Logs/big.log" {
			if f.UncompressedSize64 > supportFileLimit || f.UncompressedSize64 == 0 {
				t.Fatalf("size %d", f.UncompressedSize64)
			}
			rc, _ := f.Open()
			data, _ := io.ReadAll(rc)
			rc.Close()
			if !strings.HasSuffix(string(data), "last line\n") || !strings.HasPrefix(string(data), "xxx") {
				t.Fatal("tail not kept on a line edge")
			}
		}
		if f.Name == "README.txt" {
			rc, _ := f.Open()
			data, _ := io.ReadAll(rc)
			rc.Close()
			if !strings.Contains(string(data), "Only the last 8 MB") {
				t.Fatal("readme does not name the cut file")
			}
		}
	}
}

func TestSupportBundleNeverReadsSecretStoresOrPrivateWorkingFolders(t *testing.T) {
	for _, path := range []string{
		"Settings/alerts.json",
		"Settings/ALERTS.JSON",
		"VMware/recovery-keys/export.txt",
		"Replication/credentials/connection.json",
		"HyperV-Build/FirstBoot-Temp/djoin-42/domain.txt",
	} {
		if skip, _ := supportSkipFile(path, 1); !skip {
			t.Errorf("secret-bearing path was eligible for reading: %s", path)
		}
	}
	if skip, why := supportSkipFile("Logs/actions.jsonl", 1); skip {
		t.Fatalf("the Recent actions log was omitted: %s", why)
	}
}

func TestSupportBundleFailsClosedForIncompleteJSONAndRedactsEveryAction(t *testing.T) {
	for _, raw := range []string{
		`{"password":"SENSITIVE-incomplete`,
		`"password":"SENSITIVE-tail"}`,
		`{"ordinary":"ok"} {"password":"SENSITIVE-second"}`,
	} {
		clean := supportRedact("Settings/current.json", []byte(raw))
		if strings.Contains(string(clean), "SENSITIVE") {
			t.Fatalf("incomplete or trailing JSON leaked a secret: %s", clean)
		}
	}
	raw := "{\"action\":\"Sync now\",\"password\":\"SENSITIVE-first\"}\n" +
		"{\"action\":\"Cut over now\",\"nested\":{\"token\":\"SENSITIVE-second\"}}\n" +
		"{\"password\":\"SENSITIVE-truncated\n"
	clean := string(supportRedact("Logs/actions.jsonl", []byte(raw)))
	if strings.Contains(clean, "SENSITIVE") || !strings.Contains(clean, "Sync now") || !strings.Contains(clean, "Cut over now") {
		t.Fatalf("action log not safely retained: %s", clean)
	}
}

func TestSupportBundleRedactsQuotedSecretsAndAuthorizationHeadersInLogText(t *testing.T) {
	for _, raw := range []string{
		`2026-11-30 failed: {"password":"SENSITIVE-json","ordinary":"kept"}`,
		`2026-11-30 failed: clientSecret="SENSITIVE-client"`,
		`2026-11-30 failed: Authorization: Bearer SENSITIVE-bearer`,
		`2026-11-30 failed: Authorization: Basic SENSITIVE-basic`,
	} {
		clean := supportRedactString(raw)
		if strings.Contains(clean, "SENSITIVE") || !strings.Contains(clean, "failed:") {
			t.Fatalf("log text was not safely retained: %s", clean)
		}
	}
}

func TestSupportBundleRedactsWindowsUnicodeTextBeforeAddingIt(t *testing.T) {
	for _, bigEndian := range []bool{false, true} {
		encoded := []byte{0xff, 0xfe}
		if bigEndian {
			encoded = []byte{0xfe, 0xff}
		}
		for _, r := range "failed: password: SENSITIVE-unicode\r\nordinary diagnostics\r\n" {
			if bigEndian {
				encoded = append(encoded, 0, byte(r))
			} else {
				encoded = append(encoded, byte(r), 0)
			}
		}
		clean := string(supportRedact("Logs/windows.txt", encoded))
		if strings.Contains(clean, "SENSITIVE") || strings.ContainsRune(clean, 0) || !strings.Contains(clean, "ordinary diagnostics") {
			t.Fatalf("Windows Unicode log was not redacted as text: %q", clean)
		}
		// A tail without its BOM cannot be interpreted safely and must not
		// copy unredacted bytes into the archive.
		clean = string(supportRedact("Logs/windows.txt", encoded[2:]))
		if strings.ContainsRune(clean, 0) || !strings.Contains(clean, "omitted") {
			t.Fatalf("unrecognized text was passed through: %q", clean)
		}
	}
}
