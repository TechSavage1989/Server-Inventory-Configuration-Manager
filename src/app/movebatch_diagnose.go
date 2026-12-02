package main

// Diagnose start problem (2026-12-02, owner: "make sure the app has built in
// testing, troubleshooting, resolution ... intuitive and clean and simple",
// after DESK2107VM1's cutover VM stopped at Automatic Repair with
// INACCESSIBLE_BOOT_DEVICE and every step of finding out why was PowerShell
// typed by hand: mount the disk (offline by policy on a cluster host, read
// only, no drive letter), read Startup Repair's log, the storage drivers and
// the disk class filters from a copy of the SYSTEM hive, compare file times,
// build a plain VM on a child disk of the copy, compare BIOS IDs).
//
// Diagnose (read only) reads the new VM where the plan created it: its
// state, heartbeat and uptime, firmware, TPM, BIOS UUID and serial,
// checkpoints, disks and adapters. With the VM off it also mounts the disk
// the VM boots from read only (the .avhdx when it runs on a checkpoint, so
// what Automatic Repair wrote is read before anything is applied), through
// an access path under %TEMP% (never a drive letter), and reads Startup
// Repair's root causes, hibernation, crash dumps, the times Windows last
// wrote its registry and event log, and from a temporary copy of the SYSTEM
// hive (loaded under its own key and always unloaded) the start type and
// file of every boot storage driver and every disk, volume and storage
// adapter class filter. The disk is always dismounted.
//
// Boot test makes NAME-BOOTTEST on differencing children of the copies
// (never the copies themselves): no network, its own BIOS ID, no TPM, no
// checkpoint, exactly the plain VM that settled tonight's question. It
// watches for Windows' heartbeat for up to mbBootTestWait, then always
// removes the VM by its ID and name and its child disks (mbEndTestScript).
//
// mbDiagJudge turns the facts into one headline and findings, each with the
// evidence and, where the application can do it, a fix: turn off a VM whose
// Windows is not running (needed to read its disk), give the new VM its own
// hardware ID (BIOS UUID and serial, in place while it is off), or the
// existing Roll back. A third-party filter that loads is noted, never blamed
// by itself (removing Acronis fltsrv did not help DESK2107VM1).

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"
)

// mbDiagFacts is what the host says about the new VM.
type mbDiagFacts struct {
	Found         bool     `json:"found"`
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	State         string   `json:"state"`
	Heartbeat     string   `json:"heartbeat"`
	UptimeSeconds int64    `json:"uptimeSeconds"`
	Generation    int      `json:"generation"`
	SecureBoot    bool     `json:"secureBoot"`
	Template      string   `json:"template"`
	TPM           bool     `json:"tpm"`
	Processors    int      `json:"processors"`
	MemoryMB      int64    `json:"memoryMB"`
	BIOSGUID      string   `json:"biosGuid"`
	BIOSSerial    string   `json:"biosSerial"`
	Checkpoints   []string `json:"checkpoints"`
	Clustered     bool     `json:"clustered"`
	Disks         []struct {
		Path       string `json:"path"`
		Controller string `json:"controller"`
		Number     int    `json:"number"`
		Location   int    `json:"location"`
	} `json:"disks"`
	NICs []struct {
		Name    string `json:"name"`
		MAC     string `json:"mac"`
		Dynamic bool   `json:"dynamic"`
		Switch  string `json:"switch"`
	} `json:"nics"`
	// Elsewhere is the cluster node that owns the VM's role when this host
	// does not have it.
	Elsewhere string      `json:"elsewhere"`
	Host      string      `json:"host"`
	Disk      *mbDiagDisk `json:"disk"`
	Error     string      `json:"error"`
}

// mbDiagDisk is what the VM's boot disk holds, read while it is off.
type mbDiagDisk struct {
	Path string `json:"path"`
	// Skipped says why the disk was not read ("" when it was).
	Skipped    string                   `json:"skipped"`
	Windows    bool                     `json:"windows"`
	Hiberfil   *mbDiagFile              `json:"hiberfil"`
	System     *mbDiagFile              `json:"system"`
	Software   *mbDiagFile              `json:"software"`
	EventLog   *mbDiagFile              `json:"eventLog"`
	SrtTrail   *mbDiagFile              `json:"srtTrail"`
	SrtCauses  []string                 `json:"srtCauses"`
	SrtNoCause bool                     `json:"srtNoCause"`
	Dumps      int                      `json:"dumps"`
	DumpTime   string                   `json:"dumpTime"`
	ControlSet string                   `json:"controlSet"`
	Drivers    map[string]mbDiagDriver  `json:"drivers"`
	Filters    map[string]mbDiagFilters `json:"filters"`
	Error      string                   `json:"error"`
}

type mbDiagFile struct {
	Time   string `json:"time"`
	Length int64  `json:"length"`
}

type mbDiagDriver struct {
	// Start is the service's Start value, -1 when the service is missing.
	Start int    `json:"start"`
	File  string `json:"file"`
	// FileExists is false when the driver's file is not on the disk.
	FileExists bool `json:"fileExists"`
}

type mbDiagFilters struct {
	Upper []string `json:"upper"`
	Lower []string `json:"lower"`
}

// mbBootTest is a plain VM made on children of the copies to see whether
// the copy itself starts.
type mbBootTest struct {
	Name     string    `json:"name"`
	VMID     string    `json:"vmId,omitempty"`
	Node     string    `json:"node,omitempty"`
	Folder   string    `json:"folder"`
	Copies   []string  `json:"copies"`
	Children []string  `json:"children"`
	Started  time.Time `json:"started"`
	// Result is booted, failed (no heartbeat in time) or error; "" while it
	// runs.
	Result    string    `json:"result,omitempty"`
	Heartbeat string    `json:"heartbeat,omitempty"`
	Ended     time.Time `json:"ended,omitempty"`
	// Removed is true once the test VM and its child disks are gone.
	Removed bool   `json:"removed,omitempty"`
	Error   string `json:"error,omitempty"`
}

// mbDiagFinding is one line of a diagnosis.
type mbDiagFinding struct {
	Code string `json:"code"`
	// Level is fail, warn, ok or info.
	Level    string `json:"level"`
	Say      string `json:"say"`
	Evidence string `json:"evidence,omitempty"`
	// Fix names a button of the diagnosis box: turnOff, bootTest,
	// newIdentity, rollback, endBootTest.
	Fix      string `json:"fix,omitempty"`
	FixLabel string `json:"fixLabel,omitempty"`
}

// mbDiag is a VM's latest diagnosis, kept on the plan VM.
type mbDiag struct {
	At time.Time `json:"at"`
	// Step is what runs now: read, disk, turnoff, boottest, watch,
	// cleanup, identity; "" when nothing runs.
	Step     string          `json:"step,omitempty"`
	Started  time.Time       `json:"started,omitempty"`
	Facts    *mbDiagFacts    `json:"facts,omitempty"`
	BootTest *mbBootTest     `json:"bootTest,omitempty"`
	Headline string          `json:"headline,omitempty"`
	Level    string          `json:"level,omitempty"`
	Findings []mbDiagFinding `json:"findings,omitempty"`
	// Identity is set once the new VM was given its own hardware ID.
	Identity string `json:"identity,omitempty"`
	Error    string `json:"error,omitempty"`
}

const (
	mbDiagStepRead     = "read"
	mbDiagStepTurnOff  = "turnoff"
	mbDiagStepBoot     = "boottest"
	mbDiagStepWatch    = "watch"
	mbDiagStepCleanup  = "cleanup"
	mbDiagStepIdentity = "identity"

	// mbBootTestWait is how long the boot test waits for Windows.
	mbBootTestWait = 10 * time.Minute
	// mbDiagStartGrace is how long a running VM may go without a heartbeat
	// before it counts as not starting.
	mbDiagStartGrace = 3 * time.Minute
	mbDiagPrefix     = "SIMM-DIAG "
)

