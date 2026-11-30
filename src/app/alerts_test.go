package main

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func alTestSeal(b []byte) ([]byte, error) {
	out := append([]byte("SEALED:"), b...)
	for i := 7; i < len(out); i++ {
		out[i] ^= 0x5a
	}
	return out, nil
}

func alTestUnseal(b []byte) ([]byte, error) {
	if !strings.HasPrefix(string(b), "SEALED:") {
		return nil, errors.New("not sealed")
	}
	out := append([]byte{}, b[7:]...)
	for i := range out {
		out[i] ^= 0x5a
	}
	return out, nil
}

type alFakeSender struct {
	mu    sync.Mutex
	sent  [][]alEvent
	to    []string
	fail  int
	calls int
}

func (f *alFakeSender) Send(c alChannel, sec alSecrets, events []alEvent) (alSecrets, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.fail > 0 {
		f.fail--
		return sec, errors.New("server down")
	}
	f.sent = append(f.sent, events)
	f.to = append(f.to, c.ID)
	return sec, nil
}

func alTestManager(t *testing.T, sender alSender) (*alManager, *time.Time) {
	t.Helper()
	dir := t.TempDir()
	m := newAlManager(filepath.Join(dir, "Settings"), filepath.Join(dir, "Alerts"), alTestSeal, alTestUnseal, sender)
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.Local)
	m.now = func() time.Time { return now }
	return m, &now
}

func alWebhookInput(id, name, kind, url string) alChannelInput {
	return alChannelInput{alChannel: alChannel{ID: id, Name: name, Kind: kind, Enabled: true}, Secrets: map[string]string{"url": url}}
}

func TestAlertDetectorReportsChangesOnlyAfterTheFirstLook(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	rows := []asRow{
		{Key: "plan:p|a", Kind: asKindPlan, Name: "APP01", State: asInSync, StateText: "In sync", Detail: "Plan Contoso wave 1", Plan: "p"},
		{Key: "job:x|y", Kind: asKindJob, Name: "FS01", State: asFailed, StateText: "Failed"},
		{Key: "agent:z", Kind: asKindAgent, Name: "SQL01", State: asUnreachable},
		{Key: "vm:1", Kind: asKindVM, Name: "IGNORED", State: asNotConfigured},
	}
	events, seen := alDetect(nil, rows, now, 5*time.Minute)
	if len(events) != 0 {
		t.Fatalf("the first look sent %v", events)
	}
	if _, ok := seen["vm:1"]; ok {
		t.Fatal("inventory VMs nothing moves are not watched")
	}
	rows[0].State, rows[0].StateText = asCuttingOver, "Cutting over"
	events, seen = alDetect(seen, rows, now.Add(time.Minute), 5*time.Minute)
	if len(events) != 0 {
		t.Fatalf("cutting over is not an alert: %v", events)
	}
	rows[0].State, rows[0].Reason = asFailed, "The final round failed."
	events, seen = alDetect(seen, rows, now.Add(2*time.Minute), 5*time.Minute)
	if len(events) != 1 || events[0].Kind != alCutoverFailed || events[0].PlanName != "Contoso wave 1" {
		t.Fatalf("a failed cutover: %+v", events)
	}
	// The agent becomes offline only after five minutes unanswered.
	events, seen = alDetect(seen, rows, now.Add(4*time.Minute), 5*time.Minute)
	if len(events) != 0 {
		t.Fatalf("offline too soon: %v", events)
	}
	events, seen = alDetect(seen, rows, now.Add(6*time.Minute), 5*time.Minute)
	if len(events) != 1 || events[0].Kind != alAgentOffline || events[0].Name != "SQL01" {
		t.Fatalf("offline: %+v", events)
	}
	events, seen = alDetect(seen, rows, now.Add(7*time.Minute), 5*time.Minute)
	if len(events) != 0 {
		t.Fatalf("offline is sent once: %v", events)
	}
	// Back to normal clears; the job that was failed at the first look was
	// never sent, so its recovery is not sent either.
	rows[2].State, rows[2].StateText = asAgent, "Agent installed, no job"
	rows[1].State, rows[1].StateText = asInSync, "In sync"
	events, seen = alDetect(seen, rows, now.Add(8*time.Minute), 5*time.Minute)
	if len(events) != 1 || events[0].Kind != alCleared || events[0].Name != "SQL01" || events[0].Title != "Back to agent installed, no job" {
		t.Fatalf("cleared: %+v", events)
	}
	rows[1].State, rows[1].Overdue = asSyncing, true
	events, seen = alDetect(seen, rows, now.Add(9*time.Minute), 5*time.Minute)
	if len(events) != 1 || events[0].Kind != alRPO {
		t.Fatalf("an overdue copy: %+v", events)
	}
	rows[1].State = asBehind
	events, seen = alDetect(seen, rows, now.Add(10*time.Minute), 5*time.Minute)
	if len(events) != 0 {
		t.Fatalf("behind after overdue is the same problem: %v", events)
	}
	rows[1].State, rows[1].Overdue = asTesting, false
	events, seen = alDetect(seen, rows, now.Add(11*time.Minute), 5*time.Minute)
	if len(events) != 2 || events[0].Kind != alCleared || events[1].Kind != alTestReady {
		t.Fatalf("test ready (and the RPO cleared): %+v", events)
	}
	rows[1].State = asCutOver
	events, _ = alDetect(seen, rows, now.Add(12*time.Minute), 5*time.Minute)
	if len(events) != 1 || events[0].Kind != alCutoverDone {
		t.Fatalf("cutover done: %+v", events)
	}
	// A new row that appears failed is sent; one that appears cut over is not.
	added := append(rows, asRow{Key: "task:convert", Kind: asKindTask, Name: "disk.vmdk", State: asFailed}, asRow{Key: "plan:p|b", Kind: asKindPlan, Name: "NEW", State: asCutOver})
	events, _ = alDetect(seen, added, now.Add(13*time.Minute), 5*time.Minute)
	if len(events) != 2 || events[1].Kind != alJobFailed || events[1].Name != "disk.vmdk" {
		t.Fatalf("new rows: %+v", events)
	}
}

