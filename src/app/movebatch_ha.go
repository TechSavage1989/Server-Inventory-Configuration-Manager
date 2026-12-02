package main

// Making a migration plan's new VMs highly available (2026-12-01, owner:
// DESK2107VM1 was cut over by a highly available plan, ran on HV-HOST02 and
// never became a role in Failover Cluster Manager). The creation script tries
// Add-ClusterVirtualMachineRole, but its answer was only a plan note that the
// row hid, so a failure was invisible. Now every cutover of a highly
// available plan checks the cluster after the VM is created, adds the role
// when it is missing (whatever the fix-up does), reads the cluster again to
// confirm it, and keeps the result on the VM (mbVM.HA) with the reason and
// Windows' own words when it fails. Make highly available on the plan row
// runs the same step for VMs cut over earlier. Nothing is removed or changed
// on the cluster or the VM except that one role being added.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// mbHA is the cluster role of a cut-over VM, as last checked.
type mbHA struct {
	// State is mbHARunning, mbHAAdded (the cluster holds a role for the
	// VM), mbHAMissing (checked: no role, nothing was tried) or mbHAFailed.
	State   string    `json:"state"`
	At      time.Time `json:"at,omitempty"`
	Cluster string    `json:"cluster,omitempty"`
	Group   string    `json:"group,omitempty"`
	Owner   string    `json:"owner,omitempty"`
	Status  string    `json:"status,omitempty"`
	// AddedNow is true when this application added the role in that run.
	AddedNow bool `json:"addedNow,omitempty"`
	// Message is the plain explanation, Detail Windows' own words (and
	// every place it was tried).
	Message string `json:"message,omitempty"`
	Detail  string `json:"detail,omitempty"`
}

const (
	mbHARunning = "running"
	mbHAAdded   = "added"
	mbHAMissing = "missing"
	mbHAFailed  = "failed"
)

// mbHAStaleAfter is when a run left running (the application stopped) is
// checked again.
const mbHAStaleAfter = 20 * time.Minute

// mbHATarget is a target that can read and add a VM's cluster role.
type mbHATarget interface {
	ClusterRole(ctx context.Context, plan *mbPlan, vm *mbVM, add bool, log func(string)) (mbHA, error)
}

// mbHAReply is what the cluster script reports (one SIMM-HA line).
type mbHAReply struct {
	Present bool   `json:"present"`
	Added   bool   `json:"added"`
	Group   string `json:"group"`
	Owner   string `json:"owner"`
	State   string `json:"state"`
	Cluster string `json:"cluster"`
	Node    string `json:"node"`
	Error   string `json:"error"`
	Step    string `json:"step"`
	Where   string `json:"where"`
}

const mbHAPrefix = "SIMM-HA "

