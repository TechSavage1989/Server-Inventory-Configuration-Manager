package main

// Role-aware cutover for SQL Server and domain controllers (AGENTS rule 145,
// 2026-12-02, owner: MCHCDentalSQL-Replacement was cut over with blocks that
// changed block tracking had missed, and SQL Server could not recover master
// on the new VM while the row said Fixed up).
//
// Three parts live here and are tested on any platform:
//   - which role a VM has (rcRolesFor): the SQL Server and DC check when one
//     ran, else the name; the operator can set it per plan VM;
//   - when a round must read every block instead of trusting change
//     tracking (vmWithFullRead): the cutover round of a SQL Server or domain
//     controller, and any round after one that failed;
//   - the read-only role checks run inside the new VM after its first start
//     (Migrate-VmGuest.ps1 -Mode RoleCheck) and how their facts are judged
//     (rcJudge), kept per VM on rcBoard. A cut-over VM is Done only when they
//     pass; otherwise it needs attention with Roll back beside it.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	rcRoleSQL  = "sql"
	rcRoleDC   = "dc"
	rcRoleNone = "none"
)

// rcCheckRole refuses a role setting this application does not know. ""
// detects the role by itself.
func rcCheckRole(role string) error {
	switch role {
	case "", rcRoleSQL, rcRoleDC, rcRoleNone, rcRoleSQL + "," + rcRoleDC:
		return nil
	}
	return fmt.Errorf("choose SQL Server, domain controller, both, none, or detect it")
}

// rcRolesFor says which roles a VM holds and how that was found. setting is
// the plan VM's own choice ("" detects it): what Windows said when its roles
// or the SQL Server and DC check read it, else its name (Windows only). A
// name alone is only a guess: the page shows no badge for it, but the
// cutover still treats the VM with care.
func rcRolesFor(vm vmMachine, setting string) ([]string, string) {
	switch setting {
	case rcRoleNone:
		return nil, "Set by you: no SQL Server or domain controller checks."
	case rcRoleSQL, rcRoleDC, rcRoleSQL + "," + rcRoleDC:
		return strings.Split(setting, ","), "Set by you."
	}
	// What Windows itself says wins over the name (vmroles.go): a read of
	// the server roles, else the SQL Server and DC check.
	if vmRolesKnown(vm) {
		hits := vmFoundRoles(vm)
		roles := []string{}
		if vmRoleHas(hits, vmRoleSQL) {
			roles = append(roles, rcRoleSQL)
		}
		if vmRoleHas(hits, vmRoleDC) {
			roles = append(roles, rcRoleDC)
		}
		if len(roles) > 0 {
			return roles, vmRoleFoundText(vm)
		}
		return nil, ""
	}
	if vm.Preflight != nil && vm.Preflight.Facts != nil {
		roles := []string{}
		if vm.Preflight.sqlServer() {
			roles = append(roles, rcRoleSQL)
		}
		if vm.Preflight.domainController() {
			roles = append(roles, rcRoleDC)
		}
		if len(roles) > 0 {
			return roles, "Found by the SQL Server and DC check."
		}
	}
	if found := preflightLikelyRole(vm); len(found) > 0 {
		return found, "Named like " + rcRoleNames(found) + "; run SQL and DC checks in Discovery to be sure, or set the role here."
	}
	return nil, ""
}

// rcRoleNames names roles in plain words.
func rcRoleNames(roles []string) string {
	names := []string{}
	for _, role := range roles {
		switch role {
		case rcRoleSQL:
			names = append(names, "a SQL Server")
		case rcRoleDC:
			names = append(names, "a domain controller")
		}
	}
	return strings.Join(names, " and ")
}

// rcHas is true when roles holds role.
func rcHas(roles []string, role string) bool {
	for _, r := range roles {
		if r == role {
			return true
		}
	}
	return false
}

// rcFullReadWhy is why the cutover round of a VM with these roles reads
// every block: a database or directory that misses one write cannot
// recover, and nothing proves changed block tracking caught every write.
func rcFullReadWhy(roles []string) string {
	if len(roles) == 0 {
		return ""
	}
	return "this VM is " + rcRoleNames(roles) + ", so the final copy reads every block instead of trusting changed block tracking: one missed write leaves a database or the directory unable to start"
}

// rcUntrustedAfterFailure is why a round after a failed one reads in full.
const rcUntrustedAfterFailure = "the last copy round failed, so changed block tracking is not trusted until a round has read every block again"

// rcUntrustedAfterCleanup is why a round after one that left the VM on a
// snapshot chain (or its snapshot in place) reads in full.
const rcUntrustedAfterCleanup = "the last copy round left the VM with a snapshot chain, so changed block tracking is not trusted until a round has read every block again"

type vmFullReadKey struct{}

// vmWithFullRead makes every disk of the round read in full (every chunk
// read and compared, only differing chunks written), with why for the log
// and the round's result. "" leaves the round as it is.
func vmWithFullRead(ctx context.Context, why string) context.Context {
	if why == "" {
		return ctx
	}
	return context.WithValue(ctx, vmFullReadKey{}, why)
}

func vmFullReadFrom(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	why, _ := ctx.Value(vmFullReadKey{}).(string)
	return why
}

