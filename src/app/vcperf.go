package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/vmware/govmomi/performance"
	"github.com/vmware/govmomi/view"
	"github.com/vmware/govmomi/vim25"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/types"
)

// Live utilization of a vCenter or ESXi host (rule 93). It is the vSphere
// side of rule 92: the same watch (hvPerfWatch), view and page, fed by a
// runner that signs in with the Discovery sign-in and, every
// vcPerfInterval, reads the hosts', VMs' and datastores' quick statistics
// through the property collector and the real-time network, disk and CPU
// ready counters through PerformanceManager.QueryPerf. Both only read:
// nothing on vCenter, a host or a VM is changed, and nothing is installed.

const (
	// vSphere keeps real-time statistics in 20-second samples.
	vcPerfInterval = 20 * time.Second
	vcPerfMaxRun   = 30 * time.Minute
	// vcPerfQueryBatch entities go in one QueryPerf call.
	vcPerfQueryBatch = 100
	// vcPerfMaxFailures samples in a row may fail before the runner gives
	// up (the watch starts it again 30 seconds later).
	vcPerfMaxFailures = 3
)

// The real-time counters read, all with the aggregate instance "".
var (
	vcPerfHostCounters = []string{"net.received.average", "net.transmitted.average", "disk.read.average", "disk.write.average"}
	vcPerfVMCounters   = []string{"cpu.ready.summation", "net.usage.average", "disk.usage.average"}
)

var vcPerfHostProperties = []string{"name", "parent", "summary.hardware", "summary.quickStats", "summary.config.product.fullName",
	"runtime.connectionState", "runtime.inMaintenanceMode", "runtime.powerState", "runtime.bootTime", "config.network.pnic"}

var vcPerfVMProperties = []string{"name", "config.template", "summary.runtime.powerState", "summary.runtime.host", "summary.runtime.maxCpuUsage",
	"summary.quickStats", "summary.config.numCpu", "summary.config.memorySizeMB", "guestHeartbeatStatus"}

var vcPerfDatastoreProperties = []string{"name", "summary", "host"}

// vcPerfSampler reads samples through one signed-in session.
type vcPerfSampler struct {
	client   *vim25.Client
	perf     *performance.Manager
	counters map[string]int32
	sample   int
	// counterErr is why the real-time counters cannot be read, if so.
	counterErr string
	// progress, when set, hears the step the first sample is on, and
	// partial gets the first sample's quick statistics before its
	// real-time counters are read, so the page shows figures early.
	progress func(step string)
	partial  func(hvPerfSample)
}

// The counter keys of each vCenter or ESXi host (by its instance UUID and
// address) are read once per run of the application: the full counter
// list is large, and a busy vCenter answers it slowly.
var (
	vcPerfCounterMu    sync.Mutex
	vcPerfCounterCache = map[string]map[string]int32{}
)

func (s *vcPerfSampler) cacheKey() string {
	key := s.client.ServiceContent.About.InstanceUuid
	if u := s.client.URL(); u != nil {
		key += "@" + strings.ToLower(u.Host)
	}
	return key
}

func (s *vcPerfSampler) step(name string) {
	if s.progress != nil && s.sample == 0 {
		s.progress(name)
	}
}

func newVCPerfSampler(client *vim25.Client) *vcPerfSampler {
	return &vcPerfSampler{client: client, perf: performance.NewManager(client)}
}

// vcPerfHostState maps a host's connection and maintenance state to the
// states the page knows.
func vcPerfHostState(connection types.HostSystemConnectionState, maintenance bool, power types.HostSystemPowerState) (string, string) {
	switch connection {
	case types.HostSystemConnectionStateDisconnected:
		return "down", "Disconnected from vCenter."
	case types.HostSystemConnectionStateNotResponding:
		return "down", "Not responding to vCenter."
	}
	if power == types.HostSystemPowerStateStandBy {
		return "down", "In standby."
	}
	if maintenance {
		return "maintenance", ""
	}
	return "up", ""
}

