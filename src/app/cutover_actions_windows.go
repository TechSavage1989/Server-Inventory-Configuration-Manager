//go:build windows

package main

// Runs a migration plan's cutover actions (cutover_actions.go, AGENTS.md
// rule 119): the operator's scripts before and after each cutover on this
// computer, the new address, services and command through the automatic
// fix-up, and the DNS records through Update-CutoverDns.ps1 with this
// computer's Windows account.

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed Update-CutoverDns.ps1
var cxDNSScriptData []byte

const cxDNSScriptName = "Update-CutoverDns.ps1"

// cxPlanHooks runs the plan's script before each cutover.
type cxPlanHooks struct{ a *application }

func (h *cxPlanHooks) BeforeCutover(ctx context.Context, plan *mbPlan, vm *mbVM, log func(string)) error {
	a := h.a
	s := plan.Settings.CutoverActions
	if cxEmpty(s) {
		return nil
	}
	_, m, _ := (&mbHostTarget{a: a}).machine(plan, vm)
	if m.ID == "" {
		m = vmMachine{ID: vm.ID, Name: vm.Name}
	}
	a.cxStart(plan, m, s.PreScript != "")
	if s.PreScript == "" {
		return nil
	}
	old, new := a.cxAddresses(vm.Name, m)
	log("Running the script before cutover: " + s.PreScript + ".")
	output, err := a.cxRunScript(ctx, s.PreScript, cxScriptLimit(s), cxScriptEnv("before", plan.Name, vm.Name, old, new, "", plan.Settings.Node, ""), vm.Name)
	if err != nil {
		message := filepath.Base(s.PreScript) + " " + err.Error() + ", so the cutover did not start."
		a.cutovers.SetStep(vm.Name, cxStepPre, cxFailed, message, output)
		return fmt.Errorf("the script before cutover %s %v", filepath.Base(s.PreScript), err)
	}
	a.cutovers.SetStep(vm.Name, cxStepPre, cxDone, filepath.Base(s.PreScript)+" finished.", output)
	return nil
}

// cxStart records a VM's actions as its cutover begins.
func (a *application) cxStart(plan *mbPlan, m vmMachine, inPre bool) {
	s := plan.Settings.CutoverActions
	actions := s.cxFor(m.ID)
	own := cxVM{VMID: m.ID, Name: m.Name}
	if actions != nil {
		own = *actions
	}
	dropped := lxIsLinux(m) && cxDropWindowsOnly(&own)
	snapshot := *s
	snapshot.VMs = []cxVM{own}
	status := cxStatus{VM: m.Name, VMID: m.ID, PlanID: plan.ID, Plan: plan.Name, Host: plan.Settings.Node, Settings: snapshot, Steps: cxStepsFor(s, own, inPre)}
	if dropped {
		status.Steps = append([]cxStep{{Key: cxStepGuest, Title: "New address, services and command", State: cxSkipped, Message: cxLinuxNote, At: time.Now().UTC()}}, status.Steps...)
		a.vmwareLogFor(m.Name, "%s", cxLinuxNote)
	}
	if snapshot.DNS.Enabled && own.Address != "" {
		item, why := cxDNSItemFor(m, &own, snapshot.DNS)
		if why == "" {
			status.DNSItem = &item
		} else {
			status.DNSWhy = why
		}
	}
	status.OldAddress, status.NewAddress = cxBareIP(cxOldAddress(m, own.NIC)), cxBareIP(own.Address)
	a.cutovers.Start(status)
}

// cxBeginAfterCutover adds the new VM to the VM's actions once it exists.
func (a *application) cxBeginAfterCutover(plan *mbPlan, m vmMachine, hyperVID, host, recordFolder string) {
	if cxEmpty(plan.Settings.CutoverActions) {
		return
	}
	entry := a.cutovers.Get(m.Name)
	if entry == nil || entry.PlanID != plan.ID || entry.HyperVID != "" {
		a.cxStart(plan, m, false)
	}
	a.cutovers.Change(m.Name, func(s *cxStatus) {
		s.HyperVID, s.Host, s.RecordFolder = hyperVID, host, recordFolder
	})
}

