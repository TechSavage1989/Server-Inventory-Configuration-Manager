package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

func hvFirstBootTestPlan() hvBuildPlan {
	return hvBuildPlan{
		Name:     "Lab",
		Cluster:  hvBuildCluster{Enabled: true, Name: "HVCL01"},
		Switches: []hvBuildSwitch{{Name: "SETswitch", ManagementOS: true, ManagementVLAN: "120"}},
		Nodes:    []hvBuildNode{{Name: "HV-NODE02", ESXi: "esx02.example.com"}},
		Layouts: []hvBuildESXiLayout{{
			Host: "esx02.example.com", Gateway: "10.0.20.1", DNSServers: []string{"10.0.20.5", "10.0.20.6"},
			NICs: []hvBuildLayoutNIC{
				{Device: "vmnic2", MAC: "00:50:56:aa:00:02", SpeedMb: 10000, Link: true, Switch: "vSwitch1", Roles: []string{"vm"}},
				{Device: "vmnic0", MAC: "00:50:56:aa:00:00", SpeedMb: 10000, Link: true, Switch: "vSwitch0", Roles: []string{"management", "vm"}},
			},
			VMkernel: []hvBuildLayoutVMK{{Device: "vmk0", Switch: "vSwitch0", IP: "10.0.20.12/24", VLAN: "120", Role: "management"}},
			SavedAt:  time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC),
		}},
	}
}

var hvFirstBootTestEnv = hvBuildFirstBootEnv{LocalDomain: "corp.example.com", LocalTimeZone: "Eastern Standard Time", OutputRoot: `D:\SIMM`}

func TestFirstBootIsSuggestedFromTheESXiLayout(t *testing.T) {
	plan := hvFirstBootTestPlan()
	fb, why, ports, layout, err := hvBuildFirstBootSuggest(plan, "HV-NODE02", hvFirstBootTestEnv)
	if err != nil || layout == nil {
		t.Fatal(err, layout)
	}
	if fb.ComputerName != "HV-NODE02" || fb.MAC != "00-50-56-AA-00-00" || fb.IP != "10.0.20.12/24" || fb.Gateway != "10.0.20.1" || strings.Join(fb.DNS, ",") != "10.0.20.5,10.0.20.6" || fb.VLAN != "120" {
		t.Fatalf("suggestion %+v", fb)
	}
	if fb.TimeZone != "Eastern Standard Time" || fb.Domain != "corp.example.com" || !fb.JoinDomain || fb.ImageIndex != 4 || fb.Firmware != "uefi" || fb.Folder != `D:\SIMM\HyperV-Build-FirstBoot` {
		t.Fatalf("suggestion %+v", fb)
	}
	if !strings.Contains(why["mac"], "vmnic0") || ports[0].Device != "vmnic0" {
		t.Fatalf("reason %q, ports %+v", why["mac"], ports)
	}
	// A value the operator changed is kept and never filled again.
	fb.IP = "10.0.20.40/24"
	fb.Suggested = []string{"mac", "gateway"}
	plan.FirstBoot = []hvBuildFirstBoot{fb}
	again, _, _, _, _ := hvBuildFirstBootSuggest(plan, "HV-NODE02", hvFirstBootTestEnv)
	if again.IP != "10.0.20.40/24" || again.MAC != "00-50-56-AA-00-00" {
		t.Fatalf("operator value lost: %+v", again)
	}
}