func TestAlertRoutingByEventPlanAndCustomer(t *testing.T) {
	s := alSettings{Channels: []alChannel{{ID: "a", Enabled: true}, {ID: "b", Enabled: true}, {ID: "off", Enabled: false}},
		Rules: []alRule{
			{ID: "r1", Enabled: true, Events: []string{alJobFailed, alCutoverFailed}, Channels: []string{"a", "off"}},
			{ID: "r2", Enabled: true, Events: []string{alCutoverDone}, Plans: []string{"p1"}, Channels: []string{"b"}},
			{ID: "r3", Enabled: true, Events: []string{alJobFailed}, Match: "contoso", Channels: []string{"b"}},
			{ID: "r4", Enabled: false, Events: []string{alJobFailed}, Channels: []string{"b"}},
		}}
	got := func(ev alEvent) string { return strings.Join(alRoute(s, ev), ",") }
	if g := got(alEvent{Kind: alJobFailed, Name: "APP01"}); g != "a" {
		t.Fatalf("failure goes to a only: %q", g)
	}
	if g := got(alEvent{Kind: alJobFailed, Name: "APP01", PlanName: "Contoso wave 2"}); g != "a,b" {
		t.Fatalf("a customer match adds b: %q", g)
	}
	if g := got(alEvent{Kind: alCutoverDone, Plan: "p2"}); g != "" {
		t.Fatalf("another plan's cutover: %q", g)
	}
	if g := got(alEvent{Kind: alCutoverDone, Plan: "p1"}); g != "b" {
		t.Fatalf("its plan's cutover: %q", g)
	}
}

func TestAlertQuietHoursWrapMidnightAndKeepTheirStartDay(t *testing.T) {
	q := alQuiet{Enabled: true, Start: "22:00", End: "07:00"}
	at := func(day, h, m int) time.Time { return time.Date(2026, 11, day, h, m, 0, 0, time.Local) }
	if !alInQuiet(q, at(30, 23, 0)) || !alInQuiet(q, at(30, 6, 59)) || alInQuiet(q, at(30, 7, 0)) || alInQuiet(q, at(30, 12, 0)) {
		t.Fatal("22:00 to 07:00")
	}
	// 30 November 2026 is a Monday. Quiet only on Friday and Saturday nights.
	q.Days = []int{5, 6}
	if alInQuiet(q, at(30, 23, 0)) {
		t.Fatal("Monday night is not quiet")
	}
	if !alInQuiet(q, at(29, 6, 0)) { // Sunday morning belongs to Saturday night
		t.Fatal("Sunday 06:00 is Saturday's quiet period")
	}
	if alInQuiet(q, at(30, 6, 0)) { // Monday morning belongs to Sunday night
		t.Fatal("Monday 06:00 is not quiet")
	}
	day := alQuiet{Enabled: true, Start: "09:00", End: "17:00"}
	if !alInQuiet(day, at(30, 9, 0)) || alInQuiet(day, at(30, 17, 0)) {
		t.Fatal("a daytime period")
	}
}

