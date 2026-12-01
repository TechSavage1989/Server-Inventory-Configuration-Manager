package main

import (
	"errors"
	"strings"
	"time"
)

// Verify copy on demand for migration plans (vmverify.go): a VM's copies
// are read back against their records while no round, cutover or other
// verification of that VM runs, and syncs of that VM wait until it ends.
// After the cutover the copies are the new VM's own disks, which change as
// it runs, so a cut-over VM is not offered.

type mbVerify struct {
	Running bool      `json:"running,omitempty"`
	Started time.Time `json:"started"`
	Ended   time.Time `json:"ended,omitempty"`
	Passed  bool      `json:"passed"`
	Summary string    `json:"summary,omitempty"`
	Report  string    `json:"report,omitempty"`
	// Percent is in memory only while it runs, with the bytes read back
	// of the total, the read speed and the time left.
	Percent        int   `json:"percent"`
	Bytes          int64 `json:"bytes,omitempty"`
	TotalBytes     int64 `json:"totalBytes,omitempty"`
	BytesPerSecond int64 `json:"bytesPerSecond,omitempty"`
	SecondsLeft    int64 `json:"secondsLeft,omitempty"`
}

// mbVerifyJob is what a verification reads: the VM's copies on the host.
type mbVerifyJob struct {
	PlanName string
	VMName   string
	Folder   string
	Disks    []string
	Remote   bool
	Node     string
}

// mbVerifyRunning says whether a VM's copies are being read back now.
func mbVerifyRunning(vm *mbVM) bool { return vm.Verify != nil && vm.Verify.Running }

// BeginVerify marks a VM's copies as being verified and returns them.
func (r *mbRunner) BeginVerify(id, vmID string) (mbVerifyJob, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return mbVerifyJob{}, err
	}
	vm := mbFindVM(plan, vmID)
	switch {
	case vm == nil:
		return mbVerifyJob{}, errors.New("that VM is no longer in the plan")
	case mbVerifyRunning(vm):
		return mbVerifyJob{}, errors.New(vm.Name + "'s copy is already being verified")
	case vm.State == mbCopying || vm.State == mbCutting || r.active[plan.ID+"|"+vm.ID].VM != nil:
		return mbVerifyJob{}, errors.New(vm.Name + " is being copied now; verify it once the round ends")
	case vm.State == mbDone:
		return mbVerifyJob{}, errors.New(vm.Name + " is cut over: its copies are now the new VM's disks, which change as it runs")
	case !vm.Seeded || vm.CopyFolder == "" || len(vm.Disks) == 0:
		return mbVerifyJob{}, errors.New(vm.Name + " has no finished copy yet")
	}
	vm.Verify = &mbVerify{Running: true, Started: r.now().UTC()}
	r.logFor(vm.Name, "verifying the copy: every chunk is read back and compared with its record; nothing is changed.")
	r.saveLocked()
	return mbVerifyJob{PlanName: plan.Name, VMName: vm.Name, Folder: vm.CopyFolder, Disks: append([]string(nil), vm.Disks...), Remote: mbRemote(plan), Node: plan.Settings.Node}, nil
}

// VerifyProgress records how far a verification has read (not saved).
func (r *mbRunner) VerifyProgress(id, vmID string, done, total int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if plan, err := r.planLocked(id); err == nil {
		if vm := mbFindVM(plan, vmID); vm != nil && mbVerifyRunning(vm) {
			f := vm.Verify
			if total > 0 {
				f.Percent = int(done * 100 / total)
			}
			f.Bytes, f.TotalBytes = done, total
			f.BytesPerSecond, f.SecondsLeft = vmVerifyRate(done, total, f.Started, r.now())
		}
	}
}

// EndVerify records a verification's result.
func (r *mbRunner) EndVerify(id, vmID string, report vmVerifyReport, path string, failure error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return
	}
	vm := mbFindVM(plan, vmID)
	if vm == nil || vm.Verify == nil {
		return
	}
	result := &mbVerify{Started: vm.Verify.Started, Ended: r.now().UTC(), Passed: report.Passed && failure == nil, Summary: vmVerifySummary(report), Report: path, Percent: 100}
	if failure != nil {
		result.Summary = "The copy could not be verified: " + failure.Error() + "."
	}
	vm.Verify = result
	r.logFor(vm.Name, "verify: "+result.Summary)
	if path != "" {
		r.logFor(vm.Name, "verification report: "+path)
	}
	r.saveLocked()
}

// VerifyReport is the report of a VM's last verification, or "". IDs are
// matched without regard to case, because open requests are lower case.
func (r *mbRunner) VerifyReport(id, vmID string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, plan := range r.plans {
		if !strings.EqualFold(plan.ID, id) {
			continue
		}
		for _, vm := range plan.VMs {
			if strings.EqualFold(vm.ID, vmID) && vm.Verify != nil {
				return vm.Verify.Report
			}
		}
	}
	return ""
}