func vcPerfPowerState(state types.VirtualMachinePowerState) string {
	switch state {
	case types.VirtualMachinePowerStatePoweredOn:
		return "running"
	case types.VirtualMachinePowerStateSuspended:
		return "saved"
	case types.VirtualMachinePowerStatePoweredOff:
		return "off"
	}
	return "other"
}

func vcPerfHeartbeat(status types.ManagedEntityStatus) string {
	switch status {
	case types.ManagedEntityStatusGreen:
		return "ok"
	case types.ManagedEntityStatusYellow:
		return "degraded"
	case types.ManagedEntityStatusRed:
		return "error"
	case types.ManagedEntityStatusGray:
		return "noContact"
	}
	return ""
}

// vcPerfReadyPercent turns a cpu.ready.summation value (milliseconds of the
// sample interval that the VM's vCPUs waited for a processor, all vCPUs
// added) into the average percentage per vCPU.
func vcPerfReadyPercent(readyMs int64, intervalSeconds int32, vcpus int) float64 {
	if readyMs <= 0 || intervalSeconds <= 0 {
		return 0
	}
	if vcpus < 1 {
		vcpus = 1
	}
	return hvPerfClamp(float64(readyMs) / (float64(intervalSeconds) * 1000) * 100 / float64(vcpus))
}

// vcPerfRates are one entity's latest real-time values.
type vcPerfRates struct {
	values   map[string]int64
	interval int32
}

// vcPerfQuery is a set of entities and the counters read for them.
type vcPerfQuery struct {
	entities []types.ManagedObjectReference
	counters []string
}

// queryRates reads the latest real-time sample of each query's counters
// for its entities, hosts and VMs together, vcPerfQueryBatch entities per
// call, so a sample costs as few calls as possible. An entity without
// real-time statistics is left out; a failed call is returned as a warning
// and the rest are kept.
func (s *vcPerfSampler) queryRates(ctx context.Context, queries ...vcPerfQuery) (map[string]vcPerfRates, string) {
	out := map[string]vcPerfRates{}
	if s.counterErr != "" {
		return out, ""
	}
	names := map[int32]string{}
	all := []types.PerfQuerySpec{}
	for _, query := range queries {
		ids := []types.PerfMetricId{}
		for _, name := range query.counters {
			if key, ok := s.counters[name]; ok {
				ids = append(ids, types.PerfMetricId{CounterId: key, Instance: ""})
				names[key] = name
			}
		}
		if len(ids) == 0 {
			continue
		}
		for _, entity := range query.entities {
			all = append(all, types.PerfQuerySpec{Entity: entity, MetricId: ids, IntervalId: 20, MaxSample: 1})
		}
	}
	warning := ""
	for start := 0; start < len(all); start += vcPerfQueryBatch {
		end := start + vcPerfQueryBatch
		if end > len(all) {
			end = len(all)
		}
		specs := all[start:end]
		series, err := s.perf.Query(ctx, specs)
		if err != nil {
			warning = "Network, disk and CPU ready figures could not be read: " + err.Error()
			continue
		}
		for _, base := range series {
			metric, ok := base.(*types.PerfEntityMetric)
			if !ok || metric == nil {
				continue
			}
			rates := vcPerfRates{values: map[string]int64{}, interval: 20}
			if n := len(metric.SampleInfo); n > 0 && metric.SampleInfo[n-1].Interval > 0 {
				rates.interval = metric.SampleInfo[n-1].Interval
			}
			for _, value := range metric.Value {
				ints, ok := value.(*types.PerfMetricIntSeries)
				if !ok || len(ints.Value) == 0 {
					continue
				}
				if name, ok := names[ints.Id.CounterId]; ok && ints.Id.Instance == "" {
					latest := ints.Value[len(ints.Value)-1]
					if latest >= 0 {
						rates.values[name] = latest
					}
				}
			}
			out[metric.Entity.Value] = rates
		}
	}
	return out, warning
}

