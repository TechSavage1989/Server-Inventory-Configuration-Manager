package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// dxTreeSample is a domain, an Exchange organization and a tenant read
// together, with every kind of object the tree report links to.
func dxTreeSample(t *testing.T) []dxResult {
	t.Helper()
	var ad dxAD
	if err := json.Unmarshal([]byte(dxSampleAD), &ad); err != nil {
		t.Fatal(err)
	}
	ad.DomainDN = "DC=corp,DC=example,DC=com"
	ad.Sites = []dxSite{{Name: "HQ", Subnets: []string{"10.0.0.0/24"}, DCs: []string{"DC01", "DC02"}}, {Name: "Branch"}}
	ad.SiteLinks = []dxSiteLink{{Name: "DEFAULTIPSITELINK", Cost: 100, Interval: 180, Sites: []string{"HQ", "Branch"}}}
	ad.OUs = []dxOU{{DN: "OU=Servers,DC=corp,DC=example,DC=com", Name: "Servers", Links: 1},
		{DN: "OU=SQL,OU=Servers,DC=corp,DC=example,DC=com", Name: "SQL", Links: 1, Blocked: true},
		{DN: "OU=Staff <All>,DC=corp,DC=example,DC=com", Name: "Staff <All>"}}
	ad.OUCount = len(ad.OUs)
	ad.GPOs = []dxGPO{{ID: "{31B2F340-016D-11D2-945F-00C04FB984F9}", Name: "Default Domain Policy", Links: []string{"DC=corp,DC=example,DC=com"}},
		{ID: "{AAAA0000-0000-0000-0000-000000000001}", Name: "Server hardening", Links: []string{"OU=Servers,DC=corp,DC=example,DC=com", "Site HQ"}},
		{ID: "{AAAA0000-0000-0000-0000-000000000002}", Name: "SQL settings", Links: []string{"OU=SQL,OU=Servers,DC=corp,DC=example,DC=com"}},
		{ID: "{AAAA0000-0000-0000-0000-000000000003}", Name: "Old <script>alert(1)</script> policy"}}
	ad.Admins = []dxAdmin{{Group: "Domain Admins", Account: "admin1", Enabled: true}}
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	r1 := dxResult{Kind: dxKindAD, ReadAt: now, AD: &ad}
	r1.Findings = dxFindings(r1, now)
	ex := &dxExchange{Organization: "Example Org", Server: "ex01.corp.example.com",
		Servers:           []dxExServer{{Name: "EX01", FQDN: "ex01.corp.example.com", Version: "Version 15.2 (Build 1544.4)", Roles: "Mailbox"}},
		Databases:         []dxDatabase{{Name: "DB01", Server: "EX01", Mounted: true, Mailboxes: 2, DAG: "DAG1"}, {Name: "DB02", Server: "EX01"}},
		DAGs:              []dxDAG{{Name: "DAG1", Servers: []string{"EX01"}}},
		Mailboxes:         []dxMailbox{{Name: "Ann", Database: "DB01", Bytes: 1 << 30}},
		SendConnectors:    []dxSendConnector{{Name: "Internet", AddressSpaces: []string{"*"}, Sources: []string{"EX01"}, Enabled: true}},
		ReceiveConnectors: []dxReceiveConnector{{Name: "Default EX01", Server: "EX01", Enabled: true}},
		MailboxCount:      2}
	r2 := dxResult{Kind: dxKindExchange, ReadAt: now, Exchange: ex}
	r2.Findings = dxFindings(r2, now)
	tn := &dxTenant{Name: "Example Ltd", DefaultDomain: "example.com", Domains: []dxTenantDomain{{Name: "example.com", Verified: true, Default: true}},
		Licenses: []dxLicense{{SKU: "O365_BUSINESS_PREMIUM", Name: "Microsoft 365 Business Premium", Total: 10, Used: 12, Status: "Enabled"}}, Groups: map[string]int{}}
	r3 := dxResult{Kind: dxKindOnline, ReadAt: now, Online: tn}
	r3.Findings = dxTenantFindings(tn, now)
	return []dxResult{r1, r2, r3}
}

