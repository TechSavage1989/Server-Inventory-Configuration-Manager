package main

// Automatic fix-up after a cutover (no-touch migration). Move VMs records
// the guest's network settings from vCenter before every copy
// (saveVCenterCapture), so nothing is installed in the old VM. Once the new
// Hyper-V VM has started, the console reaches it through PowerShell Direct
// (on this host, or through the connected remote host or cluster node) with
// the guest administrator account typed once, and runs the guest engine's
// AutoFixup mode: hidden VMware adapters removed, the recorded static IP
// settings put on the new adapters (matched by the MAC addresses the host
// gave them), offline data disks online, VMware Tools removed, Windows asked
// to activate. A failed network step leaves the manual Prepare and fix up
// buttons, with the reason. These rules are untagged so they are tested on
// any platform; guest_autofix_windows.go runs them.

import (
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// guestAutoFixWait is how long the console waits for Windows in a newly
// started VM to answer PowerShell Direct. The first start on new hardware
// installs devices and can restart once.
const guestAutoFixWait = 15 * time.Minute

// Fix-up states shown per VM.
const (
	guestFixWaiting = "waiting" // the VM is starting
	guestFixRunning = "running"
	guestFixDone    = "done"
	guestFixWarning = "warning" // done, with steps to check
	guestFixFailed  = "failed"  // the manual buttons are the way on
	guestFixSkipped = "skipped" // not run (no account, VM not started, ...)

	// guestFixStepNote is a step that needs nothing now (activation that
	// has not happened yet); it never makes a fix-up "check the steps".
	guestFixStepNote = "note"
	// guestFixActivationStep is the activation step's name.
	guestFixActivationStep = "Activation"
)

// guestAutoFixOptions are the steps the fix-up runs; all are on by default.
type guestAutoFixOptions struct {
	Network  bool `json:"network"`
	Ghosts   bool `json:"ghosts"`
	Disks    bool `json:"disks"`
	Tools    bool `json:"tools"`
	Activate bool `json:"activate"`
	Restart  bool `json:"restart"`
	// OldPlatform names the platform the VM came from when it is not
	// VMware ("Hyper-V"), so the engine removes that platform's hidden
	// adapters.
	OldPlatform string `json:"oldPlatform,omitempty"`
}

func guestAutoFixDefaults() guestAutoFixOptions {
	return guestAutoFixOptions{Network: true, Ghosts: true, Disks: true, Tools: true, Activate: true, Restart: true}
}

// guestAutoFixAdapter pairs a recorded adapter (its MAC inside the old guest)
// with the Hyper-V adapter made for it; the host fills in that adapter's MAC
// once the VM has started.
type guestAutoFixAdapter struct {
	Capture     string `json:"capture"`
	HostAdapter string `json:"hostAdapter"`
}

// guestAutoFixPlan builds the plan file the guest engine reads. Hyper-V
// adapters are created in the VMware adapter order and named "Network
// Adapter N" (vmHyperVPlan.Script), so the Nth VMware adapter's guest MAC
// belongs to "Network Adapter N".
func guestAutoFixPlan(vm vmMachine, options guestAutoFixOptions) ([]byte, error) {
	if vm.Source == vmSourceHyperV {
		// Nothing of VMware's is in a VM that came from Hyper-V; its old
		// adapters are hidden Hyper-V ones.
		options.Tools, options.OldPlatform = false, "Hyper-V"
	}
	adapters := []guestAutoFixAdapter{}
	for index, nic := range vm.NICs {
		mac := guestMACFromVMware(vmNonEmpty(nic.MACInGuest, nic.MAC))
		if mac == "" {
			continue
		}
		adapters = append(adapters, guestAutoFixAdapter{Capture: mac, HostAdapter: "Network Adapter " + strconv.Itoa(index+1)})
	}
	return json.Marshal(map[string]any{"auto": options, "adapters": adapters})
}

// guestAutoFixStep is one line of the engine's report.
type guestAutoFixStep struct {
	Step    string `json:"step"`
	Status  string `json:"status"` // done, skipped, warning, failed
	Message string `json:"message"`
}

type guestAutoFixReport struct {
	Computer   string             `json:"Computer"`
	Platform   string             `json:"Platform"`
	NetworkOk  bool               `json:"NetworkOk"`
	Restarting bool               `json:"Restarting"`
	Steps      []guestAutoFixStep `json:"Steps"`
}

// guestAutoFixParse reads the engine's AutoFixup result and says what state
// the VM's fix-up ended in.
func guestAutoFixParse(raw json.RawMessage) (*guestAutoFixReport, string, error) {
	var report guestAutoFixReport
	if err := json.Unmarshal(raw, &report); err != nil {
		return nil, guestFixFailed, errors.New("the fix-up result could not be read")
	}
	guestFixSoftenActivation(report.Steps)
	state := guestFixDone
	for _, step := range report.Steps {
		switch step.Status {
		case "failed":
			state = guestFixFailed
		case "warning":
			if state == guestFixDone {
				state = guestFixWarning
			}
		}
	}
	if !report.NetworkOk {
		state = guestFixFailed
	}
	return &report, state, nil
}

// guestFixStatus is what the page shows for one VM.
type guestFixStatus struct {
	VM       string             `json:"vm"`
	HyperVID string             `json:"hyperVId,omitempty"`
	Host     string             `json:"host,omitempty"`
	Via      string             `json:"via"`
	State    string             `json:"state"`
	Message  string             `json:"message"`
	Steps    []guestAutoFixStep `json:"steps,omitempty"`
	Started  time.Time          `json:"started"`
	Finished time.Time          `json:"finished,omitempty"`
	// WaitUntil is when the wait for Windows in the new VM gives up.
	WaitUntil time.Time `json:"waitUntil,omitempty"`
	// LastTry is what the VM answered the last time it was tried while
	// waiting (Windows' own error text), and LastTryAt when.
	LastTry   string    `json:"lastTry,omitempty"`
	LastTryAt time.Time `json:"lastTryAt,omitempty"`
}

// guestFixBoard keeps the latest fix-up of each VM for the page. Once
// Open has named its file (LocalAppData VMware\fixups.json) every change
// is saved there, so a restart or an update never forgets whether a VM was
// fixed up (2026-11-28: after the update to 3.3.3 MATCHC-DC02's row showed
// Done although its fix-up had failed before the update).
type guestFixBoard struct {
	mu     sync.Mutex
	items  map[string]*guestFixStatus
	path   string
	saveMu sync.Mutex
	// act, when set, gets each fix-up that has just finished (done,
	// warning or failed) for the VM's recent actions (vmactions.go).
	act func(guestFixStatus)
}

// OnEnded sets what gets each finished fix-up.
func (b *guestFixBoard) OnEnded(act func(guestFixStatus)) {
	b.mu.Lock()
	b.act = act
	b.mu.Unlock()
}

func guestFixEnded(state string) bool {
	return state == guestFixDone || state == guestFixWarning || state == guestFixFailed
}

// noteEnded calls act when a fix-up has just ended.
func (b *guestFixBoard) noteEnded(before string, after guestFixStatus) {
	b.mu.Lock()
	act := b.act
	b.mu.Unlock()
	if act != nil && guestFixEnded(after.State) && before != after.State {
		act(after)
	}
}

func (b *guestFixBoard) stateOf(name string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if item := b.items[b.key(name)]; item != nil {
		return item.State
	}
	return ""
}

// guestFixInterrupted is the message for a fix-up that was still waiting or
// running when the application closed.
func guestFixInterrupted(name string) string {
	return "The fix-up of " + name + " stopped when this application closed before it finished. Use Fix up now, or Prepare and fix up."
}

// Open reads the saved board and keeps saving to path. A fix-up that was
// still waiting or running is marked failed, because nothing runs it now.
func (b *guestFixBoard) Open(path string) error {
	b.mu.Lock()
	b.path = path
	data, err := os.ReadFile(path)
	if err != nil {
		b.mu.Unlock()
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var list []guestFixStatus
	if err := json.Unmarshal(data, &list); err != nil {
		b.mu.Unlock()
		return err
	}
	if b.items == nil {
		b.items = map[string]*guestFixStatus{}
	}
	changed := false
	for index := range list {
		item := list[index]
		if strings.TrimSpace(item.VM) == "" {
			continue
		}
		if existing := b.items[b.key(item.VM)]; existing != nil && !existing.Started.Before(item.Started) {
			continue
		}
		if item.State == guestFixWaiting || item.State == guestFixRunning {
			item.State, item.Message, changed = guestFixFailed, guestFixInterrupted(item.VM), true
			if item.Finished.IsZero() {
				item.Finished = time.Now().UTC()
			}
		}
		if item.State == guestFixWarning && guestFixSoftenActivation(item.Steps) {
			// Saved by a version that counted a failed activation as a step
			// to check (2026-11-28, owner): work the state out again.
			item = guestFixRecompute(item)
			changed = true
		}
		copied := item
		b.items[b.key(item.VM)] = &copied
	}
	b.mu.Unlock()
	if changed {
		b.save()
	}
	return nil
}

// save writes the board to its file (nothing before Open). It holds no
// secret: names, states, messages and the steps' results only.
func (b *guestFixBoard) save() {
	b.saveMu.Lock()
	defer b.saveMu.Unlock()
	b.mu.Lock()
	path := b.path
	list := make([]guestFixStatus, 0, len(b.items))
	for _, item := range b.items {
		list = append(list, *item)
	}
	b.mu.Unlock()
	if path == "" {
		return
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Started.After(list[j].Started) })
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return
	}
	temp := path + ".tmp"
	if err := os.WriteFile(temp, data, 0600); err != nil {
		return
	}
	if err := os.Rename(temp, path); err != nil {
		_ = os.Remove(path)
		_ = os.Rename(temp, path)
	}
}

