package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// rcFullReadTarget records, per round, why a full read was asked for.
type rcFullReadTarget struct {
	*mbFakeTarget
	mu    sync.Mutex
	why   map[string][]string
	roles map[string][]string
}

func (f *rcFullReadTarget) Round(ctx context.Context, plan *mbPlan, vm *mbVM, cutover bool, throttle *vmThrottle, progress func(string, vmCopyProgress), log func(string)) (*vmMoveResult, error) {
	f.mu.Lock()
	if f.why == nil {
		f.why = map[string][]string{}
	}
	f.why[vm.Name] = append(f.why[vm.Name], vmFullReadFrom(ctx))
	f.mu.Unlock()
	return f.mbFakeTarget.Round(ctx, plan, vm, cutover, throttle, progress, log)
}

func (f *rcFullReadTarget) RolesOf(plan *mbPlan, vm *mbVM) ([]string, string) {
	if roles, why := rcRolesFor(vmMachine{Name: vm.Name}, vm.Role); len(roles) > 0 || vm.Role != "" {
		return roles, why
	}
	return f.roles[vm.Name], "test"
}

func (f *rcFullReadTarget) last(name string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	list := f.why[name]
	if len(list) == 0 {
		return "<none>"
	}
	return list[len(list)-1]
}

func TestSQLServerCutoverReadsEveryBlock(t *testing.T) {
	target := &rcFullReadTarget{mbFakeTarget: &mbFakeTarget{}, roles: map[string][]string{"dental": {rcRoleSQL}}}
	runner := newMBRunner(filepath.Join(t.TempDir(), "plans.json"), target)
	now := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	runner.now = func() time.Time { return now }
	if err := runner.Load(); err != nil {
		t.Fatal(err)
	}
	plan, err := runner.Create("P", "vc", mbSettings{SyncMinutes: 60, Concurrency: 4}, mbVMs("dental", "app01"))
	if err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	runner.SetTestCheck(plan.ID, "vm-dental", &rcTestCheck{TestVM: "dental-TEST", State: rcPassed, Finished: now})
	if target.last("dental") != "" || target.last("app01") != "" {
		t.Fatalf("ordinary rounds must use change tracking: %q %q", target.last("dental"), target.last("app01"))
	}
	if err := runner.ScheduleCutover(plan.ID, []string{"vm-dental", "vm-app01"}, now); err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	if why := target.last("dental"); !strings.Contains(why, "SQL Server") {
		t.Fatalf("the SQL Server's final round must read every block, got %q", why)
	}
	if why := target.last("app01"); why != "" {
		t.Fatalf("an ordinary VM's final round keeps change tracking, got %q", why)
	}
}

// TestPlanCanTrustChangeTrackingForRoleVMs: the full read at a SQL Server
// or domain controller cutover is on by default and a plan can turn it off.
func TestPlanCanTrustChangeTrackingForRoleVMs(t *testing.T) {
	target := &rcFullReadTarget{mbFakeTarget: &mbFakeTarget{}, roles: map[string][]string{"dental": {rcRoleSQL}}}
	runner := newMBRunner(filepath.Join(t.TempDir(), "plans.json"), target)
	now := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	runner.now = func() time.Time { return now }
	if err := runner.Load(); err != nil {
		t.Fatal(err)
	}
	plan, err := runner.Create("P", "vc", mbSettings{SyncMinutes: 60, Concurrency: 4, TrustRoleCBT: true}, mbVMs("dental"))
	if err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	if err := runner.ScheduleCutover(plan.ID, []string{"vm-dental"}, now); err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	if why := target.last("dental"); why != "" {
		t.Fatalf("with the full read turned off the cutover keeps change tracking, got %q", why)
	}
}

func TestFailedRoundDistrustsChangeTrackingUntilAFullRound(t *testing.T) {
	target := &rcFullReadTarget{mbFakeTarget: &mbFakeTarget{}}
	runner := newMBRunner(filepath.Join(t.TempDir(), "plans.json"), target)
	now := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	runner.now = func() time.Time { return now }
	if err := runner.Load(); err != nil {
		t.Fatal(err)
	}
	plan, _ := runner.Create("P", "vc", mbSettings{SyncMinutes: 5, Concurrency: 1}, mbVMs("app01"))
	runner.Sweep()
	target.mbFakeTarget.fail = map[string]error{"app01": errors.New("the vSphere call timed out")}
	if _, err := runner.SyncRequest(plan.ID, []string{"vm-app01"}); err != nil {
		t.Fatal(err)
	}
	runner.Sweep()
	if runner.plans[0].VMs[0].CBTUntrusted == "" {
		t.Fatal("a round that failed part way must distrust change tracking")
	}
	target.mbFakeTarget.fail = nil
	now = now.Add(time.Hour)
	runner.Sweep()
	if why := target.last("app01"); why != rcUntrustedAfterFailure {
		t.Fatalf("the round after a failure must read every block, got %q", why)
	}
	if runner.plans[0].VMs[0].CBTUntrusted != "" {
		t.Fatal("a whole round must trust change tracking again")
	}
}

