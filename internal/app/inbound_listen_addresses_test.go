package app

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInboundListenAddressesFollowRouterAndExcludeTailscale(t *testing.T) {
	ifaces := []net.Interface{{Name: "eth0", Flags: net.FlagUp}, {Name: "wlan0", Flags: net.FlagUp}, {Name: "tailscale0", Flags: net.FlagUp}, {Name: "tsmts-host", Flags: net.FlagUp}, {Name: "lo", Flags: net.FlagUp | net.FlagLoopback}, {Name: "eth1"}}
	current := "192.168.10.148/24"
	source := func(iface net.Interface) ([]net.Addr, error) {
		m := map[string][]string{"eth0": {current, "fe80::1/64"}, "wlan0": {"192.168.77.1/24"}, "tailscale0": {"100.74.160.70/32"}, "tsmts-host": {"172.31.253.1/30"}, "lo": {"127.0.0.1/8"}, "eth1": {"192.168.2.248/24"}}
		out := []net.Addr{}
		for _, s := range m[iface.Name] {
			ip, n, e := net.ParseCIDR(s)
			if e != nil {
				t.Fatal(e)
			}
			n.IP = ip
			out = append(out, n)
		}
		return out, nil
	}
	got := collectInboundListenAddresses(ifaces, source)
	if len(got) != 2 || got[0] != (inboundListenAddress{"192.168.10.148", "eth0"}) || got[1] != (inboundListenAddress{"192.168.77.1", "wlan0"}) {
		t.Fatalf("%+v", got)
	}
	current = "192.168.1.250/24"
	got = collectInboundListenAddresses(ifaces, source)
	if len(got) != 2 || got[0].Address != "192.168.1.250" {
		t.Fatalf("new router address not reflected: %+v", got)
	}
}
func TestInboundListenAddressesReadOnly(t *testing.T) {
	a := &App{}
	w := httptest.NewRecorder()
	a.handleInboundListenAddresses(w, httptest.NewRequest(http.MethodPost, "/api/tools/inbound-listen-addresses", nil))
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
	w = httptest.NewRecorder()
	a.handleInboundListenAddresses(w, httptest.NewRequest(http.MethodGet, "/api/tools/inbound-listen-addresses", nil))
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var response struct {
		OK   bool
		Data struct{ Addresses []inboundListenAddress }
	}
	if json.Unmarshal(w.Body.Bytes(), &response) != nil || !response.OK || response.Data.Addresses == nil {
		t.Fatalf("%+v", response)
	}
}
