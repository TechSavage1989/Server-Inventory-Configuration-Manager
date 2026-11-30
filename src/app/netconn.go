package main

// The connectors' settings and runtime: which switches and arrays the
// operator connected, their reads, and the check sources "switch" and "san"
// that checks 5 and 11 read. Passwords are kept only in Windows Credential
// Manager (connCredStore, credman_windows.go), under one generic credential
// per connector for the current Windows user on this computer; the settings
// file Settings\connectors.json holds hosts, operating systems, user names,
// the trusted SSH host key fingerprint and certificate thumbprint, never a
// password, and no plan file holds any of it.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

// connCredStore keeps connector passwords. Kind is "switch" or "san".
type connCredStore interface {
	Save(kind, host, user, password string) error
	Load(kind, host string) (user, password string, ok bool, err error)
	Delete(kind, host string) error
}

// connCredTarget is the Credential Manager target name of a connector.
func connCredTarget(kind, host string) string {
	return "Server Inventory and Migration Manager/" + kind + "/" + strings.ToLower(strings.TrimSpace(host))
}

// connMemoryStore is a connCredStore in memory, for tests.
type connMemoryStore struct {
	mu    sync.Mutex
	items map[string][2]string
}

func (s *connMemoryStore) Save(kind, host, user, password string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.items == nil {
		s.items = map[string][2]string{}
	}
	s.items[connCredTarget(kind, host)] = [2]string{user, password}
	return nil
}

func (s *connMemoryStore) Load(kind, host string) (string, string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.items[connCredTarget(kind, host)]
	return v[0], v[1], ok, nil
}

func (s *connMemoryStore) Delete(kind, host string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.items, connCredTarget(kind, host))
	return nil
}

type connSwitch struct {
	Host    string `json:"host"`
	Port    int    `json:"port,omitempty"`
	Vendor  string `json:"vendor"`
	User    string `json:"user"`
	HostKey string `json:"hostKey"`
}

type connArray struct {
	Host       string `json:"host"`
	Vendor     string `json:"vendor"`
	User       string `json:"user"`
	Thumbprint string `json:"thumbprint"`
}

type connSettings struct {
	Switches []connSwitch `json:"switches"`
	Arrays   []connArray  `json:"arrays"`
}

// connSwitchState is what the page sees of one switch.
type connSwitchState struct {
	connSwitch
	Label   string    `json:"label"`
	Saved   bool      `json:"saved"`
	ReadAt  time.Time `json:"readAt,omitempty"`
	Error   string    `json:"error,omitempty"`
	Ports   int       `json:"ports"`
	MACs    int       `json:"macs"`
	LLDP    int       `json:"lldp"`
	Notes   []string  `json:"notes,omitempty"`
	Command []string  `json:"commands,omitempty"`
}

type connArrayState struct {
	connArray
	Label   string    `json:"label"`
	Saved   bool      `json:"saved"`
	ReadAt  time.Time `json:"readAt,omitempty"`
	Error   string    `json:"error,omitempty"`
	System  string    `json:"system,omitempty"`
	Model   string    `json:"model,omitempty"`
	Hosts   int       `json:"hosts"`
	Groups  int       `json:"groups"`
	Volumes int       `json:"volumes"`
}

type connView struct {
	Vendors      []swVendor        `json:"switchVendors"`
	ArrayVendors any               `json:"arrayVendors"`
	Switches     []connSwitchState `json:"switches"`
	Arrays       []connArrayState  `json:"arrays"`
	Log          []string          `json:"log"`
	Busy         string            `json:"busy,omitempty"`
}

// connManager holds the connectors.
type connManager struct {
	mu       sync.Mutex
	path     string
	store    connCredStore
	settings connSettings
	views    map[string]swView
	viewErr  map[string]string
	viewAt   map[string]time.Time
	sent     map[string][]string
	snaps    map[string]sanSnapshot
	snapErr  map[string]string
	busy     string
	log      []string
	// readSwitch and openArray are replaced by tests.
	readSwitch func(ctx context.Context, target replSSHTarget, vendor string) (swRaw, []string, error)
	openArray  func(a connArray, password string) (sanArray, error)
	// joinFor gives the SAN join request for a node label (set by the
	// Windows side from Build Hyper-V hosts' plan and node reads).
	joinFor func(node string) (sanJoinRequest, error)
	// pending is the last SAN preview per node, by array.
	pending map[string]sanPreview
}

