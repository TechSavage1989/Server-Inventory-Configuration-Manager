package main

import "testing"

func TestReportCopyTakesOnlyReportsByKind(t *testing.T) {
	for _, k := range []string{"loadedhtml", "loadeddocx", "vmwarereport", "vmwarereportpdf", "statusreport:3", "asreport"} {
		if !reportCopyAllowed(k) {
			t.Fatalf("%s must be allowed", k)
		}
	}
	for _, k := range []string{"", "folder", "zip", "log", "vmlog:APP01", "receiverlog", "C:\\Windows\\win.ini", "supportbundle"} {
		if reportCopyAllowed(k) {
			t.Fatalf("%s must be refused", k)
		}
	}
	if _, err := reportCopyPlan(""); err == nil {
		t.Fatal("a report not written yet must be refused")
	}
	if _, err := reportCopyPlan(`C:\out\x.exe`); err == nil {
		t.Fatal("only report files are copied")
	}
	if k, err := reportCopyPlan(`C:\out\Report.HTML`); err != nil || k.Ext != "html" {
		t.Fatalf("%+v %v", k, err)
	}
	if reportCopyTarget(`C:\out\r.html`, `c:\OUT\r.html`) == nil {
		t.Fatal("a copy onto the report itself must be refused")
	}
	if reportCopyTarget(`C:\out\r.html`, `D:\keep\r.html`) != nil {
		t.Fatal("another place is fine")
	}
}
