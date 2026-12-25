'use strict';
const fs=require('node:fs'),assert=require('node:assert/strict'),{chromium}=require('playwright-core');
const html=fs.readFileSync('web/index.html','utf8');
const section=html.slice(html.indexOf('<section class="view" id="view-tproxy">'),html.indexOf('<section class="view" id="view-settings">')).replace('class="view"','class="view active"');
const styles=[...html.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>|<link\b[^>]*rel="stylesheet"[^>]*href="static\/([^"?]+)[^"]*"[^>]*>/gi)].map(m=>'<style>'+(m[1]!==undefined?m[1]:fs.readFileSync('web/'+m[2],'utf8'))+'</style>').join('');
const text='В автоматическом режиме используется выбранный основной интерфейс. При его недоступности трафик временно перенаправляется через резервный интерфейс. После восстановления основного интерфейса переключение обратно происходит автоматически.';
(async()=>{
 const browser=await chromium.launch({executablePath:process.env.MUI_CHROME||'/usr/bin/chromium',headless:true,args:['--no-sandbox']});
 try{
 for(const theme of ['liquid','md3','shadcn'])for(const width of [390,1440]){
  const page=await browser.newPage({viewport:{width,height:900},reducedMotion:'reduce'});
  await page.setContent('<html data-ui-theme="'+theme+'"><head>'+styles+'</head><body><span id="tproxy-nav-label"></span><div id="crumb"></div>'+section+'</body></html>');
  await page.addScriptTag({content:`
    window.lang='ru';window.muiGetAppliedLang=()=>window.lang;
    const mappings=[{interface:'eth0',mode:'manual',outbound:'Manual A',localClientRoutes:true},{interface:'eth1',mode:'manual',outbound:'Manual B'},{interface:'eth0',mode:'auto-primary',outbound:'Auto A'},{interface:'eth1',mode:'auto-primary',outbound:'Auto B'}];
    window.api=async()=>({supported:true,active:false,port:17893,config:{enabled:false,interface:'eth0',subnet:'192.168.1.0/24',gateway:'192.168.1.1',oneArm:true,outbound:'Auto A',wanOptions:mappings},networks:[],oneArmNetworks:[{interface:'eth0',subnet:'192.168.1.0/24',gateway:'192.168.1.1'}],clients:[],clientOutbounds:[]});
  `});
  await page.addScriptTag({content:fs.readFileSync('web/swiftui-components.js','utf8')});
  await page.addScriptTag({content:fs.readFileSync('web/tproxy.js','utf8')});
  await page.locator('#tproxy-status').filter({hasText:'Выключен'}).waitFor();
  const select=page.locator('#tproxy-outbound'),picker=page.locator('.swift-picker:has(> #tproxy-outbound)');
  await picker.locator('.swift-picker-selection').scrollIntoViewIfNeeded();
  await picker.locator('.mui-select-value').click();
  const menu=page.locator('.swift-picker-menu:not([hidden])');
  assert.equal(await menu.locator('li .tproxy-wan-help').count(),2);
  assert.equal(await menu.locator('li').filter({hasText:'Только'}).locator('.tproxy-wan-help').count(),0);
  assert.equal(await picker.locator('.tproxy-wan-help').count(),1);
  const gap=await picker.evaluate(e=>{const label=e.querySelector('.mui-select-value'),badge=e.querySelector('.tproxy-wan-help'),range=document.createRange();range.selectNodeContents(label);return badge.getBoundingClientRect().left-Math.min(label.getBoundingClientRect().right,range.getBoundingClientRect().right);});
  assert(gap>=0&&gap<=8,'badge must sit immediately after selected label; gap='+gap);

  for(const mode of ['light','dark','ultra-dark']){
   await page.evaluate(mode=>{document.documentElement.dataset.theme=mode;document.body.classList.toggle('dark',mode!=='light');document.documentElement.classList.toggle('dark',mode!=='light');},mode);
   for(const badge of await menu.locator('.tproxy-wan-help').all()){
    await badge.hover();const tip=page.locator('#tproxy-wan-tip');await tip.waitFor();assert.equal(await tip.innerText(),text);
    const r=await tip.boundingBox();assert(r.x>=0&&r.y>=0&&r.x+r.width<=width+1&&r.y+r.height<=901,JSON.stringify(r));
    assert.equal(await tip.evaluate(e=>getComputedStyle(e).fontSize),'14px');
    await badge.click();assert.equal(await select.inputValue(),'Auto A');assert(await menu.isVisible());
   }
  }
  await menu.locator('li').filter({hasText:'Автоматически (eth1 основной)'}).click({position:{x:4,y:9}});
  assert.equal(await select.inputValue(),'Auto B');assert.equal(await page.locator('#tproxy-wan-tip').count(),0);
  await page.evaluate(()=>{window.lang='en';window.dispatchEvent(new Event('mui-langchange'));});
  await picker.locator('.mui-select-value').click();await menu.locator('.tproxy-wan-help').first().hover();
  assert.match(await page.locator('#tproxy-wan-tip').innerText(),/selected primary interface/);
  await page.keyboard.press('Escape');assert.equal(await page.locator('#tproxy-wan-tip').count(),0);
  await page.close();
 }
 }finally{await browser.close()}
 console.log('PASS automatic WAN hints in desktop/mobile and layout/light/dark themes, no accidental changes, locale and close');
})().catch(e=>{console.error(e);process.exitCode=1});