func TestRoleDetection(t *testing.T) {
	sql := vmMachine{Name: "BILLING01", Preflight: &vmPreflight{Facts: &vmPreflightFacts{SQL: &vmPreflightSQL{Instances: []vmPreflightInstance{{Name: "MSSQLSERVER"}}}}}}
	if roles, _ := rcRolesFor(sql, ""); strings.Join(roles, ",") != "sql" {
		t.Fatalf("a checked SQL Server: %v", roles)
	}
	if roles, _ := rcRolesFor(vmMachine{Name: "CORP-DC01", GuestOS: "Microsoft Windows Server 2019 (64-bit)"}, ""); strings.Join(roles, ",") != "dc" {
		t.Fatalf("a DC by name: %v", roles)
	}
	if roles, _ := rcRolesFor(vmMachine{Name: "CORP-DC01"}, "none"); len(roles) != 0 {
		t.Fatalf("set to none: %v", roles)
	}
	if roles, _ := rcRolesFor(vmMachine{Name: "WEB01"}, "sql,dc"); strings.Join(roles, ",") != "sql,dc" {
		t.Fatalf("set by hand: %v", roles)
	}
	if err := rcCheckRole("exchange"); err == nil {
		t.Fatal("an unknown role must be refused")
	}
}

func TestHostRestartDistrustsChangeTracking(t *testing.T) {
	copied := time.Date(2026, 12, 1, 22, 0, 0, 0, time.UTC)
	if why := vmHostRestartWhy("esx34", copied.Add(time.Hour), copied); !strings.Contains(why, "esx34") {
		t.Fatalf("a host that started after the last copy: %q", why)
	}
	if why := vmHostRestartWhy("esx34", copied.Add(-time.Hour), copied); why != "" {
		t.Fatalf("a host that started before: %q", why)
	}
}

func rcSQLFixture(mutate func(*rcSQLInstance)) rcFacts {
	running := &rcService{Name: "MSSQLSERVER", State: "Running", Start: "Auto"}
	agent := &rcService{Name: "SQLSERVERAGENT", State: "Running", Start: "Auto"}
	listening := true
	in := rcSQLInstance{Name: "MSSQLSERVER", Service: running, Agent: agent, TCPPort: "1433", Listening: &listening,
		ErrorLog:  []string{"2026-12-01 05:41:00.12 Server      Microsoft SQL Server 2019 (RTM-CU22)", "2026-12-01 05:41:02.00 spid9s      Recovery is complete."},
		Databases: []rcDatabase{{Name: "master", State: "ONLINE"}, {Name: "Dentrix", State: "ONLINE"}},
		Queries:   []rcDBResult{{DB: "master", OK: true}, {DB: "Dentrix", OK: true}},
		CheckDB:   []rcDBResult{{DB: "master", OK: true}, {DB: "msdb", OK: true}, {DB: "model", OK: true}}}
	if mutate != nil {
		mutate(&in)
	}
	return rcFacts{Computer: "DENTAL", Domain: "corp.example.com", Profiles: []rcProfile{{Name: "corp.example.com", Category: "DomainAuthenticated"}}, SQL: &rcSQLFacts{Instances: []rcSQLInstance{in}}}
}

func rcHasFail(checks []rcCheck, name string) bool {
	for _, c := range checks {
		if strings.Contains(c.Name, name) && c.State == "fail" {
			return true
		}
	}
	return false
}

func TestRoleChecksPassAHealthySQLServer(t *testing.T) {
	checks, settled := rcJudge([]string{rcRoleSQL}, rcSQLFixture(nil), nil)
	if state, _ := rcOutcome("DENTAL", checks); state != rcPassed || !settled {
		t.Fatalf("a healthy SQL Server: %s %v %+v", state, settled, checks)
	}
}

