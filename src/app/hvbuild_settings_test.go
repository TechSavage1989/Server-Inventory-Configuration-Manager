package main

import (
	"strings"
	"testing"
)

func TestHVBuildDraftsRecommendedHostSettingsAsSuggestions(t *testing.T) {
	inventory := vmRollingTestInventory()
	drafted, err := hvBuildSuggestFor(inventory, "Prod", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if drafted.Settings != hvBuildRecommendedSettings() {
		t.Fatalf("settings = %+v", drafted.Settings)
	}
	for _, key := range hvBuildSettingKeys {
		found := false
		for _, have := range drafted.Suggested {
			found = found || have == key
		}
		if !found {
			t.Fatalf("%s must be marked as suggested: %v", key, drafted.Suggested)
		}
	}
	// A plan saved before these settings existed leaves them as they are.
	old := drafted
	old.Settings.EnhancedSession, old.Settings.NumaSpanning, old.Settings.PowerPlan = "", "", ""
	old.Nodes[0].Name = "HV1.example.com"
	old.Nodes[0].Switches = map[string][]string{}
	checked, err := hvBuildCheckPlan(old)
	if err != nil {
		t.Fatal(err)
	}
	script := hvBuildHostSettingsScript(checked, "HV1.example.com")
	for _, word := range []string{"EnableEnhancedSessionMode", "NumaSpanningEnabled", "powercfg", "MacAddressMinimum"} {
		if strings.Contains(script, word) {
			t.Fatalf("an old plan must not change %s:\n%s", word, script)
		}
	}
}

func TestHVBuildHostSettingsScriptSetsEachHostOnlyWhereItDiffers(t *testing.T) {
	plan := hvBuildPlan{Name: "Prod", Settings: hvBuildRecommendedSettings(),
		Nodes:    []hvBuildNode{{Name: "HV1.example.com"}, {Name: "HV2.example.com", Later: true}, {Name: "HV3.example.com"}},
		Switches: []hvBuildSwitch{{Name: "SET", ManagementOS: true}}}
	plan.Settings.MACBase = "00:15:5d:0a"
	plan.Settings.NumaSpanning = "off"
	plan.SettingsHosts = []string{"HV-HOST01.example.com", "hv1", " ", "HV-HOST01"}
	checked, err := hvBuildCheckPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	if checked.Settings.MACBase != "00-15-5D-0A" {
		t.Fatalf("MAC base = %q", checked.Settings.MACBase)
	}
	if strings.Join(checked.SettingsHosts, ",") != "HV-HOST01.example.com" {
		t.Fatalf("settings hosts must drop blanks, plan nodes and repeats: %v", checked.SettingsHosts)
	}
	step, ok := hvBuildStepByID(checked, "hostsettings")
	if !ok || step.Missing != "" {
		t.Fatalf("step = %+v", step)
	}
	computers := hvBuildStepComputers(checked, step)
	if strings.Join(computers, ",") != "HV1.example.com,HV3.example.com,HV-HOST01.example.com" {
		t.Fatalf("computers = %v (the waiting node is left out, the existing host added)", computers)
	}
	ranges := map[string]bool{}
	for _, computer := range computers {
		script, err := hvBuildScript(checked, "hostsettings", computer)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"Hyper-V\\Set-VMHost -EnableEnhancedSessionMode $w", "$want = $true", "Hyper-V\\Set-VMHost -NumaSpanningEnabled $w", "$want = $false", "powercfg.exe /setactive 8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c", "Hyper-V\\Set-VMHost -MacAddressMinimum"} {
			if !strings.Contains(script, want) {
				t.Fatalf("%s: script lacks %q", computer, want)
			}
		}
		minimum, maximum, ok := hvBuildMACRange(checked, computer)
		if !ok || !strings.Contains(script, vmPSQuote(minimum)) || !strings.Contains(script, vmPSQuote(maximum)) || ranges[minimum] {
			t.Fatalf("%s: range %s-%s must be in its script and its own", computer, minimum, maximum)
		}
		ranges[minimum] = true
	}
	if minimum, maximum, _ := hvBuildMACRange(checked, "HV3.example.com"); minimum != "00155D0A0300" || maximum != "00155D0A03FF" {
		t.Fatalf("node 3's range must stay its place in the plan, waiting nodes counted: %s-%s", minimum, maximum)
	}
	if minimum, _, _ := hvBuildMACRange(checked, "HV-HOST01"); minimum != "00155D0A0400" {
		t.Fatalf("the existing host follows the nodes: %s", minimum)
	}
	if _, err := hvBuildScript(checked, "hostsettings", "OTHER.example.com"); err == nil {
		t.Fatal("a computer outside the plan must be refused")
	}
	if !strings.Contains(hvBuildSettingsSummary(checked), "Also on HV-HOST01.example.com") {
		t.Fatalf("summary = %s", hvBuildSettingsSummary(checked))
	}
}

