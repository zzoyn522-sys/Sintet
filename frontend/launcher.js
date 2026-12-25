(() => {
 const q=s=>document.querySelector(s),popover=q('#versions-dialog');
 let api,catalog=[],variants=[],installs=[],selected=null,busy=false,running=false,resolving=false,previousStage='',catalogLoading=false,selectionRequest=0;
 let deleteTarget=null,deletingVersion=false;
 let copyingVersion=false,launchPending=false;
 const copyVersionButton=document.createElement('button');
 copyVersionButton.type='button';
 copyVersionButton.id='copy-version-to-build';
 copyVersionButton.className='profile-folder-button';
 copyVersionButton.hidden=true;
 copyVersionButton.innerHTML='<svg viewBox="0 0 24 24" aria-hidden="true"><rect x="4" y="5" width="16" height="15" rx="3"/><path d="M12 9v7m-3.5-3.5h7"/></svg>';
 const launchbarTools=document.createElement('span');
 launchbarTools.className='launchbar-tools';
 q('#open-profile-folder').before(launchbarTools);
 launchbarTools.append(q('#open-profile-folder'),copyVersionButton,q('#sintedot-home'),q('#delete-version-home'));
 try{selected=JSON.parse(localStorage.getItem('sintet.selectedProfile'))}catch{}
 const names={vanilla:'Vanilla',fabric:'Fabric',forge:'Forge',neoforge:'NeoForge',quilt:'Quilt'};
 const profileID=p=>p.id|| (p.loader==='vanilla'?p.base:`${p.loader}-${p.loaderVersion}-${p.base}`);
 window.SintetLauncher = {
  get profileID() {return selected ? profileID(selected) : ''},
  get catalogContext() {return selected?.base?{game:selected.base,loader:selected.loader==='vanilla'?'':selected.loader}:null},
  pixProfile(){return selected?{id:profileID(selected),name:selected.name||selected.base,
   game:selected.base,loader:selected.loader,installed:installed(selected)}:null},
  async selectPixProfile(id,isCurrent){
   if(!api||busy||running||resolving)return false;
   await refreshInstalled();
   const entry=installs.find(item=>profileID(item)===id);
   if(!entry||!isCurrent()||busy||running||resolving)return false;
   await choose(entry);
   return selected&&profileID(selected)===id;
  },
  playInstalled(){
   if(!api||!installed(selected)||q('#play').disabled)return false;
   void launchGame();
   return true;
  },
  async verifyPixLaunch(){
   if(!api||!installed(selected)||q('#play').disabled)return false;
   return await launchGame()===true;
  },
  playServer:address=>launchGame(address)
 };
 let memoryRequest = 0;
 async function refreshMemory() {
  const request = ++memoryRequest;
  try {
   const plan = selected && api?.LaunchMemory ? await api.LaunchMemory(profileID(selected), selected.loader) : null;
   if (request === memoryRequest) window.dispatchEvent(new CustomEvent('sintet:launch-memory', {detail:plan}));
  } catch (error) {
   console.error(error);
  }
 }
 const isBuild=p=>p?.id?.startsWith('build-');
 const installed=p=>!!p&&installs.some(item=>item.id===profileID(p));
 const canDeleteVersion=()=>!!api&&installed(selected)&&!isBuild(selected)&&!busy&&!running&&!resolving&&!deletingVersion&&!window.Sintedot.active();
 function setControlFlag(control,flag,value){if(control[flag]!==value)control[flag]=value}
 const quickBuilds = q('#rail-list');
 const buildsSection=quickBuilds.closest('.rail-builds');
 const buildsToggle=q('#rail-builds-toggle');
 const collapsedKey='sintet.rail.buildsCollapsed';
 function collapseBuilds(collapsed){
  buildsToggle.setAttribute('aria-expanded',String(!collapsed));
  quickBuilds.inert=collapsed;
 }
 try{collapseBuilds(localStorage.getItem(collapsedKey)==='1')}catch{}
 buildsToggle.addEventListener('click',()=>{
  const collapsed=buildsToggle.getAttribute('aria-expanded')==='true';
  collapseBuilds(collapsed);
  try{localStorage.setItem(collapsedKey,collapsed?'1':'0')}catch{}
 });
 let renderedInstalls,activeBuild,buildsLocked;
 function renderBuildShortcuts() {
  const locked=busy||running||resolving||copyingVersion||launchPending||window.Sintedot.active();
  if(renderedInstalls===installs&&activeBuild===selected?.id&&buildsLocked===locked)return;
  if(renderedInstalls!==installs){
   renderedInstalls=installs;
   const builds=installs.filter(isBuild);
   buildsSection.hidden=!builds.length;
   quickBuilds.replaceChildren(...builds.map(p=>{
    const button=document.createElement('button');
    button.type='button';
    button.dataset.build=p.id;
    button.dataset.noTranslate='';
    const icon=document.createElement('span');
    icon.className='version-build-icon';
    window.SintetBuildIcon.render(icon,p.icon||'grass');
    const name=document.createElement('span');
    name.textContent=p.name||p.base;
    button.append(icon,name);
    button.onclick=()=>{
     const current=installs.find(v=>v.id===p.id);
     if(!current||button.disabled)return;
     document.querySelector('.nav[data-page=home]').click();
     void choose(current);
    };
    return button;
   }));
  }
  activeBuild=selected?.id;
  buildsLocked=locked;
  for(const button of quickBuilds.children){
   const active=button.dataset.build===selected?.id;
   if(button.getAttribute('aria-pressed')!==String(active))button.setAttribute('aria-pressed',String(active));
   setControlFlag(button,'disabled',locked);
  }
 }
 function updateButton(){
  paintLaunchControls();
  renderBuildShortcuts();
  setControlFlag(copyVersionButton,'hidden',!installed(selected)||!!isBuild(selected));
  setControlFlag(copyVersionButton,'disabled',!canDeleteVersion()||copyingVersion);
  const label=window.SintetText?.translate('Создать сборку из версии')??'Создать сборку из версии';
  if(copyVersionButton.title!==label)copyVersionButton.title=label;
  if(copyVersionButton.getAttribute('aria-label')!==label)copyVersionButton.setAttribute('aria-label',label);
 }
 const label=p=>p.name?`${p.name} · ${p.base}`:`${p.base} · ${names[p.loader]}`;
 const isOpen=()=>popover.matches(':popover-open');
 function closeVersions(){if(isOpen())popover.hidePopover();q('#version').setAttribute('aria-expanded','false')}
 function positionVersions(){
  if(!isOpen())return;
  const trigger=q('#version'),rect=trigger.getBoundingClientRect(),anchor=(trigger.closest('.play-pill')||trigger).getBoundingClientRect();
  const gap=8, edge=12;
  const below=Math.max(0,innerHeight-anchor.bottom-gap-edge),above=Math.max(0,anchor.top-gap-edge);
  const opensAbove=below<160&&above>below;
  const width=Math.min(Math.max(rect.width,280),innerWidth-edge*2),height=Math.min(350,opensAbove?above:below);
  popover.style.width=width+'px';
  popover.style.height=height+'px';
  popover.style.left=Math.max(edge,Math.min(rect.right-width,innerWidth-width-edge))+'px';
  popover.style.top=(opensAbove?anchor.top-gap-height:anchor.bottom+gap)+'px';
 }
 function paintLaunchControls(){
  const build=!!isBuild(selected),ready=installed(selected),maintenance=window.Sintedot.active();
  const locked=busy||running||resolving||copyingVersion||launchPending;
  function setText(node,text){if(node.textContent!==text)node.textContent=text}
  const remove=q('#delete-version-home'),play=q('#play');
  setControlFlag(remove,'hidden',build);
  setControlFlag(remove,'disabled',!canDeleteVersion()||copyingVersion);
  setControlFlag(q('#sintedot-home'),'disabled',!api||!ready||locked);
  setControlFlag(q('#open-profile-folder'),'disabled',!api||!ready||resolving);
  play.toggleAttribute('data-waiting',!running&&(busy||maintenance||copyingVersion||launchPending||resolving));
  setControlFlag(play,'disabled',!selected||locked||maintenance);
  const playText=running?'Игра запущена':(busy||maintenance||copyingVersion||launchPending)?'Подождите…':resolving?'Выбор версии…':selected?(ready?'Играть':'Установить'):'Выберите версию';
  setText(q('#play-label'),window.SintetText?.translate(playText)??playText);
  window.SintetBuildIcon.render(q('#launch-game-icon'),build?selected.icon||'grass':'minecraft');
  if(!selected)return;
  setText(q('#version-text'),label(selected));
  const icon=q('#version-icon');
  setControlFlag(icon,'hidden',!build);
  window.SintetBuildIcon.render(icon,build?selected.icon||'grass':'');
  setText(q('#selected-version'),selected.base);
  q('#version').classList.toggle('installed',ready);
  setText(q('.current-game>div>span'),`${names[selected.loader]} · Java Edition`);
 }
 function seedVariants(){const keys=new Set();const list=[];for(const installedProfile of installs){const p=installedProfile.id?.startsWith('build-')?{...installedProfile}:{base:installedProfile.base,loader:installedProfile.loader,loaderVersion:installedProfile.loaderVersion};const key=p.id||p.base+'/'+p.loader;if(!keys.has(key)){keys.add(key);list.push(p)}}for(const p of [...variants,...catalog.map(v=>({base:v.id,loader:'vanilla',loaderVersion:''}))]){const key=p.base+'/'+p.loader;if(!keys.has(key)){keys.add(key);list.push(p)}}const order=new Map(catalog.map((v,i)=>[v.id,i])),rank={forge:0,fabric:1,neoforge:2,quilt:3,vanilla:4};list.sort((a,b)=>(order.get(a.base)??9999)-(order.get(b.base)??9999)||rank[a.loader]-rank[b.loader]||String(a.name||'').localeCompare(String(b.name||''),'ru'));variants=list}
 async function choose(entry){const request=++selectionRequest;closeVersions();resolving=true;updateButton();try{const value={...entry};if(value.loader!=='vanilla'&&!value.loaderVersion){const builds=await api.LoaderVersions(value.base,value.loader);if(!builds?.length)throw Error('Для этой версии загрузчик недоступен');value.loaderVersion=builds[0]}if(request!==selectionRequest)return;selected=value;void refreshMemory();try{localStorage.setItem('sintet.selectedProfile',JSON.stringify(selected))}catch{}q('#version').focus()}catch(e){if(request===selectionRequest)toast(String(e))}finally{if(request===selectionRequest){resolving=false;updateButton()}}}
 function visibleVersion(version,type,settings){
  if(isBuild(version))return true;
  const id=version.base.toLowerCase();
  if(type==='old_alpha'||type==='old_beta'||/^(?:a\d|b\d|c0\.|inf-|in-|rd-)/.test(id))return !!settings.oldVersions;
  if(/(?:^|[-_. ])(?:rc|release[ -]?candidate)(?:[ ._-]?\d+)?$/i.test(id))return !!settings.releaseCandidates;
  if(/(?:^|[-_. ])(?:pre|pre[ -]?release)(?:[ ._-]?\d+)?$/i.test(id))return !!settings.preReleases;
  if(/experimental|combat[ _-]?test|deep[ _-]?dark/.test(id))return !!settings.experimentalVersions;
  if(type==='snapshot'||/^\d{2}w\d{2}[a-z]$|[-_.]snapshot(?:[-_.]\d+)?$/.test(id))return !!settings.snapshots;
  if(type==='release'||/^\d+\.\d+(?:\.\d+)?$/.test(id))return true;
  return !!settings.experimentalVersions;
 }
 function renderVersions(){
  const types=new Map(catalog.map(v=>[v.id,v.type]));
  const settings=window.SintetSettings?.config?.settings||{};
  const words=q('#version-search').value.toLowerCase().trim().split(/\s+/).filter(Boolean);
  const fragment=document.createDocumentFragment(),rows=[];
  const matches=variants.filter(v=>{
   if(!visibleVersion(v,types.get(v.base),settings))return false;
   const text=`${v.name||''} ${v.base} ${names[v.loader]} ${v.loaderVersion}`.toLowerCase();
   return words.every(word=>text.includes(word));
  });
  for(const [heading,entries] of [['Сборки',matches.filter(isBuild)],['Версии Minecraft',matches.filter(v=>!isBuild(v))]]){
   if(!entries.length)continue;
   const group=document.createElement('div');
   group.className='version-group';
   group.setAttribute('role','group');
   group.setAttribute('aria-label',heading);
   const caption=document.createElement('div');
   caption.className='version-group-title';
   caption.textContent=heading;
   caption.setAttribute('aria-hidden','true');
   group.append(caption);
   for(const entry of entries){
    const button=document.createElement('button');
    button.type='button';
    button.className='version-row';
    button.dataset.version=entry.base;
    button.dataset.loader=entry.loader;
    button.setAttribute('role','option');
    const isSelected=selected&&profileID(selected)===profileID(entry);
    button.setAttribute('aria-selected',String(!!isSelected));
    button.classList.toggle('installed',installed(entry));
    button.classList.toggle('selected',!!isSelected);
    button.title=label(entry)+(entry.loaderVersion?' · '+entry.loaderVersion:'')+(' · '+window.SintetText.translate(installed(entry)?'Установлено':'Не установлено'));
    const content=document.createElement('span');
    if(isBuild(entry)){
     const icon=document.createElement('span');
     icon.className='version-build-icon';
     icon.setAttribute('aria-hidden','true');
     window.SintetBuildIcon.render(icon,entry.icon||'grass');
     content.append(icon);
    }
    const title=document.createElement('span');
    title.textContent=label(entry);
    content.append(title);
    const mark=document.createElement('span');
    mark.className='version-choice-mark';
    mark.setAttribute('aria-hidden','true');
    mark.textContent=isSelected?'✓':'';
    button.append(content,mark);
    button.onclick=()=>choose(entry);
    const index=rows.push(button)-1;
    button.onkeydown=event=>{
     if(event.key!=='ArrowDown'&&event.key!=='ArrowUp')return;
     event.preventDefault();
     rows[index+(event.key==='ArrowDown'?1:-1)]?.focus();
    };
    group.append(button);
   }
   fragment.append(group);
  }
  if(!rows.length){
   const empty=document.createElement('div');
   empty.className='launcher-error';
   empty.textContent='Версии не найдены';
   fragment.append(empty);
  }
  q('#version-list').replaceChildren(fragment);
  q('#version-catalog-status').hidden=!catalogLoading;
  q('#version-catalog-status').textContent=catalogLoading?'Загрузка списка модлоадеров…':'';
 }
 q('#version').onclick=()=>{if(!api||!variants.length)return;if(isOpen()){closeVersions();return}q('#version-search').value='';renderVersions();popover.showPopover();q('#version').setAttribute('aria-expanded','true');positionVersions();q('#version-search').focus()};
 q('#version-search').oninput=renderVersions;q('#version-search').onkeydown=event=>{if(event.key==='ArrowDown'){event.preventDefault();q('#version-list .version-row')?.focus()}};
 async function loadVariantCatalog(){if(catalogLoading||window.SintetNetwork.offline)return;catalogLoading=true;if(isOpen())renderVersions();try{const result=await api.VersionVariants();variants=result.variants||[];seedVariants();if(result.warnings?.length)toast(result.warnings.join('; '))}catch(e){toast('Не удалось обновить список модлоадеров: '+String(e))}finally{catalogLoading=false;if(isOpen())renderVersions()}}
 async function refreshInstalled(){
  installs=await api.Installations();
  variants=variants.filter(v=>!isBuild(v));
  if(isBuild(selected)){
   selected=installs.find(item=>item.id===selected.id)||null;
   if(!selected&&installs.length)selected=installs[0];
   try{localStorage.setItem('sintet.selectedProfile',JSON.stringify(selected))}catch{}
  }
  seedVariants();updateButton();
  void refreshMemory();
  if(isOpen())renderVersions();
 }
 window.addEventListener('sintet:builds',()=>{if(api)refreshInstalled().catch(e=>toast(String(e)))});
 window.addEventListener('sintet:mods-changed', () => void refreshMemory());
 window.addEventListener('sintet:p2p-profile',async event=>{if(!api)return;try{await refreshInstalled();const entry=installs.find(p=>p.id===event.detail.id);if(entry){selected=entry;localStorage.setItem('sintet.selectedProfile',JSON.stringify(selected));updateButton();void refreshMemory()}}catch(e){toast(String(e))}});
 async function install(profile=selected){
  if(window.SintetNetwork.offline){toast(window.SintetNetwork.message);return}
  busy=true;updateButton();
  try{
   if(isBuild(profile))await api.InstallWorkshopBuild(profile.id);
   else await api.Install(profile.base,profile.loader,profile.loaderVersion||'');
   await poll();
   return true;
  }catch(error){busy=false;updateButton();toast(String(error))}
 }
 q('#sintedot-home').onclick=()=>{if(selected)window.Sintedot.open(profileID(selected),label(selected))};
 const deleteDialog=document.createElement('dialog');
 deleteDialog.id='version-delete-dialog';
 deleteDialog.className='ws-dialog ws-build-dialog ws-build-manage ws-utility-dialog';
 deleteDialog.setAttribute('aria-labelledby','version-delete-title');
 deleteDialog.setAttribute('aria-describedby','version-delete-details');
 deleteDialog.innerHTML=`<header class="ws-build-header">
   <span class="mod-avatar ws-build-manage-icon version-delete-game" aria-hidden="true"></span>
   <div><h1 id="version-delete-title">Удалить версию?</h1>
    <div class="version-delete-selection"><span data-version-name></span><span data-version-loader></span></div>
   </div>
   <button type="button" class="account-close" data-delete-close aria-label="Закрыть">×</button>
  </header>
  <div class="ws-utility-body" id="version-delete-details">
   <ul class="ws-build-control-card version-delete-effects">
    <li>
     <span class="version-delete-effect-icon" aria-hidden="true"><svg viewBox="0 0 24 24"><path d="M7 12h10"/><circle cx="12" cy="12" r="8"/></svg></span>
     <div><strong>Будут удалены</strong><p>Файлы версии и её отдельная папка с мирами, модами и настройками.</p></div>
    </li>
    <li>
     <span class="version-delete-effect-icon" aria-hidden="true"><svg viewBox="0 0 24 24"><path d="M12 3l7 3v5c0 4-2.8 7.3-7 10-4.2-2.7-7-6-7-10V6l7-3Z"/><path d="m9 12 2 2 4-4"/></svg></span>
     <div><strong>Сохранятся</strong><p>Java, общие библиотеки и данные в общих папках.</p></div>
    </li>
   </ul>
   <p class="version-delete-warning"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 9v4m0 3v.1M10.4 4.9 3.5 17a1.8 1.8 0 0 0 1.6 2.7h13.8a1.8 1.8 0 0 0 1.6-2.7L13.6 4.9a1.8 1.8 0 0 0-3.2 0Z"/></svg><span>Это действие нельзя отменить.</span></p>
   <p class="version-delete-error" data-delete-error role="alert" hidden></p>
  </div>
  <footer class="ws-build-footer"><button type="button" data-delete-cancel autofocus>Отмена</button><button type="button" class="danger" data-delete-confirm>Удалить версию</button></footer>`;
 document.body.append(deleteDialog);
 const deleteCancel=deleteDialog.querySelector('[data-delete-cancel]');
 const deleteClose=deleteDialog.querySelector('[data-delete-close]');
 const deleteConfirm=deleteDialog.querySelector('[data-delete-confirm]');
 const deleteError=deleteDialog.querySelector('[data-delete-error]');
 q('#delete-version-home').onclick=()=>{
  if(!canDeleteVersion())return;
  deleteTarget=profileID(selected);
  deleteDialog.querySelector('[data-version-name]').textContent='Minecraft '+selected.base;
  deleteDialog.querySelector('[data-version-loader]').textContent=[names[selected.loader]||selected.loader,selected.loaderVersion].filter(Boolean).join(' · ');
  window.SintetBuildIcon.render(deleteDialog.querySelector('.version-delete-game'),'minecraft');
  deleteError.hidden=true;
  deleteError.textContent='';
  deleteDialog.querySelector('.ws-utility-body').scrollTop=0;
  deleteDialog.showModal();
 };
 deleteCancel.onclick=deleteClose.onclick=()=>{if(!deletingVersion)deleteDialog.close()};
 deleteDialog.addEventListener('cancel',event=>{if(deletingVersion)event.preventDefault()});
 deleteDialog.addEventListener('close',()=>{deleteTarget=null});
 deleteConfirm.onclick=async()=>{
  if(!api||!deleteTarget||deletingVersion)return;
  const id=deleteTarget;
  deletingVersion=true;
  deleteError.hidden=true;
  deleteCancel.disabled=deleteClose.disabled=deleteConfirm.disabled=true;
  updateButton();
  try{
   await api.DeleteVersion(id);
   installs=installs.filter(item=>item.id!==id);
   seedVariants();
   deleteDialog.close();
   window.dispatchEvent(new Event('sintet:builds'));
   toast('Версия удалена');
  }catch(error){
   deleteError.textContent=String(error?.message||error);
   deleteError.hidden=false;
   void refreshInstalled().catch(()=>{});
  }finally{
   deletingVersion=false;
   deleteCancel.disabled=deleteClose.disabled=deleteConfirm.disabled=false;
   updateButton();
  }
 };
 q('#open-profile-folder').onclick=async()=>{if(!api||!selected||!installed(selected)||resolving)return;try{await api.OpenProfileFolder(profileID(selected))}catch(error){toast(String(error))}};
 const copyDialog=document.createElement('dialog');
 copyDialog.id='version-copy-dialog';
 copyDialog.className='ws-dialog ws-build-dialog ws-build-manage ws-utility-dialog';
 copyDialog.setAttribute('aria-labelledby','version-copy-title');
 copyDialog.innerHTML=`
  <header class="ws-build-header">
   <div><h1 id="version-copy-title">Создать сборку из версии</h1><span data-source-version></span></div>
  </header>
  <div class="ws-utility-body">
   <p>Миры, моды и настройки будут скопированы в отдельную сборку. Исходная версия останется на месте. Копии файлов займут дополнительное место на диске.</p>
   <p role="alert"></p>
  </div>
  <footer class="ws-build-footer"><button type="button" data-copy-cancel autofocus>Отмена</button><button type="button" class="primary" data-copy-confirm>Создать сборку</button></footer>`;
 document.body.append(copyDialog);
 const copyCancel=copyDialog.querySelector('[data-copy-cancel]');
 const copyConfirm=copyDialog.querySelector('[data-copy-confirm]');
 const copyError=copyDialog.querySelector('[role="alert"]');
 copyVersionButton.onclick=()=>{
  if(!canDeleteVersion()||copyingVersion)return;
  copyDialog.querySelector('[data-source-version]').textContent=label(selected);
  copyError.textContent='';
  copyDialog.showModal();
 };
 copyCancel.onclick=()=>copyDialog.close();
 copyDialog.addEventListener('cancel',event=>{if(copyingVersion)event.preventDefault()});
 copyConfirm.onclick=async()=>{
  if(!canDeleteVersion()||copyingVersion)return;
  const sourceID=profileID(selected);
  copyingVersion=true;
  copyCancel.disabled=copyConfirm.disabled=true;
  copyError.textContent='';
  updateButton();
  try{
   const build=await api.CopyVersionToWorkshopBuild(sourceID);
   copyDialog.close();
   await refreshInstalled();
   const entry=installs.find(item=>item.id===build.id);
   if(entry&&selected&&profileID(selected)===sourceID)await choose(entry);
   window.dispatchEvent(new CustomEvent('sintet:profile-copied',{detail:build}));
   window.dispatchEvent(new Event('sintet:builds'));
   toast(window.SintetText.translate('Сборка создана'));
  }catch(error){
   const message=String(error?.message||error);
   if(copyDialog.open)copyError.textContent=message;
   else toast(message);
  }finally{
   copyingVersion=false;
   copyCancel.disabled=copyConfirm.disabled=false;
   updateButton();
  }
 };
 async function launchGame(address=''){
  const t=window.SintetText.translate;
  if(!api||launchPending||busy||running||resolving||copyingVersion||window.Sintedot.active()){
   if(address)toast(t('Дождись завершения игры или установки'));
   return;
  }
  if(!selected||(address&&!installed(selected))){
   if(address)toast(t('Выбери установленную версию Minecraft на главной'));
   return;
  }
  if(address&&window.SintetNetwork.offline){toast(window.SintetNetwork.message);return}
  const profile=selected;
  launchPending=true;
  updateButton();
  try{
   if(!await saveNick()){
    if(address)toast(q('#nick-error').textContent);
    return;
   }
   if(busy||running||resolving||selected!==profile)return;
   if(!installed(profile)){await install(profile);return}
   busy=true;
   updateButton();
   const name=q('#nickname').value.trim();
   if(address){
    await api.LaunchServer(profileID(profile),name,address);
    window.SintetPage?.('home');
   }else await api.Launch(profileID(profile),name);
   await poll();
   return true;
  }catch(error){busy=false;toast(t(String(error?.message||error)))}
  finally{launchPending=false;updateButton()}
 }
 q('#play').onclick=()=>launchGame();
 const logDialog=q('#logs-dialog'),gameLog=q('#game-log'),analysis=q('#journal-analysis');
 const failureDialog=document.createElement('dialog');failureDialog.className='install-error-dialog';
 failureDialog.innerHTML='<header><h2>Ошибка установки или запуска</h2><button type="button" data-error-close aria-label="Закрыть">×</button></header><pre tabindex="0"></pre><footer><button type="button" data-error-copy>Скопировать ошибку</button><button type="button" data-error-done>Закрыть</button></footer>';
 document.body.append(failureDialog);let fullFailure='';
 q('#install-error-details').onclick=()=>{failureDialog.querySelector('pre').textContent=fullFailure;failureDialog.showModal()};
 failureDialog.querySelector('[data-error-close]').onclick=failureDialog.querySelector('[data-error-done]').onclick=()=>failureDialog.close();
 failureDialog.querySelector('[data-error-copy]').onclick=async()=>{try{await navigator.clipboard.writeText(failureDialog.querySelector('pre').textContent);toast('Ошибка скопирована')}catch{toast('Выдели текст ошибки и скопируй вручную')}};
 let journal=null,readingJournal=false;

 function journalTab(raw){
  analysis.hidden=raw;
  gameLog.hidden=!raw;
  q('#journal-analysis-tab').setAttribute('aria-pressed',String(!raw));
  q('#journal-text-tab').setAttribute('aria-pressed',String(raw));
 }
 q('#journal-analysis-tab').onclick=()=>journalTab(false);
 q('#journal-text-tab').onclick=()=>journalTab(true);

 function journalMessage(message){
  const element=document.createElement('p');
  element.className='journal-message';
  element.textContent=message;
  return element;
 }
 function showEvidence(line){
  journalTab(true);
  const text=gameLog.firstChild;
  if(!text||text.nodeType!==Node.TEXT_NODE)return;
  let start=0;
  for(let current=1;current<line;current++){
   const end=text.data.indexOf('\n',start);
   if(end<0)return;
   start=end+1;
  }
  const end=text.data.indexOf('\n',start);
  const range=document.createRange();
  range.setStart(text,start);
  range.setEnd(text,end<0?text.length:end);
  gameLog.focus();
  gameLog.scrollTop+=range.getBoundingClientRect().top-gameLog.getBoundingClientRect().top-24;
  const selection=window.getSelection();
  selection.removeAllRanges();
  selection.addRange(range);
 }
 function journalProfile(){
  if(!journal?.profile)return selected;
  if(selected&&profileID(selected)===journal.profile)return selected;
  if(journal.profile.startsWith('build-'))return {id:journal.profile};
  return installs.find(item=>item.id===journal.profile)||variants.find(item=>profileID(item)===journal.profile)||null;
 }
 function updateJournalActions(){
  q('#repair-install').disabled=!api||!journalProfile()||busy||running;
 }
 async function refreshGameLog(){
  if(readingJournal)return;
  readingJournal=true;
  try{
   if(!api){analysis.replaceChildren(journalMessage('Нет соединения с лаунчером'));return}
   const result=await api.Journal(journal?.revision||'');
   if(journal?.revision===result.revision)return;
   journal=result;
   const content=result.text||'Игра ещё не запускалась.';
   if(gameLog.textContent!==content)gameLog.textContent=content;
   const items=[];
   for(const finding of result.findings||[]){
    const card=document.createElement('article');
    card.className='journal-finding';
    const title=document.createElement('h2');
    title.textContent=finding.title;
    const advice=document.createElement('p');
    advice.textContent=finding.advice;
    const evidence=document.createElement('button');
    evidence.type='button';
    evidence.className='journal-evidence';
    evidence.title=finding.evidence;
    evidence.onclick=()=>showEvidence(finding.line);
    const snippet=document.createElement('code');
    snippet.textContent=finding.evidence;
    const link=document.createElement('span');
    link.textContent='Показать в логе';
    evidence.append(snippet,link);
    card.append(title,advice,evidence);
    items.push(card);
   }
   if(!items.length)items.push(journalMessage(result.text?'Известных причин сбоя пока не найдено.':'Игра ещё не запускалась.'));
   if(result.partial)items.push(journalMessage('Журнал длинный. Показаны и разобраны начало и конец файла.'));
   analysis.replaceChildren(...items);
   updateJournalActions();
  }catch(error){analysis.replaceChildren(journalMessage(window.SintetText.format('Не удалось прочитать журнал: %s',String(error))))}
  finally{readingJournal=false}
 }
 q('#cancel-install').onclick=()=>api?.CancelInstall();
 q('#repair-install').onclick=()=>{
  const profile=journalProfile();
  if(!api||!profile||busy||running)return;
  logDialog.close();
  window.Sintedot.open(profileID(profile),profile.base?label(profile):profile.id,'game');
 };
 q('#open-logs').onclick=()=>{if(window.SintetStreamerMode.active())return;journalTab(false);updateJournalActions();logDialog.showModal();void refreshGameLog()};
 q('#logs-close').onclick=()=>logDialog.close();

 const mb=n=>window.SintetLanguage.formatSize(n/1048576,'megabyte',1);
 let polling=false, previousLaunchWarning='', repairProfile='';
 q('#install-error-repair').onclick=()=>{
  if(!repairProfile||busy||running)return;
  const profile=installs.find(item=>item.id===repairProfile);
  window.Sintedot.open(repairProfile,profile?label(profile):repairProfile,'game');
 };
 const panel=q('#transfer-panel'),trigger=q('#transfer-trigger');
 const volume=n=>n<1024?n+' Б':n<1048576?Math.round(n/1024)+' КБ':mb(n);
 function eta(bytes,speed){
  if(!speed||bytes<=0)return '';
  const seconds=Math.ceil(bytes/speed);
  return '≈ '+(seconds>=3600?Math.floor(seconds/3600)+' ч ':'')+(seconds>=60?Math.floor(seconds/60)%60+' мин ':'')+seconds%60+' с';
 }
 function rows(container,title,files){
  if(!title){container.replaceChildren();return}
  if(!container.firstChild)container.append(document.createElement('h3'));
  container.firstChild.textContent=title;
  while(container.children.length>files.length+1)container.lastChild.remove();
  files.forEach((f,i)=>{
   let row=container.children[i+1];
   if(!row){
    row=document.createElement('div');row.className='transfer-row';
    row.innerHTML='<div><span></span><small></small></div><div><span></span><small></small></div>';
    container.append(row);
   }
   const [name,size,host,status]=row.querySelectorAll('span,small');
   name.textContent=name.title=f.Name;
   host.textContent=host.title=f.Host||'Источник неизвестен';
   size.textContent=volume(f.Done)+(f.Total>0&&f.Done!==f.Total?' / '+volume(f.Total):'');
   status.textContent=f.Group+(f.Status?' · '+f.Status:'');
  });
 }
 function displayTransfers(state){
  const report=state.transfers||{},active=report.Active||[],recent=report.Recent||[];
  trigger.hidden=!state.busy&&!active.length&&!recent.length;
  const speed=active.length&&report.Speed?volume(report.Speed)+'/с':'';
  trigger.lastElementChild.textContent=speed||'Загрузки';
  const game=active.filter(f=>f.Group!=='Мастерская');
  const batch=state.busy&&state.total>0;
  if(batch&&game.length){
   state.done=Math.min(state.total,state.done+game.reduce((n,f)=>n+f.Done,0));
   state.percent=Math.min(99.9,state.done/state.total*100);
  }
  if(!panel.matches(':popover-open'))return;
  q('#transfer-speed').textContent=speed;
  const summary=q('#transfer-summary');
  const files=batch?game:active;
  const total=batch?state.total:files.every(f=>f.Total>0)?files.reduce((n,f)=>n+f.Total,0):0;
  const done=batch?state.done:files.reduce((n,f)=>n+f.Done,0);
  summary.hidden=!total;
  if(total){
   const remaining=Math.max(0,total-done);
   summary.firstElementChild.textContent=(batch?'Готово с учётом кэша':'Текущие файлы')+' · '+volume(done)+' из '+volume(total);
   summary.querySelector('progress').value=100*done/total;
   summary.lastElementChild.textContent=['Осталось '+volume(remaining),files.length?eta(remaining,batch?report.GameSpeed:report.Speed):'',batch&&state.fileCount?state.files+' / '+state.fileCount+' файлов':''].filter(Boolean).join(' · ');
  }
  rows(q('#transfer-active'),active.length?'Сейчас скачивается · '+active.length:state.busy?state.stage:'Нет активных загрузок',active);
  rows(q('#transfer-history'),recent.length?'Последние загрузки · '+recent.length:'',recent);
 }
 async function poll(){
  if(!api||polling)return;
  polling=true;
  try{
   const state=await api.State(),wasBusy=busy,wasRunning=running;
   displayTransfers(state);
   busy=state.busy;
   running=state.running;
   updateButton();
   if(logDialog.open)updateJournalActions();
   q('.app-footer').classList.toggle('has-launch-error',!!state.error);
   q('#install-status').hidden=(!busy&&!state.error)||window.Sintedot.active();
   const t=window.SintetText.translate, stage=t(state.stage||''), error=t(state.error||'');
   q('#install-stage').textContent=error?stage+': '+error:stage;
   q('#install-stage').title=state.error||state.stage;
   q('#install-error-details').hidden=!state.error;
   repairProfile=!busy&&!running&&state.error&&state.repairAvailable?state.profile:'';
   q('#install-error-repair').hidden=!repairProfile;
   fullFailure=state.error?state.stage+'\n'+state.error+(state.errorDetails&&state.errorDetails!==state.error?'\n\nТехнические подробности:\n'+state.errorDetails:''):'';
   q('#install-percent').textContent=busy&&state.total>0?Math.floor(state.percent)+'%':'';
   const progress=q('#install-progress');
   progress.hidden=!busy;
   if(state.total>0)progress.value=state.percent||0;
   else progress.removeAttribute('value');
   q('#install-detail').textContent=busy&&state.total>0?window.SintetText.format('%s / %s · %d / %d файлов',mb(state.done),mb(state.total),state.files,state.fileCount):'';
   q('#cancel-install').hidden=!busy;
   if(!busy&&(wasBusy||state.stage!==previousStage)&&state.stage==='Установлено'){
    await refreshInstalled();
    toast('Установка завершена. Можно играть.');
   }
   if(state.stage!==previousStage&&state.error)toast(state.error);
   if(state.running && !wasRunning && state.autoMemory?.mods > 50 && !state.launchWarning){
    const {mods, memoryMB}=state.autoMemory;
    const size=window.SintetLanguage.formatSize(memoryMB/1024,'gigabyte',memoryMB%1024?1:0);
    toast(window.SintetText.format('Для сборки с %d модами выделено %s ОЗУ.', mods, size));
   }
   if(state.running&&state.launchWarning&&state.launchWarning!==previousLaunchWarning)toast(state.launchWarning);
   previousLaunchWarning=state.running?state.launchWarning||'':'';
   if(logDialog.open&&(state.log||state.error)&&(busy||running||wasBusy||wasRunning||state.stage!==previousStage))await refreshGameLog();
   previousStage=state.stage;
  }catch(error){console.error(error)}finally{polling=false}
 }
 async function refreshRemoteVersions(){
  const data=await api.ListVersions();
  if(data.latest)window.dispatchEvent(new CustomEvent('sintet:notification-minecraft',{detail:data.latest}));
  catalog=data.versions;
  seedVariants();
  if(!selected&&data.latest){
   selected={base:data.latest,loader:'vanilla',loaderVersion:''};
   void refreshMemory();
  }
  updateButton();
  if(isOpen())renderVersions();
  if(!window.SintetNetwork.offline)void loadVariantCatalog();
 }
 async function init(){
  for(let i=0;i<100&&!window.go?.main?.App;i++)await new Promise(r=>setTimeout(r,100));
  await window.SintetSettings?.ready;
  api=window.go?.main?.App;
  if(!api){q('#version-text').textContent='Запустите Sintet через Start.bat';return}
  try{
   await refreshInstalled();
   if(!selected||!names[selected.loader]||!installed(selected)&&window.SintetNetwork.offline)selected=installs.find(p=>p.loader==='vanilla')||installs[0]||null;
   void refreshMemory();
   updateButton();
   await poll();
   setInterval(poll,500);
   await refreshRemoteVersions();
  }catch(e){
   if(!selected)q('#version-text').textContent=window.SintetNetwork.offline?window.SintetNetwork.message:'Не удалось получить версии';
   if(!window.SintetNetwork.offline&&!installs.length)toast(String(e));
  }
 }
 window.addEventListener('sintet:network',event=>{
  if(!api)return;
  if(!event.detail.offline)refreshRemoteVersions().catch(e=>{if(!selected)toast(String(e))});
  else if(!selected)q('#version-text').textContent=window.SintetNetwork.message;
 });
 document.addEventListener('pointerdown',event=>{if(isOpen()&&!popover.contains(event.target)&&!q('#version').contains(event.target))closeVersions()});document.addEventListener('keydown',event=>{if(event.key==='Escape'&&isOpen()){event.preventDefault();closeVersions();q('#version').focus()}});q('#version').addEventListener('keydown',event=>{if(event.key==='ArrowDown'&&!isOpen()){event.preventDefault();q('#version').click()}});window.addEventListener('resize',positionVersions);document.addEventListener('scroll',event=>{if(isOpen()&&!popover.contains(event.target))positionVersions()},true);
 window.addEventListener('sintet:news-layout',closeVersions);
 window.addEventListener('sintet:settings',()=>{if(isOpen())renderVersions();if(api)void refreshMemory()});
 window.addEventListener('sintet:settings',async event=>{if(event.detail.rootChanged&&api){closeVersions();previousStage='';try{const data=await api.ListVersions();catalog=data.versions;variants=[];await refreshInstalled();await poll();loadVariantCatalog()}catch(e){toast(String(e))}}});init();
})();
