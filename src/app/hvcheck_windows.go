//go:build windows

package main

// Built-in verification for Build Hyper-V hosts (rule 99, hvcheck.go): reads
// each computer with Build-HyperVHost.ps1's Check mode (read only) and the
// cluster from this computer, runs the checks gated at a step, and keeps
// the record beside the plan. A verification is not a critical operation:
// it changes nothing.

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// hvCheckComputerLimit bounds the read of one computer, so one node that
// hangs never holds the others' results.
const hvCheckComputerLimit = 4 * time.Minute

func (a *application) hvCheckRecordPath(plan string) string {
	return filepath.Join(a.hvBuildRoot(), "Verification", safeName(plan)+".json")
}

// Caller holds a.mu.
func (a *application) hvCheckRecordLocked() *hvCheckRecord {
	r := &a.hvBuild
	if r.plan == nil {
		return nil
	}
	if r.checks == nil || !strings.EqualFold(r.checks.Plan, r.plan.Name) {
		data, _ := os.ReadFile(a.hvCheckRecordPath(r.plan.Name))
		r.checks = hvCheckDecodeRecord(data, r.plan.Name)
	}
	return r.checks
}

func (a *application) hvCheckSave(record *hvCheckRecord) {
	path := a.hvCheckRecordPath(record.Plan)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return
	}
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return
	}
	if os.WriteFile(path+".tmp", data, 0600) == nil {
		_ = atomicReplaceFile(path+".tmp", path)
	}
}

// hvCheckRunNow reads what the checks need and runs them. It never changes
// anything on any computer.
func (a *application) hvCheckRunNow(ctx context.Context, plan hvBuildPlan, step, phase, user, password string, facts ...func(*hvCheckInput)) *hvCheckRunView {
	defs := hvCheckDefsFor(step, phase)
	run := func(results []hvCheckResult, err error) *hvCheckRunView {
		view := hvCheckNewRun(step, phase, hvBuildRevision(plan), time.Now(), results)
		if err != nil {
			view.Error = err.Error()
		}
		return view
	}
	if len(defs) == 0 {
		return nil
	}
	in := &hvCheckInput{Plan: plan, Step: step, Phase: phase, Nodes: map[string]*hvCheckNode{}, Now: time.Now()}
	if hvCheckNeedsCluster(plan, defs) {
		in.Cluster = a.hvCheckReadCluster(ctx, plan, user, password)
	}
	in.Members = hvCheckMembers(plan, in.Cluster)
	if hvCheckNeedsNodes(defs) {
		var mu sync.Mutex
		var wg sync.WaitGroup
		slots := make(chan struct{}, 4)
		for _, want := range hvCheckWants(plan, in.Members) {
			want := want
			wg.Add(1)
			go func() {
				defer wg.Done()
				slots <- struct{}{}
				defer func() { <-slots }()
				node := a.hvCheckReadComputer(ctx, want, user, password)
				mu.Lock()
				in.Nodes[want.Computer] = node
				mu.Unlock()
			}()
		}
		wg.Wait()
	}
	if ctx.Err() != nil {
		return run(nil, ctx.Err())
	}
	a.mu.Lock()
	record := a.hvCheckRecordLocked()
	report := a.hvBuild.report
	if record != nil {
		in.BootBefore = record.BootBefore
	}
	a.mu.Unlock()
	if report != "" {
		if data, err := os.ReadFile(report); err == nil {
			in.ValidationReport = string(data)
		}
	}
	if step != hvCheckStepRead && step != hvCheckStepAll && step != "" && step != "restart" {
		in.BootBefore = nil
	}
	for _, add := range facts {
		add(in)
	}
	in.Sources, in.Errors = hvCheckSourcesFor(ctx, plan, defs)
	view := run(hvRunChecks(defs, in), nil)
	if roles := hvCheckVMRoles(in.Cluster); roles != nil {
		a.mu.Lock()
		if record := a.hvCheckRecordLocked(); record != nil {
			record.ClusterVMs = roles
		}
		a.mu.Unlock()
	}
	if step == "restart" && phase == hvCheckPre {
		a.mu.Lock()
		if record := a.hvCheckRecordLocked(); record != nil {
			record.BootBefore = hvCheckBootTimes(in.Nodes)
		}
		a.mu.Unlock()
	}
	return view
}

func (a *application) hvCheckReadComputer(ctx context.Context, want hvCheckWant, user, password string) *hvCheckNode {
	if hvBuildLocalNode(want.Computer) && !isAdministrator() {
		return &hvCheckNode{Computer: want.Computer, Error: want.Computer + " is this computer: run the application as administrator to check it."}
	}
	limited, cancel := context.WithTimeout(ctx, hvCheckComputerLimit)
	defer cancel()
	var answer hvCheckEngineAnswer
	err := a.runHVBuild(limited, "Check", []string{want.Computer}, hvCheckScript(want), nil, false, false, user, password, nil, &answer)
	if limited.Err() == context.DeadlineExceeded {
		err = context.DeadlineExceeded
	}
	return hvCheckNodeFrom(want.Computer, answer, err)
}

