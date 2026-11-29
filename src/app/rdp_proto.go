package main

// A small RDP client for the console of a Hyper-V VM: the same connection
// Virtual Machine Connection makes (TCP 2179 on the host, the VM's ID as
// the pre-connection blob, TLS and CredSSP, then an ordinary RDP session).
// It asks only for plain bitmap updates (no drawing orders, no caches, no
// graphics pipeline), so the host sends just the screen areas that change,
// at full resolution. Message layouts follow the public specifications
// MS-RDPBCGR (core protocol), MS-RDPEPS (pre-connection PDU), MS-CSSP
// (CredSSP) and MS-RDPEGDI (bitmap codecs); nothing here comes from any other
// RDP implementation. This file holds the encoders and parsers.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"unicode/utf16"
)

// rdpWriter builds little-endian messages.
type rdpWriter struct{ bytes.Buffer }

func (w *rdpWriter) u8(v byte)       { w.WriteByte(v) }
func (w *rdpWriter) u16(v uint16)    { _ = binary.Write(&w.Buffer, binary.LittleEndian, v) }
func (w *rdpWriter) u32(v uint32)    { _ = binary.Write(&w.Buffer, binary.LittleEndian, v) }
func (w *rdpWriter) be16(v uint16)   { _ = binary.Write(&w.Buffer, binary.BigEndian, v) }
func (w *rdpWriter) zero(n int)      { w.Write(make([]byte, n)) }
func (w *rdpWriter) raw(b []byte)    { w.Write(b) }
func (w *rdpWriter) utf16z(s string) { w.raw(rdpUTF16(s, true)) }

// rdpUTF16 encodes s as UTF-16LE, with a terminating NUL when asked.
func rdpUTF16(s string, nul bool) []byte {
	units := utf16.Encode([]rune(s))
	if nul {
		units = append(units, 0)
	}
	out := make([]byte, len(units)*2)
	for i, u := range units {
		binary.LittleEndian.PutUint16(out[i*2:], u)
	}
	return out
}

// rdpFixedUTF16 writes s as UTF-16LE into exactly size bytes (NUL padded,
// always leaving room for a terminating NUL).
func rdpFixedUTF16(s string, size int) []byte {
	out := make([]byte, size)
	b := rdpUTF16(s, false)
	if len(b) > size-2 {
		b = b[:size-2]
	}
	copy(out, b)
	return out
}

// rdpReader reads little-endian fields and remembers the first short read.
type rdpReader struct {
	b   []byte
	off int
	err error
}

func (r *rdpReader) need(n int) bool {
	if r.err != nil {
		return false
	}
	if n < 0 || r.off+n > len(r.b) {
		r.err = errors.New("the RDP message is shorter than its fields")
		return false
	}
	return true
}

func (r *rdpReader) u8() byte {
	if !r.need(1) {
		return 0
	}
	v := r.b[r.off]
	r.off++
	return v
}

func (r *rdpReader) u16() uint16 {
	if !r.need(2) {
		return 0
	}
	v := binary.LittleEndian.Uint16(r.b[r.off:])
	r.off += 2
	return v
}

func (r *rdpReader) be16() uint16 {
	if !r.need(2) {
		return 0
	}
	v := binary.BigEndian.Uint16(r.b[r.off:])
	r.off += 2
	return v
}

func (r *rdpReader) u32() uint32 {
	if !r.need(4) {
		return 0
	}
	v := binary.LittleEndian.Uint32(r.b[r.off:])
	r.off += 4
	return v
}

func (r *rdpReader) bytes(n int) []byte {
	if !r.need(n) {
		return nil
	}
	v := r.b[r.off : r.off+n]
	r.off += n
	return v
}

func (r *rdpReader) skip(n int)   { r.bytes(n) }
func (r *rdpReader) left() int    { return len(r.b) - r.off }
func (r *rdpReader) rest() []byte { return r.bytes(r.left()) }

// --- Pre-connection PDU (MS-RDPEPS 2.2.1.2) -------------------------------

