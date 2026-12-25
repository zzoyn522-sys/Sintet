const loaders=['vanilla','fabric','forge','neoforge','quilt'];
const icons=['grass','sword','crystal','copper','chest','end'];
const normalize=value=>String(value||'').normalize('NFKC').trim().toLowerCase();

export async function createPixBuild(api,request,{current,signal,progress,onChanged,pause,onReceipt}){
 if(signal.aborted)return {status:'cancelled'};
 const [catalog,gameState,workshopState]=await Promise.all([api.ListVersions(),api.State(),api.ModInstallState()]);
 if(gameState.running||gameState.busy||workshopState.busy)return {status:'blocked'};
 const releases=new Set((catalog.versions||[]).filter(version=>version.type==='release').map(version=>version.id));
 const game=request.game||(releases.has(current?.game)?current.game:catalog.latest);
 if(!releases.has(game))return {status:'version_unavailable'};
 const loader=request.loader||current?.loader||'fabric';
 if(!loaders.includes(loader))return {status:'loader_unavailable'};
 const icon=request.icon||'grass';
 if(!icons.includes(icon))return {status:'icon_unavailable'};
 const name=(request.name||`Minecraft ${game}${loader==='vanilla'?'':' '+loader}`).trim();
 if(Array.from(name).length<2||Array.from(name).length>40)return {status:'invalid_build_name'};
 const existing=await api.WorkshopBuilds();
 if((existing||[]).some(build=>normalize(build.name)===normalize(name)))return {status:'name_taken',name};
 let loaderVersion='';
 if(loader!=='vanilla'){
  const versions=await api.LoaderVersions(game,loader);
  loaderVersion=request.loaderVersion||versions?.[0];
  if(!loaderVersion||!versions?.includes(loaderVersion))return {status:'loader_unavailable'};
 }
 if(signal.aborted)return {status:'cancelled'};
 const build=await api.CreateWorkshopBuildWithIcon(name,game,loader,loaderVersion,icon);
 return waitPixBuild(api,build,{signal,progress,onChanged,pause,onReceipt});
}

export async function waitPixBuild(api,build,{signal,progress,onChanged,pause,onReceipt}){
 onReceipt?.({kind:'create_build',id:build.id,profile:{name:build.name,game:build.game,loader:build.loader,installed:true}});
 const name=build.name;
 onChanged();
 let last=-1;
 while(!signal.aborted){
  const state=await api.State();
  if(!state.busy||state.profile!==build.id){
   if(await api.Installed(build.id)){
    onChanged();
    return {status:'created',build:{...build,installed:true}};
   }
   if(state.profile!==build.id)return {status:'status_unavailable',name};
   return {status:state.stage==='Установка отменена'?'cancelled':'failed',name};
  }
  const percent=Math.floor(state.percent||0);
  if(percent!==last){progress(percent);last=percent;}
  await pause();
 }
 return {status:'cancelled',name};
}
