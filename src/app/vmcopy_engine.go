package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// The disk copy engine copies a source disk into a dynamic VHDX in fixed
// chunks and records each chunk's SHA-256 in a state file beside the target.
// A stopped copy resumes where it stopped; a repeat run over a finished copy
// is a delta pass that rewrites only the chunks whose hash changed, so a
// final pass after the source VM is shut down is short. Zero chunks are not
// written, which keeps the VHDX sparse.

const (
	vmCopyChunkSize    = 4 << 20
	vmCopyStateVersion = 1
	vmCopyZeroHash     = "zero"
	vmCopyReadRetries  = 4
)

type vmCopyState struct {
	Version   int      `json:"version"`
	Source    string   `json:"source"`
	Target    string   `json:"target"`
	Size      int64    `json:"size"`
	ChunkSize int64    `json:"chunkSize"`
	Hashes    []string `json:"hashes"`
	Passes    int      `json:"passes"`
	// ChangeID is the vSphere changed-block tracking ID the copy matches,
	// so the next round asks only for blocks changed since then.
	ChangeID string `json:"changeId,omitempty"`
	// Round names the replication round (job and recovery point) the
	// finished copy holds, so copies of several disks can be checked to
	// come from the same moment before a VM is started from them.
	Round string `json:"round,omitempty"`
	// Machine describes the computer the copy came from (replication).
	Machine *vmSourceMachine `json:"machine,omitempty"`
	// PointAt is when the round that made the finished copy began (its
	// snapshot), the same for every disk of the round: the recovery point
	// the copy holds (vmpoints.go).
	PointAt  time.Time `json:"pointAt,omitempty"`
	Complete bool      `json:"complete"`
	Verified bool      `json:"verified"`
	Updated  time.Time `json:"updated"`
}

type vmCopyProgress struct {
	Pass         int   `json:"pass"`
	Chunks       int   `json:"chunks"`
	Done         int   `json:"done"`
	BytesRead    int64 `json:"bytesRead"`
	BytesWritten int64 `json:"bytesWritten"`
	Changed      int   `json:"changed"`
	Zero         int   `json:"zero"`
	// BytesSent is what crossed the network after compression, when the
	// sink sends over a network.
	BytesSent int64 `json:"bytesSent,omitempty"`
	// VerifyDone and VerifyTotal count the chunks read back while a
	// finished copy is verified; VerifyTotal is 0 until verify starts.
	VerifyDone  int `json:"verifyDone,omitempty"`
	VerifyTotal int `json:"verifyTotal,omitempty"`
	// VerifyBytes and VerifyTotalBytes are the same in bytes, and
	// VerifyStarted is when the read-back began, so a verify shows the
	// same bar, speed and time left as the copy before it.
	VerifyBytes      int64     `json:"verifyBytes,omitempty"`
	VerifyTotalBytes int64     `json:"verifyTotalBytes,omitempty"`
	VerifyStarted    time.Time `json:"verifyStarted,omitempty"`
}

// vmVerifyBytesOf is how many bytes of a copy of size bytes in chunks of
// chunk bytes the first done chunks hold.
func vmVerifyBytesOf(done int, chunk, size int64) int64 {
	n := int64(done) * chunk
	if n > size {
		n = size
	}
	if n < 0 {
		n = 0
	}
	return n
}

type vmVerifyProgressKey struct{}

// vmWithVerifyProgress gives vmVerifyCopy a function to report how many
// chunks it has read back, so a long verify is not a silent 100%.
func vmWithVerifyProgress(ctx context.Context, progress func(done, total int)) context.Context {
	return context.WithValue(ctx, vmVerifyProgressKey{}, progress)
}

// vmSentCounter is a sink that counts the bytes it sent over the network.
type vmSentCounter interface {
	SentBytes() int64
}