// rdpPreconnectionPDU is RDP_PRECONNECTION_PDU_V2 carrying the blob (the VM's
// ID for a Hyper-V console). It is sent before anything else.
func rdpPreconnectionPDU(blob string) []byte {
	text := rdpUTF16(blob, true)
	var w rdpWriter
	w.u32(uint32(16 + 2 + len(text))) // cbSize
	w.u32(0)                          // Flags
	w.u32(2)                          // Version: PRECONNECTION_PDU_V2
	w.u32(0)                          // Id
	w.u16(uint16(len(text) / 2))      // cchPCB, NUL included
	w.raw(text)
	return w.Bytes()
}

// --- TPKT and X.224 data (MS-RDPBCGR 2.2.1.1) --------------------------------

// rdpProtocolHybrid is CredSSP over TLS, the only security port 2179 offers.
// The Hyper-V console endpoint takes no X.224 security negotiation before
// TLS: after the pre-connection PDU the client starts TLS and CredSSP at
// once (mstsc needs "negotiate security layer:i:0" for it). Once CredSSP has
// finished, the client sends the X.224 Connection Request inside TLS and
// waits for the Connection Confirm before MCS, as FreeRDP's vmconnect mode
// does (libfreerdp/core/rdp.c, NLA_STATE_POST_NEGO).
const (
	rdpProtocolSSL    = 1
	rdpProtocolHybrid = 2
)

// rdpConnectionRequest is the X.224 Connection Request with an RDP
// Negotiation Request for the given protocols (MS-RDPBCGR 2.2.1.1).
func rdpConnectionRequest(protocols uint32) []byte {
	tpdu := []byte{14, 0xE0, 0, 0, 0, 0, 0, 1, 0, 8, 0}
	tpdu = binary.LittleEndian.AppendUint32(tpdu, protocols)
	return rdpTPKT(tpdu)
}

// rdpParseConnectionConfirm reads the X.224 Connection Confirm (the TPDU
// rdpReadPDU returned) and gives the protocol the server selected.
func rdpParseConnectionConfirm(tpdu []byte) (uint32, error) {
	if len(tpdu) < 7 || tpdu[1]&0xF0 != 0xD0 {
		return 0, errors.New("the host did not confirm the console connection (no X.224 Connection Confirm)")
	}
	neg := tpdu[7:]
	if len(neg) < 8 {
		return rdpProtocolHybrid, nil
	}
	value := binary.LittleEndian.Uint32(neg[4:8])
	switch neg[0] {
	case 2:
		return value, nil
	case 3:
		return 0, fmt.Errorf("the host refused the console connection: %s", rdpNegFailureText(value))
	}
	return 0, fmt.Errorf("the host answered the console connection with an unknown negotiation message (type %d)", neg[0])
}

func rdpNegFailureText(code uint32) string {
	switch code {
	case 1:
		return "it requires TLS (SSL_REQUIRED_BY_SERVER)"
	case 2:
		return "it does not allow TLS (SSL_NOT_ALLOWED_BY_SERVER)"
	case 3:
		return "it has no certificate for TLS (SSL_CERT_NOT_ON_SERVER)"
	case 4:
		return "the requested security is not supported (INCONSISTENT_FLAGS)"
	case 5:
		return "it requires Network Level Authentication (HYBRID_REQUIRED_BY_SERVER)"
	case 6:
		return "it requires TLS with user authentication (SSL_WITH_USER_AUTH_REQUIRED_BY_SERVER)"
	}
	return fmt.Sprintf("failure code %d", code)
}

// rdpTPKT wraps an X.224 TPDU.
func rdpTPKT(payload []byte) []byte {
	out := make([]byte, 4+len(payload))
	out[0] = 3
	binary.BigEndian.PutUint16(out[2:], uint16(len(out)))
	copy(out[4:], payload)
	return out
}

// rdpDataTPDU wraps data in an X.224 Data TPDU inside a TPKT.
func rdpDataTPDU(data []byte) []byte {
	return rdpTPKT(append([]byte{2, 0xF0, 0x80}, data...))
}

