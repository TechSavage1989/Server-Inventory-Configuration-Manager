//go:build windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// The VMware tab: read-only vCenter/ESXi inventory and readiness, the
// migration plan and runbook, the guest pre-flight and fix-up that run inside
// a Windows VM (Migrate-VmGuest.ps1), and the before and after comparison.
// Every action is a critical operation: updates cannot install, and
// collections, restores and file migrations cannot start, while one runs.

const (
	guestEngineName = "Migrate-VmGuest.ps1"
	vmwareLogLimit  = 400
)

type vmwareRuntime struct {
	action  string
	status  string
	message string
	// vmConnFields holds the Discovery connection being reviewed and
	// the one of the other kind waiting beside it (rule 91, vmconn.go).
	vmConnFields
	guestResult     json.RawMessage
	guestSerial     uint64
	guestMessage    string
	guestError      bool
	prepare         *vmPrepareResult
	prepareSerial   uint64
	prepareError    string
	prepareBatch    []vmPrepareBatchItem
	move            *vmMoveResult
	moveSerial      uint64
	moveError       string
	moveStatus      *vmMoveStatus
	send            []vmAgentSendResult
	sendSerial      uint64
	sendError       string
	compare         *compareResult
	compareSerial   uint64
	compareFolder   string
	compareError    string
	target          vmTargetRuntime
	cancel          context.CancelFunc
	cancelRequested bool
	logs            []logEntry
	nextLog         int
	startedAt       time.Time
	endedAt         time.Time
}

type vmwareStateResponse struct {
	Running bool   `json:"running"`
	Action  string `json:"action"`
	Status  string `json:"status"`
	Message string `json:"message"`
	Server  string `json:"server"`
	Account string `json:"account"`
	// Connections are the open Discovery connections, the one shown
	// first (rule 91; no password).
	Connections     []vmConnectionState `json:"connections"`
	Certificate     *vmCertificateError `json:"certificate"`
	Summary         *vmInventorySummary `json:"summary"`
	InventorySerial uint64              `json:"inventorySerial"`
	OutputFolder    string              `json:"outputFolder"`
	ReportPath      string              `json:"reportPath"`
	RunbookPath     string              `json:"runbookPath"`
	RunbookDocxPath string              `json:"runbookDocxPath"`
	DiscoveryPath   string              `json:"discoveryPath"`
	ReportDocxPath  string              `json:"reportDocxPath"`
	ReportPDFPath   string              `json:"reportPdfPath"`
	PlanCSVPath     string              `json:"planCsvPath"`
	GuestSerial     uint64              `json:"guestSerial"`
	GuestMessage    string              `json:"guestMessage"`
	GuestError      bool                `json:"guestError"`
	GuestWorkPath   string              `json:"guestWorkPath"`
	GuestTarget     *guestTargetState   `json:"guestTarget"`
	// GuestAuto is the account for the automatic fix-up (user name only)
	// and Fixups each VM's latest automatic fix-up.
	GuestAuto guestAutoState   `json:"guestAuto"`
	Fixups    []guestFixStatus `json:"fixups"`
	// RoleChecks is each cut-over SQL Server or domain controller's latest
	// role checks (rolecut.go), without the raw facts.
	RoleChecks []rcStatus `json:"roleChecks"`
	// LinuxFix is the Linux guest fix-up over SSH (user names only).
	LinuxFix lxStateResponse `json:"linuxFix"`
	// Preflight is the optional domain controller and SQL Server checks
	// (user name only, never the password).
	Preflight *preflightStateResponse `json:"preflight"`
	// Rollback is every cutover that can be rolled back, newest first.
	Rollback      *rbStateResponse     `json:"rollback"`
	CompareSerial uint64               `json:"compareSerial"`
	CompareError  string               `json:"compareError"`
	Prepare       *vmPrepareResult     `json:"prepare"`
	PrepareSerial uint64               `json:"prepareSerial"`
	PrepareError  string               `json:"prepareError"`
	PrepareBatch  []vmPrepareBatchItem `json:"prepareBatch"`
	CanPrepare    bool                 `json:"canPrepare"`
	// LastServer and LastUser are the server Discovery read last and its
	// user name (kept across restarts, never a password); Remember is the
	// remembered sign-ins as the page may see them (servers and users).
	LastServer   string         `json:"lastServer"`
	LastUser     string         `json:"lastUser"`
	Remember     vcRememberView `json:"remember"`
	HyperVHere   bool           `json:"hyperVHere"`
	Move         *vmMoveResult  `json:"move"`
	MoveSerial   uint64         `json:"moveSerial"`
	MoveError    string         `json:"moveError"`
	MoveStatus   *vmMoveStatus  `json:"moveStatus"`
	MoveCopyRoot string         `json:"moveCopyRoot"`
	HostStorage  *vmHostStorage `json:"hostStorage"`
	// HVRemote is the remote Hyper-V host or cluster Move VMs is connected
	// to from this computer (never its password).
	HVRemote *hvRemoteStateResponse `json:"hvRemote"`
	// HVBuild is Build Hyper-V hosts: its plan, steps, node facts and step
	// results (never the nodes' password or a cloud witness key).
	HVBuild *hvBuildStateResponse `json:"hvBuild"`
	// Transfers are the disks this computer is sending or moving, running
	// first, and those finished in the last hour.
	Transfers       []vmTransfer           `json:"transfers"`
	Target          *vmTargetStateResponse `json:"target"`
	Send            []vmAgentSendResult    `json:"send"`
	SendSerial      uint64                 `json:"sendSerial"`
	SendError       string                 `json:"sendError"`
	Receiver        vmReceiverState        `json:"receiver"`
	CancelRequested bool                   `json:"cancelRequested"`
	// PlanCopy is what a migration plan copies now (nil when idle). It does
	// not set Running: Discovery reads and collections run beside it.
	PlanCopy        *mbClaim   `json:"planCopy"`
	Logs            []logEntry `json:"logs"`
	StartedAtUnixMs int64      `json:"startedAtUnixMs"`
	EndedAtUnixMs   int64      `json:"endedAtUnixMs"`
}

func (a *application) vmwareRoot() string { return filepath.Join(a.update.appDataRoot, "VMware") }

func (a *application) guestWorkPath() string {
	return filepath.Join(a.update.appDataRoot, "Guest-Migration")
}

func (a *application) vmwarePlanPath(server string) string {
	return filepath.Join(a.vmwareRoot(), safeName(strings.ToLower(server)), "plan.json")
}

// vmwareBusyLocked is true while a VMware step runs or a migration plan
// copies. Caller holds a.mu.
func (a *application) vmwareBusyLocked() bool {
	return a.vmware.action != "" || a.plans.copying != nil
}

// vmwareBusyTextLocked says what holds the VMware steps now. Caller
// holds a.mu.
func (a *application) vmwareBusyTextLocked() string {
	if a.vmware.action != "" {
		return "A VMware step is running (" + vmActionName(a.vmware.action) + ")."
	}
	if a.plans.copying != nil {
		return vmPlanCopyText(a.plans.copying) + " (Migration plans shows its progress)."
	}
	return ""
}

// vmDiscoveryRead is a Discovery read: it reads vCenter, ESXi, a Hyper-V
// host or a saved inventory and writes reports, and changes nothing on this
// computer, so it runs beside collections, restores, file migrations,
// conversions and migration plan copies.
func vmDiscoveryRead(action string) bool {
	return action == "connect" || action == "hyperv" || action == "open"
}

// vmPlanSaveRefusalLocked says why the migration plan (network map, waves,
// scenario, acknowledgements) cannot be saved now, or "". Saving writes
// only the plan file and replaces a.vmware.plan as a whole, so steps that
// run (a migration plan copy, Prepare, Move VMs) keep the copy they read and
// nothing conflicts; only a Discovery read, which replaces the inventory the
// plan belongs to, holds it back. Caller holds a.mu.
func (a *application) vmPlanSaveRefusalLocked() string {
	if vmDiscoveryRead(a.vmware.action) {
		return "A VMware step is running (" + vmActionName(a.vmware.action) + "). Save the plan when it ends, because it replaces the inventory the plan belongs to."
	}
	return ""
}

// vmwareBlocksCollectionLocked is true while a VMware step that is not a
// Discovery read runs. A migration plan copy does not block a collection:
// the collection only reads this computer. Caller holds a.mu.
func (a *application) vmwareBlocksCollectionLocked() bool {
	return a.vmware.action != "" && !vmDiscoveryRead(a.vmware.action)
}

// vmPlanCopyText says what a running migration plan copy uses, for refusals.
func vmPlanCopyText(claim *mbClaim) string {
	name := "A migration plan"
	if len(claim.Plans) == 1 {
		name = "Migration plan \"" + claim.Plans[0] + "\""
	} else if len(claim.Plans) > 1 {
		name = "Migration plans " + strings.Join(claim.Plans, ", ")
	}
	verb := "is copying"
	if claim.Cutover {
		verb = "is cutting over"
	}
	text := name + " " + verb + " " + vmPluralText(claim.VMs, "VM")
	if len(claim.Servers) > 0 {
		text += " from " + strings.Join(claim.Servers, ", ")
	}
	return text
}

