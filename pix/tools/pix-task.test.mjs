import assert from 'node:assert/strict';
import test from 'node:test';
import {createPixTaskStore,reconcilePixStep} from '../web/pix-task.js';
import {runPixAgent} from '../web/pix-agent.js';

const id='b261a0a2-cc59-4aa0-9205-79fa80ba6cbb';
const call={id:'create-first',function:{name:'create_build',arguments:'{"name":"Example"}'}};

test('a saved checkpoint is available on reopening the same account only',()=>{
 const map=new Map();
 const store={getItem:key=>map.get(key),setItem:(key,value)=>map.set(key,value),removeItem:key=>map.delete(key)};
 const task=createPixTaskStore(store,id);
 task.checkpoint({message:'Create a build',history:[],steps:[],pending:{call}});
 task.savePreferences({loader:'fabric'});
 const reopened=createPixTaskStore(store,id);
 assert.equal(reopened.read().pending.call.id,'create-first');
 assert.equal(reopened.preferences().loader,'fabric');
 assert.equal(createPixTaskStore(store,'e22a01a2-cc59-4aa0-9205-79fa80ba6cbb').read(),null);
});

test('resume recognizes a completed build and never repeats the creation',async()=>{
 const {signal}=new AbortController();
 const pending={call,receipt:{kind:'create_build',id:'build-example',profile:{name:'Example'}}};
 const api={State:async()=>({busy:false}),Installed:async key=>key==='build-example'};
 const reply=await runPixAgent({
  pending,signal,progress(){},execute:async()=>assert.fail('creation must not run again'),
  recover:step=>reconcilePixStep(api,step,signal,async()=>{}),
  decide:async steps=>{assert.equal(steps[0].result.status,'created');return {reply:'Готово!'};},
 });
 assert.equal(reply,'Готово!');
});

test('an unverified mutation is never dispatched again on resume',async()=>{
 const {signal}=new AbortController();
 const reply=await runPixAgent({
  pending:{call},signal,progress(){},execute:async()=>assert.fail('unsafe replay'),
  recover:step=>reconcilePixStep({},step,signal,async()=>{}),
  decide:async()=>({call:{...call,id:'second'}}),
 });
 assert.match(reply,/не подтверждён/);
});

test('after launcher restart, a known incomplete build resumes with the same id',async()=>{
 const {signal}=new AbortController();
 let restarted=false;
 const api={State:async()=>({}),Installed:async()=>restarted,
  WorkshopBuilds:async()=>[{id:'original',game:'1.21.1',loader:'fabric'}],
  InstallWorkshopBuild:async id=>{assert.equal(id,'original');restarted=true;},
 };
 const pending={call,receipt:{kind:'create_build',id:'original',profile:{game:'1.21.1',loader:'fabric'}}};
 assert.equal((await reconcilePixStep(api,pending,signal,async()=>{})).status,'created');
});
