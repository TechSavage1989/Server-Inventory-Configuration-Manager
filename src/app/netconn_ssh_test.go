package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

// swFakeSwitch is an SSH server that behaves like a ProCurve switch: it takes
// no exec requests, shows "Press any key to continue" before its prompt,
// colours its output, and pages long output with "-- MORE --" until the
// pager is turned off. It records every line it receives.
type swFakeSwitch struct {
	addr     string
	hostKey  string
	mu       sync.Mutex
	received []string
	outputs  map[string]string
	listener net.Listener
}

func startFakeSwitch(t *testing.T, outputs map[string]string) *swFakeSwitch {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
		if meta.User() == "manager" && string(password) == "s3cret-pass" {
			return nil, nil
		}
		return nil, errors.New("denied")
	}}
	config.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f := &swFakeSwitch{addr: listener.Addr().String(), hostKey: ssh.FingerprintSHA256(signer.PublicKey()), outputs: outputs, listener: listener}
	t.Cleanup(func() { listener.Close() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go f.serve(conn, config)
		}
	}()
	return f
}

func (f *swFakeSwitch) serve(conn net.Conn, config *ssh.ServerConfig) {
	_, channels, requests, err := ssh.NewServerConn(conn, config)
	if err != nil {
		conn.Close()
		return
	}
	go ssh.DiscardRequests(requests)
	for nc := range channels {
		if nc.ChannelType() != "session" {
			nc.Reject(ssh.UnknownChannelType, "no")
			continue
		}
		ch, reqs, err := nc.Accept()
		if err != nil {
			return
		}
		go func() {
			for r := range reqs {
				switch r.Type {
				case "pty-req", "shell":
					r.Reply(true, nil)
					if r.Type == "shell" {
						go f.shell(ch)
					}
				default:
					r.Reply(false, nil) // no exec, as on a ProCurve
				}
			}
		}()
	}
}

func (f *swFakeSwitch) shell(ch ssh.Channel) {
	defer ch.Close()
	prompt := "\x1b[?25hCORE-SW1# "
	io.WriteString(ch, "\x1b[2J\x1b[1;1HHP J9729A 2920-48G-PoE+ Switch\r\nSoftware revision WB.16.10.0012\r\n\r\nPress any key to continue")
	paging := true
	buf := make([]byte, 1)
	line := []byte{}
	waitingKey := true
	for {
		if _, err := ch.Read(buf); err != nil {
			return
		}
		if waitingKey {
			waitingKey = false
			io.WriteString(ch, "\r\n"+prompt)
			continue
		}
		if buf[0] != '\r' {
			line = append(line, buf[0])
			continue
		}
		cmd := string(line)
		line = line[:0]
		f.mu.Lock()
		f.received = append(f.received, cmd)
		f.mu.Unlock()
		io.WriteString(ch, cmd+"\r\n")
		switch {
		case cmd == "":
		case cmd == "no page":
			paging = false
		default:
			out, ok := f.outputs[cmd]
			if !ok {
				out = "Invalid input: " + cmd + "\r\n"
			}
			out = strings.ReplaceAll(out, "\n", "\r\n")
			if paging && len(out) > 200 {
				io.WriteString(ch, out[:200]+"\r\n-- MORE --, next page: Space, next line: Enter, quit: Control-C")
				if _, err := ch.Read(buf); err != nil {
					return
				}
				io.WriteString(ch, "\r\x1b[K"+out[200:])
			} else {
				io.WriteString(ch, "\x1b[1m"+out+"\x1b[0m")
			}
		}
		io.WriteString(ch, prompt)
	}
}

func (f *swFakeSwitch) lines() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.received...)
}

func swFakeOutputs() map[string]string {
	raw := swRecorded["procurve"]
	return map[string]string{
		"show mac-address":             strings.ReplaceAll(raw.MACTable, "\r\n", "\n"),
		"show lldp info remote-device": strings.ReplaceAll(raw.LLDP, "\r\n", "\n"),
		"show running-config":          raw.Config[0],
	}
}

