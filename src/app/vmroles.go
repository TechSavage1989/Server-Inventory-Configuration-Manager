package main

// Server roles found inside Windows (2026-12-02, owner: "the SQL and Domain
// Controller or other badges should be placed by some kind of true
// discovery, not just by name. some DCs and SQL don't have those words in
// their names"). Test-RolePreflight.ps1's roles check reads, inside the
// server and only reading, which role services are installed and enabled,
// the computer's domain role, its shared folders and printers and the
// Remote Desktop mode; this file turns those facts into roles with the
// evidence for each. It is untagged so go test covers it on any platform.

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	preflightCheckRoles = "roles"

	vmRoleSQL      = "sql"
	vmRoleDC       = "dc"
	vmRoleDNS      = "dns"
	vmRoleDHCP     = "dhcp"
	vmRoleIIS      = "iis"
	vmRoleFile     = "file"
	vmRolePrint    = "print"
	vmRoleHyperV   = "hyperv"
	vmRoleExchange = "exchange"
	vmRoleRDS      = "rds"
	vmRoleCA       = "ca"

	// vmRoleScanEvery is how old a successful scan may be before the
	// automatic detection reads the server again; a failed one is tried
	// again after vmRoleRetryEvery.
	vmRoleScanEvery  = 24 * time.Hour
	vmRoleRetryEvery = 6 * time.Hour
	// vmRoleAutoMax is the most VMs one automatic pass reads.
	vmRoleAutoMax = 200
)

// vmRoleOrder is every role this application detects, in the order badges
// are drawn. The page's roleKinds lists the same keys.
var vmRoleOrder = []string{vmRoleSQL, vmRoleDC, vmRoleExchange, vmRoleDNS, vmRoleDHCP, vmRoleCA, vmRoleIIS, vmRoleRDS, vmRoleHyperV, vmRoleFile, vmRolePrint}

// vmRoleNames are the plain names of the roles.
var vmRoleNames = map[string]string{
	vmRoleSQL:      "SQL Server",
	vmRoleDC:       "Domain controller",
	vmRoleDNS:      "DNS server",
	vmRoleDHCP:     "DHCP server",
	vmRoleIIS:      "Web server (IIS)",
	vmRoleFile:     "File server",
	vmRolePrint:    "Print server",
	vmRoleHyperV:   "Hyper-V host",
	vmRoleExchange: "Exchange Server",
	vmRoleRDS:      "Remote Desktop server",
	vmRoleCA:       "Certificate authority",
}

// vmRoleServices maps a role to the Windows services that show it is
// installed. A service set to Disabled does not count.
var vmRoleServices = map[string][]string{
	vmRoleSQL:      {"MSSQLSERVER", "MSSQL$*"},
	vmRoleDC:       {"NTDS"},
	vmRoleDNS:      {"DNS"},
	vmRoleDHCP:     {"DHCPServer"},
	vmRoleIIS:      {"W3SVC"},
	vmRoleHyperV:   {"vmms"},
	vmRoleExchange: {"MSExchangeIS", "MSExchangeTransport", "MSExchangeFrontEndTransport"},
	vmRoleRDS:      {"Tssdis", "TermServLicensing", "TSGateway"},
	vmRoleCA:       {"CertSvc"},
}

// vmRoleHit is one role found, with what showed it.
type vmRoleHit struct {
	Role     string `json:"role"`
	Evidence string `json:"evidence"`
}

// vmRoleScan is a VM's last role detection, kept with the VM in the
// inventory and in VMware\<server>\roles.json.
type vmRoleScan struct {
	CheckedAt    time.Time   `json:"checkedAt"`
	Computer     string      `json:"computer"`
	Via          string      `json:"via"`
	Error        string      `json:"error,omitempty"`
	ErrorSummary string      `json:"errorSummary,omitempty"`
	Found        []vmRoleHit `json:"found,omitempty"`
	// TriedAt and TryError are a later try that could not reach Windows;
	// the roles found before are kept.
	TriedAt  time.Time `json:"triedAt,omitempty"`
	TryError string    `json:"tryError,omitempty"`
}

// mergeRoleScan keeps what Windows said before when a new try could not
// reach it.
func mergeRoleScan(old, next *vmRoleScan) *vmRoleScan {
	if next == nil {
		return old
	}
	if next.Error == "" || !old.ok() {
		return next
	}
	kept := *old
	kept.TriedAt, kept.TryError = next.CheckedAt, next.ErrorSummary
	return &kept
}

// ok is true when the scan reached Windows.
func (s *vmRoleScan) ok() bool { return s != nil && s.Error == "" && !s.CheckedAt.IsZero() }

// vmPreflightRoleFacts is what the roles check reads inside the server.
type vmPreflightRoleFacts struct {
	Checked bool `json:"checked"`
	// DomainRole is Win32_ComputerSystem.DomainRole: 4 and 5 are domain
	// controllers.
	DomainRole int             `json:"domainRole"`
	Services   []vmRoleService `json:"services,omitempty"`
	// Shares are the folders shared to the network, administrative shares
	// left out.
	Shares         preflightStrings `json:"shares,omitempty"`
	SharedPrinters preflightStrings `json:"sharedPrinters,omitempty"`
	// RDSMode is Win32_TerminalServiceSetting.TerminalServerMode: 1 is a
	// Remote Desktop Session Host, 0 remote administration, -1 not read.
	RDSMode int              `json:"rdsMode"`
	Errors  preflightStrings `json:"errors,omitempty"`
}

