package main

// Check 5: the switch port view per adapter. Each adapter of each new node
// is found on the switches the operator connected (LLDP first, then the MAC
// address table) and its port's VLAN membership is judged against the plan:
// every member of a SET team on ports with the same membership, the
// management VLAN carried on all of them, the host adapters' and VM
// networks' VLANs tagged, no member in a link aggregation (SET needs
// independent switch ports), and the same membership as the existing
// nodes' ports for that switch. A mismatch carries the exact commands for
// the operator to run on the switch (swFixCommands); nothing is sent.

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// swSnapshot is the switch check source's value: one view per switch that
// was read, and the switches that could not be read.
type swSnapshot struct {
	Views  []swView          `json:"views"`
	Errors map[string]string `json:"errors,omitempty"`
}

// swLocation is where an adapter's MAC was seen.
type swLocation struct {
	View  *swView
	Port  string
	How   string // "LLDP", "LLDP (near MAC)" or "MAC table"
	Note  string
	VLANs swPortVLANs
	Known bool // the port's membership was read from the configuration
}

// swLocate finds a MAC on the switches. LLDP (the adapter announcing
// itself) wins; then the MAC table entry on the port that learned the fewest
// MACs, because a MAC is also learned on the uplinks between switches; then
// an LLDP neighbour announcing a MAC a few away from the adapter's.
func swLocate(snapshot swSnapshot, mac swMAC) (swLocation, bool) {
	var near *swLocation
	for vi := range snapshot.Views {
		view := &snapshot.Views[vi]
		for _, n := range view.LLDP {
			for _, m := range n.MACs {
				if m == mac {
					return swFinish(view, n.Port, "LLDP", ""), true
				}
				if d := swMACDistance(m, mac); d > 0 && d <= swMACNear && near == nil {
					loc := swFinish(view, n.Port, "LLDP (near MAC)", fmt.Sprintf("the port's LLDP neighbour announces %s, %d away from the adapter's %s", m, d, mac))
					near = &loc
				}
			}
		}
	}
	type hit struct {
		view  *swView
		port  string
		count int
	}
	hits := []hit{}
	for vi := range snapshot.Views {
		view := &snapshot.Views[vi]
		counts := map[string]int{}
		for _, e := range view.MACs {
			counts[e.Port]++
		}
		for _, e := range view.MACs {
			if e.MAC == mac {
				hits = append(hits, hit{view, e.Port, counts[e.Port]})
			}
		}
	}
	if len(hits) == 0 {
		if near != nil {
			return *near, true
		}
		return swLocation{}, false
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].count < hits[j].count })
	note := ""
	if len(hits) > 1 {
		note = fmt.Sprintf("also learned on %d other port(s); the port with the fewest MACs (%d) is taken as the adapter's", len(hits)-1, hits[0].count)
	}
	return swFinish(hits[0].view, hits[0].port, "MAC table", note), true
}

func swFinish(view *swView, port, how, note string) swLocation {
	p, known := view.Ports[port]
	if !known {
		p = swPortVLANs{Port: port}
	}
	return swLocation{View: view, Port: port, How: how, Note: note, VLANs: p, Known: known}
}

// swPlanVLAN reads a plan VLAN field ("" or "0" is untagged).
func swPlanVLAN(text string) int {
	n, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || n < 1 || n > 4094 {
		return 0
	}
	return n
}

// swNodeAdapterMACs maps a node's adapter names (as the plan names them,
// before or after its renames) to MAC addresses.
func swNodeAdapterMACs(node hvBuildNode, facts *hvCheckNode) map[string]swMAC {
	out := map[string]swMAC{}
	if facts != nil {
		for _, a := range facts.Adapters {
			if mac, ok := swParseMAC(a.MAC); ok {
				out[strings.ToLower(a.Name)] = mac
			}
		}
	}
	for _, r := range node.AdapterNames {
		if mac, ok := swParseMAC(r.MAC); ok {
			out[strings.ToLower(r.Name)] = mac
			if r.From != "" {
				out[strings.ToLower(r.From)] = mac
			}
		}
	}
	return out
}