// hvCheckReadCluster reads the cluster from this computer (the Failover
// Cluster module the cluster steps install here); when this computer cannot,
// it reads the local cluster on the first member.
func (a *application) hvCheckReadCluster(ctx context.Context, plan hvBuildPlan, user, password string) *hvCheckCluster {
	limited, cancel := context.WithTimeout(ctx, hvCheckComputerLimit)
	defer cancel()
	var answer hvCheckEngineAnswer
	err := a.runHVBuild(limited, "Check", nil, hvCheckClusterScript(plan.Cluster.Name), nil, false, false, "", "", nil, &answer)
	cluster, err := hvCheckClusterFrom(answer, err)
	if err == nil {
		return cluster
	}
	first := err
	for _, member := range append(hvBuildMembers(plan), hvBuildNodeNames(hvBuildActive(plan))...) {
		if member == "" {
			continue
		}
		var remote hvCheckEngineAnswer
		runErr := a.runHVBuild(limited, "Check", []string{member}, hvCheckClusterScript("."), nil, false, false, user, password, nil, &remote)
		if cluster, err := hvCheckClusterFrom(remote, runErr); err == nil {
			if !strings.EqualFold(hvBuildShort(cluster.Name), hvBuildShort(plan.Cluster.Name)) {
				continue
			}
			return cluster
		}
	}
	return &hvCheckCluster{Name: plan.Cluster.Name, Error: first.Error()}
}

// hvCheckKeep stores a run in the record and saves it.
func (a *application) hvCheckKeep(plan hvBuildPlan, view *hvCheckRunView) {
	if view == nil {
		return
	}
	a.mu.Lock()
	record := a.hvCheckRecordLocked()
	if record == nil || !strings.EqualFold(record.Plan, plan.Name) {
		a.mu.Unlock()
		return
	}
	record.Add(view)
	copyOf := *record
	a.hvBuild.serial++
	a.mu.Unlock()
	a.hvCheckSave(&copyOf)
	a.vmwareLog("%s %s", hvCheckRunTitle(plan, view), hvCheckSummaryText(view))
}

func hvCheckRunTitle(plan hvBuildPlan, view *hvCheckRunView) string {
	switch view.Key {
	case hvCheckStepAll, "":
		return "Verify everything:"
	case hvCheckStepRead:
		return "Read nodes:"
	}
	if step, ok := hvBuildStepByID(plan, view.Key); ok {
		return step.Title + ":"
	}
	return view.Key + ":"
}

