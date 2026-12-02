package main

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// srRichInput adds an open vCenter and a Hyper-V host, a backup read and
// recorded actions to the sample estate.
func srRichInput(t *testing.T) srInput {
	in := srSampleInput()
	in.Inventories = []*vmInventory{vmReportDemoInventory(), hypervFixtureInventory(t, true)}
	in.EnvCustomers = map[string]string{"vcenter.example.com": "Contoso"}
	in.Backups = []bcRow{{VM: bcVM{Key: "k1", Name: "APP01", NewName: "APP01", CutoverAt: in.Now.Add(-3 * time.Hour)}, LastSuccess: in.Now.Add(-time.Hour), NewCover: []bcCover{{ResourceName: "APP01", PlanName: "Daily servers", Enabled: true}}, Check: hvCheckResult{Status: hvCheckPass}}}
	in.BackupsRead = in.Now.Add(-30 * time.Minute)
	in.Actions = []vmAction{
		{At: in.Now.Add(-4 * time.Hour), VM: "APP01", Action: "Cut over", By: "EXAMPLE\\ops", Result: "done", Where: "Contoso wave 1"},
		{At: in.Now.Add(-48 * time.Hour), VM: "WEB03", Action: "Sync now", By: "EXAMPLE\\ops", Result: "failed", Text: "The datastore did not answer."},
	}
	return in
}

func TestStatusReportsDescribeTheEnvironmentAsItRunsNow(t *testing.T) {
	in := srRichInput(t)
	for _, kind := range []string{srKindAsBuilt, srKindCapacity, srKindHardware, srKindStorage, srKindNetwork, srKindLicensing} {
		doc, err := srBuild(kind, in)
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		text := srDocText(doc)
		if !strings.Contains(text, "vcenter.example.com") && !strings.Contains(doc.Subtitle+strings.Join(srFactText(doc), " "), "vcenter.example.com") {
			t.Fatalf("%s does not name the vCenter:\n%s", kind, text)
		}
		for _, s := range doc.Sections {
			if s.Level == 1 && s.Part == "" {
				t.Fatalf("%s: section %q has no part, so it cannot be left out", kind, s.Title)
			}
		}
	}
	lic, _ := srBuild(srKindLicensing, in)
	for _, inv := range in.Inventories {
		for _, l := range inv.Licenses {
			if len(l.Key) > 10 && strings.Contains(srDocText(lic), l.Key) && l.Key != vmMaskLicenseKey(l.Key) {
				t.Fatal("a license key must stay masked")
			}
		}
	}
	only := in
	only.Options = srOptions{Environment: "vcenter.example.com"}
	doc, err := srBuild(srKindAsBuilt, only)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range doc.Sections {
		if strings.Contains(s.Title, in.Inventories[1].Server) || strings.Contains(s.Group, in.Inventories[1].Server) || (s.Group != "" && !strings.Contains(s.Group, "vcenter.example.com")) {
			t.Fatalf("a chosen environment must leave the others out: %s / %s", s.Group, s.Title)
		}
	}
	empty := srSampleInput()
	doc, _ = srBuild(srKindAsBuilt, empty)
	if !strings.Contains(srDocText(doc), "Discovery") {
		t.Fatalf("with nothing open the report says how to open one: %s", srDocText(doc))
	}
}

func srFactText(doc srDoc) []string {
	out := []string{}
	for _, f := range doc.Facts {
		out = append(out, f[0]+": "+f[1])
	}
	return out
}

