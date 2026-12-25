import assert from 'node:assert/strict';
import test from 'node:test';
import {appearanceSnapshot,buildAppearancePatch,previewDifferences,revertPreview} from '../../frontend/data/appearance-preview.js';
import {createPixMemory,launcherPixTools} from '../web/pix-agent.js';

test('appearance patch modifies only supported controls and uses the actual UI range',()=>{
 const fields={opacity:{min:'35',max:'100',step:'1'},blur:{min:'0',max:'30',step:'1'},
  theme:{options:[{value:'midnight',disabled:false}]}};
 const values=buildAppearancePatch({opacity:15,blur:0,theme:'midnight',accent:'#BBAAFF',navText:'red',
  particlesEnabled:false,background:'/fake/path',fontFile:'hidden',external:'never'},fields);
 assert.deepEqual(values,{opacity:35,blur:0,theme:'midnight',accent:'#bbaaff',particlesEnabled:false});
 assert.equal(appearanceSnapshot({background:'local-file',opacity:60}).hasBackground,true);
 assert.equal(Object.hasOwn(appearanceSnapshot({background:'local-file'}),'background'),false);
});

test('undo is conditional on the original change still being present',()=>{
 const changes=previewDifferences({opacity:100,blur:0},{opacity:70,blur:10});
 assert.deepEqual(revertPreview({opacity:70,blur:14},changes),{opacity:100});
});

test('agent action history persists across messages and never sends the undo function to the model',async t=>{
 const memory=createPixMemory();
 const flags=[];
 const {signal}=new AbortController();
 globalThis.window={SintetAppearance:{async pixAppearance(action,args){
  assert.equal(action,'apply');
  assert.equal(args.opacity,70);
  return {status:'preview',undo:async isCurrent=>{
   assert.equal(isCurrent(),true);
   flags.push('restored');
   return {status:'undone'};
  }};
 }}};
 t.after(()=>delete globalThis.window);
 const execute=launcherPixTools({},signal,()=>{},()=>true,memory);
 assert.deepEqual(await execute('preview_appearance',{opacity:70}),{status:'preview'});
 const nextMessage=launcherPixTools({},signal,()=>{},()=>true,memory);
 assert.equal((await nextMessage('list_recent_actions',{})).actions.length,1);
 assert.equal((await nextMessage('undo_recent_action',{scope:'appearance'})).status,'undone');
 assert.deepEqual(flags,['restored']);
 assert.equal((await nextMessage('undo_recent_action',{})).status,'nothing_to_undo');
 memory.clear();
 await execute('preview_appearance',{opacity:70});
 assert.equal(memory.recent().length,0);
});

test('launcher patches preserve omitted preferences and can restore default language',async()=>{
 const {launcherSettingsSnapshot,mergePixLauncherSettings,settingChanges,settingRollback}=await import('../../frontend/data/pix-settings.js');
 const before={memoryMB:4096,autoMemory:true,javaPath:'local path',gameDirectory:'local directory',
  gamePreferences:{fov:'90',language:'en_us'}};
 const next=mergePixLauncherSettings(before,{memoryMB:6144,shaderLanguage:'ru',gameVolume:30,javaPath:'bogus'});
 assert.equal(next.autoMemory,false);
 assert.equal(next.javaPath,'local path');
 assert.equal(next.gamePreferences.masterVolume,'30');
 assert.equal(next.gamePreferences.fov,'90');
 const orig=launcherSettingsSnapshot(before),changed=launcherSettingsSnapshot(next);
 assert.equal(Object.hasOwn(changed,'javaPath'),false);
 const restored=mergePixLauncherSettings(next,settingRollback(changed,settingChanges(orig,changed)));
 assert.equal(restored.shaderLanguage,'');
 assert.equal(restored.autoMemory,true);
 assert.deepEqual(settingRollback({...changed,memoryMB:2048},settingChanges(orig,changed)),null);
});
