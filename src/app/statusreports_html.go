package main

// The interactive HTML form of a status report (statusreports.go), drawn
// in the Discovery and Readiness report's design (vmreport_html.go): its
// style sheet, a top bar with search and Print, a side list that groups
// every section under its cluster, vCenter or host, one page per section
// with its parts as cards, tiles that filter the table they count, chips
// and role badges, and tables that sort and filter. It makes no request;
// its one script is allowed by the page's CSP only through its exact hash,
// and every value goes through html/template. Without script every page
// shows one after another, as it does in print.

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"html/template"
	"strings"
)

const srReportScript = `(function(){
var d=document,root=d.documentElement;root.className+=' js';
function all(s,c){return Array.prototype.slice.call((c||d).querySelectorAll(s));}
function one(s,c){return (c||d).querySelector(s);}
function has(el,c){return el&&el.classList&&el.classList.contains(c);}
var pages=all('.pg'),side=one('.side'),title=d.title;
function pageOf(el){while(el&&!has(el,'pg')){el=el.parentNode;}return el;}
function reveal(a){var li=a.parentNode.parentNode;while(li&&li.tagName==='LI'){li.classList.add('open');li=li.parentNode.parentNode;}}
function select(id){all('.sel',side).forEach(function(a){a.classList.remove('sel');});var href='#'+id;all('a',side).forEach(function(a){if(a.getAttribute('href')===href){a.classList.add('sel');reveal(a);
 var r=a.getBoundingClientRect(),s=side.getBoundingClientRect();if(r.top<s.top){side.scrollTop-=s.top-r.top+40;}else if(r.bottom>s.bottom){side.scrollTop+=r.bottom-s.bottom+40;}}});}
function go(){var id=decodeURIComponent(location.hash.slice(1))||'rpt-summary';var el=d.getElementById(id);if(!el||!pageOf(el)){id='rpt-summary';el=d.getElementById(id);}if(!el){return;}
 var det=el;while(det&&det!==d.body){if(det.tagName==='DETAILS'){det.open=true;}det=det.parentNode;}
 var pg=pageOf(el);pages.forEach(function(p){p.hidden=p!==pg;});select(pg.id);if(el!==pg){select(el.id);}var h=one('h2',pg);d.title=(h?h.textContent.replace(/\s+/g,' ').trim()+' - ':'')+title;
 if(el!==pg){el.scrollIntoView();el.classList.remove('flash');void el.offsetWidth;el.classList.add('flash');}else{window.scrollTo(0,0);}}
window.addEventListener('hashchange',go);
all('.tree li').forEach(function(li){if(!one('ul',li)){var t=one('.tw',li);if(t){t.classList.add('leaf');}}});
all('.tree>li').forEach(function(li){li.classList.add('open');});
all('.tree .tw').forEach(function(b){b.addEventListener('click',function(){var li=b.parentNode.parentNode;li.classList.toggle('open');b.setAttribute('aria-expanded',li.classList.contains('open')?'true':'false');});});
var q=one('#q');
function filterTree(){var text=q.value.trim().toLowerCase();all('.tree').forEach(function(tree){
 function walk(li){var a=one('a',li),own=!text||(a&&a.textContent.toLowerCase().indexOf(text)>=0),kids=false;all(':scope>ul>li',li).forEach(function(c){if(walk(c)){kids=true;}});var show=own||kids;li.classList.toggle('hide',!show);if(text&&kids){li.classList.add('open');}return show;}
 all(':scope>li',tree).forEach(walk);});}
if(q){q.addEventListener('input',filterTree);q.addEventListener('keydown',function(e){if(e.key==='Enter'){var hit=null;all('.tree li').forEach(function(li){var a=one('a',li);if(!hit&&!li.classList.contains('hide')&&q.value&&a.textContent.toLowerCase().indexOf(q.value.trim().toLowerCase())>=0){hit=a;}});if(hit){location.hash=hit.getAttribute('href');}}else if(e.key==='Escape'){q.value='';filterTree();}});}
var tools={};
function apply(id){var t=tools[id];if(!t){return;}var text=t.input?t.input.value.trim().toLowerCase():'',shown=0;
 t.rows.forEach(function(r){var show=(!text||r._t.indexOf(text)>=0)&&(!t.tone||r.getAttribute('data-tone')===t.tone);r.classList.toggle('hide',!show);if(show){shown++;}});
 if(t.count){t.count.textContent=(text||t.tone)?shown+' of '+t.rows.length+' rows':t.rows.length+' rows';}
 all('.tile[data-sr-table="'+id+'"]').forEach(function(o){o.classList.toggle('on',!!t.tone&&o.getAttribute('data-sr-filter')===t.tone);});}
function cellValue(td){var v=td.getAttribute('data-v');return v!==null?v:td.textContent.trim();}
all('table.dt').forEach(function(t){var head=all('thead th',t),body=one('tbody',t);if(!body){return;}var list=all(':scope>tr',body);list.forEach(function(r){r._t=r.textContent.toLowerCase();});
 tools[t.id]={rows:list,tone:''};
 head.forEach(function(th,i){th.classList.add('sort');th.tabIndex=0;function sort(){var dir=th.classList.contains('asc')?-1:1;head.forEach(function(h){h.classList.remove('asc','desc');h.removeAttribute('aria-sort');});th.classList.add(dir>0?'asc':'desc');th.setAttribute('aria-sort',dir>0?'ascending':'descending');
  var rows=all(':scope>tr',body),num=rows.every(function(r){var c=r.children[i];return !c||cellValue(c)===''||/^-?[\d.,]+\s*%?$/.test(cellValue(c));});
  rows.sort(function(a,b){var x=a.children[i]?cellValue(a.children[i]):'',y=b.children[i]?cellValue(b.children[i]):'';if(x===''&&y!==''){return 1;}if(y===''&&x!==''){return -1;}if(num){return ((parseFloat(x.replace(/,/g,''))||0)-(parseFloat(y.replace(/,/g,''))||0))*dir;}return x.localeCompare(y,undefined,{numeric:true,sensitivity:'base'})*dir;});
  rows.forEach(function(r){body.appendChild(r);});}
  th.addEventListener('click',sort);th.addEventListener('keydown',function(e){if(e.key==='Enter'||e.key===' '){e.preventDefault();sort();}});});
 if(list.length<8&&!one('.tile[data-sr-table="'+t.id+'"]')){return;}
 var box=d.createElement('div');box.className='bar-tools';var input=d.createElement('input');input.type='search';input.className='tf';input.placeholder='Filter this table';input.setAttribute('aria-label','Filter this table');var count=d.createElement('span');count.className='count';box.appendChild(input);box.appendChild(count);
 var wrap=t.parentNode;wrap.parentNode.insertBefore(box,wrap);tools[t.id].input=input;tools[t.id].count=count;input.addEventListener('input',function(){apply(t.id);});apply(t.id);});
all('.tile[data-sr-table]').forEach(function(a){a.addEventListener('click',function(){var id=a.getAttribute('data-sr-table'),t=tools[id];if(!t){return;}var f=a.getAttribute('data-sr-filter')||'';t.tone=t.tone===f?'':f;apply(id);});});
window.addEventListener('beforeprint',function(){all('details').forEach(function(x){x.open=true;});});
var p=one('#printAll');if(p){p.addEventListener('click',function(){window.print();});}
d.addEventListener('keydown',function(e){if(e.key==='/'&&q&&d.activeElement!==q&&!/INPUT|SELECT|TEXTAREA/.test((d.activeElement||{}).tagName||'')){e.preventDefault();q.focus();}});
go();
})();`

