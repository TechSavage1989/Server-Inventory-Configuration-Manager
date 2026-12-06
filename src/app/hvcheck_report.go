package main

// The verification report, ticket note and runbook section (rule 99). They
// show the latest result of every check from the plan's record: one report
// for the whole cluster, or one for a single node (its own results and the
// cluster's). Untagged so the text is tested everywhere.

import (
	"bytes"
	"fmt"
	"html/template"
	"sort"
	"strings"
	"time"
)

// hvCheckReportGroup is one computer (or the cluster) in a report.
type hvCheckReportGroup struct {
	Target  string
	Worst   string
	Counts  map[string]int
	Results []hvCheckResult
}

// hvCheckReportModel groups the latest results by target. scope "" keeps
// every target; a node name keeps that node and the results that are not
// about one computer (the cluster, the plan).
func hvCheckReportModel(plan hvBuildPlan, record *hvCheckRecord, scope string) []hvCheckReportGroup {
	byTarget := map[string]*hvCheckReportGroup{}
	order := []string{}
	computers := map[string]bool{}
	for _, node := range plan.Nodes {
		computers[hvCheckKey(node.Name)] = true
		if node.Computer != "" {
			computers[hvCheckKey(node.Computer)] = true
		}
	}
	for _, result := range record.Latest() {
		if scope != "" {
			key := hvCheckKey(result.Target)
			isScope := key == hvCheckKey(scope) || strings.HasPrefix(strings.ToLower(result.Target), strings.ToLower(hvBuildShort(scope))+" ")
			if !isScope && hvCheckIsComputer(result, plan) {
				continue
			}
		}
		group := byTarget[result.Target]
		if group == nil {
			group = &hvCheckReportGroup{Target: result.Target, Counts: map[string]int{}}
			byTarget[result.Target] = group
			order = append(order, result.Target)
		}
		group.Results = append(group.Results, result)
		group.Counts[result.Status]++
	}
	sort.SliceStable(order, func(i, j int) bool {
		a, b := computers[hvCheckKey(order[i])], computers[hvCheckKey(order[j])]
		if a != b {
			return a
		}
		return order[i] < order[j]
	})
	out := []hvCheckReportGroup{}
	for _, target := range order {
		group := byTarget[target]
		group.Worst = hvCheckWorst(group.Results)
		out = append(out, *group)
	}
	return out
}

// hvCheckIsComputer says whether a result is about one computer rather than
// the cluster or the plan.
func hvCheckIsComputer(result hvCheckResult, plan hvBuildPlan) bool {
	return result.Target != "plan" && result.Target != "cluster" && result.Target != "check" && !strings.EqualFold(result.Target, plan.Cluster.Name)
}

var hvCheckStatusText = map[string]string{hvCheckPass: "Pass", hvCheckWarn: "Review", hvCheckFail: "Fail", hvCheckSkip: "Not applicable"}

func hvCheckCountsText(counts map[string]int) string {
	parts := []string{fmt.Sprintf("%d passed", counts[hvCheckPass])}
	if counts[hvCheckWarn] > 0 {
		parts = append(parts, fmt.Sprintf("%d to review", counts[hvCheckWarn]))
	}
	if counts[hvCheckFail] > 0 {
		parts = append(parts, fmt.Sprintf("%d failed", counts[hvCheckFail]))
	}
	return strings.Join(parts, ", ")
}

func hvCheckTotals(groups []hvCheckReportGroup) map[string]int {
	total := map[string]int{}
	for _, group := range groups {
		for status, n := range group.Counts {
			total[status] += n
		}
	}
	return total
}

func hvCheckReportTitle(plan hvBuildPlan, scope string) string {
	if scope != "" {
		return "Verification of " + scope + " (" + plan.Name + ")"
	}
	if plan.Cluster.Enabled && plan.Cluster.Name != "" {
		return "Verification of cluster " + plan.Cluster.Name + " (" + plan.Name + ")"
	}
	return "Verification of " + plan.Name
}

