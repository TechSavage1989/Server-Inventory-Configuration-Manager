package main

// Report options (2026-12-02, owner: "Provide as many relevant report options
// and types and formats as possible", "I also mean the way its reported and
// the way it's presented and what is reported"). The Write reports wizard
// sends srOptions with the chosen reports: what is reported (customer, which
// environment, a date range, the sections and columns to leave out, summary
// or full detail), how it is arranged (grouping and sorting) and how it looks
// (charts, theme, accent colour, logo, prepared for and by). Every option
// only changes how the report is drawn from what the application holds; none
// changes anything on any server or VM.

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// srOptions are the operator's choices for one write. The zero value is the
// full report with charts in the light theme.
type srOptions struct {
	// Detail is "full" ("" too) or "summary": a summary keeps the chapters,
	// tiles and charts and the first rows of each table.
	Detail string `json:"detail,omitempty"`
	// Since and Until are dates (2006-01-02, local time) that limit the
	// lists of things that happened: cutovers, changes, roll backs and the
	// change log. Until includes that whole day.
	Since string `json:"since,omitempty"`
	Until string `json:"until,omitempty"`
	// Environment is the server (vCenter, ESXi host, Hyper-V host or
	// cluster) of an open Discovery connection the environment reports
	// cover; "" covers every open one.
	Environment string `json:"environment,omitempty"`
	// Group splits each table that can be grouped into one part per value
	// of this key (srGroupKeys); "" does not group.
	Group string `json:"group,omitempty"`
	// Sort orders table rows: "" as the report puts them (what needs
	// attention first), "name", "newest" or "oldest".
	Sort string `json:"sort,omitempty"`
	// NoCharts leaves the charts out.
	NoCharts bool `json:"noCharts,omitempty"`
	// Skip lists sections to leave out as "kind:part".
	Skip []string `json:"skip,omitempty"`
	// HideColumns lists table columns to leave out, by heading.
	HideColumns []string `json:"hideColumns,omitempty"`
	// Theme is the web page's look: "" light, "dark", or "auto" to follow
	// the reader's own setting. Word and PDF are always light, for print.
	Theme string `json:"theme,omitempty"`
	// Accent is the colour of headings and bars (srAccents).
	Accent string `json:"accent,omitempty"`
	// Title replaces the report's title; PreparedFor and PreparedBy go on
	// the cover.
	Title       string `json:"title,omitempty"`
	PreparedFor string `json:"preparedFor,omitempty"`
	PreparedBy  string `json:"preparedBy,omitempty"`
	// Notes is a paragraph put at the start of every report.
	Notes string `json:"notes,omitempty"`
	// Logo is the full path of a PNG or JPEG file put on the cover.
	Logo string `json:"logo,omitempty"`
}

// srLook is how a report is drawn, carried on the srDoc.
type srLook struct {
	Theme       string `json:"theme,omitempty"`
	Accent      string `json:"accent,omitempty"`
	AccentHex   string `json:"accentHex,omitempty"`
	PreparedFor string `json:"preparedFor,omitempty"`
	PreparedBy  string `json:"preparedBy,omitempty"`
	Notes       string `json:"notes,omitempty"`
	Summary     bool   `json:"summary,omitempty"`
	// Logo is the image itself (PNG or JPEG), loaded when the files are
	// written; LogoType is "png" or "jpeg".
	Logo     []byte `json:"-"`
	LogoType string `json:"-"`
}

// srChart is a bar chart: one bar per item against Max (each bar's own Max
// when set, else the largest value).
type srChart struct {
	ID    string  `json:"id"`
	Title string  `json:"title"`
	Unit  string  `json:"unit,omitempty"`
	Bars  []srBar `json:"bars"`
}

type srBar struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
	Max   float64 `json:"max,omitempty"`
	// Text is what the bar says beside it ("62% of 4.0 TB").
	Text string `json:"text"`
	Tone string `json:"tone,omitempty"`
}

// srPercent is a bar's share of its maximum, 0 to 100.
func srPercent(b srBar, chartMax float64) int {
	max := b.Max
	if max <= 0 {
		max = chartMax
	}
	if max <= 0 || b.Value <= 0 {
		return 0
	}
	p := int(b.Value*100/max + 0.5)
	if p > 100 {
		p = 100
	}
	if p < 1 {
		p = 1
	}
	return p
}

