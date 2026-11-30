//go:build windows

package main

// Hands-off first boot endpoints of Build Hyper-V hosts:
//
//	/api/hvbuild/firstboot/preview  the node's answer files (secrets masked)
//	/api/hvbuild/firstboot/build    djoin.exe (when asked) and the answer ISO
//	/api/hvbuild/firstboot/isohash  the Windows Server ISO's SHA-256
//	/api/hvbuild/bmc/read           read the iDRAC or iLO (changes nothing)
//	/api/hvbuild/bmc/apply          attach the media, boot once, start
//	/api/hvbuild/bmc/forget         drop the controller account
//
// The Administrator password, product key, controller and share passwords
// are typed, used for that request or kept in memory only, and never saved,
// logged or returned.

import (
	"context"
	"errors"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

type hvBuildFirstBootRuntime struct {
	previews map[string]hvBuildFirstBootApproval
	hashes   map[string]*hvBuildISOHash
	cancel   map[string]context.CancelFunc
	built    map[string]string
	bmc      map[string]*hvBuildBMCSession
	busy     bool
	// lastBuilt is the answer ISO written last, for Open folder.
	lastBuilt string
}

type hvBuildFirstBootApproval struct {
	hash string
	at   time.Time
}

type hvBuildBMCSession struct {
	address    string
	user       string
	password   string
	thumbprint string
	view       hvRedfishView
	plan       hvRedfishPlan
	request    hvRedfishRequest
	at         time.Time
	done       []string
	err        string
}

// hvBuildFirstBootState is what the page sees: no password or key.
type hvBuildFirstBootState struct {
	Hashes map[string]*hvBuildISOHash      `json:"hashes"`
	Built  map[string]string               `json:"built"`
	BMC    map[string]hvBuildBMCStateEntry `json:"bmc"`
	Busy   bool                            `json:"busy"`
}

type hvBuildBMCStateEntry struct {
	Address string        `json:"address"`
	User    string        `json:"user"`
	View    hvRedfishView `json:"view"`
	Plan    hvRedfishPlan `json:"plan"`
	Done    []string      `json:"done"`
	Error   string        `json:"error,omitempty"`
}

// Caller holds a.mu.
func (a *application) hvBuildFirstBootStateLocked() *hvBuildFirstBootState {
	r := &a.hvBuild.firstBoot
	state := &hvBuildFirstBootState{Hashes: map[string]*hvBuildISOHash{}, Built: map[string]string{}, BMC: map[string]hvBuildBMCStateEntry{}, Busy: r.busy}
	for node, check := range r.hashes {
		copy := *check
		state.Hashes[node] = &copy
	}
	for node, path := range r.built {
		state.Built[node] = path
	}
	for node, session := range r.bmc {
		state.BMC[node] = hvBuildBMCStateEntry{Address: session.address, User: session.user, View: session.view, Plan: session.plan, Done: session.done, Error: session.err}
	}
	return state
}

func (r *hvBuildFirstBootRuntime) init() {
	if r.previews == nil {
		r.previews = map[string]hvBuildFirstBootApproval{}
		r.hashes = map[string]*hvBuildISOHash{}
		r.cancel = map[string]context.CancelFunc{}
		r.built = map[string]string{}
		r.bmc = map[string]*hvBuildBMCSession{}
	}
}

// hvBuildFirstBootEnvLocked reads this computer's domain and time zone.
// Caller holds a.mu.
func (a *application) hvBuildFirstBootEnvLocked() hvBuildFirstBootEnv {
	env := hvBuildFirstBootEnv{OutputRoot: a.defaultOutputRoot}
	if strings.TrimSpace(env.OutputRoot) == "" {
		env.OutputRoot = defaultOutputRoot()
	}
	if key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\TimeZoneInformation`, registry.QUERY_VALUE); err == nil {
		env.LocalTimeZone, _, _ = key.GetStringValue("TimeZoneKeyName")
		key.Close()
	}
	if key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Services\Tcpip\Parameters`, registry.QUERY_VALUE); err == nil {
		env.LocalDomain, _, _ = key.GetStringValue("Domain")
		key.Close()
	}
	if a.hvBuild.facts != nil && a.hvBuild.facts.Local.PartOfDomain && env.LocalDomain == "" {
		env.LocalDomain = a.hvBuild.facts.Local.Domain
	}
	return env
}

