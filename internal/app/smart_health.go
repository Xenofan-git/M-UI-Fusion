package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

const smartHealthMarker = "# m-ui: smart-health-schedule-v1"
const (
	smartStartupGrace = 30 * time.Second
	smartStartupRetry = 3 * time.Second
)

type SmartHealthSettings struct {
	Enabled         bool           `json:"enabled"`
	NormalSeconds   int            `json:"normalSeconds"`
	DegradedSeconds int            `json:"degradedSeconds"`
	OfflineSeconds  int            `json:"offlineSeconds"`
	Services        []string       `json:"services"`
	Catalog         []smartService `json:"catalog,omitempty"`
	Socks5Priority  *bool          `json:"socks5Priority"`
	Socks5Intervals map[string]int `json:"socks5Intervals,omitempty"`
}
type smartService struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Protocol string `json:"protocol"`
	Host     string `json:"host"`
	TLSName  string `json:"tlsName,omitempty"`
}

var smartServices = []smartService{
	{"yandex-doh", "Яндекс DNS", "DoH", "common.dot.dns.yandex.net", ""},
	{"yandex-dot", "Яндекс DNS", "DoT", "common.dot.dns.yandex.net", ""},
	{"yandex", "Яндекс", "HTTPS", "ya.ru", ""},
	{"vk", "ВКонтакте", "HTTPS", "vk.com", ""},
	{"mail", "Mail.ru", "HTTPS", "mail.ru", ""},
	{"ozon", "Ozon", "HTTPS", "ozon.ru", ""},
	{"wildberries", "Wildberries", "HTTPS", "wildberries.ru", ""},
	{"avito", "Авито", "HTTPS", "avito.ru", ""},
	{"gosuslugi", "Госуслуги", "HTTPS", "gosuslugi.ru", ""},
	{"mts", "МТС", "HTTPS", "mts.ru", ""},
	{"beeline", "Билайн", "HTTPS", "beeline.ru", ""},
}

func defaultSmartHealth() SmartHealthSettings {
	priority := true
	return SmartHealthSettings{Socks5Priority: &priority, Enabled: false, NormalSeconds: 180, DegradedSeconds: 60, OfflineSeconds: 10, Services: []string{"yandex-doh", "yandex-dot", "yandex", "vk", "mail", "ozon"}}
}
func effectiveSmartHealth(s State) SmartHealthSettings {
	if s.SmartHealth == nil {
		return defaultSmartHealth()
	}
	result := *s.SmartHealth
	priority := smartPriorityEnabled(result)
	result.Socks5Priority = &priority
	result.Socks5Intervals = maps.Clone(result.Socks5Intervals)
	result.Services = slices.Clone(result.Services)
	result.Catalog = slices.Clone(result.Catalog)
	return result
}

// An absent value in older state files means enabled; explicit false is preserved.
func smartPriorityEnabled(s SmartHealthSettings) bool {
	return s.Socks5Priority == nil || *s.Socks5Priority
}

// Monitored group members use their group URL. Explicit overrides also
// opt otherwise standalone configured SOCKS5 outbounds into priority checks.
func smartPriorityTargets(cfg SmartHealthSettings, plan *smartPlan) []smartGroup {
	if plan == nil { return nil }
	var result []smartGroup
	seen := make(map[string]bool)
	for _, group := range plan.Socks5 {
		if _, selected := cfg.Socks5Intervals[group.Name]; selected && !seen[group.Name] {
			result = append(result,group)
			seen[group.Name] = true
		}
	}
	for _, group := range plan.AvailableSocks5 {
		if _, selected := cfg.Socks5Intervals[group.Name]; selected && !seen[group.Name] {
			result = append(result,group)
			seen[group.Name] = true
		}
	}
	return result
}

func smartSocksSecondsFor(s SmartHealthSettings, name string) int {
	return s.Socks5Intervals[name]
}

func (s SmartHealthSettings) catalog() []smartService {
	if s.Catalog == nil {
		return slices.Clone(smartServices)
	}
	return slices.Clone(s.Catalog)
}

var smartServiceID = regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")
var smartHostLabel = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")

