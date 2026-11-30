package main

// The built-in checks (rule 96). Each judges facts the Check mode read
// (hvcheck_facts.go) against the plan and the existing nodes and never
// changes anything. Checks 5 and 11 (switch ports, SAN view) come from the
// switch and SAN connectors through check sources; the live migration test
// (16) is its own approved action.

import (
	"fmt"
	"net"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Fix IDs results point to. Steps with %s run for the result's node.
const (
	hvFixISCSIService = "iscsiservice"
	hvFixISCSIDedupe  = "iscsidedupe"
	hvFixStorage      = "storage"
	hvFixNetwork      = "network"
	hvFixHostSettings = "hostsettings"
	hvFixTimeZone     = "timezone"
	hvFixSVMCerts     = "svmcerts"
	hvFixRestart      = "restart"
	hvFixUpdates      = "updates"
	hvFixGuidance     = "guidance"
)

// hvHighPerformancePlan is Windows' High performance power plan.
const hvHighPerformancePlan = "8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c"

func init() {
	for _, fix := range []hvCheckFix{
		{ID: hvFixISCSIService, Title: "Start the iSCSI service on this node", Kind: "step", Step: "iscsiservice:%s"},
		{ID: hvFixISCSIDedupe, Title: "Remove the extra persistent logins", Kind: "step", Step: "iscsidedupe:%s"},
		{ID: hvFixStorage, Title: "Preview Connect storage", Kind: "step", Step: "storage"},
		{ID: hvFixNetwork, Title: "Preview Virtual switches and host adapters", Kind: "step", Step: "network"},
		{ID: hvFixHostSettings, Title: "Preview Host settings", Kind: "step", Step: "hostsettings"},
		{ID: hvFixTimeZone, Title: "Use this time zone and preview Host settings", Kind: "step", Step: "hostsettings"},
		{ID: hvFixSVMCerts, Title: "Preview Copy Shielded VM local certificates", Kind: "step", Step: "svmcerts"},
		{ID: hvFixRestart, Title: "Preview Restart nodes that need it", Kind: "step", Step: "restart"},
		{ID: hvFixUpdates, Title: "Install updates on this node", Kind: "step", Step: "updates:%s"},
		{ID: hvFixGuidance, Title: "What to do", Kind: "guidance"},
	} {
		hvRegisterCheckFix(fix)
	}
	read := hvCheckGate{Step: hvCheckStepRead, Phase: hvCheckPre}
	watch := hvCheckGate{Step: hvCheckStepWatch, Phase: hvCheckPost}
	hvRegisterCheck(hvCheckDef{ID: "identity", Number: 1, Title: "Computer identity", Gates: []hvCheckGate{read, {"cluster", hvCheckPre}, {"validate", hvCheckPre}, {"hostsettings", hvCheckPost}}, Run: hvCheckIdentityRun})
	hvRegisterCheck(hvCheckDef{ID: "updates", Number: 2, Title: "Windows updates", Gates: []hvCheckGate{read, {"restart", hvCheckPre}, {"cluster", hvCheckPre}}, Run: hvCheckUpdatesRun})
	hvRegisterCheck(hvCheckDef{ID: "iscsi-name", Number: 3, Title: "iSCSI initiator", Gates: []hvCheckGate{read, {"storage", hvCheckPre}}, Run: hvCheckISCSINameRun})
	hvRegisterCheck(hvCheckDef{ID: "adapters", Number: 4, Title: "Network adapters", Gates: []hvCheckGate{read, {"network", hvCheckPost}, {"storage", hvCheckPost}, watch}, Run: hvCheckAdaptersRun})
	hvRegisterCheck(hvCheckDef{ID: "management", Number: 6, Title: "Management network", Gates: []hvCheckGate{read, {"network", hvCheckPost}, {"cluster", hvCheckPre}, watch}, Run: hvCheckManagementRun})
	hvRegisterCheck(hvCheckDef{ID: "jumbo", Number: 7, Title: "Jumbo frames end to end", Gates: []hvCheckGate{{"network", hvCheckPost}, {"storage", hvCheckPost}}, Run: hvCheckJumboRun})
	hvRegisterCheck(hvCheckDef{ID: "iscsi-paths", Number: 8, Title: "iSCSI sessions and persistent logins", Gates: []hvCheckGate{{"storage", hvCheckPost}, watch}, Run: hvCheckISCSIPathsRun})
	hvRegisterCheck(hvCheckDef{ID: "disks", Number: 9, Title: "Each SAN disk seen once", Gates: []hvCheckGate{{"storage", hvCheckPost}, {"csv", hvCheckPre}, watch}, Run: hvCheckDisksRun})
	hvRegisterCheck(hvCheckDef{ID: "mpio", Number: 10, Title: "Multipath I/O", Gates: []hvCheckGate{{"storage", hvCheckPost}, watch}, Run: hvCheckMPIORun})
	hvRegisterCheck(hvCheckDef{ID: "host-settings", Number: 12, Title: "Hyper-V host settings", Gates: []hvCheckGate{read, {"hostsettings", hvCheckPost}, {"cluster", hvCheckPre}}, Run: hvCheckHostSettingsRun})
	hvRegisterCheck(hvCheckDef{ID: "svm-certs", Number: 13, Title: "Shielded VM local certificates", Gates: []hvCheckGate{read, {"cluster", hvCheckPre}, {"svmcerts", hvCheckPost}, watch}, Run: hvCheckSVMCertsRun})
	hvRegisterCheck(hvCheckDef{ID: "validation", Number: 14, Title: "Cluster validation", Gates: []hvCheckGate{{"validate", hvCheckPost}}, Run: hvCheckValidationRun})
	hvRegisterCheck(hvCheckDef{ID: "cluster-health", Number: 15, Title: "Cluster health", Gates: []hvCheckGate{{"cluster", hvCheckPost}, {"csv", hvCheckPost}, {"quorum", hvCheckPost}, {"clusternetworks", hvCheckPost}, watch}, Run: hvCheckClusterRun})
	hvRegisterCheck(hvCheckDef{ID: "restart", Number: 17, Title: "Restart happened", Gates: []hvCheckGate{{"restart", hvCheckPost}}, Run: hvCheckRestartRun})
}

// hvCheckKey is how computers are matched: the short name in lower case,
// or the whole address.
func hvCheckKey(name string) string {
	name = strings.TrimSpace(name)
	if net.ParseIP(name) != nil {
		return name
	}
	return hvBuildShort(name)
}

// node finds a computer's facts by name.
func (in *hvCheckInput) node(name string) *hvCheckNode {
	if node, ok := in.Nodes[name]; ok {
		return node
	}
	key := hvCheckKey(name)
	for reached, node := range in.Nodes {
		if hvCheckKey(reached) == key || (node != nil && node.Computer != "" && hvCheckKey(node.Computer) == key) {
			return node
		}
	}
	return nil
}

// planNodes lists the plan's active nodes (nodes that wait are left out).
func (in *hvCheckInput) planNodes() []hvBuildNode {
	return hvBuildActive(in.Plan).Nodes
}

// computers lists the active nodes, then existing members, once each.
func (in *hvCheckInput) computers() []string {
	out, seen := []string{}, map[string]bool{}
	add := func(name string) {
		key := hvCheckKey(name)
		if name == "" || seen[key] {
			return
		}
		seen[key] = true
		out = append(out, name)
	}
	for _, node := range in.planNodes() {
		add(node.Name)
	}
	for _, member := range in.Members {
		add(member)
	}
	return out
}

func (in *hvCheckInput) isMember(name string) bool {
	key := hvCheckKey(name)
	for _, member := range in.Members {
		if hvCheckKey(member) == key {
			return true
		}
	}
	return false
}

// reference is the computer the others are compared with: the first
// existing member that answered, else the first node that answered.
func (in *hvCheckInput) reference() (string, *hvCheckNode) {
	for _, member := range in.Members {
		if node := in.node(member); node != nil && node.Reached {
			return member, node
		}
	}
	for _, node := range in.planNodes() {
		if facts := in.node(node.Name); facts != nil && facts.Reached {
			return node.Name, facts
		}
	}
	return "", nil
}

// label is a computer as shown: its Windows name when known.
func hvCheckLabel(name string, node *hvCheckNode) string {
	if node != nil && node.Identity.Name != "" && !strings.EqualFold(node.Identity.Name, name) {
		if net.ParseIP(name) != nil {
			return node.Identity.Name + " (" + name + ")"
		}
		return node.Identity.Name
	}
	return name
}

func hvCheckR(target, item, status, expected, actual, fix string, evidence ...string) hvCheckResult {
	return hvCheckResult{Target: target, Item: item, Status: status, Expected: expected, Actual: actual, FixID: fix, Evidence: append([]string{}, evidence...)}
}

// reached gives the Fail for a computer that did not answer, or nil.
func hvCheckUnreached(name string, node *hvCheckNode) *hvCheckResult {
	if node == nil {
		r := hvCheckR(name, "Reached", hvCheckFail, "Answers over WinRM", "Not read", hvFixGuidance, "This computer was not part of the check. Read nodes, then verify again.")
		return &r
	}
	if !node.Reached {
		r := hvCheckR(hvCheckLabel(name, node), "Reached", hvCheckFail, "Answers over WinRM", "Did not answer", hvFixGuidance, node.Error, "Check that the computer is on, that WinRM answers (Test-WSMan "+name+") and that the account can sign in.")
		return &r
	}
	return nil
}

func hvCheckOnOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

func hvCheckEmpty(value, empty string) string {
	if strings.TrimSpace(value) == "" {
		return empty
	}
	return value
}

// --- 1. Identity --------------------------------------------------------

func hvCheckIdentityRun(in *hvCheckInput) []hvCheckResult {
	out := []hvCheckResult{}
	refName, ref := in.reference()
	wantZone := in.Plan.Settings.TimeZone
	zoneFrom := "the plan"
	if wantZone == "" && ref != nil {
		wantZone, zoneFrom = ref.Identity.TimeZone, hvCheckLabel(refName, ref)
	}
	for _, name := range in.computers() {
		node := in.node(name)
		if bad := hvCheckUnreached(name, node); bad != nil {
			out = append(out, *bad)
			continue
		}
		id := node.Identity
		target := hvCheckLabel(name, node)
		isRef := ref == node
		// Domain.
		if in.Plan.Cluster.Enabled && !id.PartOfDomain {
			out = append(out, hvCheckR(target, "Domain", hvCheckFail, "Joined to a domain", "Workgroup "+id.Domain, hvFixGuidance, "A failover cluster needs every node in the same Active Directory domain. Join it with Add-Computer -DomainName <domain> -Restart, then read nodes again."))
		} else if ref != nil && !isRef && ref.Identity.PartOfDomain && !strings.EqualFold(id.Domain, ref.Identity.Domain) {
			out = append(out, hvCheckR(target, "Domain", hvCheckFail, ref.Identity.Domain, id.Domain, hvFixGuidance, "Every node of a cluster must be in the same domain as "+hvCheckLabel(refName, ref)+"."))
		} else {
			out = append(out, hvCheckR(target, "Domain", hvCheckPass, hvCheckEmpty(id.Domain, "-"), hvCheckEmpty(id.Domain, "-"), ""))
		}
		// Edition and Windows version.
		edition := strings.TrimSpace(id.Caption)
		if ref != nil && !isRef && ref.Identity.Build != 0 && id.Build != 0 && ref.Identity.Build != id.Build {
			out = append(out, hvCheckR(target, "Windows", hvCheckFail, ref.Identity.Caption, edition, hvFixGuidance, fmt.Sprintf("Build %d here, %d on %s. Mixed Windows versions only work during a rolling cluster upgrade, and live migration between them is one way.", id.Build, ref.Identity.Build, hvCheckLabel(refName, ref))))
		} else if ref != nil && !isRef && ref.Identity.Edition != "" && id.Edition != "" && !strings.EqualFold(ref.Identity.Edition, id.Edition) {
			out = append(out, hvCheckR(target, "Windows", hvCheckWarn, ref.Identity.Edition, id.Edition, hvFixGuidance, "Different editions validate, but Datacenter and Standard license VMs differently. Check that is intended."))
		} else {
			out = append(out, hvCheckR(target, "Windows", hvCheckPass, hvCheckEmpty(edition, "-"), hvCheckEmpty(edition, "-"), ""))
		}
		// Time zone.
		if wantZone != "" && id.TimeZone != "" && !strings.EqualFold(wantZone, id.TimeZone) {
			out = append(out, hvCheckR(target, "Time zone", hvCheckWarn, wantZone, id.TimeZone, hvFixTimeZone, "The time zone on "+zoneFrom+" is "+wantZone+". Cluster validation warns about different time zones, and logs are harder to read side by side. The fix sets it with the Host settings step."))
		} else {
			out = append(out, hvCheckR(target, "Time zone", hvCheckPass, hvCheckEmpty(wantZone, id.TimeZone), id.TimeZone, ""))
		}
		// Hardware and processor.
		hw := strings.TrimSpace(id.Manufacturer + " " + id.Model)
		cpu := fmt.Sprintf("%s, %d sockets, %d cores, %d logical", hvCheckEmpty(id.CPUModel, "-"), id.Sockets, id.Cores, id.Logical)
		if ref != nil && !isRef && ref.Identity.CPUModel != "" && id.CPUModel != "" && ref.Identity.CPUModel != id.CPUModel {
			out = append(out, hvCheckR(target, "Processor", hvCheckWarn, ref.Identity.CPUModel, id.CPUModel, hvFixGuidance, "Different processor models need processor compatibility mode on each VM for live migration (Hyper-V\\Set-VMProcessor -CompatibilityForMigrationEnabled $true, with the VM off)."))
		} else {
			out = append(out, hvCheckR(target, "Processor", hvCheckPass, cpu, cpu, "", hw))
		}
		if ref != nil && !isRef && ref.Identity.Logical > 0 && id.Logical > 0 && ref.Identity.HyperThreading != id.HyperThreading {
			out = append(out, hvCheckR(target, "Hyper-threading", hvCheckWarn, hvCheckOnOff(ref.Identity.HyperThreading), hvCheckOnOff(id.HyperThreading), hvFixGuidance, "Set hyper-threading the same in the firmware of every node so VMs get the same processors wherever they run."))
		}
		if ref != nil && !isRef && ref.Identity.BIOSVersion != "" && id.BIOSVersion != "" && ref.Identity.BIOSVersion != id.BIOSVersion && strings.EqualFold(ref.Identity.Model, id.Model) {
			out = append(out, hvCheckR(target, "Firmware", hvCheckWarn, ref.Identity.BIOSVersion, id.BIOSVersion, hvFixGuidance, "Same model, different firmware. Update it with the vendor's tools so the nodes behave the same."))
		}
		if ref != nil && !isRef && ref.Identity.VBS >= 0 && id.VBS >= 0 && (ref.Identity.VBS == 2) != (id.VBS == 2) {
			out = append(out, hvCheckR(target, "Virtualization-based security", hvCheckWarn, hvCheckOnOff(ref.Identity.VBS == 2), hvCheckOnOff(id.VBS == 2), hvFixGuidance, "Turn virtualization-based security on or off the same way on every node."))
		}
	}
	return out
}

// --- 2. Updates ---------------------------------------------------------

func hvCheckUpdatesRun(in *hvCheckInput) []hvCheckResult {
	out := []hvCheckResult{}
	type seen struct {
		name string
		node *hvCheckNode
	}
	list := []seen{}
	best := 0
	bestBuild := 0
	for _, name := range in.computers() {
		node := in.node(name)
		if bad := hvCheckUnreached(name, node); bad != nil {
			out = append(out, *bad)
			continue
		}
		list = append(list, seen{name, node})
		if node.Identity.Build > bestBuild || (node.Identity.Build == bestBuild && node.Identity.UBR > best) {
			bestBuild, best = node.Identity.Build, node.Identity.UBR
		}
	}
	for _, s := range list {
		id := s.node.Identity
		target := hvCheckLabel(s.name, s.node)
		have := fmt.Sprintf("%d.%d", id.Build, id.UBR)
		want := fmt.Sprintf("%d.%d", bestBuild, best)
		evidence := []string{}
		if id.LastUpdate != "" {
			evidence = append(evidence, "Newest update installed: "+id.LastUpdate+" "+id.LastUpdateDate)
		}
		switch {
		case id.Build == 0:
			out = append(out, hvCheckR(target, "Update level", hvCheckWarn, want, "Not read", hvFixGuidance, append(evidence, "The Windows build could not be read.")...))
		case id.Build != bestBuild:
			// A different Windows version is check 1's Fail.
			out = append(out, hvCheckR(target, "Update level", hvCheckWarn, want, have, hvFixGuidance, append(evidence, "This is another Windows version; see Computer identity.")...))
		case id.UBR < best:
			r := hvCheckR(target, "Update level", hvCheckWarn, want, have, hvFixUpdates, append(evidence, "Behind the most updated computer. Install updates adds the same cumulative update from a package you choose in Host settings (Windows Update cannot install from a remote session), then restart and verify again. Validation warns about different update levels.")...)
			r.Node = s.name
			out = append(out, r)
		default:
			out = append(out, hvCheckR(target, "Update level", hvCheckPass, want, have, "", evidence...))
		}
		if id.PendingRestart {
			out = append(out, hvCheckR(target, "Restart pending", hvCheckWarn, "No restart pending", "Waiting for a restart", hvFixRestart, "Windows waits for a restart to finish installing something. Restart before validating or joining."))
		}
	}
	return out
}

// --- 3. iSCSI initiator -------------------------------------------------

func hvCheckISCSINameRun(in *hvCheckInput) []hvCheckResult {
	if in.Plan.Storage.Kind != "iscsi" {
		return []hvCheckResult{hvCheckR("plan", "iSCSI", hvCheckSkip, "", "The plan uses no iSCSI", "")}
	}
	out := []hvCheckResult{}
	for _, plan := range in.planNodes() {
		node := in.node(plan.Name)
		if bad := hvCheckUnreached(plan.Name, node); bad != nil {
			out = append(out, *bad)
			continue
		}
		target := hvCheckLabel(plan.Name, node)
		s := node.ISCSI
		switch {
		case !s.ServicePresent:
			out = append(out, hvCheckR(target, "iSCSI service", hvCheckFail, "Microsoft iSCSI Initiator Service present", "Missing", hvFixGuidance, "The MSiSCSI service is missing; it is part of every Windows Server installation, so the installation needs repair."))
		case !strings.EqualFold(s.ServiceStatus, "Running"):
			r := hvCheckR(target, "iSCSI service", hvCheckFail, "Running, starts automatically", s.ServiceStatus+", "+s.StartType, hvFixISCSIService, "Windows Server installs MSiSCSI stopped and set to Manual, so the node has no iSCSI name yet. The fix starts it and sets it to Automatic.")
			r.Node = plan.Name
			out = append(out, r)
		default:
			out = append(out, hvCheckR(target, "iSCSI service", hvCheckPass, "Running", s.ServiceStatus+", "+s.StartType, ""))
		}
		want := strings.TrimSpace(plan.Initiator)
		switch {
		case s.Initiator == "" && strings.EqualFold(s.ServiceStatus, "Running"):
			out = append(out, hvCheckR(target, "Initiator name", hvCheckFail, hvCheckEmpty(want, "An iSCSI name"), "None", hvFixGuidance, "The service runs but no iSCSI initiator port exists. Restart the service from Services, then verify again."))
		case s.Initiator == "":
			out = append(out, hvCheckR(target, "Initiator name", hvCheckSkip, hvCheckEmpty(want, "An iSCSI name"), "Not until the service runs", ""))
		case want != "" && !strings.EqualFold(want, s.Initiator):
			out = append(out, hvCheckR(target, "Initiator name", hvCheckWarn, want, s.Initiator, hvFixStorage, "The plan names the initiator registered on the array; Connect storage sets it before connecting."))
		default:
			out = append(out, hvCheckR(target, "Initiator name", hvCheckPass, s.Initiator, s.Initiator, "", "Register this name in the array's host group for this node."))
		}
	}
	return out
}

// --- 4. Adapters --------------------------------------------------------

// hvCheckWantedNIC is one physical adapter the plan uses on a node.
type hvCheckWantedNIC struct {
	Name, Role, IP, Switch string
}

func hvCheckWantedNICs(plan hvBuildPlan, node hvBuildNode) []hvCheckWantedNIC {
	out := []hvCheckWantedNIC{}
	switches := []string{}
	for sw := range node.Switches {
		switches = append(switches, sw)
	}
	sort.Strings(switches)
	for _, sw := range switches {
		for _, nic := range node.Switches[sw] {
			out = append(out, hvCheckWantedNIC{Name: nic, Role: "switch", Switch: sw})
		}
	}
	for _, nic := range node.Storage {
		out = append(out, hvCheckWantedNIC{Name: nic.Adapter, Role: "storage", IP: nic.IP})
	}
	hostNICs := []string{}
	for name := range node.HostAdapters {
		hostNICs = append(hostNICs, name)
	}
	sort.Strings(hostNICs)
	for _, name := range hostNICs {
		out = append(out, hvCheckWantedNIC{Name: node.HostAdapters[name], Role: "host:" + name, IP: node.HostIPs[name]})
	}
	return out
}

// hvCheckFindNIC finds a planned adapter on the node, by name or, through
// the plan's renames, by MAC address.
func hvCheckFindNIC(node hvBuildNode, facts *hvCheckNode, name string) *hvCheckNIC {
	for i := range facts.Adapters {
		if strings.EqualFold(facts.Adapters[i].Name, name) {
			return &facts.Adapters[i]
		}
	}
	for _, rename := range node.AdapterNames {
		if strings.EqualFold(rename.Name, name) || strings.EqualFold(rename.From, name) {
			mac := hvCheckMAC(rename.MAC)
			for i := range facts.Adapters {
				if hvCheckMAC(facts.Adapters[i].MAC) == mac {
					return &facts.Adapters[i]
				}
			}
		}
	}
	return nil
}

func hvCheckMAC(mac string) string {
	return strings.ToUpper(strings.NewReplacer("-", "", ":", "", ".", "", " ", "").Replace(mac))
}

func hvCheckHasIP(nic *hvCheckNIC, want string) bool {
	bare := hvCheckBareIP(want)
	for _, ip := range nic.IPs {
		if hvCheckBareIP(ip) == bare {
			return true
		}
	}
	return false
}

func hvCheckRoleText(role string) string {
	switch {
	case role == "storage":
		return "iSCSI"
	case strings.HasPrefix(role, "host:"):
		return strings.TrimPrefix(role, "host:")
	}
	return "switch"
}

func hvCheckAdaptersRun(in *hvCheckInput) []hvCheckResult {
	out := []hvCheckResult{}
	jumbo := hvCheckJumboMTU(in.Plan) >= 9000
	for _, plan := range in.planNodes() {
		facts := in.node(plan.Name)
		if bad := hvCheckUnreached(plan.Name, facts); bad != nil {
			out = append(out, *bad)
			continue
		}
		target := hvCheckLabel(plan.Name, facts)
		used := map[string]bool{}
		speeds := map[string]map[int][]string{}
		for _, want := range hvCheckWantedNICs(in.Plan, plan) {
			item := want.Name + " (" + hvCheckRoleText(want.Role) + ")"
			nic := hvCheckFindNIC(plan, facts, want.Name)
			if nic == nil {
				out = append(out, hvCheckR(target, item, hvCheckFail, "Present", "No such adapter", hvFixGuidance, "The plan names an adapter this node does not have. Read nodes again and choose its ports."))
				continue
			}
			used[hvCheckMAC(nic.MAC)] = true
			fix := hvFixNetwork
			if want.Role == "storage" {
				fix = hvFixStorage
			}
			evidence := []string{fmt.Sprintf("%s, %s, %d Mbps, MAC %s", nic.Name, nic.Description, nic.SpeedMb, nic.MAC)}
			if want.Switch != "" {
				if speeds[want.Switch] == nil {
					speeds[want.Switch] = map[int][]string{}
				}
				speeds[want.Switch][nic.SpeedMb] = append(speeds[want.Switch][nic.SpeedMb], nic.Name)
			}
			problems, warns := []string{}, []string{}
			if !strings.EqualFold(nic.Status, "Up") {
				problems = append(problems, "link "+hvCheckEmpty(nic.Status, "down"))
			}
			if len(nic.APIPA) > 0 && want.Role != "switch" {
				problems = append(problems, "APIPA address "+strings.Join(nic.APIPA, ", ")+" (no static address and no DHCP answer)")
			}
			if want.IP != "" && !hvCheckHasIP(nic, want.IP) {
				problems = append(problems, "address "+hvCheckEmpty(strings.Join(nic.IPs, ", "), "none")+" instead of "+ipMaskText(want.IP))
			}
			if want.Role == "storage" && nic.DHCP {
				warns = append(warns, "DHCP on")
			}
			if jumbo && want.Role != "switch" {
				if nic.Jumbo == -1 {
					warns = append(warns, "the driver offers no jumbo frame setting")
				} else if nic.Jumbo > 0 && nic.Jumbo < 9000 {
					problems = append(problems, fmt.Sprintf("jumbo frames %d instead of 9014", nic.Jumbo))
				}
			}
			expected := "Up"
			if want.IP != "" {
				expected += ", " + ipMaskText(want.IP)
			}
			if jumbo && want.Role != "switch" {
				expected += ", jumbo frames"
			}
			actual := fmt.Sprintf("%s, %s", hvCheckEmpty(nic.Status, "?"), hvCheckEmpty(strings.Join(append(append([]string{}, nic.IPs...), nic.APIPA...), ", "), "no address"))
			if nic.Jumbo > 0 {
				actual += fmt.Sprintf(", jumbo %d", nic.Jumbo)
			}
			switch {
			case len(problems) > 0:
				out = append(out, hvCheckR(target, item, hvCheckFail, expected, actual, fix, append(evidence, problems...)...))
			case len(warns) > 0:
				out = append(out, hvCheckR(target, item, hvCheckWarn, expected, actual, fix, append(evidence, warns...)...))
			default:
				out = append(out, hvCheckR(target, item, hvCheckPass, expected, actual, "", evidence...))
			}
		}
		for sw, bySpeed := range speeds {
			if len(bySpeed) > 1 {
				parts := []string{}
				for speed, names := range bySpeed {
					parts = append(parts, fmt.Sprintf("%s at %d Mbps", strings.Join(names, ", "), speed))
				}
				sort.Strings(parts)
				out = append(out, hvCheckR(target, "Switch "+sw+" speeds", hvCheckFail, "One speed", strings.Join(parts, "; "), hvFixGuidance, "A Switch Embedded Team needs adapters of the same speed. Check the cables and switch ports, or choose other ports."))
			}
		}
		// Ports the plan does not use but that answer with APIPA beside a
		// working address are often a team member with no link on the
		// switch side.
		for _, nic := range facts.Adapters {
			if used[hvCheckMAC(nic.MAC)] || nic.SwitchBound || len(nic.APIPA) == 0 || len(nic.IPs) > 0 {
				continue
			}
			out = append(out, hvCheckR(target, nic.Name+" (not in the plan)", hvCheckWarn, "No address, or a planned one", "APIPA "+strings.Join(nic.APIPA, ", "), hvFixGuidance, "This port has link but got no DHCP answer. If it is meant to carry traffic, put it in the plan; otherwise leave it unplugged or turn DHCP off so it never registers in DNS."))
		}
	}
	return out
}

// --- 6. Management network ----------------------------------------------

func hvCheckManagementRun(in *hvCheckInput) []hvCheckResult {
	out := []hvCheckResult{}
	for _, plan := range in.planNodes() {
		facts := in.node(plan.Name)
		if bad := hvCheckUnreached(plan.Name, facts); bad != nil {
			out = append(out, *bad)
			continue
		}
		target := hvCheckLabel(plan.Name, facts)
		r := facts.Reach
		if r.Expected != "" {
			if r.Held {
				out = append(out, hvCheckR(target, "Management address", hvCheckPass, ipMaskText(r.Expected), ipMaskText(r.Address), "", "On "+r.Adapter))
			} else {
				out = append(out, hvCheckR(target, "Management address", hvCheckWarn, ipMaskText(r.Expected), hvCheckEmpty(ipMaskText(r.Address), "none"), hvFixGuidance, "The node answers on another address than the plan's management address (the one it had under ESXi). Check which one DNS should hold."))
			}
		} else {
			out = append(out, hvCheckR(target, "Management address", hvCheckPass, "An address with a default gateway", hvCheckEmpty(ipMaskText(r.Address), "none"), "", "On "+r.Adapter))
		}
		switch {
		case r.Gateway == "":
			out = append(out, hvCheckR(target, "Default gateway", hvCheckFail, "Answers", "No default gateway", hvFixGuidance, "No adapter has a default gateway, so the node cannot reach other subnets."))
		case !r.GatewayOK:
			out = append(out, hvCheckR(target, "Default gateway", hvCheckWarn, "Answers ping", r.Gateway+" does not answer", hvFixGuidance, "Some routers drop ping; if the domain controllers answer below, this is only the router's choice. Otherwise check the VLAN on the management switch port."))
		default:
			out = append(out, hvCheckR(target, "Default gateway", hvCheckPass, "Answers", r.Gateway, ""))
		}
		dns := strings.Join(r.DNSServers, ", ")
		if r.Domain == "" {
			out = append(out, hvCheckR(target, "Domain controllers", hvCheckSkip, "", "Not in a domain", ""))
		} else if len(r.SRVRecords) == 0 {
			out = append(out, hvCheckR(target, "Domain controllers", hvCheckFail, "DNS finds the domain's controllers", "No SRV records for "+r.Domain, hvFixGuidance, "DNS servers: "+hvCheckEmpty(dns, "none"), r.SRVError, "Point the management adapter's DNS at the domain's DNS servers."))
		} else {
			ok := []string{}
			bad := []string{}
			for _, dc := range r.DCs {
				if dc.OK {
					ok = append(ok, dc.Name)
				} else {
					bad = append(bad, dc.Name+" "+dc.Note)
				}
			}
			status := hvCheckPass
			if len(ok) == 0 {
				status = hvCheckFail
			} else if len(bad) > 0 {
				status = hvCheckWarn
			}
			evidence := []string{"DNS servers: " + hvCheckEmpty(dns, "none"), "SRV: " + strings.Join(r.SRVRecords, ", ")}
			if len(bad) > 0 {
				evidence = append(evidence, "No answer on LDAP (TCP 389): "+strings.Join(bad, "; "))
			}
			fix := ""
			if status != hvCheckPass {
				fix = hvFixGuidance
			}
			out = append(out, hvCheckR(target, "Domain controllers", status, "LDAP answers", fmt.Sprintf("%d of %d answer", len(ok), len(r.DCs)), fix, evidence...))
		}
		if len(in.Members) > 0 || in.Step == "cluster" && in.Phase == hvCheckPost {
			for _, addr := range r.ClusterAddr {
				if addr.OK {
					out = append(out, hvCheckR(target, "Cluster address "+addr.Name, hvCheckPass, "Answers", "Answers", ""))
				} else {
					out = append(out, hvCheckR(target, "Cluster address "+addr.Name, hvCheckWarn, "Answers", "No answer", hvFixGuidance, addr.Note, "The cluster's address should answer from every node once the cluster runs."))
				}
			}
		}
	}
	return out
}

// --- 7. Jumbo frames ------------------------------------------------------

func hvCheckJumboRun(in *hvCheckInput) []hvCheckResult {
	out := []hvCheckResult{}
	any := false
	for _, plan := range in.planNodes() {
		facts := in.node(plan.Name)
		if bad := hvCheckUnreached(plan.Name, facts); bad != nil {
			out = append(out, *bad)
			continue
		}
		target := hvCheckLabel(plan.Name, facts)
		for _, ping := range facts.Pings {
			any = true
			item := "Path " + ping.From + " to " + ping.To
			want := fmt.Sprintf("%d bytes, don't fragment", ping.Size)
			if ping.OK {
				out = append(out, hvCheckR(target, item, hvCheckPass, want, "Answers", ""))
				continue
			}
			advice := "A smaller ping may still pass: something on the path (the adapter, a switch port, the array port) has a lower MTU. Set jumbo frames on every hop, then verify again."
			if ping.Size <= 1472 {
				advice = "Even a standard ping does not answer: check the address, VLAN and cabling."
			}
			out = append(out, hvCheckR(target, item, hvCheckFail, want, "No answer", hvFixGuidance, ping.Note, fmt.Sprintf("ping.exe -f -l %d -S %s %s", ping.Size, ping.From, ping.To), advice))
		}
	}
	if !any && len(out) == 0 {
		return []hvCheckResult{hvCheckR("plan", "Paths", hvCheckSkip, "", "No storage or live migration paths to test yet", "")}
	}
	return out
}

// --- 8. iSCSI paths -------------------------------------------------------

func hvCheckISCSIPathsRun(in *hvCheckInput) []hvCheckResult {
	if in.Plan.Storage.Kind != "iscsi" {
		return []hvCheckResult{hvCheckR("plan", "iSCSI", hvCheckSkip, "", "The plan uses no iSCSI", "")}
	}
	out := []hvCheckResult{}
	for _, plan := range in.planNodes() {
		facts := in.node(plan.Name)
		if bad := hvCheckUnreached(plan.Name, facts); bad != nil {
			out = append(out, *bad)
			continue
		}
		target := hvCheckLabel(plan.Name, facts)
		pairs, _, _ := hvBuildISCSIPlan(in.Plan, plan)
		onePath := !in.Plan.Storage.MPIO && !in.Plan.Storage.AllPathsWithoutMPIO
		connectedAny := false
		for _, s := range facts.ISCSI.Sessions {
			if s.Connected {
				connectedAny = true
			}
		}
		for _, pair := range pairs {
			from := pair.Initiator
			item := "Path " + hvCheckEmpty(from, "any address") + " to " + pair.Portal
			targets := map[string]bool{}
			for _, s := range facts.ISCSI.Sessions {
				if s.Connected && s.TargetIP == pair.Portal && (from == "" || s.InitiatorIP == from) {
					targets[s.Target] = true
				}
			}
			logins := map[string]int{}
			for _, login := range facts.ISCSI.Logins {
				if login.TargetIP == pair.Portal && (from == "" || login.InitiatorIP == from) {
					logins[login.Target]++
				}
			}
			switch {
			case len(targets) == 0 && onePath && connectedAny:
				out = append(out, hvCheckR(target, item, hvCheckSkip, "One path per target without MPIO", "Not used", ""))
				continue
			case len(targets) == 0:
				out = append(out, hvCheckR(target, item, hvCheckFail, "Connected and persistent", "No session", hvFixStorage, "Connect storage connects each missing path with -InitiatorPortalAddress so Windows does not pick the source address.", fmt.Sprintf("Test-NetConnection %s -Port %d", pair.Portal, pair.Port)))
				continue
			}
			names := []string{}
			for name := range targets {
				names = append(names, name)
			}
			sort.Strings(names)
			dupes, missing := []string{}, []string{}
			for _, name := range names {
				switch {
				case logins[name] == 0:
					missing = append(missing, name)
				case logins[name] > 1:
					dupes = append(dupes, fmt.Sprintf("%s (%d logins)", name, logins[name]))
				}
			}
			actual := fmt.Sprintf("%d target(s) connected", len(names))
			switch {
			case len(dupes) > 0:
				r := hvCheckR(target, item, hvCheckWarn, "One persistent login per path", actual, hvFixISCSIDedupe, append([]string{"More than one persistent login for the same path: " + strings.Join(dupes, "; ")}, "Windows logs in once per login at every start; the extra ones open duplicate sessions. The fix removes only the extras, never the last.")...)
				r.Node = plan.Name
				out = append(out, r)
			case len(missing) > 0:
				out = append(out, hvCheckR(target, item, hvCheckWarn, "Persistent", actual+", not persistent", hvFixStorage, "Not reconnected after a restart: "+strings.Join(missing, ", ")))
			default:
				out = append(out, hvCheckR(target, item, hvCheckPass, "Connected and persistent", actual, "", names...))
			}
		}
		if len(pairs) == 0 {
			out = append(out, hvCheckR(target, "Paths", hvCheckSkip, "", "No portals in the plan", ""))
		}
	}
	return out
}

// --- 9. Disks -------------------------------------------------------------

func hvCheckDisksRun(in *hvCheckInput) []hvCheckResult {
	if in.Plan.Storage.Kind == "" || in.Plan.Storage.Kind == "none" {
		return []hvCheckResult{hvCheckR("plan", "SAN disks", hvCheckSkip, "", "The plan uses no shared storage", "")}
	}
	out := []hvCheckResult{}
	for _, plan := range in.planNodes() {
		facts := in.node(plan.Name)
		if bad := hvCheckUnreached(plan.Name, facts); bad != nil {
			out = append(out, *bad)
			continue
		}
		target := hvCheckLabel(plan.Name, facts)
		byID := map[string][]hvCheckDisk{}
		order := []string{}
		for _, disk := range facts.Disks {
			if disk.Boot || disk.System {
				continue
			}
			bus := strings.ToLower(disk.Bus)
			if bus != "iscsi" && bus != "fibre channel" && bus != "sas" && !strings.Contains(bus, "fibre") {
				continue
			}
			key := disk.UniqueID
			if key == "" {
				key = fmt.Sprintf("%s/%d", disk.Serial, disk.SizeBytes)
			}
			if _, ok := byID[key]; !ok {
				order = append(order, key)
			}
			byID[key] = append(byID[key], disk)
		}
		if len(order) == 0 {
			out = append(out, hvCheckR(target, "SAN disks", hvCheckFail, "At least one", "None", hvFixGuidance, "No iSCSI or Fibre Channel disk appears. Check the node's initiator name or WWPNs in the array's host group, and that a LUN is mapped to it."))
			continue
		}
		for _, key := range order {
			disks := byID[key]
			first := disks[0]
			item := fmt.Sprintf("%s %s", hvCheckEmpty(first.Name, "Disk"), vmFormatBytes(int64(first.SizeBytes)))
			numbers := []string{}
			for _, d := range disks {
				numbers = append(numbers, fmt.Sprint(d.Number))
			}
			if len(disks) > 1 {
				out = append(out, hvCheckR(target, item, hvCheckFail, "Seen once", fmt.Sprintf("Seen %d times (disks %s)", len(disks), strings.Join(numbers, ", ")), hvFixStorage, "Windows shows one disk per path, so MPIO is not claiming it. Connect storage installs MPIO and claims iSCSI disks with the Microsoft DSM (a restart may follow). Never bring both copies online.", "UniqueId "+key))
				continue
			}
			state := "online"
			if first.Offline {
				state = "offline"
			}
			if first.Clustered {
				state += ", cluster disk"
			}
			out = append(out, hvCheckR(target, item, hvCheckPass, "Seen once", "Disk "+numbers[0]+", "+state, "", "UniqueId "+key))
		}
	}
	return out
}

// --- 10. MPIO -------------------------------------------------------------

var hvCheckMPIOHealthy = regexp.MustCompile(`(?i)^(active/optimized|active/unoptimized|active|standby|optimized|unoptimized)$`)

func hvCheckMPIORun(in *hvCheckInput) []hvCheckResult {
	if !in.Plan.Storage.MPIO {
		return []hvCheckResult{hvCheckR("plan", "MPIO", hvCheckSkip, "", "The plan does not use MPIO", "")}
	}
	out := []hvCheckResult{}
	_, ref := in.reference()
	for _, plan := range in.planNodes() {
		facts := in.node(plan.Name)
		if bad := hvCheckUnreached(plan.Name, facts); bad != nil {
			out = append(out, *bad)
			continue
		}
		target := hvCheckLabel(plan.Name, facts)
		m := facts.MPIO
		if !m.Installed {
			out = append(out, hvCheckR(target, "Multipath I/O", hvCheckFail, "Installed", "Not installed", hvFixStorage, "Connect storage installs the Multipath-IO feature and claims the disks with the Microsoft DSM."))
			continue
		}
		wantPolicy := in.Plan.Storage.LoadBalance
		policyFrom := "the plan"
		if wantPolicy == "" && ref != nil && ref != facts && ref.MPIO.Policy != "" {
			wantPolicy, policyFrom = ref.MPIO.Policy, "the existing node"
		}
		if wantPolicy != "" && m.Policy != "" && !strings.EqualFold(wantPolicy, m.Policy) {
			out = append(out, hvCheckR(target, "Default policy", hvCheckWarn, wantPolicy, m.Policy, hvFixStorage, "The default load balance policy differs from "+policyFrom+". Leave Windows' default when the array's own default is right (ALUA arrays usually want Round Robin with Subset)."))
		} else {
			out = append(out, hvCheckR(target, "Default policy", hvCheckPass, hvCheckEmpty(wantPolicy, "Windows' default"), hvCheckEmpty(m.Policy, "Windows' default"), ""))
		}
		wantPaths := 0
		if in.Plan.Storage.Kind == "iscsi" {
			pairs, _, _ := hvBuildISCSIPlan(in.Plan, plan)
			byPortal := map[string]bool{}
			for _, pair := range pairs {
				byPortal[pair.Initiator+">"+pair.Portal] = true
			}
			wantPaths = len(byPortal)
		}
		if len(m.Disks) == 0 {
			out = append(out, hvCheckR(target, "MPIO disks", hvCheckWarn, "Claimed disks", "None", hvFixStorage, "No disk is claimed by MPIO yet. If SAN disks show up twice, claim them through Connect storage."))
			continue
		}
		for _, disk := range m.Disks {
			item := hvCheckEmpty(disk.Name, disk.UniqueID)
			bad := []string{}
			for _, state := range disk.States {
				if !hvCheckMPIOHealthy.MatchString(strings.TrimSpace(state)) {
					bad = append(bad, state)
				}
			}
			expected := "Microsoft DSM"
			if wantPaths > 0 {
				expected += fmt.Sprintf(", %d paths", wantPaths)
			}
			actual := fmt.Sprintf("%s, %d paths (%s), %s", hvCheckEmpty(disk.DSM, "?"), disk.Paths, strings.Join(disk.States, ", "), hvCheckEmpty(disk.Policy, "?"))
			switch {
			case len(bad) > 0:
				out = append(out, hvCheckR(target, item, hvCheckFail, expected, actual, hvFixGuidance, "Paths that are not active or standby: "+strings.Join(bad, ", ")+". Check the cable, switch port and array port of that path."))
			case wantPaths > 0 && disk.Paths < wantPaths:
				out = append(out, hvCheckR(target, item, hvCheckFail, expected, actual, hvFixStorage, "Fewer paths than the plan's sessions; check iSCSI sessions above."))
			case disk.DSM != "" && !strings.Contains(strings.ToLower(disk.DSM), "microsoft"):
				out = append(out, hvCheckR(target, item, hvCheckWarn, expected, actual, hvFixGuidance, "A vendor DSM claims this disk. That is fine when the array's vendor requires it; use the same DSM on every node."))
			default:
				out = append(out, hvCheckR(target, item, hvCheckPass, expected, actual, ""))
			}
		}
	}
	return out
}

// --- 12. Host settings ----------------------------------------------------

type hvCheckSetting struct {
	Item, Want, Have string
}

func hvCheckHostSettingList(plan hvBuildSettings, host *hvCheckHost, ref *hvCheckHost) []hvCheckSetting {
	pick := func(planValue, refValue string) string {
		if planValue != "" {
			return planValue
		}
		return refValue
	}
	var r hvCheckHost
	if ref != nil {
		r = *ref
	}
	maxWant, maxStoreWant := "", ""
	if plan.MaxMigrations > 0 {
		maxWant = fmt.Sprint(plan.MaxMigrations)
	} else if ref != nil {
		maxWant = fmt.Sprint(r.Max)
	}
	if plan.MaxStorageMigrations > 0 {
		maxStoreWant = fmt.Sprint(plan.MaxStorageMigrations)
	} else if ref != nil {
		maxStoreWant = fmt.Sprint(r.MaxStorage)
	}
	power := ""
	if plan.PowerPlan == "high" {
		power = "High performance"
	} else if ref != nil && r.PowerPlan != "" {
		power = hvCheckPowerText(r.PowerPlan)
	}
	refOn := ""
	if ref != nil {
		refOn = hvCheckOnOff(r.MigrationOn)
	}
	return []hvCheckSetting{
		{"Virtual machine folder", pick(plan.VMPath, r.VMPath), host.VMPath},
		{"Virtual hard disk folder", pick(plan.VHDPath, r.VHDPath), host.VHDPath},
		{"Live migration", refOn, hvCheckOnOff(host.MigrationOn)},
		{"Live migration sign-in", pick(plan.MigrationAuth, r.Auth), host.Auth},
		{"Live migration performance", pick(plan.Performance, r.Performance), host.Performance},
		{"Live migrations at once", maxWant, fmt.Sprint(host.Max)},
		{"Storage migrations at once", maxStoreWant, fmt.Sprint(host.MaxStorage)},
		{"NUMA spanning", pick(plan.NumaSpanning, r.NUMASpanning), host.NUMASpanning},
		{"Enhanced session mode policy", pick(plan.EnhancedSession, r.EnhancedSession), host.EnhancedSession},
		{"Power plan", power, hvCheckPowerText(host.PowerPlan)},
	}
}

func hvCheckPowerText(guid string) string {
	switch strings.ToLower(guid) {
	case hvHighPerformancePlan:
		return "High performance"
	case "381b4222-f694-41f0-9685-ff5bb260df2e":
		return "Balanced"
	case "a1841308-3541-4fab-bc81-f71556f20b4a":
		return "Power saver"
	case "":
		return ""
	}
	return guid
}

func hvCheckHostSettingsRun(in *hvCheckInput) []hvCheckResult {
	out := []hvCheckResult{}
	refName, refNode := in.reference()
	var ref *hvCheckHost
	if refNode != nil && in.isMember(refName) {
		ref = refNode.Host
	}
	for _, name := range in.computers() {
		facts := in.node(name)
		if bad := hvCheckUnreached(name, facts); bad != nil {
			out = append(out, *bad)
			continue
		}
		target := hvCheckLabel(name, facts)
		if facts.Host == nil {
			out = append(out, hvCheckR(target, "Hyper-V", hvCheckSkip, "Hyper-V installed", "Not installed yet", ""))
			continue
		}
		thisRef := ref
		if facts == refNode {
			thisRef = nil
		}
		for _, s := range hvCheckHostSettingList(in.Plan.Settings, facts.Host, thisRef) {
			if s.Want == "" || strings.EqualFold(strings.TrimRight(s.Want, `\`), strings.TrimRight(s.Have, `\`)) {
				out = append(out, hvCheckR(target, s.Item, hvCheckPass, hvCheckEmpty(s.Want, s.Have), s.Have, ""))
				continue
			}
			out = append(out, hvCheckR(target, s.Item, hvCheckWarn, s.Want, hvCheckEmpty(s.Have, "not set"), hvFixHostSettings, "Differs from the plan or the existing nodes. Host settings sets it only where it differs."))
		}
	}
	return out
}

// --- 13. Shielded VM certificates -------------------------------------

func hvCheckSVMCertsRun(in *hvCheckInput) []hvCheckResult {
	out := []hvCheckResult{}
	type holder struct {
		name  string
		node  *hvCheckNode
		certs map[string]hvBuildShieldedCert
	}
	holders := []holder{}
	all := map[string]string{} // thumbprint -> computer with the private key
	vtpm := []string{}
	for _, name := range in.computers() {
		facts := in.node(name)
		if bad := hvCheckUnreached(name, facts); bad != nil {
			out = append(out, *bad)
			continue
		}
		h := holder{name: name, node: facts, certs: map[string]hvBuildShieldedCert{}}
		for _, cert := range facts.ShieldedCerts {
			thumb := strings.ToUpper(cert.Thumbprint)
			h.certs[thumb] = cert
			if cert.HasPrivateKey {
				if _, ok := all[thumb]; !ok {
					all[thumb] = hvCheckLabel(name, facts)
				}
			}
		}
		for _, vm := range facts.VTPMVMs {
			vtpm = append(vtpm, vm+" on "+hvCheckLabel(name, facts))
		}
		holders = append(holders, h)
	}
	if len(all) == 0 {
		return append(out, hvCheckR("cluster", "Certificates", hvCheckSkip, "", "No computer has Shielded VM local certificates yet", ""))
	}
	thumbs := []string{}
	for thumb := range all {
		thumbs = append(thumbs, thumb)
	}
	sort.Strings(thumbs)
	for _, h := range holders {
		target := hvCheckLabel(h.name, h.node)
		missing := []string{}
		for _, thumb := range thumbs {
			if cert, ok := h.certs[thumb]; !ok || !cert.HasPrivateKey {
				missing = append(missing, thumb+" (from "+all[thumb]+")")
			}
		}
		want := fmt.Sprintf("%d certificate(s) with private key", len(thumbs))
		have := fmt.Sprintf("%d of %d", len(thumbs)-len(missing), len(thumbs))
		if len(missing) == 0 {
			out = append(out, hvCheckR(target, "Certificates", hvCheckPass, want, have, ""))
			continue
		}
		status := hvCheckWarn
		advice := "No VM with a virtual TPM was found yet, so nothing fails now; copy them before one moves here."
		if len(vtpm) > 0 {
			status = hvCheckFail
			advice = "VMs with a virtual TPM cannot start or live migrate here without these: " + strings.Join(vtpm, ", ")
		}
		out = append(out, hvCheckR(target, "Certificates", status, want, have, hvFixSVMCerts, append([]string{"Missing: " + strings.Join(missing, "; ")}, advice)...))
	}
	return out
}

// --- 14. Validation report --------------------------------------------

func hvCheckValidationRun(in *hvCheckInput) []hvCheckResult {
	report := in.ValidationReport
	if strings.TrimSpace(report) == "" {
		return []hvCheckResult{hvCheckR("cluster", "Report", hvCheckSkip, "", "No validation report yet", "")}
	}
	failed := false
	for _, match := range hvBuildReportWarn.FindAllStringSubmatch(report, -1) {
		if len(match) > 2 && !strings.EqualFold(match[2], "warn") {
			failed = true
		}
	}
	lines := hvBuildExplainValidation(report)
	if len(lines) == 0 {
		if failed {
			return []hvCheckResult{hvCheckR("cluster", "Report", hvCheckFail, "No failures", "Failures", hvFixGuidance, "Open the validation report for the failed test.")}
		}
		return []hvCheckResult{hvCheckR("cluster", "Report", hvCheckPass, "No warnings or failures", "Passed", "")}
	}
	out := []hvCheckResult{}
	status := hvCheckWarn
	if failed {
		status = hvCheckFail
	}
	for i, line := range lines {
		item := fmt.Sprintf("Finding %d", i+1)
		plain, said := line, ""
		if at := strings.Index(line, " (The report says: "); at >= 0 {
			plain, said = line[:at], strings.TrimSuffix(line[at+len(" (The report says: "):], ")")
		}
		evidence := []string{plain}
		if said != "" {
			evidence = append(evidence, "The report says: "+said)
		}
		out = append(out, hvCheckR("cluster", item, status, "No finding", hvBuildClip(plain, 160), hvFixGuidance, evidence...))
	}
	return out
}

// --- 15. Cluster health -------------------------------------------------

func hvCheckClusterRun(in *hvCheckInput) []hvCheckResult {
	c := in.Cluster
	if c == nil {
		return []hvCheckResult{hvCheckR("cluster", "Cluster", hvCheckSkip, "", "No cluster to read yet", "")}
	}
	name := hvCheckEmpty(c.Name, in.Plan.Cluster.Name)
	if c.Error != "" {
		return []hvCheckResult{hvCheckR(name, "Cluster", hvCheckFail, "Answers", "Could not read", hvFixGuidance, c.Error)}
	}
	out := []hvCheckResult{}
	for _, node := range c.Nodes {
		switch {
		case strings.EqualFold(node.State, "Up"):
			out = append(out, hvCheckR(name, "Node "+node.Name, hvCheckPass, "Up", node.State, ""))
		case strings.EqualFold(node.State, "Paused"):
			out = append(out, hvCheckR(name, "Node "+node.Name, hvCheckWarn, "Up", node.State, hvFixGuidance, "Paused nodes take no roles. Resume it in Failover Cluster Manager when its work is done."))
		default:
			out = append(out, hvCheckR(name, "Node "+node.Name, hvCheckFail, "Up", node.State, hvFixGuidance, "Check that the node runs and reaches the others on the cluster networks."))
		}
	}
	// Every plan node must be a member after the cluster step.
	for _, plan := range in.planNodes() {
		found := false
		for _, node := range c.Nodes {
			if hvCheckKey(node.Name) == hvCheckKey(plan.Name) || (plan.Computer != "" && hvCheckKey(node.Name) == hvCheckKey(plan.Computer)) {
				found = true
			}
		}
		if !found {
			out = append(out, hvCheckR(name, "Node "+hvCheckEmpty(plan.Computer, plan.Name), hvCheckFail, "Member", "Not in the cluster", hvFixGuidance, "Run Join the cluster (or Create the cluster) for this node."))
		}
	}
	for _, network := range c.Networks {
		roles := map[int]string{0: "none", 1: "cluster only", 3: "cluster and client"}
		item := "Network " + network.Name
		actual := network.State + ", " + roles[network.Role]
		if !strings.EqualFold(network.State, "Up") {
			out = append(out, hvCheckR(name, item, hvCheckFail, "Up", actual, hvFixGuidance, network.Address, "A cluster network that is not Up has an adapter down or unreachable on some node."))
		} else {
			out = append(out, hvCheckR(name, item, hvCheckPass, "Up", actual, "", network.Address))
		}
	}
	for _, group := range c.Groups {
		item := "Role " + group.Name
		switch strings.ToLower(group.State) {
		case "online":
			out = append(out, hvCheckR(name, item, hvCheckPass, "Online", "Online on "+group.Owner, ""))
		case "failed":
			out = append(out, hvCheckR(name, item, hvCheckFail, "Online", "Failed on "+group.Owner, hvFixGuidance, "Open Failover Cluster Manager and look at the role's critical events."))
		case "offline":
			if strings.EqualFold(group.Name, "Available Storage") {
				out = append(out, hvCheckR(name, item, hvCheckPass, "Online or offline", "Offline", ""))
				continue
			}
			out = append(out, hvCheckR(name, item, hvCheckWarn, "Online", "Offline", hvFixGuidance, "Offline roles do not run; start it when it should."))
		default:
			out = append(out, hvCheckR(name, item, hvCheckWarn, "Online", group.State, hvFixGuidance))
		}
	}
	for _, csv := range c.CSVs {
		item := "CSV " + csv.Name
		redirected := []string{}
		nodes := []string{}
		for node := range csv.PerNode {
			nodes = append(nodes, node)
		}
		sort.Strings(nodes)
		for _, node := range nodes {
			if !strings.EqualFold(csv.PerNode[node], "Direct") {
				redirected = append(redirected, node+": "+csv.PerNode[node])
			}
		}
		switch {
		case !strings.EqualFold(csv.State, "Online"):
			out = append(out, hvCheckR(name, item, hvCheckFail, "Online", csv.State, hvFixGuidance))
		case len(redirected) > 0:
			out = append(out, hvCheckR(name, item, hvCheckFail, "Direct access from every node", "Redirected", hvFixGuidance, append(redirected, "Redirected access sends that node's disk traffic over the network through "+csv.Owner+": its own path to the disk is down. Check its iSCSI sessions and MPIO paths.")...))
		default:
			out = append(out, hvCheckR(name, item, hvCheckPass, "Direct access from every node", "Online, owner "+csv.Owner, ""))
		}
	}
	q := c.Quorum
	switch {
	case q.Type == "":
	case strings.Contains(strings.ToLower(q.Type), "majority") && q.Resource == "" && len(c.Nodes)%2 == 0:
		out = append(out, hvCheckR(name, "Quorum", hvCheckWarn, "A witness for an even number of nodes", q.Type, hvFixGuidance, "With an even number of nodes and no witness, losing half the nodes stops the cluster. Add a disk, file share or cloud witness (Quorum witness step)."))
	case q.Resource != "" && q.State != "" && !strings.EqualFold(q.State, "Online"):
		out = append(out, hvCheckR(name, "Quorum", hvCheckFail, "Witness online", q.Resource+" "+q.State, hvFixGuidance))
	default:
		out = append(out, hvCheckR(name, "Quorum", hvCheckPass, "Healthy", strings.TrimSpace(q.Type+" "+q.Resource), ""))
	}
	// CLIUSR on every member that answered.
	for _, member := range c.Nodes {
		facts := in.node(member.Name)
		if facts == nil || !facts.Reached {
			continue
		}
		if !facts.ClusterUser {
			out = append(out, hvCheckR(hvCheckLabel(member.Name, facts), "CLIUSR account", hvCheckWarn, "Present", "Missing", hvFixGuidance, "The cluster's local CLIUSR account is missing; the cluster service recreates it at its next start. Never delete it, and exclude it from password policies that disable accounts."))
		}
	}
	return out
}

// --- 17. Restart --------------------------------------------------------

// hvCheckParseBoot reads the Check mode's boot time.
func hvCheckParseBoot(value string) (time.Time, bool) {
	for _, layout := range []string{"2006-01-02T15:04:05", time.RFC3339, "2006-01-02 15:04:05"} {
		if at, err := time.Parse(layout, strings.TrimSpace(value)); err == nil {
			return at, true
		}
	}
	return time.Time{}, false
}

func hvCheckRestartRun(in *hvCheckInput) []hvCheckResult {
	out := []hvCheckResult{}
	for name, before := range in.BootBefore {
		facts := in.node(name)
		if bad := hvCheckUnreached(name, facts); bad != nil {
			out = append(out, *bad)
			continue
		}
		target := hvCheckLabel(name, facts)
		was, okWas := hvCheckParseBoot(before)
		now, okNow := hvCheckParseBoot(facts.Identity.BootTime)
		switch {
		case !okWas || !okNow:
			out = append(out, hvCheckR(target, "Boot time", hvCheckWarn, "Newer than "+before, hvCheckEmpty(facts.Identity.BootTime, "not read"), hvFixGuidance, "The boot time could not be read over WSMan, so the restart cannot be confirmed."))
		case now.After(was):
			out = append(out, hvCheckR(target, "Boot time", hvCheckPass, "Newer than "+before, facts.Identity.BootTime, ""))
		default:
			out = append(out, hvCheckR(target, "Boot time", hvCheckFail, "Newer than "+before, facts.Identity.BootTime+" (unchanged)", hvFixRestart, "The node did not restart. Restart it yourself (sconfig option 13, or shutdown /r /t 0 on the node), then verify again."))
		}
		if facts.Identity.PendingRestart {
			out = append(out, hvCheckR(target, "Restart pending", hvCheckWarn, "No restart pending", "Still waiting for a restart", hvFixRestart, "Something installed after the restart wants another one."))
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Target < out[j].Target })
	if len(out) == 0 {
		return []hvCheckResult{hvCheckR("plan", "Restart", hvCheckSkip, "", "No restart was run", "")}
	}
	return out
}
