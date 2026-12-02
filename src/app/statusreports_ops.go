package main

// Operations and audit reports, and the migration reports added with them
// (cutover schedule, customers and sites). Each reads only what this
// application already holds: migration plans, backup coverage from Backups
// and identity, role checks, roll back records and the recorded actions.

import (
	"fmt"
	"sort"
	"strings"
)

// --- Cutover schedule -------------------------------------------------------

func srBuildSchedule(doc *srDoc, s *srScope) {
	t := &srTable{ID: "schedule", Columns: []string{"Wave", "VM", "Plan", "Cutover planned", "Ready?", "What to do first"}, Weights: []int{7, 16, 15, 14, 14, 34}, Empty: "Nothing is waiting to cut over."}
	waves := map[int]int{}
	scheduled, ready, notReady, unscheduled := 0, 0, 0, 0
	for _, pv := range s.planVMs {
		vm := pv.VM
		if !vm.CutOver.IsZero() || vm.RolledBack != nil {
			continue
		}
		if !vm.CutoverAt.IsZero() && !s.inRange(vm.CutoverAt) {
			continue
		}
		if vm.CutoverAt.IsZero() && (!s.since.IsZero() || !s.until.IsZero()) {
			continue
		}
		problems := srVMProblems(vm, pv.Row)
		todo, tone, readyText := "", srGood, "Ready"
		switch {
		case len(problems) > 0:
			todo, tone, readyText = problems[0], srBad, "Not ready"
		case !vm.Seeded && vm.Method != mbMethodOffline:
			todo, tone, readyText = "Let the first copy finish.", srWarn, "First copy running"
		case vm.Gate != nil && len(vm.Gate.Blocks) > 0:
			todo, tone, readyText = srFirstSentence(vm.Gate.Blocks[0]), srBad, "Checks failed"
		case vm.TestedAt.IsZero() && vm.Test == nil:
			todo, tone, readyText = "Run a test VM from Migration plans before the cutover.", srWarn, "Not tested"
		}
		if tone == srGood {
			ready++
		} else {
			notReady++
		}
		when := "Not scheduled"
		if vm.CutoverAt.IsZero() {
			unscheduled++
		} else {
			scheduled++
			when = uiWhen(vm.CutoverAt)
		}
		wave := ""
		if vm.Wave > 0 {
			wave = fmt.Sprint(vm.Wave)
			waves[vm.Wave]++
		}
		g := map[string]string{"plan": pv.Plan.Name, "vm": vm.Name, "state": readyText}
		if wave != "" {
			g["wave"] = "Wave " + wave
		}
		if pv.Row != nil {
			g["customer"] = pv.Row.Customer
		}
		t.Rows = append(t.Rows, srRow{Tone: "tone:" + tone, When: vm.CutoverAt, Group: g, Cells: []srCell{{Text: wave}, {Text: vm.Name, Bold: true, Sub: srRoleNames(vm.Roles)}, {Text: pv.Plan.Name}, {Text: when}, {Text: readyText, Tone: tone}, {Text: todo}}})
	}
	sort.SliceStable(t.Rows, func(i, j int) bool {
		a, b := t.Rows[i].When, t.Rows[j].When
		if a.IsZero() != b.IsZero() {
			return !a.IsZero()
		}
		return a.Before(b)
	})
	doc.Tiles = []srTile{{Value: fmt.Sprint(scheduled), Label: "Scheduled", Table: "schedule"}, {Value: fmt.Sprint(ready), Label: "Ready", Tone: srGood, Table: "schedule", Filter: "tone:" + srGood}, {Value: fmt.Sprint(notReady), Label: "Not ready yet", Tone: srWarn, Table: "schedule", Filter: "tone:" + srWarn}, {Value: fmt.Sprint(unscheduled), Label: "Not scheduled"}}
	sec := srSection{ID: "schedule", Title: "What cuts over when", Level: 1, Wide: true, Lead: "Earliest first; VMs with no time yet come last. Ready means its copy is in sync, it was tested and nothing blocks it.", Blocks: []srBlock{{Kind: "table", Table: t}}}
	if len(waves) > 1 {
		ids := []int{}
		for w := range waves {
			ids = append(ids, w)
		}
		sort.Ints(ids)
		c := &srChart{ID: "schedule-waves", Title: "VMs still to cut over, by wave"}
		for _, w := range ids {
			c.Bars = append(c.Bars, srBar{Label: fmt.Sprintf("Wave %d", w), Value: float64(waves[w]), Text: fmt.Sprintf("%d VMs", waves[w])})
		}
		sec.Blocks = append([]srBlock{{Kind: "chart", Chart: c}}, sec.Blocks...)
	}
	doc.Sections = []srSection{sec}
}