// mbDiagTarget runs a diagnosis on the Hyper-V host.
type mbDiagTarget interface {
	DiagRead(ctx context.Context, plan *mbPlan, vm *mbVM, id string, readDisk bool) (mbDiagFacts, error)
	DiagTurnOff(ctx context.Context, plan *mbPlan, vm *mbVM, id string) error
	BootTestStart(ctx context.Context, plan *mbPlan, vm *mbVM, log func(string)) (*mbBootTest, error)
	BootTestState(ctx context.Context, plan *mbPlan, bt *mbBootTest) (state, heartbeat string, err error)
	BootTestEnd(ctx context.Context, plan *mbPlan, bt *mbBootTest, log func(string)) error
	DiagNewIdentity(ctx context.Context, plan *mbPlan, vm *mbVM, id, guid, serial string) ([]string, error)
}

// mbDiagBusy is true while a diagnosis step runs.
func mbDiagBusy(vm *mbVM) bool { return vm.Diag != nil && vm.Diag.Step != "" }

// mbBootTestHolds is true while a boot test VM may exist on the copies: no
// sync, cutover or Migrate again may write to them meanwhile.
func mbBootTestHolds(vm *mbVM) bool {
	return vm.Diag != nil && vm.Diag.BootTest != nil && !vm.Diag.BootTest.Removed
}

// mbDiagVMID is the Hyper-V VM a diagnosis reads: the cut-over VM, or the
// VM a failed cutover made.
func mbDiagVMID(vm *mbVM) string {
	if vm.HyperVID != "" {
		return vm.HyperVID
	}
	if vm.Leftover != nil && vm.Leftover.Ours {
		return vm.Leftover.ID
	}
	if rb := vm.RolledBack; rb != nil && rb.Deleted.IsZero() {
		return rb.NewID
	}
	return ""
}

// mbDiagVMName is the new VM's name on Hyper-V: as the host last showed
// it, else the name a rollback recorded, else the plan VM's.
func mbDiagVMName(vm *mbVM) string {
	if d := vm.Diag; d != nil && d.Facts != nil && d.Facts.Found && d.Facts.Name != "" {
		return d.Facts.Name
	}
	if rb := vm.RolledBack; rb != nil && rb.NewName != "" && vm.HyperVID == "" {
		return rb.NewName
	}
	return vm.Name
}

// mbDiagRefusal says why a VM cannot be diagnosed now, or "".
func mbDiagRefusal(vm *mbVM) string {
	switch {
	case mbDiagBusy(vm):
		return vm.Name + " is already being checked"
	case vm.State == mbCutting:
		return vm.Name + " is being cut over; check it when that ends"
	case mbDiagVMID(vm) == "" && !mbRolledBackHeld(vm):
		return vm.Name + " has no new Hyper-V VM yet; check it after its cutover"
	}
	return ""
}

// mbBootTestRefusal says why a boot test cannot start now, or "".
func mbBootTestRefusal(vm *mbVM, facts *mbDiagFacts) string {
	switch {
	case mbDiagBusy(vm):
		return vm.Name + " is already being checked"
	case mbBootTestHolds(vm):
		return "a boot test of " + vm.Name + " is still there; remove it first"
	case len(vm.Disks) == 0 || vm.CopyFolder == "":
		return vm.Name + " has no finished copy yet"
	case vm.State == mbCopying || vm.State == mbCutting:
		return vm.Name + " is copying; try again when the round ends"
	case vm.State == mbTesting:
		return vm.Name + " has a test VM running; end the test first"
	case vm.State != mbDone && !mbRolledBackHeld(vm):
		return "a boot test is for a VM that is cut over or rolled back; use Test before the cutover"
	case facts != nil && facts.Found && !strings.EqualFold(facts.State, "off") && mbDiagOnCopies(vm, facts):
		return "the new VM runs on the copies themselves; turn it off before a boot test so nothing writes to them under the test"
	}
	return ""
}

// mbDiagOnCopies is true when a disk of the new VM is one of the copies
// itself (no checkpoint over it).
func mbDiagOnCopies(vm *mbVM, facts *mbDiagFacts) bool {
	for _, d := range facts.Disks {
		for _, c := range vm.Disks {
			if strings.EqualFold(d.Path, c) {
				return true
			}
		}
	}
	return false
}

// mbDiagHeartbeatOK is a heartbeat that says Windows runs.
func mbDiagHeartbeatOK(hb string) bool { return strings.HasPrefix(strings.ToLower(hb), "ok") }

// mbDiagStorageDrivers are the drivers Windows on Hyper-V needs at boot to
// reach its disk, with what each does.
var mbDiagStorageDrivers = []struct{ Name, What string }{
	{"vmbus", "Hyper-V's virtual machine bus"},
	{"storvsc", "Hyper-V's SCSI disk driver"},
	{"storflt", "Hyper-V's storage filter"},
	{"vmstorfl", "Hyper-V's storage filter"},
	{"partmgr", "the partition manager"},
	{"volmgr", "the volume manager"},
	{"disk", "the disk driver"},
}

// mbDiagRequired are the storage drivers that must start at boot (0).
var mbDiagRequired = map[string]bool{"vmbus": true, "storvsc": true, "partmgr": true, "volmgr": true, "disk": true}

// mbDiagStandardFilters are class filters that come with Windows.
var mbDiagStandardFilters = map[string]bool{
	"partmgr": true, "volsnap": true, "rdyboost": true, "iorate": true, "fvevol": true, "volume": true,
	"ehstorclass": true, "storflt": true, "vmstorfl": true, "spaceport": true, "wof": true, "bitlocker": true,
	"mountmgr": true, "volmgrx": true, "rdpdr": true, "snapshot": true,
}

// mbDiagFilterOwner names a known third-party filter's product.
func mbDiagFilterOwner(name string) string {
	switch strings.ToLower(name) {
	case "fltsrv", "snapman", "file_tracker", "tdrpman", "tdrpm", "afcdp", "vidsflt":
		return "Acronis"
	case "vsepflt", "vmci", "vmhgfs", "vm3dmp":
		return "VMware Tools"
	case "stcvsm":
		return "StorageCraft"
	case "dtdrv", "repdrv":
		return "Carbonite Double-Take"
	case "vsnapvss", "veeamflt":
		return "Veeam"
	case "cbfsfilter", "cbfltfs":
		return "a backup or sync product"
	}
	return ""
}

var mbDiagClassNames = map[string]string{
	"disk": "disk", "volume": "volume", "scsiadapter": "storage adapter",
}

