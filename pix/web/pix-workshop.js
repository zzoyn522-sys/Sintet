const normalize=value=>String(value??'').normalize('NFKC').trim().toLowerCase();
const label=value=>Array.from(String(value??'')).slice(0,90).join('');
const contentKinds=['mods','shaders','resources'];
const fileKey=value=>normalize(value).replace(/\.disabled$/,'');
const localBuild=id=>/^build-[a-z0-9-]+-[0-9a-f]{10}$/.test(id);

export async function findPixContent(api,id,kind,name){
 const query=fileKey(name);
 if(!query)return {status:'file_required'};
 const items=await api.LocalWorkshop(id,kind)||[];
 const aliases=item=>[fileKey(item.filename),normalize(item.name),normalize(item.modID)];
 const exact=items.filter(item=>aliases(item).includes(query));
 const matches=exact.length?exact:items.filter(item=>aliases(item).some(value=>value.includes(query)));
 if(matches.length===1)return {item:matches[0]};
 return {status:matches.length?'ambiguous_file':'file_not_found',matches:matches.slice(0,4).map(item=>label(item.filename))};
}

export function confirmPixWorkshopChange(title,target,warning,signal){
 const dialog=document.querySelector('#pix-workshop-confirm');
 if(signal.aborted||!dialog||document.querySelector('dialog:modal'))return Promise.resolve(false);
 dialog.querySelector('h2').textContent=window.SintetText.translate(title);
 dialog.querySelector('[data-pix-confirm-target]').textContent=target;
 dialog.querySelector('[data-pix-confirm-warning]').textContent=window.SintetText.translate(warning);
 dialog.returnValue='';
 dialog.showModal();
 return new Promise(resolve=>{
  function cancel(){if(dialog.open)dialog.close('cancel');}
  dialog.addEventListener('close',()=>{
   signal.removeEventListener('abort',cancel);
   resolve(dialog.returnValue==='confirm'&&!signal.aborted);
  },{once:true});
  signal.addEventListener('abort',cancel,{once:true});
 });
}

