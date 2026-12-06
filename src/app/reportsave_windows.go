package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// reportCopySource resolves a report's file from its /api/open kind.
func (a *application) reportCopySource(kind string) string {
	a.mu.Lock()
	state := a.state
	loaded, loadedDocx, loadedSummary := a.loadedReportPath, a.loadedReportDocxPath, a.loadedReportSummaryPath
	a.mu.Unlock()
	switch kind {
	case "html":
		return state.HtmlReportPath
	case "docx":
		return state.DocxReportPath
	case "summary":
		return state.SummaryTextPath
	case "loadedhtml":
		return loaded
	case "loadeddocx":
		return loadedDocx
	case "loadedsummary":
		return loadedSummary
	case "pdf", "loadedpdf":
		source := state.HtmlReportPath
		if kind == "loadedpdf" {
			source = loaded
		}
		pdf, err := a.inventoryReportPDF(source)
		if err != nil {
			return ""
		}
		return pdf
	}
	target, folder, known := a.vmwareOpenTarget(kind)
	if !known || folder {
		return ""
	}
	return target
}

// handleReportCopy answers POST {kind}: Windows' Save as box, then a copy of
// that report where the operator chose.
func (a *application) handleReportCopy(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	var input struct {
		Kind string `json:"kind"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	kind := strings.ToLower(strings.TrimSpace(input.Kind))
	if !reportCopyAllowed(kind) {
		writeUserError(response, http.StatusBadRequest, &userMsg{Say: "That is not a report this application can copy.", Do: "Use Save a copy… beside the report."})
		return
	}
	source := a.reportCopySource(kind)
	plan, err := reportCopyPlan(source)
	if err == nil {
		if info, statErr := os.Stat(source); statErr != nil || info.IsDir() {
			err = statErr
			if err == nil {
				err = os.ErrNotExist
			}
		}
	}
	if err != nil {
		writeUserError(response, http.StatusNotFound, &userMsg{Say: "The report file was not found.", Do: "Write or load the report again, then save a copy.", Details: err.Error()})
		return
	}
	if !a.beginCriticalOperation() {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "An update is being installed."})
		return
	}
	defer a.endCriticalOperation()
	home, _ := os.UserHomeDir()
	selected, ok, err := chooseSaveFile("Save a copy of the report", plan.Filter, filepath.Join(home, "Documents"), filepath.Base(source), plan.Ext)
	if err != nil {
		writeUserError(response, http.StatusInternalServerError, &userMsg{Say: "The Save as box could not open.", Do: "Use Open folder and copy the file from there.", Details: err.Error()})
		return
	}
	if !ok {
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "cancelled": true})
		return
	}
	if err := reportCopyTarget(source, selected); err != nil {
		writeUserError(response, http.StatusBadRequest, &userMsg{Say: "The copy was not saved.", Do: "Choose another place or name.", Details: err.Error()})
		return
	}
	if err := copyFile(source, selected); err != nil {
		writeUserError(response, http.StatusInternalServerError, &userMsg{Say: "The copy was not saved.", Do: "Check you can write to that folder, then try again.", Details: err.Error()})
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "path": selected})
}
