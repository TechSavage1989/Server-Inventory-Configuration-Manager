package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Update channels (2026-11-27, owner: "a Test opt-in option ... that opt in
// will allow the choice of updating to the new test branch or the main
// version branch ... only updated to by choice"). Stable is the default and
// reads only the stable feed (GitHub's latest release, which never names a
// prerelease). Test also reads the newest signed test prerelease
// (X.Y.Z-test.N, built from the test branch) and offers whichever of the two
// is newer. Choosing Stable again while a test build runs offers the newest
// stable build, even though its version number is lower.
const (
	updateChannelStable = "stable"
	updateChannelTest   = "test"

	// testReleasesURL lists the repository's releases. It is the only
	// api.github.com request the application makes, and only on the Test
	// channel; manifests and downloads stay on the allowlisted release hosts.
	testReleasesURL  = "https://api.github.com/repos/TechSavageWorks/Server-Inventory-Configuration-Manager/releases?per_page=30"
	testManifestName = "update-manifest.json"
	testVersionLabel = "-test."
)

// repositoryURL is the public source and release repository. It stays on
// the original owner: after the repository moves to the TechSavageWorks
// organization GitHub redirects every old address to the new one.
const repositoryURL = "https://github.com/TechSavageWorks/Server-Inventory-Configuration-Manager"

// repositoryName is the repository's name under either owner.
const repositoryName = "Server-Inventory-Configuration-Manager"

// repositoryOwners are the GitHub accounts that may host the repository
// (2026-12-05, owner: the repository moves from the TechSavage1989 user
// account to the TechSavageWorks organization). Release and asset URLs in an
// update manifest, and the releases API redirect, may name either one, so
// installs keep updating before and after the move. Every other check
// (HTTPS, hosts, exact paths and versions, size, SHA-256, PE identity) is
// unchanged; no other owner is accepted.
var repositoryOwners = []string{"TechSavage1989", "TechSavageWorks"}

// repositoryURLOwner gives the owner when rawURL is exactly
// https://github.com/<owner>/Server-Inventory-Configuration-Manager followed
// by suffix for an accepted owner. The comparison is exact, as the single
// repositoryURL comparison it replaces was.
func repositoryURLOwner(rawURL, suffix string) (string, bool) {
	for _, owner := range repositoryOwners {
		if rawURL == "https://github.com/"+owner+"/"+repositoryName+suffix {
			return owner, true
		}
	}
	return "", false
}

// releasesAPIHost serves the Test channel's release listing.
const releasesAPIHost = "api.github.com"

var releasesAPIRepositoryIDPath = regexp.MustCompile(`^/repositories/[0-9]{1,20}/releases$`)

// isReleasesAPIURL reports whether u is the release listing on
// api.github.com: /repos/<accepted owner>/Server-Inventory-Configuration-Manager/releases,
// or /repositories/<numeric id>/releases, where GitHub's API redirects a
// moved repository's old address. HTTPS on the default port only, with no
// credentials or fragment. It is allowed only for that listing request and
// its redirects (newUpdateHTTPClient); manifests and downloads stay on the
// release host allowlist.
func isReleasesAPIURL(u *url.URL) bool {
	if u == nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" || u.Opaque != "" {
		return false
	}
	if port := u.Port(); port != "" && port != "443" {
		return false
	}
	if !strings.EqualFold(u.Hostname(), releasesAPIHost) {
		return false
	}
	path := u.EscapedPath()
	if releasesAPIRepositoryIDPath.MatchString(path) {
		return true
	}
	for _, owner := range repositoryOwners {
		if path == "/repos/"+owner+"/"+repositoryName+"/releases" {
			return true
		}
	}
	return false
}

// tourURL is the public feature tour (docs/tour, GitHub Pages). Help from
// an error opens one of its chapters in the default browser, beside the
// application (2026-11-30, comparison report UX idea 9).
const tourURL = "https://migrationmanager.techsavage3d.com/tour/"

var tourChapterPattern = regexp.MustCompile(`^tour:([a-z0-9-]{1,40})$`)

