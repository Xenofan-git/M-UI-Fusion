package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTProxyConfigGuard(t *testing.T) {
	good := TProxySettings{Enabled: true, Interface: "wlan0", Subnet: "10.42.6.0/24", Clients: []string{"02:12:34:56:78:90", "02:12:34:56:78:90"}}
	c, err := normalizeTProxySettings(good)
	if err != nil || len(c.Clients) != 1 {
		t.Fatalf("normalize: %+v %v", c, err)
	}
	for _, bad := range []TProxySettings{
		{Enabled: true, Interface: "tailscale0", Subnet: "10.42.6.0/24"},
		{Enabled: true, Interface: "lalune0", Subnet: "10.42.6.0/24"},
		{Enabled: true, Interface: "wlan0; flush", Subnet: "10.42.6.0/24"},
		{Enabled: true, Interface: "wlan0", Subnet: "0.0.0.0/0"},
		{Enabled: true, Interface: "wlan0", Subnet: "1.1.1.0/24"},
		{Enabled: true, Interface: "wlan0", Subnet: "10.42.6.1/24"},
		{Enabled: true, Interface: "wlan0", Subnet: "10.42.6.0/24", Clients: []string{"ff:ff:ff:ff:ff:ff"}},
	} {
		if _, err := normalizeTProxySettings(bad); err == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
	s := defaultState()
	original, err := renderStateConfig(s)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(original), tproxyListenerName) {
		t.Fatal("legacy state activated TProxy")
	}
	s.TProxy = &c
	rendered, err := renderStateConfig(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{tproxyListenerName, "type: \"tproxy\"", "listen: \"127.0.0.1\"", "port: 17893", "udp: true"} {
		if !strings.Contains(string(rendered), want) {
			t.Errorf("missing %s", want)
		}
	}
	c.Enabled = false
	disabled, err := renderStateConfig(s)
	if err != nil {
		t.Fatal(err)
	}
	if string(disabled) != string(original) {
		t.Fatal("disabled TProxy altered legacy configuration")
	}
}

func TestTProxyAuthAndContentType(t *testing.T) {
	app := &App{manager: &CoreManager{state: defaultState()}}
	r := httptest.NewRequest("GET", "/api/tproxy", nil)
	w := httptest.NewRecorder()
	app.routes().ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous status = %d", w.Code)
	}
	r = httptest.NewRequest("POST", "/api/tproxy", strings.NewReader("{}"))
	w = httptest.NewRecorder()
	app.handleTProxy(w, r)
	if w.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("content type %d", w.Code)
	}
	r = httptest.NewRequest("POST", "/api/tproxy", strings.NewReader("{}"))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w = httptest.NewRecorder()
	app.handleTProxy(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("cross-site %d", w.Code)
	}
	r = httptest.NewRequest("GET", "/api/tproxy", nil)
	w = httptest.NewRecorder()
	app.handleTProxy(w, r)
	var result apiResponse
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || !result.OK {
		t.Fatalf("GET %s", w.Body.String())
	}
}

func TestTProxyOneArmAndDedicatedOutbound(t *testing.T) {
 c:=TProxySettings{Enabled:true,Interface:"eth0",Subnet:"192.168.1.0/24",OneArm:true,Gateway:"192.168.1.1",Outbound:"Auto"}
 if _,err:=normalizeTProxySettings(c);err!=nil {t.Fatal(err)}
 for _,gw:=range []string{"","192.168.2.1","192.168.1.0","192.168.1.255","1.1.1.1","192.168.1.1; flush"} {
  b:=c;b.Gateway=gw;if _,err:=normalizeTProxySettings(b);err==nil{t.Errorf("accepted gateway %q",gw)}
 }
 s:=defaultState()
 s.Outbounds=[]MihomoOutbound{
  {ID:"one",Name:"Beeline",Kind:"proxy",Type:"socks5",Server:"127.0.0.1",Port:1085,UDP:true},
  {ID:"two",Name:"MTS",Kind:"proxy",Type:"socks5",Server:"127.0.0.1",Port:1086,UDP:true},
  {ID:"three",Name:"Auto",Kind:"group",Type:"fallback",Proxies:[]string{"Beeline","MTS"}},
 }
 s.TProxy=&c
 s.Inbounds=[]Inbound{{Name:"Tailscale",Type:"http",Enabled:true,Listen:"127.0.0.1",Port:2091,Proxy:"Beeline"}}
 data,err:=renderStateConfig(s);if err!=nil{t.Fatal(err)}
 if !strings.Contains(string(data), "proxy: Auto") && !strings.Contains(string(data), "proxy: \"Auto\"") {t.Fatal("missing dedicated listener proxy",string(data))}
 if !strings.Contains(string(data), "proxy: Beeline") && !strings.Contains(string(data), "proxy: \"Beeline\"") {t.Fatal("other inbound changed",string(data))}
 raw,err:=json.Marshal(c);if err!=nil{t.Fatal(err)}
 var saved TProxySettings
 if err=json.Unmarshal(raw,&saved);err!=nil || !saved.OneArm || saved.Gateway!=c.Gateway || saved.Outbound!=c.Outbound {t.Fatalf("lost settings: %+v %v",saved,err)}
 for _,out:=range []string{"DIRECT","missing","REJECT"} {
  c.Outbound=out;if _,err=renderStateConfig(s);err==nil {t.Errorf("accepted invalid outbound %q",out)}
 }
 c.Outbound="Auto";s.Outbounds[2].Proxies=[]string{"Beeline","DIRECT"};if _,err=renderStateConfig(s);err==nil{t.Fatal("accepted direct fallback")}
 c.Outbound="";if _,err=renderStateConfig(s);err!=nil{t.Fatal("legacy routing rejected",err)}
}


