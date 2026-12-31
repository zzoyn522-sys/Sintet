import {openPixLauncherPage} from './pix-commands.js';
import {createPixBuild,waitPixBuild} from './pix-build.js';
import {pixMaintenanceTools} from './pix-maintenance.js';
import {pixWorkshopTools, findPixContent} from './pix-workshop.js';
import {pixGestures} from './pix-task-animation.js';

const maxSteps=12;
const serviceTools=new Set(['maintain_build','optimize_build','rollback_maintenance','rollback_optimization']);
const incompleteService=new Set(['failed','blocked','unavailable','interrupted_unverified','partial','conflicts','review_required','cancelled']);
const replayable=new Set(['find_catalog_projects','get_game_status','read_game_diagnostics','inspect_catalog_project',
 'get_selected_profile','list_installed_profiles','inspect_installed_content','get_launch_memory',
 'get_launcher_settings','get_build_settings','get_appearance','list_appearance_slots',
 'list_recent_actions','get_task_history','read_preferences','list_build_worlds','get_shader_options']);
const categories=['modpacks','mods','shaders','resources','worlds','datapacks','plugins'];
const localKinds=['mods','shaders','resources','worlds','datapacks'];
const loaders=['vanilla','fabric','forge','neoforge','quilt'];
const sorts=['relevance','downloads','updated','newest'];
const trendsViews=['overview','servers','modpacks','mods','visuals','news'];
const normalize=value=>String(value||'').normalize('NFKC').trim().toLowerCase();
const label=value=>Array.from(String(value||'')).slice(0,60).join('');
const publicProfile=profile=>({name:label(profile.name||profile.base),game:profile.base||profile.game,
 loader:profile.loader,installed:profile.installed!==false});

export function createPixMemory(){
 const actions=[];
 let revision=0;
 return {
  clear(){revision++;actions.length=0;},
  version:()=>revision,
  remember(version,scope,description,undo){
   if(version!==revision)return;
   actions.push({scope,description,undo});
   if(actions.length>16)actions.shift();
  },
  recent:()=>actions.slice(-5).reverse().map(({scope,description})=>({scope,description})),
  async undo(scope,canAct){
   const action=actions.findLast(item=>!scope||item.scope===scope);
   if(!action)return {status:'nothing_to_undo'};
   const version=revision;
   const result=await action.undo(()=>canAct()&&version===revision);
   if(version===revision&&['undone','partly_undone','changed_since'].includes(result.status))actions.splice(actions.indexOf(action),1);
   return {...result,action:action.description};
  },
 };
}