type vmCopyOptions struct {
	ChunkSize int64
	// Verify reads the finished VHDX back and compares every chunk hash.
	Verify   bool
	Progress func(vmCopyProgress)
	// Ranges limits a delta pass to these byte ranges (from changed block
	// tracking); nil means read the whole disk.
	Ranges []vmCopyRange
	// ZeroOutside says that, on a first pass with Ranges, everything outside
	// the ranges is known to be unallocated (zero) on the source.
	ZeroOutside bool
	// ChangeID is recorded when the pass completes.
	ChangeID string
	// Round is recorded when the pass completes (see vmCopyState.Round).
	Round string
	// Machine is recorded with the round (see vmCopyState.Machine).
	Machine *vmSourceMachine
	// PointAt is recorded when the pass completes (vmCopyState.PointAt);
	// zero is when this pass began.
	PointAt time.Time
	// Activity, when set, is called after every chunk ("copying") and
	// before the receiver finishes the copy ("finishing"), so a watchdog
	// can tell a stalled pass from a slow one.
	Activity func(phase string)
	// retryDelay is shortened by tests.
	retryDelay time.Duration
}

type vmCopyRange struct {
	Start  int64 `json:"start"`
	Length int64 `json:"length"`
}

type vmCopyResult struct {
	State    vmCopyState    `json:"state"`
	Progress vmCopyProgress `json:"progress"`
	Resumed  bool           `json:"resumed"`
	// ChangedChunks lists the chunks whose content changed in this pass
	// (not those copied for the first time).
	ChangedChunks []int `json:"-"`
}

func vmCopyStatePath(target string) string { return target + ".copy.json" }

func loadVMCopyState(target string) (*vmCopyState, error) {
	raw, err := os.ReadFile(vmCopyStatePath(target))
	if err != nil {
		return nil, err
	}
	state := &vmCopyState{}
	if err := json.Unmarshal(raw, state); err != nil {
		return nil, fmt.Errorf("the copy record %s is damaged: %w", vmCopyStatePath(target), err)
	}
	if state.Version != vmCopyStateVersion || state.ChunkSize <= 0 || int64(len(state.Hashes)) != (state.Size+state.ChunkSize-1)/state.ChunkSize {
		return nil, fmt.Errorf("the copy record %s does not match this version", vmCopyStatePath(target))
	}
	return state, nil
}

func saveVMCopyState(state *vmCopyState) error {
	state.Updated = time.Now().UTC()
	raw, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	name := vmCopyStatePath(state.Target)
	temporary := name + ".tmp"
	if err := os.WriteFile(temporary, raw, 0600); err != nil {
		return err
	}
	return os.Rename(temporary, name)
}

// vmCopySink is where copied chunks go: a VHDX on this computer, or one on
// a receiver across the network. The sink keeps the authoritative copy
// record; the engine works on the copy Open returns.
type vmCopySink interface {
	// Open creates or resumes the target for this source.
	Open(source string, size, chunkSize int64) (state *vmCopyState, resumed bool, err error)
	// Write stores one chunk whose hash changed. A zero chunk overwrites
	// earlier data only where some was written. It returns bytes written.
	Write(index int, data []byte, hash string) (int64, error)
	// Checkpoint saves progress so a stopped copy resumes here.
	Checkpoint(state *vmCopyState) error
	// Finish flushes, optionally verifies every chunk and saves the record.
	Finish(ctx context.Context, state *vmCopyState, verify bool) (*vmCopyState, error)
	Close() error
}

// vmLocalSink writes a VHDX file and its copy record on this computer.
type vmLocalSink struct {
	target string
	disk   *vhdxFile
	state  *vmCopyState
	// points keeps recovery points (vmpoints.go); nil or Keep 0 keeps none
	// and removes any left from earlier rounds, which a round without its
	// journal would make wrong.
	points *vmPointOptions
	// pointAt replaces the finished copy's PointAt (going back to a point).
	pointAt time.Time
	// keepAtLeast journals survive pruning (going back keeps its own).
	keepAtLeast int
	journal     *vmUndoJournal
	// prior is the whole copy this round started from, the point the
	// round's journal restores; nil when there is none to keep.
	prior     *vmPointMark
	noPoints  bool
	sinceFree int64
}

