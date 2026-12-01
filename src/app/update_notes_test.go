package main

import "testing"

// The banner never shows Markdown marks from a release note.
func TestUpdateNotesShowAsPlainText(t *testing.T) {
	cases := map[string]string{
		"**Guided Hyper-V setup.** Build a host.":         "Guided Hyper-V setup. Build a host.",
		"Use `Get-VM` and __this__ now":                   "Use Get-VM and this now",
		"See [the tour](https://example.com/tour) first.": "See the tour first.",
		"An *emphasised* word, and file_name stays.":      "An emphasised word, and file_name stays.",
		"Plain text stays as it is.":                      "Plain text stays as it is.",
		"2 * 3 = 6":                                       "2 * 3 = 6",
	}
	for in, want := range cases {
		if got := updatePlainNote(in); got != want {
			t.Errorf("updatePlainNote(%q) = %q, want %q", in, got, want)
		}
	}
	if got := updatePlainNotes([]string{"**a**", " ", "b"}); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("updatePlainNotes = %q", got)
	}
}
