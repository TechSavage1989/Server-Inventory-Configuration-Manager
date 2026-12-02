package main

// SQL Server's maximum memory after a resize (2026-12-02, owner: a SQL Server
// VM started on Hyper-V with less memory than on VMware; "is there a way to
// automate this kind of check and resolve it if it's an issue?"). The role
// checks read each instance's max server memory with the VM's memory and
// offer one fix: lower a limit fixed above what the VM can give SQL Server,
// or put back the value this application lowered once the VM has the memory
// again. The change needs a SQL Server sysadmin login and is made only while
// the instance still holds the value the check read.

import (
	"fmt"
	"strings"
	"time"
)

// rcSQLUnlimited is SQL Server's default max server memory (no limit).
const rcSQLUnlimited = 2147483647

// rcFix is a change a role check offers.
type rcFix struct {
	Kind     string `json:"kind"` // sqlmemory
	Instance string `json:"instance"`
	FromMB   int64  `json:"fromMB"`
	ToMB     int64  `json:"toMB"`
	Label    string `json:"label"`
	// Restart is set when no sysadmin login works: the change is made by
	// restarting SQL Server once in single-user mode (Mode lower sets ToMB
	// only when the limit is higher; restore only while it is FromMB).
	Restart bool   `json:"restart,omitempty"`
	Mode    string `json:"mode,omitempty"`
}

// rcSQLMemory is one change of an instance's maximum memory.
type rcSQLMemory struct {
	Instance string    `json:"instance"`
	OldMB    int64     `json:"oldMB"`
	NewMB    int64     `json:"newMB"`
	SetAt    time.Time `json:"setAt"`
}

// rcSQLSafeMaxMB is the most SQL Server should take on a VM with memMB:
// the VM's memory less a tenth for Windows, at least 4 GB and at most 6 GB
// (half on a VM of 8 GB or less), in whole 512 MB steps.
func rcSQLSafeMaxMB(memMB int64) int64 {
	if memMB <= 0 {
		return 0
	}
	headroom := memMB / 10
	if headroom < 4096 {
		headroom = 4096
	}
	if headroom > 6144 {
		headroom = 6144
	}
	if memMB <= 8192 {
		headroom = memMB / 2
	}
	safe := (memMB - headroom) / 512 * 512
	if safe < 512 {
		safe = 512
	}
	return safe
}

// rcOtherReserveMB is the memory kept for a service beside SQL Server: what
// its process uses now and a quarter more, at least 4 GB for Analysis
// Services, 2 GB for Reporting Services and 1 GB for anything else.
func rcOtherReserveMB(u rcMemUser) (int64, string) {
	name := strings.ToLower(u.Name)
	floor, what := int64(1024), u.Display
	switch {
	case name == "mssqlserverolapservice" || strings.HasPrefix(name, "msolap$"):
		floor, what = 4096, "Analysis Services"
	case name == "reportserver" || strings.HasPrefix(name, "reportserver$") || name == "sqlserverreportingservices" || name == "powerbireportserver":
		floor, what = 2048, "Reporting Services"
	case strings.HasPrefix(name, "msdtsserver"):
		what = "Integration Services"
	}
	if what == "" {
		what = u.Name
	}
	reserve := u.WorkingSetMB * 5 / 4
	if reserve < floor {
		reserve = floor
	}
	return (reserve + 511) / 512 * 512, what
}

// rcSQLSafeFor is the most each running SQL Server instance should take on
// this VM: rcSQLSafeMaxMB less what the other services need, shared by
// the instances. why says what was kept for whom ("" when only Windows).
func rcSQLSafeFor(facts rcFacts) (int64, string) {
	safe := rcSQLSafeMaxMB(facts.MemoryMB)
	var kept []string
	for _, u := range facts.Others {
		reserve, what := rcOtherReserveMB(u)
		safe -= reserve
		text := rcMB(reserve) + " for " + what
		if u.WorkingSetMB > 0 {
			text += " (it uses " + rcMB(u.WorkingSetMB) + " now)"
		}
		kept = append(kept, text)
	}
	n := int64(0)
	if facts.SQL != nil {
		for _, in := range facts.SQL.Instances {
			if !in.Clustered && (in.Service == nil || rcRunningService(in.Service)) {
				n++
			}
		}
	}
	if n > 1 {
		safe /= n
		kept = append(kept, fmt.Sprintf("the rest shared by the %d SQL Server instances", n))
	}
	safe = safe / 512 * 512
	if floor := rcSQLSafeMaxMB(facts.MemoryMB) / 4 / 512 * 512; safe < floor {
		safe = floor
	}
	if safe < 512 {
		safe = 512
	}
	if len(kept) == 0 {
		return safe, ""
	}
	return safe, " It leaves Windows its share and keeps " + strings.Join(kept, ", ") + "."
}

