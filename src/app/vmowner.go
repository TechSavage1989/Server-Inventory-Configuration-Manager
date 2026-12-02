package main

// Where a Hyper-V VM runs now (AGENTS rule 160). A failover cluster moves
// VMs between nodes (live migration, failover, a drain, Make room), so the
// host recorded when a VM was read or created is not always the one running
// it. On 2026-12-02 the console and the SQL Server role checks both acted on
// HV-HOST01 while the clustered VM ran on HV-HOST02. Every step that acts on
// a Hyper-V VM by its ID asks, when the step starts, which computer holds
// it: the recorded node first (it is usually right), then this computer,
// then every Up node of the cluster. Each computer asked answers from
// Hyper-V itself (the VM is registered only on the node that owns it) and
// otherwise from its failover cluster (the VM role's VmID and OwnerNode).
// The lookup only reads.

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

const vmOwnerPrefix = "SIMM-OWNER "

// vmOwnerAnswer is one computer's answer to vmOwnerScript.
type vmOwnerAnswer struct {
	Computer string `json:"computer"`
	Here     bool   `json:"here"`
	Node     string `json:"node"`
	State    string `json:"state"`
	Cluster  string `json:"cluster"`
	Error    string `json:"error"`
}

// vmOwnerScript reads, on the computer it runs on, whether that computer
// holds the VM with this ID, and otherwise which node of its failover
// cluster owns it. report is the print pattern for where it runs
// ("[Console]::Out.WriteLine(%s)" here, "Write-Output (%s)" in a remote
// session). It changes nothing.
func vmOwnerScript(id, report string) string {
	return `$ErrorActionPreference = 'Stop'
$id = ` + vmPSQuote(id) + `
$r = @{ computer = [string]$env:COMPUTERNAME; here = $false; node = ''; state = ''; cluster = ''; error = '' }
try {
    if (Get-Command -Module Hyper-V -Name Get-VM -ErrorAction SilentlyContinue) {
        $vm = Hyper-V\Get-VM -Id $id -ErrorAction SilentlyContinue
        if ($vm) { $r.here = $true; $r.state = [string]$vm.State }
    }
} catch { }
if (-not $r.here) {
    try {
        if (Get-Module -ListAvailable -Name FailoverClusters) {
            Import-Module FailoverClusters -ErrorAction Stop
            $c = FailoverClusters\Get-Cluster -ErrorAction Stop
            $r.cluster = [string]$c.Name
            foreach ($res in @(FailoverClusters\Get-ClusterResource -ErrorAction Stop | Where-Object { [string]$_.ResourceType -eq 'Virtual Machine' })) {
                $p = $res | FailoverClusters\Get-ClusterParameter -Name VmID -ErrorAction SilentlyContinue
                if ($p -and ([string]$p.Value) -eq $id) { $r.node = [string]$res.OwnerNode.Name; $r.state = [string]$res.State; break }
            }
        }
    } catch { $r.error = [string]$_.Exception.Message }
}
` + strings.Replace(report, "%s", `'`+vmOwnerPrefix+`' + ($r | ConvertTo-Json -Compress)`, 1) + `
`
}

func vmOwnerParse(lines []string) (vmOwnerAnswer, error) {
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, vmOwnerPrefix) {
			continue
		}
		var answer vmOwnerAnswer
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, vmOwnerPrefix)), &answer); err != nil {
			return answer, errors.New("its answer could not be read")
		}
		return answer, nil
	}
	return vmOwnerAnswer{}, errors.New("it gave no answer")
}

// vmOwnerCandidates lists the computers to ask, in order and each once:
// the recorded node, then every other name given. "" is this computer and
// is kept as "".
func vmOwnerCandidates(lists ...[]string) []string {
	out := []string{}
	selfSeen := false
	for _, list := range lists {
		for _, name := range list {
			name = strings.TrimSpace(name)
			if name == "" {
				if !selfSeen {
					selfSeen = true
					out = append(out, "")
				}
				continue
			}
			dup := false
			for _, o := range out {
				if o != "" && mbSameNode(o, name) {
					dup = true
					break
				}
			}
			if !dup {
				out = append(out, name)
			}
		}
	}
	return out
}

// vmOwnerUpNodes returns the names of the nodes that are Up (or whose state
// is not known).
func vmOwnerUpNodes(nodes []hvRemoteNode) []string {
	out := []string{}
	for _, node := range nodes {
		if node.Name != "" && (node.State == "" || strings.EqualFold(node.State, "Up")) {
			out = append(out, node.Name)
		}
	}
	return out
}

// vmOwnerResult says where the VM was found. Node is the computer's name as
// it answered ("" means the candidate "", this computer). Found is false
// when every computer that answered says it has no such VM.
type vmOwnerResult struct {
	Node     string
	Found    bool
	State    string
	Answered int
	Failures []string
}

// vmOwnerResolve asks each candidate in turn until one holds the VM or
// names the node that does. run runs vmOwnerScript on one candidate. It
// fails only when no candidate answered at all, with every reason.
func vmOwnerResolve(ctx context.Context, name string, candidates []string, run func(ctx context.Context, node string) ([]string, error)) (vmOwnerResult, error) {
	result := vmOwnerResult{}
	for _, candidate := range candidates {
		if ctx.Err() != nil {
			break
		}
		lines, runErr := run(ctx, candidate)
		answer, err := vmOwnerParse(lines)
		label := candidate
		if label == "" {
			label = "this computer"
		}
		if err != nil {
			why := err.Error()
			if runErr != nil {
				why = runErr.Error()
			}
			result.Failures = append(result.Failures, label+": "+why)
			continue
		}
		result.Answered++
		if answer.Here {
			result.Node, result.Found, result.State = candidate, true, answer.State
			if candidate != "" && answer.Computer != "" {
				result.Node = answer.Computer
			}
			return result, nil
		}
		if node := strings.TrimSpace(answer.Node); node != "" {
			result.Node, result.Found, result.State = node, true, answer.State
			if candidate == "" && answer.Computer != "" && mbSameNode(node, answer.Computer) {
				result.Node = ""
			}
			return result, nil
		}
		if answer.Error != "" {
			result.Failures = append(result.Failures, label+": its failover cluster could not be read ("+answer.Error+")")
		}
	}
	if result.Answered == 0 && len(result.Failures) > 0 {
		return result, &userMsg{
			Say:     "This computer could not reach any Hyper-V host to find where " + name + " runs",
			Do:      "Check that the Hyper-V hosts are on and that this computer can reach them, then try again",
			Details: strings.Join(result.Failures, "\n"),
		}
	}
	if ctx.Err() != nil && !result.Found {
		return result, ctx.Err()
	}
	return result, nil
}
