package main

// Directory and Exchange in the reports (AGENTS rule 175): the report kind
// "directory" and the as-built report describe every source read in
// Discovery's Directory and Exchange tool, with the same parts as the other
// status reports (statusreports*.go).

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

const srKindDirectory = "directory"

func dxTone(sev string) string {
	switch sev {
	case "bad":
		return srBad
	case "warn":
		return srWarn
	}
	return ""
}

func dxSevText(sev string) string {
	return map[string]string{"bad": "Needs attention", "warn": "Review", "info": "Note"}[sev]
}

func dxYes(b bool) string {
	if b {
		return "Yes"
	}
	return "No"
}

func dxWhenText(s string) string {
	if t, ok := dxParseTime(s); ok {
		return uiWhen(t)
	}
	return ""
}

func dxCell(text string) srCell { return srCell{Text: text} }

// dxLabel is the heading a source's sections sit under.
func dxLabel(r dxResult) string {
	return dxKindName(r.Kind) + ": " + dxTitle(r)
}

func dxFindingsSection(prefix string, r dxResult, group string) srSection {
	t := &srTable{ID: prefix + "-findings", Columns: []string{"", "Area", "What was found", "What to do"}, Weights: []int{12, 12, 40, 36}, Empty: "Nothing needs attention."}
	for _, f := range r.Findings {
		t.Rows = append(t.Rows, srRow{Cells: []srCell{{Text: dxSevText(f.Severity), Tone: dxTone(f.Severity)}, dxCell(f.Area), {Text: f.Say, Sub: f.Evidence}, dxCell(f.Do)}, Tone: "sev:" + f.Severity})
	}
	return srSection{ID: prefix + "-findings", Part: "dx-findings", Title: "Findings", Level: 1, Group: group, Blocks: []srBlock{{Kind: "table", Table: t}}}
}

