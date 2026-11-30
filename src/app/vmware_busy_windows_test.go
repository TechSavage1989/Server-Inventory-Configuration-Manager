//go:build windows

package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// A migration plan copy leaves Discovery reads of the same server and
// collections running, and refuses only what would change its VMs or the
// session it uses (rule 66).
func TestPlanCopyKeepsDiscoveryReadsAndCollectionsAvailable(t *testing.T) {
	a := &application{computerName: "HV01"}
	a.vmware.server = "vc01.example.com"
	a.plans.copying = &mbClaim{Plans: []string{"Wave 1"}, Servers: []string{"vc01.example.com"}, VMs: 4}
	same := func() string { return "" }
	if code, text := a.startVMwareActionWith("connect", same); code != 0 {
		t.Fatal("a read of the same server was refused:", text)
	}
	a.finishVMwareAction("connected", "")
	// Another server opens in its own tab (rule 102): only closing the tab
	// of the server the plan copies with waits.
	if why := a.vmSessionSwitchRefusalLocked("Reading vc02.example.com", "vc02.example.com"); why != "" {
		t.Fatal("a read of another server was refused:", why)
	}
	if why := a.vmSessionSwitchRefusalLocked("Closing the tab of vc01.example.com", "VC01.example.com"); !strings.Contains(why, "Wave 1") || !strings.Contains(why, "Every other tab") {
		t.Fatal("closing the plan's tab was not refused with the reason:", why)
	}
	for _, action := range []string{"move", "prepare"} {
		if code, text := a.startVMwareAction(action); code == 0 || !strings.Contains(text, "Migration plan \"Wave 1\" is copying 4 VMs") {
			t.Fatal(action+" ran during a plan copy:", code, text)
		}
	}
	// A plan waiting for its Hyper-V host may connect it during another
	// plan's copy (rule 96), but never replace a connection already held.
	if code, text := a.startVMwareAction("hvconnect"); code != 0 {
		t.Fatal("connecting a Hyper-V host no plan holds was refused during a plan copy:", text)
	}
	a.finishVMwareAction("connected", "")
	a.hvRemote.info = &hvRemoteInfo{}
	if code, text := a.startVMwareAction("hvconnect"); code == 0 || !strings.Contains(text, "Migration plan \"Wave 1\" is copying 4 VMs") {
		t.Fatal("hvconnect replaced a held Hyper-V connection during a plan copy:", code, text)
	}
	a.hvRemote.info = nil
	if a.vmwareBlocksCollectionLocked() {
		t.Fatal("a plan copy blocks a collection")
	}
	if !a.vmwareBusyLocked() || !strings.Contains(a.vmwareBusyTextLocked(), "Wave 1") {
		t.Fatal("restore and the other steps no longer wait for a plan copy")
	}
	a.state.Running = true
	if code, text := a.startVMwareActionWith("hyperv", same); code != 0 {
		t.Fatal("a Discovery read was refused during a collection:", text)
	}
	if a.vmwareBlocksCollectionLocked() {
		t.Fatal("a Discovery read blocks a collection")
	}
	if why := a.planCopyRefusalLocked(); !strings.Contains(why, "Discovery read") {
		t.Fatal("a plan copy started during a Hyper-V read:", why)
	}
	a.finishVMwareAction("connected", "")
	if code, _ := a.startVMwareAction("export"); code == 0 {
		t.Fatal("a non-read step ran during a collection")
	}
	if a.criticalOperations != 0 {
		t.Fatal("leaked critical operations:", a.criticalOperations)
	}
}

// Saving the migration plan (New migration's network map and waves, Plan
// and runbook) writes only the plan file, so a migration plan copy or
// another step never holds it back; only a Discovery read, which replaces
// the inventory the plan belongs to, does.
func TestPlanSavesWhileAnotherPlanCopies(t *testing.T) {
	a := &application{token: "plan-test"}
	a.update.appDataRoot = t.TempDir()
	inventory := vmSampleInventory()
	plan := defaultVMPlan(inventory)
	a.vmware.inventory, a.vmware.plan = inventory, &plan
	a.plans.copying = &mbClaim{Plans: []string{"Wave 1"}, Servers: []string{inventory.Server}, VMs: 1}
	body, err := json.Marshal(map[string]any{"plan": plan})
	if err != nil {
		t.Fatal(err)
	}
	save := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/api/vmware/plan", bytes.NewReader(body))
		req.Header.Set("X-App-Token", a.token)
		res := httptest.NewRecorder()
		a.handleVMwarePlan(res, req)
		return res
	}
	if res := save(); res.Code != 200 {
		t.Fatal("the plan was not saved during a plan copy:", res.Code, res.Body.String())
	}
	if _, err := os.Stat(a.vmwarePlanPath(inventory.Server)); err != nil {
		t.Fatal("the plan file was not written:", err)
	}
	a.vmware.action = "prepare"
	if res := save(); res.Code != 200 {
		t.Fatal("the plan was not saved while Prepare ran:", res.Code, res.Body.String())
	}
	a.vmware.action = "connect"
	if res := save(); res.Code != 409 || !strings.Contains(res.Body.String(), "replaces the inventory") {
		t.Fatal("the plan was saved during a Discovery read:", res.Code, res.Body.String())
	}
}