func swFactsFor(in *hvCheckInput, names ...string) *hvCheckNode {
	for _, name := range names {
		if name == "" {
			continue
		}
		if n, ok := in.Nodes[name]; ok && n != nil {
			return n
		}
		for key, n := range in.Nodes {
			if n != nil && (strings.EqualFold(key, name) || strings.EqualFold(n.Computer, name)) {
				return n
			}
		}
	}
	return nil
}

// swTeamPort is one team member and where it is.
type swTeamPort struct {
	Adapter string
	MAC     swMAC
	Loc     swLocation
	Found   bool
}

func swPortLabel(p swTeamPort) string {
	if !p.Found {
		return p.Adapter + " (" + p.MAC.String() + "): not found on any connected switch"
	}
	line := fmt.Sprintf("%s (%s) is on %s port %s, found by %s: ", p.Adapter, p.MAC.String(), p.Loc.View.Switch, p.Loc.Port, p.Loc.How)
	if p.Loc.Known {
		line += p.Loc.VLANs.membershipText()
	} else {
		line += "its VLAN membership was not in the configuration read"
	}
	if p.Loc.Note != "" {
		line += " (" + p.Loc.Note + ")"
	}
	return line
}

// swTeamPorts finds the ports of a team's member adapters.
func swTeamPorts(snapshot swSnapshot, members []string, macs map[string]swMAC) []swTeamPort {
	out := []swTeamPort{}
	for _, name := range members {
		mac, ok := macs[strings.ToLower(name)]
		if !ok {
			if m, parsed := swParseMAC(name); parsed {
				mac, ok = m, true
			}
		}
		if !ok {
			out = append(out, swTeamPort{Adapter: name})
			continue
		}
		loc, found := swLocate(snapshot, mac)
		out = append(out, swTeamPort{Adapter: name, MAC: mac, Loc: loc, Found: found})
	}
	return out
}

// swExpectedVLANs lists the VLANs a plan switch must carry tagged on its
// ports, with why, and the management VLAN (0 untagged).
func swExpectedVLANs(plan hvBuildPlan, sw hvBuildSwitch) (management int, required map[int]string, wanted map[int]string) {
	required, wanted = map[int]string{}, map[int]string{}
	management = swPlanVLAN(sw.ManagementVLAN)
	if sw.ManagementOS && management > 0 {
		required[management] = "management"
	}
	for _, h := range plan.HostNICs {
		if h.Switch == sw.Name {
			if v := swPlanVLAN(h.VLAN); v > 0 {
				required[v] = "host adapter " + h.Name
			}
		}
	}
	for _, n := range plan.Networks {
		if n.Switch == sw.Name {
			if v := swPlanVLAN(n.VLAN); v > 0 {
				if _, ok := required[v]; !ok {
					wanted[v] = "VM network " + n.Portgroup
				}
			}
		}
	}
	return
}