// mbDiagJudge turns the facts and the boot test into a headline and
// findings, most important first.
func mbDiagJudge(plan *mbPlan, vm *mbVM, d *mbDiag) {
	f := d.Facts
	var out []mbDiagFinding
	add := func(x mbDiagFinding) { out = append(out, x) }
	if f == nil {
		d.Headline, d.Level, d.Findings = "", "", nil
		return
	}
	cut := vm.CutOver
	if cut.IsZero() && vm.RolledBack != nil {
		cut = vm.RolledBack.At
	}
	if !f.Found {
		where := f.Host
		if where == "" {
			where = "the Hyper-V host"
		}
		x := mbDiagFinding{Code: "missing", Level: "info", Say: "The new VM is not on " + where + " any more."}
		if f.Elsewhere != "" {
			x.Say = "The new VM's cluster role is on " + f.Elsewhere + ", not " + where + "."
			x.Evidence = "Check it again: the next check reads " + f.Elsewhere + "."
		}
		add(x)
	} else {
		state := strings.ToLower(f.State)
		switch {
		case state == "off":
			add(mbDiagFinding{Code: "off", Level: "info", Say: "The new VM is off."})
		case mbDiagHeartbeatOK(f.Heartbeat):
			add(mbDiagFinding{Code: "running", Level: "ok", Say: "Windows is running on the new VM.",
				Evidence: "Hyper-V's heartbeat answers (" + f.Heartbeat + "), so Windows started. If something else is wrong, open the VM's console or its fix-up."})
		case f.UptimeSeconds >= int64(mbDiagStartGrace/time.Second):
			add(mbDiagFinding{Code: "nostart", Level: "fail",
				Say:      fmt.Sprintf("Windows has not started: the VM has been on for %s and Windows does not answer.", mbDiagDuration(f.UptimeSeconds)),
				Evidence: "Hyper-V's heartbeat is " + mbDiagOr(f.Heartbeat, "not answering") + ". This is how a VM at Automatic Repair, a blue screen or a boot loop looks from the host. Turning it off loses nothing, because Windows is not running, and lets its disk be read.",
				Fix:      "turnOff", FixLabel: "Turn it off and read its disk"})
		default:
			add(mbDiagFinding{Code: "starting", Level: "info", Say: fmt.Sprintf("The new VM is starting (on for %s); Windows has not answered yet.", mbDiagDuration(f.UptimeSeconds)),
				Evidence: "Check again in a minute or two."})
		}
	}
	if disk := d.Facts.Disk; disk != nil {
		mbDiagJudgeDisk(disk, cut, add)
	}
	for _, v := range vm.Volumes {
		if v.Kind == vmVolBitLocker {
			add(mbDiagFinding{Code: "bitlocker", Level: "warn", Say: "A volume of the copy is BitLocker-encrypted.",
				Evidence: "Windows asks for the recovery key when the TPM it was sealed to is gone, as it is on Hyper-V. Have the key ready, or suspend BitLocker inside Windows before the next cutover."})
			break
		}
	}
	diffs := mbDiagDifferences(plan, vm, f)
	if bt := d.BootTest; bt != nil {
		switch {
		case bt.Result == "" && !bt.Removed:
			add(mbDiagFinding{Code: "boottest-running", Level: "info", Say: "The boot test is running: a plain VM on a child disk of the copy, watched until Windows answers."})
		case bt.Result == "booted":
			x := mbDiagFinding{Code: "boottest-booted", Level: "fail",
				Say: "The copy starts as a plain VM, so a setting of the new VM stops it starting."}
			if len(diffs) > 0 {
				x.Say = "The copy starts as a plain VM, so one of the new VM's own settings stops it: " + strings.Join(diffs, ", ") + "."
			}
			x.Evidence = "The boot test VM " + bt.Name + " had no network, its own BIOS ID, no TPM and no checkpoint, and Windows answered (" + bt.Heartbeat + ")."
			if !vm.TestedAt.IsZero() {
				x.Evidence += " A test VM with the plan's TPM setting also started on " + uiWhen(vm.TestedAt) + ", so the TPM is unlikely to be the cause."
			}
			if mbDiagKeptIdentity(plan, f) && d.Identity == "" {
				x.Fix, x.FixLabel = "newIdentity", "Give it its own hardware ID"
				x.Evidence += " Test VMs never get the old VM's BIOS UUID and serial number; the new VM did. Give it its own hardware ID and start it again."
			} else {
				x.Fix, x.FixLabel = "rollback", "Roll back"
				x.Evidence += " To try again, roll back, then Migrate again."
			}
			add(x)
		case bt.Result == "failed":
			add(mbDiagFinding{Code: "boottest-failed", Level: "fail",
				Say:      "The copy itself does not start: a plain VM on it did not reach Windows either.",
				Evidence: "The boot test VM " + bt.Name + " waited " + mbDiagDuration(int64(mbBootTestWait/time.Second)) + " with no answer from Windows (heartbeat " + mbDiagOr(bt.Heartbeat, "none") + "). The disk checks above say what Windows lacks. To get a good copy, roll back, then Migrate again; Migrate again checks the copies and sends what differs.",
				Fix:      "rollback", FixLabel: "Roll back"})
		case bt.Result == "error":
			add(mbDiagFinding{Code: "boottest-error", Level: "warn", Say: "The boot test did not run to the end.", Evidence: bt.Error})
		}
		if !bt.Removed && bt.Result != "" {
			add(mbDiagFinding{Code: "boottest-left", Level: "warn", Say: "The boot test VM " + bt.Name + " is still on the host.",
				Evidence: mbDiagOr(bt.Error, "Its removal did not finish."), Fix: "endBootTest", FixLabel: "Remove the boot test VM"})
		}
	} else if f.Found && len(vm.Disks) > 0 && (vm.State == mbDone || mbRolledBackHeld(vm)) && !mbDiagHeartbeatOK(f.Heartbeat) {
		x := mbDiagFinding{Code: "boottest-offer", Level: "info", Say: "A boot test tells whether the copy or the new VM's settings is the problem.",
			Evidence: "It starts a plain VM on a child disk of the copy (no network, its own BIOS ID, no TPM), watches for Windows for up to 10 minutes, then removes it. The copy and the new VM are not changed.",
			Fix:      "bootTest", FixLabel: "Run a boot test"}
		if len(diffs) > 0 {
			x.Evidence += " The new VM differs from it in: " + strings.Join(diffs, ", ") + "."
		}
		add(x)
	}
	if d.Identity != "" {
		add(mbDiagFinding{Code: "identity-new", Level: "ok", Say: "The new VM now has its own hardware ID.", Evidence: d.Identity + " Start it to see whether Windows starts."})
	}
	sort.SliceStable(out, func(i, j int) bool { return mbDiagRank(out[i].Level) < mbDiagRank(out[j].Level) })
	d.Findings = out
	d.Headline, d.Level = "", "ok"
	if len(out) > 0 {
		d.Headline, d.Level = out[0].Say, out[0].Level
	}
	if d.Level != "fail" && d.Level != "warn" && f.Disk != nil && f.Disk.Skipped == "" && f.Disk.Error == "" {
		d.Headline = "Nothing on the disk stops Windows starting. " + d.Headline
	}
}

func mbDiagRank(level string) int {
	switch level {
	case "fail":
		return 0
	case "warn":
		return 1
	case "ok":
		return 2
	}
	return 3
}

