package main

import "strings"

// dxReadError is a failed directory read in plain words (rule 136): what
// happened, what to do, the page's fix (account or read), a few words for
// the list and the raw text for Details.
type dxReadError struct {
	Say, Do, Fix, Short, Details string
}

// dxNoBindPrefix starts the reader's own error when the domain answered a
// search as if nobody had signed in (0x80072020, "an operations error").
const dxNoBindPrefix = "DXNOBIND|"

func dxExplainReadError(kind, name, raw string) dxReadError {
	raw = strings.TrimSpace(raw)
	low := strings.ToLower(raw)
	if i := strings.Index(raw, dxNoBindPrefix); i >= 0 {
		parts := strings.SplitN(raw[i+len(dxNoBindPrefix):], "|", 3)
		for len(parts) < 3 {
			parts = append(parts, "")
		}
		how, who, rest := parts[0], parts[1], parts[2]
		e := dxReadError{Fix: "account", Short: "Needs a domain account", Details: strings.TrimSpace(rest)}
		switch how {
		case "local":
			e.Say = "The domain did not accept " + who + ", a local account of this computer, so nothing was read."
			e.Do = "Choose Change account… and type a domain account, such as DOMAIN\\name; any domain user can read."
		case "typed":
			e.Say = "The domain did not accept " + who + " for reading, so nothing was read."
			e.Do = "Check the account is a domain account (DOMAIN\\name) and its password, then read again."
		default:
			e.Say = "The domain treated " + who + " as not signed in, so nothing was read."
			e.Do = "This happens with a local account or a Remote Desktop session that has no domain credentials. Choose Change account… and type a domain account."
		}
		return e
	}
	switch {
	case kind == dxKindAD && strings.Contains(low, "operations error"):
		return dxReadError{Say: "The domain treated this account as not signed in, so nothing was read.", Do: "This happens with a local account or a Remote Desktop session that has no domain credentials. Choose Change account… and type a domain account.", Fix: "account", Short: "Needs a domain account", Details: raw}
	case strings.Contains(low, "not in a domain"):
		return dxReadError{Say: "This computer is not in a domain, so there is no domain to read.", Do: "Choose Change account… and type the domain or a domain controller's name with a domain account.", Fix: "account", Short: "Not in a domain", Details: raw}
	case strings.Contains(low, "refused the account") || strings.Contains(low, "unknown user name or bad password") || strings.Contains(low, "logon failure") || strings.Contains(low, "password is incorrect"):
		return dxReadError{Say: "The account was refused: the user name or password is wrong, or the account is locked or turned off.", Do: "Choose Change account… and type the account again.", Fix: "account", Short: "Account refused", Details: raw}
	case strings.Contains(low, "answered over ldap") || strings.Contains(low, "server is not operational") || strings.Contains(low, "0x8007203a"):
		return dxReadError{Say: "No domain controller of " + name + " answered from this computer.", Do: "Check that this computer resolves the domain in DNS and can reach a domain controller on TCP 389, then read again.", Fix: "read", Short: "No domain controller answered", Details: raw}
	case kind == dxKindExchange && (strings.Contains(low, "kerberos") || strings.Contains(low, "winrm") || strings.Contains(low, "access is denied") || strings.Contains(low, "connecting to remote server")):
		return dxReadError{Say: "Exchange's PowerShell on " + name + " did not accept the connection.", Do: "Use the server's full DNS name and an account in Organization Management (or View-Only Organization Management), then read again.", Fix: "account", Short: "Exchange refused the connection", Details: raw}
	}
	if strings.Contains(low, "answer could not be read") {
		return dxReadError{Say: "The read finished, but part of the answer was in a form this version did not expect, so nothing was saved.", Do: "Read again; if it happens again, send a support bundle from Help.", Fix: "read", Short: "Answer not understood", Details: raw}
	}
	say := raw
	if say == "" {
		say = "The read did not finish."
	}
	e := dxReadError{Say: "Could not read " + name + ".", Do: "Read again; if it fails again, Details says why.", Fix: "read", Short: "Read failed", Details: raw}
	if len(say) <= 140 && !strings.Contains(say, "Exception calling") {
		e.Say = say
		e.Details = ""
	}
	return e
}