// rdpReadPDU reads one TPKT (fastPath false) or fast-path (fastPath true) PDU.
// For a TPKT the X.224 header is returned with it.
func rdpReadPDU(r io.Reader) (data []byte, fastPath bool, err error) {
	var head [2]byte
	if _, err = io.ReadFull(r, head[:]); err != nil {
		return nil, false, err
	}
	if head[0] == 3 {
		var more [2]byte
		if _, err = io.ReadFull(r, more[:]); err != nil {
			return nil, false, err
		}
		size := int(binary.BigEndian.Uint16(more[:]))
		if size < 4 {
			return nil, false, errors.New("the server sent a TPKT that is too short")
		}
		data = make([]byte, size-4)
		_, err = io.ReadFull(r, data)
		return data, false, err
	}
	if head[0]&3 != 0 {
		return nil, false, fmt.Errorf("the server sent an RDP message this console does not know (0x%02x)", head[0])
	}
	if head[0]&0xC0 != 0 {
		return nil, false, errors.New("the server sent encrypted fast-path data, which this console did not ask for")
	}
	size := int(head[1])
	used := 2
	if size&0x80 != 0 {
		var low [1]byte
		if _, err = io.ReadFull(r, low[:]); err != nil {
			return nil, true, err
		}
		size = (size&0x7F)<<8 | int(low[0])
		used = 3
	}
	if size < used {
		return nil, true, errors.New("the server sent a fast-path message that is too short")
	}
	data = make([]byte, size-used)
	_, err = io.ReadFull(r, data)
	return data, true, err
}

// rdpX224Data strips the X.224 Data TPDU header.
func rdpX224Data(tpdu []byte) ([]byte, error) {
	if len(tpdu) < 3 || tpdu[1] != 0xF0 {
		return nil, errors.New("the server sent an X.224 message that is not data")
	}
	return tpdu[3:], nil
}

// --- BER and PER for MCS (T.125) and GCC (T.124) ----------------------------

func berLength(n int) []byte {
	switch {
	case n < 0x80:
		return []byte{byte(n)}
	case n < 0x100:
		return []byte{0x81, byte(n)}
	default:
		return []byte{0x82, byte(n >> 8), byte(n)}
	}
}

func berTLV(tag []byte, value []byte) []byte {
	out := append([]byte{}, tag...)
	out = append(out, berLength(len(value))...)
	return append(out, value...)
}

func berInteger(v int) []byte {
	var b []byte
	switch {
	case v < 0x80:
		b = []byte{byte(v)}
	case v < 0x8000:
		b = []byte{byte(v >> 8), byte(v)}
	case v < 0x800000:
		b = []byte{byte(v >> 16), byte(v >> 8), byte(v)}
	default:
		b = []byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)}
	}
	return berTLV([]byte{0x02}, b)
}

func berDomainParameters(values ...int) []byte {
	var body []byte
	for _, v := range values {
		body = append(body, berInteger(v)...)
	}
	return berTLV([]byte{0x30}, body)
}

func perLength(n int) []byte {
	if n < 0x80 {
		return []byte{byte(n)}
	}
	return []byte{byte(0x80 | n>>8), byte(n)}
}

// rdpClientSettings are what this console tells the server about itself.
type rdpClientSettings struct {
	Width, Height int
	ColorDepth    int // 15, 16 or 24
	ClientName    string
	Protocol      uint32 // the security protocol in use
}

// rdpClientDataBlocks are the client's GCC user data: core, security,
// network (no channels) and cluster.
func rdpClientDataBlocks(s rdpClientSettings) []byte {
	var core rdpWriter
	core.u32(0x00080004) // RDP 5.0 and later
	core.u16(uint16(s.Width))
	core.u16(uint16(s.Height))
	core.u16(0xCA01) // RNS_UD_COLOR_8BPP (superseded below)
	core.u16(0xAA03) // RNS_UD_SAS_DEL
	core.u32(0x409)  // US keyboard layout
	core.u32(2600)   // client build
	core.raw(rdpFixedUTF16(s.ClientName, 32))
	core.u32(4)  // IBM enhanced (101- or 102-key) keyboard
	core.u32(0)  // subtype
	core.u32(12) // function keys
	core.zero(64)
	core.u16(0xCA01) // postBeta2ColorDepth
	core.u16(1)      // clientProductId
	core.u32(0)      // serialNumber
	core.u16(uint16(s.ColorDepth))
	core.u16(0x0001 | 0x0002 | 0x0004) // 24, 16 and 15 bpp supported
	core.u16(0x0001)                   // RNS_UD_CS_SUPPORT_ERRINFO_PDU
	core.zero(64)                      // clientDigProductId
	core.u8(0)                         // connectionType
	core.u8(0)                         // pad
	core.u32(s.Protocol)               // serverSelectedProtocol
	var w rdpWriter
	block := func(kind uint16, body []byte) {
		w.u16(kind)
		w.u16(uint16(4 + len(body)))
		w.raw(body)
	}
	block(0xC001, core.Bytes())
	block(0xC002, make([]byte, 8)) // no RDP encryption: TLS protects the session
	block(0xC003, make([]byte, 4)) // no static virtual channels
	cluster := make([]byte, 8)
	binary.LittleEndian.PutUint32(cluster, 0x0D) // redirection supported, version 4
	block(0xC004, cluster)
	return w.Bytes()
}

