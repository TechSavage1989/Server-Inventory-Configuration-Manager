package main

// Replication rounds copy a running VMware VM's disks into VHDX files with
// the copy engine. Each round takes a snapshot so the base disks stop
// changing, copies them (the first round only the allocated areas, later
// rounds only the blocks vSphere's changed block tracking reports since the
// previous round), then removes that snapshot. The final round runs after
// the guest has been shut down, so the copy matches the VM exactly.
//
// The only vSphere changes are: turning on changed block tracking when the
// operator allows it, and creating and removing this application's own
// snapshot (vmReplicaSnapshotName). A VM with any other snapshot is refused,
// because its base disk would not be its current state.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/vmware/govmomi/object"
	"github.com/vmware/govmomi/property"
	"github.com/vmware/govmomi/vim25"
	"github.com/vmware/govmomi/vim25/methods"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/types"
)

const vmReplicaSnapshotName = "Server Inventory and Migration Manager replication"

type vmReplicaOptions struct {
	Datacenter string
	// LeavePhysicalRDM leaves physical-mode raw device mappings out of the
	// copy (their LUN is passed through to the new VM) instead of refusing
	// the VM.
	LeavePhysicalRDM bool
	// Folder receives one VHDX per disk plus its copy record.
	Folder string
	// EnableCBT lets the round turn on changed block tracking when it is off.
	EnableCBT bool
	// Quiesce asks VMware Tools to quiesce the guest file systems for the
	// snapshot (application-consistent on Windows through VSS).
	Quiesce bool
	Verify  bool
	// RecordFolder receives a JSON record before the first vSphere change.
	RecordFolder string
	Progress     func(disk string, progress vmCopyProgress)
	Log          func(string)
	// NewSink, when set, sends each disk somewhere other than a VHDX in
	// Folder (for example a receiver's raw disk). It returns the sink and a
	// label for the target; the sink's own copy record decides the mode.
	NewSink func(index int, capacity int64) (vmCopySink, string, error)
	// Throttle paces what is read from the datastore; nil reads at full
	// speed. One throttle shared by several VMs limits them together.
	Throttle *vmThrottle
	// Stage reports the step the round is on (snapshot, copy, cleanup) for
	// the live progress panel; detail names the disk being copied.
	Stage func(stage, detail string)
	// VDDK, when set with VDDKFolder, reads this round's snapshot through
	// VixDiskLib (vddk.go) first; the round fills in the VM and snapshot.
	VDDK       *vddkConnect
	VDDKFolder string
	// EjectMedia sets CD/DVD and floppy drives that name an image file to a
	// client device, not connected, before the snapshot (vmware_media.go),
	// so a missing ISO cannot stop vSphere's export of the snapshot.
	EjectMedia bool
	// Space, when set, checks the datastores the snapshot grows on (and
	// TargetVolume, the copy's destination) before the snapshot and watches
	// them while the round runs (prodguard.go). SpaceOwner names the round
	// in the guard's holds.
	Space        *pgGuard
	SpaceOwner   string
	TargetVolume func() (pgVolume, bool)
	// Points keeps recovery points of the copies in Folder (vmpoints.go);
	// nil keeps none. pointAt is the round's point time, the same for
	// every disk.
	Points  *vmPointOptions
	pointAt time.Time
	// FullReadWhy, when set, reads every disk in full instead of trusting
	// changed block tracking, with this reason (also vmWithFullRead).
	FullReadWhy string
}

// vmThrottledSource paces reads through a throttle.
type vmThrottledSource struct {
	vmCopySource
	ctx      context.Context
	throttle *vmThrottle
}

func (s *vmThrottledSource) ReadAt(p []byte, offset int64) (int, error) {
	if err := s.throttle.Wait(s.ctx, int64(len(p))); err != nil {
		return 0, err
	}
	return s.vmCopySource.ReadAt(p, offset)
}

// vmThrottleSource wraps source when a throttle is set.
func vmThrottleSource(ctx context.Context, source vmCopySource, throttle *vmThrottle) vmCopySource {
	if throttle == nil {
		return source
	}
	return &vmThrottledSource{vmCopySource: source, ctx: ctx, throttle: throttle}
}

// vmOpenedSink is a sink already opened to read its copy record; the engine's
// own Open returns that record.
type vmOpenedSink struct {
	vmCopySink
	state   *vmCopyState
	resumed bool
}

func (s *vmOpenedSink) Open(source string, size, chunkSize int64) (*vmCopyState, bool, error) {
	if s.state.Source != source || s.state.Size != size || s.state.ChunkSize != chunkSize {
		return nil, false, errors.New("the copy target changed between reading its record and copying")
	}
	return vmCopyStateClone(s.state), s.resumed, nil
}

type vmReplicaDiskResult struct {
	Label        string `json:"label"`
	Source       string `json:"source"`
	Target       string `json:"target"`
	Mode         string `json:"mode"`
	BytesRead    int64  `json:"bytesRead"`
	BytesWritten int64  `json:"bytesWritten"`
	Changed      int    `json:"changed"`
	ChangeID     string `json:"changeId"`
	Verified     bool   `json:"verified"`
	// Read is how the disk was read: "vddk" (only the blocks the round
	// asks for), "datastore" (ranged reads of the datastore file),
	// "export" (vSphere's export, which streams all used data whatever
	// the round asks for) or, for Hyper-V sources, "file".
	Read string `json:"read,omitempty"`
	// Tracked is the size of the areas change tracking reported (changed
	// since the last copy, or allocated for a seed); zero for a full read.
	Tracked int64 `json:"tracked,omitempty"`
	// Why says why the disk was read in full, or why a changed-block round
	// still read more than the changes; empty when nothing was lost.
	Why string `json:"why,omitempty"`
	// FullRead is true when the disk was read in full because changed
	// block tracking was not trusted this round (rolecut.go), so the copy
	// does not depend on it.
	FullRead bool `json:"fullRead,omitempty"`
}

