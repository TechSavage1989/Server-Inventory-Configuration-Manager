package main

// Status reports (2026-12-02, owner: "status report should be exportable as
// Doc, PDF, and interactive HTML. develop multiple types of reports for
// review and export"). All jobs and servers' Write status report offers
// several kinds of report, each built here as one srDoc from what the
// application already holds (the All jobs and servers rows, migration plans,
// fix-ups, role checks and rollback records) and drawn three ways: an
// interactive HTML page (statusreports_html.go), Word and PDF
// (statusreports_docx.go). Building a report only reads; nothing changes on
// any server or VM. Reports hold names, states and times only: never an
// account, password, key or pairing code.

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Report kinds.
const (
	srKindStatus    = "status"
	srKindVMs       = "vms"
	srKindCutovers  = "cutovers"
	srKindRisks     = "risks"
	srKindChanges   = "changes"
	srKindExecutive = "executive"
	srKindSchedule  = "schedule"
	srKindCustomers = "customers"
	// The environment as it is now (statusreports_env.go).
	srKindAsBuilt   = "asbuilt"
	srKindCapacity  = "capacity"
	srKindHardware  = "hardware"
	srKindStorage   = "storage"
	srKindNetwork   = "network"
	srKindLicensing = "licensing"
	// Operations (statusreports_ops.go).
	srKindBackups   = "backups"
	srKindRoles     = "roles"
	srKindRollbacks = "rollbacks"
	srKindChangeLog = "changelog"
)

// Report groups, in the order the picker shows them. These are IDs: the
// page's SR_GROUPS gives each its heading and must list every one
// (TestReportPickerListsEveryReportKind).
const (
	srGroupMigration   = "migration"
	srGroupEnvironment = "environment"
	srGroupOperations  = "operations"
)

// srKindInfo describes a report kind for the picker.
type srKindInfo struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	What  string `json:"what"`
	For   string `json:"for"`
	Group string `json:"group"`
	// Needs says what the report reads that may not be there yet:
	// "environment" (a host, cluster or vCenter open in Discovery) or
	// "backups" (Backups and identity signed in).
	Needs string `json:"needs,omitempty"`
}

var srKinds = []srKindInfo{
	{ID: srKindExecutive, Title: "Executive summary", What: "How far the move has come, what needs attention and what happens next, in plain words.", For: "Customers and managers", Group: srGroupMigration},
	{ID: srKindStatus, Title: "Migration status", What: "Every server and VM with its state, last copy, next sync, wave and cutover.", For: "Daily progress", Group: srGroupMigration},
	{ID: srKindVMs, Title: "Per-VM detail", What: "One page per migrated VM: copies, test, cutover, fix-up, role checks and roll back.", For: "Engineers and handover", Group: srGroupMigration},
	{ID: srKindSchedule, Title: "Cutover schedule", What: "What cuts over when, wave by wave, and whether each VM is ready for it.", For: "Change windows", Group: srGroupMigration},
	{ID: srKindCutovers, Title: "Cutover outcomes", What: "Each cutover with when it happened, where the new VM runs, its fix-up and role checks, and any roll back.", For: "Change records", Group: srGroupMigration},
	{ID: srKindRisks, Title: "Readiness and risks", What: "Everything that needs a decision or a fix before or after a cutover, with what to do.", For: "Review meetings", Group: srGroupMigration},
	{ID: srKindChanges, Title: "Before and after", What: "What each cutover changed: the old VM and the new one, renames, network and DNS changes.", For: "Audits and tickets", Group: srGroupMigration},
	{ID: srKindCustomers, Title: "Customers and sites", What: "Each customer or site with how many servers it has, how many moved and what needs attention.", For: "Account reviews", Group: srGroupMigration},
	{ID: srKindAsBuilt, Title: "As-built environment", What: "The environment as it runs now: clusters, hosts, storage, networks and every VM with its role, host, backups and health.", For: "Handover and documentation", Group: srGroupEnvironment, Needs: "environment"},
	{ID: srKindCapacity, Title: "Capacity and headroom", What: "Processors, memory and storage in use against what the hosts have, and whether a host can be lost.", For: "Planning and sizing", Group: srGroupEnvironment, Needs: "environment"},
	{ID: srKindHardware, Title: "Host hardware and firmware", What: "Each host's model, serial number, BIOS, processors, memory, network and storage adapters with their drivers.", For: "Hardware and support records", Group: srGroupEnvironment, Needs: "environment"},
	{ID: srKindStorage, Title: "Storage", What: "Datastores and Cluster Shared Volumes with free space, disks and LUNs, iSCSI targets and the VM disks on each.", For: "Storage reviews", Group: srGroupEnvironment, Needs: "environment"},
	{ID: srKindNetwork, Title: "Networks and VLANs", What: "Networks with their VLANs, each host's switches, adapters and addresses, and every VM's network adapters.", For: "Network documentation", Group: srGroupEnvironment, Needs: "environment"},
	{ID: srKindLicensing, Title: "Licensing", What: "The licenses the environment reports, how much of each is used and when it ends. Keys stay masked.", For: "License reviews", Group: srGroupEnvironment, Needs: "environment"},
	{ID: srKindDirectory, Title: "Active Directory and Exchange", What: "Each domain, Exchange organization and Microsoft 365 tenant read: domain controllers, replication, policies, mailboxes, licenses and what needs attention.", For: "Handover and health checks", Group: srGroupEnvironment, Needs: "directory"},
	{ID: srKindBackups, Title: "Backup coverage", What: "Which backup plan covers each migrated VM, its last good backup and what is missing.", For: "Backup reviews", Group: srGroupOperations, Needs: "backups"},
	{ID: srKindRoles, Title: "SQL Server and domain controller health", What: "Every VM with a SQL Server or domain controller role: its checks before and after the move and what to look at.", For: "Application owners", Group: srGroupOperations},
	{ID: srKindRollbacks, Title: "Roll back history", What: "Every cutover that can be rolled back and every roll back done, with its steps and outcome.", For: "Change records", Group: srGroupOperations},
	{ID: srKindChangeLog, Title: "Change log", What: "Who did what and when to each VM, with the result: syncs, tests, cutovers, fix-ups and roll backs.", For: "Audits", Group: srGroupOperations},
}

func srKindByID(id string) (srKindInfo, bool) {
	for _, k := range srKinds {
		if k.ID == id {
			return k, true
		}
	}
	return srKindInfo{}, false
}

// Report formats.
const (
	srFormatHTML = "html"
	srFormatDocx = "docx"
	srFormatPDF  = "pdf"
	srFormatCSV  = "csv"
	srFormatXLSX = "xlsx"
	srFormatJSON = "json"
	srFormatMD   = "md"
)

var srFormatNames = map[string]string{srFormatHTML: "Interactive web page", srFormatDocx: "Word", srFormatPDF: "PDF", srFormatCSV: "CSV", srFormatXLSX: "Excel", srFormatJSON: "JSON", srFormatMD: "Markdown"}

// srFormat is one format the picker offers, in the order it shows them.
type srFormat struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	What string `json:"what"`
}