func smartValidHost(host string) bool {
	if len(host) > 253 || net.ParseIP(host) != nil || strings.ToLower(host) != host {
		return false
	}
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		if !smartHostLabel.MatchString(label) {
			return false
		}
	}
	last := labels[len(labels)-1]
	if len(last) < 2 || !strings.ContainsAny(last, "abcdefghijklmnopqrstuvwxyz") {
		return false
	}
	for _, suffix := range []string{"local", "localhost", "internal", "lan", "home", "test", "invalid", "example", "onion"} {
		if last == suffix {
			return false
		}
	}
	return true
}
func smartValidEndpoint(host string) bool {
	if ip, err := netip.ParseAddr(host); err == nil {
		return smartPublicV4(ip)
	}
	return smartValidHost(host)
}
func (s smartService) tlsName() string {
	if s.TLSName != "" {
		return s.TLSName
	}
	return s.Host
}
func smartValidServiceEndpoint(s smartService) bool {
	if !smartValidEndpoint(s.Host) {
		return false
	}
	if s.Protocol == "Do53" {
		return s.TLSName == ""
	}
	if s.TLSName != "" && !smartValidHost(s.TLSName) {
		return false
	}
	if ip, err := netip.ParseAddr(s.Host); err == nil && ip.Is4() {
		return s.TLSName != ""
	}
	return true
}
func validateSmartHealth(s SmartHealthSettings) error {
	if len(s.Socks5Intervals) > 2000 {
		return fmt.Errorf("Слишком много индивидуальных интервалов SOCKS5")
	}
	for name, interval := range s.Socks5Intervals {
		if strings.TrimSpace(name) == "" || len(name) > 512 || interval < 5 || interval > 3600 {
			return fmt.Errorf("Некорректный индивидуальный интервал SOCKS5 (5–3600 сек.)")
		}
	}
	if s.NormalSeconds < 30 || s.NormalSeconds > 3600 || s.DegradedSeconds < 10 || s.DegradedSeconds > s.NormalSeconds || s.OfflineSeconds < 5 || s.OfflineSeconds > s.DegradedSeconds {
		return fmt.Errorf("Интервалы: штатный 30–3600 сек., ускоренный 10–штатный, аварийный 5–ускоренный")
	}
	if len(s.Services) == 0 {
		return fmt.Errorf("Выберите хотя бы один контрольный сервис")
	}
	catalog := s.catalog()
	if len(catalog) < 1 || len(catalog) > 32 {
		return fmt.Errorf("Каталог должен содержать от 1 до 32 сервисов")
	}
	ids := map[string]bool{}
	endpoints := map[string]bool{}
	for _, service := range catalog {
		key := service.Protocol + " " + service.Host + " " + service.tlsName()
		if !smartServiceID.MatchString(service.ID) || ids[service.ID] || endpoints[key] || strings.TrimSpace(service.Name) == "" || len([]rune(service.Name)) > 80 || strings.ContainsAny(service.Name, "\r\n\t") || !slices.Contains([]string{"HTTPS", "DoH", "DoT", "Do53"}, service.Protocol) || !smartValidServiceEndpoint(service) {
			return fmt.Errorf("Некорректный или повторный контрольный сервис")
		}
		ids[service.ID] = true
		endpoints[key] = true
	}
	seen := map[string]bool{}
	for _, id := range s.Services {
		if seen[id] || !ids[id] {
			return fmt.Errorf("Неизвестный или повторный контрольный сервис")
		}
		seen[id] = true
	}
	return nil
}

type smartGroup struct {
	Name, URL string
	Timeout   int
	Members   map[string]bool
}
type smartPlan struct {
	Groups []smartGroup
	Socks5 []smartGroup
	AvailableSocks5 []smartGroup
}

// Extract unique SOCKS5 members from monitored groups. Reuse the same URL
// and timeout as their first group, without changing regular group checks.
func smartSocksPlan(proxies []map[string]any, groups []smartGroup) []smartGroup {
	socks := map[string]bool{}
	for _, p := range proxies {
		if name, ok := p["name"].(string); ok && name != "" && strings.EqualFold(fmt.Sprint(p["type"]), "socks5") {
			socks[name] = true
		}
	}
	var result []smartGroup
	seen := map[string]bool{}
	for _, g := range groups {
		names := make([]string, 0, len(g.Members))
		for name := range g.Members {
			if socks[name] && !seen[name] {
				names = append(names, name)
			}
		}
		slices.Sort(names)
		for _, name := range names {
			result = append(result, smartGroup{name, g.URL, g.Timeout, map[string]bool{name: true}})
			seen[name] = true
		}
	}
	return result
}

