//go:build windows

package main

// The Windows side of a rolled-back plan VM (movebatch_rollback.go): delete
// the new Hyper-V VM and rebuild the copies' records. A local plan runs here
// (this computer is the Hyper-V host); a plan run from an admin computer
// runs the script on its node through PowerShell remoting and reads the
// copies through the node's administrative share. The cluster role is
// removed from the node first and, when the remoting session cannot, from
// this computer with its own Windows account (as Make highly available
// does).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const mbRBPrefix = "SIMM-RB "

type mbRBReply struct {
	Found   bool     `json:"found"`
	Removed bool     `json:"removed"`
	Role    string   `json:"role"`
	Files   []string `json:"files"`
	Error   string   `json:"error"`
	Step    string   `json:"step"`
}

func (t *mbHostTarget) runRBScript(ctx context.Context, plan *mbPlan, script func(report string) string) (mbRBReply, error) {
	lines, runErr, err := t.runPlanHostScript(ctx, plan, script)
	if err != nil {
		return mbRBReply{}, err
	}
	reply, perr := mbRBParse(lines)
	if perr != nil && runErr != nil {
		return reply, runErr
	}
	return reply, perr
}

// runPlanHostScript runs a script where the plan creates its VMs: here for
// a local plan, on its node through PowerShell remoting otherwise. report
// formats the script's answer line. runErr is the local process's own
// error (its output may still hold an answer); err means nothing ran.
func (t *mbHostTarget) runPlanHostScript(ctx context.Context, plan *mbPlan, script func(report string) string) (lines []string, runErr, err error) {
	return t.runPlanHostScriptOn(ctx, plan, mbHANode(plan), script)
}

// runPlanHostScriptOn runs a script on one node of a remote plan's host.
func (t *mbHostTarget) runPlanHostScriptOn(ctx context.Context, plan *mbPlan, node string, script func(report string) string) (lines []string, runErr, err error) {
	if !mbRemote(plan) {
		if node == "" || mbSameNode(node, t.a.computerName) || !localClusterHas(t.a.localCluster(), node) {
			out, runErr := vmRunPowerShell(script("[Console]::Out.WriteLine(%s)"))
			return strings.Split(out, "\n"), runErr, nil
		}
		// Another node of this computer's cluster, where placement started
		// the VM: this computer's own Windows account (one hop).
		var created struct {
			Lines []string `json:"lines"`
		}
		if err := t.a.runHVRemote(ctx, node, "", "", "Create", script("Write-Output (%s)"), &created); err != nil {
			return nil, nil, err
		}
		return created.Lines, nil, nil
	}
	hv, err := t.remoteHV(plan)
	if err != nil {
		return nil, nil, err
	}
	var created struct {
		Lines []string `json:"lines"`
	}
	if err := t.a.runHVRemote(ctx, node, hv.user, hv.password, "Create", script("Write-Output (%s)"), &created); err != nil {
		return nil, nil, err
	}
	return created.Lines, nil, nil
}

func mbRBParse(lines []string) (mbRBReply, error) {
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if strings.HasPrefix(line, mbRBPrefix) {
			var reply mbRBReply
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, mbRBPrefix)), &reply); err != nil {
				return reply, fmt.Errorf("the script's answer could not be read: %w", err)
			}
			return reply, nil
		}
	}
	return mbRBReply{}, errors.New("the script gave no answer")
}