var srReportScriptHash = func() string {
	sum := sha256.Sum256([]byte(srReportScript))
	return "sha256-" + base64.StdEncoding.EncodeToString(sum[:])
}()

// srReportExtraStyle adds what a status report needs on top of the
// Discovery report's style: role badges, charts of single bars, the logo,
// group cards and the dark look.
const srReportExtraStyle = `
.top .mark img{max-width:34px;max-height:34px;border-radius:6px;background:#fff}
.top .mark svg{width:20px;height:20px;fill:none;stroke:#fff;stroke-width:1.6;stroke-linecap:round;stroke-linejoin:round}
.top .logo{max-height:40px;max-width:160px;background:#fff;border-radius:6px;padding:3px}
.side h2.g{text-transform:none;letter-spacing:0;font-size:12.5px;color:var(--brand-ink);margin-top:14px;padding-top:8px;border-top:1px solid var(--line)}
.badge{display:inline-block;padding:0 8px;margin:1px 4px 1px 0;border-radius:6px;font-size:11px;font-weight:700;line-height:18px;background:#eef2ff;color:#3730a3;border:1px solid #c7d2fe;white-space:nowrap}
.badge.sql{background:#ecfeff;color:#155e75;border-color:#a5f3fc}.badge.dc{background:#fef3c7;color:#854d0e;border-color:#fde68a}
.dt td{overflow-wrap:break-word}.dt td:first-child{white-space:nowrap}
td .sub{display:block;color:var(--muted);font-size:11.5px;margin-top:1px}
.tile[data-sr-table]{cursor:pointer}.tile.on{border-color:var(--brand);box-shadow:0 0 0 2px var(--brand)}
.tile.good:before{background:var(--ready-bar)}.tile.good b{color:var(--ready)}.tile.warn:before{background:var(--review-bar)}.tile.warn b{color:var(--review)}.tile.bad:before{background:var(--blocked-bar)}.tile.bad b{color:var(--blocked)}.tile.live:before{background:var(--brand)}
.gcards{display:grid;grid-template-columns:repeat(auto-fill,minmax(300px,1fr));gap:12px;margin:12px 0}
.gcard{background:#fff;border:1px solid var(--line);border-radius:12px;padding:12px 14px;position:relative;overflow:hidden}
.gcard:before{content:"";position:absolute;left:0;top:0;right:0;height:3px;background:var(--brand)}
.gcard h3{margin:2px 0 2px;font-size:15px;display:flex;gap:8px;align-items:center}.gcard h3 .ic{color:var(--brand)}
.gcard p{margin:0 0 8px;color:var(--muted);font-size:12px}.gcard ul{list-style:none;margin:0;padding:0;display:flex;flex-wrap:wrap;gap:4px 6px}.gcard li a{display:inline-block;background:#f0f4f9;border-radius:6px;padding:2px 9px;font-size:12.5px}
.chart .bar-row{grid-template-columns:minmax(110px,220px) minmax(0,1fr) minmax(110px,max-content)}
.chart .bar .seg{background:var(--brand)}.chart .bar .seg.ready{background:var(--ready-bar)}.chart .bar .seg.review{background:var(--review-bar)}.chart .bar .seg.blocked{background:var(--blocked-bar)}
.gnums{display:flex;flex-wrap:wrap;gap:4px 14px;margin:0 0 10px;font-size:12.5px;color:var(--muted)}.gnums b{color:var(--ink);font-size:15px}
.pg>h2 .gi svg,.tr a .ic svg{width:18px;height:18px;display:block;fill:none;stroke:currentColor;stroke-width:1.6;stroke-linecap:round;stroke-linejoin:round}.pg>h2 .gi{color:var(--brand);width:20px;height:20px}.tr a .ic svg{width:15px;height:15px}
details.sec{background:#fff;border:1px solid var(--line);border-radius:12px;margin:12px 0;overflow:hidden}
details.sec>summary{list-style:none;cursor:pointer;display:flex;align-items:center;gap:10px;padding:11px 16px;background:#f7f9fc;border-bottom:1px solid transparent}
details.sec[open]>summary{border-bottom-color:var(--line)}details.sec>summary::-webkit-details-marker{display:none}
details.sec>summary:before{content:"\25B6";font-size:10px;color:#596b80;transition:transform .12s}details.sec[open]>summary:before{transform:rotate(90deg)}
details.sec>summary h3{margin:0;font-size:15px}details.sec>summary em{font-style:normal;color:var(--muted);font-size:12px}
.sec-body{padding:12px 16px 4px}.sec-body>.tw-wrap:first-child,.sec-body>.card:first-child{margin-top:0}.sec-body .card{background:#fbfcfe}
.card>.kvc,.card>.chart{border:0;padding:0;background:none;margin:4px 0}.card>h4:first-child{margin-top:0}
.chart h4{margin:0 0 10px;font-size:14px}
.omit{margin:12px 0;font-size:12.5px;color:var(--muted)}.omit summary{cursor:pointer;color:#1d4ed8}.omit ul{margin:6px 0 0;padding-left:18px}
.notes{white-space:pre-wrap}
.pg>.card:first-of-type{margin-top:14px}
`