func TestAlertSettingsSealSecretsAndNeverShowThem(t *testing.T) {
	m, _ := alTestManager(t, &alFakeSender{})
	in := alSettingsInput{Enabled: true, Channels: []alChannelInput{
		{alChannel: alChannel{ID: "mail", Name: "Ops mail", Kind: alKindSMTP, Enabled: true, Host: "smtp.example.com", From: "alerts@example.com", To: []string{"ops@example.com", " "}, Auth: alAuthPassword, User: "alerts@example.com"}, Secrets: map[string]string{"password": "app-pass-123"}},
		alWebhookInput("teams", "Teams", alKindTeams, "https://contoso.webhook.office.com/webhookb2/secret-token"),
	}, Rules: []alRule{{Name: "Everything", Enabled: true, Events: []string{alJobFailed}, Channels: []string{"mail", "teams"}}}}
	if err := m.Save(in); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(m.settingsPath())
	if strings.Contains(string(raw), "app-pass-123") || strings.Contains(string(raw), "secret-token") {
		t.Fatal("a secret reached alerts.json in plain text")
	}
	view := m.View()
	blob, _ := json.Marshal(view)
	if strings.Contains(string(blob), "app-pass-123") || strings.Contains(string(blob), "secret-token") || strings.Contains(string(blob), "SEALED") {
		t.Fatal("the view shows a secret")
	}
	ch := view.Settings.Channels
	if !ch[0].Has["password"] || ch[0].Port != 587 || ch[0].Security != alSecStartTLS || len(ch[0].To) != 1 || ch[1].URLHint != "https://contoso.webhook.office.com/…" || ch[0].Problem != "" {
		t.Fatalf("view: %+v", ch)
	}
	// Saving again without secrets keeps them; clearing removes one.
	in.Channels[0].Secrets, in.Channels[1].Secrets = nil, nil
	in.Channels[1].Clear = []string{"url"}
	if err := m.Save(in); err != nil {
		t.Fatal(err)
	}
	ch = m.View().Settings.Channels
	if !ch[0].Has["password"] || ch[1].Has["url"] || ch[1].Problem == "" {
		t.Fatalf("keep and clear: %+v", ch)
	}
	// A reloaded manager reads the same settings.
	again := newAlManager(m.dir, m.dataDir, alTestSeal, alTestUnseal, &alFakeSender{})
	if len(again.View().Settings.Channels) != 2 || again.loadErr != "" {
		t.Fatal("reload")
	}
	// The page can never set a refresh token, and bad values are refused.
	bad := in
	bad.Channels = []alChannelInput{{alChannel: in.Channels[0].alChannel, Secrets: map[string]string{"refreshToken": "x"}}}
	if m.Save(bad) == nil {
		t.Fatal("a refresh token from the page was accepted")
	}
	for _, c := range []alChannel{
		{Name: "x", Kind: alKindSMTP, Host: "smtp.example.com", From: "nope", To: []string{"a@example.com"}},
		{Name: "x", Kind: alKindSMTP, Host: "smtp.example.com", From: "a@example.com", To: []string{"a@example.com"}, Security: alSecNone, Auth: alAuthPassword, User: "u"},
		{Name: "x", Kind: alKindSMTP, Host: "bad host", From: "a@example.com", To: []string{"a@example.com"}},
		{Name: "x", Kind: alKindWebhook, HeaderName: "Content-Type"},
		{Name: "x", Kind: alKindTeams, Quiet: alQuiet{Enabled: true, Start: "25:00", End: "07:00"}},
	} {
		if m.Save(alSettingsInput{Channels: []alChannelInput{{alChannel: c}}}) == nil {
			t.Fatalf("accepted %+v", c)
		}
	}
	if m.Save(alSettingsInput{Channels: []alChannelInput{alWebhookInput("s", "Slack", alKindSlack, "http://hooks.slack.com/x")}}) == nil {
		t.Fatal("Slack over http was accepted")
	}
}

