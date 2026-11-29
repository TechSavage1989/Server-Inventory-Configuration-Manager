package main

// CredSSP (MS-CSSP) for the RDP console client: SPNEGO tokens from the
// platform's security package (Windows SSPI Negotiate, so Kerberos or NTLM
// with this computer's sign-in or the account the operator gave), the public
// key binding that ties the sign-in to this TLS connection, and the
// credentials message. The credentials sent are always empty: the Hyper-V
// host authorizes the console by the account that signed in, so no password
// is ever handed to the host (the same as Remote Desktop's restricted admin
// mode). Nothing here is logged.

import (
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/asn1"
	"errors"
	"fmt"
	"io"
)

// rdpAuth is one security context.
type rdpAuth interface {
	// Step takes the server's token (nil at first) and returns the next one
	// to send; done is true once the context is complete.
	Step(in []byte) (out []byte, done bool, err error)
	Encrypt(plain []byte) ([]byte, error)
	Decrypt(sealed []byte) ([]byte, error)
	Close()
}

type tsNegoToken struct {
	Token []byte `asn1:"explicit,tag:0"`
}

type tsRequest struct {
	Version     int           `asn1:"explicit,tag:0"`
	NegoTokens  []tsNegoToken `asn1:"optional,explicit,tag:1"`
	AuthInfo    []byte        `asn1:"optional,explicit,tag:2"`
	PubKeyAuth  []byte        `asn1:"optional,explicit,tag:3"`
	ErrorCode   int           `asn1:"optional,explicit,tag:4"`
	ClientNonce []byte        `asn1:"optional,explicit,tag:5"`
}

type tsCredentials struct {
	CredType    int    `asn1:"explicit,tag:0"`
	Credentials []byte `asn1:"explicit,tag:1"`
}

type tsPasswordCreds struct {
	Domain   []byte `asn1:"explicit,tag:0"`
	User     []byte `asn1:"explicit,tag:1"`
	Password []byte `asn1:"explicit,tag:2"`
}

const rdpCredSSPVersion = 6

// rdpReadDER reads one DER element (a TSRequest) from r.
func rdpReadDER(r *bufio.Reader) ([]byte, error) {
	head := make([]byte, 2)
	if _, err := io.ReadFull(r, head); err != nil {
		return nil, err
	}
	if head[0] != 0x30 {
		return nil, errors.New("the server's sign-in answer was not understood")
	}
	size := int(head[1])
	if size&0x80 != 0 {
		n := size & 0x7F
		if n < 1 || n > 3 {
			return nil, errors.New("the server's sign-in answer has an impossible length")
		}
		more := make([]byte, n)
		if _, err := io.ReadFull(r, more); err != nil {
			return nil, err
		}
		head = append(head, more...)
		size = 0
		for _, b := range more {
			size = size<<8 | int(b)
		}
	}
	if size > 1<<20 {
		return nil, errors.New("the server's sign-in answer is too large")
	}
	body := make([]byte, size)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, err
	}
	return append(head, body...), nil
}

func rdpReadTSRequest(r *bufio.Reader) (tsRequest, error) {
	var req tsRequest
	raw, err := rdpReadDER(r)
	if err != nil {
		return req, err
	}
	if _, err := asn1.Unmarshal(raw, &req); err != nil {
		return req, errors.New("the server's sign-in answer was not understood")
	}
	if req.ErrorCode != 0 {
		return req, fmt.Errorf("the Hyper-V host refused the sign-in (0x%08X)", uint32(req.ErrorCode))
	}
	return req, nil
}

// rdpSubjectPublicKey is the public key CredSSP binds to: the contents of
// the BIT STRING in the server certificate's SubjectPublicKeyInfo.
func rdpSubjectPublicKey(state tls.ConnectionState) ([]byte, error) {
	if len(state.PeerCertificates) == 0 {
		return nil, errors.New("the Hyper-V host sent no certificate")
	}
	return rdpPublicKeyOf(state.PeerCertificates[0].RawSubjectPublicKeyInfo)
}

