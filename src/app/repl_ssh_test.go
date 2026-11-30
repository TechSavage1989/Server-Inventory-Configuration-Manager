//go:build !windows

package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

// replTestSSHServer runs commands with sh for the user "root" with the
// given password, and records every command line it ran.
func replTestSSHServer(t *testing.T, password string) (port int, fingerprint string, commands func() []string) {
	t.Helper()
	_, private, _ := ed25519.GenerateKey(rand.Reader)
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{PasswordCallback: func(meta ssh.ConnMetadata, given []byte) (*ssh.Permissions, error) {
		if meta.User() == "root" && string(given) == password {
			return nil, nil
		}
		return nil, errors.New("denied")
	}}
	config.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	var mu sync.Mutex
	ran := []string{}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				_, channels, requests, err := ssh.NewServerConn(conn, config)
				if err != nil {
					conn.Close()
					return
				}
				go ssh.DiscardRequests(requests)
				for newChannel := range channels {
					channel, requests, err := newChannel.Accept()
					if err != nil {
						continue
					}
					go func() {
						defer channel.Close()
						for request := range requests {
							if request.Type != "exec" {
								request.Reply(false, nil)
								continue
							}
							length := binary.BigEndian.Uint32(request.Payload)
							command := string(request.Payload[4 : 4+length])
							request.Reply(true, nil)
							mu.Lock()
							ran = append(ran, command)
							mu.Unlock()
							input, _ := io.ReadAll(channel)
							cmd := exec.Command("sh", "-c", command)
							cmd.Stdin = bytes.NewReader(input)
							out, err := cmd.CombinedOutput()
							channel.Write(out)
							status := 0
							if err != nil {
								status = 1
								if exit, ok := err.(*exec.ExitError); ok {
									status = exit.ExitCode()
								}
							}
							payload := make([]byte, 4)
							binary.BigEndian.PutUint32(payload, uint32(status))
							channel.SendRequest("exit-status", false, payload)
							return
						}
					}()
				}
			}()
		}
	}()
	return listener.Addr().(*net.TCPAddr).Port, ssh.FingerprintSHA256(signer.PublicKey()), func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), ran...)
	}
}

func TestSSHTrustsOnlyTheHostKeyAndKeepsThePasswordOffCommandLines(t *testing.T) {
	password := "Fict1onal-Pass!"
	port, fingerprint, commands := replTestSSHServer(t, password)
	target := replSSHTarget{Host: "127.0.0.1", Port: port, User: "root", Password: password}
	_, err := replSSHDial(context.Background(), target)
	var untrusted *replUntrustedHostKey
	if !errors.As(err, &untrusted) || untrusted.Fingerprint != fingerprint || untrusted.Changed {
		t.Fatalf("an unknown host key must be refused with its fingerprint: %v", err)
	}
	target.HostKey = "SHA256:somethingelse"
	if _, err := replSSHDial(context.Background(), target); !errors.As(err, &untrusted) || !untrusted.Changed {
		t.Fatalf("a different host key must be refused as changed: %v", err)
	}
	target.HostKey = fingerprint
	wrong := target
	wrong.Password = "nope"
	if _, err := replSSHDial(context.Background(), wrong); err == nil || !strings.Contains(err.Error(), "refused") {
		t.Fatalf("a wrong password: %v", err)
	}
	client, err := replSSHDial(context.Background(), target)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	out, err := replSSHRun(context.Background(), client, "printf SSH-ready", strings.NewReader(""))
	if err != nil || out != "SSH-ready" {
		t.Fatalf("a pinned, authenticated connection must still run supported commands: %q, %v", out, err)
	}
	target.User = "administrator"
	command, input := replSSHSudo(target, "/usr/local/sbin/simm-agent --agent-uninstall")
	data, err := io.ReadAll(input)
	if err != nil || string(data) != password+"\n" || strings.Contains(command, password) {
		t.Fatal("sudo must receive the password only on standard input")
	}
	for _, command := range commands() {
		if strings.Contains(command, password) {
			t.Fatal("the password reached a command line")
		}
	}
	if strings.Contains(replSSHScrub("refused "+password, password), password) {
		t.Fatal("the password reached an error message")
	}
}

func TestSSHRemoteAgentInstallRefusesBeforeConnecting(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	accepted := make(chan struct{}, 1)
	go func() {
		connection, err := listener.Accept()
		if err == nil {
			accepted <- struct{}{}
			connection.Close()
		}
	}()
	for _, hostKey := range []string{"", "SHA256:already-trusted-host"} {
		target := replSSHTarget{Host: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port, User: "root", Password: "Fict1onal-Pass!", HostKey: hostKey}
		key, thumbprint, err := replSSHInstallAgent(context.Background(), target, []byte("#!/bin/sh\nexit 0\n"), 44390, func(string) { t.Error("a refused install must not start a remote operation") })
		if err == nil || err.Error() != replRemoteInstallDisabled || key != "" || thumbprint != "" {
			t.Fatalf("remote install must be refused even with trusted credentials: key %q, thumbprint %q, error %v", key, thumbprint, err)
		}
	}
	select {
	case <-accepted:
		t.Fatal("a refused remote install opened a network connection")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestLinuxAgentFileValidation(t *testing.T) {
	if _, err := replLoadLinuxAgent(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("a missing agent file was accepted")
	}
	script := filepath.Join(t.TempDir(), "agent")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := replLoadLinuxAgent(script); err == nil {
		t.Fatal("a script was accepted as the Linux agent")
	}
}
