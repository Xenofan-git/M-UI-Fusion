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
   return {supported:true,active:cfg.enabled,port:17893,config:cfg,networks:[{interface:"wlan0",subnet:"10.42.6.0/24"}],oneArmNetworks:[{interface:"eth0",subnet:"192.168.1.0/24",gateway:"192.168.1.1"}],outbounds:["Beeline","MTS","Auto"],clientInterface:"wlan0",clients:[{ip:"10.42.6.2",mac:"02:12:34:56:78:90"}]};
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
 await page.locator('#tproxy-onearm').check();
 await page.locator('#tproxy-network').selectOption("0");
 await page.locator('#tproxy-scope').selectOption("all");
 await page.locator('#tproxy-outbound').selectOption("Auto");
 await page.locator('#tproxy-apply').click();
 assert.deepEqual(await page.evaluate(()=>requests[2]),{enabled:true,interface:'eth0',subnet:'192.168.1.0/24',clients:[],oneArm:true,gateway:'192.168.1.1',outbound:'Auto'});
 assert(await page.locator('#tproxy-onearm').isChecked());
 assert.equal(await page.locator('#tproxy-outbound').inputValue(),"Auto");
 await page.close();console.log('PASS TProxy settings, selection, enable/disable '+width);
 }
 // Actual dialog component, all panel styles in document order, no network calls.
 const styles=[...html.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>|<link\b[^>]*rel="stylesheet"[^>]*href="static\/([^"?]+)[^"]*"[^>]*>/gi)]
   .map(m=>'<style>'+(m[1]!==undefined?m[1]:fs.readFileSync('web/'+m[2],'utf8'))+'</style>').join('');
 for(const theme of ['liquid','shadcn','md3']){
 for(const mode of ['light','dark','ultra-dark']){
 for(const skin of ['', 'ivory','graphite','emerald','aurora']){
 const page=await browser.newPage({viewport:{width:1440,height:900}});
 await page.setContent('<html data-ui-theme="'+theme+'" data-theme="'+mode+'"'+(skin?' data-color-skin="'+skin+'"':'')+'><head>'+styles+'</head><body class="'+(mode==='light'?'':'dark')+'">'+section.replace('class="view"','class="view active"')+'</body></html>');
 await page.evaluate(()=>{window.muiT=k=>({'common.confirm':'Подтвердить','common.cancel':'Отмена','dialog.confirmTitle':'Подтвердите действие'})[k]||k;});
 await page.addScriptTag({content:fs.readFileSync('web/dialog.js','utf8')});
 for(const danger of [false,true]){
 await page.evaluate(d=>{window.answer=muiConfirm('Применить TProxy?',{danger:d});},danger);
 const ok=page.locator('#mui-dialog-confirm');
 await ok.waitFor({state:'visible'});
 const colors=()=>ok.evaluate(el=>{const s=getComputedStyle(el);return [s.backgroundColor,s.color,s.webkitTextFillColor,s.opacity];});
 const expected=danger?'rgb(188, 48, 42)':'rgb(8, 116, 90)';
 assert.deepEqual(await colors(),[expected,'rgb(255, 255, 255)','rgb(255, 255, 255)','1']);
 await ok.hover();
 assert.deepEqual(await colors(),[danger?'rgb(165, 40, 35)':'rgb(7, 99, 77)','rgb(255, 255, 255)','rgb(255, 255, 255)','1']);
 await ok.click();
 assert.equal(await page.evaluate(()=>answer),true);
 await page.evaluate(d=>{window.answer=muiConfirm('Применить TProxy?',{danger:d});},danger);
 await page.locator('#mui-dialog-cancel').click();
 assert.equal(await page.evaluate(()=>answer),false);
 }
 // Actual TProxy toolbar: all three buttons, default, hover, pressed and disabled.
 for(const [id,bg,fg,hoverBG,hoverFG] of [
  ['tproxy-apply','rgb(8, 116, 90)','rgb(255, 255, 255)','rgb(7, 99, 77)','rgb(255, 255, 255)'],
  ['tproxy-disable','rgb(188, 48, 42)','rgb(255, 255, 255)','rgb(165, 40, 35)','rgb(255, 255, 255)'],
  ['tproxy-refresh','rgb(243, 240, 248)','rgb(84, 34, 141)','rgb(229, 217, 244)','rgb(72, 32, 113)']
 ]){
   const button=page.locator('#'+id);
   await page.mouse.move(0,0);
   await button.evaluate(el=>el.disabled=false);
   const read=()=>button.evaluate(el=>{const s=getComputedStyle(el);return [s.backgroundColor,s.color,s.webkitTextFillColor,s.opacity];});
   assert.deepEqual(await read(),[bg,fg,fg,'1'],theme+'/'+mode+'/'+skin+'/'+id+' base');
   await button.hover();
   assert.deepEqual(await read(),[hoverBG,hoverFG,hoverFG,'1'],theme+'/'+mode+'/'+skin+'/'+id+' hover');
   await page.mouse.down();
   assert.deepEqual(await read(),[hoverBG,hoverFG,hoverFG,'1'],theme+'/'+mode+'/'+skin+'/'+id+' pressed');
   await page.mouse.up();
   await button.evaluate(el=>el.disabled=true);
   assert.deepEqual(await read(),['rgb(82, 107, 100)','rgb(255, 255, 255)','rgb(255, 255, 255)','1'],theme+'/'+mode+'/'+skin+'/'+id+' disabled');
 }
 await page.close();
 }
 }
 }
 console.log('PASS dialog confirmation contrast and actions: 45 theme/mode/skin combinations, normal and danger; toolbar default, hover, pressed, disabled');
 }finally{await browser.close();}
})().catch(e=>{console.error(e);process.exitCode=1});
