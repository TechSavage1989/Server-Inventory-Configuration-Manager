package main

// Built-in verification for Build Hyper-V hosts (rule 96): every check an
// engineer would otherwise type by hand is a read-only check with a result
// of Pass, Warn or Fail, the value it expected, the value it found and the
// evidence behind it, and, where one exists, a Fix the operator previews and
// approves like any step.
//
// A check never changes anything. Facts are read by Build-HyperVHost.ps1's
// Check mode (and by connectors such as the switch and SAN readers, through
// check sources); the checks registered here judge them against the plan and
// the existing nodes. Each check runs at the steps and phases it names: a
// pre-check with a Fail blocks Apply, and post-checks run after Apply and
// decide whether the step is Done.
//
// This file is untagged so the catalog, gates and every check's judgement
// are tested on any platform from recorded facts.

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// Check statuses. Skip means the check had nothing to look at (no iSCSI in
// the plan, a node that did not answer is a Fail instead).
const (
	hvCheckPass = "pass"
	hvCheckWarn = "warn"
	hvCheckFail = "fail"
	hvCheckSkip = "skip"
)

// Check phases: pre runs before Apply (a Fail blocks it), post runs after
// Apply (any Fail keeps the step from Done).
const (
	hvCheckPre  = "pre"
	hvCheckPost = "post"
)

// Pseudo steps that are not in the plan's step list: Read nodes, and the
// whole plan (Verify everything runs every check once).
const (
	hvCheckStepRead = "read"
	hvCheckStepAll  = "all"
	// hvCheckStepWatch is the watch after the build: checks gated there
	// run again on a schedule (hvcheck_watch.go).
	hvCheckStepWatch = "watch"
)

// hvCheckResult is one check's result for one target (a node, a disk, a
// path, the cluster). Its JSON is the shape every check and connector uses.
type hvCheckResult struct {
	ID     string `json:"id"`
	Title  string `json:"title,omitempty"`
	Number int    `json:"number,omitempty"`
	Target string `json:"target"`
	// Item names what was checked on the target ("Time zone", "Path
	// 10.0.20.11 to 10.0.20.50"), so the comparison view can line the
	// same item up across computers.
	Item string `json:"item,omitempty"`
	// Node is the plan node a per-node Fix runs for (its step's %s).
	Node     string    `json:"node,omitempty"`
	Status   string    `json:"status"`
	Expected string    `json:"expected"`
	Actual   string    `json:"actual"`
	Evidence []string  `json:"evidence"`
	FixID    string    `json:"fixId,omitempty"`
	At       time.Time `json:"at"`
}

// hvCheckGate names a step (or hvCheckStepRead) and the phase a check runs
// in there.
type hvCheckGate struct {
	Step  string `json:"step"`
	Phase string `json:"phase"`
}

// hvCheckInput is everything a check may judge. Nodes holds what the Check
// mode read from each computer (new nodes and existing members, by the
// name they were reached with); Sources holds what each registered check
// source returned (switch views, SAN snapshots, backup coverage), by source
// name, and Errors the sources that failed.
type hvCheckInput struct {
	Plan    hvBuildPlan
	Step    string
	Phase   string
	Nodes   map[string]*hvCheckNode
	Members []string
	Cluster *hvCheckCluster
	Sources map[string]any
	Errors  map[string]string
	// BootBefore holds each computer's boot time read before a restart
	// step, by the name in Nodes (check 17).
	BootBefore map[string]string
	// ValidationReport is the text of the latest cluster validation report
	// (check 14).
	ValidationReport string
	// LiveMigration is what the live migration test reported (check 16).
	LiveMigration *hvCheckLMResult
	Now           time.Time
}

// hvCheckDef is one check of the catalog.
type hvCheckDef struct {
	ID     string
	Number int
	Title  string
	// Gates lists where the check runs; Verify everything runs it too.
	Gates []hvCheckGate
	// Needs lists the check sources it reads; the runner asks only for
	// those, once per run.
	Needs []string
	Run   func(in *hvCheckInput) []hvCheckResult
}

// hvCheckFix is a Fix a result can point to. Kind "step" runs a plan step
// or per-node step (Step, with %s for the target node) through the usual
// preview, approval and change hash; "endpoint" posts to an endpoint that
// previews and needs approval itself; "guidance" changes nothing and shows
// the result's evidence as what to do.
type hvCheckFix struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Kind     string `json:"kind"`
	Step     string `json:"step,omitempty"`
	Endpoint string `json:"endpoint,omitempty"`
}