func TestAlertsRepeatQuietDigestAndRetries(t *testing.T) {
	fake := &alFakeSender{}
	m, now := alTestManager(t, fake)
	quiet := alWebhookInput("night", "Night", alKindWebhook, "https://example.com/hook")
	quiet.Quiet = alQuiet{Enabled: true, Start: "22:00", End: "07:00", Urgent: true}
	if err := m.Save(alSettingsInput{Enabled: true, RepeatMinutes: 30, Channels: []alChannelInput{alWebhookInput("day", "Day", alKindWebhook, "https://example.com/hook2"), quiet},
		Rules: []alRule{{Name: "All", Enabled: true, Events: []string{alJobFailed, alCutoverDone}, Channels: []string{"day", "night"}}}}); err != nil {
		t.Fatal(err)
	}
	m.Emit(alEvent{Kind: alJobFailed, Key: "k", Name: "APP01"})
	m.Emit(alEvent{Kind: alJobFailed, Key: "k", Name: "APP01"}) // repeated within 30 minutes
	m.Tick()
	if len(fake.sent) != 2 {
		t.Fatalf("sent %d, want one per channel", len(fake.sent))
	}
	// At night the cutover is held on the quiet channel; the failure is urgent.
	*now = time.Date(2026, 11, 30, 23, 0, 0, 0, time.Local)
	m.Emit(alEvent{Kind: alCutoverDone, Key: "a", Name: "APP02"})
	m.Emit(alEvent{Kind: alCutoverDone, Key: "b", Name: "APP03"})
	m.Emit(alEvent{Kind: alJobFailed, Key: "c", Name: "APP04"})
	m.Tick()
	if len(fake.sent) != 6 || m.View().Settings.Channels[1].Held != 2 {
		t.Fatalf("night: sent %d, held %d", len(fake.sent), m.View().Settings.Channels[1].Held)
	}
	*now = time.Date(2026, 12, 1, 7, 1, 0, 0, time.Local)
	m.Tick()
	if len(fake.sent) != 7 || len(fake.sent[6]) != 2 || alSubject(fake.sent[6]) != "[SIMM] 2 alerts" {
		t.Fatalf("the morning digest: %d", len(fake.sent))
	}
	// A failing send is tried again after 1, 5 and 15 minutes, then failed.
	fake.fail = 10
	m.Emit(alEvent{Kind: alJobFailed, Key: "d", Name: "APP05"})
	for _, step := range []time.Duration{0, time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour} {
		*now = now.Add(step)
		m.Tick()
	}
	if fake.calls != 7+8 {
		t.Fatalf("calls %d: two channels, four tries each", fake.calls)
	}
	failed := 0
	for _, h := range m.View().History {
		if h.Result == "failed" {
			failed++
		}
	}
	if failed != 2 || m.View().Queued != 0 {
		t.Fatalf("failed %d, queued %d", failed, m.View().Queued)
	}
	// Turned off, nothing is queued.
	if err := m.Save(alSettingsInput{Enabled: false}); err != nil {
		t.Fatal(err)
	}
	m.Emit(alEvent{Kind: alJobFailed, Key: "e", Name: "X"})
	if m.View().Queued != 0 {
		t.Fatal("queued while off")
	}
}

