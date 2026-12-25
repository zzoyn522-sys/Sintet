import {orderModVersions} from './mod-versions.js';

export async function downloadPixProject(api,item,filters,options,signal,{onProgress,onStart,pause,onReceipt}) {
 if(signal.aborted)return {status:'blocked'};
 const {kind,provider,id}=item;
 const {game,loader,profileID}=filters;
 const plugin=kind==='plugins';
 if(plugin&&!options.platform)return {status:'platform_required'};
 if(!game&&kind!=='modpacks')return {status:plugin?'version_required':'profile_required'};
 if(!plugin&&kind!=='modpacks'&&!profileID)return {status:'profile_required'};
 if(kind==='mods'&&!loader)return {status:'loader_required'};
 if(kind==='datapacks'){
  if(!options.world)return {status:'world_required'};
  const worlds=await api.WorkshopWorlds(profileID);
  if(!worlds?.includes(options.world))return {status:'world_not_found'};
 }
 if((await api.ModInstallState()).busy)return {status:'blocked'};
 if(signal.aborted)return {status:'cancelled'};
 const files=await (kind==='shaders'?api.ShaderVersions(provider,id,game):
  kind==='resources'?api.ResourceVersions(provider,id,game):
  ['worlds','datapacks','plugins'].includes(kind)?api.WorkshopExtraVersions(provider,id,kind,game,plugin?options.platform:''):
  api.ModVersions(provider,id,game||'',loader||''));
 const version=orderModVersions((files||[]).filter(file=>!file.unavailable&&
  (!game||file.games?.includes(game))&&(!loader||file.loaders?.includes(loader)))).at(0);
 if(!version)return {status:'no_compatible_files'};
 if(signal.aborted)return {status:'cancelled'};

 let plan,build,filename;
 if(kind==='modpacks'){
  plan=await api.PrepareCatalogPack(provider,id,version.id);
  if(signal.aborted){await api.DiscardCatalogPack(plan.id);return {status:'cancelled'};}
  try{build=await api.InstallCatalogPack(plan.id,'',String(options.buildName||'').slice(0,40));}
  catch(error){await api.DiscardCatalogPack(plan.id).catch(()=>{});throw error;}
 }else{
  plan=await (kind==='shaders'?api.PrepareShader(provider,id,version.id,profileID):
   kind==='resources'?api.PrepareResource(provider,id,version.id,profileID):
   ['worlds','datapacks','plugins'].includes(kind)?api.PrepareWorkshopExtra(provider,id,version.id,kind,profileID||'',options.world||'',game,plugin?options.platform:''):
   api.PrepareMod(provider,id,version.id,profileID));
  if(signal.aborted)return {status:'cancelled'};
  filename=plan.entries?.find(entry=>entry.project.id===id&&entry.project.provider===provider)?.version?.filename;
  if(plan.entries?.length&&plan.entries.every(entry=>entry.installed))return {
   status:'already_installed',profile:plan.target?.name,...(filename?{filename}:{}),
  };
  if(plugin){
   if(!await api.InstallWorkshopPlugin(plan.id))return {status:'cancelled'};
  }else await api.InstallMod(plan.id,true);
 }
 onReceipt?.({kind:'install_catalog_project',id:plan.id,buildID:build?.id,targetID:plan.target?.id,
  category:kind,approval:!!plan.target?.requiresApproval,name:item.name,filename,
  files:plan.entries?.slice(0,30).map(({project,version})=>({
   name:version.filename,version:version.id,provider:project.provider,project:project.id,
  }))});
 onStart?.(kind,plan.target);
 let lastProgress=-1;
 while(!signal.aborted){
  const current=await api.ModInstallState();
  if(current.operation!==plan.id)return {status:'status_unavailable'};
  if(!current.busy)return {
   status:current.error?(/отмен/i.test(current.error)?'cancelled':'failed'):
    plan.target?.requiresApproval?'approval_pending':'installed',
   profile:build?.name||plan.target?.name,...(filename?{filename}:{}),
  };
  const percent=Math.floor(current.percent||0);
  if(percent!==lastProgress){onProgress?.(percent);lastProgress=percent;}
  await pause();
 }
 return {status:'cancelled'};
}
