package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// What Discovery opens with (2026-11-29, owner on 3.3.10: "I thought this
// saved previous sessions and credentials?"). Settings\discovery-last.json
// keeps the last vCenter, ESXi or Hyper-V host read, its user name, the
// folder its inventory was written to, and the certificate thumbprints the
// operator trusted, per server. It never holds a password: remembered
// passwords stay in the sealed store (vcRemember). A separate file, so
// rollback versions never rewrite settings.json.

type discoveryLastFile struct {
	Schema int    `json:"schema"`
	Server string `json:"server,omitempty"`
	User   string `json:"user,omitempty"`
	// Folder is the discovery folder that holds the server's inventory.
	Folder string    `json:"folder,omitempty"`
	HyperV bool      `json:"hyperV,omitempty"`
	Saved  time.Time `json:"saved,omitempty"`
	// Trusted maps a server (lower case) to the SHA-256 thumbprint of the
	// certificate the operator trusted for it. A changed certificate no
	// longer matches and is shown for a new decision.
	Trusted map[string]string `json:"trusted,omitempty"`
	// Also is the connection of the other kind (vCenter or ESXi beside a
	// Hyper-V host, rule 91) that was open beside the last one. Kept for
	// versions that know only two connections; Open is the full list.
	Also *discoveryLastConn `json:"also,omitempty"`
	// Open lists every other connection whose tab was open beside the last
	// one, in the order they were opened (rule 102).
	Open []discoveryLastConn `json:"open,omitempty"`
}

// discoveryLastConn is the other connection Discovery had open.
type discoveryLastConn struct {
	Server string `json:"server"`
	User   string `json:"user,omitempty"`
	Folder string `json:"folder,omitempty"`
	HyperV bool   `json:"hyperV,omitempty"`
}

type discoveryLast struct {
	mu   sync.Mutex
	path string
	data discoveryLastFile
}

const discoveryTrustedLimit = 64

func newDiscoveryLast(path string) *discoveryLast {
	d := &discoveryLast{path: path}
	if raw, err := os.ReadFile(path); err == nil && len(raw) <= 256*1024 {
		var data discoveryLastFile
		if json.Unmarshal(raw, &data) == nil && data.Schema == 1 {
			d.data = data
		}
	}
	d.data.Schema = 1
	clean := map[string]string{}
	for server, thumbprint := range d.data.Trusted {
		if t := vmNormalizeThumbprint(thumbprint); t != "" && strings.TrimSpace(server) != "" {
			clean[vcRememberKey(server)] = t
		}
	}
	d.data.Trusted = clean
	// A file written by a version that knew only two connections.
	if len(d.data.Open) == 0 && d.data.Also != nil {
		d.data.Open = []discoveryLastConn{*d.data.Also}
	}
	d.normalizeLocked()
	return d
}

// normalizeLocked drops the last server and duplicates from Open, keeps at
// most vmMaxConnections-1 entries and sets Also for older versions.
func (d *discoveryLast) normalizeLocked() {
	clean := []discoveryLastConn{}
	for _, c := range d.data.Open {
		c.Server = strings.TrimSpace(c.Server)
		if c.Server == "" || (strings.EqualFold(c.Server, d.data.Server) && c.HyperV == d.data.HyperV) {
			continue
		}
		dup := false
		for _, k := range clean {
			if strings.EqualFold(k.Server, c.Server) && k.HyperV == c.HyperV {
				dup = true
			}
		}
		if !dup {
			clean = append(clean, c)
		}
	}
	if len(clean) > vmMaxConnections-1 {
		clean = clean[len(clean)-(vmMaxConnections-1):]
	}
	d.data.Open = clean
	d.data.Also = nil
	for i := len(clean) - 1; i >= 0; i-- {
		if clean[i].HyperV != d.data.HyperV {
			also := clean[i]
			d.data.Also = &also
			break
		}
	}
}

