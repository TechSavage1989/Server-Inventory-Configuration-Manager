package main

// The RDP console client's session: connect (pre-connection PDU, TLS,
// CredSSP, MCS, licensing, capabilities), then show the screen updates the
// host sends and send keys and the pointer. Used for the Hyper-V VM console
// (rule 68), where the host streams only the areas that change at full
// resolution, as Virtual Machine Connection shows them.

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

// rdpConfig is one console connection.
type rdpConfig struct {
	Address string // host:port
	Blob    string // the VM's ID
	SPN     string // the host's service principal name
	NewAuth func(spn string) (rdpAuth, error)
	Dial    func(ctx context.Context, address string) (net.Conn, error)
	// Secure starts TLS on the connection and gives the host certificate's
	// public key for CredSSP's binding; nil uses Go's TLS (rdpGoTLS).
	Secure func(ctx context.Context, raw net.Conn, serverName string) (net.Conn, []byte, error)
	Width  int // asked for; the VM's own screen size wins
	Height int
}

type rdpClient struct {
	conn     net.Conn
	r        *bufio.Reader
	wmu      sync.Mutex
	user     uint16
	io       uint16
	shareID  uint32
	caps     rdpServerCaps
	frame    *consoleFrame
	palette  [256]uint32
	pointers map[int]rdpPointer
	fragment []byte
	errInfo  uint32

	mu       sync.Mutex
	onCursor func(width, height, hotX, hotY int, rgba []byte)
	onResize func(width, height int)
	buttons  byte
	updates  int64
	closed   bool
}

const rdpDepth = 24

// rdpGoTLS starts TLS with Go's own TLS. The certificate is the host's own
// self-signed one; CredSSP's public key binding proves the host that signed
// us in holds it.
func rdpGoTLS(ctx context.Context, raw net.Conn, serverName string) (net.Conn, []byte, error) {
	conn := tls.Client(raw, &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS10, ServerName: serverName}) // #nosec G402 -- bound by CredSSP pubKeyAuth
	if err := conn.HandshakeContext(ctx); err != nil {
		return nil, nil, fmt.Errorf("the host ended the TLS handshake on its console port (Go TLS): %w", err)
	}
	key, err := rdpSubjectPublicKey(conn.ConnectionState())
	if err != nil {
		return nil, nil, err
	}
	return conn, key, nil
}