type sanPreview struct {
	Array string         `json:"array"`
	Node  string         `json:"node"`
	Req   sanJoinRequest `json:"request"`
	Steps []sanStep      `json:"steps"`
	Hash  string         `json:"hash"`
	At    time.Time      `json:"at"`
}

// connCacheFor is how long a read serves the checks before it is read again.
const connCacheFor = 90 * time.Second

func newConnManager(path string, store connCredStore) *connManager {
	m := &connManager{path: path, store: store, views: map[string]swView{}, viewErr: map[string]string{}, viewAt: map[string]time.Time{}, sent: map[string][]string{}, snaps: map[string]sanSnapshot{}, snapErr: map[string]string{}, pending: map[string]sanPreview{}}
	m.readSwitch = swReadSwitch
	m.openArray = func(a connArray, password string) (sanArray, error) {
		if a.Vendor != "me" {
			return nil, errors.New("only Dell PowerVault ME4 and ME5 can be read yet")
		}
		return newSanME(a.Host, a.User, password, a.Thumbprint), nil
	}
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &m.settings)
	}
	return m
}

func (m *connManager) saveLocked() error {
	if m.path == "" {
		return nil
	}
	data, err := json.MarshalIndent(m.settings, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(m.path), 0o700); err != nil {
		return err
	}
	temp := m.path + ".tmp"
	if err := os.WriteFile(temp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(temp, m.path)
}

func (m *connManager) logf(format string, args ...any) {
	line := time.Now().Format("15:04:05") + "  " + fmt.Sprintf(format, args...)
	m.log = append(m.log, line)
	if len(m.log) > 200 {
		m.log = m.log[len(m.log)-200:]
	}
}

var connHostPattern = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.\-]{0,252})$|^\[?[0-9A-Fa-f:]+\]?$`)

// connCleanHost accepts a DNS name or an address, with an optional :port.
func connCleanHost(text string) (string, int, error) {
	text = strings.TrimSpace(text)
	host, port := text, 0
	if h, p, err := net.SplitHostPort(text); err == nil {
		n, perr := strconv.Atoi(p)
		if perr != nil || n < 1 || n > 65535 {
			return "", 0, errors.New("the port is not a number from 1 to 65535")
		}
		host, port = h, n
	}
	if host == "" || !connHostPattern.MatchString(host) {
		return "", 0, errors.New("type the switch or array's name or address")
	}
	return host, port, nil
}

func (m *connManager) findSwitchLocked(host string) int {
	for i, s := range m.settings.Switches {
		if strings.EqualFold(s.Host, host) {
			return i
		}
	}
	return -1
}

func (m *connManager) findArrayLocked(host string) int {
	for i, a := range m.settings.Arrays {
		if strings.EqualFold(a.Host, host) {
			return i
		}
	}
	return -1
}

// connRequest is every connector request's body.
type connRequest struct {
	Host       string `json:"host"`
	Vendor     string `json:"vendor"`
	User       string `json:"user"`
	Password   string `json:"password"`
	HostKey    string `json:"hostKey"`
	Thumbprint string `json:"thumbprint"`
	// SAN apply: Target is the check result's target, Hash the previewed
	// steps' hash and Confirm the node's name.
	Target  string `json:"target"`
	FixID   string `json:"fixId"`
	Hash    string `json:"hash"`
	Confirm string `json:"confirm"`
}

// connAnswer is a connector response's extra fields.
type connAnswer struct {
	OK       bool         `json:"ok"`
	Error    string       `json:"error,omitempty"`
	Trust    string       `json:"trust,omitempty"`
	Changed  bool         `json:"changed,omitempty"`
	Preview  *sanPreview  `json:"preview,omitempty"`
	Done     []sanStep    `json:"done,omitempty"`
	View     *swView      `json:"view,omitempty"`
	Snapshot *sanSnapshot `json:"snapshot,omitempty"`
	State    connView     `json:"connectors"`
}

// connectSwitch reads a switch with the typed (or saved) password and,
// when the read works, keeps its settings and the password.
func (m *connManager) connectSwitch(ctx context.Context, req connRequest) connAnswer {
	host, port, err := connCleanHost(req.Host)
	if err != nil {
		return connAnswer{Error: err.Error()}
	}
	if _, ok := swVendorByID(req.Vendor); !ok {
		return connAnswer{Error: "Choose the switch's operating system."}
	}
	m.mu.Lock()
	index := m.findSwitchLocked(host)
	saved := connSwitch{}
	if index >= 0 {
		saved = m.settings.Switches[index]
	}
	m.mu.Unlock()
	user, password := strings.TrimSpace(req.User), req.Password
	if password == "" {
		storedUser, storedPassword, ok, _ := m.store.Load("switch", host)
		if ok && (user == "" || strings.EqualFold(user, storedUser)) {
			user, password = storedUser, storedPassword
		}
	}
	if user == "" || password == "" {
		return connAnswer{Error: "Type the switch account and its password."}
	}
	hostKey := strings.TrimSpace(req.HostKey)
	if hostKey == "" {
		hostKey = saved.HostKey
	}
	sw := connSwitch{Host: host, Port: port, Vendor: req.Vendor, User: user, HostKey: hostKey}
	view, sent, err := m.readOne(ctx, sw, password)
	var untrusted *replUntrustedHostKey
	if errors.As(err, &untrusted) {
		return connAnswer{Error: err.Error(), Trust: untrusted.Fingerprint, Changed: untrusted.Changed}
	}
	if err != nil {
		return connAnswer{Error: err.Error()}
	}
	if err := m.store.Save("switch", host, user, password); err != nil {
		return connAnswer{Error: "The switch was read, but its password could not be kept in Windows Credential Manager: " + err.Error()}
	}
	m.mu.Lock()
	if index = m.findSwitchLocked(host); index >= 0 {
		m.settings.Switches[index] = sw
	} else {
		m.settings.Switches = append(m.settings.Switches, sw)
	}
	_ = m.saveLocked()
	m.sent[host] = sent
	m.mu.Unlock()
	return connAnswer{OK: true, View: &view}
}

func (m *connManager) readOne(ctx context.Context, sw connSwitch, password string) (swView, []string, error) {
	m.mu.Lock()
	m.busy = "Reading " + sw.Host
	m.logf("Reading switch %s (%s) as %s", sw.Host, sw.Vendor, sw.User)
	m.mu.Unlock()
	readCtx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	raw, sent, err := m.readSwitch(readCtx, replSSHTarget{Host: sw.Host, Port: sw.Port, User: sw.User, Password: password, HostKey: sw.HostKey}, sw.Vendor)
	var view swView
	if err == nil {
		view, err = swParse(sw.Vendor, sw.Host, raw)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.busy = ""
	if err != nil {
		m.viewErr[strings.ToLower(sw.Host)] = replSSHScrub(err.Error(), password)
		m.logf("Switch %s: %s", sw.Host, m.viewErr[strings.ToLower(sw.Host)])
		var untrusted *replUntrustedHostKey
		if errors.As(err, &untrusted) {
			return swView{}, sent, untrusted
		}
		return swView{}, sent, errors.New(m.viewErr[strings.ToLower(sw.Host)])
	}
	key := strings.ToLower(sw.Host)
	m.views[key], m.viewAt[key] = view, time.Now()
	delete(m.viewErr, key)
	m.logf("Switch %s: %d ports, %d MAC entries, %d LLDP neighbours", sw.Host, len(view.Ports), len(view.MACs), len(view.LLDP))
	return view, sent, nil
}

// switchSnapshot is the "switch" check source: every saved switch, read
// again when its last read is older than connCacheFor.
func (m *connManager) switchSnapshot(ctx context.Context) (any, error) {
	m.mu.Lock()
	switches := append([]connSwitch(nil), m.settings.Switches...)
	m.mu.Unlock()
	if len(switches) == 0 {
		return nil, errors.New("no switch is connected")
	}
	snap := swSnapshot{Errors: map[string]string{}}
	for _, sw := range switches {
		key := strings.ToLower(sw.Host)
		m.mu.Lock()
		view, fresh := m.views[key], time.Since(m.viewAt[key]) < connCacheFor
		m.mu.Unlock()
		if !fresh {
			_, password, ok, err := m.store.Load("switch", sw.Host)
			if err != nil || !ok {
				snap.Errors[sw.Host] = "its password is not in Windows Credential Manager; connect it again"
				continue
			}
			v, _, rerr := m.readOne(ctx, sw, password)
			if rerr != nil {
				snap.Errors[sw.Host] = rerr.Error()
				continue
			}
			view = v
		}
		snap.Views = append(snap.Views, view)
	}
	if len(snap.Errors) == 0 {
		snap.Errors = nil
	}
	return snap, nil
}

func (m *connManager) forget(kind, host string) connAnswer {
	host = strings.TrimSpace(host)
	m.mu.Lock()
	defer m.mu.Unlock()
	switch kind {
	case "switch":
		if i := m.findSwitchLocked(host); i >= 0 {
			m.settings.Switches = append(m.settings.Switches[:i], m.settings.Switches[i+1:]...)
		}
		delete(m.views, strings.ToLower(host))
		delete(m.viewErr, strings.ToLower(host))
	case "san":
		if i := m.findArrayLocked(host); i >= 0 {
			m.settings.Arrays = append(m.settings.Arrays[:i], m.settings.Arrays[i+1:]...)
		}
		delete(m.snaps, strings.ToLower(host))
		delete(m.snapErr, strings.ToLower(host))
		delete(m.pending, strings.ToLower(host))
	default:
		return connAnswer{Error: "Nothing to forget."}
	}
	_ = m.store.Delete(kind, host)
	_ = m.saveLocked()
	m.logf("Forgot %s %s and removed its password from Windows Credential Manager", kind, host)
	return connAnswer{OK: true}
}

// --- arrays ----------------------------------------------------------------

func (m *connManager) connectArray(ctx context.Context, req connRequest) connAnswer {
	host, port, err := connCleanHost(req.Host)
	if err != nil {
		return connAnswer{Error: err.Error()}
	}
	if port > 0 {
		host = net.JoinHostPort(host, strconv.Itoa(port))
	}
	vendor := req.Vendor
	if vendor == "" {
		vendor = "me"
	}
	m.mu.Lock()
	saved := connArray{}
	if i := m.findArrayLocked(host); i >= 0 {
		saved = m.settings.Arrays[i]
	}
	m.mu.Unlock()
	user, password := strings.TrimSpace(req.User), req.Password
	if password == "" {
		storedUser, storedPassword, ok, _ := m.store.Load("san", host)
		if ok && (user == "" || strings.EqualFold(user, storedUser)) {
			user, password = storedUser, storedPassword
		}
	}
	if user == "" || password == "" {
		return connAnswer{Error: "Type the array account and its password."}
	}
	thumb := strings.TrimSpace(req.Thumbprint)
	if thumb == "" {
		thumb = saved.Thumbprint
	}
	a := connArray{Host: host, Vendor: vendor, User: user, Thumbprint: thumb}
	snap, err := m.readArray(ctx, a, password)
	var certErr *vmCertificateError
	if errors.As(err, &certErr) {
		return connAnswer{Error: "The array's certificate is not trusted by this computer.", Trust: certErr.Thumbprint, Changed: certErr.Mismatch}
	}
	if err != nil {
		return connAnswer{Error: err.Error()}
	}
	if err := m.store.Save("san", host, user, password); err != nil {
		return connAnswer{Error: "The array was read, but its password could not be kept in Windows Credential Manager: " + err.Error()}
	}
	m.mu.Lock()
	if i := m.findArrayLocked(host); i >= 0 {
		m.settings.Arrays[i] = a
	} else {
		m.settings.Arrays = append(m.settings.Arrays, a)
	}
	_ = m.saveLocked()
	m.mu.Unlock()
	return connAnswer{OK: true, Snapshot: &snap}
}

func (m *connManager) arrayFor(a connArray, password string) (sanArray, error) {
	return m.openArray(a, password)
}

func (m *connManager) readArray(ctx context.Context, a connArray, password string) (sanSnapshot, error) {
	m.mu.Lock()
	m.busy = "Reading " + a.Host
	m.logf("Reading array %s as %s", a.Host, a.User)
	m.mu.Unlock()
	array, err := m.arrayFor(a, password)
	var snap sanSnapshot
	if err == nil {
		readCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		snap, err = array.Read(readCtx)
		cancel()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.busy = ""
	key := strings.ToLower(a.Host)
	if err != nil {
		var certErr *vmCertificateError
		if !errors.As(err, &certErr) {
			m.snapErr[key] = replSSHScrub(err.Error(), password)
			m.logf("Array %s: %s", a.Host, m.snapErr[key])
			return sanSnapshot{}, errors.New(m.snapErr[key])
		}
		return sanSnapshot{}, err
	}
	snap.Array = a.Host
	m.snaps[key] = snap
	delete(m.snapErr, key)
	m.logf("Array %s: %d hosts, %d host groups, %d volumes, %d mappings", a.Host, len(snap.Hosts), len(snap.Groups), len(snap.Volumes), len(snap.Mappings))
	return snap, nil
}

// sanSnapshotSource is the "san" check source.
func (m *connManager) sanSnapshotSource(ctx context.Context) (any, error) {
	m.mu.Lock()
	arrays := append([]connArray(nil), m.settings.Arrays...)
	m.mu.Unlock()
	if len(arrays) == 0 {
		return nil, errors.New("no array is connected")
	}
	out := sanCheckSource{Errors: map[string]string{}}
	for _, a := range arrays {
		m.mu.Lock()
		snap, fresh := m.snaps[strings.ToLower(a.Host)], false
		fresh = !snap.At.IsZero() && time.Since(snap.At) < connCacheFor
		m.mu.Unlock()
		if !fresh {
			_, password, ok, err := m.store.Load("san", a.Host)
			if err != nil || !ok {
				out.Errors[a.Host] = "its password is not in Windows Credential Manager; connect it again"
				continue
			}
			s, rerr := m.readArray(ctx, a, password)
			if rerr != nil {
				out.Errors[a.Host] = rerr.Error()
				continue
			}
			snap = s
		}
		out.Snapshots = append(out.Snapshots, snap)
	}
	if len(out.Errors) == 0 {
		out.Errors = nil
	}
	return out, nil
}

// sanSplitTarget reads a check 11 target, "<node label> on <array>".
func sanSplitTarget(target string) (node, array string, ok bool) {
	i := strings.LastIndex(target, " on ")
	if i <= 0 {
		return "", "", false
	}
	return strings.TrimSpace(target[:i]), strings.TrimSpace(target[i+4:]), true
}

// sanApply previews (no hash) or applies (with the previewed hash and the
// node's name as confirmation) the join steps for one node.
func (m *connManager) sanApply(ctx context.Context, req connRequest) connAnswer {
	node, host, ok := sanSplitTarget(req.Target)
	if !ok {
		return connAnswer{Error: "The request names no node and array."}
	}
	m.mu.Lock()
	index := m.findArrayLocked(host)
	var a connArray
	if index >= 0 {
		a = m.settings.Arrays[index]
	}
	joinFor := m.joinFor
	m.mu.Unlock()
	if index < 0 {
		return connAnswer{Error: "That array is not connected."}
	}
	if joinFor == nil {
		return connAnswer{Error: "Open Build Hyper-V hosts and read the nodes first."}
	}
	join, err := joinFor(node)
	if err != nil {
		return connAnswer{Error: err.Error()}
	}
	_, password, found, err := m.store.Load("san", a.Host)
	if err != nil || !found {
		return connAnswer{Error: "The array's password is not in Windows Credential Manager; connect the array again."}
	}
	array, err := m.arrayFor(a, password)
	if err != nil {
		return connAnswer{Error: err.Error()}
	}
	key := strings.ToLower(a.Host) + "|" + strings.ToLower(node)
	if req.Hash == "" {
		snap, err := array.Read(ctx)
		if err != nil {
			return connAnswer{Error: replSSHScrub(err.Error(), password)}
		}
		steps, err := sanPlanJoin(snap, join)
		if err != nil {
			return connAnswer{Error: err.Error()}
		}
		preview := sanPreview{Array: a.Host, Node: node, Req: join, Steps: steps, Hash: sanStepsHash(steps), At: time.Now()}
		m.mu.Lock()
		m.pending[key] = preview
		m.logf("Previewed %d step(s) on %s for %s", len(steps), a.Host, node)
		m.mu.Unlock()
		return connAnswer{OK: true, Preview: &preview}
	}
	m.mu.Lock()
	preview, havePreview := m.pending[key]
	m.mu.Unlock()
	if !havePreview || preview.Hash != req.Hash || time.Since(preview.At) > 30*time.Minute {
		return connAnswer{Error: "Preview the steps again; the approved list is missing or older than 30 minutes."}
	}
	if !strings.EqualFold(strings.TrimSpace(req.Confirm), join.Node) {
		return connAnswer{Error: "Confirm with the node's name, " + join.Node + "."}
	}
	m.mu.Lock()
	m.busy = "Changing " + a.Host
	m.mu.Unlock()
	done, err := sanApplyPlan(ctx, array, join, req.Hash, func(line string) {
		m.mu.Lock()
		m.logf("%s: %s", a.Host, line)
		m.mu.Unlock()
	})
	m.mu.Lock()
	m.busy = ""
	delete(m.pending, key)
	delete(m.snaps, strings.ToLower(a.Host))
	m.mu.Unlock()
	if err != nil {
		return connAnswer{Error: replSSHScrub(err.Error(), password), Done: done}
	}
	return connAnswer{OK: true, Done: done}
}

// view is what the page sees: hosts, user names and read summaries only.
func (m *connManager) view() connView {
	m.mu.Lock()
	defer m.mu.Unlock()
	v := connView{Vendors: swVendors, ArrayVendors: sanVendors, Switches: []connSwitchState{}, Arrays: []connArrayState{}, Log: append([]string(nil), m.log...), Busy: m.busy}
	for _, s := range m.settings.Switches {
		key := strings.ToLower(s.Host)
		st := connSwitchState{connSwitch: s, Saved: true, Error: m.viewErr[key], ReadAt: m.viewAt[key], Command: m.sent[key]}
		if vendor, ok := swVendorByID(s.Vendor); ok {
			st.Label = vendor.Label
		}
		if view, ok := m.views[key]; ok {
			st.Ports, st.MACs, st.LLDP, st.Notes = len(view.Ports), len(view.MACs), len(view.LLDP), view.Notes
		}
		v.Switches = append(v.Switches, st)
	}
	for _, a := range m.settings.Arrays {
		key := strings.ToLower(a.Host)
		st := connArrayState{connArray: a, Saved: true, Error: m.snapErr[key], Label: "Dell PowerVault ME4 / ME5"}
		if snap, ok := m.snaps[key]; ok {
			st.ReadAt, st.System, st.Model, st.Hosts, st.Groups, st.Volumes = snap.At, snap.System, snap.Model, len(snap.Hosts), len(snap.Groups), len(snap.Volumes)
		}
		v.Arrays = append(v.Arrays, st)
	}
	sort.SliceStable(v.Switches, func(i, j int) bool { return v.Switches[i].Host < v.Switches[j].Host })
	return v
}

// serve answers one connector request: /api/netconn/<action> for switches
// and /api/san/<action> for arrays.
func (m *connManager) serve(ctx context.Context, path string, req connRequest) connAnswer {
	var answer connAnswer
	switch path {
	case "/api/netconn/state", "/api/san/state":
		answer = connAnswer{OK: true}
	case "/api/netconn/connect", "/api/netconn/read":
		answer = m.connectSwitch(ctx, req)
	case "/api/netconn/forget":
		answer = m.forget("switch", req.Host)
	case "/api/san/connect", "/api/san/read":
		answer = m.connectArray(ctx, req)
	case "/api/san/forget":
		answer = m.forget("san", req.Host)
	case "/api/san/apply":
		answer = m.sanApply(ctx, req)
	default:
		answer = connAnswer{Error: "Unknown connector request."}
	}
	answer.State = m.view()
	return answer
}

// register makes the connectors the check sources of checks 5 and 11.
func (m *connManager) register() {
	hvRegisterCheckSource("switch", func(ctx context.Context, _ hvBuildPlan) (any, error) { return m.switchSnapshot(ctx) })
	hvRegisterCheckSource("san", func(ctx context.Context, _ hvBuildPlan) (any, error) { return m.sanSnapshotSource(ctx) })
}
