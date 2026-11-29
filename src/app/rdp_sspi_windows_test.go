//go:build windows

package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"io"
	"net"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

var procAcceptSecurityContext = modSecur32.NewProc("AcceptSecurityContext")

// sspiTestServer is the accepting side of a Negotiate context on this
// computer, so the console's sign-in and sealing are checked against
// Windows itself.
type sspiTestServer struct {
	cred    sspiHandle
	ctx     sspiHandle
	haveCtx bool
}

func newSSPITestServer(t *testing.T) *sspiTestServer {
	pkg, _ := syscall.UTF16PtrFromString("Negotiate")
	s := &sspiTestServer{}
	var expiry [2]uint32
	if status, _, _ := procAcquireCredentialsHandleW.Call(0, uintptr(unsafe.Pointer(pkg)), 1, 0, 0, 0, 0, uintptr(unsafe.Pointer(&s.cred)), uintptr(unsafe.Pointer(&expiry))); status != 0 {
		t.Fatalf("inbound credentials: 0x%08X", uint32(status))
	}
	return s
}

func (s *sspiTestServer) step(t *testing.T, in []byte) ([]byte, bool) {
	inBuf := sspiBuffer{size: uint32(len(in)), kind: sspiBufferToken, buffer: unsafe.Pointer(&in[0])}
	inDesc := sspiBufferDesc{count: 1, buffers: &inBuf}
	out := sspiBuffer{kind: sspiBufferToken}
	outDesc := sspiBufferDesc{count: 1, buffers: &out}
	var ctxIn uintptr
	if s.haveCtx {
		ctxIn = uintptr(unsafe.Pointer(&s.ctx))
	}
	var attrs uint32
	var expiry [2]uint32
	status, _, _ := procAcceptSecurityContext.Call(uintptr(unsafe.Pointer(&s.cred)), ctxIn, uintptr(unsafe.Pointer(&inDesc)), sspiReqConfidentiality|sspiReqIntegrity|sspiReqAllocateMemory|sspiReqReplay|sspiReqSequence, sspiNativeDREP, uintptr(unsafe.Pointer(&s.ctx)), uintptr(unsafe.Pointer(&outDesc)), uintptr(unsafe.Pointer(&attrs)), uintptr(unsafe.Pointer(&expiry)))
	s.haveCtx = true
	var token []byte
	if out.buffer != nil {
		token = append([]byte(nil), unsafe.Slice((*byte)(out.buffer), out.size)...)
		procFreeContextBuffer.Call(uintptr(out.buffer))
	}
	switch uint32(status) {
	case 0:
		return token, true
	case sspiContinueNeeded:
		return token, false
	}
	t.Fatalf("AcceptSecurityContext: 0x%08X", uint32(status))
	return nil, false
}

func TestRDPConsoleSignsInAndSealsWithWindows(t *testing.T) {
	client, err := newRDPSSPIAuth("host/localhost", "", "")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	server := newSSPITestServer(t)
	token, done, err := client.Step(nil)
	if err != nil {
		t.Fatal(err)
	}
	serverDone := false
	for i := 0; i < 8 && !(done && serverDone); i++ {
		if len(token) > 0 {
			var reply []byte
			reply, serverDone = server.step(t, token)
			token = nil
			if len(reply) > 0 && !done {
				if token, done, err = client.Step(reply); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	if !done || !serverDone {
		t.Fatalf("the sign-in did not complete (client %v, server %v)", done, serverDone)
	}
	serverAuth := &sspiAuth{ctx: server.ctx, haveCtx: true}
	message := []byte("CredSSP Client-To-Server Binding Hash")
	sealed, err := client.Encrypt(message)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, message) {
		t.Fatal("the sealed message holds the plain text")
	}
	opened, err := serverAuth.Decrypt(sealed)
	if err != nil || !bytes.Equal(opened, message) {
		t.Fatalf("Windows could not open what the console sealed: %v %q", err, opened)
	}
	back, err := serverAuth.Encrypt([]byte("Server-To-Client"))
	if err != nil {
		t.Fatal(err)
	}
	opened, err = client.Decrypt(back)
	if err != nil || string(opened) != "Server-To-Client" {
		t.Fatalf("the console could not open what Windows sealed: %v %q", err, opened)
	}
	procDeleteSecurityContext.Call(uintptr(unsafe.Pointer(&server.ctx)))
	procFreeCredentialsHandle.Call(uintptr(unsafe.Pointer(&server.cred)))
}

// TestRDPConsoleRunsOverWindowsTLS runs the whole console session through
// Schannel, the TLS Virtual Machine Connection uses.
func TestRDPConsoleRunsOverWindowsTLS(t *testing.T) {
	rdpTestConsoleConnects(t, rdpSchannelTLS)
}

// TestSchannelCarriesLargeMessagesBothWays checks the key Schannel reports
// and records split across reads and writes.
func TestSchannelCarriesLargeMessagesBothWays(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	cert := rdpTestCertificate(t)
	payload := make([]byte, 200<<10)
	for i := range payload {
		payload[i] = byte(i * 7)
	}
	echoed := make(chan error, 1)
	go func() {
		raw, err := listener.Accept()
		if err != nil {
			echoed <- err
			return
		}
		defer raw.Close()
		conn := tls.Server(raw, &tls.Config{Certificates: []tls.Certificate{cert}})
		got := make([]byte, len(payload))
		if _, err := io.ReadFull(conn, got); err != nil {
			echoed <- err
			return
		}
		_, err = conn.Write(got)
		echoed <- err
	}()
	raw, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	raw.SetDeadline(time.Now().Add(20 * time.Second))
	conn, key, err := rdpSchannelTLS(ctx, raw, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if want := tlsLeafPublicKey(t, cert); !bytes.Equal(key, want) {
		t.Fatal("Schannel gave a different public key than the host's certificate holds")
	}
	if _, err := conn.Write(payload); err != nil {
		t.Fatal(err)
	}
	back := make([]byte, len(payload))
	if _, err := io.ReadFull(conn, back); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(back, payload) {
		t.Fatal("the data did not come back unchanged")
	}
	if err := <-echoed; err != nil {
		t.Fatal(err)
	}
}
