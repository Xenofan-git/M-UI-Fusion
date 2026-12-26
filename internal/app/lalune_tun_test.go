package app

import (
	"reflect"
	"testing"
)

func TestLaLuneTUNOutboundFixedRouting(t *testing.T) {
	item := MihomoOutbound{ID: "lab-lalune", Kind: "proxy", Name: "LaLune-TUN", Type: "lalune-tun"}
	out, err := normalizeMihomoOutbounds([]MihomoOutbound{item})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"name": "LaLune-TUN", "type": "direct", "udp": true, "ip-version": "ipv4", "interface-name": "lalune-tun0", "routing-mark": 20551}
	if got := mihomoProxyConfig(out[0]); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	for _, bad := range []MihomoOutbound{
		{Type: "lalune-tun", InterfaceName: "eth0"},
		{Type: "lalune-tun", RoutingMark: 1},
		{Type: "lalune-tun", IPVersion: "ipv6"},
		{Type: "lalune-tun", DialerProxy: "DIRECT"},
		{Type: "lalune-tun", Server: "example.com"},
		{Type: "lalune-tun", Native: map[string]any{"type": "direct", "interface-name": "eth0"}},
	} {
		if err := validateMihomoProxy(bad); err == nil {
			t.Fatalf("unsafe setting accepted: %#v", bad)
		}
	}
}
