import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import test from 'node:test';
import {gunzipSync} from 'node:zlib';
import {createPixTaskAnimation,pixGestures,pixAppearances,pixDepartures} from '../web/pix-task-animation.js';
import {pixMaintenanceTools} from '../web/pix-maintenance.js';

test('task states and gestures use the production model clips',()=>{
 const {clips}=JSON.parse(gunzipSync(readFileSync(new URL('../web/assets/model.json.gz',import.meta.url))));
 const animation=createPixTaskAnimation();
 for(const [name] of [...pixAppearances,...pixDepartures])assert.equal(clips[name].loop,'once');
 animation.appear(0);
 assert.equal(animation.clip(0),'appear_soft_smile');
 animation.reset();
 for(const [phase,name] of [['thinking','Thinking'],['work','Working / Building'],['download','Loading'],['waiting','Загружаюсь / Лагаю']]){
  animation.phase(phase);
  assert.equal(animation.clip(0),name);
  assert.equal(clips[name].loop,'loop');
 }
 for(const [gesture,[name,duration]] of Object.entries(pixGestures)){
  assert.ok(clips[name]);
  assert.ok(animation.gesture(gesture,0));
  assert.equal(animation.clip(duration-1),name);
  assert.equal(animation.clip(duration),'Загружаюсь / Лагаю');
 }
 animation.finish('failed',0);
 assert.equal(animation.clip(1999),'Error / Sad');
 assert.equal(animation.clip(100,true),null);
 assert.equal(animation.clip(2000),null);
});

test('an explicit gesture survives the assistant finishing its reply',()=>{
 const animation=createPixTaskAnimation();
 animation.gesture('dance',100);
 animation.phase('thinking');
 animation.finish('animated',200);
 assert.equal(animation.clip(4100-1),'dance');
 assert.equal(animation.clip(4100),null);
});

test('plain checks stay previews and explicit updates keep stable releases by default',async()=>{
 const calls=[],seen=[];
 const api={RunSintedotReport:async(...args)=>{
  calls.push(args);
  return {preview:args[2].dryRun,stage:'Проверка завершена',changes:['example']};
 }};
 const tools=pixMaintenanceTools(api,{findProfile:async()=>({id:'build-1'}),canAct:()=>true,
  progress(){},notifyBuild:id=>seen.push(id)});
 assert.equal((await tools.maintain_build({mode:'game'})).status,'checked');
 assert.equal((await tools.maintain_build({mode:'update',apply:true})).status,'updated');
 assert.deepEqual(calls,[
  ['build-1','game',{dryRun:true,checkConfigs:false,stableOnly:true}],
  ['build-1','update',{dryRun:false,checkConfigs:false,stableOnly:true}],
 ]);
 assert.deepEqual(seen,['build-1']);
});

test('backing up a selected build keeps the configured destination local',async()=>{
 const secret='C:/private/backup';
 const api={GetSettings:async()=>({settings:{instanceBackup:{directory:secret,keep:8,all:true,items:['worlds']}}}),
  RunInstanceBackup:async prefs=>{
   assert.deepEqual(prefs,{directory:secret,keep:8,all:false,profiles:['build-1'],items:['worlds']});
   return {copied:1};
  }};
 const tools=pixMaintenanceTools(api,{findProfile:async()=>({id:'build-1'}),canAct:()=>true,progress(){}});
 assert.deepEqual(await tools.create_build_backup({}),{status:'backup_created',count:1});
});