func mbDiagJudgeDisk(disk *mbDiagDisk, cut time.Time, add func(mbDiagFinding)) {
	if disk.Skipped != "" {
		add(mbDiagFinding{Code: "disk-skipped", Level: "info", Say: "Its disk was not read: " + disk.Skipped})
		return
	}
	if disk.Error != "" {
		add(mbDiagFinding{Code: "disk-error", Level: "warn", Say: "Its disk could not be read.", Evidence: disk.Error})
		return
	}
	if !disk.Windows {
		add(mbDiagFinding{Code: "no-windows", Level: "fail", Say: "No Windows volume could be read on the disk the VM starts from.",
			Evidence: "Either the volume is encrypted (BitLocker), the VM starts from another disk, or the copy is damaged. " + disk.Path})
		return
	}
	if len(disk.SrtCauses) > 0 {
		add(mbDiagFinding{Code: "srt-cause", Level: "fail", Say: "Startup Repair found the cause: " + mbDiagFirstLine(disk.SrtCauses[0]),
			Evidence: strings.Join(disk.SrtCauses, " ")})
	} else if disk.SrtTrail != nil {
		add(mbDiagFinding{Code: "srt-none", Level: "info", Say: "Startup Repair ran but found no root cause.",
			Evidence: "Its log was written " + mbDiagFileTime(disk.SrtTrail) + ". Startup Repair cannot see a missing or wrong driver setting, so the checks below still matter."})
	}
	for _, drv := range mbDiagStorageDrivers {
		info, ok := disk.Drivers[drv.Name]
		if !ok {
			continue
		}
		switch {
		case info.Start < 0 && mbDiagRequired[drv.Name]:
			add(mbDiagFinding{Code: "driver-missing", Level: "fail", Say: "Windows on the disk has no " + drv.Name + " driver (" + drv.What + "), so it cannot reach its disk on Hyper-V."})
		case info.Start > 0 && mbDiagRequired[drv.Name]:
			add(mbDiagFinding{Code: "driver-start", Level: "fail", Say: fmt.Sprintf("%s (%s) is not set to load at boot (start type %d), so Windows cannot reach its disk on Hyper-V.", drv.Name, drv.What, info.Start),
				Evidence: "It must be 0 (boot). The Disk converter's fix-up for Hyper-V sets it, and the fix-up after a cutover does too once Windows starts."})
		case info.Start >= 0 && !info.FileExists && info.File != "":
			add(mbDiagFinding{Code: "driver-file", Level: "fail", Say: "The file of " + drv.Name + " (" + drv.What + ") is missing from the disk.", Evidence: info.File})
		}
	}
	classes := make([]string, 0, len(disk.Filters))
	for class := range disk.Filters {
		classes = append(classes, class)
	}
	sort.Strings(classes)
	for _, class := range classes {
		lists := disk.Filters[class]
		for _, name := range append(append([]string{}, lists.Upper...), lists.Lower...) {
			key := strings.ToLower(name)
			if mbDiagStandardFilters[key] {
				continue
			}
			owner := mbDiagFilterOwner(name)
			who := name
			if owner != "" {
				who = name + " (" + owner + ")"
			}
			info, ok := disk.Drivers[key]
			className := mbDiagClassNames[class]
			if className == "" {
				className = class
			}
			switch {
			case !ok || info.Start < 0:
				add(mbDiagFinding{Code: "filter-missing", Level: "fail", Say: "The " + className + " filter " + who + " is listed but its driver is not installed, so Windows cannot start its " + className + "s.",
					Evidence: "Windows stops with INACCESSIBLE_BOOT_DEVICE when a listed filter cannot load. Reinstalling or removing the product inside Windows on the old VM before the next cutover clears it."})
			case !info.FileExists && info.File != "":
				add(mbDiagFinding{Code: "filter-file", Level: "fail", Say: "The " + className + " filter " + who + " is listed but its file is missing.", Evidence: info.File})
			case info.Start == 4:
				add(mbDiagFinding{Code: "filter-disabled", Level: "fail", Say: "The " + className + " filter " + who + " is listed but turned off, so Windows cannot start its " + className + "s.",
					Evidence: "A disabled driver still listed as a filter stops the device."})
			default:
				add(mbDiagFinding{Code: "filter-third", Level: "info", Say: "A third-party " + className + " filter is installed: " + who + ". It loads at boot.",
					Evidence: "It is not a cause by itself; it is listed so the setting is known."})
			}
		}
	}
	if disk.Hiberfil != nil {
		add(mbDiagFinding{Code: "hiberfil", Level: "warn", Say: "Windows saved a hibernation file (" + mbDiagFileTime(disk.Hiberfil) + ").",
			Evidence: "With Fast Startup or hibernation, Windows tries to resume the state it saved on VMware, with VMware's disk controller. Turning Fast Startup off inside Windows on the old VM before the next cutover avoids it."})
	}
	if disk.Dumps > 0 {
		add(mbDiagFinding{Code: "dumps", Level: "info", Say: fmt.Sprintf("Windows wrote %d crash dump file(s), the newest %s.", disk.Dumps, mbDiagOr(mbDiagTimeText(disk.DumpTime), "at an unknown time"))})
	}
	if disk.System != nil {
		ev := "Registry (SYSTEM) " + mbDiagFileTime(disk.System)
		if disk.EventLog != nil {
			ev += ", System event log " + mbDiagFileTime(disk.EventLog)
		}
		if disk.Software != nil {
			ev += ", SOFTWARE " + mbDiagFileTime(disk.Software)
		}
		if !cut.IsZero() {
			ev += "; cut over " + uiWhen(cut)
		}
		ev += ". Windows writes these as it shuts down, so they show when the old VM last shut down cleanly."
		add(mbDiagFinding{Code: "times", Level: "info", Say: "Windows on the disk last wrote its registry " + mbDiagFileTime(disk.System) + ".", Evidence: ev})
	}
}

// mbDiagDifferences lists how the new VM differs from a test VM of the
// same copy.
func mbDiagDifferences(plan *mbPlan, vm *mbVM, f *mbDiagFacts) []string {
	if f == nil || !f.Found {
		return nil
	}
	var out []string
	if mbDiagKeptIdentity(plan, f) {
		out = append(out, "the old VM's BIOS UUID and serial number")
	}
	if len(f.Checkpoints) > 0 {
		out = append(out, "it runs on the checkpoint "+strings.Join(f.Checkpoints, ", "))
	}
	if f.TPM {
		out = append(out, "a virtual TPM")
	}
	for _, n := range f.NICs {
		if !n.Dynamic && plan.Settings.KeepMAC {
			out = append(out, "the old VM's MAC address")
			break
		}
	}
	if f.Clustered {
		out = append(out, "it is highly available in the cluster")
	}
	return out
}

// mbDiagKeptIdentity is true when the new VM was given the old VM's BIOS
// identity (the plan kept it and the diagnosis has not replaced it).
func mbDiagKeptIdentity(plan *mbPlan, f *mbDiagFacts) bool {
	return plan != nil && !plan.Settings.NewIdentity && f != nil && f.BIOSGUID != ""
}

// mbDiagNewIdentity makes a BIOS UUID and a serial number in the forms
// Hyper-V itself uses ({GUID}, and 32 characters of digit groups such as
// 3767-2881-5744-4624-4433-4220-60).
func mbDiagNewIdentity() (guid, serial string, err error) {
	raw := make([]byte, 16)
	if _, err = rand.Read(raw); err != nil {
		return "", "", err
	}
	raw[6] = raw[6]&0x0f | 0x40
	raw[8] = raw[8]&0x3f | 0x80
	guid = strings.ToUpper(fmt.Sprintf("{%x-%x-%x-%x-%x}", raw[0:4], raw[4:6], raw[6:8], raw[8:10], raw[10:16]))
	digits := make([]byte, 0, 26)
	for len(digits) < 26 {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", "", err
		}
		digits = append(digits, byte('0'+n.Int64()))
	}
	groups := []string{}
	for i := 0; i < 24; i += 4 {
		groups = append(groups, string(digits[i:i+4]))
	}
	groups = append(groups, string(digits[24:26]))
	return guid, strings.Join(groups, "-"), nil
}

func mbDiagFirstLine(text string) string {
	text = strings.TrimSpace(text)
	if i := strings.IndexAny(text, "\r\n"); i >= 0 {
		text = text[:i]
	}
	return strings.TrimRight(text, ".") + "."
}

func mbDiagOr(text, fallback string) string {
	if strings.TrimSpace(text) == "" {
		return fallback
	}
	return text
}

func mbDiagTimeText(text string) string {
	if t, err := time.Parse(time.RFC3339, text); err == nil {
		return uiWhen(t)
	}
	return ""
}

func mbDiagFileTime(file *mbDiagFile) string {
	if file == nil {
		return ""
	}
	return mbDiagOr(mbDiagTimeText(file.Time), "at an unknown time")
}