// srReportDarkStyle is the dark look; "D " is replaced by the selector that
// turns it on.
const srReportDarkStyle = `D{--ink:#e3e9f2;--muted:#9fb0c6;--line:#2e3c52;--soft:#0f1724;--brand-ink:#cfe0ff;--ready:#9be3bd;--ready-bg:#173a2a;--review:#f3d48a;--review-bg:#3d3112;--blocked:#f5b1b1;--blocked-bg:#45191c;--skip:#b6c2d2;--skip-bg:#243042}
D body{background:var(--soft)}D a{color:#8fb4ff}D .side,D .card,D .tile,D .gcard,D .note,D .tw-wrap,D table,D .tcard,D .issue{background:#162131;border-color:var(--line)}
D th{background:#1c2a3e;color:#c6d3e6}D th,D td{border-top-color:#233247}D tbody tr:hover td{background:#1b2940}
D .pages a,D .tr a{color:#d3deee}D .pages a:hover,D .tr a:hover,D .tw:hover{background:#22324a}D .pages a.sel,D .tr a.sel{background:#2a3f63;color:#fff}
D .side h2{color:#9fb0c6}D .bar,D .meter{background:#243042}D .gcard li a{background:#22324a}
D .badge{background:#26254a;color:#c7c9ff;border-color:#3f3f7a}D .badge.sql{background:#123640;color:#a5f3fc;border-color:#1f5866}D .badge.dc{background:#3a3112;color:#fde68a;border-color:#6b5a1d}
D details.sec{background:#162131}D details.sec>summary{background:#1c2a3e}D .sec-body .card{background:#131d2c}
D .chip.info{background:#16294a;color:#a9c6f5}D select,D .tf{background:#162131;color:var(--ink);border-color:var(--line)}
`

