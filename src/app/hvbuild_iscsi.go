package main

import (
	"fmt"
	"strings"
)

// iSCSI initiator name on a fresh node (2026-11-29, field build): a newly
// installed Windows Server has the Microsoft iSCSI Initiator service
// (MSiSCSI) stopped and set to Manual, and while it is stopped
// Get-InitiatorPort lists no iSCSI port, so Read nodes found no initiator
// name and the Storage card showed nothing. Read nodes stays read only: it
// reports the service and the name Windows will use once the service runs,
// and the per-node step hvBuildISCSIStepPrefix+<node> starts the service
// after the usual preview and approval.

// hvBuildISCSIStepPrefix names the per-node step that starts the iSCSI
// service on one node ("iscsiservice:HV02"). It is not in hvBuildSteps'
// list: the Storage card offers it for a node whose service is stopped.
const hvBuildISCSIStepPrefix = "iscsiservice:"

// hvBuildMicrosoftIQNPrefix starts every default Microsoft initiator name.
const hvBuildMicrosoftIQNPrefix = "iqn.1991-05.com.microsoft:"

// hvBuildISCSIService is the MSiSCSI service as Read nodes found it.
type hvBuildISCSIService struct {
	Present bool `json:"present"`
	// Status is Running, Stopped, Start Pending and so on.
	Status string `json:"status"`
	// StartType is Automatic, Manual or Disabled.
	StartType string `json:"startType"`
}

// hvBuildISCSIRead is what Read nodes found about the iSCSI initiator.
type hvBuildISCSIRead struct {
	Initiator    string
	Service      *hvBuildISCSIService
	PortFound    bool
	PortError    string
	DNSHostName  string
	Computer     string
	Domain       string
	PartOfDomain bool
}

// hvBuildISCSI states, for the page.
const (
	hvBuildISCSINamed   = "named"   // the real name was read
	hvBuildISCSIStopped = "stopped" // the service is not running yet
	hvBuildISCSIMissing = "missing" // the service is not on this node
	hvBuildISCSINoPort  = "noport"  // running, but no iSCSI port
	hvBuildISCSIError   = "error"   // Get-InitiatorPort failed
)

// hvBuildServiceRunning says the service runs.
func hvBuildServiceRunning(service *hvBuildISCSIService) bool {
	return service != nil && service.Present && strings.EqualFold(strings.TrimSpace(service.Status), "Running")
}

// hvBuildExpectedIQN is the initiator name Windows gives a node once the
// iSCSI service first starts: iqn.1991-05.com.microsoft: followed by the
// computer's DNS name in lower case, the full name when the node is in a
// domain and the host name alone otherwise.
func hvBuildExpectedIQN(dnsHostName, computer, domain string, partOfDomain bool) string {
	host := strings.TrimSpace(dnsHostName)
	if host == "" {
		host = strings.TrimSpace(computer)
	}
	if dot := strings.Index(host, "."); dot > 0 {
		host = host[:dot]
	}
	if host == "" {
		return ""
	}
	name := host
	domain = strings.Trim(strings.TrimSpace(domain), ".")
	if partOfDomain && domain != "" {
		name += "." + domain
	}
	return hvBuildMicrosoftIQNPrefix + strings.ToLower(name)
}

// hvBuildISCSIState works out what the Storage card says: the state, the
// expected name (only while the service has not made the real one) and a
// warning for the read's warnings, or "".
func hvBuildISCSIState(read hvBuildISCSIRead) (state, expected, warning string) {
	if strings.TrimSpace(read.Initiator) != "" {
		return hvBuildISCSINamed, "", ""
	}
	service := read.Service
	switch {
	case service != nil && !service.Present:
		return hvBuildISCSIMissing, "", "The Microsoft iSCSI Initiator service (MSiSCSI) is not on this node, so it has no iSCSI initiator name."
	case service != nil && !hvBuildServiceRunning(service):
		expected = hvBuildExpectedIQN(read.DNSHostName, read.Computer, read.Domain, read.PartOfDomain)
		return hvBuildISCSIStopped, expected, ""
	case strings.TrimSpace(read.PortError) != "":
		return hvBuildISCSIError, "", "The iSCSI initiator name could not be read: " + strings.TrimSpace(read.PortError)
	case service == nil:
		// An older read with no service facts: nothing to explain.
		return "", "", ""
	default:
		return hvBuildISCSINoPort, "", "The Microsoft iSCSI Initiator service is running, but Windows reports no iSCSI initiator port on this node, so it has no initiator name yet. Read nodes again; if it stays empty, open iSCSI Initiator (iscsicpl.exe) on the node to check it."
	}
}

// hvBuildISCSIStepNode returns the node a per-node iSCSI service step
// names, or "".
func hvBuildISCSIStepNode(id string) string {
	if !strings.HasPrefix(id, hvBuildISCSIStepPrefix) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(id, hvBuildISCSIStepPrefix))
}

// hvBuildISCSIStep is the per-node step that starts the iSCSI service on
// one node, when the plan uses iSCSI and the node is ready.
func hvBuildISCSIStep(full hvBuildPlan, id string) (hvBuildStepInfo, bool) {
	name := hvBuildISCSIStepNode(id)
	if name == "" {
		return hvBuildStepInfo{}, false
	}
	node, found := hvBuildNodeByName(hvBuildActive(full), name)
	if !found || node.Name == "" {
		return hvBuildStepInfo{}, false
	}
	step := hvBuildStepInfo{
		ID:     hvBuildISCSIStepPrefix + node.Name,
		Title:  "Start the iSCSI service on " + node.Name,
		Detail: "Starts the Microsoft iSCSI Initiator service on " + node.Name + " only and sets it to start automatically, so Windows creates the node's iSCSI initiator name.",
		Where:  hvWhereEach,
	}
	if full.Storage.Kind != "iscsi" {
		step.Missing = "The plan does not use iSCSI storage."
	}
	return step, true
}

// hvBuildISCSIServiceScript starts the service on the one node; it lists
// at most one change.
func hvBuildISCSIServiceScript() string {
	return fmt.Sprintf(`
$service = Get-WmiObject -Class Win32_Service -Filter "Name='MSiSCSI'"
if (-not $service) { Block 'The Microsoft iSCSI Initiator service (MSiSCSI) is not on this node.' }
elseif ($service.State -eq 'Running' -and $service.StartMode -eq 'Auto') { Note 'The Microsoft iSCSI Initiator service is already running and starts automatically. Nothing to change.' }
else {
    if ($service.StartMode -eq 'Disabled') { Note 'The service is disabled now; this sets it to start automatically.' }
    Plan-Change %s { Set-Service -Name MSiSCSI -StartupType Automatic; Start-Service -Name MSiSCSI }
}
After-Apply {
    $name = [string](@(Get-InitiatorPort -ErrorAction SilentlyContinue | Where-Object { [string]$_.ConnectionType -eq 'iSCSI' } | ForEach-Object { [string]$_.NodeAddress }) | Select-Object -First 1)
    if (-not $name) { Report 'The service started, but Windows lists no iSCSI initiator port yet. Read nodes again in a moment.' }
}
`, vmPSQuote(hvBuildISCSIStartText))
}

// hvBuildISCSIStartText is the one change the per-node step makes.
const hvBuildISCSIStartText = "Start the Microsoft iSCSI Initiator service and set it to start automatically"
