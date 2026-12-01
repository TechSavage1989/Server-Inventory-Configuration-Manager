package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// vmVerifyTestCopy makes a finished VHDX copy with its record.
func vmVerifyTestCopy(t *testing.T, folder, name string) (string, []byte) {
	t.Helper()
	data := vmConvertTestData(t)
	source := vmWriteTestFile(t, filepath.Join(folder, name+".raw"), data)
	target := filepath.Join(folder, name+".vhdx")
	if _, err := vmConvertDisk(context.Background(), source, target, vmDiskFormatVHDX, vmConvertOptions{}); err != nil {
		t.Fatal(err)
	}
	return target, data
}

func TestVerifyCopyPassesAndCountsEveryDifference(t *testing.T) {
	folder := t.TempDir()
	good, _ := vmVerifyTestCopy(t, folder, "disk0")
	bad, data := vmVerifyTestCopy(t, folder, "disk1")
	recordBefore, _ := os.ReadFile(vmCopyStatePath(good))

	report := vmVerifyReport{Title: "Copy verification: APP01", Subject: "APP01"}
	var last int64
	vmVerifyCopies(context.Background(), &report, []vmVerifyTarget{{Path: good, Label: `D:\Copies\APP01\disk0.vhdx`}}, func(done, total int64) { last = done })
	if !report.Passed || len(report.Disks) != 1 || !report.Disks[0].Passed || report.Disks[0].Differ != 0 {
		t.Fatalf("a good copy did not pass: %+v", report)
	}
	if last != int64(len(data)) {
		t.Fatalf("progress ended at %d of %d", last, len(data))
	}
	if after, _ := os.ReadFile(vmCopyStatePath(good)); string(after) != string(recordBefore) {
		t.Fatal("verification changed the copy record")
	}

	// Change two chunks inside the VHDX: both are counted, by offset.
	disk, err := openVHDX(bad, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range []int64{0, 8 << 20} {
		if _, err := disk.WriteAt([]byte("changed outside the copy"), at+512); err != nil {
			t.Fatal(err)
		}
	}
	disk.Close()
	report = vmVerifyReport{Subject: "APP01"}
	vmVerifyCopies(context.Background(), &report, []vmVerifyTarget{{Path: good}, {Path: bad}}, nil)
	if report.Passed || report.Disks[1].Differ != 2 || len(report.Disks[1].Offsets) != 2 || report.Disks[1].Offsets[1] != 8<<20 {
		t.Fatalf("differences not counted: %+v", report.Disks)
	}
	if !strings.Contains(vmVerifySummary(report), "2 chunks differ") {
		t.Fatalf("summary %q", vmVerifySummary(report))
	}

	// An unfinished copy and a missing record fail with the reason.
	state, _ := loadVMCopyState(good)
	state.Complete = false
	saveVMCopyState(state)
	report = vmVerifyReport{Subject: "APP01"}
	vmVerifyCopies(context.Background(), &report, []vmVerifyTarget{{Path: good}, {Path: filepath.Join(folder, "none.vhdx")}}, nil)
	if report.Passed || !strings.Contains(report.Disks[0].Error, "did not finish") || !strings.Contains(report.Disks[1].Error, "could not be read") {
		t.Fatalf("unfinished or missing copies passed: %+v", report.Disks)
	}

	// The report is written once and never replaced.
	report.Started = time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	report.Title = "Copy verification: <APP01>"
	path, err := vmWriteVerifyReport(filepath.Join(folder, "reports"), report)
	if err != nil {
		t.Fatal(err)
	}
	page, _ := os.ReadFile(path)
	if !strings.Contains(string(page), "FAILED") || strings.Contains(string(page), "<APP01>") || strings.Contains(string(page), "<script") {
		t.Fatalf("report page:\n%s", page)
	}
	if _, err := os.Stat(strings.TrimSuffix(path, ".html") + ".json"); err != nil {
		t.Fatal(err)
	}
	if _, err := vmWriteVerifyReport(filepath.Join(folder, "reports"), report); err == nil {
		t.Fatal("a second report with the same time replaced the first")
	}
}

func TestPlanVerifyHoldsSyncsAndRefusesBusyOrCutOverVMs(t *testing.T) {
	target := &mbFakeTarget{}
	runner, now := mbTestRunner(t, target)
	plan, err := runner.Create("Wave 1", "vc.example.com", mbSettings{SyncMinutes: 30, Concurrency: 2}, mbVMs("app01", "app02"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := runner.BeginVerify(plan.ID, "vm-app01"); err == nil || !strings.Contains(err.Error(), "no finished copy") {
		t.Fatalf("verified before any copy: %v", err)
	}
	runner.Sweep()
	job, err := runner.BeginVerify(plan.ID, "vm-app01")
	if err != nil {
		t.Fatal(err)
	}
	if len(job.Disks) != 1 || job.VMName != "app01" {
		t.Fatalf("job %+v", job)
	}
	if _, err := runner.BeginVerify(plan.ID, "vm-app01"); err == nil {
		t.Fatal("two verifications of one VM")
	}
	if err := runner.StartTest(context.Background(), plan.ID, "vm-app01"); err == nil || !strings.Contains(err.Error(), "verified") {
		t.Fatalf("test started while verifying: %v", err)
	}
	// Due syncs leave the verifying VM alone.
	*now = now.Add(time.Hour)
	before := len(target.rounds)
	runner.Sweep()
	if got := target.rounds[before:]; len(got) != 1 || got[0] != "app02" {
		t.Fatalf("rounds while verifying: %v", got)
	}
	runner.VerifyProgress(plan.ID, "vm-app01", 40<<20, 100<<20)
	if plans, _, _ := runner.View(); true {
		v := plans[0].VMs[0].Verify
		if v == nil || !v.Running || v.Percent != 40 || v.Bytes != 40<<20 || v.TotalBytes != 100<<20 || v.BytesPerSecond <= 0 || v.SecondsLeft <= 0 {
			t.Fatalf("running verify view %+v", v)
		}
	}
	runner.EndVerify(plan.ID, "vm-app01", vmVerifyReport{Passed: true, Disks: []vmVerifyDiskResult{{Passed: true, ReadBytes: 1 << 30}}}, `C:\Out\Verification\Wave_1\app01-verify.html`, nil)
	if got := runner.VerifyReport(strings.ToUpper(plan.ID), "VM-APP01"); got != `C:\Out\Verification\Wave_1\app01-verify.html` {
		t.Fatalf("report %q", got)
	}
	plans, _, _ := runner.View()
	if v := plans[0].VMs[0].Verify; v == nil || v.Running || !v.Passed || !strings.HasPrefix(v.Summary, "Passed") {
		t.Fatalf("verify view %+v", v)
	}
	runner.Sweep()
	if target.rounds[len(target.rounds)-1] != "app01" {
		t.Fatalf("app01 did not sync after the verification: %v", target.rounds)
	}

	// A restart during a verification says so instead of running forever.
	if _, err := runner.BeginVerify(plan.ID, "vm-app02"); err != nil {
		t.Fatal(err)
	}
	again := newMBRunner(runner.path, target)
	if err := again.Load(); err != nil {
		t.Fatal(err)
	}
	plans, _, _ = again.View()
	if v := plans[0].VMs[1].Verify; v == nil || v.Running || !strings.Contains(v.Summary, "stopped") {
		t.Fatalf("after a restart %+v", v)
	}
}