func TestRoleChecksCatchTheMasterDatabaseIncident(t *testing.T) {
	// MCHCDentalSQL-Replacement, 2026-12-01: SQL Server stopped after
	// error 3456 and 3313 while recovering master.
	facts := rcSQLFixture(func(in *rcSQLInstance) {
		in.Service = &rcService{Name: "MSSQLSERVER", State: "Stopped", Start: "Auto"}
		in.ErrorLog = append(in.ErrorLog,
			"2026-12-01 05:41:03.51 spid9s      Error: 3456, Severity: 21, State: 1.",
			"2026-12-01 05:41:03.51 spid9s      Could not redo log record (59:208:2), for transaction ID (0:0), on page (1:94), allocation unit 6488064, database 'master' (database ID 1).",
			"2026-12-01 05:41:03.53 spid9s      Error: 3313, Severity: 21, State: 2.",
			"2026-12-01 05:41:03.53 spid9s      During redoing of a logged operation in database 'master', an error occurred at log record ID (59:208:2).",
			"2026-12-01 05:41:03.60 spid9s      Cannot recover the master database. SQL Server is unable to run.")
		in.Databases, in.Queries, in.CheckDB = nil, nil, nil
	})
	checks, settled := rcJudge([]string{rcRoleSQL}, facts, nil)
	state, message := rcOutcome("DENTAL", checks)
	if state != rcFailed || !settled {
		t.Fatalf("expected a settled failure: %s %v", state, settled)
	}
	if !rcHasFail(checks, "SQL Server service") || !rcHasFail(checks, "error log") {
		t.Fatalf("service and error log must fail: %+v", checks)
	}
	if !strings.HasPrefix(message, "Needs attention: role checks failed") {
		t.Fatalf("message %q", message)
	}
	found := ""
	for _, c := range checks {
		if strings.Contains(c.Name, "error log") {
			found = c.Found
		}
	}
	if !strings.Contains(found, "3456") || !strings.Contains(found, "3313") || !strings.Contains(found, "master") {
		t.Fatalf("the error log check must name the errors and their text: %q", found)
	}
}

func TestRoleChecksFailADatabaseThatCannotOpen(t *testing.T) {
	facts := rcSQLFixture(func(in *rcSQLInstance) {
		in.Databases = append(in.Databases, rcDatabase{Name: "Imaging", State: "RECOVERY_PENDING"})
	})
	checks, _ := rcJudge([]string{rcRoleSQL}, facts, nil)
	if !rcHasFail(checks, "databases") {
		t.Fatalf("RECOVERY_PENDING must fail: %+v", checks)
	}
	facts = rcSQLFixture(func(in *rcSQLInstance) { in.CheckDB = []rcDBResult{{DB: "master", OK: false, Error: "Msg 8939"}} })
	checks, _ = rcJudge([]string{rcRoleSQL}, facts, nil)
	if !rcHasFail(checks, "CHECKDB") {
		t.Fatalf("CHECKDB errors must fail: %+v", checks)
	}
	facts = rcSQLFixture(func(in *rcSQLInstance) { in.CheckDB = nil })
	if _, settled := rcJudge([]string{rcRoleSQL}, facts, nil); settled {
		t.Fatal("CHECKDB still to run must keep the checks going")
	}
}

func TestRoleChecksTreatARefusedSQLLoginAsAReview(t *testing.T) {
	facts := rcSQLFixture(func(in *rcSQLInstance) {
		in.ConnectError = "Login failed for user 'DENTAL\\Administrator'."
		in.Databases, in.Queries, in.CheckDB = nil, nil, nil
	})
	checks, settled := rcJudge([]string{rcRoleSQL}, facts, nil)
	if state, _ := rcOutcome("DENTAL", checks); state != rcWarning || !settled {
		t.Fatalf("a refused login is a review, not a failure: %s %v %+v", state, settled, checks)
	}
}

func rcDCFixture(mutate func(*rcDCFacts)) rcFacts {
	state := 4
	dc := &rcDCFacts{IsDC: true, DomainName: "corp.example.com", SysvolRepl: "DFSR", DFSRState: &state, Shares: []string{"ADMIN$", "NETLOGON", "SYSVOL"},
		Services:     []rcService{{Name: "NTDS", State: "Running"}, {Name: "DNS", State: "Running"}, {Name: "Netlogon", State: "Running"}, {Name: "Kdc", State: "Running"}, {Name: "DFSR", State: "Running"}},
		DcdiagPassed: []string{"Connectivity", "Advertising", "Replications"}, ReplLinks: 5, NltestOK: true, DNSOK: true,
		TimeSource: "dc02.corp.example.com", HighestUSN: "512000"}
	if mutate != nil {
		mutate(dc)
	}
	return rcFacts{Computer: "DC01", Domain: "corp.example.com", DomainRole: 5, Profiles: []rcProfile{{Name: "corp.example.com", Category: "DomainAuthenticated"}}, DC: dc}
}

