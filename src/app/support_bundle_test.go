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
	write("VMware/Receiver/identity.json", `{"code":"ABCDEFGHIJKLMNOPQRST"}`)
	write("Replication/agents.json", `{"key":"x"}`)
	write("Backups/rmm-devices.json", `[]`)
	write("Restore-Rollback/nps.xml", "<secret/>")
	write("Runtime/profile.json", `{}`)
	write("Migrations/SRV/bitlocker-keys.txt", "123456-123456")
	write("VMware/vc01/plan.bin", "binary")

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
	if files != 3 || steps < 3 {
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
	for _, want := range []string{"LocalAppData/Logs/VMware.log", "LocalAppData/Logs/VMs/APP01.log", "LocalAppData/Settings/interface.json", "state.json", "last-errors.txt", "README.txt"} {
		if _, ok := content[want]; !ok {
			t.Fatalf("missing %s; have %v", want, content)
		}
	}
	all := ""
	for name, text := range content {
		all += name + "\n" + text + "\n"
	}
	for _, bad := range []string{"Hunter2", "S3cret", "k-123", "abcdefghijklmnop", `"t"`, "AAAA", "ABCDEFGHIJKLMNOPQRST", "ABCDE-12345", "123456-123456", "<secret/>", "binary", `"pw"`} {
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
	for _, want := range []string{"vcenter-signins.json: may hold", "identity.json: may hold", "agents.json: may hold", "bitlocker-keys.txt: may hold"} {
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