func TestTProxyWANOptions(t *testing.T) {
 c:=TProxySettings{Enabled:true,Interface:"eth0",Subnet:"192.168.1.0/24",OneArm:true,Gateway:"192.168.1.1",Outbound:"auto0",
 WANOptions:[]TProxyWANOption{
  {Interface:"eth0",Mode:"manual",Outbound:"manual0"},
  {Interface:"eth1",Mode:"manual",Outbound:"manual1"},
  {Interface:"eth0",Mode:"auto-primary",Outbound:"auto0"},
  {Interface:"eth1",Mode:"auto-primary",Outbound:"auto1"},
 }}
 items:=[]MihomoOutbound{
  {ID:"node0",Name:"manual0",Kind:"proxy",Type:"socks5",Server:"127.0.0.1",Port:1085,UDP:true},
  {ID:"node1",Name:"manual1",Kind:"proxy",Type:"socks5",Server:"127.0.0.1",Port:1086,UDP:true},
  {ID:"auto0",Name:"auto0",Kind:"group",Type:"fallback",Proxies:[]string{"manual0","manual1"}},
  {ID:"auto1",Name:"auto1",Kind:"group",Type:"fallback",Proxies:[]string{"manual1","manual0"}},
  {ID:"noise",Name:"unrelated subscription",Kind:"proxy",Type:"socks5",Server:"127.0.0.1",Port:1111},
 }
 c.WANOptions[0].RuleTargets=map[string]string{"DIRECT":"DIRECT"}
 c.WANOptions[1].RuleTargets=map[string]string{"DIRECT":"manual1"}
 c.WANOptions[2].RuleTargets=map[string]string{"DIRECT":"directAuto0"}
 c.WANOptions[3].RuleTargets=map[string]string{"DIRECT":"directAuto1"}
 items=append(items,MihomoOutbound{ID:"dir0",Name:"directAuto0",Kind:"group",Type:"select",Proxies:[]string{"DIRECT","manual1"}},MihomoOutbound{ID:"dir1",Name:"directAuto1",Kind:"group",Type:"select",Proxies:[]string{"manual1","DIRECT"}})
 s:=defaultState();s.TProxy=&c;s.Outbounds=items
 s.RoutingRules=[]MihomoRoutingRule{{Type:"DOMAIN-SUFFIX",Payload:"rp5.ru",Target:"DIRECT"},{Type:"MATCH",Target:"REJECT"}}
 s.Inbounds=[]Inbound{{Name:"Tailscale",Type:"http",Enabled:true,Listen:"127.0.0.1",Port:2091,Proxy:"manual0"}}
 data, err:=renderStateConfig(s)
 if err!=nil {t.Fatal(err)}
 if !strings.Contains(string(data),"MATCH,auto0") || !strings.Contains(string(data),"SUB-RULE,(IN-NAME,MUI-TPROXY),MUI-TPROXY-WAN") {t.Fatal("WAN mode not rendered")}
 if !strings.Contains(string(data),"DOMAIN-SUFFIX,rp5.ru,directAuto0") || !strings.Contains(string(data),"DOMAIN-SUFFIX,rp5.ru,DIRECT") || !strings.Contains(string(data),"parse-pure-ip: true"){t.Fatal("scoped rules or non-overriding sniffing absent")}
 if !strings.Contains(string(data),"proxy: \"manual0\"") && !strings.Contains(string(data),"proxy: manual0") {t.Fatal("other inbound changed")}
 raw,err:=json.Marshal(c);if err!=nil{t.Fatal(err)}
 var saved TProxySettings;if err=json.Unmarshal(raw,&saved);err!=nil || len(saved.WANOptions)!=4 || saved.Outbound!="auto0" {t.Fatalf("settings not persisted: %+v %v",saved,err)}
 inherited:=tproxyInheritWANOptions(TProxySettings{Outbound:"auto1"},saved)
 if len(inherited.WANOptions)!=4 || inherited.Outbound!="auto1" {t.Fatal("older request lost mapping")}
 inherited.WANOptions[0].Outbound="changed"
 if saved.WANOptions[0].Outbound!="manual0" {t.Fatal("aliased saved options")}
 cleared:=tproxyInheritWANOptions(TProxySettings{WANOptions:[]TProxyWANOption{}},saved)
 if len(cleared.WANOptions)!=0 {t.Fatal("explicit clear ignored")}
 for _,mutate:=range []func(*TProxySettings){
  func(x *TProxySettings){x.Outbound="unrelated subscription"},
  func(x *TProxySettings){x.Outbound=""},
  func(x *TProxySettings){x.WANOptions[1].Interface="eth0"},
  func(x *TProxySettings){x.WANOptions[1].Outbound="manual0"},
  func(x *TProxySettings){x.WANOptions[1].Interface="tailscale0"},
  func(x *TProxySettings){x.WANOptions[1].Mode="wrong"},
 }{
  bad:=c;bad.WANOptions=append([]TProxyWANOption(nil),c.WANOptions...);mutate(&bad)
  if _,err:=normalizeTProxySettings(bad);err==nil{t.Errorf("accepted invalid WAN mapping: %+v",bad)}
 }
 for _,bad:=range []MihomoOutbound{
  {ID:"bad",Name:"auto0",Kind:"group",Type:"fallback",Proxies:[]string{"manual1","manual0"}},
  {ID:"bad",Name:"auto0",Kind:"group",Type:"select",Proxies:[]string{"manual0","manual1"}},
  {ID:"bad",Name:"auto0",Kind:"group",Type:"fallback",Proxies:[]string{"manual0","unrelated subscription"}},
  {ID:"bad",Name:"auto0",Kind:"group",Type:"fallback",Proxies:[]string{"manual0","DIRECT"}},
 }{
  altered:=append([]MihomoOutbound(nil),items...);altered[2]=bad
  if err:=validateTProxyPolicy(c,altered,s.RoutingRules);err==nil{t.Errorf("accepted invalid automatic mode: %+v",bad)}
 }
}


