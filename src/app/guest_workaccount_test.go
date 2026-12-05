package main

import (
	"os"
	"strings"
	"testing"
)

// An Entra ID (Azure AD) joined computer keeps its device keys in the TPM,
// which a cutover cannot move (2026-12-03: a migrated desktop could not sign
// in with its Azure AD account). The fix-up only reads the join state and
// says how to join again; it never leaves or joins Entra ID by itself.
func TestAutoFixupReadsTheEntraJoinStateAndNeverLeavesIt(t *testing.T) {
	raw, err := os.ReadFile("Migrate-VmGuest.ps1")
	if err != nil {
		t.Fatal(err)
	}
	engine := string(raw)
	for _, want := range []string{"function Get-WorkAccountState", "@('/status')", "& $step 'Work or school account'", "DeviceAuthStatus", "KeySignTest", "dsregcmd /leave"} {
		if !strings.Contains(engine, want) {
			t.Errorf("Migrate-VmGuest.ps1 lacks %s", want)
		}
	}
	for _, never := range []string{"@('/leave')", "@('/join')", "'/leave'", "/debug /leave"} {
		if strings.Contains(engine, never) {
			t.Errorf("Migrate-VmGuest.ps1 runs %s", never)
		}
	}
	if !strings.Contains(vmTPMSignInNote, "Entra ID") {
		t.Error("the new virtual TPM note does not mention Entra ID")
	}
}
