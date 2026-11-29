//go:build windows

package main

// Windows Credential Manager for connector secrets (2026-11-29, owner's
// verification spec: credentials "entered by the user and kept in Windows
// Credential Manager, never in plan files"). Each secret is one generic
// credential for the current Windows user (CredWriteW, persisted on this
// computer only), named "Server Inventory and Migration Manager/<kind>/<key>".
// It is read back only to sign in, never logged, saved in a file or sent to
// the page, and Forget deletes it.

import (
	"errors"
	"strings"
	"syscall"
	"unsafe"
)

const (
	credTypeGeneric         = 1
	credPersistLocalMachine = 2
	credMaxBlob             = 2560
	credErrorNotFound       = syscall.Errno(1168)
)

var (
	procCredWriteW  = modAdvapi32Cred.NewProc("CredWriteW")
	procCredReadW   = modAdvapi32Cred.NewProc("CredReadW")
	procCredDeleteW = modAdvapi32Cred.NewProc("CredDeleteW")
	procCredFree    = modAdvapi32Cred.NewProc("CredFree")
)

var modAdvapi32Cred = syscall.NewLazyDLL("advapi32.dll")

type credFiletime struct{ Low, High uint32 }

type credentialW struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        credFiletime
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

func credTarget(kind, key string) string {
	return displayName + "/" + kind + "/" + strings.ToLower(strings.TrimSpace(key))
}

// credSave stores secret for the current user under kind and key.
func credSave(kind, key, user, secret string) error {
	if secret == "" || len(secret) > credMaxBlob {
		return errors.New("the secret is empty or too long for Windows Credential Manager")
	}
	target, err := syscall.UTF16PtrFromString(credTarget(kind, key))
	if err != nil {
		return err
	}
	userPtr, err := syscall.UTF16PtrFromString(user)
	if err != nil {
		return err
	}
	comment, _ := syscall.UTF16PtrFromString("Saved by " + displayName + ". Forget it there to remove it.")
	blob := []byte(secret)
	cred := credentialW{Type: credTypeGeneric, TargetName: target, Comment: comment, CredentialBlobSize: uint32(len(blob)), CredentialBlob: &blob[0], Persist: credPersistLocalMachine, UserName: userPtr}
	result, _, callErr := procCredWriteW.Call(uintptr(unsafe.Pointer(&cred)), 0)
	for i := range blob {
		blob[i] = 0
	}
	if result == 0 {
		return errors.New("Windows Credential Manager refused to save it: " + callErr.Error())
	}
	return nil
}

// credLoad reads the user name and secret stored under kind and key; found
// is false when there is none.
func credLoad(kind, key string) (user, secret string, found bool, err error) {
	target, err := syscall.UTF16PtrFromString(credTarget(kind, key))
	if err != nil {
		return "", "", false, err
	}
	var pointer *credentialW
	result, _, callErr := procCredReadW.Call(uintptr(unsafe.Pointer(target)), credTypeGeneric, 0, uintptr(unsafe.Pointer(&pointer)))
	if result == 0 {
		if errno, ok := callErr.(syscall.Errno); ok && errno == credErrorNotFound {
			return "", "", false, nil
		}
		return "", "", false, errors.New("Windows Credential Manager could not read it: " + callErr.Error())
	}
	defer procCredFree.Call(uintptr(unsafe.Pointer(pointer)))
	if pointer.CredentialBlobSize > 0 && pointer.CredentialBlob != nil {
		blob := unsafe.Slice(pointer.CredentialBlob, pointer.CredentialBlobSize)
		secret = string(blob)
	}
	if pointer.UserName != nil {
		user = credUTF16(pointer.UserName)
	}
	return user, secret, secret != "", nil
}

// credDelete removes the credential; a missing one is not an error.
func credDelete(kind, key string) error {
	target, err := syscall.UTF16PtrFromString(credTarget(kind, key))
	if err != nil {
		return err
	}
	result, _, callErr := procCredDeleteW.Call(uintptr(unsafe.Pointer(target)), credTypeGeneric, 0)
	if result == 0 {
		if errno, ok := callErr.(syscall.Errno); ok && errno == credErrorNotFound {
			return nil
		}
		return errors.New("Windows Credential Manager could not remove it: " + callErr.Error())
	}
	return nil
}

// credUTF16 reads a NUL-terminated UTF-16 string Windows owns.
func credUTF16(p *uint16) string {
	if p == nil {
		return ""
	}
	n := 0
	for ptr := unsafe.Pointer(p); n < 1024 && *(*uint16)(ptr) != 0; n++ {
		ptr = unsafe.Add(ptr, 2)
	}
	return syscall.UTF16ToString(unsafe.Slice(p, n))
}
