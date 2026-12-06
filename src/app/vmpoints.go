package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Recovery points (2026-11-30, owner: keep a history of copies, not only
// the latest). A copy is one VHDX that every round brings up to date in
// place. With recovery points on, a round first saves the chunks it is about
// to overwrite in an undo journal beside the copy (<copy>.points\open.undo),
// written and flushed before the copy changes, so a round that stops part
// way still leaves the point before it whole. When the round finishes the
// journal is sealed as <seq>.undo: it restores the point that round replaced.
//
// Point j (the one sealed journal j restores) is the copy with, for every
// chunk, the record of the oldest journal numbered j or later that holds
// it. So the newest copy needs nothing, older points need the journals
// after them, and only the oldest journal can ever be removed. A test VM at
// an earlier point runs on a differencing disk of the copy that holds those
// chunks (vmBuildPointDisk); going back to a point writes them into the copy
// as a round of its own, whose journal keeps the newer copy as a point.
//
// The journals are valid only while the copy changes through this sink:
// anything that rebuilds the record from the disk (a rescan) or runs a VM on
// the copy (a cutover, a production VM from copies) removes them.

const (
	vmPointsSuffix    = ".points"
	vmPointsOpenName  = "open.undo"
	vmPointsMagic     = "SIMMPNT1"
	vmPointsRecMagic  = "RCD1"
	vmPointsVersion   = 1
	vmPointsMaxKeep   = 96
	vmPointsMaxHours  = 24 * 30
	vmPointsOpenSeq   = 1<<31 - 1
	vmPointsCheckFree = 64 << 20
)

// vmPointPolicy is how many earlier points a copy keeps and how much room
// they may take. Keep 0 turns recovery points off.
type vmPointPolicy struct {
	// Keep is how many earlier points are kept besides the newest copy.
	Keep int `json:"keep"`
	// MaxHours drops points older than this; 0 keeps them whatever their age.
	MaxHours int `json:"maxHours"`
	// MinFreePercent and MinFreeGB: the oldest points are removed (and a
	// round stops keeping the point before it) rather than let the copy's
	// volume fall below the larger of the two.
	MinFreePercent int `json:"minFreePercent"`
	MinFreeGB      int `json:"minFreeGB"`
	// MaxPercent limits a disk's points together to this share of the
	// disk's size; 0 is no limit.
	MaxPercent int `json:"maxPercent"`
	// NoCheckpoint turns off the checkpoint of a new Hyper-V VM before its
	// first start (tcheckpoint.go). Since 3.5.16 the checkpoint is removed
	// once the VM's fix-up and role checks pass; CheckpointWarnHours is when
	// one still kept becomes a warning (0 for 24 hours). CheckpointHours is
	// the earlier versions' removal time, kept for rollback versions.
	NoCheckpoint        bool `json:"noCheckpoint,omitempty"`
	CheckpointHours     int  `json:"checkpointHours,omitempty"`
	CheckpointWarnHours int  `json:"checkpointWarnHours,omitempty"`
}

func vmDefaultPointPolicy() vmPointPolicy {
	return vmPointPolicy{Keep: 8, MaxHours: 48, MinFreePercent: 15, MinFreeGB: 20, MaxPercent: 100}
}

func (p vmPointPolicy) Validate() error {
	switch {
	case p.Keep < 0 || p.Keep > vmPointsMaxKeep:
		return fmt.Errorf("keep 0 to %d earlier recovery points", vmPointsMaxKeep)
	case p.MaxHours < 0 || p.MaxHours > vmPointsMaxHours:
		return fmt.Errorf("keep recovery points for at most %d hours (0 is no age limit)", vmPointsMaxHours)
	case p.MinFreePercent < 0 || p.MinFreePercent > 50:
		return errors.New("keep 0 to 50 percent of the volume free")
	case p.MinFreeGB < 0 || p.MinFreeGB > 100000:
		return errors.New("keep 0 to 100000 GB of the volume free")
	case p.MaxPercent < 0 || p.MaxPercent > 1000:
		return errors.New("let a disk's recovery points take 0 to 1000 percent of its size (0 is no limit)")
	case p.CheckpointHours < 0 || p.CheckpointHours > tcMaxHours:
		return fmt.Errorf("keep checkpoints of new VMs for 1 to %d hours", tcMaxHours)
	case p.CheckpointWarnHours < 0 || p.CheckpointWarnHours > tcMaxHours:
		return fmt.Errorf("warn about a checkpoint of a new VM after 1 to %d hours", tcMaxHours)
	}
	return nil
}

// vmPointsFree reads a folder's free and total bytes; set on Windows. With
// nil (tests, other systems) the space guard is skipped.
var vmPointsFree func(path string) (free, total uint64, ok bool)

// vmPointOptions are a sink's recovery point settings for one round.
type vmPointOptions struct {
	Policy vmPointPolicy
	// Free overrides vmPointsFree (tests).
	Free func(path string) (free, total uint64, ok bool)
	// Log reports points removed for space or age.
	Log func(string)
	// now is replaced by tests.
	now func() time.Time
}

func (o *vmPointOptions) enabled() bool { return o != nil && o.Policy.Keep > 0 }

func (o *vmPointOptions) clock() time.Time {
	if o != nil && o.now != nil {
		return o.now()
	}
	return time.Now()
}

func (o *vmPointOptions) log(text string) {
	if o != nil && o.Log != nil {
		o.Log(text)
	}
}

func (o *vmPointOptions) free(path string) (uint64, uint64, bool) {
	if o != nil && o.Free != nil {
		return o.Free(path)
	}
	if vmPointsFree != nil {
		return vmPointsFree(path)
	}
	return 0, 0, false
}

// short says whether the copy's volume is below the policy's reserve.
func (o *vmPointOptions) short(folder string) bool {
	free, total, ok := o.free(folder)
	if !ok || total == 0 {
		return false
	}
	reserve := uint64(o.Policy.MinFreeGB) << 30
	if percent := total / 100 * uint64(o.Policy.MinFreePercent); percent > reserve {
		reserve = percent
	}
	if reserve > total/2 {
		reserve = total / 2
	}
	return free < reserve
}

func vmPointsDir(target string) string { return target + vmPointsSuffix }

// vmPointMark names a point: when its round's copy began, and the round.
type vmPointMark struct {
	At       time.Time `json:"at"`
	Round    string    `json:"round,omitempty"`
	Verified bool      `json:"verified,omitempty"`
}

type vmPointHeader struct {
	Version   int         `json:"version"`
	Source    string      `json:"source"`
	Size      int64       `json:"size"`
	ChunkSize int64       `json:"chunkSize"`
	Restores  vmPointMark `json:"restores"`
	Created   time.Time   `json:"created"`
}

type vmUndoRecord struct {
	at     int64 // where the data starts in the journal
	length int64 // 0 for a zero chunk
	hash   string
}

// vmUndoJournal is one round's saved chunks.
type vmUndoJournal struct {
	path    string
	seq     int
	file    *os.File
	header  vmPointHeader
	records map[int]vmUndoRecord
	end     int64
}

func vmPointsSeqOf(name string) (int, bool) {
	if name == vmPointsOpenName {
		return vmPointsOpenSeq, true
	}
	base := strings.TrimSuffix(name, ".undo")
	if base == name || len(base) != 6 {
		return 0, false
	}
	seq, err := strconv.Atoi(base)
	return seq, err == nil && seq > 0
}

func vmPointsName(seq int) string {
	if seq == vmPointsOpenSeq {
		return vmPointsOpenName
	}
	return fmt.Sprintf("%06d.undo", seq)
}

// vmCreateUndoJournal starts the journal of a round over a whole copy.
func vmCreateUndoJournal(target string, header vmPointHeader) (*vmUndoJournal, error) {
	dir := vmPointsDir(target)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, vmPointsOpenName)
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, err
	}
	header.Version = vmPointsVersion
	raw, _ := json.Marshal(header)
	buffer := make([]byte, 12+len(raw))
	copy(buffer, vmPointsMagic)
	binary.LittleEndian.PutUint32(buffer[8:], uint32(len(raw)))
	copy(buffer[12:], raw)
	if _, err := file.Write(buffer); err == nil {
		err = file.Sync()
	}
	if err != nil {
		file.Close()
		os.Remove(path)
		return nil, err
	}
	return &vmUndoJournal{path: path, seq: vmPointsOpenSeq, file: file, header: header, records: map[int]vmUndoRecord{}, end: int64(len(buffer))}, nil
}

