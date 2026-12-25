import assert from 'node:assert/strict';
import test from 'node:test';
import {downloadPixProject} from '../../frontend/data/pix-install.js';

test('downloads a compatible shader through the existing background installer',async()=>{
 const calls=[];
 const states=[{busy:false},{busy:true,operation:'ours',percent:40},{busy:false,operation:'ours',percent:100}];
 const api={
  ModInstallState:async()=>states.shift(),
  ShaderVersions:async(...args)=>{calls.push(args);return [
   {id:'beta',games:['1.21.1'],release:'beta'},{id:'wrong',games:['1.21.4'],release:'release'},
   {id:'best',games:['1.21.1'],release:'release'},
  ];},
  PrepareShader:async(...args)=>{
   calls.push(args);
   return {id:'ours',target:{name:'Fabric'},entries:[{
    project:{id:'shader',provider:'modrinth'},version:{filename:'Pack-v2.zip'},
   }]};
  },
  InstallMod:async(...args)=>calls.push(args),
 };
 const result=await downloadPixProject(api,{id:'shader',kind:'shaders',provider:'modrinth'},
  {game:'1.21.1',profileID:'installed-fabric'},{},new AbortController().signal,{
   onProgress:percent=>calls.push(percent),pause:async()=>{},
  });
 assert.deepEqual(calls,[['modrinth','shader','1.21.1'],['modrinth','shader','best','installed-fabric'],['ours',true],40]);
 assert.deepEqual(result,{status:'installed',profile:'Fabric',filename:'Pack-v2.zip'});
});

test('a different completed operation cannot count as the agent download',async()=>{
 const states=[{busy:false},{busy:false,operation:'unrelated'}];
 const api={ModInstallState:async()=>states.shift(),
  ShaderVersions:async()=>[{id:'file',games:['1.21.1']}],PrepareShader:async()=>({id:'ours'}),
  InstallMod:async()=>{},
 };
 const result=await downloadPixProject(api,{id:'shader',kind:'shaders',provider:'modrinth'},
  {game:'1.21.1',profileID:'build'},{},new AbortController().signal,{pause:async()=>{}});
 assert.equal(result.status,'status_unavailable');
});
