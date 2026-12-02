package main

// Recent actions per VM, job or server (2026-11-30, comparison report UX
// idea 6: "a short list of who did what and when (sync, test, cutover,
// rollback, fix-up) with its result, beside the Log button. Doubles as
// evidence for the customer"). Each action an operator starts, and the
// outcome of a cutover, is one JSON line in Logs\actions.jsonl under
// LocalAppData, cut over to actions.1.jsonl at vmActionRotateBytes. The Log
// dialog shows the newest lines of the VM it opens. Lines hold the
// machine's name, the action, who started it, its result and a short text,
// never a password, key or pairing code.

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	vmActionRotateBytes = 2 << 20
	vmActionReadLimit   = 4 << 20
	vmActionTextMax     = 300
	vmActionShown       = 30
)

// Results of an action.
const (
	vmActionDone    = "done"
	vmActionFailed  = "failed"
	vmActionStarted = "started"
)

type vmAction struct {
	At     time.Time `json:"at"`
	VM     string    `json:"vm"`
	Action string    `json:"action"`
	By     string    `json:"by"`
	Result string    `json:"result"`
	Text   string    `json:"text,omitempty"`
	Where  string    `json:"where,omitempty"` // plan or job name
}

func (l *vmLogFiles) actionsPath() string { return filepath.Join(l.root, "actions.jsonl") }

// Act records one action. A failure to write is ignored: the action itself
// already happened.
func (l *vmLogFiles) Act(e vmAction) {
	if l == nil || strings.TrimSpace(e.VM) == "" || e.Action == "" {
		return
	}
	if e.At.IsZero() {
		e.At = time.Now()
	}
	e.At = e.At.UTC()
	e.Text = vmActionClip(supportRedactString(e.Text))
	raw, err := json.Marshal(e)
	if err != nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	path := l.actionsPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return
	}
	if info, err := os.Stat(path); err == nil && info.Size() >= vmActionRotateBytes {
		old := filepath.Join(l.root, "actions.1.jsonl")
		os.Remove(old)
		os.Rename(path, old)
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	f.Write(append(raw, '\n'))
}

func vmActionClip(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if r := []rune(text); len(r) > vmActionTextMax {
		text = string(r[:vmActionTextMax-1]) + "…"
	}
	return text
}

// Actions returns the newest actions of one machine (by name, without case),
// newest first, at most limit.
func (l *vmLogFiles) Actions(vm string, limit int) []vmAction {
	out := []vmAction{}
	if l == nil || strings.TrimSpace(vm) == "" {
		return out
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	var all []vmAction
	for _, path := range []string{filepath.Join(l.root, "actions.1.jsonl"), l.actionsPath()} {
		all = append(all, vmReadActions(path, vm)...)
	}
	for i := len(all) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, all[i])
	}
	return out
}

// AllActions returns every machine's actions still on disk, oldest first,
// at most limit (the newest kept).
func (l *vmLogFiles) AllActions(limit int) []vmAction {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	var all []vmAction
	for _, path := range []string{filepath.Join(l.root, "actions.1.jsonl"), l.actionsPath()} {
		all = append(all, vmReadActions(path, "")...)
	}
	if limit > 0 && len(all) > limit {
		all = all[len(all)-limit:]
	}
	return all
}

// vmReadActions reads the actions of one machine, or of every machine
// when vm is "".
func vmReadActions(path, vm string) []vmAction {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	if info, err := f.Stat(); err == nil && info.Size() > vmActionReadLimit {
		f.Seek(info.Size()-vmActionReadLimit, io.SeekStart)
	}
	var out []vmAction
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	needle := []byte(strings.ToLower(vm))
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(needle) > 0 && !bytes.Contains(bytes.ToLower(line), needle) {
			continue
		}
		var e vmAction
		if json.Unmarshal(line, &e) == nil && e.VM != "" && (vm == "" || strings.EqualFold(e.VM, vm)) {
			out = append(out, e)
		}
	}
	return out
}

// vmPlanActionNames says what an operator's plan action was called, or ""
// for an action that is not kept (reading, finding the test VM).
func vmPlanActionName(action, at string) string {
	switch action {
	case "sync":
		return "Sync now"
	case "cutover":
		if at == "" || at == "now" {
			return "Cut over now"
		}
		return "Schedule cutover"
	case "cancelCutover":
		return "Cancel scheduled cutover"
	case "pauseVMs":
		return "Pause"
	case "resumeVMs":
		return "Resume"
	case "resumeCutover":
		return "Resume and cut over now"
	case "test":
		return "Start test cutover"
	case "endTest":
		return "End test"
	case "markTested":
		return "Mark as tested"
	case "checkGate":
		return "Check the old server"
	case "testChecks":
		return "Check SQL Server on the test VM"
	case "cutoverNoChecks":
		return "Cut over without the checks"
	case "method":
		return "Change copy method"
	case "checkSource":
		return "Check the old server after the rollback"
	case "resetCBT":
		return "Reset change tracking and copy every block"
	case "setNode":
		return "Choose where it starts"
	case "startOn":
		return "Start on another node and cut over"
	case "setSize":
		return "Change size on Hyper-V"
	case "overrides":
		return "Change this VM's own settings"
	case "startSmaller":
		return "Start with less memory and cut over"
	case "rebalance":
		return "Make room by moving other VMs and cut over"
	case "dynamicMemory":
		return "Make room by switching other VMs to Dynamic Memory and cut over"
	case "oldvm":
		return "Disconnect and rename the old VM"
	case "startTestVM":
		return "Start the test VM"
	case "deleteNewVM":
		return "Delete the new VM"
	case "migrateAgain":
		return "Migrate again"
	case "cleanupCutover":
		return "Clean up and cut over again"
	case "diagnose":
		return "Diagnose start problem"
	case "diagBootTest":
		return "Run a boot test"
	case "diagEndBootTest":
		return "Remove the boot test VM"
	case "diagTurnOff":
		return "Turn off a VM whose Windows did not start"
	case "diagNewIdentity":
		return "Give the new VM its own hardware ID"
	case "adoptLeftover":
		return "Use this VM and finish the cutover"
	case "ha":
		return "Make highly available"
	case "remove":
		return "Take out of the plan"
	}
	return ""
}
