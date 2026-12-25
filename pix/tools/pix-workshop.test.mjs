import assert from 'node:assert/strict';
import test from 'node:test';
import {pixWorkshopTools} from '../web/pix-workshop.js';

const build={id:'build-horror-123456789a',name:'Horror',game:'1.21.4',loader:'fabric',loaderVersion:'0.17.0'};
const context={
 signal:new AbortController().signal,canAct:()=>true,findProfile:async()=>build,notifyBuild(){},progress(){},
 remember(){},refresh:async()=>{},
};

test('deleting the current build requires confirmation for its exact name and ID',async()=>{
 const deleted=[];
 const api={WorkshopBuilds:async()=>[build],DeleteWorkshopBuild:async id=>deleted.push(id)};
 let approved=false;
 const tools=pixWorkshopTools(api,{...context,confirm:async(_title,name)=>{
  assert.equal(name,build.name);
  return approved;
 }});
 assert.equal((await tools.delete_build({})).status,'cancelled');
 assert.equal((await tools.delete_build({profile:'Missing'})).status,'local_build_not_found_or_ambiguous');
 assert.deepEqual(deleted,[]);
 approved=true;
 assert.equal((await tools.delete_build({})).status,'deleted');
 assert.deepEqual(deleted,[build.id]);
});

test('an old installed version cannot count as a completed build update',async()=>{
 const api={WorkshopBuilds:async()=>[build],ListVersions:async()=>({versions:[{id:'1.21.6',type:'release'}]}),
  LoaderVersions:async()=>['0.17.1'],UpdateWorkshopBuildVersion:async(...args)=>{
   assert.deepEqual(args,[build.id,'1.21.6','fabric','0.17.1']);
  },State:async()=>({profile:build.id,busy:false}),Installations:async()=>[{...build,base:build.game}],
 };
 const tools=pixWorkshopTools(api,{...context,confirm:async()=>true});
 assert.equal((await tools.change_build_version({game:'1.21.6'})).status,'interrupted_unverified');
});

test('shader presets use the installed file, preserve other settings and support undo',async()=>{
 let value='high',revision='before',undo;
 const api={LocalWorkshop:async()=>[{name:'Complementary',filename:'Complementary-r5.zip',enabled:true}],
  LocalShaderOptions:async()=>({revision,profiles:[{name:'Low',values:{SHADOWS:'low'}}],
   groups:[{options:[{id:'SHADOWS',value,choices:['low','high']},{id:'WATER',value:'true'}]}]}),
  SaveLocalShaderOptions:async(id,filename,expected,changes)=>{
   assert.equal(filename,'Complementary-r5.zip');
   assert.equal(id,build.id);
   assert.equal(revision,expected);
   assert.deepEqual(Object.keys(changes),['SHADOWS']);
   value=changes.SHADOWS;
   revision+='-saved';
   return {status:'saved',revision};
  },
 };
 const tools=pixWorkshopTools(api,{...context,remember:(_description,action)=>{undo=action;}});
 assert.equal((await tools.set_shader_options({name:'Complementary',preset:'low'})).status,'saved');
 assert.equal(value,'low');
 assert.equal((await undo(()=>true)).status,'undone');
 assert.equal(value,'high');
});
