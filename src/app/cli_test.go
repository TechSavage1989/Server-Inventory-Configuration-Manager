package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// cliFakeAPI answers like the application's /api endpoints.
type cliFakeAPI struct {
	calls   []map[string]any
	paths   []string
	plans   []map[string]any
	list    map[string]any
	refuse  map[string]string
	state   []map[string]any
	down    bool
	created map[string]any
}

func (f *cliFakeAPI) Call(method, path string, body any) (map[string]any, int, error) {
	if f.down {
		return nil, 0, errors.New("the application did not answer: open Server Inventory and Migration Manager first")
	}
	data, _ := json.Marshal(body)
	var b map[string]any
	_ = json.Unmarshal(data, &b)
	f.calls = append(f.calls, b)
	f.paths = append(f.paths, method+" "+path)
	action, _ := b["action"].(string)
	if msg, ok := f.refuse[action]; ok {
		return map[string]any{"ok": false, "error": msg}, 400, nil
	}
	switch path {
	case "/api/plans":
		if method == "GET" {
			return map[string]any{"ok": true, "plans": f.plans}, 200, nil
		}
		switch action {
		case "importList":
			return map[string]any{"ok": true, "list": f.list}, 200, nil
		case "create":
			f.created = b
			return map[string]any{"ok": true, "id": "p9"}, 200, nil
		case "sync":
			return map[string]any{"ok": true, "sync": map[string]any{"queued": 1}}, 200, nil
		case "verify":
			f.plans[0]["vms"].([]map[string]any)[0]["verify"] = map[string]any{"running": true, "percent": 10}
		}
		return map[string]any{"ok": true}, 200, nil
	case "/api/profiles":
		return map[string]any{"ok": true, "profiles": []migrationProfile{{Name: "Contoso", CopyRoot: `D:\Copies`, SyncMinutes: 15, Concurrency: 3, Options: migrationProfileOptions{FixUp: true}}}}, 200, nil
	case "/api/state":
		if len(f.state) > 0 {
			s := f.state[0]
			if len(f.state) > 1 {
				f.state = f.state[1:]
			}
			return s, 200, nil
		}
		return map[string]any{"ok": true, "appVersion": "3.4.6", "vmware": map[string]any{"status": "idle"}}, 200, nil
	case "/api/vmware/connect":
		return map[string]any{"ok": true}, 202, nil
	case "/api/servers":
		return map[string]any{"ok": true, "rows": []any{map[string]any{"key": "plan:p1|vm-a", "state": "insync"}}}, 200, nil
	}
	return map[string]any{"ok": false, "error": "not found"}, 404, nil
}

func cliTestPlans() []map[string]any {
	return []map[string]any{{"id": "p1", "name": "Wave 1", "server": "vc01.example.com", "vms": []map[string]any{
		{"id": "vm-a", "name": "APP01", "wave": 1, "state": "ready", "seeded": true},
		{"id": "vm-b", "name": "SQL01", "wave": 2, "state": "waiting"},
	}}}
}

func cliTestRun(api *cliFakeAPI, stdin string) (cliRun, *bytes.Buffer) {
	out := &bytes.Buffer{}
	clock := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	return cliRun{api: api, out: out, stdin: strings.NewReader(stdin), sleep: func(d time.Duration) { clock = clock.Add(d) }, now: func() time.Time { return clock }}, out
}

func cliOut(t *testing.T, out *bytes.Buffer) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatalf("not one JSON object: %v\n%s", err, out)
	}
	return m
}