type vmReplicaResult struct {
	VM         string `json:"vm"`
	PowerState string `json:"powerState"`
	EnabledCBT bool   `json:"enabledCbt"`
	// ResetCBT says this round turned change tracking off and on again.
	ResetCBT bool `json:"resetCbt,omitempty"`
	// EjectedMedia names the drives set to a client device by this round.
	EjectedMedia []string              `json:"ejectedMedia,omitempty"`
	Disks        []vmReplicaDiskResult `json:"disks"`
	Started      time.Time             `json:"started"`
	Finished     time.Time             `json:"finished"`
}

// vmChangedAreas is QueryChangedDiskAreas; tests replace it because the
// vSphere simulator does not implement it.
var vmChangedAreas = func(ctx context.Context, client *vim25.Client, vm, snapshot types.ManagedObjectReference, deviceKey int32, offset int64, changeID string) (types.DiskChangeInfo, error) {
	response, err := methods.QueryChangedDiskAreas(ctx, client, &types.QueryChangedDiskAreas{This: vm, Snapshot: &snapshot, DeviceKey: deviceKey, StartOffset: offset, ChangeId: changeID})
	if err != nil {
		return types.DiskChangeInfo{}, err
	}
	return response.Returnval, nil
}

// vmChangedRanges collects every changed area of a disk, asking again until
// vSphere has covered the whole capacity.
func vmChangedRanges(ctx context.Context, client *vim25.Client, vm, snapshot types.ManagedObjectReference, deviceKey int32, capacity int64, changeID string) ([]vmCopyRange, error) {
	ranges := []vmCopyRange{}
	offset := int64(0)
	for offset < capacity {
		info, err := vmChangedAreas(ctx, client, vm, snapshot, deviceKey, offset, changeID)
		if err != nil {
			return nil, err
		}
		for _, area := range info.ChangedArea {
			ranges = append(ranges, vmCopyRange{Start: area.Start, Length: area.Length})
		}
		next := info.StartOffset + info.Length
		if info.Length <= 0 || next <= offset {
			return nil, errors.New("vSphere returned no progress for the changed areas of this disk")
		}
		offset = next
	}
	return ranges, nil
}

var vmUnsafeFileName = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func vmReplicaFileName(vm string, index int) string {
	name := strings.Trim(vmUnsafeFileName.ReplaceAllString(vm, "-"), "-.")
	if name == "" {
		name = "vm"
	}
	if len(name) > 80 {
		name = name[:80]
	}
	return fmt.Sprintf("%s-disk%d.vhdx", name, index)
}

type vmReplicaDisk struct {
	key      int32
	label    string
	file     string
	changeID string
	capacity int64
	// slot is the disk's controller slot ("VirtualLsiLogicSASController0:0"),
	// which names it in a snapshot export.
	slot string
	// chain lists the parent files under file, nearest first; empty for a
	// disk with no snapshot delta.
	chain []string
	// rdm is "virtual" for a virtual-mode raw device mapping: the datastore
	// cannot serve its LUN, so only VDDK or the snapshot export read it.
	rdm string
}

// vmReplicaDiskList lists a VM's (or a snapshot's) virtual disks with their
// delta chains, refusing disks that cannot be copied at all.
func vmReplicaDiskList(devices []types.BaseVirtualDevice) ([]vmReplicaDisk, error) {
	return vmReplicaDiskListWith(devices, false)
}

// vmReplicaDiskListWith is vmReplicaDiskList; leavePhysical leaves
// physical-mode raw device mappings out instead of refusing the VM (their
// LUN is passed through to the new VM, rule 112). Virtual-mode mappings are
// copied like any disk.
func vmReplicaDiskListWith(devices []types.BaseVirtualDevice, leavePhysical bool) ([]vmReplicaDisk, error) {
	disks := []vmReplicaDisk{}
	controllers := map[int32]types.BaseVirtualDevice{}
	for _, device := range devices {
		if _, ok := device.(types.BaseVirtualController); ok {
			controllers[device.GetVirtualDevice().Key] = device
		}
	}
	for _, device := range devices {
		disk, ok := device.(*types.VirtualDisk)
		if !ok {
			continue
		}
		label := fmt.Sprintf("disk %d", disk.Key)
		if info := disk.DeviceInfo; info != nil {
			label = info.GetDescription().Label
		}
		capacity := disk.CapacityInBytes
		if capacity == 0 {
			capacity = disk.CapacityInKB * 1024
		}
		slot := ""
		if controller, ok := controllers[disk.ControllerKey]; ok && disk.UnitNumber != nil {
			slot = fmt.Sprintf("%s%d:%d", strings.TrimPrefix(fmt.Sprintf("%T", controller), "*types."), controller.(types.BaseVirtualController).GetVirtualController().BusNumber, *disk.UnitNumber)
		}
		if rdm, ok := disk.Backing.(*types.VirtualDiskRawDiskMappingVer1BackingInfo); ok {
			if rdm.CompatibilityMode == string(types.VirtualDiskCompatibilityModePhysicalMode) {
				if leavePhysical {
					continue
				}
				return nil, fmt.Errorf("%s is a physical-mode raw device mapping. %s", label, vmPhysicalRDMHint)
			}
			chain := []string{}
			for parent := rdm.Parent; parent != nil && len(chain) < 64; parent = parent.Parent {
				chain = append(chain, parent.FileName)
			}
			disks = append(disks, vmReplicaDisk{key: disk.Key, label: label, file: rdm.FileName, changeID: rdm.ChangeId, capacity: capacity, slot: slot, chain: chain, rdm: "virtual"})
			continue
		}
		backing, ok := disk.Backing.(*types.VirtualDiskFlatVer2BackingInfo)
		if !ok {
			return nil, fmt.Errorf("%s is not a flat VMDK (%T); sparse disks are not copied by this step", label, disk.Backing)
		}
		if backing.KeyId != nil {
			return nil, fmt.Errorf("%s is encrypted; decrypt the VM with Prepare source first", label)
		}
		chain := []string{}
		for parent := backing.Parent; parent != nil && len(chain) < 64; parent = parent.Parent {
			chain = append(chain, parent.FileName)
		}
		disks = append(disks, vmReplicaDisk{key: disk.Key, label: label, file: backing.FileName, changeID: backing.ChangeId, capacity: capacity, slot: slot, chain: chain})
	}
	if len(disks) == 0 {
		return nil, errors.New("the VM has no virtual disks")
	}
	return disks, nil
}