// loadCounters reads the counter keys once per server and run of the
// application (vcPerfCounterCache).
func (s *vcPerfSampler) loadCounters(ctx context.Context) {
	if s.counters != nil {
		return
	}
	key := s.cacheKey()
	vcPerfCounterMu.Lock()
	cached, ok := vcPerfCounterCache[key]
	vcPerfCounterMu.Unlock()
	if ok {
		s.counters = cached
		return
	}
	s.step("counters")
	info, err := s.perf.CounterInfoByName(ctx)
	s.counters = map[string]int32{}
	if err != nil {
		s.counterErr = "Network, disk and CPU ready figures could not be read: " + err.Error()
		return
	}
	for _, name := range append(append([]string{}, vcPerfHostCounters...), vcPerfVMCounters...) {
		if counter, ok := info[name]; ok && counter != nil {
			s.counters[name] = counter.Key
		}
	}
	vcPerfCounterMu.Lock()
	vcPerfCounterCache[key] = s.counters
	vcPerfCounterMu.Unlock()
}

// Sample reads one sample of every datacenter.
func (s *vcPerfSampler) Sample(ctx context.Context) (hvPerfSample, error) {
	s.loadCounters(ctx)
	first := s.sample == 0
	s.step("inventory")
	sample := hvPerfSample{At: time.Now().UTC(), Entry: "vSphere", Sample: s.sample, Volumes: true, Hosts: []hvPerfHost{}, Warnings: []string{}, Datastores: []hvPerfVolume{}}
	defer func() { s.sample++ }()
	if s.counterErr != "" {
		sample.Warnings = append(sample.Warnings, s.counterErr)
	}
	views := view.NewManager(s.client)
	root, err := views.CreateContainerView(ctx, s.client.ServiceContent.RootFolder, []string{"Datacenter"}, true)
	if err != nil {
		return sample, err
	}
	var datacenters []mo.Datacenter
	err = root.Retrieve(ctx, []string{"Datacenter"}, []string{"name"}, &datacenters)
	_ = root.Destroy(ctx)
	if err != nil {
		return sample, err
	}
	sort.Slice(datacenters, func(i, j int) bool { return datacenters[i].Name < datacenters[j].Name })
	hostRefs, vmRefs := []types.ManagedObjectReference{}, []types.ManagedObjectReference{}
	hostIndex, vmIndex := map[string]int{}, map[string][2]int{}
	vms := []hvPerfVM{}
	for _, datacenter := range datacenters {
		if err := s.readDatacenter(ctx, views, datacenter.Name, datacenter.Reference(), &sample, &vms, &hostRefs, &vmRefs, hostIndex, vmIndex); err != nil {
			return sample, err
		}
	}
	if first && s.partial != nil {
		// The quick statistics are already here; show them while the
		// real-time counters are read.
		early := sample
		early.Partial = true
		s.partial(early)
	}
	s.step("rates")
	all, warning := s.queryRates(ctx, vcPerfQuery{entities: hostRefs, counters: vcPerfHostCounters}, vcPerfQuery{entities: vmRefs, counters: vcPerfVMCounters})
	if warning != "" {
		sample.Warnings = append(sample.Warnings, warning)
	}
	for ref, index := range hostIndex {
		rates, ok := all[ref]
		if !ok {
			continue
		}
		host := &sample.Hosts[index]
		host.RatesRead = true
		host.NetRxBps = float64(rates.values["net.received.average"]) * 1024
		host.NetTxBps = float64(rates.values["net.transmitted.average"]) * 1024
		host.DiskReadBps = float64(rates.values["disk.read.average"]) * 1024
		host.DiskWriteBps = float64(rates.values["disk.write.average"]) * 1024
	}
	for ref, at := range vmIndex {
		rates, ok := all[ref]
		if !ok {
			continue
		}
		vm := &sample.Hosts[at[0]].VMs[at[1]]
		vm.RatesRead = true
		vm.ReadyPercent = vcPerfReadyPercent(rates.values["cpu.ready.summation"], rates.interval, vm.VCPUs)
		vm.NetBps = float64(rates.values["net.usage.average"]) * 1024
		vm.DiskBps = float64(rates.values["disk.usage.average"]) * 1024
	}
	// A VM whose host this account cannot see has no host to show it under.
	if len(vms) > 0 {
		sample.Warnings = append(sample.Warnings, fmt.Sprintf("%d VMs are on hosts this account cannot read, so they are not shown.", len(vms)))
	}
	return sample, nil
}