// vmOpenUndoJournal reads a journal's header and record index. Writable
// journals lose a record cut short by a crash (its chunk was never written
// to the copy, because each record is flushed first).
func vmOpenUndoJournal(path string, writable bool) (*vmUndoJournal, error) {
	seq, ok := vmPointsSeqOf(filepath.Base(path))
	if !ok {
		return nil, fmt.Errorf("%s is not a recovery point journal", path)
	}
	flag := os.O_RDONLY
	if writable {
		flag = os.O_RDWR
	}
	file, err := os.OpenFile(path, flag, 0)
	if err != nil {
		return nil, err
	}
	fail := func(err error) (*vmUndoJournal, error) {
		file.Close()
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	info, err := file.Stat()
	if err != nil {
		return fail(err)
	}
	size := info.Size()
	head := make([]byte, 12)
	if _, err := file.ReadAt(head, 0); err != nil || string(head[:8]) != vmPointsMagic {
		return fail(errors.New("not a recovery point journal"))
	}
	length := int64(binary.LittleEndian.Uint32(head[8:]))
	if length > 1<<20 || 12+length > size {
		return fail(errors.New("the journal header is damaged"))
	}
	raw := make([]byte, length)
	if _, err := file.ReadAt(raw, 12); err != nil {
		return fail(err)
	}
	j := &vmUndoJournal{path: path, seq: seq, file: file, records: map[int]vmUndoRecord{}}
	if err := json.Unmarshal(raw, &j.header); err != nil || j.header.Version != vmPointsVersion || j.header.ChunkSize <= 0 {
		return fail(errors.New("the journal header is damaged"))
	}
	at := 12 + length
	record := make([]byte, 13)
	for at < size {
		if at+13 > size {
			break
		}
		if _, err := file.ReadAt(record, at); err != nil || string(record[:4]) != vmPointsRecMagic {
			break
		}
		index := int(binary.LittleEndian.Uint32(record[4:]))
		dataLength := int64(binary.LittleEndian.Uint32(record[8:]))
		hashLength := int64(record[12])
		if hashLength == 0 || hashLength > 64 || at+13+hashLength+dataLength > size || dataLength > j.header.ChunkSize {
			break
		}
		hash := make([]byte, hashLength)
		if _, err := file.ReadAt(hash, at+13); err != nil {
			break
		}
		if _, seen := j.records[index]; !seen {
			j.records[index] = vmUndoRecord{at: at + 13 + hashLength, length: dataLength, hash: string(hash)}
		}
		at += 13 + hashLength + dataLength
	}
	if at != size {
		if !writable {
			if seq != vmPointsOpenSeq {
				return fail(errors.New("the journal is damaged"))
			}
		} else if err := file.Truncate(at); err != nil {
			return fail(err)
		}
	}
	j.end = at
	return j, nil
}

// save appends a chunk's earlier content and flushes it, before the copy is
// changed.
func (j *vmUndoJournal) save(index int, data []byte, hash string) error {
	if _, seen := j.records[index]; seen {
		return nil
	}
	length := 0
	if hash != vmCopyZeroHash {
		length = len(data)
	}
	buffer := make([]byte, 13+len(hash)+length)
	copy(buffer, vmPointsRecMagic)
	binary.LittleEndian.PutUint32(buffer[4:], uint32(index))
	binary.LittleEndian.PutUint32(buffer[8:], uint32(length))
	buffer[12] = byte(len(hash))
	copy(buffer[13:], hash)
	copy(buffer[13+len(hash):], data[:length])
	if _, err := j.file.WriteAt(buffer, j.end); err != nil {
		return err
	}
	if err := j.file.Sync(); err != nil {
		return err
	}
	j.records[index] = vmUndoRecord{at: j.end + 13 + int64(len(hash)), length: int64(length), hash: hash}
	j.end += int64(len(buffer))
	return nil
}

// read returns a record's chunk (zeros for a zero chunk), checked against
// its hash.
func (j *vmUndoJournal) read(index int, p []byte) error {
	record, ok := j.records[index]
	if !ok {
		return fmt.Errorf("chunk %d is not in %s", index, j.path)
	}
	if record.hash == vmCopyZeroHash {
		for i := range p {
			p[i] = 0
		}
		return nil
	}
	if record.length != int64(len(p)) {
		return fmt.Errorf("chunk %d in %s is %d bytes, not %d", index, j.path, record.length, len(p))
	}
	if _, err := j.file.ReadAt(p, record.at); err != nil {
		return err
	}
	sum := sha256.Sum256(p)
	if hex.EncodeToString(sum[:]) != record.hash {
		return fmt.Errorf("chunk %d in %s does not match its hash; the recovery point is damaged", index, j.path)
	}
	return nil
}

func (j *vmUndoJournal) bytes() int64 { return j.end }

func (j *vmUndoJournal) Close() error {
	if j == nil || j.file == nil {
		return nil
	}
	err := j.file.Close()
	j.file = nil
	return err
}

// seal closes the open journal under the next number.
func (j *vmUndoJournal) seal() error {
	dir := filepath.Dir(j.path)
	if err := j.file.Sync(); err != nil {
		return err
	}
	if err := j.Close(); err != nil {
		return err
	}
	journals, _ := vmPointsJournalNames(dir)
	next := 1
	for _, seq := range journals {
		if seq != vmPointsOpenSeq && seq >= next {
			next = seq + 1
		}
	}
	return os.Rename(j.path, filepath.Join(dir, vmPointsName(next)))
}

// vmPointsJournalNames lists the journal numbers in a points folder,
// oldest first (the open journal last).
func vmPointsJournalNames(dir string) ([]int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	list := []int{}
	for _, entry := range entries {
		if seq, ok := vmPointsSeqOf(entry.Name()); ok && !entry.IsDir() {
			list = append(list, seq)
		}
	}
	sort.Ints(list)
	return list, nil
}

// vmRecoveryPoint is one point of one copied disk. Seq 0 is the copy as it
// is; others are restored by the journals from Seq on.
type vmRecoveryPoint struct {
	Seq      int       `json:"seq"`
	At       time.Time `json:"at"`
	Round    string    `json:"round,omitempty"`
	Verified bool      `json:"verified,omitempty"`
	// Bytes is the room the journal that restores it takes.
	Bytes int64 `json:"bytes,omitempty"`
	// Pending is a point kept by a round that has not finished: the copy
	// is part way to the next point, and this is the last whole one.
	Pending bool `json:"pending,omitempty"`
}

// vmCopyPoints lists a copy's points, newest first. The copy itself counts
// only while its record says it is whole.
func vmCopyPoints(target string) ([]vmRecoveryPoint, error) {
	state, err := loadVMCopyState(target)
	if err != nil {
		return nil, err
	}
	points := []vmRecoveryPoint{}
	if state.Complete {
		at := state.PointAt
		if at.IsZero() {
			at = state.Updated
		}
		points = append(points, vmRecoveryPoint{Seq: 0, At: at, Round: state.Round, Verified: state.Verified})
	}
	dir := vmPointsDir(target)
	seqs, err := vmPointsJournalNames(dir)
	if os.IsNotExist(err) {
		return points, nil
	}
	if err != nil {
		return nil, err
	}
	for i := len(seqs) - 1; i >= 0; i-- {
		if seqs[i] == vmPointsOpenSeq && state.Complete {
			continue // a leftover; the next round replaces it
		}
		j, err := vmOpenUndoJournal(filepath.Join(dir, vmPointsName(seqs[i])), false)
		if err != nil {
			return nil, err
		}
		points = append(points, vmRecoveryPoint{Seq: seqs[i], At: j.header.Restores.At, Round: j.header.Restores.Round, Verified: j.header.Restores.Verified, Bytes: j.bytes(), Pending: seqs[i] == vmPointsOpenSeq})
		j.Close()
	}
	return points, nil
}

// vmPointOverlay is what a point changes on top of the copy: for each chunk
// the journal that holds its content at that point.
type vmPointOverlay struct {
	state    *vmCopyState
	journals []*vmUndoJournal
	chunks   map[int]*vmUndoJournal
	mark     vmPointMark
}

func (o *vmPointOverlay) Close() {
	for _, j := range o.journals {
		j.Close()
	}
}

// indexes lists the chunks the point changes, in order.
func (o *vmPointOverlay) indexes() []int {
	list := make([]int, 0, len(o.chunks))
	for index := range o.chunks {
		list = append(list, index)
	}
	sort.Ints(list)
	return list
}

// hashes is the copy record's hash list at the point.
func (o *vmPointOverlay) hashes() []string {
	out := append([]string(nil), o.state.Hashes...)
	for index, j := range o.chunks {
		out[index] = j.records[index].hash
	}
	return out
}

// vmOpenPointOverlay reads the journals that make point seq of a copy.
func vmOpenPointOverlay(target string, seq int) (*vmPointOverlay, error) {
	state, err := loadVMCopyState(target)
	if err != nil {
		return nil, err
	}
	if seq <= 0 {
		return nil, errors.New("choose an earlier recovery point")
	}
	dir := vmPointsDir(target)
	seqs, err := vmPointsJournalNames(dir)
	if err != nil {
		return nil, fmt.Errorf("the copy %s has no earlier recovery points", filepath.Base(target))
	}
	overlay := &vmPointOverlay{state: state, chunks: map[int]*vmUndoJournal{}}
	found := false
	for _, s := range seqs {
		if s < seq || (s == vmPointsOpenSeq && state.Complete) {
			continue
		}
		j, err := vmOpenUndoJournal(filepath.Join(dir, vmPointsName(s)), false)
		if err != nil {
			overlay.Close()
			return nil, err
		}
		if j.header.Size != state.Size || j.header.ChunkSize != state.ChunkSize || j.header.Source != state.Source {
			j.Close()
			overlay.Close()
			return nil, fmt.Errorf("%s does not belong to this copy", j.path)
		}
		if s == seq {
			found, overlay.mark = true, j.header.Restores
		}
		overlay.journals = append(overlay.journals, j)
		for index := range j.records {
			if _, taken := overlay.chunks[index]; !taken {
				overlay.chunks[index] = j
			}
		}
	}
	if !found {
		overlay.Close()
		return nil, errors.New("that recovery point is no longer kept")
	}
	if !state.Complete && seqs[len(seqs)-1] != vmPointsOpenSeq {
		overlay.Close()
		return nil, errors.New("the copy is part way through a round that kept no recovery point")
	}
	return overlay, nil
}

// vmPruneCopyPoints removes the oldest journals the policy no longer keeps.
// keepAtLeast journals always stay (a revert keeps its own).
func vmPruneCopyPoints(target string, options *vmPointOptions, keepAtLeast int) {
	dir := vmPointsDir(target)
	seqs, err := vmPointsJournalNames(dir)
	if err != nil {
		return
	}
	sealed := []int{}
	for _, seq := range seqs {
		if seq != vmPointsOpenSeq {
			sealed = append(sealed, seq)
		}
	}
	type item struct {
		seq   int
		at    time.Time
		bytes int64
	}
	items := []item{}
	total := int64(0)
	size := int64(0)
	for _, seq := range sealed {
		j, err := vmOpenUndoJournal(filepath.Join(dir, vmPointsName(seq)), false)
		if err != nil {
			// A damaged journal and every older one are no use: drop them.
			for _, old := range items {
				os.Remove(filepath.Join(dir, vmPointsName(old.seq)))
			}
			os.Remove(filepath.Join(dir, vmPointsName(seq)))
			options.log(fmt.Sprintf("%s: a damaged recovery point and the ones before it were removed: %v", filepath.Base(target), err))
			items, total = nil, 0
			continue
		}
		items = append(items, item{seq, j.header.Restores.At, j.bytes()})
		total += j.bytes()
		size = j.header.Size
		j.Close()
	}
	keep := 0
	if options != nil {
		keep = options.Policy.Keep
	}
	if keep < keepAtLeast {
		keep = keepAtLeast
	}
	now := options.clock()
	for len(items) > keepAtLeast {
		oldest := items[0]
		reason := ""
		switch {
		case len(items) > keep:
			reason = ""
		case options != nil && options.Policy.MaxHours > 0 && now.Sub(oldest.at) > time.Duration(options.Policy.MaxHours)*time.Hour:
			reason = "older than " + strconv.Itoa(options.Policy.MaxHours) + " hours"
		case options != nil && options.Policy.MaxPercent > 0 && size > 0 && total > size/100*int64(options.Policy.MaxPercent):
			reason = "the points of this disk reached " + strconv.Itoa(options.Policy.MaxPercent) + "% of its size"
		case options != nil && options.short(filepath.Dir(target)):
			reason = "the volume is short of free space"
		default:
			return
		}
		if err := os.Remove(filepath.Join(dir, vmPointsName(oldest.seq))); err != nil {
			options.log(fmt.Sprintf("%s: the oldest recovery point could not be removed: %v", filepath.Base(target), err))
			return
		}
		if reason != "" {
			options.log(fmt.Sprintf("%s: the recovery point from %s was removed (%s).", filepath.Base(target), uiWhen(oldest.at), reason))
		}
		total -= oldest.bytes
		items = items[1:]
	}
}

// vmDropCopyPoints removes every recovery point of a copy, for when the
// copy changes outside the copy engine (a VM now runs on it).
func vmDropCopyPoints(target string) error {
	dir := vmPointsDir(target)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil
	}
	seqs, err := vmPointsJournalNames(dir)
	if err != nil {
		return err
	}
	for _, seq := range seqs {
		if err := os.Remove(filepath.Join(dir, vmPointsName(seq))); err != nil {
			return err
		}
	}
	os.Remove(dir) // only when nothing else is in it
	return nil
}