func TestAlertMessages(t *testing.T) {
	alVersion = "9.9.9"
	ev := []alEvent{{Kind: alCutoverFailed, Title: "Cutover failed", Severity: "error", Name: "APP<01>", Method: "Migration plan", PlanName: "Contoso", Reason: "Final round failed & stopped", Time: time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)}}
	var teams map[string]any
	if json.Unmarshal(alTeamsPayload(ev, "HV01"), &teams) != nil || teams["type"] != "message" {
		t.Fatal("teams")
	}
	card := teams["attachments"].([]any)[0].(map[string]any)["content"].(map[string]any)
	if card["type"] != "AdaptiveCard" || card["body"].([]any)[0].(map[string]any)["color"] != "Attention" {
		t.Fatalf("card %v", card)
	}
	var slack struct {
		Blocks []struct {
			Text struct{ Text string } `json:"text"`
		} `json:"blocks"`
	}
	if json.Unmarshal(alSlackPayload(ev, "HV01"), &slack) != nil || len(slack.Blocks) != 3 || !strings.Contains(slack.Blocks[1].Text.Text, "*Server or VM:* APP&lt;01&gt;") || !strings.Contains(slack.Blocks[1].Text.Text, "failed &amp; stopped") {
		t.Fatalf("slack escaping: %+v", slack)
	}
	var body alWebhookBody
	if json.Unmarshal(alWebhookPayload(ev, "HV01"), &body) != nil || body.Version != "9.9.9" || body.Events[0].Kind != alCutoverFailed || body.Computer != "HV01" {
		t.Fatal("webhook body")
	}
	c := alChannel{From: "alerts@example.com", To: []string{"a@example.com", "b@example.com"}}
	msg := string(alMailMessage(c, append(ev, alEvent{Name: "Zürich\r\nBcc: x@example.com", Title: "Test", Time: time.Now()}), "HV01", time.Now()))
	if !strings.Contains(msg, "Subject: [SIMM] 2 alerts, 1 failures\r\n") || !strings.Contains(msg, "To: a@example.com, b@example.com\r\n") || strings.Contains(msg, "\r\nBcc:") {
		t.Fatalf("mail:\n%s", msg)
	}
	if got := alSubject([]alEvent{{Title: "Failed", Name: "A\r\nB"}}); strings.ContainsAny(got, "\r\n") {
		t.Fatal("a subject keeps a line break")
	}
}

// Webhooks.

func TestAlertWebhookPostsSignedJSONAndExplainsRefusals(t *testing.T) {
	var got *http.Request
	var gotBody []byte
	status := http.StatusAccepted
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(status)
		_, _ = w.Write([]byte("nope"))
	}))
	defer srv.Close()
	s := newAlNetSender("HV01")
	s.HTTP = srv.Client()
	c := alChannel{ID: "w", Name: "Hook", Kind: alKindWebhook, HeaderName: "Authorization"}
	sec := alSecrets{URL: srv.URL + "/hooks/abc?token=secret-q", HeaderValue: "Bearer xyz", SigningKey: "k3y"}
	ev := []alEvent{{Kind: alTestSend, Title: "Test message", Name: "N", Time: time.Now()}}
	if _, err := s.Send(c, sec, ev); err != nil {
		t.Fatal(err)
	}
	if got.Header.Get("Authorization") != "Bearer xyz" || got.Header.Get("X-SIMM-Signature") != alSignature("k3y", got.Header.Get("X-SIMM-Timestamp"), gotBody) {
		t.Fatal("header or signature")
	}
	status = http.StatusNotFound
	_, err := s.Send(c, sec, ev)
	if err == nil || !strings.Contains(err.Error(), "404") || strings.Contains(err.Error(), "secret-q") || !strings.Contains(err.Error(), "make a new one") {
		t.Fatalf("refusal: %v", err)
	}
	srv.Close()
	_, err = s.Send(c, sec, ev)
	if err == nil || strings.Contains(err.Error(), "secret-q") || strings.Contains(err.Error(), "abc") {
		t.Fatalf("a connection error shows the address: %v", err)
	}
}

// SMTP.

func alTestCert(t *testing.T, host string) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: host}, DNSNames: []string{host}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, IsCA: true, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(der)
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, pool
}

type alFakeSMTP struct {
	t        *testing.T
	ln       net.Listener
	cert     tls.Certificate
	implicit bool
	mechs    string
	accept   func(mech, payload string) bool
	mu       sync.Mutex
	authed   string
	data     string
	rcpts    []string
	tlsUsed  bool
}

func (f *alFakeSMTP) serve() {
	for {
		conn, err := f.ln.Accept()
		if err != nil {
			return
		}
		go f.handle(conn)
	}
}

