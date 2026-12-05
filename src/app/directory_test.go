package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type dxFakeExec struct {
	mu       sync.Mutex
	answer   string
	err      error
	users    []string
	password []string
	block    chan struct{}
	fixes    []dxFixRequest
	applied  int
	drift    bool
	looks    []string
	lookErr  error
}

func (f *dxFakeExec) Look(ctx context.Context, mode, name, container, user, password string) (json.RawMessage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.looks = append(f.looks, mode+" "+container)
	if f.lookErr != nil {
		return nil, f.lookErr
	}
	if mode == "Object" {
		return json.RawMessage(`{"object":{"dn":` + strconv.Quote(container) + `,"name":"x","class":"user"}}`), nil
	}
	return json.RawMessage(`{"container":` + strconv.Quote(container) + `,"items":[{"dn":"OU=Child,` + container + `","name":"Child","class":"organizationalUnit"}],"more":false}`), nil
}

// Fix answers like Set-Directory.ps1: one change per account or target, and
// on apply refuses a list that differs from the one found now.
func (f *dxFakeExec) Fix(ctx context.Context, kind, name, user, password string, req dxFixRequest, apply bool, expect []dxChange, line func(string)) (dxFixReply, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fixes = append(f.fixes, req)
	var changes []dxChange
	tree := dxManageKind(req.Kind) || req.Kind == dxActLinkSet
	if tree {
		changes = append(changes, dxChange{Target: req.Target, What: req.Kind, Before: "Before", After: "After"})
	}
	switch {
	case tree:
	case req.Kind == dxFixDisableUsers || req.Kind == dxFixDisableComputers:
		for _, it := range req.Items {
			changes = append(changes, dxChange{Target: it, What: "Account", Before: "Enabled", After: "Disabled"})
		}
	case req.Kind == dxFixEnableUsers || req.Kind == dxFixEnableComputers:
		for _, it := range req.Items {
			changes = append(changes, dxChange{Target: it, What: "Account", Before: "Disabled", After: "Enabled"})
		}
	case req.Kind == dxFixGC:
		changes = append(changes, dxChange{Target: req.Target, What: "Global catalog", Before: "No", After: "Yes"})
	case req.Kind == dxFixNoGC:
		changes = append(changes, dxChange{Target: req.Target, What: "Global catalog", Before: "Yes", After: "No"})
	default:
		changes = append(changes, dxChange{Target: name, What: req.Kind, Before: "Off", After: "On"})
	}
	if f.drift && apply {
		changes[0].Before = "Changed"
	}
	if !apply {
		return dxFixReply{Changes: changes}, nil
	}
	if !dxSameChanges(changes, expect) {
		return dxFixReply{}, errors.New("What the domain holds changed since the preview. Preview the changes again.")
	}
	f.applied++
	for i := range changes {
		changes[i].OK = true
		if tree {
			switch req.Kind {
			case dxActEnforce, dxActLinkOff, dxActLinkRemove:
				changes[i].UndoReq = &dxFixRequest{Kind: dxActLinkSet, Target: req.Target, Items: []string{"[LDAP://cn={6AC1786C-016F-11D2-945F-00C04FB98401},cn=policies,cn=system,DC=corp,DC=example,DC=com;2]", "[LDAP://cn={6AC1786C-016F-11D2-945F-00C04FB98401},cn=policies,cn=system,DC=corp,DC=example,DC=com;0]"}}
			case dxActDisable:
				changes[i].UndoReq = &dxFixRequest{Kind: dxActEnable, Target: req.Target}
			}
		}
	}
	return dxFixReply{Changes: changes, Applied: true}, nil
}

func (f *dxFakeExec) Read(ctx context.Context, kind, name, user, password string, line func(string)) (json.RawMessage, []string, error) {
	f.mu.Lock()
	f.users = append(f.users, user)
	f.password = append(f.password, password)
	block := f.block
	f.mu.Unlock()
	line(`@@DX@@{"step":"connect","percent":10}`)
	if block != nil {
		select {
		case <-block:
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		}
	}
	if f.err != nil {
		return nil, nil, f.err
	}
	return json.RawMessage(f.answer), []string{"one site link could not be read"}, nil
}

