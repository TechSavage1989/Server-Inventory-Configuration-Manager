package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// vmPointsTestPolicy keeps points without a space guard.
func vmPointsTestOptions(keep int) *vmPointOptions {
	return &vmPointOptions{Policy: vmPointPolicy{Keep: keep}}
}

func vmPointsRound(t *testing.T, data []byte, target string, at time.Time, points *vmPointOptions) {
	t.Helper()
	source := &vmBytesSource{data: data, name: "source.raw"}
	if _, err := vmCopyTo(context.Background(), source, &vmLocalSink{target: target, points: points}, vmCopyOptions{ChunkSize: 1 << 20, PointAt: at, retryDelay: time.Millisecond}); err != nil {
		t.Fatal(err)
	}
}

// vmReadPointDisk reads a differencing disk through the converter's reader,
// which follows the parent and checks its linkage.
func vmReadPointDisk(t *testing.T, path string) []byte {
	t.Helper()
	image, err := openVHDXImage(path, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer image.Close()
	out := make([]byte, image.Size())
	if _, err := image.ReadAt(out, 0); err != nil && err != io.EOF {
		t.Fatal(err)
	}
	return out
}

func vmPointsBytes(size int64) []byte {
	data := make([]byte, size)
	rand.Read(data[:size/2])
	return data
}

func vmChange(data []byte, offsets ...int64) []byte {
	out := append([]byte(nil), data...)
	for _, offset := range offsets {
		rand.Read(out[offset : offset+64<<10])
	}
	return out
}

func TestRecoveryPointsKeepEarlierCopiesAndBuildThemAsDifferencingDisks(t *testing.T) {
	folder := t.TempDir()
	target := filepath.Join(folder, "APP01-disk0.vhdx")
	v1 := vmTestDiskBytes(80 << 20)
	v2 := vmChange(v1, 1<<20, 40<<20)
	v3 := vmChange(v2, 2<<20, 70<<20)
	// v3 also zeros a chunk that held data, which a point must bring back.
	for i := 0; i < 1<<20; i++ {
		v3[i] = 0
	}
	t1, t2, t3 := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC), time.Date(2026, 11, 30, 10, 5, 0, 0, time.UTC), time.Date(2026, 11, 30, 10, 10, 0, 0, time.UTC)
	options := vmPointsTestOptions(8)
	vmPointsRound(t, v1, target, t1, options)
	vmPointsRound(t, v2, target, t2, options)
	vmPointsRound(t, v3, target, t3, options)
	if got := vmReadVHDX(t, target); !bytes.Equal(got, v3) {
		t.Fatal("the copy is not the newest data")
	}
	points, err := vmCopyPoints(target)
	if err != nil {
		t.Fatal(err)
	}
	if len(points) != 3 || !points[0].At.Equal(t3) || points[0].Seq != 0 || !points[1].At.Equal(t2) || !points[2].At.Equal(t1) {
		t.Fatalf("points = %+v", points)
	}
	for _, c := range []struct {
		point vmRecoveryPoint
		want  []byte
	}{{points[1], v2}, {points[2], v1}} {
		child := filepath.Join(folder, "Test cutovers", "APP01-TEST", "test-0-"+c.point.At.Format("1504")+".vhdx")
		os.MkdirAll(filepath.Dir(child), 0700)
		mark, err := vmBuildPointDisk(target, c.point.Seq, child, `C:\Copies\APP01\APP01-disk0.vhdx`)
		if err != nil {
			t.Fatal(err)
		}
		if !mark.At.Equal(c.point.At) {
			t.Fatalf("mark %v, want %v", mark.At, c.point.At)
		}
		if got := vmReadPointDisk(t, child); !bytes.Equal(got, c.want) {
			t.Fatalf("the point from %v does not read as that copy", c.point.At)
		}
		disk, _ := openVHDXForRead(child)
		locator, err := vhdxParentLocator(disk)
		disk.Close()
		if err != nil || locator["absolute_win32_path"] != `\\?\C:\Copies\APP01\APP01-disk0.vhdx` || locator["relative_path"] != `..\..\APP01-disk0.vhdx` || !strings.HasPrefix(locator["parent_linkage"], "{") {
			t.Fatalf("locator = %v %v", locator, err)
		}
	}
	// Building a point only reads the copy: it is still the newest data and
	// its record still says so.
	if got := vmReadVHDX(t, target); !bytes.Equal(got, v3) {
		t.Fatal("building a point changed the copy")
	}
	if state, _ := loadVMCopyState(target); !state.Complete || !state.PointAt.Equal(t3) {
		t.Fatalf("state = %+v", state)
	}
	// qemu-img, when present, reads the child with its parent too.
	if _, err := exec.LookPath("qemu-img"); err == nil {
		child := filepath.Join(folder, "Test cutovers", "APP01-TEST", "test-0-"+points[2].At.Format("1504")+".vhdx")
		out := filepath.Join(folder, "flat.raw")
		if output, err := exec.Command("qemu-img", "convert", "-O", "raw", child, out).CombinedOutput(); err != nil {
			t.Logf("qemu-img could not read the child (it does not follow VHDX parents): %s", output)
		} else if raw, _ := os.ReadFile(out); !bytes.Equal(raw, v1) {
			t.Fatal("qemu-img reads the point differently")
		}
	}
}

