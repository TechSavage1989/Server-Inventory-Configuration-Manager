package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Recovery point settings for the copies this computer writes or receives,
// in Settings\recovery-points.json (a separate file, so rollback versions
// never rewrite settings.json). A migration plan can keep its own number
// (mbSettings.Points); everything else uses these.

func vmPointsSettingsPath(settingsDir string) string {
	return filepath.Join(settingsDir, "recovery-points.json")
}

// loadVMPointPolicy reads the settings; a missing or damaged file gives the
// defaults.
func loadVMPointPolicy(settingsDir string) vmPointPolicy {
	policy := vmDefaultPointPolicy()
	if settingsDir == "" {
		return policy
	}
	raw, err := os.ReadFile(vmPointsSettingsPath(settingsDir))
	if err != nil {
		return policy
	}
	saved := vmDefaultPointPolicy()
	if json.Unmarshal(raw, &saved) != nil || saved.Validate() != nil {
		return policy
	}
	return saved
}

func saveVMPointPolicy(settingsDir string, policy vmPointPolicy) error {
	if err := policy.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(settingsDir, 0o755); err != nil {
		return err
	}
	raw, _ := json.MarshalIndent(policy, "", "  ")
	return replWriteFileAtomic(vmPointsSettingsPath(settingsDir), raw)
}

// vmPointPolicyFor is a plan's policy: its own when set, else this
// computer's.
func vmPointPolicyFor(own *vmPointPolicy, computer vmPointPolicy) vmPointPolicy {
	if own != nil {
		return *own
	}
	return computer
}