func (c *srChart) max() float64 {
	m := 0.0
	for _, b := range c.Bars {
		if b.Value > m {
			m = b.Value
		}
	}
	return m
}

// srAccents are the accent colours offered, with their hex value.
var srAccents = []struct{ ID, Name, Hex string }{
	{"blue", "Blue", "2563EB"},
	{"teal", "Teal", "0F8B8D"},
	{"green", "Green", "2F855A"},
	{"purple", "Purple", "6B46C1"},
	{"orange", "Orange", "C05621"},
	{"red", "Red", "C53030"},
	{"slate", "Slate", "475569"},
}

func srAccentHex(id string) string {
	for _, a := range srAccents {
		if a.ID == id {
			return a.Hex
		}
	}
	return srAccents[0].Hex
}

// srGroupKeys are the values a table can be grouped by, in the order the
// picker shows them.
var srGroupKeys = []struct{ ID, Name string }{
	{"customer", "Customer or site"},
	{"state", "State"},
	{"wave", "Wave"},
	{"plan", "Plan or job"},
	{"method", "How it moves"},
	{"environment", "Environment"},
	{"cluster", "Cluster"},
	{"host", "Host"},
	{"datastore", "Datastore or volume"},
	{"network", "Network"},
	{"power", "Power state"},
	{"os", "Operating system"},
	{"role", "Role"},
	{"result", "Result"},
	{"by", "Who did it"},
	{"vm", "VM"},
}

func srGroupName(id string) string {
	for _, g := range srGroupKeys {
		if g.ID == id {
			return g.Name
		}
	}
	return id
}

// srSorts are the row orders offered.
var srSorts = []struct{ ID, Name string }{
	{"", "As the report puts them (what needs attention first)"},
	{"name", "By name"},
	{"newest", "Newest first"},
	{"oldest", "Oldest first"},
}

// srOptionChoices is what the picker offers besides the reports and formats.
func srOptionChoices() map[string]any {
	accents := []map[string]string{}
	for _, a := range srAccents {
		accents = append(accents, map[string]string{"id": a.ID, "name": a.Name, "hex": "#" + a.Hex})
	}
	groups := []map[string]string{{"id": "", "name": "Don't group"}}
	for _, g := range srGroupKeys {
		groups = append(groups, map[string]string{"id": g.ID, "name": g.Name})
	}
	sorts := []map[string]string{}
	for _, s := range srSorts {
		sorts = append(sorts, map[string]string{"id": s.ID, "name": s.Name})
	}
	return map[string]any{"accents": accents, "groups": groups, "sorts": sorts,
		"themes":  []map[string]string{{"id": "", "name": "Light"}, {"id": "dark", "name": "Dark"}, {"id": "auto", "name": "Follow the reader's setting"}},
		"details": []map[string]string{{"id": "", "name": "Full: every row and every part"}, {"id": "summary", "name": "Summary: chapters, tiles, charts and the first rows"}}}
}

const (
	srTextLimit    = 120
	srNotesLimit   = 2000
	srLogoLimit    = 1 << 20
	srSummaryRows  = 15
	srSkipLimit    = 400
	srColumnsLimit = 100
)

func srCleanText(name, text string, limit int) (string, error) {
	text = strings.TrimSpace(text)
	if len([]rune(text)) > limit {
		return "", fmt.Errorf("%s can be at most %d characters", name, limit)
	}
	for _, r := range text {
		if r < 0x20 && r != '\n' && r != '\t' {
			return "", fmt.Errorf("%s holds a character that cannot be shown", name)
		}
	}
	return text, nil
}