// startPoints decides, once a copy is open, whether this round keeps the
// point it starts from.
func (s *vmLocalSink) startPoints(state *vmCopyState) error {
	if !s.points.enabled() {
		return vmDropCopyPoints(s.target)
	}
	open := filepath.Join(vmPointsDir(s.target), vmPointsOpenName)
	if state.Complete {
		os.Remove(open) // a leftover of a round whose record was saved after
		at := state.PointAt
		if at.IsZero() {
			at = state.Updated
		}
		s.prior = &vmPointMark{At: at, Round: state.Round, Verified: state.Verified}
		return nil
	}
	if _, err := os.Stat(open); err == nil {
		journal, err := vmOpenUndoJournal(open, true)
		if err != nil {
			// Without it the earlier points no longer match the copy.
			s.points.log(fmt.Sprintf("%s: the recovery points were removed because the open journal could not be read: %v", filepath.Base(s.target), err))
			return vmDropCopyPoints(s.target)
		}
		s.journal = journal
		mark := journal.header.Restores
		s.prior = &mark
		return nil
	}
	// Part way through a round that kept nothing: older points no longer
	// match what the copy will hold.
	return vmDropCopyPoints(s.target)
}

// keepOriginal saves a chunk's content before Write replaces it.
func (s *vmLocalSink) keepOriginal(index int, offset int64, length int64, hash string) error {
	if s.prior == nil || s.noPoints {
		return nil
	}
	previous := s.state.Hashes[index]
	if previous == "" || previous == hash {
		return nil
	}
	if s.journal == nil {
		journal, err := vmCreateUndoJournal(s.target, vmPointHeader{Source: s.state.Source, Size: s.state.Size, ChunkSize: s.state.ChunkSize, Restores: *s.prior, Created: s.points.clock().UTC()})
		if err != nil {
			return fmt.Errorf("keeping the recovery point: %w", err)
		}
		s.journal = journal
	}
	if _, saved := s.journal.records[index]; saved {
		return nil
	}
	s.sinceFree += length
	if s.sinceFree >= vmPointsCheckFree {
		s.sinceFree = 0
		folder := filepath.Dir(s.target)
		if s.points.short(folder) {
			vmPruneCopyPoints(s.target, &vmPointOptions{Policy: vmPointPolicy{Keep: 0, MinFreePercent: s.points.Policy.MinFreePercent, MinFreeGB: s.points.Policy.MinFreeGB}, Free: s.points.Free, Log: s.points.Log, now: s.points.now}, 0)
			if s.points.short(folder) {
				// No room even without the older points: stop keeping
				// points rather than fill the volume. The copy goes on.
				s.journal.Close()
				s.journal, s.noPoints = nil, true
				vmDropCopyPoints(s.target)
				s.points.log(fmt.Sprintf("%s: recovery points were turned off for this round and removed, because the volume of %s is short of free space.", filepath.Base(s.target), folder))
				return nil
			}
		}
	}
	data := make([]byte, length)
	actual := vmCopyZeroHash
	if previous != vmCopyZeroHash {
		if _, err := s.disk.ReadAt(data, offset); err != nil && err != io.EOF {
			return fmt.Errorf("reading %s to keep its recovery point: %w", s.target, err)
		}
		if !vmIsZero(data) {
			sum := sha256.Sum256(data)
			actual = hex.EncodeToString(sum[:])
		}
	}
	if err := s.journal.save(index, data, actual); err != nil {
		return fmt.Errorf("keeping the recovery point: %w", err)
	}
	return nil
}

