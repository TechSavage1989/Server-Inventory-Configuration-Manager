package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

func hvPerfTestLine(t *testing.T, sample hvPerfSample) string {
	t.Helper()
	data, err := json.Marshal(sample)
	if err != nil {
		t.Fatal(err)
	}
	return hvPerfLinePrefix + string(data)
}

func hvPerfTestSample(n int) hvPerfSample {
	return hvPerfSample{
		At: time.Date(2026, 11, 29, 9, 0, n*10, 0, time.UTC), Entry: "HV-HOST01", Cluster: "MCHC-HVCL01", Sample: n, Volumes: n%6 == 0,
		Hosts: []hvPerfHost{
			{Name: "HV-HOST01", State: "up", LogicalProcessors: 32, CPUPercent: 40, MemoryTotal: 256 << 30, MemoryFree: 64 << 30, NetRxBps: 1000, NetTxBps: 500, DiskReadBps: 10, DiskWriteBps: 20,
				Volumes: []hvPerfVolume{{Path: `C:\`, Capacity: 200 << 30, Free: 100 << 30}, {Path: `C:\ClusterStorage\HV-CSV01\`, Label: "HV-CSV01", FileSystem: "CSVFS", Capacity: 4 << 40, Free: 1 << 40, CSV: true}},
				VMs:     []hvPerfVM{{ID: "A", Name: "APP01", State: "running", VCPUs: 4, CPUPercent: 80, MemoryMB: 8192}, {ID: "B", Name: "OLD01", State: "off", VCPUs: 2}}},
			{Name: "HV-HOST02", State: "up", LogicalProcessors: 16, CPUPercent: 10, MemoryTotal: 128 << 30, MemoryFree: 96 << 30, NetRxBps: 100, NetTxBps: 100,
				Volumes: []hvPerfVolume{{Path: `C:\ClusterStorage\HV-CSV01\`, Label: "HV-CSV01", FileSystem: "CSVFS", Capacity: 4 << 40, Free: 1 << 40, CSV: true}},
				VMs:     []hvPerfVM{{ID: "C", Name: "DB01", State: "running", VCPUs: 8, CPUPercent: 150, MemoryMB: 32768}}},
			{Name: "HV-HOST03", State: "down", Error: "The cluster reports this node as down."},
		},
	}
}

func TestHyperVUtilizationTotalsCountEachCSVOnceAndWeighCPUByProcessors(t *testing.T) {
	line := hvPerfTestLine(t, hvPerfTestSample(0))
	sample, ok, err := parseHVPerfLine(line)
	if !ok || err != nil {
		t.Fatal(ok, err)
	}
	if _, ok, _ := parseHVPerfLine("2026-11-29 09:00:00 a log line"); ok {
		t.Fatal("a log line was taken as a sample")
	}
	if sample.Hosts[1].VMs[0].CPUPercent != 100 || sample.Hosts[0].Volumes[0].Host != "HV-HOST01" {
		t.Fatalf("parse did not clamp or set the host: %+v", sample.Hosts[1].VMs[0])
	}
	volumes := append(append([]hvPerfVolume{}, sample.Hosts[0].Volumes...), sample.Hosts[1].Volumes...)
	totals, vms, list := hvPerfSummarize(sample, volumes)
	// (40*32 + 10*16) / 48 = 30.
	if totals.CPUPercent != 30 || totals.HostsUp != 2 || totals.Hosts != 3 || totals.Processors != 48 {
		t.Fatalf("totals %+v", totals)
	}
	if totals.MemoryTotal != 384<<30 || totals.MemoryUsed != (192+32)<<30 || totals.NetBps != 1700 {
		t.Fatalf("memory or network %+v", totals)
	}
	if totals.StorageKind != "csv" || totals.StorageCapacity != 4<<40 || totals.StorageFree != 1<<40 || len(list) != 2 || !list[0].CSV {
		t.Fatalf("storage %+v %+v", totals, list)
	}
	if totals.VMs != 3 || totals.VMsRunning != 2 || totals.VCPUsRunning != 12 || vms[0].Name != "DB01" || vms[2].Name != "OLD01" {
		t.Fatalf("vms %+v %+v", totals, vms)
	}
	if sample.Hosts[0].VMsRunning != 1 || sample.Hosts[0].VMsTotal != 2 || sample.Hosts[0].VMMemoryMB != 8192 {
		t.Fatalf("host vm counts %+v", sample.Hosts[0])
	}
}

type hvPerfFakeRun struct {
	mu       sync.Mutex
	starts   []string
	accounts []hvPerfAccount
	emit     func(string)
	ctx      context.Context
	fail     error
}

func (f *hvPerfFakeRun) run(ctx context.Context, host string, account hvPerfAccount, emit func(string)) error {
	f.mu.Lock()
	f.starts = append(f.starts, host)
	f.accounts = append(f.accounts, account)
	f.emit, f.ctx = emit, ctx
	fail := f.fail
	f.mu.Unlock()
	if fail != nil {
		return fail
	}
	<-ctx.Done()
	return ctx.Err()
}

func (f *hvPerfFakeRun) send(line string) {
	f.mu.Lock()
	emit := f.emit
	f.mu.Unlock()
	emit(line)
}

func hvPerfWaitFor(t *testing.T, what string, check func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !check() {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for " + what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestHyperVUtilizationWatchKeepsHistoryAndStopsWhenNobodyLooks(t *testing.T) {
	fake := &hvPerfFakeRun{}
	watch := newHVPerfWatch(fake.run)
	clock := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	watch.now = func() time.Time { return clock }
	view := watch.Poll("HV-HOST01")
	if view.Status != "starting" {
		t.Fatalf("status %q", view.Status)
	}
	hvPerfWaitFor(t, "the watch to start", func() bool { fake.mu.Lock(); defer fake.mu.Unlock(); return fake.emit != nil })
	fake.send("2026-11-29 09:00:00 Reading.")
	for n := 0; n < hvPerfHistory+5; n++ {
		fake.send(hvPerfTestLine(t, hvPerfTestSample(n)))
	}
	view = watch.Poll("hv-host01.example.com")
	if view.Status != "live" || view.Cluster != "MCHC-HVCL01" || view.Warming {
		t.Fatalf("view %+v", view)
	}
	if len(view.Times) != hvPerfHistory || len(view.History["total:cpu"]) != hvPerfHistory || len(view.History["host:HV-HOST01:cpu"]) != hvPerfHistory {
		t.Fatalf("history %d %d", len(view.Times), len(view.History["total:cpu"]))
	}
	if view.History["vm:A:cpu"][0] != 80 || view.History["vm:C:mem"][0] != 32768 {
		t.Fatalf("vm history %v %v", view.History["vm:A:cpu"][:2], view.History["vm:C:mem"][:2])
	}
	if _, ok := view.History["vm:B:cpu"]; ok {
		t.Fatal("a VM that is off has a CPU history")
	}
	if len(view.Hosts) != 3 || view.Hosts[0].VMs != nil || len(view.Volumes) != 2 {
		t.Fatalf("hosts or volumes %+v %+v", view.Hosts, view.Volumes)
	}
	if len(fake.starts) != 1 {
		t.Fatalf("restarted %v", fake.starts)
	}
	if watch.StopIfIdle() {
		t.Fatal("stopped while the page still asks")
	}
	clock = clock.Add(hvPerfIdleStop)
	if !watch.StopIfIdle() {
		t.Fatal("did not stop when idle")
	}
	hvPerfWaitFor(t, "the run to end", func() bool { fake.mu.Lock(); defer fake.mu.Unlock(); return fake.ctx.Err() != nil })
	// The next poll starts it again and keeps the history.
	view = watch.Poll("HV-HOST01")
	if len(view.Times) != hvPerfHistory {
		t.Fatal("history lost when the watch started again")
	}
	hvPerfWaitFor(t, "a second start", func() bool { fake.mu.Lock(); defer fake.mu.Unlock(); return len(fake.starts) == 2 })

	// Another host starts afresh; an account is used only for that run
	// and the view shows only its user name.
	watch.SetAccount("HV-HOST09", hvPerfAccount{User: "EXAMPLE\\admin", Password: "pw"})
	hvPerfWaitFor(t, "a start for the other host", func() bool { fake.mu.Lock(); defer fake.mu.Unlock(); return len(fake.starts) == 3 })
	view = watch.Poll("HV-HOST09")
	data, _ := json.Marshal(view)
	if strings.Contains(string(data), "pw\"") || view.Account != "EXAMPLE\\admin" || len(view.Times) != 0 {
		t.Fatalf("view after account %s", data)
	}
	if fake.accounts[2].Password != "pw" || fake.starts[2] != "HV-HOST09" {
		t.Fatalf("run %+v", fake.accounts[2])
	}
	watch.Stop()
}

func TestHyperVUtilizationWatchWaitsBeforeTryingAgainAfterAFailure(t *testing.T) {
	fake := &hvPerfFakeRun{fail: errors.New("access is denied")}
	watch := newHVPerfWatch(fake.run)
	clock := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	watch.now = func() time.Time { return clock }
	watch.Poll("HV-HOST01")
	hvPerfWaitFor(t, "the failure", func() bool { return watch.Poll("HV-HOST01").Status == "failed" })
	if view := watch.Poll("HV-HOST01"); view.Error != "access is denied" {
		t.Fatalf("error %q", view.Error)
	}
	if len(fake.starts) != 1 {
		t.Fatalf("retried at once: %v", fake.starts)
	}
	clock = clock.Add(hvPerfRetryAfter)
	fake.mu.Lock()
	fake.fail = nil
	fake.mu.Unlock()
	if view := watch.Poll("HV-HOST01"); view.Status != "starting" {
		t.Fatalf("status after the wait %q", view.Status)
	}
	fake.mu.Lock()
	starts := len(fake.starts)
	fake.mu.Unlock()
	if starts != 2 {
		hvPerfWaitFor(t, "the retry", func() bool { fake.mu.Lock(); defer fake.mu.Unlock(); return len(fake.starts) == 2 })
	}
	// A fatal line from the script is a failure too.
	fake.send(hvPerfTestLine(t, hvPerfSample{Entry: "HV-HOST01", Fatal: "could not connect to HV-HOST01"}))
	if view := watch.Poll("HV-HOST01"); view.Status != "failed" || !strings.Contains(view.Error, "could not connect") {
		t.Fatalf("fatal %+v", view)
	}
	watch.Stop()
}

// A host read by address is listed in the live read under its own computer
// name; the view says which name that is so the page can match the two
// (3.3.14 showed "Not in the live read" for a host read as 192.168.120.45).
func TestHyperVUtilizationNamesTheComputerAHostReadByAddressAnswersTo(t *testing.T) {
	fake := &hvPerfFakeRun{}
	watch := newHVPerfWatch(fake.run)
	watch.Poll("192.0.2.45")
	hvPerfWaitFor(t, "the watch to start", func() bool { fake.mu.Lock(); defer fake.mu.Unlock(); return fake.emit != nil })
	sample := hvPerfTestSample(1)
	sample.Entry, sample.EntryHost = "192.0.2.45", "HV-HOST01"
	fake.send(hvPerfTestLine(t, sample))
	hvPerfWaitFor(t, "the reading", func() bool { return watch.Poll("192.0.2.45").At != nil })
	view := watch.Poll("192.0.2.45")
	if view.Host != "192.0.2.45" || view.EntryHost != "HV-HOST01" {
		t.Fatalf("host %q entry host %q", view.Host, view.EntryHost)
	}
}

func TestHyperVUtilizationShowsProgressAndAFirstPartialReading(t *testing.T) {
	fake := &hvPerfFakeRun{}
	watch := newHVPerfWatch(fake.run)
	clock := time.Date(2026, 11, 30, 7, 0, 0, 0, time.UTC)
	watch.now = func() time.Time { return clock }
	view := watch.Poll("MCHC-HVCL01")
	if view.StartedAt == nil || view.Progress != nil || view.At != nil {
		t.Fatalf("first view %+v", view)
	}
	hvPerfWaitFor(t, "the watch to start", func() bool { fake.mu.Lock(); defer fake.mu.Unlock(); return fake.emit != nil })
	fake.send(`SIMM-PERF {"progressOnly":true,"progress":{"step":"nodes","done":1,"total":3}}`)
	view = watch.Poll("MCHC-HVCL01")
	if view.Progress == nil || view.Progress.Step != "nodes" || view.Progress.Done != 1 || view.Progress.Total != 3 || view.At != nil {
		t.Fatalf("progress view %+v", view)
	}
	partial := hvPerfTestSample(0)
	partial.Partial = true
	partial.Hosts = partial.Hosts[:1]
	fake.send(hvPerfTestLine(t, partial))
	view = watch.Poll("MCHC-HVCL01")
	if !view.Partial || view.At == nil || len(view.Hosts) != 1 || view.Progress == nil || len(view.Times) != 0 {
		t.Fatalf("partial view %+v", view)
	}
	fake.send(hvPerfTestLine(t, hvPerfTestSample(0)))
	view = watch.Poll("MCHC-HVCL01")
	if view.Partial || len(view.Hosts) != 3 || view.Progress != nil || view.StartedAt != nil || len(view.Times) != 0 {
		t.Fatalf("whole view %+v", view)
	}
	// A partial reading never replaces a whole one already shown.
	fake.send(hvPerfTestLine(t, partial))
	fake.send(hvPerfTestLine(t, hvPerfTestSample(1)))
	view = watch.Poll("MCHC-HVCL01")
	if view.Partial || len(view.Hosts) != 3 || len(view.Times) != 1 {
		t.Fatalf("after a stray partial %+v", view)
	}
	watch.Stop()
}
