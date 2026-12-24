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