func TestStatusReportsOfOperations(t *testing.T) {
	in := srRichInput(t)
	back, _ := srBuild(srKindBackups, in)
	if !strings.Contains(srDocText(back), "Daily servers") {
		t.Fatalf("backups: %s", srDocText(back))
	}
	none := srSampleInput()
	back, _ = srBuild(srKindBackups, none)
	if !strings.Contains(srDocText(back), "Backups and identity") {
		t.Fatalf("no backup read says where to sign in: %s", srDocText(back))
	}
	log, _ := srBuild(srKindChangeLog, in)
	if text := srDocText(log); !strings.Contains(text, "Cut over") || !strings.Contains(text, "WEB03") {
		t.Fatalf("change log: %s", text)
	}
	ranged := in
	ranged.Options = srOptions{Since: in.Now.Add(-24 * time.Hour).Format("2006-01-02")}
	log, err := srBuild(srKindChangeLog, ranged)
	if err != nil {
		t.Fatal(err)
	}
	if text := srDocText(log); strings.Contains(text, "WEB03") || !strings.Contains(text, "APP01") {
		t.Fatalf("the date range must leave older actions out: %s", text)
	}
	for _, kind := range []string{srKindRoles, srKindRollbacks, srKindSchedule, srKindCustomers} {
		doc, err := srBuild(kind, in)
		if err != nil || len(doc.Sections) == 0 {
			t.Fatalf("%s: %v", kind, err)
		}
	}
	roles, _ := srBuild(srKindRoles, in)
	if !strings.Contains(srDocText(roles), "APP01") {
		t.Fatalf("roles: %s", srDocText(roles))
	}
}

func TestStatusReportOptionsShapeWhatIsShown(t *testing.T) {
	in := srRichInput(t)
	base, _ := srBuild(srKindStatus, in)
	in.Options = srOptions{Group: "customer", Sort: "name", Title: "Weekly <review>", PreparedFor: "Contoso", PreparedBy: "EXAMPLE\\ops", Notes: "Cutovers continue Friday.", HideColumns: []string{"Last copy"}}
	doc, err := srBuild(srKindStatus, in)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(doc.Title, "Weekly <review>") || !strings.Contains(strings.Join(srFactText(doc), "\n"), "Prepared for: Contoso") {
		t.Fatalf("title and cover: %s %v", doc.Title, srFactText(doc))
	}
	if doc.Sections[0].Blocks[0].Text != "Cutovers continue Friday." {
		t.Fatalf("notes come first: %+v", doc.Sections[0])
	}
	groups := 0
	for _, s := range doc.Sections {
		if s.Level == 2 && (strings.Contains(s.Title, "Contoso") || strings.Contains(s.Title, "Fabrikam")) {
			groups++
		}
		for _, b := range s.Blocks {
			if b.Table != nil {
				for _, c := range b.Table.Columns {
					if c == "Last copy" {
						t.Fatal("a hidden column must be left out")
					}
				}
			}
		}
	}
	if groups < 2 {
		t.Fatalf("grouping by customer makes a section per customer: %d", groups)
	}
	skip := srRichInput(t)
	part := ""
	for _, s := range base.Sections {
		if s.Level == 1 && s.Part != "" {
			part = s.Part
			break
		}
	}
	skip.Options = srOptions{Skip: []string{srKindStatus + ":" + part}}
	doc, _ = srBuild(srKindStatus, skip)
	for _, s := range doc.Sections {
		if s.Part == part {
			t.Fatalf("a skipped part must be left out: %s", part)
		}
	}
	sum := srRichInput(t)
	sum.Options = srOptions{Detail: "summary", NoCharts: true}
	doc, _ = srBuild(srKindAsBuilt, sum)
	for _, s := range doc.Sections {
		if s.Level == 2 {
			t.Fatal("summary detail keeps chapters only")
		}
		for _, b := range s.Blocks {
			if b.Kind == "chart" {
				t.Fatal("charts must be left out")
			}
			if b.Table != nil && len(b.Table.Rows) > srSummaryRows {
				t.Fatalf("summary tables keep %d rows", srSummaryRows)
			}
		}
	}
	for _, bad := range []srOptions{{Detail: "huge"}, {Group: "nope"}, {Sort: "x"}, {Theme: "neon"}, {Accent: "pink"}, {Since: "yesterday"}, {Logo: "relative.png"}, {Logo: `C:\a\..\b.png`}, {Title: strings.Repeat("x", 200)}, {Since: "2026-12-02", Until: "2026-12-01"}} {
		b := srRichInput(t)
		b.Options = bad
		if _, err := srBuild(srKindStatus, b); err == nil {
			t.Fatalf("option %+v must be refused", bad)
		}
	}
}