const dxSampleAD = `{"server":"dc01.corp.example.com","readAs":"CORP\\reader","forest":"corp.example.com","domain":"corp.example.com","netbios":"CORP",
"forestLevel":3,"domainLevel":3,"recycleBin":false,"sysvol":"FRS","fsmo":{"pdc":"DC01","rid":"DC01"},
"dcs":[{"name":"DC01","os":"Windows Server 2012 R2 Standard","site":"HQ","gc":true,"replication":[{"nc":"DC=corp,DC=example,DC=com","partner":"DC02","result":8453,"failures":3}]},
{"name":"DC02","os":"Windows Server 2008 R2 Standard","site":"HQ","gc":false}],
"users":{"total":120,"enabled":100,"stale":7},"computers":{"total":40,"enabled":38},
"staleUsers":[{"account":"jsmith","name":"Jo Smith","lastLogon":"2025-01-02T00:00:00Z"},{"account":"temp1","name":"Temp One","lastLogon":""}]}`

func dxWaitState(t *testing.T, r *dxRunner, id, want string) dxSourceView {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		for _, s := range r.View().Sources {
			if s.ID == id && s.State == want {
				return s
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("source %s never reached %s: %+v", id, want, r.View().Sources)
	return dxSourceView{}
}

func TestDirectoryReadsADAndKeepsNoPassword(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "out")
	exec := &dxFakeExec{answer: dxSampleAD}
	store := filepath.Join(dir, "directory-sources.json")
	r := newDXRunner(store, func() string { return out }, exec)
	id, err := r.Add(dxKindAD, "corp.example.com", `CORP\reader`, "S3cret-Pass!", "")
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := r.Add(dxKindAD, "CORP.example.com", `CORP\reader`, "S3cret-Pass!", ""); again != id {
		t.Fatalf("the same domain was listed twice: %s and %s", id, again)
	}
	if err := r.Read(id); err != nil {
		t.Fatal(err)
	}
	s := dxWaitState(t, r, id, "done")
	if s.Bad == 0 || s.Warn == 0 || s.Folder == "" {
		t.Fatalf("findings were not counted: %+v", s)
	}
	if exec.password[0] != "S3cret-Pass!" {
		t.Fatalf("the password did not reach the engine")
	}
	res, err := r.Result(id)
	if err != nil {
		t.Fatal(err)
	}
	text := ""
	for _, f := range res.Findings {
		text += f.Say + "\n"
	}
	for _, want := range []string{"FRS", "Recycle Bin", "fails to replicate", "2008 R2", "functional level"} {
		if !strings.Contains(text, want) {
			t.Errorf("no finding about %q in:\n%s", want, text)
		}
	}
	// Neither the store nor the saved read holds the password.
	for _, p := range []string{store, filepath.Join(s.Folder, "directory.json")} {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "S3cret") {
			t.Fatalf("%s holds the password", p)
		}
	}
	view, _ := json.Marshal(r.View())
	if strings.Contains(string(view), "S3cret") {
		t.Fatal("the view holds the password")
	}
	// A new runner (an application restart) forgets the password and asks again.
	r2 := newDXRunner(store, func() string { return out }, exec)
	if err := r2.Read(id); err == nil || !strings.Contains(err.Error(), "password") {
		t.Fatalf("a read after a restart did not ask for the password: %v", err)
	}
	// A second read keeps the first in History.
	if err := r.Read(id); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	dxWaitState(t, r, id, "done")
	hist, _ := os.ReadDir(filepath.Join(s.Folder, "History"))
	if len(hist) != 1 {
		t.Fatalf("history holds %d reads, want 1", len(hist))
	}
	if got := r.Results(); len(got) != 1 || got[0].AD == nil {
		t.Fatalf("Results: %+v", got)
	}
	html, err := dxReportHTML(res, "9.9.9")
	if err != nil || !strings.Contains(string(html), "DC01") {
		t.Fatalf("report: %v", err)
	}
}