func (a *application) cxAddresses(name string, m vmMachine) (string, string) {
	if entry := a.cutovers.Get(name); entry != nil {
		return entry.OldAddress, vmNonEmpty(entry.NewAddress, entry.OldAddress)
	}
	old := cxBareIP(cxOldAddress(m, 1))
	return old, old
}

// cxGuestExtra is the fix-up's part of a VM's actions (a new address,
// services and a command), when its cutover recorded any.
func (a *application) cxGuestExtra(vm vmMachine, hyperVID string) cxGuestExtra {
	entry := a.cutovers.Get(vm.Name)
	if entry == nil || (entry.HyperVID != "" && !strings.EqualFold(entry.HyperVID, hyperVID)) {
		return cxGuestExtra{}
	}
	extra, err := cxGuestExtraFor(vm, entry.Settings.cxFor(vm.ID))
	if err != nil {
		a.vmwareLogFor(vm.Name, "The cutover actions for the fix-up were not used: %v.", err)
		return cxGuestExtra{}
	}
	return extra
}

var cxAfterMu sync.Mutex

// cxRunAfter runs the steps that follow a VM's fix-up (DNS, the script
// after cutover). Only steps still pending run, so Fix up now does not run
// them twice.
func (a *application) cxRunAfter(name, hyperVID, fixup string) {
	entry := a.cutovers.Get(name)
	if entry == nil || (entry.HyperVID != "" && hyperVID != "" && !strings.EqualFold(entry.HyperVID, hyperVID)) {
		return
	}
	if !a.beginCriticalOperation() {
		return
	}
	defer a.endCriticalOperation()
	cxAfterMu.Lock()
	defer cxAfterMu.Unlock()
	if step := entry.step(cxStepDNS); step != nil && step.State == cxPending {
		if fixup != guestFixDone && fixup != guestFixWarning {
			a.cutovers.SetStep(name, cxStepDNS, cxWaiting, "The fix-up did not finish, so the new address may not be on the VM yet. Once it is, preview the DNS changes here.", "")
		} else {
			a.cxPrepareDNS(name, true)
		}
	}
	if step := entry.step(cxStepPost); step != nil && step.State == cxPending {
		a.cxRunPost(name, fixup)
	}
}

func (a *application) cxRunPost(name, fixup string) {
	entry := a.cutovers.Get(name)
	if entry == nil || entry.Settings.PostScript == "" {
		return
	}
	s := entry.Settings
	a.cutovers.SetStep(name, cxStepPost, cxRunning, "Running "+filepath.Base(s.PostScript)+".", "")
	a.vmwareLogFor(name, "Running the script after cutover: %s.", s.PostScript)
	output, err := a.cxRunScript(context.Background(), s.PostScript, cxScriptLimit(&s), cxScriptEnv("after", entry.Plan, name, entry.OldAddress, vmNonEmpty(entry.NewAddress, entry.OldAddress), entry.HyperVID, entry.Host, fixup), name)
	if err != nil {
		a.cutovers.SetStep(name, cxStepPost, cxFailed, filepath.Base(s.PostScript)+" "+err.Error()+".", output)
		a.vmwareLogFor(name, "The script after cutover %s %v.", filepath.Base(s.PostScript), err)
		return
	}
	a.cutovers.SetStep(name, cxStepPost, cxDone, filepath.Base(s.PostScript)+" finished.", output)
	a.vmwareLogFor(name, "The script after cutover %s finished.", filepath.Base(s.PostScript))
}

