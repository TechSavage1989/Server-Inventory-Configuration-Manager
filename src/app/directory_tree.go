package main

// The Directory and Exchange report as an object tree (AGENTS rule 177): a
// domain's domain controllers, sites, organizational units and Group Policy
// objects, an Exchange organization's servers, databases, availability
// groups and connectors, and a Microsoft 365 tenant's domains and licenses,
// each with its own page, linked to every object it names. A second view
// shows Group Policy as Group Policy Management does: where each policy is
// linked. Read only: it describes a saved read.

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

func dxTone2Chip(tone string) string {
	switch tone {
	case srBad:
		return "blocked"
	case srWarn:
		return "review"
	case srGood:
		return "ready"
	}
	return ""
}

func dxIssueOf(f dxFinding) trIssue {
	sev := map[string]string{"bad": "blocker", "warn": "warning"}[f.Severity]
	if sev == "" {
		sev = "info"
	}
	title := f.Say
	if f.Area != "" {
		title = f.Area + ": " + f.Say
	}
	return trIssue{Severity: sev, Label: dxSevText(f.Severity), Title: title, Fix: f.Do, Detail: f.Evidence}
}

func dxIssuesBlock(r dxResult, area string) trBlock {
	b := trBlock{Kind: "issues", Text: "Nothing needs attention."}
	for _, f := range r.Findings {
		if area == "" || strings.EqualFold(f.Area, area) {
			b.Issues = append(b.Issues, dxIssueOf(f))
		}
	}
	return b
}

func dxCount(r dxResult) (bad, warn int) {
	for _, f := range r.Findings {
		switch f.Severity {
		case "bad":
			bad++
		case "warn":
			warn++
		}
	}
	return
}

func dxDot(bad, warn int) string {
	switch {
	case bad > 0:
		return "blocked"
	case warn > 0:
		return "review"
	}
	return "ready"
}

func trT(text string) trCell             { return trCell{Text: text} }
func trL(text, href string) trCell       { return trCell{Text: text, Href: href} }
func trN(n int) trCell                   { return trCell{Text: strconv.Itoa(n), Num: true} }
func trChip(text, tone string) trCell    { return trCell{Text: text, Chip: tone} }
func trKV(label string, v trCell) trPair { return trPair{Label: label, Value: v} }
func trKVs(label, v string) trPair       { return trPair{Label: label, Value: trCell{Text: v}} }

func trWhen(s string) trCell {
	t, ok := dxParseTime(s)
	if !ok {
		return trCell{Text: s}
	}
	return trCell{Text: uiWhen(t), V: t.UTC().Format(time.RFC3339)}
}

func trBytesCell(n int64) trCell {
	return trCell{Text: dxBytes(n), V: strconv.FormatInt(n, 10), Num: true}
}

// dxTreeBuilder collects the pages, tree nodes and navigation of one report.
type dxTreeBuilder struct {
	pages []trPage
	dir   []trNode // Directory view
	gp    []trNode // Group Policy view
	mail  []trNode // Exchange view
	nav   []trLink
}

func (b *dxTreeBuilder) add(p trPage) { b.pages = append(b.pages, p) }

// dxOUParent returns the parent DN of a DN.
func dxOUParent(dn string) string {
	for i := 0; i < len(dn); i++ {
		if dn[i] == '\\' {
			i++
			continue
		}
		if dn[i] == ',' {
			return dn[i+1:]
		}
	}
	return ""
}

