//go:build windows

package main

// /api/customers: the customer and site labels (customers.go). GET lists
// them; POST {targets:[{kind,id}] or tags:["plan:ID",...], customer} sets
// or (with an empty customer) clears them. Labels change nothing but how
// lists are grouped, filtered and titled.

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (a *application) customerStore() *customerStore {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.customers == nil {
		a.customers = newCustomerStore(a.update.settingsDir)
	}
	return a.customers
}

// customerFor is the label of a Discovery server ("" when it has none).
func (a *application) customerForServer(server string) string {
	return a.customerStore().Snapshot().ForServer(server)
}

func (a *application) handleCustomers(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	store := a.customerStore()
	if request.Method == http.MethodGet {
		tags := store.Snapshot()
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "names": tags.Names(), "tags": tags})
		return
	}
	var input struct {
		Targets  []customerTarget `json:"targets"`
		Tags     []string         `json:"tags"`
		Customer string           `json:"customer"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	targets := append([]customerTarget{}, input.Targets...)
	seen := map[string]bool{}
	for _, key := range input.Tags {
		t, ok := parseCustomerTagKey(key)
		if !ok {
			writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "One of the chosen rows cannot take a customer."})
			return
		}
		if !seen[key] {
			seen[key] = true
			targets = append(targets, t)
		}
	}
	name, err := store.Set(targets, input.Customer)
	if err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	tags := store.Snapshot()
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "customer": name, "names": tags.Names(), "tags": tags})
}

// handleServersReport writes the status report of one customer (or of
// everything) into the output folder's Status-Reports folder: HTML and CSV
// of the rows All jobs and servers lists. POST {customer}; "" is every
// server and "\u0000none" the servers with no customer.
func (a *application) handleServersReport(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	var input struct {
		Customer string   `json:"customer"`
		Kinds    []string `json:"kinds"`
		Formats  []string `json:"formats"`
		// Preview builds one report for the page to show and writes nothing.
		Preview string `json:"preview"`
		// List answers the reports and formats the picker offers.
		List bool `json:"list"`
		// Options are how the reports are drawn and what they hold.
		Options srOptions `json:"options"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	customer := input.Customer
	if customer != asCustomerNone {
		customer = cleanCustomerName(customer)
	}
	if input.List {
		a.mu.Lock()
		invs := a.vmware.inventories()
		a.mu.Unlock()
		envs := []map[string]string{}
		for _, inv := range invs {
			envs = append(envs, map[string]string{"server": inv.Server, "type": inv.ServerType, "name": srEnvTitle(inv)})
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "kinds": srKinds, "formats": srFormatList(), "options": srOptionChoices(), "environments": envs})
		return
	}
	if input.Preview != "" || len(input.Kinds) > 0 {
		a.writeStatusReportsFor(response, customer, input.Kinds, input.Formats, input.Preview, input.Options)
		return
	}
	rows, _, _, _ := a.asRows()
	now := time.Now()
	model := asReportBuild(rows, customer, now)
	page, err := asReportHTML(model)
	if err != nil {
		writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "The report could not be written: " + err.Error()})
		return
	}
	folder := filepath.Join(a.vmwareOutputRoot(), "Status-Reports")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "The folder " + folder + " could not be made: " + err.Error()})
		return
	}
	base := filepath.Join(folder, asReportFileName(customer, now))
	if err := os.WriteFile(base+".html", page, 0o600); err != nil {
		writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "The report could not be written: " + err.Error()})
		return
	}
	header, csvRows := asReportCSV(model)
	if err := writeCSVFile(base+".csv", header, csvRows); err != nil {
		writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "The CSV could not be written: " + err.Error()})
		return
	}
	a.mu.Lock()
	a.servers.report = base + ".html"
	a.mu.Unlock()
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "path": base + ".html", "rows": len(model.Rows)})
}

// statusReportInput gathers what the status reports read.
func (a *application) statusReportInput(customer string, options srOptions) srInput {
	rows, _, _, runner := a.asRows()
	in := srInput{Rows: rows, Customer: customer, Now: time.Now(), Version: appVersion, Options: options}
	if runner != nil {
		in.Plans, _, _ = runner.View()
		a.decoratePlanRoles(in.Plans)
	}
	in.Fixups = a.fixups.List()
	in.RoleChecks = a.roleChecks.List()
	a.mu.Lock()
	if store := a.rbStoreLocked(); store != nil {
		if list, err := store.List(); err == nil {
			in.Rollbacks = list
		}
	}
	in.Inventories = a.vmware.inventories()
	a.mu.Unlock()
	in.EnvCustomers = map[string]string{}
	for server, name := range a.customerStore().Snapshot().Servers {
		in.EnvCustomers[strings.ToLower(server)] = name
	}
	if bc := a.bcState(); !bc.ReadAt.IsZero() {
		in.Backups, in.BackupsRead = bc.Coverage, bc.ReadAt
	}
	in.Actions = a.vmLogFiles().AllActions(10 * srChangeLogLimit)
	in.Directory = a.directoryRunner().Results()
	return in
}

// writeStatusReportsFor answers Write status report's picker: the kinds
// it offers, a preview of one kind, or the files of the chosen kinds and
// formats in the output folder's Status-Reports folder.
func (a *application) writeStatusReportsFor(response http.ResponseWriter, customer string, kinds, formats []string, preview string, options srOptions) {
	in := a.statusReportInput(customer, options)
	if preview != "" {
		doc, err := srBuild(preview, in)
		if err != nil {
			if _, known := srKindByID(preview); !known {
				writeUserError(response, http.StatusBadRequest, &userMsg{Say: "That report is not one this version writes.", Do: "Pick a report from the list.", Details: err.Error()})
			} else {
				writeUserError(response, http.StatusBadRequest, &userMsg{Say: "One of the report options can't be used: " + err.Error() + ".", Do: "Change it in Options, then preview again."})
			}
			return
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "doc": doc})
		return
	}
	folder := filepath.Join(a.vmwareOutputRoot(), "Status-Reports")
	files, err := writeStatusReports(folder, kinds, formats, in)
	if err != nil && len(files) == 0 {
		if _, _, choice := srCheckChoice(kinds, formats); choice == nil {
			if _, check := srCheckOptions(in.Options); check != nil {
				writeUserError(response, http.StatusBadRequest, &userMsg{Say: "One of the report options can't be used: " + check.Error() + ".", Do: "Change it in Options, then write again."})
				return
			}
		}
		writeUserError(response, http.StatusBadRequest, &userMsg{Say: "The reports were not written.", Do: "Check the output folder in Help > Settings can be written to, then try again.", Details: err.Error()})
		return
	}
	paths := make([]string, len(files))
	for i, f := range files {
		paths[i] = f.Path
	}
	a.mu.Lock()
	a.servers.reports = paths
	if len(paths) > 0 {
		a.servers.report = paths[0]
	}
	a.mu.Unlock()
	answer := map[string]any{"ok": err == nil, "files": files, "folder": folder, "rows": len(asReportRows(in.Rows, customer))}
	if err != nil {
		answer["error"] = err.Error()
	}
	writeJSON(response, http.StatusOK, answer)
}