func smartGroupMembers(g map[string]any) []string {
	switch values := g["proxies"].(type) {
	case []string:
		return values
	case []any:
		result := []string{}
		for _, v := range values {
			if name, ok := v.(string); ok {
				result = append(result, name)
			}
		}
		return result
	}
	return nil
}
func smartGroupPlan(proxies, groups []map[string]any) ([]smartGroup, []int) {
	actual := map[string]bool{}
	for _, p := range proxies {
		name, _ := p["name"].(string)
		kind, _ := p["type"].(string)
		if name != "" && kind != "" && !slices.Contains([]string{"direct", "reject", "reject-drop", "pass", "dns", "compatible"}, strings.ToLower(kind)) {
			actual[name] = true
		}
	}
	// Nested members carry their own availability and may return delays
	// under group names, not leaf names. Keep the native periodic check on
	// mixed groups so adaptive leaf probing never suppresses failover.
	groupNames := map[string]bool{}
	for _, g := range groups {
		if name, _ := g["name"].(string); name != "" {
			groupNames[name] = true
		}
	}
	plan := []smartGroup{}
	indexes := []int{}
	for i, g := range groups {
		kind, _ := g["type"].(string)
		if !slices.Contains([]string{"url-test", "fallback", "load-balance", "select"}, kind) {
			continue
		}
		testURL, _ := g["url"].(string)
		if kind == "select" && testURL == "" {
			continue
		}
		// Complex provider or nested-group-only configurations stay native.
		if _, exists := g["use"]; exists {
			continue
		}
		if g["include-all"] == true || g["include-all-proxies"] == true || g["include-all-providers"] == true {
			continue
		}
		// The group API does not expose all native expected-status options.
		// Do not take over nondefault expected-status rules.
		if v, ok := g["expected-status"]; ok && fmt.Sprint(v) != "*" && fmt.Sprint(v) != "" {
			continue
		}
		name, _ := g["name"].(string)
		members := map[string]bool{}
		hasNested := false
		for _, n := range smartGroupMembers(g) {
			hasNested = hasNested || groupNames[n]
			if actual[n] {
				members[n] = true
			}
		}
		if name == "" || len(members) == 0 {
			continue
		}
		timeout := 8000
		if v, err := strconv.Atoi(fmt.Sprint(g["timeout"])); err == nil && v > 0 && v <= 30000 {
			timeout = v
		}
		plan = append(plan, smartGroup{name, valueOr(testURL, defaultMihomoTestURL), timeout, members})
		if !hasNested {
			indexes = append(indexes, i)
		}
	}
	return plan, indexes
}

// Change only generated group maps, never the persisted Native maps or intervals.
func applySmartHealthSchedule(proxies, groups []map[string]any) []map[string]any {
	_, indexes := smartGroupPlan(proxies, groups)
	result := slices.Clone(groups)
	for _, i := range indexes {
		g := maps.Clone(result[i])
		g["interval"] = 0
		result[i] = g
	}
	return result
}
func smartPlanFromConfig(config []byte) *smartPlan {
	if !strings.Contains(string(config), "\n"+smartHealthMarker+"\n") {
		return nil
	}
	var cfg struct {
		Proxies []map[string]any `yaml:"proxies"`
		Groups  []map[string]any `yaml:"proxy-groups"`
	}
	if yaml.Unmarshal(config, &cfg) != nil {
		return nil
	}
	groups, indexes := smartGroupPlan(cfg.Proxies, cfg.Groups)
	for _, i := range indexes {
		if fmt.Sprint(cfg.Groups[i]["interval"]) != "0" {
			return nil
		}
	}
	var available []smartGroup
	seen := map[string]bool{}
	for _, p := range cfg.Proxies {
		name, _ := p["name"].(string)
		if name != "" && !seen[name] && strings.EqualFold(fmt.Sprint(p["type"]), "socks5") {
			available = append(available, smartGroup{name, defaultMihomoTestURL, 8000, map[string]bool{name:true}})
			seen[name] = true
		}
	}
	return &smartPlan{Groups: groups, Socks5: smartSocksPlan(cfg.Proxies, groups), AvailableSocks5: available}
}

type smartServiceResult struct {
	ID           string `json:"id"`
	OK           bool   `json:"ok"`
	Milliseconds int64  `json:"milliseconds"`
}
type smartEvent struct {
	At   time.Time `json:"at"`
	Mode string    `json:"mode"`
}
// The separate priority schedule shares the last direct result with a full
// cycle. The same SOCKS5 batch never runs concurrently with itself.
type smartSocksNodeStatus struct {
	Name     string    `json:"name"`
	Interval int       `json:"interval"`
	Running  bool      `json:"running"`
	Last     time.Time `json:"last"`
	Next     time.Time `json:"next"`
	Healthy  bool      `json:"healthy"`
	Known    bool      `json:"known"`
}
type smartSocksStatus struct {
	Active  bool                   `json:"active"`
	Running bool                   `json:"running"`
	Last    time.Time              `json:"last"`
	Next    time.Time              `json:"next"`
	Healthy int                    `json:"healthy"`
	Total   int                    `json:"total"`
	Known   bool                   `json:"known"`
	Nodes   []smartSocksNodeStatus `json:"nodes"`
}
type smartSocksEntry struct {
	seconds int
	begin, last, next time.Time
	healthy, known bool
}
type smartSocksFlight struct {
	entry *smartSocksEntry
	done chan struct{}
	cancel context.CancelFunc
}
type smartSocksRuntime struct {
	plan *smartPlan
	started time.Time
	entries map[string]*smartSocksEntry
	flights map[string]*smartSocksFlight
}
func (s *smartSocksRuntime) reset(plan *smartPlan, started time.Time) {
	for _, flight := range s.flights {
		flight.cancel()
	}
	s.plan, s.started = plan, started
	s.entries = make(map[string]*smartSocksEntry)
	if s.flights == nil {
		s.flights = make(map[string]*smartSocksFlight)
	}
	// Keep cancelled in-flight requests counted until their owners finish.
}