// mbHAScript reads (and with add, adds) the failover cluster role of the
// Hyper-V VM with this ID. cluster "" uses the cluster of the computer it
// runs on (a node); otherwise it names a node or the cluster, for a run on
// the admin computer with its own Windows account. report writes one line,
// as the creation script's report does ("[Console]::Out.WriteLine(%s)" or
// "Write-Output (%s)"). It only reads, except Add-ClusterVirtualMachineRole
// for that one VM when no role holds it.
func mbHAScript(name, id string, add bool, cluster, report string) string {
	var s strings.Builder
	line := func(format string, args ...interface{}) { fmt.Fprintf(&s, format+"\n", args...) }
	flag := "$false"
	if add {
		flag = "$true"
	}
	line("$ErrorActionPreference = 'Stop'")
	line("$haName = %s", vmPSQuote(name))
	line("$haId = %s", vmPSQuote(strings.ToLower(id)))
	line("$haAdd = %s", flag)
	line("$haCluster = %s", vmPSQuote(cluster))
	line("$r = @{ present = $false; added = $false; group = ''; owner = ''; state = ''; cluster = ''; node = ''; error = ''; step = ''; where = [string]$env:COMPUTERNAME }")
	line("$haArgs = @{}")
	line("function Find-HaRole {")
	line("  foreach ($res in @(FailoverClusters\\Get-ClusterResource @haArgs -ErrorAction Stop)) {")
	line("    if ([string]$res.ResourceType -notlike 'Virtual Machine') { continue }")
	line("    $resVm = ''")
	line("    try { $resVm = [string]((FailoverClusters\\Get-ClusterParameter -InputObject $res -Name VmID -ErrorAction Stop).Value) } catch { }")
	line("    if ($resVm -and $resVm -eq $haId) { return $res }")
	line("  }")
	line("  return $null")
	line("}")
	line("try {")
	line("  $r.step = 'module'")
	line("  Import-Module FailoverClusters -ErrorAction Stop")
	line("  $r.step = 'cluster'")
	// Get-Cluster takes the node or cluster as -Name; it has no -Cluster
	// (Windows Server 2025 bound -Cluster to its ClusterSet parameter and
	// refused MCHCAI's role, 2026-12-01). The other cmdlets then name the
	// cluster itself.
	line("  if ($haCluster) { $haClu = FailoverClusters\\Get-Cluster -Name $haCluster -ErrorAction Stop } else { $haClu = FailoverClusters\\Get-Cluster -ErrorAction Stop }")
	line("  $r.cluster = [string]$haClu.Name")
	line("  if ($haCluster) { $haArgs['Cluster'] = $r.cluster }")
	line("  $r.step = 'read'")
	line("  $role = Find-HaRole")
	line("  if (-not $role -and $haAdd) {")
	line("    $r.step = 'vm'")
	line("    $found = @(); $sameName = 0; $missed = @()")
	line("    foreach ($node in @(FailoverClusters\\Get-ClusterNode @haArgs -ErrorAction Stop)) {")
	line("      if ([string]$node.State -ne 'Up') { continue }")
	line("      $nodeName = [string]$node.Name")
	line("      try {")
	line("        if ($nodeName -eq $env:COMPUTERNAME) { $list = @(Hyper-V\\Get-VM -ErrorAction Stop) } else { $list = @(Hyper-V\\Get-VM -ComputerName $nodeName -ErrorAction Stop) }")
	line("        foreach ($v in $list) {")
	line("          if ([string]$v.Name -eq $haName) { $sameName++ }")
	line("          if ([string]$v.Id -eq $haId) { $found += New-Object PSObject -Property @{ Node = $nodeName; Name = [string]$v.Name } }")
	line("        }")
	line("      } catch { $missed += ($nodeName + ': ' + $_.Exception.Message) }")
	line("    }")
	line("    if ($found.Count -eq 0) {")
	line("      $why = 'No VM with the ID ' + $haId + ' was found on the nodes of ' + $r.cluster + ' that could be read.'")
	line("      if ($missed.Count -gt 0) { $why += ' Nodes not read: ' + ($missed -join ' ') }")
	line("      throw $why")
	line("    }")
	line("    if ([string]$found[0].Name -ne $haName) { throw ('The VM with this ID is now called ' + [string]$found[0].Name + ', not ' + $haName + '.') }")
	line("    if ($sameName -gt 1) { throw ('More than one VM on the cluster''s nodes is called ' + $haName + '; rename the other one, or add the role in Failover Cluster Manager.') }")
	line("    $r.node = [string]$found[0].Node")
	line("    $r.step = 'add'")
	line("    FailoverClusters\\Add-ClusterVirtualMachineRole @haArgs -VirtualMachine $haName -ErrorAction Stop | Out-Null")
	line("    $r.added = $true")
	line("    $r.step = 'verify'")
	line("    $role = Find-HaRole")
	line("    if (-not $role) { throw 'Windows reported the role as added, but reading the cluster again found no role for this VM.' }")
	line("  }")
	line("  if ($role) {")
	line("    $group = $role.OwnerGroup")
	line("    $r.present = $true; $r.group = [string]$group.Name; $r.owner = [string]$group.OwnerNode; $r.state = [string]$group.State")
	line("  }")
	line("} catch { $r.error = [string]$_.Exception.Message }")
	line(report, "'"+mbHAPrefix+"' + (ConvertTo-Json -InputObject (New-Object PSObject -Property $r) -Compress)")
	return s.String()
}

// mbHAParse reads the script's SIMM-HA line from its output.
func mbHAParse(lines []string) (mbHAReply, error) {
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, mbHAPrefix) {
			continue
		}
		var reply mbHAReply
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, mbHAPrefix)), &reply); err != nil {
			return reply, errors.New("the cluster check's answer could not be read: " + err.Error())
		}
		return reply, nil
	}
	return mbHAReply{}, errors.New("the cluster check wrote no answer: " + strings.TrimSpace(strings.Join(lines, " ")))
}

// mbHAFromReply turns one answer into the VM's state; where names the
// computer it ran on for the explanation.
func mbHAFromReply(reply mbHAReply, add bool, where string, at time.Time) mbHA {
	ha := mbHA{At: at.UTC(), Cluster: reply.Cluster, Group: reply.Group, Owner: reply.Owner, Status: reply.State, AddedNow: reply.Added}
	switch {
	case reply.Present:
		ha.State = mbHAAdded
	case reply.Error != "":
		ha.State = mbHAFailed
		ha.Message = mbHAExplain(reply.Step, reply.Error, where)
		ha.Detail = where + ": " + reply.Error
	case add:
		ha.State = mbHAFailed
		ha.Message = "The cluster did not report a role for the VM."
	default:
		ha.State = mbHAMissing
		ha.Message = "The VM is not a role in the failover cluster" + mbHAOn(reply.Cluster) + ", so it does not fail over to another node."
	}
	return ha
}

