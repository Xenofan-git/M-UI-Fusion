package app

import (
	"encoding/json"
 "fmt"
 "net"
 "os/exec"
 "time"
 "bufio"
	"os"
	"strings"
	"testing"
)

func TestTProxyRulesAreScoped(t *testing.T) {
	c := TProxySettings{Enabled: true, Interface: "wlan0", Subnet: "10.42.6.0/24", Clients: []string{"02:12:34:56:78:90"}}
	r := tproxyRules(c, false)
	for _, s := range []string{`iifname "wlan0" ether saddr { 02:12:34:56:78:90 } ip saddr 10.42.6.0/24`, `tproxy ip to 127.0.0.1:17893`, `meta l4proto { tcp, udp }`, `meta nfproto ipv6 counter drop`, `ip daddr @local4 return`, `100.64.0.0/10`, `counter drop`} {
		if !strings.Contains(r, s) {
			t.Errorf("missing %s", s)
		}
	}
	for _, s := range []string{"flush ruleset", "hook output", "tailscale0", "eth0", "delete table"} {
		if strings.Contains(r, s) {
			t.Errorf("unexpected %s", s)
		}
	}
	if !strings.HasPrefix(tproxyRules(c, true), "delete table inet "+tproxyTable+"\n") {
		t.Fatal("replacement does not target owned table")
	}
	if path := os.Getenv("MUI_TPROXY_RULES_FIXTURE"); path != "" {
		if err := os.WriteFile(path, []byte(r), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTProxyOneArmRules(t *testing.T) {
 c:=TProxySettings{Enabled:true,Interface:"eth0",Subnet:"192.168.1.0/24",OneArm:true,Gateway:"192.168.1.1"}
 r:=tproxyRules(c,false)
 for _,want:=range []string{`iifname "eth0" ip saddr 192.168.1.0/24 ip saddr != 192.168.1.1 jump intercept`,`iifname "eth0" ip saddr 192.168.1.0/24 meta nfproto ipv4 jump guard4`,`fib daddr type local return`,`ip daddr @local4 return`,`counter drop`} {
  if !strings.Contains(r,want) {t.Errorf("missing %q",want)}
 }
 if strings.Contains(r,"hook output") || strings.Contains(r,"flush ruleset") {t.Fatal("unexpected host rule")}
 c.OneArm=false
 if strings.Contains(tproxyRules(c,false),"ip saddr !=") {t.Fatal("legacy rules modified")}
}

// Runs only inside the disposable native Linux network namespace prepared by
// tests/tproxy-netns.sh. It does not touch interfaces or rules of the host.
func TestTProxyIsolatedRealMihomo(t *testing.T) {
	if os.Getenv("MUI_TPROXY_INTEGRATION") != "1" {
		t.Skip("requires explicit isolated netns")
	}
	current, e1 := os.Readlink("/proc/self/ns/net")
	host, e2 := os.Readlink("/proc/1/ns/net")
	if e1 != nil || e2 != nil || current == host {
		t.Fatal("refusing to run on host network")
	}
	core := os.Getenv("MUI_TPROXY_MIHOMO")
	client := os.Getenv("MUI_TPROXY_CLIENT_PID")
 origin:=os.Getenv("MUI_TPROXY_ORIGIN_PID")
	if core == "" || client == "" {
		t.Fatal("fixture missing")
	}
	dir := t.TempDir()
	m := &CoreManager{dataDir: dir, state: defaultState()}
	m.state.Settings.CorePath = core
	m.state.Settings.APIAddress = "127.0.0.1:29093"
	m.state.RoutingRules = []MihomoRoutingRule{{Type: "MATCH", Target: "DIRECT"}}
 oneArm:=os.Getenv("MUI_TPROXY_ONEARM")=="1"
 if oneArm {
  m.state.Outbounds=[]MihomoOutbound{
   {ID:"fixture",Name:"test-exit",Kind:"proxy",Type:"socks5",Server:"10.77.44.254",Port:1080,UDP:true},
   {ID:"fixture2",Name:"test-exit-alt",Kind:"proxy",Type:"socks5",Server:"10.77.44.254",Port:1081,UDP:true},
   {ID:"fixture3",Name:"test-auto",Kind:"group",Type:"fallback",Proxies:[]string{"test-exit","test-exit-alt"},Interval:3,Timeout:1500,TestURL:"http://198.18.44.2/health"},
   {ID:"fixture4",Name:"test-russia",Kind:"proxy",Type:"socks5",Server:"10.77.44.254",Port:1080,UDP:true},
   {ID:"fixture5",Name:"test-russia-auto",Kind:"group",Type:"select",Proxies:[]string{"test-russia","test-exit-alt"}},
  }
  // Deliberately reject the ordinary routing policy. Both TCP and UDP can
  // succeed only if the TProxy listener uses its dedicated outbound.
  m.state.RoutingRules=[]MihomoRoutingRule{{Type:"DOMAIN-SUFFIX",Payload:"rp5.ru",Target:"test-russia"},{Type:"MATCH",Target:"REJECT"}}
 }
	if err := m.saveLocked(); err != nil {
		t.Fatal(err)
	}
	if err := m.startCore(); err != nil {
		t.Fatal(err)
	}
	defer m.stopCore()
	c := TProxySettings{Enabled: true, Interface: "lablan", Subnet: "10.77.44.0/24"}
 if oneArm {
  if err:=tproxyValidateNetwork(c);err==nil {t.Fatal("WAN permitted without explicit opt-in")}
  c.OneArm,c.Gateway,c.Outbound=true,"10.77.44.254","test-exit"
  c.WANOptions=[]TProxyWANOption{
   {Interface:"lablan",Mode:"manual",Outbound:"test-exit",LocalClientRoutes:true,RuleTargets:map[string]string{"test-russia":"test-russia"}},
   {Interface:"labbackup",Mode:"manual",Outbound:"test-exit-alt",RuleTargets:map[string]string{"test-russia":"test-exit-alt"}},
   {Interface:"lablan",Mode:"auto-primary",Outbound:"test-auto",RuleTargets:map[string]string{"test-russia":"test-russia-auto"}},
  }
 }
	defer func() { c.Enabled = false; _ = m.applyTProxy(c) }()
	probe := func(proto string, want bool) {
		script := `import socket,sys
p=sys.argv[1]
s=socket.socket(socket.AF_INET,socket.SOCK_STREAM if p=="tcp" else socket.SOCK_DGRAM)
s.settimeout(3)
s.connect(("198.18.44.2",18080))
s.sendall(b"gateway-test")
assert s.recv(1024)==b"gateway-test"
`
		out, err := tproxyCmd("", "nsenter", "-t", client, "-n", "python3", "-c", script, proto)
		if (err == nil) != want {
			t.Fatalf("probe %s expected %v, err=%v output=%s", proto, want, err, out)
		}
	}
	t.Log("baseline before enable")
	probe("tcp", true)
	if _,err:=tproxyCmd("","nft","add","table","inet","hrcore_tproxy_v1");err!=nil{t.Fatal(err)}
	if err:=m.applyTProxy(c);err==nil{t.Fatal("HydraRoute ownership did not block M-UI")}
	if m.tproxySnapshot().Enabled {t.Fatal("conflict changed settings")}
	if _,err:=tproxyCmd("","nft","delete","table","inet","hrcore_tproxy_v1");err!=nil{t.Fatal(err)}
	if _,err:=tproxyCmd("","ip","-4","route","add","local","0.0.0.0/0","dev","lo","table","20436");err!=nil{t.Fatal(err)}
	if err:=m.applyTProxy(c);err==nil{t.Fatal("pending HydraRoute policy did not block M-UI")}
	if _,err:=tproxyCmd("","ip","-4","route","del","local","0.0.0.0/0","dev","lo","table","20436");err!=nil{t.Fatal(err)}
	if err := m.applyTProxy(c); err != nil {
		t.Fatal(err)
	}
	if err := m.tproxyVerify(); err != nil {
		t.Fatal(err)
	}
	t.Log("after enable")
 httpProbe:=func(host,target,inbound string){
   sample:=struct{host,target string}{host,target}
   script:=`import socket,sys,time
s=socket.socket();s.settimeout(5);s.connect(("198.18.44.2",80))
s.sendall(("GET / HTTP/1.1\r\nHost: "+sys.argv[1]+"\r\nConnection: keep-alive\r\n\r\n").encode())
assert b"200 OK" in s.recv(4096)
print("ready",flush=True);time.sleep(15)
`
   cmd:=exec.Command("nsenter","-t",client,"-n","python3","-c",script,sample.host);out,e:=cmd.StdoutPipe();if e!=nil{t.Fatal(e)}
   if e=cmd.Start();e!=nil{t.Fatal(e)}
   scanner:=bufio.NewScanner(out);if !scanner.Scan()||scanner.Text()!="ready"{cmd.Wait();t.Fatal("HTTP synthetic probe failed")}
   matched:=false
   for deadline:=time.Now().Add(3*time.Second);time.Now().Before(deadline);time.Sleep(100*time.Millisecond){
    raw,e:=m.coreGet("/connections");if e!=nil{continue}
    b,_:=json.Marshal(raw)
    var conn struct{Connections []struct{Metadata struct{Host string; SniffHost string; DestinationIP string; InboundName string};Chains []string}}
    _=json.Unmarshal(b,&conn)
    for _,v:=range conn.Connections{if (inbound!=""&&v.Metadata.InboundName==inbound||inbound==""&&(v.Metadata.Host==sample.host||v.Metadata.SniffHost==sample.host))&&v.Metadata.DestinationIP=="198.18.44.2"{for _,chain:=range v.Chains{matched=matched||chain==sample.target}}}
    if matched{break}
   }
   _=cmd.Process.Kill();_ = cmd.Wait()
   if !matched{t.Fatalf("sniffed HTTP route not observed: %s -> %s",sample.host,sample.target)}
 }
 if oneArm{
  httpProbe("rp5.ru","test-russia","")
  httpProbe("unknown.example","test-exit","")
  t.Log("pure-IP HTTP domain sniffing and scoped Russia/catch-all routing verified")
 }
	state, err := tproxyHostInspect()
	if err != nil || state.ruleIface != "lablan" {
		t.Fatalf("policy must be ingress-scoped: %+v %v", state, err)
	}
	probe("tcp", true)
	probe("udp", true)
	out, err := tproxyCmd("", "nft", "-j", "list", "chain", "inet", tproxyTable, "intercept")
	if err != nil || !strings.Contains(string(out), "counter") {
		t.Fatalf("nft counters unavailable: %v %s", err, out)
	}
	// Look for actual captured packets in the TProxy rule, not just an open port.
	var nft struct {
		Nftables []map[string]json.RawMessage `json:"nftables"`
	}
	if err := json.Unmarshal(out, &nft); err != nil {
		t.Fatal(err)
	}
	seen := false
	for _, entry := range nft.Nftables {
		var rule struct {
			Expr []map[string]json.RawMessage `json:"expr"`
		}
		if raw := entry["rule"]; raw != nil && json.Unmarshal(raw, &rule) == nil {
			for _, expr := range rule.Expr {
				if b := expr["counter"]; b != nil {
					var cnt struct {
						Packets uint64 `json:"packets"`
					}
					if json.Unmarshal(b, &cnt) == nil && cnt.Packets > 0 {
						seen = true
					}
				}
			}
		}
	}
	if !seen {
		t.Fatal("traffic did not increment TProxy interception counter")
	}
	// Reconfiguration can reuse running core and owned table.
	if err := m.applyTProxy(c); err != nil {
		t.Fatal(err)
	}
	if oneArm {
  macA,macB:="02:00:00:00:44:01","02:00:00:00:44:02"
  c.IndividualRoutes=[]TProxyIndividualRoute{{MAC:macA,Name:"fixture A",Outbound:"test-russia"},{MAC:macB,Name:"fixture B",Outbound:"DIRECT"}}
  collision,e:=net.Listen("tcp",fmt.Sprintf("127.0.0.1:%d",tproxyClientPort(macA)));if e!=nil{t.Fatal(e)}
  if e=m.applyTProxy(c);e==nil{collision.Close();t.Fatal("accepted foreign listener port")}
  collision.Close()
  if len(m.tproxySnapshot().IndividualRoutes)!=0||m.tproxyVerify()!=nil{t.Fatal("failed listener activation did not roll back")}
  if err:=m.applyTProxy(c);err!=nil{t.Fatal("configure MAC routes",err)}
  saved:=&CoreManager{dataDir:dir,state:defaultState()};if e:=saved.load();e!=nil{t.Fatal(e)}
  if len(saved.state.TProxy.IndividualRoutes)!=2||saved.state.TProxy.IndividualRoutes[0].Name!="fixture A"{t.Fatal("saved MAC routes not restored")}

  httpProbe("unknown.example","test-russia",tproxyClientListenerName(macA))
  probe("tcp",true);probe("udp",true)
  // An identical Ethernet source on a different ingress must not increment
  // the individual capture counter; verify actual switched traffic.
  captureLine:=func()string{
   out,e:=tproxyCmd("","nft","list","chain","inet",tproxyTable,"intercept");if e!=nil{t.Fatal(e)}
   for _,line:=range strings.Split(string(out),"\n"){if strings.Contains(line,macA)&&strings.Contains(line,"tproxy"){return line}}
   t.Fatal("missing individual capture rule");return ""
  }
  before:=captureLine()
  offIngress:=`import socket
for typ in (socket.SOCK_STREAM,socket.SOCK_DGRAM):
 s=socket.socket(socket.AF_INET,typ);s.settimeout(3);s.bind(("10.78.44.2",0));s.connect(("198.18.44.2",18080));s.sendall(b"other-ingress");assert s.recv(1024)==b"other-ingress";s.close()
`
  if out,e:=tproxyCmd("","nsenter","-t",client,"-n","python3","-c",offIngress);e!=nil{t.Fatalf("off-ingress probe: %s %v",out,e)}
  if after:=captureLine();after!=before{t.Fatal("MAC rule intercepted wrong ingress")}

  switchClient:=func(mac,ip string){
   cmds:=[][]string{{"ip","link","set","cl0","down"},{"ip","link","set","cl0","address",mac},{"ip","addr","flush","dev","cl0"},{"ip","addr","add",ip+"/24","dev","cl0"},{"ip","link","set","cl0","up"},{"ip","route","replace","default","via","10.77.44.1"}}
   for _,args:=range cmds{if out,e:=tproxyCmd("","nsenter",append([]string{"-t",client,"-n"},args...)...);e!=nil{t.Fatalf("client change %v: %s %v",args,out,e)}}
   _,_=tproxyCmd("","ip","neigh","flush","dev","lablan")
   // Both endpoints on this bridge may have cached the previous synthetic
   // MAC for the reused IP. Refresh fixture ARP, not production policy.
   if origin==""{t.Fatal("origin fixture missing")}
   if out,e:=tproxyCmd("","nsenter","-t",origin,"-n","ip","neigh","flush","dev","br0");e!=nil{t.Fatalf("fixture origin ARP: %s %v",out,e)}
   if out,e:=tproxyCmd("","nsenter","-t",client,"-n","ping","-c","1","-W","1","10.77.44.1");e!=nil{t.Fatalf("local management unreachable: %s %v",out,e)}
  }
  switchClient(macA,"10.77.44.3");httpProbe("unknown.example","test-russia",tproxyClientListenerName(macA));probe("udp",true)
  switchClient(macB,"10.77.44.2");httpProbe("rp5.ru","DIRECT",tproxyClientListenerName(macB));probe("udp",true)
  switchClient(macA,"10.77.44.2")
  // Delegated manual WAN must ignore the persisted individual M-UI rules.
  next:=c;next.Outbound="test-exit-alt";next.WANOptions=nil;next.IndividualRoutes=nil
  if err:=m.applyTProxy(next);err!=nil{t.Fatal("switch to delegated WAN",err)}
  c=m.tproxySnapshot()
  if len(c.IndividualRoutes)!=2||len(activeTProxyClientRoutes(c))!=0{t.Fatal("delegated mode changed saved routes")}
  httpProbe("unknown.example","test-exit-alt",tproxyListenerName)
  probe("udp",true)
  t.Log("MAC routes survive DHCP/IP reuse, separate MACs, DIRECT, TCP/UDP and delegated manual mode")
  next=c;next.Outbound="test-auto";next.WANOptions=nil;next.IndividualRoutes=nil
  if err:=m.applyTProxy(next);err!=nil{t.Fatal("switch to automatic mode",err)}
  c=m.tproxySnapshot()
  if len(c.WANOptions)!=3 || c.Outbound!="test-auto"{t.Fatal("WAN mode or mappings not preserved")}
  probe("tcp",true);probe("udp",true)
  go m.monitorTProxy()
  awaitMode:=func(member,category string){
   deadline:=time.Now().Add(25*time.Second)
   for time.Now().Before(deadline){
    master,e:=m.coreGet("/proxies/test-auto");rule,e2:=m.coreGet("/proxies/test-russia-auto")
    a,e3:=m.coreGet("/proxies/"+tproxyClientSelectorName("test-russia"));b,e4:=m.coreGet("/proxies/"+tproxyClientSelectorName("DIRECT"))
    targetA,targetB:="test-russia","DIRECT";if member=="test-exit-alt"{targetA,targetB=member,member}
    if e==nil && e2==nil && e3==nil && e4==nil && master.(map[string]any)["now"]==member && rule.(map[string]any)["now"]==category && a.(map[string]any)["now"]==targetA && b.(map[string]any)["now"]==targetB{return}
    time.Sleep(250*time.Millisecond)
   }
   t.Fatalf("master and rule selector did not converge to %s / %s",member,category)
  }
  awaitMode("test-exit","test-russia")
  if out,e:=tproxyCmd("","nft","add","table","inet","lab_block");e!=nil{t.Fatalf("fixture block: %s %v",out,e)}
  defer tproxyCmd("","nft","delete","table","inet","lab_block")
  if out,e:=tproxyCmd("","nft","add","chain","inet","lab_block","output","{ type filter hook output priority 0; policy accept; }");e!=nil{t.Fatalf("fixture chain: %s %v",out,e)}
  if out,e:=tproxyCmd("","nft","add","rule","inet","lab_block","output","ip","daddr","10.77.44.254","tcp","dport","1080","reject");e!=nil{t.Fatalf("fixture reject: %s %v",out,e)}
  awaitMode("test-exit-alt","test-exit-alt")
  httpProbe("unknown.example","test-exit-alt",tproxyClientListenerName(macA))
  probe("tcp",true);probe("udp",true)
  if out,e:=tproxyCmd("","nft","flush","chain","inet","lab_block","output");e!=nil{t.Fatalf("fixture recovery: %s %v",out,e)}
  awaitMode("test-exit","test-russia")
  httpProbe("unknown.example","test-russia",tproxyClientListenerName(macA))
  t.Log("automatic master and category selection failover and failback verified")
  t.Log("real dedicated outbound selection and implicit mapping preservation verified")
  // Explicit disable must preserve profiles and remove listeners while core runs.
  next=c;next.Enabled=false
  if err:=m.applyTProxy(next);err!=nil{t.Fatal("disable MAC policy",err)}
  if len(m.tproxySnapshot().IndividualRoutes)!=2{t.Fatal("disabled policy lost MAC settings")}
  sockets,e:=tproxyCmd("","ss","-H","-lntu");if e!=nil||strings.Contains(string(sockets),fmt.Sprintf("127.0.0.1:%d",tproxyClientPort(macA)))||strings.Contains(string(sockets),fmt.Sprintf("127.0.0.1:%d",tproxyClientPort(macB))){t.Fatal("disabled MAC listeners remain")}
  if err:=m.applyTProxy(c);err!=nil{t.Fatal("restore MAC policy",err)}
  // Remove all routes and verify no stale nft rules or listeners.
  next=c;next.IndividualRoutes=[]TProxyIndividualRoute{}
  if err:=m.applyTProxy(next);err!=nil{t.Fatal("remove individual routes",err)}
  c=m.tproxySnapshot()
  if len(c.IndividualRoutes)!=0{t.Fatal("routes not removed")}
  httpProbe("unknown.example","test-exit",tproxyListenerName)
  out,e:=tproxyCmd("","nft","list","chain","inet",tproxyTable,"intercept");if e!=nil||strings.Contains(string(out),macA)||strings.Contains(string(out),macB){t.Fatal("stale MAC capture")}
  sockets,e=tproxyCmd("","ss","-H","-lntu");if e!=nil||strings.Contains(string(sockets),fmt.Sprintf("127.0.0.1:%d",tproxyClientPort(macA)))||strings.Contains(string(sockets),fmt.Sprintf("127.0.0.1:%d",tproxyClientPort(macB))){t.Fatal("stale MAC listeners")}

 }
 if err := m.stopCore(); err != nil {
		t.Fatal(err)
	}
	probe("tcp", false)
	c.Enabled = false
	if err := m.applyTProxy(c); err != nil {
		t.Fatal(err)
	}
 if oneArm {
  if out,e:=tproxyCmd("","nsenter","-t",origin,"-n","ip","neigh","flush","dev","br0");e!=nil{t.Fatalf("fixture final ARP: %s %v",out,e)}
 }
 t.Log("after final disable")
 probe("tcp", true)
 probe("udp", true)
 if _, err := tproxyCmd("", "nft", "list", "table", "inet", "lab_neighbor"); err != nil {
		t.Fatal("neighbor table changed", err)
	}
	if state, err := tproxyHostInspect(); err != nil || state.ownTable || state.exactRoute || state.exactRule {
		t.Fatalf("residual network settings: %+v %v", state, err)
	}
	t.Log("real TCP and UDP intercepted, fail-closed while core stopped, neighbor preserved, disable restored normal forwarding")
}
