package main

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestRolesComeFromWhatWindowsRunsNotTheName(t *testing.T) {
	facts := &vmPreflightRoleFacts{
		Checked:    true,
		DomainRole: 5,
		Services: []vmRoleService{
			{Name: "NTDS", State: "Running", StartMode: "Auto"},
			{Name: "DNS", State: "Running", StartMode: "Auto"},
			{Name: "MSSQL$PAYROLL", State: "Running", StartMode: "Auto"},
			{Name: "W3SVC", State: "Stopped", StartMode: "Disabled"},
			{Name: "DHCPServer", State: "Stopped", StartMode: "Manual"},
			{Name: "CertSvc", State: "Running", StartMode: "Auto"},
		},
		Shares:         preflightStrings{"NETLOGON", "SYSVOL", "Accounts", "C$"},
		SharedPrinters: preflightStrings{"Front desk"},
		RDSMode:        1,
	}
	hits := vmRolesFromFacts(facts)
	got := []string{}
	for _, hit := range hits {
		got = append(got, hit.Role)
	}
	want := "sql,dc,dns,dhcp,ca,rds,file,print"
	if strings.Join(got, ",") != want {
		t.Fatalf("roles = %v, want %s", got, want)
	}
	for _, hit := range hits {
		if hit.Evidence == "" {
			t.Fatalf("%s has no evidence", hit.Role)
		}
		if hit.Role == vmRoleFile && (strings.Contains(hit.Evidence, "NETLOGON") || !strings.Contains(hit.Evidence, "Accounts")) {
			t.Fatalf("file evidence = %q", hit.Evidence)
		}
	}
	if vmRoleHas(hits, vmRoleIIS) {
		t.Fatal("a disabled web server counted")
	}

	// A domain controller named nothing like one is found by its scan, and
	// a server named like SQL that runs no SQL Server is not.
	now := time.Now()
	dc := vmMachine{ID: "vm-1", Name: "OFFICE-01", GuestOS: "Microsoft Windows Server 2022"}
	dc.RoleScan = vmRoleScanFrom("office-01", "winrm", &vmPreflightFacts{Roles: facts}, nil, now)
	roles, why := rcRolesFor(dc, "")
	if strings.Join(roles, ",") != "sql,dc" || !strings.Contains(why, "inside Windows") {
		t.Fatalf("rcRolesFor = %v %q", roles, why)
	}
	named := vmMachine{ID: "vm-2", Name: "APPSQL01", GuestOS: "Microsoft Windows Server 2019"}
	if roles, _ := rcRolesFor(named, ""); len(roles) == 0 {
		t.Fatal("without a scan the name is still a guess for the cutover")
	}
	if badges := vmRoleBadges(named, ""); len(badges) != 0 {
		t.Fatalf("a name alone gave badges %v", badges)
	}
	named.RoleScan = vmRoleScanFrom("appsql01", "winrm", &vmPreflightFacts{Roles: &vmPreflightRoleFacts{Checked: true, DomainRole: 3, RDSMode: -1}}, nil, now)
	if roles, _ := rcRolesFor(named, ""); len(roles) != 0 {
		t.Fatalf("a scan that found nothing still gave %v", roles)
	}
	// What the operator set wins for SQL Server and DC, other roles stay.
	badges := vmRoleBadges(dc, rcRoleNone)
	if vmRoleHas(badges, vmRoleSQL) || vmRoleHas(badges, vmRoleDC) || !vmRoleHas(badges, vmRoleDNS) {
		t.Fatalf("badges with none = %v", badges)
	}
}

func TestRoleScanKeepsWhatWindowsSaidWhenItCannotBeReached(t *testing.T) {
	now := time.Now()
	good := vmRoleScanFrom("srv", "winrm", &vmPreflightFacts{Roles: &vmPreflightRoleFacts{Checked: true, Services: []vmRoleService{{Name: "MSSQLSERVER", State: "Running", StartMode: "Auto"}}}}, nil, now.Add(-30*time.Hour))
	failed := vmRoleScanFrom("srv", "winrm", nil, errors.New("WinRM cannot complete the operation"), now)
	merged := mergeRoleScan(good, failed)
	if !merged.ok() || !vmRoleHas(merged.Found, vmRoleSQL) || merged.TryError == "" || merged.TriedAt.IsZero() {
		t.Fatalf("merged = %+v", merged)
	}
	vm := vmMachine{ID: "a", Name: "srv", GuestOS: "Microsoft Windows Server 2022", PowerState: "poweredOn", GuestHostName: "srv.example.com", RoleScan: merged}
	if vmRoleDue(vm, now.Add(time.Hour)) {
		t.Fatal("tried again an hour after a failed try")
	}
	if !vmRoleDue(vm, now.Add(7*time.Hour)) {
		t.Fatal("not tried again after six hours")
	}
	vm.RoleScan = nil
	if !vmRoleDue(vm, now) {
		t.Fatal("a running Windows VM never read is not due")
	}
	vm.PowerState = "poweredOff"
	if vmRoleDue(vm, now) {
		t.Fatal("a VM that is off is due")
	}
	linux := vmMachine{Name: "web", GuestOS: "Ubuntu Linux (64-bit)", PowerState: "poweredOn", GuestHostName: "web"}
	if vmRoleDue(linux, now) {
		t.Fatal("a Linux VM is due")
	}
	inventory := &vmInventory{VMs: []vmMachine{{ID: "a", Name: "srv"}}}
	if applyRoleScans(inventory, map[string]*vmRoleScan{"a": merged}) != 1 || inventory.VMs[0].RoleScan == nil {
		t.Fatal("saved scan not applied")
	}
	if got := preflightWithRoles([]string{"dc"}); strings.Join(got, ",") != "dc,roles" {
		t.Fatalf("preflightWithRoles = %v", got)
	}
	if !strings.Contains(vmRoleScanSummary(good), "SQL Server") {
		t.Fatalf("summary = %q", vmRoleScanSummary(good))
	}
}
