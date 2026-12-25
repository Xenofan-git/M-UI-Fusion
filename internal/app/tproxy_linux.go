package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	tproxyTable      = "mui_fusion_tproxy_v1"
	tproxyOwner      = "M-UI Fusion TProxy v1"
	tproxyRouteTable = "20435"
	tproxyPriority   = "4200"
	tproxyMark       = "0x40000000"
	tproxyMaskedMark = "0x40000000/0x40000000"
)

// No shell and no untrusted command names or arguments.
func tproxyCmd(stdin string, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return out, fmt.Errorf("%s %s: %s", name, strings.Join(args, " "), strings.TrimSpace(string(out)))
	}
	return out, nil
}

func tproxySupported() error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("TProxy requires native Linux administration privileges")
	}
	for _, path := range []string{"/.dockerenv", "/run/.containerenv", "/run/systemd/container"} {
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("TProxy host management is unavailable inside containers")
		}
	}
	for _, cmd := range []string{"ip", "nft", "ss"} {
		if _, err := exec.LookPath(cmd); err != nil {
			return fmt.Errorf("required system tool %s is not installed", cmd)
		}
	}
	return nil
}

func tproxyNetworks() ([]tproxyNetwork, []tproxyNetwork, error) {
 if err := tproxySupported(); err != nil { return nil,nil,err }
 out, err := tproxyCmd("", "ip", "-j", "-4", "route", "show", "table", "all", "default")
 if err != nil { return nil,nil,err }
 var routes []struct { Dev string `json:"dev"`; Gateway string `json:"gateway"` }
 if err = json.Unmarshal(out,&routes); err != nil { return nil,nil,fmt.Errorf("cannot identify the system uplink") }
 ifaces, err := net.Interfaces()
 if err != nil { return nil,nil,err }
 result, shared := []tproxyNetwork{}, []tproxyNetwork{}
 for _, i := range ifaces {
  if !validTProxyInterface(i.Name) || i.Flags&net.FlagUp==0 || len(i.HardwareAddr)!=6 { continue }
  uplink := false
  gateways := map[string]bool{}
  for _, r := range routes { if r.Dev == i.Name { uplink=true; if r.Gateway!="" { gateways[r.Gateway]=true } } }
  addrs, e := i.Addrs(); if e!=nil { continue }
  for _, a := range addrs {
   p,e := netip.ParsePrefix(a.String()); if e!=nil || !p.Addr().Is4() { continue }
   c:=TProxySettings{Enabled:true, Interface:i.Name, Subnet:p.Masked().String()}
   if _,e:=normalizeTProxySettings(c); e!=nil { continue }
   n:=tproxyNetwork{Interface:i.Name,Subnet:p.Masked().String(),Address:p.Addr().String()}
   if !uplink { result=append(result,n); continue }
   // Shared mode accepts only an unambiguous on-link IPv4 next hop.
   if len(gateways)!=1 { continue }
   for g:=range gateways {
    c.OneArm,c.Gateway=true,g
    if _,e=normalizeTProxySettings(c);e==nil && g!=n.Address { n.Gateway=g; shared=append(shared,n) }
   }
  }
 }
 return result,shared,nil
}

func tproxyValidateNetwork(c TProxySettings) error {
 if _, err:=normalizeTProxySettings(c);err!=nil { return err }
 nets,shared,err:=tproxyNetworks(); if err!=nil { return err }
 if !c.OneArm {
  if !slices.ContainsFunc(nets,func(n tproxyNetwork)bool{return n.Interface==c.Interface&&n.Subnet==c.Subnet}) { return fmt.Errorf("interface/subnet is not an active private LAN or it is the system uplink") }
  return nil
 }
 matching:=slices.ContainsFunc(shared,func(n tproxyNetwork)bool{return n.Interface==c.Interface&&n.Subnet==c.Subnet&&n.Gateway==c.Gateway})
 // Link loss may temporarily remove its default route. Retain interception
 // on the configured directly connected LAN while the WAN is unavailable.
 matching = matching || slices.ContainsFunc(nets,func(n tproxyNetwork)bool{return n.Interface==c.Interface&&n.Subnet==c.Subnet&&n.Address!=c.Gateway})
 if !matching { return fmt.Errorf("one-arm interface/subnet/gateway does not match the private LAN") }
 for _, iface:= range []string{"all",c.Interface} {
  v,e:=os.ReadFile("/proc/sys/net/ipv4/conf/"+iface+"/send_redirects")
  if e!=nil || strings.TrimSpace(string(v))!="0" { return fmt.Errorf("one-arm requires IPv4 send_redirects=0 for all and selected interface") }
 }
 return nil
}

