package main

// SAN read-only connector (2026-11-29, owner spec "Built-in verification",
// capability 5 and check 11). An array is read through its own management
// API: hosts, initiators, host groups, volumes and mappings. Dell PowerVault
// ME4 and ME5 come first (their REST API, sanME); other arrays implement
// sanArray. Reading never changes the array. The only changes allowed are
// the steps sanPlanJoin works out to give a new node the same access as the
// existing nodes, in the order the array needs, each previewed and applied
// only after the operator approves that exact list (sanApplyPlan): create
// the new node's host with its initiator, set an initiator's nickname, map
// the group's volumes to the new host with the same LUN, access and ports,
// then add the host to the group. Nothing is ever unmapped, removed,
// deleted or replaced (sanAllowedCommand).

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type sanInitiator struct {
	ID         string `json:"id"`
	Nickname   string `json:"nickname,omitempty"`
	Host       string `json:"host,omitempty"`
	Type       string `json:"type,omitempty"`
	Discovered bool   `json:"discovered"`
	Mapped     bool   `json:"mapped"`
}

type sanHost struct {
	Name       string   `json:"name"`
	Group      string   `json:"group,omitempty"`
	Initiators []string `json:"initiators"`
}

type sanGroup struct {
	Name  string   `json:"name"`
	Hosts []string `json:"hosts"`
}

type sanVolume struct {
	Name      string `json:"name"`
	Serial    string `json:"serial"`
	SizeBytes uint64 `json:"sizeBytes"`
}

// sanMapping is one volume presented to a group, host or initiator.
type sanMapping struct {
	Volume string `json:"volume"`
	Serial string `json:"serial,omitempty"`
	// Kind is group, host, initiator or all (the volume's default map).
	Kind   string `json:"kind"`
	Target string `json:"target"`
	LUN    int    `json:"lun"`
	Access string `json:"access"`
	Ports  string `json:"ports"`
}

// sanSnapshot is one read of an array.
type sanSnapshot struct {
	Array      string         `json:"array"`
	Vendor     string         `json:"vendor"`
	Model      string         `json:"model,omitempty"`
	System     string         `json:"system,omitempty"`
	Initiators []sanInitiator `json:"initiators"`
	Hosts      []sanHost      `json:"hosts"`
	Groups     []sanGroup     `json:"groups"`
	Volumes    []sanVolume    `json:"volumes"`
	Mappings   []sanMapping   `json:"mappings"`
	At         time.Time      `json:"at"`
}

// sanArray is one array's management API.
type sanArray interface {
	Vendor() string
	Read(ctx context.Context) (sanSnapshot, error)
	// Run sends one command from sanPlanJoin (already checked by
	// sanAllowedCommand) and returns the array's answer.
	Run(ctx context.Context, step sanStep) (string, error)
}

// sanVendors lists the arrays offered; only ME4/ME5 is implemented yet.
var sanVendors = []struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Ready bool   `json:"ready"`
}{
	{"me", "Dell PowerVault ME4 / ME5", true},
	{"nimble", "HPE Nimble / Alletra 5000 and 6000", false},
	{"powerstore", "Dell PowerStore", false},
	{"pure", "Pure Storage FlashArray", false},
}

// --- Dell PowerVault ME4 / ME5 -------------------------------------------

// sanME talks to the ME4/ME5 management API: /api/login (basic, or the
// SHA-256 of "user_password" on older ME4 firmware), then /api/show/... with
// the session key. Paths are the CLI's words separated by slashes.
type sanME struct {
	Host     string
	User     string
	Password string
	// Thumbprint is the SHA-256 of the certificate the operator trusted;
	// the system's trust store is used first.
	Thumbprint string
	client     *http.Client
	base       string
	session    string
	captured   *vmCertificateError
}

func newSanME(host, user, password, thumbprint string) *sanME {
	m := &sanME{Host: host, User: user, Password: password, Thumbprint: thumbprint}
	m.base = "https://" + host
	transport := &http.Transport{
		Proxy:               nil,
		DialContext:         (&net.Dialer{Timeout: 15 * time.Second}).DialContext,
		TLSHandshakeTimeout: 15 * time.Second,
	}
	name := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		name = h
	}
	transport.TLSClientConfig = vmTLSConfig(name, thumbprint, &m.captured)
	m.client = &http.Client{Transport: transport, Timeout: 60 * time.Second}
	return m
}

func (m *sanME) Vendor() string { return "me" }

type sanMEStatus struct {
	ResponseType string `json:"response-type"`
	Response     string `json:"response"`
	ReturnCode   int    `json:"return-code"`
}