func (b *guestFixBoard) key(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

func (b *guestFixBoard) Set(status guestFixStatus) {
	before := b.stateOf(status.VM)
	b.set(status)
	b.save()
	b.noteEnded(before, status)
}

func (b *guestFixBoard) set(status guestFixStatus) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.items == nil {
		b.items = map[string]*guestFixStatus{}
	}
	copied := status
	copied.Steps = append([]guestAutoFixStep(nil), status.Steps...)
	b.items[b.key(status.VM)] = &copied
	// Keep the board small: the newest 200 VMs.
	if len(b.items) > 200 {
		oldest, when := "", time.Time{}
		for key, item := range b.items {
			if oldest == "" || item.Started.Before(when) {
				oldest, when = key, item.Started
			}
		}
		delete(b.items, oldest)
	}
}

// Forget drops one VM's fix-up (a rolled-back VM that migrates again: its
// result was for the VM that was deleted). A running fix-up is kept.
func (b *guestFixBoard) Forget(name string) {
	b.mu.Lock()
	item := b.items[b.key(name)]
	if item == nil || item.State == guestFixWaiting || item.State == guestFixRunning {
		b.mu.Unlock()
		return
	}
	delete(b.items, b.key(name))
	b.mu.Unlock()
	b.save()
}

// Update changes one VM's state and message, keeping the rest.
func (b *guestFixBoard) Update(name, state, message string) {
	b.mu.Lock()
	item := b.items[b.key(name)]
	before := ""
	var after guestFixStatus
	if item != nil {
		before = item.State
		item.State, item.Message = state, message
		if state != guestFixWaiting && state != guestFixRunning {
			item.Finished = time.Now().UTC()
		}
		after = *item
	}
	b.mu.Unlock()
	if item != nil {
		b.save()
		b.noteEnded(before, after)
	}
}

