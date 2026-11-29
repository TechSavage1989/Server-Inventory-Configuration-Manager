package main

import "testing"

func TestHVBuildUnconfirmedRestartIsNotDone(t *testing.T) {
	// A run with an error after its changes (an unconfirmed restart) is
	// failed and not done.
	result := &hvBuildStepResult{Mode: "apply", Runs: []hvBuildRun{{Computer: "HV2", OK: true, Error: "HV2 did not restart", Output: &hvBuildOutput{Changes: hvStrings{"Restart HV2"}, Applied: hvStrings{"Restart HV2"}, Hash: hvBuildChangeHash([]string{"Restart HV2"})}}}}
	hvBuildSummarize(result)
	if result.Done || !result.Failed {
		t.Fatalf("an unconfirmed restart must not be done: %+v", result)
	}
}
