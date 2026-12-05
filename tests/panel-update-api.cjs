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
  const handler=html.slice(html.indexOf("    $('#panel-update').onclick=async()=>{"),html.indexOf("    $('#sider-trigger').onclick="));
  const tag='v1.0.0', sha='a'.repeat(64), button={disabled:false}, calls=[];
  let info, answer=true;
  const ui={
    $:()=>button,
    muiT:k=>k,
    toast:(...args)=>calls.push(['toast',...args]),
    muiAlert:async(...args)=>{calls.push(['alert',...args]);},
    muiConfirm:async(...args)=>{calls.push(['confirm',...args]);return answer;},
    window:{open:(...args)=>calls.push(['open',...args])},
    api:async(path,o)=>{if(o) calls.push(['install',JSON.parse(o.body),o.headers]); return info;}
  };
  vm.createContext(ui);vm.runInContext(handler,ui);
  const check=async(i)=>{calls.length=0;info={current:tag,latest:tag,comparable:true,newer:false,job:'idle',...i};await button.onclick();assert.equal(button.disabled,false);};
  await check({buildState:'same'});
  assert.equal(calls[0][0],'alert'); assert.match(calls[0][1],/sameBuild/);
  await check({buildState:'different',canReplace:true,binarySHA256:sha});
  assert.equal(calls[0][0],'confirm');assert.match(calls[0][1],/confirmDifferentBuild/);
  assert.deepEqual(calls[1][1],{tag,replaceBuild:true,binarySHA256:sha});
  await check({buildState:'unknown',canReplace:true});
  assert.match(calls[0][1],/confirmUnknownBuild/);assert.deepEqual(calls[1][1],{tag,replaceBuild:true,binarySHA256:''});
  answer=false;await check({buildState:'different',canReplace:true,binarySHA256:sha});
  assert(!calls.some(c=>c[0]==='install'));
  answer=true;await check({job:'failed',buildState:'different',canReplace:true,binarySHA256:sha});
  assert.equal(calls[0][1],'panelUpdate.failed');assert(calls.some(c=>c[0]==='install'));
  answer=false;await check({buildState:'unavailable'});
  assert.match(calls[0][1],/panelUpdate.manual/);assert(!calls.some(c=>c[0]==='install'));
  answer=true;await check({latest:'v1.0.1',newer:true,canInstall:true});
  assert.deepEqual(calls[1][1],{tag:'v1.0.1'});
  console.log('PASS: API errors, same/different/unknown builds, confirmation, cancellation and stable update');
})().catch(e=>{console.error(e);process.exit(1);});
