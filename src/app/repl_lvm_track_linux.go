//go:build linux

package main

// Change tracking for the Linux agent against real LVM (repl_lvm_track.go
// has the rules). Only this agent's own snapshots are created, renamed or
// removed: names that match replLVMBasePattern for the job, or the round's
// own snapshot.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// replLinuxTrackedLV is one logical volume of a round.
type replLinuxTrackedLV struct {
	key, label, vg, lv string
	size               int64
	round              string // this round's snapshot
	file               *os.File
	segments           map[string][]replLVMSegment // by disk
	tracked            map[string][]vmCopyRange    // by disk, what tracking chose; nil when read in full
	check              bool                        // read in full to check tracking
	keep               bool                        // make this round's snapshot the base
}

type replLinuxTracker struct {
	store *replTrackStore
	state replLVMTrackState
	job   string
	now   time.Time
	log   func(string)
	vols  []*replLinuxTrackedLV
	// ours: disk ranges of this agent's snapshot stores, never read (they
	// are free space in the copy once the metadata leaves them out).
	ours map[string][]vmCopyRange
}

func newReplLinuxTracker(dir, job string, log func(string)) *replLinuxTracker {
	if dir == "" {
		return nil
	}
	store, err := newReplTrackStore(dir, job)
	if err != nil {
		return nil
	}
	return &replLinuxTracker{store: store, state: store.LoadLVM(), job: job, now: time.Now(), log: log, ours: map[string][]vmCopyRange{}}
}

// replDMName is device-mapper's name for a logical volume.
func replDMName(vg, lv string) string {
	return strings.ReplaceAll(vg, "-", "--") + "-" + strings.ReplaceAll(lv, "-", "--")
}

// replLinuxBases lists this job's base snapshots: "vg/name" to origin and
// attributes.
func replLinuxBases(job string) (map[string][2]string, error) {
	out, err := replExec("lvs", "--reportformat", "json", "-o", "vg_name,lv_name,lv_attr,origin")
	if err != nil {
		return nil, err
	}
	rows, err := replParseLVMRows([]byte(out))
	if err != nil {
		return nil, err
	}
	bases := map[string][2]string{}
	for _, row := range rows {
		if m := replLVMBasePattern.FindStringSubmatch(row["lv_name"]); m != nil && (job == "" || m[1] == job) {
			bases[row["vg_name"]+"/"+row["lv_name"]] = [2]string{row["origin"], row["lv_attr"]}
		}
	}
	return bases, nil
}

// replRemoveLinuxBases removes the base snapshots of a job ("" for every
// job), for a deleted or cut-over job and at uninstall.
func replRemoveLinuxBases(job string) {
	if !replHaveLVM() {
		return
	}
	bases, err := replLinuxBases(job)
	if err != nil {
		return
	}
	for name := range bases {
		replExec("lvremove", "-f", name)
	}
}

// prepare removes bases the state does not name and drops the state's
// bases that are gone, invalid or of a volume whose size changed. lvs holds
// the current logical volumes.
func (t *replLinuxTracker) prepare(lvs []replLinuxLV) {
	bases, err := replLinuxBases(t.job)
	if err != nil {
		t.log("Change tracking cannot list its snapshots, so every volume is read in full: " + err.Error())
		bases = map[string][2]string{}
		for key, entry := range t.state.Volumes {
			entry.Name = ""
			t.state.Volumes[key] = entry
		}
	}
	sizes := map[string]int64{}
	for _, lv := range lvs {
		sizes[lv.VG+"/"+lv.LV] = lv.Size
	}
	named := map[string]bool{}
	for key, entry := range t.state.Volumes {
		if entry.Name == "" {
			continue
		}
		vg := strings.SplitN(key, "/", 2)[0]
		base, ok := bases[vg+"/"+entry.Name]
		reason := ""
		switch {
		case !ok:
			reason = "its snapshot from the last round is gone"
		case base[0] != strings.SplitN(key, "/", 2)[1]:
			reason = "its snapshot from the last round belongs to another volume"
		case len(base[1]) > 4 && base[1][4] == 'I':
			reason = "its snapshot from the last round ran out of space"
		case sizes[key] != entry.Size:
			reason = "the volume changed size"
		}
		if reason != "" {
			t.log(fmt.Sprintf("/dev/%s: %s, so it is read in full this round.", key, reason))
			if ok {
				replExec("lvremove", "-f", vg+"/"+entry.Name)
			}
			entry.Name = ""
			t.state.Volumes[key] = entry
			continue
		}
		named[vg+"/"+entry.Name] = true
	}
	for name := range bases {
		if !named[name] {
			replExec("lvremove", "-f", name)
		}
	}
}