// finishPoints seals the round's journal (an empty one when nothing
// changed, so every disk of the VM has the point) and prunes.
func (s *vmLocalSink) finishPoints() {
	if s.prior == nil || s.noPoints {
		return
	}
	if s.journal == nil {
		journal, err := vmCreateUndoJournal(s.target, vmPointHeader{Source: s.state.Source, Size: s.state.Size, ChunkSize: s.state.ChunkSize, Restores: *s.prior, Created: s.points.clock().UTC()})
		if err != nil {
			s.points.log(fmt.Sprintf("%s: the recovery point before this round was not kept: %v", filepath.Base(s.target), err))
			vmDropCopyPoints(s.target)
			return
		}
		s.journal = journal
	}
	if err := s.journal.seal(); err != nil {
		s.points.log(fmt.Sprintf("%s: the recovery point before this round was not kept: %v", filepath.Base(s.target), err))
		vmDropCopyPoints(s.target)
	}
	s.journal = nil
	vmPruneCopyPoints(s.target, s.points, s.keepAtLeast)
}

func (s *vmLocalSink) Open(source string, size, chunkSize int64) (*vmCopyState, bool, error) {
	target, err := filepath.Abs(s.target)
	if err != nil {
		return nil, false, err
	}
	s.target = target
	state, stateErr := loadVMCopyState(target)
	_, targetErr := os.Stat(target)
	switch {
	case targetErr == nil && stateErr == nil:
		if state.Size != size || state.ChunkSize != chunkSize {
			return nil, false, fmt.Errorf("%s was copied from a %s disk; this source is %s. Choose a new target file", target, vmFormatBytes(state.Size), vmFormatBytes(size))
		}
		if state.Source != source {
			return nil, false, fmt.Errorf("%s was copied from %s, not %s. Choose a new target file", target, state.Source, source)
		}
		disk, err := openVHDX(target, false)
		if err != nil {
			return nil, false, err
		}
		if disk.Size() != size {
			disk.Close()
			return nil, false, fmt.Errorf("%s does not match its copy record", target)
		}
		s.disk, s.state = disk, state
		if err := s.startPoints(state); err != nil {
			disk.Close()
			s.disk = nil
			return nil, false, err
		}
		return vmCopyStateClone(state), true, nil
	case targetErr == nil:
		return nil, false, fmt.Errorf("%s already exists and was not created by this copy; choose a new file name so nothing is overwritten", target)
	case !os.IsNotExist(targetErr):
		return nil, false, targetErr
	}
	if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
		return nil, false, err
	}
	disk, err := createVHDX(target, size)
	if err != nil {
		return nil, false, err
	}
	chunks := (size + chunkSize - 1) / chunkSize
	state = &vmCopyState{Version: vmCopyStateVersion, Source: source, Target: target, Size: size, ChunkSize: chunkSize, Hashes: make([]string, chunks)}
	if err := saveVMCopyState(state); err != nil {
		disk.Close()
		os.Remove(target)
		return nil, false, err
	}
	s.disk, s.state = disk, state
	vmDropCopyPoints(target) // never left by a copy of another disk
	return vmCopyStateClone(state), false, nil
}

func vmCopyStateClone(state *vmCopyState) *vmCopyState {
	clone := *state
	clone.Hashes = append([]string(nil), state.Hashes...)
	return &clone
}

func (s *vmLocalSink) Write(index int, data []byte, hash string) (int64, error) {
	if index < 0 || index >= len(s.state.Hashes) {
		return 0, fmt.Errorf("chunk %d is outside the disk", index)
	}
	offset := int64(index) * s.state.ChunkSize
	want := s.state.ChunkSize
	if want > s.state.Size-offset {
		want = s.state.Size - offset
	}
	if int64(len(data)) != want {
		return 0, fmt.Errorf("chunk %d is %d bytes, not %d", index, len(data), want)
	}
	if err := s.keepOriginal(index, offset, want, hash); err != nil {
		return 0, err
	}
	written := int64(0)
	if hash != vmCopyZeroHash || s.disk.blockOffset(offset/s.disk.blockSize) != 0 {
		if _, err := s.disk.WriteAt(data, offset); err != nil {
			return 0, fmt.Errorf("writing %s: %w", s.target, err)
		}
		written = int64(len(data))
	}
	s.state.Hashes[index] = hash
	return written, nil
}

