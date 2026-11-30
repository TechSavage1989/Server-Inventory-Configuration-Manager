package main

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

// VirtualBox VDI images for the disk converter, read and written from the
// published layout (a 64-byte text pre-header, the 1.1 header, a block map
// of 32-bit entries and the data blocks). Dynamic ("normal") and fixed
// images are read and written; differencing and undo images are refused
// with the reason, because their parent is found through VirtualBox's own
// media registry. New images use 1 MB blocks, the only size QEMU and most
// tools accept.

const (
	vdiSignature   = 0xBEDA107F
	vdiVersion11   = 0x00010001
	vdiHeaderSize  = 0x190
	vdiHeaderMin   = 0x180 // QEMU writes the 1.1 header without the LCHS geometry
	vdiBlockSize   = 1 << 20
	vdiBlockFree   = 0xFFFFFFFF
	vdiBlockZero   = 0xFFFFFFFE
	vdiTypeNormal  = 1
	vdiTypeFixed   = 2
	vdiTypeUndo    = 3
	vdiTypeDiff    = 4
	vdiPreHeader   = "<<< Oracle VM VirtualBox Disk Image >>>\n"
	vdiMapAlign    = 1 << 20
	vdiMaxBlocks   = 0x3fffffff
	vdiMaxSize     = int64(vdiMaxBlocks) * vdiBlockSize
	vdiHeaderStart = 0x40
)

type vdiImage struct {
	file       *os.File
	path       string
	fileSize   int64
	size       int64
	imageType  uint32
	blockSize  int64
	blockExtra int64
	offBlocks  int64
	offData    int64
	blocks     []uint32
	allocated  uint32
	writable   bool
}

// vdiHeader field offsets, from the start of the file.
const (
	vdiAtSignature = 0x40
	vdiAtVersion   = 0x44
	vdiAtHeaderLen = 0x48
	vdiAtType      = 0x4C
	vdiAtFlags     = 0x50
	vdiAtOffBlocks = 0x154
	vdiAtOffData   = 0x158
	vdiAtCylinders = 0x15C
	vdiAtSectorLen = 0x168
	vdiAtDiskSize  = 0x170
	vdiAtBlockSize = 0x178
	vdiAtExtra     = 0x17C
	vdiAtBlocks    = 0x180
	vdiAtAllocated = 0x184
	vdiAtCreate    = 0x188
	vdiAtModify    = 0x198
	vdiAtLinkage   = 0x1A8
	vdiAtParentMod = 0x1B8
	vdiHeaderEnd   = 0x1D8
)

// vmLooksLikeVDI says whether a file starts with a VDI signature.
func vmLooksLikeVDI(head []byte) bool {
	return len(head) >= vdiAtVersion && binary.LittleEndian.Uint32(head[vdiAtSignature:]) == vdiSignature
}

func openVDIImage(file *os.File, path string, fileSize int64) (*vdiImage, error) {
	return loadVDI(file, path, fileSize, false)
}