// vmPointWriter is what a point's chunks are written into: a differencing
// disk (a test at that point) or the copy's own sink (going back to it).
type vmPointWriter func(index int, data []byte, hash string) error

func (o *vmPointOverlay) writeTo(write vmPointWriter, progress func(done, total int)) error {
	indexes := o.indexes()
	buffer := make([]byte, o.state.ChunkSize)
	for done, index := range indexes {
		chunk := buffer[:vmChunkLength(o.state, index)]
		j := o.chunks[index]
		if err := j.read(index, chunk); err != nil {
			return err
		}
		if err := write(index, chunk, j.records[index].hash); err != nil {
			return err
		}
		if progress != nil && (done%16 == 0 || done == len(indexes)-1) {
			progress(done+1, len(indexes))
		}
	}
	return nil
}

// vmBuildPointDisk makes child, a new differencing disk of the copy at
// target, that reads as the copy did at point seq. parentLocator is the
// copy's path as the host that opens the child sees it (it differs from
// target when the copy is reached through an administrative share). The
// copy itself is only read.
func vmBuildPointDisk(target string, seq int, child, parentLocator string) (vmPointMark, error) {
	overlay, err := vmOpenPointOverlay(target, seq)
	if err != nil {
		return vmPointMark{}, err
	}
	defer overlay.Close()
	disk, err := createDifferencingVHDX(child, target, parentLocator)
	if err != nil {
		return vmPointMark{}, err
	}
	err = overlay.writeTo(func(index int, data []byte, hash string) error {
		return disk.writeDifferencing(int64(index)*overlay.state.ChunkSize, data)
	}, nil)
	if closeErr := disk.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(child)
		return vmPointMark{}, err
	}
	return overlay.mark, nil
}

