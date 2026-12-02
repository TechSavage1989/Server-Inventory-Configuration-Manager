package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Spreadsheet, JSON and Markdown forms of a status report. Every cell of the
// spreadsheet is an inline string, so nothing in it is ever taken as a
// formula.

const srXLSXMaxSheets = 200

type srSheet struct {
	name   string
	header []string
	rows   [][]string
}

func srCellText(c srCell) string {
	return strings.TrimSpace(c.Text + " " + c.Sub)
}

// srSheets is the Summary sheet, then one sheet per table.
func srSheets(doc srDoc) []srSheet {
	summary := srSheet{name: "Summary", header: []string{doc.Title, doc.Subtitle}}
	for _, f := range doc.Facts {
		summary.rows = append(summary.rows, []string{f[0], f[1]})
	}
	if len(doc.Tiles) > 0 {
		summary.rows = append(summary.rows, []string{"", ""})
		for _, t := range doc.Tiles {
			summary.rows = append(summary.rows, []string{t.Label, strings.TrimSpace(t.Value + " " + t.Detail)})
		}
	}
	sheets := []srSheet{summary}
	used := map[string]bool{"summary": true}
	for _, s := range doc.Sections {
		for _, b := range s.Blocks {
			if b.Table == nil || len(sheets) >= srXLSXMaxSheets {
				continue
			}
			sheet := srSheet{name: srSheetName(s.Title, used), header: b.Table.Columns}
			for _, r := range b.Table.Rows {
				line := make([]string, len(r.Cells))
				for i, c := range r.Cells {
					line[i] = srCellText(c)
				}
				sheet.rows = append(sheet.rows, line)
			}
			sheets = append(sheets, sheet)
		}
	}
	return sheets
}

// srSheetName is a sheet name Excel accepts: at most 31 characters, none of
// []:*?/\, not empty and not used before.
func srSheetName(title string, used map[string]bool) string {
	clean := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`[]:*?/\`, r) || r < 32 {
			return ' '
		}
		return r
	}, title)
	clean = strings.Trim(strings.TrimSpace(clean), "'")
	if clean == "" {
		clean = "Table"
	}
	cut := func(s string, n int) string {
		r := []rune(s)
		if len(r) > n {
			r = r[:n]
		}
		return strings.TrimSpace(string(r))
	}
	name := cut(clean, 31)
	for n := 2; used[strings.ToLower(name)]; n++ {
		suffix := " (" + strconv.Itoa(n) + ")"
		name = cut(clean, 31-len(suffix)) + suffix
	}
	used[strings.ToLower(name)] = true
	return name
}

func srColName(i int) string {
	name := ""
	for i++; i > 0; i = (i - 1) / 26 {
		name = string(rune('A'+(i-1)%26)) + name
	}
	return name
}

func srXMLText(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '&':
			b.WriteString("&amp;")
		case r == '<':
			b.WriteString("&lt;")
		case r == '>':
			b.WriteString("&gt;")
		case r == '"':
			b.WriteString("&quot;")
		case r == '\t' || r == '\n' || r == '\r':
			b.WriteRune(r)
		case r < 32 || r == 0xFFFE || r == 0xFFFF:
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func srSheetXML(sh srSheet) string {
	cols := len(sh.header)
	for _, r := range sh.rows {
		if len(r) > cols {
			cols = len(r)
		}
	}
	if cols == 0 {
		cols = 1
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n")
	b.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">`)
	b.WriteString(`<sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews>`)
	b.WriteString(`<cols>`)
	for i := 0; i < cols; i++ {
		width := 14
		for _, r := range append([][]string{sh.header}, sh.rows...) {
			if i < len(r) {
				if n := len([]rune(r[i])) + 2; n > width {
					width = n
				}
			}
		}
		if width > 60 {
			width = 60
		}
		b.WriteString(fmt.Sprintf(`<col min="%d" max="%d" width="%d" customWidth="1"/>`, i+1, i+1, width))
	}
	b.WriteString(`</cols><sheetData>`)
	row := func(n int, cells []string, style string) {
		b.WriteString(`<row r="` + strconv.Itoa(n) + `">`)
		for i, v := range cells {
			ref := srColName(i) + strconv.Itoa(n)
			b.WriteString(`<c r="` + ref + `" t="inlineStr"` + style + `><is><t xml:space="preserve">` + srXMLText(v) + `</t></is></c>`)
		}
		b.WriteString(`</row>`)
	}
	row(1, sh.header, ` s="1"`)
	for i, r := range sh.rows {
		row(i+2, r, "")
	}
	b.WriteString(`</sheetData>`)
	if sh.name != "Summary" && len(sh.rows) > 0 {
		b.WriteString(`<autoFilter ref="A1:` + srColName(cols-1) + strconv.Itoa(len(sh.rows)+1) + `"/>`)
	}
	b.WriteString(`</worksheet>`)
	return b.String()
}

