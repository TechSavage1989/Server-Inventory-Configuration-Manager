package main

// Migration plans: many VMs moved together, Nutanix Move style (feature
// reference only). A plan seeds every VM from a start time, keeps each one in
// sync on an interval with a limit on how many copy at once and a bandwidth
// schedule, runs test cutovers on differencing disks, and cuts VMs over now or
// at a scheduled time, in wave order, each VM on its own so one failure never
// stops the others. Copies and cutovers reuse Move VMs' rounds (vmMoveRound
// for VMware, hypervMoveRound for Hyper-V sources), so every rule of a single
// move still applies: our own snapshot or checkpoint only, the guest shut
// down only through VMware Tools or the Hyper-V shutdown component, a
// verified final round, and the new VM created only when that round
// succeeded.
//
// The scheduling and state rules here are untagged so they are tested on
// any platform; movebatch_windows.go supplies the Hyper-V host target and
// the HTTP handlers.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// VM states in a plan.
const (
	mbWaiting = "waiting" // not copied yet
	mbCopying = "copying" // a round is running
	mbReady   = "ready"   // in sync: the last round finished
	mbTesting = "testing" // a test VM runs on differencing disks
	mbCutting = "cutting" // the cutover is running
	mbDone    = "done"    // cut over: the new VM exists
	mbFailed  = "failed"  // the last round or cutover failed
)

const (
	mbMaxPlans       = 20
	mbMaxVMs         = 200
	mbMaxConcurrency = 4
	// mbSweepEvery is how often the runner looks for work.
	mbSweepEvery = 20 * time.Second
)

type mbSettings struct {
	// StartAt is when the first copies may begin; zero is now.
	StartAt time.Time `json:"startAt"`
	// SyncMinutes is how long after a VM's last round the next one starts.
	SyncMinutes int `json:"syncMinutes"`
	// Concurrency is how many VMs of this plan copy at once.
	Concurrency int                `json:"concurrency"`
	Throttle    vmThrottleSchedule `json:"throttle"`
	// Waves optionally limit one wave further: fewer VMs at once and its own
	// bandwidth schedule, on top of the plan's and this computer's limits.
	Waves []mbWaveLimit `json:"waves,omitempty"`
	// CopyRoot holds one folder of copied disks per VM; empty is the
	// host's virtual hard disk folder.
	CopyRoot string `json:"copyRoot"`
	// VMFolder is where Hyper-V keeps the new VMs; empty is the default.
	VMFolder string `json:"vmFolder"`
	KeepMAC  bool   `json:"keepMac"`
	StartVMs bool   `json:"startVms"`
	Cluster  bool   `json:"cluster"`
	Quiesce  bool   `json:"quiesce"`
	// TestSwitch connects test VMs to this switch; empty leaves their
	// adapters disconnected.
	TestSwitch string `json:"testSwitch"`
	// DisconnectSource sets the old VMware VM's adapters to not connect
	// after a successful cutover (recorded first, so it can be undone).
	DisconnectSource bool `json:"disconnectSource"`
	// KeepSourceName leaves the old VMware VM's name and note as they are;
	// otherwise a successful cutover renames it "MIGRATED - DO NOT POWER ON
	// - <name>" and adds a note (movebatch_mark.go), which Roll back undoes.
	KeepSourceName bool `json:"keepSourceName,omitempty"`
	// RenameAfterHours keeps the old VM's own name this many hours after
	// its cutover (the rollback window, movebatch_window.go); 0 renames it
	// as soon as its role checks passed.
	RenameAfterHours int `json:"renameAfterHours,omitempty"`
	// NewIdentity lets Hyper-V give each new VM its own BIOS UUID and
	// serial number; otherwise the cutover gives it the old VM's
	// (vmidentity.go), so RMM, monitoring and remote access agents see the
	// same machine. Test VMs always get new ones.
	NewIdentity bool `json:"newIdentity,omitempty"`
	// KeepTimeSync leaves Hyper-V's Time Synchronization service on for
	// new VMs that are domain controllers; otherwise the cutover turns it
	// off for them (vmtimesync.go). Other VMs always keep it.
	KeepTimeSync bool `json:"keepTimeSync,omitempty"`
	// TrustRoleCBT lets the cutover of a SQL Server or domain controller
	// trust changed block tracking like any other VM; otherwise its final
	// round reads every block (rcFullReadWhy) and still writes only the
	// chunks that differ. Stored as the inverse so plans saved earlier keep
	// the full read.
	TrustRoleCBT bool `json:"trustRoleCBT,omitempty"`
	// SkipRoleGate turns off the check of a SQL Server's or domain
	// controller's old server before its cutover (rolecut_gate.go). Stored
	// as the inverse so plans saved earlier check.
	SkipRoleGate bool `json:"skipRoleGate,omitempty"`
	// FixUp fixes each new VM up once it has started (guest_autofix.go):
	// IP settings, hidden adapters, disks, VMware Tools and activation,
	// with the guest account typed once in Move VMs or the plan.
	FixUp bool `json:"fixUp"`
	// FixUpOffline fixes a new VM up from the Hyper-V host when no guest
	// account is held (guest_offline.go): the VM is shut down through
	// Windows once and a one-time startup fix-up is written onto its disk.
	FixUpOffline bool `json:"fixUpOffline,omitempty"`
	// EjectMedia sets CD/DVD and floppy drives that name an image file to
	// a client device before a copy round (vmware_media.go).
	EjectMedia bool `json:"ejectMedia"`
	// RemoteHost runs the plan from an admin computer against the Hyper-V
	// host or failover cluster connected in Move VMs (rule 39), instead of
	// this computer. CopyRoot and VMFolder are then paths on that host.
	RemoteHost string `json:"remoteHost,omitempty"`
	// Node is the node of RemoteHost that runs the new VMs; empty is the
	// connected host itself.
	Node string `json:"node,omitempty"`
	// CutoverActions are what each VM's cutover does besides the move
	// (cutover_actions.go): a new address, DNS records, services, a command
	// and scripts before and after.
	CutoverActions *cxSettings `json:"cutoverActions,omitempty"`
	// Points is how many recovery points this plan's copies keep
	// (vmpoints.go); nil uses this computer's setting (Help > Settings).
	Points *vmPointPolicy `json:"points,omitempty"`
}

// mbWaveLimit limits one wave of a plan. Concurrency 0 keeps the plan's;
// a zero throttle adds no limit of its own.
type mbWaveLimit struct {
	Wave        int                `json:"wave"`
	Concurrency int                `json:"concurrency"`
	Throttle    vmThrottleSchedule `json:"throttle"`
}

// mbWaveLimitFor returns the wave's limit, if the plan sets one.
func mbWaveLimitFor(plan *mbPlan, wave int) *mbWaveLimit {
	for index := range plan.Settings.Waves {
		if plan.Settings.Waves[index].Wave == wave {
			return &plan.Settings.Waves[index]
		}
	}
	return nil
}

type mbTest struct {
	Name     string    `json:"name"`
	VMID     string    `json:"vmId"`
	Folder   string    `json:"folder"`
	Copies   []string  `json:"copies"`
	Children []string  `json:"children"`
	Started  time.Time `json:"started"`
	// Point is the recovery point the test VM runs at; zero is the newest
	// copy.
	Point time.Time `json:"point,omitempty"`
	// Error is why making the test VM stopped, kept so the row says it
	// after a refresh (the request's own answer is gone by then).
	Error string `json:"error,omitempty"`
}

// mbTestFinder finds a test VM whose ID was not recorded (the creation
// script stopped after the VM was made, or its answer was lost). It only
// reads: a VM counts only when its name is the test's, its files are under
// the test folder and every disk it has is one of the test's own
// differencing disks, so a VM someone else made is never taken.
type mbTestFinder interface {
	FindTest(ctx context.Context, plan *mbPlan, vm *mbVM) (id, state string, err error)
	// StartTestVM starts the recorded test VM when it is off.
	StartTestVM(ctx context.Context, plan *mbPlan, vm *mbVM) (state string, err error)
}

type mbVM struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Wave  int    `json:"wave"`
	State string `json:"state"`
	// Seeded is true once a round has copied every disk.
	Seeded      bool      `json:"seeded"`
	Rounds      int       `json:"rounds"`
	LastAttempt time.Time `json:"lastAttempt,omitempty"`
	LastSync    time.Time `json:"lastSync,omitempty"`
	LastMode    string    `json:"lastMode,omitempty"`
	LastRead    int64     `json:"lastRead,omitempty"`
	LastWritten int64     `json:"lastWritten,omitempty"`
	LastSeconds int64     `json:"lastSeconds,omitempty"`
	// LastVia is how the last round read the disks ("vddk", "datastore",
	// "export", "rct", "file"; joined when disks differ), LastTracked the
	// size of the areas change tracking reported, and LastWhy why a disk
	// was read in full or more than its changes ("" when nothing was lost).
	LastVia     string `json:"lastVia,omitempty"`
	LastTracked int64  `json:"lastTracked,omitempty"`
	LastWhy     string `json:"lastWhy,omitempty"`
	// LastEnded is when the last round ended, whatever its result; the
	// next round waits at least mbRoundGap after it.
	LastEnded  time.Time `json:"lastEnded,omitempty"`
	Failures   int       `json:"failures"`
	Error      string    `json:"error,omitempty"`
	CopyFolder string    `json:"copyFolder"`
	Disks      []string  `json:"disks,omitempty"`
	CutoverAt  time.Time `json:"cutoverAt,omitempty"`
	Test       *mbTest   `json:"test,omitempty"`
	// TestedAt is when the operator last ended a test VM of this VM, so the
	// status track and the go/no-go check can say it was tested.
	TestedAt time.Time `json:"testedAt,omitempty"`
	// Verify is the last on-demand verification of the copies (movebatch_verify.go).
	Verify   *mbVerify `json:"verify,omitempty"`
	HyperVID string    `json:"hyperVId,omitempty"`
	CutOver  time.Time `json:"cutOver,omitempty"`
	// Notes are results worth keeping (cluster role, source adapters).
	Notes []string `json:"notes,omitempty"`
	// OldVM is the last reading of the old VM after the cutover
	// (movebatch_oldvm.go); it replaces the cutover's notes about it.
	OldVM *mbOldVM `json:"oldVM,omitempty"`
	// HA is the new VM's failover cluster role, for a highly available
	// plan (movebatch_ha.go): checked and added after every cutover.
	HA *mbHA `json:"ha,omitempty"`
	// RolledBack is set when the cutover was rolled back
	// (movebatch_rollback.go).
	RolledBack *mbRollback `json:"rolledBack,omitempty"`
	// Leftover is a VM found under the new VM's name before a cutover
	// (movebatch_leftover.go); the cutover waits until it is cleaned up.
	Leftover *mbLeftover `json:"leftover,omitempty"`
	// CutoverFailed is when the last cutover failed; cleared by the next
	// successful round or cutover.
	CutoverFailed time.Time `json:"cutoverFailed,omitempty"`
	// SyncNow asks for a round at the next sweep.
	SyncNow bool `json:"syncNow,omitempty"`
	// Paused holds this VM alone: no rounds and no cutover until it is
	// resumed, while the rest of its plan carries on (movebatch_pause.go).
	Paused bool `json:"paused,omitempty"`
	// Held says why the last round waited for space instead of copying
	// (prodguard.go); it tries again pgRetryAfter after HeldAt. Held rounds
	// are not failures.
	Held   string    `json:"held,omitempty"`
	HeldAt time.Time `json:"heldAt,omitempty"`
	// Waiting says why a due round did not start at the last sweep (a copy
	// cap); it starts as soon as a slot is free.
	Waiting string `json:"waiting,omitempty"`
	// Method is how this VM is copied: "" (live: rounds while it runs,
	// through VDDK when its folder is set) or mbMethodOffline (no rounds
	// before cutover; the cutover shuts the guest down and copies the
	// whole VM while it is off). One plan can mix them.
	Method string `json:"method,omitempty"`
	// RDM is mbRDMLeave when the VM's physical-mode raw device mappings
	// stay out of its copies; PassThrough maps such an RDM's label to the
	// host disk number of its LUN, attached to the new VM at cutover
	// (vmrdm.go).
	RDM         string         `json:"rdm,omitempty"`
	PassThrough map[string]int `json:"passThrough,omitempty"`
	// Points are the recovery points every disk of the copy has, newest
	// first, read after each round (vmpoints.go); UsableAt is the newest
	// one a test or cutover can start from (the last whole copy, even when
	// the round after it stopped part way).
	Points   []vmVMPoint `json:"points,omitempty"`
	UsableAt time.Time   `json:"usableAt,omitempty"`
	// Volumes is what each partition of the copies holds (NTFS, BitLocker
	// and so on), read from the copies after each round (vmvolumes.go).
	Volumes []vmVolumeInfo `json:"volumes,omitempty"`
	// Diag is the latest Diagnose start problem result and boot test
	// (movebatch_diagnose.go).
	Diag *mbDiag `json:"diag,omitempty"`
	// CutoverPoint makes the cutover start the new VM from an earlier
	// recovery point: the source is shut down and its last changes copied
	// as usual (kept as a point too), then the copies go back to this point
	// before the VM is created. Zero is the newest copy.
	CutoverPoint time.Time `json:"cutoverPoint,omitempty"`
	// Node is the node the operator chose for the new VM ("" picks the
	// best node at cutover, movebatch_place.go); StartedOn is the node the
	// last cutover created it on, when not the plan's own; Placement is the
	// last reading of where it can start.
	Node      string       `json:"node,omitempty"`
	StartedOn string       `json:"startedOn,omitempty"`
	Placement *mbPlacement `json:"placement,omitempty"`
	// Rebalance is the last Make room run (movebatch_rebalance.go).
	Rebalance *mbRebalanceRun `json:"rebalance,omitempty"`
	// Size is the VM's size on Hyper-V when the operator changed it
	// (movebatch_size.go); nil keeps the source's.
	Size *mbSize `json:"size,omitempty"`
	// Overrides are the plan settings this VM has its own value for
	// (movebatch_overrides.go); nil follows the plan.
	Overrides *mbOverrides `json:"overrides,omitempty"`
	// Role is the operator's choice of this VM's role ("" detects it,
	// rolecut.go): "sql", "dc", "sql,dc" or "none". A SQL Server or domain
	// controller is read in full at cutover and checked inside the new VM.
	Role string `json:"role,omitempty"`
	// CBTUntrusted says why the next round reads every block instead of
	// trusting change tracking (a round failed part way); cleared by the
	// next successful round.
	CBTUntrusted string `json:"cbtUntrusted,omitempty"`
	// ResetCBT asks the next round to turn the VMware VM's change tracking
	// off and on again before it reads every block (movebatch_resetcbt.go);
	// cleared by the next successful round.
	ResetCBT bool `json:"resetCbt,omitempty"`
	// Attention is what the last round's clean-up left on the source VM (its
	// replication snapshot still there, disks that need consolidating or run
	// on a delta), read again after the snapshot was removed
	// (vmware_cleanupcheck.go); "" when the VM was clean. The next round
	// reads every block while it is set.
	Attention string `json:"attention,omitempty"`
	// Gate is the last check of the old server before a cutover (a SQL
	// Server or domain controller, rolecut_gate.go); GateOverride is set when
	// the operator chose to cut over once without it.
	Gate *rcGate `json:"gate,omitempty"`
	// TestCheck is the SQL Server checks on the latest test VM
	// (rolecut_testvm.go); a SQL Server's cutover waits until they pass.
	TestCheck    *rcTestCheck `json:"testCheck,omitempty"`
	GateOverride time.Time    `json:"gateOverride,omitempty"`
	// testPoint is the point StartTest asks the target for (not saved).
	testPoint time.Time
	// bootTest makes StartTest build Diagnose start problem's plain boot
	// test VM instead of the plan's test VM (not saved).
	bootTest bool
}

