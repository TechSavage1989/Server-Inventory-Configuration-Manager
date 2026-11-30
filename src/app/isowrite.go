package main

// A small ISO 9660 writer with Joliet names, for the answer media of a
// hands-off first boot (hvbuild_firstboot.go). It writes a handful of small
// files in a shallow folder tree: Windows Setup reads the Joliet names
// (Autounattend.xml must be found by its exact long name), and the plain
// ISO 9660 names are there for anything that reads only those. Nothing here
// mounts, boots or runs anything; it only builds bytes.
//
// Layout: 16 empty system sectors, the primary volume descriptor (16), the
// Joliet supplementary descriptor (17), the terminator (18), then the four
// path tables, the folders of both trees and the file data, each file once
// (both trees point at the same extents).

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
	"time"
	"unicode/utf16"
)

const isoSector = 2048

// isoFile is one file of the image: Path uses forward slashes, such as
// "SIMM-FirstBoot/SetupComplete.cmd".
type isoFile struct {
	Path string
	Data []byte
}

type isoDir struct {
	name     string // long name ("" for the root)
	parent   *isoDir
	dirs     []*isoDir
	files    []*isoEntry
	number   int // path table number, 1 for the root
	extent   [2]uint32
	size     [2]uint32
	children []isoChild // sorted per tree when laid out
}

type isoEntry struct {
	name   string
	data   []byte
	extent uint32
}

type isoChild struct {
	name string
	dir  *isoDir
	file *isoEntry
}

// isoName is the ISO 9660 name of a long name: upper case d-characters,
// at most 30 characters, a file with ";1".
func isoName(name string, file bool) string {
	clean := func(value string, limit int) string {
		var b strings.Builder
		for _, r := range strings.ToUpper(value) {
			switch {
			case r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
				b.WriteRune(r)
			default:
				b.WriteRune('_')
			}
		}
		out := b.String()
		if len(out) > limit {
			out = out[:limit]
		}
		return out
	}
	if !file {
		return clean(name, 30)
	}
	base, ext := name, ""
	if dot := strings.LastIndex(name, "."); dot > 0 {
		base, ext = name[:dot], name[dot+1:]
	}
	ext = clean(ext, 8)
	limit := 30 - len(ext) - 1
	return clean(base, limit) + "." + ext + ";1"
}

func jolietName(name string) []byte {
	units := utf16.Encode([]rune(name))
	if len(units) > 64 {
		units = units[:64]
	}
	out := make([]byte, len(units)*2)
	for i, unit := range units {
		binary.BigEndian.PutUint16(out[i*2:], unit)
	}
	return out
}

func isoBoth32(b []byte, value uint32) {
	binary.LittleEndian.PutUint32(b[0:], value)
	binary.BigEndian.PutUint32(b[4:], value)
}

func isoBoth16(b []byte, value uint16) {
	binary.LittleEndian.PutUint16(b[0:], value)
	binary.BigEndian.PutUint16(b[2:], value)
}

func isoRecordDate(t time.Time) []byte {
	t = t.UTC()
	return []byte{byte(t.Year() - 1900), byte(t.Month()), byte(t.Day()), byte(t.Hour()), byte(t.Minute()), byte(t.Second()), 0}
}

func isoVolumeDate(t time.Time) []byte {
	if t.IsZero() {
		out := bytes.Repeat([]byte{'0'}, 16)
		return append(out, 0)
	}
	t = t.UTC()
	text := fmt.Sprintf("%04d%02d%02d%02d%02d%02d00", t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second())
	return append([]byte(text), 0)
}

// isoRecord builds one directory record.
func isoRecord(name []byte, extent, size uint32, dir bool, at time.Time) []byte {
	length := 33 + len(name)
	if length%2 == 1 {
		length++
	}
	r := make([]byte, length)
	r[0] = byte(length)
	isoBoth32(r[2:], extent)
	isoBoth32(r[10:], size)
	copy(r[18:25], isoRecordDate(at))
	if dir {
		r[25] = 2
	}
	isoBoth16(r[28:], 1)
	r[32] = byte(len(name))
	copy(r[33:], name)
	return r
}

func isoRound(n int) uint32 { return uint32((n + isoSector - 1) / isoSector) }

