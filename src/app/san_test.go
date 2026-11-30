package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// sanFakeME answers like a PowerVault ME5 management API, with the field
// names of its JSON output, and keeps its state so a test can watch the join
// steps change it. It records every path it was asked for.
type sanFakeME struct {
	mu        sync.Mutex
	paths     []string
	legacy    bool // only the ME4 SHA-256 login
	user      string
	password  string
	session   string
	hosts     map[string][]string // host -> initiators
	groupOf   map[string]string   // host -> group
	nicknames map[string]string
	loggedIn  map[string]bool
	maps      []sanFakeMap
}

type sanFakeMap struct {
	volume, id, access, ports string
	lun                       int
}

func newSanFakeME() *sanFakeME {
	return &sanFakeME{
		user: "manage", password: "!Array-Pass1", session: "4a1c9e0f77b2",
		hosts:     map[string][]string{"HV-HOST01": {"iqn.1991-05.com.microsoft:hv-host01.corp.example.com"}},
		groupOf:   map[string]string{"HV-HOST01": "HVCL01"},
		nicknames: map[string]string{"iqn.1991-05.com.microsoft:hv-host01.corp.example.com": "HV-HOST01-1"},
		loggedIn: map[string]bool{
			"iqn.1991-05.com.microsoft:hv-host01.corp.example.com": true,
			"iqn.1991-05.com.microsoft:hv-host02.corp.example.com": true, // discovered, in no host
		},
		maps: []sanFakeMap{
			{volume: "CSV01", id: "HVCL01.*.*", access: "read-write", ports: "A0,A1,B0,B1", lun: 1},
			{volume: "Witness", id: "HVCL01.*.*", access: "read-write", ports: "A0,A1,B0,B1", lun: 0},
		},
	}
}

func sanStatus(kind, text string) map[string]any {
	return map[string]any{"status": []map[string]any{{"response-type": kind, "response": text, "return-code": 0}}}
}