func tproxyClients(iface string) []tproxyClient {
	if !validTProxyInterface(iface) {
		return []tproxyClient{}
	}
	out, err := tproxyCmd("", "ip", "-j", "-4", "neigh", "show", "dev", iface)
	if err != nil {
		return []tproxyClient{}
	}
	var rows []struct {
		Dst    string `json:"dst"`
		LLAddr string `json:"lladdr"`
	}
	if json.Unmarshal(out, &rows) != nil {
		return []tproxyClient{}
	}
	list := []tproxyClient{}
	for _, row := range rows {
		a, err := netip.ParseAddr(row.Dst)
		if err != nil || !a.Is4() {
			continue
		}
		m, e := net.ParseMAC(row.LLAddr)
		if e != nil || len(m) != 6 || m[0]&1 != 0 {
			continue
		}
		list = append(list, tproxyClient{a.String(), m.String()})
	}
	return list
}

func tproxyListenerReady(pid int, ports ...int) bool {
 if pid < 1 {return false}
 if len(ports)==0{ports=[]int{tproxyPort}}
 out,err:=tproxyCmd("","ss","-H","-lntu","-p");if err!=nil{return false}
 sockets:=map[string]map[string]bool{}
 for _,line:=range strings.Split(string(out),"\n"){
  fields:=strings.Fields(line)
  if len(fields)<5||!strings.Contains(line,"pid="+strconv.Itoa(pid)+","){continue}
  if sockets[fields[4]]==nil{sockets[fields[4]]=map[string]bool{}}
  sockets[fields[4]][fields[0]]=true
 }
 for _,port:=range ports{got:=sockets["127.0.0.1:"+strconv.Itoa(port)];if !got["tcp"]||!got["udp"]{return false}}
 return true
}

type tproxyHostState struct {
	ownTable   bool
	exactRule  bool
	exactRoute bool
	ruleIface  string
}

// Check the full rule inventory, not just absence of one matching substring.
func tproxyHostInspect() (tproxyHostState, error) {
	var state tproxyHostState
	if err := tproxySupported(); err != nil {
		return state, err
	}
	out, err := tproxyCmd("", "nft", "-j", "list", "tables")
	if err != nil {
		return state, err
	}
	var list struct {
		Nftables []map[string]json.RawMessage `json:"nftables"`
	}
	if err = json.Unmarshal(out, &list); err != nil {
		return state, fmt.Errorf("cannot enumerate nftables tables")
	}
	for _, row := range list.Nftables {
		var t struct {
			Family string `json:"family"`
			Name   string `json:"name"`
		}
		if b := row["table"]; b != nil && json.Unmarshal(b, &t) == nil && t.Family == "inet" && t.Name == tproxyTable {
			detail, e := tproxyCmd("", "nft", "-j", "list", "table", "inet", tproxyTable)
			if e != nil {
				return state, e
			}
			var d struct {
				Nftables []map[string]json.RawMessage `json:"nftables"`
			}
			if json.Unmarshal(detail, &d) != nil {
				return state, fmt.Errorf("cannot verify firewall ownership")
			}
			for _, entry := range d.Nftables {
				var o struct {
					Name    string `json:"name"`
					Comment string `json:"comment"`
				}
				if b := entry["table"]; b != nil && json.Unmarshal(b, &o) == nil && o.Name == tproxyTable && o.Comment == tproxyOwner {
					state.ownTable = true
				}
			}
			if !state.ownTable {
				return state, fmt.Errorf("foreign nftables table has reserved name %s", tproxyTable)
			}
		}
	}
	out, err = tproxyCmd("", "ip", "-j", "-4", "rule", "show")
	if err != nil {
		return state, err
	}
	var rules []map[string]any
	if json.Unmarshal(out, &rules) != nil {
		return state, fmt.Errorf("cannot inspect policy routing")
	}
	for _, r := range rules {
		prio := fmt.Sprint(r["priority"])
		table := fmt.Sprint(r["table"])
		mark := fmt.Sprint(r["fwmark"])
		mask := fmt.Sprint(r["fwmask"])
		if prio == tproxyPriority || table == tproxyRouteTable {
			iface := fmt.Sprint(r["iif"])
			if iface == "<nil>" {
				iface = fmt.Sprint(r["iifname"])
			}
			if prio == tproxyPriority && table == tproxyRouteTable && mark == tproxyMark && mask == tproxyMark && validTProxyInterface(iface) && !state.exactRule {
				state.exactRule = true
				state.ruleIface = iface
				continue
			}
			return state, fmt.Errorf("policy rule conflict: priority %s/table %s", prio, table)
		}
		if mark != "<nil>" {
			m, e1 := strconv.ParseUint(mark, 0, 32)
			k, e2 := strconv.ParseUint(mask, 0, 32)
			if e1 == nil && (e2 != nil && m&0x40000000 != 0 || e2 == nil && k&0x40000000 != 0) {
				return state, fmt.Errorf("reserved packet mark overlaps existing policy rule")
			}
		}
	}
	out, err = tproxyCmd("", "ip", "-j", "-4", "route", "show", "table", tproxyRouteTable)
	if err != nil && !strings.Contains(strings.ToLower(string(out)), "fib table does not exist") {
		return state, err
	}
	if err == nil {
		var routes []map[string]any
		if json.Unmarshal(out, &routes) != nil {
			return state, fmt.Errorf("cannot inspect reserved routing table")
		}
		for _, r := range routes {
			if !state.exactRoute && fmt.Sprint(r["type"]) == "local" && (fmt.Sprint(r["dst"]) == "default" || fmt.Sprint(r["dst"]) == "0.0.0.0/0") && fmt.Sprint(r["dev"]) == "lo" {
				state.exactRoute = true
				continue
			}
			return state, fmt.Errorf("foreign route in reserved table")
		}
	}
	if !state.ownTable && (state.exactRule || state.exactRoute) {
		return state, fmt.Errorf("reserved policy rule/table already exists without M-UI firewall ownership")
	}
	return state, nil
}