// srCheckOptions refuses options the picker never sends and cleans the rest.
func srCheckOptions(o srOptions) (srOptions, error) {
	var err error
	switch o.Detail {
	case "", "full":
		o.Detail = ""
	case "summary":
	default:
		return o, fmt.Errorf("the detail level %q is not one this version writes", o.Detail)
	}
	for _, d := range []*string{&o.Since, &o.Until} {
		*d = strings.TrimSpace(*d)
		if *d != "" {
			if _, err := time.ParseInLocation("2006-01-02", *d, time.Local); err != nil {
				return o, fmt.Errorf("the date %q is not a date like 2026-12-01", *d)
			}
		}
	}
	if o.Since != "" && o.Until != "" && o.Until < o.Since {
		return o, fmt.Errorf("the date range ends before it starts")
	}
	if o.Group != "" && srGroupName(o.Group) == o.Group {
		return o, fmt.Errorf("reports cannot be grouped by %q", o.Group)
	}
	known := false
	for _, s := range srSorts {
		known = known || s.ID == o.Sort
	}
	if !known {
		return o, fmt.Errorf("reports cannot be sorted by %q", o.Sort)
	}
	switch o.Theme {
	case "", "dark", "auto":
	default:
		return o, fmt.Errorf("the theme %q is not one this version writes", o.Theme)
	}
	if o.Accent != "" && srAccentHex(o.Accent) == srAccents[0].Hex && o.Accent != srAccents[0].ID {
		return o, fmt.Errorf("the colour %q is not one this version offers", o.Accent)
	}
	if o.Title, err = srCleanText("The title", o.Title, srTextLimit); err != nil {
		return o, err
	}
	if o.PreparedFor, err = srCleanText("Prepared for", o.PreparedFor, srTextLimit); err != nil {
		return o, err
	}
	if o.PreparedBy, err = srCleanText("Prepared by", o.PreparedBy, srTextLimit); err != nil {
		return o, err
	}
	if o.Notes, err = srCleanText("The note", o.Notes, srNotesLimit); err != nil {
		return o, err
	}
	if o.Environment, err = srCleanText("The environment", o.Environment, 260); err != nil {
		return o, err
	}
	if len(o.Skip) > srSkipLimit || len(o.HideColumns) > srColumnsLimit {
		return o, fmt.Errorf("too many sections or columns were left out")
	}
	o.Logo = strings.TrimSpace(o.Logo)
	if o.Logo != "" && !srFullPath(o.Logo) {
		return o, fmt.Errorf("the logo must be a full path to a PNG or JPEG file")
	}
	return o, nil
}

// srFullPath accepts a drive path (C:\...) or a UNC path, without "..".
func srFullPath(path string) bool {
	if strings.Contains(path, "..") {
		return false
	}
	if strings.HasPrefix(path, `\\`) && len(path) > 4 {
		return true
	}
	if len(path) > 3 && path[1] == ':' && (path[2] == '\\' || path[2] == '/') {
		c := path[0] | 0x20
		return c >= 'a' && c <= 'z'
	}
	return strings.HasPrefix(path, "/") // tests on Linux
}

// srLoadLogo reads the logo file: PNG or JPEG only, at most 1 MB.
func srLoadLogo(path string) ([]byte, string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, "", fmt.Errorf("the logo could not be read: %w", err)
	}
	if info.IsDir() || info.Size() > srLogoLimit {
		return nil, "", fmt.Errorf("the logo must be a PNG or JPEG file of at most 1 MB")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("the logo could not be read: %w", err)
	}
	return srLogoType(data)
}

func srLogoType(data []byte) ([]byte, string, error) {
	switch {
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return data, "png", nil
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		return data, "jpeg", nil
	}
	return nil, "", fmt.Errorf("the logo must be a PNG or JPEG file")
}

// srRange is the chosen date range as times: since at the start of its day,
// until at the start of the day after.
func srRange(o srOptions, now time.Time) (time.Time, time.Time) {
	var since, until time.Time
	if t, err := time.ParseInLocation("2006-01-02", o.Since, time.Local); err == nil && o.Since != "" {
		since = t
	}
	if t, err := time.ParseInLocation("2006-01-02", o.Until, time.Local); err == nil && o.Until != "" {
		until = t.AddDate(0, 0, 1)
	}
	return since, until
}

// srRowGroups is a status row's group values.
func srRowGroups(r asRow) map[string]string {
	method := asMethodText[r.Kind]
	if r.Method != "" {
		method = r.Method
	}
	state := r.StateText
	if state == "" {
		state = asStateText[r.State]
	}
	g := map[string]string{"customer": r.Customer, "state": state, "method": method, "plan": r.PlanName, "host": r.Host, "os": r.OS, "vm": r.Name}
	if r.Wave > 0 {
		g["wave"] = fmt.Sprintf("Wave %d", r.Wave)
	}
	if len(r.Roles) > 0 {
		g["role"] = srRoleNames(r.Roles)
	}
	return g
}

