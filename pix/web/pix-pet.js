import {launcherPixTools,runPixAgent,createPixMemory} from './pix-agent.js';
import {createPixTaskStore} from './pix-task.js';
import {mountPix} from './pix-view.js';
import {pixNavigationIntent,pixNavigationLabel,openPixNavigation} from './pix-navigation.js';
import {createPixTaskAnimation,pixDepartures} from './pix-task-animation.js';
import {createPixBehaviour,pixLookTarget,PIX_MINIMIZED_NAP} from './pix-behaviour.js';

import {createPixElastic} from './pix-elastic.js';
import {createPixFreeFlow} from './pix-free-flow.js';

mountPix();

const root = document.querySelector('#pix-pet');
const toggle = document.querySelector('#pix-pet-enabled');
const quick = document.querySelector('#pix-quick');
const control = root.querySelector('.pix-model');
const form = root.querySelector('form');
const input = form.querySelector('input');
const sendButton = form.querySelector('button[type=submit]');
const reply = root.querySelector('.pix-reply');
const replyCard = reply.querySelector('.pix-reply-card');
const replyText = replyCard.querySelector('span');
const navChip = replyCard.querySelector('.pix-local-nav');
const conversation = replyCard.querySelector('.pix-conversation');
const messagesList = conversation.querySelector('ol');
let navTarget='', conversationTurns=[];
const announcement = root.querySelector('.pix-announcement');
const reduceMotion = matchMedia('(prefers-reduced-motion: reduce)');
const taskAnimation=createPixTaskAnimation();
let departureIndex=0,departing=false;
const frameInterval = 1000 / 60;
let model, frame = 0, revision = 0, nextFrameAt = 0;
let nativePet = false, viewportFrame = 0, inputFrame = 0, dragFrame = 0;
let sentViewport;
const elastic=createPixElastic();
let elasticFrame=0, sentElastic='0,0,0';
function applyElastic(xx,xy,yy){
 const args=[xx,xy,yy].map(v=>Math.round(v*10000)),key=args.join(',');
 if(key===sentElastic)return;
 sentElastic=key;
 if(nativePet)void window.go.main.App.PixDeform?.(...args)?.catch(()=>{});
 else model?.deform(...args.map(v=>v/10000));
}
function drawElastic(now){
 elasticFrame=0;
 if(reduceMotion.matches||!featuresVisible()){resetElastic();return;}
 const result=elastic.tick(now);
 applyElastic(...result.matrix);
 if(result.moving)elasticFrame=requestAnimationFrame(drawElastic);
}
function kickElastic(){
 if(!elasticFrame&&!reduceMotion.matches)elasticFrame=requestAnimationFrame(drawElastic);
}
function resetElastic(){
 cancelAnimationFrame(elasticFrame);
 elasticFrame=0;
 elastic.reset();
 applyElastic(0,0,0);
}
function measureDrag(){
 const now=performance.now();
 elastic.tick(now);
 elastic.push(x,y,now);
 kickElastic();
}
let viewportSequence = Math.floor(performance.timeOrigin * 1024);
let rotateX = 0, rotateY = 0;
let x, y, gesture, suppressClick = false, placed = false;
let replyTimer;
const behaviour=createPixBehaviour(performance.now());
let behaviourTimer=0, musicTimer=0, musicBusy=false, musicWanted=false;
let trackingUntil=0,lastLookAt=0,gazeX=0,gazeY=0,lastAutoClip='Idle',directUntil=0;
let music=false, sleeping=false, waking=false, pointer=null, notes, notesLoading, notesAvailable=true;
const noteLayer=root.querySelector('.pix-music-notes');
let minimizedAt=null,restoredAfter=0,musicBaseline=false;
function onPixWindowState(minimized,value){
 if(minimized){
  minimizedAt=Number.isFinite(value)&&value>0?value:Date.now();
  restoredAfter=0;
  leaveLook();
  resetElastic();
 }else{
  restoredAfter=Math.max(restoredAfter,Number.isFinite(value)?value:Math.max(0,Date.now()-(minimizedAt??Date.now())));
  minimizedAt=null;
  if(restoredAfter>=PIX_MINIMIZED_NAP)musicBaseline=true;
 }
 if(behaviourTimer)behaviourTick();
 if(!minimized&&musicWanted)void pollMusic();
}
const nativeWindowEvents=typeof window.runtime?.EventsOn==='function';
if(nativeWindowEvents)window.runtime.EventsOn('sintet:pix-window',onPixWindowState);
else document.addEventListener('visibilitychange',()=>onPixWindowState(document.hidden));
function syncNotes(){
 const active=music&&!sleeping&&!waking&&featuresVisible();
 root.toggleAttribute('data-music',active);
 if(notes)notes.setActive(active,reduceMotion.matches);
 if(!active||notes||notesLoading||!notesAvailable)return;
 notesLoading=import('./pix-notes.js')
  .then(({createMusicNotes})=>{
   notes=createMusicNotes(noteLayer);
   syncNotes();
  })
  .catch(()=>{notesAvailable=false;})
  .finally(()=>{notesLoading=null;});
}
reduceMotion.addEventListener('change',()=>{syncNotes();if(reduceMotion.matches)resetElastic();});
function featuresVisible(){
 return minimizedAt===null && !root.hidden && !control.disabled && !document.hidden && document.hasFocus() && !document.querySelector('dialog:modal');
}
function setMusic(active) {
 if(music===active)return;
 music=active;
 syncNotes();
}
async function pollMusic(){
 if(musicBusy)return;
 const api=window.go?.main?.App;
 if(!api?.PixMusicPlaying)return;
 musicBusy=true;
 const wanted=musicWanted;
 try{
  const playing=await api.PixMusicPlaying(wanted);
  if(musicWanted===wanted){
   setMusic(wanted&&playing===true);
   if(wanted&&musicBaseline&&minimizedAt===null&&behaviourTimer){
    behaviourTick();
    musicBaseline=false;
   }
  }
 }catch{/* A failed poll is not a media pause. */}
 finally{
  musicBusy=false;
  if(musicWanted!==wanted)void pollMusic();
 }
}
function watchMusic(active) {
 if(musicWanted===active)return;
 musicWanted=active;
 clearInterval(musicTimer);
 musicTimer=active?setInterval(pollMusic,1350):0;
 if(!active)setMusic(false);
 void pollMusic();
}
function setLook(x,y){
 if(x===gazeX&&y===gazeY)return;
 gazeX=x;gazeY=y;
 if(nativePet)void window.go.main.App.PixLook?.(x,y)?.catch(()=>{});
 else model?.look(x/1000,y/1000);
}
function clearLook(){
 trackingUntil=0;
 setLook(0,0);
}
function touched(){
 const now=performance.now();
 behaviour.touch(now);
 directUntil=now+1400;
 clearLook();
}
function behaviourTick(){
 const now=performance.now(),visible=featuresVisible();
 watchMusic(!root.hidden&&!control.disabled);
 const holding=Boolean(gesture)||root.classList.contains('pix-open')||['thinking','progress'].includes(reply.dataset.stage)||now<directUntil;
 const blocked=!visible||holding||reduceMotion.matches;
 const next=behaviour.step(now,{blocked,wakeBlocked:!visible,tracking:now<trackingUntil,music,reduced:reduceMotion.matches,
  minimizedFor:minimizedAt===null?null:Math.max(0,Date.now()-minimizedAt),restoredAfter,musicBaseline});
 restoredAfter=0;
 sleeping=Boolean(next.sleeping);
 waking=Boolean(next.waking);
 syncNotes();
 if(blocked||sleeping||waking)clearLook();
 else if(pointer)lookAtPointer();
 if(music&&!sleeping&&!waking&&visible)noteLayer.style.setProperty('--note-top',Math.max(-51,4-control.getBoundingClientRect().top)+'px');
 const taskClip=visible&&!sleeping&&!waking&&!gesture?taskAnimation.clip(now,reduceMotion.matches):null;
 const clip=taskClip||next.clip;
 if(clip!==lastAutoClip){
  lastAutoClip=clip;
  playPix(clip);
 }
 if(!taskClip&&next.expression)playPix(next.expression);
}
function startBehaviour(){
 if(!behaviourTimer)behaviourTimer=setInterval(behaviourTick,125);
 behaviour.touch(performance.now());
 behaviourTick();
}
function stopBehaviour(){
 clearInterval(behaviourTimer);
 behaviourTimer=0;
 clearLook();watchMusic(false);
 lastAutoClip='Idle';
}
function lookAtPointer(){
 const target=pixLookTarget(pointer.x,pointer.y,control.getBoundingClientRect(),
  {width:document.documentElement.clientWidth,height:document.documentElement.clientHeight});
 if(target)setLook(target.x,target.y);
 else leaveLook();
}
function leaveLook(){
 pointer=null;
 clearLook();
}
document.addEventListener('pointermove',event=>{
 if(event.pointerType==='touch')return;
 pointer={x:event.clientX,y:event.clientY};
 const now=performance.now();
 if(now-lastLookAt<37||!featuresVisible()||reduceMotion.matches||
  sleeping||waking||gesture||root.classList.contains('pix-open')||['thinking','progress'].includes(reply.dataset.stage)||now<directUntil)return;
 lastLookAt=now;
 behaviour.motion(now);
 trackingUntil=now+2300;
 lookAtPointer();
},{passive:true,capture:true});
document.documentElement.addEventListener('pointerleave',leaveLook);
document.addEventListener('pointercancel',leaveLook);
window.addEventListener('blur',()=>{leaveLook();resetElastic();syncNotes();});