func srFormatList() []srFormat {
	return []srFormat{
		{srFormatHTML, srFormatNames[srFormatHTML], "Opens in any browser, with tiles that filter, a search and sortable columns. Works offline."},
		{srFormatDocx, srFormatNames[srFormatDocx], "A Word document with a linked contents list, to edit or attach to a ticket."},
		{srFormatPDF, srFormatNames[srFormatPDF], "A PDF with bookmarks and links, to send or print."},
		{srFormatXLSX, srFormatNames[srFormatXLSX], "An Excel workbook: a summary sheet and one sheet per table, with filters on every column."},
		{srFormatCSV, srFormatNames[srFormatCSV], "The report's main table, for a spreadsheet."},
		{srFormatMD, srFormatNames[srFormatMD], "Plain text with tables, to paste into a ticket, wiki or e-mail."},
		{srFormatJSON, srFormatNames[srFormatJSON], "Every value of the report as data, for another tool or a script."},
	}
}

// Tones of a cell, chip or tile: good, warn, bad, live (working now) or "".
const (
	srGood = "good"
	srWarn = "warn"
	srBad  = "bad"
	srLive = "live"
)

type srCell struct {
	Text string `json:"text"`
	Sub  string `json:"sub,omitempty"`
	// Tone draws the cell as a coloured chip.
	Tone string `json:"tone,omitempty"`
	Bold bool   `json:"bold,omitempty"`
	// Link names the section the cell opens ("" for none).
	Link string `json:"link,omitempty"`
	// Badges are drawn as small labels (a VM's roles).
	Badges []string `json:"badges,omitempty"`
}

type srRow struct {
	Cells []srCell `json:"cells"`
	// Tone is the row's tone, which the HTML tiles filter on.
	Tone string `json:"tone,omitempty"`
	// When is the row's time for sorting by time; Group holds the values
	// the report can be grouped by (srGroupKeys).
	When  time.Time         `json:"-"`
	Group map[string]string `json:"-"`
}

type srTable struct {
	ID      string   `json:"id"`
	Columns []string `json:"columns"`
	Weights []int    `json:"weights"`
	Rows    []srRow  `json:"rows"`
	Empty   string   `json:"empty,omitempty"`
}

type srBlock struct {
	// Kind is para, note, kv or table.
	Kind  string      `json:"kind"`
	Text  string      `json:"text,omitempty"`
	Pairs [][2]string `json:"pairs,omitempty"`
	Table *srTable    `json:"table,omitempty"`
	Chart *srChart    `json:"chart,omitempty"`
}

type srSection struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Part names the kind of section ("hosts", "storage"), so a part can be
	// left out of every environment at once; "" means the ID.
	Part string `json:"part,omitempty"`
	// Level 1 is a chapter, 2 a part of it (one VM of Per-VM detail).
	Level  int       `json:"level"`
	Lead   string    `json:"lead,omitempty"`
	Blocks []srBlock `json:"blocks"`
	// Wide sections are landscape in Word and PDF.
	Wide bool `json:"wide,omitempty"`
	// Group is the environment or other heading the section sits under
	// ("" for none); the report's contents and side list group by it.
	Group string `json:"group,omitempty"`
}

type srTile struct {
	Value  string `json:"value"`
	Label  string `json:"label"`
	Detail string `json:"detail,omitempty"`
	Tone   string `json:"tone,omitempty"`
	// Table and Filter make the tile filter that table's rows by tone in
	// the HTML report ("" filter shows every row).
	Table  string `json:"table,omitempty"`
	Filter string `json:"filter,omitempty"`
}

type srDoc struct {
	Kind      string      `json:"kind"`
	Title     string      `json:"title"`
	Subtitle  string      `json:"subtitle"`
	Customer  string      `json:"customer,omitempty"`
	Generated time.Time   `json:"generated"`
	Generator string      `json:"generator"`
	Facts     [][2]string `json:"facts"`
	Tiles     []srTile    `json:"tiles"`
	Sections  []srSection `json:"sections"`
	// Look is how the report is drawn (theme, colour, logo, names).
	Look srLook `json:"look"`
	// GroupNotes says, per group, what it is (an environment's type, the
	// address it was read through and when).
	GroupNotes map[string]string `json:"groupNotes,omitempty"`
	// GroupTiles are each group's own key numbers.
	GroupTiles map[string][]srTile `json:"groupTiles,omitempty"`
	// Omitted lists sections left out because they had nothing to show.
	Omitted []string `json:"omitted,omitempty"`
}

// srInput is everything a report reads.
type srInput struct {
	Rows       []asRow
	Plans      []mbPlanView
	Fixups     []guestFixStatus
	RoleChecks []rcStatus
	Rollbacks  []rbRecord
	// Customer is "" for every server, asCustomerNone for servers with no
	// customer, else a customer name.
	Customer string
	Now      time.Time
	Version  string
	// Options are the operator's choices (statusreports_options.go).
	Options srOptions
	// Inventories are the Discovery connections open now, for the
	// environment reports; EnvCustomers is the customer of each server
	// (lower-case name).
	Inventories  []*vmInventory
	EnvCustomers map[string]string
	// Backups is the latest backup coverage read (Backups and identity),
	// BackupsRead when it was read; nil when no backup service is read.
	Backups     []bcRow
	BackupsRead time.Time
	// Actions are the recent actions of every VM, oldest first.
	Actions []vmAction
	// Directory holds the last read of each Directory and Exchange source.
	Directory []dxResult
}

// srScope is the part of the input that belongs to the chosen customer.
type srScope struct {
	in       srInput
	rows     []asRow
	names    map[string]bool // lower-case server and VM names in scope
	planVMs  []srPlanVM
	fixups   map[string]guestFixStatus
	checks   map[string]rcStatus
	rollback []rbRecord
	who      string // the customer as spelled, "" for every server
	// since and until are the date range chosen ("" zero: no limit).
	since, until time.Time
	// envs are the open environments in scope, each once (srEnvDedupe);
	// envLeft are those left out because another covers them, and
	// envLabel names each one's group.
	envs     []*vmInventory
	envLeft  []*vmInventory
	envLabel map[*vmInventory]string
}

// inRange says whether t falls in the chosen dates; a zero time is in range
// only when no dates were chosen.
func (s *srScope) inRange(t time.Time) bool {
	if s.since.IsZero() && s.until.IsZero() {
		return true
	}
	if t.IsZero() {
		return false
	}
	return (s.since.IsZero() || !t.Before(s.since)) && (s.until.IsZero() || t.Before(s.until))
}

type srPlanVM struct {
	Plan mbPlanView
	VM   mbVMView
	Row  *asRow
}

