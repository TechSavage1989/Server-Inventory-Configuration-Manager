package main

// Alerts (2026-11-30, owner: build the comparison report's improvement 1,
// "configurable e-mail and webhook notifications"; rule 107). The application
// watches the same rows All jobs and servers shows (asBuild) and the
// verification watch (rule 99), turns a change of state into an event (a job
// or round failed, a copy older than its RPO, a cutover done or failed, a test
// VM ready, a verification failure, an agent that stopped answering, a problem
// that cleared) and sends it to the channels whose rules ask for it: e-mail
// (SMTP with a password, an app password, or an OAuth sign-in for Microsoft
// 365 or Gmail) and webhooks (Microsoft Teams, Slack or generic JSON). Quiet
// hours hold events per channel and send them as one digest when they end.
//
// Secrets (passwords, OAuth refresh tokens and client secrets, webhook URLs,
// header values and signing keys) are sealed with DPAPI for the current
// Windows user (replSeal) in Settings\alerts.json; the page and the state see
// only which secrets are set. Nothing is sent while the application is closed:
// the replication agents still write their own event log entries (rule 30).
//
// This file holds the rules and is untagged so they are tested everywhere;
// alerts_send.go sends, alerts_windows.go serves /api/alerts.

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Event kinds.
const (
	alJobFailed     = "jobfailed"
	alRPO           = "rpo"
	alCutoverDone   = "cutoverdone"
	alCutoverFailed = "cutoverfailed"
	alTestReady     = "testready"
	alVerifyFailed  = "verifyfailed"
	alAgentOffline  = "agentoffline"
	alCleared       = "cleared"
	alRolledBack    = "rolledback"
	// alCutoverBlocked: a scheduled cutover's time passed and something
	// holds it (a paused plan or VM, a lost connection).
	alCutoverBlocked = "cutoverblocked"
	alTestSend       = "test"
)

// Channel kinds.
const (
	alKindSMTP    = "smtp"
	alKindTeams   = "teams"
	alKindSlack   = "slack"
	alKindWebhook = "webhook"
)

// SMTP security and sign-in.
const (
	alSecStartTLS = "starttls"
	alSecTLS      = "tls"
	alSecNone     = "none"

	alAuthNone      = "none"
	alAuthPassword  = "password"
	alAuthMicrosoft = "microsoft"
	alAuthGoogle    = "google"
)

const (
	alMaxChannels   = 20
	alMaxRules      = 50
	alMaxRecipients = 20
	alMaxHistory    = 200
	alMaxHeld       = 200
	// alDefaultRepeat is how long the same event of the same row is not sent
	// again; alDefaultOffline how long an agent must stay unanswered.
	alDefaultRepeat  = 60
	alDefaultOffline = 5
)

// alProduct and alVersion name the sender in every message; the Windows
// side sets alVersion to appVersion at start.
var (
	alProduct = "Server Inventory and Migration Manager"
	alVersion = ""
)

// alRetryDelays are the waits before the second, third and fourth attempt.
var alRetryDelays = []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute}

type alEventInfo struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Desc     string `json:"desc"`
	Severity string `json:"severity"` // error, warning, success, info
}

// alEventCatalog is the list the page offers, in this order.
var alEventCatalog = []alEventInfo{
	{alJobFailed, "Job or copy failed", "A replication job, a migration plan's round, a Move VMs copy, a conversion, a restore or a file share step failed.", "error"},
	{alRPO, "Copy older than its RPO", "The newest whole copy is older than the job's RPO, or a plan VM's last sync is older than twice its interval.", "warning"},
	{alCutoverDone, "Cutover done", "A server or VM was cut over.", "success"},
	{alCutoverFailed, "Cutover failed", "A cutover stopped with an error. The old server is started again where the method does that.", "error"},
	{alCutoverBlocked, "Cutover overdue", "A scheduled cutover's time has passed and it has not started: its plan or VM is paused, or the plan waits for a sign-in or host connection.", "warning"},
	{alRolledBack, "Rolled back", "A cutover was rolled back: the old server or VM runs again and the new one is off.", "warning"},
	{alTestReady, "Test ready", "A test VM or test failover is running and can be checked.", "info"},
	{alVerifyFailed, "Verification failed", "The checks that keep running after a Hyper-V build found a new failure.", "error"},
	{alAgentOffline, "Agent offline", "A replication agent has not answered for the set number of minutes.", "error"},
	{alCleared, "Problem cleared", "A row that was failed, behind or offline is back to normal (sent only after its problem was sent).", "success"},
}

func alEventInfoFor(kind string) alEventInfo {
	for _, e := range alEventCatalog {
		if e.ID == kind {
			return e
		}
	}
	if kind == alTestSend {
		return alEventInfo{alTestSend, "Test message", "", "info"}
	}
	return alEventInfo{kind, kind, "", "info"}
}

// alUrgent events still go out during quiet hours when the channel allows it.
func alUrgent(kind string) bool {
	switch kind {
	case alJobFailed, alCutoverFailed, alAgentOffline, alVerifyFailed:
		return true
	}
	return false
}

type alEvent struct {
	ID       string    `json:"id"`
	Kind     string    `json:"kind"`
	Title    string    `json:"title"`
	Severity string    `json:"severity"`
	Key      string    `json:"key,omitempty"`
	Name     string    `json:"name"`
	Method   string    `json:"method,omitempty"`
	State    string    `json:"state,omitempty"`
	Detail   string    `json:"detail,omitempty"`
	Reason   string    `json:"reason,omitempty"`
	Plan     string    `json:"plan,omitempty"`
	PlanName string    `json:"planName,omitempty"`
	Time     time.Time `json:"time"`
}

type alQuiet struct {
	Enabled bool   `json:"enabled"`
	Start   string `json:"start"` // HH:MM local time
	End     string `json:"end"`
	// Days are the weekdays (0 Sunday) a quiet period may start; empty is
	// every day.
	Days []int `json:"days,omitempty"`
	// Urgent sends failures straight away even in quiet hours.
	Urgent bool `json:"urgent"`
}

