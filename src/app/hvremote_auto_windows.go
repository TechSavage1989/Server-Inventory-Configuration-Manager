//go:build windows

package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var hvRemoteLastInit sync.Mutex

// hvRemoteLastStore is Settings\hvremote-last.json.
func (a *application) hvRemoteLastStore() *hvRemoteLast {
	hvRemoteLastInit.Lock()
	defer hvRemoteLastInit.Unlock()
	if a.hvRemoteLast == nil {
		a.hvRemoteLast = newHVRemoteLast(filepath.Join(a.update.settingsDir, "hvremote-last.json"))
	}
	return a.hvRemoteLast
}

// startHVRemoteConnect reads a Hyper-V host or cluster over PowerShell
// remoting in the background and keeps the connection (a.hvRemote) for
// Move VMs and migration plans. auto is "" for the operator's Connect, or
// the hvRemoteAutoChoice an automatic connection uses.
func (a *application) startHVRemoteConnect(host, user, password, auto string) (int, string) {
	if status, message := a.startVMwareAction("hvconnect"); status != 0 {
		return status, message
	}
	ctx, cancel := context.WithCancel(context.Background())
	idle := a.vmwareIdleStatus()
	key := vcRememberKey(host)
	a.mu.Lock()
	a.vmware.cancel = cancel
	a.vmware.status = "hvconnecting"
	a.vmware.message = "Connecting to Hyper-V host " + host + "."
	if a.hvAuto == nil {
		a.hvAuto = map[string]hvAutoTry{}
	}
	if auto != "" {
		a.hvAuto[key] = hvAutoTry{At: time.Now(), Choice: auto, User: user, Running: true}
	} else {
		delete(a.hvAuto, key)
	}
	a.mu.Unlock()
	switch {
	case auto == hvAutoCurrent:
		a.vmwareLog("Connecting to Hyper-V host %s again with this computer's Windows sign-in, so the migration plans that run against it can copy.", host)
	case auto != "":
		a.vmwareLog("Connecting to Hyper-V host %s again with the remembered account %s, so the migration plans that run against it can copy.", host, user)
	default:
		a.vmwareLog("Connecting to Hyper-V host %s through PowerShell remoting.", host)
	}
	go func() {
		defer cancel()
		info, err := a.hvRemoteRead(ctx, host, user, password)
		a.mu.Lock()
		if err == nil {
			a.hvRemote.host, a.hvRemote.user, a.hvRemote.password, a.hvRemote.info = host, user, password, info
			a.hvRemote.message, a.hvRemote.failed = "Connected to "+info.Computer+".", false
			delete(a.hvAuto, key)
		} else {
			if errors.Is(err, context.Canceled) {
				err = errors.New("Stopped. Nothing was read.")
			}
			a.hvRemote.message, a.hvRemote.failed = err.Error(), true
			if auto != "" {
				a.hvAuto[key] = hvAutoTry{At: time.Now(), Choice: auto, User: user, Failed: err.Error()}
			}
		}
		a.hvRemote.serial++
		a.mu.Unlock()
		if err != nil {
			if auto == hvAutoRemembered && hvRemoteRefused(err.Error()) {
				a.vcRememberStore().Forget(hvRememberKey(host), "The remembered account "+user+" for Hyper-V host "+host+" was refused, so it was forgotten. Connect again.")
			}
			password = ""
			a.vmwareLog("%s", err.Error())
			a.finishVMwareAction(idle, "Connecting to Hyper-V host "+host+" failed: "+err.Error())
			return
		}
		if noteErr := a.hvRemoteLastStore().Note(host, user); noteErr != nil {
			a.vmwareLog("The account used for %s could not be noted: %s", host, noteErr.Error())
		}
		if store := a.vcRememberStore(); user != "" && store.Enabled() {
			if rememberErr := store.Remember(hvRememberKey(host), user, password, "", time.Now()); rememberErr != nil {
				a.vmwareLog("The account for %s could not be remembered: %s", host, rememberErr.Error())
			}
		}
		password = ""
		where := info.Computer
		if info.Cluster != "" {
			where += " in failover cluster " + info.Cluster
		}
		message := "Connected to Hyper-V host " + where + ". " + info.Support
		a.vmwareLog("%s", message)
		a.finishVMwareAction(idle, message)
		if runner := a.plansRunner(); runner != nil {
			go runner.Sweep()
		}
	}()
	return 0, ""
}

