package main

import (
	"testing"
	"time"
)

func TestCheckNowEndsAWaitAtOnce(t *testing.T) {
	var w waitKicks
	key := waitKickKey("fixup", " DC01 ")
	if w.Kick(key) {
		t.Fatal("kicked with nothing waiting")
	}
	done := make(chan bool)
	go func() { done <- w.Wait(key, time.Minute) }()
	deadline := time.Now().Add(2 * time.Second)
	for !w.Waiting(waitKickKey("fixup", "dc01")) {
		if time.Now().After(deadline) {
			t.Fatal("never waited")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !w.Kick(waitKickKey("fixup", "dc01")) {
		t.Fatal("not kicked")
	}
	select {
	case kicked := <-done:
		if !kicked {
			t.Fatal("the wait says it timed out")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the wait did not end")
	}
	if w.Wait(key, 10*time.Millisecond) {
		t.Fatal("a timed wait says it was kicked")
	}
	if checkNowText("DC01", true, guestOfflineVia) == checkNowText("DC01", false, "PowerShell Direct") {
		t.Fatal("same text")
	}
}