func vmPluralText(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// vmSessionSwitchRefusalLocked says why a Discovery step may not replace
// or close server's connection now, or "". Every connection has its own
// tab (rule 102), so reading or opening another server never touches the
// session a migration plan copies with; only closing that server's tab, or
// opening a saved inventory over it, waits until the copy round ends.
// Caller holds a.mu.
func (a *application) vmSessionSwitchRefusalLocked(what, server string) string {
	claim := a.plans.copying
	if claim == nil || server == "" {
		return ""
	}
	for _, s := range claim.Servers {
		if strings.EqualFold(s, server) {
			return vmPlanCopyText(claim) + " and uses the session to " + s + ". " + what + " would end that session, so it is available again when this copy round ends (Migration plans shows its progress). Every other tab, and reading or opening any other server, stays available."
		}
	}
	return ""
}

// planCopyRefusalLocked says why a migration plan sweep cannot start now,
// or "". Discovery reads that keep the session (a read of the same server)
// do not stop it. Caller holds a.mu.
func (a *application) planCopyRefusalLocked() string {
	switch {
	case a.restoreBusyLocked():
		return "A restore is running. The plan copies when it has finished."
	case a.migrateBusyLocked():
		return "A file migration step is running. The plan copies when it has finished."
	case a.convertBusyLocked():
		return "A disk conversion is running. The plan copies when it has finished."
	case a.vmware.action == "hyperv" || a.vmware.action == "open":
		return "A Discovery read is running. The plan copies when it has finished."
	case a.vmware.action != "" && a.vmware.action != "connect" && !a.vmGuestBesidePlanLocked(a.vmware.action):
		return "Another VMware step is running. The plan copies when it has finished."
	}
	return ""
}

// vmGuestBesidePlanLocked is true for a Prepare and fix up step that runs
// inside another machine (PowerShell Direct or remoting): it uses neither
// vSphere, the session nor this computer's settings, so it and a migration
// plan copy run side by side (2026-11-28: with plans syncing every five
// minutes, Prepare and fix up was nearly always greyed out). On This
// computer it still waits. Caller holds a.mu.
func (a *application) vmGuestBesidePlanLocked(action string) bool {
	return strings.HasPrefix(action, "guest-") && action != "guest-load" && a.guestRemote.Mode != "" && a.guestRemote.Mode != "local"
}

// Caller holds a.mu.
func (a *application) vmwareSnapshotLocked() vmwareStateResponse {
	millis := func(t time.Time) int64 {
		if t.IsZero() {
			return 0
		}
		return t.UnixNano() / int64(time.Millisecond)
	}
	status := a.vmware.status
	if status == "" {
		status = "idle"
	}
	response := vmwareStateResponse{
		Running: a.vmware.action != "", Action: a.vmware.action, Status: status, Message: a.vmware.message,
		Server: a.vmware.server, Account: a.vmware.account, Connections: a.vmware.connections(), Certificate: a.vmware.certificate,
		InventorySerial: a.vmware.inventorySerial, OutputFolder: a.vmware.outputFolder, ReportPath: a.vmware.reportPath,
		RunbookPath: a.vmware.runbookPath, RunbookDocxPath: vmRunbookDocxFor(a.vmware.runbookPath), DiscoveryPath: vmDiscoveryReportFor(a.vmware.reportPath), ReportDocxPath: vmReportBeside(a.vmware.reportPath, vmReportDocx), ReportPDFPath: vmReportBeside(a.vmware.reportPath, vmReportPDF), PlanCSVPath: a.vmware.planCSVPath,
		GuestSerial: a.vmware.guestSerial, GuestMessage: a.vmware.guestMessage, GuestError: a.vmware.guestError, GuestWorkPath: a.guestWorkPath(), GuestTarget: a.guestTargetStateLocked(), GuestAuto: a.guestAutoStateLocked(), Fixups: a.fixups.List(), RoleChecks: a.roleChecks.List(), LinuxFix: a.lxStateLocked(), Preflight: a.preflightStateLocked(), Rollback: a.rbStateLocked(),
		CompareSerial: a.vmware.compareSerial, CompareError: a.vmware.compareError,
		Prepare: a.vmware.prepare, PrepareSerial: a.vmware.prepareSerial, PrepareError: a.vmware.prepareError, PrepareBatch: append([]vmPrepareBatchItem{}, a.vmware.prepareBatch...),
		Move: a.vmware.move, MoveSerial: a.vmware.moveSerial, MoveError: a.vmware.moveError, MoveStatus: a.vmware.moveStatus, MoveCopyRoot: a.vmwareCopyRootLocked(),
		Send: a.vmware.send, SendSerial: a.vmware.sendSerial, SendError: a.vmware.sendError, Receiver: a.vmReceiverStateLocked(),
		HyperVHere:      vmHyperVHere(),
		HostStorage:     vmHostStorageNow(),
		HVRemote:        a.hvRemoteStateLocked(),
		HVBuild:         a.hvBuildStateLocked(),
		Transfers:       []vmTransfer{},
		CanPrepare:      a.vmware.inventory != nil && a.vmware.password != "" && strings.EqualFold(a.vmware.inventory.Server, a.vmware.server),
		CancelRequested: a.vmware.cancelRequested && a.vmware.action != "",
		PlanCopy:        a.plans.copying,
		Target:          a.vmTargetStateLocked(),
		Logs:            append([]logEntry{}, a.vmware.logs...),
		StartedAtUnixMs: millis(a.vmware.startedAt), EndedAtUnixMs: millis(a.vmware.endedAt),
	}
	response.LastServer, response.LastUser = a.discoveryLastServer()
	response.Remember = a.vcRememberStore().View()
	if a.transfers != nil {
		// The board has its own lock; it never takes a.mu.
		response.Transfers = a.transfers.List()
	}
	if a.vmware.inventory != nil {
		summary := summarizeInventory(a.vmware.inventory)
		response.Summary = &summary
	}
	return response
}

// Caller holds a.mu.
func (a *application) appendVMwareLogLocked(text string) {
	text = strings.TrimRight(text, "\r\n")
	if text == "" {
		return
	}
	a.vmLogFilesLocked().Shared(text)
	a.vmware.logs = append(a.vmware.logs, logEntry{Index: a.vmware.nextLog, Text: text})
	a.vmware.nextLog++
	if len(a.vmware.logs) > vmwareLogLimit {
		a.vmware.logs = append([]logEntry{}, a.vmware.logs[len(a.vmware.logs)-vmwareLogLimit:]...)
	}
}

// vmLogFilesLocked returns the logs kept on disk, once the application's
// LocalAppData folder is known. Caller holds a.mu.
func (a *application) vmLogFilesLocked() *vmLogFiles {
	if a.vmLogs == nil && a.update.appDataRoot != "" {
		a.vmLogs = newVMLogFiles(filepath.Join(a.update.appDataRoot, "Logs"))
	}
	return a.vmLogs
}

// vmLogFiles is vmLogFilesLocked for a caller that does not hold a.mu.
func (a *application) vmLogFiles() *vmLogFiles {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.vmLogFilesLocked()
}

// vmwareLogFor writes a line to the VMware log and to one VM's own log.
func (a *application) vmwareLogFor(vm, format string, values ...any) {
	line := uiLogStamp(time.Now()) + " " + fmt.Sprintf(format, values...)
	a.mu.Lock()
	a.appendVMwareLogLocked(line)
	logs := a.vmLogFilesLocked()
	a.mu.Unlock()
	logs.Write(vm, line)
}

func (a *application) vmwareLog(format string, values ...any) {
	a.mu.Lock()
	a.appendVMwareLogLocked(uiLogStamp(time.Now()) + " " + fmt.Sprintf(format, values...))
	a.mu.Unlock()
}

// startVMwareAction claims the VMware tab for one action. Caller must not
// hold a.mu.
func (a *application) startVMwareAction(action string) (int, string) {
	return a.startVMwareActionWith(action, nil)
}

// startVMwareActionWith is startVMwareAction with a further check, run
// under a.mu so nothing starts between the check and the claim.
func (a *application) startVMwareActionWith(action string, check func() string) (int, string) {
	if !a.beginCriticalOperation() {
		return http.StatusConflict, "An update is being installed."
	}
	a.mu.Lock()
	refusal := ""
	read := vmDiscoveryRead(action)
	readOnly := read || action == "export" || action == "compare"
	switch {
	case !read && a.state.Running:
		refusal = "A collection is running. Wait for it to finish first."
	case !read && a.restoreBusyLocked():
		refusal = "A restore is running. Wait for it to finish first."
	case !read && a.migrateBusyLocked():
		refusal = "A file migration step is running. Wait for it to finish first."
	case a.vmware.action != "":
		refusal = "Another VMware step is running (" + vmActionName(a.vmware.action) + "). Wait for it to finish first."
	case a.plans.copying != nil && !readOnly && !a.vmGuestBesidePlanLocked(action) && !(action == "hvconnect" && a.hvRemote.info == nil):
		refusal = vmPlanCopyText(a.plans.copying) + ". This step can run when that copy round ends (Migration plans shows its progress)."
	case !read && a.convertBusyLocked():
		refusal = "A disk conversion is running. Wait for it to finish first."
	}
	if refusal == "" && check != nil {
		refusal = check()
	}
	if refusal == "" {
		a.vmware.action = action
		a.vmware.cancelRequested = false
		a.vmware.cancel = nil
		a.vmware.startedAt = time.Now()
		a.vmware.endedAt = time.Time{}
	}
	a.mu.Unlock()
	if refusal != "" {
		a.endCriticalOperation()
		return http.StatusConflict, refusal
	}
	return 0, ""
}

// vmActionName names a running VMware step for people.
func vmActionName(action string) string {
	names := map[string]string{
		"connect": "reading vCenter or ESXi", "hyperv": "reading a Hyper-V host", "open": "opening a saved inventory",
		"export": "writing the runbook", "compare": "comparing packages", "prepare": "Prepare on VMware",
		"move": "Move VMs", "hvmove": "Move VMs to another Hyper-V host", "hvconnect": "connecting to a Hyper-V host",
		"send": "sending disks", "target-connect": "connecting to the target platform", "media": "building receiver media",
		"upload": "uploading receiver media", "target-create": "creating the target VM", "hvbuild": "Build Hyper-V hosts",
		"guest-load": "loading a guest recording", "tidy": "moving earlier output into the output folder",
	}
	if name, ok := names[action]; ok {
		return name
	}
	if strings.HasPrefix(action, "guest-") {
		return "Prepare and fix up"
	}
	return action
}

// moveStatusBegin starts the live status of a Move VMs copy or cutover.
func (a *application) moveStatusBegin(vm vmMachine, action, last string) {
	now := time.Now().UTC()
	stages := vmMoveStages(action, vm.Source == vmSourceHyperV, last)
	a.mu.Lock()
	a.vmware.moveStatus = &vmMoveStatus{VMID: vm.ID, VM: vm.Name, Action: action, Stages: stages, Stage: stages[0], State: "running", Started: now, Updated: now}
	a.mu.Unlock()
}

// moveStage records the step the running move is on (vmMoveRequest.Stage).
func (a *application) moveStage(stage, detail string) {
	a.mu.Lock()
	a.vmware.moveStatus.Set(stage, detail, time.Now().UTC())
	a.mu.Unlock()
}

// moveStatusEnd records the result, after finishVMwareAction set the
// message that says it.
func (a *application) moveStatusEnd(err error) {
	a.mu.Lock()
	a.vmware.moveStatus.End(err, errors.Is(err, context.Canceled), a.vmware.message, time.Now().UTC())
	a.mu.Unlock()
}

func (a *application) finishVMwareAction(status, message string) {
	a.mu.Lock()
	a.vmware.action = ""
	a.vmware.cancel = nil
	a.vmware.status = status
	if message != "" {
		a.vmware.message = message
	}
	a.vmware.endedAt = time.Now()
	a.mu.Unlock()
	a.endCriticalOperation()
}

func decodeVMwareRequest(response http.ResponseWriter, request *http.Request, value any) bool {
	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST is required."})
		return false
	}
	if value == nil {
		return true
	}
	if err := json.NewDecoder(io.LimitReader(request.Body, 4<<20)).Decode(value); err != nil && !errors.Is(err, io.EOF) {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "The request was invalid."})
		return false
	}
	return true
}

// vmwareOutputRoot is the collection output folder.
func (a *application) vmwareOutputRoot() string {
	a.mu.Lock()
	root := a.defaultOutputRoot
	a.mu.Unlock()
	if strings.TrimSpace(root) == "" {
		root = defaultOutputRoot()
	}
	return root
}

