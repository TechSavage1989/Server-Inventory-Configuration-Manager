package main

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TestEveryFeatureHasItsOwnIcon keeps the owner's rule (2026-12-02: "no two
// app icons for different features should be the same"): every drawing is
// different, each action icon stands for one meaning, no tool shares its icon
// with another tool or with an action, and every icon named exists.
func TestEveryFeatureHasItsOwnIcon(t *testing.T) {
	b, err := os.ReadFile("index.html")
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	block := func(start string) string {
		i := strings.Index(page, start)
		if i < 0 {
			t.Fatalf("%q not found", start)
		}
		j := strings.Index(page[i:], "\n  };")
		if j < 0 {
			t.Fatalf("end of %q not found", start)
		}
		return page[i : i+j]
	}
	entry := regexp.MustCompile(`(?m)^\s*(\w+):(\[[^\n]*\]),?$`)
	drawings := map[string]string{}
	ui := map[string]bool{}
	for _, src := range []struct{ prefix, start string }{{"ui:", "  var uiIconPaths={"}, {"tree:", "  var vmIconPaths={"}} {
		for _, m := range entry.FindAllStringSubmatch(block(src.start), -1) {
			name, d := src.prefix+m[1], strings.ReplaceAll(m[2], " ", "")
			if other, ok := drawings[d]; ok {
				t.Errorf("icons %s and %s are the same drawing", other, name)
			}
			drawings[d] = name
			if src.prefix == "ui:" {
				ui[m[1]] = true
			}
		}
	}
	if len(ui) < 40 {
		t.Fatalf("read only %d icons", len(ui))
	}
	line := func(prefix string) string {
		i := strings.Index(page, prefix)
		if i < 0 {
			t.Fatalf("%q not found", prefix)
		}
		return page[i : i+strings.Index(page[i:], ";\n")]
	}
	quoted := regexp.MustCompile(`'(\w+)'\]`)
	ruleOf := map[string]int{}
	for i, m := range quoted.FindAllStringSubmatch(line("var uiIconRules=["), -1) {
		if j, ok := ruleOf[m[1]]; ok {
			t.Errorf("icon %q stands for rule %d and rule %d: give each meaning its own icon", m[1], j+1, i+1)
		}
		ruleOf[m[1]] = i
	}
	pair := regexp.MustCompile(`(\w+):'(\w+)'`)
	toolOf := map[string]string{}
	for _, m := range pair.FindAllStringSubmatch(line("var tbIcons={"), -1) {
		if other, ok := toolOf[m[2]]; ok {
			t.Errorf("tools %s and %s both use icon %q", other, m[1], m[2])
		}
		toolOf[m[2]] = m[1]
		if _, ok := ruleOf[m[2]]; ok {
			t.Errorf("tool %s uses icon %q, which also stands for an action", m[1], m[2])
		}
	}
	if len(toolOf) < 21 {
		t.Errorf("only %d tools have an icon", len(toolOf))
	}
	for _, m := range regexp.MustCompile(`\['\w+','(\w+)'\]`).FindAllStringSubmatch(line("var tbContextFor={"), -1) {
		if tool, ok := toolOf[m[1]]; ok {
			t.Errorf("a screen action uses icon %q of the tool %s", m[1], tool)
		}
	}
	// Menu items: one icon per item in a menu, a tool's icon only for the item that opens it.
	menu := map[string]string{}
	for _, m := range pair.FindAllStringSubmatch(line("var mbIcons={"), -1) {
		menu[m[1]] = m[2]
	}
	for _, list := range []string{"mbFileList", "mbViewList", "mbToolsList", "helpMenuList"} {
		i := strings.Index(page, `id="`+list+`"`)
		seg := page[i : i+strings.Index(page[i:], "</div></div>")]
		seen := map[string]string{}
		for _, m := range regexp.MustCompile(`id="(\w+)">`).FindAllStringSubmatch(seg, -1) {
			ic, ok := menu[m[1]]
			if !ok {
				continue
			}
			if other, dup := seen[ic]; dup {
				t.Errorf("menu items %s and %s in %s share icon %q", other, m[1], list, ic)
			}
			seen[ic] = m[1]
		}
	}
	used := map[string]bool{"go": true, "sun": true, "moon": true}
	for ic := range ruleOf {
		used[ic] = true
	}
	for ic := range toolOf {
		used[ic] = true
	}
	for _, ic := range menu {
		used[ic] = true
	}
	for _, m := range regexp.MustCompile(`\['\w+','(\w+)'\]`).FindAllStringSubmatch(line("var tbContextFor={"), -1) {
		used[m[1]] = true
	}
	for _, m := range regexp.MustCompile(`data-icon="(\w+)"`).FindAllStringSubmatch(page, -1) {
		used[m[1]] = true
	}
	var missing, unused []string
	for ic := range used {
		if !ui[ic] {
			missing = append(missing, ic)
		}
	}
	for ic := range ui {
		if !used[ic] && !strings.Contains(page, "'"+ic+"'") {
			unused = append(unused, ic)
		}
	}
	sort.Strings(missing)
	sort.Strings(unused)
	if len(missing) > 0 {
		t.Errorf("icons named but not drawn: %v", missing)
	}
	if len(unused) > 0 {
		t.Errorf("icons drawn but never used: %v", unused)
	}
}