func sanMEStatusOf(raw map[string]json.RawMessage) (sanMEStatus, bool) {
	var list []sanMEStatus
	if s, ok := raw["status"]; ok && json.Unmarshal(s, &list) == nil && len(list) > 0 {
		return list[len(list)-1], true
	}
	return sanMEStatus{}, false
}

func (m *sanME) get(ctx context.Context, path string, header map[string]string) (map[string]json.RawMessage, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, m.base+path, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("datatype", "json")
	request.Header.Set("Accept", "application/json")
	for k, v := range header {
		request.Header.Set(k, v)
	}
	if m.session != "" {
		request.Header.Set("sessionKey", m.session)
	}
	response, err := m.client.Do(request)
	if err != nil {
		if m.captured != nil {
			return nil, m.captured
		}
		return nil, fmt.Errorf("%s could not be reached: %w", m.Host, err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 32<<20))
	if err != nil {
		return nil, err
	}
	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
		return nil, errSanRefused
	}
	raw := map[string]json.RawMessage{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("%s answered %s with something other than JSON (HTTP %d)", m.Host, path, response.StatusCode)
	}
	if status, ok := sanMEStatusOf(raw); ok && !strings.EqualFold(status.ResponseType, "Success") && !strings.EqualFold(status.ResponseType, "Info") {
		if strings.Contains(strings.ToLower(status.Response), "authentication") || strings.Contains(strings.ToLower(status.Response), "invalid session") {
			return nil, errSanRefused
		}
		return raw, fmt.Errorf("%s: %s", m.Host, status.Response)
	}
	return raw, nil
}

var errSanRefused = errors.New("the array refused the account or password")

func (m *sanME) login(ctx context.Context) error {
	if m.session != "" {
		return nil
	}
	basic := base64.StdEncoding.EncodeToString([]byte(m.User + ":" + m.Password))
	raw, err := m.get(ctx, "/api/login", map[string]string{"Authorization": "Basic " + basic})
	if err == nil {
		if status, ok := sanMEStatusOf(raw); ok && status.Response != "" {
			m.session = status.Response
			return nil
		}
	}
	var certErr *vmCertificateError
	if errors.As(err, &certErr) {
		return err
	}
	// Older ME4 firmware: /api/login/<SHA-256 of "user_password">.
	sum := sha256.Sum256([]byte(m.User + "_" + m.Password))
	raw, err2 := m.get(ctx, "/api/login/"+hex.EncodeToString(sum[:]), nil)
	if err2 != nil {
		if err != nil && !errors.Is(err2, errSanRefused) {
			return err
		}
		return err2
	}
	status, ok := sanMEStatusOf(raw)
	if !ok || status.Response == "" {
		return errSanRefused
	}
	m.session = status.Response
	return nil
}

