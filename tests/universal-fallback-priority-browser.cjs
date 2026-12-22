'use strict';
const fs=require('node:fs'),assert=require('node:assert/strict'),{chromium}=require('playwright-core');
(async()=>{
 const browser=await chromium.launch({executablePath:process.env.MUI_CHROME||'/usr/bin/chromium',headless:true,args:['--no-sandbox']});
 try{
 for(const width of [1440,390]){
 const page=await browser.newPage({viewport:{width,height:900}});
 await page.setContent('<form id="editor"><select name="type"><option value="fallback">fallback</option><option value="select">select</option></select><label class="mihomo-field"><span>Участники</span><select name="proxies" multiple></select></label></form>');
 await page.addStyleTag({content:fs.readFileSync('web/mihomo-settings.css','utf8')});
 await page.addScriptTag({content:fs.readFileSync('web/mihomo-balancer-servers.js','utf8')});
 await page.evaluate(()=>{
  const form=document.querySelector('#editor'),group={kind:'group',type:'fallback',name:'Automatic',proxies:['Subscription','SOCKS']};
  const outbounds=[{name:'SOCKS',kind:'proxy',type:'socks5'},{name:'VLESS',kind:'proxy',type:'vless'}, {name:'Subscription',kind:'group',type:'url-test',subscriptionIds:['source']}];
  form.elements.proxies.replaceChildren(...outbounds.map(x=>new Option(x.name,x.name,false,group.proxies.includes(x.name))));
  window.fetch=async()=>({ok:true,json:async()=>({data:{available:true,nodes:[]}})});
  MUIBalancerServers.attach({form,group,subs:[],outbounds,persistedName:''});
 });
 const order=()=>page.evaluate(()=>MUIBalancerServers.getOrderedMembers());
 assert.deepEqual(await order(),['Subscription','SOCKS']);
 await page.locator('.fbs-add-toggle').click();
 await page.locator('.fbs-add-result').filter({hasText:'VLESS'}).click();
 assert.deepEqual(await order(),['Subscription','SOCKS','VLESS']);
 const row=name=>page.locator('.fbs-table-body tr[data-node="'+name+'"]');
 await row('VLESS').locator('[data-priority-delta="-1"]').click();
 await row('VLESS').locator('[data-priority-delta="-1"]').click();
 assert.deepEqual(await order(),['VLESS','Subscription','SOCKS']);
 assert.equal(await row('VLESS').locator('.fbs-priority-rank').textContent(),'1');
 assert.equal(await row('VLESS').locator('[data-priority-delta="-1"]').isDisabled(),true);
 await page.locator('[data-sort="name"]').click();
 assert.deepEqual(await order(),['VLESS','Subscription','SOCKS'],'view sorting changed priority');
 await row('Subscription').locator('.fbs-remove-member').click();
 assert.deepEqual(await order(),['VLESS','SOCKS']);
 const groupChoice=page.locator('.fbs-add-result').filter({hasText:'Subscription'});
 assert.match(await groupChoice.textContent(),/Группа · url-test/);
 await groupChoice.click();
 assert.deepEqual(await order(),['VLESS','SOCKS','Subscription']);
 await page.evaluate(()=>{document.querySelector('#editor').elements.type.value='select';MUIBalancerServers.refreshPriority();});
 assert.equal(await order(),null);
 await page.evaluate(()=>{document.querySelector('#editor').elements.type.value='fallback';MUIBalancerServers.refreshPriority();});
 assert.deepEqual(await order(),['VLESS','SOCKS','Subscription']);
 console.log('PASS mixed SOCKS5/VLESS/subscription membership and explicit fallback priority, viewport',width);
 await page.close();
 }
 }finally{await browser.close();}
})().catch(err=>{console.error(err);process.exitCode=1;});
