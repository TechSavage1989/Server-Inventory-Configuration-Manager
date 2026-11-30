package main

// Change tracking for the Linux replication agent (AGENTS rule 30). Each
// round reads a logical volume from its own LVM snapshot. With tracking, the
// agent keeps the last good round's snapshot as a base until the next round
// has taken its own: the kernel's persistent snapshot store lists every chunk
// of the volume written since the base was taken (its exception table), so
// the next round reads only those chunks, and then this round's snapshot
// becomes the base. The rules:
//
//   - The base is read only after the round's own snapshot exists, so every
//     write before that snapshot is in the base's table.
//   - A base that is missing, invalid (it overflowed), of another size or
//     chunk size, or whose table cannot be read gives a full read of that
//     volume, never a guess.
//   - Every replTrackCheckEvery a round reads the whole volume and compares
//     what changed with what the table listed; any miss turns tracking off
//     for that volume (persisted).
//   - The base exists in the volume group's metadata, so the copied LVM
//     metadata is rewritten to leave it out: a replica never sees a
//     snapshot. When the metadata cannot be rewritten (its checksums do not
//     match what this code computes, say), the bases are removed before the
//     metadata is read and the round reads in full.
//
// The parsing and rewriting here is untagged so it is tested everywhere;
// repl_platform_linux.go runs it against real LVM.

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	replCOWMagic   = 0x70416e53 // "SnAp", dm-snapshot's persistent store
	replCOWVersion = 1
	// replCOWMaxChunks bounds a table; more changed chunks than this reads
	// the volume in full.
	replCOWMaxChunks = 1 << 24
)

// replLVMBaseName names the snapshot kept between rounds of a job.
func replLVMBaseName(job string, serial int) string {
	return fmt.Sprintf("simmbase_%s_%d", job, serial)
}

var replLVMBasePattern = regexp.MustCompile(`^simmbase_([a-f0-9]{16})_[0-9]+$`)

// replLVMOurs says whether a logical volume is one of this agent's
// snapshots (a round's or a base), which are never copied or refused.
func replLVMOurs(name string) bool {
	return replSnapshotNamePattern.MatchString(name) || replLVMBasePattern.MatchString(name)
}

// replCOWChanged reads a persistent snapshot store and returns its chunk
// size in bytes and the origin chunks it holds (written since the snapshot
// was taken), sorted. The store is the snapshot's "-cow" device.
func replCOWChanged(r io.ReaderAt, size int64) (int64, []uint64, error) {
	header := make([]byte, 16)
	if _, err := r.ReadAt(header, 0); err != nil {
		return 0, nil, fmt.Errorf("reading the snapshot header: %w", err)
	}
	if binary.LittleEndian.Uint32(header[0:4]) != replCOWMagic {
		return 0, nil, errors.New("the snapshot store has no persistent header")
	}
	if binary.LittleEndian.Uint32(header[4:8]) != 1 {
		return 0, nil, errors.New("the snapshot is invalid (it ran out of space)")
	}
	if v := binary.LittleEndian.Uint32(header[8:12]); v != replCOWVersion {
		return 0, nil, fmt.Errorf("the snapshot store is version %d", v)
	}
	sectors := int64(binary.LittleEndian.Uint32(header[12:16]))
	if sectors <= 0 || sectors&(sectors-1) != 0 || sectors > 1<<15 {
		return 0, nil, fmt.Errorf("the snapshot's chunk size of %d sectors is not valid", sectors)
	}
	chunk := sectors * 512
	perArea := chunk / 16
	area := make([]byte, chunk)
	changed := []uint64{}
	for index := int64(0); ; index++ {
		at := (1 + index*(perArea+1)) * chunk
		if at+chunk > size {
			return 0, nil, errors.New("the snapshot's table runs past its store")
		}
		if _, err := r.ReadAt(area, at); err != nil {
			return 0, nil, fmt.Errorf("reading the snapshot's table: %w", err)
		}
		for i := int64(0); i < perArea; i++ {
			entry := area[i*16 : i*16+16]
			old, store := binary.LittleEndian.Uint64(entry[0:8]), binary.LittleEndian.Uint64(entry[8:16])
			if store == 0 {
				sort.Slice(changed, func(a, b int) bool { return changed[a] < changed[b] })
				return chunk, changed, nil
			}
			if len(changed) >= replCOWMaxChunks {
				return 0, nil, errors.New("more chunks changed than a table is followed for")
			}
			changed = append(changed, old)
		}
	}
}