func srKey(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

func srScopeOf(in srInput) *srScope {
	s := &srScope{in: in, rows: asReportRows(in.Rows, in.Customer), names: map[string]bool{}, fixups: map[string]guestFixStatus{}, checks: map[string]rcStatus{}}
	sort.SliceStable(s.rows, func(i, j int) bool {
		if a, b := asStateRank(s.rows[i].State), asStateRank(s.rows[j].State); a != b {
			return a < b
		}
		return strings.ToLower(s.rows[i].Name) < strings.ToLower(s.rows[j].Name)
	})
	switch {
	case in.Customer == asCustomerNone:
		s.who = "servers with no customer"
	case in.Customer != "":
		s.who = in.Customer
		for _, r := range s.rows {
			if r.Customer != "" {
				s.who = r.Customer
				break
			}
		}
	}
	byPlanVM := map[string]*asRow{}
	for i := range s.rows {
		r := &s.rows[i]
		s.names[srKey(r.Name)] = true
		if r.Kind == asKindPlan {
			byPlanVM[r.Plan+"|"+r.VM] = r
		}
	}
	for _, p := range in.Plans {
		for _, vm := range p.VMs {
			row := byPlanVM[p.ID+"|"+vm.ID]
			if row == nil && in.Customer != "" {
				continue
			}
			s.planVMs = append(s.planVMs, srPlanVM{Plan: p, VM: vm, Row: row})
			s.names[srKey(vm.Name)] = true
		}
	}
	sort.SliceStable(s.planVMs, func(i, j int) bool {
		if s.planVMs[i].VM.Wave != s.planVMs[j].VM.Wave {
			return s.planVMs[i].VM.Wave < s.planVMs[j].VM.Wave
		}
		return strings.ToLower(s.planVMs[i].VM.Name) < strings.ToLower(s.planVMs[j].VM.Name)
	})
	for _, f := range in.Fixups {
		if s.names[srKey(f.VM)] {
			if old, ok := s.fixups[srKey(f.VM)]; !ok || f.Started.After(old.Started) {
				s.fixups[srKey(f.VM)] = f
			}
		}
	}
	for _, c := range in.RoleChecks {
		if c.TestOf != "" || !s.names[srKey(c.VM)] {
			continue
		}
		if old, ok := s.checks[srKey(c.VM)]; !ok || c.Started.After(old.Started) {
			s.checks[srKey(c.VM)] = c
		}
	}
	for _, r := range in.Rollbacks {
		if s.names[srKey(r.Name)] || s.names[srKey(r.Source.Name)] || s.names[srKey(r.New.Name)] {
			s.rollback = append(s.rollback, r)
		}
	}
	sort.SliceStable(s.rollback, func(i, j int) bool { return s.rollback[i].CutoverAt.After(s.rollback[j].CutoverAt) })
	s.since, s.until = srRange(in.Options, in.Now)
	s.envs, s.envLeft = srEnvDedupe(srEnvsFor(in))
	s.envLabel = srEnvLabels(s.envs)
	return s
}

// srBuild builds one report kind.
func srBuild(kind string, in srInput) (srDoc, error) {
	info, ok := srKindByID(kind)
	if !ok {
		return srDoc{}, fmt.Errorf("there is no report called %q", kind)
	}
	if in.Now.IsZero() {
		in.Now = time.Now()
	}
	o, err := srCheckOptions(in.Options)
	if err != nil {
		return srDoc{}, err
	}
	in.Options = o
	s := srScopeOf(in)
	doc := srDoc{Kind: kind, Title: info.Title, Customer: s.who, Generated: in.Now, Generator: vmReportGeneratorLine}
	if s.who == "" {
		doc.Subtitle = "Every server and VM"
	} else {
		doc.Subtitle = "For " + s.who
	}
	doc.Facts = [][2]string{{"Report", info.Title}, {"Covers", strings.TrimPrefix(doc.Subtitle, "For ")}, {"Written", uiWhen(in.Now)}, {"Servers and VMs", fmt.Sprint(len(s.rows))}}
	switch kind {
	case srKindSchedule:
		srBuildSchedule(&doc, s)
	case srKindCustomers:
		srBuildCustomers(&doc, s)
	case srKindAsBuilt, srKindCapacity, srKindHardware, srKindStorage, srKindNetwork, srKindLicensing:
		srBuildEnvironment(&doc, s, kind)
	case srKindDirectory:
		srBuildDirectory(&doc, s)
	case srKindBackups:
		srBuildBackups(&doc, s)
	case srKindRoles:
		srBuildRoles(&doc, s)
	case srKindRollbacks:
		srBuildRollbacks(&doc, s)
	case srKindChangeLog:
		srBuildChangeLog(&doc, s)
	case srKindStatus:
		srBuildStatus(&doc, s)
	case srKindVMs:
		srBuildVMs(&doc, s)
	case srKindCutovers:
		srBuildCutovers(&doc, s)
	case srKindRisks:
		srBuildRisks(&doc, s)
	case srKindChanges:
		srBuildChanges(&doc, s)
	case srKindExecutive:
		srBuildExecutive(&doc, s)
	}
	if kind == srKindAsBuilt && len(in.Directory) > 0 && !(len(doc.Sections) == 1 && doc.Sections[0].ID == "none") {
		doc.Sections = append(doc.Sections, dxAsBuiltSections(in)...)
	}
	srApplyOptions(&doc, s, info)
	srTidy(&doc)
	return doc, nil
}

// srToneOf is the tone of a row state.
func srToneOf(state string) string {
	switch asReportClass[state] {
	case "bad":
		return srBad
	case "warn":
		return srWarn
	case "good":
		return srGood
	case "live":
		return srLive
	}
	return ""
}

func srWhen(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return uiWhen(t)
}

func srFirstSentence(text string) string {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\n", " "))
	if i := strings.Index(text, ". "); i > 0 && i < 220 {
		return text[:i+1]
	}
	if len(text) > 240 {
		return strings.TrimSpace(text[:237]) + "..."
	}
	return text
}

func srAnchor(prefix, name string) string {
	var b strings.Builder
	b.WriteString(prefix)
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return strings.TrimRight(b.String(), "-")
}

// srStateTiles counts rows by state, the state needing attention first.
func srStateTiles(rows []asRow, table string) []srTile {
	counts := map[string]int{}
	for _, r := range rows {
		counts[r.State]++
	}
	states := []string{}
	for state := range counts {
		states = append(states, state)
	}
	sort.Slice(states, func(i, j int) bool { return asStateRank(states[i]) < asStateRank(states[j]) })
	tiles := []srTile{{Value: fmt.Sprint(len(rows)), Label: "Servers and VMs", Table: table}}
	for _, state := range states {
		text := asStateText[state]
		if text == "" {
			text = state
		}
		tiles = append(tiles, srTile{Value: fmt.Sprint(counts[state]), Label: text, Tone: srToneOf(state), Table: table, Filter: "state:" + state})
	}
	return tiles
}

// srStatusTable lists rows; each row's filter key is its state.
func srStatusTable(id string, rows []asRow, withCustomer bool) *srTable {
	t := &srTable{ID: id, Columns: []string{"Server or VM", "How", "State", "What to know", "Last copy", "Next", "Wave", "Cutover"}, Weights: []int{16, 12, 12, 26, 10, 9, 5, 10}, Empty: "Nothing here yet."}
	if withCustomer {
		t.Columns = append(t.Columns, "Customer")
		t.Weights = append(t.Weights, 10)
	}
	for _, r := range rows {
		method := asMethodText[r.Kind]
		if r.Method != "" {
			method = r.Method
		}
		state := r.StateText
		if state == "" {
			state = asStateText[r.State]
		}
		reason := srFirstSentence(r.Reason)
		if reason == "" && r.CutoverBlocked != "" {
			reason = srFirstSentence(r.CutoverBlocked)
		}
		if reason == "" && r.Attention != "" {
			reason = srFirstSentence(r.Attention)
		}
		next := ""
		if !r.NextSync.IsZero() {
			next = uiWhen(r.NextSync)
		}
		wave := ""
		if r.Wave > 0 {
			wave = fmt.Sprint(r.Wave)
		}
		cut := srWhen(r.CutoverAt)
		if !r.CutOver.IsZero() {
			cut = "Done " + uiWhen(r.CutOver)
		}
		cells := []srCell{{Text: r.Name, Sub: r.Detail, Bold: true}, {Text: method, Sub: r.PlanName}, {Text: state, Tone: srToneOf(r.State)}, {Text: reason}, {Text: srWhen(r.LastSync)}, {Text: next}, {Text: wave}, {Text: cut}}
		if withCustomer {
			cells = append(cells, srCell{Text: r.Customer})
		}
		when := r.LastSync
		if !r.CutOver.IsZero() {
			when = r.CutOver
		}
		t.Rows = append(t.Rows, srRow{Cells: cells, Tone: "state:" + r.State, When: when, Group: srRowGroups(r)})
	}
	return t
}

func srBuildStatus(doc *srDoc, s *srScope) {
	doc.Tiles = srStateTiles(s.rows, "status-rows")
	sections := []srSection{}
	if s.in.Customer == "" {
		sums := asCustomerSummaries(s.rows)
		if len(sums) > 0 {
			t := &srTable{ID: "status-customers", Columns: []string{"Customer or site", "Servers and VMs", "Needs attention first"}, Weights: []int{40, 20, 40}}
			for _, c := range sums {
				name := c.Name
				if name == "" {
					name = "No customer"
				}
				text := c.WorstText
				if c.Total > 1 {
					text += fmt.Sprintf(" (%d)", c.WorstN)
				}
				t.Rows = append(t.Rows, srRow{Cells: []srCell{{Text: name, Bold: true}, {Text: fmt.Sprint(c.Total)}, {Text: text, Tone: srToneOf(c.Worst)}}})
			}
			sections = append(sections, srSection{ID: "customers", Title: "By customer or site", Level: 1, Lead: "Each customer with the state that needs attention first.", Blocks: []srBlock{{Kind: "table", Table: t}}})
		}
	}
	sections = append(sections, srSection{ID: "servers", Title: "Every server and VM", Level: 1, Wide: true, Lead: "Sorted with what needs attention first. Times are this computer's local time.", Blocks: []srBlock{{Kind: "table", Table: srStatusTable("status-rows", s.rows, s.in.Customer == "")}}})
	doc.Sections = sections
}

// srCopyText says how the last copy went.
func srCopyText(vm mbVMView) string {
	if vm.LastSync.IsZero() {
		if vm.Method == mbMethodOffline {
			return "Copied only at its cutover, while shut down"
		}
		return "Not copied yet"
	}
	text := "Last copy " + uiWhen(vm.LastSync)
	if vm.LastRead > 0 {
		text += ", read " + vmFormatBytes(vm.LastRead)
	}
	if vm.LastVia != "" {
		if via := mbViaText(vm.LastVia, vm.LastMode); via != "" {
			text += " (" + via + ")"
		}
	}
	return text
}

func srFixupText(f guestFixStatus, ok bool) (string, string) {
	if !ok {
		return "No fix-up recorded", ""
	}
	switch f.State {
	case guestFixDone:
		return "Fixed up " + srWhen(f.Finished), srGood
	case guestFixWarning:
		return "Fixed up with steps to check: " + srFirstSentence(f.Message), srWarn
	case guestFixFailed:
		return "Fix-up failed: " + srFirstSentence(f.Message), srBad
	case guestFixSkipped:
		return "Fix-up not run: " + srFirstSentence(f.Message), srWarn
	}
	return "Fix-up running: " + srFirstSentence(f.Message), srLive
}

func srRoleText(c rcStatus, ok bool) (string, string) {
	if !ok {
		return "", ""
	}
	roles := strings.Join(c.Roles, ", ")
	switch c.State {
	case rcPassed:
		if c.ByHand {
			return "Role checks (" + roles + ") marked as checked by hand", srGood
		}
		return "Role checks (" + roles + ") passed " + srWhen(c.Finished), srGood
	case rcWarning:
		return "Role checks (" + roles + ") passed with items to look at", srWarn
	case rcFailed:
		return "Role checks (" + roles + ") failed: " + srFirstSentence(c.Message), srBad
	case rcUnreached:
		return "Role checks (" + roles + ") could not reach Windows", srWarn
	case rcAccount:
		return "Role checks (" + roles + ") need a guest account", srWarn
	}
	return "Role checks (" + roles + ") running", srLive
}

func srRollbackFor(s *srScope, name string) *rbRecord {
	for i := range s.rollback {
		r := &s.rollback[i]
		if srKey(r.Name) == srKey(name) || srKey(r.Source.Name) == srKey(name) {
			return r
		}
	}
	return nil
}

func srRollbackText(r *rbRecord) (string, string) {
	if r == nil {
		return "", ""
	}
	switch r.State {
	case rbStateDone:
		return "Rolled back " + srWhen(r.Finished) + ": the old VM runs again", srWarn
	case rbStatePartial:
		return "Roll back stopped part way: " + srFirstSentence(r.Message), srBad
	case rbStateFailed:
		return "Roll back failed: " + srFirstSentence(r.Message), srBad
	case rbStateRunning:
		return "Rolling back now", srLive
	}
	return "Can be rolled back", ""
}

func srBuildVMs(doc *srDoc, s *srScope) {
	summary := &srTable{ID: "vms-list", Columns: []string{"VM", "Plan", "Wave", "State", "Copy", "Cutover"}, Weights: []int{20, 18, 6, 16, 24, 16}, Empty: "No VM is in a migration plan yet."}
	sections := []srSection{}
	cut, testing := 0, 0
	for _, pv := range s.planVMs {
		vm := pv.VM
		anchor := srAnchor("vm-", pv.Plan.ID+"-"+vm.ID)
		state, tone := "Not copied yet", ""
		if pv.Row != nil {
			state, tone = pv.Row.StateText, srToneOf(pv.Row.State)
		} else if !vm.CutOver.IsZero() {
			state, tone = "Cut over", srGood
		}
		if !vm.CutOver.IsZero() {
			cut++
		}
		if vm.Test != nil {
			testing++
		}
		cutText := srWhen(vm.CutoverAt)
		if !vm.CutOver.IsZero() {
			cutText = "Done " + uiWhen(vm.CutOver)
		}
		wave := ""
		if vm.Wave > 0 {
			wave = fmt.Sprint(vm.Wave)
		}
		summary.Rows = append(summary.Rows, srRow{Tone: "tone:" + tone, Cells: []srCell{{Text: vm.Name, Bold: true, Link: anchor}, {Text: pv.Plan.Name}, {Text: wave}, {Text: state, Tone: tone}, {Text: srCopyText(vm)}, {Text: cutText}}})

		pairs := [][2]string{{"Plan", pv.Plan.Name}, {"State", state}}
		if wave != "" {
			pairs = append(pairs, [2]string{"Wave", wave})
		}
		method := "Live copies while it runs"
		if vm.Method == mbMethodOffline {
			method = "Copied at its cutover, while shut down"
		}
		pairs = append(pairs, [2]string{"Copy method", method}, [2]string{"Copies", srCopyText(vm)})
		if vm.Rounds > 0 {
			pairs = append(pairs, [2]string{"Copy rounds", fmt.Sprint(vm.Rounds)})
		}
		if len(vm.Roles) > 0 {
			pairs = append(pairs, [2]string{"Roles", strings.Join(vm.Roles, ", ")})
		}
		test := "Not tested"
		switch {
		case vm.Test != nil:
			test = "Test VM " + vm.Test.Name + " running since " + uiWhen(vm.Test.Started)
		case !vm.TestedAt.IsZero():
			test = "Tested " + uiWhen(vm.TestedAt)
		}
		pairs = append(pairs, [2]string{"Test", test})
		if !vm.CutOver.IsZero() {
			where := vm.StartedOn
			if where == "" {
				where = pv.Plan.Settings.Node
			}
			text := "Cut over " + uiWhen(vm.CutOver)
			if where != "" {
				text += " on " + where
			}
			pairs = append(pairs, [2]string{"Cutover", text})
		} else if !vm.CutoverAt.IsZero() {
			pairs = append(pairs, [2]string{"Cutover", "Scheduled " + uiWhen(vm.CutoverAt)})
		}
		if vm.Size != nil && (vm.Size.MemoryMB > 0 || vm.Size.CPUs > 0) {
			size := []string{}
			if vm.Size.MemoryMB > 0 {
				size = append(size, vmFormatBytes(vm.Size.MemoryMB*1024*1024)+" memory")
			}
			if vm.Size.CPUs > 0 {
				size = append(size, vmPlural(vm.Size.CPUs, "processor", "processors"))
			}
			if vm.Size.Dynamic {
				size = append(size, "Dynamic Memory")
			}
			pairs = append(pairs, [2]string{"Size on Hyper-V", strings.Join(size, ", ")})
		}
		if vm.HA != nil {
			pairs = append(pairs, [2]string{"High availability", srHAText(vm.HA)})
		}
		f, ok := s.fixups[srKey(vm.Name)]
		if !vm.CutOver.IsZero() || ok {
			text, _ := srFixupText(f, ok)
			pairs = append(pairs, [2]string{"Fix-up", text})
		}
		if text, _ := srRoleText(s.checks[srKey(vm.Name)], s.hasCheck(vm.Name)); text != "" {
			pairs = append(pairs, [2]string{"Role checks", text})
		}
		if text, _ := srRollbackText(srRollbackFor(s, vm.Name)); text != "" && !vm.CutOver.IsZero() {
			pairs = append(pairs, [2]string{"Roll back", text})
		}
		blocks := []srBlock{{Kind: "kv", Pairs: pairs}}
		for _, problem := range srVMProblems(vm, pv.Row) {
			blocks = append(blocks, srBlock{Kind: "note", Text: problem})
		}
		sections = append(sections, srSection{ID: anchor, Title: vm.Name, Level: 2, Blocks: blocks})
	}
	doc.Tiles = []srTile{{Value: fmt.Sprint(len(s.planVMs)), Label: "VMs in plans", Table: "vms-list"}, {Value: fmt.Sprint(cut), Label: "Cut over", Tone: srGood, Table: "vms-list", Filter: "tone:" + srGood}, {Value: fmt.Sprint(testing), Label: "Testing now", Tone: srWarn}}
	doc.Sections = append([]srSection{{ID: "vms", Title: "VMs in migration plans", Level: 1, Lead: "Select a VM to read everything about it.", Blocks: []srBlock{{Kind: "table", Table: summary}}}}, sections...)
	others := []asRow{}
	for _, r := range s.rows {
		if r.Kind != asKindPlan {
			others = append(others, r)
		}
	}
	if len(others) > 0 {
		doc.Sections = append(doc.Sections, srSection{ID: "others", Title: "Other servers and jobs", Level: 1, Wide: true, Lead: "Agent replication jobs, Move VMs copies and servers nothing moves yet.", Blocks: []srBlock{{Kind: "table", Table: srStatusTable("vms-others", others, false)}}})
	}
}

func (s *srScope) hasCheck(name string) bool {
	_, ok := s.checks[srKey(name)]
	return ok
}

func srHAText(ha *mbHA) string {
	switch ha.State {
	case mbHAAdded:
		text := "Highly available in the cluster"
		if ha.Owner != "" {
			text += ", running on " + ha.Owner
		}
		return text
	case mbHAMissing:
		return "Not in the cluster"
	case mbHAFailed:
		return "Could not be made highly available: " + srFirstSentence(ha.Message)
	}
	return "Being added to the cluster"
}

// srVMProblems lists what needs a hand for one plan VM.
func srVMProblems(vm mbVMView, row *asRow) []string {
	out := []string{}
	add := func(prefix, text string) {
		if text = srFirstSentence(text); text != "" {
			out = append(out, prefix+text)
		}
	}
	if vm.Error != "" {
		add("Last error: ", vm.Error)
	}
	if vm.Attention != "" {
		add("Needs attention: ", vm.Attention)
	}
	if vm.CutoverBlocked != "" {
		add("Cutover overdue: ", vm.CutoverBlocked)
	}
	if vm.Leftover != nil {
		add("A VM is in the way on the Hyper-V host: ", vm.Leftover.Why)
	}
	if vm.Gate != nil && len(vm.Gate.Blocks) > 0 {
		add("The old server failed its checks: ", vm.Gate.Blocks[0])
	}
	if row != nil && row.Overdue && vm.Error == "" {
		out = append(out, "The copy is older than the plan's sync interval.")
	}
	return out
}

func srBuildCutovers(doc *srDoc, s *srScope) {
	t := &srTable{ID: "cutovers", Columns: []string{"VM", "Cut over", "New VM runs on", "Fix-up", "Role checks", "Roll back"}, Weights: []int{16, 13, 17, 20, 18, 16}, Empty: "No cutover has happened yet."}
	done, fixed, problems, rolled := 0, 0, 0, 0
	seen := map[string]bool{}
	add := func(name string, at time.Time, where string) {
		if seen[srKey(name)] || !s.inRange(at) {
			return
		}
		when := srWhen(at)
		seen[srKey(name)] = true
		done++
		f, ok := s.fixups[srKey(name)]
		fixText, fixTone := srFixupText(f, ok)
		roleText, roleTone := srRoleText(s.checks[srKey(name)], s.hasCheck(name))
		rbText, rbTone := srRollbackText(srRollbackFor(s, name))
		tone := srGood
		for _, t := range []string{fixTone, roleTone, rbTone} {
			if t == srBad {
				tone = srBad
			} else if t == srWarn && tone != srBad {
				tone = srWarn
			}
		}
		if fixTone == srGood {
			fixed++
		}
		if tone == srBad {
			problems++
		}
		if r := srRollbackFor(s, name); r != nil && r.State == rbStateDone {
			rolled++
		}
		t.Rows = append(t.Rows, srRow{Tone: "tone:" + tone, When: at, Group: map[string]string{"host": where}, Cells: []srCell{{Text: name, Bold: true}, {Text: when}, {Text: where}, {Text: fixText, Tone: fixTone}, {Text: roleText, Tone: roleTone}, {Text: rbText, Tone: rbTone}}})
	}
	for _, r := range s.rollback {
		where := r.New.Host
		if where == "" {
			where = r.New.PlatformHost
		}
		if where == "" {
			where = "This Hyper-V host"
		}
		if r.New.Name != "" && !strings.EqualFold(r.New.Name, r.Name) {
			where = r.New.Name + " on " + where
		}
		add(r.Name, r.CutoverAt, where)
	}
	for _, pv := range s.planVMs {
		if !pv.VM.CutOver.IsZero() {
			add(pv.VM.Name, pv.VM.CutOver, pv.VM.StartedOn)
		}
	}
	doc.Tiles = []srTile{{Value: fmt.Sprint(done), Label: "Cutovers", Table: "cutovers"}, {Value: fmt.Sprint(fixed), Label: "Fixed up", Tone: srGood, Table: "cutovers", Filter: "tone:" + srGood}, {Value: fmt.Sprint(problems), Label: "Need a hand", Tone: srBad, Table: "cutovers", Filter: "tone:" + srBad}, {Value: fmt.Sprint(rolled), Label: "Rolled back", Tone: srWarn, Table: "cutovers", Filter: "tone:" + srWarn}}
	doc.Sections = []srSection{{ID: "cutovers", Title: "Cutovers", Level: 1, Wide: true, Lead: "Newest first. Fixed up means the new VM's network and drivers were set up after the move; role checks read SQL Server and domain controller health inside Windows.", Blocks: []srBlock{{Kind: "table", Table: t}}}}
	scheduled := &srTable{ID: "scheduled", Columns: []string{"VM", "Plan", "Wave", "Cutover planned"}, Weights: []int{30, 30, 10, 30}, Empty: "No cutover is scheduled."}
	for _, pv := range s.planVMs {
		if pv.VM.CutOver.IsZero() && !pv.VM.CutoverAt.IsZero() {
			wave := ""
			if pv.VM.Wave > 0 {
				wave = fmt.Sprint(pv.VM.Wave)
			}
			scheduled.Rows = append(scheduled.Rows, srRow{Cells: []srCell{{Text: pv.VM.Name, Bold: true}, {Text: pv.Plan.Name}, {Text: wave}, {Text: uiWhen(pv.VM.CutoverAt)}}})
		}
	}
	doc.Sections = append(doc.Sections, srSection{ID: "scheduled", Title: "Scheduled cutovers", Level: 1, Blocks: []srBlock{{Kind: "table", Table: scheduled}}})
}

// srRisk is one item of Readiness and risks.
type srRisk struct {
	Name, What, Do, Tone string
}

func srBuildRisks(doc *srDoc, s *srScope) {
	risks := []srRisk{}
	planned := map[string]bool{}
	for _, pv := range s.planVMs {
		vm := pv.VM
		planned[srKey(vm.Name)] = true
		for _, p := range srVMProblems(vm, pv.Row) {
			risks = append(risks, srRisk{vm.Name, p, srDoFor(p), srBad})
		}
		if vm.Gate != nil {
			for _, n := range vm.Gate.Notes {
				risks = append(risks, srRisk{vm.Name, "Old server check: " + srFirstSentence(n), "Look at it before the cutover.", srWarn})
			}
		}
		if vm.CutOver.IsZero() && vm.Seeded && vm.TestedAt.IsZero() && vm.Test == nil {
			risks = append(risks, srRisk{vm.Name, "Not tested yet.", "Run a test VM from Migration plans before the cutover.", srWarn})
		}
		if vm.CutOver.IsZero() && len(vm.Roles) > 0 {
			risks = append(risks, srRisk{vm.Name, "Runs " + strings.Join(vm.Roles, " and ") + ".", "Its cutover reads every block and its role checks gate Fixed up; plan a quiet time.", ""})
		}
		if vm.Placement != nil && vm.Placement.Chosen == "" && vm.Placement.Why != "" && vm.CutOver.IsZero() {
			risks = append(risks, srRisk{vm.Name, srFirstSentence(vm.Placement.Why), "Choose where it starts or give it less memory in Migration plans.", srBad})
		}
		if !vm.CutOver.IsZero() {
			f, ok := s.fixups[srKey(vm.Name)]
			if text, tone := srFixupText(f, ok); tone == srBad || tone == srWarn {
				risks = append(risks, srRisk{vm.Name, text, "Open the VM in Migration plans and use the fix-up's button, or Mark as fixed up after checking it.", tone})
			}
			if text, tone := srRoleText(s.checks[srKey(vm.Name)], s.hasCheck(vm.Name)); tone == srBad || tone == srWarn {
				risks = append(risks, srRisk{vm.Name, text, "Read the checks in the VM's details; roll back if the role does not work.", tone})
			}
		}
	}
	for _, r := range s.rows {
		if planned[srKey(r.Name)] {
			continue
		}
		switch r.State {
		case asFailed, asUnreachable, asBehind:
			risks = append(risks, srRisk{r.Name, asStateText[r.State] + ": " + srFirstSentence(r.Reason), srDoFor(r.Reason), srToneOf(r.State)})
		case asNotConfigured:
			risks = append(risks, srRisk{r.Name, "Nothing moves it yet.", "Add it to a migration plan or a replication job.", ""})
		}
	}
	rank := map[string]int{srBad: 0, srWarn: 1, "": 2}
	sort.SliceStable(risks, func(i, j int) bool { return rank[risks[i].Tone] < rank[risks[j].Tone] })
	t := &srTable{ID: "risks", Columns: []string{"Server or VM", "How serious", "What", "What to do"}, Weights: []int{18, 12, 38, 32}, Empty: "Nothing needs a decision or a fix."}
	counts := map[string]int{}
	for _, r := range risks {
		counts[r.Tone]++
		t.Rows = append(t.Rows, srRow{Tone: "tone:" + r.Tone, Cells: []srCell{{Text: r.Name, Bold: true}, {Text: srSeverityText(r.Tone), Tone: r.Tone}, {Text: r.What}, {Text: r.Do}}})
	}
	doc.Tiles = []srTile{{Value: fmt.Sprint(counts[srBad]), Label: "Must be fixed", Tone: srBad, Table: "risks", Filter: "tone:" + srBad}, {Value: fmt.Sprint(counts[srWarn]), Label: "To check", Tone: srWarn, Table: "risks", Filter: "tone:" + srWarn}, {Value: fmt.Sprint(counts[""]), Label: "To know", Table: "risks", Filter: "tone:"}}
	doc.Sections = []srSection{{ID: "risks", Title: "Readiness and risks", Level: 1, Wide: true, Lead: "What must be fixed first, then what to check, then what to know before each cutover.", Blocks: []srBlock{{Kind: "table", Table: t}}}}
}

func srSeverityText(tone string) string {
	switch tone {
	case srBad:
		return "Must be fixed"
	case srWarn:
		return "To check"
	}
	return "To know"
}

// srDoFor gives a short next step for a problem's words.
func srDoFor(text string) string {
	l := strings.ToLower(text)
	switch {
	case strings.Contains(l, "sign in") || strings.Contains(l, "password"):
		return "Sign in again where the row asks; the plan carries on by itself."
	case strings.Contains(l, "space") || strings.Contains(l, "free"):
		return "Free space on the volume named, or lower the production guard's reserve in Help > Settings."
	case strings.Contains(l, "memory") || strings.Contains(l, "room"):
		return "Choose where it starts, give it less memory, or make room on the cluster."
	case strings.Contains(l, "snapshot") || strings.Contains(l, "consolidat"):
		return "Remove the snapshots or consolidate the disks in vSphere, then copy again."
	case strings.Contains(l, "agent") && strings.Contains(l, "answer"):
		return "Check the server is on and its agent service runs."
	case strings.Contains(l, "in the way"):
		return "Use Clean up and cut over again on the VM's row."
	}
	return "Open the server's row for the fix button."
}

func srBuildChanges(doc *srDoc, s *srScope) {
	t := &srTable{ID: "changes", Columns: []string{"VM", "Cut over", "Before (old VM)", "After (new VM)", "What else changed"}, Weights: []int{14, 12, 24, 24, 26}, Empty: "No cutover has changed anything yet."}
	renamed, disconnected, shown := 0, 0, 0
	for _, r := range s.rollback {
		if !s.inRange(r.CutoverAt) {
			continue
		}
		shown++
		before := r.Source.Name
		if r.Source.Host != "" {
			before += " on " + r.Source.Host
		} else if r.Source.Server != "" {
			before += " on " + r.Source.Server
		}
		if r.Source.Kind == "agent" {
			before = r.Source.Name + " (agent job " + r.Source.Job + ")"
		}
		after := r.New.Name
		host := r.New.Host
		if host == "" {
			host = r.New.PlatformHost
		}
		if host == "" {
			host = "this Hyper-V host"
		}
		after += " on " + host
		if r.New.Platform != "" {
			after += " (" + r.New.Platform + ")"
		}
		more := []string{}
		if r.Source.NameRecord != "" {
			more = append(more, "Old VM renamed MIGRATED - DO NOT POWER ON")
			renamed++
		} else if r.Source.KeepName {
			more = append(more, "Old VM kept its name")
		}
		if r.Source.AdapterRecord != "" {
			more = append(more, "Old VM's network adapters set to not connect")
			disconnected++
		}
		if r.DNSRecord != "" {
			more = append(more, "DNS records moved to the new address")
		}
		if len(r.Media) > 0 {
			more = append(more, vmPlural(len(r.Media), "CD/DVD image ejected", "CD/DVD images ejected"))
		}
		if len(r.Source.Services) > 0 {
			more = append(more, "Stopped "+strings.Join(r.Source.Services, ", ")+" on the old server")
		}
		if text, _ := srRollbackText(&r); r.State != rbStateReady && text != "" {
			more = append(more, text)
		}
		if len(more) == 0 {
			more = append(more, "Nothing else")
		}
		t.Rows = append(t.Rows, srRow{When: r.CutoverAt, Group: map[string]string{"host": host}, Cells: []srCell{{Text: r.Name, Bold: true}, {Text: srWhen(r.CutoverAt)}, {Text: before}, {Text: after}, {Text: strings.Join(more, ". ") + "."}}})
	}
	sizes := &srTable{ID: "sizes", Columns: []string{"VM", "Size on Hyper-V", "Started on"}, Weights: []int{30, 45, 25}, Empty: "Every VM keeps its source size."}
	for _, pv := range s.planVMs {
		vm := pv.VM
		if vm.Size == nil || (vm.Size.MemoryMB == 0 && vm.Size.CPUs == 0) {
			continue
		}
		parts := []string{}
		if vm.Size.MemoryMB > 0 {
			parts = append(parts, vmFormatBytes(vm.Size.MemoryMB*1024*1024)+" memory")
		}
		if vm.Size.CPUs > 0 {
			parts = append(parts, vmPlural(vm.Size.CPUs, "processor", "processors"))
		}
		if vm.Size.Dynamic {
			parts = append(parts, "Dynamic Memory")
		}
		sizes.Rows = append(sizes.Rows, srRow{Cells: []srCell{{Text: vm.Name, Bold: true}, {Text: strings.Join(parts, ", ")}, {Text: vm.StartedOn}}})
	}
	doc.Tiles = []srTile{{Value: fmt.Sprint(shown), Label: "Cutovers recorded", Table: "changes"}, {Value: fmt.Sprint(renamed), Label: "Old VMs renamed"}, {Value: fmt.Sprint(disconnected), Label: "Old VMs disconnected"}}
	doc.Sections = []srSection{
		{ID: "changes", Title: "What each cutover changed", Level: 1, Wide: true, Lead: "The old VM is left off and otherwise unchanged, so Roll back can start it again.", Blocks: []srBlock{{Kind: "table", Table: t}}},
		{ID: "sizes", Title: "VMs given a different size", Level: 1, Blocks: []srBlock{{Kind: "table", Table: sizes}}},
	}
}

func srBuildExecutive(doc *srDoc, s *srScope) {
	total := len(s.rows)
	counts := map[string]int{}
	for _, r := range s.rows {
		counts[r.State]++
	}
	moved := counts[asCutOver]
	attention := counts[asFailed] + counts[asUnreachable] + counts[asBehind]
	working := counts[asSeeding] + counts[asSyncing] + counts[asCuttingOver] + counts[asTesting] + counts[asRunning]
	ready := counts[asInSync]
	waiting := total - moved - attention - working - ready
	percent := 0
	if total > 0 {
		percent = moved * 100 / total
	}
	doc.Tiles = []srTile{
		{Value: fmt.Sprintf("%d%%", percent), Label: "Moved", Detail: fmt.Sprintf("%d of %d", moved, total), Tone: srGood},
		{Value: fmt.Sprint(ready), Label: "Ready to cut over", Tone: srGood},
		{Value: fmt.Sprint(working), Label: "Working now", Tone: srLive},
		{Value: fmt.Sprint(attention), Label: "Need attention", Tone: srBad},
	}
	scope := ""
	if s.who != "" {
		scope = " for " + s.who
	}
	verb := "have"
	if moved == 1 {
		verb = "has"
	}
	lines := []string{fmt.Sprintf("%d of %s%s %s moved to the new platform.", moved, vmPlural(total, "server", "servers"), scope, verb)}
	if ready > 0 {
		lines = append(lines, fmt.Sprintf("%s copied and kept up to date, ready for their cutover.", vmPlural(ready, "server is", "servers are")))
	}
	if working > 0 {
		lines = append(lines, fmt.Sprintf("%s being copied, tested or cut over now.", vmPlural(working, "server is", "servers are")))
	}
	if waiting > 0 {
		lines = append(lines, fmt.Sprintf("%s waiting to start.", vmPlural(waiting, "server is", "servers are")))
	}
	if attention > 0 {
		lines = append(lines, fmt.Sprintf("%s attention before moving on.", vmPlural(attention, "server needs", "servers need")))
	} else {
		lines = append(lines, "Nothing needs attention.")
	}
	blocks := []srBlock{{Kind: "para", Text: strings.Join(lines, " ")}}
	sections := []srSection{{ID: "summary", Title: "Where things stand", Level: 1, Blocks: blocks}}
	next := &srTable{ID: "next", Columns: []string{"When", "Server", "What happens"}, Weights: []int{25, 30, 45}, Empty: "No cutover is scheduled yet."}
	type upcoming struct {
		at   time.Time
		name string
	}
	list := []upcoming{}
	for _, pv := range s.planVMs {
		if pv.VM.CutOver.IsZero() && !pv.VM.CutoverAt.IsZero() {
			list = append(list, upcoming{pv.VM.CutoverAt, pv.VM.Name})
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].at.Before(list[j].at) })
	for _, u := range list {
		next.Rows = append(next.Rows, srRow{Cells: []srCell{{Text: uiWhen(u.at)}, {Text: u.name, Bold: true}, {Text: "Moves to its new platform. It is briefly unavailable while it is shut down, copied a last time and started again."}}})
	}
	sections = append(sections, srSection{ID: "next", Title: "What happens next", Level: 1, Blocks: []srBlock{{Kind: "table", Table: next}}})
	done := &srTable{ID: "done", Columns: []string{"Server", "Moved", "Status"}, Weights: []int{35, 30, 35}, Empty: "Nothing has moved yet."}
	for _, r := range s.rows {
		if r.State == asCutOver || r.State == asRolledBack {
			status, tone := "Running on the new platform", srGood
			if f, ok := s.fixups[srKey(r.Name)]; ok && (f.State == guestFixFailed || f.State == guestFixWarning) {
				status, tone = "Running, final checks in progress", srWarn
			}
			if r.State == asRolledBack {
				status, tone = "Back on its old platform for now", srWarn
			}
			done.Rows = append(done.Rows, srRow{Cells: []srCell{{Text: r.Name, Bold: true}, {Text: srWhen(r.CutOver)}, {Text: status, Tone: tone}}})
		}
	}
	sections = append(sections, srSection{ID: "moved", Title: "Moved so far", Level: 1, Blocks: []srBlock{{Kind: "table", Table: done}}})
	if s.in.Customer == "" {
		if sums := asCustomerSummaries(s.rows); len(sums) > 0 {
			t := &srTable{ID: "exec-customers", Columns: []string{"Customer or site", "Servers", "Moved"}, Weights: []int{50, 25, 25}}
			for _, c := range sums {
				name := c.Name
				if name == "" {
					name = "No customer"
				}
				t.Rows = append(t.Rows, srRow{Cells: []srCell{{Text: name, Bold: true}, {Text: fmt.Sprint(c.Total)}, {Text: fmt.Sprint(c.States[asCutOver])}}})
			}
			sections = append(sections, srSection{ID: "customers", Title: "By customer or site", Level: 1, Blocks: []srBlock{{Kind: "table", Table: t}}})
		}
	}
	doc.Sections = sections
}

