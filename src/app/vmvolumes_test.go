package main

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

// vmTestGPTDisk builds a small GPT disk whose partitions start with the
// given boot sectors.
func vmTestGPTDisk(t *testing.T, boots ...[]byte) []byte {
	t.Helper()
	const sector = 512
	disk := make([]byte, 4<<20)
	disk[446+4] = 0xEE
	disk[510], disk[511] = 0x55, 0xAA
	h := disk[sector:]
	copy(h, vmGPTSignature)
	binary.LittleEndian.PutUint64(h[72:], 2)
	binary.LittleEndian.PutUint32(h[80:], 128)
	binary.LittleEndian.PutUint32(h[84:], 128)
	// A Microsoft reserved partition first, which holds no file system.
	e := disk[2*sector:]
	copy(e, vmGPTMSRType[:])
	binary.LittleEndian.PutUint64(e[32:], 100)
	binary.LittleEndian.PutUint64(e[40:], 199)
	for i, boot := range boots {
		e := disk[2*sector+(i+1)*128:]
		e[0] = 1
		first := int64(1024 + i*1024)
		binary.LittleEndian.PutUint64(e[32:], uint64(first))
		binary.LittleEndian.PutUint64(e[40:], uint64(first+1023))
		copy(disk[first*sector:], boot)
	}
	return disk
}

func vmTestBoot(oem string, at int) []byte {
	b := make([]byte, 512)
	b[0] = 0xEB
	copy(b[at:], oem)
	b[510], b[511] = 0x55, 0xAA
	return b
}

func TestCopiedDiskShowsBitLockerAndPlainVolumes(t *testing.T) {
	disk := vmTestGPTDisk(t, vmTestBoot("FAT32   ", 82), vmTestBoot("NTFS    ", 3), vmTestBoot("-FVE-FS-", 3))
	vols := vmReadVolumes(bytes.NewReader(disk), int64(len(disk)), 1)
	if len(vols) != 3 {
		t.Fatalf("volumes = %+v", vols)
	}
	if vols[0].Kind != vmVolFAT || vols[1].Kind != vmVolNTFS || vols[2].Kind != vmVolBitLocker || vols[2].Partition != 3 || vols[2].SizeBytes != 512*1024 {
		t.Fatalf("volumes = %+v", vols)
	}
	if s := vmVolumesSummary(vols); !strings.Contains(s, "BitLocker is on: disk 1 partition 3") {
		t.Fatalf("summary = %q", s)
	}
	plain := vmReadVolumes(bytes.NewReader(vmTestGPTDisk(t, vmTestBoot("NTFS    ", 3))), 4<<20, 2)
	if len(plain) != 1 || plain[0].Disk != 2 || !strings.HasPrefix(vmVolumesSummary(plain), "Not encrypted") {
		t.Fatalf("plain = %+v", plain)
	}
	if vmReadVolumes(bytes.NewReader(make([]byte, 4<<20)), 4<<20, 1) != nil {
		t.Fatal("a blank disk has no partitions")
	}
}

func TestCopiedMBRDiskVolumes(t *testing.T) {
	disk := make([]byte, 2<<20)
	disk[510], disk[511] = 0x55, 0xAA
	r := disk[446:]
	r[4] = 0x07
	binary.LittleEndian.PutUint32(r[8:], 2048)
	binary.LittleEndian.PutUint32(r[12:], 1024)
	copy(disk[2048*512:], vmTestBoot("-FVE-FS-", 3))
	vols := vmReadVolumes(bytes.NewReader(disk), int64(len(disk)), 1)
	if len(vols) != 1 || vols[0].Kind != vmVolBitLocker {
		t.Fatalf("volumes = %+v", vols)
	}
}
