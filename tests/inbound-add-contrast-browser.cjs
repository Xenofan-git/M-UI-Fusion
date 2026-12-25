'use strict';
const fs=require('node:fs'),assert=require('node:assert/strict'),{chromium}=require('playwright-core');
const html=fs.readFileSync('web/index.html','utf8');
const markup=html.match(/<button class="inbound-pill" id="add-inbound">[\s\S]*?<\/button>/)[0];
const styles=[...html.matchAll(/<style(?:\s[^>]*)?>([\s\S]*?)<\/style>|<link rel="stylesheet" href="static\/([^"?]+\.css)(?:\?[^"]*)?"([^>]*)>/g)];
function sheet(theme,legacy){
 let css=styles.filter(m=>!m[3]?.includes('data-ui-only=')||m[3].includes('data-ui-only="'+theme+'"')).map(m=>m[1]??fs.readFileSync('web/'+m[2],'utf8')).join('\n');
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
  const page=await browser.newPage({viewport:{width:390,height:900},reducedMotion:'reduce'});
  await page.setContent('<html><head><style>'+sheet(theme,legacy)+'</style></head><body><section id="view-inbounds" class="view active"><div class="inbounds-card"><div class="inbounds-actions">'+markup+'</div></div></section></body></html>');
  const button=page.locator('#add-inbound');
  await button.evaluate(e=>{e.addEventListener('click',()=>window.clicked=(window.clicked||0)+1)});
  for(const mode of ['light','dark','ultra-dark'])for(const skin of ['none','ivory','graphite','emerald','aurora'])for(const width of [390,1440]){
   await page.setViewportSize({width,height:900});
   await page.evaluate(({theme,mode,skin})=>{const r=document.documentElement;r.dataset.uiTheme=theme;r.dataset.theme=mode;r.classList.toggle('dark',mode!=='light');document.body.classList.toggle('dark',mode!=='light');document.body.classList.toggle('ultra-dark',mode==='ultra-dark');if(skin==='none')delete r.dataset.colorSkin;else r.dataset.colorSkin=skin;},{theme,mode,skin});
   await button.evaluate(e=>{e.disabled=false;e.blur()});await page.mouse.move(0,0);
   const check=async state=>{
    const style=await button.evaluate(e=>{const s=getComputedStyle(e),i=getComputedStyle(e.querySelector('svg')),r=e.getBoundingClientRect();return {fg:s.webkitTextFillColor||s.color,bg:s.backgroundColor,img:s.backgroundImage,icon:i.color,opacity:s.opacity,x:r.x,right:r.right,height:r.height,visible:s.visibility,before:getComputedStyle(e,'::before').content,after:getComputedStyle(e,'::after').content}});
    const label=JSON.stringify({theme,legacy,mode,skin,width,state,style});assert.equal(style.img,'none',label);assert.equal(style.opacity,'1',label);assert.equal(style.icon,style.fg,label);assert.equal(style.before,'none',label);assert.equal(style.after,'none',label);
    const c=ratio(style.fg,style.bg);assert(c>=4.5,label);min=Math.min(c,min);
    assert(style.visible==='visible'&&style.height>=24&&style.x>=0&&style.right<=width+1,label);checks++;
   };
   await check('normal');await button.hover();await check('hover');await page.mouse.down();await check('active');await page.mouse.up();
   await page.mouse.move(0,0);await page.keyboard.press('Tab');await button.focus();await check('focus');
   await button.evaluate(e=>e.disabled=true);await check('disabled');
  }
  assert(await page.evaluate(()=>window.clicked>0),'click listener not called');await page.close();
 }
 }finally{await browser.close()}
 console.log('PASS '+checks+' inbound add contrast checks, minimum '+min.toFixed(2)+':1');
})().catch(e=>{console.error(e);process.exitCode=1});