// basesOf lists the bases in one volume group.
func (t *replLinuxTracker) basesOf(vg string) []string {
	list := []string{}
	for key, entry := range t.state.Volumes {
		if entry.Name != "" && strings.SplitN(key, "/", 2)[0] == vg {
			list = append(list, entry.Name)
		}
	}
	return list
}

// freeVG removes a volume group's bases to make room for a round's
// snapshot; their volumes are read in full this round and tracked again
// from it. It reports whether any base was removed.
func (t *replLinuxTracker) freeVG(vg string) bool {
	removed := false
	for key, entry := range t.state.Volumes {
		if entry.Name == "" || strings.SplitN(key, "/", 2)[0] != vg {
			continue
		}
		replExec("lvremove", "-f", vg+"/"+entry.Name)
		entry.Name = ""
		t.state.Volumes[key] = entry
		removed = true
	}
	if removed {
		t.log(fmt.Sprintf("Volume group %s: the snapshots kept for change tracking were removed to make room for this round's snapshot, so its volumes are read in full this round.", vg))
	}
	return removed
}

// dropVG removes a volume group's bases before its metadata is read again,
// and stops tracking its volumes (the metadata cannot be rewritten).
func (t *replLinuxTracker) dropVG(vg, reason string) {
	for key, entry := range t.state.Volumes {
		if strings.SplitN(key, "/", 2)[0] != vg {
			continue
		}
		if entry.Name != "" {
			replExec("lvremove", "-f", vg+"/"+entry.Name)
		}
		entry.Name = ""
		entry.Disabled = "its LVM metadata could not be copied without the tracking snapshot (" + reason + ")"
		t.state.Volumes[key] = entry
	}
	t.log(fmt.Sprintf("Volume group %s: change tracking is off, because %s. Its volumes are read in full.", vg, reason))
}

// replDeviceOf reads the major:minor of a device node.
func replDeviceOf(path string) (string, error) {
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	text := replSysRead(filepath.Join("/sys/class/block", filepath.Base(real), "dev"))
	if text == "" {
		return "", fmt.Errorf("%s has no device number", path)
	}
	return text, nil
}

// noteStore records the disk ranges of a snapshot store so rounds skip it.
func (t *replLinuxTracker) noteStore(disks map[string]replLinuxDisk, vg, name string) {
	device, err := replDeviceOf("/dev/mapper/" + replDMName(vg, name) + "-cow")
	if err != nil {
		return
	}
	segments, err := replDMTable(device)
	if err != nil {
		return
	}
	for _, s := range segments {
		if disk, at, ok := replLinuxLocate(disks, s.Device, s.Offset); ok {
			t.ours[disk] = append(t.ours[disk], vmCopyRange{Start: at, Length: s.Length})
		}
	}
}

// replDirectReader reads a block device with O_DIRECT, so it sees what the
// kernel wrote to the snapshot store and not an older page cache copy.
type replDirectReader struct{ file *os.File }

func (r replDirectReader) ReadAt(p []byte, off int64) (int, error) {
	const align = 4096
	start := off / align * align
	end := (off + int64(len(p)) + align - 1) / align * align
	raw := make([]byte, end-start+align)
	shift := int((align - uintptr(unsafe.Pointer(&raw[0]))%align) % align)
	buf := raw[shift : shift+int(end-start)]
	n, err := r.file.ReadAt(buf, start)
	if int64(n) < off-start+int64(len(p)) {
		if err == nil {
			err = errors.New("short read")
		}
		return 0, err
	}
	return copy(p, buf[off-start:]), nil
}

