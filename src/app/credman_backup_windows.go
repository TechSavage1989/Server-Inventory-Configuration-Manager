//go:build windows

package main

// Backups and identity keeps its Acronis client secret in Windows Credential
// Manager (2026-11-29, owner's verification spec: credentials "entered by the
// user and kept in Windows Credential Manager, never in plan files"). Each
// secret is one generic credential for the current Windows user (persisted on
// this computer only), named "Server Inventory and Migration Manager/<kind>/<key>".
// It is read back only to sign in, never logged, saved in a file or sent to
// the page, and Forget deletes it. The Windows calls and credentialW come from
// credman_windows.go.

import (
	"errors"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const credMaxBlob = 2560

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
		user = windows.UTF16PtrToString(pointer.UserName)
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
