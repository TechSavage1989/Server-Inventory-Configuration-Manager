//go:build windows

package main

// TLS for the Hyper-V console through Windows' own TLS (Schannel), the one
// Virtual Machine Connection uses. Go's TLS offers RSA-PSS signatures first,
// and a host whose console certificate key cannot sign with RSA-PSS ends the
// handshake with "internal error" (HV-HOST01, 2026-11-29). Schannel offers
// what the host's Schannel can use. The host's certificate is not checked
// against a CA (it is the host's own self-signed one): CredSSP's public key
// binding proves the host that signed us in holds its key.

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	modCrypt32Schannel               = syscall.NewLazyDLL("crypt32.dll")
	procCertFreeCertificateContextSC = modCrypt32Schannel.NewProc("CertFreeCertificateContext")
)

const (
	schannelCredVersion          = 4
	spProtTLS10to12Client        = 0x80 | 0x200 | 0x800
	schCredManualCredValidation  = 0x8
	schCredNoDefaultCreds        = 0x10
	iscReqSequenceDetect         = 0x8
	iscReqReplayDetect           = 0x4
	iscReqConfidentiality        = 0x10
	iscReqAllocateMemory         = 0x100
	iscReqStream                 = 0x8000
	iscReqManualCredValidation   = 0x80000
	secEIncompleteMessage        = 0x80090318
	secIContextExpired           = 0x00090317
	secIRenegotiate              = 0x00090321
	secBufferEmpty               = 0
	secBufferExtra               = 5
	secBufferStreamTrailer       = 6
	secBufferStreamHeader        = 7
	secpkgAttrStreamSizes        = 4
	secpkgAttrRemoteCertContext  = 0x53
	schannelMaxHandshakeMessages = 64
)

type schannelCred struct {
	version           uint32
	credCount         uint32
	creds             uintptr
	rootStore         uintptr
	mapperCount       uint32
	mappers           uintptr
	algCount          uint32
	algs              uintptr
	enabledProtocols  uint32
	minimumCipherBits uint32
	maximumCipherBits uint32
	sessionLifespan   uint32
	flags             uint32
	credFormat        uint32
}

type schannelStreamSizes struct {
	header, trailer, maxMessage, buffers, blockSize uint32
}

type certContext struct {
	encodingType uint32
	encoded      *byte
	encodedSize  uint32
	info         uintptr
	store        uintptr
}

// schannelConn is a net.Conn that carries the console stream through
// Schannel on top of the TCP connection.
type schannelConn struct {
	raw     net.Conn
	cred    sspiHandle
	ctx     sspiHandle
	sizes   schannelStreamSizes
	smu     sync.Mutex // Schannel calls on the context
	rmu     sync.Mutex
	enc     []byte // received, not yet decrypted
	plain   []byte // decrypted, not yet read
	wmu     sync.Mutex
	closed  sync.Once
	readErr error
	dead    bool // context freed; guarded by smu
}

func schannelStatus(status uintptr) uint32 { return uint32(status) }

// rdpSchannelTLS starts TLS on raw through Schannel and gives the host
// certificate's public key.
func rdpSchannelTLS(ctx context.Context, raw net.Conn, serverName string) (net.Conn, []byte, error) {
	c := &schannelConn{raw: raw}
	pkg, _ := syscall.UTF16PtrFromString("Microsoft Unified Security Protocol Provider")
	// TLS 1.0 to 1.2: a TLS 1.3 host sends post-handshake messages that a
	// stream like this would have to renegotiate for, and the console
	// endpoint speaks TLS 1.2 (Go's TLS backs this up for anything else).
	cred := schannelCred{version: schannelCredVersion, enabledProtocols: spProtTLS10to12Client, flags: schCredManualCredValidation | schCredNoDefaultCreds}
	var expiry [2]uint32
	if status, _, _ := procAcquireCredentialsHandleW.Call(0, uintptr(unsafe.Pointer(pkg)), sspiCredOutbound, 0, uintptr(unsafe.Pointer(&cred)), 0, 0, uintptr(unsafe.Pointer(&c.cred)), uintptr(unsafe.Pointer(&expiry))); status != 0 {
		return nil, nil, fmt.Errorf("Windows TLS (Schannel) did not start: 0x%08X", schannelStatus(status))
	}
	if err := c.handshake(ctx, serverName); err != nil {
		c.free()
		return nil, nil, err
	}
	if status, _, _ := procQueryContextAttributesW.Call(uintptr(unsafe.Pointer(&c.ctx)), secpkgAttrStreamSizes, uintptr(unsafe.Pointer(&c.sizes))); status != 0 {
		c.free()
		return nil, nil, fmt.Errorf("Windows TLS gave no stream sizes: 0x%08X", schannelStatus(status))
	}
	key, err := c.peerKey()
	if err != nil {
		c.free()
		return nil, nil, err
	}
	return c, key, nil
}