func (s *smartSocksRuntime) reconcile(cfg SmartHealthSettings, plan *smartPlan, started time.Time) {
	if s.plan != plan || s.started != started || s.entries == nil {
		s.reset(plan, started)
	}
	targets := smartPriorityTargets(cfg, plan)
	seen := make(map[string]bool,len(targets))
	for _, g := range targets {
		seen[g.Name] = true
		seconds := smartSocksSecondsFor(cfg, g.Name)
		entry := s.entries[g.Name]
		if entry == nil {
			s.entries[g.Name] = &smartSocksEntry{seconds: seconds}
		} else if entry.seconds != seconds {
			entry.seconds = seconds
			if !entry.begin.IsZero() {
				entry.next = entry.begin.Add(time.Duration(seconds)*time.Second)
			}
		}
	}
	for name := range s.entries {
		if !seen[name] {
			if flight := s.flights[name]; flight != nil { flight.cancel() }
			delete(s.entries,name)
		}
	}
}

type smartStatus struct {
	Mode     string               `json:"mode"`
	Applied  bool                 `json:"applied"`
	Pending  bool                 `json:"pending"`
	Running  bool                 `json:"running"`
	Healthy  int                  `json:"healthy"`
	Groups   int                  `json:"groups"`
	Last     time.Time            `json:"last"`
	Next     time.Time            `json:"next"`
	Controls []smartServiceResult `json:"controls"`
	Events   []smartEvent         `json:"events"`
	Socks5 smartSocksStatus `json:"socks5"`
}
type smartRuntime struct {
	applied         *smartPlan
	settings        SmartHealthSettings
	lastPlan        *smartPlan
	lastCoreRunning bool
	startupDeadline time.Time
	status          smartStatus
	socks           smartSocksRuntime
}

func smartGeneralSettingsEqual(a, b SmartHealthSettings) bool {
	return a.Enabled == b.Enabled && a.NormalSeconds == b.NormalSeconds && a.DegradedSeconds == b.DegradedSeconds && a.OfflineSeconds == b.OfflineSeconds && slices.Equal(a.Services, b.Services) && slices.Equal(a.catalog(), b.catalog())
}

func smartSettingsEqual(a, b SmartHealthSettings) bool {
	return smartGeneralSettingsEqual(a, b) && smartPriorityEnabled(a) == smartPriorityEnabled(b) && maps.Equal(a.Socks5Intervals, b.Socks5Intervals)
}
func (m *CoreManager) smartModeLocked(mode string) {
	s := &m.smartHealth.status
	if s.Mode == mode {
		return
	}
	s.Mode = mode
	s.Events = append(s.Events, smartEvent{time.Now(), mode})
	if len(s.Events) > 100 {
		s.Events = s.Events[len(s.Events)-100:]
	}
	m.addLogLocked("Smart Health Monitor: " + mode)
	m.diagnosticLocked("health_mode", diagnosticHealthFrom(*s, nil))
}
func (m *CoreManager) smartStatusLocked() smartStatus {
	s := m.smartHealth.status
	cfg := effectiveSmartHealth(m.state)
	s.Applied = m.smartHealth.applied != nil && m.runningLocked()
	s.Pending = m.runningLocked() && (cfg.Enabled != s.Applied)
	if s.Pending {
		s.Mode = "pending"
	} else if !cfg.Enabled {
		s.Mode = "disabled"
	} else if !m.runningLocked() {
		s.Mode = "core_unavailable"
	} else if s.Mode == "" {
		s.Mode = "starting"
	}
	if !cfg.Enabled || s.Pending {
		s.Running = false
	}
	s.Socks5 = m.smartSocksStatusLocked(cfg)
	s.Controls = slices.Clone(s.Controls)
	s.Events = slices.Clone(s.Events)
	return s
}
func (a *App) handleSmartHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	m := a.manager
	if r.Method == http.MethodPut {
		var input SmartHealthSettings
		if decodeJSON(r, &input) != nil {
			writeJSON(w, 400, apiResponse{Message: "Некорректные настройки"})
			return
		}
		m.mu.Lock()
		if input.Catalog == nil {
			input.Catalog = slices.Clone(effectiveSmartHealth(m.state).Catalog)
		}
		if input.Socks5Priority == nil {
			input.Socks5Priority = effectiveSmartHealth(m.state).Socks5Priority
		}
		if input.Socks5Intervals == nil {
			input.Socks5Intervals = maps.Clone(effectiveSmartHealth(m.state).Socks5Intervals)
		}
		if err := validateSmartHealth(input); err != nil {
			m.mu.Unlock()
			writeJSON(w, 400, apiResponse{Message: err.Error()})
			return
		}
		old := m.state.SmartHealth
		m.state.SmartHealth = &input
		err := m.saveLocked()
		if err != nil {
			m.state.SmartHealth = old
		} else if m.smartSocksActiveLocked(input,m.smartHealth.applied) {
			m.smartHealth.socks.reconcile(input,m.smartHealth.applied,m.started)
		} else {
			m.smartHealth.socks.reset(nil,time.Time{})
		}
		m.mu.Unlock()
		if err != nil {
			writeJSON(w, 500, apiResponse{Message: "Не удалось сохранить настройки"})
			return
		}
	} else if r.Method != http.MethodGet {
		writeJSON(w, 405, apiResponse{Message: "method not allowed"})
		return
	}
	m.mu.Lock()
	settings, status := effectiveSmartHealth(m.state), m.smartStatusLocked()
	outbounds := smartSocksOutbounds(m.state, settings, m.smartHealth.applied)
	m.mu.Unlock()
	writeJSON(w, 200, apiResponse{OK: true, Data: map[string]any{"settings": settings, "status": status, "catalog": settings.catalog(), "socks5Outbounds": outbounds}})
}
func smartLocalController(address string) (string, error) {
	host, port := hostPortFromAddress(address)
	if port == 0 {
		return "", fmt.Errorf("invalid port")
	}
	switch host {
	case "", "0.0.0.0", "localhost":
		host = "127.0.0.1"
	case "::":
		host = "::1"
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return "", fmt.Errorf("not local")
	}
	return net.JoinHostPort(host, strconv.Itoa(port)), nil
}