func (s *vmLocalSink) Checkpoint(state *vmCopyState) error {
	if err := s.disk.Flush(); err != nil {
		return err
	}
	s.state.Passes, s.state.Complete, s.state.Verified = state.Passes, false, false
	return saveVMCopyState(s.state)
}

func (s *vmLocalSink) Finish(ctx context.Context, state *vmCopyState, verify bool) (*vmCopyState, error) {
	if err := s.disk.Flush(); err != nil {
		return nil, err
	}
	for index, hash := range s.state.Hashes {
		if hash == "" || hash != state.Hashes[index] {
			s.Checkpoint(state)
			return nil, errors.New("some chunks were never copied; run a full pass without changed-block ranges first")
		}
	}
	s.state.Passes, s.state.ChangeID, s.state.Round, s.state.Complete, s.state.Verified = state.Passes, state.ChangeID, state.Round, true, false
	s.state.Machine = state.Machine
	s.state.PointAt = state.PointAt
	if !s.pointAt.IsZero() {
		s.state.PointAt = s.pointAt
	}
	if s.state.PointAt.IsZero() {
		s.state.PointAt = time.Now().UTC()
	}
	if verify {
		if err := vmVerifyCopy(ctx, s.disk, s.state); err != nil {
			saveVMCopyState(s.state)
			return nil, err
		}
		s.state.Verified = true
	}
	err := s.disk.Close()
	s.disk = nil
	if err != nil {
		return nil, err
	}
	if err := saveVMCopyState(s.state); err != nil {
		return nil, err
	}
	s.finishPoints()
	return vmCopyStateClone(s.state), nil
}

func (s *vmLocalSink) Close() error {
	if s.disk == nil {
		return nil
	}
	if s.state != nil {
		saveVMCopyState(s.state)
	}
	s.journal.Close()
	s.journal = nil
	err := s.disk.Close()
	s.disk = nil
	return err
}

// vmCopyDisk copies source into the VHDX at target, creating it or resuming
// and updating an earlier copy of the same source.
func vmCopyDisk(ctx context.Context, source vmCopySource, target string, options vmCopyOptions) (*vmCopyResult, error) {
	return vmCopyTo(ctx, source, &vmLocalSink{target: target}, options)
}