// vmwareDiscoveryFolderLocked is the one folder a read of server writes to
// (vmDiscoveryFolder): the folder already open for that server, else
// <output folder>\<prefix>_<server>.
func (a *application) vmwareDiscoveryFolderLocked(root, prefix, server string) string {
	current, folder := "", a.vmware.outputFolder
	if a.vmware.inventory != nil {
		current = a.vmware.inventory.Server
	}
	for _, w := range a.vmware.waiting() {
		if w.inventory != nil && strings.EqualFold(w.inventory.Server, server) {
			current, folder = w.inventory.Server, w.outputFolder
		}
	}
	return vmDiscoveryFolder(root, prefix+"_"+safeName(server), server, current, folder)
}

// writeDiscoveryOutputs writes an inventory's reports into its one folder,
// keeping the inventory they replace in the folder's History.
func writeDiscoveryOutputs(folder string, inventory *vmInventory) (string, error) {
	if err := vmKeepDiscoveryHistory(folder); err != nil {
		return "", err
	}
	return writeVMwareInventoryOutputs(folder, inventory)
}

// vmwareOutputFolder is a new folder in the collection output folder.
func (a *application) vmwareOutputFolder(prefix string) string {
	a.mu.Lock()
	root := a.defaultOutputRoot
	a.mu.Unlock()
	if strings.TrimSpace(root) == "" {
		root = defaultOutputRoot()
	}
	return filepath.Join(root, prefix+"_"+time.Now().Format("20060102_150405"))
}

