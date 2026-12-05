package main

// Object tree reports (AGENTS rule 177): an exported, self-contained web page
// laid out like Discovery's inventory, with a tree of objects on the left
// (one or more views), a page for every object with tabs, breadcrumbs, links
// between objects and a Back button. It shares the Discovery and readiness
// report's stylesheet and its one script (vmReportStyle, vmReportScript,
// allowed by its exact hash), so every report of this kind navigates,
// searches, sorts, filters and prints the same way. It is written in full by
// the server, so it reads and prints without its script, and it makes no
// request of any kind. The Directory and Exchange report builds one
// (directory_tree.go); any other inventory can.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"html/template"
	"strings"
)

// trCell is one table cell or key/value value. Href is a page or element id
// in the same report (no '#'), Chip a tone class (ready, review, blocked,
// info, skip, on, off) that draws the text as a chip, V the sort value.
type trCell struct {
	Text  string
	Sub   string
	Href  string
	Chip  string
	V     string
	Num   bool
	Bold  bool
	Links []trLink
}

type trLink struct {
	Text  string
	Href  string
	Count string
}

type trTable struct {
	Columns []string
	Num     []bool
	Rows    [][]trCell
	Empty   string
}

type trPair struct {
	Label string
	Value trCell
}

type trTile struct {
	Value  string
	Label  string
	Detail string
	Href   string
	Tone   string
}

type trIssue struct {
	Severity string // blocker, warning, info
	Label    string
	Title    string
	Fix      string
	Detail   string
}

// trBlock is one part of a page: kind kv, table, note, tiles, links or
// issues. Title is drawn as a heading above it.
type trBlock struct {
	Kind   string
	Title  string
	Pairs  []trPair
	Table  *trTable
	Text   string
	Tiles  []trTile
	Links  []trLink
	Issues []trIssue
}

type trTab struct {
	ID     string
	Label  string
	Blocks []trBlock
}

// trPage is one object's page. Blocks show above the tabs (or alone).
type trPage struct {
	ID       string
	Icon     string
	Title    string
	Chip     string
	ChipTone string
	Lead     string
	Crumbs   []trLink
	Blocks   []trBlock
	Tabs     []trTab
}

type trNode struct {
	Text     string
	Href     string
	Icon     string
	Count    string
	Dot      string
	Open     bool
	Children []trNode
}

type trView struct {
	ID    string
	Label string
	Nodes []trNode
}

type trReport struct {
	Title     string
	Sub       string
	Find      string
	Start     string
	Note      string
	Generator string
	Version   string
	Written   string
	Nav       []trLink
	Views     []trView
	Pages     []trPage
}

// trID makes a page or element id from parts: letters, digits and dashes,
// with a short hash so two names that clean to the same text stay apart.
func trID(prefix string, parts ...string) string {
	joined := strings.Join(parts, "\x00")
	clean := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return '-'
	}, strings.Join(parts, "-"))
	if len(clean) > 40 {
		clean = clean[:40]
	}
	sum := sha256.Sum256([]byte(joined))
	return prefix + "-" + strings.Trim(clean, "-") + "-" + hex.EncodeToString(sum[:3])
}

