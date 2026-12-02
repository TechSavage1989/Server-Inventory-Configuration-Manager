package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// srSampleInput is a fictional estate: two customers, a plan with a VM cut
// over (fixed up, role checks passed), one in sync, one failed, and an agent
// job.
func srSampleInput() srInput {
	now := time.Date(2026, 12, 2, 15, 0, 0, 0, time.UTC)
	cut := now.Add(-3 * time.Hour)
	plan := mbPlanView{ID: "p1", Name: "Contoso wave 1"}
	plan.VMs = []mbVMView{
		{mbVM: mbVM{ID: "vm-1", Name: "APP01", Wave: 1, Seeded: true, Rounds: 6, LastSync: cut.Add(-time.Hour), LastRead: 2 << 30, LastVia: "vddk", CutOver: cut, HyperVID: "abc", StartedOn: "HV-NODE02", TestedAt: cut.Add(-5 * time.Hour), HA: &mbHA{State: mbHAAdded, Owner: "HV-NODE02"}}, Roles: []string{"sql"}},
		{mbVM: mbVM{ID: "vm-2", Name: "APP02 <b>", Wave: 1, Seeded: true, Rounds: 3, LastSync: now.Add(-10 * time.Minute), CutoverAt: now.Add(20 * time.Hour), Size: &mbSize{MemoryMB: 8192, CPUs: 2, Dynamic: true}}},
		{mbVM: mbVM{ID: "vm-3", Name: "WEB03", Wave: 2, Error: "The copy round failed: the datastore did not answer. Try again later.", Failures: 2}},
	}
	rows := []asRow{
		{Key: "plan:p1|vm-1", Kind: asKindPlan, Plan: "p1", VM: "vm-1", Name: "APP01", State: asCutOver, StateText: asStateText[asCutOver], CutOver: cut, Customer: "Contoso"},
		{Key: "plan:p1|vm-2", Kind: asKindPlan, Plan: "p1", VM: "vm-2", Name: "APP02 <b>", State: asInSync, StateText: asStateText[asInSync], LastSync: now.Add(-10 * time.Minute), CutoverAt: now.Add(20 * time.Hour), Wave: 1, Customer: "Contoso"},
		{Key: "plan:p1|vm-3", Kind: asKindPlan, Plan: "p1", VM: "vm-3", Name: "WEB03", State: asFailed, StateText: asStateText[asFailed], Reason: "The copy round failed. Try again.", Customer: "Contoso"},
		{Key: "job:a|j", Kind: asKindJob, Name: "FS01", State: asSeeding, StateText: asStateText[asSeeding], Percent: 40, Customer: "Fabrikam"},
		{Key: "vm:v9", Kind: asKindVM, Name: "OLD09", State: asNotConfigured, StateText: asStateText[asNotConfigured]},
	}
	return srInput{
		Rows: rows, Plans: []mbPlanView{plan}, Now: now, Version: "9.9.9",
		Fixups:     []guestFixStatus{{VM: "APP01", State: guestFixDone, Started: cut, Finished: cut.Add(10 * time.Minute)}},
		RoleChecks: []rcStatus{{VM: "APP01", Roles: []string{"sql"}, State: rcPassed, Started: cut, Finished: cut.Add(20 * time.Minute)}},
		Rollbacks:  []rbRecord{{ID: "r1", Method: rbMethodMove, Name: "APP01", CutoverAt: cut, State: rbStateReady, Source: rbSource{Kind: "vmware", Name: "APP01", Server: "vc01.example.com", NameRecord: "x.json", AdapterRecord: "y.json"}, New: rbNew{Kind: "hyperv", ID: "abc", Name: "APP01", Host: "HV-NODE02"}}},
	}
}

func TestStatusReportsBuildEveryKind(t *testing.T) {
	in := srSampleInput()
	for _, k := range srKinds {
		doc, err := srBuild(k.ID, in)
		if err != nil {
			t.Fatalf("%s: %v", k.ID, err)
		}
		if doc.Title != k.Title || len(doc.Sections) == 0 || len(doc.Facts) == 0 {
			t.Fatalf("%s: %+v", k.ID, doc)
		}
	}
	if _, err := srBuild("nope", in); err == nil {
		t.Fatal("an unknown kind must be refused")
	}
	risks, _ := srBuild(srKindRisks, in)
	text := srDocText(risks)
	for _, want := range []string{"WEB03", "The copy round failed", "Not tested yet", "Nothing moves it yet"} {
		if !strings.Contains(text, want) {
			t.Fatalf("risks miss %q:\n%s", want, text)
		}
	}
	cut, _ := srBuild(srKindCutovers, in)
	if text := srDocText(cut); !strings.Contains(text, "Fixed up") || !strings.Contains(text, "passed") || !strings.Contains(text, "APP02 <b>") {
		t.Fatalf("cutovers: %s", text)
	}
	changes, _ := srBuild(srKindChanges, in)
	if text := srDocText(changes); !strings.Contains(text, "MIGRATED") || !strings.Contains(text, "not connect") || !strings.Contains(text, "8.0 GB") {
		t.Fatalf("changes: %s", text)
	}
	exec, _ := srBuild(srKindExecutive, in)
	if exec.Tiles[0].Value != "20%" || !strings.Contains(srDocText(exec), "1 of 5 servers has moved") {
		t.Fatalf("executive: %+v %s", exec.Tiles, srDocText(exec))
	}
}

