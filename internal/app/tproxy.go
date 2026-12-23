package app

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"time"
)

const tproxyPort = 17893
const tproxyListenerName = "MUI-TPROXY"

type TProxySettings struct {
	Enabled   bool     `json:"enabled"`
	Interface string   `json:"interface"`
	Subnet    string   `json:"subnet"`
	Clients   []string `json:"clients"` // optional MAC address allowlist; empty means all
}

type tproxyNetwork struct {
	Interface string `json:"interface"`
	Subnet    string `json:"subnet"`
	Address   string `json:"address"`
}

type tproxyClient struct {
	IP  string `json:"ip"`
	MAC string `json:"mac"`
}

type tproxyView struct {
	Config          TProxySettings  `json:"config"`
	Networks        []tproxyNetwork `json:"networks"`
	Clients         []tproxyClient  `json:"clients"`
	ClientInterface string          `json:"clientInterface"`
	Supported       bool            `json:"supported"`
	Active          bool            `json:"active"`
	Port            int             `json:"port"`
	Reason          string          `json:"reason,omitempty"`
}

var tproxyIfacePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,14}$`)

func validTProxyInterface(name string) bool {
	if !tproxyIfacePattern.MatchString(name) {
		return false
	}
	name = strings.ToLower(name)
	for _, prefix := range []string{"lo", "tailscale", "tun", "tap", "wg", "lalune", "docker", "veth", "virbr", "csqtt", "br-"} {
		if strings.HasPrefix(name, prefix) {
			return false
		}
	}
	return true
}

func normalizeTProxySettings(c TProxySettings) (TProxySettings, error) {
	if !c.Enabled {
		// Preserve the previous selection for convenient later activation.
		if c.Interface == "" && c.Subnet == "" {
			c.Clients = nil
			return c, nil
		}
	}
	if !validTProxyInterface(c.Interface) {
		return c, fmt.Errorf("invalid LAN interface")
	}
	p, err := netip.ParsePrefix(c.Subnet)
	if err != nil || !p.Addr().Is4() || !p.Addr().IsPrivate() || p.Bits() < 16 || p.Bits() > 30 || p.Masked() != p {
		return c, fmt.Errorf("select a private IPv4 LAN subnet")
	}
	// Ensure even the end of the CIDR is inside the same RFC1918 block.
	b := p.Addr().As4()
	mask := uint32(0xffffffff) << uint(32-p.Bits())
	n := uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
	last := n | ^mask
	if !netip.AddrFrom4([4]byte{byte(last >> 24), byte(last >> 16), byte(last >> 8), byte(last)}).IsPrivate() {
		return c, fmt.Errorf("LAN subnet must be private")
	}
	if len(c.Clients) > 128 {
		return c, fmt.Errorf("too many selected devices")
	}
	clients := make([]string, 0, len(c.Clients))
	for _, raw := range c.Clients {
		mac, err := net.ParseMAC(strings.TrimSpace(raw))
		if err != nil || len(mac) != 6 || mac[0]&1 != 0 || mac.String() == "00:00:00:00:00:00" {
			return c, fmt.Errorf("invalid client MAC")
		}
		if !slices.Contains(clients, mac.String()) {
			clients = append(clients, mac.String())
		}
	}
	slices.Sort(clients)
	c.Clients = clients
	return c, nil
}

func tproxyConfig(s State) TProxySettings {
	if s.TProxy == nil {
		return TProxySettings{}
	}
	c := *s.TProxy
	c.Clients = append([]string(nil), c.Clients...)
	return c
}

func (m *CoreManager) tproxySnapshot() TProxySettings {
	m.mu.Lock()
	defer m.mu.Unlock()
	return tproxyConfig(m.state)
}

func (m *CoreManager) tproxyStatus() tproxyView {
	c := m.tproxySnapshot()
	v := tproxyView{Config: c, Port: tproxyPort, Networks: []tproxyNetwork{}, Clients: []tproxyClient{}}
	if err := tproxySupported(); err != nil {
		v.Reason = err.Error()
		return v
	}
	v.Supported = true
	networks, err := tproxyNetworks()
	if err != nil {
		v.Reason = err.Error()
		return v
	}
	v.Networks = networks
	if c.Interface != "" {
		v.Clients = tproxyClients(c.Interface)
		v.ClientInterface = c.Interface
	}
	if c.Enabled {
		if err := m.tproxyVerify(); err != nil {
			v.Reason = err.Error()
		} else {
			v.Active = true
		}
	}
	return v
}

func (m *CoreManager) tproxyVerify() error {
	c := m.tproxySnapshot()
	if !c.Enabled {
		return fmt.Errorf("TProxy is disabled")
	}
	if err := tproxyValidateNetwork(c); err != nil {
		return err
	}
	if err := tproxyVerifyHost(c); err != nil {
		return err
	}
	m.mu.Lock()
	pid := 0
	if m.cmd != nil && m.cmd.Process != nil {
		pid = m.cmd.Process.Pid
	}
	m.mu.Unlock()
	if !tproxyListenerReady(pid) {
		return fmt.Errorf("Mihomo TProxy listener is not ready; forwarding is blocked")
	}
	return nil
}

func (m *CoreManager) tproxyWaitListener() error {
	for end := time.Now().Add(8 * time.Second); time.Now().Before(end); time.Sleep(150 * time.Millisecond) {
		m.mu.Lock()
		pid := 0
		if m.cmd != nil && m.cmd.Process != nil {
			pid = m.cmd.Process.Pid
		}
		m.mu.Unlock()
		if tproxyListenerReady(pid) {
			return nil
		}
	}
	return fmt.Errorf("Mihomo did not open both TProxy sockets")
}

// Caller holds coreLifecycle. Only the TProxy portion of state is changed.
func (m *CoreManager) tproxySetConfig(c TProxySettings) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	old := m.state.TProxy
	m.state.TProxy = &c
	if err := m.saveLocked(); err != nil {
		m.state.TProxy = old
		return err
	}
	return nil
}

func (m *CoreManager) applyTProxy(c TProxySettings) error {
	c, err := normalizeTProxySettings(c)
	if err != nil {
		return err
	}
	if err = tproxySupported(); err != nil {
		return err
	}
	m.coreLifecycle.Lock()
	defer m.coreLifecycle.Unlock()
	old := m.tproxySnapshot()
	if old.Enabled && c.Enabled && old.Interface != c.Interface {
		return fmt.Errorf("disable TProxy before switching LAN interfaces")
	}
	if !c.Enabled {
		if err = tproxyDeactivate(); err != nil {
			return err
		}
		if err = m.tproxySetConfig(c); err != nil {
			return fmt.Errorf("firewall stopped; settings not saved: %w", err)
		}
		// The listener is loopback-only; remove on the next normal reload.
		// Disabling should not interrupt existing explicit proxy sessions.
		return m.writeConfig()
	}
	if err = tproxyValidateNetwork(c); err != nil {
		return err
	}
	if err = tproxyPreflight(c); err != nil {
		return err
	}
	m.mu.Lock()
	running := m.runningLocked()
	candidate := m.state
	candidate.TProxy = &c
	m.mu.Unlock()
	if !running {
		return fmt.Errorf("start Mihomo before enabling TProxy")
	}
	if _, err = renderStateConfig(candidate); err != nil {
		return err
	}
	if err = m.tproxySetConfig(c); err != nil {
		return err
	}
	// The listener stays the same for interface/client edits. Only restart
	// when it was not in the running configuration.
	if !old.Enabled || m.tproxyWaitListener() != nil {
		err = m.restartCoreManaged()
		if err == nil {
			err = m.tproxyWaitListener()
		}
	}
	if err == nil {
		err = tproxyActivate(c)
	}
	if err == nil {
		err = m.tproxyVerify()
	}
	if err != nil {
		// Keep a previous working firewall until its replacement is committed.
		// Revert exactly the panel settings and restore the original listener.
		originalErr := err
		// If activation partially succeeded, return to the old scoped policy.
		if old.Enabled {
			if e := tproxyActivate(old); e != nil {
				log.Printf("TProxy rollback firewall: %v", e)
			}
		} else {
			if e := tproxyDeactivate(); e != nil {
				log.Printf("TProxy rollback cleanup: %v", e)
			}
		}
		if e := m.tproxySetConfig(old); e != nil {
			return fmt.Errorf("%v; rollback settings failed: %w", originalErr, e)
		}
		if e := m.restartCoreManaged(); e != nil {
			return fmt.Errorf("%v; core rollback failed: %w", originalErr, e)
		}
		return originalErr
	}
	return nil
}

// At panel startup, reattach only an explicitly saved policy. Never touch
// host networking for a default/legacy disabled installation.
func (m *CoreManager) restoreTProxy() {
	c := m.tproxySnapshot()
	if !c.Enabled {
		return
	}
	m.coreLifecycle.Lock()
	defer m.coreLifecycle.Unlock()
	if err := tproxyValidateNetwork(c); err != nil {
		log.Printf("TProxy restore: %v", err)
		return
	}
	if err := tproxyActivate(c); err != nil {
		log.Printf("TProxy restore: %v", err)
	}
}

func (m *CoreManager) monitorTProxy() {
	t := time.NewTicker(15 * time.Second)
	defer t.Stop()
	for range t.C {
		c := m.tproxySnapshot()
		if !c.Enabled {
			continue
		}
		m.coreLifecycle.Lock()
		c = m.tproxySnapshot()
		if c.Enabled && tproxyValidateNetwork(c) == nil && tproxyVerifyHost(c) != nil {
			if err := tproxyActivate(c); err != nil {
				log.Printf("TProxy reconciliation: %v", err)
			}
		}
		m.coreLifecycle.Unlock()
	}
}

func (a *App) handleTProxy(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		v := a.manager.tproxyStatus()
		if iface := r.URL.Query().Get("interface"); iface != "" && slices.ContainsFunc(v.Networks, func(n tproxyNetwork) bool { return n.Interface == iface }) {
			v.Clients = tproxyClients(iface)
			v.ClientInterface = iface
		}
		writeJSON(w, http.StatusOK, apiResponse{OK: true, Data: v})
	case http.MethodPost:
		// JSON-only; session cookies cannot be used by a cross-origin HTML form.
		if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
			writeJSON(w, http.StatusUnsupportedMediaType, apiResponse{Message: "JSON required"})
			return
		}
		if site := r.Header.Get("Sec-Fetch-Site"); site == "cross-site" || site == "same-site" {
			writeJSON(w, http.StatusForbidden, apiResponse{Message: "cross-origin operation refused"})
			return
		}
		var c TProxySettings
		if err := decodeJSON(r, &c); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Message: "invalid TProxy settings"})
			return
		}
		if err := a.manager.applyTProxy(c); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Message: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{OK: true, Data: a.manager.tproxyStatus()})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Message: "method not allowed"})
	}
}
