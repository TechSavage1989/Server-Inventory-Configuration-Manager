package main

// Raw device mappings (AGENTS.md rule 112). A virtual-mode RDM is copied
// like any disk: vSphere snapshots it, VDDK or the snapshot export reads its
// LUN and the copy is a VHDX. A physical-mode RDM cannot be snapshotted or
// exported, so a migration plan VM either leaves it out (mbRDMLeave) and
// passes the same LUN through to the Hyper-V VM (a host disk number the
// operator gives, checked offline, not boot or system and of the same size
// before the VM is made), or is replicated with the agent instead.

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// mbRDMLeave leaves a VM's physical-mode RDMs out of its copies.
const mbRDMLeave = "leave"

// mbMaxHostDisk bounds a pass-through host disk number.
const mbMaxHostDisk = 4096

// mbRDMChoice is a VM's RDM choice sent with a new plan.
type mbRDMChoice struct {
	Mode        string         `json:"mode"`
	PassThrough map[string]int `json:"passThrough,omitempty"`
}

type vmHyperVPassThrough struct {
	Label string `json:"label"`
	Disk  int    `json:"disk"`
	Bytes int64  `json:"bytes"`
}

// vmPhysicalRDMs lists the VM's physical-mode raw device mappings.
func vmPhysicalRDMs(vm vmMachine) []vmDisk {
	out := []vmDisk{}
	for _, disk := range vm.Disks {
		if disk.RDM == "physical" {
			out = append(out, disk)
		}
	}
	return out
}

// vmCopiedDisks are the disks a round copies, in the order the copies are
// numbered: every disk, less physical-mode RDMs when they are left out.
func vmCopiedDisks(vm vmMachine, leavePhysical bool) []vmDisk {
	if !leavePhysical {
		return vm.Disks
	}
	out := []vmDisk{}
	for _, disk := range vm.Disks {
		if disk.RDM != "physical" {
			out = append(out, disk)
		}
	}
	return out
}

// mbCheckRDM refuses an RDM choice this application does not know, and
// pass-through disk numbers for a VM whose RDMs are not left out.
func mbCheckRDM(mode string, passThrough map[string]int) error {
	if mode != "" && mode != mbRDMLeave {
		return errors.New("choose to leave the physical RDMs out, or not")
	}
	if mode == "" && len(passThrough) > 0 {
		return errors.New("pass-through disks need the physical RDMs left out of the copy")
	}
	used := map[int]string{}
	for label, number := range passThrough {
		if strings.TrimSpace(label) == "" {
			return errors.New("a pass-through disk has no RDM label")
		}
		if number < 0 || number > mbMaxHostDisk {
			return fmt.Errorf("%s: %d is not a host disk number", label, number)
		}
		if other, ok := used[number]; ok {
			return fmt.Errorf("host disk %d is given to both %s and %s", number, other, label)
		}
		used[number] = label
	}
	return nil
}

// vmRDMPlan adds the pass-through disks (and warnings for RDMs left out
// without one) to a Hyper-V plan.
func vmRDMPlan(plan *vmHyperVPlan, vm vmMachine, options vmHyperVOptions) error {
	physical := vmPhysicalRDMs(vm)
	if len(physical) == 0 {
		return nil
	}
	if !options.LeavePhysicalRDM {
		return nil
	}
	labels := map[string]bool{}
	for _, disk := range physical {
		labels[disk.Label] = true
		number, ok := options.PassThrough[disk.Label]
		if !ok {
			plan.Warnings = append(plan.Warnings, disk.Label+" is a physical-mode raw device mapping that was left out: its data was not copied. Present its LUN to the Hyper-V host and attach it to the VM as a pass-through disk, or to Windows inside the VM over iSCSI.")
			continue
		}
		plan.PassThrough = append(plan.PassThrough, vmHyperVPassThrough{Label: disk.Label, Disk: number, Bytes: disk.CapacityBytes})
	}
	for label := range options.PassThrough {
		if !labels[label] {
			return fmt.Errorf("%s is not a physical-mode raw device mapping of %s", label, vm.Name)
		}
	}
	sort.Slice(plan.PassThrough, func(i, j int) bool { return plan.PassThrough[i].Label < plan.PassThrough[j].Label })
	if len(plan.PassThrough) > 0 && plan.ClusterRole {
		plan.Warnings = append(plan.Warnings, "A pass-through disk keeps the VM on a node that sees the LUN: make it a cluster disk available to every node, or the VM cannot fail over.")
	}
	return nil
}

// passThroughCheckScript checks each pass-through disk before the VM is
// made: it must exist, be offline on this host, not hold Windows and be the
// RDM's size within 1%.
func (p *vmHyperVPlan) passThroughCheckScript() string {
	var s strings.Builder
	for _, pt := range p.PassThrough {
		fmt.Fprintf(&s, "$pt = Get-Disk -Number %d -ErrorAction SilentlyContinue\n", pt.Disk)
		fmt.Fprintf(&s, "if (-not $pt) { throw ('Host disk %d does not exist on this host; present the LUN of ' + %s + ' first. Nothing was changed.') }\n", pt.Disk, vmPSQuote(pt.Label))
		fmt.Fprintf(&s, "if ($pt.IsBoot -or $pt.IsSystem) { throw ('Host disk %d holds Windows on this host and cannot be passed through. Nothing was changed.') }\n", pt.Disk)
		fmt.Fprintf(&s, "if (-not $pt.IsOffline) { throw ('Host disk %d is online on this host; take it offline (Disk Management or Set-Disk -IsOffline $true) before it is passed through. Nothing was changed.') }\n", pt.Disk)
		if pt.Bytes > 0 {
			fmt.Fprintf(&s, "if ([math]::Abs([double]$pt.Size - %d) -gt %d) { throw ('Host disk %d is ' + $pt.Size + ' bytes, not the size of ' + %s + ' (%d bytes); check it is the same LUN. Nothing was changed.') }\n", pt.Bytes, pt.Bytes/100, pt.Disk, vmPSQuote(pt.Label), pt.Bytes)
		}
	}
	return s.String()
}

// passThroughAddScript attaches the checked disks to the new VM.
func (p *vmHyperVPlan) passThroughAddScript() string {
	var s strings.Builder
	for _, pt := range p.PassThrough {
		fmt.Fprintf(&s, "  Hyper-V\\Add-VMHardDiskDrive -VM $vm -ControllerType SCSI -DiskNumber %d\n", pt.Disk)
	}
	return s.String()
}

type vmLeavePhysicalRDMKey struct{}

// vmWithLeavePhysicalRDM marks a round's context so vmMoveRound leaves
// physical-mode RDMs out (migration plan VMs with mbRDMLeave, local or
// through a remote Hyper-V host).
func vmWithLeavePhysicalRDM(ctx context.Context, leave bool) context.Context {
	if !leave {
		return ctx
	}
	return context.WithValue(ctx, vmLeavePhysicalRDMKey{}, true)
}

func vmLeavePhysicalRDMFrom(ctx context.Context) bool {
	leave, _ := ctx.Value(vmLeavePhysicalRDMKey{}).(bool)
	return leave
}

// mbLeavesRDM is true for a plan VM whose physical-mode RDMs stay out of
// its copies.
func mbLeavesRDM(vm *mbVM) bool { return vm != nil && vm.RDM == mbRDMLeave }
