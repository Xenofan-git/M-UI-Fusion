'use strict';
const fs=require('node:fs'),assert=require('node:assert/strict'),{chromium}=require('playwright-core');
(async()=>{
 const html=fs.readFileSync('web/index.html','utf8');
 const nav=html.slice(html.indexOf('<button data-view="mihomo"'),html.indexOf('<button data-view="settings"'));
 assert(nav.indexOf('data-view="tproxy"')>nav.indexOf('data-view="mihomo"'));
 assert(nav.includes('Настройки TProxy'));
 const section=html.slice(html.indexOf('<section class="view" id="view-tproxy">'),html.indexOf('<section class="view" id="view-settings">')).trim();
 const browser=await chromium.launch({executablePath:process.env.MUI_CHROME||'/usr/bin/chromium',headless:true,args:['--no-sandbox']});
 try{
 for(const width of [1440,390]){
 const page=await browser.newPage({viewport:{width,height:900}});
 await page.setContent('<div id="crumb"></div>'+nav+section.replace('class="view"','class="view active"'));
 await page.addScriptTag({content:`
 window.muiGetAppliedLang=()=> 'ru';
 window.muiConfirm=async()=>true;
 window.requests=[];
 window.api=async(path,opts)=>{
   const cfg=opts?.body?JSON.parse(opts.body):{enabled:false,interface:"wlan0",subnet:"10.42.6.0/24",clients:[]};
   if(opts?.body)requests.push(cfg);
   return {supported:true,active:cfg.enabled,port:17893,config:cfg,networks:[{interface:"wlan0",subnet:"10.42.6.0/24"}],clientInterface:"wlan0",clients:[{ip:"10.42.6.2",mac:"02:12:34:56:78:90"}]};
 };
 `});
 await page.addScriptTag({content:fs.readFileSync('web/tproxy.js','utf8')});
 await page.evaluate(()=>MUITProxy.load());
 assert.match(await page.locator('#tproxy-status').textContent(),/Выключен/);
 assert.equal(await page.locator('#tproxy-nav-label').textContent(),'Настройки TProxy');
 await page.locator('#tproxy-scope').selectOption('selected');
 assert(await page.locator('#tproxy-apply').isDisabled());
 await page.locator('#tproxy-clients input[type=checkbox]').check();
 await page.locator('#tproxy-apply').click();
 assert.match(await page.locator('#tproxy-status').textContent(),/Активен/);
 assert.deepEqual(await page.evaluate(()=>requests[0]),{enabled:true,interface:'wlan0',subnet:'10.42.6.0/24',clients:['02:12:34:56:78:90']});
 await page.locator('#tproxy-disable').click();
 assert.match(await page.locator('#tproxy-status').textContent(),/Выключен/);
 assert.equal(await page.evaluate(()=>requests[1].enabled),false);
 await page.close();console.log('PASS TProxy settings, selection, enable/disable '+width);
 }
 }finally{await browser.close();}
})().catch(e=>{console.error(e);process.exitCode=1});
