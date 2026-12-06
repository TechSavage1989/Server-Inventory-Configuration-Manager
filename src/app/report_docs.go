package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Word and PDF versions of reports that were written only as web pages:
// a plan VM's copy verification and Compare before and after. Each is
// built as an srDoc and drawn by the status report's Word and PDF
// renderers, so every report can be exported as a web page, Word and PDF.

// writeReportDocs writes doc as Word and PDF beside base (a path without
// an extension). An existing file is never replaced.
func writeReportDocs(base string, doc srDoc, version string) error {
	for _, ext := range []string{".docx", ".pdf"} {
		if _, err := os.Stat(base + ext); err == nil {
			return fmt.Errorf("%s%s already exists", base, ext)
		}
	}
	if err := writeStatusReportDocx(base+".docx", doc, version); err != nil {
		return err
	}
	return writeStatusReportPDF(base+".pdf", doc, version)
}

func vmVerifyReportDoc(report vmVerifyReport) srDoc {
	verdict, tone := "Passed", srGood
	if !report.Passed {
		verdict, tone = "Failed", srBad
	}
	when := func(t time.Time) string {
		if t.IsZero() {
			return "not recorded"
		}
		return uiWhenSec(t) + " " + uiZone(t)
	}
	sub := report.Subject
	if report.Plan != "" {
		sub += " · migration plan " + report.Plan
	}
	if report.Where != "" {
		sub += " · " + report.Where
	}
	doc := srDoc{Kind: "verification", Title: report.Title, Subtitle: sub, Generated: report.Ended, Generator: vmReportGeneratorLine}
	if doc.Generated.IsZero() {
		doc.Generated = report.Started
	}
	doc.Facts = [][2]string{{"Result", verdict}, {"Started", when(report.Started)}, {"Ended", when(report.Ended)}, {"Summary", vmVerifySummary(report)}}
	passed, failed := 0, 0
	t := &srTable{ID: "disks", Columns: []string{"Disk copy", "Result", "Size", "Chunks checked", "Differ", "Never copied", "Last copied"}, Weights: []int{4, 2, 1, 2, 1, 1, 2}}
	for _, d := range report.Disks {
		result, rt := "Passed", srGood
		if d.Passed {
			passed++
		} else {
			failed++
			result, rt = "Failed", srBad
			if d.Error != "" {
				result += ": " + d.Error
			}
		}
		t.Rows = append(t.Rows, srRow{Cells: []srCell{{Text: d.Label, Bold: true}, {Text: result, Tone: rt}, {Text: vmFormatBytes(d.Size)},
			{Text: fmt.Sprintf("%d of %d", d.Checked, d.Chunks)}, {Text: fmt.Sprint(d.Differ)}, {Text: fmt.Sprint(d.NotCopied)}, {Text: when(d.CopiedAt)}}})
	}
	doc.Tiles = []srTile{{Value: verdict, Label: "Result", Tone: tone}, {Value: fmt.Sprint(passed), Label: "Disks passed", Tone: srGood}, {Value: fmt.Sprint(failed), Label: "Disks failed", Tone: srBad}}
	doc.Sections = []srSection{{ID: "disks", Title: "Disk copies", Level: 1, Wide: true, Lead: vmVerifySummary(report), Blocks: []srBlock{{Kind: "table", Table: t},
		{Kind: "note", Text: "How this was checked: every chunk of each copy was read back and its SHA-256 compared with the hash recorded when that chunk was written by the copy. Nothing on the copy, its record or the source was changed."}}}}
	return doc
}

func compareChangeDetails(c compareChange) string {
	parts := []string{}
	for _, f := range c.Fields {
		parts = append(parts, f.Name+": "+f.Before+" → "+f.After)
	}
	return strings.Join(parts, "; ")
}

