package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// The updater stages the new executable beside the installed one, because
// MoveFileEx replaces a file atomically only on the same volume. When the
// executable sits on the desktop, Explorer shows that transient file and,
// after it is renamed over the executable, can keep a ghost icon for it
// until the desktop is refreshed (2026-12-05: one extra icon per update).
// These names are the only files the updater ever creates there.

// updateTempName is the transient file the helper writes beside target:
// kind is "update" for an install and "rollback" for a restore.
func updateTempName(target, kind string, pid int) string {
	base := strings.TrimSuffix(filepath.Base(target), filepath.Ext(target))
	return filepath.Join(filepath.Dir(target), fmt.Sprintf(".%s.%s-%d.tmp.exe", base, kind, pid))
}

// updateTempLeftovers lists transient files an earlier update left beside
// target (a helper that was ended part way), skipping any whose helper is
// still running. It only matches this application's exact temp names.
func updateTempLeftovers(target string, running func(int) bool) []string {
	base := strings.TrimSuffix(filepath.Base(target), filepath.Ext(target))
	pattern := regexp.MustCompile(`(?i)^\.` + regexp.QuoteMeta(base) + `\.(update|rollback)-([0-9]{1,10})\.tmp\.exe$`)
	entries, err := os.ReadDir(filepath.Dir(target))
	if err != nil {
		return nil
	}
	var out []string
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		match := pattern.FindStringSubmatch(entry.Name())
		if match == nil {
			continue
		}
		pid, err := strconv.Atoi(match[2])
		if err != nil || pid <= 0 || pid == os.Getpid() || (running != nil && running(pid)) {
			continue
		}
		out = append(out, filepath.Join(filepath.Dir(target), entry.Name()))
	}
	return out
}
