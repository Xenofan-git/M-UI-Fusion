'use strict';
const assert=require('node:assert/strict'),fs=require('node:fs'),vm=require('node:vm');
const html=fs.readFileSync('web/index.html','utf8');
const a=html.indexOf('    async function updateGeofiles(){'),b=html.indexOf('    async function restoreBackup(',a);
assert(a>=0&&b>a);
const src=html.slice(a,b);
(async()=>{
 let calls=[], button={disabled:false,setAttribute(){}}, spinner={hidden:true}, field={value:"Foreign",selectedOptions:[{disabled:false}],disabled:false}, alerts=[], answer=false, dirty=false, missing=[], confirmationText='', done=false;
 const context={$:id=>id==='#geo-update-spinner'?spinner:id==='#geo-update-channel'?field:button,window:{MUIMihomoSettings:{isDirty:()=>dirty,refreshOutbounds:()=>{}}},muiT:k=>k,muiAlert:async(message,options)=>{alerts.push({message,options});assert.equal(options.autoCloseMs,5000);assert(spinner.hidden&&!button.disabled&&!field.disabled);},refresh:async()=>{done=true;},muiConfirm:async(text,opts)=>{confirmationText=text;assert.equal(opts.confirmText,'mihomo.geofilesButton');assert.equal(opts.cancelText,'common.cancel');return answer;},api:async(path,opts)=>{assert.equal(path,'/api/geofiles/update');assert.equal(opts.headers['X-MUI-Geo-Update'],'1');const input=JSON.parse(opts.body);calls.push(input);if(input.action==='prepare')return {id:'fixture',missing};return {};}};
 vm.createContext(context);vm.runInContext(src,context);
 missing=[{rule:'GEOSITE,lost',target:'Foreign',categories:[{kind:'GEOSITE',name:'lost'}]}];
 await context.updateGeofiles();assert.deepEqual(calls.map(x=>x.action),['prepare','cancel']);assert(confirmationText.includes('GEOSITE: lost')&&confirmationText.includes('Foreign')&&confirmationText.includes('geoUpdate.continue'));assert(!done);assert.equal(alerts.length,0);assert.equal(calls[0].channel,'Foreign');
 calls=[];answer=true;await context.updateGeofiles();assert.deepEqual(calls.map(x=>x.action),['prepare','apply']);assert.equal(calls[1].confirmMissing,true);assert(done);assert.equal(alerts.at(-1).options.success,true);
 calls=[];missing=[];field.value='DIRECT';await context.updateGeofiles();assert.deepEqual(calls.map(x=>x.action),['prepare','apply']);assert.equal(calls[1].confirmMissing,false);assert.equal(calls[0].channel,'DIRECT');
 calls=[];dirty=true;await context.updateGeofiles();assert.equal(calls.length,0);assert.equal(alerts.at(-1).options.error,true);
 console.log('PASS Geo update preview, explicit consent, cancellation and no-missing path');
})().catch(e=>{console.error(e);process.exitCode=1;});