// dxSections turns one read into report sections.
func dxSections(r dxResult, i int, summary bool) []srSection {
	prefix := "dx" + strconv.Itoa(i)
	group := dxLabel(r)
	var out []srSection
	sec := func(id, title string, blocks ...srBlock) {
		out = append(out, srSection{ID: prefix + "-" + id, Part: "dx-" + id, Title: title, Level: 1, Group: group, Blocks: blocks})
	}
	table := func(id string, cols []string, weights []int, empty string) *srTable {
		return &srTable{ID: prefix + "-" + id, Columns: cols, Weights: weights, Empty: empty}
	}
	if ad := r.AD; ad != nil {
		sec("overview", "Domain", srBlock{Kind: "kv", Pairs: [][2]string{
			{"Domain", ad.Domain + " (" + ad.NetBIOS + ")"}, {"Forest", ad.Forest}, {"Domain level", dxLevelName(ad.DomainLevel)}, {"Forest level", dxLevelName(ad.ForestLevel)},
			{"Schema", dxSchemaName(ad.SchemaVersion)}, {"Recycle Bin", dxYes(ad.RecycleBin)}, {"SYSVOL replication", ad.SYSVOL},
			{"PDC emulator", ad.FSMO["pdc"]}, {"RID master", ad.FSMO["rid"]}, {"Infrastructure master", ad.FSMO["infrastructure"]},
			{"Domain naming master", ad.FSMO["domainNaming"]}, {"Schema master", ad.FSMO["schema"]},
			{"Users (enabled)", fmt.Sprintf("%d of %d", ad.Users.Enabled, ad.Users.Total)}, {"Computers (enabled)", fmt.Sprintf("%d of %d", ad.Computers.Enabled, ad.Computers.Total)},
			{"Read from", ad.ReadFrom}, {"Read as", ad.ReadAs}, {"Read at", uiWhen(r.ReadAt)}}})
		out = append(out, dxFindingsSection(prefix, r, group))
		dcs := table("dcs", []string{"Domain controller", "Windows", "Site", "Global catalog", "Read only", "Replication", "Addresses"}, []int{18, 20, 12, 9, 8, 20, 13}, "No domain controller was found.")
		for _, dc := range ad.DCs {
			repl, tone := "OK", srGood
			fails := 0
			for _, n := range dc.Replication {
				if n.Result != 0 || n.Failures > 0 {
					fails++
				}
			}
			switch {
			case dc.Error != "":
				repl, tone = "Not read", srBad
			case fails > 0:
				repl, tone = fmt.Sprintf("%d failing", fails), srBad
			case len(dc.Replication) == 0:
				repl, tone = "No partners", ""
			}
			dcs.Rows = append(dcs.Rows, srRow{Cells: []srCell{{Text: dc.Name, Sub: dc.DNS, Bold: true}, dxCell(dc.OS), dxCell(dc.Site), dxCell(dxYes(dc.GC)), dxCell(dxYes(dc.RODC)), {Text: repl, Tone: tone}, dxCell(strings.Join(dc.Addresses, ", "))}, Tone: "repl:" + tone})
		}
		sec("dcs", "Domain controllers", srBlock{Kind: "table", Table: dcs})
		if summary {
			return out
		}
		repl := table("repl", []string{"Domain controller", "From", "Partition", "Last success", "Result"}, []int{18, 18, 20, 16, 28}, "No replication partners were read.")
		for _, dc := range ad.DCs {
			for _, n := range dc.Replication {
				tone, res := srGood, "OK"
				if n.Result != 0 || n.Failures > 0 {
					tone, res = srBad, fmt.Sprintf("Error %d, %d failures: %s", n.Result, n.Failures, dxReplErrorText(n.Result))
				}
				repl.Rows = append(repl.Rows, srRow{Cells: []srCell{dxCell(dc.Name), dxCell(n.Partner), dxCell(dxNCName(n.NC, ad)), dxCell(dxWhenText(n.LastSuccess)), {Text: res, Tone: tone}}, Tone: "repl:" + tone})
			}
		}
		sec("repl", "Replication", srBlock{Kind: "table", Table: repl})
		sites := table("sites", []string{"Site", "Subnets", "Domain controllers"}, []int{24, 46, 30}, "No sites were read.")
		for _, s := range ad.Sites {
			sites.Rows = append(sites.Rows, srRow{Cells: []srCell{{Text: s.Name, Bold: true}, dxCell(strings.Join(s.Subnets, ", ")), dxCell(strings.Join(s.DCs, ", "))}})
		}
		links := table("sitelinks", []string{"Site link", "Cost", "Every (minutes)", "Sites"}, []int{24, 10, 14, 52}, "No site links were read.")
		for _, l := range ad.SiteLinks {
			links.Rows = append(links.Rows, srRow{Cells: []srCell{dxCell(l.Name), dxCell(strconv.Itoa(l.Cost)), dxCell(strconv.Itoa(l.Interval)), dxCell(strings.Join(l.Sites, ", "))}})
		}
		sec("sites", "Sites and site links", srBlock{Kind: "table", Table: sites}, srBlock{Kind: "table", Table: links})
		p := ad.PasswordPolicy
		sec("policy", "Password and lockout policy", srBlock{Kind: "kv", Pairs: [][2]string{
			{"Minimum length", strconv.Itoa(p.MinLength)}, {"Maximum age (days)", strconv.Itoa(p.MaxAgeDays)}, {"Remembered passwords", strconv.Itoa(p.History)},
			{"Complexity required", dxYes(p.Complexity)}, {"Lockout after", strconv.Itoa(p.LockoutThreshold) + " wrong passwords"}, {"Locked for (minutes)", strconv.Itoa(p.LockoutMinutes)},
			{"Fine-grained policies", strconv.Itoa(ad.FineGrainedPolicies)}, {"Computers a user may join", strconv.Itoa(ad.MachineAccountQuota)},
			{"krbtgt password set", dxWhenText(ad.KrbtgtPasswordSet)}}})
		admins := table("admins", []string{"Group", "Account", "Name", "Enabled", "Last sign-in", "Password set"}, []int{18, 18, 22, 8, 17, 17}, "No members were read.")
		for _, a := range ad.Admins {
			tone := ""
			if !a.Enabled {
				tone = srWarn
			}
			admins.Rows = append(admins.Rows, srRow{Cells: []srCell{dxCell(a.Group), {Text: a.Account, Bold: true}, dxCell(a.Name), {Text: dxYes(a.Enabled), Tone: tone}, dxCell(dxWhenText(a.LastLogon)), dxCell(dxWhenText(a.PasswordSet))}})
		}
		sec("admins", "Administrators", srBlock{Kind: "table", Table: admins})
		gpos := table("gpos", []string{"Group Policy object", "Linked to", "Changed", "Settings off"}, []int{30, 40, 16, 14}, "No Group Policy objects were read.")
		for _, g := range ad.GPOs {
			off := map[int]string{0: "", 1: "User", 2: "Computer", 3: "All"}[g.Flags]
			linked := strings.Join(g.Links, "; ")
			tone := ""
			if linked == "" {
				linked, tone = "Not linked", srWarn
			}
			gpos.Rows = append(gpos.Rows, srRow{Cells: []srCell{{Text: g.Name, Sub: g.ID, Bold: true}, {Text: linked, Tone: tone}, dxCell(dxWhenText(g.Changed)), dxCell(off)}})
		}
		sec("gpos", "Group Policy", srBlock{Kind: "table", Table: gpos})
		ous := table("ous", []string{"Organizational unit", "Policies linked", "Inheritance blocked"}, []int{70, 15, 15}, "No organizational units were read.")
		for _, o := range ad.OUs {
			ous.Rows = append(ous.Rows, srRow{Cells: []srCell{{Text: o.Name, Sub: o.DN}, dxCell(strconv.Itoa(o.Links)), dxCell(dxYes(o.Blocked))}})
		}
		sec("ous", fmt.Sprintf("Organizational units (%d)", ad.OUCount), srBlock{Kind: "table", Table: ous})
		trusts := table("trusts", []string{"Trust", "Direction", "Type", "Changed"}, []int{34, 22, 22, 22}, "This domain has no trusts.")
		for _, t := range ad.Trusts {
			dir := map[int]string{1: "Incoming", 2: "Outgoing", 3: "Both ways"}[t.Direction]
			typ := map[int]string{1: "Windows NT", 2: "Active Directory", 3: "Kerberos realm"}[t.Type]
			if t.Attributes&8 != 0 {
				typ = "Forest"
			}
			trusts.Rows = append(trusts.Rows, srRow{Cells: []srCell{dxCell(t.Name), dxCell(dir), dxCell(typ), dxCell(dxWhenText(t.Changed))}})
		}
		zones := table("zones", []string{"DNS zone", "Stored in", "Reverse"}, []int{50, 30, 20}, "No directory-stored DNS zones were read.")
		for _, z := range ad.DNSZones {
			zones.Rows = append(zones.Rows, srRow{Cells: []srCell{dxCell(z.Name), dxCell(z.Partition), dxCell(dxYes(z.Reverse))}})
		}
		dhcp := "None authorized"
		if len(ad.DHCPServers) > 0 {
			dhcp = strings.Join(ad.DHCPServers, ", ")
		}
		sec("trusts", "Trusts, DNS and DHCP", srBlock{Kind: "table", Table: trusts}, srBlock{Kind: "table", Table: zones}, srBlock{Kind: "kv", Pairs: [][2]string{{"Authorized DHCP servers", dhcp}}})
		os := table("os", []string{"Windows", "Computers"}, []int{70, 30}, "")
		keys := make([]string, 0, len(ad.Computers.ByOS))
		for k := range ad.Computers.ByOS {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return ad.Computers.ByOS[keys[i]] > ad.Computers.ByOS[keys[j]] })
		for _, k := range keys {
			os.Rows = append(os.Rows, srRow{Cells: []srCell{dxCell(k), dxCell(strconv.Itoa(ad.Computers.ByOS[k]))}})
		}
		stale := table("stale", []string{"Account", "Kind", "Last sign-in"}, []int{50, 25, 25}, "No account is stale.")
		for _, u := range ad.StaleUsers {
			stale.Rows = append(stale.Rows, srRow{Cells: []srCell{{Text: u.Account, Sub: u.Name}, dxCell("User"), dxCell(dxWhenText(u.LastLogon))}})
		}
		for _, c := range ad.StaleComputers {
			stale.Rows = append(stale.Rows, srRow{Cells: []srCell{{Text: c.Name, Sub: c.OS}, dxCell("Computer"), dxCell(dxWhenText(c.LastLogon))}})
		}
		u := ad.Users
		sec("accounts", "Users and computers", srBlock{Kind: "kv", Pairs: [][2]string{
			{"Users", strconv.Itoa(u.Total)}, {"Enabled", strconv.Itoa(u.Enabled)}, {"Disabled", strconv.Itoa(u.Disabled)}, {"Not signed in for 90 days", strconv.Itoa(u.Stale)},
			{"Never signed in", strconv.Itoa(u.NeverSignedIn)}, {"Password never expires", strconv.Itoa(u.PasswordNeverExpires)}, {"Locked out", strconv.Itoa(u.Locked)},
			{"Computers", strconv.Itoa(ad.Computers.Total)}, {"Servers", strconv.Itoa(ad.Computers.Servers)}, {"Computers not signed in for 90 days", strconv.Itoa(ad.Computers.Stale)}}},
			srBlock{Kind: "table", Table: os}, srBlock{Kind: "table", Table: stale})
		if ad.ExchangeOrg != "" {
			ex := table("exchange", []string{"Exchange server", "Version"}, []int{50, 50}, "")
			for _, x := range ad.ExchangeServers {
				name, _ := dxExchangeVersion(x.Version)
				ex.Rows = append(ex.Rows, srRow{Cells: []srCell{{Text: x.Name, Sub: x.FQDN}, {Text: name, Sub: x.Version}}})
			}
			sec("exchange", "Exchange organization "+ad.ExchangeOrg, srBlock{Kind: "table", Table: ex})
		}
	}
	if ex := r.Exchange; ex != nil {
		sec("overview", "Exchange organization", srBlock{Kind: "kv", Pairs: [][2]string{
			{"Organization", ex.Organization}, {"Servers", strconv.Itoa(len(ex.Servers))}, {"Databases", strconv.Itoa(len(ex.Databases))},
			{"Mailboxes", strconv.Itoa(ex.MailboxCount)}, {"Mailbox data", dxBytes(ex.MailboxBytes)}, {"Read from", ex.Server}, {"Read as", ex.ReadAs}, {"Read at", uiWhen(r.ReadAt)}}})
		out = append(out, dxFindingsSection(prefix, r, group))
		servers := table("servers", []string{"Server", "Version", "Roles", "Site"}, []int{24, 34, 20, 22}, "No Exchange server was read.")
		for _, s := range ex.Servers {
			name, ok := dxExchangeVersion(s.Version)
			tone := ""
			if !ok {
				tone = srWarn
			}
			servers.Rows = append(servers.Rows, srRow{Cells: []srCell{{Text: s.Name, Sub: s.FQDN, Bold: true}, {Text: name, Sub: s.Version, Tone: tone}, dxCell(s.Roles), dxCell(s.Site)}})
		}
		sec("servers", "Servers", srBlock{Kind: "table", Table: servers})
		dbs := table("dbs", []string{"Database", "Server", "Mounted", "Size", "Mailboxes", "Last backup", "Copies in"}, []int{18, 14, 9, 12, 10, 20, 17}, "No database was read.")
		for _, d := range ex.Databases {
			last := dxWhenText(d.LastFullBackup)
			if last == "" {
				last = "Never"
			}
			tone := ""
			if !d.Mounted {
				tone = srBad
			}
			dbs.Rows = append(dbs.Rows, srRow{Cells: []srCell{{Text: d.Name, Sub: d.EdbPath, Bold: true}, dxCell(d.Server), {Text: dxYes(d.Mounted), Tone: tone}, {Text: dxBytes(d.SizeBytes), Sub: "Free inside: " + dxBytes(d.WhitespaceBytes)}, dxCell(strconv.Itoa(d.Mailboxes)), dxCell(last), dxCell(d.DAG)}})
		}
		sec("dbs", "Databases", srBlock{Kind: "table", Table: dbs})
		if summary {
			return out
		}
		if len(ex.DAGs) > 0 {
			dags := table("dags", []string{"Availability group", "Servers", "Witness"}, []int{25, 50, 25}, "")
			for _, d := range ex.DAGs {
				dags.Rows = append(dags.Rows, srRow{Cells: []srCell{dxCell(d.Name), dxCell(strings.Join(d.Servers, ", ")), dxCell(d.Witness)}})
			}
			sec("dags", "Database availability groups", srBlock{Kind: "table", Table: dags})
		}
		types := make([]string, 0, len(ex.MailboxTypes))
		for k := range ex.MailboxTypes {
			types = append(types, k)
		}
		sort.Strings(types)
		pairs := [][2]string{}
		for _, k := range types {
			pairs = append(pairs, [2]string{k, strconv.Itoa(ex.MailboxTypes[k])})
		}
		mbx := table("mailboxes", []string{"Mailbox", "Type", "Size", "Items", "Last sign-in", "Database"}, []int{30, 14, 12, 10, 16, 18}, "No mailbox sizes were read.")
		for _, m := range ex.Mailboxes {
			mbx.Rows = append(mbx.Rows, srRow{Cells: []srCell{{Text: m.Name, Sub: m.Primary}, dxCell(m.Type), dxCell(dxBytes(m.Bytes)), dxCell(strconv.FormatInt(m.Items, 10)), dxCell(dxWhenText(m.LastLogon)), dxCell(m.Database)}})
		}
		sec("mailboxes", "Mailboxes (largest first)", srBlock{Kind: "kv", Pairs: pairs}, srBlock{Kind: "table", Table: mbx})
		send := table("send", []string{"Send connector", "Address spaces", "Smart hosts", "Enabled"}, []int{24, 30, 30, 16}, "No send connector was read.")
		for _, c := range ex.SendConnectors {
			send.Rows = append(send.Rows, srRow{Cells: []srCell{dxCell(c.Name), dxCell(strings.Join(c.AddressSpaces, ", ")), dxCell(strings.Join(c.SmartHosts, ", ")), dxCell(dxYes(c.Enabled))}})
		}
		recv := table("receive", []string{"Receive connector", "Server", "Listens on", "Accepts from", "Permissions"}, []int{22, 14, 18, 22, 24}, "No receive connector was read.")
		for _, c := range ex.ReceiveConnectors {
			recv.Rows = append(recv.Rows, srRow{Cells: []srCell{dxCell(c.Name), dxCell(c.Server), dxCell(strings.Join(c.Bindings, ", ")), dxCell(strings.Join(c.RemoteRanges, ", ")), dxCell(c.Permissions)}})
		}
		acc := table("accepted", []string{"Accepted domain", "Type", "Default"}, []int{50, 30, 20}, "")
		for _, d := range ex.AcceptedDomains {
			acc.Rows = append(acc.Rows, srRow{Cells: []srCell{dxCell(d.Name), dxCell(d.Type), dxCell(dxYes(d.Default))}})
		}
		sec("mailflow", "Mail flow", srBlock{Kind: "table", Table: acc}, srBlock{Kind: "table", Table: send}, srBlock{Kind: "table", Table: recv})
		certs := table("certs", []string{"Certificate", "Server", "Used for", "Expires", "Names"}, []int{22, 14, 16, 16, 32}, "No certificate was read.")
		for _, c := range ex.Certificates {
			tone := ""
			if t, ok := dxParseTime(c.NotAfter); ok && c.Services != "" && c.Services != "None" {
				if t.Before(r.ReadAt) {
					tone = srBad
				} else if t.Sub(r.ReadAt) < 30*24*time.Hour {
					tone = srWarn
				}
			}
			certs.Rows = append(certs.Rows, srRow{Cells: []srCell{{Text: dxCertName(c), Sub: c.Thumbprint}, dxCell(c.Server), dxCell(c.Services), {Text: dxWhenText(c.NotAfter), Tone: tone}, dxCell(strings.Join(c.Domains, ", "))}})
		}
		sec("certs", "Certificates", srBlock{Kind: "table", Table: certs})
		urls := table("urls", []string{"Service", "Server", "Inside address", "Outside address"}, []int{14, 14, 36, 36}, "No addresses were read.")
		for _, u := range ex.URLs {
			urls.Rows = append(urls.Rows, srRow{Cells: []srCell{dxCell(u.Kind), dxCell(u.Server), dxCell(u.Internal), dxCell(u.External)}})
		}
		sec("urls", "Client addresses", srBlock{Kind: "table", Table: urls})
		if h := ex.Hybrid; h != nil {
			sec("hybrid", "Hybrid with Exchange Online", srBlock{Kind: "kv", Pairs: [][2]string{{"Domains", strings.Join(h.Domains, ", ")}, {"Features", strings.Join(h.Features, ", ")}, {"On-premises smart host", h.OnPremisesSmartHost}}})
		}
	}
	if t := r.Online; t != nil {
		sync := "Off"
		if t.SyncEnabled {
			sync = "On, last " + dxWhenText(t.LastSync)
		}
		sec("overview", "Microsoft 365 tenant", srBlock{Kind: "kv", Pairs: [][2]string{
			{"Tenant", t.Name}, {"Default domain", t.DefaultDomain}, {"Tenant ID", t.ID}, {"Directory sync", sync},
			{"Users", fmt.Sprintf("%d (%d members, %d guests, %d disabled)", t.UserCount, t.MemberCount, t.GuestCount, t.DisabledCount)},
			{"Licensed users", strconv.Itoa(t.LicensedUsers)}, {"Mailboxes", strconv.Itoa(t.MailboxCount)}, {"Mailbox data", dxBytes(t.MailboxBytes)},
			{"Read as", t.ReadAs}, {"Read at", uiWhen(r.ReadAt)}}})
		out = append(out, dxFindingsSection(prefix, r, group))
		lic := table("licenses", []string{"License", "Bought", "Assigned", "Free", "State"}, []int{40, 14, 14, 14, 18}, "The tenant has no subscriptions.")
		for _, l := range t.Licenses {
			tone := ""
			if l.Used > l.Total && l.Total > 0 || l.Suspended > 0 {
				tone = srBad
			} else if l.Warning > 0 {
				tone = srWarn
			}
			lic.Rows = append(lic.Rows, srRow{Cells: []srCell{{Text: l.Name, Sub: l.SKU, Bold: true}, dxCell(strconv.Itoa(l.Total)), dxCell(strconv.Itoa(l.Used)), dxCell(strconv.Itoa(l.Total - l.Used)), {Text: l.Status, Tone: tone}}})
		}
		sec("licenses", "Licenses", srBlock{Kind: "table", Table: lic})
		if summary {
			return out
		}
		doms := table("domains", []string{"Domain", "Verified", "Default", "Sign-in", "Used for"}, []int{30, 10, 10, 14, 36}, "")
		for _, d := range t.Domains {
			doms.Rows = append(doms.Rows, srRow{Cells: []srCell{dxCell(d.Name), dxCell(dxYes(d.Verified)), dxCell(dxYes(d.Default)), dxCell(d.Auth), dxCell(strings.Join(d.Services, ", "))}})
		}
		sec("domains", "Domains", srBlock{Kind: "table", Table: doms})
		gp := [][2]string{}
		for _, k := range []string{"Microsoft 365", "Distribution", "Mail-enabled security", "Security"} {
			gp = append(gp, [2]string{k, strconv.Itoa(t.Groups[k])})
		}
		sec("groups", "Groups", srBlock{Kind: "kv", Pairs: gp})
		mbx := table("mailboxes", []string{"Mailbox", "Type", "Size", "Items", "Last activity", "Archive"}, []int{32, 14, 14, 12, 16, 12}, "No mailbox sizes were read.")
		for _, m := range t.Mailboxes {
			mbx.Rows = append(mbx.Rows, srRow{Cells: []srCell{{Text: m.Name, Sub: m.UPN}, dxCell(m.Type), dxCell(dxBytes(m.Bytes)), dxCell(strconv.FormatInt(m.Items, 10)), dxCell(m.LastActivity), dxCell(dxYes(m.Archive))}})
		}
		blocks := []srBlock{{Kind: "table", Table: mbx}}
		if t.MailboxReportNote != "" {
			blocks = append([]srBlock{{Kind: "note", Text: t.MailboxReportNote}}, blocks...)
		}
		sec("mailboxes", "Mailboxes (largest first)", blocks...)
	}
	return out
}

