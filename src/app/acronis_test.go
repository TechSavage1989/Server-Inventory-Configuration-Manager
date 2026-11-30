package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// acFake answers like the Acronis Resource and Policy Management API v4,
// following its public documentation.
type acFake struct {
	mu        sync.Mutex
	tokens    int
	expire    bool
	applied   []map[string]interface{}
	issues    bool
	requests  []string
	secret    string
	clientID  string
	tokenSeen string
}

func (f *acFake) handler(t *testing.T) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.requests = append(f.requests, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/2/idp/token" {
			user, pass, ok := r.BasicAuth()
			body, _ := io.ReadAll(r.Body)
			if r.Method != http.MethodPost || !ok || user != f.clientID || pass != f.secret || string(body) != "grant_type=client_credentials" || r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
				w.WriteHeader(http.StatusUnauthorized)
				io.WriteString(w, `{"domain":"Access","code":"UnauthorizedRequest"}`)
				return
			}
			f.tokens++
			f.tokenSeen = "tok" + string(rune('0'+f.tokens))
			json.NewEncoder(w).Encode(map[string]interface{}{"access_token": f.tokenSeen, "expires_on": time.Now().Add(2 * time.Hour).Unix(), "token_type": "bearer"})
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+f.tokenSeen || f.expire {
			f.expire = false
			w.WriteHeader(http.StatusUnauthorized)
			io.WriteString(w, `{"domain":"Access","code":"AuthenticationTimeout"}`)
			return
		}
		switch {
		case r.URL.Path == "/api/resource_management/v4/resources":
			if r.URL.Query().Get("after") == "" {
				io.WriteString(w, `{"items":[
					{"id":"r-vmw","name":"APP01","type":"resource.virtual_machine.vmwesx","created_at":"2026-01-01T00:00:00Z"},
					{"id":"r-hv","name":"APP01","type":"resource.virtual_machine.mshyperv","created_at":"2026-11-29T12:00:00Z"}
				],"paging":{"cursors":{"after":"c2"}}}`)
				return
			}
			io.WriteString(w, `{"items":[
				{"id":"r-agent","name":"db01.corp.example.com","type":"resource.machine","created_at":"2025-06-01T00:00:00Z"},
				{"id":"r-other","name":"Exchange","type":"resource.mailbox"}
			],"paging":{"cursors":{}}}`)
		case strings.HasPrefix(r.URL.Path, "/api/resource_management/v4/resources/") && strings.HasSuffix(r.URL.Path, "/attributes"):
			if strings.Contains(r.URL.Path, "r-agent") {
				io.WriteString(w, `{"items":[{"name":"agent","kvs":[{"key":"mac_addresses","value":["00-50-56-AA-BB-01"]},{"key":"vm_host_type","value":"vmwesx"},{"key":"residental_addresses","value":["10.0.0.21","fe80::1"]}]},{"name":"default","kvs":[{"key":"name","value":"DB01"},{"key":"ip","value":"10.0.0.21"}]}]}`)
				return
			}
			io.WriteString(w, `{"items":[{"name":"default","kvs":[{"key":"ip_addresses","value":["10.0.0.11"]}]}]}`)
		case r.URL.Path == "/api/policy_management/v4/policies":
			if r.URL.Query().Get("include_applied_context") != "true" {
				t.Errorf("policies read without include_applied_context: %s", r.URL.RawQuery)
			}
			io.WriteString(w, `{"items":[
				{"policy":[{"id":"p-gold","name":"Gold servers","type":"policy.protection.total","enabled":true},{"id":"p-gold-b","type":"policy.backup.machine","parent_ids":["p-gold"],"enabled":true}],"context":{"items":["r-vmw","r-agent"]}},
				{"policy":[{"id":"p-old","name":"Old plan","type":"policy.protection.total","enabled":false}],"context":{"items":["r-hv"]}}
			],"paging":{"cursors":{}},"timestamp":"2026-11-29T00:00:00Z"}`)
		case r.URL.Path == "/api/resource_management/v4/resource_statuses":
			io.WriteString(w, `{"items":[
				{"aggregate":{"status":"idle"},"context":{"id":"r-vmw","type":"resource.virtual_machine.vmwesx"},"policies":[{"id":"p-gold-b","type":"policy.backup.machine","last_run":"2026-11-28T23:00:00Z","last_success_run":"2026-11-28T23:00:00Z"}]},
				{"aggregate":{"status":"idle"},"context":{"id":"r-agent"},"policies":[{"id":"p-gold","type":"policy.backup.machine","last_success_run":"2026-11-30T01:00:00Z"}]}
			],"paging":{"cursors":{}}}`)
		case r.URL.Path == "/api/policy_management/v4/applications" && r.Method == http.MethodPost:
			var body map[string]interface{}
			json.NewDecoder(r.Body).Decode(&body)
			f.applied = append(f.applied, body)
			if f.issues {
				io.WriteString(w, `{"issues":[{"code":"PolicyNotApplicable","message":"The plan does not suit this resource"}]}`)
				return
			}
			io.WriteString(w, `{"issues":[]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, `{"code":"NotFoundError"}`)
		}
	})
}

func newACFakeClient(t *testing.T, f *acFake) *acClient {
	t.Helper()
	server := httptest.NewTLSServer(f.handler(t))
	t.Cleanup(server.Close)
	client, err := newACClient(acConnection{Server: server.URL, ClientID: f.clientID, Secret: f.secret, client: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestAcronisSnapshotReadsResourcesPlansAndStatuses(t *testing.T) {
	f := &acFake{clientID: "client-1", secret: "s3cret-value"}
	client := newACFakeClient(t, f)
	snap, err := client.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Resources) != 4 {
		t.Fatalf("resources from both pages: %+v", snap.Resources)
	}
	kinds := map[string]string{}
	var agent acResource
	for _, r := range snap.Resources {
		kinds[r.ID] = r.Kind
		if r.ID == "r-agent" {
			agent = r
		}
	}
	if kinds["r-vmw"] != acKindVMware || kinds["r-hv"] != acKindHyperV || kinds["r-agent"] != acKindAgent || kinds["r-other"] != acKindOther {
		t.Fatalf("kinds: %v", kinds)
	}
	if strings.Join(agent.MACs, ",") != "00:50:56:AA:BB:01" || strings.Join(agent.IPs, ",") != "10.0.0.21" || agent.VMHostType != "vmwesx" || agent.Hostname != "DB01" {
		t.Fatalf("agent attributes: %+v", agent)
	}
	if len(snap.Plans) != 2 || snap.Plans[0].Name != "Gold servers" || !snap.Plans[0].Enabled || snap.Plans[1].Enabled || strings.Join(snap.Plans[0].Resources, ",") != "r-vmw,r-agent" {
		t.Fatalf("plans: %+v", snap.Plans)
	}
	if got := bcLastSuccess(snap, "r-vmw", ""); got.Format(time.RFC3339) != "2026-11-28T23:00:00Z" {
		t.Fatalf("last success: %v", got)
	}
	for _, request := range f.requests {
		if strings.Contains(request, "applications") {
			t.Fatalf("a read changed something: %s", request)
		}
	}
}

func TestAcronisSignsInAgainWhenTheTokenExpires(t *testing.T) {
	f := &acFake{clientID: "client-1", secret: "s3cret-value"}
	client := newACFakeClient(t, f)
	if _, err := client.plans(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	f.expire = true
	f.mu.Unlock()
	if _, err := client.plans(context.Background()); err != nil {
		t.Fatal(err)
	}
	if f.tokens != 2 {
		t.Fatalf("tokens asked for: %d", f.tokens)
	}
}

func TestAcronisWrongSecretNeverShowsTheSecret(t *testing.T) {
	f := &acFake{clientID: "client-1", secret: "right-secret"}
	server := httptest.NewTLSServer(f.handler(t))
	defer server.Close()
	client, err := newACClient(acConnection{Server: server.URL, ClientID: "client-1", Secret: "wrong-secret-123", client: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Snapshot(context.Background())
	if err == nil || strings.Contains(err.Error(), "wrong-secret-123") || !strings.Contains(err.Error(), "refused the API client ID or secret") {
		t.Fatalf("error: %v", err)
	}
}

func TestAcronisApplyPlanAddsOnlyThatResourceToThatPlan(t *testing.T) {
	f := &acFake{clientID: "client-1", secret: "s3cret-value"}
	client := newACFakeClient(t, f)
	if err := client.ApplyPlan(context.Background(), "p-gold", "r-hv"); err != nil {
		t.Fatal(err)
	}
	if len(f.applied) != 1 {
		t.Fatalf("applied: %v", f.applied)
	}
	raw, _ := json.Marshal(f.applied[0])
	if string(raw) != `{"context":{"items":["r-hv"]},"policy_id":"p-gold"}` {
		t.Fatalf("body: %s", raw)
	}
	f.issues = true
	if err := client.ApplyPlan(context.Background(), "p-gold", "r-hv"); err == nil || !strings.Contains(err.Error(), "does not suit") {
		t.Fatalf("issues not reported: %v", err)
	}
	if err := client.ApplyPlan(context.Background(), "", "r-hv"); err == nil {
		t.Fatal("an empty plan was sent")
	}
}

func TestAcronisServerAddress(t *testing.T) {
	good := map[string]string{
		"https://eu2-cloud.acronis.com":      "https://eu2-cloud.acronis.com/api",
		"https://eu2-cloud.acronis.com/api/": "https://eu2-cloud.acronis.com/api",
		"us5-cloud.acronis.com":              "https://us5-cloud.acronis.com/api",
		"backup.example.com:9877":            "https://backup.example.com:9877/api",
	}
	for in, want := range good {
		u, err := acCleanServer(in)
		if err != nil || u.String() != want {
			t.Errorf("%s: %v %v", in, u, err)
		}
	}
	for _, bad := range []string{"http://eu2-cloud.acronis.com", "https://eu2-cloud.acronis.com/other", "", "a b"} {
		if _, err := acCleanServer(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if err := acCheckConnection(acConnection{Server: "eu2-cloud.acronis.com", ClientID: "has space", Secret: "x"}); err == nil {
		t.Error("a client ID with a space was accepted")
	}
}

func TestAcronisResourceKinds(t *testing.T) {
	cases := map[string]string{
		"resource.machine":                   acKindAgent,
		"resource.virtual_machine.mshyperv":  acKindHyperV,
		"resource.virtual_machine.vmwesx":    acKindVMware,
		"resource.virtual_machine.vmware_vm": acKindVMware,
		"resource.virtual_machine.scale":     acKindVMOther,
		"resource.mssql_server":              acKindOther,
		"RESOURCE.VIRTUAL_MACHINE.MSHYPERV ": acKindHyperV,
	}
	for in, want := range cases {
		if got := acKindOf(in); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}
