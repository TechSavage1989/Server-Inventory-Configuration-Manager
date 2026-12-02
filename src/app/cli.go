package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

// Command line (2026-11-30, owner on the comparison with Double-Take and
// StarWind V2V: "a CLI with exit codes and JSON output for read, plan, sync,
// test, cutover, status"). `Server-Inventory-Configuration-Manager.exe --cli
// <command>` asks the application already open for this Windows user to do
// what its buttons do, through the same /api endpoints, so every rule and
// check of the window applies unchanged: the plan's name is passed with
// --confirm wherever the window asks to confirm, and the server checks it
// as it checks the window's. It never runs a migration step itself and
// never holds a password: --password-stdin reads the vCenter password from
// standard input for one sign-in, and it goes only to the application.
// Every command prints one JSON object and exits with cliExit*.

const (
	cliExitOK         = 0 // done
	cliExitFailed     = 1 // the application refused or the step failed
	cliExitUsage      = 2 // the command line is wrong
	cliExitNoApp      = 3 // the application is not open for this Windows user
	cliExitNotFound   = 4 // no such plan or VM
	cliExitVerifyFail = 5 // a verification found differences
	cliPollEvery      = 2 * time.Second
)

// cliAPI is one call to the open application: method, path and JSON body,
// answering the decoded JSON and the HTTP status.
type cliAPI interface {
	Call(method, path string, body any) (map[string]any, int, error)
}

type cliRun struct {
	api   cliAPI
	out   io.Writer
	stdin io.Reader
	sleep func(time.Duration)
	now   func() time.Time
}

// cliPaths are the only endpoints the command line's own token reaches
// (cliAllowed); everything else answers as for a missing token.
var cliPaths = map[string]bool{
	"/api/state":          true,
	"/api/plans":          true,
	"/api/servers":        true,
	"/api/profiles":       true,
	"/api/vmware/connect": true,
}

func cliAllowed(method, path string) bool {
	if !cliPaths[path] {
		return false
	}
	return method == "GET" || path != "/api/state"
}

const cliUsage = `Server Inventory and Migration Manager command line

  Server-Inventory-Configuration-Manager.exe --cli <command> [options]

The application must be open for this Windows user; the command line asks it
to do what its buttons do, with the same checks. Every command prints one
JSON object.

Commands
  status   [--plan NAME]                         plans, their VMs and states
  servers                                        every row of All jobs and servers
  read     --server HOST --user USER --password-stdin [--thumbprint SHA256]
                                                 read vCenter or ESXi in Discovery
  plan     --name NAME --list FILE.csv [--profile DEFAULTS] [--strict]
                                                 create a migration plan from a list
  sync     --plan NAME [--vm NAME,...]           copy now
  test     --plan NAME --vm NAME --confirm NAME  start a test cutover
  end-test --plan NAME --vm NAME --confirm NAME  end a test cutover
  cutover  --plan NAME --vm NAME,... [--at 2026-12-01T22:00:00Z] --confirm NAME
                                                 cut over now or at a time
  verify   --plan NAME --vm NAME [--wait]        read the copies back
  report   --plan NAME --vm NAME                 the last verification report

--confirm takes the plan's name, as the window asks for it. --strict refuses
a list with any row skipped. Exit codes: 0 done, 1 refused or failed, 2 wrong
command line, 3 the application is not open, 4 no such plan or VM, 5 the
verification found differences.
`

// cliArgs reads --name value pairs and lone switches.
type cliArgs struct {
	values map[string]string
	flags  map[string]bool
}

var cliSwitches = map[string]bool{"password-stdin": true, "wait": true, "strict": true, "help": true}

func parseCLIArgs(args []string) (cliArgs, error) {
	parsed := cliArgs{values: map[string]string{}, flags: map[string]bool{}}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "--") {
			return parsed, fmt.Errorf("unexpected %q: options start with --", arg)
		}
		name := strings.TrimPrefix(arg, "--")
		if eq := strings.IndexByte(name, '='); eq >= 0 {
			parsed.values[name[:eq]] = name[eq+1:]
			continue
		}
		if cliSwitches[name] {
			parsed.flags[name] = true
			continue
		}
		if i+1 >= len(args) {
			return parsed, fmt.Errorf("--%s needs a value", name)
		}
		parsed.values[name] = args[i+1]
		i++
	}
	if _, ok := parsed.values["password"]; ok {
		return parsed, errors.New("a password is never taken on the command line: use --password-stdin")
	}
	return parsed, nil
}

