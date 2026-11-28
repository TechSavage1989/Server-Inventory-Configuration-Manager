package main

import (
	"fmt"
	"sync"
	"time"
)

// vmProgressLogger turns copy progress, which arrives about once a second,
// into log lines a person can read: a line when a disk's percentage changes,
// while it is verified a line for every tenth of the read-back, and otherwise
// at most one a minute. EPICHyperspaceLocal's cutover (2026-11-28) logged the
// same "100%" line every second for six minutes while the copy was verified.
type vmProgressLogger struct {
	mu    sync.Mutex
	log   func(string)
	now   func() time.Time
	disks map[string]vmProgressLogged
}

type vmProgressLogged struct {
	percent, verify int
	at              time.Time
}

const vmProgressLogQuiet = time.Minute

func newVMProgressLogger(log func(string)) *vmProgressLogger {
	return &vmProgressLogger{log: log, now: time.Now, disks: map[string]vmProgressLogged{}}
}

func (l *vmProgressLogger) Note(disk string, p vmCopyProgress) {
	if l == nil || l.log == nil || p.Chunks <= 0 {
		return
	}
	percent := p.Done * 100 / p.Chunks
	verify := -1
	if p.VerifyTotal > 0 {
		verify = p.VerifyDone * 10 / p.VerifyTotal
	}
	now := l.now()
	l.mu.Lock()
	last, seen := l.disks[disk]
	write := !seen || percent != last.percent || verify != last.verify || now.Sub(last.at) >= vmProgressLogQuiet
	if write {
		l.disks[disk] = vmProgressLogged{percent: percent, verify: verify, at: now}
	}
	l.mu.Unlock()
	if !write {
		return
	}
	text := fmt.Sprintf("%s: %d%% (%s read, %s written).", disk, percent, vmFormatBytes(p.BytesRead), vmFormatBytes(p.BytesWritten))
	if p.VerifyTotal > 0 {
		text = fmt.Sprintf("%s: copied (%s read, %s written); verifying, %d%% read back.", disk, vmFormatBytes(p.BytesRead), vmFormatBytes(p.BytesWritten), p.VerifyDone*100/p.VerifyTotal)
	}
	l.log(text)
}

// vmSourceRunningAgain is the cutover note when the old VMware VM is found
// running again after its guest was shut down for the cutover (EPICHyperspaceLocal,
// 2026-11-28): something outside this application started it, so both
// machines may now answer on the same addresses.
const vmSourceRunningAgain = "Warning: the old VM is running again. It was shut down for the cutover, but something started it afterwards (vSphere HA, a backup job or a person), so its network adapters were not changed and it was not renamed. Shut it down in vSphere now, before the new VM takes its IP addresses."
