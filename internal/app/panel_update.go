package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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
const panelBuildManifest = "BINARY-SHA256SUMS"
const panelBuildMarker = "# MUI_BUILD_EXPECTATION_V1"

const panelReleaseAPI = "https://api.github.com/repos/Xenofan-git/M-UI-Fusion/releases/latest"

var panelStableTag = regexp.MustCompile("^v(0|[1-9][0-9]{0,8})\\.(0|[1-9][0-9]{0,8})\\.(0|[1-9][0-9]{0,8})$")
var panelUpdateJobID = regexp.MustCompile("^[0-9a-f]{32}$")

const panelUpdateDescription = "M-UI Fusion panel update "

var panelSHA256 = regexp.MustCompile("^[0-9a-f]{64}$")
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

// Only exact architecture payloads are compared; archive SHA-256 changes
// are intentionally not treated as a change of the installed binary.
func keepPanelBuildTag(current, requested string, replaceBuild bool) bool {
	if replaceBuild {
		_, valid := panelVersion(current)
		return valid && current == requested
	}
	return newerPanelVersion(current, requested)
}

func panelOfficialMetadata(release githubRelease, name string) (githubAsset, bool) {
	var result githubAsset
	count := 0
	for _, asset := range release.Assets {
		if asset.Name == name {
			count++
			result = asset
		}
	}
	return result, count == 1 && result.URL == panelReleaseBase+release.TagName+"/"+name &&
		result.Size > 0 && result.Size <= 1<<20
}

func parsePanelBuildManifest(data []byte, binary string) (string, bool) {
	wanted := ""
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == binary {
			if wanted != "" || !panelSHA256.MatchString(fields[0]) {
				return "", false
			}
			wanted = fields[0]
		}
	}
	return wanted, wanted != ""
}

func fetchPanelBuildManifest(ctx context.Context, client *http.Client, asset githubAsset) ([]byte, error) {
	apiHash, ok := strings.CutPrefix(asset.Digest, "sha256:")
	if !ok || !panelSHA256.MatchString(apiHash) {
		return nil, fmt.Errorf("unverified release build manifest")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.URL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("release build manifest unavailable")
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, asset.Size+1))
	if err != nil || int64(len(data)) != asset.Size || fmt.Sprintf("%x", sha256.Sum256(data)) != apiHash {
		return nil, fmt.Errorf("release build manifest checksum mismatch")
	}
	return data, nil
}

func panelPublishedBuild(ctx context.Context, route panelChannelRoute, release githubRelease, archive string) (state, published string) {
	manifest, verified := panelOfficialMetadata(release, panelBuildManifest)
	if manifest.Name == "" {
		return "unknown", ""
	} // historical release without binary checksums
	if !verified || !strings.HasSuffix(archive, ".tar.gz") {
		return "unavailable", ""
	}
	client := route.client(15 * time.Second, func(req *http.Request, via []*http.Request) error {
		host := req.URL.Hostname()
		if len(via) >= 5 || req.URL.Scheme != "https" ||
			(host != "github.com" && host != "release-assets.githubusercontent.com" && host != "objects.githubusercontent.com") {
			return fmt.Errorf("non-release redirect")
		}
		return nil
	})
	data, err := fetchPanelBuildManifest(ctx, client, manifest)
	if err != nil {
		return "unavailable", ""
	}
	wanted, ok := parsePanelBuildManifest(data, strings.TrimSuffix(archive, ".tar.gz"))
	if !ok {
		return "unavailable", ""
	}
	return "verified", wanted
}

func panelBuildState(ctx context.Context, route panelChannelRoute, release githubRelease, archive string) (state, published string) {
	status, wanted := panelPublishedBuild(ctx, route, release, archive)
	if status != "verified" {
		return status, ""
	}
	actual := runningPanelBuildDigest()
	if actual == "" {
		return "unavailable", ""
	}
	if actual == wanted {
		return "same", wanted
	}
	return "different", wanted
}

func runningPanelBuildDigest() string {
	f, err := os.Open("/proc/self/exe")
	if err != nil {
		return ""
	}
	defer f.Close()
	return panelBinaryDigest(f)
}

