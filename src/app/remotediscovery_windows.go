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
	"strings"
	"time"
)

// The Windows side of Read other servers (remotediscovery.go, AGENTS rule
// 172): each check or read runs Invoke-RemoteDiscovery.ps1 (signed,
// RemoteSigned) with the account on standard input. Reads change nothing on
// the server and leave nothing there, so they are not critical operations;
// the package lands in the output folder (rule 163) like a local collection.

type rdScriptExec struct{ a *application }

func (a *application) remoteDiscoveryRunner() *rdRunner {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.remoteDiscovery == nil {
		path := filepath.Join(filepath.Dir(a.update.settingsPath), "remote-discovery.json")
		r := newRDRunner(path, rdScriptExec{a: a})
		r.jobFor = a.remoteDiscoveryJob
		a.remoteDiscovery = r
		go r.Run(context.Background())
	}
	return a.remoteDiscovery
}

// remoteDiscoveryJob names one read: the package goes to the output folder
// with the scope chosen when it was queued.
func (a *application) remoteDiscoveryJob(name string) (rdReadJob, error) {
	a.mu.Lock()
	scope := a.remoteDiscoveryScope
	a.mu.Unlock()
	root := a.vmwareOutputRoot()
	if err := os.MkdirAll(root, 0755); err != nil {
		return rdReadJob{}, fmt.Errorf("the output folder %s could not be made: %v", root, err)
	}
	if err := testOutputWritable(root); err != nil {
		return rdReadJob{}, err
	}
	runID, err := randomHex(16)
	if err != nil {
		return rdReadJob{}, err
	}
	if len(scope.InventoryCategories) == 0 {
		scope.InventoryCategories = strings.Fields(inventoryCategoryNames)
	}
	if scope.EventLogDays == 0 {
		scope.EventLogDays = 7
	}
	if scope.AclExportTimeoutSeconds == 0 {
		scope.AclExportTimeoutSeconds = 120
	}
	return rdReadJob{Name: name, PackageName: rdPackageName(name, time.Now(), runID), RunID: runID, Destination: root,
		InventoryCategories: scope.InventoryCategories, ExportCategories: scope.ExportCategories,
		EventLogDays: scope.EventLogDays, AclTimeoutSeconds: scope.AclExportTimeoutSeconds}, nil
}

func (e rdScriptExec) run(ctx context.Context, arguments []string, cancelPath, resultPath string, line func(string)) error {
	user, password := e.a.remoteDiscoveryRunner().Credentials()
	input, _ := json.Marshal(map[string]string{"user": user, "password": password})
	password = ""
	input = append(input, '\n')
	command := exec.Command(e.a.powerShellPath, arguments...)
	command.Stdin = bytes.NewReader(input)
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			if cancelPath != "" {
				// The script stops the server's pipeline and removes its folder.
				_ = os.WriteFile(cancelPath, []byte("stop"), 0600)
				select {
				case <-done:
					return
				case <-time.After(2 * time.Minute):
				}
			}
			if command.Process != nil {
				_ = command.Process.Kill()
			}
		case <-done:
		}
	}()
	err := e.a.runEngineProcess(command, line, func(*exec.Cmd) {})
	for i := range input {
		input[i] = 0
	}
	return err
}

func (e rdScriptExec) prepare(prefix string) (string, string, error) {
	return e.a.prepareRestoreEngineNamed(prefix, rdRunnerName)
}

func (e rdScriptExec) Check(ctx context.Context, name string, line func(string)) (rdCheckReply, error) {
	var reply rdCheckReply
	directory, runner, err := e.prepare("Remote-Check-")
	if err != nil {
		return reply, err
	}
	defer os.RemoveAll(directory)
	resultPath := filepath.Join(directory, "Result.json")
	arguments := []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "RemoteSigned", "-File", runner,
		"-Target", kerberosName(name), "-Mode", "Check", "-ResultPath", resultPath, "-InputFromStdin"}
	runErr := e.run(ctx, arguments, "", resultPath, line)
	if data, err := os.ReadFile(resultPath); err == nil {
		_ = json.Unmarshal(stripUTF8BOM(data), &reply)
		return reply, nil
	}
	if runErr != nil {
		return reply, fmt.Errorf("the check of %s did not finish: %v", name, runErr)
	}
	return reply, errors.New("the check returned nothing")
}

func (e rdScriptExec) Read(ctx context.Context, job rdReadJob, line func(string)) (rdReadReply, error) {
	var reply rdReadReply
	directory, runner, err := e.prepare("Remote-Read-")
	if err != nil {
		return reply, err
	}
	defer os.RemoveAll(directory)
	collector := filepath.Join(directory, "Export-ServerInventory.ps1")
	if _, err := writeEmbeddedFile("Export-ServerInventory.ps1", collector); err != nil {
		return reply, err
	}
	resultPath := filepath.Join(directory, "Result.json")
	cancelPath := filepath.Join(directory, "Stop-Requested")
	arguments := []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "RemoteSigned", "-File", runner,
		"-Target", kerberosName(job.Name), "-Mode", "Read", "-ResultPath", resultPath, "-InputFromStdin",
		"-CollectorPath", collector, "-DestinationFolder", job.Destination, "-PackageName", job.PackageName, "-RunId", job.RunID,
		"-InventoryCategoryList", strings.Join(job.InventoryCategories, ";"), "-ExportCategoryList", strings.Join(job.ExportCategories, ";"),
		"-EventLogDays", strconv.Itoa(job.EventLogDays), "-AclExportTimeoutSeconds", strconv.Itoa(job.AclTimeoutSeconds), "-CancelPath", cancelPath}
	runErr := e.run(ctx, arguments, cancelPath, resultPath, line)
	if data, err := os.ReadFile(resultPath); err == nil {
		_ = json.Unmarshal(stripUTF8BOM(data), &reply)
		return reply, nil
	}
	if runErr != nil {
		return reply, fmt.Errorf("the read of %s did not finish: %v", job.Name, runErr)
	}
	return reply, errors.New("the read returned nothing")
}

