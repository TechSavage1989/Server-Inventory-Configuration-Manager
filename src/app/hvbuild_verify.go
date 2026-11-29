package main

// Reconnection after the network step (2026-11-29, field build: building a
// node's management switch moves its address, possibly onto a tagged VLAN,
// and drops the remote session). After the network step applies on a node
// whose management address moves onto a switch, the application waits for
// the node to answer over WinRM again and checks, from the node, its
// address, gateway, DNS and the cluster's address (Build-HyperVHost.ps1
// -Mode Verify, read only). hvBuildVerifyAdvice says what to check when it
// does not come back or a check fails.

import (
	"fmt"
	"sort"
	"strings"
)

type hvBuildVerifyCheck struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

type hvBuildVerifyResult struct {
	Computer  string               `json:"computer"`
	Reachable bool                 `json:"reachable"`
	Waited    int                  `json:"waited"`
	Checks    []hvBuildVerifyCheck `json:"checks"`
	Advice    string               `json:"advice,omitempty"`
	OK        bool                 `json:"ok"`
}

// hvBuildManagementMoves reports whether the network step moves the node's
// management address onto a virtual switch.
func hvBuildManagementMoves(plan hvBuildPlan) bool {
	for _, sw := range plan.Switches {
		if sw.ManagementOS {
			return true
		}
	}
	return false
}

// hvBuildManagementSwitch is the plan's switch that keeps the management
// address, or nil.
func hvBuildManagementSwitch(plan hvBuildPlan) *hvBuildSwitch {
	for index := range plan.Switches {
		if plan.Switches[index].ManagementOS {
			return &plan.Switches[index]
		}
	}
	return nil
}

// hvBuildVerifyAdvice fills in OK and Advice: what the operator checks on
// the physical switch, naming the node's team ports and the VLAN.
func hvBuildVerifyAdvice(result *hvBuildVerifyResult, plan hvBuildPlan, node hvBuildNode) {
	failed := []string{}
	for _, check := range result.Checks {
		if !check.OK {
			failed = append(failed, check.Detail)
		}
	}
	result.OK = result.Reachable && len(failed) == 0
	if result.OK {
		result.Advice = ""
		return
	}
	who := vmNonEmpty(node.Computer, node.Name)
	ports, vlan, switchName := []string{}, "", ""
	if sw := hvBuildManagementSwitch(plan); sw != nil {
		switchName, vlan = sw.Name, strings.TrimSpace(sw.ManagementVLAN)
		ports = append(ports, node.Switches[sw.Name]...)
		sort.Strings(ports)
	}
	vlanText := "untagged (the native VLAN)"
	if vlan != "" && vlan != "0" {
		vlanText = "tagged with VLAN " + vlan
	}
	portText := "each port of the team"
	if len(ports) > 0 {
		portText = "each port of " + switchName + " (" + strings.Join(ports, ", ") + ")"
	}
	head := ""
	if !result.Reachable {
		head = fmt.Sprintf("%s did not answer over WinRM within %d minutes after its management address moved onto %s. ", who, (result.Waited+59)/60, vmNonEmpty(switchName, "the switch"))
	} else {
		head = who + " answers again, but: " + strings.Join(failed, "; ") + ". "
	}
	result.Advice = head + "Check on the physical switch that " + portText + " carries the management network " + vlanText +
		", that every port of the team is set up the same way, and that the port the node used before was changed with them. Then sign in at the node's console and check its address with Get-NetIPAddress; nothing was removed, and Preview shows what is left."
}