// rdpConnect opens the session; it returns once the host has said what it
// will send (Demand Active answered), so a failure before that lets the
// caller fall back to another way of showing the console.
func rdpConnect(ctx context.Context, cfg rdpConfig, frame *consoleFrame) (*rdpClient, error) {
	dial := cfg.Dial
	if dial == nil {
		dial = func(ctx context.Context, address string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "tcp", address)
		}
	}
	raw, err := dial(ctx, cfg.Address)
	if err != nil {
		return nil, fmt.Errorf("could not reach the Hyper-V console port %s: %w", cfg.Address, err)
	}
	ok := false
	defer func() {
		if !ok {
			raw.Close()
		}
	}()
	if deadline, has := ctx.Deadline(); has {
		raw.SetDeadline(deadline)
	}
	if _, err := raw.Write(rdpPreconnectionPDU(cfg.Blob)); err != nil {
		return nil, err
	}
	secure := cfg.Secure
	if secure == nil {
		secure = rdpGoTLS
	}
	conn, key, err := secure(ctx, raw, strings.Split(cfg.Address, ":")[0])
	if err != nil {
		return nil, err
	}
	auth, err := cfg.NewAuth(cfg.SPN)
	if err != nil {
		return nil, err
	}
	r := bufio.NewReaderSize(conn, 64<<10)
	err = rdpCredSSP(conn, r, auth, key)
	auth.Close()
	if err != nil {
		return nil, err
	}
	if _, err := conn.Write(rdpConnectionRequest(rdpProtocolHybrid | rdpProtocolSSL)); err != nil {
		return nil, fmt.Errorf("could not send the console connection request: %w", err)
	}
	confirm, _, err := rdpReadPDU(r)
	if err != nil {
		return nil, fmt.Errorf("the host closed the console connection after signing in: %w", err)
	}
	protocol, err := rdpParseConnectionConfirm(confirm)
	if err != nil {
		return nil, err
	}
	c := &rdpClient{conn: conn, r: r, frame: frame, pointers: map[int]rdpPointer{}}
	c.palette = rdpDefaultPalette()
	width, height := cfg.Width, cfg.Height
	if width <= 0 || height <= 0 {
		width, height = 1024, 768
	}
	name, _ := os.Hostname()
	if err := c.sendX224(rdpConnectInitial(rdpClientSettings{Width: width, Height: height, ColorDepth: rdpDepth, ClientName: name, Protocol: protocol})); err != nil {
		return nil, err
	}
	data, err := c.readX224()
	if err != nil {
		return nil, err
	}
	server, err := rdpParseConnectResponse(data)
	if err != nil {
		return nil, err
	}
	c.io = server.IOChannel
	if err := c.sendX224(rdpErectDomain()); err != nil {
		return nil, err
	}
	if err := c.sendX224(rdpAttachUser()); err != nil {
		return nil, err
	}
	if data, err = c.readX224(); err != nil {
		return nil, err
	}
	if c.user, err = rdpParseAttachConfirm(data); err != nil {
		return nil, err
	}
	for _, channel := range []uint16{c.user, c.io} {
		if err := c.sendX224(rdpChannelJoin(c.user, channel)); err != nil {
			return nil, err
		}
		if data, err = c.readX224(); err != nil {
			return nil, err
		}
		if err := rdpParseJoinConfirm(data); err != nil {
			return nil, err
		}
	}
	if err := c.sendIO(rdpClientInfo("", "")); err != nil {
		return nil, err
	}
	// licensing (often skipped by the host), then Demand Active
	for i := 0; ; i++ {
		if i > 20 {
			return nil, errors.New("the Hyper-V host did not start the console session")
		}
		payload, err := c.readIO()
		if err != nil {
			return nil, err
		}
		if rdpIsShareControl(payload) {
			kind := binary.LittleEndian.Uint16(payload[2:]) & 0x0F
			if kind == rdpPDUDemandActive {
				if err := c.activate(payload[6:]); err != nil {
					return nil, err
				}
				break
			}
			continue
		}
		if err := rdpCheckLicense(payload); err != nil {
			return nil, err
		}
	}
	raw.SetDeadline(time.Time{})
	ok = true
	return c, nil
}

// rdpIsShareControl tells a share control PDU (totalLength, pduType with
// the version bit) from a PDU with a security header (licensing).
func rdpIsShareControl(p []byte) bool {
	if len(p) < 6 {
		return false
	}
	kind := binary.LittleEndian.Uint16(p[2:])
	return kind&0xFFF0 == 0x0010 && int(binary.LittleEndian.Uint16(p)) <= len(p)
}

// rdpCheckLicense accepts the "valid client" licensing message; a real
// license exchange is not something a VM console needs.
func rdpCheckLicense(p []byte) error {
	r := &rdpReader{b: p}
	flags := r.u16()
	r.u16()
	if flags&0x0080 == 0 {
		return nil // something else before Demand Active; ignore it
	}
	msgType := r.u8()
	r.u8()
	r.u16()
	if msgType == 0xFF {
		code := r.u32()
		if code == 7 || r.err != nil { // STATUS_VALID_CLIENT
			return nil
		}
		return fmt.Errorf("the Hyper-V host refused the console's licensing (error %d)", code)
	}
	return errors.New("the Hyper-V host asked for a Remote Desktop license, which its VM console does not need; the console was not opened that way")
}

func (c *rdpClient) write(b []byte) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	c.conn.SetWriteDeadline(time.Now().Add(15 * time.Second))
	_, err := c.conn.Write(b)
	return err
}

