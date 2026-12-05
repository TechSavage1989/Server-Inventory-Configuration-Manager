package main

// Guided fixes for Active Directory and Exchange (AGENTS rule 176,
// 2026-12-05; the owner asked for "configuration" after discovery, the
// coordinator: preview each change and get approval before applying it, keep
// Windows Server 2012 compatibility). A finding that the application can fix
// carries a fix ID; the fix is a small, named change:
//
//   - recyclebin: turn on the Active Directory Recycle Bin (cannot be undone)
//   - gc:<DC>: make a domain controller a global catalog (undo: nogc)
//   - disableusers, disablecomputers: disable picked stale accounts (undo:
//     enableusers, enablecomputers, only the accounts this change disabled)
//   - mountdb:<database>: mount an Exchange database that is not mounted
//
// Every fix runs Set-Directory.ps1 twice: Plan reads what is there now and
// lists each change (target, what, now, after), changing nothing; Apply runs
// only with that exact list, confirmed in rule 55's style with the source's
// name within 30 minutes, reads everything again and changes nothing when the
// list it finds differs. Each applied fix is kept as a record under the
// source's folder (Changes\<time>-<kind>.json) with every value it replaced,
// and the source is read again. Exchange Online is never changed: its
// sign-in asks Microsoft Graph for read permissions only.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	dxFixRecycleBin       = "recyclebin"
	dxFixGC               = "gc"
	dxFixNoGC             = "nogc"
	dxFixDisableUsers     = "disableusers"
	dxFixDisableComputers = "disablecomputers"
	dxFixEnableUsers      = "enableusers"
	dxFixEnableComputers  = "enablecomputers"
	dxFixMountDB          = "mountdb"

	dxFixScriptName = "Set-Directory.ps1"
	dxFixMaxItems   = 200
	dxFixPreviewFor = 30 * time.Minute
	dxFixRecords    = "Changes"
)

var dxFixRecordPattern = regexp.MustCompile(`^[0-9]{8}-[0-9]{6}-[a-z]+(-[0-9]+)?$`)

// dxFixRequest is what Set-Directory.ps1 is asked to do.
type dxFixRequest struct {
	Kind   string   `json:"kind"`
	Target string   `json:"target,omitempty"`
	Items  []string `json:"items,omitempty"`
	Title  string   `json:"title,omitempty"`
}

// dxChange is one change: what it is now and what it becomes.
type dxChange struct {
	Target string `json:"target"`
	What   string `json:"what"`
	Before string `json:"before"`
	After  string `json:"after"`
	OK     bool   `json:"ok,omitempty"`
	Error  string `json:"error,omitempty"`
	// UndoReq is what puts a tree action's change back (rule 180); the
	// script writes it beside each change it can undo.
	UndoReq *dxFixRequest `json:"undoReq,omitempty"`
}

// dxFixReply is the script's answer.
type dxFixReply struct {
	Changes dxList[dxChange] `json:"changes"`
	Met     dxList[string]   `json:"met"`
	Blocks  dxList[string]   `json:"blocks"`
	Applied bool             `json:"applied"`
}

// dxOffer describes a fix to the page.
type dxOffer struct {
	ID           string        `json:"id"`
	Kind         string        `json:"kind"`
	Target       string        `json:"target,omitempty"`
	Button       string        `json:"button"`
	Title        string        `json:"title"`
	Say          string        `json:"say"`
	Undo         string        `json:"undo"`
	Irreversible bool          `json:"irreversible,omitempty"`
	Items        []dxOfferItem `json:"items,omitempty"`
	MaxItems     int           `json:"maxItems,omitempty"`
}

type dxOfferItem struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Detail string `json:"detail,omitempty"`
}

// dxChangeRecord is one applied fix, kept beside the source's reads.
type dxChangeRecord struct {
	Schema    int           `json:"schema"`
	ID        string        `json:"id"`
	Fix       string        `json:"fix"`
	Title     string        `json:"title"`
	Source    string        `json:"source"`
	AppliedAt time.Time     `json:"appliedAt"`
	By        string        `json:"by"`
	Changes   []dxChange    `json:"changes"`
	Undo      *dxFixRequest `json:"undo,omitempty"`
	UndoOf    string        `json:"undoOf,omitempty"`
	UndoneAt  time.Time     `json:"undoneAt,omitempty"`
	UndoneBy  string        `json:"undoneBy,omitempty"`
}