// handleOutputRoot changes the output folder from Discovery's VMware and
// Hyper-V tool. It is the same folder the Collection tab uses, saved the same
// way (settings.json and the saved collection choices), so both places always
// show and write to one folder.
func (a *application) handleOutputRoot(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	var input struct {
		OutputRoot string `json:"outputRoot"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	folder, err := cleanOutputRootChoice(input.OutputRoot)
	if err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	a.mu.Lock()
	running := a.state.Running
	a.mu.Unlock()
	if running {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "The output folder cannot be changed while a collection is running."})
		return
	}
	if err := testOutputWritable(folder); err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Reports cannot be saved there: " + err.Error()})
		return
	}
	a.mu.Lock()
	previous := a.defaultOutputRoot
	a.defaultOutputRoot = folder
	saved := true
	if a.collectionPreferences != nil {
		options := a.collectionPreferences.Options
		options.OutputRoot = folder
		saved = a.saveCollectionPreferences(options) == nil
	}
	a.mu.Unlock()
	a.saveApplicationSettings(folder)
	if !outputTidySame(previous, folder) {
		a.noteOutputMovedFrom(previous)
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "outputRoot": folder, "saved": saved})
}

func (a *application) loadVMwarePlan(inventory *vmInventory) vmPlan {
	data, err := os.ReadFile(a.vmwarePlanPath(inventory.Server))
	if err == nil {
		var saved vmPlan
		if json.Unmarshal(data, &saved) == nil && strings.EqualFold(saved.Server, inventory.Server) {
			return reconcileVMPlan(saved, inventory)
		}
	}
	return defaultVMPlan(inventory)
}

func (a *application) saveVMwarePlan(plan vmPlan) error {
	path := a.vmwarePlanPath(plan.Server)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", data, 0600); err != nil {
		return err
	}
	return atomicReplaceFile(path+".tmp", path)
}

// ---- Environment: connect and read ------------------------------------

var vmwareUserPattern = regexp.MustCompile(`^[^\x00-\x1f"<>|]{1,256}$`)

func (a *application) handleVMwareConnect(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	var input struct {
		Server     string `json:"server"`
		User       string `json:"user"`
		Password   string `json:"password"`
		Thumbprint string `json:"thumbprint"`
		// Remember turns on remembered sign-ins (Help > Settings) and keeps
		// this one once it works.
		Remember bool `json:"remember"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	server := strings.TrimSpace(input.Server)
	endpoint, err := vmServerURL(server)
	if err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	user := strings.TrimSpace(input.User)
	if !vmwareUserPattern.MatchString(user) || len(input.Password) > 256 || strings.ContainsRune(input.Password, 0) {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Type a vCenter or ESXi user name, for example administrator@vsphere.local or root, and its password."})
		return
	}
	thumbprint := ""
	if strings.TrimSpace(input.Thumbprint) != "" {
		if thumbprint = vmNormalizeThumbprint(input.Thumbprint); thumbprint == "" {
			writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "The certificate thumbprint is not a SHA-256 thumbprint."})
			return
		}
	}
	// An empty password field uses the session's password, else the
	// remembered sign-in of the same user; an empty thumbprint uses the one
	// the operator trusted for this server earlier.
	rememberedUser, rememberedPassword, rememberedThumbprint, _ := a.vcRememberStore().Get(endpoint.Host)
	trusted := a.discoveryLastStore().Trusted(endpoint.Host)
	a.mu.Lock()
	sessionUser, sessionPassword, sessionThumbprint := "", "", ""
	if session, ok := a.vmware.vsphereConnFor(endpoint.Host); ok {
		sessionUser, sessionPassword, sessionThumbprint = session.account, session.password, session.thumbprint
	}
	a.mu.Unlock()
	fromRemembered := input.Password == "" && !(sessionPassword != "" && strings.EqualFold(sessionUser, user))
	password := discoveryPassword(input.Password, user, sessionUser, sessionPassword, rememberedUser, rememberedPassword)
	input.Password, rememberedPassword = "", ""
	thumbprint = discoveryThumbprint(thumbprint, sessionThumbprint, trusted, rememberedThumbprint)
	if password == "" {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Type the password for " + user + "."})
		return
	}
	if fromRemembered {
		a.vmwareLog("Using the remembered sign-in of %s for %s.", user, endpoint.Host)
	}
	if input.Remember {
		if err := a.vcRememberStore().SetEnabled(true); err != nil {
			writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "The sign-in could not be remembered: " + err.Error()})
			return
		}
	}
	if status, message := a.startVMwareConnect(endpoint, user, password, thumbprint, false); status != 0 {
		writeJSON(response, status, map[string]any{"ok": false, "error": message})
		return
	}
	writeJSON(response, http.StatusAccepted, map[string]any{"ok": true})
}

// startVMwareConnect signs in to vCenter or ESXi and reads its inventory in
// the background. auto is a sign-in from a remembered password: one the
// server refuses is forgotten at once.
func (a *application) startVMwareConnect(endpoint *url.URL, user, password, thumbprint string, auto bool) (int, string) {
	// Reading a server already open refreshes its session; another one
	// opens in a tab of its own and every connection open stays open, so a
	// migration plan keeps the session it copies with (rule 102).
	if status, message := a.startVMwareActionWith("connect", func() string {
		return a.vmware.roomFor(endpoint.Host, vmConnKindVSphere)
	}); status != 0 {
		return status, message
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	// A sign-in the application makes by itself while the operator reviews
	// another connection reads into a waiting tab and leaves the page as it
	// is. Otherwise the server's tab is shown: its open tab comes forward,
	// or a new tab opens and the one shown waits beside it.
	active := a.vmware.activeConn()
	intoWaiting := auto && !active.empty() && !vmConnMatches(active, endpoint.Host, vmConnKindVSphere)
	if !intoWaiting {
		a.vmware.bringForward(endpoint.Host, vmConnKindVSphere)
	}
	same := intoWaiting || strings.EqualFold(a.vmware.server, endpoint.Host)
	if !same {
		a.vmware.inventory, a.vmware.plan, a.vmware.reportPath, a.vmware.outputFolder, a.vmware.runbookPath, a.vmware.planCSVPath = nil, nil, "", "", "", ""
		a.vmware.thumbprint = ""
		a.vmware.server, a.vmware.account, a.vmware.password = endpoint.Host, user, password
	}
	// A read of the same server keeps the working sign-in until the new
	// one succeeds, so a mistyped password never stops a migration plan.
	a.vmware.certificate = nil
	a.vmware.cancel = cancel
	a.vmware.status = "connecting"
	a.vmware.message = "Connecting to " + endpoint.Host + " as " + user + "."
	if auto {
		a.vmware.message = "Signing in to " + endpoint.Host + " as " + user + " with the remembered sign-in."
	}
	a.appendVMwareLogLocked(uiLogStamp(time.Now()) + " " + a.vmware.message)
	a.mu.Unlock()
	go func() {
		defer cancel()
		inventory, err := collectVSphere(ctx, vmConnectOptions{Server: endpoint.Host, User: user, Password: password, Thumbprint: thumbprint, UserAgent: displayName + " " + appVersion, AppVersion: appVersion}, func(text string) { a.vmwareLog("%s", text) })
		signIn := password
		password = ""
		if err != nil {
			var certificate *vmCertificateError
			a.mu.Lock()
			if !intoWaiting {
				// A first sign-in that fails shows the Hyper-V host that
				// moved aside for it again (the certificate question stays).
				a.vmware.restoreWaitingIfEmpty()
				if errors.As(err, &certificate) {
					a.vmware.certificate = certificate
				}
			}
			canceled := a.vmware.cancelRequested
			a.mu.Unlock()
			message := err.Error()
			if canceled {
				message = "Stopped. Nothing was read."
			}
			if auto && vcRememberRefused(message) {
				a.vcRememberStore().Forget(endpoint.Host, "The remembered password of "+user+" for "+endpoint.Host+" was refused, so it was forgotten. Sign in again.")
				message += " The remembered sign-in was forgotten; sign in again."
			}
			a.vmwareLog("%s", message)
			a.finishVMwareAction("connectfailed", message)
			return
		}
		if store := a.vcRememberStore(); store.Enabled() {
			if err := store.Remember(endpoint.Host, user, signIn, thumbprint, time.Now()); err != nil {
				a.vmwareLog("The sign-in could not be remembered: %s", err.Error())
			}
		}
		a.applySavedPreflight(inventory)
		a.archiveInventory(inventory)
		root := a.vmwareOutputRoot()
		a.mu.Lock()
		folder := a.vmwareDiscoveryFolderLocked(root, "VMware", inventory.Server)
		a.mu.Unlock()
		// A sign-in made by the application itself (remembered sign-ins
		// after a restart) only refreshes the session: it writes no folder
		// or report. The folder keeps the reports of the last read.
		report, writeErr := "", error(nil)
		if auto {
			report = existingFile(filepath.Join(folder, vmReadinessReport))
			if report == "" {
				folder = ""
			}
		} else {
			inventory.Customer = a.customerForServer(inventory.Server)
			report, writeErr = writeDiscoveryOutputs(folder, inventory)
		}
		plan := a.loadVMwarePlan(inventory)
		a.mu.Lock()
		kept := ""
		if writeErr == nil {
			kept = folder
		}
		placedWaiting := intoWaiting && !vmConnMatches(a.vmware.activeConn(), endpoint.Host, vmConnKindVSphere)
		if placedWaiting {
			// The connection shown stays shown; this one waits in its own
			// tab with its sign-in, so plans carry on (rule 102).
			waiting := vmConnection{server: endpoint.Host, account: user, password: signIn, thumbprint: thumbprint, inventory: inventory, plan: &plan, outputFolder: kept, reportPath: report}
			if writeErr != nil {
				waiting.reportPath = ""
			}
			if i := a.vmware.waitingIndex(endpoint.Host, vmConnKindVSphere); i >= 0 && waiting.outputFolder == "" {
				// An automatic sign-in writes no folder: keep the tab's own.
				old := a.vmware.others[i]
				waiting.outputFolder, waiting.reportPath, waiting.runbookPath, waiting.planCSVPath = old.outputFolder, old.reportPath, old.runbookPath, old.planCSVPath
			}
			a.vmware.keepWaiting(waiting)
			// The tree shows the waiting connection: let the page redraw.
			a.vmware.inventorySerial++
		} else {
			a.vmware.server, a.vmware.account, a.vmware.password = endpoint.Host, user, signIn
			a.vmware.inventory = inventory
			a.vmware.inventorySerial++
			a.vmware.plan = &plan
			a.vmware.thumbprint = thumbprint
			a.vmware.runbookPath, a.vmware.planCSVPath = "", ""
			if writeErr == nil {
				a.vmware.outputFolder, a.vmware.reportPath = folder, report
			} else {
				a.vmware.outputFolder, a.vmware.reportPath = "", ""
			}
		}
		a.mu.Unlock()
		// The next start opens this inventory again, fills the server and
		// user, and trusts the same certificate (never a password here).
		last := a.discoveryLastStore()
		if placedWaiting {
			// The order stays: the Hyper-V host opens first next time.
		} else if err := last.Note(endpoint.Host, user, kept, false, time.Now()); err != nil {
			a.vmwareLog("The last server could not be saved for the next start: %s", err.Error())
		}
		if thumbprint != "" {
			_ = last.Trust(endpoint.Host, thumbprint)
		}
		summary := summarizeInventory(inventory)
		message := fmt.Sprintf("Read %d VM(s) on %d host(s) from %s.", summary.VMs, summary.Hosts, inventory.Server)
		if writeErr != nil {
			message += " The report files could not be written: " + writeErr.Error()
		}
		a.vmwareLog("%s", message)
		a.finishVMwareAction("connected", message)
	}()
	return 0, ""
}

func (a *application) handleVMwareCancel(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) || !decodeVMwareRequest(response, request, nil) {
		return
	}
	a.mu.Lock()
	cancel := a.vmware.cancel
	if cancel != nil {
		a.vmware.cancelRequested = true
	}
	a.mu.Unlock()
	if cancel == nil {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "This step cannot be stopped."})
		return
	}
	cancel()
	writeJSON(response, http.StatusAccepted, map[string]any{"ok": true})
}

// handleVMwareOpenInventory loads a saved VMware-Inventory.json so a plan can
// be made away from the customer's network.
// With folder (a saved source the source list offered, rule 138) it opens
// that folder without asking.
func (a *application) handleVMwareOpenInventory(response http.ResponseWriter, request *http.Request) {
	var input struct {
		Folder string `json:"folder"`
	}
	if !a.requireAuthorization(response, request) || !decodeVMwareRequest(response, request, &input) {
		return
	}
	if input.Folder != "" && !vmSourceFolderAllowed(input.Folder, a.savedInventories()) {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "That saved inventory is no longer in the discovery folders. Choose the source again."})
		return
	}
	if status, message := a.startVMwareActionWith("open", func() string { return "" }); status != 0 {
		writeJSON(response, status, map[string]any{"ok": false, "error": message})
		return
	}
	selected, ok, err := input.Folder, true, error(nil)
	if input.Folder == "" {
		selected, ok, err = chooseFolder("Choose a VMware inventory folder (the one that contains " + vmInventoryFile + ").")
	}
	if err != nil || !ok {
		a.finishVMwareAction(a.vmwareIdleStatus(), "")
		if err != nil {
			writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "selected": false})
		return
	}
	inventory, err := readVMwareInventoryFolder(selected)
	if err != nil {
		a.finishVMwareAction(a.vmwareIdleStatus(), "")
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	a.applySavedPreflight(inventory)
	a.archiveInventory(inventory)
	plan := a.loadVMwarePlan(inventory)
	kind := vmConnKindVSphere
	if strings.EqualFold(inventory.ServerType, hypervServerType) {
		kind = vmConnKindHyperV
	}
	a.mu.Lock()
	// A saved inventory opens in its own tab, or replaces the tab of the
	// same server; every other connection stays open (rule 102).
	why := a.vmware.roomFor(inventory.Server, kind)
	if why == "" && a.vmware.isOpen(inventory.Server, kind) {
		why = a.vmSessionSwitchRefusalLocked("Opening a saved inventory of "+inventory.Server, inventory.Server)
	}
	if why != "" {
		a.mu.Unlock()
		a.finishVMwareAction(a.vmwareIdleStatus(), "")
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": why})
		return
	}
	a.vmware.bringForward(inventory.Server, kind)
	a.vmware.server, a.vmware.account, a.vmware.password, a.vmware.thumbprint, a.vmware.certificate = inventory.Server, "", "", "", nil
	a.vmware.inventory = inventory
	a.vmware.inventorySerial++
	a.vmware.plan = &plan
	a.vmware.outputFolder = filepath.Clean(selected)
	a.vmware.reportPath = existingFile(filepath.Join(selected, vmReadinessReport))
	a.vmware.runbookPath = existingFile(filepath.Join(selected, vmRunbookReport))
	a.vmware.planCSVPath = existingFile(filepath.Join(selected, vmPlanCSV))
	a.mu.Unlock()
	_ = a.discoveryLastStore().Note(inventory.Server, "", filepath.Clean(selected), strings.EqualFold(inventory.ServerType, hypervServerType), time.Now())
	message := fmt.Sprintf("Opened the inventory of %s read on %s.", inventory.Server, uiWhen(inventory.CollectedAt))
	a.vmwareLog("%s", message)
	a.finishVMwareAction("connected", message)
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "selected": true})
}

func (a *application) vmwareIdleStatus() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.vmware.inventory != nil {
		return "connected"
	}
	return "idle"
}

func readVMwareInventoryFolder(folder string) (*vmInventory, error) {
	path := filepath.Join(folder, vmInventoryFile)
	info, err := os.Stat(path)
	if err != nil {
		return nil, errors.New("That folder has no " + vmInventoryFile + ". Choose a folder written by Read inventory.")
	}
	if info.Size() > 512<<20 {
		return nil, errors.New("The inventory file is too large.")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var inventory vmInventory
	if err := json.Unmarshal(stripUTF8BOM(data), &inventory); err != nil || inventory.Schema != 1 || inventory.Server == "" {
		return nil, errors.New("The inventory file could not be read.")
	}
	hypervUpdateOldWarnings(&inventory)
	// Readiness rules may have improved since the file was written.
	assessInventory(&inventory, time.Now())
	return &inventory, nil
}

func (a *application) handleVMwareInventory(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	a.mu.Lock()
	inventory, plan, serial := a.vmware.inventory, a.vmware.plan, a.vmware.inventorySerial
	a.mu.Unlock()
	if inventory == nil || plan == nil {
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "inventory": nil})
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "serial": serial, "inventory": inventory, "plan": plan, "sizing": sizePlan(*plan, inventory), "rolling": analyzeRolling(*plan, inventory), "scenarios": vmScenarios, "attention": vmDiscoveryWatch(inventory, time.Now())})
}

func (a *application) handleVMwarePlan(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	var input struct {
		Plan        vmPlan `json:"plan"`
		Suggest     bool   `json:"suggest"`
		WaveSize    int    `json:"waveSize"`
		ResetManual bool   `json:"resetManual"`
		// SuggestStages drafts a rolling plan's stages; KeepWaves keeps
		// the waves already set.
		SuggestStages bool `json:"suggestStages"`
		KeepWaves     bool `json:"keepWaves"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	a.mu.Lock()
	inventory, refusal := a.vmware.inventory, a.vmPlanSaveRefusalLocked()
	a.mu.Unlock()
	if refusal != "" {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": refusal})
		return
	}
	plan, err := validateVMPlan(input.Plan, inventory)
	if err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if input.Suggest {
		// 0 is Auto: about four waves of running servers.
		if input.WaveSize < 0 || input.WaveSize > 200 {
			input.WaveSize = 0
		}
		plan, _ = suggestWavesWith(plan, inventory, input.WaveSize, input.ResetManual)
	}
	if input.SuggestStages {
		if vmPlanScenario(plan) != vmScenarioRolling {
			writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Choose Reuse the existing hosts first."})
			return
		}
		plan = suggestRollingStages(plan, inventory, input.KeepWaves)
	}
	saveErr := a.saveVMwarePlan(plan)
	a.mu.Lock()
	if a.vmware.inventory == inventory {
		a.vmware.plan = &plan
	}
	a.mu.Unlock()
	result := map[string]any{"ok": true, "plan": plan, "sizing": sizePlan(plan, inventory), "rolling": analyzeRolling(plan, inventory), "scenarios": vmScenarios, "saved": saveErr == nil}
	if saveErr != nil {
		result["warning"] = "The plan is in use but could not be saved for next time: " + saveErr.Error()
	}
	writeJSON(response, http.StatusOK, result)
}

func (a *application) handleVMwareExportPlan(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) || !decodeVMwareRequest(response, request, nil) {
		return
	}
	if status, message := a.startVMwareAction("export"); status != 0 {
		writeJSON(response, status, map[string]any{"ok": false, "error": message})
		return
	}
	a.mu.Lock()
	inventory, plan, folder := a.vmware.inventory, a.vmware.plan, a.vmware.outputFolder
	a.mu.Unlock()
	if inventory == nil || plan == nil {
		a.finishVMwareAction(a.vmwareIdleStatus(), "")
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Read a VMware inventory first."})
		return
	}
	if folder == "" {
		folder = filepath.Join(a.vmwareOutputRoot(), "VMware_"+safeName(inventory.Server))
	}
	runbook, planCSV, err := writeVMwarePlanOutputs(folder, inventory, *plan, a.hvCheckRunbookVerification()...)
	if err != nil {
		a.finishVMwareAction("connected", "")
		writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "The runbook could not be written: " + err.Error()})
		return
	}
	a.mu.Lock()
	a.vmware.outputFolder, a.vmware.runbookPath, a.vmware.planCSVPath = folder, runbook, planCSV
	a.mu.Unlock()
	a.vmwareLog("Wrote the runbook and plan to %s.", folder)
	a.finishVMwareAction("connected", "Wrote the runbook and plan.")
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "runbookPath": runbook, "planCsvPath": planCSV})
}