// --- Customers and sites ----------------------------------------------------

func srBuildCustomers(doc *srDoc, s *srScope) {
	sums := asCustomerSummaries(s.rows)
	t := &srTable{ID: "customers", Columns: []string{"Customer or site", "Servers and VMs", "Moved", "Moving now", "Need attention", "Needs attention first", "Environments"}, Weights: []int{20, 10, 9, 10, 11, 22, 18}, Empty: "No server has a customer or site yet. Label them in All jobs and servers with Set customer."}
	envs := map[string][]string{}
	for server, cust := range s.in.EnvCustomers {
		envs[strings.ToLower(cust)] = append(envs[strings.ToLower(cust)], server)
	}
	chart := &srChart{ID: "customers-moved", Title: "Moved, by customer or site"}
	totalMoved := 0
	for _, c := range sums {
		name := c.Name
		if name == "" {
			name = "No customer"
		}
		moved := c.States[asCutOver]
		totalMoved += moved
		moving, attention := 0, 0
		for state, n := range c.States {
			switch srToneOf(state) {
			case srLive:
				moving += n
			case srBad, srWarn:
				attention += n
			}
		}
		e := envs[strings.ToLower(c.Name)]
		sort.Strings(e)
		tone := srToneOf(c.Worst)
		t.Rows = append(t.Rows, srRow{Tone: "tone:" + tone, Group: map[string]string{"customer": c.Name}, Cells: []srCell{{Text: name, Bold: true}, {Text: fmt.Sprint(c.Total)}, {Text: fmt.Sprint(moved)}, {Text: fmt.Sprint(moving)}, {Text: fmt.Sprint(attention)}, {Text: c.WorstText, Tone: tone}, {Text: strings.Join(e, ", ")}}})
		chart.Bars = append(chart.Bars, srBar{Label: name, Value: float64(moved), Max: float64(c.Total), Text: fmt.Sprintf("%d of %d", moved, c.Total), Tone: srGood})
	}
	doc.Tiles = []srTile{{Value: fmt.Sprint(len(sums)), Label: "Customers and sites", Table: "customers"}, {Value: fmt.Sprint(len(s.rows)), Label: "Servers and VMs"}, {Value: fmt.Sprint(totalMoved), Label: "Moved", Tone: srGood}}
	sec := srSection{ID: "customers", Title: "Customers and sites", Level: 1, Wide: true, Lead: "Each customer with how far its move has come and the state that needs attention first.", Blocks: []srBlock{{Kind: "table", Table: t}}}
	if len(chart.Bars) > 1 {
		sec.Blocks = append([]srBlock{{Kind: "chart", Chart: chart}}, sec.Blocks...)
	}
	doc.Sections = []srSection{sec}
}

// --- Backup coverage --------------------------------------------------------

func srBuildBackups(doc *srDoc, s *srScope) {
	if s.in.Backups == nil {
		doc.Sections = []srSection{{ID: "none", Title: "Backups not read", Level: 1, Blocks: []srBlock{{Kind: "note", Text: "Backups and identity is not signed in to a backup service, so there is no coverage to report. Sign in there, then write this report again."}}}}
		return
	}
	doc.Facts = append(doc.Facts, [2]string{"Backups read", srWhen(s.in.BackupsRead)})
	t := &srTable{ID: "backups", Columns: []string{"VM", "Cut over", "Backup now", "Before the move", "Last good backup", "State", "What is missing"}, Weights: []int{13, 11, 22, 18, 11, 9, 16}, Empty: "No migrated VM is in scope."}
	counts := map[string]int{}
	for _, b := range s.in.Backups {
		if s.in.Customer != "" && !s.names[srKey(b.VM.Name)] && !s.names[srKey(b.VM.NewName)] {
			continue
		}
		if !s.inRange(b.VM.CutoverAt) {
			continue
		}
		tone := srCheckTone(b.Check.Status)
		counts[tone]++
		state := map[string]string{srGood: "Covered", srWarn: "Check", srBad: "Not covered"}[tone]
		if state == "" {
			state = "Not checked"
		}
		last := srWhen(b.LastSuccess)
		if last == "" {
			last = "None since the move"
		}
		name := b.VM.NewName
		if name == "" {
			name = b.VM.Name
		}
		sub := ""
		if !strings.EqualFold(name, b.VM.Name) {
			sub = "was " + b.VM.Name
		}
		t.Rows = append(t.Rows, srRow{Tone: "tone:" + tone, When: b.VM.CutoverAt, Group: map[string]string{"vm": name, "state": state}, Cells: []srCell{{Text: name, Bold: true, Sub: sub}, {Text: srWhen(b.VM.CutoverAt)}, {Text: bcCoverText(b.NewCover)}, {Text: bcCoverText(b.SourceCover)}, {Text: last}, {Text: state, Tone: tone}, {Text: strings.Join(b.Problems, " ")}}})
	}
	doc.Tiles = []srTile{{Value: fmt.Sprint(len(t.Rows)), Label: "Migrated VMs", Table: "backups"}, {Value: fmt.Sprint(counts[srGood]), Label: "Covered", Tone: srGood, Table: "backups", Filter: "tone:" + srGood}, {Value: fmt.Sprint(counts[srWarn]), Label: "To check", Tone: srWarn, Table: "backups", Filter: "tone:" + srWarn}, {Value: fmt.Sprint(counts[srBad]), Label: "Not covered", Tone: srBad, Table: "backups", Filter: "tone:" + srBad}}
	doc.Sections = []srSection{{ID: "backups", Title: "Backup coverage", Level: 1, Wide: true, Lead: "Covered means the new VM is in an enabled backup plan with a good backup after its cutover.", Blocks: []srBlock{{Kind: "table", Table: t}}}}
}

