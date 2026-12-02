package main

import (
	"context"
	"fmt"
)

// A round's stage reports (vmMoveRequest.Stage) reach a migration plan's
// live row through the round's context, so the plan target needs no new
// parameter: the runner puts its stage function on the context and the
// target reads it back.
type vmStageKey struct{}

func vmWithStage(ctx context.Context, stage func(stage, detail string)) context.Context {
	return context.WithValue(ctx, vmStageKey{}, stage)
}

// vmStageFrom returns the stage function on ctx, or nil.
func vmStageFrom(ctx context.Context) func(stage, detail string) {
	stage, _ := ctx.Value(vmStageKey{}).(func(stage, detail string))
	return stage
}

// vmChainStage calls every non-nil stage function.
func vmChainStage(stages ...func(stage, detail string)) func(stage, detail string) {
	return func(stage, detail string) {
		for _, s := range stages {
			if s != nil {
				s(stage, detail)
			}
		}
	}
}

// vmStagePercentText is the detail a stage carries for vSphere's own
// percentage of its task; vmStagePercentOf reads it back (-1 otherwise).
func vmStagePercentText(percent int) string {
	return fmt.Sprintf("vSphere reports %d%%", percent)
}

func vmStagePercentOf(detail string) int {
	var percent int
	if n, err := fmt.Sscanf(detail, "vSphere reports %d%%", &percent); n != 1 || err != nil || percent < 0 || percent > 100 {
		return -1
	}
	return percent
}

type vmPlanKey struct{}

// vmWithPlan marks a round as a migration plan's, so its transfers carry
// the plan ID (vmTransfer.Plan).
func vmWithPlan(ctx context.Context, planID string) context.Context {
	return context.WithValue(ctx, vmPlanKey{}, planID)
}

// vmPlanFrom is the plan ID vmWithPlan set, or "".
func vmPlanFrom(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, _ := ctx.Value(vmPlanKey{}).(string)
	return id
}
