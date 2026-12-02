package main

import (
	"encoding/json"
	"os"
	"regexp"
	"testing"
)

// TestReportPickerListsEveryReportKind checks that every report kind the
// application sends to Write reports has a group the page draws. 3.5.4
// sent group names ("Migration") while the page matched group IDs
// ("migration"), so the first step showed no reports at all.
func TestReportPickerListsEveryReportKind(t *testing.T) {
	if len(srKinds) == 0 {
		t.Fatal("no report kinds")
	}
	page, err := os.ReadFile("index.html")
	if err != nil {
		t.Fatal(err)
	}
	line := regexp.MustCompile(`var SR_GROUPS=\[(.*?)\];`).FindSubmatch(page)
	if line == nil {
		t.Fatal("SR_GROUPS not found in index.html")
	}
	groups := map[string]bool{}
	for _, m := range regexp.MustCompile(`\['([^']*)','[^']*'\]`).FindAllSubmatch(line[1], -1) {
		groups[string(m[1])] = true
	}
	if len(groups) == 0 {
		t.Fatal("SR_GROUPS lists no groups")
	}
	// Read the kinds as the page receives them: through JSON.
	raw, err := json.Marshal(map[string]any{"kinds": srKinds})
	if err != nil {
		t.Fatal(err)
	}
	var sent struct {
		Kinds []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
			Group string `json:"group"`
		} `json:"kinds"`
	}
	if err := json.Unmarshal(raw, &sent); err != nil {
		t.Fatal(err)
	}
	shown := 0
	for _, k := range sent.Kinds {
		if k.ID == "" || k.Title == "" {
			t.Errorf("report kind without an id or title: %+v", k)
		}
		if !groups[k.Group] {
			t.Errorf("report %q has group %q, which the page does not draw (it draws %v)", k.ID, k.Group, groups)
			continue
		}
		shown++
	}
	if shown == 0 {
		t.Fatal("the Write reports picker would show no reports")
	}
	// The demo's copy of the list must use the same groups.
	demo, err := os.ReadFile("../../docs/demo/src/04-migrate.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`"group": "([^"]*)"`).FindAllSubmatch(demo, -1) {
		if !groups[string(m[1])] {
			t.Errorf("the demo lists a report in group %q, which the page does not draw", m[1])
		}
	}
}