// --- SQL Server and domain controller health --------------------------------

func srBuildRoles(doc *srDoc, s *srScope) {
	t := &srTable{ID: "roles", Columns: []string{"VM", "Role", "Old server checked", "Test VM checks", "After the move", "What to look at"}, Weights: []int{14, 13, 17, 16, 16, 24}, Empty: "No VM in scope has a SQL Server or domain controller role."}
	detail := []srSection{}
	counts := map[string]int{}
	for _, pv := range s.planVMs {
		vm := pv.VM
		if len(vm.Roles) == 0 {
			continue
		}
		gate, gateTone := "Not checked yet", ""
		if vm.Gate != nil {
			switch {
			case vm.Gate.Skipped != "":
				gate = srFirstSentence(vm.Gate.Skipped)
			case len(vm.Gate.Blocks) > 0:
				gate, gateTone = "Failed: "+srFirstSentence(vm.Gate.Blocks[0]), srBad
			case len(vm.Gate.Notes) > 0:
				gate, gateTone = "Passed with notes", srWarn
			default:
				gate, gateTone = "Passed", srGood
			}
			if !vm.Gate.CheckedAt.IsZero() {
				gate += " (" + uiWhen(vm.Gate.CheckedAt) + ")"
			}
		}
		test, testTone := "Not run", ""
		if tc := vm.TestCheck; tc != nil {
			test, testTone = srRCStateText(tc.State), srRCTone(tc.State)
		}
		after, afterTone := srRoleText(s.checks[srKey(vm.Name)], s.hasCheck(vm.Name))
		if vm.CutOver.IsZero() {
			after, afterTone = "Not cut over yet", ""
		}
		look := []string{}
		tone := srGood
		for _, tn := range []string{gateTone, testTone, afterTone} {
			if tn == srBad {
				tone = srBad
			} else if tn == srWarn && tone != srBad {
				tone = srWarn
			}
		}
		if c, ok := s.checks[srKey(vm.Name)]; ok {
			sec := srSection{ID: srAnchor("role-", vm.Name), Part: "checks", Title: "Checks on " + vm.Name, Level: 2, Lead: c.Message}
			ct := &srTable{ID: srAnchor("rolechk-", vm.Name), Columns: []string{"Role", "Check", "Result", "Expected", "Found", "Why"}, Weights: []int{12, 20, 9, 18, 18, 23}}
			for _, ch := range c.Checks {
				ctone := map[string]string{"pass": srGood, "warn": srWarn, "fail": srBad}[ch.State]
				if ch.State != "pass" {
					look = append(look, ch.Name)
				}
				ct.Rows = append(ct.Rows, srRow{Tone: "tone:" + ctone, Cells: []srCell{{Text: srRoleNames([]string{ch.Role})}, {Text: ch.Name, Bold: true}, {Text: map[string]string{"pass": "Passed", "warn": "Look at it", "fail": "Failed"}[ch.State], Tone: ctone}, {Text: ch.Expected}, {Text: ch.Found}, {Text: ch.Why}}})
			}
			if len(ct.Rows) > 0 {
				sec.Blocks = []srBlock{{Kind: "table", Table: ct}}
				detail = append(detail, sec)
			}
		}
		if vm.Gate != nil {
			for _, n := range vm.Gate.Notes {
				look = append(look, srFirstSentence(n))
			}
		}
		counts[tone]++
		g := map[string]string{"role": srRoleNames(vm.Roles), "plan": pv.Plan.Name, "vm": vm.Name}
		name := srCell{Text: vm.Name, Bold: true, Sub: pv.Plan.Name}
		if len(detail) > 0 && detail[len(detail)-1].ID == srAnchor("role-", vm.Name) {
			name.Link = detail[len(detail)-1].ID
		}
		t.Rows = append(t.Rows, srRow{Tone: "tone:" + tone, When: vm.CutOver, Group: g, Cells: []srCell{name, {Text: srRoleNames(vm.Roles), Sub: vm.RoleWhy}, {Text: gate, Tone: gateTone}, {Text: test, Tone: testTone}, {Text: after, Tone: afterTone}, {Text: strings.Join(look, "; ")}}})
	}
	doc.Tiles = []srTile{{Value: fmt.Sprint(len(t.Rows)), Label: "SQL Server and DC VMs", Table: "roles"}, {Value: fmt.Sprint(counts[srGood]), Label: "Healthy", Tone: srGood, Table: "roles", Filter: "tone:" + srGood}, {Value: fmt.Sprint(counts[srWarn]), Label: "To look at", Tone: srWarn, Table: "roles", Filter: "tone:" + srWarn}, {Value: fmt.Sprint(counts[srBad]), Label: "Failed", Tone: srBad, Table: "roles", Filter: "tone:" + srBad}}
	doc.Sections = append([]srSection{{ID: "roles", Title: "SQL Server and domain controller VMs", Level: 1, Wide: true, Lead: "The old server is checked before its cutover, SQL Server VMs on their test VM, and every role inside Windows after the move.", Blocks: []srBlock{{Kind: "table", Table: t}}}}, detail...)
}

