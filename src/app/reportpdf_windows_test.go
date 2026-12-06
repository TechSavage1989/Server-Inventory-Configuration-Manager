//go:build windows

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// Edge (or Chrome) prints a report page to a PDF in a profile of its own,
// which is removed afterwards.
func TestInventoryReportPrintsToPDFWithEdge(t *testing.T) {
	found := false
	for _, candidate := range browserCandidates() {
		if _, err := os.Stat(candidate); err == nil {
			found = true
		}
	}
	if !found {
		t.Skip("no Edge or Chrome on this computer")
	}
	t.Setenv("LOCALAPPDATA", t.TempDir())
	dir := t.TempDir()
	html := filepath.Join(dir, "APP01_ServerInventory", "report.html")
	os.MkdirAll(filepath.Dir(html), 0700)
	os.WriteFile(html, []byte(`<!doctype html><html><body><h1>Report</h1><p>Synthetic</p></body></html>`), 0600)
	pdf := filepath.Join(dir, "out", "report.pdf")
	os.MkdirAll(filepath.Dir(pdf), 0700)
	if err := printHTMLToPDF(html, pdf); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(pdf)
	if err != nil || !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Fatalf("not a PDF: %v", err)
	}
	left, _ := filepath.Glob(filepath.Join(browserRuntimeDir(), "Browser-*"))
	if len(left) != 0 {
		t.Fatalf("the print profile was left behind: %v", left)
	}
}
