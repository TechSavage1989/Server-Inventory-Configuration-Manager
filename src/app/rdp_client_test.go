package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/binary"
	"errors"
	"io"
	"math/big"
	"net"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

// rdpTestAuth stands in for SSPI on both sides: one token each way, and
// "sealing" is XOR with 0x5A.
type rdpTestAuth struct {
	steps int
	spn   string
}

func (a *rdpTestAuth) Step(in []byte) ([]byte, bool, error) {
	a.steps++
	switch a.steps {
	case 1:
		return []byte("client-hello"), false, nil
	case 2:
		if string(in) != "server-hello" {
			return nil, false, errors.New("unexpected server token")
		}
		return []byte("client-final"), true, nil
	}
	return nil, true, nil
}

func rdpTestSeal(b []byte) []byte {
	out := make([]byte, len(b))
	for i := range b {
		out[i] = b[i] ^ 0x5A
	}
	return out
}

func (a *rdpTestAuth) Encrypt(b []byte) ([]byte, error) { return rdpTestSeal(b), nil }
func (a *rdpTestAuth) Decrypt(b []byte) ([]byte, error) { return rdpTestSeal(b), nil }
func (a *rdpTestAuth) Close()                           {}

func rdpTestCertificate(t *testing.T) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "hv01.example.com"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

// rdpFakeHost plays the Hyper-V console endpoint's side of the protocol.
type rdpFakeHost struct {
	t        *testing.T
	blob     string
	conn     *tls.Conn
	r        *bufio.Reader
	inputs   chan []byte
	gotCreds []byte
}

func (h *rdpFakeHost) fail(format string, args ...any) {
	h.t.Errorf(format, args...)
	h.conn.Close()
}

func (h *rdpFakeHost) readX224() []byte {
	data, fast, err := rdpReadPDU(h.r)
	if err != nil {
		return nil
	}
	if fast {
		h.inputs <- data
		return h.readX224()
	}
	payload, err := rdpX224Data(data)
	if err != nil {
		return nil
	}
	return payload
}

func (h *rdpFakeHost) send(data []byte) { h.conn.Write(rdpDataTPDU(data)) }

func (h *rdpFakeHost) sendIO(payload []byte) {
	out := []byte{0x68, 0x00, 0x06, 0x03, 0xEB, 0x70}
	out = append(out, perLength(len(payload))...)
	h.send(append(out, payload...))
}

func rdpTestDemandActive(width, height, bpp int) []byte {
	var sets rdpWriter
	set := func(kind uint16, body []byte) {
		sets.u16(kind)
		sets.u16(uint16(4 + len(body)))
		sets.raw(body)
	}
	var b rdpWriter
	b.u16(1)
	b.u16(3)
	b.u16(0x200)
	b.u16(0)
	b.u16(0)
	b.u16(0x0001)
	b.zero(8)
	set(1, b.Bytes())
	b.Reset()
	b.u16(uint16(bpp))
	b.u16(1)
	b.u16(1)
	b.u16(1)
	b.u16(uint16(width))
	b.u16(uint16(height))
	b.zero(16)
	set(2, b.Bytes())
	b.Reset()
	b.u16(0x0001 | 0x0010 | 0x0020)
	b.zero(82)
	set(13, b.Bytes())
	var w rdpWriter
	w.u32(0x103EA)
	w.u16(4)
	w.u16(uint16(4 + sets.Len()))
	w.raw([]byte("RDP\x00"))
	w.u16(3)
	w.u16(0)
	w.raw(sets.Bytes())
	w.u32(0) // sessionId
	return rdpShareControl(rdpPDUDemandActive, 0x03EA, w.Bytes())
}

