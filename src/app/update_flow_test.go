//go:build windows

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func testApp(t *testing.T) *application {
	t.Helper()
	t.Setenv("LOCALAPPDATA", t.TempDir())
	a := &application{shutdown: make(chan struct{}), token: "test-token", uiReady: true}
	if err := a.initializeUpdater(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { close(a.shutdown) })
	return a
}
func testManifest(version string) updateManifest {
	return updateManifest{SchemaVersion: 1, AppID: applicationID, Version: version, ReleaseURL: repositoryURL + "/releases/tag/v" + version, Asset: updateAsset{Name: stableExecutableName, URL: repositoryURL + "/releases/download/v" + version + "/" + stableExecutableName, SHA256: strings.Repeat("a", 64), Size: 2048}}
}

// feedVersion is what the stable feed names in these tests: this build's own
// version, or an older stable version when this is a test build, because the
// stable feed never names a test build (the check refuses one).
func feedVersion() string {
	if isTestVersion(appVersion) {
		return "1.0.0"
	}
	return appVersion
}
func response(code int, body []byte, headers http.Header) *http.Response {
	if headers == nil {
		headers = make(http.Header)
	}
	return &http.Response{StatusCode: code, Header: headers, Body: io.NopCloser(bytes.NewReader(body)), ContentLength: int64(len(body))}
}
func waitCheck(t *testing.T, a *application) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		a.update.mu.Lock()
		busy := a.update.checkInFlight
		a.update.mu.Unlock()
		if !busy {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("update check did not finish")
}
func fixture(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "build", stableExecutableName))
	if err != nil {
		t.Fatal("Build the GUI executable before tests: ", err)
	}
	return data
}
func setTransport(a *application, f roundTripFunc) {
	a.update.httpClient = &http.Client{Transport: f, CheckRedirect: newUpdateHTTPClient().CheckRedirect}
}

