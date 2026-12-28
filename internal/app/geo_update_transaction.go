package app

import (
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "time"
 "github.com/oschwald/maxminddb-golang"
)

type geoRef struct { Kind string `json:"kind"`; Name string `json:"name"` }
type geoMissingRule struct {
 Rule string `json:"rule"`
 Target string `json:"target,omitempty"`
 Categories []geoRef `json:"categories"`
}
type geoUpdatePreview struct {
 ID string
 Dir string
 Expires time.Time
 Fingerprint [32]byte
 Missing []geoMissingRule
 Catalog map[geoRef]bool
 Hashes map[string]string
}
var geoUpdateFiles=[]struct{Name string; URLs []string}{
 {"GeoIP.dat",[]string{"https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/geoip.dat","https://fastly.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geoip.dat"}},
 {"GeoSite.dat",[]string{"https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/geosite.dat","https://fastly.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geosite.dat"}},
 {"geoip.metadb",[]string{"https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/geoip.metadb","https://fastly.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geoip.metadb"}},
}
func geoRuleRefs(kind,payload string,depth int)([]geoRef,error){
 if depth>8{return nil,fmt.Errorf("invalid logical routing rule")}
 kind=strings.ToUpper(strings.TrimSpace(kind));payload=strings.TrimSpace(payload)
 if kind=="AND"||kind=="OR"||kind=="NOT"{
  items,err:=splitMihomoLogicalPayload(payload);if err!=nil{return nil,err}
  var result []geoRef
  for _,item:=range items{k,v,ok:=strings.Cut(item,",");if !ok{return nil,fmt.Errorf("invalid logical routing condition")};refs,err:=geoRuleRefs(k,v,depth+1);if err!=nil{return nil,err};result=append(result,refs...)}
  return result,nil
 }
 if kind!="GEOSITE"&&kind!="GEOIP"&&kind!="SRC-GEOIP"{return nil,nil}
 name:=strings.ToLower(strings.TrimSpace(strings.TrimSuffix(payload,",no-resolve")))
 if kind=="GEOSITE"{name,_,_=strings.Cut(name,"@")}else{kind="GEOIP";name=strings.TrimPrefix(name,"!");if name=="lan"{return nil,nil}}
 if name==""{return nil,fmt.Errorf("empty Geo category")}
 return []geoRef{{Kind:kind,Name:name}},nil
}
func geoBasicRef(value string)([]geoRef,error){
 k,v,ok:=strings.Cut(value,":");if !ok{return nil,nil}
 if strings.EqualFold(k,"geoip")&&(strings.EqualFold(v,"private")||strings.EqualFold(v,"lan")){return nil,nil}
 return geoRuleRefs(k,v,0)
}
func geoFingerprint(state State)[32]byte{
 // Traffic, health probe results, and counters do not invalidate a preview.
 data,_:=json.Marshal(struct{Rules []MihomoRoutingRule; Basics MihomoBasics; TProxy TProxySettings; Outbounds []MihomoOutbound; CorePath string}{state.RoutingRules,effectiveMihomoBasics(state),tproxyConfig(state),state.Outbounds,state.Settings.CorePath})
 return sha256.Sum256(data)
}
func geoMissingRefs(refs []geoRef,catalog map[geoRef]bool)[]geoRef{
 result:=[]geoRef{};seen:=map[geoRef]bool{}
 for _,ref:=range refs{if !catalog[ref]&&!seen[ref]{result=append(result,ref);seen[ref]=true}}
 return result
}
// Build a proposal without mutating state. Remove a complete affected logical
// rule, never just one of its predicates (which could broaden its match).
func geoProposal(state State,catalog map[geoRef]bool)(State,[]geoMissingRule,error){
 next:=state;missing:=[]geoMissingRule{};next.RoutingRules=[]MihomoRoutingRule{}
 for _,rule:=range state.RoutingRules{
  refs,err:=geoRuleRefs(rule.Type,rule.Payload,0);if err!=nil{return state,nil,err}
  absent:=geoMissingRefs(refs,catalog)
  if len(absent)>0{missing=append(missing,geoMissingRule{Rule:rule.Type+","+rule.Payload,Target:rule.Target,Categories:absent});continue}
  next.RoutingRules=append(next.RoutingRules,rule)
 }
 basics:=effectiveMihomoBasics(state)
 lists:=[]struct{Name string; Values *[]string}{{"Block IPs",&basics.BlockIPs},{"Block Domains",&basics.BlockDomains},{"IPv4 Routing",&basics.IPv4Domains},{"WARP Routing",&basics.WarpDomains}}
 for _,list:=range lists{
  values:=[]string{}
  for _,value:=range *list.Values{refs,err:=geoBasicRef(value);if err!=nil{return state,nil,err};absent:=geoMissingRefs(refs,catalog);if len(absent)>0{missing=append(missing,geoMissingRule{Rule:list.Name+": "+value,Categories:absent});continue};values=append(values,value)}
  *list.Values=values
 }
 if len(missing)==0{return state,missing,nil}
 next.MihomoBasics=&basics
 // Remove only now-unused rule-target associations; all other WAN settings
 // and the permanent MATCH fallback are preserved.
 if state.TProxy!=nil{
  keys:=map[string]bool{};for _,rule:=range next.RoutingRules{if rule.Type!="MATCH"{keys[rule.Target]=true}}
  cfg:=tproxyConfig(state)
  for i:=range cfg.WANOptions{for key:=range cfg.WANOptions[i].RuleTargets{if !keys[key]{delete(cfg.WANOptions[i].RuleTargets,key)}}}
  next.TProxy=&cfg
 }
 return next,missing,nil
}
func geoNeededIPs(state State)(map[string]bool,error){
 result:=map[string]bool{}
 for _,rule:=range state.RoutingRules{refs,err:=geoRuleRefs(rule.Type,rule.Payload,0);if err!=nil{return nil,err};for _,ref:=range refs{if ref.Kind=="GEOIP"{result[ref.Name]=true}}}
 for _,v:=range effectiveMihomoBasics(state).BlockIPs{refs,err:=geoBasicRef(v);if err!=nil{return nil,err};for _,ref:=range refs{if ref.Kind=="GEOIP"{result[ref.Name]=true}}}
 return result,nil
}
// Mihomo defaults to MMDB mode. Inspect the actual MetaDB country/category
// records, rather than incorrectly treating GEOIP,LAN (built-in) or names
// from the alternate DAT as the active database.
func geoMetaCatalog(ctx context.Context,path string,needed map[string]bool)(map[string]bool,error){
 reader,err:=maxminddb.Open(path);if err!=nil{return nil,fmt.Errorf("invalid GeoIP MetaDB")}
 defer reader.Close()
 found:=map[string]bool{}
 if len(needed)==0{return found,nil}
 it:=reader.Networks(maxminddb.SkipAliasedNetworks)
 count:=0
 for it.Next(){
  if count%2048==0{if err:=ctx.Err();err!=nil{return nil,err}};count++
  var record any
  if _,err=it.Network(&record);err!=nil{return nil,fmt.Errorf("invalid GeoIP MetaDB record")}
  codes:=[]string{}
  switch v:=record.(type){
  case string:codes=append(codes,v)
  case []any:for _,entry:=range v{if code,ok:=entry.(string);ok{codes=append(codes,code)}else{return nil,fmt.Errorf("invalid GeoIP MetaDB category")}}
  case map[string]any:if country,ok:=v["country"].(map[string]any);ok{if code,ok:=country["iso_code"].(string);ok{codes=append(codes,code)}}
  default:return nil,fmt.Errorf("unsupported GeoIP MetaDB record")
  }
  for _,code:=range codes{c:=strings.ToLower(code);if needed[c]{found[c]=true}}
  if len(found)==len(needed){return found,nil}
 }
 if err:=it.Err();err!=nil{return nil,err}
 return found,nil
}
func geoStagedCatalog(ctx context.Context,dir string,state State)(map[geoRef]bool,error){
 result:=map[geoRef]bool{}
 names,err:=geoCatalogNamesFromFile(filepath.Join(dir,"GeoSite.dat"));if err!=nil{return nil,err}
 for _,name:=range names{result[geoRef{"GEOSITE",name}]=true}
 if _,err:=geoCatalogNamesFromFile(filepath.Join(dir,"GeoIP.dat"));err!=nil{return nil,err}
 needed,err:=geoNeededIPs(state);if err!=nil{return nil,err}
 actual,err:=geoMetaCatalog(ctx,filepath.Join(dir,"geoip.metadb"),needed);if err!=nil{return nil,err}
 for name:=range actual{result[geoRef{"GEOIP",name}]=true}
 return result,nil
}
// Every database and checksum, including a mirror retry, uses this one
// explicit HTTP client. A failed selected proxy never falls back to DIRECT.
func downloadGeoFiles(ctx context.Context,client *http.Client,dir string)error{
 for _,file:=range geoUpdateFiles{
  destination:=filepath.Join(dir,file.Name)
  var dlErr error
  for _,source:=range file.URLs{
   if ctx.Err()!=nil{return ctx.Err()}
   dlErr=downloadOfficialFileWithClient(ctx,client,source,destination,maximumDownload)
   if dlErr==nil{dlErr=verifyGeofileChecksumWithClient(ctx,client,source,destination)}
   if dlErr==nil{break}
  }
  if dlErr!=nil{return fmt.Errorf("could not download or verify %s",file.Name)}
 }
 return nil
}

