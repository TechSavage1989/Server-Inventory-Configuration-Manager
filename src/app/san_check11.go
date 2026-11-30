package main

// Check 11: the SAN view. Each new node's initiator must be on the array, in
// a host with a nickname, in the same host group as the existing nodes, and
// see the same volumes with the same LUN, access and ports. Where it does
// not, the result names the steps sanPlanJoin would make and points to the
// san-apply fix, which previews them and runs them only after approval.

import (
	"fmt"
	"sort"
	"strings"
)

// sanCheckSource is the SAN check source's value.
type sanCheckSource struct {
	Snapshots []sanSnapshot     `json:"snapshots"`
	Errors    map[string]string `json:"errors,omitempty"`
}

// sanNodeInitiators lists a node's initiator: the one read, else the plan's
// chosen name, else the name Windows will give it.
func sanNodeInitiators(node hvBuildNode, facts *hvCheckNode) []string {
	if facts != nil && facts.ISCSI.Initiator != "" {
		return []string{facts.ISCSI.Initiator}
	}
	if node.Initiator != "" {
		return []string{node.Initiator}
	}
	return nil
}

func sanMembersInitiators(in *hvCheckInput) []string {
	out := []string{}
	for _, m := range in.Members {
		if f := swFactsFor(in, m); f != nil && f.ISCSI.Initiator != "" {
			out = append(out, f.ISCSI.Initiator)
		}
	}
	if in.Plan.Existing != nil && in.Plan.Existing.Initiator != "" {
		out = append(out, in.Plan.Existing.Initiator)
	}
	return out
}

func sanMappingText(mp sanMapping) string {
	return fmt.Sprintf("%s as LUN %d, %s, ports %s", mp.Volume, mp.LUN, mp.Access, mp.Ports)
}

// sanCheckMappings is check 11.
func sanCheckMappings(in *hvCheckInput) []hvCheckResult {
	source, ok := in.Sources["san"].(sanCheckSource)
	if !ok {
		return []hvCheckResult{{Target: "arrays", Status: hvCheckSkip, Expected: "The array is read", Actual: "No array was read"}}
	}
	plan := hvBuildActive(in.Plan)
	if plan.Storage.Kind != "iscsi" {
		return []hvCheckResult{{Target: "arrays", Status: hvCheckSkip, Expected: "iSCSI storage", Actual: "The plan's storage is " + plan.Storage.Kind + "; the SAN check compares iSCSI initiators"}}
	}
	results := []hvCheckResult{}
	for name, reason := range source.Errors {
		results = append(results, hvCheckResult{Target: name, Status: hvCheckWarn, Expected: "The array answers", Actual: "Not read: " + reason})
	}
	reference := sanMembersInitiators(in)
	for _, snap := range source.Snapshots {
		ref, haveRef := sanReferenceHost(snap, reference)
		for index, node := range plan.Nodes {
			facts := swFactsFor(in, node.Name, node.Computer)
			results = append(results, sanJudgeNode(snap, hvBuildNodeLabel(node, index), node, sanNodeInitiators(node, facts), reference, ref, haveRef))
		}
	}
	return results
}