func TestTProxyIndividualMACRoutes(t *testing.T){
 c:=TProxySettings{Enabled:true,Interface:"eth0",Subnet:"192.168.1.0/24",OneArm:true,Gateway:"192.168.1.1",Outbound:"auto",WANOptions:[]TProxyWANOption{
  {Interface:"eth0",Mode:"manual",Outbound:"local",LocalClientRoutes:true},
  {Interface:"eth1",Mode:"manual",Outbound:"remote"},
  {Interface:"eth0",Mode:"auto-primary",Outbound:"auto"},
 },IndividualRoutes:[]TProxyIndividualRoute{{MAC:"02:00:00:00:aa:01",Name:"Phone",Outbound:"DIRECT"},{MAC:"02:00:00:00:aa:02",Name:"PC",Outbound:"chosen"}}}
 items:=[]MihomoOutbound{
  {Name:"local",Kind:"proxy",Type:"socks5",Server:"127.0.0.1",Port:1085,UDP:true},
  {Name:"remote",Kind:"proxy",Type:"socks5",Server:"127.0.0.1",Port:1088,UDP:true},
  {Name:"chosen",Kind:"proxy",Type:"socks5",Server:"127.0.0.1",Port:1100,UDP:true},
  {Name:"auto",Kind:"group",Type:"fallback",Proxies:[]string{"local","remote"}},
  {Name:"wrong",Kind:"group",Type:"select",Proxies:[]string{"chosen","remote"}},
 }
 s:=defaultState();s.Outbounds=items;s.TProxy=&c
 s.Inbounds=[]Inbound{{Name:"Tailscale",Type:"http",Enabled:true,Listen:"127.0.0.1",Port:2091,Proxy:"local"}}
 s.RoutingRules=[]MihomoRoutingRule{{Type:"MATCH",Target:"REJECT"}}
 data,err:=renderStateConfig(s);if err!=nil{t.Fatal(err)}
 for _,r:=range c.IndividualRoutes{
  if !strings.Contains(string(data),tproxyClientListenerName(r.MAC))||!strings.Contains(string(data),tproxyClientSelectorName(r.Outbound)){t.Fatal("missing dedicated MAC listener or automatic selector")}
 }
 blacklist:=[]string{"remote","auto","wrong","REJECT","missing"}
 for _,target:=range blacklist{bad:=c;bad.IndividualRoutes=[]TProxyIndividualRoute{{MAC:"02:00:00:00:aa:01",Outbound:target}};if err:=validateTProxyPolicy(bad,items);err==nil{t.Errorf("accepted target %q",target)}}
 for _,mac:=range []string{"ff:ff:ff:ff:ff:ff","00:00:00:00:00:00","02:00:00:00:aa:02",";flush ruleset"}{bad:=c;bad.IndividualRoutes=append([]TProxyIndividualRoute(nil),c.IndividualRoutes...);bad.IndividualRoutes[0].MAC=mac;if _,err:=normalizeTProxySettings(bad);err==nil{t.Errorf("accepted MAC %q",mac)}}
 raw,e:=json.Marshal(c);if e!=nil{t.Fatal(e)};var restored TProxySettings;if e=json.Unmarshal(raw,&restored);e!=nil||len(restored.IndividualRoutes)!=2||restored.IndividualRoutes[0].Name!="Phone"{t.Fatal("persistent MAC routes")}
 inherited:=tproxyInheritWANOptions(TProxySettings{},restored);inherited.IndividualRoutes[0].Name="Changed";if restored.IndividualRoutes[0].Name!="Phone"{t.Fatal("aliased MAC route")}
 cleared:=tproxyInheritWANOptions(TProxySettings{IndividualRoutes:[]TProxyIndividualRoute{}},restored);if len(cleared.IndividualRoutes)!=0{t.Fatal("explicit clear lost")}
 c.Outbound="remote";data,err=renderStateConfig(s);if err!=nil{t.Fatal(err)}
 for _,r:=range c.IndividualRoutes{if strings.Contains(string(data),tproxyClientListenerName(r.MAC)){t.Fatal("delegated WAN exposed MAC listener")}}
 c.Outbound="auto";original:=append([]TProxyIndividualRoute(nil),c.IndividualRoutes...)
 c.IndividualRoutes=[]TProxyIndividualRoute{{MAC:"02:00:00:00:aa:01",Name:"Phone",Outbound:tproxyCurrentWAN}}
 noop,err:=renderStateConfig(s);if err!=nil{t.Fatal(err)}
 c.IndividualRoutes=nil;empty,err:=renderStateConfig(s);if err!=nil||string(noop)!=string(empty){t.Fatal("current WAN route changed normal YAML")}
 c.IndividualRoutes=original
 c.Outbound="local";data,err=renderStateConfig(s);if err!=nil{t.Fatal(err)}
 if !strings.Contains(string(data),tproxyClientListenerName(c.IndividualRoutes[0].MAC)){t.Fatal("manual local MAC route absent")}
 collision:=c;collision.IndividualRoutes[0].MAC="02:00:00:00:aa:01";s.TProxy=&collision
 s.Inbounds=append(s.Inbounds,Inbound{Name:"collision",Type:"http",Enabled:true,Listen:"127.0.0.1",Port:tproxyClientPort(collision.IndividualRoutes[0].MAC),Proxy:"local"})
 if _,err=renderStateConfig(s);err==nil{t.Fatal("accepted inbound port collision")}
}


