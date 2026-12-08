package app

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type panelDockerFixtureTransport func(*http.Request) (*http.Response, error)

func (fn panelDockerFixtureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func TestDockerUpdateRejectsNativePostAndProgress(t *testing.T) {
	t.Setenv("MUI_RUNTIME", "docker")
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/api/panel/update"},
		{http.MethodGet, "/api/panel/update?progress=aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"tag":"v1.0.0","replaceBuild":true}`))
		req.Header.Set("X-MUI-Panel-Update", "1")
		req.Header.Set("Content-Type", "application/json")
		out := httptest.NewRecorder()
		(&App{}).handlePanelUpdate(out, req)
		if out.Code != http.StatusConflict || !strings.Contains(out.Body.String(), "native updater is disabled") {
			t.Fatalf("%s %s: %d %s", tc.method, tc.path, out.Code, out.Body)
		}
	}
}

func TestDockerUpdateAvailabilityUsesVerifiedReleaseManifest(t *testing.T) {
	tag := "v1.0.0"
	amd, arm, installer := strings.Repeat("a", 64), strings.Repeat("b", 64), strings.Repeat("c", 64)
	doc := fmt.Sprintf("%s  docker-install.sh\n%s  m-ui-docker-linux-amd64\n%s  m-ui-docker-linux-arm64\n", installer, amd, arm)
	asset := githubAsset{Name: panelDockerManifest, URL: panelReleaseBase + tag + "/" + panelDockerManifest, Size: int64(len(doc)), Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(doc)))}
	release := githubRelease{TagName: tag, Assets: []githubAsset{
		{Name: "docker-install.sh", URL: panelReleaseBase + tag + "/docker-install.sh", Size: 400, Digest: "sha256:" + installer},
		asset,
	}}
	hits := 0
	body := doc
	client := &http.Client{Transport: panelDockerFixtureTransport(func(req *http.Request) (*http.Response, error) {
		hits++
		if req.URL.String() != asset.URL {
			return nil, fmt.Errorf("unexpected URL: %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	for _, tc := range []struct{ arch, current, sha, want string }{
		{"amd64", tag, amd, "current"},
		{"arm64", tag, arm, "current"},
		{"arm64", tag, amd, "available"},
		{"amd64", "v0.9.9", arm, "available"},
		{"amd64", "v1.1.0", amd, "ahead"},
		{"arm64", "dev", arm, "unavailable"},
		{"s390x", tag, amd, "unavailable"},
	} {
		info := dockerPanelUpdateData(context.Background(), client, tc.current, release, nil, tc.arch, tc.sha)
		if info["dockerStatus"] != tc.want || info["updateMode"] != "docker" || info["canInstall"] != false || info["canReplace"] != false {
			t.Fatalf("%+v => %v", tc, info)
		}
	}
	if hits != 4 {
		t.Fatalf("expected 4 eligible verified requests, got %d", hits)
	}
	body = strings.Replace(doc, amd, arm, 1)
	if s, _ := panelDockerBuild(context.Background(), client, release, "amd64", amd); s != "unavailable" {
		t.Fatal("tampered manifest accepted")
	}
	body = doc
	release.Assets[0].Digest = "sha256:" + amd
	if s, _ := panelDockerBuild(context.Background(), client, release, "amd64", amd); s != "unavailable" {
		t.Fatal("unbound script digest accepted")
	}
	release.Assets[0].Digest = "sha256:" + installer
	release.Assets[1].URL = "https://example.test/DOCKER-SHA256SUMS"
	if s, _ := panelDockerBuild(context.Background(), client, release, "amd64", amd); s != "unavailable" {
		t.Fatal("untrusted manifest URL accepted")
	}
	fail := dockerPanelUpdateData(context.Background(), client, tag, githubRelease{}, fmt.Errorf("offline"), "amd64", amd)
	out, err := json.Marshal(fail)
	if err != nil || !strings.Contains(string(out), `"dockerStatus":"unavailable"`) {
		t.Fatalf("offline status %s %v", out, err)
	}
}
