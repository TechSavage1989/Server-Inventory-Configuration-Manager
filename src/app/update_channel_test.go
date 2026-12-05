package main

import (
	"net/url"
	"strings"
	"testing"
)

func channelManifest(version string) *updateManifest {
	return &updateManifest{SchemaVersion: 1, AppID: "Server-Inventory-Configuration-Manager", Version: version}
}

func TestVersionsOrderTestBuildsBeforeTheirStableRelease(t *testing.T) {
	cases := []struct {
		left, right string
		want        int
	}{
		{"3.2.0", "3.2.0", 0},
		{"3.1.9", "3.2.0", -1},
		{"4.0.0", "3.99.99", 1},
		{"3.3.0-test.1", "3.3.0-test.1", 0},
		{"3.3.0-test.1", "3.3.0-test.2", -1},
		{"3.3.0-test.10", "3.3.0-test.9", 1},
		{"3.3.0-test.5", "3.3.0", -1},
		{"3.3.0-test.5", "3.2.40", 1},
		{"3.3.1", "3.3.0-test.99", 1},
	}
	for _, tc := range cases {
		got, err := compareVersions(tc.left, tc.right)
		if err != nil || got != tc.want {
			t.Fatalf("compareVersions(%q,%q)=%d,%v want %d", tc.left, tc.right, got, err, tc.want)
		}
	}
	for _, bad := range []string{"", "3.2", "3.2.0.1", "03.2.0", "3.2.0-test", "3.2.0-test.0", "3.2.0-test.01", "3.2.0-beta.1", "3.2.0-test.1-test.2", "3.2.0-test.70000", "v3.2.0"} {
		if _, err := parseVersion(bad); err == nil {
			t.Fatalf("parseVersion(%q) accepted an invalid version", bad)
		}
	}
	if v, err := parseVersion("3.3.0-test.7"); err != nil || v != [4]int{3, 3, 0, 7} {
		t.Fatalf("parseVersion test build = %v, %v", v, err)
	}
	if v, err := parseVersion("3.2.38"); err != nil || v != [4]int{3, 2, 38, 0} {
		t.Fatalf("parseVersion stable = %v, %v", v, err)
	}
}

func TestStableChannelNeverOffersATestBuild(t *testing.T) {
	stable, test := channelManifest("3.2.39"), channelManifest("3.3.0-test.4")
	choice := chooseUpdate("3.2.38", updateChannelStable, stable, test)
	if !choice.Offer || choice.Manifest.Version != "3.2.39" || choice.ToStable {
		t.Fatalf("stable channel offer = %+v", choice)
	}
	if choice := chooseUpdate("3.2.39", updateChannelStable, stable, test); choice.Offer {
		t.Fatalf("stable channel offered %s", choice.Manifest.Version)
	}
	// A stable feed that somehow names a test build is never offered.
	if choice := chooseUpdate("3.2.38", updateChannelStable, channelManifest("3.3.0-test.1"), nil); choice.Offer {
		t.Fatal("a test build from the stable feed was offered")
	}
	// A test manifest passed as the test candidate must be a test build.
	if choice := chooseUpdate("3.2.38", updateChannelTest, stable, channelManifest("3.4.0")); choice.Manifest.Version != "3.2.39" {
		t.Fatalf("a stable version in the test slot was offered: %+v", choice)
	}
}

func TestTestChannelOffersTheNewerOfTestAndStable(t *testing.T) {
	stable, test := channelManifest("3.2.39"), channelManifest("3.3.0-test.4")
	if c := chooseUpdate("3.2.38", updateChannelTest, stable, test); !c.Offer || c.Manifest.Version != "3.3.0-test.4" {
		t.Fatalf("test channel = %+v", c)
	}
	if c := chooseUpdate("3.3.0-test.3", updateChannelTest, stable, test); !c.Offer || c.Manifest.Version != "3.3.0-test.4" {
		t.Fatalf("test channel next build = %+v", c)
	}
	// The stable release of the same numbers overtakes its test builds.
	if c := chooseUpdate("3.3.0-test.4", updateChannelTest, channelManifest("3.3.0"), test); !c.Offer || c.Manifest.Version != "3.3.0" || c.ToStable {
		t.Fatalf("stable overtaking test = %+v", c)
	}
	if c := chooseUpdate("3.3.0-test.4", updateChannelTest, stable, test); c.Offer {
		t.Fatalf("current test build offered %+v", c)
	}
	// No test release published yet: the test channel follows stable.
	if c := chooseUpdate("3.2.38", updateChannelTest, stable, nil); !c.Offer || c.Manifest.Version != "3.2.39" {
		t.Fatalf("test channel without test builds = %+v", c)
	}
}

