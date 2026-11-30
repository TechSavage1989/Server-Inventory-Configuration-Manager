//go:build windows

package main

// Windows Credential Manager for the switch and array connectors: one
// generic credential per connector, kept for this Windows user only
// (CRED_PERSIST_LOCAL_MACHINE: this computer, never roamed). The password
// never reaches a settings file, a plan, a log or the state response.

import (
	"errors"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	credAdvapi32    = windows.NewLazySystemDLL("advapi32.dll")
	procCredWriteW  = credAdvapi32.NewProc("CredWriteW")
	procCredReadW   = credAdvapi32.NewProc("CredReadW")
	procCredDeleteW = credAdvapi32.NewProc("CredDeleteW")
	procCredFree    = credAdvapi32.NewProc("CredFree")
)

const (
	credTypeGeneric         = 1
	credPersistLocalMachine = 2
	credErrorNotFound       = syscall.Errno(1168) // ERROR_NOT_FOUND
)

type credentialW struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        windows.Filetime
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

type winCredStore struct{}

func (winCredStore) Save(kind, host, user, password string) error {
	target, err := windows.UTF16PtrFromString(connCredTarget(kind, host))
	if err != nil {
		return err
	}
	userPtr, err := windows.UTF16PtrFromString(user)
	if err != nil {
		return err
	}
	comment, _ := windows.UTF16PtrFromString("Server Inventory and Migration Manager read-only connector")
	blob := utf16.Encode([]rune(password))
	cred := credentialW{Type: credTypeGeneric, TargetName: target, Comment: comment, Persist: credPersistLocalMachine, UserName: userPtr}
	var size uint32
	if len(blob) > 0 {
		size = uint32(len(blob) * 2)
		cred.CredentialBlob = (*byte)(unsafe.Pointer(&blob[0]))
	}
	cred.CredentialBlobSize = size
	r, _, callErr := procCredWriteW.Call(uintptr(unsafe.Pointer(&cred)), 0)
	for i := range blob {
		blob[i] = 0
	}
	if r == 0 {
		return callErr
	}
	return nil
}

func (winCredStore) Load(kind, host string) (string, string, bool, error) {
	target, err := windows.UTF16PtrFromString(connCredTarget(kind, host))
	if err != nil {
		return "", "", false, err
	}
	var pcred *credentialW
	r, _, callErr := procCredReadW.Call(uintptr(unsafe.Pointer(target)), credTypeGeneric, 0, uintptr(unsafe.Pointer(&pcred)))
	if r == 0 {
		if errors.Is(callErr, credErrorNotFound) {
			return "", "", false, nil
		}
		return "", "", false, callErr
	}
	defer procCredFree.Call(uintptr(unsafe.Pointer(pcred)))
	user := windows.UTF16PtrToString(pcred.UserName)
	password := ""
	if pcred.CredentialBlobSize > 0 && pcred.CredentialBlob != nil {
		raw := unsafe.Slice((*uint16)(unsafe.Pointer(pcred.CredentialBlob)), pcred.CredentialBlobSize/2)
		password = string(utf16.Decode(raw))
	}
	return user, password, true, nil
}

func (winCredStore) Delete(kind, host string) error {
	target, err := windows.UTF16PtrFromString(connCredTarget(kind, host))
	if err != nil {
		return err
	}
	r, _, callErr := procCredDeleteW.Call(uintptr(unsafe.Pointer(target)), credTypeGeneric, 0)
	if r == 0 && !errors.Is(callErr, credErrorNotFound) {
		return callErr
	}
	return nil
}