// cxPrepareDNS reads the DNS server and works out the VM's changes. With
// apply, approved changes that still match are made at once (Auto);
// anything else waits on the VM's row.
func (a *application) cxPrepareDNS(name string, apply bool) (*cxDNSPreview, error) {
	entry := a.cutovers.Get(name)
	if entry == nil || entry.step(cxStepDNS) == nil {
		return nil, errors.New("this VM has no DNS changes in its cutover actions")
	}
	if entry.DNSItem == nil {
		why := vmNonEmpty(entry.DNSWhy, "its DNS name is not known")
		a.cutovers.SetStep(name, cxStepDNS, cxSkipped, "DNS was not changed: "+why+".", "")
		return nil, errors.New("DNS was not changed: " + why)
	}
	previews, err := a.cxReadDNS(entry.Settings.DNS.Server, []cxDNSItem{*entry.DNSItem})
	if err != nil {
		a.cutovers.SetStep(name, cxStepDNS, cxFailed, "The DNS server "+entry.Settings.DNS.Server+" could not be read: "+err.Error()+".", "")
		return nil, err
	}
	preview := previews[0]
	a.cutovers.Change(name, func(s *cxStatus) { s.DNS = &preview })
	switch {
	case preview.Block != "":
		a.cutovers.SetStep(name, cxStepDNS, cxFailed, "DNS was not changed: "+preview.Block+".", "")
		return &preview, errors.New(preview.Block)
	case len(preview.Changes) == 0:
		a.cutovers.SetStep(name, cxStepDNS, cxDone, strings.Join(preview.Notes, " "), "")
		return &preview, nil
	case apply && entry.Settings.DNS.Auto && entry.Settings.DNS.Approved[strings.ToLower(entry.VMID)] == preview.Hash:
		return &preview, a.cxApplyDNS(name, preview.Hash)
	}
	why := "Approve the DNS changes below to make them."
	if entry.Settings.DNS.Approved[strings.ToLower(entry.VMID)] != "" && entry.Settings.DNS.Approved[strings.ToLower(entry.VMID)] != preview.Hash {
		why = "DNS holds something other than what was previewed, so nothing was changed. Check the changes below and approve them again."
	}
	a.cutovers.SetStep(name, cxStepDNS, cxWaiting, why, "")
	return &preview, nil
}

// cxApplyDNS makes the VM's DNS changes when DNS still holds what the
// change list (hash) was worked out from, saving the record first.
func (a *application) cxApplyDNS(name, hash string) error {
	entry := a.cutovers.Get(name)
	if entry == nil || entry.DNSItem == nil {
		return errors.New("this VM has no DNS changes to make")
	}
	server := entry.Settings.DNS.Server
	previews, err := a.cxReadDNS(server, []cxDNSItem{*entry.DNSItem})
	if err != nil {
		return err
	}
	preview := previews[0]
	if preview.Block != "" {
		return errors.New(preview.Block)
	}
	if preview.Hash != hash {
		a.cutovers.Change(name, func(s *cxStatus) { s.DNS = &preview })
		return errors.New("DNS changed since the preview; check the new list and approve it again")
	}
	folder := vmNonEmpty(entry.RecordFolder, filepath.Join(a.vmwareRoot(), "Cutover-DNS"))
	if err := os.MkdirAll(folder, 0700); err != nil {
		return err
	}
	file := filepath.Join(folder, safeName(name)+"-"+time.Now().Format("20060102-150405")+"-dns.json")
	record := cxDNSRecordFile{Server: server, VM: name, SavedAt: time.Now().UTC(), Changes: preview.Changes}
	data, _ := json.MarshalIndent(record, "", "  ")
	if err := os.WriteFile(file, data, 0600); err != nil {
		return err
	}
	a.cutovers.SetStep(name, cxStepDNS, cxRunning, "Changing the DNS records on "+server+".", "")
	applied, err := a.cxApplyChanges(server, preview.Changes)
	if len(applied) > 0 {
		record.Changes = applied
		data, _ = json.MarshalIndent(record, "", "  ")
		os.WriteFile(file, data, 0600)
		a.cxAttachRollback(entry.HyperVID, name, file)
	}
	lines := []string{}
	for _, c := range applied {
		if c.State == "done" {
			lines = append(lines, c.Text())
		}
	}
	a.cutovers.Change(name, func(s *cxStatus) { s.DNSRecord = file; p := preview; p.Changes = applied; s.DNS = &p })
	if err != nil {
		a.cutovers.SetStep(name, cxStepDNS, cxFailed, "Not every DNS change was made: "+err.Error()+". Roll back puts back the ones made.", "")
		a.vmwareLogFor(name, "DNS changes on %s stopped: %v.", server, err)
		return err
	}
	message := "DNS already pointed at the new address."
	if len(lines) > 0 {
		message = strings.Join(lines, "; ") + ". Roll back puts them back."
	}
	a.cutovers.SetStep(name, cxStepDNS, cxDone, message, "")
	a.vmwareLogFor(name, "DNS on %s: %s", server, message)
	return nil
}

