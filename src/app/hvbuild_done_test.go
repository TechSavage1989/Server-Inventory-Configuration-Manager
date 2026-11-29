package main

import (
	"strings"
	"testing"
)

// A step whose wanted state is already true is done, never blocked: after
// Join the cluster succeeds, previewing it again lists the node as already
// a member, and only a node in another cluster is blocked.
func TestHVBuildJoinStepIsDoneForANodeAlreadyInTheCluster(t *testing.T) {
	plan := hvBuildTestPlan(t)
	plan.Cluster.Join = true
	script := hvBuildClusterScript(plan)
	for _, want := range []string{
		"Met ('Already a member: '",
		"(& $short $other.Name) -eq (& $short $clusterName)",
		"$readySkip += $node",
		"is already in another cluster, ",
		// An address is compared whole, never cut at its first dot.
		`'^\d{1,3}(\.\d{1,3}){3}$'`,
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("join script lacks %q", want)
		}
	}
	if strings.Contains(script, "Block ($node + ' is already in cluster ' + $other.Name") {
		t.Fatal("a node in the plan's own cluster is still blocked")
	}
	// The readiness check runs after membership is known and skips members.
	if strings.Index(script, "$readySkip = @()") > strings.Index(script, "foreach ($want in $readyWants)") {
		t.Fatal("membership is read after the readiness check")
	}
	if !strings.Contains(script, "if (@($readySkip) -contains $node) { continue }") {
		t.Fatal("the readiness check does not skip members")
	}
	// The prelude records Met lines in their own list.
	if !strings.Contains(hvBuildPrelude, "function Met") || !strings.Contains(hvBuildPrelude, "met = @($met)") && !strings.Contains(hvBuildEpilogue, "met = @($met)") {
		t.Fatal("Met lines are not returned")
	}
	plan.Cluster.Join = false
	created := hvBuildClusterScript(plan)
	if !strings.Contains(created, "Met ('Already a member: '") {
		t.Fatal("a created cluster's nodes are not done on a second preview")
	}
}