// Only traffic entering the selected private LAN is intercepted. No OUTPUT
// hook, no change to the system routing table, no flush of unrelated rules.
func tproxyRules(c TProxySettings, replace bool) string {
	var b strings.Builder
	if replace {
		fmt.Fprintf(&b, "delete table inet %s\n", tproxyTable)
	}
	fmt.Fprintf(&b, "table inet %s {\n comment %q\n", tproxyTable, tproxyOwner)
	fmt.Fprint(&b, " set local4 { type ipv4_addr; flags interval; elements = { 0.0.0.0/8, 10.0.0.0/8, 100.64.0.0/10, 127.0.0.0/8, 169.254.0.0/16, 172.16.0.0/12, 192.168.0.0/16, 224.0.0.0/4, 240.0.0.0/4 } }\n")
	scope := fmt.Sprintf("iifname %q", c.Interface)
	if len(c.Clients) > 0 {
		scope += " ether saddr { " + strings.Join(c.Clients, ", ") + " }"
	}
	ipv4scope := scope + " ip saddr " + c.Subnet
	if c.OneArm { ipv4scope += " ip saddr != " + c.Gateway }
	fmt.Fprintf(&b, " chain preroute { type filter hook prerouting priority mangle; policy accept;\n  %s jump intercept\n }\n", ipv4scope)
	fmt.Fprint(&b," chain intercept {\n  fib daddr type local return\n  ip daddr @local4 return\n")
 for _,r:=range activeTProxyClientRoutes(c){
  fmt.Fprintf(&b,"  ether saddr %s meta l4proto { tcp, udp } tproxy ip to 127.0.0.1:%d meta mark set meta mark | %s counter accept\n  ether saddr %s meta l4proto { tcp, udp } counter drop\n",r.MAC,tproxyClientPort(r.MAC),tproxyMark,r.MAC)
 }
 fmt.Fprintf(&b,"  meta l4proto { tcp, udp } tproxy ip to 127.0.0.1:%d meta mark set meta mark | %s counter accept\n }\n",tproxyPort,tproxyMark)
	guard4scope := scope
	if c.OneArm { guard4scope = scope + " ip saddr " + c.Subnet }
	fmt.Fprintf(&b, " chain forward_guard { type filter hook forward priority -5; policy accept;\n  %s meta nfproto ipv6 counter drop\n  %s meta nfproto ipv4 jump guard4\n }\n", scope, guard4scope)
	// Fail closed for external forwarding if TProxy is not ready or a
	// protocol cannot be intercepted. Local LAN/Tailnet remains reachable.
	fmt.Fprint(&b, " chain guard4 {\n  ip daddr @local4 return\n  counter drop\n }\n}\n")
	return b.String()
}

func tproxyPreflight(c TProxySettings) error {
 if err:=tproxyOtherOwnerCheck();err!=nil{return err}
	state, err := tproxyHostInspect()
	if err != nil {
		return err
	}
	if state.exactRule && state.ruleIface != c.Interface {
		return fmt.Errorf("disable TProxy before switching LAN interfaces")
	}
	_, err = tproxyCmd(tproxyRules(c, state.ownTable), "nft", "-c", "-f", "-")
	return err
}

