package main

// The interactive HTML form of a status report (statusreports.go): one
// self-contained page with a contents list, summary tiles that filter the
// table they count, a search box and sortable columns on every table, and
// print CSS that shows everything. It makes no request; its one script is
// allowed by the page's CSP only through its exact hash, and every value
// goes through html/template. Without script every row still shows.

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"html/template"
)

const srReportScript = `(function(){
function all(s,r){return Array.prototype.slice.call((r||document).querySelectorAll(s));}
function rowsOf(id){var t=document.getElementById(id);return t?all('tbody tr',t):[];}
var filters={},searches={};
function apply(id){rowsOf(id).forEach(function(tr){var f=filters[id],q=searches[id];var ok=(!f||tr.getAttribute('data-tone')===f)&&(!q||tr.textContent.toLowerCase().indexOf(q)>=0);tr.style.display=ok?'':'none';});
var n=0;rowsOf(id).forEach(function(tr){if(tr.style.display!=='none'){n++;}});var c=document.querySelector('[data-sr-count="'+id+'"]');if(c){c.textContent=n+' shown';}}
all('[data-sr-table]').forEach(function(b){b.addEventListener('click',function(){var id=b.getAttribute('data-sr-table'),f=b.getAttribute('data-sr-filter')||'';filters[id]=filters[id]===f?'':f;
all('[data-sr-table="'+id+'"]').forEach(function(o){o.setAttribute('aria-pressed',(filters[id]&&o.getAttribute('data-sr-filter')===filters[id])?'true':'false');});apply(id);var t=document.getElementById(id);if(t){t.scrollIntoView({block:'start'});}});});
all('[data-sr-search]').forEach(function(i){i.addEventListener('input',function(){var id=i.getAttribute('data-sr-search');searches[id]=i.value.toLowerCase().trim();apply(id);});});
function key(td){var t=(td.getAttribute('data-sort')||td.textContent||'').trim();var n=parseFloat(t.replace(/[,%]/g,''));return isNaN(n)||!/^[\d.,%\s-]+$/.test(t)?t.toLowerCase():n;}
all('th button[data-sr-col]').forEach(function(b){b.addEventListener('click',function(){var th=b.parentNode,table=th.closest('table'),i=+b.getAttribute('data-sr-col'),dir=th.getAttribute('aria-sort')==='ascending'?-1:1;
all('th',table).forEach(function(h){h.removeAttribute('aria-sort');});th.setAttribute('aria-sort',dir>0?'ascending':'descending');var body=table.tBodies[0],list=all('tr',body);
list.sort(function(x,y){var a=key(x.cells[i]),c=key(y.cells[i]);if(a===c){return 0;}if(a===''){return 1;}if(c===''){return -1;}return (a<c?-1:1)*dir;});list.forEach(function(tr){body.appendChild(tr);});});});
document.documentElement.className+=' js';
})();`

var srReportScriptHash = func() string {
	sum := sha256.Sum256([]byte(srReportScript))
	return "sha256-" + base64.StdEncoding.EncodeToString(sum[:])
}()