type vmRoleService struct {
	Name      string `json:"name"`
	State     string `json:"state"`
	StartMode string `json:"startMode"`
}

// vmRoleServiceMatches is true when a service name matches a pattern
// ("MSSQL$*" matches every named instance).
func vmRoleServiceMatches(name, pattern string) bool {
	if strings.HasSuffix(pattern, "*") {
		return len(name) > len(pattern)-1 && strings.EqualFold(name[:len(pattern)-1], pattern[:len(pattern)-1])
	}
	return strings.EqualFold(name, pattern)
}

// vmRoleShareSkip are shares Windows or a role makes by itself, which do
// not make a server a file server.
var vmRoleShareSkip = map[string]bool{"netlogon": true, "sysvol": true, "print$": true, "certenroll": true, "wsuscontent": true, "updateservicespackages": true}

// vmRolesFromFacts turns the roles check's facts into roles with their
// evidence, in vmRoleOrder.
func vmRolesFromFacts(f *vmPreflightRoleFacts) []vmRoleHit {
	if f == nil || !f.Checked {
		return nil
	}
	found := map[string][]string{}
	for role, patterns := range vmRoleServices {
		for _, service := range f.Services {
			if strings.EqualFold(service.StartMode, "Disabled") {
				continue
			}
			for _, pattern := range patterns {
				if vmRoleServiceMatches(service.Name, pattern) {
					state := strings.ToLower(strings.TrimSpace(service.State))
					if state == "" {
						state = "installed"
					}
					found[role] = append(found[role], fmt.Sprintf("service %s (%s)", service.Name, state))
					break
				}
			}
		}
	}
	if f.DomainRole >= 4 {
		found[vmRoleDC] = append([]string{"Windows says it is a domain controller"}, found[vmRoleDC]...)
	}
	shares := []string{}
	for _, share := range f.Shares {
		share = strings.TrimSpace(share)
		if share == "" || strings.HasSuffix(share, "$") || vmRoleShareSkip[strings.ToLower(share)] {
			continue
		}
		shares = append(shares, share)
	}
	if len(shares) > 0 {
		found[vmRoleFile] = append(found[vmRoleFile], vmRoleListText(len(shares), "shared folder", "shared folders", shares))
	}
	printers := []string{}
	for _, printer := range f.SharedPrinters {
		if printer = strings.TrimSpace(printer); printer != "" {
			printers = append(printers, printer)
		}
	}
	if len(printers) > 0 {
		found[vmRolePrint] = append(found[vmRolePrint], vmRoleListText(len(printers), "shared printer", "shared printers", printers))
	}
	if f.RDSMode == 1 {
		found[vmRoleRDS] = append([]string{"Remote Desktop Session Host"}, found[vmRoleRDS]...)
	}
	out := []vmRoleHit{}
	for _, role := range vmRoleOrder {
		if evidence := found[role]; len(evidence) > 0 {
			out = append(out, vmRoleHit{Role: role, Evidence: strings.Join(evidence, "; ")})
		}
	}
	return out
}

func vmRoleListText(count int, one, many string, names []string) string {
	sorted := append([]string{}, names...)
	sort.Strings(sorted)
	shown := sorted
	if len(shown) > 5 {
		shown = shown[:5]
	}
	text := vmPlural(count, one, many) + ": " + strings.Join(shown, ", ")
	if len(sorted) > len(shown) {
		text += fmt.Sprintf(" and %d more", len(sorted)-len(shown))
	}
	return text
}

// vmRoleScanFrom makes a scan from one run of the roles check.
func vmRoleScanFrom(computer, via string, facts *vmPreflightFacts, runErr error, now time.Time) *vmRoleScan {
	scan := &vmRoleScan{CheckedAt: now.UTC(), Computer: computer, Via: via}
	if runErr != nil {
		scan.Error = runErr.Error()
		scan.ErrorSummary = preflightErrorSummary(computer, via, scan.Error)
		return scan
	}
	if facts == nil || facts.Roles == nil || !facts.Roles.Checked {
		scan.Error = "The server answered but its roles were not read."
		scan.ErrorSummary = scan.Error
		return scan
	}
	scan.Found = vmRolesFromFacts(facts.Roles)
	return scan
}

// applyRoleScans puts saved scans on an inventory's VMs. A scan already on
// a VM is kept unless the saved one is newer.
func applyRoleScans(inventory *vmInventory, saved map[string]*vmRoleScan) int {
	if inventory == nil || len(saved) == 0 {
		return 0
	}
	applied := 0
	for index := range inventory.VMs {
		vm := &inventory.VMs[index]
		scan := saved[vm.ID]
		if scan == nil || (vm.RoleScan != nil && !vmRoleScanTime(scan).After(vmRoleScanTime(vm.RoleScan))) {
			continue
		}
		vm.RoleScan = mergeRoleScan(vm.RoleScan, scan)
		applied++
	}
	return applied
}