// vmHostRestartWhy is why a disk whose copy record predates the source
// host's last start is read in full: a host that restarted (or crashed)
// after the last copy may have lost tracking of writes made before it.
func vmHostRestartWhy(host string, boot, lastCopy time.Time) string {
	if boot.IsZero() || lastCopy.IsZero() || !boot.After(lastCopy) {
		return ""
	}
	name := host
	if name == "" {
		name = "The source host"
	} else {
		name = "The source host " + name
	}
	return name + " started at " + uiWhen(boot) + ", after this disk's last copy, so changed block tracking may have missed writes and the disk is read in full once"
}

// --- Role checks on the new VM ---------------------------------------

const (
	rcWaiting = "waiting"
	rcRunning = "running"
	rcPassed  = "passed"
	rcWarning = "warning"
	rcFailed  = "failed"
	// rcAccount waits for a guest administrator account (PowerShell Direct
	// needs one).
	rcAccount = "account"
	rcSkipped = "skipped"
	// rcUnreached is a check that could not run: Windows in the VM never
	// answered (the VM is off, still starting, on a host this computer
	// cannot reach). It says nothing is wrong with the roles, so it is
	// never shown as a failure or with Roll back first; it still holds the
	// old VM's rename until the checks pass or are marked by hand.
	rcUnreached = "unreached"
)

// rcReachCheck is the name of the one check a run that never reached
// Windows records.
const rcReachCheck = "Reach Windows"

// rcOnlyUnreached is true when the checks did not get past reaching
// Windows: every check that did not pass is Reach Windows.
func rcOnlyUnreached(checks []rcCheck) bool {
	seen := false
	for _, c := range checks {
		if c.State == "pass" {
			continue
		}
		if c.Name != rcReachCheck {
			return false
		}
		seen = true
	}
	return seen
}

// rcUnreachedMessage says the checks could not run, why, and what to do.
func rcUnreachedMessage(name string, roles []string, why string) string {
	why = strings.TrimSpace(why)
	if i := strings.IndexAny(why, "\r\n"); i >= 0 {
		why = why[:i]
	}
	if len(why) > 240 {
		why = strings.TrimSpace(why[:240]) + "…"
	}
	why = strings.TrimSuffix(why, ".")
	if why != "" {
		why = " (" + why + ")"
	}
	return "Couldn't run the role checks on " + name + ": Windows in the VM did not answer" + why + ". This is not a failed check; nothing is known to be wrong. Use Check again once the VM is running, or Mark as checked by hand."
}

// rcSettleFor is how long after Windows first answers the checks keep
// trying while SQL Server or the directory is still starting.
const rcSettleFor = 20 * time.Minute

// rcRetryEvery is the wait between tries while something is still starting.
const rcRetryEvery = time.Minute

// rcMaxTries is the most tries the checks make while something is still
// starting (one at once, then one a minute until rcSettleFor ends), not
// counting the CHECKDB pass.
const rcMaxTries = int(rcSettleFor/rcRetryEvery) + 1

// What a running role check is doing now (rcStatus.Step), so the page can
// show it with how long it has run and the try count.
const (
	rcStepReach   = "reach"   // reaching Windows and reading the roles
	rcStepCheckDB = "checkdb" // DBCC CHECKDB of the system databases
	rcStepWait    = "wait"    // something still starting; next try at NextAt
)

// rcStillStarting names, in a few words each, what the last try found not
// up yet (at most three), for the progress line.
func rcStillStarting(checks []rcCheck) []string {
	out := []string{}
	for _, c := range checks {
		if c.State == "pass" {
			continue
		}
		text := c.Name
		if c.Found != "" {
			text += ": " + c.Found
		}
		if len(text) > 120 {
			text = text[:117] + "..."
		}
		out = append(out, text)
		if len(out) == 3 {
			break
		}
	}
	return out
}

// rcWaitMessage is the message while the checks wait for the next try.
func rcWaitMessage(name string, tries int, waiting []string, next, deadline time.Time) string {
	what := "something is still starting"
	if len(waiting) > 0 {
		what = waiting[0]
	}
	return fmt.Sprintf("Still starting on %s (%s). Try %d of up to %d; the next try is at %s. If it is still not up at %s, the checks stop and report it as failed, with Roll back ready.", name, what, tries, rcMaxTries, uiClock(next), uiClock(deadline))
}

// rcTimedOut adds to a failed outcome that the checks gave up waiting.
func rcTimedOut(message string, tries int) string {
	return message + fmt.Sprintf(" It was still not up after %d tries over %d minutes.", tries, int(rcSettleFor/time.Minute))
}

// rcCheck is one line of evidence.
type rcCheck struct {
	Role     string `json:"role"`
	Name     string `json:"name"`
	State    string `json:"state"` // pass, warn, fail
	Expected string `json:"expected,omitempty"`
	Found    string `json:"found,omitempty"`
	Why      string `json:"why,omitempty"`
	// Fix is a change the page offers for this check (only SQL Server's
	// maximum memory so far); the server accepts only a fix it offered.
	Fix *rcFix `json:"fix,omitempty"`
}