func mbHAOn(cluster string) string {
	if cluster == "" {
		return ""
	}
	return " " + cluster
}

// mbHAExplain says in plain words why adding the role failed. The raw text
// always stays beside it as the Detail.
func mbHAExplain(step, raw, where string) string {
	lower := strings.ToLower(raw)
	switch {
	case step == "module" || strings.Contains(lower, "failoverclusters") && (strings.Contains(lower, "not loaded") || strings.Contains(lower, "was not loaded") || strings.Contains(lower, "no valid module")) || strings.Contains(lower, "is not recognized"):
		return "The Failover Clustering PowerShell module is not installed on " + where + ". Install the Failover Cluster Module for Windows PowerShell (RSAT-Clustering-PowerShell) there; Install roles in Build Hyper-V hosts adds it to cluster nodes."
	case step == "cluster" && (strings.Contains(lower, "not part of a cluster") || strings.Contains(lower, "cluster service") || strings.Contains(lower, "cannot be found") || strings.Contains(lower, "rpc server")):
		return where + " could not reach the failover cluster. Check that the Cluster service runs on the node and that this node is a member of the cluster."
	case strings.Contains(lower, "access is denied") || strings.Contains(lower, "administrative privileges") || strings.Contains(lower, "access denied"):
		return "The account was refused by the cluster. It needs full control of the cluster (an administrator on every node). A step run inside a PowerShell remoting session cannot pass the sign-in on to the other nodes, so it was also tried from this computer with your own Windows account where that was possible."
	case strings.Contains(lower, "shared volume") || strings.Contains(lower, "clustered storage") || strings.Contains(lower, "cluster storage") || strings.Contains(lower, "not accessible") || strings.Contains(lower, "local storage"):
		return "The VM's files are not on storage every node can reach. Move its storage to a Cluster Shared Volume (Move > Virtual Machine Storage in Hyper-V Manager), then make it highly available."
	case strings.Contains(lower, "no vm with the id"):
		return "The VM was not found on any node that could be read. If it was moved or removed, check Hyper-V Manager on each node."
	case strings.Contains(lower, "now called") || strings.Contains(lower, "more than one vm"):
		return raw
	case strings.Contains(lower, "already"):
		return "Windows says the VM is already clustered or a role with its name exists. Check Failover Cluster Manager > Roles, then use Check again."
	}
	return "Failover Clustering refused to add the VM as a role."
}

// mbHAMerge joins the node's attempt and the admin computer's: the second
// answer wins, and the Detail keeps both.
func mbHAMerge(first, second mbHA) mbHA {
	if first.Detail != "" && second.State == mbHAFailed {
		second.Detail = first.Detail + "\n" + second.Detail
	}
	return second
}

// mbHAWanted is true for a cut-over VM of a highly available plan.
func mbHAWanted(plan *mbPlan, vm *mbVM) bool {
	return mbSettingsFor(plan.Settings, vm).Cluster && vm.State == mbDone && vm.HyperVID != ""
}

// mbHANote is true for the creation script's old note about the cluster
// step, which mbVM.HA replaces.
func mbHANote(note string) bool {
	return strings.HasPrefix(note, vmClusterRoleAdded) || strings.HasPrefix(note, vmClusterRoleFailed)
}

// mbHACreationText puts the creation script's cluster report into words for
// the VM's log.
func mbHACreationText(result string) string {
	switch {
	case result == "":
		return ""
	case strings.HasPrefix(result, vmClusterRoleAdded):
		return "The creation script added the VM to the failover cluster."
	default:
		return "The creation script could not add the VM to the failover cluster: " + strings.TrimSpace(strings.TrimPrefix(result, vmClusterRoleFailed)) + " It is checked and tried again now."
	}
}

// mbHADue lists the cut-over VMs of highly available plans whose cluster
// role was never checked (cut over by an older version) or whose check was
// left running.
type mbHADue struct{ Plan, VMID, Name string }

// mbHARecheckOffline is how long a role read as not online waits before it
// is read again.
const mbHARecheckOffline = 2 * time.Minute

// mbHANotOnline says whether a role was found but its state was not Online.
func mbHANotOnline(ha *mbHA) bool {
	return ha != nil && ha.State == mbHAAdded && ha.Status != "" && !strings.EqualFold(ha.Status, "Online")
}