func srDocText(doc srDoc) string {
	var b strings.Builder
	for _, s := range doc.Sections {
		b.WriteString(s.Title + "\n" + s.Lead + "\n")
		for _, bl := range s.Blocks {
			b.WriteString(bl.Text + "\n")
			for _, p := range bl.Pairs {
				b.WriteString(p[0] + ": " + p[1] + "\n")
			}
			if bl.Table != nil {
				for _, r := range bl.Table.Rows {
					for _, c := range r.Cells {
						b.WriteString(c.Text + " " + c.Sub + " | ")
					}
					b.WriteString("\n")
				}
			}
		}
	}
	return b.String()
}

func TestStatusReportsFollowTheChosenCustomer(t *testing.T) {
	in := srSampleInput()
	in.Customer = "contoso"
	doc, _ := srBuild(srKindStatus, in)
	text := srDocText(doc)
	if !strings.Contains(text, "APP01") || strings.Contains(text, "FS01") || strings.Contains(text, "OLD09") || doc.Subtitle != "For Contoso" {
		t.Fatalf("customer filter: %s %s", doc.Subtitle, text)
	}
	in.Customer = "Fabrikam"
	doc, _ = srBuild(srKindVMs, in)
	if text := srDocText(doc); strings.Contains(text, "APP01") || !strings.Contains(text, "FS01") {
		t.Fatalf("plan VMs of another customer must stay out: %s", text)
	}
	in.Customer = asCustomerNone
	doc, _ = srBuild(srKindStatus, in)
	if text := srDocText(doc); !strings.Contains(text, "OLD09") || strings.Contains(text, "APP01") {
		t.Fatalf("no customer: %s", text)
	}
}

func TestStatusReportsWriteHTMLWordPDFAndCSV(t *testing.T) {
	dir := t.TempDir()
	in := srSampleInput()
	kinds := []string{}
	for _, k := range srKinds {
		kinds = append(kinds, k.ID)
	}
	files, err := writeStatusReports(dir, kinds, []string{srFormatPDF, srFormatHTML, srFormatDocx, srFormatCSV, srFormatHTML}, in)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != len(srKinds)*4 || files[0].Kind != srKindExecutive || files[0].Format != srFormatHTML {
		t.Fatalf("files: %+v", files)
	}
	for _, f := range files {
		data, err := os.ReadFile(f.Path)
		if err != nil || len(data) == 0 {
			t.Fatalf("%s: %v", f.Path, err)
		}
		switch f.Format {
		case srFormatHTML:
			page := string(data)
			if !strings.Contains(page, "script-src '"+strings.ReplaceAll(srReportScriptHash, "+", "&#43;")+"'") || regexp.MustCompile(`script-src[^;"]*unsafe`).MatchString(page) {
				t.Fatalf("%s: CSP", f.Name)
			}
			if !strings.Contains(page, srReportScript) {
				t.Fatalf("%s: the script must be the hashed bytes", f.Name)
			}
			if regexp.MustCompile(`(?i)(src|href)=["']?(https?:|//)`).MatchString(page) || strings.Contains(page, "url(") {
				t.Fatalf("%s: the page must make no request", f.Name)
			}
			if strings.Contains(page, "APP02 <b>") {
				t.Fatalf("%s: names must be escaped", f.Name)
			}
		case srFormatDocx:
			zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
			if err != nil {
				t.Fatalf("%s: %v", f.Name, err)
			}
			for _, zf := range zr.File {
				if zf.Name == "word/document.xml" {
					rc, _ := zf.Open()
					var b bytes.Buffer
					b.ReadFrom(rc)
					rc.Close()
					doc := b.String()
					if strings.Contains(doc, "APP02 <b>") || !strings.Contains(doc, "Contents") {
						t.Fatalf("%s: document.xml", f.Name)
					}
					for _, m := range regexp.MustCompile(`w:anchor="([^"]+)"`).FindAllStringSubmatch(doc, -1) {
						if !strings.Contains(doc, `w:name="`+m[1]+`"`) {
							t.Fatalf("%s: link to %s has no bookmark", f.Name, m[1])
						}
					}
				}
			}
		case srFormatPDF:
			if !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.Contains(data, []byte("/Outlines")) {
				t.Fatalf("%s: not a PDF with an outline", f.Name)
			}
		}
	}
	// A second write in the same second never replaces the first.
	again, err := writeStatusReports(dir, []string{srKindStatus}, []string{srFormatHTML}, in)
	if err != nil || !strings.HasSuffix(again[0].Name, "-2.html") {
		t.Fatalf("second write: %+v %v", again, err)
	}
	if !strings.HasPrefix(filepath.Base(files[0].Path), "Executive-Summary-All-servers-") {
		t.Fatalf("name: %s", files[0].Path)
	}
	if _, err := writeStatusReports(dir, nil, []string{srFormatHTML}, in); err == nil {
		t.Fatal("no report must be refused")
	}
	if _, err := writeStatusReports(dir, []string{srKindStatus}, []string{"exe"}, in); err == nil {
		t.Fatal("an unknown format must be refused")
	}
}

// TestWriteSampleStatusReports writes the samples for a look when
// SIMM_STATUS_SAMPLES names a folder.
func TestWriteSampleStatusReports(t *testing.T) {
	dir := os.Getenv("SIMM_STATUS_SAMPLES")
	if dir == "" {
		t.Skip("SIMM_STATUS_SAMPLES not set")
	}
	kinds := []string{}
	for _, k := range srKinds {
		kinds = append(kinds, k.ID)
	}
	if _, err := writeStatusReports(dir, kinds, []string{srFormatHTML, srFormatDocx, srFormatPDF}, srSampleInput()); err != nil {
		t.Fatal(err)
	}
}