func panelBinaryDigest(r io.Reader) string {
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(r, maximumDownload+1))
	if err != nil || n <= 0 || n > maximumDownload {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

func comparePanelBuild(r io.Reader, wanted string) (state, published string) {
	actual := panelBinaryDigest(r)
	if actual == "" {
		return "unavailable", ""
	}
	if actual == wanted {
		return "same", wanted
	}
	return "different", wanted
}

func nativePanelBuildReplaceSupported() bool {
	f, err := os.Open("/usr/local/m-ui/m-ui.sh")
	if err != nil {
		return false
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 1<<20))
	return err == nil && strings.Contains(string(data), "\n"+panelBuildMarker+"\n")
}

func fetchPanelRelease(ctx context.Context) (githubRelease, error) {
 return fetchPanelReleaseVia(ctx,panelChannelRoute{})
}

func fetchPanelReleaseVia(ctx context.Context, route panelChannelRoute) (githubRelease, error) {
	var release githubRelease
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, panelReleaseAPI, nil)
	if err != nil {
		return release, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "M-UI-Fusion/"+appVersion)
	client := route.client(20*time.Second,func(req *http.Request,via []*http.Request)error{
 if len(via)>=5||req.URL.Scheme!="https"||req.URL.Hostname()!="api.github.com"{return fmt.Errorf("non-release redirect")}
 return nil
})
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
	state, _ := panelUpdateJobDetails(ctx)
	return state
}

func panelUpdateJobDetails(ctx context.Context) (state, id string) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "systemctl", "show", panelUpdateUnit,
		"-p", "LoadState", "-p", "ActiveState", "-p", "SubState", "-p", "Result", "-p", "Description").Output()
	if err != nil && len(out) == 0 {
		return "unknown", ""
	}
	text := string(out)
	return panelUpdateJobState(text), panelUpdateJobIdentity(text)
}