// rdpPublicKeyOf takes the public key bits out of a SubjectPublicKeyInfo.
func rdpPublicKeyOf(spki []byte) ([]byte, error) {
	var info struct {
		Algorithm asn1.RawValue
		PublicKey asn1.BitString
	}
	if _, err := asn1.Unmarshal(spki, &info); err != nil {
		return nil, errors.New("the Hyper-V host's certificate was not understood")
	}
	return info.PublicKey.Bytes, nil
}

func rdpBindingHash(direction string, nonce, key []byte) []byte {
	h := sha256.New()
	h.Write([]byte("CredSSP " + direction + " Binding Hash\x00"))
	h.Write(nonce)
	h.Write(key)
	return h.Sum(nil)
}

// rdpCredSSP signs in over conn (TLS already running) with auth.
func rdpCredSSP(conn io.Writer, r *bufio.Reader, auth rdpAuth, publicKey []byte) error {
	send := func(req tsRequest) error {
		raw, err := asn1.Marshal(req)
		if err != nil {
			return err
		}
		_, err = conn.Write(raw)
		return err
	}
	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	token, done, err := auth.Step(nil)
	if err != nil {
		return err
	}
	version := rdpCredSSPVersion
	for rounds := 0; ; rounds++ {
		if rounds > 10 {
			return errors.New("the Hyper-V host did not finish signing in")
		}
		req := tsRequest{Version: rdpCredSSPVersion}
		if len(token) > 0 {
			req.NegoTokens = []tsNegoToken{{Token: token}}
		}
		if done {
			var bound []byte
			if version >= 5 {
				bound = rdpBindingHash("Client-To-Server", nonce, publicKey)
				req.ClientNonce = nonce
			} else {
				bound = publicKey
			}
			sealed, err := auth.Encrypt(bound)
			if err != nil {
				return fmt.Errorf("could not seal the sign-in for the Hyper-V host: %w", err)
			}
			req.PubKeyAuth = sealed
			if err := send(req); err != nil {
				return err
			}
			break
		}
		if err := send(req); err != nil {
			return err
		}
		answer, err := rdpReadTSRequest(r)
		if err != nil {
			return err
		}
		if answer.Version > 0 && answer.Version < version {
			version = answer.Version
		}
		var in []byte
		if len(answer.NegoTokens) > 0 {
			in = answer.NegoTokens[0].Token
		}
		token, done, err = auth.Step(in)
		if err != nil {
			return err
		}
	}
	answer, err := rdpReadTSRequest(r)
	if err != nil {
		return err
	}
	if answer.Version > 0 && answer.Version < version {
		version = answer.Version
	}
	if len(answer.NegoTokens) > 0 {
		if _, _, err := auth.Step(answer.NegoTokens[0].Token); err != nil {
			return err
		}
	}
	if len(answer.PubKeyAuth) == 0 {
		return errors.New("the Hyper-V host did not confirm its certificate")
	}
	opened, err := auth.Decrypt(answer.PubKeyAuth)
	if err != nil {
		return fmt.Errorf("could not read the Hyper-V host's confirmation: %w", err)
	}
	var want []byte
	if version >= 5 {
		want = rdpBindingHash("Server-To-Client", nonce, publicKey)
	} else {
		want = append([]byte(nil), publicKey...)
		if len(want) > 0 {
			want[0]++
		}
	}
	if subtle.ConstantTimeCompare(opened, want) != 1 {
		return errors.New("the Hyper-V host's certificate does not match the one it signed in with; the console was not opened")
	}
	creds, err := asn1.Marshal(tsPasswordCreds{Domain: []byte{}, User: []byte{}, Password: []byte{}})
	if err != nil {
		return err
	}
	info, err := asn1.Marshal(tsCredentials{CredType: 1, Credentials: creds})
	if err != nil {
		return err
	}
	sealed, err := auth.Encrypt(info)
	if err != nil {
		return err
	}
	return send(tsRequest{Version: rdpCredSSPVersion, AuthInfo: sealed})
}
