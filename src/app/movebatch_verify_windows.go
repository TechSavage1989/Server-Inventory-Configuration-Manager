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

// Verify copy for a migration plan's VM (movebatch_verify.go): the copies
// are read where they are, on this host or through the remote node's
// administrative share with the connected account, and the report is
// written to <output folder>\Verification\<plan>. Nothing is changed.

var planVerifyStops = struct {
	sync.Mutex
	cancels map[string]context.CancelFunc
}{cancels: map[string]context.CancelFunc{}}

func (a *application) startPlanVerify(runner *mbRunner, id, vmID string) error {
	job, err := runner.BeginVerify(id, vmID)
	if err != nil {
		return err
	}
	targets := []vmVerifyTarget{}
	var user, password, node string
	if job.Remote {
		plans, _, _ := runner.View()
		host := ""
		for _, p := range plans {
			if p.ID == id {
				host = p.Settings.RemoteHost
			}
		}
		a.mu.Lock()
		hv := a.hvRemote
		a.mu.Unlock()
		if hv.info == nil || !strings.EqualFold(hv.host, host) {
			err = errors.New("connect to the Hyper-V host " + host + " first; the copies are read through its administrative share")
		} else if node, err = hvRemoteNodeFor(hv.info, job.Node); err == nil {
			user, password = hv.user, hv.password
			for _, disk := range job.Disks {
				admin, pathErr := hvRemoteAdminPath(node, disk)
				if pathErr != nil {
					err = pathErr
					break
				}
				targets = append(targets, vmVerifyTarget{Path: admin, Label: disk + " on " + node})
			}
		}
	} else {
		for _, disk := range job.Disks {
			targets = append(targets, vmVerifyTarget{Path: disk, Label: disk})
		}
	}
	if err != nil {
		runner.EndVerify(id, vmID, vmVerifyReport{}, "", err)
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	key := id + "|" + vmID
	planVerifyStops.Lock()
	planVerifyStops.cancels[key] = cancel
	planVerifyStops.Unlock()
	go func() {
		defer func() {
			planVerifyStops.Lock()
			delete(planVerifyStops.cancels, key)
			planVerifyStops.Unlock()
			cancel()
		}()
		where := "this computer"
		if job.Remote {
			where = node
			closeIPC, err := replConnectIPCShared(node, user, password)
			if err != nil {
				runner.EndVerify(id, vmID, vmVerifyReport{}, "", errors.New("the copies on "+node+" could not be reached: "+err.Error()))
				return
			}
			defer closeIPC()
		}
		report := vmVerifyReport{Title: "Copy verification: " + job.VMName, Subject: job.VMName, Plan: job.PlanName, Where: "copies on " + where, Version: appVersion}
		last, lastAt := -1, time.Time{}
		vmVerifyCopies(ctx, &report, targets, func(done, total int64) {
			if total <= 0 {
				return
			}
			if percent := int(done * 100 / total); percent != last || time.Since(lastAt) >= time.Second {
				last, lastAt = percent, time.Now()
				runner.VerifyProgress(id, vmID, done, total)
			}
		})
		a.mu.Lock()
		root := a.defaultOutputRoot
		a.mu.Unlock()
		if strings.TrimSpace(root) == "" {
			root = defaultOutputRoot()
		}
		path, err := vmWriteVerifyReport(filepath.Join(root, "Verification", vmVerifyFileName(job.PlanName)), report)
		if err != nil {
			runner.EndVerify(id, vmID, report, "", errors.New("the copy was read but the report could not be written: "+err.Error()))
			return
		}
		runner.EndVerify(id, vmID, report, path, nil)
	}()
	return nil
}

// stopPlanVerify stops a running verification; the report says it stopped.
func stopPlanVerify(id, vmID string) bool {
	planVerifyStops.Lock()
	defer planVerifyStops.Unlock()
	if cancel := planVerifyStops.cancels[id+"|"+vmID]; cancel != nil {
		cancel()
		return true
	}
	return false
}
