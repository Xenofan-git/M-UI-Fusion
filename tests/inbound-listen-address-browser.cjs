'use strict';
const fs=require('node:fs'),assert=require('node:assert/strict'),{chromium}=require('playwright-core');
const html=fs.readFileSync('web/index.html','utf8');
const markup=html.match(/<div class="field inbound-listen-field">[\s\S]*?<\/div><\/div>/)[0];
const limitMarkup=html.match(/<div class="field"><label for="inbound-total-gb"[\s\S]*?<\/div>/)[0];
assert(fs.readFileSync('web/i18n.js','utf8').includes('Вы можете установить лимит суммарного трафика входящего подключения (приём + передача). 0 — без ограничения. Если указать 100, лимит составит 100 ГБ'));
assert(limitMarkup.includes('data-i18n="inbounds.trafficLimitGb">Traffic Limit (GB)'));
assert(fs.readFileSync('web/i18n.js','utf8').includes("'inbounds.trafficLimitGb':'Лимит трафика (ГБ)'"));
const start=html.indexOf('    function configureInboundListenPicker()'),end=html.indexOf('    function openDrawer(id=null)',start);
assert(start>=0&&end>start);
const script=html.slice(start,end);
const styles=[...html.matchAll(/<style(?:\s[^>]*)?>([\s\S]*?)<\/style>|<link rel="stylesheet" href="static\/([^"?]+\.css)(?:\?[^"]*)?"([^>]*)>/g)].filter(m=>!m[3]?.includes('data-ui-only=')||m[3].includes('data-ui-only="liquid"')).map(m=>m[1]??fs.readFileSync('web/'+m[2],'utf8')).join('\n');
(async()=>{
 const browser=await chromium.launch({executablePath:process.env.MUI_CHROME||process.env.MUI_CHROMIUM||'/usr/bin/chromium',headless:true,args:['--no-sandbox']});
 try{
 for(const width of [390,1440]){
  const page=await browser.newPage({viewport:{width,height:900}});
  await page.setContent('<html data-ui-theme="liquid"><head><style>'+styles+'</style></head><body><div id="drawer-backdrop" class="drawer-backdrop open"><aside class="drawer"><form id="inbound-form"><div class="form-grid">'+markup+limitMarkup+'<div class="field"><label>Port</label><input name="port" value="43428"></div></div></form></aside></div></body></html>');
  await page.evaluate(script=>{
    window.$=id=>document.querySelector(id);window.app={};window.muiT=k=>k;window.pending=[];
    window.api=path=>{if(path!=='/api/tools/inbound-listen-addresses')throw Error('wrong endpoint');return new Promise(resolve=>pending.push(resolve));};
    window.eval(script);
  },script);
  const help=page.locator('.inbound-limit-help'),tip=page.locator('#inbound-limit-tip');
  for(const mode of ['light','dark','ultra-dark']){
   await page.evaluate(mode=>{document.documentElement.dataset.theme=mode;document.documentElement.classList.toggle('dark',mode!=='light');document.body.classList.toggle('dark',mode!=='light');document.body.classList.toggle('ultra-dark',mode==='ultra-dark')},mode);
   assert.equal(await tip.isVisible(),false);await help.hover();assert.equal(await tip.isVisible(),true);assert.match(await tip.innerText(),/0 means unlimited/);assert.equal(await tip.evaluate(e=>getComputedStyle(e).fontSize),'14px');assert.equal(await help.evaluate(e=>Math.round(e.getBoundingClientRect().width)),12);await page.mouse.move(0,0);assert.equal(await tip.isVisible(),false);await help.focus();assert.equal(await tip.isVisible(),true);await help.evaluate(e=>e.blur());
  }
  const sel=page.locator('#inbound-listen-select'),input=page.locator('[name=listen]');
  const open=ip=>page.evaluate(ip=>{document.querySelector('[name=listen]').value=ip;configureInboundListenPicker();},ip);
  const reply=rows=>page.evaluate(rows=>pending.shift()({addresses:rows}),rows);
  await open('0.0.0.0');assert.equal(await sel.inputValue(),'0.0.0.0');assert.equal(await input.isVisible(),false);
  await reply([{address:'192.168.10.148',interface:'eth0'},{address:'192.168.77.1',interface:'wlan0'},{address:'100.74.160.70',interface:'tailscale0'},{address:'172.31.253.1',interface:'tsmts-host'}]);
  await page.waitForFunction(()=>Array.from(document.querySelector('#inbound-listen-select').options).some(o=>o.value==='192.168.10.148'));
  assert.equal(await sel.locator('option[value="100.74.160.70"]').count(),0);assert.equal(await sel.locator('option[value="172.31.253.1"]').count(),0);
  assert.match(await sel.locator('option[value="192.168.10.148"]').innerText(),/eth0/);
  await sel.selectOption('192.168.10.148');assert.equal(await input.inputValue(),'192.168.10.148');
  await sel.selectOption('__manual__');assert.equal(await input.isVisible(),true);await input.fill('192.168.99.7');
  assert.equal(await input.inputValue(),'192.168.99.7');
  const layout=await page.evaluate(()=>{const rect=s=>{const r=document.querySelector(s).getBoundingClientRect();return {x:r.x,w:r.width,y:r.y,b:r.bottom}};return {select:rect('#inbound-listen-select'),manual:rect('[name=listen]'),port:rect('[name=port]')}});
  assert(Math.abs(layout.manual.x-layout.select.x)<1,JSON.stringify(layout));assert(Math.abs(layout.manual.x-layout.port.x)<1,JSON.stringify(layout));assert(Math.abs(layout.manual.w-layout.select.w)<1,JSON.stringify(layout));assert(layout.manual.y>=layout.select.b+4,JSON.stringify(layout));

  await open('192.168.99.7');await reply([{address:'192.168.1.250',interface:'eth0'}]);await page.waitForFunction(()=>Array.from(document.querySelector('#inbound-listen-select').options).some(o=>o.value==='192.168.1.250'));
  assert.equal(await sel.inputValue(),'__manual__');assert.equal(await input.inputValue(),'192.168.99.7');
  assert.equal(await sel.locator('option[value="192.168.10.148"]').count(),0);
  await sel.selectOption('192.168.1.250');assert.equal(await input.inputValue(),'192.168.1.250');assert.equal(await input.isVisible(),false);
  // A user edit made before the network response must not be overwritten.
  await open('0.0.0.0');await sel.selectOption('__manual__');await input.fill('192.168.77.8');await reply([{address:'192.168.77.8',interface:'eth1'}]);
  await page.waitForFunction(()=>Array.from(document.querySelector('#inbound-listen-select').options).some(o=>o.value==='192.168.77.8'));
  assert.equal(await sel.inputValue(),'__manual__');assert.equal(await input.inputValue(),'192.168.77.8');assert.equal(await input.isVisible(),true);
  // Two drawers open in quick succession: stale results cannot replace fresh.
  await open('0.0.0.0');await open('127.0.0.1');
  await reply([{address:'192.168.2.3',interface:'eth0'}]);await reply([{address:'192.168.1.250',interface:'eth0'}]);
  await page.waitForFunction(()=>Array.from(document.querySelector('#inbound-listen-select').options).some(o=>o.value==='192.168.1.250'));
  assert.equal(await sel.locator('option[value="192.168.2.3"]').count(),0);assert.equal(await input.inputValue(),'127.0.0.1');
  await page.close();
 }
 }finally{await browser.close()}
 console.log('PASS inbound listen address list, router change, Tailscale exclusion, manual input and stale responses');
})().catch(err=>{console.error(err);process.exitCode=1});