func srReportCSS(accent string) template.CSS {
	dark := strings.ReplaceAll(srReportDarkStyle, "D ", "html[data-theme=dark] ")
	dark = strings.ReplaceAll(dark, "D{", "html[data-theme=dark]{")
	auto := strings.ReplaceAll(srReportDarkStyle, "D ", "html[data-theme=auto] ")
	auto = strings.ReplaceAll(auto, "D{", "html[data-theme=auto]{")
	css := vmReportStyle + srReportExtraStyle + ":root{--brand:" + accent + "}\n" + dark +
		"@media (prefers-color-scheme:dark){" + auto + "}\n" +
		"@media print{html[data-theme]{--ink:#172033;--muted:#52647c;--line:#dbe3ed;--soft:#f4f6fa}html[data-theme] body,html[data-theme] .card,html[data-theme] .tile,html[data-theme] .gcard,html[data-theme] table,html[data-theme] .tw-wrap{background:#fff;color:#172033}html[data-theme] th{background:#f0f4f9;color:#334156}.omit[open],.omit{display:block}}"
	return template.CSS(css)
}

// srHTMLPage is one page of the web report: a top-level section with the
// level-2 sections under it.
type srHTMLPage struct {
	srSection
	GroupID string
	Subs    []srSection
}

// srHTMLNavGroup is one group of the side list.
type srHTMLNavGroup struct {
	srGroup
	Pages []srHTMLPage
}

