package main

// Redfish virtual media for a hands-off first boot (Build Hyper-V hosts).
// The server's iDRAC, iLO or other Redfish controller is read first (power,
// boot override and its virtual media slots); then, after the operator
// approves the listed changes, the Windows Server ISO and the answer ISO are
// inserted from a network share, the next start is set to boot once from the
// virtual CD/DVD and, only when ticked, the server is powered on (or asked to
// restart gracefully). The application never ejects media it did not insert,
// never forces a power off or restart, and never changes any other setting.
// The controller account is typed, kept in memory only and sent only to that
// controller over TLS checked by vmTLSConfig (Windows trust, else the exact
// thumbprint the operator trusted). Untagged, so it is tested with a fake
// controller anywhere.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// hvRedfish is one controller connection.
type hvRedfish struct {
	base       string
	host       string
	user       string
	password   string
	thumbprint string
	client     *http.Client
	captured   *vmCertificateError
}

type hvRedfishSlot struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Path       string   `json:"path"`
	MediaTypes []string `json:"mediaTypes"`
	Inserted   bool     `json:"inserted"`
	Image      string   `json:"image"`
	Insert     string   `json:"-"`
	// Patch says the slot takes the image by PATCH (older iLO firmware has
	// no InsertMedia action).
	Patch bool `json:"-"`
}

// hvRedfishView is what was read from the controller.
type hvRedfishView struct {
	Address     string          `json:"address"`
	Vendor      string          `json:"vendor"`
	Model       string          `json:"model"`
	Serial      string          `json:"serial"`
	Power       string          `json:"power"`
	System      string          `json:"system"`
	BootTarget  string          `json:"bootTarget"`
	BootEnabled string          `json:"bootEnabled"`
	BootTargets []string        `json:"bootTargets"`
	ResetTypes  []string        `json:"resetTypes"`
	Slots       []hvRedfishSlot `json:"slots"`
	ReadAt      time.Time       `json:"readAt"`
	reset       string
}

// hvRedfishRequest is what the operator asked for.
type hvRedfishRequest struct {
	WindowsMedia string
	AnswerMedia  string
	// Power is "", "on" (only while the server is off) or "restart" (a
	// graceful restart while it is on).
	Power     string
	ShareUser string
	SharePass string
}

// hvRedfishStep is one approved change.
type hvRedfishStep struct {
	Kind  string // insert, boot, power
	Text  string
	Slot  hvRedfishSlot
	Image string
	Value string
}

// hvRedfishPlan is what Apply will do.
type hvRedfishPlan struct {
	Changes []string `json:"changes"`
	Met     []string `json:"met"`
	Blocks  []string `json:"blocks"`
	Notes   []string `json:"notes"`
	Hash    string   `json:"hash"`
	steps   []hvRedfishStep
}