// replLVMChangedRanges maps changed chunks of a logical volume of size bytes
// to ranges of the volume.
func replLVMChangedRanges(chunk int64, chunks []uint64, size int64) []vmCopyRange {
	ranges := []vmCopyRange{}
	for _, c := range chunks {
		start := int64(c) * chunk
		if start >= size || int64(c) < 0 {
			continue
		}
		length := chunk
		if start+length > size {
			length = size - start
		}
		ranges = append(ranges, vmCopyRange{Start: start, Length: length})
	}
	return replMergeRanges(ranges)
}

// replLVMSegment is where part of a logical volume lies on a copied disk.
type replLVMSegment struct {
	VolumeStart, DiskStart, Length int64
}

// replLVMToDisk maps ranges of a volume to ranges of its disk.
func replLVMToDisk(ranges []vmCopyRange, segments []replLVMSegment) []vmCopyRange {
	out := []vmCopyRange{}
	for _, r := range ranges {
		for _, s := range segments {
			start, end := r.Start, r.Start+r.Length
			if start < s.VolumeStart {
				start = s.VolumeStart
			}
			if end > s.VolumeStart+s.Length {
				end = s.VolumeStart + s.Length
			}
			if end > start {
				out = append(out, vmCopyRange{Start: s.DiskStart + start - s.VolumeStart, Length: end - start})
			}
		}
	}
	return replMergeRanges(out)
}

// replChunksIn keeps the changed chunks that lie wholly inside a volume's
// segments on one disk. A chunk that also holds data outside the volume (a
// segment edge need not fall on a chunk edge) may have changed out there, so
// the check leaves it out rather than count a change tracking never owed.
func replChunksIn(changed []int, chunk int64, segments []replLVMSegment) []int {
	out := []int{}
	for _, index := range changed {
		start := int64(index) * chunk
		for _, s := range segments {
			if start >= s.DiskStart && start+chunk <= s.DiskStart+s.Length {
				out = append(out, index)
				break
			}
		}
	}
	return out
}

// replLVMBase is what a job keeps about one logical volume between rounds.
type replLVMBase struct {
	Name      string    `json:"name"` // the base snapshot ("" when none)
	Size      int64     `json:"size"` // the volume's size when it was taken
	LastCheck time.Time `json:"lastCheck"`
	Disabled  string    `json:"disabled,omitempty"`
}

type replLVMTrackState struct {
	Serial  int                    `json:"serial"`
	Volumes map[string]replLVMBase `json:"volumes"` // by "vg/lv"
}

func (s *replTrackStore) lvmPath() string { return filepath.Join(s.dir, "lvm-tracking.json") }

func (s *replTrackStore) LoadLVM() replLVMTrackState {
	state := replLVMTrackState{}
	raw, err := os.ReadFile(s.lvmPath())
	if err == nil && json.Unmarshal(raw, &state) == nil && state.Volumes != nil {
		return state
	}
	return replLVMTrackState{Volumes: map[string]replLVMBase{}}
}