// trReportIcons adds line icons for directory objects to the inventory's.
const trReportIcons = `<svg width="0" height="0" style="position:absolute" aria-hidden="true"><defs>
<symbol id="i-domain" viewBox="0 0 16 16"><path d="M8 1.5l5.5 2.2v4c0 3.4-2.4 5.8-5.5 6.8-3.1-1-5.5-3.4-5.5-6.8v-4z"/></symbol>
<symbol id="i-folder" viewBox="0 0 16 16"><path d="M1.8 4.2c0-.7.5-1.2 1.2-1.2h3l1.5 1.6H13c.7 0 1.2.5 1.2 1.2v6.4c0 .7-.5 1.2-1.2 1.2H3c-.7 0-1.2-.5-1.2-1.2z"/></symbol>
<symbol id="i-gpo" viewBox="0 0 16 16"><path d="M4 1.8h6l3 3v9.4H4z"/><path d="M10 1.8v3h3M6 8h5M6 10.5h5M6 13h3"/></symbol>
<symbol id="i-site" viewBox="0 0 16 16"><path d="M8 14.5s4.5-4.2 4.5-8a4.5 4.5 0 0 0-9 0c0 3.8 4.5 8 4.5 8z"/><circle cx="8" cy="6.5" r="1.6"/></symbol>
<symbol id="i-user" viewBox="0 0 16 16"><circle cx="8" cy="5.2" r="2.8"/><path d="M2.5 14.2c.6-3 2.8-4.4 5.5-4.4s4.9 1.4 5.5 4.4"/></symbol>
<symbol id="i-mail" viewBox="0 0 16 16"><rect x="1.8" y="3.2" width="12.4" height="9.6" rx="1.2"/><path d="M2.2 4l5.8 4.6L13.8 4"/></symbol>
<symbol id="i-db" viewBox="0 0 16 16"><ellipse cx="8" cy="3.6" rx="5" ry="1.8"/><path d="M3 3.6v8.8c0 1 2.2 1.8 5 1.8s5-.8 5-1.8V3.6M3 8c0 1 2.2 1.8 5 1.8s5-.8 5-1.8"/></symbol>
<symbol id="i-link" viewBox="0 0 16 16"><path d="M6.6 9.4l2.8-2.8M5.2 7.4L3.8 8.8a2.4 2.4 0 0 0 3.4 3.4l1.4-1.4M10.8 8.6l1.4-1.4a2.4 2.4 0 0 0-3.4-3.4L7.4 5.2"/></symbol>
<symbol id="i-key" viewBox="0 0 16 16"><circle cx="5" cy="10.8" r="2.8"/><path d="M7 8.8l6-6M11 4.8l1.6 1.6M9.4 6.4l1.4 1.4"/></symbol>
<symbol id="i-cloud" viewBox="0 0 16 16"><path d="M4.6 12.8h7.2a2.9 2.9 0 0 0 .4-5.8 4.1 4.1 0 0 0-7.9.9 2.5 2.5 0 0 0 .3 4.9z"/></symbol>
<symbol id="i-cert" viewBox="0 0 16 16"><rect x="1.8" y="2.5" width="12.4" height="8.2" rx="1"/><circle cx="11" cy="10.6" r="1.8"/><path d="M10 12.2l-.6 2.6 1.6-.8 1.6.8-.6-2.6M4.2 5.4h6M4.2 7.6h3.6"/></symbol>
<symbol id="i-warn" viewBox="0 0 16 16"><path d="M8 2l6.3 11.2H1.7z"/><path d="M8 6.4v3.2M8 11.4h.01"/></symbol>
</defs></svg>`