// handleVMwareReset closes a Discovery connection: the one shown (Forget,
// or its tab's close button), or with server the tab of a connection that
// waits. Closing a tab keeps the trust in the server's certificate; Forget
// drops it too.
func (a *application) handleVMwareReset(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	var input struct {
		Server string `json:"server"`
		Tab    bool   `json:"tab"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	target := strings.TrimSpace(input.Server)
	activeServer := vmConnServer(a.vmware.activeConn())
	if target == "" {
		target = activeServer
	}
	what := "Forget"
	if input.Tab {
		what = "Closing the tab of " + target
	}
	if why := a.vmSessionSwitchRefusalLocked(what, target); why != "" {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": why})
		return
	}
	if !strings.EqualFold(target, activeServer) {
		// A waiting tab closes without touching the connection shown or
		// any step running on it.
		if !a.vmware.closeWaiting(target) {
			writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": target + " is not open in Discovery."})
			return
		}
		a.vmware.inventorySerial++
		_ = a.discoveryLastStore().Close(target, !input.Tab)
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "serial": a.vmware.inventorySerial})
		return
	}
	if a.vmwareBusyLocked() {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "Wait for the current step (" + vmActionName(a.vmware.action) + ") to finish."})
		return
	}
	logs, next, guest, guestSerial, guestMessage, compare, compareSerial, compareFolder := a.vmware.logs, a.vmware.nextLog, a.vmware.guestResult, a.vmware.guestSerial, a.vmware.guestMessage, a.vmware.compare, a.vmware.compareSerial, a.vmware.compareFolder
	serial := a.vmware.inventorySerial + 1
	forgotten := vmConnServer(a.vmware.activeConn())
	// Forget forgets the connection being reviewed; the tab beside it, if
	// any, is shown instead (rule 102). Logs and results stay.
	conns := a.vmware.vmConnFields
	conns.forgetActive()
	a.vmware = vmwareRuntime{logs: logs, nextLog: next, guestResult: guest, guestSerial: guestSerial, guestMessage: guestMessage, compare: compare, compareSerial: compareSerial, compareFolder: compareFolder, vmConnFields: conns}
	if a.vmware.inventorySerial < serial {
		a.vmware.inventorySerial = serial
	}
	if a.vmware.inventory != nil {
		a.vmware.status = "connected"
	}
	// Forget also drops what the next start would open and the trust in
	// this server's certificate. A remembered password is removed in
	// Help > Settings, which lists it.
	_ = a.discoveryLastStore().Close(forgotten, !input.Tab)
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "serial": a.vmware.inventorySerial})
}

// handleVMwareSwitch shows the other open Discovery connection (rule 91):
// the vCenter or ESXi connection and the Hyper-V host swap places without a
// new read, and every sign-in stays held. Migration plans find their
// inventory and sign-in in either place, so this runs beside a plan copy;
// it waits only for a VMware step, which works on the connection shown.
func (a *application) handleVMwareSwitch(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	var input struct {
		Server string `json:"server"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.vmware.action != "" {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "Wait for the current step (" + vmActionName(a.vmware.action) + ") to finish: it works on the inventory shown."})
		return
	}
	if !a.vmware.switchTo(strings.TrimSpace(input.Server)) {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": strings.TrimSpace(input.Server) + " is not open in Discovery. Read it first."})
		return
	}
	a.vmware.status = "connected"
	a.vmware.message = "Showing " + vmConnServer(a.vmware.activeConn()) + "."
	// The tab shown is the one that opens shown after a restart, so a source
	// picked in New migration or Build Hyper-V hosts is remembered (rule 138).
	if shown := a.vmware.activeConn(); vmConnServer(shown) != "" {
		server, hyperV := vmConnServer(shown), shown.kind() == vmConnKindHyperV
		go func() { _ = a.discoveryLastStore().Note(server, "", "", hyperV, time.Now()) }()
	}
	a.appendVMwareLogLocked(uiLogStamp(time.Now()) + " " + a.vmware.message)
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "serial": a.vmware.inventorySerial})
}

// ---- Guest pre-flight and fix-up -----------------------------------------

var (
	guestMACPattern        = regexp.MustCompile(`^[0-9A-F]{2}(-[0-9A-F]{2}){5}$`)
	guestProductKeyPattern = regexp.MustCompile(`^[A-Z0-9]{5}(-[A-Z0-9]{5}){4}$`)
	guestInstancePattern   = regexp.MustCompile(`^(PCI|VMBUS|USB)\\[A-Za-z0-9_&.{}\\#\-]{1,400}$`)
)

var guestModes = map[string]string{
	"capture":       "Capture",
	"status":        "Status",
	"apply":         "ApplyNetwork",
	"undo":          "UndoNetwork",
	"remove-ghosts": "RemoveGhostNics",
	"remove-tools":  "RemoveVmwareTools",
	"online-disks":  "OnlineDisks",
	"bitlocker":     "SaveBitLocker",
	"activate":      "Activate",
}

// guestChangingModes change this computer, so they need the typed computer
// name.
var guestChangingModes = map[string]bool{"apply": true, "undo": true, "remove-ghosts": true, "remove-tools": true, "online-disks": true, "bitlocker": true, "activate": true}