// srFileName is the base name of one report file.
func srFileName(kind, customer string, now time.Time) string {
	name := map[string]string{srKindStatus: "Status", srKindVMs: "VM-Detail", srKindCutovers: "Cutovers", srKindRisks: "Risks", srKindChanges: "Changes", srKindExecutive: "Executive-Summary",
		srKindSchedule: "Cutover-Schedule", srKindCustomers: "Customers", srKindAsBuilt: "As-Built", srKindCapacity: "Capacity", srKindHardware: "Hardware", srKindStorage: "Storage", srKindNetwork: "Networks",
		srKindLicensing: "Licensing", srKindBackups: "Backups", srKindRoles: "Role-Health", srKindRollbacks: "Rollbacks", srKindChangeLog: "Change-Log", srKindDirectory: "Directory"}[kind]
	return name + strings.TrimPrefix(asReportFileName(customer, now), "Status")
}

// srMainTable is the table a CSV holds: the report's largest.
func srMainTable(doc srDoc) *srTable {
	var best *srTable
	for _, s := range doc.Sections {
		for _, b := range s.Blocks {
			if b.Table != nil && (best == nil || len(b.Table.Rows) > len(best.Rows)) {
				best = b.Table
			}
		}
	}
	return best
}

// srWritten is one file a write made.
type srWritten struct {
	Kind   string `json:"kind"`
	Title  string `json:"title"`
	Format string `json:"format"`
	Path   string `json:"path"`
	Name   string `json:"name"`
}

