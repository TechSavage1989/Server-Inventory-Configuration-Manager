//go:build windows

package main

// Windows SSPI (Negotiate: Kerberos, else NTLM) for the RDP console client's
// CredSSP sign-in. With no account it signs in as the Windows account
// running this application; with the connected remote host's account it uses
// that one, whose password lives only in this call's memory and is wiped
// once the credentials handle holds it. Delegation is never asked for.

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
	"unsafe"
)

var (
	modSecur32                     = syscall.NewLazyDLL("secur32.dll")
	procAcquireCredentialsHandleW  = modSecur32.NewProc("AcquireCredentialsHandleW")
	procInitializeSecurityContextW = modSecur32.NewProc("InitializeSecurityContextW")
	procQueryContextAttributesW    = modSecur32.NewProc("QueryContextAttributesW")
	procEncryptMessage             = modSecur32.NewProc("EncryptMessage")
	procDecryptMessage             = modSecur32.NewProc("DecryptMessage")
	procFreeContextBuffer          = modSecur32.NewProc("FreeContextBuffer")
	procDeleteSecurityContext      = modSecur32.NewProc("DeleteSecurityContext")
	procFreeCredentialsHandle      = modSecur32.NewProc("FreeCredentialsHandle")
)

type sspiHandle struct{ lower, upper uintptr }

type sspiBuffer struct {
	size   uint32
	kind   uint32
	buffer unsafe.Pointer
}

type sspiBufferDesc struct {
	version uint32
	count   uint32
	buffers *sspiBuffer
}

type sspiIdentity struct {
	user           *uint16
	userLength     uint32
	domain         *uint16
	domainLength   uint32
	password       *uint16
	passwordLength uint32
	flags          uint32
}

type sspiSizes struct {
	maxToken, maxSignature, blockSize, securityTrailer uint32
}

const (
	sspiCredOutbound       = 2
	sspiNativeDREP         = 0x10
	sspiOK                 = 0
	sspiContinueNeeded     = 0x00090312
	sspiCompleteNeeded     = 0x00090313
	sspiCompleteContinue   = 0x00090314
	sspiBufferToken        = 2
	sspiBufferData         = 1
	sspiBufferPadding      = 9
	sspiBufferStream       = 10
	sspiReqMutual          = 0x2
	sspiReqReplay          = 0x4
	sspiReqSequence        = 0x8
	sspiReqConfidentiality = 0x10
	sspiReqAllocateMemory  = 0x100
	sspiReqIntegrity       = 0x10000
)

type sspiAuth struct {
	cred    sspiHandle
	ctx     sspiHandle
	haveCtx bool
	target  *uint16
	sizes   sspiSizes
	sized   bool
}

