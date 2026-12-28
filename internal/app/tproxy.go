package app

import (
	"fmt"
 "crypto/sha256"
 "bytes"
 "encoding/json"
 "maps"
 "net/url"
 "reflect"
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
const tproxyCurrentWAN = "@MUI-TPROXY-CURRENT-WAN"

type TProxySettings struct {
	Enabled   bool     `json:"enabled"`
	Interface string   `json:"interface"`
	Subnet    string   `json:"subnet"`
	Clients   []string `json:"clients"` // optional MAC address allowlist; empty means all
	OneArm bool `json:"oneArm,omitempty"` // explicit opt-in: shared LAN and uplink
	Gateway string `json:"gateway,omitempty"` // private next-hop, excluded from client scope
	Outbound string `json:"outbound,omitempty"` // optional dedicated proxy/group for this listener
	IndividualRoutes []TProxyIndividualRoute `json:"individualRoutes,omitempty"`
 WANOptions []TProxyWANOption `json:"wanOptions,omitempty"` // explicit interface-mode to outbound associations
}

// A WAN option is an explicit operator-provisioned association, not an
// assumption that arbitrary outbound names reveal the physical interface.
type TProxyWANOption struct {
 Interface string `json:"interface"`
 Mode string `json:"mode"` // manual or auto-primary
 Outbound string `json:"outbound"`
 RuleTargets map[string]string `json:"ruleTargets,omitempty"`
 LocalClientRoutes bool `json:"localClientRoutes,omitempty"` // manual WAN handles local M-UI policy
}

type TProxyIndividualRoute struct {
 MAC string `json:"mac"`
 Name string `json:"name,omitempty"`
 Outbound string `json:"outbound"`
}
type tproxyNetwork struct {
	Interface string `json:"interface"`
	Subnet    string `json:"subnet"`
	Address   string `json:"address"`
	Gateway string `json:"gateway,omitempty"`
}

type tproxyClient struct {
	IP  string `json:"ip"`
	MAC string `json:"mac"`
}

type tproxyView struct {
	Config          TProxySettings  `json:"config"`
	Networks        []tproxyNetwork `json:"networks"`
	OneArmNetworks []tproxyNetwork `json:"oneArmNetworks"`
	Outbounds []string `json:"outbounds"`
 ClientOutbounds []string `json:"clientOutbounds"`
 ClientGroups []string `json:"clientGroups"`
 ClientProxies []string `json:"clientProxies"`
	Clients         []tproxyClient  `json:"clients"`
	ClientInterface string          `json:"clientInterface"`
	Supported       bool            `json:"supported"`
	Active          bool            `json:"active"`
	Port            int             `json:"port"`
	Reason          string          `json:"reason,omitempty"`
 CurrentWAN tproxyWANStatus `json:"currentWAN"`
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

func cloneTProxyWANOptions(options []TProxyWANOption) []TProxyWANOption {
 result:=slices.Clone(options)
 for i:=range result {result[i].RuleTargets=maps.Clone(result[i].RuleTargets)}
 return result
}
func normalizeTProxySettings(c TProxySettings) (TProxySettings, error) {
	c.Outbound = strings.TrimSpace(c.Outbound)
	if len(c.Outbound)>128 || strings.ContainsAny(c.Outbound, ",\r\n") {
		return c, fmt.Errorf("invalid TProxy outbound name")
	}
	if len(c.WANOptions) > 32 {
  return c, fmt.Errorf("too many TProxy WAN options")
 }
 c.WANOptions=cloneTProxyWANOptions(c.WANOptions)
 seenModes,seenTargets:=map[string]bool{},map[string]bool{}
 selected:=false
 for i:=range c.WANOptions {
  o:=&c.WANOptions[i]
  o.Interface=strings.TrimSpace(o.Interface);o.Mode=strings.TrimSpace(o.Mode);o.Outbound=strings.TrimSpace(o.Outbound)
  if !validTProxyInterface(o.Interface) || (o.Mode!="manual" && o.Mode!="auto-primary") {
   return c,fmt.Errorf("invalid TProxy WAN option interface or mode")
  }
  if o.Mode!="manual" && o.LocalClientRoutes{return c,fmt.Errorf("local client routes can only be enabled on a manual WAN option")}
  if o.Outbound=="" || len(o.Outbound)>128 || strings.ContainsAny(o.Outbound,",\r\n") {
   return c,fmt.Errorf("invalid TProxy WAN option outbound")
  }
  for k,v:=range o.RuleTargets {
   if k=="" || v=="" || len(k)>128 || len(v)>128 || strings.TrimSpace(k)!=k || strings.TrimSpace(v)!=v || strings.ContainsAny(k+v,",\r\n") {return c,fmt.Errorf("invalid TProxy WAN rule target")}
  }
  if len(o.RuleTargets)>64{return c,fmt.Errorf("too many TProxy WAN rule targets")}
  key:=o.Interface+":"+o.Mode
  if seenModes[key] || seenTargets[o.Outbound] { return c,fmt.Errorf("duplicate TProxy WAN option") }
  seenModes[key],seenTargets[o.Outbound]=true,true
  selected=selected||o.Outbound==c.Outbound
 }
 if c.Enabled && len(c.WANOptions)>0 && !selected { return c,fmt.Errorf("select a configured TProxy WAN mode") }
 if !c.OneArm { c.Gateway = "" }
	if !c.Enabled {
		// Preserve the previous selection for convenient later activation.
		if c.Interface == "" && c.Subnet == "" && len(c.IndividualRoutes)==0 {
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
	if c.OneArm {
		g, err := netip.ParseAddr(c.Gateway)
		if err != nil || !g.Is4() || !p.Contains(g) || g == p.Addr() || g.As4() == [4]byte{byte(last>>24),byte(last>>16),byte(last>>8),byte(last)} {
			return c, fmt.Errorf("one-arm mode requires a unicast IPv4 gateway in the selected LAN subnet")
		}
	}
	if len(c.IndividualRoutes)>128 {return c,fmt.Errorf("too many individual TProxy routes")}
 c.IndividualRoutes=slices.Clone(c.IndividualRoutes)
 seenMAC,seenPorts:=map[string]bool{},map[int]bool{}
 for i:=range c.IndividualRoutes{
  r:=&c.IndividualRoutes[i]
  mac,e:=net.ParseMAC(strings.TrimSpace(r.MAC))
  r.Outbound=strings.TrimSpace(r.Outbound);r.Name=strings.TrimSpace(r.Name)
  if e!=nil||len(mac)!=6||mac[0]&1!=0||mac.String()=="00:00:00:00:00:00"{return c,fmt.Errorf("individual route requires a unicast client MAC")}
  r.MAC=mac.String()
  if seenMAC[r.MAC]{return c,fmt.Errorf("duplicate individual client MAC")}
  port:=tproxyClientPort(r.MAC)
  if r.Outbound!=tproxyCurrentWAN{
   if seenPorts[port]{return c,fmt.Errorf("individual MAC listener port collision; no settings changed")}
   seenPorts[port]=true
  }
  seenMAC[r.MAC]=true
  if len(r.Name)>128||strings.ContainsAny(r.Name,"\r\n\x00"){return c,fmt.Errorf("invalid individual client name")}
  if r.Outbound==""||len(r.Outbound)>128||strings.ContainsAny(r.Outbound,",\r\n"){return c,fmt.Errorf("invalid individual route outbound")}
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

// Explicit outbound selection must not silently use a built-in direct path.
// Group membership is checked transitively; unknown, direct and implicit/provider
// groups are not offered for the dedicated gateway route.
func tproxyTargetAllowed(name string, items []MihomoOutbound) bool {return tproxyTargetAllowedDirect(name,items,false)}
func tproxyTargetAllowedDirect(name string, items []MihomoOutbound, allowDirect bool) bool {
 byName := map[string]MihomoOutbound{}
 for _, item := range items { byName[item.Name] = item }
 visiting := map[string]bool{}
 accepted := map[string]bool{}
 var visit func(string) bool
 visit = func(n string) bool {
  if allowDirect && n=="DIRECT" {return true}
  if accepted[n] { return true }
  item, ok := byName[n]
  if !ok || visiting[n] || (!allowDirect && item.Type == "direct") { return false }
  visiting[n] = true
  defer delete(visiting,n)
  if item.Kind == "group" {
   if len(item.Proxies)==0 { return false }
   if item.Native != nil {
    for _, k := range []string{"use","include-all","include-all-proxies","include-all-providers"} {
     if v, found := item.Native[k]; found && fmt.Sprint(v) != "false" && fmt.Sprint(v) != "" && v != nil { return false }
    }
   }
   for _, member := range item.Proxies { if !visit(member) { return false } }
  } else if item.Kind != "proxy" { return false }
  accepted[n] = true
  return true
 }
 return visit(name)
}

// Individual routes can use explicitly chosen DIRECT, but cannot name an
// automatic/delegated WAN or a group containing it. Such a choice could bypass
// the selected physical WAN. Operator-provisioned local WANs are opt-in.
func tproxyClientTargetAllowed(c TProxySettings,name string,items []MihomoOutbound) bool {
 if name==tproxyCurrentWAN{return true}
 if !tproxyTargetAllowedDirect(name,items,true){return false}
 forbidden:=map[string]bool{}
 for _,o:=range c.WANOptions{
  if o.Mode!="manual"||!o.LocalClientRoutes{
   forbidden[o.Outbound]=true
   for _,v:=range o.RuleTargets{if v!="DIRECT"{forbidden[v]=true}}
  }
 }
 byName:=map[string]MihomoOutbound{};for _,item:=range items{byName[item.Name]=item}
 seen:=map[string]bool{}
 var allowed func(string)bool
 allowed=func(n string)bool{
  if forbidden[n]{return false};if seen[n]{return true};seen[n]=true
  o:=byName[n];for _,p:=range o.Proxies{if !allowed(p){return false}}
  if o.Native!=nil{if p,ok:=o.Native["dialer-proxy"].(string);ok&&p!=""&&!allowed(p){return false}}
  return true
 }
 return allowed(name)
}
func tproxyClientPort(mac string)int{
 digest:=sha256.Sum256([]byte(mac))
 return 18000+(int(digest[0])*256+int(digest[1]))%12000
}
func tproxyClientListenerName(mac string)string{
 digest:=sha256.Sum256([]byte(mac))
 return fmt.Sprintf("MUI-TPROXY-MAC-%x",digest[:12])
}
func activeTProxyClientRoutes(c TProxySettings)[]TProxyIndividualRoute{
 if !c.Enabled{return nil}
 o:=selectedTProxyWAN(c)
 if len(c.WANOptions)>0&&o.Mode!="auto-primary"&&!o.LocalClientRoutes{return nil}
 var active []TProxyIndividualRoute
 for _,r:=range c.IndividualRoutes{if r.Outbound!=tproxyCurrentWAN{active=append(active,r)}}
 return active
}

func tproxyClientPorts(c TProxySettings)[]int{
 ports:=[]int{tproxyPort}
 for _,r:=range activeTProxyClientRoutes(c){ports=append(ports,tproxyClientPort(r.MAC))}
 return ports
}
func tproxyClientSelectorName(target string)string{
 digest:=sha256.Sum256([]byte(target))
 return fmt.Sprintf("MUI-TPROXY-CLIENT-%x",digest[:12])
}
// For auto mode every generated selector has the same ordered physical WAN
// membership as the master, using the chosen target on local-policy WANs.
func tproxyClientGroups(c TProxySettings, items []MihomoOutbound, directName string) ([]map[string]any,error){
 option:=selectedTProxyWAN(c);if option.Mode!="auto-primary"||len(activeTProxyClientRoutes(c))==0{return nil,nil}
 byName:=map[string]MihomoOutbound{};for _,item:=range items{byName[item.Name]=item}
 manual:=map[string]TProxyWANOption{};for _,o:=range c.WANOptions{if o.Mode=="manual"{manual[o.Outbound]=o}}
 seen:=map[string]bool{};groups:=[]map[string]any{}
 for _,r:=range activeTProxyClientRoutes(c){
  name:=tproxyClientSelectorName(r.Outbound)
  if seen[name]{continue};seen[name]=true
  if _,exists:=byName[name];exists{return nil,fmt.Errorf("reserved individual route selector name already in use")}
  members:=[]string{}
  for _,member:=range byName[option.Outbound].Proxies{
   target:=member
   if manual[member].LocalClientRoutes{target=r.Outbound;if target=="DIRECT"{target=directName}}
   if !slices.Contains(members,target){members=append(members,target)}
  }
  if len(members)==0{return nil,fmt.Errorf("individual route has no automatic WAN members")}
  groups=append(groups,map[string]any{"name":name,"type":"select","proxies":members})
 }
 return groups,nil
}
func validateTProxyPolicy(c TProxySettings, items []MihomoOutbound, rules ...[]MihomoRoutingRule) error {
 ruleKeys:=map[string]bool{}
 if len(rules)>0 {for _,r:=range rules[0]{if r.Type!="MATCH"{ruleKeys[r.Target]=true}}}
 byName:=map[string]MihomoOutbound{}
 for _,item:=range items {byName[item.Name]=item}
 manualOptions:=map[string]TProxyWANOption{}
 manualByInterface:=map[string]string{}
 manualTargets:=map[string]bool{}
 for _,o:=range c.WANOptions {
  if o.Mode=="manual" { manualByInterface[o.Interface]=o.Outbound; manualTargets[o.Outbound]=true;manualOptions[o.Outbound]=o }
 }
 for _,o:=range c.WANOptions {
  if !tproxyTargetAllowed(o.Outbound,items) { return fmt.Errorf("TProxy WAN option %q is missing or can bypass the VPN",o.Outbound) }
  for key,target:=range o.RuleTargets {
   if !ruleKeys[key] || !tproxyTargetAllowedDirect(target,items,key=="DIRECT") {return fmt.Errorf("invalid TProxy WAN override %q -> %q",key,target)}
  }
  if o.Mode=="auto-primary" {
   primary:=manualByInterface[o.Interface]
   i:=slices.IndexFunc(items,func(item MihomoOutbound)bool{return item.Name==o.Outbound})
   if i<0 || primary=="" || items[i].Kind!="group" || items[i].Type!="fallback" || len(items[i].Proxies)<2 || items[i].Proxies[0]!=primary {
    return fmt.Errorf("TProxy automatic WAN option %q must be a fallback group preferring its matching manual interface outbound",o.Outbound)
   }
   for key:=range ruleKeys {
    expected:=map[string]bool{}
    for _,member:=range items[i].Proxies {
     v:=manualOptions[member].RuleTargets[key];if v==""{v=key}
     expected[v]=true
    }
    if len(expected)>1 && o.RuleTargets[key]==""{return fmt.Errorf("automatic WAN mode %q requires a synchronized override for %q",o.Outbound,key)}
   }
   for key,target:=range o.RuleTargets {
    selector,ok:=byName[target]
    if !ok || selector.Kind!="group" || selector.Type!="select" {return fmt.Errorf("automatic override %q must be a select group",target)}
    expected:=[]string{}
    for _,member:=range items[i].Proxies {
     v:=manualOptions[member].RuleTargets[key]; if v==""{v=key}
     if !slices.Contains(expected,v){expected=append(expected,v)}
    }
    if !slices.Equal(selector.Proxies,expected){return fmt.Errorf("automatic override %q must follow manual WAN targets in primary order",target)}
   }
   for _,member:=range items[i].Proxies {
    if !manualTargets[member] { return fmt.Errorf("TProxy automatic WAN option %q contains an unmapped interface outbound",o.Outbound) }
   }
  }
 }
 for _,r:=range c.IndividualRoutes{if !tproxyClientTargetAllowed(c,r.Outbound,items){return fmt.Errorf("individual route outbound %q is missing, unsafe or belongs to another WAN",r.Outbound)}}
 if _,e:=tproxyClientGroups(c,items,"DIRECT");e!=nil{return e}
 if c.Enabled && c.Outbound!="" && !tproxyTargetAllowed(c.Outbound,items) { return fmt.Errorf("TProxy outbound %q is missing or can bypass the VPN; select a dedicated proxy/group",c.Outbound) }
 return nil
}

// An older API client can change network or selected mode without wiping the
// configured WAN associations. An explicitly supplied [] removes them.
func tproxyInheritWANOptions(c, old TProxySettings) TProxySettings {
 if c.WANOptions==nil { c.WANOptions=cloneTProxyWANOptions(old.WANOptions) }
 if c.IndividualRoutes==nil {c.IndividualRoutes=slices.Clone(old.IndividualRoutes)}
 return c
}

func tproxyConfig(s State) TProxySettings {
	if s.TProxy == nil {
		return TProxySettings{}
	}
	c := *s.TProxy
	c.Clients = append([]string(nil), c.Clients...)
	c.WANOptions = cloneTProxyWANOptions(c.WANOptions)
 c.IndividualRoutes=slices.Clone(c.IndividualRoutes)
	return c
}

func (m *CoreManager) tproxySnapshot() TProxySettings {
	m.mu.Lock()
	defer m.mu.Unlock()
	return tproxyConfig(m.state)
}

func (m *CoreManager) tproxyStatus() tproxyView {
	c := m.tproxySnapshot()
	v := tproxyView{Config: c, Port: tproxyPort, Networks: []tproxyNetwork{}, Clients: []tproxyClient{}, CurrentWAN: tproxyWANStatus{Status: "unavailable"}}
	if err := tproxySupported(); err != nil {
		v.Reason = err.Error()
		return v
	}
	v.Supported = true
	networks, oneArmNetworks, err := tproxyNetworks()
	if err != nil {
		v.Reason = err.Error()
		return v
	}
	v.Networks = networks
	v.OneArmNetworks = oneArmNetworks
	// In mapped/one-arm mode the view contains only provisioned interface
 // options. The separate individual route list may include eligible nodes.
 m.mu.Lock()
 items,e:=normalizeMihomoOutbounds(m.state.Outbounds)
 m.mu.Unlock()
 if e==nil {
  v.ClientOutbounds=[]string{tproxyCurrentWAN,"DIRECT"}
  v.ClientGroups=[]string{};v.ClientProxies=[]string{"DIRECT"}
  for _,item:=range items{
   if len(c.WANOptions)==0&&!c.OneArm&&tproxyTargetAllowed(item.Name,items){v.Outbounds=append(v.Outbounds,item.Name)}
   if item.Name!=tproxyCurrentWAN&&tproxyClientTargetAllowed(c,item.Name,items){
    v.ClientOutbounds=append(v.ClientOutbounds,item.Name)
    if item.Kind=="group"{v.ClientGroups=append(v.ClientGroups,item.Name)}else{v.ClientProxies=append(v.ClientProxies,item.Name)}
   }
  }
 }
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
	if !c.Enabled || v.Active { v.CurrentWAN = tproxyCurrentWANStatus(c, m.coreGet) }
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
	if !tproxyListenerReady(pid,tproxyClientPorts(c)...) {
		return fmt.Errorf("Mihomo TProxy listener is not ready; forwarding is blocked")
	}
	return nil
}

func (m *CoreManager) tproxyWaitListener() error {
 c:=m.tproxySnapshot()
	for end := time.Now().Add(8 * time.Second); time.Now().Before(end); time.Sleep(150 * time.Millisecond) {
		m.mu.Lock()
		pid := 0
		if m.cmd != nil && m.cmd.Process != nil {
			pid = m.cmd.Process.Pid
		}
		m.mu.Unlock()
		if tproxyListenerReady(pid,tproxyClientPorts(c)...) {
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
	if err := tproxySupported(); err != nil { return err }
 m.coreLifecycle.Lock()
 defer m.coreLifecycle.Unlock()
 old := m.tproxySnapshot()
 c,err := normalizeTProxySettings(tproxyInheritWANOptions(c,old))
 if err != nil { return err }
 if c.Enabled || !reflect.DeepEqual(c.WANOptions,old.WANOptions) || !reflect.DeepEqual(c.IndividualRoutes,old.IndividualRoutes) {
  m.mu.Lock()
  items,e:=normalizeMihomoOutbounds(m.state.Outbounds)
  rules:=slices.Clone(m.state.RoutingRules)
  m.mu.Unlock()
  if e!=nil { return e }
  if e=validateTProxyPolicy(c,items,rules);e!=nil { return e }
 }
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
        // Legacy disable does not restart explicit proxies. If there were MAC
        // listeners, remove them now, rather than leaving stale sockets open.
        if len(activeTProxyClientRoutes(old))>0 {
            m.mu.Lock(); running:=m.runningLocked();m.mu.Unlock()
            if running{return m.restartCoreManaged()}
        }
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
	if !old.Enabled || old.Outbound != c.Outbound || !reflect.DeepEqual(old.WANOptions,c.WANOptions) || !reflect.DeepEqual(old.IndividualRoutes,c.IndividualRoutes) || m.tproxyWaitListener() != nil {
		err = m.restartCoreManaged()
		if err == nil {
			err = m.tproxyWaitListener()
		}
	}
	if err == nil {
  err=m.syncTProxyWAN(c)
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
        if old.Enabled {
            if e:=m.tproxyWaitListener();e!=nil{return fmt.Errorf("%v; rollback listener failed: %w",originalErr,e)}
            if e:=m.syncTProxyWAN(old);e!=nil{return fmt.Errorf("%v; rollback WAN sync failed: %w",originalErr,e)}
            if e:=m.tproxyVerify();e!=nil{return fmt.Errorf("%v; rollback verification failed: %w",originalErr,e)}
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

func selectedTProxyWAN(c TProxySettings) TProxyWANOption {
 for _,o:=range c.WANOptions {if o.Outbound==c.Outbound{return o}}
 return TProxyWANOption{}
}
// This is the live selection of the applied WAN mode, not the preferred interface.
type tproxyWANStatus struct {
 Interface string `json:"interface,omitempty"`
 Status string `json:"status"`
}

func tproxyCurrentWANStatus(c TProxySettings, get func(string) (any, error)) tproxyWANStatus {
 if !c.Enabled { return tproxyWANStatus{Status:"disabled"} }
 o := selectedTProxyWAN(c)
 if o.Outbound == "" { return tproxyWANStatus{Status:"unmapped"} }
 raw, err := get("/proxies/" + url.PathEscape(o.Outbound))
 if err != nil { return tproxyWANStatus{Status:"unavailable"} }
 group, ok := raw.(map[string]any)
 if !ok { return tproxyWANStatus{Status:"unavailable"} }
 if o.Mode == "manual" { return tproxyWANStatus{Interface:o.Interface, Status:"selected"} }
 if o.Mode == "auto-primary" {
  member, _ := group["now"].(string)
  for _, opt := range c.WANOptions {
   if opt.Mode == "manual" && opt.Outbound == member { return tproxyWANStatus{Interface:opt.Interface, Status:"selected"} }
  }
 }
 return tproxyWANStatus{Status:"unavailable"}
}

func (m *CoreManager) syncTProxyWAN(c TProxySettings) error {
 o:=selectedTProxyWAN(c)
 if !c.Enabled || o.Mode!="auto-primary" || (len(o.RuleTargets)==0&&len(activeTProxyClientRoutes(c))==0){return nil}
 raw,err:=m.coreGet("/proxies/"+url.PathEscape(o.Outbound));if err!=nil{return err}
 group,ok:=raw.(map[string]any);if !ok{return fmt.Errorf("invalid automatic WAN response")}
 member,_:=group["now"].(string)
 var manual TProxyWANOption
 for _,opt:=range c.WANOptions {if opt.Mode=="manual" && opt.Outbound==member{manual=opt}}
 if manual.Outbound=="" {return fmt.Errorf("automatic WAN has no mapped selection")}
 desiredBySelector:=map[string]string{}
 for key,selector:=range o.RuleTargets{
  desired:=manual.RuleTargets[key];if desired==""{desired=key}
  desiredBySelector[selector]=desired
 }
 for _,r:=range activeTProxyClientRoutes(c){
  desired:=manual.Outbound;if manual.LocalClientRoutes{desired=r.Outbound}
  desiredBySelector[tproxyClientSelectorName(r.Outbound)]=desired
 }
 for selector,desired:=range desiredBySelector {
  if desired=="DIRECT" {
   m.mu.Lock();basics:=effectiveMihomoBasics(m.state);m.mu.Unlock()
   if basics.DirectIPVersion!="" && basics.DirectIPVersion!="dual"{desired=basicsDirectName}
  }
  raw,e:=m.coreGet("/proxies/"+url.PathEscape(selector));if e!=nil{return e}
  group,ok:=raw.(map[string]any);if !ok{return fmt.Errorf("invalid automatic WAN rule response")}
  if group["now"]==desired{continue}
  m.mu.Lock();address,secret:=m.state.Settings.APIAddress,m.state.Settings.APISecret;m.mu.Unlock()
  body,_:=json.Marshal(map[string]string{"name":desired})
  req,e:=http.NewRequest(http.MethodPut,"http://"+address+"/proxies/"+url.PathEscape(selector),bytes.NewReader(body));if e!=nil{return e}
  req.Header.Set("Content-Type","application/json")
  if secret!=""{req.Header.Set("Authorization","Bearer "+secret)}
  resp,e:=(&http.Client{Timeout:700*time.Millisecond}).Do(req);if e!=nil{return e}
  resp.Body.Close();if resp.StatusCode>=300{return fmt.Errorf("automatic WAN rule selector status %d",resp.StatusCode)}
 }
 return nil
}
func (m *CoreManager) monitorTProxy() {
 t := time.NewTicker(time.Second)
 lastReconcile:=time.Time{}
	defer t.Stop()
	for range t.C {
		c := m.tproxySnapshot()
		if !c.Enabled {
			continue
		}
		m.coreLifecycle.Lock()
		c = m.tproxySnapshot()
		if c.Enabled {
   if err:=m.syncTProxyWAN(c);err!=nil && time.Since(lastReconcile)>=15*time.Second{log.Printf("TProxy WAN synchronization: %v",err)}
  }
  if time.Since(lastReconcile)>=15*time.Second {
   lastReconcile=time.Now()
   if c.Enabled && tproxyValidateNetwork(c) == nil && tproxyVerifyHost(c) != nil {
			if err := tproxyActivate(c); err != nil {
				log.Printf("TProxy reconciliation: %v", err)
			}
		}
  }
		m.coreLifecycle.Unlock()
	}
}

func (a *App) handleTProxy(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
  // Lightweight read-only poll: no nftables/process/network reconciliation.
  if r.URL.Query().Get("wanStatus") == "1" {
   w.Header().Set("Cache-Control", "no-store")
   writeJSON(w, http.StatusOK, apiResponse{OK:true, Data:tproxyCurrentWANStatus(a.manager.tproxySnapshot(), a.manager.coreGet)})
   return
  }
		v := a.manager.tproxyStatus()
		if iface := r.URL.Query().Get("interface"); iface != "" && (slices.ContainsFunc(v.Networks, func(n tproxyNetwork) bool { return n.Interface == iface }) || slices.ContainsFunc(v.OneArmNetworks, func(n tproxyNetwork) bool { return n.Interface == iface })) {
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
