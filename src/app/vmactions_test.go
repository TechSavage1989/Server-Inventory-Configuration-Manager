package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRecentActionsAreKeptPerVMNewestFirst(t *testing.T) {
	logs := newVMLogFiles(t.TempDir())
	base := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	logs.Act(vmAction{At: base, VM: "APP01", Action: "Sync now", By: `CONTOSO\admin`, Result: vmActionStarted, Where: "Wave 1"})
	logs.Act(vmAction{At: base.Add(time.Minute), VM: "APP010", Action: "Sync now", By: "x", Result: vmActionDone})
	logs.Act(vmAction{At: base.Add(2 * time.Minute), VM: "app01", Action: "Cutover", By: "Migration plan", Result: vmActionFailed, Text: "Cutover failed: connect with password: Hunter2 " + strings.Repeat("x", 400)})
	logs.Act(vmAction{VM: "", Action: "Sync now"})
	got := logs.Actions("APP01", 10)
	if len(got) != 2 || got[0].Action != "Cutover" || got[1].Action != "Sync now" || got[1].Where != "Wave 1" {
		t.Fatalf("actions %+v", got)
	}
	if strings.Contains(got[0].Text, "Hunter2") || len([]rune(got[0].Text)) > vmActionTextMax {
		t.Fatalf("text not cleaned: %q", got[0].Text)
	}
	if n := len(logs.Actions("APP01", 1)); n != 1 {
		t.Fatalf("limit %d", n)
	}
	// Rotation keeps the older file readable.
	big := strings.Repeat("y", 250)
	for i := 0; i < vmActionRotateBytes/300+10; i++ {
		logs.Act(vmAction{VM: "FILL", Action: "Sync now", Text: big})
	}
	if _, err := os.Stat(filepath.Join(logs.root, "actions.1.jsonl")); err != nil {
		t.Fatal("not rotated")
	}
	if len(logs.Actions("APP01", 10)) != 2 {
		t.Fatal("rotation lost the older actions")
	}
	if vmPlanActionName("cutover", "2026-12-01T22:00:00Z") != "Schedule cutover" || vmPlanActionName("cutover", "now") != "Cut over now" || vmPlanActionName("findTest", "") != "" {
		t.Fatal("action names")
	}
}

func TestFixupBoardReportsEachFinishedFixupOnce(t *testing.T) {
	var ended []string
	b := &guestFixBoard{}
	b.OnEnded(func(f guestFixStatus) { ended = append(ended, f.VM+":"+f.State) })
	b.Set(guestFixStatus{VM: "APP01", State: guestFixWaiting})
	b.Update("APP01", guestFixRunning, "running")
	b.Update("APP01", guestFixDone, "done")
	b.Update("APP01", guestFixDone, "still done")
	b.Set(guestFixStatus{VM: "DB01", State: guestFixFailed})
	if strings.Join(ended, ",") != "APP01:done,DB01:failed" {
		t.Fatalf("ended %v", ended)
	}
}
