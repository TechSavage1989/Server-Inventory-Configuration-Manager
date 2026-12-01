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
		Customer string `json:"customer"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	customer := input.Customer
	if customer != asCustomerNone {
		customer = cleanCustomerName(customer)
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
