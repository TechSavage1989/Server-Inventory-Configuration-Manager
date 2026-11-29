package main

// Backup coverage and the VM identity map for migrated VMs (2026-11-29,
// owner's verification spec, capabilities 6 and 7):
//
//   - For each migrated VM: which Acronis plans covered the source (the
//     VMware VM, or an agent inside it found by host name, address or MAC),
//     which plans cover the new Hyper-V VM, and the last successful backup.
//     A VM with no active plan, including one whose only plan is disabled,
//     fails; an agent inside the VM is detected so the new VM is never
//     offered a host-level plan as well. The one fix offered adds the new
//     Hyper-V VM to the plan its source was in, after approval.
//   - After a cutover, a first-backup check runs the next morning.
//   - The identity map lines up VM name, guest host name, addresses, MACs,
//     BIOS identity and the names in Acronis and the RMM, and explains
//     duplicate entries (the old VMware record beside the new one).
//
// Rules live here, untagged, so they are tested on any platform from
// recorded API answers and RMM exports. Nothing here changes anything.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"sort"
	"strings"
	"time"
)

const (
	bcCheckCoverage  = "backup.coverage"
	bcCheckFirstRun  = "backup.firstrun"
	idCheckDuplicate = "identity.duplicates"
	bcFixAddToPlan   = "backup.addtoplan"
	// bcFirstRunHour is the local hour of the next-morning check, and
	// bcFirstRunAfter how long after the cutover it can be at the soonest.
	bcFirstRunHour  = 8
	bcFirstRunAfter = 4 * time.Hour
)

// bcVM is one migrated VM, from a cutover record and the inventory.
type bcVM struct {
	Key        string    `json:"key"`
	Name       string    `json:"name"`
	NewName    string    `json:"newName"`
	NewKind    string    `json:"newKind,omitempty"`
	SourceKind string    `json:"sourceKind,omitempty"`
	CutoverAt  time.Time `json:"cutoverAt"`
	Hostname   string    `json:"hostname,omitempty"`
	IPs        []string  `json:"ips,omitempty"`
	MACs       []string  `json:"macs,omitempty"`
	BIOSUUID   string    `json:"biosUuid,omitempty"`
	BIOSSerial string    `json:"biosSerial,omitempty"`
	// OtherNames are names the VM was known by (the old VM renamed
	// MIGRATED - DO NOT POWER ON, the source name when the new VM's differs).
	OtherNames []string `json:"otherNames,omitempty"`
}

// bcVMFromRecord makes a bcVM from a cutover record and, when the inventory
// still holds it, the source VM.
func bcVMFromRecord(rec rbRecord, vm *vmMachine) bcVM {
	out := bcVM{Key: rec.ID, Name: rec.Source.Name, NewName: rec.New.Name, NewKind: rec.New.Kind, SourceKind: rec.Source.Kind, CutoverAt: rec.CutoverAt}
	if out.Name == "" {
		out.Name = rec.Name
	}
	if out.NewName == "" {
		out.NewName = out.Name
	}
	out.OtherNames = idUnique([]string{vmMigratedName(out.Name), rec.Name})
	if vm != nil {
		out.Hostname = vm.GuestHostName
		out.BIOSUUID, out.BIOSSerial = vm.BIOSUUID, vm.BIOSSerial
		ips, macs := map[string]bool{}, map[string]bool{}
		if ip := net.ParseIP(vm.IPAddress); ip != nil {
			ips[ip.String()] = true
		}
		for _, nic := range vm.NICs {
			for _, address := range append(append([]string{}, nic.IPAddresses...), nic.StaticAddresses...) {
				if ip := net.ParseIP(strings.Split(address, "/")[0]); ip != nil && !ip.IsLinkLocalUnicast() && !ip.IsLoopback() {
					ips[ip.String()] = true
				}
			}
			for _, mac := range []string{nic.MAC, nic.MACInGuest} {
				if m := idNormalizeMAC(mac); m != "" {
					macs[m] = true
				}
			}
		}
		out.IPs, out.MACs = idSortedKeys(ips), idSortedKeys(macs)
	}
	return out
}

// ---- small identity helpers ----

