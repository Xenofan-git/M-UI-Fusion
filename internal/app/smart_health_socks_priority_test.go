package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestSmartSocksPriorityDefaultAndSavedFalse(t *testing.T) {
	var legacy, disabled SmartHealthSettings
	if err := json.Unmarshal([]byte("{}"), &legacy); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte("{\"socks5Priority\":false}"), &disabled); err != nil {
		t.Fatal(err)
	}
	if !smartPriorityEnabled(legacy) || !smartPriorityEnabled(defaultSmartHealth()) || smartPriorityEnabled(disabled) {
		t.Fatal("wrong default/migration")
	}
	p, err := json.Marshal(disabled)
	if err != nil {
		t.Fatal(err)
	}
	var round SmartHealthSettings
	if err = json.Unmarshal(p, &round); err != nil || smartPriorityEnabled(round) {
		t.Fatalf("explicit false lost: %s %v", p, err)
	}
	if smartSettingsEqual(legacy, disabled) {
		t.Fatal("priority change not detected")
	}
}

func TestSmartSocksPlanDeduplicates(t *testing.T) {
	proxies := []map[string]any{{"name": "LaLune", "type": "socks5"}, {"name": "Other", "type": "vless"}, {"name": "Unused", "type": "socks5"}}
	groups := []smartGroup{{"G1", "https://example.invalid", 8000, map[string]bool{"LaLune": true, "Other": true}}, {"G2", "https://example.invalid/2", 5000, map[string]bool{"LaLune": true}}}
	want := []smartGroup{{"LaLune", "https://example.invalid", 8000, map[string]bool{"LaLune": true}}}
	if got := smartSocksPlan(proxies, groups); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestSmartSocksPriorityCycleOrder(t *testing.T) {
	for _, tc := range []struct {
		name, mode                 string
		enabled, socksOK, directOK bool
		want                       []string
		wantMode                   string
		count                      int
	}{
		{"normal", "normal", true, true, false, []string{"socks", "groups"}, "normal", 1},
		{"degraded", "degraded", true, false, true, []string{"socks", "groups", "controls"}, "degraded", 0},
		{"offline priority fails", "offline", true, false, false, []string{"socks", "controls"}, "offline", 0},
		{"offline SOCKS recovered", "offline", true, true, false, []string{"socks", "groups"}, "normal", 1},
		{"disabled keeps previous behavior", "offline", false, true, false, []string{"controls"}, "offline", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := defaultSmartHealth()
			cfg.Socks5Priority = &tc.enabled
			var order []string
			r := smartRunCycle(context.Background(), cfg, tc.mode, true,
				func(context.Context) smartScanResult {
					order = append(order, "groups")
					return smartScanResult{Healthy: map[string]bool{}, Known: true}
				},
				func(context.Context, []string, bool) []smartServiceResult {
					order = append(order, "controls")
					return []smartServiceResult{{"vk", tc.directOK, 1}}
				},
				func(context.Context) bool { return true },
				func(context.Context) smartScanResult {
					order = append(order, "socks")
					m := map[string]bool{}
					if tc.socksOK {
						m["LaLune"] = true
					}
					return smartScanResult{Healthy: m, Known: true}
				})
			if !reflect.DeepEqual(order, tc.want) || r.Mode != tc.wantMode || r.Healthy != tc.count {
				t.Fatalf("order=%v result=%+v", order, r)
			}
		})
	}
}

func TestSmartSocksPriorityDelayEndpoint(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/proxies/LaLune T6/delay" || r.URL.Query().Get("timeout") != "1000" {
			t.Errorf("unexpected request %s", r.URL.String())
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{\"delay\":42}"))
	}))
	defer srv.Close()
	plan := &smartPlan{Socks5: []smartGroup{{"LaLune T6", "https://example.invalid", 1000, map[string]bool{"LaLune T6": true}}}}
	got := smartScanGroups(context.Background(), plan, srv.Listener.Addr().String(), "", true)
	if !got.Known || !got.Healthy["LaLune T6"] {
		t.Fatalf("got %+v", got)
	}
}
