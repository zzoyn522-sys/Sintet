const backupKinds=['worlds','configs','mods','resources','shaders','launcher'];
const workshopFolders={mods:'mods',resources:'resourcepacks',shaders:'shaderpacks',worlds:'saves'};

function reportStatus(report,mode){
 if(report.stage==='Отменено')return 'cancelled';
 if(report.error)return 'failed';
 if(report.conflicts?.length)return report.changes?.length&&!report.preview?'partial':'conflicts';
 if(report.preview)return 'checked';
 if(report.changes?.length)return mode==='update'?'updated':'repaired';
 return report.issues?.length?'review_required':'unchanged';
}

export function pixMaintenanceTools(api,{findProfile,canAct,progress,notifyBuild,refreshUpdates}){
 async function target(name){
  const profile=await findProfile(name);
  return profile?.id&&profile.installed!==false?profile:null;
 }

 return {
  async maintain_build({profile,mode,apply,checkConfigs,stableOnly}){
   if(!['update','repair','game'].includes(mode))return {status:'unsupported'};
   const selected=await target(profile);
   if(!selected)return {status:'profile_not_installed'};
   if(!canAct())return {status:'cancelled'};
   progress(apply===true?'Обслуживаю сборку…':'Проверяю сборку…',mode==='game'&&apply===true?'download':'work');
   const report=await api.RunSintedotReport(selected.id,mode,{
    dryRun:apply!==true,checkConfigs:checkConfigs===true,stableOnly:stableOnly!==false,
   });
   const status=reportStatus(report,mode);
   if(['updated','repaired','partial'].includes(status))notifyBuild(selected.id);
   return {status,preview:!!report.preview,changes:report.changes?.length||0,
    issues:report.issues?.length||0,conflicts:report.conflicts?.length||0,
    backup:!!report.backup};
  },
  async optimize_build({profile,apply}){
   const selected=await target(profile);
   if(!selected)return {status:'profile_not_installed'};
   progress('Проверяю, что можно ускорить…','thinking');
   const plan=await api.PrepareWorkshopOptimization(selected.id);
   const mods=(plan.entries||[]).filter(entry=>!entry.installed).slice(0,10)
    .map(entry=>String(entry.project?.name||'').slice(0,45));
   const summary={mods,java:!!plan.optimization?.java,issues:plan.warnings?.length||0};
   if(apply!==true)return {status:'checked',...summary};
   if(!canAct())return {status:'cancelled'};
   if(!plan.id)return {status:'unchanged',...summary};
   progress('Применяю оптимизацию…','download');
   const result=await api.ApplyWorkshopOptimization(selected.id,plan.id);
   notifyBuild(selected.id);
   return {status:'optimized',installed:result.installed,skipped:result.skipped?.length||0};
  },
  async rollback_optimization({profile}){
   const selected=await target(profile);
   if(!selected)return {status:'profile_not_installed'};
   if(!canAct())return {status:'cancelled'};
   await api.RollbackWorkshopOptimization(selected.id);
   notifyBuild(selected.id);
   return {status:'undone'};
  },
  async list_build_worlds({profile}){
   const selected=await target(profile);
   if(!selected)return {status:'profile_not_installed'};
   const worlds=await api.WorkshopWorldDetails(selected.id)||[];
   return {status:'ok',count:worlds.length,
    worlds:worlds.slice(0,8).map(item=>({name:String(item.name||'').slice(0,55),difficulty:item.difficulty}))};
  },
  async open_world_folder({profile,world}){
   const selected=await target(profile);
   if(!selected)return {status:'profile_not_installed'};
   if(!world)return {status:'world_required'};
   const matches=(await api.WorkshopWorldDetails(selected.id)||[]).filter(item=>
    [item.name,item.folder].some(name=>String(name||'').trim().toLowerCase()===world.trim().toLowerCase()));
   if(matches.length!==1)return {status:'world_not_found_or_ambiguous'};
   if(!canAct())return {status:'cancelled'};
   await api.OpenWorkshopWorldFolder(selected.id,matches[0].folder);
   return {status:'opened',name:String(matches[0].name||'').slice(0,55)};
  },
  async rollback_maintenance({profile}){
   const selected=await target(profile);
   if(!selected)return {status:'profile_not_installed'};
   if(!await api.SintedotCanRollback(selected.id))return {status:'nothing_to_undo'};
   if(!canAct())return {status:'cancelled'};
   await api.RollbackLastSintedot(selected.id);
   notifyBuild(selected.id);
   return {status:'undone'};
  },
  async create_build_backup({profile,all,content}){
   const selected=all===true?null:await target(profile);
   if(all!==true&&!selected)return {status:'profile_not_installed'};
   const {settings}=await api.GetSettings();
   const defaults=settings.instanceBackup||{};
   const items=content?.length?content.filter(value=>backupKinds.includes(value)):
    (defaults.items?.length?defaults.items:['worlds','configs']);
   if(!items.length)return {status:'unsupported'};
   if(!canAct())return {status:'cancelled'};
   progress('Делаю резервную копию…','work');
   const result=await api.RunInstanceBackup({...defaults,keep:defaults.keep||5,items,all:all===true,
    profiles:selected?[selected.id]:[]});
   return {status:result.copied?'backup_created':'unchanged',count:result.copied||0};
  },
  async open_build_folder({profile,folder}){
   const selected=await target(profile);
   if(!selected)return {status:'profile_not_installed'};
   if(!canAct())return {status:'cancelled'};
   if(folder==='root')await api.OpenProfileFolder(selected.id);
   else if(Object.hasOwn(workshopFolders,folder))await api.OpenWorkshopFolder(selected.id,workshopFolders[folder]);
   else return {status:'unsupported'};
   return {status:'opened'};
  },
  async check_launcher_updates({install}){
   const result=await api.CheckForUpdates();
   refreshUpdates?.(result);
   const versions={current:result.currentVersion,latest:result.latestLabel||result.latestVersion};
   if(result.error)return {status:'unavailable',...versions};
   if(result.downloading)return {status:'download_in_progress',...versions};
   if(!result.available)return {status:'up_to_date',...versions};
   if(install!==true)return {status:'update_available',...versions};
   if(!canAct())return {status:'cancelled',...versions};
   await api.InstallUpdate();
   refreshUpdates?.(await api.UpdateState());
   return {status:'download_started',...versions};
  },
 };
}