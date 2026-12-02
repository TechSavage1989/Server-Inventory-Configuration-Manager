package main

// Dry run (AGENTS.md rule 122): before New migration starts a plan, it
// estimates how long the first copies, the syncs and each cutover take,
// how much data crosses the network, and whether the copy folder and the
// source datastores have the room, without reading or moving any data. It
// uses what this computer measured on earlier plan rounds (read speed, and
// each VM's own changes when it was synced before) and says which figures
// are assumptions. Untagged so it is tested everywhere; the Windows side
// fills the free space of the copy folder.

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const (
	// drAssumedRate is the read speed of one VM copy when nothing was
	// measured yet: about a 1 Gbit/s path less overhead.
	drAssumedRate = 100 * 1000 * 1000
	// drAssumedChangePerDay is the share of a VM's used data that changes
	// in a day when no sync of it was measured yet.
	drAssumedChangePerDay = 0.03
	// drVerifyRate is how fast the final round reads the copy back to
	// verify it on the destination's own disks.
	drVerifyRate  = 300 * 1000 * 1000
	drShutdown    = 2 * time.Minute
	drCreate      = time.Minute
	drFixUp       = 5 * time.Minute
	drMinMeasured = 1 << 30
)

type drInput struct {
	Server      string             `json:"server"`
	VMIDs       []string           `json:"vmIds"`
	Methods     map[string]string  `json:"methods,omitempty"`
	SyncMinutes int                `json:"syncMinutes"`
	Concurrency int                `json:"concurrency"`
	Throttle    vmThrottleSchedule `json:"throttle"`
	CopyRoot    string             `json:"copyRoot"`
	RemoteHost  string             `json:"remoteHost,omitempty"`
	Node        string             `json:"node,omitempty"`
	FixUp       bool               `json:"fixUp"`
}

type drVM struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Method       string `json:"method,omitempty"`
	UsedBytes    int64  `json:"usedBytes"`
	ChangePerDay int64  `json:"changePerDay"`
	// ChangeMeasured is true when ChangePerDay comes from an earlier sync.
	ChangeMeasured bool   `json:"changeMeasured"`
	SeedSeconds    int64  `json:"seedSeconds"`
	SyncBytes      int64  `json:"syncBytes"`
	SyncSeconds    int64  `json:"syncSeconds"`
	CutoverSeconds int64  `json:"cutoverSeconds"`
	CopyNeed       int64  `json:"copyNeed"`
	Note           string `json:"note,omitempty"`
}

type drDatastore struct {
	Name    string `json:"name"`
	Free    int64  `json:"free"`
	Growth  int64  `json:"growth"`
	Reserve int64  `json:"reserve"`
	OK      bool   `json:"ok"`
}

type drResult struct {
	VMs []drVM `json:"vms"`
	// Rate is one copy's read speed in bytes a second; RateMeasured says it
	// was measured on this computer's earlier rounds (RateFrom how many).
	Rate         float64 `json:"rate"`
	RateMeasured bool    `json:"rateMeasured"`
	RateFrom     int     `json:"rateFrom"`
	// LimitMbps is the bandwidth limit that applies (0 none).
	LimitMbps   int   `json:"limitMbps"`
	Concurrency int   `json:"concurrency"`
	SeedBytes   int64 `json:"seedBytes"`
	SeedSeconds int64 `json:"seedSeconds"`
	// SyncBytesPerDay and SyncMbps are the syncs' data once every VM is in
	// sync, and its average rate.
	SyncBytesPerDay int64   `json:"syncBytesPerDay"`
	SyncMbps        float64 `json:"syncMbps"`
	// LongestCutover is the longest single VM's estimated downtime.
	LongestCutover int64         `json:"longestCutover"`
	CopyFolder     string        `json:"copyFolder"`
	CopyNeed       int64         `json:"copyNeed"`
	CopyFree       int64         `json:"copyFree"` // -1 not known
	CopyOK         bool          `json:"copyOk"`
	Datastores     []drDatastore `json:"datastores"`
	Assumptions    []string      `json:"assumptions"`
	Warnings       []string      `json:"warnings"`
}

// drHistory is what earlier plan rounds measured.
type drHistory struct {
	rates  []float64
	change map[string]int64 // VM ID: bytes a day
}

// drHistoryFrom reads the plans' last rounds: a round that read at least a
// GiB in over a minute gives a read speed, and a seeded VM's last sync
// gives its changes a day.
func drHistoryFrom(plans []*mbPlan) drHistory {
	h := drHistory{change: map[string]int64{}}
	for _, plan := range plans {
		for _, vm := range plan.VMs {
			minutes := mbSettingsFor(plan.Settings, vm).SyncMinutes
			if minutes <= 0 {
				minutes = 60
			}
			if vm.LastSeconds >= 60 && vm.LastRead >= drMinMeasured {
				h.rates = append(h.rates, float64(vm.LastRead)/float64(vm.LastSeconds))
			}
			if vm.Seeded && vm.Rounds > 1 && !strings.HasPrefix(vm.LastMode, "cutover") && vm.LastRead > 0 {
				h.change[strings.ToLower(vm.ID)] = vm.LastRead * int64(1440/minutes)
			}
		}
	}
	return h
}