// dxChangeView is a record as the page lists it.
type dxChangeView struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	AppliedAt time.Time  `json:"appliedAt"`
	By        string     `json:"by"`
	Done      int        `json:"done"`
	Failed    int        `json:"failed"`
	CanUndo   bool       `json:"canUndo"`
	Undo      string     `json:"undo,omitempty"`
	UndoneAt  time.Time  `json:"undoneAt,omitempty"`
	Changes   []dxChange `json:"changes"`
}

// dxFixPreview is what the page shows before Apply.
type dxFixPreview struct {
	Fix          string           `json:"fix"`
	Title        string           `json:"title"`
	Changes      dxList[dxChange] `json:"changes"`
	Met          dxList[string]   `json:"met"`
	Blocks       dxList[string]   `json:"blocks"`
	Confirm      string           `json:"confirm"`
	Irreversible bool             `json:"irreversible,omitempty"`
	Undo         string           `json:"undo"`
	At           time.Time        `json:"at"`
}

type dxPending struct {
	fix     string
	record  string
	req     dxFixRequest
	preview dxFixPreview
}

// dxGCCandidate is the writable domain controller, read without error, that
// should become the next global catalog: the PDC emulator first, then by name.
func dxGCCandidate(ad *dxAD) string {
	if ad == nil {
		return ""
	}
	var names []string
	for _, dc := range ad.DCs {
		if dc.RODC || dc.GC || dc.Error != "" || dc.Name == "" {
			continue
		}
		if strings.EqualFold(dc.Name, ad.FSMO["pdc"]) {
			return dc.Name
		}
		names = append(names, dc.Name)
	}
	sort.Strings(names)
	if len(names) > 0 {
		return names[0]
	}
	return ""
}

// dxOffersFor lists every fix this read offers.
func dxOffersFor(r dxResult) []dxOffer {
	var out []dxOffer
	for _, f := range r.Findings {
		if f.Fix == "" {
			continue
		}
		if o, ok := dxOfferFor(r, f.Fix); ok {
			dup := false
			for _, x := range out {
				if x.ID == o.ID {
					dup = true
				}
			}
			if !dup {
				out = append(out, o)
			}
		}
	}
	return out
}

func dxSplitFix(id string) (kind, target string) {
	if i := strings.Index(id, ":"); i >= 0 {
		return id[:i], id[i+1:]
	}
	return id, ""
}

// dxOfferFor describes one fix of a read, or false when this read does not
// offer it.
func dxOfferFor(r dxResult, id string) (dxOffer, bool) {
	kind, target := dxSplitFix(id)
	o := dxOffer{ID: id, Kind: kind, Target: target}
	ad, ex := r.AD, r.Exchange
	switch kind {
	case dxFixRecycleBin:
		if ad == nil || ad.RecycleBin || ad.ForestLevel < 4 {
			return o, false
		}
		o.Button = "Turn on the Recycle Bin…"
		o.Title = "Turn on the Active Directory Recycle Bin"
		o.Say = "Turns on the Recycle Bin for the forest " + ad.Forest + " on its domain naming master, so deleted users, groups and computers can be brought back with all their attributes for the deleted object lifetime (180 days by default)."
		o.Undo = "The Recycle Bin cannot be turned off again; Microsoft recommends it for every forest. Objects deleted before it was on cannot be brought back with it."
		o.Irreversible = true
	case dxFixGC:
		if ad == nil || target == "" {
			return o, false
		}
		found := false
		for _, dc := range ad.DCs {
			if strings.EqualFold(dc.Name, target) && !dc.GC && !dc.RODC && dc.Error == "" {
				found, target = true, dc.Name
			}
		}
		if !found {
			return o, false
		}
		o.Target, o.ID = target, kind+":"+target
		o.Button = "Make " + target + " a global catalog…"
		o.Title = "Make " + target + " a global catalog"
		o.Say = "Sets the global catalog option on " + target + "'s NTDS Settings. It then copies a partial replica of every domain in the forest, which can take a while in a large forest and uses some disk space and network."
		o.Undo = "Can be undone from Changes made, which turns the option off again."
	case dxFixDisableUsers, dxFixDisableComputers:
		if ad == nil {
			return o, false
		}
		users := kind == dxFixDisableUsers
		list := ad.StaleComputers
		if users {
			list = ad.StaleUsers
		}
		for _, a := range list {
			key := a.Account
			label := a.Name
			if !users {
				key = a.Name
			}
			if key == "" {
				continue
			}
			if label == "" || strings.EqualFold(label, key) {
				label = key
			} else {
				label = label + " (" + key + ")"
			}
			detail := "Never signed in"
			if t, ok := dxParseTime(a.LastLogon); ok {
				detail = "Last signed in " + t.Local().Format("2006-01-02")
			}
			if a.OS != "" {
				detail += ", " + a.OS
			}
			o.Items = append(o.Items, dxOfferItem{Key: key, Label: label, Detail: detail})
		}
		if len(o.Items) == 0 {
			return o, false
		}
		o.MaxItems = dxFixMaxItems
		what := "computer accounts"
		if users {
			what = "user accounts"
		}
		o.Button = "Disable stale " + what + "…"
		o.Title = "Disable stale " + what
		o.Say = "Disables only the " + what + " you tick, which have not signed in for " + fmt.Sprint(dxStaleDays) + " days. Nothing is deleted or moved: group memberships, passwords and attributes stay as they are."
		o.Undo = "Can be undone from Changes made, which enables again only the accounts this change disabled."
	case dxFixMountDB:
		if ex == nil || target == "" {
			return o, false
		}
		found := false
		for _, d := range ex.Databases {
			if strings.EqualFold(d.Name, target) && !d.Mounted {
				found, target = true, d.Name
			}
		}
		if !found {
			return o, false
		}
		o.Target, o.ID = target, kind+":"+target
		o.Button = "Mount " + target + "…"
		o.Title = "Mount the database " + target
		o.Say = "Mounts " + target + " with Exchange's own Mount-Database, so its mailboxes can be used again. If it dismounted because its disk is full or its logs are damaged, Exchange refuses and says why; nothing else is changed."
		o.Undo = "Nothing to undo: dismounting again would stop its mailboxes. Check the Application log for why it dismounted."
	default:
		return o, false
	}
	return o, true
}

