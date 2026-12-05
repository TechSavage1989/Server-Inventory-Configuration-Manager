package main

// Exchange Online and Microsoft 365 through Microsoft Graph (AGENTS rule 175).
// The operator signs in through Microsoft's own sign-in page in the default
// browser (authorization code with PKCE on a loopback address, the same flow
// alerts use); the application asks only for read permissions and keeps the
// tokens in memory until Forget or exit. Nothing in the tenant is changed.

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// Microsoft Graph Command Line Tools, Microsoft's own public client for
	// delegated Graph access; an organization may use its own registration.
	dxGraphDefaultClient = "14d82eec-204b-4c2f-b7e8-296a70dab67e"
	dxGraphScope         = "https://graph.microsoft.com/Organization.Read.All https://graph.microsoft.com/Directory.Read.All https://graph.microsoft.com/Reports.Read.All offline_access"
	dxGraphUserLimit     = 20000
	dxGraphMailboxRows   = 50000
	dxGraphMailboxKeep   = 2000
	dxGraphSignInTimeout = 5 * time.Minute
)

type dxTenantDomain struct {
	Name     string   `json:"name"`
	Verified bool     `json:"verified"`
	Default  bool     `json:"default"`
	Auth     string   `json:"auth"`
	Services []string `json:"services"`
}

type dxLicense struct {
	SKU       string `json:"sku"`
	Name      string `json:"name"`
	Total     int    `json:"total"`
	Used      int    `json:"used"`
	Warning   int    `json:"warning"`
	Suspended int    `json:"suspended"`
	Status    string `json:"status"`
}

type dxOnlineMailbox struct {
	UPN          string `json:"upn"`
	Name         string `json:"name"`
	Type         string `json:"type"`
	Bytes        int64  `json:"bytes"`
	Items        int64  `json:"items"`
	LastActivity string `json:"lastActivity"`
	QuotaBytes   int64  `json:"quotaBytes"`
	Archive      bool   `json:"archive"`
}

// dxTenant is one Microsoft 365 tenant as Graph reported it.
type dxTenant struct {
	ID                string            `json:"id"`
	Name              string            `json:"name"`
	DefaultDomain     string            `json:"defaultDomain"`
	Country           string            `json:"country"`
	Created           string            `json:"created"`
	ReadAs            string            `json:"readAs"`
	SyncEnabled       bool              `json:"syncEnabled"`
	LastSync          string            `json:"lastSync"`
	Domains           []dxTenantDomain  `json:"domains"`
	Licenses          []dxLicense       `json:"licenses"`
	UserCount         int               `json:"userCount"`
	UserLimitHit      bool              `json:"userLimitHit"`
	MemberCount       int               `json:"memberCount"`
	GuestCount        int               `json:"guestCount"`
	DisabledCount     int               `json:"disabledCount"`
	SyncedUsers       int               `json:"syncedUsers"`
	LicensedUsers     int               `json:"licensedUsers"`
	LicensedDisabled  int               `json:"licensedDisabled"`
	Groups            map[string]int    `json:"groups"`
	MailboxCount      int               `json:"mailboxCount"`
	MailboxBytes      int64             `json:"mailboxBytes"`
	MailboxTypes      map[string]int    `json:"mailboxTypes"`
	NearQuota         int               `json:"nearQuota"`
	Mailboxes         []dxOnlineMailbox `json:"mailboxes"`
	ConcealedNames    bool              `json:"concealedNames"`
	MailboxReportNote string            `json:"mailboxReportNote,omitempty"`
}

