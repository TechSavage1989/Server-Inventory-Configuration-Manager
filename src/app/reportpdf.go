package main

import (
	"net/url"
	"path/filepath"
	"strings"
)

// The server inventory report is written by the protected collector as a
// web page and Word (rule 16), so its PDF is printed from that web page by
// the browser the application already uses, headless, with a fresh profile
// of its own: the report's own print layout (every section open) becomes
// the PDF. The PDF is written outside the package, under the output folder's
// Report-PDFs, because restore checks every file of a package against its
// manifest.

const inventoryPDFFolder = "Report-PDFs"

// inventoryPDFPath names the PDF of a report web page: the package folder's
// name (the report sits inside it) and the page's own name.
func inventoryPDFPath(outputRoot, htmlPath string) string {
	page := strings.TrimSuffix(filepath.Base(htmlPath), filepath.Ext(htmlPath))
	pkg := filepath.Base(filepath.Dir(htmlPath))
	name := page
	if pkg != "" && pkg != "." && pkg != string(filepath.Separator) && !strings.EqualFold(pkg, page) {
		name = pkg + "-" + page
	}
	return filepath.Join(outputRoot, inventoryPDFFolder, vmVerifyFileName(name)+".pdf")
}

// fileURLFor turns a Windows path (drive or UNC) into a file URL.
func fileURLFor(path string) string {
	slashed := strings.ReplaceAll(path, `\`, "/")
	if strings.HasPrefix(slashed, "//") {
		rest := strings.TrimPrefix(slashed, "//")
		host, tail, _ := strings.Cut(rest, "/")
		return (&url.URL{Scheme: "file", Host: host, Path: "/" + tail}).String()
	}
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed
	}
	return (&url.URL{Scheme: "file", Path: slashed}).String()
}

// reportPrintArguments are the browser's arguments for printing one page to
// a PDF: headless, a profile of its own, no extensions or sync, no header or
// footer (both spellings, for Edge 109 on Windows Server 2012), and time for
// the report's script to lay the page out for print.
func reportPrintArguments(profile, pdfPath, htmlPath string) []string {
	return []string{"--headless", "--disable-gpu", "--no-first-run", "--no-default-browser-check", "--disable-extensions", "--disable-sync",
		"--disable-default-apps", "--disable-background-mode", "--user-data-dir=" + profile, "--no-pdf-header-footer", "--print-to-pdf-no-header",
		"--run-all-compositor-stages-before-draw", "--virtual-time-budget=15000", "--print-to-pdf=" + pdfPath, fileURLFor(htmlPath)}
}