// srCheckChoice keeps known kinds and formats once each, in the picker's
// order, and refuses an empty choice.
func srCheckChoice(kinds, formats []string) ([]string, []string, error) {
	wantK, wantF := map[string]bool{}, map[string]bool{}
	for _, k := range kinds {
		if _, ok := srKindByID(k); !ok {
			return nil, nil, fmt.Errorf("there is no report called %q", k)
		}
		wantK[k] = true
	}
	for _, f := range formats {
		if srFormatNames[f] == "" {
			return nil, nil, fmt.Errorf("reports cannot be written as %q", f)
		}
		wantF[f] = true
	}
	outK, outF := []string{}, []string{}
	for _, k := range srKinds {
		if wantK[k.ID] {
			outK = append(outK, k.ID)
		}
	}
	for _, f := range []string{srFormatHTML, srFormatDocx, srFormatPDF, srFormatXLSX, srFormatCSV, srFormatMD, srFormatJSON} {
		if wantF[f] {
			outF = append(outF, f)
		}
	}
	if len(outK) == 0 {
		return nil, nil, fmt.Errorf("pick at least one report")
	}
	if len(outF) == 0 {
		return nil, nil, fmt.Errorf("pick at least one format")
	}
	return outK, outF, nil
}

// writeStatusReports writes each chosen report in each chosen format into
// folder. A file is never replaced: names carry the time to the second, and
// a name already there gets a number.
func writeStatusReports(folder string, kinds, formats []string, in srInput) ([]srWritten, error) {
	kinds, formats, err := srCheckChoice(kinds, formats)
	if err != nil {
		return nil, err
	}
	if in.Now.IsZero() {
		in.Now = time.Now()
	}
	if err := os.MkdirAll(folder, 0755); err != nil {
		return nil, err
	}
	var logo []byte
	var logoType string
	if in.Options.Logo != "" {
		if logo, logoType, err = srLoadLogo(in.Options.Logo); err != nil {
			return nil, err
		}
	}
	out := []srWritten{}
	for _, kind := range kinds {
		doc, err := srBuild(kind, in)
		if err != nil {
			return out, err
		}
		doc.Look.Logo, doc.Look.LogoType = logo, logoType
		base := srFileName(kind, in.Customer, in.Now)
		for _, format := range formats {
			path := srFreeName(folder, base, format)
			switch format {
			case srFormatHTML:
				var page []byte
				if kind == srKindDirectory && len(in.Directory) > 0 {
					// The directory report keeps its object tree (rule 177).
					page, err = dxTreeReportHTML(in.Directory, doc.Title, doc.Subtitle, in.Version)
				} else {
					page, err = srReportHTML(doc, in.Version)
				}
				if err == nil {
					err = os.WriteFile(path, page, 0600)
				}
			case srFormatDocx:
				err = writeStatusReportDocx(path, doc, in.Version)
			case srFormatPDF:
				err = writeStatusReportPDF(path, doc, in.Version)
			case srFormatCSV:
				t := srMainTable(doc)
				header, rows := []string{"Nothing"}, [][]string{}
				if t != nil {
					header = t.Columns
					for _, r := range t.Rows {
						line := make([]string, len(r.Cells))
						for i, c := range r.Cells {
							line[i] = strings.TrimSpace(c.Text + " " + c.Sub)
						}
						rows = append(rows, line)
					}
				}
				err = writeCSVFile(path, header, rows)
			case srFormatXLSX:
				err = writeStatusReportXLSX(path, doc)
			case srFormatJSON:
				err = writeStatusReportJSON(path, doc, in.Version)
			case srFormatMD:
				err = srWriteNew(path, []byte(statusReportMarkdown(doc, in.Version)))
			}
			if err != nil {
				return out, fmt.Errorf("%s (%s) was not written: %w", doc.Title, srFormatNames[format], err)
			}
			out = append(out, srWritten{Kind: kind, Title: doc.Title, Format: format, Path: path, Name: filepath.Base(path)})
		}
	}
	return out, nil
}

func srFreeName(folder, base, ext string) string {
	path := filepath.Join(folder, base+"."+ext)
	for n := 2; ; n++ {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return path
		}
		path = filepath.Join(folder, fmt.Sprintf("%s-%d.%s", base, n, ext))
	}
}
