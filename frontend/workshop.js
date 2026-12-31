import {openShaderOptions} from './shader-options.js';
import {workshopCategories as categories} from './data/workshop.js';
import {downloadPixProject} from './data/pix-install.js';
import {versionRange,preferredTarget,installationTargets,orderModVersions} from './data/mod-versions.js';
import {catalogDescription,showCatalogDescription} from './data/workshop-translation.js';
import {resourceResolution} from './data/resourcepacks.js';
import {mergeWorkshopResults,projectSources,searchWorkshopSources,workshopProviders} from './data/workshop-sources.js';
import {activeSharedBuild,answerSharedBuild,canShareBuild,handleSharedDrop,mountSharedSettings,refreshSharedBuilds,selectSharedPanel,sharedBuildCard,sharedBuildList,sharedBuildSettings,sharedSettingsBusy} from './shared-builds.js';
import {clearWorkshopLoading,showWorkshopLoading,workshopLoading} from './workshop-loading.js';
const q=s=>document.querySelector(s);
const extraContent={
 worlds:{label:'Карта / Мир',heading:'О мире',hint:'Мир появится в одиночной игре выбранной сборки.'},
 datapacks:{label:'Дата-пак',heading:'О дата-паке',hint:'Дата-пак устанавливается отдельно для выбранного мира.'},
 plugins:{label:'Плагин',heading:'О плагине',hint:'Выбери платформу и папку отдельного сервера. В одиночной игре серверные плагины не работают.'},
};
const isExtra=kind=>Object.hasOwn(extraContent,kind);
const pluginPlatforms={paper:'Paper',purpur:'Purpur',spigot:'Spigot',bukkit:'Bukkit',folia:'Folia',velocity:'Velocity',bungeecord:'BungeeCord',waterfall:'Waterfall'};
const catalogKinds=['mods','resources','shaders','modpacks',...Object.keys(extraContent)];
const isZipPack=kind=>kind==='resources'||kind==='shaders';
const contentFolder=kind=>({resources:'resourcepacks',shaders:'shaderpacks',worlds:'saves',datapacks:'saves'}[kind]||'mods');
const names={sintedmods:'SintedMods',modrinth:'Modrinth',curseforge:'CurseForge',fabric:'Fabric',forge:'Forge',neoforge:'NeoForge',quilt:'Quilt',vanilla:'Vanilla'};
const state={scope:'catalog',category:'mods',provider:'modrinth',query:'',offset:0,items:[],sourceResults:{},targets:[],target:'',request:0,modal:0,filesRequest:0,planRequest:0,filters:{game:'',loader:'',topic:'',sort:'downloads'},filtersOpen:false,snapshots:false};
let filterMetadata={games:[],snapshots:[],topics:[],resourceTopics:[],packTopics:[],worldTopics:[],dataPackTopics:[],pluginTopics:[]};
const filterSets={};let lastInstallKind='mods',lastSharedInstall=null;
let api,project,versions=[],plan=null,searchTimer,polling=false,previousBusy=false,modInstalling=false,targetRequest=0,modTarget='';
let modDialogTargets=[],modDialogTarget='';
const list=q('#workshop-list'),dialog=q('#mod-install-dialog');
const localDetails=q('#ws-local-details'),localDelete=q('#ws-local-delete-dialog'),localDropzone=q('#ws-local-dropzone');
let localBusy=false,detailsFile=null,deleteFile=null;
const localThemes=()=>state.scope==='local'&&state.category==='themes';
const catalogThemes=()=>state.scope==='catalog'&&state.category==='themes';
const localContent=()=>state.scope==='local'&&(state.category==='mods'||isZipPack(state.category));
const localContext=()=>{
 const target=selectedTarget();
 return localContent()&&target?{target:target.id,kind:state.category,label:targetLabel(target),shared:target.sharedId,readOnly:target.readOnly}:null;
};
const sameContext=context=>localContent()&&state.target===context.target&&state.category===context.kind;
const node=(tag,className,text)=>{const el=document.createElement(tag);if(className)el.className=className;if(text!==undefined)el.textContent=text;return el};
const message=text=>{q('#workshop-results').textContent=text||''};
const error=err=>String(err?.message||err).replace(/^Error:\s*/,'');
const downloads=(value,compact=true)=>Number.isFinite(value)?new Intl.NumberFormat(document.documentElement.lang,compact?{notation:'compact',maximumFractionDigits:1}:{}).format(value):'–';
function downloadBadge(item){const badge=node('span','ws-download-count','↓ '+downloads(item.downloads));badge.title=downloads(item.downloads,false)+' скачиваний';return badge}
const size=bytes=>window.SintetLanguage.formatBytes(bytes);

const bulkSelection=new Map(),bulkRows=new WeakMap(),bulkDialog=q('#ws-bulk-delete');
let bulkScope='',bulkBusy=false,pendingBulk=null;
const bulkContext=()=>state.scope==='local'&&!isExtra(state.category)?state.category+'/'+(localContent()?state.target:''):'';
const canDisable=({item})=>localContent()?item.enabled&&!item.readOnly:localThemes()&&themeLibrary().activeSlot===item.index+1;
const keepsBuild=({item})=>item.shared&&item.shared.role!=='owner';
const allGuestBuilds=entries=>entries.length>0&&entries.every(keepsBuild);

function paintBulkSelection(){
 const context=bulkContext();
 if(bulkScope!==context){bulkSelection.clear();bulkScope=context}
 const count=bulkSelection.size;
 const toolbar=q('#ws-bulk-toolbar');
 toolbar.hidden=!count;
 q('#ws-bulk-hint').hidden=!context||!!count;
 toolbar.parentElement.toggleAttribute('data-bulk',!!count);
 q('#ws-bulk-count').textContent=window.SintetText.format('Выбрано: %d',count);
 q('#ws-bulk-disable').hidden=![...bulkSelection.values()].some(canDisable);
 q('#ws-bulk-remove span').textContent=allGuestBuilds([...bulkSelection.values()])?'Убрать из списка':'Удалить';
 for(const button of toolbar.querySelectorAll('button'))button.disabled=bulkBusy;
 for(const row of list.querySelectorAll('[data-bulk-key]'))paintBulkRow(row);
}

function paintBulkRow(row){
 const selected=bulkSelection.has(row.dataset.bulkKey);
 row.toggleAttribute('data-bulk-selected',selected);
 if(selected)row.setAttribute('aria-describedby','ws-bulk-count');else row.removeAttribute('aria-describedby');
}

function selectable(row,key,item){
 row.dataset.bulkKey=key;
 if(row.tabIndex<0)row.tabIndex=0;
 row.setAttribute('aria-keyshortcuts','Shift+Space');
 const entry={key,item};
 bulkRows.set(row,entry);
 if(bulkSelection.has(key))bulkSelection.set(key,entry);
 paintBulkRow(row);
}

function toggleBulkRow(row){
 const entry=row&&bulkRows.get(row);
 if(!entry||bulkBusy||localBusy||themeBusy||state.scope!=='local')return;
 if(bulkSelection.has(entry.key))bulkSelection.delete(entry.key);else bulkSelection.set(entry.key,entry);
 paintBulkSelection();
}

list.addEventListener('contextmenu',event=>{
 const row=event.target.closest('[data-bulk-key]');
 if(!row)return;
 event.preventDefault();
 toggleBulkRow(row);
});
list.addEventListener('click',event=>{
 if(!bulkSelection.size)return;
 const row=event.target.closest('[data-bulk-key]');
 if(!row)return;
 event.preventDefault();
 event.stopPropagation();
 toggleBulkRow(row);
},true);
list.addEventListener('keydown',event=>{
 if(event.shiftKey&&event.key===' '&&bulkRows.has(event.target)){
  event.preventDefault();
  event.stopPropagation();
  toggleBulkRow(event.target);
 }
},true);
document.addEventListener('keydown',event=>{
 if(event.key==='Escape'&&!document.querySelector('dialog[open]')&&!q('#workshop').classList.contains('hidden')&&bulkSelection.size&&!bulkBusy){
  bulkSelection.clear();
  paintBulkSelection();
 }
});
q('#ws-bulk-clear').onclick=()=>{bulkSelection.clear();paintBulkSelection()};

function bulkOperation(disable){
 return {kind:state.category,target:state.target,context:bulkContext(),entries:[...bulkSelection.values()].filter(entry=>!disable||canDisable(entry)),disable};
}

q('#ws-bulk-remove').onclick=()=>{
 if(bulkBusy||!bulkSelection.size)return;
 pendingBulk=bulkOperation(false);
 const {kind,entries}=pendingBulk;
 const guestsOnly=allGuestBuilds(entries);
 q('#ws-bulk-delete-title').textContent=guestsOnly?'Убрать выбранные сборки?':'Удалить выбранное?';
 q('#ws-bulk-delete-confirm').textContent=guestsOnly?'Убрать из списка':'Удалить';
 const details=[];
 if(entries.some(entry=>!keepsBuild(entry)))details.push('Локальные файлы удаляемых сборок, включая моды, конфиги и миры, будут удалены.');
 if(entries.some(({item})=>item.shared?.role==='owner'))details.push('Общие сборки, где ты лидер, исчезнут у всех участников.');
 if(entries.some(keepsBuild))details.push('Для сборок, куда тебя пригласили, твой доступ завершится.');
 q('#ws-bulk-delete-hint').textContent=kind==='modpacks'?details.join(' '):kind==='themes'?'Выбранные оформления будут удалены из лаунчера.':'Выбранные файлы будут удалены из сборки.';
 q('#ws-bulk-delete-list').replaceChildren(...entries.map(({item})=>node('li','',item.name)));
 bulkDialog.showModal();
};
q('#ws-bulk-delete-cancel').onclick=()=>bulkDialog.close();
bulkDialog.addEventListener('cancel',event=>{if(bulkBusy)event.preventDefault()});
bulkDialog.addEventListener('close',()=>{pendingBulk=null});
q('#ws-bulk-delete-confirm').onclick=()=>{if(pendingBulk)void runBulk(pendingBulk)};
q('#ws-bulk-disable').onclick=()=>void runBulk(bulkOperation(true));

q('#ws-my-mod-update').onclick=async()=>{
 const context=localContext();
 if(context?.kind!=='mods'||context.readOnly||localBusy||bulkBusy)return;
 localBusy=true;
 updateLocalControls();
 try{
  const shared=context.shared?await api.SharedBuildDetail(context.shared):null;
  if(sameContext(context))window.Sintedot.open(shared?'shared:'+context.shared:context.target,context.label,'update',shared);
 }catch(e){window.toast?.(error(e))}
 finally{localBusy=false;updateLocalControls()}
};
q('#ws-my-mod-disable').onclick=()=>{
 const context=localContext();
 if(context?.kind!=='mods'||context.readOnly)return;
 const entries=state.items.map(item=>({key:item.filename,item})).filter(canDisable);
 void runBulk({kind:context.kind,target:context.target,context:bulkContext(),entries,disable:true});
};

async function runBulk({kind,target,context,entries,disable}){
 if(!entries.length||bulkBusy||localBusy||themeBusy)return;
 bulkBusy=true;
 paintBulkSelection();
 updateLocalControls();
 const dialogButtons=[...bulkDialog.querySelectorAll('button')];
 dialogButtons.forEach(button=>button.disabled=true);
 const failed=[];
 let changed=0;
 try{
  for(const {key,item} of entries){
   try{
    if(kind==='modpacks'){
     if(item.shared?.role==='owner')await api.DeleteSharedWorkshopBuild(item.shared.id);
     else if(item.shared)await answerSharedBuild(item.shared.id,item.shared.role==='invited'?'decline':'leave');
     else await api.DeleteWorkshopBuild(item.id);
    }
    else if(kind==='themes'){
     if(disable)await api.SetActiveAppearanceSlot(-1);
     else await api.ClearAppearanceSlot(item.index);
    }else if(disable)await api.ToggleLocalWorkshopFile(target,kind,item.filename,false);
    else await api.RemoveLocalWorkshopFile(target,kind,item.filename);
    changed++;
    if(bulkContext()===context)bulkSelection.delete(key);
   }catch(e){failed.push(item.name+' · '+error(e))}
  }
  if(changed&&kind==='themes')await window.SintetAppearance.refreshLibrary(true);
  if(changed&&kind==='modpacks'){
   await refreshSharedBuilds();
   window.dispatchEvent(new Event('sintet:builds'));
  }
  if(changed&&bulkContext()===context)await load();
 }catch(e){failed.push(error(e))}
 finally{
  bulkBusy=false;
  if(bulkDialog.open)bulkDialog.close();
  dialogButtons.forEach(button=>button.disabled=false);
  paintBulkSelection();
  updateLocalControls();
 }
 if(changed)window.toast?.(window.SintetText.format(disable?'Отключено: %d':allGuestBuilds(entries)?'Убрано из списка: %d':'Удалено: %d',changed));
 if(failed.length){
  const summary=window.SintetText.format('Ошибок: %d',failed.length)+' · '+failed.slice(0,3).join(' · ');
  if(bulkContext()===context)message(summary);else window.toast?.(summary);
 }
}

const targetLabel=t=>t.name||`${t.game} · ${names[t.loader]||t.loader}`;
function providerBadge(provider){
 const badge=node('span','ws-source',names[provider]||provider);
 badge.dataset.provider=provider;
 return badge;
}
function catalogSourceBadges(item){
 const badges=node('div','ws-source-badges');
 badges.append(...projectSources(item).map(source=>providerBadge(source.provider)));
 return badges;
}
function selectedTarget(){return state.targets.find(t=>t.id===state.target)}
function selectedProfile(){try{const p=JSON.parse(localStorage.getItem('sintet.selectedProfile'));return p.id||(p.loader==='vanilla'?p.base:`${p.loader}-${p.loaderVersion}-${p.base}`)}catch{return ''}}
function image(target,title,url){target.replaceChildren(node('span','',title.slice(0,2).toUpperCase()));if(!url)return;try{if(!['https:','http:'].includes(new URL(url,location.href).protocol))return}catch{return};const img=node('img');img.alt='';img.draggable=false;img.referrerPolicy='no-referrer';img.src=url;img.onerror=()=>img.remove();target.append(img)}
function options(select,items,desired){select.replaceChildren(...items.map(item=>{const option=node('option','',item.label);option.value=item.value;return item.icon?window.SintetBuildIcon.labelOption(option,item.icon):option}));if(items.some(i=>i.value===desired))select.value=desired;select.disabled=!items.length;if(!items.length){const empty=node('option','','Нет подходящих вариантов');empty.value='';select.append(empty)}window.SintetUI?.select.refresh(select)}
const targetOption=target=>({
 value:target.id,
 label:targetLabel(target),
 icon:(target.sharedId||target.id.startsWith('build-'))?(target.icon||'grass'):'minecraft',
});
function remember(){if(catalogKinds.includes(state.category))filterSets[state.category]={...state.filters};try{localStorage.setItem('sintet.workshop',JSON.stringify({scope:state.scope,category:state.category,provider:state.provider,target:state.target,modTarget,filters:state.filters,filterSets,filtersOpen:state.filtersOpen,snapshots:state.snapshots}))}catch{}}
function updateContentFilters(){
 const {category,filters}=state;
 const topics=({
  resources:filterMetadata.resourceTopics,modpacks:filterMetadata.packTopics,shaders:[],
  worlds:filterMetadata.worldTopics,datapacks:filterMetadata.dataPackTopics,plugins:filterMetadata.pluginTopics,
 })[category]??filterMetadata.topics;
 const quick=({
  resources:['pvp','vanilla','realistic','simplistic'],
  modpacks:['adventure','optimization','quests','technology'],
  mods:['pvp','survival','optimization','adventure'],
 })[category]??topics.slice(0,4).map(topic=>topic.id);
 options(q('#ws-filter-topic'),[{value:'',label:'Все тематики'},...topics.map(topic=>({value:topic.id,label:topic.name}))],filters.topic);
 filters.topic=q('#ws-filter-topic').value;
 q('#ws-quick-topics').replaceChildren(...quick.map(id=>{const b=node('button','',topics.find(t=>t.id===id)?.name||id);b.type='button';b.dataset.topic=id;return b}));
 const plugin=category==='plugins',loader=q('#ws-filter-loader');
 q('#ws-filter-loader-label').textContent=plugin?'Платформа сервера':'Загрузчик';
 loader.setAttribute('aria-label',plugin?'Платформа сервера':'Фильтр по загрузчику');
 const platforms=plugin?Object.keys(pluginPlatforms):['fabric','forge','neoforge','quilt'];
 options(loader,[{value:'',label:plugin?'Любая платформа':'Любой загрузчик'},...platforms.map(value=>({value,label:plugin?pluginPlatforms[value]:names[value]}))],filters.loader);
 filters.loader=loader.value;
 for(const key of ['game','resolution','sort']){q('#ws-filter-'+key).value=filters[key]||'';window.SintetUI?.select.refresh(q('#ws-filter-'+key))}
}
function switchCategory(id){if(catalogKinds.includes(state.category))filterSets[state.category]={...state.filters};state.category=id;if(catalogKinds.includes(id)){state.filters={game:'',loader:'',topic:'',resolution:'',sort:'downloads',...(filterSets[id]||{})};fillFilterGames();updateContentFilters()};state.query='';q('#workshop-search').value='';void load()}
function configure(){
 const resource=state.category==='resources',shader=state.category==='shaders',extra=isExtra(state.category);const canFilter=state.scope==='catalog'&&catalogKinds.includes(state.category);q('#ws-filter-toggle').hidden=!canFilter;q('#ws-filters').hidden=!canFilter||!state.filtersOpen;q('#ws-filter-toggle').setAttribute('aria-expanded',String(state.filtersOpen));q('#ws-filter-loader').closest('label').hidden=resource||shader||(extra&&state.category!=='plugins');q('#ws-filter-topic').closest('label').hidden=shader;q('#ws-filter-resolution').closest('label').hidden=!resource;list.classList.toggle('ws-resource-grid',(resource||shader||extra||state.category==='modpacks')&&state.scope==='catalog');updateFilterSummary();
 const providerSelect=q('#ws-provider'),providers=workshopProviders(state.category);
 for(const option of providerSelect.options)option.disabled=option.value!=='all'&&!providers.includes(option.value);
 if(state.provider!=='all'&&!providers.includes(state.provider))state.provider=providers.length===1?providers[0]:'all';
 providerSelect.value=state.provider;
 window.SintetUI?.select.refresh(providerSelect);
 q('.ws-toolbar').dataset.provider=state.provider;
 for(const button of document.querySelectorAll('[data-scope]'))button.setAttribute('aria-selected',String(button.dataset.scope===state.scope));
 for(const button of q('#workshop-categories').children)button.setAttribute('aria-selected',String(button.dataset.category===state.category));
 const titles=state.scope==='local'
  ?{mods:'Мои моды',resources:'Мои ресурс-паки',shaders:'Мои шейдеры',themes:'Мои оформления',modpacks:'Мои сборки'}
  :{mods:'Моды',resources:'Ресурс-паки',shaders:'Шейдеры',themes:'Оформления',modpacks:'Сборки'};
 q('#workshop-catalog-title').textContent=titles[state.category]||categories.find(c=>c.id===state.category).title;
 q('#ws-provider').closest('.s-select')?.classList.toggle('hidden',state.scope!=='catalog'||!catalogKinds.includes(state.category));
 q('#ws-open-folder').hidden=state.scope!=='local'||!catalogKinds.includes(state.category)||state.category==='plugins';
 paintBulkSelection();
 q('#ws-build-file-actions').hidden=state.scope!=='local'||state.category!=='modpacks';
 q('#ws-theme-toolbar').hidden=!localThemes();
 q('.ws-sidebar-bottom').hidden=state.scope==='local'&&['modpacks','themes','plugins'].includes(state.category);
 q('#workshop-search').placeholder=categories.find(c=>c.id===state.category).search;
 q('#workshop-clear').hidden=!state.query;updateLocalControls();remember();
}
for(const category of categories){const button=node('button','ws-category');button.type='button';button.dataset.category=category.id;button.setAttribute('role','tab');const glyph=node('span');glyph.innerHTML='<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">'+category.icon+'</svg>';button.append(glyph,node('span','',category.name));button.onclick=()=>switchCategory(category.id);q('#workshop-categories').append(button)}
document.querySelectorAll('[data-scope]').forEach(button=>button.addEventListener('click',()=>{state.scope=button.dataset.scope;void load()}));
function empty(title,description=''){list.replaceChildren();const box=node('div','ws-empty');box.append(node('h3','',title));if(description)box.append(node('p','',description));list.append(box)}