export function pixWorkshopTools(api,{findProfile,canAct,signal,notifyBuild,progress,remember,refresh,
 confirm=confirmPixWorkshopChange}){
 async function build(profile){
  const builds=(await api.WorkshopBuilds()||[]).filter(item=>localBuild(item.id));
  if(profile){
   const matches=builds.filter(item=>normalize(item.name)===normalize(profile));
   return matches.length===1?matches[0]:null;
  }
  const target=await findProfile();
  return builds.find(item=>item.id===target?.id)||null;
 }
 async function shaderOptions({profile,name,query,preset,option,value},write){
  const target=await findProfile(profile);
  if(!target?.id||target.installed===false)return {status:'profile_not_installed'};
  const match=await findPixContent(api,target.id,'shaders',name);
  if(!match.item)return match;
  const filename=match.item.filename;
  const read=()=>api.LocalShaderOptions(target.id,filename,'en');
  const settings=await read();
  const options=settings.groups.flatMap(group=>group.options);
  if(!write){
   const matches=options.filter(item=>[item.id,item.name].some(text=>normalize(text).includes(normalize(query))));
   return {status:'ok',name:label(match.item.name),count:matches.length,
    presets:settings.profiles.slice(0,6).map(item=>label(item.name)),
    options:matches.slice(0,4).map(item=>({id:item.id.slice(0,80),name:label(item.name).slice(0,55),value:label(item.value),
     choices:item.choices.slice(0,5).map(choice=>label(choice).slice(0,24))}))};
  }
  const selectedPreset=preset&&settings.profiles.find(item=>normalize(item.name)===normalize(preset));
  if(preset&&!selectedPreset)return {status:'preset_not_found',presets:settings.profiles.slice(0,8).map(item=>label(item.name))};
  const matchingOptions=option?options.filter(item=>[item.id,item.name].some(text=>normalize(text)===normalize(option))):[];
  if(option&&matchingOptions.length!==1)return {status:'option_not_found_or_ambiguous'};
  const requested=new Map(Object.entries(selectedPreset?.values||{}));
  if(option){
   const item=matchingOptions[0];
   const choice=value==='default'?item.default:item.choices.find(entry=>normalize(entry)===normalize(value)||
    normalize(item.labels?.[entry])===normalize(value));
   if(choice===undefined||value===undefined)return {status:'invalid_value',choices:item.choices.slice(0,12)};
   requested.set(item.id,choice);
  }
  if(!requested.size)return {status:'option_required'};
  const changes=options.filter(item=>requested.has(item.id)&&requested.get(item.id)!==item.value);
  if(!changes.length)return {status:'unchanged'};
  if(!canAct())return {status:'cancelled'};
  const apply=Object.fromEntries(changes.map(item=>[item.id,requested.get(item.id)]));
  const result=await api.SaveLocalShaderOptions(target.id,filename,settings.revision,apply);
  remember('Настройки шейдера '+label(match.item.name),async canUndo=>{
   const current=await read();
   if(current.revision!==result.revision)return {status:'changed_since'};
   if(!canUndo())return {status:'cancelled'};
   const previous=Object.fromEntries(changes.map(item=>[item.id,item.value]));
   await api.SaveLocalShaderOptions(target.id,filename,current.revision,previous);
   notifyBuild(target.id);
   return {status:'undone'};
  });
  notifyBuild(target.id);
  return {status:'saved',reload:result.status,name:label(match.item.name),changed:changes.length};
 }
 return {
  async delete_build({profile}){
   const target=await build(profile);
   if(!target)return {status:'local_build_not_found_or_ambiguous'};
   if(target.installing)return {status:'busy'};
   const confirmed=await confirm('Удалить сборку?',target.name,
    'Будут удалены файлы этой сборки, включая моды, конфиги и миры. Это действие нельзя отменить.',signal);
   if(!confirmed||!canAct())return {status:'cancelled'};
   await api.DeleteWorkshopBuild(target.id);
   notifyBuild(target.id);
   await refresh()?.catch(()=>{});
   return {status:'deleted',profile:label(target.name)};
  },
  async remove_installed_content({profile,kind,name}){
   if(!contentKinds.includes(kind))return {status:'unsupported'};
   const target=await findProfile(profile);
   if(!target?.id||target.installed===false)return {status:'profile_not_installed'};
   if(/^build-shared-[0-9a-f]{32}$/.test(target.id))return {status:'local_build_required'};
   const match=await findPixContent(api,target.id,kind,name);
   if(!match.item)return match;
   const filename=match.item.filename;
   const confirmed=await confirm('Удалить файл из сборки?',`${filename} · ${target.name}`,
    'Это действие нельзя отменить.',signal);
   if(!confirmed||!canAct())return {status:'cancelled'};
   await api.RemoveLocalWorkshopFile(target.id,kind,filename);
   notifyBuild(target.id);
   return {status:'removed',name:label(match.item.name),profile:label(target.name)};
  },
  async change_build_version({profile,game,loader,loaderVersion},onReceipt){
   const target=await build(profile);
   if(!target)return {status:'local_build_not_found_or_ambiguous'};
   if(target.installing)return {status:'busy'};
   const next={...target,game:game||target.game,loader:loader||target.loader};
   const versions=await api.ListVersions();
   if(!versions.versions?.some(item=>item.id===next.game&&item.type==='release'))return {status:'version_unavailable'};
   if(next.loader==='vanilla')next.loaderVersion='';
   else{
    const choices=await api.LoaderVersions(next.game,next.loader);
    const current=next.game===target.game&&next.loader===target.loader?target.loaderVersion:'';
    next.loaderVersion=loaderVersion||(choices?.includes(current)?current:choices?.[0]);
    if(!choices?.includes(next.loaderVersion))return {status:'loader_unavailable'};
   }
   if(['game','loader','loaderVersion'].every(key=>target[key]===next[key]))return {status:'unchanged'};
   const confirmed=await confirm('Сменить версию сборки?',`${target.name} · ${target.game} → ${next.game} · ${next.loader} ${next.loaderVersion}`.trim(),
    'Проверь совместимость модов и миров с новой версией.',signal);
   if(!confirmed||!canAct())return {status:'cancelled'};
   const current=await build(profile);
   if(current?.id!==target.id||['game','loader','loaderVersion'].some(key=>current[key]!==target[key]))return {status:'changed_since'};
   if(!canAct())return {status:'cancelled'};
   await api.UpdateWorkshopBuildVersion(target.id,next.game,next.loader,next.loaderVersion);
   const expected={game:next.game,loader:next.loader,loaderVersion:next.loaderVersion};
   onReceipt?.({kind:'change_build_version',id:target.id,...expected});
   notifyBuild(target.id);
   while(!signal.aborted){
    const state=await api.State();
    if(!state.busy||state.profile!==target.id){
     notifyBuild(target.id);
     if(state.profile===target.id&&state.error)return {status:'failed'};
     return verifyPixBuildVersion(api,{id:target.id,...expected});
    }
    progress('Скачиваю Minecraft… '+Math.floor(state.percent||0)+'%','download');
    await new Promise(resolve=>setTimeout(resolve,800));
   }
   return {status:'cancelled'};
  },
  get_shader_options:args=>shaderOptions(args,false),
  set_shader_options:args=>shaderOptions(args,true),
 };
}

export async function verifyPixBuildVersion(api,{id,game,loader,loaderVersion}){
 const matches=(await api.Installations()||[]).some(entry=>entry.id===id&&entry.base===game&&
  entry.loader===loader&&(entry.loaderVersion||'')===loaderVersion);
 return matches?{status:'updated',game,loader,loaderVersion}:{status:'interrupted_unverified'};
}
