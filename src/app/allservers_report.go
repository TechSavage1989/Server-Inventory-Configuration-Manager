package main

// A status report of All jobs and servers for one customer or site, or for
// everything (2026-11-30, comparison report UX idea 1: "filter ... reports
// by customer"). It is a self-contained HTML page with no script and no
// request, plus the same rows as CSV, written from the list the screen
// shows. Writing it changes nothing anywhere.

import (
	"bytes"
	"html/template"
	"sort"
	"strconv"
	"strings"
	"time"
)

type asReportModel struct {
	Title     string
	Customer  string
	Generated time.Time
	Generator string
	Tiles     []asReportTile
	Customers []asCustomerSummary
	Rows      []asRow
}

type asReportTile struct {
	Label string
	Count int
	Class string
}

var asReportClass = map[string]string{asFailed: "bad", asUnreachable: "bad", asBehind: "warn", asRolledBack: "warn", asTesting: "warn", asPaused: "warn", asInSync: "good", asCutOver: "good", asFinished: "good", asSeeding: "live", asSyncing: "live", asCuttingOver: "live", asRunning: "live"}

// asReportRows keeps the rows of one customer (customer "" keeps all, and
// asCustomerNone the rows without one).
const asCustomerNone = "\x00none"

func asReportRows(rows []asRow, customer string) []asRow {
	out := []asRow{}
	for _, r := range rows {
		switch {
		case customer == "":
		case customer == asCustomerNone:
			if r.Customer != "" {
				continue
			}
		case !strings.EqualFold(r.Customer, customer):
			continue
		}
		out = append(out, r)
	}
	return out
}

func asReportBuild(rows []asRow, customer string, now time.Time) asReportModel {
	rows = asReportRows(rows, customer)
	spelled := customer
	if len(rows) > 0 && customer != "" && customer != asCustomerNone {
		spelled = rows[0].Customer
	}
	sort.SliceStable(rows, func(i, j int) bool { return asStateRank(rows[i].State) < asStateRank(rows[j].State) })
	m := asReportModel{Customer: customer, Generated: now, Generator: vmReportGeneratorLine, Rows: rows}
	switch customer {
	case "":
		m.Title = "Status of every server"
		m.Customers = asCustomerSummaries(rows)
	case asCustomerNone:
		m.Title, m.Customer = "Status of servers with no customer", ""
	default:
		m.Customer = spelled
		m.Title = "Status of " + m.Customer
	}
	counts := map[string]int{}
	for _, r := range rows {
		counts[r.State]++
	}
	for _, state := range asStateSeverity {
		if counts[state] > 0 {
			m.Tiles = append(m.Tiles, asReportTile{Label: asStateText[state], Count: counts[state], Class: asReportClass[state]})
		}
	}
	return m
}