var dxSKUNames = map[string]string{
	"O365_BUSINESS_ESSENTIALS": "Microsoft 365 Business Basic", "O365_BUSINESS_PREMIUM": "Microsoft 365 Business Standard",
	"SPB": "Microsoft 365 Business Premium", "SMB_BUSINESS": "Microsoft 365 Apps for business",
	"ENTERPRISEPACK": "Office 365 E3", "ENTERPRISEPREMIUM": "Office 365 E5", "STANDARDPACK": "Office 365 E1",
	"SPE_E3": "Microsoft 365 E3", "SPE_E5": "Microsoft 365 E5", "SPE_F1": "Microsoft 365 F3",
	"EXCHANGESTANDARD": "Exchange Online (Plan 1)", "EXCHANGEENTERPRISE": "Exchange Online (Plan 2)",
	"EXCHANGEARCHIVE_ADDON": "Exchange Online Archiving", "EXCHANGEDESKLESS": "Exchange Online Kiosk",
	"AAD_PREMIUM": "Microsoft Entra ID P1", "AAD_PREMIUM_P2": "Microsoft Entra ID P2", "EMS": "Enterprise Mobility + Security E3",
	"FLOW_FREE": "Power Automate Free", "POWER_BI_STANDARD": "Power BI (free)", "POWER_BI_PRO": "Power BI Pro",
	"TEAMS_EXPLORATORY": "Microsoft Teams Exploratory", "PROJECTPROFESSIONAL": "Project Plan 3", "VISIOCLIENT": "Visio Plan 2",
	"DEVELOPERPACK_E5": "Microsoft 365 E5 Developer", "WINDOWS_STORE": "Windows Store for Business",
}

func dxSKUName(sku string) string {
	if n, ok := dxSKUNames[strings.ToUpper(sku)]; ok {
		return n
	}
	return sku
}

// --------------------------------------------------------------- client ----

type dxGraphSession struct {
	tenant, clientID string
	token            alToken
	user             string
	state            string // waiting, signed
	url              string
	cancel           context.CancelFunc
}

type dxGraph struct {
	mu       sync.Mutex
	http     *http.Client
	base     string // https://graph.microsoft.com
	login    string // https://login.microsoftonline.com
	sessions map[string]*dxGraphSession
	now      func() time.Time
}

func newDXGraph() *dxGraph {
	return &dxGraph{http: &http.Client{Timeout: 2 * time.Minute}, base: "https://graph.microsoft.com", login: "https://login.microsoftonline.com",
		sessions: map[string]*dxGraphSession{}, now: time.Now}
}

func (g *dxGraph) provider(tenant string) alOAuthProvider {
	if tenant == "" {
		tenant = "organizations"
	}
	t := url.PathEscape(tenant)
	return alOAuthProvider{AuthURL: g.login + "/" + t + "/oauth2/v2.0/authorize", TokenURL: g.login + "/" + t + "/oauth2/v2.0/token",
		Scope: dxGraphScope, RedirectHost: "localhost"}
}

func (g *dxGraph) status(id string) (signedIn bool, signInURL string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	s := g.sessions[id]
	if s == nil {
		return false, ""
	}
	if s.state == "waiting" {
		return false, s.url
	}
	return s.state == "signed", ""
}

func (g *dxGraph) forget(id string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if s := g.sessions[id]; s != nil {
		if s.cancel != nil {
			s.cancel()
		}
		delete(g.sessions, id)
	}
}

func (g *dxGraph) cancelSignIn(id string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if s := g.sessions[id]; s != nil && s.state == "waiting" {
		s.cancel()
		delete(g.sessions, id)
		return true
	}
	return false
}