// handleHVCheckVerify runs the checks of one step (pre and post) or of the
// whole plan, now. It changes nothing.
func (a *application) handleHVCheckVerify(response http.ResponseWriter, request *http.Request) {
	var input struct {
		Step string `json:"step"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	a.mu.Lock()
	planPointer := a.hvBuild.plan
	user, password := a.hvBuild.user, a.hvBuild.password
	busy := a.hvBuild.verifying
	live := a.hvBuild.live != nil
	a.mu.Unlock()
	if planPointer == nil {
		hvBuildFail(response, http.StatusBadRequest, "Save the plan first.")
		return
	}
	plan := *planPointer
	step := strings.TrimSpace(input.Step)
	if step != "" && step != hvCheckStepAll && step != hvCheckStepRead {
		if _, ok := hvBuildStepByID(plan, step); !ok {
			hvBuildFail(response, http.StatusBadRequest, "That step is not part of this plan.")
			return
		}
	}
	if busy {
		hvBuildFail(response, http.StatusConflict, "A verification is running. Wait for it to finish.")
		return
	}
	if live {
		hvBuildFail(response, http.StatusConflict, "A step is being applied. Verify once it has finished.")
		return
	}
	if len(hvCheckDefsFor(step, hvCheckVerify)) == 0 {
		hvBuildFail(response, http.StatusBadRequest, "No built-in check applies to this step.")
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	a.hvBuild.verifying, a.hvBuild.verifyCancel, a.hvBuild.verifyStep = true, cancel, step
	a.hvBuild.serial++
	a.mu.Unlock()
	go func() {
		defer cancel()
		view := a.hvCheckRunNow(ctx, plan, step, hvCheckVerify, user, password)
		a.hvCheckKeep(plan, view)
		a.mu.Lock()
		a.hvBuild.verifying, a.hvBuild.verifyCancel, a.hvBuild.verifyStep = false, nil, ""
		if view != nil && a.hvBuild.plan != nil && strings.EqualFold(a.hvBuild.plan.Name, plan.Name) {
			a.hvBuild.message, a.hvBuild.failed = hvCheckRunTitle(plan, view)+" "+hvCheckSummaryText(view), view.Error != ""
		}
		a.hvBuild.serial++
		a.mu.Unlock()
	}()
	writeJSON(response, http.StatusAccepted, map[string]any{"ok": true})
}

// handleHVCheckStop stops a running verification.
func (a *application) handleHVCheckStop(response http.ResponseWriter, request *http.Request) {
	if !decodeVMwareRequest(response, request, nil) {
		return
	}
	a.mu.Lock()
	if a.hvBuild.verifyCancel != nil {
		a.hvBuild.verifyCancel()
	}
	a.mu.Unlock()
	writeJSON(response, http.StatusOK, map[string]any{"ok": true})
}

// hvCheckPreviewGate runs a step's pre-checks after its preview: a Fail
// keeps the preview from being approved, with the reason in the message.
func (a *application) hvCheckPreviewGate(ctx context.Context, plan hvBuildPlan, step hvBuildStepInfo, result *hvBuildStepResult, user, password string) string {
	if len(hvChecksFor(hvCheckGateKey(step.ID), hvCheckPre)) == 0 {
		return ""
	}
	view := a.hvCheckRunNow(ctx, plan, step.ID, hvCheckPre, user, password)
	if view == nil {
		return ""
	}
	a.hvCheckKeep(plan, view)
	result.CheckPhase, result.CheckWorst = view.Phase, view.Worst
	if hvCheckGateBlocks(view) {
		result.Approvable = false
		return hvCheckSummaryText(view) + " A check before this step failed, so it cannot be applied yet: " + hvCheckFirstFailure(view)
	}
	return ""
}

// hvCheckPostGate runs a step's post-checks after it was applied: a Fail
// keeps the step from Done.
func (a *application) hvCheckPostGate(ctx context.Context, plan hvBuildPlan, step hvBuildStepInfo, result *hvBuildStepResult, user, password string) string {
	if len(hvChecksFor(hvCheckGateKey(step.ID), hvCheckPost)) == 0 || (!result.Done && !strings.HasPrefix(step.ID, hvBuildLMTestPrefix)) {
		return ""
	}
	// The live migration test reports even when it stopped part way.
	lm := func(in *hvCheckInput) {
		for _, run := range result.Runs {
			if run.Output != nil {
				if found := hvCheckDecodeLM(run.Output.LiveMigration); found != nil {
					in.LiveMigration = found
				}
			}
		}
	}
	view := a.hvCheckRunNow(ctx, plan, step.ID, hvCheckPost, user, password, lm)
	if view == nil {
		return ""
	}
	a.hvCheckKeep(plan, view)
	result.CheckPhase, result.CheckWorst = view.Phase, view.Worst
	if view.Worst == hvCheckFail || view.Error != "" {
		result.Done = false
		return hvCheckSummaryText(view) + " The step ran, but a check after it failed: " + hvCheckFirstFailure(view)
	}
	return hvCheckSummaryText(view)
}

func hvCheckFirstFailure(view *hvCheckRunView) string {
	if view.Error != "" {
		return view.Error
	}
	for _, line := range hvCheckFailures(view.Results) {
		return line
	}
	return ""
}

// handleHVCheckReport writes the verification report (HTML and Word) for the
// cluster or one node into the plan's output folder and returns the ticket
// note. It reads only the saved record.
func (a *application) handleHVCheckReport(response http.ResponseWriter, request *http.Request) {
	var input struct {
		Scope string `json:"scope"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	a.mu.Lock()
	planPointer := a.hvBuild.plan
	var record hvCheckRecord
	if r := a.hvCheckRecordLocked(); r != nil {
		record = *r
	}
	a.mu.Unlock()
	if planPointer == nil {
		hvBuildFail(response, http.StatusBadRequest, "Save the plan first.")
		return
	}
	plan := *planPointer
	scope := strings.TrimSpace(input.Scope)
	if scope != "" {
		known := false
		for _, name := range hvCheckReportScopes(plan, &record) {
			known = known || strings.EqualFold(name, scope)
		}
		if !known {
			hvBuildFail(response, http.StatusBadRequest, "That computer is not in this plan's checks.")
			return
		}
	}
	if len(record.Latest()) == 0 {
		hvBuildFail(response, http.StatusBadRequest, "Verify first: there are no results to report yet.")
		return
	}
	folder, err := a.hvBuildOutputFolder(plan)
	if err != nil {
		hvBuildFail(response, http.StatusInternalServerError, "The output folder could not be made: "+err.Error())
		return
	}
	now := time.Now()
	name := "Verification-" + safeName(hvCheckEmpty(scope, "Cluster")) + "-" + now.Format("20060102-150405")
	page, err := hvCheckReportHTML(plan, &record, scope, now)
	if err == nil {
		err = os.WriteFile(filepath.Join(folder, name+".html"), []byte(page), 0600)
	}
	if err == nil {
		err = hvCheckReportDocx(plan, &record, scope, now, filepath.Join(folder, name+".docx"))
	}
	if err == nil {
		err = writeStatusReportPDF(filepath.Join(folder, name+".pdf"), hvCheckReportDoc(plan, &record, scope, now), appVersion)
	}
	if err != nil {
		hvBuildFail(response, http.StatusInternalServerError, "The report could not be written: "+err.Error())
		return
	}
	a.mu.Lock()
	a.hvBuild.verifyReport = filepath.Join(folder, name+".html")
	a.hvBuild.serial++
	a.mu.Unlock()
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "path": filepath.Join(folder, name+".html"), "note": hvCheckTicketNote(plan, &record, scope, now)})
}

