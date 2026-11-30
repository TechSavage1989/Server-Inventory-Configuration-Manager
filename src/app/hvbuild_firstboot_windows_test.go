//go:build windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Windows must read the answer ISO the way Setup does: mount it and find
// Autounattend.xml at the root and the scripts under SIMM-FirstBoot (Joliet
// names, so the case and long names survive).
func TestWindowsMountsTheAnswerISOAndReadsItsFiles(t *testing.T) {
	plan := hvFirstBootTestPlan()
	fb, _, _, _, err := hvBuildFirstBootSuggest(plan, "HV-NODE02", hvFirstBootTestEnv)
	if err != nil {
		t.Fatal(err)
	}
	fb.JoinDomain = false
	image, err := hvBuildFirstBootISOBytes(fb, hvBuildFirstBootSecrets{AdminPassword: "Good-Pass-2026"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), hvBuildFirstBootISOName(fb))
	if err := os.WriteFile(path, image, 0o600); err != nil {
		t.Fatal(err)
	}
	quoted := strings.ReplaceAll(path, "'", "''")
	defer vmPowerShell(t, "Dismount-DiskImage -ImagePath '"+quoted+"' | Out-Null")
	listing := vmPowerShell(t, "$v = Mount-DiskImage -ImagePath '"+quoted+"' -PassThru | Get-Volume; $root = $v.DriveLetter + ':\\'; "+
		"(Get-ChildItem -Recurse -File $root | ForEach-Object { $_.FullName.Substring(3) }) -join '|'; "+
		"[Console]::Out.Write('|XML=' + ([xml](Get-Content -Raw ($root + 'Autounattend.xml'))).unattend.settings.Count)")
	for _, want := range []string{"Autounattend.xml", `SIMM-FirstBoot\SetupComplete.cmd`, `SIMM-FirstBoot\FirstBoot.ps1`, `SIMM-FirstBoot\README.txt`, "XML=3"} {
		if !strings.Contains(listing, want) {
			t.Fatalf("mounted ISO misses %s: %s", want, listing)
		}
	}
}