// swCheckTeams is check 5.
func swCheckTeams(in *hvCheckInput) []hvCheckResult {
	snapshot, ok := in.Sources["switch"].(swSnapshot)
	if !ok {
		return []hvCheckResult{{Target: "switches", Status: hvCheckSkip, Expected: "Switches are read", Actual: "No switch was read"}}
	}
	plan := hvBuildActive(in.Plan)
	results := []hvCheckResult{}
	for name, reason := range snapshot.Errors {
		results = append(results, hvCheckResult{Target: name, Status: hvCheckWarn, Expected: "The switch answers", Actual: "Not read: " + reason, Evidence: []string{"Ports on this switch cannot be checked until it is read."}})
	}
	// Reference ports: existing members' adapters on each switch.
	reference := map[string][]swTeamPort{}
	for _, member := range in.Members {
		facts := swFactsFor(in, member)
		if facts == nil {
			continue
		}
		macs := swNodeAdapterMACs(hvBuildNode{}, facts)
		for _, s := range facts.Switches {
			ports := swTeamPorts(snapshot, s.Adapters, macs)
			for i := range ports {
				ports[i].Adapter = member + " " + ports[i].Adapter
			}
			reference[strings.ToLower(s.Name)] = append(reference[strings.ToLower(s.Name)], ports...)
		}
	}
	for index, node := range plan.Nodes {
		facts := swFactsFor(in, node.Name, node.Computer)
		macs := swNodeAdapterMACs(node, facts)
		for _, sw := range plan.Switches {
			members := node.Switches[sw.Name]
			if len(members) == 0 && facts != nil {
				for _, s := range facts.Switches {
					if strings.EqualFold(s.Name, sw.Name) {
						members = s.Adapters
					}
				}
			}
			if len(members) == 0 {
				continue
			}
			results = append(results, swJudgeTeam(hvBuildNodeLabel(node, index), sw, plan, swTeamPorts(snapshot, members, macs), reference[strings.ToLower(sw.Name)]))
		}
	}
	if len(results) == 0 {
		results = append(results, hvCheckResult{Target: "switches", Status: hvCheckSkip, Expected: "Team adapters to look for", Actual: "No node has adapters chosen for a switch yet"})
	}
	return results
}