func panelUpdateJobIdentity(output string) string {
	for _, line := range strings.Split(output, "\n") {
		if id, ok := strings.CutPrefix(line, "Description="+panelUpdateDescription); ok && panelUpdateJobID.MatchString(id) {
			return id
		}
	}
	return ""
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
 // Channel inventory is local only, and must work even when GitHub is blocked.
 if r.Method==http.MethodGet && r.URL.Query().Get("channels")=="1"{
  channels:=panelChannels(nil)
  if a.manager!=nil&&!dockerPanelRuntime()&&nativePanelUpdateSupported(r.Context()){channels=panelChannels(a.manager.outboundsSnapshot())}
  writeJSON(w,http.StatusOK,apiResponse{OK:true,Data:map[string]any{"channels":channels}})
  return
 }
	// Never look up or invoke native systemd jobs from a Docker container.
	if dockerPanelRuntime() {
		handleDockerPanelUpdate(w, r)
		return
	}
	// Read-only progress does not contact GitHub. It remains meaningful after
	// the old panel was restarted or release metadata temporarily changed.
	if r.Method == http.MethodGet && r.URL.Query().Get("progress") != "" {
		id := r.URL.Query().Get("progress")
		if !panelUpdateJobID.MatchString(id) {
			fail(http.StatusBadRequest, "Invalid update operation")
			return
		}
		state, currentDigest := "waiting", ""
		if nativePanelUpdateSupported(r.Context()) {
			job, activeID := panelUpdateJobDetails(r.Context())
			if activeID == id {
				state = job
			}
			if state == "succeeded" {
				currentDigest = runningPanelBuildDigest()
			}
		}
		writeJSON(w, http.StatusOK, apiResponse{OK: true, Data: map[string]string{
			"job": state, "current": appVersion, "currentBinarySHA256": currentDigest,
		}})
		return
	}
	var input struct {
		JobID        string `json:"jobID"`
		Tag          string `json:"tag"`
		ReplaceBuild bool   `json:"replaceBuild"`
		BinarySHA256 string `json:"binarySHA256"`
  Channel string `json:"channel"`
	}
	if r.Method == http.MethodPost {
		if !panelUpdateRequestAllowed(r) {
			fail(http.StatusForbidden, "Update confirmation required")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		if err := decodeJSON(r, &input); err != nil || !keepPanelBuildTag(appVersion, input.Tag, input.ReplaceBuild) || (input.JobID != "" && !panelUpdateJobID.MatchString(input.JobID)) {
			fail(http.StatusBadRequest, "Select a newer release or explicitly confirm a same-version build replacement")
			return
		}
	} else {
  input.Channel=r.URL.Query().Get("channel")
 }
 // Serialize local checks and updater start; progress polling alone bypasses the lock.
 panelUpdateMu.Lock()
 defer panelUpdateMu.Unlock()
 if len(input.Channel)>256 {fail(http.StatusBadRequest,"Invalid update channel");return}
 native:=nativePanelUpdateSupported(r.Context())
 if native&&panelUpdateJob(r.Context())=="running"{
  if r.Method==http.MethodPost{fail(http.StatusConflict,"An update is already running");return}
  writeJSON(w,http.StatusOK,apiResponse{OK:true,Data:map[string]any{"job":"running","current":appVersion}})
  return
 }
 route,err:=a.startPanelChannel(r.Context(),input.Channel)
 if err!=nil{fail(http.StatusBadGateway,err.Error());return}
 retained:=false
 defer func(){if !retained{route.stop()}}()
 release, err := fetchPanelReleaseVia(r.Context(),route)
	if err != nil {
		fail(http.StatusBadGateway, err.Error())
		return
	}
	_, comparable := panelVersion(appVersion)
	newer := newerPanelVersion(appVersion, release.TagName)
	job := "unavailable"
	if native {
		job = panelUpdateJob(r.Context())
	}
	archive := panelAssetName()
	ready := panelReleaseUsable(release, archive) && native && job != "running" && job != "unknown"
	canInstall := newer && ready
	buildState, published := "unavailable", ""
	canReplace := false
	_, verifiedInstaller := panelOfficialMetadata(release, "install.sh")
	bindable := ready && verifiedInstaller && nativePanelBuildReplaceSupported()
	if keepPanelBuildTag(appVersion, release.TagName, true) && ready {
		buildState, published = panelBuildState(r.Context(), route, release, archive)
		canReplace = bindable && (buildState == "different" || buildState == "unknown")
	} else if newer && bindable {
		_, published = panelPublishedBuild(r.Context(), route, release, archive)
	}
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, apiResponse{OK: true, Data: map[string]any{
			"current": appVersion, "latest": release.TagName, "newer": newer, "comparable": comparable, "canInstall": canInstall, "job": job,
			"canReplace": canReplace, "buildState": buildState, "binarySHA256": published,
		}})
		return
	}
	if input.Tag != release.TagName ||
		(input.ReplaceBuild && (!canReplace || input.BinarySHA256 != published)) ||
		(!input.ReplaceBuild && (!canInstall || input.BinarySHA256 != published)) {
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
	args := []string{"--no-block", "--unit=m-ui-panel-update", "--property=Type=oneshot",
		"--property=RemainAfterExit=yes", "--property=TimeoutStartSec=10min", "--property=UMask=0077"}
	if input.JobID != "" {
		args = append(args, "--description="+panelUpdateDescription+input.JobID)
	}
	if input.ReplaceBuild || published != "" {
		if published == "" {
			published = "legacy"
		}
		args = append(args, "--setenv=MUI_EXPECTED_BINARY_SHA256="+published)
	}
 args=append(args,route.updateEnvArgs()...)
 if route.unit!=""{
  // Downloads are staged before the panel service stops. Keep this private
  // proxy alive for the independent updater and clean it on success/failure.
  args=append(args,"--property=ExecStartPost=-/usr/bin/systemctl stop "+route.unit,"--property=ExecStopPost=-/usr/bin/systemctl stop "+route.unit)
 }
	args = append(args, "/usr/local/m-ui/m-ui.sh", "update", "--version", release.TagName)
	err = exec.CommandContext(ctx, "systemd-run", args...).Run()
	if err != nil {
		fail(http.StatusConflict, "Could not start update (possibly already running); check journalctl -u m-ui-panel-update")
		return
	}
 retained=route.unit!=""
	writeJSON(w, http.StatusAccepted, apiResponse{OK: true})
}