func (t *mbHostTarget) DeleteNewVM(ctx context.Context, plan *mbPlan, vm *mbVM, id, name, host string, copies []string, log func(string)) error {
	if mbSettingsFor(plan.Settings, vm).Cluster {
		reply, err := t.runRBScript(ctx, plan, func(report string) string { return mbRBRoleScript(id, "", report) })
		if (err != nil || reply.Error != "") && mbRemote(plan) {
			why := reply.Error
			if err != nil {
				why = err.Error()
			}
			log("Removing the cluster role on " + mbHANode(plan) + " did not work (" + why + "); trying from this computer with your Windows account.")
			out, runErr := vmRunPowerShell(mbRBRoleScript(id, mbHANode(plan), "[Console]::Out.WriteLine(%s)"))
			reply, err = mbRBParse(strings.Split(out, "\n"))
			if err != nil && runErr != nil {
				err = runErr
			}
		}
		if err != nil {
			return errors.New("the cluster role could not be checked: " + err.Error())
		}
		if reply.Error != "" {
			return errors.New("the cluster role could not be removed: " + reply.Error)
		}
		if reply.Removed {
			log("Removed the failover cluster role " + reply.Role + " (the VM itself is removed next).")
		}
	}
	// The VM is removed on the node it was created on (placement may have
	// started it on another node than the plan's).
	node, err := t.planVMNodeNow(ctx, plan, vm, id, host, log)
	if err != nil {
		return err
	}
	lines, runErr, err := t.runPlanHostScriptOn(ctx, plan, node, func(report string) string { return mbRBDeleteScript(id, name, copies, report) })
	if err != nil {
		return err
	}
	reply, err := mbRBParse(lines)
	if err != nil && runErr != nil {
		err = runErr
	}
	if err != nil {
		return err
	}
	if reply.Error != "" {
		return errors.New(reply.Error)
	}
	// Hyper-V removed the VM's checkpoints with it.
	t.a.tcStoreNow().MarkVMGone(id, "Removed with the new VM.")
	if !reply.Found {
		log("The new VM " + name + " no longer exists on the host; nothing was removed.")
		return nil
	}
	if len(reply.Files) > 0 {
		log("Removed the checkpoint files the new VM ran on: " + strings.Join(reply.Files, ", ") + ".")
	}
	return nil
}

func (t *mbHostTarget) RescanCopies(ctx context.Context, plan *mbPlan, vm *mbVM, progress func(percent int), log func(string)) error {
	paths := append([]string(nil), vm.Disks...)
	if mbRemote(plan) {
		hv, err := t.remoteHV(plan)
		if err != nil {
			return err
		}
		node := mbHANode(plan)
		for i, disk := range paths {
			admin, err := hvRemoteAdminPath(node, disk)
			if err != nil {
				return err
			}
			paths[i] = admin
		}
		closeIPC, err := replConnectIPCShared(node, hv.user, hv.password)
		if err != nil {
			return errors.New("the copies on " + node + " could not be reached: " + err.Error())
		}
		defer closeIPC()
	}
	return vmRescanCopyFiles(ctx, paths, progress)
}

// mbRBRoleScript removes the failover cluster role that holds the VM with
// this ID (found by the role's VmID), never another role and never the VM.
func mbRBRoleScript(id, cluster, report string) string {
	b := &strings.Builder{}
	fmt.Fprintf(b, "$ErrorActionPreference = 'Stop'\n$rbId = %s\n$rbCluster = %s\n", vmPSQuote(strings.ToLower(id)), vmPSQuote(cluster))
	b.WriteString(`$rb = @{ found = $false; removed = $false; role = ''; files = @(); error = ''; step = 'role' }
try {
    Import-Module FailoverClusters -ErrorAction Stop
    $cArgs = @{}
    if ($rbCluster) { $cArgs["Cluster"] = $rbCluster }
    $res = @(FailoverClusters\Get-ClusterResource @cArgs | Where-Object { $_.ResourceType.Name -eq 'Virtual Machine' } | Where-Object {
        try { ([string](($_ | FailoverClusters\Get-ClusterParameter -Name VmID -ErrorAction Stop).Value)).ToLower() -eq $rbId } catch { $false } })
    if ($res.Count -gt 0) {
        $group = [string]$res[0].OwnerGroup.Name
        $rb.role = $group
        FailoverClusters\Remove-ClusterGroup @cArgs -Name $group -RemoveResources -Force -ErrorAction Stop
        $rb.removed = $true
    }
} catch {
    if ($_.Exception.Message -notmatch 'not a member of a cluster|cluster service is not running|No cluster') { $rb.error = $_.Exception.Message }
}
`)
	fmt.Fprintf(b, report+"\n", "'"+mbRBPrefix+"' + ($rb | ConvertTo-Json -Compress)")
	return b.String()
}

