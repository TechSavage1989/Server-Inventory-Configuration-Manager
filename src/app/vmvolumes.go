package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"strings"
)

// What each partition of a copied disk holds, read from the copy itself
// (its first sector) without mounting it or signing in to the VM: NTFS,
// ReFS, FAT, BitLocker (the "-FVE-FS-" boot sector) or something else.
// A BitLocker volume whose key is sealed to the old platform's TPM asks
// for its recovery key on the new VM, so it is shown before the cutover.

const (
	vmVolNTFS      = "ntfs"
	vmVolReFS      = "refs"
	vmVolFAT       = "fat"
	vmVolBitLocker = "bitlocker"
	vmVolEmpty     = "empty"
	vmVolOther     = "other"
)

// vmVolumeInfo is one partition of one copied disk.
type vmVolumeInfo struct {
	Disk      int    `json:"disk"`      // 1-based, in the VM's disk order
	Partition int    `json:"partition"` // 1-based, in partition table order
	SizeBytes int64  `json:"sizeBytes"`
	Kind      string `json:"kind"`
}

var vmGPTMSRType = [16]byte{0x16, 0xe3, 0xc9, 0xe3, 0x5c, 0x0b, 0xb8, 0x4d, 0x81, 0x7d, 0xf9, 0x2d, 0xf0, 0x02, 0x15, 0xae}

// vmPartitionExtents lists each partition's byte offset and size from the
// disk's GPT (512 or 4096-byte sectors) or MBR. Microsoft reserved
// partitions are left out: they hold no file system.
func vmPartitionExtents(disk io.ReaderAt, size int64) [][2]int64 {
	mbr := make([]byte, 512)
	if size < 512 {
		return nil
	}
	if _, err := disk.ReadAt(mbr, 0); err != nil && err != io.EOF {
		return nil
	}
	if mbr[510] != 0x55 || mbr[511] != 0xAA {
		return nil
	}
	var out [][2]int64
	for entry := 0; entry < 4; entry++ {
		record := mbr[446+entry*16 : 446+entry*16+16]
		if record[4] != 0xEE {
			continue
		}
		for _, sector := range []int64{512, 4096} {
			header := make([]byte, 92)
			if sector*2 > size {
				continue
			}
			if _, err := disk.ReadAt(header, sector); err != nil && err != io.EOF {
				continue
			}
			if !bytes.Equal(header[:8], vmGPTSignature) {
				continue
			}
			entriesLBA := int64(binary.LittleEndian.Uint64(header[72:80]))
			count := int64(binary.LittleEndian.Uint32(header[80:84]))
			entrySize := int64(binary.LittleEndian.Uint32(header[84:88]))
			if count <= 0 || count > 1024 || entrySize < 128 || entrySize > 4096 || entriesLBA <= 0 || entriesLBA*sector+count*entrySize > size {
				return nil
			}
			entries := make([]byte, count*entrySize)
			if _, err := disk.ReadAt(entries, entriesLBA*sector); err != nil && err != io.EOF {
				return nil
			}
			for i := int64(0); i < count; i++ {
				e := entries[i*entrySize : i*entrySize+128]
				if vmAllZero(e[:16]) || bytes.Equal(e[:16], vmGPTMSRType[:]) {
					continue
				}
				first := int64(binary.LittleEndian.Uint64(e[32:40]))
				last := int64(binary.LittleEndian.Uint64(e[40:48]))
				if first <= 0 || last < first || (last+1)*sector > size {
					continue
				}
				out = append(out, [2]int64{first * sector, (last - first + 1) * sector})
			}
			return out
		}
		return nil
	}
	for entry := 0; entry < 4; entry++ {
		record := mbr[446+entry*16 : 446+entry*16+16]
		kind := record[4]
		if kind == 0 || kind == 0x05 || kind == 0x0F || kind == 0x85 {
			continue // empty or extended
		}
		start := int64(binary.LittleEndian.Uint32(record[8:12])) * 512
		length := int64(binary.LittleEndian.Uint32(record[12:16])) * 512
		if start <= 0 || length <= 0 || start+length > size {
			continue
		}
		out = append(out, [2]int64{start, length})
	}
	return out
}

// vmVolumeKind names what a partition's first sector shows.
func vmVolumeKind(boot []byte) string {
	if len(boot) < 512 {
		return vmVolOther
	}
	switch {
	case vmAllZero(boot):
		return vmVolEmpty
	case bytes.Equal(boot[3:11], []byte("-FVE-FS-")):
		return vmVolBitLocker
	case bytes.Equal(boot[3:11], []byte("NTFS    ")):
		return vmVolNTFS
	case bytes.Equal(boot[3:7], []byte("ReFS")):
		return vmVolReFS
	case bytes.Equal(boot[82:87], []byte("FAT32")) || bytes.Equal(boot[54:57], []byte("FAT")):
		return vmVolFAT
	}
	return vmVolOther
}

// vmReadVolumes reads the partitions of one disk.
func vmReadVolumes(disk io.ReaderAt, size int64, number int) []vmVolumeInfo {
	var out []vmVolumeInfo
	for i, ext := range vmPartitionExtents(disk, size) {
		boot := make([]byte, 512)
		kind := vmVolOther
		if _, err := disk.ReadAt(boot, ext[0]); err == nil || err == io.EOF {
			kind = vmVolumeKind(boot)
		}
		out = append(out, vmVolumeInfo{Disk: number, Partition: i + 1, SizeBytes: ext[1], Kind: kind})
	}
	return out
}

// vmVolumesBitLocker lists the BitLocker volumes as "disk N partition M".
func vmVolumesBitLocker(volumes []vmVolumeInfo) []string {
	var out []string
	for _, v := range volumes {
		if v.Kind == vmVolBitLocker {
			out = append(out, fmt.Sprintf("disk %d partition %d (%s)", v.Disk, v.Partition, vmFormatBytes(v.SizeBytes)))
		}
	}
	return out
}

// vmVolumesSummary says in one line what the copies hold.
func vmVolumesSummary(volumes []vmVolumeInfo) string {
	if len(volumes) == 0 {
		return ""
	}
	if locked := vmVolumesBitLocker(volumes); len(locked) > 0 {
		return "BitLocker is on: " + strings.Join(locked, ", ") + ". On the new VM it asks for the recovery key unless BitLocker is suspended inside Windows before the cutover"
	}
	return "Not encrypted: every partition's file system can be read from the copy"
}