// vmFailAfter fails reads after a number of chunks, like a round that is
// stopped part way.
type vmFailAfter struct {
	vmBytesSource
	left int
}

func (s *vmFailAfter) ReadAt(p []byte, off int64) (int, error) {
	if s.left <= 0 {
		return 0, errors.New("the network dropped")
	}
	s.left--
	return s.vmBytesSource.ReadAt(p, off)
}

func TestRecoveryPointSurvivesARoundThatStopsPartWay(t *testing.T) {
	folder := t.TempDir()
	target := filepath.Join(folder, "disk.vhdx")
	v1 := vmTestDiskBytes(40 << 20)
	v2 := vmChange(v1, 0, 1<<20, 2<<20, 20<<20, 39<<20)
	options := vmPointsTestOptions(4)
	t1 := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	vmPointsRound(t, v1, target, t1, options)
	broken := &vmFailAfter{vmBytesSource: vmBytesSource{data: v2, name: "source.raw"}, left: 12}
	_, err := vmCopyTo(context.Background(), broken, &vmLocalSink{target: target, points: options}, vmCopyOptions{ChunkSize: 1 << 20, retryDelay: time.Millisecond})
	if err == nil {
		t.Fatal("the round should have stopped")
	}
	points, err := vmCopyPoints(target)
	if err != nil || len(points) != 1 || !points[0].Pending || !points[0].At.Equal(t1) {
		t.Fatalf("points = %+v, %v", points, err)
	}
	child := filepath.Join(folder, "Test", "child.vhdx")
	os.MkdirAll(filepath.Dir(child), 0700)
	if _, err := vmBuildPointDisk(target, points[0].Seq, child, ""); err != nil {
		t.Fatal(err)
	}
	if got := vmReadPointDisk(t, child); !bytes.Equal(got, v1) {
		t.Fatal("the last whole copy was not kept while a round stopped part way")
	}
	os.Remove(child)
	// The next round finishes and seals the journal: v1 stays a point.
	t2 := time.Date(2026, 11, 30, 9, 10, 0, 0, time.UTC)
	vmPointsRound(t, v2, target, t2, options)
	points, _ = vmCopyPoints(target)
	if len(points) != 2 || points[1].Pending || !points[1].At.Equal(t1) {
		t.Fatalf("points = %+v", points)
	}
	if _, err := vmBuildPointDisk(target, points[1].Seq, child, ""); err != nil {
		t.Fatal(err)
	}
	if got := vmReadPointDisk(t, child); !bytes.Equal(got, v1) {
		t.Fatal("the point does not read as the copy before the stopped round")
	}
}