try {
 const position = JSON.parse(storage.get('pix.position','null'));
 if (position && Number.isFinite(position.x) && Number.isFinite(position.y)) { ({x,y}=position); placed=true; }
} catch { /* Use the default corner. */ }

function nativeViewport(enabled, force = false) {
 const rect = control.getBoundingClientRect(), ratio = window.devicePixelRatio || 1;
 const visible = enabled && !document.hidden && !document.querySelector('dialog:modal');
 const args = [Math.round(rect.left*ratio), Math.round(rect.top*ratio),
  Math.round(rect.width*ratio), enabled, visible, reduceMotion.matches];
 const next = args.join(':');
 if (!force && sentViewport===next) return Promise.resolve(true);
 sentViewport=next;
 return window.go.main.App.SetPixViewport(++viewportSequence,...args).catch(error=>{
  if (sentViewport===next) sentViewport=undefined;
  throw error;
 });
}

function syncNativeViewport() {
 if (!nativePet || viewportFrame) return;
 viewportFrame = requestAnimationFrame(()=>{
  viewportFrame = 0;
  if (nativePet) void nativeViewport(true).catch(()=>{});
 });
}

function syncNativeVisibility() {
 if (nativePet) void nativeViewport(true).catch(()=>{});
}
function playPix(name) {
 if (nativePet) void window.go.main.App.PixSetState?.(name)?.catch(()=>{});
 else model?.play(name,reduceMotion.matches);
}
function react() {
 if (nativePet) void window.go.main.App.PixInput(0,0,true);
 else model?.react();
}

