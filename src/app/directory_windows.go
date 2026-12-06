//go:build windows

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

// The Windows side of Directory and Exchange (directory.go, AGENTS rule 175):
// Active Directory and Exchange Server reads run Read-Directory.ps1 (signed,
// RemoteSigned) on this computer with the account on standard input. They
// only read, so they are not critical operations.

type dxScriptExec struct{ a *application }

func (a *application) directoryRunner() *dxRunner {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.directory == nil {
		path := filepath.Join(filepath.Dir(a.update.settingsPath), "directory-sources.json")
		r := newDXRunner(path, a.vmwareOutputRoot, dxScriptExec{a: a})
		r.logf = a.vmwareLog
		r.account = func() string { return a.signedInAccount }
		// A typed account is kept with rule 25's remembered sign-ins when
		// those are on, so the tree and the next read work after a restart.
		store := a.vcRememberStore()
		r.keep = func(s dxSource, user, password string) {
			_ = store.Remember(dxRememberKey(s), user, password, "", time.Now())
		}
		r.drop = func(s dxSource) {
			if store.Has(dxRememberKey(s)) {
				_ = store.Forget(dxRememberKey(s), "")
			}
		}
		r.RestorePasswords(func(s dxSource) (string, string, bool) {
			u, p, _, ok := store.Get(dxRememberKey(s))
			return u, p, ok
		})
		a.directory = r
	}
	return a.directory
}

func (e dxScriptExec) Read(ctx context.Context, kind, name, user, password string, line func(string)) (json.RawMessage, []string, error) {
	mode := "AD"
	if kind == dxKindExchange {
		mode = "Exchange"
	}
	return e.run(ctx, mode, name, "", user, password, line)
}

// Look reads one container's children (Browse) or one object (Object) for
// the tree (rule 177).
func (e dxScriptExec) Look(ctx context.Context, mode, name, container, user, password string) (json.RawMessage, error) {
	data, _, err := e.run(ctx, mode, name, container, user, password, func(string) {})
	return data, err
}

func (e dxScriptExec) run(ctx context.Context, mode, name, container, user, password string, line func(string)) (json.RawMessage, []string, error) {
	directory, script, err := e.a.prepareRestoreEngineNamed("Directory-", dxScriptName)
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(directory)
	resultPath := filepath.Join(directory, "Result.json")
	arguments := []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "RemoteSigned", "-File", script,
		"-Mode", mode, "-ResultPath", resultPath, "-StaleDays", strconv.Itoa(dxStaleDays), "-InputFromStdin"}
	if name != "" {
		arguments = append(arguments, "-Target", kerberosName(name))
	}
	if container != "" {
		arguments = append(arguments, "-Container", container)
	}
	input, _ := json.Marshal(map[string]string{"user": user, "password": password})
	password = ""
	input = append(input, '\n')
	command := exec.Command(e.a.powerShellPath, arguments...)
	command.Stdin = bytes.NewReader(input)
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			if command.Process != nil {
				_ = command.Process.Kill()
			}
		case <-done:
		}
	}()
	runErr := e.a.runEngineProcess(command, line, func(*exec.Cmd) {})
	close(done)
	for i := range input {
		input[i] = 0
	}
	if ctx.Err() != nil {
		return nil, nil, context.Canceled
	}
	var reply struct {
		OK       bool            `json:"ok"`
		Data     json.RawMessage `json:"data"`
		Error    string          `json:"error"`
		Warnings []string        `json:"warnings"`
	}
	data, err := os.ReadFile(resultPath)
	if err != nil {
		if runErr != nil {
			return nil, nil, fmt.Errorf("The read did not finish: %v", runErr)
		}
		return nil, nil, errors.New("The read returned nothing.")
	}
	if err := json.Unmarshal(stripUTF8BOM(data), &reply); err != nil {
		return nil, nil, errors.New("The read's answer could not be opened.")
	}
	if !reply.OK {
		if reply.Error == "" {
			reply.Error = "The read failed."
		}
		return nil, reply.Warnings, errors.New(reply.Error)
	}
	return reply.Data, reply.Warnings, nil
}

// directoryFixBusy says whether an Active Directory or Exchange change runs;
// closing and the update install wait for it.
func (a *application) directoryFixBusy() bool {
	a.mu.Lock()
	r := a.directory
	a.mu.Unlock()
	return r != nil && r.FixBusy()
}