func (r *mbRunner) HADue() []mbHADue {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	out := []mbHADue{}
	for _, plan := range r.plans {
		for _, vm := range plan.VMs {
			if !mbHAWanted(plan, vm) || vm.RolledBack != nil {
				continue
			}
			// A role read while it was not online (the VM still off, or
			// started outside the cluster) is read again, so the row never
			// keeps showing an old Offline.
			if vm.HA == nil || vm.HA.State == mbHARunning && now.Sub(vm.HA.At) > mbHAStaleAfter || mbHANotOnline(vm.HA) && now.Sub(vm.HA.At) > mbHARecheckOffline {
				out = append(out, mbHADue{Plan: plan.ID, VMID: vm.ID, Name: vm.Name})
			}
		}
	}
	return out
}

// BeginHA starts a check (add false) or Make highly available (add true) of
// one cut-over VM in the background.
func (r *mbRunner) BeginHA(id, vmID string, add bool) error {
	if _, ok := r.target.(mbHATarget); !ok {
		return errors.New("this computer cannot reach failover clusters")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return err
	}
	vm := mbFindVM(plan, vmID)
	if vm == nil {
		return errors.New("the VM is no longer in the plan")
	}
	if vm.State != mbDone || vm.HyperVID == "" {
		return fmt.Errorf("%s is not cut over yet", vm.Name)
	}
	if vm.RolledBack != nil {
		return fmt.Errorf("%s was rolled back", vm.Name)
	}
	if vm.HA != nil && vm.HA.State == mbHARunning && r.now().Sub(vm.HA.At) < mbHAStaleAfter {
		return fmt.Errorf("%s's cluster role is being checked already", vm.Name)
	}
	r.beginHALocked(plan, vm, add)
	return nil
}

// Caller holds r.mu.
func (r *mbRunner) beginHALocked(plan *mbPlan, vm *mbVM, add bool) {
	previous := vm.HA
	vm.HA = &mbHA{State: mbHARunning, At: r.now().UTC()}
	if previous != nil {
		vm.HA.Cluster = previous.Cluster
	}
	_ = r.saveLocked()
	go r.runHA(plan.ID, vm.ID, add)
}

// runHA asks the target and records the answer. A target that could not
// try (no connection to the host yet) leaves the VM unchecked for the next
// look, unless the operator asked.
func (r *mbRunner) runHA(id, vmID string, add bool) {
	target, _ := r.target.(mbHATarget)
	r.mu.Lock()
	plan, err := r.planLocked(id)
	var vm *mbVM
	if err == nil {
		vm = mbFindVM(plan, vmID)
	}
	if vm == nil {
		r.mu.Unlock()
		return
	}
	planCopy, vmCopy := *plan, *vm
	r.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	log := func(text string) { r.logFor(vmCopy.Name, text) }
	if add {
		log("Making the VM highly available in the failover cluster.")
	}
	ha, err := target.ClusterRole(ctx, &planCopy, &vmCopy, add, log)
	r.mu.Lock()
	defer r.mu.Unlock()
	if plan, perr := r.planLocked(id); perr == nil {
		vm = mbFindVM(plan, vmID)
	} else {
		vm = nil
	}
	if vm == nil {
		return
	}
	if err != nil {
		ha = mbHA{State: mbHAFailed, At: r.now().UTC(), Message: "The cluster could not be checked: " + err.Error(), Detail: err.Error()}
		if !add {
			// Not reachable yet: look again later, quietly.
			vm.HA = nil
			_ = r.saveLocked()
			return
		}
	}
	vm.HA = &ha
	notes := []string{}
	for _, note := range vm.Notes {
		if !mbHANote(note) {
			notes = append(notes, note)
		}
	}
	vm.Notes = notes
	switch ha.State {
	case mbHAAdded:
		if ha.AddedNow {
			r.logFor(vm.Name, "Made highly available: role "+ha.Group+" on "+ha.Owner+" in cluster "+ha.Cluster+".")
			if r.act != nil {
				r.act(vm.Name, plan.Name, vmActionDone, "Made highly available in "+ha.Cluster+".")
			}
		} else {
			r.logFor(vm.Name, "Highly available: the cluster "+ha.Cluster+" holds the role "+ha.Group+" on "+ha.Owner+".")
		}
	case mbHAMissing:
		r.logFor(vm.Name, ha.Message)
	default:
		r.logFor(vm.Name, "Not made highly available: "+ha.Message+" ("+strings.ReplaceAll(ha.Detail, "\n", " ")+")")
		if r.act != nil && add {
			r.act(vm.Name, plan.Name, vmActionFailed, "Not made highly available: "+ha.Message)
		}
	}
	_ = r.saveLocked()
}