const themeDialog=q('#ws-theme-dialog'),themeDelete=q('#ws-theme-delete'),themeName=q('#ws-theme-name');
const themePortalDialog=q('#ws-theme-portal-dialog'),themePortalStatus=q('#ws-theme-portal-status');
let editingTheme=null,themeBusy=false;
let themePortalEnabled=false;
const themeLibrary=()=>window.SintetAppearance.getLibrary();
const currentTheme=()=>editingTheme===null?null:themeLibrary().slots[editingTheme];

function themePreview(target,slot){
 target.replaceChildren();
 target.style.setProperty('--theme-preview-bg',slot?.settings?.canvasColor||'#262626');
 target.style.setProperty('--theme-preview-accent',slot?.settings?.accent||'#c7c7c7');
 const glyph=node('span','ws-theme-glyph');
 glyph.innerHTML='<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 4a8 8 0 1 0 0 16h1a2 2 0 0 0 1.5-3.3 1 1 0 0 1 .8-1.7H17a3 3 0 0 0 3-3 8 8 0 0 0-8-8Z"/><path d="M8 11h.01m3-3h.01m4 1h.01m2 3h.01"/></svg>';
 target.append(glyph);
 if(slot)window.SintetAppearance.renderThemeIcon(target,slot);
}

const catalogInstalls=new Set();
const catalogViews=new Set();
const themeScreens={play:'Главная',settings:'Настройки',profile:'Профиль'};
const gallery=node('dialog','ws-dialog ws-theme-gallery');
gallery.setAttribute('aria-labelledby','ws-theme-gallery-title');
document.body.append(gallery);
gallery.addEventListener('click',event=>{if(event.target===gallery)gallery.close()});

function catalogPreview(id,screen='play',small=false){
 const frame=node('div','ws-catalog-frame');
 const empty=node('span','ws-catalog-frame-empty',small?'':'Предпросмотр пока недоступен');
 const shot=node('img');
 shot.alt=themeScreens[screen];
 shot.decoding='async';
 if(small)shot.loading='lazy';
 shot.onerror=()=>{shot.hidden=true;empty.hidden=false};
 shot.src='/catalog-theme-preview/'+id+'/'+screen;
 empty.hidden=true;
 frame.append(shot,empty);
 return frame;
}
function catalogActivity(theme){
 const activity=node('div','ws-catalog-activity');
 activity.dataset.themeActivity=theme.id;
 const values=[
  ['views','Просмотры','<path d="M2 12c2.8-4 6.1-6 10-6s7.2 2 10 6c-2.8 4-6.1 6-10 6s-7.2-2-10-6Z"/><circle cx="12" cy="12" r="2.5"/>'],
  ['downloads','Скачивания','<path d="M12 3v12m-5-5 5 5 5-5M4 17v3h16v-3"/>'],
 ];
 const format=new Intl.NumberFormat(document.documentElement.lang);
 for(const [key,label,path] of values){
  const item=node('span');
  item.title=label;
  item.innerHTML='<svg viewBox="0 0 24 24" aria-hidden="true">'+path+'</svg>';
  const value=node('span','',format.format(theme[key]||0));
  value.dataset.count=key;
  const accessible=node('span','ws-catalog-sr',label);
  item.append(accessible,value);
  activity.append(item);
 }
 return activity;
}
function updateCatalogActivity(theme,stats){
 if(!stats)return;
 const format=new Intl.NumberFormat(document.documentElement.lang);
 for(const key of ['views','downloads']){
  if(!Number.isSafeInteger(stats[key])||stats[key]<0)continue;
  theme[key]=Math.max(theme[key]||0,stats[key]);
  for(const element of document.querySelectorAll('[data-theme-activity="'+theme.id+'"] [data-count="'+key+'"]'))element.textContent=format.format(theme[key]);
 }
}
function catalogAuthor(theme,withAvatar=false){
 const author=node('div','ws-catalog-author');
 if(withAvatar){
  const avatar=node('span','ws-theme-author-avatar');
  window.SintetAccount.renderAvatar(avatar,theme.author,theme.authorAvatar);
  author.append(avatar);
 }
 const name=node('strong','',theme.author);
 name.setAttribute('data-no-translate','');
 author.append(node('span','','Автор'),name);
 return author;
}
function catalogThemeIcon(target,theme){
 themePreview(target);
 target.style.setProperty('--theme-preview-accent',theme.accent||'#c7c7c7');
 const icon=node('img','appearance-custom-icon');
 icon.alt='';
 icon.loading='lazy';
 icon.onerror=()=>icon.remove();
 icon.src='/catalog-theme-preview/'+theme.id+'/icon';
 target.append(icon);
}

function themeIsInstalled(theme){
 return themeLibrary().slots.some(slot=>slot.package===theme.id);
}

async function installCatalogTheme(theme){
 if(catalogInstalls.has(theme.id))return;
 catalogInstalls.add(theme.id);
 try{
  updateCatalogActivity(theme,await api.InstallCatalogTheme(theme.id));
  await window.SintetAppearance.refreshLibrary();
 }finally{
  catalogInstalls.delete(theme.id);
  if(catalogThemes()&&state.items.length)renderCatalogThemes();
 }
}

function galleryButton(label,className='',text=label){
 const button=node('button',className,text);
 button.type='button';
 button.setAttribute('aria-label',label);
 return button;
}

function openCatalogGallery(theme){
 delete gallery.dataset.expanded;
 const heading=node('h1','',theme.name);
 heading.id='ws-theme-gallery-title';
 heading.setAttribute('data-no-translate','');
 const caption=node('div');
 caption.append(heading,catalogAuthor(theme,true));
 const icon=node('div','mod-avatar ws-theme-preview');
 catalogThemeIcon(icon,theme);
 const close=galleryButton('Закрыть','account-close','×');
 close.onclick=()=>gallery.close();
 const header=node('header','ws-mod-header');
 header.append(icon,caption);
 const columns=node('div','ws-mod-columns');
 const main=node('section','ws-mod-info ws-theme-detail-main');
 const stage=node('div','ws-theme-gallery-stage');
 const tabs=node('div','ws-theme-gallery-tabs');
 const screens=Object.keys(themeScreens);
 let current=0;
 const previous=galleryButton('Предыдущий снимок','ws-theme-gallery-arrow','‹');
 const next=galleryButton('Следующий снимок','ws-theme-gallery-arrow','›');
 const expand=galleryButton('Развернуть снимок','ws-theme-gallery-expand','⛶');
 const image=node('div','ws-theme-gallery-image');
 const buttons=screens.map((screen,index)=>{
  const button=galleryButton(themeScreens[screen]);
  button.onclick=()=>select(index);
  return button;
 });
 function select(index){
  current=(index+screens.length)%screens.length;
  image.replaceChildren(catalogPreview(theme.id,screens[current]));
  buttons.forEach((button,i)=>button.setAttribute('aria-pressed',String(i===current)));
 }
 previous.onclick=()=>select(current-1);
 next.onclick=()=>select(current+1);
 expand.onclick=()=>{
  const expanded=gallery.toggleAttribute('data-expanded');
  expand.setAttribute('aria-label',expanded?'Свернуть снимок':'Развернуть снимок');
  expand.title=expanded?'Свернуть снимок':'Развернуть снимок';
 };
 expand.title='Развернуть снимок';
 stage.append(image,previous,next,expand);
 tabs.append(...buttons);
 select(0);
 const description=node('p','',theme.description);
 description.setAttribute('data-no-translate','');
 main.append(stage,tabs,node('h2','ws-info-heading ws-theme-about','Об оформлении'),description);
 const aside=node('aside','ws-mod-controls ws-theme-detail-meta');
 const details=node('section','ws-mod-info');
 const properties=node('dl');
 properties.append(node('dt','','Версия Sintet'),node('dd','',theme.launcherVersion||'Не указана'));
 if(theme.formatVersion)properties.append(node('dt','','Формат оформления'),node('dd','','.sldcfg v'+theme.formatVersion));
 details.append(node('h2','ws-info-heading','Информация'),properties,catalogActivity(theme));
 aside.append(details);
 columns.append(main,aside);
 const status=node('div','ws-mod-status');
 status.setAttribute('role','status');
 const footer=node('footer');
 const back=galleryButton('Закрыть');
 back.onclick=()=>gallery.close();
 const add=galleryButton(themeIsInstalled(theme)?'Добавлено':'Добавить в «Моё»','primary');
 add.disabled=themeIsInstalled(theme)||catalogInstalls.has(theme.id);
 add.onclick=async()=>{
  add.disabled=true;
  add.textContent='Добавляем…';
  status.textContent='';
  try{await installCatalogTheme(theme)}
  catch(e){status.textContent=error(e)}
  finally{add.disabled=themeIsInstalled(theme);add.textContent=add.disabled?'Добавлено':'Добавить в «Моё»'}
 };
 footer.append(back,add);
 gallery.onkeydown=event=>{
  if(event.key==='ArrowLeft'||event.key==='ArrowRight'){
   event.preventDefault();
   select(current+(event.key==='ArrowLeft'?-1:1));
  }
 };
 gallery.replaceChildren(close,header,columns,status,footer);
 if(!gallery.open)gallery.showModal();
 if(!catalogViews.has(theme.id)){
  catalogViews.add(theme.id);
  void api.ViewCatalogTheme(theme.id).then(stats=>updateCatalogActivity(theme,stats)).catch(()=>catalogViews.delete(theme.id));
 }
}
function renderCatalogThemes(library=themeLibrary()){
 const installed=new Set(library.slots.map(slot=>slot.package));
 q('#workshop-count').textContent=state.items.length||'';
 if(!state.items.length){empty(state.query.trim()?'Ничего не найдено':'В каталоге пока нет оформлений');return}
 list.replaceChildren(...state.items.map(theme=>{
  const row=node('article','mod-card ws-catalog-theme');
  row.setAttribute('role','listitem');
  const preview=node('button','ws-catalog-preview-trigger');
  preview.type='button';
  preview.setAttribute('aria-label','Открыть предпросмотр');
  preview.append(catalogPreview(theme.id,'play',true));
  preview.onclick=()=>openCatalogGallery(theme);
  const info=node('div','mod-info');
  const heading=node('h2','',theme.name);
  const description=node('p','',theme.description);
  heading.setAttribute('data-no-translate','');
  description.setAttribute('data-no-translate','');
  const headingRow=node('div','ws-catalog-theme-title');
  const themeIcon=node('span','ws-theme-preview');
  catalogThemeIcon(themeIcon,theme);
  headingRow.append(themeIcon,heading);
  info.append(headingRow,catalogAuthor(theme),description);
  const meta=node('div','ws-mod-meta ws-catalog-theme-meta');
  const source=node('strong','ws-source','Sintet');
  source.dataset.provider='sintedmods';
  meta.append(source);
  const version=theme.launcherVersion?'Sintet '+theme.launcherVersion:theme.formatVersion?'.sldcfg v'+theme.formatVersion:'';
  if(version)meta.append(node('span','ws-theme-badge',version));
  meta.append(catalogActivity(theme));
  const saved=installed.has(theme.id), installing=catalogInstalls.has(theme.id);
  const action=node('button','ws-action ws-catalog-theme-action',saved?'Добавлено':installing?'Добавляем…':'Добавить в «Моё»');
  action.type='button';
  action.disabled=saved||installing;
  action.onclick=async()=>{
   if(catalogInstalls.has(theme.id))return;
   action.disabled=true;
   action.textContent='Добавляем…';
   message('');
   try{await installCatalogTheme(theme)}
   catch(e){if(catalogThemes())message(error(e))}
  };
  openCard(row,theme,()=>openCatalogGallery(theme),window.SintetText.translate('Открыть предпросмотр')+' · '+theme.name);
  row.append(preview,info,meta,action);
  return row;
 }));
}

function renderThemes(library=themeLibrary()){
 const query=state.query.trim().toLocaleLowerCase();
 const entries=library.slots.map((slot,index)=>({slot,index})).filter(({slot})=>slot.name);
 const matching=entries.filter(({slot})=>slot.name.toLocaleLowerCase().includes(query));
 q('#workshop-count').textContent=matching.length?(query?window.SintetText.format('%d из %d',matching.length,entries.length):String(entries.length)):'';
 list.replaceChildren(...matching.map(({slot,index})=>{
  const active=library.activeSlot===index+1;
  const row=node('article','mod-card ws-theme-card');
  const preview=node('div','ws-theme-preview');
  preview.setAttribute('aria-hidden','true');
  themePreview(preview,slot);
  const info=node('div','mod-info');
  info.append(node('h2','',slot.name),node('span',active?'ws-theme-badge active':'ws-theme-badge',active?'Активно':'Неактивно'));
  const controls=node('div','ws-theme-card-controls');
  const edit=node('button','ws-action ws-theme-secondary','Управлять');
  edit.type='button';
  edit.onclick=()=>openTheme(index);
  const toggle=node('button','ws-action ws-theme-toggle',active?'Отключить':'Включить');
  toggle.type='button';
  toggle.dataset.active=String(active);
  toggle.onclick=()=>void themeOperation(async()=>{
   await api.SetActiveAppearanceSlot(active?-1:index);
   await window.SintetAppearance.refreshLibrary(true);
   return active?'Оформление отключено':'Применено оформление «'+slot.name+'»';
  });
  edit.disabled=toggle.disabled=themeBusy;
  controls.append(edit,toggle);
  row.append(preview,info,controls);
  selectable(row,String(index),{index,name:slot.name});
  return row;
 }));
 if(!matching.length){
  empty(query?'Ничего не найдено':'Нет сохранённых оформлений',
   query?'Попробуй другое название.':'Сохрани текущий вид лаунчера или импортируй подписанный .sldcfg.');
 }
}

function updateThemeDialog(){
 const slot=currentTheme();
 themePreview(q('#ws-theme-icon'),slot);
 q('#ws-theme-reset-icon').disabled=themeBusy||!slot?.icon;
 q('#ws-theme-export').hidden=!slot;
 q('#ws-theme-publish').hidden=!slot||!themePortalEnabled;
 const noPreview=document.documentElement.dataset.platform==='linux' && !window.sintetLinuxDesktop?.themePublish;
 q('#ws-theme-publish').disabled=themeBusy||!!noPreview;
 q('#ws-theme-publish').title=noPreview?'Для публикации тем нужна доступная графическая сессия Linux. Просмотр и импорт доступны.':'';
 q('#ws-theme-edit').textContent=themeLibrary().activeSlot===editingTheme+1?'В редактор':'Включить и редактировать';
}

window.addEventListener('sintet:linux-desktop',()=>{if(themeDialog.open)updateThemeDialog()});

function openTheme(index=null){
 if(themeBusy)return;
 editingTheme=index;
 const slot=currentTheme();
 q('#ws-theme-title').textContent=slot?'Управление оформлением':'Сохранить текущий вид';
 themeName.value=slot?.name||'';
 q('#ws-theme-tools').hidden=!slot;
 q('#ws-theme-remove').hidden=!slot;
 q('#ws-theme-status').textContent='';
 updateThemeDialog();
 themeDialog.showModal();
 themeName.focus();
}

function setThemeBusy(value){
 themeBusy=value;
 q('#ws-theme-toolbar').querySelectorAll('button').forEach(button=>{button.disabled=value});
 themeDialog.querySelectorAll('button,input').forEach(control=>{control.disabled=value});
 themeDelete.querySelectorAll('button').forEach(button=>{button.disabled=value});
 if(themeDialog.open)updateThemeDialog();
 if(localThemes()&&!q('#workshop').classList.contains('hidden'))renderThemes();
}

async function themeOperation(action){
 if(themeBusy)return;
 setThemeBusy(true);
 message('');
 q('#ws-theme-status').textContent='';
 try{
  const result=await action();
  if(result)window.toast?.(result);
 }catch(e){
  if(themeDialog.open)q('#ws-theme-status').textContent=error(e);
  else message(error(e));
  window.toast?.(error(e));
 }finally{setThemeBusy(false)}
}