// vmRevertCopy writes point seq into the copy itself. The copy's sink keeps
// what it replaces as a recovery point of its own, so going back can be
// undone the same way. The change ID is cleared: the next round compares
// every chunk instead of trusting changed block tracking.
func vmRevertCopy(target string, seq int, options *vmPointOptions, progress func(done, total int)) (vmPointMark, error) {
	overlay, err := vmOpenPointOverlay(target, seq)
	if err != nil {
		return vmPointMark{}, err
	}
	mark := overlay.mark
	want := overlay.hashes()
	state := overlay.state
	// Copy the overlay's journals' content before the sink writes: the
	// sink's own journal is new, and the old ones stay as they are.
	revertOptions := &vmPointOptions{Policy: vmDefaultPointPolicy(), Log: nil}
	if options != nil {
		revertOptions.Policy, revertOptions.Free, revertOptions.Log, revertOptions.now = options.Policy, options.Free, options.Log, options.now
	}
	if revertOptions.Policy.Keep < 1 {
		revertOptions.Policy.Keep = 1
	}
	sink := &vmLocalSink{target: target, points: revertOptions, pointAt: mark.At, keepAtLeast: 1}
	opened, _, err := sink.Open(state.Source, state.Size, state.ChunkSize)
	if err != nil {
		overlay.Close()
		return vmPointMark{}, err
	}
	// After a stopped round the sink carries on with that round's journal,
	// which already holds the point the round started from; everything
	// else it saves now still reads as that point, so sealing it keeps the
	// copy as it was before the revert.
	opened.Passes++
	err = overlay.writeTo(func(index int, data []byte, hash string) error {
		if opened.Hashes[index] == hash {
			return nil
		}
		if _, err := sink.Write(index, data, hash); err != nil {
			return err
		}
		opened.Hashes[index] = hash
		return nil
	}, progress)
	overlay.Close()
	if err != nil {
		sink.Checkpoint(opened)
		sink.Close()
		return vmPointMark{}, err
	}
	for index := range want {
		if opened.Hashes[index] != want[index] {
			sink.Checkpoint(opened)
			sink.Close()
			return vmPointMark{}, fmt.Errorf("chunk %d does not match the recovery point after going back to it", index)
		}
	}
	opened.Complete, opened.ChangeID, opened.Round, opened.PointAt = true, "", mark.Round, mark.At
	if _, err := sink.Finish(context.Background(), opened, false); err != nil {
		sink.Close()
		return vmPointMark{}, err
	}
	return mark, nil
}

