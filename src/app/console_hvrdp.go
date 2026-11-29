package main

// The Hyper-V console over the host's own console connection (rule 68):
// the RDP stream Virtual Machine Connection shows, from port 2179 with the
// VM's ID as the pre-connection blob. The host sends only the parts of the
// screen that change, at the VM's full resolution, so it is as smooth as
// Virtual Machine Connection. When it cannot open (port blocked, sign-in
// refused, an older host) the console falls back to WMI snapshots.

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

type consoleHVRDPBackend struct {
	client *rdpClient
	mu     sync.Mutex
	onCaps func(change func(*consoleCaps))
	done   chan struct{}
	once   sync.Once
}

func newConsoleHVRDPBackend(client *rdpClient) *consoleHVRDPBackend {
	return &consoleHVRDPBackend{client: client, done: make(chan struct{})}
}

func (b *consoleHVRDPBackend) watchCaps(update func(change func(*consoleCaps))) {
	b.mu.Lock()
	b.onCaps = update
	b.mu.Unlock()
}

// bind sends pointer shapes to the session.
func (b *consoleHVRDPBackend) bind(s *consoleSession) {
	b.client.mu.Lock()
	b.client.onCursor = s.setCursor
	b.client.mu.Unlock()
}

// consoleHVRDPRateText says how often the screen changed in the last
// period, for the status line.
func consoleHVRDPRateText(updates int64, period time.Duration) string {
	if updates <= 0 {
		return "Live from the Hyper-V host: the screen is still."
	}
	rate := float64(updates) / period.Seconds()
	if rate < 1 {
		return "Live from the Hyper-V host: under 1 screen update a second."
	}
	return fmt.Sprintf("Live from the Hyper-V host: %.0f screen updates a second.", rate)
}

func (b *consoleHVRDPBackend) Run(ctx context.Context) error {
	go func() {
		const period = 2 * time.Second
		ticker := time.NewTicker(period)
		defer ticker.Stop()
		last := b.client.Updates()
		asked := false
		for {
			select {
			case <-b.done:
				return
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			now := b.client.Updates()
			if now == 0 && !asked {
				asked = true
				_ = b.client.Refresh()
			}
			text := consoleHVRDPRateText(now-last, period)
			last = now
			b.mu.Lock()
			update := b.onCaps
			b.mu.Unlock()
			if update != nil {
				update(func(caps *consoleCaps) { caps.Rate = text })
			}
		}
	}()
	return b.client.Run(ctx)
}

func (b *consoleHVRDPBackend) Key(keysym uint32, down bool) error { return b.client.Key(keysym, down) }

func (b *consoleHVRDPBackend) Pointer(x, y int, buttons byte) error {
	return b.client.Pointer(x, y, buttons)
}

func (b *consoleHVRDPBackend) TypeText(ctx context.Context, text string, delay time.Duration) error {
	return consoleTypeKeys(ctx, b, text, delay)
}

func (b *consoleHVRDPBackend) Special(name string) error {
	return consoleSendCombo(b, consoleSpecialKeys[name])
}

func (b *consoleHVRDPBackend) Close() error {
	var err error
	b.once.Do(func() {
		close(b.done)
		err = b.client.Close()
	})
	return err
}

// consoleHVRDPCaps is what the live console offers; info is what the WMI
// helper read about the VM before it closed.
func consoleHVRDPCaps(info consoleHVInfo, local bool) consoleCaps {
	caps := consoleHyperVCaps(info, local)
	caps.Display = "live"
	caps.Mouse, caps.MouseWhy = true, ""
	caps.Rate = ""
	caps.KeyboardNote = "Keys and Paste as typing are sent as a US keyboard through the host's console connection, so they work on sign-in screens. If the VM uses another layout, some symbols may come out differently."
	notes := []string{"Shown through the Hyper-V host's console connection (port 2179, the one Virtual Machine Connection uses): the host sends only the parts of the screen that change, at the VM's full resolution."}
	for _, n := range caps.Notes {
		if !strings.HasPrefix(n, "Shown through Hyper-V's own screen") {
			notes = append(notes, n)
		}
	}
	caps.Notes = notes
	if info.Generation == 2 {
		caps.Notes = append(caps.Notes, "In a generation 2 VM the mouse moves once Windows in the VM has loaded its Hyper-V mouse driver; until then use the keyboard.")
	}
	return caps
}

// rdpTLSFailed says the TLS step failed (another TLS may work), not the
// network or the sign-in.
func rdpTLSFailed(err error) bool {
	return err != nil && strings.Contains(err.Error(), "TLS handshake")
}

// consoleHVSnapshotNote says why the console shows snapshots instead. Only a
// port that did not answer gets the firewall advice.
func consoleHVSnapshotNote(err error) string {
	text := "The host's live console connection (port 2179) did not open, so this window shows snapshots: " + strings.TrimSuffix(strings.TrimSpace(err.Error()), ".") + "."
	if strings.Contains(err.Error(), "could not reach the Hyper-V console port") {
		return text + " Allow TCP 2179 from this computer to the host (Virtual Machine Connection uses it too) for a smooth picture."
	}
	return text + " The port answered, so this is not a firewall problem. The firewall is not the cause."
}
