package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Logs on disk (2026-11-28, owner: "logs specific to each vm migration
// should be available and accessible, not just logs in the one screen under
// the discovery area"). Every line of the VMware log is kept in
// Logs\VMware.log and every line about one VM (its copy rounds, cutover,
// test, fix-up) also in Logs\VMs\<name>.log under LocalAppData, so they
// survive restarts. Each file is cut over to <name>.1.log at
// vmLogRotateBytes, keeping one older file.
const (
	vmLogRotateBytes = 5 << 20
	vmLogReadLimit   = 2 << 20
)

type vmLogFiles struct {
	mu   sync.Mutex
	root string
}

func newVMLogFiles(root string) *vmLogFiles { return &vmLogFiles{root: root} }

var vmLogUnsafe = regexp.MustCompile(`[^A-Za-z0-9 ._()-]+`)

// vmLogFileName turns a VM name into a file name: anything unusual becomes
// an underscore, so a name never reaches outside the folder.
func vmLogFileName(name string) string {
	name = strings.TrimSpace(vmLogUnsafe.ReplaceAllString(name, "_"))
	name = strings.Trim(name, ". ")
	if len([]rune(name)) > 100 {
		name = string([]rune(name)[:100])
	}
	if name == "" || strings.Trim(name, "_") == "" {
		name = "VM"
	}
	return name
}

// Folder is where the per-VM logs are.
func (l *vmLogFiles) Folder() string { return filepath.Join(l.root, "VMs") }

// Path is one VM's log file.
func (l *vmLogFiles) Path(vm string) string {
	return filepath.Join(l.Folder(), vmLogFileName(vm)+".log")
}

// SharedPath is the whole VMware log.
func (l *vmLogFiles) SharedPath() string { return filepath.Join(l.root, "VMware.log") }

// vmLogStamp puts the time in front of a line that has none.
func vmLogStamp(line string, now time.Time) string {
	line = strings.TrimRight(line, "\r\n")
	if len(line) >= 19 && line[4] == '-' && line[7] == '-' && line[10] == ' ' && line[13] == ':' {
		return line
	}
	return now.Format("2006-01-02 15:04:05") + " " + line
}

func (l *vmLogFiles) append(path, line string) {
	if l == nil || l.root == "" || strings.TrimSpace(line) == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return
	}
	if info, err := os.Stat(path); err == nil && info.Size() >= vmLogRotateBytes {
		older := strings.TrimSuffix(path, ".log") + ".1.log"
		_ = os.Remove(older)
		_ = os.Rename(path, older)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	_, _ = file.WriteString(vmLogStamp(line, time.Now()) + "\r\n")
	_ = file.Close()
}

// Write adds a line to one VM's log.
func (l *vmLogFiles) Write(vm, line string) {
	if l == nil || strings.TrimSpace(vm) == "" {
		return
	}
	l.append(l.Path(vm), line)
}

// Shared adds a line to the whole VMware log.
func (l *vmLogFiles) Shared(line string) {
	if l == nil {
		return
	}
	l.append(l.SharedPath(), line)
}

// Read returns the end of a log (the older file first when the current one
// is short), at most vmLogReadLimit bytes.
func (l *vmLogFiles) Read(path string) (string, error) {
	if l == nil {
		return "", errors.New("logs are not kept yet")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	tail := func(file string, limit int64) []byte {
		handle, err := os.Open(file)
		if err != nil {
			return nil
		}
		defer handle.Close()
		info, err := handle.Stat()
		if err != nil {
			return nil
		}
		start := info.Size() - limit
		if start < 0 {
			start = 0
		}
		if _, err := handle.Seek(start, io.SeekStart); err != nil {
			return nil
		}
		data, _ := io.ReadAll(io.LimitReader(handle, limit))
		if start > 0 {
			if at := strings.IndexByte(string(data), '\n'); at >= 0 {
				data = data[at+1:]
			}
		}
		return data
	}
	current := tail(path, vmLogReadLimit)
	var data []byte
	if left := int64(vmLogReadLimit - len(current)); left > 64<<10 {
		data = append(data, tail(strings.TrimSuffix(path, ".log")+".1.log", left)...)
	}
	data = append(data, current...)
	return strings.ReplaceAll(string(data), "\r\n", "\n"), nil
}

// vmLogHistory is shown when a VM has no log file of its own yet: its copy
// rounds, cutover or fix-up ran before this version kept a log for each VM
// (or nothing has run). It lists what this computer still knows about the
// VM, so the Log dialog never sits empty (2026-11-28: MATCHC-DC02 was cut
// over by 3.3.2, and 3.3.3's Log button showed only "Loading").
func vmLogHistory(name string, plans []mbPlanView, fix *guestFixStatus, shared string) string {
	at := func(t time.Time) string { return t.Local().Format("2006-01-02 15:04:05") }
	lines := []string{}
	for _, plan := range plans {
		for _, vm := range plan.VMs {
			if !strings.EqualFold(vm.Name, name) {
				continue
			}
			lines = append(lines, "Migration plan "+plan.Name+": state "+vm.State+fmt.Sprintf(", %d copy round(s).", vm.Rounds))
			if !vm.LastSync.IsZero() {
				lines = append(lines, at(vm.LastSync)+" Last whole copy.")
			}
			if !vm.TestedAt.IsZero() {
				lines = append(lines, at(vm.TestedAt)+" Tested.")
			}
			if !vm.CutOver.IsZero() {
				text := at(vm.CutOver) + " Cut over."
				if vm.HyperVID != "" {
					text += " New Hyper-V VM ID " + vm.HyperVID + "."
				}
				lines = append(lines, text)
			}
			for _, note := range vm.Notes {
				lines = append(lines, "Note: "+note)
			}
			if vm.Error != "" {
				lines = append(lines, "Last error: "+vm.Error)
			}
		}
	}
	if fix != nil {
		text := "Fix-up: " + fix.State + ". " + fix.Message
		if !fix.Started.IsZero() {
			text = at(fix.Started) + " " + text
		}
		lines = append(lines, text)
		for _, step := range fix.Steps {
			lines = append(lines, "  "+step.Step+" ("+step.Status+"): "+step.Message)
		}
	}
	matched := []string{}
	if shared != "" {
		lower := strings.ToLower(name)
		for _, line := range strings.Split(shared, "\n") {
			if strings.Contains(strings.ToLower(line), lower) {
				matched = append(matched, line)
			}
		}
	}
	head := "No log file has been kept for " + name + " yet. Each VM gets its own log from version 3.3.3: anything that ran for it before that (or before this computer updated) was not written to one."
	if len(lines) == 0 && len(matched) == 0 {
		return head + "\nNothing else about " + name + " is recorded on this computer. Lines appear here as soon as it is copied, cut over, tested or fixed up."
	}
	text := head
	if len(lines) > 0 {
		text += "\n\nWhat this computer still records about " + name + ":\n" + strings.Join(lines, "\n")
	}
	if len(matched) > 0 {
		text += "\n\nLines about " + name + " in the whole VMware log:\n" + strings.Join(matched, "\n")
	}
	return text
}
