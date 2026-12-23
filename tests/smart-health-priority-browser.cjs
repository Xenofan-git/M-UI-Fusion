'use strict';
const fs=require('node:fs'),assert=require('node:assert/strict'),{chromium}=require('playwright-core');
(async()=>{
 const html=fs.readFileSync('web/index.html','utf8');
 const styles=[...html.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>|<link\b[^>]*rel="stylesheet"[^>]*href="static\/([^"?]+)[^"]*"[^>]*>/gi)]
   .map(m=>'<style>'+(m[1]!==undefined?m[1]:fs.readFileSync('web/'+m[2],'utf8'))+'</style>').join('');
 const start=html.indexOf('<div id="smart-health-root"');
 const end=html.indexOf('\n  </div>\n</div></div></div>',start);
 assert(start>=0&&end>start);
 const sectionMarkup=html.slice(start,end)+'\n</div>';
 const script=fs.readFileSync('web/smart-health.js','utf8');
 const browser=await chromium.launch({executablePath:process.env.MUI_CHROME||'/usr/bin/chromium',headless:true,args:['--no-sandbox']});
 try{
 for(const theme of ['liquid','shadcn','md3'])for(const mode of ['light','dark','ultra-dark'])for(const skin of ['', 'ivory','graphite','emerald','aurora']){
   const page=await browser.newPage({viewport:{width:390,height:850}});
   await page.setContent('<html data-ui-theme="'+theme+'" data-theme="'+mode+'"'+(skin?' data-color-skin="'+skin+'"':'')+'><head>'+styles+'</head><body class="'+(mode==='light'?'':'dark')+'"><section class="view active"><div class="mihomo-pane active">'+sectionMarkup+'</div></section></body></html>');
   await page.evaluate(()=>{
     window.muiGetLang=()=> 'ru';
     window.saved=[];
     const catalog=[{id:'vk',name:'VK',protocol:'HTTPS',host:'vk.com'}];
     const settings={enabled:true,socks5Priority:true,socks5Intervals:{},normalSeconds:180,degradedSeconds:60,offlineSeconds:10,services:['vk'],catalog};
     const status={mode:'normal',healthy:2,groups:1,pending:false,socks5:{active:false,known:false,healthy:0,total:0,nodes:[]}};
     window.api=async(path,opts)=>{
       if(opts?.method==='PUT'){const data=JSON.parse(opts.body);saved.push(data);Object.assign(settings,data);}
       return {settings:{...settings},catalog,status,socks5Outbounds:[{name:'LaLune',monitored:false},{name:'Secondary',monitored:false},{name:'Unconfigured',monitored:false}]};
     };
   });
   await page.addScriptTag({content:fs.readFileSync('web/swiftui-components.js','utf8')});
   await page.addScriptTag({content:script});
   await page.waitForFunction(()=>!document.getElementById('smart-health-add').disabled);
   const section=page.locator('details.smart-health-socks5-section');
   assert.equal(await section.getAttribute('open'),null);
   await section.locator('summary').click();
   const sw=page.locator('#smart-health-socks5-priority'),track=page.locator('#smart-health-socks5-priority+span'),add=page.locator('#smart-health-socks5-add'),save=page.locator('#smart-health-socks5-save');
   const rows=page.locator('.smart-health-socks5-override');
   assert(await sw.isChecked());assert.equal(await rows.count(),0);
   assert.equal(await page.locator('#smart-health-socks5-overrides-caption').textContent(),'Индивидуальные интервалы исходящих в секундах');
   assert.equal(await track.evaluate(el=>getComputedStyle(el).backgroundColor),'rgb(0, 155, 119)');
   assert.equal(await track.evaluate(el=>getComputedStyle(el,'::after').backgroundColor),'rgb(255, 255, 255)');
   assert(await track.isVisible());
   for(const button of [add,save]){
     const geometry=await button.evaluate(b=>{const s=getComputedStyle(b);return {height:b.offsetHeight,radius:parseFloat(s.borderTopLeftRadius),padding:parseFloat(s.paddingLeft)}});
     assert(geometry.height>=36&&geometry.radius>=7&&geometry.padding>=12,JSON.stringify({theme,mode,skin,geometry}));
   }
   await add.hover();
   assert.equal(await add.evaluate(b=>getComputedStyle(b).backgroundColor),'rgb(7, 99, 77)');
   await add.click();
   assert.equal(await rows.count(),1);
   assert.equal(await rows.nth(0).locator('input').inputValue(),'15');
   const unit=rows.nth(0).locator('.smart-health-socks5-unit');
   assert(await unit.isVisible());assert.equal(await unit.textContent(),'сек');
   const fit=await unit.evaluate(el=>{const input=el.previousElementSibling,arrows=el.nextElementSibling,a=input.getBoundingClientRect(),b=el.getBoundingClientRect(),c=arrows.getBoundingClientRect();return a.width>=40&&a.right<=b.left+1&&b.right<=c.left+1&&el.scrollWidth<=el.clientWidth+1;});
   assert(fit,JSON.stringify({theme,mode,skin,unit:'сек'}));
   const checkCompact=()=>unit.evaluate(el=>{const n=el.previousElementSibling,s=getComputedStyle(n),canvas=document.createElement('canvas'),ctx=canvas.getContext('2d');ctx.font=s.font;return {width:el.parentElement.offsetWidth,padding:parseFloat(getComputedStyle(el).paddingRight),available:n.clientWidth-parseFloat(s.paddingLeft)-parseFloat(s.paddingRight),required:ctx.measureText('3600').width,fitsFourDigits:n.clientWidth-parseFloat(s.paddingLeft)-parseFloat(s.paddingRight)>=ctx.measureText('3600').width};});
   for(const width of [390,1440]){
     await page.setViewportSize({width,height:850});
     const compact=await checkCompact();
     assert(compact.width<=104&&compact.padding>=9&&compact.fitsFourDigits,JSON.stringify({theme,mode,skin,width,compact}));
   }
   await page.setViewportSize({width:390,height:850});
   await rows.nth(0).locator('.swift-picker-selection').click();
   await page.locator('.swift-picker-menu:visible li').filter({hasText:/^LaLune$/}).click();
   assert.equal(await rows.nth(0).locator('select').inputValue(),'LaLune');
   await rows.nth(0).locator('[data-step="1"]').click();
   assert.equal(await rows.nth(0).locator('input').inputValue(),'16');
   await rows.nth(0).locator('[data-step="-1"]').click();
   assert.equal(await rows.nth(0).locator('input').inputValue(),'15');
   await rows.nth(0).locator('input').fill('12');
   await add.click();
   await rows.nth(1).locator('.swift-picker-selection').click();
   await page.locator('.swift-picker-menu:visible li').filter({hasText:/^Secondary$/}).click();
   await rows.nth(1).locator('input').fill('60');
   await save.click();
   await page.waitForFunction(()=>saved.length===1);
   let body=await page.evaluate(()=>saved[0]);
   assert.deepEqual(body.socks5Intervals,{LaLune:12,Secondary:60});
   assert(!Object.hasOwn(body.socks5Intervals,'Unconfigured'));
   assert.equal(body.normalSeconds,180);
   assert.equal(body.degradedSeconds,60);
   assert.equal(body.offlineSeconds,10);
   await sw.uncheck();
   assert(await rows.nth(0).locator('input').isDisabled());
   assert(await rows.nth(0).locator('select').isDisabled());
   assert.notEqual(await track.evaluate(el=>getComputedStyle(el).backgroundColor),'rgba(0, 0, 0, 0)');
   await save.click();
   await page.waitForFunction(()=>saved.length===2);
   body=await page.evaluate(()=>saved[1]);
   assert.equal(body.socks5Priority,false);
   assert.deepEqual(body.socks5Intervals,{LaLune:12,Secondary:60});
   await sw.check();
   assert(await rows.nth(0).locator('input').isEnabled());
   assert.equal(await rows.nth(0).locator('input').inputValue(),'12');
   await rows.nth(1).locator('.smart-health-socks5-remove').click();
   await save.click();
   await page.waitForFunction(()=>saved.length===3);
   assert.deepEqual(await page.evaluate(()=>saved[2].socks5Intervals),{LaLune:12});
   assert(await section.evaluate(el=>el.open));
   await page.close();
 }
 console.log('PASS collapsible priority switch, add/remove SOCKS5 selector + distinct intervals, toggle, standard schedule for unconfigured: 45 theme combinations');
 }finally{await browser.close();}
})().catch(e=>{console.error(e);process.exitCode=1});