func TestGoingBackToARecoveryPointCanBeUndone(t *testing.T) {
	folder := t.TempDir()
	target := filepath.Join(folder, "disk.vhdx")
	v1 := vmTestDiskBytes(40 << 20)
	v2 := vmChange(v1, 1<<20, 30<<20)
	v3 := vmChange(v2, 3<<20)
	options := vmPointsTestOptions(8)
	t1, t2, t3 := time.Unix(1000, 0).UTC(), time.Unix(2000, 0).UTC(), time.Unix(3000, 0).UTC()
	vmPointsRound(t, v1, target, t1, options)
	vmPointsRound(t, v2, target, t2, options)
	vmPointsRound(t, v3, target, t3, options)
	points, _ := vmCopyPoints(target)
	mark, err := vmRevertCopy(target, points[2].Seq, options, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !mark.At.Equal(t1) {
		t.Fatalf("mark = %v", mark)
	}
	if got := vmReadVHDX(t, target); !bytes.Equal(got, v1) {
		t.Fatal("the copy did not go back to the point")
	}
	state, _ := loadVMCopyState(target)
	if !state.Complete || state.ChangeID != "" || !state.PointAt.Equal(t1) {
		t.Fatalf("state = %+v", state)
	}
	if err := vmVerifyCopy(context.Background(), mustOpenVHDX(t, target), state); err != nil {
		t.Fatalf("the record does not match the copy after going back: %v", err)
	}
	// The newer copies are still points, each readable.
	points, _ = vmCopyPoints(target)
	want := map[int64][]byte{t2.Unix(): v2, t3.Unix(): v3}
	found := 0
	for _, p := range points {
		data, ok := want[p.At.Unix()]
		if !ok || p.Seq == 0 {
			continue
		}
		child := filepath.Join(folder, "c", p.At.Format("150405")+".vhdx")
		os.MkdirAll(filepath.Dir(child), 0700)
		if _, err := vmBuildPointDisk(target, p.Seq, child, ""); err != nil {
			t.Fatal(err)
		}
		if got := vmReadPointDisk(t, child); !bytes.Equal(got, data) {
			t.Fatalf("the point from %v is wrong after going back", p.At)
		}
		found++
		delete(want, p.At.Unix())
	}
	if found != 2 {
		t.Fatalf("points after going back = %+v", points)
	}
	// A later round from the source still brings the copy up to date.
	vmPointsRound(t, v3, target, time.Unix(4000, 0).UTC(), options)
	if got := vmReadVHDX(t, target); !bytes.Equal(got, v3) {
		t.Fatal("a round after going back did not copy")
	}
}

func mustOpenVHDX(t *testing.T, path string) *vhdxFile {
	t.Helper()
	disk, err := openVHDX(path, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { disk.Close() })
	return disk
}

func TestRecoveryPointsArePrunedByCountAgeAndSpace(t *testing.T) {
	folder := t.TempDir()
	target := filepath.Join(folder, "disk.vhdx")
	data := vmPointsBytes(16 << 20)
	now := time.Unix(100000, 0).UTC()
	options := &vmPointOptions{Policy: vmPointPolicy{Keep: 3}, now: func() time.Time { return now }}
	for i := 0; i < 6; i++ {
		data = vmChange(data, int64(i)<<20)
		vmPointsRound(t, data, target, now.Add(time.Duration(i-6)*time.Hour), options)
	}
	points, _ := vmCopyPoints(target)
	if len(points) != 4 {
		t.Fatalf("keep 3 earlier points: %d", len(points))
	}
	// Age: points older than two hours go at the next round.
	options.Policy.MaxHours = 2
	data = vmChange(data, 7<<20)
	vmPointsRound(t, data, target, now, options)
	points, _ = vmCopyPoints(target)
	for _, p := range points[1:] {
		if now.Sub(p.At) > 2*time.Hour {
			t.Fatalf("an old point was kept: %+v", points)
		}
	}
	// Space: with the volume short, the older points go first.
	options.Policy.MaxHours = 0
	options.Policy.MinFreeGB = 10
	options.Free = func(string) (uint64, uint64, bool) { return 1 << 30, 100 << 30, true }
	data = vmChange(data, 8<<20)
	var logged []string
	options.Log = func(text string) { logged = append(logged, text) }
	vmPointsRound(t, data, target, now.Add(time.Minute), options)
	points, _ = vmCopyPoints(target)
	if len(points) != 1 {
		t.Fatalf("a short volume should keep only the copy: %+v", points)
	}
	if len(logged) == 0 || !strings.Contains(strings.Join(logged, " "), "short of free space") {
		t.Fatalf("logged = %v", logged)
	}
	if got := vmReadVHDX(t, target); !bytes.Equal(got, data) {
		t.Fatal("the copy itself must go on when points are dropped")
	}
}

func TestRecoveryPointsOffRemovesStaleJournals(t *testing.T) {
	folder := t.TempDir()
	target := filepath.Join(folder, "disk.vhdx")
	v1 := vmPointsBytes(16 << 20)
	vmPointsRound(t, v1, target, time.Unix(1, 0), vmPointsTestOptions(4))
	vmPointsRound(t, vmChange(v1, 0), target, time.Unix(2, 0), vmPointsTestOptions(4))
	if points, _ := vmCopyPoints(target); len(points) != 2 {
		t.Fatalf("points = %+v", points)
	}
	// A round that keeps no journal would make the old ones wrong.
	vmPointsRound(t, vmChange(v1, 4<<20), target, time.Unix(3, 0), nil)
	if points, _ := vmCopyPoints(target); len(points) != 1 {
		t.Fatalf("stale points were kept: %+v", points)
	}
	if _, err := os.Stat(vmPointsDir(target)); !os.IsNotExist(err) {
		t.Fatal("the points folder was left")
	}
}

func TestVMPointsMatchEveryDisk(t *testing.T) {
	folder := t.TempDir()
	a, b := filepath.Join(folder, "a.vhdx"), filepath.Join(folder, "b.vhdx")
	da, db := vmPointsBytes(16<<20), vmPointsBytes(8<<20)
	options := vmPointsTestOptions(4)
	for i, at := range []time.Time{time.Unix(100, 0), time.Unix(200, 0), time.Unix(300, 0)} {
		da = vmChange(da, int64(i)<<20)
		vmPointsRound(t, da, a, at, options)
		// Disk b does not change after the first round: it still has every
		// point, from empty journals.
		vmPointsRound(t, db, b, at, options)
	}
	points, err := vmVMPoints([]string{a, b})
	if err != nil || len(points) != 3 || !points[0].Latest || points[0].Seqs[0] != 0 || points[2].At.Unix() != 100 {
		t.Fatalf("points = %+v %v", points, err)
	}
	at, earlier := vmUsableAt([]string{a, b})
	if at.Unix() != 300 || earlier != 2 {
		t.Fatalf("usable = %v %d", at, earlier)
	}
	if _, err := vmFindVMPoint([]string{a, b}, time.Unix(200, 0)); err != nil {
		t.Fatal(err)
	}
	if _, err := vmFindVMPoint([]string{a, b}, time.Unix(150, 0)); err == nil {
		t.Fatal("a time with no point was found")
	}
}

func TestDifferencingVHDXRefusesAChangedParent(t *testing.T) {
	folder := t.TempDir()
	target := filepath.Join(folder, "disk.vhdx")
	v1 := vmPointsBytes(16 << 20)
	options := vmPointsTestOptions(2)
	vmPointsRound(t, v1, target, time.Unix(1, 0), options)
	vmPointsRound(t, vmChange(v1, 0), target, time.Unix(2, 0), options)
	points, _ := vmCopyPoints(target)
	child := filepath.Join(folder, "t", "child.vhdx")
	os.MkdirAll(filepath.Dir(child), 0700)
	if _, err := vmBuildPointDisk(target, points[1].Seq, child, ""); err != nil {
		t.Fatal(err)
	}
	// A round writes the parent: the child no longer matches it.
	vmPointsRound(t, vmChange(v1, 8<<20), target, time.Unix(3, 0), options)
	if _, err := openVHDXImage(child, 0); err == nil {
		t.Fatal("a child of a changed parent was opened")
	}
	// An existing child is never replaced.
	if _, err := vmBuildPointDisk(target, 1, child, ""); err == nil {
		t.Fatal("an existing file was replaced")
	}
}