func srHTMLPages(doc srDoc) (loose []srHTMLPage, groups []srHTMLNavGroup) {
	gs := srGroups(doc)
	idx := map[string]int{}
	for i, g := range gs {
		idx[g.Name] = i
		groups = append(groups, srHTMLNavGroup{srGroup: g})
	}
	var cur *srHTMLPage
	pages := []srHTMLPage{}
	for _, s := range doc.Sections {
		if s.Level >= 2 && cur != nil && s.Group == cur.Group {
			cur.Subs = append(cur.Subs, s)
			continue
		}
		p := srHTMLPage{srSection: s}
		if i, ok := idx[s.Group]; ok {
			p.GroupID = gs[i].ID
		}
		pages = append(pages, p)
		cur = &pages[len(pages)-1]
	}
	for _, p := range pages {
		if i, ok := idx[p.Group]; ok && p.Group != "" {
			groups[i].Pages = append(groups[i].Pages, p)
		} else {
			loose = append(loose, p)
		}
	}
	return loose, groups
}

func srToneClass(tone string) string {
	switch tone {
	case srGood:
		return "ready"
	case srWarn:
		return "review"
	case srBad:
		return "blocked"
	case srLive:
		return "info"
	}
	return ""
}

func srBadgeClass(text string) string {
	t := strings.ToLower(text)
	switch {
	case strings.Contains(t, "sql"):
		return "sql"
	case t == "dc" || strings.Contains(t, "domain controller"):
		return "dc"
	}
	return ""
}

// srColWidths turns a table's weights into column widths.
func srColWidths(t *srTable) []template.CSS {
	if t == nil || len(t.Weights) != len(t.Columns) {
		return nil
	}
	sum := 0
	for _, w := range t.Weights {
		sum += w
	}
	if sum <= 0 {
		return nil
	}
	out := make([]template.CSS, len(t.Weights))
	for i, w := range t.Weights {
		out[i] = template.CSS(fmt.Sprintf("width:%.1f%%", float64(w)*100/float64(sum)))
	}
	return out
}

const srReportBlocks = `{{define "blocks"}}{{range .}}{{if eq .Kind "para"}}<p>{{.Text}}</p>{{else if eq .Kind "note"}}<p class="note">{{.Text}}</p>{{else if eq .Kind "chart"}}{{with .Chart}}{{$c := .}}<figure class="card chart" id="{{.ID}}"><h4>{{.Title}}</h4><div class="bars">{{range .Bars}}<div class="bar-row"><span class="lbl">{{.Label}}</span><span class="bar"><i class="seg {{tone .Tone}}" style="{{barw . $c}}"></i></span><span class="nums">{{.Text}}</span></div>{{end}}</div></figure>{{end}}{{else if eq .Kind "kv"}}<div class="card kvc"><div class="kv">{{range .Pairs}}<div><b>{{index . 0}}</b>{{index . 1}}</div>{{end}}</div></div>{{else if eq .Kind "table"}}{{with .Table}}{{if .Rows}}<div class="tw-wrap"><table class="dt" id="t-{{.ID}}">{{with widths .}}<colgroup>{{range .}}<col style="{{.}}">{{end}}</colgroup>{{end}}<thead><tr>{{range .Columns}}<th scope="col">{{.}}</th>{{end}}</tr></thead><tbody>{{range .Rows}}<tr data-tone="{{.Tone}}">{{range .Cells}}<td>{{if .Link}}<a href="#{{.Link}}">{{end}}{{if .Tone}}<span class="chip {{tone .Tone}}">{{.Text}}</span>{{else if .Badges}}{{range .Badges}}<span class="badge {{badge .}}">{{.}}</span>{{end}}{{else if .Bold}}<b>{{.Text}}</b>{{else}}{{.Text}}{{end}}{{if .Link}}</a>{{end}}{{if .Sub}}<span class="sub">{{.Sub}}</span>{{end}}</td>{{end}}</tr>{{end}}</tbody></table></div>{{else}}<p class="empty">{{.Empty}}</p>{{end}}{{end}}{{end}}{{end}}{{end}}`