// SignIn opens Microsoft's sign-in page and calls done once a token arrives
// (or the sign-in fails). It returns the sign-in address.
func (g *dxGraph) SignIn(id, tenant, clientID string, open func(string) error, done func(error)) (string, error) {
	if clientID == "" {
		clientID = dxGraphDefaultClient
	}
	p := g.provider(tenant)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", errors.New("A loopback port for the sign-in could not be opened: " + err.Error())
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listeners := []net.Listener{listener}
	if l6, err := net.Listen("tcp", "[::1]:"+strconv.Itoa(port)); err == nil {
		listeners = append(listeners, l6)
	}
	redirect := "http://localhost:" + strconv.Itoa(port) + "/"
	state := alNewID() + alNewID()
	pkce := alNewPKCE()
	authURL := alAuthorizeURL(p, clientID, redirect, state, pkce.Challenge, "")
	ctx, cancel := context.WithTimeout(context.Background(), dxGraphSignInTimeout)
	sess := &dxGraphSession{tenant: tenant, clientID: clientID, state: "waiting", url: authURL, cancel: cancel}
	g.mu.Lock()
	if old := g.sessions[id]; old != nil && old.cancel != nil {
		old.cancel()
	}
	g.sessions[id] = sess
	g.mu.Unlock()
	codes := make(chan [2]string, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/" || q.Get("state") != state {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		title := "Signed in"
		if q.Get("error") != "" {
			title = "The sign-in was not completed"
		}
		_, _ = w.Write([]byte(sprintfSafe(alOAuthDonePage, title)))
		select {
		case codes <- [2]string{q.Get("code"), alCleanText(q.Get("error")+" "+q.Get("error_description"), 300)}:
		default:
		}
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	for _, l := range listeners {
		go func(l net.Listener) { _ = server.Serve(l) }(l)
	}
	fail := func(err error) {
		g.mu.Lock()
		if g.sessions[id] == sess {
			delete(g.sessions, id)
		}
		g.mu.Unlock()
		done(err)
	}
	go func() {
		defer cancel()
		defer server.Close()
		var got [2]string
		select {
		case got = <-codes:
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				fail(errors.New("The sign-in was not finished within 5 minutes. Start it again."))
			} else {
				fail(context.Canceled)
			}
			return
		}
		if got[0] == "" {
			fail(errors.New("Microsoft answered: " + strings.TrimSpace(got[1])))
			return
		}
		xctx, xcancel := context.WithTimeout(context.Background(), time.Minute)
		defer xcancel()
		token, err := alExchangeCode(xctx, g.http, p, clientID, "", got[0], redirect, pkce.Verifier)
		if err != nil {
			fail(errors.New("Microsoft did not give a sign-in token: " + alScrubError(err)))
			return
		}
		g.mu.Lock()
		if g.sessions[id] != sess {
			g.mu.Unlock()
			done(context.Canceled)
			return
		}
		sess.token, sess.state, sess.url = token, "signed", ""
		g.mu.Unlock()
		done(nil)
	}()
	if open != nil {
		_ = open(authURL)
	}
	return authURL, nil
}

// setToken is used by tests and keeps a token for a source.
func (g *dxGraph) setToken(id, tenant string, token alToken) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.sessions[id] = &dxGraphSession{tenant: tenant, clientID: dxGraphDefaultClient, token: token, state: "signed"}
}

func (g *dxGraph) accessToken(ctx context.Context, id string) (string, error) {
	g.mu.Lock()
	s := g.sessions[id]
	if s == nil || s.state != "signed" {
		g.mu.Unlock()
		return "", errDXSignIn
	}
	tok, tenant, client := s.token, s.tenant, s.clientID
	g.mu.Unlock()
	if tok.Access != "" && (tok.Expiry.IsZero() || g.now().Add(2*time.Minute).Before(tok.Expiry)) {
		return tok.Access, nil
	}
	if tok.Refresh == "" {
		g.forget(id)
		return "", errDXSignIn
	}
	fresh, err := alRefresh(ctx, g.http, g.provider(tenant), client, "", tok.Refresh)
	if err != nil {
		g.forget(id)
		return "", errDXSignIn
	}
	if fresh.Refresh == "" {
		fresh.Refresh = tok.Refresh
	}
	g.mu.Lock()
	if cur := g.sessions[id]; cur == s {
		s.token = fresh
	}
	g.mu.Unlock()
	return fresh.Access, nil
}

var errDXSignIn = errors.New("Sign in to Microsoft 365 first: the sign-in is kept only while the application is open.")

type dxGraphError struct {
	Status int
	Code   string
	Text   string
}

func (e *dxGraphError) Error() string {
	switch {
	case e.Status == 401:
		return "Microsoft 365 did not accept the sign-in. Sign in again."
	case e.Status == 403:
		return "The account that signed in may not read this (" + e.Code + "). Sign in with a Global Reader or Global Administrator, or have an administrator grant consent to the read permissions."
	}
	t := e.Text
	if t == "" {
		t = http.StatusText(e.Status)
	}
	return "Microsoft Graph answered " + strconv.Itoa(e.Status) + ": " + t
}

func (g *dxGraph) get(ctx context.Context, id, path string) (*http.Response, error) {
	token, err := g.accessToken(ctx, id)
	if err != nil {
		return nil, err
	}
	u := path
	if !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
		u = g.base + path
	} else if !strings.HasPrefix(u, g.base+"/") {
		return nil, errors.New("Microsoft Graph pointed to another address, which was not followed.")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("ConsistencyLevel", "eventual")
	resp, err := g.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Microsoft Graph could not be reached: %s", alScrubError(err))
	}
	if resp.StatusCode >= 300 {
		defer resp.Body.Close()
		var body struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		_ = json.Unmarshal(data, &body)
		if resp.StatusCode == 401 {
			g.forget(id)
		}
		return nil, &dxGraphError{Status: resp.StatusCode, Code: body.Error.Code, Text: alCleanText(body.Error.Message, 300)}
	}
	return resp, nil
}

