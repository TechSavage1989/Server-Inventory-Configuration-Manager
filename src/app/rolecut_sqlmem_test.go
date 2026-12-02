package main

import (
	"strings"
	"testing"
	"time"
)

func rcMemFacts(vmMB, maxMB int64, admin bool) rcFacts {
	return rcFacts{MemoryMB: vmMB, SQL: &rcSQLFacts{Instances: []rcSQLInstance{{Name: "MSSQLSERVER", MaxMemoryMB: &maxMB, Sysadmin: &admin}}}}
}

func TestSafeSQLMaxMemory(t *testing.T) {
	for _, c := range []struct{ vm, want int64 }{{54272, 48640}, {65536, 59392}, {16384, 12288}, {8192, 4096}, {4096, 2048}} {
		if got := rcSQLSafeMaxMB(c.vm); got != c.want {
			t.Errorf("%d MB VM: got %d, want %d", c.vm, got, c.want)
		}
	}
}

// TestSQLMaxMemoryAboveTheVMIsOfferedAFix: the 53 GB VM whose SQL Server is
// fixed at 60 GB gets a review with one fix, and only a sysadmin login gets
// the button; without one the manual command is given.
func TestSQLMaxMemoryAboveTheVMIsOfferedAFix(t *testing.T) {
	checks := rcJudgeSQLMemory(rcMemFacts(54272, 61440, true), nil)
	if len(checks) != 1 || checks[0].State != "warn" || checks[0].Fix == nil || checks[0].Fix.ToMB != 48640 || checks[0].Fix.FromMB != 61440 {
		t.Fatalf("a limit above the VM is a review with a fix: %+v", checks)
	}
	checks = rcJudgeSQLMemory(rcMemFacts(54272, 61440, false), nil)
	if checks[0].Fix != nil || !strings.Contains(checks[0].Why, "max server memory (MB)', 48640") {
		t.Fatalf("without a sysadmin login the command is given instead: %+v", checks[0])
	}
	if c := rcJudgeSQLMemory(rcMemFacts(54272, rcSQLUnlimited, true), nil); c[0].State != "pass" || c[0].Fix != nil {
		t.Fatalf("SQL Server's default limit passes: %+v", c[0])
	}
	if c := rcJudgeSQLMemory(rcMemFacts(54272, 32768, true), nil); c[0].State != "pass" {
		t.Fatalf("a limit that fits passes: %+v", c[0])
	}
}

// TestSQLMaxMemoryIsPutBackWhenTheVMGetsItsMemoryBack: after the fix the
// old value is kept; once the VM has 64 GB again, the check offers it back.
func TestSQLMaxMemoryIsPutBackWhenTheVMGetsItsMemoryBack(t *testing.T) {
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	records := rcNoteSQLMemory(nil, "MSSQLSERVER", 57344, 48640, now)
	if c := rcJudgeSQLMemory(rcMemFacts(54272, 48640, true), records); c[0].State != "pass" || !strings.Contains(c[0].Why, "56 GB before the move") {
		t.Fatalf("at the same memory the lowered value passes and says what it was: %+v", c[0])
	}
	c := rcJudgeSQLMemory(rcMemFacts(65536, 48640, true), records)
	if c[0].State != "warn" || c[0].Fix == nil || c[0].Fix.ToMB != 57344 {
		t.Fatalf("with the memory back the old value is offered: %+v", c[0])
	}
	if records = rcNoteSQLMemory(records, "MSSQLSERVER", 48640, 57344, now); len(records) != 0 {
		t.Fatalf("putting the old value back forgets the record: %+v", records)
	}
	status := &rcStatus{Checks: c}
	if rcFindFix(status, "MSSQLSERVER", 57344) == nil || rcFindFix(status, "MSSQLSERVER", 99999) != nil {
		t.Fatal("only an offered change is accepted")
	}
}