func (a cliArgs) need(names ...string) error {
	for _, name := range names {
		if strings.TrimSpace(a.values[name]) == "" {
			return fmt.Errorf("--%s is required", name)
		}
	}
	return nil
}

// cliOutcome is what a command prints and its exit code.
type cliOutcome struct {
	code int
	body map[string]any
}

func cliFail(code int, command, message string) cliOutcome {
	return cliOutcome{code, map[string]any{"ok": false, "command": command, "error": message}}
}

func cliDone(command string, fields map[string]any) cliOutcome {
	body := map[string]any{"ok": true, "command": command}
	for k, v := range fields {
		body[k] = v
	}
	return cliOutcome{cliExitOK, body}
}

// Run parses and runs one command and prints its JSON; it returns the exit code.
func (c cliRun) Run(args []string) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" || args[0] == "/?" {
		fmt.Fprint(c.out, cliUsage)
		if len(args) == 0 {
			return cliExitUsage
		}
		return cliExitOK
	}
	command := args[0]
	outcome := c.dispatch(command, args[1:])
	data, _ := json.MarshalIndent(outcome.body, "", "  ")
	fmt.Fprintln(c.out, string(data))
	return outcome.code
}

func (c cliRun) dispatch(command string, rest []string) cliOutcome {
	args, err := parseCLIArgs(rest)
	if err != nil {
		return cliFail(cliExitUsage, command, err.Error())
	}
	switch command {
	case "status":
		return c.status(args)
	case "servers":
		return c.servers()
	case "read":
		return c.read(args)
	case "plan":
		return c.plan(args)
	case "sync", "test", "end-test", "cutover", "verify", "report":
		return c.planAction(command, args)
	}
	return cliFail(cliExitUsage, command, "unknown command; run --cli help")
}

// call runs one request and turns transport and refusal errors into outcomes.
func (c cliRun) call(command, method, path string, body any) (map[string]any, *cliOutcome) {
	answer, status, err := c.api.Call(method, path, body)
	if err != nil {
		o := cliFail(cliExitNoApp, command, err.Error())
		return nil, &o
	}
	if ok, _ := answer["ok"].(bool); !ok || status >= 400 {
		message, _ := answer["error"].(string)
		if message == "" {
			message = fmt.Sprintf("the application answered HTTP %d", status)
		}
		o := cliFail(cliExitFailed, command, message)
		return nil, &o
	}
	return answer, nil
}

// cliPlanView is the part of a plan the command line reads and prints.
type cliPlanView struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Server  string         `json:"server"`
	Paused  bool           `json:"paused"`
	Summary map[string]any `json:"summary"`
	VMs     []cliVMView    `json:"vms"`
}

type cliVMView struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	Wave       int            `json:"wave"`
	State      string         `json:"state"`
	Method     string         `json:"method,omitempty"`
	Seeded     bool           `json:"seeded"`
	LastEnded  string         `json:"lastEnded,omitempty"`
	CutoverAt  string         `json:"cutoverAt,omitempty"`
	Error      string         `json:"error,omitempty"`
	Waiting    string         `json:"waiting,omitempty"`
	HyperVName string         `json:"hyperVName,omitempty"`
	Verify     map[string]any `json:"verify,omitempty"`
}

func (c cliRun) plans(command string) ([]cliPlanView, *cliOutcome) {
	answer, fail := c.call(command, "GET", "/api/plans", nil)
	if fail != nil {
		return nil, fail
	}
	data, _ := json.Marshal(answer["plans"])
	var plans []cliPlanView
	if err := json.Unmarshal(data, &plans); err != nil {
		o := cliFail(cliExitFailed, command, "the plans could not be read: "+err.Error())
		return nil, &o
	}
	return plans, nil
}

func cliFindPlan(plans []cliPlanView, name string) (cliPlanView, bool) {
	name = strings.TrimSpace(name)
	for _, p := range plans {
		if strings.EqualFold(p.ID, name) || strings.EqualFold(p.Name, name) {
			return p, true
		}
	}
	return cliPlanView{}, false
}