func idNormalizeMAC(value string) string {
	hex := strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'f':
			return r
		case r >= 'A' && r <= 'F':
			return r + 32
		}
		return -1
	}, value)
	if len(hex) != 12 || hex == "000000000000" {
		return ""
	}
	parts := make([]string, 6)
	for i := 0; i < 6; i++ {
		parts[i] = strings.ToUpper(hex[i*2 : i*2+2])
	}
	return strings.Join(parts, ":")
}

func idSortedKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for key := range set {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

func idUnique(values []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v == "" || seen[strings.ToLower(v)] {
			continue
		}
		seen[strings.ToLower(v)] = true
		out = append(out, v)
	}
	return out
}

// idShortName is a host name's first label, lower case; an IP address
// stays whole.
func idShortName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	if net.ParseIP(name) != nil {
		return name
	}
	if i := strings.IndexByte(name, '.'); i > 0 {
		name = name[:i]
	}
	return name
}

func idOverlap(a, b []string) string {
	set := map[string]bool{}
	for _, v := range a {
		set[strings.ToUpper(v)] = true
	}
	for _, v := range b {
		if set[strings.ToUpper(v)] {
			return v
		}
	}
	return ""
}

// idNames is every name a migrated VM may go by, as short names.
func (v bcVM) idNames() map[string]bool {
	out := map[string]bool{}
	for _, n := range append([]string{v.Name, v.NewName, v.Hostname}, v.OtherNames...) {
		if s := idShortName(n); s != "" {
			out[s] = true
		}
	}
	return out
}

// ---- matching Acronis resources to a VM ----

// bcMatch is an Acronis resource that belongs to a migrated VM.
type bcMatch struct {
	Resource acResource `json:"resource"`
	// Side is source (the old VM), new (the Hyper-V VM) or agent (an agent
	// inside the machine, which moves with it).
	Side string `json:"side"`
	By   string `json:"by"`
}

func bcVMNameMatches(v bcVM, name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" {
		return false
	}
	for _, candidate := range append([]string{v.Name, v.NewName}, v.OtherNames...) {
		if strings.EqualFold(strings.TrimSpace(candidate), n) {
			return true
		}
	}
	return false
}

// bcMatchResources finds the VM's resources. VM resources match by name;
// which side they are follows their hypervisor, and for a move between two
// platforms of the same kind, whether Acronis registered them after the
// cutover. Agents match by host name, then MAC, then address.
func bcMatchResources(snap *acSnapshot, v bcVM) []bcMatch {
	if snap == nil {
		return nil
	}
	names := v.idNames()
	out := []bcMatch{}
	for _, r := range snap.Resources {
		switch r.Kind {
		case acKindVMware, acKindHyperV, acKindVMOther:
			if !bcVMNameMatches(v, r.Name) {
				continue
			}
			side := "source"
			newKind := acKindHyperV
			if v.NewKind == rbMethodPlatform || v.NewKind == "platform" {
				newKind = acKindVMOther
			}
			sourceKind := acKindVMware
			if v.SourceKind == "hyperv" {
				sourceKind = acKindHyperV
			}
			switch {
			case r.Kind == newKind && r.Kind != sourceKind:
				side = "new"
			case r.Kind == sourceKind && r.Kind != newKind:
				side = "source"
			case !r.CreatedAt.IsZero() && r.CreatedAt.After(v.CutoverAt):
				side = "new"
			case strings.EqualFold(r.Name, v.NewName) && !strings.EqualFold(v.NewName, v.Name):
				side = "new"
			}
			out = append(out, bcMatch{Resource: r, Side: side, By: "VM name " + r.Name})
		case acKindAgent:
			by := ""
			for _, n := range []string{r.Hostname, r.Name} {
				if s := idShortName(n); s != "" && names[s] {
					by = "host name " + n
					break
				}
			}
			if by == "" {
				if mac := idOverlap(v.MACs, r.MACs); mac != "" {
					by = "MAC " + mac
				}
			}
			if by == "" {
				if ip := idOverlap(v.IPs, r.IPs); ip != "" {
					by = "address " + ip
				}
			}
			if by != "" {
				out = append(out, bcMatch{Resource: r, Side: "agent", By: by})
			}
		}
	}
	return out
}

// ---- coverage ----

type bcCover struct {
	ResourceID   string    `json:"resourceId"`
	ResourceName string    `json:"resourceName"`
	Via          string    `json:"via"`
	PlanID       string    `json:"planId"`
	PlanName     string    `json:"planName"`
	Enabled      bool      `json:"enabled"`
	LastSuccess  time.Time `json:"lastSuccess,omitempty"`
}

