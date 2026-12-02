package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Read other servers (AGENTS rule 172, 2026-12-02, owner: "any way to get
// the discovery feature to work remotely on other systems like it does
// locally?"; "allow configuration of specific servers to read, and also
// allow reading of all, multiple selected, or individual servers discovered
// in the VM cluster/host discovery"). The protected collector runs inside
// each server through PowerShell remoting (Invoke-RemoteDiscovery.ps1) and
// its package is copied back into the output folder, where Report Viewer
// opens it like a local collection. These are the rules, kept free of
// Windows calls so they are tested everywhere; remotediscovery_windows.go
// runs the script.

const (
	rdRunnerName      = "Invoke-RemoteDiscovery.ps1"
	rdMaxServers      = 500
	rdMaxAtOnce       = 4
	rdDefaultAtOnce   = 2
	rdMinFreeBytes    = 2 << 30
	rdZipEntryLimit   = 200000
	rdZipSizeLimit    = 64 << 30
	rdMessageLimit    = 600
	rdSourceTyped     = "typed"
	rdSourceVM        = "vm"
	rdSourceHost      = "host"
	rdSourceDirectory = "ad"
)

// Row states, one set for the list.
const (
	rdIdle     = "idle"
	rdChecking = "checking"
	rdReady    = "ready"
	rdProblem  = "problem"
	rdQueued   = "queued"
	rdReading  = "reading"
	rdDone     = "done"
	rdFailed   = "failed"
	rdStopped  = "stopped"
)

var rdNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.\-]{0,252}$`)

// rdCleanName accepts a computer name, a DNS name or an IPv4 address; never
// a range, a path, a URL or a list.
func rdCleanName(value string) (string, error) {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, `\\`)
	value = strings.TrimSuffix(value, ".")
	if value == "" {
		return "", errors.New("Type a server name or address.")
	}
	if !rdNamePattern.MatchString(value) || strings.Contains(value, "..") {
		return "", fmt.Errorf("%q is not a server name or address. Type one name, such as APP01 or app01.example.com, or one IPv4 address.", value)
	}
	return value, nil
}

// rdKey is how two names of one server are matched: case does not matter.
func rdKey(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

// rdPackageName names the package like a local collection: the server's
// short name (an address stays whole), the time and the run's first 8
// characters.
func rdPackageName(name string, at time.Time, runID string) string {
	short := name
	if !rdLooksLikeAddress(name) {
		if dot := strings.IndexByte(name, '.'); dot > 0 {
			short = name[:dot]
		}
		short = strings.ToUpper(short)
	}
	if len(short) > 63 {
		short = short[:63]
	}
	return fmt.Sprintf("%s_ServerInventory_%s_%s", short, at.Format("20060102_150405"), runID[:8])
}

var rdAddressPattern = regexp.MustCompile(`^\d{1,3}(\.\d{1,3}){3}$`)

func rdLooksLikeAddress(name string) bool { return rdAddressPattern.MatchString(name) }

// rdServer is one saved server. Only names are kept: never an account.
type rdServer struct {
	Name    string    `json:"name"`
	Source  string    `json:"source"`
	AddedAt time.Time `json:"addedAt"`
	// The last outcome, so the list shows it after a restart.
	State     string    `json:"state,omitempty"`
	Message   string    `json:"message,omitempty"`
	Package   string    `json:"package,omitempty"`
	Zip       string    `json:"zip,omitempty"`
	ReadAt    time.Time `json:"readAt,omitempty"`
	Checks    []rdCheck `json:"checks,omitempty"`
	CheckedAt time.Time `json:"checkedAt,omitempty"`
	Facts     *rdFacts  `json:"facts,omitempty"`
}

type rdStoreFile struct {
	Schema  int        `json:"schema"`
	AtOnce  int        `json:"atOnce"`
	Servers []rdServer `json:"servers"`
}

// rdFacts is what Check (and the start of a read) found on the server.
type rdFacts struct {
	Connected bool   `json:"connected"`
	Computer  string `json:"computer"`
	Domain    string `json:"domain"`
	Admin     bool   `json:"admin"`
	Is64      bool   `json:"is64"`
	PSVersion string `json:"psVersion"`
	OS        string `json:"os"`
	FreeBytes int64  `json:"freeBytes"`
	Account   string `json:"account"`
}

// rdCheck is one prerequisite in plain words: what was found, what to do,
// and a command the operator can copy and run on the server when the fix
// has to happen there (this application never turns remoting on remotely).
type rdCheck struct {
	ID      string `json:"id"`
	State   string `json:"state"` // ok, warn, fail
	Title   string `json:"title"`
	Say     string `json:"say"`
	Do      string `json:"do,omitempty"`
	Command string `json:"command,omitempty"`
	Fix     string `json:"fix,omitempty"` // account: use a different account
	Details string `json:"details,omitempty"`
}

// rdChecksFor turns what Check found (or why it could not connect) into the
// checks shown on the row.
func rdChecksFor(name string, f rdFacts, kind, text string) []rdCheck {
	var out []rdCheck
	if !f.Connected {
		switch kind {
		case "access":
			out = append(out, rdCheck{ID: "account", State: "fail", Title: "Account", Say: "Windows refused the account on " + name + ".", Do: "Use an account that is an administrator there. A local account other than the built-in Administrator is filtered by Windows when used remotely, so use a domain account or the built-in Administrator.", Fix: "account", Details: text})
		default:
			check := rdCheck{ID: "remoting", State: "fail", Title: "PowerShell remoting", Say: "This computer could not reach PowerShell remoting on " + name + ".", Do: "Turn on PowerShell remoting on " + name + ": sign in there and run the command below as administrator, or turn it on for many servers through Group Policy. It also needs Windows Remote Management (TCP 5985) allowed through the firewall from this computer.", Command: "Enable-PSRemoting -Force", Details: text}
			if rdLooksLikeAddress(name) {
				check.Do += " Typed as an address, this computer must also trust it for WinRM; typing its DNS name in the domain avoids that."
			}
			out = append(out, check)
		}
		return out
	}
	out = append(out, rdCheck{ID: "remoting", State: "ok", Title: "PowerShell remoting", Say: "Answers as " + firstNonEmpty(f.Computer, name) + "."})
	if f.Admin {
		out = append(out, rdCheck{ID: "account", State: "ok", Title: "Account", Say: firstNonEmpty(f.Account, "The account") + " is an administrator there."})
	} else {
		out = append(out, rdCheck{ID: "account", State: "fail", Title: "Account", Say: firstNonEmpty(f.Account, "The account") + " is not an administrator on " + name + ".", Do: "Use an account in its Administrators group. A local account other than the built-in Administrator is filtered by Windows when used remotely.", Fix: "account"})
	}
	if !f.Is64 {
		out = append(out, rdCheck{ID: "powershell", State: "fail", Title: "Windows PowerShell", Say: "Remoting on " + name + " runs 32-bit Windows PowerShell.", Do: "Use the default Microsoft.PowerShell endpoint there, which is 64-bit on 64-bit Windows."})
	} else if major := rdMajor(f.PSVersion); major > 0 && major < 3 {
		out = append(out, rdCheck{ID: "powershell", State: "fail", Title: "Windows PowerShell", Say: name + " has Windows PowerShell " + f.PSVersion + ".", Do: "Install Windows Management Framework 3.0 or later there; the inventory needs it."})
	} else {
		out = append(out, rdCheck{ID: "powershell", State: "ok", Title: "Windows PowerShell", Say: "Version " + firstNonEmpty(f.PSVersion, "unknown") + ", 64-bit."})
	}
	switch {
	case f.FreeBytes < 0:
		out = append(out, rdCheck{ID: "space", State: "warn", Title: "Free space", Say: "The system drive's free space could not be read."})
	case f.FreeBytes < rdMinFreeBytes:
		out = append(out, rdCheck{ID: "space", State: "warn", Title: "Free space", Say: fmt.Sprintf("Only %s free on the system drive.", formatBytesShortGo(f.FreeBytes)), Do: "The package is made there before it is copied here; free some space if the read fails."})
	default:
		out = append(out, rdCheck{ID: "space", State: "ok", Title: "Free space", Say: formatBytesShortGo(f.FreeBytes) + " free on the system drive."})
	}
	return out
}

func rdMajor(version string) int {
	var major int
	if _, err := fmt.Sscanf(version, "%d", &major); err != nil {
		return 0
	}
	return major
}

func rdChecksPass(checks []rdCheck) bool {
	for _, c := range checks {
		if c.State == "fail" {
			return false
		}
	}
	return len(checks) > 0
}

func formatBytesShortGo(value int64) string {
	const unit = 1024
	if value < unit {
		return fmt.Sprintf("%d B", value)
	}
	div, exp := int64(unit), 0
	for n := value / unit; n >= unit && exp < 4; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(value)/float64(div), "KMGTP"[exp])
}

// rdRow is one server as the list shows it.
type rdRow struct {
	rdServer
	Step      string    `json:"step,omitempty"`
	Percent   int       `json:"percent"`
	Current   string    `json:"current,omitempty"`
	Warnings  int       `json:"warnings"`
	Errors    int       `json:"errors"`
	Sections  int       `json:"sections"`
	CopyDone  int64     `json:"copyDone,omitempty"`
	CopyTotal int64     `json:"copyTotal,omitempty"`
	StartedAt time.Time `json:"startedAt,omitempty"`
	EndedAt   time.Time `json:"endedAt,omitempty"`
	Log       []string  `json:"log,omitempty"`

	completed map[string]bool
	cancel    context.CancelFunc
}

const rdLogLines = 400

// rdApplyLine reads one line the script wrote: a collector log line (the
// same "Starting:" and "Completed:" lines a local collection counts) or an
// @@RD@@ event.
func rdApplyLine(row *rdRow, line string) {
	line = strings.TrimRight(line, "\r\n")
	if line == "" {
		return
	}
	if strings.HasPrefix(line, "@@RD@@") {
		var event struct {
			Event string `json:"event"`
			Step  string `json:"step"`
			Done  int64  `json:"done"`
			Total int64  `json:"total"`
		}
		if json.Unmarshal([]byte(line[len("@@RD@@"):]), &event) != nil {
			return
		}
		switch event.Event {
		case "step":
			row.Step = event.Step
			switch event.Step {
			case "connect":
				row.Current = "Connecting"
			case "collect":
				row.Current = "Starting the inventory"
				if row.Percent < 5 {
					row.Percent = 5
				}
			case "copy":
				row.Current = "Copying the package here"
				if row.Percent < 93 {
					row.Percent = 93
				}
			}
		case "copy":
			row.CopyDone, row.CopyTotal = event.Done, event.Total
			if event.Total > 0 {
				p := 93 + int(event.Done*5/event.Total)
				if p > row.Percent {
					row.Percent = p
				}
			}
		}
		return
	}
	row.Log = append(row.Log, line)
	if len(row.Log) > rdLogLines {
		row.Log = row.Log[len(row.Log)-rdLogLines:]
	}
	upper := strings.ToUpper(line)
	if strings.Contains(upper, "[WARN]") {
		row.Warnings++
	}
	if strings.Contains(upper, "[ERROR]") {
		row.Errors++
	}
	if i := strings.Index(line, "Starting: "); i >= 0 {
		if name := strings.TrimSpace(line[i+len("Starting: "):]); name != "" {
			row.Current = name
			if row.Percent < 8 {
				row.Percent = 8
			}
		}
	}
	name := ""
	if i := strings.Index(line, "Completed: "); i >= 0 {
		name = strings.TrimSpace(line[i+len("Completed: "):])
	} else if i := strings.Index(line, "Failed: "); i >= 0 {
		name = strings.TrimSpace(line[i+len("Failed: "):])
		if dot := strings.Index(name, ". "); dot >= 0 {
			name = name[:dot]
		}
	}
	if name != "" {
		if row.completed == nil {
			row.completed = map[string]bool{}
		}
		if !row.completed[name] {
			row.completed[name] = true
			row.Sections++
			p := 8 + row.Sections*82/49
			if p > 92 {
				p = 92
			}
			if p > row.Percent {
				row.Percent = p
			}
		}
	}
}

// rdReadJob is what one read needs.
type rdReadJob struct {
	Name                string
	PackageName         string
	RunID               string
	Destination         string
	InventoryCategories []string
	ExportCategories    []string
	EventLogDays        int
	AclTimeoutSeconds   int
}

// rdReadReply is what the script returns after copying the ZIP here.
type rdReadReply struct {
	Zip      string `json:"zip"`
	Marker   string `json:"marker"`
	Hash     string `json:"hash"`
	Size     int64  `json:"size"`
	Computer string `json:"computer"`
	Error    string `json:"error"`
	Kind     string `json:"kind"`
}

// rdCheckReply is what Check returns.
type rdCheckReply struct {
	rdFacts
	Error string `json:"error"`
	Kind  string `json:"kind"`
}

// rdExec runs the script; tests replace it.
type rdExec interface {
	Check(ctx context.Context, name string, line func(string)) (rdCheckReply, error)
	Read(ctx context.Context, job rdReadJob, line func(string)) (rdReadReply, error)
}

// rdFinishRead checks the copied ZIP against the server's checksum, unpacks
// it beside it as the package folder, puts back the completion marker the
// collector wrote after the ZIP, and checks the reports like a local
// collection. It never writes over an existing folder.
func rdFinishRead(job rdReadJob, reply rdReadReply) (string, error) {
	zipPath := filepath.Join(job.Destination, job.PackageName+".zip")
	if filepath.Clean(reply.Zip) != filepath.Clean(zipPath) {
		return "", errors.New("the copied ZIP is not where it was expected")
	}
	sum, err := rdFileSHA256(zipPath)
	if err != nil {
		return "", err
	}
	want := strings.ToLower(strings.Fields(strings.TrimSpace(reply.Hash) + " ")[0])
	if want == "" || want != sum {
		return "", fmt.Errorf("the copied ZIP does not match the checksum %s made (%s, copy %s)", job.Name, firstNonEmpty(want, "none"), sum)
	}
	if err := os.WriteFile(zipPath+".sha256.txt", []byte(strings.ToUpper(sum)+" *"+filepath.Base(zipPath)+"\r\n"), 0644); err != nil {
		return "", err
	}
	packagePath := filepath.Join(job.Destination, job.PackageName)
	if _, err := os.Stat(packagePath); err == nil {
		return "", fmt.Errorf("the folder %s already exists", packagePath)
	}
	if err := rdExtractZip(zipPath, packagePath); err != nil {
		_ = os.RemoveAll(packagePath)
		return "", err
	}
	marker := filepath.Join(packagePath, "00-Summary", "COLLECTION-COMPLETED.json")
	if err := os.WriteFile(marker, []byte(reply.Marker), 0644); err != nil {
		return packagePath, err
	}
	return packagePath, rdValidateOutput(packagePath, job.RunID)
}

func rdFileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// rdExtractZip unpacks only entries that stay inside dest: no absolute
// paths, no "..", no drive letters, no links.
func rdExtractZip(zipPath, dest string) error {
	archive, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("the copied ZIP could not be opened: %w", err)
	}
	defer archive.Close()
	if len(archive.File) > rdZipEntryLimit {
		return errors.New("the copied ZIP has too many entries")
	}
	root := filepath.Clean(dest)
	if err := os.MkdirAll(root, 0755); err != nil {
		return err
	}
	var total uint64
	for _, entry := range archive.File {
		name := strings.ReplaceAll(entry.Name, `\`, "/")
		if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, ":") {
			return fmt.Errorf("the copied ZIP holds an entry outside its folder: %q", entry.Name)
		}
		for _, part := range strings.Split(name, "/") {
			if part == ".." {
				return fmt.Errorf("the copied ZIP holds an entry outside its folder: %q", entry.Name)
			}
		}
		target := filepath.Join(root, filepath.FromSlash(name))
		if target != root && !strings.HasPrefix(target, root+string(filepath.Separator)) {
			return fmt.Errorf("the copied ZIP holds an entry outside its folder: %q", entry.Name)
		}
		mode := entry.Mode()
		if mode&os.ModeSymlink != 0 {
			return fmt.Errorf("the copied ZIP holds a link: %q", entry.Name)
		}
		if strings.HasSuffix(name, "/") || mode.IsDir() {
			if err := os.MkdirAll(target, 0755); err != nil {
				return err
			}
			continue
		}
		total += entry.UncompressedSize64
		if total > rdZipSizeLimit {
			return errors.New("the copied ZIP unpacks to more than 64 GB")
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		if err := rdExtractOne(entry, target); err != nil {
			return err
		}
	}
	return nil
}

func rdExtractOne(entry *zip.File, target string) error {
	in, err := entry.Open()
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, io.LimitReader(in, int64(entry.UncompressedSize64)+1)); err != nil {
		out.Close()
		return err
	}
	if !entry.Modified.IsZero() {
		defer os.Chtimes(target, entry.Modified, entry.Modified)
	}
	return out.Close()
}

// rdValidateOutput checks what a local collection's final check does that
// holds for a package made elsewhere: the reports and summary, a Word file
// with its parts and title, and a completed marker of this run. Paths in the
// marker are the server's own, so only their file names are compared.
func rdValidateOutput(packagePath, runID string) error {
	docx := filepath.Join(packagePath, "OPEN-FIRST - Server Inventory Report.docx")
	required := []string{
		filepath.Join(packagePath, "00-Summary", "READ-FIRST-Server-Summary.txt"),
		filepath.Join(packagePath, "00-Summary", "Collector-Results.csv"),
		filepath.Join(packagePath, "00-Summary", "COLLECTION-COMPLETED.json"),
		filepath.Join(packagePath, "Logs", "Collection.log"),
		filepath.Join(packagePath, "SHA256-Manifest.csv"),
		docx,
		filepath.Join(packagePath, "OPEN-FIRST - Server Inventory Report.html"),
		filepath.Join(packagePath, "OPEN-FIRST - Server Inventory Summary.txt"),
	}
	var missing []string
	for _, path := range required {
		if info, err := os.Stat(path); err != nil || info.Size() == 0 {
			missing = append(missing, filepath.Base(path))
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("the package is missing %s", strings.Join(missing, ", "))
	}
	archive, err := zip.OpenReader(docx)
	if err != nil {
		return fmt.Errorf("the Word report could not be opened: %w", err)
	}
	defer archive.Close()
	parts := map[string]*zip.File{}
	for _, entry := range archive.File {
		parts[entry.Name] = entry
	}
	for _, name := range []string{"[Content_Types].xml", "word/document.xml", "word/styles.xml", "word/_rels/document.xml.rels"} {
		if parts[name] == nil {
			return fmt.Errorf("the Word report is missing %s", name)
		}
	}
	body, err := parts["word/document.xml"].Open()
	if err != nil {
		return err
	}
	data, err := io.ReadAll(io.LimitReader(body, 256<<20))
	body.Close()
	if err != nil {
		return err
	}
	if !bytes.Contains(data, []byte("Server Inventory and Configuration Report")) {
		return errors.New("the Word report does not have the expected title")
	}
	raw, err := os.ReadFile(filepath.Join(packagePath, "00-Summary", "COLLECTION-COMPLETED.json"))
	if err != nil {
		return err
	}
	var marker struct {
		Status         string `json:"Status"`
		RunID          string `json:"RunId"`
		HtmlReportPath string `json:"HtmlReportPath"`
		DocxReportPath string `json:"DocxReportPath"`
	}
	if err := json.Unmarshal(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF}), &marker); err != nil {
		return fmt.Errorf("the completion marker could not be read: %w", err)
	}
	if marker.Status != "Completed" {
		return fmt.Errorf("the collector reported %q, not Completed", marker.Status)
	}
	if !strings.EqualFold(marker.RunID, runID) {
		return errors.New("the completion marker is from another run")
	}
	if rdBase(marker.HtmlReportPath) != "OPEN-FIRST - Server Inventory Report.html" || rdBase(marker.DocxReportPath) != "OPEN-FIRST - Server Inventory Report.docx" {
		return errors.New("the completion marker names other reports")
	}
	return nil
}

// rdBase is the file name of a Windows path, on any platform.
func rdBase(path string) string {
	path = strings.ReplaceAll(path, `\`, "/")
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

// rdRunner holds the list and runs checks and reads, at most AtOnce at a
// time. It never keeps a password: the account lives in rdAccount, set by
// the page and kept only in memory.
type rdRunner struct {
	mu       sync.Mutex
	path     string
	exec     rdExec
	rows     []*rdRow
	atOnce   int
	running  int
	user     string
	password string
	jobFor   func(name string) (rdReadJob, error)
	onDone   func(row rdRow)
	now      func() time.Time
	wake     chan struct{}
	serial   int
}

func newRDRunner(path string, exec rdExec) *rdRunner {
	r := &rdRunner{path: path, exec: exec, atOnce: rdDefaultAtOnce, now: time.Now, wake: make(chan struct{}, 1)}
	r.load()
	return r
}

func (r *rdRunner) load() {
	if r.path == "" {
		return
	}
	data, err := os.ReadFile(r.path)
	if err != nil || len(data) > 8<<20 {
		return
	}
	var file rdStoreFile
	if json.Unmarshal(data, &file) != nil || file.Schema != 1 {
		return
	}
	if file.AtOnce >= 1 && file.AtOnce <= rdMaxAtOnce {
		r.atOnce = file.AtOnce
	}
	for _, s := range file.Servers {
		name, err := rdCleanName(s.Name)
		if err != nil || r.findLocked(name) != nil || len(r.rows) >= rdMaxServers {
			continue
		}
		s.Name = name
		// A check or read left running by a stopped application did not finish.
		switch s.State {
		case rdChecking, rdQueued, rdReading:
			s.State = rdStopped
			s.Message = "The application closed before this finished."
		}
		r.rows = append(r.rows, &rdRow{rdServer: s})
	}
}

// Caller holds r.mu.
func (r *rdRunner) saveLocked() {
	r.serial++
	if r.path == "" {
		return
	}
	file := rdStoreFile{Schema: 1, AtOnce: r.atOnce}
	for _, row := range r.rows {
		s := row.rdServer
		s.Message = rdCut(s.Message)
		file.Servers = append(file.Servers, s)
	}
	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(r.path), 0700)
	temporary := r.path + ".tmp"
	if os.WriteFile(temporary, data, 0600) == nil {
		_ = os.Rename(temporary, r.path)
	}
}

func rdCut(text string) string {
	text = strings.TrimSpace(text)
	if len(text) > rdMessageLimit {
		return text[:rdMessageLimit] + "…"
	}
	return text
}

// Caller holds r.mu.
func (r *rdRunner) findLocked(name string) *rdRow {
	for _, row := range r.rows {
		if rdKey(row.Name) == rdKey(name) {
			return row
		}
	}
	return nil
}

// rdAddRequest is one server to add with where it was picked from.
type rdAddRequest struct {
	Name   string `json:"name"`
	Source string `json:"source"`
}

// Add keeps new names; a name already listed is left as it is. It returns
// how many were added and each name refused with why.
func (r *rdRunner) Add(list []rdAddRequest) (int, []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	added := 0
	var refused []string
	for _, item := range list {
		name, err := rdCleanName(item.Name)
		if err != nil {
			refused = append(refused, err.Error())
			continue
		}
		if r.findLocked(name) != nil {
			continue
		}
		if len(r.rows) >= rdMaxServers {
			refused = append(refused, fmt.Sprintf("%s: the list holds at most %d servers.", name, rdMaxServers))
			continue
		}
		source := item.Source
		switch source {
		case rdSourceVM, rdSourceHost, rdSourceDirectory:
		default:
			source = rdSourceTyped
		}
		r.rows = append(r.rows, &rdRow{rdServer: rdServer{Name: name, Source: source, AddedAt: r.now(), State: rdIdle}})
		added++
	}
	if added > 0 {
		r.saveLocked()
	}
	return added, refused
}

// Remove takes names off the list; a server being read is refused.
func (r *rdRunner) Remove(names []string) (int, []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	removed := 0
	var refused []string
	keep := r.rows[:0]
	want := map[string]bool{}
	for _, n := range names {
		want[rdKey(n)] = true
	}
	for _, row := range r.rows {
		if want[rdKey(row.Name)] {
			if row.State == rdReading || row.State == rdChecking {
				refused = append(refused, row.Name+" is being read; stop it first.")
				keep = append(keep, row)
				continue
			}
			removed++
			continue
		}
		keep = append(keep, row)
	}
	r.rows = keep
	if removed > 0 {
		r.saveLocked()
	}
	return removed, refused
}

// SetAccount keeps the account for the next checks and reads, in memory
// only. An empty user is this Windows account.
func (r *rdRunner) SetAccount(user, password string) {
	r.mu.Lock()
	r.user, r.password = strings.TrimSpace(user), password
	if r.user == "" {
		r.password = ""
	}
	r.mu.Unlock()
}

func (r *rdRunner) Account() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.user
}

// Credentials returns the account for one run; the caller wipes its copy.
func (r *rdRunner) Credentials() (string, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.user, r.password
}

func (r *rdRunner) SetAtOnce(n int) error {
	if n < 1 || n > rdMaxAtOnce {
		return fmt.Errorf("Choose 1 to %d servers at once.", rdMaxAtOnce)
	}
	r.mu.Lock()
	r.atOnce = n
	r.saveLocked()
	r.mu.Unlock()
	r.kick()
	return nil
}

func (r *rdRunner) kick() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

// Queue asks for a check or read of each name, skipping one already busy.
// mode is "check" or "read". It returns how many were queued and why each
// other one was left alone.
func (r *rdRunner) Queue(names []string, mode string) (int, []string) {
	r.mu.Lock()
	queued := 0
	var skipped []string
	for _, name := range names {
		row := r.findLocked(name)
		if row == nil {
			skipped = append(skipped, name+" is not in the list.")
			continue
		}
		if row.State == rdQueued || row.State == rdReading || row.State == rdChecking {
			skipped = append(skipped, row.Name+" is already being read or checked.")
			continue
		}
		row.State = rdQueued
		row.Step = mode
		row.Percent = 0
		row.Message = ""
		row.Current = ""
		queued++
	}
	if queued > 0 {
		r.saveLocked()
	}
	r.mu.Unlock()
	r.kick()
	return queued, skipped
}

// Stop cancels queued and running work for the names.
func (r *rdRunner) Stop(names []string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	stopped := 0
	for _, name := range names {
		row := r.findLocked(name)
		if row == nil {
			continue
		}
		switch row.State {
		case rdQueued:
			row.State = rdStopped
			row.Message = "Stopped before it started."
			stopped++
		case rdReading, rdChecking:
			if row.cancel != nil {
				row.cancel()
			}
			row.Message = "Stopping…"
			stopped++
		}
	}
	if stopped > 0 {
		r.saveLocked()
	}
	return stopped
}

// Busy says whether a check or read runs or waits.
func (r *rdRunner) Busy() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, row := range r.rows {
		switch row.State {
		case rdQueued, rdReading, rdChecking:
			return true
		}
	}
	return false
}

// rdView is the list the page reads; it never carries a password.
type rdView struct {
	Servers []rdRow `json:"servers"`
	AtOnce  int     `json:"atOnce"`
	Account string  `json:"account"`
	Serial  int     `json:"serial"`
}

func (r *rdRunner) View() rdView {
	r.mu.Lock()
	defer r.mu.Unlock()
	view := rdView{AtOnce: r.atOnce, Account: r.user, Serial: r.serial}
	for _, row := range r.rows {
		copyRow := *row
		copyRow.completed = nil
		copyRow.cancel = nil
		copyRow.Log = append([]string(nil), row.Log...)
		copyRow.Checks = append([]rdCheck(nil), row.Checks...)
		view.Servers = append(view.Servers, copyRow)
	}
	return view
}

// Run starts queued work until ctx ends.
func (r *rdRunner) Run(ctx context.Context) {
	for {
		r.startDue(ctx)
		select {
		case <-ctx.Done():
			return
		case <-r.wake:
		case <-time.After(5 * time.Second):
		}
	}
}

func (r *rdRunner) startDue(ctx context.Context) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, row := range r.rows {
		if r.running >= r.atOnce {
			return
		}
		if row.State != rdQueued {
			continue
		}
		mode := row.Step
		run, cancel := context.WithCancel(ctx)
		row.cancel = cancel
		row.StartedAt = r.now()
		row.EndedAt = time.Time{}
		row.Log = nil
		row.Warnings, row.Errors, row.Sections = 0, 0, 0
		row.completed = nil
		row.CopyDone, row.CopyTotal = 0, 0
		if mode == "check" {
			row.State = rdChecking
			row.Current = "Checking"
		} else {
			row.State = rdReading
			row.Current = "Connecting"
		}
		r.running++
		r.serial++
		go r.runOne(run, cancel, row.Name, mode)
	}
}

func (r *rdRunner) line(name string) func(string) {
	return func(text string) {
		r.mu.Lock()
		if row := r.findLocked(name); row != nil {
			rdApplyLine(row, text)
			r.serial++
		}
		r.mu.Unlock()
	}
}

func (r *rdRunner) runOne(ctx context.Context, cancel context.CancelFunc, name, mode string) {
	defer cancel()
	var finished rdRow
	defer func() {
		r.mu.Lock()
		r.running--
		r.saveLocked()
		r.mu.Unlock()
		r.kick()
		if r.onDone != nil && finished.Name != "" {
			r.onDone(finished)
		}
	}()
	if mode == "check" {
		reply, err := r.exec.Check(ctx, name, r.line(name))
		r.mu.Lock()
		row := r.findLocked(name)
		if row != nil {
			row.cancel = nil
			row.EndedAt = r.now()
			row.CheckedAt = row.EndedAt
			if ctx.Err() != nil {
				row.State, row.Message = rdStopped, "Stopped."
			} else {
				if err != nil && reply.Error == "" {
					reply.Error = err.Error()
				}
				facts := reply.rdFacts
				row.Facts = &facts
				row.Checks = rdChecksFor(name, facts, reply.Kind, reply.Error)
				if rdChecksPass(row.Checks) {
					row.State, row.Message = rdReady, "Ready to read."
				} else {
					row.State, row.Message = rdProblem, rdFirstFail(row.Checks)
				}
			}
			row.Percent = 0
			row.Current = ""
		}
		r.mu.Unlock()
		return
	}
	if r.jobFor == nil {
		r.fail(name, errors.New("reading is not set up"), "")
		return
	}
	job, err := r.jobFor(name)
	if err != nil {
		r.fail(name, err, "")
		return
	}
	reply, err := r.exec.Read(ctx, job, r.line(name))
	if ctx.Err() != nil {
		r.mu.Lock()
		if row := r.findLocked(name); row != nil {
			row.cancel, row.State, row.Message, row.EndedAt, row.Current = nil, rdStopped, "Stopped. Nothing was left on the server.", r.now(), ""
		}
		r.mu.Unlock()
		_ = os.Remove(filepath.Join(job.Destination, job.PackageName+".zip"))
		return
	}
	if err == nil && reply.Error != "" {
		err = errors.New(reply.Error)
	}
	if err != nil {
		r.fail(name, err, reply.Kind)
		return
	}
	r.line(name)("@@RD@@{\"event\":\"step\",\"step\":\"copy\"}")
	packagePath, err := rdFinishRead(job, reply)
	if err != nil {
		r.fail(name, fmt.Errorf("the package from %s did not pass its check: %v", name, err), "")
		return
	}
	r.mu.Lock()
	if row := r.findLocked(name); row != nil {
		row.cancel = nil
		row.State = rdDone
		row.Percent = 100
		row.Current = ""
		row.Package = packagePath
		row.Zip = reply.Zip
		row.ReadAt = r.now()
		row.EndedAt = row.ReadAt
		row.Message = "Read. The reports are in " + packagePath + "."
		finished = *row
	}
	r.mu.Unlock()
}

func (r *rdRunner) fail(name string, err error, kind string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	row := r.findLocked(name)
	if row == nil {
		return
	}
	row.cancel = nil
	row.State = rdFailed
	row.EndedAt = r.now()
	row.Current = ""
	row.Message = rdCut(err.Error())
	if kind == "access" || kind == "winrm" {
		row.Checks = rdChecksFor(name, rdFacts{}, kind, err.Error())
	}
}

func rdFirstFail(checks []rdCheck) string {
	for _, c := range checks {
		if c.State == "fail" {
			return c.Say
		}
	}
	return ""
}