// dxTiles counts sources and findings.
func dxTiles(results []dxResult) []srTile {
	bad, warn := 0, 0
	kinds := map[string]int{}
	for _, r := range results {
		kinds[r.Kind]++
		for _, f := range r.Findings {
			switch f.Severity {
			case "bad":
				bad++
			case "warn":
				warn++
			}
		}
	}
	tiles := []srTile{}
	for _, k := range []string{dxKindAD, dxKindExchange, dxKindOnline} {
		if kinds[k] > 0 {
			tiles = append(tiles, srTile{Value: strconv.Itoa(kinds[k]), Label: dxKindName(k)})
		}
	}
	tiles = append(tiles, srTile{Value: strconv.Itoa(bad), Label: "Need attention", Tone: srBad}, srTile{Value: strconv.Itoa(warn), Label: "To review", Tone: srWarn})
	return tiles
}

func srBuildDirectory(doc *srDoc, s *srScope) {
	doc.Facts = doc.Facts[:len(doc.Facts)-1]
	if len(s.in.Directory) == 0 {
		doc.Sections = []srSection{{ID: "none", Title: "Nothing read yet", Level: 1, Blocks: []srBlock{{Kind: "note", Text: "No domain, Exchange organization or Microsoft 365 tenant has been read. Read one in Discovery's Directory and Exchange, then write this report again."}}}}
		return
	}
	doc.Tiles = dxTiles(s.in.Directory)
	summary := s.in.Options.Detail == "summary"
	for i, r := range s.in.Directory {
		doc.Sections = append(doc.Sections, dxSections(r, i, summary)...)
	}
}

// dxAsBuiltSections adds a short directory and mail part to the as-built
// report.
func dxAsBuiltSections(in srInput) []srSection {
	var out []srSection
	for i, r := range in.Directory {
		out = append(out, dxSections(r, 100+i, true)...)
	}
	return out
}

// dxReportHTML writes one read as an interactive web page.
func dxReportHTML(r dxResult, version string) ([]byte, error) {
	doc := srDoc{Kind: srKindDirectory, Title: dxKindName(r.Kind), Subtitle: dxTitle(r), Generated: time.Now(), Generator: vmReportGeneratorLine,
		Facts: [][2]string{{"Report", dxKindName(r.Kind)}, {"Covers", dxTitle(r)}, {"Read at", uiWhen(r.ReadAt)}, {"Written", uiWhen(time.Now())}},
		Tiles: dxTiles([]dxResult{r}), Sections: dxSections(r, 0, false)}
	srTidy(&doc)
	return srReportHTML(doc, version)
}
