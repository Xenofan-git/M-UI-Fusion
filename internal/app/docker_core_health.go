package app

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Read-only local probe for the managed Docker installer. Never pass the
// controller key in argv, disclose it, use a proxy or follow redirects.
func runDockerCoreHealth(args []string) error {
	fs := flag.NewFlagSet("docker-core-health", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("data-dir", "/opt/m-ui/data", "persistent state directory")
	if fs.Parse(args) != nil || fs.NArg() != 0 {
		return errors.New("invalid health arguments")
	}
	f, err := os.Open(filepath.Join(*dir, stateFileName))
	if err != nil {
		return errors.New("Mihomo health: state unavailable")
	}
	defer f.Close()
	var s struct {
		Settings struct {
			Address string `json:"apiAddress"`
			Secret  string `json:"apiSecret"`
		} `json:"settings"`
	}
	if json.NewDecoder(io.LimitReader(f, 32<<20)).Decode(&s) != nil || strings.TrimSpace(s.Settings.Secret) == "" {
		return errors.New("Mihomo health: state or controller key invalid")
	}
	host, port := hostPortFromAddress(s.Settings.Address)
	switch host {
	case "", "0.0.0.0", "localhost":
		host = "127.0.0.1"
	case "::":
		host = "::1"
	}
	ip := net.ParseIP(host)
	if port == 0 || ip == nil || !ip.IsLoopback() {
		return errors.New("Mihomo health: local controller address required")
	}
	transport := &http.Transport{DisableKeepAlives: true}
	defer transport.CloseIdleConnections()
	c := &http.Client{Transport: transport, Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	u := "http://" + net.JoinHostPort(host, strconv.Itoa(port)) + "/version"
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return errors.New("Mihomo health: invalid controller address")
	}
	req.Header.Set("Authorization", "Bearer "+s.Settings.Secret)
	res, err := c.Do(req)
	if err != nil {
		return errors.New("Mihomo health: controller unresponsive")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("Mihomo health: controller returned HTTP %d", res.StatusCode)
	}
	var reply struct{ Version string }
	if json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&reply) != nil || !regexp.MustCompile(`^[a-zA-Z0-9._+~-]{1,80}$`).MatchString(reply.Version) {
		return errors.New("Mihomo health: invalid version response")
	}
	fmt.Println(reply.Version)
	return nil
}
