package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCustomerStoreLabelsPlansAgentsAndServers(t *testing.T) {
	dir := t.TempDir()
	store := newCustomerStore(dir)
	name, err := store.Set([]customerTarget{{Kind: customerKindServer, ID: "VC01.example.com"}, {Kind: customerKindAgent, ID: "a1"}}, "  Contoso  ")
	if err != nil || name != "Contoso" {
		t.Fatalf("set = %q, %v", name, err)
	}
	// A different spelling joins the existing customer.
	if name, err = store.Set([]customerTarget{{Kind: customerKindPlan, ID: "p2"}}, "contoso"); err != nil || name != "Contoso" {
		t.Fatalf("respelled = %q, %v", name, err)
	}
	if _, err := store.Set([]customerTarget{{Kind: "vm", ID: "x"}}, "Fabrikam"); err == nil {
		t.Fatal("a VM took a label of its own")
	}
	again := newCustomerStore(dir).Snapshot()
	if again.ForServer("vc01.EXAMPLE.com") != "Contoso" || again.ForAgent("a1") != "Contoso" || again.ForPlan("p2", "") != "Contoso" {
		t.Fatalf("not kept: %+v", again)
	}
	// A plan without its own label takes its server's.
	if again.ForPlan("p9", "vc01.example.com") != "Contoso" || again.ForPlan("p9", "other") != "" {
		t.Fatal("plan fallback")
	}
	if names := again.Names(); len(names) != 1 || names[0] != "Contoso" {
		t.Fatalf("names = %v", names)
	}
	if _, err := store.Set([]customerTarget{{Kind: customerKindAgent, ID: "a1"}}, ""); err != nil {
		t.Fatal(err)
	}
	if newCustomerStore(dir).Snapshot().ForAgent("a1") != "" {
		t.Fatal("clearing kept the label")
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "customers.json"))
	if len(raw) == 0 {
		t.Fatal("nothing saved")
	}
	if tk, ok := parseCustomerTagKey("plan:p1"); !ok || tk.Kind != customerKindPlan || tk.ID != "p1" {
		t.Fatal("tag key")
	}
	if _, ok := parseCustomerTagKey("vm:1"); ok {
		t.Fatal("vm key accepted")
	}
}

func TestAllServersGroupsRowsByCustomerWithTheWorstState(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	tags := newCustomerTags()
	tags.Servers["vc01"] = "Contoso"
	tags.Agents["agent1"] = "Fabrikam"
	in := asInput{Now: now, Customers: tags,
		Inventory: &vmInventory{Server: "VC01", VMs: []vmMachine{{ID: "vm-1", Name: "APP01", PowerState: "poweredOn"}, {ID: "vm-2", Name: "APP02"}}},
		Plans:     []mbPlanView{{ID: "plan1", Name: "Wave", Server: "vc01", VMs: []mbVMView{{mbVM: mbVM{ID: "vm-3", Name: "DB01", State: mbFailed, Error: "copy failed"}}}}},
		Agents:    []replAgentRow{{ID: "agent1", Name: "FS01", Address: "fs01:44390"}},
	}
	rows, summary := asBuild(in)
	byName := map[string]asRow{}
	for _, r := range rows {
		byName[r.Name] = r
	}
	if byName["DB01"].Customer != "Contoso" || byName["DB01"].CustomerTag != "plan:plan1" {
		t.Fatalf("plan row %+v", byName["DB01"])
	}
	if byName["APP01"].Customer != "Contoso" || byName["APP01"].CustomerTag != "server:VC01" {
		t.Fatalf("vm row %+v", byName["APP01"])
	}
	if byName["FS01"].Customer != "Fabrikam" || byName["FS01"].CustomerTag != "agent:agent1" {
		t.Fatalf("agent row %+v", byName["FS01"])
	}
	if len(summary.Customers) != 2 {
		t.Fatalf("customers %+v", summary.Customers)
	}
	c := summary.Customers[0]
	if c.Name != "Contoso" || c.Total != 3 || c.Worst != asFailed || c.WorstN != 1 || c.WorstText != "Failed" {
		t.Fatalf("contoso %+v", c)
	}
	if f := summary.Customers[1]; f.Name != "Fabrikam" || f.Worst != asUnreachable {
		t.Fatalf("fabrikam %+v", f)
	}
	// No labels: no customer summary at all.
	in.Customers = customerTags{}
	if _, s := asBuild(in); s.Customers != nil {
		t.Fatalf("summary without labels: %+v", s.Customers)
	}
}

func TestStatusReportKeepsOneCustomerAndIsSelfContained(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	rows := []asRow{
		{Name: "APP01", State: asInSync, StateText: asStateText[asInSync], Customer: "Contoso", Method: "Migration plan"},
		{Name: "<b>DB01</b>", State: asFailed, StateText: asStateText[asFailed], Customer: "contoso", Reason: "copy failed", Method: "Migration plan"},
		{Name: "FS01", State: asSeeding, StateText: asStateText[asSeeding], Customer: "Fabrikam"},
		{Name: "WEB09", State: asNotConfigured, StateText: asStateText[asNotConfigured]},
	}
	m := asReportBuild(rows, "CONTOSO", now)
	if len(m.Rows) != 2 || m.Rows[0].State != asFailed || m.Title != "Status of Contoso" {
		t.Fatalf("model %+v", m)
	}
	page, err := asReportHTML(m)
	if err != nil {
		t.Fatal(err)
	}
	text := string(page)
	for _, bad := range []string{"<script", "http://", "https://", "<b>DB01"} {
		if strings.Contains(text, bad) {
			t.Fatalf("report holds %q", bad)
		}
	}
	if !strings.Contains(text, "&lt;b&gt;DB01") || strings.Contains(text, "FS01") {
		t.Fatal("rows not escaped or not filtered")
	}
	if all := asReportBuild(rows, "", now); len(all.Rows) != 4 || len(all.Customers) != 3 {
		t.Fatalf("all %+v", all)
	}
	if none := asReportBuild(rows, asCustomerNone, now); len(none.Rows) != 1 || none.Rows[0].Name != "WEB09" {
		t.Fatalf("none %+v", none.Rows)
	}
	if name := asReportFileName(`Con/toso: "A"`, now); strings.ContainsAny(name, `/:"\ `) {
		t.Fatalf("file name %q", name)
	}
}