func srRCStateText(state string) string {
	switch state {
	case rcPassed:
		return "Passed"
	case rcWarning:
		return "Passed, look at it"
	case rcFailed:
		return "Failed"
	case rcRunning, rcWaiting:
		return "Running"
	case rcAccount:
		return "Needs an account"
	case rcUnreached:
		return "Couldn't check"
	case rcSkipped:
		return "Skipped"
	}
	return state
}

func srRCTone(state string) string {
	switch state {
	case rcPassed:
		return srGood
	case rcWarning, rcAccount, rcUnreached:
		return srWarn
	case rcFailed:
		return srBad
	case rcRunning, rcWaiting:
		return srLive
	}
	return ""
}

// --- Roll back history ------------------------------------------------------

func srRBStateText(state string) (string, string) {
	switch state {
	case rbStateReady:
		return "Can be rolled back", ""
	case rbStateRunning:
		return "Rolling back", srLive
	case rbStateDone:
		return "Rolled back", srWarn
	case rbStatePartial:
		return "Partly rolled back", srBad
	case rbStateFailed:
		return "Roll back failed", srBad
	}
	return state, ""
}

func srBuildRollbacks(doc *srDoc, s *srScope) {
	t := &srTable{ID: "rollbacks", Columns: []string{"VM", "Cut over", "How it moved", "Roll back", "When", "What happened"}, Weights: []int{14, 12, 16, 14, 12, 32}, Empty: "No cutover in scope can be rolled back."}
	detail := []srSection{}
	counts := map[string]int{}
	for _, r := range s.rollback {
		at := r.CutoverAt
		if !r.Started.IsZero() {
			at = r.Started
		}
		if !s.inRange(at) && !s.inRange(r.CutoverAt) {
			continue
		}
		state, tone := srRBStateText(r.State)
		counts[r.State]++
		when := ""
		if !r.Started.IsZero() {
			when = uiWhen(r.Started)
		}
		method := map[string]string{rbMethodMove: "To this Hyper-V host", rbMethodHVRemote: "To another Hyper-V host", rbMethodPlatform: "To another platform", rbMethodCopies: "From replication copies"}[r.Method]
		if r.Plan != "" {
			method += " (" + r.Plan + ")"
		}
		name := srCell{Text: r.Name, Bold: true}
		if len(r.Steps) > 0 {
			sec := srSection{ID: srAnchor("rb-", r.ID+"-"+r.Name), Part: "steps", Title: "Roll back steps of " + r.Name, Level: 2}
			st := &srTable{ID: srAnchor("rbs-", r.ID), Columns: []string{"Step", "Result", "When", "What happened"}, Weights: []int{25, 15, 15, 45}}
			for _, step := range r.Steps {
				stone := map[string]string{"done": srGood, "failed": srBad, "skipped": "", "running": srLive}[step.State]
				st.Rows = append(st.Rows, srRow{Tone: "tone:" + stone, Cells: []srCell{{Text: step.Title, Bold: true}, {Text: step.State, Tone: stone}, {Text: srWhen(step.At)}, {Text: step.Message}}})
			}
			sec.Blocks = []srBlock{{Kind: "table", Table: st}}
			for _, m := range r.Manual {
				sec.Blocks = append(sec.Blocks, srBlock{Kind: "note", Text: "By hand: " + m})
			}
			detail = append(detail, sec)
			name.Link = sec.ID
		}
		t.Rows = append(t.Rows, srRow{Tone: "tone:" + tone, When: at, Group: map[string]string{"vm": r.Name, "plan": r.Plan, "state": state, "method": method}, Cells: []srCell{name, {Text: srWhen(r.CutoverAt)}, {Text: method}, {Text: state, Tone: tone}, {Text: when}, {Text: srFirstSentence(r.Message)}}})
	}
	doc.Tiles = []srTile{{Value: fmt.Sprint(counts[rbStateReady]), Label: "Can be rolled back", Table: "rollbacks", Filter: "tone:"}, {Value: fmt.Sprint(counts[rbStateDone]), Label: "Rolled back", Tone: srWarn, Table: "rollbacks", Filter: "tone:" + srWarn}, {Value: fmt.Sprint(counts[rbStateFailed] + counts[rbStatePartial]), Label: "Failed or partial", Tone: srBad, Table: "rollbacks", Filter: "tone:" + srBad}}
	doc.Sections = append([]srSection{{ID: "rollbacks", Title: "Roll back history", Level: 1, Wide: true, Lead: "Newest first. A roll back turns the new VM off and starts the old one again; it never deletes the new VM.", Blocks: []srBlock{{Kind: "table", Table: t}}}}, detail...)
}

