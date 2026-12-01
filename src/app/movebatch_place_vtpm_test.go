package main

import (
	"strings"
	"testing"
	"time"
)

// DESK2107VM1's case: HV-HOST02 holds certificates HV-HOST01 lacks, so a
// VM with a virtual TPM made there could not fail over; it starts on
// HV-HOST01, whose certificates HV-HOST02 also holds.
func TestPlacementStartsAVirtualTPMVMWhereEveryNodeHoldsItsCertificates(t *testing.T) {
	nodes := mbRoomNodes()
	nodes[1].AvailableMB = 64 * 1024
	nodes[0].Guardians, nodes[0].GuardiansRead = []string{"aa11", "bb22"}, true
	nodes[1].Guardians, nodes[1].GuardiansRead = []string{"AA11", "BB22", "CC33", "DD44"}, true
	in := mbPlaceInput{Planned: "HV-HOST02", CanMove: true, NeedMB: 8 * 1024, VTPM: true, Nodes: nodes}
	p := mbDecidePlacement("DESK2107VM1", "", in, time.Now())
	if p.Chosen != "HV-HOST01" || len(p.Others) != 0 {
		t.Fatalf("%+v", p)
	}
	for _, want := range []string{"HV-HOST02 is skipped", "HV-HOST01 does not", "Copy Shielded VM local certificates"} {
		if !strings.Contains(p.Detail, want) {
			t.Fatalf("detail %q lacks %q", p.Detail, want)
		}
	}
	// Pinned to the node others cannot follow: refused with the fix.
	p = mbDecidePlacement("DESK2107VM1", "HV-HOST02", in, time.Now())
	if p.Chosen != "" || !strings.Contains(p.Why, "virtual TPM") || !strings.Contains(p.Why, "Copy Shielded VM local certificates") || len(p.Others) != 1 {
		t.Fatalf("%+v", p)
	}
	// Without a virtual TPM nothing changes.
	in.VTPM = false
	if p := mbDecidePlacement("DESK2107VM1", "", in, time.Now()); p.Chosen != "HV-HOST02" {
		t.Fatalf("%+v", p)
	}
	// Both nodes hold the same certificates: the planned node is used.
	in.VTPM = true
	in.Nodes[0].Guardians = []string{"AA:11", "BB22", "CC33", "dd44"}
	if p := mbDecidePlacement("DESK2107VM1", "", in, time.Now()); p.Chosen != "HV-HOST02" || len(p.Others) != 1 {
		t.Fatalf("%+v", p)
	}
}

// No node that could follow: nothing starts and the reason says how to fix
// it; a node with no certificates yet is never chosen in a cluster, and
// Start with less memory is not offered on a skipped node.
func TestPlacementRefusesAVirtualTPMVMWhenNoNodeCanFollow(t *testing.T) {
	nodes := mbRoomNodes()
	nodes[0].Guardians, nodes[0].GuardiansRead = []string{"AA11"}, true
	nodes[1].Guardians, nodes[1].GuardiansRead = []string{"BB22"}, true
	nodes[1].AvailableMB = 64 * 1024
	in := mbPlaceInput{Planned: "HV-HOST02", CanMove: true, NeedMB: 8 * 1024, VTPM: true, Nodes: nodes}
	p := mbDecidePlacement("VM1", "", in, time.Now())
	if p.Chosen != "" || !strings.Contains(p.Why, "virtual TPM") || !strings.Contains(p.Why, "nothing was changed") || p.FitMB != 0 {
		t.Fatalf("%+v", p)
	}
	in.Nodes[0].Guardians = nil
	in.Nodes[1].Guardians = []string{"AA11"}
	if why := mbVTPMProblemFor(mbVTPMProblems(in), "HV-HOST01"); !strings.Contains(why, "no Shielded VM local certificates yet") {
		t.Fatalf("%q", why)
	}
	// A node whose store could not be read is not judged, and one node
	// alone is never skipped.
	in.Nodes[0].GuardiansRead = false
	if p := mbDecidePlacement("VM1", "", in, time.Now()); p.Chosen != "HV-HOST02" {
		t.Fatalf("%+v", p)
	}
	in.Nodes = in.Nodes[1:]
	in.Nodes[0].Guardians = nil
	if p := mbDecidePlacement("VM1", "", in, time.Now()); p.Chosen != "HV-HOST02" {
		t.Fatalf("%+v", p)
	}
}