func (b *dxTreeBuilder) addAD(r dxResult, p string, root trLink) {
	ad := r.AD
	bad, warn := dxCount(r)
	domID := p + "-domain"
	dcsID, sitesID, ousID, gposID, adminsID, findID := p+"-dcs", p+"-sites", p+"-ous", p+"-gpos", p+"-admins", p+"-findings"
	dcID := map[string]string{}
	for _, dc := range ad.DCs {
		dcID[strings.ToLower(dc.Name)] = trID(p+"-dc", dc.Name)
	}
	dcLink := func(name string) trCell {
		short := strings.ToLower(strings.SplitN(name, ".", 2)[0])
		if id := dcID[short]; id != "" {
			return trL(name, id)
		}
		if id := dcID[strings.ToLower(name)]; id != "" {
			return trL(name, id)
		}
		return trT(name)
	}
	dcLinks := func(names []string) []trLink {
		out := []trLink{}
		for _, n := range names {
			c := dcLink(n)
			out = append(out, trLink{Text: n, Href: c.Href})
		}
		return out
	}
	siteID := map[string]string{}
	for _, s := range ad.Sites {
		siteID[strings.ToLower(s.Name)] = trID(p+"-site", s.Name)
	}
	ouID := map[string]string{}
	for _, o := range ad.OUs {
		ouID[strings.ToLower(o.DN)] = trID(p+"-ou", o.DN)
	}
	gpoID := map[string]string{}
	for _, g := range ad.GPOs {
		gpoID[g.ID] = trID(p+"-gpo", g.ID, g.Name)
	}
	// Where each policy is linked, the other way round.
	linkedHere := map[string][]trLink{}
	targetOf := func(link string) (key, text, href string) {
		l := strings.ToLower(link)
		switch {
		case strings.HasPrefix(l, "site "):
			name := link[5:]
			return "site:" + strings.ToLower(name), "Site " + name, siteID[strings.ToLower(name)]
		case strings.EqualFold(link, ad.DomainDN):
			return "domain", ad.Domain + " (domain)", domID
		}
		name := link
		if id := ouID[l]; id != "" {
			for _, o := range ad.OUs {
				if strings.EqualFold(o.DN, link) {
					name = o.Name
				}
			}
			return "ou:" + l, name, id
		}
		return "other:" + l, link, ""
	}
	for _, g := range ad.GPOs {
		for _, l := range g.Links {
			key, _, _ := targetOf(l)
			linkedHere[key] = append(linkedHere[key], trLink{Text: g.Name, Href: gpoID[g.ID]})
		}
	}
	crumbs := []trLink{root, {Text: ad.Domain, Href: domID}}
	fsmoHeld := func(name string) []string {
		var roles []string
		for _, role := range []string{"pdc", "rid", "infrastructure", "domainNaming", "schema"} {
			if v := ad.FSMO[role]; v != "" && strings.EqualFold(strings.SplitN(v, ".", 2)[0], strings.SplitN(name, ".", 2)[0]) {
				roles = append(roles, dxFSMOName(role))
			}
		}
		return roles
	}

	// Domain page.
	fsmo := func(role string) trCell { return dcLink(ad.FSMO[role]) }
	u := ad.Users
	b.add(trPage{ID: domID, Icon: "i-domain", Title: ad.Domain, Chip: fmt.Sprintf("%d need attention, %d to review", bad, warn), ChipTone: dxDot(bad, warn), Crumbs: []trLink{root},
		Lead: fmt.Sprintf("Active Directory domain %s in forest %s, read from %s on %s.", ad.NetBIOS, ad.Forest, ad.ReadFrom, uiWhen(r.ReadAt)),
		Blocks: []trBlock{{Kind: "tiles", Tiles: []trTile{
			{Value: strconv.Itoa(len(ad.DCs)), Label: "Domain controllers", Href: dcsID},
			{Value: strconv.Itoa(len(ad.Sites)), Label: "Sites", Href: sitesID},
			{Value: strconv.Itoa(ad.OUCount), Label: "Organizational units", Href: ousID},
			{Value: strconv.Itoa(len(ad.GPOs)), Label: "Group Policy objects", Href: gposID},
			{Value: strconv.Itoa(u.Enabled), Label: "Users enabled", Detail: fmt.Sprintf("of %d", u.Total), Href: domID + "-accounts"},
			{Value: strconv.Itoa(bad), Label: "Need attention", Tone: map[bool]string{true: "blocked"}[bad > 0], Href: findID},
			{Value: strconv.Itoa(warn), Label: "To review", Tone: map[bool]string{true: "review"}[warn > 0], Href: findID}}}},
		Tabs: []trTab{
			{ID: "summary", Label: "Summary", Blocks: []trBlock{{Kind: "kv", Pairs: []trPair{
				trKVs("Domain", ad.Domain+" ("+ad.NetBIOS+")"), trKVs("Forest", ad.Forest), trKVs("Domain level", dxLevelName(ad.DomainLevel)), trKVs("Forest level", dxLevelName(ad.ForestLevel)),
				trKVs("Schema", dxSchemaName(ad.SchemaVersion)), trKVs("Recycle Bin", dxYes(ad.RecycleBin)), trKVs("SYSVOL replication", ad.SYSVOL),
				trKVs("Read from", ad.ReadFrom), trKVs("Read as", ad.ReadAs), trKVs("Read at", uiWhen(r.ReadAt))}},
				{Kind: "kv", Title: "Operations masters", Pairs: []trPair{trKV("PDC emulator", fsmo("pdc")), trKV("RID master", fsmo("rid")), trKV("Infrastructure master", fsmo("infrastructure")),
					trKV("Domain naming master", fsmo("domainNaming")), trKV("Schema master", fsmo("schema"))}},
				{Kind: "links", Title: "Group Policy linked to the domain", Links: linkedHere["domain"], Text: "No policy is linked to the domain."}}},
			{ID: "policy", Label: "Password policy", Blocks: []trBlock{{Kind: "kv", Pairs: []trPair{
				trKVs("Minimum length", strconv.Itoa(ad.PasswordPolicy.MinLength)), trKVs("Maximum age (days)", strconv.Itoa(ad.PasswordPolicy.MaxAgeDays)),
				trKVs("Remembered passwords", strconv.Itoa(ad.PasswordPolicy.History)), trKVs("Complexity required", dxYes(ad.PasswordPolicy.Complexity)),
				trKVs("Lockout after", strconv.Itoa(ad.PasswordPolicy.LockoutThreshold)+" wrong passwords"), trKVs("Locked for (minutes)", strconv.Itoa(ad.PasswordPolicy.LockoutMinutes)),
				trKVs("Fine-grained policies", strconv.Itoa(ad.FineGrainedPolicies)), trKVs("Computers a user may join", strconv.Itoa(ad.MachineAccountQuota)),
				trKV("krbtgt password set", trWhen(ad.KrbtgtPasswordSet))}}}},
			{ID: "accounts", Label: "Users and computers", Blocks: dxAccountBlocks(ad)},
			{ID: "trusts", Label: "Trusts, DNS and DHCP", Blocks: dxTrustBlocks(ad)}}})

	// Findings page.
	b.add(trPage{ID: findID, Icon: "i-warn", Title: "Findings", Chip: fmt.Sprintf("%d need attention, %d to review", bad, warn), ChipTone: dxDot(bad, warn), Crumbs: crumbs,
		Lead: "What the read found, with what to do about each.", Blocks: []trBlock{dxIssuesBlock(r, "")}})

	// Domain controllers.
	dcs := &trTable{Columns: []string{"Domain controller", "Windows", "Site", "Global catalog", "Read only", "Replication", "Addresses"}, Empty: "No domain controller was found."}
	var dcNodes []trNode
	for _, dc := range ad.DCs {
		id := dcID[strings.ToLower(dc.Name)]
		repl, tone, fails := "OK", "ready", 0
		for _, n := range dc.Replication {
			if n.Result != 0 || n.Failures > 0 {
				fails++
			}
		}
		switch {
		case dc.Error != "":
			repl, tone = "Not read", "blocked"
		case fails > 0:
			repl, tone = fmt.Sprintf("%d failing", fails), "blocked"
		case len(dc.Replication) == 0:
			repl, tone = "No partners", "skip"
		}
		site := trT(dc.Site)
		if sid := siteID[strings.ToLower(dc.Site)]; sid != "" {
			site = trL(dc.Site, sid)
		}
		dcs.Rows = append(dcs.Rows, []trCell{{Text: dc.Name, Sub: dc.DNS, Href: id, Bold: true}, trT(dc.OS), site, trT(dxYes(dc.GC)), trT(dxYes(dc.RODC)), trChip(repl, tone), trT(strings.Join(dc.Addresses, ", "))})
		dcNodes = append(dcNodes, trNode{Text: dc.Name, Href: id, Icon: "i-host", Dot: tone})
		partners := &trTable{Columns: []string{"From", "Partition", "Last success", "Last try", "Result"}, Empty: "No replication partners were read."}
		for _, n := range dc.Replication {
			res, t := "OK", "ready"
			if n.Result != 0 || n.Failures > 0 {
				res, t = fmt.Sprintf("Error %d, %d failures: %s", n.Result, n.Failures, dxReplErrorText(n.Result)), "blocked"
			}
			partners.Rows = append(partners.Rows, []trCell{dcLink(n.Partner), trT(dxNCName(n.NC, ad)), trWhen(n.LastSuccess), trWhen(n.LastAttempt), trChip(res, t)})
		}
		pairs := []trPair{trKVs("DNS name", dc.DNS), trKVs("Windows", dc.OS), trKVs("Version", dc.Version), trKV("Site", site), trKVs("Global catalog", dxYes(dc.GC)),
			trKVs("Read only", dxYes(dc.RODC)), trKVs("Addresses", strings.Join(dc.Addresses, ", ")), trKVs("Answered the read", dxYes(dc.Reachable)), trKV("Last sign-in", trWhen(dc.LastLogon)),
			trKVs("Operations master roles", strings.Join(fsmoHeld(dc.Name), ", "))}
		blocks := []trBlock{{Kind: "kv", Pairs: pairs}}
		if dc.Error != "" {
			blocks = append([]trBlock{{Kind: "note", Text: "Not read: " + dc.Error}}, blocks...)
		}
		b.add(trPage{ID: id, Icon: "i-host", Title: dc.Name, Chip: "Replication " + strings.ToLower(repl), ChipTone: tone, Crumbs: append(crumbs, trLink{Text: "Domain controllers", Href: dcsID}),
			Lead: dc.OS, Tabs: []trTab{{ID: "summary", Label: "Summary", Blocks: blocks}, {ID: "repl", Label: fmt.Sprintf("Replication (%d)", len(dc.Replication)), Blocks: []trBlock{{Kind: "table", Table: partners}}}}})
	}
	b.add(trPage{ID: dcsID, Icon: "i-host", Title: "Domain controllers", Crumbs: crumbs, Lead: fmt.Sprintf("%d domain controllers. Select one for its replication partners.", len(ad.DCs)), Blocks: []trBlock{{Kind: "table", Table: dcs}}})

	// Sites.
	sites := &trTable{Columns: []string{"Site", "Subnets", "Domain controllers"}, Empty: "No sites were read."}
	var siteNodes []trNode
	for _, s := range ad.Sites {
		id := siteID[strings.ToLower(s.Name)]
		sites.Rows = append(sites.Rows, []trCell{{Text: s.Name, Href: id, Bold: true}, trT(strings.Join(s.Subnets, ", ")), {Links: dcLinks(s.DCs)}})
		var kids []trNode
		for _, n := range s.DCs {
			c := dcLink(n)
			kids = append(kids, trNode{Text: n, Href: c.Href, Icon: "i-host"})
		}
		siteNodes = append(siteNodes, trNode{Text: s.Name, Href: id, Icon: "i-site", Count: strconv.Itoa(len(s.DCs)), Children: kids})
		links := &trTable{Columns: []string{"Site link", "Cost", "Every (minutes)", "Sites"}, Empty: "This site is in no site link."}
		for _, l := range ad.SiteLinks {
			in := false
			var ls []trLink
			for _, m := range l.Sites {
				if strings.EqualFold(m, s.Name) {
					in = true
				}
				ls = append(ls, trLink{Text: m, Href: siteID[strings.ToLower(m)]})
			}
			if in {
				links.Rows = append(links.Rows, []trCell{trT(l.Name), trN(l.Cost), trN(l.Interval), {Links: ls}})
			}
		}
		b.add(trPage{ID: id, Icon: "i-site", Title: s.Name, Crumbs: append(crumbs, trLink{Text: "Sites", Href: sitesID}), Lead: "Active Directory site",
			Blocks: []trBlock{{Kind: "kv", Pairs: []trPair{trKVs("Subnets", strings.Join(s.Subnets, ", ")), trKV("Domain controllers", trCell{Links: dcLinks(s.DCs)})}},
				{Kind: "table", Title: "Site links", Table: links},
				{Kind: "links", Title: "Group Policy linked to this site", Links: linkedHere["site:"+strings.ToLower(s.Name)], Text: "No policy is linked to this site."}}})
	}
	links := &trTable{Columns: []string{"Site link", "Cost", "Every (minutes)", "Sites"}, Empty: "No site links were read."}
	for _, l := range ad.SiteLinks {
		var ls []trLink
		for _, m := range l.Sites {
			ls = append(ls, trLink{Text: m, Href: siteID[strings.ToLower(m)]})
		}
		links.Rows = append(links.Rows, []trCell{trT(l.Name), trN(l.Cost), trN(l.Interval), {Links: ls}})
	}
	b.add(trPage{ID: sitesID, Icon: "i-site", Title: "Sites and site links", Crumbs: crumbs, Blocks: []trBlock{{Kind: "table", Table: sites}, {Kind: "table", Title: "Site links", Table: links}}})

	// Organizational units, nested by their names.
	children := map[string][]dxOU{}
	known := map[string]bool{}
	for _, o := range ad.OUs {
		known[strings.ToLower(o.DN)] = true
	}
	var tops []dxOU
	for _, o := range ad.OUs {
		parent := strings.ToLower(dxOUParent(o.DN))
		if known[parent] {
			children[parent] = append(children[parent], o)
		} else {
			tops = append(tops, o)
		}
	}
	byName := func(list []dxOU) {
		sort.SliceStable(list, func(i, j int) bool { return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name) })
	}
	byName(tops)
	var ouNode func(o dxOU, depth int) trNode
	ouNode = func(o dxOU, depth int) trNode {
		kids := children[strings.ToLower(o.DN)]
		byName(kids)
		n := trNode{Text: o.Name, Href: ouID[strings.ToLower(o.DN)], Icon: "i-folder"}
		if o.Links > 0 {
			n.Count = strconv.Itoa(o.Links)
		}
		if depth < 40 {
			for _, k := range kids {
				n.Children = append(n.Children, ouNode(k, depth+1))
			}
		}
		return n
	}
	var ouNodes []trNode
	for _, o := range tops {
		ouNodes = append(ouNodes, ouNode(o, 0))
	}
	ous := &trTable{Columns: []string{"Organizational unit", "Policies linked", "Inheritance blocked"}, Empty: "No organizational units were read."}
	for _, o := range ad.OUs {
		id := ouID[strings.ToLower(o.DN)]
		ous.Rows = append(ous.Rows, []trCell{{Text: o.Name, Sub: o.DN, Href: id}, trN(o.Links), trT(dxYes(o.Blocked))})
		path := append([]trLink{}, crumbs...)
		path = append(path, trLink{Text: "Organizational units", Href: ousID})
		var chain []trLink
		for parent := strings.ToLower(dxOUParent(o.DN)); known[parent]; parent = strings.ToLower(dxOUParent(parent)) {
			for _, q := range ad.OUs {
				if strings.ToLower(q.DN) == parent {
					chain = append([]trLink{{Text: q.Name, Href: ouID[parent]}}, chain...)
				}
			}
			if len(chain) > 40 {
				break
			}
		}
		path = append(path, chain...)
		var sub []trLink
		for _, k := range children[strings.ToLower(o.DN)] {
			sub = append(sub, trLink{Text: k.Name, Href: ouID[strings.ToLower(k.DN)]})
		}
		chip, tone := "", ""
		if o.Blocked {
			chip, tone = "Inheritance blocked", "review"
		}
		b.add(trPage{ID: id, Icon: "i-folder", Title: o.Name, Chip: chip, ChipTone: tone, Crumbs: path, Lead: o.DN,
			Blocks: []trBlock{{Kind: "kv", Pairs: []trPair{trKVs("Distinguished name", o.DN), trKVs("Policies linked", strconv.Itoa(o.Links)), trKVs("Inheritance blocked", dxYes(o.Blocked))}},
				{Kind: "links", Title: "Group Policy linked here", Links: linkedHere["ou:"+strings.ToLower(o.DN)], Text: "No policy is linked here."},
				{Kind: "links", Title: "Organizational units inside", Links: sub, Text: "None."}}})
	}
	ouLead := fmt.Sprintf("%d organizational units.", ad.OUCount)
	if ad.OUCount > len(ad.OUs) {
		ouLead = fmt.Sprintf("%d organizational units; the first %d were read.", ad.OUCount, len(ad.OUs))
	}
	b.add(trPage{ID: ousID, Icon: "i-folder", Title: "Organizational units", Crumbs: crumbs, Lead: ouLead, Blocks: []trBlock{{Kind: "table", Table: ous}}})

	// Group Policy objects.
	gpos := &trTable{Columns: []string{"Group Policy object", "Linked to", "Changed", "Settings off"}, Empty: "No Group Policy objects were read."}
	var gpoNodes []trNode
	var unlinked []trNode
	sortedGPOs := append([]dxGPO{}, ad.GPOs...)
	sort.SliceStable(sortedGPOs, func(i, j int) bool { return strings.ToLower(sortedGPOs[i].Name) < strings.ToLower(sortedGPOs[j].Name) })
	for _, g := range sortedGPOs {
		id := gpoID[g.ID]
		off := map[int]string{0: "None", 1: "User settings", 2: "Computer settings", 3: "All settings"}[g.Flags]
		var targets []trLink
		for _, l := range g.Links {
			_, text, href := targetOf(l)
			targets = append(targets, trLink{Text: text, Href: href})
		}
		linked := trCell{Links: targets}
		dot := "ready"
		if len(targets) == 0 {
			linked, dot = trChip("Not linked", "review"), "review"
			unlinked = append(unlinked, trNode{Text: g.Name, Href: id, Icon: "i-gpo", Dot: dot})
		}
		if g.Flags == 3 {
			dot = "review"
		}
		gpos.Rows = append(gpos.Rows, []trCell{{Text: g.Name, Sub: g.ID, Href: id, Bold: true}, linked, trWhen(g.Changed), trT(off)})
		gpoNodes = append(gpoNodes, trNode{Text: g.Name, Href: id, Icon: "i-gpo", Dot: dot, Count: strconv.Itoa(len(targets))})
		chip, tone := "Linked", "ready"
		if len(targets) == 0 {
			chip, tone = "Not linked", "review"
		}
		b.add(trPage{ID: id, Icon: "i-gpo", Title: g.Name, Chip: chip, ChipTone: tone, Crumbs: append(crumbs, trLink{Text: "Group Policy", Href: gposID}), Lead: "Group Policy object " + g.ID,
			Tabs: []trTab{{ID: "summary", Label: "Summary", Blocks: []trBlock{{Kind: "kv", Pairs: []trPair{trKVs("ID", g.ID), trKV("Created", trWhen(g.Created)), trKV("Changed", trWhen(g.Changed)),
				trKVs("Version", strconv.Itoa(g.Version)), trKVs("Settings turned off", off), trKVs("WMI filter", dxYes(g.WMI))}}}},
				{ID: "links", Label: fmt.Sprintf("Links (%d)", len(targets)), Blocks: []trBlock{{Kind: "links", Links: targets, Text: "This policy is not linked anywhere, so it applies to nothing."}}}}})
	}
	b.add(trPage{ID: gposID, Icon: "i-gpo", Title: "Group Policy", Crumbs: crumbs, Lead: fmt.Sprintf("%d Group Policy objects and where each is linked.", len(ad.GPOs)), Blocks: []trBlock{{Kind: "table", Table: gpos}}})

	// Administrators.
	admins := &trTable{Columns: []string{"Group", "Account", "Name", "Enabled", "Last sign-in", "Password set"}, Empty: "No members were read."}
	for _, a := range ad.Admins {
		en := trT("Yes")
		if !a.Enabled {
			en = trChip("No", "review")
		}
		admins.Rows = append(admins.Rows, []trCell{trT(a.Group), {Text: a.Account, Bold: true}, trT(a.Name), en, trWhen(a.LastLogon), trWhen(a.PasswordSet)})
	}
	b.add(trPage{ID: adminsID, Icon: "i-user", Title: "Administrators", Crumbs: crumbs, Lead: "Members of the domain's administrator groups.", Blocks: []trBlock{{Kind: "table", Table: admins}}})

	// Tree: the domain and what it holds.
	b.dir = append(b.dir, trNode{Text: ad.Domain, Href: domID, Icon: "i-domain", Dot: dxDot(bad, warn), Open: true, Children: []trNode{
		{Text: "Findings", Href: findID, Icon: "i-warn", Count: strconv.Itoa(bad + warn)},
		{Text: "Domain controllers", Href: dcsID, Icon: "i-host", Count: strconv.Itoa(len(ad.DCs)), Open: true, Children: dcNodes},
		{Text: "Sites", Href: sitesID, Icon: "i-site", Count: strconv.Itoa(len(ad.Sites)), Children: siteNodes},
		{Text: "Organizational units", Href: ousID, Icon: "i-folder", Count: strconv.Itoa(ad.OUCount), Children: ouNodes},
		{Text: "Group Policy objects", Href: gposID, Icon: "i-gpo", Count: strconv.Itoa(len(ad.GPOs)), Children: gpoNodes},
		{Text: "Administrators", Href: adminsID, Icon: "i-user", Count: strconv.Itoa(len(ad.Admins))},
		{Text: "Trusts, DNS and DHCP", Href: domID + "-trusts", Icon: "i-link", Count: strconv.Itoa(len(ad.Trusts))}}})

	// Group Policy view: where policies are linked, like Group Policy Management.
	gpLeaves := func(key string) []trNode {
		var out []trNode
		for _, l := range linkedHere[key] {
			out = append(out, trNode{Text: l.Text, Href: l.Href, Icon: "i-gpo"})
		}
		return out
	}
	var gpOU func(o dxOU, depth int) (trNode, bool)
	gpOU = func(o dxOU, depth int) (trNode, bool) {
		key := strings.ToLower(o.DN)
		n := trNode{Text: o.Name, Href: ouID[key], Icon: "i-folder", Open: depth < 2, Children: gpLeaves("ou:" + key)}
		any := len(n.Children) > 0
		if depth < 40 {
			kids := children[key]
			byName(kids)
			for _, k := range kids {
				if c, ok := gpOU(k, depth+1); ok {
					n.Children = append(n.Children, c)
					any = true
				}
			}
		}
		return n, any
	}
	domainKids := gpLeaves("domain")
	for _, o := range tops {
		if n, ok := gpOU(o, 0); ok {
			domainKids = append(domainKids, n)
		}
	}
	var siteGP []trNode
	for _, s := range ad.Sites {
		if l := gpLeaves("site:" + strings.ToLower(s.Name)); len(l) > 0 {
			siteGP = append(siteGP, trNode{Text: s.Name, Href: siteID[strings.ToLower(s.Name)], Icon: "i-site", Children: l})
		}
	}
	gpRoot := []trNode{{Text: ad.Domain, Href: domID, Icon: "i-domain", Open: true, Children: domainKids}}
	if len(siteGP) > 0 {
		gpRoot = append(gpRoot, trNode{Text: "Sites", Href: sitesID, Icon: "i-site", Open: true, Children: siteGP})
	}
	gpRoot = append(gpRoot, trNode{Text: "Group Policy objects", Href: gposID, Icon: "i-gpo", Count: strconv.Itoa(len(ad.GPOs)), Children: gpoNodes})
	if len(unlinked) > 0 {
		gpRoot = append(gpRoot, trNode{Text: "Not linked", Href: gposID, Icon: "i-warn", Count: strconv.Itoa(len(unlinked)), Children: unlinked})
	}
	b.gp = append(b.gp, trNode{Text: "Forest " + ad.Forest, Href: domID, Icon: "i-domain", Open: true, Children: gpRoot})
	b.nav = append(b.nav, trLink{Text: ad.Domain, Href: domID}, trLink{Text: "Group Policy", Href: gposID, Count: strconv.Itoa(len(ad.GPOs))})
}

