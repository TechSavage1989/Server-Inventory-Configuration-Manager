package main

import (
	"strings"
	"testing"
)

func TestRMMImportFindsColumnsByName(t *testing.T) {
	csv := "\xEF\xBB\xBFDevice Name,Last Check-In,IP Addresses,MAC Address,Serial Number,Device ID\n" +
		"APP01,2026-11-28 10:00:00,\"10.0.0.11, fe80::1\",00-50-56-AA-BB-11,VMware-42 10,101\n" +
		"APP01,2026-11-29 18:00:00,10.0.0.11,00:15:5D:00:00:01,VMware-42 10,202\n" +
		",,,,,\n"
	devices, columns, err := rmmParse([]byte(csv))
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 2 || strings.Join(devices[0].IPs, ",") != "10.0.0.11" || strings.Join(devices[0].MACs, ",") != "00:50:56:AA:BB:11" || devices[1].ID != "202" || devices[1].LastSeen.IsZero() {
		t.Fatalf("devices: %+v", devices)
	}
	if strings.Join(columns, "|") != "Device Name|IP Addresses|MAC Address|Serial Number|Last Check-In|Device ID" {
		t.Fatalf("columns: %v", columns)
	}
}

func TestRMMImportReadsSemicolonsAndHostNames(t *testing.T) {
	devices, _, err := rmmParse([]byte("Hostname;Last seen;LAN IP\ndb01.corp.example.com;29/11/2026;10.0.0.21\n"))
	if err != nil || len(devices) != 1 || devices[0].Hostname != "db01.corp.example.com" || strings.Join(devices[0].IPs, ",") != "10.0.0.21" {
		t.Fatalf("%+v %v", devices, err)
	}
}

func TestRMMImportRefusesAFileWithoutNames(t *testing.T) {
	for _, bad := range []string{"", "Serial,IP\nabc,10.0.0.1\n", "Name\n", "\xff\xfe"} {
		if _, _, err := rmmParse([]byte(bad)); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}