// Tried records what the VM answered while the fix-up waits for it.
func (b *guestFixBoard) Tried(name, answer string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if item := b.items[b.key(name)]; item != nil && item.State == guestFixWaiting {
		item.LastTry, item.LastTryAt = answer, time.Now().UTC()
	}
}

// guestWaitGrace is how long after its own wait limit the fix-up process is
// ended when Windows in the new VM still has not answered: a PowerShell
// Direct call that hangs keeps the script from checking that limit.
const guestWaitGrace = 2 * time.Minute

// guestWaitReason takes Windows' answer out of the engine's waiting line
// ("... Waiting for Windows in the VM to start (<answer>).").
func guestWaitReason(line string) (string, bool) {
	const marker = "Waiting for Windows in the VM to start ("
	at := strings.Index(line, marker)
	if at < 0 {
		return "", false
	}
	reason := strings.TrimSpace(line[at+len(marker):])
	reason = strings.TrimSuffix(reason, ".")
	reason = strings.TrimSuffix(reason, ")")
	return strings.TrimSpace(reason), true
}

func (b *guestFixBoard) Get(name string) *guestFixStatus {
	b.mu.Lock()
	defer b.mu.Unlock()
	if item := b.items[b.key(name)]; item != nil {
		copied := *item
		return &copied
	}
	return nil
}

