package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Plans from a list and portable templates (2026-11-30, owner on the
// comparison with Double-Take and StarWind V2V, item 12: "a CSV with a saved
// profile that checks every row and skips bad ones with the reason"; "save
// and load plan settings as a JSON template"). A CSV only chooses VMs, their
// waves and copy methods for the ordinary migration plan form: it never
// creates, starts or changes anything by itself. A template is one saved
// defaults profile (migration_profiles.go) in a file of its own, so the same
// settings can be used on another computer; it holds no account, password,
// key or pairing code, because a profile never does.

const (
	mbCSVMaxBytes      = 2 << 20
	mbCSVMaxRows       = 5000
	mbCSVMaxWave       = 99
	migrationTemplateV = "simm-migration-template"
	migrationTemplateN = 128 * 1024
)

// mbCSVRow is one line of an imported list, with what became of it.
type mbCSVRow struct {
	Line   int    `json:"line"`
	Name   string `json:"name"`
	ID     string `json:"id,omitempty"`
	Wave   int    `json:"wave,omitempty"`
	Method string `json:"method,omitempty"`
	OK     bool   `json:"ok"`
	Reason string `json:"reason,omitempty"`
}

// mbCSVResult is what the page shows: every row, and the counts.
type mbCSVResult struct {
	Rows    []mbCSVRow `json:"rows"`
	Taken   int        `json:"taken"`
	Skipped int        `json:"skipped"`
	Columns []string   `json:"columns"`
}

// mbCSVColumn names a column by its header, ignoring case, spaces and
// punctuation, so "VM Name", "vm_name" and "Server" all work.
func mbCSVColumn(header string) string {
	key := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}
		if r >= 'A' && r <= 'Z' {
			return r + 32
		}
		return -1
	}, header)
	switch key {
	case "name", "vm", "vmname", "server", "servername", "computer", "computername", "machine", "hostname", "guest":
		return "name"
	case "wave", "wavenumber", "batch", "group":
		return "wave"
	case "method", "copy", "copymethod", "mode", "copymode":
		return "method"
	}
	return ""
}

// mbCSVMethod reads a copy method: live copies while the VM runs, the
// others copy only at cutover while it is shut down.
func mbCSVMethod(text string) (string, bool) {
	key := strings.ToLower(strings.Join(strings.Fields(text), " "))
	switch key {
	case "", "live", "running", "while running", "sync":
		return "", true
	case "offline", "at cutover", "atcutover", "cutover", "copy at cutover", "shut down", "shutdown", "cold":
		return mbMethodOffline, true
	}
	return "", false
}