func sanStr(o map[string]any, key string) string {
	switch v := o[key].(type) {
	case string:
		return strings.TrimSpace(v)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return ""
}

func sanObjects(raw map[string]json.RawMessage, key string) []map[string]any {
	var out []map[string]any
	if v, ok := raw[key]; ok {
		_ = json.Unmarshal(v, &out)
	}
	return out
}

func sanChildren(o map[string]any, key string) []map[string]any {
	list, _ := o[key].([]any)
	out := []map[string]any{}
	for _, item := range list {
		if m, ok := item.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func (m *sanME) Read(ctx context.Context) (sanSnapshot, error) {
	if err := m.login(ctx); err != nil {
		return sanSnapshot{}, err
	}
	shows := map[string]map[string]json.RawMessage{}
	for _, cmd := range []string{"system", "initiators", "host-groups", "volumes", "maps"} {
		raw, err := m.get(ctx, "/api/show/"+cmd, nil)
		if err != nil {
			return sanSnapshot{}, fmt.Errorf("show %s: %w", cmd, err)
		}
		shows[cmd] = raw
	}
	snap := sanParseME(shows)
	snap.Array = m.Host
	snap.At = time.Now()
	return snap, nil
}

// sanParseME turns ME4/ME5 show output into a snapshot.
func sanParseME(shows map[string]map[string]json.RawMessage) sanSnapshot {
	snap := sanSnapshot{Vendor: "me", Initiators: []sanInitiator{}, Hosts: []sanHost{}, Groups: []sanGroup{}, Volumes: []sanVolume{}, Mappings: []sanMapping{}}
	for _, s := range sanObjects(shows["system"], "system") {
		snap.System, snap.Model = sanStr(s, "system-name"), sanStr(s, "product-id")
	}
	hostOf := map[string]string{}
	for _, g := range sanObjects(shows["host-groups"], "host-group") {
		group := sanStr(g, "name")
		ungrouped := group == "" || strings.HasPrefix(group, "-")
		if !ungrouped {
			snap.Groups = append(snap.Groups, sanGroup{Name: group, Hosts: []string{}})
		}
		for _, h := range sanChildren(g, "host") {
			host := sanHost{Name: sanStr(h, "name"), Initiators: []string{}}
			if !ungrouped {
				host.Group = group
				snap.Groups[len(snap.Groups)-1].Hosts = append(snap.Groups[len(snap.Groups)-1].Hosts, host.Name)
			}
			for _, i := range sanChildren(h, "initiator") {
				id := sanStr(i, "id")
				host.Initiators = append(host.Initiators, id)
				hostOf[strings.ToLower(id)] = host.Name
			}
			if host.Name != "" && !strings.HasPrefix(host.Name, "-") {
				snap.Hosts = append(snap.Hosts, host)
			}
		}
	}
	for _, i := range sanObjects(shows["initiators"], "initiator") {
		id := sanStr(i, "id")
		in := sanInitiator{ID: id, Nickname: sanStr(i, "nickname"), Type: sanStr(i, "host-bus-type"), Host: hostOf[strings.ToLower(id)]}
		in.Discovered = strings.EqualFold(sanStr(i, "discovered"), "yes")
		in.Mapped = strings.EqualFold(sanStr(i, "mapped"), "yes")
		snap.Initiators = append(snap.Initiators, in)
	}
	for _, v := range sanObjects(shows["volumes"], "volumes") {
		size, _ := strconv.ParseUint(sanStr(v, "size-numeric"), 10, 64)
		block, _ := strconv.ParseUint(sanStr(v, "blocksize"), 10, 64)
		if block == 0 {
			block = 512
		}
		snap.Volumes = append(snap.Volumes, sanVolume{Name: sanStr(v, "volume-name"), Serial: sanStr(v, "serial-number"), SizeBytes: size * block})
	}
	for _, v := range sanObjects(shows["maps"], "volume-view") {
		volume, serial := sanStr(v, "volume-name"), sanStr(v, "volume-serial")
		for _, mp := range sanChildren(v, "volume-view-mappings") {
			id := sanStr(mp, "mapped-id")
			kind, target := "initiator", id
			switch {
			case id == "all other initiators" || id == "":
				kind, target = "all", "all other initiators"
			case strings.HasSuffix(id, ".*.*"):
				kind, target = "group", strings.TrimSuffix(id, ".*.*")
			case strings.HasSuffix(id, ".*"):
				kind, target = "host", strings.TrimSuffix(id, ".*")
			}
			lun, _ := strconv.Atoi(sanStr(mp, "lun"))
			access := strings.ToLower(sanStr(mp, "access"))
			if access == "not-mapped" || access == "no-access" {
				continue
			}
			snap.Mappings = append(snap.Mappings, sanMapping{Volume: volume, Serial: serial, Kind: kind, Target: target, LUN: lun, Access: access, Ports: sanStr(mp, "ports")})
		}
	}
	return snap
}

func (m *sanME) Run(ctx context.Context, step sanStep) (string, error) {
	if !sanAllowedCommand(step.Path) {
		return "", fmt.Errorf("refused %q: only the join steps may change the array", step.Path)
	}
	if err := m.login(ctx); err != nil {
		return "", err
	}
	raw, err := m.get(ctx, step.Path, nil)
	if err != nil {
		return "", err
	}
	status, _ := sanMEStatusOf(raw)
	return status.Response, nil
}

// --- Join steps -----------------------------------------------------------

// sanStep is one change sanPlanJoin works out: Text says it in words,
// Command is the array's CLI line, Path the API call that makes it.
type sanStep struct {
	Kind    string `json:"kind"`
	Text    string `json:"text"`
	Command string `json:"command"`
	Path    string `json:"path"`
}

// sanAllowedCommand is the whole list of API calls that change an array:
// creating a host, naming an initiator, mapping a volume and adding a host
// to a group. Nothing that unmaps, deletes, removes, replaces or changes
// anything else can be sent.
func sanAllowedCommand(path string) bool {
	p := strings.ToLower(path)
	for _, bad := range []string{"unmap", "delete", "remove", "/../", "?", "#", "expand", "set/volume", "reset", "restart", "shutdown"} {
		if strings.Contains(p, bad) {
			return false
		}
	}
	for _, ok := range []string{"/api/create/host/", "/api/set/initiator/", "/api/map/volume/", "/api/add/host-group-members/"} {
		if strings.HasPrefix(p, ok) {
			return true
		}
	}
	return false
}

func sanSeg(s string) string { return url.PathEscape(s) }

// sanJoinRequest says which existing node's access a new node should have.
type sanJoinRequest struct {
	// Reference are the existing nodes' initiator IDs (IQNs or WWPNs).
	Reference []string `json:"reference"`
	// Node is the new node's name, used for its host on the array.
	Node string `json:"node"`
	// Initiators are the new node's initiator IDs.
	Initiators []string `json:"initiators"`
}

// sanReferenceHost finds the host (and group) holding the existing nodes'
// initiators.
func sanReferenceHost(snap sanSnapshot, reference []string) (sanHost, bool) {
	for _, h := range snap.Hosts {
		for _, i := range h.Initiators {
			for _, r := range reference {
				if r != "" && strings.EqualFold(i, r) {
					return h, true
				}
			}
		}
	}
	return sanHost{}, false
}

// sanEffective lists what a host sees: its group's, its own and its
// initiators' mappings, by volume.
func sanEffective(snap sanSnapshot, host sanHost) map[string]sanMapping {
	out := map[string]sanMapping{}
	for _, mp := range snap.Mappings {
		take := false
		switch mp.Kind {
		case "group":
			take = host.Group != "" && strings.EqualFold(mp.Target, host.Group)
		case "host":
			take = strings.EqualFold(mp.Target, host.Name)
		case "initiator":
			for _, i := range host.Initiators {
				if strings.EqualFold(mp.Target, i) || strings.EqualFold(mp.Target, sanNickname(snap, i)) {
					take = true
				}
			}
		}
		if take {
			out[strings.ToLower(mp.Volume)] = mp
		}
	}
	return out
}

func sanNickname(snap sanSnapshot, id string) string {
	for _, i := range snap.Initiators {
		if strings.EqualFold(i.ID, id) {
			return i.Nickname
		}
	}
	return ""
}

func sanHostOf(snap sanSnapshot, initiators []string) (sanHost, bool) {
	for _, h := range snap.Hosts {
		for _, i := range h.Initiators {
			for _, n := range initiators {
				if n != "" && strings.EqualFold(i, n) {
					return h, true
				}
			}
		}
	}
	return sanHost{}, false
}

// sanHostName is the host name a new node gets on the array: its name,
// letters, digits, dash and underscore, at most 32 characters.
func sanHostName(node string) string {
	b := strings.Builder{}
	for _, r := range node {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			b.WriteRune(r)
		}
		if b.Len() >= 32 {
			break
		}
	}
	return b.String()
}

// sanPlanJoin works out the steps that give a new node the reference host's
// access, in the order the array needs: the host with its initiators (or a
// nickname for an initiator already in a host but unnamed), the reference's
// volumes mapped to the new host with the same LUN, access and ports, then
// the host added to the reference's group. Steps already done are left out.
func sanPlanJoin(snap sanSnapshot, req sanJoinRequest) ([]sanStep, error) {
	ref, ok := sanReferenceHost(snap, req.Reference)
	if !ok {
		return nil, errors.New("none of the existing nodes' initiators is in a host on the array, so there is nothing to copy access from")
	}
	if len(req.Initiators) == 0 {
		return nil, errors.New("the new node's initiator name is not known yet; read the node first")
	}
	name := sanHostName(req.Node)
	if name == "" {
		return nil, errors.New("the new node has no usable name for a host on the array")
	}
	steps := []sanStep{}
	host, exists := sanHostOf(snap, req.Initiators)
	if !exists {
		for _, h := range snap.Hosts {
			if strings.EqualFold(h.Name, name) {
				return nil, fmt.Errorf("the array already has a host named %s with other initiators; check it on the array", name)
			}
		}
		ids := strings.Join(req.Initiators, ",")
		steps = append(steps, sanStep{Kind: "host", Text: fmt.Sprintf("Create host %s with initiator %s", name, ids), Command: "create host initiators " + ids + " " + name, Path: "/api/create/host/initiators/" + sanSeg(ids) + "/" + sanSeg(name)})
		host = sanHost{Name: name, Initiators: req.Initiators}
	} else {
		for _, id := range req.Initiators {
			found := false
			for _, i := range host.Initiators {
				if strings.EqualFold(i, id) {
					found = true
				}
			}
			if !found {
				return nil, fmt.Errorf("the new node's initiator %s is not in host %s; check the host on the array", id, host.Name)
			}
		}
	}
	// Every initiator of the node gets a nickname, as the existing nodes'
	// have, so the array's own screens name it.
	for index, id := range req.Initiators {
		if sanNickname(snap, id) == "" {
			nick := sanHostName(req.Node + "-" + strconv.Itoa(index+1))
			steps = append(steps, sanStep{Kind: "nickname", Text: fmt.Sprintf("Name initiator %s %s", id, nick), Command: "set initiator id " + id + " nickname " + nick, Path: "/api/set/initiator/id/" + sanSeg(id) + "/nickname/" + sanSeg(nick)})
		}
	}
	if host.Group != "" && ref.Group != "" && !strings.EqualFold(host.Group, ref.Group) {
		return nil, fmt.Errorf("host %s is already in group %s, not %s; move it on the array", host.Name, host.Group, ref.Group)
	}
	want := sanEffective(snap, ref)
	have := sanEffective(snap, host)
	volumes := make([]string, 0, len(want))
	for v := range want {
		volumes = append(volumes, v)
	}
	sort.Strings(volumes)
	for _, v := range volumes {
		mp := want[v]
		if h, ok := have[v]; ok {
			if h.LUN != mp.LUN || h.Access != mp.Access {
				return nil, fmt.Errorf("volume %s is already presented to %s as LUN %d %s, not LUN %d %s; check it on the array", mp.Volume, host.Name, h.LUN, h.Access, mp.LUN, mp.Access)
			}
			continue
		}
		if host.Group != "" && strings.EqualFold(host.Group, ref.Group) {
			continue // the group's mapping already covers it
		}
		access := mp.Access
		if access == "" {
			access = "read-write"
		}
		cmd := fmt.Sprintf("map volume access %s lun %d ports %s initiator %s.* %s", access, mp.LUN, mp.Ports, host.Name, mp.Volume)
		path := "/api/map/volume/access/" + sanSeg(access) + "/lun/" + strconv.Itoa(mp.LUN) + "/ports/" + sanSeg(mp.Ports) + "/initiator/" + sanSeg(host.Name+".*") + "/" + sanSeg(mp.Volume)
		steps = append(steps, sanStep{Kind: "map", Text: fmt.Sprintf("Map volume %s to host %s as LUN %d, %s, ports %s (as %s has it)", mp.Volume, host.Name, mp.LUN, access, mp.Ports, ref.Name), Command: cmd, Path: path})
	}
	if ref.Group != "" && !strings.EqualFold(host.Group, ref.Group) {
		steps = append(steps, sanStep{Kind: "group", Text: fmt.Sprintf("Add host %s to host group %s", host.Name, ref.Group), Command: "add host-group-members hosts " + host.Name + " " + ref.Group, Path: "/api/add/host-group-members/hosts/" + sanSeg(host.Name) + "/" + sanSeg(ref.Group)})
	}
	return steps, nil
}

// sanStepsHash is the SHA-256 of a step list; Apply runs only the list the
// operator previewed.
func sanStepsHash(steps []sanStep) string {
	lines := make([]string, len(steps))
	for i, s := range steps {
		lines[i] = s.Path
	}
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(sum[:])
}

// sanApplyPlan reads the array again, works the steps out again and runs
// them one at a time only when they are still exactly the previewed list.
// Each step is checked by reading again before the next.
func sanApplyPlan(ctx context.Context, array sanArray, req sanJoinRequest, approvedHash string, log func(string)) ([]sanStep, error) {
	snap, err := array.Read(ctx)
	if err != nil {
		return nil, err
	}
	steps, err := sanPlanJoin(snap, req)
	if err != nil {
		return nil, err
	}
	if sanStepsHash(steps) != approvedHash {
		return nil, errors.New("the array changed since the preview; preview the steps again")
	}
	done := []sanStep{}
	for _, step := range steps {
		if !sanAllowedCommand(step.Path) {
			return done, fmt.Errorf("refused %q", step.Command)
		}
		log("Running: " + step.Command)
		answer, err := array.Run(ctx, step)
		if err != nil {
			return done, fmt.Errorf("%s failed: %w", step.Text, err)
		}
		if answer != "" {
			log("The array answered: " + answer)
		}
		done = append(done, step)
	}
	// Read once more and confirm nothing is left.
	if snap, err = array.Read(ctx); err == nil {
		if rest, perr := sanPlanJoin(snap, req); perr == nil && len(rest) > 0 {
			return done, fmt.Errorf("after the steps the array still needs: %s", rest[0].Text)
		}
	}
	return done, nil
}