func (g *dxGraph) getJSON(ctx context.Context, id, path string, out any) error {
	resp, err := g.get(ctx, id, path)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(io.LimitReader(resp.Body, 64<<20)).Decode(out)
}

// pages follows @odata.nextLink, calling each for every page's values, up to
// limit items. It returns whether the limit stopped it.
func (g *dxGraph) pages(ctx context.Context, id, path string, limit int, each func(json.RawMessage)) (bool, error) {
	n := 0
	for path != "" {
		var page struct {
			Value []json.RawMessage `json:"value"`
			Next  string            `json:"@odata.nextLink"`
		}
		if err := g.getJSON(ctx, id, path, &page); err != nil {
			return false, err
		}
		for _, v := range page.Value {
			if n >= limit {
				return true, nil
			}
			each(v)
			n++
		}
		path = page.Next
	}
	return false, nil
}

// Read reads the tenant behind a source's sign-in.
func (g *dxGraph) Read(ctx context.Context, id string, progress func(string, int)) (*dxTenant, error) {
	t := &dxTenant{Groups: map[string]int{}, MailboxTypes: map[string]int{}, Domains: []dxTenantDomain{}, Licenses: []dxLicense{}, Mailboxes: []dxOnlineMailbox{}}
	progress("organization", 5)
	var org struct {
		Value []struct {
			ID          string `json:"id"`
			DisplayName string `json:"displayName"`
			Country     string `json:"countryLetterCode"`
			Created     string `json:"createdDateTime"`
			SyncEnabled *bool  `json:"onPremisesSyncEnabled"`
			LastSync    string `json:"onPremisesLastSyncDateTime"`
		} `json:"value"`
	}
	if err := g.getJSON(ctx, id, "/v1.0/organization?$select=id,displayName,countryLetterCode,createdDateTime,onPremisesSyncEnabled,onPremisesLastSyncDateTime", &org); err != nil {
		return nil, err
	}
	if len(org.Value) > 0 {
		o := org.Value[0]
		t.ID, t.Name, t.Country, t.Created, t.LastSync = o.ID, o.DisplayName, o.Country, o.Created, o.LastSync
		t.SyncEnabled = o.SyncEnabled != nil && *o.SyncEnabled
	}
	var me struct {
		UPN string `json:"userPrincipalName"`
	}
	if g.getJSON(ctx, id, "/v1.0/me?$select=userPrincipalName", &me) == nil {
		t.ReadAs = me.UPN
	}
	progress("domains", 12)
	var domains struct {
		Value []struct {
			ID       string   `json:"id"`
			Default  bool     `json:"isDefault"`
			Verified bool     `json:"isVerified"`
			Auth     string   `json:"authenticationType"`
			Services []string `json:"supportedServices"`
		} `json:"value"`
	}
	if err := g.getJSON(ctx, id, "/v1.0/domains", &domains); err != nil {
		return nil, err
	}
	for _, d := range domains.Value {
		t.Domains = append(t.Domains, dxTenantDomain{Name: d.ID, Verified: d.Verified, Default: d.Default, Auth: d.Auth, Services: d.Services})
		if d.Default {
			t.DefaultDomain = d.ID
		}
	}
	progress("licenses", 20)
	var skus struct {
		Value []struct {
			SKU      string `json:"skuPartNumber"`
			Status   string `json:"capabilityStatus"`
			Consumed int    `json:"consumedUnits"`
			Prepaid  struct {
				Enabled   int `json:"enabled"`
				Suspended int `json:"suspended"`
				Warning   int `json:"warning"`
			} `json:"prepaidUnits"`
		} `json:"value"`
	}
	if err := g.getJSON(ctx, id, "/v1.0/subscribedSkus", &skus); err != nil {
		return nil, err
	}
	for _, s := range skus.Value {
		t.Licenses = append(t.Licenses, dxLicense{SKU: s.SKU, Name: dxSKUName(s.SKU), Total: s.Prepaid.Enabled, Used: s.Consumed, Warning: s.Prepaid.Warning, Suspended: s.Prepaid.Suspended, Status: s.Status})
	}
	sort.Slice(t.Licenses, func(i, j int) bool { return t.Licenses[i].Used > t.Licenses[j].Used })
	progress("users", 30)
	hit, err := g.pages(ctx, id, "/v1.0/users?$select=id,userType,accountEnabled,assignedLicenses,onPremisesSyncEnabled&$top=999", dxGraphUserLimit, func(raw json.RawMessage) {
		var u struct {
			Type     string            `json:"userType"`
			Enabled  *bool             `json:"accountEnabled"`
			Licenses []json.RawMessage `json:"assignedLicenses"`
			Synced   *bool             `json:"onPremisesSyncEnabled"`
		}
		if json.Unmarshal(raw, &u) != nil {
			return
		}
		t.UserCount++
		if strings.EqualFold(u.Type, "Guest") {
			t.GuestCount++
		} else {
			t.MemberCount++
		}
		enabled := u.Enabled == nil || *u.Enabled
		if !enabled {
			t.DisabledCount++
		}
		if len(u.Licenses) > 0 {
			t.LicensedUsers++
			if !enabled {
				t.LicensedDisabled++
			}
		}
		if u.Synced != nil && *u.Synced {
			t.SyncedUsers++
		}
		if t.UserCount%999 == 0 {
			progress("users", 30+dxMin(25, t.UserCount/400))
		}
	})
	if err != nil {
		return nil, err
	}
	t.UserLimitHit = hit
	progress("groups", 58)
	if _, err := g.pages(ctx, id, "/v1.0/groups?$select=id,groupTypes,mailEnabled,securityEnabled&$top=999", dxGraphUserLimit, func(raw json.RawMessage) {
		var gr struct {
			Types    []string `json:"groupTypes"`
			Mail     bool     `json:"mailEnabled"`
			Security bool     `json:"securityEnabled"`
		}
		if json.Unmarshal(raw, &gr) != nil {
			return
		}
		switch {
		case containsFold(gr.Types, "Unified"):
			t.Groups["Microsoft 365"]++
		case gr.Mail && gr.Security:
			t.Groups["Mail-enabled security"]++
		case gr.Mail:
			t.Groups["Distribution"]++
		default:
			t.Groups["Security"]++
		}
	}); err != nil {
		return nil, err
	}
	progress("mailboxes", 70)
	if err := g.readMailboxes(ctx, id, t); err != nil {
		var ge *dxGraphError
		if errors.As(err, &ge) && ge.Status == 403 {
			t.MailboxReportNote = "Mailbox sizes were not read: the account that signed in may not read usage reports (Reports.Read.All, or the Reports Reader role)."
		} else if errors.Is(err, context.Canceled) {
			return nil, err
		} else {
			t.MailboxReportNote = "Mailbox sizes were not read: " + alCleanText(err.Error(), 300)
		}
	}
	progress("done", 100)
	return t, nil
}