func TestRoleChecksOfADomainController(t *testing.T) {
	checks, settled := rcJudge([]string{rcRoleDC}, rcDCFixture(nil), nil)
	if state, _ := rcOutcome("DC01", checks); state != rcPassed || !settled {
		t.Fatalf("a healthy DC: %s %v %+v", state, settled, checks)
	}
	cases := map[string]func(*rcDCFacts){
		"dcdiag":                  func(d *rcDCFacts) { d.DcdiagFailed = []string{"Advertising"} },
		"Replication":             func(d *rcDCFacts) { d.ReplFailing = []string{"DC=corp from DC02: 3 failure(s)"} },
		"SYSVOL replication":      func(d *rcDCFacts) { s := 2; d.DFSRState = &s },
		"Time source":             func(d *rcDCFacts) { d.TimeSource = "VM IC Time Synchronization Provider" },
		"USN rollback":            func(d *rcDCFacts) { d.RollbackEvents = []rcEvent{{ID: 2095}} },
		"Directory services":      func(d *rcDCFacts) { d.Services[0].State = "Stopped" },
		"SYSVOL and NETLOGON":     func(d *rcDCFacts) { d.Shares = []string{"ADMIN$"} },
		"Locate a domain control": func(d *rcDCFacts) { d.NltestOK = false },
	}
	for name, mutate := range cases {
		checks, _ := rcJudge([]string{rcRoleDC}, rcDCFixture(mutate), nil)
		if !rcHasFail(checks, name) {
			t.Errorf("%s must fail: %+v", name, checks)
		}
	}
	before := &vmPreflightFacts{DC: &vmPreflightDC{HighestUSN: "600000"}}
	checks, _ = rcJudge([]string{rcRoleDC}, rcDCFixture(nil), before)
	if !rcHasFail(checks, "Highest committed USN") {
		t.Fatal("a directory older than the source's must fail")
	}
}

func TestSQLErrorLogKeepsOnlySevereErrors(t *testing.T) {
	lines := []string{
		"spid5s Error: 18456, Severity: 14, State: 8.",
		"spid5s Login failed for user 'sa'.",
		"spid9s Error: 824, Severity: 24, State: 2.",
		"spid9s SQL Server detected a logical consistency-based I/O error.",
	}
	got := rcSQLLogErrors(lines)
	if len(got) != 1 || !strings.Contains(got[0], "824") || !strings.Contains(got[0], "consistency") {
		t.Fatalf("got %v", got)
	}
}

func TestRoleCheckBoardFailsChecksAStopLeftRunning(t *testing.T) {
	path := filepath.Join(t.TempDir(), "role-checks.json")
	var board rcBoard
	if err := board.Open(path); err != nil {
		t.Fatal(err)
	}
	board.Set(rcStatus{VM: "DENTAL", Roles: []string{rcRoleSQL}, State: rcRunning, Raw: json.RawMessage(`{"a":1}`)})
	if !board.Busy("dental") || rcGatesDone(board.Get("DENTAL")) {
		t.Fatal("running checks are busy and not done")
	}
	if len(board.List()[0].Raw) != 0 {
		t.Fatal("the list must not carry the raw facts")
	}
	var again rcBoard
	if err := again.Open(path); err != nil {
		t.Fatal(err)
	}
	if got := again.Get("DENTAL"); got == nil || got.State != rcUnreached {
		t.Fatalf("checks running when the application stopped load as could not finish: %+v", got)
	}
	again.Set(rcStatus{VM: "DENTAL", State: rcWarning})
	if !rcGatesDone(again.Get("DENTAL")) {
		t.Fatal("passed with items to look at counts as done")
	}
}

func TestSetRoleOnAPlanVM(t *testing.T) {
	runner, _ := mbTestRunner(t, &mbFakeTarget{})
	plan, _ := runner.Create("P", "vc", mbSettings{}, mbVMs("app01"))
	if err := runner.SetRole(plan.ID, []string{"vm-app01"}, "sql"); err != nil {
		t.Fatal(err)
	}
	if roles := runner.rolesOf(runner.plans[0], runner.plans[0].VMs[0]); strings.Join(roles, ",") != "sql" {
		t.Fatalf("roles %v", roles)
	}
	if err := runner.SetRole(plan.ID, []string{"vm-app01"}, "web"); err == nil {
		t.Fatal("an unknown role must be refused")
	}
}

