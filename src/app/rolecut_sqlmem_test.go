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
	checks := rcJudgeSQLMemory(rcMemFacts(54272, 61440, true), nil, 0, true)
	if len(checks) != 1 || checks[0].State != "warn" || checks[0].Fix == nil || checks[0].Fix.ToMB != 48640 || checks[0].Fix.FromMB != 61440 {
		t.Fatalf("a limit above the VM is a review with a fix: %+v", checks)
	}
	checks = rcJudgeSQLMemory(rcMemFacts(54272, 61440, false), nil, 0, true)
	if f := checks[0].Fix; f == nil || !f.Restart || f.Mode != "lower" || f.ToMB != 48640 || !strings.Contains(checks[0].Why, "max server memory (MB)', 48640") {
		t.Fatalf("without a sysadmin login the command and the restart are offered: %+v", checks[0])
	}
	if c := rcJudgeSQLMemory(rcMemFacts(54272, 61440, false), nil, 0, false); c[0].Fix != nil {
		t.Fatalf("the restart is never offered while another role check fails: %+v", c[0])
	}
	if c := rcJudgeSQLMemory(rcMemFacts(54272, rcSQLUnlimited, true), nil, 0, true); c[0].State != "warn" || c[0].Fix == nil || c[0].Fix.ToMB != 48640 || c[0].Found != "no limit set" {
		t.Fatalf("no limit (SQL Server's default) is a review with the fix: %+v", c[0])
	}
	// The owner's SQL Server (2026-12-02): 54270 MB, no limit, Analysis
	// Services running beside it.
	facts := rcMemFacts(54270, rcSQLUnlimited, true)
	facts.Others = []rcMemUser{{Name: "MSSQLServerOLAPService", Display: "SQL Server Analysis Services (MSSQLSERVER)", WorkingSetMB: 1200}}
	c := rcJudgeSQLMemory(facts, nil, 0, true)
	if c[0].Fix == nil || c[0].Fix.ToMB != 44544 || !strings.Contains(c[0].Why, "4 GB for Analysis Services (it uses 1.2 GB now)") {
		t.Fatalf("room is kept for Analysis Services: %+v", c[0])
	}
	facts.Others[0].WorkingSetMB = 8000
	if c = rcJudgeSQLMemory(facts, nil, 0, true); c[0].Fix.ToMB != 38400 {
		t.Fatalf("a busy Analysis Services keeps what it uses and a quarter more: %+v", c[0].Fix)
	}
	if c = rcJudgeSQLMemory(facts, nil, 0, true); c[0].State != "warn" {
		t.Fatal(c[0])
	}
	two := rcMemFacts(65536, rcSQLUnlimited, true)
	two.SQL.Instances = append(two.SQL.Instances, two.SQL.Instances[0])
	two.SQL.Instances[1].Name = "DENTAL"
	if c = rcJudgeSQLMemory(two, nil, 0, true); len(c) != 2 || c[0].Fix.ToMB != 29696 || !strings.Contains(c[0].Why, "shared by the 2") {
		t.Fatalf("two instances share what SQL Server may take: %+v", c)
	}
	if c := rcJudgeSQLMemory(rcMemFacts(54272, 32768, true), nil, 0, true); c[0].State != "pass" {
		t.Fatalf("a limit that fits passes: %+v", c[0])
	}
}

// TestSQLMaxMemoryIsPutBackWhenTheVMGetsItsMemoryBack: after the fix the
// old value is kept; once the VM has 64 GB again, the check offers it back.
func TestSQLMaxMemoryIsPutBackWhenTheVMGetsItsMemoryBack(t *testing.T) {
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	records := rcNoteSQLMemory(nil, "MSSQLSERVER", 57344, 48640, now)
	if c := rcJudgeSQLMemory(rcMemFacts(54272, 48640, true), records, 0, true); c[0].State != "pass" || !strings.Contains(c[0].Why, "56 GB before the move") {
		t.Fatalf("at the same memory the lowered value passes and says what it was: %+v", c[0])
	}
	c := rcJudgeSQLMemory(rcMemFacts(65536, 48640, true), records, 0, true)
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

// TestSQLMaxMemoryThatCouldNotBeReadIsOfferedARestart: with no SQL Server
// login the limit cannot be read; only a VM made smaller (or a lowered value
// to put back) gets the check, and the restart only when the others pass.
func TestSQLMaxMemoryThatCouldNotBeReadIsOfferedARestart(t *testing.T) {
	facts := rcFacts{MemoryMB: 54272, SQL: &rcSQLFacts{Instances: []rcSQLInstance{{Name: "MSSQLSERVER"}}}}
	if c := rcJudgeSQLMemory(facts, nil, 54272, true); len(c) != 0 {
		t.Fatalf("a VM of the same size needs no check: %+v", c)
	}
	c := rcJudgeSQLMemory(facts, nil, 65536, true)
	if len(c) != 1 || c[0].State != "warn" || c[0].Fix == nil || !c[0].Fix.Restart || c[0].Fix.Mode != "lower" || c[0].Fix.ToMB != 48640 {
		t.Fatalf("a smaller VM whose limit could not be read is offered the restart: %+v", c)
	}
	if c := rcJudgeSQLMemory(facts, nil, 65536, false); c[0].Fix != nil {
		t.Fatalf("no restart while another check fails: %+v", c[0])
	}
	records := rcNoteSQLMemory(nil, "MSSQLSERVER", 57344, 48640, time.Now())
	facts.MemoryMB = 65536
	c = rcJudgeSQLMemory(facts, records, 65536, true)
	if len(c) != 1 || c[0].Fix == nil || c[0].Fix.Mode != "restore" || c[0].Fix.FromMB != 48640 || c[0].Fix.ToMB != 57344 {
		t.Fatalf("a lowered value is offered back with the restart: %+v", c)
	}
	if !rcOthersPass([]rcCheck{{State: "pass"}, {State: "warn"}}) || rcOthersPass([]rcCheck{{State: "fail"}}) || rcOthersPass(nil) {
		t.Fatal("rcOthersPass")
	}
}