func dxAccountBlocks(ad *dxAD) []trBlock {
	u := ad.Users
	os := &trTable{Columns: []string{"Windows", "Computers"}}
	keys := make([]string, 0, len(ad.Computers.ByOS))
	for k := range ad.Computers.ByOS {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return ad.Computers.ByOS[keys[i]] > ad.Computers.ByOS[keys[j]] })
	for _, k := range keys {
		os.Rows = append(os.Rows, []trCell{trT(k), trN(ad.Computers.ByOS[k])})
	}
	stale := &trTable{Columns: []string{"Account", "Kind", "Last sign-in"}, Empty: "No account is stale."}
	for _, a := range ad.StaleUsers {
		stale.Rows = append(stale.Rows, []trCell{{Text: a.Account, Sub: a.Name}, trT("User"), trWhen(a.LastLogon)})
	}
	for _, c := range ad.StaleComputers {
		stale.Rows = append(stale.Rows, []trCell{{Text: c.Name, Sub: c.OS}, trT("Computer"), trWhen(c.LastLogon)})
	}
	return []trBlock{{Kind: "kv", Pairs: []trPair{trKVs("Users", strconv.Itoa(u.Total)), trKVs("Enabled", strconv.Itoa(u.Enabled)), trKVs("Disabled", strconv.Itoa(u.Disabled)),
		trKVs("Not signed in for 90 days", strconv.Itoa(u.Stale)), trKVs("Never signed in", strconv.Itoa(u.NeverSignedIn)), trKVs("Password never expires", strconv.Itoa(u.PasswordNeverExpires)),
		trKVs("Locked out", strconv.Itoa(u.Locked)), trKVs("Computers", strconv.Itoa(ad.Computers.Total)), trKVs("Servers", strconv.Itoa(ad.Computers.Servers)),
		trKVs("Computers not signed in for 90 days", strconv.Itoa(ad.Computers.Stale))}},
		{Kind: "table", Title: "Computers by Windows version", Table: os}, {Kind: "table", Title: "Stale accounts", Table: stale}}
}

