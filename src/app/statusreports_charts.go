package main

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/go-pdf/fpdf"
)

// srToneColor is the colour of a chart bar of that tone; bars with no tone
// use the report's accent colour.
func srToneColor(tone, accent string) string {
	if c, ok := vmDocxBar[srStatusKey(tone)]; ok && tone != "" {
		return c
	}
	if tone == srLive {
		return "2563EB"
	}
	return accent
}

func srAccent(doc srDoc) string {
	if doc.Look.AccentHex != "" {
		return strings.TrimPrefix(doc.Look.AccentHex, "#")
	}
	return "2563EB"
}

// srDocxChart draws a chart as a table: label, bar, value.
func srDocxChart(d *vmDocx, c *srChart, accent string) {
	if c == nil || len(c.Bars) == 0 {
		return
	}
	if c.Title != "" {
		d.para("", dxBold(c.Title))
	}
	max := c.max()
	barWidth := d.width * 55 / 100
	rows := make([][]vmDocxCell, 0, len(c.Bars))
	for _, b := range c.Bars {
		pct := srPercent(b, max)
		var bar string
		switch {
		case pct <= 0:
			bar = vmDocxTable(barWidth, []int{1}, nil, [][]vmDocxCell{{{XML: dxPara("BarCell", ""), Fill: "E6EBF2"}}}, "BarTable")
		case pct >= 100:
			bar = vmDocxTable(barWidth, []int{1}, nil, [][]vmDocxCell{{{XML: dxPara("BarCell", ""), Fill: srToneColor(b.Tone, accent)}}}, "BarTable")
		default:
			bar = vmDocxTable(barWidth, []int{pct, 100 - pct}, nil, [][]vmDocxCell{{{XML: dxPara("BarCell", ""), Fill: srToneColor(b.Tone, accent)}, {XML: dxPara("BarCell", ""), Fill: "E6EBF2"}}}, "BarTable")
		}
		text := b.Text
		if text == "" {
			text = strconv.FormatFloat(b.Value, 'f', -1, 64) + " " + c.Unit
		}
		rows = append(rows, []vmDocxCell{{XML: dxText(b.Label)}, {XML: bar}, {XML: dxText(strings.TrimSpace(text))}})
	}
	d.body.WriteString(vmDocxTable(d.width, []int{25, 55, 20}, nil, rows, "ReportTable"))
	d.body.WriteString(`<w:p><w:pPr><w:spacing w:after="60"/></w:pPr></w:p>`)
}

// srPDFChart draws a chart as labelled bars.
func srPDFChart(p *vmPDF, c *srChart, accent string) {
	if c == nil || len(c.Bars) == 0 {
		return
	}
	p.need(14)
	if c.Title != "" {
		p.font(true, 10)
		p.text("172033")
		p.f.CellFormat(p.width, 6, p.clean(c.Title), "", 1, "L", false, 0, "")
	}
	max := c.max()
	labelW, barW := p.width*0.28, p.width*0.5
	textW := p.width - labelW - barW - 4
	for _, b := range c.Bars {
		p.need(6)
		x, y := p.f.GetX(), p.f.GetY()
		p.font(false, 8.5)
		p.text("172033")
		p.f.CellFormat(labelW, 5, p.clean(b.Label), "", 0, "L", false, 0, "")
		p.fill("E6EBF2")
		p.f.Rect(x+labelW+2, y+1, barW, 3, "F")
		if pct := srPercent(b, max); pct > 0 {
			p.fill(srToneColor(b.Tone, accent))
			p.f.Rect(x+labelW+2, y+1, barW*float64(pct)/100, 3, "F")
		}
		text := b.Text
		if text == "" {
			text = strconv.FormatFloat(b.Value, 'f', -1, 64) + " " + c.Unit
		}
		p.f.SetXY(x+labelW+barW+4, y)
		p.text("52647C")
		p.f.CellFormat(textW, 5, p.clean(strings.TrimSpace(text)), "", 1, "R", false, 0, "")
		p.f.SetX(x)
	}
	p.f.Ln(2)
}

// srPDFLogo puts the logo at the cover's right edge.
func srPDFLogo(p *vmPDF, look srLook) {
	if len(look.Logo) == 0 {
		return
	}
	kind := "PNG"
	if look.LogoType == "jpeg" {
		kind = "JPG"
	}
	options := fpdf.ImageOptions{ImageType: kind}
	info := p.f.RegisterImageOptionsReader("logo", options, bytes.NewReader(look.Logo))
	if info == nil || p.f.Err() {
		p.f.ClearError()
		return
	}
	w, h := info.Width(), info.Height()
	if w <= 0 || h <= 0 {
		return
	}
	height := 30.0
	width := w * height / h
	if width > 60 {
		width, height = 60, h*60/w
	}
	p.f.ImageOptions("logo", 215.9-vmPDFMargin-width, 30-height/2, width, height, false, options, 0, "")
}

// srDocxLogo is the cover paragraph that shows the logo.
func srDocxLogo(look srLook) string {
	if len(look.Logo) == 0 {
		return ""
	}
	w, h := srImageSize(look.Logo, look.LogoType)
	if w <= 0 || h <= 0 {
		w, h = 4, 1
	}
	cx := int64(1828800) // 2 inches
	cy := cx * int64(h) / int64(w)
	if cy > 914400 {
		cy = 914400
		cx = cy * int64(w) / int64(h)
	}
	ext := `cx="` + strconv.FormatInt(cx, 10) + `" cy="` + strconv.FormatInt(cy, 10) + `"`
	return `<w:p><w:pPr><w:jc w:val="right"/></w:pPr><w:r><w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0"><wp:extent ` + ext + `/><wp:docPr id="9001" name="Logo" descr="Logo"/><a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:nvPicPr><pic:cNvPr id="9001" name="Logo"/><pic:cNvPicPr/></pic:nvPicPr><pic:blipFill><a:blip r:embed="rIdLogo"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill><pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext ` + ext + `/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>`
}

// srImageSize reads a PNG's or JPEG's size in pixels without decoding it.
func srImageSize(data []byte, kind string) (int, int) {
	if kind == "png" && len(data) >= 24 {
		w := int(data[16])<<24 | int(data[17])<<16 | int(data[18])<<8 | int(data[19])
		h := int(data[20])<<24 | int(data[21])<<16 | int(data[22])<<8 | int(data[23])
		return w, h
	}
	if kind == "jpeg" {
		for i := 2; i+9 < len(data); {
			if data[i] != 0xFF {
				i++
				continue
			}
			marker := data[i+1]
			if marker >= 0xC0 && marker <= 0xCF && marker != 0xC4 && marker != 0xC8 && marker != 0xCC {
				return int(data[i+7])<<8 | int(data[i+8]), int(data[i+5])<<8 | int(data[i+6])
			}
			i += 2 + (int(data[i+2])<<8 | int(data[i+3]))
		}
	}
	return 0, 0
}