// tourChapterURL turns /api/open kind "tour:<chapter>" into the chapter's
// address; anything else is not a tour kind.
func tourChapterURL(kind string) (string, bool) {
	m := tourChapterPattern.FindStringSubmatch(kind)
	if m == nil {
		return "", false
	}
	return tourURL + "#" + m[1], true
}

type updateAsset struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

type updateManifest struct {
	SchemaVersion int         `json:"schema_version"`
	AppID         string      `json:"app_id"`
	Version       string      `json:"version"`
	PublishedAt   string      `json:"published_at"`
	ReleaseURL    string      `json:"release_url"`
	Notes         []string    `json:"notes"`
	ReadMore      bool        `json:"read_more"`
	Asset         updateAsset `json:"asset"`
}

// appVersionParts is a parsed version: the three numbers and, for a test
// build, its test number (0 for a stable build).
type appVersionParts struct {
	Core [3]int
	Test int
}

// parseVersion accepts X.Y.Z (stable) and X.Y.Z-test.N (test builds, N from
// 1). It returns the four numbers the Windows version resource holds: the
// test number is the fourth (build) field, 0 for stable.
func parseVersion(value string) ([4]int, error) {
	parts, err := parseAppVersion(value)
	if err != nil {
		return [4]int{}, err
	}
	return [4]int{parts.Core[0], parts.Core[1], parts.Core[2], parts.Test}, nil
}

func parseAppVersion(value string) (appVersionParts, error) {
	var result appVersionParts
	value = strings.TrimSpace(value)
	core := value
	if at := strings.Index(value, testVersionLabel); at >= 0 {
		core = value[:at]
		n, err := versionNumber(value[at+len(testVersionLabel):])
		if err != nil || n < 1 {
			return result, fmt.Errorf("invalid test version %q", value)
		}
		result.Test = n
	}
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return result, fmt.Errorf("invalid semantic version %q", value)
	}
	for i, part := range parts {
		n, err := versionNumber(part)
		if err != nil {
			return result, fmt.Errorf("invalid semantic version %q", value)
		}
		result.Core[i] = n
	}
	return result, nil
}

func versionNumber(part string) (int, error) {
	if part == "" || (len(part) > 1 && part[0] == '0') || strings.Trim(part, "0123456789") != "" || len(part) > 5 {
		return 0, errors.New("invalid version number")
	}
	n, err := strconv.Atoi(part)
	if err != nil || n < 0 || n > 65535 {
		return 0, errors.New("invalid version number")
	}
	return n, nil
}

// isTestVersion reports whether value is a test build's version.
func isTestVersion(value string) bool {
	parts, err := parseAppVersion(value)
	return err == nil && parts.Test > 0
}

// compareVersions orders versions as semantic versioning does: 3.3.0-test.2
// comes after 3.3.0-test.1 and 3.2.40, and before 3.3.0.
func compareVersions(left, right string) (int, error) {
	l, err := parseAppVersion(left)
	if err != nil {
		return 0, err
	}
	r, err := parseAppVersion(right)
	if err != nil {
		return 0, err
	}
	for i := 0; i < 3; i++ {
		if l.Core[i] != r.Core[i] {
			if l.Core[i] < r.Core[i] {
				return -1, nil
			}
			return 1, nil
		}
	}
	rank := func(test int) int {
		if test == 0 {
			return 1 << 20 // a stable build follows every test build of the same numbers
		}
		return test
	}
	switch {
	case rank(l.Test) < rank(r.Test):
		return -1, nil
	case rank(l.Test) > rank(r.Test):
		return 1, nil
	}
	return 0, nil
}

// updateChoice is what the updater offers on a channel.
type updateChoice struct {
	Manifest *updateManifest // the build to show and offer (nil when no feed answered)
	Offer    bool            // an install is offered
	ToStable bool            // the offer replaces a test build with the newest stable build
}

