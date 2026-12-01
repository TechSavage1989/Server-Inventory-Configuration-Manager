package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A Linux VM's cutover actions after the fix-up run even when the Linux
// fix-up is skipped (no SSH account was held), so they never stay pending.
func TestLinuxCutoverRunsTheScriptAfterASkippedFixup(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran.txt")
	script := filepath.Join(dir, "after.cmd")
	if err := os.WriteFile(script, []byte("@echo %SIMM_PHASE% %SIMM_VM% %SIMM_FIXUP%> \""+marker+"\"\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := &application{}
	a.update.appDataRoot = dir
	vm := vmMachine{ID: "vm-9", Name: "lin01", GuestOS: "Ubuntu Linux (64-bit)"}
	settings := cxSettings{PostScript: script, ScriptMinutes: 1}
	a.cutovers.Start(cxStatus{VM: vm.Name, VMID: vm.ID, HyperVID: "hv-1", Settings: settings, Steps: cxStepsFor(&settings, cxVM{VMID: vm.ID}, false)})
	a.startLinuxAfterCutover(vm, "hv-1", "", true)
	deadline := time.Now().Add(time.Minute)
	for time.Now().Before(deadline) {
		if entry := a.cutovers.Get(vm.Name); entry != nil {
			if step := entry.step(cxStepPost); step != nil && step.State != cxPending && step.State != cxRunning {
				if step.State != cxDone {
					t.Fatalf("the script after cutover did not finish: %+v", *step)
				}
				data, err := os.ReadFile(marker)
				if err != nil {
					t.Fatal(err)
				}
				if got := string(data); !strings.Contains(got, "after lin01 "+guestFixSkipped) {
					t.Fatalf("the script got %q", got)
				}
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("the script after cutover stayed pending after a skipped Linux fix-up")
}