// rdpConnectInitial is the MCS Connect Initial carrying the GCC Conference
// Create Request with the client data blocks.
func rdpConnectInitial(s rdpClientSettings) []byte {
	user := rdpClientDataBlocks(s)
	var gcc []byte
	gcc = append(gcc, 0x00, 0x05, 0x00, 0x14, 0x7C, 0x00, 0x01) // T.124 object identifier
	gcc = append(gcc, perLength(len(user)+14)...)
	gcc = append(gcc, 0x00, 0x08, 0x00, 0x10, 0x00, 0x01, 0xC0, 0x00)
	gcc = append(gcc, 'D', 'u', 'c', 'a')
	gcc = append(gcc, perLength(len(user))...)
	gcc = append(gcc, user...)
	var body []byte
	body = append(body, berTLV([]byte{0x04}, []byte{1})...)
	body = append(body, berTLV([]byte{0x04}, []byte{1})...)
	body = append(body, berTLV([]byte{0x01}, []byte{0xFF})...)
	body = append(body, berDomainParameters(34, 2, 0, 1, 0, 1, 0xFFFF, 2)...)
	body = append(body, berDomainParameters(1, 1, 1, 1, 0, 1, 0x420, 2)...)
	body = append(body, berDomainParameters(0xFFFF, 0xFC17, 0xFFFF, 1, 0, 1, 0xFFFF, 2)...)
	body = append(body, berTLV([]byte{0x04}, gcc)...)
	return berTLV([]byte{0x7F, 0x65}, body)
}

// rdpServerData is what the MCS Connect Response says.
type rdpServerData struct {
	IOChannel  uint16
	Channels   []uint16
	MsgChannel uint16
	Version    uint32
}

// rdpParseConnectResponse reads the MCS Connect Response and the server
// data blocks inside it.
func rdpParseConnectResponse(data []byte) (rdpServerData, error) {
	var out rdpServerData
	if len(data) < 2 || data[0] != 0x7F || data[1] != 0x66 {
		return out, errors.New("the server did not answer the MCS connection")
	}
	// result ENUMERATED follows the tag and length
	i := 2
	if data[i]&0x80 != 0 {
		i += 1 + int(data[i]&0x7F)
	} else {
		i++
	}
	if i+3 > len(data) || data[i] != 0x0A || data[i+1] != 1 {
		return out, errors.New("the MCS connection answer was not understood")
	}
	if data[i+2] != 0 {
		return out, fmt.Errorf("the server refused the MCS connection (result %d)", data[i+2])
	}
	at := bytes.Index(data, []byte("McDn"))
	if at < 0 {
		return out, errors.New("the server's connection data is missing")
	}
	i = at + 4
	if i >= len(data) {
		return out, errors.New("the server's connection data is cut short")
	}
	size := int(data[i])
	i++
	if size&0x80 != 0 {
		if i >= len(data) {
			return out, errors.New("the server's connection data is cut short")
		}
		size = (size&0x7F)<<8 | int(data[i])
		i++
	}
	blocks := data[i:]
	if size < len(blocks) {
		blocks = blocks[:size]
	}
	r := &rdpReader{b: blocks}
	for r.left() >= 4 && r.err == nil {
		kind := r.u16()
		length := int(r.u16())
		if length < 4 {
			break
		}
		body := &rdpReader{b: r.bytes(length - 4)}
		switch kind {
		case 0x0C01: // SC_CORE
			out.Version = body.u32()
		case 0x0C03: // SC_NET
			out.IOChannel = body.u16()
			count := int(body.u16())
			for n := 0; n < count && body.err == nil; n++ {
				out.Channels = append(out.Channels, body.u16())
			}
		case 0x0C04: // SC_MCS_MSGCHANNEL
			out.MsgChannel = body.u16()
		}
	}
	if out.IOChannel == 0 {
		out.IOChannel = 1003
	}
	return out, nil
}