// chooseUpdate picks the build to offer. stable comes from the stable feed;
// test is the newest test prerelease and is used only on the Test channel.
func chooseUpdate(installed, channel string, stable, test *updateManifest) updateChoice {
	var best *updateManifest
	consider := func(m *updateManifest) {
		if m == nil {
			return
		}
		if best == nil {
			best = m
			return
		}
		if cmp, err := compareVersions(best.Version, m.Version); err == nil && cmp < 0 {
			best = m
		}
	}
	if stable != nil && !isTestVersion(stable.Version) {
		consider(stable)
	}
	if channel == updateChannelTest && test != nil && isTestVersion(test.Version) {
		consider(test)
	}
	if best == nil {
		return updateChoice{}
	}
	if cmp, err := compareVersions(installed, best.Version); err == nil && cmp < 0 {
		return updateChoice{Manifest: best, Offer: true}
	}
	if channel != updateChannelTest && isTestVersion(installed) && stable != nil && !isTestVersion(stable.Version) && stable.Version != installed {
		return updateChoice{Manifest: stable, Offer: true, ToStable: true}
	}
	return updateChoice{Manifest: best}
}

// pickTestRelease returns the tag of the newest published test prerelease in
// a GitHub releases listing that carries an update manifest, or "" when
// there is none. Drafts, stable releases and other tags are ignored.
func pickTestRelease(data []byte) (string, error) {
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	var releases []struct {
		TagName    string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
		Assets     []struct {
			Name string `json:"name"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(data, &releases); err != nil {
		return "", fmt.Errorf("the release list could not be read: %w", err)
	}
	best := ""
	for _, release := range releases {
		if release.Draft || !release.Prerelease || !strings.HasPrefix(release.TagName, "v") {
			continue
		}
		version := strings.TrimPrefix(release.TagName, "v")
		if !isTestVersion(version) {
			continue
		}
		hasManifest := false
		for _, asset := range release.Assets {
			if asset.Name == testManifestName {
				hasManifest = true
			}
		}
		if !hasManifest {
			continue
		}
		if best == "" {
			best = version
		} else if cmp, err := compareVersions(best, version); err == nil && cmp < 0 {
			best = version
		}
	}
	if best == "" {
		return "", nil
	}
	return "v" + best, nil
}

// testManifestURL is where a test release's manifest is downloaded from.
func testManifestURL(tag string) string {
	return repositoryURL + "/releases/download/" + tag + "/" + testManifestName
}

// updateChannelSettings is Settings\update-channel.json, a separate file so
// earlier versions (which know only the stable feed) never rewrite it.
type updateChannelSettings struct {
	Schema  int    `json:"schema"`
	Channel string `json:"channel"`
}

func updateChannelPath(settingsDir string) string {
	return filepath.Join(settingsDir, "update-channel.json")
}

// testChannelOffered is false while the owner offers no test builds
// (2026-11-28: stable only until further notice; 2026-11-29: an installation
// that had opted in still showed the option and an old test build). While
// false the Test option is hidden, a saved Test choice is read as Stable, so
// only stable releases are checked and offered, and choosing Test is
// refused. An installed test build is still offered the newest stable
// release in its place.
var testChannelOffered = false

func validUpdateChannel(channel string) bool {
	return channel == updateChannelStable || channel == updateChannelTest
}

// loadUpdateChannel gives the saved channel; a missing, damaged or unknown
// file means Stable.
func loadUpdateChannel(settingsDir string) string {
	file, err := os.Open(updateChannelPath(settingsDir))
	if err != nil {
		return updateChannelStable
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 4*1024+1))
	if err != nil || len(data) > 4*1024 {
		return updateChannelStable
	}
	var saved updateChannelSettings
	if json.Unmarshal(data, &saved) != nil || saved.Schema != 1 || !validUpdateChannel(saved.Channel) {
		return updateChannelStable
	}
	if !testChannelOffered {
		return updateChannelStable
	}
	return saved.Channel
}

// saveUpdateChannel replaces update-channel.json atomically.
func saveUpdateChannel(settingsDir, channel string) error {
	if !validUpdateChannel(channel) {
		return errors.New("Choose the Stable or Test update channel.")
	}
	data, err := json.MarshalIndent(updateChannelSettings{Schema: 1, Channel: channel}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(settingsDir, 0o755); err != nil {
		return err
	}
	path := updateChannelPath(settingsDir)
	temp := path + ".tmp"
	if err := os.WriteFile(temp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(temp, path); err != nil {
		_ = os.Remove(temp)
		return err
	}
	return nil
}