function rotate(dx,dy) {
 if (!nativePet) { model?.rotate(dx,dy); return; }
 rotateX += dx;
 rotateY += dy;
 if (inputFrame) return;
 inputFrame = requestAnimationFrame(()=>{
  inputFrame = 0;
  const dx = Math.round(rotateX), dy = Math.round(rotateY);
  rotateX -= dx;
  rotateY -= dy;
  if (nativePet && (dx || dy)) void window.go.main.App.PixInput(dx,dy,false);
 });
}

function layout() {
 const margin = 12;
 const maxX = Math.max(0,innerWidth-root.offsetWidth);
 const maxY = Math.max(0,innerHeight-root.offsetHeight);
 if(!placed){
  // Leave the launch bar and its actions clear on smaller windows.
  x=maxX-22;
  y=maxY-Math.min(146,Math.max(42,innerHeight/2-280));
 }
 x = Math.max(0,Math.min(maxX,x));
 y = Math.max(0,Math.min(maxY,y));
 root.style.left = x+'px';
 root.style.top = y+'px';
 const panelEdge = form.offsetWidth/2+margin;
 const panelCenter = Math.max(panelEdge,Math.min(innerWidth-panelEdge,x+root.offsetWidth/2));
 form.style.left = (panelCenter-x)+'px';
 const below = maxY-y;
 const entryAbove = below<form.offsetHeight+margin && y>below;
 root.classList.toggle('pix-panel-above',entryAbove);
 const availableAbove=y-(entryAbove?62:16)-margin;
 const availableBelow=below-(entryAbove?16:62)-margin;
 const replyAbove=availableAbove>=availableBelow;
 reply.classList.toggle('pix-reply-above',replyAbove);
 reply.classList.toggle('pix-reply-with-entry',replyAbove===entryAbove);
 reply.style.setProperty('--pix-reply-max', Math.max(48,replyAbove?availableAbove:availableBelow)+'px');
 const replyEdge = replyCard.offsetWidth/2+margin;
 const replyCenter = Math.max(replyEdge,Math.min(innerWidth-replyEdge,x+root.offsetWidth*.72));
 reply.style.setProperty('--pix-reply-x',(replyCenter-x)+'px');
 reply.style.setProperty('--pix-trail-x',(x+root.offsetWidth*.64-replyCenter)+'px');
 syncNativeViewport();
}

