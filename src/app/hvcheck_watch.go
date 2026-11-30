package main

// The watch after a build or migration (rule 99): the checks gated at
// "watch" (network, management, iSCSI paths, SAN disks, MPIO, Shielded VM
// certificates, cluster health, and the connectors' and backups' checks that
// ask for it) run again on a schedule for a number of days, while the plan
// is open in the application. Each run only reads. Untagged so the schedule
// and the comparison with the previous run are tested everywhere.

import (
	"fmt"
	"strings"
	"time"
)

// hvCheckWatch is the schedule, kept in the plan's verification record.
type hvCheckWatch struct {
	Started time.Time `json:"started"`
	Until   time.Time `json:"until"`
	// Minutes between runs (15 to 1440).
	Minutes int       `json:"minutes"`
	Last    time.Time `json:"last,omitempty"`
	// New lists what the last run found failing that the run before it did
	// not: what the watch is for.
	New []string `json:"new,omitempty"`
}

const (
	hvCheckWatchMinMinutes = 15
	hvCheckWatchMaxMinutes = 1440
	hvCheckWatchMaxDays    = 30
)

// hvCheckNewWatch checks the operator's choice; days 0 stops the watch.
func hvCheckNewWatch(days, minutes int, now time.Time) (*hvCheckWatch, error) {
	if days == 0 {
		return nil, nil
	}
	if days < 1 || days > hvCheckWatchMaxDays {
		return nil, fmt.Errorf("watch for 1 to %d days", hvCheckWatchMaxDays)
	}
	if minutes < hvCheckWatchMinMinutes || minutes > hvCheckWatchMaxMinutes {
		return nil, fmt.Errorf("check every %d to %d minutes", hvCheckWatchMinMinutes, hvCheckWatchMaxMinutes)
	}
	return &hvCheckWatch{Started: now, Until: now.Add(time.Duration(days) * 24 * time.Hour), Minutes: minutes}, nil
}

// Due says whether a run is due now; a watch past its end is over.
func (w *hvCheckWatch) Due(now time.Time) bool {
	if w == nil || !now.Before(w.Until) {
		return false
	}
	return w.Last.IsZero() || !now.Before(w.Last.Add(time.Duration(w.Minutes)*time.Minute))
}

// Next is when the next run is due (zero once the watch is over).
func (w *hvCheckWatch) Next() time.Time {
	if w == nil {
		return time.Time{}
	}
	next := w.Started
	if !w.Last.IsZero() {
		next = w.Last.Add(time.Duration(w.Minutes) * time.Minute)
	}
	if !next.Before(w.Until) {
		return time.Time{}
	}
	return next
}

// hvCheckNewFailures lists the failures of run that previous did not have,
// matched by check, computer and item.
func hvCheckNewFailures(previous, run *hvCheckRunView) []string {
	if run == nil {
		return nil
	}
	had := map[string]bool{}
	if previous != nil {
		for _, r := range previous.Results {
			if r.Status == hvCheckFail {
				had[r.ID+"\x00"+r.Target+"\x00"+r.Item] = true
			}
		}
	}
	out := []string{}
	for _, r := range run.Results {
		if r.Status == hvCheckFail && !had[r.ID+"\x00"+r.Target+"\x00"+r.Item] {
			out = append(out, hvCheckLine(r))
		}
	}
	if run.Error != "" && (previous == nil || previous.Error == "") {
		out = append(out, "The checks could not run: "+run.Error)
	}
	return out
}

// hvCheckWatchText is the watch in one sentence for the page.
func hvCheckWatchText(w *hvCheckWatch, now time.Time) string {
	if w == nil {
		return ""
	}
	if !now.Before(w.Until) {
		return "The watch ended " + w.Until.Local().Format("2006-01-02 15:04") + "."
	}
	parts := []string{fmt.Sprintf("Checking every %d minutes until %s", w.Minutes, w.Until.Local().Format("2006-01-02 15:04"))}
	if next := w.Next(); !next.IsZero() {
		parts = append(parts, "next "+next.Local().Format("15:04"))
	}
	text := strings.Join(parts, ", ") + ", while this plan is open in the application."
	if len(w.New) > 0 {
		text += " New since the run before: " + strings.Join(w.New, " ")
	}
	return text
}