// MCS domain PDUs (PER, T.125).
func rdpErectDomain() []byte { return []byte{0x04, 0x01, 0x00, 0x01, 0x00} }
func rdpAttachUser() []byte  { return []byte{0x28} }
func rdpChannelJoin(user, channel uint16) []byte {
	return []byte{0x38, byte((user - 1001) >> 8), byte(user - 1001), byte(channel >> 8), byte(channel)}
}

// rdpParseAttachConfirm returns the user channel the server gave.
func rdpParseAttachConfirm(data []byte) (uint16, error) {
	if len(data) < 2 || data[0]>>2 != 11 {
		return 0, errors.New("the server did not answer the MCS attach request")
	}
	if data[1] != 0 {
		return 0, fmt.Errorf("the server refused the MCS attach request (result %d)", data[1])
	}
	if data[0]&2 == 0 || len(data) < 4 {
		return 0, errors.New("the server gave no MCS user channel")
	}
	return 1001 + binary.BigEndian.Uint16(data[2:]), nil
}

func rdpParseJoinConfirm(data []byte) error {
	if len(data) < 2 || data[0]>>2 != 15 {
		return errors.New("the server did not answer the MCS channel join")
	}
	if data[1] != 0 {
		return fmt.Errorf("the server refused to join an MCS channel (result %d)", data[1])
	}
	return nil
}

// rdpSendData wraps data in an MCS Send Data Request.
func rdpSendData(user, channel uint16, data []byte) []byte {
	out := []byte{0x64, byte((user - 1001) >> 8), byte(user - 1001), byte(channel >> 8), byte(channel), 0x70}
	out = append(out, perLength(len(data))...)
	return append(out, data...)
}

// rdpParseMCSData reads an MCS Send Data Indication; ok is false for a
// Disconnect Provider Ultimatum.
func rdpParseMCSData(data []byte) (channel uint16, payload []byte, ok bool, err error) {
	if len(data) < 1 {
		return 0, nil, false, errors.New("the server sent an empty MCS message")
	}
	switch data[0] >> 2 {
	case 26: // SendDataIndication
	case 8: // DisconnectProviderUltimatum
		return 0, nil, false, nil
	default:
		return 0, nil, false, fmt.Errorf("the server sent an MCS message this console does not know (%d)", data[0]>>2)
	}
	if len(data) < 7 {
		return 0, nil, false, errors.New("the server sent a short MCS message")
	}
	channel = binary.BigEndian.Uint16(data[3:])
	i := 6
	size := int(data[i])
	i++
	if size&0x80 != 0 {
		if i >= len(data) {
			return 0, nil, false, errors.New("the server sent a short MCS message")
		}
		size = (size&0x7F)<<8 | int(data[i])
		i++
	}
	if i+size > len(data) {
		return 0, nil, false, errors.New("the server sent a short MCS message")
	}
	return channel, data[i : i+size], true, nil
}

// --- Client Info PDU (MS-RDPBCGR 2.2.1.11) ---------------------------------

