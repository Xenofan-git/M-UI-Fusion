'use strict';
const fs=require('node:fs'),vm=require('node:vm'),assert=require('node:assert/strict');
const html=fs.readFileSync('web/index.html','utf8');
const start=html.indexOf('    async function api(path, opts={})');
const end=html.indexOf('\n    function setView',start);
assert(start>=0&&end>start);
const src=html.slice(start,end);
let response, options;
const location={href:'http://127.0.0.1/panel/'};
const sandbox={location,URL, panelURL:p=>'/panel/'+p.replace(/^\//,''),muiT:s=>s,fetch:async(url,o)=>{options=o;return response;}};
vm.createContext(sandbox);vm.runInContext(src,sandbox);
function json(status,d){return{status,ok:status>=200&&status<300,redirected:false,json:async()=>d};}
(async()=>{
  response=json(202,{ok:true});
  await sandbox.api('/api/panel/update',{method:'POST',headers:{'X-MUI-Panel-Update':'1'},body:'{}'});
  assert.equal(options.headers['Content-Type'],'application/json');
  assert.equal(options.headers['X-MUI-Panel-Update'],'1');
  response={status:200,ok:true,redirected:true,url:'http://127.0.0.1/panel/login',json:async()=>{throw Error('HTML');}};
  await assert.rejects(sandbox.api('/api/panel/update'),/msg.sessionExpired/);
  assert.equal(location.href,'/panel/login');
  location.href='http://127.0.0.1/panel/';
  response={status:200,ok:true,redirected:false,json:async()=>{throw Error('HTML');}};
  await assert.rejects(sandbox.api('/api/panel/update'),/msg.requestFailed/);
  response=json(200,{ok:false,message:'update failed'});
  await assert.rejects(sandbox.api('/api/panel/update'),/update failed/);
  response=json(401,{});await assert.rejects(sandbox.api('/api/panel/update'),/msg.sessionExpired/);
  const handler=html.slice(html.indexOf("    const panelUpdateStateKey="),html.indexOf("    $('#sider-trigger').onclick="));
  const tag='v1.0.0', sha='a'.repeat(64), id='0a'.repeat(16);
  const storage=new Map(), calls=[], results=[];
  let info, answer=true, postError, chosen="DIRECT";
  function makePage(){
    const nodes=new Map();
    function node(selector){
      if(!nodes.has(selector))nodes.set(selector,{disabled:false,hidden:true,dataset:{},classList:{toggle(){}}});
      return nodes.get(selector);
    }
    const ui={
      $:node,panelBase:()=>'/panel/',
      sessionStorage:{getItem:k=>storage.get(k),setItem:(k,v)=>storage.set(k,v),removeItem:k=>storage.delete(k)},
      crypto:{getRandomValues:b=>{b.fill(10);return b;}},
      AbortSignal, clearTimeout(){}, setTimeout(){return 1;},
      muiT:k=>k,
      muiChoose:async(message,groups,value)=>{assert.equal(value,'DIRECT');assert.equal(groups[0].options[0].value,'DIRECT');return chosen;},
      toast:(...args)=>calls.push(['toast',...args]),
      muiAlert:async(...args)=>{calls.push(['alert',...args]);},
      muiConfirm:async(...args)=>{calls.push(['confirm',...args]);return answer;},
      window:{open:(...args)=>calls.push(['open',...args])},
      api:async(path,o)=>{
        if(o?.method==='POST'){
          calls.push(['install',JSON.parse(o.body),o.headers]);
          if(postError)throw postError;
          return {};
        }
        if(path.includes('?channels='))return {channels:[{name:'DIRECT',kind:'direct'},{name:'Foreign',kind:'group'},{name:'Node',kind:'proxy'}]};
        if(path.includes('?progress=')){
          calls.push(['poll',path]);
          const result=results.shift()||{job:'waiting'};
          if(result instanceof Error)throw result;
          return result;
        }
        return info;
      }
    };
    vm.createContext(ui);vm.runInContext(handler,ui);
    return {ui,button:node('#panel-update'),state:()=>node('#panel-update-progress').dataset.panelUpdateState};
  }
  let page=makePage();
  const base={current:tag,latest:tag,comparable:true,newer:false,job:'idle'};
  const different={buildState:'different',canReplace:true,binarySHA256:sha};
  const click=async(i)=>{calls.length=0;info={...base,...i};await page.button.onclick();};
  const request=()=>calls.find(c=>c[0]==='install')?.[1];
  const pending=()=>JSON.parse(storage.get('mui-panel-update:/panel/')||'null');
  chosen=null;await click({buildState:'same'});assert.equal(calls.length,0);
  chosen='DIRECT';
  await click({buildState:'same'});
  assert.equal(calls[0][0],'alert'); assert.match(calls[0][1],/sameBuild/);
  assert(!request());
  answer=false;await click(different);
  assert(!request());assert.equal(pending(),null);
  answer=true;results.push({job:'running'});await click(different);
  assert.match(calls[0][1],/confirmDifferentBuild/);
  assert.deepEqual(request(),{tag,jobID:id,binarySHA256:sha,channel:"DIRECT",replaceBuild:true});
  assert.equal(page.state(),'running');assert(page.button.disabled);assert.equal(pending().sha,sha);
  assert(calls.some(c=>c[0]==='poll'&&c[1].endsWith('?progress='+id)));
  results.push(new TypeError('network temporarily unavailable'));
  await page.ui.pollPanelUpdate();assert.equal(page.state(),'reconnecting');assert(page.button.disabled);
  const auth=new Error('redirected to login');auth.status=401;
  results.push(auth);await page.ui.pollPanelUpdate();assert.equal(pending().id,id);
  page=makePage();
  results.push({job:'succeeded',current:tag,currentBinarySHA256:sha});
  page.ui.resumePanelUpdate();await new Promise(setImmediate);
  assert.equal(page.state(),'succeeded');assert.equal(pending(),null);assert(!page.button.disabled);
  await click({buildState:'same'});
  assert(calls.some(c=>c[0]==='alert'));assert(!request());
  results.push({job:'failed'});await click({job:'failed',...different});
  assert.equal(calls[0][1],'panelUpdate.failed');assert.equal(page.state(),'failed');
  assert.equal(pending(),null);
  results.push({job:'succeeded',current:tag,currentBinarySHA256:'b'.repeat(64)});await click(different);
  assert.equal(page.state(),'failed','wrong running digest must not report success');
  results.push({job:'running',current:tag,currentBinarySHA256:sha});await click(different);
  assert.equal(page.state(),'running','matching digest alone cannot report success');
  results.push({job:'failed'});await page.ui.pollPanelUpdate();assert.equal(page.state(),'failed');
  results.push({job:'succeeded',current:tag,currentBinarySHA256:sha});await click({buildState:'unknown',canReplace:true});
  assert.match(calls[0][1],/confirmUnknownBuild/);assert.deepEqual(request(),{tag,jobID:id,binarySHA256:'',channel:'DIRECT',replaceBuild:true});
  assert.equal(page.state(),'unverified','legacy update needs a confirmed digest for success');
  postError=auth;await click(different);
  assert.equal(pending(),null,'a rejected initial POST must not leave a pending job');
  assert(!calls.some(c=>c[0]==='poll'));
  postError=new TypeError('lost POST response');
  results.push({job:'waiting'});await click(different);
  assert.equal(page.state(),'reconnecting');assert.equal(pending().id,id);
  assert.equal(calls.filter(c=>c[0]==='install').length,1);
  postError=null;results.push({job:'succeeded',current:tag,currentBinarySHA256:sha});
  await page.ui.pollPanelUpdate();assert.equal(page.state(),'succeeded');
  answer=false;await click({buildState:'unavailable'});
  assert.match(calls[0][1],/panelUpdate.manual/);assert(!request());
  answer=true;results.push({job:'succeeded',current:'v1.0.1',currentBinarySHA256:sha});
  await click({latest:'v1.0.1',newer:true,canInstall:true,binarySHA256:sha});
  assert.deepEqual(request(),{tag:'v1.0.1',jobID:id,binarySHA256:sha,channel:'DIRECT'});assert.equal(page.state(),'succeeded');
  chosen='Foreign';results.push({job:'succeeded',current:tag,currentBinarySHA256:sha});await click(different);
  assert.equal(request().channel,'Foreign');chosen='DIRECT';
  await click({updateMode:'docker',dockerStatus:'available',...different,canInstall:true});
  assert.equal(calls[0][0],'confirm');
  assert.match(calls[0][1],/dockerAvailable/);
  assert.match(calls[0][1],/sudo bash .\/docker-install\.sh --update/);
  assert.match(calls.find(c=>c[0]==='open')[1],/releases\/tag\/v1\.0\.0$/);
  assert(!request(),'Docker must never send a native update POST');
  await click({updateMode:'docker',dockerStatus:'current'});
  assert.equal(calls[0][0],'alert'); assert.match(calls[0][1],/dockerCurrent/); assert(!request());
  await click({updateMode:'docker',dockerStatus:'unavailable',latest:''});
  assert.match(calls[0][1],/dockerUnavailable/);
  assert.equal(calls.find(c=>c[0]==='open')[1],'https://github.com/Xenofan-git/M-UI-Fusion/releases');
  assert(!request());
  console.log('PASS: update API, browser progress, cancel, reload/reauth, failure, job+hash success and no reoffer');
})().catch(e=>{console.error(e);process.exit(1);});
