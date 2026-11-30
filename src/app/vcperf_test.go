package main

import (
	"context"
	"crypto/tls"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vmware/govmomi/simulator"
	"github.com/vmware/govmomi/vim25/types"
)

func vcPerfTestServer(t *testing.T) (vmConnectOptions, func()) {
	t.Helper()
	model := simulator.VPX()
	model.Host = 1
	model.ClusterHost = 2
	model.Machine = 2
	if err := model.Create(); err != nil {
		t.Fatal(err)
	}
	model.Service.TLS = new(tls.Config)
	server := model.Service.NewServer()
	user := server.URL.User.Username()
	password, _ := server.URL.User.Password()
	options := vmConnectOptions{Server: server.URL.Host, User: user, Password: password, insecureForTest: true}
	return options, func() { server.Close(); model.Remove() }
}

func TestVSphereUtilizationReadsHostsVMsAndDatastoresAgainstSimulator(t *testing.T) {
	options, done := vcPerfTestServer(t)
	defer done()
	ctx := context.Background()
	session, err := openVSphereSession(ctx, options, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	defer session.logout()
	sampler := newVCPerfSampler(session.client)
	sample, err := sampler.Sample(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sample.Sample != 0 || !sample.Volumes || len(sample.Hosts) != 3 {
		t.Fatalf("sample %+v", sample)
	}
	clustered, running := 0, 0
	for _, host := range sample.Hosts {
		if host.State != "up" || host.Datacenter != "DC0" || host.LogicalProcessors == 0 || host.CPUTotalMhz == 0 || host.MemoryTotal == 0 {
			t.Fatalf("host %+v", host)
		}
		if host.MemoryFree > host.MemoryTotal || host.CPUPercent < 0 || host.CPUPercent > 100 {
			t.Fatalf("host figures %+v", host)
		}
		if host.Cluster == "DC0_C0" {
			clustered++
		}
		if !host.RatesRead {
			t.Fatalf("the real-time counters were not read for %s: %v", host.Name, sample.Warnings)
		}
		for _, vm := range host.VMs {
			if vm.Host != host.Name || vm.ID == "" || vm.VCPUs == 0 {
				t.Fatalf("vm %+v", vm)
			}
			if vm.State == "running" {
				running++
				if !vm.RatesRead || vm.ReadyPercent < 0 || vm.ReadyPercent > 100 {
					t.Fatalf("vm rates %+v", vm)
				}
			}
		}
	}
	if clustered != 2 || running == 0 {
		t.Fatalf("clustered %d running %d", clustered, running)
	}
	if len(sample.Datastores) == 0 || sample.Datastores[0].Capacity == 0 || sample.Datastores[0].Datacenter != "DC0" || len(sample.Datastores[0].HostNames) == 0 {
		t.Fatalf("datastores %+v", sample.Datastores)
	}
	for _, warning := range sample.Warnings {
		t.Fatalf("unexpected warning: %s", warning)
	}
	again, err := sampler.Sample(ctx)
	if err != nil || again.Sample != 1 {
		t.Fatal(err, again.Sample)
	}
}

func TestVSphereUtilizationWatchKeepsClusterAndDatastoreHistory(t *testing.T) {
	options, done := vcPerfTestServer(t)
	defer done()
	var mu sync.Mutex
	lines := 0
	run := func(ctx context.Context, host string, _ hvPerfAccount, emit func(string)) error {
		return vcPerfRun(ctx, options, 50*time.Millisecond, time.Minute, func(line string) {
			mu.Lock()
			lines++
			mu.Unlock()
			emit(line)
		})
	}
	watch := newHVPerfWatch(run)
	watch.interval = vcPerfInterval
	view := watch.Poll(options.Server)
	if view.Interval != 20 {
		t.Fatalf("interval %d", view.Interval)
	}
	deadline := time.Now().Add(20 * time.Second)
	for {
		view = watch.Poll(options.Server)
		if len(view.Times) >= 2 || time.Now().After(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	watch.Stop()
	if len(view.Times) < 2 || view.Status != "live" {
		t.Fatalf("no history: %+v", view.Status)
	}
	keys := []string{"total:cpu", "cluster:DC0/DC0_C0:cpu", "dc:DC0:mem", "ds:DC0/LOCALDS_0:used"}
	for _, vm := range view.VMs {
		if vm.State == "running" {
			// The page looks VMs up by their upper-case ID (vm-42 is VM-42).
			keys = append(keys, "vm:"+strings.ToUpper(vm.ID)+":cpu")
			break
		}
	}
	for _, key := range keys {
		if len(view.History[key]) == 0 {
			keys := []string{}
			for k := range view.History {
				keys = append(keys, k)
			}
			t.Fatalf("no history for %s in %s", key, strings.Join(keys, ", "))
		}
	}
	if view.Totals.Hosts != 3 || view.Totals.HostsUp != 3 || view.Totals.StorageCapacity == 0 || len(view.Volumes) == 0 {
		t.Fatalf("totals %+v", view.Totals)
	}
}

func TestVSphereUtilizationNeedsTheDiscoverySignIn(t *testing.T) {
	err := vcPerfRun(context.Background(), vmConnectOptions{Server: "vc.example.com"}, time.Second, time.Second, func(string) {})
	if err == nil || !strings.Contains(err.Error(), "Sign in to vc.example.com in Discovery") {
		t.Fatalf("err %v", err)
	}
}

func TestVSphereUtilizationMapsStatesAndReadyTime(t *testing.T) {
	if state, why := vcPerfHostState(types.HostSystemConnectionStateNotResponding, false, types.HostSystemPowerStatePoweredOn); state != "down" || why == "" {
		t.Fatal(state, why)
	}
	if state, _ := vcPerfHostState(types.HostSystemConnectionStateConnected, true, types.HostSystemPowerStatePoweredOn); state != "maintenance" {
		t.Fatal(state)
	}
	// 2000 ms of ready over a 20 s sample on 2 vCPUs is 5% per vCPU.
	if got := vcPerfReadyPercent(2000, 20, 2); got != 5 {
		t.Fatal(got)
	}
	if vcPerfPowerState(types.VirtualMachinePowerStateSuspended) != "saved" || vcPerfHeartbeat(types.ManagedEntityStatusGray) != "noContact" {
		t.Fatal("mapping")
	}
	totals, _, _ := hvPerfSummarize(hvPerfSample{Hosts: []hvPerfHost{{Name: "esx1", State: "maintenance", LogicalProcessors: 8, CPUPercent: 50}}}, nil)
	if totals.HostsUp != 1 || totals.CPUPercent != 50 {
		t.Fatalf("a host in maintenance still reports %+v", totals)
	}
}

func TestVSphereUtilizationShowsQuickStatisticsFirstAndReadsCountersOnce(t *testing.T) {
	options, done := vcPerfTestServer(t)
	defer done()
	vcPerfCounterMu.Lock()
	vcPerfCounterCache = map[string]map[string]int32{}
	vcPerfCounterMu.Unlock()
	run := func() []hvPerfSample {
		var mu sync.Mutex
		lines := []hvPerfSample{}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		_ = vcPerfRun(ctx, options, time.Hour, time.Hour, func(line string) {
			sample, ok, err := parseHVPerfLine(line)
			if !ok || err != nil {
				t.Errorf("line %q: %v", line, err)
				return
			}
			mu.Lock()
			lines = append(lines, sample)
			whole := !sample.Partial && !sample.ProgressOnly
			mu.Unlock()
			if whole {
				cancel()
			}
		})
		mu.Lock()
		defer mu.Unlock()
		return lines
	}
	steps := func(lines []hvPerfSample) string {
		out := []string{}
		for _, line := range lines {
			switch {
			case line.ProgressOnly:
				out = append(out, line.Progress.Step)
			case line.Partial:
				out = append(out, "partial")
			default:
				out = append(out, "whole")
			}
		}
		return strings.Join(out, ",")
	}
	first := run()
	if got := steps(first); got != "signin,counters,inventory,partial,rates,whole" {
		t.Fatalf("first run %s", got)
	}
	partial := first[3]
	if len(partial.Hosts) != 3 || partial.Hosts[0].RatesRead {
		t.Fatalf("partial %+v", partial.Hosts)
	}
	if !first[5].Hosts[0].RatesRead {
		t.Fatal("whole sample without rates")
	}
	// The counter list is read once per server: the next run skips it.
	if got := steps(run()); got != "signin,inventory,partial,rates,whole" {
		t.Fatalf("second run %s", got)
	}
}
