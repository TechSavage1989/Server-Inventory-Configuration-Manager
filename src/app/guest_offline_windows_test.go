package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The offline fix-up's and a rolled-back VM's host scripts must parse in
// Windows PowerShell; GitHub runners have no Hyper-V role to run them.
func TestOfflineFixupAndRollbackScriptsParseInWindowsPowerShell(t *testing.T) {
	in := guestOfflineTestInput()
	scripts := map[string]string{
		"stage":      guestOfflineStageScript(in),
		"stagelocal": strings.Replace(guestOfflineStageScript(in), "Write-Output (", "[Console]::Out.WriteLine(", 1),
		"runner":     guestOfflineRunnerScript(in.Run),
		"poll":       guestOfflinePollScript(in.VMID, in.VMName, "[Console]::Out.WriteLine(%s)"),
		"rbrole":     mbRBRoleScript(in.VMID, "HV02", "Write-Output (%s)"),
		"rbdelete":   mbRBDeleteScript(in.VMID, in.VMName, []string{`C:\Copies\a.vhdx`}, "[Console]::Out.WriteLine(%s)"),
	}
	folder := t.TempDir()
	for name, script := range scripts {
		if err := os.WriteFile(filepath.Join(folder, name+".ps1"), []byte(script), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := `$bad = 0; foreach ($file in Get-ChildItem -LiteralPath $args[0] -Filter *.ps1) { $tokens = $null; $errors = $null; [void][System.Management.Automation.Language.Parser]::ParseFile($file.FullName, [ref]$tokens, [ref]$errors); foreach ($e in $errors) { $bad++; [Console]::Out.WriteLine($file.Name + ':' + $e.Extent.StartLineNumber + ': ' + $e.Message) } }; [Console]::Out.WriteLine('bad=' + $bad)`
	checker := filepath.Join(t.TempDir(), "Check.ps1")
	if err := os.WriteFile(checker, []byte(check), 0600); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command(powershellPath(), "-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", checker, folder).CombinedOutput()
	if err != nil || !strings.Contains(string(output), "bad=0") {
		t.Fatalf("parse errors: %v\n%s", err, output)
	}
}