func TestTProxyCurrentWANStatus(t *testing.T) {
 c := TProxySettings{Enabled:true, Outbound:"auto", WANOptions:[]TProxyWANOption{
  {Interface:"eth0", Mode:"manual", Outbound:"first"},
  {Interface:"eth1", Mode:"manual", Outbound:"second"},
  {Interface:"eth0", Mode:"auto-primary", Outbound:"auto"},
 }}
 for _, tc := range []struct{ member, want, status string }{
  {"first","eth0","selected"},{"second","eth1","selected"},{"first","eth0","selected"},{"unknown","","unavailable"},
 } {
  got := tproxyCurrentWANStatus(c,func(path string)(any,error){
   if path!="/proxies/auto"{ t.Fatalf("unexpected path %s",path) }
   return map[string]any{"now":tc.member},nil
  })
  if got.Interface!=tc.want||got.Status!=tc.status{t.Fatalf("%+v: %+v",tc,got)}
 }
 c.Outbound="second"
 got:=tproxyCurrentWANStatus(c,func(path string)(any,error){
  if path!="/proxies/second"{t.Fatalf("unexpected path %s",path)}
  return map[string]any{},nil
 })
 if got.Interface!="eth1"||got.Status!="selected"{t.Fatalf("manual: %+v",got)}
 c.Enabled=false
 got=tproxyCurrentWANStatus(c,func(string)(any,error){t.Fatal("disabled must not query core");return nil,nil})
 if got.Status!="disabled"||got.Interface!=""{t.Fatalf("disabled: %+v",got)}
 c.Enabled=true;c.Outbound="missing"
 got=tproxyCurrentWANStatus(c,func(string)(any,error){t.Fatal("unmapped must not query core");return nil,nil})
 if got.Status!="unmapped"||got.Interface!=""{t.Fatalf("unmapped: %+v",got)}
}