func srRoleNames(roles []string) string {
	names := []string{}
	for _, r := range roles {
		switch r {
		case rcRoleSQL:
			names = append(names, "SQL Server")
		case rcRoleDC:
			names = append(names, "Domain controller")
		default:
			names = append(names, r)
		}
	}
	return strings.Join(names, ", ")
}

// srApplyOptions draws the built report the way the options ask: the look,
// the facts, then sorting, grouping, columns, sections and detail.
func srApplyOptions(doc *srDoc, s *srScope, info srKindInfo) {
	o := s.in.Options
	doc.Look = srLook{Theme: o.Theme, Accent: o.Accent, AccentHex: srAccentHex(o.Accent), PreparedFor: o.PreparedFor, PreparedBy: o.PreparedBy, Notes: o.Notes, Summary: o.Detail == "summary"}
	if o.Title != "" {
		doc.Title = o.Title + ": " + info.Title
	}
	if o.PreparedFor != "" {
		doc.Facts = append(doc.Facts, [2]string{"Prepared for", o.PreparedFor})
	}
	if o.PreparedBy != "" {
		doc.Facts = append(doc.Facts, [2]string{"Prepared by", o.PreparedBy})
	}
	if !s.since.IsZero() || !s.until.IsZero() {
		doc.Facts = append(doc.Facts, [2]string{"Dates", srRangeText(o)})
	}
	if o.Detail == "summary" {
		doc.Facts = append(doc.Facts, [2]string{"Detail", "Summary"})
	}
	if o.Group != "" {
		doc.Facts = append(doc.Facts, [2]string{"Grouped by", srGroupName(o.Group)})
	}
	skip := map[string]bool{}
	for _, k := range o.Skip {
		skip[strings.ToLower(k)] = true
	}
	hide := map[string]bool{}
	for _, c := range o.HideColumns {
		hide[strings.ToLower(strings.TrimSpace(c))] = true
	}
	out := []srSection{}
	dropping := false
	for _, sec := range doc.Sections {
		part := sec.Part
		if part == "" {
			part = sec.ID
		}
		if sec.Level <= 1 {
			// Every chapter names its part, so the picker can offer it.
			sec.Part = part
		}
		if sec.Level <= 1 {
			dropping = skip[strings.ToLower(doc.Kind+":"+part)]
		}
		if dropping || skip[strings.ToLower(doc.Kind+":"+part)] {
			continue
		}
		if o.Detail == "summary" && sec.Level == 2 {
			continue
		}
		blocks := []srBlock{}
		var groups []srSection
		for _, b := range sec.Blocks {
			if b.Kind == "chart" && o.NoCharts {
				continue
			}
			if b.Table != nil {
				srSortRows(b.Table, o.Sort)
				if o.Group != "" && o.Detail != "summary" {
					if parts := srGroupTable(b.Table, o.Group, sec); len(parts) > 1 {
						blocks = append(blocks, srBlock{Kind: "table", Table: srGroupSummary(b.Table, o.Group, parts)})
						groups = append(groups, parts...)
						continue
					}
				}
				srHideColumns(b.Table, hide)
				if o.Detail == "summary" && len(b.Table.Rows) > srSummaryRows {
					more := len(b.Table.Rows) - srSummaryRows
					b.Table.Rows = b.Table.Rows[:srSummaryRows]
					blocks = append(blocks, b, srBlock{Kind: "note", Text: fmt.Sprintf("And %d more rows in the full report.", more)})
					continue
				}
			}
			blocks = append(blocks, b)
		}
		sec.Blocks = blocks
		out = append(out, sec)
		for i := range groups {
			for j := range groups[i].Blocks {
				if t := groups[i].Blocks[j].Table; t != nil {
					srHideColumns(t, hide)
				}
			}
		}
		out = append(out, groups...)
	}
	if o.Notes != "" && len(out) > 0 {
		out = append([]srSection{{ID: "notes", Title: "Notes", Level: 1, Blocks: []srBlock{{Kind: "para", Text: o.Notes}}}}, out...)
	}
	doc.Sections = out
	// Tiles point only at tables still in the report.
	tables := map[string]bool{}
	for _, sec := range doc.Sections {
		for _, b := range sec.Blocks {
			if b.Table != nil {
				tables[b.Table.ID] = true
			}
		}
	}
	for i := range doc.Tiles {
		if doc.Tiles[i].Table != "" && !tables[doc.Tiles[i].Table] {
			doc.Tiles[i].Table, doc.Tiles[i].Filter = "", ""
		}
	}
}