const trReportTemplate = `<!DOCTYPE html>
<html lang="en" data-start="{{.R.Start}}" data-view="{{.FirstView}}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><meta name="color-scheme" content="light"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; script-src '{{.ScriptHash}}'"><title>{{.R.Title}}{{if .R.Sub}} - {{.R.Sub}}{{end}}</title><style>{{.Style}}</style></head>
<body>{{.Icons}}{{.MoreIcons}}{{$r := .R}}
<header class="top"><div class="mark"><svg width="20" height="20" viewBox="0 0 16 16" style="fill:none;stroke:#fff;stroke-width:1.5;stroke-linecap:round;stroke-linejoin:round"><path d="M8 1.5l5.5 2.2v4c0 3.4-2.4 5.8-5.5 6.8-3.1-1-5.5-3.4-5.5-6.8v-4z"/></svg></div>
<div><h1>{{$r.Title}}</h1>{{if $r.Sub}}<p class="sub">{{$r.Sub}}</p>{{end}}</div>
<div class="tools"><button class="btn" type="button" id="back" hidden>Back</button><input type="search" id="q" placeholder="{{$r.Find}}  ( / )" aria-label="{{$r.Find}}" autocomplete="off" spellcheck="false"><button class="btn" type="button" id="printAll">Print or save as PDF</button></div></header>
<div class="shell">
<nav class="side" aria-label="Report navigation">
<h2>Report</h2>
<ul class="pages">{{range $r.Nav}}<li><a href="#{{.Href}}">{{.Text}}{{if .Count}} <em>{{.Count}}</em>{{end}}</a></li>{{end}}</ul>
<h2>Inventory</h2>
{{if gt (len $r.Views) 1}}<div class="views" role="tablist">{{range $r.Views}}<button type="button" data-view="{{.ID}}">{{.Label}}</button>{{end}}</div>{{end}}
{{range $r.Views}}<ul class="tree" data-view="{{.ID}}" role="tree" aria-label="{{.Label}}">{{range .Nodes}}{{template "node" .}}{{end}}</ul>
{{end}}</nav>
<main>
{{range $r.Pages}}<section class="pg" id="{{.ID}}">
{{if .Crumbs}}<p class="crumb">{{range $i, $c := .Crumbs}}{{if $i}} / {{end}}<a href="#{{$c.Href}}">{{$c.Text}}</a>{{end}}</p>{{end}}
<h2>{{if .Icon}}<i class="ic"><svg><use href="#{{.Icon}}"/></svg></i> {{end}}{{.Title}}{{if .Chip}} <span class="chip {{.ChipTone}}">{{.Chip}}</span>{{end}}</h2>
{{if .Lead}}<p class="lead">{{.Lead}}</p>{{end}}
{{range .Blocks}}{{template "block" .}}{{end}}
{{if .Tabs}}{{$pg := .}}<div class="tabs" role="tablist">{{range .Tabs}}<button type="button" data-tab="{{.ID}}">{{.Label}}</button>{{end}}</div>
{{range .Tabs}}<div class="pane" data-pane="{{.ID}}" id="{{$pg.ID}}-{{.ID}}"><h3 class="ph">{{.Label}}</h3>{{range .Blocks}}{{template "block" .}}{{end}}</div>
{{end}}{{end}}</section>
{{end}}
<p class="foot">{{$r.Generator}}{{if $r.Version}} {{$r.Version}}{{end}}{{if $r.Written}} · written {{$r.Written}}{{end}}. {{$r.Note}}</p>
</main></div>
<script>{{.Script}}</script>
</body></html>
{{define "node"}}<li{{if .Open}} class="open"{{end}}><div class="tr"><button type="button" class="tw" aria-label="Expand">&#9654;</button><a href="#{{.Href}}"><i class="ic"><svg><use href="#{{.Icon}}"/></svg></i><span>{{.Text}}</span>{{if .Dot}}<i class="dot {{.Dot}}"></i>{{end}}{{if .Count}}<em>{{.Count}}</em>{{end}}</a></div>{{if .Children}}<ul>{{range .Children}}{{template "node" .}}{{end}}</ul>{{end}}</li>{{end}}
{{define "cell"}}{{if .Chip}}<span class="chip {{.Chip}}">{{.Text}}</span>{{else if .Href}}<a href="#{{.Href}}">{{if .Bold}}<b>{{.Text}}</b>{{else}}{{.Text}}{{end}}</a>{{else if .Bold}}<b>{{.Text}}</b>{{else}}{{.Text}}{{end}}{{if .Links}}<div class="vmlist">{{range .Links}}<a href="#{{.Href}}">{{.Text}}</a>{{end}}</div>{{end}}{{if .Sub}}<div class="muted small">{{.Sub}}</div>{{end}}{{end}}
{{define "block"}}{{if .Title}}<h3>{{.Title}}</h3>{{end}}{{if eq .Kind "kv"}}<div class="card"><div class="kv">{{range .Pairs}}<div><b>{{.Label}}</b>{{template "cell" .Value}}</div>{{end}}</div></div>
{{else if eq .Kind "table"}}{{with .Table}}{{$t := .}}{{if .Rows}}<div class="tw-wrap"><table class="dt"><thead><tr>{{range $i, $c := .Columns}}<th{{if index $t.Num $i}} class="num"{{end}}>{{$c}}</th>{{end}}</tr></thead><tbody>{{range .Rows}}<tr>{{range .}}<td{{if .Num}} class="num"{{end}}{{if .V}} data-v="{{.V}}"{{end}}>{{template "cell" .}}</td>{{end}}</tr>{{end}}</tbody></table></div>{{else}}<p class="muted">{{.Empty}}</p>{{end}}{{end}}
{{else if eq .Kind "note"}}<div class="note">{{.Text}}</div>
{{else if eq .Kind "tiles"}}<div class="tiles">{{range .Tiles}}{{if .Href}}<a class="tile {{.Tone}}" href="#{{.Href}}">{{else}}<div class="tile {{.Tone}}">{{end}}<b>{{.Value}}</b><span>{{.Label}}</span>{{if .Detail}}<small>{{.Detail}}</small>{{end}}{{if .Href}}</a>{{else}}</div>{{end}}{{end}}</div>
{{else if eq .Kind "links"}}{{if .Links}}<div class="vmlist">{{range .Links}}<a href="#{{.Href}}">{{.Text}}{{if .Count}} ({{.Count}}){{end}}</a>{{end}}</div>{{else}}<p class="muted">{{.Text}}</p>{{end}}
{{else if eq .Kind "issues"}}{{range .Issues}}<div class="issue {{.Severity}}"><h4><span class="chip {{.Severity}}">{{.Label}}</span> {{.Title}}</h4>{{if .Fix}}<div class="fix"><b>What to do:</b> {{.Fix}}</div>{{end}}{{if .Detail}}<div class="muted small">{{.Detail}}</div>{{end}}</div>{{else}}<p class="muted">{{.Text}}</p>{{end}}
{{end}}{{end}}`