func (h *rdpFakeHost) serve(raw net.Conn, cert tls.Certificate) {
	defer raw.Close()
	// pre-connection PDU
	head := make([]byte, 18)
	if _, err := io.ReadFull(raw, head); err != nil {
		h.t.Errorf("no pre-connection PDU: %v", err)
		return
	}
	size := int(binary.LittleEndian.Uint32(head))
	if binary.LittleEndian.Uint32(head[8:]) != 2 {
		h.t.Errorf("pre-connection PDU version %d", binary.LittleEndian.Uint32(head[8:]))
	}
	text := make([]byte, size-18)
	io.ReadFull(raw, text)
	units := make([]uint16, len(text)/2)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16(text[i*2:])
	}
	if got := strings.TrimRight(string(utf16.Decode(units)), "\x00"); got != h.blob {
		h.t.Errorf("pre-connection blob %q, want %q", got, h.blob)
	}
	h.conn = tls.Server(raw, &tls.Config{Certificates: []tls.Certificate{cert}})
	if err := h.conn.Handshake(); err != nil {
		h.t.Errorf("TLS: %v", err)
		return
	}
	h.r = bufio.NewReader(h.conn)
	key, _ := rdpSubjectPublicKey(h.conn.ConnectionState())
	_ = key
	// CredSSP: first token
	req, err := rdpReadTSRequest(h.r)
	if err != nil || len(req.NegoTokens) != 1 || string(req.NegoTokens[0].Token) != "client-hello" {
		h.fail("first CredSSP message: %v %+v", err, req)
		return
	}
	answer, _ := asn1.Marshal(tsRequest{Version: 6, NegoTokens: []tsNegoToken{{Token: []byte("server-hello")}}})
	h.conn.Write(answer)
	req, err = rdpReadTSRequest(h.r)
	if err != nil || len(req.ClientNonce) != 32 || len(req.PubKeyAuth) == 0 {
		h.fail("second CredSSP message: %v", err)
		return
	}
	pub := tlsLeafPublicKey(h.t, cert)
	if !bytes.Equal(rdpTestSeal(req.PubKeyAuth), rdpBindingHash("Client-To-Server", req.ClientNonce, pub)) {
		h.fail("the client's public key binding is wrong")
		return
	}
	answer, _ = asn1.Marshal(tsRequest{Version: 6, PubKeyAuth: rdpTestSeal(rdpBindingHash("Server-To-Client", req.ClientNonce, pub))})
	h.conn.Write(answer)
	req, err = rdpReadTSRequest(h.r)
	if err != nil || len(req.AuthInfo) == 0 {
		h.fail("credentials message: %v", err)
		return
	}
	h.gotCreds = rdpTestSeal(req.AuthInfo)
	// X.224 Connection Request inside TLS, as in FreeRDP's vmconnect mode
	cr, fast, err := rdpReadPDU(h.r)
	if err != nil || fast || len(cr) < 15 || cr[1] != 0xE0 || cr[7] != 1 || binary.LittleEndian.Uint32(cr[11:15]) != rdpProtocolHybrid|rdpProtocolSSL {
		h.fail("no X.224 connection request after CredSSP: %v % x", err, cr)
		return
	}
	cc := []byte{14, 0xD0, 0, 0, 0x12, 0x34, 0, 2, 0, 8, 0}
	cc = binary.LittleEndian.AppendUint32(cc, rdpProtocolHybrid)
	h.conn.Write(rdpTPKT(cc))
	// MCS connect
	data := h.readX224()
	if !bytes.Contains(data, []byte("Duca")) {
		h.fail("no GCC conference create request")
		return
	}
	var blocks rdpWriter
	blocks.u16(0x0C01)
	blocks.u16(12)
	blocks.u32(0x00080004)
	blocks.u32(2)
	blocks.u16(0x0C03)
	blocks.u16(8)
	blocks.u16(1003)
	blocks.u16(0)
	user := append([]byte{0x00, 0x05, 0x00, 0x14, 0x7C, 0x00, 0x01, 0x2A, 0x14, 0x76, 0x0A, 0x01, 0x01, 0x00, 0x01, 0xC0, 0x00, 'M', 'c', 'D', 'n'}, perLength(blocks.Len())...)
	user = append(user, blocks.Bytes()...)
	var body []byte
	body = append(body, 0x0A, 0x01, 0x00, 0x02, 0x01, 0x00)
	body = append(body, berDomainParameters(34, 3, 0, 1, 0, 1, 0xFFF8, 2)...)
	body = append(body, berTLV([]byte{0x04}, user)...)
	h.send(berTLV([]byte{0x7F, 0x66}, body))
	if d := h.readX224(); len(d) == 0 || d[0] != 0x04 {
		h.fail("no erect domain")
		return
	}
	if d := h.readX224(); len(d) == 0 || d[0] != 0x28 {
		h.fail("no attach user")
		return
	}
	h.send([]byte{0x2E, 0x00, 0x00, 0x06})
	for i := 0; i < 2; i++ {
		d := h.readX224()
		if len(d) < 5 || d[0] != 0x38 {
			h.fail("no channel join")
			return
		}
		h.send([]byte{0x3E, 0x00, d[1], d[2], d[3], d[4], d[3], d[4]})
	}
	if d := h.readX224(); len(d) < 8 || d[0] != 0x64 {
		h.fail("no client info")
		return
	}
	// license: valid client
	var lic rdpWriter
	lic.u16(0x0080)
	lic.u16(0)
	lic.u8(0xFF)
	lic.u8(0x03)
	lic.u16(16)
	lic.u32(7)
	lic.u32(2)
	lic.u16(4)
	lic.u16(0)
	h.sendIO(lic.Bytes())
	h.sendIO(rdpTestDemandActive(64, 48, 16))
	for i := 0; i < 5; i++ {
		if d := h.readX224(); len(d) == 0 {
			h.fail("finalization PDU %d missing", i)
			return
		}
	}
	// a fast-path bitmap update: uncompressed 16-bit 4x2 at (2,3), red
	// on the bottom row and blue on the top (bitmaps are bottom-up)
	var bm rdpWriter
	bm.u16(1) // updateType bitmap
	bm.u16(2)
	bm.u16(2)
	bm.u16(3)
	bm.u16(5)
	bm.u16(4)
	bm.u16(4)
	bm.u16(2)
	bm.u16(16)
	bm.u16(0)
	bm.u16(16)
	for i := 0; i < 4; i++ {
		bm.u16(0xF800) // red (bottom row)
	}
	for i := 0; i < 4; i++ {
		bm.u16(0x001F) // blue (top row)
	}
	// an RLE-compressed 16-bit 4x1 green run at (10,10)
	bm.u16(10)
	bm.u16(10)
	bm.u16(13)
	bm.u16(10)
	bm.u16(4)
	bm.u16(1)
	bm.u16(16)
	bm.u16(0x0401)
	bm.u16(3)
	bm.raw([]byte{0x64, 0xE0, 0x07})
	update := bm.Bytes()
	fp := []byte{0x01}
	fp = append(fp, byte(len(update)), byte(len(update)>>8))
	fp = append(fp, update...)
	out := []byte{0x00}
	if len(fp)+3 > 0x7F {
		n := len(fp) + 3
		out = append(out, byte(0x80|n>>8), byte(n))
	} else {
		out = append(out, byte(len(fp)+2))
	}
	h.conn.Write(append(out, fp...))
	// keep reading input until the client closes
	for {
		if d := h.readX224(); d == nil {
			return
		}
	}
}