// plan decides how one logical volume of the round is read: it returns, per
// disk, the ranges to read for it (all its segments when read in full).
func (t *replLinuxTracker) plan(disks map[string]replLinuxDisk, lv replLinuxLV, round string, file *os.File, segments map[string][]replLVMSegment) map[string][]vmCopyRange {
	key := lv.VG + "/" + lv.LV
	label := "/dev/" + key
	entry := t.state.Volumes[key]
	vol := &replLinuxTrackedLV{key: key, label: label, vg: lv.VG, lv: lv.LV, size: lv.Size, round: round, file: file, segments: segments}
	t.vols = append(t.vols, vol)
	onDisks := func(ranges []vmCopyRange) map[string][]vmCopyRange {
		out := map[string][]vmCopyRange{}
		for disk, list := range segments {
			out[disk] = replLVMToDisk(ranges, list)
		}
		return out
	}
	whole := onDisks([]vmCopyRange{{Start: 0, Length: lv.Size}})
	t.noteStore(disks, lv.VG, round)
	if entry.Disabled != "" {
		return whole
	}
	vol.keep = true
	if entry.Name == "" {
		vol.check = true // a full read: a fresh starting point
		t.log(fmt.Sprintf("%s: read in full; later rounds read only what changed.", label))
		return whole
	}
	t.noteStore(disks, lv.VG, entry.Name)
	cow, err := os.OpenFile("/dev/mapper/"+replDMName(lv.VG, entry.Name)+"-cow", os.O_RDONLY|syscall.O_DIRECT, 0)
	if err != nil {
		vol.check = true
		t.log(fmt.Sprintf("%s: read in full (the last round's snapshot cannot be opened: %v).", label, err))
		return whole
	}
	info, _ := cow.Seek(0, 2)
	chunk, changed, err := replCOWChanged(replDirectReader{cow}, info)
	cow.Close()
	if err != nil {
		vol.check = true
		t.log(fmt.Sprintf("%s: read in full (%v).", label, err))
		return whole
	}
	inVolume := replLVMChangedRanges(chunk, changed, lv.Size)
	tracked := onDisks(inVolume)
	if t.now.Sub(entry.LastCheck) >= replTrackCheckEvery {
		vol.check, vol.tracked = true, tracked
		t.log(fmt.Sprintf("%s: reading all %s to check change tracking.", label, vmFormatBytes(lv.Size)))
		return whole
	}
	t.log(fmt.Sprintf("%s: %s changed since the last round.", label, vmFormatBytes(replRangeBytes(inVolume))))
	return tracked
}

// commit checks tracking against a full read, makes each kept round
// snapshot the new base and removes the old one. It runs once every disk was
// sent.
func (t *replLinuxTracker) commit(results map[string]*vmCopyResult) error {
	for _, vol := range t.vols {
		entry := t.state.Volumes[vol.key]
		if vol.check && vol.tracked != nil {
			missed := 0
			for disk, list := range vol.segments {
				result := results[disk]
				if result == nil {
					continue
				}
				missed += len(replMissedChunks(vol.tracked[disk], replChunksIn(result.ChangedChunks, result.State.ChunkSize, list), result.State.ChunkSize))
			}
			if missed > 0 {
				entry.Disabled = fmt.Sprintf("the check on %s found %d changed chunks tracking did not report", t.now.UTC().Format(time.RFC3339), missed)
				vol.keep = false
				t.log(fmt.Sprintf("%s: %s, so it is read in full from now on.", vol.label, entry.Disabled))
			} else {
				t.log(fmt.Sprintf("%s: the check found no change that tracking missed.", vol.label))
			}
		}
		if vol.check {
			entry.LastCheck = t.now
		}
		old := entry.Name
		if vol.keep {
			t.state.Serial++
			name := replLVMBaseName(t.job, t.state.Serial)
			if vol.file != nil {
				vol.file.Close()
			}
			if _, err := replExec("lvrename", vol.vg, vol.round, name); err != nil {
				// The old base still holds every change since it was
				// taken, so the next round can follow it.
				t.log(fmt.Sprintf("%s: this round's snapshot could not be kept (%v); the next round follows the previous one.", vol.label, err))
				t.state.Volumes[vol.key] = entry
				continue
			}
			entry.Name, entry.Size = name, vol.size
		} else {
			entry.Name = ""
		}
		if old != "" && old != entry.Name {
			replExec("lvremove", "-f", vol.vg+"/"+old)
		}
		t.state.Volumes[vol.key] = entry
	}
	return t.store.SaveLVM(t.state)
}

// save keeps state changes made before the round (bases dropped), for a
// round that never commits.
func (t *replLinuxTracker) save() {
	if t != nil {
		t.store.SaveLVM(t.state)
	}
}

// Forget removes a deleted job's tracking snapshots and state.
func (p replLinuxPlatform) Forget(job string) {
	if !replJobIDPattern.MatchString(job) {
		return
	}
	replRemoveLinuxBases(job)
	if p.TrackDir != "" {
		if store, err := newReplTrackStore(p.TrackDir, job); err == nil {
			store.Forget()
		}
	}
}

// ReleaseTracking runs when a job is cut over: no round follows, so its
// tracking snapshots go.
func (p replLinuxPlatform) ReleaseTracking(job string) { p.Forget(job) }
