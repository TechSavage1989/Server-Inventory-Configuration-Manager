//go:build windows

package main

// Backups and identity (backupcov.go, acronis.go): the Windows side.
// /api/backups serves the coverage and identity map of every migrated VM;
// connect signs in to Acronis with an API client (the secret goes to Windows
// Credential Manager when Keep is ticked, otherwise it stays in memory until
// Forget or exit); fix adds one new VM to one plan after approval; rmm reads
// an RMM device export. The scheduler runs each next-morning first-backup
// check while the application is open, and the check source lets the shared
// check engine read the same facts. None of it is a critical operation:
// reading changes nothing here, and the one fix changes only Acronis.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	bcCredKind = "Acronis"
	// bcSnapshotFresh is how long a read serves the check engine and the
	// scheduler before they read again.
	bcSnapshotFresh = 10 * time.Minute
	bcTick          = 10 * time.Minute
	bcReadLimit     = 15 * time.Minute
)

type bcSettings struct {
	Server     string `json:"server,omitempty"`
	ClientID   string `json:"clientId,omitempty"`
	Thumbprint string `json:"thumbprint,omitempty"`
	// Kept is true when the secret is in Windows Credential Manager.
	Kept bool `json:"kept,omitempty"`
}

type bcRMMFile struct {
	File       string     `json:"file"`
	ImportedAt time.Time  `json:"importedAt"`
	Columns    []string   `json:"columns"`
	Warning    string     `json:"warning,omitempty"`
	Devices    []idDevice `json:"devices"`
}

type bcRuntime struct {
	mu        sync.Mutex
	started   bool
	root      string
	settings  bcSettings
	secret    string
	snapshot  *acSnapshot
	reading   bool
	readErr   string
	cert      *vmCertificateError
	vms       map[string]bcVM
	firstRuns []bcFirstRun
	rmm       *bcRMMFile
	fixing    bool
	fixNote   string
	readMu    sync.Mutex
}

var bcRT bcRuntime

func bcWriteJSON(path string, value interface{}) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", raw, 0600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

func bcReadJSON(path string, value interface{}) {
	if raw, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(raw, value)
	}
}

func (r *bcRuntime) path(name string) string {
	if name == "acronis.json" {
		return filepath.Join(r.root, "Settings", name)
	}
	return filepath.Join(r.root, "Backups", name)
}

// startBackups loads what was saved and starts the first-backup scheduler.
func (a *application) startBackups() {
	r := &bcRT
	r.mu.Lock()
	if r.started || a.update.appDataRoot == "" {
		r.mu.Unlock()
		return
	}
	r.started = true
	r.root = a.update.appDataRoot
	bcReadJSON(r.path("acronis.json"), &r.settings)
	r.vms = map[string]bcVM{}
	bcReadJSON(r.path("vms.json"), &r.vms)
	bcReadJSON(r.path("first-backup.json"), &r.firstRuns)
	var rmm bcRMMFile
	bcReadJSON(r.path("rmm-devices.json"), &rmm)
	if len(rmm.Devices) > 0 {
		r.rmm = &rmm
	}
	r.mu.Unlock()
	hvRegisterCheckSource(bcCheckSource, func(ctx context.Context, _ hvBuildPlan) (any, error) {
		return a.bcSourceView(ctx)
	})
	go func() {
		time.Sleep(time.Minute)
		for {
			a.bcRunDueChecks()
			time.Sleep(bcTick)
		}
	}()
}

