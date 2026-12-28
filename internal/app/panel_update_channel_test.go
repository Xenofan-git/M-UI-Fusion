package app

import (
 "context"
 "crypto/sha256"
 "path"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "sync/atomic"
 "testing"
 "time"
)

func testPanelChannelState(host string,port int)State{
 return State{Outbounds:[]MihomoOutbound{
  {ID:"node",Kind:"proxy",Type:"http",Name:"Selected",Server:host,Port:port},
  {ID:"other",Kind:"proxy",Type:"http",Name:"Unused",Server:"127.0.0.1",Port:1},
  {ID:"group",Kind:"group",Type:"select",Name:"Balancer",Proxies:[]string{"DIRECT","Selected"},DefaultSelected:"DIRECT"},
 }}
}

func TestPanelChannelCatalogAndConfiguration(t *testing.T){
 state:=testPanelChannelState("127.0.0.1",8080)
 ch:=panelChannels(state.Outbounds)
 if len(ch)!=4||ch[0].Name!="DIRECT"||ch[1].Name!="Balancer"||ch[2].Name!="Selected"||ch[3].Name!="Unused"{t.Fatalf("unexpected catalog: %#v",ch)}
 config,err:=panelChannelConfig(state,"Balancer",18901,"lab-password",map[string]string{"Balancer":"Selected"})
 if err!=nil{t.Fatal(err)}
 s:=string(config)
 for _,want:=range []string{"127.0.0.1","Balancer","Selected","lab-password","default-selected","MATCH,REJECT"}{if !strings.Contains(s,want){t.Fatalf("missing %s",want)}}
 for _,bad:=range []string{"Unused","tproxy","external-controller","tun:"}{if strings.Contains(s,bad){t.Fatalf("unexpected %s in private config",bad)}}
 if _,err:=panelChannelConfig(state,"https://arbitrary.invalid",18901,"test",nil);err==nil{t.Fatal("arbitrary proxy URL accepted")}
 req:=httptest.NewRequest("GET","/api/panel/update?channels=1",nil);rec:=httptest.NewRecorder()
 (&App{}).handlePanelUpdate(rec,req)
 if rec.Code!=200||!strings.Contains(rec.Body.String(),"DIRECT"){t.Fatal("local channel catalog failed",rec.Code,rec.Body.String())}
}
func TestPanelChannelDirectAndEnvironment(t *testing.T){
 t.Setenv("HTTPS_PROXY","http://127.0.0.1:1")
 t.Setenv("HTTP_PROXY","http://127.0.0.1:1")
 t.Setenv("NO_PROXY","*")
 r:=panelChannelRoute{}
 req,_:=http.NewRequest("GET","https://example.invalid",nil)
 if tr:=r.client(time.Second,nil).Transport.(*http.Transport);tr.Proxy!=nil{t.Fatal("direct inherited environment proxy")}
 r.proxy=&url.URL{Scheme:"http",Host:"127.0.0.1:12345",User:url.UserPassword("mui-update","token")}
 client:=r.client(time.Second,nil)
 if got,e:=client.Transport.(*http.Transport).Proxy(req);e!=nil||got.String()!=r.proxy.String(){t.Fatal("explicit route was bypassed")}
 args:=strings.Join(r.updateEnvArgs()," ")
 for _,key:=range []string{"HTTP_PROXY","HTTPS_PROXY","ALL_PROXY","http_proxy","https_proxy","all_proxy"}{if !strings.Contains(args,"--setenv="+key+"="+r.proxy.String()){t.Fatalf("missing %s",key)}}
 if !strings.Contains(args,"--setenv=MUI_GITHUB_PROXY=")||strings.Contains(args,"NO_PROXY=*"){t.Fatal("unexpected proxy fallback")}
}

