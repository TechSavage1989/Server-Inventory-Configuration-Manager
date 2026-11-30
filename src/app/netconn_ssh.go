package main

// The SSH session of the switch connector. Many switch operating systems
// (ProCurve above all) take no "exec" requests, so the connector opens one
// interactive shell, turns the pager off for that session, runs the profile's
// show commands one after another and reads each command's output up to the
// next prompt. Every line sent passes swReadOnlyCommand first; a pager prompt
// ("-- MORE --", "Press any key") is answered with a space or Enter, which
// only moves the output on.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

const (
	swQuietAfter     = 1200 * time.Millisecond
	swPromptWait     = 25 * time.Second
	swCommandTimeout = 90 * time.Second
	swOutputLimit    = 16 << 20
)

// swShellBuffer collects a shell's output and wakes readers on new data.
type swShellBuffer struct {
	mu      sync.Mutex
	buf     bytes.Buffer
	changed chan struct{}
	closed  bool
	err     error
}

func newSWShellBuffer() *swShellBuffer {
	return &swShellBuffer{changed: make(chan struct{}, 1)}
}

func (b *swShellBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	if b.buf.Len()+len(p) > swOutputLimit {
		b.mu.Unlock()
		return 0, errors.New("the switch sent more output than expected")
	}
	b.buf.Write(p)
	b.mu.Unlock()
	select {
	case b.changed <- struct{}{}:
	default:
	}
	return len(p), nil
}

func (b *swShellBuffer) close(err error) {
	b.mu.Lock()
	b.closed, b.err = true, err
	b.mu.Unlock()
	select {
	case b.changed <- struct{}{}:
	default:
	}
}

func (b *swShellBuffer) snapshot() (string, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String(), b.closed
}

// swShell is one interactive shell on a switch.
type swShell struct {
	in     io.Writer
	out    *swShellBuffer
	prompt string
	sent   []string
	quiet  time.Duration
}

// swPagerPrompt reports whether the tail of the output waits for a key.
func swPagerPrompt(tail string) bool {
	t := strings.ToLower(swANSI.ReplaceAllString(tail, ""))
	if i := strings.LastIndex(t, "\n"); i >= 0 {
		t = t[i+1:]
	}
	return strings.Contains(t, "-- more --") || strings.Contains(t, "--more--") || strings.Contains(t, "press any key") || strings.Contains(t, "---(more")
}

func swLastLine(text string) string {
	lines := swLines(text)
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) != "" {
			return strings.TrimSpace(lines[i])
		}
	}
	return ""
}

func swLooksLikePrompt(line string) bool {
	if line == "" || len(line) > 80 {
		return false
	}
	last := line[len(line)-1]
	return last == '#' || last == '>' || last == '%' || last == '$'
}

func (s *swShell) send(ctx context.Context, line string, check bool) error {
	if check && !swReadOnlyCommand(line) {
		return fmt.Errorf("refused to send %q: only read commands are sent to a switch", line)
	}
	s.sent = append(s.sent, line)
	_, err := io.WriteString(s.in, line+"\r")
	return err
}

// waitPrompt reads the login banner until the output stays quiet and ends in
// a prompt, answering "Press any key" banners.
func (s *swShell) waitPrompt(ctx context.Context) error {
	deadline := time.Now().Add(swPromptWait)
	lastLen, lastChange, nudged := -1, time.Now(), false
	for time.Now().Before(deadline) {
		text, closed := s.out.snapshot()
		if len(text) != lastLen {
			lastLen, lastChange = len(text), time.Now()
		}
		if swPagerPrompt(text[maxInt(0, len(text)-200):]) {
			if err := s.send(ctx, "", false); err != nil {
				return err
			}
			lastChange = time.Now()
		} else if time.Since(lastChange) >= s.quiet {
			if line := swLastLine(text); swLooksLikePrompt(line) {
				s.prompt = line
				return nil
			}
			if !nudged {
				nudged = true
				if err := s.send(ctx, "", false); err != nil {
					return err
				}
				lastChange = time.Now()
			}
		}
		if closed {
			return errors.New("the switch closed the session before showing a prompt")
		}
		if err := s.wait(ctx, 200*time.Millisecond); err != nil {
			return err
		}
	}
	return errors.New("the switch did not show a command prompt")
}