// hvCheckSource reads facts a check needs from outside the nodes (a switch,
// an array, a backup service). It must only read.
type hvCheckSource func(ctx context.Context, plan hvBuildPlan) (any, error)

var hvCheckRegistry = struct {
	sync.Mutex
	checks  []hvCheckDef
	fixes   map[string]hvCheckFix
	sources map[string]hvCheckSource
}{fixes: map[string]hvCheckFix{}, sources: map[string]hvCheckSource{}}

// hvRegisterCheck adds a check to the catalog; a check with the same ID
// replaces the earlier one. Call it from init.
func hvRegisterCheck(def hvCheckDef) {
	if def.ID == "" || def.Run == nil {
		panic("hvRegisterCheck: a check needs an ID and Run")
	}
	hvCheckRegistry.Lock()
	defer hvCheckRegistry.Unlock()
	for index, existing := range hvCheckRegistry.checks {
		if existing.ID == def.ID {
			hvCheckRegistry.checks[index] = def
			return
		}
	}
	hvCheckRegistry.checks = append(hvCheckRegistry.checks, def)
	sort.SliceStable(hvCheckRegistry.checks, func(i, j int) bool {
		a, b := hvCheckRegistry.checks[i], hvCheckRegistry.checks[j]
		if a.Number != b.Number {
			return a.Number < b.Number
		}
		return a.ID < b.ID
	})
}

// hvRegisterCheckFix adds a Fix results can name by ID.
func hvRegisterCheckFix(fix hvCheckFix) {
	if fix.ID == "" {
		panic("hvRegisterCheckFix: a fix needs an ID")
	}
	hvCheckRegistry.Lock()
	hvCheckRegistry.fixes[fix.ID] = fix
	hvCheckRegistry.Unlock()
}

// hvRegisterCheckSource adds a source checks can name in Needs. It can be
// called at any time (a connector registers its source once it is set up).
func hvRegisterCheckSource(name string, source hvCheckSource) {
	hvCheckRegistry.Lock()
	if source == nil {
		delete(hvCheckRegistry.sources, name)
	} else {
		hvCheckRegistry.sources[name] = source
	}
	hvCheckRegistry.Unlock()
}

// hvCheckCatalog lists every registered check.
func hvCheckCatalog() []hvCheckDef {
	hvCheckRegistry.Lock()
	defer hvCheckRegistry.Unlock()
	return append([]hvCheckDef(nil), hvCheckRegistry.checks...)
}

// hvCheckFixes lists every registered Fix by ID.
func hvCheckFixes() map[string]hvCheckFix {
	hvCheckRegistry.Lock()
	defer hvCheckRegistry.Unlock()
	out := make(map[string]hvCheckFix, len(hvCheckRegistry.fixes))
	for id, fix := range hvCheckRegistry.fixes {
		out[id] = fix
	}
	return out
}

// hvChecksFor lists the checks that run at a step and phase. Step
// hvCheckStepAll lists every check whatever the phase.
func hvChecksFor(step, phase string) []hvCheckDef {
	out := []hvCheckDef{}
	for _, def := range hvCheckCatalog() {
		if step == hvCheckStepAll {
			out = append(out, def)
			continue
		}
		for _, gate := range def.Gates {
			if gate.Step == step && (phase == "" || gate.Phase == phase) {
				out = append(out, def)
				break
			}
		}
	}
	return out
}

// hvCheckSourcesFor reads every source the checks need, once each.
func hvCheckSourcesFor(ctx context.Context, plan hvBuildPlan, defs []hvCheckDef) (map[string]any, map[string]string) {
	values, errs := map[string]any{}, map[string]string{}
	hvCheckRegistry.Lock()
	sources := make(map[string]hvCheckSource, len(hvCheckRegistry.sources))
	for name, source := range hvCheckRegistry.sources {
		sources[name] = source
	}
	hvCheckRegistry.Unlock()
	for _, def := range defs {
		for _, name := range def.Needs {
			if _, done := values[name]; done {
				continue
			}
			if _, done := errs[name]; done {
				continue
			}
			source := sources[name]
			if source == nil {
				errs[name] = "not set up"
				continue
			}
			value, err := hvCheckReadSource(ctx, source, plan)
			if err != nil {
				errs[name] = err.Error()
				continue
			}
			values[name] = value
		}
	}
	return values, errs
}