// vmFoundRoles is what Windows itself says the VM runs: the last role
// scan, else the SQL Server and DC check. A name never counts.
func vmFoundRoles(vm vmMachine) []vmRoleHit {
	if vm.RoleScan.ok() {
		return vm.RoleScan.Found
	}
	out := []vmRoleHit{}
	if vm.Preflight.sqlServer() {
		out = append(out, vmRoleHit{Role: vmRoleSQL, Evidence: vmPlural(len(vm.Preflight.Facts.SQL.Instances), "SQL Server instance", "SQL Server instances")})
	}
	if vm.Preflight.domainController() {
		out = append(out, vmRoleHit{Role: vmRoleDC, Evidence: "Windows says it is a domain controller"})
	}
	return out
}

// vmRolesKnown is true when Windows was read for the VM's roles, so an
// empty list means it runs none of them.
func vmRolesKnown(vm vmMachine) bool {
	if vm.RoleScan.ok() {
		return true
	}
	p := vm.Preflight
	return p != nil && p.Error == "" && p.Facts != nil && p.Facts.SQL != nil && p.Facts.SQL.Checked && p.Facts.DC != nil && p.Facts.DC.Checked
}

// vmRoleHas is true when hits hold role.
func vmRoleHas(hits []vmRoleHit, role string) bool {
	for _, hit := range hits {
		if hit.Role == role {
			return true
		}
	}
	return false
}

// vmRoleFoundText says how roles were found, for the tooltip and details.
func vmRoleFoundText(vm vmMachine) string {
	if vm.RoleScan.ok() {
		return "Found inside Windows on " + vm.RoleScan.CheckedAt.Format("2006-01-02") + "."
	}
	return "Found by the SQL Server and DC check."
}

// vmRoleDue says whether the automatic detection should read this VM now:
// a running Windows VM whose name or address is known, never read, read
// more than vmRoleScanEvery ago, or not reached more than vmRoleRetryEvery
// ago.
func vmRoleDue(vm vmMachine, now time.Time) bool {
	if vm.Template || !strings.EqualFold(vm.PowerState, "poweredOn") || classifyGuestOS(vm).Family != "windows" || lxIsLinux(vm) {
		return false
	}
	if preflightComputerFor(vm) == "" {
		return false
	}
	scan := vm.RoleScan
	if scan == nil || scan.CheckedAt.IsZero() {
		return true
	}
	if scan.Error != "" {
		return now.Sub(scan.CheckedAt) >= vmRoleRetryEvery
	}
	if !scan.TriedAt.IsZero() && now.Sub(scan.TriedAt) < vmRoleRetryEvery {
		return false
	}
	return now.Sub(scan.CheckedAt) >= vmRoleScanEvery
}

// vmRoleScanSummary is one line for the log.
func vmRoleScanSummary(scan *vmRoleScan) string {
	if scan == nil {
		return ""
	}
	if scan.Error != "" {
		return "roles not read: " + scan.ErrorSummary
	}
	if len(scan.Found) == 0 {
		return "no server roles found"
	}
	names := []string{}
	for _, hit := range scan.Found {
		names = append(names, vmRoleNames[hit.Role])
	}
	return "roles found: " + strings.Join(names, ", ")
}

// vmRoleScanTime is when a scan last tried.
func vmRoleScanTime(scan *vmRoleScan) time.Time {
	if scan.TriedAt.After(scan.CheckedAt) {
		return scan.TriedAt
	}
	return scan.CheckedAt
}

// preflightWithRoles adds the roles check to every run of the SQL Server and
// DC check, so a check also reads which roles the server runs.
func preflightWithRoles(checks []string) []string {
	for _, check := range checks {
		if check == preflightCheckRoles {
			return checks
		}
	}
	return append(append([]string{}, checks...), preflightCheckRoles)
}

// vmRoleBadges are the roles the page shows beside a VM: the roles Windows
// said it runs, with the SQL Server and domain controller roles as the
// operator set them when they did (setting as in rcRolesFor). A name alone
// gives no badge.
func vmRoleBadges(vm vmMachine, setting string) []vmRoleHit {
	if lxIsLinux(vm) {
		return nil
	}
	out := []vmRoleHit{}
	explicit := setting != ""
	for _, hit := range vmFoundRoles(vm) {
		if explicit && (hit.Role == vmRoleSQL || hit.Role == vmRoleDC) {
			continue
		}
		out = append(out, hit)
	}
	if explicit && setting != rcRoleNone {
		set := []vmRoleHit{}
		for _, role := range strings.Split(setting, ",") {
			set = append(set, vmRoleHit{Role: role, Evidence: "Set by you"})
		}
		out = append(set, out...)
	}
	sort.SliceStable(out, func(i, j int) bool { return vmRoleRank(out[i].Role) < vmRoleRank(out[j].Role) })
	return out
}

func vmRoleRank(role string) int {
	for index, known := range vmRoleOrder {
		if known == role {
			return index
		}
	}
	return len(vmRoleOrder)
}
