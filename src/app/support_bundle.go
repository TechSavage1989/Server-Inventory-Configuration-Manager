package main

// Support bundle (2026-11-30, comparison report UX idea 2: "One button in
// Help that zips every log, the state without secrets, versions and the
// last errors, to send when something fails in the field"). The bundle is
// one ZIP in the output folder's Support folder. It only reads: logs and
// settings under this application's LocalAppData folder, the state the
// window shows and the All jobs and servers list. Secrets are kept out
// twice: files that hold them are never read (supportSkipFile), and every
// file that goes in passes supportRedact, which blanks the values of
// secret-looking JSON keys and secret-looking "name: value" text.

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	supportFileLimit  = 8 << 20   // the last 8 MB of one file
	supportTotalLimit = 256 << 20 // 256 MB in all, before compression
	supportFileCount  = 5000
	supportRemoved    = "[removed]"
)

// supportFolders are the LocalAppData folders the bundle reads. Browser
// profiles (Runtime), console pictures, restore rollbacks (the NPS one holds
// shared secrets), live server-move packages, repair hive copies and icons
// stay out.
var supportFolders = []string{"Logs", "Settings", "VMware", "Replication", "Rollback", "SQL", "Domain-Controllers", "HyperV-Build", "Health", "Updates", "Migrations", "Backups", "Guest-Migration", "Host-Archive"}

var supportExtensions = map[string]bool{".log": true, ".json": true, ".jsonl": true, ".txt": true, ".csv": true}

// supportSkipNames are files that hold sealed passwords, keys, pairing codes
// or customer device lists, never read.
var supportSkipNames = map[string]bool{"vcenter-signins.json": true, "alerts.json": true, "identity.json": true, "agents.json": true, "rmm-devices.json": true}

var supportSkipPattern = regexp.MustCompile(`(?i)secret|credential|bitlocker|recovery[ _-]?key|private[ _-]?key|password|\.simmsec$|\.pfx$`)

// Private working folders can contain unnamed secret data, including an
// offline domain join blob. Do not descend into them or rely on the name of
// each file to identify its contents.
func supportPrivatePath(rel string) bool {
	for _, part := range strings.Split(rel, "/") {
		if supportSkipPattern.MatchString(part) || strings.EqualFold(part, "FirstBoot-Temp") {
			return true
		}
	}
	return false
}

// supportSkipFile says whether a file (path relative to the LocalAppData
// folder, with forward slashes) stays out, and why.
func supportSkipFile(rel string, size int64) (bool, string) {
	base := strings.ToLower(filepath.Base(rel))
	parts := strings.Split(rel, "/")
	if len(parts) == 0 {
		return true, "outside the folders read"
	}
	known := false
	for _, f := range supportFolders {
		if strings.EqualFold(parts[0], f) {
			known = true
		}
	}
	if !known {
		return true, "outside the folders read"
	}
	if supportSkipNames[base] || supportPrivatePath(rel) {
		return true, "may hold a password, key or pairing code"
	}
	if !supportExtensions[strings.ToLower(filepath.Ext(base))] {
		return true, "not a log or settings file"
	}
	if strings.EqualFold(parts[0], "Updates") && !strings.HasSuffix(base, ".log") && !strings.HasSuffix(base, ".json") {
		return true, "not a log or settings file"
	}
	return false, ""
}

// supportSecretKey says whether a JSON key names a secret.
var supportSecretKey = regexp.MustCompile(`(?i)(password|passphrase|passwd|secret|token|credential|privatekey|cookie|authorization|sealed|pfx|dsrm|apikey|agentkey|productkey|sessionkey|pairingcode|^code$|^key$|^blob$|recoverykey|certkey)`)

