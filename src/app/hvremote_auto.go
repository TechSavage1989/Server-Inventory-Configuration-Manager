package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Connecting migration plans to their Hyper-V host again (2026-11-29, owner
// on 3.3.15: after the update restarted the application, Sync now on two
// plan VMs answered "Connect to 192.168.120.45 in New migration or Move VMs
// again", and the owner asked "where am i supposed to sign in again").
//
// A plan run from an admin computer (rule 41) needs the PowerShell remoting
// connection to its Hyper-V host or cluster (a.hvRemote), which is kept only
// in memory. Settings\hvremote-last.json keeps, per host, the account the
// last connection used (user name only; "" is the current Windows sign-in),
// never a password. When a plan waits for its host the application
// connects again by itself: with the account remembered sealed by Windows
// (rule 25's opt-in, key hvRememberKey) or, when the last connection used
// the current sign-in (or none is recorded), with the current sign-in.
// Otherwise the plan's row and All jobs and servers ask for the account in
// place (hvRemoteWaitText names the host so the page can).

// hvRemoteLastFile is Settings\hvremote-last.json.
type hvRemoteLastFile struct {
	Schema int `json:"schema"`
	// Hosts maps a host (lower case) to the user of its last connection;
	// "" is the current Windows sign-in.
	Hosts map[string]string `json:"hosts,omitempty"`
}

type hvRemoteLast struct {
	mu   sync.Mutex
	path string
	data hvRemoteLastFile
}

const hvRemoteLastLimit = 64

func newHVRemoteLast(path string) *hvRemoteLast {
	l := &hvRemoteLast{path: path}
	if raw, err := os.ReadFile(path); err == nil && len(raw) <= 64*1024 {
		var data hvRemoteLastFile
		if json.Unmarshal(raw, &data) == nil && data.Schema == 1 {
			l.data = data
		}
	}
	l.data.Schema = 1
	clean := map[string]string{}
	for host, user := range l.data.Hosts {
		if key := vcRememberKey(host); key != "" && hvRemoteNodePattern.MatchString(key) && len(user) <= 256 && !strings.ContainsAny(user, "\x00\r\n") {
			clean[key] = user
		}
	}
	l.data.Hosts = clean
	return l
}

// Note records the account a connection to host just worked with.
func (l *hvRemoteLast) Note(host, user string) error {
	key := vcRememberKey(host)
	if key == "" {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if current, ok := l.data.Hosts[key]; ok && current == user {
		return nil
	}
	if _, ok := l.data.Hosts[key]; !ok && len(l.data.Hosts) >= hvRemoteLastLimit {
		for other := range l.data.Hosts {
			delete(l.data.Hosts, other)
			break
		}
	}
	l.data.Hosts[key] = user
	raw, err := json.MarshalIndent(l.data, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(l.path), 0o755); err != nil {
		return err
	}
	tmp := l.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, l.path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// User returns the user of the host's last connection and whether one is
// recorded.
func (l *hvRemoteLast) User(host string) (string, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	user, ok := l.data.Hosts[vcRememberKey(host)]
	return user, ok
}

// hvRememberKey is the remembered-sign-ins key of a Hyper-V host's account.
// The prefix keeps it apart from vCenter servers of the same name, so a
// plan's vSphere sign-in never uses it.
func hvRememberKey(host string) string { return "hyperv:" + vcRememberKey(host) }

// hvRememberHost returns the host of a hvRememberKey, or "".
func hvRememberHost(key string) string {
	if strings.HasPrefix(vcRememberKey(key), "hyperv:") {
		return strings.TrimPrefix(vcRememberKey(key), "hyperv:")
	}
	return ""
}

const (
	hvAutoRemembered = "remembered"
	hvAutoCurrent    = "current"
)

// hvRemoteAutoChoice says how a plan's host is connected again by itself:
// with the remembered account, with the current Windows sign-in (the last
// connection used it, or none is recorded), or not at all ("": the last
// connection used a typed account that is not remembered, so its password
// must be typed again).
func hvRemoteAutoChoice(remembered bool, lastUser string, recorded bool) string {
	switch {
	case remembered:
		return hvAutoRemembered
	case !recorded || lastUser == "":
		return hvAutoCurrent
	}
	return ""
}

// hvAutoEvery is how long a failed automatic connection waits before it is
// tried again by itself; Sync now tries again at once.
const hvAutoEvery = 5 * time.Minute

// hvAutoTry is what the last automatic connection to a host did.
type hvAutoTry struct {
	At      time.Time
	Choice  string
	User    string
	Running bool
	Failed  string
}

// hvAutoDue says whether a host should be connected again by itself now.
func hvAutoDue(last hvAutoTry, now time.Time, force bool) bool {
	if last.Running {
		return false
	}
	return force || last.At.IsZero() || now.Sub(last.At) >= hvAutoEvery
}

// hvRemoteWaitText says why a plan waits for its Hyper-V host. It always
// contains "the Hyper-V host <host> " followed by "below", "with" or
// "again", which the page reads to show the connect fields in place.
func hvRemoteWaitText(host string, last hvAutoTry, lastUser string) string {
	who := "your current sign-in"
	if last.User != "" {
		who = last.User
	}
	switch {
	case last.Running:
		return "Connecting to the Hyper-V host " + host + " with " + who + " again, so this plan can copy."
	case last.Failed != "":
		why := strings.TrimSpace(last.Failed)
		if len(why) > 300 {
			why = why[:300] + "…"
		}
		return "Connect to the Hyper-V host " + host + " below: connecting with " + who + " failed (" + strings.TrimRight(why, ".") + "). Use an account that is an administrator on " + host + "."
	case lastUser != "":
		return "Connect to the Hyper-V host " + host + " below with " + lastUser + "'s password: the connection is kept only while the application runs, and the password is not remembered."
	}
	return "Connect to the Hyper-V host " + host + " below: the connection is kept only while the application runs."
}