// vmReplicaChainMessage is the error for a VM whose running disk is a delta
// while vSphere lists no snapshot of it (an orphaned delta, or disks that
// need consolidation). Its wording ends with vmConsolidateHint, which the
// Move tab looks for to offer Consolidate disks.
func vmReplicaChainMessage(disk vmReplicaDisk) error {
	return fmt.Errorf("%s still has a snapshot chain: the VM runs on %s on top of %s. %s", disk.label, disk.file, strings.Join(disk.chain, " on top of "), vmConsolidateHint)
}

// vmEncryptedHomeHint ends the error of a running VM whose own files are
// encrypted (every VM with a virtual TPM) when nothing could read its disks.
// The plan rows turn it into Choose the VDDK folder and Copy at cutover
// buttons (index.html, mpEncHomeRe).
const vmEncryptedHomeHint = "Choose the VDDK folder in Help > Settings to copy it while it runs, or copy it at its cutover while it is shut down."

// vmEncryptedHomeVDDKHint ends the same error when a VDDK folder is set
// but VDDK did not read the VM: setting it up again would not help.
const vmEncryptedHomeVDDKHint = "Fix that and sync again to copy it through VDDK while it runs (VDDK's own log says more), or copy it at its cutover while it is shut down."

// vmEncryptedHomeError explains, in plain words, why a running VM with
// encrypted VM files could not be read, and what works instead. vSphere
// refuses to export an encrypted VM (Broadcom KB 431565) and the host locks
// the running disk, so only VDDK (NBDSSL reads such VMs) or a copy while
// the VM is off can read it.
func vmEncryptedHomeError(vddkSet bool, vddkWhy string) error {
	text := "vSphere will not let this VM be read while it runs. Its own files are encrypted (every VM with a virtual TPM has them encrypted; the disks themselves are plain), vSphere refuses to export an encrypted VM, and the ESXi host locks the running disk."
	if vddkSet {
		reason := vddkWhy
		if reason == "" {
			reason = "it could not open the disk"
		}
		text += " VDDK could not read it either (" + strings.TrimSuffix(reason, ".") + "). If the vCenter account is not an administrator, give its role Cryptographic operations > Direct Access, which vSphere requires to read a VM with a virtual TPM, and check that this computer reaches each ESXi host on port 902."
		return errors.New(text + " " + vmEncryptedHomeVDDKHint)
	}
	return errors.New(text + " " + vmEncryptedHomeHint)
}

// vmPhysicalRDMHint ends the refusal of a physical-mode raw device mapping:
// its LUN is not a virtual disk vSphere can snapshot or export.
const vmPhysicalRDMHint = "vSphere cannot snapshot or export its LUN. In New migration, leave it out of the copy and pass the LUN through to the Hyper-V VM, or replicate the server with the agent (Replicate servers), which copies the LUN's data into a virtual disk from inside Windows."

const vmConsolidateHint = "Consolidate the disks with Prepare source (Delete snapshots and consolidate), or Snapshots > Consolidate in vSphere, then copy again."

// vmReplicaDisks lists the VM's current disks and refuses any that runs on
// a snapshot delta: its base disk would not be the VM's current state.
func vmReplicaDisks(devices []types.BaseVirtualDevice) ([]vmReplicaDisk, error) {
	return vmReplicaDisksWith(devices, false)
}

func vmReplicaDisksWith(devices []types.BaseVirtualDevice, leavePhysical bool) ([]vmReplicaDisk, error) {
	disks, err := vmReplicaDiskListWith(devices, leavePhysical)
	if err != nil {
		return nil, err
	}
	for _, disk := range disks {
		if len(disk.chain) > 0 {
			return nil, vmReplicaChainMessage(disk)
		}
	}
	return disks, nil
}

// vmFrozenReplicaDisks matches the disks vSphere reports for this round's
// snapshot with the VM's disks read just before the snapshot was taken.
//
// vSphere can describe the snapshot's disk as a delta on top of the base
// disk even though the VM had no snapshot: a quiesced Windows snapshot keeps
// a short-lived delta that VSS writes to while the guest is frozen. The base
// disk the VM ran on before the snapshot stopped changing when the snapshot
// was taken, so that base is what is copied, with the change ID it had
// before the snapshot: changed block tracking then reports anything written
// after it (including the quiesce delta once it is merged back) to the next
// round. A chain that does not end in the VM's own base disk is refused.
func vmFrozenReplicaDisks(frozenDevices []types.BaseVirtualDevice, before []vmReplicaDisk, log func(string)) ([]vmReplicaDisk, error) {
	return vmFrozenReplicaDisksWith(frozenDevices, before, false, log)
}