func sanJudgeNode(snap sanSnapshot, label string, node hvBuildNode, initiators, reference []string, ref sanHost, haveRef bool) hvCheckResult {
	result := hvCheckResult{Target: label + " on " + snap.Array, Evidence: []string{}}
	if !haveRef {
		result.Status = hvCheckWarn
		result.Expected = "the existing nodes' host on the array, to compare with"
		if len(reference) == 0 {
			result.Actual = "no existing node's initiator name is known"
		} else {
			result.Actual = "none of " + strings.Join(reference, ", ") + " is in a host on the array"
		}
		return result
	}
	want := sanEffective(snap, ref)
	group := ref.Group
	if group == "" {
		group = "(no group)"
	}
	names := []string{}
	for _, mp := range want {
		names = append(names, sanMappingText(mp))
	}
	sort.Strings(names)
	result.Expected = fmt.Sprintf("initiator in a host with a nickname, in host group %s, seeing %s", group, strings.Join(names, "; "))
	result.Evidence = append(result.Evidence, fmt.Sprintf("Existing node's host %s in group %s sees %d volume(s): %s", ref.Name, group, len(want), strings.Join(names, "; ")))
	if len(initiators) == 0 {
		result.Status = hvCheckWarn
		result.Actual = "the node's initiator name is not known yet (read the node, or start its iSCSI service)"
		return result
	}
	fails, warns := []string{}, []string{}
	for _, id := range initiators {
		var init *sanInitiator
		for i := range snap.Initiators {
			if strings.EqualFold(snap.Initiators[i].ID, id) {
				init = &snap.Initiators[i]
			}
		}
		switch {
		case init == nil:
			result.Evidence = append(result.Evidence, id+" is not on the array yet")
		case !init.Discovered:
			result.Evidence = append(result.Evidence, id+" is on the array but has not logged in yet")
			warns = append(warns, id+" has not logged in to the array")
		default:
			result.Evidence = append(result.Evidence, fmt.Sprintf("%s is logged in, nickname %q", id, init.Nickname))
		}
		if init != nil && init.Nickname == "" {
			warns = append(warns, id+" has no nickname")
		}
	}
	host, inHost := sanHostOf(snap, initiators)
	if !inHost {
		fails = append(fails, "the initiator is in no host")
	} else {
		result.Evidence = append(result.Evidence, fmt.Sprintf("Host %s, group %q", host.Name, host.Group))
		if !strings.EqualFold(host.Group, ref.Group) {
			fails = append(fails, fmt.Sprintf("host %s is in group %q, not %s", host.Name, host.Group, group))
		}
		have := sanEffective(snap, host)
		for v, mp := range want {
			h, ok := have[v]
			switch {
			case !ok:
				fails = append(fails, "does not see "+mp.Volume)
			case h.LUN != mp.LUN || h.Access != mp.Access || !strings.EqualFold(h.Ports, mp.Ports):
				fails = append(fails, fmt.Sprintf("sees %s, but the existing node sees %s", sanMappingText(h), sanMappingText(mp)))
			}
		}
		for v, h := range have {
			if _, ok := want[v]; !ok {
				warns = append(warns, "also sees "+h.Volume+", which the existing node does not")
			}
		}
	}
	steps, err := sanPlanJoin(snap, sanJoinRequest{Reference: reference, Node: node.Name, Initiators: initiators})
	if err != nil {
		result.Evidence = append(result.Evidence, "Steps could not be worked out: "+err.Error())
	} else if len(steps) > 0 {
		result.FixID = "san-apply"
		result.Evidence = append(result.Evidence, "In this order, the array needs:")
		for i, s := range steps {
			result.Evidence = append(result.Evidence, fmt.Sprintf("%d. %s (%s)", i+1, s.Text, s.Command))
		}
	}
	switch {
	case len(fails) > 0:
		result.Status = hvCheckFail
		result.Actual = strings.Join(fails, "; ")
	case len(warns) > 0:
		result.Status = hvCheckWarn
		result.Actual = "same access as the existing node; " + strings.Join(warns, "; ")
	default:
		result.Status = hvCheckPass
		result.Actual = fmt.Sprintf("host %s in %s sees the same %d volume(s)", host.Name, group, len(want))
	}
	return result
}

func init() {
	hvRegisterCheck(hvCheckDef{
		ID:     "san-mappings",
		Number: 11,
		Title:  "SAN host, group and mappings",
		Gates:  []hvCheckGate{{Step: "storage", Phase: hvCheckPre}, {Step: "storage", Phase: hvCheckPost}, {Step: hvCheckStepWatch, Phase: hvCheckPost}},
		Needs:  []string{"san"},
		Run:    sanCheckMappings,
	})
	hvRegisterCheckFix(hvCheckFix{ID: "san-apply", Title: "Give the node the same access on the array", Kind: "endpoint", Endpoint: "/api/san/apply"})
}
