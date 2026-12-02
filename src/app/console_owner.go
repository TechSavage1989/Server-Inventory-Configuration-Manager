package main

import "strings"

// A clustered Hyper-V VM moves between nodes (live migration, failover, a
// drain), so the host recorded when it was read or created is not always the
// one running it (2026-12-02: MCHCDentalSQL-Replacement's console asked
// HV-HOST01 while the VM ran on HV-HOST02). When the host answers that it has
// no VM with that ID, the console asks the cluster which node owns it and
// then tries the other nodes, before it gives up.

// consoleVMNotOnHost reports whether a console error means the host was
// reached but holds no VM with that ID (Connect-HyperVConsole.ps1).
func consoleVMNotOnHost(err error) bool {
	return err != nil && strings.Contains(err.Error(), "has no VM with this ID")
}

// consoleOwnerCandidates lists the hosts still to try, in order: the node
// the cluster says owns the VM, then the cluster's other nodes that are Up,
// each once, leaving out every host already tried. An empty name is this
// computer.
func consoleOwnerCandidates(tried []string, owner string, nodes []hvRemoteNode) []string {
	out := []string{}
	seen := func(name string) bool {
		for _, t := range tried {
			if consoleSameHost(t, name) {
				return true
			}
		}
		for _, o := range out {
			if consoleSameHost(o, name) {
				return true
			}
		}
		return false
	}
	if owner = strings.TrimSpace(owner); owner != "" && !seen(owner) {
		out = append(out, owner)
	}
	for _, node := range nodes {
		name := strings.TrimSpace(node.Name)
		if name == "" || (node.State != "" && !strings.EqualFold(node.State, "Up")) || seen(name) {
			continue
		}
		out = append(out, name)
	}
	return out
}

// consoleSameHost compares hosts by short name; "" is this computer.
func consoleSameHost(a, b string) bool {
	if strings.TrimSpace(a) == "" || strings.TrimSpace(b) == "" {
		return strings.TrimSpace(a) == strings.TrimSpace(b)
	}
	return mbSameNode(a, b)
}

// consoleOwnerFromLocate reads guestFixLocateScript's answer: the owning
// node's name, "" when this computer has it or nothing was found.
func consoleOwnerFromLocate(lines []string) (node string, here bool) {
	for _, line := range lines {
		line = strings.TrimSpace(line)
		switch {
		case line == "HERE":
			return "", true
		case strings.HasPrefix(line, "NODE "):
			return strings.TrimSpace(strings.TrimPrefix(line, "NODE ")), false
		}
	}
	return "", false
}