func (a *application) handleHVBuildFirstBoot(response http.ResponseWriter, request *http.Request, action string) {
	switch action {
	case "firstboot/preview":
		a.handleHVBuildFirstBootPreview(response, request)
	case "firstboot/build":
		a.handleHVBuildFirstBootBuild(response, request)
	case "firstboot/isohash":
		a.handleHVBuildISOHash(response, request)
	case "bmc/read":
		a.handleHVBuildBMCRead(response, request)
	case "bmc/apply":
		a.handleHVBuildBMCApply(response, request)
	case "bmc/forget":
		a.handleHVBuildBMCForget(response, request)
	default:
		hvBuildFail(response, http.StatusNotFound, "Not found.")
	}
}

func (a *application) handleHVBuildFirstBootPreview(response http.ResponseWriter, request *http.Request) {
	var input struct {
		Node string `json:"node"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.hvBuild.plan == nil {
		hvBuildFail(response, http.StatusBadRequest, "Save the plan first.")
		return
	}
	a.hvBuild.firstBoot.init()
	preview, err := hvBuildFirstBootPreviewFor(*a.hvBuild.plan, input.Node, a.hvBuildFirstBootEnvLocked())
	if err != nil {
		hvBuildFail(response, http.StatusBadRequest, err.Error())
		return
	}
	if preview.Hash != "" {
		a.hvBuild.firstBoot.previews[strings.ToUpper(input.Node)] = hvBuildFirstBootApproval{hash: preview.Hash, at: time.Now()}
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "preview": preview})
}

func hvBuildRunDjoin(ctx context.Context, args []string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	command := exec.CommandContext(ctx, filepath.Join(system, "djoin.exe"), args...)
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	output, err := command.CombinedOutput()
	if err != nil {
		text := strings.TrimSpace(string(output))
		if len(text) > 600 {
			text = text[len(text)-600:]
		}
		if text == "" {
			return err
		}
		return errors.New(text)
	}
	return nil
}

func (a *application) handleHVBuildFirstBootBuild(response http.ResponseWriter, request *http.Request) {
	var input struct {
		Node          string `json:"node"`
		Hash          string `json:"hash"`
		Confirm       string `json:"confirm"`
		AdminPassword string `json:"adminPassword"`
		ProductKey    string `json:"productKey"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	a.mu.Lock()
	if a.hvBuild.plan == nil {
		a.mu.Unlock()
		hvBuildFail(response, http.StatusBadRequest, "Save the plan first.")
		return
	}
	r := &a.hvBuild.firstBoot
	r.init()
	if r.busy {
		a.mu.Unlock()
		hvBuildFail(response, http.StatusConflict, "Another answer ISO is being built.")
		return
	}
	preview, err := hvBuildFirstBootPreviewFor(*a.hvBuild.plan, input.Node, a.hvBuildFirstBootEnvLocked())
	approval := r.previews[strings.ToUpper(input.Node)]
	switch {
	case err != nil:
	case len(preview.Blocks) > 0:
		err = errors.New(strings.Join(preview.Blocks, " "))
	case preview.Hash == "" || input.Hash != preview.Hash || approval.hash != preview.Hash:
		err = errors.New("The plan changed since the preview; preview the answer ISO again.")
	case time.Since(approval.at) > 30*time.Minute:
		err = errors.New("The preview is more than 30 minutes old; preview it again.")
	case !strings.EqualFold(strings.TrimSpace(input.Confirm), preview.FirstBoot.ComputerName):
		err = errors.New("Confirm with the computer name " + preview.FirstBoot.ComputerName + ".")
	}
	if err != nil {
		a.mu.Unlock()
		hvBuildFail(response, http.StatusBadRequest, err.Error())
		return
	}
	if !a.beginCriticalOperationLocked() {
		a.mu.Unlock()
		hvBuildFail(response, http.StatusConflict, "An update is being installed.")
		return
	}
	r.busy = true
	temp := filepath.Join(a.hvBuildRoot(), "FirstBoot-Temp")
	a.appendVMwareLogLocked("Building the answer ISO for " + preview.FirstBoot.ComputerName + ".")
	a.mu.Unlock()
	secrets := hvBuildFirstBootSecrets{AdminPassword: input.AdminPassword, ProductKey: strings.ToUpper(strings.TrimSpace(input.ProductKey))}
	input.AdminPassword, input.ProductKey = "", ""
	path, err := hvBuildFirstBootBuild(request.Context(), preview.FirstBoot, secrets, hvBuildRunDjoin, temp)
	secrets = hvBuildFirstBootSecrets{}
	a.mu.Lock()
	r.busy = false
	a.criticalOperations--
	if err != nil {
		a.appendVMwareLogLocked("The answer ISO for " + preview.FirstBoot.ComputerName + " was not built: " + err.Error())
		a.mu.Unlock()
		hvBuildFail(response, http.StatusBadRequest, err.Error())
		return
	}
	r.built[strings.ToUpper(input.Node)] = path
	r.lastBuilt = path
	delete(r.previews, strings.ToUpper(input.Node))
	a.appendVMwareLogLocked("Wrote the answer ISO " + path + ".")
	a.mu.Unlock()
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "path": path})
}