// rcStatus is one VM's latest role checks.
type rcStatus struct {
	VM       string    `json:"vm"`
	HyperVID string    `json:"hyperVId,omitempty"`
	Host     string    `json:"host,omitempty"`
	Plan     string    `json:"plan,omitempty"`
	Roles    []string  `json:"roles"`
	State    string    `json:"state"`
	Message  string    `json:"message"`
	Checks   []rcCheck `json:"checks,omitempty"`
	Tries    int       `json:"tries,omitempty"`
	// MaxTries, Step, StepAt, NextAt, Deadline and Waiting say what a
	// running check does now, so the row and the details show progress.
	MaxTries int       `json:"maxTries,omitempty"`
	Step     string    `json:"step,omitempty"`
	StepAt   time.Time `json:"stepAt,omitempty"`
	NextAt   time.Time `json:"nextAt,omitempty"`
	Deadline time.Time `json:"deadline,omitempty"`
	Waiting  []string  `json:"waiting,omitempty"`
	// TimedOut is set when the checks stopped because something was still
	// not up when rcSettleFor ended.
	TimedOut bool `json:"timedOut,omitempty"`
	// RefusedUser is the guest account Windows refused, so the page can name
	// it beside the box for another one.
	RefusedUser string `json:"refusedUser,omitempty"`
	// TestOf names the plan VM whose test VM these checks ran on ("" for a
	// cut-over VM); PlanID and VMID find it again.
	TestOf string `json:"testOf,omitempty"`
	PlanID string `json:"planId,omitempty"`
	VMID   string `json:"vmId,omitempty"`
	// ByHand is set when the operator marked the checks done after checking
	// the roles themselves; it changes nothing in the VM.
	ByHand   bool      `json:"byHand,omitempty"`
	Started  time.Time `json:"started"`
	Finished time.Time `json:"finished,omitempty"`
	// Raw is the last facts the guest returned, for the evidence.
	Raw json.RawMessage `json:"raw,omitempty"`
	// SQLMemory records each maximum memory this application changed, with
	// the value it had before, so it can be put back once the VM has the
	// memory again.
	SQLMemory []rcSQLMemory `json:"sqlMemory,omitempty"`
}

// rcFacts is what Migrate-VmGuest.ps1 -Mode RoleCheck returns.
type rcFacts struct {
	Computer   string      `json:"computer"`
	MemoryMB   int64       `json:"memoryMB"`
	BootTime   string      `json:"bootTime"`
	Domain     string      `json:"domain"`
	DomainRole int         `json:"domainRole"`
	Profiles   []rcProfile `json:"profiles"`
	SQL        *rcSQLFacts `json:"sql"`
	DC         *rcDCFacts  `json:"dc"`
	// Others are running services that share the VM's memory with SQL
	// Server: Analysis, Reporting and Integration Services.
	Others []rcMemUser `json:"otherServices"`
}

// rcMemUser is a running service and the memory its process uses now.
type rcMemUser struct {
	Name         string `json:"name"`
	Display      string `json:"display"`
	WorkingSetMB int64  `json:"workingSetMB"`
}

type rcProfile struct {
	Name     string `json:"name"`
	Category string `json:"category"`
}

type rcService struct {
	Name  string `json:"name"`
	State string `json:"state"`
	Start string `json:"start"`
}

type rcSQLFacts struct {
	Instances []rcSQLInstance `json:"instances"`
	Errors    []string        `json:"errors"`
}

type rcSQLInstance struct {
	Name         string       `json:"name"`
	Service      *rcService   `json:"service"`
	Agent        *rcService   `json:"agent"`
	Browser      *rcService   `json:"browser"`
	ErrorLog     []string     `json:"errorLog"`
	ErrorLogPath string       `json:"errorLogPath"`
	ErrorLogErr  string       `json:"errorLogError"`
	TCPPort      string       `json:"tcpPort"`
	Listening    *bool        `json:"listening"`
	ConnectError string       `json:"connectError"`
	Databases    []rcDatabase `json:"databases"`
	Queries      []rcDBResult `json:"queries"`
	CheckDB      []rcDBResult `json:"checkdb"`
	Clustered    bool         `json:"clustered"`
	MaxMemoryMB  *int64       `json:"maxMemoryMB"`
	Sysadmin     *bool        `json:"sysadmin"`
	MemoryError  string       `json:"memoryError"`
}

type rcDatabase struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

type rcDBResult struct {
	DB      string `json:"db"`
	OK      bool   `json:"ok"`
	Error   string `json:"error"`
	Seconds int    `json:"seconds"`
}

type rcDCFacts struct {
	IsDC           bool        `json:"isDC"`
	DomainName     string      `json:"domainName"`
	Services       []rcService `json:"services"`
	Shares         []string    `json:"shares"`
	SysvolRepl     string      `json:"sysvolReplication"`
	DFSRState      *int        `json:"dfsrState"`
	DcdiagPassed   []string    `json:"dcdiagPassed"`
	DcdiagFailed   []string    `json:"dcdiagFailed"`
	DcdiagText     []string    `json:"dcdiagText"`
	ReplLinks      int         `json:"replLinks"`
	ReplFailing    []string    `json:"replFailing"`
	TimeSource     string      `json:"timeSource"`
	NltestOK       bool        `json:"nltestOk"`
	NltestText     string      `json:"nltestText"`
	DNSOK          bool        `json:"dnsOk"`
	DNSText        string      `json:"dnsText"`
	RollbackEvents []rcEvent   `json:"rollbackEvents"`
	HighestUSN     string      `json:"highestUSN"`
	Errors         []string    `json:"errors"`
}