func (c *rdpClient) sendX224(data []byte) error { return c.write(rdpDataTPDU(data)) }

func (c *rdpClient) sendIO(data []byte) error {
	return c.sendX224(rdpSendData(c.user, c.io, data))
}

func (c *rdpClient) readX224() ([]byte, error) {
	for {
		data, fast, err := rdpReadPDU(c.r)
		if err != nil {
			return nil, err
		}
		if fast {
			continue
		}
		return rdpX224Data(data)
	}
}

// readIO returns the next payload on any MCS channel during the connection
// sequence.
func (c *rdpClient) readIO() ([]byte, error) {
	for {
		data, err := c.readX224()
		if err != nil {
			return nil, err
		}
		_, payload, ok, err := rdpParseMCSData(data)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, errors.New("the Hyper-V host closed the console connection")
		}
		return payload, nil
	}
}

// activate answers a Demand Active (at the start, and again after the VM
// changes its screen size).
func (c *rdpClient) activate(body []byte) error {
	caps, err := rdpParseDemandActive(body)
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.caps = caps
	c.shareID = caps.ShareID
	resize := c.onResize
	c.mu.Unlock()
	c.frame.Resize(caps.Width, caps.Height)
	if resize != nil {
		resize(caps.Width, caps.Height)
	}
	depth := caps.BitsPerPixel
	if depth != 8 && depth != 15 && depth != 16 && depth != 24 {
		depth = rdpDepth
	}
	for _, pdu := range [][]byte{
		rdpConfirmActive(caps.ShareID, c.user, caps.Width, caps.Height, depth),
		rdpSynchronize(caps.ShareID, c.user),
		rdpControl(caps.ShareID, c.user, 4), // cooperate
		rdpControl(caps.ShareID, c.user, 1), // request control
		rdpFontList(caps.ShareID, c.user),
	} {
		if err := c.sendIO(pdu); err != nil {
			return err
		}
	}
	return nil
}

// Run shows updates until the connection ends.
func (c *rdpClient) Run(ctx context.Context) error {
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			c.Close()
		case <-done:
		}
	}()
	for {
		data, fast, err := rdpReadPDU(c.r)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return c.endError(err)
		}
		if fast {
			if err := c.fastPath(data); err != nil {
				return err
			}
			continue
		}
		tpdu, err := rdpX224Data(data)
		if err != nil {
			return err
		}
		_, payload, ok, err := rdpParseMCSData(tpdu)
		if err != nil {
			return err
		}
		if !ok {
			return c.endError(errors.New("the Hyper-V host closed the console connection"))
		}
		if err := c.slowPath(payload); err != nil {
			return err
		}
	}
}

// endError explains why the host ended the session when it said so.
func (c *rdpClient) endError(err error) error {
	switch c.errInfo {
	case 0, 1, 2, 3, 0x0C, 0x0B:
		return err
	}
	return fmt.Errorf("the Hyper-V host ended the console session (code 0x%X)", c.errInfo)
}