// rdpClientInfo carries no account: CredSSP already signed in, and the
// console of a Hyper-V VM does not start a Windows session.
func rdpClientInfo(domain, user string) []byte {
	var w rdpWriter
	w.u16(0x0040) // SEC_INFO_PKT
	w.u16(0)
	w.u32(0) // CodePage
	w.u32(0x1 | 0x2 | 0x10 | 0x20 | 0x40 | 0x100)
	d, u := rdpUTF16(domain, false), rdpUTF16(user, false)
	w.u16(uint16(len(d)))
	w.u16(uint16(len(u)))
	w.u16(0) // password
	w.u16(0) // alternate shell
	w.u16(0) // working directory
	w.raw(d)
	w.u16(0)
	w.raw(u)
	w.u16(0)
	w.u16(0)
	w.u16(0)
	w.u16(0)
	address := rdpUTF16("0.0.0.0", true)
	w.u16(2) // AF_INET
	w.u16(uint16(len(address)))
	w.raw(address)
	dir := rdpUTF16("C:\\Windows\\System32\\mstscax.dll", true)
	w.u16(uint16(len(dir)))
	w.raw(dir)
	w.zero(172)                         // time zone
	w.u32(0)                            // session id
	w.u32(0x1 | 0x2 | 0x4 | 0x8 | 0x20) // no wallpaper, full-window drag, menu animations, themes or cursor shadow
	w.u16(0)                            // no auto-reconnect cookie
	return w.Bytes()
}

// --- Share control and data PDUs (MS-RDPBCGR 2.2.8, 2.2.9) ----------------

const (
	rdpPDUDemandActive  = 1
	rdpPDUConfirmActive = 3
	rdpPDUDeactivateAll = 6
	rdpPDUData          = 7
	rdpPDUServerRedir   = 10

	rdpData2Update      = 2
	rdpData2Control     = 20
	rdpData2Pointer     = 27
	rdpData2Input       = 28
	rdpData2Synchronize = 31
	rdpData2Refresh     = 33
	rdpData2Shutdown    = 36
	rdpData2SaveSession = 38
	rdpData2FontList    = 39
	rdpData2FontMap     = 40
	rdpData2ErrorInfo   = 47
)

func rdpShareControl(kind uint16, source uint16, body []byte) []byte {
	var w rdpWriter
	w.u16(uint16(6 + len(body)))
	w.u16(kind | 0x10)
	w.u16(source)
	w.raw(body)
	return w.Bytes()
}

func rdpShareData(shareID uint32, source uint16, kind byte, body []byte) []byte {
	var w rdpWriter
	w.u32(shareID)
	w.u8(0)
	w.u8(1) // STREAM_LOW
	w.u16(uint16(18 + len(body)))
	w.u8(kind)
	w.u8(0)
	w.u16(0)
	w.raw(body)
	return rdpShareControl(rdpPDUData, source, w.Bytes())
}

// rdpServerCaps is what the Demand Active says.
type rdpServerCaps struct {
	ShareID        uint32
	Width, Height  int
	BitsPerPixel   int
	FastPathInput  bool
	UnicodeInput   bool
	MouseX         bool
	FastPathOutput bool
}

func rdpParseDemandActive(body []byte) (rdpServerCaps, error) {
	var caps rdpServerCaps
	r := &rdpReader{b: body}
	caps.ShareID = r.u32()
	sourceLen := int(r.u16())
	r.u16() // lengthCombinedCapabilities
	r.skip(sourceLen)
	count := int(r.u16())
	r.u16()
	for n := 0; n < count && r.err == nil; n++ {
		kind := r.u16()
		length := int(r.u16())
		if length < 4 {
			break
		}
		set := &rdpReader{b: r.bytes(length - 4)}
		switch kind {
		case 1: // general
			set.skip(10)
			caps.FastPathOutput = set.u16()&0x1 != 0
		case 2: // bitmap
			caps.BitsPerPixel = int(set.u16())
			set.skip(6)
			caps.Width = int(set.u16())
			caps.Height = int(set.u16())
		case 13: // input
			flags := set.u16()
			caps.FastPathInput = flags&(0x8|0x20) != 0
			caps.UnicodeInput = flags&0x10 != 0
			caps.MouseX = flags&0x4 != 0
		}
	}
	if r.err != nil {
		return caps, r.err
	}
	if caps.Width <= 0 || caps.Height <= 0 {
		return caps, errors.New("the server did not say how large its screen is")
	}
	return caps, nil
}

