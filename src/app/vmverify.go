package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Verify on demand (2026-11-30, from the comparison with Double-Take's
// report-only verification): read a finished copy back and compare every
// 4 MB chunk with the SHA-256 the copy record holds for it, then write a
// pass or fail report a customer can be given. It only reads: the copy,
// its record and the source are never changed, and the record's Verified
// flag is left as the copy engine set it. Unlike vmVerifyCopy (which stops
// at the first difference during a copy), it reads everything and counts
// every chunk that differs, so the report says how much does.

// vmVerifyMaxListed is how many differing chunks a report lists by offset.
const vmVerifyMaxListed = 20

type vmVerifyDiskResult struct {
	Label      string    `json:"label"`
	Path       string    `json:"path"`
	Size       int64     `json:"size"`
	Chunks     int       `json:"chunks"`
	Checked    int       `json:"checked"`
	Differ     int       `json:"differ"`
	NotCopied  int       `json:"notCopied"`
	Offsets    []int64   `json:"offsets,omitempty"`
	Passes     int       `json:"passes"`
	Round      string    `json:"round,omitempty"`
	Complete   bool      `json:"complete"`
	CopiedAt   time.Time `json:"copiedAt,omitempty"`
	Source     string    `json:"source,omitempty"`
	Passed     bool      `json:"passed"`
	Error      string    `json:"error,omitempty"`
	ReadBytes  int64     `json:"readBytes"`
	ReadSecond float64   `json:"readSeconds"`
}

type vmVerifyReport struct {
	Title   string               `json:"title"`
	Subject string               `json:"subject"`
	Plan    string               `json:"plan,omitempty"`
	Where   string               `json:"where,omitempty"`
	Started time.Time            `json:"started"`
	Ended   time.Time            `json:"ended"`
	Passed  bool                 `json:"passed"`
	Stopped bool                 `json:"stopped,omitempty"`
	Disks   []vmVerifyDiskResult `json:"disks"`
	Version string               `json:"version"`
}

// vmVerifyTarget is one copy to read back: the path this computer reads it
// through and the label the report shows (the host's own path).
type vmVerifyTarget struct {
	Path  string
	Label string
}

// vmVerifyCopies reads each copy back against its record. progress gets
// the bytes read so far and the total; it may be nil.
func vmVerifyCopies(ctx context.Context, report *vmVerifyReport, targets []vmVerifyTarget, progress func(done, total int64)) {
	if report.Started.IsZero() {
		report.Started = time.Now().UTC()
	}
	states := make([]*vmCopyState, len(targets))
	total := int64(0)
	for i, t := range targets {
		if state, err := loadVMCopyState(t.Path); err == nil {
			states[i] = state
			total += state.Size
		}
	}
	done := int64(0)
	report.Passed = len(targets) > 0
	for i, t := range targets {
		result := vmVerifyDiskResult{Label: t.Label, Path: t.Path}
		if result.Label == "" {
			result.Label = t.Path
		}
		state := states[i]
		if state == nil {
			result.Error = "the copy record (" + filepath.Base(vmCopyStatePath(t.Path)) + ") could not be read, so there is nothing to compare with"
		} else {
			began := time.Now()
			err := vmVerifyOne(ctx, t.Path, state, &result, func(n int64) {
				if progress != nil {
					progress(done+n, total)
				}
			})
			result.ReadSecond = time.Since(began).Seconds()
			done += state.Size
			if err != nil {
				result.Error = err.Error()
			}
		}
		result.Passed = result.Error == "" && result.Differ == 0 && result.NotCopied == 0 && result.Checked == result.Chunks && result.Chunks > 0
		if !result.Passed {
			report.Passed = false
		}
		report.Disks = append(report.Disks, result)
		if ctx.Err() != nil {
			report.Stopped, report.Passed = true, false
			break
		}
	}
	report.Ended = time.Now().UTC()
}

func vmVerifyOne(ctx context.Context, path string, state *vmCopyState, result *vmVerifyDiskResult, progress func(int64)) error {
	result.Size, result.Chunks, result.Passes, result.Round = state.Size, len(state.Hashes), state.Passes, state.Round
	result.Complete, result.CopiedAt, result.Source = state.Complete, state.Updated, state.Source
	if !state.Complete {
		return errors.New("the copy record says the last round did not finish, so the copy is not whole; run a sync and verify again")
	}
	if state.ChunkSize <= 0 || state.Size <= 0 {
		return errors.New("the copy record is damaged")
	}
	disk, err := openDiskImage(path)
	if err != nil {
		return fmt.Errorf("the copy could not be opened: %w", err)
	}
	defer disk.Close()
	if disk.Size() < state.Size {
		return fmt.Errorf("the copy is %s but its record says %s", vmFormatBytes(disk.Size()), vmFormatBytes(state.Size))
	}
	buffer := make([]byte, state.ChunkSize)
	for index, want := range state.Hashes {
		if err := ctx.Err(); err != nil {
			return errors.New("stopped before every chunk was read")
		}
		offset := int64(index) * state.ChunkSize
		length := state.ChunkSize
		if length > state.Size-offset {
			length = state.Size - offset
		}
		chunk := buffer[:length]
		if _, err := disk.ReadAt(chunk, offset); err != nil && err != io.EOF {
			return fmt.Errorf("reading at %s: %w", vmFormatBytes(offset), err)
		}
		result.ReadBytes += length
		result.Checked++
		if index%16 == 0 {
			progress(result.ReadBytes)
		}
		if want == "" {
			result.NotCopied++
			continue
		}
		got := vmCopyZeroHash
		if !vmIsZero(chunk) {
			sum := sha256.Sum256(chunk)
			got = hex.EncodeToString(sum[:])
		}
		if got != want {
			result.Differ++
			if len(result.Offsets) < vmVerifyMaxListed {
				result.Offsets = append(result.Offsets, offset)
			}
		}
	}
	progress(result.ReadBytes)
	return nil
}

// vmVerifySummary is one line for the plan row and the log.
func vmVerifySummary(report vmVerifyReport) string {
	read := int64(0)
	for _, d := range report.Disks {
		read += d.ReadBytes
	}
	switch {
	case report.Stopped:
		return "Stopped before every disk was read; nothing was changed."
	case report.Passed:
		return fmt.Sprintf("Passed: every chunk of %s on %s matches its record.", vmFormatBytes(read), vmPluralWord(len(report.Disks), "disk"))
	}
	differ, missing, failed := 0, 0, 0
	for _, d := range report.Disks {
		differ += d.Differ
		missing += d.NotCopied
		if d.Error != "" {
			failed++
		}
	}
	parts := []string{}
	if differ > 0 {
		parts = append(parts, fmt.Sprintf("%d chunks differ from the record", differ))
	}
	if missing > 0 {
		parts = append(parts, fmt.Sprintf("%d chunks were never copied", missing))
	}
	if failed > 0 {
		parts = append(parts, vmPluralWord(failed, "disk")+" could not be checked")
	}
	if len(parts) == 0 {
		parts = append(parts, "the copy is incomplete")
	}
	return "Failed: " + strings.Join(parts, ", ") + ". Run a sync, which rewrites the chunks that differ, then verify again."
}

// vmVerifyFileName keeps a report name to letters, digits, dot, dash and
// underscore.
func vmVerifyFileName(value string) string {
	var out strings.Builder
	for _, r := range strings.TrimSpace(value) {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			out.WriteRune(r)
		default:
			out.WriteRune('_')
		}
	}
	if out.Len() == 0 {
		return "copy"
	}
	return out.String()
}

