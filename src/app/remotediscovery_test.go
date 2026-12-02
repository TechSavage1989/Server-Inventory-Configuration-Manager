package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestRemoteDiscoveryNamesAreOneServerEach(t *testing.T) {
	for _, good := range []string{"APP01", "app01.example.com", "192.0.2.10", `\\APP01`, "app01.example.com."} {
		if _, err := rdCleanName(good); err != nil {
			t.Errorf("%q refused: %v", good, err)
		}
	}
	for _, bad := range []string{"", "a b", "192.0.2.0/24", "app01,app02", "-app", `C:\x`, "a..b", "http://x", "app;rm"} {
		if _, err := rdCleanName(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	at := time.Date(2026, 12, 2, 9, 5, 7, 0, time.UTC)
	if got := rdPackageName("app01.example.com", at, "0123456789abcdef0123456789abcdef"); got != "APP01_ServerInventory_20261202_090507_01234567" {
		t.Fatalf("package name %q", got)
	}
	if got := rdPackageName("192.0.2.10", at, "0123456789abcdef0123456789abcdef"); got != "192.0.2.10_ServerInventory_20261202_090507_01234567" {
		t.Fatalf("an address must stay whole: %q", got)
	}
}

func TestRemoteDiscoveryChecksSayWhatToDo(t *testing.T) {
	checks := rdChecksFor("APP01", rdFacts{}, "winrm", "WinRM cannot complete the operation")
	if len(checks) != 1 || checks[0].State != "fail" || checks[0].Command != "Enable-PSRemoting -Force" {
		t.Fatalf("remoting check: %+v", checks)
	}
	if c := rdChecksFor("192.0.2.10", rdFacts{}, "winrm", "x"); !strings.Contains(c[0].Do, "DNS name") {
		t.Fatalf("an address should explain trust: %+v", c)
	}
	if c := rdChecksFor("APP01", rdFacts{}, "access", "Access is denied"); c[0].Fix != "account" {
		t.Fatalf("access check: %+v", c)
	}
	ok := rdChecksFor("APP01", rdFacts{Connected: true, Computer: "APP01", Admin: true, Is64: true, PSVersion: "5.1.17763.1", FreeBytes: 50 << 30}, "", "")
	if !rdChecksPass(ok) {
		t.Fatalf("a good server should pass: %+v", ok)
	}
	low := rdChecksFor("APP01", rdFacts{Connected: true, Admin: false, Is64: true, PSVersion: "2.0", FreeBytes: 1 << 20}, "", "")
	if rdChecksPass(low) {
		t.Fatalf("a non-administrator must fail: %+v", low)
	}
	if rdFirstFail(low) == "" {
		t.Fatal("first failure should be said")
	}
}

func TestRemoteDiscoveryProgressFollowsTheCollectorLog(t *testing.T) {
	row := &rdRow{}
	rdApplyLine(row, `@@RD@@{"event":"step","step":"collect"}`)
	rdApplyLine(row, "2026-12-02 09:00:00 [INFO] Starting: Hardware")
	rdApplyLine(row, "2026-12-02 09:00:01 [INFO] Completed: Hardware")
	rdApplyLine(row, "2026-12-02 09:00:02 [WARN] Failed: DNS. Not installed")
	rdApplyLine(row, "2026-12-02 09:00:02 [INFO] Completed: Hardware")
	if row.Sections != 2 || row.Warnings != 1 || row.Current != "Hardware" || row.Percent < 8 {
		t.Fatalf("row %+v", row)
	}
	rdApplyLine(row, `@@RD@@{"event":"copy","done":50,"total":100}`)
	if row.Percent < 95 || row.CopyDone != 50 {
		t.Fatalf("copy progress %+v", row)
	}
}

// rdFakePackage writes the ZIP a collector would make and returns the reply.
func rdFakePackage(t *testing.T, job rdReadJob, title string, runID string) rdReadReply {
	t.Helper()
	var docx bytes.Buffer
	dw := zip.NewWriter(&docx)
	for name, body := range map[string]string{"[Content_Types].xml": "x", "word/document.xml": "<w>" + title + "</w>", "word/styles.xml": "x", "word/_rels/document.xml.rels": "x"} {
		f, _ := dw.Create(name)
		f.Write([]byte(body))
	}
	dw.Close()
	zipPath := filepath.Join(job.Destination, job.PackageName+".zip")
	out, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(out)
	files := map[string][]byte{
		"00-Summary/READ-FIRST-Server-Summary.txt":  []byte("x"),
		"00-Summary/Collector-Results.csv":          []byte("x"),
		"Logs/Collection.log":                       []byte("x"),
		"SHA256-Manifest.csv":                       []byte("x"),
		"OPEN-FIRST - Server Inventory Report.docx": docx.Bytes(),
		"OPEN-FIRST - Server Inventory Report.html": []byte("<html>"),
		"OPEN-FIRST - Server Inventory Summary.txt": []byte("x"),
	}
	for name, body := range files {
		f, _ := zw.Create(name)
		f.Write(body)
	}
	zw.Close()
	out.Close()
	data, _ := os.ReadFile(zipPath)
	sum := sha256.Sum256(data)
	marker := `{"Status":"Completed","RunId":"` + runID + `","HtmlReportPath":"C:\\ProgramData\\x\\OPEN-FIRST - Server Inventory Report.html","DocxReportPath":"C:\\ProgramData\\x\\OPEN-FIRST - Server Inventory Report.docx"}`
	return rdReadReply{Zip: zipPath, Marker: marker, Hash: strings.ToUpper(hex.EncodeToString(sum[:])) + " *" + job.PackageName + ".zip", Size: int64(len(data)), Computer: "APP01"}
}

type rdFakeExec struct {
	t     *testing.T
	title string
	fail  error
	block chan struct{}
}

func (f *rdFakeExec) Check(ctx context.Context, name string, line func(string)) (rdCheckReply, error) {
	if name == "DOWN01" {
		return rdCheckReply{Error: "WinRM cannot complete the operation", Kind: "winrm"}, nil
	}
	return rdCheckReply{rdFacts: rdFacts{Connected: true, Computer: strings.ToUpper(name), Admin: true, Is64: true, PSVersion: "5.1", FreeBytes: 10 << 30}}, nil
}

func (f *rdFakeExec) Read(ctx context.Context, job rdReadJob, line func(string)) (rdReadReply, error) {
	if f.block != nil {
		select {
		case <-f.block:
		case <-ctx.Done():
			return rdReadReply{}, ctx.Err()
		}
	}
	if f.fail != nil {
		return rdReadReply{Error: f.fail.Error(), Kind: "access"}, nil
	}
	line(`@@RD@@{"event":"step","step":"collect"}`)
	line("2026-12-02 09:00:00 [INFO] Starting: Hardware")
	line("2026-12-02 09:00:01 [INFO] Completed: Hardware")
	return rdFakePackage(f.t, job, f.title, job.RunID), nil
}

func rdWait(t *testing.T, r *rdRunner, name string, states ...string) rdRow {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		for _, row := range r.View().Servers {
			if rdKey(row.Name) == rdKey(name) {
				for _, s := range states {
					if row.State == s {
						return row
					}
				}
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("%s never reached %v: %+v", name, states, r.View().Servers)
	return rdRow{}
}

func TestRemoteDiscoveryChecksReadsAndKeepsTheList(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "out")
	os.MkdirAll(out, 0755)
	store := filepath.Join(dir, "remote-discovery.json")
	exec := &rdFakeExec{t: t, title: "Server Inventory and Configuration Report"}
	r := newRDRunner(store, exec)
	r.jobFor = func(name string) (rdReadJob, error) {
		run := "0123456789abcdef0123456789abcdef"
		return rdReadJob{Name: name, PackageName: rdPackageName(name, time.Now(), run), RunID: run, Destination: out}, nil
	}
	var doneMu sync.Mutex
	var done []string
	r.onDone = func(row rdRow) { doneMu.Lock(); done = append(done, row.Name); doneMu.Unlock() }
	added, refused := r.Add([]rdAddRequest{{Name: "app01", Source: "vm"}, {Name: "APP01"}, {Name: "DOWN01"}, {Name: "bad name"}})
	if added != 2 || len(refused) != 1 {
		t.Fatalf("added %d refused %v", added, refused)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go r.Run(ctx)
	r.Queue([]string{"app01", "DOWN01"}, "check")
	if row := rdWait(t, r, "DOWN01", rdProblem); !strings.Contains(row.Message, "could not reach") {
		t.Fatalf("down row %+v", row)
	}
	rdWait(t, r, "app01", rdReady)
	r.SetAccount("EXAMPLE\\admin", "secret-password")
	r.Queue([]string{"APP01"}, "read")
	row := rdWait(t, r, "app01", rdDone, rdFailed)
	if row.State != rdDone || row.Percent != 100 || row.Sections != 1 {
		t.Fatalf("read row %+v", row)
	}
	if _, err := os.Stat(filepath.Join(row.Package, "00-Summary", "COLLECTION-COMPLETED.json")); err != nil {
		t.Fatalf("marker not put back: %v", err)
	}
	if _, err := os.Stat(row.Zip + ".sha256.txt"); err != nil {
		t.Fatalf("checksum file: %v", err)
	}
	time.Sleep(50 * time.Millisecond)
	doneMu.Lock()
	defer doneMu.Unlock()
	if len(done) != 1 {
		t.Fatalf("onDone %v", done)
	}
	data, _ := os.ReadFile(store)
	if bytes.Contains(data, []byte("secret-password")) || bytes.Contains(data, []byte("EXAMPLE")) {
		t.Fatal("the account reached the saved list")
	}
	if !bytes.Contains(data, []byte(`"source": "vm"`)) {
		t.Fatalf("source not kept: %s", data)
	}
	// After a restart the list and the last result come back.
	again := newRDRunner(store, exec)
	view := again.View()
	if len(view.Servers) != 2 || view.Servers[0].State != rdDone || view.Account != "" {
		t.Fatalf("reloaded %+v", view)
	}
	if n, refused := again.Remove([]string{"DOWN01"}); n != 1 || len(refused) != 0 {
		t.Fatalf("remove %d %v", n, refused)
	}
}

func TestRemoteDiscoveryRefusesABadPackage(t *testing.T) {
	dir := t.TempDir()
	run := "0123456789abcdef0123456789abcdef"
	job := rdReadJob{Name: "APP01", PackageName: rdPackageName("APP01", time.Now(), run), RunID: run, Destination: dir}
	reply := rdFakePackage(t, job, "Something else", run)
	if _, err := rdFinishRead(job, reply); err == nil || !strings.Contains(err.Error(), "title") {
		t.Fatalf("wrong title accepted: %v", err)
	}
	dir2 := t.TempDir()
	job.Destination = dir2
	reply = rdFakePackage(t, job, "Server Inventory and Configuration Report", run)
	reply.Hash = strings.Repeat("0", 64) + " *x.zip"
	if _, err := rdFinishRead(job, reply); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("wrong checksum accepted: %v", err)
	}
	dir3 := t.TempDir()
	job.Destination = dir3
	reply = rdFakePackage(t, job, "Server Inventory and Configuration Report", "ffffffffffffffffffffffffffffffff")
	if _, err := rdFinishRead(job, reply); err == nil || !strings.Contains(err.Error(), "another run") {
		t.Fatalf("other run accepted: %v", err)
	}
}

func TestRemoteDiscoveryNeverUnpacksOutsideItsFolder(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"../evil.txt", "/abs.txt", "C:/x.txt", `..\evil.txt`, "a/../../evil.txt"} {
		zipPath := filepath.Join(dir, "x.zip")
		out, _ := os.Create(zipPath)
		zw := zip.NewWriter(out)
		f, _ := zw.Create(name)
		f.Write([]byte("x"))
		zw.Close()
		out.Close()
		dest := filepath.Join(dir, "pkg")
		if err := rdExtractZip(zipPath, dest); err == nil {
			t.Errorf("%q unpacked", name)
		}
		os.RemoveAll(dest)
		os.Remove(zipPath)
	}
}

func TestRemoteDiscoveryStopsAndFails(t *testing.T) {
	dir := t.TempDir()
	exec := &rdFakeExec{t: t, block: make(chan struct{})}
	r := newRDRunner("", exec)
	r.jobFor = func(name string) (rdReadJob, error) {
		run := "0123456789abcdef0123456789abcdef"
		return rdReadJob{Name: name, PackageName: rdPackageName(name, time.Now(), run), RunID: run, Destination: dir}, nil
	}
	r.Add([]rdAddRequest{{Name: "APP01"}, {Name: "APP02"}, {Name: "APP03"}})
	r.SetAtOnce(1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go r.Run(ctx)
	r.Queue([]string{"APP01", "APP02", "APP03"}, "read")
	rdWait(t, r, "APP01", rdReading)
	if row := rdWait(t, r, "APP02", rdQueued); row.State != rdQueued {
		t.Fatal("only one at once")
	}
	if n, refused := r.Remove([]string{"APP01"}); n != 0 || len(refused) != 1 {
		t.Fatal("a server being read must not be removed")
	}
	r.Stop([]string{"APP01", "APP02"})
	rdWait(t, r, "APP01", rdStopped)
	rdWait(t, r, "APP02", rdStopped)
	exec.fail = errors.New("Access is denied")
	close(exec.block)
	row := rdWait(t, r, "APP03", rdFailed)
	if len(row.Checks) == 0 || row.Checks[0].Fix != "account" {
		t.Fatalf("failed row should say to use another account: %+v", row)
	}
}

// The remote read uses only PowerShell remoting and leaves nothing behind:
// no service, task, WMI process, CredSSP, encoded command, TrustedHosts
// change or administrative share (AGENTS rule 172).
func TestRemoteDiscoveryUsesOnlyPowerShellRemoting(t *testing.T) {
	data, err := os.ReadFile(rdRunnerName)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ToLower(string(data))
	for _, forbidden := range []string{"credssp", "-encodedcommand", "win32_process", "register-scheduledtask", "new-service", "sc.exe", "trustedhosts -value", "wsman:\\localhost\\client", "set-item wsman", "enable-psremoting -", "start-process", "invoke-wmimethod", "invoke-expression", "bypass", "admin$", "c$\\", "copy-item -tosession", "psexec", "vssadmin", "wmic"} {
		if strings.Contains(text, forbidden) {
			t.Errorf("%s uses %s", rdRunnerName, forbidden)
		}
	}
	for _, want := range []string{"new-pssession", "invoke-command -session", "remove-pssession"} {
		if !strings.Contains(text, want) {
			t.Errorf("%s lacks %s", rdRunnerName, want)
		}
	}
}