func TestFirstBootPreviewHidesSecretsAndBuildsAWellFormedAnswerFile(t *testing.T) {
	plan := hvFirstBootTestPlan()
	preview, err := hvBuildFirstBootPreviewFor(plan, "HV-NODE02", hvFirstBootTestEnv)
	if err != nil || len(preview.Blocks) > 0 || preview.Hash == "" {
		t.Fatal(err, preview.Blocks)
	}
	names := []string{}
	for _, file := range preview.Files {
		names = append(names, file.Path)
		if strings.HasSuffix(file.Path, ".xml") {
			if err := xml.Unmarshal([]byte(file.Text), new(struct{})); err != nil {
				t.Fatal("Autounattend.xml is not well formed:", err)
			}
			if !strings.Contains(file.Text, hvBuildFirstBootMasked) || !strings.Contains(file.Text, "<ComputerName>HV-NODE02</ComputerName>") || !strings.Contains(file.Text, "<TimeZone>Eastern Standard Time</TimeZone>") {
				t.Fatal("answer file misses values:\n" + file.Text)
			}
		}
		if strings.HasSuffix(file.Path, "FirstBoot.ps1") {
			for _, want := range []string{"'00-50-56-AA-00-00'", "$vlan = 120", "'10.0.20.1'", "Enable-PSRemoting", "MSiSCSI"} {
				if !strings.Contains(file.Text, want) {
					t.Fatalf("first boot script misses %s", want)
				}
			}
			for _, forbidden := range []string{"-EncodedCommand", "Bypass", "-WindowStyle Hidden", "Invoke-Expression", "Restart-Computer -Force"} {
				if strings.Contains(file.Text, forbidden) {
					t.Fatalf("first boot script uses %s", forbidden)
				}
			}
		}
		if strings.HasSuffix(file.Path, "SetupComplete.cmd") && (!strings.Contains(file.Text, "RemoteSigned") || strings.Contains(file.Text, "Bypass")) {
			t.Fatal("SetupComplete must run the script with RemoteSigned:\n" + file.Text)
		}
	}
	if strings.Join(names, ",") != "Autounattend.xml,SIMM-FirstBoot/SetupComplete.cmd,SIMM-FirstBoot/FirstBoot.ps1,SIMM-FirstBoot/README.txt" {
		t.Fatal("files", names)
	}
	if len(preview.Changes) != 2 || !strings.Contains(preview.Changes[0], "djoin.exe") {
		t.Fatal("changes", preview.Changes)
	}
	// Any change to the plan changes the hash the build must present.
	plan.FirstBoot = []hvBuildFirstBoot{preview.FirstBoot}
	plan.FirstBoot[0].Gateway = "10.0.20.254"
	plan.FirstBoot[0].Suggested = nil
	changed, _ := hvBuildFirstBootPreviewFor(plan, "HV-NODE02", hvFirstBootTestEnv)
	if changed.Hash == preview.Hash {
		t.Fatal("hash did not change with the plan")
	}
}

func TestFirstBootRefusesUnsafeOrIncompleteSettings(t *testing.T) {
	plan := hvFirstBootTestPlan()
	fb, _, _, _, _ := hvBuildFirstBootSuggest(plan, "HV-NODE02", hvFirstBootTestEnv)
	cases := map[string]func(*hvBuildFirstBoot){
		"gateway":  func(f *hvBuildFirstBoot) { f.Gateway = "10.9.9.1" },
		"name":     func(f *hvBuildFirstBoot) { f.ComputerName = "1234" },
		"mac":      func(f *hvBuildFirstBoot) { f.MAC = "nope" },
		"vlan":     func(f *hvBuildFirstBoot) { f.VLAN = "5000" },
		"timezone": func(f *hvBuildFirstBoot) { f.TimeZone = "Eastern'; rm" },
		"domain":   func(f *hvBuildFirstBoot) { f.Domain = "corp" },
		"folder":   func(f *hvBuildFirstBoot) { f.Folder = `..\x` },
		"hash":     func(f *hvBuildFirstBoot) { f.WindowsSHA256 = "abc" },
		"media":    func(f *hvBuildFirstBoot) { f.WindowsMedia = "ftp://x/y.iso" },
	}
	for name, change := range cases {
		copy := fb
		change(&copy)
		if blocks, _ := hvBuildFirstBootCheck(plan, copy); len(blocks) == 0 {
			t.Errorf("%s was not refused", name)
		}
	}
	plan.Nodes[0].ExistingHost = true
	if blocks, _ := hvBuildFirstBootCheck(plan, fb); len(blocks) == 0 {
		t.Error("a host already running Hyper-V must not be reinstalled")
	}
	weak := []hvBuildFirstBootSecrets{{AdminPassword: "short"}, {AdminPassword: "alllowercase"}, {AdminPassword: "HV-NODE02-Pass1"}, {AdminPassword: "Good-Pass-2026", ProductKey: "ABC"}}
	for _, secrets := range weak {
		copy := secrets
		if hvBuildFirstBootCheckSecrets(fb, &copy) == nil {
			t.Errorf("%+v was accepted", secrets)
		}
	}
}

func TestFirstBootPasswordEncodingMatchesWindowsSetup(t *testing.T) {
	encoded := hvBuildUnattendPassword("P@ss")
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	units := make([]uint16, len(raw)/2)
	for i := range units {
		units[i] = uint16(raw[2*i]) | uint16(raw[2*i+1])<<8
	}
	if string(utf16.Decode(units)) != "P@ssAdministratorPassword" {
		t.Fatal("decoded", string(utf16.Decode(units)))
	}
}

