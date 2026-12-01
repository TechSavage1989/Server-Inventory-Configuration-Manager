package main

import (
	"bytes"
	"compress/flate"
	"context"
	"strconv"
	"testing"
)

func TestCompressionLevelsSendLessAtBestAndStillMatch(t *testing.T) {
	for _, level := range []string{"", "fast", "Normal", " best "} {
		if _, err := vmCleanCompressLevel(level); err != nil {
			t.Fatalf("%q refused: %v", level, err)
		}
	}
	if _, err := vmCleanCompressLevel("max"); err == nil {
		t.Fatal("an unknown level was accepted")
	}
	if vmCompressFlateLevel("") != flate.BestSpeed || vmCompressFlateLevel("best") != flate.BestCompression || vmCompressFlateLevel("normal") != flate.DefaultCompression {
		t.Fatal("level mapping")
	}
	spec := replJobSpec{Name: "APP01", Disks: []replDiskMap{{Source: "0", Target: "app01-disk0.vhdx"}}, CompressLevel: "max"}
	if err := validateReplSpec(&spec, nil); err == nil {
		t.Fatal("a job with an unknown compression level was accepted")
	}

	folder := t.TempDir()
	receiver, err := startVMReceiver("127.0.0.1:0", folder, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer receiver.Stop()
	address := "127.0.0.1:" + strconv.Itoa(receiver.Port())
	data := vmTestDiskBytes(40 << 20)
	for i := 2 << 20; i < 10<<20; i++ {
		data[i] = "server log line "[i%16] + byte(i/4096%7)
	}
	sent := map[string]int64{}
	for _, level := range []string{vmCompressFast, vmCompressBest} {
		sink, err := newVMRemoteSink(context.Background(), address, receiver.Thumbprint(), receiver.Code(), "disk-"+level+".vhdx")
		if err != nil {
			t.Fatal(err)
		}
		sink.Compress, sink.Level = true, vmCompressFlateLevel(level)
		result, err := vmCopyTo(context.Background(), &vmBytesSource{data: data, name: "disk " + level}, sink, vmCopyOptions{ChunkSize: 1 << 20, Verify: true})
		if err != nil {
			t.Fatal(err)
		}
		if !result.State.Verified || !bytes.Equal(vmReadVHDX(t, folder+"/disk-"+level+".vhdx"), data) {
			t.Fatalf("%s: the copy differs", level)
		}
		sent[level] = result.Progress.BytesSent
	}
	if sent[vmCompressBest] > sent[vmCompressFast] {
		t.Fatalf("best sent %d bytes, more than fast's %d", sent[vmCompressBest], sent[vmCompressFast])
	}
}
