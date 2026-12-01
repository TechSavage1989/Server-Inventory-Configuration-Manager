package main

// The Linux guest fix-up (AGENTS rule 120). Windows guests are fixed up
// through PowerShell Direct (guest_autofix.go); a Linux guest is reached over
// SSH instead, with the same host key pinning and sudo rules as the Linux
// agent install (repl_ssh.go). The engine is Fixup-LinuxGuest.sh: this file
// puts the settings in front of it as shell variables, runs it as root in a
// private temporary folder that is removed afterwards, and turns its
// SIMM-STEP lines into the fix-up steps every page already shows.
//
// Nothing is installed in the machine: the script uses the distribution's
// own tools (dracut, update-initramfs, grub, the package manager) and saves
// every file it changes under /var/lib/simm-fixup first.

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

//go:embed Fixup-LinuxGuest.sh
var lxFixupBody string

const (
	lxModeCheck   = "check"
	lxModePrepare = "prepare"
	lxModeFixup   = "fixup"
	lxModeOffline = "offline"
	lxModeUndo    = "undo"

	// lxFixupWait is how long the fix-up after a cutover waits for the new
	// VM to answer on SSH, and lxFixupRetry how often it tries.
	lxFixupWait  = 15 * time.Minute
	lxFixupRetry = 15 * time.Second
	// lxFixupLimit ends a run that has not finished (package installs
	// included).
	lxFixupLimit = 45 * time.Minute
)

// lxModeChanges says whether a mode changes the machine (and so needs a
// confirmation and a critical operation).
func lxModeChanges(mode string) bool { return mode != lxModeCheck }

// lxModeTitle is how the page and the log name a mode.
var lxModeTitle = map[string]string{
	lxModeCheck:   "Check",
	lxModePrepare: "Prepare before the cutover",
	lxModeFixup:   "Fix up after the cutover",
	lxModeOffline: "Fix up the attached disk",
	lxModeUndo:    "Undo the last fix-up",
}

// lxNIC is one adapter's recorded settings, from vCenter (VMware Tools) or a
// Hyper-V host's data exchange: the old MAC address, the new one when it
// changed, static IPv4 addresses with their prefix, gateway and DNS.
type lxNIC struct {
	OldMAC    string   `json:"oldMac"`
	NewMAC    string   `json:"newMac,omitempty"`
	Addresses []string `json:"addresses,omitempty"`
	Gateway   string   `json:"gateway,omitempty"`
	DNS       []string `json:"dns,omitempty"`
	Suffix    string   `json:"suffix,omitempty"`
}

type lxFixupOptions struct {
	Mode           string
	VM             string
	RemoveTools    bool
	InstallDaemons bool
	Restart        bool
	// Disk is the moved disk on the helper computer (offline mode).
	Disk  string
	NICs  []lxNIC
	Stamp string
}

