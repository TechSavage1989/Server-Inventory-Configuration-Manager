package main

import (
	"strings"
	"testing"
	"time"
)

func srTidyInv(server, typ string, hosts []string, cluster string, vms int, at time.Time) *vmInventory {
	inv := &vmInventory{Server: server, ServerType: typ, CollectedAt: at}
	for _, h := range hosts {
		inv.Hosts = append(inv.Hosts, vmHost{Name: h})
	}
	if cluster != "" {
		inv.Clusters = append(inv.Clusters, vmCluster{Name: cluster})
	}
	for i := 0; i < vms; i++ {
		inv.VMs = append(inv.VMs, vmMachine{Name: "vm" + string(rune('a'+i))})
	}
	return inv
}

func TestStatusReportEnvironmentsReadTwiceAreReportedOnce(t *testing.T) {
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	cluster := srTidyInv("192.0.2.45", hypervServerType, []string{"HV-A.example.com", "HV-B.example.com"}, "CL01", 4, now)
	node := srTidyInv("HV-A", hypervServerType, []string{"hv-a"}, "", 2, now.Add(time.Hour))
	vc := srTidyInv("vcenter.example.com", "vCenter Server", []string{"esx01", "esx02"}, "", 3, now)
	esx := srTidyInv("esx01", "ESXi host", []string{"esx01"}, "", 1, now)
	kept, left := srEnvDedupe([]*vmInventory{node, cluster, esx, vc})
	if len(kept) != 2 || kept[0] != cluster || kept[1] != vc {
		t.Fatalf("kept %v", kept)
	}
	if len(left) != 2 || left[0] != node || left[1] != esx {
		t.Fatalf("left %v", left)
	}
	// A Hyper-V node is never folded into a VMware environment with the same host name.
	other := srTidyInv("esx01-hv", hypervServerType, []string{"esx01"}, "", 1, now)
	if kept, _ := srEnvDedupe([]*vmInventory{vc, other}); len(kept) != 2 {
		t.Fatal("different platforms must both stay")
	}
	if got := srEnvLabel(cluster); got != "Cluster CL01" {
		t.Fatalf("label %q", got)
	}
	if got := srEnvLabel(vc); got != "vCenter vcenter.example.com" {
		t.Fatalf("label %q", got)
	}
	labels := srEnvLabels([]*vmInventory{cluster, srTidyInv("192.0.2.99", hypervServerType, nil, "CL01", 0, now)})
	if labels[cluster] == "Cluster CL01" {
		t.Fatal("two environments with one name get their address added")
	}
}

func TestStatusReportTidyLeavesOutEmptyPartsAndMakesRoleBadges(t *testing.T) {
	doc := srDoc{Sections: []srSection{
		{ID: "a", Title: "Hosts", Level: 1, Group: "Cluster CL01", Blocks: []srBlock{{Kind: "table", Table: &srTable{
			Columns: []string{"Name", "Empty", "Role"}, Weights: []int{2, 1, 1},
			Rows: []srRow{{Cells: []srCell{{Text: "SQL01"}, {}, {Text: "SQL Server, none"}}}, {Cells: []srCell{{Text: "APP01"}, {}, {}}}},
		}}}},
		{ID: "b", Title: "Adapters", Level: 2, Blocks: []srBlock{{Kind: "table", Table: &srTable{Columns: []string{"Name"}, Empty: "No adapters."}}}},
		{ID: "c", Title: "Notes", Level: 1, Blocks: []srBlock{{Kind: "note", Text: " "}}},
	}}
	srTidy(&doc)
	if len(doc.Sections) != 1 {
		t.Fatalf("sections %d", len(doc.Sections))
	}
	tb := doc.Sections[0].Blocks[0].Table
	if strings.Join(tb.Columns, ",") != "Name,Role" || len(tb.Weights) != 2 {
		t.Fatalf("columns %v %v", tb.Columns, tb.Weights)
	}
	if b := tb.Rows[0].Cells[1].Badges; len(b) != 1 || b[0] != "SQL Server" {
		t.Fatalf("badges %v", b)
	}
	if strings.Join(doc.Omitted, "|") != "Cluster CL01: Adapters|Notes" {
		t.Fatalf("omitted %v", doc.Omitted)
	}
	if g := srGroups(doc); len(g) != 1 || g[0].Name != "Cluster CL01" || g[0].Sections != 1 {
		t.Fatalf("groups %v", g)
	}
	// Nothing at all to show still says so once.
	none := srDoc{Sections: []srSection{{ID: "x", Title: "Hosts", Level: 1, Blocks: []srBlock{{Kind: "table", Table: &srTable{Columns: []string{"Name"}, Empty: "Nothing read yet."}}}}}}
	srTidy(&none)
	if len(none.Sections) != 1 || none.Sections[0].Blocks[0].Text != "Nothing read yet." || len(none.Omitted) != 0 {
		t.Fatalf("empty report %+v", none)
	}
}

func TestStatusReportPageIsGroupedLikeTheDiscoveryReport(t *testing.T) {
	in := srRichInput(t)
	doc, err := srBuild(srKindAsBuilt, in)
	if err != nil {
		t.Fatal(err)
	}
	page, err := srReportHTML(doc, "9.9.9")
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	for _, want := range []string{`id="rpt-summary"`, `class="side"`, `<details class="sec"`, `class="gcard"`} {
		if !strings.Contains(html, want) {
			t.Fatalf("page lacks %s", want)
		}
	}
	for _, g := range srGroups(doc) {
		if !strings.Contains(html, `id="`+g.ID+`"`) || !strings.Contains(html, `href="#`+g.ID+`"`) {
			t.Fatalf("group %s has no page or link", g.Name)
		}
	}
	seen := map[string]bool{}
	for _, m := range strings.Split(html, ` id="`)[1:] {
		id := m[:strings.IndexByte(m, '"')]
		if seen[id] {
			t.Fatalf("id %q is used twice", id)
		}
		seen[id] = true
	}
	roles, _ := srBuild(srKindVMs, in)
	if p, _ := srReportHTML(roles, "9.9.9"); strings.Contains(srDocText(roles), "SQL") && !strings.Contains(string(p), `class="badge`) {
		t.Fatal("roles are drawn as badges")
	}
}
