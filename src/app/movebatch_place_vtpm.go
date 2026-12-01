package main

import (
	"fmt"
	"sort"
	"strings"
)

// A new VM with a virtual TPM is protected by the Shielded VM local
// certificates (Local Machine, Shielded VM Local Certificates) of the node
// that creates it, and can then start only on nodes that hold those
// certificates with their private keys. Placement therefore starts such a
// VM only on a node whose certificates every other node of the cluster
// also holds, so it can fail over and live migrate. Nodes are read only.

// mbVTPMProblems says, for a VM with a virtual TPM, why each node is not a
// safe place to create it ("" or missing: no problem). Nodes whose
// certificates could not be read, and clusters with fewer than two nodes
// that answer, are not judged.
func mbVTPMProblems(in mbPlaceInput) map[string]string {
	out := map[string]string{}
	if !in.VTPM {
		return out
	}
	up := []mbNodeRoom{}
	for _, n := range in.Nodes {
		if n.Error == "" && (n.State == "" || strings.EqualFold(n.State, "Up")) {
			up = append(up, n)
		}
	}
	if len(up) < 2 {
		return out
	}
	held := func(n mbNodeRoom) map[string]bool {
		m := map[string]bool{}
		for _, t := range n.Guardians {
			m[vmNormalizeThumbprintPlain(t)] = true
		}
		return m
	}
	for _, n := range up {
		if !n.GuardiansRead {
			continue
		}
		if len(n.Guardians) == 0 {
			out[strings.ToLower(n.Name)] = "has no Shielded VM local certificates yet, so the VM's virtual TPM would be protected by new ones no other node holds and it could start only there"
			continue
		}
		lacking := []string{}
		for _, other := range up {
			if mbSameNode(other.Name, n.Name) || !other.GuardiansRead {
				continue
			}
			has := held(other)
			for _, t := range n.Guardians {
				if !has[vmNormalizeThumbprintPlain(t)] {
					lacking = append(lacking, other.Name)
					break
				}
			}
		}
		if len(lacking) > 0 {
			sort.Strings(lacking)
			out[strings.ToLower(n.Name)] = fmt.Sprintf("holds Shielded VM local certificates that %s does not, so the VM's virtual TPM could not start there after a failover or live migration", strings.Join(lacking, " and "))
		}
	}
	return out
}

// mbVTPMProblemFor is the problem of one node, by name.
func mbVTPMProblemFor(problems map[string]string, name string) string {
	for key, why := range problems {
		if mbSameNode(key, name) {
			return why
		}
	}
	return ""
}

// mbVTPMFix is what to do when nodes are skipped for their certificates.
const mbVTPMFix = "Copy them between the nodes with Copy Shielded VM local certificates in Build Hyper-V hosts (Verify), then cut over again."

// vmNormalizeThumbprintPlain is a thumbprint with only its hex digits, in
// upper case.
func vmNormalizeThumbprintPlain(t string) string {
	b := strings.Builder{}
	for _, r := range strings.ToUpper(t) {
		if r >= '0' && r <= '9' || r >= 'A' && r <= 'F' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
