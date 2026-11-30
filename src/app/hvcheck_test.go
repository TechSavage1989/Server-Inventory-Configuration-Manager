package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestHVCheckRunnerStampsResultsAndSurvivesABrokenCheck(t *testing.T) {
	good := hvCheckDef{ID: "t-good", Number: 901, Title: "Good", Gates: []hvCheckGate{{Step: "network", Phase: hvCheckPost}}, Run: func(in *hvCheckInput) []hvCheckResult {
		return []hvCheckResult{{Target: "N1", Status: hvCheckPass, Expected: "x", Actual: "x"}, {Target: "N2", Status: "odd"}}
	}}
	broken := hvCheckDef{ID: "t-broken", Number: 902, Title: "Broken", Run: func(in *hvCheckInput) []hvCheckResult { panic("boom") }}
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	results := hvRunChecks([]hvCheckDef{good, broken}, &hvCheckInput{Now: now})
	if len(results) != 3 {
		t.Fatalf("results = %+v", results)
	}
	if results[0].ID != "t-good" || results[0].Number != 901 || results[0].Title != "Good" || !results[0].At.Equal(now) || results[0].Evidence == nil {
		t.Fatalf("not stamped: %+v", results[0])
	}
	if results[1].Status != hvCheckFail {
		t.Fatalf("unknown status kept: %+v", results[1])
	}
	if results[2].Status != hvCheckFail || !strings.Contains(strings.Join(results[2].Evidence, " "), "boom") {
		t.Fatalf("panic not a fail: %+v", results[2])
	}
	if hvCheckWorst(results) != hvCheckFail || hvCheckWorst(nil) != hvCheckSkip {
		t.Fatal("worst")
	}
}

func TestHVCheckRegistryGatesAndSources(t *testing.T) {
	hvRegisterCheck(hvCheckDef{ID: "t-gate", Number: 950, Gates: []hvCheckGate{{Step: "t-step", Phase: hvCheckPre}}, Needs: []string{"t-src", "t-missing"}, Run: func(in *hvCheckInput) []hvCheckResult {
		return []hvCheckResult{{Target: "x", Status: hvCheckPass, Actual: in.Sources["t-src"].(string)}}
	}})
	defer func() {
		hvCheckRegistry.Lock()
		kept := hvCheckRegistry.checks[:0]
		for _, def := range hvCheckRegistry.checks {
			if def.ID != "t-gate" {
				kept = append(kept, def)
			}
		}
		hvCheckRegistry.checks = kept
		hvCheckRegistry.Unlock()
		hvRegisterCheckSource("t-src", nil)
	}()
	if len(hvChecksFor("t-step", hvCheckPre)) != 1 || len(hvChecksFor("t-step", hvCheckPost)) != 0 {
		t.Fatal("gate lookup")
	}
	hvRegisterCheckSource("t-src", func(ctx context.Context, plan hvBuildPlan) (any, error) { return "read", nil })
	defs := hvChecksFor("t-step", hvCheckPre)
	values, errs := hvCheckSourcesFor(context.Background(), hvBuildPlan{}, defs)
	if values["t-src"] != "read" || errs["t-missing"] == "" {
		t.Fatalf("values %v errs %v", values, errs)
	}
	// A source that is not set up turns the check into a Skip, never a Pass.
	results := hvRunChecks(defs, &hvCheckInput{Sources: values, Errors: errs})
	if len(results) != 1 || results[0].Status != hvCheckSkip {
		t.Fatalf("results = %+v", results)
	}
	hvRegisterCheckSource("t-src", func(ctx context.Context, plan hvBuildPlan) (any, error) { return nil, errors.New("refused") })
	_, errs = hvCheckSourcesFor(context.Background(), hvBuildPlan{}, defs)
	if errs["t-src"] != "refused" {
		t.Fatalf("errs = %v", errs)
	}
}