var trReportPage = template.Must(template.New("tree").Funcs(template.FuncMap{}).Parse(trReportTemplate))

// trNumFlags fills a table's Num flags from its rows' cells.
// trFixBlock leaves out facts the read did not hold, so a page shows only
// what is known, and readies the block's table.
func trFixBlock(b *trBlock) {
	trFixTable(b.Table)
	if b.Kind != "kv" {
		return
	}
	kept := b.Pairs[:0]
	for _, p := range b.Pairs {
		if strings.TrimSpace(p.Value.Text) != "" || len(p.Value.Links) > 0 {
			kept = append(kept, p)
		}
	}
	b.Pairs = kept
}

func trFixTable(t *trTable) {
	if t == nil {
		return
	}
	if len(t.Num) < len(t.Columns) {
		num := make([]bool, len(t.Columns))
		copy(num, t.Num)
		for _, row := range t.Rows {
			for i, c := range row {
				if i < len(num) && c.Num {
					num[i] = true
				}
			}
		}
		t.Num = num
	}
}

// trReportHTML renders a tree report.
func trReportHTML(r trReport) ([]byte, error) {
	for p := range r.Pages {
		for b := range r.Pages[p].Blocks {
			trFixBlock(&r.Pages[p].Blocks[b])
		}
		for t := range r.Pages[p].Tabs {
			for b := range r.Pages[p].Tabs[t].Blocks {
				trFixBlock(&r.Pages[p].Tabs[t].Blocks[b])
			}
		}
	}
	if r.Generator == "" {
		r.Generator = vmReportGeneratorLine
	}
	first := ""
	if len(r.Views) > 0 {
		first = r.Views[0].ID
	}
	var out bytes.Buffer
	err := trReportPage.Execute(&out, map[string]interface{}{"R": r, "FirstView": first, "ScriptHash": vmReportScriptHash, "Script": template.JS(vmReportScript),
		"Style": template.CSS(vmReportStyle), "Icons": template.HTML(vmReportIcons), "MoreIcons": template.HTML(trReportIcons)})
	if err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
