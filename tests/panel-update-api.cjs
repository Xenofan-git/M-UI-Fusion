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
  assert(html.includes("if(info.job==='failed'){toast(muiT('panelUpdate.failed'),true);if(!info.newer)return;}"));
  console.log('PASS: update headers, login redirect, invalid JSON, application errors and failed job display');
})().catch(e=>{console.error(e);process.exit(1);});