func vmFrozenReplicaDisksWith(frozenDevices []types.BaseVirtualDevice, before []vmReplicaDisk, leavePhysical bool, log func(string)) ([]vmReplicaDisk, error) {
	frozen, err := vmReplicaDiskListWith(frozenDevices, leavePhysical)
	if err != nil {
		return nil, err
	}
	byKey := map[int32]vmReplicaDisk{}
	for _, disk := range before {
		byKey[disk.key] = disk
	}
	for index, disk := range frozen {
		if len(disk.chain) == 0 {
			continue
		}
		base, known := byKey[disk.key]
		root := disk.chain[len(disk.chain)-1]
		if !known || len(base.chain) > 0 || !strings.EqualFold(root, base.file) {
			return nil, fmt.Errorf("%s: the replication snapshot shows %s on top of %s, which does not end in the disk the VM ran on (%s). %s", disk.label, disk.file, strings.Join(disk.chain, " on top of "), base.file, vmConsolidateHint)
		}
		if log != nil {
			log(fmt.Sprintf("%s: vSphere keeps a short-lived delta (%s) for this snapshot; copying the base disk %s, which stopped changing when the snapshot was taken.", disk.label, disk.file, base.file))
		}
		disk.file, disk.changeID, disk.chain = base.file, base.changeID, nil
		if disk.capacity == 0 {
			disk.capacity = base.capacity
		}
		frozen[index] = disk
	}
	return frozen, nil
}

func vmFindSnapshots(tree []types.VirtualMachineSnapshotTree, ours *[]types.ManagedObjectReference) (others int) {
	for _, node := range tree {
		if node.Name == vmReplicaSnapshotName {
			*ours = append(*ours, node.Snapshot)
		} else {
			others++
		}
		others += vmFindSnapshots(node.ChildSnapshotList, ours)
	}
	return others
}

func vmReplicaRecord(folder string, machine mo.VirtualMachine, action string) error {
	return vmReplicaRecordAs(folder, machine, action, "replication")
}

// vmReplicaRecordAs writes the record under its own suffix, so two records
// written in the same second do not replace each other. Image-backed drives
// are listed so an ejected ISO can be put back by hand.
func vmReplicaRecordAs(folder string, machine mo.VirtualMachine, action, suffix string) error {
	if folder == "" {
		return nil
	}
	if err := os.MkdirAll(folder, 0700); err != nil {
		return err
	}
	record := map[string]interface{}{
		"vm":                    machine.Name,
		"action":                action,
		"time":                  time.Now().UTC(),
		"powerState":            machine.Runtime.PowerState,
		"changeTrackingEnabled": machine.Config.ChangeTrackingEnabled != nil && *machine.Config.ChangeTrackingEnabled,
	}
	if images := vmImageMedia(machine.Config.Hardware.Device); len(images) > 0 {
		media := []map[string]interface{}{}
		for _, image := range images {
			media = append(media, map[string]interface{}{"drive": image.Label, "file": image.File, "connected": image.Connected})
		}
		record["media"] = media
	}
	raw, _ := json.MarshalIndent(record, "", "  ")
	name := filepath.Join(folder, vmUnsafeFileName.ReplaceAllString(machine.Name, "-")+"-"+time.Now().UTC().Format("20060102-150405")+"-"+suffix+".json")
	return os.WriteFile(name, raw, 0600)
}

// vmReplicateRound runs one replication round for a VM.
func vmReplicateRound(ctx context.Context, client *vim25.Client, ref types.ManagedObjectReference, options vmReplicaOptions) (*vmReplicaResult, error) {
	if options.Space == nil {
		return vmReplicateRoundGuarded(ctx, client, ref, options)
	}
	read := func(ctx context.Context) ([]pgVolume, error) {
		var power mo.VirtualMachine
		if err := property.DefaultCollector(client).RetrieveOne(ctx, ref, []string{"runtime.powerState"}, &power); err != nil {
			return nil, err
		}
		volumes := []pgVolume{}
		if power.Runtime.PowerState != types.VirtualMachinePowerStatePoweredOff {
			// A powered-off VM writes nothing, so its snapshot does not grow.
			stores, err := vmSnapshotVolumes(ctx, client, ref)
			if err != nil {
				return nil, err
			}
			volumes = stores
		}
		if options.TargetVolume != nil {
			if target, ok := options.TargetVolume(); ok {
				volumes = append(volumes, target)
			}
		}
		return volumes, nil
	}
	volumes, err := read(ctx)
	if err != nil {
		return nil, fmt.Errorf("could not read the free space of the VM's datastores: %w", err)
	}
	claim, err := options.Space.Admit(options.SpaceOwner, volumes)
	if err != nil {
		return nil, err
	}
	defer claim.Release()
	guarded, cancel := context.WithCancel(ctx)
	defer cancel()
	claim.Watch(guarded, cancel, read, options.Log)
	result, err := vmReplicateRoundGuarded(guarded, client, ref, options)
	return result, claim.Wrap(err)
}