func dxTrustBlocks(ad *dxAD) []trBlock {
	trusts := &trTable{Columns: []string{"Trust", "Direction", "Type", "Changed"}, Empty: "This domain has no trusts."}
	for _, t := range ad.Trusts {
		typ := map[int]string{1: "Windows NT", 2: "Active Directory", 3: "Kerberos realm"}[t.Type]
		if t.Attributes&8 != 0 {
			typ = "Forest"
		}
		trusts.Rows = append(trusts.Rows, []trCell{trT(t.Name), trT(map[int]string{1: "Incoming", 2: "Outgoing", 3: "Both ways"}[t.Direction]), trT(typ), trWhen(t.Changed)})
	}
	zones := &trTable{Columns: []string{"DNS zone", "Stored in", "Reverse"}, Empty: "No directory-stored DNS zones were read."}
	for _, z := range ad.DNSZones {
		zones.Rows = append(zones.Rows, []trCell{trT(z.Name), trT(z.Partition), trT(dxYes(z.Reverse))})
	}
	dhcp := "None authorized"
	if len(ad.DHCPServers) > 0 {
		dhcp = strings.Join(ad.DHCPServers, ", ")
	}
	out := []trBlock{{Kind: "table", Title: "Trusts", Table: trusts}, {Kind: "table", Title: "DNS zones", Table: zones}, {Kind: "kv", Pairs: []trPair{trKVs("Authorized DHCP servers", dhcp)}}}
	if ad.ExchangeOrg != "" {
		ex := &trTable{Columns: []string{"Exchange server", "Version"}}
		for _, x := range ad.ExchangeServers {
			name, _ := dxExchangeVersion(x.Version)
			ex.Rows = append(ex.Rows, []trCell{{Text: x.Name, Sub: x.FQDN}, {Text: name, Sub: x.Version}})
		}
		out = append(out, trBlock{Kind: "table", Title: "Exchange organization " + ad.ExchangeOrg, Table: ex})
	}
	return out
}