// --- Change log -------------------------------------------------------------

// srChangeLogLimit caps the change log's rows.
const srChangeLogLimit = 5000

func srBuildChangeLog(doc *srDoc, s *srScope) {
	t := &srTable{ID: "changelog", Columns: []string{"When", "VM", "What", "Result", "By", "Plan or job", "Details"}, Weights: []int{13, 13, 16, 9, 13, 12, 24}, Empty: "Nothing was recorded in this time."}
	counts := map[string]int{}
	people := map[string]bool{}
	list := s.in.Actions
	for i := len(list) - 1; i >= 0 && len(t.Rows) < srChangeLogLimit; i-- {
		a := list[i]
		if s.in.Customer != "" && !s.names[srKey(a.VM)] {
			continue
		}
		if !s.inRange(a.At) {
			continue
		}
		result, tone := a.Result, ""
		switch a.Result {
		case "done":
			result, tone = "Done", srGood
		case "failed":
			result, tone = "Failed", srBad
		case "started":
			result, tone = "Started", srLive
		}
		counts[a.Result]++
		people[a.By] = true
		t.Rows = append(t.Rows, srRow{Tone: "tone:" + tone, When: a.At, Group: map[string]string{"vm": a.VM, "by": a.By, "result": result, "plan": a.Where}, Cells: []srCell{{Text: uiWhen(a.At)}, {Text: a.VM, Bold: true}, {Text: a.Action}, {Text: result, Tone: tone}, {Text: a.By}, {Text: a.Where}, {Text: a.Text}}})
	}
	doc.Tiles = []srTile{{Value: fmt.Sprint(len(t.Rows)), Label: "Actions", Table: "changelog"}, {Value: fmt.Sprint(counts["done"]), Label: "Done", Tone: srGood, Table: "changelog", Filter: "tone:" + srGood}, {Value: fmt.Sprint(counts["failed"]), Label: "Failed", Tone: srBad, Table: "changelog", Filter: "tone:" + srBad}, {Value: fmt.Sprint(len(people)), Label: "People and steps"}}
	lead := "Newest first: every action taken on a VM from this application, by whom, and how it ended."
	if len(t.Rows) == srChangeLogLimit {
		lead += fmt.Sprintf(" Only the newest %d are listed; choose dates in the options to see older ones.", srChangeLogLimit)
	}
	doc.Sections = []srSection{{ID: "changelog", Title: "Change log", Level: 1, Wide: true, Lead: lead, Blocks: []srBlock{{Kind: "table", Table: t}}}}
}