func (f *sanFakeME) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	path := r.URL.EscapedPath()
	f.paths = append(f.paths, path)
	w.Header().Set("Content-Type", "application/json")
	write := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	if path == "/api/login" {
		basic := "Basic " + base64.StdEncoding.EncodeToString([]byte(f.user+":"+f.password))
		if f.legacy || r.Header.Get("Authorization") != basic {
			w.WriteHeader(http.StatusUnauthorized)
			write(sanStatus("Error", "Authentication Unsuccessful"))
			return
		}
		write(sanStatus("Success", f.session))
		return
	}
	if strings.HasPrefix(path, "/api/login/") {
		sum := sha256.Sum256([]byte(f.user + "_" + f.password))
		if path != "/api/login/"+hex.EncodeToString(sum[:]) {
			write(sanStatus("Error", "Authentication Unsuccessful"))
			return
		}
		write(sanStatus("Success", f.session))
		return
	}
	if r.Header.Get("sessionKey") != f.session || r.Header.Get("datatype") != "json" {
		write(sanStatus("Error", "Invalid sessionkey"))
		return
	}
	parts := []string{}
	for _, p := range strings.Split(strings.TrimPrefix(path, "/api/"), "/") {
		u, _ := url.PathUnescape(p)
		parts = append(parts, u)
	}
	switch strings.Join(parts[:2], "/") {
	case "show/system":
		write(map[string]any{"system": []map[string]any{{"system-name": "ME5-01", "product-id": "ME5024"}}, "status": sanStatus("Success", "")["status"]})
	case "show/initiators":
		list := []map[string]any{}
		for id, in := range f.loggedIn {
			mapped := "No"
			if f.hostOfLocked(id) != "" {
				mapped = "Yes"
			}
			d := "No"
			if in {
				d = "Yes"
			}
			list = append(list, map[string]any{"durable-id": "I" + id[len(id)-6:], "nickname": f.nicknames[id], "discovered": d, "mapped": mapped, "host-bus-type": "iSCSI", "id": id})
		}
		write(map[string]any{"initiator": list})
	case "show/host-groups":
		groups := map[string][]map[string]any{}
		for host, ids := range f.hosts {
			inits := []map[string]any{}
			for _, id := range ids {
				inits = append(inits, map[string]any{"id": id, "nickname": f.nicknames[id]})
			}
			g := f.groupOf[host]
			if g == "" {
				g = "-ungrouped-"
			}
			groups[g] = append(groups[g], map[string]any{"name": host, "member-count": len(ids), "initiator": inits})
		}
		list := []map[string]any{}
		for g, hosts := range groups {
			list = append(list, map[string]any{"name": g, "member-count": len(hosts), "host": hosts})
		}
		write(map[string]any{"host-group": list})
	case "show/volumes":
		write(map[string]any{"volumes": []map[string]any{
			{"volume-name": "CSV01", "serial-number": "00c0ff50437d0000a1b2c3d401000000", "size-numeric": "7812500000", "blocksize": 512},
			{"volume-name": "Witness", "serial-number": "00c0ff50437d0000a1b2c3d402000000", "size-numeric": "2097152", "blocksize": 512},
		}})
	case "show/maps":
		byVolume := map[string][]map[string]any{}
		for _, m := range f.maps {
			byVolume[m.volume] = append(byVolume[m.volume], map[string]any{"mapped-id": m.id, "access": m.access, "lun": m.lun, "ports": m.ports})
		}
		list := []map[string]any{}
		for v, maps := range byVolume {
			maps = append(maps, map[string]any{"mapped-id": "all other initiators", "access": "not-mapped", "lun": "", "ports": ""})
			list = append(list, map[string]any{"volume-name": v, "volume-serial": "x", "volume-view-mappings": maps})
		}
		write(map[string]any{"volume-view": list})
	case "create/host":
		// create/host/initiators/<ids>/<name>
		ids, name := strings.Split(parts[3], ","), parts[4]
		f.hosts[name] = ids
		write(sanStatus("Success", "Command completed successfully. (2026-11-29 18:02:11)"))
	case "map/volume":
		// map/volume/access/<a>/lun/<n>/ports/<p>/initiator/<id>/<volume>
		var lun int
		json.Unmarshal([]byte(parts[5]), &lun)
		f.maps = append(f.maps, sanFakeMap{volume: parts[10], id: parts[9], access: parts[3], ports: parts[7], lun: lun})
		write(sanStatus("Success", "Command completed successfully."))
	case "set/initiator":
		// set/initiator/id/<id>/nickname/<name>
		f.nicknames[parts[3]] = parts[5]
		write(sanStatus("Success", "Command completed successfully."))
	case "add/host-group-members":
		f.groupOf[parts[3]] = parts[4]
		write(sanStatus("Success", "Command completed successfully."))
	default:
		write(sanStatus("Error", "Unrecognized command"))
	}
}

func (f *sanFakeME) hostOfLocked(id string) string {
	for h, ids := range f.hosts {
		for _, i := range ids {
			if i == id {
				return h
			}
		}
	}
	return ""
}

func (f *sanFakeME) seen() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.paths...)
}

func sanCheckFixture(source sanCheckSource) *hvCheckInput {
	plan := hvBuildPlan{Name: "Cluster", Nodes: []hvBuildNode{{Name: "HV-HOST02"}}}
	plan.Storage.Kind = "iscsi"
	in := &hvCheckInput{
		Plan: plan,
		Nodes: map[string]*hvCheckNode{
			"HV-HOST01": {Computer: "HV-HOST01", Reached: true},
			"HV-HOST02": {Computer: "HV-HOST02", Reached: true},
		},
		Members: []string{"HV-HOST01"},
		Sources: map[string]any{"san": source},
	}
	in.Nodes["HV-HOST01"].ISCSI.Initiator = "iqn.1991-05.com.microsoft:hv-host01.corp.example.com"
	in.Nodes["HV-HOST02"].ISCSI.Initiator = "iqn.1991-05.com.microsoft:hv-host02.corp.example.com"
	return in
}

