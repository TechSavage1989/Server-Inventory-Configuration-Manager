//go:build windows

package main

// Build Hyper-V hosts (see hvbuild.go): the plan is saved without secrets
// under LocalAppData "HyperV-Build"; the nodes' account and a cloud witness
// key stay in memory (a.hvBuild) until Forget or exit and reach PowerShell
// only as one JSON line on standard input. Every run is a VMware-pane action,
// so it is a critical operation that blocks collection, restore, migration,
// update install and closing.

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

//go:embed Build-HyperVHost.ps1
var hvBuildScriptData []byte

const hvBuildScriptName = "Build-HyperVHost.ps1"

type hvBuildAdapterFacts struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	MAC         string    `json:"mac"`
	SpeedBits   uint64    `json:"speedBits"`
	IPs         hvStrings `json:"ips"`
	APIPA       hvStrings `json:"apipa"`
	DHCP        bool      `json:"dhcp"`
	DHCPServer  string    `json:"dhcpServer"`
	SwitchBound bool      `json:"switchBound"`
	Gateway     bool      `json:"gateway"`
	VlanID      int       `json:"vlanId"`
}

type hvBuildSwitchFacts struct {
	Name     string    `json:"name"`
	Type     string    `json:"type"`
	Adapters hvStrings `json:"adapters"`
	Embedded bool      `json:"embedded"`
}

type hvBuildDiskFacts struct {
	Number     int    `json:"number"`
	Name       string `json:"name"`
	Serial     string `json:"serial"`
	UniqueID   string `json:"uniqueId"`
	SizeBytes  uint64 `json:"sizeBytes"`
	Style      string `json:"style"`
	Boot       bool   `json:"boot"`
	System     bool   `json:"system"`
	Clustered  bool   `json:"clustered"`
	Offline    bool   `json:"offline"`
	Bus        string `json:"bus"`
	Partitions int    `json:"partitions"`
}

type hvBuildNodeFacts struct {
	Computer          string                `json:"computer"`
	Caption           string                `json:"caption"`
	Version           string                `json:"version"`
	Build             int                   `json:"build"`
	ProductType       int                   `json:"productType"`
	Domain            string                `json:"domain"`
	PartOfDomain      bool                  `json:"partOfDomain"`
	HypervisorPresent bool                  `json:"hypervisorPresent"`
	Virtualization    bool                  `json:"virtualization"`
	PendingRestart    bool                  `json:"pendingRestart"`
	Cores             int                   `json:"cores"`
	MemoryBytes       uint64                `json:"memoryBytes"`
	Features          map[string]string     `json:"features"`
	Adapters          []hvBuildAdapterFacts `json:"adapters"`
	Switches          []hvBuildSwitchFacts  `json:"switches"`
	HostNICs          []struct {
		Name    string    `json:"name"`
		Switch  string    `json:"switch"`
		IPs     hvStrings `json:"ips"`
		Gateway bool      `json:"gateway"`
	} `json:"hostNics"`
	Disks     []hvBuildDiskFacts `json:"disks"`
	Initiator string             `json:"initiator"`
	// The iSCSI service and port as read (read only), and what they mean
	// (hvBuildISCSIState): the state and, while the service has not run
	// yet, the name Windows will give the node.
	DNSHostName       string               `json:"dnsHostName"`
	ISCSIService      *hvBuildISCSIService `json:"iscsiService"`
	ISCSIPort         bool                 `json:"iscsiPort"`
	ISCSIError        string               `json:"iscsiError"`
	ISCSIState        string               `json:"iscsiState"`
	ExpectedInitiator string               `json:"expectedInitiator"`
	WWPNs             hvStrings            `json:"wwpns"`
	Portals           hvStrings            `json:"portals"`
	Cluster           string               `json:"cluster"`
	// ShieldedCerts and VTPMVMs: rule 43, Shielded VM local certificates.
	ShieldedCerts []hvBuildShieldedCert `json:"shieldedCerts"`
	VTPMVMs       hvStrings             `json:"vtpmVMs"`
	Warnings      hvStrings             `json:"warnings"`
}

// noteISCSI fills in what the read iSCSI facts mean and adds a warning
// when the name could not be read.
func (f *hvBuildNodeFacts) noteISCSI() {
	state, expected, warning := hvBuildISCSIState(hvBuildISCSIRead{Initiator: f.Initiator, Service: f.ISCSIService, PortFound: f.ISCSIPort, PortError: f.ISCSIError, DNSHostName: f.DNSHostName, Computer: f.Computer, Domain: f.Domain, PartOfDomain: f.PartOfDomain})
	f.ISCSIState, f.ExpectedInitiator = state, expected
	if warning != "" && state != hvBuildISCSIError {
		f.Warnings = append(f.Warnings, warning)
	}
}

type hvBuildNodeRead struct {
	OK    bool              `json:"ok"`
	Error string            `json:"error"`
	Facts *hvBuildNodeFacts `json:"facts"`
}

type hvBuildLocalFacts struct {
	Computer      string `json:"computer"`
	Domain        string `json:"domain"`
	PartOfDomain  bool   `json:"partOfDomain"`
	Server        bool   `json:"server"`
	Caption       string `json:"caption"`
	Account       string `json:"account"`
	Admin         bool   `json:"admin"`
	ClusterModule bool   `json:"clusterModule"`
}

type hvBuildFacts struct {
	Nodes map[string]hvBuildNodeRead `json:"nodes"`
	Local hvBuildLocalFacts          `json:"local"`
	At    time.Time                  `json:"at"`
}

type hvBuildOutput struct {
	Computer string    `json:"computer"`
	Changes  hvStrings `json:"changes"`
	Notes    hvStrings `json:"notes"`
	Blocks   hvStrings `json:"blocks"`
	Met      hvStrings `json:"met"`
	Applied  hvStrings `json:"applied"`
	// Skipped lists the changes not run because an earlier one failed.
	Skipped  hvStrings `json:"skipped"`
	Warnings hvStrings `json:"warnings"`
	Hash     string    `json:"hash"`
	Refused  string    `json:"refused"`
	Error    string    `json:"error"`
	Report   string    `json:"report"`
	Restart  bool      `json:"restart"`
	// StorageReport and StorageWarnings are the Storage tests on the plan's
	// test disk, kept apart from the main validation.
	StorageReport   string    `json:"storageReport"`
	StorageWarnings hvStrings `json:"storageWarnings"`
	// LiveMigration is the live migration test's report (check 16).
	LiveMigration json.RawMessage `json:"liveMigration,omitempty"`
}

type hvBuildRun struct {
	Computer  string         `json:"computer"`
	OK        bool           `json:"ok"`
	Error     string         `json:"error"`
	Output    *hvBuildOutput `json:"output"`
	Restarted bool           `json:"restarted"`
	BootTime  string         `json:"bootTime,omitempty"`
	Skipped   bool           `json:"skipped"`
	// Verify is the reconnection check after the network step.
	Verify *hvBuildVerifyResult `json:"verify,omitempty"`
}

type hvBuildStepResult struct {
	Step     string       `json:"step"`
	Revision string       `json:"revision"`
	Mode     string       `json:"mode"`
	At       time.Time    `json:"at"`
	Runs     []hvBuildRun `json:"runs"`
	// Changes counts the changes the preview lists; Approvable says the
	// preview can be applied (every computer answered, nothing blocks).
	Changes           int    `json:"changes"`
	Approvable        bool   `json:"approvable"`
	Done              bool   `json:"done"`
	Failed            bool   `json:"failed"`
	ReportPath        string `json:"reportPath"`
	StorageReportPath string `json:"storageReportPath,omitempty"`
	// Live is the per-change progress of an apply, with the step's log.
	Live *hvBuildLive `json:"live,omitempty"`
	// Auto says the application previewed this step by itself after an
	// earlier step was applied.
	Auto bool `json:"auto,omitempty"`
	// Approved holds the change hash of each computer from the preview.
	Approved map[string]string `json:"-"`
	// CheckPhase and CheckWorst are the built-in checks run with this
	// result (rule 99): pre after a preview, post after an apply.
	CheckPhase string `json:"checkPhase,omitempty"`
	CheckWorst string `json:"checkWorst,omitempty"`
}

type hvBuildRuntime struct {
	plan     *hvBuildPlan
	user     string
	password string
	cloudKey string
	// certKey is the backup password of the Shielded VM local
	// certificates step, in memory only.
	certKey       string
	facts         *hvBuildFacts
	existing      *hvBuildExistingRead
	results       map[string]*hvBuildStepResult
	saved         []string
	savedPlans    []hvBuildSavedPlan
	message       string
	failed        bool
	folder        string
	report        string
	storageReport string
	serial        uint64
	// live is the apply running now; liveComputer the computer whose
	// engine output runHVBuild reads.
	live         *hvBuildLive
	liveComputer string
	liveSerial   uint64
	// ambiguous lists read nodes whose adapters match more than one saved
	// ESXi layout, for the operator to choose.
	ambiguous map[string][]hvBuildLayoutMatch
	// checks is the plan's verification record (rule 99); verifying says a
	// Verify runs now, for verifyStep.
	checks       *hvCheckRecord
	verifying    bool
	verifyCancel context.CancelFunc
	verifyStep   string
	// firstBoot holds answer ISO approvals, hash checks and controller
	// sessions (hvbuild_firstboot_windows.go), in memory only.
	firstBoot hvBuildFirstBootRuntime
	// verifyReport is the last verification report written (HTML; the
	// Word file sits beside it).
	verifyReport string
}

