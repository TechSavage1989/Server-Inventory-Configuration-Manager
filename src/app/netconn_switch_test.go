package main

import (
	"strings"
	"testing"
)

// Recorded command output for each switch operating system: a new node's
// SET team on ports 11 and 12, where port 12 lacks the live migration VLAN
// 130, and an existing node on ports 21 and 22 with 120, 130 and 200.
var swRecorded = map[string]swRaw{
	"procurve": {
		MACTable: "\x1b[1;24r\x1b[24;1H\r\n Status and Counters - Port Address Table\r\n\r\n  MAC Address   Port   VLAN\r\n  ------------- ------ ----\r\n  001b21-aa0001 11     1\r\n  001b21-aa0002 12     1\r\n  001b21-bb0001 21     1\r\n  001b21-bb0002 22     1\r\n  aabbcc-000002 Trk1   1\r\n  aabbcc-000003 Trk1   1\r\n",
		LLDP:     " LLDP Remote Devices Information\r\n\r\n  LocalPort | ChassisId                 PortId PortDescr SysName\r\n  --------- + ------------------------- ------ --------- ----------------------\r\n  47        | aa bb cc 00 00 02         47     47        CORE-SW2\r\n",
		Config: []string{`Running configuration:

; J9729A Configuration Editor; Created on release #WB.16.10.0012
hostname "CORE-SW1"
trunk 47-48 trk1 lacp
vlan 1
   name "DEFAULT_VLAN"
   untagged 1-46
   exit
vlan 120
   name "MGMT"
   tagged 11-12,21-22,Trk1
   exit
vlan 130
   name "LM"
   tagged 11,21-22,Trk1
   exit
vlan 200
   name "VMS"
   tagged 11-12,21-22,Trk1
   exit
`},
	},
	"aoscx": {
		MACTable: "MAC age-time            : 300 seconds\nNumber of MAC addresses : 4\n\nMAC Address          VLAN     Type                      Port\n--------------------------------------------------------------\n00:1b:21:aa:00:01    1        dynamic                   1/1/11\n00:1b:21:aa:00:02    1        dynamic                   1/1/12\n00:1b:21:bb:00:01    1        dynamic                   1/1/21\n00:1b:21:bb:00:02    1        dynamic                   1/1/22\n",
		LLDP:     "LLDP Neighbor Information\n=========================\n\nTotal Neighbor Entries          : 1\n\nLOCAL-PORT  CHASSIS-ID         PORT-ID            PORT-DESC    TTL      SYS-NAME\n------------------------------------------------------------------------------------\n1/1/49      aa:bb:cc:00:00:02  1/1/49             1/1/49       120      CORE-SW2\n",
		Config: []string{`Current configuration:
!
hostname CORE-SW1
vlan 1,120,130,200
interface 1/1/11
    no shutdown
    description HV-HOST02 SET-1
    vlan trunk native 1
    vlan trunk allowed 1,120,130,200
interface 1/1/12
    no shutdown
    vlan trunk native 1
    vlan trunk allowed 1,120,200
interface 1/1/21
    no shutdown
    vlan trunk native 1
    vlan trunk allowed 1,120,130,200
interface 1/1/22
    no shutdown
    vlan trunk native 1
    vlan trunk allowed 1,120,130,200
`},
	},
	"ios": {
		MACTable: "          Mac Address Table\n-------------------------------------------\n\nVlan    Mac Address       Type        Ports\n----    -----------       --------    -----\n   1    001b.21aa.0001    DYNAMIC     Gi1/0/11\n   1    001b.21aa.0002    DYNAMIC     Gi1/0/12\n   1    001b.21bb.0001    DYNAMIC     Gi1/0/21\n   1    001b.21bb.0002    DYNAMIC     Gi1/0/22\nTotal Mac Addresses for this criterion: 4\n",
		LLDP:     "Capability codes:\n    (R) Router, (B) Bridge, (T) Telephone, (C) DOCSIS Cable Device\n------------------------------------------------\nLocal Intf: Gi1/0/11\nChassis id: 001b.21aa.0005\nPort id: 001b.21aa.0001\nPort Description: SET-1\nSystem Name: HV-HOST02\n\n------------------------------------------------\nLocal Intf: Te1/1/1\nChassis id: aabb.cc00.0002\nPort id: Te1/1/1\nSystem Name: CORE-SW2\n\nTotal entries displayed: 2\n",
		Config: []string{`Building configuration...

Current configuration : 4211 bytes
!
hostname CORE-SW1
!
interface GigabitEthernet1/0/11
 description HV-HOST02 SET-1
 switchport trunk allowed vlan 120,130,200
 switchport mode trunk
!
interface GigabitEthernet1/0/12
 description HV-HOST02 SET-2
 switchport trunk allowed vlan 120,200
 switchport mode trunk
!
interface GigabitEthernet1/0/21
 switchport trunk allowed vlan 120,130
 switchport trunk allowed vlan add 200
 switchport mode trunk
!
interface GigabitEthernet1/0/22
 switchport trunk allowed vlan 120,130,200
 switchport mode trunk
!
end
`},
	},
	"os10": {
		MACTable: "VlanId        Mac Address           Type          Interface\n1             00:1b:21:aa:00:01     dynamic       ethernet1/1/11\n1             00:1b:21:aa:00:02     dynamic       ethernet1/1/12\n1             00:1b:21:bb:00:01     dynamic       ethernet1/1/21\n1             00:1b:21:bb:00:02     dynamic       ethernet1/1/22\n",
		LLDP:     "Loc PortID          Rem Host Name        Rem Port Id                    Rem Chassis Id\n--------------------------------------------------------------------------------------\nethernet1/1/11      HV-HOST02            00:1b:21:aa:00:01              00:1b:21:aa:00:01\n",
		Config: []string{`! Version 10.5.4.4
hostname CORE-SW1
!
interface ethernet1/1/11
 no shutdown
 switchport mode trunk
 switchport access vlan 1
 switchport trunk allowed vlan 120,130,200
!
interface ethernet1/1/12
 no shutdown
 switchport mode trunk
 switchport access vlan 1
 switchport trunk allowed vlan 120,200
!
interface ethernet1/1/21
 no shutdown
 switchport mode trunk
 switchport access vlan 1
 switchport trunk allowed vlan 120,130,200
!
interface ethernet1/1/22
 no shutdown
 switchport mode trunk
 switchport access vlan 1
 switchport trunk allowed vlan 120,130,200
`},
	},
	"junos": {
		MACTable: "MAC flags (S - static MAC, D - dynamic MAC, L - locally learned, P - Persistent static)\n\nEthernet switching table : 4 entries, 4 learned\nRouting instance : default-switch\n   Vlan                MAC                 MAC         Age    Logical                NH        RTR\n   name                address             flags              interface              Index     ID\n   default             00:1b:21:aa:00:01   D             -   ge-0/0/11.0            0         0\n   default             00:1b:21:aa:00:02   D             -   ge-0/0/12.0            0         0\n   default             00:1b:21:bb:00:01   D             -   ge-0/0/21.0            0         0\n   default             00:1b:21:bb:00:02   D             -   ge-0/0/22.0            0         0\n",
		LLDP:     "Local Interface    Parent Interface    Chassis Id          Port info          System Name\nge-0/0/11          -                   00:1b:21:aa:00:01   SET-1              HV-HOST02\nxe-0/2/0           ae0                 aa:bb:cc:00:00:02   xe-0/2/0           CORE-SW2\n",
		Config: []string{`set interfaces ge-0/0/11 unit 0 family ethernet-switching interface-mode trunk
set interfaces ge-0/0/11 unit 0 family ethernet-switching vlan members [ MGMT LM VMS ]
set interfaces ge-0/0/11 native-vlan-id 1
set interfaces ge-0/0/12 unit 0 family ethernet-switching interface-mode trunk
set interfaces ge-0/0/12 unit 0 family ethernet-switching vlan members MGMT
set interfaces ge-0/0/12 unit 0 family ethernet-switching vlan members VMS
set interfaces ge-0/0/12 native-vlan-id 1
set interfaces ge-0/0/21 unit 0 family ethernet-switching interface-mode trunk
set interfaces ge-0/0/21 unit 0 family ethernet-switching vlan members [ MGMT LM VMS ]
set interfaces ge-0/0/21 native-vlan-id 1
set interfaces ge-0/0/22 unit 0 family ethernet-switching interface-mode trunk
set interfaces ge-0/0/22 unit 0 family ethernet-switching vlan members [ MGMT LM VMS ]
set interfaces ge-0/0/22 native-vlan-id 1`, `set vlans default vlan-id 1
set vlans MGMT vlan-id 120
set vlans LM vlan-id 130
set vlans VMS vlan-id 200`},
	},
}

