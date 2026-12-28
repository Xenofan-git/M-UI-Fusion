package app

import (
 "context"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func TestGeoUpdateProposal(t *testing.T){
 enabled:=false
 state:=defaultState()
 state.RoutingRules=[]MihomoRoutingRule{
  {ID:"present",Type:"GEOSITE",Payload:"KEEP@ads",Target:"DIRECT"},
  {ID:"gone",Type:"GEOSITE",Payload:"lost",Target:"REJECT"},
  {ID:"complex",Type:"AND",Payload:"((DOMAIN,example.org),(OR,((GEOSITE,OLD),(GEOIP,GB))))",Target:"DIRECT"},
  {ID:"disabled",Type:"SRC-GEOIP",Payload:"XX",Target:"DIRECT",Enabled:&enabled},
  {ID:"lan",Type:"GEOIP",Payload:"LAN",Target:"DIRECT"},
  {ID:"match",Type:"MATCH",Target:"DIRECT"},
 }
 b:=defaultMihomoBasics()
 b.BlockIPs=[]string{"private","geoip:GB","geoip:XX"}
 b.BlockDomains=[]string{"geosite:lost","example.org"}
 state.MihomoBasics=&b
 state.TProxy=&TProxySettings{WANOptions:[]TProxyWANOption{{RuleTargets:map[string]string{"DIRECT":"d","REJECT":"r"}}}}
 catalog:=map[geoRef]bool{{"GEOSITE","keep"}:true,{"GEOIP","gb"}:true}
 original:=geoFingerprint(state)
 next,missing,err:=geoProposal(state,catalog);if err!=nil{t.Fatal(err)}
 if len(missing)!=5{t.Fatalf("expected five missing-rule entries: %#v",missing)}
 if len(next.RoutingRules)!=3||next.RoutingRules[0].ID!="present"||next.RoutingRules[1].ID!="lan"||next.RoutingRules[2].ID!="match"{t.Fatalf("wrong remaining rules: %#v",next.RoutingRules)}
 if len(next.MihomoBasics.BlockIPs)!=2||next.MihomoBasics.BlockIPs[0]!="private"||len(next.MihomoBasics.BlockDomains)!=1||next.MihomoBasics.BlockDomains[0]!="example.org"{t.Fatal("wrong basic routing removal")}
 if next.TProxy.WANOptions[0].RuleTargets["REJECT"]!=""||next.TProxy.WANOptions[0].RuleTargets["DIRECT"]!="d"{t.Fatal("unused mapping was not pruned")}
 if geoFingerprint(state)!=original{t.Fatal("preview changed live state")}
}
func TestGeoSwapRollback(t *testing.T){
 dir:=t.TempDir();stage:=t.TempDir()
 for i,file:=range geoUpdateFiles{
  if i!=1{if e:=os.WriteFile(filepath.Join(dir,file.Name),[]byte("old-"+file.Name),0600);e!=nil{t.Fatal(e)}}
  if i!=2{if e:=os.WriteFile(filepath.Join(stage,file.Name),[]byte("new-"+file.Name),0600);e!=nil{t.Fatal(e)}}
 }
 if _,err:=swapGeoFiles(dir,stage);err==nil{t.Fatal("incomplete staging unexpectedly committed")}
 for i,file:=range geoUpdateFiles{body,e:=os.ReadFile(filepath.Join(dir,file.Name));if i==1{if !os.IsNotExist(e){t.Fatal("new file survived rollback")};continue};if e!=nil||string(body)!="old-"+file.Name{t.Fatalf("failed rollback for %s",file.Name)}}
}
func TestGeoPreviewRequiresConfirmationAndDetectsStaleRules(t *testing.T){
 m:=&CoreManager{dataDir:t.TempDir(),state:defaultState()}
 dir,err:=os.MkdirTemp(m.dataDir,".geo-update-");if err!=nil{t.Fatal(err)}
 m.geoPending=&geoUpdatePreview{ID:"test",Dir:dir,Expires:time.Now().Add(time.Minute),Fingerprint:geoFingerprint(m.state),Missing:[]geoMissingRule{{Rule:"GEOSITE,lost",Categories:[]geoRef{{"GEOSITE","lost"}}}}}
 if err:=m.applyGeoPreview(context.Background(),"test",false);err==nil||m.geoPending==nil{t.Fatal("unconfirmed deletion accepted or preview lost")}
 m.state.RoutingRules=[]MihomoRoutingRule{{ID:"new",Type:"MATCH",Target:"REJECT"}}
 if err:=m.applyGeoPreview(context.Background(),"test",true);err==nil||!strings.Contains(err.Error(),"changed"){t.Fatalf("stale preview accepted: %v",err)}
 if m.geoPending!=nil{t.Fatal("stale preview survived")}
 a:=&App{manager:m}
 for _,header:=range []bool{false,true}{
  req:=httptest.NewRequest(http.MethodPost,"/api/geofiles/update",strings.NewReader(`{"action":"cancel","id":"test"}`))
  if header{req.Header.Set("Content-Type","application/json");req.Header.Set("X-MUI-Geo-Update","1")}
  out:=httptest.NewRecorder();a.handleGeoUpdateTransaction(out,req)
  want:=http.StatusForbidden;if header{want=http.StatusOK};if out.Code!=want{t.Fatalf("got %d, want %d",out.Code,want)}
 }
}
func TestGeoMetaCatalogFixture(t *testing.T){
 path:=os.Getenv("MUI_TEST_MMDB");if path==""{t.Skip("MaxMind fixture not configured")}
 got,err:=geoMetaCatalog(context.Background(),path,map[string]bool{"gb":true,"de":true,"not-a-real-category":true});if err!=nil{t.Fatal(err)}
 if !got["gb"]||!got["de"]||got["not-a-real-category"]{t.Fatal(fmt.Sprint(got))}
}

func TestGeoConfirmedApplyAndCancel(t *testing.T){
 m:=&CoreManager{dataDir:t.TempDir(),state:defaultState()}
 m.state.Settings.CorePath="" // offline fixture; no service is started
 m.state.RoutingRules=[]MihomoRoutingRule{{ID:"gone",Type:"GEOSITE",Payload:"lost",Target:"REJECT"},{ID:"match",Type:"MATCH",Target:"DIRECT"}}
 for _,file:=range geoUpdateFiles{if err:=os.WriteFile(filepath.Join(m.dataDir,file.Name),[]byte("old-"+file.Name),0600);err!=nil{t.Fatal(err)}}
 prep:=func(id string)*geoUpdatePreview{
  stage,err:=os.MkdirTemp(m.dataDir,".geo-update-");if err!=nil{t.Fatal(err)}
  hashes:=map[string]string{}
  for _,file:=range geoUpdateFiles{path:=filepath.Join(stage,file.Name);if err:=os.WriteFile(path,[]byte("new-"+file.Name),0600);err!=nil{t.Fatal(err)};digest,err:=fileSHA256(path);if err!=nil{t.Fatal(err)};hashes[file.Name]=digest}
  catalog:=map[geoRef]bool{}
  _,missing,err:=geoProposal(m.state,catalog);if err!=nil{t.Fatal(err)}
  return &geoUpdatePreview{ID:id,Dir:stage,Expires:time.Now().Add(time.Minute),Fingerprint:geoFingerprint(m.state),Missing:missing,Catalog:catalog,Hashes:hashes}
 }
 p:=prep("cancel");m.geoPending=p
 a:=&App{manager:m}
 req:=httptest.NewRequest(http.MethodPost,"/api/geofiles/update",strings.NewReader(`{"action":"cancel","id":"cancel"}`));req.Header.Set("Content-Type","application/json");req.Header.Set("X-MUI-Geo-Update","1")
 rec:=httptest.NewRecorder();a.handleGeoUpdateTransaction(rec,req)
 if rec.Code!=200||m.geoPending!=nil{t.Fatal("cancel did not complete")}
 if _,err:=os.Stat(p.Dir);!os.IsNotExist(err){t.Fatal("cancel did not delete candidate")}
 if len(m.state.RoutingRules)!=2{t.Fatal("cancel changed rules")}
 m.geoPending=prep("approve")
 if err:=m.applyGeoPreview(context.Background(),"approve",true);err!=nil{t.Fatal(err)}
 if len(m.state.RoutingRules)!=1||m.state.RoutingRules[0].ID!="match"{t.Fatal("approved apply did not preserve MATCH only")}
 for _,file:=range geoUpdateFiles{
  got,err:=os.ReadFile(filepath.Join(m.dataDir,file.Name));if err!=nil||string(got)!="new-"+file.Name{t.Fatal("missing updated file",file.Name)}
  got,err=os.ReadFile(filepath.Join(m.dataDir,file.Name+".backup"));if err!=nil||string(got)!="old-"+file.Name{t.Fatal("missing backup",file.Name)}
 }
 if _,err:=os.Stat(filepath.Join(m.dataDir,"state.json"));err!=nil{t.Fatal("updated routing state not saved",err)}
}


func TestGeoChannelInventoryAndRejectUnknown(t *testing.T){
 m:=&CoreManager{dataDir:t.TempDir(),state:defaultState()}
 a:=&App{manager:m}
 req:=httptest.NewRequest(http.MethodGet,"/api/geofiles/update?channels=1",nil)
 out:=httptest.NewRecorder();a.handleGeoUpdateTransaction(out,req)
 if out.Code!=200||!strings.Contains(out.Body.String(),"DIRECT"){t.Fatal(out.Code,out.Body.String())}
 req=httptest.NewRequest(http.MethodPost,"/api/geofiles/update",strings.NewReader("{\"action\":\"prepare\",\"channel\":\"http://invalid.example\"}"))
 req.Header.Set("Content-Type","application/json");req.Header.Set("X-MUI-Geo-Update","1")
 out=httptest.NewRecorder();a.handleGeoUpdateTransaction(out,req)
 if out.Code!=http.StatusBadRequest||!strings.Contains(out.Body.String(),"unknown Geo download channel"){t.Fatal(out.Code,out.Body.String())}
 entries,err:=os.ReadDir(m.dataDir);if err!=nil||len(entries)!=0{t.Fatal("invalid channel started staging",err)}
}