func TestDirectoryStopAndFailure(t *testing.T) {
	dir := t.TempDir()
	exec := &dxFakeExec{answer: dxSampleAD, block: make(chan struct{})}
	r := newDXRunner(filepath.Join(dir, "s.json"), func() string { return dir }, exec)
	id, _ := r.Add(dxKindExchange, "exch01.corp.example.com", "", "", "")
	if err := r.Read(id); err != nil {
		t.Fatal(err)
	}
	dxWaitState(t, r, id, "reading")
	if err := r.Read(id); err == nil {
		t.Fatal("a second read of a source being read was allowed")
	}
	if !r.Busy() || !r.Stop(id) {
		t.Fatal("Stop did not stop the read")
	}
	dxWaitState(t, r, id, "stopped")
	exec.block = nil
	exec.err = errors.New("WinRM cannot complete the operation")
	_ = r.Read(id)
	s := dxWaitState(t, r, id, "failed")
	if !strings.Contains(s.Message, "did not accept the connection") || !strings.Contains(s.Details, "WinRM") || s.FixAct != "account" || s.Short == "" {
		t.Fatalf("a failed read is not explained: %+v", s.dxSource)
	}
	if _, err := dxCleanName(dxKindExchange, "192.0.2.10"); err == nil {
		t.Fatal("an Exchange server given by address was accepted")
	}
}

func TestDirectoryExchangeVersions(t *testing.T) {
	for in, want := range map[string]bool{"Version 15.2 (Build 1544.4)": false, "Version 15.1 (Build 2507.6)": false, "Version 15.0 (Build 1497.2)": false, "Version 14.3 (Build 123.4)": false, "Version 15.2 (Build 2562.17)": true} {
		name, ok := dxExchangeVersion(in)
		if ok != want || name == "" {
			t.Errorf("%s: %s %v", in, name, ok)
		}
	}
}

func TestDirectoryExchangeOnlineThroughGraph(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.Header.Get("Authorization") != "Bearer token-1" {
			w.WriteHeader(401)
			return
		}
		switch {
		case strings.HasPrefix(q.URL.Path, "/v1.0/organization"):
			w.Write([]byte(`{"value":[{"id":"t1","displayName":"Example Ltd","onPremisesSyncEnabled":true,"onPremisesLastSyncDateTime":"2020-01-01T00:00:00Z"}]}`))
		case q.URL.Path == "/v1.0/me":
			w.Write([]byte(`{"userPrincipalName":"reader@example.com"}`))
		case q.URL.Path == "/v1.0/domains":
			w.Write([]byte(`{"value":[{"id":"example.com","isDefault":true,"isVerified":true,"authenticationType":"Managed"}]}`))
		case q.URL.Path == "/v1.0/subscribedSkus":
			w.Write([]byte(`{"value":[{"skuPartNumber":"O365_BUSINESS_PREMIUM","capabilityStatus":"Enabled","consumedUnits":12,"prepaidUnits":{"enabled":10}}]}`))
		case q.URL.Path == "/v1.0/users" && q.URL.Query().Get("page") == "":
			w.Write([]byte(`{"value":[{"userType":"Member","accountEnabled":true,"assignedLicenses":[{}]}],"@odata.nextLink":"` + srv.URL + `/v1.0/users?page=2"}`))
		case q.URL.Path == "/v1.0/users":
			w.Write([]byte(`{"value":[{"userType":"Guest","accountEnabled":true}]}`))
		case q.URL.Path == "/v1.0/groups":
			w.Write([]byte(`{"value":[{"groupTypes":["Unified"]}]}`))
		case strings.HasPrefix(q.URL.Path, "/v1.0/reports/"):
			w.Write([]byte("\ufeffUser Principal Name,Display Name,Is Deleted,Storage Used (Byte),Item Count,Prohibit Send Quota (Byte),Recipient Type\n" +
				"a@example.com,A,False,95,10,100,User\nb@example.com,B,False,5,1,100,Shared\n"))
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	r := newDXRunner(filepath.Join(dir, "s.json"), func() string { return dir }, &dxFakeExec{})
	r.graph.base = srv.URL
	id, err := r.Add(dxKindOnline, "", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Read(id); !errors.Is(err, errDXSignIn) {
		t.Fatalf("a read before signing in: %v", err)
	}
	r.graph.setToken(id, "organizations", alToken{Access: "token-1", Expiry: time.Now().Add(time.Hour)})
	if err := r.Read(id); err != nil {
		t.Fatal(err)
	}
	dxWaitState(t, r, id, "done")
	res, err := r.Result(id)
	if err != nil {
		t.Fatal(err)
	}
	o := res.Online
	if o == nil || o.Name != "Example Ltd" || o.UserCount != 2 || o.GuestCount != 1 || o.MailboxCount != 2 || o.NearQuota != 1 || o.ReadAs != "reader@example.com" {
		t.Fatalf("tenant: %+v", o)
	}
	text := ""
	for _, f := range res.Findings {
		text += f.Say + "\n"
	}
	if !regexp.MustCompile(`(?i)licen`).MatchString(text) || !regexp.MustCompile(`(?i)sync`).MatchString(text) {
		t.Fatalf("expected an over-assigned license and an old directory sync in:\n%s", text)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "s.json"))
	if strings.Contains(string(data), "token-1") {
		t.Fatal("the token reached the store")
	}
	// A link to another host is never followed.
	if _, err := r.graph.get(context.Background(), id, "https://elsewhere.example.com/v1.0/users"); err == nil {
		t.Fatal("a link to another host was followed")
	}
}

func TestDirectoryScriptOnlyReads(t *testing.T) {
	data, err := os.ReadFile("Read-Directory.ps1")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	bad := regexp.MustCompile(`(?im)^[^#\n]*\b(Set|New|Remove|Add|Enable|Disable|Move|Rename|Install|Uninstall|Mount|Dismount|Start|Stop|Restart|Update|Import|Clear|Reset|Grant|Revoke)-(AD|Mailbox|Exchange|Transport|Send|Receive|Database|Service|Computer|DnsServer|Dhcp|GPO|Item|ItemProperty|Content|Acl)\w*`)
	if m := bad.FindAllString(text, -1); len(m) > 0 {
		t.Fatalf("Read-Directory.ps1 changes something: %v", m)
	}
	for _, forbidden := range []string{"-ExecutionPolicy Bypass", "-EncodedCommand", "CredSSP", "Invoke-WmiMethod", "Register-ScheduledTask", "New-Service"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("Read-Directory.ps1 uses %s", forbidden)
		}
	}
}