// beginCriticalOperationLocked is beginCriticalOperation for a caller that
// holds a.mu.
func (a *application) beginCriticalOperationLocked() bool {
	if a.installing {
		return false
	}
	a.criticalOperations++
	return true
}

func (a *application) handleHVBuildISOHash(response http.ResponseWriter, request *http.Request) {
	var input struct {
		Node string `json:"node"`
		Stop bool   `json:"stop"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	key := strings.ToUpper(input.Node)
	a.mu.Lock()
	defer a.mu.Unlock()
	r := &a.hvBuild.firstBoot
	r.init()
	if input.Stop {
		if cancel := r.cancel[key]; cancel != nil {
			cancel()
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true})
		return
	}
	if a.hvBuild.plan == nil {
		hvBuildFail(response, http.StatusBadRequest, "Save the plan first.")
		return
	}
	fb, _, _, _, err := hvBuildFirstBootSuggest(*a.hvBuild.plan, input.Node, a.hvBuildFirstBootEnvLocked())
	if err != nil {
		hvBuildFail(response, http.StatusBadRequest, err.Error())
		return
	}
	source := hvBuildISOSource(fb)
	expected := strings.ToLower(strings.TrimSpace(fb.WindowsSHA256))
	if source == "" || !hvBuildSHA256Pattern.MatchString(expected) {
		hvBuildFail(response, http.StatusBadRequest, "Save where this computer reads the Windows Server ISO and the SHA-256 you expect first.")
		return
	}
	if check := r.hashes[key]; check != nil && check.Running {
		hvBuildFail(response, http.StatusConflict, "The hash is already being checked.")
		return
	}
	check := &hvBuildISOHash{Node: input.Node, Path: source, Expected: expected, Running: true, At: time.Now()}
	r.hashes[key] = check
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	r.cancel[key] = cancel
	go func() {
		defer cancel()
		last := time.Time{}
		actual, err := hvBuildHashISO(ctx, source, func(done, total int64) {
			if time.Since(last) < 500*time.Millisecond {
				return
			}
			last = time.Now()
			a.mu.Lock()
			check.Done, check.Total = done, total
			a.mu.Unlock()
		})
		a.mu.Lock()
		defer a.mu.Unlock()
		check.Running, check.At = false, time.Now()
		if err != nil {
			check.Error = err.Error()
		} else {
			check.Actual, check.Match = actual, actual == expected
			check.Done = check.Total
		}
		delete(r.cancel, key)
		result := "matches"
		if err != nil {
			result = "could not be read: " + err.Error()
		} else if !check.Match {
			result = "does not match (" + actual + ")"
		}
		a.appendVMwareLogLocked("The Windows Server ISO " + source + " " + result + ".")
	}()
	writeJSON(response, http.StatusOK, map[string]any{"ok": true})
}

// hvBuildBMCRequestFor works out what the controller attaches: the media
// paths the operator gave, else the Windows ISO and the built answer ISO
// when they are share paths. Caller holds a.mu.
func (a *application) hvBuildBMCRequestLocked(fb hvBuildFirstBoot, power, shareUser, sharePass string) hvRedfishRequest {
	request := hvRedfishRequest{WindowsMedia: fb.WindowsMedia, AnswerMedia: fb.AnswerMedia, Power: power, ShareUser: shareUser, SharePass: sharePass}
	if request.WindowsMedia == "" && strings.HasPrefix(fb.WindowsISO, `\\`) {
		request.WindowsMedia = fb.WindowsISO
	}
	if request.AnswerMedia == "" {
		if built := a.hvBuild.firstBoot.built[strings.ToUpper(fb.Node)]; strings.HasPrefix(built, `\\`) {
			request.AnswerMedia = built
		}
	}
	return request
}

func (a *application) handleHVBuildBMCRead(response http.ResponseWriter, request *http.Request) {
	var input struct {
		Node       string `json:"node"`
		Address    string `json:"address"`
		User       string `json:"user"`
		Password   string `json:"password"`
		Thumbprint string `json:"thumbprint"`
		Power      string `json:"power"`
		ShareUser  string `json:"shareUser"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	key := strings.ToUpper(input.Node)
	a.mu.Lock()
	if a.hvBuild.plan == nil {
		a.mu.Unlock()
		hvBuildFail(response, http.StatusBadRequest, "Save the plan first.")
		return
	}
	r := &a.hvBuild.firstBoot
	r.init()
	fb, _, _, _, err := hvBuildFirstBootSuggest(*a.hvBuild.plan, input.Node, a.hvBuildFirstBootEnvLocked())
	if err != nil {
		a.mu.Unlock()
		hvBuildFail(response, http.StatusBadRequest, err.Error())
		return
	}
	session := r.bmc[key]
	address := firstNonEmpty(input.Address, fb.BMC)
	if session != nil && strings.EqualFold(session.address, address) && input.Password == "" && (input.User == "" || strings.EqualFold(input.User, session.user)) {
		input.User, input.Password = session.user, session.password
		if input.Thumbprint == "" {
			input.Thumbprint = session.thumbprint
		}
	}
	shareUser := input.ShareUser
	var sharePass string
	if session != nil {
		if shareUser == "" {
			shareUser = session.request.ShareUser
		}
		if strings.EqualFold(shareUser, session.request.ShareUser) {
			sharePass = session.request.SharePass
		}
	}
	bmcRequest := a.hvBuildBMCRequestLocked(fb, input.Power, shareUser, sharePass)
	a.mu.Unlock()
	client, err := newHVRedfish(address, input.User, input.Password, input.Thumbprint)
	if err != nil {
		hvBuildFail(response, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(request.Context(), 2*time.Minute)
	defer cancel()
	view, err := client.Read(ctx)
	if err != nil {
		var certErr *vmCertificateError
		if errors.As(err, &certErr) {
			writeJSON(response, http.StatusOK, map[string]any{"ok": false, "error": err.Error(), "certificate": certErr})
			return
		}
		hvBuildFail(response, http.StatusBadGateway, err.Error())
		return
	}
	plan := hvRedfishPlanFor(view, bmcRequest)
	if problem := hvBuildISOHashProblemFor(a, fb); problem != "" {
		plan.Blocks = append(plan.Blocks, problem)
	}
	if source := hvBuildISOSource(fb); bmcRequest.WindowsMedia != "" && source != "" && !hvRedfishSameImage(source, bmcRequest.WindowsMedia) {
		plan.Notes = append(plan.Notes, "This computer checked "+source+"; the controller reads "+bmcRequest.WindowsMedia+". Make sure they are the same file.")
	}
	a.mu.Lock()
	r.bmc[key] = &hvBuildBMCSession{address: address, user: client.user, password: client.password, thumbprint: client.thumbprint, view: view, plan: plan, request: bmcRequest, at: time.Now()}
	a.mu.Unlock()
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "view": view, "plan": plan})
}

func hvBuildISOHashProblemFor(a *application, fb hvBuildFirstBoot) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	var check *hvBuildISOHash
	if found := a.hvBuild.firstBoot.hashes[strings.ToUpper(fb.Node)]; found != nil {
		copy := *found
		check = &copy
	}
	return hvBuildISOHashProblem(fb, check, time.Now())
}