// bcCollectVMs refreshes the migrated VMs from the cutover records and the
// open inventories. A VM's addresses and identity are kept from an earlier
// look when no inventory holds it now. Rolled-back cutovers are left out.
func (a *application) bcCollectVMs() []bcVM {
	a.mu.Lock()
	a.rbStoreLocked()
	records := append([]rbRecord{}, a.rollback.list...)
	found := map[string]*vmMachine{}
	for _, rec := range records {
		if rec.Source.VMID == "" {
			continue
		}
		inventory := a.vmware.inventoryFor(rec.Source.Server)
		if inventory == nil {
			inventory = a.vmware.inventoryHolding(rec.Source.VMID)
		}
		if inventory == nil {
			continue
		}
		for index := range inventory.VMs {
			if inventory.VMs[index].ID == rec.Source.VMID {
				vm := inventory.VMs[index]
				found[rec.ID] = &vm
				break
			}
		}
	}
	a.mu.Unlock()
	r := &bcRT
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []bcVM{}
	changed := false
	for _, rec := range records {
		if rec.State == rbStateDone || rec.New.Name == "" {
			continue
		}
		v := bcVMFromRecord(rec, found[rec.ID])
		if old, ok := r.vms[rec.ID]; ok && found[rec.ID] == nil {
			v.Hostname, v.IPs, v.MACs, v.BIOSUUID, v.BIOSSerial = old.Hostname, old.IPs, old.MACs, old.BIOSUUID, old.BIOSSerial
		}
		if old, ok := r.vms[rec.ID]; !ok || !bcSameVM(old, v) {
			r.vms[rec.ID] = v
			changed = true
		}
		out = append(out, v)
	}
	if changed && r.root != "" {
		_ = bcWriteJSON(r.path("vms.json"), r.vms)
	}
	if list, scheduled := bcScheduleFirstRuns(r.firstRuns, out, time.Local); scheduled {
		r.firstRuns = list
		if r.root != "" {
			_ = bcWriteJSON(r.path("first-backup.json"), r.firstRuns)
		}
	}
	return out
}

func bcSameVM(a, b bcVM) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

// bcConnectionLocked is the connection to read with; the secret comes from
// memory, else from Credential Manager.
func (r *bcRuntime) connectionLocked() (acConnection, error) {
	if r.settings.Server == "" || r.settings.ClientID == "" {
		return acConnection{}, errors.New("not set up")
	}
	secret := r.secret
	if secret == "" && r.settings.Kept {
		_, stored, found, err := credLoad(bcCredKind, r.settings.Server+"/"+r.settings.ClientID)
		if err != nil {
			return acConnection{}, err
		}
		if !found {
			return acConnection{}, errors.New("the saved Acronis secret is no longer in Windows Credential Manager; sign in again")
		}
		secret = stored
	}
	if secret == "" {
		return acConnection{}, errors.New("sign in to Acronis again (the secret was kept only until the application closed)")
	}
	return acConnection{Server: r.settings.Server, ClientID: r.settings.ClientID, Secret: secret, Thumbprint: r.settings.Thumbprint}, nil
}