// Fix runs Set-Directory.ps1 to plan or apply one guided change.
func (e dxScriptExec) Fix(ctx context.Context, kind, name, user, password string, req dxFixRequest, apply bool, expect []dxChange, line func(string)) (dxFixReply, error) {
	var out dxFixReply
	directory, script, err := e.a.prepareRestoreEngineNamed("Directory-Fix-", dxFixScriptName)
	if err != nil {
		return out, err
	}
	defer os.RemoveAll(directory)
	resultPath := filepath.Join(directory, "Result.json")
	target := "AD"
	if kind == dxKindExchange {
		target = "Exchange"
	}
	mode := "Plan"
	if apply {
		mode = "Apply"
	}
	arguments := []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "RemoteSigned", "-File", script,
		"-Mode", mode, "-Kind", target, "-ResultPath", resultPath, "-InputFromStdin"}
	if name != "" {
		arguments = append(arguments, "-Target", kerberosName(name))
	}
	if expect == nil {
		expect = []dxChange{}
	}
	input, _ := json.Marshal(map[string]any{"user": user, "password": password, "fix": req, "expect": dxPlainChanges(expect)})
	password = ""
	input = append(input, '\n')
	command := exec.Command(e.a.powerShellPath, arguments...)
	command.Stdin = bytes.NewReader(input)
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			if command.Process != nil {
				_ = command.Process.Kill()
			}
		case <-done:
		}
	}()
	runErr := e.a.runEngineProcess(command, line, func(*exec.Cmd) {})
	close(done)
	for i := range input {
		input[i] = 0
	}
	if ctx.Err() != nil {
		return out, errors.New("The change was stopped before it finished. Read the source again to see what it holds now.")
	}
	var reply struct {
		dxFixReply
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	data, err := os.ReadFile(resultPath)
	if err != nil {
		if runErr != nil {
			return out, fmt.Errorf("The change did not finish: %v", runErr)
		}
		return out, errors.New("The change returned nothing.")
	}
	if err := json.Unmarshal(stripUTF8BOM(data), &reply); err != nil {
		return out, errors.New("The answer could not be opened.")
	}
	if !reply.OK {
		if reply.Error == "" {
			reply.Error = "The change failed."
		}
		return out, errors.New(reply.Error)
	}
	return reply.dxFixReply, nil
}

