package main

import (
	"strings"
	"sync"
	"time"
)

// Check now (2026-12-01, owner: "how long is this supposed to take. the vm
// has been up for like 4 minutes", "i'd like a manual recheck or refresh
// option"). Every loop that waits and asks again on a timer sleeps through
// waitKicks.Wait, so a Check now button can end that sleep and the loop asks
// at once. Kick never starts anything new: when nothing waits under that
// key it answers false and the page says when the next try is.
type waitKicks struct {
	mu      sync.Mutex
	waiting map[string]chan struct{}
}

func waitKickKey(kind, name string) string {
	return kind + ":" + strings.ToLower(strings.TrimSpace(name))
}

// Wait sleeps for d, or until Kick(key). It answers true when kicked.
func (w *waitKicks) Wait(key string, d time.Duration) bool {
	if w == nil {
		time.Sleep(d)
		return false
	}
	ch := make(chan struct{})
	w.mu.Lock()
	if w.waiting == nil {
		w.waiting = map[string]chan struct{}{}
	}
	w.waiting[key] = ch
	w.mu.Unlock()
	timer := time.NewTimer(d)
	defer timer.Stop()
	kicked := false
	select {
	case <-ch:
		kicked = true
	case <-timer.C:
	}
	w.mu.Lock()
	if w.waiting[key] == ch {
		delete(w.waiting, key)
	}
	w.mu.Unlock()
	return kicked
}

// Kick ends the wait under key and answers whether a loop was waiting.
func (w *waitKicks) Kick(key string) bool {
	if w == nil {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	ch, ok := w.waiting[key]
	if !ok {
		return false
	}
	delete(w.waiting, key)
	close(ch)
	return true
}

// Waiting says whether a loop waits under key now.
func (w *waitKicks) Waiting(key string) bool {
	if w == nil {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	_, ok := w.waiting[key]
	return ok
}

// checkNowText is what Check now says for a fix-up that waits. A loop that
// was between tries asks at once; otherwise it is asking right now
// (PowerShell Direct and SSH try again by themselves every few seconds).
func checkNowText(name string, asked bool, via string) string {
	if asked {
		return "Asking " + name + " now. Its answer shows here in a few seconds."
	}
	if strings.Contains(strings.ToLower(via), "powershell direct") {
		return name + " is being asked right now, and again every 15 seconds. Its answer shows here."
	}
	return name + " is being asked right now. Its answer shows here in a few seconds."
}