type rcEvent struct {
	ID      int    `json:"id"`
	Time    string `json:"time"`
	Message string `json:"message"`
}

// rcSQLErrorPattern finds an error of severity 17 or more in ERRORLOG.
var rcSQLErrorPattern = regexp.MustCompile(`Error:\s*(\d+),\s*Severity:\s*(\d+)`)

// rcSQLLogErrors returns the severe errors of an ERRORLOG (severity 17 to
// 25), each with the message line that follows it.
func rcSQLLogErrors(lines []string) []string {
	out := []string{}
	for i, line := range lines {
		m := rcSQLErrorPattern.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		severity, _ := strconv.Atoi(m[2])
		if severity < 17 {
			continue
		}
		text := "Error " + m[1] + ", severity " + m[2]
		if i+1 < len(lines) {
			next := strings.TrimSpace(lines[i+1])
			// ERRORLOG lines start with a date, time and source (spid9s).
			if fields := strings.Fields(next); len(fields) > 3 && strings.Count(fields[0], "-") == 2 {
				next = strings.TrimSpace(strings.Join(fields[3:], " "))
			}
			if next != "" && !rcSQLErrorPattern.MatchString(next) {
				text += ": " + next
			}
		}
		out = append(out, text)
		if len(out) >= 20 {
			break
		}
	}
	return out
}

// rcBadDatabaseStates cannot be used; rcStartingStates are still recovering.
var (
	rcBadDatabaseStates = map[string]bool{"SUSPECT": true, "RECOVERY_PENDING": true, "EMERGENCY": true, "RESTORING": true}
	rcStartingStates    = map[string]bool{"RECOVERING": true}
)

// rcRunning is true for a service that runs.
func rcRunningService(s *rcService) bool { return s != nil && strings.EqualFold(s.State, "Running") }

func rcAutoStart(s *rcService) bool {
	return s != nil && strings.HasPrefix(strings.ToLower(s.Start), "auto")
}

func rcServiceText(s *rcService) string {
	if s == nil {
		return "not installed"
	}
	return strings.ToLower(s.State) + " (start " + strings.ToLower(s.Start) + ")"
}

// rcJudge turns the facts into checks. settled is false while SQL Server or
// the directory is still starting (services starting, databases
// recovering), when the checks are tried again. before is the source's
// last SQL Server and DC check, if any, for what was already so there.
func rcJudge(roles []string, facts rcFacts, before *vmPreflightFacts) (checks []rcCheck, settled bool) {
	settled = true
	add := func(role, name, state, expected, found, why string) {
		checks = append(checks, rcCheck{Role: role, Name: name, State: state, Expected: expected, Found: found, Why: why})
	}
	public := []string{}
	for _, p := range facts.Profiles {
		if strings.EqualFold(p.Category, "Public") {
			public = append(public, p.Name)
		}
	}
	if rcHas(roles, rcRoleSQL) {
		settled = rcJudgeSQL(facts, before, add) && settled
	}
	if rcHas(roles, rcRoleDC) {
		settled = rcJudgeDC(facts, before, add) && settled
	}
	if len(public) > 0 {
		state, role := "warn", rcRoleSQL
		if rcHas(roles, rcRoleDC) {
			state, role = "fail", rcRoleDC
		}
		add(role, "Network profile", state, "Domain network", "Public on "+strings.Join(public, ", "),
			"Windows treats this network as public and its firewall blocks what clients need. It usually changes to the domain network once the VM reaches a domain controller; check the IP settings and DNS servers.")
	} else if facts.Domain != "" && len(facts.Profiles) > 0 {
		add("", "Network profile", "pass", "Domain network", facts.Profiles[0].Category, "")
	}
	return checks, settled
}

