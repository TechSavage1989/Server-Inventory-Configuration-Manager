//go:build windows

package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

// reportPrintLimit is how long one report may take to print.
const reportPrintLimit = 3 * time.Minute

var reportPrintMu sync.Mutex

// inventoryReportPDF returns the PDF of a server inventory report web page,
// printing it again when it is missing or older than the page.
func (a *application) inventoryReportPDF(htmlPath string) (string, error) {
	if strings.TrimSpace(htmlPath) == "" {
		return "", errors.New("no report is open")
	}
	page, err := os.Stat(htmlPath)
	if err != nil {
		return "", fmt.Errorf("the report web page could not be read: %v", err)
	}
	pdfPath := inventoryPDFPath(a.vmwareOutputRoot(), htmlPath)
	reportPrintMu.Lock()
	defer reportPrintMu.Unlock()
	if done, err := os.Stat(pdfPath); err == nil && done.Size() > 0 && !done.ModTime().Before(page.ModTime()) {
		return pdfPath, nil
	}
	if err := os.MkdirAll(filepath.Dir(pdfPath), 0700); err != nil {
		return "", err
	}
	return pdfPath, printHTMLToPDF(htmlPath, pdfPath)
}

// printHTMLToPDF prints one page to a PDF with Edge or Chrome, headless,
// in a fresh profile of the application's own that is closed and removed
// afterwards. The PDF is written to a temporary name first, so a failed
// print never leaves half a file under the real name.
func printHTMLToPDF(htmlPath, pdfPath string) error {
	browser := ""
	for _, candidate := range browserCandidates() {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			browser = candidate
			break
		}
	}
	if browser == "" {
		return errors.New("Microsoft Edge or Google Chrome is needed to make the PDF and neither was found on this computer")
	}
	id := make([]byte, 24)
	if _, err := rand.Read(id); err != nil {
		return err
	}
	profile := filepath.Join(browserRuntimeDir(), "Browser-"+hex.EncodeToString(id))
	if err := os.MkdirAll(profile, 0700); err != nil {
		return err
	}
	defer func() {
		_ = closeScopedBrowser(profile)
		_ = os.RemoveAll(profile)
	}()
	temp := pdfPath + ".printing"
	_ = os.Remove(temp)
	ctx, cancel := context.WithTimeout(context.Background(), reportPrintLimit)
	defer cancel()
	command := exec.CommandContext(ctx, browser, reportPrintArguments(profile, temp, htmlPath)...)
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	output, runErr := command.CombinedOutput()
	info, statErr := os.Stat(temp)
	if statErr != nil || info.Size() == 0 {
		_ = os.Remove(temp)
		if ctx.Err() != nil {
			return fmt.Errorf("the browser did not finish the PDF within %s", reportPrintLimit)
		}
		detail := strings.TrimSpace(string(output))
		if len(detail) > 600 {
			detail = detail[len(detail)-600:]
		}
		if runErr != nil {
			detail = strings.TrimSpace(runErr.Error() + " " + detail)
		}
		return fmt.Errorf("the browser did not write the PDF; a browser policy may turn headless printing off (%s)", detail)
	}
	_ = os.Remove(pdfPath)
	return os.Rename(temp, pdfPath)
}