// swPortsOf is the port names of ports 11, 12, 21 and 22 per vendor.
var swPortsOf = map[string][4]string{
	"procurve": {"11", "12", "21", "22"},
	"aoscx":    {"1/1/11", "1/1/12", "1/1/21", "1/1/22"},
	"ios":      {"GigabitEthernet1/0/11", "GigabitEthernet1/0/12", "GigabitEthernet1/0/21", "GigabitEthernet1/0/22"},
	"os10":     {"ethernet1/1/11", "ethernet1/1/12", "ethernet1/1/21", "ethernet1/1/22"},
	"junos":    {"ge-0/0/11", "ge-0/0/12", "ge-0/0/21", "ge-0/0/22"},
}

func TestSwitchProfilesSendOnlyReadCommands(t *testing.T) {
	for _, v := range swVendors {
		lines := append(append([]string{}, v.Pager...), v.MACTable, v.LLDP)
		lines = append(lines, v.Config...)
		for _, line := range lines {
			if !swReadOnlyCommand(line) {
				t.Errorf("%s: %q is not a read command", v.ID, line)
			}
		}
	}
	for _, bad := range []string{"configure", "conf t", "write memory", "copy running-config startup-config", "vlan 120 tagged 12", "show run ; reload", "show run | redirect x", "set interfaces ge-0/0/1 disable", "show run\nreload", "commit", "reload"} {
		if swReadOnlyCommand(bad) {
			t.Errorf("%q must be refused", bad)
		}
	}
}

