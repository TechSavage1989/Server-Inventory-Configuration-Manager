package main

import (
	"errors"
	"strings"
)

// userMsg is a warning or error written for the person at the screen
// (AGENTS rule 136, 2026-12-01, owner: "this message needs to be more clear
// about what it means and concisely say what to do. this should be the
// overall logic of warnings and errors"). Say is what happened in plain
// words, one sentence. Do is what to do about it, one sentence. Fix, when
// the page can do it, is the button that does it. Details keeps the raw
// text (a remote error, a command's output) folded away.
type userMsg struct {
	Say     string
	Do      string
	Fix     *userFix
	Details string
}

// userFix is a button the page draws under a message. Action names one of
// the page's msgFixes ("hvconnect", "tool", "retry", ...); the other fields
// are what that action needs.
type userFix struct {
	Label  string `json:"label"`
	Action string `json:"action"`
	Host   string `json:"host,omitempty"`
	Tool   string `json:"tool,omitempty"`
	VM     string `json:"vm,omitempty"`
}

func (m *userMsg) Error() string { return m.Text() }

// Text is the message on one line, for logs and older callers.
func (m *userMsg) Text() string {
	return strings.TrimSpace(userSentence(m.Say) + " " + userSentence(m.Do))
}

// userSentence ends a sentence with a full stop when it has no ending.
func userSentence(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if last := s[len(s)-1]; last != '.' && last != '?' && last != '!' && last != ')' {
		s += "."
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// userBody is the JSON answer of a failed request: error keeps the whole
// text for every caller that reads only that, say/do/fix/details let the
// page draw one line, what to do, the button and Details.
func userBody(err error) map[string]any {
	var m *userMsg
	if errors.As(err, &m) {
		body := map[string]any{"ok": false, "error": m.Text(), "say": userSentence(m.Say)}
		if m.Do != "" {
			body["do"] = userSentence(m.Do)
		}
		if m.Fix != nil {
			body["fix"] = m.Fix
		}
		if strings.TrimSpace(m.Details) != "" {
			body["details"] = strings.TrimSpace(m.Details)
		}
		return body
	}
	text := ""
	if err != nil {
		text = userSentence(err.Error())
	}
	return map[string]any{"ok": false, "error": text}
}

// userJargon lists words that mean something only inside this
// application's code or to a programmer. A message the person reads says
// what they see instead (TestUserMessagesHaveNoJargon).
var userJargon = []struct{ Word, Instead string }{
	{"in the inventory", "found when its server was last read"},
	{"open inventory", "the server shown in Discovery"},
	{"inventory open now", "the server shown in Discovery"},
	{"read the inventory again", "read the server again in Discovery"},
	{"payload", "say what is sent"},
	{"unmarshal", "could not be read"},
	{"null pointer", "say what failed"},
	{"stack trace", "Details"},
	{"SIMM ", "the application"},
}