// mbPointsTarget is a target whose copies keep recovery points.
type mbPointsTarget interface {
	// Points lists the points all of the VM's copies share.
	Points(ctx context.Context, plan *mbPlan, vm *mbVM) ([]vmVMPoint, error)
	// Revert writes the copies back to a point (vmRevertCopy).
	Revert(ctx context.Context, plan *mbPlan, vm *mbVM, at time.Time, log func(string)) error
	// DropPoints removes the copies' points once a VM runs on them.
	DropPoints(ctx context.Context, plan *mbPlan, vm *mbVM) error
}

// mbVolumesTarget reads what the partitions of a VM's copies hold.
type mbVolumesTarget interface {
	Volumes(ctx context.Context, plan *mbPlan, vm *mbVM) ([]vmVolumeInfo, error)
}

// mbPointKnown finds a recorded point of a VM by time.
func mbPointKnown(vm *mbVM, at time.Time) (vmVMPoint, bool) {
	for _, p := range vm.Points {
		if p.At.Truncate(time.Second).Equal(at.Truncate(time.Second)) {
			return p, true
		}
	}
	return vmVMPoint{}, false
}

// mbMethodOffline copies a VM only at its cutover, while it is shut down.
// It is the way to move a VM that vSphere will not let anything read while
// it runs: a VM with a virtual TPM (its own files are encrypted, so the
// export is refused, and the host locks the running disk) when VDDK is not
// set up.
const mbMethodOffline = "offline"

// mbOffline is true for a VM copied only at cutover.
func mbOffline(vm *mbVM) bool { return vm.Method == mbMethodOffline }

// mbCheckMethod refuses a method this application does not know.
func mbCheckMethod(method string) error {
	if method != "" && method != mbMethodOffline {
		return errors.New("choose live or offline copying")
	}
	return nil
}

type mbPlan struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	Server   string     `json:"server"`
	Created  time.Time  `json:"created"`
	Paused   bool       `json:"paused"`
	Settings mbSettings `json:"settings"`
	VMs      []*mbVM    `json:"vms"`
}

// mbMinSyncMinutes is the shortest sync interval: near-real-time copies
// (owner 2026-11-27) without a snapshot or checkpoint every minute. A round
// that runs longer than the interval is followed by the next after
// mbRoundGap, never two at once for one VM.
const mbMinSyncMinutes = 5

func mbValidateSettings(s *mbSettings) error {
	if err := cxCheck(s.CutoverActions); err != nil {
		return err
	}
	if cxEmpty(s.CutoverActions) && s.CutoverActions != nil && len(s.CutoverActions.DNS.Approved) == 0 {
		s.CutoverActions = nil
	}
	if err := mbCheckRenameWindow(s.RenameAfterHours); err != nil {
		return err
	}
	if s.SyncMinutes == 0 {
		s.SyncMinutes = 60
	}
	if s.SyncMinutes < mbMinSyncMinutes || s.SyncMinutes > 1440 {
		return fmt.Errorf("sync every %d to 1440 minutes", mbMinSyncMinutes)
	}
	if s.Concurrency == 0 {
		s.Concurrency = 2
	}
	if s.Concurrency < 1 || s.Concurrency > mbMaxConcurrency {
		return fmt.Errorf("copy 1 to %d VMs at once", mbMaxConcurrency)
	}
	if err := s.Throttle.Validate(); err != nil {
		return err
	}
	seen := map[int]bool{}
	for _, wave := range s.Waves {
		if wave.Wave < 0 || wave.Wave > 999 || seen[wave.Wave] {
			return errors.New("each wave limit names a different wave from 0 to 999")
		}
		seen[wave.Wave] = true
		if wave.Concurrency < 0 || wave.Concurrency > mbMaxConcurrency {
			return fmt.Errorf("a wave copies 0 (the plan's number) to %d VMs at once", mbMaxConcurrency)
		}
		if err := wave.Throttle.Validate(); err != nil {
			return fmt.Errorf("wave %d: %w", wave.Wave, err)
		}
	}
	if len(s.Waves) > 100 {
		return errors.New("a plan holds at most 100 wave limits")
	}
	if s.Points != nil {
		if err := s.Points.Validate(); err != nil {
			return err
		}
	}
	s.CopyRoot, s.VMFolder, s.TestSwitch = strings.TrimSpace(s.CopyRoot), strings.TrimSpace(s.VMFolder), strings.TrimSpace(s.TestSwitch)
	s.RemoteHost, s.Node = strings.TrimSpace(s.RemoteHost), strings.TrimSpace(s.Node)
	if len(s.TestSwitch) > 100 {
		return errors.New("the test switch name is too long")
	}
	if s.RemoteHost != "" {
		if !hvRemoteNodePattern.MatchString(s.RemoteHost) || (s.Node != "" && !hvRemoteNodePattern.MatchString(s.Node)) {
			return errors.New("the Hyper-V host or node name is not valid")
		}
		// Paths are checked as the remote host sees them.
		for _, path := range []string{s.CopyRoot, s.VMFolder} {
			if path == "" {
				continue
			}
			if _, err := hvRemoteCheckLocalPath(path); err != nil {
				return err
			}
		}
		return nil
	}
	if s.Node != "" {
		return errors.New("a node is chosen only for a plan that runs against another Hyper-V host or cluster")
	}
	if s.CopyRoot != "" && !filepath.IsAbs(s.CopyRoot) && !strings.HasPrefix(s.CopyRoot, `\\`) {
		return errors.New("choose a full path for the copied disks, or leave it empty for the host's default")
	}
	if s.VMFolder != "" && !filepath.IsAbs(s.VMFolder) && !strings.HasPrefix(s.VMFolder, `\\`) {
		return errors.New("choose a full path for the new VMs, or leave it empty for the host's default")
	}
	return nil
}

// mbRemote reports whether the plan runs against another Hyper-V host.
func mbRemote(plan *mbPlan) bool { return plan.Settings.RemoteHost != "" }