func sanCheckDef() hvCheckDef {
	for _, d := range hvCheckCatalog() {
		if d.ID == "san-mappings" {
			return d
		}
	}
	panic("san-mappings is not registered")
}

func TestSANJoinsANewNodeInTheOrderTheArrayNeeds(t *testing.T) {
	fake := newSanFakeME()
	server := httptest.NewTLSServer(fake)
	defer server.Close()
	host := strings.TrimPrefix(server.URL, "https://")
	dir := t.TempDir()
	store := &connMemoryStore{}
	m := newConnManager(dir+"/connectors.json", store)
	m.joinFor = func(node string) (sanJoinRequest, error) {
		return sanJoinRequest{Node: "HV-HOST02", Reference: []string{"iqn.1991-05.com.microsoft:hv-host01.corp.example.com"}, Initiators: []string{"iqn.1991-05.com.microsoft:hv-host02.corp.example.com"}}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// The array's own certificate is shown to trust; nothing is logged in.
	answer := m.serve(ctx, "/api/san/connect", connRequest{Host: host, User: "manage", Password: "!Array-Pass1"})
	if answer.OK || answer.Trust == "" {
		t.Fatalf("first connect = %+v", answer)
	}
	if len(fake.seen()) != 0 {
		t.Fatal("a request reached an untrusted array")
	}
	answer = m.serve(ctx, "/api/san/connect", connRequest{Host: host, User: "manage", Password: "!Array-Pass1", Thumbprint: answer.Trust})
	if !answer.OK || answer.Snapshot == nil || len(answer.Snapshot.Mappings) != 2 || answer.Snapshot.Model != "ME5024" {
		t.Fatalf("connect = %+v", answer)
	}
	if data := readFileForTest(t, dir+"/connectors.json"); strings.Contains(data, "Array-Pass") {
		t.Fatalf("the password reached the settings: %s", data)
	}

	// Check 11 fails and lists the steps.
	source, err := m.sanSnapshotSource(ctx)
	if err != nil {
		t.Fatal(err)
	}
	results := hvRunChecks([]hvCheckDef{sanCheckDef()}, sanCheckFixture(source.(sanCheckSource)))
	if len(results) != 1 || results[0].Status != hvCheckFail || results[0].FixID != "san-apply" || results[0].Number != 11 {
		t.Fatalf("before: %+v", results)
	}
	target := results[0].Target
	if !strings.Contains(results[0].Actual, "in no host") {
		t.Errorf("actual %q", results[0].Actual)
	}

	// Preview: host, then each volume, then the group.
	answer = m.serve(ctx, "/api/san/apply", connRequest{Target: target})
	if !answer.OK || answer.Preview == nil {
		t.Fatalf("preview = %+v", answer)
	}
	kinds := []string{}
	for _, s := range answer.Preview.Steps {
		kinds = append(kinds, s.Kind)
	}
	if strings.Join(kinds, ",") != "host,nickname,map,map,group" {
		t.Fatalf("steps = %v", kinds)
	}
	hash := answer.Preview.Hash
	before := len(fake.seen())
	for _, p := range fake.seen() {
		if !strings.HasPrefix(p, "/api/show/") && !strings.HasPrefix(p, "/api/login") {
			t.Fatalf("the preview changed the array: %s", p)
		}
	}

	// A wrong confirmation or hash changes nothing.
	if a := m.serve(ctx, "/api/san/apply", connRequest{Target: target, Hash: hash, Confirm: "HV-HOST01"}); a.OK {
		t.Fatal("a wrong confirmation was accepted")
	}
	if a := m.serve(ctx, "/api/san/apply", connRequest{Target: target, Hash: "00", Confirm: "HV-HOST02"}); a.OK {
		t.Fatal("a wrong hash was accepted")
	}
	if len(fake.seen()) != before {
		t.Fatal("a refused apply reached the array")
	}

	answer = m.serve(ctx, "/api/san/apply", connRequest{Target: target, Hash: hash, Confirm: "hv-host02"})
	if !answer.OK || len(answer.Done) != 5 {
		t.Fatalf("apply = %+v", answer)
	}
	changes := []string{}
	for _, p := range fake.seen() {
		if !strings.HasPrefix(p, "/api/show/") && !strings.HasPrefix(p, "/api/login") {
			changes = append(changes, p)
			if !sanAllowedCommand(p) {
				t.Errorf("the array received %s", p)
			}
		}
	}
	if len(changes) != 5 || !strings.HasPrefix(changes[0], "/api/create/host/") || !strings.HasPrefix(changes[4], "/api/add/host-group-members/") {
		t.Fatalf("changes = %v", changes)
	}

	// Check 11 passes after reading again, and the same preview is now empty.
	source, _ = m.sanSnapshotSource(ctx)
	results = hvRunChecks([]hvCheckDef{sanCheckDef()}, sanCheckFixture(source.(sanCheckSource)))
	if results[0].Status != hvCheckPass || results[0].FixID != "" {
		t.Fatalf("after: %+v", results[0])
	}
	if a := m.serve(ctx, "/api/san/apply", connRequest{Target: target}); !a.OK || len(a.Preview.Steps) != 0 {
		t.Fatalf("second preview = %+v", a)
	}
	// Forget removes the password.
	m.serve(ctx, "/api/san/forget", connRequest{Host: host})
	if _, _, ok, _ := store.Load("san", host); ok {
		t.Fatal("forget left the array password")
	}
}

func TestSANSignsInToOlderME4Firmware(t *testing.T) {
	fake := newSanFakeME()
	fake.legacy = true
	server := httptest.NewTLSServer(fake)
	defer server.Close()
	host := strings.TrimPrefix(server.URL, "https://")
	thumb := ""
	probe := newSanME(host, "manage", "!Array-Pass1", "")
	if _, err := probe.Read(context.Background()); err == nil {
		t.Fatal("an untrusted certificate was accepted")
	} else if probe.captured != nil {
		thumb = probe.captured.Thumbprint
	}
	me := newSanME(host, "manage", "!Array-Pass1", thumb)
	snap, err := me.Read(context.Background())
	if err != nil || len(snap.Hosts) != 1 || snap.Hosts[0].Group != "HVCL01" {
		t.Fatalf("%+v %v", snap, err)
	}
	wrong := newSanME(host, "manage", "nope", thumb)
	if _, err := wrong.Read(context.Background()); err != errSanRefused {
		t.Fatalf("wrong password: %v", err)
	}
}

func TestSANRefusesEveryCommandOutsideTheJoinSteps(t *testing.T) {
	for _, p := range []string{"/api/unmap/volume/CSV01", "/api/delete/host/HV-HOST01", "/api/remove/host-group-members/hosts/HV-HOST01/HVCL01", "/api/create/volume/x", "/api/set/host/HV-HOST01/name/x", "/api/map/volume/../../delete/host/x", "/api/create/host/a;delete"} {
		if sanAllowedCommand(p) {
			t.Errorf("%s was allowed", p)
		}
		if _, err := newSanME("192.0.2.10", "u", "p", "").Run(context.Background(), sanStep{Path: p}); err == nil {
			t.Errorf("%s ran", p)
		}
	}
}

func TestSANPlanRefusesAConflictingHost(t *testing.T) {
	snap := sanSnapshot{
		Hosts:    []sanHost{{Name: "HV-HOST01", Group: "G", Initiators: []string{"iqn.a"}}, {Name: "HV-HOST02", Initiators: []string{"iqn.other"}}},
		Mappings: []sanMapping{{Volume: "V", Kind: "group", Target: "G", LUN: 1, Access: "read-write"}},
	}
	if _, err := sanPlanJoin(snap, sanJoinRequest{Node: "HV-HOST02", Reference: []string{"iqn.a"}, Initiators: []string{"iqn.b"}}); err == nil {
		t.Fatal("a host name taken by other initiators was accepted")
	}
}
