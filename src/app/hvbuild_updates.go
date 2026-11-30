package main

// Install updates (the Fix of check 2, rule 99): a per-node step that adds one
// update package the operator chose (.msu or .cab on this computer) with
// DISM, without restarting. The Windows Update Agent refuses to download or
// install from a remote session and a scheduled task is never used, so the
// package is the operator's own file: the application copies it to the
// node's administrative share for the run and deletes the copy afterwards.
// Untagged so the rules and the script are tested everywhere.

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

const hvBuildUpdatesStepPrefix = "updates:"

// hvBuildUpdatesFolder is where the package is copied on the node.
const hvBuildUpdatesFolder = `C:\ProgramData\Server Inventory and Migration Manager\Updates`

func hvBuildUpdatesNode(id string) string {
	if !strings.HasPrefix(id, hvBuildUpdatesStepPrefix) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(id, hvBuildUpdatesStepPrefix))
}

// hvBuildCheckUpdatePackage accepts a full path on this computer (drive or
// UNC) to an .msu or .cab file.
func hvBuildCheckUpdatePackage(path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	if strings.Contains(path, "..") || strings.ContainsAny(path, "\r\n\"*?<>|") {
		return errors.New("the update package path is not valid")
	}
	isDrive := len(path) > 3 && path[1] == ':' && (path[2] == '\\' || path[2] == '/')
	if !isDrive && !strings.HasPrefix(path, `\\`) {
		return errors.New("the update package needs a full path on this computer, such as D:\\Updates\\windows-kb.msu")
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".msu", ".cab":
	default:
		return errors.New("the update package must be an .msu or .cab file")
	}
	return nil
}

// hvBuildUpdatePackageName is the package's file name, the same on the node.
func hvBuildUpdatePackageName(path string) string {
	path = strings.ReplaceAll(strings.TrimSpace(path), "/", `\`)
	if at := strings.LastIndex(path, `\`); at >= 0 {
		return path[at+1:]
	}
	return path
}

// hvBuildUpdatesStep is the step for one node, offered by check 2's Fix.
func hvBuildUpdatesStep(full hvBuildPlan, id string) (hvBuildStepInfo, bool) {
	name := hvBuildUpdatesNode(id)
	if name == "" {
		return hvBuildStepInfo{}, false
	}
	node, found := hvBuildNodeByName(hvBuildActive(full), name)
	if !found {
		for _, host := range full.SettingsHosts {
			if strings.EqualFold(host, name) {
				node, found = hvBuildNode{Name: host}, true
			}
		}
	}
	if !found || node.Name == "" {
		return hvBuildStepInfo{}, false
	}
	pkg := strings.TrimSpace(full.Settings.UpdatePackage)
	step := hvBuildStepInfo{
		ID:     hvBuildUpdatesStepPrefix + node.Name,
		Title:  "Install updates on " + node.Name,
		Detail: "Adds the update package " + hvBuildUpdatePackageName(pkg) + " on " + node.Name + " only, with DISM and without restarting. Restart nodes that need it afterwards.",
		Where:  hvWhereEach,
	}
	if pkg == "" {
		step.Missing = "Choose the update package (.msu or .cab) in Host settings first: Windows Update cannot install from a remote session, so the node installs the file you downloaded."
	} else if err := hvBuildCheckUpdatePackage(pkg); err != nil {
		step.Missing = err.Error()
	}
	return step, true
}

// hvBuildUpdatesNodePath is the copy's path on the node.
func hvBuildUpdatesNodePath(pkg string) string {
	return hvBuildUpdatesFolder + `\` + hvBuildUpdatePackageName(pkg)
}

// hvBuildUpdatesScript adds the copied package. The preview reads only the
// Windows build and lists one change; the copy exists only during an apply.
func hvBuildUpdatesScript(pkg string) string {
	cab := strings.EqualFold(filepath.Ext(pkg), ".cab")
	return fmt.Sprintf(`
$package = %s
$name = %s
$isCab = %s
if (-not $isCab -and (Get-Build) -lt 17763) { Block ('DISM on this Windows version cannot add an .msu file. Choose the .cab inside it (open the .msu with an archive tool or expand it on this computer) and preview again.') }
elseif (Test-RestartPending) { Note 'This node is already waiting for a restart; the update may need that restart before it installs.' }
if ($blocks.Count -eq 0) {
    Plan-Change ('Install the update package ' + $name + ' with DISM, without restarting') {
        param($x)
        if (-not (Test-Path -LiteralPath $x)) { throw ('The package copy is missing at ' + $x + '.') }
        $added = Add-WindowsPackage -Online -PackagePath $x -NoRestart -ErrorAction Stop
        if ($added -and $added.RestartNeeded) { $state.restart = $true; 'Installed. Windows needs a restart to finish.' } else { 'Installed.' }
    } $package
}
`, vmPSQuote(hvBuildUpdatesNodePath(pkg)), vmPSQuote(hvBuildUpdatePackageName(pkg)), psBool(cab))
}
