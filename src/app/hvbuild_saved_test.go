package main

import (
	"strings"
	"testing"
	"time"
)

func TestHVBuildSavedPlanSaysWhatItIs(t *testing.T) {
	cases := []struct {
		plan hvBuildPlan
		want string
	}{
		{hvBuildPlan{Cluster: hvBuildCluster{Enabled: true, Join: true, Name: "HVCL01"}}, "Joins cluster HVCL01"},
		{hvBuildPlan{Cluster: hvBuildCluster{Enabled: true, Join: true}}, "Joins an existing cluster"},
		{hvBuildPlan{Cluster: hvBuildCluster{Enabled: true, Name: "HVCL02"}}, "New cluster HVCL02"},
		{hvBuildPlan{Cluster: hvBuildCluster{Enabled: true, Name: "HVCL03"}, Nodes: []hvBuildNode{{ExistingHost: true}}}, "New cluster HVCL03 from an existing host"},
		{hvBuildPlan{Nodes: []hvBuildNode{{ExistingHost: true}}}, "Existing hosts, no cluster"},
		{hvBuildPlan{Nodes: []hvBuildNode{{}}}, "Hosts without a cluster"},
	}
	for _, c := range cases {
		if got := hvBuildPlanKind(c.plan); got != c.want {
			t.Errorf("kind = %q, want %q", got, c.want)
		}
	}
	when := time.Date(2026, 11, 29, 2, 50, 0, 0, time.UTC)
	saved := hvBuildSavedPlanFor("192.0.2.33", hvBuildPlan{Nodes: []hvBuildNode{{}, {}}}, when)
	if saved.Name != "192.0.2.33" || saved.File != "192.0.2.33" || saved.Nodes != 2 || !saved.SavedAt.Equal(when) {
		t.Fatalf("saved plan = %+v", saved)
	}
}

func TestHVBuildDeleteNeedsTheExactPlanAndNeverTheOpenOne(t *testing.T) {
	known := []string{"Join HVCL01", "192.0.2.33"}
	if r := hvBuildDeleteRefusal("192.0.2.33", "192.0.2.33", known, "Join HVCL01"); r != "" {
		t.Fatalf("refused: %s", r)
	}
	for name, r := range map[string]string{
		"no name":       hvBuildDeleteRefusal("", "", known, ""),
		"unknown":       hvBuildDeleteRefusal("Other", "Other", known, ""),
		"path":          hvBuildDeleteRefusal(`..\settings`, `..\settings`, known, ""),
		"no confirm":    hvBuildDeleteRefusal("192.0.2.33", "", known, ""),
		"wrong confirm": hvBuildDeleteRefusal("192.0.2.33", "Join HVCL01", known, ""),
		"open plan":     hvBuildDeleteRefusal("Join HVCL01", "Join HVCL01", known, "join hvcl01"),
	} {
		if r == "" {
			t.Errorf("%s: not refused", name)
		}
	}
	if r := hvBuildDeleteRefusal("Join HVCL01", "Join HVCL01", known, "Join HVCL01"); !strings.Contains(r, "open") {
		t.Fatalf("open plan refusal = %q", r)
	}
}
