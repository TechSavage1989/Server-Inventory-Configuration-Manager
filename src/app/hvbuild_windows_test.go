//go:build windows

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestBuildHyperVHostEngineOnThisComputer runs Build-HyperVHost.ps1 on the
// runner, which has no Hyper-V role: Read, a preview of the roles step whose
// change hash must match Go's, and applies that must change nothing because
// their approval does not match.
func TestBuildHyperVHostEngineOnThisComputer(t *testing.T) {
	folder := t.TempDir()
	script := filepath.Join(folder, hvBuildScriptName)
	if err := os.WriteFile(script, hvBuildScriptData, 0600); err != nil {
		t.Fatal(err)
	}
	const secret = "Synthetic-Secret-8d1f"
	run := func(name string, arguments []string, account bool) []byte {
		result := filepath.Join(folder, name+".json")
		full := append([]string{"-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "RemoteSigned", "-File", script, "-ResultPath", result}, arguments...)
		if account {
			full = append(full, "-CredentialFromInput")
		}
		command := exec.Command(powershellPath(), full...)
		if account {
			command.Stdin = strings.NewReader(`{"user":"EXAMPLE\\tester","password":"` + secret + `","secrets":{"cloudKey":"` + secret + `"}}` + "\n")
		}
		output, _ := command.CombinedOutput()
		data, err := os.ReadFile(result)
		if err != nil {
			t.Fatalf("%s wrote no result: %v\n%s", name, err, output)
		}
		if strings.Contains(string(output), secret) || strings.Contains(string(data), secret) {
			t.Fatalf("%s: the password reached the output or the result", name)
		}
		return data
	}
	here, _ := os.Hostname()

	facts := &hvBuildFacts{}
	if err := hvRemoteParseResult(run("read", []string{"-Mode", "Read", "-Computers", here}, true), facts); err != nil {
		t.Fatal(err)
	}
	node, ok := facts.Nodes[here]
	if !ok || !node.OK || node.Facts == nil || node.Facts.Computer == "" || node.Facts.Build == 0 || len(node.Facts.Disks) == 0 {
		t.Fatalf("read %+v", facts)
	}
	if facts.Local.Computer == "" || facts.Local.Account == "" {
		t.Fatalf("local facts %+v", facts.Local)
	}
	// The read reports the iSCSI service and, while it has not made the
	// name, the name Windows will use; it never starts the service.
	node.Facts.noteISCSI()
	if node.Facts.ISCSIService == nil {
		t.Fatalf("the read has no iSCSI service facts: %+v", node.Facts)
	}
	switch node.Facts.ISCSIState {
	case hvBuildISCSINamed:
		if node.Facts.Initiator == "" || node.Facts.ExpectedInitiator != "" {
			t.Fatalf("named state %+v", node.Facts)
		}
	case hvBuildISCSIStopped:
		if !strings.HasPrefix(node.Facts.ExpectedInitiator, hvBuildMicrosoftIQNPrefix) || node.Facts.ExpectedInitiator != strings.ToLower(node.Facts.ExpectedInitiator) {
			t.Fatalf("expected initiator %q", node.Facts.ExpectedInitiator)
		}
	}
	t.Logf("iSCSI: service %+v, port %v, state %q, name %q, expected %q, error %q", *node.Facts.ISCSIService, node.Facts.ISCSIPort, node.Facts.ISCSIState, node.Facts.Initiator, node.Facts.ExpectedInitiator, node.Facts.ISCSIError)
	t.Logf("read %s: %s, %d adapters, %d disks, features %v", node.Facts.Computer, node.Facts.Caption, len(node.Facts.Adapters), len(node.Facts.Disks), node.Facts.Features)

	plan := hvBuildPlan{Name: "Runner build", Nodes: []hvBuildNode{{Name: here}}, Switches: []hvBuildSwitch{{Name: "SET-Test", ManagementOS: true}}, Storage: hvBuildStorage{Kind: "iscsi", MPIO: true, Portals: []string{"192.0.2.5:3260"}}}
	plan, err := hvBuildCheckPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	body, err := hvBuildScript(plan, "roles", here)
	if err != nil {
		t.Fatal(err)
	}
	stepPath := filepath.Join(folder, "Step.ps1")
	if err := os.WriteFile(stepPath, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	var preview struct {
		Runs []hvBuildRun `json:"runs"`
	}
	if err := hvRemoteParseResult(run("preview", []string{"-Mode", "Run", "-Computers", here, "-StepPath", stepPath}, false), &preview); err != nil {
		t.Fatal(err)
	}
	if len(preview.Runs) != 1 || !preview.Runs[0].OK || preview.Runs[0].Output == nil {
		t.Fatalf("preview = %+v", preview)
	}
	output := preview.Runs[0].Output
	if output.Hash != hvBuildChangeHash(output.Changes) {
		t.Fatalf("PowerShell's change hash %s differs from Go's %s for %q", output.Hash, hvBuildChangeHash(output.Changes), output.Changes)
	}
	if len(output.Applied) != 0 || output.Refused != "" || output.Error != "" {
		t.Fatalf("a preview changed something: %+v", output)
	}
	if !vmHyperVHere() && len(output.Changes)+len(output.Blocks) == 0 {
		t.Fatalf("a computer without Hyper-V lists nothing to install: %+v", output)
	}
	t.Logf("preview: changes %q, blocks %q, notes %q", output.Changes, output.Blocks, output.Notes)

	// The storage, network and validation scripts with every 3.3.9 branch
	// (paired iSCSI paths, an initiator name, a rename by MAC address, an
	// explicit MPIO policy, a test disk) run as previews here: PowerShell's
	// change list must hash like Go's, and a preview changes nothing.
	field := hvBuildPlan{Name: "Runner field build", Nodes: []hvBuildNode{{Name: here, Initiator: "iqn.2000-01.com.example:node1",
		Switches:     map[string][]string{"SET-Test": {"Port A"}},
		Storage:      []hvBuildNodeNIC{{Adapter: "Port B", IP: "198.51.100.21/24"}, {Adapter: "Port C", IP: "203.0.113.21/24"}},
		AdapterNames: []hvBuildAdapterName{{MAC: "02-00-5E-00-53-01", Name: "Uplink 1", From: "Port A"}, {MAC: "02-00-5E-00-53-02", Name: "iSCSI-A", From: "Port B"}}}},
		Switches: []hvBuildSwitch{{Name: "SET-Test", ManagementOS: true}},
		Storage:  hvBuildStorage{Kind: "iscsi", MPIO: true, LoadBalance: "LQD", Portals: []string{"198.51.100.5:3260", "198.51.100.6:3260", "203.0.113.5:3260", "203.0.113.6:3260"}},
		Cluster:  hvBuildCluster{Enabled: true, Join: true, Name: "EXAMPLECLU", TestDisk: "600A0B80EXAMPLE0000000000000000FF"}}
	field, err = hvBuildCheckPlan(field)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"network", "storage", "validate", hvBuildISCSIStepPrefix + here} {
		computer, target := here, here
		if id == "validate" {
			computer, target = "", ""
		}
		fileID := strings.ReplaceAll(id, ":", "-")
		body, err := hvBuildScript(field, id, computer)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(folder, "Field-"+fileID+".ps1")
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		arguments := []string{"-Mode", "Run", "-StepPath", path}
		if target != "" {
			arguments = append(arguments, "-Computers", target)
		}
		var result struct {
			Runs []hvBuildRun `json:"runs"`
		}
		if err := hvRemoteParseResult(run("field-"+fileID, arguments, false), &result); err != nil {
			t.Fatal(err)
		}
		if len(result.Runs) != 1 || result.Runs[0].Output == nil {
			t.Fatalf("%s preview = %+v", id, result.Runs)
		}
		out := result.Runs[0].Output
		if out.Hash != hvBuildChangeHash(out.Changes) {
			t.Fatalf("%s: PowerShell's change hash differs from Go's for %q", id, out.Changes)
		}
		if strings.HasPrefix(id, hvBuildISCSIStepPrefix) && (len(out.Changes) > 1 || (len(out.Changes) == 1 && out.Changes[0] != hvBuildISCSIStartText)) {
			t.Fatalf("the iSCSI service step lists %q", out.Changes)
		}
		if len(out.Applied) != 0 || out.Error != "" {
			t.Fatalf("%s: a preview changed something or failed: %+v", id, out)
		}
		t.Logf("%s preview: changes %q, blocks %q, notes %q", id, out.Changes, out.Blocks, out.Notes)
		if id == "network" && !strings.Contains(strings.Join(out.Blocks, "|"), "No physical adapter has the MAC address 02-00-5E-00-53-01") {
			t.Fatalf("a MAC address the runner does not have must block the rename: %q", out.Blocks)
		}
	}

	approved := filepath.Join(folder, "Approved.json")
	data, _ := json.Marshal(map[string]string{here: strings.Repeat("0", 64)})
	if err := os.WriteFile(approved, data, 0600); err != nil {
		t.Fatal(err)
	}
	var refused struct {
		Runs []hvBuildRun `json:"runs"`
	}
	if err := hvRemoteParseResult(run("refused", []string{"-Mode", "Run", "-Computers", here, "-StepPath", stepPath, "-ApprovedPath", approved, "-Apply"}, false), &refused); err != nil {
		t.Fatal(err)
	}
	if len(refused.Runs) != 1 || refused.Runs[0].Output == nil || refused.Runs[0].Output.Refused == "" || len(refused.Runs[0].Output.Applied) != 0 {
		t.Fatalf("an apply with the wrong approval was not refused: %+v", refused.Runs)
	}
	var missing struct {
		Runs []hvBuildRun `json:"runs"`
	}
	if err := hvRemoteParseResult(run("missing", []string{"-Mode", "Run", "-Computers", here, "-StepPath", stepPath, "-Apply"}, false), &missing); err != nil {
		t.Fatal(err)
	}
	if len(missing.Runs) != 1 || missing.Runs[0].Error == "" || missing.Runs[0].Output != nil {
		t.Fatalf("an apply without any approval ran: %+v", missing.Runs)
	}
}

// TestHVBuildScriptsParseInWindowsPowerShell parses every step script of a
// full cluster plan with the Windows PowerShell parser.
func TestHVBuildScriptsParseInWindowsPowerShell(t *testing.T) {
	folder := t.TempDir()
	count := 0
	for name, plan := range hvBuildStorageVariants(t) {
		for _, step := range hvBuildSteps(plan) {
			for index, computer := range hvBuildStepComputers(plan, step) {
				script, err := hvBuildScript(plan, step.ID, computer)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(folder, name+"-"+step.ID+"-"+string(rune('a'+index))+".ps1"), []byte(script), 0600); err != nil {
					t.Fatal(err)
				}
				count++
			}
		}
	}
	check := `$bad = 0; foreach ($file in Get-ChildItem -LiteralPath $args[0] -Filter *.ps1) { $tokens = $null; $errors = $null; [void][System.Management.Automation.Language.Parser]::ParseFile($file.FullName, [ref]$tokens, [ref]$errors); foreach ($e in $errors) { $bad++; [Console]::Out.WriteLine($file.Name + ':' + $e.Extent.StartLineNumber + ': ' + $e.Message) } }; [Console]::Out.WriteLine('bad=' + $bad)`
	checker := filepath.Join(t.TempDir(), "Check.ps1")
	if err := os.WriteFile(checker, []byte(check), 0600); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command(powershellPath(), "-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", checker, folder).CombinedOutput()
	if err != nil || !strings.Contains(string(output), "bad=0") {
		t.Fatalf("%d scripts, parse errors: %v\n%s", count, err, output)
	}
}

// hvBuildStorageVariants are plans that together reach every branch of the
// step scripts: a new cluster, the field build with paired iSCSI paths, a
// joining node with an initiator name, renamed adapters, an MPIO policy and
// a test disk, MPIO off, Fibre Channel, and a standalone host.
func hvBuildStorageVariants(t *testing.T) map[string]hvBuildPlan {
	t.Helper()
	check := func(plan hvBuildPlan) hvBuildPlan {
		plan, err := hvBuildCheckPlan(plan)
		if err != nil {
			t.Fatal(err)
		}
		return plan
	}
	plans := map[string]hvBuildPlan{"new": hvBuildTestPlan(t), "field": hvBuildFieldPlan(t), "physical": hvBuildPhysicalLMPlan(t)}
	join := hvBuildFieldPlan(t)
	join.Nodes = append([]hvBuildNode(nil), join.Nodes[:1]...)
	join.Nodes[0].Initiator = "iqn.2000-01.com.example:node1"
	join.Nodes[0].AdapterNames = []hvBuildAdapterName{{MAC: "02-00-5E-00-53-01", Name: "Uplink 1", From: "SLOT 1 Port 1"}, {MAC: "02-00-5E-00-53-02", Name: "iSCSI-A", From: "SLOT 3 Port 1"}, {MAC: "02-00-5E-00-53-03", Name: "iscsi-a"}}
	join.Storage.LoadBalance, join.Storage.Disks = "LQD", nil
	join.Cluster.Join, join.Cluster.TestDisk = true, "600A0B80EXAMPLE0000000000000000FF"
	plans["join"] = check(join)
	off := hvBuildFieldPlan(t)
	off.Storage.MPIO = false
	plans["mpio-off"] = check(off)
	off.Storage.AllPathsWithoutMPIO = true
	plans["mpio-off-all"] = check(off)
	routed := hvBuildFieldPlan(t)
	routed.Storage.Portals = []string{"192.0.2.200:3260"}
	plans["routed"] = check(routed)
	fc := hvBuildFieldPlan(t)
	fc.Storage.Kind, fc.Storage.Portals, fc.Storage.Arrays, fc.Storage.LoadBalance = "fc", nil, []hvBuildArray{{Vendor: "EXAMPLE", Product: "Array LUN"}}, "RR"
	plans["fc"] = check(fc)
	single := hvBuildFieldPlan(t)
	single.Nodes = single.Nodes[:1]
	single.Nodes[0].Storage = nil
	single.Cluster = hvBuildCluster{}
	plans["standalone"] = check(single)
	return plans
}