func TestDirectoryTreeReportLinksEveryObject(t *testing.T) {
	results := dxTreeSample(t)
	page, err := dxTreeReportHTML(results, "Active Directory and Exchange", "Example", "9.9.9")
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	// One script, the Discovery report's own, allowed only by its hash.
	if strings.Count(html, "<script") != 1 || !strings.Contains(html, vmReportScript) {
		t.Fatal("the report must carry exactly the Discovery report's script")
	}
	if !strings.Contains(html, "script-src '"+strings.ReplaceAll(vmReportScriptHash, "+", "&#43;")+"'") || strings.Contains(html, "script-src 'unsafe") || strings.Contains(html, "'unsafe-eval'") {
		t.Fatal("the CSP must allow only the script's hash")
	}
	if regexp.MustCompile(`(?i)(src|href)="(https?:)?//`).MatchString(html) || strings.Contains(html, "url(") {
		t.Fatal("the report must make no request")
	}
	if strings.Contains(html, "<script>alert(1)") || strings.Contains(html, "Staff <All>") {
		t.Fatal("names were not escaped")
	}
	ids := map[string]bool{}
	for _, m := range regexp.MustCompile(` id="([^"]+)"`).FindAllStringSubmatch(html, -1) {
		if ids[m[1]] {
			t.Errorf("id %s is used twice", m[1])
		}
		ids[m[1]] = true
	}
	for _, m := range regexp.MustCompile(`href="#([^"]*)"`).FindAllStringSubmatch(html, -1) {
		if !ids[m[1]] {
			t.Errorf("link to #%s goes nowhere", m[1])
		}
	}
	rep := dxTreeReport(results, "t", "s", "v")
	find := func(title string) *trPage {
		for i := range rep.Pages {
			if rep.Pages[i].Title == title {
				return &rep.Pages[i]
			}
		}
		t.Fatalf("no page %q", title)
		return nil
	}
	links := func(p *trPage) string {
		b, _ := json.Marshal(p)
		return string(b)
	}
	// A policy's page links to the OU and site it is linked to, and the OU back.
	gpo, ou, sql, site := find("Server hardening"), find("Servers"), find("SQL"), find("HQ")
	if !strings.Contains(links(gpo), ou.ID) || !strings.Contains(links(gpo), site.ID) {
		t.Errorf("the policy does not link to its OU and site: %s", links(gpo))
	}
	if !strings.Contains(links(ou), gpo.ID) || !strings.Contains(links(ou), sql.ID) || !strings.Contains(links(site), gpo.ID) {
		t.Error("the OU or site does not link back to its policy and child OU")
	}
	if !strings.Contains(links(sql), ou.ID) {
		t.Error("a nested OU's path does not name its parent")
	}
	// DC01's replication partner links to DC02's page; DC02 is in site HQ.
	if dc1, dc2 := find("DC01"), find("DC02"); !strings.Contains(links(dc1), dc2.ID) || !strings.Contains(links(dc2), site.ID) {
		t.Error("domain controller pages are not linked")
	}
	// Group Policy view lists the unlinked policy; Exchange view holds the org and tenant.
	var views []string
	for _, v := range rep.Views {
		views = append(views, v.ID)
	}
	if strings.Join(views, ",") != "dir,gp,mail" {
		t.Fatalf("views: %v", views)
	}
	gp, _ := json.Marshal(rep.Views[1])
	if !strings.Contains(string(gp), "Not linked") || !strings.Contains(string(gp), `Old \u003cscript`) {
		t.Errorf("the Group Policy view has no Not linked branch: %s", gp)
	}
	db, srv, dag := find("DB01"), find("EX01"), find("DAG1")
	if !strings.Contains(links(db), srv.ID) || !strings.Contains(links(srv), db.ID) || !strings.Contains(links(dag), db.ID) {
		t.Error("Exchange database, server and availability group pages are not linked")
	}
	find("Microsoft 365 Business Premium")
	if !strings.Contains(html, `data-start="overview"`) || !strings.Contains(html, `data-view="dir"`) {
		t.Error("the page does not open at the overview in the Directory view")
	}
}

func TestDirectoryTreeReportOfNothingStillOpens(t *testing.T) {
	page, err := dxTreeReportHTML(nil, "t", "s", "v")
	if err != nil || !strings.Contains(string(page), "No domain, Exchange organization") {
		t.Fatalf("empty report: %v", err)
	}
}

// Each source's Write report writes the web page, Word and PDF of that one
// read (2026-12-06, owner: "write report is not working"; "must be able to
// export fully interactive html and pdf reports as well as word reports in
// all cases").
func TestDirectoryReportWritesWebPageWordAndPDFOfOneSource(t *testing.T) {
	for _, res := range dxTreeSample(t) {
		dir := t.TempDir()
		in := srInput{Now: time.Now(), Version: "9.9.9", Directory: []dxResult{res}}
		in.Options.Title = dxTitle(res)
		files, err := writeStatusReports(dir, []string{srKindDirectory}, []string{srFormatHTML, srFormatDocx, srFormatPDF}, in)
		if err != nil || len(files) != 3 {
			t.Fatalf("%s: %d files, %v", dxTitle(res), len(files), err)
		}
		for _, f := range files {
			if !strings.HasPrefix(f.Name, "Directory-") {
				t.Fatalf("file name %q should start with Directory-", f.Name)
			}
			data, err := os.ReadFile(f.Path)
			if err != nil || len(data) < 500 {
				t.Fatalf("%s: %d bytes, %v", f.Name, len(data), err)
			}
			if f.Format == srFormatHTML && !strings.Contains(string(data), vmReportScript) {
				t.Fatalf("%s is not the interactive tree report", f.Name)
			}
			if f.Format == srFormatDocx && !strings.Contains(string(data), "word/document.xml") {
				t.Fatalf("%s is not a Word file", f.Name)
			}
			if f.Format == srFormatPDF && !strings.HasPrefix(string(data), "%PDF") {
				t.Fatalf("%s is not a PDF", f.Name)
			}
		}
	}
}