func mbDiagDuration(seconds int64) string {
	switch {
	case seconds < 90:
		return fmt.Sprintf("%d seconds", seconds)
	case seconds < 5400:
		return fmt.Sprintf("%d minutes", (seconds+30)/60)
	}
	return fmt.Sprintf("%.1f hours", float64(seconds)/3600)
}

// mbDiagText is the plan row's short line while a step runs.
func mbDiagText(d *mbDiag) string {
	switch d.Step {
	case mbDiagStepRead:
		return "Checking the new VM and its disk"
	case mbDiagStepTurnOff:
		return "Turning the new VM off"
	case mbDiagStepBoot:
		return "Making the boot test VM"
	case mbDiagStepWatch:
		return "Boot test: waiting for Windows"
	case mbDiagStepCleanup:
		return "Removing the boot test VM"
	case mbDiagStepIdentity:
		return "Giving the new VM its own hardware ID"
	}
	return ""
}

// BeginDiagnose reads the new VM and, when it is off, its disk.
func (r *mbRunner) BeginDiagnose(id, vmID string) error {
	return r.beginDiag(id, vmID, mbDiagStepRead, func(vm *mbVM) string { return mbDiagRefusal(vm) })
}

// BeginDiagTurnOff turns off a new VM whose Windows is not running, then
// reads its disk. It refuses while Windows answers or the VM has been on
// less than mbDiagStartGrace: Windows is then running or still starting.
func (r *mbRunner) BeginDiagTurnOff(id, vmID string) error {
	return r.beginDiag(id, vmID, mbDiagStepTurnOff, func(vm *mbVM) string {
		if why := mbDiagRefusal(vm); why != "" {
			return why
		}
		f := (*mbDiagFacts)(nil)
		if vm.Diag != nil {
			f = vm.Diag.Facts
		}
		if f == nil || !f.Found || strings.EqualFold(f.State, "off") {
			return "check " + vm.Name + " first"
		}
		if mbDiagHeartbeatOK(f.Heartbeat) || f.UptimeSeconds < int64(mbDiagStartGrace/time.Second) {
			return "Windows is running or still starting on " + vm.Name + ", so it is not turned off; shut it down from inside Windows"
		}
		return ""
	})
}

// BeginBootTest starts a boot test of the VM's copies.
func (r *mbRunner) BeginBootTest(id, vmID string) error {
	return r.beginDiag(id, vmID, mbDiagStepBoot, func(vm *mbVM) string {
		var f *mbDiagFacts
		if vm.Diag != nil {
			f = vm.Diag.Facts
		}
		return mbBootTestRefusal(vm, f)
	})
}

// BeginEndBootTest removes a boot test VM left on the host.
func (r *mbRunner) BeginEndBootTest(id, vmID string) error {
	return r.beginDiag(id, vmID, mbDiagStepCleanup, func(vm *mbVM) string {
		switch {
		case mbDiagBusy(vm):
			return vm.Name + " is already being checked"
		case !mbBootTestHolds(vm):
			return "no boot test of " + vm.Name + " is on the host"
		}
		return ""
	})
}

// BeginDiagIdentity gives the new VM its own BIOS UUID and serial number
// while it is off.
func (r *mbRunner) BeginDiagIdentity(id, vmID string) error {
	return r.beginDiag(id, vmID, mbDiagStepIdentity, func(vm *mbVM) string {
		if why := mbDiagRefusal(vm); why != "" {
			return why
		}
		if mbDiagVMID(vm) == "" {
			return vm.Name + " has no new Hyper-V VM"
		}
		return ""
	})
}

func (r *mbRunner) beginDiag(id, vmID, step string, refuse func(*mbVM) string) error {
	target, ok := r.target.(mbDiagTarget)
	if !ok {
		return errors.New("this computer cannot check Hyper-V VMs")
	}
	r.mu.Lock()
	plan, err := r.planLocked(id)
	if err != nil {
		r.mu.Unlock()
		return err
	}
	vm := mbFindVM(plan, vmID)
	if vm == nil {
		r.mu.Unlock()
		return errors.New("the VM is no longer in the plan")
	}
	if why := refuse(vm); why != "" {
		r.mu.Unlock()
		return errors.New(why)
	}
	if vm.Diag == nil {
		vm.Diag = &mbDiag{}
	}
	vm.Diag.Step, vm.Diag.Started, vm.Diag.Error = step, r.now().UTC(), ""
	_ = r.saveLocked()
	planCopy, vmCopy := *plan, *vm
	vmCopy.Disks = append([]string(nil), vm.Disks...)
	diagCopy := *vm.Diag
	vmCopy.Diag = &diagCopy
	r.mu.Unlock()
	go r.runDiag(target, &planCopy, &vmCopy, step)
	return nil
}

func (r *mbRunner) runDiag(target mbDiagTarget, plan *mbPlan, vm *mbVM, step string) {
	log := func(text string) { r.logFor(vm.Name, text) }
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Minute)
	defer cancel()
	set := func(change func(*mbDiag)) {
		r.mu.Lock()
		defer r.mu.Unlock()
		p, err := r.planLocked(plan.ID)
		if err != nil {
			return
		}
		if v := mbFindVM(p, vm.ID); v != nil {
			if v.Diag == nil {
				v.Diag = &mbDiag{}
			}
			change(v.Diag)
			mbDiagJudge(p, v, v.Diag)
			_ = r.saveLocked()
		}
	}
	read := func(readDisk bool) error {
		id := mbDiagVMID(vm)
		if id == "" {
			set(func(d *mbDiag) { d.Facts = &mbDiagFacts{Name: vm.Name}; d.At = r.now().UTC() })
			return nil
		}
		facts, err := target.DiagRead(ctx, plan, vm, id, readDisk)
		if err != nil {
			return errors.New("the Hyper-V host could not be read: " + err.Error())
		}
		set(func(d *mbDiag) { d.Facts, d.At = &facts, r.now().UTC() })
		return nil
	}
	var err error
	switch step {
	case mbDiagStepRead:
		log("Checking the new VM " + vm.Name + " and, while it is off, its disk (read only).")
		err = read(true)
	case mbDiagStepTurnOff:
		log("Turning off the new VM " + vm.Name + ": Windows is not running on it, so nothing is lost.")
		if err = target.DiagTurnOff(ctx, plan, vm, mbDiagVMID(vm)); err == nil {
			r.record(vm.Name, plan.Name, vmActionDone, "Turned off the new VM to read its disk; Windows was not running.")
			set(func(d *mbDiag) { d.Step = mbDiagStepRead })
			err = read(true)
		}
	case mbDiagStepIdentity:
		guid, serial, gerr := mbDiagNewIdentity()
		if gerr != nil {
			err = gerr
			break
		}
		log("Giving the new VM " + vm.Name + " its own BIOS UUID " + guid + " and serial number " + serial + ".")
		var lines []string
		lines, err = target.DiagNewIdentity(ctx, plan, vm, mbDiagVMID(vm), guid, serial)
		for _, line := range lines {
			if strings.HasPrefix(line, vmIdentityFailed) {
				err = errors.New(strings.TrimSpace(strings.TrimPrefix(line, vmIdentityFailed)))
			}
		}
		if err == nil {
			text := "BIOS UUID " + guid + ", serial number " + serial + "."
			r.record(vm.Name, plan.Name, vmActionDone, "Gave the new VM its own hardware ID: "+text)
			set(func(d *mbDiag) { d.Identity = text })
			err = read(false)
		}
	case mbDiagStepBoot:
		r.runBootTest(ctx, target, plan, vm, set, log)
		return
	case mbDiagStepCleanup:
		bt := (*mbBootTest)(nil)
		if vm.Diag != nil {
			bt = vm.Diag.BootTest
		}
		if bt != nil {
			err = r.endBootTest(ctx, target, plan, bt, set, log)
		}
	}
	if err != nil {
		log("Diagnosis stopped: " + err.Error())
	}
	set(func(d *mbDiag) {
		d.Step = ""
		if err != nil {
			d.Error = err.Error()
		}
	})
}

