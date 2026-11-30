//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Watch-HyperVPerformance.ps1 runs under the RemoteSigned policy (never
// Bypass) and reads this computer once: the host's CPU and memory must be
// there whether or not the runner has the Hyper-V role (without it the
// sample says so instead of failing), and an account given on standard input
// never reaches the output. An unreachable host gives one fatal line.
func TestHyperVUtilizationScriptReadsThisComputer(t *testing.T) {
	folder := t.TempDir()
	script := filepath.Join(folder, hvPerfScriptName)
	if err := os.WriteFile(script, hvPerfScriptData, 0600); err != nil {
		t.Fatal(err)
	}
	run := func(extra ...string) (hvPerfSample, string) {
		arguments := append([]string{"-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "RemoteSigned", "-File", script, "-Once"}, extra...)
		command := exec.Command(powershellPath(), arguments...)
		command.Stdin = strings.NewReader(`{"user":"EXAMPLE\\tester","password":"Synthetic-Secret-51c2"}` + "\n")
		output, _ := command.CombinedOutput()
		text := string(output)
		if strings.Contains(text, "Synthetic-Secret-51c2") {
			t.Fatalf("the account reached the output: %s", text)
		}
		for _, line := range strings.Split(text, "\n") {
			sample, ok, err := parseHVPerfLine(strings.TrimSpace(line))
			if ok {
				if err != nil {
					t.Fatalf("sample line does not parse: %v: %s", err, line)
				}
				if sample.ProgressOnly || sample.Partial {
					continue
				}
				return sample, text
			}
		}
		t.Fatalf("no sample: %s", text)
		return hvPerfSample{}, text
	}
	sample, text := run()
	if sample.Fatal != "" || len(sample.Hosts) != 1 {
		t.Fatalf("sample of this computer: %s", text)
	}
	host := sample.Hosts[0]
	if host.State != "up" || host.Error != "" || host.MemoryTotal <= 0 || host.MemoryFree <= 0 || host.LogicalProcessors < 1 || host.CPUSource == "" {
		t.Fatalf("host figures: %+v\n%s", host, text)
	}
	if !sample.Volumes || len(host.Volumes) == 0 {
		t.Fatalf("the first sample has no volumes: %s", text)
	}
	if !host.HyperVMissing && host.VMError != "" {
		t.Fatalf("VMs: %s", host.VMError)
	}
	// The first sample says what it is doing, shows the node as soon as it
	// is read, and reads it in the runspace pool (no fallback).
	for _, want := range []string{`"step":"connect"`, `"step":"cluster"`, `"step":"nodes"`, `"partial":true`} {
		if !strings.Contains(text, want) {
			t.Fatalf("no %s line: %s", want, text)
		}
	}
	if strings.Contains(text, "side by side did not work") {
		t.Fatalf("the node was not read in the runspace pool: %s", text)
	}
	// An account for a host that does not exist: one fatal line, no secret.
	sample, text = run("-ComputerName", "simm-no-such-host.invalid", "-CredentialFromInput")
	if sample.Fatal == "" || !strings.Contains(sample.Fatal, "simm-no-such-host.invalid") {
		t.Fatalf("unreachable host: %s", text)
	}
}