func rcJudgeSQL(facts rcFacts, before *vmPreflightFacts, add func(role, name, state, expected, found, why string)) bool {
	settled := true
	sql := facts.SQL
	if sql == nil || len(sql.Instances) == 0 {
		why := "No SQL Server instance was found in Windows on the new VM."
		if sql != nil && len(sql.Errors) > 0 {
			why += " " + strings.Join(sql.Errors, " ")
		}
		add(rcRoleSQL, "SQL Server instances", "fail", "At least one instance", "None", why)
		return true
	}
	sourceStates := map[string]string{}
	if before != nil && before.SQL != nil {
		for _, instance := range before.SQL.Instances {
			for _, db := range instance.Databases {
				sourceStates[strings.ToLower(instance.Name+"|"+db.Name)] = strings.ToUpper(db.State)
			}
		}
	}
	for _, in := range sql.Instances {
		label := in.Name
		role := rcRoleSQL
		if in.Clustered {
			add(role, label+": failover cluster instance", "warn", "", "clustered", "A SQL Server failover cluster instance runs on the cluster's shared disks; check it in Failover Cluster Manager.")
			continue
		}
		if !rcRunningService(in.Service) {
			state := "fail"
			if in.Service != nil && strings.Contains(strings.ToLower(in.Service.State), "start") {
				settled = false
			}
			add(role, label+": SQL Server service", state, "Running", rcServiceText(in.Service), "SQL Server is not running. Its error log below says why.")
		} else {
			add(role, label+": SQL Server service", "pass", "Running", rcServiceText(in.Service), "")
		}
		if in.Agent != nil && rcAutoStart(in.Agent) {
			if rcRunningService(in.Agent) {
				add(role, label+": SQL Server Agent", "pass", "Running", rcServiceText(in.Agent), "")
			} else {
				if strings.Contains(strings.ToLower(in.Agent.State), "start") || !rcRunningService(in.Service) {
					settled = false
				}
				add(role, label+": SQL Server Agent", "fail", "Running", rcServiceText(in.Agent), "SQL Server Agent starts automatically but is not running, so scheduled jobs (backups, maintenance) do not run.")
			}
		}
		if !strings.EqualFold(in.Name, "MSSQLSERVER") && in.Browser != nil && !strings.EqualFold(in.Browser.Start, "Disabled") && !rcRunningService(in.Browser) {
			add(role, "SQL Server Browser", "warn", "Running", rcServiceText(in.Browser), "Clients that connect to the named instance "+in.Name+" by name find its port through SQL Server Browser.")
		}
		if logErrors := rcSQLLogErrors(in.ErrorLog); len(logErrors) > 0 {
			add(role, label+": error log", "fail", "No errors of severity 17 or more since SQL Server started", strings.Join(logErrors, " | "),
				"SQL Server logged severe errors since it started. Errors 3456, 3313, 3414, 824 or 823 mean the copied data files are damaged or older than their log; roll back and copy again.")
		} else if in.ErrorLogErr != "" {
			add(role, label+": error log", "warn", "Readable", in.ErrorLogErr, "The error log could not be read.")
		} else if len(in.ErrorLog) > 0 {
			add(role, label+": error log", "pass", "No errors of severity 17 or more", "None", "")
		}
		if !rcRunningService(in.Service) {
			continue
		}
		if in.ConnectError != "" && rcLoginRefused(in.ConnectError) {
			add(role, label+": databases", "warn", "Database checks", "Not run: SQL Server did not accept the guest account",
				"The service and error log were checked, but the guest account is not allowed to sign in to SQL Server, so the databases were not queried. Check them in SQL Server Management Studio, or give the account access and use Run the role checks again.")
			continue
		}
		if in.ConnectError != "" {
			settled = false
			add(role, label+": connect", "fail", "Answers queries", in.ConnectError, "SQL Server runs but did not answer a query with the guest account.")
			continue
		}
		bad, starting, offline := []string{}, []string{}, []string{}
		for _, db := range in.Databases {
			state := strings.ToUpper(strings.TrimSpace(db.State))
			switch {
			case state == "ONLINE":
			case rcStartingStates[state]:
				starting = append(starting, db.Name+" ("+state+")")
			case rcBadDatabaseStates[state]:
				bad = append(bad, db.Name+" ("+state+")")
			default:
				if sourceStates[strings.ToLower(in.Name+"|"+db.Name)] == state {
					continue // already so on the old server
				}
				offline = append(offline, db.Name+" ("+state+")")
			}
		}
		switch {
		case len(bad) > 0:
			add(role, label+": databases", "fail", "Every database ONLINE", strings.Join(bad, ", "), "These databases cannot be opened. On a copy this usually means a data file is older than its log; roll back and copy again.")
		case len(starting) > 0:
			settled = false
			add(role, label+": databases", "fail", "Every database ONLINE", "Still recovering: "+strings.Join(starting, ", "), "SQL Server is still recovering these databases.")
		case len(offline) > 0:
			add(role, label+": databases", "warn", "Every database ONLINE", strings.Join(offline, ", "), "These databases are not online and were not so on the old server.")
		default:
			add(role, label+": databases", "pass", "Every database ONLINE", fmt.Sprintf("%d online", len(in.Databases)), "")
		}
		failedQueries := []string{}
		for _, q := range in.Queries {
			if !q.OK {
				failedQueries = append(failedQueries, q.DB+": "+q.Error)
			}
		}
		if len(failedQueries) > 0 {
			add(role, label+": test query", "fail", "A query answers in every database", strings.Join(failedQueries, " | "), "")
		} else if len(in.Queries) > 0 {
			add(role, label+": test query", "pass", "A query answers in every database", fmt.Sprintf("%d answered", len(in.Queries)), "")
		}
		if len(in.CheckDB) == 0 {
			if len(starting) == 0 && len(bad) == 0 {
				settled = false // CHECKDB runs on the next try
			}
		} else {
			failed := []string{}
			for _, c := range in.CheckDB {
				if !c.OK {
					failed = append(failed, c.DB+": "+c.Error)
				}
			}
			if len(failed) > 0 {
				add(role, label+": DBCC CHECKDB (physical) of master, msdb and model", "fail", "No errors", strings.Join(failed, " | "), "The system databases are damaged on the copy. Roll back, then copy again with the VM shut down.")
			} else {
				add(role, label+": DBCC CHECKDB (physical) of master, msdb and model", "pass", "No errors", "No errors", "")
			}
		}
		if in.Listening != nil {
			port := vmNonEmpty(in.TCPPort, "its port")
			if *in.Listening {
				add(role, label+": listening", "pass", "TCP "+port, "Listening", "")
			} else {
				add(role, label+": listening", "fail", "TCP "+port, "Not listening", "SQL Server is not listening on TCP, so clients cannot connect over the network.")
			}
		}
	}
	return settled
}