func TestSwitchRecordedOutputParsesPortsMACsAndLLDP(t *testing.T) {
	for vendor, raw := range swRecorded {
		view, err := swParse(vendor, "CORE-SW1", raw)
		if err != nil {
			t.Fatalf("%s: %v", vendor, err)
		}
		names := swPortsOf[vendor]
		p11, ok := view.Ports[names[0]]
		if !ok {
			t.Fatalf("%s: port %s missing from %v", vendor, names[0], view.Ports)
		}
		if p11.Untagged != 1 || swRangeText(p11.Tagged) != "120,130,200" || p11.AllTagged {
			t.Errorf("%s: port 11 = %s", vendor, p11.membershipText())
		}
		p12 := view.Ports[names[1]]
		if p12.Untagged != 1 || swRangeText(p12.Tagged) != "120,200" {
			t.Errorf("%s: port 12 = %s", vendor, p12.membershipText())
		}
		if p21 := view.Ports[names[2]]; swRangeText(p21.Tagged) != "120,130,200" {
			t.Errorf("%s: port 21 = %s", vendor, p21.membershipText())
		}
		found := map[string]string{}
		for _, e := range view.MACs {
			found[string(e.MAC)] = e.Port
		}
		if found["001b21aa0001"] != names[0] || found["001b21aa0002"] != names[1] {
			t.Errorf("%s: MAC table ports %v", vendor, found)
		}
		if len(view.LLDP) == 0 {
			t.Errorf("%s: no LLDP neighbour read", vendor)
		}
	}
	// ProCurve's LACP trunk membership reaches its member ports.
	view, _ := swParse("procurve", "CORE-SW1", swRecorded["procurve"])
	if p := view.Ports["47"]; p.LAG != "TRK1" || !p.taggedHas(130) {
		t.Errorf("procurve trunk member 47 = %+v", p)
	}
}