// vmReplicateRoundGuarded is the round itself, once the production guard (if
// any) has let it start.
func vmReplicateRoundGuarded(ctx context.Context, client *vim25.Client, ref types.ManagedObjectReference, options vmReplicaOptions) (*vmReplicaResult, error) {
	log := options.Log
	if log == nil {
		log = func(string) {}
	}
	if options.pointAt.IsZero() {
		options.pointAt = time.Now().UTC()
	}
	if options.Folder == "" && options.NewSink == nil {
		return nil, errors.New("choose a folder for the copied disks")
	}
	collector := property.DefaultCollector(client)
	var machine mo.VirtualMachine
	if err := collector.RetrieveOne(ctx, ref, []string{"name", "config", "runtime.powerState", "runtime.host", "runtime.consolidationNeeded", "snapshot"}, &machine); err != nil {
		return nil, err
	}
	if machine.Config == nil {
		return nil, errors.New("vSphere did not return this VM's configuration")
	}
	// When change tracking cannot be trusted this round, every disk is read
	// in full (rolecut.go): the cutover of a SQL Server or domain controller,
	// a round after a failed one, a VM vSphere says needs consolidation, and
	// a disk whose last copy is older than its host's last start.
	fullWhy := options.FullReadWhy
	if fullWhy == "" {
		fullWhy = vmFullReadFrom(ctx)
	}
	if fullWhy == "" && vmResetCBTFrom(ctx) {
		fullWhy = rcUntrustedReset
	}
	if fullWhy == "" && machine.Runtime.ConsolidationNeeded != nil && *machine.Runtime.ConsolidationNeeded {
		fullWhy = "vSphere says this VM's disks need consolidation, which can leave changed block tracking incomplete, so every block is read"
	}
	hostName, hostBoot := "", time.Time{}
	if machine.Runtime.Host != nil {
		var host mo.HostSystem
		if err := collector.RetrieveOne(ctx, *machine.Runtime.Host, []string{"name", "runtime.bootTime"}, &host); err == nil {
			hostName = host.Name
			if host.Runtime.BootTime != nil {
				hostBoot = *host.Runtime.BootTime
			}
		}
	}
	result := &vmReplicaResult{VM: machine.Name, PowerState: string(machine.Runtime.PowerState), Started: time.Now().UTC()}
	if machine.Config.Template {
		return nil, errors.New("templates are not replicated")
	}
	if _, err := vmReplicaDiskListWith(machine.Config.Hardware.Device, options.LeavePhysicalRDM); err != nil {
		return nil, err
	}
	vmObject := object.NewVirtualMachine(client, ref)
	stage := options.Stage
	if stage == nil {
		stage = func(string, string) {}
	}

	var leftovers []types.ManagedObjectReference
	if machine.Snapshot != nil {
		if others := vmFindSnapshots(machine.Snapshot.RootSnapshotList, &leftovers); others > 0 {
			return nil, fmt.Errorf("%s has %d snapshot(s) not made by this application; remove them with Prepare source first so the copy is the VM's current state", machine.Name, others)
		}
	}
	if len(leftovers) > 0 {
		if err := vmReplicaRecord(options.RecordFolder, machine, "remove a replication snapshot left by an earlier round"); err != nil {
			return nil, err
		}
		for _, snapshot := range leftovers {
			log("Removing the replication snapshot left by an earlier round.")
			if err := vmRemoveReplicaSnapshot(ctx, client, snapshot); err != nil {
				return nil, err
			}
		}
	}

	// Our own leftover snapshot is gone now, so a disk that still runs on a
	// delta has a chain vSphere lists no snapshot for.
	if len(leftovers) > 0 {
		if err := collector.RetrieveOne(ctx, ref, []string{"name", "config", "runtime.powerState", "snapshot"}, &machine); err != nil {
			return nil, err
		}
	}
	if _, err := vmReplicaDisksWith(machine.Config.Hardware.Device, options.LeavePhysicalRDM); err != nil {
		return nil, err
	}

	images := vmImageMedia(machine.Config.Hardware.Device)
	if len(images) > 0 && options.EjectMedia {
		if err := vmReplicaRecordAs(options.RecordFolder, machine, "set CD/DVD and floppy drives that name an image file to a client device", "media"); err != nil {
			return nil, err
		}
		log("Setting " + vmMediaNames(images) + " to a client device, not connected, so vSphere can export the snapshot.")
		spec, _ := vmEjectMediaSpec(machine.Config.Hardware.Device)
		ejectCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
		task, err := vmObject.Reconfigure(ejectCtx, spec)
		if err == nil {
			err = task.Wait(ejectCtx)
		}
		cancel()
		if err != nil {
			return nil, fmt.Errorf("could not eject %s: %w. If vSphere shows a question on the VM's console (the guest locked the CD-ROM door), answer it there and copy again", vmMediaNames(images), err)
		}
		for _, image := range images {
			result.EjectedMedia = append(result.EjectedMedia, image.Label+" ("+image.File+")")
		}
		if err := collector.RetrieveOne(ctx, ref, []string{"name", "config", "runtime.powerState", "snapshot"}, &machine); err != nil {
			return nil, err
		}
		images = nil
	}

	cbt := machine.Config.ChangeTrackingEnabled != nil && *machine.Config.ChangeTrackingEnabled
	if !cbt && options.EnableCBT {
		if err := vmReplicaRecord(options.RecordFolder, machine, "turn on changed block tracking"); err != nil {
			return nil, err
		}
		log("Turning on changed block tracking.")
		task, err := vmObject.Reconfigure(ctx, types.VirtualMachineConfigSpec{ChangeTrackingEnabled: types.NewBool(true)})
		if err == nil {
			err = task.Wait(ctx)
		}
		if err != nil {
			return nil, fmt.Errorf("could not turn on changed block tracking: %w", err)
		}
		cbt, result.EnabledCBT = true, true
	}
	if cbt && vmResetCBTFrom(ctx) {
		if err := vmResetChangeTracking(ctx, vmObject, machine, options.RecordFolder, log); err != nil {
			return nil, err
		}
		result.ResetCBT = true
	}

	// The disks as they are just before the snapshot (with the change IDs
	// tracking has now): the base each snapshot disk must end in.
	var current mo.VirtualMachine
	if err := collector.RetrieveOne(ctx, ref, []string{"config.hardware.device"}, &current); err != nil {
		return nil, err
	}
	if current.Config == nil {
		return nil, errors.New("vSphere did not return this VM's configuration")
	}
	before, err := vmReplicaDisksWith(current.Config.Hardware.Device, options.LeavePhysicalRDM)
	if err != nil {
		return nil, err
	}

	if err := vmReplicaRecord(options.RecordFolder, machine, "create and remove the replication snapshot"); err != nil {
		return nil, err
	}
	stage("snapshot", "")
	log("Taking the replication snapshot.")
	task, err := vmObject.CreateSnapshot(ctx, vmReplicaSnapshotName, "Taken while copying this VM's disks; removed when the copy round ends.", false, options.Quiesce && machine.Runtime.PowerState == types.VirtualMachinePowerStatePoweredOn)
	if err != nil {
		return nil, err
	}
	info, err := vmTaskResultProgress(ctx, task, vmStagePercent(stage, "snapshot"))
	if err != nil {
		return nil, fmt.Errorf("could not take the replication snapshot: %w", err)
	}
	snapshot, ok := info.Result.(types.ManagedObjectReference)
	if !ok {
		return nil, errors.New("vSphere did not return the new snapshot")
	}
	defer func() {
		// Always remove our snapshot, even when the copy failed or was
		// stopped, with a context that the stop does not cancel.
		cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		stage("cleanup", "")
		log("Removing the replication snapshot.")
		removeErr := vmRemoveReplicaSnapshotProgress(cleanup, client, snapshot, vmStagePercent(stage, "cleanup"))
		if removeErr != nil {
			log("Could not remove the replication snapshot: " + removeErr.Error() + ". Remove \"" + vmReplicaSnapshotName + "\" in vSphere.")
		}
		// Read the VM again: the snapshot must be gone and no disk may be
		// left running on a delta (vmware_cleanupcheck.go).
		problem, checkErr := vmCheckAfterCleanup(cleanup, collector, ref, removeErr)
		switch {
		case checkErr != nil:
			log("Could not read the VM again after removing the replication snapshot: " + checkErr.Error() + ".")
		case problem != "":
			log("Needs attention: " + problem)
		}
		if report := vmCleanupReportFrom(ctx); report != nil && checkErr == nil {
			report(problem)
		}
	}()

	var frozen mo.VirtualMachineSnapshot
	if err := collector.RetrieveOne(ctx, snapshot, []string{"config"}, &frozen); err != nil {
		return nil, err
	}
	disks, err := vmFrozenReplicaDisksWith(frozen.Config.Hardware.Device, before, options.LeavePhysicalRDM, log)
	if err != nil {
		return nil, err
	}
	if options.NewSink == nil {
		if err := os.MkdirAll(options.Folder, 0700); err != nil {
			return nil, err
		}
	}
	// Disks are read through the datastore (/folder), which allows ranged
	// reads. A host that refuses a disk the running VM holds open gets the
	// snapshot read through vSphere's export of it instead (vmware_export.go).
	// The export is ended here, before the deferred snapshot removal above.
	var export vmSnapshotExport
	roundOK := false
	defer func() {
		if export != nil {
			export.End(roundOK)
		}
	}()
	var vddk vddkSession
	vddkFailed := options.VDDK == nil || options.VDDKFolder == ""
	// vddkWhy is why VDDK did not read a disk this round ("" when it was
	// not set up), for the error of a VM nothing else can read.
	vddkWhy := ""
	if options.VDDKFolder != "" && options.VDDK == nil {
		vddkWhy = "VDDK could not connect"
	}
	homeEncrypted := machine.Config != nil && machine.Config.KeyId != nil
	defer func() {
		if vddk != nil {
			vddk.Close()
		}
	}()
	// readVia is how openSource opened the last disk (vmReplicaDiskResult.Read).
	readVia := ""
	openSource := func(disk vmReplicaDisk) (vmCopySource, error) {
		readVia = ""
		if !vddkFailed {
			if vddk == nil {
				params := *options.VDDK
				params.VMRef, params.Snapshot = ref.Value, snapshot.Value
				opened, err := vddkOpenSession(ctx, options.VDDKFolder, params)
				if err != nil {
					vddkFailed, vddkWhy = true, err.Error()
					log(fmt.Sprintf("VDDK could not connect to this round's snapshot (%v); reading the disks without it.", err))
				} else {
					vddk = opened
				}
			}
			if vddk != nil {
				opened, err := vddk.Open(disk.file)
				if err == nil {
					log(fmt.Sprintf("%s: reading %s through VDDK (%s), only the blocks this round needs.", disk.label, disk.file, opened.Transport()))
					readVia = "vddk"
					return newVDDKSource(disk.file, opened), nil
				}
				vddkWhy = err.Error()
				log(fmt.Sprintf("%s: VDDK could not open %s (%v); reading it without VDDK.", disk.label, disk.file, err))
			}
		}
		if export == nil {
			var err error
			if disk.rdm == "" {
				source, folderErr := openDatastoreVMDK(ctx, client, options.Datacenter, disk.file)
				if folderErr == nil {
					readVia = "datastore"
					return source, nil
				}
				if !vmFolderRefused(folderErr) {
					return nil, folderErr
				}
				err = folderErr
				log(fmt.Sprintf("%s: the datastore would not open %s while the VM runs (%v); reading this round's snapshot through vSphere's export instead. The export streams all of the disk's used data, so only changed chunks are written but every used block is read; a VDDK folder chosen in Help > Settings reads only changed blocks.", disk.label, disk.file, err))
			} else {
				err = fmt.Errorf("%s is a virtual-mode raw device mapping, whose LUN the datastore cannot serve", disk.file)
				log(fmt.Sprintf("%s: %s is a virtual-mode raw device mapping; its LUN is read from this round's snapshot through vSphere's export and written as a VHDX. The export streams all of the disk's used data; a VDDK folder chosen in Help > Settings reads only changed blocks.", disk.label, disk.file))
			}
			total := int64(0)
			for _, item := range disks {
				total += item.capacity
			}
			opened, exportErr := vmOpenSnapshotExport(ctx, client, snapshot, total, log)
			if exportErr != nil {
				log(fmt.Sprintf("%s: vSphere's export failed too: %v", disk.label, exportErr))
				if homeEncrypted {
					return nil, vmEncryptedHomeError(options.VDDKFolder != "", vddkWhy)
				}
				if len(images) > 0 {
					return nil, fmt.Errorf("%w; reading the snapshot through vSphere's export also failed: %v. The VM's %s names an image file, and vSphere's export fails when that file no longer exists. %s", err, exportErr, vmMediaNames(images), vmEjectMediaHint)
				}
				return nil, fmt.Errorf("%w; reading the snapshot through vSphere's export also failed: %v", err, exportErr)
			}
			export = opened
		}
		readVia = "export"
		return openExportedDisk(ctx, export, disk, len(disks))
	}
	for index, disk := range disks {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		stage("copy", fmt.Sprintf("%s (%d of %d)", disk.label, index+1, len(disks)))
		target := filepath.Join(options.Folder, vmReplicaFileName(machine.Name, index))
		item := vmReplicaDiskResult{Label: disk.label, Source: disk.file, Target: target, ChangeID: disk.changeID}
		copyOptions := vmCopyOptions{Verify: options.Verify, ChangeID: disk.changeID, PointAt: options.pointAt}
		if options.Progress != nil {
			label := disk.label
			copyOptions.Progress = func(p vmCopyProgress) { options.Progress(label, p) }
		}
		var sink vmCopySink
		var source vmCopySource
		previous, stateErr := (*vmCopyState)(nil), error(nil)
		if options.NewSink != nil {
			// Open the source and the sink first: the sink's record (on the
			// receiver) says which kind of round this disk needs.
			if source, err = openSource(disk); err != nil {
				return nil, fmt.Errorf("%s: %w", disk.label, err)
			}
			base, label, err := options.NewSink(index, disk.capacity)
			if err != nil {
				source.Close()
				return nil, fmt.Errorf("%s: %w", disk.label, err)
			}
			state, resumed, err := base.Open(source.Describe(), source.Size(), vmCopyChunkSize)
			if err != nil {
				source.Close()
				base.Close()
				return nil, fmt.Errorf("%s: %w", disk.label, err)
			}
			sink, item.Target = &vmOpenedSink{vmCopySink: base, state: state, resumed: resumed}, label
			previous, stateErr = state, nil
			if !resumed {
				stateErr = os.ErrNotExist
			}
		} else {
			previous, stateErr = loadVMCopyState(target)
		}
		forced := fullWhy
		if forced == "" && stateErr == nil && previous != nil {
			forced = vmHostRestartWhy(hostName, hostBoot, previous.Updated)
		}
		if forced != "" && stateErr == nil && previous != nil {
			item.Mode, copyOptions.Ranges, copyOptions.ZeroOutside, item.Why = "full", nil, false, forced
			item.FullRead = true
			log(disk.label + ": reading the whole disk because " + forced + ".")
		} else {
			item.Mode, copyOptions.Ranges, copyOptions.ZeroOutside, item.Why = vmReplicaPlanDisk(disk, cbt, previous, stateErr, func(changeID string) ([]vmCopyRange, error) {
				return vmChangedRanges(ctx, client, ref, snapshot, disk.key, disk.capacity, changeID)
			}, log)
		}
		if copyOptions.Ranges != nil {
			for _, r := range copyOptions.Ranges {
				item.Tracked += r.Length
			}
		}
		log(fmt.Sprintf("%s: %s copy of %s to %s.", disk.label, item.Mode, disk.file, item.Target))
		if source == nil {
			if source, err = openSource(disk); err != nil {
				return nil, fmt.Errorf("%s: %w", disk.label, err)
			}
			sink = &vmLocalSink{target: target, points: options.Points}
		}
		item.Read = readVia
		if readVia == "export" && item.Mode != "full" && item.Why == "" {
			item.Why = vmExportReadsAllWhy
		}
		if source.Size() != disk.capacity {
			source.Close()
			sink.Close()
			return nil, fmt.Errorf("%s: the VMDK is %d bytes but vSphere reports %d", disk.label, source.Size(), disk.capacity)
		}
		copied, err := vmCopyTo(ctx, vmThrottleSource(ctx, source, options.Throttle), sink, copyOptions)
		source.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", disk.label, err)
		}
		item.BytesRead, item.BytesWritten, item.Changed, item.Verified = copied.Progress.BytesRead, copied.Progress.BytesWritten, copied.Progress.Changed, copied.State.Verified
		result.Disks = append(result.Disks, item)
	}
	result.Finished = time.Now().UTC()
	roundOK = true
	return result, nil
}