// hvCheckRunbookVerification is the open Build Hyper-V hosts plan's latest
// verification for the migration runbook, or nothing.
func (a *application) hvCheckRunbookVerification() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	record := a.hvCheckRecordLocked()
	if record == nil || a.hvBuild.plan == nil {
		return nil
	}
	lines := hvCheckRunbookLines(*a.hvBuild.plan, record)
	if len(lines) == 0 {
		return nil
	}
	return append([]string{"Plan " + a.hvBuild.plan.Name + "."}, lines...)
}

// handleHVCheckWatch starts (days and minutes) or stops (days 0) the watch
// after the build. It changes nothing on any computer.
func (a *application) handleHVCheckWatch(response http.ResponseWriter, request *http.Request) {
	var input struct {
		Days    int `json:"days"`
		Minutes int `json:"minutes"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	watch, err := hvCheckNewWatch(input.Days, input.Minutes, time.Now())
	if err != nil {
		hvBuildFail(response, http.StatusBadRequest, err.Error()+".")
		return
	}
	a.mu.Lock()
	record := a.hvCheckRecordLocked()
	if record == nil {
		a.mu.Unlock()
		hvBuildFail(response, http.StatusBadRequest, "Save the plan first.")
		return
	}
	record.Watch = watch
	copyOf := *record
	a.hvBuild.serial++
	a.mu.Unlock()
	a.hvCheckSave(&copyOf)
	if watch == nil {
		a.vmwareLog("Stopped the watch after the build of %s.", copyOf.Plan)
	} else {
		a.vmwareLog("Watching %s every %d minutes until %s.", copyOf.Plan, watch.Minutes, uiWhen(watch.Until))
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true})
}

// runHVCheckWatch runs the watch's checks when they are due, while the
// application is open with the plan, and never beside a verification or an
// apply.
func (a *application) runHVCheckWatch() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		a.mu.Lock()
		record := a.hvCheckRecordLocked()
		planPointer := a.hvBuild.plan
		due := record != nil && planPointer != nil && record.Watch.Due(time.Now()) && !a.hvBuild.verifying && a.hvBuild.live == nil
		var plan hvBuildPlan
		var user, password string
		if due {
			plan, user, password = *planPointer, a.hvBuild.user, a.hvBuild.password
			a.hvBuild.verifying, a.hvBuild.verifyStep = true, hvCheckStepWatch
			a.hvBuild.serial++
		}
		a.mu.Unlock()
		if !due {
			continue
		}
		ctx, cancel := context.WithCancel(context.Background())
		a.mu.Lock()
		a.hvBuild.verifyCancel = cancel
		a.mu.Unlock()
		view := a.hvCheckRunNow(ctx, plan, hvCheckStepWatch, hvCheckPost, user, password)
		cancel()
		var previous *hvCheckRunView
		a.mu.Lock()
		if r := a.hvCheckRecordLocked(); r != nil && strings.EqualFold(r.Plan, plan.Name) {
			previous = r.Runs[hvCheckStepWatch]
			if r.Watch != nil {
				r.Watch.Last = time.Now()
				r.Watch.New = hvCheckNewFailures(previous, view)
			}
		}
		a.hvBuild.verifying, a.hvBuild.verifyCancel, a.hvBuild.verifyStep = false, nil, ""
		a.hvBuild.serial++
		a.mu.Unlock()
		if view == nil {
			view = hvCheckNewRun(hvCheckStepWatch, hvCheckPost, hvBuildRevision(plan), time.Now(), nil)
		}
		a.hvCheckKeep(plan, view)
		for _, line := range hvCheckNewFailures(previous, view) {
			a.vmwareLog("Watch after the build of %s found a new failure: %s", plan.Name, line)
			a.alertEmit(alEvent{Kind: alVerifyFailed, Title: alEventInfoFor(alVerifyFailed).Title, Severity: "error", Key: "hvbuild:" + plan.Name, Name: plan.Name, Method: "Build Hyper-V hosts", Detail: "Checks after the build", Reason: line})
		}
	}
}
