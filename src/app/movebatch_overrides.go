package main

import (
	"fmt"
	"strings"
)

// Per-VM settings (AGENTS rule 150). A migration plan's settings apply to
// every VM of the plan; a VM can override some of them for itself, for
// example a VM whose cutover only works without the old VM's hardware
// identity while the rest of the plan keeps it. A nil field follows the
// plan. Only the copy of the plan a VM's own step works on carries the
// override (mbPlanFor), so the plan itself never changes.
type mbOverrides struct {
	SyncMinutes      *int    `json:"syncMinutes,omitempty"`
	Quiesce          *bool   `json:"quiesce,omitempty"`
	EjectMedia       *bool   `json:"ejectMedia,omitempty"`
	KeepMAC          *bool   `json:"keepMac,omitempty"`
	NewIdentity      *bool   `json:"newIdentity,omitempty"`
	KeepTimeSync     *bool   `json:"keepTimeSync,omitempty"`
	StartVMs         *bool   `json:"startVms,omitempty"`
	Cluster          *bool   `json:"cluster,omitempty"`
	FixUp            *bool   `json:"fixUp,omitempty"`
	FixUpOffline     *bool   `json:"fixUpOffline,omitempty"`
	DisconnectSource *bool   `json:"disconnectSource,omitempty"`
	KeepSourceName   *bool   `json:"keepSourceName,omitempty"`
	TestSwitch       *string `json:"testSwitch,omitempty"`
}

// mbOverrideKeys names each override as the page and the API do, in the
// order the details pane lists them.
var mbOverrideKeys = []string{"syncMinutes", "quiesce", "ejectMedia", "keepMac", "newIdentity", "keepTimeSync", "startVms", "cluster", "fixUp", "fixUpOffline", "disconnectSource", "keepSourceName", "testSwitch"}

// mbOverrideLabels are the plain names the page and the log use.
var mbOverrideLabels = map[string]string{
	"syncMinutes":      "sync interval",
	"quiesce":          "application-consistent copies",
	"ejectMedia":       "CD/DVD eject",
	"keepMac":          "MAC addresses",
	"newIdentity":      "hardware identity",
	"keepTimeSync":     "time sync for domain controllers",
	"startVms":         "start after cutover",
	"cluster":          "high availability",
	"fixUp":            "fix-up",
	"fixUpOffline":     "fix-up without an account",
	"disconnectSource": "old VM's adapters",
	"keepSourceName":   "old VM's name",
	"testSwitch":       "test VM network",
}

// Empty reports whether nothing is overridden.
func (o *mbOverrides) Empty() bool {
	return o == nil || len(o.Keys()) == 0
}

// Keys lists the overridden settings in mbOverrideKeys order.
func (o *mbOverrides) Keys() []string {
	if o == nil {
		return nil
	}
	set := map[string]bool{
		"syncMinutes": o.SyncMinutes != nil, "quiesce": o.Quiesce != nil, "ejectMedia": o.EjectMedia != nil,
		"keepMac": o.KeepMAC != nil, "newIdentity": o.NewIdentity != nil, "keepTimeSync": o.KeepTimeSync != nil,
		"startVms": o.StartVMs != nil, "cluster": o.Cluster != nil, "fixUp": o.FixUp != nil,
		"fixUpOffline": o.FixUpOffline != nil, "disconnectSource": o.DisconnectSource != nil,
		"keepSourceName": o.KeepSourceName != nil, "testSwitch": o.TestSwitch != nil,
	}
	keys := []string{}
	for _, key := range mbOverrideKeys {
		if set[key] {
			keys = append(keys, key)
		}
	}
	return keys
}

// mbSettingsFor returns the plan's settings as one VM sees them.
func mbSettingsFor(s mbSettings, vm *mbVM) mbSettings {
	if vm == nil || vm.Overrides == nil {
		return s
	}
	o := vm.Overrides
	pick := func(dst *bool, v *bool) {
		if v != nil {
			*dst = *v
		}
	}
	if o.SyncMinutes != nil {
		s.SyncMinutes = *o.SyncMinutes
	}
	pick(&s.Quiesce, o.Quiesce)
	pick(&s.EjectMedia, o.EjectMedia)
	pick(&s.KeepMAC, o.KeepMAC)
	pick(&s.NewIdentity, o.NewIdentity)
	pick(&s.KeepTimeSync, o.KeepTimeSync)
	pick(&s.StartVMs, o.StartVMs)
	pick(&s.Cluster, o.Cluster)
	pick(&s.FixUp, o.FixUp)
	pick(&s.FixUpOffline, o.FixUpOffline)
	pick(&s.DisconnectSource, o.DisconnectSource)
	pick(&s.KeepSourceName, o.KeepSourceName)
	if o.TestSwitch != nil {
		s.TestSwitch = *o.TestSwitch
	}
	return s
}

