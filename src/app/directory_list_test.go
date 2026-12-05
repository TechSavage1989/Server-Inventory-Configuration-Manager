package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// Windows PowerShell writes a list of one item as the item alone; every
// list of a directory read must still decode (owner on 3.5.8).
func TestDirectoryReadsAcceptSingleValuesForLists(t *testing.T) {
	raw := `{"server":"corp.example.com","dcs":{"name":"DC1","addresses":"192.0.2.10","replication":{"nc":"DC=corp","partner":"DC2"}},
"gpos":{"name":"Default Domain Policy","links":"DC=corp,DC=example,DC=com"},"sites":{"name":"Default","subnets":"192.0.2.0/24","dcs":"DC1"},
"dhcpServers":"dhcp1.corp.example.com","trusts":null,"ous":[],"admins":""}`
	var ad dxAD
	if err := json.Unmarshal([]byte(raw), &ad); err != nil {
		t.Fatal(err)
	}
	if len(ad.GPOs) != 1 || len(ad.GPOs[0].Links) != 1 || ad.GPOs[0].Links[0] != "DC=corp,DC=example,DC=com" {
		t.Fatalf("gpos %+v", ad.GPOs)
	}
	if len(ad.DCs) != 1 || len(ad.DCs[0].Addresses) != 1 || len(ad.DCs[0].Replication) != 1 {
		t.Fatalf("dcs %+v", ad.DCs)
	}
	if len(ad.Sites) != 1 || len(ad.Sites[0].Subnets) != 1 || len(ad.DHCPServers) != 1 || ad.Trusts != nil || len(ad.Admins) != 0 {
		t.Fatalf("ad %+v", ad)
	}
	ex := `{"servers":{"name":"EX1","roles":"Mailbox"},"databases":{"name":"DB1"},"acceptedDomains":{"name":"example.com"}}`
	var e dxExchange
	if err := json.Unmarshal([]byte(ex), &e); err != nil {
		t.Fatal(err)
	}
	if len(e.Servers) != 1 || len(e.Databases) != 1 || len(e.AcceptedDomains) != 1 {
		t.Fatalf("exchange %+v", e)
	}
	// A list round-trips as a JSON array.
	out, _ := json.Marshal(ad.GPOs[0])
	if !strings.Contains(string(out), `"links":["DC=corp,DC=example,DC=com"]`) {
		t.Fatalf("marshal %s", out)
	}
}

// "My current sign-in" must bind with this Windows account: PowerShell
// turns $null into "" for a .NET string argument, and an empty user name
// binds as nobody (owner on 3.5.8, a domain admin).
func TestDirectoryScriptsNeverPassNullCredentials(t *testing.T) {
	for _, name := range []string{"Read-Directory.ps1", "Set-Directory.ps1"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "DirectoryEntry($Path, $null") {
			t.Errorf("%s passes $null credentials to DirectoryEntry", name)
		}
		if !strings.Contains(string(data), "DirectoryEntry($Path)") {
			t.Errorf("%s does not bind with the current sign-in", name)
		}
	}
}