func TestManifestEncodingNegativeControl(t *testing.T) {
	m := testManifest(appVersion)
	body, _ := json.Marshal(m)
	body = append([]byte{0xef, 0xbb, 0xbf}, body...)
	var old updateManifest
	if json.Unmarshal(body, &old) == nil {
		t.Fatal("negative control no longer reproduces the v3.2.0 BOM failure")
	}
	if _, err := decodeUpdateManifest(body); err != nil {
		t.Fatal(err)
	}
}
func TestCachedSameVersionIsNeverCurrentBeforeNetworkSuccess(t *testing.T) {
	a := testApp(t)
	m := testManifest(appVersion)
	a.applyManifestState(&m, nil, false)
	if a.updateSnapshot().Status == "current" {
		t.Fatal("cached state incorrectly claims up to date")
	}
	setTransport(a, func(r *http.Request) (*http.Response, error) {
		return nil, &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("offline")}
	})
	_ = a.beginUpdateCheck(true, false)
	waitCheck(t, a)
	if state := a.updateSnapshot(); state.Status != "offline" || strings.Contains(state.Title, "Up to date") {
		t.Fatalf("bad offline state: %+v", state)
	}
}
func TestConditionalRequestsAndETagPoisoning(t *testing.T) {
	a := testApp(t)
	m := testManifest(appVersion)
	body, _ := json.Marshal(m)
	var count int32
	setTransport(a, func(r *http.Request) (*http.Response, error) {
		n := atomic.AddInt32(&count, 1)
		if n == 1 {
			return response(200, body, http.Header{"Etag": []string{"good"}}), nil
		}
		if r.Header.Get("If-None-Match") != "good" {
			t.Error("cached ETag missing")
		}
		if n == 2 {
			return response(304, nil, nil), nil
		}
		return response(500, []byte("failure"), http.Header{"Etag": []string{"poison"}}), nil
	})
	for i := 0; i < 3; i++ {
		a.update.lastManual = time.Time{}
		_ = a.beginUpdateCheck(true, false)
		waitCheck(t, a)
	}
	cache, err := a.readUpdateCache()
	if err != nil || cache.ETag != "good" {
		t.Fatalf("failed response poisoned ETag: %+v %v", cache, err)
	}
	if a.updateSnapshot().Status == "current" {
		t.Fatal("HTTP failure claims current")
	}
}
func TestRateLimitBackoffIncludesManualChecks(t *testing.T) {
	for _, status := range []int{403, 429, 503} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			a := testApp(t)
			var requests int32
			setTransport(a, func(r *http.Request) (*http.Response, error) {
				atomic.AddInt32(&requests, 1)
				return response(status, nil, http.Header{"Retry-After": []string{"600"}, "X-Ratelimit-Reset": []string{time.Now().Add(15 * time.Minute).Format("invalid")}}), nil
			})
			_ = a.beginUpdateCheck(true, false)
			waitCheck(t, a)
			cache, _ := a.readUpdateCache()
			until, _ := time.Parse(time.RFC3339, cache.BackoffUntilUTC)
			// The cache stores whole seconds (RFC 3339), so up to one second is lost to
			// truncation before the elapsed test time is subtracted.
			if time.Until(until) < 598*time.Second {
				t.Fatal("Retry-After was shortened")
			}
			a.update.lastManual = time.Time{}
			_ = a.beginUpdateCheck(true, false)
			_ = a.beginUpdateCheck(false, true)
			if atomic.LoadInt32(&requests) != 1 {
				t.Fatal("manual or focus check bypassed backoff")
			}
		})
	}
	r := response(403, nil, http.Header{"X-Ratelimit-Reset": []string{time.Now().Add(20 * time.Minute).Format("invalid")}})
	r.Header.Set("X-RateLimit-Reset", fmtUnix(time.Now().Add(20*time.Minute)))
	if serverRetryDelay(r) < 19*time.Minute {
		t.Fatal("GitHub shared-IP reset ignored")
	}
}
func fmtUnix(t time.Time) string { return strconv.FormatInt(t.Unix(), 10) }
func TestCheckSingleFlightAndCooldown(t *testing.T) {
	a := testApp(t)
	gate := make(chan struct{})
	entered := make(chan struct{})
	var requests int32
	m := testManifest(appVersion)
	body, _ := json.Marshal(m)
	setTransport(a, func(r *http.Request) (*http.Response, error) {
		atomic.AddInt32(&requests, 1)
		close(entered)
		<-gate
		return response(200, body, nil), nil
	})
	_ = a.beginUpdateCheck(true, false)
	<-entered
	for i := 0; i < 20; i++ {
		_ = a.beginUpdateCheck(true, false)
		_ = a.beginUpdateCheck(false, true)
	}
	if atomic.LoadInt32(&requests) != 1 {
		t.Fatal("overlapping update checks")
	}
	close(gate)
	waitCheck(t, a)
	_ = a.beginUpdateCheck(true, false)
	if atomic.LoadInt32(&requests) != 1 {
		t.Fatal("manual cooldown ignored")
	}
}
func TestNativeSchedulerAndFocusGate(t *testing.T) {
	a := testApp(t)
	m := testManifest(feedVersion())
	body, _ := json.Marshal(m)
	calls := make(chan struct{}, 5)
	setTransport(a, func(r *http.Request) (*http.Response, error) {
		calls <- struct{}{}
		return response(200, body, nil), nil
	})
	ticks := make(chan time.Time)
	go a.runUpdateScheduler(ticks)
	select {
	case <-calls:
	case <-time.After(time.Second):
		t.Fatal("startup did not check")
	}
	waitCheck(t, a)
	a.update.mu.Lock()
	a.update.lastAttempt = time.Now().Add(-updateCheckInterval - time.Second)
	a.update.mu.Unlock()
	ticks <- time.Now()
	select {
	case <-calls:
	case <-time.After(time.Second):
		t.Fatal("five-minute tick not bound")
	}
	waitCheck(t, a)
	a.update.mu.Lock()
	a.update.lastAttempt = time.Now().Add(-updateFocusInterval - time.Second)
	a.update.mu.Unlock()
	_ = a.beginUpdateCheck(false, true)
	select {
	case <-calls:
	case <-time.After(time.Second):
		t.Fatal("focus check not bound")
	}
	waitCheck(t, a)
	_ = a.beginUpdateCheck(false, true)
	select {
	case <-calls:
		t.Fatal("focus cooldown ignored")
	case <-time.After(20 * time.Millisecond):
	}
	if updateCheckInterval != 5*time.Minute || updateFocusInterval != 2*time.Minute {
		t.Fatal("production intervals changed")
	}
}
func TestDownloadStagingAndRejections(t *testing.T) {
	bytesGood := fixture(t)
	for _, kind := range []string{"valid", "wrong-hash", "wrong-version", "wrong-application", "truncated", "http-error"} {
		t.Run(kind, func(t *testing.T) {
			a := testApp(t)
			m := testManifest(appVersion)
			payload := append([]byte(nil), bytesGood...)
			switch kind {
			case "wrong-version":
				m.Version = "99.0.0"
			case "wrong-application":
				payload = bytes.ReplaceAll(payload, []byte("SICM_BINARY_ID|Server-Inventory-Configuration-Manager|"), []byte("XXXX_BINARY_ID|Server-Inventory-Configuration-Manager|"))
			case "truncated":
				payload = payload[:4096]
			}
			hash := sha256.Sum256(payload)
			m.Asset.SHA256 = hex.EncodeToString(hash[:])
			m.Asset.Size = int64(len(payload))
			if kind == "wrong-hash" {
				m.Asset.SHA256 = strings.Repeat("0", 64)
			}
			setTransport(a, func(r *http.Request) (*http.Response, error) {
				if kind == "http-error" {
					return response(500, nil, nil), nil
				}
				return response(200, payload, nil), nil
			})
			a.update.currentManifest = &m
			a.performUpdateDownload(m)
			state := a.updateSnapshot()
			if kind == "valid" {
				if !state.CanInstall || state.Progress != 100 {
					t.Fatalf("valid download not ready: %+v", state)
				}
				if err := verifyUpdateFile(a.update.readyPath, m); err != nil {
					t.Fatal(err)
				}
			} else if state.CanInstall || state.Status != "error" {
				t.Fatalf("%s was accepted: %+v", kind, state)
			}
			entries, _ := os.ReadDir(a.update.downloadsDir)
			if len(entries) != 0 {
				t.Fatal("partial downloads not cleaned")
			}
		})
	}
}
func TestBinaryVersionBoundaryAndMalformedPE(t *testing.T) {
	data := fixture(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "candidate.exe")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := validateDownloadedExecutable(path, appVersion); err != nil {
		t.Fatal("valid release executable rejected: ", err)
	}
	// Derive mismatches from the built version so a future release cannot
	// accidentally become its own negative control (as 3.2.10 once did).
	// A test build (3.3.0-test.1) is checked against its base version too.
	core := strings.SplitN(appVersion, "-", 2)[0]
	parts := strings.Split(core, ".")
	patch, err := strconv.Atoi(parts[2])
	if err != nil {
		t.Fatal(err)
	}
	nextVersion := strings.Join(parts[:2], ".") + "." + strconv.Itoa(patch+1)
	wrong := []string{"0.0.0", appVersion + "0", nextVersion}
	if core != appVersion {
		wrong = append(wrong, core)
	}
	for _, v := range wrong {
		if validateDownloadedExecutable(path, v) == nil {
			t.Fatal("wrong exact version accepted", v)
		}
	}
	bad := append([]byte(nil), data...)
	peOffset := int(binary.LittleEndian.Uint32(bad[0x3c:]))
	binary.LittleEndian.PutUint16(bad[peOffset+22:], binary.LittleEndian.Uint16(bad[peOffset+22:])|0x2000)
	_ = os.WriteFile(path, bad, 0600)
	if validateDownloadedExecutable(path, appVersion) == nil {
		t.Fatal("DLL accepted as application")
	}
}
func TestInstallBlockedDuringCriticalOperation(t *testing.T) {
	a := testApp(t)
	a.state.Running = true
	if a.installReadyUpdate() == nil {
		t.Fatal("install accepted during collection")
	}
	a.state.Running = false
	if !a.beginCriticalOperation() {
		t.Fatal("cannot begin report operation")
	}
	if a.installReadyUpdate() == nil {
		t.Fatal("install accepted during report operation")
	}
	a.endCriticalOperation()
	a.installing = true
	if a.beginCriticalOperation() {
		t.Fatal("report operation accepted during installation")
	}
}
func TestSettingsAndOwnedCleanup(t *testing.T) {
	a := testApp(t)
	output := filepath.Join(t.TempDir(), "Reports")
	a.saveApplicationSettings(output)
	if a.loadSavedOutputRoot() != output {
		t.Fatal("settings did not survive serialization")
	}
	unknown := filepath.Join(a.update.downloadsDir, "keep-my-data")
	_ = os.MkdirAll(unknown, 0700)
	_ = os.WriteFile(filepath.Join(unknown, "keep.txt"), []byte("user"), 0600)
	owned := filepath.Join(a.update.downloadsDir, "3.2.0")
	_ = os.MkdirAll(owned, 0700)
	_ = os.WriteFile(filepath.Join(owned, stableExecutableName+".download"), []byte("partial"), 0600)
	a.cleanupStaleUpdateFiles()
	if _, err := os.Stat(unknown); err != nil {
		t.Fatal("unknown files deleted")
	}
	if _, err := os.Stat(owned); !os.IsNotExist(err) {
		t.Fatal("owned partial remains")
	}
}