// mbRBDeleteScript removes the Hyper-V VM with this ID, only while it still
// has this name and is off, then the differencing (.avhdx) files it ran on
// whose chain ends in one of the copies. The copies themselves are never
// removed.
func mbRBDeleteScript(id, name string, copies []string, report string) string {
	b := &strings.Builder{}
	quoted := []string{}
	for _, c := range copies {
		quoted = append(quoted, vmPSQuote(strings.ToLower(c)))
	}
	fmt.Fprintf(b, "$ErrorActionPreference = 'Stop'\n$rbId = %s\n$rbName = %s\n$rbCopies = @(%s)\n", vmPSQuote(id), vmPSQuote(name), strings.Join(quoted, ", "))
	b.WriteString(`$rb = @{ found = $false; removed = $false; role = ''; files = @(); error = ''; step = 'vm' }
try {
    Import-Module Hyper-V -ErrorAction Stop
    $vm = Hyper-V\Get-VM -Id $rbId -ErrorAction SilentlyContinue
    if (-not $vm) {
        if (@(Hyper-V\Get-VM -Name $rbName -ErrorAction SilentlyContinue).Count -gt 0) { throw ('A VM named ' + $rbName + ' exists here, but not with the ID the rollback recorded; nothing was removed.') }
    } elseif ($vm.Name -ne $rbName) {
        throw ('The VM with that ID is now named ' + $vm.Name + ', not ' + $rbName + '; nothing was removed.')
    } elseif ([string]$vm.State -ne 'Off') {
        throw ($rbName + ' is ' + [string]$vm.State + '. Shut it down first; nothing was removed.')
    } else {
        $rb.found = $true
        $paths = @(Hyper-V\Get-VMHardDiskDrive -VM $vm | ForEach-Object { [string]$_.Path })
        $paths += @(Hyper-V\Get-VMSnapshot -VM $vm -ErrorAction SilentlyContinue | ForEach-Object { Hyper-V\Get-VMHardDiskDrive -VMSnapshot $_ } | ForEach-Object { [string]$_.Path })
        $children = @()
        foreach ($path in ($paths | Sort-Object -Unique)) {
            if ($rbCopies -contains $path.ToLower() -or $path -notmatch '\.avhdx$') { continue }
            $chain = $path; $ours = $false
            for ($i = 0; $i -lt 64 -and $chain; $i++) {
                $info = Hyper-V\Get-VHD -Path $chain -ErrorAction SilentlyContinue
                if (-not $info -or -not $info.ParentPath) { break }
                $chain = [string]$info.ParentPath
                if ($rbCopies -contains $chain.ToLower()) { $ours = $true; break }
            }
            if ($ours) { $children += $path }
        }
        Hyper-V\Remove-VM -VM $vm -Force -ErrorAction Stop
        $rb.removed = $true
        foreach ($child in $children) {
            if (Test-Path -LiteralPath $child) { Remove-Item -LiteralPath $child -Force -ErrorAction Stop; $rb.files += $child }
        }
    }
} catch { $rb.error = $_.Exception.Message }
`)
	fmt.Fprintf(b, report+"\n", "'"+mbRBPrefix+"' + ($rb | ConvertTo-Json -Compress)")
	return b.String()
}

// FindLeftover reads the VM named like the plan VM where the plan creates
// its VMs (movebatch_leftover.go). It only reads.
func (t *mbHostTarget) FindLeftover(ctx context.Context, plan *mbPlan, vm *mbVM) (mbLeftoverInfo, error) {
	lines, runErr, err := t.runPlanHostScriptOn(ctx, plan, mbVMNode(plan, vm), func(report string) string { return mbLeftoverFindScript(vm.Name, vm.Disks, report) })
	if err != nil {
		return mbLeftoverInfo{}, err
	}
	info, perr := mbLeftoverParse(lines)
	if perr != nil && runErr != nil && len(lines) <= 1 {
		return info, runErr
	}
	if info.Host == "" && mbRemote(plan) {
		info.Host = mbVMNode(plan, vm)
	}
	return info, perr
}