type hvBuildStateResponse struct {
	Plan     *hvBuildPlan                  `json:"plan"`
	Revision string                        `json:"revision"`
	Steps    []hvBuildStepInfo             `json:"steps"`
	Facts    *hvBuildFacts                 `json:"facts"`
	Existing *hvBuildExistingRead          `json:"existing"`
	Results  map[string]*hvBuildStepResult `json:"results"`
	User     string                        `json:"user"`
	HasKey   bool                          `json:"hasCloudKey"`
	HasCert  bool                          `json:"hasCertKey"`
	Saved    []string                      `json:"saved"`
	Plans    []hvBuildSavedPlan            `json:"savedPlans"`
	Message  string                        `json:"message"`
	Failed   bool                          `json:"failed"`
	Folder   string                        `json:"folder"`
	Report   string                        `json:"report"`
	Serial   uint64                        `json:"serial"`
	Here     string                        `json:"here"`
	// Live is the apply running now (per-change progress); LiveSerial
	// changes with each progress line.
	Live        *hvBuildLive                    `json:"live,omitempty"`
	LiveSerial  uint64                          `json:"liveSerial"`
	SourceHosts []hvBuildSourceHost             `json:"sourceHosts"`
	Ambiguous   map[string][]hvBuildLayoutMatch `json:"ambiguous,omitempty"`
	// Checks is the verification record, CheckCatalog the checks and the
	// steps they run at, CheckFixes the fixes results can name.
	Checks       *hvCheckRecord        `json:"checks,omitempty"`
	CheckCatalog []hvCheckCatalogEntry `json:"checkCatalog"`
	CheckFixes   map[string]hvCheckFix `json:"checkFixes"`
	Verifying    bool                  `json:"verifying"`
	VerifyStep   string                `json:"verifyStep,omitempty"`
	// VerifyReport is the last verification report written; ReportScopes
	// the computers a report can be limited to.
	VerifyReport string   `json:"verifyReport,omitempty"`
	ReportScopes []string `json:"reportScopes"`
	// WatchText says what the watch after the build does now.
	WatchText string `json:"watchText,omitempty"`
	// FirstBoot is the hands-off first boot state (answer ISOs, hash
	// checks and controllers).
	FirstBoot *hvBuildFirstBootState `json:"firstBoot"`
}

func (a *application) hvBuildRoot() string {
	return filepath.Join(a.update.appDataRoot, "HyperV-Build")
}

// Caller holds a.mu.
func (a *application) hvBuildStateLocked() *hvBuildStateResponse {
	r := &a.hvBuild
	if r.saved == nil {
		a.hvBuildRefreshSavedLocked()
	}
	response := &hvBuildStateResponse{Plans: r.savedPlans, Plan: r.plan, Facts: r.facts, Existing: r.existing, Results: r.results, User: r.user, HasKey: r.cloudKey != "", HasCert: r.certKey != "", Saved: r.saved, Message: r.message, Failed: r.failed, Folder: r.folder, Report: r.report, Serial: r.serial, Steps: []hvBuildStepInfo{}}
	response.Here, _ = os.Hostname()
	response.Live, response.LiveSerial, response.Ambiguous = r.live, r.liveSerial, r.ambiguous
	response.Checks = a.hvCheckRecordLocked()
	response.CheckCatalog, response.CheckFixes = hvCheckCatalogView(), hvCheckFixes()
	response.Verifying, response.VerifyStep = r.verifying, r.verifyStep
	response.VerifyReport, response.ReportScopes = r.verifyReport, []string{}
	if response.Checks != nil && r.plan != nil {
		response.ReportScopes = hvCheckReportScopes(*r.plan, response.Checks)
		response.WatchText = hvCheckWatchText(response.Checks.Watch, time.Now())
	}
	response.SourceHosts = []hvBuildSourceHost{}
	response.FirstBoot = a.hvBuildFirstBootStateLocked()
	if r.plan != nil {
		response.Revision = hvBuildRevision(*r.plan)
		response.Steps = hvBuildSteps(*r.plan)
		if !r.plan.NoVMware {
			response.SourceHosts = hvBuildReplaceableHosts(*r.plan, a.vmware.inventoryFor(r.plan.Source))
		}
	}
	if response.Results == nil {
		response.Results = map[string]*hvBuildStepResult{}
	}
	return response
}

func (a *application) hvBuildSavedNames() []string {
	names := []string{}
	entries, err := os.ReadDir(a.hvBuildRoot())
	if err != nil {
		return names
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			names = append(names, strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())))
		}
	}
	sort.Strings(names)
	return names
}

// hvBuildSavedPlans reads each saved plan's name, kind and save time for
// the Saved plans picker.
func (a *application) hvBuildSavedPlans() []hvBuildSavedPlan {
	plans := []hvBuildSavedPlan{}
	for _, file := range a.hvBuildSavedNames() {
		path := filepath.Join(a.hvBuildRoot(), file+".json")
		var savedAt time.Time
		if info, err := os.Stat(path); err == nil {
			savedAt = info.ModTime()
		}
		var plan hvBuildPlan
		data, err := os.ReadFile(path)
		if err != nil || json.Unmarshal(data, &plan) != nil {
			plans = append(plans, hvBuildSavedPlan{File: file, Name: file, SavedAt: savedAt, Problem: "This file could not be read as a plan."})
			continue
		}
		plans = append(plans, hvBuildSavedPlanFor(file, plan, savedAt))
	}
	return plans
}

// Caller holds a.mu.
func (a *application) hvBuildRefreshSavedLocked() {
	a.hvBuild.saved = a.hvBuildSavedNames()
	a.hvBuild.savedPlans = a.hvBuildSavedPlans()
}

