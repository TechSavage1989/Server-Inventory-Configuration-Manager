//go:build windows

package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed Watch-HyperVPerformance.ps1
var hvPerfScriptData []byte

const hvPerfScriptName = "Watch-HyperVPerformance.ps1"

var hvPerfOnce sync.Once

// hvPerfWatchFor returns the application's one utilization watch, started
// the first time the page asks.
func (a *application) hvPerfWatchFor() *hvPerfWatch {
	hvPerfOnce.Do(func() {
		watch := newHVPerfWatch(a.runHVPerf)
		a.mu.Lock()
		a.hvPerf = watch
		a.mu.Unlock()
		go func() {
			ticker := time.NewTicker(30 * time.Second)
			defer ticker.Stop()
			for range ticker.C {
				watch.StopIfIdle()
			}
		}()
	})
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.hvPerf
}

// runHVPerf runs the watch script until ctx ends. The account, when given,
// reaches it only as one JSON line on standard input.
func (a *application) runHVPerf(ctx context.Context, host string, account hvPerfAccount, emit func(string)) error {
	runtimeRoot := filepath.Join(a.update.appDataRoot, "Runtime")
	if err := os.MkdirAll(runtimeRoot, 0700); err != nil {
		return err
	}
	directory, err := os.MkdirTemp(runtimeRoot, "HyperV-Perf-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	script := filepath.Join(directory, hvPerfScriptName)
	if err := os.WriteFile(script, hvPerfScriptData, 0600); err != nil {
		return err
	}
	arguments := []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "RemoteSigned", "-File", script,
		"-IntervalSeconds", strconv.Itoa(int(hvPerfInterval / time.Second)), "-ParentProcessId", strconv.Itoa(os.Getpid()), "-MaxMinutes", "30"}
	if host != "" && !a.hypervIsLocal(host) {
		arguments = append(arguments, "-ComputerName", kerberosName(host))
	}
	command := exec.CommandContext(ctx, a.powerShellPath, arguments...)
	if account.User != "" {
		arguments = append(arguments, "-CredentialFromInput")
		command = exec.CommandContext(ctx, a.powerShellPath, arguments...)
		line, _ := json.Marshal(map[string]string{"user": account.User, "password": account.Password})
		command.Stdin = bytes.NewReader(append(line, '\n'))
	}
	account.Password = ""
	var last string
	var mu sync.Mutex
	waitErr := a.runEngineProcess(command, func(line string) {
		if strings.HasPrefix(line, hvPerfLinePrefix) {
			emit(line)
			return
		}
		if text := strings.TrimSpace(line); text != "" {
			mu.Lock()
			last = text
			mu.Unlock()
		}
	}, func(*exec.Cmd) {})
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if waitErr != nil {
		mu.Lock()
		defer mu.Unlock()
		if last != "" {
			return errors.New(last)
		}
		return errors.New("reading utilization stopped: " + waitErr.Error())
	}
	return nil
}

// handleHVPerf serves the live utilization of a Hyper-V host or cluster.
// GET ?host= keeps the watch of host running and returns it; POST sets the
// account it reads with ({"host","user","password"}; an empty user uses the
// Windows sign-in again). Read only: nothing on any host is changed, so it
// is not a critical operation and runs beside every other step.
func (a *application) handleHVPerf(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method == http.MethodGet {
		host := strings.TrimSpace(request.URL.Query().Get("host"))
		if host == "" {
			host = a.computerName
		}
		if !hypervHostPattern.MatchString(host) {
			writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Type the Hyper-V host's name or IP address."})
			return
		}
		writeJSON(response, http.StatusOK, a.hvPerfWatchFor().Poll(host))
		return
	}
	var input struct {
		Host     string `json:"host"`
		User     string `json:"user"`
		Password string `json:"password"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	host, user, password := strings.TrimSpace(input.Host), strings.TrimSpace(input.User), input.Password
	input.Password = ""
	if host == "" {
		host = a.computerName
	}
	if !hypervHostPattern.MatchString(host) {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Type the Hyper-V host's name or IP address."})
		return
	}
	if user != "" && (!vmwareUserPattern.MatchString(user) || password == "" || len(password) > 256 || strings.ContainsRune(password, 0)) {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "Type the password for " + user + ", or choose your current sign-in."})
		return
	}
	if user == "" {
		password = ""
	}
	a.hvPerfWatchFor().SetAccount(host, hvPerfAccount{User: user, Password: password})
	password = ""
	writeJSON(response, http.StatusOK, map[string]any{"ok": true})
}