// mbPlanFor returns a copy of the plan with the VM's own settings; the
// plan's VMs, waves and cutover actions are shared, not copied.
func mbPlanFor(plan *mbPlan, vm *mbVM) mbPlan {
	p := *plan
	p.Settings = mbSettingsFor(plan.Settings, vm)
	return p
}

// mbCheckOverrides cleans what the page sent: values equal to the plan's
// are dropped (the VM follows the plan again), the sync interval keeps the
// plan's limits and a test switch is trimmed.
func mbCheckOverrides(plan mbSettings, o mbOverrides) (*mbOverrides, error) {
	if o.SyncMinutes != nil {
		m := *o.SyncMinutes
		if m < mbMinSyncMinutes || m > 1440 {
			return nil, fmt.Errorf("sync every %d to 1440 minutes", mbMinSyncMinutes)
		}
		if m == plan.SyncMinutes {
			o.SyncMinutes = nil
		}
	}
	if o.TestSwitch != nil {
		t := strings.TrimSpace(*o.TestSwitch)
		if t == plan.TestSwitch {
			o.TestSwitch = nil
		} else {
			o.TestSwitch = &t
		}
	}
	same := func(p **bool, v bool) {
		if *p != nil && **p == v {
			*p = nil
		}
	}
	same(&o.Quiesce, plan.Quiesce)
	same(&o.EjectMedia, plan.EjectMedia)
	same(&o.KeepMAC, plan.KeepMAC)
	same(&o.NewIdentity, plan.NewIdentity)
	same(&o.KeepTimeSync, plan.KeepTimeSync)
	same(&o.StartVMs, plan.StartVMs)
	same(&o.Cluster, plan.Cluster)
	same(&o.FixUp, plan.FixUp)
	same(&o.FixUpOffline, plan.FixUpOffline)
	same(&o.DisconnectSource, plan.DisconnectSource)
	same(&o.KeepSourceName, plan.KeepSourceName)
	if o.Empty() {
		return nil, nil
	}
	return &o, nil
}

// SetOverrides gives the chosen VMs their own settings (nil or an empty set
// follows the plan again). A VM being cut over keeps what it has, and a VM
// already cut over can no longer change what its cutover did.
func (r *mbRunner) SetOverrides(id string, ids []string, o mbOverrides) ([]string, error) {
	if len(ids) == 0 {
		return nil, fmt.Errorf("choose the VMs")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, err := r.planLocked(id)
	if err != nil {
		return nil, err
	}
	clean, err := mbCheckOverrides(plan.Settings, o)
	if err != nil {
		return nil, err
	}
	chosen := []*mbVM{}
	for _, vmID := range ids {
		vm := mbFindVM(plan, vmID)
		if vm == nil {
			return nil, fmt.Errorf("a chosen VM is no longer in the plan")
		}
		if vm.State == mbCutting {
			return nil, fmt.Errorf("%s is being cut over; change its settings after the cutover ends", vm.Name)
		}
		if vm.State == mbDone && !clean.Empty() {
			return nil, fmt.Errorf("%s is already cut over; its settings no longer change anything", vm.Name)
		}
		chosen = append(chosen, vm)
	}
	names := []string{}
	for _, vm := range chosen {
		if clean == nil {
			vm.Overrides = nil
		} else {
			copyO := *clean
			vm.Overrides = &copyO
		}
		names = append(names, vm.Name)
		if clean.Empty() {
			r.logFor(vm.Name, "Settings: follows the plan "+plan.Name+" again.")
		} else {
			r.logFor(vm.Name, "Settings: its own "+strings.Join(mbOverrideLabelList(clean), ", ")+"; everything else follows the plan "+plan.Name+".")
		}
	}
	r.saveLocked()
	return names, nil
}

func mbOverrideLabelList(o *mbOverrides) []string {
	out := []string{}
	for _, key := range o.Keys() {
		out = append(out, mbOverrideLabels[key])
	}
	return out
}
