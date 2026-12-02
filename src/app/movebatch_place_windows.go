//go:build windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
)

const mbRoomPrefix = "SIMM-ROOM "

// mbRoomScript reads, without changing anything, what this computer has
// free for a new VM.
func mbRoomScript(report string) string {
	b := &strings.Builder{}
	b.WriteString(`$ErrorActionPreference = 'Stop'
$room = @{ name = [string]$env:COMPUTERNAME; availableMB = 0; totalMB = 0; cpus = 0; runningVMs = 0; runningVCPUs = 0; error = '' }
try { $room.availableMB = [int64]([double](Get-CimInstance -ClassName Win32_PerfRawData_PerfOS_Memory -ErrorAction Stop).AvailableBytes / 1MB) } catch { $room.error = 'memory: ' + $_.Exception.Message }
try {
    $cs = Get-CimInstance -ClassName Win32_ComputerSystem -ErrorAction Stop
    $room.totalMB = [int64]([double]$cs.TotalPhysicalMemory / 1MB)
    $room.cpus = [int]$cs.NumberOfLogicalProcessors
} catch { }
try {
    Import-Module Hyper-V -ErrorAction Stop
    $running = @(Hyper-V\Get-VM -ErrorAction Stop | Where-Object { [string]$_.State -eq 'Running' })
    $room.runningVMs = $running.Count
    $sum = 0
    foreach ($v in $running) { $sum += [int]$v.ProcessorCount }
    $room.runningVCPUs = $sum
    # The running VMs, for Make room (read only).
    $room.vms = @()
    # The operating system each guest reported through data exchange
    # (read only), for Make room's switch to Dynamic Memory.
    $osById = @{}
    try {
        foreach ($kvp in @(Get-CimInstance -Namespace root\virtualization\v2 -ClassName Msvm_KvpExchangeComponent -ErrorAction Stop)) {
            foreach ($item in @($kvp.GuestIntrinsicExchangeItems)) {
                try {
                    $x = [xml]$item
                    $kn = @($x.INSTANCE.PROPERTY | Where-Object { $_.NAME -eq 'Name' })[0]
                    if ($kn -and [string]$kn.VALUE -eq 'OSName') {
                        $kd = @($x.INSTANCE.PROPERTY | Where-Object { $_.NAME -eq 'Data' })[0]
                        if ($kd) { $osById[([string]$kvp.SystemName).ToLower()] = [string]$kd.VALUE }
                    }
                } catch { }
            }
        }
    } catch { }
    foreach ($v in @($running | Select-Object -First 200)) {
        $tpm = $false
        try { $tpm = [bool](Hyper-V\Get-VMSecurity -VM $v -ErrorAction Stop).TpmEnabled } catch { }
        $vid = ([string]$v.Id).ToLower()
        $room.vms += @{ name = [string]$v.Name; id = $vid; memoryMB = [int64]([double]$v.MemoryAssigned / 1MB); cpus = [int]$v.ProcessorCount; clustered = [bool]$v.IsClustered; vtpm = $tpm; dynamic = [bool]$v.DynamicMemoryEnabled; startupMB = [int64]([double]$v.MemoryStartup / 1MB); os = [string]$osById[$vid] }
    }
} catch { }
# Shielded VM local certificates with their private key (read only): a
# VM with a virtual TPM starts only where its node's certificates are.
try {
    $svmStore = 'Cert:\LocalMachine\Shielded VM Local Certificates'
    $room.guardians = @()
    if (Test-Path -LiteralPath $svmStore) { $room.guardians = @(Get-ChildItem -LiteralPath $svmStore -ErrorAction Stop | Where-Object { $_.HasPrivateKey } | ForEach-Object { [string]$_.Thumbprint }) }
    $room.guardiansRead = $true
} catch { $room.guardiansRead = $false }
`)
	b.WriteString(strings.Replace(report, "%s", "'"+mbRoomPrefix+"' + (ConvertTo-Json -InputObject $room -Compress -Depth 4)", 1) + "\n")
	return b.String()
}

func mbRoomParse(lines []string) (mbNodeRoom, error) {
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, mbRoomPrefix) {
			continue
		}
		var room mbNodeRoom
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, mbRoomPrefix)), &room); err != nil {
			return room, errors.New("the host's answer could not be read")
		}
		return room, nil
	}
	return mbNodeRoom{}, errors.New("the host gave no answer")
}