const srReportNavItem = `{{define "navpage"}}<li><div class="tr"><button type="button" class="tw" aria-label="Show or hide" aria-expanded="false">&#9654;</button><a href="#{{.ID}}"><span>{{.Title}}</span>{{with .Subs}}<em>{{len .}}</em>{{end}}</a></div>{{with .Subs}}<ul>{{range .}}<li><div class="tr"><button type="button" class="tw" aria-label="Show or hide">&#9654;</button><a href="#{{.ID}}"><span>{{.Title}}</span></a></div></li>{{end}}</ul>{{end}}</li>{{end}}`

const srReportPageItem = `{{define "page"}}<section class="pg" id="{{.ID}}"><p class="crumb"><a href="#rpt-summary">Summary</a></p><h2>{{.Title}}</h2>{{if .Lead}}<p class="lead">{{.Lead}}</p>{{end}}
{{template "blocks" .Blocks}}
{{range .Subs}}<section class="card" id="{{.ID}}"><h3>{{.Title}}</h3>{{if .Lead}}<p class="lead">{{.Lead}}</p>{{end}}{{template "blocks" .Blocks}}</section>{{end}}</section>
{{end}}
{{define "tiles"}}<div class="tiles">{{range .}}{{if .Table}}<a class="tile {{.Tone}}" href="#t-{{.Table}}" data-sr-table="t-{{.Table}}" data-sr-filter="{{.Filter}}" title="Show these in the table"><b>{{.Value}}</b><span>{{.Label}}</span>{{if .Detail}}<small>{{.Detail}}</small>{{end}}</a>{{else}}<div class="tile {{.Tone}}"><b>{{.Value}}</b><span>{{.Label}}</span>{{if .Detail}}<small>{{.Detail}}</small>{{end}}</div>{{end}}{{end}}</div>{{end}}
{{define "group"}}<section class="pg" id="{{.ID}}"><p class="crumb"><a href="#rpt-summary">Summary</a></p><h2><span class="ic gi">` + srGroupIcon + `</span>{{.Name}}</h2>{{if .Note}}<p class="lead">{{.Note}}</p>{{end}}
{{with .Tiles}}{{template "tiles" .}}{{end}}
{{range .Pages}}{{template "sec" .}}{{end}}</section>
{{end}}
{{define "sec"}}<details class="sec" id="{{.ID}}" open><summary><h3>{{.Title}}</h3>{{with .Subs}}<em>{{len .}}</em>{{end}}</summary><div class="sec-body">{{if .Lead}}<p class="lead">{{.Lead}}</p>{{end}}{{template "blocks" .Blocks}}
{{range .Subs}}<section class="card" id="{{.ID}}"><h4>{{.Title}}</h4>{{if .Lead}}<p class="lead">{{.Lead}}</p>{{end}}{{template "blocks" .Blocks}}</section>{{end}}</div></details>
{{end}}`

const srGroupIcon = `<svg viewBox="0 0 16 16" aria-hidden="true"><rect x="1.5" y="2" width="6" height="5" rx="1"/><rect x="8.5" y="2" width="6" height="5" rx="1"/><rect x="5" y="9" width="6" height="5" rx="1"/></svg>`

