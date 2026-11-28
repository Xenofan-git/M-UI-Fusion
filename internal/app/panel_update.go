package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"
)

const panelReleaseBase = "https://github.com/Xenofan-git/M-UI-Fusion/releases/download/"
const panelReleaseAPI = "https://api.github.com/repos/Xenofan-git/M-UI-Fusion/releases/latest"

var panelStableTag = regexp.MustCompile("^v(0|[1-9][0-9]{0,8})\\.(0|[1-9][0-9]{0,8})\\.(0|[1-9][0-9]{0,8})$")
var panelUpdateMu sync.Mutex

func panelVersion(tag string) ([3]int, bool) {
	var result [3]int
	parts := panelStableTag.FindStringSubmatch(tag)
	if len(parts) != 4 {
		return result, false
	}
	for i := range result {
		result[i], _ = strconv.Atoi(parts[i+1])
	}
	return result, true
}

func newerPanelVersion(current, latest string) bool {
	a, ok := panelVersion(current)
	b, valid := panelVersion(latest)
	if !ok || !valid {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return b[i] > a[i]
		}
	}
	return false
}

func panelAssetName() string {
	if runtime.GOOS == "windows" && runtime.GOARCH == "amd64" {
		return "m-ui-windows-amd64.zip"
	}
	if runtime.GOOS != "linux" {
		return ""
	}
	arch := runtime.GOARCH
	switch arch {
	case "386", "amd64", "arm64", "s390x":
	case "arm":
		arch = ""
		if info, ok := debug.ReadBuildInfo(); ok {
			for _, s := range info.Settings {
				if s.Key == "GOARM" {
					n := strings.Split(s.Value, ",")[0]
					if n == "5" || n == "6" || n == "7" {
						arch = "armv" + n
					}
				}
			}
		}
		if arch == "" {
			return ""
		}
	default:
		return ""
	}
	return "m-ui-linux-" + arch + ".tar.gz"
}

func panelReleaseUsable(release githubRelease, asset string) bool {
	if _, ok := panelVersion(release.TagName); !ok || release.Draft || release.Prerelease || asset == "" {
		return false
	}
	hasAsset, hasChecksum := false, false
	for _, a := range release.Assets {
		if a.Size <= 0 || a.Size > maximumDownload || a.URL != panelReleaseBase+release.TagName+"/"+a.Name {
			continue
		}
		if a.Name == asset {
			hasAsset = true
		}
		if a.Name == "SHA256SUMS" && a.Size <= 1<<20 {
			hasChecksum = true
		}
	}
	return hasAsset && hasChecksum
}

func fetchPanelRelease(ctx context.Context) (githubRelease, error) {
	var release githubRelease
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, panelReleaseAPI, nil)
	if err != nil {
		return release, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "M-UI-Fusion/"+appVersion)
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return release, fmt.Errorf("GitHub release check failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return release, fmt.Errorf("GitHub release check: HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&release); err != nil {
		return release, fmt.Errorf("Invalid GitHub release response")
	}
	if _, ok := panelVersion(release.TagName); !ok || release.Draft || release.Prerelease {
		return release, fmt.Errorf("No stable release found")
	}
	return release, nil
}

// Only the standard root-owned native systemd installation may launch the
// existing updater. Docker, OpenRC, Windows and custom installations remain
// manual; the updater must never be a child of the service it restarts.
func nativePanelUpdateSupported(ctx context.Context) bool {
	if runtime.GOOS != "linux" || os.Geteuid() != 0 {
		return false
	}
	exe, err := os.Executable()
	if err != nil || exe != "/usr/local/m-ui/m-ui" {
		return false
	}
	if !trustedPanelUpdateFiles() {
		return false
	}
	if _, err := exec.LookPath("systemd-run"); err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	pid, err := exec.CommandContext(ctx, "systemctl", "show", "m-ui.service", "-p", "MainPID", "--value").Output()
	return err == nil && strings.TrimSpace(string(pid)) == strconv.Itoa(os.Getpid())
}

const panelUpdateUnit = "m-ui-panel-update.service"