func swJudgeTeam(nodeLabel string, sw hvBuildSwitch, plan hvBuildPlan, ports []swTeamPort, reference []swTeamPort) hvCheckResult {
	result := hvCheckResult{Target: nodeLabel + " / " + sw.Name, Evidence: []string{}}
	management, required, wanted := swExpectedVLANs(plan, sw)
	expected := []string{"every team port with the same VLAN membership"}
	if sw.ManagementOS {
		if management > 0 {
			expected = append(expected, fmt.Sprintf("management VLAN %d tagged", management))
		} else {
			expected = append(expected, "management untagged (an untagged VLAN on every port)")
		}
	}
	for _, v := range swSortedKeys(required) {
		if v != management {
			expected = append(expected, fmt.Sprintf("VLAN %d tagged (%s)", v, required[v]))
		}
	}
	if len(wanted) > 0 {
		expected = append(expected, "VM network VLANs "+swRangeText(swSortedKeys(wanted))+" tagged")
	}
	expected = append(expected, "no port in a link aggregation")
	result.Expected = strings.Join(expected, "; ")

	fails, warns, fixes := []string{}, []string{}, []string{}
	found := []swTeamPort{}
	for _, p := range ports {
		result.Evidence = append(result.Evidence, swPortLabel(p))
		if !p.Found {
			if p.MAC == "" {
				warns = append(warns, p.Adapter+" has no MAC address in the node read")
			} else {
				warns = append(warns, p.Adapter+" was not found")
			}
			continue
		}
		if !p.Loc.Known {
			warns = append(warns, p.Adapter+"'s port membership is unknown")
			continue
		}
		found = append(found, p)
	}
	addFix := func(p swTeamPort, vlan int, untagged bool, why string) {
		cmds := swFixCommands(p.Loc.View.Vendor, p.Loc.Port, vlan, untagged)
		if len(cmds) > 0 {
			fixes = append(fixes, fmt.Sprintf("On %s, so port %s carries VLAN %d (%s), run: %s", p.Loc.View.Switch, p.Loc.Port, vlan, why, strings.Join(cmds, " ; ")))
		}
	}
	for _, p := range found {
		v := p.Loc.VLANs
		if v.LAG != "" {
			fails = append(fails, fmt.Sprintf("%s is in %s; a SET team needs independent switch ports, not a link aggregation", p.Adapter, v.LAG))
		}
		if v.Shut {
			fails = append(fails, fmt.Sprintf("port %s of %s is shut down", p.Loc.Port, p.Adapter))
		}
		if sw.ManagementOS && management == 0 && v.Untagged == 0 {
			fails = append(fails, fmt.Sprintf("port %s (%s) has no untagged VLAN, but management is untagged", p.Loc.Port, p.Adapter))
		}
		for _, vlan := range swSortedKeys(required) {
			switch {
			case v.taggedHas(vlan):
			case v.Untagged == vlan:
				warns = append(warns, fmt.Sprintf("port %s (%s) sends VLAN %d untagged, but the host tags it (%s); many switches drop those frames", p.Loc.Port, p.Adapter, vlan, required[vlan]))
			default:
				fails = append(fails, fmt.Sprintf("port %s (%s) does not carry VLAN %d (%s)", p.Loc.Port, p.Adapter, vlan, required[vlan]))
				addFix(p, vlan, false, required[vlan])
			}
		}
		for _, vlan := range swSortedKeys(wanted) {
			if !v.carries(vlan) {
				warns = append(warns, fmt.Sprintf("port %s (%s) does not carry VLAN %d (%s): VMs on it would have no network through this port", p.Loc.Port, p.Adapter, vlan, wanted[vlan]))
				addFix(p, vlan, false, wanted[vlan])
			}
		}
	}
	for i := 1; i < len(found); i++ {
		if !found[i].Loc.VLANs.sameMembership(found[0].Loc.VLANs) {
			fails = append(fails, fmt.Sprintf("team ports differ: %s has %s but %s has %s", found[0].Loc.Port, found[0].Loc.VLANs.membershipText(), found[i].Loc.Port, found[i].Loc.VLANs.membershipText()))
		}
	}
	// The existing nodes' ports for the same switch are the reference.
	for _, r := range reference {
		if !r.Found || !r.Loc.Known || len(found) == 0 {
			continue
		}
		if !found[0].Loc.VLANs.sameMembership(r.Loc.VLANs) {
			warns = append(warns, fmt.Sprintf("this team's ports (%s) differ from %s on port %s (%s)", found[0].Loc.VLANs.membershipText(), r.Adapter, r.Loc.Port, r.Loc.VLANs.membershipText()))
			for _, vlan := range r.Loc.VLANs.Tagged {
				for _, p := range found {
					if !p.Loc.VLANs.carries(vlan) {
						addFix(p, vlan, false, "as "+r.Adapter+"'s port has it")
					}
				}
			}
		}
		break
	}
	result.Actual = fmt.Sprintf("%d of %d team port(s) found", len(found), len(ports))
	switch {
	case len(fails) > 0:
		result.Status = hvCheckFail
		result.Actual += "; " + strings.Join(fails, "; ")
	case len(warns) > 0:
		result.Status = hvCheckWarn
		result.Actual += "; " + strings.Join(warns, "; ")
	default:
		result.Status = hvCheckPass
		if len(found) > 0 {
			result.Actual += "; all " + found[0].Loc.VLANs.membershipText()
		}
	}
	if len(found) < len(ports) {
		result.Evidence = append(result.Evidence, "An adapter is found when the switch learns its MAC (the port has a link and traffic) or when the adapter announces itself with LLDP. Connect every switch the node is cabled to, and check the cabling.")
	}
	if len(fixes) > 0 {
		result.FixID = "switch-guidance"
		result.Evidence = append(result.Evidence, "Run these yourself on the switch; the application never changes switch configuration:")
		result.Evidence = append(result.Evidence, swUniqueStrings(fixes)...)
	}
	return result
}

func swSortedKeys(m map[int]string) []int {
	out := make([]int, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Ints(out)
	return out
}

func swUniqueStrings(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func init() {
	hvRegisterCheck(hvCheckDef{
		ID:     "switch-ports",
		Number: 5,
		Title:  "Switch ports per adapter",
		Gates:  []hvCheckGate{{Step: hvCheckStepRead, Phase: hvCheckPre}, {Step: "network", Phase: hvCheckPre}, {Step: hvCheckStepWatch, Phase: hvCheckPost}},
		Needs:  []string{"switch"},
		Run:    swCheckTeams,
	})
	hvRegisterCheckFix(hvCheckFix{ID: "switch-guidance", Title: "Commands to run on the switch", Kind: "guidance"})
}