func containsFold(list []string, want string) bool {
	for _, s := range list {
		if strings.EqualFold(s, want) {
			return true
		}
	}
	return false
}

// readMailboxes reads the mailbox usage report (a CSV that Graph serves
// through a redirect to a short-lived download address).
func (g *dxGraph) readMailboxes(ctx context.Context, id string, t *dxTenant) error {
	resp, err := g.get(ctx, id, "/v1.0/reports/getMailboxUsageDetail(period='D7')")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return dxParseMailboxCSV(resp.Body, t)
}

func dxParseMailboxCSV(body io.Reader, t *dxTenant) error {
	br := bufio.NewReader(io.LimitReader(body, 128<<20))
	if b, err := br.Peek(3); err == nil && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		_, _ = br.Discard(3)
	}
	r := csv.NewReader(br)
	r.FieldsPerRecord = -1
	head, err := r.Read()
	if err != nil {
		return errors.New("the mailbox report was empty")
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	get := func(rec []string, name string) string {
		if i, ok := col[name]; ok && i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}
	if _, ok := col["user principal name"]; !ok {
		return errors.New("the mailbox report did not have the expected columns")
	}
	var all []dxOnlineMailbox
	rows := 0
	for rows < dxGraphMailboxRows {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return errors.New("the mailbox report could not be read")
		}
		rows++
		if strings.EqualFold(get(rec, "is deleted"), "true") {
			continue
		}
		upn := get(rec, "user principal name")
		if upn != "" && !strings.Contains(upn, "@") {
			t.ConcealedNames = true
		}
		bytes, _ := strconv.ParseInt(get(rec, "storage used (byte)"), 10, 64)
		items, _ := strconv.ParseInt(get(rec, "item count"), 10, 64)
		quota, _ := strconv.ParseInt(get(rec, "prohibit send quota (byte)"), 10, 64)
		typ := get(rec, "recipient type")
		if typ == "" {
			typ = "User"
		}
		m := dxOnlineMailbox{UPN: upn, Name: get(rec, "display name"), Type: typ, Bytes: bytes, Items: items, QuotaBytes: quota,
			LastActivity: get(rec, "last activity date"), Archive: strings.EqualFold(get(rec, "has archive"), "true")}
		t.MailboxCount++
		t.MailboxBytes += bytes
		t.MailboxTypes[typ]++
		if quota > 0 && bytes*10 >= quota*9 {
			t.NearQuota++
		}
		all = append(all, m)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Bytes > all[j].Bytes })
	if len(all) > dxGraphMailboxKeep {
		all = all[:dxGraphMailboxKeep]
	}
	t.Mailboxes = all
	return nil
}

