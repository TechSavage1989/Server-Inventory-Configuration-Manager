package main

// The directory tree (AGENTS rule 178, 2026-12-05, owner: "AD and group
// policy should have interactive and functional configuration and
// management trees just like the vm discovery platform"; "same with
// exchange"). The tree is drawn by the page from the saved read; an OU or
// container opens its children, and an object its details, through Look,
// which runs Read-Directory.ps1 -Mode Browse or Object with the source's own
// account. Both only read; answers are kept for two minutes so moving around
// the tree does not ask the domain again.

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"
)

const (
	dxLookFor     = 2 * time.Minute
	dxLookTimeout = 90 * time.Second
	dxLookMaxKeep = 400
)

type dxLookCache struct {
	at   time.Time
	data json.RawMessage
}

// dxValidDN accepts a distinguished name the tree may open.
func dxValidDN(dn string) bool {
	if dn == "" || len(dn) > 2048 || strings.ContainsAny(dn, "\r\n\x00") {
		return false
	}
	return strings.Contains(strings.ToUpper(dn), "DC=")
}

// Look reads one container's children (mode "browse") or one object
// ("object") of an Active Directory source.
func (r *dxRunner) Look(id, mode, dn string, refresh bool) (json.RawMessage, error) {
	if mode != "browse" && mode != "object" {
		return nil, errors.New("That is not something the tree can open.")
	}
	if !dxValidDN(dn) {
		return nil, errors.New("That is not a name in the domain.")
	}
	key := id + "|" + mode + "|" + strings.ToLower(dn)
	r.mu.Lock()
	s := r.findLocked(id)
	if s == nil {
		r.mu.Unlock()
		return nil, errors.New("That source is no longer listed.")
	}
	if s.Kind != dxKindAD {
		r.mu.Unlock()
		return nil, errors.New("Only an Active Directory source opens folders this way.")
	}
	if c, ok := r.looks[key]; ok && !refresh && r.now().Sub(c.at) < dxLookFor {
		r.mu.Unlock()
		return c.data, nil
	}
	cred := r.creds[id]
	if s.User != "" && cred.password == "" {
		r.mu.Unlock()
		return nil, &dxNeedPasswordError{User: s.User}
	}
	name, src := s.Name, *s
	r.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), dxLookTimeout)
	defer cancel()
	scriptMode := "Browse"
	if mode == "object" {
		scriptMode = "Object"
	}
	data, err := r.exec.Look(ctx, scriptMode, name, dn, cred.user, cred.password)
	if err != nil {
		if ctx.Err() != nil {
			return nil, errors.New("The domain did not answer within 90 seconds. Try again.")
		}
		e := dxExplainReadError(dxKindAD, name, err.Error())
		r.mu.Lock()
		r.dropRefusedLocked(src, e)
		r.mu.Unlock()
		if src.User != "" && strings.HasPrefix(e.Short, "Account refused") {
			return nil, &userMsg{Say: e.Say, Do: "Type the password for " + src.User + " above the tree, or choose Change account….", Details: e.Details}
		}
		return nil, &userMsg{Say: e.Say, Do: e.Do, Details: e.Details}
	}
	r.mu.Lock()
	if r.looks == nil || len(r.looks) >= dxLookMaxKeep {
		r.looks = map[string]dxLookCache{}
	}
	r.looks[key] = dxLookCache{at: r.now(), data: data}
	r.mu.Unlock()
	return data, nil
}

// forgetLooks drops the tree's answers of one source (after a read, a
// change or a new account).
func (r *dxRunner) forgetLooksLocked(id string) {
	for k := range r.looks {
		if strings.HasPrefix(k, id+"|") {
			delete(r.looks, k)
		}
	}
}

// dxConsoles are the Windows consoles the tree's right-click menu hands an
// object over to: the snap-in file in System32 and whether it takes the
// domain (only Active Directory Users and Computers does, as /domain=).
var dxConsoles = map[string]struct {
	File, Name string
	Domain     bool
}{
	"aduc":  {"dsa.msc", "Active Directory Users and Computers", true},
	"gpmc":  {"gpmc.msc", "Group Policy Management", false},
	"sites": {"dssite.msc", "Active Directory Sites and Services", false},
	"dns":   {"dnsmgmt.msc", "DNS Manager", false},
}

// dxConsoleArgs are mmc.exe's arguments for a console of an Active
// Directory source, or a plain refusal. It only opens the console: what is
// changed there is the administrator's own doing in Windows' own tool.
func (r *dxRunner) dxConsoleArgs(id, tool string) (string, []string, error) {
	c, ok := dxConsoles[tool]
	if !ok {
		return "", nil, errors.New("That console is not one this application opens.")
	}
	r.mu.Lock()
	s := r.findLocked(id)
	var name string
	if s != nil {
		name = s.Name
	}
	r.mu.Unlock()
	if s == nil {
		return "", nil, errors.New("That source is no longer listed.")
	}
	args := []string{c.File}
	if c.Domain && dxDomainNamePattern.MatchString(name) {
		args = append(args, "/domain="+name)
	}
	return c.Name, args, nil
}

var dxDomainNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.\-]{0,252}$`)
