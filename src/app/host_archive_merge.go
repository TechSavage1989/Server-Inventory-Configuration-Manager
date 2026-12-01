package main

// One machine, one row (2026-12-01, owner on 3.4.9: HV-HOST01 was listed as
// "192.168.120.32" and "HV-HOST01", the ESXi host .34 as "VMHOST003" and
// "192.168.120.34", and the cluster address 192.168.120.45 as a Hyper-V
// host). A host read by its address, by its name, through vCenter and
// directly, or through a cluster's address gets one record per server it was
// read through. The list keeps every record on disk but shows the records of
// one machine as one row: the same platform and the same serial number, BIOS
// UUID, physical adapter MAC address or full DNS name. An ESXi host rebuilt
// as Hyper-V shares its serial with the Hyper-V host but is a different
// platform, so it keeps its own row. Clusters are one row per platform and
// name (and datacenter for vSphere, when their hosts are the same machines).

import (
	"net"
	"sort"
	"strings"
	"time"
)

// hostArchiveAlias is another record of the same machine.
type hostArchiveAlias struct {
	Key        string    `json:"key"`
	Name       string    `json:"name"`
	Server     string    `json:"server"`
	ServerType string    `json:"serverType,omitempty"`
	Status     string    `json:"status"`
	LastSeen   time.Time `json:"lastSeen"`
}

// hostArchiveJunkSerials are serial numbers firmware reports when none was
// set; they never identify a machine.
var hostArchiveJunkSerials = map[string]bool{
	"": true, "0": true, "none": true, "n/a": true, "na": true, "default string": true, "to be filled by o.e.m.": true,
	"system serial number": true, "not specified": true, "not applicable": true, "0123456789": true, "123456789": true,
	"chassis serial number": true, "invalid": true, "unknown": true,
}

func hostArchiveIsAddress(name string) bool {
	return net.ParseIP(strings.Trim(strings.TrimSpace(name), "[]")) != nil
}

// hostArchiveFullName is a full DNS name (host.domain), lower case, or ""
// for an address or a name without its domain. A short name alone never
// joins two records: an MSP reads many customers whose hosts share names.
func hostArchiveFullName(name, domain string) string {
	name = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(name)), ".")
	domain = strings.Trim(strings.ToLower(strings.TrimSpace(domain)), ".")
	if name == "" || hostArchiveIsAddress(name) {
		return ""
	}
	if !strings.Contains(name, ".") {
		if domain == "" {
			return ""
		}
		name += "." + domain
	}
	return name
}

// hostArchiveIdentities are the facts that name one physical machine.
func hostArchiveIdentities(record hostArchiveRecord) []string {
	out := []string{}
	add := func(kind, value string) {
		value = strings.ToLower(strings.TrimSpace(value))
		if value != "" {
			out = append(out, record.Platform+"|"+kind+"|"+value)
		}
	}
	add("name", hostArchiveFullName(record.Name, ""))
	host := record.Host
	if host == nil || host.Details == nil {
		return out
	}
	d := host.Details
	if serial := strings.ToLower(strings.TrimSpace(d.SerialNumber)); !hostArchiveJunkSerials[serial] && len(serial) >= 4 && strings.Trim(serial, "0f-") != "" {
		add("serial", serial)
	}
	if uuid := strings.ToLower(strings.Trim(strings.TrimSpace(d.UUID), "{}")); uuid != "" && strings.Trim(uuid, "0f-") != "" {
		add("uuid", uuid)
	}
	add("name", hostArchiveFullName(d.HostName, d.Domain))
	for _, nic := range d.PhysicalNICs {
		mac := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(nic.MAC, "-", ":"), ".", ""))
		if len(mac) >= 12 && strings.Trim(mac, "0:f") != "" {
			add("mac", mac)
		}
	}
	return out
}