type alChannel struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Enabled bool   `json:"enabled"`
	// SMTP.
	Host     string   `json:"host,omitempty"`
	Port     int      `json:"port,omitempty"`
	Security string   `json:"security,omitempty"`
	From     string   `json:"from,omitempty"`
	To       []string `json:"to,omitempty"`
	Auth     string   `json:"auth,omitempty"`
	User     string   `json:"user,omitempty"`
	Tenant   string   `json:"tenant,omitempty"`
	ClientID string   `json:"clientId,omitempty"`
	// OAuthUser is the account the OAuth sign-in was made with.
	OAuthUser string    `json:"oauthUser,omitempty"`
	OAuthAt   time.Time `json:"oauthAt,omitempty"`
	// Webhooks: the URL is a secret (it carries the token); URLHint is its
	// scheme and host for the page.
	URLHint    string  `json:"urlHint,omitempty"`
	HeaderName string  `json:"headerName,omitempty"`
	Quiet      alQuiet `json:"quiet"`
	// Sealed is alSecrets as JSON, sealed for the current Windows user.
	Sealed string `json:"sealed,omitempty"`
}

type alSecrets struct {
	Password     string `json:"password,omitempty"`
	ClientSecret string `json:"clientSecret,omitempty"`
	RefreshToken string `json:"refreshToken,omitempty"`
	URL          string `json:"url,omitempty"`
	HeaderValue  string `json:"headerValue,omitempty"`
	SigningKey   string `json:"signingKey,omitempty"`
}

// alSecretNames are the alSecrets fields the page can set or clear.
var alSecretNames = []string{"password", "clientSecret", "refreshToken", "url", "headerValue", "signingKey"}

func (s *alSecrets) get(name string) string {
	switch name {
	case "password":
		return s.Password
	case "clientSecret":
		return s.ClientSecret
	case "refreshToken":
		return s.RefreshToken
	case "url":
		return s.URL
	case "headerValue":
		return s.HeaderValue
	case "signingKey":
		return s.SigningKey
	}
	return ""
}

func (s *alSecrets) set(name, value string) {
	switch name {
	case "password":
		s.Password = value
	case "clientSecret":
		s.ClientSecret = value
	case "refreshToken":
		s.RefreshToken = value
	case "url":
		s.URL = value
	case "headerValue":
		s.HeaderValue = value
	case "signingKey":
		s.SigningKey = value
	}
}

type alRule struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Enabled  bool     `json:"enabled"`
	Events   []string `json:"events"`
	Plans    []string `json:"plans,omitempty"` // migration plan IDs; empty is every plan and job
	Match    string   `json:"match,omitempty"` // text in the server, plan or detail (a customer prefix)
	Channels []string `json:"channels"`
}

type alSettings struct {
	Schema         int         `json:"schema"`
	Enabled        bool        `json:"enabled"`
	Channels       []alChannel `json:"channels"`
	Rules          []alRule    `json:"rules"`
	RepeatMinutes  int         `json:"repeatMinutes"`
	OfflineMinutes int         `json:"offlineMinutes"`
}

func defaultAlSettings() alSettings {
	return alSettings{Schema: 1, Channels: []alChannel{}, Rules: []alRule{}, RepeatMinutes: alDefaultRepeat, OfflineMinutes: alDefaultOffline}
}

var (
	alIDPattern     = regexp.MustCompile(`^[a-z0-9]{1,32}$`)
	alHostPattern   = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.-]{0,251}[A-Za-z0-9])?$`)
	alTenantPattern = regexp.MustCompile(`^[A-Za-z0-9.-]{1,253}$`)
	alHeaderPattern = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)
	alTimePattern   = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
	alClientPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,200}$`)
)

func alNewID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func alCleanText(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, s)
	s = strings.TrimSpace(s)
	if len([]rune(s)) > max {
		s = string([]rune(s)[:max])
	}
	return s
}

func alValidAddress(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Name == "" && a.Address == s && !strings.ContainsAny(s, "\r\n<>")
}

// alURLHint is the part of a webhook URL the page may show.
func alURLHint(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host + "/…"
}

