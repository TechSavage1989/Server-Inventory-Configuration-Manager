//go:build windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

// LiveMigrate moves one running clustered VM role to another node with a
// live migration. It refuses a VM that is not clustered, not running or no
// longer on the node the plan read, and never stops, quick-migrates or
// removes anything.
func (t *mbHostTarget) LiveMigrate(ctx context.Context, plan *mbPlan, move mbRebalanceMove) error {
	cluster := ""
	if mbRemote(plan) {
		cluster = mbHANode(plan)
	}
	lines, runErr, err := t.runPlanHostScriptOn(ctx, plan, mbHANode(plan), func(report string) string {
		return mbLiveMigrateScript(move, cluster, report)
	})
	if err != nil {
		return err
	}
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, mbLMPrefix) {
			continue
		}
		var reply struct {
			Owner string `json:"owner"`
			Error string `json:"error"`
		}
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, mbLMPrefix)), &reply); err != nil {
			return errors.New("the host's answer could not be read")
		}
		if reply.Error != "" {
			return errors.New(reply.Error)
		}
		if !mbSameNode(reply.Owner, move.To) {
			return errors.New("the VM is on " + reply.Owner + " after the move, not " + move.To)
		}
		return nil
	}
	if runErr != nil {
		return runErr
	}
	return errors.New("the host gave no answer")
}

// SwitchDynamic shuts one VM down from inside Windows, turns on Dynamic
// Memory and starts it again, on the node it runs on.
func (t *mbHostTarget) SwitchDynamic(ctx context.Context, plan *mbPlan, change mbDynChange) error {
	lines, runErr, err := t.runPlanHostScriptOn(ctx, plan, change.Node, func(report string) string {
		return mbDynamicScript(change, report)
	})
	if err != nil {
		return err
	}
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, mbDMPrefix) {
			continue
		}
		var reply struct {
			Error      string `json:"error"`
			Note       string `json:"note"`
			AssignedMB int64  `json:"assignedMB"`
			Started    bool   `json:"started"`
		}
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, mbDMPrefix)), &reply); err != nil {
			return errors.New("the host's answer could not be read")
		}
		if reply.Error != "" {
			return errors.New(reply.Error)
		}
		return nil
	}
	if runErr != nil {
		return runErr
	}
	return errors.New("the host gave no answer")
}
