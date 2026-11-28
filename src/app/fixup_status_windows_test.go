package main

import "testing"

// A Prepare and fix up step inside another machine runs beside a
// migration plan copy; one on this computer still waits for it.
func TestGuestStepsRunBesideAPlanCopyOnlyForAnotherMachine(t *testing.T) {
	a := &application{}
	a.guestRemote = guestTarget{Mode: "direct"}
	if !a.vmGuestBesidePlanLocked("guest-status") || a.vmGuestBesidePlanLocked("guest-load") || a.vmGuestBesidePlanLocked("prepare") {
		t.Fatal("PowerShell Direct steps run beside a plan copy; others do not")
	}
	a.vmware.action = "guest-ghosts"
	if why := a.planCopyRefusalLocked(); why != "" {
		t.Fatalf("a plan copy must not wait for a fix-up inside a VM: %s", why)
	}
	a.guestRemote = guestTarget{Mode: "local"}
	if a.vmGuestBesidePlanLocked("guest-status") || a.planCopyRefusalLocked() == "" {
		t.Fatal("on this computer a guest step and a plan copy still wait for each other")
	}
}