func loadVDI(file *os.File, path string, fileSize int64, writable bool) (*vdiImage, error) {
	header := make([]byte, vdiHeaderEnd)
	if _, err := file.ReadAt(header, 0); err != nil {
		return nil, errors.New("the VDI header is cut short")
	}
	if binary.LittleEndian.Uint32(header[vdiAtSignature:]) != vdiSignature {
		return nil, errors.New("not a VDI image")
	}
	if version := binary.LittleEndian.Uint32(header[vdiAtVersion:]); version>>16 != 1 {
		return nil, fmt.Errorf("VDI version %d.%d is not supported; open it once in a current VirtualBox, which upgrades it, and convert again", version>>16, version&0xffff)
	}
	if binary.LittleEndian.Uint32(header[vdiAtHeaderLen:]) < vdiHeaderMin {
		return nil, errors.New("the VDI header is shorter than version 1.1 requires")
	}
	v := &vdiImage{file: file, path: path, fileSize: fileSize, writable: writable}
	v.imageType = binary.LittleEndian.Uint32(header[vdiAtType:])
	switch v.imageType {
	case vdiTypeNormal, vdiTypeFixed:
	case vdiTypeDiff:
		return nil, errors.New("this is a VirtualBox differencing image (a snapshot); clone the VM's disk in VirtualBox (VBoxManage clonemedium) so the snapshots are merged, then convert the clone")
	case vdiTypeUndo:
		return nil, errors.New("this is a VirtualBox undo image; discard or commit it in VirtualBox first")
	default:
		return nil, fmt.Errorf("the VDI image type %d is not known", v.imageType)
	}
	v.offBlocks = int64(binary.LittleEndian.Uint32(header[vdiAtOffBlocks:]))
	v.offData = int64(binary.LittleEndian.Uint32(header[vdiAtOffData:]))
	v.size = int64(binary.LittleEndian.Uint64(header[vdiAtDiskSize:]))
	v.blockSize = int64(binary.LittleEndian.Uint32(header[vdiAtBlockSize:]))
	v.blockExtra = int64(binary.LittleEndian.Uint32(header[vdiAtExtra:]))
	count := int64(binary.LittleEndian.Uint32(header[vdiAtBlocks:]))
	v.allocated = binary.LittleEndian.Uint32(header[vdiAtAllocated:])
	switch {
	case v.blockSize < 512 || v.blockSize&(v.blockSize-1) != 0:
		return nil, fmt.Errorf("the VDI block size %d is not supported", v.blockSize)
	case v.size <= 0 || v.size%512 != 0:
		return nil, errors.New("the VDI disk size is not a whole number of sectors")
	case count < (v.size+v.blockSize-1)/v.blockSize || count > vdiMaxBlocks:
		return nil, errors.New("the VDI block map does not cover the disk")
	case v.offBlocks < vdiHeaderEnd || v.offData < v.offBlocks+count*4:
		return nil, errors.New("the VDI block map or data offset is damaged")
	case int64(v.allocated) > count:
		return nil, errors.New("the VDI says more blocks are allocated than it has")
	}
	if writable && v.blockExtra != 0 {
		return nil, errors.New("this VDI keeps extra data in each block; it was not made by this converter")
	}
	raw := make([]byte, count*4)
	if _, err := file.ReadAt(raw, v.offBlocks); err != nil {
		return nil, errors.New("the VDI block map is cut short")
	}
	v.blocks = make([]uint32, count)
	stride := v.blockSize + v.blockExtra
	for i := range v.blocks {
		entry := binary.LittleEndian.Uint32(raw[i*4:])
		if entry != vdiBlockFree && entry != vdiBlockZero && entry >= v.allocated {
			return nil, fmt.Errorf("block %d of the VDI points past its allocated blocks", i)
		}
		if entry < vdiBlockZero && v.offData+int64(entry)*stride+stride > fileSize {
			return nil, fmt.Errorf("block %d of the VDI is past the end of the file", i)
		}
		v.blocks[i] = entry
	}
	return v, nil
}

func (v *vdiImage) Size() int64      { return v.size }
func (v *vdiImage) Describe() string { return v.path }
func (v *vdiImage) Close() error {
	if v.writable {
		v.file.Sync()
	}
	return v.file.Close()
}

func (v *vdiImage) Info() vmDiskInfo {
	info := vmDiskInfo{Path: v.path, Format: vmDiskFormatVDI, FormatName: "VDI", VirtualSize: v.size, FileSize: v.fileSize, Variant: "dynamic"}
	if v.imageType == vdiTypeFixed {
		info.Variant = "fixed"
	}
	for _, entry := range v.blocks {
		if entry < vdiBlockZero {
			info.DataBytes += v.blockSize
		}
	}
	if info.DataBytes > v.size {
		info.DataBytes = v.size
	}
	return info
}

func (v *vdiImage) Allocated() []vmCopyRange {
	own := []vmCopyRange{}
	for block, entry := range v.blocks {
		if entry < vdiBlockZero && int64(block)*v.blockSize < v.size {
			own = append(own, vmCopyRange{Start: int64(block) * v.blockSize, Length: v.blockSize})
		}
	}
	return vmMergeRanges(own)
}

func (v *vdiImage) blockAt(block int64) int64 {
	entry := v.blocks[block]
	if entry >= vdiBlockZero {
		return -1
	}
	return v.offData + int64(entry)*(v.blockSize+v.blockExtra) + v.blockExtra
}

func (v *vdiImage) ReadAt(p []byte, off int64) (int, error) {
	return vmReadLimited(v.size, p, off, func(p []byte, off int64) error {
		for len(p) > 0 {
			block, inside := off/v.blockSize, off%v.blockSize
			n := int64(len(p))
			if n > v.blockSize-inside {
				n = v.blockSize - inside
			}
			if at := v.blockAt(block); at < 0 {
				vmZeroFill(p[:n])
			} else if _, err := io.ReadFull(io.NewSectionReader(v.file, at+inside, n), p[:n]); err != nil {
				return err
			}
			p, off = p[n:], off+n
		}
		return nil
	})
}

