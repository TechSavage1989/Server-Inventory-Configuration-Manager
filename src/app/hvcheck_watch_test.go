package main

import (
	"strings"
	"testing"
	"time"
)

func TestHVCheckWatchSchedule(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	if w, err := hvCheckNewWatch(0, 0, now); w != nil || err != nil {
		t.Fatal("0 days stops the watch")
	}
	for _, bad := range [][2]int{{31, 60}, {-1, 60}, {7, 5}, {7, 2000}} {
		if _, err := hvCheckNewWatch(bad[0], bad[1], now); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
	w, err := hvCheckNewWatch(2, 60, now)
	if err != nil || !w.Due(now) || !w.Next().Equal(now) {
		t.Fatalf("new watch %+v %v", w, err)
	}
	w.Last = now
	if w.Due(now.Add(59*time.Minute)) || !w.Due(now.Add(60*time.Minute)) {
		t.Fatal("runs every 60 minutes")
	}
	if w.Due(now.Add(49 * time.Hour)) {
		t.Fatal("a watch past its end runs")
	}
	w.Last = now.Add(47*time.Hour + 30*time.Minute)
	if !w.Next().IsZero() {
		t.Fatal("no next run after the end")
	}
	if !strings.Contains(hvCheckWatchText(w, now.Add(49*time.Hour)), "ended") {
		t.Fatal("ended text")
	}
	var none *hvCheckWatch
	if none.Due(now) || hvCheckWatchText(none, now) != "" {
		t.Fatal("no watch")
	}
	for _, def := range hvChecksFor(hvCheckStepWatch, hvCheckPost) {
		if def.ID == "live-migration" || def.ID == "validation" {
			t.Fatalf("%s runs in the watch", def.ID)
		}
	}
	if len(hvChecksFor(hvCheckStepWatch, hvCheckPost)) < 7 {
		t.Fatal("the watch runs too few checks")
	}
}

func TestHVCheckWatchFindsNewFailures(t *testing.T) {
	healthy := hvCheckTestInput()
	first := hvCheckNewRun(hvCheckStepWatch, hvCheckPost, "r", time.Now(), hvRunChecks(hvChecksFor(hvCheckStepWatch, hvCheckPost), healthy))
	if got := hvCheckNewFailures(nil, first); len(got) != 0 {
		t.Fatalf("healthy run: %v", got)
	}
	broken := hvCheckTestInput()
	broken.Nodes["HV-HOST02"].Adapters[2].IPs = nil
	broken.Nodes["HV-HOST02"].Adapters[2].APIPA = []string{"169.254.1.1"}
	second := hvCheckNewRun(hvCheckStepWatch, hvCheckPost, "r", time.Now(), hvRunChecks(hvChecksFor(hvCheckStepWatch, hvCheckPost), broken))
	got := hvCheckNewFailures(first, second)
	if len(got) == 0 || !strings.Contains(strings.Join(got, " "), "169.254.1.1") {
		t.Fatalf("new failure not found: %v", got)
	}
	if again := hvCheckNewFailures(second, second); len(again) != 0 {
		t.Fatalf("a failure already known is new again: %v", again)
	}
}