func (s *vcPerfSampler) readDatacenter(ctx context.Context, views *view.Manager, datacenter string, ref types.ManagedObjectReference, sample *hvPerfSample, orphans *[]hvPerfVM,
	hostRefs, vmRefs *[]types.ManagedObjectReference, hostIndex map[string]int, vmIndex map[string][2]int) error {
	container, err := views.CreateContainerView(ctx, ref, nil, true)
	if err != nil {
		return err
	}
	defer container.Destroy(ctx)
	var clusters []mo.ClusterComputeResource
	if err := container.Retrieve(ctx, []string{"ClusterComputeResource"}, []string{"name"}, &clusters); err != nil {
		return err
	}
	clusterNames := map[string]string{}
	for _, cluster := range clusters {
		clusterNames[cluster.Reference().Value] = cluster.Name
	}
	var hosts []mo.HostSystem
	if err := container.Retrieve(ctx, []string{"HostSystem"}, vcPerfHostProperties, &hosts); err != nil {
		return err
	}
	sort.Slice(hosts, func(i, j int) bool { return strings.ToLower(hosts[i].Name) < strings.ToLower(hosts[j].Name) })
	hostNames := map[string]int{}
	for _, host := range hosts {
		item := hvPerfHost{Name: host.Name, Datacenter: datacenter, CPUSource: "vSphere", Adapters: []hvPerfAdapter{}}
		if host.Parent != nil {
			item.Cluster = clusterNames[host.Parent.Value]
		}
		item.State, item.Error = vcPerfHostState(host.Runtime.ConnectionState, host.Runtime.InMaintenanceMode, host.Runtime.PowerState)
		if host.Runtime.BootTime != nil {
			item.BootTime = host.Runtime.BootTime.UTC().Format(time.RFC3339)
		}
		item.OSName = host.Summary.Config.Product.FullName
		if hardware := host.Summary.Hardware; hardware != nil {
			item.Model = strings.TrimSpace(hardware.Vendor + " " + hardware.Model)
			item.LogicalProcessors = int(hardware.NumCpuThreads)
			item.CPUTotalMhz = float64(hardware.CpuMhz) * float64(hardware.NumCpuCores)
			item.MemoryTotal = float64(hardware.MemorySize)
		}
		if item.State != "down" {
			stats := host.Summary.QuickStats
			item.CPUUsedMhz = float64(stats.OverallCpuUsage)
			item.CPUPercent = hvPerfPercent(item.CPUUsedMhz, item.CPUTotalMhz)
			if item.MemoryTotal > 0 {
				used := float64(stats.OverallMemoryUsage) * 1048576
				if used > item.MemoryTotal {
					used = item.MemoryTotal
				}
				item.MemoryFree = item.MemoryTotal - used
			}
			*hostRefs = append(*hostRefs, host.Reference())
		}
		if host.Config != nil && host.Config.Network != nil {
			for _, pnic := range host.Config.Network.Pnic {
				adapter := hvPerfAdapter{Name: pnic.Device}
				if pnic.LinkSpeed != nil && pnic.LinkSpeed.SpeedMb > 0 {
					adapter.LinkBps = float64(pnic.LinkSpeed.SpeedMb) * 1000000
					item.NetLinkBps += adapter.LinkBps
				}
				item.Adapters = append(item.Adapters, adapter)
			}
		}
		hostNames[host.Reference().Value] = len(sample.Hosts)
		hostIndex[host.Reference().Value] = len(sample.Hosts)
		sample.Hosts = append(sample.Hosts, item)
	}
	var machines []mo.VirtualMachine
	if err := container.Retrieve(ctx, []string{"VirtualMachine"}, vcPerfVMProperties, &machines); err != nil {
		return err
	}
	for _, machine := range machines {
		if machine.Config != nil && machine.Config.Template {
			continue
		}
		summary := machine.Summary
		vm := hvPerfVM{ID: machine.Reference().Value, Name: machine.Name, State: vcPerfPowerState(summary.Runtime.PowerState),
			VCPUs: int(summary.Config.NumCpu), Heartbeat: vcPerfHeartbeat(machine.GuestHeartbeatStatus)}
		if vm.State == "running" {
			stats := summary.QuickStats
			vm.CPUPercent = hvPerfPercent(float64(stats.OverallCpuUsage), float64(summary.Runtime.MaxCpuUsage))
			vm.MemoryMB = float64(stats.HostMemoryUsage)
			vm.ActiveMB = float64(stats.GuestMemoryUsage)
			vm.UptimeSeconds = int64(stats.UptimeSeconds)
			*vmRefs = append(*vmRefs, machine.Reference())
		} else {
			vm.Heartbeat = ""
		}
		at, found := -1, false
		if vm.State != "running" && summary.Runtime.Host == nil {
			continue
		}
		if summary.Runtime.Host != nil {
			at, found = hostNames[summary.Runtime.Host.Value]
		}
		if !found {
			*orphans = append(*orphans, vm)
			continue
		}
		vm.Host = sample.Hosts[at].Name
		if vm.State == "running" {
			vmIndex[vm.ID] = [2]int{at, len(sample.Hosts[at].VMs)}
		}
		sample.Hosts[at].VMs = append(sample.Hosts[at].VMs, vm)
	}
	var datastores []mo.Datastore
	if err := container.Retrieve(ctx, []string{"Datastore"}, vcPerfDatastoreProperties, &datastores); err != nil {
		return err
	}
	byRef := map[string]string{}
	for _, host := range hosts {
		byRef[host.Reference().Value] = host.Name
	}
	for _, datastore := range datastores {
		summary := datastore.Summary
		item := hvPerfVolume{Path: datastore.Name, Label: datastore.Name, FileSystem: summary.Type, Capacity: float64(summary.Capacity), Free: float64(summary.FreeSpace),
			Datacenter: datacenter, Inaccessible: !summary.Accessible, HostNames: []string{}}
		item.Provisioned = float64(summary.Capacity-summary.FreeSpace) + float64(summary.Uncommitted)
		for _, mount := range datastore.Host {
			if name, ok := byRef[mount.Key.Value]; ok {
				item.HostNames = append(item.HostNames, name)
			}
		}
		sort.Strings(item.HostNames)
		sample.Datastores = append(sample.Datastores, item)
	}
	return nil
}

