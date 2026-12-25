import assert from 'node:assert/strict';
import test from 'node:test';
import {runPixAgent,launcherPixTools} from '../web/pix-agent.js';

function result(id,name,args={}){
 return {call:{id,function:{name,arguments:JSON.stringify(args)}}};
}

test('a real tool result guides the following step and preserves the existing install confirmation',async t=>{
 const seen=[];
 const sodium={id:'catalog-id',kind:'mods',provider:'modrinth',name:'Sodium'};
 globalThis.window={
  SintetLauncher:{pixProfile:()=>({id:'current',game:'1.21.1',loader:'fabric',installed:true})},
  SintetWorkshop:{
   findPixCatalog:async(category,query,source,filters)=>{
    seen.push([category,query,source,filters.game,filters.loader]);
    return {status:'ok',cards:[sodium]};
   },
   installPixProject:async(item,filters)=>{
    seen.push([item.id,filters.profileID]);
    return {status:'installed',profile:'Example'};
   },
  },
 };
 globalThis.document={querySelector:()=>null};
 t.after(()=>{delete globalThis.window;delete globalThis.document});
 const {signal}=new AbortController();
 const progress=()=>{};
 const execute=launcherPixTools({},signal,progress,()=>true);
 const reply=await runPixAgent({signal,progress,execute,decide:async steps=>{
  if(!steps.length)return result('one','get_selected_profile');
  if(steps.length===1){
   assert.equal(steps[0].result.profile.game,'1.21.1');
   return result('two','find_catalog_projects',{category:'mods',query:'Sodium',source:'modrinth'});
  }
  if(steps.length===2)return result('three','install_catalog_project',{reference:steps[1].result.items[0].reference});
  assert.equal(steps[2].result.status,'installed');
  return {reply:'Sodium на месте!'};
 }});
 assert.equal(reply,'Sodium на месте!');
 assert.deepEqual(seen,[['mods','Sodium','modrinth','1.21.1','fabric'],['catalog-id','current']]);
});

test('cancellation prevents follow-up launch',async()=>{
 const {signal}=new AbortController(),calls=[];
 const reply=await runPixAgent({signal,progress(){},decide:async steps=>steps.length
  ?result('two','play_minecraft'):result('one','install_catalog_project'),execute:async name=>{
   calls.push(name);
   return {status:'cancelled'};
  }});
 assert.equal(reply,'Установку отменили. Стоп!');
 assert.deepEqual(calls,['install_catalog_project']);
});

test('a missing compatible loader prevents a dependent launch',async()=>{
 const {signal}=new AbortController(),calls=[];
 const reply=await runPixAgent({signal,progress(){},decide:async steps=>steps.length
  ?result('two','play_minecraft'):result('one','install_catalog_project'),execute:async name=>{
   calls.push(name);
   return {status:'loader_required'};
  }});
 assert.equal(reply,'Сначала нужно закончить установку.');
 assert.deepEqual(calls,['install_catalog_project']);
});