func TestStatusReportsWriteExcelJSONAndMarkdown(t *testing.T) {
	dir := t.TempDir()
	in := srRichInput(t)
	logo := filepath.Join(dir, "logo.png")
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR\x00\x00\x00\x02\x00\x00\x00\x01\x08\x02\x00\x00\x00\x00\x00\x00\x00")
	if err := os.WriteFile(logo, png, 0600); err != nil {
		t.Fatal(err)
	}
	in.Options = srOptions{Logo: logo, Accent: "teal", Theme: "dark"}
	files, err := writeStatusReports(dir, []string{srKindStatus, srKindAsBuilt}, []string{srFormatMD, srFormatJSON, srFormatXLSX, srFormatHTML, srFormatDocx}, in)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 10 || files[0].Format != srFormatHTML || files[2].Format != srFormatXLSX {
		t.Fatalf("files: %+v", files)
	}
	for _, f := range files {
		data, err := os.ReadFile(f.Path)
		if err != nil {
			t.Fatal(err)
		}
		switch f.Format {
		case srFormatXLSX:
			z, err := zip.OpenReader(f.Path)
			if err != nil {
				t.Fatal(err)
			}
			names := map[string]string{}
			for _, zf := range z.File {
				r, _ := zf.Open()
				var b strings.Builder
				buf := make([]byte, 1<<16)
				for {
					n, err := r.Read(buf)
					b.Write(buf[:n])
					if err != nil {
						break
					}
				}
				r.Close()
				names[zf.Name] = b.String()
			}
			z.Close()
			if !strings.Contains(names["xl/workbook.xml"], `name="Summary"`) || names["xl/worksheets/sheet2.xml"] == "" || !strings.Contains(names["xl/worksheets/sheet2.xml"], "autoFilter") {
				t.Fatalf("workbook: %v", names["xl/workbook.xml"])
			}
			for name, body := range names {
				if strings.Contains(body, "<f>") || strings.Contains(body, "<b>") && strings.HasPrefix(name, "xl/worksheets") {
					t.Fatalf("%s holds a formula or unescaped markup", name)
				}
			}
		case srFormatJSON:
			var out struct {
				Format string `json:"format"`
				Report srDoc  `json:"report"`
			}
			if err := json.Unmarshal(data, &out); err != nil || out.Format != "status-report" || out.Report.Title == "" {
				t.Fatalf("json: %v %+v", err, out)
			}
			if strings.Contains(string(data), "iVBOR") {
				t.Fatal("the JSON must not carry the logo")
			}
		case srFormatMD:
			if !strings.HasPrefix(string(data), "# ") || !strings.Contains(string(data), "| --- |") || strings.Contains(string(data), "APP02 <b>") {
				t.Fatalf("markdown: %.400s", data)
			}
		case srFormatHTML:
			page := string(data)
			if !strings.Contains(page, `data-theme="dark"`) || !strings.Contains(page, "data:image/png;base64,") || strings.Contains(page, "http://") && strings.Contains(page, "src=\"http") {
				t.Fatal("the web page must carry the theme and the logo inline")
			}
		case srFormatDocx:
			z, err := zip.OpenReader(f.Path)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, zf := range z.File {
				if zf.Name == "word/media/logo.png" {
					found = true
				}
			}
			z.Close()
			if !found {
				t.Fatal("the Word file must hold the logo")
			}
		}
	}
	again, err := writeStatusReports(dir, []string{srKindStatus}, []string{srFormatXLSX}, in)
	if err != nil || again[0].Path == files[2].Path {
		t.Fatalf("a file is never replaced: %v %+v", err, again)
	}
	bad := in
	bad.Options = srOptions{Logo: filepath.Join(dir, "missing.png")}
	if _, err := writeStatusReports(dir, []string{srKindStatus}, []string{srFormatHTML}, bad); err == nil {
		t.Fatal("a missing logo must be refused")
	}
}

func TestStatusReportSheetNamesAreValid(t *testing.T) {
	used := map[string]bool{}
	for _, title := range []string{"Hosts: vcenter/example [1]", "Hosts: vcenter/example [1]", strings.Repeat("Long name ", 10), "", "Summary"} {
		name := srSheetName(title, used)
		if name == "" || len([]rune(name)) > 31 || strings.ContainsAny(name, `[]:*?/\`) {
			t.Fatalf("bad sheet name %q", name)
		}
	}
	if len(used) != 5 {
		t.Fatalf("sheet names must be unique: %v", used)
	}
	if srColName(0) != "A" || srColName(25) != "Z" || srColName(26) != "AA" {
		t.Fatal("column names")
	}
}