// dxRequestFor builds the script request for an offered fix and the picked
// items, refusing items the read did not offer.
func dxRequestFor(o dxOffer, items []string) (dxFixRequest, error) {
	req := dxFixRequest{Kind: o.Kind, Target: o.Target}
	if len(o.Items) == 0 {
		return req, nil
	}
	offered := map[string]string{}
	for _, it := range o.Items {
		offered[strings.ToLower(it.Key)] = it.Key
	}
	seen := map[string]bool{}
	for _, it := range items {
		key, ok := offered[strings.ToLower(strings.TrimSpace(it))]
		if !ok {
			return req, errors.New("Tick only accounts from the list; " + strings.TrimSpace(it) + " is not one of them.")
		}
		if !seen[strings.ToLower(key)] {
			seen[strings.ToLower(key)] = true
			req.Items = append(req.Items, key)
		}
	}
	if len(req.Items) == 0 {
		return req, errors.New("Tick the accounts to disable first.")
	}
	if len(req.Items) > dxFixMaxItems {
		return req, fmt.Errorf("Tick at most %d accounts at a time.", dxFixMaxItems)
	}
	return req, nil
}

// dxUndoFor is the change that puts a record back, or nil.
func dxUndoFor(fixKind string, changes []dxChange) *dxFixRequest {
	if dxManageKind(fixKind) {
		return dxUndoFromChanges(changes)
	}
	var done []string
	for _, c := range changes {
		if c.OK {
			done = append(done, c.Target)
		}
	}
	if len(done) == 0 {
		return nil
	}
	switch fixKind {
	case dxFixDisableUsers:
		return &dxFixRequest{Kind: dxFixEnableUsers, Items: done}
	case dxFixDisableComputers:
		return &dxFixRequest{Kind: dxFixEnableComputers, Items: done}
	case dxFixGC:
		return &dxFixRequest{Kind: dxFixNoGC, Target: done[0]}
	}
	return nil
}

func dxUndoTitle(req *dxFixRequest) string {
	if req == nil {
		return ""
	}
	if req.Title != "" {
		return req.Title
	}
	switch req.Kind {
	case dxFixEnableUsers:
		return fmt.Sprintf("Enable the %d user accounts again", len(req.Items))
	case dxFixEnableComputers:
		return fmt.Sprintf("Enable the %d computer accounts again", len(req.Items))
	case dxFixNoGC:
		return "Turn the global catalog off on " + req.Target + " again"
	}
	return ""
}

// dxSameChanges says whether two change lists are the same changes.
func dxSameChanges(a, b []dxChange) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Target != b[i].Target || a[i].What != b[i].What || a[i].Before != b[i].Before || a[i].After != b[i].After {
			return false
		}
	}
	return true
}

