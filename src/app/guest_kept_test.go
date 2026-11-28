package main

import (
	"strings"
	"testing"
	"time"
)

// EPICHyperspaceLocal (2026-11-28): Record settings on Hyper-V after the
// cutover saved the new adapter's DHCP state as the full recording, which then
// won over the vCenter recording of its static address.
func TestKeptRecordingSkipsOneMadeAfterTheMove(t *testing.T) {
	afterMove := guestKeptFile{Path: "full", Source: "Windows", Platform: "Hyper-V"}
	beforeMove := guestKeptFile{Path: "full-vmware", Source: "Windows", Platform: "VMware"}
	vcenter := guestKeptFile{Path: "vcenter", Source: "vCenter", Platform: "VMware"}
	cases := []struct {
		name  string
		found []guestKeptFile
		want  string
	}{
		{"after the move loses to vCenter", []guestKeptFile{afterMove, vcenter}, "vcenter"},
		{"recorded on VMware wins over vCenter", []guestKeptFile{beforeMove, vcenter}, "full-vmware"},
		{"no vCenter recording keeps the full one", []guestKeptFile{afterMove}, "full"},
		{"nothing", nil, ""},
	}
	for _, c := range cases {
		if got := guestPickKept(c.found).Path; got != c.want {
			t.Fatalf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestProgressLogWritesChangesNotEverySecond(t *testing.T) {
	var lines []string
	now := time.Date(2026, 11, 28, 13, 27, 0, 0, time.UTC)
	l := newVMProgressLogger(func(s string) { lines = append(lines, s) })
	l.now = func() time.Time { return now }
	done := vmCopyProgress{Chunks: 100, Done: 100, BytesRead: 1 << 30, BytesWritten: 1 << 30}
	for i := 0; i < 360; i++ { // six minutes at 100%, as the field log showed
		l.Note("Hard disk 1", done)
		now = now.Add(time.Second)
	}
	if len(lines) != 6 {
		t.Fatalf("six minutes at the same percentage wrote %d lines, want one a minute (6)", len(lines))
	}
	lines = nil
	for v := 0; v <= 100; v++ {
		p := done
		p.VerifyDone, p.VerifyTotal = v, 100
		l.Note("Hard disk 1", p)
	}
	if len(lines) != 11 || !strings.Contains(lines[10], "verifying, 100% read back") {
		t.Fatalf("verify wrote %d lines: %v", len(lines), lines)
	}
}

func TestFixUpWarnsWhenRecordedStaticIPWasNotPutBack(t *testing.T) {
	vm := vmMachine{Name: "APP01", NICs: []vmNIC{{StaticAddresses: []string{"192.0.2.10/23"}}}}
	report := &guestAutoFixReport{NetworkOk: true, Steps: []guestAutoFixStep{
		{Step: "Hidden adapters", Status: "done", Message: "Removed 1."},
		{Step: "IP settings", Status: "skipped", Message: "Every recorded adapter used DHCP, so the new adapters keep DHCP."},
	}}
	if state := guestFixStaticNotPutBack(vm, report, guestFixDone); state != guestFixWarning {
		t.Fatalf("state %q, want warning", state)
	}
	step := report.Steps[1]
	if step.Status != "warning" || !strings.Contains(step.Message, "192.0.2.10 / 255.255.254.0") || !strings.Contains(step.Message, "used DHCP") {
		t.Fatalf("step %+v", step)
	}
	done := &guestAutoFixReport{Steps: []guestAutoFixStep{{Step: "IP settings", Status: "done", Message: "Put back."}}}
	if state := guestFixStaticNotPutBack(vm, done, guestFixDone); state != guestFixDone || done.Steps[0].Status != "done" {
		t.Fatalf("a put-back fix-up changed: %q %+v", state, done.Steps[0])
	}
	failed := &guestAutoFixReport{Steps: []guestAutoFixStep{{Step: "IP settings", Status: "failed", Message: "x"}}}
	if state := guestFixStaticNotPutBack(vm, failed, guestFixFailed); state != guestFixFailed {
		t.Fatalf("failed became %q", state)
	}
	dhcp := &guestAutoFixReport{Steps: []guestAutoFixStep{{Step: "IP settings", Status: "skipped"}}}
	if state := guestFixStaticNotPutBack(vmMachine{Name: "D", NICs: []vmNIC{{DHCP: true}}}, dhcp, guestFixDone); state != guestFixDone {
		t.Fatalf("DHCP VM became %q", state)
	}
	missing := &guestAutoFixReport{}
	if state := guestFixStaticNotPutBack(vm, missing, guestFixDone); state != guestFixWarning || len(missing.Steps) != 1 {
		t.Fatalf("no IP step: %q %+v", state, missing.Steps)
	}
}