// handleHVBuildDelete removes one saved plan from the list. The file is
// moved to HyperV-Build\Deleted, never erased, and nothing on any host
// changes: a plan is only the saved choices.
func (a *application) handleHVBuildDelete(response http.ResponseWriter, request *http.Request) {
	var input struct {
		Name    string `json:"name"`
		Confirm string `json:"confirm"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.vmwareBusyLocked() {
		hvBuildFail(response, http.StatusConflict, a.vmwareBusyTextLocked()+" Wait for it to finish first.")
		return
	}
	openPlan := ""
	if a.hvBuild.plan != nil {
		openPlan = safeName(a.hvBuild.plan.Name)
	}
	file := strings.TrimSpace(input.Name)
	if refusal := hvBuildDeleteRefusal(file, input.Confirm, a.hvBuildSavedNames(), openPlan); refusal != "" {
		hvBuildFail(response, http.StatusBadRequest, refusal)
		return
	}
	kept := filepath.Join(a.hvBuildRoot(), "Deleted")
	if err := os.MkdirAll(kept, 0700); err != nil {
		hvBuildFail(response, http.StatusInternalServerError, "The plan could not be deleted: "+err.Error())
		return
	}
	target := filepath.Join(kept, file+"-"+time.Now().Format("20060102-150405")+".json")
	if err := os.Rename(filepath.Join(a.hvBuildRoot(), file+".json"), target); err != nil {
		hvBuildFail(response, http.StatusInternalServerError, "The plan could not be deleted: "+err.Error())
		return
	}
	a.hvBuildRefreshSavedLocked()
	a.hvBuild.message, a.hvBuild.failed = "Deleted the saved plan "+file+". Nothing on any host changed.", false
	a.hvBuild.serial++
	writeJSON(response, http.StatusOK, map[string]any{"ok": true})
}

func (a *application) hvBuildPlanPath(name string) string {
	return filepath.Join(a.hvBuildRoot(), safeName(name)+".json")
}

func (a *application) saveHVBuildPlan(plan hvBuildPlan) error {
	path := a.hvBuildPlanPath(plan.Name)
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

func hvBuildFail(response http.ResponseWriter, status int, message string) {
	writeJSON(response, status, map[string]any{"ok": false, "error": message})
}

func (a *application) handleHVBuild(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	switch strings.TrimPrefix(request.URL.Path, "/api/hvbuild/") {
	case "suggest":
		a.handleHVBuildSuggest(response, request)
	case "save":
		a.handleHVBuildSave(response, request)
	case "open":
		a.handleHVBuildOpen(response, request)
	case "delete":
		a.handleHVBuildDelete(response, request)
	case "account":
		a.handleHVBuildAccount(response, request)
	case "read":
		a.handleHVBuildRead(response, request)
	case "readexisting":
		a.handleHVBuildReadExisting(response, request)
	case "preview":
		a.handleHVBuildStep(response, request, false)
	case "apply":
		a.handleHVBuildStep(response, request, true)
	case "checkall":
		a.handleHVBuildCheckAll(response, request)
	case "networkmap":
		a.handleHVBuildNetworkMap(response, request)
	case "layout":
		a.handleHVBuildLayout(response, request)
	case "verify":
		a.handleHVCheckVerify(response, request)
	case "verifystop":
		a.handleHVCheckStop(response, request)
	case "firstboot/preview", "firstboot/build", "firstboot/isohash", "bmc/read", "bmc/apply", "bmc/forget":
		a.handleHVBuildFirstBoot(response, request, strings.TrimPrefix(request.URL.Path, "/api/hvbuild/"))
	case "watch":
		a.handleHVCheckWatch(response, request)
	case "verifyreport":
		a.handleHVCheckReport(response, request)
	default:
		hvBuildFail(response, http.StatusNotFound, "Not found.")
	}
}

// handleHVBuildCheckAll previews every step of the plan in order, changing
// nothing, so the operator sees all that each step would change or what
// blocks it before approving the first one. A step whose earlier steps are
// not applied yet may report that it waits for them.
func (a *application) handleHVBuildCheckAll(response http.ResponseWriter, request *http.Request) {
	if !decodeVMwareRequest(response, request, nil) {
		return
	}
	a.mu.Lock()
	planPointer := a.hvBuild.plan
	user, password, keys := a.hvBuild.user, a.hvBuild.password, hvBuildKeys{cloud: a.hvBuild.cloudKey, cert: a.hvBuild.certKey}
	a.mu.Unlock()
	if planPointer == nil {
		hvBuildFail(response, http.StatusBadRequest, "Save the plan first.")
		return
	}
	plan := *planPointer
	revision := hvBuildRevision(plan)
	type job struct {
		step      hvBuildStepInfo
		computers []string
		bodies    map[string]string
		problem   string
	}
	jobs := []job{}
	for _, step := range hvBuildSteps(plan) {
		item := job{step: step, bodies: map[string]string{}}
		if step.Missing != "" {
			item.problem = step.Missing
			jobs = append(jobs, item)
			continue
		}
		item.computers = hvBuildStepComputers(plan, step)
		for _, computer := range item.computers {
			if computer != hvBuildHere && hvBuildLocalNode(computer) && !isAdministrator() {
				item.problem = computer + " is this computer: run the application as administrator to check it."
			}
			body, err := hvBuildScript(plan, step.ID, computer)
			if err != nil {
				item.problem = err.Error()
			}
			item.bodies[computer] = body
		}
		jobs = append(jobs, item)
	}
	if status, message := a.startVMwareAction("hvbuild"); status != 0 {
		hvBuildFail(response, status, message)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	idle := a.vmwareIdleStatus()
	a.mu.Lock()
	a.vmware.cancel = cancel
	a.vmware.status = "hvbuilding"
	a.vmware.message = "Checking every step. Nothing is changed."
	a.mu.Unlock()
	a.vmwareLog("Checking every step of %s. Nothing is changed.", plan.Name)
	go func() {
		defer cancel()
		done, changes, blocked, skipped := 0, 0, 0, 0
		first := ""
		for _, item := range jobs {
			if ctx.Err() != nil {
				break
			}
			if item.problem != "" {
				skipped++
				if first == "" {
					first = item.step.Title + ": " + item.problem
				}
				continue
			}
			a.mu.Lock()
			a.vmware.message = "Checking " + item.step.Title + ". Nothing is changed."
			a.mu.Unlock()
			result, _ := a.hvBuildRunStep(ctx, item.step, revision, item.computers, item.bodies, false, nil, user, password, keys)
			hvBuildSummarize(result)
			switch {
			case result.Failed || !result.Approvable && result.Changes > 0:
				blocked++
			case result.Changes > 0:
				changes++
			case hvBuildResultBlocked(result):
				blocked++
			default:
				done++
			}
			if first == "" && (result.Failed || result.Changes > 0 || hvBuildResultBlocked(result)) {
				first = hvBuildResultMessage(item.step, result)
			}
			a.mu.Lock()
			if a.hvBuild.plan != nil && hvBuildRevision(*a.hvBuild.plan) == revision {
				if a.hvBuild.results == nil {
					a.hvBuild.results = map[string]*hvBuildStepResult{}
				}
				a.hvBuild.results[item.step.ID] = result
				a.hvBuild.serial++
			}
			a.mu.Unlock()
		}
		message := hvBuildCheckAllMessage(len(jobs), done, changes, blocked, skipped, first)
		if ctx.Err() != nil {
			message = "Stopped. Nothing was changed."
		}
		a.mu.Lock()
		if a.hvBuild.plan != nil && hvBuildRevision(*a.hvBuild.plan) == revision {
			a.hvBuild.message, a.hvBuild.failed = message, false
			a.hvBuild.serial++
		}
		a.mu.Unlock()
		a.vmwareLog("%s", message)
		a.finishVMwareAction(idle, message)
	}()
	writeJSON(response, http.StatusAccepted, map[string]any{"ok": true})
}

func (a *application) handleHVBuildSuggest(response http.ResponseWriter, request *http.Request) {
	var input struct {
		Cluster string `json:"cluster"`
		Host    string `json:"host,omitempty"`
		// Reuse drafts the nodes as the ESXi hosts rebuilt in place, in
		// the order of the rolling plan's stages.
		Reuse bool `json:"reuse"`
		// Existing matches the draft to the Hyper-V cluster or host read
		// with Read existing; NoVMware drafts from it alone.
		Existing bool `json:"existing"`
		NoVMware bool `json:"noVmware"`
		// Archive drafts from recorded hosts (host_archive.go) instead of
		// the open inventory: hosts that may be gone from vCenter.
		Archive []string `json:"archive,omitempty"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	a.mu.Lock()
	inventory, busy, migration, busyText, existing := a.vmware.inventory, a.vmwareBusyLocked(), a.vmware.plan, a.vmwareBusyTextLocked(), a.hvBuild.existing
	a.mu.Unlock()
	if len(input.Archive) > 0 {
		if len(input.Archive) > hvBuildMaxLayouts {
			hvBuildFail(response, http.StatusBadRequest, "Choose fewer recorded hosts.")
			return
		}
		records, err := a.hostArchiveStore().Get(input.Archive)
		if err == nil && len(records) > 0 && records[0].Platform == hostArchiveHyperV {
			// Recorded Hyper-V hosts draft through their own rules.
			if busy {
				hvBuildFail(response, http.StatusConflict, busyText+" Wait for it to finish first.")
				return
			}
			drafted, err := hvBuildSuggestFromHyperV(records, input.Host)
			if err != nil {
				hvBuildFail(response, http.StatusBadRequest, hostArchiveSentence(err))
				return
			}
			if input.Existing {
				if existing == nil {
					hvBuildFail(response, http.StatusBadRequest, "Read the existing Hyper-V cluster or host first.")
					return
				}
				if drafted, err = hvBuildAdopt(&drafted, *existing); err != nil {
					hvBuildFail(response, http.StatusBadRequest, err.Error())
					return
				}
				drafted.NoVMware = true
			}
			writeJSON(response, http.StatusOK, map[string]any{"ok": true, "plan": drafted})
			return
		}
		if err == nil {
			inventory, err = hostArchiveInventory(records)
		}
		if err != nil {
			hvBuildFail(response, http.StatusBadRequest, hostArchiveSentence(err))
			return
		}
		migration = nil
	}
	if busy {
		hvBuildFail(response, http.StatusConflict, busyText+" Wait for it to finish first.")
		return
	}
	order := []string{}
	if input.Reuse && migration != nil && migration.Rolling != nil {
		for _, stage := range migration.Rolling.Stages {
			if stage.Host != "" {
				order = append(order, stage.Host)
			}
		}
	}
	if input.Existing && existing == nil {
		hvBuildFail(response, http.StatusBadRequest, "Read the existing Hyper-V cluster or host first.")
		return
	}
	var base *hvBuildPlan
	if !input.NoVMware || !input.Existing {
		if inventory != nil && strings.EqualFold(inventory.ServerType, hypervServerType) {
			hvBuildFail(response, http.StatusBadRequest, "Open a VMware inventory in Discovery first.")
			return
		}
		if input.Host != "" {
			single, err := hvBuildSingleHostInventory(inventory, input.Host)
			if err != nil {
				hvBuildFail(response, http.StatusBadRequest, err.Error())
				return
			}
			inventory = single
		}
		drafted, err := hvBuildSuggestFor(inventory, strings.TrimSpace(input.Cluster), input.Reuse, order)
		if err != nil {
			hvBuildFail(response, http.StatusBadRequest, err.Error())
			return
		}
		if len(input.Archive) > 0 {
			drafted.Notes = append(drafted.Notes, "Drafted from the host archive: what "+inventory.Server+" reported for these hosts when it last listed them ("+inventory.CollectedAt.Local().Format("2006-01-02 15:04")+"). Every value can be changed.")
		}
		base = &drafted
	}
	plan := hvBuildPlan{}
	if input.Existing {
		adopted, err := hvBuildAdopt(base, *existing)
		if err != nil {
			hvBuildFail(response, http.StatusBadRequest, err.Error())
			return
		}
		plan = adopted
		plan.NoVMware = input.NoVMware
	} else {
		plan = *base
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "plan": plan})
}

func (a *application) handleHVBuildSave(response http.ResponseWriter, request *http.Request) {
	var input struct {
		Plan hvBuildPlan `json:"plan"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	plan, err := hvBuildCheckPlan(input.Plan)
	if err != nil {
		hvBuildFail(response, http.StatusBadRequest, err.Error())
		return
	}
	// Every save also keeps the layout of each host of the plan's source
	// the host archive holds, so a host removed from vCenter (and from
	// every open tab) still fills its rebuilt node after a restart.
	if !plan.NoVMware && plan.Source != "" {
		host := ""
		if len(plan.Nodes) == 1 && !plan.Cluster.Enabled {
			host = plan.Nodes[0].ESXi
		}
		archived := []hvBuildESXiLayout{}
		for _, layout := range hostArchiveLayouts(a.hostArchiveStore().Records(), plan.Source, plan.SourceCluster) {
			if host == "" || strings.EqualFold(layout.Host, host) {
				archived = append(archived, layout)
			}
		}
		plan.Layouts, _ = hvBuildMergeLayouts(plan.Layouts, archived)
	}
	a.mu.Lock()
	// Every save keeps a fresh copy of each ESXi host's network layout the
	// open inventory still has, so it survives the host leaving vCenter.
	if !plan.NoVMware {
		if inventory := a.vmware.inventoryFor(plan.Source); inventory != nil {
			if len(plan.Nodes) == 1 && !plan.Cluster.Enabled && plan.Nodes[0].ESXi != "" {
				inventory, _ = hvBuildSingleHostInventory(inventory, plan.Nodes[0].ESXi)
			}
			if inventory != nil {
				plan.Layouts, _ = hvBuildMergeLayouts(plan.Layouts, hvBuildLayoutsFromInventory(inventory, plan.SourceCluster))
			}
		}
	}
	if a.vmwareBusyLocked() {
		busyText := a.vmwareBusyTextLocked()
		a.mu.Unlock()
		hvBuildFail(response, http.StatusConflict, busyText+" Wait for it to finish first.")
		return
	}
	previous := a.hvBuild.plan
	if previous != nil && !strings.EqualFold(previous.Name, plan.Name) {
		a.hvBuild.results = nil
		a.hvBuild.facts = nil
		a.hvBuild.folder, a.hvBuild.report, a.hvBuild.storageReport = "", "", ""
	}
	a.hvBuild.plan = &plan
	a.hvBuild.serial++
	a.mu.Unlock()
	saveErr := a.saveHVBuildPlan(plan)
	a.mu.Lock()
	a.hvBuildRefreshSavedLocked()
	a.mu.Unlock()
	result := map[string]any{"ok": true, "plan": plan, "revision": hvBuildRevision(plan), "steps": hvBuildSteps(plan)}
	if saveErr != nil {
		result["warning"] = "The plan is in use but could not be saved for next time: " + saveErr.Error()
	}
	writeJSON(response, http.StatusOK, result)
}

func (a *application) handleHVBuildOpen(response http.ResponseWriter, request *http.Request) {
	var input struct {
		Name string `json:"name"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	data, err := os.ReadFile(a.hvBuildPlanPath(input.Name))
	if err != nil {
		hvBuildFail(response, http.StatusNotFound, "That plan was not found.")
		return
	}
	var plan hvBuildPlan
	if json.Unmarshal(data, &plan) != nil {
		hvBuildFail(response, http.StatusBadRequest, "That plan could not be read.")
		return
	}
	if plan, err = hvBuildCheckPlan(plan); err != nil {
		hvBuildFail(response, http.StatusBadRequest, "That plan is not valid: "+err.Error())
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.vmwareBusyLocked() {
		hvBuildFail(response, http.StatusConflict, a.vmwareBusyTextLocked()+" Wait for it to finish first.")
		return
	}
	a.hvBuild.plan = &plan
	a.hvBuild.results, a.hvBuild.facts = nil, nil
	a.hvBuild.folder, a.hvBuild.report, a.hvBuild.storageReport = "", "", ""
	a.hvBuild.message, a.hvBuild.failed = "Opened plan "+plan.Name+".", false
	a.hvBuild.serial++
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "plan": plan})
}