type bcFix struct {
	ID           string `json:"id"`
	PlanID       string `json:"planId"`
	PlanName     string `json:"planName"`
	ResourceID   string `json:"resourceId"`
	ResourceName string `json:"resourceName"`
	Text         string `json:"text"`
}

// bcRow is one migrated VM's backup coverage.
type bcRow struct {
	VM          bcVM          `json:"vm"`
	Matches     []bcMatch     `json:"matches"`
	SourceCover []bcCover     `json:"sourceCover"`
	NewCover    []bcCover     `json:"newCover"`
	LastSuccess time.Time     `json:"lastSuccess,omitempty"`
	LastBefore  time.Time     `json:"lastBefore,omitempty"`
	Problems    []string      `json:"problems,omitempty"`
	Fixes       []bcFix       `json:"fixes,omitempty"`
	Check       hvCheckResult `json:"check"`
}

// bcLastSuccess is a resource's newest successful backup.
func bcLastSuccess(snap *acSnapshot, resourceID, planID string) time.Time {
	var newest time.Time
	status, ok := snap.Statuses[resourceID]
	if !ok {
		return newest
	}
	for _, p := range status.Policies {
		if planID != "" && p.PolicyID != "" && p.PolicyID != planID {
			continue
		}
		if p.LastSuccess.After(newest) {
			newest = p.LastSuccess
		}
	}
	return newest
}

