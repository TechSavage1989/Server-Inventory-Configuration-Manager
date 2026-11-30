package main

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"sync"
	"time"
)

// Live utilization of a Hyper-V host or cluster (rule 92). A watch runs
// Watch-HyperVPerformance.ps1 while the page shows a Utilization tab: the
// script keeps its CIM sessions open and writes one sample every
// hvPerfInterval, so each sample costs a handful of read-only CIM queries
// per node. The watch keeps a short history for the sparklines and stops by
// itself hvPerfIdleStop after the page stopped asking, so nothing polls a
// host that nobody is looking at.

const (
	hvPerfInterval = 10 * time.Second
	hvPerfHistory  = 90 // 15 minutes at 10 seconds
	// hvPerfIdleStop keeps the watch going a while after the page left, so
	// coming back to the tab shows figures at once.
	hvPerfIdleStop   = 5 * time.Minute
	hvPerfRetryAfter = 30 * time.Second
	hvPerfLinePrefix = "SIMM-PERF "
	hvPerfMaxVMs     = 2000
)

type hvPerfAdapter struct {
	Name    string  `json:"name"`
	RxBps   float64 `json:"rxBps"`
	TxBps   float64 `json:"txBps"`
	LinkBps float64 `json:"linkBps"`
}

type hvPerfVolume struct {
	Path       string  `json:"path"`
	Label      string  `json:"label"`
	FileSystem string  `json:"fileSystem"`
	Capacity   float64 `json:"capacity"`
	Free       float64 `json:"free"`
	CSV        bool    `json:"csv"`
	Host       string  `json:"host"`
	// vSphere datastores (vcperf.go): the datacenter, the hosts that mount
	// it and the space its VMs could grow into.
	Datacenter   string   `json:"datacenter,omitempty"`
	HostNames    []string `json:"hostNames,omitempty"`
	Provisioned  float64  `json:"provisioned,omitempty"`
	Inaccessible bool     `json:"inaccessible,omitempty"`
}

type hvPerfVM struct {
	ID                     string  `json:"id"`
	Name                   string  `json:"name"`
	Host                   string  `json:"host"`
	State                  string  `json:"state"`
	VCPUs                  int     `json:"vcpus"`
	CPUPercent             float64 `json:"cpuPercent"`
	MemoryMB               float64 `json:"memoryMB"`
	MemoryAvailablePercent float64 `json:"memoryAvailablePercent"`
	UptimeSeconds          int64   `json:"uptimeSeconds"`
	Heartbeat              string  `json:"heartbeat"`
	// vSphere VMs (vcperf.go): active guest memory, CPU ready time and the
	// VM's network and disk rates.
	ActiveMB     float64 `json:"activeMB,omitempty"`
	ReadyPercent float64 `json:"readyPercent,omitempty"`
	NetBps       float64 `json:"netBps,omitempty"`
	DiskBps      float64 `json:"diskBps,omitempty"`
	RatesRead    bool    `json:"ratesRead,omitempty"`
}

type hvPerfHost struct {
	Name              string          `json:"name"`
	State             string          `json:"state"`
	Error             string          `json:"error"`
	Model             string          `json:"model"`
	OSName            string          `json:"osName"`
	BootTime          string          `json:"bootTime"`
	CPUSource         string          `json:"cpuSource"`
	LogicalProcessors int             `json:"logicalProcessors"`
	CPUPercent        float64         `json:"cpuPercent"`
	MemoryTotal       float64         `json:"memoryTotal"`
	MemoryFree        float64         `json:"memoryFree"`
	NetRxBps          float64         `json:"netRxBps"`
	NetTxBps          float64         `json:"netTxBps"`
	NetLinkBps        float64         `json:"netLinkBps"`
	DiskReadBps       float64         `json:"diskReadBps"`
	DiskWriteBps      float64         `json:"diskWriteBps"`
	Adapters          []hvPerfAdapter `json:"adapters"`
	Volumes           []hvPerfVolume  `json:"volumes,omitempty"`
	VMs               []hvPerfVM      `json:"vms,omitempty"`
	HyperVMissing     bool            `json:"hyperVMissing"`
	VMError           string          `json:"vmError"`
	// vSphere hosts (vcperf.go).
	Cluster     string  `json:"cluster,omitempty"`
	Datacenter  string  `json:"datacenter,omitempty"`
	CPUUsedMhz  float64 `json:"cpuUsedMhz,omitempty"`
	CPUTotalMhz float64 `json:"cpuTotalMhz,omitempty"`
	RatesRead   bool    `json:"ratesRead,omitempty"`
	// Filled by the watch for the page.
	VMsRunning int     `json:"vmsRunning"`
	VMsTotal   int     `json:"vmsTotal"`
	VMMemoryMB float64 `json:"vmMemoryMB"`
}