type smartScanResult struct {
	Healthy map[string]bool
	Known   bool
}

func smartProbeGroup(ctx context.Context, address, secret string, g smartGroup, singleProxy ...bool) (map[string]bool, bool) {
	local, err := smartLocalController(address)
	if err != nil {
		return nil, false
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(g.Timeout)*time.Millisecond+3*time.Second)
	defer cancel()
	params := url.Values{"url": {g.URL}, "timeout": {strconv.Itoa(g.Timeout)}}
	route := "/group/"
	direct := len(singleProxy) > 0 && singleProxy[0]
	if direct {
		route = "/proxies/"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+local+route+url.PathEscape(g.Name)+"/delay?"+params.Encode(), nil)
	if err != nil {
		return nil, false
	}
	if secret != "" {
		req.Header.Set("Authorization", "Bearer "+secret)
	}
	transport := &http.Transport{Proxy: nil, DisableKeepAlives: true}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusGatewayTimeout {
		return nil, true
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false
	}
	delays := map[string]int{}
	if json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&delays) != nil {
		return nil, false
	}
	result := map[string]bool{}
	if direct {
		if delays["delay"] > 0 {
			result[g.Name] = true
		}
		return result, true
	}
	for n, d := range delays {
		if d > 0 && g.Members[n] {
			result[n] = true
		}
	}
	return result, true
}
func smartScanGroups(ctx context.Context, plan *smartPlan, address, secret string, singleProxy ...bool) smartScanResult {
	result := smartScanResult{Healthy: map[string]bool{}, Known: true}
	if plan == nil {
		result.Known = false
		return result
	}
	groups := plan.Groups
	direct := len(singleProxy) > 0 && singleProxy[0]
	if direct {
		groups = plan.Socks5
		if len(groups) == 0 {
			return result
		}
		jobs := make(chan smartGroup)
		var mu sync.Mutex
		var wg sync.WaitGroup
		for i := 0; i < min(10, len(groups)); i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for group := range jobs {
					healthy, known := smartProbeGroup(ctx, address, secret, group, true)
					mu.Lock()
					for n := range healthy {
						result.Healthy[n] = true
					}
					result.Known = result.Known && known
					mu.Unlock()
				}
			}()
		}
	send:
		for _, group := range groups {
			select {
			case jobs <- group:
			case <-ctx.Done():
				mu.Lock()
				result.Known = false
				mu.Unlock()
				break send
			}
		}
		close(jobs)
		wg.Wait()
		return result
	}
	if len(groups) == 0 {
		result.Known = false
		return result
	}
	// One group at a time avoids bursts across overlapping group membership.
	for _, group := range groups {
		if ctx.Err() != nil {
			result.Known = false
			break
		}
		healthy, known := smartProbeGroup(ctx, address, secret, group)
		for n := range healthy {
			result.Healthy[n] = true
		}
		result.Known = result.Known && known
	}
	return result
}
func smartNextMode(healthy int, known, controlOK bool) string {
	if healthy > 0 {
		return "normal"
	}
	if !known {
		return "unknown"
	}
	if controlOK {
		return "degraded"
	}
	return "offline"
}
func smartInterval(cfg SmartHealthSettings, mode string) time.Duration {
	if mode == "starting" {
		return smartStartupRetry
	}
	seconds := cfg.DegradedSeconds
	if mode == "normal" {
		seconds = cfg.NormalSeconds
	}
	if mode == "offline" || mode == "core_unavailable" {
		seconds = cfg.OfflineSeconds
	}
	return time.Duration(seconds) * time.Second
}
func smartCheckControls(ctx context.Context, catalog []smartService, ids []string, firstSuccess bool) []smartServiceResult {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	queue := make(chan smartServiceResult, len(ids))
	count := 0
	for _, id := range ids {
		for _, service := range catalog {
			if service.ID != id {
				continue
			}
			count++
			go func(s smartService) {
				started := time.Now()
				child, release := context.WithTimeout(ctx, 4*time.Second)
				defer release()
				queue <- smartServiceResult{s.ID, smartProbeControl(child, s), time.Since(started).Milliseconds()}
			}(service)
			break
		}
	}
	results := make([]smartServiceResult, 0, count)
	for i := 0; i < count; i++ {
		select {
		case r := <-queue:
			results = append(results, r)
			if firstSuccess && r.OK {
				return results
			}
		case <-ctx.Done():
			return results
		}
	}
	return results
}
func smartAnyControl(results []smartServiceResult) bool {
	return slices.ContainsFunc(results, func(r smartServiceResult) bool { return r.OK })
}
func (m *CoreManager) monitorSmartHealth() {
	go m.monitorSmartSocks()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for range ticker.C {
		m.smartHealthTick()
	}
}
func (m *CoreManager) smartHealthTick() {
	m.mu.Lock()
	cfg := effectiveSmartHealth(m.state)
	r := &m.smartHealth
	plan := r.applied
	cmd := m.cmd
	if !cfg.Enabled || validateSmartHealth(cfg) != nil || (cmd != nil && plan == nil) {
		r.status.Running = false
		r.status.Next = time.Time{}
		r.settings = cfg
		if cmd != nil && cfg.Enabled != (plan != nil) {
			m.smartModeLocked("pending")
		} else if !cfg.Enabled {
			m.smartModeLocked("disabled")
		}
		m.mu.Unlock()
		return
	}
	if !smartGeneralSettingsEqual(r.settings, cfg) || r.lastPlan != plan || r.lastCoreRunning != (cmd != nil) {
		r.settings = cfg
		r.lastPlan = plan
		r.lastCoreRunning = cmd != nil
		r.startupDeadline = time.Time{}
		if cmd != nil {
			r.startupDeadline = m.started.Add(smartStartupGrace)
		}
		r.status.Next = time.Time{}
		r.status.Controls = nil
		r.status.Healthy = 0
		m.smartModeLocked("starting")
	}
	if !r.status.Next.IsZero() && time.Now().Before(r.status.Next) {
		m.mu.Unlock()
		return
	}
	mode := r.status.Mode
	cycleMode := mode
	startupDeadline := r.startupDeadline
	if cycleMode == "starting" && !time.Now().Before(startupDeadline) {
		cycleMode = "unknown"
	}
	address, secret := m.watchdog.controller, m.watchdog.secret
	r.status.Running = true
	m.mu.Unlock()
	started := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	groups := 0
	if plan != nil {
		groups = len(plan.Groups)
	}
	result := smartRunCycle(ctx, cfg, cycleMode, cmd != nil,
		func(ctx context.Context) smartScanResult { return smartScanGroups(ctx, plan, address, secret) },
		func(ctx context.Context, ids []string, first bool) []smartServiceResult {
			return smartCheckControls(ctx, cfg.catalog(), ids, first)
		},
		func(ctx context.Context) bool { return watchdogProbe(ctx, address, secret) == "healthy" },
		func(ctx context.Context) smartScanResult { return m.smartSocksScan(ctx, plan, address, secret) },
	)
	m.mu.Lock()
	defer m.mu.Unlock()
	r.status.Running = false
	if m.cmd != cmd || r.applied != plan || !smartGeneralSettingsEqual(cfg, effectiveSmartHealth(m.state)) {
		r.status.Next = time.Time{}
		return
	}
	// An incomplete initialization scan is not an Internet outage. Bound the
	// grace period even if a slow group request completes after the deadline.
	if result.Mode == "starting" && !time.Now().Before(startupDeadline) {
		result.Mode = "unknown"
	}
	r.status.Healthy = result.Healthy
	r.status.Groups = groups
	r.status.Controls = result.Controls
	r.status.Last = time.Now()
	m.smartModeLocked(result.Mode)
	// Intervals are measured from the start of a completed steady-state cycle.
	// On a state change start the new interval at completion.
	base := started
	if result.Mode != mode {
		base = time.Now()
	}
	r.status.Next = base.Add(smartInterval(cfg, result.Mode))
	if result.Mode == "starting" {
		// Retry from completion, but never extend the startup grace window.
		r.status.Next = time.Now().Add(smartStartupRetry)
		if r.status.Next.After(startupDeadline) {
			r.status.Next = startupDeadline
		}
	}
	if r.status.Next.Before(time.Now()) {
		r.status.Next = time.Now().Add(time.Second)
	}
	duration := time.Since(started).Milliseconds()
	m.diagnosticLocked("health_cycle", diagnosticHealthFrom(r.status, &duration))
}

