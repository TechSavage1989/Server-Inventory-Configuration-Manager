package main

import (
	"strings"
	"testing"
)

// The certificate step copies each certificate one computer has with its
// private key to every computer that lacks it, both ways, without a file,
// and only the step's own secret reaches it.
func TestHVBuildCopiesShieldedVMCertificatesBetweenNodes(t *testing.T) {
	plan := hvBuildTestPlan(t)
	plan.Cluster.Join = true
	plan.Existing = &hvBuildExisting{Kind: "cluster", Name: plan.Cluster.Name, Members: []hvBuildMember{{Name: "HV-OLD01"}}}
	computers := hvBuildSVMComputers(plan)
	if len(computers) < 2 || computers[0] != "HV-OLD01" {
		t.Fatalf("computers = %v", computers)
	}
	steps := []string{}
	for _, step := range hvBuildSteps(plan) {
		steps = append(steps, step.ID)
	}
	joined := strings.Join(steps, ",")
	if !strings.Contains(joined, "validate,svmcerts,cluster") {
		t.Fatalf("steps = %s", joined)
	}
	script, err := hvBuildScript(plan, "svmcerts", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"'HV-OLD01'",
		"$cert.Export('Pfx', $pw)",
		"[Guid]::NewGuid()",
		"MachineKeySet, PersistKeySet, Exportable",
		"$store.Open('ReadWrite')",
		"does not show its private key",
		"Met ('Every computer already has the same '",
		"with its private key from ' + $o.from + ' to ' + $computer",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("certificate script lacks %q", want)
		}
	}
	// No PFX file is written for the copy, nothing is removed and no
	// program is started.
	for _, never := range []string{"Export-PfxCertificate", "Remove-Item", "Start-Process", "certutil", "CredSSP", "-EncodedCommand", ".Remove("} {
		if strings.Contains(script, never) {
			t.Fatalf("certificate script contains %q", never)
		}
	}
	// A backup needs its own password and never replaces a file.
	plan.Cluster.CertBackup = `C:\SVM-Backup`
	backup, _ := hvBuildScript(plan, "svmcerts", "")
	for _, want := range []string{"'C:\\SVM-Backup'", "Type a password for the backup", "FileMode]::CreateNew", "is never replaced"} {
		if !strings.Contains(backup, want) {
			t.Fatalf("backup script lacks %q", want)
		}
	}
	// Joining warns when the certificates differ.
	cluster, _ := hvBuildScript(plan, "cluster", "")
	if !strings.Contains(cluster, "lack Shielded VM local certificates another node has") {
		t.Fatal("the join step does not warn about missing certificates")
	}
	// The backup folder is checked like any output folder.
	plan.Cluster.CertBackup = `relative\folder`
	if _, err := hvBuildCheckPlan(plan); err == nil {
		t.Fatal("a relative backup folder was accepted")
	}
}

func TestHVBuildShieldedCertificatesMissingText(t *testing.T) {
	a := hvBuildShieldedCert{Thumbprint: strings.Repeat("A", 40), HasPrivateKey: true}
	b := hvBuildShieldedCert{Thumbprint: strings.Repeat("B", 40), HasPrivateKey: true}
	if text := hvBuildSVMMissing(map[string][]hvBuildShieldedCert{"HV1": {a, b}, "HV2": {a, b}}); text != "" {
		t.Fatalf("same certificates reported as different: %s", text)
	}
	text := hvBuildSVMMissing(map[string][]hvBuildShieldedCert{"HV1": {a}, "HV2": {b}, "HV3": {{Thumbprint: a.Thumbprint}}})
	for _, want := range []string{"HV1 lacks 1", "HV2 lacks 1", "HV3 lacks 2"} {
		if !strings.Contains(text, want) {
			t.Fatalf("%q lacks %q", text, want)
		}
	}
	clean := hvBuildCleanShieldedCerts([]hvBuildShieldedCert{{Thumbprint: "not a thumbprint"}, {Thumbprint: strings.ToLower(a.Thumbprint), Subject: "CN=Shielded VM Encryption Certificate (UntrustedGuardian) (HV1)\n"}})
	if len(clean) != 1 || clean[0].Thumbprint != a.Thumbprint || strings.Contains(clean[0].Subject, "\n") {
		t.Fatalf("clean = %+v", clean)
	}
}
