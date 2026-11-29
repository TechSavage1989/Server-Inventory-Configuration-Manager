package main

// Switch read-only connector (2026-11-29, owner spec "Built-in verification",
// capability 4 and check 5). The application signs in to a physical switch
// over SSH and runs only the "show" commands of that vendor's profile below:
// the MAC address table, LLDP neighbours and the running configuration, from
// which each port's untagged and tagged VLANs are worked out. It never enters
// configuration mode and never sends a command that is not in the profile
// (swReadOnlyCommand). When a port is wrong it shows the exact commands for
// the operator to run on the switch (swFixCommands); it never runs them.

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// swVendor is one switch operating system the connector reads.
type swVendor struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	// Pager turns the pager off for this session only (nothing is saved).
	Pager []string `json:"-"`
	// MACTable, LLDP and Config are the read commands, in order.
	MACTable string   `json:"-"`
	LLDP     string   `json:"-"`
	Config   []string `json:"-"`
}

var swVendors = []swVendor{
	{ID: "procurve", Label: "HPE Aruba ProCurve / ArubaOS-Switch", Pager: []string{"no page"}, MACTable: "show mac-address", LLDP: "show lldp info remote-device", Config: []string{"show running-config"}},
	{ID: "aoscx", Label: "HPE Aruba AOS-CX", Pager: []string{"no page"}, MACTable: "show mac-address-table", LLDP: "show lldp neighbor-info", Config: []string{"show running-config"}},
	{ID: "ios", Label: "Cisco IOS / IOS-XE", Pager: []string{"terminal length 0"}, MACTable: "show mac address-table", LLDP: "show lldp neighbors detail", Config: []string{"show running-config"}},
	{ID: "os10", Label: "Dell EMC SmartFabric OS10", Pager: []string{"terminal length 0"}, MACTable: "show mac address-table", LLDP: "show lldp neighbors", Config: []string{"show running-configuration"}},
	{ID: "junos", Label: "Juniper Junos", Pager: []string{"set cli screen-length 0"}, MACTable: "show ethernet-switching table | no-more", LLDP: "show lldp neighbors | no-more", Config: []string{"show configuration interfaces | display set | no-more", "show configuration vlans | display set | no-more"}},
}

func swVendorByID(id string) (swVendor, bool) {
	for _, v := range swVendors {
		if v.ID == id {
			return v, true
		}
	}
	return swVendor{}, false
}

// swReadOnlyCommand reports whether a line may be sent to a switch: a show
// command of a profile, or a pager setting that lasts only for the session
// ("set cli screen-length" on Junos is an operational-mode setting of the
// CLI session, not configuration).
func swReadOnlyCommand(line string) bool {
	l := strings.ToLower(strings.TrimSpace(line))
	if l == "" {
		return true
	}
	for _, bad := range []string{";", "\n", "\r", "&&"} {
		if strings.Contains(l, bad) {
			return false
		}
	}
	switch l {
	case "no page", "terminal length 0", "set cli screen-length 0":
		return true
	}
	if !strings.HasPrefix(l, "show ") {
		return false
	}
	// Pipes only to the read-only filters the profiles use.
	parts := strings.Split(l, "|")
	for _, p := range parts[1:] {
		p = strings.TrimSpace(p)
		if p != "no-more" && p != "display set" {
			return false
		}
	}
	return true
}

// swMAC is a MAC address as 12 lower-case hex digits.
type swMAC string

var swMACPattern = regexp.MustCompile(`(?i)\b(?:[0-9a-f]{2}[:\- ]){5}[0-9a-f]{2}\b|\b[0-9a-f]{4}\.[0-9a-f]{4}\.[0-9a-f]{4}\b|\b[0-9a-f]{6}-[0-9a-f]{6}\b`)

// swParseMAC reads any common MAC spelling: aa:bb:cc:dd:ee:ff, aa-bb-...,
// aabb.ccdd.eeff (Cisco), aabbcc-ddeeff (ProCurve), "aa bb cc dd ee ff".
func swParseMAC(text string) (swMAC, bool) {
	hex := strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'f':
			return r
		case r >= 'A' && r <= 'F':
			return r + 32
		case r == ':' || r == '-' || r == '.' || r == ' ':
			return -1
		}
		return '!'
	}, strings.TrimSpace(text))
	if len(hex) != 12 || strings.Contains(hex, "!") {
		return "", false
	}
	return swMAC(hex), true
}