const hvCheckReportPage = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'">
<title>{{.Title}}</title>
<style>
body{font-family:"Segoe UI",Arial,sans-serif;margin:0;padding:24px;color:#172033;background:#f6f8fb}
h1{font-size:22px;margin:0 0 4px}h2{font-size:17px;margin:24px 0 8px;display:flex;gap:10px;align-items:center}
.sub{color:#52647c;margin:0 0 16px}.tiles{display:flex;gap:12px;flex-wrap:wrap;margin:12px 0}
.tile{background:#fff;border:1px solid #d8dfea;border-radius:8px;padding:10px 16px;min-width:120px}.tile b{display:block;font-size:22px}
table{width:100%;border-collapse:collapse;background:#fff;border:1px solid #d8dfea;table-layout:fixed}
th,td{text-align:left;vertical-align:top;padding:6px 8px;border-bottom:1px solid #e6ebf2;font-size:13px;overflow-wrap:anywhere}
th{background:#eef2f8;font-weight:600}td.s{width:96px}
.chip{display:inline-block;border-radius:999px;padding:1px 10px;font-weight:700;font-size:12px}
.pass{background:#e8f7ef;color:#1d6b43}.warn{background:#fff1d8;color:#8a5612}.fail{background:#fceceb;color:#a33b3b}.skip{background:#edf1f7;color:#52647c}
ul{margin:4px 0 0;padding-left:18px;color:#52647c}
@media print{body{background:#fff;padding:0}.tile{border-color:#999}}
</style></head><body>
<h1>{{.Title}}</h1>
<p class="sub">Read {{.At}}. Every check only read the computers; nothing was changed.</p>
<div class="tiles"><div class="tile"><b>{{.Pass}}</b>passed</div><div class="tile"><b>{{.Warn}}</b>to review</div><div class="tile"><b>{{.Fail}}</b>failed</div></div>
{{range .Groups}}<h2><span class="chip {{.Worst}}">{{status .Worst}}</span>{{.Target}}</h2>
<table><tr><th class="s"></th><th>Check</th><th>Expected</th><th>Found</th><th>Evidence</th></tr>
{{range .Results}}<tr><td class="s"><span class="chip {{.Status}}">{{status .Status}}</span></td><td>{{if .Number}}{{.Number}}. {{end}}{{.Title}}{{if .Item}}: {{.Item}}{{end}}</td><td>{{.Expected}}</td><td>{{.Actual}}</td><td>{{if .Evidence}}<ul>{{range .Evidence}}{{if .}}<li>{{.}}</li>{{end}}{{end}}</ul>{{end}}<div class="sub">{{when .At}}</div></td></tr>
{{end}}</table>
{{else}}<p>Nothing verified yet.</p>{{end}}
</body></html>
`

var hvCheckReportTemplate = template.Must(template.New("report").Funcs(template.FuncMap{
	"status": func(s string) string { return hvCheckStatusText[s] },
	"when":   func(t time.Time) string { return uiWhen(t) },
}).Parse(hvCheckReportPage))

// hvCheckReportHTML writes the self-contained HTML report (no script, no
// request).
func hvCheckReportHTML(plan hvBuildPlan, record *hvCheckRecord, scope string, at time.Time) (string, error) {
	groups := hvCheckReportModel(plan, record, scope)
	totals := hvCheckTotals(groups)
	var out bytes.Buffer
	err := hvCheckReportTemplate.Execute(&out, map[string]any{
		"Title": hvCheckReportTitle(plan, scope), "At": uiWhen(at),
		"Pass": totals[hvCheckPass], "Warn": totals[hvCheckWarn], "Fail": totals[hvCheckFail], "Groups": groups,
	})
	return out.String(), err
}

// hvCheckReportDocx writes the same report as Word.
func hvCheckReportDocx(plan hvBuildPlan, record *hvCheckRecord, scope string, at time.Time, path string) error {
	groups := hvCheckReportModel(plan, record, scope)
	d := &docxBuilder{}
	d.paragraph("Title", hvCheckReportTitle(plan, scope))
	d.paragraph("Subtitle", "Read "+uiWhen(at)+". Every check only read the computers; nothing was changed. "+hvCheckCountsText(hvCheckTotals(groups))+".")
	if len(groups) == 0 {
		d.paragraph("Normal", "Nothing verified yet.")
	}
	for _, group := range groups {
		d.heading(2, hvCheckStatusText[group.Worst]+": "+group.Target)
		rows := [][]string{}
		for _, r := range group.Results {
			check := r.Title
			if r.Number > 0 {
				check = fmt.Sprintf("%d. %s", r.Number, r.Title)
			}
			if r.Item != "" {
				check += ": " + r.Item
			}
			rows = append(rows, []string{hvCheckStatusText[r.Status], check, r.Expected, r.Actual, strings.Join(hvCheckNonEmpty(r.Evidence), " ")})
		}
		d.table([]string{"Result", "Check", "Expected", "Found", "Evidence"}, rows)
	}
	return d.save(path, hvCheckReportTitle(plan, scope))
}

func hvCheckNonEmpty(values []string) []string {
	out := []string{}
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			out = append(out, value)
		}
	}
	return out
}

// hvCheckTicketNote is a short plain-text note for a ticket: dash bullets,
// what was verified and what still needs attention, with no reference to
// the runbook or this application's steps.
func hvCheckTicketNote(plan hvBuildPlan, record *hvCheckRecord, scope string, at time.Time) string {
	groups := hvCheckReportModel(plan, record, scope)
	totals := hvCheckTotals(groups)
	var b strings.Builder
	subject := plan.Name
	if scope != "" {
		subject = scope
	} else if plan.Cluster.Enabled && plan.Cluster.Name != "" {
		subject = "cluster " + plan.Cluster.Name
	}
	fmt.Fprintf(&b, "Verification of %s, %s\n", subject, uiWhen(at))
	computers := []string{}
	for _, group := range groups {
		if group.Target != "plan" && group.Target != "cluster" && group.Target != "check" {
			computers = append(computers, group.Target)
		}
	}
	if len(computers) > 0 {
		fmt.Fprintf(&b, "- Checked: %s\n", strings.Join(computers, ", "))
	}
	fmt.Fprintf(&b, "- Result: %s\n", hvCheckCountsText(totals))
	listed := 0
	for _, status := range []string{hvCheckFail, hvCheckWarn} {
		for _, group := range groups {
			for _, r := range group.Results {
				if r.Status != status {
					continue
				}
				what := r.Title
				if r.Item != "" {
					what = r.Item
				}
				line := fmt.Sprintf("- %s on %s: %s", map[string]string{hvCheckFail: "Failed", hvCheckWarn: "To review"}[status], r.Target, what)
				if r.Actual != "" {
					line += ", found " + r.Actual
				}
				if r.Expected != "" {
					line += ", expected " + r.Expected
				}
				b.WriteString(line + "\n")
				listed++
			}
		}
	}
	if listed == 0 && totals[hvCheckPass] > 0 {
		b.WriteString("- No failures or items to review.\n")
	}
	for _, group := range groups {
		passed := []string{}
		seen := map[string]bool{}
		for _, r := range group.Results {
			if r.Status == hvCheckPass && !seen[r.Title] {
				seen[r.Title] = true
				passed = append(passed, strings.ToLower(r.Title[:1])+r.Title[1:])
			}
		}
		if len(passed) > 0 {
			fmt.Fprintf(&b, "- %s passed: %s\n", group.Target, strings.Join(passed, ", "))
		}
	}
	return b.String()
}

// hvCheckRunbookLines is the latest verification for the runbook: one line
// per computer and each item to review or fix.
func hvCheckRunbookLines(plan hvBuildPlan, record *hvCheckRecord) []string {
	out := []string{}
	for _, group := range hvCheckReportModel(plan, record, "") {
		out = append(out, fmt.Sprintf("%s: %s (%s).", group.Target, hvCheckStatusText[group.Worst], hvCheckCountsText(group.Counts)))
		for _, r := range group.Results {
			if r.Status == hvCheckFail || r.Status == hvCheckWarn {
				out = append(out, fmt.Sprintf("    %s: %s%s, found %s, expected %s.", hvCheckStatusText[r.Status], r.Title, hvCheckItemSuffix(r.Item), hvCheckEmpty(r.Actual, "-"), hvCheckEmpty(r.Expected, "-")))
			}
		}
	}
	return out
}

func hvCheckItemSuffix(item string) string {
	if item == "" {
		return ""
	}
	return " (" + item + ")"
}

// hvCheckReportScopes lists the computers a report can be limited to: every
// computer with a result.
func hvCheckReportScopes(plan hvBuildPlan, record *hvCheckRecord) []string {
	out, seen := []string{}, map[string]bool{}
	for _, result := range record.Latest() {
		if hvCheckIsComputer(result, plan) && !seen[hvCheckKey(result.Target)] {
			seen[hvCheckKey(result.Target)] = true
			out = append(out, result.Target)
		}
	}
	sort.Strings(out)
	return out
}

// hvCheckReportDoc is the same report as a status report document, which
// the PDF writer draws (2026-12-06, owner: every report as an interactive
// web page, Word and PDF).
func hvCheckReportDoc(plan hvBuildPlan, record *hvCheckRecord, scope string, at time.Time) srDoc {
	groups := hvCheckReportModel(plan, record, scope)
	totals := hvCheckTotals(groups)
	doc := srDoc{Kind: "verification", Title: hvCheckReportTitle(plan, scope), Generated: at, Generator: vmReportGeneratorLine,
		Subtitle: "Read " + uiWhen(at) + ". Every check only read the computers; nothing was changed."}
	doc.Facts = [][2]string{{"Report", "Verification"}, {"Read", uiWhen(at)}, {"Results", hvCheckCountsText(totals)}}
	doc.Tiles = []srTile{{Value: fmt.Sprint(totals[hvCheckPass]), Label: "Passed", Tone: srGood}, {Value: fmt.Sprint(totals[hvCheckWarn]), Label: "To review", Tone: srWarn}, {Value: fmt.Sprint(totals[hvCheckFail]), Label: "Failed", Tone: srBad}}
	tone := map[string]string{hvCheckPass: srGood, hvCheckWarn: srWarn, hvCheckFail: srBad}
	if len(groups) == 0 {
		doc.Sections = []srSection{{ID: "none", Title: "Nothing verified yet", Level: 1, Blocks: []srBlock{{Kind: "note", Text: "Verify first, then write the report again."}}}}
	}
	for i, group := range groups {
		t := &srTable{ID: fmt.Sprintf("v%d", i+1), Columns: []string{"Result", "Check", "Expected", "Found", "Evidence"}, Weights: []int{1, 3, 3, 3, 4}}
		for _, r := range group.Results {
			check := r.Title
			if r.Number > 0 {
				check = fmt.Sprintf("%d. %s", r.Number, r.Title)
			}
			if r.Item != "" {
				check += ": " + r.Item
			}
			t.Rows = append(t.Rows, srRow{Cells: []srCell{{Text: hvCheckStatusText[r.Status], Tone: tone[r.Status]}, {Text: check, Bold: true}, {Text: r.Expected}, {Text: r.Actual}, {Text: strings.Join(hvCheckNonEmpty(r.Evidence), " ")}}})
		}
		doc.Sections = append(doc.Sections, srSection{ID: fmt.Sprintf("g%d", i+1), Title: hvCheckStatusText[group.Worst] + ": " + group.Target, Level: 1, Wide: true,
			Lead: hvCheckCountsText(group.Counts), Blocks: []srBlock{{Kind: "table", Table: t}}})
	}
	return doc
}