// bcRead reads Acronis once (one read at a time) and keeps the snapshot.
func (a *application) bcRead(ctx context.Context, conn acConnection) (*acSnapshot, error) {
	r := &bcRT
	r.readMu.Lock()
	defer r.readMu.Unlock()
	r.mu.Lock()
	r.reading, r.readErr, r.cert = true, "", nil
	r.mu.Unlock()
	client, err := newACClient(conn)
	var snap *acSnapshot
	if err == nil {
		ctx, cancel := context.WithTimeout(ctx, bcReadLimit)
		snap, err = client.Snapshot(ctx)
		cancel()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reading = false
	if err != nil {
		var cert *vmCertificateError
		if errors.As(err, &cert) {
			r.cert = cert
			r.readErr = "Windows does not trust the certificate of " + conn.Server + ". Check its thumbprint and trust it to go on."
		} else {
			r.readErr = err.Error()
		}
		return nil, errors.New(r.readErr)
	}
	r.snapshot = snap
	return snap, nil
}

// bcFresh returns a snapshot no older than bcSnapshotFresh, reading again
// when needed.
func (a *application) bcFresh(ctx context.Context) (*acSnapshot, error) {
	r := &bcRT
	r.mu.Lock()
	snap := r.snapshot
	conn, err := r.connectionLocked()
	r.mu.Unlock()
	if snap != nil && time.Since(snap.ReadAt) < bcSnapshotFresh {
		return snap, nil
	}
	if err != nil {
		return nil, err
	}
	return a.bcRead(ctx, conn)
}

func (a *application) bcSourceView(ctx context.Context) (*bcSourceView, error) {
	snap, err := a.bcFresh(ctx)
	if err != nil {
		return nil, err
	}
	vms := a.bcCollectVMs()
	now := time.Now()
	r := &bcRT
	r.mu.Lock()
	var devices []idDevice
	if r.rmm != nil {
		devices = r.rmm.Devices
	}
	runs := append([]bcFirstRun{}, r.firstRuns...)
	r.mu.Unlock()
	return &bcSourceView{Coverage: bcCoverageAll(snap, vms, now), Identity: idMapAll(snap, devices, vms, now), FirstRuns: runs}, nil
}

// bcRunDueChecks runs every first-backup check that is due and not yet
// judged, reading Acronis once for all of them.
func (a *application) bcRunDueChecks() {
	vms := a.bcCollectVMs()
	r := &bcRT
	now := time.Now()
	r.mu.Lock()
	due := false
	for _, f := range r.firstRuns {
		if f.Result == nil && !now.Before(f.Due) {
			due = true
		}
	}
	r.mu.Unlock()
	if !due {
		return
	}
	snap, err := a.bcFresh(context.Background())
	if err != nil {
		a.vmwareLog("Backups: the first-backup checks that are due could not read Acronis: %s", err.Error())
		return
	}
	rows := map[string]bcRow{}
	for _, row := range bcCoverageAll(snap, vms, now) {
		rows[row.VM.Key] = row
	}
	r.mu.Lock()
	for index := range r.firstRuns {
		f := &r.firstRuns[index]
		row, ok := rows[f.Key]
		if f.Result != nil || now.Before(f.Due) || !ok {
			continue
		}
		result := bcFirstRunResult(row, now)
		f.Result, f.CheckedAt = &result, now
		line := fmt.Sprintf("First backup after the cutover: %s, %s", strings.ToUpper(result.Status), result.Actual)
		go a.vmLogFiles().Write(f.Name, line)
		go a.vmwareLog("Backups: %s %s", f.Name, line)
	}
	if r.root != "" {
		_ = bcWriteJSON(r.path("first-backup.json"), r.firstRuns)
	}
	r.mu.Unlock()
}

type bcStateView struct {
	OK          bool                `json:"ok"`
	Settings    bcSettings          `json:"settings"`
	SignedIn    bool                `json:"signedIn"`
	Reading     bool                `json:"reading"`
	Error       string              `json:"error,omitempty"`
	Certificate *vmCertificateError `json:"certificate,omitempty"`
	ReadAt      time.Time           `json:"readAt,omitempty"`
	Warnings    []string            `json:"warnings,omitempty"`
	Counts      map[string]int      `json:"counts"`
	Coverage    []bcRow             `json:"coverage"`
	Identity    []idRow             `json:"identity"`
	FirstRuns   []bcFirstRun        `json:"firstRuns"`
	RMM         *bcRMMFile          `json:"rmm,omitempty"`
	Fixing      bool                `json:"fixing"`
	FixNote     string              `json:"fixNote,omitempty"`
}

func (a *application) bcState() bcStateView {
	vms := a.bcCollectVMs()
	r := &bcRT
	r.mu.Lock()
	defer r.mu.Unlock()
	view := bcStateView{OK: true, Settings: r.settings, SignedIn: r.secret != "" || r.settings.Kept, Reading: r.reading, Error: r.readErr, Certificate: r.cert, Counts: map[string]int{"vms": len(vms)}, Coverage: []bcRow{}, Identity: []idRow{}, FirstRuns: append([]bcFirstRun{}, r.firstRuns...), Fixing: r.fixing, FixNote: r.fixNote}
	var devices []idDevice
	if r.rmm != nil {
		devices = r.rmm.Devices
		summary := *r.rmm
		summary.Devices = nil
		view.RMM = &summary
		view.Counts["rmmDevices"] = len(devices)
	}
	snap := r.snapshot
	if snap == nil && len(devices) > 0 {
		snap = &acSnapshot{Statuses: map[string]acStatus{}}
	}
	if snap != nil {
		now := time.Now()
		if r.snapshot != nil {
			view.ReadAt, view.Warnings = snap.ReadAt, snap.Warnings
			view.Coverage = bcCoverageAll(snap, vms, now)
			view.Counts["resources"], view.Counts["plans"] = len(snap.Resources), len(snap.Plans)
		}
		view.Identity = idMapAll(snap, devices, vms, now)
	}
	return view
}

func (a *application) handleBackups(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	fail := func(status int, message string) {
		writeJSON(response, status, map[string]any{"ok": false, "error": message})
	}
	r := &bcRT
	switch strings.TrimPrefix(request.URL.Path, "/api/backups") {
	case "", "/":
		if request.Method != http.MethodGet {
			fail(http.StatusMethodNotAllowed, "Use GET.")
			return
		}
		writeJSON(response, http.StatusOK, a.bcState())
	case "/connect":
		var input struct {
			Server     string `json:"server"`
			ClientID   string `json:"clientId"`
			Secret     string `json:"secret"`
			Thumbprint string `json:"thumbprint"`
			Keep       bool   `json:"keep"`
		}
		if !decodeVMwareRequest(response, request, &input) {
			return
		}
		r.mu.Lock()
		if input.Secret == "" && strings.EqualFold(input.Server, r.settings.Server) && input.ClientID == r.settings.ClientID {
			if conn, err := r.connectionLocked(); err == nil {
				input.Secret = conn.Secret
			}
		}
		r.mu.Unlock()
		conn := acConnection{Server: strings.TrimSpace(input.Server), ClientID: strings.TrimSpace(input.ClientID), Secret: input.Secret, Thumbprint: vmNormalizeThumbprint(input.Thumbprint)}
		if err := acCheckConnection(conn); err != nil {
			fail(http.StatusBadRequest, err.Error())
			return
		}
		base, _ := acCleanServer(conn.Server)
		conn.Server = "https://" + base.Host
		r.mu.Lock()
		if r.reading {
			r.mu.Unlock()
			fail(http.StatusConflict, "Acronis is being read. Wait for it to finish.")
			return
		}
		r.reading = true
		r.mu.Unlock()
		go func() {
			r.mu.Lock()
			r.reading = false
			r.mu.Unlock()
			if _, err := a.bcRead(context.Background(), conn); err != nil {
				return
			}
			r.mu.Lock()
			defer r.mu.Unlock()
			previous := r.settings
			r.settings = bcSettings{Server: conn.Server, ClientID: conn.ClientID, Thumbprint: conn.Thumbprint}
			r.secret = conn.Secret
			key := conn.Server + "/" + conn.ClientID
			if input.Keep {
				if err := credSave(bcCredKind, key, conn.ClientID, conn.Secret); err != nil {
					r.readErr = "Signed in, but " + err.Error() + ". The secret is kept only until the application closes."
				} else {
					r.settings.Kept = true
				}
			} else {
				_ = credDelete(bcCredKind, key)
			}
			if previous.Kept && !strings.EqualFold(previous.Server+"/"+previous.ClientID, key) {
				_ = credDelete(bcCredKind, previous.Server+"/"+previous.ClientID)
			}
			_ = bcWriteJSON(r.path("acronis.json"), r.settings)
			go a.vmwareLog("Backups: read Acronis at %s with API client %s", conn.Server, conn.ClientID)
		}()
		writeJSON(response, http.StatusOK, map[string]any{"ok": true})
	case "/refresh":
		if !decodeVMwareRequest(response, request, nil) {
			return
		}
		r.mu.Lock()
		conn, err := r.connectionLocked()
		reading := r.reading
		r.mu.Unlock()
		if err != nil {
			fail(http.StatusBadRequest, err.Error())
			return
		}
		if reading {
			fail(http.StatusConflict, "Acronis is being read. Wait for it to finish.")
			return
		}
		go a.bcRead(context.Background(), conn)
		writeJSON(response, http.StatusOK, map[string]any{"ok": true})
	case "/forget":
		if !decodeVMwareRequest(response, request, nil) {
			return
		}
		r.mu.Lock()
		if r.settings.Server != "" {
			_ = credDelete(bcCredKind, r.settings.Server+"/"+r.settings.ClientID)
		}
		r.settings, r.secret, r.snapshot, r.readErr, r.cert = bcSettings{}, "", nil, "", nil
		_ = os.Remove(r.path("acronis.json"))
		r.mu.Unlock()
		writeJSON(response, http.StatusOK, map[string]any{"ok": true})
	case "/fix":
		var input struct {
			Key        string `json:"key"`
			PlanID     string `json:"planId"`
			ResourceID string `json:"resourceId"`
			Confirm    string `json:"confirm"`
			Hash       string `json:"hash"`
			Target     string `json:"target"`
		}
		if !decodeVMwareRequest(response, request, &input) {
			return
		}
		a.bcFix(response, input.Key, input.Target, input.PlanID, input.ResourceID, input.Confirm, input.Hash)
	case "/rmm":
		var input struct {
			Path  string `json:"path"`
			Clear bool   `json:"clear"`
		}
		if !decodeVMwareRequest(response, request, &input) {
			return
		}
		if input.Clear {
			r.mu.Lock()
			r.rmm = nil
			_ = os.Remove(r.path("rmm-devices.json"))
			r.mu.Unlock()
			writeJSON(response, http.StatusOK, map[string]any{"ok": true})
			return
		}
		path := strings.TrimSpace(input.Path)
		if path == "" || !filepath.IsAbs(path) {
			fail(http.StatusBadRequest, "Choose the RMM's device export (a CSV file).")
			return
		}
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			fail(http.StatusBadRequest, "That file could not be opened.")
			return
		}
		if info.Size() > 64<<20 {
			fail(http.StatusBadRequest, "That file is larger than 64 MB; export only the devices of this customer.")
			return
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			fail(http.StatusBadRequest, "That file could not be read: "+err.Error())
			return
		}
		devices, columns, err := rmmParse(raw)
		if devices == nil {
			fail(http.StatusBadRequest, err.Error())
			return
		}
		file := &bcRMMFile{File: path, ImportedAt: time.Now(), Columns: columns, Devices: devices}
		if err != nil {
			file.Warning = err.Error()
		}
		r.mu.Lock()
		r.rmm = file
		saveErr := bcWriteJSON(r.path("rmm-devices.json"), file)
		r.mu.Unlock()
		if saveErr != nil {
			fail(http.StatusInternalServerError, "The devices were read but could not be saved: "+saveErr.Error())
			return
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "devices": len(devices), "columns": columns})
	default:
		fail(http.StatusNotFound, "Not found.")
	}
}