func (b *dxTreeBuilder) addExchange(r dxResult, p string, root trLink) {
	ex := r.Exchange
	bad, warn := dxCount(r)
	orgID, findID, srvsID, dbsID, mbxID, flowID := p+"-org", p+"-findings", p+"-servers", p+"-dbs", p+"-mailboxes", p+"-mailflow"
	srvID := map[string]string{}
	for _, s := range ex.Servers {
		srvID[strings.ToLower(s.Name)] = trID(p+"-srv", s.Name)
	}
	dbID := map[string]string{}
	for _, d := range ex.Databases {
		dbID[strings.ToLower(d.Name)] = trID(p+"-db", d.Name)
	}
	dagID := map[string]string{}
	for _, d := range ex.DAGs {
		dagID[strings.ToLower(d.Name)] = trID(p+"-dag", d.Name)
	}
	srvCell := func(name string) trCell {
		if id := srvID[strings.ToLower(strings.SplitN(name, ".", 2)[0])]; id != "" {
			return trL(name, id)
		}
		return trT(name)
	}
	dbCell := func(name string) trCell {
		if id := dbID[strings.ToLower(name)]; id != "" {
			return trL(name, id)
		}
		return trT(name)
	}
	crumbs := []trLink{root, {Text: ex.Organization, Href: orgID}}

	types := make([]string, 0, len(ex.MailboxTypes))
	for k := range ex.MailboxTypes {
		types = append(types, k)
	}
	sort.Strings(types)
	typePairs := []trPair{}
	for _, k := range types {
		typePairs = append(typePairs, trKVs(k, strconv.Itoa(ex.MailboxTypes[k])))
	}
	acc := &trTable{Columns: []string{"Accepted domain", "Type", "Default"}, Empty: "No accepted domain was read."}
	for _, d := range ex.AcceptedDomains {
		acc.Rows = append(acc.Rows, []trCell{trT(d.Name), trT(d.Type), trT(dxYes(d.Default))})
	}
	send := &trTable{Columns: []string{"Send connector", "Address spaces", "Smart hosts", "Sources", "TLS", "Enabled"}, Empty: "No send connector was read."}
	var sendNodes []trNode
	for _, c := range ex.SendConnectors {
		id := trID(p+"-send", c.Name)
		var srcs []trLink
		for _, s := range c.Sources {
			srcs = append(srcs, trLink{Text: s, Href: srvCell(s).Href})
		}
		en := trT("Yes")
		if !c.Enabled {
			en = trChip("No", "skip")
		}
		send.Rows = append(send.Rows, []trCell{{Text: c.Name, Href: id, Bold: true}, trT(strings.Join(c.AddressSpaces, ", ")), trT(strings.Join(c.SmartHosts, ", ")), {Links: srcs}, trT(dxYes(c.TLS)), en})
		sendNodes = append(sendNodes, trNode{Text: c.Name, Href: id, Icon: "i-link"})
		b.add(trPage{ID: id, Icon: "i-link", Title: c.Name, Chip: map[bool]string{true: "Enabled", false: "Off"}[c.Enabled], ChipTone: map[bool]string{true: "ready", false: "skip"}[c.Enabled],
			Crumbs: append(crumbs, trLink{Text: "Mail flow", Href: flowID}), Lead: "Send connector",
			Blocks: []trBlock{{Kind: "kv", Pairs: []trPair{trKVs("Address spaces", strings.Join(c.AddressSpaces, ", ")), trKVs("Smart hosts", strings.Join(c.SmartHosts, ", ")),
				trKV("Sent from", trCell{Links: srcs}), trKVs("Requires TLS", dxYes(c.TLS)), trKVs("Enabled", dxYes(c.Enabled))}}}})
	}
	b.add(trPage{ID: flowID, Icon: "i-mail", Title: "Mail flow", Crumbs: crumbs, Blocks: []trBlock{{Kind: "table", Title: "Accepted domains", Table: acc}, {Kind: "table", Title: "Send connectors", Table: send},
		{Kind: "links", Title: "Receive connectors", Text: "Receive connectors are on each server's page.", Links: func() []trLink {
			var l []trLink
			for _, s := range ex.Servers {
				l = append(l, trLink{Text: s.Name, Href: srvID[strings.ToLower(s.Name)] + "-receive"})
			}
			return l
		}()}}})

	// Organization page.
	urls := &trTable{Columns: []string{"Service", "Server", "Inside address", "Outside address"}, Empty: "No addresses were read."}
	for _, x := range ex.URLs {
		urls.Rows = append(urls.Rows, []trCell{trT(x.Kind), srvCell(x.Server), trT(x.Internal), trT(x.External)})
	}
	orgTabs := []trTab{{ID: "summary", Label: "Summary", Blocks: []trBlock{{Kind: "kv", Pairs: []trPair{trKVs("Organization", ex.Organization), trKVs("Servers", strconv.Itoa(len(ex.Servers))),
		trKVs("Databases", strconv.Itoa(len(ex.Databases))), trKVs("Mailboxes", strconv.Itoa(ex.MailboxCount)), trKVs("Mailbox data", dxBytes(ex.MailboxBytes)),
		trKVs("Read from", ex.Server), trKVs("Read as", ex.ReadAs), trKVs("Read at", uiWhen(r.ReadAt))}}, {Kind: "kv", Title: "Mailboxes by type", Pairs: typePairs}}},
		{ID: "urls", Label: "Client addresses", Blocks: []trBlock{{Kind: "table", Table: urls}}}}
	if h := ex.Hybrid; h != nil {
		orgTabs = append(orgTabs, trTab{ID: "hybrid", Label: "Hybrid", Blocks: []trBlock{{Kind: "kv", Pairs: []trPair{trKVs("Domains", strings.Join(h.Domains, ", ")), trKVs("Features", strings.Join(h.Features, ", ")), trKVs("On-premises smart host", h.OnPremisesSmartHost)}}}})
	}
	b.add(trPage{ID: orgID, Icon: "i-mail", Title: ex.Organization, Chip: fmt.Sprintf("%d need attention, %d to review", bad, warn), ChipTone: dxDot(bad, warn), Crumbs: []trLink{root},
		Lead: "Exchange organization read from " + ex.Server + " on " + uiWhen(r.ReadAt) + ".",
		Blocks: []trBlock{{Kind: "tiles", Tiles: []trTile{{Value: strconv.Itoa(len(ex.Servers)), Label: "Servers", Href: srvsID}, {Value: strconv.Itoa(len(ex.Databases)), Label: "Databases", Href: dbsID},
			{Value: strconv.Itoa(ex.MailboxCount), Label: "Mailboxes", Detail: dxBytes(ex.MailboxBytes), Href: mbxID}, {Value: strconv.Itoa(len(ex.SendConnectors)), Label: "Send connectors", Href: flowID},
			{Value: strconv.Itoa(bad), Label: "Need attention", Tone: map[bool]string{true: "blocked"}[bad > 0], Href: findID}, {Value: strconv.Itoa(warn), Label: "To review", Tone: map[bool]string{true: "review"}[warn > 0], Href: findID}}}},
		Tabs: orgTabs})
	b.add(trPage{ID: findID, Icon: "i-warn", Title: "Findings", Chip: fmt.Sprintf("%d need attention, %d to review", bad, warn), ChipTone: dxDot(bad, warn), Crumbs: crumbs, Blocks: []trBlock{dxIssuesBlock(r, "")}})

	// Databases.
	dbs := &trTable{Columns: []string{"Database", "Server", "Mounted", "Size", "Free inside", "Mailboxes", "Last full backup", "Availability group"}, Empty: "No database was read."}
	dbsOf := map[string][]trNode{}
	var dbNodes []trNode
	for _, d := range ex.Databases {
		id := dbID[strings.ToLower(d.Name)]
		mounted, tone := trT("Yes"), "ready"
		if !d.Mounted {
			mounted, tone = trChip("No", "blocked"), "blocked"
		}
		last := trWhen(d.LastFullBackup)
		if d.LastFullBackup == "" {
			last, tone = trChip("Never", "review"), map[bool]string{true: tone, false: "review"}[tone == "blocked"]
		}
		dag := trT(d.DAG)
		if id := dagID[strings.ToLower(d.DAG)]; id != "" {
			dag = trL(d.DAG, id)
		}
		dbs.Rows = append(dbs.Rows, []trCell{{Text: d.Name, Sub: d.EdbPath, Href: id, Bold: true}, srvCell(d.Server), mounted, trBytesCell(d.SizeBytes), trBytesCell(d.WhitespaceBytes), trN(d.Mailboxes), last, dag})
		node := trNode{Text: d.Name, Href: id, Icon: "i-db", Dot: tone, Count: strconv.Itoa(d.Mailboxes)}
		dbNodes = append(dbNodes, node)
		key := strings.ToLower(strings.SplitN(d.Server, ".", 2)[0])
		dbsOf[key] = append(dbsOf[key], node)
		mbx := &trTable{Columns: []string{"Mailbox", "Type", "Size", "Items", "Last sign-in"}, Empty: "None of the largest mailboxes read is in this database."}
		for _, m := range ex.Mailboxes {
			if strings.EqualFold(m.Database, d.Name) {
				mbx.Rows = append(mbx.Rows, []trCell{{Text: m.Name, Sub: m.Primary}, trT(m.Type), trBytesCell(m.Bytes), {Text: strconv.FormatInt(m.Items, 10), Num: true}, trWhen(m.LastLogon)})
			}
		}
		b.add(trPage{ID: id, Icon: "i-db", Title: d.Name, Chip: map[bool]string{true: "Mounted", false: "Not mounted"}[d.Mounted], ChipTone: map[bool]string{true: "ready", false: "blocked"}[d.Mounted],
			Crumbs: append(crumbs, trLink{Text: "Databases", Href: dbsID}), Lead: "Mailbox database on " + d.Server,
			Tabs: []trTab{{ID: "summary", Label: "Summary", Blocks: []trBlock{{Kind: "kv", Pairs: []trPair{trKV("Server", srvCell(d.Server)), trKVs("Mounted", dxYes(d.Mounted)),
				trKVs("Size", dxBytes(d.SizeBytes)), trKVs("Free inside", dxBytes(d.WhitespaceBytes)), trKVs("Database file", d.EdbPath), trKVs("Logs", d.LogPath),
				trKV("Last full backup", trWhen(d.LastFullBackup)), trKV("Last incremental backup", trWhen(d.LastIncrementalBackup)), trKVs("Circular logging", dxYes(d.CircularLogging)),
				trKV("Availability group", dag), trKVs("Mailboxes", strconv.Itoa(d.Mailboxes))}}}},
				{ID: "mailboxes", Label: fmt.Sprintf("Largest mailboxes (%d)", len(mbx.Rows)), Blocks: []trBlock{{Kind: "table", Table: mbx}}}}})
	}
	b.add(trPage{ID: dbsID, Icon: "i-db", Title: "Databases", Crumbs: crumbs, Blocks: []trBlock{{Kind: "table", Table: dbs}}})

	// Servers.
	srvs := &trTable{Columns: []string{"Server", "Version", "Roles", "Site", "Databases"}, Empty: "No Exchange server was read."}
	var srvNodes []trNode
	for _, s := range ex.Servers {
		id := srvID[strings.ToLower(s.Name)]
		name, ok := dxExchangeVersion(s.Version)
		ver := trCell{Text: name, Sub: s.Version}
		tone := "ready"
		if !ok {
			ver.Chip, tone = "review", "review"
		}
		key := strings.ToLower(s.Name)
		srvs.Rows = append(srvs.Rows, []trCell{{Text: s.Name, Sub: s.FQDN, Href: id, Bold: true}, ver, trT(s.Roles), trT(s.Site), trN(len(dbsOf[key]))})
		var dbLinks []trLink
		for _, n := range dbsOf[key] {
			dbLinks = append(dbLinks, trLink{Text: n.Text, Href: n.Href})
		}
		recv := &trTable{Columns: []string{"Receive connector", "Listens on", "Accepts from", "Sign-in", "Permissions", "Enabled"}, Empty: "No receive connector was read on this server."}
		var recvNodes []trNode
		for _, c := range ex.ReceiveConnectors {
			if !strings.EqualFold(strings.SplitN(c.Server, ".", 2)[0], s.Name) {
				continue
			}
			recv.Rows = append(recv.Rows, []trCell{{Text: c.Name, Bold: true, Sub: c.Role}, trT(strings.Join(c.Bindings, ", ")), trT(strings.Join(c.RemoteRanges, ", ")), trT(c.Auth), trT(c.Permissions), trT(dxYes(c.Enabled))})
			recvNodes = append(recvNodes, trNode{Text: c.Name, Href: id + "-receive", Icon: "i-link"})
		}
		certs := &trTable{Columns: []string{"Certificate", "Used for", "Expires", "Self-signed", "Names"}, Empty: "No certificate was read on this server."}
		for _, c := range ex.Certificates {
			if !strings.EqualFold(strings.SplitN(c.Server, ".", 2)[0], s.Name) {
				continue
			}
			exp := trWhen(c.NotAfter)
			if t, ok := dxParseTime(c.NotAfter); ok && c.Services != "" && c.Services != "None" {
				if t.Before(r.ReadAt) {
					exp.Chip = "blocked"
				} else if t.Sub(r.ReadAt) < 30*24*time.Hour {
					exp.Chip = "review"
				}
			}
			certs.Rows = append(certs.Rows, []trCell{{Text: dxCertName(c), Sub: c.Thumbprint}, trT(c.Services), exp, trT(dxYes(c.SelfSigned)), trT(strings.Join(c.Domains, ", "))})
		}
		surls := &trTable{Columns: []string{"Service", "Inside address", "Outside address"}, Empty: "No addresses were read on this server."}
		for _, x := range ex.URLs {
			if strings.EqualFold(strings.SplitN(x.Server, ".", 2)[0], s.Name) {
				surls.Rows = append(surls.Rows, []trCell{trT(x.Kind), trT(x.Internal), trT(x.External)})
			}
		}
		var dagCell trCell
		for _, d := range ex.DAGs {
			for _, m := range d.Servers {
				if strings.EqualFold(strings.SplitN(m, ".", 2)[0], s.Name) {
					dagCell = trL(d.Name, dagID[strings.ToLower(d.Name)])
				}
			}
		}
		srvNodes = append(srvNodes, trNode{Text: s.Name, Href: id, Icon: "i-host", Dot: tone, Children: append(append([]trNode{}, dbsOf[key]...), recvNodes...)})
		b.add(trPage{ID: id, Icon: "i-host", Title: s.Name, Chip: name, ChipTone: tone, Crumbs: append(crumbs, trLink{Text: "Servers", Href: srvsID}), Lead: s.FQDN,
			Tabs: []trTab{{ID: "summary", Label: "Summary", Blocks: []trBlock{{Kind: "kv", Pairs: []trPair{trKVs("Full name", s.FQDN), trKVs("Edition", s.Edition), trKV("Version", ver),
				trKVs("Roles", s.Roles), trKVs("Site", s.Site), trKV("Availability group", dagCell), trKV("Databases", trCell{Links: dbLinks})}}}},
				{ID: "receive", Label: fmt.Sprintf("Receive connectors (%d)", len(recv.Rows)), Blocks: []trBlock{{Kind: "table", Table: recv}}},
				{ID: "certs", Label: fmt.Sprintf("Certificates (%d)", len(certs.Rows)), Blocks: []trBlock{{Kind: "table", Table: certs}}},
				{ID: "urls", Label: "Client addresses", Blocks: []trBlock{{Kind: "table", Table: surls}}}}})
	}
	b.add(trPage{ID: srvsID, Icon: "i-host", Title: "Servers", Crumbs: crumbs, Blocks: []trBlock{{Kind: "table", Table: srvs}}})

	// Availability groups.
	var dagNodes []trNode
	for _, d := range ex.DAGs {
		id := dagID[strings.ToLower(d.Name)]
		var members []trLink
		var kids []trNode
		for _, m := range d.Servers {
			c := srvCell(m)
			members = append(members, trLink{Text: m, Href: c.Href})
			kids = append(kids, trNode{Text: m, Href: c.Href, Icon: "i-host"})
		}
		var dbl []trLink
		for _, db := range ex.Databases {
			if strings.EqualFold(db.DAG, d.Name) {
				dbl = append(dbl, trLink{Text: db.Name, Href: dbCell(db.Name).Href})
			}
		}
		dagNodes = append(dagNodes, trNode{Text: d.Name, Href: id, Icon: "i-cluster", Count: strconv.Itoa(len(d.Servers)), Children: kids})
		b.add(trPage{ID: id, Icon: "i-cluster", Title: d.Name, Crumbs: crumbs, Lead: "Database availability group",
			Blocks: []trBlock{{Kind: "kv", Pairs: []trPair{trKV("Servers", trCell{Links: members}), trKVs("Witness", d.Witness)}}, {Kind: "links", Title: "Databases", Links: dbl, Text: "No database was read in this group."}}})
	}

	// Mailboxes.
	mbx := &trTable{Columns: []string{"Mailbox", "Type", "Size", "Items", "Last sign-in", "Database", "Archive"}, Empty: "No mailbox sizes were read."}
	for _, m := range ex.Mailboxes {
		mbx.Rows = append(mbx.Rows, []trCell{{Text: m.Name, Sub: m.Primary}, trT(m.Type), trBytesCell(m.Bytes), {Text: strconv.FormatInt(m.Items, 10), Num: true}, trWhen(m.LastLogon), dbCell(m.Database), trT(dxYes(m.Archive))})
	}
	lead := fmt.Sprintf("%d mailboxes; the largest are listed.", ex.MailboxCount)
	b.add(trPage{ID: mbxID, Icon: "i-user", Title: "Mailboxes", Crumbs: crumbs, Lead: lead, Blocks: []trBlock{{Kind: "table", Table: mbx}}})

	kids := []trNode{{Text: "Findings", Href: findID, Icon: "i-warn", Count: strconv.Itoa(bad + warn)},
		{Text: "Servers", Href: srvsID, Icon: "i-host", Count: strconv.Itoa(len(ex.Servers)), Open: true, Children: srvNodes}}
	if len(dagNodes) > 0 {
		kids = append(kids, trNode{Text: "Availability groups", Href: orgID, Icon: "i-cluster", Count: strconv.Itoa(len(dagNodes)), Children: dagNodes})
	}
	kids = append(kids, trNode{Text: "Databases", Href: dbsID, Icon: "i-db", Count: strconv.Itoa(len(ex.Databases)), Open: true, Children: dbNodes},
		trNode{Text: "Mail flow", Href: flowID, Icon: "i-mail", Children: []trNode{{Text: "Send connectors", Href: flowID, Icon: "i-link", Count: strconv.Itoa(len(sendNodes)), Children: sendNodes}}},
		trNode{Text: "Mailboxes", Href: mbxID, Icon: "i-user", Count: strconv.Itoa(ex.MailboxCount)})
	b.mail = append(b.mail, trNode{Text: ex.Organization, Href: orgID, Icon: "i-mail", Dot: dxDot(bad, warn), Open: true, Children: kids})
	b.nav = append(b.nav, trLink{Text: ex.Organization, Href: orgID})
}