func TestCLIRunsPlanStepsThroughTheApplicationWithTheSameConfirmations(t *testing.T) {
	api := &cliFakeAPI{plans: cliTestPlans()}
	run, out := cliTestRun(api, "")
	if code := run.Run([]string{"status", "--plan", "wave 1"}); code != cliExitOK {
		t.Fatalf("status %d %s", code, out)
	}
	if m := cliOut(t, out); m["ok"] != true || len(m["plans"].([]any)) != 1 || m["appVersion"] != "3.4.6" {
		t.Fatalf("status %v", m)
	}

	// Cutover needs the plan's name and the VMs, and the application checks it again.
	for _, args := range [][]string{
		{"cutover", "--plan", "Wave 1", "--vm", "APP01"},
		{"cutover", "--plan", "Wave 1", "--vm", "APP01", "--confirm", "Wave 2"},
		{"cutover", "--plan", "Wave 1", "--confirm", "Wave 1"},
		{"test", "--plan", "Wave 1", "--vm", "APP01"},
		{"test", "--plan", "Wave 1", "--vm", "APP01,SQL01", "--confirm", "Wave 1"},
		{"cutover", "--plan", "Wave 1", "--vm", "APP01", "--confirm", "Wave 1", "--at", "tonight"},
	} {
		run, out = cliTestRun(api, "")
		if code := run.Run(args); code != cliExitUsage {
			t.Fatalf("%v gave %d %s", args, code, out)
		}
	}
	before := len(api.calls)
	run, out = cliTestRun(api, "")
	if code := run.Run([]string{"cutover", "--plan", "Wave 1", "--vm", "app01", "--confirm", "wave 1", "--at", "2026-12-01T22:00:00Z"}); code != cliExitOK {
		t.Fatalf("cutover %d %s", code, out)
	}
	sent := api.calls[len(api.calls)-1]
	if sent["action"] != "cutover" || sent["confirm"] != "Wave 1" || sent["id"] != "p1" || sent["at"] != "2026-12-01T22:00:00Z" || sent["vmIds"].([]any)[0] != "vm-a" {
		t.Fatalf("cutover sent %v", sent)
	}
	if len(api.calls) != before+2 {
		t.Fatalf("cutover made %d calls", len(api.calls)-before)
	}

	// Unknown plans and VMs, a refusal, and a closed application.
	run, out = cliTestRun(api, "")
	if code := run.Run([]string{"sync", "--plan", "Wave 7"}); code != cliExitNotFound {
		t.Fatalf("unknown plan %d", code)
	}
	run, out = cliTestRun(api, "")
	if code := run.Run([]string{"sync", "--plan", "Wave 1", "--vm", "NOPE"}); code != cliExitNotFound {
		t.Fatalf("unknown vm %d", code)
	}
	api.refuse = map[string]string{"endTest": "APP01 is not in test."}
	run, out = cliTestRun(api, "")
	if code := run.Run([]string{"end-test", "--plan", "Wave 1", "--vm", "APP01", "--confirm", "Wave 1"}); code != cliExitFailed || cliOut(t, out)["error"] != "APP01 is not in test." {
		t.Fatalf("refusal %d %s", code, out)
	}
	api.refuse = nil
	api.down = true
	run, out = cliTestRun(api, "")
	if code := run.Run([]string{"status"}); code != cliExitNoApp {
		t.Fatalf("closed app %d", code)
	}
	api.down = false
	run, out = cliTestRun(api, "")
	if code := run.Run([]string{"launch"}); code != cliExitUsage {
		t.Fatalf("unknown command %d", code)
	}
	run, out = cliTestRun(api, "")
	if code := run.Run([]string{"help"}); code != cliExitOK || !strings.Contains(out.String(), "Exit codes") {
		t.Fatalf("help %d", code)
	}
}

func TestCLIVerifyWaitsAndFailsOnDifferences(t *testing.T) {
	api := &cliFakeAPI{plans: cliTestPlans()}
	run, out := cliTestRun(api, "")
	polls := 0
	run.sleep = func(time.Duration) {
		polls++
		if polls == 2 {
			api.plans[0]["vms"].([]map[string]any)[0]["verify"] = map[string]any{"running": false, "passed": false, "summary": "Failed: 2 chunks differ from the record.", "report": `C:\Out\Verification\Wave_1\APP01.html`}
		}
	}
	if code := run.Run([]string{"verify", "--plan", "Wave 1", "--vm", "APP01", "--wait"}); code != cliExitVerifyFail {
		t.Fatalf("verify %d %s", code, out)
	}
	if m := cliOut(t, out); m["ok"] != false || !strings.Contains(m["error"].(string), "2 chunks differ") {
		t.Fatalf("verify %v", m)
	}
	run, out = cliTestRun(api, "")
	if code := run.Run([]string{"report", "--plan", "Wave 1", "--vm", "APP01"}); code != cliExitOK || !strings.Contains(out.String(), `APP01.html`) {
		t.Fatalf("report %d %s", code, out)
	}
	run, out = cliTestRun(api, "")
	if code := run.Run([]string{"report", "--plan", "Wave 1", "--vm", "SQL01"}); code != cliExitNotFound {
		t.Fatalf("report without a verification %d", code)
	}
}