var vmVerifyTemplate = template.Must(template.New("verify").Funcs(template.FuncMap{
	"bytes": vmFormatBytes,
	"when": func(t time.Time) string {
		if t.IsZero() {
			return "not recorded"
		}
		return uiWhenSec(t) + " " + uiZone(t)
	},
	"seconds": func(s float64) string { return (time.Duration(s * float64(time.Second))).Round(time.Second).String() },
	"summary": vmVerifySummary,
}).Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'">
<title>{{.Title}}</title>
<style>
body{font:14px/1.45 "Segoe UI",Arial,sans-serif;color:#1b2942;margin:24px;max-width:1100px}
h1{font-size:22px;margin:0 0 4px}.sub{color:#52647c;margin:0 0 16px}
.verdict{display:inline-block;padding:6px 14px;border-radius:8px;font-weight:700;font-size:16px;margin:8px 0 12px}
.pass{background:#e4f4ea;color:#1f6a3a;border:1px solid #9fd3b1}.fail{background:#fbe9e7;color:#9b2c22;border:1px solid #e6a59d}
table{border-collapse:collapse;width:100%;margin:10px 0 18px}th,td{border:1px solid #d7dfea;padding:6px 8px;text-align:left;vertical-align:top}
th{background:#f3f6fa;font-weight:600}td.num{text-align:right;white-space:nowrap}code{font-family:Consolas,monospace;font-size:12px;overflow-wrap:anywhere}
.note{color:#52647c;font-size:12.5px}
</style></head><body>
<h1>{{.Title}}</h1>
<p class="sub">{{.Subject}}{{if .Plan}} · migration plan {{.Plan}}{{end}}{{if .Where}} · {{.Where}}{{end}}</p>
<div class="verdict {{if .Passed}}pass{{else}}fail{{end}}">{{if .Passed}}PASSED{{else}}FAILED{{end}}</div>
<p>{{summary .}}</p>
<table><tr><th>Started</th><td>{{when .Started}}</td><th>Ended</th><td>{{when .Ended}}</td></tr></table>
<table>
<tr><th>Disk copy</th><th>Result</th><th>Size</th><th>Chunks checked</th><th>Differ</th><th>Never copied</th><th>Last copied</th><th>Read time</th></tr>
{{range .Disks}}<tr><td><code>{{.Label}}</code>{{if .Source}}<div class="note">From <code>{{.Source}}</code></div>{{end}}</td>
<td>{{if .Passed}}Passed{{else}}Failed{{if .Error}}: {{.Error}}{{end}}{{end}}</td>
<td class="num">{{bytes .Size}}</td><td class="num">{{.Checked}} of {{.Chunks}}</td><td class="num">{{.Differ}}</td><td class="num">{{.NotCopied}}</td>
<td>{{when .CopiedAt}}{{if .Passes}}<div class="note">{{.Passes}} copy passes</div>{{end}}</td><td class="num">{{seconds .ReadSecond}}</td></tr>
{{if .Offsets}}<tr><td colspan="8" class="note">First differing chunks at: {{range $i, $o := .Offsets}}{{if $i}}, {{end}}{{bytes $o}}{{end}}</td></tr>{{end}}
{{end}}</table>
<p class="note">How this was checked: every chunk of each copy was read back and its SHA-256 compared with the hash recorded when that chunk was written by the copy. A pass shows the copy holds exactly what was copied from the source at its last round. Nothing on the copy, its record or the source was changed. Server Inventory and Migration Manager {{.Version}}.</p>
</body></html>
`))

// vmWriteVerifyReport writes the report as HTML, JSON, Word and PDF in folder and
// returns the HTML path. Existing files are never replaced.
func vmWriteVerifyReport(folder string, report vmVerifyReport) (string, error) {
	if err := os.MkdirAll(folder, 0700); err != nil {
		return "", err
	}
	stamp := report.Started.Local().Format("20060102-150405")
	base := filepath.Join(folder, vmVerifyFileName(report.Subject)+"-verify-"+stamp)
	var page bytes.Buffer
	if err := vmVerifyTemplate.Execute(&page, report); err != nil {
		return "", err
	}
	raw, _ := json.MarshalIndent(report, "", "  ")
	for _, item := range []struct {
		path string
		data []byte
	}{{base + ".html", page.Bytes()}, {base + ".json", raw}} {
		file, err := os.OpenFile(item.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return "", err
		}
		_, err = file.Write(item.data)
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return "", err
		}
	}
	if err := writeReportDocs(base, vmVerifyReportDoc(report), report.Version); err != nil {
		return "", err
	}
	return base + ".html", nil
}