// supportSecretText finds "password: value", "token=value" and similar in
// plain text, and Windows product keys.
var supportSecretText = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(password|passphrase|passwd|secret|client[ _-]?secret|token|refresh[ _-]?token|access[ _-]?token|pairing[ _-]?code|api[ _-]?key|private[ _-]?key)(["']?\s*[:=]\s*|\s+is\s+)("(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|\S+)`),
	regexp.MustCompile(`\b[A-Z0-9]{5}-[A-Z0-9]{5}-[A-Z0-9]{5}-[A-Z0-9]{5}-[A-Z0-9]{5}\b`),
	regexp.MustCompile(`(?i)\b(Bearer|Basic)\s+[A-Za-z0-9._~+/=-]+`),
	regexp.MustCompile(`(?i)\b(authorization)(["']?\s*[:=]\s*)("(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|(?:Bearer|Basic)\s+\S+|\S+)`),
}

func supportRedactValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, inner := range t {
			if supportSecretKey.MatchString(k) {
				switch inner.(type) {
				case string:
					if inner.(string) != "" {
						t[k] = supportRemoved
					}
				case nil, bool:
				default:
					t[k] = supportRemoved
				}
				continue
			}
			t[k] = supportRedactValue(inner)
		}
		return t
	case []any:
		for i := range t {
			t[i] = supportRedactValue(t[i])
		}
		return t
	case string:
		return supportRedactString(t)
	}
	return v
}

func supportRedactString(s string) string {
	s = supportSecretText[3].ReplaceAllString(s, "${1}${2}"+supportRemoved)
	s = supportSecretText[0].ReplaceAllString(s, "${1}${2}"+supportRemoved)
	s = supportSecretText[1].ReplaceAllString(s, "XXXXX-XXXXX-XXXXX-XXXXX-XXXXX")
	s = supportSecretText[2].ReplaceAllString(s, "${1} "+supportRemoved)
	return s
}

// supportRedact returns the file's text with secrets removed: JSON is
// parsed and rewritten. A partial JSON file (a tail or a write in progress)
// must never fall back to plain text, because its quoted keys and nested
// values might bypass text redaction. JSON-lines logs keep each safe entry.
func supportRedact(name string, raw []byte) []byte {
	if bytes.HasPrefix(raw, []byte{0xFF, 0xFE}) || bytes.HasPrefix(raw, []byte{0xFE, 0xFF}) {
		text, err := vmDecodeUTF16(raw)
		if err != nil {
			return []byte(`{"omitted":"Incomplete Unicode text was left out to protect secret values."}`)
		}
		raw = []byte(text)
	}
	// Logs written by PowerShell can be UTF-16. A tail with no BOM, a
	// binary file or an unknown encoding is not safe for text redaction.
	if !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
		return []byte(`{"omitted":"Unrecognized text encoding was left out to protect secret values."}`)
	}
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf")))
	if strings.EqualFold(filepath.Ext(name), ".jsonl") {
		var out bytes.Buffer
		for _, line := range bytes.Split(trimmed, []byte{'\n'}) {
			if len(bytes.TrimSpace(line)) == 0 {
				continue
			}
			clean := supportRedact("entry.json", line)
			var compact bytes.Buffer
			if json.Compact(&compact, clean) == nil {
				out.Write(compact.Bytes())
			} else {
				out.Write(clean)
			}
			out.WriteByte('\n')
		}
		return out.Bytes()
	}
	structured := strings.EqualFold(filepath.Ext(name), ".json")
	if structured || (len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[')) {
		var v any
		decoder := json.NewDecoder(bytes.NewReader(trimmed))
		decoder.UseNumber()
		if decoder.Decode(&v) == nil {
			var trailing any
			if decoder.Decode(&trailing) == io.EOF {
				if out, err := json.MarshalIndent(supportRedactValue(v), "", "  "); err == nil {
					return out
				}
			}
		}
		if structured {
			return []byte(`{"omitted":"Incomplete or invalid JSON was left out to protect secret values."}`)
		}
	}
	return []byte(supportRedactString(string(raw)))
}

// supportEntry is one file of the bundle.
type supportEntry struct {
	Name string // path inside the ZIP
	Data []byte
}

type supportProgress struct {
	Step  string `json:"step"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

// supportListFiles lists the LocalAppData files the bundle reads, and those
// it leaves out with the reason.
func supportListFiles(root string) (keep []string, skipped map[string]string) {
	skipped = map[string]string{}
	for _, folder := range supportFolders {
		base := filepath.Join(root, folder)
		filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			rel, relErr := filepath.Rel(root, path)
			if relErr != nil {
				return nil
			}
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				if supportPrivatePath(rel) {
					skipped[rel] = "may hold a password, key or pairing code"
					return fs.SkipDir
				}
				return nil
			}
			info, infoErr := d.Info()
			if infoErr != nil || !info.Mode().IsRegular() {
				return nil
			}
			if skip, why := supportSkipFile(rel, info.Size()); skip {
				if why != "not a log or settings file" {
					skipped[rel] = why
				}
				return nil
			}
			keep = append(keep, rel)
			return nil
		})
	}
	sort.Strings(keep)
	if len(keep) > supportFileCount {
		for _, rel := range keep[supportFileCount:] {
			skipped[rel] = "more than 5000 files"
		}
		keep = keep[:supportFileCount]
	}
	return keep, skipped
}

// supportReadTail reads at most the last supportFileLimit bytes of a file.
func supportReadTail(path string) ([]byte, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, false, err
	}
	cut := false
	if info.Size() > supportFileLimit {
		if _, err := f.Seek(info.Size()-supportFileLimit, io.SeekStart); err != nil {
			return nil, false, err
		}
		cut = true
	}
	data, err := io.ReadAll(io.LimitReader(f, supportFileLimit))
	if cut {
		if i := bytes.IndexByte(data, '\n'); i >= 0 && i < len(data)-1 {
			data = data[i+1:]
		}
	}
	return data, cut, err
}

var supportErrorLine = regexp.MustCompile(`(?i)\b(error|failed|failure|refused|could not|cannot|panic|denied|timed out)\b`)