const asReportPage = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'"><title>{{.Title}}</title>
<style>body{margin:0;font:14px/1.45 "Segoe UI",Arial,sans-serif;color:#1b2942;background:#f4f6fa}main{padding:24px 28px;max-width:none}h1{margin:0 0 4px;font-size:24px}.sub{margin:0 0 18px;color:#52647c}.tiles{display:flex;flex-wrap:wrap;gap:10px;margin:0 0 18px}.tile{min-width:110px;padding:10px 14px;border:1px solid #dbe3ed;border-radius:9px;background:#fff}.tile strong{display:block;font-size:22px}.tile.bad{border-color:#f1b3ad;background:#fff4f3}.tile.warn{border-color:#f0cf8a;background:#fff9ea}.tile.good{border-color:#a7d8b8;background:#f2fbf5}.tile.live{border-color:#b9cdf2;background:#f5f8ff}table{width:100%;border-collapse:collapse;background:#fff;border:1px solid #dbe3ed;margin:0 0 18px}th,td{padding:7px 10px;border-bottom:1px solid #e6ebf2;text-align:left;vertical-align:top}th{background:#eef2f8;font-size:12px;text-transform:uppercase;letter-spacing:.03em;color:#334156}.chip{display:inline-block;padding:1px 8px;border-radius:9px;border:1px solid #d6e0ee;background:#f5f8fd;white-space:nowrap}.chip.bad{border-color:#f1b3ad;background:#fff4f3;color:#9b2c22}.chip.warn{border-color:#f0cf8a;background:#fff9ea;color:#74551f}.chip.good{border-color:#a7d8b8;background:#f2fbf5;color:#1f6a3a}.chip.live{border-color:#b9cdf2;background:#f5f8ff;color:#1f4fa8}.muted{color:#52647c}.foot{color:#52647c;font-size:12px}h2{font-size:17px;margin:18px 0 8px}@media print{body{background:#fff}main{padding:0}}</style></head>
<body><main>
<h1>{{.Title}}</h1>
<p class="sub">{{len .Rows}} {{if eq (len .Rows) 1}}server{{else}}servers{{end}} · written {{date .Generated}}</p>
<div class="tiles">{{range .Tiles}}<div class="tile {{.Class}}"><strong>{{.Count}}</strong>{{.Label}}</div>{{end}}</div>
{{if .Customers}}<h2>By customer</h2><table><thead><tr><th>Customer or site</th><th>Servers</th><th>Needs attention first</th></tr></thead><tbody>{{range .Customers}}<tr><td>{{if .Name}}{{.Name}}{{else}}<span class="muted">No customer</span>{{end}}</td><td>{{.Total}}</td><td><span class="chip {{class .Worst}}">{{.WorstText}}</span> {{.WorstN}}</td></tr>{{end}}</tbody></table>{{end}}
<h2>Servers</h2>
<table><thead><tr><th>Server</th>{{if not .Customer}}<th>Customer</th>{{end}}<th>Moved by</th><th>State</th><th>Last copy</th><th>Wave and cutover</th></tr></thead><tbody>
{{$all := not .Customer}}{{range .Rows}}<tr><td><strong>{{.Name}}</strong>{{if .Detail}}<br><span class="muted">{{.Detail}}</span>{{end}}</td>{{if $all}}<td>{{.Customer}}</td>{{end}}<td>{{.Method}}</td><td><span class="chip {{class .State}}">{{.StateText}}</span>{{if .Reason}}<br><span class="muted">{{.Reason}}</span>{{end}}</td><td>{{if not .LastSync.IsZero}}{{date .LastSync}}{{end}}</td><td>{{if .Wave}}Wave {{.Wave}}{{end}}{{if not .CutoverAt.IsZero}}{{if .Wave}}<br>{{end}}Cutover {{date .CutoverAt}}{{end}}</td></tr>
{{else}}<tr><td colspan="6" class="muted">No servers.</td></tr>{{end}}</tbody></table>
<p class="foot">{{.Generator}}. Read only: writing this report changed nothing.</p>
</main></body></html>`

var asReportTemplate = template.Must(template.New("status").Funcs(template.FuncMap{
	"date":  func(t time.Time) string { return t.Local().Format("2006-01-02 15:04") },
	"class": func(state string) string { return asReportClass[state] },
}).Parse(asReportPage))

func asReportHTML(m asReportModel) ([]byte, error) {
	var buf bytes.Buffer
	if err := asReportTemplate.Execute(&buf, m); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func asReportCSV(m asReportModel) ([]string, [][]string) {
	header := []string{"Server", "Detail", "Customer", "MovedBy", "State", "Reason", "LastCopy", "Wave", "CutoverAt"}
	out := [][]string{}
	stamp := func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.Local().Format("2006-01-02 15:04")
	}
	for _, r := range m.Rows {
		wave := ""
		if r.Wave > 0 {
			wave = strconv.Itoa(r.Wave)
		}
		out = append(out, []string{r.Name, r.Detail, r.Customer, r.Method, r.StateText, r.Reason, stamp(r.LastSync), wave, stamp(r.CutoverAt)})
	}
	return header, out
}

// asReportFileName is the report's file name without extension.
func asReportFileName(customer string, now time.Time) string {
	name := "All-servers"
	switch {
	case customer == asCustomerNone:
		name = "No-customer"
	case customer != "":
		name = strings.Map(func(r rune) rune {
			if r < 0x20 || strings.ContainsRune(`<>:"/\|?*`, r) {
				return '-'
			}
			if r == ' ' {
				return '-'
			}
			return r
		}, customer)
	}
	return "Status-" + strings.Trim(name, ".- ") + "-" + now.Format("20060102-150405")
}