func TestFirstBootBuildWritesANewISOAndDeletesTheJoinData(t *testing.T) {
	plan := hvFirstBootTestPlan()
	fb, _, _, _, _ := hvBuildFirstBootSuggest(plan, "HV-NODE02", hvFirstBootTestEnv)
	dir := t.TempDir()
	fb.Folder = filepath.Join(dir, "out")
	temp := filepath.Join(dir, "temp")
	var gotArgs []string
	djoin := func(_ context.Context, args []string) error {
		gotArgs = args
		save := args[len(args)-1]
		for i, arg := range args {
			if arg == "/savefile" {
				save = args[i+1]
			}
		}
		blob := strings.Repeat("ARAAAAAAAAAAAAAAAAAAAAA", 20) + "=="
		units := utf16.Encode([]rune(blob))
		data := []byte{0xff, 0xfe}
		for _, u := range units {
			data = append(data, byte(u), byte(u>>8))
		}
		return os.WriteFile(save, data, 0o600)
	}
	path, err := hvBuildFirstBootBuild(context.Background(), fb, hvBuildFirstBootSecrets{AdminPassword: "Good-Pass-2026"}, djoin, temp)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(gotArgs[:5], " ") != "/provision /domain corp.example.com /machine HV-NODE02" {
		t.Fatal("djoin args", gotArgs)
	}
	image, err := os.ReadFile(path)
	if err != nil || !bytes.Contains(image, []byte("CD001")) {
		t.Fatal("no ISO", err)
	}
	if !bytes.Contains(image, []byte("<AccountData>ARAAAAAA")) || !bytes.Contains(image, []byte(hvBuildUnattendPassword("Good-Pass-2026"))) {
		t.Fatal("ISO misses the join data or the password")
	}
	if bytes.Contains(image, []byte("Good-Pass-2026")) {
		t.Fatal("the password is in clear text on the media")
	}
	if entries, _ := os.ReadDir(temp); len(entries) != 0 {
		t.Fatal("djoin data left behind:", entries)
	}
	// An existing ISO is never replaced, and no computer account is made.
	gotArgs = nil
	if _, err := hvBuildFirstBootBuild(context.Background(), fb, hvBuildFirstBootSecrets{AdminPassword: "Good-Pass-2026"}, djoin, temp); err == nil || gotArgs != nil {
		t.Fatal("an existing ISO was replaced or djoin ran:", err)
	}
}

func TestWindowsISOHashIsCheckedBeforeItIsAttached(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "WindowsServer.iso")
	data := bytes.Repeat([]byte("windows"), 1<<20)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	want := hex.EncodeToString(sum[:])
	calls := 0
	got, err := hvBuildHashISO(context.Background(), path, func(done, total int64) { calls++ })
	if err != nil || got != want || calls == 0 {
		t.Fatal(got, err, calls)
	}
	fb := hvBuildFirstBoot{WindowsISO: path, WindowsSHA256: strings.ToUpper(want)}
	now := time.Now()
	if hvBuildISOHashProblem(fb, nil, now) == "" {
		t.Fatal("an unchecked ISO was allowed")
	}
	good := &hvBuildISOHash{Path: path, Expected: want, Actual: want, Match: true, At: now}
	if p := hvBuildISOHashProblem(fb, good, now); p != "" {
		t.Fatal(p)
	}
	bad := &hvBuildISOHash{Path: path, Expected: want, Actual: strings.Repeat("0", 64), At: now}
	if hvBuildISOHashProblem(fb, bad, now) == "" || hvBuildISOHashProblem(fb, good, now.Add(2*time.Hour)) == "" {
		t.Fatal("a mismatched or old check was allowed")
	}
	if hvBuildISOHashProblem(hvBuildFirstBoot{WindowsISO: path}, good, now) == "" {
		t.Fatal("no expected hash must block")
	}
}

func TestNetworkStepMovesTheFirstBootVLANToTheSwitch(t *testing.T) {
	plan := hvFirstBootTestPlan()
	plan.Nodes[0].Switches = map[string][]string{"SETswitch": {"NIC1", "NIC2"}}
	script := hvBuildNetworkScript(plan, plan.Nodes[0])
	if !strings.Contains(script, "SIMM-FirstBoot.json") || !strings.Contains(script, "RegistryValue '0'") {
		t.Fatal("network step does not clear the first-boot VLAN tag")
	}
}
