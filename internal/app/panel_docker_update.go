package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"time"
)

const panelDockerManifest = "DOCKER-SHA256SUMS"

func dockerPanelRuntime() bool {
	if runtime.GOOS != "linux" {
		return false
	}
	// Docker places this marker even when cgroup paths are namespaced.
	// An explicit opt-in supports restricted container runtimes; either marker
	// only deactivates the native updater, never authorizes any new operation.
	if os.Getenv("MUI_RUNTIME") == "docker" {
		return true
	}
	_, err := os.Stat("/.dockerenv")
	return err == nil
}

func dockerPanelBinaryName(arch string) string {
	switch arch {
	case "amd64", "arm64":
		return "m-ui-docker-linux-" + arch
	default:
		return ""
	}
}

func panelDockerBuild(ctx context.Context, client *http.Client, release githubRelease, arch, running string) (state, published string) {
	_, stable := panelVersion(release.TagName)
	name := dockerPanelBinaryName(arch)
	installer, installerOK := panelOfficialMetadata(release, "docker-install.sh")
	manifest, manifestOK := panelOfficialMetadata(release, panelDockerManifest)
	if !stable || release.Draft || release.Prerelease || name == "" || !installerOK || !manifestOK || !panelSHA256.MatchString(running) {
		return "unavailable", ""
	}
	data, err := fetchPanelBuildManifest(ctx, client, manifest)
	if err != nil {
		return "unavailable", ""
	}
	manifestInstaller, ok := parsePanelBuildManifest(data, "docker-install.sh")
	if !ok || installer.Digest != "sha256:"+manifestInstaller {
		return "unavailable", ""
	}
	published, ok = parsePanelBuildManifest(data, name)
	if !ok {
		return "unavailable", ""
	}
	if running == published {
		return "same", published
	}
	return "different", published
}

func dockerPanelUpdateData(ctx context.Context, client *http.Client, current string, release githubRelease, releaseErr error, arch, running string) map[string]any {
	data := map[string]any{
		"current": current, "latest": "", "newer": false, "comparable": false, "canInstall": false,
		"job": "unavailable", "canReplace": false, "buildState": "unavailable", "binarySHA256": "",
		"updateMode": "docker", "dockerStatus": "unavailable",
	}
	if releaseErr != nil {
		return data
	}
	_, comparable := panelVersion(current)
	newer := newerPanelVersion(current, release.TagName)
	data["latest"], data["newer"], data["comparable"] = release.TagName, newer, comparable
	if !comparable {
		return data
	}
	if newerPanelVersion(release.TagName, current) {
		data["dockerStatus"] = "ahead"
		return data
	}
	state, published := panelDockerBuild(ctx, client, release, arch, running)
	data["buildState"], data["binarySHA256"] = state, published
	switch state {
	case "same":
		data["dockerStatus"] = "current"
	case "different":
		data["dockerStatus"] = "available"
	}
	return data
}

func handleDockerPanelUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost || r.URL.Query().Get("progress") != "" {
		writeJSON(w, http.StatusConflict, apiResponse{Message: "Docker updates must be performed on the host; the native updater is disabled"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	release, err := fetchPanelRelease(ctx)
	client := &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		switch req.URL.Hostname() {
		case "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com":
			if req.URL.Scheme == "https" && len(via) < 5 {
				return nil
			}
		}
		return fmt.Errorf("non-release redirect")
	}}
	writeJSON(w, http.StatusOK, apiResponse{OK: true, Data: dockerPanelUpdateData(ctx, client, appVersion, release, err, runtime.GOARCH, runningPanelBuildDigest())})
}
