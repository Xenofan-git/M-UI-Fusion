'use strict';
const fs=require('node:fs'),assert=require('node:assert/strict'),{chromium}=require('playwright-core');
(async()=>{
 const html=fs.readFileSync('web/index.html','utf8');
 const styles=[...html.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>|<link\b[^>]*rel="stylesheet"[^>]*href="static\/([^"?]+)[^"]*"[^>]*>/gi)]
   .map(m=>'<style>'+(m[1]!==undefined?m[1]:fs.readFileSync('web/'+m[2],'utf8'))+'</style>').join('');
 const script=fs.readFileSync('web/mihomo-balancer-servers.js','utf8');
 const browser=await chromium.launch({executablePath:process.env.MUI_CHROME||'/usr/bin/chromium',headless:true,args:['--no-sandbox']});
 const first='Zulu group',middle='Alpha SOCKS5',last='Long VLESS name '.repeat(8).trim();
 const names=[first,middle,last];
 try{
 for(const width of [1440,768,390,320])for(const theme of ['liquid','shadcn','md3'])for(const mode of ['light','dark','ultra-dark']){
   const page=await browser.newPage({viewport:{width,height:900}});
   await page.setContent('<html data-ui-theme="'+theme+'" data-theme="'+mode+'"><head>'+styles+'</head><body class="'+(mode==='light'?'':'dark')+'"><div class="modal-backdrop open" id="mihomo-outbound-modal"><section class="modal-panel mihomo-modal"><div class="modal-content"><form class="mihomo-form-grid"><label class="mihomo-field"><span>Тип</span><select name="type"><option value="fallback">Fallback</option><option value="url-test">URL Test</option></select></label><label class="mihomo-field"><span>Outbounds</span><select name="proxies" multiple></select></label></form></div></section></div></body></html>');
   await page.evaluate(values=>{
     const form=document.querySelector('form');
     for(const name of [values[1],values[2],values[0]])form.elements.proxies.add(new Option(name,name,true,true));
     window.fetch=async(path,opts)=>{
       if(path.includes('/probe')){
         const {names}=JSON.parse(opts.body);
         const events=names.map((name,i)=>({name,alive:true,delay:150+i,ping:i===0?0.045:undefined,pingStatus:i===0?'ok':'no-reply',pingTarget:name}));
         return new Response([...events,{done:true}].map(event=>'data: '+JSON.stringify(event)+'\n\n').join(''),{status:200,headers:{'content-type':'text/event-stream'}});
       }
       return new Response(JSON.stringify({data:{candidate:values[0],nodes:values.slice().reverse().map((name,i)=>({name,alive:true,delay:150+i,protocol:'proxy',member:true}))}}),{status:200});
     };
   },names);
   await page.addScriptTag({content:script});
   await page.evaluate(values=>{
     const group={kind:'group',type:'fallback',name:'fixture',proxies:values};
     const outbounds=values.map((name,i)=>({name,kind:i===0?'group':'proxy',type:['fallback','socks5','vless'][i]}));
     if(!MUIBalancerServers.attach({form:document.querySelector('form'),group,subs:[],outbounds,persistedName:'fixture'}))throw Error('attach failed');
   },names);
   const rows=page.locator('.fbs-table-body tr[data-node]');
   const row=name=>page.locator('.fbs-table-body tr[data-node]').filter({has:page.locator('.fbs-node-name',{hasText:name})});
   async function check(order){
     assert.deepEqual(await rows.evaluateAll(list=>list.map(el=>el.dataset.node)),order);
     assert.deepEqual(await page.evaluate(()=>MUIBalancerServers.getOrderedMembers()),order);
     for(let i=0;i<order.length;i++){
       const one=rows.nth(i);
       assert.equal(await one.locator('.fbs-priority-rank').textContent(),String(i+1));
       assert.equal(await one.locator('.fbs-primary-badge').isVisible(),i===0,'primary badge tracks first priority');
       assert.equal(await one.locator('[data-priority-delta="-1"]').isVisible(),i>0);
       assert.equal(await one.locator('[data-priority-delta="1"]').isVisible(),i<order.length-1);
     }
   }
   await check(names);
   assert(await page.locator('[data-sort="name"]').isDisabled());
   assert.equal(await page.locator('[data-sort="name"]').textContent(),'Имя');
   await page.locator('.fbs-probe').click();
   await page.waitForFunction(()=>document.querySelector('.fbs-table-body').textContent.includes('0,045 мс'));
   assert((await page.locator('.fbs-ping').allTextContents()).includes('0,045 мс'));
   assert((await page.locator('.fbs-ping').allTextContents()).includes('Нет ответа'));
   assert(await page.locator('.fbs-node-name').first().isVisible(),'member name '+width+'/'+theme+'/'+mode);
   assert(await page.locator('.fbs-ping').first().isVisible(),'ping metric '+width+'/'+theme+'/'+mode);
   assert(await page.locator('.fbs-delay').first().isVisible(),'delay metric '+width+'/'+theme+'/'+mode);
   assert(await page.locator('.fbs-ping').first().evaluate(el=>getComputedStyle(el).textAlign==='center'));
   assert(await page.locator('.fbs-table th:nth-child(4)').evaluate(el=>getComputedStyle(el).textAlign==='center'));
   await check(names);
   const geom=await page.locator('.fbs-table-wrap').evaluate(w=>{
     const box=w.getBoundingClientRect();
     const buttons=Array.from(w.querySelectorAll('button.fbs-priority-button:not([hidden]),button.fbs-remove-member'));
     const overflowing=[...w.querySelectorAll('th,td,button,span')].filter(e=>e.getBoundingClientRect().right>box.right+1).map(e=>e.tagName+':'+e.className).slice(0,12);
     return {scroll:w.scrollWidth,client:w.clientWidth,overflowing,inside:buttons.every(b=>{const r=b.getBoundingClientRect();return r.left>=box.left-1&&r.right<=box.right+1;})};
   });
   assert(geom.scroll<=geom.client+2&&geom.inside,JSON.stringify({width,theme,mode,geom}));
   await rows.nth(0).locator('[data-priority-delta="1"]').click();
   await check([middle,first,last]);
   await rows.nth(1).locator('[data-priority-delta="-1"]').click();
   await check(names);
   await rows.nth(2).locator('[data-priority-delta="-1"]').click();
   await check([first,last,middle]);
   // Filtered rows cannot misleadingly reorder invisible members.
   await page.locator('.fbs-search').fill('Alpha');
   assert.equal(await rows.count(),1);
   assert(await rows.nth(0).locator('[data-priority-delta="-1"]').isHidden());
   assert(await rows.nth(0).locator('[data-priority-delta="1"]').isHidden());
   await page.locator('.fbs-search').fill('');
   await check([first,last,middle]);
   await page.locator('[name="type"]').selectOption('url-test');
   await page.evaluate(()=>MUIBalancerServers.refreshPriority());
   assert.equal(await page.evaluate(()=>MUIBalancerServers.getOrderedMembers()),null,'group type '+width+'/'+theme+'/'+mode);
   assert(await page.locator('[data-sort="name"]').isEnabled());
   assert.equal(await page.locator(".fbs-primary-badge:visible").count(),0);
   assert.equal(await page.locator('[data-sort="name"]').textContent(),'Имя ↕');
   assert(await page.locator('[data-sort="name"]').isVisible(),'visible sort '+width+'/'+theme+'/'+mode);
   await page.locator('[name="type"]').selectOption('fallback');
   await page.evaluate(()=>MUIBalancerServers.refreshPriority());
   await check([first,last,middle]);
   await rows.nth(2).locator('.fbs-remove-member').click();
   await check([first,last]);
   await rows.nth(1).locator('.fbs-remove-member').click();
   await check([first]);
   await page.close();
 }
 console.log('PASS manual fallback priority order, one-step arrows, search, type switching, removal, responsive widths 320/390/768/1440 across 9 themes, ICMP and delay SSE display');
 }finally{await browser.close();}
})().catch(e=>{console.error(e);process.exitCode=1});
