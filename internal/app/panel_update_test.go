package app

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestPanelBuildReplacementRequiresExactStableTag(t *testing.T) {
	for _, tc := range []struct {
		current, req  string
		replace, want bool
	}{
		{"v1.0.0", "v1.0.0", true, true},
		{"v1.0.0", "v1.0.0", false, false},
		{"v1.0.0", "v1.0.1", false, true},
		{"v1.0.0", "v1.0.1", true, false},
		{"v1.0.1", "v1.0.0", true, false},
		{"v1.0.1", "v1.0.0", false, false},
		{"dev", "dev", true, false},
		{"v1.0.0-rc.1", "v1.0.0-rc.1", true, false},
	} {
		if got := keepPanelBuildTag(tc.current, tc.req, tc.replace); got != tc.want {
			t.Fatalf("%+v: got %t", tc, got)
		}
	}
}

func TestPanelBuildManifestUsesArchitectureBinary(t *testing.T) {
	amd, arm := strings.Repeat("a", 64), strings.Repeat("b", 64)
	doc := fmt.Sprintf("%s  m-ui-linux-amd64\n%s  m-ui-linux-arm64\n", amd, arm)
	if hash, ok := parsePanelBuildManifest([]byte(doc), "m-ui-linux-arm64"); !ok || hash != arm {
		t.Fatalf("wrong binary hash: %q, %t", hash, ok)
	}
	for _, tc := range []string{"m-ui-linux-arm64.tar.gz", "m-ui-linux-s390x"} {
		if _, ok := parsePanelBuildManifest([]byte(doc), tc); ok {
			t.Fatalf("unexpected match for %q", tc)
		}
	}
	if _, ok := parsePanelBuildManifest([]byte(doc+doc), "m-ui-linux-arm64"); ok {
		t.Fatal("duplicate binary entry accepted")
	}
}

func TestPanelBuildManifestOfficialMetadataAndBodyIntegrity(t *testing.T) {
	data := strings.Repeat("a", 64) + "  m-ui-linux-arm64\n"
	d := sha256.Sum256([]byte(data))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, data) }))
	defer srv.Close()
	a := githubAsset{Name: panelBuildManifest, URL: panelReleaseBase + "v1.0.0/" + panelBuildManifest, Size: int64(len(data)), Digest: fmt.Sprintf("sha256:%x", d)}
	r := githubRelease{TagName: "v1.0.0", Assets: []githubAsset{a}}
	if _, ok := panelOfficialMetadata(r, panelBuildManifest); !ok {
		t.Fatal("official metadata rejected")
	}
	r.Assets = append(r.Assets, a)
	if _, ok := panelOfficialMetadata(r, panelBuildManifest); ok {
		t.Fatal("duplicate metadata accepted")
	}
	a.URL = srv.URL
	if body, err := fetchPanelBuildManifest(context.Background(), srv.Client(), a); err != nil || string(body) != data {
		t.Fatalf("verified body rejected: %v", err)
	}
	a.Digest = "sha256:" + strings.Repeat("b", 64)
	if _, err := fetchPanelBuildManifest(context.Background(), srv.Client(), a); err == nil {
		t.Fatal("tampered manifest accepted")
	}
	a.Digest = fmt.Sprintf("sha256:%x", d)
	a.Size--
	if _, err := fetchPanelBuildManifest(context.Background(), srv.Client(), a); err == nil {
		t.Fatal("overlong manifest accepted")
	}
}

func TestPanelBuildComparesRunningBinaryBytes(t *testing.T) {
	actual := "fixture architecture executable"
	wanted := fmt.Sprintf("%x", sha256.Sum256([]byte(actual)))
	if state, pub := comparePanelBuild(strings.NewReader(actual), wanted); state != "same" || pub != wanted {
		t.Fatalf("same: %q %q", state, pub)
	}
	if state, pub := comparePanelBuild(strings.NewReader(actual+" new build"), wanted); state != "different" || pub != wanted {
		t.Fatalf("different: %q %q", state, pub)
	}
	if state, pub := comparePanelBuild(strings.NewReader(""), wanted); state != "unavailable" || pub != "" {
		t.Fatalf("empty: %q %q", state, pub)
	}
}

func TestPanelUpdateJobIdentityRejectsStaleOrUntrustedDescriptions(t *testing.T) {
	id := strings.Repeat("a", 32)
	for _, tc := range []struct{ text, want string }{
		{"Description=" + panelUpdateDescription + id + "\nActiveState=active\n", id},
		{"Description=" + panelUpdateDescription + id + "tail\n", ""},
		{"Description=external service " + id + "\n", ""},
		{"Description=" + panelUpdateDescription + strings.Repeat("g", 32) + "\n", ""},
	} {
		if got := panelUpdateJobIdentity(tc.text); got != tc.want {
			t.Fatalf("got %q expected %q", got, tc.want)
		}
	}
}