// rdpConfirmActive answers the Demand Active with the client's capabilities:
// plain bitmap updates only, scancode, Unicode and fast-path input.
func rdpConfirmActive(shareID uint32, user uint16, width, height, depth int) []byte {
	var sets rdpWriter
	count := 0
	set := func(kind uint16, body []byte) {
		sets.u16(kind)
		sets.u16(uint16(4 + len(body)))
		sets.raw(body)
		count++
	}
	var b rdpWriter
	// general
	b.u16(1)      // OSMAJORTYPE_WINDOWS
	b.u16(3)      // OSMINORTYPE_WINDOWS_NT
	b.u16(0x0200) // TS_CAPS_PROTOCOLVERSION
	b.u16(0)
	b.u16(0)                        // generalCompressionTypes
	b.u16(0x0001 | 0x0004 | 0x0400) // fast-path output, long credentials, no bitmap compression header
	b.u16(0)
	b.u16(0)
	b.u16(0)
	b.u8(1) // refreshRectSupport
	b.u8(1) // suppressOutputSupport
	set(1, b.Bytes())
	b.Reset()
	// bitmap
	b.u16(uint16(depth))
	b.u16(1)
	b.u16(1)
	b.u16(1)
	b.u16(uint16(width))
	b.u16(uint16(height))
	b.u16(0)
	b.u16(1) // desktopResizeFlag
	b.u16(1) // bitmapCompressionFlag
	b.u8(0)
	b.u8(0)
	b.u16(1) // multipleRectangleSupport
	b.u16(0)
	set(2, b.Bytes())
	b.Reset()
	// order: no drawing orders at all, so the server sends bitmaps
	b.zero(16)
	b.u32(0)
	b.u16(1)
	b.u16(20)
	b.u16(0)
	b.u16(1)
	b.u16(0)
	b.u16(0x0002 | 0x0008 | 0x0020) // NEGOTIATEORDERSUPPORT, ZEROBOUNDSDELTASSUPPORT, COLORINDEXSUPPORT
	b.zero(32)
	b.u16(0)
	b.u16(0)
	b.u32(0)
	b.u32(0)
	b.u16(0)
	b.u16(0)
	b.u16(0)
	b.u16(0)
	set(3, b.Bytes())
	b.Reset()
	// bitmap cache rev. 1, empty
	b.zero(36)
	set(4, b.Bytes())
	b.Reset()
	// control
	b.u16(0)
	b.u16(0)
	b.u16(2)
	b.u16(2)
	set(5, b.Bytes())
	b.Reset()
	// activation
	b.zero(8)
	set(7, b.Bytes())
	b.Reset()
	// pointer
	b.u16(1)  // colour pointers
	b.u16(20) // colorPointerCacheSize
	b.u16(20) // pointerCacheSize
	set(8, b.Bytes())
	b.Reset()
	// share
	b.u16(0)
	b.u16(0)
	set(9, b.Bytes())
	b.Reset()
	// input
	b.u16(0x0001 | 0x0004 | 0x0010 | 0x0020) // scancodes, mouse X, Unicode, fast-path input 2
	b.u16(0)
	b.u32(0x409)
	b.u32(4)
	b.u32(0)
	b.u32(12)
	b.zero(64)
	set(13, b.Bytes())
	b.Reset()
	// sound
	b.u16(0)
	b.u16(0)
	set(12, b.Bytes())
	b.Reset()
	// font
	b.u16(1)
	b.u16(0)
	set(14, b.Bytes())
	b.Reset()
	// brush
	b.u32(0)
	set(15, b.Bytes())
	b.Reset()
	// glyph cache: none
	b.zero(40)
	b.u32(0)
	b.u16(0) // GLYPH_SUPPORT_NONE
	b.u16(0)
	set(16, b.Bytes())
	b.Reset()
	// offscreen bitmap cache: none
	b.u32(0)
	b.u16(0)
	b.u16(0)
	set(17, b.Bytes())
	b.Reset()
	// virtual channel
	b.u32(0)
	b.u32(1600)
	set(20, b.Bytes())
	b.Reset()
	// multifragment update: room for a whole screen at 32 bits a pixel
	b.u32(uint32(width*height*4 + 65536))
	set(26, b.Bytes())

	source := []byte("MSTSC\x00")
	var w rdpWriter
	w.u32(shareID)
	w.u16(0x03EA) // originatorId: the server channel
	w.u16(uint16(len(source)))
	w.u16(uint16(4 + sets.Len()))
	w.raw(source)
	w.u16(uint16(count))
	w.u16(0)
	w.raw(sets.Bytes())
	return rdpShareControl(rdpPDUConfirmActive, user, w.Bytes())
}

