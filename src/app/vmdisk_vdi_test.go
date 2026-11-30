package main

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFixedVHDXIsFullyAllocatedAndMarkedFixed(t *testing.T) {
	folder := t.TempDir()
	data := vmConvertTestData(t)
	source := vmWriteTestFile(t, filepath.Join(folder, "source.raw"), data)
	target := filepath.Join(folder, "fixed.vhdx")
	if _, err := vmConvertDisk(context.Background(), source, target, vmDiskFormatVHDXFixed, vmConvertOptions{Verify: true}); err != nil {
		t.Fatal(err)
	}
	got, info := vmReadImage(t, target)
	vmAssertSameDisk(t, "fixed vhdx", got, data)
	if info.Variant != "fixed" {
		t.Fatalf("variant %q", info.Variant)
	}
	disk, err := openVHDX(target, true)
	if err != nil {
		t.Fatal(err)
	}
	defer disk.Close()
	if !disk.fixed {
		t.Fatal("LeaveBlockAllocated is not set")
	}
	blocks := (disk.size + disk.blockSize - 1) / disk.blockSize
	for block := int64(0); block < blocks; block++ {
		if disk.blockOffset(block) == 0 {
			t.Fatalf("block %d is not allocated", block)
		}
	}
	stat, _ := os.Stat(target)
	if stat.Size() < disk.size {
		t.Fatalf("file %d bytes is smaller than the disk %d", stat.Size(), disk.size)
	}
	// A dynamic VHDX conversion is not reopened as fixed, and the other way round.
	if _, err := openDiskWriter(vmDiskFormatVHDX, target); err == nil || !strings.Contains(err.Error(), "fixed VHDX") {
		t.Fatalf("opened a fixed VHDX as dynamic: %v", err)
	}
}

func TestVDIRoundTripsDeltaPassesAndRefusesSnapshots(t *testing.T) {
	folder := t.TempDir()
	data := vmConvertTestData(t)
	source := vmWriteTestFile(t, filepath.Join(folder, "source.raw"), data)
	for _, format := range []string{vmDiskFormatVDI, vmDiskFormatVDIFixed} {
		target := filepath.Join(folder, format+".vdi")
		if _, err := vmConvertDisk(context.Background(), source, target, format, vmConvertOptions{Verify: true}); err != nil {
			t.Fatal(err)
		}
		got, info := vmReadImage(t, target)
		vmAssertSameDisk(t, format, got, data)
		wantVariant := map[string]string{vmDiskFormatVDI: "dynamic", vmDiskFormatVDIFixed: "fixed"}[format]
		if info.Format != vmDiskFormatVDI || info.Variant != wantVariant {
			t.Fatalf("%s info %+v", format, info)
		}
		if format == vmDiskFormatVDI && info.DataBytes >= int64(len(data)) {
			t.Fatalf("dynamic VDI allocated %d bytes for a sparse %d-byte disk", info.DataBytes, len(data))
		}
	}
	// A delta pass rewrites only what changed, and zeros where data was.
	changed := append([]byte(nil), data...)
	for i := 5 << 20; i < 6<<20; i++ {
		changed[i] = byte(i)
	}
	vmZeroFill(changed[0 : 1<<20])
	vmWriteTestFile(t, source, changed)
	target := filepath.Join(folder, vmDiskFormatVDI+".vdi")
	result, err := vmConvertDisk(context.Background(), source, target, vmDiskFormatVDI, vmConvertOptions{Verify: true})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Resumed || result.Passes < 2 {
		t.Fatalf("not a delta pass: %+v", result)
	}
	got, _ := vmReadImage(t, target)
	vmAssertSameDisk(t, "vdi delta", got, changed)

	// Differencing images are refused with the way out.
	diff := filepath.Join(folder, "snapshot.vdi")
	raw, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	binary.LittleEndian.PutUint32(raw[vdiAtType:], vdiTypeDiff)
	if err := os.WriteFile(diff, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := openDiskImage(diff); err == nil || !strings.Contains(err.Error(), "clonemedium") {
		t.Fatalf("a differencing VDI was opened: %v", err)
	}
}