func TestStartupRequiresRenderedUI(t *testing.T) {
	a := testApp(t)
	a.uiReady = false
	var requests int32
	m := testManifest(appVersion)
	body, _ := json.Marshal(m)
	setTransport(a, func(r *http.Request) (*http.Response, error) {
		atomic.AddInt32(&requests, 1)
		return response(200, body, nil), nil
	})
	_ = a.beginUpdateCheck(false, true)
	if atomic.LoadInt32(&requests) != 0 {
		t.Fatal("focus event started network work before the UI rendered")
	}
	a.uiReady = true
	_ = a.beginUpdateCheck(false, false)
	waitCheck(t, a)
	if atomic.LoadInt32(&requests) != 1 {
		t.Fatal("startup check did not run after the UI rendered")
	}
}
func TestManifestHostPathAndSizeRestrictions(t *testing.T) {
	for _, kind := range []string{"http", "wrong-host", "wrong-repository", "oversize", "credentials", "version-prefix"} {
		m := testManifest("3.2.2")
		switch kind {
		case "http":
			m.Asset.URL = strings.Replace(m.Asset.URL, "https:", "http:", 1)
		case "wrong-host":
			m.Asset.URL = strings.Replace(m.Asset.URL, "github.com", "evil.example", 1)
		case "wrong-repository":
			m.Asset.URL = strings.Replace(m.Asset.URL, "TechSavage1989", "someone-else", 1)
		case "oversize":
			m.Asset.Size = maximumUpdateBytes + 1
		case "credentials":
			m.Asset.URL = strings.Replace(m.Asset.URL, "https://", "https://user:secret@", 1)
		case "version-prefix":
			m.Version = "3.2.20"
		}
		if validateManifest(&m) == nil {
			t.Fatal("unsafe manifest accepted", kind)
		}
	}
	req, _ := http.NewRequest("GET", "https://evil.example/update.exe", nil)
	if newUpdateHTTPClient().CheckRedirect(req, nil) == nil {
		t.Fatal("redirect to unallowlisted host accepted")
	}
	a := testApp(t)
	m := testManifest(appVersion)
	setTransport(a, func(r *http.Request) (*http.Response, error) {
		res := response(200, nil, nil)
		res.ContentLength = maximumUpdateBytes + 1
		return res, nil
	})
	a.performUpdateDownload(m)
	if a.updateSnapshot().CanInstall {
		t.Fatal("oversized download accepted")
	}
}