func (f *alFakeSMTP) handle(conn net.Conn) {
	defer conn.Close()
	if f.implicit {
		tc := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{f.cert}})
		if tc.Handshake() != nil {
			return
		}
		conn = tc
		f.mu.Lock()
		f.tlsUsed = true
		f.mu.Unlock()
	}
	r := bufio.NewReader(conn)
	w := func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }
	w("220 fake ESMTP")
	secure := f.implicit
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		cmd := strings.ToUpper(strings.SplitN(line, " ", 2)[0])
		switch cmd {
		case "EHLO", "HELO":
			w("250-fake")
			if !secure {
				w("250-STARTTLS")
			}
			if secure {
				w("250-AUTH " + f.mechs)
			}
			w("250 8BITMIME")
		case "STARTTLS":
			w("220 go ahead")
			tc := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{f.cert}})
			if tc.Handshake() != nil {
				return
			}
			conn, r, secure = tc, bufio.NewReader(tc), true
			f.mu.Lock()
			f.tlsUsed = true
			f.mu.Unlock()
		case "AUTH":
			parts := strings.SplitN(line, " ", 3)
			mech := strings.ToUpper(parts[1])
			payload := ""
			if len(parts) == 3 {
				raw, _ := base64.StdEncoding.DecodeString(parts[2])
				payload = string(raw)
			}
			if mech == "LOGIN" {
				w("334 " + base64.StdEncoding.EncodeToString([]byte("Username:")))
				u, _ := r.ReadString('\n')
				w("334 " + base64.StdEncoding.EncodeToString([]byte("Password:")))
				p, _ := r.ReadString('\n')
				ub, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(u))
				pb, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(p))
				payload = string(ub) + ":" + string(pb)
			}
			if f.accept(mech, payload) {
				f.mu.Lock()
				f.authed = mech + " " + payload
				f.mu.Unlock()
				w("235 ok")
			} else {
				w("535 5.7.3 Authentication unsuccessful")
			}
		case "MAIL":
			w("250 ok")
		case "RCPT":
			f.mu.Lock()
			f.rcpts = append(f.rcpts, line)
			f.mu.Unlock()
			w("250 ok")
		case "DATA":
			w("354 go")
			var b strings.Builder
			for {
				l, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if l == ".\r\n" {
					break
				}
				b.WriteString(l)
			}
			f.mu.Lock()
			f.data = b.String()
			f.mu.Unlock()
			w("250 queued")
		case "QUIT":
			w("221 bye")
			return
		default:
			w("250 ok")
		}
	}
}

func alStartFakeSMTP(t *testing.T, implicit bool, mechs string, accept func(string, string) bool) (*alFakeSMTP, *alNetSender, int) {
	t.Helper()
	cert, pool := alTestCert(t, "mail.example.com")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	f := &alFakeSMTP{t: t, ln: ln, cert: cert, implicit: implicit, mechs: mechs, accept: accept}
	go f.serve()
	s := newAlNetSender("HV01")
	addr := ln.Addr().String()
	s.Dial = func(ctx context.Context, _ string) (net.Conn, error) { return net.Dial("tcp", addr) }
	s.TLSConfig = func(host string) *tls.Config { return &tls.Config{ServerName: host, RootCAs: pool} }
	return f, s, ln.Addr().(*net.TCPAddr).Port
}

func TestAlertMailOverSTARTTLSWithAPassword(t *testing.T) {
	for _, mechs := range []string{"PLAIN LOGIN", "LOGIN XOAUTH2"} {
		f, s, port := alStartFakeSMTP(t, false, mechs, func(mech, p string) bool {
			return (mech == "PLAIN" && p == "\x00alerts@example.com\x00app-pass") || (mech == "LOGIN" && p == "alerts@example.com:app-pass")
		})
		c := alChannel{ID: "m", Name: "Mail", Kind: alKindSMTP, Host: "mail.example.com", Port: port, Security: alSecStartTLS, From: "alerts@example.com", To: []string{"ops@example.com"}, Auth: alAuthPassword, User: "alerts@example.com"}
		ev := []alEvent{{Kind: alJobFailed, Title: "Job or copy failed", Severity: "error", Name: "APP01", Time: time.Now()}}
		if _, err := s.Send(c, alSecrets{Password: "app-pass"}, ev); err != nil {
			t.Fatalf("%s: %v", mechs, err)
		}
		if !f.tlsUsed || !strings.Contains(f.data, "Subject: [SIMM] Job or copy failed: APP01") || len(f.rcpts) != 1 {
			t.Fatalf("%s: tls %v data %q", mechs, f.tlsUsed, f.data)
		}
		want := map[string]string{"PLAIN LOGIN": "PLAIN", "LOGIN XOAUTH2": "LOGIN"}[mechs]
		if !strings.HasPrefix(f.authed, want) {
			t.Fatalf("used %q", f.authed)
		}
		_, err := s.Send(c, alSecrets{Password: "wrong"}, ev)
		if err == nil || !strings.Contains(err.Error(), "refused the sign-in") || strings.Contains(err.Error(), "wrong") {
			t.Fatalf("a wrong password: %v", err)
		}
	}
	// Without STARTTLS on offer the password is never sent.
	_, s, port := alStartFakeSMTP(t, false, "PLAIN", func(string, string) bool { return true })
	s.TLSConfig = func(host string) *tls.Config { return &tls.Config{ServerName: "other.example.com"} }
	c := alChannel{ID: "m", Kind: alKindSMTP, Host: "mail.example.com", Port: port, Security: alSecStartTLS, From: "a@example.com", To: []string{"b@example.com"}, Auth: alAuthPassword, User: "u"}
	if _, err := s.Send(c, alSecrets{Password: "p"}, nil); err == nil || !strings.Contains(err.Error(), "STARTTLS failed") {
		t.Fatalf("an untrusted certificate: %v", err)
	}
}

