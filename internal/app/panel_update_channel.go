package app

import (
 "context"
 "crypto/rand"
 "encoding/hex"
 "fmt"
 "net"
 "net/http"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "time"
)

type panelChannel struct {
 Name string `json:"name"`
 Kind string `json:"kind"`
}

func panelChannels(items []MihomoOutbound) []panelChannel {
 result:=[]panelChannel{{Name:"DIRECT",Kind:"direct"}}
 for _,kind:=range []string{"group","proxy"} {
  for _,item:=range items {
   if item.Kind!=kind || item.Name=="" || item.Name=="DIRECT" || containsString([]string{"reject","reject-drop","dns","pass","pass-rule"},strings.ToLower(item.Type)) {continue}
   result=append(result,panelChannel{Name:item.Name,Kind:kind})
  }
 }
 return result
}

// The update proxy is a separate, short-lived native Mihomo instance with a
// single authenticated loopback HTTP listener. No changes to the live core's
// selectors, routes, inbounds, or configuration.
func panelChannelConfig(state State,target string,port int,password string,active map[string]string) ([]byte,error) {
 valid:=false
 for _,c:=range panelChannels(state.Outbounds) {if c.Name==target&&c.Kind!="direct"{valid=true}}
 if !valid {return nil,fmt.Errorf("unknown update channel")}
 items,err:=normalizeMihomoOutbounds(state.Outbounds);if err!=nil{return nil,err}
 basics:=effectiveMihomoBasics(state)
 proxies,groups,_,err:=compileMihomoBasics(basics,items,nil);if err!=nil{return nil,err}
 byName:=map[string]map[string]any{}
 isGroup:=map[string]bool{}
 for _,p:=range proxies {if n,ok:=p["name"].(string);ok{byName[n]=p}}
 for _,g:=range groups {if n,ok:=g["name"].(string);ok{byName[n]=g;isGroup[n]=true}}
 needed:=map[string]bool{}
 var visit func(string) error
 visit=func(name string)error{
  if needed[name]{return nil}
  if name=="DIRECT"||name=="REJECT"||name=="REJECT-DROP"||name=="PASS"||name=="PASS-RULE"||name=="COMPATIBLE"{return nil}
  node,ok:=byName[name];if !ok{return fmt.Errorf("update channel dependency unavailable")}
  needed[name]=true
  if dial,ok:=node["dialer-proxy"].(string);ok&&dial!=""{if err:=visit(dial);err!=nil{return err}}
  if isGroup[name]{
   // This UI stores subscription members as ordinary named outbounds.
   // Dynamic external providers are not copied into the isolated updater.
   if node["use"]!=nil||node["include-all"]==true||node["include-all-proxies"]==true||node["include-all-providers"]==true{return fmt.Errorf("update channel uses unsupported external provider")}
   switch members:=node["proxies"].(type){
   case []string: for _,v:=range members{if err:=visit(v);err!=nil{return err}}
   case []any: for _,v:=range members{n,ok:=v.(string);if !ok{return fmt.Errorf("invalid update channel member")};if err:=visit(n);err!=nil{return err}}
   default: return fmt.Errorf("update channel group has no members")
   }
  }
  return nil
 }
 if err:=visit(target);err!=nil{return nil,err}
 selectedProxies,selectedGroups:=[]map[string]any{},[]map[string]any{}
 for _,p:=range proxies{if n,_:=p["name"].(string);needed[n]{selectedProxies=append(selectedProxies,p)}}
 for _,g:=range groups{
  n,_:=g["name"].(string);if !needed[n]{continue}
  if g["type"]=="select" && active[n]!=""{
   copy:=map[string]any{};for k,v:=range g{copy[k]=v}
   switch members:=g["proxies"].(type){
   case []string: for _,v:=range members{if v==active[n]{copy["default-selected"]=v}}
   case []any: for _,v:=range members{if v==active[n]{copy["default-selected"]=v}}
   }
   g=copy
  }
  selectedGroups=append(selectedGroups,g)
 }
 return marshalYAML(map[string]any{
  "allow-lan":false,"bind-address":"127.0.0.1","mode":"rule","log-level":"silent","ipv6":basics.IPv6,
  "proxies":selectedProxies,"proxy-groups":selectedGroups,"rules":[]string{"MATCH,REJECT"},
  "listeners":[]map[string]any{{"name":"mui-update","type":"mixed","listen":"127.0.0.1","port":port,"udp":false,"proxy":target,"users":[]map[string]any{{"username":"mui-update","password":password}}}},
 })
}

type panelChannelRoute struct { proxy *url.URL; unit string; dir string }

