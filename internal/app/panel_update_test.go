package app

import (
	"net/http/httptest"
	"testing"
)

func TestPanelUpdateStableVersions(t *testing.T) {
	for _, c := range []struct {
		current, latest string
		want            bool
	}{
		{"v1.0.0", "v1.0.1", true}, {"v1.9.9", "v1.10.0", true},
		{"v1.0.0", "v1.0.0", false}, {"v1.0.1", "v1.0.0", false},
		{"v1.0.0", "v2.0.0-rc.1", false}, {"dev", "v1.0.0", false},
		{"v1.0.0", "v1.01.0", false}, {"v1.0.0", "v1.0.1;bad", false},
	} {
		if got := newerPanelVersion(c.current, c.latest); got != c.want {
			t.Fatalf("%s -> %s: %v", c.current, c.latest, got)
		}
	}
}

func TestPanelUpdateReleaseAssets(t *testing.T) {
	tag, name := "v1.0.1", "m-ui-linux-arm64.tar.gz"
	asset := githubAsset{Name: name, URL: panelReleaseBase + tag + "/" + name, Size: 100}
	hash := githubAsset{Name: "SHA256SUMS", URL: panelReleaseBase + tag + "/SHA256SUMS", Size: 100}
	r := githubRelease{TagName: tag, Assets: []githubAsset{asset, hash}}
	if !panelReleaseUsable(r, name) {
		t.Fatal("valid release rejected")
	}
	r.Assets[1].URL = "https://example.com/SHA256SUMS"
	if panelReleaseUsable(r, name) {
		t.Fatal("untrusted checksum accepted")
	}
	r.Assets[1] = hash
	r.Prerelease = true
	if panelReleaseUsable(r, name) {
		t.Fatal("prerelease accepted")
	}
}

func TestPanelUpdateRequiresExplicitJSON(t *testing.T) {
	r := httptest.NewRequest("POST", "/api/panel/update", nil)
	if panelUpdateRequestAllowed(r) {
		t.Fatal("unconfirmed request accepted")
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-MUI-Panel-Update", "1")
	if !panelUpdateRequestAllowed(r) {
		t.Fatal("explicit request rejected")
	}
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	if panelUpdateRequestAllowed(r) {
		t.Fatal("cross-site request accepted")
	}
}

func TestPanelUpdateJobStates(t *testing.T) {
	for _, c := range []struct{ input, want string }{
		{"LoadState=not-found\nActiveState=inactive\n", "idle"},
		{"LoadState=loaded\nActiveState=activating\nSubState=start\n", "running"},
		{"ActiveState=active\nSubState=exited\nResult=success\n", "succeeded"},
		{"ActiveState=failed\nResult=exit-code\n", "failed"},
		{"", "unknown"},
	} {
		if got := panelUpdateJobState(c.input); got != c.want {
			t.Fatalf("%q: got %q want %q", c.input, got, c.want)
		}
	}
}
