package main

import (
	"regexp"
	"strings"
)

// The update banner shows a release's first three note bullets as plain
// text. A note written with Markdown (3.4.7 used **bold**) would show its
// marks, so they are taken out here as well as when the feed is built
// (scripts/Build-ReleaseManifest.ps1, checked by scripts/check_release_notes.py).
var (
	updateNoteLink     = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	updateNoteStrong   = regexp.MustCompile(`(\*\*|__)(.+?)(\*\*|__)`)
	updateNoteEmphasis = regexp.MustCompile(`(^|[\s(])[*_]([^\s*_][^*_]*?)[*_]($|[\s.,;:!?)])`)
)

// updatePlainNote turns one Markdown bullet into the plain text the banner shows.
func updatePlainNote(note string) string {
	text := updateNoteLink.ReplaceAllString(note, "$1")
	text = updateNoteStrong.ReplaceAllString(text, "$2")
	text = updateNoteEmphasis.ReplaceAllString(text, "$1$2$3")
	text = strings.ReplaceAll(text, "`", "")
	return strings.Join(strings.Fields(text), " ")
}

// updatePlainNotes is updatePlainNote for each note, leaving out empty ones.
func updatePlainNotes(notes []string) []string {
	out := make([]string, 0, len(notes))
	for _, note := range notes {
		if text := updatePlainNote(note); text != "" {
			out = append(out, text)
		}
	}
	return out
}