func TestAlertMailWithOAuthRefreshesTheToken(t *testing.T) {
	refreshes := 0
	tokens := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("grant_type") != "refresh_token" || r.Form.Get("refresh_token") != "R1" || r.Form.Get("client_id") != "cid" {
			w.WriteHeader(400)
			_, _ = w.Write([]byte(`{"error":"invalid_grant","error_description":"AADSTS70000 bad\r\nTrace"}`))
			return
		}
		refreshes++
		_, _ = w.Write([]byte(`{"access_token":"AT","refresh_token":"R2","expires_in":3600}`))
	}))
	defer tokens.Close()
	f, s, port := alStartFakeSMTP(t, true, "LOGIN XOAUTH2", func(mech, p string) bool {
		return mech == "XOAUTH2" && p == "user=alerts@example.com\x01auth=Bearer AT\x01\x01"
	})
	s.HTTP = tokens.Client()
	s.Endpoints = func(auth, tenant string) (alOAuthProvider, error) {
		return alOAuthProvider{TokenURL: tokens.URL, Scope: "s", RedirectHost: "127.0.0.1"}, nil
	}
	c := alChannel{ID: "o", Kind: alKindSMTP, Host: "mail.example.com", Port: port, Security: alSecTLS, From: "alerts@example.com", To: []string{"ops@example.com"}, Auth: alAuthMicrosoft, ClientID: "cid", Tenant: "organizations"}
	updated, err := s.Send(c, alSecrets{RefreshToken: "R1"}, []alEvent{{Title: "Test", Name: "x", Time: time.Now()}})
	if err != nil {
		t.Fatal(err)
	}
	if updated.RefreshToken != "R2" || !strings.HasPrefix(f.authed, "XOAUTH2") || refreshes != 1 {
		t.Fatalf("updated %q authed %q", updated.RefreshToken, f.authed)
	}
	// The access token is reused while it is valid.
	if _, err := s.Send(c, updated, nil); err != nil || refreshes != 1 {
		t.Fatalf("reuse: %v %d", err, refreshes)
	}
	s.forgetToken("o")
	_, err = s.Send(c, alSecrets{RefreshToken: "OLD"}, nil)
	if err == nil || !strings.Contains(err.Error(), "invalid_grant: AADSTS70000 bad") || strings.Contains(err.Error(), "Trace") || !strings.Contains(err.Error(), "Sign in again") {
		t.Fatalf("refused refresh: %v", err)
	}
}