// hostArchiveGroups puts the records of one machine (or one cluster)
// together. Each group lists record indexes; the first is the record the row
// shows: a record named by computer name rather than address, then the
// newest.
func hostArchiveGroups(records []hostArchiveRecord) [][]int {
	parent := make([]int, len(records))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	union := func(a, b int) {
		if ra, rb := find(a), find(b); ra != rb {
			parent[rb] = ra
		}
	}
	seen := map[string]int{}
	for i, record := range records {
		if record.Kind != hostArchiveHost {
			continue
		}
		for _, id := range hostArchiveIdentities(record) {
			if j, ok := seen[id]; ok {
				union(j, i)
			} else {
				seen[id] = i
			}
		}
	}
	// Clusters: one per platform and name; vSphere also needs the same
	// datacenter and a host in common, because vCenters often share names
	// such as "Cluster".
	hostGroup := map[string]int{}
	for i, record := range records {
		if record.Kind == hostArchiveHost {
			hostGroup[strings.ToLower(record.Platform+"|"+record.Server+"|"+record.Name)] = i
		}
	}
	memberRoots := func(record hostArchiveRecord) map[int]bool {
		roots := map[int]bool{}
		for _, member := range record.Members {
			if i, ok := hostGroup[strings.ToLower(record.Platform+"|"+record.Server+"|"+member)]; ok {
				roots[find(i)] = true
			}
		}
		return roots
	}
	for i := range records {
		if records[i].Kind != hostArchiveCluster {
			continue
		}
		for j := 0; j < i; j++ {
			a, b := records[i], records[j]
			if b.Kind != hostArchiveCluster || a.Platform != b.Platform || !strings.EqualFold(strings.TrimSpace(a.Name), strings.TrimSpace(b.Name)) {
				continue
			}
			same := a.Platform == hostArchiveHyperV
			if !same && strings.EqualFold(a.Datacenter, b.Datacenter) {
				ra, rb := memberRoots(a), memberRoots(b)
				for root := range ra {
					if rb[root] {
						same = true
						break
					}
				}
			}
			if same {
				union(j, i)
			}
		}
	}
	byRoot := map[int][]int{}
	order := []int{}
	for i := range records {
		root := find(i)
		if _, ok := byRoot[root]; !ok {
			order = append(order, root)
		}
		byRoot[root] = append(byRoot[root], i)
	}
	out := make([][]int, 0, len(order))
	for _, root := range order {
		group := byRoot[root]
		sort.SliceStable(group, func(x, y int) bool {
			a, b := records[group[x]], records[group[y]]
			if aIP, bIP := hostArchiveIsAddress(a.Name), hostArchiveIsAddress(b.Name); aIP != bIP {
				return !aIP
			}
			return a.LastSeen.After(b.LastSeen)
		})
		out = append(out, group)
	}
	return out
}

// hostArchiveEvidence is when a record's status was last known: when it was
// seen, or for a removed record the read that no longer listed it.
func hostArchiveEvidence(s hostArchiveSummary) time.Time {
	if s.Status == hostArchiveRemoved && s.ServerRead.After(s.LastSeen) {
		return s.ServerRead
	}
	return s.LastSeen
}

// hostArchiveMergeSummaries makes one row of a group's summaries (the first
// is the row's record): the status is the one known last, a present record
// winning a tie; facts the row's record lacks come from the others.
func hostArchiveMergeSummaries(group []hostArchiveSummary) hostArchiveSummary {
	row := group[0]
	if len(group) == 1 {
		return row
	}
	latest := group[0]
	for _, s := range group[1:] {
		e, l := hostArchiveEvidence(s), hostArchiveEvidence(latest)
		if e.After(l) || (e.Equal(l) && s.Status == hostArchivePresent && latest.Status != hostArchivePresent) {
			latest = s
		}
	}
	row.Status, row.Why, row.ServerRead = latest.Status, latest.Why, latest.ServerRead
	for _, s := range group[1:] {
		if s.LastSeen.After(row.LastSeen) {
			row.LastSeen = s.LastSeen
		}
		if !s.FirstSeen.IsZero() && (row.FirstSeen.IsZero() || s.FirstSeen.Before(row.FirstSeen)) {
			row.FirstSeen = s.FirstSeen
		}
		fill := func(dst *string, src string) {
			if strings.TrimSpace(*dst) == "" {
				*dst = src
			}
		}
		fill(&row.Cluster, s.Cluster)
		fill(&row.Datacenter, s.Datacenter)
		fill(&row.ManagementIP, s.ManagementIP)
		fill(&row.Model, s.Model)
		fill(&row.Serial, s.Serial)
		fill(&row.Version, s.Version)
		fill(&row.CPU, s.CPU)
		fill(&row.HostName, s.HostName)
		if row.MemoryBytes == 0 {
			row.MemoryBytes = s.MemoryBytes
		}
		if len(row.MACs) == 0 && len(s.MACs) > 0 {
			row.NICs, row.MACs, row.NICsRead = s.NICs, s.MACs, s.NICsRead
		}
		if len(row.VLANs) == 0 {
			row.VLANs = s.VLANs
		}
		row.Buildable = row.Buildable || s.Buildable
		row.Also = append(row.Also, hostArchiveAlias{Key: s.Key, Name: s.Name, Server: s.Server, ServerType: s.ServerType, Status: s.Status, LastSeen: s.LastSeen})
	}
	return row
}

// hostArchiveGroupKeys returns the keys of every record shown in the same
// row as key (key first), or just key when it is not recorded.
func hostArchiveGroupKeys(records []hostArchiveRecord, key string) []string {
	key = strings.ToLower(strings.TrimSpace(key))
	for _, group := range hostArchiveGroups(records) {
		for _, index := range group {
			if records[index].Key != key {
				continue
			}
			keys := []string{key}
			for _, other := range group {
				if records[other].Key != key {
					keys = append(keys, records[other].Key)
				}
			}
			return keys
		}
	}
	return []string{key}
}
