//go:build windows

package main

// The failover cluster this computer belongs to, read with the
// FailoverClusters module here (read only). A migration plan run on a
// cluster node creates its VMs on this computer by default, but a VM whose
// copies sit on a Cluster Shared Volume can start on any node, so placement
// reads every Up node (movebatch_place_windows.go) and the new VM may be
// created on another one through PowerShell remoting with this computer's
// own Windows account (one hop; no account is passed on). Steps that later
// reach that VM (fix-up, checkpoints, roll back, clean-up) accept a node of
// this cluster as its host (guestCheckHostLocked) without a connection made
// in Move VMs.

import (
	"encoding/json"
	"strings"
	"sync"
	"time"
)

const localClusterPrefix = "SIMM-LOCALCLUSTER "

// localClusterEvery is how long a reading is used before it is read again.
const localClusterEvery = 10 * time.Minute

type localClusterInfo struct {
	Cluster string         `json:"cluster"`
	Nodes   []hvRemoteNode `json:"nodes"`
	CSVs    []string       `json:"csvs"`
	Error   string         `json:"error"`
}

var localClusterCache struct {
	mu   sync.Mutex
	read time.Time
	info localClusterInfo
}

func localClusterScript() string {
	return `$ErrorActionPreference = 'Stop'
$r = @{ cluster = ''; nodes = @(); csvs = @(); error = '' }
try {
    if (-not (Get-Module -ListAvailable -Name FailoverClusters)) { throw 'not a cluster node' }
    Import-Module FailoverClusters -ErrorAction Stop
    $c = FailoverClusters\Get-Cluster -ErrorAction Stop
    $r.cluster = [string]$c.Name
    $r.nodes = @(FailoverClusters\Get-ClusterNode -ErrorAction Stop | ForEach-Object { @{ name = [string]$_.Name; state = [string]$_.State } })
    try {
        $r.csvs = @(FailoverClusters\Get-ClusterSharedVolume -ErrorAction Stop | ForEach-Object { foreach ($i in @($_.SharedVolumeInfo)) { [string]$i.FriendlyVolumeName } })
    } catch { }
} catch { $r.error = [string]$_.Exception.Message }
[Console]::Out.WriteLine('` + localClusterPrefix + `' + ($r | ConvertTo-Json -Compress -Depth 4))
`
}

// localCluster returns this computer's cluster, read at most every
// localClusterEvery. It is empty when this computer is not a cluster node.
func (a *application) localCluster() localClusterInfo {
	localClusterCache.mu.Lock()
	defer localClusterCache.mu.Unlock()
	if !localClusterCache.read.IsZero() && time.Since(localClusterCache.read) < localClusterEvery {
		return localClusterCache.info
	}
	info := localClusterInfo{}
	if vmHyperVHere() {
		out, _ := vmRunPowerShell(localClusterScript())
		info = localClusterParse(strings.Split(out, "\n"))
	}
	localClusterCache.read, localClusterCache.info = time.Now(), info
	return info
}

// localClusterKnown is the last reading without reading again, for callers
// that hold a.mu.
func localClusterKnown() localClusterInfo {
	localClusterCache.mu.Lock()
	defer localClusterCache.mu.Unlock()
	return localClusterCache.info
}

func localClusterParse(lines []string) localClusterInfo {
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, localClusterPrefix) {
			continue
		}
		var info localClusterInfo
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, localClusterPrefix)), &info); err != nil {
			return localClusterInfo{Error: "the cluster's answer could not be read"}
		}
		if info.Error != "" {
			info.Cluster, info.Nodes = "", nil
		}
		return info
	}
	return localClusterInfo{Error: "the cluster gave no answer"}
}

// localClusterHas reports whether host is a node of this computer's cluster.
func localClusterHas(info localClusterInfo, host string) bool {
	if info.Cluster == "" || strings.TrimSpace(host) == "" {
		return false
	}
	if mbSameNode(host, info.Cluster) {
		return true
	}
	for _, node := range info.Nodes {
		if mbSameNode(host, node.Name) {
			return true
		}
	}
	return false
}

// localClusterOnCSV reports whether path is on one of the cluster's
// Cluster Shared Volumes.
func localClusterOnCSV(info localClusterInfo, path string) bool {
	if info.Cluster == "" || path == "" {
		return false
	}
	volumes := []hvRemoteVolume{}
	for _, csv := range info.CSVs {
		volumes = append(volumes, hvRemoteVolume{Path: csv, CSV: true})
	}
	return hvRemoteOnCSV(&hvRemoteInfo{Volumes: volumes}, path)
}

// hostAccountLocked is the account a script uses on host: this computer's
// own Windows account (empty) for a node of this computer's cluster that is
// not the host connected in Move VMs, else that connection's account, as
// before. Caller holds a.mu.
func (a *application) hostAccountLocked(host string) (user, password string) {
	if info := a.hvRemote.info; info != nil {
		if mbSameNode(host, a.hvRemote.host) || mbSameNode(host, info.Computer) {
			return a.hvRemote.user, a.hvRemote.password
		}
		for _, node := range info.Nodes {
			if mbSameNode(host, node.Name) {
				return a.hvRemote.user, a.hvRemote.password
			}
		}
	}
	if localClusterHas(localClusterKnown(), host) {
		return "", ""
	}
	return a.hvRemote.user, a.hvRemote.password
}
