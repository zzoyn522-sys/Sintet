const $=s=>document.querySelector(s);
// Internal drags are disabled. Files dropped from Explorer still use the Wails handler.
document.addEventListener('dragstart', event => event.preventDefault());
const storage={get(k,f){try{return localStorage.getItem('sintet.'+k)??f}catch{return f}},set(k,v){try{localStorage.setItem('sintet.'+k,v)}catch{}}};
let pageTransition;
let leavingTrends;
const navTabs = [...document.querySelectorAll('.top-navigation .nav[data-page]')];
const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)');
const quickPages = ['screenshots','trends'];
let lastPrimaryPage = 'home';
const pageOrder = id => {
 const tab = navTabs.findIndex(button => button.dataset.page === id);
 return tab >= 0 ? tab : navTabs.length + quickPages.indexOf(id);
};
function clearPageMotion() {
 pageTransition?.cancel();
 pageTransition = null;
 if (!leavingTrends) return;
 leavingTrends.classList.remove('trends-leaving');
 leavingTrends.inert = false;
 leavingTrends.style.removeProperty('inset');
 leavingTrends.style.removeProperty('width');
 leavingTrends.style.removeProperty('height');
 leavingTrends = null;
}
function page(id) {
 const target = document.getElementById(id);
 if (!target?.classList.contains('page')) return;
 const current = document.querySelector('.page:not(.hidden)');
 const currentId = current?.id || 'home';
 const changed = target.classList.contains('hidden');
 if (!quickPages.includes(id)) lastPrimaryPage = id;
 const from = pageOrder(currentId), to = pageOrder(id);
 const motion = changed && !reduceMotion.matches;
 const exit = motion && currentId === 'trends' ? {
  translate:getComputedStyle(current).translate,
  top:current.offsetTop,left:current.offsetLeft,width:current.offsetWidth,height:current.offsetHeight,
  distance:current.parentElement.clientWidth-current.offsetLeft
 } : null;
 if (changed) clearPageMotion();
 document.querySelectorAll('.page').forEach(view => view.classList.toggle('hidden',view !== target));
 document.querySelectorAll('.nav').forEach(button => button.classList.toggle('active',button.dataset.page === id));
 document.querySelector('#screenshots-toggle')?.setAttribute('aria-pressed',String(id === 'screenshots'));
 document.querySelector('#trends-toggle')?.setAttribute('aria-expanded',String(id === 'trends'));
 if (!motion) return;
 if (exit) {
  leavingTrends = current;
  current.classList.add('trends-leaving');
  current.inert = true;
  current.style.inset = `${exit.top}px auto auto ${exit.left}px`;
  current.style.width = `${exit.width}px`;
  current.style.height = `${exit.height}px`;
  const animation = current.animate([
   {translate:exit.translate},
   {translate:`${exit.distance}px 0`}
  ],{duration:280,easing:'cubic-bezier(.42,0,.8,.6)'});
  pageTransition = animation;
  animation.onfinish = () => { if (pageTransition === animation) clearPageMotion(); };
  return;
 }
 if (id === 'trends') {
  pageTransition = target.animate([
   {translate:`${Math.min(target.offsetWidth,640)}px 0`},
   {translate:'none'}
  ],{duration:380,easing:'cubic-bezier(.22,.8,.24,1)'});
  return;
 }
 // Opacity below 1 makes the page a new backdrop root, so its glass
 // panels can no longer sample the launcher background during the slide.
 if (from >= 0 && to >= 0 && from !== to && target.animate) {
  const offset = id === 'screenshots' ? '0 -18px' : `${Math.sign(to - from) * 18}px 0`;
  pageTransition = target.animate([
   {translate:offset},
   {translate:'none'}
  ],{duration:185,easing:'cubic-bezier(.2,.75,.3,1)'});
 }
}
window.SintetPage = page;
window.SintetReturnToPage = () => page(lastPrimaryPage);
reduceMotion.addEventListener('change',event=>{if(event.matches) clearPageMotion()});
document.querySelectorAll('.nav').forEach(b=>b.onclick=()=>page(b.dataset.page));
document.addEventListener('keydown', event => {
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