// newRDPSSPIAuth starts a Negotiate client context for spn. An empty user
// signs in as this application's Windows account.
func newRDPSSPIAuth(spn, user, password string) (rdpAuth, error) {
	pkg, _ := syscall.UTF16PtrFromString("Negotiate")
	target, err := syscall.UTF16PtrFromString(spn)
	if err != nil {
		return nil, err
	}
	a := &sspiAuth{target: target}
	var identity *sspiIdentity
	var wipe []uint16
	if user != "" {
		domain, name := "", user
		if i := strings.Index(user, `\`); i >= 0 {
			domain, name = user[:i], user[i+1:]
		}
		u, _ := syscall.UTF16FromString(name)
		d, _ := syscall.UTF16FromString(domain)
		p, _ := syscall.UTF16FromString(password)
		wipe = p
		identity = &sspiIdentity{user: &u[0], userLength: uint32(len(u) - 1), domain: &d[0], domainLength: uint32(len(d) - 1), password: &p[0], passwordLength: uint32(len(p) - 1), flags: 2}
	}
	var expiry [2]uint32
	status, _, _ := procAcquireCredentialsHandleW.Call(0, uintptr(unsafe.Pointer(pkg)), sspiCredOutbound, 0, uintptr(unsafe.Pointer(identity)), 0, 0, uintptr(unsafe.Pointer(&a.cred)), uintptr(unsafe.Pointer(&expiry)))
	for i := range wipe {
		wipe[i] = 0
	}
	if status != sspiOK {
		return nil, fmt.Errorf("Windows could not prepare the sign-in for the Hyper-V console (0x%08X)", uint32(status))
	}
	return a, nil
}

func (a *sspiAuth) Step(in []byte) ([]byte, bool, error) {
	out := sspiBuffer{kind: sspiBufferToken}
	outDesc := sspiBufferDesc{count: 1, buffers: &out}
	var inDesc *sspiBufferDesc
	var inBuf sspiBuffer
	if len(in) > 0 {
		inBuf = sspiBuffer{size: uint32(len(in)), kind: sspiBufferToken, buffer: unsafe.Pointer(&in[0])}
		inDesc = &sspiBufferDesc{count: 1, buffers: &inBuf}
	}
	var ctxIn uintptr
	if a.haveCtx {
		ctxIn = uintptr(unsafe.Pointer(&a.ctx))
	}
	var attrs uint32
	var expiry [2]uint32
	flags := uintptr(sspiReqMutual | sspiReqReplay | sspiReqSequence | sspiReqConfidentiality | sspiReqIntegrity | sspiReqAllocateMemory)
	status, _, _ := procInitializeSecurityContextW.Call(uintptr(unsafe.Pointer(&a.cred)), ctxIn, uintptr(unsafe.Pointer(a.target)), flags, 0, sspiNativeDREP, uintptr(unsafe.Pointer(inDesc)), 0, uintptr(unsafe.Pointer(&a.ctx)), uintptr(unsafe.Pointer(&outDesc)), uintptr(unsafe.Pointer(&attrs)), uintptr(unsafe.Pointer(&expiry)))
	a.haveCtx = true
	var token []byte
	if out.buffer != nil {
		if out.size > 0 {
			token = append([]byte(nil), unsafe.Slice((*byte)(out.buffer), out.size)...)
		}
		procFreeContextBuffer.Call(uintptr(out.buffer))
	}
	switch uint32(status) {
	case sspiOK:
		return token, true, nil
	case sspiContinueNeeded:
		return token, false, nil
	case sspiCompleteNeeded, sspiCompleteContinue:
		return nil, false, errors.New("the Windows sign-in for the Hyper-V console needs a step this console does not take")
	}
	return nil, false, fmt.Errorf("Windows could not sign in to the Hyper-V console (0x%08X); the account needs to be allowed to use the VM's console on that host", uint32(status))
}

func (a *sspiAuth) querySizes() error {
	if a.sized {
		return nil
	}
	status, _, _ := procQueryContextAttributesW.Call(uintptr(unsafe.Pointer(&a.ctx)), 0, uintptr(unsafe.Pointer(&a.sizes)))
	if status != sspiOK {
		return fmt.Errorf("0x%08X", uint32(status))
	}
	a.sized = true
	return nil
}

func (a *sspiAuth) Encrypt(plain []byte) ([]byte, error) {
	if err := a.querySizes(); err != nil {
		return nil, err
	}
	if len(plain) == 0 {
		return nil, errors.New("nothing to seal")
	}
	token := make([]byte, a.sizes.securityTrailer+1)
	data := append([]byte(nil), plain...)
	padding := make([]byte, a.sizes.blockSize+1)
	buffers := []sspiBuffer{
		{size: a.sizes.securityTrailer, kind: sspiBufferToken, buffer: unsafe.Pointer(&token[0])},
		{size: uint32(len(data)), kind: sspiBufferData, buffer: unsafe.Pointer(&data[0])},
		{size: a.sizes.blockSize, kind: sspiBufferPadding, buffer: unsafe.Pointer(&padding[0])},
	}
	desc := sspiBufferDesc{count: 3, buffers: &buffers[0]}
	status, _, _ := procEncryptMessage.Call(uintptr(unsafe.Pointer(&a.ctx)), 0, uintptr(unsafe.Pointer(&desc)), 0)
	if status != sspiOK {
		return nil, fmt.Errorf("0x%08X", uint32(status))
	}
	out := append([]byte(nil), token[:buffers[0].size]...)
	out = append(out, data[:buffers[1].size]...)
	return append(out, padding[:buffers[2].size]...), nil
}

func (a *sspiAuth) Decrypt(sealed []byte) ([]byte, error) {
	if len(sealed) == 0 {
		return nil, errors.New("nothing to read")
	}
	if err := a.querySizes(); err != nil {
		return nil, err
	}
	// A stream buffer lets the package find its own trailer (Kerberos);
	// packages without it (NTLM) take the trailer and data split.
	stream := append([]byte(nil), sealed...)
	buffers := []sspiBuffer{
		{size: uint32(len(stream)), kind: sspiBufferStream, buffer: unsafe.Pointer(&stream[0])},
		{kind: sspiBufferData},
	}
	desc := sspiBufferDesc{count: 2, buffers: &buffers[0]}
	var qop uint32
	status, _, _ := procDecryptMessage.Call(uintptr(unsafe.Pointer(&a.ctx)), uintptr(unsafe.Pointer(&desc)), 0, uintptr(unsafe.Pointer(&qop)))
	if status == sspiOK && buffers[1].buffer != nil {
		return append([]byte(nil), unsafe.Slice((*byte)(buffers[1].buffer), buffers[1].size)...), nil
	}
	trailer := int(a.sizes.securityTrailer)
	if len(sealed) < trailer {
		return nil, fmt.Errorf("0x%08X", uint32(status))
	}
	copied := append([]byte(nil), sealed...)
	split := []sspiBuffer{
		{size: uint32(trailer), kind: sspiBufferToken, buffer: unsafe.Pointer(&copied[0])},
		{size: uint32(len(copied) - trailer), kind: sspiBufferData},
	}
	if len(copied) > trailer {
		split[1].buffer = unsafe.Pointer(&copied[trailer])
	}
	desc = sspiBufferDesc{count: 2, buffers: &split[0]}
	status, _, _ = procDecryptMessage.Call(uintptr(unsafe.Pointer(&a.ctx)), uintptr(unsafe.Pointer(&desc)), 0, uintptr(unsafe.Pointer(&qop)))
	if status != sspiOK {
		return nil, fmt.Errorf("0x%08X", uint32(status))
	}
	return append([]byte(nil), copied[trailer:trailer+int(split[1].size)]...), nil
}

func (a *sspiAuth) Close() {
	if a.haveCtx {
		procDeleteSecurityContext.Call(uintptr(unsafe.Pointer(&a.ctx)))
		a.haveCtx = false
	}
	procFreeCredentialsHandle.Call(uintptr(unsafe.Pointer(&a.cred)))
}