func TestSwitchMACSpellings(t *testing.T) {
	for _, s := range []string{"00:1B:21:AA:00:01", "00-1b-21-aa-00-01", "001b.21aa.0001", "001b21-aa0001", "00 1b 21 aa 00 01", "001B21AA0001"} {
		if mac, ok := swParseMAC(s); !ok || mac != "001b21aa0001" {
			t.Errorf("%q = %q, %v", s, mac, ok)
		}
	}
	if _, ok := swParseMAC("Gi1/0/11"); ok {
		t.Error("a port name is not a MAC")
	}
	if d := swMACDistance("001b21aa0005", "001b21aa0001"); d != 4 {
		t.Errorf("distance = %d", d)
	}
	if list, ok := swParseVLANList("10,20, 100-103"); !ok || swRangeText(list) != "10,20,100-103" {
		t.Errorf("list = %v", list)
	}
	if got := swPortName("ios", "Te1/1/1"); got != "TenGigabitEthernet1/1/1" {
		t.Errorf("ios port = %s", got)
	}
	if got := swPortName("junos", "ge-0/0/11.0"); got != "ge-0/0/11" {
		t.Errorf("junos port = %s", got)
	}
}

// swCheckFixture builds a plan with one new node whose SET team uses the
// adapters with MACs ...aa:00:01 and ...aa:00:02, and an existing member
// whose switch uses ...bb:00:01 and ...bb:00:02.
func swCheckFixture(snapshot swSnapshot) *hvCheckInput {
	plan := hvBuildPlan{
		Name:     "Cluster",
		Nodes:    []hvBuildNode{{Name: "HV-HOST02", Switches: map[string][]string{"SET": {"SET-1", "SET-2"}}}},
		Switches: []hvBuildSwitch{{Name: "SET", ManagementOS: true, ManagementVLAN: "120"}},
		HostNICs: []hvBuildHostNIC{{Name: "LiveMigration", Switch: "SET", VLAN: "130", Role: "livemigration"}},
		Networks: []hvBuildNetwork{{Portgroup: "VMS", Switch: "SET", VLAN: "200"}},
	}
	return &hvCheckInput{
		Plan: plan,
		Nodes: map[string]*hvCheckNode{
			"HV-HOST02": {Computer: "HV-HOST02", Reached: true, Adapters: []hvCheckNIC{{Name: "SET-1", MAC: "00-1B-21-AA-00-01"}, {Name: "SET-2", MAC: "00-1B-21-AA-00-02"}}},
			"HV-HOST01": {Computer: "HV-HOST01", Reached: true, Adapters: []hvCheckNIC{{Name: "NIC1", MAC: "00-1B-21-BB-00-01"}, {Name: "NIC2", MAC: "00-1B-21-BB-00-02"}}, Switches: []hvCheckSwitch{{Name: "SET", Adapters: []string{"NIC1", "NIC2"}}}},
		},
		Members: []string{"HV-HOST01"},
		Sources: map[string]any{"switch": snapshot},
	}
}

func TestCheck5FindsTheMissingVLANOnEverySwitchVendor(t *testing.T) {
	wantFix := map[string]string{
		"procurve": "vlan 130 tagged 12",
		"aoscx":    "vlan trunk allowed 130",
		"ios":      "switchport trunk allowed vlan add 130",
		"os10":     "switchport trunk allowed vlan 130",
		"junos":    "vlan members 130",
	}
	for vendor, raw := range swRecorded {
		view, _ := swParse(vendor, "CORE-SW1", raw)
		in := swCheckFixture(swSnapshot{Views: []swView{view}})
		results := hvRunChecks([]hvCheckDef{swCheckDef()}, in)
		if len(results) != 1 {
			t.Fatalf("%s: %d results", vendor, len(results))
		}
		r := results[0]
		if r.Status != hvCheckFail || r.Number != 5 || r.FixID != "switch-guidance" {
			t.Errorf("%s: %+v", vendor, r)
		}
		if !strings.Contains(r.Actual, "does not carry VLAN 130") || !strings.Contains(r.Actual, "team ports differ") {
			t.Errorf("%s: actual %q", vendor, r.Actual)
		}
		evidence := strings.Join(r.Evidence, "\n")
		if !strings.Contains(evidence, wantFix[vendor]) || !strings.Contains(evidence, "never changes switch configuration") {
			t.Errorf("%s: evidence lacks %q:\n%s", vendor, wantFix[vendor], evidence)
		}
	}
}

