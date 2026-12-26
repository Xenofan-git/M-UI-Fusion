'use strict';
const fs=require('node:fs'),assert=require('node:assert/strict'),{chromium}=require('playwright-core');
const html=fs.readFileSync('web/index.html','utf8');
const source=fs.readFileSync('web/mihomo-settings.js','utf8');
const start=source.indexOf('  function openMihomoStatusDialog(kind){');
const end=source.indexOf('\n  async function restartMihomoFromSettings()',start);
assert(start>=0&&end>start);
const snippet=source.slice(start,end)+'\nwindow.__dialog=openMihomoStatusDialog;';
const styles=[...html.matchAll(/<style(?:\s[^>]*)?>([\s\S]*?)<\/style>|<link rel="stylesheet" href="static\/([^"?]+\.css)(?:\?[^"]*)?"([^>]*)>/g)];
assert(styles.some(m=>m[2]==='action-button-feedback.css'),'test must use production action feedback CSS');
function sheet(theme,legacy){
 let css=styles.filter(m=>!m[3]?.includes('data-ui-only=')||m[3].includes('data-ui-only="'+theme+'"')).map(m=>m[1]??fs.readFileSync('web/'+m[2],'utf8')).join('\n');
 // Reproduce old Chromium's invalid-at-computed-value gradient variables.
 if(legacy)css=css.replace(/--mui-press-(?:top|bottom):[^;]+;/g,'').replace(/--lb-(?:top|bottom|highlight):[^;]+;/g,'');
 return css;
}
function lum(s){return (s.match(/\d+/g)||[]).slice(0,3).map(Number).map(n=>n/255).map(v=>v<=.04045?v/12.92:((v+.055)/1.055)**2.4).reduce((a,v,i)=>a+v*[.2126,.7152,.0722][i],0)}
function ratio(a,b){const x=lum(a),y=lum(b);return (Math.max(x,y)+.05)/(Math.min(x,y)+.05)}
(async()=>{
 const browser=await chromium.launch({executablePath:process.env.MUI_CHROME||process.env.MUI_CHROMIUM||'/usr/bin/chromium',headless:true,args:['--no-sandbox']});
 let checks=0,min=Infinity;
 try{
  for(const theme of ['liquid','md3','shadcn'])for(const legacy of [false,true]){
   const page=await browser.newPage({viewport:{width:390,height:850},reducedMotion:'reduce'});
   await page.setContent('<html><head><style>'+sheet(theme,legacy)+'</style></head><body><button id="launch">Save</button></body></html>');
   await page.evaluate(()=>{window.muiT=key=>key==='common.close'?'Закрыть':key==='mh.operationFailureTitle'?'Не удалось выполнить операцию':key});
   await page.addScriptTag({content:snippet});
   for(const mode of ['light','dark','ultra-dark'])for(const skin of ['none','ivory','graphite','emerald','aurora'])for(const width of [390,1440]){
    await page.setViewportSize({width,height:850});
    await page.evaluate(({theme,mode,skin})=>{const r=document.documentElement;r.dataset.uiTheme=theme;r.dataset.theme=mode;r.classList.toggle('dark',mode!=='light');document.body.classList.toggle('dark',mode!=='light');document.body.classList.toggle('ultra-dark',mode==='ultra-dark');if(skin==='none')delete r.dataset.colorSkin;else r.dataset.colorSkin=skin;document.querySelector('#launch').focus();window.__activeDialog=window.__dialog('save');},{theme,mode,skin});
    const status=page.locator('#mihomo-operation-status');
    const button=status.locator('button.mui-status-error-close');
    assert(await button.isHidden(),'pending must not expose close button');
    await page.evaluate(()=>window.__activeDialog.set('error','TProxy WAN option "Только eth0" is missing or can bypass the VPN'));
    assert.equal(await button.textContent(),'Закрыть');
    const check=async state=>{
     const style=await button.evaluate(e=>{const s=getComputedStyle(e),r=e.getBoundingClientRect();return {fg:s.webkitTextFillColor||s.color,bg:s.backgroundColor,img:s.backgroundImage,opacity:s.opacity,x:r.x,right:r.right,height:r.height,visible:s.visibility,before:getComputedStyle(e,'::before').content,after:getComputedStyle(e,'::after').content,outline:s.outlineStyle}});
     const label=JSON.stringify({theme,legacy,mode,skin,width,state,style});
     assert.equal(style.img,'none',label);assert.equal(style.opacity,'1',label);assert.equal(style.before,'none',label);assert.equal(style.after,'none',label);
     const c=ratio(style.fg,style.bg);assert(c>=4.5,label);min=Math.min(c,min);
     assert(style.visible==='visible'&&style.height>=24&&style.x>=0&&style.right<=width+1,label);
     if(state==='focus')assert.equal(style.outline,'solid',label);
     checks++;
    };
    await check('focus');
    await button.evaluate(e=>e.blur());await page.mouse.move(0,0);await check('normal');
    await button.hover();await check('hover');await page.mouse.down();await check('active');await page.mouse.up();
    // On pointer-up the live production click handler closes the modal.
    assert.equal(await status.count(),0,'error dismiss action must close the dialog');
    assert.equal(await page.evaluate(()=>document.activeElement.id),'launch','restore previous focus');
   }
   await page.close();
  }
 }finally{await browser.close()}
 console.log('PASS '+checks+' operation-error Close button checks, minimum '+min.toFixed(2)+':1');
})().catch(e=>{console.error(e);process.exitCode=1});