var hvRedfishAddressPattern = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.-]{0,252})?(:[0-9]{1,5})?$|^\[[0-9A-Fa-f:]+\](:[0-9]{1,5})?$`)

func newHVRedfish(address, user, password, thumbprint string) (*hvRedfish, error) {
	address = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(address), "https://"), "http://"))
	address = strings.TrimRight(address, "/")
	if !hvRedfishAddressPattern.MatchString(address) {
		return nil, errors.New("type the iDRAC or iLO address (a name or IP address, optionally with :port)")
	}
	if strings.TrimSpace(user) == "" || password == "" {
		return nil, errors.New("type the controller's user name and password")
	}
	host := address
	if h, _, err := net.SplitHostPort(address); err == nil {
		host = h
	}
	r := &hvRedfish{base: "https://" + address, host: strings.Trim(host, "[]"), user: strings.TrimSpace(user), password: password, thumbprint: vmNormalizeThumbprint(thumbprint)}
	transport := &http.Transport{Proxy: nil, TLSClientConfig: vmTLSConfig(r.host, r.thumbprint, &r.captured), TLSHandshakeTimeout: 20 * time.Second, ResponseHeaderTimeout: 60 * time.Second, IdleConnTimeout: 30 * time.Second}
	r.client = &http.Client{Transport: transport, Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return r, nil
}

// do sends one request with the controller account (Basic authentication,
// so no session is left behind on the controller).
func (r *hvRedfish) do(ctx context.Context, method, path string, body any, etag string) (map[string]any, http.Header, error) {
	if !strings.HasPrefix(path, "/redfish/") {
		return nil, nil, fmt.Errorf("the controller named an address outside its Redfish service: %q", path)
	}
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, nil, err
		}
		reader = bytes.NewReader(data)
	}
	request, err := http.NewRequestWithContext(ctx, method, r.base+path, reader)
	if err != nil {
		return nil, nil, err
	}
	request.SetBasicAuth(r.user, r.password)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("OData-Version", "4.0")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if etag != "" {
		request.Header.Set("If-Match", etag)
	}
	response, err := r.client.Do(request)
	if err != nil {
		if r.captured != nil {
			return nil, nil, r.captured
		}
		return nil, nil, fmt.Errorf("%s did not answer: %v", r.host, err)
	}
	defer response.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
		return nil, nil, fmt.Errorf("%s refused the user name or password (HTTP %d)", r.host, response.StatusCode)
	}
	if response.StatusCode >= 300 {
		return nil, nil, fmt.Errorf("%s answered HTTP %d to %s %s: %s", r.host, response.StatusCode, method, path, hvRedfishMessage(data))
	}
	out := map[string]any{}
	if len(bytes.TrimSpace(data)) > 0 {
		if err := json.Unmarshal(data, &out); err != nil {
			return nil, nil, fmt.Errorf("%s answered %s with something that is not Redfish JSON", r.host, path)
		}
	}
	return out, response.Header, nil
}

// hvRedfishMessage is the controller's own error text.
func hvRedfishMessage(data []byte) string {
	var body struct {
		Error struct {
			Message  string `json:"message"`
			Extended []struct {
				Message string `json:"Message"`
			} `json:"@Message.ExtendedInfo"`
		} `json:"error"`
	}
	if json.Unmarshal(data, &body) == nil {
		parts := []string{}
		for _, item := range body.Error.Extended {
			if item.Message != "" {
				parts = append(parts, item.Message)
			}
		}
		if len(parts) == 0 && body.Error.Message != "" {
			parts = append(parts, body.Error.Message)
		}
		if len(parts) > 0 {
			return strings.Join(parts, " ")
		}
	}
	text := strings.TrimSpace(string(data))
	if len(text) > 300 {
		text = text[:300]
	}
	return text
}

func rfString(m map[string]any, keys ...string) string {
	var current any = m
	for _, key := range keys {
		next, ok := current.(map[string]any)
		if !ok {
			return ""
		}
		current = next[key]
	}
	value, _ := current.(string)
	return value
}

func rfStrings(value any) []string {
	out := []string{}
	if list, ok := value.([]any); ok {
		for _, item := range list {
			if text, ok := item.(string); ok {
				out = append(out, text)
			}
		}
	}
	return out
}

func rfMembers(m map[string]any) []string {
	out := []string{}
	if list, ok := m["Members"].([]any); ok {
		for _, item := range list {
			if member, ok := item.(map[string]any); ok {
				if id, ok := member["@odata.id"].(string); ok {
					out = append(out, id)
				}
			}
		}
	}
	return out
}

// Read reads the controller. It changes nothing.
func (r *hvRedfish) Read(ctx context.Context) (hvRedfishView, error) {
	view := hvRedfishView{Address: r.host, Slots: []hvRedfishSlot{}, BootTargets: []string{}, ResetTypes: []string{}, ReadAt: time.Now().UTC()}
	root, _, err := r.do(ctx, http.MethodGet, "/redfish/v1/", nil, "")
	if err != nil {
		return view, err
	}
	view.Vendor = rfString(root, "Vendor")
	if oem, ok := root["Oem"].(map[string]any); ok && view.Vendor == "" {
		for key := range oem {
			view.Vendor = key
		}
	}
	systemsPath := rfString(root, "Systems", "@odata.id")
	managersPath := rfString(root, "Managers", "@odata.id")
	if systemsPath == "" {
		return view, errors.New("the controller lists no computer system in its Redfish service")
	}
	systems, _, err := r.do(ctx, http.MethodGet, systemsPath, nil, "")
	if err != nil {
		return view, err
	}
	members := rfMembers(systems)
	if len(members) != 1 {
		return view, fmt.Errorf("the controller lists %d computer systems; this works only with a controller of one server", len(members))
	}
	view.System = members[0]
	system, _, err := r.do(ctx, http.MethodGet, view.System, nil, "")
	if err != nil {
		return view, err
	}
	if view.Vendor == "" {
		view.Vendor = rfString(system, "Manufacturer")
	}
	view.Model = strings.TrimSpace(rfString(system, "Manufacturer") + " " + rfString(system, "Model"))
	view.Serial = rfString(system, "SerialNumber")
	view.Power = rfString(system, "PowerState")
	view.BootTarget = rfString(system, "Boot", "BootSourceOverrideTarget")
	view.BootEnabled = rfString(system, "Boot", "BootSourceOverrideEnabled")
	if boot, ok := system["Boot"].(map[string]any); ok {
		view.BootTargets = rfStrings(boot["BootSourceOverrideTarget@Redfish.AllowableValues"])
	}
	if actions, ok := system["Actions"].(map[string]any); ok {
		if reset, ok := actions["#ComputerSystem.Reset"].(map[string]any); ok {
			view.reset, _ = reset["target"].(string)
			view.ResetTypes = rfStrings(reset["ResetType@Redfish.AllowableValues"])
		}
	}
	collections := []string{}
	if path := rfString(system, "VirtualMedia", "@odata.id"); path != "" {
		collections = append(collections, path)
	}
	if managersPath != "" {
		if managers, _, err := r.do(ctx, http.MethodGet, managersPath, nil, ""); err == nil {
			for _, member := range rfMembers(managers) {
				if manager, _, err := r.do(ctx, http.MethodGet, member, nil, ""); err == nil {
					if path := rfString(manager, "VirtualMedia", "@odata.id"); path != "" && !hvBuildContains(collections, path) {
						collections = append(collections, path)
					}
				}
			}
		}
	}
	for _, path := range collections {
		collection, _, err := r.do(ctx, http.MethodGet, path, nil, "")
		if err != nil {
			continue
		}
		for _, member := range rfMembers(collection) {
			slot, _, err := r.do(ctx, http.MethodGet, member, nil, "")
			if err != nil {
				continue
			}
			item := hvRedfishSlot{ID: rfString(slot, "Id"), Name: rfString(slot, "Name"), Path: member, MediaTypes: rfStrings(slot["MediaTypes"]), Image: rfString(slot, "Image")}
			item.Inserted, _ = slot["Inserted"].(bool)
			if actions, ok := slot["Actions"].(map[string]any); ok {
				if insert, ok := actions["#VirtualMedia.InsertMedia"].(map[string]any); ok {
					item.Insert, _ = insert["target"].(string)
				}
			}
			if item.Insert == "" {
				item.Patch = true
			}
			view.Slots = append(view.Slots, item)
		}
		if len(view.Slots) > 0 {
			break
		}
	}
	if len(view.Slots) > 16 {
		view.Slots = view.Slots[:16]
	}
	return view, nil
}

func hvRedfishIsCD(slot hvRedfishSlot) bool {
	for _, kind := range slot.MediaTypes {
		if strings.EqualFold(kind, "CD") || strings.EqualFold(kind, "DVD") {
			return true
		}
	}
	return false
}

// hvRedfishImage turns a UNC path into the form controllers take for CIFS
// shares (//server/share/file.iso), and says whether it is CIFS.
func hvRedfishImage(media string) (string, bool, error) {
	media = strings.TrimSpace(media)
	switch {
	case strings.HasPrefix(media, `\\`):
		return strings.ReplaceAll(media, `\`, "/"), true, nil
	case strings.HasPrefix(strings.ToLower(media), "https://") || strings.HasPrefix(strings.ToLower(media), "http://"):
		if _, err := url.ParseRequestURI(media); err != nil {
			return "", false, fmt.Errorf("%q is not a valid address", media)
		}
		return media, false, nil
	}
	return "", false, fmt.Errorf("%q is not a share path (\\\\server\\share\\file.iso) or an http(s) address the controller can reach", media)
}

func hvRedfishSameImage(a, b string) bool {
	norm := func(v string) string { return strings.ToLower(strings.TrimSpace(strings.ReplaceAll(v, `\`, "/"))) }
	return norm(a) != "" && norm(a) == norm(b)
}

// hvRedfishPlanFor works out the changes. It changes nothing.
func hvRedfishPlanFor(view hvRedfishView, request hvRedfishRequest) hvRedfishPlan {
	plan := hvRedfishPlan{Changes: []string{}, Met: []string{}, Blocks: []string{}, Notes: []string{}}
	hpe := strings.Contains(strings.ToLower(view.Vendor), "hpe") || strings.Contains(strings.ToLower(view.Vendor), "hewlett")
	used := map[string]bool{}
	place := func(what, media string) {
		if strings.TrimSpace(media) == "" {
			plan.Blocks = append(plan.Blocks, "Say where the controller finds the "+what+" (a share path or an http(s) address).")
			return
		}
		image, cifs, err := hvRedfishImage(media)
		if err != nil {
			plan.Blocks = append(plan.Blocks, err.Error())
			return
		}
		if cifs && hpe {
			plan.Blocks = append(plan.Blocks, "iLO attaches images only from an http(s) address; put the "+what+" on a web server the iLO can reach and give that address.")
			return
		}
		for _, slot := range view.Slots {
			if used[slot.Path] || !hvRedfishIsCD(slot) {
				continue
			}
			if slot.Inserted && hvRedfishSameImage(slot.Image, image) {
				used[slot.Path] = true
				plan.Met = append(plan.Met, "The "+what+" is already in "+slot.Name+".")
				return
			}
		}
		for _, slot := range view.Slots {
			if used[slot.Path] || !hvRedfishIsCD(slot) {
				continue
			}
			if slot.Inserted {
				continue
			}
			used[slot.Path] = true
			text := "Insert the " + what + " " + media + " into " + firstNonEmpty(slot.Name, slot.ID) + " (read only)"
			if cifs {
				text += " from the share" + map[bool]string{true: " as " + request.ShareUser, false: ""}[request.ShareUser != ""]
			}
			plan.Changes = append(plan.Changes, text+".")
			plan.steps = append(plan.steps, hvRedfishStep{Kind: "insert", Text: text + ".", Slot: slot, Image: image, Value: map[bool]string{true: "CIFS", false: ""}[cifs]})
			return
		}
		busy := []string{}
		for _, slot := range view.Slots {
			if slot.Inserted && hvRedfishIsCD(slot) && !used[slot.Path] {
				busy = append(busy, firstNonEmpty(slot.Name, slot.ID)+" holds "+slot.Image)
			}
		}
		if len(busy) > 0 {
			plan.Blocks = append(plan.Blocks, "No free CD/DVD slot for the "+what+": "+strings.Join(busy, "; ")+". Eject it in the controller first; the application never ejects media it did not insert.")
		} else {
			plan.Blocks = append(plan.Blocks, "The controller has no free CD/DVD slot for the "+what+". Attach it another way (a second virtual CD/DVD in the controller's console, or a USB key), or attach only the Windows ISO here.")
		}
	}
	place("Windows Server ISO", request.WindowsMedia)
	if strings.TrimSpace(request.AnswerMedia) != "" {
		place("answer ISO", request.AnswerMedia)
	} else {
		plan.Notes = append(plan.Notes, "Only the Windows Server ISO is attached here; attach the answer ISO another way before the server starts setup.")
	}
	if len(view.BootTargets) > 0 && !hvBuildContains(view.BootTargets, "Cd") {
		plan.Blocks = append(plan.Blocks, "The controller does not offer a one-time boot from CD/DVD ("+strings.Join(view.BootTargets, ", ")+").")
	} else if strings.EqualFold(view.BootTarget, "Cd") && strings.EqualFold(view.BootEnabled, "Once") {
		plan.Met = append(plan.Met, "The next start already boots once from the virtual CD/DVD.")
	} else {
		text := "Start once from the virtual CD/DVD at the next start (later starts boot as before)."
		plan.Changes = append(plan.Changes, text)
		plan.steps = append(plan.steps, hvRedfishStep{Kind: "boot", Text: text})
	}
	switch request.Power {
	case "on":
		if !strings.EqualFold(view.Power, "Off") {
			plan.Blocks = append(plan.Blocks, "Power on is only for a server that is off; it is "+firstNonEmpty(view.Power, "in an unknown state")+".")
		} else if len(view.ResetTypes) > 0 && !hvBuildContains(view.ResetTypes, "On") {
			plan.Blocks = append(plan.Blocks, "The controller does not offer power on.")
		} else {
			text := "Power on the server, so it starts Windows Setup."
			plan.Changes = append(plan.Changes, text)
			plan.steps = append(plan.steps, hvRedfishStep{Kind: "power", Text: text, Value: "On"})
		}
	case "restart":
		if !strings.EqualFold(view.Power, "On") {
			plan.Blocks = append(plan.Blocks, "Restart is only for a server that is on; it is "+firstNonEmpty(view.Power, "in an unknown state")+".")
		} else if !hvBuildContains(view.ResetTypes, "GracefulRestart") {
			plan.Blocks = append(plan.Blocks, "The controller offers no graceful restart ("+strings.Join(view.ResetTypes, ", ")+"); the application never forces one. Restart the server yourself.")
		} else {
			text := "Ask the server to restart gracefully, so it starts Windows Setup. Anything still running on it stops."
			plan.Changes = append(plan.Changes, text)
			plan.steps = append(plan.steps, hvRedfishStep{Kind: "power", Text: text, Value: "GracefulRestart"})
		}
	case "":
		plan.Notes = append(plan.Notes, "The server is "+firstNonEmpty(view.Power, "in an unknown state")+" and is not started here: start it yourself when you are ready.")
	default:
		plan.Blocks = append(plan.Blocks, "Choose whether to start the server.")
	}
	h := sha256.New()
	h.Write([]byte(view.Address + "\n" + view.System + "\n" + strings.Join(plan.Changes, "\n")))
	plan.Hash = hex.EncodeToString(h.Sum(nil))
	return plan
}

// Apply makes the planned changes in order and stops at the first failure.
// It returns what was done.
func (r *hvRedfish) Apply(ctx context.Context, view hvRedfishView, plan hvRedfishPlan, request hvRedfishRequest) ([]string, error) {
	done := []string{}
	for _, step := range plan.steps {
		var err error
		switch step.Kind {
		case "insert":
			body := map[string]any{"Image": step.Image, "Inserted": true, "WriteProtected": true}
			if step.Value == "CIFS" {
				body["TransferProtocolType"] = "CIFS"
				if request.ShareUser != "" {
					body["UserName"] = request.ShareUser
					body["Password"] = request.SharePass
				}
			}
			if step.Slot.Patch {
				_, _, err = r.do(ctx, http.MethodPatch, step.Slot.Path, body, "")
			} else {
				_, _, err = r.do(ctx, http.MethodPost, step.Slot.Insert, body, "")
			}
		case "boot":
			_, header, getErr := r.do(ctx, http.MethodGet, view.System, nil, "")
			etag := ""
			if getErr == nil {
				etag = header.Get("ETag")
			}
			_, _, err = r.do(ctx, http.MethodPatch, view.System, map[string]any{"Boot": map[string]any{"BootSourceOverrideTarget": "Cd", "BootSourceOverrideEnabled": "Once"}}, etag)
		case "power":
			if view.reset == "" {
				err = errors.New("the controller lists no reset action")
			} else {
				_, _, err = r.do(ctx, http.MethodPost, view.reset, map[string]any{"ResetType": step.Value}, "")
			}
		}
		if err != nil {
			return done, fmt.Errorf("%s failed: %v", strings.TrimSuffix(step.Text, "."), err)
		}
		done = append(done, step.Text)
	}
	return done, nil
}