// mbCSVReader opens the text as CSV, with a comma, semicolon or tab as the
// separator (whichever the first line uses most), a UTF-8 or UTF-16 byte
// order mark dropped.
func mbCSVReader(data []byte) (*csv.Reader, error) {
	if len(data) > mbCSVMaxBytes {
		return nil, errors.New("The list is larger than 2 MB. Split it into several lists.")
	}
	if bytes.HasPrefix(data, []byte{0xFF, 0xFE}) || bytes.HasPrefix(data, []byte{0xFE, 0xFF}) {
		text, err := vmDecodeUTF16(data)
		if err != nil {
			return nil, err
		}
		data = []byte(text)
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if !utf8.Valid(data) {
		return nil, errors.New("The list is not text. Save it as CSV (UTF-8) and choose it again.")
	}
	first := data
	if i := bytes.IndexByte(first, '\n'); i >= 0 {
		first = first[:i]
	}
	sep, most := ',', bytes.Count(first, []byte{','})
	for _, other := range []rune{';', '\t'} {
		if n := bytes.Count(first, []byte(string(other))); n > most {
			sep, most = other, n
		}
	}
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = sep
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	reader.LazyQuotes = true
	return reader, nil
}

// vmDecodeUTF16 turns UTF-16 text with a byte order mark into a string.
func vmDecodeUTF16(data []byte) (string, error) {
	if len(data)%2 != 0 {
		return "", errors.New("The list is not complete UTF-16 text. Save it as CSV (UTF-8) and choose it again.")
	}
	big := data[0] == 0xFE
	units := make([]rune, 0, len(data)/2)
	for i := 2; i+1 < len(data); i += 2 {
		u := uint16(data[i])<<8 | uint16(data[i+1])
		if !big {
			u = uint16(data[i+1])<<8 | uint16(data[i])
		}
		units = append(units, rune(u))
	}
	var out strings.Builder
	for i := 0; i < len(units); i++ {
		r := units[i]
		if r >= 0xD800 && r < 0xDC00 && i+1 < len(units) && units[i+1] >= 0xDC00 && units[i+1] < 0xE000 {
			r = (r-0xD800)<<10 + (units[i+1] - 0xDC00) + 0x10000
			i++
		}
		out.WriteRune(r)
	}
	return out.String(), nil
}

// mbPlanCSV checks every row of a list against the inventory: each VM must
// be in it once, not a template, not already in a plan or moved, and not
// blocked or a system VM for Hyper-V. A bad row is skipped with the reason;
// the rest are taken. inPlans maps a VM ID to the plan it is in.
func mbPlanCSV(data []byte, inventory *vmInventory, inPlans map[string]string) (mbCSVResult, error) {
	result := mbCSVResult{Rows: []mbCSVRow{}, Columns: []string{}}
	if inventory == nil {
		return result, errors.New("Read vCenter, ESXi or a Hyper-V host in Discovery first.")
	}
	reader, err := mbCSVReader(data)
	if err != nil {
		return result, err
	}
	records := [][]string{}
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return result, fmt.Errorf("The list could not be read as CSV: %v", err)
		}
		records = append(records, record)
		if len(records) > mbCSVMaxRows+1 {
			return result, fmt.Errorf("The list has more than %d rows. Split it into several lists.", mbCSVMaxRows)
		}
	}
	// A header names the columns; a list without one is one name per line
	// (and an optional wave and method after it).
	columns := map[string]int{"name": 0, "wave": 1, "method": 2}
	start := 0
	if len(records) > 0 {
		found := map[string]int{}
		for i, header := range records[0] {
			if key := mbCSVColumn(header); key != "" {
				if _, seen := found[key]; !seen {
					found[key] = i
				}
			}
		}
		if _, ok := found["name"]; ok {
			columns, start = found, 1
		} else if len(found) > 0 {
			return result, errors.New("The list has a header row but no column of VM names. Name that column Name, VM or Server.")
		}
	}
	for _, key := range []string{"name", "wave", "method"} {
		if _, ok := columns[key]; ok {
			result.Columns = append(result.Columns, key)
		}
	}
	byName := map[string][]vmMachine{}
	for _, vm := range inventory.VMs {
		for _, key := range mbCSVNameKeys(vm) {
			byName[key] = append(byName[key], vm)
		}
	}
	firstLine := map[string]int{}
	cell := func(record []string, key string) string {
		if i, ok := columns[key]; ok && i < len(record) {
			return strings.TrimSpace(record[i])
		}
		return ""
	}
	for index := start; index < len(records); index++ {
		record := records[index]
		row := mbCSVRow{Line: index + 1, Name: cleanProfileText(cell(record, "name"), 128)}
		if row.Name == "" {
			if strings.TrimSpace(strings.Join(record, "")) == "" {
				continue // blank lines are not rows
			}
			row.Reason = "No VM name on this line."
			result.Rows = append(result.Rows, row)
			continue
		}
		row.Reason = mbCSVRowProblem(&row, cell(record, "wave"), cell(record, "method"), byName, firstLine, inPlans, inventory.Server)
		row.OK = row.Reason == ""
		result.Rows = append(result.Rows, row)
	}
	for _, row := range result.Rows {
		if row.OK {
			result.Taken++
		} else {
			result.Skipped++
		}
	}
	if len(result.Rows) == 0 {
		return result, errors.New("The list has no VM names.")
	}
	return result, nil
}

// mbCSVNameKeys are the names a row may use for a VM: its name, and the
// short name of its guest host name, both in lower case.
func mbCSVNameKeys(vm vmMachine) []string {
	keys := []string{strings.ToLower(strings.TrimSpace(vm.Name))}
	host := strings.ToLower(strings.TrimSpace(vm.GuestHostName))
	if i := strings.IndexByte(host, '.'); i > 0 {
		host = host[:i]
	}
	if host != "" && host != keys[0] {
		keys = append(keys, host)
	}
	return keys
}