// vmCopyTo copies source into a sink in hashed chunks.
func vmCopyTo(ctx context.Context, source vmCopySource, sink vmCopySink, options vmCopyOptions) (*vmCopyResult, error) {
	if options.ChunkSize <= 0 {
		options.ChunkSize = vmCopyChunkSize
	}
	if options.ChunkSize%vhdxLogicalSector != 0 {
		return nil, errors.New("the chunk size must be a whole number of sectors")
	}
	if options.retryDelay == 0 {
		options.retryDelay = 2 * time.Second
	}
	size := source.Size()
	if size <= 0 {
		return nil, errors.New("the source disk is empty")
	}
	if size%vhdxLogicalSector != 0 {
		return nil, fmt.Errorf("the source is %d bytes, not a whole number of 512-byte sectors", size)
	}
	passStarted := time.Now().UTC()
	state, resumed, err := sink.Open(source.Describe(), size, options.ChunkSize)
	if err != nil {
		return nil, err
	}
	defer sink.Close()
	result := &vmCopyResult{Resumed: resumed}

	state.Passes++
	state.Complete, state.Verified = false, false
	progress := vmCopyProgress{Pass: state.Passes, Chunks: len(state.Hashes)}
	selected := vmCopySelected(state, options.Ranges)
	if options.ZeroOutside && options.Ranges != nil {
		inRanges := vmCopyInRanges(state, options.Ranges)
		for index, hash := range state.Hashes {
			if hash == "" && !inRanges[index] {
				// Never allocated on the source: the new VHDX already
				// reads zeros here, so record it without sending anything.
				if _, err := sink.Write(index, make([]byte, vmChunkLength(state, index)), vmCopyZeroHash); err != nil {
					return nil, err
				}
				state.Hashes[index] = vmCopyZeroHash
			}
		}
		selected = vmCopySelected(state, options.Ranges)
	}
	lastSave := time.Now()
	sentBase := int64(0)
	counter, counts := sink.(vmSentCounter)
	if counts {
		sentBase = counter.SentBytes()
	}
	report := func() {
		if counts {
			progress.BytesSent = counter.SentBytes() - sentBase
		}
		if options.Progress != nil {
			options.Progress(progress)
		}
	}
	// Report the size of the pass before any chunk, so a progress bar
	// starts at zero with its total known.
	report()
	// The next chunks are read and hashed while the current one is written
	// (vmCopyReadAhead), so a slow source and a slow target overlap instead
	// of taking turns. Chunks are still written one at a time, in order, and
	// only this loop changes the record.
	chunks, stopReading := vmCopyReadChunks(ctx, source, state, selected, options)
	defer stopReading()
	for index := range state.Hashes {
		if !selected[index] {
			progress.Done++
			continue
		}
		if err := ctx.Err(); err != nil {
			sink.Checkpoint(state)
			return nil, err
		}
		var item vmCopyChunk
		select {
		case item = <-chunks:
		case <-ctx.Done():
			sink.Checkpoint(state)
			return nil, ctx.Err()
		}
		if item.err != nil {
			sink.Checkpoint(state)
			return nil, item.err
		}
		if item.index != index {
			sink.Checkpoint(state)
			return nil, fmt.Errorf("internal error: chunk %d arrived for %d", item.index, index)
		}
		chunk, hash := item.data, item.hash
		progress.BytesRead += int64(len(chunk))
		if hash == vmCopyZeroHash {
			progress.Zero++
		}
		previous := state.Hashes[index]
		if hash != previous {
			written, err := sink.Write(index, chunk, hash)
			if err != nil {
				item.release()
				sink.Checkpoint(state)
				return nil, err
			}
			progress.BytesWritten += written
			if previous != "" {
				progress.Changed++
				result.ChangedChunks = append(result.ChangedChunks, index)
			}
			state.Hashes[index] = hash
		}
		item.release()
		progress.Done++
		if options.Activity != nil {
			options.Activity("copying")
		}
		if time.Since(lastSave) > 5*time.Second {
			if err := sink.Checkpoint(state); err != nil {
				return nil, err
			}
			lastSave = time.Now()
			report()
		}
	}
	for _, hash := range state.Hashes {
		if hash == "" {
			sink.Checkpoint(state)
			return nil, errors.New("some chunks were never copied; run a full pass without changed-block ranges first")
		}
	}
	state.Complete = true
	state.ChangeID, state.Round = options.ChangeID, options.Round
	state.PointAt = options.PointAt
	if state.PointAt.IsZero() {
		state.PointAt = passStarted
	}
	if options.Machine != nil {
		state.Machine = options.Machine
	}
	report()
	if options.Activity != nil {
		options.Activity("finishing")
	}
	finishCtx := ctx
	if options.Verify {
		lastReport := time.Time{}
		finishCtx = vmWithVerifyProgress(ctx, func(done, total int) {
			if options.Activity != nil {
				options.Activity("verifying")
			}
			if done < total && time.Since(lastReport) < time.Second {
				return
			}
			lastReport = time.Now()
			if progress.VerifyStarted.IsZero() {
				progress.VerifyStarted = lastReport
			}
			progress.VerifyDone, progress.VerifyTotal = done, total
			progress.VerifyBytes = vmVerifyBytesOf(done, state.ChunkSize, state.Size)
			progress.VerifyTotalBytes = state.Size
			report()
		})
	}
	final, err := sink.Finish(finishCtx, state, options.Verify)
	if err != nil {
		return nil, err
	}
	result.State, result.Progress = *final, progress
	return result, nil
}