func tproxyActivate(c TProxySettings) error {
 unlock,err:=lockHostInterception();if err!=nil{return err};defer unlock()
 if err:=tproxyOtherOwnerCheck();err!=nil{return err}
	if err := tproxyValidateNetwork(c); err != nil {
		return err
	}
	state, err := tproxyHostInspect()
	if err != nil {
		return err
	}
	if state.exactRule && state.ruleIface != c.Interface {
		return fmt.Errorf("disable TProxy before switching LAN interfaces")
	}
	rules := tproxyRules(c, state.ownTable)
	if _, err = tproxyCmd(rules, "nft", "-c", "-f", "-"); err != nil {
		return err
	}
	addedRule, addedRoute := false, false
	rollback := func() {
		if addedRule {
			_, _ = tproxyCmd("", "ip", "-4", "rule", "del", "pref", tproxyPriority, "iif", c.Interface, "fwmark", tproxyMaskedMark, "lookup", tproxyRouteTable)
		}
		if addedRoute {
			_, _ = tproxyCmd("", "ip", "-4", "route", "del", "local", "0.0.0.0/0", "dev", "lo", "table", tproxyRouteTable)
		}
	}
	if !state.exactRoute {
		if _, err = tproxyCmd("", "ip", "-4", "route", "add", "local", "0.0.0.0/0", "dev", "lo", "table", tproxyRouteTable); err != nil {
			return err
		}
		addedRoute = true
	}
	if !state.exactRule {
		if _, err = tproxyCmd("", "ip", "-4", "rule", "add", "pref", tproxyPriority, "iif", c.Interface, "fwmark", tproxyMaskedMark, "lookup", tproxyRouteTable); err != nil {
			rollback()
			return err
		}
		addedRule = true
	}
	if _, err = tproxyCmd(rules, "nft", "-f", "-"); err != nil {
		rollback()
		return err
	}
	return tproxyVerifyHost(c)
}

func tproxyVerifyHost(c TProxySettings) error {
 if err:=tproxyOtherOwnerCheck();err!=nil{return err}
	state, err := tproxyHostInspect()
	if err != nil {
		return err
	}
	if !state.ownTable || !state.exactRule || !state.exactRoute || state.ruleIface != c.Interface {
		return fmt.Errorf("TProxy firewall or policy route is missing")
	}
	out, err := tproxyCmd("", "nft", "list", "chain", "inet", tproxyTable, "preroute")
	if err != nil {
		return err
	}
	if !strings.Contains(string(out), fmt.Sprintf("iifname %q", c.Interface)) || !strings.Contains(string(out), c.Subnet) {
		return fmt.Errorf("TProxy firewall does not match the selected LAN")
	}
	if c.OneArm && !strings.Contains(string(out), "ip saddr != "+c.Gateway) { return fmt.Errorf("one-arm gateway exclusion is missing") }
	if !c.OneArm && strings.Contains(string(out), "ip saddr !=") { return fmt.Errorf("one-arm gateway exclusion unexpectedly active") }
	if len(c.Clients) == 0 && strings.Contains(string(out), "ether saddr") {
		return fmt.Errorf("TProxy client scope differs")
	}
	for _, mac := range c.Clients {
		if !strings.Contains(string(out), mac) {
			return fmt.Errorf("TProxy client scope differs")
		}
	}

 detail,e:=tproxyCmd("","nft","list","chain","inet",tproxyTable,"intercept");if e!=nil{return e}
 routes:=activeTProxyClientRoutes(c)
 if strings.Count(string(detail),"ether saddr")!=2*len(routes){return fmt.Errorf("individual TProxy MAC rule count differs")}
 for _,r:=range routes{
  capture,drop:=false,false
  for _,line:=range strings.Split(string(detail),"\n"){
   if !strings.Contains(line,"ether saddr "+r.MAC){continue}
   capture=capture||strings.Contains(line,fmt.Sprintf("127.0.0.1:%d",tproxyClientPort(r.MAC)))&&strings.Contains(line," accept")
   drop=drop||strings.Contains(line," drop")
  }
  if !capture||!drop{return fmt.Errorf("individual TProxy MAC rule missing or differs")}
 }
 return nil
}

func tproxyDeactivate() error {
 unlock,err:=lockHostInterception();if err!=nil{return err};defer unlock()
	state, err := tproxyHostInspect()
	if err != nil {
		return err
	}
	if !state.ownTable {
		return nil
	}
	// Keep the fail-closed guard until policy entries are gone, so a partial
	// cleanup remains owned and can be retried without touching other tables.
	if state.exactRule {
		if _, err := tproxyCmd("", "ip", "-4", "rule", "del", "pref", tproxyPriority, "iif", state.ruleIface, "fwmark", tproxyMaskedMark, "lookup", tproxyRouteTable); err != nil {
			return err
		}
	}
	if state.exactRoute {
		if _, err := tproxyCmd("", "ip", "-4", "route", "del", "local", "0.0.0.0/0", "dev", "lo", "table", tproxyRouteTable); err != nil {
			return err
		}
	}
	_, err = tproxyCmd("", "nft", "delete", "table", "inet", tproxyTable)
	return err
}