// vcPerfRun signs in with options and writes one "SIMM-PERF <json>" line
// every interval until ctx ends or maxRun passes; the watch starts it again
// on the next poll.
func vcPerfRun(ctx context.Context, options vmConnectOptions, interval, maxRun time.Duration, emit func(string)) error {
	if options.Password == "" {
		return fmt.Errorf("Sign in to %s in Discovery to read live utilization.", options.Server)
	}
	emitLine := func(sample hvPerfSample) {
		line, _ := json.Marshal(sample)
		emit(hvPerfLinePrefix + string(line))
	}
	progress := func(step string) {
		emitLine(hvPerfSample{ProgressOnly: true, Progress: &hvPerfProgress{Step: step}})
	}
	progress("signin")
	connect, cancel := context.WithTimeout(ctx, 2*time.Minute)
	vsphere, err := openVSphereSession(connect, options, func(string) {})
	cancel()
	options.Password = ""
	if err != nil {
		var certificate *vmCertificateError
		if errors.As(err, &certificate) {
			return fmt.Errorf("The certificate of %s is not the one trusted in Discovery. Read the server again in Discovery and check its certificate.", options.Server)
		}
		return err
	}
	defer vsphere.logout()
	sampler := newVCPerfSampler(vsphere.client)
	sampler.progress, sampler.partial = progress, emitLine
	deadline := time.Now().Add(maxRun)
	failures := 0
	for {
		readCtx, readCancel := context.WithTimeout(ctx, interval*3)
		sample, err := sampler.Sample(readCtx)
		readCancel()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			failures++
			if failures >= vcPerfMaxFailures {
				return vmFriendlyConnectError(err, vsphere.host)
			}
		} else {
			failures = 0
			emitLine(sample)
		}
		if time.Now().After(deadline) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
	}
}