var (
	lxMACPattern    = regexp.MustCompile(`^[0-9a-f]{2}(:[0-9a-f]{2}){5}$`)
	lxDiskPattern   = regexp.MustCompile(`^/dev/(sd[a-z]{1,2}|vd[a-z]{1,2}|xvd[a-z]{1,2}|nvme[0-9]+n[0-9]+|disk/by-id/[A-Za-z0-9_.:-]+|disk/by-path/[A-Za-z0-9_.:-]+)$`)
	lxSuffixPattern = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.-]{0,251}[A-Za-z0-9])?$`)
	lxStampPattern  = regexp.MustCompile(`^[0-9]{8}-[0-9]{6}$`)
)

// lxNormalizeMAC turns 00-50-56-AA-BB-CC or 005056aabbcc into
// 00:50:56:aa:bb:cc; empty when it is not a MAC address.
func lxNormalizeMAC(text string) string {
	hex := strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'f':
			return r
		case r >= 'A' && r <= 'F':
			return r + 'a' - 'A'
		case r == ':' || r == '-' || r == '.':
			return -1
		}
		return 'x'
	}, strings.TrimSpace(text))
	if len(hex) != 12 || strings.Contains(hex, "x") {
		return ""
	}
	parts := make([]string, 6)
	for i := range parts {
		parts[i] = hex[i*2 : i*2+2]
	}
	return strings.Join(parts, ":")
}

// lxNICsFor turns a VM's adapters into the fix-up's adapter list: the MAC
// Linux saw (Tools' MAC, else the VMware MAC), the static IPv4 settings
// recorded from vCenter or the Hyper-V host, and the new MAC of the adapter
// in the same place when it is known and different.
func lxNICsFor(vm vmMachine, newMACs []string) []lxNIC {
	list := []lxNIC{}
	for index, nic := range vm.NICs {
		old := lxNormalizeMAC(nic.MACInGuest)
		if old == "" {
			old = lxNormalizeMAC(nic.MAC)
		}
		if old == "" {
			continue
		}
		item := lxNIC{OldMAC: old, Suffix: nic.DNSSuffix}
		if index < len(newMACs) {
			if mac := lxNormalizeMAC(newMACs[index]); mac != "" && mac != old {
				item.NewMAC = mac
			}
		}
		for _, address := range nic.StaticAddresses {
			if ip, prefix, err := parseIPv4WithMask(address); err == nil {
				item.Addresses = append(item.Addresses, fmt.Sprintf("%s/%d", ip, prefix))
			}
		}
		for _, gateway := range nic.Gateways {
			if ip := net.ParseIP(strings.TrimSpace(gateway)); ip != nil && ip.To4() != nil && item.Gateway == "" {
				item.Gateway = ip.To4().String()
			}
		}
		for _, server := range nic.DNSServers {
			if ip := net.ParseIP(strings.TrimSpace(server)); ip != nil && ip.To4() != nil {
				item.DNS = append(item.DNS, ip.To4().String())
			}
		}
		if len(item.Addresses) == 0 {
			item.Gateway, item.DNS = "", nil
		}
		list = append(list, item)
	}
	return list
}

func (o lxFixupOptions) validate() error {
	if _, ok := lxModeTitle[o.Mode]; !ok {
		return fmt.Errorf("%q is not a Linux fix-up mode", o.Mode)
	}
	if o.Mode == lxModeOffline {
		if !lxDiskPattern.MatchString(o.Disk) {
			return errors.New("name the moved disk on the helper computer, such as /dev/sdb")
		}
	} else if o.Disk != "" {
		return errors.New("a disk is named only for a fix-up on a helper computer")
	}
	if o.Stamp != "" && !lxStampPattern.MatchString(o.Stamp) {
		return errors.New("the fix-up time is not valid")
	}
	if len(o.NICs) > 16 {
		return errors.New("at most 16 network adapters")
	}
	for _, nic := range o.NICs {
		if !lxMACPattern.MatchString(nic.OldMAC) || (nic.NewMAC != "" && !lxMACPattern.MatchString(nic.NewMAC)) {
			return fmt.Errorf("%q is not a MAC address", nic.OldMAC)
		}
		if len(nic.Addresses) > 16 || len(nic.DNS) > 8 {
			return errors.New("too many addresses on one adapter")
		}
		for _, address := range nic.Addresses {
			ip, prefix, err := parseIPv4WithMask(address)
			if err != nil || fmt.Sprintf("%s/%d", ip, prefix) != address {
				return fmt.Errorf("%q is not an IPv4 address with its prefix", address)
			}
		}
		for _, value := range append([]string{nic.Gateway}, nic.DNS...) {
			if value == "" {
				continue
			}
			if ip := net.ParseIP(value); ip == nil || ip.To4() == nil || ip.String() != value {
				return fmt.Errorf("%q is not an IPv4 address", value)
			}
		}
		if nic.Suffix != "" && (len(nic.Suffix) > 253 || !lxSuffixPattern.MatchString(nic.Suffix)) {
			return fmt.Errorf("%q is not a DNS suffix", nic.Suffix)
		}
	}
	return nil
}

// lxShQuote quotes a value for a POSIX shell.
func lxShQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func lxBool(value bool) string {
	if value {
		return "1"
	}
	return "0"
}

// lxFixupScript is the engine with this run's settings in front of it. The
// settings are skipped when the script runs again inside an attached disk
// (offline mode passes its own through the environment).
func lxFixupScript(o lxFixupOptions) (string, error) {
	if err := o.validate(); err != nil {
		return "", err
	}
	if o.Stamp == "" {
		o.Stamp = time.Now().UTC().Format("20060102-150405")
	}
	nics := []string{}
	for _, nic := range o.NICs {
		nics = append(nics, strings.Join([]string{nic.OldMAC, nic.NewMAC, strings.Join(nic.Addresses, ","), nic.Gateway, strings.Join(nic.DNS, ","), nic.Suffix}, "|"))
	}
	var b strings.Builder
	b.WriteString("#!/bin/sh\n")
	b.WriteString("if [ \"${SIMM_INNER:-0}\" != 1 ]; then\n")
	for _, pair := range [][2]string{
		{"SIMM_MODE", o.Mode},
		{"SIMM_STAMP", o.Stamp},
		{"SIMM_REMOVE_TOOLS", lxBool(o.RemoveTools)},
		{"SIMM_INSTALL_DAEMONS", lxBool(o.InstallDaemons)},
		{"SIMM_RESTART", lxBool(o.Restart)},
		{"SIMM_DISK", o.Disk},
		{"SIMM_NICS", strings.Join(nics, "\n")},
	} {
		b.WriteString("\t" + pair[0] + "=" + lxShQuote(pair[1]) + "\n")
	}
	b.WriteString("fi\n")
	b.WriteString(lxFixupBody)
	return b.String(), nil
}

// lxFixupLine is one line of the script's output.
type lxFixupLine struct {
	Step    *guestAutoFixStep
	Log     string
	Restart bool
}

func lxParseLine(line string) lxFixupLine {
	line = strings.TrimRight(line, "\r")
	switch {
	case strings.HasPrefix(line, "SIMM-STEP\t"):
		parts := strings.SplitN(line, "\t", 4)
		if len(parts) == 4 {
			status := parts[2]
			switch status {
			case "done", "skipped", "warning", "failed", guestFixStepNote:
			default:
				status = "warning"
			}
			return lxFixupLine{Step: &guestAutoFixStep{Step: parts[1], Status: status, Message: strings.TrimSpace(parts[3])}}
		}
	case strings.HasPrefix(line, "SIMM-LOG\t"):
		return lxFixupLine{Log: strings.TrimPrefix(line, "SIMM-LOG\t")}
	case line == "SIMM-RESTART":
		return lxFixupLine{Restart: true}
	}
	return lxFixupLine{Log: line}
}

// lxFixupState is the fix-up state the steps add up to.
func lxFixupState(steps []guestAutoFixStep) string {
	state := guestFixDone
	for _, step := range steps {
		switch step.Status {
		case "failed":
			return guestFixFailed
		case "warning":
			state = guestFixWarning
		}
	}
	if len(steps) == 0 {
		return guestFixFailed
	}
	return state
}

// lxFixupSummary is the one line the page and the VM's log show for a run.
func lxFixupSummary(vm, mode, state string, steps []guestAutoFixStep, restarting bool) string {
	name := vm
	if name == "" {
		name = "The Linux machine"
	}
	switch state {
	case guestFixDone, guestFixWarning:
		message := ""
		switch mode {
		case lxModeCheck:
			message = name + " was checked; nothing was changed."
		case lxModePrepare:
			message = name + " is prepared for Hyper-V: drivers in the initramfs, adapters named by MAC address and disks by UUID."
		case lxModeUndo:
			message = name + ": the last fix-up was undone."
		default:
			message = name + " is fixed up: drivers, adapter names, IP settings, disk names, VMware Tools and the Hyper-V daemons are done."
		}
		if state == guestFixWarning {
			message += " Some steps need checking; see the steps marked below."
		}
		if restarting {
			message += " Linux restarts in one minute."
		}
		return message
	}
	for _, step := range steps {
		if step.Status == "failed" {
			return name + ": " + strings.ToLower(lxModeTitle[mode][:1]) + lxModeTitle[mode][1:] + " failed at " + step.Step + ": " + step.Message
		}
	}
	return name + ": " + strings.ToLower(lxModeTitle[mode][:1]) + lxModeTitle[mode][1:] + " did not finish."
}

// lxIsLinux says whether a VM runs Linux (from vCenter's or Hyper-V's guest
// OS name).
func lxIsLinux(vm vmMachine) bool { return classifyGuestOS(vm).Family == "linux" }

// lxFirstAddress is the first static IPv4 address recorded for a VM, the
// address the fix-up after the cutover reaches it at.
func lxFirstAddress(nics []lxNIC) string {
	for _, nic := range nics {
		for _, address := range nic.Addresses {
			if slash := strings.IndexByte(address, '/'); slash > 0 {
				return address[:slash]
			}
		}
	}
	return ""
}

// lxLineWriter splits what the script writes into lines.
type lxLineWriter struct {
	buffer bytes.Buffer
	line   func(string)
	scrub  func(string) string
}

func (w *lxLineWriter) Write(p []byte) (int, error) {
	w.buffer.Write(p)
	for {
		data := w.buffer.Bytes()
		index := bytes.IndexByte(data, '\n')
		if index < 0 {
			if w.buffer.Len() > 64<<10 {
				w.line(w.scrub(w.buffer.String()))
				w.buffer.Reset()
			}
			return len(p), nil
		}
		text := string(data[:index])
		w.buffer.Next(index + 1)
		w.line(w.scrub(text))
	}
}

func (w *lxLineWriter) Flush() {
	if w.buffer.Len() > 0 {
		w.line(w.scrub(w.buffer.String()))
		w.buffer.Reset()
	}
}

// lxTempDir is the private folder the script is copied to.
var lxTempDir = regexp.MustCompile(`^/tmp/simm-fixup\.[A-Za-z0-9]{6,12}$`)

// lxSSHRunScript copies the script into a private temporary folder over an
// SSH connection, runs it as root (sudo with the password on standard
// input, never on a command line) and removes the folder. Every output line
// goes to line, with the password scrubbed.
func lxSSHRunScript(ctx context.Context, client *ssh.Client, target replSSHTarget, script string, line func(string)) error {
	dir, err := replSSHRun(ctx, client, `umask 077 && d=$(mktemp -d /tmp/simm-fixup.XXXXXXXX) && cat > "$d/fixup.sh" && printf '%s' "$d"`, strings.NewReader(script))
	if err != nil || !lxTempDir.MatchString(dir) {
		return fmt.Errorf("the fix-up could not be copied to %s: %s", target.Host, replSSHScrub(strings.TrimSpace(dir+" "+fmt.Sprint(err)), target.Password))
	}
	defer replSSHRun(context.Background(), client, "rm -rf '"+dir+"'", nil)
	session, err := client.NewSession()
	if err != nil {
		return err
	}
	defer session.Close()
	command, stdin := replSSHSudo(target, "/bin/sh '"+dir+"/fixup.sh'")
	writer := &lxLineWriter{line: line, scrub: func(text string) string { return replSSHScrub(text, target.Password) }}
	session.Stdout, session.Stderr, session.Stdin = writer, writer, stdin
	done := make(chan error, 1)
	go func() { done <- session.Run(command) }()
	select {
	case err = <-done:
	case <-ctx.Done():
		session.Signal(ssh.SIGTERM)
		session.Close()
		return ctx.Err()
	}
	writer.Flush()
	if err != nil {
		var exit *ssh.ExitError
		if errors.As(err, &exit) {
			return nil // the script reports its own failures as steps
		}
		return err
	}
	return nil
}

// lxSudoProblem turns sudo's own refusals into words.
func lxSudoProblem(host, line string) string {
	switch {
	case strings.Contains(line, "a terminal is required") || strings.Contains(line, "no tty present"):
		return "sudo on " + host + " needs a terminal; allow this account to use sudo without one, or use root"
	case strings.Contains(line, "incorrect password") || strings.Contains(line, "is not in the sudoers") || strings.Contains(line, "not allowed to"):
		return host + " did not let this account use sudo: " + line
	}
	return ""
}

// lxRunResult is what one run gave.
type lxRunResult struct {
	Steps      []guestAutoFixStep
	Restarting bool
	State      string
	Message    string
}

// lxRun runs one fix-up on a connected machine and collects its steps. step
// is called for each step as it finishes, log for every other line.
func lxRun(ctx context.Context, client *ssh.Client, target replSSHTarget, options lxFixupOptions, step func(guestAutoFixStep), log func(string)) (lxRunResult, error) {
	script, err := lxFixupScript(options)
	if err != nil {
		return lxRunResult{}, err
	}
	result := lxRunResult{}
	sudo := ""
	err = lxSSHRunScript(ctx, client, target, script, func(text string) {
		parsed := lxParseLine(text)
		switch {
		case parsed.Step != nil:
			result.Steps = append(result.Steps, *parsed.Step)
			if step != nil {
				step(*parsed.Step)
			}
		case parsed.Restart:
			result.Restarting = true
		case strings.TrimSpace(parsed.Log) != "":
			if problem := lxSudoProblem(target.Host, parsed.Log); problem != "" && sudo == "" {
				sudo = problem
			}
			if log != nil {
				log(parsed.Log)
			}
		}
	})
	if err != nil {
		return result, err
	}
	if len(result.Steps) == 0 && sudo != "" {
		return result, errors.New(sudo)
	}
	result.State = lxFixupState(result.Steps)
	result.Message = lxFixupSummary(options.VM, options.Mode, result.State, result.Steps, result.Restarting)
	return result, nil
}

// lxDialUntil connects over SSH, trying again every retry until the wait
// ends: a VM that has just started takes a while to answer. A refused
// account or a host key that does not match ends the wait at once. pause,
// when given, sleeps between tries (Check now ends it early, waitkick.go).
func lxDialUntil(ctx context.Context, target replSSHTarget, wait, retry time.Duration, tried func(string), pause func(time.Duration)) (*ssh.Client, error) {
	deadline := time.Now().Add(wait)
	for {
		client, err := replSSHDial(ctx, target)
		if err == nil {
			return client, nil
		}
		var untrusted *replUntrustedHostKey
		if errors.As(err, &untrusted) || strings.Contains(err.Error(), "refused the account") || strings.Contains(err.Error(), "account name") || time.Now().Add(retry).After(deadline) {
			return nil, err
		}
		if tried != nil {
			tried(err.Error())
		}
		if pause != nil {
			pause(retry)
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			continue
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(retry):
		}
	}
}
