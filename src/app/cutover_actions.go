package main

// Cutover actions (AGENTS.md rule 119): what a migration plan does around
// each VM's cutover besides the move itself. A new address for the new VM
// (put on by the automatic fix-up instead of the recorded one), Windows DNS
// A and PTR records moved from the old address to the new one (previewed,
// approved, recorded first and put back by Roll back), services restarted
// in order and one command run inside the new VM after the fix-up, and a
// script of the operator's own on this computer before and after the
// cutover. Everything here is untagged so the rules are tested everywhere;
// cutover_actions_windows.go runs them.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// cxSettings are one migration plan's cutover actions.
type cxSettings struct {
	DNS cxDNSSettings `json:"dns"`
	// PreScript runs on this computer before each VM's cutover, before the
	// guest is shut down; when it fails the cutover does not start.
	PreScript string `json:"preScript,omitempty"`
	// PostScript runs on this computer after each VM's cutover, once its
	// fix-up has finished (or right after the new VM is made without one).
	PostScript string `json:"postScript,omitempty"`
	// ScriptMinutes limits each script; 0 is cxScriptDefault.
	ScriptMinutes int    `json:"scriptMinutes,omitempty"`
	VMs           []cxVM `json:"vms,omitempty"`
}

type cxDNSSettings struct {
	// Enabled moves each VM's DNS records when its address changes.
	Enabled bool `json:"enabled"`
	// Server is the Windows DNS server the records are changed on.
	Server string `json:"server,omitempty"`
	// Zone is the forward zone for names given without one.
	Zone string `json:"zone,omitempty"`
	// Auto applies, at the cutover, the changes approved in the preview
	// when the DNS server still holds exactly what was previewed. Without
	// it, or when anything differs, the changes wait on the VM's row.
	Auto bool `json:"auto,omitempty"`
	// Approved holds the approved change list's hash per VM ID.
	Approved   map[string]string `json:"approved,omitempty"`
	ApprovedAt time.Time         `json:"approvedAt,omitempty"`
}

// cxVM is one VM's cutover actions.
type cxVM struct {
	VMID string `json:"vmId"`
	Name string `json:"name"`
	// NIC is the adapter (1 is the first) that takes Address.
	NIC int `json:"nic,omitempty"`
	// Address is the new IPv4 address with its prefix (address/prefix);
	// empty keeps the recorded one.
	Address    string   `json:"address,omitempty"`
	Gateway    string   `json:"gateway,omitempty"`
	DNSServers []string `json:"dnsServers,omitempty"`
	// HostName is the DNS name to move (a short name or a full name);
	// empty is the VM's guest host name.
	HostName string `json:"hostName,omitempty"`
	// Services are restarted in this order after the fix-up.
	Services []string `json:"services,omitempty"`
	// Command runs inside the new VM (cmd.exe /c) after the services.
	Command        string `json:"command,omitempty"`
	CommandMinutes int    `json:"commandMinutes,omitempty"`
}

const (
	cxScriptDefault  = 10
	cxScriptMax      = 120
	cxCommandDefault = 5
	cxCommandMax     = 60
	cxMaxServices    = 20
	cxMaxCommand     = 2000
)