// bcFix adds one new VM to one plan: only a fix the current coverage offers,
// confirmed with the VM's name as Acronis lists it, then reads again.
// bcFix previews or applies an add-to-plan fix. A request without a hash
// changes nothing and answers the preview (steps and hash); only a re-post
// with that hash and the confirmation applies the plan.
func (a *application) bcFix(response http.ResponseWriter, key, target, planID, resourceID, confirm, hash string) {
	fail := func(status int, message string) {
		writeJSON(response, status, map[string]any{"ok": false, "error": message})
	}
	ctx := context.Background()
	snap, err := a.bcFresh(ctx)
	if err != nil {
		fail(http.StatusBadRequest, err.Error())
		return
	}
	vms := a.bcCollectVMs()
	now := time.Now()
	rows := make([]bcRow, 0, len(vms))
	for _, v := range vms {
		rows = append(rows, bcCoverage(snap, v, now))
	}
	key, found, err := bcFindFix(rows, key, target, planID, resourceID)
	if err != nil {
		fail(http.StatusConflict, err.Error())
		return
	}
	fix := &found
	preview := bcPreviewFix(key, found)
	if strings.TrimSpace(hash) == "" {
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "preview": preview})
		return
	}
	if !strings.EqualFold(strings.TrimSpace(hash), preview.Hash) {
		fail(http.StatusConflict, "The fix changed since it was previewed. Preview it again.")
		return
	}
	if !strings.EqualFold(strings.TrimSpace(confirm), fix.ResourceName) {
		fail(http.StatusBadRequest, "Confirm adding "+fix.ResourceName+" to "+fix.PlanName+".")
		return
	}
	r := &bcRT
	r.mu.Lock()
	if r.fixing {
		r.mu.Unlock()
		fail(http.StatusConflict, "Another plan change is being made. Wait for it to finish.")
		return
	}
	conn, err := r.connectionLocked()
	if err != nil {
		r.mu.Unlock()
		fail(http.StatusBadRequest, err.Error())
		return
	}
	r.fixing = true
	r.mu.Unlock()
	client, err := newACClient(conn)
	if err == nil {
		err = client.ApplyPlan(ctx, fix.PlanID, fix.ResourceID)
	}
	r.mu.Lock()
	r.fixing = false
	if err != nil {
		r.fixNote = "Adding " + fix.ResourceName + " to " + fix.PlanName + " failed: " + err.Error()
	} else {
		r.fixNote = "Added " + fix.ResourceName + " to " + fix.PlanName + "."
	}
	note := r.fixNote
	r.mu.Unlock()
	a.vmwareLog("Backups: %s", note)
	for _, v := range vms {
		if v.Key == key {
			a.vmLogFiles().Write(v.NewName, "Backups: "+note)
		}
	}
	if err != nil {
		fail(http.StatusBadGateway, note)
		return
	}
	go a.bcRead(context.Background(), conn)
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "note": note})
}