// vmCopyReadAhead is how many chunks are read and hashed ahead of the one
// being written.
const vmCopyReadAhead = 3

// vmCopyChunk is one chunk read and hashed ahead of the writer.
type vmCopyChunk struct {
	index   int
	data    []byte
	hash    string
	err     error
	release func()
}

// vmCopyReadChunks reads the selected chunks in order on its own goroutine,
// at most vmCopyReadAhead ahead of the writer. stop ends the reader and
// waits for it, so the source is never read after vmCopyTo returns.
func vmCopyReadChunks(ctx context.Context, source io.ReaderAt, state *vmCopyState, selected []bool, options vmCopyOptions) (<-chan vmCopyChunk, func()) {
	readCtx, cancel := context.WithCancel(ctx)
	out := make(chan vmCopyChunk, vmCopyReadAhead)
	free := make(chan []byte, vmCopyReadAhead+1)
	for i := 0; i < vmCopyReadAhead+1; i++ {
		free <- make([]byte, state.ChunkSize)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for index := range state.Hashes {
			if !selected[index] {
				continue
			}
			var buffer []byte
			select {
			case buffer = <-free:
			case <-readCtx.Done():
				return
			}
			offset := int64(index) * state.ChunkSize
			chunk := buffer[:vmChunkLength(state, index)]
			item := vmCopyChunk{index: index, data: chunk, release: func() { free <- buffer }}
			if err := vmReadFull(readCtx, source, chunk, offset, options.retryDelay); err != nil {
				if readCtx.Err() != nil && ctx.Err() == nil {
					return // stopped by the writer
				}
				item.err = fmt.Errorf("reading the source at %s: %w", vmFormatBytes(offset), err)
			} else if vmIsZero(chunk) {
				item.hash = vmCopyZeroHash
			} else {
				sum := sha256.Sum256(chunk)
				item.hash = hex.EncodeToString(sum[:])
			}
			select {
			case out <- item:
			case <-readCtx.Done():
				return
			}
			if item.err != nil {
				return
			}
		}
	}()
	return out, func() {
		cancel()
		<-done
	}
}

func vmChunkLength(state *vmCopyState, index int) int64 {
	offset := int64(index) * state.ChunkSize
	if state.ChunkSize > state.Size-offset {
		return state.Size - offset
	}
	return state.ChunkSize
}

// vmCopyInRanges marks the chunks that overlap the given byte ranges.
func vmCopyInRanges(state *vmCopyState, ranges []vmCopyRange) []bool {
	marked := make([]bool, len(state.Hashes))
	for _, r := range ranges {
		if r.Length <= 0 || r.Start < 0 || r.Start >= state.Size {
			continue
		}
		last := r.Start + r.Length - 1
		if last >= state.Size {
			last = state.Size - 1
		}
		for index := r.Start / state.ChunkSize; index <= last/state.ChunkSize; index++ {
			marked[index] = true
		}
	}
	return marked
}

// vmCopySelected marks the chunks a pass reads: all of them, or the chunks
// that overlap the changed ranges plus any never copied.
func vmCopySelected(state *vmCopyState, ranges []vmCopyRange) []bool {
	selected := vmCopyInRanges(state, ranges)
	for index, hash := range state.Hashes {
		selected[index] = selected[index] || ranges == nil || hash == ""
	}
	return selected
}

func vmReadFull(ctx context.Context, source io.ReaderAt, p []byte, offset int64, delay time.Duration) error {
	var err error
	for attempt := 0; attempt < vmCopyReadRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay * time.Duration(attempt)):
			}
		}
		var n int
		n, err = source.ReadAt(p, offset)
		if n == len(p) {
			return nil
		}
		if err == nil {
			err = io.ErrUnexpectedEOF
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	return err
}