func mbCSVRowProblem(row *mbCSVRow, waveText, methodText string, byName map[string][]vmMachine, firstLine map[string]int, inPlans map[string]string, server string) string {
	matches := byName[strings.ToLower(row.Name)]
	// A VM's own name wins over another VM's guest host name.
	if len(matches) > 1 {
		exact := []vmMachine{}
		for _, vm := range matches {
			if strings.EqualFold(vm.Name, row.Name) {
				exact = append(exact, vm)
			}
		}
		if len(exact) > 0 {
			matches = exact
		}
	}
	switch {
	case len(matches) == 0:
		return "Not found on " + server + " when it was last read. Check the name, or read " + server + " again in Discovery."
	case len(matches) > 1:
		return fmt.Sprintf("%d VMs answer to this name (in %s). Tick the right one in the list instead.", len(matches), mbCSVPlaces(matches))
	}
	vm := matches[0]
	row.ID, row.Name = vm.ID, vm.Name
	if waveText != "" {
		wave, err := strconv.Atoi(strings.TrimPrefix(strings.ToLower(strings.Join(strings.Fields(waveText), "")), "wave"))
		if err != nil || wave < 0 || wave > mbCSVMaxWave {
			return fmt.Sprintf("The wave %q is not a number from 1 to %d.", waveText, mbCSVMaxWave)
		}
		row.Wave = wave
	}
	method, ok := mbCSVMethod(methodText)
	if !ok {
		return fmt.Sprintf("The copy method %q is not live or at cutover.", methodText)
	}
	row.Method = method
	if line, seen := firstLine[vm.ID]; seen {
		return fmt.Sprintf("Listed again: line %d already takes this VM.", line)
	}
	firstLine[vm.ID] = row.Line
	if vm.Template {
		return "A template, not a VM. Templates are not moved."
	}
	if plan, ok := inPlans[vm.ID]; ok {
		return "Already in the migration plan " + plan + "."
	}
	if vmAlreadyMoved(vm) {
		return "Named as already moved or retired. Tick it in the list if it should move anyway."
	}
	if r := vm.readinessFor("hyperv"); r != nil {
		switch r.Status {
		case "skip":
			return "A VMware system VM. It is not moved."
		case "blocked":
			for _, f := range r.Findings {
				if f.Severity == vmSeverityBlocker {
					return "Blocked: " + f.Message
				}
			}
			return "Blocked for Hyper-V. Open the VM in Discovery to see why."
		}
	}
	return ""
}

func mbCSVPlaces(vms []vmMachine) string {
	places := []string{}
	for _, vm := range vms {
		place := vm.Datacenter
		if vm.Folder != "" {
			place += "/" + vm.Folder
		}
		if place == "" {
			place = vm.Host
		}
		places = append(places, place)
		if len(places) == 3 {
			break
		}
	}
	return strings.Join(places, ", ")
}

// migrationTemplate is a profile in a file of its own.
type migrationTemplate struct {
	Format  string           `json:"format"`
	Schema  int              `json:"schema"`
	Profile migrationProfile `json:"profile"`
}

func encodeMigrationTemplate(p migrationProfile) ([]byte, error) {
	if err := validateMigrationProfile(&p); err != nil {
		return nil, err
	}
	return json.MarshalIndent(migrationTemplate{Format: migrationTemplateV, Schema: 1, Profile: p}, "", "  ")
}

// decodeMigrationTemplate reads a template file, checks it like a saved
// profile and refuses anything else, including an account or password
// field (a template never has one, so a file with one was not made here).
func decodeMigrationTemplate(data []byte) (migrationProfile, error) {
	var t migrationTemplate
	if len(data) > migrationTemplateN {
		return t.Profile, errors.New("The file is too large to be a migration template.")
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&t); err != nil || t.Format != migrationTemplateV {
		return t.Profile, errors.New("The file is not a migration template saved by this application.")
	}
	if t.Schema != 1 {
		return t.Profile, errors.New("The template was saved by a newer version of this application. Update first.")
	}
	lower := strings.ToLower(string(data))
	for _, word := range []string{`"password"`, `"secret"`, `"token"`, `"pairingcode"`, `"key"`} {
		if strings.Contains(lower, word) {
			return t.Profile, errors.New("The template holds a password, key or token field. Templates never do: check where the file came from.")
		}
	}
	if err := validateMigrationProfile(&t.Profile); err != nil {
		return t.Profile, err
	}
	return t.Profile, nil
}

// migrationTemplateName gives an imported template a name not already used,
// adding " (2)", " (3)" and so on.
func migrationTemplateName(list []migrationProfile, name string) string {
	used := func(candidate string) bool {
		for _, p := range list {
			if strings.EqualFold(p.Name, candidate) {
				return true
			}
		}
		return false
	}
	if !used(name) {
		return name
	}
	for n := 2; ; n++ {
		suffix := fmt.Sprintf(" (%d)", n)
		base := name
		for utf8.RuneCountInString(base+suffix) > migrationProfileName {
			_, size := utf8.DecodeLastRuneInString(base)
			base = base[:len(base)-size]
		}
		if !used(base + suffix) {
			return base + suffix
		}
	}
}