// The finalization PDUs a client sends after Confirm Active.
func rdpSynchronize(shareID uint32, user uint16) []byte {
	var w rdpWriter
	w.u16(1)
	w.u16(0x03EA)
	return rdpShareData(shareID, user, rdpData2Synchronize, w.Bytes())
}

func rdpControl(shareID uint32, user uint16, action uint16) []byte {
	var w rdpWriter
	w.u16(action)
	w.u16(0)
	w.u32(0)
	return rdpShareData(shareID, user, rdpData2Control, w.Bytes())
}

func rdpFontList(shareID uint32, user uint16) []byte {
	var w rdpWriter
	w.u16(0)
	w.u16(0)
	w.u16(0x0003)
	w.u16(0x0032)
	return rdpShareData(shareID, user, rdpData2FontList, w.Bytes())
}

// rdpRefreshRect asks the server to send the whole screen again.
func rdpRefreshRect(shareID uint32, user uint16, width, height int) []byte {
	var w rdpWriter
	w.u8(1)
	w.zero(3)
	w.u16(0)
	w.u16(0)
	w.u16(uint16(width - 1))
	w.u16(uint16(height - 1))
	return rdpShareData(shareID, user, rdpData2Refresh, w.Bytes())
}

// --- Input (MS-RDPBCGR 2.2.8.1.2 fast path, 2.2.8.1.1.3 slow path) --------

// rdpInputEvent is one keyboard or mouse event, encoded either way.
type rdpInputEvent struct {
	Kind     byte // 's' scancode, 'u' Unicode, 'm' mouse
	Code     uint16
	Release  bool
	Extended bool
	Flags    uint16 // mouse pointer flags
	X, Y     uint16
}

const (
	rdpPtrMove     = 0x0800
	rdpPtrDown     = 0x8000
	rdpPtrButton1  = 0x1000
	rdpPtrButton2  = 0x2000
	rdpPtrButton3  = 0x4000
	rdpPtrWheel    = 0x0200
	rdpPtrWheelNeg = 0x0100
)

// rdpFastPathInput encodes up to 15 events as one fast-path input PDU.
func rdpFastPathInput(events []rdpInputEvent) []byte {
	var body rdpWriter
	for _, e := range events {
		switch e.Kind {
		case 's':
			flags := byte(0)
			if e.Release {
				flags |= 0x1
			}
			if e.Extended {
				flags |= 0x2
			}
			body.u8(flags)
			body.u8(byte(e.Code))
		case 'u':
			flags := byte(0)
			if e.Release {
				flags |= 0x1
			}
			body.u8(flags | 4<<5)
			body.u16(e.Code)
		case 'm':
			body.u8(1 << 5)
			body.u16(e.Flags)
			body.u16(e.X)
			body.u16(e.Y)
		}
	}
	header := byte(len(events)&0x0F) << 2
	if size := 2 + body.Len(); size <= 0x7F {
		return append([]byte{header, byte(size)}, body.Bytes()...)
	}
	size := 3 + body.Len()
	return append([]byte{header, byte(0x80 | size>>8), byte(size)}, body.Bytes()...)
}

func rdpSlowPathInput(shareID uint32, user uint16, events []rdpInputEvent) []byte {
	var w rdpWriter
	w.u16(uint16(len(events)))
	w.u16(0)
	for _, e := range events {
		w.u32(0) // eventTime
		switch e.Kind {
		case 's':
			w.u16(4)
			flags := uint16(0)
			if e.Release {
				flags |= 0x8000
			}
			if e.Extended {
				flags |= 0x0100
			}
			w.u16(flags)
			w.u16(e.Code)
			w.u16(0)
		case 'u':
			w.u16(5)
			flags := uint16(0)
			if e.Release {
				flags |= 0x8000
			}
			w.u16(flags)
			w.u16(e.Code)
			w.u16(0)
		case 'm':
			w.u16(0x8001)
			w.u16(e.Flags)
			w.u16(e.X)
			w.u16(e.Y)
		}
	}
	return rdpShareData(shareID, user, rdpData2Input, w.Bytes())
}