func bcPlansFor(snap *acSnapshot, resourceID string) []acPlan {
	out := []acPlan{}
	for _, p := range snap.Plans {
		for _, id := range p.Resources {
			if id == resourceID {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

func bcTime(t time.Time) string {
	if t.IsZero() {
		return "never"
	}
	return t.Local().Format("2006-01-02 15:04")
}

func bcCoverText(list []bcCover) string {
	parts := []string{}
	for _, c := range list {
		state := ""
		if !c.Enabled {
			state = ", disabled"
		}
		parts = append(parts, fmt.Sprintf("%s (%s through the %s%s)", c.PlanName, c.ResourceName, c.Via, state))
	}
	if len(parts) == 0 {
		return "no plan"
	}
	return strings.Join(parts, "; ")
}

// bcCoverage works out one VM's coverage.
func bcCoverage(snap *acSnapshot, v bcVM, now time.Time) bcRow {
	row := bcRow{VM: v, SourceCover: []bcCover{}, NewCover: []bcCover{}}
	row.Matches = bcMatchResources(snap, v)
	var newResource *acResource
	agents := 0
	for index := range row.Matches {
		m := row.Matches[index]
		if m.Side == "new" && newResource == nil {
			r := m.Resource
			newResource = &r
		}
		if m.Side == "agent" {
			agents++
		}
		for _, plan := range bcPlansFor(snap, m.Resource.ID) {
			cover := bcCover{ResourceID: m.Resource.ID, ResourceName: m.Resource.Name, Via: acKindText(m.Resource.Kind), PlanID: plan.ID, PlanName: plan.Name, Enabled: plan.Enabled, LastSuccess: bcLastSuccess(snap, m.Resource.ID, plan.ID)}
			switch m.Side {
			case "source":
				row.SourceCover = append(row.SourceCover, cover)
			case "new":
				row.NewCover = append(row.NewCover, cover)
			default:
				// The agent moves with the machine: it covered the source
				// before the cutover and covers the new VM after it.
				row.SourceCover = append(row.SourceCover, cover)
				row.NewCover = append(row.NewCover, cover)
			}
		}
		last := bcLastSuccess(snap, m.Resource.ID, "")
		switch m.Side {
		case "source":
			if last.After(row.LastBefore) {
				row.LastBefore = last
			}
		case "new":
			if last.After(row.LastSuccess) {
				row.LastSuccess = last
			}
		default:
			if last.After(row.LastSuccess) {
				row.LastSuccess = last
			}
			if !last.After(v.CutoverAt) && last.After(row.LastBefore) {
				row.LastBefore = last
			}
		}
	}
	active, hostActive, agentActive := 0, 0, 0
	disabled := []string{}
	for _, c := range row.NewCover {
		if c.Enabled {
			active++
			if c.Via == acKindText(acKindAgent) {
				agentActive++
			} else {
				hostActive++
			}
		} else {
			disabled = append(disabled, c.PlanName)
		}
	}
	check := hvCheckResult{ID: bcCheckCoverage, Title: "Backup coverage", Target: v.NewName, Expected: "the new VM is in at least one enabled Acronis plan and has a successful backup since the cutover", At: now}
	check.Evidence = []string{
		"Before the cutover: " + bcCoverText(row.SourceCover) + "; last successful backup " + bcTime(row.LastBefore),
		"Now: " + bcCoverText(row.NewCover) + "; last successful backup " + bcTime(row.LastSuccess),
	}
	for _, m := range row.Matches {
		check.Evidence = append(check.Evidence, fmt.Sprintf("Acronis %s %s matched by %s", acKindText(m.Resource.Kind), m.Resource.Name, m.By))
	}
	switch {
	case active > 0 && row.LastSuccess.After(v.CutoverAt):
		check.Status = hvCheckPass
		check.Actual = fmt.Sprintf("in %d enabled plan(s); last successful backup %s", active, bcTime(row.LastSuccess))
	case active > 0:
		check.Status = hvCheckWarn
		check.Actual = fmt.Sprintf("in %d enabled plan(s); no successful backup since the cutover at %s yet", active, bcTime(v.CutoverAt))
		row.Problems = append(row.Problems, "No successful backup since the cutover yet. The first-backup check runs the next morning.")
	default:
		check.Status = hvCheckFail
		if len(disabled) > 0 {
			check.Actual = "only in disabled plan(s): " + strings.Join(idUnique(disabled), ", ")
			row.Problems = append(row.Problems, "Its only plan is disabled, so nothing backs it up. Enable the plan in the Acronis console or add the VM to an enabled plan.")
		} else {
			check.Actual = "not in any Acronis plan"
			row.Problems = append(row.Problems, "No Acronis plan backs it up.")
		}
	}
	if agentActive > 0 && hostActive > 0 {
		check.Status = verifyAtLeast(check.Status, hvCheckWarn)
		row.Problems = append(row.Problems, "Backed up twice: by the agent inside the VM and by a host-level plan. Keep one of them so the storage is not used twice.")
	}
	if active == 0 {
		switch {
		case agents > 0:
			row.Problems = append(row.Problems, "An Acronis agent runs inside this VM, so a host-level plan would back it up twice. Put the agent's machine in an enabled plan instead.")
		case newResource == nil:
			row.Problems = append(row.Problems, "Acronis does not list the new Hyper-V VM "+v.NewName+" yet. Register the Hyper-V host (Agent for Hyper-V) in Acronis, then read again.")
		default:
			seen := map[string]bool{}
			for _, c := range row.SourceCover {
				if !c.Enabled || seen[c.PlanID] || c.Via == acKindText(acKindAgent) {
					continue
				}
				seen[c.PlanID] = true
				row.Fixes = append(row.Fixes, bcFix{ID: bcFixAddToPlan, PlanID: c.PlanID, PlanName: c.PlanName, ResourceID: newResource.ID, ResourceName: newResource.Name, Text: "Add " + newResource.Name + " to " + c.PlanName + ", the plan " + c.ResourceName + " was in"})
			}
			if len(row.Fixes) == 0 {
				row.Problems = append(row.Problems, "The source was in no enabled plan either, so there is no plan to copy. Choose one in the Acronis console.")
			}
		}
	}
	if len(row.Fixes) > 0 {
		check.FixID = bcFixAddToPlan
	}
	row.Check = check
	return row
}

func verifyAtLeast(status, floor string) string {
	rank := map[string]int{hvCheckPass: 0, hvCheckSkip: 0, hvCheckWarn: 1, hvCheckFail: 2}
	if rank[floor] > rank[status] {
		return floor
	}
	return status
}

// bcCoverageAll works out every VM, newest cutover first.
func bcCoverageAll(snap *acSnapshot, vms []bcVM, now time.Time) []bcRow {
	rows := make([]bcRow, 0, len(vms))
	for _, v := range vms {
		rows = append(rows, bcCoverage(snap, v, now))
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].VM.CutoverAt.After(rows[j].VM.CutoverAt) })
	return rows
}

// ---- first backup after the cutover ----

// bcFirstRunDue is when the next-morning check runs: bcFirstRunHour local
// time on the first morning at least bcFirstRunAfter after the cutover.
func bcFirstRunDue(cutover time.Time, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.Local
	}
	earliest := cutover.Add(bcFirstRunAfter).In(loc)
	due := time.Date(earliest.Year(), earliest.Month(), earliest.Day(), bcFirstRunHour, 0, 0, 0, loc)
	if due.Before(earliest) {
		due = due.AddDate(0, 0, 1)
	}
	return due
}

// bcFirstRun is one scheduled first-backup check.
type bcFirstRun struct {
	Key       string         `json:"key"`
	Name      string         `json:"name"`
	CutoverAt time.Time      `json:"cutoverAt"`
	Due       time.Time      `json:"due"`
	CheckedAt time.Time      `json:"checkedAt,omitempty"`
	Result    *hvCheckResult `json:"result,omitempty"`
}

// bcScheduleFirstRuns adds a check for every cutover that has none, and
// keeps at most the newest 500.
func bcScheduleFirstRuns(list []bcFirstRun, vms []bcVM, loc *time.Location) ([]bcFirstRun, bool) {
	have := map[string]bool{}
	for _, f := range list {
		have[f.Key] = true
	}
	changed := false
	for _, v := range vms {
		if v.Key == "" || have[v.Key] || v.CutoverAt.IsZero() {
			continue
		}
		list = append(list, bcFirstRun{Key: v.Key, Name: v.NewName, CutoverAt: v.CutoverAt, Due: bcFirstRunDue(v.CutoverAt, loc)})
		changed = true
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].CutoverAt.After(list[j].CutoverAt) })
	if len(list) > 500 {
		list, changed = list[:500], true
	}
	return list, changed
}