// cliFindVMs turns a comma-separated list of VM names or IDs into IDs of
// the plan's VMs; any name not in the plan is an error.
func cliFindVMs(plan cliPlanView, list string) ([]string, error) {
	ids := []string{}
	for _, name := range strings.Split(list, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		found := ""
		for _, vm := range plan.VMs {
			if strings.EqualFold(vm.ID, name) || strings.EqualFold(vm.Name, name) {
				found = vm.ID
			}
		}
		if found == "" {
			return nil, fmt.Errorf("%s is not in the plan %s", name, plan.Name)
		}
		ids = append(ids, found)
	}
	return ids, nil
}

func (c cliRun) status(args cliArgs) cliOutcome {
	plans, fail := c.plans("status")
	if fail != nil {
		return *fail
	}
	if name := args.values["plan"]; name != "" {
		plan, ok := cliFindPlan(plans, name)
		if !ok {
			return cliFail(cliExitNotFound, "status", "no migration plan is named "+name)
		}
		plans = []cliPlanView{plan}
	}
	fields := map[string]any{"plans": plans}
	if state, _, err := c.api.Call("GET", "/api/state", nil); err == nil {
		fields["appVersion"] = state["appVersion"]
		if vm, ok := state["vmware"].(map[string]any); ok {
			fields["discovery"] = map[string]any{"status": vm["status"], "server": vm["server"], "message": vm["message"]}
		}
	}
	return cliDone("status", fields)
}

func (c cliRun) servers() cliOutcome {
	answer, fail := c.call("servers", "GET", "/api/servers", nil)
	if fail != nil {
		return *fail
	}
	delete(answer, "ok")
	return cliDone("servers", answer)
}

// read signs in to vCenter or ESXi through Discovery and waits for the read.
func (c cliRun) read(args cliArgs) cliOutcome {
	if err := args.need("server", "user"); err != nil {
		return cliFail(cliExitUsage, "read", err.Error())
	}
	if !args.flags["password-stdin"] {
		return cliFail(cliExitUsage, "read", "--password-stdin is required: the password is read from standard input, never from the command line")
	}
	line, err := cliReadLine(c.stdin)
	if err != nil || line == "" {
		return cliFail(cliExitUsage, "read", "no password on standard input")
	}
	body := map[string]any{"server": args.values["server"], "user": args.values["user"], "password": line, "thumbprint": args.values["thumbprint"]}
	_, fail := c.call("read", "POST", "/api/vmware/connect", body)
	line = ""
	body["password"] = ""
	if fail != nil {
		return *fail
	}
	deadline := c.now().Add(2 * time.Hour)
	for c.now().Before(deadline) {
		c.sleep(cliPollEvery)
		state, _, err := c.api.Call("GET", "/api/state", nil)
		if err != nil {
			return cliFail(cliExitNoApp, "read", err.Error())
		}
		vm, _ := state["vmware"].(map[string]any)
		if running, _ := vm["running"].(bool); running {
			continue
		}
		if cert, ok := vm["certificate"].(map[string]any); ok && cert != nil {
			o := cliFail(cliExitFailed, "read", "the certificate is not trusted; check its thumbprint and pass it with --thumbprint to trust it")
			o.body["certificate"] = cert
			return o
		}
		message, _ := vm["message"].(string)
		status, _ := vm["status"].(string)
		if status != "connected" || !strings.EqualFold(fmt.Sprint(vm["server"]), args.values["server"]) {
			if message == "" {
				message = "the read did not finish"
			}
			return cliFail(cliExitFailed, "read", message)
		}
		return cliDone("read", map[string]any{"server": vm["server"], "summary": vm["summary"], "outputFolder": vm["outputFolder"], "message": message})
	}
	return cliFail(cliExitFailed, "read", "the read did not finish within 2 hours")
}

func cliReadLine(in io.Reader) (string, error) {
	if in == nil {
		return "", errors.New("no input")
	}
	var b strings.Builder
	buf := make([]byte, 1)
	for b.Len() < 4096 {
		n, err := in.Read(buf)
		if n == 1 {
			if buf[0] == '\n' {
				break
			}
			b.WriteByte(buf[0])
		}
		if err != nil {
			break
		}
	}
	return strings.TrimRight(b.String(), "\r"), nil
}

