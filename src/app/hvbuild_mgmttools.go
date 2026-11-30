package main

// Management tools (rule 43, 2026-11-30, owner: a node built by Build
// Hyper-V hosts had no Hyper-V Manager or Failover Cluster Manager). Install
// roles also installs the management tools of the roles it installs, unless
// the plan's SkipManagementTools is set; check 18 (Management tools) reads
// which are installed on every node and existing member, and its Fix is the
// per-node step "mgmttools:<node>", which installs only the missing ones on
// that one computer. Untagged so the rules and scripts are tested
// everywhere.

import (
	"fmt"
	"strings"
)

const hvBuildMgmtToolsStepPrefix = "mgmttools:"

// hvBuildMgmtTool is one Windows feature that manages a role.
type hvBuildMgmtTool struct {
	Name  string // Windows feature name
	Title string // what people know it as
	// GUI tools need the Desktop Experience; Server Core cannot install
	// them and is managed from another computer instead.
	GUI bool
	// Cluster tools are wanted only on clustered computers.
	Cluster bool
}

// hvBuildMgmtTools lists every management tool the build installs.
var hvBuildMgmtTools = []hvBuildMgmtTool{
	{Name: "Hyper-V-Tools", Title: "Hyper-V Manager", GUI: true},
	{Name: "Hyper-V-PowerShell", Title: "Hyper-V Module for Windows PowerShell"},
	{Name: "RSAT-Clustering-Mgmt", Title: "Failover Cluster Manager", GUI: true, Cluster: true},
	{Name: "RSAT-Clustering-PowerShell", Title: "Failover Cluster Module for Windows PowerShell", Cluster: true},
}

// hvBuildMgmtToolsFor lists the tools a computer should have: the PowerShell
// modules always (later steps use them), the GUI tools unless the plan turns
// them off, and the cluster tools only when clustered.
func hvBuildMgmtToolsFor(plan hvBuildPlan, clustered bool) []hvBuildMgmtTool {
	out := []hvBuildMgmtTool{}
	for _, tool := range hvBuildMgmtTools {
		if tool.Cluster && !clustered {
			continue
		}
		if tool.GUI && plan.SkipManagementTools {
			continue
		}
		out = append(out, tool)
	}
	return out
}

func hvBuildMgmtToolNames(tools []hvBuildMgmtTool, gui bool) []string {
	out := []string{}
	for _, tool := range tools {
		if tool.GUI == gui {
			out = append(out, tool.Name)
		}
	}
	return out
}

// hvBuildFeatureInstallScript installs each feature of names that is
// missing and, on Server Core, notes the GUI ones instead of installing
// them. Installed features are notes; nothing is removed.
func hvBuildFeatureInstallScript(names, gui []string) string {
	return `
    $installType = ''
    try { $installType = [string](Get-ItemProperty -LiteralPath 'HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion' -ErrorAction Stop).InstallationType } catch { }
    $guiTools = ` + psList(gui) + `
    foreach ($name in ` + psList(names) + `) {
        $feature = Get-WindowsFeature -Name $name
        if (-not $feature) { Note ($name + ' is not available on this edition.'); continue }
        if ($installType -eq 'Server Core' -and $guiTools -contains $name -and -not $feature.Installed) { Note ($feature.DisplayName + ' needs the Desktop Experience; this is Server Core, so manage it from another computer with the Remote Server Administration Tools.'); continue }
        if ([string]$feature.InstallState -eq 'InstallPending') { Note ($feature.DisplayName + ' is installed and waits for a restart.'); $state.restart = $true }
        elseif ($feature.Installed) { Note ($feature.DisplayName + ' is installed.') }
        else {
            Plan-Change ('Install the Windows feature ' + $feature.DisplayName + ' (' + $name + ')') { param($n) $r = Install-WindowsFeature -Name $n; if (-not $r.Success) { throw ('Windows could not install ' + $n + ' (' + [string]$r.ExitCode + ').') }; if ([string]$r.RestartNeeded -eq 'Yes') { $state.restart = $true } } $name
        }
    }
`
}

func hvBuildMgmtToolsNode(id string) string {
	if !strings.HasPrefix(id, hvBuildMgmtToolsStepPrefix) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(id, hvBuildMgmtToolsStepPrefix))
}

// hvBuildMgmtToolsComputer finds the computer a per-node step names among
// the active nodes, the hosts given the host settings and the existing
// cluster members, and says whether it is clustered.
func hvBuildMgmtToolsComputer(full hvBuildPlan, name string) (string, bool, bool) {
	if node, found := hvBuildNodeByName(hvBuildActive(full), name); found && node.Name != "" {
		return node.Name, full.Cluster.Enabled, true
	}
	for _, member := range hvBuildMembers(full) {
		if strings.EqualFold(member, name) || hvBuildShort(member) == hvBuildShort(name) {
			return member, true, true
		}
	}
	for _, host := range full.SettingsHosts {
		if strings.EqualFold(host, name) {
			return host, full.Existing != nil && full.Existing.Kind == "cluster", true
		}
	}
	return "", false, false
}