func (d *discoveryLast) saveLocked() error {
	raw, err := json.MarshalIndent(d.data, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(d.path), 0o755); err != nil {
		return err
	}
	tmp := d.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, d.path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// Note records the server just read or opened. An empty user keeps the user
// already recorded for the same server (a saved inventory names no user).
func (d *discoveryLast) Note(server, user, folder string, hyperV bool, now time.Time) error {
	server = strings.TrimSpace(server)
	if server == "" {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if user == "" && strings.EqualFold(d.data.Server, server) && d.data.HyperV == hyperV {
		user = d.data.User
	}
	if folder == "" && strings.EqualFold(d.data.Server, server) && d.data.HyperV == hyperV {
		folder = d.data.Folder
	}
	// Every other connection stays open beside this one (rule 102): the
	// one read before moves into Open, and this one leaves it.
	if d.data.Server != "" && !(strings.EqualFold(d.data.Server, server) && d.data.HyperV == hyperV) {
		d.data.Open = append(d.data.Open, discoveryLastConn{Server: d.data.Server, User: d.data.User, Folder: d.data.Folder, HyperV: d.data.HyperV})
	}
	for i, c := range d.data.Open {
		if strings.EqualFold(c.Server, server) && c.HyperV == hyperV {
			if user == "" {
				user = c.User
			}
			if folder == "" {
				folder = c.Folder
			}
			d.data.Open = append(d.data.Open[:i:i], d.data.Open[i+1:]...)
			break
		}
	}
	d.data.Server, d.data.User, d.data.Folder, d.data.HyperV, d.data.Saved = server, user, folder, hyperV, now.UTC()
	d.normalizeLocked()
	return d.saveLocked()
}

// Trust records the thumbprint the operator trusted for a server.
func (d *discoveryLast) Trust(server, thumbprint string) error {
	key, thumbprint := vcRememberKey(server), vmNormalizeThumbprint(thumbprint)
	if key == "" || thumbprint == "" {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.data.Trusted[key] == thumbprint {
		return nil
	}
	if _, known := d.data.Trusted[key]; !known && len(d.data.Trusted) >= discoveryTrustedLimit {
		return nil
	}
	d.data.Trusted[key] = thumbprint
	return d.saveLocked()
}

// Trusted is the thumbprint trusted for a server, or "".
func (d *discoveryLast) Trusted(server string) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.data.Trusted[vcRememberKey(server)]
}

// Last is the server Discovery read or opened last.
func (d *discoveryLast) Last() discoveryLastFile {
	d.mu.Lock()
	defer d.mu.Unlock()
	last := d.data
	last.Trusted = nil
	if d.data.Also != nil {
		also := *d.data.Also
		last.Also = &also
	}
	last.Open = append([]discoveryLastConn{}, d.data.Open...)
	return last
}

// Forget removes a server Discovery had open (the last one when server is
// "") and the trust in its certificate (Forget in Discovery). Other
// servers' trusted thumbprints stay.
func (d *discoveryLast) Forget(server string) error { return d.Close(server, true) }

// Close removes a server whose tab was closed (the last one when server is
// ""), and with dropTrust the trust in its certificate too. The connection
// opened most recently before it is what opens first next time.
func (d *discoveryLast) Close(server string, dropTrust bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if server == "" {
		server = d.data.Server
	}
	if dropTrust {
		delete(d.data.Trusted, vcRememberKey(server))
	}
	kept := []discoveryLastConn{}
	for _, c := range d.data.Open {
		if !strings.EqualFold(c.Server, server) {
			kept = append(kept, c)
		}
	}
	d.data.Open = kept
	if server == "" || strings.EqualFold(d.data.Server, server) {
		d.data.Server, d.data.User, d.data.Folder, d.data.HyperV, d.data.Saved = "", "", "", false, time.Time{}
		if n := len(d.data.Open); n > 0 {
			next := d.data.Open[n-1]
			d.data.Open = d.data.Open[:n-1]
			d.data.Server, d.data.User, d.data.Folder, d.data.HyperV = next.Server, next.User, next.Folder, next.HyperV
		}
	}
	d.normalizeLocked()
	return d.saveLocked()
}

// discoveryThumbprint picks the thumbprint a sign-in uses: the one sent with
// the request, else the session's, else the one trusted earlier, else the
// one kept with the remembered sign-in.
func discoveryThumbprint(sent, session, trusted, remembered string) string {
	for _, t := range []string{sent, session, trusted, remembered} {
		if t != "" {
			return t
		}
	}
	return ""
}

// discoveryPassword picks the password of a sign-in whose password field was
// left empty: the session's for the same server and user, else the
// remembered one when it is for the same user.
func discoveryPassword(typed, user, sessionUser, sessionPassword, rememberedUser, rememberedPassword string) string {
	if typed != "" {
		return typed
	}
	if sessionPassword != "" && strings.EqualFold(sessionUser, user) {
		return sessionPassword
	}
	if rememberedPassword != "" && strings.EqualFold(rememberedUser, user) {
		return rememberedPassword
	}
	return ""
}

// discoveryAutoServers lists the servers a remembered sign-in is tried for
// by itself: those migration plans wait for, then the server Discovery read
// last (once per start, unless a plan waits for it).
func discoveryAutoServers(waiting []string, last string, lastTried bool) []string {
	list := append([]string{}, waiting...)
	if last == "" || lastTried {
		return list
	}
	for _, s := range waiting {
		if strings.EqualFold(s, last) {
			return list
		}
	}
	return append(list, last)
}

// Remap moves every recorded discovery folder at or under oldPath to its
// place under newPath (output moved with outputTidyMove).
func (d *discoveryLast) Remap(oldPath, newPath string) error {
	if d == nil {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	changed := false
	fix := func(p *string) {
		if n := outputTidyRemap(*p, oldPath, newPath); n != *p {
			*p, changed = n, true
		}
	}
	fix(&d.data.Folder)
	if d.data.Also != nil {
		fix(&d.data.Also.Folder)
	}
	for i := range d.data.Open {
		fix(&d.data.Open[i].Folder)
	}
	if !changed {
		return nil
	}
	return d.saveLocked()
}