func (c *rdpClient) slowPath(payload []byte) error {
	for len(payload) >= 6 {
		total := int(binary.LittleEndian.Uint16(payload))
		if total == 0x8000 { // flow control PDU
			if len(payload) < 8 {
				return nil
			}
			payload = payload[8:]
			continue
		}
		if total < 6 || total > len(payload) {
			total = len(payload)
		}
		pdu := payload[:total]
		payload = payload[total:]
		kind := binary.LittleEndian.Uint16(pdu[2:]) & 0x0F
		body := pdu[6:]
		switch kind {
		case rdpPDUDemandActive:
			if err := c.activate(body); err != nil {
				return err
			}
		case rdpPDUData:
			if err := c.shareData(body); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *rdpClient) shareData(body []byte) error {
	r := &rdpReader{b: body}
	r.u32() // shareId
	r.u8()
	r.u8()
	r.u16()
	kind := r.u8()
	compressed := r.u8()
	r.u16()
	if r.err != nil {
		return nil
	}
	if compressed&0x20 != 0 {
		return errors.New("the Hyper-V host sent compressed data, which this console did not ask for")
	}
	switch kind {
	case rdpData2Update:
		return c.update(r.rest())
	case rdpData2Pointer:
		pr := &rdpReader{b: r.rest()}
		msg := pr.u16()
		pr.u16()
		switch msg {
		case 1: // system pointer
			if pr.u32() == 0 {
				c.hidePointer()
			} else {
				c.showPointer(rdpDefaultPointer())
			}
		case 6:
			c.pointer(pr, 24)
		case 7:
			c.cachedPointer(int(pr.u16()))
		case 8:
			c.pointer(pr, int(pr.u16()))
		}
	case rdpData2ErrorInfo:
		c.errInfo = r.u32()
	}
	return nil
}

// update handles TS_UPDATE data that starts with its updateType.
func (c *rdpClient) update(data []byte) error {
	r := &rdpReader{b: data}
	switch r.u16() {
	case 1: // bitmap
		bitmaps, err := rdpParseBitmapUpdate(r)
		if err != nil {
			return err
		}
		return c.draw(bitmaps)
	case 2: // palette
		r.u16()
		count := int(r.u32())
		for i := 0; i < count && i < 256 && r.err == nil; i++ {
			rgb := r.bytes(3)
			if rgb != nil {
				c.palette[i] = uint32(rgb[0])<<16 | uint32(rgb[1])<<8 | uint32(rgb[2])
			}
		}
	}
	return nil
}

func (c *rdpClient) draw(bitmaps []rdpBitmap) error {
	for _, b := range bitmaps {
		pixels, err := rdpBitmapPixels(b, &c.palette)
		if err != nil {
			return err
		}
		w := b.Right - b.Left + 1
		h := b.Bottom - b.Top + 1
		if w <= 0 || h <= 0 {
			continue
		}
		if w > b.Width {
			w = b.Width
		}
		if h > b.Height {
			h = b.Height
		}
		if w != b.Width {
			cropped := make([]uint32, w*h)
			for row := 0; row < h; row++ {
				copy(cropped[row*w:(row+1)*w], pixels[row*b.Width:])
			}
			pixels = cropped
		}
		c.frame.SetPixels(b.Left, b.Top, w, h, pixels)
	}
	c.mu.Lock()
	c.updates++
	c.mu.Unlock()
	return nil
}

// fastPath handles a fast-path output PDU's updates.
func (c *rdpClient) fastPath(data []byte) error {
	r := &rdpReader{b: data}
	for r.left() > 0 && r.err == nil {
		header := r.u8()
		code := header & 0x0F
		frag := (header >> 4) & 3
		if (header>>6)&2 != 0 {
			r.u8()
			return errors.New("the Hyper-V host sent compressed data, which this console did not ask for")
		}
		size := int(r.u16())
		body := r.bytes(size)
		if r.err != nil {
			return r.err
		}
		switch frag {
		case 2: // first
			c.fragment = append(c.fragment[:0], body...)
			continue
		case 3: // next
			c.fragment = append(c.fragment, body...)
			continue
		case 1: // last
			body = append(c.fragment, body...)
			c.fragment = nil
		}
		switch code {
		case 1, 2: // bitmap, palette (with their updateType)
			if err := c.update(body); err != nil {
				return err
			}
		case 5:
			c.hidePointer()
		case 6:
			c.showPointer(rdpDefaultPointer())
		case 9:
			c.pointer(&rdpReader{b: body}, 24)
		case 10:
			pr := &rdpReader{b: body}
			c.cachedPointer(int(pr.u16()))
		case 11:
			pr := &rdpReader{b: body}
			c.pointer(pr, int(pr.u16()))
		}
	}
	return nil
}

func (c *rdpClient) pointer(r *rdpReader, bpp int) {
	p, err := rdpParsePointer(r, bpp)
	if err != nil {
		return
	}
	c.pointers[p.Index] = p
	c.showPointer(p)
}

func (c *rdpClient) cachedPointer(index int) {
	if p, ok := c.pointers[index]; ok {
		c.showPointer(p)
	}
}

func (c *rdpClient) hidePointer() {
	c.showPointer(rdpPointer{Width: 1, Height: 1, RGBA: make([]byte, 4)})
}

func (c *rdpClient) showPointer(p rdpPointer) {
	c.mu.Lock()
	cb := c.onCursor
	c.mu.Unlock()
	if cb != nil {
		cb(p.Width, p.Height, p.HotX, p.HotY, p.RGBA)
	}
}

// sendInput sends events fast path when the host offers it.
func (c *rdpClient) sendInput(events []rdpInputEvent) error {
	c.mu.Lock()
	caps, share := c.caps, c.shareID
	c.mu.Unlock()
	for len(events) > 0 {
		n := len(events)
		if n > 15 {
			n = 15
		}
		var err error
		if caps.FastPathInput {
			err = c.write(rdpFastPathInput(events[:n]))
		} else {
			err = c.sendIO(rdpSlowPathInput(share, c.user, events[:n]))
		}
		if err != nil {
			return err
		}
		events = events[n:]
	}
	return nil
}

// Key sends a key by its scancode, or as a Unicode character when it has
// none and the host takes Unicode input.
func (c *rdpClient) Key(keysym uint32, down bool) error {
	if code, ok := rdpScancodeFor(keysym); ok {
		return c.sendInput([]rdpInputEvent{{Kind: 's', Code: code & 0xFF, Extended: code&0xE000 != 0, Release: !down}})
	}
	c.mu.Lock()
	unicode := c.caps.UnicodeInput
	c.mu.Unlock()
	if unicode && keysym >= 0x20 && keysym < 0xFF00 {
		r := keysym
		if keysym >= 0x01000000 {
			r = keysym - 0x01000000
		}
		if r <= 0xFFFF {
			return c.sendInput([]rdpInputEvent{{Kind: 'u', Code: uint16(r), Release: !down}})
		}
	}
	return nil
}

// Pointer takes RFB-style buttons (1 left, 2 middle, 4 right, 8 wheel up,
// 16 wheel down) and sends what changed.
func (c *rdpClient) Pointer(x, y int, buttons byte) error {
	c.mu.Lock()
	prev := c.buttons
	c.buttons = buttons
	w, h := c.caps.Width, c.caps.Height
	c.mu.Unlock()
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if w > 0 && x >= w {
		x = w - 1
	}
	if h > 0 && y >= h {
		y = h - 1
	}
	at := func(flags uint16) rdpInputEvent {
		return rdpInputEvent{Kind: 'm', Flags: flags, X: uint16(x), Y: uint16(y)}
	}
	events := []rdpInputEvent{at(rdpPtrMove)}
	for _, b := range []struct {
		bit  byte
		flag uint16
	}{{1, rdpPtrButton1}, {4, rdpPtrButton2}, {2, rdpPtrButton3}} {
		if (prev^buttons)&b.bit != 0 {
			flag := b.flag
			if buttons&b.bit != 0 {
				flag |= rdpPtrDown
			}
			events = append(events, at(flag))
		}
	}
	if buttons&8 != 0 && prev&8 == 0 {
		events = append(events, at(rdpPtrWheel|0x0078))
	}
	if buttons&16 != 0 && prev&16 == 0 {
		events = append(events, at(rdpPtrWheel|rdpPtrWheelNeg|0x0088))
	}
	return c.sendInput(events)
}

// Refresh asks the host to send the whole screen again.
func (c *rdpClient) Refresh() error {
	c.mu.Lock()
	share, w, h := c.shareID, c.caps.Width, c.caps.Height
	c.mu.Unlock()
	return c.sendIO(rdpRefreshRect(share, c.user, w, h))
}

func (c *rdpClient) Updates() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.updates
}

func (c *rdpClient) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	c.mu.Unlock()
	// Disconnect Provider Ultimatum (user requested), best effort
	c.wmu.Lock()
	c.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	c.conn.Write(rdpDataTPDU([]byte{0x21, 0x80}))
	c.wmu.Unlock()
	return c.conn.Close()
}