func TestChoosingStableAgainOffersTheNewestStableBuild(t *testing.T) {
	stable := channelManifest("3.2.40")
	c := chooseUpdate("3.3.0-test.4", updateChannelStable, stable, channelManifest("3.3.0-test.5"))
	if !c.Offer || !c.ToStable || c.Manifest.Version != "3.2.40" {
		t.Fatalf("return to stable = %+v", c)
	}
	if c := chooseUpdate("3.2.40", updateChannelStable, stable, nil); c.Offer {
		t.Fatalf("stable build offered itself: %+v", c)
	}
}

func TestPickTestReleaseChoosesTheNewestPublishedTestPrerelease(t *testing.T) {
	listing := `[
	 {"tag_name":"v3.3.0-test.9","draft":true,"prerelease":true,"assets":[{"name":"update-manifest.json"}]},
	 {"tag_name":"v3.3.0-test.3","draft":false,"prerelease":true,"assets":[{"name":"update-manifest.json"}]},
	 {"tag_name":"v3.3.0-test.10","draft":false,"prerelease":true,"assets":[{"name":"update-manifest.json"},{"name":"Server-Inventory-Configuration-Manager.exe"}]},
	 {"tag_name":"v3.3.0-test.11","draft":false,"prerelease":true,"assets":[{"name":"Server-Inventory-Configuration-Manager.exe"}]},
	 {"tag_name":"v3.3.0-test.12","draft":false,"prerelease":false,"assets":[{"name":"update-manifest.json"}]},
	 {"tag_name":"v9.0.0","draft":false,"prerelease":false,"assets":[{"name":"update-manifest.json"}]},
	 {"tag_name":"v9.0.0-beta.1","draft":false,"prerelease":true,"assets":[{"name":"update-manifest.json"}]}
	]`
	tag, err := pickTestRelease([]byte(listing))
	if err != nil || tag != "v3.3.0-test.10" {
		t.Fatalf("pickTestRelease = %q, %v", tag, err)
	}
	if tag, err := pickTestRelease([]byte(`[]`)); err != nil || tag != "" {
		t.Fatalf("empty listing = %q, %v", tag, err)
	}
	if _, err := pickTestRelease([]byte(`{"message":"rate limited"}`)); err == nil {
		t.Fatal("a non-list answer was accepted")
	}
	if got := testManifestURL("v3.3.0-test.10"); !strings.HasPrefix(got, repositoryURL+"/releases/download/v3.3.0-test.10/") {
		t.Fatalf("manifest URL %s", got)
	}
}

// offerTestChannel turns the Test channel on for one test.
func offerTestChannel(t *testing.T) {
	t.Helper()
	was := testChannelOffered
	testChannelOffered = true
	t.Cleanup(func() { testChannelOffered = was })
}

func TestASavedTestChannelMeansStableWhileNoTestBuildsAreOffered(t *testing.T) {
	if testChannelOffered {
		t.Fatal("test builds are offered: the owner's rule is stable only")
	}
	dir := t.TempDir()
	if err := saveUpdateChannel(dir, updateChannelTest); err != nil {
		t.Fatal(err)
	}
	if got := loadUpdateChannel(dir); got != updateChannelStable {
		t.Fatalf("an installation that had opted in reads %q, want stable", got)
	}
	offerTestChannel(t)
	if got := loadUpdateChannel(dir); got != updateChannelTest {
		t.Fatalf("the saved choice was lost: %q", got)
	}
}

func TestUpdateChannelSettingDefaultsToStable(t *testing.T) {
	offerTestChannel(t)
	dir := t.TempDir()
	if got := loadUpdateChannel(dir); got != updateChannelStable {
		t.Fatalf("default channel %q", got)
	}
	if err := saveUpdateChannel(dir, "beta"); err == nil {
		t.Fatal("an unknown channel was saved")
	}
	if err := saveUpdateChannel(dir, updateChannelTest); err != nil {
		t.Fatal(err)
	}
	if got := loadUpdateChannel(dir); got != updateChannelTest {
		t.Fatalf("saved channel %q", got)
	}
	if err := saveUpdateChannel(dir, updateChannelStable); err != nil {
		t.Fatal(err)
	}
	if got := loadUpdateChannel(dir); got != updateChannelStable {
		t.Fatalf("saved channel %q", got)
	}
}

