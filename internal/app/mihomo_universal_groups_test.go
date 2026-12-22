package app

import (
	"reflect"
	"testing"
)

func TestUniversalGroupMembersAndPriority(t *testing.T) {
	state := testBalancerState()
	state.Outbounds[4].SubscriptionIDs = []string{"sub-int"}
	state.Outbounds[4].Native = nil
	state.Outbounds[4].Proxies = []string{"INT - Germany", "INT - France"}
	state.Outbounds = append(state.Outbounds,
		MihomoOutbound{ID: "socks", Name: "SOCKS", Kind: "proxy", Type: "socks5", Server: "127.0.0.1", Port: 1080},
		MihomoOutbound{ID: "vless", Name: "VLESS", Kind: "proxy", Type: "vless", Server: "example.invalid", Port: 443, UUID: "11111111-2222-4333-8444-555555555555", Network: "tcp"},
		MihomoOutbound{ID: "fallback", Name: "Automatic", Kind: "group", Type: "fallback", Proxies: []string{"FOREIGN", "SOCKS", "VLESS"}, Interval: 30, TestURL: defaultMihomoTestURL},
		MihomoOutbound{ID: "selector", Name: "Internet", Kind: "group", Type: "select", Proxies: []string{"SOCKS", "VLESS", "FOREIGN", "Automatic"}, DefaultSelected: "Automatic"},
	)
	normalized, err := normalizeMihomoOutbounds(state.Outbounds)
	if err != nil {
		t.Fatal(err)
	}
	state.Outbounds = normalized
	g, src, members, subscribed, ok := balancerEditorSnapshot(state, "Automatic")
	if !ok || subscribed || len(src) != 0 || len(members) != 3 || members[0].Kind != "group" || members[1].Type != "socks5" || members[2].Type != "vless" {
		t.Fatalf("mixed membership missing: %+v", members)
	}
	if !reflect.DeepEqual(mihomoProxyGroupConfig(g)["proxies"], []string{"FOREIGN", "SOCKS", "VLESS"}) {
		t.Fatalf("priority lost: %+v", g)
	}
	selected := normalized[len(normalized)-1]
	if mihomoProxyGroupConfig(selected)["default-selected"] != "Automatic" {
		t.Fatal("manual selector default lost")
	}
	cyclic := append([]MihomoOutbound(nil), normalized...)
	cyclic[len(cyclic)-2].Proxies = []string{"Internet"}
	if _, err := normalizeMihomoOutbounds(cyclic); err == nil {
		t.Fatal("cyclic nested group accepted")
	}
}

func TestUniversalGroupDedicatedSOCKSListener(t *testing.T) {
	in := Inbound{Name: "Gateway SOCKS", Type: "socks", Listen: "127.0.0.1", Port: 10851, Enabled: true, Proxy: "Internet"}
	listener, err := managedInboundConfig(in)
	if err != nil {
		t.Fatal(err)
	}
	if listener["type"] != "socks" || listener["proxy"] != "Internet" || listener["port"] != 10851 {
		t.Fatalf("dedicated SOCKS5 listener lost its group: %+v", listener)
	}
}
