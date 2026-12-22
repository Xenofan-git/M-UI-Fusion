package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"reflect"
	"sync"
	"sync/atomic"
	"time"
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


func TestSmartSocksIndependentIntervalAndToggle(t *testing.T) {
	cfg := defaultSmartHealth()
	if smartSocksIntervalSeconds(SmartHealthSettings{}) != 15 || smartSocksIntervalSeconds(cfg) != 15 {
		t.Fatal("legacy and new schedules must default to 15 seconds")
	}
	for _, invalid := range []int{0, 4, 3601} {
		bad := cfg
		bad.Socks5IntervalSeconds = &invalid
		if validateSmartHealth(bad) == nil {
			t.Fatalf("accepted invalid interval %d", invalid)
		}
	}
	seconds := 12
	cfg.Socks5IntervalSeconds = &seconds
	cfg.Enabled = true
	blob, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var round SmartHealthSettings
	if err = json.Unmarshal(blob, &round); err != nil || smartSocksIntervalSeconds(round) != 12 {
		t.Fatalf("interval did not persist: %v %+v", err, round)
	}
	var direct, groups atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/proxies/LaLune/delay" {
			direct.Add(1)
			w.Write([]byte(`{"delay":42}`))
		} else {
			groups.Add(1)
			w.Write([]byte(`{"Other":33}`))
		}
	}))
	defer srv.Close()
	plan := &smartPlan{
		Groups: []smartGroup{{"G", "https://example.invalid", 1000, map[string]bool{"LaLune":true,"Other":true}}},
		Socks5: []smartGroup{{"LaLune", "https://example.invalid", 1000, map[string]bool{"LaLune":true}}},
	}
	normalNext := time.Now().Add(3*time.Minute)
	m := &CoreManager{state:State{SmartHealth:&cfg},cmd:&exec.Cmd{},started:time.Now(),smartHealth:smartRuntime{applied:plan,status:smartStatus{Mode:"normal",Next:normalNext}}}
	m.watchdog.controller = srv.Listener.Addr().String()
	m.smartSocksTick()
	m.smartSocksTick()
	if direct.Load()!=1 || groups.Load()!=0 {
		t.Fatalf("separate timer must only hit SOCKS5 and cache result: direct=%d groups=%d",direct.Load(),groups.Load())
	}
	status := m.smartSocksStatusLocked(cfg)
	if !status.Active || !status.Known || status.Healthy!=1 || status.Total!=1 || status.Next.Sub(status.Last) < 11*time.Second || status.Next.Sub(status.Last) > 12*time.Second {
		t.Fatalf("status/schedule: %+v",status)
	}
	// A regular cycle can reuse the fresh direct result without an extra request.
	if !m.smartSocksScan(context.Background(),plan,srv.Listener.Addr().String(),"").Healthy["LaLune"] || direct.Load()!=1 {
		t.Fatal("general scan did not reuse the cached result")
	}
	m.smartHealth.socks.next = time.Now().Add(-time.Second)
	m.smartSocksTick()
	if direct.Load()!=2 || groups.Load()!=0 || !m.smartHealth.status.Next.Equal(normalNext) {
		t.Fatal("separate cycle changed the ordinary schedule")
	}
	// Setting a new interval is detected immediately; disabling stops probes.
	nextSeconds:=20
	cfg.Socks5IntervalSeconds=&nextSeconds
	m.smartSocksTick()
	if direct.Load()!=3 || m.smartHealth.socks.seconds!=20 {
		t.Fatal("interval change not applied")
	}
	disabled:=false
	cfg.Socks5Priority=&disabled
	m.smartSocksTick()
	if direct.Load()!=3 || m.smartSocksStatusLocked(cfg).Active {
		t.Fatal("priority toggle failed to stop separate probing")
	}
	cfg.Socks5Priority=nil
	cfg.Enabled=false
	m.smartSocksTick()
	if direct.Load()!=3 {
		t.Fatal("disabled master monitor started a separate probe")
	}
}


func TestSmartSocksConcurrentCyclesShareProbe(t *testing.T) {
	cfg := defaultSmartHealth()
	cfg.Enabled = true
	var hits atomic.Int32
	entered, release := make(chan struct{}), make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			close(entered)
		}
		<-release
		w.Write([]byte(`{"delay":30}`))
	}))
	defer srv.Close()
	plan := &smartPlan{Socks5:[]smartGroup{{"LaLune","https://example.invalid",1000,map[string]bool{"LaLune":true}}}}
	m := &CoreManager{state:State{SmartHealth:&cfg},cmd:&exec.Cmd{},started:time.Now(),smartHealth:smartRuntime{applied:plan}}
	ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	results:=make(chan smartScanResult,2)
	wg.Add(1)
	go func(){defer wg.Done();results<-m.smartSocksScan(ctx,plan,srv.Listener.Addr().String(),"")}()
	select{
	case <-entered:
	case <-ctx.Done():
		close(release)
		t.Fatal("priority probe never started")
	}
	wg.Add(1)
	go func(){defer wg.Done();results<-m.smartSocksScan(ctx,plan,srv.Listener.Addr().String(),"")}()
	close(release)
	wg.Wait()
	for i:=0;i<2;i++{
		if r:=<-results; !r.Healthy["LaLune"] || !r.Known {
			t.Fatalf("missing shared result: %+v",r)
		}
	}
	if hits.Load()!=1{t.Fatalf("concurrent probes duplicated: %d",hits.Load())}
}
