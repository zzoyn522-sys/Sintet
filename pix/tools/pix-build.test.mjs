import assert from 'node:assert/strict';
import test from 'node:test';
import {createPixBuild} from '../web/pix-build.js';

test('creates a build directly, resolves its loader and waits for that exact installation',async()=>{
 const calls=[];
 const states=[{}, {busy:true,profile:'new-build',percent:32}, {busy:false,profile:'new-build',percent:100}];
 const api={
  ListVersions:async()=>({latest:'1.21.6',versions:[{id:'1.21.6',type:'release'}]}),
  State:async()=>states.shift(),
  ModInstallState:async()=>({busy:false}),
  WorkshopBuilds:async()=>[],
  LoaderVersions:async(...args)=>{calls.push(args);return ['0.17.0'];},
  CreateWorkshopBuildWithIcon:async(...args)=>{
   calls.push(args);
   return {id:'new-build',name:args[0],game:args[1],loader:args[2]};
  },
  Installed:async id=>id==='new-build',
 };
 const result=await createPixBuild(api,{name:'Выживание',loader:'fabric'},{
  current:null,signal:new AbortController().signal,pause:async()=>{},
  progress:percent=>calls.push(percent),onChanged:()=>{},
 });
 assert.equal(result.status,'created');
 assert.equal(result.build.installed,true);
 assert.deepEqual(calls,[['1.21.6','fabric'],['Выживание','1.21.6','fabric','0.17.0','grass'],32]);
});

test('a duplicate name or unsupported release does not start creation',async()=>{
 const api={
  ListVersions:async()=>({latest:'1.21.6',versions:[{id:'1.21.6',type:'release'}]}),
  State:async()=>({busy:false}),ModInstallState:async()=>({busy:false}),
  WorkshopBuilds:async()=>[{name:'выживание'}],
  CreateWorkshopBuildWithIcon:async()=>assert.fail('must not create a duplicate or invalid build'),
 };
 const options={signal:new AbortController().signal,progress(){},pause:async()=>{}};
 assert.equal((await createPixBuild(api,{name:'Выживание'},options)).status,'name_taken');
 assert.equal((await createPixBuild(api,{game:'1.99.99'},options)).status,'version_unavailable');
});