func (m *CoreManager) discardGeoPreviewLocked(){
 if m.geoPending!=nil{_ =os.RemoveAll(m.geoPending.Dir);m.geoPending=nil}
}
func (m *CoreManager) prepareGeoUpdate(ctx context.Context,client *http.Client)(*geoUpdatePreview,error){
 m.geoMu.Lock();defer m.geoMu.Unlock()
 m.discardGeoPreviewLocked()
 dir,err:=os.MkdirTemp(m.dataDir,".geo-update-");if err!=nil{return nil,err}
 keep:=false;defer func(){if !keep{_ =os.RemoveAll(dir)}}()
 if err:=downloadGeoFiles(ctx,client,dir);err!=nil{return nil,err}
 m.mu.Lock();state:=m.state;fingerprint:=geoFingerprint(state);m.mu.Unlock()
 scan,cancel:=context.WithTimeout(ctx,90*time.Second);defer cancel()
 catalog,err:=geoStagedCatalog(scan,dir,state);if err!=nil{return nil,err}
 _,missing,err:=geoProposal(state,catalog);if err!=nil{return nil,err}
 var id string;if err:=randomToken(&id);err!=nil{return nil,err}
 hashes:=map[string]string{};for _,file:=range geoUpdateFiles{digest,e:=fileSHA256(filepath.Join(dir,file.Name));if e!=nil{return nil,e};hashes[file.Name]=digest}
 preview:=&geoUpdatePreview{ID:id,Dir:dir,Expires:time.Now().Add(10*time.Minute),Fingerprint:fingerprint,Missing:missing,Catalog:catalog,Hashes:hashes}
 m.geoPending=preview;keep=true
 time.AfterFunc(10*time.Minute,func(){m.geoMu.Lock();defer m.geoMu.Unlock();if m.geoPending==preview{m.discardGeoPreviewLocked()}})
 return preview,nil
}