func TestAlertOAuthSignInKeepsOnlyTheRefreshTokenSealed(t *testing.T) {
	var form url.Values
	tokens := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		form = r.Form
		_, _ = w.Write([]byte(`{"access_token":"AT","refresh_token":"REFRESH-SECRET","expires_in":3600}`))
	}))
	defer tokens.Close()
	m, _ := alTestManager(t, &alFakeSender{})
	in := alSettingsInput{Channels: []alChannelInput{{alChannel: alChannel{ID: "g", Name: "Gmail", Kind: alKindSMTP, Enabled: true, Host: "smtp.gmail.com", Security: alSecStartTLS, From: "alerts@example.com", To: []string{"ops@example.com"}, Auth: alAuthGoogle, ClientID: "cid.apps.googleusercontent.com"}, Secrets: map[string]string{"clientSecret": "GOCSPX-x"}}}}
	if err := m.Save(in); err != nil {
		t.Fatal(err)
	}
	if m.View().Settings.Channels[0].Problem == "" {
		t.Fatal("an OAuth channel without a sign-in can send")
	}
	s := newAlNetSender("HV01")
	s.HTTP = tokens.Client()
	s.Endpoints = func(auth, tenant string) (alOAuthProvider, error) {
		p, _ := alOAuthEndpoints(auth, tenant)
		p.TokenURL = tokens.URL
		return p, nil
	}
	var opened string
	status, err := m.StartOAuth("g", s, func(u string) error { opened = u; return nil })
	if err != nil || status.State != "waiting" || opened == "" {
		t.Fatalf("start: %v %+v", err, status)
	}
	auth, _ := url.Parse(opened)
	q := auth.Query()
	if auth.Host != "accounts.google.com" || q.Get("code_challenge_method") != "S256" || q.Get("access_type") != "offline" || q.Get("login_hint") != "alerts@example.com" {
		t.Fatalf("authorize URL %s", opened)
	}
	redirect := q.Get("redirect_uri")
	if !strings.HasPrefix(redirect, "http://127.0.0.1:") {
		t.Fatalf("redirect %s", redirect)
	}
	// A request without the state is refused; the browser's redirect is taken.
	if resp, err := http.Get(redirect + "?code=evil&state=wrong"); err != nil || resp.StatusCode != 404 {
		t.Fatalf("wrong state: %v %v", err, resp)
	}
	resp, err := http.Get(redirect + "?code=THE-CODE&state=" + url.QueryEscape(q.Get("state")))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("redirect: %v", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for m.OAuthStatus().State == "waiting" && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if st := m.OAuthStatus(); st.State != "done" {
		t.Fatalf("status %+v", st)
	}
	if form.Get("code") != "THE-CODE" || form.Get("code_verifier") == "" || form.Get("client_secret") != "GOCSPX-x" || form.Get("redirect_uri") != redirect {
		t.Fatalf("exchange form %v", form)
	}
	v := m.View().Settings.Channels[0]
	if !v.Has["refreshToken"] || v.Problem != "" || v.OAuthUser != "alerts@example.com" {
		t.Fatalf("after sign-in %+v", v)
	}
	raw, _ := os.ReadFile(m.settingsPath())
	if strings.Contains(string(raw), "REFRESH-SECRET") || strings.Contains(string(raw), "GOCSPX-x") {
		t.Fatal("a token reached the file")
	}
	// Changing the client drops the sign-in.
	in.Channels[0].Secrets = nil
	in.Channels[0].ClientID = "other.apps.googleusercontent.com"
	if err := m.Save(in); err != nil {
		t.Fatal(err)
	}
	if m.View().Settings.Channels[0].Has["refreshToken"] {
		t.Fatal("the sign-in survived a new client ID")
	}
}

func TestAlertSendTestUsesTheSavedChannel(t *testing.T) {
	fake := &alFakeSender{}
	m, now := alTestManager(t, fake)
	if err := m.SendTest("nope"); err == nil {
		t.Fatal("an unsaved channel")
	}
	ch := alWebhookInput("w", "Hook", alKindWebhook, "https://example.com/x")
	ch.Quiet = alQuiet{Enabled: true, Start: "00:00", End: "00:00"} // always quiet
	if err := m.Save(alSettingsInput{Channels: []alChannelInput{ch}}); err != nil {
		t.Fatal(err)
	}
	if err := m.SendTest("w"); err != nil || len(fake.sent) != 1 || fake.sent[0][0].Kind != alTestSend {
		t.Fatalf("test: %v", err)
	}
	if h := m.View().History; len(h) != 1 || !h[0].Test || h[0].Result != "sent" {
		t.Fatalf("history %+v", h)
	}
	fake.fail = 1
	*now = now.Add(time.Minute)
	if err := m.SendTest("w"); err == nil || m.View().History[0].Result != "failed" {
		t.Fatal("a failed test")
	}
}
