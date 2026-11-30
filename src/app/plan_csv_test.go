package main

import (
	"strings"
	"testing"
)

func mbCSVInventory() *vmInventory {
	ready := []vmReadiness{{Target: "hyperv", Status: "ready"}}
	return &vmInventory{Server: "vc01.example.com", VMs: []vmMachine{
		{ID: "vm-1", Name: "APP01", Datacenter: "DC1", GuestHostName: "app01.example.com", Readiness: ready},
		{ID: "vm-2", Name: "SQL01", Datacenter: "DC1", Readiness: ready},
		{ID: "vm-3", Name: "WEB01", Datacenter: "DC1", Readiness: ready},
		{ID: "vm-4", Name: "WEB01", Datacenter: "DC2", Readiness: ready},
		{ID: "vm-5", Name: "Win2022-Template", Template: true, Readiness: ready},
		{ID: "vm-6", Name: "vCLS-1234", Readiness: []vmReadiness{{Target: "hyperv", Status: "skip"}}},
		{ID: "vm-7", Name: "LEGACY01", Readiness: []vmReadiness{{Target: "hyperv", Status: "blocked", Findings: []vmFinding{{Severity: vmSeverityBlocker, Message: "An RDM disk."}}}}},
		{ID: "vm-8", Name: "FILE01 - MIGRATED", Readiness: ready},
		{ID: "vm-9", Name: "PRINT01", Readiness: ready},
		{ID: "vm-10", Name: "DESK01", Readiness: ready},
	}}
}

func TestPlanCSVChecksEveryRowAndSkipsBadOnesWithTheReason(t *testing.T) {
	csvText := "\ufeffVM Name;Wave;Copy method\r\n" +
		"app01;1;live\r\n" + // by name, any case
		"SQL01;wave 2;at cutover\r\n" +
		"\r\n" + // blank line ignored
		"WEB01;1;\r\n" + // two VMs with this name
		"Win2022-Template;1;\r\n" +
		"vCLS-1234;1;\r\n" +
		"LEGACY01;1;\r\n" +
		"FILE01 - MIGRATED;1;\r\n" +
		"PRINT01;1;\r\n" + // already in a plan
		"NOPE01;1;\r\n" +
		"APP01;3;\r\n" + // listed again
		"DESK01;x;\r\n" +
		"DESK01;1;sometimes\r\n" +
		";2;\r\n"
	result, err := mbPlanCSV([]byte(csvText), mbCSVInventory(), map[string]string{"vm-9": "Wave 1"})
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		name, reason string
		ok           bool
	}{
		{"APP01", "", true},
		{"SQL01", "", true},
		{"WEB01", "2 VMs answer", false},
		{"Win2022-Template", "template", false},
		{"vCLS-1234", "system VM", false},
		{"LEGACY01", "Blocked: An RDM disk.", false},
		{"FILE01 - MIGRATED", "already moved", false},
		{"PRINT01", "plan Wave 1", false},
		{"NOPE01", "Not in the inventory of vc01.example.com", false},
		{"APP01", "line 2 already", false},
		{"DESK01", "not a number", false},
		{"DESK01", "not live or at cutover", false},
		{"", "No VM name", false},
	}
	if len(result.Rows) != len(want) {
		t.Fatalf("rows %+v", result.Rows)
	}
	for i, w := range want {
		row := result.Rows[i]
		if row.Name != w.name || row.OK != w.ok || !strings.Contains(row.Reason, w.reason) {
			t.Errorf("row %d: %+v, want %+v", i, row, w)
		}
	}
	if result.Rows[0].ID != "vm-1" || result.Rows[0].Wave != 1 || result.Rows[0].Method != "" {
		t.Fatalf("first row %+v", result.Rows[0])
	}
	if result.Rows[1].Wave != 2 || result.Rows[1].Method != mbMethodOffline || result.Rows[1].Line != 3 {
		t.Fatalf("second row %+v", result.Rows[1])
	}
	if result.Taken != 2 || result.Skipped != 11 || strings.Join(result.Columns, ",") != "name,wave,method" {
		t.Fatalf("counts %d %d %v", result.Taken, result.Skipped, result.Columns)
	}

	// No header: one name per line; the guest host name finds a VM too.
	result, err = mbPlanCSV([]byte("app01\nDESK01,4\n"), mbCSVInventory(), nil)
	if err != nil || result.Taken != 2 || result.Rows[1].Wave != 4 {
		t.Fatalf("plain list %+v %v", result, err)
	}
	// UTF-16 from Excel's "Unicode text", tab separated.
	utf16 := []byte{0xFF, 0xFE}
	for _, r := range "Server\tWave\nSQL01\t2\n" {
		utf16 = append(utf16, byte(r), 0)
	}
	result, err = mbPlanCSV(utf16, mbCSVInventory(), nil)
	if err != nil || result.Taken != 1 || result.Rows[0].Wave != 2 {
		t.Fatalf("utf-16 %+v %v", result, err)
	}
	// A header with no name column, an empty list and no inventory are refused.
	for _, bad := range []string{"Wave,Method\n1,live\n", "\n\n"} {
		if _, err := mbPlanCSV([]byte(bad), mbCSVInventory(), nil); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	if _, err := mbPlanCSV([]byte("APP01\n"), nil, nil); err == nil {
		t.Fatal("accepted a list with no inventory")
	}
	if _, err := mbPlanCSV([]byte(strings.Repeat("APP01\n", mbCSVMaxRows+5)), mbCSVInventory(), nil); err == nil {
		t.Fatal("accepted too many rows")
	}
}

func TestMigrationTemplateRoundTripsAndRefusesSecrets(t *testing.T) {
	p := migrationProfile{Name: "Contoso", CopyRoot: `D:\Hyper-V\Copies`, SyncMinutes: 30, Concurrency: 3,
		Options:    migrationProfileOptions{KeepMAC: true, FixUp: true},
		NetworkMap: []vmNetworkMap{{Source: "VM Network", TargetName: "External", TargetVLAN: "120"}}}
	data, err := encodeMigrationTemplate(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), migrationTemplateV) {
		t.Fatalf("template %s", data)
	}
	back, err := decodeMigrationTemplate(data)
	if err != nil || back.Name != "Contoso" || back.CopyRoot != p.CopyRoot || len(back.NetworkMap) != 1 || !back.Options.FixUp {
		t.Fatalf("decoded %+v %v", back, err)
	}
	for _, bad := range []string{
		`{"format":"other","schema":1,"profile":{"name":"x"}}`,
		`{"format":"simm-migration-template","schema":2,"profile":{"name":"x"}}`,
		`{"format":"simm-migration-template","schema":1,"profile":{"name":"x","password":"hunter2"}}`,
		`{"format":"simm-migration-template","schema":1,"profile":{"name":"x","copyRoot":"relative\\path"}}`,
		`not json`,
	} {
		if _, err := decodeMigrationTemplate([]byte(bad)); err == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
	list := []migrationProfile{{Name: "Contoso"}, {Name: "Contoso (2)"}}
	if got := migrationTemplateName(list, "Contoso"); got != "Contoso (3)" {
		t.Fatalf("name %q", got)
	}
	if got := migrationTemplateName(list, "Fabrikam"); got != "Fabrikam" {
		t.Fatalf("name %q", got)
	}
	long := strings.Repeat("a", migrationProfileName)
	if got := migrationTemplateName([]migrationProfile{{Name: long}}, long); len(got) != migrationProfileName || !strings.HasSuffix(got, " (2)") {
		t.Fatalf("long name %q", got)
	}
}