// writeStatusReportXLSX writes the Excel form.
func writeStatusReportXLSX(path string, doc srDoc) error {
	sheets := srSheets(doc)
	var types, rels, list strings.Builder
	for i, sh := range sheets {
		n := strconv.Itoa(i + 1)
		types.WriteString(`<Override PartName="/xl/worksheets/sheet` + n + `.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`)
		rels.WriteString(`<Relationship Id="rId` + n + `" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet` + n + `.xml"/>`)
		list.WriteString(`<sheet name="` + srXMLText(sh.name) + `" sheetId="` + n + `" r:id="rId` + n + `"/>`)
	}
	names := []string{}
	for i, sh := range sheets {
		if sh.name != "Summary" && len(sh.rows) > 0 {
			cols := len(sh.header)
			if cols == 0 {
				cols = 1
			}
			names = append(names, `<definedName name="_xlnm._FilterDatabase" localSheetId="`+strconv.Itoa(i)+`" hidden="1">'`+strings.ReplaceAll(srXMLText(sh.name), "'", "''")+`'!$A$1:$`+srColName(cols-1)+`$`+strconv.Itoa(len(sh.rows)+1)+`</definedName>`)
		}
	}
	defined := ""
	if len(names) > 0 {
		defined = `<definedNames>` + strings.Join(names, "") + `</definedNames>`
	}
	stylesID := strconv.Itoa(len(sheets) + 1)
	files := []struct{ name, content string }{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/><Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/>` + types.String() + `</Types>`},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/></Relationships>`},
		{"docProps/core.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" + `<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>` + srXMLText(doc.Title+" - "+doc.Subtitle) + `</dc:title></cp:coreProperties>`},
		{"xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" + `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>` + list.String() + `</sheets>` + defined + `</workbook>`},
		{"xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + rels.String() + `<Relationship Id="rId` + stylesID + `" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`},
		{"xl/styles.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" + `<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts><fills count="3"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill><fill><patternFill patternType="solid"><fgColor rgb="FFE9EEF5"/><bgColor indexed="64"/></patternFill></fill></fills><borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders><cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs><cellXfs count="2"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/><xf numFmtId="0" fontId="1" fillId="2" borderId="0" xfId="0" applyFont="1" applyFill="1"/></cellXfs><cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`},
	}
	for i, sh := range sheets {
		files = append(files, struct{ name, content string }{"xl/worksheets/sheet" + strconv.Itoa(i+1) + ".xml", srSheetXML(sh)})
	}
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	for _, f := range files {
		w, err := zw.Create(f.name)
		if err != nil {
			return err
		}
		if _, err := w.Write([]byte(f.content)); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return srWriteNew(path, archive.Bytes())
}

// writeStatusReportJSON writes the report's data as JSON (without the logo).
func writeStatusReportJSON(path string, doc srDoc, version string) error {
	data, err := json.MarshalIndent(struct {
		Format  string `json:"format"`
		Schema  int    `json:"schema"`
		Version string `json:"version,omitempty"`
		Report  srDoc  `json:"report"`
	}{"status-report", 1, version, doc}, "", "  ")
	if err != nil {
		return err
	}
	return srWriteNew(path, append(data, '\n'))
}

func srMDText(s string) string {
	return strings.NewReplacer("\r", " ", "\n", " ", `\`, `\\`, "|", `\|`, "*", `\*`, "_", `\_`, "`", "\\`", "<", `\<`, ">", `\>`, "[", `\[`, "]", `\]`, "#", `\#`).Replace(s)
}

// statusReportMarkdown is the report as Markdown, for a ticket or a wiki.
func statusReportMarkdown(doc srDoc, version string) string {
	var b strings.Builder
	b.WriteString("# " + srMDText(doc.Title) + "\n\n" + srMDText(doc.Subtitle) + "\n\n")
	for _, f := range doc.Facts {
		b.WriteString("- **" + srMDText(f[0]) + ":** " + srMDText(f[1]) + "\n")
	}
	if len(doc.Tiles) > 0 {
		b.WriteString("\n")
		for _, t := range doc.Tiles {
			b.WriteString("- " + srMDText(t.Label) + ": **" + srMDText(t.Value) + "**")
			if t.Detail != "" {
				b.WriteString(" (" + srMDText(t.Detail) + ")")
			}
			b.WriteString("\n")
		}
	}
	for _, s := range doc.Sections {
		level := "## "
		if s.Level == 2 {
			level = "### "
		}
		b.WriteString("\n" + level + srMDText(s.Title) + "\n\n")
		if s.Lead != "" {
			b.WriteString(srMDText(s.Lead) + "\n\n")
		}
		for _, bl := range s.Blocks {
			switch bl.Kind {
			case "para":
				b.WriteString(srMDText(bl.Text) + "\n\n")
			case "note":
				b.WriteString("> " + srMDText(bl.Text) + "\n\n")
			case "kv":
				for _, p := range bl.Pairs {
					b.WriteString("- **" + srMDText(p[0]) + ":** " + srMDText(p[1]) + "\n")
				}
				b.WriteString("\n")
			case "chart":
				if bl.Chart == nil {
					continue
				}
				if bl.Chart.Title != "" {
					b.WriteString("**" + srMDText(bl.Chart.Title) + "**\n\n")
				}
				for _, bar := range bl.Chart.Bars {
					text := bar.Text
					if text == "" {
						text = strconv.FormatFloat(bar.Value, 'f', -1, 64) + " " + bl.Chart.Unit
					}
					b.WriteString("- " + srMDText(bar.Label) + ": " + srMDText(strings.TrimSpace(text)) + "\n")
				}
				b.WriteString("\n")
			case "table":
				t := bl.Table
				if t == nil {
					continue
				}
				if len(t.Rows) == 0 {
					b.WriteString(srMDText(t.Empty) + "\n\n")
					continue
				}
				head := make([]string, len(t.Columns))
				rule := make([]string, len(t.Columns))
				for i, c := range t.Columns {
					head[i], rule[i] = srMDText(c), "---"
				}
				b.WriteString("| " + strings.Join(head, " | ") + " |\n| " + strings.Join(rule, " | ") + " |\n")
				for _, r := range t.Rows {
					cells := make([]string, len(t.Columns))
					for i := range cells {
						if i < len(r.Cells) {
							cells[i] = srMDText(srCellText(r.Cells[i]))
						}
					}
					b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
				}
				b.WriteString("\n")
			}
		}
	}
	b.WriteString("\n---\n" + srMDText(srFooterLine(version)) + "\n")
	return b.String()
}

// srWriteNew writes a file that must not exist yet.
func srWriteNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