// A transaction preserves originals including the case where a target did not
// previously exist. Rollback restores all three, not a mixed set.
type geoSwap struct{ files []string; had map[string]bool; dir,backup string }
func swapGeoFiles(dir,staging string)(*geoSwap,error){
 x:=&geoSwap{had:map[string]bool{},dir:dir,backup:filepath.Join(staging,"old")}
 if err:=os.Mkdir(x.backup,0700);err!=nil{return nil,err}
 for _,file:=range geoUpdateFiles{
  name:=file.Name;target:=filepath.Join(dir,name);old:=filepath.Join(x.backup,name)
  if _,err:=os.Stat(target);err==nil{if err:=os.Rename(target,old);err!=nil{if e:=x.rollback();e!=nil{return x,fmt.Errorf("Geo swap rollback failed: %w",e)};return nil,err};x.had[name]=true}else if !os.IsNotExist(err){if e:=x.rollback();e!=nil{return x,fmt.Errorf("Geo swap rollback failed: %w",e)};return nil,err}
  x.files=append(x.files,name)
  if err:=os.Rename(filepath.Join(staging,name),target);err!=nil{if e:=x.rollback();e!=nil{return x,fmt.Errorf("Geo swap and rollback failed: %v; %v",err,e)};return nil,err}
 }
 return x,nil
}
func(x *geoSwap)rollback()error{
 var first error
 for i:=len(x.files)-1;i>=0;i--{name:=x.files[i];target:=filepath.Join(x.dir,name);if err:=os.Remove(target);err!=nil&&!os.IsNotExist(err)&&first==nil{first=err};if x.had[name]{if err:=os.Rename(filepath.Join(x.backup,name),target);err!=nil&&first==nil{first=err}}}
 return first
}
func (m *CoreManager) applyGeoPreview(ctx context.Context,id string,confirm bool)error{
 m.geoMu.Lock();defer m.geoMu.Unlock()
 p:=m.geoPending
 if p==nil||p.ID!=id||time.Now().After(p.Expires){return fmt.Errorf("Geo preview expired; check again")}
 if len(p.Missing)>0&&!confirm{return fmt.Errorf("confirmation is required for missing Geo categories")}
 // Do not discard the preview before a valid confirmation.
 preserve:=false
 defer func(){if preserve{m.geoPending=nil}else{m.discardGeoPreviewLocked()}}()
 m.coreLifecycle.Lock();defer m.coreLifecycle.Unlock()
 m.mu.Lock();before:=m.state;wasRunning:=m.runningLocked();fingerprint:=geoFingerprint(before)
 if fingerprint!=p.Fingerprint{m.mu.Unlock();return fmt.Errorf("routing changed after Geo preview; check again")}
 m.geoApplying=true;m.mu.Unlock()
 defer func(){m.mu.Lock();m.geoApplying=false;m.mu.Unlock()}()
 for _,file:=range geoUpdateFiles{digest,e:=fileSHA256(filepath.Join(p.Dir,file.Name));if e!=nil||digest!=p.Hashes[file.Name]{return fmt.Errorf("staged Geo data changed; check again")}}
 catalog:=p.Catalog
 next,missing,err:=geoProposal(before,catalog);if err!=nil{return err}
 if len(missing)>0&&!confirm{return fmt.Errorf("confirmation is required for missing Geo categories")}
 // Exact computed missing list is bound to the staged files and reviewed rules.
 oldJSON,_:=json.Marshal(p.Missing);newJSON,_:=json.Marshal(missing)
 if string(oldJSON)!=string(newJSON){return fmt.Errorf("Geo preview changed; check again")}
 config,err:=renderStateConfig(next);if err!=nil{return err}
 // Verify both staged data and proposed config before touching the live files.
 if err=preflightOutboundSubscriptionConfig(p.Dir,before.Settings.CorePath,config);err!=nil{return fmt.Errorf("Mihomo rejected new Geo files or proposed rules; old files retained")}
 if ctx.Err()!=nil{return ctx.Err()}
 if wasRunning{if err=m.stopCoreManaged();err!=nil{return err}}
 m.mu.Lock()
 if geoFingerprint(m.state)!=p.Fingerprint{m.mu.Unlock();if wasRunning{_ =m.startCoreManaged()};return fmt.Errorf("routing changed during update; check again")}
 // Keep live counters/other settings that changed during staging.
 before=m.state
 next,_,err=geoProposal(before,catalog)
 if err!=nil{m.mu.Unlock();if wasRunning{_ =m.startCoreManaged()};return err}
 fileTxn,err:=swapGeoFiles(m.dataDir,p.Dir)
 if err!=nil{preserve=fileTxn!=nil;m.mu.Unlock();if wasRunning{_ =m.startCoreManaged()};return err}
 config,err=renderStateConfig(next)
 if err!=nil{if e:=fileTxn.rollback();e!=nil{preserve=true};m.mu.Unlock();if wasRunning{_ =m.startCoreManaged()};return err}
 configPath:=filepath.Join(m.dataDir,"config.yaml")
 oldConfig,oldConfigErr:=os.ReadFile(configPath)
 if oldConfigErr!=nil&&!os.IsNotExist(oldConfigErr){if e:=fileTxn.rollback();e!=nil{preserve=true};m.mu.Unlock();if wasRunning{_ =m.startCoreManaged()};return oldConfigErr}
 restoreConfig:=func()error{if oldConfigErr==nil{return writeFileDurable(configPath,oldConfig,0600)};if e:=os.Remove(configPath);e!=nil&&!os.IsNotExist(e){return e};return nil}
 m.state=next
 if err=m.saveLocked();err==nil{err=writeFileDurable(configPath,config,0600)}
 if err!=nil{
  m.state=before;rb:=fileTxn.rollback();rbState:=m.saveLocked();rbConfig:=restoreConfig();m.mu.Unlock();if wasRunning{_ =m.startCoreManaged()};if rb!=nil||rbState!=nil||rbConfig!=nil{preserve=true;return fmt.Errorf("Geo rollback requires attention: %v %v %v",rb,rbState,rbConfig)};return err
 }
 m.mu.Unlock()
 if wasRunning{
  err=m.startCoreManaged()
  if err==nil{
   healthy:=false;deadline:=time.Now().Add(12*time.Second)
   for time.Now().Before(deadline){
    if data,e:=m.coreGet("/version");e==nil{if root,ok:=data.(map[string]any);ok{if version,ok:=root["version"].(string);ok&&version!=""{healthy=true;break}}}
    time.Sleep(250*time.Millisecond)
   }
   if !healthy{err=fmt.Errorf("Mihomo did not become ready after Geo update")}
  }
 }
 if err!=nil{
  if wasRunning{_ =m.stopCoreManaged()}
  m.mu.Lock()
  m.state.RoutingRules=before.RoutingRules;m.state.MihomoBasics=before.MihomoBasics;m.state.TProxy=before.TProxy
  rbFiles:=fileTxn.rollback();rbState:=m.saveLocked();rbConfig:=restoreConfig()
  m.mu.Unlock()
  rbCore:=m.startCoreManaged()
  if rbFiles!=nil||rbState!=nil||rbConfig!=nil||rbCore!=nil{preserve=true;return fmt.Errorf("Geo update rollback requires attention: files=%v state=%v config=%v core=%v",rbFiles,rbState,rbConfig,rbCore)}
  return fmt.Errorf("Mihomo rejected updated Geo files; old Geo files and rules restored")
 }
 // Keep the previous files as rollback material, as the legacy updater did.
 for _,file:=range geoUpdateFiles{if fileTxn.had[file.Name]{if err:=os.Rename(filepath.Join(fileTxn.backup,file.Name),filepath.Join(m.dataDir,file.Name+".backup"));err!=nil{preserve=true}}}
 m.mu.Lock();m.addLogLocked("GeoIP.dat、GeoSite.dat 与 geoip.metadb 已更新");m.mu.Unlock()
 return nil
}
func (a *App) handleGeoUpdateTransaction(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 if r.Method==http.MethodGet&&r.URL.Query().Get("channels")=="1"{
  channels:=panelChannels(nil)
  if a.manager!=nil&&!dockerPanelRuntime()&&nativePanelUpdateSupported(r.Context()){channels=panelChannels(a.manager.outboundsSnapshot())}
  writeJSON(w,http.StatusOK,apiResponse{OK:true,Data:map[string]any{"channels":channels}});return
 }
 if r.Method!=http.MethodPost{writeJSON(w,http.StatusMethodNotAllowed,apiResponse{Message:"method not allowed"});return}
 if r.Header.Get("X-MUI-Geo-Update")!="1"||!strings.HasPrefix(r.Header.Get("Content-Type"),"application/json"){writeJSON(w,http.StatusForbidden,apiResponse{Message:"Geo update confirmation required; reload the panel"});return}
 var input struct{Action string `json:"action"`; ID string `json:"id"`; Confirm bool `json:"confirmMissing"`; Channel string `json:"channel"`}
 r.Body=http.MaxBytesReader(w,r.Body,4096)
 if err:=decodeJSON(r,&input);err!=nil{writeJSON(w,http.StatusBadRequest,apiResponse{Message:"invalid Geo update request"});return}
 fail:=func(status int,err error){writeJSON(w,status,apiResponse{Message:err.Error()})}
 switch input.Action{
 case "prepare":
  channel:=input.Channel;if channel==""{channel="DIRECT"}
  if a.manager==nil{fail(http.StatusServiceUnavailable,fmt.Errorf("Geo updater unavailable"));return}
  if channel!="DIRECT"{
   valid:=false;for _,entry:=range panelChannels(a.manager.outboundsSnapshot()){if entry.Name==channel&&entry.Kind!="direct"{valid=true;break}}
   if !valid{fail(http.StatusBadRequest,fmt.Errorf("unknown Geo download channel"));return}
   if dockerPanelRuntime(){fail(http.StatusBadRequest,fmt.Errorf("selected Geo download channel requires native Linux"));return}
  }
  ctx:=r.Context()
  if channel!="DIRECT"{var cancel context.CancelFunc;ctx,cancel=context.WithTimeout(ctx,14*time.Minute);defer cancel()}
  route,err:=a.startPanelChannel(ctx,channel)
  if err!=nil{fail(http.StatusBadGateway,err);return}
  defer route.stop()
  client:=route.client(15*time.Minute,officialDownloadRedirect);defer client.CloseIdleConnections()
  preview,err:=a.manager.prepareGeoUpdate(ctx,client);if err!=nil{fail(http.StatusBadGateway,err);return}
  writeJSON(w,http.StatusOK,apiResponse{OK:true,Data:map[string]any{"id":preview.ID,"missing":preview.Missing,"channel":channel}})
 case "cancel":
  a.manager.geoMu.Lock();if a.manager.geoPending!=nil&&a.manager.geoPending.ID==input.ID{a.manager.discardGeoPreviewLocked()};a.manager.geoMu.Unlock()
  writeJSON(w,http.StatusOK,apiResponse{OK:true})
 case "apply":
  if err:=a.manager.applyGeoPreview(r.Context(),input.ID,input.Confirm);err!=nil{fail(http.StatusConflict,err);return}
  writeJSON(w,http.StatusOK,apiResponse{OK:true,Message:a.tr("Geofile 更新完成")})
 default:fail(http.StatusBadRequest,fmt.Errorf("invalid Geo update action"))
 }
}