// hvBuildMgmtToolsStep is check 18's Fix for one computer.
func hvBuildMgmtToolsStep(full hvBuildPlan, id string) (hvBuildStepInfo, bool) {
	name := hvBuildMgmtToolsNode(id)
	if name == "" {
		return hvBuildStepInfo{}, false
	}
	computer, clustered, found := hvBuildMgmtToolsComputer(full, name)
	if !found {
		return hvBuildStepInfo{}, false
	}
	titles := []string{}
	for _, tool := range hvBuildMgmtToolsFor(hvBuildPlan{}, clustered) {
		titles = append(titles, tool.Title)
	}
	return hvBuildStepInfo{
		ID:     hvBuildMgmtToolsStepPrefix + computer,
		Title:  "Install management tools on " + computer,
		Detail: "Installs whichever of " + strings.Join(titles, ", ") + " is missing on " + computer + " only. Nothing else changes and no restart is needed.",
		Where:  hvWhereEach,
	}, true
}

// hvBuildMgmtToolsScript installs the missing tools on one computer. The
// Fix always offers the GUI tools: the operator chose it for this computer.
func hvBuildMgmtToolsScript(full hvBuildPlan, computer string) string {
	_, clustered, _ := hvBuildMgmtToolsComputer(full, computer)
	tools := hvBuildMgmtToolsFor(hvBuildPlan{}, clustered)
	names := []string{}
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	return `
if (-not (Get-Command Get-WindowsFeature -ErrorAction SilentlyContinue)) { Block 'This is not Windows Server: Get-WindowsFeature is missing.' }
else {` + hvBuildFeatureInstallScript(names, hvBuildMgmtToolNames(tools, true)) + `}
`
}

// --- 18. Management tools ---------------------------------------------

const hvFixMgmtTools = "mgmttools"

func init() {
	hvRegisterCheckFix(hvCheckFix{ID: hvFixMgmtTools, Title: "Install the missing management tools on this computer", Kind: "step", Step: hvBuildMgmtToolsStepPrefix + "%s"})
	read := hvCheckGate{Step: hvCheckStepRead, Phase: hvCheckPre}
	hvRegisterCheck(hvCheckDef{ID: "mgmt-tools", Number: 18, Title: "Management tools", Gates: []hvCheckGate{read, {"roles", hvCheckPost}, {"cluster", hvCheckPost}}, Run: hvCheckMgmtToolsRun})
}

func hvCheckMgmtToolsRun(in *hvCheckInput) []hvCheckResult {
	out := []hvCheckResult{}
	for _, name := range in.computers() {
		facts := in.node(name)
		if bad := hvCheckUnreached(name, facts); bad != nil {
			out = append(out, *bad)
			continue
		}
		target := hvCheckLabel(name, facts)
		if len(facts.Tools.Features) == 0 {
			out = append(out, hvCheckR(target, "Management tools", hvCheckSkip, "Read", "Not read", "", "Windows features could not be read on this computer."))
			continue
		}
		if facts.Tools.Features["Hyper-V"] != "Installed" && !in.isMember(name) {
			out = append(out, hvCheckR(target, "Management tools", hvCheckSkip, "Hyper-V installed", "Not installed yet", "", "Install roles installs the management tools with the roles."))
			continue
		}
		clustered := in.isMember(name) || facts.Cluster != "" || in.Plan.Cluster.Enabled
		for _, tool := range hvBuildMgmtToolsFor(hvBuildPlan{}, clustered) {
			state := facts.Tools.Features[tool.Name]
			switch {
			case state == "Installed":
				out = append(out, hvCheckR(target, tool.Title, hvCheckPass, "Installed", "Installed", ""))
			case state == "InstallPending":
				out = append(out, hvCheckR(target, tool.Title, hvCheckWarn, "Installed", "Waits for a restart", hvFixRestart, "Restart the computer to finish installing it."))
			case tool.GUI && facts.Tools.ServerCore:
				out = append(out, hvCheckR(target, tool.Title, hvCheckSkip, "Installed", "Server Core", "", "Server Core has no desktop tools; manage it from another computer with the Remote Server Administration Tools."))
			case tool.GUI && in.Plan.SkipManagementTools && !in.isMember(name):
				out = append(out, hvCheckR(target, tool.Title, hvCheckSkip, "Installed", "Not installed", hvFixMgmtTools, "The plan does not install management tools (Install roles). The Fix installs them on this computer anyway."))
				out[len(out)-1].Node = name
			case state == "":
				out = append(out, hvCheckR(target, tool.Title, hvCheckSkip, "Installed", "Not offered by this Windows edition", ""))
			default:
				r := hvCheckR(target, tool.Title, hvCheckWarn, "Installed", "Not installed", hvFixMgmtTools,
					fmt.Sprintf("Windows feature %s is %s. Without it the computer cannot be managed locally with %s. The Fix installs only the missing tools; no restart is needed.", tool.Name, strings.ToLower(hvCheckEmpty(state, "Available")), tool.Title))
				r.Node = name
				out = append(out, r)
			}
		}
	}
	return out
}
