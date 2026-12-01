package main

// Sources for the tools that move VMs (2026-12-01, owner: "its not
// convenient or intuitive to have to switch to the discovery page to select
// the cluster or host we are moving from then back to the migration
// wizard"). New migration, Migration plans, Move VMs and Build Hyper-V hosts
// pick where they move from in place: every Discovery tab open now, every
// saved inventory in the discovery folders and every server the host archive
// recorded. vmBuildSources merges them into one list, one entry per server
// and kind; it only reads.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// vmSavedInventory is one discovery folder's inventory, as far as the
// source list needs it.
type vmSavedInventory struct {
	Folder      string
	Server      string
	ServerType  string
	CollectedAt time.Time
	VMs         int
	Hosts       int
}

// vmSourceEntry is one place the page can move VMs from.
type vmSourceEntry struct {
	Key        string `json:"key"`
	Server     string `json:"server"`
	Kind       string `json:"kind"`
	ServerType string `json:"serverType,omitempty"`
	// Open: a Discovery tab holds it now (Active: the tab shown).
	Open     bool   `json:"open"`
	Active   bool   `json:"active"`
	SignedIn bool   `json:"signedIn"`
	Account  string `json:"account,omitempty"`
	VMs      int    `json:"vms"`
	Hosts    int    `json:"hosts"`
	ReadAt   string `json:"readAt,omitempty"`
	// Saved: a discovery folder holds an inventory of it.
	Saved   bool   `json:"saved"`
	Folder  string `json:"folder,omitempty"`
	SavedAt string `json:"savedAt,omitempty"`
	// Recorded hosts and clusters in the host archive, and how many of the
	// hosts its server no longer lists.
	Recorded int `json:"recorded"`
	Removed  int `json:"removed"`

	lastSeen time.Time
}

func vmSourceKind(serverType string) string {
	if strings.EqualFold(serverType, hypervServerType) {
		return vmConnKindHyperV
	}
	return vmConnKindVSphere
}

func vmSourceSame(kind, a, b string) bool {
	if strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b)) {
		return true
	}
	return kind == vmConnKindHyperV && hypervSameHost(a, b)
}

func vmSourceTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format("2006-01-02T15:04:05Z")
}

// vmBuildSources lists the open tabs first (in tab order), then servers with
// a saved inventory (newest read first), then servers only the host archive
// knows (newest first).
func vmBuildSources(open []vmConnectionState, saved []vmSavedInventory, recorded []hostArchiveSummary) []vmSourceEntry {
	out := []vmSourceEntry{}
	find := func(server, kind string) int {
		for i := range out {
			if out[i].Kind == kind && vmSourceSame(kind, out[i].Server, server) {
				return i
			}
		}
		return -1
	}
	for _, c := range open {
		if strings.TrimSpace(c.Server) == "" || find(c.Server, c.Kind) >= 0 {
			continue
		}
		out = append(out, vmSourceEntry{Server: c.Server, Kind: c.Kind, ServerType: c.ServerType, Open: true, Active: c.Active, SignedIn: c.SignedIn, Account: c.Account, VMs: c.VMs, Hosts: c.Hosts, ReadAt: c.CollectedAt})
	}
	list := append([]vmSavedInventory(nil), saved...)
	sort.SliceStable(list, func(i, j int) bool { return list[i].CollectedAt.After(list[j].CollectedAt) })
	for _, s := range list {
		if strings.TrimSpace(s.Server) == "" {
			continue
		}
		kind := vmSourceKind(s.ServerType)
		if i := find(s.Server, kind); i >= 0 {
			// The newest saved folder of the server (the list is newest first).
			if !out[i].Saved {
				out[i].Saved, out[i].Folder, out[i].SavedAt = true, s.Folder, vmSourceTime(s.CollectedAt)
				if out[i].ServerType == "" {
					out[i].ServerType = s.ServerType
				}
			}
			continue
		}
		out = append(out, vmSourceEntry{Server: s.Server, Kind: kind, ServerType: s.ServerType, VMs: s.VMs, Hosts: s.Hosts, ReadAt: vmSourceTime(s.CollectedAt), Saved: true, Folder: s.Folder, SavedAt: vmSourceTime(s.CollectedAt)})
	}
	savedEnd := len(out)
	for _, r := range recorded {
		if strings.TrimSpace(r.Server) == "" {
			continue
		}
		kind := vmConnKindVSphere
		if r.Platform == hostArchiveHyperV {
			kind = vmConnKindHyperV
		}
		i := find(r.Server, kind)
		if i < 0 {
			out = append(out, vmSourceEntry{Server: r.Server, Kind: kind, ServerType: r.ServerType})
			i = len(out) - 1
		}
		if r.Kind == "cluster" {
			continue
		}
		out[i].Recorded++
		if r.Status == "removed" {
			out[i].Removed++
		}
		if r.LastSeen.After(out[i].lastSeen) {
			out[i].lastSeen = r.LastSeen
		}
	}
	tail := out[savedEnd:]
	sort.SliceStable(tail, func(i, j int) bool { return tail[i].lastSeen.After(tail[j].lastSeen) })
	for i := range out {
		out[i].Key = out[i].Kind + ":" + strings.ToLower(strings.TrimSpace(out[i].Server))
		if out[i].ReadAt == "" {
			out[i].ReadAt = vmSourceTime(out[i].lastSeen)
		}
	}
	return out
}