func (r *mbRunner) runBootTest(ctx context.Context, target mbDiagTarget, plan *mbPlan, vm *mbVM, set func(func(*mbDiag)), log func(string)) {
	bt, err := target.BootTestStart(ctx, plan, vm, log)
	if bt != nil {
		copyBT := *bt
		set(func(d *mbDiag) { d.BootTest = &copyBT; d.Step = mbDiagStepWatch })
	}
	if err != nil {
		log("The boot test VM was not made: " + err.Error())
		if bt != nil {
			bt.Result, bt.Error = "error", err.Error()
			_ = r.endBootTest(ctx, target, plan, bt, set, log)
		}
		set(func(d *mbDiag) { d.Step, d.Error = "", "The boot test VM was not made: "+err.Error() })
		return
	}
	log("Boot test: started " + bt.Name + " on a child disk of the copy; waiting up to 10 minutes for Windows.")
	deadline := time.Now().Add(mbBootTestWait)
	result, heartbeat := "failed", ""
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			deadline = time.Now()
			continue
		case <-time.After(r.bootTestPoll()):
		}
		state, hb, serr := target.BootTestState(ctx, plan, bt)
		if serr != nil {
			continue
		}
		heartbeat = hb
		if mbDiagHeartbeatOK(hb) {
			result = "booted"
			break
		}
		if strings.EqualFold(state, "off") {
			heartbeat = "the VM turned itself off"
			break
		}
	}
	bt.Result, bt.Heartbeat, bt.Ended = result, heartbeat, r.now().UTC()
	if result == "booted" {
		log("Boot test: Windows started on " + bt.Name + " (" + heartbeat + "). The copy is good.")
	} else {
		log("Boot test: Windows did not start on " + bt.Name + " (" + mbDiagOr(heartbeat, "no answer") + ").")
	}
	r.record(vm.Name, plan.Name, vmActionDone, "Boot test: "+map[string]string{"booted": "Windows started on a plain VM of the copy.", "failed": "Windows did not start on a plain VM of the copy."}[result])
	copyBT := *bt
	set(func(d *mbDiag) { d.BootTest = &copyBT; d.Step = mbDiagStepCleanup })
	err = r.endBootTest(ctx, target, plan, bt, set, log)
	set(func(d *mbDiag) {
		d.Step = ""
		if err != nil {
			d.Error = err.Error()
		}
	})
}

// bootTestPoll is how often the boot test asks the host.
func (r *mbRunner) bootTestPoll() time.Duration {
	if r.diagPoll > 0 {
		return r.diagPoll
	}
	return 15 * time.Second
}

func (r *mbRunner) endBootTest(ctx context.Context, target mbDiagTarget, plan *mbPlan, bt *mbBootTest, set func(func(*mbDiag)), log func(string)) error {
	err := target.BootTestEnd(ctx, plan, bt, log)
	set(func(d *mbDiag) {
		if d.BootTest == nil {
			return
		}
		if err != nil {
			d.BootTest.Error = "The boot test VM was not removed: " + err.Error()
			return
		}
		d.BootTest.Removed, d.BootTest.Error = true, ""
	})
	if err != nil {
		return errors.New("the boot test VM was not removed: " + err.Error())
	}
	log("Removed the boot test VM " + bt.Name + " and its child disks; the copies are unchanged.")
	return nil
}

// mbDiagInterrupted marks diagnosis steps left running by a stopped
// application as stopped. A boot test VM may be left: it stays recorded so
// Remove the boot test VM removes it. Caller holds r.mu.
func mbDiagInterrupted(plans []*mbPlan) {
	for _, plan := range plans {
		for _, vm := range plan.VMs {
			if mbDiagBusy(vm) {
				vm.Diag.Step = ""
				vm.Diag.Error = "the application stopped before the check finished; run it again"
				if bt := vm.Diag.BootTest; bt != nil && !bt.Removed && bt.Result == "" {
					bt.Result, bt.Error = "error", "the application stopped during the boot test"
				}
			}
		}
	}
}