// Busy reports whether any fix-up is waiting or running, so closing and
// update installation wait for it.
func (b *guestFixBoard) Busy() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, item := range b.items {
		if item.State == guestFixWaiting || item.State == guestFixRunning {
			return true
		}
	}
	return false
}

// List returns the board newest first.
func (b *guestFixBoard) List() []guestFixStatus {
	b.mu.Lock()
	defer b.mu.Unlock()
	list := make([]guestFixStatus, 0, len(b.items))
	for _, item := range b.items {
		list = append(list, *item)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Started.After(list[j].Started) })
	return list
}

// guestFixSummary is the one-line result for a finished fix-up.
func guestFixSummary(name, state string, report *guestAutoFixReport) string {
	switch state {
	case guestFixDone:
		tools := report == nil || guestFixHasStep(report.Steps, "VMware Tools")
		message := name + " is fixed up: IP settings, adapters, disks, VMware Tools and activation are done."
		if !tools {
			message = name + " is fixed up: IP settings, adapters, disks and activation are done."
		}
		if report != nil && guestFixActivationPending(report.Steps) {
			message = name + " is fixed up: IP settings, adapters, disks and VMware Tools are done. Windows is not activated yet; see Activation."
			if !tools {
				message = name + " is fixed up: IP settings, adapters and disks are done. Windows is not activated yet; see Activation."
			}
		}
		if report != nil && report.Restarting {
			message += " Windows restarts in one minute to finish removing VMware Tools."
		}
		return message
	case guestFixWarning:
		return name + " finished fixing up with steps to check; see the steps marked below."
	}
	reason := "the fix-up failed"
	if report != nil {
		for _, step := range report.Steps {
			if step.Status == "failed" {
				reason = step.Message
				break
			}
		}
	}
	return name + " was not fully fixed up: " + reason + " Use Prepare and fix up for this VM."
}

// guestAutoFixWanted says whether a cutover can be fixed up automatically,
// and why not otherwise.
func guestAutoFixWanted(vm vmMachine, started bool, user string) (bool, string) {
	switch {
	case !started:
		return false, "The new VM was not running when the cutover finished, so it was not fixed up. Start it, then use Fix up now or Fix up without an account on this row."
	case strings.TrimSpace(user) == "":
		return false, "No guest administrator account was entered, so the new VM was not fixed up. Enter one in Move VMs and use Fix up now, or use Prepare and fix up."
	}
	return true, ""
}

// vmHyperVIDPattern is a Hyper-V VM ID.
var vmHyperVIDPattern = regexp.MustCompile(`^[0-9a-fA-F-]{36}$`)

// guestFixManualSteps are the Prepare and fix up steps that count toward a
// VM's fix-up, with the step name the board shows.
var guestFixManualSteps = map[string]string{
	"apply":         "IP settings",
	"remove-ghosts": "Hidden adapters",
	"remove-tools":  "VMware Tools",
	"online-disks":  "Disks",
	"activate":      "Activation",
}

// NoteManual records a Prepare and fix up step that finished on a VM
// (2026-11-28, owner: "after i manually do the fix up, how do i get the
// status update to show fixed up completed?"). Putting the IP settings back
// is the step a fix-up fails on, so it marks the fix-up done; the other
// steps are added to the VM's list and leave its state as it was (a VM with
// no result yet shows them, still waiting for its IP settings or Mark as
// fixed up). It returns false for a step that does not count.
func (b *guestFixBoard) NoteManual(vm, action, message string, now time.Time) bool {
	label := guestFixManualSteps[action]
	vm = strings.TrimSpace(vm)
	if label == "" || vm == "" {
		return false
	}
	status := guestFixStatus{VM: vm, State: guestFixSkipped, Started: now.UTC()}
	if existing := b.Get(vm); existing != nil {
		status = *existing
	}
	if status.State == guestFixWaiting || status.State == guestFixRunning {
		// The automatic fix-up is running; its own result follows.
		return false
	}
	steps := []guestAutoFixStep{}
	for _, step := range status.Steps {
		if step.Step != label {
			steps = append(steps, step)
		}
	}
	status.Steps = append(steps, guestAutoFixStep{Step: label, Status: "done", Message: strings.TrimSpace(message)})
	status.Via, status.Finished, status.WaitUntil, status.LastTry, status.LastTryAt = "Prepare and fix up", now.UTC(), time.Time{}, "", time.Time{}
	if status.Started.IsZero() {
		status.Started = now.UTC()
	}
	names := []string{}
	for _, step := range status.Steps {
		if step.Status == "done" {
			names = append(names, strings.ToLower(step.Step))
		}
	}
	switch {
	case action == "apply":
		status.State = guestFixDone
		status.Message = "Fixed up in Prepare and fix up (" + strings.Join(names, ", ") + ")."
	case status.State == guestFixDone || status.State == guestFixWarning:
		status.Message = "Fixed up; later steps in Prepare and fix up: " + strings.Join(names, ", ") + "."
	default:
		status.Message = "Steps run in Prepare and fix up: " + strings.Join(names, ", ") + ". Put back the IP settings there, or use Mark as fixed up once the VM is ready."
	}
	b.Set(status)
	return true
}