func TestPanelChannelRealMihomo(t *testing.T){
 core:=os.Getenv("MUI_TEST_MIHOMO");if core==""{t.Skip("isolated Mihomo fixture not configured")}
 var hits atomic.Int32
 origin:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){fmt.Fprint(w,"verified update fixture")}))
 defer origin.Close()
 originAddr:=strings.TrimPrefix(origin.URL,"http://")
 var geoHits atomic.Int32
 var mirrorHits atomic.Int32
 tlsOrigin:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  geoHits.Add(1)
  name:=path.Base(r.URL.Path)
  if r.Host=="github.com"&&name=="geoip.dat"{http.Error(w,"fixture primary unavailable",503);return}
  if r.Host=="fastly.jsdelivr.net"{mirrorHits.Add(1)}
  content:=[]byte("Geo fixture "+strings.TrimSuffix(name,".sha256sum"))
  if strings.HasSuffix(name,".sha256sum"){fmt.Fprintf(w,"%x  %s",sha256.Sum256(content),strings.TrimSuffix(name,".sha256sum"));return}
  w.Write(content)
 }))
 defer tlsOrigin.Close()
 tlsAddr:=strings.TrimPrefix(tlsOrigin.URL,"https://")
 proxy:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  hits.Add(1)
  if r.Method!="CONNECT"{http.Error(w,"unexpected upstream route",http.StatusBadRequest);return}
  target:=originAddr
  if r.Host=="github.com:443"||r.Host=="fastly.jsdelivr.net:443"{target=tlsAddr}
  upstream,e:=net.DialTimeout("tcp",target,2*time.Second);if e!=nil{http.Error(w,"fixture",502);return}
  defer upstream.Close()
  conn,buf,e:=w.(http.Hijacker).Hijack();if e!=nil{return};defer conn.Close()
  fmt.Fprint(buf,"HTTP/1.1 200 Connection Established\r\n\r\n");buf.Flush()
  go io.Copy(upstream,conn)
  io.Copy(conn,upstream)
 }))
 proxyAddr:=strings.TrimPrefix(proxy.URL,"http://")
 host,portStr,_:=net.SplitHostPort(proxyAddr);var port int;fmt.Sscan(portStr,&port)
 state:=testPanelChannelState(host,port)
 l,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{t.Fatal(e)}
 local:=l.Addr().(*net.TCPAddr).Port;l.Close()
 dir:=t.TempDir();config,e:=panelChannelConfig(state,"Balancer",local,"lab-password",map[string]string{"Balancer":"Selected"});if e!=nil{t.Fatal(e)}
 file:=filepath.Join(dir,"config.yaml");if e=os.WriteFile(file,config,0600);e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 cmd:=exec.CommandContext(ctx,core,"-d",dir,"-f",file);if e=cmd.Start();e!=nil{t.Fatal(e)}
 defer func(){cancel();cmd.Wait()}()
 addr:=fmt.Sprintf("127.0.0.1:%d",local)
 deadline:=time.Now().Add(10*time.Second)
 for {c,e:=net.DialTimeout("tcp",addr,200*time.Millisecond);if e==nil{c.Close();break};if time.Now().After(deadline){t.Fatal("isolated core failed to listen")};time.Sleep(100*time.Millisecond)}
 route:=panelChannelRoute{proxy:&url.URL{Scheme:"http",Host:addr,User:url.UserPassword("mui-update","lab-password")}}
 client:=route.client(5*time.Second,nil)
 resp,e:=client.Get(origin.URL);if e!=nil{t.Fatal(e)};body,_:=io.ReadAll(resp.Body);resp.Body.Close()
 if resp.StatusCode!=200||string(body)!="verified update fixture"||hits.Load()==0{t.Fatalf("wrong egress: status %d hits %d",resp.StatusCode,hits.Load())}
 client.CloseIdleConnections()
 // Exercise the actual Geo download function through the isolated Mihomo
 // route: three files, three checksums, and a mirror retry.
 geoClient:=route.client(5*time.Second,officialDownloadRedirect)
 tlsCfg:=tlsOrigin.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
 tlsCfg.ServerName="127.0.0.1"
 geoClient.Transport.(*http.Transport).TLSClientConfig=tlsCfg
 geoDir:=t.TempDir()
 if e=downloadGeoFiles(ctx,geoClient,geoDir);e!=nil{t.Fatal(e)}
 if geoHits.Load()!=7||mirrorHits.Load()!=2{t.Fatalf("unexpected Geo route counts: all=%d mirror=%d",geoHits.Load(),mirrorHits.Load())}
 for _,file:=range geoUpdateFiles{if body,e:=os.ReadFile(filepath.Join(geoDir,file.Name));e!=nil||!strings.HasPrefix(string(body),"Geo fixture "){t.Fatal("missing verified Geo file",file.Name,e)}}
 geoClient.CloseIdleConnections()
 proxy.Close()
 failedGeo:=route.client(time.Second,officialDownloadRedirect)
 failedGeo.Transport.(*http.Transport).TLSClientConfig=tlsCfg
 if e=downloadGeoFiles(ctx,failedGeo,t.TempDir());e==nil{t.Fatal("Geo update unexpectedly fell back to direct")}
 if geoHits.Load()!=7{t.Fatal("failed selected channel reached origin")}

 client=route.client(4*time.Second,nil)
 resp,e=client.Get(origin.URL);if e==nil{resp.Body.Close();if resp.StatusCode==200{t.Fatal("failed selected route silently fell back to direct")}}
}