func TestSwitchShellReadsAProCurveThroughItsPagerAndBanner(t *testing.T) {
	fake := startFakeSwitch(t, swFakeOutputs())
	host, port, _ := net.SplitHostPort(fake.addr)
	var portN int
	fmt.Sscan(port, &portN)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// An unknown host key is refused and shown to trust.
	_, _, err := swReadSwitch(ctx, replSSHTarget{Host: host, Port: portN, User: "manager", Password: "s3cret-pass"}, "procurve")
	var untrusted *replUntrustedHostKey
	if !errors.As(err, &untrusted) || untrusted.Fingerprint != fake.hostKey {
		t.Fatalf("expected the host key to need trust, got %v", err)
	}
	if len(fake.lines()) != 0 {
		t.Fatal("nothing may be sent before the host key is trusted")
	}

	raw, sent, err := swReadSwitch(ctx, replSSHTarget{Host: host, Port: portN, User: "manager", Password: "s3cret-pass", HostKey: fake.hostKey}, "procurve")
	if err != nil {
		t.Fatal(err)
	}
	view, err := swParse("procurve", "CORE-SW1", raw)
	if err != nil {
		t.Fatal(err)
	}
	if p := view.Ports["12"]; swRangeText(p.Tagged) != "120,200" {
		t.Errorf("port 12 = %s (config read %q)", p.membershipText(), raw.Config)
	}
	if len(view.MACs) != 6 {
		t.Errorf("MACs = %v", view.MACs)
	}
	for _, line := range fake.lines() {
		if line != "" && line != " " && !swReadOnlyCommand(line) {
			t.Errorf("the switch received %q", line)
		}
	}
	if len(sent) < 4 || sent[0] == "configure" {
		t.Errorf("sent = %q", sent)
	}
	// A wrong password is refused without sending anything else.
	_, _, err = swReadSwitch(ctx, replSSHTarget{Host: host, Port: portN, User: "manager", Password: "wrong", HostKey: fake.hostKey}, "procurve")
	if err == nil || !strings.Contains(err.Error(), "refused the account") {
		t.Fatalf("wrong password: %v", err)
	}
}

func TestSwitchShellRefusesACommandThatIsNotARead(t *testing.T) {
	shell := &swShell{in: io.Discard, out: newSWShellBuffer(), prompt: "SW#"}
	if _, err := shell.run(context.Background(), "configure terminal"); err == nil || !strings.Contains(err.Error(), "only read commands") {
		t.Fatalf("got %v", err)
	}
	if len(shell.sent) != 0 {
		t.Fatal("the refused line was sent")
	}
}

func TestConnectorKeepsTheSwitchPasswordOnlyInTheCredentialStore(t *testing.T) {
	fake := startFakeSwitch(t, swFakeOutputs())
	dir := t.TempDir()
	store := &connMemoryStore{}
	m := newConnManager(dir+"/connectors.json", store)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	answer := m.serve(ctx, "/api/netconn/connect", connRequest{Host: fake.addr, Vendor: "procurve", User: "manager", Password: "s3cret-pass"})
	if answer.OK || answer.Trust != fake.hostKey {
		t.Fatalf("first connect = %+v", answer)
	}
	answer = m.serve(ctx, "/api/netconn/connect", connRequest{Host: fake.addr, Vendor: "procurve", User: "manager", Password: "s3cret-pass", HostKey: answer.Trust})
	if !answer.OK || len(answer.State.Switches) != 1 || answer.State.Switches[0].Ports == 0 {
		t.Fatalf("connect = %+v", answer)
	}
	if _, password, ok, _ := store.Load("switch", "127.0.0.1"); !ok || password != "s3cret-pass" {
		t.Fatal("the password was not kept in the credential store")
	}
	data := readFileForTest(t, dir+"/connectors.json")
	if strings.Contains(data, "s3cret") || !strings.Contains(data, fake.hostKey) {
		t.Fatalf("settings = %s", data)
	}
	// The check source reads it again with the stored password.
	m.viewAt = map[string]time.Time{}
	value, err := m.switchSnapshot(ctx)
	if err != nil || len(value.(swSnapshot).Views) != 1 {
		t.Fatalf("snapshot %v %v", value, err)
	}
	// Forget removes the settings and the stored password.
	m.serve(ctx, "/api/netconn/forget", connRequest{Host: "127.0.0.1"})
	if _, _, ok, _ := store.Load("switch", "127.0.0.1"); ok {
		t.Fatal("forget left the password")
	}
	if _, err := m.switchSnapshot(ctx); err == nil {
		t.Fatal("no switch should be left")
	}
}

func readFileForTest(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