func TestRoleCheckProgressSaysWhatIsStillStartingAndWhenItGivesUp(t *testing.T) {
	checks := []rcCheck{
		{Name: "MSSQLSERVER: service", State: "pass", Found: "Running"},
		{Name: "MSSQLSERVER: databases", State: "fail", Found: "Still recovering: Dental (RECOVERING)"},
		{Name: "MSSQLSERVER: SQL Server Agent", State: "fail", Found: "StartPending"},
	}
	waiting := rcStillStarting(checks)
	if len(waiting) != 2 || waiting[0] != "MSSQLSERVER: databases: Still recovering: Dental (RECOVERING)" {
		t.Fatalf("waiting = %q", waiting)
	}
	next := time.Date(2026, 12, 2, 14, 1, 0, 0, time.UTC)
	text := rcWaitMessage("SQL01", 2, waiting, next, next.Add(17*time.Minute))
	for _, want := range []string{"Still starting on SQL01", "Dental (RECOVERING)", "Try 2 of up to 21", "the next try is at", "report it as failed", "Roll back"} {
		if !strings.Contains(text, want) {
			t.Fatalf("%q lacks %q", text, want)
		}
	}
	if rcMaxTries != 21 {
		t.Fatalf("rcMaxTries = %d", rcMaxTries)
	}
	if got := rcTimedOut("Needs attention: role checks failed on SQL01 (x).", 21); !strings.Contains(got, "still not up after 21 tries over 20 minutes") {
		t.Fatal(got)
	}
}

func TestRoleChecksMarkedByHandCountAsDoneAndKeepTheChecks(t *testing.T) {
	before := &rcStatus{VM: "SQL01", Roles: []string{rcRoleSQL}, State: rcAccount, Checks: []rcCheck{{Name: "Reach Windows", State: "fail"}}, RefusedUser: `.\Administrator`}
	now := time.Date(2026, 12, 2, 11, 10, 0, 0, time.UTC)
	got := rcMarkedByHand(before, "SQL01", `CORP\admin`, now)
	if !rcGatesDone(&got) || !got.ByHand || len(got.Checks) != 1 || !strings.Contains(got.Message, `by CORP\admin`) {
		t.Fatalf("%+v", got)
	}
	if before.State != rcAccount {
		t.Fatal("the earlier status changed")
	}
}

func TestRoleChecksThatNeverReachWindowsAreUnreachedNotFailed(t *testing.T) {
	reach := []rcCheck{{Name: rcReachCheck, State: "fail", Found: "The virtual machine could not be found\nmore"}}
	if !rcOnlyUnreached(reach) {
		t.Fatal("a run that only failed to reach Windows is unreached")
	}
	if rcOnlyUnreached(append(reach, rcCheck{Name: "MSSQLSERVER: service", State: "fail"})) || rcOnlyUnreached(nil) {
		t.Fatal("a real failure, or no checks, is not unreached")
	}
	msg := rcUnreachedMessage("SQL01", []string{rcRoleSQL}, reach[0].Found)
	if !strings.HasPrefix(msg, "Couldn't run the role checks on SQL01") || strings.Contains(msg, "more") || strings.Contains(msg, "Roll back") {
		t.Fatal(msg)
	}
	// A 3.5.0 board saved such a run as failed; it opens as unreached, while
	// a real failure and a check marked by hand stay as they were.
	path := filepath.Join(t.TempDir(), "role-checks.json")
	saved := []rcStatus{
		{VM: "DENTAL", Roles: []string{rcRoleSQL}, State: rcFailed, Checks: reach},
		{VM: "SQL02", Roles: []string{rcRoleSQL}, State: rcFailed, Checks: []rcCheck{{Name: "MSSQLSERVER: databases", State: "fail"}}},
		{VM: "SQL03", Roles: []string{rcRoleSQL}, State: rcRunning},
	}
	data, _ := json.Marshal(saved)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	var b rcBoard
	if err := b.Open(path); err != nil {
		t.Fatal(err)
	}
	if got := b.Get("DENTAL"); got.State != rcUnreached || !strings.Contains(got.Message, "could not be found") {
		t.Fatalf("%+v", got)
	}
	if got := b.Get("SQL02"); got.State != rcFailed {
		t.Fatalf("%+v", got)
	}
	if got := b.Get("SQL03"); got.State != rcUnreached || rcGatesDone(got) {
		t.Fatalf("an interrupted run is unreached and still holds the rename: %+v", got)
	}
}
