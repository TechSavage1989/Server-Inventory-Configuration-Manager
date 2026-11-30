package main

import (
	"archive/zip"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func hvCheckTestRecord(t *testing.T) (hvBuildPlan, *hvCheckRecord) {
	t.Helper()
	in := hvCheckTestInput()
	n := in.Nodes["HV-HOST02"]
	n.Adapters[2].IPs = nil
	n.Adapters[2].APIPA = []string{"169.254.10.4"}
	n.Identity.Domain = "<script>alert(1)</script>"
	results := hvRunChecks(hvChecksFor(hvCheckStepAll, ""), in)
	record := &hvCheckRecord{Plan: in.Plan.Name}
	record.Add(hvCheckNewRun("", hvCheckVerify, "r1", time.Now(), results))
	return in.Plan, record
}

func TestHVCheckReportShowsEveryComputerAndEscapes(t *testing.T) {
	plan, record := hvCheckTestRecord(t)
	page, err := hvCheckReportHTML(plan, record, "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"HV-HOST01", "HV-HOST02", "169.254.10.4", "Expected", "Found", "Evidence", "nothing was changed"} {
		if !strings.Contains(page, want) {
			t.Errorf("report lacks %q", want)
		}
	}
	for _, bad := range []string{"<script", "http://", "https://", "url("} {
		if strings.Contains(page, bad) {
			t.Errorf("report contains %q", bad)
		}
	}
	if !strings.Contains(page, `class="chip fail"`) {
		t.Error("the APIPA failure is not shown as Fail")
	}
}

func TestHVCheckReportForOneNodeLeavesOtherComputersOut(t *testing.T) {
	plan, record := hvCheckTestRecord(t)
	for _, group := range hvCheckReportModel(plan, record, "HV-HOST02") {
		if strings.EqualFold(group.Target, "HV-HOST01") {
			t.Fatalf("node report includes HV-HOST01")
		}
	}
	all := hvCheckReportModel(plan, record, "")
	if len(all) < 2 || !strings.HasPrefix(all[0].Target, "HV-HOST") {
		t.Fatalf("computers should come first: %+v", all)
	}
}

func TestHVCheckReportWritesWord(t *testing.T) {
	plan, record := hvCheckTestRecord(t)
	path := filepath.Join(t.TempDir(), "Verification.docx")
	if err := hvCheckReportDocx(plan, record, "", time.Now(), path); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	for _, f := range z.File {
		if f.Name != "word/document.xml" {
			continue
		}
		r, _ := f.Open()
		data, _ := io.ReadAll(r)
		r.Close()
		if !strings.Contains(string(data), "169.254.10.4") || strings.Contains(string(data), "<script>") {
			t.Fatal("Word report lacks the finding or is not escaped")
		}
		return
	}
	t.Fatal("no document.xml")
}

func TestHVCheckTicketNoteIsPlainBullets(t *testing.T) {
	plan, record := hvCheckTestRecord(t)
	note := hvCheckTicketNote(plan, record, "", time.Now())
	lines := strings.Split(strings.TrimSpace(note), "\n")
	if len(lines) < 4 {
		t.Fatalf("note too short:\n%s", note)
	}
	for _, line := range lines[1:] {
		if !strings.HasPrefix(line, "- ") {
			t.Errorf("not a dash bullet: %q", line)
		}
	}
	lower := strings.ToLower(note)
	for _, bad := range []string{"runbook", "step ", "simm", "*", "`"} {
		if strings.Contains(lower, bad) {
			t.Errorf("note mentions %q:\n%s", bad, note)
		}
	}
	if !strings.Contains(note, "Failed on HV-HOST02") {
		t.Errorf("note lacks the failure:\n%s", note)
	}
	empty := hvCheckTicketNote(plan, &hvCheckRecord{Plan: plan.Name}, "", time.Now())
	if strings.Contains(empty, "No failures") {
		t.Error("an empty record must not claim no failures")
	}
	if lines := hvCheckRunbookLines(plan, record); len(lines) == 0 {
		t.Error("no runbook lines")
	}
}