function clearReply() {
 clearTimeout(replyTimer);
 delete reply.dataset.stage;
 reply.removeAttribute('data-error');
 replyText.textContent = '';
 announcement.textContent = '';
 navTarget='';
 navChip.hidden=true;
}
const accessDialog=document.querySelector('#pix-access-dialog');
const accessStatus=document.querySelector('#pix-access-description');
const accessSupport=document.querySelector('#pix-access-support');
const translate=key=>window.SintetText?.translate(key)||key;
const freeAccountID=()=>{
 const identity=window.SintetIdentity?.current();
 return identity?.provider==='sintet'&&identity.account?.id||'';
};
const freeFlow=createPixFreeFlow(accessDialog,{
 reduceMotion,translate,accountID:freeAccountID,
 claim:async(account,ageConfirmed,termsAccepted)=>{
  const api=window.go?.main?.App;
  if(typeof api?.ClaimPixFree!=='function')throw Error('PIX Free reservation bridge unavailable');
  const reservation=await api.ClaimPixFree(account,ageConfirmed,termsAccepted);
  if(reservation?.reserved===true&&reservation.accessGranted===false&&freeAccountID()===account){
   window.dispatchEvent(new CustomEvent('sintet:pix-free-reservation',{detail:{accountID:account,reservation}}));
  }
  return reservation;
 },
});
const testerID=()=>{
 const identity=window.SintetIdentity?.current(), profile=window.SintetLobbyProfile;
 return identity?.provider==='sintet' && !!identity.account?.id && identity.account.id===profile?.id &&
  Array.isArray(profile.badges) && profile.badges.includes('tester') ? identity.account.id : '';
};
const activeTester=()=>!!testerID();
let visibleTester=testerID(), pendingChat;
const actionMemory=createPixMemory();
function resetChat(){
 pendingChat?.abort();
 taskAnimation.reset();
 pendingChat=undefined;
 conversationTurns=[];
 conversation.open=false;
 renderConversation();
 sendButton.disabled=false;
 form.removeAttribute('aria-busy');
 clearReply();
}
const chatErrorMessages={
 pix_chat_session:'Войдите в Sintet ID заново, чтобы написать Пиксу.',
 pix_chat_tester_denied:'Для этого аккаунта чат PIX недоступен.',
 pix_chat_rate_limited:'Слишком много сообщений. Попробуйте чуть позже.',
 pix_chat_timeout:'Пикс отвечает дольше обычного. Попробуйте ещё раз чуть позже.',
 pix_chat_unavailable:'Не удалось получить ответ Пикса. Попробуйте чуть позже.',
 pix_chat_rate_check:'Не удалось проверить лимит сообщений PIX. Попробуйте чуть позже.',
 pix_chat_session_check:'Не удалось проверить сессию Sintet ID. Попробуйте чуть позже.',
 pix_chat_entitlement_check:'Не удалось проверить доступ к чату PIX. Попробуйте чуть позже.',
 pix_chat_model_backend:'Сервис ответов PIX временно недоступен. Попробуйте чуть позже.',
 pix_chat_model_output:'Пикс получил пустой или некорректный ответ. Попробуйте переформулировать вопрос.',
};
function showChatError(error){
 const code=typeof error==='string'?error:error?.message;
 const message=Object.hasOwn(chatErrorMessages,code)?chatErrorMessages[code]:chatErrorMessages.pix_chat_unavailable;
 showChatReply(translate(message),false,true);
}
function boundedVisibleTurns(turns){
 return turns.slice(-4).map(({role,content})=>({role,content:Array.from(content.trim()).slice(0,500).join('')}));
}
function renderConversation(){
 messagesList.replaceChildren(...conversationTurns.map(({role,content})=>{
  const item=document.createElement('li'), speaker=document.createElement('strong');
  speaker.textContent=role==='user'?translate('Вы'): 'PIX';
  item.append(speaker,document.createTextNode(' '+content));
  return item;
 }));
 conversation.hidden=!conversationTurns.length;
}
function showNavigationOffer(target){
 showChatReply(translate('Нажмите кнопку, чтобы открыть раздел.'),true);
 navTarget=target;
 navChip.textContent=translate('Открыть')+': '+translate(pixNavigationLabel(target));
 navChip.hidden=false;
}
navChip.addEventListener('click',()=>{
 if(!petEnabled||!activeTester()||form.inert||!navTarget)return;
 const target=navTarget;
 if(openPixNavigation(target)){
  setPanel(false);
 }else showChatReply(translate('Не удалось открыть раздел.'));
});
conversation.addEventListener('toggle',()=>{if(!root.hidden)layout()});
function showChatReply(text,keep=false,isError=false){
 clearReply();
 reply.toggleAttribute('data-error',isError);
 reply.dataset.stage='read';
 replyText.textContent=announcement.textContent=text;
 layout();
 if(!keep&&!conversationTurns.length)replyTimer=setTimeout(clearReply,Math.max(7000,Math.min(30000,text.length*58)));
}
function syncAccessCopy(){
 accessStatus.textContent=translate('Система ещё в стадии разработки. Если считаете это ошибкой, напишите нам.');
}
function showAccess(){
 syncAccessCopy();
 freeFlow.show();
}
document.querySelector('#pix-access-dismiss').addEventListener('click',()=>freeFlow.close());
accessSupport.addEventListener('click',()=>{
 freeFlow.close();
 document.querySelector('#community-discord')?.click();
});