func tlsLeafPublicKey(t *testing.T, cert tls.Certificate) []byte {
	leaf, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	key, err := rdpSubjectPublicKey(tls.ConnectionState{PeerCertificates: []*x509.Certificate{leaf}})
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func TestRDPConsoleConnectsDrawsAndSendsInput(t *testing.T) {
	rdpTestConsoleConnects(t, nil)
}

// rdpTestConsoleConnects runs a whole console session against the fake host
// with the given TLS (nil is Go's).
func rdpTestConsoleConnects(t *testing.T, secure func(context.Context, net.Conn, string) (net.Conn, []byte, error)) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	vmID := "7c0c1f0b-1d2e-4a5b-9c8d-0e1f2a3b4c5d"
	host := &rdpFakeHost{t: t, blob: vmID, inputs: make(chan []byte, 16)}
	cert := rdpTestCertificate(t)
	served := make(chan struct{})
	go func() {
		defer close(served)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		host.serve(conn, cert)
	}()
	frame := newConsoleFrame()
	auth := &rdpTestAuth{}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := rdpConnect(ctx, rdpConfig{
		Address: listener.Addr().String(),
		Blob:    vmID,
		SPN:     "Microsoft Virtual Console Service/hv01",
		NewAuth: func(spn string) (rdpAuth, error) { auth.spn = spn; return auth, nil },
		Secure:  secure,
	}, frame)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if auth.spn != "Microsoft Virtual Console Service/hv01" {
		t.Errorf("SPN %q", auth.spn)
	}
	var creds tsCredentials
	var password tsPasswordCreds
	if _, err := asn1.Unmarshal(host.gotCreds, &creds); err != nil || creds.CredType != 1 {
		t.Fatalf("credentials: %v %+v", err, creds)
	}
	if _, err := asn1.Unmarshal(creds.Credentials, &password); err != nil || len(password.User)+len(password.Domain)+len(password.Password) != 0 {
		t.Fatalf("the console must hand the host no account or password: %v %+v", err, password)
	}
	if w, h := frame.Size(); w != 64 || h != 48 {
		t.Fatalf("frame %dx%d, want the host's 64x48", w, h)
	}
	backend := newConsoleHVRDPBackend(client)
	runDone := make(chan error, 1)
	go func() { runDone <- backend.Run(ctx) }()
	pixel := func(x, y int) uint32 {
		frame.mu.Lock()
		defer frame.mu.Unlock()
		return frame.pix[y*frame.width+x]
	}
	deadline := time.Now().Add(5 * time.Second)
	for client.Updates() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := pixel(2, 3); got != 0x0000FF {
		t.Errorf("top row of the bitmap is %06x, want blue", got)
	}
	if got := pixel(5, 4); got != 0xFF0000 {
		t.Errorf("bottom row of the bitmap is %06x, want red", got)
	}
	if got := pixel(12, 10); got != 0x00FF00 {
		t.Errorf("compressed run is %06x, want green", got)
	}
	if err := backend.Key('a', true); err != nil {
		t.Fatal(err)
	}
	select {
	case in := <-host.inputs:
		if !bytes.Equal(in, []byte{0x00, 0x1E}) {
			t.Errorf("key a sent as % x, want scancode 1E pressed", in)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no key reached the host")
	}
	if err := backend.Pointer(7, 9, 1); err != nil {
		t.Fatal(err)
	}
	select {
	case in := <-host.inputs:
		// two mouse events: move, then button 1 down
		want := []byte{0x20, 0x00, 0x08, 0x07, 0x00, 0x09, 0x00, 0x20, 0x00, 0x90, 0x07, 0x00, 0x09, 0x00}
		if !bytes.Equal(in, want) {
			t.Errorf("click sent as % x", in)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no click reached the host")
	}
	backend.Close()
	select {
	case <-runDone:
	case <-time.After(3 * time.Second):
		t.Fatal("the console did not stop when closed")
	}
	<-served
}

func TestRDPConsoleRefusesAHostWhoseKeyDoesNotMatch(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	cert := rdpTestCertificate(t)
	go func() {
		raw, err := listener.Accept()
		if err != nil {
			return
		}
		defer raw.Close()
		head := make([]byte, 4)
		io.ReadFull(raw, head)
		io.ReadFull(raw, make([]byte, binary.LittleEndian.Uint32(head)-4))
		conn := tls.Server(raw, &tls.Config{Certificates: []tls.Certificate{cert}})
		r := bufio.NewReader(conn)
		rdpReadTSRequest(r)
		answer, _ := asn1.Marshal(tsRequest{Version: 6, NegoTokens: []tsNegoToken{{Token: []byte("server-hello")}}})
		conn.Write(answer)
		req, _ := rdpReadTSRequest(r)
		// a man in the middle cannot produce the hash of the real key
		answer, _ = asn1.Marshal(tsRequest{Version: 6, PubKeyAuth: rdpTestSeal(rdpBindingHash("Server-To-Client", req.ClientNonce, []byte("another key")))})
		conn.Write(answer)
		io.Copy(io.Discard, conn)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err = rdpConnect(ctx, rdpConfig{Address: listener.Addr().String(), Blob: "x", NewAuth: func(string) (rdpAuth, error) { return &rdpTestAuth{}, nil }}, newConsoleFrame())
	if err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("got %v, want a refusal", err)
	}
}

func TestRDPInterleavedRLE(t *testing.T) {
	px := func(v uint16) []byte { return []byte{byte(v), byte(v >> 8)} }
	cases := []struct {
		name   string
		src    []byte
		w, h   int
		expect []uint16
	}{
		{"colour run then background copies the row above", append(append([]byte{0x64}, px(0x1234)...), 0x04), 4, 2,
			[]uint16{0x1234, 0x1234, 0x1234, 0x1234, 0x1234, 0x1234, 0x1234, 0x1234}},
		{"two background runs insert a foreground pixel", []byte{0x02, 0x02}, 4, 1,
			[]uint16{0, 0, 0xFFFF, 0}},
		{"foreground/background image", append(append([]byte{0x84}, append(append(append(px(1), px(2)...), px(3)...), px(4)...)...), 0x40, 0x03, 0x05), 4, 2,
			[]uint16{1, 2, 3, 4, 1 ^ 0xFFFF, 2, 3 ^ 0xFFFF, 4}},
		{"dithered run", append(append([]byte{0xE2}, px(7)...), px(9)...), 4, 1, []uint16{7, 9, 7, 9}},
		{"set foreground run on the first row", append([]byte{0xC2}, px(0x0F0F)...), 2, 1, []uint16{0x0F0F, 0x0F0F}},
		{"white and black", []byte{0xFD, 0xFE}, 2, 1, []uint16{0xFFFF, 0}},
		{"mega colour run", append([]byte{0xF3, 0x03, 0x00}, px(5)...), 3, 1, []uint16{5, 5, 5}},
	}
	for _, c := range cases {
		out, err := rdpDecodeRLE(c.src, c.w, c.h, 16)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		for i, want := range c.expect {
			if got := binary.LittleEndian.Uint16(out[i*2:]); got != want {
				t.Errorf("%s: pixel %d is %04x, want %04x", c.name, i, got, want)
			}
		}
	}
	if _, err := rdpDecodeRLE([]byte{0x64}, 4, 1, 16); err == nil {
		t.Error("a cut-off bitmap must be refused")
	}
	if _, err := rdpDecodeRLE([]byte{0x68, 0x01, 0x00}, 4, 1, 16); err == nil {
		t.Error("a bitmap that overruns its size must be refused")
	}
	// 24-bit pixels are blue, green, red
	out, err := rdpDecodeRLE([]byte{0x62, 0x10, 0x20, 0x30}, 2, 1, 24)
	if err != nil || rdpPixelRGB(24, out, nil) != 0x302010 {
		t.Errorf("24-bit run: %v % x", err, out)
	}
}

func TestRDPPointerShapes(t *testing.T) {
	// a 2x2 24-bit pointer: white pixels, the top-right transparent
	var w rdpWriter
	w.u16(3) // cache index
	w.u16(1)
	w.u16(0)
	w.u16(2)
	w.u16(2)
	w.u16(4)                                          // AND mask: 2 bytes a row
	w.u16(12)                                         // XOR: 6 bytes a row
	w.raw([]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}) // bottom row
	w.raw([]byte{0xFF, 0xFF, 0xFF, 0, 0, 0})          // top row: second pixel black
	w.raw([]byte{0x00, 0x00, 0x40, 0x00})             // AND: top row's second pixel transparent
	p, err := rdpParsePointer(&rdpReader{b: w.Bytes()}, 24)
	if err != nil {
		t.Fatal(err)
	}
	if p.Index != 3 || p.HotX != 1 || p.Width != 2 {
		t.Errorf("pointer %+v", p)
	}
	if p.RGBA[3] != 255 || p.RGBA[0] != 255 {
		t.Errorf("top-left should be opaque white: % x", p.RGBA[:4])
	}
	if p.RGBA[7] != 0 {
		t.Errorf("top-right should be transparent: % x", p.RGBA[4:8])
	}
}

func TestRDPScancodesAndPreconnection(t *testing.T) {
	for keysym, want := range map[uint32]uint16{'a': 0x1E, 'A': 0x1E, '1': 0x02, '0': 0x0B, '!': 0x02, ksReturn: 0x1C, ksLeft: 0xE04B, ksControlL: 0x1D, ksDelete: 0xE053, ksF1: 0x3B, ksF1 + 11: 0x58, ';': 0x27} {
		if got, ok := rdpScancodeFor(keysym); !ok || got != want {
			t.Errorf("keysym %x: scancode %x, want %x", keysym, got, want)
		}
	}
	pdu := rdpPreconnectionPDU("ab")
	if !bytes.Equal(pdu, []byte{24, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 3, 0, 'a', 0, 'b', 0, 0, 0}) {
		t.Errorf("pre-connection PDU % x", pdu)
	}
	if got := rdpFastPathInput([]rdpInputEvent{{Kind: 's', Code: 0x1D, Release: true}}); !bytes.Equal(got, []byte{0x04, 0x04, 0x01, 0x1D}) {
		t.Errorf("fast-path key release % x", got)
	}
}

func TestRDPConnectionConfirmAndFallbackNote(t *testing.T) {
	cc := []byte{14, 0xD0, 0, 0, 0, 0, 0, 2, 0, 8, 0}
	cc = binary.LittleEndian.AppendUint32(cc, rdpProtocolHybrid)
	if p, err := rdpParseConnectionConfirm(cc); err != nil || p != rdpProtocolHybrid {
		t.Fatalf("confirm: %d %v", p, err)
	}
	fail := []byte{14, 0xD0, 0, 0, 0, 0, 0, 3, 0, 8, 0}
	fail = binary.LittleEndian.AppendUint32(fail, 5)
	if _, err := rdpParseConnectionConfirm(fail); err == nil || !strings.Contains(err.Error(), "HYBRID_REQUIRED") {
		t.Fatalf("a refusal must say why: %v", err)
	}
	if _, err := rdpParseConnectionConfirm([]byte{2, 0xF0, 0x80}); err == nil {
		t.Fatal("data instead of a confirm must be refused")
	}
	if req := rdpConnectionRequest(3); len(req) != 19 || req[5] != 0xE0 || req[11] != 1 {
		t.Fatalf("connection request % x", req)
	}
	tlsNote := consoleHVSnapshotNote(errors.New("the host ended the TLS handshake on its console port (Go TLS): remote error: tls: internal error"))
	if strings.Contains(tlsNote, "Allow TCP 2179") || !rdpTLSFailed(errors.New(tlsNote)) {
		t.Errorf("a port that answered must not get firewall advice: %s", tlsNote)
	}
	if note := consoleHVSnapshotNote(errors.New("could not reach the Hyper-V console port hv:2179: refused")); !strings.Contains(note, "Allow TCP 2179") {
		t.Errorf("an unreachable port should get firewall advice: %s", note)
	}
}