func TestHVBuildHostSettingsReachExistingHostsWhileNodesWait(t *testing.T) {
	plan := hvBuildPlan{Name: "Prod", Settings: hvBuildRecommendedSettings(), Nodes: []hvBuildNode{{}}, Switches: []hvBuildSwitch{{Name: "SET", ManagementOS: true}}}
	checked, err := hvBuildCheckPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	if step, _ := hvBuildStepByID(checked, "hostsettings"); step.Missing == "" {
		t.Fatal("with no node named and no existing host the step cannot run")
	}
	checked.SettingsHosts = []string{"HV-HOST01.example.com"}
	if checked, err = hvBuildCheckPlan(checked); err != nil {
		t.Fatal(err)
	}
	for _, step := range hvBuildSteps(checked) {
		if step.ID == "hostsettings" && step.Missing != "" {
			t.Fatalf("existing hosts take the settings while the new node waits: %s", step.Missing)
		}
		if step.ID != "hostsettings" && step.Where == hvWhereEach && step.Missing == "" {
			t.Fatalf("step %s must still wait for the node's name", step.ID)
		}
	}
	if computers := hvBuildStepComputers(checked, hvBuildStepInfo{ID: "hostsettings", Where: hvWhereEach}); strings.Join(computers, ",") != "HV-HOST01.example.com" {
		t.Fatalf("computers = %v", computers)
	}
	script, err := hvBuildScript(checked, "hostsettings", "HV-HOST01.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(script, "Add-VMMigrationNetwork") {
		t.Fatal("an existing host keeps its own live migration networks")
	}
}

func TestHVBuildRefusesBadHostSettings(t *testing.T) {
	for _, value := range []string{"01-15-5D-0A", "00-15-5D", "00-15-5D-0A-01", "GG-15-5D-0A"} {
		plan := hvBuildPlan{Name: "Prod", Nodes: []hvBuildNode{{Name: "HV1"}}, Switches: []hvBuildSwitch{{Name: "SET"}}}
		plan.Settings.MACBase = value
		if _, err := hvBuildCheckPlan(plan); err == nil {
			t.Fatalf("MAC base %q must be refused", value)
		}
	}
	plan := hvBuildPlan{Name: "Prod", Nodes: []hvBuildNode{{Name: "HV1"}}, Switches: []hvBuildSwitch{{Name: "SET"}}, SettingsHosts: []string{"bad name;"}}
	if _, err := hvBuildCheckPlan(plan); err == nil {
		t.Fatal("a bad host name must be refused")
	}
	plan = hvBuildPlan{Name: "Prod", Nodes: []hvBuildNode{{Name: "HV1"}}, Switches: []hvBuildSwitch{{Name: "SET"}}}
	plan.Settings.EnhancedSession, plan.Settings.NumaSpanning, plan.Settings.PowerPlan = "maybe", "ON", "balanced"
	checked, err := hvBuildCheckPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	if checked.Settings.EnhancedSession != "" || checked.Settings.NumaSpanning != "on" || checked.Settings.PowerPlan != "" {
		t.Fatalf("settings = %+v", checked.Settings)
	}
}

func TestHVBuildRecognisesTheESXiHostAlreadyRebuilt(t *testing.T) {
	inventory := vmRollingTestInventory()
	for index := range inventory.Hosts {
		inventory.Hosts[index].ConnectionState = "connected"
	}
	drafted, err := hvBuildSuggestFor(inventory, "Prod", true, nil)
	if err != nil {
		t.Fatal(err)
	}
	// The ESXi host behind the last drafted node became HV-HOST01 under a
	// new name: the read finds one of its MAC addresses.
	rebuilt := drafted.Nodes[len(drafted.Nodes)-1]
	mac := ""
	for _, list := range rebuilt.SourceNICs {
		if len(list) > 0 {
			mac = list[0].MAC
		}
	}
	if mac == "" {
		t.Fatalf("the drafted node has no ESXi MAC addresses: %+v", rebuilt)
	}
	read := hvBuildTestCluster()
	read.Template.MACs = hvStrings{strings.ToLower(strings.ReplaceAll(mac, "-", ":"))}
	plan, err := hvBuildAdopt(&drafted, read)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Nodes) != len(drafted.Nodes)-1 {
		t.Fatalf("the rebuilt host must leave the plan: %d nodes", len(plan.Nodes))
	}
	for _, node := range plan.Nodes {
		if node.ESXi == rebuilt.ESXi {
			t.Fatalf("%s was kept", rebuilt.ESXi)
		}
	}
	if !strings.Contains(strings.Join(plan.Notes, " "), "was rebuilt as HV-HOST01 (same network adapters)") {
		t.Fatalf("notes = %v", plan.Notes)
	}
	if plan.Settings.EnhancedSession != "on" || plan.Settings.PowerPlan != "high" || plan.Settings.MaxMigrations != 4 {
		t.Fatalf("settings = %+v (recommended, live migration as the cluster has it)", plan.Settings)
	}

	// The management address ESXi had is now the Hyper-V host's.
	if rebuilt.ManagementIP != "" {
		read = hvBuildTestCluster()
		read.Template.Addresses = hvStrings{strings.SplitN(rebuilt.ManagementIP, "/", 2)[0]}
		plan, err = hvBuildAdopt(&drafted, read)
		if err != nil {
			t.Fatal(err)
		}
		if len(plan.Nodes) != len(drafted.Nodes)-1 {
			t.Fatal("the management address must match the rebuilt host too")
		}
	}
	// Nothing in common: every drafted node stays.
	plan, err = hvBuildAdopt(&drafted, hvBuildTestCluster())
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Nodes) != len(drafted.Nodes) {
		t.Fatalf("no match must keep every node: %d of %d", len(plan.Nodes), len(drafted.Nodes))
	}
}