// bcFirstRunResult judges the first backup from a coverage row.
func bcFirstRunResult(row bcRow, now time.Time) hvCheckResult {
	result := hvCheckResult{ID: bcCheckFirstRun, Title: "First backup after the cutover", Target: row.VM.NewName, Expected: "a successful backup after the cutover at " + bcTime(row.VM.CutoverAt), At: now, Evidence: row.Check.Evidence}
	if row.LastSuccess.After(row.VM.CutoverAt) {
		result.Status = hvCheckPass
		result.Actual = "last successful backup " + bcTime(row.LastSuccess)
		return result
	}
	result.Status = hvCheckFail
	result.Actual = "no successful backup since the cutover (last " + bcTime(row.LastSuccess) + ")"
	result.FixID = row.Check.FixID
	return result
}

// ---- RMM devices (imported from the RMM's own device export) ----

type idDevice struct {
	ID       string    `json:"id,omitempty"`
	Name     string    `json:"name"`
	Hostname string    `json:"hostname,omitempty"`
	IPs      []string  `json:"ips,omitempty"`
	MACs     []string  `json:"macs,omitempty"`
	Serial   string    `json:"serial,omitempty"`
	UUID     string    `json:"uuid,omitempty"`
	LastSeen time.Time `json:"lastSeen,omitempty"`
}

// ---- identity map ----

type idEntry struct {
	Source string    `json:"source"`
	Name   string    `json:"name"`
	Kind   string    `json:"kind"`
	By     string    `json:"by"`
	Role   string    `json:"role"`
	Seen   time.Time `json:"seen,omitempty"`
}

type idRow struct {
	VM      bcVM          `json:"vm"`
	Entries []idEntry     `json:"entries"`
	Notes   []string      `json:"notes,omitempty"`
	Check   hvCheckResult `json:"check"`
}

func idMatchDevice(v bcVM, d idDevice) string {
	names := v.idNames()
	for _, n := range []string{d.Hostname, d.Name} {
		if s := idShortName(n); s != "" && names[s] {
			return "host name " + n
		}
	}
	if v.BIOSSerial != "" && strings.EqualFold(strings.TrimSpace(d.Serial), strings.TrimSpace(v.BIOSSerial)) {
		return "BIOS serial " + d.Serial
	}
	if v.BIOSUUID != "" && strings.EqualFold(strings.Trim(d.UUID, "{} "), strings.Trim(v.BIOSUUID, "{} ")) {
		return "BIOS UUID " + d.UUID
	}
	if mac := idOverlap(v.MACs, d.MACs); mac != "" {
		return "MAC " + mac
	}
	if ip := idOverlap(v.IPs, d.IPs); ip != "" {
		return "address " + ip
	}
	return ""
}