// vmVerifyCopy reads the copy (a VHDX or a raw disk) back and checks every
// chunk against the hash recorded when it was copied. A chunk that differs
// loses its hash and the record is marked unfinished, so the next pass reads
// it from the source again even when change tracking reports no change.
func vmVerifyCopy(ctx context.Context, disk io.ReaderAt, state *vmCopyState) error {
	buffer := make([]byte, state.ChunkSize)
	report, _ := ctx.Value(vmVerifyProgressKey{}).(func(done, total int))
	total := len(state.Hashes)
	if report != nil {
		report(0, total)
	}
	bad, first := 0, int64(0)
	for index, want := range state.Hashes {
		if err := ctx.Err(); err != nil {
			return err
		}
		if report != nil && index > 0 && index%16 == 0 {
			report(index, total)
		}
		offset := int64(index) * state.ChunkSize
		length := state.ChunkSize
		if length > state.Size-offset {
			length = state.Size - offset
		}
		chunk := buffer[:length]
		if _, err := disk.ReadAt(chunk, offset); err != nil && err != io.EOF {
			return err
		}
		got := vmCopyZeroHash
		if !vmIsZero(chunk) {
			sum := sha256.Sum256(chunk)
			got = hex.EncodeToString(sum[:])
		}
		if got != want {
			// Forget what the record says this chunk holds, so the next pass
			// reads it from the source again whatever changed-block tracking
			// reports (something wrote to the copy outside this application,
			// and the source has not changed there).
			state.Hashes[index] = ""
			if bad == 0 {
				first = offset
			}
			bad++
		}
	}
	if bad > 0 {
		state.Complete, state.Verified = false, false
		return fmt.Errorf("verification failed at %s: the copy does not match the source (%d of %d chunks differ; the next copy reads them again)", vmFormatBytes(first), bad, total)
	}
	if report != nil {
		report(total, total)
	}
	return nil
}

// vmRescanHashes replaces a copy record's hashes with hashes of what the
// target holds now. It is used when the target may have changed outside the
// copy (a test failover booted it, or a failback copies back onto the
// original disk): the next pass then sends exactly the chunks that differ.
func vmRescanHashes(ctx context.Context, disk io.ReaderAt, state *vmCopyState, progress func(done, total int)) error {
	buffer := make([]byte, state.ChunkSize)
	for index := range state.Hashes {
		if err := ctx.Err(); err != nil {
			return err
		}
		chunk := buffer[:vmChunkLength(state, index)]
		if _, err := disk.ReadAt(chunk, int64(index)*state.ChunkSize); err != nil && err != io.EOF {
			return fmt.Errorf("reading the target at %s: %w", vmFormatBytes(int64(index)*state.ChunkSize), err)
		}
		hash := vmCopyZeroHash
		if !vmIsZero(chunk) {
			sum := sha256.Sum256(chunk)
			hash = hex.EncodeToString(sum[:])
		}
		state.Hashes[index] = hash
		if progress != nil && (index%64 == 0 || index == len(state.Hashes)-1) {
			progress(index+1, len(state.Hashes))
		}
	}
	state.Complete, state.Verified, state.ChangeID = false, false, ""
	return nil
}

// vmRescanner is a sink whose record can be rebuilt from the target's content.
type vmRescanner interface {
	Rescan(ctx context.Context, progress func(done, total int)) error
}

func (s *vmLocalSink) Rescan(ctx context.Context, progress func(done, total int)) error {
	if s.disk == nil || s.state == nil {
		return errors.New("the copy is not open")
	}
	if err := vmRescanHashes(ctx, s.disk, s.state, progress); err != nil {
		return err
	}
	// The record now comes from the disk, not from rounds: older points
	// may not match it.
	s.journal.Close()
	s.journal, s.prior = nil, nil
	vmDropCopyPoints(s.target)
	return saveVMCopyState(s.state)
}