func (b *dxTreeBuilder) addOnline(r dxResult, p string, root trLink) {
	t := r.Online
	bad, warn := dxCount(r)
	tenID, findID, licID, domsID, mbxID := p+"-tenant", p+"-findings", p+"-licenses", p+"-domains", p+"-mailboxes"
	crumbs := []trLink{root, {Text: t.Name, Href: tenID}}
	sync := "Off"
	if t.SyncEnabled {
		sync = "On, last " + dxWhenText(t.LastSync)
	}
	gp := []trPair{}
	for _, k := range []string{"Microsoft 365", "Distribution", "Mail-enabled security", "Security"} {
		gp = append(gp, trKVs(k, strconv.Itoa(t.Groups[k])))
	}
	b.add(trPage{ID: tenID, Icon: "i-cloud", Title: t.Name, Chip: fmt.Sprintf("%d need attention, %d to review", bad, warn), ChipTone: dxDot(bad, warn), Crumbs: []trLink{root},
		Lead: "Microsoft 365 tenant " + t.DefaultDomain + ", read on " + uiWhen(r.ReadAt) + ".",
		Blocks: []trBlock{{Kind: "tiles", Tiles: []trTile{{Value: strconv.Itoa(t.UserCount), Label: "Users", Detail: fmt.Sprintf("%d guests", t.GuestCount)},
			{Value: strconv.Itoa(t.LicensedUsers), Label: "Licensed users", Href: licID}, {Value: strconv.Itoa(t.MailboxCount), Label: "Mailboxes", Detail: dxBytes(t.MailboxBytes), Href: mbxID},
			{Value: strconv.Itoa(len(t.Domains)), Label: "Domains", Href: domsID},
			{Value: strconv.Itoa(bad), Label: "Need attention", Tone: map[bool]string{true: "blocked"}[bad > 0], Href: findID}, {Value: strconv.Itoa(warn), Label: "To review", Tone: map[bool]string{true: "review"}[warn > 0], Href: findID}}}},
		Tabs: []trTab{{ID: "summary", Label: "Summary", Blocks: []trBlock{{Kind: "kv", Pairs: []trPair{trKVs("Tenant", t.Name), trKVs("Default domain", t.DefaultDomain), trKVs("Tenant ID", t.ID),
			trKVs("Country", t.Country), trKV("Created", trWhen(t.Created)), trKVs("Directory sync", sync),
			trKVs("Users", fmt.Sprintf("%d (%d members, %d guests, %d disabled)", t.UserCount, t.MemberCount, t.GuestCount, t.DisabledCount)),
			trKVs("Synced from Active Directory", strconv.Itoa(t.SyncedUsers)), trKVs("Disabled users with a license", strconv.Itoa(t.LicensedDisabled)),
			trKVs("Read as", t.ReadAs), trKVs("Read at", uiWhen(r.ReadAt))}}}},
			{ID: "groups", Label: "Groups", Blocks: []trBlock{{Kind: "kv", Pairs: gp}}}}})
	b.add(trPage{ID: findID, Icon: "i-warn", Title: "Findings", Chip: fmt.Sprintf("%d need attention, %d to review", bad, warn), ChipTone: dxDot(bad, warn), Crumbs: crumbs, Blocks: []trBlock{dxIssuesBlock(r, "")}})

	lic := &trTable{Columns: []string{"License", "Bought", "Assigned", "Free", "State"}, Empty: "The tenant has no subscriptions."}
	var licNodes []trNode
	for _, l := range t.Licenses {
		id := trID(p+"-lic", l.SKU, l.Name)
		tone := "ready"
		if l.Used > l.Total && l.Total > 0 || l.Suspended > 0 {
			tone = "blocked"
		} else if l.Warning > 0 {
			tone = "review"
		}
		lic.Rows = append(lic.Rows, []trCell{{Text: l.Name, Sub: l.SKU, Href: id, Bold: true}, trN(l.Total), trN(l.Used), trN(l.Total - l.Used), trChip(l.Status, tone)})
		licNodes = append(licNodes, trNode{Text: l.Name, Href: id, Icon: "i-key", Dot: tone, Count: fmt.Sprintf("%d/%d", l.Used, l.Total)})
		b.add(trPage{ID: id, Icon: "i-key", Title: l.Name, Chip: l.Status, ChipTone: tone, Crumbs: append(crumbs, trLink{Text: "Licenses", Href: licID}), Lead: "Subscription " + l.SKU,
			Blocks: []trBlock{{Kind: "tiles", Tiles: []trTile{{Value: strconv.Itoa(l.Total), Label: "Bought"}, {Value: strconv.Itoa(l.Used), Label: "Assigned"}, {Value: strconv.Itoa(l.Total - l.Used), Label: "Free"},
				{Value: strconv.Itoa(l.Warning), Label: "In warning", Tone: map[bool]string{true: "review"}[l.Warning > 0]}, {Value: strconv.Itoa(l.Suspended), Label: "Suspended", Tone: map[bool]string{true: "blocked"}[l.Suspended > 0]}}}}})
	}
	b.add(trPage{ID: licID, Icon: "i-key", Title: "Licenses", Crumbs: crumbs, Blocks: []trBlock{{Kind: "table", Table: lic}}})

	doms := &trTable{Columns: []string{"Domain", "Verified", "Default", "Sign-in", "Used for"}, Empty: "No domain was read."}
	var domNodes []trNode
	for _, d := range t.Domains {
		ver := trT("Yes")
		dot := "ready"
		if !d.Verified {
			ver, dot = trChip("No", "review"), "review"
		}
		doms.Rows = append(doms.Rows, []trCell{{Text: d.Name, Bold: true}, ver, trT(dxYes(d.Default)), trT(d.Auth), trT(strings.Join(d.Services, ", "))})
		domNodes = append(domNodes, trNode{Text: d.Name, Href: domsID, Icon: "i-net", Dot: dot})
	}
	b.add(trPage{ID: domsID, Icon: "i-net", Title: "Domains", Crumbs: crumbs, Blocks: []trBlock{{Kind: "table", Table: doms}}})

	mbx := &trTable{Columns: []string{"Mailbox", "Type", "Size", "Quota", "Items", "Last activity", "Archive"}, Empty: "No mailbox sizes were read."}
	for _, m := range t.Mailboxes {
		mbx.Rows = append(mbx.Rows, []trCell{{Text: m.Name, Sub: m.UPN}, trT(m.Type), trBytesCell(m.Bytes), trBytesCell(m.QuotaBytes), {Text: strconv.FormatInt(m.Items, 10), Num: true}, trT(m.LastActivity), trT(dxYes(m.Archive))})
	}
	blocks := []trBlock{{Kind: "table", Table: mbx}}
	if t.MailboxReportNote != "" {
		blocks = append([]trBlock{{Kind: "note", Text: t.MailboxReportNote}}, blocks...)
	}
	b.add(trPage{ID: mbxID, Icon: "i-user", Title: "Mailboxes", Crumbs: crumbs, Lead: fmt.Sprintf("%d mailboxes; the largest are listed.", t.MailboxCount), Blocks: blocks})

	b.mail = append(b.mail, trNode{Text: t.Name, Href: tenID, Icon: "i-cloud", Dot: dxDot(bad, warn), Open: true, Children: []trNode{
		{Text: "Findings", Href: findID, Icon: "i-warn", Count: strconv.Itoa(bad + warn)},
		{Text: "Licenses", Href: licID, Icon: "i-key", Count: strconv.Itoa(len(t.Licenses)), Children: licNodes},
		{Text: "Domains", Href: domsID, Icon: "i-net", Count: strconv.Itoa(len(t.Domains)), Children: domNodes},
		{Text: "Mailboxes", Href: mbxID, Icon: "i-user", Count: strconv.Itoa(t.MailboxCount)}}})
	b.nav = append(b.nav, trLink{Text: t.Name, Href: tenID})
}

