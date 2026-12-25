import {verifyPixBuildVersion} from './pix-workshop.js';

const checkpointVersion=1;
const key=id=>'sintet.pix-task.'+id;
const validID=id=>typeof id==='string'&&/^[a-z0-9-]{16,64}$/i.test(id);

function read(store,name,fallback){
 try{return JSON.parse(store.getItem(name))??fallback;}
 catch{return fallback;}
}
function write(store,name,value){
 try{
  if(value===null)store.removeItem(name);
  else store.setItem(name,JSON.stringify(value));
 }catch{}
}

export function createPixTaskStore(store,id){
 return {
  read(){
   if(!validID(id))return null;
   const task=read(store,key(id),null);
   return task?.version===checkpointVersion&&typeof task.message==='string'&&
    Array.isArray(task.steps)&&Array.isArray(task.history)?task:null;
  },
  checkpoint(task){
   if(validID(id))write(store,key(id),{...task,version:checkpointVersion});
  },
  clear(){if(validID(id))write(store,key(id),null);},
  finish(steps){
   if(!validID(id)||!steps.length)return;
   const recent=read(store,key(id)+'.recent',[]);
   const actions=steps.map(({call,result})=>({tool:call.function.name,status:result.status,
    subject:typeof result.name==='string'?result.name:result.profile?.name||''}));
   write(store,key(id)+'.recent',[...(Array.isArray(recent)?recent:[]),...actions].slice(-18));
  },
  recent(){
   const actions=validID(id)?read(store,key(id)+'.recent',[]):[];
   return Array.isArray(actions)?actions.slice(-8):[];
  },
  preferences(){
   const prefs=validID(id)?read(store,key(id)+'.prefs',null):null;
   return prefs&&typeof prefs==='object'&&!Array.isArray(prefs)?prefs:{};
  },
  savePreferences(patch){
   const next={...this.preferences()};
   for(const field of ['loader','game','style']){
    const value=patch[field];
    if(value==='')delete next[field];
    else if(typeof value==='string'&&value.length<=40)next[field]=value;
   }
   if(validID(id))write(store,key(id)+'.prefs',next);
   return next;
  },
 };
}

export async function reconcilePixStep(api,pending,signal,pause){
 const receipt=pending?.receipt;
 if(!receipt)return {status:'interrupted_unverified'};
 if(receipt.kind==='create_build'){
  let resumed=false;
  while(!signal.aborted){
   const state=await api.State();
   if(state.busy&&state.profile===receipt.id){await pause();continue;}
   if(await api.Installed(receipt.id))return {status:'created',profile:receipt.profile};
   if(resumed||state.busy||state.running||state.profile===receipt.id)return {status:'interrupted_unverified'};
   const build=(await api.WorkshopBuilds()||[]).find(item=>item.id===receipt.id);
   if(!build||build.game!==receipt.profile.game||build.loader!==receipt.profile.loader||signal.aborted){
    return {status:'interrupted_unverified'};
   }
   await api.InstallWorkshopBuild(receipt.id);
   resumed=true;
  }
 }else if(receipt.kind==='change_build_version'){
  while(!signal.aborted){
   const state=await api.State();
   if(state.busy&&state.profile===receipt.id){await pause();continue;}
   if(state.profile===receipt.id&&state.error)return {status:'failed'};
   return verifyPixBuildVersion(api,receipt);
  }
 }else if(receipt.kind==='install_catalog_project'){
  const {name,filename}=receipt;
  while(!signal.aborted){
   const state=await api.ModInstallState();
   if(state.operation===receipt.id&&state.busy){await pause();continue;}
   if(state.operation===receipt.id){
    return {status:state.error?'failed':receipt.approval?'approval_pending':'installed',name,filename};
   }
   if(receipt.buildID&&await api.Installed(receipt.buildID))return {status:'installed',name:receipt.name};
   if(receipt.targetID&&receipt.files?.length&&['mods','resources','shaders'].includes(receipt.category)){
    const items=await api.LocalWorkshop(receipt.targetID,receipt.category)||[];
    if(receipt.files.every(file=>items.some(item=>item.filename===file.name&&
     item.provider===file.provider&&item.project===file.project&&item.catalogVersion===file.version))){
     return {status:receipt.approval?'approval_pending':'installed',name,filename};
    }
   }
   return {status:'interrupted_unverified'};
  }
 }
 return {status:'interrupted_unverified'};
}