func (m swMAC) String() string {
	if len(m) != 12 {
		return string(m)
	}
	s := string(m)
	return strings.ToUpper(s[0:2] + "-" + s[2:4] + "-" + s[4:6] + "-" + s[6:8] + "-" + s[8:10] + "-" + s[10:12])
}

// swMACDistance is how far apart two MACs of the same vendor prefix are, or
// -1. Some adapters advertise LLDP with a MAC a few above or below their
// own (their management or port MAC), so a near match is shown as such.
func swMACDistance(a, b swMAC) int {
	if len(a) != 12 || len(b) != 12 || a[:6] != b[:6] {
		return -1
	}
	x, err1 := strconv.ParseUint(string(a[6:]), 16, 32)
	y, err2 := strconv.ParseUint(string(b[6:]), 16, 32)
	if err1 != nil || err2 != nil {
		return -1
	}
	if x > y {
		return int(x - y)
	}
	return int(y - x)
}

// swMACNear is the largest LLDP MAC offset accepted as the same adapter.
const swMACNear = 8

type swMACEntry struct {
	MAC  swMAC  `json:"mac"`
	VLAN int    `json:"vlan"`
	Port string `json:"port"`
}

type swLLDPEntry struct {
	Port    string  `json:"port"`
	Chassis swMAC   `json:"chassis,omitempty"`
	PortMAC swMAC   `json:"portMac,omitempty"`
	MACs    []swMAC `json:"macs"`
	System  string  `json:"system,omitempty"`
	PortID  string  `json:"portId,omitempty"`
}

// swPortVLANs is one switch port's VLAN membership as configured.
type swPortVLANs struct {
	Port string `json:"port"`
	// Untagged is the access or native VLAN, 0 when none.
	Untagged int `json:"untagged"`
	// Tagged lists the tagged VLANs; AllTagged means "all" (a Cisco or
	// AOS-CX trunk without an allowed list).
	Tagged    []int `json:"tagged"`
	AllTagged bool  `json:"allTagged,omitempty"`
	// LAG is the link aggregation the port belongs to (port-channel,
	// trunk, lag or ae), "" when none.
	LAG    string `json:"lag,omitempty"`
	Mode   string `json:"mode,omitempty"`
	MTU    int    `json:"mtu,omitempty"`
	Descr  string `json:"description,omitempty"`
	Shut   bool   `json:"shutdown,omitempty"`
	Source string `json:"-"`
}

func (p swPortVLANs) carries(vlan int) bool {
	if vlan <= 0 {
		return false
	}
	if p.Untagged == vlan {
		return true
	}
	return p.taggedHas(vlan)
}

func (p swPortVLANs) taggedHas(vlan int) bool {
	if p.AllTagged {
		return true
	}
	for _, t := range p.Tagged {
		if t == vlan {
			return true
		}
	}
	return false
}

// swMembershipText is a port's membership as one line.
func (p swPortVLANs) membershipText() string {
	parts := []string{}
	if p.Untagged > 0 {
		parts = append(parts, fmt.Sprintf("untagged %d", p.Untagged))
	} else {
		parts = append(parts, "no untagged VLAN")
	}
	switch {
	case p.AllTagged:
		parts = append(parts, "tagged all")
	case len(p.Tagged) > 0:
		parts = append(parts, "tagged "+swRangeText(p.Tagged))
	default:
		parts = append(parts, "nothing tagged")
	}
	if p.LAG != "" {
		parts = append(parts, "in "+p.LAG)
	}
	return strings.Join(parts, ", ")
}

func (p swPortVLANs) sameMembership(q swPortVLANs) bool {
	if p.Untagged != q.Untagged || p.AllTagged != q.AllTagged {
		return false
	}
	if p.AllTagged {
		return true
	}
	return swRangeText(p.Tagged) == swRangeText(q.Tagged)
}

// swRangeText writes VLANs as 10,20,100-110.
func swRangeText(vlans []int) string {
	v := swUniqueSorted(vlans)
	out := []string{}
	for i := 0; i < len(v); {
		j := i
		for j+1 < len(v) && v[j+1] == v[j]+1 {
			j++
		}
		if j > i {
			out = append(out, fmt.Sprintf("%d-%d", v[i], v[j]))
		} else {
			out = append(out, strconv.Itoa(v[i]))
		}
		i = j + 1
	}
	return strings.Join(out, ",")
}