func vmRemoveReplicaSnapshot(ctx context.Context, client *vim25.Client, snapshot types.ManagedObjectReference) error {
	return vmRemoveReplicaSnapshotProgress(ctx, client, snapshot, nil)
}

// vmRemoveReplicaSnapshotProgress removes our snapshot and reports
// vSphere's percentage of the removal (consolidating a large delta can take
// a long time after a busy round).
func vmRemoveReplicaSnapshotProgress(ctx context.Context, client *vim25.Client, snapshot types.ManagedObjectReference, report func(int)) error {
	consolidate := true
	response, err := methods.RemoveSnapshot_Task(ctx, client, &types.RemoveSnapshot_Task{This: snapshot, RemoveChildren: false, Consolidate: &consolidate})
	if err != nil {
		return err
	}
	return vmRunTaskProgress(ctx, object.NewTask(client, response.Returnval), nil, report)
}

// vmStagePercent turns vSphere's percentage of a round's snapshot task into
// that stage's detail, so the Move progress panel shows it live.
func vmStagePercent(stage func(string, string), key string) func(int) {
	if stage == nil {
		return nil
	}
	return func(percent int) { stage(key, vmStagePercentText(percent)) }
}

// vmSnapshotVolumes reads the datastores a VM's snapshot grows on (those of
// its disks and its home folder) with their free space now and the size of
// the VM's disks on each (prodguard.go).
func vmSnapshotVolumes(ctx context.Context, client *vim25.Client, ref types.ManagedObjectReference) ([]pgVolume, error) {
	collector := property.DefaultCollector(client)
	var machine mo.VirtualMachine
	if err := collector.RetrieveOne(ctx, ref, []string{"datastore", "config.hardware.device", "config.files"}, &machine); err != nil {
		return nil, err
	}
	if len(machine.Datastore) == 0 {
		return nil, nil
	}
	var stores []mo.Datastore
	if err := collector.Retrieve(ctx, machine.Datastore, []string{"name", "summary"}, &stores); err != nil {
		return nil, err
	}
	bytes := map[string]int64{}
	if machine.Config != nil {
		for _, device := range machine.Config.Hardware.Device {
			disk, ok := device.(*types.VirtualDisk)
			if !ok {
				continue
			}
			if backing, ok := disk.Backing.(types.BaseVirtualDeviceFileBackingInfo); ok {
				if name := vmDatastoreOfPath(backing.GetVirtualDeviceFileBackingInfo().FileName); name != "" {
					bytes[name] += disk.CapacityInBytes
				}
			}
		}
	}
	volumes := []pgVolume{}
	for _, store := range stores {
		volumes = append(volumes, pgVolume{Key: "datastore:" + store.Self.Value, Label: store.Name, Free: store.Summary.FreeSpace, Capacity: store.Summary.Capacity, VMBytes: bytes[store.Name]})
	}
	sort.Slice(volumes, func(i, j int) bool { return volumes[i].Label < volumes[j].Label })
	return volumes, nil
}

