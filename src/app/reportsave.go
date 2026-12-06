package main

// Save a copy of a report (2026-12-02, owner: "how can I save the full HTML
// reports that it already generates?"). Every report this application
// writes is already a file in the output folder; Save a copy… puts a copy
// where the operator chooses through Windows' own Save as box. The report
// is named by an /api/open kind from reportCopyKinds only, never by a path
// from the page, and the copy is a byte-for-byte copy of that file.

import (
	"fmt"
	"path/filepath"
	"strings"
)

// reportCopyKind is one report the page can ask to copy.
type reportCopyKind struct {
	Title  string
	Filter string
	Ext    string
}

var reportCopyFilters = map[string]reportCopyKind{
	".html": {"Web page", "Web pages (*.html)\x00*.html;*.htm\x00All files (*.*)\x00*.*\x00\x00", "html"},
	".htm":  {"Web page", "Web pages (*.html)\x00*.html;*.htm\x00All files (*.*)\x00*.*\x00\x00", "html"},
	".docx": {"Word document", "Word documents (*.docx)\x00*.docx\x00All files (*.*)\x00*.*\x00\x00", "docx"},
	".pdf":  {"PDF", "PDF files (*.pdf)\x00*.pdf\x00All files (*.*)\x00*.*\x00\x00", "pdf"},
	".csv":  {"CSV", "CSV files (*.csv)\x00*.csv\x00All files (*.*)\x00*.*\x00\x00", "csv"},
	".txt":  {"Text", "Text files (*.txt)\x00*.txt\x00All files (*.*)\x00*.*\x00\x00", "txt"},
}

// reportCopyKinds are the /api/open kinds a copy may be made of: the
// collection report (just written or loaded in Report Viewer), Discovery's
// readiness and discovery reports, and the files of the last Write reports.
func reportCopyAllowed(kind string) bool {
	switch kind {
	case "html", "docx", "pdf", "summary", "loadedhtml", "loadeddocx", "loadedpdf", "loadedsummary",
		"vmwarereport", "vmwarediscovery", "vmwarereportdocx", "vmwarereportpdf", "vmwarerunbook", "vmwarerunbookdocx", "vmwarerunbookpdf", "replrunbook", "replrunbookdocx", "replrunbookpdf", "hvcheckreport", "hvcheckreportdocx", "hvcheckreportpdf", "comparereport", "comparereportdocx", "comparereportpdf", "asreport":
		return true
	}
	if strings.HasPrefix(kind, "statusreport:") || strings.HasPrefix(kind, "planverify:") || strings.HasPrefix(kind, "planverifydocx:") || strings.HasPrefix(kind, "planverifypdf:") {
		return true
	}
	return false
}

// reportCopyPlan checks the source and gives the Save as box's file type.
func reportCopyPlan(source string) (reportCopyKind, error) {
	if strings.TrimSpace(source) == "" {
		return reportCopyKind{}, fmt.Errorf("that report has not been written yet")
	}
	k, ok := reportCopyFilters[strings.ToLower(filepath.Ext(source))]
	if !ok {
		return reportCopyKind{}, fmt.Errorf("%s is not a report file", filepath.Base(source))
	}
	return k, nil
}

// reportCopyTarget refuses a copy onto the report itself.
func reportCopyTarget(source, chosen string) error {
	if strings.EqualFold(filepath.Clean(source), filepath.Clean(chosen)) {
		return fmt.Errorf("choose another place or name: that is the report itself")
	}
	return nil
}