// plan creates a migration plan from a CSV list with the window's own
// importList and create, optionally filled from saved defaults.
func (c cliRun) plan(args cliArgs) cliOutcome {
	if err := args.need("name", "list"); err != nil {
		return cliFail(cliExitUsage, "plan", err.Error())
	}
	answer, fail := c.call("plan", "POST", "/api/plans", map[string]any{"action": "importList", "path": args.values["list"]})
	if fail != nil {
		return *fail
	}
	data, _ := json.Marshal(answer["list"])
	var list mbCSVResult
	_ = json.Unmarshal(data, &list)
	skipped := []mbCSVRow{}
	ids, waves, methods := []string{}, map[string]int{}, map[string]string{}
	for _, row := range list.Rows {
		if !row.OK {
			skipped = append(skipped, row)
			continue
		}
		ids = append(ids, row.ID)
		if row.Wave > 0 {
			waves[row.ID] = row.Wave
		}
		if row.Method != "" {
			methods[row.ID] = row.Method
		}
	}
	if len(skipped) > 0 && args.flags["strict"] {
		o := cliFail(cliExitFailed, "plan", fmt.Sprintf("%d rows were skipped and --strict was given; nothing was created", len(skipped)))
		o.body["skipped"] = skipped
		return o
	}
	if len(ids) == 0 {
		o := cliFail(cliExitFailed, "plan", "no row of the list can be moved")
		o.body["skipped"] = skipped
		return o
	}
	settings := mbSettings{SyncMinutes: 60, Concurrency: 2, KeepMAC: true, StartVMs: true, DisconnectSource: true, EjectMedia: true, FixUp: true}
	if name := args.values["profile"]; name != "" {
		answer, fail := c.call("plan", "GET", "/api/profiles", nil)
		if fail != nil {
			return *fail
		}
		data, _ := json.Marshal(answer["profiles"])
		var profiles []migrationProfile
		_ = json.Unmarshal(data, &profiles)
		found := false
		for _, p := range profiles {
			if strings.EqualFold(p.Name, name) {
				settings, found = mbSettingsFromProfile(p), true
			}
		}
		if !found {
			return cliFail(cliExitNotFound, "plan", "no saved defaults are named "+name)
		}
	}
	created, fail := c.call("plan", "POST", "/api/plans", map[string]any{"action": "create", "name": args.values["name"], "settings": settings, "vmIds": ids, "waves": waves, "methods": methods})
	if fail != nil {
		fail.body["skipped"] = skipped
		return *fail
	}
	return cliDone("plan", map[string]any{"id": created["id"], "name": args.values["name"], "taken": len(ids), "skipped": skipped})
}

// mbSettingsFromProfile fills plan settings from saved defaults, as the
// window's Use these defaults does (mpUseProfile).
func mbSettingsFromProfile(p migrationProfile) mbSettings {
	o := p.Options
	return mbSettings{SyncMinutes: p.SyncMinutes, Concurrency: p.Concurrency, Throttle: p.Throttle, CopyRoot: p.CopyRoot, VMFolder: p.VMFolder, TestSwitch: p.TestSwitch,
		KeepMAC: o.KeepMAC, StartVMs: o.StartVMs, Cluster: o.Cluster, Quiesce: o.Quiesce, EjectMedia: o.EjectMedia, DisconnectSource: o.DisconnectSource, FixUp: o.FixUp, NewIdentity: o.NewIdentity, KeepTimeSync: o.KeepTimeSync, TrustRoleCBT: o.TrustRoleCBT, SkipRoleGate: o.SkipRoleGate}
}