// rcDCServices are what a domain controller needs running.
var rcDCServices = []string{"NTDS", "DNS", "Netlogon", "Kdc", "DFSR"}

func rcJudgeDC(facts rcFacts, before *vmPreflightFacts, add func(role, name, state, expected, found, why string)) bool {
	settled := true
	dc := facts.DC
	role := rcRoleDC
	if dc == nil || !dc.IsDC {
		add(role, "Domain controller", "fail", "A domain controller", "Not a domain controller", "Windows on the new VM does not report itself as a domain controller.")
		return true
	}
	byName := map[string]*rcService{}
	for i := range dc.Services {
		byName[strings.ToLower(dc.Services[i].Name)] = &dc.Services[i]
	}
	stopped := []string{}
	for _, name := range rcDCServices {
		s := byName[strings.ToLower(name)]
		if s == nil {
			continue // not installed (DNS elsewhere, FRS SYSVOL)
		}
		if name == "DFSR" && !strings.EqualFold(dc.SysvolRepl, "DFSR") {
			continue
		}
		if !rcRunningService(s) {
			stopped = append(stopped, name+" "+strings.ToLower(s.State))
			if strings.Contains(strings.ToLower(s.State), "start") {
				settled = false
			}
		}
	}
	if len(stopped) > 0 {
		add(role, "Directory services", "fail", "NTDS, DNS, Netlogon, KDC and DFSR running", strings.Join(stopped, ", "), "")
	} else {
		add(role, "Directory services", "pass", "NTDS, DNS, Netlogon, KDC and DFSR running", "Running", "")
	}
	shares := map[string]bool{}
	for _, s := range dc.Shares {
		shares[strings.ToUpper(s)] = true
	}
	if !shares["SYSVOL"] || !shares["NETLOGON"] {
		missing := []string{}
		for _, s := range []string{"SYSVOL", "NETLOGON"} {
			if !shares[s] {
				missing = append(missing, s)
			}
		}
		settled = false
		add(role, "SYSVOL and NETLOGON shares", "fail", "Shared", "Not shared: "+strings.Join(missing, ", "), "Group Policy and sign-in scripts are served from these shares. Windows shares them once SYSVOL replication is ready.")
	} else {
		add(role, "SYSVOL and NETLOGON shares", "pass", "Shared", "Shared", "")
	}
	if strings.EqualFold(dc.SysvolRepl, "DFSR") {
		if dc.DFSRState == nil || *dc.DFSRState != 4 {
			found := "unknown"
			if dc.DFSRState != nil {
				found = strconv.Itoa(*dc.DFSRState) + " (" + preflightDFSRStates[*dc.DFSRState] + ")"
				if *dc.DFSRState < 4 {
					settled = false
				}
			}
			add(role, "SYSVOL replication (DFSR)", "fail", "4 (normal)", found, "")
		} else {
			add(role, "SYSVOL replication (DFSR)", "pass", "4 (normal)", "4 (normal)", "")
		}
	}
	if len(dc.RollbackEvents) > 0 {
		ids := []string{}
		for _, e := range dc.RollbackEvents {
			ids = append(ids, strconv.Itoa(e.ID))
		}
		add(role, "USN rollback", "fail", "No event 2095 or 1988 since start", "Events "+strings.Join(mbUnique(ids), ", "),
			"Windows reports the directory looks rolled back to an older copy. Do not let it replicate: roll back now, keep the new VM off, and check the other domain controllers.")
	} else {
		add(role, "USN rollback", "pass", "No event 2095 or 1988 since start", "None", "")
	}
	if dc.HighestUSN != "" && before != nil && before.DC != nil && before.DC.HighestUSN != "" {
		now, err1 := strconv.ParseInt(dc.HighestUSN, 10, 64)
		was, err2 := strconv.ParseInt(before.DC.HighestUSN, 10, 64)
		if err1 == nil && err2 == nil && now < was {
			add(role, "Highest committed USN", "fail", "At least "+before.DC.HighestUSN+" (the old server's last check)", dc.HighestUSN,
				"The new copy's directory is older than the old server's was. Roll back and copy again; do not let it replicate.")
		}
	}
	if len(dc.DcdiagFailed) > 0 {
		add(role, "dcdiag", "fail", "Every test passes", "Failed: "+strings.Join(dc.DcdiagFailed, ", "), "")
	} else if len(dc.DcdiagPassed) > 0 {
		add(role, "dcdiag", "pass", "Every test passes", fmt.Sprintf("%d passed", len(dc.DcdiagPassed)), "")
	} else if len(dc.DcdiagText) > 0 {
		add(role, "dcdiag", "warn", "Every test passes", "Unread: "+strings.Join(dc.DcdiagText, " "), "dcdiag's output could not be read (it may be in another language).")
	}
	if len(dc.ReplFailing) > 0 {
		add(role, "Replication", "fail", "No failures", strings.Join(dc.ReplFailing, " | "), "Inbound replication failed. It may need the network settings in place; it is tried again.")
	} else if dc.ReplLinks > 0 {
		add(role, "Replication", "pass", "No failures", fmt.Sprintf("%d links", dc.ReplLinks), "")
	}
	if dc.NltestOK {
		add(role, "Locate a domain controller", "pass", "nltest /dsgetdc answers", "Answers", "")
	} else {
		add(role, "Locate a domain controller", "fail", "nltest /dsgetdc answers", vmNonEmpty(dc.NltestText, "No answer"), "")
	}
	if dc.DNSOK {
		add(role, "DNS", "pass", "Answers for "+vmNonEmpty(dc.DomainName, "the domain"), "Answers", "")
	} else {
		add(role, "DNS", "fail", "Answers for "+vmNonEmpty(dc.DomainName, "the domain"), vmNonEmpty(dc.DNSText, "No answer"), "")
	}
	source := strings.ToLower(dc.TimeSource)
	switch {
	case strings.Contains(source, "vm ic") || strings.Contains(source, "vmictimeprovider") || strings.Contains(source, "time synchronization"):
		add(role, "Time source", "fail", "The domain hierarchy", dc.TimeSource, "The domain controller takes its time from the Hyper-V host. Turn off Time Synchronization in the VM's integration services, then run w32tm /resync.")
	case dc.TimeSource == "":
		add(role, "Time source", "warn", "The domain hierarchy", "Unknown", "")
	default:
		add(role, "Time source", "pass", "The domain hierarchy", dc.TimeSource, "")
	}
	return settled
}