func drMedian(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	middle := len(sorted) / 2
	if len(sorted)%2 == 0 {
		return (sorted[middle-1] + sorted[middle]) / 2
	}
	return sorted[middle]
}

// drLimitMbps is the strictest limit that applies to agentless copies: the
// plan's and this computer's, business hours included (a seed may run in
// them).
func drLimitMbps(schedules ...vmThrottleSchedule) int {
	limit := 0
	for _, s := range schedules {
		for _, mbps := range []int{s.LimitMbps, s.BusinessMbps} {
			if mbps > 0 && (limit == 0 || mbps < limit) {
				limit = mbps
			}
		}
	}
	return limit
}

func drSeconds(bytes int64, rate float64) int64 {
	if bytes <= 0 || rate <= 0 {
		return 0
	}
	return int64(math.Ceil(float64(bytes) / rate))
}

// drEstimate works the dry run out. copyFree is the copy folder's free
// space (-1 when it could not be read); global is this computer's
// bandwidth limit and pg its production guard settings.
func drEstimate(in drInput, inventory *vmInventory, history drHistory, copyFree int64, global vmThrottleSchedule, pg pgSettings) (drResult, error) {
	r := drResult{VMs: []drVM{}, Datastores: []drDatastore{}, Assumptions: []string{}, Warnings: []string{}, CopyFree: copyFree, CopyFolder: in.CopyRoot}
	if inventory == nil {
		return r, fmt.Errorf("read the server these VMs are on in Discovery first")
	}
	if len(in.VMIDs) == 0 {
		return r, fmt.Errorf("choose the VMs first")
	}
	syncMinutes := in.SyncMinutes
	if syncMinutes <= 0 {
		syncMinutes = 60
	}
	r.Concurrency = in.Concurrency
	if r.Concurrency <= 0 {
		r.Concurrency = 2
	}
	r.Rate = drMedian(history.rates)
	r.RateMeasured, r.RateFrom = r.Rate > 0, len(history.rates)
	if !r.RateMeasured {
		r.Rate = drAssumedRate
		r.Assumptions = append(r.Assumptions, "No copy was measured on this computer yet, so one copy is taken to read about 100 MB a second (a 1 Gbit/s path). The first sync of the plan measures it.")
	}
	r.LimitMbps = drLimitMbps(in.Throttle, global)
	lane := r.Rate
	if r.LimitMbps > 0 {
		if capped := float64(r.LimitMbps) * 1000 * 1000 / 8 / float64(r.Concurrency); capped < lane {
			lane = capped
		}
		r.Assumptions = append(r.Assumptions, fmt.Sprintf("Copies are limited to %d Mbps in all, shared by %d at once.", r.LimitMbps, r.Concurrency))
	}
	byID := map[string]*vmMachine{}
	for index := range inventory.VMs {
		byID[strings.ToLower(inventory.VMs[index].ID)] = &inventory.VMs[index]
	}
	datastores := map[string]*vmDatastore{}
	for index := range inventory.Datastores {
		d := &inventory.Datastores[index]
		datastores[strings.ToLower(d.Datacenter+"\x00"+d.Name)] = d
	}
	growth := map[string][]int64{}
	assumedChange := false
	lanes := make([]int64, r.Concurrency)
	vms := []drVM{}
	for _, id := range in.VMIDs {
		m := byID[strings.ToLower(id)]
		if m == nil {
			r.Warnings = append(r.Warnings, id+" was not found in the server shown in Discovery.")
			continue
		}
		vm := drVM{ID: m.ID, Name: m.Name, Method: in.Methods[m.ID], UsedBytes: m.UsedBytes}
		if vm.UsedBytes <= 0 {
			vm.UsedBytes = m.ProvisionedBytes
			vm.Note = "Its used size is not known, so its full size is counted."
		}
		if change, ok := history.change[strings.ToLower(m.ID)]; ok {
			vm.ChangePerDay, vm.ChangeMeasured = change, true
		} else {
			vm.ChangePerDay = int64(float64(vm.UsedBytes) * drAssumedChangePerDay)
			assumedChange = true
		}
		vm.CopyNeed = int64(float64(vm.UsedBytes)*1.05) + 1<<30
		final := vm.ChangePerDay * int64(syncMinutes) / 1440
		if vm.Method == mbMethodOffline {
			final = vm.UsedBytes
		} else {
			vm.SeedSeconds = drSeconds(vm.UsedBytes, lane)
			vm.SyncBytes = vm.ChangePerDay * int64(syncMinutes) / 1440
			vm.SyncSeconds = drSeconds(vm.SyncBytes, lane)
			r.SeedBytes += vm.UsedBytes
			r.SyncBytesPerDay += vm.ChangePerDay
		}
		downtime := drShutdown + drCreate + time.Duration(drSeconds(final, r.Rate)+drSeconds(vm.UsedBytes, drVerifyRate))*time.Second
		if in.FixUp {
			downtime += drFixUp
		}
		vm.CutoverSeconds = int64(downtime / time.Second)
		if vm.CutoverSeconds > r.LongestCutover {
			r.LongestCutover = vm.CutoverSeconds
		}
		r.CopyNeed += vm.CopyNeed
		// The snapshot each live round takes grows on the VM's datastores.
		if m.Source != vmSourceHyperV && vm.Method != mbMethodOffline {
			per := map[string]int64{}
			for _, disk := range m.Disks {
				per[strings.ToLower(m.Datacenter+"\x00"+disk.Datastore)] += disk.CapacityBytes
			}
			for key, bytes := range per {
				capacity := int64(0)
				if d := datastores[key]; d != nil {
					capacity = d.CapacityBytes
				}
				growth[key] = append(growth[key], pg.Growth(bytes, capacity))
			}
		}
		vms = append(vms, vm)
	}
	// The first copies, largest first, on as many lanes as run at once.
	sort.SliceStable(vms, func(i, j int) bool { return vms[i].SeedSeconds > vms[j].SeedSeconds })
	for _, vm := range vms {
		least := 0
		for index := range lanes {
			if lanes[index] < lanes[least] {
				least = index
			}
		}
		lanes[least] += vm.SeedSeconds
	}
	for _, total := range lanes {
		if total > r.SeedSeconds {
			r.SeedSeconds = total
		}
	}
	sort.SliceStable(vms, func(i, j int) bool { return strings.ToLower(vms[i].Name) < strings.ToLower(vms[j].Name) })
	r.VMs = vms
	r.SyncMbps = float64(r.SyncBytesPerDay) * 8 / 86400 / 1000 / 1000
	if assumedChange {
		r.Assumptions = append(r.Assumptions, "VMs not synced before are taken to change 3% of their used data a day; each one's first syncs replace that with what changed.")
	}
	r.Assumptions = append(r.Assumptions, fmt.Sprintf("A cutover counts %s to shut the guest down, the changes since the last sync, reading the copy back to verify it at about 300 MB a second and %s to create the VM", drShutdown, drCreate)+map[bool]string{true: ", plus about 5 minutes for the fix-up.", false: "."}[in.FixUp])
	switch {
	case copyFree < 0:
		r.CopyOK = true
		r.Assumptions = append(r.Assumptions, "The copy folder's free space could not be read from here; the first copy of each VM still checks it before it starts.")
	case copyFree < r.CopyNeed:
		r.Warnings = append(r.Warnings, fmt.Sprintf("The copy folder has %s free and the copies need about %s (used data plus 5%% and 1 GB each). Free space or choose another folder before starting.", vmFormatBytes(copyFree), vmFormatBytes(r.CopyNeed)))
	default:
		r.CopyOK = true
	}
	keys := make([]string, 0, len(growth))
	for key := range growth {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		d := datastores[key]
		if d == nil {
			continue
		}
		// Only the copies running together hold snapshots at once: the
		// largest of as many as may run on this datastore together.
		list := growth[key]
		sort.Slice(list, func(i, j int) bool { return list[i] > list[j] })
		together := r.Concurrency
		if pg.MaxPerDatastore > 0 && pg.MaxPerDatastore < together {
			together = pg.MaxPerDatastore
		}
		g := int64(0)
		for index := 0; index < len(list) && index < together; index++ {
			g += list[index]
		}
		item := drDatastore{Name: d.Name, Free: d.FreeBytes, Growth: g, Reserve: pg.Reserve(d.CapacityBytes)}
		item.OK = d.FreeBytes-g >= item.Reserve
		if !item.OK {
			r.Warnings = append(r.Warnings, fmt.Sprintf("The datastore %s has %s free; copy snapshots may grow about %s there while %s must stay free, so the production guard holds rounds until it has room.", d.Name, vmFormatBytes(d.FreeBytes), vmFormatBytes(g), vmFormatBytes(item.Reserve)))
		}
		r.Datastores = append(r.Datastores, item)
	}
	return r, nil
}

// dryHistory is what this computer's plans measured.
func (r *mbRunner) dryHistory() drHistory {
	r.mu.Lock()
	defer r.mu.Unlock()
	return drHistoryFrom(r.plans)
}
