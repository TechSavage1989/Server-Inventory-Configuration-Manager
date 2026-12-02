package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/vmware/govmomi/object"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/types"
)

// vmResetChangeTracking turns a VMware VM's changed block tracking off and on
// again (VMware's documented reset). A running VM applies each change at its
// next stun, so one snapshot of this application's own is taken and removed
// after turning it off; the round's own snapshot then applies turning it on.
// A record of the VM is saved first. When turning it on again fails, it is
// tried once more so the VM is never left without tracking by this step.
func vmResetChangeTracking(ctx context.Context, vmObject *object.VirtualMachine, machine mo.VirtualMachine, recordFolder string, log func(string)) error {
	if err := vmReplicaRecordAs(recordFolder, machine, "reset changed block tracking", "resetcbt"); err != nil {
		return err
	}
	reconfigure := func(ctx context.Context, on bool) error {
		task, err := vmObject.Reconfigure(ctx, types.VirtualMachineConfigSpec{ChangeTrackingEnabled: types.NewBool(on)})
		if err == nil {
			err = task.Wait(ctx)
		}
		return err
	}
	log("Resetting changed block tracking: turning it off.")
	if err := reconfigure(ctx, false); err != nil {
		return fmt.Errorf("could not reset changed block tracking (turning it off failed, nothing changed): %w", err)
	}
	turnOn := func() error {
		log("Resetting changed block tracking: turning it on again.")
		if err := reconfigure(ctx, true); err != nil {
			again, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()
			if err2 := reconfigure(again, true); err2 != nil {
				return fmt.Errorf("changed block tracking was turned off but could not be turned on again: %w. Turn it on in vSphere (ctkEnabled) or let the next round do it", err)
			}
		}
		return nil
	}
	if machine.Runtime.PowerState == types.VirtualMachinePowerStatePoweredOn {
		task, err := vmObject.CreateSnapshot(ctx, vmReplicaSnapshotName, "Taken to reset changed block tracking; removed at once.", false, false)
		var info *types.TaskInfo
		if err == nil {
			info, err = task.WaitForResult(ctx, nil)
		}
		if err != nil {
			if onErr := turnOn(); onErr != nil {
				return onErr
			}
			return fmt.Errorf("could not reset changed block tracking (the snapshot that applies it failed): %w", err)
		}
		snapshot, ok := info.Result.(types.ManagedObjectReference)
		if !ok {
			return errors.New("vSphere did not return the snapshot taken to reset changed block tracking")
		}
		cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		removeErr := vmRemoveReplicaSnapshot(cleanup, vmObject.Client(), snapshot)
		cancel()
		if removeErr != nil {
			_ = turnOn()
			return fmt.Errorf("the snapshot taken to reset changed block tracking could not be removed: %w. Remove \"%s\" in vSphere", removeErr, vmReplicaSnapshotName)
		}
	}
	if err := turnOn(); err != nil {
		return err
	}
	log("Changed block tracking was reset; every block is read this round.")
	return nil
}
