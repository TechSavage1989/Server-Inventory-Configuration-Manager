package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Every script a plan's test steps send to a Hyper-V host must parse in
// Windows PowerShell (3.4.0's End test without an ID did not).
func TestPlanTestScriptsParseInWindowsPowerShell(t *testing.T) {
	folder := t.TempDir()
	for name, script := range mbTestScriptsForParsing(t) {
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