// writeISO writes an image with the files given. label is the volume label
// (at most 16 characters are used, so Joliet and ISO 9660 agree).
func writeISO(out io.Writer, label string, files []isoFile, at time.Time) error {
	if at.IsZero() {
		at = time.Now()
	}
	root := &isoDir{}
	all := []*isoDir{root}
	findDir := func(parts []string) (*isoDir, error) {
		dir := root
		for _, part := range parts {
			var next *isoDir
			for _, child := range dir.dirs {
				if strings.EqualFold(child.name, part) {
					next = child
				}
			}
			if next == nil {
				if len(all) >= 64 {
					return nil, errors.New("too many folders")
				}
				next = &isoDir{name: part, parent: dir}
				dir.dirs = append(dir.dirs, next)
				all = append(all, next)
			}
			dir = next
		}
		return dir, nil
	}
	seen := map[string]bool{}
	total := 0
	for _, file := range files {
		clean := path.Clean(strings.ReplaceAll(file.Path, "\\", "/"))
		if clean == "." || strings.HasPrefix(clean, "/") || strings.HasPrefix(clean, "..") || strings.Count(clean, "/") > 4 {
			return fmt.Errorf("the image cannot hold %q", file.Path)
		}
		if seen[strings.ToLower(clean)] {
			return fmt.Errorf("%s is listed twice", clean)
		}
		seen[strings.ToLower(clean)] = true
		parts := strings.Split(clean, "/")
		for _, part := range parts {
			if part == "" || len(part) > 64 || strings.ContainsAny(part, "\x00:*?\"<>|") {
				return fmt.Errorf("the name %q is not allowed in the image", part)
			}
		}
		dir, err := findDir(parts[:len(parts)-1])
		if err != nil {
			return err
		}
		total += len(file.Data)
		if total > 64<<20 {
			return errors.New("the files are too large for answer media (64 MB at most)")
		}
		dir.files = append(dir.files, &isoEntry{name: parts[len(parts)-1], data: file.Data})
	}
	// Path table order: breadth first, children sorted by name.
	sortedChildren := func(dir *isoDir, joliet bool) []isoChild {
		children := []isoChild{}
		for _, d := range dir.dirs {
			children = append(children, isoChild{name: d.name, dir: d})
		}
		for _, f := range dir.files {
			children = append(children, isoChild{name: f.name, file: f})
		}
		key := func(c isoChild) string {
			if joliet {
				return string(jolietName(c.name))
			}
			return isoName(c.name, c.file != nil)
		}
		sort.SliceStable(children, func(i, j int) bool { return key(children[i]) < key(children[j]) })
		return children
	}
	order := func(joliet bool) []*isoDir {
		list := []*isoDir{root}
		for i := 0; i < len(list); i++ {
			for _, child := range sortedChildren(list[i], joliet) {
				if child.dir != nil {
					list = append(list, child.dir)
				}
			}
		}
		return list
	}
	trees := [2][]*isoDir{order(false), order(true)}
	numbers := [2]map[*isoDir]int{{}, {}}
	for t := 0; t < 2; t++ {
		for i, d := range trees[t] {
			numbers[t][d] = i + 1
		}
	}
	nameOf := func(c isoChild, joliet bool) []byte {
		if joliet {
			return jolietName(c.name)
		}
		return []byte(isoName(c.name, c.file != nil))
	}
	dirBytes := func(d *isoDir, joliet bool) int {
		n := 34 * 2
		used := n
		for _, child := range sortedChildren(d, joliet) {
			length := 33 + len(nameOf(child, joliet))
			if length%2 == 1 {
				length++
			}
			if used%isoSector+length > isoSector {
				used += isoSector - used%isoSector
			}
			used += length
		}
		return int(isoRound(used)) * isoSector
	}
	pathTableSize := func(joliet bool) int {
		size := 0
		for _, d := range trees[btoi(joliet)] {
			name := []byte{0}
			if d != root {
				name = nameOf(isoChild{name: d.name, dir: d}, joliet)
			}
			size += 8 + len(name) + len(name)%2
		}
		return size
	}
	// Sectors.
	next := uint32(19)
	pt := [2]struct{ l, m uint32 }{}
	ptSize := [2]int{pathTableSize(false), pathTableSize(true)}
	for t := 0; t < 2; t++ {
		pt[t].l = next
		next += isoRound(ptSize[t])
		pt[t].m = next
		next += isoRound(ptSize[t])
	}
	for t := 0; t < 2; t++ {
		for _, d := range trees[t] {
			d.extent[t] = next
			d.size[t] = uint32(dirBytes(d, t == 1))
			next += d.size[t] / isoSector
		}
	}
	for _, d := range all {
		for _, f := range d.files {
			f.extent = next
			next += isoRound(len(f.data))
			if len(f.data) == 0 {
				f.extent = 0
			}
		}
	}
	image := make([]byte, int(next)*isoSector)
	// Folders.
	for t := 0; t < 2; t++ {
		joliet := t == 1
		for _, d := range trees[t] {
			offset := int(d.extent[t]) * isoSector
			pos := 0
			put := func(r []byte) {
				if pos%isoSector+len(r) > isoSector {
					pos += isoSector - pos%isoSector
				}
				copy(image[offset+pos:], r)
				pos += len(r)
			}
			parent := d.parent
			if parent == nil {
				parent = d
			}
			put(isoRecord([]byte{0}, d.extent[t], d.size[t], true, at))
			put(isoRecord([]byte{1}, parent.extent[t], parent.size[t], true, at))
			for _, child := range sortedChildren(d, joliet) {
				if child.dir != nil {
					put(isoRecord(nameOf(child, joliet), child.dir.extent[t], child.dir.size[t], true, at))
				} else {
					put(isoRecord(nameOf(child, joliet), child.file.extent, uint32(len(child.file.data)), false, at))
				}
			}
		}
		// Path tables.
		var little, big bytes.Buffer
		for _, d := range trees[t] {
			name := []byte{0}
			parentNumber := 1
			if d != root {
				name = nameOf(isoChild{name: d.name, dir: d}, joliet)
				parentNumber = numbers[t][d.parent]
			}
			for _, w := range []*bytes.Buffer{&little, &big} {
				w.WriteByte(byte(len(name)))
				w.WriteByte(0)
				var four [4]byte
				var two [2]byte
				if w == &little {
					binary.LittleEndian.PutUint32(four[:], d.extent[t])
					binary.LittleEndian.PutUint16(two[:], uint16(parentNumber))
				} else {
					binary.BigEndian.PutUint32(four[:], d.extent[t])
					binary.BigEndian.PutUint16(two[:], uint16(parentNumber))
				}
				w.Write(four[:])
				w.Write(two[:])
				w.Write(name)
				if len(name)%2 == 1 {
					w.WriteByte(0)
				}
			}
		}
		copy(image[int(pt[t].l)*isoSector:], little.Bytes())
		copy(image[int(pt[t].m)*isoSector:], big.Bytes())
	}
	for _, d := range all {
		for _, f := range d.files {
			copy(image[int(f.extent)*isoSector:], f.data)
		}
	}
	// Volume descriptors.
	label = strings.TrimSpace(label)
	if len(label) > 16 {
		label = label[:16]
	}
	for t := 0; t < 2; t++ {
		joliet := t == 1
		v := image[(16+t)*isoSector : (17+t)*isoSector]
		v[0] = 1
		if joliet {
			v[0] = 2
		}
		copy(v[1:6], "CD001")
		v[6] = 1
		text := func(field []byte, value string) {
			if joliet {
				for i := 0; i+1 < len(field); i += 2 {
					field[i], field[i+1] = 0, ' '
				}
				copy(field, jolietName(value))
				return
			}
			for i := range field {
				field[i] = ' '
			}
			copy(field, strings.ToUpper(value))
		}
		text(v[8:40], "")
		volume := isoName(label, false)
		if joliet {
			volume = label
		}
		text(v[40:72], volume)
		isoBoth32(v[80:], next)
		if joliet {
			copy(v[88:91], "%/E")
		}
		isoBoth16(v[120:], 1)
		isoBoth16(v[124:], 1)
		isoBoth16(v[128:], isoSector)
		isoBoth32(v[132:], uint32(ptSize[t]))
		binary.LittleEndian.PutUint32(v[140:], pt[t].l)
		binary.BigEndian.PutUint32(v[148:], pt[t].m)
		copy(v[156:190], isoRecord([]byte{0}, root.extent[t], root.size[t], true, at))
		text(v[190:318], "")
		text(v[318:446], "")
		text(v[446:574], "")
		text(v[574:702], "SERVER INVENTORY AND MIGRATION MANAGER")
		text(v[702:739], "")
		text(v[739:776], "")
		text(v[776:813], "")
		copy(v[813:830], isoVolumeDate(at))
		copy(v[830:847], isoVolumeDate(at))
		copy(v[847:864], isoVolumeDate(time.Time{}))
		copy(v[864:881], isoVolumeDate(time.Time{}))
		v[881] = 1
	}
	term := image[18*isoSector : 19*isoSector]
	term[0] = 255
	copy(term[1:6], "CD001")
	term[6] = 1
	_, err := out.Write(image)
	return err
}

func btoi(value bool) int {
	if value {
		return 1
	}
	return 0
}