export function launcherPixTools(api,signal,progress,isCurrent,memory=createPixMemory(),context={},taskStore){
 const launcher=window.SintetLauncher,workshop=window.SintetWorkshop;
 const projects=new Map(context.projects||[]);
 let newBuild=context.newBuild||null;
 let nextRef=context.nextRef||1;
 const canAct=()=>!signal.aborted&&isCurrent();
 const memoryVersion=memory.version();
 async function profiles(){
  return (await api.Installations()||[]).filter(item=>item.id&&item.base);
 }
 async function findProfile(name){
  if(!name)return launcher.pixProfile();
  const matches=(await profiles()).filter(p=>normalize(p.name||p.base)===normalize(name));
  return matches.length===1?matches[0]:null;
 }
 async function search(args){
  const {category}=args;
  if(!categories.includes(category))return {status:'unsupported'};
  const query=String(args.query||'').slice(0,120);
  const provider=args.source||'all';
  const sort=sorts.includes(args.sort)?args.sort:'relevance';
  const defaultTarget=launcher.pixProfile();
  const usesProfile=!['modpacks','plugins'].includes(category);
  const target=args.profile||args.selected?await findProfile(args.profile):
   usesProfile&&!args.game?(newBuild||defaultTarget):null;
  if((args.profile||args.selected)&&!target)return {status:'profile_not_found_or_ambiguous'};

  const game=target?.base||target?.game||(/^\d{1,2}\.\d{1,2}(?:\.\d{1,2})?$/.test(args.game||'')?args.game:'');
  const loader=target?.loader||args.loader;
  const filters={kind:category,game,topic:typeof args.topic==='string'?args.topic:'',loader:['mods','modpacks'].includes(category)&&
   loaders.includes(loader)&&loader!=='vanilla'?loader:'',sort};
  const {status,cards}=await workshop.findPixCatalog(category,query,provider,filters);
  const items=cards.map(item=>{
   const reference='p'+nextRef++;
   const sources=provider==='all'&&item.sources?item.sources:undefined;
   projects.set(reference,{item:{...item,kind:category,sources},category,query,provider,filters,
    profileID:target?.id, targetLoader:target?.loader, defaultTarget});
   return {reference,name:label(item.name),source:item.provider,downloads:item.downloads};
  });
  context.projects=[...projects.entries()].slice(-30).map(([reference,entry])=>{
   const brief=({id,kind,name,provider,games,loaders,platforms})=>({id,kind,name,provider,games,loaders,platforms});
   return [reference,{...entry,item:{...brief(entry.item),sources:entry.item.sources?.map(brief)}}];
  });
  context.nextRef=nextRef;
  return {status,items,game,loader:filters.loader};
 }
 async function inspectProject(entry){
  const {item,filters,category}=entry;
  if(!filters.game)return {status:'version_required',games:(item.games||[]).slice(-8),loaders:(item.loaders||[]).slice(0,6)};
  if(category==='mods'&&entry.targetLoader==='vanilla')return {status:'loader_required'};
  if(category==='plugins')return {status:'platform_required'};
  const args=[item.provider,item.id,filters.game];
  const versions=category==='shaders'?await api.ShaderVersions(...args):
   category==='resources'?await api.ResourceVersions(...args):
   ['worlds','datapacks'].includes(category)?await api.WorkshopExtraVersions(item.provider,item.id,category,filters.game,''):
   await api.ModVersions(...args,filters.loader);
  const compatible=(versions||[]).filter(v=>!v.unavailable);
  return {status:compatible.length?'compatible':'no_compatible_files',name:label(item.name),game:filters.game,
   loader:filters.loader,count:compatible.length,versions:compatible.slice(0,4).map(v=>label(v.name))};
 }
 async function catalogAction(name,args,onReceipt){
  const entry=projects.get(args.reference);
  if(!entry)return {status:'unknown_reference'};
  const {item,category,query,provider,filters,profileID}=entry;
  if(name==='inspect_catalog_project')return inspectProject(entry);
  if(!canAct())return {status:'cancelled'};
  if(document.querySelector('dialog:modal'))return {status:'blocked'};
  if(name==='show_catalog_results'){
   const result=await workshop.openPixCatalog(category,query,filters,provider,filters.sort);
   return {status:result==='choose'?'opened':result};
  }
  if(name==='open_catalog_project'){
   await workshop.openCatalogProject(item,filters,provider,canAct);
   return {status:canAct()?'opened':'cancelled',name:label(item.name)};
  }
  const target=profileID?null:entry.defaultTarget;
  if(!['modpacks','plugins'].includes(category)&&target&&filters.game&&target.game!==filters.game)return {status:'no_compatible_files'};
  if(category==='mods'&&(entry.targetLoader||target?.loader)==='vanilla')return {status:'loader_required'};
  const destination=category==='modpacks'?filters:{...filters,profileID:profileID||target?.id,
   game:filters.game||target?.game,loader:category==='mods'?(filters.loader||target?.loader):''};
  progress('Готовлю скачивание в фоне…','thinking');
  const result=await workshop.installPixProject(item,destination,args,signal,percent=>progress('Скачиваю в фоне… '+percent+'%','download'),onReceipt);
  return {...result,name:label(item.name),profile:label(result.profile)};
 }

 async function appearance(action,args){
  const result=await window.SintetAppearance?.pixAppearance?.(action,args,canAct);
  if(!result)return {status:'unavailable'};
  const {undo,...data}=result;
  if(undo)memory.remember(memoryVersion,'appearance',action==='save'?'Saved appearance':'Appearance preview',undo);
  return data;
 }
 async function buildSettings(args,write){
  const target=await findProfile(args.profile);
  if(!target?.id)return {status:'profile_not_found_or_ambiguous'};
  const helpers=await import('/data/pix-settings.js');
  async function readBuild(){
   return (await api.WorkshopBuilds()||[]).find(build=>build.id===target.id);
  }
  async function change(canChange,expected){
   const build=await readBuild();
   if(!build||build.installing||!canChange())return {status:'blocked'};
   const before=helpers.buildSettingsSnapshot(build);
   const patch=expected?helpers.settingRollback(before,expected):args;
   if(!patch)return {status:'changed_since'};
   const next=helpers.mergePixBuildSettings(build,patch);
   if(!helpers.settingChanges(before,helpers.buildSettingsSnapshot(next)).length)return {status:'unchanged'};
   await api.SaveWorkshopBuildSettings(build.id,next);
   window.dispatchEvent(new Event('sintet:builds'));
   if(expected)return {status:'undone'};
   const updated=await readBuild();
   if(!updated)return {status:'status_unavailable'};
   const settings=helpers.buildSettingsSnapshot(updated);
   const changes=helpers.settingChanges(before,settings);
   if(changes.length)memory.remember(memoryVersion,'workshop','Updated build '+label(build.name),canUndo=>change(canUndo,changes));
   return {status:'saved',settings};
  }
  if(write)return change(canAct);
  const build=await readBuild();
  return build?{status:'ok',settings:helpers.buildSettingsSnapshot(build)}:{status:'build_not_found'};
 }
 async function launcherSettings(patch){
  const result=await window.SintetSettings?.pixSettings?.(patch,canAct);
  if(!result)return {status:'unavailable'};
  const {undo,...data}=result;
  if(undo)memory.remember(memoryVersion,'settings','Updated launcher settings',undo);
  return data;
 }
 async function toggleContent({profile,kind,name,enabled}){
  if(!['mods','shaders','resources'].includes(kind)||typeof enabled!=='boolean'||!name)return {status:'unsupported'};
  const target=await findProfile(profile);
  if(!target?.id||target.installed===false)return {status:'profile_not_installed'};
  const base=value=>String(value||'').replace(/\.disabled$/i,'');
  const match=await findPixContent(api,target.id,kind,name);
  if(!match.item)return match;
  const item=match.item;
  if(item.enabled===enabled)return {status:'unchanged'};
  if(!canAct())return {status:'cancelled'};
  await api.ToggleLocalWorkshopFile(target.id,kind,item.filename,enabled);
  window.dispatchEvent(new CustomEvent('sintet:local-content',{detail:{id:target.id}}));
  memory.remember(memoryVersion,'workshop','Changed '+label(item.name),async canUndo=>{
   const current=(await api.LocalWorkshop(target.id,kind)||[]).find(entry=>base(entry.filename)===base(item.filename));
   if(!current||current.enabled!==enabled)return {status:'changed_since'};
   if(!canUndo())return {status:'blocked'};
   await api.ToggleLocalWorkshopFile(target.id,kind,current.filename,item.enabled);
   window.dispatchEvent(new CustomEvent('sintet:local-content',{detail:{id:target.id}}));
   return {status:'undone'};
  });
  return {status:'saved',name:label(item.name),enabled};
 }
 async function selectIrisShader({profile,name,enabled}){
  if(typeof enabled!=='boolean'||(enabled&&!name))return {status:'shader_required'};
  const target=await findProfile(profile);
  if(!target?.id||target.installed===false)return {status:'profile_not_installed'};
  let filename='';
  if(enabled){
   const match=await findPixContent(api,target.id,'shaders',name);
   if(!match.item)return match;
   if(!match.item.enabled)return {status:'shader_file_disabled',name:label(match.item.name)};
   if(match.item.warnings?.some(warning=>warning.code==='shader-loader'))return {status:'shader_loader_required'};
   filename=match.item.filename;
  }
  if(!canAct())return {status:'cancelled'};
  const previous=await api.PixSetIrisShader(target.id,filename,enabled).catch(error=>{
   if(String(error).includes('сначала установи Iris'))return null;
   throw error;
  });
  if(!previous)return {status:'iris_required'};
  memory.remember(memoryVersion,'workshop','Changed Iris shader',async canUndo=>{
   if(!canUndo())return {status:'blocked'};
   const restored=await api.PixRestoreIrisShader(target.id,previous.revision,previous.previous);
   return {status:restored?'undone':'changed_since'};
  });
  return {status:'saved',enabled,applies:'next_launch'};
 }
 function notifyBuild(id){
  window.dispatchEvent(new Event('sintet:builds'));
  if(id)window.dispatchEvent(new CustomEvent('sintet:local-content',{detail:{id}}));
 }
 const handlers={
  ...pixWorkshopTools(api,{findProfile,canAct,signal,notifyBuild,progress,
   remember:(description,undo)=>memory.remember(memoryVersion,'workshop',description,undo),
   refresh:()=>workshop?.refreshPixBuilds?.()}),
  ...pixMaintenanceTools(api,{findProfile,canAct,progress,notifyBuild,
   refreshUpdates:state=>window.dispatchEvent(new CustomEvent('sintet:update-state',{detail:state}))}),
  perform_pix_animation({gesture}){
   return typeof gesture==='string'&&Object.hasOwn(pixGestures,gesture)?{status:'animated',gesture}:{status:'unsupported'};
  },
  async duplicate_build({profile},onReceipt){
   const original=await findProfile(profile);
   if(!original?.id||original.installed===false||!original.id.startsWith('build-'))return {status:'profile_not_installed'};
   if(!canAct())return {status:'cancelled'};
   progress('Копирую сборку…','work');
   const duplicate=await api.DuplicateWorkshopBuild(original.id);
   const {build,...result}=await waitPixBuild(api,duplicate,{signal,onReceipt,onChanged:()=>notifyBuild(),
    progress:percent=>progress('Устанавливаю копию… '+percent+'%','download'),
    pause:()=>new Promise(resolve=>setTimeout(resolve,800))});
   return build?{status:'duplicated',profile:publicProfile(build)}:result;
  },
  open_launcher_import(){
   if(!canAct()||document.querySelector('dialog:modal'))return {status:'blocked'};
   const button=document.querySelector('#open-launcher-import');
   if(!button||button.disabled)return {status:'unavailable'};
   openPixLauncherPage('settings');
   document.querySelector('#settings-tab-launcher')?.click();
   button.click();
   return {status:document.querySelector('#launcher-import')?.open?'opened':'awaiting_selection'};
  },

  get_launcher_settings:()=>launcherSettings(null),
  update_launcher_settings:args=>launcherSettings(args),
  get_build_settings:args=>buildSettings(args,false),
  update_build_settings:args=>buildSettings(args,true),
  set_content_enabled:toggleContent,
  select_iris_shader:selectIrisShader,
  get_task_history:()=>({status:'ok',actions:taskStore?.recent()||[]}),
  read_preferences:()=>({status:'ok',preferences:taskStore?.preferences()||{}}),
  save_preferences:args=>taskStore?{status:'saved',preferences:taskStore.savePreferences(args)}:{status:'blocked'},
  async read_game_diagnostics(){
   if(window.SintetStreamerMode?.active())return {status:'streamer_mode'};
   const journal=await api.Journal('');
   // Only the launcher's fixed diagnostic categories leave the machine.
   return {status:journal.revision?'ok':'no_journal',
    findings:(journal.findings||[]).slice(0,5).map(({id,title,advice})=>({id,title,advice}))};
  },
  get_appearance:args=>appearance('read',args),
  preview_appearance:args=>appearance('apply',args),
  list_recent_actions:()=>({status:'ok',actions:memory.recent()}),
  undo_recent_action:({scope})=>memory.undo(['appearance','profile','settings','workshop'].includes(scope)?scope:'',canAct),
  list_appearance_slots:args=>appearance('slots',args),
  preview_appearance_slot(args){
   if(!Number.isInteger(args.slot)||args.slot<1)return {status:'not_found'};
   return appearance('slot',args);
  },
  save_appearance:args=>appearance('save',args),
  async cancel_workshop_download(){
   if(!(await api.ModInstallState()).busy)return {status:'no_download'};
   if(!canAct())return {status:'cancelled'};
   await api.CancelModInstall();
   return {status:'cancel_requested'};
  },
  async get_game_status(){
   const [game,downloads]=await Promise.all([api.State(),api.ModInstallState()]);
   return {status:'ok',game:{running:game.running,busy:game.busy,percent:game.percent,failed:!!game.error},
    workshop:{busy:downloads.busy,percent:downloads.percent,failed:!!downloads.error}};
  },
  open_trends_view({view}){
   if(!trendsViews.includes(view)||!canAct()||document.querySelector('dialog:modal'))return {status:'blocked'};
   const screen=document.querySelector('#trends');
   const tab=screen?.querySelector('[data-trends-view="'+view+'"]');
   if(!tab)return {status:'unavailable'};
   if(screen.classList.contains('hidden')){
    window.SintetPage('home');
    document.querySelector('#trends-toggle')?.click();
   }
   if(screen.classList.contains('hidden'))return {status:'blocked'};
   tab.click();
   return {status:'opened',view};
  },
  open_lobby(){
   if(!canAct()||!window.SintetOpenLobbyPanel||document.querySelector('dialog:modal'))return {status:'blocked'};
   window.SintetOpenLobbyPanel();
   return {status:document.querySelector('#friends-panel')?.matches(':popover-open')?'opened':'awaiting_confirmation'};
  },
  prepare_new_build:args=>workshop?.preparePixBuild?.(args,canAct)??{status:'unavailable'},
  async create_build(args,onReceipt){
   if(!canAct()||document.querySelector('dialog:modal'))return {status:'blocked'};
   progress('Подбираю версию и загрузчик…','thinking');
   const prefs=taskStore?.preferences()||{};
   const {build,...result}=await createPixBuild(api,{game:prefs.game,loader:prefs.loader,...args},{
    current:launcher.pixProfile(),signal,onReceipt,
    onChanged:()=>window.dispatchEvent(new Event('sintet:builds')),
    progress:percent=>progress('Устанавливаю Minecraft… '+percent+'%','work'),
    pause:()=>new Promise(resolve=>setTimeout(resolve,800)),
   });
   if(build){
    newBuild=build;
    context.newBuild=build;
    return {...result,profile:publicProfile(build)};
   }
   return result;
  },
  get_selected_profile(){
   const profile=launcher.pixProfile();
   return profile?{status:'ok',profile:publicProfile(profile)}:{status:'no_profile'};
  },
  async list_installed_profiles({query}){
   const matches=(await profiles()).filter(item=>normalize(item.name||item.base).includes(normalize(query))||
    normalize(item.base).includes(normalize(query)));
   return {status:'ok',count:matches.length,profiles:matches.slice(0,9).map(publicProfile)};
  },
  async select_installed_profile({profile}){
   if(!profile)return {status:'profile_required'};
   const target=await findProfile(profile);
   if(!target)return {status:'profile_not_found_or_ambiguous'};
   if(!canAct())return {status:'cancelled'};
   const previous=launcher.pixProfile();
   const ok=await launcher.selectPixProfile(target.id,canAct);
   if(ok&&previous?.installed&&previous.id!==target.id){
    memory.remember(memoryVersion,'profile','Selected '+label(target.name||target.base),async canUndo=>{
     if(launcher.pixProfile()?.id!==target.id)return {status:'changed_since'};
     const restored=await launcher.selectPixProfile(previous.id,canUndo);
     return {status:restored?'undone':'blocked',profile:publicProfile(previous)};
    });
   }
   return {status:ok?'selected':'blocked',profile:publicProfile(target)};
  },
  async inspect_installed_content({profile,kind,query}){
   if(!localKinds.includes(kind))return {status:'unsupported'};
   const target=await findProfile(profile);
   if(!target?.id||target.installed===false)return {status:'profile_not_installed'};
   const items=kind==='worlds'?(await api.WorkshopWorlds(target.id)||[]).map(name=>({name,enabled:true})):
    await api.LocalWorkshop(target.id,kind)||[];
   const matches=items.filter(item=>[item.name,item.modID].some(value=>normalize(value).includes(normalize(query))));
   return {status:'ok',profile:publicProfile(target),count:matches.length,
    items:matches.slice(0,6).map(({name,filename,version,enabled})=>({name:label(name),filename:label(filename),version:label(version),enabled}))};
  },
  async get_launch_memory({profile}){
   const target=await findProfile(profile);
   if(!target)return {status:'profile_not_found_or_ambiguous'};
   const memory=await api.LaunchMemory(target.id,target.loader);
   return {status:'ok',profile:publicProfile(target),memory};
  },
  async open_build_settings({profile,tab}){
   const target=await findProfile(profile);
   if(!target?.id)return {status:'profile_not_found_or_ambiguous'};
   if(!canAct())return {status:'cancelled'};
   const opened=await workshop.openPixBuild(target.id,['general','mods','performance'].includes(tab)?tab:'general',canAct);
   return {status:opened?'opened':'blocked',profile:publicProfile(target)};
  },
  open_launcher_page({target}){
   const opened=canAct()&&!document.querySelector('dialog:modal')&&openPixLauncherPage(target);
   return {status:opened?'opened':'blocked',target};
  },
  open_my_modpacks(){
   if(!canAct()||!workshop?.openPixLibrary||document.querySelector('dialog:modal'))return {status:'blocked'};
   workshop.openPixLibrary();
   return {status:'opened'};
  },
  async play_minecraft({verify}){
   if(!canAct()||document.querySelector('dialog:modal'))return {status:'blocked'};
   if(!verify)return launcher?.playInstalled?.()
    ?{status:'launch_requested',profile:publicProfile(launcher.pixProfile())}:{status:'blocked'};
   const canReadJournal=!window.SintetStreamerMode?.active();
   const baseline=canReadJournal?await api.Journal('').catch(()=>null):null;
   if(!canAct())return {status:'cancelled'};
   const started=await launcher?.verifyPixLaunch?.();
   if(started)await new Promise(resolve=>setTimeout(resolve,7500));
   if(!canAct())return {status:'cancelled'};
   const state=await api.State();
   if(started&&state.running)return {status:'process_running'};
   const current=canReadJournal?await api.Journal('').catch(()=>null):null;
   const findings=current?.revision&&current.revision!==baseline?.revision?
    (current.findings||[]).slice(0,4).map(({id,title})=>({id,title})):[];
   return {status:started?'exited_early':'launch_unavailable',findings};
  },
  find_catalog_projects:search,
 };
 for(const name of ['show_catalog_results','inspect_catalog_project','open_catalog_project','install_catalog_project']){
  handlers[name]=(args,onReceipt)=>catalogAction(name,args,onReceipt);
 }
 return async (name,args,onReceipt)=>{
  if(!canAct())return {status:'cancelled'};
  if(!Object.hasOwn(handlers,name))return {status:'unsupported'};
  try{return await handlers[name](args,onReceipt);}
  catch{return {status:'unavailable'};}
 };
}