// MarkByHand records that the operator finished a VM's fix-up themselves.
// It changes nothing on any VM: it only puts the VM's row at Fixed up.
func (b *guestFixBoard) MarkByHand(vm, hyperVID, host string, now time.Time) error {
	vm = strings.TrimSpace(vm)
	if vm == "" || len(vm) > 128 {
		return errors.New("name the VM to mark as fixed up")
	}
	status := guestFixStatus{VM: vm, Started: now.UTC()}
	if existing := b.Get(vm); existing != nil {
		status = *existing
	}
	if status.State == guestFixWaiting || status.State == guestFixRunning {
		return errors.New("the fix-up of " + vm + " is still running")
	}
	if status.HyperVID == "" && vmHyperVIDPattern.MatchString(hyperVID) {
		status.HyperVID = hyperVID
	}
	if status.Host == "" {
		status.Host = strings.TrimSpace(host)
	}
	status.State, status.Via, status.Finished = guestFixDone, "by hand", now.UTC()
	status.WaitUntil, status.LastTry, status.LastTryAt = time.Time{}, "", time.Time{}
	status.Message = "Marked as fixed up by hand on " + now.Local().Format("2006-01-02 15:04") + "."
	b.Set(status)
	return nil
}

// guestFixTargetVM names the VM a Prepare and fix up step ran in, for its
// fix-up status: the Hyper-V VM for PowerShell Direct, or for remoting a
// computer whose short name is already on the board. This computer and
// other computers are not VMs this application cut over.
func guestFixTargetVM(target guestTarget, known func(string) *guestFixStatus) string {
	switch target.Mode {
	case "direct", "hostdirect":
		return strings.TrimSpace(target.VM)
	case "winrm":
		name := strings.TrimSpace(target.Computer)
		if net.ParseIP(name) != nil {
			return ""
		}
		if dot := strings.IndexByte(name, '.'); dot > 0 {
			name = name[:dot]
		}
		if name != "" && known(name) != nil {
			return name
		}
	}
	return ""
}

// guestFixActivationRetry is added to an activation that did not happen yet.
const guestFixActivationRetry = " Windows keeps trying to activate by itself, and this application checks again after the VM restarts. The VM works meanwhile."

// guestFixSoftenActivation turns an activation warning into a note
// (2026-11-28, owner: "I don't want the activation to hold things up or
// require manual intervention"): a VM that could not reach the internet or
// its KMS host yet is still fixed up. It reports whether it changed a step.
func guestFixSoftenActivation(steps []guestAutoFixStep) bool {
	changed := false
	for index := range steps {
		if steps[index].Step == guestFixActivationStep && steps[index].Status == "warning" {
			steps[index].Status = guestFixStepNote
			if !strings.Contains(steps[index].Message, "Windows keeps trying") {
				steps[index].Message = strings.TrimSpace(steps[index].Message) + guestFixActivationRetry
			}
			changed = true
		}
	}
	return changed
}

// guestFixActivationPending reports whether Windows was not activated yet.
func guestFixActivationPending(steps []guestAutoFixStep) bool {
	for _, step := range steps {
		if step.Step == guestFixActivationStep && step.Status == guestFixStepNote {
			return true
		}
	}
	return false
}