// cxAttachRollback puts the DNS record on the cutover's rollback record.
func (a *application) cxAttachRollback(hyperVID, name, file string) {
	a.mu.Lock()
	store := a.rbStoreLocked()
	a.mu.Unlock()
	list, err := store.List()
	if err != nil {
		return
	}
	var newest *rbRecord
	for index := range list {
		r := &list[index]
		if (hyperVID != "" && strings.EqualFold(r.New.ID, hyperVID)) || (hyperVID == "" && strings.EqualFold(r.Name, name)) {
			if newest == nil || r.CutoverAt.After(newest.CutoverAt) {
				newest = r
			}
		}
	}
	if newest == nil {
		a.vmwareLogFor(name, "No rollback record was found for this cutover; the DNS record of what changed is %s.", file)
		return
	}
	if _, err := store.Update(newest.ID, func(r *rbRecord) error { r.DNSRecord = file; return nil }); err == nil {
		a.rbRefresh()
	}
}

// RestoreDNS puts back what a cutover's DNS changes did (rollback.go).
func (o *rbWindowsOps) RestoreDNS(ctx context.Context, rec *rbRecord, log func(string)) (int, error) {
	data, err := os.ReadFile(rec.DNSRecord)
	if err != nil {
		return 0, err
	}
	var record cxDNSRecordFile
	if err := json.Unmarshal(data, &record); err != nil {
		return 0, errors.New("the DNS record could not be read")
	}
	undo := cxDNSUndo(record.Changes)
	if len(undo) == 0 {
		return 0, nil
	}
	applied, err := o.a.cxApplyChanges(record.Server, undo)
	count := 0
	for _, c := range applied {
		if c.State == "done" {
			count++
			log("DNS: " + c.Text() + ".")
		}
	}
	return count, err
}

// cxReadDNS reads the DNS server for the items and works out each one's
// changes.
func (a *application) cxReadDNS(server string, items []cxDNSItem) ([]cxDNSPreview, error) {
	raw, err := a.runCxDNS("Read", map[string]any{"server": server, "items": items})
	if err != nil {
		return nil, err
	}
	var answer struct {
		Items []cxDNSRead `json:"items"`
	}
	if err := json.Unmarshal(raw, &answer); err != nil {
		return nil, errors.New("the DNS server's answer could not be read")
	}
	previews := make([]cxDNSPreview, 0, len(items))
	for _, item := range items {
		read := cxDNSRead{Key: item.Key, Error: "the DNS server did not answer for it"}
		for _, r := range answer.Items {
			if strings.EqualFold(r.Key, item.Key) {
				read = r
			}
		}
		previews = append(previews, cxDNSPlan(item, read))
	}
	return previews, nil
}

func (a *application) cxApplyChanges(server string, changes []cxDNSChange) ([]cxDNSChange, error) {
	raw, err := a.runCxDNS("Apply", map[string]any{"server": server, "changes": changes})
	if err != nil {
		return nil, err
	}
	var answer struct {
		Changes []cxDNSChange `json:"changes"`
	}
	if err := json.Unmarshal(raw, &answer); err != nil {
		return nil, errors.New("the DNS server's answer could not be read")
	}
	for _, c := range answer.Changes {
		if c.State == "failed" {
			return answer.Changes, errors.New(c.Text() + ": " + c.Message)
		}
	}
	return answer.Changes, nil
}