// alCheckWebhookURL refuses anything but an absolute http(s) URL; Teams and
// Slack need https.
func alCheckWebhookURL(kind, raw string) error {
	if len(raw) > 2048 {
		return errors.New("The webhook address is longer than 2048 characters.")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil {
		return errors.New("Paste the whole webhook address, starting with https://.")
	}
	if u.Scheme != "https" && kind != alKindWebhook {
		return errors.New("Teams and Slack webhook addresses start with https://.")
	}
	return nil
}

// validateAlSettings cleans settings in place. Secrets are checked by the
// caller (they are sealed). It returns the first problem, worded for the page.
func validateAlSettings(s *alSettings) error {
	s.Schema = 1
	if s.RepeatMinutes == 0 {
		s.RepeatMinutes = alDefaultRepeat
	}
	if s.OfflineMinutes == 0 {
		s.OfflineMinutes = alDefaultOffline
	}
	if s.RepeatMinutes < 1 || s.RepeatMinutes > 1440 {
		return errors.New("Send the same alert again after 1 to 1440 minutes.")
	}
	if s.OfflineMinutes < 1 || s.OfflineMinutes > 1440 {
		return errors.New("An agent counts as offline after 1 to 1440 minutes.")
	}
	if len(s.Channels) > alMaxChannels {
		return fmt.Errorf("Use at most %d channels.", alMaxChannels)
	}
	if len(s.Rules) > alMaxRules {
		return fmt.Errorf("Use at most %d rules.", alMaxRules)
	}
	if s.Channels == nil {
		s.Channels = []alChannel{}
	}
	if s.Rules == nil {
		s.Rules = []alRule{}
	}
	ids := map[string]bool{}
	for i := range s.Channels {
		c := &s.Channels[i]
		if c.ID == "" {
			c.ID = alNewID()
		}
		if !alIDPattern.MatchString(c.ID) || ids[c.ID] {
			return errors.New("A channel has an identifier that is not valid. Remove it and add it again.")
		}
		ids[c.ID] = true
		c.Name = alCleanText(c.Name, 80)
		if c.Name == "" {
			return errors.New("Give every channel a name.")
		}
		if err := validateAlChannel(c); err != nil {
			return fmt.Errorf("%s: %s", c.Name, err.Error())
		}
	}
	for i := range s.Rules {
		r := &s.Rules[i]
		if r.ID == "" {
			r.ID = alNewID()
		}
		if !alIDPattern.MatchString(r.ID) {
			return errors.New("A rule has an identifier that is not valid. Remove it and add it again.")
		}
		r.Name = alCleanText(r.Name, 80)
		if r.Name == "" {
			r.Name = "Rule " + strconv.Itoa(i+1)
		}
		r.Match = alCleanText(r.Match, 80)
		events := []string{}
		seen := map[string]bool{}
		for _, e := range r.Events {
			known := false
			for _, info := range alEventCatalog {
				known = known || info.ID == e
			}
			if !known {
				return fmt.Errorf("%s: %q is not an event this application sends.", r.Name, e)
			}
			if !seen[e] {
				seen[e] = true
				events = append(events, e)
			}
		}
		r.Events = events
		if r.Enabled && len(events) == 0 {
			return fmt.Errorf("%s: tick at least one event.", r.Name)
		}
		channels := []string{}
		for _, id := range r.Channels {
			if !ids[id] {
				return fmt.Errorf("%s sends to a channel that no longer exists.", r.Name)
			}
			channels = append(channels, id)
		}
		r.Channels = channels
		if r.Enabled && len(channels) == 0 {
			return fmt.Errorf("%s: choose at least one channel.", r.Name)
		}
		plans := []string{}
		for _, p := range r.Plans {
			p = alCleanText(p, 64)
			if p != "" {
				plans = append(plans, p)
			}
		}
		r.Plans = plans
	}
	return nil
}

func validateAlChannel(c *alChannel) error {
	q := &c.Quiet
	if q.Enabled {
		if !alTimePattern.MatchString(q.Start) || !alTimePattern.MatchString(q.End) {
			return errors.New("give quiet hours as HH:MM, for example 22:00 and 07:00.")
		}
		for _, d := range q.Days {
			if d < 0 || d > 6 {
				return errors.New("quiet hours days are 0 (Sunday) to 6 (Saturday).")
			}
		}
	}
	switch c.Kind {
	case alKindSMTP:
		c.Host = strings.TrimSpace(c.Host)
		if !alHostPattern.MatchString(c.Host) {
			return errors.New("type the mail server's name, for example smtp.office365.com.")
		}
		if c.Security == "" {
			c.Security = alSecStartTLS
		}
		if c.Security != alSecStartTLS && c.Security != alSecTLS && c.Security != alSecNone {
			return errors.New("choose STARTTLS, TLS or none.")
		}
		if c.Port == 0 {
			c.Port = map[string]int{alSecStartTLS: 587, alSecTLS: 465, alSecNone: 25}[c.Security]
		}
		if c.Port < 1 || c.Port > 65535 {
			return errors.New("the port is 1 to 65535.")
		}
		c.From = strings.TrimSpace(c.From)
		if !alValidAddress(c.From) {
			return errors.New("type the sender's e-mail address, for example alerts@example.com.")
		}
		to := []string{}
		for _, t := range c.To {
			t = strings.TrimSpace(t)
			if t == "" {
				continue
			}
			if !alValidAddress(t) {
				return fmt.Errorf("%q is not an e-mail address.", t)
			}
			to = append(to, t)
		}
		if len(to) == 0 {
			return errors.New("type at least one recipient.")
		}
		if len(to) > alMaxRecipients {
			return fmt.Errorf("send to at most %d recipients.", alMaxRecipients)
		}
		c.To = to
		if c.Auth == "" {
			c.Auth = alAuthNone
		}
		c.User = alCleanText(c.User, 256)
		switch c.Auth {
		case alAuthNone:
		case alAuthPassword:
			if c.User == "" {
				return errors.New("type the account that signs in to the mail server.")
			}
			if c.Security == alSecNone {
				return errors.New("a password is only sent over STARTTLS or TLS.")
			}
		case alAuthMicrosoft, alAuthGoogle:
			if c.Security == alSecNone {
				return errors.New("an OAuth sign-in is only sent over STARTTLS or TLS.")
			}
			c.ClientID = strings.TrimSpace(c.ClientID)
			if !alClientPattern.MatchString(c.ClientID) {
				return errors.New("type the application (client) ID of the app registration.")
			}
			c.Tenant = strings.TrimSpace(c.Tenant)
			if c.Auth == alAuthMicrosoft {
				if c.Tenant == "" {
					c.Tenant = "organizations"
				}
				if !alTenantPattern.MatchString(c.Tenant) {
					return errors.New("type the tenant ID or domain, or organizations.")
				}
			} else {
				c.Tenant = ""
			}
		default:
			return errors.New("choose how the mail server is signed in to.")
		}
		c.URLHint, c.HeaderName = "", ""
	case alKindTeams, alKindSlack, alKindWebhook:
		c.HeaderName = strings.TrimSpace(c.HeaderName)
		if c.Kind != alKindWebhook {
			c.HeaderName = ""
		}
		if c.HeaderName != "" && !alHeaderPattern.MatchString(c.HeaderName) {
			return errors.New("a header name has only letters, digits and dashes.")
		}
		if c.HeaderName != "" {
			switch strings.ToLower(c.HeaderName) {
			case "host", "content-length", "content-type", "x-simm-signature", "x-simm-timestamp", "transfer-encoding", "connection":
				return fmt.Errorf("the header %s is set by the application.", c.HeaderName)
			}
		}
		c.Host, c.Port, c.Security, c.From, c.To, c.Auth, c.User, c.Tenant, c.ClientID = "", 0, "", "", nil, "", "", "", ""
	default:
		return errors.New("choose e-mail, Teams, Slack or a webhook.")
	}
	return nil
}

// alChannelProblem says why a saved channel cannot send, given its secrets
// ("" when it can).
func alChannelProblem(c alChannel, sec alSecrets) string {
	switch c.Kind {
	case alKindSMTP:
		switch c.Auth {
		case alAuthPassword:
			if sec.Password == "" {
				return "Type the password or app password."
			}
		case alAuthMicrosoft, alAuthGoogle:
			if sec.RefreshToken == "" {
				return "Sign in with " + map[string]string{alAuthMicrosoft: "Microsoft", alAuthGoogle: "Google"}[c.Auth] + " first."
			}
		}
	default:
		if sec.URL == "" {
			return "Paste the webhook address."
		}
		if err := alCheckWebhookURL(c.Kind, sec.URL); err != nil {
			return err.Error()
		}
		if c.HeaderName != "" && sec.HeaderValue == "" {
			return "Type the value of the " + c.HeaderName + " header."
		}
	}
	return ""
}

// alInQuiet says whether t (local time) falls in the quiet hours.
func alInQuiet(q alQuiet, t time.Time) bool {
	if !q.Enabled {
		return false
	}
	start, ok1 := alMinutes(q.Start)
	end, ok2 := alMinutes(q.End)
	if !ok1 || !ok2 {
		return false
	}
	m := t.Hour()*60 + t.Minute()
	day := int(t.Weekday())
	in := false
	switch {
	case start == end:
		in = true
	case start < end:
		in = m >= start && m < end
	case m >= start:
		in = true
	case m < end:
		in, day = true, (day+6)%7 // the quiet period started yesterday
	}
	if !in {
		return false
	}
	if len(q.Days) == 0 {
		return true
	}
	for _, d := range q.Days {
		if d == day {
			return true
		}
	}
	return false
}

func alMinutes(s string) (int, bool) {
	if !alTimePattern.MatchString(s) {
		return 0, false
	}
	h, _ := strconv.Atoi(s[:2])
	m, _ := strconv.Atoi(s[3:])
	return h*60 + m, true
}

// alRoute lists the enabled channels whose enabled rules want this event.
func alRoute(s alSettings, ev alEvent) []string {
	enabled := map[string]bool{}
	for _, c := range s.Channels {
		if c.Enabled {
			enabled[c.ID] = true
		}
	}
	out := []string{}
	seen := map[string]bool{}
	for _, r := range s.Rules {
		if !r.Enabled || !alRuleMatches(r, ev) {
			continue
		}
		for _, id := range r.Channels {
			if enabled[id] && !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out
}

func alRuleMatches(r alRule, ev alEvent) bool {
	want := false
	for _, e := range r.Events {
		want = want || e == ev.Kind
	}
	if !want {
		return false
	}
	if len(r.Plans) > 0 {
		in := false
		for _, p := range r.Plans {
			in = in || (ev.Plan != "" && p == ev.Plan)
		}
		if !in {
			return false
		}
	}
	if r.Match != "" {
		m := strings.ToLower(r.Match)
		if !strings.Contains(strings.ToLower(ev.Name), m) && !strings.Contains(strings.ToLower(ev.PlanName), m) && !strings.Contains(strings.ToLower(ev.Detail), m) {
			return false
		}
	}
	return true
}

// alSeen is what the detector remembers about one row.
type alSeen struct {
	State   string
	Overdue bool
	// CutoverBlocked is true while a scheduled cutover is overdue.
	CutoverBlocked bool
	// Since is when an agent first did not answer.
	Since time.Time
	// Problem is the problem event last made for the row, for Cleared.
	Problem string
}

// alDetect compares the rows with what was seen before and returns the
// events. The first call (prev nil) only records: nothing that was already so
// when the application started is sent.
func alDetect(prev map[string]alSeen, rows []asRow, now time.Time, offline time.Duration) ([]alEvent, map[string]alSeen) {
	next := map[string]alSeen{}
	events := []alEvent{}
	primed := prev != nil
	for _, row := range rows {
		if row.Kind == asKindVM || row.Key == "" {
			continue
		}
		p, known := prev[row.Key]
		s := alSeen{State: row.State, Overdue: row.Overdue, CutoverBlocked: row.CutoverBlocked != "", Problem: p.Problem}
		if row.State == asUnreachable {
			s.Since = now
			if known && p.State == asUnreachable && !p.Since.IsZero() {
				s.Since = p.Since
			}
		}
		emit := func(kind string) {
			events = append(events, alEventFromRow(kind, row, now))
			if kind == alCleared {
				s.Problem = ""
			} else if kind != alCutoverDone && kind != alTestReady && kind != alRolledBack {
				s.Problem = kind
			}
		}
		if primed {
			prevState := ""
			if known {
				prevState = p.State
			}
			if p.Problem != "" && row.State != asFailed && row.State != asBehind && row.State != asUnreachable && !row.Overdue && row.CutoverBlocked == "" {
				emit(alCleared)
			}
			switch {
			case row.State == asFailed && prevState != asFailed:
				if prevState == asCuttingOver || alMentionsCutover(row.Reason) {
					emit(alCutoverFailed)
				} else {
					emit(alJobFailed)
				}
			case !known:
				// A new row is only reported when it fails.
			case row.State == asRolledBack && prevState != asRolledBack:
				emit(alRolledBack)
			case row.State == asCutOver && prevState != asCutOver:
				emit(alCutoverDone)
			case row.State == asTesting && prevState != asTesting:
				emit(alTestReady)
			case row.CutoverBlocked != "" && !p.CutoverBlocked:
				emit(alCutoverBlocked)
			case row.State == asBehind && prevState != asBehind && !p.Overdue:
				emit(alRPO)
			case row.Overdue && !p.Overdue && prevState != asBehind && row.State != asFailed && row.State != asUnreachable:
				emit(alRPO)
			case row.State == asUnreachable && p.Problem != alAgentOffline && now.Sub(s.Since) >= offline:
				emit(alAgentOffline)
			}
		}
		next[row.Key] = s
	}
	return events, next
}

func alMentionsCutover(reason string) bool {
	r := strings.ToLower(reason)
	return strings.Contains(r, "cutover") || strings.Contains(r, "cut over") || strings.Contains(r, "cutting over")
}

func alEventFromRow(kind string, row asRow, now time.Time) alEvent {
	info := alEventInfoFor(kind)
	ev := alEvent{ID: alNewID(), Kind: kind, Title: info.Title, Severity: info.Severity, Key: row.Key, Name: row.Name, Method: row.Method, State: row.StateText, Detail: row.Detail, Reason: row.Reason, Plan: row.Plan, Time: now}
	if row.Kind == asKindPlan {
		ev.PlanName = strings.TrimPrefix(row.Detail, "Plan ")
	}
	if kind == alCleared {
		ev.Title = "Back to " + strings.ToLower(row.StateText)
	}
	return ev
}

// Messages.

func alSubject(events []alEvent) string {
	if len(events) == 1 {
		e := events[0]
		return alCleanText("[SIMM] "+e.Title+": "+e.Name, 200)
	}
	errs := 0
	for _, e := range events {
		if e.Severity == "error" {
			errs++
		}
	}
	s := fmt.Sprintf("[SIMM] %d alerts", len(events))
	if errs > 0 {
		s += fmt.Sprintf(", %d failures", errs)
	}
	return s
}

// alFacts are the labelled lines of one event.
func alFacts(e alEvent, computer string) [][2]string {
	facts := [][2]string{{"What", e.Title}, {"Server or VM", e.Name}}
	if e.Method != "" {
		facts = append(facts, [2]string{"Method", e.Method})
	}
	if e.PlanName != "" {
		facts = append(facts, [2]string{"Plan", e.PlanName})
	} else if e.Detail != "" {
		facts = append(facts, [2]string{"Detail", e.Detail})
	}
	if e.State != "" {
		facts = append(facts, [2]string{"Status", e.State})
	}
	if e.Reason != "" {
		facts = append(facts, [2]string{"Why", e.Reason})
	}
	facts = append(facts, [2]string{"When", e.Time.Local().Format("Mon 2 Jan 2006") + ", " + uiClock(e.Time) + " " + uiZone(e.Time)})
	if computer != "" {
		facts = append(facts, [2]string{"Sent by", computer})
	}
	for i := range facts {
		facts[i][1] = alCleanText(facts[i][1], 2000)
	}
	return facts
}

func alText(events []alEvent, computer string) string {
	var b strings.Builder
	if len(events) > 1 {
		fmt.Fprintf(&b, "%d alerts from Server Inventory and Migration Manager", len(events))
		if computer != "" {
			b.WriteString(" on " + computer)
		}
		b.WriteString(".\r\n\r\n")
	}
	for i, e := range events {
		if i > 0 {
			b.WriteString("\r\n")
		}
		for _, f := range alFacts(e, map[bool]string{true: computer, false: ""}[len(events) == 1]) {
			b.WriteString(f[0] + ": " + f[1] + "\r\n")
		}
	}
	b.WriteString("\r\nSent by Server Inventory and Migration Manager " + alVersion + ". Change what is sent in Migration and replication, Alerts.\r\n")
	return b.String()
}

func alColor(events []alEvent) (teams, hex string) {
	sev := "info"
	for _, e := range events {
		switch {
		case e.Severity == "error":
			sev = "error"
		case e.Severity == "warning" && sev != "error":
			sev = "warning"
		case e.Severity == "success" && sev == "info":
			sev = "success"
		}
	}
	switch sev {
	case "error":
		return "Attention", "#c62828"
	case "warning":
		return "Warning", "#ef6c00"
	case "success":
		return "Good", "#2e7d32"
	}
	return "Accent", "#1565c0"
}

// alTeamsPayload is an Adaptive Card message, which both Teams workflow
// webhooks and the older incoming webhooks accept.
func alTeamsPayload(events []alEvent, computer string) []byte {
	color, _ := alColor(events)
	body := []map[string]any{{"type": "TextBlock", "text": alSubject(events), "weight": "Bolder", "size": "Medium", "color": color, "wrap": true}}
	for _, e := range events {
		facts := []map[string]string{}
		for _, f := range alFacts(e, "") {
			facts = append(facts, map[string]string{"title": f[0], "value": f[1]})
		}
		body = append(body, map[string]any{"type": "FactSet", "facts": facts, "separator": true})
	}
	body = append(body, map[string]any{"type": "TextBlock", "text": "Server Inventory and Migration Manager " + alVersion + alOn(computer), "isSubtle": true, "size": "Small", "wrap": true})
	card := map[string]any{"$schema": "http://adaptivecards.io/schemas/adaptive-card.json", "type": "AdaptiveCard", "version": "1.4", "body": body}
	msg := map[string]any{"type": "message", "attachments": []map[string]any{{"contentType": "application/vnd.microsoft.card.adaptive", "contentUrl": nil, "content": card}}}
	raw, _ := json.Marshal(msg)
	return raw
}

func alOn(computer string) string {
	if computer == "" {
		return ""
	}
	return " on " + computer
}

func alSlackEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func alSlackPayload(events []alEvent, computer string) []byte {
	blocks := []map[string]any{{"type": "header", "text": map[string]any{"type": "plain_text", "text": alCleanText(alSubject(events), 150)}}}
	for _, e := range events {
		var b strings.Builder
		for _, f := range alFacts(e, "") {
			b.WriteString("*" + f[0] + ":* " + alSlackEscape(f[1]) + "\n")
		}
		text := b.String()
		if len(text) > 2900 {
			text = text[:2900] + "…"
		}
		blocks = append(blocks, map[string]any{"type": "section", "text": map[string]any{"type": "mrkdwn", "text": text}})
	}
	blocks = append(blocks, map[string]any{"type": "context", "elements": []map[string]any{{"type": "mrkdwn", "text": alSlackEscape("Server Inventory and Migration Manager " + alVersion + alOn(computer))}}})
	if len(blocks) > 50 {
		blocks = append(blocks[:49], blocks[len(blocks)-1])
	}
	raw, _ := json.Marshal(map[string]any{"text": alSubject(events), "blocks": blocks})
	return raw
}

type alWebhookBody struct {
	Schema   int       `json:"schema"`
	App      string    `json:"app"`
	Version  string    `json:"version"`
	Computer string    `json:"computer,omitempty"`
	Subject  string    `json:"subject"`
	Events   []alEvent `json:"events"`
}

func alWebhookPayload(events []alEvent, computer string) []byte {
	raw, _ := json.Marshal(alWebhookBody{Schema: 1, App: alProduct, Version: alVersion, Computer: computer, Subject: alSubject(events), Events: events})
	return raw
}

// History and held events.

type alHistory struct {
	Time    time.Time `json:"time"`
	Channel string    `json:"channel"`
	Name    string    `json:"name"`
	Subject string    `json:"subject"`
	Kinds   []string  `json:"kinds"`
	Count   int       `json:"count"`
	// Result is sent, failed, retrying or held.
	Result string `json:"result"`
	Error  string `json:"error,omitempty"`
	Test   bool   `json:"test,omitempty"`
}

type alDelivery struct {
	Channel string    `json:"channel"`
	Events  []alEvent `json:"events"`
	Attempt int       `json:"attempt"`
	NextAt  time.Time `json:"nextAt"`
}

type alStore struct {
	Held    map[string][]alEvent `json:"held"`
	Queue   []alDelivery         `json:"queue"`
	History []alHistory          `json:"history"`
}

// alSender sends one message; tests replace it.
type alSender interface {
	Send(channel alChannel, sec alSecrets, events []alEvent) (alSecrets, error)
}

// alManager keeps the settings, the detector, the held events, the queue
// and the history.
type alManager struct {
	mu       sync.Mutex
	dir      string // Settings
	dataDir  string // Alerts (LocalAppData)
	seal     func([]byte) ([]byte, error)
	unseal   func([]byte) ([]byte, error)
	settings alSettings
	loadErr  string
	seen     map[string]alSeen
	lastSent map[string]time.Time
	store    alStore
	sender   alSender
	sending  bool
	oauth    *alOAuthRun
	now      func() time.Time
	logf     func(string, ...any)
}

func newAlManager(settingsDir, dataDir string, seal, unseal func([]byte) ([]byte, error), sender alSender) *alManager {
	m := &alManager{dir: settingsDir, dataDir: dataDir, seal: seal, unseal: unseal, sender: sender, settings: defaultAlSettings(), lastSent: map[string]time.Time{}, now: time.Now, logf: func(string, ...any) {}}
	m.store.Held = map[string][]alEvent{}
	if raw, err := os.ReadFile(m.settingsPath()); err == nil {
		var s alSettings
		if json.Unmarshal(raw, &s) != nil || s.Schema != 1 || validateAlSettings(&s) != nil {
			m.loadErr = "The saved alert settings could not be read and were ignored."
		} else {
			m.settings = s
		}
	}
	if raw, err := os.ReadFile(m.storePath()); err == nil {
		var st alStore
		if json.Unmarshal(raw, &st) == nil {
			m.store = st
			if m.store.Held == nil {
				m.store.Held = map[string][]alEvent{}
			}
		}
	}
	return m
}

func (m *alManager) settingsPath() string { return filepath.Join(m.dir, "alerts.json") }
func (m *alManager) storePath() string    { return filepath.Join(m.dataDir, "alerts-state.json") }

func alWriteFile(path string, value any) error {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (m *alManager) saveStoreLocked() {
	if m.dataDir == "" {
		return
	}
	if err := alWriteFile(m.storePath(), m.store); err != nil {
		m.logf("Alerts: the queue could not be saved: %v", err)
	}
}

func (m *alManager) secretsLocked(c alChannel) alSecrets {
	var sec alSecrets
	if c.Sealed == "" || m.unseal == nil {
		return sec
	}
	blob, err := base64.StdEncoding.DecodeString(c.Sealed)
	if err != nil {
		return sec
	}
	plain, err := m.unseal(blob)
	if err != nil {
		return sec
	}
	_ = json.Unmarshal(plain, &sec)
	for i := range plain {
		plain[i] = 0
	}
	return sec
}

func (m *alManager) sealLocked(sec alSecrets) (string, error) {
	if sec == (alSecrets{}) {
		return "", nil
	}
	plain, _ := json.Marshal(sec)
	blob, err := m.seal(plain)
	for i := range plain {
		plain[i] = 0
	}
	if err != nil {
		return "", errors.New("Windows could not protect the secret for this account: " + err.Error())
	}
	return base64.StdEncoding.EncodeToString(blob), nil
}

func (m *alManager) channelLocked(id string) (alChannel, bool) {
	for _, c := range m.settings.Channels {
		if c.ID == id {
			return c, true
		}
	}
	return alChannel{}, false
}

// alChannelInput is a channel as the page sends it: secrets to set (blank
// keeps the saved one) and secrets to clear.
type alChannelInput struct {
	alChannel
	Secrets map[string]string `json:"secrets,omitempty"`
	Clear   []string          `json:"clear,omitempty"`
}

type alSettingsInput struct {
	Enabled        bool             `json:"enabled"`
	Channels       []alChannelInput `json:"channels"`
	Rules          []alRule         `json:"rules"`
	RepeatMinutes  int              `json:"repeatMinutes"`
	OfflineMinutes int              `json:"offlineMinutes"`
}

// Save replaces the settings. Secrets of a channel that is kept are carried
// over unless replaced or cleared; changing a channel's server, client or kind
// drops its OAuth sign-in.
func (m *alManager) Save(in alSettingsInput) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	next := alSettings{Schema: 1, Enabled: in.Enabled, Rules: in.Rules, RepeatMinutes: in.RepeatMinutes, OfflineMinutes: in.OfflineMinutes}
	secrets := make([]alSecrets, len(in.Channels))
	for i, ci := range in.Channels {
		c := ci.alChannel
		c.Sealed = ""
		var sec alSecrets
		if old, ok := m.channelLocked(c.ID); ok && c.ID != "" {
			sec = m.secretsLocked(old)
			c.OAuthUser, c.OAuthAt = old.OAuthUser, old.OAuthAt
			if old.Kind != c.Kind || old.Auth != c.Auth || old.ClientID != strings.TrimSpace(c.ClientID) || !strings.EqualFold(old.Tenant, strings.TrimSpace(c.Tenant)) {
				sec.RefreshToken, c.OAuthUser, c.OAuthAt = "", "", time.Time{}
			}
		} else {
			c.OAuthUser, c.OAuthAt = "", time.Time{}
		}
		for _, name := range ci.Clear {
			sec.set(name, "")
			if name == "refreshToken" {
				c.OAuthUser, c.OAuthAt = "", time.Time{}
			}
		}
		for name, value := range ci.Secrets {
			known := false
			for _, n := range alSecretNames {
				known = known || n == name
			}
			if !known || name == "refreshToken" {
				return errors.New("A secret the page sent is not one a channel has.")
			}
			if value != "" {
				if len(value) > 4096 {
					return errors.New("A secret is longer than 4096 characters.")
				}
				sec.set(name, value)
			}
		}
		if c.Kind != alKindSMTP && sec.URL != "" {
			if err := alCheckWebhookURL(c.Kind, sec.URL); err != nil {
				return fmt.Errorf("%s: %s", alCleanText(c.Name, 80), err.Error())
			}
			c.URLHint = alURLHint(sec.URL)
		}
		next.Channels = append(next.Channels, c)
		secrets[i] = sec
	}
	if err := validateAlSettings(&next); err != nil {
		return err
	}
	for i := range next.Channels {
		c := &next.Channels[i]
		sec := secrets[i]
		// Keep only what this kind of channel uses.
		if c.Kind == alKindSMTP {
			sec.URL, sec.HeaderValue, sec.SigningKey = "", "", ""
			if c.Auth != alAuthPassword {
				sec.Password = ""
			}
			if c.Auth != alAuthMicrosoft && c.Auth != alAuthGoogle {
				sec.ClientSecret, sec.RefreshToken = "", ""
				c.OAuthUser, c.OAuthAt = "", time.Time{}
			}
		} else {
			sec.Password, sec.ClientSecret, sec.RefreshToken = "", "", ""
			if c.HeaderName == "" {
				sec.HeaderValue = ""
			}
			if c.Kind != alKindWebhook {
				sec.SigningKey = ""
			}
			c.URLHint = alURLHint(sec.URL)
		}
		sealed, err := m.sealLocked(sec)
		if err != nil {
			return err
		}
		c.Sealed = sealed
	}
	if err := alWriteFile(m.settingsPath(), next); err != nil {
		return errors.New("The alert settings could not be saved: " + err.Error())
	}
	m.settings = next
	m.loadErr = ""
	// Held events of channels that are gone, or no longer quiet, are dropped or
	// sent at the next tick.
	for id := range m.store.Held {
		if _, ok := m.channelLocked(id); !ok {
			delete(m.store.Held, id)
		}
	}
	m.saveStoreLocked()
	return nil
}

// SetOAuth keeps a refresh token from a finished sign-in.
func (m *alManager) SetOAuth(channelID, refresh, user string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.settings.Channels {
		c := &m.settings.Channels[i]
		if c.ID != channelID {
			continue
		}
		sec := m.secretsLocked(*c)
		sec.RefreshToken = refresh
		sealed, err := m.sealLocked(sec)
		if err != nil {
			return err
		}
		c.Sealed, c.OAuthUser, c.OAuthAt = sealed, alCleanText(user, 256), m.now().UTC()
		return alWriteFile(m.settingsPath(), m.settings)
	}
	return errors.New("The channel was removed before the sign-in finished.")
}

// alChannelView is a channel for the page: no sealed blob, which secrets are
// set, and why it cannot send.
type alChannelView struct {
	alChannel
	Has     map[string]bool `json:"has"`
	Problem string          `json:"problem,omitempty"`
	Held    int             `json:"held"`
	Quiet   bool            `json:"quietNow"`
}

type alView struct {
	Settings struct {
		Enabled        bool            `json:"enabled"`
		Channels       []alChannelView `json:"channels"`
		Rules          []alRule        `json:"rules"`
		RepeatMinutes  int             `json:"repeatMinutes"`
		OfflineMinutes int             `json:"offlineMinutes"`
	} `json:"settings"`
	Events  []alEventInfo  `json:"events"`
	History []alHistory    `json:"history"`
	Queued  int            `json:"queued"`
	OAuth   *alOAuthStatus `json:"oauth,omitempty"`
	Warning string         `json:"warning,omitempty"`
	LoadErr string         `json:"loadError,omitempty"`
}

func (m *alManager) View() alView {
	m.mu.Lock()
	defer m.mu.Unlock()
	var v alView
	now := m.now()
	v.Settings.Enabled, v.Settings.Rules, v.Settings.RepeatMinutes, v.Settings.OfflineMinutes = m.settings.Enabled, m.settings.Rules, m.settings.RepeatMinutes, m.settings.OfflineMinutes
	v.Settings.Channels = []alChannelView{}
	for _, c := range m.settings.Channels {
		sec := m.secretsLocked(c)
		cv := alChannelView{alChannel: c, Has: map[string]bool{}, Problem: alChannelProblem(c, sec), Held: len(m.store.Held[c.ID]), Quiet: alInQuiet(c.Quiet, now.Local())}
		cv.Sealed = ""
		for _, n := range alSecretNames {
			cv.Has[n] = sec.get(n) != ""
		}
		v.Settings.Channels = append(v.Settings.Channels, cv)
	}
	if v.Settings.Rules == nil {
		v.Settings.Rules = []alRule{}
	}
	v.Events = alEventCatalog
	v.History = append([]alHistory{}, m.store.History...)
	sort.SliceStable(v.History, func(i, j int) bool { return v.History[i].Time.After(v.History[j].Time) })
	v.Queued = len(m.store.Queue)
	v.LoadErr = m.loadErr
	if m.oauth != nil {
		st := m.oauth.status
		v.OAuth = &st
	}
	if m.settings.Enabled {
		sends := false
		for _, r := range m.settings.Rules {
			sends = sends || (r.Enabled && len(r.Channels) > 0)
		}
		if !sends {
			v.Warning = "Alerts are on, but no rule sends anything yet."
		}
	}
	return v
}

// Observe runs the detector on the current rows and hands its events on.
func (m *alManager) Observe(rows []asRow) {
	m.mu.Lock()
	offline := time.Duration(m.settings.OfflineMinutes) * time.Minute
	events, next := alDetect(m.seen, rows, m.now(), offline)
	m.seen = next
	m.mu.Unlock()
	for _, ev := range events {
		m.Emit(ev)
	}
}

// Reset forgets what the detector saw, so turning alerts on does not report
// what was already so.
func (m *alManager) Reset() {
	m.mu.Lock()
	m.seen = nil
	m.mu.Unlock()
}

// Emit routes one event: queued for each channel, held in its quiet hours,
// or skipped when the same event of the same row was sent recently.
func (m *alManager) Emit(ev alEvent) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.settings.Enabled {
		return
	}
	now := m.now()
	if ev.Time.IsZero() {
		ev.Time = now
	}
	if ev.ID == "" {
		ev.ID = alNewID()
	}
	repeatKey := ev.Kind + "|" + ev.Key + "|" + ev.Name
	if last, ok := m.lastSent[repeatKey]; ok && now.Sub(last) < time.Duration(m.settings.RepeatMinutes)*time.Minute {
		m.logf("Alerts: %s for %s was sent %s ago and is not sent again yet.", ev.Title, ev.Name, now.Sub(last).Round(time.Second))
		return
	}
	channels := alRoute(m.settings, ev)
	if len(channels) == 0 {
		return
	}
	m.lastSent[repeatKey] = now
	for id := range m.lastSent {
		if now.Sub(m.lastSent[id]) > 48*time.Hour {
			delete(m.lastSent, id)
		}
	}
	for _, id := range channels {
		c, _ := m.channelLocked(id)
		if alInQuiet(c.Quiet, now.Local()) && !(c.Quiet.Urgent && alUrgent(ev.Kind)) {
			held := append(m.store.Held[id], ev)
			if len(held) > alMaxHeld {
				held = held[len(held)-alMaxHeld:]
			}
			m.store.Held[id] = held
			m.addHistoryLocked(alHistory{Time: now, Channel: id, Name: c.Name, Subject: alSubject([]alEvent{ev}), Kinds: []string{ev.Kind}, Count: 1, Result: "held"})
			continue
		}
		m.store.Queue = append(m.store.Queue, alDelivery{Channel: id, Events: []alEvent{ev}, NextAt: now})
	}
	m.logf("Alerts: %s for %s goes to %d channel(s).", ev.Title, ev.Name, len(channels))
	m.saveStoreLocked()
}

func (m *alManager) addHistoryLocked(h alHistory) {
	m.store.History = append(m.store.History, h)
	if len(m.store.History) > alMaxHistory {
		m.store.History = m.store.History[len(m.store.History)-alMaxHistory:]
	}
}

// Tick releases held events whose quiet hours ended (one digest per
// channel) and sends what is due, one message after another.
func (m *alManager) Tick() {
	m.mu.Lock()
	if m.sending {
		m.mu.Unlock()
		return
	}
	now := m.now()
	for id, held := range m.store.Held {
		c, ok := m.channelLocked(id)
		if !ok || !c.Enabled {
			delete(m.store.Held, id)
			continue
		}
		if len(held) > 0 && !alInQuiet(c.Quiet, now.Local()) {
			m.store.Queue = append(m.store.Queue, alDelivery{Channel: id, Events: held, NextAt: now})
			delete(m.store.Held, id)
		}
	}
	due := []alDelivery{}
	keep := []alDelivery{}
	for _, d := range m.store.Queue {
		if !d.NextAt.After(now) {
			due = append(due, d)
		} else {
			keep = append(keep, d)
		}
	}
	m.store.Queue = keep
	if len(due) == 0 {
		m.mu.Unlock()
		return
	}
	m.sending = true
	m.saveStoreLocked()
	m.mu.Unlock()
	for _, d := range due {
		m.deliver(d)
	}
	m.mu.Lock()
	m.sending = false
	m.saveStoreLocked()
	m.mu.Unlock()
}

func (m *alManager) deliver(d alDelivery) {
	m.mu.Lock()
	c, ok := m.channelLocked(d.Channel)
	if !ok || !c.Enabled {
		m.mu.Unlock()
		return
	}
	sec := m.secretsLocked(c)
	m.mu.Unlock()
	kinds := []string{}
	for _, e := range d.Events {
		kinds = append(kinds, e.Kind)
	}
	h := alHistory{Channel: c.ID, Name: c.Name, Subject: alSubject(d.Events), Kinds: kinds, Count: len(d.Events)}
	var err error
	if p := alChannelProblem(c, sec); p != "" {
		err = errors.New(p)
	} else {
		var updated alSecrets
		updated, err = m.sender.Send(c, sec, d.Events)
		if err == nil && updated.RefreshToken != "" && updated.RefreshToken != sec.RefreshToken {
			_ = m.SetOAuth(c.ID, updated.RefreshToken, c.OAuthUser)
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	h.Time = m.now()
	if err == nil {
		h.Result = "sent"
		m.logf("Alerts: sent %q to %s.", h.Subject, c.Name)
	} else {
		h.Error = alCleanText(err.Error(), 400)
		if d.Attempt < len(alRetryDelays) {
			h.Result = "retrying"
			d.NextAt = h.Time.Add(alRetryDelays[d.Attempt])
			d.Attempt++
			m.store.Queue = append(m.store.Queue, d)
		} else {
			h.Result = "failed"
		}
		m.logf("Alerts: %q to %s failed: %s", h.Subject, c.Name, h.Error)
	}
	m.addHistoryLocked(h)
}

// SendTest sends a test message to one saved channel now, whatever its
// quiet hours and rules say.
func (m *alManager) SendTest(channelID string) error {
	m.mu.Lock()
	c, ok := m.channelLocked(channelID)
	if !ok {
		m.mu.Unlock()
		return errors.New("Save the channel first.")
	}
	sec := m.secretsLocked(c)
	now := m.now()
	m.mu.Unlock()
	if p := alChannelProblem(c, sec); p != "" {
		return errors.New(p)
	}
	ev := alEvent{ID: alNewID(), Kind: alTestSend, Title: "Test message", Severity: "info", Name: "Alert channel " + c.Name, Reason: "This is a test. Real alerts follow the rules you set.", Time: now}
	updated, err := m.sender.Send(c, sec, []alEvent{ev})
	if err == nil && updated.RefreshToken != "" && updated.RefreshToken != sec.RefreshToken {
		_ = m.SetOAuth(c.ID, updated.RefreshToken, c.OAuthUser)
	}
	m.mu.Lock()
	h := alHistory{Time: m.now(), Channel: c.ID, Name: c.Name, Subject: alSubject([]alEvent{ev}), Kinds: []string{alTestSend}, Count: 1, Result: "sent", Test: true}
	if err != nil {
		h.Result, h.Error = "failed", alCleanText(err.Error(), 400)
	}
	m.addHistoryLocked(h)
	m.saveStoreLocked()
	m.mu.Unlock()
	return err
}

func (m *alManager) Enabled() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.settings.Enabled
}

// ClearHistory empties the sent list.
func (m *alManager) ClearHistory() {
	m.mu.Lock()
	m.store.History = nil
	m.saveStoreLocked()
	m.mu.Unlock()
}