// mbDiagScript reads the VM with the ID id on the host it runs on and,
// with readDisk and the VM off, its boot disk. It changes nothing on the VM
// or its disk: the disk is mounted read only and always dismounted, the
// SYSTEM hive is read from a copy in %TEMP% that is always unloaded and
// deleted. report formats the answer line.
func mbDiagScript(id string, readDisk bool, report string) string {
	b := &strings.Builder{}
	fmt.Fprintf(b, "$ErrorActionPreference = 'Stop'\n$dgId = %s\n$dgReadDisk = $%t\n", vmPSQuote(strings.ToLower(id)), readDisk)
	b.WriteString(`$dg = @{ found = $false; id = $dgId; name = ''; state = ''; heartbeat = ''; uptimeSeconds = 0; generation = 0; secureBoot = $false; template = ''; tpm = $false; processors = 0; memoryMB = 0; biosGuid = ''; biosSerial = ''; checkpoints = @(); clustered = $false; disks = @(); nics = @(); elsewhere = ''; host = [string]$env:COMPUTERNAME; disk = $null; error = '' }
function Get-DgTime($item) { if ($item) { @{ time = $item.LastWriteTimeUtc.ToString('yyyy-MM-ddTHH:mm:ssZ'); length = [int64]$item.Length } } else { $null } }
try {
    Import-Module Hyper-V -ErrorAction Stop
    $vm = Hyper-V\Get-VM -Id $dgId -ErrorAction SilentlyContinue
    if (-not $vm) {
        try {
            Import-Module FailoverClusters -ErrorAction Stop
            foreach ($res in @(FailoverClusters\Get-ClusterResource -ErrorAction Stop | Where-Object { [string]$_.ResourceType.Name -eq 'Virtual Machine' })) {
                $vmid = [string]($res | FailoverClusters\Get-ClusterParameter -Name VmID -ErrorAction SilentlyContinue).Value
                if ($vmid -and $vmid.ToLower() -eq $dgId) { $dg.elsewhere = [string]$res.OwnerNode.Name; break }
            }
        } catch { }
    } else {
        $dg.found = $true
        $dg.name = [string]$vm.Name
        $dg.state = [string]$vm.State
        try { $dg.heartbeat = [string]$vm.Heartbeat } catch { }
        try { $dg.uptimeSeconds = [int64]$vm.Uptime.TotalSeconds } catch { }
        $dg.generation = [int]$vm.Generation
        $dg.processors = [int]$vm.ProcessorCount
        $dg.memoryMB = [int64]($vm.MemoryStartup / 1MB)
        try { $dg.clustered = [bool]$vm.IsClustered } catch { }
        if ($vm.Generation -eq 2) {
            try { $fw = Hyper-V\Get-VMFirmware -VM $vm; $dg.secureBoot = ([string]$fw.SecureBoot -eq 'On'); $dg.template = [string]$fw.SecureBootTemplate } catch { }
        }
        try { $dg.tpm = [bool](Hyper-V\Get-VMSecurity -VM $vm).TpmEnabled } catch { }
        try {
            $settings = Get-WmiObject -Namespace 'root\virtualization\v2' -Class 'Msvm_VirtualSystemSettingData' -Filter ("VirtualSystemType='Microsoft:Hyper-V:System:Realized' AND VirtualSystemIdentifier='" + $vm.Id.ToString() + "'") | Select-Object -First 1
            if ($settings) { $dg.biosGuid = [string]$settings.BIOSGUID; $dg.biosSerial = [string]$settings.BIOSSerialNumber }
        } catch { }
        $dg.checkpoints = @(Hyper-V\Get-VMSnapshot -VM $vm -ErrorAction SilentlyContinue | ForEach-Object { [string]$_.Name })
        $drives = @(Hyper-V\Get-VMHardDiskDrive -VM $vm)
        foreach ($drive in $drives) { $dg.disks += @{ path = [string]$drive.Path; controller = [string]$drive.ControllerType; number = [int]$drive.ControllerNumber; location = [int]$drive.ControllerLocation } }
        foreach ($nic in @(Hyper-V\Get-VMNetworkAdapter -VM $vm)) { $dg.nics += @{ name = [string]$nic.Name; mac = [string]$nic.MacAddress; dynamic = [bool]$nic.DynamicMacAddressEnabled; switch = [string]$nic.SwitchName } }
        if ($dgReadDisk) {
            $disk = @{ path = ''; skipped = ''; windows = $false; hiberfil = $null; system = $null; software = $null; eventLog = $null; srtTrail = $null; srtCauses = @(); srtNoCause = $false; dumps = 0; dumpTime = ''; controlSet = ''; drivers = @{}; filters = @{}; error = '' }
            $dg.disk = $disk
            $boot = $drives | Sort-Object { [string]$_.ControllerType -ne 'SCSI' }, ControllerNumber, ControllerLocation | Select-Object -First 1
            if ($vm.Generation -eq 2) {
                try { $first = @((Hyper-V\Get-VMFirmware -VM $vm).BootOrder | Where-Object { $_.BootType -eq 'Drive' -and $_.Device.Path })[0]; if ($first) { $boot = $first.Device } } catch { }
            }
            if ([string]$vm.State -ne 'Off') { $disk.skipped = 'the VM is ' + [string]$vm.State + ', and its disk can be read only while it is off.' }
            elseif (-not $boot -or -not $boot.Path) { $disk.skipped = 'the VM has no disk to start from.' }
            else {
                $disk.path = [string]$boot.Path
                $mounted = $false; $number = $null; $part = $null; $access = $null; $hive = $null; $temp = $null
                try {
                    $mountedDisk = Hyper-V\Mount-VHD -Path $disk.path -ReadOnly -NoDriveLetter -Passthru -ErrorAction Stop | Get-Disk
                    $mounted = $true
                    $number = $mountedDisk.Number
                    if ($mountedDisk.IsOffline) {
                        if ([string]$mountedDisk.OfflineReason -match 'Collision') { throw 'its disk signature is the same as a disk on this host, so Windows keeps it offline; it was not read.' }
                        Set-Disk -Number $number -IsOffline $false
                    }
                    $temp = Join-Path $env:TEMP ('SIMM-Diag-' + [guid]::NewGuid().ToString('N'))
                    New-Item -ItemType Directory -Path $temp | Out-Null
                    $access = Join-Path $temp 'Volume'
                    foreach ($p in @(Get-Partition -DiskNumber $number | Where-Object { $_.Type -ne 'Reserved' -and $_.Size -gt 500MB } | Sort-Object Size -Descending)) {
                        New-Item -ItemType Directory -Force -Path $access | Out-Null
                        try { Add-PartitionAccessPath -DiskNumber $number -PartitionNumber $p.PartitionNumber -AccessPath $access -ErrorAction Stop } catch { continue }
                        if (Test-Path -LiteralPath (Join-Path $access 'Windows\System32\config\SYSTEM')) { $part = $p; break }
                        Remove-PartitionAccessPath -DiskNumber $number -PartitionNumber $p.PartitionNumber -AccessPath $access -ErrorAction SilentlyContinue
                    }
                    if ($part) {
                        $disk.windows = $true
                        $root = $access
                        $disk.hiberfil = Get-DgTime (Get-Item -Force -LiteralPath (Join-Path $root 'hiberfil.sys') -ErrorAction SilentlyContinue)
                        $disk.system = Get-DgTime (Get-Item -Force -LiteralPath (Join-Path $root 'Windows\System32\config\SYSTEM') -ErrorAction SilentlyContinue)
                        $disk.software = Get-DgTime (Get-Item -Force -LiteralPath (Join-Path $root 'Windows\System32\config\SOFTWARE') -ErrorAction SilentlyContinue)
                        $disk.eventLog = Get-DgTime (Get-Item -Force -LiteralPath (Join-Path $root 'Windows\System32\winevt\Logs\System.evtx') -ErrorAction SilentlyContinue)
                        $srt = Join-Path $root 'Windows\System32\LogFiles\Srt\SrtTrail.txt'
                        if (Test-Path -LiteralPath $srt) {
                            $disk.srtTrail = Get-DgTime (Get-Item -Force -LiteralPath $srt)
                            $lines = @(Get-Content -LiteralPath $srt -TotalCount 400 -ErrorAction SilentlyContinue)
                            for ($i = 0; $i -lt $lines.Count -and $disk.srtCauses.Count -lt 5; $i++) {
                                $l = [string]$lines[$i]
                                if ($l -match 'Number of root causes\s*=\s*0') { $disk.srtNoCause = $true }
                                if ($l -match '^\s*Root cause found') {
                                    $text = @(); for ($j = $i + 1; $j -lt $lines.Count -and $j -le $i + 4; $j++) { $t = ([string]$lines[$j]).Trim(); if ($t -and $t -notmatch '^-+$') { $text += $t } }
                                    $disk.srtCauses += (($text -join ' ').Substring(0, [Math]::Min(600, ($text -join ' ').Length)))
                                }
                            }
                        }
                        $dumps = @(Get-ChildItem -Force -LiteralPath (Join-Path $root 'Windows\Minidump') -ErrorAction SilentlyContinue) + @(Get-Item -Force -LiteralPath (Join-Path $root 'Windows\MEMORY.DMP') -ErrorAction SilentlyContinue)
                        $dumps = @($dumps | Where-Object { $_ })
                        $disk.dumps = $dumps.Count
                        if ($dumps.Count) { $disk.dumpTime = ($dumps | Sort-Object LastWriteTimeUtc -Descending | Select-Object -First 1).LastWriteTimeUtc.ToString('yyyy-MM-ddTHH:mm:ssZ') }
                        $hiveFile = Join-Path $temp 'SYSTEM'
                        Copy-Item -LiteralPath (Join-Path $root 'Windows\System32\config\SYSTEM') -Destination $hiveFile
                        $hive = 'SIMM-Diag-' + [guid]::NewGuid().ToString('N')
                        $ErrorActionPreference = 'Continue'
                        $null = & "$env:SystemRoot\System32\reg.exe" load ('HKLM\' + $hive) $hiveFile 2>&1
                        $loaded = ($LASTEXITCODE -eq 0)
                        $ErrorActionPreference = 'Stop'
                        if (-not $loaded) { $hive = $null; throw 'the registry on the disk could not be read.' }
                        $base = 'HKLM:\' + $hive
                        $current = (Get-ItemProperty -LiteralPath ($base + '\Select')).Current
                        $cs = $base + '\ControlSet' + ('{0:000}' -f [int]$current)
                        $disk.controlSet = 'ControlSet' + ('{0:000}' -f [int]$current)
                        $classes = @{ disk = '{4d36e967-e325-11ce-bfc1-08002be10318}'; volume = '{71a27cdd-812a-11d0-bec7-08002be2092f}'; scsiadapter = '{4d36e97b-e325-11ce-bfc1-08002be10318}' }
                        $names = @('vmbus', 'storvsc', 'storflt', 'vmstorfl', 'partmgr', 'volmgr', 'disk')
                        foreach ($c in $classes.Keys) {
                            $props = Get-ItemProperty -LiteralPath ($cs + '\Control\Class\' + $classes[$c]) -ErrorAction SilentlyContinue
                            $upper = @(); $lower = @()
                            if ($props -and $props.UpperFilters) { $upper = @($props.UpperFilters | ForEach-Object { [string]$_ } | Where-Object { $_ }) }
                            if ($props -and $props.LowerFilters) { $lower = @($props.LowerFilters | ForEach-Object { [string]$_ } | Where-Object { $_ }) }
                            $disk.filters[$c] = @{ upper = $upper; lower = $lower }
                            $names += $upper + $lower
                        }
                        foreach ($n in @($names | ForEach-Object { $_.ToLower() } | Sort-Object -Unique)) {
                            $key = $cs + '\Services\' + $n
                            if (-not (Test-Path -LiteralPath $key)) { $disk.drivers[$n] = @{ start = -1; file = ''; fileExists = $false }; continue }
                            $svc = Get-ItemProperty -LiteralPath $key
                            $image = [string]$svc.ImagePath
                            if (-not $image) { $image = 'System32\drivers\' + $n + '.sys' }
                            $rel = $image -replace '^\\SystemRoot\\', '' -replace '^%SystemRoot%\\', '' -replace '^\\\?\?\\[A-Za-z]:\\Windows\\', '' -replace '^[A-Za-z]:\\Windows\\', ''
                            $rel = $rel -replace '^\\', ''
                            $exists = (Test-Path -LiteralPath (Join-Path $root ('Windows\' + $rel))) -or (Test-Path -LiteralPath (Join-Path $root $rel))
                            $disk.drivers[$n] = @{ start = [int]$svc.Start; file = $image; fileExists = $exists }
                        }
                    }
                } catch {
                    $disk.error = [string]$_.Exception.Message
                } finally {
                    $ErrorActionPreference = 'Continue'
                    if ($hive) { [gc]::Collect(); [gc]::WaitForPendingFinalizers(); $null = & "$env:SystemRoot\System32\reg.exe" unload ('HKLM\' + $hive) 2>&1 }
                    if ($part) { Remove-PartitionAccessPath -DiskNumber $number -PartitionNumber $part.PartitionNumber -AccessPath $access -ErrorAction SilentlyContinue }
                    if ($mounted) { Hyper-V\Dismount-VHD -Path $disk.path -ErrorAction SilentlyContinue }
                    if ($temp) { Remove-Item -LiteralPath $temp -Recurse -Force -ErrorAction SilentlyContinue }
                    $ErrorActionPreference = 'Stop'
                }
            }
        }
    }
} catch { $dg.error = [string]$_.Exception.Message }
`)
	fmt.Fprintf(b, report+"\n", "'"+mbDiagPrefix+"' + ($dg | ConvertTo-Json -Compress -Depth 6)")
	return b.String()
}

