//go:build windows

package main

import (
	"context"
	"errors"
	"time"
)

// Recovery points of a plan's copies (vmpoints.go): on this host the copies
// are read where they are; on a remote node through its administrative
// share, with the plan's connection.

// withCopies runs fn with the VM's copies as this computer reaches them.
func (t *mbHostTarget) withCopies(plan *mbPlan, vm *mbVM, fn func(paths []string, reach func(string) (string, error)) error) error {
	if len(vm.Disks) == 0 {
		return errors.New("the VM has no copies yet")
	}
	if !mbRemote(plan) {
		same := func(path string) (string, error) { return path, nil }
		return fn(append([]string(nil), vm.Disks...), same)
	}
	hv, err := t.remoteHV(plan)
	if err != nil {
		return err
	}
	node, err := hvRemoteNodeFor(hv.info, plan.Settings.Node)
	if err != nil {
		return err
	}
	closeIPC, err := replConnectIPCShared(node, hv.user, hv.password)
	if err != nil {
		return err
	}
	defer closeIPC()
	reach := func(local string) (string, error) { return hvRemoteAdminPath(node, local) }
	paths := make([]string, len(vm.Disks))
	for i, disk := range vm.Disks {
		if paths[i], err = reach(disk); err != nil {
			return err
		}
	}
	return fn(paths, reach)
}

func (t *mbHostTarget) Points(ctx context.Context, plan *mbPlan, vm *mbVM) ([]vmVMPoint, error) {
	var points []vmVMPoint
	err := t.withCopies(plan, vm, func(paths []string, _ func(string) (string, error)) error {
		var err error
		points, err = vmVMPoints(paths)
		return err
	})
	return points, err
}

func (t *mbHostTarget) Revert(ctx context.Context, plan *mbPlan, vm *mbVM, at time.Time, log func(string)) error {
	options := t.a.pointOptionsFor(plan.Settings.Points, log)
	return t.withCopies(plan, vm, func(paths []string, _ func(string) (string, error)) error {
		point, err := vmFindVMPoint(paths, at)
		if err != nil {
			return err
		}
		for i, path := range paths {
			if point.Seqs[i] == 0 {
				continue
			}
			if _, err := vmRevertCopy(path, point.Seqs[i], options, nil); err != nil {
				return err
			}
		}
		return nil
	})
}

func (t *mbHostTarget) DropPoints(ctx context.Context, plan *mbPlan, vm *mbVM) error {
	return t.withCopies(plan, vm, func(paths []string, _ func(string) (string, error)) error {
		for _, path := range paths {
			if err := vmDropCopyPoints(path); err != nil {
				return err
			}
		}
		return nil
	})
}

// Volumes reads the first sector of each partition of each copy.
func (t *mbHostTarget) Volumes(ctx context.Context, plan *mbPlan, vm *mbVM) ([]vmVolumeInfo, error) {
	var out []vmVolumeInfo
	err := t.withCopies(plan, vm, func(paths []string, _ func(string) (string, error)) error {
		for i, path := range paths {
			image, err := openDiskImage(path)
			if err != nil {
				return err
			}
			out = append(out, vmReadVolumes(image, image.Size(), i+1)...)
			image.Close()
		}
		return nil
	})
	return out, err
}
