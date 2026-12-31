const $=s=>document.querySelector(s);
// Internal drags are disabled. Files dropped from Explorer still use the Wails handler.
document.addEventListener('dragstart', event => event.preventDefault());
const storage={get(k,f){try{return localStorage.getItem('sintet.'+k)??f}catch{return f}},set(k,v){try{localStorage.setItem('sintet.'+k,v)}catch{}}};
let pageTransition;
let pageGeneration = 0, settledPageGeneration = 0;
const navTabs = [...document.querySelectorAll('.top-navigation .nav[data-page]')];
const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)');
const quickPages = ['screenshots','trends','wardrobe-page','rich-presence'];
let lastPrimaryPage = 'home';
const pageOrder = id => {
 const tab = navTabs.findIndex(button => button.dataset.page === id);
 return tab >= 0 ? tab : navTabs.length + quickPages.indexOf(id);
};
// Observe both animation clocks without polling geometry during the slide.
function settlePage(target, detail, generation) {
 if (generation !== pageGeneration || generation === settledPageGeneration || target.classList.contains('hidden')) return;
 if (!reduceMotion.matches) {
  const rail = document.querySelector('.launcher-chrome .top-navigation');
  const animations = [pageTransition, ...(rail?.getAnimations?.() || []).filter(animation => animation.transitionProperty === 'width')]
   .filter(animation => animation && animation.playState !== 'finished' && animation.playState !== 'idle');
  if (animations.length) {
   // CSS transitions may reverse or cancel; recheck the currently active ones.
   void Promise.allSettled(animations.map(animation => animation.finished)).then(() => settlePage(target,detail,generation));
   return;
  }
 }
 settledPageGeneration = generation;
 window.dispatchEvent(new CustomEvent('sintet:page-settled',{detail}));
}
// Animate one initial set per visit, including lists populated asynchronously.
let stopEntrance;
function enterCards(target,id){
 stopEntrance?.();
 const selector={
  workshop:'.ws-resource-card,.ws-build-card,.mod-card',
  screenshots:'.shots-card',
  home:'.play-pill,.news-panel'
 }[id];
 if(!selector||reduceMotion.matches||document.documentElement.hasAttribute('data-studio-still'))return;
 const animations=[];
 let frame,timeout;
 const observer=new MutationObserver(schedule);
 function disconnect(){
  observer.disconnect();
  clearTimeout(timeout);
  cancelAnimationFrame(frame);
 }
 stopEntrance=()=>{disconnect();animations.forEach(a=>a.cancel());stopEntrance=null};
 function schedule(){
  if(!frame)frame=requestAnimationFrame(draw);
 }
 function draw(){
  frame=0;
  const items=target.querySelectorAll(selector);
  if(!items.length)return;
  const visible=[];
  for(const item of items){
   if(visible.length===10)break;
   const bounds=item.getBoundingClientRect();
   if(bounds.top>=innerHeight)break;
   if(bounds.width&&bounds.bottom>0)visible.push(item);
  }
  if(!visible.length)return;
  disconnect();
  visible.forEach((item,index)=>{
   const delay=Math.min(index,6)*18;
   animations.push(item.animate([{translate:'0 7px'},{translate:'0 0'}],
    {duration:240,delay,fill:'backwards',easing:'cubic-bezier(.2,.75,.25,1)'}));
  });
 }
 if(id!=='home')observer.observe(target,{childList:true,subtree:true});
 timeout=setTimeout(disconnect,850);
 schedule();
}
reduceMotion.addEventListener('change',event=>{if(event.matches)stopEntrance?.()});
function page(id) {
 const target = document.getElementById(id);
 if (!target?.classList.contains('page')) return;
 const current = document.querySelector('.page:not(.hidden)');
 const currentId = current?.id || 'home';
 const changed = target.classList.contains('hidden');
 const generation = changed ? ++pageGeneration : pageGeneration;
 if (!quickPages.includes(id)) lastPrimaryPage = id;
 const from = pageOrder(currentId), to = pageOrder(id);
 if (changed) {
  pageTransition?.cancel();
  pageTransition = null;
  target.closest('main').scrollTop=0;
  if(currentId==='home')window.dispatchEvent(new Event('sintet:leave-home'));
 }
 document.querySelectorAll('.page').forEach(view => view.classList.toggle('hidden',view !== target));
 document.querySelectorAll('.nav').forEach(button => button.classList.toggle('active',button.dataset.page === id));
 document.querySelector('#screenshots-toggle')?.setAttribute('aria-pressed',String(id === 'screenshots'));
 document.querySelector('#trends-toggle')?.setAttribute('aria-expanded',String(id === 'trends'));
 const presenceOpen=id==='rich-presence';
 const presence=document.querySelector('#rich-presence');
 if(presence && changed && (presenceOpen || currentId==='rich-presence')){
  presence.inert=!presenceOpen;
  const control=document.querySelector('#rich-presence-toggle');
  control.setAttribute('aria-expanded',String(presenceOpen));
  control.setAttribute('aria-label',window.SintetText?.translate('Sintet Rich Presence')||'Sintet Rich Presence');
  window.dispatchEvent(new Event('sintet:presence-layout'));
 }
 if (!changed) return;
 // Opacity below 1 makes the page a new backdrop root, so its glass
 // panels can no longer sample the launcher background during the slide.
 if (!reduceMotion.matches && from >= 0 && to >= 0 && from !== to && target.animate) {
  const delta=Math.sign(to-from)*13;
  const offset = id==='screenshots'?'0 -18px':'0 '+delta+'px';
  pageTransition = target.animate([
   {translate:offset},
   {translate:'none'}
  ],{duration:245,easing:'cubic-bezier(.16,1,.3,1)'});
 }
 enterCards(target,id);
 const detail = {page:id,previous:currentId};
 window.dispatchEvent(new CustomEvent('sintet:pagechange',{detail}));
 if(reduceMotion.matches) settlePage(target,detail,generation);
 else requestAnimationFrame(() => settlePage(target,detail,generation));
}
window.SintetPage = page;
window.SintetReturnToPage = () => page(lastPrimaryPage);
reduceMotion.addEventListener('change',event=>{if(event.matches) pageTransition?.cancel()});
window.SintetMenuChord=e=>[e.ctrlKey&&'Ctrl',e.altKey&&'Alt',e.shiftKey&&'Shift',e.code||e.key].filter(Boolean).join('+');
document.querySelectorAll('.nav').forEach(b=>b.onclick=()=>page(b.dataset.page));
document.addEventListener('keydown', event => {
 if (!event.metaKey && window.SintetMenuChord(event)===(window.SintetMenuKey||'Tab') && $('#home:not(.hidden)')) {
  if (event.defaultPrevented || event.isComposing) return;
  if (event.target.closest('input, textarea, select, [contenteditable], [role="combobox"], [role="textbox"], [role="listbox"], [role="menu"]')) return;
  if ($('dialog[open], [popover]:popover-open:not(#toast), .s-select-menu:not([hidden])')) return;
  event.preventDefault();
  if (event.repeat) return;
  if (event.target.closest('.rail-builds')) $('.top-navigation [data-page="home"]')?.focus({preventScroll:true});
  $('#home').toggleAttribute('data-rail-collapsed');
  return;
 }
 if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return;
 if (event.defaultPrevented || event.isComposing || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
 if (event.target instanceof HTMLElement && (event.target.isContentEditable ||
  event.target.closest('input, textarea, select, [role="combobox"], [role="slider"], [role="tablist"], [role="listbox"], [role="menu"]'))) return;
 if ($('dialog:modal, [popover]:popover-open:not(#toast)')) return;
 const direction = event.key === 'ArrowRight' ? 1 : -1;
 const current = navTabs.findIndex(button => button.classList.contains('active'));
 const next = current < 0 ? navTabs.find(button => button.dataset.page === 'home') :
  navTabs[(current + direction + navTabs.length) % navTabs.length];
 if (!next) return;
 event.preventDefault();
 page(next.dataset.page);
 if (navTabs.includes(document.activeElement)) next.focus({preventScroll:true});
});
const maximizeButton=$('#maximize');
let windowSyncTimer,windowSyncID=0;
async function syncWindowControls(){
 const host=window.runtime;
 if(!host?.WindowIsMaximised)return;
 const id=++windowSyncID;
 const [max,full]=await Promise.all([host.WindowIsMaximised(),host.WindowIsFullscreen()]);
 if(id!==windowSyncID)return;
 document.documentElement.toggleAttribute('data-window-expanded',max||full);
 const text=window.SintetText?.translate(full?'Выйти из полноэкранного режима':max?'Восстановить':'Развернуть')||(full?'Выйти из полноэкранного режима':max?'Восстановить':'Развернуть');
 maximizeButton.title=text;
 maximizeButton.setAttribute('aria-label',text);
}
function scheduleWindowSync(){
 clearTimeout(windowSyncTimer);
 windowSyncTimer=setTimeout(syncWindowControls,90);
}
async function changeWindowMode(fullscreen){
 const host=window.runtime;
 if(!host?.WindowIsFullscreen)return;
 if(await host.WindowIsFullscreen())host.WindowUnfullscreen();
 else if(fullscreen)host.WindowFullscreen();
 else host.WindowToggleMaximise();
 scheduleWindowSync();
}
maximizeButton.onclick=()=>changeWindowMode(false);
$('.titlebar').addEventListener('dblclick',event=>{
 if(event.target===event.currentTarget)changeWindowMode(false);
});
window.addEventListener('keydown',event=>{
 if(event.key!=='F11'||event.defaultPrevented||event.ctrlKey||event.altKey||event.shiftKey||event.metaKey)return;
 event.preventDefault();
 if(!event.repeat)changeWindowMode(true);
});
window.addEventListener('resize',scheduleWindowSync);
window.addEventListener('focus',scheduleWindowSync);
window.addEventListener('sintet:settings',scheduleWindowSync);
scheduleWindowSync();
$('#minimize').onclick=()=>{
 const app=window.go?.main?.App;
 if(app?.MinimizeLauncher)void app.MinimizeLauncher();else window.runtime?.WindowMinimise();
};
$('#close').onclick=()=>window.runtime?.Quit();
window.runtime?.EventsOn?.('sintet:tray-action',action=>{
 switch(action){
  case 'settings': $('.nav[data-page="settings"]').click();break;
  case 'workshop': $('.nav[data-page="workshop"]').click();break;
  case 'friends': if(!$('#friends-panel').matches(':popover-open'))$('#friends-toggle').click();break;
  case 'logs': if(!$('#logs-dialog').open)$('#open-logs').click();break;
 }
});
let toastTimer;
function raiseToast(box) {
 const dialogs = [...document.querySelectorAll('dialog:modal')];
 const host = document.activeElement?.closest('dialog:modal') || dialogs.at(-1) || document.body;
 if (box.matches(':popover-open')) box.hidePopover();
 if (box.parentElement !== host) host.append(box);
 box.showPopover();
}
document.addEventListener('toggle', event => {
 const box = $('#toast');
 if (box.classList.contains('visible') && event.target !== box && event.target.matches('dialog, [popover]')) {
  raiseToast(box);
 }
}, true);
function toast(text, action = null) {
 const box = $('#toast');
 const button = $('#toast-action');
 const message = $('#toast-message');
 clearTimeout(toastTimer);
 const dismiss = () => {
  clearTimeout(toastTimer);
  box.classList.remove('visible');
  if (box.matches(':popover-open')) box.hidePopover();
  button.inert = true;
  button.onclick = null;
 };
 message.textContent = text;
 button.hidden = !action;
 button.inert = !action;
 button.textContent = action?.label || '';
 button.onclick = action ? () => {dismiss();void action.run();} : null;
 box.classList.add('visible');
 raiseToast(box);
 toastTimer = setTimeout(dismiss, action ? 6000 : 3500);
}
$('#nickname').value=storage.get('nickname','Player');
async function saveNick(){
 const field=$('#nickname');
 const nick=field.value.trim();
 const valid=/^[A-Za-z0-9_]{3,16}$/.test(nick);
 field.setAttribute('aria-invalid',String(!valid));
 $('#nick-error').textContent=valid?'':'3–16 символов: латиница, цифры и _';
 if(!valid||field.readOnly)return valid;
 try{
  if(window.SintetIdentity)await window.SintetIdentity.saveLocalNickname(nick);
  else{storage.set('nickname',nick);updateProfile(nick)}
  return true;
 }catch(error){
  field.setAttribute('aria-invalid','true');
  $('#nick-error').textContent=String(error);
  return false;
 }
}
$('#nickname').onchange=()=>{void saveNick()};
$('#nickname').oninput=()=>{$('#nick-error').textContent='';$('#nickname').removeAttribute('aria-invalid')};
$('#nickname').onkeydown=e=>{if(e.key==='Enter')$('#nickname').blur()};

function updateProfile(nick){$('#profile-name').textContent=nick;$('#avatar').textContent=nick[0].toUpperCase();window.dispatchEvent(new CustomEvent('sintet:profile',{detail:{nickname:nick}}))}updateProfile($('#nickname').value);