func swUniqueSorted(v []int) []int {
	seen := map[int]bool{}
	out := []int{}
	for _, x := range v {
		if x > 0 && x < 4095 && !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	sort.Ints(out)
	return out
}

// swParseVLANList reads 10,20,100-110 (also with spaces or "to").
func swParseVLANList(text string) ([]int, bool) {
	text = strings.NewReplacer(" to ", "-", " ", ",", "[", "", "]", "").Replace(strings.TrimSpace(text))
	out := []int{}
	for _, part := range strings.Split(text, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if lo, hi, ok := strings.Cut(part, "-"); ok {
			a, e1 := strconv.Atoi(lo)
			b, e2 := strconv.Atoi(hi)
			if e1 != nil || e2 != nil || a > b || b > 4094 || a < 1 {
				return nil, false
			}
			for x := a; x <= b; x++ {
				out = append(out, x)
			}
			continue
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 1 || n > 4094 {
			return nil, false
		}
		out = append(out, n)
	}
	return swUniqueSorted(out), true
}

// swView is what one switch read gave.
type swView struct {
	Switch string                 `json:"switch"`
	Vendor string                 `json:"vendor"`
	MACs   []swMACEntry           `json:"macs"`
	LLDP   []swLLDPEntry          `json:"lldp"`
	Ports  map[string]swPortVLANs `json:"ports"`
	Notes  []string               `json:"notes,omitempty"`
}

// swRaw is the text of each read command, as the switch printed it.
type swRaw struct {
	MACTable string
	LLDP     string
	Config   []string
}

// swParse turns one switch's command output into a view.
func swParse(vendor, name string, raw swRaw) (swView, error) {
	v, ok := swVendorByID(vendor)
	if !ok {
		return swView{}, errors.New("choose the switch's operating system")
	}
	view := swView{Switch: name, Vendor: v.ID, Ports: map[string]swPortVLANs{}}
	view.MACs = swParseMACTable(v.ID, raw.MACTable)
	view.LLDP = swParseLLDP(v.ID, raw.LLDP)
	switch v.ID {
	case "procurve":
		view.Ports = swParseProCurveConfig(strings.Join(raw.Config, "\n"))
	case "aoscx":
		view.Ports = swParseAOSCXConfig(strings.Join(raw.Config, "\n"))
	case "ios":
		view.Ports = swParseIOSConfig(strings.Join(raw.Config, "\n"), false)
	case "os10":
		view.Ports = swParseIOSConfig(strings.Join(raw.Config, "\n"), true)
	case "junos":
		view.Ports = swParseJunosConfig(raw.Config)
	}
	if len(view.Ports) == 0 {
		view.Notes = append(view.Notes, "No port VLAN membership could be read from the configuration; the account may not see the running configuration.")
	}
	if len(view.MACs) == 0 {
		view.Notes = append(view.Notes, "The MAC address table was empty or could not be read.")
	}
	return view, nil
}

// swPortName puts interface names into one spelling per vendor so the MAC
// table, LLDP and the configuration agree (Gi1/0/12 and
// GigabitEthernet1/0/12, ge-0/0/12.0 and ge-0/0/12).
func swPortName(vendor, port string) string {
	port = strings.TrimSpace(port)
	switch vendor {
	case "ios":
		long := []struct{ short, full string }{
			{"Twe", "TwentyFiveGigE"}, {"Tw", "TwoGigabitEthernet"}, {"Te", "TenGigabitEthernet"}, {"Gi", "GigabitEthernet"},
			{"Fo", "FortyGigabitEthernet"}, {"Hu", "HundredGigE"}, {"Fa", "FastEthernet"}, {"Po", "Port-channel"}, {"Ap", "AppGigabitEthernet"},
		}
		lower := strings.ToLower(port)
		for _, l := range long {
			if strings.HasPrefix(lower, strings.ToLower(l.full)) {
				return l.full + port[len(l.full):]
			}
		}
		for _, l := range long {
			if strings.HasPrefix(lower, strings.ToLower(l.short)) {
				rest := port[len(l.short):]
				if rest != "" && (rest[0] >= '0' && rest[0] <= '9') {
					return l.full + rest
				}
			}
		}
		return port
	case "os10":
		lower := strings.ToLower(port)
		lower = strings.TrimPrefix(lower, "eth ")
		if strings.HasPrefix(lower, "eth") && !strings.HasPrefix(lower, "ethernet") {
			lower = "ethernet" + strings.TrimSpace(lower[3:])
		}
		lower = strings.Replace(lower, "ethernet ", "ethernet", 1)
		lower = strings.Replace(lower, "port-channel ", "port-channel", 1)
		return lower
	case "junos":
		if i := strings.LastIndex(port, "."); i > 0 {
			port = port[:i]
		}
		return port
	case "aoscx":
		return strings.TrimSpace(port)
	}
	return strings.ToUpper(port)
}

// --- MAC address tables ------------------------------------------------

func swParseMACTable(vendor, text string) []swMACEntry {
	out := []swMACEntry{}
	for _, line := range swLines(text) {
		loc := swMACPattern.FindStringIndex(line)
		if loc == nil {
			continue
		}
		mac, ok := swParseMAC(line[loc[0]:loc[1]])
		if !ok {
			continue
		}
		fields := strings.Fields(line[:loc[0]] + " " + line[loc[1]:])
		entry := swMACEntry{MAC: mac}
		switch vendor {
		case "procurve":
			// aabbcc-ddeeff  12   120
			if len(fields) >= 1 {
				entry.Port = fields[0]
			}
			if len(fields) >= 2 {
				entry.VLAN, _ = strconv.Atoi(fields[1])
			}
		case "aoscx":
			// aa:bb:cc:dd:ee:ff  120  dynamic  1/1/12
			if len(fields) >= 3 {
				entry.VLAN, _ = strconv.Atoi(fields[0])
				entry.Port = fields[len(fields)-1]
			}
		case "ios", "os10":
			//  120    aabb.ccdd.eeff    DYNAMIC     Gi1/0/12
			if len(fields) >= 3 {
				entry.VLAN, _ = strconv.Atoi(fields[0])
				entry.Port = fields[len(fields)-1]
			}
		case "junos":
			//   v120   aa:bb:cc:dd:ee:ff   D   -   ge-0/0/12.0
			for _, f := range fields {
				if swJunosInterface.MatchString(f) {
					entry.Port = f
					break
				}
			}
			if len(fields) >= 1 {
				entry.VLAN, _ = strconv.Atoi(strings.TrimPrefix(strings.ToLower(fields[0]), "vlan"))
			}
		}
		if entry.Port == "" || strings.EqualFold(entry.Port, "cpu") || strings.EqualFold(entry.Port, "router") {
			continue
		}
		entry.Port = swPortName(vendor, entry.Port)
		out = append(out, entry)
	}
	return out
}

// --- LLDP neighbours ---------------------------------------------------

func swParseLLDP(vendor, text string) []swLLDPEntry {
	if vendor == "ios" {
		return swParseIOSLLDPDetail(text)
	}
	out := []swLLDPEntry{}
	for _, line := range swLines(text) {
		macs := swMACPattern.FindAllString(line, -1)
		if len(macs) == 0 {
			continue
		}
		var local, rest string
		if vendor == "procurve" {
			l, r, ok := strings.Cut(line, "|")
			if !ok {
				continue
			}
			local, rest = strings.TrimSpace(l), r
		} else {
			f := strings.Fields(line)
			if len(f) == 0 {
				continue
			}
			local, rest = f[0], strings.Join(f[1:], " ")
		}
		if local == "" || swMACPattern.MatchString(local) {
			continue
		}
		e := swLLDPEntry{Port: swPortName(vendor, local)}
		for i, m := range macs {
			if mac, ok := swParseMAC(m); ok {
				e.MACs = append(e.MACs, mac)
				if i == 0 {
					e.Chassis = mac
				} else if i == 1 {
					e.PortMAC = mac
				}
			}
		}
		// The system name is the last word that is not a MAC or a dash.
		words := strings.Fields(swMACPattern.ReplaceAllString(rest, " "))
		for i := len(words) - 1; i >= 0; i-- {
			w := words[i]
			if w != "-" && w != "|" && !swIsNumber(w) {
				e.System = w
				break
			}
		}
		out = append(out, e)
	}
	return out
}

func swParseIOSLLDPDetail(text string) []swLLDPEntry {
	out := []swLLDPEntry{}
	var cur *swLLDPEntry
	flush := func() {
		if cur != nil && cur.Port != "" {
			out = append(out, *cur)
		}
		cur = nil
	}
	for _, line := range swLines(text) {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key, value = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value)
		switch key {
		case "local intf":
			flush()
			cur = &swLLDPEntry{Port: swPortName("ios", value)}
		case "chassis id":
			if cur != nil {
				if mac, ok := swParseMAC(value); ok {
					cur.Chassis = mac
					cur.MACs = append(cur.MACs, mac)
				}
			}
		case "port id":
			if cur != nil {
				cur.PortID = value
				if mac, ok := swParseMAC(value); ok {
					cur.PortMAC = mac
					cur.MACs = append(cur.MACs, mac)
				}
			}
		case "system name":
			if cur != nil {
				cur.System = value
			}
		}
	}
	flush()
	return out
}

// --- Configurations ----------------------------------------------------

// swProCurvePorts expands a ProCurve port list: 1-4,A1-A4,1/1-1/4,Trk1.
func swProCurvePorts(text string) []string {
	out := []string{}
	for _, part := range strings.Split(text, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		lo, hi, ok := strings.Cut(part, "-")
		if !ok {
			out = append(out, strings.ToUpper(part))
			continue
		}
		prefixLo, numLo := swSplitTrailingNumber(lo)
		prefixHi, numHi := swSplitTrailingNumber(hi)
		if numLo < 0 || numHi < 0 || prefixLo != prefixHi || numHi < numLo || numHi-numLo > 512 {
			out = append(out, strings.ToUpper(part))
			continue
		}
		for n := numLo; n <= numHi; n++ {
			out = append(out, strings.ToUpper(prefixLo+strconv.Itoa(n)))
		}
	}
	return out
}

func swSplitTrailingNumber(s string) (string, int) {
	s = strings.TrimSpace(s)
	i := len(s)
	for i > 0 && s[i-1] >= '0' && s[i-1] <= '9' {
		i--
	}
	if i == len(s) {
		return s, -1
	}
	n, err := strconv.Atoi(s[i:])
	if err != nil {
		return s, -1
	}
	return s[:i], n
}

// swParseProCurveConfig reads "vlan N" blocks (untagged/tagged port lists)
// and "trunk 1-2 trk1 lacp" lines.
func swParseProCurveConfig(text string) map[string]swPortVLANs {
	ports := map[string]swPortVLANs{}
	get := func(name string) swPortVLANs {
		p, ok := ports[name]
		if !ok {
			p = swPortVLANs{Port: name}
		}
		return p
	}
	lagOf := map[string]string{}
	vlan := 0
	for _, raw := range swLines(text) {
		line := strings.TrimSpace(raw)
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if !strings.HasPrefix(raw, " ") && !strings.HasPrefix(raw, "\t") {
			vlan = 0
		}
		switch {
		case f[0] == "vlan" && len(f) == 2:
			vlan, _ = strconv.Atoi(f[1])
		case f[0] == "trunk" && len(f) >= 3:
			for _, p := range swProCurvePorts(f[1]) {
				lagOf[p] = strings.ToUpper(f[2])
			}
		case f[0] == "exit":
			vlan = 0
		case vlan > 0 && (f[0] == "untagged" || f[0] == "tagged") && len(f) >= 2:
			for _, name := range swProCurvePorts(strings.Join(f[1:], "")) {
				p := get(name)
				if f[0] == "untagged" {
					p.Untagged = vlan
				} else {
					p.Tagged = swUniqueSorted(append(p.Tagged, vlan))
				}
				ports[name] = p
			}
		case vlan > 0 && f[0] == "no" && len(f) >= 3 && f[1] == "untagged":
			// "no untagged 5" inside a vlan block only removes; nothing to add.
		}
	}
	// A port in a trunk takes the trunk's membership.
	for port, lag := range lagOf {
		p := get(port)
		if l, ok := ports[lag]; ok {
			p.Untagged, p.Tagged = l.Untagged, l.Tagged
		}
		p.LAG = lag
		ports[port] = p
	}
	return ports
}

// swParseAOSCXConfig reads "interface 1/1/12" and "interface lag 1" blocks.
func swParseAOSCXConfig(text string) map[string]swPortVLANs {
	ports := map[string]swPortVLANs{}
	type block struct {
		p      swPortVLANs
		trunk  bool
		native int
		lag    string
	}
	blocks := map[string]*block{}
	order := []string{}
	var cur *block
	for _, raw := range swLines(text) {
		line := strings.TrimSpace(raw)
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		top := !strings.HasPrefix(raw, " ") && !strings.HasPrefix(raw, "\t")
		if top {
			cur = nil
			if f[0] == "interface" && len(f) >= 2 {
				name := strings.Join(f[1:], " ")
				if strings.HasPrefix(name, "lag ") {
					name = "lag" + strings.TrimSpace(name[4:])
				}
				cur = &block{p: swPortVLANs{Port: name, Untagged: 1}}
				blocks[name] = cur
				order = append(order, name)
			}
			continue
		}
		if cur == nil {
			continue
		}
		switch {
		case len(f) >= 3 && f[0] == "vlan" && f[1] == "access":
			cur.p.Untagged, _ = strconv.Atoi(f[2])
			cur.p.Mode = "access"
		case len(f) >= 4 && f[0] == "vlan" && f[1] == "trunk" && f[2] == "native":
			cur.native, _ = strconv.Atoi(f[3])
			cur.trunk = true
		case len(f) >= 4 && f[0] == "vlan" && f[1] == "trunk" && f[2] == "allowed":
			cur.trunk = true
			if f[3] == "all" {
				cur.p.AllTagged = true
			} else if list, ok := swParseVLANList(strings.Join(f[3:], "")); ok {
				cur.p.Tagged = swUniqueSorted(append(cur.p.Tagged, list...))
			}
		case len(f) >= 2 && f[0] == "lag":
			cur.lag = "lag" + f[1]
		case f[0] == "shutdown":
			cur.p.Shut = true
		case len(f) >= 2 && f[0] == "mtu":
			cur.p.MTU, _ = strconv.Atoi(f[1])
		case len(f) >= 2 && f[0] == "description":
			cur.p.Descr = strings.Join(f[1:], " ")
		}
	}
	for _, name := range order {
		b := blocks[name]
		if b.trunk {
			b.p.Mode = "trunk"
			b.p.Untagged = 1
			if b.native > 0 {
				b.p.Untagged = b.native
			}
			// A native VLAN in the allowed list is untagged, not tagged.
			kept := []int{}
			for _, t := range b.p.Tagged {
				if t != b.p.Untagged {
					kept = append(kept, t)
				}
			}
			b.p.Tagged = kept
		}
		ports[name] = b.p
	}
	for _, name := range order {
		b := blocks[name]
		if b.lag == "" {
			continue
		}
		p := ports[name]
		if l, ok := ports[b.lag]; ok {
			p.Untagged, p.Tagged, p.AllTagged, p.Mode = l.Untagged, l.Tagged, l.AllTagged, l.Mode
		}
		p.LAG = b.lag
		ports[name] = p
	}
	return ports
}

// swParseIOSConfig reads Cisco IOS/IOS-XE and Dell OS10 interface blocks
// (switchport mode, access, trunk native and allowed, channel-group).
func swParseIOSConfig(text string, os10 bool) map[string]swPortVLANs {
	vendor := "ios"
	if os10 {
		vendor = "os10"
	}
	type block struct {
		p       swPortVLANs
		mode    string
		access  int
		native  int
		allowed []int
		all     bool
		group   string
	}
	blocks := map[string]*block{}
	order := []string{}
	var cur *block
	for _, raw := range swLines(text) {
		line := strings.TrimSpace(raw)
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		top := !strings.HasPrefix(raw, " ") && !strings.HasPrefix(raw, "\t")
		if top {
			cur = nil
			if f[0] == "interface" && len(f) >= 2 {
				name := swPortName(vendor, strings.Join(f[1:], " "))
				cur = &block{p: swPortVLANs{Port: name}, all: true}
				if os10 {
					cur.all = false // an OS10 trunk carries only the VLANs listed
				}
				blocks[name] = cur
				order = append(order, name)
			}
			continue
		}
		if cur == nil {
			continue
		}
		joined := strings.Join(f, " ")
		switch {
		case strings.HasPrefix(joined, "switchport mode "):
			cur.mode = f[2]
		case strings.HasPrefix(joined, "switchport access vlan "):
			cur.access, _ = strconv.Atoi(f[3])
		case strings.HasPrefix(joined, "switchport trunk native vlan "):
			cur.native, _ = strconv.Atoi(f[4])
		case strings.HasPrefix(joined, "switchport trunk allowed vlan add "):
			if list, ok := swParseVLANList(strings.Join(f[5:], "")); ok {
				cur.allowed = append(cur.allowed, list...)
				cur.all = false
			}
		case strings.HasPrefix(joined, "switchport trunk allowed vlan remove "):
			if list, ok := swParseVLANList(strings.Join(f[5:], "")); ok {
				drop := map[int]bool{}
				for _, x := range list {
					drop[x] = true
				}
				kept := []int{}
				for _, x := range cur.allowed {
					if !drop[x] {
						kept = append(kept, x)
					}
				}
				cur.allowed, cur.all = kept, false
			}
		case strings.HasPrefix(joined, "switchport trunk allowed vlan "):
			rest := strings.Join(f[4:], "")
			switch rest {
			case "all":
				cur.all, cur.allowed = true, nil
			case "none":
				cur.all, cur.allowed = false, nil
			default:
				if list, ok := swParseVLANList(rest); ok {
					cur.allowed, cur.all = list, false
				}
			}
		case len(f) >= 2 && f[0] == "channel-group":
			cur.group = "Port-channel" + f[1]
			if os10 {
				cur.group = "port-channel" + f[1]
			}
		case f[0] == "shutdown":
			cur.p.Shut = true
		case len(f) >= 2 && f[0] == "mtu":
			cur.p.MTU, _ = strconv.Atoi(f[1])
		case len(f) >= 2 && f[0] == "description":
			cur.p.Descr = strings.Join(f[1:], " ")
		}
	}
	ports := map[string]swPortVLANs{}
	for _, name := range order {
		b := blocks[name]
		p := b.p
		if b.mode == "trunk" {
			p.Mode = "trunk"
			p.Untagged = 1
			if b.native > 0 {
				p.Untagged = b.native
			}
			if os10 && b.access > 0 {
				p.Untagged = b.access
			}
			p.AllTagged = b.all
			for _, t := range swUniqueSorted(b.allowed) {
				if t != p.Untagged {
					p.Tagged = append(p.Tagged, t)
				}
			}
		} else {
			p.Mode = "access"
			p.Untagged = 1
			if b.access > 0 {
				p.Untagged = b.access
			}
		}
		ports[name] = p
	}
	for _, name := range order {
		b := blocks[name]
		if b.group == "" {
			continue
		}
		p := ports[name]
		if l, ok := ports[b.group]; ok {
			p.Untagged, p.Tagged, p.AllTagged, p.Mode = l.Untagged, l.Tagged, l.AllTagged, l.Mode
		}
		p.LAG = b.group
		ports[name] = p
	}
	return ports
}

// swParseJunosConfig reads "display set" lines of interfaces and vlans.
func swParseJunosConfig(texts []string) map[string]swPortVLANs {
	vlanIDs := map[string]int{}
	type block struct {
		mode    string
		members []string
		native  int
		lag     string
		mtu     int
		descr   string
		shut    bool
	}
	blocks := map[string]*block{}
	order := []string{}
	get := func(name string) *block {
		b, ok := blocks[name]
		if !ok {
			b = &block{}
			blocks[name] = b
			order = append(order, name)
		}
		return b
	}
	for _, text := range texts {
		for _, line := range swLines(text) {
			f := strings.Fields(strings.TrimSpace(line))
			if len(f) < 4 || f[0] != "set" {
				continue
			}
			if f[1] == "vlans" && len(f) >= 5 && f[3] == "vlan-id" {
				vlanIDs[f[2]], _ = strconv.Atoi(f[4])
				continue
			}
			if f[1] != "interfaces" {
				continue
			}
			name := f[2]
			rest := f[3:]
			b := get(name)
			joined := strings.Join(rest, " ")
			switch {
			case strings.HasPrefix(joined, "native-vlan-id ") && len(rest) >= 2:
				b.native, _ = strconv.Atoi(rest[1])
			case strings.HasPrefix(joined, "ether-options 802.3ad ") && len(rest) >= 3:
				b.lag = rest[2]
			case strings.HasPrefix(joined, "mtu ") && len(rest) >= 2:
				b.mtu, _ = strconv.Atoi(rest[1])
			case strings.HasPrefix(joined, "description ") && len(rest) >= 2:
				b.descr = strings.Trim(strings.Join(rest[1:], " "), `"`)
			case joined == "disable":
				b.shut = true
			case len(rest) >= 6 && rest[0] == "unit" && rest[2] == "family" && rest[3] == "ethernet-switching":
				tail := rest[4:]
				switch {
				case tail[0] == "interface-mode" || tail[0] == "port-mode":
					b.mode = tail[1]
				case tail[0] == "vlan" && len(tail) >= 3 && tail[1] == "members":
					for _, m := range tail[2:] {
						m = strings.Trim(m, "[]")
						if m != "" {
							b.members = append(b.members, m)
						}
					}
				}
			}
		}
	}
	resolve := func(member string) ([]int, bool) {
		if member == "all" {
			return nil, true
		}
		if id, ok := vlanIDs[member]; ok {
			return []int{id}, false
		}
		if list, ok := swParseVLANList(member); ok {
			return list, false
		}
		return nil, false
	}
	ports := map[string]swPortVLANs{}
	for _, name := range order {
		b := blocks[name]
		p := swPortVLANs{Port: name, MTU: b.mtu, Descr: b.descr, Shut: b.shut, Mode: b.mode}
		all := false
		ids := []int{}
		for _, m := range b.members {
			list, isAll := resolve(m)
			all = all || isAll
			ids = append(ids, list...)
		}
		if b.mode == "trunk" {
			p.AllTagged = all
			p.Untagged = b.native
			for _, t := range swUniqueSorted(ids) {
				if t != p.Untagged {
					p.Tagged = append(p.Tagged, t)
				}
			}
		} else if len(ids) > 0 {
			p.Mode = "access"
			p.Untagged = swUniqueSorted(ids)[0]
		}
		ports[name] = p
	}
	for _, name := range order {
		b := blocks[name]
		if b.lag == "" {
			continue
		}
		p := ports[name]
		if l, ok := ports[b.lag]; ok {
			p.Untagged, p.Tagged, p.AllTagged, p.Mode = l.Untagged, l.Tagged, l.AllTagged, l.Mode
		}
		p.LAG = b.lag
		ports[name] = p
	}
	return ports
}

// --- Fix guidance --------------------------------------------------------

// swFixCommands gives the commands an operator runs on the switch so port
// carries vlan tagged (or untagged when untagged is true). They are shown
// only; the application never sends configuration to a switch.
func swFixCommands(vendor, port string, vlan int, untagged bool) []string {
	v := strconv.Itoa(vlan)
	switch vendor {
	case "procurve":
		mode := "tagged"
		if untagged {
			mode = "untagged"
		}
		return []string{"configure", "vlan " + v + " " + mode + " " + port, "exit", "write memory"}
	case "aoscx":
		if untagged {
			return []string{"configure", "interface " + port, "vlan trunk native " + v, "exit", "write memory"}
		}
		return []string{"configure", "interface " + port, "vlan trunk allowed " + v, "exit", "write memory"}
	case "ios":
		if untagged {
			return []string{"configure terminal", "interface " + port, "switchport trunk native vlan " + v, "end", "copy running-config startup-config"}
		}
		return []string{"configure terminal", "interface " + port, "switchport trunk allowed vlan add " + v, "end", "copy running-config startup-config"}
	case "os10":
		if untagged {
			return []string{"configure terminal", "interface " + port, "switchport access vlan " + v, "end", "write memory"}
		}
		return []string{"configure terminal", "interface " + port, "switchport mode trunk", "switchport trunk allowed vlan " + v, "end", "write memory"}
	case "junos":
		if untagged {
			return []string{"configure", "set interfaces " + port + " native-vlan-id " + v, "commit"}
		}
		return []string{"configure", "set interfaces " + port + " unit 0 family ethernet-switching interface-mode trunk", "set interfaces " + port + " unit 0 family ethernet-switching vlan members " + v, "commit"}
	}
	return nil
}

// --- helpers ------------------------------------------------------------

var swJunosInterface = regexp.MustCompile(`^(ge|xe|et|mge|ae|fe)-?[0-9]`)

var swANSI = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]|\x1b[=>EM78]|\x1b\][^\x07]*\x07`)

// swLines splits command output into lines without colour codes, carriage
// returns or pager leftovers.
func swLines(text string) []string {
	text = swANSI.ReplaceAllString(text, "")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	out := []string{}
	for _, line := range strings.Split(text, "\n") {
		if i := strings.LastIndex(line, "\r"); i >= 0 {
			line = line[i+1:]
		}
		line = strings.TrimRight(line, " \t")
		if strings.Contains(strings.ToLower(line), "-- more --") || strings.Contains(strings.ToLower(line), "--more--") {
			continue
		}
		out = append(out, line)
	}
	return out
}

func swIsNumber(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}