// mbDiagParse reads the diagnosis script's answer.
func mbDiagParse(lines []string) (mbDiagFacts, error) {
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, mbDiagPrefix) {
			continue
		}
		var facts mbDiagFacts
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, mbDiagPrefix)), &facts); err != nil {
			return facts, fmt.Errorf("the host's answer could not be read: %w", err)
		}
		if facts.Error != "" {
			return facts, errors.New(facts.Error)
		}
		return facts, nil
	}
	return mbDiagFacts{}, errors.New("the host gave no answer")
}

// mbDiagTurnOffScript turns off the VM with this ID only while Windows does
// not answer on it and it has been on at least mbDiagStartGrace.
func mbDiagTurnOffScript(id, name string) string {
	return fmt.Sprintf(`$ErrorActionPreference = 'Stop'
Import-Module Hyper-V
$vm = Hyper-V\Get-VM -Id %s -ErrorAction SilentlyContinue
if (-not $vm) { throw 'The new VM is not on this host; nothing was changed.' }
if ($vm.Name -ne %s) { throw ('The VM with this ID is now named ' + $vm.Name + '; nothing was changed.') }
if ([string]$vm.State -ne 'Off') {
    if ([string]$vm.Heartbeat -like 'Ok*') { throw 'Windows answers on the VM, so it was not turned off; shut it down from inside Windows.' }
    if ($vm.Uptime.TotalSeconds -lt %d) { throw 'The VM started less than three minutes ago and may still be starting, so it was not turned off.' }
    Hyper-V\Stop-VM -VM $vm -TurnOff -Force
}
`, vmPSQuote(strings.ToLower(id)), vmPSQuote(name), int(mbDiagStartGrace/time.Second))
}

// mbBootTestStateScript reads the boot test VM's state and heartbeat.
func mbBootTestStateScript(bt *mbBootTest, report string) string {
	return fmt.Sprintf(`$ErrorActionPreference = 'Stop'
Import-Module Hyper-V
$vm = Hyper-V\Get-VM -Id %s -ErrorAction SilentlyContinue
$s = @{ state = ''; heartbeat = '' }
if ($vm -and $vm.Name -eq %s) { $s.state = [string]$vm.State; try { $s.heartbeat = [string]$vm.Heartbeat } catch { } }
`, vmPSQuote(strings.ToLower(bt.VMID)), vmPSQuote(bt.Name)) + fmt.Sprintf(report+"\n", "'"+mbDiagPrefix+"' + ($s | ConvertTo-Json -Compress)")
}

// mbBootTestStateParse reads the state script's answer.
func mbBootTestStateParse(lines []string) (state, heartbeat string, err error) {
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, mbDiagPrefix) {
			continue
		}
		var s struct{ State, Heartbeat string }
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, mbDiagPrefix)), &s); err != nil {
			return "", "", err
		}
		return s.State, s.Heartbeat, nil
	}
	return "", "", errors.New("the host gave no answer")
}

// mbDiagIdentityScript sets a new BIOS UUID and serial on the VM with this
// ID while it is off, through the creation script's own identityScript.
func mbDiagIdentityScript(id, name, guid, serial, report string) string {
	plan := &vmHyperVPlan{BIOSGUID: guid, BIOSSerial: serial}
	return fmt.Sprintf(`$ErrorActionPreference = 'Stop'
Import-Module Hyper-V
$vm = Hyper-V\Get-VM -Id %s -ErrorAction SilentlyContinue
if (-not $vm) { throw 'The new VM is not on this host; nothing was changed.' }
if ($vm.Name -ne %s) { throw ('The VM with this ID is now named ' + $vm.Name + '; nothing was changed.') }
if ([string]$vm.State -ne 'Off') { throw ('The VM is ' + $vm.State + '. Hyper-V changes the BIOS UUID and serial number only while a VM is off; nothing was changed.') }
`, vmPSQuote(strings.ToLower(id)), vmPSQuote(name)) + plan.identityScript(report)
}

// mbTestSwitch is the switch a test VM's adapters join: the plan's test
// switch, none for a boot test (it only has to start Windows).
func mbTestSwitch(plan *mbPlan, vm *mbVM) string {
	if vm.bootTest {
		return ""
	}
	return mbSettingsFor(plan.Settings, vm).TestSwitch
}

// mbPlainBootTest makes a test VM's plan the plain VM of a boot test: no
// TPM and a note that says what it is. The test script already leaves out
// the BIOS identity and the first-start checkpoint, and test VMs never get
// a VLAN or the old MAC.
func mbPlainBootTest(hyperV *vmHyperVPlan, plan *mbPlan, vm *mbVM) {
	if !vm.bootTest {
		return
	}
	hyperV.TPM = false
	hyperV.Checkpoint = false
	hyperV.BIOSGUID, hyperV.BIOSSerial = "", ""
	hyperV.Notes = "Boot test from the migration plan " + plan.Name + ": a plain VM on child disks of the copy, removed when the test ends; the copies are not changed."
}

// mbBootTestName is the boot test VM's name.
func mbBootTestName(vm *mbVM) string { return vm.Name + "-BOOTTEST" }