func TestCheck5PassesWhenTheTeamPortsMatch(t *testing.T) {
	raw := swRecorded["ios"]
	raw.Config = []string{strings.Replace(raw.Config[0], "switchport trunk allowed vlan 120,200\n", "switchport trunk allowed vlan 120,130,200\n", 1)}
	view, _ := swParse("ios", "CORE-SW1", raw)
	results := hvRunChecks([]hvCheckDef{swCheckDef()}, swCheckFixture(swSnapshot{Views: []swView{view}}))
	if results[0].Status != hvCheckPass || results[0].FixID != "" {
		t.Fatalf("%+v", results[0])
	}
}

func TestCheck5FailsATeamPortInALinkAggregation(t *testing.T) {
	raw := swRecorded["os10"]
	raw.Config = []string{raw.Config[0] + "\ninterface port-channel10\n switchport mode trunk\n switchport trunk allowed vlan 120,130,200\n!\ninterface ethernet1/1/12\n channel-group 10 mode active\n"}
	view, _ := swParse("os10", "CORE-SW1", raw)
	r := hvRunChecks([]hvCheckDef{swCheckDef()}, swCheckFixture(swSnapshot{Views: []swView{view}}))[0]
	if r.Status != hvCheckFail || !strings.Contains(r.Actual, "not a link aggregation") {
		t.Fatalf("%+v", r)
	}
}

func TestCheck5PrefersTheEdgePortOverAnUplink(t *testing.T) {
	edge, _ := swParse("aoscx", "SW1", swRecorded["aoscx"])
	// The second switch learned the node's MACs on its uplink with others.
	uplink := swView{Switch: "SW2", Vendor: "aoscx", Ports: map[string]swPortVLANs{"1/1/49": {Port: "1/1/49", AllTagged: true}}}
	for _, m := range []string{"001b21aa0001", "001b21aa0002", "001b21bb0001", "001b21bb0002", "aabbcc000009"} {
		uplink.MACs = append(uplink.MACs, swMACEntry{MAC: swMAC(m), Port: "1/1/49"})
	}
	loc, ok := swLocate(swSnapshot{Views: []swView{uplink, edge}}, "001b21aa0002")
	if !ok || loc.View.Switch != "SW1" || loc.Port != "1/1/12" {
		t.Fatalf("located %+v", loc)
	}
	// LLDP with a MAC a few away from the adapter's is a near match.
	view, _ := swParse("ios", "SW1", swRecorded["ios"])
	view.MACs = nil
	loc, ok = swLocate(swSnapshot{Views: []swView{view}}, "001b21aa0003")
	if !ok || loc.How != "LLDP (near MAC)" {
		t.Fatalf("near = %+v", loc)
	}
}

func TestCheck5SkipsWithoutASwitch(t *testing.T) {
	in := swCheckFixture(swSnapshot{})
	in.Sources = map[string]any{}
	in.Errors = map[string]string{"switch": "no switch is connected"}
	r := hvRunChecks([]hvCheckDef{swCheckDef()}, in)
	if len(r) != 1 || r[0].Status != hvCheckSkip {
		t.Fatalf("%+v", r)
	}
}

func swCheckDef() hvCheckDef {
	for _, d := range hvCheckCatalog() {
		if d.ID == "switch-ports" {
			return d
		}
	}
	panic("switch-ports is not registered")
}