func dxTenantFindings(t *dxTenant, now time.Time) []dxFinding {
	var out []dxFinding
	add := func(sev, area, say, do string) {
		out = append(out, dxFinding{Severity: sev, Area: area, Say: say, Do: do})
	}
	for _, l := range t.Licenses {
		switch {
		case l.Used > l.Total && l.Total > 0:
			add("bad", "Licenses", fmt.Sprintf("%s has %d licenses assigned but only %d bought.", l.Name, l.Used, l.Total), "Buy more or take licenses from users who do not need them.")
		case l.Suspended > 0 || strings.EqualFold(l.Status, "Suspended"):
			add("bad", "Licenses", fmt.Sprintf("%s has %d suspended licenses.", l.Name, l.Suspended), "Renew the subscription in the Microsoft 365 admin center before its data is removed.")
		case l.Warning > 0 || strings.EqualFold(l.Status, "Warning"):
			add("warn", "Licenses", fmt.Sprintf("%s is in its grace period (%d licenses).", l.Name, l.Warning), "Renew the subscription in the Microsoft 365 admin center.")
		case l.Total-l.Used >= 5 && l.Total > 0 && (l.Total-l.Used)*5 >= l.Total && l.Total < 10000:
			add("info", "Licenses", fmt.Sprintf("%s has %d of %d licenses unused.", l.Name, l.Total-l.Used, l.Total), "Reduce the count at the next renewal if they will not be needed.")
		}
	}
	if t.LicensedDisabled > 0 {
		add("info", "Licenses", fmt.Sprintf("%d disabled accounts still have licenses.", t.LicensedDisabled), "Remove their licenses unless their mailboxes must stay as they are (a shared mailbox needs none below 50 GB).")
	}
	if t.SyncEnabled {
		if last, ok := dxParseTime(t.LastSync); !ok {
			add("warn", "Directory sync", "Directory sync is on but the tenant reports no sync.", "Check Microsoft Entra Connect on the server that runs it.")
		} else if now.Sub(last) > 3*time.Hour {
			add("bad", "Directory sync", "Directory sync last ran "+dxAgo(now.Sub(last))+".", "Check Microsoft Entra Connect on the server that runs it; changes made on-premises are not reaching Microsoft 365.")
		}
	}
	for _, d := range t.Domains {
		if !d.Verified {
			add("info", "Domains", "The domain "+d.Name+" is not verified.", "Add its TXT record at the DNS host, or remove the domain.")
		}
	}
	if t.ConcealedNames {
		add("info", "Mailboxes", "The mailbox report hides user names, so mailboxes show as codes.", "In the Microsoft 365 admin center, Settings, Org settings, Reports, untick Display concealed user, group and site names, then read again.")
	}
	if t.NearQuota > 0 {
		add("warn", "Mailboxes", fmt.Sprintf("%d mailboxes are at 90%% or more of the size at which they stop sending.", t.NearQuota), "Turn on an archive for them or move older mail out.")
	}
	if t.MailboxReportNote != "" {
		add("info", "Mailboxes", t.MailboxReportNote, "")
	}
	if t.UserLimitHit {
		add("info", "Users", fmt.Sprintf("Only the first %d users were counted.", dxGraphUserLimit), "")
	}
	return out
}

func dxMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}
