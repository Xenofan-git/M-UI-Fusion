'use strict';
const fs=require('node:fs'),assert=require('node:assert/strict'),{chromium}=require('playwright-core');
(async()=>{
 const html=fs.readFileSync('web/index.html','utf8');
 const styles=[...html.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>|<link\b[^>]*rel="stylesheet"[^>]*href="static\/([^"?]+)[^"]*"[^>]*>/gi)]
   .map(m=>'<style>'+(m[1]!==undefined?m[1]:fs.readFileSync('web/'+m[2],'utf8'))+'</style>').join('');
 const start=html.indexOf('<div id="smart-health-root"');
 const end=html.indexOf('\n  </div>\n</div></div></div>',start);
 assert(start>=0&&end>start);
 const section=html.slice(start,end)+'\n</div>';
 const script=fs.readFileSync('web/smart-health.js','utf8');
 const browser=await chromium.launch({executablePath:process.env.MUI_CHROME||'/usr/bin/chromium',headless:true,args:['--no-sandbox']});
 try{
 for(const theme of ['liquid','shadcn','md3'])for(const mode of ['light','dark','ultra-dark'])for(const skin of ['', 'ivory','graphite','emerald','aurora']){
   const page=await browser.newPage({viewport:{width:390,height:850}});
   await page.setContent('<html data-ui-theme="'+theme+'" data-theme="'+mode+'"'+(skin?' data-color-skin="'+skin+'"':'')+'><head>'+styles+'</head><body class="'+(mode==='light'?'':'dark')+'"><section class="view active"><div class="mihomo-pane active">'+section+'</div></section></body></html>');
   await page.evaluate(()=>{
     window.muiGetLang=()=> 'ru';
     window.saved=[];
     const catalog=[{id:'vk',name:'VK',protocol:'HTTPS',host:'vk.com'}];
     const settings={enabled:true,socks5Priority:true,normalSeconds:180,degradedSeconds:60,offlineSeconds:10,services:['vk'],catalog};
     const status={mode:'normal',healthy:2,groups:1,pending:false,socks5:{active:true,known:true,healthy:1,total:1,next:new Date(Date.now()+15000).toISOString()}};
     window.api=async(path,opts)=>{
       if(opts?.method==='PUT'){const data=JSON.parse(opts.body);saved.push(data);Object.assign(settings,data);}
       return {settings:{...settings},catalog,status};
     };
   });
   await page.addScriptTag({content:script});
   const sw=page.locator('#smart-health-socks5-priority'),track=page.locator('#smart-health-socks5-priority+span'),interval=page.locator('#smart-health-socks5-interval');
   await page.waitForFunction(()=>!document.getElementById('smart-health-add').disabled);
   assert(await sw.isChecked());assert.equal(await interval.inputValue(),'15');assert(await interval.isEnabled());
   assert.equal(await track.evaluate(el=>getComputedStyle(el).backgroundColor),'rgb(0, 155, 119)');
   assert.equal(await track.evaluate(el=>getComputedStyle(el,'::after').backgroundColor),'rgb(255, 255, 255)');
   assert(await track.isVisible());
   await interval.fill('12');
   await page.locator('details.smart-health-controls-section summary').click();
   await page.locator('#smart-health-save').click();
   await page.waitForFunction(()=>saved.length===1);
   let body=await page.evaluate(()=>saved[0]);
   assert.equal(body.socks5IntervalSeconds,12);
   assert.equal(body.normalSeconds,180);
   assert.equal(body.degradedSeconds,60);
   assert.equal(body.offlineSeconds,10);
   await sw.uncheck();
   assert(await interval.isDisabled());
   assert.notEqual(await track.evaluate(el=>getComputedStyle(el).backgroundColor),'rgba(0, 0, 0, 0)');
   await page.locator('#smart-health-save').click();
   await page.waitForFunction(()=>saved.length===2);
   body=await page.evaluate(()=>saved[1]);
   assert.equal(body.socks5Priority,false);
   assert.equal(body.socks5IntervalSeconds,12);
   await sw.check();
   assert(await interval.isEnabled());assert.equal(await interval.inputValue(),'12');
   await page.close();
 }
 console.log('PASS separate SOCKS5 toggle, visible track/knob, interval default/persistence, independent general schedule: 45 theme combinations');
 }finally{await browser.close();}
})().catch(e=>{console.error(e);process.exitCode=1});
