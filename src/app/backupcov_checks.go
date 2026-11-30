package main

// Backup coverage and identity checks in the shared check catalog
// (hvcheck.go). They need no WinRM: their facts come from the "acronis"
// check source, which the Windows side registers once Acronis is set up
// (backupcov_windows.go) and which only reads. They run in the
// post-migration watch and after a cutover; Backups and identity runs them
// from its own screen too.

import "time"

const bcCheckSource = "acronis"

// bcSourceView is what the acronis check source returns.
type bcSourceView struct {
	Coverage  []bcRow      `json:"coverage"`
	Identity  []idRow      `json:"identity"`
	FirstRuns []bcFirstRun `json:"firstRuns"`
}

func bcSourceFrom(in *hvCheckInput) *bcSourceView {
	if in == nil || in.Sources == nil {
		return nil
	}
	view, _ := in.Sources[bcCheckSource].(*bcSourceView)
	return view
}

// bcFirstRunChecks gives each scheduled first-backup check's result: the
// judgement once it is due, Skip with its time until then.
func bcFirstRunChecks(view *bcSourceView, now time.Time) []hvCheckResult {
	rows := map[string]bcRow{}
	for _, row := range view.Coverage {
		rows[row.VM.Key] = row
	}
	out := []hvCheckResult{}
	for _, f := range view.FirstRuns {
		if f.Result != nil {
			out = append(out, *f.Result)
			continue
		}
		row, ok := rows[f.Key]
		switch {
		case now.Before(f.Due):
			out = append(out, hvCheckResult{ID: bcCheckFirstRun, Target: f.Name, Status: hvCheckSkip, Expected: "a successful backup after the cutover at " + bcTime(f.CutoverAt), Actual: "checked at " + bcTime(f.Due), Evidence: []string{}})
		case ok:
			out = append(out, bcFirstRunResult(row, now))
		}
	}
	return out
}

func init() {
	gates := []hvCheckGate{{Step: "watch", Phase: hvCheckPost}, {Step: "cutover", Phase: hvCheckPost}}
	hvRegisterCheck(hvCheckDef{ID: bcCheckCoverage, Number: 61, Title: "Backup coverage", Gates: gates, Needs: []string{bcCheckSource}, Run: func(in *hvCheckInput) []hvCheckResult {
		view := bcSourceFrom(in)
		if view == nil {
			return nil
		}
		out := make([]hvCheckResult, 0, len(view.Coverage))
		for _, row := range view.Coverage {
			out = append(out, row.Check)
		}
		return out
	}})
	hvRegisterCheck(hvCheckDef{ID: bcCheckFirstRun, Number: 62, Title: "First backup after the cutover", Gates: gates, Needs: []string{bcCheckSource}, Run: func(in *hvCheckInput) []hvCheckResult {
		view := bcSourceFrom(in)
		if view == nil {
			return nil
		}
		return bcFirstRunChecks(view, in.Now)
	}})
	hvRegisterCheck(hvCheckDef{ID: idCheckDuplicate, Number: 63, Title: "One record per machine", Gates: gates, Needs: []string{bcCheckSource}, Run: func(in *hvCheckInput) []hvCheckResult {
		view := bcSourceFrom(in)
		if view == nil {
			return nil
		}
		out := make([]hvCheckResult, 0, len(view.Identity))
		for _, row := range view.Identity {
			out = append(out, row.Check)
		}
		return out
	}})
	hvRegisterCheckFix(hvCheckFix{ID: bcFixAddToPlan, Title: "Add the new VM to its source's Acronis plan", Kind: "endpoint", Endpoint: "/api/backups/fix"})
}