func dxPlainChanges(list []dxChange) []dxChange {
	out := make([]dxChange, 0, len(list))
	for _, c := range list {
		out = append(out, dxChange{Target: c.Target, What: c.What, Before: c.Before, After: c.After})
	}
	return out
}

// ------------------------------------------------------------- runner ----

func (r *dxRunner) recordsFolder(id string) (string, dxSource, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.findLocked(id)
	if s == nil {
		return "", dxSource{}, errors.New("That source is no longer listed.")
	}
	if s.Folder == "" {
		return "", *s, errors.New("That source has not been read yet. Read it first.")
	}
	return filepath.Join(s.Folder, dxFixRecords), *s, nil
}

// Changes lists the fixes applied to a source, newest first.
func (r *dxRunner) Changes(id string) []dxChangeView {
	folder, _, err := r.recordsFolder(id)
	if err != nil {
		return []dxChangeView{}
	}
	entries, _ := os.ReadDir(folder)
	out := []dxChangeView{}
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".json")
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") || !dxFixRecordPattern.MatchString(name) {
			continue
		}
		rec, err := dxLoadRecord(filepath.Join(folder, e.Name()))
		if err != nil {
			continue
		}
		v := dxChangeView{ID: name, Title: rec.Title, AppliedAt: rec.AppliedAt, By: rec.By, UndoneAt: rec.UndoneAt, Changes: rec.Changes}
		for _, c := range rec.Changes {
			if c.OK {
				v.Done++
			} else {
				v.Failed++
			}
		}
		v.CanUndo = rec.Undo != nil && rec.UndoneAt.IsZero()
		v.Undo = dxUndoTitle(rec.Undo)
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out
}

func dxLoadRecord(path string) (dxChangeRecord, error) {
	var rec dxChangeRecord
	data, err := os.ReadFile(path)
	if err != nil {
		return rec, errors.New("That change record was not found. It may have been moved or deleted.")
	}
	if err := json.Unmarshal(data, &rec); err != nil || rec.Schema != 1 {
		return rec, errors.New("That change record could not be opened.")
	}
	return rec, nil
}