// guestFixRecompute works out a finished fix-up's state and message again
// from its steps. Only done and warning results change: a failed or skipped
// fix-up stays as it was. The old VM's rename has its own button and does
// not make the fix-up one to check.
func guestFixRecompute(status guestFixStatus) guestFixStatus {
	if status.State != guestFixDone && status.State != guestFixWarning {
		return status
	}
	state := guestFixDone
	for _, step := range status.Steps {
		if step.Status == "warning" && step.Step != fxRenameStep {
			state = guestFixWarning
		}
	}
	status.State = state
	if status.Via != "by hand" && status.Via != "Prepare and fix up" {
		// The restart already happened by now; its step still says so.
		status.Message = guestFixSummary(status.VM, state, &guestAutoFixReport{Steps: status.Steps})
	}
	return status
}

// guestFixActivationOnly is the plan for checking activation again: every
// other step off, so nothing else in the VM changes.
func guestFixActivationOnly() guestAutoFixOptions {
	return guestAutoFixOptions{Activate: true}
}

// guestFixActivationCheckAfter says whether a finished fix-up checks
// activation again, and how long after it ended: after the restart that
// finishes removing VMware Tools (owner: "it should check for activation
// again after the final restart ... just to confirm it's activated"), or a
// while later when Windows was not activated yet.
func guestFixActivationCheckAfter(report *guestAutoFixReport, state string) (time.Duration, bool) {
	if report == nil || (state != guestFixDone && state != guestFixWarning) {
		return 0, false
	}
	activation := false
	for _, step := range report.Steps {
		if step.Step == guestFixActivationStep {
			activation = true
		}
	}
	switch {
	case !activation:
		return 0, false
	case report.Restarting:
		return 3 * time.Minute, true
	case guestFixActivationPending(report.Steps):
		return 15 * time.Minute, true
	}
	return 0, false
}

// WithActivation puts the result of a later activation check on a finished
// fix-up and works its state out again. It changes nothing when the VM was
// fixed up again meanwhile (finished no longer matches).
func (b *guestFixBoard) WithActivation(vm string, finished time.Time, step guestAutoFixStep) bool {
	status := b.Get(vm)
	if status == nil || !status.Finished.Equal(finished) || (status.State != guestFixDone && status.State != guestFixWarning) {
		return false
	}
	steps := []guestAutoFixStep{}
	for _, existing := range status.Steps {
		if existing.Step != step.Step {
			steps = append(steps, existing)
		}
	}
	status.Steps = append(steps, step)
	guestFixSoftenActivation(status.Steps)
	updated := guestFixRecompute(*status)
	b.Set(updated)
	return true
}

// guestFixStaticNotPutBack keeps a fix-up from saying Fixed up when vCenter
// recorded static addresses for the VM but the IP settings step put none
// back (2026-11-28, EPICHyperspaceLocal: the fix-up read a recording made on
// Hyper-V after the move, said "Every recorded adapter used DHCP" and showed
// Fixed up and Done). The IP settings step becomes a warning naming the
// recorded addresses, and a done fix-up becomes a warning; a failed one
// stays failed.
func guestFixStaticNotPutBack(vm vmMachine, report *guestAutoFixReport, state string) string {
	if report == nil {
		return state
	}
	recorded := []string{}
	for _, nic := range vm.NICs {
		for _, address := range nic.StaticAddresses {
			recorded = append(recorded, ipMaskText(address))
		}
	}
	if len(recorded) == 0 {
		return state
	}
	index := -1
	for i, step := range report.Steps {
		if step.Step == "IP settings" {
			index = i
		}
	}
	if index >= 0 && (report.Steps[index].Status == "done" || report.Steps[index].Status == "failed") {
		return state
	}
	message := "vCenter recorded static " + strings.Join(recorded, ", ") + " for " + vm.Name + ", but none was put back"
	if index >= 0 && strings.TrimSpace(report.Steps[index].Message) != "" {
		message += " (" + strings.TrimRight(strings.TrimSpace(report.Steps[index].Message), ".") + ")"
	}
	message += ". Check the new VM's IP settings, then use Put back IP settings in Prepare and fix up or set them by hand."
	if index >= 0 {
		report.Steps[index].Status, report.Steps[index].Message = "warning", message
	} else {
		report.Steps = append(report.Steps, guestAutoFixStep{Step: "IP settings", Status: "warning", Message: message})
	}
	if state == guestFixDone {
		return guestFixWarning
	}
	return state
}

// guestFixHasStep says whether a fix-up's report holds a step of that name.
func guestFixHasStep(steps []guestAutoFixStep, name string) bool {
	for _, step := range steps {
		if step.Step == name {
			return true
		}
	}
	return false
}