var srReportPage = template.Must(template.New("sr").Funcs(template.FuncMap{
	"when":   uiWhen,
	"tone":   srToneClass,
	"badge":  srBadgeClass,
	"widths": srColWidths,
	"barw": func(b srBar, c *srChart) template.CSS {
		return template.CSS(fmt.Sprintf("width:%d%%", srPercent(b, c.max())))
	},
}).Parse(srReportBlocks + srReportNavItem + srReportPageItem + `<!doctype html>
<html lang="en"{{if .Theme}} data-theme="{{.Theme}}"{{end}}><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; script-src '{{.Hash}}'; img-src data:">
<title>{{.Doc.Title}} - {{.Doc.Subtitle}}</title>
<style>{{.Style}}</style></head><body>
<header class="top"><span class="mark">{{if .Logo}}<img src="{{.Logo}}" alt="">{{else}}<svg viewBox="0 0 16 16" aria-hidden="true"><rect x="2" y="2" width="12" height="12" rx="2"/><path d="M5 6h6M5 8.5h6M5 11h4"/></svg>{{end}}</span>
<div><h1>{{.Doc.Title}}</h1><p class="sub">{{.Doc.Subtitle}}</p></div>
<div class="tools"><input id="q" type="search" placeholder="Find a section (press /)" aria-label="Find a section"><button type="button" class="btn" id="printAll">Print</button></div></header>
<div class="shell"><nav class="side" aria-label="Contents"><h2>Report</h2><ul class="pages"><li><a href="#rpt-summary">Summary{{with .Doc.Tiles}}<em>{{len .}}</em>{{end}}</a></li></ul>
{{with .Loose}}<h2>Sections</h2><ul class="tree on">{{range .}}{{template "navpage" .}}{{end}}</ul>{{end}}
{{with .Groups}}<h2>Environments</h2><ul class="tree on">{{range .}}<li><div class="tr"><button type="button" class="tw" aria-label="Show or hide" aria-expanded="true">&#9654;</button><a href="#{{.ID}}" class="grp" title="{{.Note}}"><span class="ic">` + srGroupIcon + `</span><span>{{.Name}}</span><em>{{len .Pages}}</em></a></div><ul>{{range .Pages}}{{template "navpage" .}}{{end}}</ul></li>{{end}}</ul>{{end}}
</nav>
<main>
<section class="pg" id="rpt-summary"><h2>{{.Doc.Title}}</h2><p class="lead">{{.Doc.Subtitle}}</p>
{{with .Doc.Tiles}}{{template "tiles" .}}{{end}}
{{with .Groups}}<div class="gcards">{{range .}}<div class="gcard"><h3><span class="ic">` + srGroupIcon + `</span><a href="#{{.ID}}">{{.Name}}</a></h3>{{if .Note}}<p>{{.Note}}</p>{{end}}{{with .Tiles}}<div class="gnums">{{range .}}<span><b>{{.Value}}</b> {{.Label}}</span>{{end}}</div>{{end}}<ul>{{range .Pages}}<li><a href="#{{.ID}}">{{.Title}}</a></li>{{end}}</ul></div>{{end}}</div>{{end}}
{{range .Loose}}{{template "sec" .}}{{end}}
<section class="card"><h3>About this report</h3><div class="kv">{{range .Doc.Facts}}<div><b>{{index . 0}}</b>{{index . 1}}</div>{{end}}</div></section>
{{with .Doc.Omitted}}<details class="omit"><summary>{{len .}} parts had nothing to show and are left out</summary><ul>{{range .}}<li>{{.}}</li>{{end}}</ul></details>{{end}}
</section>
{{range .Groups}}{{template "group" .}}{{end}}
<p class="foot">{{.Doc.Generator}} {{.Version}}, {{when .Doc.Generated}}. Written from what this application holds; nothing was changed on any server or VM to write it.</p>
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
	loose, groups := srHTMLPages(doc)
	err := srReportPage.Execute(&out, map[string]interface{}{"Doc": doc, "Version": version, "Hash": srReportScriptHash, "Script": template.JS(srReportScript),
		"Style": srReportCSS("#" + accent), "Theme": doc.Look.Theme, "Logo": logo, "Loose": loose, "Groups": groups})
	if err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
