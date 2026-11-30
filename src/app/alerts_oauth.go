package main

// Alerts (rule 106): the OAuth sign-in for Microsoft 365 and Gmail. The
// operator's own app registration (client ID, and for Google its desktop
// client secret) signs in with the authorization code flow and PKCE: the
// application listens on a loopback port for the one redirect, opens the
// sign-in page in the default browser, exchanges the code and keeps only the
// refresh token, sealed for the current Windows user. Access tokens live in
// memory. The listener answers one request with the right state and closes.

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"time"
)

type alOAuthStatus struct {
	Channel string    `json:"channel"`
	State   string    `json:"state"` // waiting, done, failed
	Message string    `json:"message,omitempty"`
	URL     string    `json:"url,omitempty"`
	Started time.Time `json:"started"`
}

type alOAuthRun struct {
	status alOAuthStatus
	cancel context.CancelFunc
}

const alOAuthDonePage = `<!doctype html><html><head><meta charset="utf-8"><title>Signed in</title></head><body style="font-family:Segoe UI,Arial,sans-serif;margin:3em"><h1 style="font-size:20px">%s</h1><p>You can close this tab and go back to Server Inventory and Migration Manager.</p></body></html>`

// StartOAuth begins a sign-in for one saved channel. open shows the sign-in
// page (the default browser); the page also gets the address to copy.
func (m *alManager) StartOAuth(channelID string, sender *alNetSender, open func(string) error) (alOAuthStatus, error) {
	m.mu.Lock()
	c, ok := m.channelLocked(channelID)
	if !ok {
		m.mu.Unlock()
		return alOAuthStatus{}, errors.New("Save the channel first.")
	}
	if c.Auth != alAuthMicrosoft && c.Auth != alAuthGoogle {
		m.mu.Unlock()
		return alOAuthStatus{}, errors.New("This channel does not sign in with Microsoft or Google.")
	}
	if m.oauth != nil && m.oauth.status.State == "waiting" {
		m.oauth.cancel()
	}
	sec := m.secretsLocked(c)
	m.mu.Unlock()
	p, err := sender.Endpoints(c.Auth, c.Tenant)
	if err != nil {
		return alOAuthStatus{}, err
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return alOAuthStatus{}, errors.New("A loopback port for the sign-in could not be opened: " + err.Error())
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listeners := []net.Listener{listener}
	if p.RedirectHost == "localhost" {
		if l6, err := net.Listen("tcp", "[::1]:"+strconv.Itoa(port)); err == nil {
			listeners = append(listeners, l6)
		}
	}
	redirect := "http://" + p.RedirectHost + ":" + strconv.Itoa(port) + "/"
	state := alNewID() + alNewID()
	pkce := alNewPKCE()
	hint := c.User
	if hint == "" {
		hint = c.From
	}
	authURL := alAuthorizeURL(p, c.ClientID, redirect, state, pkce.Challenge, hint)
	ctx, cancel := context.WithTimeout(context.Background(), alOAuthTimeout)
	run := &alOAuthRun{status: alOAuthStatus{Channel: c.ID, State: "waiting", URL: authURL, Started: m.now().UTC()}, cancel: cancel}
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
	m.mu.Lock()
	m.oauth = run
	m.mu.Unlock()
	finish := func(state, message string) {
		m.mu.Lock()
		if m.oauth == run {
			run.status.State, run.status.Message = state, message
			if state != "waiting" {
				run.status.URL = ""
			}
		}
		m.mu.Unlock()
		m.logf("Alerts: the sign-in for %s %s.", c.Name, map[string]string{"done": "finished", "failed": "failed: " + message}[state])
	}
	go func() {
		defer cancel()
		defer server.Close()
		var got [2]string
		select {
		case got = <-codes:
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				finish("failed", "The sign-in was not finished within 5 minutes. Start it again.")
			} else {
				finish("failed", "The sign-in was stopped.")
			}
			return
		}
		if got[0] == "" {
			finish("failed", "The sign-in service answered: "+got[1])
			return
		}
		xctx, xcancel := context.WithTimeout(context.Background(), alSendTimeout)
		defer xcancel()
		token, err := alExchangeCode(xctx, sender.HTTP, p, c.ClientID, sec.ClientSecret, got[0], redirect, pkce.Verifier)
		if err != nil {
			finish("failed", err.Error()+".")
			return
		}
		if token.Refresh == "" {
			finish("failed", "The sign-in service gave no refresh token, so alerts could only be sent for an hour. Check the app registration allows offline access, then sign in again.")
			return
		}
		user := c.User
		if user == "" {
			user = c.From
		}
		if err := m.SetOAuth(c.ID, token.Refresh, user); err != nil {
			finish("failed", err.Error())
			return
		}
		sender.mu.Lock()
		sender.tokens[c.ID] = token
		sender.mu.Unlock()
		finish("done", "Signed in as "+user+".")
	}()
	if open != nil {
		if err := open(authURL); err != nil {
			m.mu.Lock()
			run.status.Message = "The browser did not open. Copy the sign-in address into a browser on this computer."
			m.mu.Unlock()
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return run.status, nil
}

// CancelOAuth stops a sign-in that waits.
func (m *alManager) CancelOAuth() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.oauth != nil && m.oauth.status.State == "waiting" {
		m.oauth.cancel()
	}
}

// OAuthStatus is the last sign-in's state.
func (m *alManager) OAuthStatus() *alOAuthStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.oauth == nil {
		return nil
	}
	s := m.oauth.status
	return &s
}

func sprintfSafe(format, value string) string {
	out := []byte{}
	for i := 0; i < len(format); i++ {
		if format[i] == '%' && i+1 < len(format) && format[i+1] == 's' {
			out = append(out, value...)
			i++
			continue
		}
		out = append(out, format[i])
	}
	return string(out)
}