// rcOutcome sums the checks up: the state and a one-line message.
func rcOutcome(name string, checks []rcCheck) (string, string) {
	failed, warned := []string{}, 0
	for _, c := range checks {
		switch c.State {
		case "fail":
			failed = append(failed, c.Name)
		case "warn":
			warned++
		}
	}
	switch {
	case len(failed) > 0:
		return rcFailed, fmt.Sprintf("Needs attention: role checks failed on %s (%s).", name, strings.Join(failed, ", "))
	case warned > 0:
		return rcWarning, fmt.Sprintf("Role checks passed on %s with %d item(s) to look at.", name, warned)
	}
	return rcPassed, "Role checks passed on " + name + "."
}

// rcBoard keeps each VM's latest role checks, saved under LocalAppData
// VMware\role-checks.json once Open names it.
type rcBoard struct {
	mu    sync.Mutex
	items map[string]*rcStatus
	path  string
}

func (b *rcBoard) key(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

// Open reads the saved board; checks that were still running are failed,
// because nothing runs them now.
func (b *rcBoard) Open(path string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.path = path
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var list []rcStatus
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	if b.items == nil {
		b.items = map[string]*rcStatus{}
	}
	for i := range list {
		item := list[i]
		if item.State == rcWaiting || item.State == rcRunning {
			item.State = rcUnreached
			item.Message = "Couldn't finish the role checks of " + item.VM + ": they stopped when this application closed. This is not a failed check. Use Check again."
			item.Finished = time.Now().UTC()
		}
		// 3.5.0 saved a run that never reached Windows as failed.
		if item.State == rcFailed && !item.ByHand && (rcOnlyUnreached(item.Checks) || len(item.Checks) == 0) {
			why := ""
			for _, c := range item.Checks {
				if c.Name == rcReachCheck {
					why = c.Found
				}
			}
			item.State = rcUnreached
			item.Message = rcUnreachedMessage(item.VM, item.Roles, why)
		}
		b.items[b.key(item.VM)] = &item
	}
	return nil
}

func (b *rcBoard) saveLocked() {
	if b.path == "" {
		return
	}
	list := b.listLocked()
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return
	}
	if err := os.WriteFile(b.path+".tmp", data, 0600); err == nil {
		_ = os.Rename(b.path+".tmp", b.path)
	}
}

func (b *rcBoard) listLocked() []rcStatus {
	out := []rcStatus{}
	for _, item := range b.items {
		out = append(out, *item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].VM < out[j].VM })
	return out
}

// Set replaces a VM's checks.
func (b *rcBoard) Set(status rcStatus) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.items == nil {
		b.items = map[string]*rcStatus{}
	}
	copied := status
	b.items[b.key(status.VM)] = &copied
	b.saveLocked()
}

// Get returns a copy of a VM's checks, or nil.
func (b *rcBoard) Get(name string) *rcStatus {
	b.mu.Lock()
	defer b.mu.Unlock()
	if item := b.items[b.key(name)]; item != nil {
		copied := *item
		return &copied
	}
	return nil
}

// List is every VM's checks without the raw facts (the page asks for one
// VM's evidence when it shows it).
func (b *rcBoard) List() []rcStatus {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.listLocked()
	for i := range out {
		out[i].Raw = nil
	}
	return out
}