func (s *replTrackStore) SaveLVM(state replLVMTrackState) error {
	if err := os.MkdirAll(s.dir, 0700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return replWriteFileAtomic(s.lvmPath(), raw)
}

// ---- LVM metadata without this agent's snapshots ----

// replLVMCRC is LVM2's checksum: CRC-32 (IEEE, reflected) from an initial
// value, without the usual inversions.
func replLVMCRC(initial uint32, data []byte) uint32 {
	return ^crc32.Update(^initial, crc32.IEEETable, data)
}

const (
	replLVMInitialCRC = 0xf597a6cf
	replLVMMDAHeader  = 512
	replLVMMDAMagic   = " LVM2 x[5A%r0N*>"
)

// replPVArea is bytes of a physical volume read at an offset.
type replPVArea struct {
	Start int64
	Data  []byte
}

func replAreaAt(areas []replPVArea, start, length int64) []byte {
	for _, a := range areas {
		if start >= a.Start && start+length <= a.Start+int64(len(a.Data)) {
			return a.Data[start-a.Start : start-a.Start+length]
		}
	}
	return nil
}

// replLVMMetadataAreas finds a physical volume's metadata areas (absolute
// offset and size) from its label in the first four sectors.
func replLVMMetadataAreas(areas []replPVArea) ([][2]int64, error) {
	first := replAreaAt(areas, 0, 2048)
	if first == nil {
		return nil, errors.New("the physical volume's label was not read")
	}
	for sector := 0; sector < 4; sector++ {
		label := first[sector*512 : sector*512+512]
		if string(label[0:8]) != "LABELONE" || string(label[24:32]) != "LVM2 001" {
			continue
		}
		at := int(binary.LittleEndian.Uint32(label[20:24]))
		if at < 32 || at >= 512 {
			return nil, errors.New("the label's header offset is not valid")
		}
		header := label[at:]
		pos := 32 + 8 // UUID, device size
		skipList := func() ([][2]int64, error) {
			list := [][2]int64{}
			for {
				if pos+16 > len(header) {
					return nil, errors.New("the label's area list runs past its sector")
				}
				offset, size := int64(binary.LittleEndian.Uint64(header[pos:])), int64(binary.LittleEndian.Uint64(header[pos+8:]))
				pos += 16
				if offset == 0 {
					return list, nil
				}
				list = append(list, [2]int64{offset, size})
			}
		}
		if _, err := skipList(); err != nil { // data areas
			return nil, err
		}
		return skipList()
	}
	return nil, errors.New("no LVM2 label was found")
}

// replLVMRemoveFromMetadata rewrites, in place, every metadata area of one
// physical volume so its current metadata leaves out the named snapshot
// stores and the snapshots that use them. It checks each checksum it reads
// with replLVMCRC first and changes nothing when one does not match. The rest
// of each circular buffer (older metadata versions) is cleared.
func replLVMRemoveFromMetadata(areas []replPVArea, cows []string) error {
	mdas, err := replLVMMetadataAreas(areas)
	if err != nil {
		return err
	}
	if len(mdas) == 0 {
		return nil
	}
	type change struct {
		buf     []byte
		header  []byte
		newText []byte
		offset  int64
		size    int64
	}
	changes := []change{}
	for _, mda := range mdas {
		buf := replAreaAt(areas, mda[0], mda[1])
		if buf == nil {
			return fmt.Errorf("the metadata area at %d was not read", mda[0])
		}
		if int64(len(buf)) <= replLVMMDAHeader {
			return errors.New("the metadata area is too small")
		}
		header := buf[:replLVMMDAHeader]
		if string(header[4:20]) != replLVMMDAMagic {
			return errors.New("the metadata area has no LVM2 header")
		}
		if binary.LittleEndian.Uint32(header[0:4]) != replLVMCRC(replLVMInitialCRC, header[4:]) {
			return errors.New("the metadata area header's checksum does not match")
		}
		offset, size := int64(binary.LittleEndian.Uint64(header[40:48])), int64(binary.LittleEndian.Uint64(header[48:56]))
		sum, flags := binary.LittleEndian.Uint32(header[56:60]), binary.LittleEndian.Uint32(header[60:64])
		if flags&1 != 0 || offset == 0 || size == 0 { // ignored or empty
			continue
		}
		total := int64(len(buf))
		if offset < replLVMMDAHeader || offset >= total || size > total-replLVMMDAHeader {
			return errors.New("the metadata location is outside its area")
		}
		text := replLVMRingRead(buf, offset, size)
		if replLVMCRC(replLVMInitialCRC, text) != sum {
			return errors.New("the metadata text's checksum does not match")
		}
		nul := len(text) > 0 && text[len(text)-1] == 0
		body := string(text)
		if nul {
			body = body[:len(body)-1]
		}
		edited, err := replLVMRemoveVolumes(body, cows)
		if err != nil {
			return err
		}
		out := []byte(edited)
		if nul {
			out = append(out, 0)
		}
		changes = append(changes, change{buf: buf, header: header, newText: out, offset: offset, size: size})
	}
	for _, c := range changes {
		total := int64(len(c.buf))
		ring := c.buf[replLVMMDAHeader:]
		for i := range ring {
			ring[i] = 0
		}
		replLVMRingWrite(c.buf, c.offset, c.newText)
		binary.LittleEndian.PutUint64(c.header[48:56], uint64(len(c.newText)))
		binary.LittleEndian.PutUint32(c.header[56:60], replLVMCRC(replLVMInitialCRC, c.newText))
		for i := 64; i < 88 && int64(i) < total; i++ { // the second location is unused
			c.header[i] = 0
		}
		binary.LittleEndian.PutUint32(c.header[0:4], replLVMCRC(replLVMInitialCRC, c.header[4:]))
	}
	return nil
}

func replLVMRingRead(buf []byte, offset, size int64) []byte {
	out := make([]byte, 0, size)
	pos := offset
	for int64(len(out)) < size {
		if pos >= int64(len(buf)) {
			pos = replLVMMDAHeader
		}
		n := size - int64(len(out))
		if pos+n > int64(len(buf)) {
			n = int64(len(buf)) - pos
		}
		out = append(out, buf[pos:pos+n]...)
		pos += n
	}
	return out
}

func replLVMRingWrite(buf []byte, offset int64, data []byte) {
	pos := offset
	for len(data) > 0 {
		if pos >= int64(len(buf)) {
			pos = replLVMMDAHeader
		}
		n := copy(buf[pos:], data)
		data = data[n:]
		pos += int64(n)
	}
}

// replLVMRemoveVolumes removes from LVM2 metadata text the logical volumes
// named in cows and every snapshot whose cow_store is one of them. It keeps
// everything else byte for byte and fails rather than guess when the text is
// not shaped as expected.
func replLVMRemoveVolumes(text string, cows []string) (string, error) {
	want := map[string]bool{}
	for _, c := range cows {
		want[c] = true
	}
	start, end, err := replLVMSection(text, "logical_volumes", 0)
	if err != nil {
		return "", err
	}
	type cut struct{ from, to int }
	cuts := []cut{}
	pos := start
	found := 0
	for {
		name, open, close, next, ok, err := replLVMNextBlock(text, pos, end)
		if err != nil {
			return "", err
		}
		if !ok {
			break
		}
		body := text[open:close]
		remove := want[name]
		if !remove {
			if m := regexp.MustCompile(`(?m)^\s*cow_store\s*=\s*"([^"]*)"`).FindStringSubmatch(body); m != nil && want[m[1]] {
				remove = true
			}
		}
		if remove {
			found++
			from := strings.LastIndex(text[:open-1], "\n") + 1 // the line holding "name {"
			to := close + 1
			if to < len(text) && text[to] == '\n' {
				to++
			}
			cuts = append(cuts, cut{from, to})
		}
		pos = next
	}
	if found > 0 {
		var b strings.Builder
		last := 0
		for _, c := range cuts {
			b.WriteString(text[last:c.from])
			last = c.to
		}
		b.WriteString(text[last:])
		text = b.String()
	}
	// LVM records the command that wrote the metadata ("lvrename vg0
	// simmsnap_... simmbase_..."), which would name our snapshots.
	return replLVMDescriptionPattern.ReplaceAllString(text, `description = ""`), nil
}

var replLVMDescriptionPattern = regexp.MustCompile(`(?m)^description = "[^"\n]*simm(?:base|snap)_[^"\n]*"`)

// replLVMSection finds the inside of "name {" ... "}" at the first level of
// any block after from: it returns the index after "{" and of the "}".
func replLVMSection(text, name string, from int) (int, int, error) {
	pos := from
	for {
		blockName, open, close, next, ok, err := replLVMNextBlock(text, pos, len(text))
		if err != nil {
			return 0, 0, err
		}
		if !ok {
			return 0, 0, fmt.Errorf("the metadata has no %s section", name)
		}
		if blockName == name {
			return open, close, nil
		}
		if s, e, err := replLVMSection(text[:close], name, open); err == nil {
			return s, e, nil
		}
		pos = next
	}
}

// replLVMNextBlock finds the next "name {" ... "}" block between pos and end,
// skipping quoted strings and comments. It returns the name, the index after
// "{", the index of the matching "}", and where to continue.
func replLVMNextBlock(text string, pos, end int) (string, int, int, int, bool, error) {
	for i := pos; i < end; i++ {
		switch text[i] {
		case '"':
			j, err := replLVMSkipString(text, i, end)
			if err != nil {
				return "", 0, 0, 0, false, err
			}
			i = j
		case '#':
			for i < end && text[i] != '\n' {
				i++
			}
		case '}':
			return "", 0, 0, 0, false, nil // the end of the enclosing block
		case '{':
			name := strings.TrimSpace(text[strings.LastIndexAny(text[:i], "\n{}")+1 : i])
			if name == "" || strings.ContainsAny(name, " \t=\"") {
				return "", 0, 0, 0, false, fmt.Errorf("unexpected metadata near %q", replLVMExcerpt(text, i))
			}
			depth := 1
			for j := i + 1; j < end; j++ {
				switch text[j] {
				case '"':
					k, err := replLVMSkipString(text, j, end)
					if err != nil {
						return "", 0, 0, 0, false, err
					}
					j = k
				case '#':
					for j < end && text[j] != '\n' {
						j++
					}
				case '{':
					depth++
				case '}':
					depth--
					if depth == 0 {
						return name, i + 1, j, j + 1, true, nil
					}
				}
			}
			return "", 0, 0, 0, false, errors.New("the metadata has an unclosed block")
		}
	}
	return "", 0, 0, 0, false, nil
}

func replLVMSkipString(text string, i, end int) (int, error) {
	for j := i + 1; j < end; j++ {
		if text[j] == '\\' {
			j++
			continue
		}
		if text[j] == '"' {
			return j, nil
		}
	}
	return 0, errors.New("the metadata has an unclosed string")
}

func replLVMExcerpt(text string, i int) string {
	from, to := i-20, i+20
	if from < 0 {
		from = 0
	}
	if to > len(text) {
		to = len(text)
	}
	return string(bytes.TrimSpace([]byte(text[from:to])))
}