func compareReportDoc(result *compareResult) srDoc {
	doc := srDoc{Kind: "compare", Title: "Before and after: " + result.Before.Computer + " and " + result.After.Computer,
		Subtitle: "What changed between two inventories", Generated: result.ComparedAt, Generator: vmReportGeneratorLine}
	if doc.Generated.IsZero() {
		doc.Generated = time.Now()
	}
	doc.Facts = [][2]string{{"Before", result.Before.Computer + " · " + result.Before.CollectedAt}, {"After", result.After.Computer + " · " + result.After.CollectedAt},
		{"Operating system", result.Before.OS + " → " + result.After.OS}}
	doc.Tiles = []srTile{{Value: fmt.Sprint(result.AttentionCount), Label: "Need attention", Tone: srBad}, {Value: fmt.Sprint(result.ExpectedCount), Label: "Expected after a move", Tone: srWarn}, {Value: fmt.Sprint(result.ChangeCount), Label: "Changes in total"}}
	tone := func(c compareChange) string {
		if c.Important {
			return srBad
		}
		if c.Expected {
			return srWarn
		}
		return ""
	}
	attention := srSection{ID: "attention", Title: "Needs attention", Level: 1, Wide: true}
	if len(result.Attention) == 0 {
		attention.Blocks = []srBlock{{Kind: "para", Text: "Nothing needs attention: no running services stopped, and no addresses, shares, volumes, listening ports or applications disappeared."}}
	} else {
		t := &srTable{ID: "attention", Columns: []string{"Area", "Change", "Item", "Details"}, Weights: []int{2, 1, 3, 5}}
		for _, c := range result.Attention {
			t.Rows = append(t.Rows, srRow{Cells: []srCell{{Text: c.Label}, {Text: c.Kind, Tone: srBad}, {Text: c.Item, Bold: true}, {Text: compareChangeDetails(c)}}})
		}
		attention.Blocks = []srBlock{{Kind: "table", Table: t}}
	}
	areas := &srTable{ID: "areas", Columns: []string{"Area", "Before", "After", "Added", "Removed", "Changed", "Expected"}, Weights: []int{3, 1, 1, 1, 1, 1, 1}}
	for _, d := range result.Datasets {
		if !d.Available {
			areas.Rows = append(areas.Rows, srRow{Cells: []srCell{{Text: d.Label}, {Text: d.Note}, {}, {}, {}, {}, {}}})
			continue
		}
		areas.Rows = append(areas.Rows, srRow{Cells: []srCell{{Text: d.Label, Bold: true}, {Text: fmt.Sprint(d.BeforeCount)}, {Text: fmt.Sprint(d.AfterCount)},
			{Text: fmt.Sprint(d.Added)}, {Text: fmt.Sprint(d.Removed)}, {Text: fmt.Sprint(d.Changed)}, {Text: fmt.Sprint(d.Expected)}}})
	}
	doc.Sections = []srSection{attention, {ID: "areas", Title: "By area", Level: 1, Wide: true, Blocks: []srBlock{{Kind: "table", Table: areas}}}}
	for i, d := range result.Datasets {
		if len(d.Changes) == 0 {
			continue
		}
		t := &srTable{ID: fmt.Sprintf("c%d", i+1), Columns: []string{"Change", "Item", "Details"}, Weights: []int{1, 3, 5}}
		for _, c := range d.Changes {
			kind := c.Kind
			if c.Expected {
				kind += " (expected)"
			}
			t.Rows = append(t.Rows, srRow{Cells: []srCell{{Text: kind, Tone: tone(c)}, {Text: c.Item, Bold: true}, {Text: compareChangeDetails(c)}}})
		}
		doc.Sections = append(doc.Sections, srSection{ID: "d-" + d.Key, Title: d.Label, Level: 1, Wide: true, Blocks: []srBlock{{Kind: "table", Table: t}}})
	}
	if result.Truncated {
		doc.Sections = append(doc.Sections, srSection{ID: "note", Title: "About this report", Level: 1, Blocks: []srBlock{{Kind: "note", Text: fmt.Sprintf("Long lists were shortened to %d changes per area. The CSV file lists them all.", compareMaxChanges)}}})
	}
	return doc
}