func (c cliRun) planAction(command string, args cliArgs) cliOutcome {
	if err := args.need("plan"); err != nil {
		return cliFail(cliExitUsage, command, err.Error())
	}
	if command == "cutover" {
		if err := args.need("vm"); err != nil {
			return cliFail(cliExitUsage, command, "--vm names the VMs to cut over")
		}
	}
	one := command == "test" || command == "end-test" || command == "verify" || command == "report"
	if one {
		if err := args.need("vm"); err != nil {
			return cliFail(cliExitUsage, command, err.Error())
		}
		if strings.Contains(args.values["vm"], ",") {
			return cliFail(cliExitUsage, command, "--vm takes one VM for "+command)
		}
	}
	plans, fail := c.plans(command)
	if fail != nil {
		return *fail
	}
	plan, ok := cliFindPlan(plans, args.values["plan"])
	if !ok {
		return cliFail(cliExitNotFound, command, "no migration plan is named "+args.values["plan"])
	}
	ids, err := cliFindVMs(plan, args.values["vm"])
	if err != nil {
		return cliFail(cliExitNotFound, command, err.Error())
	}
	// Steps the window confirms take the plan's name, checked here for test
	// and end test (the window checks them itself) and by the application
	// for cutover.
	if command == "test" || command == "end-test" || command == "cutover" {
		if !strings.EqualFold(strings.TrimSpace(args.values["confirm"]), plan.Name) {
			return cliFail(cliExitUsage, command, "pass the plan's name with --confirm to "+map[string]string{"test": "start a test cutover", "end-test": "end the test cutover", "cutover": "cut over: each chosen VM's guest is shut down, its last changes are copied and the Hyper-V VM is created"}[command])
		}
	}
	if command == "report" {
		vm := cliVM(plan, ids[0])
		if vm.Verify == nil || vm.Verify["report"] == nil || vm.Verify["report"] == "" {
			return cliFail(cliExitNotFound, command, vm.Name+" has no verification report yet: run verify first")
		}
		return cliDone(command, map[string]any{"plan": plan.Name, "vm": vm.Name, "verify": vm.Verify})
	}
	body := map[string]any{"id": plan.ID, "vmIds": ids}
	switch command {
	case "sync":
		body["action"] = "sync"
	case "test":
		body["action"] = "test"
	case "end-test":
		body["action"] = "endTest"
	case "verify":
		body["action"] = "verify"
	case "cutover":
		body["action"], body["confirm"] = "cutover", plan.Name
		if at := strings.TrimSpace(args.values["at"]); at != "" {
			if _, err := time.Parse(time.RFC3339, at); err != nil {
				return cliFail(cliExitUsage, command, "--at takes a time such as 2026-12-01T22:00:00Z")
			}
			body["at"] = at
		}
	}
	answer, fail := c.call(command, "POST", "/api/plans", body)
	if fail != nil {
		return *fail
	}
	fields := map[string]any{"plan": plan.Name, "vms": cliNames(plan, ids)}
	if sync, ok := answer["sync"]; ok {
		fields["sync"] = sync
	}
	if command == "verify" && args.flags["wait"] {
		return c.waitVerify(plan.ID, ids[0], fields)
	}
	return cliDone(command, fields)
}

func cliVM(plan cliPlanView, id string) cliVMView {
	for _, vm := range plan.VMs {
		if vm.ID == id {
			return vm
		}
	}
	return cliVMView{}
}

func cliNames(plan cliPlanView, ids []string) []string {
	if len(ids) == 0 {
		names := []string{}
		for _, vm := range plan.VMs {
			names = append(names, vm.Name)
		}
		sort.Strings(names)
		return names
	}
	names := []string{}
	for _, id := range ids {
		names = append(names, cliVM(plan, id).Name)
	}
	return names
}

func (c cliRun) waitVerify(planID, vmID string, fields map[string]any) cliOutcome {
	for {
		c.sleep(cliPollEvery)
		plans, fail := c.plans("verify")
		if fail != nil {
			return *fail
		}
		plan, ok := cliFindPlan(plans, planID)
		if !ok {
			return cliFail(cliExitNotFound, "verify", "the plan no longer exists")
		}
		v := cliVM(plan, vmID).Verify
		if v == nil {
			continue
		}
		if running, _ := v["running"].(bool); running {
			continue
		}
		fields["verify"] = v
		if passed, _ := v["passed"].(bool); !passed {
			o := cliDone("verify", fields)
			o.body["ok"], o.code = false, cliExitVerifyFail
			o.body["error"] = v["summary"]
			return o
		}
		return cliDone("verify", fields)
	}
}

// cliEndpoint is where the open application listens for the command line,
// written by the application at start to its per-user Runtime folder.
type cliEndpoint struct {
	PID   int    `json:"pid"`
	Port  int    `json:"port"`
	Token string `json:"token"`
}

func cliEndpointPath(root string) string { return root + string(os.PathSeparator) + "cli.json" }

func readCLIEndpoint(path string) (cliEndpoint, error) {
	var e cliEndpoint
	data, err := os.ReadFile(path)
	if err != nil {
		return e, errors.New("the application is not open for this Windows user: open Server Inventory and Migration Manager first")
	}
	if json.Unmarshal(data, &e) != nil || e.Port <= 0 || e.Port > 65535 || len(e.Token) < 32 {
		return e, errors.New("the application's command line details could not be read: close and open the application again")
	}
	return e, nil
}

func (e cliEndpoint) url(path string) string {
	u := url.URL{Scheme: "http", Host: fmt.Sprintf("127.0.0.1:%d", e.Port), Path: path}
	return u.String()
}