func hvCheckReadSource(ctx context.Context, source hvCheckSource, plan hvBuildPlan) (value any, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			value, err = nil, fmt.Errorf("the reader stopped: %v", recovered)
		}
	}()
	return source(ctx, plan)
}

// hvRunChecks runs the checks on the input. A check that stops with a panic
// gives one Fail naming that, never a missing result; every result gets
// the check's ID, number and title when it left them out, the run's time,
// and a known status.
func hvRunChecks(defs []hvCheckDef, in *hvCheckInput) []hvCheckResult {
	if in.Now.IsZero() {
		in.Now = time.Now()
	}
	out := []hvCheckResult{}
	for _, def := range defs {
		results := hvRunOneCheck(def, in)
		for _, result := range results {
			if result.ID == "" {
				result.ID = def.ID
			}
			if result.Number == 0 {
				result.Number = def.Number
			}
			if result.Title == "" {
				result.Title = def.Title
			}
			switch result.Status {
			case hvCheckPass, hvCheckWarn, hvCheckFail, hvCheckSkip:
			default:
				result.Status = hvCheckFail
				result.Evidence = append(result.Evidence, "The check gave no known status.")
			}
			if result.Evidence == nil {
				result.Evidence = []string{}
			}
			result.At = in.Now
			out = append(out, result)
		}
	}
	return out
}

func hvRunOneCheck(def hvCheckDef, in *hvCheckInput) (results []hvCheckResult) {
	defer func() {
		if recovered := recover(); recovered != nil {
			results = []hvCheckResult{{ID: def.ID, Target: "check", Status: hvCheckFail, Expected: "The check runs", Actual: "The check stopped", Evidence: []string{fmt.Sprint(recovered)}}}
		}
	}()
	for _, name := range def.Needs {
		if reason, failed := in.Errors[name]; failed {
			return []hvCheckResult{{ID: def.ID, Target: name, Status: hvCheckSkip, Expected: name + " is read", Actual: "Not read: " + reason, Evidence: []string{}}}
		}
	}
	return def.Run(in)
}

// hvCheckWorst is the worst status of the results: fail, then warn, then
// pass; skip only when every result is skip or there are none.
func hvCheckWorst(results []hvCheckResult) string {
	worst := hvCheckSkip
	rank := map[string]int{hvCheckSkip: 0, hvCheckPass: 1, hvCheckWarn: 2, hvCheckFail: 3}
	for _, result := range results {
		if rank[result.Status] > rank[worst] {
			worst = result.Status
		}
	}
	return worst
}

// hvCheckFailures lists the failed results as one line each.
func hvCheckFailures(results []hvCheckResult) []string {
	out := []string{}
	for _, result := range results {
		if result.Status == hvCheckFail {
			out = append(out, hvCheckLine(result))
		}
	}
	return out
}

// hvCheckLine is a result as one plain line.
func hvCheckLine(result hvCheckResult) string {
	title := result.Title
	if title == "" {
		title = result.ID
	}
	line := title
	if result.Target != "" {
		line += " (" + result.Target + ")"
	}
	line += ": " + strings.ToUpper(result.Status[:1]) + result.Status[1:]
	if result.Actual != "" {
		line += ", found " + result.Actual
	}
	if result.Expected != "" && result.Status != hvCheckPass {
		line += ", expected " + result.Expected
	}
	return line
}

// hvCheckCatalogEntry is one check as the page lists it.
type hvCheckCatalogEntry struct {
	ID     string        `json:"id"`
	Number int           `json:"number"`
	Title  string        `json:"title"`
	Gates  []hvCheckGate `json:"gates"`
}

// hvCheckCatalogView lists every check for the page.
func hvCheckCatalogView() []hvCheckCatalogEntry {
	out := []hvCheckCatalogEntry{}
	for _, def := range hvCheckCatalog() {
		gates := def.Gates
		if gates == nil {
			gates = []hvCheckGate{}
		}
		out = append(out, hvCheckCatalogEntry{ID: def.ID, Number: def.Number, Title: def.Title, Gates: gates})
	}
	return out
}