func (a *application) handleVMwareGuest(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	action := strings.TrimPrefix(request.URL.Path, "/api/vmware/guest/")
	if request.Method == http.MethodGet && (action == "" || action == "/api/vmware/guest") {
		a.mu.Lock()
		result, serial := a.vmware.guestResult, a.vmware.guestSerial
		a.mu.Unlock()
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "serial": serial, "result": result})
		return
	}
	mode, known := guestModes[action]
	if !known {
		writeJSON(response, http.StatusNotFound, map[string]any{"ok": false, "error": "Unknown guest action."})
		return
	}
	var input struct {
		Confirm string            `json:"confirm"`
		Items   []json.RawMessage `json:"items"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	a.mu.Lock()
	target := a.guestRemote
	a.mu.Unlock()
	if target.Mode == "" {
		target.Mode = "local"
	}
	// PowerShell Direct needs Hyper-V administrator rights here; remoting
	// uses the typed account (or this one) on the other computer.
	if !a.admin && (target.Mode == "local" || target.Mode == "direct") {
		writeJSON(response, http.StatusForbidden, map[string]any{"ok": false, "error": "The guest checks need administrator rights. Close the application and run it as administrator."})
		return
	}
	label := guestTargetLabel(target, a.computerName)
	if guestChangingModes[action] && !strings.EqualFold(strings.TrimSpace(input.Confirm), label) {
		what := "this computer's name"
		if target.Mode != "local" {
			what = "the name of the machine being changed"
		}
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Type " + what + ", " + label + ", to confirm."})
		return
	}
	plan, err := validateGuestItems(action, input.Items)
	if err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if status, message := a.startVMwareAction("guest-" + action); status != 0 {
		writeJSON(response, status, map[string]any{"ok": false, "error": message})
		return
	}
	a.mu.Lock()
	a.vmware.guestMessage, a.vmware.guestError = guestRunningMessage(action), false
	a.mu.Unlock()
	go func() {
		result, err := a.runGuestEngine(mode, plan)
		if err == nil && action != "status" && action != "capture" {
			// Show the effect of a change straight away.
			if status, statusErr := a.runGuestEngine("Status", nil); statusErr == nil {
				a.mu.Lock()
				a.vmware.guestResult = status
				a.vmware.guestSerial++
				a.mu.Unlock()
			}
		}
		a.mu.Lock()
		if err != nil {
			a.vmware.guestMessage, a.vmware.guestError = err.Error(), true
		} else {
			a.vmware.guestMessage = guestDoneMessage(action, result)
			if action == "status" || action == "capture" {
				a.vmware.guestResult = result
				a.vmware.guestSerial++
			}
		}
		message := a.vmware.guestMessage
		a.mu.Unlock()
		if action == "capture" && err == nil {
			// Read the comparison view too, so the tab shows the capture and the current state.
			if status, statusErr := a.runGuestEngine("Status", nil); statusErr == nil {
				a.mu.Lock()
				a.vmware.guestResult = status
				a.vmware.guestSerial++
				a.mu.Unlock()
			}
		}
		if err == nil {
			if vm := guestFixTargetVM(target, a.fixups.Get); vm != "" && a.fixups.NoteManual(vm, action, message, time.Now()) {
				a.vmwareLogFor(vm, "%s: %s step recorded on its fix-up status.", vm, guestFixManualSteps[action])
				if fix := a.fixups.Get(vm); fix != nil && fix.State == guestFixDone && action == "apply" {
					go a.markSourceAfterFixup(vm)
				}
			}
		}
		a.finishVMwareAction(a.vmwareIdleStatus(), "")
		a.vmwareLog("%s", message)
	}()
	writeJSON(response, http.StatusAccepted, map[string]any{"ok": true})
}

func guestRunningMessage(action string) string {
	return map[string]string{
		"capture": "Recording this VM's settings.", "status": "Reading this VM's current state.", "apply": "Putting back the IP settings.",
		"undo": "Restoring the adapter settings saved before the change.", "remove-ghosts": "Removing hidden network adapters.",
		"remove-tools": "Removing VMware Tools. This can take a few minutes.", "online-disks": "Bringing disks online.",
		"bitlocker": "Saving the BitLocker recovery keys and suspending BitLocker.",
	}[action]
}

func guestDoneMessage(action string, result json.RawMessage) string {
	switch action {
	case "capture":
		return "Recorded this VM's settings. Keep this application on the VM: after cutover, open this tab again to put them back."
	case "status":
		return "Read this VM's current state."
	case "apply":
		return "Put back the IP settings. Check the results below."
	case "undo":
		return "Restored the adapter settings saved before the change."
	case "remove-ghosts":
		return "Removed the hidden network adapters."
	case "remove-tools":
		var data struct {
			RestartRequired bool   `json:"RestartRequired"`
			AlreadyRemoved  bool   `json:"AlreadyRemoved"`
			Disabled        bool   `json:"Disabled"`
			Message         string `json:"Message"`
		}
		_ = json.Unmarshal(result, &data)
		if data.Disabled && data.Message != "" {
			if strings.Contains(data.Message, "Restart the VM to finish") {
				return data.Message
			}
			return data.Message + " Restart the VM to finish."
		}
		if data.AlreadyRemoved {
			return "VMware Tools was already removed."
		}
		if data.RestartRequired {
			return "Removed VMware Tools. Restart the VM to finish."
		}
		return "Removed VMware Tools."
	case "online-disks":
		return "Brought the chosen disks online."
	case "bitlocker":
		var saved struct {
			NoBitLocker bool
			KeyFile     string
			Suspended   []string
		}
		if json.Unmarshal(result, &saved) == nil {
			if saved.NoBitLocker {
				return "BitLocker is not on, so there were no keys to save."
			}
			suspended := "BitLocker was already suspended."
			if len(saved.Suspended) > 0 {
				suspended = "Suspended BitLocker on " + strings.Join(saved.Suspended, ", ") + " until it is resumed."
			}
			return "Saved the BitLocker recovery keys to " + saved.KeyFile + ". " + suspended + " Keep that file safe and delete it after the move."
		}
		return "Saved the BitLocker recovery keys."
	}
	return "Done."
}

// validateGuestItems checks the items the page sends and returns the plan
// file the engine reads.
func validateGuestItems(action string, items []json.RawMessage) ([]byte, error) {
	switch action {
	case "capture", "status", "undo", "remove-tools", "bitlocker":
		return nil, nil
	case "activate":
		if len(items) == 0 {
			return nil, nil // activate with the key already installed
		}
		if len(items) > 1 {
			return nil, errors.New("Enter one product key.")
		}
	}
	if len(items) == 0 || len(items) > 64 {
		return nil, errors.New("Choose at least one item.")
	}
	clean := []map[string]any{}
	for _, raw := range items {
		switch action {
		case "apply":
			var item struct {
				Capture        string `json:"capture"`
				InterfaceIndex int    `json:"interfaceIndex"`
				Rename         bool   `json:"rename"`
			}
			if json.Unmarshal(raw, &item) != nil || !guestMACPattern.MatchString(strings.ToUpper(item.Capture)) || item.InterfaceIndex <= 0 || item.InterfaceIndex > 1<<24 {
				return nil, errors.New("Choose a new adapter for each old adapter.")
			}
			clean = append(clean, map[string]any{"capture": strings.ToUpper(item.Capture), "interfaceIndex": item.InterfaceIndex, "rename": item.Rename})
		case "remove-ghosts":
			var item struct {
				InstanceID string `json:"instanceId"`
			}
			if json.Unmarshal(raw, &item) != nil || !guestInstancePattern.MatchString(item.InstanceID) {
				return nil, errors.New("Choose hidden adapters from the list.")
			}
			clean = append(clean, map[string]any{"instanceId": item.InstanceID})
		case "activate":
			var item struct {
				ProductKey string `json:"productKey"`
			}
			key := ""
			if json.Unmarshal(raw, &item) == nil {
				key = strings.ToUpper(strings.TrimSpace(item.ProductKey))
			}
			if !guestProductKeyPattern.MatchString(key) {
				return nil, errors.New("Type the product key as XXXXX-XXXXX-XXXXX-XXXXX-XXXXX.")
			}
			clean = append(clean, map[string]any{"productKey": key})
		case "online-disks":
			var item struct {
				Number int `json:"number"`
			}
			if json.Unmarshal(raw, &item) != nil || item.Number < 0 || item.Number > 4096 {
				return nil, errors.New("Choose disks from the list.")
			}
			clean = append(clean, map[string]any{"number": item.Number})
		}
	}
	return json.Marshal(map[string]any{"items": clean})
}

func (a *application) runGuestEngine(mode string, plan []byte) (json.RawMessage, error) {
	a.mu.Lock()
	target := a.guestRemote
	a.mu.Unlock()
	if target.Mode != "" && target.Mode != "local" {
		result, err := a.runGuestRemote(target, mode, plan)
		return result, guestNotOnHostError(target, a.computerName, err)
	}
	runtimeDir, script, err := a.prepareRestoreEngineNamed("Guest-", guestEngineName)
	if err != nil {
		return nil, fmt.Errorf("the guest engine could not be prepared: %v", err)
	}
	defer os.RemoveAll(runtimeDir)
	work := a.guestWorkPath()
	if err := os.MkdirAll(work, 0700); err != nil {
		return nil, err
	}
	resultPath := filepath.Join(runtimeDir, "Result.json")
	arguments := []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", script, "-Mode", mode, "-WorkPath", work, "-ResultPath", resultPath}
	if mode == "Capture" {
		arguments = append(arguments, "-ExportPath", a.vmwareOutputFolder("Guest-Capture_"+safeName(a.computerName)))
	}
	if mode == "SaveBitLocker" {
		arguments = append(arguments, "-ExportPath", a.vmwareOutputFolder("BitLocker-Keys_"+safeName(a.computerName)))
	}
	if plan != nil {
		planPath := filepath.Join(runtimeDir, "Plan.json")
		if err := os.WriteFile(planPath, plan, 0600); err != nil {
			return nil, err
		}
		arguments = append(arguments, "-PlanPath", planPath)
	}
	command := exec.Command(a.powerShellPath, arguments...)
	waitErr := a.runEngineProcess(command, func(line string) {
		a.mu.Lock()
		a.appendVMwareLogLocked(line)
		a.mu.Unlock()
	}, func(*exec.Cmd) {})
	data, readErr := os.ReadFile(resultPath)
	if readErr != nil {
		if waitErr != nil {
			return nil, fmt.Errorf("the guest engine stopped: %v", waitErr)
		}
		return nil, errors.New("the guest engine wrote no result")
	}
	var envelope struct {
		OK     bool            `json:"ok"`
		Error  string          `json:"error"`
		Result json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(stripUTF8BOM(data), &envelope); err != nil {
		return nil, errors.New("the guest engine's result could not be read")
	}
	if !envelope.OK {
		return nil, errors.New(vmNonEmpty(envelope.Error, "The step failed."))
	}
	return envelope.Result, nil
}

// handleVMwareGuestLoad copies a capture saved elsewhere (for example the
// copy written to the output folder) into this account's work folder.
func (a *application) handleVMwareGuestLoad(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) || !decodeVMwareRequest(response, request, nil) {
		return
	}
	if status, message := a.startVMwareAction("guest-load"); status != 0 {
		writeJSON(response, status, map[string]any{"ok": false, "error": message})
		return
	}
	defer a.finishVMwareAction(a.vmwareIdleStatus(), "")
	selected, ok, err := chooseFolder("Choose the folder that holds the Guest-Capture file recorded on this VM before cutover.")
	if err != nil {
		writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if !ok {
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "selected": false})
		return
	}
	matches, _ := filepath.Glob(filepath.Join(selected, "Guest-Capture*.json"))
	newest, newestTime := "", time.Time{}
	for _, match := range matches {
		if info, err := os.Stat(match); err == nil && info.Size() < 32<<20 && info.ModTime().After(newestTime) {
			newest, newestTime = match, info.ModTime()
		}
	}
	if newest == "" {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "That folder has no Guest-Capture file."})
		return
	}
	data, err := os.ReadFile(newest)
	if err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	var capture struct {
		Schema int `json:"Schema"`
		State  struct {
			ComputerName string `json:"ComputerName"`
		} `json:"State"`
	}
	if json.Unmarshal(stripUTF8BOM(data), &capture) != nil || capture.Schema != 1 || capture.State.ComputerName == "" {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "The file is not a guest capture."})
		return
	}
	a.mu.Lock()
	remote := a.guestRemote
	a.mu.Unlock()
	if remote.Mode != "" && remote.Mode != "local" {
		// For another machine the console keeps the recording and hands it
		// to the guest engine there at each run.
		var whole any
		if json.Unmarshal(stripUTF8BOM(data), &whole) != nil {
			writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "The file is not a guest capture."})
			return
		}
		if _, err := a.writeGuestCapture(whole, "Guest-Capture.json", remote.VM, remote.Computer, capture.State.ComputerName); err != nil {
			writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "The capture could not be saved."})
			return
		}
		a.vmwareLog("Loaded the capture %s for %s.", newest, guestTargetLabel(remote, a.computerName))
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "selected": true})
		return
	}
	if !strings.EqualFold(capture.State.ComputerName, a.computerName) {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "That capture was recorded on " + capture.State.ComputerName + ", not on this computer (" + a.computerName + ")."})
		return
	}
	work := a.guestWorkPath()
	if err := os.MkdirAll(work, 0700); err != nil {
		writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	target := filepath.Join(work, "Guest-Capture.json")
	if err := os.WriteFile(target+".tmp", data, 0600); err != nil || atomicReplaceFile(target+".tmp", target) != nil {
		writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "The capture could not be saved."})
		return
	}
	a.vmwareLog("Loaded the capture %s.", newest)
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "selected": true})
}

// ---- Before and after comparison -----------------------------------------

func (a *application) handleVMwareCompareBrowse(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	var input struct {
		Side string `json:"side"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	if !a.beginCriticalOperation() {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "An update is being installed."})
		return
	}
	defer a.endCriticalOperation()
	title := "Choose the inventory package collected BEFORE the move (the folder that contains 00-Summary)."
	if input.Side == "after" {
		title = "Choose the inventory package collected AFTER the move (the folder that contains 00-Summary)."
	}
	selected, ok, err := chooseFolder(title)
	if err != nil {
		writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if !ok {
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "selected": false})
		return
	}
	pkg, err := openComparePackage(selected)
	if err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	pkg.Close()
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "selected": true, "path": pkg.Path, "computer": pkg.Computer, "collectedAt": pkg.CollectedAt})
}