// Called under m.mu. A disabled or stopped monitor never schedules probes.
func (m *CoreManager) smartSocksActiveLocked(cfg SmartHealthSettings, plan *smartPlan) bool {
	return cfg.Enabled && smartPriorityEnabled(cfg) && m.cmd != nil &&
		plan != nil && plan == m.smartHealth.applied && len(smartPriorityTargets(cfg,plan)) > 0 &&
		validateSmartHealth(cfg) == nil
}

type smartSocksOutbound struct {
	Name string `json:"name"`
	Monitored bool `json:"monitored"`
}
func smartSocksOutbounds(state State, cfg SmartHealthSettings, plan *smartPlan) []smartSocksOutbound {
	names := make(map[string]bool)
	for _, node := range state.Outbounds {
		if node.Kind == "proxy" && strings.EqualFold(node.Type, "socks5") && node.Name != "" {
			names[node.Name] = false
		}
	}
	if plan != nil {
		for _, g := range plan.Socks5 { if _,exists:=names[g.Name]; !exists { names[g.Name]=false } }
		for _, g := range plan.AvailableSocks5 { if _,exists:=names[g.Name]; !exists { names[g.Name]=false } }
		for _, g := range smartPriorityTargets(cfg,plan) {
			names[g.Name] = true
		}
	}
	result := make([]smartSocksOutbound, 0, len(names))
	for name, monitored := range names {
		result = append(result, smartSocksOutbound{name, monitored})
	}
	slices.SortFunc(result, func(a, b smartSocksOutbound) int { return strings.Compare(a.Name, b.Name) })
	return result
}