func rcMB(mb int64) string {
	if mb >= rcSQLUnlimited {
		return "no limit (SQL Server's default)"
	}
	if mb%1024 == 0 {
		return fmt.Sprintf("%d GB", mb/1024)
	}
	return fmt.Sprintf("%.1f GB", float64(mb)/1024)
}

// rcSQLMemoryCommand is what a sysadmin runs by hand.
func rcSQLMemoryCommand(mb int64) string {
	return fmt.Sprintf("EXEC sp_configure 'show advanced options', 1; RECONFIGURE; EXEC sp_configure 'max server memory (MB)', %d; RECONFIGURE;", mb)
}

// rcJudgeSQLMemory adds one check per running instance. records are the
// changes made earlier; sourceMB is the memory the VM had before the move (0
// when not known); othersPass says no other role check failed, the only time
// a restart in single-user mode is offered.
func rcJudgeSQLMemory(facts rcFacts, records []rcSQLMemory, sourceMB int64, othersPass bool) []rcCheck {
	if facts.SQL == nil || facts.MemoryMB <= 0 {
		return nil
	}
	safe, kept := rcSQLSafeFor(facts)
	var out []rcCheck
	for _, in := range facts.SQL.Instances {
		if in.Clustered || !rcRunningService(in.Service) && in.Service != nil {
			continue
		}
		if in.MaxMemoryMB == nil {
			if c, ok := rcSQLMemoryUnread(facts, in, safe, records, sourceMB, othersPass); ok {
				out = append(out, c)
			}
			continue
		}
		max := *in.MaxMemoryMB
		c := rcCheck{Role: rcRoleSQL, Name: in.Name + ": maximum memory", State: "pass", Expected: "at most " + rcMB(safe) + " of the VM's " + rcMB(facts.MemoryMB), Found: rcMB(max)}
		var record *rcSQLMemory
		for i := range records {
			if strings.EqualFold(records[i].Instance, in.Name) {
				record = &records[i]
			}
		}
		admin := in.Sysadmin != nil && *in.Sysadmin
		offer := func(to int64, label string) {
			if admin {
				c.Fix = &rcFix{Kind: "sqlmemory", Instance: in.Name, FromMB: max, ToMB: to, Label: label}
				return
			}
			c.Why += " The guest account is not a sysadmin in SQL Server. Sign in with SQL Server Management Studio as a sysadmin and run " + rcSQLMemoryCommand(to)
			if othersPass {
				mode := "lower"
				if to > max {
					mode = "restore"
				}
				c.Fix = &rcFix{Kind: "sqlmemory", Instance: in.Name, FromMB: max, ToMB: to, Label: label + " (restarts SQL Server)", Restart: true, Mode: mode}
				c.Why += ", or use " + c.Fix.Label + " before users come back."
			}
		}
		switch {
		case max >= rcSQLUnlimited:
			c.State = "warn"
			c.Found = "no limit set"
			c.Why = "SQL Server has no maximum memory set, so under load it takes nearly all of the VM's " + rcMB(facts.MemoryMB) + " and leaves Windows" + map[bool]string{true: " and the other services", false: ""}[len(facts.Others) > 0] + " short. Set it to " + rcMB(safe) + "." + kept
			offer(safe, "Set it to "+rcMB(safe))
		case max > safe:
			c.State = "warn"
			c.Why = "The limit is above what this VM can give SQL Server and still leave Windows" + map[bool]string{true: " and the other services", false: ""}[len(facts.Others) > 0] + " enough, so Windows may run short of memory under load. Set it to " + rcMB(safe) + "." + kept
			offer(safe, "Set it to "+rcMB(safe))
		case record != nil && max == record.NewMB && record.OldMB > max && safe-max >= 1024:
			to := record.OldMB
			if to > safe {
				to = safe
			}
			c.State = "warn"
			c.Expected = rcMB(to)
			c.Why = fmt.Sprintf("It was %s before the move and was lowered to %s to fit the smaller VM. The VM now has %s, so it can have %s again.", rcMB(record.OldMB), rcMB(record.NewMB), rcMB(facts.MemoryMB), rcMB(to))
			offer(to, "Put it back to "+rcMB(to))
		default:
			c.Why = "It fits the VM's memory."
			if record != nil {
				c.Why += fmt.Sprintf(" It was %s before the move; once the VM has more memory, run the role checks again to put it back.", rcMB(record.OldMB))
			}
		}
		out = append(out, c)
	}
	return out
}

