package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestVerifyAndCompareReportsAlsoWriteWordAndPDF(t *testing.T) {
	folder := t.TempDir()
	report := vmVerifyReport{Title: "Copy verification: APP01", Subject: "APP01", Plan: "Wave 1", Started: time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC), Ended: time.Date(2026, 12, 6, 9, 5, 0, 0, time.UTC),
		Disks: []vmVerifyDiskResult{{Label: `C:\Copies\APP01.vhdx`, Size: 8 << 20, Chunks: 2, Checked: 2, Passed: true}}, Passed: true}
	path, err := vmWriteVerifyReport(folder, report)
	if err != nil {
		t.Fatal(err)
	}
	base := strings.TrimSuffix(path, ".html")
	for _, ext := range []string{".docx", ".pdf"} {
		data, err := os.ReadFile(base + ext)
		if err != nil || len(data) < 200 {
			t.Fatalf("%s: %v", ext, err)
		}
	}
	result := &compareResult{Before: comparePackage{Computer: "OLD01"}, After: comparePackage{Computer: "NEW01"}, AttentionCount: 1, ChangeCount: 2,
		Attention: []compareChange{{Label: "Services", Kind: "changed", Item: "Spooler", Important: true, Fields: []compareField{{Name: "State", Before: "Running", After: "Stopped"}}}},
		Datasets:  []compareDatasetResult{{Key: "services", Label: "Services", Available: true, BeforeCount: 3, AfterCount: 3, Changed: 1, Changes: []compareChange{{Label: "Services", Kind: "changed", Item: "Spooler", Important: true}}}, {Key: "printers", Label: "Printers", Note: "Not in the package"}}}
	cbase := filepath.Join(folder, "compare", "Before-After-Comparison")
	os.MkdirAll(filepath.Dir(cbase), 0700)
	if err := writeReportDocs(cbase, compareReportDoc(result), ""); err != nil {
		t.Fatal(err)
	}
	for _, ext := range []string{".docx", ".pdf"} {
		if info, err := os.Stat(cbase + ext); err != nil || info.Size() < 200 {
			t.Fatalf("compare %s: %v", ext, err)
		}
	}
	if err := writeReportDocs(cbase, compareReportDoc(result), ""); err == nil {
		t.Fatal("an existing report was replaced")
	}
}
