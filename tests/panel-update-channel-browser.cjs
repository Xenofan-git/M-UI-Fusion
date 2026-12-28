'use strict';
const fs=require('node:fs'),assert=require('node:assert/strict'),{chromium}=require('playwright-core');
(async()=>{
 const html=fs.readFileSync('web/index.html','utf8');
 const styles=[...html.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>|<link\b[^>]*rel="stylesheet"[^>]*href="static\/([^"?]+)[^"]*"[^>]*>/gi)].map(m=>'<style>'+(m[1]!==undefined?m[1]:fs.readFileSync('web/'+m[2],'utf8'))+'</style>').join('');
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
  await page.evaluate(()=>{window.result=undefined;window.muiChoose('Канал загрузки обновлений',[{options:[{value:'DIRECT',text:'Direct'}]},{label:'Балансировщики',options:[{value:'Foreign',text:'Foreign'}]},{label:'Исходящие',options:[{value:'Node',text:'Node'}]}],'DIRECT',{title:'Обновить панель',confirmText:'Проверить обновления'}).then(x=>window.result=x);});
  const select=page.locator('.mui-dialog select');await select.waitFor();assert.equal(await select.inputValue(),'DIRECT');
  assert.deepEqual(await select.locator('option').evaluateAll(els=>els.map(e=>e.value)),['DIRECT','Foreign','Node']);
  assert.deepEqual(await select.locator('optgroup').evaluateAll(els=>els.map(e=>e.label)),['Балансировщики','Исходящие']);
  const bounds=await page.locator('.mui-dialog-panel').boundingBox();assert(bounds.x>=0&&bounds.x+bounds.width<=width+1);
  await select.selectOption('Foreign');await page.locator('#mui-dialog-confirm').click();assert.equal(await page.evaluate(()=>window.result),'Foreign');
  await page.evaluate(()=>{window.result=undefined;window.muiChoose('Канал',[{options:[{value:'DIRECT',text:'Direct'}]}],'DIRECT').then(x=>window.result=x);});
  await page.locator('.mui-dialog select').waitFor();await page.keyboard.press('Escape');assert.equal(await page.evaluate(()=>window.result),null);
  await page.close();
 }
 }finally{await browser.close();}
 console.log('PASS: update channel modal, group ordering, default, cancellation and Geo files section in 18 layouts');
})().catch(e=>{console.error(e);process.exitCode=1;});