// ReadPlacement reads what each node that could start the VM has free. It
// only reads.
func (t *mbHostTarget) ReadPlacement(ctx context.Context, plan *mbPlan, vm *mbVM) (mbPlaceInput, error) {
	_, m, err := t.machine(plan, vm)
	if err != nil {
		return mbPlaceInput{}, err
	}
	in := mbPlaceInput{}
	in.MinMB, in.MinWhat = mbGuestMinMB(m)
	in.SourceMB, in.DynamicOK = int64(m.MemoryMB), !mbKeepsOwnMemory(m)
	in.DynMinMB = in.MinMB
	in.VTPM = m.VTPM && strings.EqualFold(m.Firmware, "efi")
	m, _ = mbSized(m, vm.Size)
	in.NeedMB, in.NeedCPUs = int64(m.MemoryMB), m.CPUs
	if !mbRemote(plan) {
		return t.readLocalPlacement(ctx, plan, vm, in)
	}
	hv, err := t.remoteHV(plan)
	if err != nil {
		return in, err
	}
	in.Planned = plan.Settings.Node
	if node, nerr := hvRemoteNodeFor(hv.info, plan.Settings.Node); nerr == nil {
		in.Planned = node
	} else if in.Planned == "" {
		in.Planned = hv.info.Computer
	}
	folder := vm.CopyFolder
	if folder == "" {
		folder, _ = mbRemoteCopyFolder(plan.Settings.CopyRoot, hv.info.VHDPath, vm.Name)
	}
	if volume := hvRemoteVolumeFor(hv.info, folder); volume != nil {
		in.Storage, in.StorageFree = vmNonEmpty(volume.Label, volume.Path), volume.Free
	}
	type target struct{ name, state string }
	targets := []target{}
	if hv.info.Cluster != "" && len(hv.info.Nodes) > 0 {
		for _, n := range hv.info.Nodes {
			targets = append(targets, target{n.Name, n.State})
		}
		in.CanMove = folder != "" && hvRemoteOnCSV(hv.info, folder)
		if !in.CanMove {
			in.CanMoveWhy = "Its copies are in " + folder + ", on " + in.Planned + "'s own drive, so only " + in.Planned + " can start it; copies on a Cluster Shared Volume can start on any node."
		}
	} else {
		targets = append(targets, target{in.Planned, ""})
	}
	rooms := make([]mbNodeRoom, len(targets))
	var wg sync.WaitGroup
	for index, tg := range targets {
		rooms[index] = mbNodeRoom{Name: tg.name, State: tg.state}
		if tg.state != "" && !strings.EqualFold(tg.state, "Up") {
			continue
		}
		wg.Add(1)
		go func(index int, name string) {
			defer wg.Done()
			var created struct {
				Lines []string `json:"lines"`
			}
			if err := t.a.runHVRemote(ctx, name, hv.user, hv.password, "Create", mbRoomScript("Write-Output (%s)"), &created); err != nil {
				rooms[index].Error = err.Error()
				return
			}
			room, err := mbRoomParse(created.Lines)
			if err != nil {
				rooms[index].Error = err.Error()
				return
			}
			room.Name, room.State = name, rooms[index].State
			rooms[index] = room
		}(index, tg.name)
	}
	wg.Wait()
	in.Nodes = rooms
	return in, nil
}

// readLocalPlacement reads this computer and, when it is a node of a
// failover cluster, every other Up node (with this computer's own Windows
// account, one hop), so a VM whose copies are on a Cluster Shared Volume can
// start on whichever node has room.
func (t *mbHostTarget) readLocalPlacement(ctx context.Context, plan *mbPlan, vm *mbVM, in mbPlaceInput) (mbPlaceInput, error) {
	here := t.a.computerName
	in.Planned = here
	out, runErr := vmRunPowerShell(mbRoomScript("[Console]::Out.WriteLine(%s)"))
	room, perr := mbRoomParse(strings.Split(out, "\n"))
	if perr != nil {
		if runErr != nil {
			return in, runErr
		}
		return in, perr
	}
	if room.Name == "" {
		room.Name = here
	}
	folder := t.copyFolder(plan, vm)
	if free, _, ok := vmFreeSpace(folder); ok {
		in.Storage, in.StorageFree = folder, free
	}
	cluster := t.a.localCluster()
	if cluster.Cluster == "" || len(cluster.Nodes) < 2 {
		in.CanMoveWhy = "This plan creates its VMs on this computer, " + here + ", which is not in a failover cluster with other nodes."
		in.Nodes = []mbNodeRoom{room}
		return in, nil
	}
	in.CanMove = localClusterOnCSV(cluster, folder) && (plan.Settings.VMFolder == "" || localClusterOnCSV(cluster, plan.Settings.VMFolder))
	if !in.CanMove {
		in.CanMoveWhy = "Its copies are in " + folder + ", on " + here + "'s own drive, so only " + here + " can start it; copies on a Cluster Shared Volume can start on any node."
	}
	rooms := make([]mbNodeRoom, len(cluster.Nodes))
	var wg sync.WaitGroup
	for index, node := range cluster.Nodes {
		rooms[index] = mbNodeRoom{Name: node.Name, State: node.State}
		if mbSameNode(node.Name, here) {
			room.Name, room.State = node.Name, node.State
			rooms[index] = room
			continue
		}
		if node.State != "" && !strings.EqualFold(node.State, "Up") {
			continue
		}
		wg.Add(1)
		go func(index int, name string) {
			defer wg.Done()
			var created struct {
				Lines []string `json:"lines"`
			}
			if err := t.a.runHVRemote(ctx, name, "", "", "Create", mbRoomScript("Write-Output (%s)"), &created); err != nil {
				rooms[index].Error = err.Error()
				return
			}
			r, err := mbRoomParse(created.Lines)
			if err != nil {
				rooms[index].Error = err.Error()
				return
			}
			r.Name, r.State = name, rooms[index].State
			rooms[index] = r
		}(index, node.Name)
	}
	wg.Wait()
	in.Nodes = rooms
	return in, nil
}

// mbVMNode is the node a plan VM's new VM lives on.
func mbVMNode(plan *mbPlan, vm *mbVM) string {
	if vm != nil && vm.StartedOn != "" {
		return vm.StartedOn
	}
	return mbHANode(plan)
}