func TestOldMarkerPrefixAndOverlayNegativeControls(t *testing.T) {
	data := fixture(t)
	marker := []byte(binaryIdentityPrefix + appVersion + "|")
	// The previous substring check accepts 3.2.10 when checking for 3.2.1.
	mutated := bytes.ReplaceAll(data, marker, []byte(binaryIdentityPrefix+appVersion+"0"))
	oldExpected := []byte(binaryIdentityPrefix + appVersion)
	if !bytes.Contains(mutated, oldExpected) {
		t.Fatal("negative control did not reproduce old prefix acceptance")
	}
	path := filepath.Join(t.TempDir(), "candidate.exe")
	_ = os.WriteFile(path, mutated, 0600)
	if validateDownloadedExecutable(path, appVersion) == nil {
		t.Fatal("version-prefix impostor accepted")
	}
	// A forged overlay marker also passed the previous whole-file substring check.
	mutated = bytes.ReplaceAll(data, marker, bytes.Repeat([]byte{'X'}, len(marker)))
	mutated = append(mutated, oldExpected...)
	if !bytes.Contains(mutated, oldExpected) {
		t.Fatal("overlay negative control is invalid")
	}
	_ = os.WriteFile(path, mutated, 0600)
	if validateDownloadedExecutable(path, appVersion) == nil {
		t.Fatal("overlay identity impostor accepted")
	}
}