func (a *application) handleVMwareCompare(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method == http.MethodGet {
		a.mu.Lock()
		result, serial := a.vmware.compare, a.vmware.compareSerial
		a.mu.Unlock()
		if result == nil {
			writeJSON(response, http.StatusOK, map[string]any{"ok": true, "serial": serial, "result": nil})
			return
		}
		datasets := []map[string]any{}
		for _, dataset := range result.Datasets {
			changes := dataset.Changes
			if len(changes) > 300 {
				changes = changes[:300]
			}
			datasets = append(datasets, map[string]any{"key": dataset.Key, "label": dataset.Label, "available": dataset.Available, "note": dataset.Note, "beforeCount": dataset.BeforeCount, "afterCount": dataset.AfterCount, "added": dataset.Added, "removed": dataset.Removed, "changed": dataset.Changed, "expected": dataset.Expected, "changes": changes, "more": len(dataset.Changes) - len(changes)})
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "serial": serial, "result": result, "datasets": datasets})
		return
	}
	var input struct {
		Before string `json:"before"`
		After  string `json:"after"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	before, after := strings.TrimSpace(input.Before), strings.TrimSpace(input.After)
	if !filepath.IsAbs(before) || !filepath.IsAbs(after) {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Choose the package from before the move and the one from after."})
		return
	}
	if status, message := a.startVMwareAction("compare"); status != 0 {
		writeJSON(response, status, map[string]any{"ok": false, "error": message})
		return
	}
	a.mu.Lock()
	a.vmware.compareError = ""
	a.mu.Unlock()
	go func() {
		result, err := comparePackages(before, after)
		if err == nil {
			folder := a.vmwareOutputFolder("Comparison_" + safeName(result.After.Computer))
			if writeErr := writeCompareOutputs(folder, result, before, after); writeErr != nil {
				a.vmwareLog("The comparison report could not be written: %v", writeErr)
			} else {
				a.mu.Lock()
				a.vmware.compareFolder = folder
				a.mu.Unlock()
			}
		}
		a.mu.Lock()
		if err != nil {
			a.vmware.compareError = err.Error()
		} else {
			a.vmware.compare = result
			a.vmware.compareSerial++
		}
		a.mu.Unlock()
		if err != nil {
			a.vmwareLog("Comparison failed: %v", err)
		} else {
			a.vmwareLog("Compared %s with %s: %d change(s), %d need attention.", result.Before.Computer, result.After.Computer, result.ChangeCount, result.AttentionCount)
		}
		a.finishVMwareAction(a.vmwareIdleStatus(), "")
	}()
	writeJSON(response, http.StatusAccepted, map[string]any{"ok": true})
}

// vmwareOpenTarget resolves an /api/open kind owned by the VMware tab.
func (a *application) vmwareOpenTarget(kind string) (target string, folder bool, known bool) {
	for _, ext := range []string{"docx", "pdf"} {
		if strings.HasPrefix(kind, "planverify"+ext+":") {
			target, _, _ := a.vmwareOpenTarget("planverify:" + strings.TrimPrefix(kind, "planverify"+ext+":"))
			if target == "" {
				return "", false, true
			}
			return strings.TrimSuffix(target, ".html") + "." + ext, false, true
		}
	}
	if strings.HasPrefix(kind, "planverify:") {
		// A plan VM's last verification report, by plan and VM ID (the
		// kind arrives in lower case). Asked before a.mu is taken, because
		// the runner's lock comes first.
		parts := strings.SplitN(strings.TrimPrefix(kind, "planverify:"), "|", 2)
		a.mu.Lock()
		runner := a.plans.runner
		a.mu.Unlock()
		if len(parts) == 2 && runner != nil {
			return runner.VerifyReport(parts[0], parts[1]), false, true
		}
		return "", false, true
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if strings.HasPrefix(kind, "vmlog:") {
		// One VM's own log, by the VM's name: the file name is made safe
		// by vmLogFileName, so it never points outside the logs folder.
		logs := a.vmLogFilesLocked()
		if logs == nil {
			return "", false, true
		}
		return logs.Path(strings.TrimPrefix(kind, "vmlog:")), false, true
	}
	if kind == "vmlogfolder" || kind == "vmwarelogfile" {
		logs := a.vmLogFilesLocked()
		if logs == nil {
			return "", false, true
		}
		if kind == "vmwarelogfile" {
			return logs.SharedPath(), false, true
		}
		_ = os.MkdirAll(logs.Folder(), 0700)
		return logs.Folder(), true, true
	}
	if strings.HasPrefix(kind, "statusreport:") {
		// One file of the last Write status report, by its place in that
		// list only (never a path from the page).
		if n, err := strconv.Atoi(strings.TrimPrefix(kind, "statusreport:")); err == nil && n >= 0 && n < len(a.servers.reports) {
			return a.servers.reports[n], false, true
		}
		return "", false, true
	}
	if strings.HasPrefix(kind, "rollbacklog:") {
		// A rollback's own log, by its record's ID only (never a path from
		// the page).
		for _, rec := range a.rollback.list {
			if rec.ID == strings.TrimPrefix(kind, "rollbacklog:") {
				return rec.LogPath, false, true
			}
		}
		return "", false, true
	}
	switch kind {
	case "vmwarereport":
		return a.vmware.reportPath, false, true
	case "vmwarediscovery":
		return vmDiscoveryReportFor(a.vmware.reportPath), false, true
	case "vmwarereportdocx":
		return vmReportBeside(a.vmware.reportPath, vmReportDocx), false, true
	case "vmwarereportpdf":
		return vmReportBeside(a.vmware.reportPath, vmReportPDF), false, true
	case "vmwarefolder":
		return a.vmware.outputFolder, true, true
	case "receiverlog":
		return a.vmReceiverLogPath(), false, true
	case "vddklog":
		// VixDiskLib's own log once VDDK has started, else its folder.
		if path := vddkLogPath(); path != "" {
			return path, false, true
		}
		return filepath.Join(os.Getenv("LOCALAPPDATA"), appName, "VMware", "VDDK", "Temp"), true, true
	case "vmwarerunbook":
		return a.vmware.runbookPath, false, true
	case "hvbuildreport":
		return a.hvBuild.report, false, true
	case "hvcheckreport":
		return a.hvBuild.verifyReport, false, true
	case "asreport":
		return a.servers.report, false, true
	case "supportbundle":
		if a.support.path == "" {
			return "", true, true
		}
		return filepath.Dir(a.support.path), true, true
	case "asreportfolder":
		if a.servers.report == "" {
			return "", true, true
		}
		return filepath.Dir(a.servers.report), true, true
	case "hvcheckreportdocx":
		if a.hvBuild.verifyReport == "" {
			return "", false, true
		}
		return strings.TrimSuffix(a.hvBuild.verifyReport, ".html") + ".docx", false, true
	case "hvcheckreportpdf":
		if a.hvBuild.verifyReport == "" {
			return "", false, true
		}
		return strings.TrimSuffix(a.hvBuild.verifyReport, ".html") + ".pdf", false, true
	case "hvbuildstoragereport":
		return a.hvBuild.storageReport, false, true
	case "hvbuildfolder":
		return a.hvBuild.folder, true, true
	case "hvbuildfirstboot":
		if a.hvBuild.firstBoot.lastBuilt == "" {
			return "", true, true
		}
		return filepath.Dir(a.hvBuild.firstBoot.lastBuilt), true, true
	case "replrunbook":
		return a.repl.runbook, false, true
	case "replrunbookdocx":
		if a.repl.runbook == "" {
			return "", false, true
		}
		return filepath.Join(filepath.Dir(a.repl.runbook), replRunbookDocx), false, true
	case "replfolder":
		if a.repl.runbook == "" {
			return "", true, true
		}
		return filepath.Dir(a.repl.runbook), true, true
	case "vmwarerunbookdocx":
		return vmRunbookDocxFor(a.vmware.runbookPath), false, true
	case "vmwarerunbookpdf":
		return vmRunbookPDFFor(vmRunbookDocxFor(a.vmware.runbookPath)), false, true
	case "replrunbookpdf":
		if a.repl.runbook == "" {
			return "", false, true
		}
		return filepath.Join(filepath.Dir(a.repl.runbook), vmRunbookPDFFor(replRunbookDocx)), false, true
	case "vmwareplancsv":
		return a.vmware.planCSVPath, false, true
	case "guestfolder":
		return a.guestWorkPath(), true, true
	case "comparereport":
		if a.vmware.compare != nil {
			return a.vmware.compare.ReportPath, false, true
		}
		return "", false, true
	case "comparereportdocx", "comparereportpdf":
		if a.vmware.compare != nil && a.vmware.compare.ReportPath != "" {
			return strings.TrimSuffix(a.vmware.compare.ReportPath, ".html") + "." + strings.TrimPrefix(kind, "comparereport"), false, true
		}
		return "", false, true
	case "comparefolder":
		return a.vmware.compareFolder, true, true
	case "convertfolder":
		if a.convert.target == "" {
			return "", true, true
		}
		return filepath.Dir(a.convert.target), true, true
	case "receivefolder":
		if a.vmReceive.receiver != nil {
			return a.vmReceive.receiver.Folder(), true, true
		}
		return "", true, true
	}
	return "", false, false
}

// handleVMwarePrepare runs the opt-in prepare-source steps on one VM: the
// only requests that change vSphere. The typed VM name is checked here, the
// VM's current settings are saved first, and a running step is never
// interrupted (vSphere tasks finish on the server either way).
func (a *application) handleVMwarePrepare(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	var input struct {
		VMID    string                  `json:"vmId"`
		Confirm string                  `json:"confirm"`
		Steps   vmPrepareSteps          `json:"steps"`
		Items   []vmPrepareBatchRequest `json:"items"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	if len(input.Items) > 0 {
		a.prepareVMwareBatch(response, input.Items, input.Confirm)
		return
	}
	if !input.Steps.any() {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Choose at least one step."})
		return
	}
	a.mu.Lock()
	inventory, server, user, password, thumbprint := a.vmware.inventory, a.vmware.server, a.vmware.account, a.vmware.password, a.vmware.thumbprint
	a.mu.Unlock()
	if inventory == nil || password == "" || !strings.EqualFold(inventory.Server, server) {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Sign in to vCenter or ESXi in Discovery first. A saved read opened from a folder cannot change anything."})
		return
	}
	var target *vmMachine
	for index := range inventory.VMs {
		if inventory.VMs[index].ID == input.VMID {
			target = &inventory.VMs[index]
		}
	}
	if target == nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "That VM was not found when its server was last read. Read the server again in Discovery, then try again."})
		return
	}
	if !strings.EqualFold(strings.TrimSpace(input.Confirm), target.Name) {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Type the VM's name exactly to confirm: " + target.Name})
		return
	}
	name, id := target.Name, target.ID
	if status, message := a.startVMwareAction("prepare"); status != 0 {
		writeJSON(response, status, map[string]any{"ok": false, "error": message})
		return
	}
	a.mu.Lock()
	a.vmware.status = "preparing"
	a.vmware.message = "Preparing " + name + "."
	a.vmware.prepareError = ""
	// One item, so the VM's page and the VM list show its live progress.
	started := time.Now()
	a.vmware.prepareBatch = []vmPrepareBatchItem{{ID: id, VM: name, Steps: input.Steps, State: "running", Percent: -1, StartedAt: &started, Done: []string{}, Skipped: []string{}}}
	a.mu.Unlock()
	a.vmwareLog("Preparing %s: %s.", name, strings.Join(vmPrepareStepNames(input.Steps), ", "))
	go func() {
		folder := filepath.Join(a.vmwareRoot(), safeName(strings.ToLower(server)), "Prepare")
		live := func(change func(*vmPrepareBatchItem)) {
			a.mu.Lock()
			for index := range a.vmware.prepareBatch {
				if a.vmware.prepareBatch[index].ID == id && a.vmware.prepareBatch[index].State == "running" {
					change(&a.vmware.prepareBatch[index])
				}
			}
			a.mu.Unlock()
		}
		step, percent := a.prepareLiveReports(name, live)
		result, err := prepareVSphereVMWith(context.Background(), vmConnectOptions{Server: server, User: user, Password: password, Thumbprint: thumbprint, UserAgent: displayName + " " + appVersion, AppVersion: appVersion}, id, name, input.Steps, folder, step, percent)
		password = ""
		ended := time.Now()
		a.mu.Lock()
		for index := range a.vmware.prepareBatch {
			if entry := &a.vmware.prepareBatch[index]; entry.ID == id {
				entry.EndedAt, entry.Step, entry.Percent, entry.Task = &ended, "", -1, ""
				entry.Done, entry.Skipped = append([]string{}, result.Done...), append([]string{}, result.Skipped...)
				if err != nil {
					entry.State, entry.Error = "failed", err.Error()
				} else {
					entry.State = "done"
				}
			}
		}
		a.vmware.prepare = &result
		a.vmware.prepareSerial++
		if err != nil {
			a.vmware.prepareError = err.Error()
		}
		a.applyPrepareResultLocked(id, result)
		a.mu.Unlock()
		for _, line := range append(result.Done, result.Skipped...) {
			a.vmwareLog("%s", line)
		}
		if err != nil {
			a.vmwareLog("%s", err.Error())
			a.finishVMwareAction("connected", "Preparing "+name+" stopped: "+err.Error())
			return
		}
		a.finishVMwareAction("connected", "Prepared "+name+".")
	}()
	writeJSON(response, http.StatusAccepted, map[string]any{"ok": true})
}