// vmVMPoint is a point every disk of a VM has: the moment its round began.
type vmVMPoint struct {
	At      time.Time `json:"at"`
	Latest  bool      `json:"latest,omitempty"`
	Pending bool      `json:"pending,omitempty"`
	Bytes   int64     `json:"bytes,omitempty"`
	// Seqs gives each disk's point number, in disk order (0 the copy).
	Seqs []int `json:"seqs"`
}

// vmVMPoints lists the points all of a VM's copies share, newest first.
// Rounds give every disk of a VM the same point time, so points match by
// time; a point a disk lacks (removed for space) is not offered.
func vmVMPoints(targets []string) ([]vmVMPoint, error) {
	if len(targets) == 0 {
		return nil, nil
	}
	perDisk := make([]map[int64]vmRecoveryPoint, len(targets))
	var order []vmRecoveryPoint
	for i, target := range targets {
		points, err := vmCopyPoints(target)
		if err != nil {
			return nil, err
		}
		perDisk[i] = map[int64]vmRecoveryPoint{}
		for _, p := range points {
			key := p.At.Truncate(time.Second).Unix()
			if _, seen := perDisk[i][key]; !seen {
				perDisk[i][key] = p
			}
		}
		if i == 0 {
			order = points
		}
	}
	out := []vmVMPoint{}
	seen := map[int64]bool{}
	for _, p := range order {
		key := p.At.Truncate(time.Second).Unix()
		if seen[key] {
			continue
		}
		seen[key] = true
		point := vmVMPoint{At: p.At, Latest: p.Seq == 0, Pending: p.Pending}
		ok := true
		for _, disk := range perDisk {
			match, has := disk[key]
			if !has || (match.Seq == 0) != point.Latest {
				ok = false
				break
			}
			point.Seqs = append(point.Seqs, match.Seq)
			point.Bytes += match.Bytes
		}
		if ok {
			out = append(out, point)
		}
	}
	return out, nil
}

