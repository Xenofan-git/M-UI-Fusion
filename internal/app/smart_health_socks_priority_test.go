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
	cfg.Enabled = true
	for _, invalid := range []int{0, 4, 3601} {
		bad := cfg
		bad.Socks5Intervals = map[string]int{"LaLune":invalid}
		if validateSmartHealth(bad) == nil {
			t.Fatalf("accepted invalid interval %d", invalid)
		}
	}
	var primary, secondary, unconfigured, groups atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/proxies/LaLune/delay": primary.Add(1)
		case "/proxies/Second/delay": secondary.Add(1)
		case "/proxies/Unconfigured/delay": unconfigured.Add(1)
		default: groups.Add(1)
		}
		w.Write([]byte(`{"delay":42}`))
	}))
	defer srv.Close()
	member := func(n string)smartGroup{return smartGroup{n,"https://example.invalid",1000,map[string]bool{n:true}}}
	plan := &smartPlan{
		Groups: []smartGroup{{"G","https://example.invalid",1000,map[string]bool{"LaLune":true,"Second":true,"Unconfigured":true}}},
		Socks5: []smartGroup{member("LaLune"),member("Second"),member("Unconfigured")},
	}
	normalNext := time.Now().Add(3*time.Minute)
	m := &CoreManager{state:State{SmartHealth:&cfg},cmd:&exec.Cmd{},started:time.Now(),smartHealth:smartRuntime{applied:plan,status:smartStatus{Mode:"normal",Next:normalNext}}}
	m.watchdog.controller = srv.Listener.Addr().String()
	ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second)
	defer cancel()
	m.smartSocksTick()
	m.smartSocksScan(ctx,plan,srv.Listener.Addr().String(),"")
	if primary.Load()+secondary.Load()+unconfigured.Load()+groups.Load()!=0 {
		t.Fatal("Unconfigured SOCKS5 must keep the ordinary schedule")
	}
	cfg.Socks5Intervals=map[string]int{"LaLune":12,"Second":45}
	m.smartSocksTick()
	result:=m.smartSocksScan(ctx,plan,srv.Listener.Addr().String(),"")
	if primary.Load()!=1 || secondary.Load()!=1 || unconfigured.Load()!=0 || groups.Load()!=0 || len(result.Healthy)!=2 {
		t.Fatalf("Wrong probes: primary=%d secondary=%d unconfigured=%d groups=%d",primary.Load(),secondary.Load(),unconfigured.Load(),groups.Load())
	}
	status:=m.smartSocksStatusLocked(cfg)
	if !status.Active || status.Total!=2 || len(status.Nodes)!=2 || status.Nodes[0].Interval!=12 || status.Nodes[1].Interval!=45 {
		t.Fatalf("Wrong individual schedule: %+v",status)
	}
	m.smartHealth.socks.entries["LaLune"].next=time.Now().Add(-time.Second)
	m.smartSocksTick()
	m.smartSocksScan(ctx,plan,srv.Listener.Addr().String(),"")
	if primary.Load()!=2 || secondary.Load()!=1 || unconfigured.Load()!=0 || groups.Load()!=0 || !m.smartHealth.status.Next.Equal(normalNext) {
		t.Fatal("Individual timer changed another node or full-group schedule")
	}
	cfg.Socks5Intervals["LaLune"]=20
	m.smartSocksTick()
	if m.smartHealth.socks.entries["LaLune"].seconds!=20 || m.smartHealth.socks.entries["Second"].seconds!=45 {
		t.Fatal("Individual interval change was not isolated")
	}
	delete(cfg.Socks5Intervals,"LaLune")
	m.smartSocksTick()
	if m.smartHealth.socks.entries["LaLune"]!=nil {
		t.Fatal("Removing override did not restore ordinary scheduling")
	}
	disabled:=false
	cfg.Socks5Priority=&disabled
	m.smartSocksTick()
	if m.smartSocksStatusLocked(cfg).Active || len(m.smartHealth.socks.entries)!=0 {
		t.Fatal("Priority toggle did not stop separate probing")
	}
}

func TestSmartSocksExplicitStandaloneSelection(t *testing.T) {
	cfg:=defaultSmartHealth()
	plan:=&smartPlan{AvailableSocks5:[]smartGroup{{"Standalone","https://example.invalid",1000,map[string]bool{"Standalone":true}}}}
	if len(smartPriorityTargets(cfg,plan))!=0 { t.Fatal("Unselected standalone probed") }
	cfg.Socks5Intervals=map[string]int{"Standalone":15,"Foreign nonexistent":9}
	targets:=smartPriorityTargets(cfg,plan)
	if len(targets)!=1||targets[0].Name!="Standalone" { t.Fatalf("Invalid standalone targets: %+v",targets) }
}

func TestSmartSocksConcurrentCyclesShareProbe(t *testing.T) {
	cfg := defaultSmartHealth()
	cfg.Enabled = true
	cfg.Socks5Intervals = map[string]int{"LaLune":15}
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


func TestSmartSocksSlowNodeDoesNotBlockAnotherTimer(t *testing.T) {
	cfg:=defaultSmartHealth()
	cfg.Enabled=true
	cfg.Socks5Intervals=map[string]int{"Slow":5,"Fast":15}
	slow,fast,release:=make(chan struct{}),make(chan struct{}),make(chan struct{})
	srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		if r.URL.Path=="/proxies/Slow/delay" { close(slow); <-release } else { close(fast) }
		w.Write([]byte(`{"delay":12}`))
	}))
	defer srv.Close()
	member:=func(n string)smartGroup{return smartGroup{n,"https://example.invalid",1000,map[string]bool{n:true}}}
	plan:=&smartPlan{Socks5:[]smartGroup{member("Slow"),member("Fast")}}
	m:=&CoreManager{state:State{SmartHealth:&cfg},cmd:&exec.Cmd{},started:time.Now(),smartHealth:smartRuntime{applied:plan}}
	m.watchdog.controller=srv.Listener.Addr().String()
	m.smartSocksTick()
	select { case <-slow: case <-time.After(2*time.Second): close(release);t.Fatal("Slow check not started") }
	select { case <-fast: case <-time.After(2*time.Second): close(release);t.Fatal("Fast check blocked by slow member") }
	close(release)
	ctx,cancel:=context.WithTimeout(context.Background(),4*time.Second)
	defer cancel()
	if r:=m.smartSocksScan(ctx,plan,srv.Listener.Addr().String(),"");len(r.Healthy)!=2 {
		t.Fatalf("Missing independent results: %+v",r)
	}
}