// rcNoteSQLMemory records a change; the first value before any change is
// kept, so putting it back returns to the value before the move.
func rcNoteSQLMemory(records []rcSQLMemory, instance string, oldMB, newMB int64, at time.Time) []rcSQLMemory {
	for i := range records {
		if strings.EqualFold(records[i].Instance, instance) {
			if newMB >= records[i].OldMB {
				return append(records[:i:i], records[i+1:]...)
			}
			records[i].NewMB, records[i].SetAt = newMB, at
			return records
		}
	}
	return append(records, rcSQLMemory{Instance: instance, OldMB: oldMB, NewMB: newMB, SetAt: at})
}

// rcFindFix returns the fix a VM's latest checks offer for instance and
// value, or nil: the page can ask only for a change the checks offered.
func rcFindFix(status *rcStatus, instance string, toMB int64) *rcFix {
	if status == nil {
		return nil
	}
	for _, c := range status.Checks {
		if c.Fix != nil && c.Fix.Kind == "sqlmemory" && strings.EqualFold(c.Fix.Instance, instance) && c.Fix.ToMB == toMB {
			fix := *c.Fix
			return &fix
		}
	}
	return nil
}

// rcSQLMemoryUnread is the check of an instance whose maximum memory could
// not be read (no SQL Server login for the guest account). It is shown only
// when the VM has less memory than before the move, or a lowered value may be
// put back, because only then can the limit be a problem.
func rcSQLMemoryUnread(facts rcFacts, in rcSQLInstance, safe int64, records []rcSQLMemory, sourceMB int64, othersPass bool) (rcCheck, bool) {
	c := rcCheck{Role: rcRoleSQL, Name: in.Name + ": maximum memory", State: "warn", Found: "not read (no SQL Server login)"}
	var record *rcSQLMemory
	for i := range records {
		if strings.EqualFold(records[i].Instance, in.Name) {
			record = &records[i]
		}
	}
	mode, to, from := "", safe, int64(0)
	switch {
	case record != nil && record.OldMB > record.NewMB && safe-record.NewMB >= 1024:
		mode, from = "restore", record.NewMB
		if record.OldMB < to {
			to = record.OldMB
		}
		c.Expected = rcMB(to)
		c.Why = fmt.Sprintf("It was lowered from %s to %s to fit the smaller VM. The VM now has %s, so it can have %s again.", rcMB(record.OldMB), rcMB(record.NewMB), rcMB(facts.MemoryMB), rcMB(to))
	case sourceMB > facts.MemoryMB:
		mode = "lower"
		c.Expected = "at most " + rcMB(safe) + " of the VM's " + rcMB(facts.MemoryMB)
		c.Why = fmt.Sprintf("The VM had %s before the move and has %s now. The guest account has no SQL Server login, so whether SQL Server's limit is fixed above what fits could not be read.", rcMB(sourceMB), rcMB(facts.MemoryMB))
	default:
		return c, false
	}
	c.Why += " Sign in with SQL Server Management Studio as a sysadmin and run " + rcSQLMemoryCommand(to)
	label := "Set it to " + rcMB(to)
	if mode == "restore" {
		label = "Put it back to " + rcMB(to)
	}
	if othersPass {
		c.Fix = &rcFix{Kind: "sqlmemory", Instance: in.Name, FromMB: from, ToMB: to, Label: label + " (restarts SQL Server)", Restart: true, Mode: mode}
		c.Why += ", or use " + c.Fix.Label + " before users come back: SQL Server is restarted once in single-user mode open only to this application, the limit is changed only if it is higher, and SQL Server is restarted normally again."
	} else {
		c.Why += "."
	}
	return c, true
}

// rcOthersPass says no role check other than the maximum memory failed.
func rcOthersPass(checks []rcCheck) bool {
	for _, c := range checks {
		if c.State == "fail" {
			return false
		}
	}
	return len(checks) > 0
}