// createVDI writes a new VDI. A fixed image has every block allocated in
// order; a dynamic one allocates a block on its first non-zero write.
func createVDI(path string, size int64, fixed bool) (*vdiImage, error) {
	if size <= 0 || size%512 != 0 {
		return nil, fmt.Errorf("a VDI must be a whole number of 512-byte sectors, not %d bytes", size)
	}
	if size > vdiMaxSize {
		return nil, fmt.Errorf("a VDI can hold at most %s; this disk is %s", vmFormatBytes(vdiMaxSize), vmFormatBytes(size))
	}
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, err
	}
	fail := func(err error) (*vdiImage, error) {
		file.Close()
		os.Remove(path)
		return nil, err
	}
	count := (size + vdiBlockSize - 1) / vdiBlockSize
	v := &vdiImage{file: file, path: path, size: size, imageType: vdiTypeNormal, blockSize: vdiBlockSize, offBlocks: vdiMapAlign, blocks: make([]uint32, count), writable: true}
	v.offData = (v.offBlocks + count*4 + vdiMapAlign - 1) / vdiMapAlign * vdiMapAlign
	for i := range v.blocks {
		v.blocks[i] = vdiBlockFree
	}
	if fixed {
		v.imageType = vdiTypeFixed
		for i := range v.blocks {
			v.blocks[i] = uint32(i)
		}
		v.allocated = uint32(count)
	}
	v.fileSize = v.offData + int64(v.allocated)*vdiBlockSize
	if err := file.Truncate(v.fileSize); err != nil {
		return fail(err)
	}
	header := make([]byte, vdiHeaderEnd)
	copy(header, vdiPreHeader)
	binary.LittleEndian.PutUint32(header[vdiAtSignature:], vdiSignature)
	binary.LittleEndian.PutUint32(header[vdiAtVersion:], vdiVersion11)
	binary.LittleEndian.PutUint32(header[vdiAtHeaderLen:], vdiHeaderSize)
	binary.LittleEndian.PutUint32(header[vdiAtType:], v.imageType)
	binary.LittleEndian.PutUint32(header[vdiAtOffBlocks:], uint32(v.offBlocks))
	binary.LittleEndian.PutUint32(header[vdiAtOffData:], uint32(v.offData))
	binary.LittleEndian.PutUint32(header[vdiAtSectorLen:], 512)
	binary.LittleEndian.PutUint64(header[vdiAtDiskSize:], uint64(size))
	binary.LittleEndian.PutUint32(header[vdiAtBlockSize:], vdiBlockSize)
	binary.LittleEndian.PutUint32(header[vdiAtBlocks:], uint32(count))
	binary.LittleEndian.PutUint32(header[vdiAtAllocated:], v.allocated)
	for _, at := range []int{vdiAtCreate, vdiAtModify} {
		id := make([]byte, 16)
		rand.Read(id)
		id[7] = id[7]&0x0f | 0x40
		id[8] = id[8]&0x3f | 0x80
		copy(header[at:], id)
	}
	if _, err := file.WriteAt(header, 0); err != nil {
		return fail(err)
	}
	table := make([]byte, count*4)
	for i, entry := range v.blocks {
		binary.LittleEndian.PutUint32(table[i*4:], entry)
	}
	if _, err := file.WriteAt(table, v.offBlocks); err != nil {
		return fail(err)
	}
	return v, nil
}

// openVDIWriter reopens a VDI this converter made, to add to it.
func openVDIWriter(path string) (*vdiImage, error) {
	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	v, err := loadVDI(file, path, info.Size(), true)
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return v, nil
}

// WriteAt stores guest bytes. A dynamic image allocates a block only for
// non-zero data; zero runs where nothing was written stay unallocated.
func (v *vdiImage) WriteAt(p []byte, off int64) (int, error) {
	if !v.writable {
		return 0, errors.New("the VDI is open read-only")
	}
	if off < 0 || off+int64(len(p)) > v.size {
		return 0, fmt.Errorf("write at %d+%d is outside the %d-byte disk", off, len(p), v.size)
	}
	total := 0
	for len(p) > 0 {
		block, inside := off/v.blockSize, off%v.blockSize
		n := int64(len(p))
		if n > v.blockSize-inside {
			n = v.blockSize - inside
		}
		at := v.blockAt(block)
		if at < 0 {
			if vmIsZero(p[:n]) {
				p, off, total = p[n:], off+n, total+int(n)
				continue
			}
			index := v.allocated
			at = v.offData + int64(index)*v.blockSize
			if err := v.file.Truncate(at + v.blockSize); err != nil {
				return total, err
			}
			if _, err := v.file.WriteAt(p[:n], at+inside); err != nil {
				return total, err
			}
			entry := make([]byte, 4)
			binary.LittleEndian.PutUint32(entry, index)
			if _, err := v.file.WriteAt(entry, v.offBlocks+block*4); err != nil {
				return total, err
			}
			v.blocks[block], v.allocated = index, index+1
			binary.LittleEndian.PutUint32(entry, v.allocated)
			if _, err := v.file.WriteAt(entry, vdiAtAllocated); err != nil {
				return total, err
			}
			v.fileSize = at + v.blockSize
		} else if _, err := vmWriteKeepingSparse(v.file, p[:n], at+inside); err != nil {
			return total, err
		}
		p, off, total = p[n:], off+n, total+int(n)
	}
	return total, nil
}

func (v *vdiImage) Flush() error { return v.file.Sync() }