func (c *schannelConn) handshake(ctx context.Context, serverName string) error {
	target, _ := syscall.UTF16PtrFromString(serverName)
	flags := uintptr(iscReqSequenceDetect | iscReqReplayDetect | iscReqConfidentiality | iscReqAllocateMemory | iscReqStream | iscReqManualCredValidation)
	var in []byte
	haveCtx := false
	buf := make([]byte, 32<<10)
	for round := 0; round < schannelMaxHandshakeMessages; round++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		out := sspiBuffer{kind: sspiBufferToken}
		outDesc := sspiBufferDesc{count: 1, buffers: &out}
		var inBufs [2]sspiBuffer
		var inDesc sspiBufferDesc
		var inPtr, ctxIn uintptr
		if haveCtx {
			ctxIn = uintptr(unsafe.Pointer(&c.ctx))
			if len(in) > 0 {
				inBufs[0] = sspiBuffer{size: uint32(len(in)), kind: sspiBufferToken, buffer: unsafe.Pointer(&in[0])}
			}
			inBufs[1] = sspiBuffer{kind: secBufferEmpty}
			inDesc = sspiBufferDesc{count: 2, buffers: &inBufs[0]}
			inPtr = uintptr(unsafe.Pointer(&inDesc))
		}
		var attrs uint32
		var expiry [2]uint32
		var namePtr uintptr
		if !haveCtx {
			namePtr = uintptr(unsafe.Pointer(target))
		}
		r, _, _ := procInitializeSecurityContextW.Call(uintptr(unsafe.Pointer(&c.cred)), ctxIn, namePtr, flags, 0, 0, inPtr, 0, uintptr(unsafe.Pointer(&c.ctx)), uintptr(unsafe.Pointer(&outDesc)), uintptr(unsafe.Pointer(&attrs)), uintptr(unsafe.Pointer(&expiry)))
		status := schannelStatus(r)
		haveCtx = true
		if out.buffer != nil {
			token := append([]byte(nil), unsafe.Slice((*byte)(out.buffer), out.size)...)
			procFreeContextBuffer.Call(uintptr(out.buffer))
			if len(token) > 0 {
				if _, err := c.raw.Write(token); err != nil {
					return fmt.Errorf("could not send the TLS handshake: %w", err)
				}
			}
		}
		switch status {
		case sspiOK, sspiContinueNeeded:
			if inBufs[1].kind == secBufferExtra && inBufs[1].size > 0 && int(inBufs[1].size) <= len(in) {
				in = append([]byte(nil), in[len(in)-int(inBufs[1].size):]...)
			} else {
				in = nil
			}
			if status == sspiOK {
				c.enc = in
				return nil
			}
			if len(in) > 0 {
				continue
			}
		case secEIncompleteMessage:
		default:
			return fmt.Errorf("the host ended the TLS handshake on its console port (Windows TLS): 0x%08X", status)
		}
		n, err := c.raw.Read(buf)
		if n > 0 {
			in = append(in, buf[:n]...)
		}
		if err != nil && n == 0 {
			return fmt.Errorf("the host closed the console port during the TLS handshake: %w", err)
		}
	}
	return errors.New("the TLS handshake on the console port did not finish")
}

func (c *schannelConn) peerKey() ([]byte, error) {
	var cert *certContext
	if status, _, _ := procQueryContextAttributesW.Call(uintptr(unsafe.Pointer(&c.ctx)), secpkgAttrRemoteCertContext, uintptr(unsafe.Pointer(&cert))); status != 0 || cert == nil {
		return nil, errors.New("the Hyper-V host sent no certificate")
	}
	raw := append([]byte(nil), unsafe.Slice(cert.encoded, cert.encodedSize)...)
	procCertFreeCertificateContextSC.Call(uintptr(unsafe.Pointer(cert)))
	parsed, err := x509.ParseCertificate(raw)
	if err != nil {
		return nil, errors.New("the Hyper-V host's certificate was not understood")
	}
	return rdpPublicKeyOf(parsed.RawSubjectPublicKeyInfo)
}