// prepareLiveReports gives a prepare's step and percent callbacks: each
// logs and updates the running item through live. Percentages are logged
// once per tenth so a long task leaves a trail without flooding the log.
func (a *application) prepareLiveReports(vm string, live func(func(*vmPrepareBatchItem))) (func(string), func(string, int)) {
	lastTask, lastLogged := "", -1
	step := func(text string) {
		a.vmwareLog("%s", text)
		live(func(entry *vmPrepareBatchItem) { vmPrepareItemStep(entry, text) })
	}
	percent := func(task string, percent int) {
		live(func(entry *vmPrepareBatchItem) { vmPrepareItemPercent(entry, task, percent) })
		if task != lastTask || percent/10 != lastLogged/10 {
			lastTask, lastLogged = task, percent
			a.vmwareLog("%s: %s, %d%% done.", vm, strings.ToLower(task[:1])+task[1:], percent)
		}
	}
	return step, percent
}

// applyPrepareResultLocked reflects what a prepare changed in the inventory
// so readiness is checked again. Caller holds a.mu.
func (a *application) applyPrepareResultLocked(id string, result vmPrepareResult) {
	if vmApplyPrepareResult(a.vmware.inventory, id, result, time.Now()) {
		a.vmware.inventorySerial++
	}
}

// prepareVMwareBatch runs Prepare on VMware for many VMs, one after another,
// after one typed confirmation of the batch (vmware_bulk.go).
func (a *application) prepareVMwareBatch(response http.ResponseWriter, requests []vmPrepareBatchRequest, confirm string) {
	a.mu.Lock()
	inventory, server, user, password, thumbprint := a.vmware.inventory, a.vmware.server, a.vmware.account, a.vmware.password, a.vmware.thumbprint
	a.mu.Unlock()
	if inventory == nil || password == "" || !strings.EqualFold(inventory.Server, server) {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Sign in to vCenter or ESXi in Discovery first. A saved read opened from a folder cannot change anything."})
		return
	}
	items, err := vmPlanPrepareBatch(inventory, requests, confirm)
	if err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if status, message := a.startVMwareAction("prepare"); status != 0 {
		writeJSON(response, status, map[string]any{"ok": false, "error": message})
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	label := vmPrepareBatchConfirmText(len(items))
	a.mu.Lock()
	a.vmware.cancel = cancel
	a.vmware.status = "preparing"
	a.vmware.message = "Preparing " + label + ", one at a time."
	a.vmware.prepareError = ""
	a.vmware.prepareBatch = append([]vmPrepareBatchItem{}, items...)
	a.mu.Unlock()
	a.vmwareLog("Preparing %s one at a time.", label)
	go func() {
		defer cancel()
		folder := filepath.Join(a.vmwareRoot(), safeName(strings.ToLower(server)), "Prepare")
		options := vmConnectOptions{Server: server, User: user, Password: password, Thumbprint: thumbprint, UserAgent: displayName + " " + appVersion, AppVersion: appVersion}
		done, failed, stopped := vmPrepareBatchRun(ctx, items, func(item vmPrepareBatchItem) (vmPrepareResult, error) {
			a.vmwareLog("Preparing %s: %s.", item.VM, strings.Join(vmPrepareStepNames(item.Steps), ", "))
			// Each VM runs to the end even if Stop is pressed meanwhile.
			live := func(change func(*vmPrepareBatchItem)) {
				a.mu.Lock()
				for index := range a.vmware.prepareBatch {
					if a.vmware.prepareBatch[index].ID == item.ID && a.vmware.prepareBatch[index].State == "running" {
						change(&a.vmware.prepareBatch[index])
					}
				}
				a.mu.Unlock()
			}
			step, percent := a.prepareLiveReports(item.VM, live)
			result, err := prepareVSphereVMWith(context.Background(), options, item.ID, item.VM, item.Steps, folder, step, percent)
			for _, line := range append(append([]string{}, result.Done...), result.Skipped...) {
				a.vmwareLog("%s: %s", item.VM, line)
			}
			if err != nil {
				a.vmwareLog("%s: %s", item.VM, err.Error())
			}
			a.mu.Lock()
			a.applyPrepareResultLocked(item.ID, result)
			a.mu.Unlock()
			return result, err
		}, func(list []vmPrepareBatchItem) {
			a.mu.Lock()
			a.vmware.prepareBatch = list
			a.mu.Unlock()
		})
		options.Password, password = "", ""
		message := fmt.Sprintf("Prepared %d of %d VMs.", done, len(items))
		if failed > 0 {
			message += fmt.Sprintf(" %d failed: see each VM's result.", failed)
		}
		if stopped > 0 {
			message += fmt.Sprintf(" Stopped before %d.", stopped)
		}
		a.mu.Lock()
		a.vmware.prepareSerial++
		a.mu.Unlock()
		a.vmwareLog("%s", message)
		a.finishVMwareAction("connected", message)
	}()
	writeJSON(response, http.StatusAccepted, map[string]any{"ok": true})
}

// copyTransfers is the live list of disks this computer is sending or
// moving, for the Disk copy and Move views.
func (a *application) copyTransfers() *vmTransferBoard {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.transfers == nil {
		a.transfers = newVMTransferBoard()
	}
	return a.transfers
}

// forgetMoveTransfers drops the finished copies of VMs taken out of a
// plan or of a deleted plan, so All jobs and servers lists them again only
// as what they are now (Not configured, or in a new plan).
func (a *application) forgetMoveTransfers(vmIDs []string) {
	board := a.copyTransfers()
	for _, id := range vmIDs {
		if id != "" {
			board.Forget("move-" + id + "|")
		}
	}
}

// moveProgress reports a move round's disks to the live list. Every disk
// of the round shares the returned prefix, so the round ends them together.
func (a *application) moveProgress(ctx context.Context, vm vmMachine, target string) (func(string, vmCopyProgress), string) {
	board, prefix, plan := a.copyTransfers(), "move-"+vm.ID+"|", vmPlanFrom(ctx)
	return func(disk string, p vmCopyProgress) {
		board.Report(vmTransfer{ID: prefix + disk, Kind: "move", Label: vm.Name + ": " + disk, Source: vm.Name + " (" + disk + ")", Target: target, Plan: plan}, p)
	}, prefix
}

// discoveryLastStore is what Discovery opens with after a restart: the last
// server, its user and inventory folder, and trusted thumbprints.
func (a *application) discoveryLastStore() *discoveryLast {
	vcRememberInit.Lock()
	defer vcRememberInit.Unlock()
	if a.discoveryLast == nil {
		a.discoveryLast = newDiscoveryLast(filepath.Join(a.update.settingsDir, "discovery-last.json"))
	}
	return a.discoveryLast
}

// reopenLastDiscovery opens the inventory Discovery read last, and every
// tab that was open beside it (rule 102), once, when the application starts
// and nothing else is open. It only reads the saved files: signing in again
// is the remembered sign-in's job.
func (a *application) reopenLastDiscovery() {
	last := a.discoveryLastStore().Last()
	if last.Server == "" || last.Folder == "" {
		return
	}
	inventory, err := readVMwareInventoryFolder(last.Folder)
	if err != nil || !strings.EqualFold(inventory.Server, last.Server) {
		return
	}
	a.applySavedPreflight(inventory)
	a.archiveInventory(inventory)
	plan := a.loadVMwarePlan(inventory)
	// The tabs open beside it, in the order they were opened.
	waiting := []vmConnection{}
	for _, also := range last.Open {
		if also.Folder == "" {
			continue
		}
		other, err := readVMwareInventoryFolder(also.Folder)
		if err != nil || !strings.EqualFold(other.Server, also.Server) || strings.EqualFold(other.ServerType, hypervServerType) != also.HyperV {
			continue
		}
		a.applySavedPreflight(other)
		otherPlan := a.loadVMwarePlan(other)
		waiting = append(waiting, vmConnection{server: other.Server, inventory: other, plan: &otherPlan, outputFolder: filepath.Clean(also.Folder),
			reportPath: existingFile(filepath.Join(also.Folder, vmReadinessReport)), runbookPath: existingFile(filepath.Join(also.Folder, vmRunbookReport)), planCSVPath: existingFile(filepath.Join(also.Folder, vmPlanCSV))})
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.vmware.inventory != nil || a.vmware.server != "" || len(a.vmware.others) > 0 || a.vmware.action != "" || a.plans.copying != nil || a.closing || a.installing {
		return
	}
	for _, c := range waiting {
		if len(a.vmware.others)+1 < vmMaxConnections {
			a.vmware.keepWaiting(c)
		}
	}
	a.vmware.server, a.vmware.account, a.vmware.password, a.vmware.thumbprint, a.vmware.certificate = inventory.Server, "", "", "", nil
	a.vmware.inventory = inventory
	a.vmware.inventorySerial++
	a.vmware.plan = &plan
	a.vmware.outputFolder = filepath.Clean(last.Folder)
	a.vmware.reportPath = existingFile(filepath.Join(last.Folder, vmReadinessReport))
	a.vmware.runbookPath = existingFile(filepath.Join(last.Folder, vmRunbookReport))
	a.vmware.planCSVPath = existingFile(filepath.Join(last.Folder, vmPlanCSV))
	a.vmware.status = "connected"
	a.vmware.message = fmt.Sprintf("Opened the inventory of %s read on %s, the one open when the application last ran.", inventory.Server, uiWhen(inventory.CollectedAt))
	if len(a.vmware.others) > 0 {
		a.vmware.message += fmt.Sprintf(" %d other tab(s) opened beside it.", len(a.vmware.others))
	}
	a.appendVMwareLogLocked(uiLogStamp(time.Now()) + " " + a.vmware.message)
}

// savedInventories is every discovery folder's inventory on this computer:
// the output folder's VMware_ and HyperV_ folders, the folders Discovery
// last opened and the folders of the open tabs.
func (a *application) savedInventories() []vmSavedInventory {
	folders := hostArchiveScanFolders(a.vmwareOutputRoot())
	last := a.discoveryLastStore().Last()
	if last.Folder != "" {
		folders = append(folders, last.Folder)
	}
	for _, open := range last.Open {
		if open.Folder != "" {
			folders = append(folders, open.Folder)
		}
	}
	a.mu.Lock()
	folders = append(folders, a.vmware.outputFolders()...)
	a.mu.Unlock()
	return vmSavedInventoriesIn(folders)
}

// handleVMwareSources lists where VMs can be moved from (rule 138): the
// open Discovery tabs, saved inventories and servers of recorded hosts. It
// only reads.
func (a *application) handleVMwareSources(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method != http.MethodGet {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "Use GET."})
		return
	}
	saved := a.savedInventories()
	a.mu.Lock()
	open := a.vmware.connections()
	a.mu.Unlock()
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "sources": vmBuildSources(open, saved, a.hostArchiveStore().List())})
}