func (a *application) handleDirectory(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	r := a.directoryRunner()
	if request.Method == http.MethodGet {
		if id := request.URL.Query().Get("id"); id != "" {
			res, err := r.Result(id)
			if err != nil {
				writeUserError(response, http.StatusNotFound, err)
				return
			}
			res.Findings = dxFindings(res, res.ReadAt)
			offers := dxOffersFor(res)
			if res.Kind == dxKindOnline || offers == nil {
				offers = []dxOffer{}
			}
			writeJSON(response, http.StatusOK, map[string]any{"ok": true, "result": res, "offers": offers, "changes": r.Changes(id)})
			return
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "view": r.View()})
		return
	}
	var input struct {
		Action   string   `json:"action"`
		ID       string   `json:"id"`
		Kind     string   `json:"kind"`
		Name     string   `json:"name"`
		User     string   `json:"user"`
		Password string   `json:"password"`
		ClientID string   `json:"clientId"`
		Read     bool     `json:"read"`
		Fix      string   `json:"fix"`
		Items    []string `json:"items"`
		Confirm  string   `json:"confirm"`
		DN       string   `json:"dn"`
		Refresh  bool     `json:"refresh"`
		Formats  []string `json:"formats"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	password := input.Password
	input.Password = ""
	reply := map[string]any{"ok": true}
	fail := func(status int, err error) {
		writeUserError(response, status, err)
	}
	switch input.Action {
	case "add":
		id, err := r.Add(input.Kind, input.Name, input.User, password, input.ClientID)
		password = ""
		if err != nil {
			fail(http.StatusBadRequest, err)
			return
		}
		reply["id"] = id
		if input.Read {
			if input.Kind == dxKindOnline {
				u, err := r.SignIn(id, shellOpen)
				if err != nil {
					fail(http.StatusBadRequest, err)
					return
				}
				reply["signInUrl"] = u
			} else if err := r.Read(id); err != nil {
				fail(http.StatusBadRequest, err)
				return
			}
		}
	case "read":
		if err := r.Read(input.ID); err != nil {
			if errors.Is(err, errDXSignIn) {
				u, err2 := r.SignIn(input.ID, shellOpen)
				if err2 != nil {
					fail(http.StatusBadRequest, err2)
					return
				}
				reply["signInUrl"] = u
				break
			}
			fail(http.StatusBadRequest, err)
			return
		}
	case "signin":
		u, err := r.SignIn(input.ID, shellOpen)
		if err != nil {
			fail(http.StatusBadRequest, err)
			return
		}
		reply["signInUrl"] = u
	case "account":
		err := r.SetAccount(input.ID, input.User, password)
		password = ""
		if err != nil {
			fail(http.StatusBadRequest, err)
			return
		}
	case "fixPreview":
		pv, err := r.FixPreview(input.ID, input.Fix, input.Items)
		if err != nil {
			fail(http.StatusBadRequest, err)
			return
		}
		reply["preview"] = pv
	case "fixApply":
		if err := r.FixApply(input.ID, input.Fix, input.Confirm); err != nil {
			fail(http.StatusBadRequest, err)
			return
		}
	case "browse", "object":
		data, err := r.Look(input.ID, input.Action, input.DN, input.Refresh)
		var need *dxNeedPasswordError
		if errors.As(err, &need) {
			// One answer the tree turns into a single password box above
			// it, never an error on every folder.
			writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": err.Error(), "needPassword": true, "user": need.User})
			return
		}
		if err != nil {
			fail(http.StatusBadRequest, err)
			return
		}
		reply[input.Action] = data
	case "console":
		name, args, err := r.dxConsoleArgs(input.ID, input.Fix)
		if err != nil {
			fail(http.StatusBadRequest, err)
			return
		}
		sys := filepath.Join(os.Getenv("SystemRoot"), "System32")
		if _, err := os.Stat(filepath.Join(sys, args[0])); err != nil {
			fail(http.StatusNotFound, &userMsg{Say: name + " is not installed on this computer.", Do: "Add it with the Remote Server Administration Tools (Settings > Optional features, or Install-WindowsFeature RSAT-AD-Tools on a server), then try again."})
			return
		}
		allowForegroundHandoff()
		if err := exec.Command(filepath.Join(sys, "mmc.exe"), args...).Start(); err != nil {
			fail(http.StatusInternalServerError, &userMsg{Say: name + " did not open.", Details: err.Error()})
			return
		}
		reply["opened"] = name
	case "changes":
		reply["changes"] = r.Changes(input.ID)
	case "stop":
		reply["stopped"] = r.Stop(input.ID)
	case "remove":
		if err := r.Remove(input.ID); err != nil {
			fail(http.StatusBadRequest, err)
			return
		}
	case "folder":
		folder, err := r.Folder(input.ID)
		if err != nil {
			fail(http.StatusNotFound, err)
			return
		}
		if err := shellOpenFolder(folder); err != nil {
			fail(http.StatusInternalServerError, err)
			return
		}
	case "report":
		formats := input.Formats
		openFirst := false
		if len(formats) == 0 {
			// Older pages and the command line ask for the web page alone.
			formats, openFirst = []string{srFormatHTML}, true
		}
		files, folder, err := a.writeDirectoryReport(input.ID, formats)
		if err != nil && len(files) == 0 {
			writeUserError(response, http.StatusBadRequest, &userMsg{Say: "The report was not written.", Do: "Check the output folder in Help > Settings can be written to, then try again. If the read is missing, read the source again.", Details: err.Error()})
			return
		}
		if err != nil {
			reply["error"] = err.Error()
		}
		reply["files"] = files
		reply["folder"] = folder
		if openFirst && len(files) > 0 {
			reply["path"] = files[0].Path
			if err := shellOpen(files[0].Path); err != nil {
				reply["note"] = "The report was written but did not open: " + err.Error()
			}
		}
	default:
		fail(http.StatusBadRequest, errors.New("That action is not known."))
		return
	}
	reply["view"] = r.View()
	writeJSON(response, http.StatusOK, reply)
}

// writeDirectoryReport writes one source's last read beside it as an
// interactive web page, Word and PDF (any of them), through the status
// report writers, and lists the files for /api/open statusreport:N.
func (a *application) writeDirectoryReport(id string, formats []string) ([]srWritten, string, error) {
	r := a.directoryRunner()
	res, err := r.Result(id)
	if err != nil {
		return nil, "", err
	}
	folder, err := r.Folder(id)
	if err != nil {
		return nil, "", err
	}
	folder = filepath.Join(folder, "Reports")
	in := srInput{Now: time.Now(), Version: appVersion, Directory: []dxResult{res}}
	in.Options.Title = dxTitle(res)
	files, err := writeStatusReports(folder, []string{srKindDirectory}, formats, in)
	paths := make([]string, len(files))
	for i, f := range files {
		paths[i] = f.Path
	}
	if len(paths) > 0 {
		a.mu.Lock()
		a.servers.reports = paths
		a.servers.report = paths[0]
		a.mu.Unlock()
	}
	return files, folder, err
}
