//go:build windows

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestRemoteDiscoveryReadsThisComputerThroughRemoting runs Check and a small
// Read of the runner over WinRM to localhost: the package comes back over
// the remoting connection, passes its checksum, unpacks into the output
// folder with its reports, and the server keeps no run folder.
func TestRemoteDiscoveryReadsThisComputerThroughRemoting(t *testing.T) {
	folder := t.TempDir()
	runner := filepath.Join(folder, rdRunnerName)
	collector := filepath.Join(folder, "Export-ServerInventory.ps1")
	for name, path := range map[string]string{rdRunnerName: runner, "Export-ServerInventory.ps1": collector} {
		if _, err := writeEmbeddedFile(name, path); err != nil {
			t.Fatal(err)
		}
	}
	run := func(mode string, extra ...string) (string, []byte) {
		result := filepath.Join(folder, mode+".json")
		_ = os.Remove(result)
		arguments := append([]string{"-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "RemoteSigned", "-File", runner, "-Target", "localhost", "-Mode", mode, "-ResultPath", result, "-InputFromStdin"}, extra...)
		command := exec.Command(powershellPath(), arguments...)
		command.Stdin = strings.NewReader(`{"user":"","password":""}` + "\n")
		output, _ := command.CombinedOutput()
		data, _ := os.ReadFile(result)
		return string(output), stripUTF8BOM(data)
	}

	output, data := run("Check")
	var check rdCheckReply
	if err := json.Unmarshal(data, &check); err != nil {
		t.Fatalf("check result: %v\n%s\n%s", err, data, output)
	}
	if check.Error != "" || !check.Connected {
		t.Skipf("WinRM to localhost is not available on this runner: %s (%s)", check.Error, check.Kind)
	}
	if check.Computer == "" || check.PSVersion == "" {
		t.Fatalf("the check read no facts: %+v", check)
	}
	if checks := rdChecksFor("localhost", check.rdFacts, check.Kind, check.Error); len(checks) == 0 {
		t.Fatal("the check made no findings")
	}

	destination := filepath.Join(folder, "Output")
	if err := os.MkdirAll(destination, 0755); err != nil {
		t.Fatal(err)
	}
	runID := "0123456789abcdef0123456789abcdef"
	job := rdReadJob{Name: "localhost", PackageName: rdPackageName("localhost", time.Now(), runID), RunID: runID, Destination: destination,
		InventoryCategories: []string{"Hardware"}, EventLogDays: 1, AclTimeoutSeconds: 60}
	output, data = run("Read", "-CollectorPath", collector, "-DestinationFolder", destination, "-PackageName", job.PackageName, "-RunId", runID,
		"-InventoryCategoryList", "Hardware", "-ExportCategoryList", "", "-EventLogDays", "1", "-AclExportTimeoutSeconds", "60",
		"-CancelPath", filepath.Join(folder, "Stop-Requested"))
	var read rdReadReply
	if err := json.Unmarshal(data, &read); err != nil || read.Error != "" {
		t.Fatalf("read result: %v %s\n%s", err, data, output)
	}
	if !strings.Contains(output, "Starting:") {
		t.Fatalf("the collector's log did not reach this computer:\n%s", output)
	}
	pkg, err := rdFinishRead(job, read)
	if err != nil {
		t.Fatalf("the copied package: %v\n%s", err, output)
	}
	if _, _, _, _, _, err := locateInventoryReport(pkg); err != nil {
		t.Fatalf("the package has no reports: %v", err)
	}
	left, _ := filepath.Glob(filepath.Join(os.Getenv("ProgramData"), "Server Inventory and Migration Manager", "Remote-Discovery", "*"))
	if len(left) > 0 {
		t.Fatalf("the read left its folder on the server: %v", left)
	}
}