func dxWriteRecord(path string, rec dxChangeRecord, fresh bool) error {
	data, err := json.MarshalIndent(rec, "", " ")
	if err != nil {
		return err
	}
	if fresh {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err != nil {
			return err
		}
		if _, err := f.Write(data); err != nil {
			f.Close()
			return err
		}
		return f.Close()
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// fixTarget resolves a fix ID (or undo:<record>) to its request and title.
func (r *dxRunner) fixTarget(id, fix string, items []string) (dxFixRequest, dxFixPreview, string, error) {
	pv := dxFixPreview{Fix: fix}
	if strings.HasPrefix(fix, "undo:") {
		name := strings.TrimPrefix(fix, "undo:")
		if !dxFixRecordPattern.MatchString(name) {
			return dxFixRequest{}, pv, "", errors.New("That change record is not known.")
		}
		folder, _, err := r.recordsFolder(id)
		if err != nil {
			return dxFixRequest{}, pv, "", err
		}
		rec, err := dxLoadRecord(filepath.Join(folder, name+".json"))
		if err != nil {
			return dxFixRequest{}, pv, "", err
		}
		if rec.Undo == nil {
			return dxFixRequest{}, pv, "", errors.New("That change cannot be undone here.")
		}
		if err := dxCheckUndoRequest(*rec.Undo); err != nil {
			return dxFixRequest{}, pv, "", err
		}
		if !rec.UndoneAt.IsZero() {
			return dxFixRequest{}, pv, "", errors.New("That change was already undone.")
		}
		pv.Title = dxUndoTitle(rec.Undo)
		pv.Undo = "This only puts back what that change did; it can be done again from the findings."
		return *rec.Undo, pv, name, nil
	}
	res, err := r.Result(id)
	if err != nil {
		return dxFixRequest{}, pv, "", err
	}
	if k, _ := dxSplitFix(fix); dxManageKind(k) {
		o, req, err := dxManageOffer(res, fix, items)
		if err != nil {
			return req, pv, "", err
		}
		pv.Title, pv.Undo, pv.Irreversible = o.Title, o.Undo, o.Irreversible
		return req, pv, "", nil
	}
	res.Findings = dxFindings(res, res.ReadAt)
	o, ok := dxOfferFor(res, fix)
	if !ok {
		return dxFixRequest{}, pv, "", errors.New("The last read does not offer that fix any more. Read the source again.")
	}
	found := false
	for _, f := range res.Findings {
		if strings.EqualFold(f.Fix, o.ID) {
			found = true
		}
	}
	if !found {
		return dxFixRequest{}, pv, "", errors.New("The last read does not offer that fix any more. Read the source again.")
	}
	req, err := dxRequestFor(o, items)
	if err != nil {
		return req, pv, "", err
	}
	pv.Fix, pv.Title, pv.Undo, pv.Irreversible = o.ID, o.Title, o.Undo, o.Irreversible
	return req, pv, "", nil
}

// FixPreview asks the domain or Exchange what a fix would change now, and
// keeps that list for Apply. It changes nothing.
func (r *dxRunner) FixPreview(id, fix string, items []string) (dxFixPreview, error) {
	req, pv, record, err := r.fixTarget(id, fix, items)
	if err != nil {
		return pv, err
	}
	r.mu.Lock()
	s := r.findLocked(id)
	if s == nil {
		r.mu.Unlock()
		return pv, errors.New("That source is no longer listed.")
	}
	if s.Kind == dxKindOnline {
		r.mu.Unlock()
		return pv, errors.New("Exchange Online is only read: its sign-in asks for read permissions only.")
	}
	if r.running[id] != nil {
		r.mu.Unlock()
		return pv, errors.New("That source is being read or changed now. Wait for it to finish.")
	}
	if s.User != "" {
		if c, ok := r.creds[id]; !ok || c.password == "" {
			r.mu.Unlock()
			return pv, errors.New("Type the password for " + s.User + " again with Change account: passwords are kept only while the application is open.")
		}
	}
	src, cred := *s, r.creds[id]
	r.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	reply, err := r.exec.Fix(ctx, src.Kind, src.Name, cred.user, cred.password, req, false, nil, func(string) {})
	cred = dxCred{}
	if err != nil {
		return pv, err
	}
	pv.Changes, pv.Met, pv.Blocks = dxPlainChanges(reply.Changes), nonNilStrings(reply.Met), nonNilStrings(reply.Blocks)
	pv.Confirm = dxDisplayName(src)
	pv.At = r.now().UTC()
	r.mu.Lock()
	if r.pending == nil {
		r.pending = map[string]*dxPending{}
	}
	r.pending[id] = &dxPending{fix: pv.Fix, record: record, req: req, preview: pv}
	r.mu.Unlock()
	return pv, nil
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// FixApply applies the previewed fix after its confirmation. It runs in the
// background; the source shows "Changing" until it ends, and is read again.
func (r *dxRunner) FixApply(id, fix, confirm string) error {
	r.mu.Lock()
	s := r.findLocked(id)
	if s == nil {
		r.mu.Unlock()
		return errors.New("That source is no longer listed.")
	}
	p := r.pending[id]
	if p == nil || p.fix != fix {
		r.mu.Unlock()
		return errors.New("Preview the changes first.")
	}
	if r.now().Sub(p.preview.At) > dxFixPreviewFor {
		delete(r.pending, id)
		r.mu.Unlock()
		return errors.New("The preview is more than 30 minutes old. Preview the changes again.")
	}
	if len(p.preview.Blocks) > 0 {
		r.mu.Unlock()
		return errors.New("The preview found something that stops this change: " + p.preview.Blocks[0])
	}
	if len(p.preview.Changes) == 0 {
		r.mu.Unlock()
		return errors.New("Nothing needs changing: everything is already as this fix would make it.")
	}
	if want := dxDisplayName(*s); !strings.EqualFold(strings.TrimSpace(confirm), want) {
		r.mu.Unlock()
		return errors.New("Confirm with the name " + want + ".")
	}
	if r.running[id] != nil {
		r.mu.Unlock()
		return errors.New("That source is being read or changed now. Wait for it to finish.")
	}
	if s.User != "" {
		if c, ok := r.creds[id]; !ok || c.password == "" {
			r.mu.Unlock()
			return errors.New("Type the password for " + s.User + " again with Change account: passwords are kept only while the application is open.")
		}
	}
	delete(r.pending, id)
	ctx, cancel := context.WithCancel(context.Background())
	run := &dxRunning{cancel: cancel, step: "change", started: r.now().UTC(), fixing: true}
	r.running[id] = run
	src, cred := *s, r.creds[id]
	s.State, s.Message = "fixing", ""
	r.saveLocked()
	r.mu.Unlock()
	go r.applyOne(ctx, src, cred, run, *p)
	return nil
}

func (r *dxRunner) applyOne(ctx context.Context, src dxSource, cred dxCred, run *dxRunning, p dxPending) {
	defer run.cancel()
	by := cred.user
	if by == "" {
		if r.account != nil {
			by = r.account()
		}
		if by == "" {
			by = "this computer's Windows account"
		}
	}
	line := func(text string) {
		if strings.HasPrefix(text, "@@DX@@") {
			var q struct {
				Step    string `json:"step"`
				Percent int    `json:"percent"`
			}
			if json.Unmarshal([]byte(text[6:]), &q) == nil {
				r.progress(run, q.Step, q.Percent)
			}
		}
	}
	reply, err := r.exec.Fix(ctx, src.Kind, src.Name, cred.user, cred.password, p.req, true, p.preview.Changes, line)
	cred = dxCred{}
	message := ""
	failed := 0
	if err == nil && !reply.Applied {
		err = errors.New("The domain or Exchange answered without making the change.")
	}
	if err == nil {
		for _, c := range reply.Changes {
			if !c.OK {
				failed++
			}
		}
		folder := filepath.Join(src.Folder, dxFixRecords)
		rec := dxChangeRecord{Schema: 1, Fix: p.fix, Title: p.preview.Title, Source: dxDisplayName(src), AppliedAt: r.now().UTC(), By: by, Changes: reply.Changes, UndoOf: p.record}
		kind, _ := dxSplitFix(p.fix)
		if p.record == "" {
			rec.Undo = dxUndoFor(kind, reply.Changes)
			if rec.Undo != nil && rec.Undo.Title == "" && dxManageKind(kind) {
				rec.Undo.Title = "Put back: " + p.preview.Title
			}
		}
		werr := os.MkdirAll(folder, 0755)
		if werr == nil {
			base := rec.AppliedAt.Local().Format("20060102-150405") + "-" + p.req.Kind
			name := base
			for i := 2; i < 100; i++ {
				if _, e := os.Stat(filepath.Join(folder, name+".json")); errors.Is(e, os.ErrNotExist) {
					break
				}
				name = fmt.Sprintf("%s-%d", base, i)
			}
			rec.ID = name
			werr = dxWriteRecord(filepath.Join(folder, name+".json"), rec, true)
		}
		if p.record != "" {
			path := filepath.Join(folder, p.record+".json")
			if old, e := dxLoadRecord(path); e == nil {
				old.UndoneAt, old.UndoneBy = rec.AppliedAt, by
				_ = dxWriteRecord(path, old, false)
			}
		}
		done := len(reply.Changes) - failed
		message = fmt.Sprintf("%s: %d of %d changes made.", p.preview.Title, done, len(reply.Changes))
		if failed > 0 {
			for _, c := range reply.Changes {
				if !c.OK {
					message += " " + c.Target + ": " + c.Error
					break
				}
			}
		}
		if werr != nil {
			message += " The record of this change could not be saved: " + werr.Error()
		}
		r.logf("Directory: %s on %s by %s: %d made, %d failed.", p.preview.Title, dxDisplayName(src), by, done, failed)
	}
	r.mu.Lock()
	delete(r.running, src.ID)
	if s := r.findLocked(src.ID); s != nil {
		if err != nil {
			s.State, s.Message = "failed", dxCut("The change was not made: "+err.Error())
			r.logf("Directory: %s on %s failed: %s", p.preview.Title, dxDisplayName(src), err.Error())
		} else {
			s.State, s.Message = "done", dxCut(message)
		}
		r.saveLocked()
	}
	r.mu.Unlock()
	if err == nil {
		r.mu.Lock()
		if r.fixNote == nil {
			r.fixNote = map[string]string{}
		}
		r.fixNote[src.ID] = dxCut(message)
		r.forgetLooksLocked(src.ID)
		r.mu.Unlock()
		if e := r.Read(src.ID); e != nil {
			r.mu.Lock()
			delete(r.fixNote, src.ID)
			if s := r.findLocked(src.ID); s != nil {
				s.Message = dxCut(message + " Read it again to see the result: " + e.Error())
				r.saveLocked()
			}
			r.mu.Unlock()
		}
	}
}

// FixBusy says whether a change runs now (closing and update install wait).
func (r *dxRunner) FixBusy() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, run := range r.running {
		if run.fixing {
			return true
		}
	}
	return false
}