func (a *application) handleHVBuildAccount(response http.ResponseWriter, request *http.Request) {
	var input struct {
		User     string `json:"user"`
		Password string `json:"password"`
		CloudKey string `json:"cloudKey"`
		CertKey  string `json:"certKey"`
		Forget   bool   `json:"forget"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	user, password, key := strings.TrimSpace(input.User), input.Password, strings.TrimSpace(input.CloudKey)
	certKey := input.CertKey
	input.Password, input.CloudKey, input.CertKey = "", "", ""
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.vmwareBusyLocked() {
		hvBuildFail(response, http.StatusConflict, a.vmwareBusyTextLocked()+" Wait for it to finish first.")
		return
	}
	if input.Forget {
		a.hvBuild.user, a.hvBuild.password, a.hvBuild.cloudKey, a.hvBuild.certKey = "", "", "", ""
		a.hvBuild.serial++
		writeJSON(response, http.StatusOK, map[string]any{"ok": true})
		return
	}
	if user != "" {
		if !vmwareUserPattern.MatchString(user) || len(password) > 256 || strings.ContainsRune(password, 0) {
			hvBuildFail(response, http.StatusBadRequest, "The account or password is not valid.")
			return
		}
		if password == "" && strings.EqualFold(user, a.hvBuild.user) {
			password = a.hvBuild.password
		}
		if password == "" {
			hvBuildFail(response, http.StatusBadRequest, "Type the password for "+user+", or choose your current sign-in.")
			return
		}
		a.hvBuild.user, a.hvBuild.password = user, password
	} else if input.User == "" && password == "" && key == "" && certKey == "" {
		a.hvBuild.user, a.hvBuild.password = "", ""
	}
	if key != "" {
		if len(key) > 512 || strings.ContainsAny(key, "\x00\r\n") {
			hvBuildFail(response, http.StatusBadRequest, "The access key is not valid.")
			return
		}
		a.hvBuild.cloudKey = key
	}
	if certKey != "" {
		if len(certKey) < 8 || len(certKey) > 256 || strings.ContainsAny(certKey, "\x00\r\n") {
			hvBuildFail(response, http.StatusBadRequest, "The backup password must be 8 to 256 characters on one line.")
			return
		}
		a.hvBuild.certKey = certKey
	}
	a.hvBuild.serial++
	writeJSON(response, http.StatusOK, map[string]any{"ok": true})
}

// runHVBuild runs Build-HyperVHost.ps1 with the RemoteSigned execution
// policy for this process only (the released script is signed), never
// Bypass; runEngineProcess gives the process no window.
func (a *application) runHVBuild(ctx context.Context, mode string, computers []string, stepBody string, approved map[string]string, apply, restart bool, user, password string, secrets map[string]string, into interface{}) error {
	runtimeRoot := filepath.Join(a.update.appDataRoot, "Runtime")
	if err := os.MkdirAll(runtimeRoot, 0700); err != nil {
		return err
	}
	directory, err := os.MkdirTemp(runtimeRoot, "HyperVBuild-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	script := filepath.Join(directory, hvBuildScriptName)
	if err := os.WriteFile(script, hvBuildScriptData, 0600); err != nil {
		return err
	}
	resultPath := filepath.Join(directory, "Result.json")
	arguments := []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "RemoteSigned", "-File", script, "-Mode", mode, "-ResultPath", resultPath, "-Computers", strings.Join(computers, ",")}
	if stepBody != "" {
		path := filepath.Join(directory, "Step.ps1")
		if err := os.WriteFile(path, []byte(stepBody), 0600); err != nil {
			return err
		}
		arguments = append(arguments, "-StepPath", path)
	}
	if approved != nil {
		data, _ := json.Marshal(approved)
		path := filepath.Join(directory, "Approved.json")
		if err := os.WriteFile(path, data, 0600); err != nil {
			return err
		}
		arguments = append(arguments, "-ApprovedPath", path)
	}
	if apply {
		arguments = append(arguments, "-Apply")
	}
	if restart {
		arguments = append(arguments, "-RestartAfter")
	}
	if user != "" || len(secrets) > 0 {
		arguments = append(arguments, "-CredentialFromInput")
	}
	command := exec.CommandContext(ctx, a.powerShellPath, arguments...)
	if user != "" || len(secrets) > 0 {
		payload := map[string]any{"user": user, "password": password}
		if len(secrets) > 0 {
			payload["secrets"] = secrets
		}
		line, _ := json.Marshal(payload)
		command.Stdin = bytes.NewReader(append(line, '\n'))
	}
	waitErr := a.runEngineProcess(command, func(line string) {
		a.mu.Lock()
		if live := a.hvBuild.live; live != nil && a.hvBuild.liveComputer != "" {
			text, progress := live.Line(a.hvBuild.liveComputer, line, time.Now())
			if progress {
				a.hvBuild.liveSerial++
			}
			for _, part := range strings.Split(text, "\n") {
				if strings.TrimSpace(part) != "" {
					a.appendVMwareLogLocked(part)
				}
			}
		} else if !strings.HasPrefix(strings.TrimSpace(line), hvBuildLivePrefix) {
			a.appendVMwareLogLocked(line)
		}
		a.mu.Unlock()
	}, func(*exec.Cmd) {})
	if ctx.Err() != nil {
		return context.Canceled
	}
	data, readErr := os.ReadFile(resultPath)
	if readErr != nil {
		if waitErr != nil {
			return fmt.Errorf("the Hyper-V build engine stopped: %v", waitErr)
		}
		return errors.New("the Hyper-V build engine wrote no result")
	}
	return hvRemoteParseResult(data, into)
}

// hvBuildLocalNode reports whether a node name is this computer.
func hvBuildLocalNode(name string) bool {
	here, _ := os.Hostname()
	return hvRemoteSameComputer(name, here) || strings.EqualFold(name, "localhost")
}

func (a *application) handleHVBuildRead(response http.ResponseWriter, request *http.Request) {
	if !decodeVMwareRequest(response, request, nil) {
		return
	}
	a.mu.Lock()
	plan := a.hvBuild.plan
	user, password := a.hvBuild.user, a.hvBuild.password
	a.mu.Unlock()
	if plan == nil {
		hvBuildFail(response, http.StatusBadRequest, "Save the plan first.")
		return
	}
	computers := []string{}
	for _, node := range plan.Nodes {
		if node.Name != "" && !node.Later {
			computers = append(computers, node.Name)
		}
	}
	if len(computers) == 0 {
		hvBuildFail(response, http.StatusBadRequest, "Type the nodes' names first (nodes still waiting to be converted are not read).")
		return
	}
	if status, message := a.startVMwareAction("hvbuild"); status != 0 {
		hvBuildFail(response, status, message)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	idle := a.vmwareIdleStatus()
	a.mu.Lock()
	a.vmware.cancel = cancel
	a.vmware.status = "hvbuilding"
	a.vmware.message = "Reading " + strings.Join(computers, ", ") + "."
	a.mu.Unlock()
	a.vmwareLog("Reading the Hyper-V nodes %s through PowerShell remoting.", strings.Join(computers, ", "))
	go func() {
		defer cancel()
		facts := &hvBuildFacts{}
		err := a.runHVBuild(ctx, "Read", computers, "", nil, false, false, user, password, nil, facts)
		message := ""
		a.mu.Lock()
		if err == nil {
			facts.At = time.Now()
			for name, node := range facts.Nodes {
				if node.Facts != nil {
					node.Facts.noteISCSI()
					facts.Nodes[name] = node
				}
			}
			a.hvBuild.facts = facts
			failed := []string{}
			for name, node := range facts.Nodes {
				if !node.OK {
					failed = append(failed, name+": "+hvRemoteFriendlyError(node.Error))
				}
			}
			sort.Strings(failed)
			if len(failed) > 0 {
				message = "Some nodes did not answer. " + strings.Join(failed, " ")
				a.hvBuild.message, a.hvBuild.failed = message, true
			} else {
				message = "Read " + strings.Join(computers, ", ") + "."
				a.hvBuild.message, a.hvBuild.failed = message, false
			}
			a.mu.Unlock()
			if text := a.hvBuildAttachRead(facts); text != "" {
				message += " " + text
			}
			a.mu.Lock()
			a.hvBuild.message = message
		} else {
			if errors.Is(err, context.Canceled) {
				err = errors.New("Stopped. Nothing was changed.")
			}
			message = err.Error()
			a.hvBuild.message, a.hvBuild.failed = message, true
		}
		a.hvBuild.serial++
		a.mu.Unlock()
		a.vmwareLog("%s", message)
		a.finishVMwareAction(idle, message)
	}()
	writeJSON(response, http.StatusAccepted, map[string]any{"ok": true})
}

// handleHVBuildReadExisting reads an existing Hyper-V cluster (through one
// of its nodes) or standalone host so the plan can match it. It changes
// nothing.
func (a *application) handleHVBuildReadExisting(response http.ResponseWriter, request *http.Request) {
	var input struct {
		Name string `json:"name"`
		// Kind is join or takein.
		Kind string `json:"kind"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	names := []string{}
	for _, part := range strings.FieldsFunc(input.Name, func(r rune) bool { return r == ',' || r == ';' || r == ' ' }) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if !hvRemoteNodePattern.MatchString(part) {
			hvBuildFail(response, http.StatusBadRequest, part+" is not a valid computer or DNS name.")
			return
		}
		names = append(names, part)
	}
	if len(names) == 0 {
		hvBuildFail(response, http.StatusBadRequest, "Type the cluster's name or one of its nodes.")
		return
	}
	if len(names) > hvBuildMaxNodes {
		hvBuildFail(response, http.StatusBadRequest, fmt.Sprintf("Type at most %d hosts.", hvBuildMaxNodes))
		return
	}
	kind := "takein"
	if input.Kind == "join" {
		kind = "join"
		names = names[:1]
	}
	a.mu.Lock()
	user, password := a.hvBuild.user, a.hvBuild.password
	a.mu.Unlock()
	if status, message := a.startVMwareAction("hvbuild"); status != 0 {
		hvBuildFail(response, status, message)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	idle := a.vmwareIdleStatus()
	a.mu.Lock()
	a.vmware.cancel = cancel
	a.vmware.status = "hvbuilding"
	a.vmware.message = "Reading " + names[0] + "."
	a.mu.Unlock()
	a.vmwareLog("Reading the existing Hyper-V %s through PowerShell remoting.", names[0])
	go func() {
		defer cancel()
		var answer struct {
			ReadFrom     string               `json:"readFrom"`
			Template     *hvBuildTemplate     `json:"template"`
			Cluster      *hvBuildClusterFacts `json:"cluster"`
			ClusterError string               `json:"clusterError"`
		}
		err := a.runHVBuild(ctx, "ReadExisting", names[:1], "", nil, false, false, user, password, nil, &answer)
		message := ""
		a.mu.Lock()
		switch {
		case err != nil:
			if errors.Is(err, context.Canceled) {
				err = errors.New("Stopped. Nothing was changed.")
			}
			message = hvRemoteFriendlyError(err.Error())
			if kind == "join" {
				message += " If you typed the cluster's name, type one of its nodes instead."
			}
			a.hvBuild.message, a.hvBuild.failed = message, true
		case answer.Template == nil:
			message = names[0] + " answered without its setup."
			a.hvBuild.message, a.hvBuild.failed = message, true
		default:
			read := &hvBuildExistingRead{Kind: kind, Names: names, ReadFrom: answer.ReadFrom, Template: answer.Template, Cluster: answer.Cluster, At: time.Now()}
			a.hvBuild.existing = read
			if answer.Cluster != nil {
				message = fmt.Sprintf("Read cluster %s (%d nodes) through %s.", answer.Cluster.Name, len(answer.Cluster.Nodes), vmNonEmpty(answer.ReadFrom, names[0]))
			} else {
				message = "Read " + vmNonEmpty(answer.Template.Computer, names[0]) + "."
				if answer.ClusterError != "" {
					message += " Its cluster could not be read: " + hvRemoteFriendlyError(answer.ClusterError)
				}
			}
			a.hvBuild.message, a.hvBuild.failed = message, answer.ClusterError != ""
		}
		a.hvBuild.serial++
		a.mu.Unlock()
		a.vmwareLog("%s", message)
		a.finishVMwareAction(idle, message)
	}()
	writeJSON(response, http.StatusAccepted, map[string]any{"ok": true})
}

// hvBuildSummarize fills in what a step result means.
func hvBuildSummarize(result *hvBuildStepResult) {
	result.Changes, result.Approvable, result.Done, result.Failed = 0, true, true, false
	result.Approved = map[string]string{}
	for _, run := range result.Runs {
		if run.Skipped {
			result.Approvable, result.Done = false, false
			continue
		}
		if !run.OK || run.Output == nil {
			result.Approvable, result.Done, result.Failed = false, false, true
			continue
		}
		output := run.Output
		if output.Error != "" || output.Refused != "" || run.Error != "" {
			// A restart that was not confirmed (or any failure after the
			// changes) is never Done.
			result.Failed, result.Done = true, false
		}
		if len(output.Blocks) > 0 {
			result.Approvable, result.Done = false, false
		}
		if hvBuildChangeHash(output.Changes) != output.Hash {
			result.Approvable, result.Failed = false, true
		}
		result.Changes += len(output.Changes)
		key := run.Computer
		result.Approved[key] = output.Hash
	}
	if result.Mode == "preview" {
		if result.Changes > 0 {
			result.Done = false
		} else {
			result.Approvable = false
		}
	} else {
		result.Approvable, result.Done = false, result.Done && !result.Failed
		for _, run := range result.Runs {
			if run.Output != nil && len(run.Output.Applied) < len(run.Output.Changes) {
				result.Done = false
			}
		}
	}
}

func (a *application) handleHVBuildStep(response http.ResponseWriter, request *http.Request, apply bool) {
	var input struct {
		Step    string `json:"step"`
		Confirm string `json:"confirm"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	a.mu.Lock()
	planPointer := a.hvBuild.plan
	user, password, keys := a.hvBuild.user, a.hvBuild.password, hvBuildKeys{cloud: a.hvBuild.cloudKey, cert: a.hvBuild.certKey}
	var previous *hvBuildStepResult
	if a.hvBuild.results != nil {
		previous = a.hvBuild.results[input.Step]
	}
	a.mu.Unlock()
	if planPointer == nil {
		hvBuildFail(response, http.StatusBadRequest, "Save the plan first.")
		return
	}
	plan := *planPointer
	revision := hvBuildRevision(plan)
	step, ok := hvBuildStepByID(plan, input.Step)
	if !ok {
		hvBuildFail(response, http.StatusBadRequest, "That step is not part of this plan.")
		return
	}
	if step.Missing != "" {
		hvBuildFail(response, http.StatusBadRequest, step.Missing)
		return
	}
	computers := hvBuildStepComputers(plan, step)
	var approved map[string]string
	if apply {
		if !strings.EqualFold(strings.TrimSpace(input.Confirm), plan.Name) {
			hvBuildFail(response, http.StatusBadRequest, "Type the plan's name exactly to approve: "+plan.Name)
			return
		}
		if previous == nil || previous.Mode != "preview" || previous.Revision != revision || !previous.Approvable {
			hvBuildFail(response, http.StatusBadRequest, "Preview this step first and check what it will change. The plan changed since the last preview, or the preview lists nothing to change or something that blocks it.")
			return
		}
		if time.Since(previous.At) > 30*time.Minute {
			hvBuildFail(response, http.StatusBadRequest, "The preview is more than 30 minutes old. Preview the step again.")
			return
		}
		approved = map[string]string{}
		for computer, hash := range previous.Approved {
			key := computer
			if key == hvBuildHere {
				key = "."
			}
			approved[key] = hash
		}
	}
	for _, computer := range computers {
		if computer != hvBuildHere && hvBuildLocalNode(computer) && !isAdministrator() {
			hvBuildFail(response, http.StatusForbidden, computer+" is this computer: run the application as administrator to configure it.")
			return
		}
	}
	if step.Where == hvWhereRestart && apply {
		for _, computer := range computers {
			if hvBuildLocalNode(computer) {
				hvBuildFail(response, http.StatusBadRequest, computer+" is this computer: restart it yourself, then read the nodes again.")
				return
			}
		}
	}
	// Each computer gets its own script (node values differ), so the
	// engine runs once per computer, stopping at the first failure.
	bodies := map[string]string{}
	for _, computer := range computers {
		body, err := hvBuildScript(plan, step.ID, computer)
		if err != nil {
			hvBuildFail(response, http.StatusBadRequest, err.Error())
			return
		}
		bodies[computer] = body
	}
	action := "Previewing"
	if apply {
		action = "Applying"
	}
	if status, message := a.startVMwareAction("hvbuild"); status != 0 {
		hvBuildFail(response, status, message)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	idle := a.vmwareIdleStatus()
	a.mu.Lock()
	if !apply {
		// A preview changes nothing and can be stopped; an apply runs to
		// the end of the current computer's changes.
		a.vmware.cancel = cancel
	}
	a.vmware.status = "hvbuilding"
	a.vmware.message = action + " " + step.Title + "."
	a.mu.Unlock()
	a.vmwareLog("%s %s on %s.", action, step.Title, hvBuildWhereText(computers))
	if apply {
		changes, labels := map[string][]string{}, map[string]string{}
		for _, run := range previous.Runs {
			if run.Output != nil {
				changes[run.Computer] = run.Output.Changes
			}
		}
		for index, node := range plan.Nodes {
			labels[node.Name] = hvBuildNodeLabel(node, index)
		}
		labels[hvBuildHere] = "this computer"
		a.mu.Lock()
		a.hvBuild.live = newHVBuildLive(step, computers, changes, labels, time.Now())
		a.hvBuild.liveSerial++
		a.mu.Unlock()
	}
	go func() {
		defer cancel()
		result, runErr := a.hvBuildRunStep(ctx, step, revision, computers, bodies, apply, approved, user, password, keys)
		if apply {
			a.mu.Lock()
			if live := a.hvBuild.live; live != nil {
				live.Ended = time.Now()
				result.Live = live
			}
			a.hvBuild.live, a.hvBuild.liveComputer = nil, ""
			a.hvBuild.liveSerial++
			a.mu.Unlock()
		}
		hvBuildSummarize(result)
		message := hvBuildResultMessage(step, result)
		if errors.Is(runErr, context.Canceled) {
			message = "Stopped. Nothing was changed."
		} else if !apply && !result.Failed {
			// Built-in checks before the step (rule 99): a Fail keeps the
			// preview from being approved.
			if text := a.hvCheckPreviewGate(ctx, plan, step, result, user, password); text != "" {
				message += " " + text
			}
		}
		if apply && step.ID == "validate" {
			for _, run := range result.Runs {
				if run.Output != nil && run.Output.Report != "" {
					if data, err := os.ReadFile(run.Output.Report); err == nil {
						if explained := hvBuildExplainValidation(string(data)); len(explained) > 0 {
							run.Output.Warnings = append(hvBuildKeepSpecificWarnings(run.Output.Warnings), explained...)
						}
					}
					if copied, err := a.hvBuildKeepReport(plan, run.Output.Report, "Cluster-Validation-"); err == nil {
						result.ReportPath = copied
					} else {
						message += " The validation report stayed at " + run.Output.Report + ": " + err.Error()
					}
				}
				if run.Output != nil && run.Output.StorageReport != "" {
					if copied, err := a.hvBuildKeepReport(plan, run.Output.StorageReport, "Cluster-Storage-Validation-"); err == nil {
						result.StorageReportPath = copied
						message += " The Storage tests on the test disk have their own report."
					} else {
						message += " The storage test report stayed at " + run.Output.StorageReport + ": " + err.Error()
					}
				}
			}
		}
		if apply {
			a.hvBuildRecord(plan, step, result)
		}
		// After the iSCSI service starts on a node, read that node again
		// (read only) so its real initiator name and Copy button show.
		if name := hvBuildISCSIStepNode(step.ID); apply && name != "" && result.Done && !result.Failed && runErr == nil {
			message += " " + a.hvBuildRereadNode(ctx, computers, user, password)
		}
		// A restart that came back: read the nodes again so their facts
		// (roles, pending restart) are current.
		if apply && step.Where == hvWhereRestart && runErr == nil {
			restarted := []string{}
			for _, run := range result.Runs {
				if run.Restarted {
					restarted = append(restarted, run.Computer)
				}
			}
			if len(restarted) > 0 {
				a.hvBuildRereadNode(ctx, restarted, user, password)
				message += " Read " + strings.Join(restarted, ", ") + " again after the restart."
			}
		}
		// The network step moved a management address: wait for each node
		// to answer again and check its address, gateway, DNS and cluster.
		if apply && step.ID == "network" && hvBuildManagementMoves(plan) && !errors.Is(runErr, context.Canceled) {
			if text := a.hvBuildVerifyAfterNetwork(ctx, plan, result, user, password); text != "" {
				message += " " + text
			}
		}
		// Built-in checks after the step (rule 99): the step is Done only
		// when they pass. Validate's report is read from the result.
		if apply && runErr == nil && (!result.Failed || strings.HasPrefix(step.ID, hvBuildLMTestPrefix)) {
			if result.ReportPath != "" {
				a.mu.Lock()
				a.hvBuild.report = result.ReportPath
				a.mu.Unlock()
			}
			if text := a.hvCheckPostGate(context.Background(), plan, step, result, user, password); text != "" {
				message += " " + text
			}
		}
		a.mu.Lock()
		if a.hvBuild.plan != nil && hvBuildRevision(*a.hvBuild.plan) == revision {
			if a.hvBuild.results == nil {
				a.hvBuild.results = map[string]*hvBuildStepResult{}
			}
			a.hvBuild.results[step.ID] = result
			if result.ReportPath != "" {
				a.hvBuild.report = result.ReportPath
			}
			if result.StorageReportPath != "" {
				a.hvBuild.storageReport = result.StorageReportPath
			}
			a.hvBuild.message, a.hvBuild.failed = message, result.Failed
			a.hvBuild.serial++
		}
		a.mu.Unlock()
		a.vmwareLog("%s", message)
		// After an apply, the step and the step after it are previewed again
		// by themselves (changing nothing), so "Waits for step N" and the
		// next step's changes are current without a click.
		if apply && !result.Failed && runErr == nil {
			a.hvBuildFollowUp(ctx, plan, revision, step, user, password, keys)
		}
		a.finishVMwareAction(idle, message)
	}()
	writeJSON(response, http.StatusAccepted, map[string]any{"ok": true})
}

// hvBuildFollowUp previews the applied step and the next step of the plan
// again, quietly, and keeps their results. It only previews.
func (a *application) hvBuildFollowUp(ctx context.Context, plan hvBuildPlan, revision string, applied hvBuildStepInfo, user, password string, keys hvBuildKeys) {
	steps := hvBuildSteps(plan)
	targets := []hvBuildStepInfo{}
	for index, step := range steps {
		if step.ID == applied.ID {
			targets = append(targets, step)
			if index+1 < len(steps) {
				targets = append(targets, steps[index+1])
			}
		}
	}
	if hvBuildISCSIStepNode(applied.ID)+hvBuildISCSIDedupeNode(applied.ID) != "" {
		// The per-node iSCSI service step: the storage step is next.
		for _, step := range steps {
			if step.ID == "storage" {
				targets = append(targets, step)
			}
		}
	}
	for _, step := range targets {
		if ctx.Err() != nil || step.Missing != "" {
			continue
		}
		computers := hvBuildStepComputers(plan, step)
		bodies := map[string]string{}
		ok := true
		for _, computer := range computers {
			body, err := hvBuildScript(plan, step.ID, computer)
			if err != nil {
				ok = false
				break
			}
			bodies[computer] = body
		}
		if !ok {
			continue
		}
		a.mu.Lock()
		a.vmware.message = "Checking " + step.Title + " again. Nothing is changed."
		a.mu.Unlock()
		result, err := a.hvBuildRunStep(ctx, step, revision, computers, bodies, false, nil, user, password, keys)
		if err != nil && errors.Is(err, context.Canceled) {
			return
		}
		hvBuildSummarize(result)
		result.Auto = true
		a.mu.Lock()
		if a.hvBuild.plan != nil && hvBuildRevision(*a.hvBuild.plan) == revision {
			if a.hvBuild.results == nil {
				a.hvBuild.results = map[string]*hvBuildStepResult{}
			}
			a.hvBuild.results[step.ID] = result
			a.hvBuild.serial++
		}
		a.mu.Unlock()
	}
}

// hvBuildVerifyAfterNetwork waits for each node of the network step whose
// management address moved to answer over WinRM again and checks it from
// the node. It changes nothing; the results go on the step's runs.
func (a *application) hvBuildVerifyAfterNetwork(ctx context.Context, plan hvBuildPlan, result *hvBuildStepResult, user, password string) string {
	a.mu.Lock()
	facts := a.hvBuild.facts
	a.mu.Unlock()
	cluster := []string{}
	if plan.Cluster.Join {
		cluster = plan.Cluster.Addresses
	}
	texts := []string{}
	for index := range result.Runs {
		run := &result.Runs[index]
		if run.Skipped || run.Computer == hvBuildHere {
			continue
		}
		applied := run.Output != nil && len(run.Output.Applied) > 0
		if !applied && run.Error == "" {
			continue
		}
		node, found := hvBuildNodeByName(plan, run.Computer)
		if !found {
			continue
		}
		address := ""
		if facts != nil {
			for name, read := range facts.Nodes {
				if read.Facts != nil && strings.EqualFold(name, run.Computer) {
					address = hvBuildFactsManagementIP(read.Facts)
				}
			}
		}
		a.mu.Lock()
		a.vmware.message = "Waiting for " + run.Computer + " to answer over WinRM after its management address moved."
		a.mu.Unlock()
		verify := &hvBuildVerifyResult{Computer: run.Computer}
		if err := a.runHVBuildVerify(ctx, run.Computer, address, cluster, user, password, verify); err != nil {
			verify.Checks = append(verify.Checks, hvBuildVerifyCheck{Name: "session", Detail: "the check could not run: " + err.Error()})
			verify.Reachable = verify.Reachable || false
		}
		hvBuildVerifyAdvice(verify, plan, node)
		run.Verify = verify
		if verify.OK {
			texts = append(texts, hvBuildNodeLabel(node, 0)+" answers again with its address, gateway, DNS"+map[bool]string{true: " and the cluster's address", false: ""}[len(cluster) > 0]+" working.")
		} else {
			result.Failed = true
			texts = append(texts, verify.Advice)
		}
	}
	return strings.Join(texts, " ")
}

// hvBuildRereadNode reads the given nodes again and puts their facts into
// the last read, keeping the other nodes' facts. It changes nothing.
func (a *application) hvBuildRereadNode(ctx context.Context, computers []string, user, password string) string {
	facts := &hvBuildFacts{}
	if err := a.runHVBuild(ctx, "Read", computers, "", nil, false, false, user, password, nil, facts); err != nil {
		return "Reading " + strings.Join(computers, ", ") + " again failed: " + err.Error() + " Use Read nodes."
	}
	text := []string{}
	a.mu.Lock()
	// A new value, so a state response still being written keeps the old.
	merged := &hvBuildFacts{Local: facts.Local, Nodes: map[string]hvBuildNodeRead{}}
	if a.hvBuild.facts != nil {
		merged.Local = a.hvBuild.facts.Local
		for name, node := range a.hvBuild.facts.Nodes {
			merged.Nodes[name] = node
		}
	}
	for name, node := range facts.Nodes {
		if node.Facts != nil {
			node.Facts.noteISCSI()
			if node.Facts.Initiator != "" {
				text = append(text, name+"'s iSCSI initiator name is "+node.Facts.Initiator+".")
			} else {
				text = append(text, name+" still shows no iSCSI initiator name.")
			}
		} else {
			text = append(text, "Reading "+name+" again failed: "+hvRemoteFriendlyError(node.Error))
		}
		merged.Nodes[name] = node
	}
	merged.At = time.Now()
	a.hvBuild.facts = merged
	a.mu.Unlock()
	return strings.Join(text, " ")
}

// hvBuildRunStep runs one step's script on each computer in turn: a preview
// on every computer, an apply stopping at the first failure.
func (a *application) hvBuildRunStep(ctx context.Context, step hvBuildStepInfo, revision string, computers []string, bodies map[string]string, apply bool, approved map[string]string, user, password string, keys hvBuildKeys) (*hvBuildStepResult, error) {
	result := &hvBuildStepResult{Step: step.ID, Revision: revision, Mode: "preview", At: time.Now(), Runs: []hvBuildRun{}}
	if apply {
		result.Mode = "apply"
	}
	stopped := false
	var runErr error
	live := func(do func(l *hvBuildLive)) {
		if !apply {
			return
		}
		a.mu.Lock()
		if a.hvBuild.live != nil {
			do(a.hvBuild.live)
			a.hvBuild.liveSerial++
		}
		a.mu.Unlock()
	}
	for _, computer := range computers {
		if stopped {
			result.Runs = append(result.Runs, hvBuildRun{Computer: computer, Skipped: true})
			live(func(l *hvBuildLive) {
				l.Finish(computer, "skipped", "Not run: an earlier computer stopped the step.", time.Now())
			})
			continue
		}
		live(func(l *hvBuildLive) {
			l.Begin(computer)
			if step.Where == hvWhereRestart {
				l.Phase(computer, "restart", "After its change it restarts; the application waits for it over WinRM and counts it done only once its boot time is new (up to 30 minutes).")
			}
		})
		if apply {
			a.mu.Lock()
			a.hvBuild.liveComputer = computer
			a.mu.Unlock()
		}
		var answer struct {
			Runs []hvBuildRun `json:"runs"`
		}
		target := []string{}
		if computer != hvBuildHere {
			target = []string{computer}
		}
		key := computer
		if key == hvBuildHere {
			key = "."
		}
		var approvedOne map[string]string
		if apply {
			approvedOne = map[string]string{key: approved[key]}
		}
		runUser, runPassword := user, password
		var runKeys map[string]string
		if computer == hvBuildHere {
			// Cluster steps run here with the signed-in account; only
			// the cloud witness key and the certificate backup password
			// reach them, each only its own step.
			runUser, runPassword = "", ""
			if step.ID == "quorum" && keys.cloud != "" {
				runKeys = map[string]string{"cloudKey": keys.cloud}
			}
			if step.ID == "svmcerts" && keys.cert != "" {
				runKeys = map[string]string{"certKey": keys.cert}
			}
		}
		// Install updates: the package is copied to the node for the run
		// only and the copy deleted afterwards.
		var err error
		cleanup := func() {}
		if apply && hvBuildUpdatesNode(step.ID) != "" {
			a.mu.Lock()
			pkg := ""
			if a.hvBuild.plan != nil {
				pkg = a.hvBuild.plan.Settings.UpdatePackage
			}
			a.mu.Unlock()
			cleanup, err = hvBuildCopyUpdate(computer, pkg, runUser, runPassword)
		}
		if err == nil {
			err = a.runHVBuild(ctx, "Run", target, bodies[computer], approvedOne, apply, apply && step.Where == hvWhereRestart, runUser, runPassword, runKeys, &answer)
		}
		cleanup()
		if err != nil {
			runErr = err
			result.Runs = append(result.Runs, hvBuildRun{Computer: computer, Error: hvRemoteFriendlyError(err.Error())})
			live(func(l *hvBuildLive) { l.Finish(computer, "failed", hvRemoteFriendlyError(err.Error()), time.Now()) })
			stopped = true
			continue
		}
		for _, run := range answer.Runs {
			run.Computer = computer
			if run.Error != "" {
				run.Error = hvRemoteFriendlyError(run.Error)
			}
			result.Runs = append(result.Runs, run)
			failed := !run.OK || run.Error != "" || (run.Output != nil && (run.Output.Error != "" || run.Output.Refused != ""))
			if failed {
				stopped = apply
			}
			state, note := "done", ""
			if failed {
				state = "failed"
				switch {
				case run.Error != "":
					note = run.Error
				case run.Output != nil && run.Output.Refused != "":
					note = run.Output.Refused
				case run.Output != nil:
					note = run.Output.Error
				}
			} else if run.Restarted {
				note = "Restarted and answering over WinRM again."
			}
			live(func(l *hvBuildLive) { l.Finish(computer, state, note, time.Now()) })
		}
	}
	return result, runErr
}

func hvBuildWhereText(computers []string) string {
	if len(computers) == 1 && computers[0] == hvBuildHere {
		return "this computer"
	}
	return strings.Join(computers, ", ")
}

func hvBuildResultMessage(step hvBuildStepInfo, result *hvBuildStepResult) string {
	failures := []string{}
	for _, run := range result.Runs {
		where := run.Computer
		if where == hvBuildHere {
			where = "this computer"
		}
		switch {
		case run.Error != "":
			failures = append(failures, where+": "+run.Error)
		case run.Output != nil && run.Output.Error != "":
			failures = append(failures, where+": "+run.Output.Error)
		case run.Output != nil && run.Output.Refused != "":
			failures = append(failures, where+": "+run.Output.Refused)
		}
	}
	if len(failures) > 0 {
		return step.Title + " stopped. " + strings.Join(failures, " ")
	}
	if result.Mode == "preview" {
		if result.Changes == 0 {
			for _, run := range result.Runs {
				if run.Output != nil && len(run.Output.Blocks) > 0 {
					return step.Title + ": fix what is listed before it can run."
				}
			}
			return step.Title + ": nothing to change. This step is done."
		}
		return fmt.Sprintf("%s: %d change(s) to review. Approve to make them.", step.Title, result.Changes)
	}
	applied := 0
	for _, run := range result.Runs {
		if run.Output != nil {
			applied += len(run.Output.Applied)
		}
	}
	return fmt.Sprintf("%s: made %d change(s). Preview it again to check that nothing is left.", step.Title, applied)
}

// hvBuildOutputFolder is the plan's folder in the output folder, made once
// per session.
func (a *application) hvBuildOutputFolder(plan hvBuildPlan) (string, error) {
	a.mu.Lock()
	folder := a.hvBuild.folder
	a.mu.Unlock()
	if folder == "" {
		folder = a.vmwareOutputFolder("HyperV-Build_" + safeName(plan.Name))
	}
	if err := os.MkdirAll(folder, 0700); err != nil {
		return "", err
	}
	a.mu.Lock()
	a.hvBuild.folder = folder
	a.mu.Unlock()
	return folder, nil
}

// hvBuildKeepReport copies the validation report Test-Cluster wrote on this
// computer into the plan's output folder.
func (a *application) hvBuildKeepReport(plan hvBuildPlan, report, prefix string) (string, error) {
	extension := strings.ToLower(filepath.Ext(report))
	if extension != ".htm" && extension != ".html" && extension != ".mht" {
		return "", errors.New("the report is not an HTML or MHT file")
	}
	source, err := os.Open(report)
	if err != nil {
		return "", err
	}
	defer source.Close()
	folder, err := a.hvBuildOutputFolder(plan)
	if err != nil {
		return "", err
	}
	target := filepath.Join(folder, prefix+time.Now().Format("20060102-150405")+extension)
	file, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(file, io.LimitReader(source, 256<<20)); err != nil {
		file.Close()
		return "", err
	}
	return target, file.Close()
}

// hvBuildRecord appends what an approved step changed to Build-Log.txt in
// the plan's output folder.
func (a *application) hvBuildRecord(plan hvBuildPlan, step hvBuildStepInfo, result *hvBuildStepResult) {
	folder, err := a.hvBuildOutputFolder(plan)
	if err != nil {
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s (%s)\r\n", time.Now().Format("2006-01-02 15:04:05"), step.Title, plan.Name)
	for _, run := range result.Runs {
		where := run.Computer
		if where == hvBuildHere {
			where, _ = os.Hostname()
			where += " (this computer)"
		}
		switch {
		case run.Skipped:
			fmt.Fprintf(&b, "  %s: not run\r\n", where)
		case run.Error != "":
			fmt.Fprintf(&b, "  %s: failed: %s\r\n", where, run.Error)
		case run.Output != nil:
			for _, line := range run.Output.Applied {
				fmt.Fprintf(&b, "  %s: done: %s\r\n", where, line)
			}
			if run.Output.Error != "" {
				fmt.Fprintf(&b, "  %s: failed: %s\r\n", where, run.Output.Error)
			}
			if run.Output.Refused != "" {
				fmt.Fprintf(&b, "  %s: %s\r\n", where, run.Output.Refused)
			}
			if run.Restarted {
				fmt.Fprintf(&b, "  %s: restarted\r\n", where)
			}
		}
	}
	file, err := os.OpenFile(filepath.Join(folder, "Build-Log.txt"), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
	if err != nil {
		return
	}
	_, _ = file.WriteString(b.String() + "\r\n")
	_ = file.Close()
}

// handleHVBuildNetworkMap writes the plan's VM networks into the migration
// plan's network map so Move VMs connects each VM to the right switch and
// VLAN.
func (a *application) handleHVBuildNetworkMap(response http.ResponseWriter, request *http.Request) {
	if !decodeVMwareRequest(response, request, nil) {
		return
	}
	a.mu.Lock()
	build, inventory, migration, refusal := a.hvBuild.plan, a.vmware.inventory, a.vmware.plan, a.vmPlanSaveRefusalLocked()
	a.mu.Unlock()
	if refusal != "" {
		hvBuildFail(response, http.StatusConflict, refusal)
		return
	}
	if build == nil {
		hvBuildFail(response, http.StatusBadRequest, "Save the plan first.")
		return
	}
	if inventory == nil || migration == nil || !strings.EqualFold(inventory.Server, build.Source) {
		hvBuildFail(response, http.StatusBadRequest, "Open the VMware inventory of "+vmNonEmpty(build.Source, "the source")+" in Discovery first.")
		return
	}
	updated, changed := hvBuildApplyNetworkMap(*build, *migration)
	updated.Target = vmTargetHyperV
	updated, err := validateVMPlan(updated, inventory)
	if err != nil {
		hvBuildFail(response, http.StatusBadRequest, err.Error())
		return
	}
	saveErr := a.saveVMwarePlan(updated)
	a.mu.Lock()
	if a.vmware.inventory == inventory {
		a.vmware.plan = &updated
	}
	a.mu.Unlock()
	result := map[string]any{"ok": true, "changed": changed}
	if saveErr != nil {
		result["warning"] = "The network map is in use but could not be saved for next time: " + saveErr.Error()
	}
	writeJSON(response, http.StatusOK, result)
}

// hvBuildResultBlocked reports whether a preview found something that
// blocks its step.
func hvBuildResultBlocked(result *hvBuildStepResult) bool {
	for _, run := range result.Runs {
		if run.Error != "" || run.Output != nil && (len(run.Output.Blocks) > 0 || run.Output.Error != "" || run.Output.Refused != "") {
			return true
		}
	}
	return false
}

// hvBuildCheckAllMessage sums up Check every step, naming where to start.
func hvBuildCheckAllMessage(total, done, changes, blocked, skipped int, first string) string {
	text := fmt.Sprintf("Checked %d steps, nothing changed: %d done, %d with changes to review, %d blocked", total, done, changes, blocked)
	if skipped > 0 {
		text += fmt.Sprintf(", %d not ready to check", skipped)
	}
	text += "."
	if first != "" {
		text += " Start with " + first
	} else {
		text += " Every step is done."
	}
	return text
}

// runHVBuildVerify runs the engine's Verify mode for one node: it waits up
// to five minutes for WinRM and checks from the node. It changes nothing.
func (a *application) runHVBuildVerify(ctx context.Context, computer, address string, cluster []string, user, password string, into *hvBuildVerifyResult) error {
	want, _ := json.Marshal(map[string]any{"address": address, "cluster": cluster, "minutes": 5})
	return a.runHVBuild(ctx, "Verify", []string{computer}, string(want), nil, false, false, user, password, nil, into)
}

// hvBuildFactsManagementIP is the read node's management address: the one
// on the adapter or host adapter that holds the default route.
func hvBuildFactsManagementIP(facts *hvBuildNodeFacts) string {
	for _, nic := range facts.HostNICs {
		if nic.Gateway && len(nic.IPs) > 0 {
			return strings.SplitN(nic.IPs[0], "/", 2)[0]
		}
	}
	for _, adapter := range facts.Adapters {
		if adapter.Gateway && len(adapter.IPs) > 0 {
			return strings.SplitN(adapter.IPs[0], "/", 2)[0]
		}
	}
	return ""
}

// hvBuildAttachRead matches each read node to the ESXi host it was rebuilt
// from (saved layouts by MAC address, then management address; earlier
// discovery reads in the History folders when the plan has none), labels
// it with its Windows name and saves the plan. It only changes the plan.
func (a *application) hvBuildAttachRead(facts *hvBuildFacts) string {
	a.mu.Lock()
	if a.hvBuild.plan == nil || facts == nil {
		a.mu.Unlock()
		return ""
	}
	plan := *a.hvBuild.plan
	plan.Nodes = append([]hvBuildNode{}, plan.Nodes...)
	folders := a.vmware.outputFolders()
	root := a.defaultOutputRoot
	a.mu.Unlock()
	if strings.TrimSpace(root) == "" {
		root = defaultOutputRoot()
	}
	if plan.Source != "" {
		folders = append(folders, filepath.Join(root, "VMware_"+safeName(plan.Source)))
	}
	reads := map[string]hvBuildReadIdentity{}
	unmatched := []hvBuildReadIdentity{}
	for name, node := range facts.Nodes {
		if node.Facts == nil {
			continue
		}
		identity := hvBuildReadIdentity{Computer: node.Facts.Computer}
		for _, adapter := range node.Facts.Adapters {
			if adapter.MAC != "" {
				identity.MACs = append(identity.MACs, adapter.MAC)
			}
			for _, ip := range adapter.IPs {
				identity.IPs = append(identity.IPs, strings.SplitN(ip, "/", 2)[0])
			}
		}
		for _, nic := range node.Facts.HostNICs {
			for _, ip := range nic.IPs {
				identity.IPs = append(identity.IPs, strings.SplitN(ip, "/", 2)[0])
			}
		}
		reads[name] = identity
		if !plan.NoVMware && len(hvBuildMatchLayouts(plan.Layouts, identity)) == 0 {
			unmatched = append(unmatched, identity)
		}
	}
	if len(unmatched) > 0 {
		// Layouts saved by earlier discovery reads, for hosts removed from
		// vCenter before the plan kept them.
		if found := hvBuildLayoutsFromHistory(folders, unmatched, plan.Layouts); len(found) > 0 {
			plan.Layouts, _ = hvBuildMergeLayouts(plan.Layouts, found)
		}
		// Then every host the archive ever recorded, of any server.
		if found := hvBuildLayoutsFromArchive(a.hostArchiveStore().Records(), unmatched, plan.Layouts); len(found) > 0 {
			plan.Layouts, _ = hvBuildMergeLayouts(plan.Layouts, found)
		}
	}
	notes, ambiguous := hvBuildAttachReads(&plan, reads)
	checked, err := hvBuildCheckPlan(plan)
	if err != nil {
		return ""
	}
	a.mu.Lock()
	if a.hvBuild.plan == nil || !strings.EqualFold(a.hvBuild.plan.Name, checked.Name) {
		a.mu.Unlock()
		return ""
	}
	a.hvBuild.plan = &checked
	a.hvBuild.ambiguous = ambiguous
	a.hvBuild.serial++
	a.mu.Unlock()
	_ = a.saveHVBuildPlan(checked)
	if len(ambiguous) > 0 {
		names := []string{}
		for name := range ambiguous {
			names = append(names, name)
		}
		sort.Strings(names)
		notes = append(notes, strings.Join(names, ", ")+" match more than one saved ESXi host: choose which one each replaces in step 2.")
	}
	return strings.Join(notes, " ")
}

// handleHVBuildLayout saves one ESXi host's network layout from the open
// inventory into the plan ("Save this host's layout now"), before the host
// is removed from vCenter. It changes nothing on any host.
func (a *application) handleHVBuildLayout(response http.ResponseWriter, request *http.Request) {
	var input struct {
		Host string `json:"host"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.hvBuild.plan == nil {
		hvBuildFail(response, http.StatusBadRequest, "Save the plan first.")
		return
	}
	plan := *a.hvBuild.plan
	inventory := a.vmware.inventoryFor(plan.Source)
	if plan.NoVMware {
		hvBuildFail(response, http.StatusBadRequest, "This plan uses Windows server settings. Start a plan with VMware settings to import a layout.")
		return
	}
	if inventory == nil {
		for _, candidate := range a.vmware.inventories() {
			if candidate != nil && !strings.EqualFold(candidate.ServerType, hypervServerType) {
				inventory = candidate
			}
		}
	}
	if inventory == nil {
		hvBuildFail(response, http.StatusBadRequest, "Open the VMware inventory in Discovery first (read vCenter again while the host is still in it).")
		return
	}
	var layout hvBuildESXiLayout
	found := false
	for _, host := range inventory.Hosts {
		if strings.EqualFold(host.Name, strings.TrimSpace(input.Host)) {
			layout, found = hvBuildLayoutFromHost(host, inventory.Server, inventory.CollectedAt)
		}
	}
	if !found {
		hvBuildFail(response, http.StatusNotFound, input.Host+" is not in the open inventory, or the inventory has no network details for it. Read vCenter again in Discovery while the host is still in it.")
		return
	}
	plan.Layouts, _ = hvBuildMergeLayouts(plan.Layouts, []hvBuildESXiLayout{layout})
	plan.UpdatedAt = time.Now().UTC()
	a.hvBuild.plan = &plan
	a.hvBuild.serial++
	if err := a.saveHVBuildPlan(plan); err != nil {
		hvBuildFail(response, http.StatusInternalServerError, "The layout is in the plan but could not be saved: "+err.Error())
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "plan": plan, "layout": layout})
}

// hvBuildCopyUpdate copies the update package to the node's own folder
// (through its administrative share, or directly on this computer) and
// returns the function that deletes that copy.
func hvBuildCopyUpdate(computer, pkg, user, password string) (func(), error) {
	if err := hvBuildCheckUpdatePackage(pkg); err != nil || strings.TrimSpace(pkg) == "" {
		return func() {}, errors.New("choose the update package in Host settings first")
	}
	source, err := os.Open(pkg)
	if err != nil {
		return func() {}, fmt.Errorf("the update package could not be opened on this computer: %v", err)
	}
	defer source.Close()
	folder := hvBuildUpdatesFolder
	disconnect := func() {}
	if !hvBuildLocalNode(computer) {
		disconnect, err = replConnectIPC(computer, user, password)
		if err != nil {
			return func() {}, err
		}
		folder = `\\` + computer + `\C$` + strings.TrimPrefix(hvBuildUpdatesFolder, "C:")
	}
	target := filepath.Join(folder, hvBuildUpdatePackageName(pkg))
	if err := os.MkdirAll(folder, 0700); err != nil {
		disconnect()
		return func() {}, fmt.Errorf("could not make %s: %v", folder, err)
	}
	file, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err == nil {
		_, err = io.Copy(file, source)
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
	}
	remove := func() {
		_ = os.Remove(target)
		disconnect()
	}
	if err != nil {
		remove()
		return func() {}, fmt.Errorf("could not copy the update package to %s: %v", computer, err)
	}
	return remove, nil
}