// dxTreeReport builds the object tree report of one or more reads.
func dxTreeReport(results []dxResult, title, sub, version string) trReport {
	b := &dxTreeBuilder{}
	root := trLink{Text: "Overview", Href: "overview"}
	srcTable := &trTable{Columns: []string{"Source", "Kind", "Read at", "Need attention", "To review"}}
	var allIssues []trIssue
	for i, r := range results {
		p := "s" + strconv.Itoa(i)
		var href string
		switch {
		case r.AD != nil:
			b.addAD(r, p, root)
			href = p + "-domain"
		case r.Exchange != nil:
			b.addExchange(r, p, root)
			href = p + "-org"
		case r.Online != nil:
			b.addOnline(r, p, root)
			href = p + "-tenant"
		default:
			continue
		}
		bad, warn := dxCount(r)
		srcTable.Rows = append(srcTable.Rows, []trCell{{Text: dxTitle(r), Href: href, Bold: true}, trT(dxKindName(r.Kind)), {Text: uiWhen(r.ReadAt), V: r.ReadAt.UTC().Format(time.RFC3339)},
			{Text: strconv.Itoa(bad), Num: true, Chip: map[bool]string{true: "blocked"}[bad > 0]}, {Text: strconv.Itoa(warn), Num: true, Chip: map[bool]string{true: "review"}[warn > 0]}})
		for _, f := range r.Findings {
			if f.Severity == "bad" || f.Severity == "warn" {
				is := dxIssueOf(f)
				is.Title = dxTitle(r) + ": " + is.Title
				allIssues = append(allIssues, is)
			}
		}
	}
	sort.SliceStable(allIssues, func(i, j int) bool { return allIssues[i].Severity == "blocker" && allIssues[j].Severity != "blocker" })
	tiles := []trTile{}
	for _, t := range dxTiles(results) {
		tiles = append(tiles, trTile{Value: t.Value, Label: t.Label, Tone: dxTone2Chip(t.Tone)})
	}
	if len(results) == 0 {
		srcTable.Empty = "No domain, Exchange organization or Microsoft 365 tenant has been read. Read one in Discovery's Directory and Exchange, then write this report again."
	}
	overview := trPage{ID: "overview", Icon: "i-root", Title: "Overview", Lead: "Select any name, figure or tree item to open its page. Back returns to the page before.",
		Blocks: []trBlock{{Kind: "note", Text: "Read-only: nothing in Active Directory, Exchange or Microsoft 365 was changed to write this report."},
			{Kind: "tiles", Tiles: tiles}, {Kind: "table", Title: "What was read", Table: srcTable},
			{Kind: "issues", Title: "Needs attention and to review", Issues: allIssues, Text: "Nothing needs attention."}}}
	b.pages = append([]trPage{overview}, b.pages...)
	rep := trReport{Title: title, Sub: sub, Find: "Find a domain controller, OU, policy, server or database", Start: "overview", Version: version,
		Written: uiWhen(time.Now()), Note: "Read-only report.", Pages: b.pages}
	rep.Nav = append([]trLink{{Text: "Overview", Href: "overview"}}, b.nav...)
	if len(b.dir) > 0 {
		rep.Views = append(rep.Views, trView{ID: "dir", Label: "Directory", Nodes: b.dir})
	}
	if len(b.gp) > 0 {
		rep.Views = append(rep.Views, trView{ID: "gp", Label: "Group Policy", Nodes: b.gp})
	}
	if len(b.mail) > 0 {
		rep.Views = append(rep.Views, trView{ID: "mail", Label: "Exchange", Nodes: b.mail})
	}
	if len(rep.Views) == 0 {
		rep.Views = []trView{{ID: "dir", Label: "Directory", Nodes: []trNode{{Text: "Overview", Href: "overview", Icon: "i-root"}}}}
	}
	return rep
}

// dxTreeReportHTML writes reads as one interactive object tree page.
func dxTreeReportHTML(results []dxResult, title, sub, version string) ([]byte, error) {
	return trReportHTML(dxTreeReport(results, title, sub, version))
}