func TestDirectoryTreeOpensFoldersAndObjectsReadOnly(t *testing.T) {
	dir := t.TempDir()
	exec := &dxFakeExec{answer: dxSampleAD}
	r := newDXRunner(filepath.Join(dir, "s.json"), func() string { return dir }, exec)
	id, err := r.Add(dxKindAD, "corp.example.com", `CORP\reader`, "S3cret-Pass!", "")
	if err != nil {
		t.Fatal(err)
	}
	ou := "OU=Staff,DC=corp,DC=example,DC=com"
	data, err := r.Look(id, "browse", ou, false)
	if err != nil || !strings.Contains(string(data), "OU=Child,"+ou) {
		t.Fatalf("browse: %s %v", data, err)
	}
	if _, err := r.Look(id, "browse", ou, false); err != nil {
		t.Fatal(err)
	}
	if len(exec.looks) != 1 {
		t.Fatalf("a second open within two minutes asked the domain again: %v", exec.looks)
	}
	if _, err := r.Look(id, "browse", ou, true); err != nil || len(exec.looks) != 2 {
		t.Fatalf("Refresh did not read again: %v %v", exec.looks, err)
	}
	if _, err := r.Look(id, "object", "CN=Ann,"+ou, false); err != nil || exec.looks[2] != "Object CN=Ann,"+ou {
		t.Fatalf("object: %v %v", exec.looks, err)
	}
	for _, bad := range []string{"", "OU=NoDomain", "DC=x\n-Mode AD", strings.Repeat("a", 3000) + "DC=x"} {
		if _, err := r.Look(id, "browse", bad, false); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	if _, err := r.Look(id, "delete", ou, false); err == nil {
		t.Fatal("accepted a mode other than browse and object")
	}
	if err := r.SetAccount(id, `CORP\other`, "Other-Pass1!"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Look(id, "browse", ou, false); err != nil || len(exec.looks) != 4 {
		t.Fatalf("a new account kept the old answers: %v %v", exec.looks, err)
	}
}

func TestDirectoryReadKeepsGroupPolicyLinkDetails(t *testing.T) {
	var ad dxAD
	if err := json.Unmarshal([]byte(`{"domainLinks":{"id":"{A}","order":1,"enforced":true,"disabled":false},"domainBlocked":false,
		"ous":[{"dn":"OU=S,DC=c","name":"S","links":1,"blocked":true,"gpLinks":{"id":"{B}","order":1,"enforced":false,"disabled":true}}],
		"gpos":[{"name":"Default","id":"{A}","links":"DC=c","linkDetails":{"target":"DC=c","label":"c","order":1,"enforced":true}}]}`), &ad); err != nil {
		t.Fatal(err)
	}
	if len(ad.DomainLinks) != 1 || !ad.DomainLinks[0].Enforced || len(ad.OUs) != 1 || !ad.OUs[0].GPLinks[0].Disabled || len(ad.GPOs[0].LinkDetails) != 1 {
		t.Fatalf("%+v", ad)
	}
}

// James on 3.5.10 (matchc.org): after the update restarted the application,
// every OU of the tree said "Type the password" while the saved read still
// showed. A typed account is now kept with the remembered sign-ins when
// those are on, comes back at start, asks once (one typed error) when it is
// not kept, and is forgotten when the domain refuses it.
func TestDirectoryTreeKeepsTheTypedAccountAcrossARestart(t *testing.T) {
	dir := t.TempDir()
	store := map[string][2]string{}
	wire := func(r *dxRunner) {
		r.keep = func(s dxSource, user, password string) { store[dxRememberKey(s)] = [2]string{user, password} }
		r.drop = func(s dxSource) { delete(store, dxRememberKey(s)) }
	}
	path := filepath.Join(dir, "s.json")
	r := newDXRunner(path, func() string { return dir }, &dxFakeExec{answer: dxSampleAD})
	wire(r)
	id, err := r.Add(dxKindAD, "corp.example.com", `CORP\reader`, "S3cret-Pass!", "")
	if err != nil {
		t.Fatal(err)
	}
	if store["directory:ad:corp.example.com"][1] != "S3cret-Pass!" {
		t.Fatalf("the typed account was not handed to the remembered sign-ins: %v", store)
	}
	ou := "OU=Staff,DC=corp,DC=example,DC=com"

	// A restart without remembered sign-ins: one typed answer, no folder read.
	exec2 := &dxFakeExec{answer: dxSampleAD}
	r2 := newDXRunner(path, func() string { return dir }, exec2)
	_, err = r2.Look(id, "browse", ou, false)
	var need *dxNeedPasswordError
	if !errors.As(err, &need) || need.User != `CORP\reader` || len(exec2.looks) != 0 {
		t.Fatalf("a missing password did not ask once: %v %v", err, exec2.looks)
	}
	if err := r2.Read(id); !errors.As(err, &need) {
		t.Fatalf("Read without a password: %v", err)
	}
	if err := r2.SetAccount(id, `CORP\reader`, "S3cret-Pass!"); err != nil {
		t.Fatal(err)
	}
	if _, err := r2.Look(id, "browse", ou, false); err != nil {
		t.Fatalf("the password typed once did not open the folder: %v", err)
	}

	// A restart with remembered sign-ins: the folder opens at once.
	exec3 := &dxFakeExec{answer: dxSampleAD}
	r3 := newDXRunner(path, func() string { return dir }, exec3)
	wire(r3)
	r3.RestorePasswords(func(s dxSource) (string, string, bool) {
		v, ok := store[dxRememberKey(s)]
		return v[0], v[1], ok
	})
	if _, err := r3.Look(id, "browse", ou, false); err != nil || len(exec3.looks) != 1 {
		t.Fatalf("the remembered password was not used: %v %v", err, exec3.looks)
	}
	if v := r3.View(); !v.Sources[0].HasPassword {
		t.Fatal("the view does not say the password is held")
	}

	// The domain refuses it: forgotten here and in the remembered sign-ins.
	exec3.mu.Lock()
	exec3.lookErr = errors.New("The domain refused the account: The user name or password is incorrect.")
	exec3.mu.Unlock()
	if _, err := r3.Look(id, "browse", "OU=Other,DC=corp,DC=example,DC=com", false); err == nil {
		t.Fatal("a refused account read the folder")
	}
	if _, ok := store["directory:ad:corp.example.com"]; ok {
		t.Fatal("a refused password stayed remembered")
	}
	if _, err := r3.Look(id, "browse", ou, true); !errors.As(err, &need) {
		t.Fatalf("after a refusal the tree did not ask for the password again: %v", err)
	}
	if err := r3.Remove(id); err != nil {
		t.Fatal(err)
	}
}

// James on matchc.org: Group Policy showed 2 policies, though OUs had more
// linked. Policies hidden from the reading account come back from the read
// as "Policy {GUID} (not readable)" and a finding says why the list is short.
func TestDirectoryReadSaysWhenPoliciesAreHiddenFromTheAccount(t *testing.T) {
	var ad dxAD
	raw := `{"domainDn":"DC=corp,DC=example,DC=com","readAs":"CORP\\reader","gpoCheck":true,"gpoFoldersRead":true,"gpoFolders":3,"gposHidden":1,
	"gpos":[{"name":"Default Domain Policy","id":"{31B2F340-016D-11D2-945F-00C04FB984F9}","links":["DC=corp,DC=example,DC=com"]},
	{"name":"Policy {AAAAAAAA-0000-0000-0000-000000000001} (not readable)","id":"{AAAAAAAA-0000-0000-0000-000000000001}","hidden":true,"links":"OU=IT,DC=corp,DC=example,DC=com"}]}`
	if err := json.Unmarshal([]byte(raw), &ad); err != nil {
		t.Fatal(err)
	}
	fs := dxFindings(dxResult{Kind: dxKindAD, AD: &ad}, time.Now())
	found := false
	for _, f := range fs {
		if strings.Contains(f.Say, "1 Group Policy objects are linked or have a SYSVOL folder but could not be read with CORP\\reader") {
			found = true
		}
		if strings.Contains(f.Say, "not linked anywhere") {
			t.Fatalf("a hidden policy counted as unlinked: %+v", f)
		}
	}
	if !found {
		t.Fatalf("no finding for hidden policies: %+v", fs)
	}
	ad.GPOsHidden, ad.GPOFoldersRead = 0, false
	fs = dxFindings(dxResult{Kind: dxKindAD, AD: &ad}, time.Now())
	if !strings.Contains(fmt.Sprint(fs), "SYSVOL could not be listed") {
		t.Fatalf("an unlisted SYSVOL did not say the count may be short: %+v", fs)
	}
}

// The tree's right-click menu hands an object over to Windows' own
// consoles; only listed snap-ins open, and only ADUC takes the domain.
func TestDirectoryTreeOpensOnlyWindowsOwnConsoles(t *testing.T) {
	dir := t.TempDir()
	r := newDXRunner(filepath.Join(dir, "s.json"), func() string { return dir }, &dxFakeExec{answer: dxSampleAD})
	id, err := r.Add(dxKindAD, "corp.example.com", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if name, args, err := r.dxConsoleArgs(id, "aduc"); err != nil || name != "Active Directory Users and Computers" || strings.Join(args, " ") != "dsa.msc /domain=corp.example.com" {
		t.Fatalf("aduc: %s %v %v", name, args, err)
	}
	if _, args, err := r.dxConsoleArgs(id, "gpmc"); err != nil || len(args) != 1 || args[0] != "gpmc.msc" {
		t.Fatalf("gpmc: %v %v", args, err)
	}
	for _, bad := range []string{"", "cmd", "..\\x.msc", "regedit"} {
		if _, _, err := r.dxConsoleArgs(id, bad); err == nil {
			t.Fatalf("opened %q", bad)
		}
	}
	if _, _, err := r.dxConsoleArgs("nope", "aduc"); err == nil {
		t.Fatal("opened a console for an unknown source")
	}
}