// idMap lines up one VM's identity with what Acronis and the RMM list, and
// explains duplicates.
func idMap(snap *acSnapshot, devices []idDevice, v bcVM, now time.Time) idRow {
	row := idRow{VM: v, Entries: []idEntry{}}
	vmRecords, agentRecords := []bcMatch{}, []bcMatch{}
	for _, m := range bcMatchResources(snap, v) {
		role := "new"
		kind := acKindText(m.Resource.Kind)
		switch m.Side {
		case "source":
			role = "old"
			kind = "old " + kind + " record"
			vmRecords = append(vmRecords, m)
		case "new":
			kind = "new " + kind + " record"
			vmRecords = append(vmRecords, m)
		default:
			role = "same"
			agentRecords = append(agentRecords, m)
		}
		seen := bcLastSuccess(snap, m.Resource.ID, "")
		row.Entries = append(row.Entries, idEntry{Source: "Acronis", Name: m.Resource.Name, Kind: kind, By: m.By, Role: role, Seen: seen})
	}
	rmm := []idEntry{}
	for _, d := range devices {
		by := idMatchDevice(v, d)
		if by == "" {
			continue
		}
		role := "same"
		if !d.LastSeen.IsZero() && !v.CutoverAt.IsZero() {
			if d.LastSeen.Before(v.CutoverAt) {
				role = "old"
			} else {
				role = "new"
			}
		}
		name := d.Name
		if name == "" {
			name = d.Hostname
		}
		rmm = append(rmm, idEntry{Source: "RMM", Name: name, Kind: "device", By: by, Role: role, Seen: d.LastSeen})
	}
	row.Entries = append(row.Entries, rmm...)
	check := hvCheckResult{ID: idCheckDuplicate, Title: "One record per machine", Target: v.NewName, Expected: "one Acronis record and one RMM device for this VM", Status: hvCheckPass, At: now}
	dup := false
	if len(vmRecords) > 1 {
		var oldNames, newNames []string
		for _, m := range vmRecords {
			if m.Side == "source" {
				oldNames = append(oldNames, m.Resource.Name)
			} else {
				newNames = append(newNames, m.Resource.Name)
			}
		}
		if len(oldNames) > 0 && len(newNames) > 0 {
			row.Notes = append(row.Notes, fmt.Sprintf("Acronis lists the VM twice: %s is the old %s record, whose backups stopped at the cutover, and %s is the new Hyper-V VM. Keep the old record while you need its backups for retention, then remove it in the Acronis console; the new one is the machine now.", strings.Join(oldNames, ", "), strings.ToLower(acKindText(vmRecords[0].Resource.Kind)), strings.Join(newNames, ", ")))
		} else {
			row.Notes = append(row.Notes, "Acronis lists more than one VM record by this name: "+strings.Join(append(oldNames, newNames...), ", ")+".")
			dup = true
		}
	}
	if len(agentRecords) > 1 {
		names := []string{}
		for _, m := range agentRecords {
			names = append(names, m.Resource.Name)
		}
		row.Notes = append(row.Notes, "More than one Acronis agent record matches this machine ("+strings.Join(names, ", ")+"). An agent registered again after the move makes a new record; the one with no backup since the cutover is the old one.")
		dup = true
	}
	if len(agentRecords) > 0 && len(vmRecords) > 0 {
		row.Notes = append(row.Notes, "Acronis has both an agent inside the VM and a VM record for it. That is expected only when one of them is in no plan; otherwise the VM is backed up twice.")
	}
	if len(rmm) > 1 {
		var old, current []string
		for _, e := range rmm {
			if e.Role == "old" {
				old = append(old, e.Name+" (last seen "+bcTime(e.Seen)+")")
			} else {
				current = append(current, e.Name+" (last seen "+bcTime(e.Seen)+")")
			}
		}
		text := fmt.Sprintf("The RMM lists %d devices for this machine.", len(rmm))
		if len(old) > 0 && len(current) > 0 {
			text += " " + strings.Join(old, ", ") + " stopped reporting before the cutover: it is the old VMware VM's record. " + strings.Join(current, ", ") + " reports now: it is the new VM. Retire the old record once the new one has its monitoring and remote access."
		} else {
			text += " Compare their last-seen times and agent IDs in the RMM; the one that stopped reporting is the old record."
		}
		if v.BIOSUUID != "" || v.BIOSSerial != "" {
			text += " The cutover gives the new VM the old VM's BIOS UUID, serial number and MACs, so a new device here means the RMM keys on something else, such as its own agent ID after a reinstall."
		}
		row.Notes = append(row.Notes, text)
		dup = true
	}
	acronisCount, rmmCount := len(vmRecords)+len(agentRecords), len(rmm)
	check.Actual = fmt.Sprintf("%d Acronis record(s), %d RMM device(s)", acronisCount, rmmCount)
	if dup || len(vmRecords) > 1 {
		check.Status = hvCheckWarn
	}
	if acronisCount == 0 && rmmCount == 0 {
		check.Status = hvCheckSkip
		check.Actual = "no Acronis record or RMM device matches"
	}
	check.Evidence = append([]string{}, row.Notes...)
	for _, e := range row.Entries {
		check.Evidence = append(check.Evidence, fmt.Sprintf("%s %s %s matched by %s", e.Source, e.Kind, e.Name, e.By))
	}
	row.Check = check
	return row
}

