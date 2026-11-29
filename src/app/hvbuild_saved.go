package main

import (
	"fmt"
	"strings"
	"time"
)

// hvBuildSavedPlan is one saved Build Hyper-V hosts plan as the page's
// Saved plans picker shows it: what it is for and when it was last saved,
// so plans saved under an address or an early draft's name can be told
// apart. File is the file's base name, which open and delete take.
type hvBuildSavedPlan struct {
	File    string    `json:"file"`
	Name    string    `json:"name"`
	Kind    string    `json:"kind"`
	Nodes   int       `json:"nodes"`
	SavedAt time.Time `json:"savedAt"`
	// Problem is set for a file that could not be read as a plan; it can
	// still be deleted.
	Problem string `json:"problem,omitempty"`
}

// hvBuildPlanKind says in a few words what a plan does.
func hvBuildPlanKind(plan hvBuildPlan) string {
	cluster := strings.TrimSpace(plan.Cluster.Name)
	if plan.Cluster.Enabled && plan.Cluster.Join {
		if cluster == "" {
			return "Joins an existing cluster"
		}
		return "Joins cluster " + cluster
	}
	takeIn := false
	for _, node := range plan.Nodes {
		if node.ExistingHost {
			takeIn = true
		}
	}
	switch {
	case plan.Cluster.Enabled && takeIn && cluster != "":
		return "New cluster " + cluster + " from an existing host"
	case plan.Cluster.Enabled && takeIn:
		return "New cluster from an existing host"
	case plan.Cluster.Enabled && cluster != "":
		return "New cluster " + cluster
	case plan.Cluster.Enabled:
		return "New cluster"
	case takeIn:
		return "Existing hosts, no cluster"
	}
	return "Hosts without a cluster"
}

func hvBuildSavedPlanFor(file string, plan hvBuildPlan, savedAt time.Time) hvBuildSavedPlan {
	name := strings.TrimSpace(plan.Name)
	if name == "" {
		name = file
	}
	return hvBuildSavedPlan{File: file, Name: name, Kind: hvBuildPlanKind(plan), Nodes: len(plan.Nodes), SavedAt: savedAt}
}

// hvBuildDeleteRefusal is why a saved plan cannot be deleted now, or "".
// confirm carries the plan's file name (rule 55: the page confirms in the
// chosen style, the server still checks the exact name). openFile is the
// file name of the plan that is open, or "".
func hvBuildDeleteRefusal(file, confirm string, known []string, openFile string) string {
	file = strings.TrimSpace(file)
	if file == "" {
		return "Choose a saved plan first."
	}
	found := false
	for _, name := range known {
		if name == file {
			found = true
		}
	}
	if !found {
		return "That plan was not found."
	}
	if strings.TrimSpace(confirm) != file {
		return fmt.Sprintf("Confirm deleting the saved plan %s first.", file)
	}
	if openFile != "" && strings.EqualFold(openFile, file) {
		return "That plan is open. Open or start another plan first, then delete it."
	}
	return ""
}
