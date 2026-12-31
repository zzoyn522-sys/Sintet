const assert=require("node:assert/strict");
const fs=require("node:fs"),path=require("node:path"),vm=require("node:vm");
const root=path.resolve(__dirname,".."),source=fs.readFileSync(path.join(root,"frontend","updates.js"),"utf8");
function element(id){
 const handlers={};return {id,hidden:true,disabled:false,open:false,value:"",textContent:"",dataset:{},options:[],handlers,
   classList:{toggle(){}},style:{setProperty(){}},toggleAttribute(){},setAttribute(){},addEventListener(k,f){(handlers[k]??=[]).push(f)},
   replaceChildren(...v){this.options=v;},showModal(){this.open=true;},close(v){this.open=false;this.returnValue=v;},
   async fire(k){for(const f of handlers[k]||[])await f({target:this});}};
}
async function fixture(platform, initial){
 const calls=[], elements=new Map(),winHandlers={}, errors=[];
 const make=id=>{if(!elements.has(id))elements.set(id,element(id));return elements.get(id)};
 const q=id=>make(id);
 const channel=q("#tester-update-channel");
 channel.options=[{value:"stable",textContent:"Стабильный"},{value:"beta",textContent:"BETA"}];
 let state={...initial};
 const api={
  UpdateState:async()=>({...state}),
  CheckForUpdates:async()=>{calls.push(["check"]);return {...state};},
  LauncherBuildInfo:async()=>({channel:initial.channel}),
  SetUpdateChannel:async name=>{calls.push(["channel",name]);state.channel=name;state.available=false;},
  InstallUpdate:async()=>{calls.push(["install"]);state.available=false;},
  ReturnToOfficialVersion:async()=>{calls.push(["return"]);state.canReturn=false;},
  RollbackLinuxUpdate:async()=>{calls.push(["rollback"]);state.linuxRollback=false;},
 };
 const document={hidden:false,documentElement:{dataset:{platform}}, querySelector:id=>id==="dialog[open]"?(q("#update-channel-confirm").open||q("#beta-rollback-confirm").open?{}:null):q(id),addEventListener(){}};
 const window={go:{main:{App:api}},SintetText:{translate:x=>x,format:(x,v)=>x.replace("%s",v)},SintetUI:{select:{refresh(){}}},toast:x=>errors.push(x),addEventListener(k,f){(winHandlers[k]??=[]).push(f)},dispatchEvent(e){for(const f of winHandlers[e.type]||[])f(e);}};
 const context={window,document,navigator:{userAgent:platform==="linux"?"Linux x86_64":"Windows NT"},Option:function(text,value){this.textContent=text;this.value=value},matchMedia:()=>({matches:false,addEventListener(){}}),setInterval:()=>1,clearInterval(){},setTimeout:()=>1,confirm:()=>true,CustomEvent:function(type,{detail}){this.type=type;this.detail=detail},console};
 vm.runInNewContext(source,context,{filename:"updates.js"});
 const settle=async()=>{for(let i=0;i<8;i++)await new Promise(setImmediate);};
 const update=async patch=>{state={...state,...patch};window.dispatchEvent({type:"sintet:update-state",detail:{...state}});await settle();};
 await settle();
 return {q,channel,calls,errors,update,settle,options:()=>channel.options.map(x=>[x.value,x.textContent])};
}
(async()=>{
 const l=await fixture("linux",{channel:"stable",tester:false,linuxManaged:true,linuxStatus:"Signed Alpha ready",available:false});
 assert.deepEqual(l.options(),[["stable","Alpha"]]);assert.equal(l.channel.value,"stable");assert.equal(l.q("#tester-update-settings").hidden,false);
 assert.equal(l.q("#linux-update-check").hidden,false);assert.equal(l.q("#linux-update-check").disabled,false);
 assert.equal(l.q("#linux-update-status").textContent,"Signed Alpha ready");assert.equal(l.q("#linux-update-rollback").hidden,true);
 assert.equal(l.q("#tester-open-dev").hidden,true);assert.equal(l.q("#beta-rollback-open").hidden,true);
 l.channel.value="test";await l.channel.fire("change");assert.equal(l.channel.value,"stable");assert.equal(l.calls.filter(x=>x[0]==="channel").length,0);
 await l.update({tester:true,linuxStatus:"Verified account; feed absent",devInstalled:true});
 assert.deepEqual(l.options(),[["stable","Alpha"],["test","TEST"]]);assert.equal(l.q("#update-button").hidden,true);
 assert.equal(l.q("#tester-open-dev").hidden,true);assert.equal(l.q("#update-channel-tester-note").hidden,false);
 l.channel.value="test";await l.channel.fire("change");await l.settle();assert.deepEqual(l.calls.filter(x=>x[0]==="channel"),[["channel","test"]]);
 assert.equal(l.channel.value,"test");assert.equal(l.q("#update-button").hidden,true);
 await l.update({available:true,latestVersion:"1.1.28-alpha11-test1"});
 assert.equal(l.q("#update-button").hidden,false);await l.q("#update-button").fire("click");await l.settle();assert.ok(l.calls.some(x=>x[0]==="install"));
 await l.update({channel:"stable",tester:true,canReturn:true,linuxRollback:true});
 assert.equal(l.q("#tester-return-official").hidden,false);assert.equal(l.q("#linux-update-rollback").hidden,false);
 await l.q("#tester-return-official").fire("click");assert.equal(l.q("#update-channel-confirm").open,true);
 l.q("#update-channel-confirm").close("install");await l.q("#update-channel-confirm").fire("close");assert.ok(l.calls.some(x=>x[0]==="return"));
 await l.q("#linux-update-rollback").fire("click");assert.ok(l.calls.some(x=>x[0]==="rollback"));
 await l.update({channel:"test",tester:false,canReturn:false,linuxRollback:false,available:false});
 assert.deepEqual(l.options(),[["stable","Alpha"]]);assert.equal(l.channel.value,"stable");assert.equal(l.q("#linux-update-rollback").hidden,true);
 await l.update({channel:"stable",downloading:true,available:true});assert.equal(l.channel.disabled,true);assert.equal(l.q("#linux-update-check").disabled,true);
 assert.deepEqual(l.errors,[]);
 const w=await fixture("windows",{channel:"stable",tester:false,available:false});
 assert.deepEqual(w.options(),[["stable","Стабильный"],["beta","BETA"]]);assert.equal(w.q("#linux-update-check").hidden,true);assert.equal(w.q("#linux-update-status").hidden,true);
 await w.update({tester:true,devInstalled:true});assert.deepEqual(w.options(),[["stable","Стабильный"],["beta","BETA"],["test","TEST"],["dev","DEV"]]);assert.equal(w.q("#tester-open-dev").hidden,false);
 w.channel.value="beta";await w.channel.fire("change");await w.settle();assert.deepEqual(w.calls.filter(x=>x[0]==="channel"),[["channel","beta"]]);
 await w.update({channel:"test",tester:false});assert.deepEqual(w.options(),[["stable","Стабильный"],["beta","BETA"]]);assert.equal(w.channel.value,"stable");
 assert.deepEqual(w.errors,[]);
 const html=fs.readFileSync(path.join(root,"frontend","index.html"),"utf8");
 assert.equal((html.match(/id="tester-update-settings"/g)||[]).length,1);assert.equal((html.match(/id="tester-update-channel"/g)||[]).length,1);
 assert.ok(!source.includes("linux-update-info"));
 const platformSource=fs.readFileSync(path.join(root,"frontend","platform.js"),"utf8");
 assert.ok(!platformSource.includes("GLFW для Minecraft 1.21.1"));assert.ok(html.includes("Лобби и статусы продолжат работать."));
 console.log("PASS: Linux Alpha/stable contract, TEST gate + revocation, missing feed hides update, update arrow/install, check and rollback/return; Windows channels unchanged; one card and overlay hint preserved.");
})().catch(e=>{console.error(e);process.exitCode=1;});