func srRangeText(o srOptions) string {
	switch {
	case o.Since != "" && o.Until != "":
		return "From " + o.Since + " to " + o.Until
	case o.Since != "":
		return "From " + o.Since
	}
	return "Up to " + o.Until
}

func srSortRows(t *srTable, by string) {
	switch by {
	case "name":
		sort.SliceStable(t.Rows, func(i, j int) bool { return srRowName(t.Rows[i]) < srRowName(t.Rows[j]) })
	case "newest", "oldest":
		sort.SliceStable(t.Rows, func(i, j int) bool {
			a, b := t.Rows[i].When, t.Rows[j].When
			if a.IsZero() || b.IsZero() {
				return !a.IsZero() && b.IsZero()
			}
			if by == "newest" {
				return a.After(b)
			}
			return a.Before(b)
		})
	}
}

func srRowName(r srRow) string {
	if len(r.Cells) == 0 {
		return ""
	}
	return strings.ToLower(r.Cells[0].Text)
}

// srGroupTable splits a table into one level-2 section per value of key, in
// name order with rows that have no value last; nil when no row has one.
func srGroupTable(t *srTable, key string, sec srSection) []srSection {
	values, by := []string{}, map[string][]srRow{}
	any := false
	for _, r := range t.Rows {
		v := strings.TrimSpace(r.Group[key])
		any = any || v != ""
		if _, ok := by[v]; !ok {
			values = append(values, v)
		}
		by[v] = append(by[v], r)
	}
	if !any {
		return nil
	}
	sort.SliceStable(values, func(i, j int) bool {
		if (values[i] == "") != (values[j] == "") {
			return values[j] == ""
		}
		return strings.ToLower(values[i]) < strings.ToLower(values[j])
	})
	out := []srSection{}
	for i, v := range values {
		name := v
		if name == "" {
			name = "No " + strings.ToLower(srGroupName(key))
		}
		part := *t
		part.ID = fmt.Sprintf("%s-g%d", t.ID, i+1)
		part.Rows = by[v]
		part.Columns = append([]string{}, t.Columns...)
		part.Weights = append([]int{}, t.Weights...)
		out = append(out, srSection{ID: sec.ID + fmt.Sprintf("-g%d", i+1), Part: srFirstNonEmpty(sec.Part, sec.ID), Title: sec.Title + ": " + name, Level: 2, Wide: sec.Wide, Blocks: []srBlock{{Kind: "table", Table: &part}}})
	}
	return out
}

func srFirstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// srGroupSummary is the table a grouped section shows in place of its rows:
// each group with its row count, linking to its part.
func srGroupSummary(t *srTable, key string, parts []srSection) *srTable {
	sum := &srTable{ID: t.ID, Columns: []string{srGroupName(key), "Rows"}, Weights: []int{70, 30}}
	for _, p := range parts {
		n := 0
		if len(p.Blocks) > 0 && p.Blocks[0].Table != nil {
			n = len(p.Blocks[0].Table.Rows)
		}
		name := p.Title
		if i := strings.LastIndex(name, ": "); i >= 0 {
			name = name[i+2:]
		}
		sum.Rows = append(sum.Rows, srRow{Cells: []srCell{{Text: name, Bold: true, Link: p.ID}, {Text: fmt.Sprint(n)}}})
	}
	return sum
}

// srHideColumns removes the hidden columns; the first column always stays.
func srHideColumns(t *srTable, hide map[string]bool) {
	if len(hide) == 0 {
		return
	}
	keep := []int{}
	for i, c := range t.Columns {
		if i == 0 || !hide[strings.ToLower(c)] {
			keep = append(keep, i)
		}
	}
	if len(keep) == len(t.Columns) {
		return
	}
	cols, weights := []string{}, []int{}
	for _, i := range keep {
		cols = append(cols, t.Columns[i])
		if i < len(t.Weights) {
			weights = append(weights, t.Weights[i])
		}
	}
	for r := range t.Rows {
		cells := []srCell{}
		for _, i := range keep {
			if i < len(t.Rows[r].Cells) {
				cells = append(cells, t.Rows[r].Cells[i])
			}
		}
		t.Rows[r].Cells = cells
	}
	t.Columns, t.Weights = cols, weights
}