export async function runPixAgent({decide,execute,signal,progress,initialSteps=[],pending,recover,checkpoint=()=>{},onResult=()=>{},onThinking=()=>{}}){
 const steps=[...initialSteps];
 if(pending&&!signal.aborted){
  const result=await recover(pending);
  if(signal.aborted)return null;
  steps.push({call:pending.call,result});
  checkpoint(steps,null);
  onResult(result);
 }
 const seen=new Set(steps.map(step=>step.call.id));
 const status=name=>steps.findLast(step=>step.call.function.name===name)?.result.status;
 const previousInstall=status('install_catalog_project'),previousCreation=status('create_build');
 let maintenanceBlocked=incompleteService.has(steps.findLast(step=>serviceTools.has(step.call.function.name))?.result.status);
 let variantBlocked=steps.some(step=>step.call.function.name==='change_build_version'&&
  !['updated','unchanged'].includes(step.result.status));
 let last,installPending=!!previousInstall&&!['installed','already_installed'].includes(previousInstall),
  creationFailed=!!previousCreation&&previousCreation!=='created';
 for(let i=steps.length;i<=maxSteps&&!signal.aborted;i++){
  onThinking();
  const decision=await decide(steps);
  if(signal.aborted)return null;
  if(!decision.call)return decision.reply||null;
  if(i===maxSteps)break;
  const {id,function:fn}=decision.call;
  if(!id||!fn||seen.has(id))break;
  seen.add(id);
  const args=JSON.parse(fn.arguments);
  const unknown=steps.some(step=>step.call.function.name===fn.name&&step.result.status==='interrupted_unverified');
  if(unknown&&!replayable.has(fn.name)){
   return 'Прошлый шаг не подтверждён. Проверь результат.';
  }
  if(creationFailed&&['play_minecraft','install_catalog_project','select_installed_profile'].includes(fn.name))return 'Сначала нужно создать сборку.';
  if(fn.name==='play_minecraft'&&installPending)return 'Сначала нужно закончить установку.';
  if(fn.name==='play_minecraft'&&maintenanceBlocked)return 'Сначала разберёмся с ошибками сборки.';
  if(fn.name==='play_minecraft'&&variantBlocked)return 'Сначала нужно закончить смену версии.';
  progress('Выполняю задачу…','work');
  checkpoint(steps,{call:decision.call});
  last=await execute(fn.name,args,receipt=>checkpoint(steps,{call:decision.call,receipt}));
  if(signal.aborted)return null;
  steps.push({call:decision.call,result:last});
  checkpoint(steps,null);
  onResult(last);
  if(serviceTools.has(fn.name))maintenanceBlocked=incompleteService.has(last.status);
  if(fn.name==='create_build')creationFailed=last.status!=='created';
  if(['delete_build','remove_installed_content','change_build_version'].includes(fn.name)&&last.status==='cancelled'){
   return 'Отменили. Дальше не иду.';
  }
  if(fn.name==='change_build_version')variantBlocked=!['updated','unchanged'].includes(last.status);
  if(fn.name==='install_catalog_project'){
   installPending=!['installed','already_installed'].includes(last.status);
   if(last.status==='cancelled')return 'Установку отменили. Стоп!';
   if(last.status==='failed')return 'Установка сорвалась. Дальше не иду.';
   if(last.status==='different_target')return 'Установлено в другую сборку. Остановился.';
   if(last.status==='approval_pending')return 'Жду одобрения лидера сборки.';
   if(last.status==='unavailable'||last.status==='blocked')return 'Установку пока не открыть.';
  }
  if(last.status==='launch_requested')return 'Погнали в Minecraft!';
 }
 return signal.aborted?null:'Дошёл до лимита шагов. Продолжим?';
}
