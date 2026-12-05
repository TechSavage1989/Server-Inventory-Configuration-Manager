package main

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// The owner's first read of 3.5.8 (2026-12-05) showed only
// `Exception calling "FindAll" with "0" argument(s): "An operations error
// occurred."` with an empty summary.
func TestDirectoryReadErrorsArePlainWithAFix(t *testing.T) {
	raw := `Exception calling "FindAll" with "0" argument(s): "An operations error occurred. "`
	cases := []struct {
		kind, raw, fix, say string
	}{
		{dxKindAD, dxNoBindPrefix + `local|HV-HOST01\Administrator|` + raw, "account", `HV-HOST01\Administrator, a local account`},
		{dxKindAD, dxNoBindPrefix + `current|CORP\admin|` + raw, "account", `treated CORP\admin as not signed in`},
		{dxKindAD, dxNoBindPrefix + `typed|CORP\reader|` + raw, "account", `did not accept CORP\reader`},
		{dxKindAD, raw, "account", "treated this account as not signed in"},
		{dxKindAD, "This computer is not in a domain. Type the domain or a domain controller name.", "account", "not in a domain"},
		{dxKindAD, "The domain refused the account: The user name or password is incorrect.", "account", "account was refused"},
		{dxKindAD, "No domain controller of corp.example.com answered over LDAP (TCP 389): The server is not operational.", "read", "No domain controller"},
		{dxKindExchange, "Connecting to remote server exch01 failed: WinRM cannot process the request.", "account", "did not accept the connection"},
		{dxKindAD, `Exception calling "Something" with "1" argument(s): "odd"`, "read", "Could not read"},
	}
	for _, c := range cases {
		e := dxExplainReadError(c.kind, "corp.example.com", c.raw)
		if e.Fix != c.fix || !strings.Contains(e.Say, c.say) || e.Short == "" || e.Do == "" {
			t.Errorf("%q: got %+v", c.raw, e)
		}
		if strings.Contains(e.Say, "Exception") || strings.Contains(e.Say, dxNoBindPrefix) {
			t.Errorf("raw text in the explanation: %q", e.Say)
		}
	}
	if e := dxExplainReadError(dxKindAD, "x", dxNoBindPrefix+"local|A\\b|"+raw); !strings.Contains(e.Details, "operations error") {
		t.Fatalf("the raw text stays under Details: %+v", e)
	}
}

func TestDirectoryFailedADReadSaysWhatToDo(t *testing.T) {
	dir := t.TempDir()
	exec := &dxFakeExec{answer: dxSampleAD, err: errors.New(dxNoBindPrefix + `local|HV-HOST01\Administrator|Exception calling "FindAll" with "0" argument(s): "An operations error occurred."`)}
	r := newDXRunner(filepath.Join(dir, "s.json"), func() string { return dir }, exec)
	id, _ := r.Add(dxKindAD, "", "", "", "")
	_ = r.Read(id)
	s := dxWaitState(t, r, id, "failed")
	if s.FixAct != "account" || s.Short != "Needs a domain account" || !strings.Contains(s.Message, "local account") || !strings.Contains(s.Details, "operations error") {
		t.Fatalf("got %+v", s.dxSource)
	}
	exec.err = nil
	_ = r.Read(id)
	s = dxWaitState(t, r, id, "done")
	if s.Do != "" || s.FixAct != "" || s.Short != "" || s.Details != "" || s.Summary == "" {
		t.Fatalf("a good read keeps the old failure: %+v", s.dxSource)
	}
}
