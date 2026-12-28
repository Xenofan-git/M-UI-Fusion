'use strict';
const fs=require('node:fs'),assert=require('node:assert/strict'),{chromium}=require('playwright-core');
(async()=>{
 const html=fs.readFileSync('web/index.html','utf8');
 const nav=html.slice(html.indexOf('<button data-view="mihomo"'),html.indexOf('<button data-view="settings"'));
 assert(nav.indexOf('data-view="tproxy"')>nav.indexOf('data-view="mihomo"'));
 assert(nav.includes('Настройки TProxy'));
 const section=html.slice(html.indexOf('<section class="view" id="view-tproxy">'),html.indexOf('<section class="view" id="view-settings">')).trim();
 assert(section.indexOf('id="tproxy-iface-label"')<section.indexOf('id="tproxy-outbound-label"'));
 assert(section.indexOf('id="tproxy-outbound-label"')<section.indexOf('id="tproxy-port-label"'));
 assert(section.indexOf('id="tproxy-outbound-label"')<section.indexOf('id="tproxy-scope-label"'));
 const browser=await chromium.launch({executablePath:process.env.MUI_CHROME||'/usr/bin/chromium',headless:true,args:['--no-sandbox']});
 try{
 for(const width of [1440,390]){
 const page=await browser.newPage({viewport:{width,height:900}});
 await page.setContent('<div id="crumb"></div>'+nav+section.replace('class="view"','class="view active"'));
 await page.addStyleTag({content:fs.readFileSync("web/tproxy-picker.css","utf8")});
 await page.addScriptTag({content:`
 window.lang='ru';window.muiGetAppliedLang=()=>window.lang;
 window.muiConfirm=async()=>true;
 window.requests=[];
 window.cfg={enabled:false,interface:"wlan0",subnet:"10.42.6.0/24",clients:[]};
 window.api=async(path,opts)=>{
   if(opts?.body){window.cfg=JSON.parse(opts.body);requests.push(window.cfg);}
   const cfg=window.cfg;
   return {supported:true,active:cfg.enabled,port:17893,config:cfg,networks:[{interface:"wlan0",subnet:"10.42.6.0/24"}],oneArmNetworks:[{interface:"eth0",subnet:"192.168.1.0/24",gateway:"192.168.1.1"}],outbounds:["Beeline","MTS","Auto","subscription-server-001","subscription-server-002"],clientOutbounds:["@MUI-TPROXY-CURRENT-WAN","DIRECT","Beeline","MTS","Auto"],clientGroups:["Auto"],clientProxies:["DIRECT","Beeline","MTS"],clientInterface:"wlan0",clients:[{ip:"10.42.6.2",mac:"02:12:34:56:78:90"}]};
 };
 `});
 await page.addScriptTag({content:fs.readFileSync('web/tproxy.js','utf8')});
 await page.locator("#tproxy-status").filter({hasText:"Выключен"}).waitFor();
 assert.match(await page.locator('#tproxy-status').textContent(),/Выключен/);
 assert.equal(await page.locator('#tproxy-nav-label').textContent(),'Настройки TProxy');
 assert.equal(await page.locator('#tproxy-outbound-label').textContent(),'Исходящий сетевой интерфейс');
 assert.equal(await page.locator('#tproxy-outbound').inputValue(),'');
 assert.deepEqual(await page.locator('#tproxy-outbound option').allTextContents(),['Правила маршрутизации','Beeline','MTS','Auto','subscription-server-001','subscription-server-002']);
 await page.evaluate(()=>{window.lang="en";window.dispatchEvent(new Event("mui-langchange"));});
 assert.equal(await page.locator('#tproxy-outbound-label').textContent(),'Outgoing network interface');
 assert.equal(await page.locator('#tproxy-outbound option').first().textContent(),'Routing rules');
 await page.evaluate(()=>{window.lang="ru";window.dispatchEvent(new Event("mui-langchange"));});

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
 assert.equal(await page.locator('#tproxy-outbound option').count(),1);
 assert.match(await page.locator('#tproxy-outbound-help').textContent(),/ещё не настроено/);
 assert.equal(await page.locator("#tproxy-outbound-label").textContent(),"Исходящий сетевой интерфейс");
 assert.match(await page.locator('#tproxy-outbound option').textContent(),/WAN не настроен/);
 const mapping=[
  {interface:'eth0',mode:'manual',outbound:'Manual A',localClientRoutes:true},
  {interface:'eth1',mode:'manual',outbound:'Manual B'},
  {interface:'eth0',mode:'auto-primary',outbound:'Auto A'},
  {interface:'eth1',mode:'auto-primary',outbound:'Auto B'},
 ];
 await page.evaluate(m=>{window.cfg={enabled:false,interface:'eth0',subnet:'192.168.1.0/24',oneArm:true,gateway:'192.168.1.1',outbound:'Auto A',clients:[],wanOptions:m};},mapping);
 await page.evaluate(()=>MUITProxy.load());
 assert.deepEqual(await page.locator('#tproxy-outbound option').allTextContents(),['Только eth0','Только eth1','Автоматически (eth0 основной)','Автоматически (eth1 основной)']);
 assert.equal(await page.locator('#tproxy-outbound').inputValue(),'Auto A');
 await page.locator('#tproxy-outbound').selectOption("Auto B");
 await page.locator('#tproxy-apply').click();
 assert.deepEqual(await page.evaluate(()=>requests[2]),{enabled:true,interface:'eth0',subnet:'192.168.1.0/24',clients:[],oneArm:true,gateway:'192.168.1.1',outbound:'Auto B',wanOptions:mapping});
 assert(await page.locator('#tproxy-onearm').isChecked());
 await page.evaluate(()=>MUITProxy.load());
 assert.equal(await page.locator('#tproxy-outbound').inputValue(),"Auto B");
 await page.evaluate(()=>{window.lang="en";window.dispatchEvent(new Event("mui-langchange"));});
 assert.equal(await page.locator("#tproxy-outbound-label").textContent(),"Outgoing network interface");
 assert.deepEqual(await page.locator('#tproxy-outbound option').allTextContents(),['Only eth0','Only eth1','Automatic (eth0 preferred)','Automatic (eth1 preferred)']);
 await page.locator('#tproxy-disable').click();
 assert.deepEqual((await page.evaluate(()=>requests[3])).wanOptions,mapping);
 await page.locator("#tproxy-outbound").selectOption("Manual B");
 assert.match(await page.locator("#tproxy-individual-mode").textContent(),/do not apply/);
 await page.locator("#tproxy-outbound").selectOption("Manual A");
 await page.locator("#tproxy-individual-add").click();
 assert(await page.locator("#tproxy-apply").isDisabled());
 const row=page.locator("#tproxy-individual-list .setting-row").first();
 await row.locator("input").nth(0).fill("02:12:34:56:78:90");
 await row.locator("input").nth(1).fill("Test Phone");
 assert.deepEqual(await row.locator("optgroup").evaluateAll(groups=>groups.map(g=>g.label)),["Network interface","Policy groups","Individual outbounds"]);
 await row.locator(".tproxy-target-trigger").click();
 await row.locator('.tproxy-target-option[data-value="DIRECT"]').click();
 await page.locator("#tproxy-apply").click();
 assert.deepEqual((await page.evaluate(()=>requests.at(-1))).individualRoutes,[{mac:"02:12:34:56:78:90",name:"Test Phone",outbound:"DIRECT"}]);
 await page.evaluate(()=>MUITProxy.load());
 assert.equal(await row.locator("input").nth(1).inputValue(),"Test Phone");
 await row.locator(".tproxy-target-trigger").click();
 await row.locator('.tproxy-target-option[data-value="@MUI-TPROXY-CURRENT-WAN"]').click();
 await page.locator("#tproxy-apply").click();
 assert.deepEqual((await page.evaluate(()=>requests.at(-1))).individualRoutes,[{mac:"02:12:34:56:78:90",name:"Test Phone",outbound:"@MUI-TPROXY-CURRENT-WAN"}]);
 await row.getByRole("button",{name:"Remove",exact:true}).click();
 await page.locator("#tproxy-apply").click();
 assert.deepEqual((await page.evaluate(()=>requests.at(-1))).individualRoutes,[]);
 await page.close();console.log('PASS TProxy settings, MAC individual assignment, persistence, deletion and enable/disable '+width);
 }
 // A real HTTP-shaped request using the exact production panelBase/panelURL/api
 // functions, with the view opened before the delayed module arrives.
 const late=await browser.newPage({viewport:{width:390,height:800}});
 const address="https://panel.test/r5c-mui/";
 const apiSource=html.slice(html.indexOf("    function panelBase()"),html.indexOf("    function setView("));
 const fixture={supported:true,active:true,port:17893,config:{enabled:true,interface:"eth0",subnet:"192.168.1.0/24",oneArm:true,gateway:"192.168.1.1",outbound:"Auto A",wanOptions:[{interface:"eth0",mode:"auto-primary",outbound:"Auto A"}]},networks:[],oneArmNetworks:[{interface:"eth0",subnet:"192.168.1.0/24",gateway:"192.168.1.1"}],clients:[]};
 let calls=0;
 await late.route(address,route=>route.fulfill({contentType:"text/html",body:'<div id="crumb"></div>'+nav+section}));
 await late.route(address+"api/tproxy",route=>{
   calls++;return route.fulfill({status:calls===1?503:200,contentType:"application/json",body:JSON.stringify(calls===1?{ok:false,message:"temporary failure"}:{ok:true,data:fixture})});
 });
 await late.goto(address);
 await late.addScriptTag({content:'window.muiGetAppliedLang=()=>"ru";window.muiT=k=>k;'+apiSource});
 await late.evaluate(()=>document.querySelector("#view-tproxy").classList.add("active"));
 assert.equal(calls,0);
 await late.addScriptTag({content:fs.readFileSync("web/tproxy.js","utf8")});
 await late.locator("#tproxy-status").filter({hasText:"Не удалось загрузить"}).waitFor();
 assert.equal(calls,1);
 assert(await late.locator("#tproxy-onearm").isDisabled());
 assert(!(await late.locator("#tproxy-refresh").isDisabled()));
 await late.evaluate(()=>window.dispatchEvent(new Event("mui-langchange")));
 assert.match(await late.locator("#tproxy-status").textContent(),/Не удалось загрузить/);
 await late.locator("#tproxy-refresh").click();
 await late.locator("#tproxy-status").filter({hasText:"Активен"}).waitFor();
 assert.equal(calls,2);
 assert(await late.locator("#tproxy-onearm").isChecked());
 assert(!(await late.locator("#tproxy-onearm").isDisabled()));
 assert.equal(await late.locator("#tproxy-outbound").inputValue(),"Auto A");
 assert.deepEqual(await late.locator("#tproxy-outbound option").allTextContents(),["Автоматически (eth0 основной)"]);
 await late.close();
 console.log("PASS delayed module navigation, prefixed API, failed load, language event, Refresh and restored active configuration");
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
 // Real DOM grouped picker, in the actual styles, with transparent/native
 // OS menu eliminated. Verify text and WebKit text-fill contrast in every
 // theme/skin for normal, hovered, selected, unavailable and group headers.
 await page.evaluate(()=>{const nav=document.createElement("span");nav.id="tproxy-nav-label";document.body.append(nav);const crumb=document.createElement("div");crumb.id="crumb";document.body.append(crumb);});
 await page.addScriptTag({content:`
 window.muiGetAppliedLang=()=>"ru";
 window.muiConfirm=async()=>false; // toolbar visual press must not initiate an actual change
 window.api=async()=>({supported:true,active:true,port:17893,config:{enabled:true,interface:"wlan0",subnet:"10.42.6.0/24",individualRoutes:[{mac:"02:00:00:00:00:01",name:"Phone",outbound:"missing-node"}]},networks:[{interface:"wlan0",subnet:"10.42.6.0/24"}],clients:[],clientOutbounds:["@MUI-TPROXY-CURRENT-WAN","AUTO","DIRECT","🇦🇱 Example server"],clientGroups:["AUTO"],clientProxies:["DIRECT","🇦🇱 Example server"]});
 `});
 await page.addScriptTag({content:fs.readFileSync("web/tproxy.js","utf8")});
 const picker=page.locator(".tproxy-target-picker").first(),trigger=picker.locator(".tproxy-target-trigger");
 await trigger.waitFor({state:"visible"});await trigger.click();
 const menu=picker.locator(".tproxy-target-menu");await menu.waitFor({state:"visible"});
 assert.deepEqual(await menu.locator(".tproxy-target-group").allTextContents(),["Сетевой интерфейс","Балансировщики","Отдельные подключения"]);
 assert(await picker.locator("select").isHidden());
 const ratio=(a,b)=>{
  const l=s=>{const v=s.match(/[\d.]+/g).slice(0,3).map(Number).map(c=>(c/=255)<=.04045?c/12.92:((c+.055)/1.055)**2.4);return .2126*v[0]+.7152*v[1]+.0722*v[2];};
  const x=l(a),y=l(b);return (Math.max(x,y)+.05)/(Math.min(x,y)+.05);
 };
 const check=async(node,state)=>{
  const c=await node.evaluate(el=>{const s=getComputedStyle(el);return [s.color,s.webkitTextFillColor,s.backgroundColor,s.opacity];});
  assert(ratio(c[0],c[2])>=4.5&&ratio(c[1],c[2])>=4.5&&c[3]==="1",theme+"/"+mode+"/"+skin+" "+state+" "+c.join(" "));
 };
 const normal=menu.locator('.tproxy-target-option[data-value="DIRECT"]');
 const disabled=menu.locator('.tproxy-target-option[data-value="missing-node"]');
 assert(await disabled.isDisabled());await check(disabled,"unavailable");
 for(const group of await menu.locator(".tproxy-target-group").all())await check(group,"heading");
 await page.mouse.move(0,0);await check(normal,"normal");
 await normal.hover();await check(normal,"hover");
 await normal.click();assert(await menu.isHidden());assert.equal(await picker.locator("select").inputValue(),"DIRECT");
 await trigger.click();await check(normal,"selected");assert.equal(await normal.getAttribute("aria-selected"),"true");
 await normal.press("Escape");assert(await menu.isHidden());
 await trigger.click();await page.locator("#tproxy-individual-label").click();assert(await menu.isHidden());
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
