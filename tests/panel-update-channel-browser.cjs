'use strict';
const fs=require('node:fs'),assert=require('node:assert/strict'),{chromium}=require('playwright-core');
(async()=>{
 const html=fs.readFileSync('web/index.html','utf8');
 const styles=[...html.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>|<link\b[^>]*rel="stylesheet"[^>]*href="static\/([^"?]+)[^"]*"[^>]*>/gi)].map(m=>'<style>'+(m[1]!==undefined?m[1]:fs.readFileSync('web/'+m[2],'utf8'))+'</style>').join('');
 const geoSource=html.slice(html.indexOf('    async function refreshGeoChannels(){'),html.indexOf('    async function restoreBackup('));
 const basics=html.slice(html.indexOf('<form id="mihomo-basics-form"'),html.indexOf('</form>',html.indexOf('<form id="mihomo-basics-form"'))+7);
 const version=html.slice(html.indexOf('id="version-modal"'),html.indexOf('id="backup-modal"'));
 assert(!version.includes('id="update-geofiles"'));
 assert(basics.includes('id="update-geofiles"')&&basics.includes('https://github.com/MetaCubeX/meta-rules-dat/releases/tag/latest'));
 const browser=await chromium.launch({executablePath:process.env.MUI_CHROME||'/usr/bin/chromium',headless:true,args:['--no-sandbox']});
 try{
 for(const theme of ['liquid','md3','shadcn'])for(const mode of ['light','dark','ultra-dark'])for(const width of [390,1440]){
  const page=await browser.newPage({viewport:{width,height:900}});
  await page.setContent('<html data-ui-theme="'+theme+'" data-theme="'+mode+'"><head>'+styles+'</head><body>'+basics+'</body></html>');
  await page.evaluate(mode=>{document.body.classList.toggle('dark',mode!=='light');document.documentElement.classList.toggle('dark',mode!=='light');window.muiT=k=>k;},mode);
  await page.addScriptTag({content:fs.readFileSync('web/dialog.js','utf8')});
  const list=page.locator('.basics-sections > details');
  assert.equal(await list.nth(1).getAttribute('id'),'basics-geofiles');
  await page.locator('#basics-geofiles summary').click();
  assert(await page.locator('#update-geofiles').isVisible());
  await page.evaluate(()=>{window.result=undefined;window.muiChoose('Канал загрузки обновлений',[{options:[{value:'DIRECT',text:'Direct'}]},{label:'Балансировщики',options:[{value:'Foreign',text:'Foreign'}]},{label:'Исходящие',options:[{value:'Node',text:'Very long outgoing connection for a responsive selector'}]}],'DIRECT',{title:'Обновить панель',description:'По умолчанию Direct. При ограничении доступа к GitHub выберите исходящий канал.',confirmText:'Проверить обновления'}).then(x=>window.result=x);});
  const select=page.locator('.mui-dialog select');await select.waitFor();assert.equal(await select.inputValue(),'DIRECT');
  assert.deepEqual(await select.locator('option').evaluateAll(els=>els.map(e=>e.value)),['DIRECT','Foreign','Node']);
  assert.deepEqual(await select.locator('optgroup').evaluateAll(els=>els.map(e=>e.label)),['Балансировщики','Исходящие']);
  assert((await page.locator('.mui-dialog-hint').textContent()).includes('GitHub'));
  const directBounds=await select.evaluate(e=>({width:e.offsetWidth,height:e.offsetHeight,wrapperWidth:e.parentElement.offsetWidth,wrapperHeight:e.parentElement.offsetHeight,position:getComputedStyle(e).position}));
  assert(directBounds.height>=42&&directBounds.width<240,JSON.stringify({theme,mode,width,directBounds}));
  const styled=await select.evaluate(e=>({font:getComputedStyle(e).fontSize,appearance:getComputedStyle(e).appearance,arrow:getComputedStyle(e.parentElement,'::after').borderRightWidth}));
  assert.equal(styled.font,'16px');assert.equal(styled.appearance,'none');assert.equal(styled.arrow,'2px');
  await select.selectOption('Node');const wideBounds=await select.boundingBox();assert(wideBounds.width>directBounds.width&&wideBounds.x+wideBounds.width<=width+1);
  const bounds=await page.locator('.mui-dialog-panel').boundingBox();assert(bounds.x>=0&&bounds.x+bounds.width<=width+1);
  await select.selectOption('Foreign');await page.locator('#mui-dialog-confirm').click();assert.equal(await page.evaluate(()=>window.result),'Foreign');
  await page.evaluate(()=>{window.result=undefined;window.muiChoose('Канал',[{options:[{value:'DIRECT',text:'Direct'}]}],'DIRECT').then(x=>window.result=x);});
  await page.locator('.mui-dialog select').waitFor();await page.keyboard.press('Escape');assert.equal(await page.evaluate(()=>window.result),null);
  // Drive the actual click handler with controlled server responses.
  await page.addScriptTag({content:geoSource});
  await page.evaluate(()=>{
    window.$=s=>document.querySelector(s);window.toast=()=>{};
    window.refresh=async()=>{};
    window.MUIMihomoSettings={isDirty:()=>false,refreshOutbounds:()=>{}};
    window.geoCalls=[];
    window.api=async(path,opts)=>{
      if(path==='/api/geofiles/update?channels=1')return {channels:[{kind:'direct',name:'DIRECT'},{kind:'proxy',name:'Node'},{kind:'group',name:'Foreign'}]};
      const request=JSON.parse(opts.body);window.geoCalls.push(request);
      if(request.action==='prepare')return await new Promise(resolve=>window.geoPrepare=resolve);
      if(request.action==='apply')return await new Promise((resolve,reject)=>{window.geoApply=resolve;window.geoFail=reject;});
      return {};
    };
    document.querySelector('#update-geofiles').onclick=window.updateGeofiles;
  });
  await page.evaluate(()=>window.refreshGeoChannels());
  const channel=page.locator('#geo-update-channel');
  assert.equal(await channel.inputValue(),'DIRECT');assert.equal(await channel.evaluate(e=>getComputedStyle(e).appearance),'none');assert((await channel.evaluate(e=>e.offsetHeight))>=42);
  assert.deepEqual(await channel.locator('option').evaluateAll(els=>els.map(e=>e.value)),['DIRECT','Foreign','Node']);
  assert.deepEqual(await channel.locator('optgroup').evaluateAll(els=>els.map(e=>e.label)),['panelUpdate.balancers','panelUpdate.outbounds']);
  const rows=page.locator('#basics-geofiles .basics-row');
  assert((await rows.nth(1).locator('#geo-update-channel').count())===1);assert.equal(await rows.nth(1).locator('label').textContent(),'Использовать канал');
  await channel.selectOption('Foreign');
  const geoButton=page.locator('#update-geofiles'),spinner=page.locator('#geo-update-spinner');
  assert(!await spinner.isVisible());
  await geoButton.click();
  assert(await geoButton.isDisabled()&&await spinner.isVisible()&&await channel.isDisabled());
  assert.equal(await page.evaluate(()=>window.geoCalls.at(-1).channel),'Foreign');
  assert.equal(await geoButton.getAttribute('aria-busy'),'true');
  const circle=await spinner.locator('.geo-update-ring').boundingBox(),btn=await geoButton.boundingBox();
  assert(circle.x>=btn.x+btn.width-1 || circle.y>=btn.y+btn.height-1);
  assert.equal(await spinner.locator('.geo-update-ring').evaluate(e=>getComputedStyle(e).animationName),'mui-mihomo-status-spin');
  await page.evaluate(()=>window.geoPrepare({id:'fixture',missing:[]}));
  await page.waitForFunction(()=>typeof window.geoApply==='function');
  assert(await spinner.isVisible());
  await page.evaluate(()=>window.geoApply({}));
  const result=page.locator('.mui-dialog-alert');
  await result.waitFor();
  assert(!await spinner.isVisible()&&!await geoButton.isDisabled()&&!await channel.isDisabled());
  assert.equal(await result.locator('.mui-dialog-status-icon').textContent(),'✓');
  assert(await result.locator('.mui-dialog-message').textContent()==='geoUpdate.success');
  const resultBounds=await result.boundingBox();
  assert(Math.abs(resultBounds.x+resultBounds.width/2-width/2)<8);
  await page.locator('#mui-dialog-confirm').click();
  await result.waitFor({state:'detached'});
  await geoButton.click();
  await page.evaluate(()=>window.geoPrepare({id:'fixture',missing:[{rule:'GEOSITE,lost',target:'Foreign',categories:[{kind:'GEOSITE',name:'lost'}]}]}));
  await page.locator('#mui-dialog-cancel').waitFor();
  assert(!await spinner.isVisible()&&await geoButton.isDisabled());
  await page.locator('#mui-dialog-cancel').click();
  await page.waitForFunction(()=>!document.querySelector('#update-geofiles').disabled);
  assert(!await result.isVisible());
  assert.equal(await page.evaluate(()=>window.geoCalls.at(-1).action),'cancel');
  // Error and timed close on one layout, manual close on remaining layouts.
  await geoButton.click();
  await page.evaluate(()=>{window.geoApply=undefined;window.geoPrepare({id:'fixture',missing:[]});});
  await page.waitForFunction(()=>typeof window.geoApply==='function');
  await page.evaluate(()=>window.geoFail(Error('fixture failure')));
  await result.waitFor();
  assert.equal(await result.locator('.mui-dialog-status-icon').textContent(),'!');
  assert((await result.locator('.mui-dialog-message').textContent()).includes('fixture failure'));
  assert(!await spinner.isVisible()&&!await geoButton.isDisabled());
  if(theme==='liquid'&&mode==='light'&&width===390){
    const since=Date.now();await result.waitFor({state:'detached',timeout:6500});
    assert(Date.now()-since>=4200);
  }else await page.locator('#mui-dialog-confirm').click();
  await page.close();
 }
 }finally{await browser.close();}
 console.log('PASS: update channel modal, group ordering, default, cancellation and Geo channel/selection, progress, success/error, cancellation and auto-close in 18 layouts');
})().catch(e=>{console.error(e);process.exitCode=1;});