func (r panelChannelRoute) stop(){
 if r.unit!="" {ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel();_ =exec.CommandContext(ctx,"systemctl","stop",r.unit).Run()}
 if r.dir!=""{_ =os.RemoveAll(r.dir)}
}
func (r panelChannelRoute) client(timeout time.Duration, redirect func(*http.Request,[]*http.Request)error)*http.Client{
 tr:=http.DefaultTransport.(*http.Transport).Clone()
 tr.Proxy=nil
 if r.proxy!=nil{tr.Proxy=http.ProxyURL(r.proxy)}
 return &http.Client{Timeout:timeout,Transport:tr,CheckRedirect:redirect}
}

// Explicitly clear inherited environment proxies, including no_proxy bypasses.
// For a selected route every downloader in the updater inherits the same
// authenticated loopback HTTP CONNECT proxy. No fallback to the direct path.
func (r panelChannelRoute) updateEnvArgs()[]string{
 proxy:=""; if r.proxy!=nil{proxy=r.proxy.String()}
 args:=[]string{}
 for _,key:=range []string{"HTTP_PROXY","HTTPS_PROXY","ALL_PROXY","http_proxy","https_proxy","all_proxy"}{args=append(args,"--setenv="+key+"="+proxy)}
 for _,key:=range []string{"NO_PROXY","no_proxy"}{args=append(args,"--setenv="+key+"=127.0.0.1,localhost,::1")}
 return append(args,"--setenv=MUI_GITHUB_PROXY=")
}
func (a *App) startPanelChannel(ctx context.Context, target string)(route panelChannelRoute,err error){
 if target==""||target=="DIRECT"{return route,nil}
 if a.manager==nil||!nativePanelUpdateSupported(ctx){return route,fmt.Errorf("selected update channel requires a native Linux installation")}
 a.manager.mu.Lock()
 state:=a.manager.state
 state.Outbounds=append([]MihomoOutbound(nil),state.Outbounds...)
 a.manager.mu.Unlock()
 active:=map[string]string{}
 if data,e:=a.manager.coreGet("/proxies");e==nil{
  if root,ok:=data.(map[string]any);ok{if nodes,ok:=root["proxies"].(map[string]any);ok{for n,v:=range nodes{if p,ok:=v.(map[string]any);ok{if now,ok:=p["now"].(string);ok{active[n]=now}}}}}
 }
 core:=state.Settings.CorePath
 if !filepath.IsAbs(core){return route,fmt.Errorf("Mihomo executable unavailable")}
 if info,e:=os.Stat(core);e!=nil||!info.Mode().IsRegular()||info.Mode().Perm()&0111==0{return route,fmt.Errorf("Mihomo executable unavailable")}
 var secret [16]byte
 if _,err=rand.Read(secret[:]);err!=nil{return}
 password:=hex.EncodeToString(secret[:])
 l,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{return route,fmt.Errorf("cannot allocate update proxy")}
 port:=l.Addr().(*net.TCPAddr).Port
 _=l.Close()
 config,e:=panelChannelConfig(state,target,port,password,active);if e!=nil{return route,e}
 dir,e:=os.MkdirTemp("/run","mui-panel-channel-");if e!=nil{return route,fmt.Errorf("cannot create update proxy runtime")}
 route.dir=dir
 // Always clean failed/cancelled checks, including a service which starts late.
 defer func(){if err!=nil{route.stop()}}()
 file:=filepath.Join(dir,"config.yaml")
 if err=os.WriteFile(file,config,0600);err!=nil{return}
 route.unit="mui-panel-channel-"+password[:16]+".service"
 args:=[]string{"--quiet","--collect","--unit="+route.unit,"--property=Type=exec","--property=UMask=0077","--property=RuntimeMaxSec=15min","--property=StandardOutput=null","--property=StandardError=null","--property=ExecStopPost=/usr/bin/rm -rf -- "+dir,"--",core,"-d",dir,"-f",file}
 start,cancel:=context.WithTimeout(ctx,5*time.Second);defer cancel()
 if e=exec.CommandContext(start,"systemd-run",args...).Run();e!=nil{return route,fmt.Errorf("cannot start isolated update proxy")}
 address:=fmt.Sprintf("127.0.0.1:%d",port)
 deadline:=time.Now().Add(5*time.Second)
 for time.Now().Before(deadline){
  if ctx.Err()!=nil{return route,ctx.Err()}
  conn,e:=net.DialTimeout("tcp",address,250*time.Millisecond);if e==nil{conn.Close();route.proxy=&url.URL{Scheme:"http",Host:address,User:url.UserPassword("mui-update",password)};return route,nil}
  time.Sleep(100*time.Millisecond)
 }
 return route,fmt.Errorf("selected update channel did not start")
}