func (m *CoreManager) smartSocksStatusLocked(cfg SmartHealthSettings) smartSocksStatus {
	plan, r := m.smartHealth.applied, &m.smartHealth.socks
	if !m.smartSocksActiveLocked(cfg, plan) {
		return smartSocksStatus{}
	}
	targets := smartPriorityTargets(cfg,plan)
	status := smartSocksStatus{Active: true, Total: len(targets), Known: true}
	for _, g := range targets {
		node := smartSocksNodeStatus{Name: g.Name, Interval: smartSocksSecondsFor(cfg, g.Name)}
		if r.plan == plan && r.started == m.started {
			if e := r.entries[g.Name]; e != nil {
				node.Last, node.Next, node.Healthy, node.Known = e.last, e.next, e.healthy, e.known
				node.Running = r.flights[g.Name] != nil
			}
		}
		status.Nodes = append(status.Nodes, node)
		status.Running = status.Running || node.Running
		status.Known = status.Known && node.Known
		if node.Healthy {
			status.Healthy++
		}
		if node.Last.After(status.Last) {
			status.Last = node.Last
		}
		if !node.Next.IsZero() && (status.Next.IsZero() || node.Next.Before(status.Next)) {
			status.Next = node.Next
		}
	}
	return status
}

func (m *CoreManager) monitorSmartSocks() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for range ticker.C {
		m.smartSocksTick()
	}
}

func (m *CoreManager) smartSocksTick() {
	m.mu.Lock()
	defer m.mu.Unlock()
	cfg, plan := effectiveSmartHealth(m.state), m.smartHealth.applied
	if !m.smartSocksActiveLocked(cfg, plan) {
		if m.smartHealth.socks.plan != nil {
			m.smartHealth.socks.reset(nil, time.Time{})
		}
		return
	}
	m.smartSocksStartLocked(cfg, plan, m.watchdog.controller, m.watchdog.secret)
}

// Start each due SOCKS5 independently; a slow member cannot block another
// member's timer. Never overlap probes of one name, and cap parallel checks.
func (m *CoreManager) smartSocksStartLocked(cfg SmartHealthSettings, plan *smartPlan, address, secret string) []chan struct{} {
	r := &m.smartHealth.socks
	r.reconcile(cfg, plan, m.started)
	now := time.Now()
	targets := smartPriorityTargets(cfg,plan)
	wait := make([]chan struct{}, 0, len(targets))
	var due []smartGroup
	for _, group := range targets {
		entry := r.entries[group.Name]
		if flight := r.flights[group.Name]; flight != nil {
			if flight.entry == entry { wait = append(wait, flight.done) }
			continue
		}
		if entry.next.IsZero() || !now.Before(entry.next) { due=append(due,group) }
	}
	// Oldest due first so a large collection of fast timers can't starve nodes.
	slices.SortStableFunc(due,func(a,b smartGroup)int{return r.entries[a.Name].next.Compare(r.entries[b.Name].next)})
	for _, group := range due {
		if len(r.flights) >= 10 { break }
		entry := r.entries[group.Name]
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		flight := &smartSocksFlight{entry: entry, done: make(chan struct{}), cancel: cancel}
		entry.begin = now
		r.flights[group.Name] = flight
		wait = append(wait, flight.done)
		go m.smartSocksProbe(ctx, plan, group, entry, flight, address, secret)
	}
	return wait
}

