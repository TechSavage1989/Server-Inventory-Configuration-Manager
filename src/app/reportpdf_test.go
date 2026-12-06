package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInventoryPDFIsNamedAfterItsPackageAndWrittenOutsideIt(t *testing.T) {
	root := filepath.Join("out")
	html := filepath.Join("out", "APP01_ServerInventory_20261206_0100", "APP01-Report.html")
	got := inventoryPDFPath(root, html)
	if filepath.Dir(got) != filepath.Join(root, inventoryPDFFolder) || !strings.HasSuffix(got, "APP01_ServerInventory_20261206_0100-APP01-Report.pdf") {
		t.Fatalf("pdf path %s", got)
	}
	if u := fileURLFor(`C:\Out\A B\r.html`); u != "file:///C:/Out/A%20B/r.html" {
		t.Fatalf("drive url %s", u)
	}
	if u := fileURLFor(`\\srv\share\r.html`); u != "file://srv/share/r.html" {
		t.Fatalf("unc url %s", u)
	}
	args := strings.Join(reportPrintArguments("P", "O.pdf", `C:\r.html`), " ")
	for _, want := range []string{"--headless", "--user-data-dir=P", "--print-to-pdf=O.pdf", "--disable-extensions"} {
		if !strings.Contains(args, want) {
			t.Fatalf("arguments lack %s: %s", want, args)
		}
	}
}

// The report's print layout reaches the PDF: its beforeprint handler runs.
func TestHeadlessPrintRunsTheReportsPrintLayout(t *testing.T) {
	browser := os.Getenv("SIMM_TEST_CHROMIUM")
	if browser == "" {
		if _, err := os.Stat("/opt/pw-browsers/chromium"); err == nil {
			browser = "/opt/pw-browsers/chromium"
		}
	}
	if browser == "" {
		t.Skip("no Chromium to print with")
	}
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("no pdftotext")
	}
	dir := t.TempDir()
	html := filepath.Join(dir, "r.html")
	os.WriteFile(html, []byte(`<html><body><div id="x">screen</div><script>addEventListener('beforeprint',function(){document.getElementById('x').textContent='PRINT LAYOUT';});</script></body></html>`), 0600)
	pdf := filepath.Join(dir, "r.pdf")
	args := append([]string{"--no-sandbox"}, reportPrintArguments(filepath.Join(dir, "profile"), pdf, html)...)
	args[len(args)-1] = "file://" + html
	if out, err := exec.Command(browser, args...).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	text, err := exec.Command("pdftotext", pdf, "-").Output()
	if err != nil || !strings.Contains(string(text), "PRINT LAYOUT") {
		t.Fatalf("pdf text %q %v", text, err)
	}
}