// rdDirectoryEntry is one server computer object of this computer's domain.
type rdDirectoryEntry struct {
	Name      string `json:"name"`
	DNS       string `json:"dns"`
	OS        string `json:"os"`
	LastLogon string `json:"lastLogon"`
}

// remoteDiscoveryDirectory lists the domain's servers (read only, LDAP from
// this computer) so they can be picked.
func (a *application) remoteDiscoveryDirectory(ctx context.Context) (string, []rdDirectoryEntry, error) {
	e := rdScriptExec{a: a}
	directory, runner, err := e.prepare("Remote-Directory-")
	if err != nil {
		return "", nil, err
	}
	defer os.RemoveAll(directory)
	resultPath := filepath.Join(directory, "Result.json")
	arguments := []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "RemoteSigned", "-File", runner,
		"-Target", "localhost", "-Mode", "Directory", "-ResultPath", resultPath, "-InputFromStdin"}
	runErr := e.run(ctx, arguments, "", resultPath, func(string) {})
	var reply struct {
		Domain    string             `json:"domain"`
		Computers []rdDirectoryEntry `json:"computers"`
		Error     string             `json:"error"`
	}
	data, err := os.ReadFile(resultPath)
	if err != nil {
		if runErr != nil {
			return "", nil, fmt.Errorf("Active Directory could not be read: %v", runErr)
		}
		return "", nil, errors.New("Active Directory could not be read.")
	}
	_ = json.Unmarshal(stripUTF8BOM(data), &reply)
	if reply.Error != "" {
		return "", nil, fmt.Errorf("Active Directory could not be read from this computer: %s Join this computer to the domain, or type the server names.", strings.TrimSpace(reply.Error))
	}
	return reply.Domain, reply.Computers, nil
}

func (a *application) handleRemoteDiscovery(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	r := a.remoteDiscoveryRunner()
	if request.Method == http.MethodGet {
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "view": r.View()})
		return
	}
	var input struct {
		Action   string             `json:"action"`
		Servers  []rdAddRequest     `json:"servers"`
		Names    []string           `json:"names"`
		User     string             `json:"user"`
		Password string             `json:"password"`
		AtOnce   int                `json:"atOnce"`
		Scope    *collectionOptions `json:"scope"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	reply := map[string]any{"ok": true}
	switch input.Action {
	case "add":
		added, refused := r.Add(input.Servers)
		reply["added"], reply["refused"] = added, refused
	case "remove":
		removed, refused := r.Remove(input.Names)
		reply["removed"], reply["refused"] = removed, refused
	case "account":
		r.SetAccount(input.User, input.Password)
		input.Password = ""
	case "atonce":
		if err := r.SetAtOnce(input.AtOnce); err != nil {
			writeUserError(response, http.StatusBadRequest, err)
			return
		}
	case "check":
		queued, skipped := r.Queue(input.Names, "check")
		reply["queued"], reply["skipped"] = queued, skipped
	case "read":
		if input.Scope != nil {
			scope := safeSavedOptions(*input.Scope)
			scope.OutputRoot = a.vmwareOutputRoot()
			scope.MigrationBundle = false
			if err := validateCollectionOptions(&scope); err != nil {
				writeUserError(response, http.StatusBadRequest, err)
				return
			}
			a.mu.Lock()
			a.remoteDiscoveryScope = scope
			a.mu.Unlock()
		}
		queued, skipped := r.Queue(input.Names, "read")
		reply["queued"], reply["skipped"] = queued, skipped
	case "stop":
		reply["stopped"] = r.Stop(input.Names)
	case "directory":
		ctx, cancel := context.WithTimeout(request.Context(), 2*time.Minute)
		domain, list, err := a.remoteDiscoveryDirectory(ctx)
		cancel()
		if err != nil {
			writeUserError(response, http.StatusBadGateway, err)
			return
		}
		reply["domain"], reply["computers"] = domain, list
	case "open", "folder":
		pkg := ""
		for _, row := range r.View().Servers {
			if len(input.Names) == 1 && rdKey(row.Name) == rdKey(input.Names[0]) {
				pkg = row.Package
			}
		}
		if pkg == "" {
			writeUserError(response, http.StatusNotFound, errors.New("That server has not been read yet. Read it first."))
			return
		}
		if input.Action == "folder" {
			if err := shellOpenFolder(pkg); err != nil {
				writeUserError(response, http.StatusInternalServerError, err)
				return
			}
			break
		}
		htmlPath, docxPath, summaryPath, packagePath, reportName, err := locateInventoryReport(pkg)
		if err != nil {
			writeUserError(response, http.StatusNotFound, fmt.Errorf("The reports of that read were not found in %s. They may have been moved or deleted.", pkg))
			return
		}
		a.setLoadedReport(htmlPath, packagePath, docxPath, summaryPath, reportName)
	default:
		writeUserError(response, http.StatusBadRequest, errors.New("That action is not known."))
		return
	}
	reply["view"] = r.View()
	writeJSON(response, http.StatusOK, reply)
}