q('#ws-theme-add').onclick=()=>openTheme();
q('#ws-theme-import').onclick=()=>void themeOperation(async()=>{
 if(!await api.ImportAppearanceSlot())return;
 await window.SintetAppearance.refreshLibrary();
 return 'Оформление добавлено в библиотеку';
});
q('#ws-theme-export').onclick=()=>void themeOperation(async()=>{
 const slot=currentTheme();
 if(!slot)return;
 if(themeName.value.trim()!==slot.name)throw Error('Сначала сохрани новое название.');
 q('#ws-theme-status').textContent='Подготавливаем файл оформления…';
 const exported=await api.ExportAppearanceSlot(editingTheme);
 await window.SintetAppearance.refreshLibrary();
 q('#ws-theme-status').textContent=exported?'Файл готов. Можно отправить другу.':'';
 return exported?'Оформление экспортировано':'';
});
q('#ws-theme-publish').onclick=()=>void themeOperation(async()=>{
 q('#ws-theme-status').textContent='Готовим три снимка оформления…';
 await api.PublishPortalTheme(editingTheme);
 const local=await api.ThemePortalIsLocal();
 const notice=local?'Оформление и три снимка сохранены в локальном кабинете.':'Оформление и три снимка сохранены на sintet.xyz.';
 q('#ws-theme-status').textContent=notice;
 return notice;
});
q('#ws-theme-portal-close').onclick=()=>themePortalDialog.close();
let themePortalRequest=0;
q('#ws-theme-portal').onclick=async()=>{
 const request=++themePortalRequest;
 const rows=q('#ws-theme-portal-list');
 themePortalStatus.textContent='';
 const finish=showWorkshopLoading(rows,'compact',{count:3});
 themePortalDialog.showModal();
 try{
  const themes=await api.PortalThemes()||[];
  if(!themePortalDialog.open||request!==themePortalRequest)return;
  themePortalStatus.textContent=themes.length?'':'Сохрани оформление в кабинет кнопкой «В кабинет» или загрузи .sldcfg на сайте.';
  rows.replaceChildren(...themes.map(theme=>{
   const row=node('div','ws-theme-portal-row');
   const dot=node('i','');
   if(/^#[a-f0-9]{6}$/i.test(theme.accent))dot.style.backgroundColor=theme.accent;
   const button=node('button','ws-action','Добавить');
   button.type='button';
   const update=()=>{button.disabled=themeLibrary().slots.some(slot=>slot.package===theme.id);button.textContent=button.disabled?'Добавлено':'Добавить'};
   update();
   button.onclick=async()=>{
    button.disabled=true;
    themePortalStatus.textContent='';
    try{
     await api.ImportPortalTheme(theme.id);
     await window.SintetAppearance.refreshLibrary();
     window.toast?.('Оформление добавлено в «Моё»');
    }catch(e){themePortalStatus.textContent=error(e)}
    finally{update()}
   };
   row.append(dot,node('strong','',theme.name),button);
   return row;
  }));
 }catch(e){if(themePortalDialog.open&&request===themePortalRequest)themePortalStatus.textContent=error(e)}
 finally{finish()}
};
q('#ws-theme-close').onclick=()=>themeDialog.close();
themeDialog.addEventListener('cancel',event=>{if(themeBusy)event.preventDefault()});
themeDelete.addEventListener('cancel',event=>{if(themeBusy)event.preventDefault()});
q('#ws-theme-form').onsubmit=event=>{
 event.preventDefault();
 const name=themeName.value.trim();
 if(!name){themeName.focus();return}
 void themeOperation(async()=>{
  if(editingTheme===null)await api.AddCurrentAppearance(name);
  else await api.RenameAppearanceSlot(editingTheme,name);
  await window.SintetAppearance.refreshLibrary();
  themeDialog.close();
  return 'Оформление сохранено';
 });
};
q('#ws-theme-change-icon').onclick=()=>void themeOperation(async()=>{
 if(!await api.ChooseAppearanceIcon(editingTheme))return;
 await window.SintetAppearance.refreshLibrary();
 return 'Иконка обновлена';
});
q('#ws-theme-reset-icon').onclick=()=>void themeOperation(async()=>{
 await api.ClearAppearanceIcon(editingTheme);
 await window.SintetAppearance.refreshLibrary();
 return 'Иконка удалена';
});
q('#ws-theme-edit').onclick=()=>void themeOperation(async()=>{
 if(themeLibrary().activeSlot!==editingTheme+1){
  await api.SetActiveAppearanceSlot(editingTheme);
  await window.SintetAppearance.refreshLibrary(true);
 }
 themeDialog.close();
 q('#settings-nav').click();
 q('#settings-tab-appearance').click();
});
q('#ws-theme-remove').onclick=()=>{
 const slot=currentTheme();
 if(!slot)return;
 q('#ws-theme-delete-summary').textContent='«'+slot.name+'» исчезнет из мастерской и настроек.';
 themeDelete.showModal();
};
q('#ws-theme-delete-cancel').onclick=()=>themeDelete.close();
q('#ws-theme-delete-confirm').onclick=()=>void themeOperation(async()=>{
 try{
  const wasActive=themeLibrary().activeSlot===editingTheme+1;
  await api.ClearAppearanceSlot(editingTheme);
  await window.SintetAppearance.refreshLibrary(wasActive);
  themeDialog.close();
  return 'Оформление удалено';
 }finally{themeDelete.close()}
});
window.addEventListener('sintet:appearance-library',event=>{
 if(q('#workshop').classList.contains('hidden'))return;
 if(localThemes())renderThemes(event.detail);
 if(catalogThemes()&&state.items.length)renderCatalogThemes(event.detail);
});
function openCard(row,item,open,label='Открыть '+item.name){
 row.classList.add('ws-mod-link');
 row.tabIndex=0;
 row.setAttribute('aria-label',label);
 row.onclick=event=>{if(!event.target.closest('button,a,input,select'))open()};
 row.onkeydown=event=>{
  if(event.target===row&&['Enter',' '].includes(event.key)){event.preventDefault();open()}
 };
}
function updateLocalControls(){
 const context=localContext();
 const myMods=state.scope==='local'&&state.category==='mods';
 q('#ws-my-mod-actions').hidden=!myMods;
 const modsBusy=!context||!!context.readOnly||localBusy||bulkBusy;
 q('#ws-my-mod-update').disabled=modsBusy||!state.items.length;
 q('#ws-my-mod-disable').disabled=modsBusy||!state.items.some(item=>item.enabled&&!item.readOnly);
 localDropzone.hidden=!context||!!context.readOnly;
 q('#workshop').toggleAttribute('data-local-drop',!!context&&!context.readOnly&&!localBusy&&!bulkBusy);
 q('#ws-local-add').disabled=localBusy||bulkBusy;
 for(const button of list.querySelectorAll('[data-local-change]'))button.disabled=localBusy||bulkBusy||!!context?.readOnly||button.hasAttribute('data-read-only');
 if(!context)return;
 const pack=isZipPack(context.kind),shader=context.kind==='shaders';
 q('#ws-local-drop-title').textContent=shader?'Перетащи шейдеры ZIP':pack?'Перетащи ресурс-паки ZIP':'Перетащи моды JAR';
 q('#ws-local-drop-hint').textContent=window.SintetText.format('Добавим в сборку «%s»',context.label);
 q('#ws-local-add').textContent=shader?'Добавить шейдеры':pack?'Добавить ресурс-паки':'Добавить моды';
}
async function changeLocalFiles(context,change){
 if(localBusy||bulkBusy)return false;
 localBusy=true;updateLocalControls();
 try{
  const result=await change();
  if(result&&sameContext(context))await load();
  return result;
 }finally{localBusy=false;updateLocalControls()}
}
async function importLocalFiles(context,paths){
 try{
  const count=await changeLocalFiles(context,()=>paths?api.AddLocalWorkshopFiles(context.target,context.kind,paths):api.PickLocalWorkshopFiles(context.target,context.kind));
  if(count)window.toast?.('Добавлено файлов: '+count);
 }catch(e){if(sameContext(context))message(error(e));else window.toast?.(error(e))}
}
function localDescription(item){
 return (item.description||'').replace(/§x(?:§[0-9a-f]){6}|§[0-9a-fk-or]/gi,'').trim();
}
function compatibilityWarningText(warning){
 const detail=warning.detail||'';
 switch(warning.code){
  case 'mod-game':return window.SintetText.format('Мод может не подходить для Minecraft %s',detail);
  case 'mod-loader':return window.SintetText.format('Мод рассчитан на %s, сборка использует %s',names[detail.toLowerCase()]||detail,names[warning.extra]||warning.extra);
  case 'dependency-missing':return window.SintetText.format('Нужно установить зависимость: %s',detail);
  case 'dependency-version':return window.SintetText.format('Нужна другая версия зависимости: %s',detail);
  case 'shader-loader':return window.SintetText.format('Для шейдеров нужен Iris (Fabric/Quilt) или Oculus (Forge/NeoForge)');
  case 'resource-version':{const [game,format]=String(warning.extra||'').split('|');return window.SintetText.format('Формат пака %s может не подойти: для Minecraft %s нужен формат %s',detail,game,format)}
  case 'invalid-shader':return window.SintetText.format('В ZIP не найдены файлы шейдеров');
  case 'invalid-resource':return window.SintetText.format('Не удалось прочитать совместимость ресурс-пака');
  default:return window.SintetText.format('Не удалось проверить совместимость архива');
 }
}
function compatibilityWarning(warning){
 const row=node('div','ws-compat-warning');
 row.innerHTML='<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3.5 22 20.5H2L12 3.5Z"/><path d="M12 9v5m0 3h.01"/></svg>';
 row.append(node('span','',compatibilityWarningText(warning)));
 return row;
}
function compatibilityWarnings(item){return (item.warnings||[]).map(compatibilityWarning)}
q('#ws-local-add').onclick=()=>{const context=localContext();if(api&&context)void importLocalFiles(context)};
function showLocalDetails(context,item){
 const pack=isZipPack(context.kind),shader=context.kind==='shaders';
 detailsFile={context,item};
 image(q('#ws-local-icon'),item.name,item.icon);
 q('#ws-local-title').textContent=item.name;
 q('#ws-local-subtitle').textContent=(shader?'Шейдер':pack?'Ресурс-пак':'Мод')+' · '+context.label;
 const description=localDescription(item);
 q('#ws-local-about').hidden=!description;
 q('#ws-local-description').textContent=description;
 const warnings=q('#ws-local-warnings'),warningRows=compatibilityWarnings(item);
 warnings.replaceChildren();
 if(warningRows.length){warnings.append(node('h2','',window.SintetText.format('Совместимость')), ...warningRows);warnings.hidden=false}else warnings.hidden=true;
 const stateBadge=q('#ws-local-state');
 stateBadge.textContent=item.shared&&!item.approved?'Ждёт решения лидера':pack?(item.enabled?'Доступен в Minecraft':'Скрыт в Minecraft'):(item.enabled?'Включён':'Выключен');
 stateBadge.dataset.enabled=String(item.enabled);
 const values=[
  ['Файл',item.filename],['Размер',size(item.size)],['Версия',item.version],['Загрузчик',item.loader],
  ['ID мода',item.modID],['Авторы',item.authors],['Формат ресурс-пака',item.packFormat],
  ['Источник',names[item.provider]||item.provider],['Доступ',item.readOnly],
 ];
 q('#ws-local-info').replaceChildren(...values.filter(([,value])=>value).map(([label,value])=>{
  const row=node('div','ws-local-property');
  row.append(node('dt','',label),node('dd','',value));
  return row;
 }));
 q('.ws-local-body').scrollTop=0;
 const shaderOptions=q('#ws-local-shader-options');
 shaderOptions.hidden=!shader;
 shaderOptions.disabled=!!(context.readOnly||item.readOnly);
 q('#ws-local-detail-delete').disabled=!!(context.readOnly||item.readOnly);
 localDetails.showModal();
}
function confirmLocalDelete(context,item){
 if(localBusy)return;
 deleteFile={context,item};
 q('#ws-local-delete-file').textContent=item.filename+' · '+context.label;
 q('#ws-local-delete-error').textContent='';
 localDelete.showModal();
}
q('#ws-local-shader-options').onclick=()=>{
 if(detailsFile && !localBusy && !bulkBusy) void openShaderOptions(api,detailsFile.context,detailsFile.item);
};
q('#ws-local-close').onclick=()=>localDetails.close();
q('#ws-local-detail-delete').onclick=()=>{if(detailsFile)confirmLocalDelete(detailsFile.context,detailsFile.item)};
q('#ws-local-delete-cancel').onclick=()=>localDelete.close();
localDelete.addEventListener('cancel',event=>{if(localBusy)event.preventDefault()});
q('#ws-local-delete-confirm').onclick=async()=>{
 if(!deleteFile||localBusy)return;
 const {context,item}=deleteFile;
 const button=q('#ws-local-delete-confirm'),cancel=q('#ws-local-delete-cancel');
 button.disabled=true;cancel.disabled=true;
 try{
  const changed=await changeLocalFiles(context,async()=>{await api.RemoveLocalWorkshopFile(context.target,context.kind,item.filename);return true});
  if(changed){
   localDelete.close();
   if(localDetails.open&&detailsFile?.item.filename===item.filename)localDetails.close();
   window.toast?.('Файл удалён из сборки');
  }
 }catch(e){q('#ws-local-delete-error').textContent=error(e)}
 finally{button.disabled=false;cancel.disabled=false}
};
function localCard(item){
 const context=localContext(),pack=isZipPack(context.kind);
 const row=node('article','mod-card ws-local-card');
 row.setAttribute('role','listitem');
 openCard(row,item,()=>showLocalDetails(context,item));
 const avatar=node('div','mod-avatar');
 image(avatar,item.name,item.icon);
 const body=node('div','mod-info');
 body.append(node('h2','',item.name),node('p','',localDescription(item)||item.filename),...compatibilityWarnings(item));
 const meta=node('div','ws-mod-meta');
 const source=node('strong','ws-source',names[item.provider]||item.provider||(item.shared?'Общая сборка':'Локальный файл'));
 source.dataset.provider=item.provider||'';
 meta.append(source,node('span','',[item.version,item.loader,item.packFormat&&'Формат '+item.packFormat].filter(Boolean).join(' · ')||size(item.size)));
 if(item.shared&&!item.approved)meta.append(node('span','ws-local-pending','Ждёт решения лидера'));
 const actions=node('div','ws-local-actions');
 const toggle=node('button','ws-action',pack?(item.enabled?'Доступен':'Скрыт'):(item.enabled?'Включён':'Выключен'));
 toggle.type='button';
 toggle.dataset.localChange='';
 toggle.setAttribute('role','switch');
 toggle.setAttribute('aria-checked',String(item.enabled));
 toggle.setAttribute('aria-label',(pack?(item.enabled?'Скрыть ':'Вернуть '):(item.enabled?'Отключить ':'Включить '))+item.name);
 if(pack)toggle.title='Управляет доступностью пака в меню игры';
 toggle.onclick=async()=>{
  try{await changeLocalFiles(context,async()=>{await api.ToggleLocalWorkshopFile(context.target,context.kind,item.filename,!item.enabled);return true})}
  catch(e){if(sameContext(context))message(error(e))}
 };
 const remove=node('button','ws-local-remove');
 remove.type='button';
 remove.dataset.localChange='';
 remove.title='Удалить из сборки';
 remove.setAttribute('aria-label','Удалить '+item.name);
 remove.innerHTML='<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 7h16M10 11v6m4-6v6M6 7l1 13h10l1-13M9 7V4h6v3"/></svg>';
 remove.onclick=()=>confirmLocalDelete(context,item);
 if(item.readOnly||context.readOnly)for(const control of [toggle,remove])control.setAttribute('data-read-only','');
 if(context.kind==='shaders'){
  const configure=node('button','ws-action ws-shader-configure','Настроить');
  configure.type='button';
  configure.dataset.localChange='';
  configure.setAttribute('aria-label','Настроить шейдер');
  if(item.readOnly||context.readOnly)configure.setAttribute('data-read-only','');
  configure.onclick=()=>{if(api&&!localBusy&&!bulkBusy)void openShaderOptions(api,context,item)};
  actions.append(configure);
 }
 actions.append(toggle,remove);
 row.append(avatar,body,meta,actions);
 if(!item.readOnly&&!context.readOnly)selectable(row,item.filename,item);
 return row;
}
function card(item){
 if(isZipPack(item.kind)||isExtra(item.kind)||item.kind==='modpacks')return resourceCard(item);
 const row=node('article','mod-card');row.setAttribute('role','listitem');const avatar=node('div','mod-avatar');image(avatar,item.name,item.icon);
 const body=node('div','mod-info');body.append(node('h2','',item.name),catalogDescription(item.description||'',item.filename||''));
 const meta=node('div','ws-mod-meta');
 const games=item.games||[];meta.append(catalogSourceBadges(item),node('span','',versionRange(games)),node('span','ws-loaders',(item.loaders||[]).map(v=>names[v]||v).join(' · ')),downloadBadge(item));meta.title=games.join(', ');
 const action=node('button','ws-action','Установить');action.type='button';action.onclick=()=>openMod(item);
 openCard(row,item,()=>openMod(item));
 row.append(avatar,body,meta,action);return row;
}
function resourceCard(item){
 const row=node('article','ws-resource-card ws-mod-link');row.setAttribute('role','listitem');row.tabIndex=0;row.setAttribute('aria-label','Открыть '+item.name);
 const cover=node('div','ws-resource-cover');image(cover,item.name,item.preview||item.icon);const img=cover.querySelector('img');if(img)img.loading='lazy';if(!item.preview||item.preview===item.icon)cover.classList.add('ws-cover-logo');
 if(item.preview&&item.preview!==item.icon&&item.icon){
  const logo=node('span','ws-cover-corner-logo');image(logo,item.name,item.icon);
  const icon=logo.querySelector('img');
  if(icon){logo.replaceChildren(icon);icon.loading='lazy';icon.onerror=()=>logo.remove();cover.append(logo)}
 }
 cover.append(catalogSourceBadges(item));const resolution=item.kind==='modpacks'?(item.loaders||[]).map(l=>names[l]||l).join(' · '):resourceResolution(item.tags);if(resolution)cover.append(node('span','ws-pack-resolution',resolution));
 const body=node('div','ws-resource-body');body.append(node('h2','',item.name),node('span','ws-pack-author',item.author||names[item.provider]),catalogDescription(item.description||''));body.append(downloadBadge(item));const footer=node('div','ws-resource-footer');footer.append(node('span','',versionRange(item.games)));const install=node('button','ws-action','Установить');install.type='button';install.onclick=()=>openMod(item);footer.append(install);body.append(footer);row.append(cover,body);row.onclick=event=>{if(!event.target.closest('button'))void openMod(item)};row.onkeydown=event=>{if(event.target===row&&['Enter',' '].includes(event.key)){event.preventDefault();void openMod(item)}};return row;
}
function render(){
 const local=localContent(),query=state.query.toLocaleLowerCase();
 const items=local?state.items.filter(item=>[item.name,item.description,item.filename,item.authors,item.modID].join(' ').toLocaleLowerCase().includes(query)):state.items;
 list.replaceChildren(...items.map(local?localCard:card));
 if(!items.length)empty(state.query?'Ничего не найдено':'Здесь пока пусто',local?'Перетащи файлы в область выше или нажми «Добавить».':'Попробуй другой запрос.');
 q('#workshop-count').textContent=items.length?(local||state.provider==='all'?String(items.length):window.SintetText.format('%d из %d',items.length,state.total)):'';
 updateLocalControls();
}
async function workshopTargets(kind){
 return (kind==='mods'&&api.ModWorkshopTargets?await api.ModWorkshopTargets():await api.WorkshopTargets())||[];
}
async function refreshTargets(kind=state.category){
 const request=++targetRequest;
 const targets=await workshopTargets(kind);
 if(request!==targetRequest)return;
 state.targets=targets;
 if(kind==='mods'&&modTarget&&targets.some(t=>t.id===modTarget))state.target=modTarget;
 if(!targets.some(t=>t.id===state.target))state.target=targets.find(t=>t.id===selectedProfile())?.id||targets[0]?.id||'';
 if(kind==='mods')modTarget=state.target;
 options(q('#ws-target'),targets.map(targetOption),state.target);
 paintBulkSelection();
 remember();
}
async function load(more=false){
 if(!api)return;
 const request=++state.request;
 const moreButton=q('#ws-more');
 moreButton.hidden=true;
 moreButton.textContent='Показать ещё';
 if(!more){
  state.offset=0;
  state.items=[];
  state.sourceResults={};
  q('#workshop-count').textContent='';
  q('.ws-main').scrollTop=0;
 }
 configure();
 const kind=list.classList.contains('ws-resource-grid')?'tile':
  state.category==='themes'?'theme':state.category==='modpacks'?'build':'mod';
 message('');
 const finish=showWorkshopLoading(list,kind,{append:more});
 try{
  if(state.scope==='catalog'){
   if(window.SintetNetwork.offline){message('');q('#workshop-count').textContent='';empty(window.SintetNetwork.message,'Каталог загрузится, когда соединение восстановится.');return}
   if(catalogThemes()){
    await window.SintetAppearance.ready;
    const result=await api.CatalogThemes(more?state.offset:0,state.query.slice(0,120));
    if(request!==state.request)return;
    const themes=result.themes||[];
    state.items=more?state.items.concat(themes.filter(theme=>!state.items.some(item=>item.id===theme.id))):themes;
    state.offset=result.nextOffset;
    renderCatalogThemes();
    q('#ws-more').hidden=!result.more;
    message('');
    return;
   }
   const filters={...state.filters,kind:state.category,loader:isZipPack(state.category)?'':state.filters.loader};
   if(state.category!=='resources')filters.resolution='';
   if(state.category==='worlds'||state.category==='datapacks')filters.loader='';
   if(state.provider==='all'){
    const result=await searchWorkshopSources((...args)=>api.SearchModsFiltered(...args),state.category,state.query,filters,state.sourceResults);
    if(request!==state.request)return;
    state.sourceResults=result.sources;
    state.items=mergeWorkshopResults(result.sources,filters.sort,more?state.items:[]);
    render();
    q('#ws-more').hidden=!result.more;
    q('#ws-more').textContent=result.failed.length&&!Object.values(result.sources).some(page=>page.next)?'Повторить':'Показать ещё';
    message(result.failed.length?window.SintetText.format('Недоступные источники: %s',result.failed.map(provider=>names[provider]).join(', ')):'');
    return;
   }
   const result=await api.SearchModsFiltered(state.provider,state.query,more?state.offset:0,filters);
   if(request!==state.request)return;
   state.items=more?state.items.concat(result.items||[]):result.items||[];
   state.total=result.total;
   state.offset=result.nextOffset??state.items.length;
   render();
   q('#ws-more').hidden=!result.next;
   message('');
  }else{
   if(localThemes()){
    await window.SintetAppearance.ready;
    themePortalEnabled=await api.ThemePortalAvailable();
    if(api.LinuxDesktopCapabilities)window.sintetLinuxDesktop=await api.LinuxDesktopCapabilities();
    if(request!==state.request)return;
    q('#ws-theme-portal').hidden=!themePortalEnabled;
    renderThemes();
    message('');
    return;
   }
   await refreshTargets();if(request!==state.request)return;updateLocalControls();
   if(state.category==='modpacks'){await refreshBuildList(request);if(request===state.request)message('');return}
   if(state.category==='plugins'){
    empty('Плагины на сервере','Установленные JAR находятся в папке plugins выбранного сервера. Скачать новые можно в каталоге.');
    message('');
    return;
   }
   if(!state.target){empty('Сначала установи Minecraft','После установки здесь появятся файлы выбранной сборки.');message('');return}
   if(state.category==='worlds'||state.category==='datapacks'){
    await renderLocalWorldContent(request);
    return;
   }
   const records=await api.LocalWorkshop(state.target,state.category);if(request!==state.request)return;state.items=records||[];render();message(localContext()?.readOnly||'');
  }
 }catch(e){if(request===state.request){message(error(e));if(more)moreButton.hidden=false;else if(!catalogThemes())empty('Не удалось загрузить содержимое','Можно сменить источник или повторить поиск.')}}
 finally{finish()}
}
async function renderLocalWorldContent(request){
 const worlds=state.category==='worlds';
 const rows=worlds
  ?(await api.WorkshopWorldDetails(state.target))||[]
  :(await api.WorkshopLocalDataPacks(state.target))||[];
 if(request!==state.request)return;
 const target=state.target, query=state.query.toLowerCase();
 const visible=rows.filter(row=>[row.name,row.folder,...(row.packs||[]).map(pack=>pack.name)].some(value=>value.toLowerCase().includes(query)));
 q('#workshop-count').textContent=visible.length?String(visible.length):'';
 list.replaceChildren(...visible.map(world=>{
  const row=node('article','ws-build-card');
  row.setAttribute('role','listitem');
  const body=node('div','ws-build-card-info');
  const heading=node('h3','',world.name);heading.dataset.noTranslate='';
  body.append(heading);
  if(!worlds){
   const summary=node('p','',world.packs.map(pack=>pack.name).join(' · '));
   summary.dataset.noTranslate='';body.append(summary);
  }
  else if(world.name!==world.folder){
   const folder=node('p','',world.folder);folder.dataset.noTranslate='';body.append(folder);
  }
  const icon=node('div','ws-build-icon');icon.setAttribute('aria-hidden','true');
  const categoryIcon=categories.find(category=>category.id===(worlds?'worlds':'datapacks')).icon;
  icon.innerHTML=`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">${categoryIcon}</svg>`;
  const actions=node('div','ws-build-card-actions');
  const manage=node('button','ws-build-secondary','Управлять');manage.type='button';
  manage.onclick=()=>openWorkshopWorld(target,world,!worlds);
  actions.append(manage);row.append(icon,body,actions);
  return row;
 }));
 if(!visible.length){
  if(state.query)empty('Ничего не найдено',worlds?'Попробуй поискать по названию мира.':'Попробуй поискать по названию мира или дата-пака.');
  else if(worlds)empty('Здесь пока нет миров','Создай мир в игре или скачай карту из каталога.');
  else empty('Дата-паков нет','Выбери мир при установке дата-пака из каталога.');
 }
 message('');
}
const worldDialog=q('#ws-world-dialog');
const worldForm=worldDialog.querySelector('form');
const worldName=worldForm.elements.worldName, worldDifficulty=worldForm.elements.difficulty;
const worldCommands=worldForm.elements.commands;
const worldConfirm=worldDialog.querySelector('[data-world-confirm]');
const worldFileActions=worldDialog.querySelector('[data-world-file-actions]');
const worldConfirmActions=worldDialog.querySelector('[data-world-confirm-actions]');
const worldError=worldDialog.querySelector('[data-world-error]');
const worldSave=worldDialog.querySelector('[data-world-save]');
const worldTabs=[...worldForm.querySelectorAll('[data-world-tab]')];
const worldPanels=[...worldForm.querySelectorAll('[data-world-panel]')];
const packList=worldDialog.querySelector('[data-world-pack-list]');
const packModes=[{value:'auto',label:'Автоматически'},{value:'enabled',label:'Включён'},{value:'disabled',label:'Выключен'}];
let editingWorld=null,worldBusy=false;
function showWorldError(error=''){
 worldError.textContent=error?String(error?.message||error).replace(/^Error:\s*/,''):'';
}
function selectWorldTab(tab){
 for(const button of worldTabs){
  const selected=button.dataset.worldTab===tab;
  button.setAttribute('aria-selected',String(selected));
  button.tabIndex=selected?0:-1;
 }
 for(const panel of worldPanels){
  panel.hidden=panel.dataset.worldPanel!==tab;
  if(!panel.hidden)panel.scrollTop=0;
 }
}
for(const tab of worldTabs)tab.onclick=()=>selectWorldTab(tab.dataset.worldTab);
worldForm.querySelector('.ws-build-tabs').onkeydown=event=>{
 const visible=worldTabs.filter(button=>!button.hidden);
 const current=visible.indexOf(event.target);
 if(current<0)return;
 const last=visible.length-1;
 const next={ArrowUp:current===0?last:current-1,ArrowDown:current===last?0:current+1,Home:0,End:last}[event.key];
 if(next===undefined)return;
 event.preventDefault();
 selectWorldTab(visible[next].dataset.worldTab);
 visible[next].focus();
};
function confirmWorldDeletion(confirm){
 worldFileActions.hidden=confirm;
 worldConfirm.hidden=worldConfirmActions.hidden=!confirm;
 showWorldError();
 if(confirm)worldConfirmActions.querySelector('[data-world-cancel-delete]').focus();
 else worldForm.querySelector('[data-world-delete]').focus();
}
function packChanges(){
 return [...packList.querySelectorAll('select')]
  .filter(select=>select.value!==select.dataset.initialMode)
  .map(select=>({name:select.name,mode:select.value}));
}
function openWorkshopWorld(target,world,packsOnly){
 if(worldBusy)return;
 editingWorld={target,world,packsOnly};
 worldDialog.querySelector('#ws-world-title').textContent=packsOnly?'Настройки дата-паков':'Настройки мира';
 worldDialog.querySelector('[data-world-folder]').textContent=world.name;
 const icon=categories.find(category=>category.id===(packsOnly?'datapacks':'worlds')).icon;
 worldDialog.querySelector('[data-world-icon]').innerHTML=`<svg viewBox="0 0 24 24">${icon}</svg>`;
 worldTabs.find(button=>button.dataset.worldTab==='general').hidden=packsOnly;
 worldTabs.find(button=>button.dataset.worldTab==='packs').hidden=!packsOnly;
 worldDialog.querySelector('[data-world-delete]').hidden=packsOnly;
 worldName.value=world.name;worldName.disabled=!world.editable;
 worldDifficulty.value=String(world.difficulty);
 worldDifficulty.disabled=!world.editable||world.difficulty<0;
 worldDialog.querySelector('[data-world-difficulty]').hidden=worldDifficulty.disabled;
 worldCommands.checked=world.commands===1;
 worldCommands.disabled=!world.editable||world.commands<0;
 worldDialog.querySelector('[data-world-commands]').hidden=worldCommands.disabled;
 worldDialog.querySelector('[data-world-unreadable]').hidden=world.editable;
 worldDialog.querySelector('[data-world-packs-unreadable]').hidden=world.editable;
 packList.replaceChildren(...(world.packs||[]).map(pack=>{
  const row=node('div','ws-build-mod ws-world-pack');
  const info=node('div','ws-build-mod-info');
  const label=node('strong','',pack.name);label.dataset.noTranslate='';
  info.append(label);row.append(info);
  if(world.editable){
   const select=node('select');select.name=pack.name;select.setAttribute('aria-label',pack.name);
   select.dataset.initialMode=pack.mode;
   options(select,packModes,pack.mode);
   select.onchange=()=>{worldSave.disabled=!packChanges().length};
   row.append(select);
  }
  return row;
 }));
 worldSave.disabled=packsOnly||!world.editable;
 worldFileActions.hidden=false;
 worldConfirm.hidden=worldConfirmActions.hidden=true;showWorldError();
 selectWorldTab(packsOnly?'packs':'general');
 window.SintetUI?.select.refresh(worldDifficulty);
 worldDialog.showModal();
}
async function worldAction(action){
 if(!editingWorld||worldBusy)return;
 const row=editingWorld;
 worldBusy=true;worldDialog.classList.add('is-working');showWorldError();
 const controls=[...worldDialog.querySelectorAll('button,input,select')].filter(item=>!item.disabled);
 controls.forEach(item=>item.disabled=true);
 try{await action(row)}catch(error){showWorldError(error)}
 finally{controls.forEach(item=>item.disabled=false);worldBusy=false;worldDialog.classList.remove('is-working')}
}
worldDialog.addEventListener('cancel',event=>{if(worldBusy)event.preventDefault()});
worldDialog.querySelector('[data-world-close]').onclick=()=>{if(!worldBusy)worldDialog.close()};
worldDialog.querySelector('[data-world-dismiss]').onclick=()=>{if(!worldBusy)worldDialog.close()};
worldDialog.querySelector('[data-world-open-folder]').onclick=()=>worldAction(({target,world,packsOnly})=>packsOnly
 ?api.OpenWorkshopDataPacksFolder(target,world.folder):api.OpenWorkshopWorldFolder(target,world.folder));
worldDialog.querySelector('[data-world-delete]').onclick=()=>confirmWorldDeletion(true);
worldDialog.querySelector('[data-world-cancel-delete]').onclick=()=>confirmWorldDeletion(false);
worldForm.onsubmit=event=>{
 event.preventDefault();
 if(!editingWorld?.world.editable||worldBusy)return;
 if(editingWorld.packsOnly){
  const changes=packChanges();
  if(!changes.length)return;
  void worldAction(async ({target,world})=>{
   await api.EditWorkshopWorldDataPacks(target,world.folder,changes);
   worldDialog.close();toast('Настройки дата-паков сохранены');void load();
  });
  return;
 }
 if(!worldName.value.trim()){
  selectWorldTab('general');showWorldError('Введи название мира');worldName.focus();return;
 }
 const difficulty=worldDifficulty.disabled?-1:Number(worldDifficulty.value);
 const commands=worldCommands.disabled?-1:Number(worldCommands.checked);
 void worldAction(async ({target,world})=>{
  await api.EditWorkshopWorld(target,world.folder,worldName.value,difficulty===world.difficulty?-1:difficulty,commands===world.commands?-1:commands);
  worldDialog.close();toast('Настройки мира сохранены');void load();
 });
};
worldDialog.querySelector('[data-world-confirm-delete]').onclick=()=>worldAction(async ({target,world})=>{
 const undo=await api.TrashWorkshopWorld(target,world.folder);
 worldDialog.close();
 toast('Мир удалён',{label:'Вернуть',run:async()=>{
  try{await api.RestoreWorkshopWorld(target,undo);toast('Мир восстановлен');void load()}
  catch(error){toast(String(error))}
 }});
 void load();
});
function buildCard(build,shared){
 const row=node('article','ws-build-card');row.setAttribute('role','listitem');
 const icon=node('div','ws-build-icon');window.SintetBuildIcon.render(icon,build.icon||'grass');
 const body=node('div','ws-build-card-info');body.append(node('h3','',build.name),node('p','',`${build.game} · ${names[build.loader]||build.loader}${build.loaderVersion?' · '+build.loaderVersion:''}`));
 const badge=node('span','ws-build-state',build.installing?'Устанавливается':build.installed?'Готова':'Не установлена');badge.dataset.state=build.installing?'busy':build.installed?'ready':'pending';
 const actions=node('div','ws-build-card-actions');
 if(build.installing){const progress=node('span','ws-build-progress','Подготовка файлов…');actions.append(progress)}
 else if(build.installed){
  if(!shared&&canShareBuild(build)){
   const share=node('button','ws-action ws-share-build','Поделиться');
   share.type='button';
   share.onclick=()=>openBuild(build,null,'access');
   actions.append(share);
  }
  const manage=node('button','ws-action','Настроить');manage.type='button';manage.onclick=()=>openBuild(build,shared);actions.append(manage)
 }
 else{const retry=node('button','ws-action','Установить');retry.type='button';retry.onclick=async()=>{retry.disabled=true;try{await api.InstallWorkshopBuild(build.id);window.toast?.('Установка сборки началась');setTimeout(()=>load(),500)}catch(e){message(error(e));retry.disabled=false}};actions.append(retry)}
 if(shared){
  const tag=node('span','ws-build-state',shared.access_open?'Общая':'Доступ закрыт');
  tag.dataset.state=shared.access_open?'ready':'';
  row.append(icon,body,tag,actions);
 }else row.append(icon,body,badge,actions);
 if(!build.installing)selectable(row,shared?'shared:'+shared.id:build.id,{...build,shared});
 if(build.installed){row.tabIndex=0;row.setAttribute('aria-label',window.SintetText.format('Управлять сборкой %s',build.name));row.onclick=event=>{if(!event.target.closest('button'))void openBuild(build,shared)};row.onkeydown=event=>{if(event.target===row&&['Enter',' '].includes(event.key)){event.preventDefault();void openBuild(build,shared)}}}return row;
}

let buildListRead=0, buildListRendered=0, buildListRows=new Map(), emptyBuildRow, emptyBuildTitle='';
function renderBuildRows(local,shared){
 const next=new Map();
 function add(key,value,create){
  const signature=JSON.stringify(value);
  const cached=buildListRows.get(key);
  next.set(key,cached?.signature===signature?cached:{signature,row:create()});
 }
 for(const build of shared.items){
  const key='shared:'+build.id;
  add(key,build,()=>{
   const row=sharedBuildCard(build);
   selectable(row,key,{id:build.id,name:build.name,shared:build});
   return row;
  });
 }
 for(const build of local){
  const linked=shared.linked.get(build.id);
  add(linked?'shared:'+linked.id:build.id,[build,linked,canShareBuild(build)],()=>buildCard(build,linked));
 }
 buildListRows=next;
 if(!next.size){
  const title=state.query?'Сборки не найдены':'Создай первую сборку';
  if(emptyBuildTitle!==title||emptyBuildRow!==list.firstElementChild){
   empty(title,'Отдельная папка для каждой сборки, а моды можно включать и выключать в один клик.');
   emptyBuildTitle=title;
   emptyBuildRow=list.firstElementChild;
  }
  return;
 }
 emptyBuildRow=null;
 const rows=[...next.values()].map(entry=>entry.row);
 const keep=new Set(rows);
 for(const row of [...list.children])if(!keep.has(row))row.remove();
 let cursor=list.firstElementChild;
 for(const row of rows){
  if(row!==cursor)list.insertBefore(row,cursor);
  cursor=row.nextElementSibling;
 }
}

async function refreshBuildList(request){
 if(request===undefined&&workshopLoading(list))return;
 request??=state.request;
 const read=++buildListRead;
 const builds=await api.WorkshopBuilds()||[];
 if(request!==state.request||read<buildListRendered)return;
 buildListRendered=read;
 if(activeBuild&&manageBuildDialog.open){
  const latest=builds.find(build=>build.id===activeBuild.id);
  if(latest&&(!!latest.installing!==!!activeBuild.installing||!!latest.installed!==!!activeBuild.installed)){
   const busy=!!latest.installing;
   q('#ws-build-sintedot').hidden=!activeSintedotBuild&&(busy||!latest.installed);
   q('#ws-build-save').disabled=busy;
   q('#ws-build-duplicate').disabled=busy||!latest.installed;
   q('#ws-build-optimization-card').hidden=!activeSintedotBuild&&(busy||!latest.installed);
   q('#ws-build-optimize').disabled=!activeSintedotBuild&&(busy||!latest.installed);
   q('#ws-build-export-pack').disabled=exportingPack||busy||!latest.installed;
   q('#ws-build-delete').disabled=busy;
   q('#ws-build-apply-variant').disabled=busy;
   for(const control of q('#ws-build-mods').querySelectorAll('.ws-build-toggle'))control.disabled=busy;
  }
  if(latest)activeBuild={...activeBuild,...latest};
 }
 const shared=sharedBuildList(state.query,builds,()=>{
  if(!q('#workshop').classList.contains('hidden')&&state.scope==='local'&&state.category==='modpacks'){
   return refreshBuildList().catch(e=>message(error(e)));
  }
 });
 if(request!==state.request)return;
 const filtered=builds.filter(build=>`${build.name} ${build.game} ${names[build.loader]||build.loader} ${build.loaderVersion}`.toLocaleLowerCase().includes(state.query.toLocaleLowerCase()));
 renderBuildRows(filtered,shared);
 if(bulkSelection.size&&!bulkBusy){
  const visible=new Set([...list.querySelectorAll('[data-bulk-key]')].map(row=>row.dataset.bulkKey));
  for(const key of bulkSelection.keys())if(!visible.has(key))bulkSelection.delete(key);
  paintBulkSelection();
 }
 const count=builds.length+shared.total;
 q('#workshop-count').textContent=count?String(count):'';
}
q('#workshop-search').oninput=()=>{
 state.query=q('#workshop-search').value.trim();q('#workshop-clear').hidden=!state.query;clearTimeout(searchTimer);
 if(bulkSelection.size&&!bulkBusy){bulkSelection.clear();paintBulkSelection()}
 if(localContent()){
  if(state.target&&!workshopLoading(list))render();
 }else{state.request++;searchTimer=setTimeout(()=>load(),350)}
};
q('#workshop-clear').onclick=()=>{q('#workshop-search').value='';state.query='';void load()};q('#ws-provider').onchange=()=>{state.provider=q('#ws-provider').value;void load()};q('#ws-target').onchange=()=>{state.target=q('#ws-target').value;if(state.category==='mods')modTarget=state.target;remember();if(state.scope==='local')void load()};
q('#ws-more').onclick=()=>load(true);q('#ws-open-folder').onclick=()=>api.OpenWorkshopFolder(state.target,contentFolder(state.category)).catch(e=>message(error(e)));
let activeSintedotBuild;
const createBuildDialog=q('#ws-create-build-dialog'),manageBuildDialog=q('#ws-build-manage-dialog'),deleteBuildDialog=q('#ws-build-delete-dialog');let activeBuild=null,buildSystemMemory=8192;
const buildActionsToggle=q('#ws-build-actions-toggle'),buildActionsMenu=q('#ws-build-actions-menu');

function positionBuildActions(){
 if(!buildActionsMenu.matches(':popover-open'))return;
 const anchor=buildActionsToggle.getBoundingClientRect();
 const {width,height}=buildActionsMenu.getBoundingClientRect();
 buildActionsMenu.style.left=Math.max(8,Math.min(anchor.left,innerWidth-width-8))+'px';
 buildActionsMenu.style.top=Math.max(8,anchor.top-height-8)+'px';
}
buildActionsMenu.addEventListener('toggle',event=>{
 const open=event.newState==='open';
 buildActionsToggle.setAttribute('aria-expanded',String(open));
 if(open){
  positionBuildActions();
  buildActionsMenu.dataset.positioned='';
  [...buildActionsMenu.querySelectorAll('button:enabled')].find(button=>button.getClientRects().length)?.focus({preventScroll:true});
 }else delete buildActionsMenu.dataset.positioned;
});
buildActionsMenu.addEventListener('click',event=>{
 if(event.target.closest('button:enabled')&&buildActionsMenu.matches(':popover-open'))buildActionsMenu.hidePopover();
},true);
manageBuildDialog.addEventListener('close',()=>{
 if(buildActionsMenu.matches(':popover-open'))buildActionsMenu.hidePopover();
});
window.addEventListener('resize',positionBuildActions);

const packImportButton=q('#ws-import-pack'),packImportDialog=q('#ws-pack-import-dialog');
const packImportName=q('#ws-pack-import-name'),packImportStatus=q('#ws-pack-import-status');
let importPlan=null,importStarting=false,exportingPack=false,importedBuildID='';
packImportButton.onclick=async()=>{
 if(!api||packImportButton.disabled)return;
 packImportButton.disabled=true;
 packImportButton.setAttribute('aria-busy','true');
 try{
  const archive=await api.PrepareWorkshopPackImport();
  if(!archive)return;
  if(state.scope!=='local'||state.category!=='modpacks'){
   await api.DiscardCatalogPack(archive.id);
   return;
  }
  importPlan=archive;
  packImportName.value=archive.project.name;
  q('#ws-pack-import-variant').textContent=['Minecraft '+archive.game,names[archive.loader]||archive.loader,archive.loaderVersion].filter(Boolean).join(' · ');
  q('#ws-pack-import-files').textContent=downloads(archive.files,false);
  q('#ws-pack-import-size').textContent=size(archive.bytes);
  const warnings=q('#ws-pack-import-warnings');
  warnings.replaceChildren(...(archive.warnings||[]).map(warning=>node('li','',warning)));
  warnings.hidden=!warnings.children.length;
  packImportStatus.textContent='';
  packImportDialog.showModal();
 }catch(e){
  message(error(e));
  window.toast?.(error(e));
 }finally{
  packImportButton.disabled=false;
  packImportButton.removeAttribute('aria-busy');
 }
};
for(const button of packImportDialog.querySelectorAll('[data-close-pack-import]'))button.onclick=()=>{
 if(!importStarting)packImportDialog.close();
};
packImportDialog.addEventListener('cancel',event=>{if(importStarting)event.preventDefault()});
packImportDialog.addEventListener('close',()=>{
 if(importPlan)void api.DiscardCatalogPack(importPlan.id).catch(()=>{});
 importPlan=null;
});
q('#ws-pack-import-form').onsubmit=async event=>{
 event.preventDefault();
 if(!importPlan||importStarting)return;
 const name=packImportName.value.trim(),submit=q('#ws-pack-import-submit');
 if([...name].length<2){packImportName.focus();return}
 importStarting=true;
 submit.disabled=true;
 packImportStatus.textContent='';
 try{
  const build=await api.InstallCatalogPack(importPlan.id,'',name);
  importPlan=null;
  lastInstallKind='modpacks';
  lastSharedInstall=null;
  importedBuildID=build.id;
  previousBusy=true;
  packImportDialog.close();
  await pollInstall();
 }catch(e){packImportStatus.textContent=error(e)}
 finally{importStarting=false;submit.disabled=false}
};
q('#ws-build-export-pack').onclick=async()=>{
 if(!activeBuild?.id||exportingPack)return;
 const button=q('#ws-build-export-pack'),status=q('#ws-build-manage-status'),id=activeBuild.id;
 exportingPack=true;
 button.disabled=true;
 status.textContent='Экспортируем .mrpack…';
 try{
  const saved=await api.ExportWorkshopPack(id);
  if(activeBuild?.id===id&&manageBuildDialog.open)status.textContent='';
  if(saved)window.toast?.('Файл .mrpack сохранён');
 }catch(e){
  if(activeBuild?.id===id&&manageBuildDialog.open)status.textContent=error(e);
  else window.toast?.(error(e));
 }finally{
  exportingPack=false;
  button.disabled=!activeBuild?.installed||!!activeBuild.installing;
 }
};
function updateBuildLoaderVisibility(){const vanilla=q('#ws-build-loader').value==='vanilla';q('#ws-build-loader-version-label').hidden=vanilla;q('#ws-build-loader-version-label').disabled=vanilla}
let buildCreateRequest=0;
let buildCreateSession=0,buildCreatePending=false,buildCreateIcon='grass',buildManageIcon='grass';
const createIconPicker=q('#ws-create-build-icon-picker');
const createIconToggle=q('#ws-create-build-icon-toggle');
const manageIconToggle=q('#ws-build-manage-icon-toggle');
const createIconButtons=[...createIconPicker.querySelectorAll('[data-icon-preset]')];
const createIconUpload=q('#ws-create-build-icon-upload');
const createIconPreview=createIconToggle.querySelector('.ws-create-build-icon-preview');
const createIconStatus=q('#ws-create-build-icon-status');
const iconModes=[...createIconPicker.querySelectorAll('[data-icon-picker-mode]')];
const gradientColors=[q('#ws-icon-gradient-start'),q('#ws-icon-gradient-end')];
const buildArtwork=window.SintetBuildIcon;
let iconPickerTrigger=createIconToggle;
const pickerValue=()=>iconPickerTrigger===createIconToggle?buildCreateIcon:buildManageIcon;
function setCreateBuildIcon(icon){
 buildCreateIcon=icon;
 buildArtwork.render(createIconPreview,icon);
}
function selectIconMode(mode){
 for(const button of iconModes)button.setAttribute('aria-pressed',String(button.dataset.iconPickerMode===mode));
 q('#ws-icon-picker-presets').hidden=mode!=='presets';
 q('#ws-icon-picker-gradient').hidden=mode!=='gradient';
 positionCreateIconPicker();
}
function refreshIconPicker(){
 const icon=pickerValue(),preset=buildArtwork.preset(icon),colors=buildArtwork.colors(icon);
 const customGradient=icon.startsWith('preset:');
 for(const button of createIconButtons){
  const choice=button.dataset.iconPreset;
  button.setAttribute('aria-pressed',String(choice===preset));
  buildArtwork.render(button.querySelector('.ws-create-build-preset-art'),customGradient?buildArtwork.withGradient(choice,...colors):choice);
 }
 iconModes.find(button=>button.dataset.iconPickerMode==='gradient').disabled=!preset;
 gradientColors.forEach((field,i)=>{field.value=colors[i]});
 q('#ws-icon-gradient-reset').disabled=!customGradient;
 buildArtwork.render(q('.ws-icon-gradient-preview'),icon);
}
function positionCreateIconPicker(){
 if(!createIconPicker.matches(':popover-open'))return;
 const rect=iconPickerTrigger.getBoundingClientRect(),margin=10,gap=6;
 const below=innerHeight-rect.bottom-gap-margin,above=rect.top-gap-margin;
 const up=below<createIconPicker.scrollHeight+2&&above>below;
 createIconPicker.style.maxHeight=`${Math.max(0,up?above:below)}px`;
 createIconPicker.style.left=`${Math.max(margin,Math.min(rect.left,innerWidth-createIconPicker.offsetWidth-margin))}px`;
 const top=up?rect.top-gap-createIconPicker.offsetHeight:rect.bottom+gap;
 createIconPicker.style.top=`${Math.max(margin,Math.min(top,innerHeight-createIconPicker.offsetHeight-margin))}px`;
}
function applyPickerIcon(icon){
 if(iconPickerTrigger===createIconToggle)setCreateBuildIcon(icon);
 else setBuildIcon(icon);
 createIconStatus.textContent='';
 refreshIconPicker();
}
createIconPicker.addEventListener('toggle',()=>{
 const open=createIconPicker.matches(':popover-open');
 iconPickerTrigger.setAttribute('aria-expanded',String(open));
 if(!open)return;
 positionCreateIconPicker();
 (createIconButtons.find(button=>button.getAttribute('aria-pressed')==='true')||createIconUpload).focus({preventScroll:true});
});
window.addEventListener('resize',positionCreateIconPicker);
document.addEventListener('pointerdown',event=>{
 if(!createIconPicker.matches(':popover-open')||createIconPicker.contains(event.target))return;
 if(event.target.closest?.('#ws-create-build-icon-toggle,#ws-build-manage-icon-toggle'))return;
 createIconPicker.hidePopover();
 iconPickerTrigger.setAttribute('aria-expanded','false');
},true);
window.addEventListener('keydown',event=>{
 if(event.key!=='Escape'||!createIconPicker.matches(':popover-open'))return;
 event.preventDefault();event.stopPropagation();
 createIconPicker.hidePopover();
 iconPickerTrigger.setAttribute('aria-expanded','false');
 iconPickerTrigger.focus({preventScroll:true});
},true);
for(const [trigger,dialog] of [[createIconToggle,createBuildDialog],[manageIconToggle,manageBuildDialog]]){
 trigger.addEventListener('click',()=>{
  const wasOpen=createIconPicker.matches(':popover-open');
  if(wasOpen&&iconPickerTrigger===trigger){createIconPicker.hidePopover();trigger.setAttribute('aria-expanded','false');return}
  if(wasOpen)iconPickerTrigger.setAttribute('aria-expanded','false');
  iconPickerTrigger=trigger;
  if(wasOpen&&createIconPicker.parentElement!==dialog)createIconPicker.hidePopover();
  if(createIconPicker.parentElement!==dialog)dialog.append(createIconPicker);
  createIconStatus.textContent='';
  selectIconMode('presets');
  refreshIconPicker();
  if(createIconPicker.matches(':popover-open')){
   createIconPicker.style.visibility='hidden';
   positionCreateIconPicker();
   createIconPicker.style.visibility='';
   trigger.setAttribute('aria-expanded','true');
  }else{
   createIconPicker.style.visibility='hidden';
   createIconPicker.showPopover();
   positionCreateIconPicker();
   createIconPicker.style.visibility='';
   trigger.setAttribute('aria-expanded','true');
  }
 });
 dialog.addEventListener('scroll',event=>{
  if(!createIconPicker.contains(event.target))positionCreateIconPicker();
 },{capture:true,passive:true});
 dialog.addEventListener('close',()=>{
  if(!dialog.open&&createIconPicker.parentElement===dialog&&createIconPicker.matches(':popover-open')){
   createIconPicker.hidePopover();
   iconPickerTrigger.setAttribute('aria-expanded','false');
  }
 });
}
for(const button of createIconButtons){
 button.onclick=()=>{
  const name=button.dataset.iconPreset,previous=pickerValue();
  applyPickerIcon(previous.startsWith('preset:')?buildArtwork.withGradient(name,...buildArtwork.colors(previous)):name);
 };
}
for(const button of iconModes)button.onclick=()=>selectIconMode(button.dataset.iconPickerMode);
for(const field of gradientColors)field.addEventListener('input',()=>{
 const name=buildArtwork.preset(pickerValue());
 if(name)applyPickerIcon(buildArtwork.withGradient(name,...gradientColors.map(input=>input.value)));
});
q('#ws-icon-gradient-reset').onclick=()=>applyPickerIcon(buildArtwork.preset(pickerValue()));
createIconUpload.onclick=async()=>{
 if(buildCreatePending)return;
 const trigger=iconPickerTrigger,dialog=trigger.closest('dialog');
 const session=trigger===createIconToggle?buildCreateSession:activeBuild?.id;
 const current=()=>dialog.open&&iconPickerTrigger===trigger&&session===(trigger===createIconToggle?buildCreateSession:activeBuild?.id);
 createIconUpload.disabled=true;
 createIconStatus.textContent='';
 try{
  const icon=await api.ChooseWorkshopBuildIcon();
  if(icon&&current()){
   applyPickerIcon(icon);
   if(createIconPicker.matches(':popover-open')){
    createIconPicker.hidePopover();
    trigger.setAttribute('aria-expanded','false');
   }
   trigger.focus({preventScroll:true});
  }
 }catch(e){
  if(current()){
   createIconStatus.textContent=error(e);
   positionCreateIconPicker();
  }
 }
 finally{createIconUpload.disabled=false}
};
async function refreshBuildLoaderVersions(){
 const game=q('#ws-build-game').value,loader=q('#ws-build-loader').value,request=++buildCreateRequest;
 const select=q('#ws-build-loader-version'),submit=q('#ws-build-create-submit'),status=q('#ws-build-create-status');
 const current=()=>createBuildDialog.open&&request===buildCreateRequest;
 updateBuildLoaderVisibility();
 if(loader==='vanilla'){
  clearWorkshopLoading(status);
  options(select,[]);
  submit.disabled=false;
  status.textContent='';
  return;
 }
 submit.disabled=true;
 options(select,[]);
 const finish=showWorkshopLoading(status,'lines',{count:1});
 try{
  const builds=await api.LoaderVersions(game,loader)||[];
  if(!current())return;
  options(select,builds.map(value=>({value,label:value})),builds[0]);
  submit.disabled=!builds.length;
  status.textContent=builds.length?'':'Для этой версии Minecraft нет доступных версий загрузчика';
 }catch(e){if(current())status.textContent=error(e)}
 finally{finish()}
}
async function showCreateBuild(preset={},isCurrent=()=>true){
 if(buildCreatePending||createBuildDialog.open)return;
 const request=++buildCreateRequest;
 buildCreateSession++;
 const game=q('#ws-build-game'),loader=q('#ws-build-loader'),status=q('#ws-build-create-status');
 q('#ws-build-create-submit').disabled=true;
 q('#ws-build-name').value=String(preset.name||'').slice(0,40);
 createIconUpload.disabled=false;
 setCreateBuildIcon('grass');
 loader.value=[...loader.options].some(option=>option.value===preset.loader)?preset.loader:'fabric';
 window.SintetUI?.select.refresh(loader);
 options(game,[]);
 options(q('#ws-build-loader-version'),[]);
 loader.disabled=true;
 window.SintetUI?.select.refresh(loader);
 updateBuildLoaderVisibility();
 const finish=showWorkshopLoading(status,'lines',{count:1});
 createBuildDialog.showModal();
 try{
  const result=await api.ListVersions();
  if(request!==buildCreateRequest||!createBuildDialog.open||!isCurrent())return {status:'cancelled'};
  const releases=(result.versions||[]).filter(version=>version.type==='release').map(version=>({value:version.id,label:version.id}));
  const matched=!preset.game||releases.some(entry=>entry.value===preset.game);
  options(game,releases,preset.game||result.latest);
  if(preset.game&&!matched)game.value='';
  if(!releases.length)throw Error('Список версий Minecraft пуст');
  loader.disabled=false;
  window.SintetUI?.select.refresh(loader);
  if(!matched){
   window.SintetUI?.select.refresh(game);
   status.textContent='Указанная версия Minecraft не найдена. Выбери версию.';
   return {status:'version_unavailable'};
  }
  await refreshBuildLoaderVersions();
  return {status:createBuildDialog.open&&isCurrent()?'awaiting_confirmation':'cancelled',game:game.value,loader:loader.value};
 }catch(e){
  if(request===buildCreateRequest&&createBuildDialog.open)status.textContent=error(e);
  return {status:'unavailable'};
 }finally{finish()}
}
q('#ws-create-build').onclick=()=>void showCreateBuild();
for(const button of createBuildDialog.querySelectorAll('[data-close-build-create]'))button.onclick=()=>{if(!buildCreatePending)createBuildDialog.close()};
createBuildDialog.addEventListener('cancel',event=>{if(buildCreatePending)event.preventDefault()});
q('#ws-build-game').onchange=()=>void refreshBuildLoaderVersions();
q('#ws-build-loader').onchange=()=>void refreshBuildLoaderVersions();
q('#ws-create-build-form').onsubmit=async event=>{
 event.preventDefault();
 const submit=q('#ws-build-create-submit'),status=q('#ws-build-create-status');
 if(buildCreatePending||submit.disabled||createIconUpload.disabled)return;
 buildCreatePending=true;
 submit.disabled=true;
 createIconToggle.disabled=true;
 if(createIconPicker.matches(':popover-open'))createIconPicker.hidePopover();
 status.textContent='Создаю папки и устанавливаю Minecraft…';
 try{
  const build=await api.CreateWorkshopBuildWithIcon(q('#ws-build-name').value,q('#ws-build-game').value,q('#ws-build-loader').value,q('#ws-build-loader-version').value,buildCreateIcon);
  createBuildDialog.close();
  window.toast?.(window.SintetText.format('Сборка «%s» создаётся',build.name));
  state.scope='local';
  state.category='modpacks';
  configure();
  await load();
 }catch(e){status.textContent=error(e)}
 finally{buildCreatePending=false;submit.disabled=false;createIconToggle.disabled=false}
};
for(const button of document.querySelectorAll('[data-close-build-manage]'))button.onclick=()=>{if(!sharedSettingsBusy())manageBuildDialog.close()};for(const button of document.querySelectorAll('[data-close-build-delete]'))button.onclick=()=>deleteBuildDialog.close();
const buildTabList=manageBuildDialog.querySelector('.ws-build-tabs');
const buildTabs=[...buildTabList.querySelectorAll('[data-build-tab]')];
function selectBuildTab(tab){
 manageBuildDialog.dataset.activeBuildTab=tab;
 for(const button of buildTabs){
  const selected=button.dataset.buildTab===tab;
  button.setAttribute('aria-selected',String(selected));
  button.tabIndex=selected?0:-1;
 }
 for(const panel of manageBuildDialog.querySelectorAll('[data-build-panel]'))panel.hidden=panel.dataset.buildPanel!==tab;
 selectSharedPanel(tab);
}
buildTabList.onclick=event=>{
 if(sharedSettingsBusy())return;
 const button=event.target.closest('[data-build-tab]');
 if(button)selectBuildTab(button.dataset.buildTab);
};
buildTabList.onkeydown=event=>{
 if(sharedSettingsBusy())return;
 const visibleTabs=buildTabs.filter(button=>!button.hidden);
 const index=visibleTabs.indexOf(event.target);
 if(index<0)return;
 const next={
  ArrowUp:(index+visibleTabs.length-1)%visibleTabs.length,
  ArrowDown:(index+1)%visibleTabs.length,
  Home:0,
  End:visibleTabs.length-1,
 }[event.key];
 if(next===undefined)return;
 event.preventDefault();
 selectBuildTab(visibleTabs[next].dataset.buildTab);
 visibleTabs[next].focus();
};
function renderBuildMods(mods){
 const area=q('#ws-build-mods'),query=q('#ws-build-mod-search').value.toLocaleLowerCase().trim();
 const filtered=(mods||[]).filter(mod=>`${mod.name} ${mod.filename} ${mod.version||''}`.toLocaleLowerCase().includes(query));
 area.replaceChildren();
 q('#ws-build-mod-count').textContent=window.SintetText.format('Модов: %s',filtered.length===mods.length?String(filtered.length):window.SintetText.format('%d из %d',filtered.length,mods.length));
 q('#ws-build-mod-tab-count').textContent=mods.length?` ${mods.length}`:'';
 if(!filtered.length){area.append(node('div','ws-build-no-mods',mods.length?'Ничего не найдено':'Пока нет модов. Добавь JAR-файлы или установи моды из каталога.'));return}
 for(const mod of filtered){
  const row=node('article','ws-build-mod');
  const avatar=node('div','ws-build-mod-avatar');
  if(mod.icon){const img=node('img');img.alt='';img.draggable=false;img.src=mod.icon;img.onerror=()=>img.remove();avatar.append(img)}
  else avatar.textContent=(mod.name||'?').slice(0,1).toUpperCase();
  const info=node('div','ws-build-mod-info');
  info.append(node('strong','',mod.name),node('span','',`${mod.version||mod.filename}${mod.loader?' · '+mod.loader:''}`));
  const toggle=node('button','ws-build-toggle',mod.enabled?'Включён':'Выключен');
  toggle.type='button';toggle.setAttribute('role','switch');toggle.setAttribute('aria-checked',String(mod.enabled));toggle.disabled=!!activeBuild?.installing;
  toggle.onclick=async()=>{toggle.disabled=true;q('#ws-build-manage-status').textContent='Сохраняю состояние мода…';try{await api.ToggleMod(activeBuild.id,mod.filename,!mod.enabled);await refreshBuildMods()}catch(e){q('#ws-build-manage-status').textContent=error(e);toggle.disabled=false}};
  row.append(avatar,info,toggle);area.append(row)
 }
}
let buildModsRequest=0;
async function refreshBuildMods(){
 if(!activeBuild)return;
 const id=activeBuild.id,request=++buildModsRequest,area=q('#ws-build-mods');
 const current=()=>manageBuildDialog.open&&activeBuild?.id===id&&request===buildModsRequest;
 q('#ws-build-manage-status').textContent='';
 const finish=showWorkshopLoading(area,'compact',{count:4});
 try{
  const mods=await api.LocalWorkshop(id,'mods');
  if(current())renderBuildMods(mods||[]);
 }catch(e){if(current())q('#ws-build-manage-status').textContent=error(e)}
 finally{finish()}
}
q('#ws-build-mod-search').oninput=()=>void refreshBuildMods();
async function loadManageVersions(){try{const result=await api.ListVersions(),releases=(result.versions||[]).filter(v=>v.type==='release').map(v=>({value:v.id,label:v.id}));options(q('#ws-manage-game'),releases,activeBuild.game);await loadManageLoaderVersions()}catch(e){q('#ws-build-manage-status').textContent=error(e)}}
async function loadManageLoaderVersions(){if(!activeBuild)return;const loader=q('#ws-manage-loader').value,versionLabel=q('#ws-manage-loader-version-label');versionLabel.hidden=loader==='vanilla';if(loader==='vanilla'){options(q('#ws-manage-loader-version'),[]);q('#ws-build-apply-variant').disabled=false;return}try{const versions=await api.LoaderVersions(q('#ws-manage-game').value,loader);options(q('#ws-manage-loader-version'),versions.map(v=>({value:v,label:v})),activeBuild.loader===loader?activeBuild.loaderVersion:versions?.[0]);q('#ws-build-apply-variant').disabled=!versions?.length}catch(e){options(q('#ws-manage-loader-version'),[]);q('#ws-build-apply-variant').disabled=true;q('#ws-build-manage-status').textContent=error(e)}}
q('#ws-manage-game').onchange=()=>void loadManageLoaderVersions();q('#ws-manage-loader').onchange=()=>void loadManageLoaderVersions();q('#ws-build-edit-variant').onclick=async()=>{const editor=q('#ws-build-version-editor');editor.hidden=!editor.hidden;q('#ws-build-edit-variant').setAttribute('aria-expanded',String(!editor.hidden));if(!editor.hidden){q('#ws-manage-loader').value=activeBuild.loader;window.SintetUI?.select.refresh(q('#ws-manage-loader'));await loadManageVersions()}};
q('#ws-build-apply-variant').onclick=async()=>{const button=q('#ws-build-apply-variant');button.disabled=true;q('#ws-build-manage-status').textContent='Переустанавливаю основу сборки…';try{await api.UpdateWorkshopBuildVersion(activeBuild.id,q('#ws-manage-game').value,q('#ws-manage-loader').value,q('#ws-manage-loader-version').value);activeBuild.game=q('#ws-manage-game').value;activeBuild.loader=q('#ws-manage-loader').value;activeBuild.loaderVersion=q('#ws-manage-loader-version').value;q('#ws-build-manage-meta').textContent=`${activeBuild.game} · ${names[activeBuild.loader]}${activeBuild.loaderVersion?' · '+activeBuild.loaderVersion:''}`;q('#ws-build-header-version').textContent=q('#ws-build-manage-meta').textContent;window.toast?.('Переустановка сборки началась');await load()}catch(e){q('#ws-build-manage-status').textContent=error(e)}finally{button.disabled=false}};
function updateBuildPerformance(){
 const useGlobal=q('#ws-build-use-global').checked;
 for(const section of manageBuildDialog.querySelectorAll('[data-build-custom-performance]'))section.hidden=useGlobal;
 q('#ws-build-global-note').hidden=!useGlobal;
}
q('#ws-build-use-global').onchange=updateBuildPerformance;
q('#ws-build-ram').oninput=()=>{q('#ws-build-ram-output').textContent=window.SintetLanguage.formatSize(Number(q('#ws-build-ram').value)/1024,'gigabyte',Number(q('#ws-build-ram').value)%1024?1:0);if(Number(q('#ws-build-ram-min').value)>Number(q('#ws-build-ram').value)){q('#ws-build-ram-min').value='512';window.SintetUI?.select.refresh(q('#ws-build-ram-min'))}};
q('#ws-build-jvm-preset').onchange=()=>{const presets={g1:'-XX:+UseG1GC',aikar:'-XX:+UseG1GC -XX:+ParallelRefProcEnabled -XX:MaxGCPauseMillis=200 -XX:+UnlockExperimentalVMOptions -XX:+DisableExplicitGC',zgc:'-XX:+UseZGC'};if(presets[q('#ws-build-jvm-preset').value])q('#ws-build-jvm-args').value=presets[q('#ws-build-jvm-preset').value]};
q('#ws-build-java-browse').onclick=async()=>{try{const path=await api.ChooseJava();if(path)q('#ws-build-java-path').value=path}catch(e){q('#ws-build-manage-status').textContent=error(e)}};
q('#ws-build-java-select').onchange=()=>{q('#ws-build-java-path').value=q('#ws-build-java-select').value};
async function loadJavaOptions(selected=''){try{const runtimes=await api.WorkshopJavaRuntimes();options(q('#ws-build-java-select'),[{value:'',label:'Автоматический выбор'},...(runtimes||[]).map(runtime=>({value:runtime.path,label:runtime.label}))],selected);if(selected)q('#ws-build-java-select').value=selected;window.SintetUI?.select.refresh(q('#ws-build-java-select'))}catch{options(q('#ws-build-java-select'),[{value:'',label:'Автоматический выбор'}])}}
function setBuildIcon(value){
 buildManageIcon=value||'grass';
 buildArtwork.render(q('#ws-build-manage-icon'),buildManageIcon);
 buildArtwork.render(manageIconToggle.querySelector('.ws-manage-icon-preview'),buildManageIcon);
}
const optimizationDialog=q('#ws-optimization-dialog');
const optimizationStatus=q('#ws-optimization-status');
const optimizationApply=q('#ws-optimization-apply');
const optimizationRollback=q('#ws-optimization-rollback');
const optimizationRetry=q('#ws-optimization-retry');
const optimizationClose=q('#ws-optimization-close');
let optimizationBuild=null, optimizationPlan=null, optimizationRequest=0, optimizationBusy=false;

function optimizationRows(id, rows){
 const list=q(id);
 list.replaceChildren(...rows);
 list.hidden=!rows.length;
}
async function openOptimization(build){
 if(!build||optimizationBusy)return;
 const request=++optimizationRequest;
 optimizationBuild=build;
 optimizationPlan=null;
 optimizationApply.disabled=true;
 optimizationApply.hidden=true;
 optimizationRollback.hidden=optimizationRetry.hidden=true;
 optimizationRows('#ws-optimization-changes',[]);
 optimizationRows('#ws-optimization-warnings',[]);
 q('#ws-optimization-build').textContent=build.name;
 optimizationStatus.classList.remove('is-empty-plan');
 optimizationStatus.textContent='Проверяю совместимость…';
 if(!optimizationDialog.open)optimizationDialog.showModal();
 try{
  const plan=await api.PrepareWorkshopOptimization(build.id);
  if(request!==optimizationRequest||!optimizationDialog.open)return;
  optimizationPlan=plan;
  const changes=plan.entries.filter(entry=>!entry.installed).map(entry=>{
   const row=node('li','');
   const name=node('strong','',entry.project.name);
   const version=node('small','',entry.version.filename);
   name.setAttribute('data-no-translate','');
   version.setAttribute('data-no-translate','');
   row.append(name,version);
   return row;
  });
  if(plan.optimization.java){
   const row=node('li','');
   row.append(node('strong','','Java · G1GC'),node('small','','Если сборка использует автоматическую Java без своих параметров'));
   changes.push(row);
  }
  optimizationRows('#ws-optimization-changes',changes);
  optimizationRows('#ws-optimization-warnings',plan.warnings.map(warning=>node('li','',warning)));
  optimizationApply.disabled=!plan.id;
  optimizationApply.hidden=!plan.id;
  optimizationRollback.hidden=!plan.optimization.rollback;
  optimizationStatus.classList.toggle('is-empty-plan',!plan.id);
  optimizationStatus.textContent=plan.id?'':'Оптимизировать нечего.';
 }catch(e){
  if(request!==optimizationRequest||!optimizationDialog.open)return;
  optimizationStatus.textContent=error(e);
  optimizationRetry.hidden=false;
 }
}
async function changeOptimization(rollback){
 if(optimizationBusy||!optimizationBuild||!optimizationPlan)return;
 const build=optimizationBuild;
 optimizationBusy=true;
 optimizationDialog.setAttribute('aria-busy','true');
 optimizationClose.disabled=optimizationApply.disabled=optimizationRollback.disabled=true;
 optimizationStatus.classList.remove('is-empty-plan');
 optimizationStatus.textContent=rollback?'Восстанавливаю файлы сборки…':'Подготавливаю файлы и применяю настройки…';
 const progress=q('#ws-optimization-progress');
 progress.hidden=rollback;
 progress.removeAttribute('value');
 const timer=rollback?null:setInterval(async()=>{
  try{
   const state=await api.ModInstallState();
   if(!optimizationBusy||!state.maintenance||!state.busy)return;
   if(state.stage)optimizationStatus.textContent=state.stage;
   if(state.percent>0)progress.value=state.percent;
  }catch{}
 },240);
 try{
  let report;
  if(rollback)await api.RollbackWorkshopOptimization(build.id);
  else report=await api.ApplyWorkshopOptimization(build.id,optimizationPlan.id);
  window.dispatchEvent(new CustomEvent('sintet:mods-changed',{detail:{id:build.id}}));
  optimizationRows('#ws-optimization-changes',[]);
  optimizationRows('#ws-optimization-warnings',(report?.skipped||[]).map(reason=>node('li','',reason)));
  const sharedStatus=optimizationPlan.target?.requiresApproval?'Моды отправлены лидеру на подтверждение.':'Изменения сохранены в общем черновике.';
  const status=rollback?'Оптимизация отменена.':build.shared?sharedStatus:'Оптимизация применена. Можно запускать сборку.';
  optimizationStatus.textContent=status;
  optimizationApply.hidden=true;
  optimizationPlan=rollback?null:optimizationPlan;
  optimizationRollback.hidden=rollback||!!build.shared;
 }catch(e){
  optimizationStatus.textContent=error(e);
  optimizationApply.hidden=true;
  optimizationRollback.hidden=true;
  optimizationRetry.hidden=false;
 }finally{
  clearInterval(timer);
  progress.hidden=true;
  optimizationDialog.removeAttribute('aria-busy');
  optimizationBusy=false;
  optimizationClose.disabled=optimizationRollback.disabled=false;
 }
}
optimizationApply.onclick=()=>changeOptimization(false);
optimizationRollback.onclick=()=>changeOptimization(true);
optimizationRetry.onclick=()=>openOptimization(optimizationBuild);
optimizationClose.onclick=()=>optimizationDialog.close();
optimizationDialog.oncancel=event=>{if(optimizationBusy)event.preventDefault()};
optimizationDialog.onclose=()=>{optimizationRequest++};
q('#ws-build-optimize').onclick=()=>{
 if(activeSintedotBuild)void openOptimization({id:'shared:'+activeSintedotBuild.id,name:activeSintedotBuild.name,shared:true});
 else void openOptimization(activeBuild);
};

function configureSharedBuildSettings(shared){
 const external=!!shared&&(!shared.origin_profile||activeBuild.id!==shared.origin_profile);
 const unprepared=external&&!shared.localProfile;
 manageBuildDialog.classList.toggle('shared-build-unprepared',unprepared);
 manageBuildDialog.classList.toggle('shared-build-linked',!!shared);
 manageBuildDialog.classList.toggle('shared-build-external',external);
 q('#ws-build-tab-performance').hidden=unprepared;
 const optimizationCard=q('#ws-build-optimization-card');
 const modsPanel=q('#ws-build-panel-mods');
 modsPanel.append(q('#ws-shared-sintedot'));
 if(unprepared)modsPanel.append(optimizationCard);
 else q('#ws-build-panel-general').append(optimizationCard);
 optimizationCard.hidden=!shared&&(!activeBuild.installed||!!activeBuild.installing);
 q('#ws-build-optimize').disabled=!shared&&(!activeBuild.installed||!!activeBuild.installing);
 q('#ws-build-optimization-description').textContent=unprepared
  ?'Можно проверить и оптимизировать общий черновик.'
  :'Подбирает моды для рендера, загрузки и памяти под эту версию Minecraft.';
 q('#ws-build-tab-general').hidden=unprepared;
 activeSintedotBuild=shared;
 q('#ws-build-sintedot').hidden=!shared&&(!activeBuild.installed||activeBuild.installing);
 q('#ws-shared-sintedot').hidden=!shared;
 q('#ws-build-tab-access').hidden=!shared&&!canShareBuild(activeBuild);
 q('#ws-build-name-input').disabled=external;
 q('#ws-build-save').hidden=unprepared;
 q('#ws-build-export-pack').hidden=unprepared||!activeBuild.id;
 q('#ws-build-export-pack').disabled=exportingPack||!activeBuild.installed||!!activeBuild.installing;
}
sharedBuildSettings(shared=>{
 const build=shared.localProfile||{id:'',name:shared.name,icon:'grass',game:shared.game,loader:shared.loader,loaderVersion:shared.loader_version};
 void openBuild(build,shared);
},shared=>{
 modTarget=shared.origin_profile&&activeBuild?.id===shared.origin_profile?shared.origin_profile:'shared:'+shared.id;
 state.scope='catalog';
 manageBuildDialog.close();
 switchCategory('mods');
 void refreshTargets('mods').catch(e=>message(error(e)));
});
window.addEventListener('sintet:shared-profile',event=>{
 const shared=event.detail;
 if(!manageBuildDialog.open||!activeBuild)return;
 if(!activeBuild.id&&shared.localProfile){
  activeBuild=shared.localProfile;
  q('#ws-build-folder').onclick=()=>api.OpenProfileFolder(activeBuild.id).catch(e=>q('#ws-build-manage-status').textContent=error(e));
 }
 configureSharedBuildSettings(shared);
});
for(const button of document.querySelectorAll('[data-build-maintenance]')){
 button.onclick=()=>{if(!activeBuild)return;const shared=activeSintedotBuild;const target=shared?'shared:'+shared.id:activeBuild.id;manageBuildDialog.close();window.Sintedot.open(target,activeBuild.name,button.dataset.buildMaintenance,shared)};
}
window.addEventListener('sintet:mods-changed',event=>{
 if(event.detail.id.startsWith('shared:'))window.dispatchEvent(new Event('sintet:shared-mods'));
 else if(manageBuildDialog.open&&activeBuild?.id===event.detail.id)void refreshBuildMods();
 if(state.scope==='local'&&state.category==='mods'&&!q('#workshop').classList.contains('hidden'))void load();
});
async function openBuild(build,shared=null,initialTab){
 if(manageBuildDialog.open)return;
 activeBuild=build;
 configureSharedBuildSettings(shared);
 modTarget=shared&&(!build.id||build.id.startsWith('build-shared-'))?'shared:'+shared.id:build.id;
 if(state.targets.some(target=>target.id===build.id)){
  state.target=build.id;
  options(q('#ws-target'),state.targets.map(targetOption),state.target);
 }
 remember();
setBuildIcon(build.icon);q('#ws-build-manage-title').textContent=build.name;q('#ws-build-manage-meta').textContent=`${build.game} · ${names[build.loader]||build.loader}${build.loaderVersion?' · '+build.loaderVersion:''}`;q('#ws-build-header-version').textContent=q('#ws-build-manage-meta').textContent;q('#ws-build-mod-tab-count').textContent='';q('#ws-build-name-input').value=build.name;q('#ws-build-use-global').checked=build.useGlobalSettings!==false;updateBuildPerformance();q('#ws-build-ram').max=Math.max(2048,Math.floor((buildSystemMemory-2048)/512)*512);q('#ws-build-ram-max-label').textContent=window.SintetLanguage.formatSize(Number(q('#ws-build-ram').max)/1024,'gigabyte',Number(q('#ws-build-ram').max)%1024?1:0);q('#ws-build-ram').value=Math.min(build.memoryMB||4096,Number(q('#ws-build-ram').max));q('#ws-build-ram-min').value=String(build.minMemoryMB||512);window.SintetUI?.select.refresh(q('#ws-build-ram-min'));q('#ws-build-ram').dispatchEvent(new Event('input'));q('#ws-build-java-path').value=build.javaPath||'';void loadJavaOptions(build.javaPath||'');q('#ws-build-jvm-args').value=build.jvmArgs||'';q('#ws-build-jvm-preset').value='';q('#ws-build-fullscreen').checked=!!build.fullscreen;q('#ws-build-width').value=build.width||1280;q('#ws-build-height').value=build.height||720;q('#ws-build-version-editor').hidden=true;q('#ws-build-edit-variant').setAttribute('aria-expanded','false');q('#ws-build-manage-status').textContent='';q('#ws-build-save').disabled=!!build.installing;q('#ws-build-duplicate').disabled=!!build.installing||!build.installed;q('#ws-build-delete').disabled=!!build.installing;q('#ws-build-folder').onclick=()=>api.OpenWorkshopBuildFolder(build.id).catch(e=>q('#ws-build-manage-status').textContent=error(e));q('#ws-build-mods-folder').onclick=()=>api.OpenWorkshopFolder(build.id,'mods').catch(e=>q('#ws-build-manage-status').textContent=error(e));q('#ws-build-drop-add').onclick=()=>addMods();q('#ws-build-duplicate').onclick=async()=>{try{const clone=await api.DuplicateWorkshopBuild(build.id);window.toast?.(window.SintetText.format('Копия «%s» создаётся',clone.name));manageBuildDialog.close();await load()}catch(e){q('#ws-build-manage-status').textContent=error(e)}};q('#ws-build-delete').onclick=()=>deleteBuildDialog.showModal();manageBuildDialog.showModal();mountSharedSettings(manageBuildDialog,build,shared);selectBuildTab(initialTab||(shared&&!shared.localProfile&&!build.id?'mods':'general'));if(!shared)await refreshBuildMods()}
async function addMods(paths){if(!activeBuild)return;const dropped=Array.isArray(paths),files=dropped?paths.filter(path=>typeof path==='string'&&path.trim()):null;if(dropped&&!files.length){q('#ws-build-manage-status').textContent='Не удалось получить пути к JAR-файлам';return}q('#ws-build-manage-status').textContent='Добавляю JAR-файлы…';try{const count=dropped?await api.AddWorkshopBuildFiles(activeBuild.id,files):await api.AddWorkshopBuildMods(activeBuild.id);await refreshBuildMods();q('#ws-build-manage-status').textContent=window.SintetText.format('Добавлено модов: %d',count)}catch(e){q('#ws-build-manage-status').textContent=error(e)}}
q('#ws-build-delete-confirm').onclick=async()=>{if(!activeBuild)return;const button=q('#ws-build-delete-confirm');button.disabled=true;try{await api.DeleteWorkshopBuild(activeBuild.id);deleteBuildDialog.close();manageBuildDialog.close();activeBuild=null;window.dispatchEvent(new Event('sintet:builds'));window.toast?.('Сборка удалена');await refreshTargets();await load()}catch(e){deleteBuildDialog.close();q('#ws-build-manage-status').textContent=error(e)}finally{button.disabled=false}};
q('#ws-build-save').onclick=async()=>{if(!activeBuild?.id||sharedSettingsBusy())return;const button=q('#ws-build-save');button.disabled=true;q('#ws-build-manage-status').textContent='Сохраняю настройки…';try{await api.SaveWorkshopBuildSettings(activeBuild.id,{name:q('#ws-build-name-input').value,icon:buildManageIcon,useGlobalSettings:q('#ws-build-use-global').checked,minMemoryMB:Number(q('#ws-build-ram-min').value),memoryMB:Number(q('#ws-build-ram').value),javaPath:q('#ws-build-java-path').value.trim(),jvmArgs:q('#ws-build-jvm-args').value,fullscreen:q('#ws-build-fullscreen').checked,width:Number(q('#ws-build-width').value),height:Number(q('#ws-build-height').value)});const shared=activeSharedBuild();const name=q('#ws-build-name-input').value;
 if(shared?.role==='owner'&&shared.origin_profile===activeBuild.id&&shared.name!==name)await api.SharedBuildChange(shared.id,'rename',name,0,false);
 activeBuild.name=name;activeBuild.icon=buildManageIcon;q('#ws-build-manage-title').textContent=activeBuild.name;window.dispatchEvent(new Event('sintet:builds'));q('#ws-build-manage-status').textContent='Настройки сохранены';window.toast?.('Настройки сборки сохранены');await load()}catch(e){q('#ws-build-manage-status').textContent=error(e)}finally{button.disabled=false}};
let fileDropBound=false;
function normalizeDropPaths(paths){
 if(!Array.isArray(paths))return [];
 const files=[],seen=new Set();
 for(const path of paths){
  if(typeof path!=='string'||!path.trim())continue;
  const file=path.trim(),key=file.toLowerCase();
  if(seen.has(key))continue;
  seen.add(key);files.push(file);
 }
 return files;
}
function isDropInside(zone,x,y){
 if(!zone.getClientRects().length)return false;
 const rect=zone.getBoundingClientRect();
 return x>=rect.left&&x<=rect.right&&y>=rect.top&&y<=rect.bottom;
}
function bindFileDrop(){
 if(fileDropBound||!window.runtime?.OnFileDrop)return;
 window.runtime.OnFileDrop((x,y,paths)=>{
  const files=normalizeDropPaths(paths);
  if(!files.length)return;
  if(handleSharedDrop(x,y,files))return;
  if(manageBuildDialog.open&&activeBuild){
   if(isDropInside(q('#ws-build-dropzone'),x,y))void addMods(files);
   return;
  }
  const context=localContext();
  const workshop=q('#workshop');
  if(context&&!context.readOnly&&workshop.hasAttribute('data-local-drop')&&!workshop.classList.contains('hidden')&&
     !document.querySelector('dialog[open]')&&isDropInside(workshop.closest('main'),x,y)){
   void importLocalFiles(context,files);
  }
 },true);
 window.addEventListener('drop',event=>{
  const transfer=event.dataTransfer;
  if(!transfer?.types?.includes('Files')||typeof window.runtime.ResolveFilePaths!=='function')return;
  const fromList=Array.from(transfer.files||[]);
  const fromItems=Array.from(transfer.items||[]).filter(item=>item.kind==='file').map(item=>item.getAsFile()).filter(Boolean);
  const files=fromList.length>=fromItems.length?fromList:fromItems;
  if(!files.length)return;
  event.preventDefault();
  event.stopImmediatePropagation();
  window.runtime.ResolveFilePaths(event.clientX,event.clientY,files);
 },true);
 fileDropBound=true;
}
async function loadBuildMachineSettings(){try{const settings=await api.GetSettings();buildSystemMemory=settings.systemMemoryMB||8192}catch{buildSystemMemory=8192}}
function updateFilterSummary(){
 const count=Number(!!state.filters.game)+Number(!!state.filters.loader)+Number(!!state.filters.topic)+Number(!!state.filters.resolution)+Number(state.filters.sort!=='downloads');q('#ws-filter-count').hidden=!count;q('#ws-filter-count').textContent=String(count);
 for(const button of q('#ws-quick-topics').children)button.setAttribute('aria-pressed',String(button.dataset.topic===state.filters.topic));
 const thematic=state.category==='worlds'?state.filters.topic:state.category==='resources'?({medieval:'medieval',modern:'modern',animated:'animated',...(state.provider==='curseforge'?{pvp:'pvp',simplistic:'simple',gui:'gui',audio:'sound',models:'models'}:{})})[state.filters.topic]:{pvp:'PvP',survival:'survival',horror:'horror',skyblock:'skyblock'}[state.filters.topic];q('#ws-topic-hint').hidden=!thematic;q('#ws-topic-hint').textContent=thematic?window.SintetText.format('Тематический поиск по названию и описанию: %s',thematic):'';
}
function fillFilterGames(){const games=[...filterMetadata.games,...(state.snapshots?filterMetadata.snapshots:[])];options(q('#ws-filter-game'),[{value:'',label:'Любая версия'},...games.map(game=>({value:game,label:game}))],state.filters.game);state.filters.game=q('#ws-filter-game').value}
async function initFilters(){
 filterMetadata={...filterMetadata,...await api.WorkshopFilterOptions()};
 if(filterMetadata.snapshots.includes(state.filters.game))state.snapshots=true;
 fillFilterGames();q('#ws-filter-snapshots').checked=state.snapshots;updateContentFilters();updateFilterSummary();
}
q('#ws-filter-toggle').onclick=()=>{state.filtersOpen=!state.filtersOpen;configure();remember()};
for(const key of ['game','loader','resolution','topic','sort'])q('#ws-filter-'+key).onchange=()=>{state.filters[key]=q('#ws-filter-'+key).value;remember();void load()};
q('#ws-quick-topics').onclick=event=>{const button=event.target.closest('button[data-topic]');if(!button)return;state.filters.topic=state.filters.topic===button.dataset.topic?'':button.dataset.topic;q('#ws-filter-topic').value=state.filters.topic;window.SintetUI?.select.refresh(q('#ws-filter-topic'));remember();void load()};
q('#ws-filter-snapshots').onchange=()=>{const old=state.filters.game;state.snapshots=q('#ws-filter-snapshots').checked;fillFilterGames();remember();if(old!==state.filters.game)void load()};
q('#ws-filter-reset').onclick=()=>{state.filters={game:'',loader:'',resolution:'',topic:'',sort:'downloads'};for(const key of ['game','loader','resolution','topic','sort']){q('#ws-filter-'+key).value=state.filters[key];window.SintetUI?.select.refresh(q('#ws-filter-'+key))};remember();void load()};
q('#workshop-nav').addEventListener('click',()=>{if(api)void load()});
function showOfflineInstall(){
 clearWorkshopLoading(q('#ws-dependencies'));
 q('#ws-mod-install').disabled=true;
 q('#ws-mod-status').textContent=window.SintetNetwork.message;
}
function closeMod(){if(plan?.kind==='modpacks')void api.DiscardCatalogPack(plan.id).catch(()=>{});state.modal++;state.filesRequest++;state.planRequest++;dialog.close();plan=null;modDialogTargets=[];modDialogTarget=''}
const workshopLinkLabels={
 website:'Сайт',source:'Исходный код',issues:'Баг-трекер',discord:'Discord',telegram:'Telegram',other:'Другая ссылка',
};
const workshopDonationLabels={patreon:'Patreon',boosty:'Boosty','ko-fi':'Ko-fi',buymeacoffee:'Buy Me a Coffee',donationalerts:'DonationAlerts',paypal:'PayPal',other:'Другая платформа'};

function projectMediaURL(value,allowHTTP=false){
 try{
  const url=new URL(value);
  if(!url.username&&!url.password&&(url.protocol==='https:'||
   url.protocol==='http:'&&(allowHTTP||['127.0.0.1','localhost','[::1]'].includes(url.hostname))))return url.href;
 }catch{}
 return '';
}

function openProjectScreenshot(images,index){
 const viewer=node('dialog','ws-dialog ws-project-lightbox');
 const picture=node('img');
 const close=galleryButton('Закрыть','account-close','×');
 const previous=galleryButton('Предыдущий снимок','ws-project-image-arrow','‹');
 const next=galleryButton('Следующий снимок','ws-project-image-arrow','›');
 const count=node('span','ws-project-image-count');
 const controls=node('div','ws-project-image-controls');
 const select=at=>{
  index=(at+images.length)%images.length;
  picture.src=images[index];picture.alt='Minecraft · '+(index+1);
  count.textContent=(index+1)+' / '+images.length;
 };
 previous.onclick=()=>select(index-1);
 next.onclick=()=>select(index+1);
 close.onclick=()=>viewer.close();
 viewer.onclick=event=>{if(event.target===viewer)viewer.close()};
 viewer.onkeydown=event=>{
  if(event.key==='ArrowLeft'||event.key==='ArrowRight'){
   event.preventDefault();select(index+(event.key==='ArrowLeft'?-1:1));
  }
 };
 viewer.addEventListener('close',()=>viewer.remove(),{once:true});
 viewer.setAttribute('aria-label','Скриншоты');
 if(images.length>1)controls.append(previous,count,next);
 viewer.append(close,picture,controls);
 document.body.append(viewer);
 select(index);
 viewer.showModal();
}

function renderProjectMedia(item){
 const media=q('#ws-mod-media'),children=[];
 function renderLinks(items,labels){
 const links=(items||[]).map(link=>{
  const address=projectMediaURL(link.url,true);
  if(!address)return null;
  const label=Object.hasOwn(labels,link.type)?labels[link.type]:labels.other;
  const button=node('button','ws-project-link');
  button.type='button';
  const icon=projectMediaURL(link.icon);
  if(icon){
   const image=node('img');image.src=icon;image.alt='';button.append(image);
  }
  button.append(node('span','',label),node('span','ws-project-link-arrow','↗'));
  button.onclick=()=>void api.OpenWorkshopAuthorLink(address).catch(reason=>window.toast?.(error(reason)));
  return button;
 }).filter(Boolean);
 if(!links.length)return null;
 const list=node('div','ws-project-links');
 list.append(...links);
 return list;
 }
 const links=renderLinks(item.links,workshopLinkLabels);
 if(links)children.push(links);
 const donations=renderLinks(item.donations,workshopDonationLabels);
 if(donations)children.push(node('h3','ws-project-media-heading','Поддержать автора'),donations);
 const images=(item.screenshots||[]).map(value=>projectMediaURL(value)).filter(Boolean).slice(0,5);
 if(images.length){
  const grid=node('div','ws-project-shots');
  grid.append(...images.map((src,index)=>{
   const button=galleryButton('Открыть скриншот','', '');
   button.setAttribute('aria-label',window.SintetText.format('Открыть скриншот')+' '+(index+1));
   const image=node('img');image.src=src;image.alt='';image.loading='lazy';
   button.append(image);button.onclick=()=>openProjectScreenshot(images,index);
   return button;
  }));
  children.push(node('h3','ws-project-media-heading','Скриншоты'),grid);
 }
 media.hidden=!children.length;
 media.replaceChildren(...children);
}

function renderModInfo(item){
 renderProjectMedia(item);
 dialog.classList.toggle('ws-dialog-resource',(isZipPack(item.kind)||item.kind==='modpacks'));dialog.classList.toggle('ws-dialog-pack',item.kind==='modpacks');q('#ws-mod-downloads').textContent=downloads(item.downloads,false);q('#ws-mod-target').closest('label').hidden=false;q('#ws-install-destination').hidden=false;q('#ws-requirements').hidden=false;q('#ws-pack-name-row').hidden=item.kind!=='modpacks';
 const shader=item.kind==='shaders',resource=isZipPack(item.kind),pack=item.kind==='modpacks';q('#ws-info-heading').textContent=pack?'О сборке':shader?'О шейдере':resource?'О ресурс-паке':'О моде';q('#ws-content-type-label').textContent=resource?'Тип':'Загрузчики';q('#ws-content-hint').textContent=pack?'Minecraft, загрузчик и содержимое сборки устанавливаются автоматически.':shader?'Выбери шейдер в меню Iris, Oculus или OptiFine. Для работы нужен один из этих модов.':resource?'После установки включи пак в настройках Minecraft.':'Файлы проверяются по контрольной сумме перед установкой.';
 q('#ws-mod-loader').closest('label').hidden=resource;q('#ws-mod-version').closest('label').firstChild.textContent=pack?'Версия сборки':resource?'Версия пака':'Версия мода';q('#ws-mod-version').setAttribute('aria-label',pack?'Версия сборки':shader?'Версия шейдера':resource?'Версия ресурс-пака':'Версия мода');q('#ws-requirements-title').textContent=pack?'Состав сборки':resource?'Связанные паки и требования':'Зависимости';q('#ws-deps-option').lastChild.textContent=resource?'Установить связанные паки':'Установить недостающие зависимости';
 const preview=item.preview||item.icon||'';let safePreview=false;try{const url=new URL(preview);safePreview=url.protocol==='https:'||(url.protocol==='http:'&&['127.0.0.1','localhost','[::1]'].includes(url.hostname));safePreview=safePreview&&!url.username&&!url.password}catch{}
 const showPreview=safePreview&&(resource||pack||preview!==item.icon);const previewBox=q('#ws-resource-preview'),cover=q('#ws-pack-cover');previewBox.hidden=!showPreview;previewBox.classList.toggle('ws-cover-logo',preview===item.icon);cover.alt=pack?'Баннер сборки':resource?'Баннер ресурс-пака':'Баннер мода';cover.onerror=()=>{previewBox.hidden=true};if(showPreview)cover.src=preview;else cover.removeAttribute('src');
 q('#ws-mod-source').replaceChildren();const source=node('span','ws-source',names[item.provider]||item.provider);source.dataset.provider=item.provider;q('#ws-mod-source').append(source);
 q('#ws-mod-games').textContent=versionRange(item.games||[]);
 q('#ws-mod-loaders').replaceChildren(...(resource?(shader?['Шейдер']:['Ресурс-пак',resourceResolution(item.tags)].filter(Boolean)):(item.loaders||[]).map(loader=>names[loader]||loader)).map(label=>node('span','ws-loader-chip',label)));
 q('#ws-supported-count').textContent=String(item.games?.length||0);
 q('#ws-supported-list').replaceChildren(...(item.games||[]).slice().reverse().map(game=>node('span','ws-game-chip',game)));
 const extra=extraContent[item.kind],plugin=item.kind==='plugins';
 q('#ws-mod-world-row').hidden=item.kind!=='datapacks';
 if(extra){
  dialog.classList.add('ws-dialog-resource');
  q('#ws-info-heading').textContent=extra.heading;
  q('#ws-content-hint').textContent=extra.hint;
  q('#ws-mod-target').closest('label').hidden=plugin;
  q('#ws-mod-loader').closest('label').hidden=!plugin;
  q('#ws-mod-loader').closest('label').firstChild.textContent='Платформа сервера';
  q('#ws-mod-version').closest('label').firstChild.textContent='Файл';
  q('#ws-mod-version').setAttribute('aria-label','Файл');
  q('#ws-content-type-label').textContent=plugin?'Платформы':'Тип';
  const labels=plugin?(item.platforms||[]).map(id=>pluginPlatforms[id]).filter(Boolean):[extra.label];
  q('#ws-mod-loaders').replaceChildren(...labels.map(label=>node('span','ws-loader-chip',label)));
 }else{
  q('#ws-mod-loader').closest('label').firstChild.textContent='Загрузчик';
 }
}
q('#ws-mod-close').onclick=closeMod;q('#ws-mod-cancel').onclick=closeMod;dialog.addEventListener('cancel',event=>{event.preventDefault();closeMod()});
function openMod(item,preset){
 const sources=projectSources(item);
 const container=q('#ws-mod-sources');
 container.hidden=sources.length<2;
 container.replaceChildren(...sources.map(source=>{
  const button=node('button','ws-source',names[source.provider]||source.provider);
  button.type='button';
  button.dataset.provider=source.provider;
  button.onclick=()=>{if(project?.provider!==source.provider)void selectModSource(source)};
  return button;
 }));
 return selectModSource(sources[0],preset);
}
async function selectModSource(item,preset){
 if(modInstalling)return;
 const switching=dialog.open;
 const game=switching?q('#ws-mod-game').value:'',loader=switching?q('#ws-mod-loader').value:'';
 if(!switching)modDialogTarget=preset?.profileID||(item.kind==='mods'||!item.kind?modTarget:'')||state.target;
 if(plan?.kind==='modpacks')void api.DiscardCatalogPack(plan.id).catch(()=>{});
 const request=++state.modal;
 state.filesRequest++;
 state.planRequest++;
 project=item;
 versions=[];
 plan=null;
 for(const button of q('#ws-mod-sources').querySelectorAll('button')){
  button.setAttribute('aria-pressed',String(button.dataset.provider===item.provider));
 }
 if(!switching)q('#ws-pack-name').value=(item.name||'Новая сборка').slice(0,40);
 q('#ws-mod-install').disabled=true;
 q('#ws-mod-install').textContent=item.kind==='modpacks'?'Установить сборку':'Установить';
 q('#ws-with-deps').checked=true;
 q('#ws-deps-option').hidden=true;
 q('#ws-mod-title').textContent=item.name;
 q('#ws-mod-author').textContent=item.author||names[item.provider];
 showCatalogDescription(q('#ws-mod-description'),item.body||item.description||'');
 renderModInfo(item);
 q('#ws-supported').open=false;
 image(q('#ws-mod-icon'),item.name,item.icon);
 q('#ws-mod-status').textContent='';
 const finish=showWorkshopLoading(q('#ws-dependencies'),'lines',{count:1});
 q('#ws-mod-size').textContent='–';
 q('#ws-install-path').textContent='Выбери сборку';
 for(const id of ['game','loader','version','target','world'])options(q('#ws-mod-'+id),[]);
 if(!switching)dialog.showModal();
 if(window.SintetNetwork.offline){showOfflineInstall();return}
 try{
  const [details,targets]=await Promise.all([api.ModDetails(item.provider,item.id),workshopTargets(item.kind||'mods')]);
  if(request!==state.modal)return;
  modDialogTargets=targets;
  project={...item,...details,id:item.id,provider:item.provider,kind:isExtra(item.kind)?item.kind:details.kind||item.kind,
   games:[...new Set([...(details.games||[]),...(item.games||[])])],
   loaders:[...new Set([...(details.loaders||[]),...(item.loaders||[])])],
  };
  q('#ws-mod-author').textContent=project.author||item.author||names[item.provider];
  showCatalogDescription(q('#ws-mod-description'),project.body||project.description||item.description||'');
  renderModInfo(project);
  const desired=targets.find(target=>target.id===modDialogTarget);
  const current=isExtra(project.kind)?(desired&&project.games.includes(desired.game)?desired:targets.find(t=>project.games.includes(t.game))):preferredTarget(targets,desired,project);
  const selectedShared=current===desired&&!!desired?.sharedId&&project.games.includes(desired.game)&&project.loaders.includes(desired.loader);
  const selectedGame=[preset?.game,selectedShared?current.game:game,state.filters.game,current?.game].find(value=>project.games.includes(value));
  const selectedLoader=[preset?.loader,selectedShared?current.loader:loader,state.filters.loader,current?.loader].find(value=>project.loaders.includes(value));
  options(q('#ws-mod-game'),project.games.slice().reverse().map(v=>({value:v,label:v})),selectedGame);
  const platformChoices=project.kind==='plugins'
   ?Object.entries(pluginPlatforms).filter(([id])=>project.platforms?.includes(id)).map(([value,label])=>({value,label}))
   :project.loaders.map(value=>({value,label:names[value]||value}));
  options(q('#ws-mod-loader'),platformChoices,project.kind==='plugins'?loader:selectedLoader);
  await loadModVersions(request);
 }catch(e){if(request===state.modal)q('#ws-mod-status').textContent=error(e)}
 finally{finish()}
}
function fillModInstallTargets(game,loader){
 const extra=isExtra(project.kind);
 const eligible=extra?modDialogTargets.filter(target=>target.game===game&&!target.sharedId):installationTargets(modDialogTargets,project,game,loader);
 const matching=eligible.filter(target=>target.game===game&&(extra||isZipPack(project.kind)||target.loader===loader));
 const target=matching.find(item=>item.id===modDialogTarget)||matching.find(item=>!item.readOnly)||matching[0];
 const items=eligible.map(item=>({value:item.id,label:item.sharedId?targetLabel(item)+' · Общая сборка':targetLabel(item)}));
 if(eligible.length&&!target)items.unshift({value:'',label:'Выбери сборку'});
 options(q('#ws-mod-target'),items,target?.id||'');
 return target;
}
async function loadModVersions(modal=state.modal){
 if(window.SintetNetwork.offline){showOfflineInstall();return}
 const request=++state.filesRequest;
 state.planRequest++;
 plan=null;
 q('#ws-mod-install').disabled=true;
 q('#ws-mod-status').textContent='';
 options(q('#ws-mod-version'),[]);
 const finish=showWorkshopLoading(q('#ws-dependencies'),'lines',{count:1});
 const shader=project.kind==='shaders',resource=isZipPack(project.kind),pack=project.kind==='modpacks';
 const game=q('#ws-mod-game').value,loader=resource?'':q('#ws-mod-loader').value;
 if(isExtra(project.kind)){
  try {
   const plugin=project.kind==='plugins';
   if(!game||plugin&&!loader)throw Error('Выбери версию Minecraft и платформу');
   if(!plugin)fillModInstallTargets(game,'');
   const result=await api.WorkshopExtraVersions(project.provider,project.id,project.kind,game,plugin?loader:'');
   if(modal!==state.modal||request!==state.filesRequest)return;
   versions=orderModVersions(result||[]);
   options(q('#ws-mod-version'),versions.map(v=>({value:v.id,label:v.unavailable?v.name+' · Загрузка недоступна':v.name})),versions.find(v=>!v.unavailable)?.id);
   if(!versions.length)throw Error('Для этой версии и платформы нет подходящих файлов');
   await prepareExtraContentPlan(modal,true);
  }catch(e){
   if(modal===state.modal&&request===state.filesRequest){
    q('#ws-mod-status').textContent=error(e);
    q('#ws-dependencies').textContent='–';
   }
  }finally{finish()}
  return;
 }
 const target=pack?null:fillModInstallTargets(game,loader);
 try{
  if(!game||!resource&&!pack&&!loader)throw Error('Нет поддерживаемых версий или загрузчиков');
  const result=await (shader?api.ShaderVersions(project.provider,project.id,game):resource?api.ResourceVersions(project.provider,project.id,game):api.ModVersions(project.provider,project.id,game,loader));
  if(modal!==state.modal||request!==state.filesRequest)return;
  versions=orderModVersions((result||[]).filter(v=>v.games?.includes(game)&&(resource||pack&&!loader||v.loaders?.includes(loader))));
  options(q('#ws-mod-version'),versions.map(v=>({value:v.id,label:v.name})));
  if(!versions.length)throw Error('Для этой комбинации пока нет файлов');
  if(!pack&&!target){
   if(q('#ws-mod-target').options.length>1)throw Error('Выбери сборку');
   throw Error(resource?window.SintetText.format('Сначала установи Minecraft %s на главном экране',game):window.SintetText.format('Сначала установи Minecraft %s · %s на главном экране',game,names[loader]));
  }
  await preparePlan(modal);
 }catch(e){
  if(modal===state.modal&&request===state.filesRequest){
   q('#ws-mod-status').textContent=error(e);
   q('#ws-dependencies').textContent='–';
  }
 }finally{finish()}
}
async function preparePlan(modal=state.modal){
 if(window.SintetNetwork.offline){showOfflineInstall();return}
 if(isExtra(project?.kind)){await prepareExtraContentPlan(modal);return}
 if(project?.kind==='modpacks'){
  const request=++state.planRequest;if(plan?.kind==='modpacks')void api.DiscardCatalogPack(plan.id).catch(()=>{});plan=null;q('#ws-mod-install').disabled=true;q('#ws-mod-install').textContent='Установить сборку';q('#ws-mod-status').textContent='';
  const finish=showWorkshopLoading(q('#ws-dependencies'),'lines',{count:1});
  try{const version=q('#ws-mod-version').value;if(!version)throw Error('Выбери версию сборки');const result=await api.PrepareCatalogPack(project.provider,project.id,version);if(request!==state.planRequest||modal!==state.modal){void api.DiscardCatalogPack(result.id).catch(()=>{});return}const targets=await api.CatalogPackTargets(result.id);if(request!==state.planRequest||modal!==state.modal){void api.DiscardCatalogPack(result.id).catch(()=>{});return}plan={...result,kind:'modpacks'};options(q('#ws-mod-target'),[{value:'__new__',label:'＋ Создать новую сборку'},...(targets||[]).map(target=>({value:target.id,label:target.name}))],'__new__');q('#ws-mod-size').textContent=size(plan.bytes);q('#ws-dependencies').replaceChildren(node('strong','',plan.game+' · '+(names[plan.loader]||plan.loader)+(plan.loaderVersion?' '+plan.loaderVersion:'')),node('p','',plan.files+' файлов'));for(const warning of plan.warnings||[])q('#ws-dependencies').append(node('p','ws-requirement-warning',warning));updatePackTarget();q('#ws-mod-install').disabled=false;
  }catch(e){if(request===state.planRequest&&modal===state.modal){q('#ws-mod-status').textContent=error(e);q('#ws-dependencies').textContent='–'}}finally{finish()}
  return
 }

 const request=++state.planRequest;plan=null;q('#ws-mod-install').disabled=true;q('#ws-mod-status').textContent='';q('#ws-deps-option').hidden=true;
 const finish=showWorkshopLoading(q('#ws-dependencies'),'lines',{count:1});
 try{const version=q('#ws-mod-version').value,target=q('#ws-mod-target').value;if(!version||!target)throw Error('Выбери файл и установленную сборку');const result=await (project.kind==='shaders'?api.PrepareShader(project.provider,project.id,version,target):project.kind==='resources'?api.PrepareResource(project.provider,project.id,version,target):api.PrepareMod(project.provider,project.id,version,target));if(request!==state.planRequest||modal!==state.modal)return;plan=result;q('#ws-install-path').textContent=plan.target.sharedId?plan.target.name+' · Общая сборка':[plan.target.directory,contentFolder(plan.kind)].join(String.fromCharCode(92));const dependencies=plan.entries.slice(1);q('#ws-dependencies').replaceChildren(...dependencies.map(entry=>{const row=node('div','ws-dependency');row.append(node('strong','',entry.project.name),node('span','',entry.installed?'Установлен':entry.version.name));return row}));if(!dependencies.length&&!plan.warnings?.length)q('#ws-dependencies').textContent=project.kind==='resources'?'Связанные паки не требуются':'Дополнительные моды не нужны';for(const warning of plan.warnings||[])q('#ws-dependencies').append(node('p','ws-requirement-warning',warning));q('#ws-deps-option').hidden=!dependencies.some(d=>!d.installed);q('#ws-mod-size').textContent=size(plan.entries.filter(e=>!e.installed).reduce((total,e)=>total+e.version.size,0));updateInstallButton();q('#ws-mod-status').textContent=dependencies.some(d=>!d.installed)?(project.kind==='resources'?'Нужны связанные паки. Можно установить их вместе или скачать только выбранный пак.':'Нужны дополнительные моды. Можно установить их вместе или скачать только выбранный мод.'):plan.entries[0].installed?'Этот файл уже есть в сборке.':plan.target.sharedId?'Готово к добавлению в общую сборку':'Готово к установке';
 }catch(e){if(request===state.planRequest&&modal===state.modal){q('#ws-mod-status').textContent=error(e);q('#ws-dependencies').textContent='Не удалось проверить зависимости'}}finally{finish()}
}
async function prepareExtraContentPlan(modal,refreshWorlds=false){
 const request=++state.planRequest;
 plan=null;
 const install=q('#ws-mod-install'), worldSelect=q('#ws-mod-world');
 install.disabled=true;
 q('#ws-mod-status').textContent='';
 q('#ws-mod-size').textContent='–';
 const {kind,provider,id}=project;
 const finish=showWorkshopLoading(q('#ws-dependencies'),'lines',{count:1});
 try{
  const version=q('#ws-mod-version').value,target=q('#ws-mod-target').value,game=q('#ws-mod-game').value;
  const plugin=kind==='plugins';
  q('#ws-install-path').textContent=plugin?'Папка plugins выбранного сервера':'Выбери место установки';
  install.textContent=plugin?'Выбрать папку сервера':'Скачать и установить';
  if(!plugin&&!target)throw Error('Сначала установи сборку с подходящей версией Minecraft');
  if(kind==='datapacks'&&refreshWorlds){
   const previous=worldSelect.value;
   options(worldSelect,[]);
   const worlds=await api.WorkshopWorlds(target);
   if(request!==state.planRequest||modal!==state.modal)return;
   options(worldSelect,(worlds||[]).map(value=>({value,label:value})),previous);
  }
  if(kind==='datapacks'&&!worldSelect.value)throw Error('Сначала создай мир в игре или скачай карту из каталога');
  if(!version)throw Error('Выбери файл');
  if(versions.find(file=>file.id===version)?.unavailable)throw Error('Источник не разрешил автоматическое скачивание этого файла');
  const result=await api.PrepareWorkshopExtra(provider,id,version,kind,target,kind==='datapacks'?worldSelect.value:'',game,plugin?q('#ws-mod-loader').value:'');
  if(request!==state.planRequest||modal!==state.modal)return;
  plan=result;
  if(plan.destination)q('#ws-install-path').textContent=plan.destination;
  q('#ws-mod-size').textContent=size(plan.entries[0].version.size);
  q('#ws-dependencies').replaceChildren(...(plan.warnings||[]).map(text=>node('p','ws-requirement-warning',text)));
  if(!plan.warnings?.length)q('#ws-dependencies').textContent='Обязательных зависимостей в каталоге нет';
  install.disabled=false;
 }catch(e){
  if(request===state.planRequest&&modal===state.modal){
   q('#ws-mod-status').textContent=error(e);
   q('#ws-dependencies').textContent='–';
  }
 }finally{finish()}
}
function updatePackTarget(){if(project?.kind!=='modpacks'||!plan)return;const id=q('#ws-mod-target').value,newBuild=id==='__new__';q('#ws-pack-name-row').hidden=!newBuild;const target=modDialogTargets.find(t=>t.id===id);q('#ws-install-path').textContent=newBuild?'Отдельная папка в instances':target?.directory||'Выбранная сборка';q('#ws-mod-install').textContent=newBuild?'Создать и установить':'Установить в сборку';q('#ws-mod-status').textContent=newBuild?'Готово к установке':'Моды и заменяемые конфиги уйдут в резервную копию. Миры сохранятся.'}
function updateInstallButton(){if(window.SintetNetwork.offline){showOfflineInstall();return}if(!plan)return;const entries=q('#ws-with-deps').checked?plan.entries:plan.entries.slice(0,1);q('#ws-mod-install').disabled=!entries.some(e=>!e.installed);q('#ws-mod-install').textContent=entries.every(e=>e.installed)?(plan.target.sharedId?'В сборке':'Установлено'):(plan.target.sharedId?'Добавить в сборку':'Установить');if(!q('#ws-with-deps').checked&&plan.entries.slice(1).some(e=>!e.installed))q('#ws-mod-status').textContent='Без обязательных зависимостей мод может не запуститься.'}
q('#ws-mod-game').onchange=()=>loadModVersions();
q('#ws-mod-loader').onchange=()=>loadModVersions();
q('#ws-mod-version').onchange=()=>preparePlan();
q('#ws-mod-world').onchange=()=>preparePlan();
q('#ws-mod-target').onchange=()=>{
 if(project?.kind==='modpacks'){updatePackTarget();return}
 modDialogTarget=q('#ws-mod-target').value;
 const target=modDialogTargets.find(item=>item.id===modDialogTarget);
 if(!target){void preparePlan();return}
 if(project?.kind==='mods'||!project?.kind)modTarget=target.id;
 if(state.targets.some(item=>item.id===target.id))state.target=target.id;
 remember();
 const game=q('#ws-mod-game'),loader=q('#ws-mod-loader');
 if(target.sharedId&&(game.value!==target.game||loader.value!==target.loader)){
  game.value=target.game;
  loader.value=target.loader;
  window.SintetUI?.select.refresh(game);
  window.SintetUI?.select.refresh(loader);
  void loadModVersions();
  return;
 }
 if(isExtra(project?.kind))void prepareExtraContentPlan(state.modal,true);
 else void preparePlan();
};
q('#ws-with-deps').onchange=updateInstallButton;
async function installFromModDialog(){
 if(window.SintetNetwork.offline){showOfflineInstall();return}
 if(!plan)return;
 const install=q('#ws-mod-install');
 const pack=project?.kind==='modpacks';
 const target=q('#ws-mod-target').value;
 const name=q('#ws-pack-name').value.trim();
 if(pack&&target==='__new__'&&name.length<2){
  q('#ws-mod-status').textContent='Название должно содержать от 2 до 40 символов';
  q('#ws-pack-name').focus();
  return;
 }
 install.disabled=true;
 try{
  if(pack){
   const build=await api.InstallCatalogPack(plan.id,target==='__new__'?'':target,name);
   lastInstallKind='modpacks';
   lastSharedInstall=null;
   state.target=build.id;
   remember();
   window.dispatchEvent(new Event('sintet:builds'));
  }else{
   const {id,kind,target}=plan;
   if(kind==='plugins'){
    if(!await api.InstallWorkshopPlugin(id)){install.disabled=false;return}
   }else await api.InstallMod(id,q('#ws-with-deps').checked);
   lastInstallKind=kind||'mods';
   lastSharedInstall=target.sharedId?target:null;
  }
  previousBusy=true;
  closeMod();
  await pollInstall();
 }catch(e){
  q('#ws-mod-status').textContent=error(e);
  install.disabled=false;
 }
}
q('#ws-mod-install').onclick=async()=>{
 if(modInstalling)return;
 modInstalling=true;
 const buttons=q('#ws-mod-sources').querySelectorAll('button');
 buttons.forEach(button=>button.disabled=true);
 try{await installFromModDialog()}
 finally{modInstalling=false;buttons.forEach(button=>button.disabled=false)}
};
q('#ws-download-cancel').onclick=()=>api.CancelModInstall();
async function pollInstall(){
 if(!api||polling)return;
 polling=true;
 try{
  const status=await api.ModInstallState();
  q('#ws-download').hidden=!status.busy||status.maintenance;
  if(status.maintenance){previousBusy=false;return}
  q('#ws-download-stage').textContent=status.stage;
  q('#ws-download-percent').textContent=Math.floor(status.percent||0)+'%';
  q('#ws-download-progress').value=status.percent||0;
  if(previousBusy&&!status.busy){
   if(status.error){
    importedBuildID='';
    message(status.error);
    window.toast?.(status.error);
   }else{
    if(lastInstallKind==='modpacks'){
     if(importedBuildID){
      state.target=importedBuildID;
      importedBuildID='';
      remember();
     }
     window.dispatchEvent(new Event('sintet:builds'));
     await refreshTargets();
    }
    if(lastSharedInstall)window.dispatchEvent(new Event('sintet:shared-mods'));
    const sharedMessage=lastSharedInstall?.requiresApproval?'Моды отправлены на подтверждение лидеру':'Моды добавлены в общую сборку';
    const installed={modpacks:'Сборка установлена',shaders:'Шейдеры установлены',resources:'Ресурс-паки установлены',worlds:'Мир установлен',datapacks:'Дата-пак установлен в мир',plugins:'Плагин скачан в папку сервера'};
    window.toast?.(lastSharedInstall?sharedMessage:installed[lastInstallKind]||'Моды установлены');
    if(!q('#workshop').classList.contains('hidden'))await load();
   }
  }
  previousBusy=status.busy;
 }catch(e){console.error(e)}
 finally{polling=false}
}
window.addEventListener('sintet:settings',async()=>{if(api){try{await refreshTargets();if(!q('#workshop').classList.contains('hidden'))await load()}catch(e){message(error(e))}}});
try{const saved=JSON.parse(localStorage.getItem('sintet.workshop'));if(['catalog','local'].includes(saved?.scope))state.scope=saved.scope;if(categories.some(c=>c.id===saved?.category))state.category=saved.category;if(['all','modrinth','sintedmods','curseforge'].includes(saved?.provider))state.provider=saved.provider;state.target=saved?.target||'';modTarget=saved?.modTarget||'';if(saved?.filterSets&&typeof saved.filterSets==='object')Object.assign(filterSets,saved.filterSets);state.filtersOpen=!!saved?.filtersOpen;state.snapshots=!!saved?.snapshots;if(saved?.filters){for(const key of ['game','loader','resolution','topic'])if(typeof saved.filters[key]==='string'&&saved.filters[key].length<65)state.filters[key]=saved.filters[key];if(['relevance','downloads','updated','newest'].includes(saved.filters.sort))state.filters.sort=saved.filters.sort}}catch{}
q('#ws-provider').value=state.provider;window.SintetUI?.select.refresh(q('#ws-provider'));configure();
async function init(){for(let i=0;i<100&&!window.go?.main?.App;i++)await new Promise(resolve=>setTimeout(resolve,100));api=window.go?.main?.App;if(!api){message('Запусти Sintet через Start.bat');return};try{bindFileDrop();await loadBuildMachineSettings();await refreshTargets();await initFilters();configure();if(!q('#workshop').classList.contains('hidden'))await load();setInterval(pollInstall,450);setInterval(()=>{if(api&&!q('#workshop').classList.contains('hidden')&&state.scope==='local'&&state.category==='modpacks')refreshBuildList().catch(e=>message(error(e)))},1800)}catch(e){message(error(e))}}
window.addEventListener('sintet:network',event=>{
 if(state.scope==='catalog'&&!q('#workshop').classList.contains('hidden'))void load();
 if(!dialog.open||!project)return;
 if(event.detail.offline){
  state.modal++;state.filesRequest++;state.planRequest++;
  showOfflineInstall();
 }else{
  void openMod(project);
 }
});
let sharedModListReading=false;
async function refreshSharedModList(){
 const context=localContext();
 if(!context?.shared||workshopLoading(list)||sharedModListReading||localBusy||bulkBusy||document.hidden||q('#workshop').classList.contains('hidden'))return;
 sharedModListReading=true;
 const request=state.request;
 try{
  const next=(await api.LocalWorkshop(context.target,'mods'))||[];
  const targetStatus=next.length?next[0]:api.ModWorkshopTargets?(await api.ModWorkshopTargets()||[]).find(target=>target.id===context.target):null;
  if(request!==state.request||!sameContext(context)||localBusy||bulkBusy)return;
  const target=selectedTarget();
  if(targetStatus)target.readOnly=targetStatus.readOnly||'';
  if(target.readOnly)bulkSelection.clear();
  if(JSON.stringify(next)!==JSON.stringify(state.items)){
   state.items=next;
   render();
  }
  message(target.readOnly||'');
  updateLocalControls();
 }catch(e){if(request===state.request&&sameContext(context))message(error(e))}
 finally{sharedModListReading=false}
}
setInterval(refreshSharedModList,3500);
window.addEventListener('sintet:shared-mods',refreshSharedModList);
window.addEventListener('sintet:profile-copied',event=>{
 if(!api)return;
 state.target=modTarget=event.detail.id;
 void refreshTargets().then(()=>{
  if(!q('#workshop').classList.contains('hidden'))return load();
 }).catch(e=>message(error(e)));
});
function installPixProject(item,filters,options,signal,onProgress,onReceipt) {
 if(!api||window.SintetNetwork.offline||modInstalling)return {status:'blocked'};
 if(item.kind==='plugins'&&!Object.hasOwn(pluginPlatforms,options.platform||''))return {status:'platform_required'};
 return downloadPixProject(api,item,filters,options,signal,{
  onProgress,onReceipt,
  onStart(kind,target){
   lastInstallKind=kind;
   lastSharedInstall=target?.sharedId?target:null;
   previousBusy=true;
  },
  pause:()=>new Promise(resolve=>setTimeout(resolve,700)),
 });
}

window.addEventListener('sintet:local-content',({detail})=>{
 if(manageBuildDialog.open&&activeBuild?.id===detail.id)void refreshBuildMods();
 if(state.scope==='local'&&state.target===detail.id&&!q('#workshop').classList.contains('hidden'))void load();
});
window.SintetWorkshop={refresh:load,
 async refreshPixBuilds(){
  await refreshTargets();
  if(!q('#workshop').classList.contains('hidden'))await load();
 },
 async findPixCatalog(category,query,provider,filters){
  if(!api||window.SintetNetwork.offline)return {status:'source_unavailable',cards:[]};
  if(provider!=='all'&&!workshopProviders(category).includes(provider))return {status:'unsupported_source',cards:[]};
  const result=provider==='all'
   ?await searchWorkshopSources((...args)=>api.SearchModsFiltered(...args),category,query,filters)
   :{sources:{[provider]:await api.SearchModsFiltered(provider,query,0,filters)},failed:[]};
  const cards=mergeWorkshopResults(result.sources,filters.sort).slice(0,6);
  return {status:cards.length?'ok':result.failed.length?'source_unavailable':'empty',cards};
 },
 installPixProject,
 preparePixBuild(preset,isCurrent){
  if(!api||!isCurrent()||document.querySelector('dialog:modal'))return {status:'blocked'};
  window.SintetPage('workshop');
  return showCreateBuild(preset,isCurrent);
 },
 async openPixBuild(id,tab,isCurrent){
  const builds=await api.WorkshopBuilds();
  const build=builds.find(item=>item.id===id);
  if(!build||!isCurrent()||document.querySelector('dialog:modal'))return false;
  window.SintetPage('workshop');
  await openBuild(build,null,tab);
  return true;
 },
 async openPixCatalog(category,query,filters,source='all',sort='relevance'){
  if(!api||window.SintetNetwork.offline||!catalogKinds.includes(category))return 'offline';
  clearTimeout(searchTimer);
  if(catalogKinds.includes(state.category))filterSets[state.category]={...state.filters};
  state.scope='catalog';
  state.category=category;
  state.provider=source;
  q('#ws-provider').value=source;
  window.SintetUI?.select.refresh(q('#ws-provider'));
  state.query=query;
  state.filters={game:filters?.game||'',loader:filters?.loader||'',topic:filters?.topic||'',resolution:'',sort};
  q('#workshop-search').value=query;
  fillFilterGames();
  updateContentFilters();
  window.SintetPage('workshop');
  const loading=load();
  const request=state.request;
  await loading;
  if(request!==state.request||q('#workshop').classList.contains('hidden'))return 'cancelled';
  if(!state.items.length)return 'empty';
  return 'choose';
 },
 openPixLibrary(){
  state.scope='local';
  clearTimeout(searchTimer);
  window.SintetPage('workshop');
  switchCategory('modpacks');
 },
 openCatalogProject(item,filters,provider,isCurrent=()=>true){
 if(!api)throw Error('Мастерская ещё загружается');
 if(!item?.provider||!item?.id)throw Error('Не удалось открыть проект в мастерской');
 const kind=catalogKinds.includes(item.kind)?item.kind:'mods';
 state.scope='catalog';state.category=kind;state.provider=provider||item.provider;state.query='';
 state.filters={game:'',loader:'',topic:'',resolution:'',sort:'downloads',...(filters||filterSets[kind]||{})};
 q('#workshop-search').value='';fillFilterGames();updateContentFilters();configure();
 q('#workshop-nav').click();
 return new Promise(resolve=>requestAnimationFrame(()=>{if(isCurrent())openMod({...item,kind},filters);resolve()}));
 },showTourSection(scope,category){
 if(state.scope===scope&&state.category===category)return;
 state.scope=scope;
 switchCategory(category);
},openThemes(){
 state.scope='local';
 state.category='themes';
 state.query='';
 q('#workshop-search').value='';
 q('#workshop-nav').click();
}};void init();
