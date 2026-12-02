package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCleanupProblemSaysWhatTheRoundLeft(t *testing.T) {
	if got := vmCleanupProblem(0, 0, false, nil, nil); got != "" {
		t.Fatalf("a clean VM: %q", got)
	}
	left := vmCleanupProblem(1, 0, false, nil, errors.New("the operation timed out."))
	if !strings.Contains(left, "replication snapshot is still on the VM") || !strings.Contains(left, "the operation timed out)") || strings.Contains(left, "..") {
		t.Fatalf("our snapshot left: %q", left)
	}
	if got := vmCleanupProblem(0, 0, true, nil, nil); !strings.Contains(got, "need consolidation") || !strings.Contains(got, "snapshot chain") {
		t.Fatalf("consolidation needed: %q", got)
	}
	delta := vmCleanupProblem(0, 0, false, []string{"Hard disk 1 ([DS1] SQL01/SQL01-000001.vmdk)"}, nil)
	if !strings.Contains(delta, "Hard disk 1") || !strings.Contains(delta, "snapshot chain") || !strings.HasSuffix(delta, vmConsolidateHint) {
		t.Fatalf("a delta with no snapshot: %q", delta)
	}
	// A snapshot someone else took explains a delta; only consolidation then
	// counts.
	if got := vmCleanupProblem(0, 1, false, []string{"Hard disk 1 (x-000001.vmdk)"}, nil); got != "" {
		t.Fatalf("another snapshot's delta: %q", got)
	}
}

// cleanupTarget reports a clean-up problem for the rounds asked.
type cleanupTarget struct {
	*rcFullReadTarget
	problem string
}

func (f *cleanupTarget) Round(ctx context.Context, plan *mbPlan, vm *mbVM, cutover bool, throttle *vmThrottle, progress func(string, vmCopyProgress), log func(string)) (*vmMoveResult, error) {
	result, err := f.rcFullReadTarget.Round(ctx, plan, vm, cutover, throttle, progress, log)
	if report := vmCleanupReportFrom(ctx); report != nil {
		report(f.problem)
	}
	return result, err
}

func TestPlanVMNeedsAttentionWhenARoundLeavesASnapshotChain(t *testing.T) {
	target := &cleanupTarget{rcFullReadTarget: &rcFullReadTarget{mbFakeTarget: &mbFakeTarget{}}}
	runner := newMBRunner(filepath.Join(t.TempDir(), "plans.json"), target)
	now := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	runner.now = func() time.Time { return now }
	if err := runner.Load(); err != nil {
		t.Fatal(err)
	}
	runner.Create("P", "vc", mbSettings{SyncMinutes: 5, Concurrency: 1}, mbVMs("app01"))
	target.problem = vmCleanupProblem(0, 0, true, nil, nil)
	runner.Sweep()
	vm := runner.plans[0].VMs[0]
	if vm.Attention == "" || vm.CBTUntrusted != rcUntrustedAfterCleanup || vm.State != mbReady {
		t.Fatalf("a round that left a chain: attention %q, untrusted %q, state %s", vm.Attention, vm.CBTUntrusted, vm.State)
	}
	views, _, _ := runner.View()
	rows, _ := asBuild(asInput{Plans: views, Now: now})
	found := false
	for _, row := range rows {
		if row.Kind == "plan" && row.Attention != "" && strings.HasPrefix(row.Reason, "Needs attention: ") {
			found = true
		}
	}
	if !found {
		t.Fatalf("All jobs and servers must say the VM needs attention: %+v", rows)
	}
	// The next round reads every block, and a clean one clears both.
	target.problem = ""
	now = now.Add(time.Hour)
	runner.Sweep()
	if why := target.last("app01"); why != rcUntrustedAfterCleanup {
		t.Fatalf("the round after must read every block, got %q", why)
	}
	vm = runner.plans[0].VMs[0]
	if vm.Attention != "" || vm.CBTUntrusted != "" {
		t.Fatalf("a clean round must clear it: %q %q", vm.Attention, vm.CBTUntrusted)
	}
}
