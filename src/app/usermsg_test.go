package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestUserMessageBody(t *testing.T) {
	err := fmt.Errorf("fix-up: %w", &userMsg{Say: "the host isn't connected", Do: "connect to HV-HOST02", Fix: &userFix{Label: "Connect to HV-HOST02", Action: "hvconnect", Host: "HV-HOST02"}, Details: " WinRM said no "})
	body := userBody(err)
	if body["error"] != "The host isn't connected. Connect to HV-HOST02." || body["say"] != "The host isn't connected." || body["do"] != "Connect to HV-HOST02." || body["details"] != "WinRM said no" {
		t.Fatalf("body: %#v", body)
	}
	if fix, _ := body["fix"].(*userFix); fix == nil || fix.Host != "HV-HOST02" {
		t.Fatalf("fix: %#v", body["fix"])
	}
	plain := userBody(errors.New("could not open the file"))
	if plain["error"] != "Could not open the file." || plain["say"] != nil {
		t.Fatalf("plain: %#v", plain)
	}
	if userSentence("  ") != "" || userSentence("done (twice)") != "Done (twice)" {
		t.Fatal("userSentence")
	}
}

// TestUserMessagesHaveNoJargon keeps warnings and errors in plain words
// (AGENTS rule 136): no string the person can read as an error or warning
// uses userJargon. It reads error lines in Go and the page's text.
func TestUserMessagesHaveNoJargon(t *testing.T) {
	lines := regexp.MustCompile(`fail\(|Fail\(|errors\.New\(|fmt\.Errorf\(|Say:|Do:|"error"|Message:|Warnings|Block:|return "`)
	literal := regexp.MustCompile(`"((?:[^"\\]|\\.)*)"`)
	// The marker written into a SQL backup's description, not a message.
	allowed := map[string]bool{"sqlmig_tsql.go:simm ": true}
	var found []string
	check := func(file, where, text string) {
		lower := strings.ToLower(text)
		for _, j := range userJargon {
			if strings.Contains(lower, strings.ToLower(j.Word)) && !allowed[file+":"+strings.ToLower(j.Word)] {
				found = append(found, fmt.Sprintf("%s: %q uses %q; say %q instead", where, text, j.Word, j.Instead))
			}
		}
	}
	files, _ := filepath.Glob("*.go")
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") || strings.HasPrefix(file, "usermsg") {
			continue
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for n, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "//") || !lines.MatchString(line) {
				continue
			}
			for _, m := range literal.FindAllStringSubmatch(line, -1) {
				check(file, fmt.Sprintf("%s:%d", file, n+1), m[1])
			}
		}
	}
	page, err := os.ReadFile("index.html")
	if err != nil {
		t.Fatal(err)
	}
	single := regexp.MustCompile(`'((?:[^'\\]|\\.)*)'`)
	for n, line := range strings.Split(string(page), "\n") {
		for _, m := range single.FindAllStringSubmatch(line, -1) {
			check("index.html", fmt.Sprintf("index.html:%d", n+1), m[1])
		}
	}
	if len(found) > 0 {
		t.Fatalf("%d messages use words the person does not see on screen:\n%s", len(found), strings.Join(found, "\n"))
	}
}