// supportLastErrors keeps the newest lines that look like errors, at most
// limit, newest last.
func supportLastErrors(logs map[string][]byte, limit int) []string {
	type line struct {
		file, text string
	}
	var all []line
	names := make([]string, 0, len(logs))
	for name := range logs {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		for _, text := range strings.Split(string(logs[name]), "\n") {
			text = strings.TrimSpace(text)
			if text != "" && supportErrorLine.MatchString(text) {
				all = append(all, line{name, text})
			}
		}
	}
	// Log lines start with their time, so sorting the text puts them in order
	// across files.
	sort.SliceStable(all, func(i, j int) bool { return all[i].text < all[j].text })
	if len(all) > limit {
		all = all[len(all)-limit:]
	}
	out := make([]string, 0, len(all))
	for _, l := range all {
		out = append(out, l.text+"    ("+l.file+")")
	}
	return out
}

// supportBuild writes the bundle to target (which must not exist): the
// LocalAppData files under root, the extra entries (already JSON), a list
// of the last errors and a README of what is in it and what was left out.
func supportBuild(target, root string, extra []supportEntry, now time.Time, progress func(supportProgress)) (int, error) {
	if progress == nil {
		progress = func(supportProgress) {}
	}
	progress(supportProgress{Step: "Listing the logs and settings"})
	files, skipped := supportListFiles(root)
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return 0, err
	}
	ok := false
	defer func() {
		if !ok {
			out.Close()
			os.Remove(target)
		}
	}()
	zw := zip.NewWriter(out)
	add := func(name string, data []byte, when time.Time) error {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: when})
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}
	total, cut, logs := 0, []string{}, map[string][]byte{}
	for i, rel := range files {
		progress(supportProgress{Step: "Adding " + rel, Done: i, Total: len(files)})
		path := filepath.Join(root, filepath.FromSlash(rel))
		data, wasCut, err := supportReadTail(path)
		if err != nil {
			skipped[rel] = "could not be read: " + err.Error()
			continue
		}
		if total+len(data) > supportTotalLimit {
			skipped[rel] = "the bundle reached 256 MB"
			continue
		}
		if wasCut {
			cut = append(cut, rel)
		}
		clean := supportRedact(rel, data)
		total += len(clean)
		when := now
		if info, statErr := os.Stat(path); statErr == nil {
			when = info.ModTime()
		}
		if err := add("LocalAppData/"+rel, clean, when); err != nil {
			return 0, err
		}
		if strings.HasSuffix(strings.ToLower(rel), ".log") {
			logs[rel] = clean
		}
	}
	progress(supportProgress{Step: "Adding the application's state", Done: len(files), Total: len(files)})
	for _, e := range extra {
		if err := add(e.Name, supportRedact(e.Name, e.Data), now); err != nil {
			return 0, err
		}
	}
	errorsText := strings.Join(supportLastErrors(logs, 200), "\r\n")
	if errorsText == "" {
		errorsText = "No error lines were found in the logs."
	}
	if err := add("last-errors.txt", []byte(errorsText+"\r\n"), now); err != nil {
		return 0, err
	}
	var readme strings.Builder
	readme.WriteString("Support bundle of Server Inventory and Migration Manager, written " + now.Local().Format("2006-01-02 15:04:05 MST") + ".\r\n\r\n")
	readme.WriteString("about.json       versions, Windows and this computer\r\n")
	readme.WriteString("state.json       what the window showed when the bundle was made\r\n")
	readme.WriteString("servers.json     the All jobs and servers list\r\n")
	readme.WriteString("last-errors.txt  the newest log lines that look like errors\r\n")
	readme.WriteString("LocalAppData/    logs and settings of this application for this Windows account\r\n\r\n")
	readme.WriteString("Secrets were kept out: files that hold sealed passwords, keys, pairing codes or recovery keys were not read, and the values of password, token, key and code fields, and Windows product keys, were replaced with " + supportRemoved + ". Nothing on any server was read or changed.\r\n")
	if len(cut) > 0 {
		readme.WriteString("\r\nOnly the last 8 MB of these files is included:\r\n")
		for _, rel := range cut {
			readme.WriteString("  " + rel + "\r\n")
		}
	}
	if len(skipped) > 0 {
		names := make([]string, 0, len(skipped))
		for rel := range skipped {
			names = append(names, rel)
		}
		sort.Strings(names)
		readme.WriteString("\r\nLeft out:\r\n")
		for _, rel := range names {
			readme.WriteString("  " + rel + ": " + skipped[rel] + "\r\n")
		}
	}
	if err := add("README.txt", []byte(readme.String()), now); err != nil {
		return 0, err
	}
	if err := zw.Close(); err != nil {
		return 0, err
	}
	if err := out.Close(); err != nil {
		return 0, err
	}
	ok = true
	progress(supportProgress{Step: "Done", Done: len(files), Total: len(files)})
	return len(files), nil
}

// supportFileName is the bundle's name for this computer and time.
func supportFileName(computer string, now time.Time) string {
	clean := strings.Map(func(r rune) rune {
		if r < 0x20 || strings.ContainsRune(`<>:"/\|?* `, r) {
			return '-'
		}
		return r
	}, computer)
	if clean == "" {
		clean = "computer"
	}
	return "SIMM-Support-" + clean + "-" + now.Format("20060102-150405") + ".zip"
}

var (
	errSupportRunning = errors.New("A support bundle is already being written.")
	errSupportFailed  = errors.New("The support bundle could not be written. Try again.")
)