var srReportPage = template.Must(template.New("sr").Funcs(template.FuncMap{
	"when": uiWhen,
	"inc":  func(i int) int { return i + 1 },
	"barw": func(b srBar, c *srChart) template.CSS {
		return template.CSS(fmt.Sprintf("width:%d%%", srPercent(b, c.max())))
	},
}).Parse(`<!doctype html>
<html lang="en"{{if .Theme}} data-theme="{{.Theme}}"{{end}}><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; script-src '{{.Hash}}'; img-src data:">
<title>{{.Doc.Title}} - {{.Doc.Subtitle}}</title>
<style>
:root{--ink:#172033;--mute:#52647c;--line:#dbe3ed;--soft:#f4f6fa;--brand:#14274a;--accent:{{.Accent}};--bg:#fff;--tile:#f7f9fc}
html[data-theme=dark]{--ink:#e3e9f2;--mute:#9fb0c6;--line:#2e3c52;--soft:#1a2434;--brand:#0c1628;--bg:#111a28;--tile:#18222f}
*{box-sizing:border-box}body{margin:0;font:14px/1.45 "Segoe UI",Arial,sans-serif;color:var(--ink);background:var(--bg)}
header{background:var(--brand);color:#fff;padding:22px 28px}header h1{margin:0;font-size:24px}header p{margin:4px 0 0;color:#c9d6ee}
.wrap{display:flex;align-items:flex-start}nav{position:sticky;top:0;flex:0 0 230px;max-height:100vh;overflow:auto;padding:16px;border-right:1px solid var(--line);background:var(--soft)}
nav a{display:block;color:var(--ink);text-decoration:none;padding:4px 6px;border-radius:4px}nav a:hover{background:#e5ebf4}nav a.l2{padding-left:18px;color:var(--mute);font-size:13px}
main{flex:1;min-width:0;padding:20px 28px 40px}h2{font-size:19px;margin:28px 0 6px;border-bottom:2px solid var(--accent);padding-bottom:4px}h3{font-size:16px;margin:22px 0 6px}
.lead{color:var(--mute);margin:0 0 10px}.facts{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:6px 18px;margin:0 0 14px}.facts div{font-size:13px}.facts b{color:var(--mute);font-weight:600;margin-right:6px}
.tiles{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:10px;margin:8px 0 6px}
.tile{display:block;text-align:left;border:1px solid var(--line);border-left:5px solid #c7d3e3;border-radius:8px;background:var(--tile);padding:10px 12px;font:inherit;color:inherit}
button.tile{cursor:pointer}button.tile[aria-pressed=true]{outline:2px solid var(--accent)}
.tile strong{display:block;font-size:24px}.tile span{font-weight:600}.tile small{display:block;color:var(--mute)}
.t-good{border-left-color:#2f9e63;background:#e6f6ee}.t-warn{border-left-color:#e0a526;background:#fff4dc}.t-bad{border-left-color:#d64545;background:#fde8e8}.t-live{border-left-color:#2563eb;background:#e8f0fe}
.tools{display:flex;gap:10px;align-items:center;margin:8px 0}.tools input{font:inherit;padding:5px 8px;border:1px solid var(--line);border-radius:6px;min-width:240px}.tools span{color:var(--mute);font-size:13px}
table{width:100%;border-collapse:collapse;margin:4px 0 12px}th,td{border-bottom:1px solid var(--line);padding:6px 8px;text-align:left;vertical-align:top}
th{background:var(--soft);font-weight:600;font-size:13px;position:sticky;top:0}th button{all:unset;cursor:pointer}th[aria-sort=ascending] button::after{content:" \25B2"}th[aria-sort=descending] button::after{content:" \25BC"}
td small{display:block;color:var(--mute)}.chip{display:inline-block;border-radius:10px;padding:1px 8px;font-size:12.5px;font-weight:600;background:var(--soft);color:var(--mute)}
.c-good{background:#e6f6ee;color:#1d6b43}.c-warn{background:#fff4dc;color:#7a5410}.c-bad{background:#fde8e8;color:#8c2626}.c-live{background:#e8f0fe;color:#245eae}
dl{display:grid;grid-template-columns:minmax(140px,max-content) 1fr;gap:4px 16px;margin:6px 0}dt{color:var(--mute);font-weight:600}dd{margin:0}
.note{border-left:4px solid #e0a526;background:#fffaf0;padding:6px 10px;margin:6px 0;border-radius:4px}.empty{color:var(--mute);font-style:italic}
footer{color:var(--mute);font-size:12px;border-top:1px solid var(--line);margin-top:30px;padding-top:8px}
html:not(.js) .tools{display:none}
header{display:flex;align-items:center;gap:18px}header img{max-height:56px;max-width:180px;background:#fff;border-radius:6px;padding:4px}
.chart{margin:8px 0 14px;padding:10px 12px;border:1px solid var(--line);border-radius:8px}.chart figcaption{font-weight:600;margin-bottom:6px}
.bar{display:grid;grid-template-columns:minmax(90px,220px) 1fr minmax(90px,max-content);gap:10px;align-items:center;font-size:13px;margin:3px 0}
.bar .bt{height:12px;background:var(--soft);border-radius:6px;overflow:hidden}.bar i{display:block;height:100%;background:var(--accent);border-radius:6px}
.bar i.c-good{background:#2f9e63}.bar i.c-warn{background:#e0a526}.bar i.c-bad{background:#d64545}.bar .bv{color:var(--mute)}
html[data-theme=dark] .t-good,html[data-theme=dark] .c-good{background:#173a2a;color:#9be3bd}html[data-theme=dark] .t-warn,html[data-theme=dark] .c-warn{background:#3d3112;color:#f3d48a}
html[data-theme=dark] .t-bad,html[data-theme=dark] .c-bad{background:#45191c;color:#f5b1b1}html[data-theme=dark] .t-live,html[data-theme=dark] .c-live{background:#16294a;color:#a9c6f5}
html[data-theme=dark] .note{background:#2c2614}html[data-theme=dark] nav a:hover{background:#243149}
@media (prefers-color-scheme:dark){html[data-theme=auto]{--ink:#e3e9f2;--mute:#9fb0c6;--line:#2e3c52;--soft:#1a2434;--brand:#0c1628;--bg:#111a28;--tile:#18222f}
html[data-theme=auto] .t-good,html[data-theme=auto] .c-good{background:#173a2a;color:#9be3bd}html[data-theme=auto] .t-warn,html[data-theme=auto] .c-warn{background:#3d3112;color:#f3d48a}
html[data-theme=auto] .t-bad,html[data-theme=auto] .c-bad{background:#45191c;color:#f5b1b1}html[data-theme=auto] .t-live,html[data-theme=auto] .c-live{background:#16294a;color:#a9c6f5}html[data-theme=auto] .note{background:#2c2614}}
@media (max-width:900px){.wrap{display:block}nav{position:static;max-height:none;border-right:0;border-bottom:1px solid var(--line)}main{padding:16px}}
@media print{html[data-theme]{--ink:#172033;--mute:#52647c;--line:#dbe3ed;--soft:#f4f6fa;--bg:#fff;--tile:#f7f9fc}nav,.tools{display:none}.wrap{display:block}tr{display:table-row!important}th{position:static}header{background:none;color:var(--ink);padding:0 0 8px}header p{color:var(--mute)}h2{break-after:avoid}}
</style></head><body>
<header>{{if .Logo}}<img src="{{.Logo}}" alt="Logo">{{end}}<div><h1>{{.Doc.Title}}</h1><p>{{.Doc.Subtitle}}</p></div></header>
<div class="wrap"><nav aria-label="Contents"><a href="#top"><b>Summary</b></a>{{range .Doc.Sections}}<a href="#{{.ID}}"{{if eq .Level 2}} class="l2"{{end}}>{{.Title}}</a>{{end}}</nav>
<main id="top">
<div class="facts">{{range .Doc.Facts}}<div><b>{{index . 0}}</b>{{index . 1}}</div>{{end}}</div>
{{if .Doc.Tiles}}<div class="tiles">{{range .Doc.Tiles}}{{if .Table}}<button type="button" class="tile t-{{.Tone}}" data-sr-table="{{.Table}}" data-sr-filter="{{.Filter}}" aria-pressed="false" title="Show these in the table"><strong>{{.Value}}</strong><span>{{.Label}}</span>{{if .Detail}}<small>{{.Detail}}</small>{{end}}</button>{{else}}<div class="tile t-{{.Tone}}"><strong>{{.Value}}</strong><span>{{.Label}}</span>{{if .Detail}}<small>{{.Detail}}</small>{{end}}</div>{{end}}{{end}}</div>{{end}}
{{range .Doc.Sections}}<section id="{{.ID}}">{{if eq .Level 2}}<h3>{{.Title}}</h3>{{else}}<h2>{{.Title}}</h2>{{end}}{{if .Lead}}<p class="lead">{{.Lead}}</p>{{end}}
{{range .Blocks}}{{if eq .Kind "para"}}<p>{{.Text}}</p>{{else if eq .Kind "note"}}<p class="note">{{.Text}}</p>{{else if eq .Kind "chart"}}{{with .Chart}}{{$c := .}}<figure class="chart" id="{{.ID}}"><figcaption>{{.Title}}</figcaption>{{range .Bars}}<div class="bar"><span>{{.Label}}</span><span class="bt"><i class="c-{{.Tone}}" style="{{barw . $c}}"></i></span><span class="bv">{{.Text}}</span></div>{{end}}</figure>{{end}}{{else if eq .Kind "kv"}}<dl>{{range .Pairs}}<dt>{{index . 0}}</dt><dd>{{index . 1}}</dd>{{end}}</dl>{{else if eq .Kind "table"}}{{with .Table}}{{if .Rows}}<div class="tools"><input type="search" placeholder="Search this table" aria-label="Search this table" data-sr-search="{{.ID}}"><span data-sr-count="{{.ID}}">{{len .Rows}} shown</span></div>
<table id="{{.ID}}"><thead><tr>{{range $i, $c := .Columns}}<th scope="col"><button type="button" data-sr-col="{{$i}}">{{$c}}</button></th>{{end}}</tr></thead><tbody>{{range .Rows}}<tr data-tone="{{.Tone}}">{{range .Cells}}<td>{{if .Link}}<a href="#{{.Link}}">{{end}}{{if .Tone}}<span class="chip c-{{.Tone}}">{{.Text}}</span>{{else if .Bold}}<b>{{.Text}}</b>{{else}}{{.Text}}{{end}}{{if .Link}}</a>{{end}}{{if .Sub}}<small>{{.Sub}}</small>{{end}}</td>{{end}}</tr>{{end}}</tbody></table>{{else}}<p class="empty">{{.Empty}}</p>{{end}}{{end}}{{end}}{{end}}</section>
{{end}}
<footer>{{.Doc.Generator}} {{.Version}}, {{when .Doc.Generated}}. Written from what this application holds; nothing was changed to write it.</footer>
</main></div>
<script>{{.Script}}</script>
</body></html>`))

func srReportHTML(doc srDoc, version string) ([]byte, error) {
	var out bytes.Buffer
	accent := doc.Look.AccentHex
	if accent == "" {
		accent = srAccentHex("")
	}
	logo := template.URL("")
	if len(doc.Look.Logo) > 0 && (doc.Look.LogoType == "png" || doc.Look.LogoType == "jpeg") {
		logo = template.URL("data:image/" + doc.Look.LogoType + ";base64," + base64.StdEncoding.EncodeToString(doc.Look.Logo))
	}
	err := srReportPage.Execute(&out, map[string]interface{}{"Doc": doc, "Version": version, "Hash": srReportScriptHash, "Script": template.JS(srReportScript),
		"Accent": template.CSS("#" + accent), "Theme": doc.Look.Theme, "Logo": logo})
	if err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