// mbRemoteCopyFolder is a VM's copy folder on the remote host: under the
// plan's copy root, else under the host's virtual hard disk folder.
func mbRemoteCopyFolder(root, hostVHDPath, vmName string) (string, error) {
	if strings.TrimSpace(root) == "" {
		root = hostVHDPath
	}
	if strings.TrimSpace(root) == "" {
		return "", errors.New("choose the folder on the Hyper-V host for the copied disks")
	}
	return hvRemoteCheckLocalPath(strings.TrimRight(hvCleanWinPath(root), `\`) + `\` + vmReplicaBaseName(vmName))
}

// mbDueNow is the next sync of a VM someone asked to sync now: before any
// sweep's clock, and shown as now.
var mbDueNow = time.Unix(1, 0).UTC()

// mbNextSync is when the VM's next round is due; zero means not scheduled.
func mbNextSync(plan *mbPlan, vm *mbVM) time.Time {
	switch vm.State {
	case mbDone, mbTesting, mbCutting, mbCopying:
		return time.Time{}
	}
	if vm.Held != "" && !vm.SyncNow {
		return vm.HeldAt.Add(pgRetryAfter)
	}
	if vm.SyncNow {
		// Asked for now: ahead of the interval and of the plan's start.
		return mbDueNow
	}
	if vm.LastAttempt.IsZero() {
		return plan.Settings.StartAt
	}
	interval := time.Duration(mbSettingsFor(plan.Settings, vm).SyncMinutes) * time.Minute
	if vm.Failures > 0 {
		// Retry a failed round sooner: 5, 10, 20 minutes..., never later
		// than the plan's interval.
		backoff := 5 * time.Minute << uint(mbMin(vm.Failures-1, 8))
		if backoff < interval {
			interval = backoff
		}
	}
	next := vm.LastAttempt.Add(interval)
	if gap := vm.LastEnded.Add(mbRoundGap); vm.Failures == 0 && gap.After(next) {
		// Short intervals: a round that ran longer than the interval is
		// followed by the next one after a short gap, not at once.
		next = gap
	}
	return next
}

// mbRoundGap is the least time between the end of a VM's round and the
// start of its next scheduled one, so a short interval never runs one
// snapshot straight after another.
const mbRoundGap = 2 * time.Minute

// mbRoundSummary says how the VM's last round read its disks, for the log.
func mbRoundSummary(vm *mbVM) string {
	text := mbViaText(vm.LastVia, vm.LastMode)
	if vm.LastTracked > 0 && vm.LastMode != "full" {
		text += ", " + vmFormatBytes(vm.LastTracked) + " reported by change tracking"
	}
	text += fmt.Sprintf(", %s read, %s written in %s.", vmFormatBytes(vm.LastRead), vmFormatBytes(vm.LastWritten), time.Duration(vm.LastSeconds)*time.Second)
	if vm.LastWhy != "" {
		text += " " + vm.LastWhy
	}
	return text
}

// mbViaText names a round's read method in plain words.
func mbViaText(via, mode string) string {
	full := strings.Contains(mode, "full")
	switch {
	case full:
		return "full read"
	case strings.Contains(mode, "seed"):
		return "first copy of the used data"
	case via == "vddk":
		return "changed blocks through VDDK"
	case via == "rct":
		return "changed blocks through Hyper-V change tracking"
	case via == "datastore":
		return "changed blocks from the datastore"
	case via == "export":
		return "changed blocks found, read through vSphere's export (streams the whole used disk)"
	case via == "file":
		return "used data read in full, only changes written"
	}
	return "changed blocks (" + via + ")"
}

func mbMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

type mbWork struct {
	Plan    *mbPlan
	VM      *mbVM
	Cutover bool
}

// mbClaim says what a sweep copies, for the page: the plans and source
// servers it uses and whether it cuts over.
type mbClaim struct {
	Plans   []string `json:"plans"`
	Servers []string `json:"servers"`
	VMs     int      `json:"vms"`
	Cutover bool     `json:"cutover"`
}

// mbClaimFor summarises a sweep's work. Caller holds r.mu.
func mbClaimFor(work []mbWork) mbClaim {
	claim := mbClaim{Plans: []string{}, Servers: []string{}}
	seen := map[string]bool{}
	for _, item := range work {
		if !seen["p|"+item.Plan.ID] {
			seen["p|"+item.Plan.ID] = true
			claim.Plans = append(claim.Plans, item.Plan.Name)
		}
		if key := "s|" + strings.ToLower(item.Plan.Server); !seen[key] {
			seen[key] = true
			claim.Servers = append(claim.Servers, item.Plan.Server)
		}
		claim.VMs++
		claim.Cutover = claim.Cutover || item.Cutover
	}
	return claim
}

// mbDue picks the work for one sweep: due cutovers first, then due copies
// by wave and name, at most each plan's and each wave's concurrency and
// limit in all. gate, when set, says why a due copy cannot start now (the
// production guard's caps); it is not asked about cutovers, whose source is
// shut down.
func mbDue(plans []*mbPlan, now time.Time, limit int, gate func(mbWork) string) []mbWork {
	work := []mbWork{}
	for _, plan := range plans {
		if plan.Paused {
			continue
		}
		cutovers, copies := []mbWork{}, []mbWork{}
		busy := 0
		waveBusy := map[int]int{}
		for _, vm := range plan.VMs {
			switch vm.State {
			case mbCopying, mbCutting:
				busy++
				waveBusy[vm.Wave]++
				continue
			case mbDone, mbTesting:
				continue
			}
			if vm.Paused {
				// Paused by itself: nothing starts, cutover included.
				continue
			}
			if mbVerifyRunning(vm) {
				// Its copies are being read back; it syncs once that ends.
				continue
			}
			if mbBootTestHolds(vm) || mbDiagBusy(vm) {
				// A boot test VM may run on children of the copies, or the
				// new VM's disk is being read; nothing writes to the
				// copies meanwhile.
				continue
			}
			if mbLeftoverBusy(vm) {
				// A VM an earlier cutover left is being removed and the
				// copies may be checked; nothing writes to them meanwhile.
				continue
			}
			if vm.Leftover != nil && (vm.CutoverAt.IsZero() || now.Before(vm.CutoverAt)) {
				// A VM of the new VM's name may run on the copies: a sync
				// would change the disks under it (Hyper-V then refuses
				// its checkpoint chain). Its cutover still runs, and stops
				// at the leftover check before anything changes.
				continue
			}
			if !vm.CutoverAt.IsZero() && !now.Before(vm.CutoverAt) && (vm.Seeded || mbOffline(vm)) {
				cutovers = append(cutovers, mbWork{Plan: plan, VM: vm, Cutover: true})
				continue
			}
			if mbOffline(vm) {
				// Copied only at its cutover, while shut down.
				continue
			}
			if next := mbNextSync(plan, vm); !now.Before(next) {
				copies = append(copies, mbWork{Plan: plan, VM: vm})
			}
		}
		order := func(list []mbWork) {
			sort.SliceStable(list, func(i, j int) bool {
				a, b := list[i].VM, list[j].VM
				if a.Wave != b.Wave {
					return a.Wave < b.Wave
				}
				if a.Seeded != b.Seeded {
					return !a.Seeded
				}
				return strings.ToLower(a.Name) < strings.ToLower(b.Name)
			})
		}
		order(cutovers)
		order(copies)
		room := plan.Settings.Concurrency - busy
		for _, item := range append(cutovers, copies...) {
			if room <= 0 || len(work) >= limit {
				if !item.Cutover {
					if room <= 0 {
						n := plan.Settings.Concurrency
						item.VM.Waiting = fmt.Sprintf("Waiting: this plan copies at most %d VM%s at once and %s running now. It starts as soon as one finishes.", n, map[bool]string{true: "", false: "s"}[n == 1], map[bool]string{true: "that one is", false: "they are"}[n == 1])
					} else {
						item.VM.Waiting = "Waiting: this computer is already running as many copies as it runs at once (Help > Settings). It starts as soon as one finishes."
					}
				}
				continue
			}
			if wave := mbWaveLimitFor(plan, item.VM.Wave); wave != nil && wave.Concurrency > 0 && waveBusy[item.VM.Wave] >= wave.Concurrency {
				if !item.Cutover {
					item.VM.Waiting = fmt.Sprintf("Waiting: wave %d copies at most %d VM%s at once.", item.VM.Wave, wave.Concurrency, map[bool]string{true: "", false: "s"}[wave.Concurrency == 1])
				}
				continue
			}
			if !item.Cutover && gate != nil {
				if why := gate(item); why != "" {
					item.VM.Waiting = why
					continue
				}
			}
			item.VM.Waiting = ""
			work = append(work, item)
			waveBusy[item.VM.Wave]++
			room--
		}
	}
	return work
}

// mbMissedCutovers cancels scheduled cutovers whose time has come while the
// VM's first copy is still unfinished: running them hours later, when the
// copy ends, could take a server down outside its maintenance window. Each
// such VM gets a note and keeps syncing. It reports whether anything changed.
func mbMissedCutovers(plans []*mbPlan, now time.Time) bool {
	changed := false
	for _, plan := range plans {
		for _, vm := range plan.VMs {
			if vm.CutoverAt.IsZero() || now.Before(vm.CutoverAt) || vm.Seeded || mbOffline(vm) || vm.State == mbDone || vm.State == mbCutting {
				continue
			}
			vm.Notes = append(vm.Notes, uiWhen(vm.CutoverAt)+": the scheduled cutover did not run because the first copy had not finished. Schedule it again.")
			vm.CutoverAt = time.Time{}
			changed = true
		}
	}
	return changed
}

// mbSummary counts a plan's VMs for the dashboard tiles.
type mbSummary struct {
	Total     int `json:"total"`
	Waiting   int `json:"waiting"`
	Copying   int `json:"copying"`
	Ready     int `json:"ready"`
	Testing   int `json:"testing"`
	Scheduled int `json:"scheduled"`
	Done      int `json:"done"`
	Failed    int `json:"failed"`
}

func mbSummarize(plan *mbPlan) mbSummary {
	s := mbSummary{Total: len(plan.VMs)}
	for _, vm := range plan.VMs {
		switch vm.State {
		case mbWaiting:
			s.Waiting++
		case mbCopying, mbCutting:
			s.Copying++
		case mbReady:
			s.Ready++
		case mbTesting:
			s.Testing++
		case mbDone:
			s.Done++
		case mbFailed:
			s.Failed++
		}
		if !vm.CutoverAt.IsZero() && vm.State != mbDone {
			s.Scheduled++
		}
	}
	return s
}

// mbTarget does the work on the target host.
type mbTarget interface {
	// Check refuses a VM the target cannot take before it joins a plan.
	Check(plan *mbPlan, vm *mbVM) error
	// Round copies the VM's disks; with cutover it shuts the guest down
	// first and verifies.
	Round(ctx context.Context, plan *mbPlan, vm *mbVM, cutover bool, throttle *vmThrottle, progress func(string, vmCopyProgress), log func(string)) (*vmMoveResult, error)
	// Create makes the new VM on the copied disks and returns its ID.
	Create(ctx context.Context, plan *mbPlan, vm *mbVM, result *vmMoveResult, log func(string)) (string, []string, error)
	StartTest(ctx context.Context, plan *mbPlan, vm *mbVM, log func(string)) (*mbTest, error)
	EndTest(ctx context.Context, plan *mbPlan, vm *mbVM, log func(string)) error
}

// mbLive is a running round's progress, kept in memory for the dashboard.
type mbLive struct {
	Started time.Time
	Cutover bool
	Disks   map[string]vmCopyProgress
	// Creating is set once a cutover's final copy is done and the new VM
	// is being created (with its cluster role and the old VM's adapters).
	Creating bool
	// Stage and StagePercent are the round's last stage report (snapshot,
	// copy, cleanup ...) and vSphere's percentage of its task (-1 none).
	Stage        string
	StagePercent int
}

type mbLiveView struct {
	Cutover   bool  `json:"cutover"`
	Percent   int   `json:"percent"`
	BytesRead int64 `json:"bytesRead"`
	// BytesPerSecond and SecondsLeft are 0 until they can be estimated.
	BytesPerSecond int64 `json:"bytesPerSecond"`
	SecondsLeft    int64 `json:"secondsLeft"`
	Elapsed        int64 `json:"elapsed"`
	// Phase is what the round does now: shutdown (a cutover shutting the
	// guest down before its final copy), copy, verify (reading the copy back,
	// VerifyPercent) or create (making the new VM after a cutover).
	Phase         string `json:"phase"`
	VerifyPercent int    `json:"verifyPercent"`
	// StagePercent is vSphere's percentage of the snapshot task while Phase
	// is snapshot (taking the round's snapshot) or cleanup (removing it,
	// which consolidates what changed meanwhile); -1 until it reports.
	StagePercent int `json:"stagePercent"`
	// While Phase is verify: bytes read back and checked of all the new
	// disks, the read-back speed and the time it still needs.
	VerifyBytes          int64 `json:"verifyBytes,omitempty"`
	VerifyTotalBytes     int64 `json:"verifyTotalBytes,omitempty"`
	VerifyBytesPerSecond int64 `json:"verifyBytesPerSecond,omitempty"`
	VerifySecondsLeft    int64 `json:"verifySecondsLeft,omitempty"`
	// Stopping says the round was asked to stop and is cleaning up (its
	// snapshot or checkpoint is being removed): "pause" or "install".
	Stopping string `json:"stopping,omitempty"`
}

func (l *mbLive) view(now time.Time) mbLiveView {
	v := mbLiveView{Cutover: l.Cutover, Elapsed: int64(now.Sub(l.Started).Seconds()), StagePercent: -1}
	chunks, done := 0, 0
	for _, p := range l.Disks {
		chunks += p.Chunks
		done += p.Done
		v.BytesRead += p.BytesRead
	}
	if chunks > 0 {
		v.Percent = done * 100 / chunks
	}
	if v.Elapsed > 0 {
		v.BytesPerSecond = v.BytesRead / v.Elapsed
		if done > 0 && done < chunks {
			v.SecondsLeft = int64(float64(v.Elapsed) * float64(chunks-done) / float64(done))
		}
	}
	verifyTotal, verifyDone := 0, 0
	var verifyBytes, verifyTotalBytes int64
	var verifyStarted time.Time
	for _, p := range l.Disks {
		if p.VerifyTotal > 0 {
			verifyTotal += p.VerifyTotal
			verifyDone += p.VerifyDone
			verifyBytes += p.VerifyBytes
			if p.VerifyTotalBytes > 0 {
				verifyTotalBytes += p.VerifyTotalBytes
			} else {
				verifyTotalBytes += int64(p.VerifyTotal) * vmCopyChunkSize
			}
			if !p.VerifyStarted.IsZero() && (verifyStarted.IsZero() || p.VerifyStarted.Before(verifyStarted)) {
				verifyStarted = p.VerifyStarted
			}
		} else if p.Done >= p.Chunks && p.Chunks > 0 && l.Cutover {
			// A disk whose verify has not started yet still counts.
			verifyTotal += p.Chunks
			verifyTotalBytes += int64(p.Chunks) * vmCopyChunkSize
		}
	}
	switch {
	case l.Creating:
		v.Phase = "create"
		v.SecondsLeft = 0
	case l.Stage == "snapshot" || l.Stage == "cleanup":
		v.Phase, v.StagePercent = l.Stage, l.StagePercent
		v.SecondsLeft = 0
	case verifyDone > 0 || (verifyTotal > 0 && anyVerifying(l.Disks)):
		v.Phase = "verify"
		v.VerifyPercent = verifyDone * 100 / verifyTotal
		v.SecondsLeft = 0
		v.VerifyBytes, v.VerifyTotalBytes = verifyBytes, verifyTotalBytes
		v.VerifyBytesPerSecond, v.VerifySecondsLeft = vmVerifyRate(verifyBytes, verifyTotalBytes, verifyStarted, now)
	case l.Cutover && chunks == 0:
		v.Phase = "shutdown"
	default:
		v.Phase = "copy"
	}
	return v
}

// vmVerifyRate is the read-back speed since started and the time the rest
// needs at that speed; both are 0 until a second has passed.
func vmVerifyRate(done, total int64, started, now time.Time) (perSecond, secondsLeft int64) {
	if started.IsZero() || done <= 0 {
		return 0, 0
	}
	elapsed := now.Sub(started).Seconds()
	if elapsed < 1 {
		return 0, 0
	}
	rate := float64(done) / elapsed
	perSecond = int64(rate)
	if total > done && rate > 0 {
		secondsLeft = int64(float64(total-done)/rate + 0.5)
	}
	return perSecond, secondsLeft
}

func anyVerifying(disks map[string]vmCopyProgress) bool {
	for _, p := range disks {
		if p.VerifyTotal > 0 {
			return true
		}
	}
	return false
}

// mbRunner owns the plans of this computer.
type mbRunner struct {
	mu     sync.Mutex
	path   string
	plans  []*mbPlan
	target mbTarget
	// windowTried holds the rollback windows whose rename was started
	// (movebatch_window.go), once per run.
	windowTried map[string]bool
	// claim marks a sweep as copying, so steps that would change the same
	// VMs or the session wait; it returns a reason when it cannot start.
	claim func(mbClaim) (release func(), reason string)
	// reclaim, when set, updates the claim shown while work runs, as
	// later sweeps add VMs to it.
	reclaim func(mbClaim)
	log     func(string)
	// logVM, when set, also gets each line about one VM (its own log).
	logVM func(vm, text string)
	// act, when set, records the outcome of a cutover among the VM's
	// recent actions (vmactions.go).
	act func(vm, plan, result, text string)
	now func() time.Time
	// diagPoll, when set, is how often a boot test asks the host (tests).
	diagPoll  time.Duration
	live      map[string]*mbLive
	throttles map[string]*vmThrottle
	cancels   map[string]context.CancelFunc
	// rounds holds each running copy round's own cancel by plan|VM, so
	// pausing one VM or installing an update stops that round alone
	// (cutovers have none: they are never stopped). stopping says why a
	// round was asked to stop ("pause" or "install") until it has.
	rounds   map[string]context.CancelFunc
	stopping map[string]string
	// holding, while set, keeps sweeps from starting anything and is the
	// reason they give (an update install waiting for rounds to stop).
	holding string
	// running counts the rounds and cutovers running now, in all and per
	// plan. Sweeps overlap: a long first copy never keeps another VM's
	// scheduled sync from starting (2026-11-30, MCHCAI waited behind a
	// 46-minute seed and never synced).
	running     int
	planRunning map[string]int
	active      map[string]mbWork
	// release ends the claim held while anything runs.
	release  func()
	claiming bool
	// planContexts are the contexts behind cancels.
	planContexts map[string]context.Context
	// blocked says why the last sweep could not start (another step, no
	// vSphere session); shown on the dashboard.
	blocked string
	// ready reports whether the target can run work now (a live session
	// for the plan's server); "" means yes.
	ready func(plan *mbPlan) string
	// wake is called by Sync now before the plan's ready reason is read,
	// so a plan run against another Hyper-V host can connect to it again
	// at once (connectPlanHostAgain). It must not lock the runner.
	wake func(plan *mbPlan)
	// guard is the production guard (copy caps, global bandwidth); locate
	// names where a VM is read and written for its caps. Both may be nil.
	guard  *pgGuard
	locate func(plan *mbPlan, vm *mbVM) pgSlotKeys
	// hooks run the plan's cutover actions that come before the cutover
	// (the operator's script); nil runs none.
	hooks mbHooks
	// onAgain, when set, is told that a rolled-back VM migrates again (its
	// old fix-up result no longer applies). It must not lock the runner.
	onAgain func(vm string)
}

// mbHooks run a plan's cutover actions around one VM's cutover.
type mbHooks interface {
	// BeforeCutover runs before the guest is shut down; an error stops the
	// cutover with nothing changed on the source.
	BeforeCutover(ctx context.Context, plan *mbPlan, vm *mbVM, log func(string)) error
}

func newMBRunner(path string, target mbTarget) *mbRunner {
	return &mbRunner{path: path, target: target, now: time.Now, log: func(string) {}, live: map[string]*mbLive{}, throttles: map[string]*vmThrottle{}, cancels: map[string]context.CancelFunc{}, rounds: map[string]context.CancelFunc{}, stopping: map[string]string{}, planRunning: map[string]int{}, active: map[string]mbWork{},
		claim: func(mbClaim) (func(), string) { return func() {}, "" }, ready: func(*mbPlan) string { return "" }}
}

func mbNewID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Load reads the saved plans. A round or cutover that was running when the
// application stopped is shown as failed so it is retried, never as done.
func (r *mbRunner) Load() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	raw, err := os.ReadFile(r.path)
	if os.IsNotExist(err) {
		r.plans = []*mbPlan{}
		return nil
	}
	if err != nil {
		return err
	}
	plans := []*mbPlan{}
	if err := json.Unmarshal(raw, &plans); err != nil {
		return fmt.Errorf("%s: %w", r.path, err)
	}
	for _, plan := range plans {
		for _, vm := range plan.VMs {
			if mbVerifyRunning(vm) {
				vm.Verify = &mbVerify{Started: vm.Verify.Started, Ended: vm.Verify.Started, Summary: "The application stopped while the copy was being verified; verify it again."}
			}
			switch vm.State {
			case mbCopying:
				vm.State, vm.Error = mbFailed, "The application stopped while this VM was being copied; the next round resumes where it stopped."
			case mbCutting:
				// Never retried by itself: the guest may be shut down.
				vm.State, vm.CutoverAt = mbFailed, time.Time{}
				vm.Error = "The application stopped during the cutover. Check the source VM, then cut over again."
			}
		}
	}
	mbRollbackInterrupted(plans)
	mbRebalanceInterrupted(plans)
	mbLeftoverInterrupted(plans)
	mbDiagInterrupted(plans)
	mbMarkAdoptableAll(plans)
	r.plans = plans
	return nil
}

// Caller holds r.mu.
func (r *mbRunner) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(r.path), 0700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(r.plans, "", "  ")
	if err != nil {
		return err
	}
	if previous, err := os.ReadFile(r.path); err == nil {
		raw = mbKeepUnknownFields(raw, previous)
	}
	return replWriteFileAtomic(r.path, raw)
}

// Caller holds r.mu.
func (r *mbRunner) planLocked(id string) (*mbPlan, error) {
	for _, plan := range r.plans {
		if plan.ID == id {
			return plan, nil
		}
	}
	return nil, errors.New("that migration plan no longer exists")
}

func mbFindVM(plan *mbPlan, id string) *mbVM {
	for _, vm := range plan.VMs {
		if vm.ID == id {
			return vm
		}
	}
	return nil
}

// IsRemote reports whether the plan runs against another Hyper-V host.
func (r *mbRunner) IsRemote(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	return err == nil && mbRemote(plan)
}

// Create adds a plan of the given VMs.
func (r *mbRunner) Create(name, server string, settings mbSettings, vms []mbVM) (*mbPlan, error) {
	name = strings.TrimSpace(name)
	if !replVMNamePattern.MatchString(name) {
		return nil, errors.New("name the plan with letters, digits, spaces, dots, dashes, underscores or brackets")
	}
	if err := mbValidateSettings(&settings); err != nil {
		return nil, err
	}
	if len(vms) == 0 {
		return nil, errors.New("choose at least one VM for the plan")
	}
	if len(vms) > mbMaxVMs {
		return nil, fmt.Errorf("a plan holds at most %d VMs", mbMaxVMs)
	}
	plan := &mbPlan{ID: mbNewID(), Name: name, Server: server, Created: r.now().UTC(), Settings: settings}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.plans) >= mbMaxPlans {
		return nil, fmt.Errorf("there are already %d plans; delete a finished one first", mbMaxPlans)
	}
	inPlan := map[string]string{}
	for _, other := range r.plans {
		if strings.EqualFold(other.Name, name) {
			return nil, errors.New("a plan with that name already exists")
		}
		if !strings.EqualFold(other.Server, server) {
			continue
		}
		for _, vm := range other.VMs {
			if vm.State != mbDone {
				inPlan[vm.ID] = other.Name
			}
		}
	}
	seen := map[string]bool{}
	for _, item := range vms {
		if seen[item.ID] {
			continue
		}
		seen[item.ID] = true
		if owner, ok := inPlan[item.ID]; ok {
			return nil, fmt.Errorf("%s is already in the plan %s", item.Name, owner)
		}
		if err := mbCheckMethod(item.Method); err != nil {
			return nil, fmt.Errorf("%s: %v", item.Name, err)
		}
		if err := mbCheckRDM(item.RDM, item.PassThrough); err != nil {
			return nil, fmt.Errorf("%s: %v", item.Name, err)
		}
		vm := &mbVM{ID: item.ID, Name: item.Name, Wave: item.Wave, State: mbWaiting, Method: item.Method, RDM: item.RDM, PassThrough: item.PassThrough}
		if err := r.target.Check(plan, vm); err != nil {
			return nil, fmt.Errorf("%s: %v", item.Name, err)
		}
		plan.VMs = append(plan.VMs, vm)
	}
	if actions := plan.Settings.CutoverActions; actions != nil {
		kept := actions.VMs[:0]
		for _, vm := range actions.VMs {
			if mbFindVM(plan, vm.VMID) != nil {
				kept = append(kept, vm)
			}
		}
		actions.VMs = kept
	}
	r.plans = append(r.plans, plan)
	if err := r.saveLocked(); err != nil {
		r.plans = r.plans[:len(r.plans)-1]
		return nil, err
	}
	r.log(fmt.Sprintf("Created the migration plan %s with %d VMs.", plan.Name, len(plan.VMs)))
	return plan, nil
}

// Update changes a plan's settings; running rounds keep theirs and the
// throttle changes at once.
func (r *mbRunner) Update(id string, settings mbSettings) error {
	if err := mbValidateSettings(&settings); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return err
	}
	if settings.CutoverActions == nil {
		// The settings form does not carry them: they change through
		// SetCutoverActions.
		settings.CutoverActions = plan.Settings.CutoverActions
	}
	if !strings.EqualFold(settings.RemoteHost, plan.Settings.RemoteHost) {
		return errors.New("the Hyper-V host a plan runs against cannot change; make a new plan for another host")
	}
	for _, vm := range plan.VMs {
		if vm.State != mbWaiting && vm.State != mbDone && !strings.EqualFold(settings.CopyRoot, plan.Settings.CopyRoot) {
			return errors.New("the copied disks' folder cannot change once VMs have been copied; make a new plan for another folder")
		}
		if vm.State != mbWaiting && vm.State != mbDone && !strings.EqualFold(settings.Node, plan.Settings.Node) {
			return errors.New("the node cannot change once VMs have been copied; make a new plan for another node")
		}
	}
	plan.Settings = settings
	if t := r.throttles[plan.ID]; t != nil {
		t.SetSchedule(settings.Throttle)
	}
	return r.saveLocked()
}

// SetPaused pauses or resumes a plan. Pausing stops copy rounds (they
// resume where they stopped); a running cutover always finishes.
func (r *mbRunner) SetPaused(id string, paused bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return err
	}
	plan.Paused = paused
	if paused {
		for _, vm := range plan.VMs {
			r.stopRoundLocked(plan.ID, vm.ID, "pause")
		}
	}
	if cancel := r.cancels[plan.ID]; paused && cancel != nil {
		cancel()
		// Work started after a resume gets a new context.
		delete(r.cancels, plan.ID)
	}
	return r.saveLocked()
}

// SetWave puts VMs of a plan in a wave (0 for none). Cutovers run in wave
// order; nothing else changes.
func (r *mbRunner) SetWave(id string, ids []string, wave int) error {
	if wave < 0 || wave > 99 {
		return errors.New("choose a wave from 0 to 99")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return err
	}
	for _, vmID := range ids {
		vm := mbFindVM(plan, vmID)
		if vm == nil {
			return errors.New("a chosen VM is no longer in the plan")
		}
		vm.Wave = wave
	}
	return r.saveLocked()
}

// WaitingServers lists, in plan order and once each, the servers of plans
// that are not paused, still have VMs to move and cannot run now (most
// often because the vCenter sign-in is gone after a restart).
func (r *mbRunner) WaitingServers() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	seen, list := map[string]bool{}, []string{}
	for _, plan := range r.plans {
		if plan.Paused || seen[strings.ToLower(plan.Server)] || r.ready == nil || r.ready(plan) == "" {
			continue
		}
		open := false
		for _, vm := range plan.VMs {
			if vm.State != mbDone {
				open = true
			}
		}
		if open {
			seen[strings.ToLower(plan.Server)] = true
			list = append(list, plan.Server)
		}
	}
	return list
}

// WaitingRemoteHosts lists, once each, the Hyper-V hosts of plans run from
// an admin computer that are not paused, still have VMs to move and cannot
// run now, so the application can connect to them again by itself.
func (r *mbRunner) WaitingRemoteHosts() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	seen, list := map[string]bool{}, []string{}
	for _, plan := range r.plans {
		host := plan.Settings.RemoteHost
		if host == "" || plan.Paused || seen[strings.ToLower(host)] || r.ready == nil || r.ready(plan) == "" {
			continue
		}
		for _, vm := range plan.VMs {
			if vm.State != mbDone {
				seen[strings.ToLower(host)] = true
				list = append(list, host)
				break
			}
		}
	}
	return list
}

// mbSyncAnswer says what a Sync now press did: how many VMs were asked
// for, why the others were not, and why the plan cannot copy right now.
type mbSyncAnswer struct {
	Queued  int      `json:"queued"`
	Skipped []string `json:"skipped,omitempty"`
	Waiting string   `json:"waiting,omitempty"`
	Paused  bool     `json:"paused,omitempty"`
}

// mbSyncSkipReason says why Sync now leaves a VM alone, or "".
func mbSyncSkipReason(vm *mbVM) string {
	if vm.Paused && vm.State != mbDone {
		return vm.Name + " is paused; resume it to sync"
	}
	if mbBootTestHolds(vm) || mbDiagBusy(vm) {
		return vm.Name + " is being checked (Diagnose start problem); it syncs when that ends"
	}
	if vm.Leftover != nil {
		return vm.Name + " does not sync while a VM named " + vm.Name + " is on the Hyper-V host, because it may run on the copies"
	}
	if mbOffline(vm) {
		return vm.Name + " copies at its cutover"
	}
	switch vm.State {
	case mbWaiting, mbReady, mbFailed:
		return ""
	case mbCopying:
		return vm.Name + " is copying now"
	case mbTesting:
		return vm.Name + " has a test VM running"
	case mbCutting:
		return vm.Name + " is being cut over"
	case mbDone:
		return vm.Name + " is already cut over"
	}
	return vm.Name + " cannot sync now"
}

// SyncNow asks for a round of the given VMs (all when empty) at the next
// sweep, ahead of their interval and the plan's start time.
func (r *mbRunner) SyncNow(id string, ids []string) error {
	_, err := r.SyncRequest(id, ids)
	return err
}

// SyncRequest is SyncNow with an answer the page shows at once, so a press
// never looks like it did nothing: the VMs asked for, the ones left alone
// and why, and what keeps the plan from copying (a missing sign-in).
func (r *mbRunner) SyncRequest(id string, ids []string) (mbSyncAnswer, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	answer := mbSyncAnswer{}
	plan, err := r.planLocked(id)
	if err != nil {
		return answer, err
	}
	want := map[string]bool{}
	for _, v := range ids {
		want[v] = true
	}
	for _, vm := range plan.VMs {
		if len(want) != 0 && !want[vm.ID] {
			continue
		}
		if why := mbSyncSkipReason(vm); why != "" {
			answer.Skipped = append(answer.Skipped, why)
			continue
		}
		vm.SyncNow = true
		answer.Queued++
	}
	answer.Paused = plan.Paused
	if !plan.Paused && answer.Queued > 0 && r.wake != nil {
		r.wake(plan)
	}
	if !plan.Paused && r.ready != nil {
		answer.Waiting = r.ready(plan)
	}
	return answer, r.saveLocked()
}

// mbCanCutOver says why a VM cannot be scheduled for cutover, or "".
func mbCanCutOver(vm *mbVM) string {
	switch {
	case mbRolledBackHeld(vm):
		return vm.Name + " was rolled back; use Migrate again first"
	case vm.State == mbDone:
		return vm.Name + " is already cut over"
	case vm.State == mbTesting:
		return vm.Name + " has a test VM running; end the test first"
	case vm.State == mbCutting:
		return vm.Name + " is being cut over"
	case mbLeftoverBusy(vm):
		return vm.Name + " is being cleaned up; it cuts over when that ends"
	case mbBootTestHolds(vm) || mbDiagBusy(vm):
		return vm.Name + " is being checked (Diagnose start problem); cut it over when that ends"
	case !vm.Seeded && !mbOffline(vm):
		return vm.Name + " has not finished its first copy yet"
	}
	return ""
}

// SetMethod chooses how the given VMs are copied (mbCheckMethod). A VM
// being copied, cut over or tested keeps its method until that ends.
// Switching to offline clears a failed round (nothing more is copied until
// the cutover); switching back to live asks for a round at once.
// SetCutoverActions replaces a plan's cutover actions. VMs already cutting
// over keep the actions they started with.
func (r *mbRunner) SetCutoverActions(id string, actions *cxSettings) error {
	if err := cxCheck(actions); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return err
	}
	for _, vm := range actions.VMs {
		if mbFindVM(plan, vm.VMID) == nil {
			return errors.New(vmNonEmpty(vm.Name, vm.VMID) + " is not in the plan")
		}
	}
	if cxEmpty(actions) && len(actions.DNS.Approved) == 0 {
		actions = nil
	}
	plan.Settings.CutoverActions = actions
	r.log(fmt.Sprintf("%s: the cutover actions were changed.", plan.Name))
	r.saveLocked()
	return nil
}

func (r *mbRunner) SetMethod(id string, ids []string, method string) error {
	if err := mbCheckMethod(method); err != nil {
		return err
	}
	if len(ids) == 0 {
		return errors.New("choose the VMs")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return err
	}
	chosen := []*mbVM{}
	for _, vmID := range ids {
		vm := mbFindVM(plan, vmID)
		if vm == nil {
			return errors.New("a chosen VM is no longer in the plan")
		}
		switch vm.State {
		case mbDone:
			return errors.New(vm.Name + " is already cut over")
		case mbCutting:
			return errors.New(vm.Name + " is being cut over")
		case mbCopying:
			return errors.New(vm.Name + " is being copied; change it when the round ends")
		case mbTesting:
			return errors.New(vm.Name + " has a test VM running; end the test first")
		}
		chosen = append(chosen, vm)
	}
	for _, vm := range chosen {
		if vm.Method == method {
			continue
		}
		vm.Method = method
		if method == mbMethodOffline {
			vm.SyncNow, vm.Error, vm.Failures = false, "", 0
			if vm.State == mbFailed {
				vm.State = mbWaiting
				if vm.Seeded {
					vm.State = mbReady
				}
			}
			r.log(fmt.Sprintf("%s: %s is now copied at its cutover, while shut down.", plan.Name, vm.Name))
			r.vmOnly(vm.Name, "is now copied at its cutover, while shut down (plan "+plan.Name+").")
		} else {
			vm.SyncNow = true
			r.log(fmt.Sprintf("%s: %s is now copied while it runs.", plan.Name, vm.Name))
			r.vmOnly(vm.Name, "is now copied while it runs (plan "+plan.Name+").")
		}
	}
	return r.saveLocked()
}

// SetRDM chooses whether a VM's physical-mode RDMs stay out of its copies
// and which host disks are passed through for them at cutover (vmrdm.go).
// Leaving them out changes which disks are copied, so it can change only
// before the first copy; the pass-through disks can change until cutover.
func (r *mbRunner) SetRDM(id, vmID, mode string, passThrough map[string]int) error {
	if err := mbCheckRDM(mode, passThrough); err != nil {
		return err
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
	switch vm.State {
	case mbDone:
		return errors.New(vm.Name + " is already cut over")
	case mbCutting:
		return errors.New(vm.Name + " is being cut over")
	case mbCopying:
		return errors.New(vm.Name + " is being copied; change it when the round ends")
	}
	if mode != vm.RDM && (vm.Seeded || len(vm.Disks) > 0 || vm.CopyFolder != "") {
		return errors.New(vm.Name + " already has copies made with its disks as they are; remove it from the plan and add it again to change which disks are copied")
	}
	if mode != vm.RDM && r.target != nil {
		old := vm.RDM
		vm.RDM = mode
		if err := r.target.Check(plan, vm); err != nil {
			vm.RDM = old
			return err
		}
	}
	vm.RDM = mode
	vm.PassThrough = nil
	if len(passThrough) > 0 {
		vm.PassThrough = map[string]int{}
		for label, number := range passThrough {
			vm.PassThrough[label] = number
		}
	}
	text := "copies every disk"
	if mode == mbRDMLeave {
		text = fmt.Sprintf("leaves its physical-mode RDMs out of the copy, with %d pass-through disk(s) at cutover", len(passThrough))
	}
	r.log(fmt.Sprintf("%s: %s %s.", plan.Name, vm.Name, text))
	r.vmOnly(vm.Name, text+" (plan "+plan.Name+").")
	return r.saveLocked()
}

// ScheduleCutover sets (or with a zero time clears) the cutover time of the
// given VMs. A time in the past means now.
func (r *mbRunner) ScheduleCutover(id string, ids []string, at time.Time) error {
	return r.ScheduleCutoverAt(id, ids, at, time.Time{})
}

// ScheduleCutoverAt also chooses the recovery point the new VM starts from
// (zero: the newest copy, the usual cutover). A point is for one VM at a
// time, because each VM's points have their own times.
func (r *mbRunner) ScheduleCutoverAt(id string, ids []string, at, point time.Time) error {
	if len(ids) == 0 {
		return errors.New("choose the VMs to cut over")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return err
	}
	chosen := []*mbVM{}
	for _, vmID := range ids {
		vm := mbFindVM(plan, vmID)
		if vm == nil {
			return errors.New("a chosen VM is no longer in the plan")
		}
		if !at.IsZero() {
			// A cutover may be scheduled before the first copy finishes,
			// so a whole migration can be set up at once; if the copy is
			// still not finished when the time comes, the cutover is
			// cancelled (mbMissedCutovers), never run late.
			if why := mbCanCutOver(vm); why != "" && !(vm.State != mbDone && vm.State != mbTesting && vm.State != mbCutting && !vm.Seeded && at.After(r.now())) {
				return errors.New(why)
			}
		}
		chosen = append(chosen, vm)
	}
	if !point.IsZero() && !at.IsZero() {
		if len(chosen) != 1 {
			return errors.New("choose one VM to cut over to an earlier recovery point")
		}
		vm := chosen[0]
		found, ok := mbPointKnown(vm, point)
		switch {
		case mbOffline(vm):
			return errors.New(vm.Name + " is copied at its cutover only, so it has no earlier recovery points")
		case !ok:
			return errors.New("the recovery point of " + uiWhen(point) + " is no longer kept; choose another")
		case found.Latest:
			point = time.Time{}
		}
	}
	for _, vm := range chosen {
		vm.CutoverAt, vm.CutoverPoint = at.UTC(), point.UTC()
		if at.IsZero() {
			vm.CutoverAt, vm.CutoverPoint = time.Time{}, time.Time{}
		}
		if point.IsZero() {
			vm.CutoverPoint = time.Time{}
		}
	}
	if !at.IsZero() {
		r.log(fmt.Sprintf("%s: %d VM(s) scheduled to cut over at %s.", plan.Name, len(chosen), uiWhen(at)))
	}
	return r.saveLocked()
}

// Remove takes VMs out of a plan, or deletes the plan when ids is empty.
// Nothing on the source or the target is changed; copied disks stay.
func (r *mbRunner) Remove(id string, ids []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return err
	}
	want := map[string]bool{}
	for _, v := range ids {
		want[v] = true
	}
	keep := []*mbVM{}
	for _, vm := range plan.VMs {
		if len(want) == 0 || want[vm.ID] {
			switch vm.State {
			case mbCopying, mbCutting:
				return errors.New(vm.Name + " is being copied; pause the plan and wait for the round to stop first")
			case mbTesting:
				return errors.New(vm.Name + " has a test VM running; end the test first")
			}
			continue
		}
		keep = append(keep, vm)
	}
	if len(want) == 0 {
		list := []*mbPlan{}
		for _, other := range r.plans {
			if other != plan {
				list = append(list, other)
			}
		}
		r.plans = list
		delete(r.throttles, plan.ID)
		r.log("Deleted the migration plan " + plan.Name + ". Copied disks were left in place.")
	} else {
		plan.VMs = keep
	}
	return r.saveLocked()
}

func (r *mbRunner) throttleLocked(plan *mbPlan) *vmThrottle {
	t := r.throttles[plan.ID]
	if t == nil {
		t = newVMThrottle(plan.Settings.Throttle)
		r.throttles[plan.ID] = t
	}
	return t
}

// waveThrottleLocked is the throttle of the VM's wave on top of the plan's
// (one per wave, shared by the wave's VMs), or the plan's alone.
func (r *mbRunner) waveThrottleLocked(plan *mbPlan, wave int) *vmThrottle {
	planThrottle := r.throttleLocked(plan)
	limit := mbWaveLimitFor(plan, wave)
	if limit == nil {
		return planThrottle
	}
	key := fmt.Sprintf("%s|wave%d", plan.ID, wave)
	t := r.throttles[key]
	if t == nil {
		t = newVMThrottle(limit.Throttle)
		r.throttles[key] = t
	} else {
		t.SetSchedule(limit.Throttle)
	}
	return vmThrottleAll(planThrottle, t)
}

// maxCopiesLocked is how many copies the sweep may start in all.
func (r *mbRunner) maxCopies() int {
	if r.guard == nil {
		return mbMaxConcurrency
	}
	return r.guard.Settings().MaxCopies
}

// gate asks the production guard's caps about one due copy.
func (r *mbRunner) gate() func(mbWork) string {
	if r.guard == nil {
		return nil
	}
	planner := r.guard.Planner()
	return func(item mbWork) string {
		keys := pgSlotKeys{}
		if r.locate != nil {
			keys = r.locate(item.Plan, item.VM)
		}
		return planner.Try(keys)
	}
}

// Sweep starts the work due now and returns when that work has finished.
// Sweeps overlap: work already running is left alone (mbDue skips VMs being
// copied and counts them against each plan's concurrency), and the copies a
// sweep may start are what is left of this computer's limit.
func (r *mbRunner) Sweep() {
	r.mu.Lock()
	if r.claiming {
		r.mu.Unlock()
		return
	}
	if r.holding != "" {
		// An update install stopped the copies and waits to restart.
		r.blocked = r.holding
		r.mu.Unlock()
		return
	}
	now := r.now()
	if mbMissedCutovers(r.plans, now) {
		r.saveLocked()
	}
	ready := []*mbPlan{}
	r.blocked = ""
	for _, plan := range r.plans {
		if why := r.ready(plan); why != "" {
			if !plan.Paused && len(mbDue([]*mbPlan{plan}, now, mbMaxConcurrency, nil)) > 0 {
				r.blocked = why
			}
			continue
		}
		ready = append(ready, plan)
	}
	limit := r.maxCopies() - r.running
	if limit < 0 {
		limit = 0
	}
	work := mbDue(ready, now, limit, r.gate())
	if len(work) == 0 {
		r.mu.Unlock()
		return
	}
	update := false
	if r.running == 0 {
		claim := mbClaimFor(work)
		// Reserve the VMs while the claim is asked for, so an overlapping
		// sweep never picks them too.
		for _, item := range work {
			r.active[item.Plan.ID+"|"+item.VM.ID] = item
		}
		r.running += len(work)
		r.claiming = true
		r.mu.Unlock()
		release, reason := r.claim(claim)
		r.mu.Lock()
		r.claiming = false
		if reason != "" {
			for _, item := range work {
				delete(r.active, item.Plan.ID+"|"+item.VM.ID)
			}
			r.running -= len(work)
			r.blocked = reason
			r.mu.Unlock()
			return
		}
		r.release = release
	} else {
		for _, item := range work {
			r.active[item.Plan.ID+"|"+item.VM.ID] = item
		}
		r.running += len(work)
		update = r.reclaim != nil
	}
	contexts := map[string]context.Context{}
	for _, item := range work {
		id := item.Plan.ID
		r.planRunning[id]++
		if contexts[id] == nil {
			if r.cancels[id] == nil {
				ctx, cancel := context.WithCancel(context.Background())
				r.cancels[id] = cancel
				r.contexts()[id] = ctx
			}
			contexts[id] = r.contexts()[id]
		}
	}
	for _, item := range work {
		item.VM.State = mbCopying
		if item.Cutover {
			item.VM.State = mbCutting
		}
		item.VM.LastAttempt, item.VM.SyncNow, item.VM.Error, item.VM.Waiting = now.UTC(), false, "", ""
		r.live[item.Plan.ID+"|"+item.VM.ID] = &mbLive{Started: now, Cutover: item.Cutover, Disks: map[string]vmCopyProgress{}}
	}
	r.saveLocked()
	var claim mbClaim
	if update {
		claim = r.claimLocked()
	}
	r.mu.Unlock()
	if update {
		r.reclaim(claim)
	}

	var wait sync.WaitGroup
	for _, item := range work {
		ctx := contexts[item.Plan.ID]
		if !item.Cutover {
			var cancel context.CancelFunc
			ctx, cancel = context.WithCancel(ctx)
			r.mu.Lock()
			r.roundsMap()[item.Plan.ID+"|"+item.VM.ID] = cancel
			r.mu.Unlock()
		}
		wait.Add(1)
		go func(item mbWork, ctx context.Context) {
			defer wait.Done()
			r.run(ctx, item)
			r.finish(item)
		}(item, ctx)
	}
	wait.Wait()
}

// roundsMap returns r.rounds, made when a test built the runner by hand.
// Caller holds r.mu.
func (r *mbRunner) roundsMap() map[string]context.CancelFunc {
	if r.rounds == nil {
		r.rounds = map[string]context.CancelFunc{}
	}
	if r.stopping == nil {
		r.stopping = map[string]string{}
	}
	return r.rounds
}

// stopRoundLocked stops the running copy round of one VM, if any, and
// says why; a cutover has no round cancel and is never stopped. It
// reports whether a round was asked to stop. Caller holds r.mu.
func (r *mbRunner) stopRoundLocked(planID, vmID, why string) bool {
	key := planID + "|" + vmID
	cancel := r.roundsMap()[key]
	if cancel == nil {
		return false
	}
	cancel()
	if r.stopping[key] == "" {
		r.stopping[key] = why
	}
	return true
}

// contexts holds each plan's running context beside its cancel. Caller
// holds r.mu.
func (r *mbRunner) contexts() map[string]context.Context {
	if r.planContexts == nil {
		r.planContexts = map[string]context.Context{}
	}
	return r.planContexts
}

// finish counts one item of work as ended: the plan's context goes when its
// last item ends, the claim when the last item of all ends.
func (r *mbRunner) finish(item mbWork) {
	r.mu.Lock()
	id := item.Plan.ID
	delete(r.active, id+"|"+item.VM.ID)
	if cancel := r.roundsMap()[id+"|"+item.VM.ID]; cancel != nil {
		cancel()
	}
	delete(r.rounds, id+"|"+item.VM.ID)
	delete(r.stopping, id+"|"+item.VM.ID)
	r.running--
	if r.planRunning[id]--; r.planRunning[id] <= 0 {
		delete(r.planRunning, id)
		if cancel := r.cancels[id]; cancel != nil {
			cancel()
		}
		delete(r.cancels, id)
		delete(r.contexts(), id)
	}
	var release func()
	var claim *mbClaim
	if r.running <= 0 {
		r.running = 0
		release, r.release = r.release, nil
	} else if r.reclaim != nil {
		c := r.claimLocked()
		claim = &c
	}
	r.saveLocked()
	r.mu.Unlock()
	if claim != nil {
		r.reclaim(*claim)
	}
	if release != nil {
		release()
	}
}

// claimLocked summarises everything running now. Caller holds r.mu.
func (r *mbRunner) claimLocked() mbClaim {
	keys := make([]string, 0, len(r.active))
	for key := range r.active {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	work := make([]mbWork, 0, len(keys))
	for _, key := range keys {
		work = append(work, r.active[key])
	}
	return mbClaimFor(work)
}

// run does one VM's round or cutover and records the outcome.
func (r *mbRunner) run(ctx context.Context, item mbWork) {
	plan, vm := item.Plan, item.VM
	key := plan.ID + "|" + vm.ID
	r.mu.Lock()
	throttle := r.waveThrottleLocked(plan, vm.Wave)
	snapshot := mbPlanFor(plan, vm)
	vmCopy := *vm
	r.mu.Unlock()
	log := func(text string) { r.logFor(vmCopy.Name, text) }
	// copying is set once the round reached the disks: only a round that
	// failed after that leaves change tracking untrusted (rolecut.go).
	copying := false
	progress := func(disk string, p vmCopyProgress) {
		r.mu.Lock()
		copying = true
		if live := r.live[key]; live != nil {
			live.Disks[disk] = p
		}
		r.mu.Unlock()
	}
	stage := func(name, detail string) {
		r.mu.Lock()
		if live := r.live[key]; live != nil {
			live.Stage, live.StagePercent = name, vmStagePercentOf(detail)
		}
		r.mu.Unlock()
	}
	ctx = vmWithStage(ctx, stage)
	// Every block is read instead of trusting change tracking after a
	// failed round, and at the cutover of a SQL Server or domain controller.
	fullWhy := vmCopy.CBTUntrusted
	if item.Cutover && !snapshot.Settings.TrustRoleCBT {
		if why := rcFullReadWhy(r.rolesOf(&snapshot, &vmCopy)); why != "" {
			fullWhy = why
		}
	}
	if fullWhy != "" {
		log("Reading every block this round: " + fullWhy + ".")
	}
	ctx = vmWithResetCBT(vmWithFullRead(ctx, fullWhy), vmCopy.ResetCBT)
	// The VMware round reads the VM again after removing its snapshot.
	cleanupChecked, cleanupProblem := false, ""
	reportCleanup := func(problem string) {
		r.mu.Lock()
		cleanupChecked, cleanupProblem = true, problem
		r.mu.Unlock()
	}
	ctx = vmWithCleanupReport(ctx, reportCleanup)
	started := r.now()
	var result *vmMoveResult
	var err error
	var created string
	var notes []string
	var leftover *mbLeftover
	leftoverChecked := false
	createTried := false
	var memoryShort string
	var placement *mbPlacement
	var gate *rcGate
	findLeftover := func() (*mbLeftover, bool) {
		finder, ok := r.target.(mbLeftoverTarget)
		if !ok {
			return nil, false
		}
		info, ferr := finder.FindLeftover(context.Background(), &snapshot, &vmCopy)
		if ferr != nil {
			log("Could not check the Hyper-V host for a VM named " + vmCopy.Name + ": " + ferr.Error())
			return nil, false
		}
		memoryShort = ""
		if mem, ok := r.target.(mbMemoryTarget); ok {
			if need, merr := mem.MemoryNeedMB(&snapshot, &vmCopy); merr == nil {
				memoryShort = mbMemoryShort(&snapshot, &vmCopy, need, info)
			}
		}
		return mbJudgeLeftover(&snapshot, &vmCopy, info, r.now()), true
	}
	func() {
		defer func() {
			if p := recover(); p != nil {
				err = fmt.Errorf("internal error: %v", p)
			}
		}()
		if item.Cutover {
			// A cutover is never stopped half way by a pause: the guest may
			// already be shut down.
			log("Cutting over.")
			// A VM of the new VM's name (one an earlier cutover left, or
			// any other) stops the cutover before the source is touched.
			if leftover, leftoverChecked = findLeftover(); leftover != nil {
				err = errMBLeftover
				return
			}
			// Where the new VM starts: the chosen or planned node when it
			// has room, else the node with the most room when the copies are
			// on storage every node reaches (movebatch_place.go). No node
			// with room stops the cutover while the source still runs.
			if p, ok := r.placeCutover(&snapshot, &vmCopy, log); ok {
				placement = &p
				if p.Chosen == "" {
					err = fmt.Errorf("%w: %s %s", errMBNoRoom, p.Why, p.Detail)
					return
				}
				vmCopy.StartedOn = ""
				if !mbSameNode(p.Chosen, p.Planned) {
					vmCopy.StartedOn = p.Chosen
				}
				log(p.Why)
			} else if memoryShort != "" {
				// A host without the memory to start the new VM stops the
				// cutover too, while the source still runs.
				err = errors.New(memoryShort)
				return
			}
			// A SQL Server or domain controller is checked on its old
			// server first, read only; a failing check stops the cutover
			// before anything changes (rolecut_gate.go).
			var gateOK bool
			if gate, gateOK = r.checkGate(&snapshot, &vmCopy, log); !gateOK {
				err = errMBRoleGate
				return
			}
			if r.hooks != nil {
				if hookErr := r.hooks.BeforeCutover(context.Background(), &snapshot, &vmCopy, log); hookErr != nil {
					err = errors.New("the cutover did not start and nothing was changed on the source: " + hookErr.Error())
					return
				}
			}
			result, err = r.target.Round(vmWithCleanupReport(vmWithResetCBT(vmWithFullRead(vmWithStage(context.Background(), stage), fullWhy), vmCopy.ResetCBT), reportCleanup), &snapshot, &vmCopy, true, nil, progress, log)
			if err == nil && !vmCopy.CutoverPoint.IsZero() {
				err = r.revertForCutover(&snapshot, &vmCopy, result, log)
			}
			if err == nil {
				r.mu.Lock()
				if live := r.live[key]; live != nil {
					live.Creating = true
				}
				r.mu.Unlock()
				log("The final copy is verified; creating the new VM.")
				createTried = true
				created, notes, err = r.target.Create(context.Background(), &snapshot, &vmCopy, result, log)
				if err != nil {
					createErr := err
					err = errors.New("the disks are copied and the source VM is shut down, but the new VM was not created: " + err.Error() + ". Start the source VM again to go back, or fix the cause and cut over again")
					// A VM made part way is offered Clean up and cut over
					// again, and says it was this cutover's, with the reason.
					leftover, leftoverChecked = findLeftover()
					mbLeftoverFromThisCutover(leftover, createErr)
				}
			}
			return
		}
		result, err = r.target.Round(ctx, &snapshot, &vmCopy, false, throttle, progress, log)
	}()
	points, pointsRead := r.readPoints(&snapshot, &vmCopy, result, item.Cutover && err == nil)
	volumes, volumesRead := r.readVolumes(&snapshot, &vmCopy, result, item.Cutover || err != nil)
	finished := r.now()
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.live, key)
	if volumesRead {
		vm.Volumes = volumes
	}
	if pointsRead {
		vm.Points, vm.UsableAt = points, time.Time{}
		if len(points) > 0 {
			vm.UsableAt = points[0].At
		}
	}
	vm.LastEnded = finished.UTC()
	if result != nil && result.Round != nil {
		vm.LastRead, vm.LastWritten, vm.LastTracked = 0, 0, 0
		modes, via, whys := []string{}, []string{}, []string{}
		for _, disk := range result.Round.Disks {
			vm.LastRead += disk.BytesRead
			vm.LastWritten += disk.BytesWritten
			vm.LastTracked += disk.Tracked
			modes = append(modes, disk.Mode)
			via = append(via, disk.Read)
			if disk.Why != "" {
				whys = append(whys, disk.Label+": "+disk.Why)
			}
		}
		vm.LastMode = strings.Join(mbUnique(modes), ", ")
		vm.LastVia = strings.Join(mbUnique(via), ", ")
		vm.LastWhy = strings.Join(mbUnique(whys), " ")
		if item.Cutover {
			vm.LastMode = "cutover (" + vm.LastMode + ")"
		}
		vm.LastSeconds = int64(finished.Sub(started).Seconds())
	}
	if vmCopy.CopyFolder != "" {
		vm.CopyFolder = vmCopy.CopyFolder
	}
	if placement != nil {
		vm.Placement = placement
		if placement.Chosen != "" {
			vm.StartedOn = vmCopy.StartedOn
		}
	}
	if err == nil {
		vm.CBTUntrusted, vm.ResetCBT = "", false
	} else if copying && !errors.Is(err, context.Canceled) && !pgHeld(err) && !errors.Is(err, errMBLeftover) {
		vm.CBTUntrusted = rcUntrustedAfterFailure
	}
	if item.Cutover {
		if gate != nil {
			vm.Gate = gate
		}
		// Cutting over without the checks counts for this cutover only.
		vm.GateOverride = time.Time{}
	}
	if cleanupChecked {
		if cleanupProblem != "" && vm.Attention != cleanupProblem {
			r.logFor(vm.Name, "Needs attention: "+cleanupProblem)
		}
		vm.Attention = cleanupProblem
		if cleanupProblem != "" {
			// Writes made while the VM ran on a delta vSphere could not
			// merge may be missing from change tracking.
			vm.CBTUntrusted = rcUntrustedAfterCleanup
		}
	}
	switch {
	case err == nil && item.Cutover:
		if !vm.CutoverPoint.IsZero() {
			vm.Notes = append(vm.Notes, "Started from the recovery point of "+uiWhen(vm.CutoverPoint)+".")
		}
		vm.State, vm.HyperVID, vm.CutOver, vm.CutoverAt, vm.Failures = mbDone, created, finished.UTC(), time.Time{}, 0
		vm.CutoverPoint = time.Time{}
		vm.Leftover, vm.CutoverFailed = nil, time.Time{}
		vm.Disks = result.Disks
		vm.Rounds++
		vm.LastSync = finished.UTC()
		for _, note := range notes {
			if mbHANote(note) {
				r.logFor(vm.Name, mbHACreationText(note))
				continue
			}
			vm.Notes = append(vm.Notes, note)
		}
		r.logFor(vm.Name, "cut over; the new VM was created.")
		if _, ok := r.target.(mbHATarget); ok && mbHAWanted(plan, vm) {
			// Make it highly available now, whatever the fix-up does.
			r.beginHALocked(plan, vm, true)
		}
		if r.act != nil {
			r.act(vm.Name, plan.Name, vmActionDone, "Cutover finished: the new VM was created.")
		}
	case err == nil:
		vm.State, vm.Seeded, vm.Failures, vm.LastSync = mbReady, true, 0, finished.UTC()
		vm.CutoverFailed = time.Time{}
		vm.Disks = result.Disks
		vm.Rounds++
		vm.Held = ""
		if result.Round != nil {
			r.logFor(vm.Name, mbRoundSummary(vm))
		}
	case errors.Is(err, errMBLeftover):
		// Nothing was changed: not a failure, and never retried by itself.
		vm.State, vm.Error, vm.CutoverAt, vm.CutoverPoint = mbReadyOrWaiting(vm), "", time.Time{}, time.Time{}
		vm.Leftover = leftover
		mbMarkAdoptable(vm, leftover)
		r.logFor(vm.Name, "The cutover did not start: "+leftover.Why+" "+leftover.Detail)
		if r.act != nil {
			r.act(vm.Name, plan.Name, vmActionFailed, "Cutover did not start: "+leftover.Why)
		}
	case errors.Is(err, errMBRoleGate):
		// Nothing was changed: not a failure, and never retried by itself.
		vm.State, vm.Error, vm.CutoverAt, vm.CutoverPoint = mbReadyOrWaiting(vm), "", time.Time{}, time.Time{}
		if r.act != nil {
			r.act(vm.Name, plan.Name, vmActionFailed, "Cutover did not start: the old server did not pass its checks.")
		}
	case !item.Cutover && pgHeld(err):
		// Waiting for space: not a failure. It asks again in a while.
		vm.State = mbWaiting
		if vm.Seeded {
			vm.State = mbReady
		}
		vm.Held, vm.HeldAt, vm.SyncNow = err.Error(), finished.UTC(), false
		r.logFor(vm.Name, err.Error())
	case errors.Is(err, context.Canceled):
		// Paused: not a failure; the next round resumes.
		vm.State = mbWaiting
		if vm.Seeded {
			vm.State = mbReady
		}
		vm.LastAttempt = time.Time{}
		if !vm.LastSync.IsZero() {
			vm.LastAttempt = vm.LastSync
		}
		vm.SyncNow = !plan.Paused && !vm.Paused
		r.logFor(vm.Name, "stopped; the next round resumes where this one stopped.")
	default:
		vm.State, vm.Error = mbFailed, err.Error()
		vm.Failures++
		if item.Cutover {
			// Never retried by itself: someone must look at the source.
			vm.CutoverAt, vm.CutoverFailed = time.Time{}, finished.UTC()
			if leftoverChecked {
				vm.Leftover = leftover
				mbMarkAdoptable(vm, leftover)
			} else if createTried {
				// The new VM may exist on the copies; nothing writes to them
				// until Check again finds the host clear.
				vm.Leftover = mbUncheckedLeftover(&snapshot, vm, finished)
			}
			if result != nil && result.ShutDown {
				vm.Notes = append(vm.Notes, uiWhen(finished)+": the cutover stopped after the source was shut down.")
			}
			if r.act != nil {
				r.act(vm.Name, plan.Name, vmActionFailed, "Cutover failed: "+err.Error())
			}
		}
		r.logFor(vm.Name, err.Error())
	}
}

// revertForCutover writes the copies back to the cutover's chosen point
// after the final round, before the VM is created.
func (r *mbRunner) revertForCutover(plan *mbPlan, vm *mbVM, result *vmMoveResult, log func(string)) error {
	target, ok := r.target.(mbPointsTarget)
	when := uiWhen(vm.CutoverPoint)
	if !ok {
		return errors.New("the source is shut down and its last changes are copied, but this target keeps no recovery points, so the copies could not go back to " + when + "; nothing was created. Cut over again with the newest copy, or start the source VM again")
	}
	probe := *vm
	if result != nil && len(result.Disks) > 0 {
		probe.Disks = result.Disks
	}
	log("Going back to the recovery point of " + when + " before creating the VM.")
	if err := target.Revert(context.Background(), plan, &probe, vm.CutoverPoint, log); err != nil {
		return errors.New("the source is shut down and its last changes are copied, but the copies could not go back to the recovery point of " + when + ": " + err.Error() + ". Nothing was created. Cut over again (it keeps the newest copy as a point), or start the source VM again")
	}
	return nil
}

// readPoints reads the copies' recovery points after a round. After a
// cutover the VM runs on the copies, so their points are removed instead.
func (r *mbRunner) readPoints(plan *mbPlan, vm *mbVM, result *vmMoveResult, cutOver bool) ([]vmVMPoint, bool) {
	target, ok := r.target.(mbPointsTarget)
	if !ok {
		return nil, false
	}
	probe := *vm
	if result != nil && len(result.Disks) > 0 {
		probe.Disks = result.Disks
	}
	if len(probe.Disks) == 0 {
		return nil, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if cutOver {
		if err := target.DropPoints(ctx, plan, &probe); err != nil {
			r.logFor(vm.Name, "the recovery points of the copies were not removed: "+err.Error())
		}
		return nil, true
	}
	points, err := target.Points(ctx, plan, &probe)
	if err != nil {
		r.logFor(vm.Name, "the recovery points of the copies could not be read: "+err.Error())
		return nil, false
	}
	return points, true
}

// readVolumes reads what the copies' partitions hold after a finished
// round, so a BitLocker volume is known before the cutover. A cutover or a
// failed round reads nothing: the new VM may be using the copies.
func (r *mbRunner) readVolumes(plan *mbPlan, vm *mbVM, result *vmMoveResult, skip bool) ([]vmVolumeInfo, bool) {
	target, ok := r.target.(mbVolumesTarget)
	if !ok || skip {
		return nil, false
	}
	probe := *vm
	if result != nil && len(result.Disks) > 0 {
		probe.Disks = result.Disks
	}
	if len(probe.Disks) == 0 {
		return nil, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	volumes, err := target.Volumes(ctx, plan, &probe)
	if err != nil {
		r.logFor(vm.Name, "what the copies' partitions hold could not be read: "+err.Error())
		return nil, false
	}
	if locked := vmVolumesBitLocker(volumes); len(locked) > 0 && len(vmVolumesBitLocker(vm.Volumes)) == 0 {
		r.logFor(vm.Name, vmVolumesSummary(volumes)+".")
	}
	return volumes, true
}

func mbUnique(list []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, v := range list {
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// StartTest makes a test VM for one VM in sync. Copy rounds for that VM are
// held while the test runs: they would change the test disks' parents.
func (r *mbRunner) StartTest(ctx context.Context, id, vmID string) error {
	return r.StartTestAt(ctx, id, vmID, time.Time{})
}

// StartTestAt makes the test VM from a recovery point (zero: the newest
// copy). A VM whose last round stopped part way can still be tested at
// the last whole copy it kept.
func (r *mbRunner) StartTestAt(ctx context.Context, id, vmID string, point time.Time) error {
	r.mu.Lock()
	plan, err := r.planLocked(id)
	if err != nil {
		r.mu.Unlock()
		return err
	}
	vm := mbFindVM(plan, vmID)
	switch {
	case vm == nil:
		r.mu.Unlock()
		return errors.New("that VM is no longer in the plan")
	case vm.State == mbTesting:
		r.mu.Unlock()
		return errors.New(vm.Name + " already has a test VM")
	case mbVerifyRunning(vm):
		r.mu.Unlock()
		return errors.New(vm.Name + "'s copy is being verified; test it once that ends")
	case mbBootTestHolds(vm) || mbDiagBusy(vm):
		r.mu.Unlock()
		return errors.New(vm.Name + " has a boot test VM on its copies; remove it first")
	case vm.State != mbReady && !(vm.State == mbFailed && vm.Seeded && !point.IsZero()):
		r.mu.Unlock()
		return errors.New(vm.Name + " must be in sync (its last round finished) to test it, or choose one of its recovery points")
	case !vm.CutoverAt.IsZero():
		r.mu.Unlock()
		return errors.New(vm.Name + " is scheduled to cut over; cancel that first")
	}
	if !point.IsZero() {
		found, ok := mbPointKnown(vm, point)
		switch {
		case !ok:
			r.mu.Unlock()
			return errors.New("the recovery point of " + uiWhen(point) + " is no longer kept; choose another")
		case found.Latest && vm.State == mbReady:
			point = time.Time{} // the newest copy: the usual test
		}
	}
	previous := vm.State
	vm.State = mbTesting
	snapshot, vmCopy := mbPlanFor(plan, vm), *vm
	vmCopy.testPoint = point
	r.saveLocked()
	r.mu.Unlock()
	test, err := r.target.StartTest(ctx, &snapshot, &vmCopy, func(text string) { r.logFor(vmCopy.Name, text) })
	if test != nil {
		test.Point = point
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if test != nil {
		// Recorded even when a later step failed, so End test removes it.
		vm.Test = test
	}
	if err != nil {
		if vm.Test == nil {
			vm.State = previous
		} else {
			vm.Test.Error = err.Error()
			r.logFor(vm.Name, err.Error())
		}
		r.saveLocked()
		r.mu.Unlock()
		// The VM may exist after all: record its ID so its console opens
		// and End test removes it by ID.
		r.FindTest(ctx, id, vmID)
		r.mu.Lock()
		return err
	}
	r.logFor(vm.Name, fmt.Sprintf("test VM %s started with its network %s.", test.Name, map[bool]string{true: "on " + mbSettingsFor(plan.Settings, vm).TestSwitch, false: "disconnected"}[mbSettingsFor(plan.Settings, vm).TestSwitch != ""]))
	if hook, ok := r.hooks.(mbTestHook); ok {
		go hook.AfterTestStarted(snapshot, *vm, *test)
	}
	return r.saveLocked()
}

// EndTest removes the test VM and its differencing disks; syncs resume.
func (r *mbRunner) EndTest(ctx context.Context, id, vmID string) error {
	r.mu.Lock()
	plan, err := r.planLocked(id)
	if err != nil {
		r.mu.Unlock()
		return err
	}
	vm := mbFindVM(plan, vmID)
	if vm == nil || vm.Test == nil {
		r.mu.Unlock()
		return errors.New("that VM has no test VM")
	}
	needFind := vm.Test.VMID == ""
	r.mu.Unlock()
	if needFind {
		// Without an ID End test removes no VM; look for it first.
		r.FindTest(ctx, id, vmID)
	}
	r.mu.Lock()
	if plan, err = r.planLocked(id); err != nil {
		r.mu.Unlock()
		return err
	}
	if vm = mbFindVM(plan, vmID); vm == nil || vm.Test == nil {
		r.mu.Unlock()
		return errors.New("that VM has no test VM")
	}
	snapshot, vmCopy := mbPlanFor(plan, vm), *vm
	r.mu.Unlock()
	if err := r.target.EndTest(ctx, &snapshot, &vmCopy, func(text string) { r.logFor(vmCopy.Name, text) }); err != nil {
		// Logged and kept on the row: the request's answer alone is gone
		// after a refresh (3.4.0 showed nothing for a refused End test).
		r.logFor(vmCopy.Name, err.Error())
		r.mu.Lock()
		if plan, perr := r.planLocked(id); perr == nil {
			if vm := mbFindVM(plan, vmID); vm != nil && vm.Test != nil {
				vm.Test.Error = err.Error()
				r.saveLocked()
			}
		}
		r.mu.Unlock()
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	vm.Test, vm.State, vm.TestedAt = nil, mbReady, r.now()
	r.logFor(vm.Name, "test ended; the test VM and its test disks were removed and syncs resume.")
	return r.saveLocked()
}

// FindTest reads the plan's test VM on its host: it records the ID of a
// test VM whose ID was not recorded (mbFindTestScript decides which VM may
// be taken) and answers the ID and the VM's state. Empty means none found.
// It changes nothing on the host.
func (r *mbRunner) FindTest(ctx context.Context, id, vmID string) (string, string, error) {
	finder, ok := r.target.(mbTestFinder)
	if !ok {
		return "", "", errors.New("this target cannot look for test VMs")
	}
	r.mu.Lock()
	plan, err := r.planLocked(id)
	if err != nil {
		r.mu.Unlock()
		return "", "", err
	}
	vm := mbFindVM(plan, vmID)
	if vm == nil || vm.Test == nil {
		r.mu.Unlock()
		return "", "", errors.New("that VM has no test VM")
	}
	snapshot, vmCopy, test := mbPlanFor(plan, vm), *vm, *vm.Test
	vmCopy.Test = &test
	r.mu.Unlock()
	found, state, err := finder.FindTest(ctx, &snapshot, &vmCopy)
	if err != nil {
		r.logFor(vmCopy.Name, "reading the test VM "+test.Name+" failed: "+err.Error())
		return "", "", err
	}
	if found == "" {
		if test.VMID == "" {
			r.logFor(vmCopy.Name, "no test VM "+test.Name+" made by this test was found; End test removes its test disks.")
		}
		return "", "", nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if plan, err = r.planLocked(id); err != nil {
		return "", "", err
	}
	if vm = mbFindVM(plan, vmID); vm == nil || vm.Test == nil || vm.Test.Name != test.Name {
		return "", "", errors.New("the test changed while it was read")
	}
	if vm.Test.VMID == "" {
		vm.Test.VMID = found
		r.logFor(vm.Name, "found the test VM "+test.Name+" ("+found+", "+firstNonEmpty(state, "state unknown")+") and recorded its ID.")
		r.saveLocked()
	}
	return vm.Test.VMID, state, nil
}

// StartTestVM starts the recorded test VM when it is off (its creation
// stopped before Start-VM). It answers the VM's state.
func (r *mbRunner) StartTestVM(ctx context.Context, id, vmID string) (string, error) {
	finder, ok := r.target.(mbTestFinder)
	if !ok {
		return "", errors.New("this target cannot start test VMs")
	}
	if _, _, err := r.FindTest(ctx, id, vmID); err != nil {
		return "", err
	}
	r.mu.Lock()
	plan, err := r.planLocked(id)
	if err != nil {
		r.mu.Unlock()
		return "", err
	}
	vm := mbFindVM(plan, vmID)
	if vm == nil || vm.Test == nil {
		r.mu.Unlock()
		return "", errors.New("that VM has no test VM")
	}
	if vm.Test.VMID == "" {
		r.mu.Unlock()
		return "", errors.New("the test VM " + vm.Test.Name + " was not found; End test, then Test again")
	}
	snapshot, vmCopy, test := mbPlanFor(plan, vm), *vm, *vm.Test
	vmCopy.Test = &test
	r.mu.Unlock()
	r.logFor(vmCopy.Name, "starting the test VM "+test.Name+".")
	state, err := finder.StartTestVM(ctx, &snapshot, &vmCopy)
	if err != nil {
		err = errors.New("the test VM " + test.Name + " did not start: " + err.Error())
		r.logFor(vmCopy.Name, err.Error())
		return "", err
	}
	r.mu.Lock()
	if plan, err := r.planLocked(id); err == nil {
		if vm := mbFindVM(plan, vmID); vm != nil && vm.Test != nil && vm.Test.Name == test.Name {
			vm.Test.Error = ""
			r.saveLocked()
		}
	}
	r.mu.Unlock()
	r.logFor(vmCopy.Name, "the test VM "+test.Name+" is "+firstNonEmpty(state, "started")+".")
	return state, nil
}

// mbFindTestScript reads Hyper-V for the test VM. With a recorded ID it
// reads that VM and checks its name; without one it takes the one VM with
// the test's name whose files are under the test folder and whose disks are
// only the test's own. It writes "SIMM-TESTSTATE <state>" and then the ID,
// or nothing. It only reads.
func mbFindTestScript(test *mbTest, testRoot string) string {
	var s strings.Builder
	s.WriteString("$ErrorActionPreference = 'Stop'\nImport-Module Hyper-V\n")
	if test.VMID != "" {
		fmt.Fprintf(&s, "$found = @(Hyper-V\\Get-VM -Id %s -ErrorAction SilentlyContinue | Where-Object { $_.Name -eq %s })\n", vmPSQuote(test.VMID), vmPSQuote(test.Name))
	} else {
		quoted := make([]string, 0, len(test.Children))
		for _, child := range test.Children {
			quoted = append(quoted, vmPSQuote(child))
		}
		fmt.Fprintf(&s, "$want = @(%s)\n", strings.Join(quoted, ", "))
		fmt.Fprintf(&s, "$root = %s.TrimEnd('\\') + '\\'\n", vmPSQuote(testRoot))
		fmt.Fprintf(&s, "$found = @(Hyper-V\\Get-VM -Name %s -ErrorAction SilentlyContinue | Where-Object {\n", vmPSQuote(test.Name))
		s.WriteString("  $vm = $_\n")
		s.WriteString("  $disks = @(Hyper-V\\Get-VMHardDiskDrive -VM $vm | ForEach-Object { [string]$_.Path })\n")
		s.WriteString("  ([string]$vm.Path + '\\').StartsWith($root, [StringComparison]::OrdinalIgnoreCase) -and @($disks | Where-Object { $want -notcontains $_ }).Count -eq 0\n")
		s.WriteString("})\n")
	}
	s.WriteString("if ($found.Count -eq 1) { Write-Output ('SIMM-TESTSTATE ' + [string]$found[0].State); Write-Output $found[0].Id.ToString() }\n")
	return s.String()
}

// mbStartTestScript starts the recorded test VM when it is off, after
// checking its ID and name. It changes nothing else.
func mbStartTestScript(test *mbTest) string {
	var s strings.Builder
	s.WriteString("$ErrorActionPreference = 'Stop'\nImport-Module Hyper-V\n")
	fmt.Fprintf(&s, "$vm = Hyper-V\\Get-VM -Id %s\n", vmPSQuote(test.VMID))
	fmt.Fprintf(&s, "if ($vm.Name -ne %s) { throw ('The VM with this ID is now named ' + $vm.Name + '; it was not started.') }\n", vmPSQuote(test.Name))
	s.WriteString("if ([string]$vm.State -ne 'Running') { Hyper-V\\Start-VM -VM $vm }\n")
	s.WriteString("Write-Output ('SIMM-TESTSTATE ' + [string](Hyper-V\\Get-VM -Id $vm.Id).State)\n")
	return s.String()
}

// mbEndTestScript turns the test VM off and removes it, checked by its
// recorded ID and name, then removes the test's own differencing disks.
// With no recorded ID it removes no VM: it stops when a VM of the test's name
// still exists (FindTest records the ID of one the test made first).
func mbEndTestScript(test *mbTest) string {
	script := ""
	if test.VMID == "" {
		script = fmt.Sprintf("Import-Module Hyper-V\nif (Hyper-V\\Get-VM -Name %s -ErrorAction SilentlyContinue) { throw ('A VM named ' + %s + ' exists, but its files or disks are not the test''s own, so it was not removed. Check it in Hyper-V Manager, then end the test again.') }\n", vmPSQuote(test.Name), vmPSQuote(test.Name))
	}
	return script + replFailoverEndScript(replFailover{VMID: test.VMID, Name: test.Name, Copies: test.Copies, Children: test.Children}, test.Folder)
}

// mbTestRoot is the folder a plan's test VMs and test disks live in.
func mbTestRoot(plan *mbPlan, test *mbTest) string {
	return strings.TrimRight(test.Folder, `\`) + `\Test cutovers`
}

// mbFoundTest reads the find or start script's output: the VM ID (the last
// line, when it is one) and its state.
func mbFoundTest(lines []string) (id, state string) {
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "SIMM-TESTSTATE ") {
			state = strings.TrimSpace(strings.TrimPrefix(line, "SIMM-TESTSTATE "))
		}
	}
	for index := len(lines) - 1; index >= 0; index-- {
		line := strings.TrimSpace(lines[index])
		if line == "" {
			continue
		}
		if vmHyperVIDTextPattern.MatchString(line) {
			id = line
		}
		break
	}
	return id, state
}

// MarkTested records that the operator tested these VMs some other way (a
// test ended by an older or stable version, which does not keep TestedAt,
// or a test made outside the plan). It changes nothing else.
func (r *mbRunner) MarkTested(id string, ids []string) error {
	if len(ids) == 0 {
		return errors.New("choose the VMs")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return err
	}
	chosen := []*mbVM{}
	for _, vmID := range ids {
		vm := mbFindVM(plan, vmID)
		if vm == nil {
			return errors.New("a chosen VM is no longer in the plan")
		}
		if vm.State == mbDone {
			return errors.New(vm.Name + " is already cut over")
		}
		chosen = append(chosen, vm)
	}
	now := r.now()
	for _, vm := range chosen {
		vm.TestedAt = now
		r.logFor(vm.Name, "marked as tested.")
	}
	return r.saveLocked()
}

// Busy reports whether a sweep is running (a critical operation).
func (r *mbRunner) Busy() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.running > 0
}

// Stop stops running copy rounds (cutovers finish).
func (r *mbRunner) Stop() {
	r.mu.Lock()
	for _, cancel := range r.cancels {
		cancel()
	}
	r.mu.Unlock()
}

type mbVMView struct {
	mbVM
	NextSync time.Time   `json:"nextSync,omitempty"`
	Live     *mbLiveView `json:"live,omitempty"`
	// CutoverBlocked says why a cutover whose time has passed has not
	// started ("" when none is overdue or it is about to start).
	CutoverBlocked string `json:"cutoverBlocked,omitempty"`
	// Roles and RoleWhy are the VM's SQL Server and domain controller roles
	// and how they were found (rolecut.go), filled in by the handler.
	Roles   []string `json:"roles,omitempty"`
	RoleWhy string   `json:"roleWhy,omitempty"`
	// Found are the server roles shown beside the VM (vmRoleBadges).
	Found []vmRoleHit `json:"found,omitempty"`
	// IdentityWhy says why the old VM's hardware identity cannot carry
	// over to Hyper-V (vmIdentityFitWhy), "" when it can or is not known.
	IdentityWhy string `json:"identityWhy,omitempty"`
}

type mbPlanView struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	Server   string     `json:"server"`
	Created  time.Time  `json:"created"`
	Paused   bool       `json:"paused"`
	Settings mbSettings `json:"settings"`
	Throttle string     `json:"throttle"`
	// Cutovers counts the VMs with a cutover scheduled and not run yet, and
	// PausedVMs the VMs paused by themselves, so the page's whole-plan
	// Pause says what it holds.
	Cutovers  int       `json:"cutovers"`
	PausedVMs int       `json:"pausedVMs"`
	Summary   mbSummary `json:"summary"`
	// Blocked says why due work cannot run now ("" when it can).
	Blocked string     `json:"blocked,omitempty"`
	VMs     []mbVMView `json:"vms"`
}

// View is the dashboard state.
func (r *mbRunner) View() ([]mbPlanView, bool, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	views := []mbPlanView{}
	for _, plan := range r.plans {
		view := mbPlanView{ID: plan.ID, Name: plan.Name, Server: plan.Server, Created: plan.Created, Paused: plan.Paused, Settings: plan.Settings, Throttle: plan.Settings.Throttle.Describe(), Summary: mbSummarize(plan), VMs: []mbVMView{}}
		ready := ""
		if r.ready != nil {
			ready = r.ready(plan)
		}
		if !plan.Paused {
			view.Blocked = ready
		}
		view.Cutovers, view.PausedVMs = mbPauseCounts(plan)
		for _, vm := range plan.VMs {
			item := mbVMView{mbVM: *vm, CutoverBlocked: mbCutoverOverdue(plan, vm, now, ready)}
			if !plan.Paused && !vm.Paused {
				item.NextSync = mbNextSync(plan, vm)
				if item.NextSync.Equal(mbDueNow) || item.NextSync.IsZero() && (vm.State == mbWaiting || vm.State == mbReady || vm.State == mbFailed) {
					item.NextSync = now
				}
			}
			if live := r.live[plan.ID+"|"+vm.ID]; live != nil {
				v := live.view(now)
				v.Stopping = r.stopping[plan.ID+"|"+vm.ID]
				item.Live = &v
			}
			view.VMs = append(view.VMs, item)
		}
		views = append(views, view)
	}
	return views, r.running > 0, r.blocked
}

// Loop sweeps until ctx ends.
func (r *mbRunner) Loop(ctx context.Context) {
	ticker := time.NewTicker(mbSweepEvery)
	defer ticker.Stop()
	for {
		// Each sweep runs by itself, so the next tick can start work that
		// came due while earlier work still runs.
		go r.Sweep()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// logFor writes a line about one VM to the plan log and to that VM's log.
func (r *mbRunner) logFor(vm, text string) {
	r.log(vm + ": " + text)
	r.vmOnly(vm, text)
}

// vmOnly writes a line to one VM's own log only.
func (r *mbRunner) vmOnly(vm, text string) {
	if r.logVM != nil {
		r.logVM(vm, text)
	}
}

// mbPointChildPath is a test disk's path, as remoteStartTest and StartTest
// name it.
func mbPointChildPath(testRoot, name string, index int, disk string) string {
	base := disk[strings.LastIndexAny(disk, `\/`)+1:]
	return strings.TrimRight(testRoot, `\/`) + `\` + name + `\` + fmt.Sprintf("test-%d-%s", index, base)
}

// mbBuildPointChildren writes the test disks of a test at the VM's chosen
// recovery point (vm.testPoint) as differencing disks of the copies.
// reach maps a copy's path on the host to one this computer can open (an
// administrative share for a remote node); local maps a test disk's host
// path the same way. Every disk made is removed again when a later one
// fails.
func mbBuildPointChildren(vm *mbVM, testRoot, name string, reach, local func(string) (string, error), log func(string)) ([]string, error) {
	copies := make([]string, len(vm.Disks))
	for i, disk := range vm.Disks {
		path, err := reach(disk)
		if err != nil {
			return nil, err
		}
		copies[i] = path
	}
	point, err := vmFindVMPoint(copies, vm.testPoint)
	if err != nil {
		return nil, err
	}
	made := []string{}
	fail := func(err error) ([]string, error) {
		for _, path := range made {
			os.Remove(path)
		}
		return nil, err
	}
	when := uiWhen(vm.testPoint)
	if log != nil {
		log("Writing the test disks at the recovery point of " + when + ".")
	}
	children := []string{}
	for i, disk := range vm.Disks {
		hostChild := mbPointChildPath(testRoot, name, i, disk)
		child, err := local(hostChild)
		if err != nil {
			return fail(err)
		}
		if err := os.MkdirAll(filepath.Dir(child), 0700); err != nil {
			return fail(err)
		}
		if point.Seqs[i] == 0 {
			// This disk's newest copy is that point: an empty child.
			disk, err := createDifferencingVHDX(child, copies[i], vm.Disks[i])
			if err != nil {
				return fail(err)
			}
			made = append(made, child)
			if err := disk.Close(); err != nil {
				return fail(err)
			}
		} else {
			if _, err := vmBuildPointDisk(copies[i], point.Seqs[i], child, vm.Disks[i]); err != nil {
				return fail(fmt.Errorf("the test disk for %s at %s could not be written: %w", filepath.Base(copies[i]), when, err))
			}
			made = append(made, child)
		}
		children = append(children, hostChild)
	}
	return children, nil
}
