//go:build windows

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// cliHTTP calls the open application with the command line's own token.
type cliHTTP struct {
	endpoint cliEndpoint
	client   *http.Client
}

func (c cliHTTP) Call(method, path string, body any) (map[string]any, int, error) {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		reader = bytes.NewReader(data)
	}
	request, err := http.NewRequest(method, c.endpoint.url(path), reader)
	if err != nil {
		return nil, 0, err
	}
	request.Header.Set("X-App-Token", c.endpoint.Token)
	request.Header.Set("Content-Type", "application/json")
	response, err := c.client.Do(request)
	if err != nil {
		return nil, 0, errors.New("the application did not answer: open Server Inventory and Migration Manager first")
	}
	defer response.Body.Close()
	var answer map[string]any
	if err := json.NewDecoder(io.LimitReader(response.Body, 64<<20)).Decode(&answer); err != nil {
		return nil, response.StatusCode, fmt.Errorf("the application's answer could not be read (HTTP %d)", response.StatusCode)
	}
	return answer, response.StatusCode, nil
}

func runCLICommand(args []string) int {
	vmReceiverConsole()
	run := cliRun{out: os.Stdout, stdin: os.Stdin, sleep: time.Sleep, now: time.Now}
	endpoint, err := readCLIEndpoint(cliEndpointPath(browserRuntimeDir()))
	if err != nil {
		if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" || args[0] == "/?" {
			return run.Run(args)
		}
		data, _ := json.MarshalIndent(map[string]any{"ok": false, "command": firstArg(args), "error": err.Error()}, "", "  ")
		fmt.Fprintln(os.Stdout, string(data))
		return cliExitNoApp
	}
	// Test cutovers take up to 15 minutes in the application.
	run.api = cliHTTP{endpoint: endpoint, client: &http.Client{Timeout: 20 * time.Minute}}
	return run.Run(args)
}

func firstArg(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

// writeCLIEndpoint leaves the port and the command line's token for this
// Windows user in the per-user Runtime folder, as application-url.txt does.
func writeCLIEndpoint(runtimeDir string, port int, token string) string {
	path := cliEndpointPath(runtimeDir)
	data, err := json.Marshal(cliEndpoint{PID: os.Getpid(), Port: port, Token: token})
	if err != nil {
		return ""
	}
	temp := path + ".tmp"
	if os.WriteFile(temp, data, 0o600) != nil || os.Rename(temp, path) != nil {
		_ = os.Remove(temp)
		return ""
	}
	return path
}

// removeCLIEndpoint removes the file only while it is still this run's.
func removeCLIEndpoint(path, token string) {
	if path == "" {
		return
	}
	if e, err := readCLIEndpoint(path); err == nil && e.Token == token {
		_ = os.Remove(path)
	}
}