func (s *swShell) wait(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-s.out.changed:
	case <-timer.C:
	}
	return nil
}

// run sends one read command and returns its output without the echoed
// command and the closing prompt.
func (s *swShell) run(ctx context.Context, command string) (string, error) {
	start, _ := s.out.snapshot()
	offset := len(start)
	if err := s.send(ctx, command, true); err != nil {
		return "", err
	}
	deadline := time.Now().Add(swCommandTimeout)
	lastLen, lastChange := -1, time.Now()
	for time.Now().Before(deadline) {
		text, closed := s.out.snapshot()
		part := text[offset:]
		if len(text) != lastLen {
			lastLen, lastChange = len(text), time.Now()
		}
		if swPagerPrompt(part[maxInt(0, len(part)-200):]) {
			if err := s.send(ctx, " ", false); err != nil {
				return "", err
			}
			// Keep only what came before the pager prompt.
			offsetCut := strings.LastIndex(strings.ToLower(text), "more")
			_ = offsetCut
		} else if lines := swLines(part); len(lines) > 1 && strings.TrimSpace(lines[len(lines)-1]) == s.prompt && time.Since(lastChange) >= 150*time.Millisecond {
			body := lines[:len(lines)-1]
			// Drop the echoed command line.
			for len(body) > 0 && (strings.TrimSpace(body[0]) == "" || strings.Contains(body[0], command)) {
				body = body[1:]
				break
			}
			return strings.Join(body, "\n"), nil
		}
		if closed {
			return "", fmt.Errorf("the switch closed the session during %q", command)
		}
		if err := s.wait(ctx, 300*time.Millisecond); err != nil {
			return "", err
		}
	}
	return "", fmt.Errorf("the switch did not finish %q in time", command)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// swReadSwitch signs in, reads the switch and signs out. sent receives the
// lines sent (for the evidence shown to the operator).
func swReadSwitch(ctx context.Context, target replSSHTarget, vendorID string) (swRaw, []string, error) {
	vendor, ok := swVendorByID(vendorID)
	if !ok {
		return swRaw{}, nil, errors.New("choose the switch's operating system")
	}
	client, err := replSSHDial(ctx, target)
	if err != nil {
		return swRaw{}, nil, err
	}
	defer client.Close()
	session, err := client.NewSession()
	if err != nil {
		return swRaw{}, nil, err
	}
	defer session.Close()
	modes := ssh.TerminalModes{ssh.ECHO: 1, ssh.TTY_OP_ISPEED: 115200, ssh.TTY_OP_OSPEED: 115200}
	if err := session.RequestPty("vt100", 400, 511, modes); err != nil {
		return swRaw{}, nil, fmt.Errorf("the switch refused a terminal: %w", err)
	}
	stdin, err := session.StdinPipe()
	if err != nil {
		return swRaw{}, nil, err
	}
	out := newSWShellBuffer()
	session.Stdout = out
	session.Stderr = out
	if err := session.Shell(); err != nil {
		return swRaw{}, nil, fmt.Errorf("the switch refused a shell: %w", err)
	}
	go func() { out.close(session.Wait()) }()
	shell := &swShell{in: stdin, out: out, quiet: swQuietAfter}
	raw, err := shell.readAll(ctx, vendor)
	return raw, shell.sent, err
}

func (s *swShell) readAll(ctx context.Context, vendor swVendor) (swRaw, error) {
	raw := swRaw{}
	if err := s.waitPrompt(ctx); err != nil {
		return raw, err
	}
	for _, p := range vendor.Pager {
		if _, err := s.run(ctx, p); err != nil {
			return raw, err
		}
	}
	var err error
	if raw.MACTable, err = s.run(ctx, vendor.MACTable); err != nil {
		return raw, err
	}
	if raw.LLDP, err = s.run(ctx, vendor.LLDP); err != nil {
		return raw, err
	}
	for _, c := range vendor.Config {
		text, err := s.run(ctx, c)
		if err != nil {
			return raw, err
		}
		raw.Config = append(raw.Config, text)
	}
	return raw, nil
}