// vmFindVMPoint finds the point of a VM taken at the given time.
func vmFindVMPoint(targets []string, at time.Time) (vmVMPoint, error) {
	points, err := vmVMPoints(targets)
	if err != nil {
		return vmVMPoint{}, err
	}
	for _, p := range points {
		if p.At.Truncate(time.Second).Equal(at.Truncate(time.Second)) {
			return p, nil
		}
	}
	return vmVMPoint{}, fmt.Errorf("the recovery point from %s is no longer kept for every disk", uiWhen(at))
}

// vmUsableAt is the newest point every disk of a VM can be started from.
func vmUsableAt(targets []string) (time.Time, int) {
	points, err := vmVMPoints(targets)
	if err != nil || len(points) == 0 {
		return time.Time{}, 0
	}
	return points[0].At, len(points) - 1
}

var _ io.Closer = (*vmUndoJournal)(nil)

type vmPointsKey struct{}

// vmWithPoints gives a round the recovery point setting of the plan it
// belongs to.
func vmWithPoints(ctx context.Context, points *vmPointOptions) context.Context {
	return context.WithValue(ctx, vmPointsKey{}, points)
}

func vmPointsFrom(ctx context.Context) *vmPointOptions {
	points, _ := ctx.Value(vmPointsKey{}).(*vmPointOptions)
	return points
}