func panelUpdateJobState(output string) string {
	fields := map[string]string{}
	for _, line := range strings.Split(output, "\n") {
		key, value, ok := strings.Cut(line, "=")
		if ok {
			fields[key] = value
		}
	}
	if fields["LoadState"] == "not-found" {
		return "idle"
	}
	switch fields["ActiveState"] {
	case "activating", "deactivating", "reloading":
		return "running"
	case "active":
		if fields["SubState"] == "exited" && fields["Result"] == "success" {
			return "succeeded"
		}
		return "running"
	case "failed":
		return "failed"
	case "inactive":
		return "idle"
	}
	return "unknown"
}

func panelUpdateJob(ctx context.Context) string {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "systemctl", "show", panelUpdateUnit,
		"-p", "LoadState", "-p", "ActiveState", "-p", "SubState", "-p", "Result").Output()
	if err != nil && len(out) == 0 {
		return "unknown"
	}
	return panelUpdateJobState(string(out))
}

func panelUpdateRequestAllowed(r *http.Request) bool {
	// A custom header and JSON prevent a cross-site HTML form from initiating
	// the privileged update. Authentication is enforced by the route wrapper.
	return r.Header.Get("X-MUI-Panel-Update") == "1" &&
		strings.EqualFold(strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]), "application/json") &&
		r.Header.Get("Sec-Fetch-Site") != "cross-site"
}

func (a *App) handlePanelUpdate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	fail := func(status int, msg string) {
		writeJSON(w, status, apiResponse{Message: msg})
	}
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		fail(http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var input struct {
		Tag string `json:"tag"`
	}
	if r.Method == http.MethodPost {
		if !panelUpdateRequestAllowed(r) {
			fail(http.StatusForbidden, "Update confirmation required")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		if err := decodeJSON(r, &input); err != nil || !newerPanelVersion(appVersion, input.Tag) {
			fail(http.StatusBadRequest, "A newer stable release is required")
			return
		}
		panelUpdateMu.Lock()
		defer panelUpdateMu.Unlock()
	}
	release, err := fetchPanelRelease(r.Context())
	if err != nil {
		fail(http.StatusBadGateway, err.Error())
		return
	}
	_, comparable := panelVersion(appVersion)
	newer := newerPanelVersion(appVersion, release.TagName)
	native := nativePanelUpdateSupported(r.Context())
	job := "unavailable"
	if native {
		job = panelUpdateJob(r.Context())
	}
	canInstall := newer && panelReleaseUsable(release, panelAssetName()) && native && job != "running" && job != "unknown"
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, apiResponse{OK: true, Data: map[string]any{
			"current": appVersion, "latest": release.TagName, "newer": newer, "comparable": comparable, "canInstall": canInstall, "job": job,
		}})
		return
	}
	if !canInstall || input.Tag != release.TagName {
		fail(http.StatusConflict, "Release changed or automatic update unavailable; check again")
		return
	}
	// No user-provided commands or URLs. The tag is strict stable semver and
	// must match GitHub's current release, with an appropriate asset and hash.
	// A single fixed transient unit prevents concurrent update jobs.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	// Only discard the completed transient unit, never a running updater.
	if job == "succeeded" || job == "failed" {
		if err := exec.CommandContext(ctx, "systemctl", "stop", panelUpdateUnit).Run(); err != nil {
			fail(http.StatusConflict, "Could not clear the previous update result")
			return
		}
		_ = exec.CommandContext(ctx, "systemctl", "reset-failed", panelUpdateUnit).Run()
	}
	err = exec.CommandContext(ctx, "systemd-run", "--no-block",
		"--unit=m-ui-panel-update", "--property=Type=oneshot", "--property=RemainAfterExit=yes",
		"--property=TimeoutStartSec=10min", "--property=UMask=0077",
		"/usr/local/m-ui/m-ui.sh", "update", "--version", release.TagName).Run()
	if err != nil {
		fail(http.StatusConflict, "Could not start update (possibly already running); check journalctl -u m-ui-panel-update")
		return
	}
	writeJSON(w, http.StatusAccepted, apiResponse{OK: true})
}
