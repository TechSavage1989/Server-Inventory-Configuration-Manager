package main

// After every copy round of a VMware VM the VM is read again (read only) to
// confirm this application's snapshot is gone, vSphere does not say the
// disks need consolidating and no disk still runs on a delta with no
// snapshot left. A round that leaves any of these marks the VM "Needs
// attention" (mbVM.Attention), because a VM left running on a delta is the
// state in which changed block tracking was later found to have missed
// writes (owner's SQL Server and domain controller spec, section 6).

import (
	"context"
	"fmt"
	"strings"

	"github.com/vmware/govmomi/property"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/types"
)

type vmCleanupReportKey struct{}

// vmWithCleanupReport asks a VMware round to report what its clean-up left:
// report gets "" when the VM is clean and the problem otherwise. It is
// called once per round that took its snapshot.
func vmWithCleanupReport(ctx context.Context, report func(problem string)) context.Context {
	if report == nil {
		return ctx
	}
	return context.WithValue(ctx, vmCleanupReportKey{}, report)
}

func vmCleanupReportFrom(ctx context.Context) func(string) {
	if ctx == nil {
		return nil
	}
	report, _ := ctx.Value(vmCleanupReportKey{}).(func(string))
	return report
}

// vmCleanupProblem words what a round's clean-up left on the VM: ours is how
// many of this application's snapshots are still there, others how many
// other snapshots, deltas the disks (label and file) that run on a delta.
// "" when nothing is left.
func vmCleanupProblem(ours, others int, consolidation bool, deltas []string, removeErr error) string {
	var parts []string
	if ours > 0 {
		why := ""
		if removeErr != nil {
			why = " (" + strings.TrimSuffix(removeErr.Error(), ".") + ")"
		}
		parts = append(parts, fmt.Sprintf("The replication snapshot is still on the VM after the copy round%s. The next copy round removes it first; if it stays, remove \"%s\" in vSphere.", why, vmReplicaSnapshotName))
	}
	if consolidation {
		parts = append(parts, "vSphere says the VM's disks need consolidation after the replication snapshot was removed, so the VM still has a snapshot chain. "+vmConsolidateHint)
	} else if others == 0 && ours == 0 && len(deltas) > 0 {
		parts = append(parts, "After the replication snapshot was removed, "+strings.Join(deltas, " and ")+" still has a snapshot chain with no snapshot left. "+vmConsolidateHint)
	}
	return strings.Join(parts, " ")
}

// vmCheckAfterCleanup reads the VM after its round's snapshot was removed.
func vmCheckAfterCleanup(ctx context.Context, collector *property.Collector, ref types.ManagedObjectReference, removeErr error) (string, error) {
	var machine mo.VirtualMachine
	if err := collector.RetrieveOne(ctx, ref, []string{"snapshot", "runtime.consolidationNeeded", "config.hardware.device"}, &machine); err != nil {
		return "", err
	}
	var ours []types.ManagedObjectReference
	others := 0
	if machine.Snapshot != nil {
		others = vmFindSnapshots(machine.Snapshot.RootSnapshotList, &ours)
	}
	consolidation := machine.Runtime.ConsolidationNeeded != nil && *machine.Runtime.ConsolidationNeeded
	var deltas []string
	if machine.Config != nil {
		for _, device := range machine.Config.Hardware.Device {
			disk, ok := device.(*types.VirtualDisk)
			if !ok {
				continue
			}
			if backing, ok := disk.Backing.(*types.VirtualDiskFlatVer2BackingInfo); ok && backing.Parent != nil {
				label := "a disk"
				if info := disk.DeviceInfo.GetDescription(); info != nil && info.Label != "" {
					label = info.Label
				}
				deltas = append(deltas, label+" ("+backing.FileName+")")
			}
		}
	}
	return vmCleanupProblem(len(ours), others, consolidation, deltas, removeErr), nil
}
