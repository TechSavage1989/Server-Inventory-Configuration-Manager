//go:build windows

package main

import (
	"context"
	"path/filepath"
	"strings"
)

// AfterAdopt runs the after-cutover steps for a VM a cutover made but could
// not finish (movebatch_adopt.go): the same steps Create runs after a
// successful creation, with the VM as it is now. node is the cluster node
// it is on when that is not the plan's host ("" when it is). running is
// what the host reported just now: a VM already running is fixed up even
// when the plan was set not to start new VMs.
func (t *mbHostTarget) AfterAdopt(ctx context.Context, plan *mbPlan, vm *mbVM, id, node string, running bool, log func(string)) []string {
	a := t.a
	_, m, err := t.machine(plan, vm)
	if err != nil {
		log("The after-cutover steps did not run: " + err.Error() + ".")
		return []string{"The after-cutover steps did not run: " + err.Error() + ". Use Prepare and fix up."}
	}
	host := node
	if mbRemote(plan) && host == "" {
		host = plan.Settings.Node
	}
	if !mbRemote(plan) && node != "" {
		log("The new VM runs on " + node + ", not on this host, so the automatic fix-up cannot reach it here; use Prepare and fix up if it does not start.")
		host = ""
	}
	folder := filepath.Join(a.vmwareRoot(), safeName(strings.ToLower(plan.Server)), "Move")
	a.mu.Lock()
	connect := a.vmware.connectFor(plan.Server)
	a.mu.Unlock()
	// A checkpoint the cutover took before its failed start is recorded
	// now, so it is removed like any other (never left behind).
	a.tcAdoptOn(ctx, host, id, vm.Name, log)
	a.cxBeginAfterCutover(plan, m, id, host, folder)
	own := mbSettingsFor(plan.Settings, vm)
	return a.afterCutover(ctx, m, id, host, running, own.DisconnectSource, own.KeepSourceName, own.FixUp, connect, folder, plan.Name, log)
}