func TestCLICreatesAPlanFromAListAndSavedDefaults(t *testing.T) {
	list := map[string]any{"rows": []mbCSVRow{
		{Line: 2, Name: "APP01", ID: "vm-a", Wave: 1, OK: true},
		{Line: 3, Name: "SQL01", ID: "vm-b", Wave: 2, Method: mbMethodOffline, OK: true},
		{Line: 4, Name: "NOPE01", Reason: "Not in the inventory."},
	}}
	api := &cliFakeAPI{plans: cliTestPlans(), list: list}
	run, out := cliTestRun(api, "")
	if code := run.Run([]string{"plan", "--name", "Wave 3", "--list", `C:\Lists\wave-3.csv`, "--strict"}); code != cliExitFailed || api.created != nil {
		t.Fatalf("strict %d %s", code, out)
	}
	run, out = cliTestRun(api, "")
	if code := run.Run([]string{"plan", "--name", "Wave 3", "--list", `C:\Lists\wave-3.csv`, "--profile", "contoso"}); code != cliExitOK {
		t.Fatalf("plan %d %s", code, out)
	}
	m := cliOut(t, out)
	if m["taken"] != float64(2) || len(m["skipped"].([]any)) != 1 || m["id"] != "p9" {
		t.Fatalf("plan %v", m)
	}
	settings := api.created["settings"].(map[string]any)
	if settings["copyRoot"] != `D:\Copies` || settings["syncMinutes"] != float64(15) || settings["fixUp"] != true {
		t.Fatalf("settings %v", settings)
	}
	if api.created["waves"].(map[string]any)["vm-b"] != float64(2) || api.created["methods"].(map[string]any)["vm-b"] != mbMethodOffline {
		t.Fatalf("waves and methods %v", api.created)
	}
	run, out = cliTestRun(api, "")
	if code := run.Run([]string{"plan", "--name", "Wave 3", "--list", "x.csv", "--profile", "Fabrikam"}); code != cliExitNotFound {
		t.Fatalf("unknown defaults %d", code)
	}
}

func TestCLIReadsThePasswordOnlyFromStandardInput(t *testing.T) {
	api := &cliFakeAPI{state: []map[string]any{
		{"ok": true, "vmware": map[string]any{"running": true, "status": "connecting"}},
		{"ok": true, "vmware": map[string]any{"running": false, "status": "connected", "server": "vc01.example.com", "summary": map[string]any{"vms": 42}}},
	}}
	run, out := cliTestRun(api, "")
	if code := run.Run([]string{"read", "--server", "vc01.example.com", "--user", "admin", "--password", "hunter2"}); code != cliExitUsage {
		t.Fatalf("password on the command line %d", code)
	}
	run, out = cliTestRun(api, "")
	if code := run.Run([]string{"read", "--server", "vc01.example.com", "--user", "admin"}); code != cliExitUsage {
		t.Fatalf("no --password-stdin %d", code)
	}
	run, out = cliTestRun(api, "S3cret-pass\r\nignored")
	if code := run.Run([]string{"read", "--server", "vc01.example.com", "--user", "admin", "--password-stdin"}); code != cliExitOK {
		t.Fatalf("read %d %s", code, out)
	}
	if strings.Contains(out.String(), "S3cret") {
		t.Fatal("the password reached the output")
	}
	if api.calls[0]["password"] != "S3cret-pass" {
		t.Fatalf("sent %v", api.calls[0])
	}
	// An untrusted certificate says so with its thumbprint.
	api.state = []map[string]any{{"ok": true, "vmware": map[string]any{"running": false, "status": "idle", "certificate": map[string]any{"thumbprint": "AB:CD"}}}}
	run, out = cliTestRun(api, "pw\n")
	if code := run.Run([]string{"read", "--server", "vc01.example.com", "--user", "admin", "--password-stdin"}); code != cliExitFailed || !strings.Contains(out.String(), "AB:CD") {
		t.Fatalf("certificate %d %s", code, out)
	}
}

func TestCLITokenReachesOnlyItsEndpoints(t *testing.T) {
	for _, ok := range []string{"GET /api/state", "GET /api/plans", "POST /api/plans", "GET /api/profiles", "POST /api/vmware/connect", "GET /api/servers"} {
		parts := strings.SplitN(ok, " ", 2)
		if !cliAllowed(parts[0], parts[1]) {
			t.Fatalf("%s refused", ok)
		}
	}
	for _, no := range []string{"POST /api/state", "POST /api/update/install", "POST /api/restore/start", "GET /api/vmlog", "POST /api/vmware/prepare", "POST /api/open", "GET /"} {
		parts := strings.SplitN(no, " ", 2)
		if cliAllowed(parts[0], parts[1]) {
			t.Fatalf("%s allowed", no)
		}
	}
	dir := t.TempDir()
	if _, err := readCLIEndpoint(cliEndpointPath(dir)); err == nil || !strings.Contains(err.Error(), "not open") {
		t.Fatalf("no file: %v", err)
	}
	_ = os.WriteFile(filepath.Join(dir, "cli.json"), []byte(`{"port":80,"token":"short"}`), 0o600)
	if _, err := readCLIEndpoint(cliEndpointPath(dir)); err == nil {
		t.Fatal("a short token was accepted")
	}
	_ = os.WriteFile(filepath.Join(dir, "cli.json"), []byte(`{"port":51234,"token":"`+strings.Repeat("a", 48)+`"}`), 0o600)
	e, err := readCLIEndpoint(cliEndpointPath(dir))
	if err != nil || e.url("/api/plans") != "http://127.0.0.1:51234/api/plans" {
		t.Fatalf("%+v %v", e, err)
	}
}