func TestNativeRollbackRestorationAndTampering(t *testing.T) {
	a := testApp(t)
	dir := t.TempDir()
	target := filepath.Join(dir, stableExecutableName)
	old := []byte("previous executable bytes for native replacement test")
	if err := os.WriteFile(a.update.rollbackPath, old, 0600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(old)
	meta := rollbackMetadata{SHA256: hex.EncodeToString(sum[:]), OriginalPath: target, Version: "3.0.10"}
	body, _ := json.Marshal(meta)
	_ = os.WriteFile(a.update.rollbackMetaPath, body, 0600)
	_ = os.WriteFile(target, []byte("unhealthy new executable"), 0600)
	if err := restoreRollbackExecutable(a.update.rollbackPath, target); err != nil {
		t.Fatal(err)
	}
	restored, _ := os.ReadFile(target)
	if !bytes.Equal(restored, old) {
		t.Fatal("native rollback did not restore bytes")
	}
	_ = os.WriteFile(a.update.rollbackPath, []byte("tampered rollback"), 0600)
	if restoreRollbackExecutable(a.update.rollbackPath, target) == nil {
		t.Fatal("tampered rollback accepted")
	}
	restored, _ = os.ReadFile(target)
	if !bytes.Equal(restored, old) {
		t.Fatal("rejected rollback modified installed target")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatal("native rollback left target-volume temporary files")
	}
}

// The Test channel reads the stable feed, the releases list and the newest
// test build's manifest; the Stable channel never asks for the list, and
// choosing Stable again offers the stable build.
func TestTestChannelOffersTestBuildsOnlyAfterOptIn(t *testing.T) {
	a := testApp(t)
	// Stable only until further notice: the opt-in is refused.
	if err := a.setUpdateChannel(updateChannelTest); err == nil || a.updateSnapshot().Channel != updateChannelStable || a.updateSnapshot().TestChannelOffered {
		t.Fatalf("the Test channel could be chosen while no test builds are offered: %v", err)
	}
	offerTestChannel(t)
	stableVersion := feedVersion()
	stable, _ := json.Marshal(testManifest(stableVersion))
	// A test build on the Stable channel is offered the stable build even
	// though its number is lower; a stable build is up to date.
	onTest := isTestVersion(appVersion)
	newer := "99.0.0-test.3"
	test, _ := json.Marshal(testManifest(newer))
	listing := []byte(`[{"tag_name":"v` + newer + `","draft":false,"prerelease":true,"assets":[{"name":"update-manifest.json"}]},{"tag_name":"v99.0.0-test.9","draft":true,"prerelease":true,"assets":[{"name":"update-manifest.json"}]}]`)
	var listed int32
	setTransport(a, func(r *http.Request) (*http.Response, error) {
		switch r.URL.String() {
		case updateFeedURL:
			return response(200, stable, nil), nil
		case testReleasesURL:
			atomic.AddInt32(&listed, 1)
			return response(200, listing, http.Header{"Etag": []string{"list1"}}), nil
		case testManifestURL("v" + newer):
			return response(200, test, nil), nil
		}
		t.Errorf("unexpected request %s", r.URL)
		return response(404, nil, nil), nil
	})
	if a.updateSnapshot().Channel != updateChannelStable {
		t.Fatal("the default channel is not Stable")
	}
	_ = a.beginUpdateCheck(true, false)
	waitCheck(t, a)
	if state := a.updateSnapshot(); state.Available != onTest || state.ToStable != onTest || atomic.LoadInt32(&listed) != 0 {
		t.Fatalf("the Stable channel looked at test builds: %+v", state)
	}
	if err := a.setUpdateChannel(updateChannelTest); err != nil {
		t.Fatal(err)
	}
	waitCheck(t, a)
	state := a.updateSnapshot()
	if !state.Available || state.LatestVersion != newer || state.TestVersion != newer || state.Channel != updateChannelTest {
		t.Fatalf("the Test channel did not offer the test build: %+v", state)
	}
	if loadUpdateChannel(a.update.settingsDir) != updateChannelTest {
		t.Fatal("the channel was not saved")
	}
	cache, _ := a.readUpdateCache()
	if cache.TestTag != "v"+newer || cache.TestManifest == nil {
		t.Fatalf("the test build was not cached: %+v", cache)
	}
	if err := a.setUpdateChannel(updateChannelStable); err != nil {
		t.Fatal(err)
	}
	waitCheck(t, a)
	if state := a.updateSnapshot(); state.Available != onTest || state.LatestVersion != stableVersion {
		t.Fatalf("Stable again still offers the test build: %+v", state)
	}
	if err := a.setUpdateChannel("beta"); err == nil {
		t.Fatal("an unknown channel was accepted")
	}
}

// movedManifest is testManifest as GitHub reports it after the repository
// moved to the TechSavageWorks organization.
func movedManifest(version string) updateManifest {
	m := testManifest(version)
	m.ReleaseURL = strings.Replace(m.ReleaseURL, "/TechSavage1989/", "/TechSavageWorks/", 1)
	m.Asset.URL = strings.Replace(m.Asset.URL, "/TechSavage1989/", "/TechSavageWorks/", 1)
	return m
}

// Redirects after the move: the releases API request may follow GitHub's
// 301 to /repositories/<id>/releases; no other request may reach
// api.github.com, and other hosts stay on the allowlist.
func TestUpdateRedirectsAfterTheRepositoryMove(t *testing.T) {
	check := newUpdateHTTPClient().CheckRedirect
	get := func(raw string) *http.Request {
		req, err := http.NewRequest(http.MethodGet, raw, nil)
		if err != nil {
			t.Fatal(err)
		}
		return req
	}
	listing := []*http.Request{get(testReleasesURL)}
	feed := []*http.Request{get(updateFeedURL)}
	for _, c := range []struct {
		via  []*http.Request
		to   string
		want bool
	}{
		{listing, "https://api.github.com/repositories/123456789/releases?per_page=30", true},
		{listing, "https://api.github.com/repos/TechSavageWorks/Server-Inventory-Configuration-Manager/releases?per_page=30", true},
		{listing, "https://api.github.com/repos/evil/Server-Inventory-Configuration-Manager/releases?per_page=30", false},
		{listing, "https://api.github.com/repositories/123456789/releases/assets/1", false},
		{listing, "http://api.github.com/repositories/123456789/releases", false},
		{listing, "https://evil.example/repositories/123456789/releases", false},
		{feed, "https://api.github.com/repositories/123456789/releases", false},
		{feed, "https://github.com/TechSavageWorks/Server-Inventory-Configuration-Manager/releases/latest/download/update-manifest.json", true},
		{feed, "https://release-assets.githubusercontent.com/github-production-release-asset/1/update-manifest.json", true},
		{feed, "https://evil.example/update-manifest.json", false},
		{nil, "https://api.github.com/repositories/123456789/releases", false},
	} {
		err := check(get(c.to), c.via)
		if (err == nil) != c.want {
			t.Fatalf("redirect to %s: %v, want allowed=%v", c.to, err, c.want)
		}
	}
}

// After the move every old address answers with a redirect and the
// manifests name TechSavageWorks: the stable feed and the Test channel
// still offer the update.
func TestUpdatesKeepWorkingAfterTheRepositoryMove(t *testing.T) {
	offerTestChannel(t)
	a := testApp(t)
	const (
		movedFeed    = "https://github.com/TechSavageWorks/Server-Inventory-Configuration-Manager/releases/latest/download/update-manifest.json"
		movedListing = "https://api.github.com/repositories/123456789/releases?per_page=30"
	)
	newer := "99.0.0-test.4"
	movedTestManifest := strings.Replace(testManifestURL("v"+newer), "/TechSavage1989/", "/TechSavageWorks/", 1)
	stable, _ := json.Marshal(movedManifest("99.0.0"))
	test, _ := json.Marshal(movedManifest(newer))
	listing := []byte(`[{"tag_name":"v` + newer + `","draft":false,"prerelease":true,"assets":[{"name":"update-manifest.json"}]}]`)
	redirect := func(to string) *http.Response {
		return response(http.StatusMovedPermanently, nil, http.Header{"Location": []string{to}})
	}
	var listed int32
	setTransport(a, func(r *http.Request) (*http.Response, error) {
		switch r.URL.String() {
		case updateFeedURL:
			return redirect(movedFeed), nil
		case movedFeed:
			return response(200, stable, nil), nil
		case testReleasesURL:
			return redirect(movedListing), nil
		case movedListing:
			atomic.AddInt32(&listed, 1)
			return response(200, listing, nil), nil
		case testManifestURL("v" + newer):
			return redirect(movedTestManifest), nil
		case movedTestManifest:
			return response(200, test, nil), nil
		}
		t.Errorf("unexpected request %s", r.URL)
		return response(404, nil, nil), nil
	})
	_ = a.beginUpdateCheck(true, false)
	waitCheck(t, a)
	if state := a.updateSnapshot(); !state.Available || state.LatestVersion != "99.0.0" || !strings.Contains(state.ReleaseURL, "/TechSavageWorks/") {
		t.Fatalf("the moved stable feed was not offered: %+v", state)
	}
	if err := a.setUpdateChannel(updateChannelTest); err != nil {
		t.Fatal(err)
	}
	waitCheck(t, a)
	if state := a.updateSnapshot(); !state.Available || state.TestVersion != newer || atomic.LoadInt32(&listed) == 0 {
		t.Fatalf("the moved release listing was not followed: %+v", state)
	}
}
