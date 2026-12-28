'use strict';
const fs=require('node:fs'),assert=require('node:assert/strict'),{chromium}=require('playwright-core');
(async()=>{
 const html=fs.readFileSync('web/index.html','utf8');
 const section=html.slice(html.indexOf('<section class="view" id="view-tproxy">'),html.indexOf('<section class="view" id="view-settings">')).replace('class="view"','class="view active"');
 assert(section.indexOf('id="tproxy-outbound"')<section.indexOf('id="tproxy-current-wan-label"'));
 assert(section.indexOf('id="tproxy-current-wan-label"')<section.indexOf('id="tproxy-port-label"'));
 const browser=await chromium.launch({executablePath:process.env.MUI_CHROME||'/usr/bin/chromium',headless:true,args:['--no-sandbox']});
 try{
 for(const width of [390,1440]){
  const page=await browser.newPage({viewport:{width,height:900}});
  await page.setContent('<span id="tproxy-nav-label"></span><div id="crumb"></div>'+section);
  await page.addScriptTag({content:`
   window.lang='ru';window.muiGetAppliedLang=()=>window.lang;
   window.setInterval=(fn,ms)=>{window.tick=fn;return 1;};
   window.current={interface:'eth0',status:'selected'};
   window.polls=0;
   const mappings=[{interface:'eth0',mode:'manual',outbound:'A'},{interface:'eth1',mode:'manual',outbound:'B'},{interface:'eth0',mode:'auto-primary',outbound:'Auto A'},{interface:'eth1',mode:'auto-primary',outbound:'Auto B'}];
   window.api=async(path,opts)=>{
    if(path.includes('wanStatus=1')){window.polls++;if(window.fail)throw Error('network');return {...window.current};}
    return {supported:true,active:true,currentWAN:{...window.current},port:17893,config:{enabled:true,interface:'eth0',subnet:'192.168.1.0/24',gateway:'192.168.1.1',oneArm:true,outbound:'Auto A',wanOptions:mappings},networks:[],oneArmNetworks:[{interface:'eth0',subnet:'192.168.1.0/24',gateway:'192.168.1.1'}],clients:[],clientOutbounds:[]};
   };
  `});
  await page.addScriptTag({content:fs.readFileSync('web/tproxy.js','utf8')});
  const active=page.locator('#tproxy-current-wan-value'),strategy=page.locator('#tproxy-outbound');
  await active.filter({hasText:'eth0'}).waitFor();
  await strategy.selectOption('Auto B'); // unsaved preference must not replace applied status
  await page.evaluate(async()=>{window.current={interface:'eth1',status:'selected'};await window.tick();});
  assert.equal(await active.textContent(),'eth1');assert.equal(await strategy.inputValue(),'Auto B');
  await page.evaluate(async()=>{window.current={interface:'eth0',status:'selected'};await window.tick();});
  assert.equal(await active.textContent(),'eth0');
  await page.evaluate(async()=>{window.fail=true;await window.tick();});
  assert.equal(await active.textContent(),'Не определён');
  await page.evaluate(()=>{window.lang='en';window.dispatchEvent(new Event('mui-langchange'));});
  assert.equal(await active.textContent(),'Unavailable');
  assert.equal(await page.locator('#tproxy-current-wan-label').textContent(),'Current outgoing interface:');
  await page.evaluate(async()=>{window.fail=false;document.getElementById('view-tproxy').classList.remove('active');const before=window.polls;await window.tick();if(window.polls!==before)throw Error('poll outside tab');});
  await page.close();
 }
 }finally{await browser.close();}
 console.log('PASS live WAN selection, failover/failback, unavailable state, unsaved settings, and locale');
})().catch(e=>{console.error(e);process.exitCode=1;});