func idMapAll(snap *acSnapshot, devices []idDevice, vms []bcVM, now time.Time) []idRow {
	rows := make([]idRow, 0, len(vms))
	for _, v := range vms {
		rows = append(rows, idMap(snap, devices, v, now))
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].VM.CutoverAt.After(rows[j].VM.CutoverAt) })
	return rows
}

// bcFixPreview is what an add-to-plan fix will do, shown for approval before
// anything changes. Hash binds the approval to this VM, plan and resource, so a
// re-post with a stale or different preview is refused.
type bcFixPreview struct {
	Title    string   `json:"title"`
	Steps    []string `json:"steps"`
	Hash     string   `json:"hash"`
	Expected string   `json:"expected"`
	Key      string   `json:"key"`
	PlanID   string   `json:"planId"`
	Resource string   `json:"resourceId"`
}

// bcFixHash is the SHA-256 of the VM key, plan and resource the fix changes.
func bcFixHash(key string, fix bcFix) string {
	sum := sha256.Sum256([]byte(key + "\n" + fix.PlanID + "\n" + fix.ResourceID))
	return hex.EncodeToString(sum[:])
}

// bcPreviewFix describes the one change an add-to-plan fix makes.
func bcPreviewFix(key string, fix bcFix) bcFixPreview {
	return bcFixPreview{
		Title: "Add " + fix.ResourceName + " to " + fix.PlanName,
		Steps: []string{
			"Apply the Acronis plan " + fix.PlanName + " to the resource " + fix.ResourceName + " (one plan application for this resource only).",
			"No plan is edited or removed, and the old VM keeps its plans and backups.",
			"Read Acronis again and check the VM's coverage.",
		},
		Hash: bcFixHash(key, fix), Expected: fix.ResourceName, Key: key, PlanID: fix.PlanID, Resource: fix.ResourceID,
	}
}

// bcFindFix finds the fix a request names among the rows' current fixes. A
// request may name the VM by key or by its new name (target, as the shared
// check engine sends it) and may leave out the plan and resource when the VM
// has exactly one fix. It returns an error when nothing, or more than one fix,
// matches, so a fix is never guessed.
func bcFindFix(rows []bcRow, key, target, planID, resourceID string) (string, bcFix, error) {
	var found []bcFix
	var foundKey string
	for _, row := range rows {
		if key != "" && row.VM.Key != key {
			continue
		}
		if key == "" && (target == "" || !strings.EqualFold(row.VM.NewName, target)) {
			continue
		}
		for _, fix := range row.Fixes {
			if planID != "" && fix.PlanID != planID {
				continue
			}
			if resourceID != "" && fix.ResourceID != resourceID {
				continue
			}
			found = append(found, fix)
			foundKey = row.VM.Key
		}
	}
	switch len(found) {
	case 0:
		return "", bcFix{}, fmt.Errorf("That fix is no longer offered. Read Acronis again and look at the VM's coverage.")
	case 1:
		return foundKey, found[0], nil
	}
	return "", bcFix{}, fmt.Errorf("More than one plan could be applied to this VM. Choose the plan in Backups and identity.")
}