func (m *CoreManager) smartSocksProbe(ctx context.Context, plan *smartPlan, g smartGroup, entry *smartSocksEntry, flight *smartSocksFlight, address, secret string) {
	healthy, known := smartProbeGroup(ctx, address, secret, g, true)
	flight.cancel()
	m.mu.Lock()
	defer m.mu.Unlock()
	r := &m.smartHealth.socks
	if r.flights[g.Name] == flight {
		delete(r.flights, g.Name)
	}
	defer close(flight.done)
	cfg := effectiveSmartHealth(m.state)
	interval,selected := cfg.Socks5Intervals[g.Name]
	if !selected || r.plan != plan || r.started != m.started || r.entries[g.Name] != entry ||
		!m.smartSocksActiveLocked(cfg, plan) {
		return
	}
	wasHealthy := entry.healthy
	entry.healthy, entry.known, entry.last = healthy[g.Name], known, time.Now()
	entry.seconds = interval
	entry.next = entry.begin.Add(time.Duration(entry.seconds)*time.Second)
	if !entry.next.After(entry.last) {
		entry.next = entry.last.Add(time.Second)
	}
	if !wasHealthy && entry.healthy && m.smartHealth.status.Mode == "offline" && !m.smartHealth.status.Running {
		m.smartHealth.status.Next = time.Time{}
	}
}

// General cycles reuse recent distinct leaf results and wait only for the
// currently running priority probes. The independent ticks never call /group.
func (m *CoreManager) smartSocksScan(ctx context.Context, plan *smartPlan, address, secret string) smartScanResult {
	m.mu.Lock()
	cfg := effectiveSmartHealth(m.state)
	if !m.smartSocksActiveLocked(cfg, plan) {
		m.mu.Unlock()
		return smartScanResult{}
	}
	wait := m.smartSocksStartLocked(cfg, plan, address, secret)
	m.mu.Unlock()
	for _, done := range wait {
		select {
		case <-done:
		case <-ctx.Done():
			return smartScanResult{}
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	cfg = effectiveSmartHealth(m.state)
	r := &m.smartHealth.socks
	if !m.smartSocksActiveLocked(cfg, plan) || r.plan != plan || r.started != m.started {
		return smartScanResult{}
	}
	result := smartScanResult{Healthy:make(map[string]bool), Known:true}
	for _, g := range smartPriorityTargets(cfg,plan) {
		e := r.entries[g.Name]
		if e == nil {
			result.Known = false
			continue
		}
		result.Known = result.Known && e.known
		if e.healthy {
			result.Healthy[g.Name] = true
		}
	}
	return result
}

type smartCycleResult struct {
	Mode     string
	Healthy  int
	Controls []smartServiceResult
}

func smartRunCycle(ctx context.Context, cfg SmartHealthSettings, mode string, running bool,
	scan func(context.Context) smartScanResult,
	controls func(context.Context, []string, bool) []smartServiceResult,
	apiHealthy func(context.Context) bool,
	priority ...func(context.Context) smartScanResult,
) smartCycleResult {
	if !running {
		return smartCycleResult{Mode: "core_unavailable", Controls: controls(ctx, cfg.Services, false)}
	}
	result := smartCycleResult{}
	var first smartScanResult
	if smartPriorityEnabled(cfg) && len(priority) > 0 && priority[0] != nil {
		first = priority[0](ctx)
	}
	// A recovering priority SOCKS5 warrants a full scan even if direct controls
	// are still unavailable; failing priority nodes do not suppress controls.
	if mode == "offline" && len(first.Healthy) == 0 {
		result.Controls = controls(ctx, cfg.Services, true)
		if !smartAnyControl(result.Controls) {
			result.Mode = "offline"
			return result
		}
		// First valid reply resumes scanning immediately; outstanding controls
		// are cancelled and not falsely marked failed.
	}
	measured := scan(ctx)
	if measured.Healthy == nil {
		measured.Healthy = map[string]bool{}
	}
	for name := range first.Healthy {
		measured.Healthy[name] = true
	}
	result.Healthy = len(measured.Healthy)
	if result.Healthy > 0 {
		result.Mode = "normal"
		result.Controls = nil
		return result
	}
	known := measured.Known && apiHealthy(ctx)
	if mode == "starting" && !known {
		// The controller can answer /version before its proxy groups exist.
		// Avoid falsely reporting WAN failure and avoid unrelated control traffic.
		result.Mode = "starting"
		return result
	}
	if result.Controls == nil {
		result.Controls = controls(ctx, cfg.Services, false)
	}
	result.Mode = smartNextMode(0, known, smartAnyControl(result.Controls))
	return result
}