// hvRemoteRefused says whether a remoting error means the account was
// refused (and not that the host could not be reached).
func hvRemoteRefused(message string) bool {
	m := strings.ToLower(message)
	return strings.Contains(m, "access is denied") || strings.Contains(m, "user name or password is incorrect") || strings.Contains(m, "logon failure")
}

// plansRunner is the migration plans' runner, or nil before it starts.
func (a *application) plansRunner() *mbRunner {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.plans.runner
}

// connectPlanHostAgain connects a waiting plan's Hyper-V host again by
// itself, unless the operator holds a connection to another host, another
// VMware step runs, or the last connection used a typed account that is not
// remembered. force (Sync now, Retry) ignores the wait after a failure.
func (a *application) connectPlanHostAgain(host string, force bool) {
	host = strings.TrimSpace(host)
	if host == "" {
		return
	}
	key := vcRememberKey(host)
	now := time.Now()
	a.mu.Lock()
	busy := a.vmware.action != "" || a.closing || a.installing
	held := a.hvRemote.info != nil
	last := a.hvAuto[key]
	a.mu.Unlock()
	if busy || held || !hvAutoDue(last, now, force) {
		return
	}
	store := a.vcRememberStore()
	lastUser, recorded := a.hvRemoteLastStore().User(host)
	choice := hvRemoteAutoChoice(store.Has(hvRememberKey(host)), lastUser, recorded)
	user, password := "", ""
	switch choice {
	case "":
		return
	case hvAutoRemembered:
		var ok bool
		if user, password, _, ok = store.Get(hvRememberKey(host)); !ok {
			store.Forget(hvRememberKey(host), "The remembered account for Hyper-V host "+host+" could not be read on this computer, so it was forgotten. Connect again.")
			return
		}
	}
	a.startHVRemoteConnect(host, user, password, choice)
}

// notePlanHostWaiting adds a host to the hosts plans wait for at once
// (Sync now), before the next 20-second refresh.
func (a *application) notePlanHostWaiting(host string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, h := range a.hvWaitHosts {
		if strings.EqualFold(h, host) {
			return
		}
	}
	a.hvWaitHosts = append(a.hvWaitHosts, host)
}

// connectWaitingPlanHosts connects the Hyper-V host of every remote plan
// that waits for it (runVCAutoSignIn calls it every 20 seconds).
func (a *application) connectWaitingPlanHosts() {
	runner := a.plansRunner()
	if runner == nil {
		return
	}
	hosts := runner.WaitingRemoteHosts()
	a.mu.Lock()
	a.hvWaitHosts = hosts
	a.mu.Unlock()
	for _, host := range hosts {
		a.connectPlanHostAgain(host, false)
	}
}

// hvWaitViewsLocked lists the hosts plans wait for. Caller holds a.mu.
func (a *application) hvWaitViewsLocked() []hvWaitView {
	list := []hvWaitView{}
	for _, host := range a.hvWaitHosts {
		if a.hvRemote.info != nil && strings.EqualFold(a.hvRemote.host, host) {
			continue
		}
		last := a.hvAuto[vcRememberKey(host)]
		user, _ := a.hvRemoteLastStore().User(host)
		if last.User != "" {
			user = last.User
		}
		list = append(list, hvWaitView{Host: host, Text: a.hvRemoteWaitLocked(host), Connecting: last.Running, User: user})
	}
	return list
}

// hvRemoteWaitLocked says why a remote plan waits for its host. Caller
// holds a.mu.
func (a *application) hvRemoteWaitLocked(host string) string {
	lastUser, recorded := a.hvRemoteLastStore().User(host)
	last := a.hvAuto[vcRememberKey(host)]
	if last.At.IsZero() {
		// Not tried yet: say what the next try (within 20 seconds) uses.
		store := a.vcRememberStore()
		switch hvRemoteAutoChoice(store.Has(hvRememberKey(host)), lastUser, recorded) {
		case hvAutoRemembered:
			user, _, _, _ := store.Get(hvRememberKey(host))
			last = hvAutoTry{Running: true, User: user}
		case hvAutoCurrent:
			last = hvAutoTry{Running: true}
		}
	}
	return hvRemoteWaitText(host, last, lastUser)
}