function draw(now) {
 frame = 0;
 if (!model || root.hidden || document.hidden) return;
 if (now+.5 >= nextFrameAt) {
  model.draw(now,reduceMotion.matches);
  nextFrameAt = Math.max(nextFrameAt+frameInterval,now);
 }
 frame = requestAnimationFrame(draw);
}

function syncMotion() {
 cancelAnimationFrame(frame);
 nextFrameAt = 0;
 frame = model && !root.hidden && !document.hidden ? requestAnimationFrame(draw) : 0;
}
function setPanel(open,focus=false){
 open=!!(open&&petEnabled&&activeTester());
 root.classList.toggle('pix-open',open);
 form.inert=!open;
 control.setAttribute('aria-expanded',String(open));
 if(open&&focus)input.focus({preventScroll:true});
 if(!open){input.value='';resetChat();}
}
let petEnabled=false;
async function setEnabled(enabled,withExit=false) {
 const run = ++revision;
 enabled=enabled && activeTester();
 petEnabled=enabled;
 toggle.checked=enabled;
 quick?.setAttribute('aria-pressed',String(enabled));
 if (!enabled) {
  setPanel(false);
  taskAnimation.reset();
  if(withExit&&!reduceMotion.matches&&featuresVisible()&&(nativePet||model)){
   departing=true;
   control.disabled=true;
   stopBehaviour();
   const [clip,duration]=pixDepartures[departureIndex++%pixDepartures.length];
   playPix(clip);
   await new Promise(resolve=>setTimeout(resolve,duration));
   if(run!==revision)return;
   departing=false;
  }
  cancelAnimationFrame(viewportFrame);
  cancelAnimationFrame(inputFrame);
  cancelAnimationFrame(dragFrame);
  viewportFrame = inputFrame = dragFrame = rotateX = rotateY = 0;
  resetElastic();
  stopBehaviour();
  playPix('Idle');
  nativePet = false;
  if (window.go?.main?.App?.SetPixViewport) void nativeViewport(false,true).catch(()=>{});
  root.hidden = true;
  syncMotion();
  clearReply();
  model?.dispose();
  model = undefined;
  return;
 }
 if(departing&&(nativePet||model)){
  departing=false;
  control.disabled=false;
  taskAnimation.appear(performance.now());
  startBehaviour();
  return;
 }
 root.hidden = false;
 layout();
 control.disabled = true;
 if (window.go?.main?.App?.SetPixViewport) {
  let started = false;
  try { started = await nativeViewport(true,true); } catch { /* Fall back if OpenGL is unavailable. */ }
  if (run !== revision) return;
  if (started) {
   nativePet = true;
   control.disabled = false;
   control.replaceChildren();
   syncNativeViewport();
   taskAnimation.appear(performance.now());
   startBehaviour();
   return;
  }
 }
 const canvas = document.createElement('canvas');
 canvas.setAttribute('aria-hidden','true');
 control.replaceChildren(canvas);
 try {
  const {createPet} = await import('./pix-model.js');
  if (run !== revision) return;
  const pet = await createPet(canvas);
  if (run !== revision) {pet.dispose();return;}
  model = pet;
  control.disabled = false;
  syncMotion();
  taskAnimation.appear(performance.now());
  startBehaviour();
 } catch {
  if (run !== revision) return;
  toggle.checked = false;
  void setEnabled(false);
  window.toast?.(window.SintetText?.translate('Не удалось загрузить PIX') || 'Не удалось загрузить PIX');
 }
}
control.addEventListener('pointerdown',event=>{
 if (sleeping || waking || gesture || ![0,2].includes(event.button)) return;
 touched();
 behaviourTick();
 gesture = {id:event.pointerId,startX:event.clientX,startY:event.clientY,lastX:event.clientX,lastY:event.clientY,x,y,rotate:event.button===2||event.shiftKey,moved:false};
 if(!gesture.rotate&&!reduceMotion.matches)elastic.begin(x,y,performance.now());
 control.setPointerCapture(event.pointerId);
});
control.addEventListener('pointermove',event=>{
 if (gesture?.id !== event.pointerId) return;
 const {clientX,clientY} = event;
 if (!gesture.moved && Math.hypot(clientX-gesture.startX,clientY-gesture.startY)<5) return;
 gesture.moved = true;
 if (gesture.rotate) rotate(clientX-gesture.lastX,clientY-gesture.lastY);
 else {
  placed = true;
  x = gesture.x+clientX-gesture.startX;
  y = gesture.y+clientY-gesture.startY;
  if (!dragFrame) dragFrame = requestAnimationFrame(()=>{
   dragFrame = 0;
   layout();
   syncNativeVisibility();
   if(!reduceMotion.matches)measureDrag();
  });
 }
 gesture.lastX = clientX;
 gesture.lastY = clientY;
});
function endGesture(event) {
 if (gesture?.id !== event.pointerId) return;
 suppressClick = gesture.moved || gesture.rotate;
 if (gesture.moved && !gesture.rotate) {
  const finalMove=Boolean(dragFrame);
  cancelAnimationFrame(dragFrame);
  dragFrame = 0;
  layout();
  syncNativeVisibility();
  if(finalMove&&!reduceMotion.matches)measureDrag();
  storage.set('pix.position',JSON.stringify({x,y}));
  if(!reduceMotion.matches){
   const now=performance.now();
   const face=elastic.end(now);
   kickElastic();
   if(event.type==='pointerup'){touched();if(face)playPix(face);}

  }
 }else if(!gesture.rotate)elastic.end(performance.now());
 gesture = undefined;
 if (suppressClick) setTimeout(()=>{suppressClick=false;},0);
}
control.addEventListener('pointerup',endGesture);
control.addEventListener('pointercancel',endGesture);
control.addEventListener('lostpointercapture',endGesture);
control.addEventListener('contextmenu',event=>event.preventDefault());
control.addEventListener('click',()=>{
 if (!petEnabled || waking || suppressClick) return;
 if (!activeTester())return showAccess();
 if (sleeping) {
  if(behaviour.poke(performance.now(),reduceMotion.matches))behaviourTick();
  return;
 }
 touched();
 behaviourTick();
 react();
 const open=!root.classList.contains('pix-open');
 setPanel(open,open);
});
// Do not turn screenshot shortcuts (Win+Shift+S etc.) into a visible PIX focus indicator.
let pendingTab=false;
document.addEventListener('keydown',event=>{
 if(event.key==='Tab'&&!event.metaKey&&!event.ctrlKey&&!event.altKey){
  pendingTab=true;
  setTimeout(()=>{pendingTab=false;},0);
 }
},true);
control.addEventListener('focus',()=>root.toggleAttribute('data-keyboard-focus',pendingTab));
control.addEventListener('blur',()=>root.removeAttribute('data-keyboard-focus'));
control.addEventListener('pointerdown',()=>root.removeAttribute('data-keyboard-focus'));
root.addEventListener('keydown',event=>{
 if (event.key === 'Escape' && root.classList.contains('pix-open')) {
  if(document.querySelector('dialog:modal'))return;
  event.preventDefault();
  event.stopPropagation();
  setPanel(false);
  control.focus();
 } else if (!sleeping && !waking && event.target === control && ['ArrowLeft','ArrowRight','ArrowUp','ArrowDown'].includes(event.key)) {
  event.preventDefault();
  event.stopPropagation();
  rotate(event.key==='ArrowLeft'?-12:event.key==='ArrowRight'?12:0,event.key==='ArrowUp'?-12:event.key==='ArrowDown'?12:0);
 }
});
const quickGestures=new Map([['танцуй','dance'],['станцуй','dance'],['потанцуй','dance'],['dance','dance'],['подмигни','wink'],['поздоровайся','greet'],['засмейся','giggle']]);
function cleanReply(text){
 if(typeof text!=='string')return '';
 const plain=text.replace(/<think>[^]*?(?:<\/think>|$)/gi,'').trim();
 if(/^(?:[{}]|```json|<\|)|<tool_call>|"tool_calls"\s*:/i.test(plain))return '';
 return plain.replace(/\*\*([^*]+)\*\*/g,'$1');
}
form.addEventListener('submit',async event=>{
 event.preventDefault();
 const account=testerID(), message=input.value.trim();
 if(!petEnabled||!account||form.inert||!message||pendingChat)return;
 const command=message.replace(/^(?:пикс|pix)[,!: ]+\s*/iu,'').trim();
 const target=pixNavigationIntent(command);
 if(target){
  input.value='';
  if(openPixNavigation(target))setPanel(false);
  else showNavigationOffer(target);
  return;
 }
 const simple=command.toLowerCase().replace(/[!.]+$/,'').trim();
 const gesture=quickGestures.get(simple);
 if(gesture){
  input.value='';clearReply();
  taskAnimation.gesture(gesture,performance.now(),false);
  return;
 }
 if(/^(?:запусти (?:игру|майн|майнкрафт|minecraft)|launch minecraft|play minecraft)$/.test(simple)){
  input.value='';
  if(!document.querySelector('dialog:modal')&&window.SintetLauncher?.playInstalled?.())setPanel(false);
  else showChatReply('Запуск недоступен. Выбери установленную сборку.');
  return;
 }
 const api=window.go?.main?.App;
 const request=new AbortController();
 pendingChat=request;
 sendButton.disabled=true;
 form.setAttribute('aria-busy','true');
 input.value='';
 clearReply();
 const current=()=>pendingChat===request&&testerID()===account&&petEnabled&&!form.inert;
 try{
  const progress=(phrase,stage='work')=>{
   if(!current())return;
   showChatReply(translate(phrase),true);
   taskAnimation.phase(stage);
  };
  progress('Разбираюсь…','thinking');
  const execute=launcherPixTools(api,request.signal,progress,current,actionMemory,{},createPixTaskStore(localStorage,account));
  let outcome;
  let text=await runPixAgent({
   signal:request.signal,progress,execute,
   decide:async steps=>{
    if(!current())return {};
    return api.PixAgent(account,message,conversationTurns,JSON.stringify(steps));
   },
   onResult:result=>{outcome=result;}
  });
  if(!current())return;
  taskAnimation.reset();
  if(outcome?.status==='animated')taskAnimation.gesture(outcome.gesture,performance.now(),false);
  if(['failed','unavailable','unsupported','blocked','interrupted_unverified'].includes(outcome?.status))text='Не удалось выполнить действие. Проверь выбранную сборку и доступность раздела.';
  text=cleanReply(text);
  if(typeof text!=='string'||!text.trim())throw Error('Invalid PIX reply');
  conversationTurns=boundedVisibleTurns([...conversationTurns,{role:'user',content:message},{role:'assistant',content:text.trim()}]);
  renderConversation();
  showChatReply(text.trim());
 }catch(error){
  if(current()){taskAnimation.reset();showChatError(error);}
 }finally{
  if(pendingChat===request){
   pendingChat=undefined;
   sendButton.disabled=false;
   form.removeAttribute('aria-busy');
  }
 }
});
function requestToggle(enabled){
 if(!activeTester()){
  toggle.checked=false;
  showAccess();
  return;
 }
 storage.set('pix.enabled',String(enabled));
 void setEnabled(enabled,true);
}
function reconcileAccess(){
 const account=testerID();
 if(account!==visibleTester){
  actionMemory.clear();
  visibleTester=account;
  setPanel(false);
 }
 const allowed=!!account;
 if(allowed&&accessDialog.open)freeFlow.close();
 else freeFlow.reconcileIdentity();
 const shouldEnable=allowed && storage.get('pix.enabled','false')==='true';
 if(petEnabled!==shouldEnable)void setEnabled(shouldEnable);
 if(quick){
  quick.setAttribute('aria-controls',allowed?'pix-pet':'pix-access-dialog');
  if(allowed)quick.removeAttribute('aria-haspopup');
  else quick.setAttribute('aria-haspopup','dialog');
 }
}
toggle.addEventListener('change',()=>requestToggle(toggle.checked));
if(quick){
 quick.hidden=false;
 quick.addEventListener('click',()=>requestToggle(!petEnabled));
}
window.addEventListener('sintet:identity',reconcileAccess);
window.addEventListener('sintet:lobby-profile',reconcileAccess);
window.addEventListener('resize',()=>{if (!root.hidden) layout();});
document.addEventListener('visibilitychange',()=>{
 syncMotion();
 syncNativeVisibility();
 if(behaviourTimer)behaviourTick();
});
window.addEventListener('focus',syncNativeVisibility);
window.addEventListener('pageshow',syncNativeVisibility);
reduceMotion.addEventListener('change',syncNativeVisibility);
new MutationObserver(syncNativeVisibility).observe(document.body,{subtree:true,attributes:true,attributeFilter:['open']});
reconcileAccess();