var (
	cxServicePattern = regexp.MustCompile(`^[A-Za-z0-9_.$#@+\- ]{1,256}$`)
	cxHostPattern    = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9\-]{0,61}[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9\-]{0,61}[A-Za-z0-9])?)*$`)
	cxScriptExts     = map[string]bool{".ps1": true, ".cmd": true, ".bat": true, ".exe": true}
)

// cxEmpty is true when the settings do nothing.
func cxEmpty(s *cxSettings) bool {
	if s == nil {
		return true
	}
	if s.DNS.Enabled || s.PreScript != "" || s.PostScript != "" {
		return false
	}
	for _, vm := range s.VMs {
		if vm.Address != "" || len(vm.Services) > 0 || vm.Command != "" {
			return false
		}
	}
	return true
}

// cxFor returns one VM's actions, or nil.
func (s *cxSettings) cxFor(vmID string) *cxVM {
	if s == nil {
		return nil
	}
	for index := range s.VMs {
		if strings.EqualFold(s.VMs[index].VMID, vmID) {
			return &s.VMs[index]
		}
	}
	return nil
}

// cxCheckScriptPath accepts a full path to a .ps1, .cmd, .bat or .exe file
// on a local drive or share; the file itself is checked when it runs.
func cxCheckScriptPath(path string) error {
	if path == "" {
		return nil
	}
	if strings.ContainsAny(path, "\"\r\n\t*?<>|") || strings.Contains(path, "..") {
		return errors.New("the script path holds characters a path cannot")
	}
	drive := len(path) > 3 && ((path[0] >= 'A' && path[0] <= 'Z') || (path[0] >= 'a' && path[0] <= 'z')) && path[1] == ':' && path[2] == '\\'
	if !drive && !strings.HasPrefix(path, `\\`) {
		return errors.New("give the script's full path, such as C:\\Scripts\\after-cutover.ps1")
	}
	if !cxScriptExts[strings.ToLower(filepath.Ext(path))] {
		return errors.New("the script must be a .ps1, .cmd, .bat or .exe file")
	}
	return nil
}

// cxCheck validates and tidies the settings (names trimmed, defaults set).
func cxCheck(s *cxSettings) error {
	if s == nil {
		return nil
	}
	s.PreScript, s.PostScript = strings.TrimSpace(s.PreScript), strings.TrimSpace(s.PostScript)
	if err := cxCheckScriptPath(s.PreScript); err != nil {
		return fmt.Errorf("before cutover: %v", err)
	}
	if err := cxCheckScriptPath(s.PostScript); err != nil {
		return fmt.Errorf("after cutover: %v", err)
	}
	if s.ScriptMinutes < 0 || s.ScriptMinutes > cxScriptMax {
		return fmt.Errorf("scripts may run 1 to %d minutes", cxScriptMax)
	}
	s.DNS.Server, s.DNS.Zone = strings.TrimSpace(s.DNS.Server), strings.Trim(strings.TrimSpace(strings.ToLower(s.DNS.Zone)), ".")
	if s.DNS.Enabled {
		if s.DNS.Server == "" || !cxHostPattern.MatchString(s.DNS.Server) {
			if net.ParseIP(s.DNS.Server) == nil {
				return errors.New("name the Windows DNS server whose records change")
			}
		}
		if s.DNS.Zone != "" && !cxHostPattern.MatchString(s.DNS.Zone) {
			return errors.New("the DNS zone is not a valid name")
		}
	}
	seen := map[string]bool{}
	for index := range s.VMs {
		vm := &s.VMs[index]
		vm.VMID, vm.Name = strings.TrimSpace(vm.VMID), strings.TrimSpace(vm.Name)
		if vm.VMID == "" || seen[strings.ToLower(vm.VMID)] {
			return errors.New("each VM's cutover actions need the VM once")
		}
		seen[strings.ToLower(vm.VMID)] = true
		label := vmNonEmpty(vm.Name, vm.VMID)
		if vm.NIC < 0 || vm.NIC > 10 {
			return fmt.Errorf("%s: choose one of its network adapters", label)
		}
		vm.Address, vm.Gateway = strings.TrimSpace(vm.Address), strings.TrimSpace(vm.Gateway)
		if vm.Address != "" {
			ip, prefix, err := parseIPv4WithMask(vm.Address)
			if err != nil {
				return fmt.Errorf("%s: the new address: %v", label, err)
			}
			if prefix < 8 || prefix > 30 {
				return fmt.Errorf("%s: give the new address with its subnet mask", label)
			}
			vm.Address = fmt.Sprintf("%s/%d", ip, prefix)
			if vm.NIC == 0 {
				vm.NIC = 1
			}
			if vm.Gateway != "" {
				gw := net.ParseIP(vm.Gateway).To4()
				_, subnet, _ := net.ParseCIDR(vm.Address)
				if gw == nil || subnet == nil || !subnet.Contains(gw) {
					return fmt.Errorf("%s: the gateway %s is not in %s", label, vm.Gateway, ipMaskText(vm.Address))
				}
			}
		} else if vm.Gateway != "" || len(vm.DNSServers) > 0 {
			return fmt.Errorf("%s: a new gateway or DNS servers need a new address", label)
		}
		servers := []string{}
		for _, server := range vm.DNSServers {
			server = strings.TrimSpace(server)
			if server == "" {
				continue
			}
			if net.ParseIP(server).To4() == nil {
				return fmt.Errorf("%s: %s is not an IPv4 DNS server address", label, server)
			}
			servers = append(servers, server)
		}
		vm.DNSServers = servers
		vm.HostName = strings.Trim(strings.TrimSpace(strings.ToLower(vm.HostName)), ".")
		if vm.HostName != "" && !cxHostPattern.MatchString(vm.HostName) {
			return fmt.Errorf("%s: %s is not a DNS name", label, vm.HostName)
		}
		services := []string{}
		for _, name := range vm.Services {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			if !cxServicePattern.MatchString(name) {
				return fmt.Errorf("%s: %q is not a service name", label, name)
			}
			services = append(services, name)
		}
		if len(services) > cxMaxServices {
			return fmt.Errorf("%s: restart at most %d services", label, cxMaxServices)
		}
		vm.Services = services
		vm.Command = strings.TrimSpace(vm.Command)
		if len(vm.Command) > cxMaxCommand || strings.ContainsAny(vm.Command, "\r\n\x00") {
			return fmt.Errorf("%s: the command must be one line of at most %d characters", label, cxMaxCommand)
		}
		if vm.CommandMinutes < 0 || vm.CommandMinutes > cxCommandMax {
			return fmt.Errorf("%s: the command may run 1 to %d minutes", label, cxCommandMax)
		}
	}
	return nil
}

// cxScriptLimit is how long a script may run.
func cxScriptLimit(s *cxSettings) time.Duration {
	if s == nil || s.ScriptMinutes <= 0 {
		return cxScriptDefault * time.Minute
	}
	return time.Duration(s.ScriptMinutes) * time.Minute
}

// cxGuestReIP is one new address the fix-up puts on instead of the
// recorded one, matched by the adapter's MAC address inside the old guest.
type cxGuestReIP struct {
	Capture    string   `json:"capture"`
	Address    string   `json:"address"`
	Prefix     int      `json:"prefix"`
	Gateway    string   `json:"gateway,omitempty"`
	DNSServers []string `json:"dns,omitempty"`
}

type cxGuestCommand struct {
	Text    string `json:"text"`
	Seconds int    `json:"seconds"`
}

// cxGuestExtra is what the fix-up plan file carries for one VM's actions.
type cxGuestExtra struct {
	ReIP     []cxGuestReIP   `json:"reip,omitempty"`
	Services []string        `json:"services,omitempty"`
	Command  *cxGuestCommand `json:"command,omitempty"`
}

// cxGuestExtraFor builds the fix-up's part of one VM's actions.
func cxGuestExtraFor(vm vmMachine, actions *cxVM) (cxGuestExtra, error) {
	extra := cxGuestExtra{}
	if actions == nil {
		return extra, nil
	}
	if actions.Address != "" {
		index := actions.NIC - 1
		if index < 0 || index >= len(vm.NICs) {
			return extra, fmt.Errorf("%s has no network adapter %d", vm.Name, actions.NIC)
		}
		mac := guestMACFromVMware(vmNonEmpty(vm.NICs[index].MACInGuest, vm.NICs[index].MAC))
		if mac == "" {
			return extra, fmt.Errorf("the MAC address of %s's adapter %d is not known; read its server again in Discovery", vm.Name, actions.NIC)
		}
		ip, prefix, err := parseIPv4WithMask(actions.Address)
		if err != nil {
			return extra, err
		}
		extra.ReIP = append(extra.ReIP, cxGuestReIP{Capture: mac, Address: ip, Prefix: prefix, Gateway: actions.Gateway, DNSServers: actions.DNSServers})
	}
	extra.Services = append(extra.Services, actions.Services...)
	if actions.Command != "" {
		minutes := actions.CommandMinutes
		if minutes <= 0 {
			minutes = cxCommandDefault
		}
		extra.Command = &cxGuestCommand{Text: actions.Command, Seconds: minutes * 60}
	}
	return extra, nil
}

// guestAutoFixPlanWith is guestAutoFixPlan with a VM's cutover actions.
func guestAutoFixPlanWith(vm vmMachine, options guestAutoFixOptions, extra cxGuestExtra) ([]byte, error) {
	base, err := guestAutoFixPlan(vm, options)
	if err != nil || (len(extra.ReIP) == 0 && len(extra.Services) == 0 && extra.Command == nil) {
		return base, err
	}
	var plan map[string]any
	if err := json.Unmarshal(base, &plan); err != nil {
		return nil, err
	}
	if len(extra.ReIP) > 0 {
		plan["reip"] = extra.ReIP
	}
	if len(extra.Services) > 0 {
		plan["services"] = extra.Services
	}
	if extra.Command != nil {
		plan["command"] = extra.Command
	}
	return json.Marshal(plan)
}

// cxOldAddress is the VM's recorded IPv4 address on the chosen adapter
// (with its prefix when the inventory has one).
func cxOldAddress(vm vmMachine, nic int) string {
	index := nic - 1
	if nic <= 0 {
		index = 0
	}
	if index >= 0 && index < len(vm.NICs) {
		for _, list := range [][]string{vm.NICs[index].StaticAddresses, vm.NICs[index].IPAddresses} {
			for _, address := range list {
				ip := address
				if slash := strings.Index(ip, "/"); slash >= 0 {
					ip = ip[:slash]
				}
				if parsed := net.ParseIP(ip); parsed != nil && parsed.To4() != nil && !parsed.IsLinkLocalUnicast() {
					return address
				}
			}
		}
	}
	if ip := net.ParseIP(vm.IPAddress); ip != nil && ip.To4() != nil && nic <= 1 {
		return vm.IPAddress
	}
	return ""
}

func cxBareIP(address string) string {
	if slash := strings.Index(address, "/"); slash >= 0 {
		return address[:slash]
	}
	return address
}

// cxDNSItem is one VM's DNS question: move name from Old to New.
type cxDNSItem struct {
	Key  string `json:"key"`
	VM   string `json:"vm"`
	Name string `json:"name"`
	Zone string `json:"zone"`
	Old  string `json:"old"`
	New  string `json:"new"`
}

// cxDNSItemFor works out one VM's DNS item, or why it has none.
func cxDNSItemFor(vm vmMachine, actions *cxVM, dns cxDNSSettings) (cxDNSItem, string) {
	item := cxDNSItem{Key: vm.ID, VM: vm.Name}
	if actions == nil || actions.Address == "" {
		return item, "its address does not change"
	}
	item.New = cxBareIP(actions.Address)
	item.Old = cxBareIP(cxOldAddress(vm, actions.NIC))
	if item.Old == "" {
		return item, "its old address was not recorded when its server was read"
	}
	if item.Old == item.New {
		return item, "its address does not change"
	}
	name := vmNonEmpty(actions.HostName, strings.ToLower(strings.TrimSpace(vm.GuestHostName)))
	if name == "" {
		name = strings.ToLower(vm.Name)
	}
	name = strings.Trim(name, ".")
	zone := dns.Zone
	if dot := strings.Index(name, "."); dot > 0 {
		if zone == "" || !strings.HasSuffix(name, "."+zone) {
			zone = name[dot+1:]
		}
		name = strings.TrimSuffix(name, "."+zone)
	}
	if zone == "" && len(vm.NICs) > 0 {
		zone = strings.ToLower(strings.Trim(vm.NICs[0].DNSSuffix, "."))
	}
	if zone == "" {
		return item, "no DNS zone is known for it: type the zone or a full name"
	}
	if !cxHostPattern.MatchString(name) {
		return item, name + " is not a DNS name"
	}
	item.Name, item.Zone = name, zone
	return item, ""
}

// cxDNSRead is what the DNS server holds for one item.
type cxDNSRead struct {
	Key        string   `json:"key"`
	ZoneFound  bool     `json:"zoneFound"`
	A          []string `json:"a"`
	OldReverse string   `json:"oldReverse"`
	OldPtrName string   `json:"oldPtrName"`
	OldPtr     []string `json:"oldPtr"`
	NewReverse string   `json:"newReverse"`
	NewPtrName string   `json:"newPtrName"`
	NewPtr     []string `json:"newPtr"`
	Error      string   `json:"error,omitempty"`
}

// cxDNSChange is one record added or removed. Data is an IPv4 address for
// A and a full name for PTR.
type cxDNSChange struct {
	Op   string `json:"op"` // add, remove
	Type string `json:"type"`
	Zone string `json:"zone"`
	Name string `json:"name"`
	Data string `json:"data"`
	// State and Message are filled when it is applied: done, met (already
	// so), failed or skipped.
	State   string `json:"state,omitempty"`
	Message string `json:"message,omitempty"`
}

func (c cxDNSChange) Text() string {
	record := c.Type + " " + c.Name + "." + c.Zone + " → " + c.Data
	if c.Type == "PTR" {
		record = "PTR " + c.Name + "." + c.Zone + " → " + c.Data
	}
	if c.Op == "add" {
		return "Add " + record
	}
	return "Remove " + record
}

// cxDNSPreview is one VM's previewed DNS change list.
type cxDNSPreview struct {
	Key     string        `json:"key"`
	VM      string        `json:"vm"`
	FQDN    string        `json:"fqdn,omitempty"`
	Old     string        `json:"old,omitempty"`
	New     string        `json:"new,omitempty"`
	Changes []cxDNSChange `json:"changes"`
	Notes   []string      `json:"notes,omitempty"`
	// Block says why nothing can be changed for it.
	Block string `json:"block,omitempty"`
	Hash  string `json:"hash,omitempty"`
}

func cxSame(a, b string) bool {
	return strings.EqualFold(strings.Trim(a, "."), strings.Trim(b, "."))
}

func cxHas(list []string, value string) bool {
	for _, v := range list {
		if cxSame(v, value) {
			return true
		}
	}
	return false
}

// cxDNSPlan turns what the server holds into the change list: add the new
// A record first, then remove the old one (so the name always resolves),
// then add the new PTR and remove the old PTR that names this host.
// Records for other hosts or addresses are never touched.
func cxDNSPlan(item cxDNSItem, read cxDNSRead) cxDNSPreview {
	fqdn := item.Name + "." + item.Zone
	p := cxDNSPreview{Key: item.Key, VM: item.VM, FQDN: fqdn, Old: item.Old, New: item.New, Changes: []cxDNSChange{}}
	switch {
	case read.Error != "":
		p.Block = read.Error
	case !read.ZoneFound:
		p.Block = "the DNS server has no zone " + item.Zone
	}
	if p.Block != "" {
		return p
	}
	if !cxHas(read.A, item.New) {
		p.Changes = append(p.Changes, cxDNSChange{Op: "add", Type: "A", Zone: item.Zone, Name: item.Name, Data: item.New})
	}
	if cxHas(read.A, item.Old) {
		p.Changes = append(p.Changes, cxDNSChange{Op: "remove", Type: "A", Zone: item.Zone, Name: item.Name, Data: item.Old})
	}
	for _, other := range read.A {
		if !cxSame(other, item.Old) && !cxSame(other, item.New) {
			p.Notes = append(p.Notes, fqdn+" also has the A record "+other+", which is left as it is.")
		}
	}
	if read.NewReverse == "" {
		p.Notes = append(p.Notes, "No reverse zone holds "+item.New+", so no PTR record is added for it.")
	} else if !cxHas(read.NewPtr, fqdn) {
		p.Changes = append(p.Changes, cxDNSChange{Op: "add", Type: "PTR", Zone: read.NewReverse, Name: read.NewPtrName, Data: fqdn})
	}
	if read.OldReverse != "" && cxHas(read.OldPtr, fqdn) {
		p.Changes = append(p.Changes, cxDNSChange{Op: "remove", Type: "PTR", Zone: read.OldReverse, Name: read.OldPtrName, Data: fqdn})
	}
	for _, other := range read.OldPtr {
		if !cxSame(other, fqdn) {
			p.Notes = append(p.Notes, item.Old+" also points to "+other+", which is left as it is.")
		}
	}
	if len(p.Changes) == 0 {
		p.Notes = append(p.Notes, "DNS already points "+fqdn+" at "+item.New+".")
	}
	p.Hash = cxDNSHash(item.Key, p.Changes)
	return p
}

// cxDNSHash is the hash of one VM's change list, which an approval names.
func cxDNSHash(key string, changes []cxDNSChange) string {
	lines := []string{strings.ToLower(key)}
	for _, c := range changes {
		lines = append(lines, strings.ToLower(strings.Join([]string{c.Op, c.Type, c.Zone, c.Name, strings.Trim(c.Data, ".")}, "|")))
	}
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(sum[:])
}

// cxDNSUndo is the change list that puts back what the applied changes did,
// newest first.
func cxDNSUndo(applied []cxDNSChange) []cxDNSChange {
	undo := []cxDNSChange{}
	for index := len(applied) - 1; index >= 0; index-- {
		c := applied[index]
		if c.State != "done" {
			continue
		}
		back := cxDNSChange{Type: c.Type, Zone: c.Zone, Name: c.Name, Data: c.Data, Op: "add"}
		if c.Op == "add" {
			back.Op = "remove"
		}
		undo = append(undo, back)
	}
	// Add before remove again, so the name never resolves to nothing.
	sort.SliceStable(undo, func(i, j int) bool { return undo[i].Op == "add" && undo[j].Op != "add" })
	return undo
}

// cxDNSRecordFile is what is saved before DNS is changed, so Roll back can
// put it back.
type cxDNSRecordFile struct {
	Server  string        `json:"server"`
	VM      string        `json:"vm"`
	SavedAt time.Time     `json:"savedAt"`
	Changes []cxDNSChange `json:"changes"`
}

// Step keys of a VM's cutover actions.
const (
	cxStepPre  = "pre"
	cxStepDNS  = "dns"
	cxStepPost = "post"
)

// cxStep states.
const (
	cxPending = "pending"
	cxRunning = "running"
	cxWaiting = "waiting" // needs the operator (DNS to approve)
	cxDone    = "done"
	cxFailed  = "failed"
	cxSkipped = "skipped"
)

type cxStep struct {
	Key     string    `json:"key"`
	Title   string    `json:"title"`
	State   string    `json:"state"`
	Message string    `json:"message,omitempty"`
	Output  string    `json:"output,omitempty"`
	At      time.Time `json:"at,omitempty"`
}

// cxStatus is one VM's cutover actions as the page shows them.
type cxStatus struct {
	VM       string    `json:"vm"`
	VMID     string    `json:"vmId"`
	HyperVID string    `json:"hyperVId,omitempty"`
	Host     string    `json:"host,omitempty"`
	PlanID   string    `json:"planId,omitempty"`
	Plan     string    `json:"plan,omitempty"`
	Started  time.Time `json:"started"`
	Steps    []cxStep  `json:"steps"`
	// Settings are the plan's actions at the cutover (scripts and DNS)
	// and this VM's own.
	Settings cxSettings `json:"-"`
	Saved    cxSettings `json:"settings"`
	// DNS is the change list waiting for approval, or the one applied.
	DNS       *cxDNSPreview `json:"dns,omitempty"`
	DNSRecord string        `json:"dnsRecord,omitempty"`
	// DNSItem is the name and addresses DNS moves; DNSWhy says why there is
	// none.
	DNSItem      *cxDNSItem `json:"dnsItem,omitempty"`
	DNSWhy       string     `json:"dnsWhy,omitempty"`
	OldAddress   string     `json:"oldAddress,omitempty"`
	NewAddress   string     `json:"newAddress,omitempty"`
	RecordFolder string     `json:"recordFolder,omitempty"`
}

func (s *cxStatus) step(key string) *cxStep {
	for index := range s.Steps {
		if s.Steps[index].Key == key {
			return &s.Steps[index]
		}
	}
	return nil
}

// cxStepGuest is the step that says a Linux VM's Windows-only actions were
// left out (cxDropWindowsOnly).
const cxStepGuest = "guest"

// cxLinuxNote says why a Linux VM gets no new address, service restarts or
// command: they run inside Windows through PowerShell Direct, and the Linux
// fix-up over SSH (rule 120) puts the recorded address back.
const cxLinuxNote = "Not available for Linux VMs: a new address, service restarts and a command run inside Windows. The Linux fix-up keeps the recorded address, so DNS records are not moved; the scripts still run."

// cxDropWindowsOnly clears a Linux VM's Windows-only actions (new address,
// gateway, DNS servers, services, command) and says whether any were set.
func cxDropWindowsOnly(vm *cxVM) bool {
	had := vm.Address != "" || vm.Gateway != "" || len(vm.DNSServers) > 0 || len(vm.Services) > 0 || vm.Command != ""
	vm.NIC, vm.Address, vm.Gateway, vm.DNSServers, vm.Services, vm.Command, vm.CommandMinutes = 0, "", "", nil, nil, "", 0
	return had
}

// cxStepsFor lists the steps a cutover runs for one VM.
func cxStepsFor(s *cxSettings, vm cxVM, inPreHook bool) []cxStep {
	steps := []cxStep{}
	if s == nil {
		return steps
	}
	if s.PreScript != "" {
		state := cxPending
		if inPreHook {
			state = cxRunning
		}
		steps = append(steps, cxStep{Key: cxStepPre, Title: "Before cutover: " + filepath.Base(s.PreScript), State: state})
	}
	if s.DNS.Enabled && vm.Address != "" {
		steps = append(steps, cxStep{Key: cxStepDNS, Title: "DNS records on " + s.DNS.Server, State: cxPending})
	}
	if s.PostScript != "" {
		steps = append(steps, cxStep{Key: cxStepPost, Title: "After cutover: " + filepath.Base(s.PostScript), State: cxPending})
	}
	return steps
}

// cxBoard keeps every VM's cutover actions, saved so a restart shows them.
type cxBoard struct {
	mu    sync.Mutex
	path  string
	items map[string]*cxStatus
}

func (b *cxBoard) key(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

func (b *cxBoard) Open(path string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.path = path
	if b.items == nil {
		b.items = map[string]*cxStatus{}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var list []cxStatus
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	for index := range list {
		item := list[index]
		item.Settings = item.Saved
		for s := range item.Steps {
			if item.Steps[s].State == cxRunning || item.Steps[s].State == cxPending {
				item.Steps[s].State, item.Steps[s].Message = cxFailed, "The application stopped before this step finished. Run it again from the VM's row."
			}
		}
		b.items[b.key(item.VM)] = &item
	}
	return nil
}

func (b *cxBoard) saveLocked() {
	if b.path == "" {
		return
	}
	list := make([]cxStatus, 0, len(b.items))
	for _, item := range b.items {
		copy := *item
		copy.Saved = item.Settings
		list = append(list, copy)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Started.After(list[j].Started) })
	if len(list) > 500 {
		list = list[:500]
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return
	}
	if os.MkdirAll(filepath.Dir(b.path), 0700) != nil {
		return
	}
	temp := b.path + ".tmp"
	if os.WriteFile(temp, data, 0600) == nil {
		os.Rename(temp, b.path)
	}
}

// Start records a VM's actions as its cutover begins (or its new VM is
// made). It replaces an older entry of the same VM.
func (b *cxBoard) Start(status cxStatus) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.items == nil {
		b.items = map[string]*cxStatus{}
	}
	if status.Started.IsZero() {
		status.Started = time.Now().UTC()
	}
	b.items[b.key(status.VM)] = &status
	b.saveLocked()
}

// Get returns a copy of a VM's entry.
func (b *cxBoard) Get(name string) *cxStatus {
	b.mu.Lock()
	defer b.mu.Unlock()
	item := b.items[b.key(name)]
	if item == nil {
		return nil
	}
	copy := *item
	copy.Steps = append([]cxStep(nil), item.Steps...)
	return &copy
}

// Change changes a VM's entry under the lock and saves it.
func (b *cxBoard) Change(name string, fn func(*cxStatus)) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	item := b.items[b.key(name)]
	if item == nil {
		return false
	}
	fn(item)
	b.saveLocked()
	return true
}

// SetStep sets one step of a VM's entry.
func (b *cxBoard) SetStep(name, key, state, message, output string) {
	b.Change(name, func(s *cxStatus) {
		if step := s.step(key); step != nil {
			step.State, step.Message, step.At = state, message, time.Now().UTC()
			if output != "" {
				step.Output = cxTail(output, 4000)
			}
		}
	})
}

// List returns every entry, newest first.
func (b *cxBoard) List() []cxStatus {
	b.mu.Lock()
	defer b.mu.Unlock()
	list := make([]cxStatus, 0, len(b.items))
	for _, item := range b.items {
		copy := *item
		copy.Saved = item.Settings
		list = append(list, copy)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Started.After(list[j].Started) })
	return list
}

func cxTail(text string, limit int) string {
	text = strings.TrimSpace(text)
	if len(text) <= limit {
		return text
	}
	return "…" + text[len(text)-limit:]
}

// cxScriptEnv are the variables a cutover script gets.
func cxScriptEnv(phase, plan, vm, oldAddress, newAddress, hyperVID, host, fixup string) []string {
	return []string{
		"SIMM_PHASE=" + phase,
		"SIMM_PLAN=" + plan,
		"SIMM_VM=" + vm,
		"SIMM_OLD_ADDRESS=" + oldAddress,
		"SIMM_NEW_ADDRESS=" + newAddress,
		"SIMM_HYPERV_ID=" + hyperVID,
		"SIMM_HOST=" + host,
		"SIMM_FIXUP=" + fixup,
	}
}