// rdpDefaultPalette is the system palette's start (grey ramp otherwise),
// used until the host sends a palette at 8 bits a pixel.
func rdpDefaultPalette() [256]uint32 {
	var p [256]uint32
	for i := range p {
		v := uint32(i)
		p[i] = v<<16 | v<<8 | v
	}
	return p
}

// rdpScancodeFor maps an X keysym to a set-1 scancode (0xE0xx when
// extended), through the same virtual-key table the WMI console uses.
func rdpScancodeFor(keysym uint32) (uint16, bool) {
	switch keysym {
	case 0xffe2: // right Shift
		return 0x36, true
	case 0xffe4: // right Ctrl
		return 0xE01D, true
	case 0xffea, 0xfe03: // right Alt, AltGr
		return 0xE038, true
	case 0xff8d: // keypad Enter
		return 0xE01C, true
	}
	vk := consoleKeysymToVK(keysym)
	if vk == 0 {
		return 0, false
	}
	code, ok := rdpVKScancodes[vk]
	return code, ok
}

var rdpVKScancodes = func() map[int]uint16 {
	m := map[int]uint16{
		0x08: 0x0E, 0x09: 0x0F, 0x0D: 0x1C, 0x13: 0x45, 0x14: 0x3A, 0x1B: 0x01, 0x20: 0x39,
		0x21: 0xE049, 0x22: 0xE051, 0x23: 0xE04F, 0x24: 0xE047,
		0x25: 0xE04B, 0x26: 0xE048, 0x27: 0xE04D, 0x28: 0xE050,
		0x2C: 0xE037, 0x2D: 0xE052, 0x2E: 0xE053,
		0x5B: 0xE05B, 0x5C: 0xE05C, 0x5D: 0xE05D,
		0x6A: 0x37, 0x6B: 0x4E, 0x6D: 0x4A, 0x6E: 0x53, 0x6F: 0xE035,
		0x90: 0x45, 0x91: 0x46,
		0xA0: 0x2A, 0xA1: 0x36, 0xA2: 0x1D, 0xA3: 0xE01D, 0xA4: 0x38, 0xA5: 0xE038,
		0xBA: 0x27, 0xBB: 0x0D, 0xBC: 0x33, 0xBD: 0x0C, 0xBE: 0x34, 0xBF: 0x35, 0xC0: 0x29,
		0xDB: 0x1A, 0xDC: 0x2B, 0xDD: 0x1B, 0xDE: 0x28,
		0x7A: 0x57, 0x7B: 0x58, 0x87: 0x76,
	}
	letters := []uint16{0x1E, 0x30, 0x2E, 0x20, 0x12, 0x21, 0x22, 0x23, 0x17, 0x24, 0x25, 0x26, 0x32, 0x31, 0x18, 0x19, 0x10, 0x13, 0x1F, 0x14, 0x16, 0x2F, 0x11, 0x2D, 0x15, 0x2C}
	for i, code := range letters {
		m['A'+i] = code
	}
	for i := 1; i <= 9; i++ {
		m['0'+i] = uint16(0x01 + i)
	}
	m['0'] = 0x0B
	for i := 0; i < 10; i++ { // F1 to F10
		m[0x70+i] = uint16(0x3B + i)
	}
	for i := 0; i < 11; i++ { // F13 to F23
		m[0x7C+i] = uint16(0x64 + i)
	}
	pad := []uint16{0x52, 0x4F, 0x50, 0x51, 0x4B, 0x4C, 0x4D, 0x47, 0x48, 0x49}
	for i, code := range pad {
		m[0x60+i] = code
	}
	return m
}()
