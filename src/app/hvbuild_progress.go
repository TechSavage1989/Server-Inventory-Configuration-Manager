package main

// Progress while a Build Hyper-V hosts step applies (2026-11-29, field
// build: Install roles showed only "Working" for many minutes). The step
// script writes one "SIMM-STEP {json}" line before and after each change
// (hvBuildEpilogue); runHVBuild hands them here. The list starts from the
// approved preview's changes, so every change shows as pending, running,
// done or failed with its elapsed time, the node's output and whether it
// needs a restart. It describes; it never changes what is approved.

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

const hvBuildLivePrefix = "SIMM-STEP "

type hvBuildLiveItem struct {
	Text    string    `json:"text"`
	State   string    `json:"state"` // pending, running, done, failed, skipped
	Started time.Time `json:"started,omitempty"`
	Ended   time.Time `json:"ended,omitempty"`
	Output  string    `json:"output,omitempty"`
	Error   string    `json:"error,omitempty"`
	Restart bool      `json:"restart,omitempty"`
}

type hvBuildLiveRun struct {
	Computer string            `json:"computer"`
	Label    string            `json:"label,omitempty"`
	State    string            `json:"state"` // pending, running, done, failed, skipped
	Items    []hvBuildLiveItem `json:"items"`
	// Phase is what runs after the changes: "restart" or "verify".
	Phase string `json:"phase,omitempty"`
	Note  string `json:"note,omitempty"`
}

type hvBuildLive struct {
	Step    string           `json:"step"`
	Title   string           `json:"title"`
	Started time.Time        `json:"started"`
	Ended   time.Time        `json:"ended,omitempty"`
	Runs    []hvBuildLiveRun `json:"runs"`
	Log     []string         `json:"log,omitempty"`
}

const hvBuildLiveLogMax = 400

// newHVBuildLive starts the list from the preview's change list per
// computer, in the order the step runs them.
func newHVBuildLive(step hvBuildStepInfo, computers []string, changes map[string][]string, labels map[string]string, now time.Time) *hvBuildLive {
	live := &hvBuildLive{Step: step.ID, Title: step.Title, Started: now, Runs: []hvBuildLiveRun{}}
	for _, computer := range computers {
		run := hvBuildLiveRun{Computer: computer, Label: labels[computer], State: "pending", Items: []hvBuildLiveItem{}}
		for _, text := range changes[computer] {
			run.Items = append(run.Items, hvBuildLiveItem{Text: text, State: "pending"})
		}
		live.Runs = append(live.Runs, run)
	}
	return live
}

func (l *hvBuildLive) run(computer string) *hvBuildLiveRun {
	for index := range l.Runs {
		if strings.EqualFold(l.Runs[index].Computer, computer) {
			return &l.Runs[index]
		}
	}
	l.Runs = append(l.Runs, hvBuildLiveRun{Computer: computer, State: "pending", Items: []hvBuildLiveItem{}})
	return &l.Runs[len(l.Runs)-1]
}

// Begin marks a computer as running.
func (l *hvBuildLive) Begin(computer string) {
	if l == nil {
		return
	}
	r := l.run(computer)
	r.State = "running"
}

// Finish marks a computer done, failed or skipped; a change still running
// fails with it and the rest stay pending.
func (l *hvBuildLive) Finish(computer, state, note string, now time.Time) {
	if l == nil {
		return
	}
	r := l.run(computer)
	r.State, r.Phase = state, ""
	if note != "" {
		r.Note = note
	}
	for index := range r.Items {
		// After a failure the changes that never started are not run.
		if state == "failed" && r.Items[index].State == "pending" {
			r.Items[index].State = "skipped"
			continue
		}
		if r.Items[index].State == "running" {
			r.Items[index].State, r.Items[index].Ended = "failed", now
			if r.Items[index].Error == "" {
				r.Items[index].Error = note
			}
		}
	}
}

// Phase says what runs after the changes (a restart, a reconnection check).
func (l *hvBuildLive) Phase(computer, phase, note string) {
	if l == nil {
		return
	}
	r := l.run(computer)
	r.Phase, r.Note = phase, note
}

// Line takes one line of the engine's output for computer. A progress line
// updates the list and returns a readable log line; any other line is kept
// in the step's log as it is.
func (l *hvBuildLive) Line(computer, line string, now time.Time) (string, bool) {
	if l == nil {
		return line, false
	}
	text := strings.TrimSpace(line)
	if !strings.HasPrefix(text, hvBuildLivePrefix) {
		l.keep(line)
		return line, false
	}
	var event struct {
		I       int    `json:"i"`
		State   string `json:"state"`
		Output  string `json:"output"`
		Error   string `json:"error"`
		Restart bool   `json:"restart"`
	}
	if json.Unmarshal([]byte(strings.TrimPrefix(text, hvBuildLivePrefix)), &event) != nil || event.I < 0 || event.I > 10000 {
		return "", true
	}
	r := l.run(computer)
	r.State = "running"
	for len(r.Items) <= event.I {
		r.Items = append(r.Items, hvBuildLiveItem{Text: "Change " + strconv.Itoa(len(r.Items)+1), State: "pending"})
	}
	item := &r.Items[event.I]
	who := vmNonEmpty(r.Label, computer)
	readable := ""
	switch event.State {
	case "running":
		item.State, item.Started = "running", now
		readable = who + ": " + item.Text + "..."
	case "done":
		item.State, item.Ended, item.Output, item.Restart = "done", now, hvBuildClip(event.Output, 1500), event.Restart
		readable = who + ": done: " + item.Text
		if event.Restart {
			readable += " (needs a restart)"
		}
	case "failed":
		item.State, item.Ended, item.Error = "failed", now, hvBuildClip(event.Error, 600)
		readable = who + ": failed: " + item.Text + ": " + item.Error
	default:
		return "", true
	}
	l.keep(readable)
	if event.State == "done" && item.Output != "" {
		for _, outLine := range strings.Split(item.Output, "\n") {
			if outLine = strings.TrimRight(outLine, "\r "); strings.TrimSpace(outLine) != "" {
				l.keep("    " + outLine)
				readable += "\n    " + outLine
			}
		}
	}
	return readable, true
}

func (l *hvBuildLive) keep(line string) {
	l.Log = append(l.Log, line)
	if len(l.Log) > hvBuildLiveLogMax {
		l.Log = append([]string{}, l.Log[len(l.Log)-hvBuildLiveLogMax:]...)
	}
}

func hvBuildClip(text string, limit int) string {
	text = strings.TrimSpace(text)
	if len(text) > limit {
		return text[:limit] + " ..."
	}
	return text
}