// Forget drops a VM's checks (Migrate again).
func (b *rcBoard) Forget(name string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.items[b.key(name)] != nil {
		delete(b.items, b.key(name))
		b.saveLocked()
	}
}

// Busy is true while a VM's checks wait or run.
func (b *rcBoard) Busy(name string) bool {
	item := b.Get(name)
	return item != nil && (item.State == rcWaiting || item.State == rcRunning)
}

// rcGatesDone is true when a cut-over VM with these roles may show Done:
// its role checks passed (warnings included).
func rcGatesDone(status *rcStatus) bool {
	return status != nil && (status.State == rcPassed || status.State == rcWarning)
}

// mbRoleTarget is a plan target that can tell a VM's roles from its
// inventory (the SQL Server and DC check, else its name).
type mbRoleTarget interface {
	RolesOf(plan *mbPlan, vm *mbVM) ([]string, string)
}

// rolesOf is a plan VM's roles: the target's answer, else the operator's
// setting alone.
func (r *mbRunner) rolesOf(plan *mbPlan, vm *mbVM) []string {
	if t, ok := r.target.(mbRoleTarget); ok {
		roles, _ := t.RolesOf(plan, vm)
		return roles
	}
	roles, _ := rcRolesFor(vmMachine{Name: vm.Name}, vm.Role)
	return roles
}

// SetRole sets the role of plan VMs that are not cut over or cutting over.
func (r *mbRunner) SetRole(id string, ids []string, role string) error {
	if err := rcCheckRole(role); err != nil {
		return err
	}
	if len(ids) == 0 {
		return fmt.Errorf("choose the VMs")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return err
	}
	chosen := []*mbVM{}
	for _, vmID := range ids {
		vm := mbFindVM(plan, vmID)
		if vm == nil {
			return fmt.Errorf("a chosen VM is no longer in the plan")
		}
		if vm.State == mbCutting {
			return fmt.Errorf("%s is being cut over", vm.Name)
		}
		chosen = append(chosen, vm)
	}
	for _, vm := range chosen {
		vm.Role = role
	}
	r.saveLocked()
	return nil
}

// VMByName finds a plan VM by its source name: copies of its plan and of
// the VM. A VM cut over (or being cut over) wins over another plan's copy
// of the same name.
func (r *mbRunner) VMByName(name string) (mbPlan, mbVM, bool) {
	name = strings.TrimSpace(name)
	r.mu.Lock()
	defer r.mu.Unlock()
	var plan mbPlan
	var found mbVM
	ok := false
	for _, p := range r.plans {
		for i := range p.VMs {
			vm := p.VMs[i]
			if !strings.EqualFold(vm.Name, name) {
				continue
			}
			if !ok || vm.State == mbDone || vm.State == mbCutting {
				plan, found, ok = *p, *vm, true
			}
		}
	}
	return plan, found, ok
}

// rcLoginRefused is true when SQL Server refused the guest account itself
// (it runs, but the account is not a SQL Server login).
func rcLoginRefused(text string) bool {
	text = strings.ToLower(text)
	return strings.Contains(text, "login failed") || strings.Contains(text, "cannot open database") && strings.Contains(text, "login")
}

// rcSQLReadyForCheckDB is true when every SQL Server instance answered and
// none failed outright, so CHECKDB of the system databases is worth running.
func rcSQLReadyForCheckDB(checks []rcCheck) bool {
	answered := false
	for _, c := range checks {
		if c.Role != rcRoleSQL {
			continue
		}
		if c.State == "fail" {
			return false
		}
		if strings.HasSuffix(c.Name, ": databases") && c.State == "pass" {
			answered = true
		}
	}
	return answered
}

// rcMarkedByHand is a VM's checks marked done by the operator after they
// checked the roles themselves. The checks the application ran are kept.
func rcMarkedByHand(before *rcStatus, name, by string, now time.Time) rcStatus {
	out := rcStatus{VM: name, Started: now}
	if before != nil {
		out = *before
	}
	out.State, out.ByHand, out.Finished = rcPassed, true, now
	out.Step, out.NextAt, out.Waiting = "", time.Time{}, nil
	who := ""
	if by != "" {
		who = " by " + by
	}
	out.Message = "Marked as checked by hand" + who + " on " + uiWhen(now) + ". The application did not read the roles; the checks it ran are kept below."
	return out
}

// rcWindowsSaid is Windows' own words from a guest connection error, so a
// refusal shows what PowerShell Direct reported ("" when there are none).
func rcWindowsSaid(text string) string {
	if i := strings.LastIndex(text, "Windows said: "); i >= 0 {
		said := strings.TrimSpace(text[i+len("Windows said: "):])
		if said != "" {
			return " Windows said: " + said
		}
	}
	return ""
}

// rcReachedThrough says how the checks reached Windows in the VM.
func rcReachedThrough(t guestTarget) string {
	switch t.Mode {
	case "direct":
		return " (through PowerShell Direct on this Hyper-V host)"
	case "hostdirect":
		return " (through PowerShell Direct on " + t.Host + ")"
	}
	return ""
}
