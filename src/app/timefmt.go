package main

import (
	"regexp"
	"strings"
	"sync/atomic"
	"time"
)

// Times people read (2026-12-02, owner: "I like all time to be reflected in
// local 12 hour time by default with a settings menu option to change time
// format"). Every time the application shows, writes into a report or a
// message, or puts at the front of a log line goes through these functions:
// local time, 12-hour (11:45 PM) unless Help > Settings chose 24-hour.
// Machine values (JSON, RFC 3339, file names) keep their own formats.
// TestTimesUseTheSharedFormatter fails on a time format written anywhere else.
const (
	timeFormat12 = "12"
	timeFormat24 = "24"
)

var uiTime24 atomic.Bool

// setUITimeFormat applies the Help > Settings choice to every time written
// from now on.
func setUITimeFormat(format string) { uiTime24.Store(format == timeFormat24) }

func uiLayout(date, seconds, padded bool) string {
	clock := "3:04"
	if padded {
		clock = "03:04"
	}
	if uiTime24.Load() {
		clock = "15:04"
	}
	if seconds {
		clock += ":05"
	}
	if !uiTime24.Load() {
		clock += " PM"
	}
	if date {
		return "2006-01-02 " + clock
	}
	return clock
}

// uiClock is a local time of day: 11:45 PM, or 23:45.
func uiClock(t time.Time) string { return t.Local().Format(uiLayout(false, false, false)) }

// uiClockSec is uiClock with seconds: 11:45:03 PM.
func uiClockSec(t time.Time) string { return t.Local().Format(uiLayout(false, true, false)) }

// uiWhen is a local date and time: 2026-12-01 11:45 PM.
func uiWhen(t time.Time) string { return t.Local().Format(uiLayout(true, false, false)) }

// uiWhenSec is uiWhen with seconds: 2026-12-01 11:45:03 PM.
func uiWhenSec(t time.Time) string { return t.Local().Format(uiLayout(true, true, false)) }

// uiLogStamp starts a log line: 2026-12-01 03:45:03 PM, the hour padded so
// the lines of a log stay lined up.
func uiLogStamp(t time.Time) string { return t.Local().Format(uiLayout(true, true, true)) }

// uiZone is the short name of this computer's time zone, for reports read on
// other computers.
func uiZone(t time.Time) string { return t.Local().Format("MST") }

var uiUTCPattern = regexp.MustCompile(`\b(?:(\d{4}-\d{2}-\d{2})[ T])?(\d{1,2}):(\d{2})(?::(\d{2}))? UTC\b`)

// uiLocalizeUTC rewrites the UTC times in a message from a replication agent
// ("Next round at 23:44 UTC") into this computer's local time. A time with no
// date is taken as the one nearest to ref.
func uiLocalizeUTC(text string, ref time.Time) string {
	if !strings.Contains(text, " UTC") {
		return text
	}
	return uiUTCPattern.ReplaceAllStringFunc(text, func(m string) string {
		p := uiUTCPattern.FindStringSubmatch(m)
		layout, value := "15:04", p[2]+":"+p[3]
		if len(p[2]) == 1 {
			value = "0" + value
		}
		if p[4] != "" {
			layout, value = layout+":05", value+":"+p[4]
		}
		if p[1] != "" {
			t, err := time.Parse("2006-01-02 "+layout, p[1]+" "+value)
			if err != nil {
				return m
			}
			if p[4] != "" {
				return uiWhenSec(t)
			}
			return uiWhen(t)
		}
		clock, err := time.Parse(layout, value)
		if err != nil {
			return m
		}
		base := ref.UTC()
		t := time.Date(base.Year(), base.Month(), base.Day(), clock.Hour(), clock.Minute(), clock.Second(), 0, time.UTC)
		if d := t.Sub(base); d > 12*time.Hour {
			t = t.Add(-24 * time.Hour)
		} else if d < -12*time.Hour {
			t = t.Add(24 * time.Hour)
		}
		if p[4] != "" {
			return uiClockSec(t)
		}
		return uiClock(t)
	})
}