type hvPerfSample struct {
	At    time.Time `json:"at"`
	Entry string    `json:"entry"`
	// EntryHost is the computer name the entry host answers to; a host
	// typed by address is listed under it.
	EntryHost string       `json:"entryHost"`
	Cluster   string       `json:"cluster"`
	Sample    int          `json:"sample"`
	Volumes   bool         `json:"volumes"`
	Hosts     []hvPerfHost `json:"hosts"`
	Warnings  []string     `json:"warnings"`
	Fatal     string       `json:"fatal"`
	// Datastores are a vSphere sample's datastores, each listed once
	// (vcperf.go); a Hyper-V sample lists volumes per host instead.
	Datastores []hvPerfVolume `json:"datastores,omitempty"`
	// Partial is a first reading still being taken: the hosts read so
	// far (Hyper-V) or the quick statistics before the real-time counters
	// (vSphere). It is shown but kept out of the history.
	Partial bool `json:"partial,omitempty"`
	// ProgressOnly lines carry only Progress: what the first reading is
	// doing now.
	ProgressOnly bool            `json:"progressOnly,omitempty"`
	Progress     *hvPerfProgress `json:"progress,omitempty"`
}

// hvPerfProgress is the step the first reading is on, for the page's
// progress bar: connect, cluster, nodes (Done of Total), signin, counters,
// inventory or rates.
type hvPerfProgress struct {
	Step  string `json:"step"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

// parseHVPerfLine reads one "SIMM-PERF <json>" line; ok is false for any
// other line (a log line).
func parseHVPerfLine(line string) (hvPerfSample, bool, error) {
	if !strings.HasPrefix(line, hvPerfLinePrefix) {
		return hvPerfSample{}, false, nil
	}
	var sample hvPerfSample
	if err := json.Unmarshal([]byte(strings.TrimPrefix(line, hvPerfLinePrefix)), &sample); err != nil {
		return hvPerfSample{}, true, err
	}
	for index := range sample.Hosts {
		host := &sample.Hosts[index]
		host.CPUPercent = hvPerfClamp(host.CPUPercent)
		if len(host.VMs) > hvPerfMaxVMs {
			host.VMs = host.VMs[:hvPerfMaxVMs]
		}
		for v := range host.VMs {
			host.VMs[v].CPUPercent = hvPerfClamp(host.VMs[v].CPUPercent)
			if host.VMs[v].Host == "" {
				host.VMs[v].Host = host.Name
			}
		}
		for v := range host.Volumes {
			host.Volumes[v].Host = host.Name
		}
	}
	return sample, true, nil
}

func hvPerfClamp(value float64) float64 {
	if value < 0 || value != value {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}

// hvPerfTotals are the cluster's (or the one host's) figures.
type hvPerfTotals struct {
	CPUPercent      float64 `json:"cpuPercent"`
	MemoryUsed      float64 `json:"memoryUsed"`
	MemoryTotal     float64 `json:"memoryTotal"`
	NetBps          float64 `json:"netBps"`
	NetRxBps        float64 `json:"netRxBps"`
	NetTxBps        float64 `json:"netTxBps"`
	NetLinkBps      float64 `json:"netLinkBps"`
	DiskReadBps     float64 `json:"diskReadBps"`
	DiskWriteBps    float64 `json:"diskWriteBps"`
	StorageCapacity float64 `json:"storageCapacity"`
	StorageFree     float64 `json:"storageFree"`
	StorageKind     string  `json:"storageKind"`
	HostsUp         int     `json:"hostsUp"`
	Hosts           int     `json:"hosts"`
	VMsRunning      int     `json:"vmsRunning"`
	VMs             int     `json:"vms"`
	VCPUsRunning    int     `json:"vcpusRunning"`
	Processors      int     `json:"processors"`
}

// hvPerfSummarize works out the totals, VMs and volumes of a sample.
// volumes are the last volume readings (volumes are read every sixth
// sample).
func hvPerfSummarize(sample hvPerfSample, volumes []hvPerfVolume) (hvPerfTotals, []hvPerfVM, []hvPerfVolume) {
	totals := hvPerfTotals{Hosts: len(sample.Hosts)}
	vms := []hvPerfVM{}
	seen := map[string]bool{}
	weighted, weight := 0.0, 0
	for index := range sample.Hosts {
		host := &sample.Hosts[index]
		host.VMsRunning, host.VMsTotal, host.VMMemoryMB = 0, 0, 0
		for _, vm := range host.VMs {
			host.VMsTotal++
			if vm.State == "running" {
				host.VMsRunning++
				host.VMMemoryMB += vm.MemoryMB
			}
			if seen[vm.ID] {
				continue
			}
			seen[vm.ID] = true
			vms = append(vms, vm)
			totals.VMs++
			if vm.State == "running" {
				totals.VMsRunning++
				totals.VCPUsRunning += vm.VCPUs
			}
		}
		if host.State != "up" && host.State != "paused" && host.State != "joining" && host.State != "maintenance" {
			continue
		}
		if host.Error != "" {
			continue
		}
		totals.HostsUp++
		processors := host.LogicalProcessors
		if processors < 1 {
			processors = 1
		}
		totals.Processors += host.LogicalProcessors
		weighted += host.CPUPercent * float64(processors)
		weight += processors
		if host.MemoryTotal > 0 {
			totals.MemoryTotal += host.MemoryTotal
			used := host.MemoryTotal - host.MemoryFree
			if used < 0 {
				used = 0
			}
			totals.MemoryUsed += used
		}
		totals.NetRxBps += host.NetRxBps
		totals.NetTxBps += host.NetTxBps
		totals.NetLinkBps += host.NetLinkBps
		totals.DiskReadBps += host.DiskReadBps
		totals.DiskWriteBps += host.DiskWriteBps
	}
	if weight > 0 {
		totals.CPUPercent = weighted / float64(weight)
	}
	totals.NetBps = totals.NetRxBps + totals.NetTxBps
	// A CSV is the same volume on every node: count it once.
	list := []hvPerfVolume{}
	csvSeen := map[string]bool{}
	for _, volume := range volumes {
		if volume.CSV {
			key := strings.ToLower(volume.Path)
			if csvSeen[key] {
				continue
			}
			csvSeen[key] = true
		}
		list = append(list, volume)
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].CSV != list[j].CSV {
			return list[i].CSV
		}
		if !strings.EqualFold(list[i].Host, list[j].Host) {
			return strings.ToLower(list[i].Host) < strings.ToLower(list[j].Host)
		}
		return strings.ToLower(list[i].Path) < strings.ToLower(list[j].Path)
	})
	hasCSV := len(csvSeen) > 0
	totals.StorageKind = "volumes"
	if hasCSV {
		totals.StorageKind = "csv"
	}
	for _, volume := range list {
		if hasCSV && !volume.CSV {
			continue
		}
		totals.StorageCapacity += volume.Capacity
		totals.StorageFree += volume.Free
	}
	sort.SliceStable(vms, func(i, j int) bool {
		ri, rj := vms[i].State == "running", vms[j].State == "running"
		if ri != rj {
			return ri
		}
		if vms[i].CPUPercent != vms[j].CPUPercent {
			return vms[i].CPUPercent > vms[j].CPUPercent
		}
		return strings.ToLower(vms[i].Name) < strings.ToLower(vms[j].Name)
	})
	return totals, vms, list
}

// hvPerfAccount is the optional account the watch reads with; empty uses
// the Windows account running the application.
type hvPerfAccount struct {
	User     string
	Password string
}

// hvPerfRunner runs the watch script for host until ctx ends, passing each
// output line to emit.
type hvPerfRunner func(ctx context.Context, host string, account hvPerfAccount, emit func(string)) error

type hvPerfView struct {
	OK      bool   `json:"ok"`
	Host    string `json:"host"`
	Status  string `json:"status"`
	Error   string `json:"error"`
	Account string `json:"account"`
	Cluster string `json:"cluster"`
	// EntryHost is Host's own computer name, which the hosts, VMs and
	// volumes are listed under when Host was typed as an address.
	EntryHost string               `json:"entryHost"`
	Interval  int                  `json:"interval"`
	At        *time.Time           `json:"at"`
	Warming   bool                 `json:"warming"`
	Totals    hvPerfTotals         `json:"totals"`
	Hosts     []hvPerfHost         `json:"hosts"`
	VMs       []hvPerfVM           `json:"vms"`
	Volumes   []hvPerfVolume       `json:"volumes"`
	Times     []int64              `json:"times"`
	History   map[string][]float64 `json:"history"`
	Warnings  []string             `json:"warnings"`
	// Partial says the figures shown are a first reading still being
	// taken; Progress and StartedAt say how far it is, until the first
	// whole reading arrives.
	Partial   bool            `json:"partial"`
	Progress  *hvPerfProgress `json:"progress,omitempty"`
	StartedAt *time.Time      `json:"startedAt,omitempty"`
}

// hvPerfWatch is the one live watch of the application.
type hvPerfWatch struct {
	mu         sync.Mutex
	run        hvPerfRunner
	interval   time.Duration
	now        func() time.Time
	host       string
	account    hvPerfAccount
	status     string
	err        string
	failedAt   time.Time
	lastPoll   time.Time
	latest     *hvPerfSample
	progress   *hvPerfProgress
	startedAt  time.Time
	whole      bool
	volumes    []hvPerfVolume
	times      []time.Time
	history    map[string][]float64
	cancel     context.CancelFunc
	generation int
}

func newHVPerfWatch(run hvPerfRunner) *hvPerfWatch {
	return &hvPerfWatch{run: run, interval: hvPerfInterval, now: time.Now, history: map[string][]float64{}}
}

func hvPerfSameHost(a, b string) bool {
	if strings.EqualFold(a, b) {
		return true
	}
	short := func(s string) string {
		if strings.Trim(s, "0123456789.") == "" {
			return s
		}
		return strings.SplitN(s, ".", 2)[0]
	}
	return strings.EqualFold(short(a), short(b))
}

// Poll is what the page calls every few seconds: it keeps the watch of
// host running (starting it, or starting it again after a failure) and
// returns what it has.
func (w *hvPerfWatch) Poll(host string) hvPerfView {
	w.mu.Lock()
	defer w.mu.Unlock()
	now := w.now()
	w.lastPoll = now
	if !hvPerfSameHost(w.host, host) {
		w.stopLocked()
		w.resetLocked(host)
	}
	switch {
	case w.cancel == nil && (w.status != "failed" || now.Sub(w.failedAt) >= hvPerfRetryAfter):
		w.startLocked()
	}
	return w.viewLocked()
}

// SetAccount reads host with another account from now on (held in memory
// only); an empty user goes back to the Windows sign-in.
func (w *hvPerfWatch) SetAccount(host string, account hvPerfAccount) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stopLocked()
	if !hvPerfSameHost(w.host, host) {
		w.resetLocked(host)
	}
	w.account = account
	w.status, w.err, w.failedAt = "", "", time.Time{}
	w.lastPoll = w.now()
	w.startLocked()
}

// Account is the user name the watch reads with ("" for the Windows sign-in).
func (w *hvPerfWatch) Account() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.account.User
}

// StopIfIdle stops the watch when the page has not asked for a while.
func (w *hvPerfWatch) StopIfIdle() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.cancel != nil && w.now().Sub(w.lastPoll) >= hvPerfIdleStop {
		w.stopLocked()
		w.status = "stopped"
		return true
	}
	return false
}

// Stop ends the watch (application closing).
func (w *hvPerfWatch) Stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stopLocked()
}

func (w *hvPerfWatch) resetLocked(host string) {
	w.host = host
	w.status, w.err, w.failedAt = "", "", time.Time{}
	w.latest, w.volumes, w.times = nil, nil, nil
	w.progress, w.whole = nil, false
	w.history = map[string][]float64{}
	w.account = hvPerfAccount{}
}

func (w *hvPerfWatch) stopLocked() {
	if w.cancel != nil {
		w.cancel()
		w.cancel = nil
	}
	w.generation++
}

func (w *hvPerfWatch) startLocked() {
	if w.run == nil {
		w.status, w.err = "failed", "Live utilization is read on Windows only."
		w.failedAt = w.now()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	w.cancel = cancel
	w.generation++
	generation, host, account := w.generation, w.host, w.account
	if w.latest == nil {
		w.status = "starting"
	} else {
		w.status = "live"
	}
	w.err = ""
	w.progress, w.startedAt = nil, w.now()
	go func() {
		err := w.run(ctx, host, account, func(line string) { w.consume(generation, line) })
		account.Password = ""
		w.mu.Lock()
		defer w.mu.Unlock()
		if generation != w.generation {
			return
		}
		stopped := ctx.Err() != nil
		w.cancel = nil
		cancel()
		if stopped {
			return
		}
		if err == nil {
			// The script stops by itself after a while; the next poll
			// starts it again.
			if w.status != "failed" {
				w.status = "stopped"
			}
			return
		}
		w.status, w.err, w.failedAt = "failed", err.Error(), w.now()
	}()
}

func (w *hvPerfWatch) consume(generation int, line string) {
	sample, ok, err := parseHVPerfLine(line)
	if !ok {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if generation != w.generation {
		return
	}
	if err != nil {
		return
	}
	if sample.ProgressOnly {
		if sample.Progress != nil {
			progress := *sample.Progress
			w.progress = &progress
		}
		return
	}
	if sample.Fatal != "" {
		w.status, w.err, w.failedAt = "failed", sample.Fatal, w.now()
		return
	}
	if sample.At.IsZero() {
		sample.At = w.now()
	}
	if sample.Volumes {
		volumes := []hvPerfVolume{}
		for _, host := range sample.Hosts {
			volumes = append(volumes, host.Volumes...)
		}
		w.volumes = append(volumes, sample.Datastores...)
	}
	if sample.Partial {
		// A first reading still being taken: show it, keep the progress,
		// and add nothing to the history. A whole reading already shown
		// is never replaced by a partial one.
		if !w.whole {
			w.latest = &sample
		}
		return
	}
	totals, vms, _ := hvPerfSummarize(sample, w.volumes)
	w.latest = &sample
	w.whole = true
	w.progress = nil
	w.status = "live"
	w.err = ""
	// The first sample's rate counters are often zero: keep it out of
	// the history.
	if sample.Sample == 0 {
		return
	}
	points := map[string]float64{
		"total:cpu":  totals.CPUPercent,
		"total:mem":  hvPerfPercent(totals.MemoryUsed, totals.MemoryTotal),
		"total:net":  totals.NetBps,
		"total:disk": totals.DiskReadBps + totals.DiskWriteBps,
	}
	for _, host := range sample.Hosts {
		if host.Error != "" {
			continue
		}
		key := "host:" + strings.ToUpper(host.Name) + ":"
		points[key+"cpu"] = host.CPUPercent
		points[key+"mem"] = hvPerfPercent(host.MemoryTotal-host.MemoryFree, host.MemoryTotal)
		points[key+"net"] = host.NetRxBps + host.NetTxBps
		points[key+"disk"] = host.DiskReadBps + host.DiskWriteBps
	}
	for key, group := range hvPerfGroups(sample.Hosts) {
		points[key+"cpu"] = group.CPUPercent
		points[key+"mem"] = hvPerfPercent(group.MemoryUsed, group.MemoryTotal)
		points[key+"net"] = group.NetBps
		points[key+"disk"] = group.DiskReadBps + group.DiskWriteBps
	}
	for _, vm := range vms {
		if vm.State != "running" {
			continue
		}
		points["vm:"+strings.ToUpper(vm.ID)+":cpu"] = vm.CPUPercent
		points["vm:"+strings.ToUpper(vm.ID)+":mem"] = vm.MemoryMB
	}
	for _, volume := range w.volumes {
		if volume.Datacenter != "" && volume.Capacity > 0 {
			points[hvPerfDatastoreKey(volume.Datacenter, volume.Path)+"used"] = hvPerfPercent(volume.Capacity-volume.Free, volume.Capacity)
		}
	}
	w.addPointsLocked(sample.At, points)
}

func hvPerfPercent(part, whole float64) float64 {
	if whole <= 0 {
		return 0
	}
	return hvPerfClamp(part * 100 / whole)
}

// addPointsLocked adds one point per series; a series missing from this
// sample gets -1 (no reading), and history keeps hvPerfHistory points.
func (w *hvPerfWatch) addPointsLocked(at time.Time, points map[string]float64) {
	w.times = append(w.times, at)
	length := len(w.times)
	for key, value := range points {
		series := w.history[key]
		for len(series) < length-1 {
			series = append(series, -1)
		}
		w.history[key] = append(series, value)
	}
	for key, series := range w.history {
		if len(series) < length {
			w.history[key] = append(series, -1)
		}
	}
	if length > hvPerfHistory {
		cut := length - hvPerfHistory
		w.times = append([]time.Time{}, w.times[cut:]...)
		for key, series := range w.history {
			trimmed := append([]float64{}, series[cut:]...)
			empty := true
			for _, value := range trimmed {
				if value >= 0 {
					empty = false
					break
				}
			}
			if empty {
				delete(w.history, key)
				continue
			}
			w.history[key] = trimmed
		}
	}
}

func (w *hvPerfWatch) viewLocked() hvPerfView {
	view := hvPerfView{OK: true, Host: w.host, Status: w.status, Error: w.err, Account: w.account.User, Interval: int(w.interval / time.Second),
		Hosts: []hvPerfHost{}, VMs: []hvPerfVM{}, Volumes: []hvPerfVolume{}, Times: []int64{}, History: map[string][]float64{}, Warnings: []string{}}
	if w.latest != nil {
		sample := *w.latest
		sample.Hosts = append([]hvPerfHost{}, sample.Hosts...)
		totals, vms, volumes := hvPerfSummarize(sample, w.volumes)
		at := sample.At
		view.EntryHost = sample.EntryHost
		view.At, view.Cluster, view.Totals, view.VMs, view.Volumes = &at, sample.Cluster, totals, vms, volumes
		view.Warming = len(w.times) == 0
		for _, host := range sample.Hosts {
			host.VMs, host.Volumes = nil, nil
			view.Hosts = append(view.Hosts, host)
			if host.HyperVMissing {
				view.Warnings = append(view.Warnings, "Hyper-V is not installed on "+host.Name+", so it shows no VMs.")
			}
			if host.VMError != "" {
				view.Warnings = append(view.Warnings, "The VMs of "+host.Name+" could not be read: "+host.VMError)
			}
		}
		view.Warnings = append(view.Warnings, sample.Warnings...)
		view.Partial = sample.Partial
	}
	if !w.whole && w.status != "failed" && w.status != "stopped" && !w.startedAt.IsZero() {
		started := w.startedAt
		view.StartedAt = &started
		if w.progress != nil {
			progress := *w.progress
			view.Progress = &progress
		}
	}
	for _, at := range w.times {
		view.Times = append(view.Times, at.UnixMilli())
	}
	for key, series := range w.history {
		view.History[key] = append([]float64{}, series...)
	}
	return view
}

// hvPerfGroups adds up the hosts of each vSphere cluster ("cluster:<NAME>:")
// and datacenter ("dc:<NAME>:") for their history; Hyper-V hosts carry
// neither, so a Hyper-V sample has no groups.
func hvPerfGroups(hosts []hvPerfHost) map[string]hvPerfTotals {
	members := map[string][]hvPerfHost{}
	for _, host := range hosts {
		if host.Cluster != "" {
			key := "cluster:" + strings.ToUpper(host.Datacenter+"/"+host.Cluster) + ":"
			members[key] = append(members[key], host)
		}
		if host.Datacenter != "" {
			key := "dc:" + strings.ToUpper(host.Datacenter) + ":"
			members[key] = append(members[key], host)
		}
	}
	out := map[string]hvPerfTotals{}
	for key, list := range members {
		totals, _, _ := hvPerfSummarize(hvPerfSample{Hosts: list}, nil)
		out[key] = totals
	}
	return out
}

// hvPerfDatastoreKey is the history key prefix of a vSphere datastore.
func hvPerfDatastoreKey(datacenter, name string) string {
	return "ds:" + strings.ToUpper(datacenter+"/"+name) + ":"
}