// vmSavedInventoryCache keeps what each inventory file said, by its path,
// size and time, so listing sources reads only files that changed.
type vmSavedInventoryCache struct {
	mu    sync.Mutex
	items map[string]vmSavedCacheItem
}

type vmSavedCacheItem struct {
	size  int64
	mod   time.Time
	entry vmSavedInventory
	err   bool
}

var vmSavedInventories = &vmSavedInventoryCache{items: map[string]vmSavedCacheItem{}}

// vmReadSavedInventory reads the server, type, time and counts of one
// discovery folder's inventory.
func (c *vmSavedInventoryCache) read(folder string) (vmSavedInventory, error) {
	path := filepath.Join(folder, vmInventoryFile)
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return vmSavedInventory{}, errors.New("no inventory")
	}
	key := strings.ToLower(filepath.Clean(path))
	c.mu.Lock()
	item, ok := c.items[key]
	c.mu.Unlock()
	if ok && item.size == info.Size() && item.mod.Equal(info.ModTime()) {
		if item.err {
			return vmSavedInventory{}, errors.New("unreadable inventory")
		}
		item.entry.Folder = filepath.Clean(folder)
		return item.entry, nil
	}
	item = vmSavedCacheItem{size: info.Size(), mod: info.ModTime()}
	entry, readErr := vmReadInventoryHeader(path, info.Size())
	if readErr != nil {
		item.err = true
	} else {
		entry.Folder = filepath.Clean(folder)
		item.entry = entry
	}
	c.mu.Lock()
	c.items[key] = item
	c.mu.Unlock()
	return entry, readErr
}

func vmReadInventoryHeader(path string, size int64) (vmSavedInventory, error) {
	if size > 512<<20 {
		return vmSavedInventory{}, errors.New("too large")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return vmSavedInventory{}, err
	}
	var head struct {
		Schema      int               `json:"schema"`
		Server      string            `json:"server"`
		ServerType  string            `json:"serverType"`
		CollectedAt time.Time         `json:"collectedAt"`
		VMs         []json.RawMessage `json:"vms"`
		Hosts       []json.RawMessage `json:"hosts"`
	}
	if err := json.Unmarshal(stripUTF8BOMBytes(data), &head); err != nil || head.Schema != 1 || strings.TrimSpace(head.Server) == "" {
		return vmSavedInventory{}, errors.New("not an inventory")
	}
	return vmSavedInventory{Server: head.Server, ServerType: head.ServerType, CollectedAt: head.CollectedAt, VMs: len(head.VMs), Hosts: len(head.Hosts)}, nil
}

// vmSavedInventoriesIn reads every folder given (duplicates and folders
// without an inventory are skipped).
func vmSavedInventoriesIn(folders []string) []vmSavedInventory {
	seen := map[string]bool{}
	out := []vmSavedInventory{}
	for _, folder := range folders {
		if strings.TrimSpace(folder) == "" {
			continue
		}
		key := strings.ToLower(filepath.Clean(folder))
		if seen[key] {
			continue
		}
		seen[key] = true
		if entry, err := vmSavedInventories.read(folder); err == nil {
			out = append(out, entry)
		}
	}
	return out
}

// vmSourceFolderAllowed is true when folder is one of the saved folders the
// source list offered, so opening a source by its folder never reads a
// folder the page made up.
func vmSourceFolderAllowed(folder string, saved []vmSavedInventory) bool {
	clean := vmSourceFolderKey(folder)
	if clean == "" || clean == "." {
		return false
	}
	for _, s := range saved {
		if vmSourceFolderKey(s.Folder) == clean {
			return true
		}
	}
	return false
}

func vmSourceFolderKey(folder string) string {
	return strings.ToLower(strings.TrimRight(filepath.Clean(strings.TrimSpace(folder)), `\/`))
}