func (a *application) handleHVBuildBMCApply(response http.ResponseWriter, request *http.Request) {
	var input struct {
		Node          string `json:"node"`
		Hash          string `json:"hash"`
		Confirm       string `json:"confirm"`
		Power         string `json:"power"`
		ShareUser     string `json:"shareUser"`
		SharePassword string `json:"sharePassword"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	key := strings.ToUpper(input.Node)
	a.mu.Lock()
	r := &a.hvBuild.firstBoot
	r.init()
	session := r.bmc[key]
	if a.hvBuild.plan == nil || session == nil {
		a.mu.Unlock()
		hvBuildFail(response, http.StatusBadRequest, "Read the controller first.")
		return
	}
	fb, _, _, _, err := hvBuildFirstBootSuggest(*a.hvBuild.plan, input.Node, a.hvBuildFirstBootEnvLocked())
	if err != nil {
		a.mu.Unlock()
		hvBuildFail(response, http.StatusBadRequest, err.Error())
		return
	}
	if !strings.EqualFold(strings.TrimSpace(input.Confirm), fb.ComputerName) {
		a.mu.Unlock()
		hvBuildFail(response, http.StatusBadRequest, "Confirm with the computer name "+fb.ComputerName+".")
		return
	}
	sharePass := input.SharePassword
	if sharePass == "" && strings.EqualFold(input.ShareUser, session.request.ShareUser) {
		sharePass = session.request.SharePass
	}
	bmcRequest := a.hvBuildBMCRequestLocked(fb, input.Power, input.ShareUser, sharePass)
	address, user, password, thumbprint := session.address, session.user, session.password, session.thumbprint
	if !a.beginCriticalOperationLocked() {
		a.mu.Unlock()
		hvBuildFail(response, http.StatusConflict, "An update is being installed.")
		return
	}
	a.mu.Unlock()
	defer a.endCriticalOperation()
	fail := func(status int, message string) {
		a.mu.Lock()
		if current := r.bmc[key]; current != nil {
			current.err = message
		}
		a.mu.Unlock()
		hvBuildFail(response, status, message)
	}
	client, err := newHVRedfish(address, user, password, thumbprint)
	if err != nil {
		fail(http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(request.Context(), 5*time.Minute)
	defer cancel()
	// Read again: the plan must still be what was approved.
	view, err := client.Read(ctx)
	if err != nil {
		fail(http.StatusBadGateway, err.Error())
		return
	}
	plan := hvRedfishPlanFor(view, bmcRequest)
	if plan.Hash != input.Hash {
		fail(http.StatusConflict, "The controller or the request changed since it was read; read it again and check the changes.")
		return
	}
	if len(plan.Blocks) > 0 {
		fail(http.StatusBadRequest, strings.Join(plan.Blocks, " "))
		return
	}
	// The Windows ISO is hashed again now, right before it is attached.
	source := hvBuildISOSource(fb)
	expected := strings.ToLower(strings.TrimSpace(fb.WindowsSHA256))
	if source == "" || expected == "" {
		fail(http.StatusBadRequest, "Type the SHA-256 Microsoft lists for the Windows Server ISO and where this computer reads it, then check it.")
		return
	}
	a.mu.Lock()
	a.appendVMwareLogLocked("Checking the Windows Server ISO " + source + " again before " + fb.ComputerName + " starts from it.")
	a.mu.Unlock()
	hashCtx, hashCancel := context.WithTimeout(context.Background(), 2*time.Hour)
	actual, err := hvBuildHashISO(hashCtx, source, nil)
	hashCancel()
	if err != nil {
		fail(http.StatusBadRequest, "The Windows Server ISO could not be read again: "+err.Error())
		return
	}
	if actual != expected {
		fail(http.StatusBadRequest, "The Windows Server ISO's SHA-256 is now "+actual+", not "+expected+". Nothing was attached.")
		return
	}
	done, err := client.Apply(ctx, view, plan, bmcRequest)
	bmcRequest.SharePass, sharePass = "", ""
	a.mu.Lock()
	if current := r.bmc[key]; current != nil {
		current.done, current.view, current.plan = done, view, plan
		current.err = ""
		if err != nil {
			current.err = err.Error()
		}
	}
	for _, line := range done {
		a.appendVMwareLogLocked(fb.ComputerName + " controller: " + line)
	}
	if err != nil {
		a.appendVMwareLogLocked(fb.ComputerName + " controller: " + err.Error())
	}
	a.mu.Unlock()
	if err != nil {
		writeJSON(response, http.StatusOK, map[string]any{"ok": false, "error": err.Error(), "done": done})
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "done": done})
}

func (a *application) handleHVBuildBMCForget(response http.ResponseWriter, request *http.Request) {
	var input struct {
		Node string `json:"node"`
	}
	if !decodeVMwareRequest(response, request, &input) {
		return
	}
	a.mu.Lock()
	a.hvBuild.firstBoot.init()
	if input.Node == "" {
		a.hvBuild.firstBoot.bmc = map[string]*hvBuildBMCSession{}
	} else {
		delete(a.hvBuild.firstBoot.bmc, strings.ToUpper(input.Node))
	}
	a.mu.Unlock()
	writeJSON(response, http.StatusOK, map[string]any{"ok": true})
}
