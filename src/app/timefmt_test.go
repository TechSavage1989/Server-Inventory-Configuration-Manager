package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestTimesShowInTwelveHourByDefaultAndTwentyFourOnRequest(t *testing.T) {
	defer setUITimeFormat(timeFormat12)
	at := time.Date(2026, 12, 1, 23, 45, 3, 0, time.Local)
	setUITimeFormat(timeFormat12)
	if got := uiWhen(at); got != "2026-12-01 11:45 PM" {
		t.Fatalf("uiWhen = %q", got)
	}
	if got := uiClock(at.Add(-23 * time.Hour)); got != "12:45 AM" {
		t.Fatalf("uiClock just after midnight = %q", got)
	}
	if got := uiLogStamp(at.Add(-14 * time.Hour)); got != "2026-12-01 09:45:03 AM" {
		t.Fatalf("uiLogStamp = %q", got)
	}
	if got := vmLogStamp("hello", at); got != "2026-12-01 11:45:03 PM hello" || vmLogStamp(got, at) != got {
		t.Fatalf("a log line is stamped once: %q", got)
	}
	setUITimeFormat(timeFormat24)
	if got := uiWhenSec(at); got != "2026-12-01 23:45:03" {
		t.Fatalf("24-hour uiWhenSec = %q", got)
	}
	if got := uiClock(at); got != "23:45" {
		t.Fatalf("24-hour uiClock = %q", got)
	}
}

func TestAgentUTCTimesAreShownInLocalTime(t *testing.T) {
	defer setUITimeFormat(timeFormat12)
	setUITimeFormat(timeFormat12)
	ref := time.Date(2026, 12, 2, 4, 50, 0, 0, time.UTC)
	point := time.Date(2026, 12, 2, 4, 45, 10, 0, time.UTC)
	next := time.Date(2026, 12, 2, 4, 55, 0, 0, time.UTC)
	in := "Up to date as of 04:45:10 UTC. Next round at 04:55 UTC. Recovery point 2026-12-02 04:45:10 UTC."
	want := "Up to date as of " + uiClockSec(point) + ". Next round at " + uiClock(next) + ". Recovery point " + uiWhenSec(point) + "."
	if got := uiLocalizeUTC(in, ref); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	// A time just before midnight UTC read just after it is yesterday's.
	late := time.Date(2026, 12, 1, 23, 58, 0, 0, time.UTC)
	if got := uiLocalizeUTC("at 23:58 UTC", ref.Add(-4*time.Hour-45*time.Minute)); got != "at "+uiClock(late) {
		t.Fatalf("got %q", got)
	}
	if got := uiLocalizeUTC("no time here", ref); got != "no time here" {
		t.Fatalf("got %q", got)
	}
}

func TestUISettingsKeepTheTimeFormat(t *testing.T) {
	dir := t.TempDir()
	if loadUISettings(dir).TimeFormat != timeFormat12 {
		t.Fatal("12-hour is the default")
	}
	s := defaultUISettings()
	s.TimeFormat = "24"
	if err := saveUISettings(dir, s); err != nil {
		t.Fatal(err)
	}
	if loadUISettings(dir).TimeFormat != timeFormat24 {
		t.Fatal("the 24-hour choice is kept")
	}
	bad := uiSettings{ConfirmStyle: confirmTick, TimeFormat: "25"}
	if validateUISettings(&bad) == nil {
		t.Fatal("an unknown time format is refused")
	}
	old := uiSettings{Schema: 1, ConfirmStyle: confirmPrompt}
	if err := validateUISettings(&old); err != nil || old.TimeFormat != timeFormat12 {
		t.Fatalf("a file written before the setting existed reads as 12-hour: %v %q", err, old.TimeFormat)
	}
}

// TestTimesUseTheSharedFormatter fails on a time-of-day layout written outside
// timefmt.go (rule 144), so 24-hour or UTC times do not creep back into what
// people read. Machine formats (file names, RFC 3339, parsing) are allowed.
func TestTimesUseTheSharedFormatter(t *testing.T) {
	layout := regexp.MustCompile(`"[^"\n]*(15:04|3:04|03:04)[^"\n]*"`)
	allowed := []*regexp.Regexp{
		regexp.MustCompile(`T15:04`),               // RFC 3339 and datetime-local values
		regexp.MustCompile(`Parse(InLocation)?\(`), // reading times others wrote
		regexp.MustCompile(`layouts? :?= `),        // lists of layouts to read
		regexp.MustCompile(`range \[\]string\{`),
	}
	// Agents write UTC because they run on other computers; the console shows
	// them through uiLocalizeUTC.
	agentFiles := map[string]bool{"repl_job.go": true}
	files, _ := filepath.Glob("*.go")
	var bad []string
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || f == "timefmt.go" || agentFiles[f] {
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
	line:
		for i, l := range strings.Split(string(data), "\n") {
			trim := strings.TrimSpace(l)
			if strings.HasPrefix(trim, "//") || !layout.MatchString(l) {
				continue
			}
			for _, a := range allowed {
				if a.MatchString(l) {
					continue line
				}
			}
			bad = append(bad, f+":"+strconv.Itoa(i+1)+": "+trim)
		}
	}
	if len(bad) > 0 {
		t.Fatalf("show times through uiWhen, uiClock or uiLogStamp (timefmt.go):\n%s", strings.Join(bad, "\n"))
	}
	page, err := os.ReadFile("index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, banned := range []string{"toLocaleString(", "toLocaleTimeString(", "toLocaleDateString(", "getHours()", ".toTimeString("} {
		text := string(page)
		for i := strings.Index(text, banned); i >= 0; {
			lineStart := strings.LastIndex(text[:i], "\n") + 1
			lineEnd := strings.Index(text[i:], "\n")
			l := text[lineStart : i+lineEnd]
			if !strings.Contains(l, "function fmtClock(") && !strings.Contains(l, "tsDayFirst=") {
				t.Errorf("index.html: %s outside the shared formatter (fmtWhen, fmtClock): %.160s", banned, strings.TrimSpace(l))
			}
			next := strings.Index(text[i+1:], banned)
			if next < 0 {
				break
			}
			i += 1 + next
		}
	}
}