// runCxDNS runs Update-CutoverDns.ps1 with one request line on standard
// input and returns its result.
func (a *application) runCxDNS(mode string, request any) (json.RawMessage, error) {
	runtimeRoot := filepath.Join(a.update.appDataRoot, "Runtime")
	if err := os.MkdirAll(runtimeRoot, 0700); err != nil {
		return nil, err
	}
	directory, err := os.MkdirTemp(runtimeRoot, "CutoverDns-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(directory)
	script := filepath.Join(directory, cxDNSScriptName)
	if err := os.WriteFile(script, cxDNSScriptData, 0600); err != nil {
		return nil, err
	}
	resultPath := filepath.Join(directory, "Result.json")
	command := exec.Command(a.powerShellPath, "-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "RemoteSigned", "-File", script, "-Mode", mode, "-ResultPath", resultPath)
	line, _ := json.Marshal(request)
	command.Stdin = bytes.NewReader(append(line, '\n'))
	waitErr := a.runEngineProcess(command, func(text string) {
		a.mu.Lock()
		a.appendVMwareLogLocked(text)
		a.mu.Unlock()
	}, func(*exec.Cmd) {})
	data, readErr := os.ReadFile(resultPath)
	if readErr != nil {
		if waitErr != nil {
			return nil, fmt.Errorf("the DNS step stopped: %v", waitErr)
		}
		return nil, errors.New("the DNS step wrote no result")
	}
	var result struct {
		OK     bool            `json:"ok"`
		Result json.RawMessage `json:"result"`
		Error  string          `json:"error"`
	}
	if err := json.Unmarshal(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), &result); err != nil {
		return nil, errors.New("the DNS step's result could not be read")
	}
	if !result.OK {
		return nil, errors.New(strings.TrimSpace(result.Error))
	}
	return result.Result, nil
}

// cxRunScript runs one of the operator's scripts on this computer and
// returns the end of its output. A .ps1 runs with RemoteSigned (never
// Bypass), a .cmd or .bat through cmd.exe, an .exe as it is.
func (a *application) cxRunScript(ctx context.Context, path string, limit time.Duration, env []string, vm string) (string, error) {
	if err := cxCheckScriptPath(path); err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return "", errors.New("was not found")
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	var command *exec.Cmd
	switch strings.ToLower(filepath.Ext(path)) {
	case ".ps1":
		command = exec.CommandContext(ctx, a.powerShellPath, "-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "RemoteSigned", "-File", path)
	case ".cmd", ".bat":
		command = exec.CommandContext(ctx, filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe"), "/d", "/c", "call", path)
	default:
		command = exec.CommandContext(ctx, path)
	}
	command.Dir = filepath.Dir(path)
	command.Env = append(os.Environ(), env...)
	var mu sync.Mutex
	var output strings.Builder
	waitErr := a.runEngineProcess(command, func(text string) {
		mu.Lock()
		output.WriteString(text + "\n")
		mu.Unlock()
		a.vmLogFiles().Write(vm, "script: "+text)
	}, func(*exec.Cmd) {})
	mu.Lock()
	text := cxTail(output.String(), 4000)
	mu.Unlock()
	if ctx.Err() == context.DeadlineExceeded {
		return text, fmt.Errorf("did not finish in %s and was stopped", limit)
	}
	if waitErr != nil {
		var exit *exec.ExitError
		if errors.As(waitErr, &exit) {
			return text, fmt.Errorf("ended with exit code %d", exit.ExitCode())
		}
		return text, fmt.Errorf("did not run: %v", waitErr)
	}
	return text, nil
}

// handleCutoverActions serves /api/cutover: GET lists every VM's actions;
// POST previews DNS changes (before a plan exists or for a waiting VM),
// applies approved ones, and runs a failed step again.
func (a *application) handleCutoverActions(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	fail := func(status int, message string) {
		writeJSON(response, status, map[string]any{"ok": false, "error": message})
	}
	if request.Method == http.MethodGet {
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "cutovers": a.cutovers.List()})
		return
	}
	var input struct {
		Action  string        `json:"action"`
		Server  string        `json:"server"`
		DNS     cxDNSSettings `json:"dns"`
		VMs     []cxVM        `json:"vms"`
		VM      string        `json:"vm"`
		Hash    string        `json:"hash"`
		Confirm string        `json:"confirm"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	capital := func(err error) string { t := err.Error(); return strings.ToUpper(t[:1]) + t[1:] + "." }
	switch input.Action {
	case "preview":
		settings := cxSettings{DNS: input.DNS, VMs: input.VMs}
		settings.DNS.Enabled = true
		if err := cxCheck(&settings); err != nil {
			fail(http.StatusBadRequest, capital(err))
			return
		}
		a.mu.Lock()
		inventory := a.vmware.inventoryFor(input.Server)
		if inventory == nil {
			inventory = a.vmware.inventory
		}
		a.mu.Unlock()
		if inventory == nil {
			fail(http.StatusBadRequest, "Read the server these VMs are on in Discovery first.")
			return
		}
		items, previews := []cxDNSItem{}, []cxDNSPreview{}
		for index := range settings.VMs {
			vm := settings.VMs[index]
			var m *vmMachine
			for i := range inventory.VMs {
				if strings.EqualFold(inventory.VMs[i].ID, vm.VMID) {
					m = &inventory.VMs[i]
				}
			}
			if m == nil {
				previews = append(previews, cxDNSPreview{Key: vm.VMID, VM: vm.Name, Block: "it was not found in the server shown in Discovery", Changes: []cxDNSChange{}})
				continue
			}
			item, why := cxDNSItemFor(*m, &vm, settings.DNS)
			if why != "" {
				previews = append(previews, cxDNSPreview{Key: vm.VMID, VM: m.Name, Notes: []string{"Nothing to change: " + why + "."}, Changes: []cxDNSChange{}})
				continue
			}
			items = append(items, item)
		}
		if len(items) > 0 {
			read, err := a.cxReadDNS(settings.DNS.Server, items)
			if err != nil {
				fail(http.StatusBadGateway, "The DNS server "+settings.DNS.Server+" could not be read: "+capital(err))
				return
			}
			previews = append(read, previews...)
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "previews": previews})
	case "previewVM":
		preview, err := a.cxPrepareDNS(input.VM, false)
		if err != nil && preview == nil {
			fail(http.StatusBadRequest, capital(err))
			return
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "preview": preview})
	case "applyDNS":
		entry := a.cutovers.Get(input.VM)
		if entry == nil {
			fail(http.StatusBadRequest, "That VM has no cutover actions.")
			return
		}
		if !strings.EqualFold(strings.TrimSpace(input.Confirm), entry.VM) {
			fail(http.StatusBadRequest, "Confirm the DNS changes for "+entry.VM+".")
			return
		}
		if !a.beginCriticalOperation() {
			fail(http.StatusConflict, "An update is being installed.")
			return
		}
		err := a.cxApplyDNS(entry.VM, input.Hash)
		a.endCriticalOperation()
		if err != nil {
			fail(http.StatusBadRequest, capital(err))
			return
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true})
	case "runPost":
		entry := a.cutovers.Get(input.VM)
		if entry == nil || entry.step(cxStepPost) == nil {
			fail(http.StatusBadRequest, "That VM has no script after cutover.")
			return
		}
		if step := entry.step(cxStepPost); step.State == cxRunning {
			fail(http.StatusConflict, "The script is running.")
			return
		}
		a.cutovers.SetStep(entry.VM, cxStepPost, cxPending, "", "")
		go func() {
			if !a.beginCriticalOperation() {
				return
			}
			defer a.endCriticalOperation()
			fixup := ""
			if f := a.fixups.Get(entry.VM); f != nil {
				fixup = f.State
			}
			a.cxRunPost(entry.VM, fixup)
		}()
		writeJSON(response, http.StatusOK, map[string]any{"ok": true})
	default:
		fail(http.StatusBadRequest, "Unknown action.")
	}
}