func TestTourChapterKindOpensOnlyATourAddress(t *testing.T) {
	if u, ok := tourChapterURL("tour:plans"); !ok || u != tourURL+"#plans" {
		t.Fatalf("plans = %q %v", u, ok)
	}
	for _, bad := range []string{"tour:", "tour:../x", "tour:a b", "tour:PLANS", "plans", "tour:x?y=1"} {
		if _, ok := tourChapterURL(bad); ok {
			t.Fatalf("%q accepted", bad)
		}
	}
}

// The repository moves from the TechSavage1989 user account to the
// TechSavageWorks organization: release URLs may name either owner, exactly,
// and nobody else.
func TestRepositoryURLsAcceptBothOwnersOnly(t *testing.T) {
	suffix := "/releases/tag/v3.5.11"
	for _, c := range []struct {
		url   string
		owner string
	}{
		{repositoryURL + suffix, "TechSavageWorks"},
		{"https://github.com/TechSavage1989/Server-Inventory-Configuration-Manager" + suffix, "TechSavage1989"},
		{"https://github.com/TechSavageWorks/Server-Inventory-Configuration-Manager" + suffix, "TechSavageWorks"},
	} {
		if owner, ok := repositoryURLOwner(c.url, suffix); !ok || owner != c.owner {
			t.Fatalf("%s: owner %q, %v; want %q", c.url, owner, ok, c.owner)
		}
	}
	for _, bad := range []string{
		"https://github.com/evil/Server-Inventory-Configuration-Manager" + suffix,
		"https://github.com/TechSavageWorksEvil/Server-Inventory-Configuration-Manager" + suffix,
		"https://github.com/techsavageworks/Server-Inventory-Configuration-Manager" + suffix,
		"https://github.com/TechSavageWorks/Other-Repository" + suffix,
		"https://github.com/TechSavageWorks/Server-Inventory-Configuration-Manager/releases/tag/v3.5.12",
		"http://github.com/TechSavageWorks/Server-Inventory-Configuration-Manager" + suffix,
		"https://evil.example/TechSavageWorks/Server-Inventory-Configuration-Manager" + suffix,
		"https://github.com/TechSavageWorks/Server-Inventory-Configuration-Manager" + suffix + "?x=1",
	} {
		if owner, ok := repositoryURLOwner(bad, suffix); ok {
			t.Fatalf("%s accepted as owner %q", bad, owner)
		}
	}
}

// The Test channel's release listing may follow GitHub's API redirect for a
// moved repository (/repositories/<id>/releases), and nothing else.
func TestReleasesAPIURLAllowsOnlyTheListingUnderEitherOwner(t *testing.T) {
	for _, good := range []string{
		testReleasesURL,
		"https://api.github.com/repos/TechSavageWorks/Server-Inventory-Configuration-Manager/releases?per_page=30",
		"https://api.github.com/repositories/123456789/releases?per_page=30",
		"https://api.github.com/repositories/1/releases",
		"https://API.GitHub.com:443/repositories/42/releases",
	} {
		u, err := url.Parse(good)
		if err != nil || !isReleasesAPIURL(u) {
			t.Fatalf("%s refused (%v)", good, err)
		}
	}
	for _, bad := range []string{
		"http://api.github.com/repositories/1/releases",
		"https://api.github.com:8443/repositories/1/releases",
		"https://user:secret@api.github.com/repositories/1/releases",
		"https://api.github.com/repositories/1/releases#x",
		"https://api.github.com/repositories/abc/releases",
		"https://api.github.com/repositories//releases",
		"https://api.github.com/repositories/1/releases/assets/7",
		"https://api.github.com/repositories/1/releases/../../user",
		"https://api.github.com/repositories/1/releases%2F..%2Fuser",
		"https://api.github.com/repos/evil/Server-Inventory-Configuration-Manager/releases",
		"https://api.github.com/repos/TechSavageWorks/Other-Repository/releases",
		"https://api.github.com/repos/TechSavageWorks/Server-Inventory-Configuration-Manager/releases/latest",
		"https://api.github.com/user",
		"https://api.github.com.evil.example/repositories/1/releases",
		"https://github.com/repositories/1/releases",
	} {
		u, err := url.Parse(bad)
		if err == nil && isReleasesAPIURL(u) {
			t.Fatalf("%s allowed", bad)
		}
	}
	if isReleasesAPIURL(nil) {
		t.Fatal("a missing URL was allowed")
	}
}