// vmDatastoreOfPath is the datastore name of "[name] folder/file.vmdk".
func vmDatastoreOfPath(path string) string {
	if !strings.HasPrefix(path, "[") {
		return ""
	}
	if end := strings.Index(path, "]"); end > 1 {
		return path[1:end]
	}
	return ""
}

// vmExportReadsAllWhy is the Why of a changed-block round read through
// vSphere's export: the changes were found, but the export streams every
// used block to reach them.
const vmExportReadsAllWhy = "vSphere's export streams all of the disk's used data whatever the round needs, so only the changed blocks were copied but the whole used disk was read from the host; a working VDDK folder (Help > Settings) reads only the changes"

// vmReplicaPlanDisk decides how a round reads one disk: "changed" (only the
// areas changed since the copy's change ID), "seed" (only the allocated
// areas, plus chunks that held data in the copy) or "full" (every block),
// with why when the disk is read in full or more than its changes. The
// copy's change ID is kept while a later round runs, so a round that
// stopped part way is followed by one that reads everything changed since
// the last whole copy, which includes whatever the stopped round wrote.
func vmReplicaPlanDisk(disk vmReplicaDisk, cbt bool, previous *vmCopyState, stateErr error, changed func(changeID string) ([]vmCopyRange, error), log func(string)) (mode string, ranges []vmCopyRange, zeroOutside bool, why string) {
	switch {
	case !cbt:
		why = "changed block tracking is off for this VM; let the copy turn it on (Turn on changed block tracking) or turn it on in vSphere, and later rounds read only changes"
		log(disk.label + ": reading the whole disk because " + why + ".")
		return "full", nil, false, why
	case disk.changeID == "":
		why = "vSphere gave no change ID for this disk (tracking was just turned on, or the disk cannot be tracked); the next round reads only changes once it has one"
		log(disk.label + ": reading the whole disk because " + why + ".")
		return "full", nil, false, why
	case stateErr != nil || previous == nil:
		areas, err := changed("*")
		if err != nil {
			why = "vSphere could not list the disk's allocated areas (" + err.Error() + ")"
			log(disk.label + ": reading the whole disk because " + why + ".")
			return "full", nil, false, why
		}
		return "seed", vmReplicaNonNil(areas), true, ""
	case previous.Source != disk.file:
		why = "the copy was made from " + previous.Source + " and the disk is now " + disk.file + " (moved or renamed), so it is read in full once"
		log(disk.label + ": reading the whole disk because " + why + ".")
		return "full", nil, false, why
	case previous.ChangeID != "":
		areas, err := changed(previous.ChangeID)
		if err != nil {
			why = "changed block tracking could not answer (" + err.Error() + "); this usually means vSphere reset tracking (a storage move, a restore, or tracking turned off and on), so the disk is read in full once"
			log(disk.label + ": reading the whole disk because " + why + ".")
			return "full", nil, false, why
		}
		if !previous.Complete {
			log(disk.label + ": the last round stopped part way; reading everything changed since the last whole copy.")
		}
		return "changed", vmReplicaNonNil(areas), false, ""
	default:
		// A record with no change ID: a seed that stopped part way, or a
		// copy made while tracking was off. Read the allocated areas and
		// every chunk that held data in the copy, so data removed since then
		// is cleared there too.
		areas, err := changed("*")
		if err != nil {
			why = "vSphere could not list the disk's allocated areas (" + err.Error() + ")"
			log(disk.label + ": reading the whole disk because " + why + ".")
			return "full", nil, false, why
		}
		all := append([]vmCopyRange(nil), areas...)
		for i, hash := range previous.Hashes {
			if hash != "" && hash != vmCopyZeroHash {
				all = append(all, vmCopyRange{Start: int64(i) * previous.ChunkSize, Length: vmChunkLength(previous, i)})
			}
		}
		why = "the copy has no change ID yet (its first copy stopped part way, or it was made while tracking was off), so this round reads all used data once; later rounds read only changes"
		log(disk.label + ": " + why + ".")
		return "seed", vmReplicaNonNil(vmMergeRanges(all)), true, why
	}
}

func vmReplicaNonNil(ranges []vmCopyRange) []vmCopyRange {
	if ranges == nil {
		return []vmCopyRange{}
	}
	return ranges
}