func (c *schannelConn) Write(p []byte) (int, error) {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	written := 0
	for len(p) > 0 {
		n := len(p)
		if max := int(c.sizes.maxMessage); n > max {
			n = max
		}
		msg := make([]byte, int(c.sizes.header)+n+int(c.sizes.trailer))
		copy(msg[c.sizes.header:], p[:n])
		bufs := [4]sspiBuffer{
			{size: c.sizes.header, kind: secBufferStreamHeader, buffer: unsafe.Pointer(&msg[0])},
			{size: uint32(n), kind: sspiBufferData, buffer: unsafe.Pointer(&msg[c.sizes.header])},
			{size: c.sizes.trailer, kind: secBufferStreamTrailer, buffer: unsafe.Pointer(&msg[int(c.sizes.header)+n])},
			{kind: secBufferEmpty},
		}
		desc := sspiBufferDesc{count: 4, buffers: &bufs[0]}
		c.smu.Lock()
		if c.dead {
			c.smu.Unlock()
			return written, net.ErrClosed
		}
		status, _, _ := procEncryptMessage.Call(uintptr(unsafe.Pointer(&c.ctx)), 0, uintptr(unsafe.Pointer(&desc)), 0)
		c.smu.Unlock()
		if status != 0 {
			return written, fmt.Errorf("Windows TLS could not seal console data: 0x%08X", schannelStatus(status))
		}
		total := int(bufs[0].size + bufs[1].size + bufs[2].size)
		if _, err := c.raw.Write(msg[:total]); err != nil {
			return written, err
		}
		written += n
		p = p[n:]
	}
	return written, nil
}

func (c *schannelConn) Read(p []byte) (int, error) {
	c.rmu.Lock()
	defer c.rmu.Unlock()
	buf := make([]byte, 16<<10)
	for len(c.plain) == 0 {
		if c.readErr != nil {
			return 0, c.readErr
		}
		if len(c.enc) > 0 {
			done, err := c.decrypt()
			if err != nil {
				c.readErr = err
				return 0, err
			}
			if done {
				continue
			}
		}
		n, err := c.raw.Read(buf)
		if n > 0 {
			c.enc = append(c.enc, buf[:n]...)
		}
		if err != nil && n == 0 {
			return 0, err
		}
	}
	n := copy(p, c.plain)
	c.plain = c.plain[n:]
	return n, nil
}

// decrypt opens one record of c.enc; false means more bytes are needed.
func (c *schannelConn) decrypt() (bool, error) {
	data := c.enc
	bufs := [4]sspiBuffer{{size: uint32(len(data)), kind: sspiBufferData, buffer: unsafe.Pointer(&data[0])}}
	desc := sspiBufferDesc{count: 4, buffers: &bufs[0]}
	c.smu.Lock()
	if c.dead {
		c.smu.Unlock()
		return false, net.ErrClosed
	}
	r, _, _ := procDecryptMessage.Call(uintptr(unsafe.Pointer(&c.ctx)), uintptr(unsafe.Pointer(&desc)), 0, 0)
	c.smu.Unlock()
	status := schannelStatus(r)
	switch status {
	case secEIncompleteMessage:
		return false, nil
	case secIContextExpired:
		return false, io.EOF
	case sspiOK:
	case secIRenegotiate:
		return false, errors.New("the host asked to renegotiate TLS, which this console does not do")
	default:
		return false, fmt.Errorf("Windows TLS could not open console data: 0x%08X", status)
	}
	base := uintptr(unsafe.Pointer(&data[0]))
	var extra []byte
	for _, b := range bufs {
		switch b.kind {
		case sspiBufferData:
			if b.size > 0 {
				off := int(uintptr(b.buffer) - base)
				c.plain = append(c.plain, data[off:off+int(b.size)]...)
			}
		case secBufferExtra:
			if b.size > 0 && int(b.size) <= len(data) {
				extra = append([]byte(nil), data[len(data)-int(b.size):]...)
			}
		}
	}
	c.enc = extra
	return true, nil
}

func (c *schannelConn) free() {
	procDeleteSecurityContext.Call(uintptr(unsafe.Pointer(&c.ctx)))
	procFreeCredentialsHandle.Call(uintptr(unsafe.Pointer(&c.cred)))
}

func (c *schannelConn) Close() error {
	var err error
	c.closed.Do(func() {
		err = c.raw.Close()
		c.smu.Lock()
		c.dead = true
		c.free()
		c.smu.Unlock()
	})
	return err
}

func (c *schannelConn) LocalAddr() net.Addr                { return c.raw.LocalAddr() }
func (c *schannelConn) RemoteAddr() net.Addr               { return c.raw.RemoteAddr() }
func (c *schannelConn) SetDeadline(t time.Time) error      { return c.raw.SetDeadline(t) }
func (c *schannelConn) SetReadDeadline(t time.Time) error  { return c.raw.SetReadDeadline(t) }
func (c *schannelConn) SetWriteDeadline(t time.Time) error { return c.raw.SetWriteDeadline(t) }
