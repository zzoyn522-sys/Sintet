(() => {
 const dialog=document.querySelector('#account-dialog'),trigger=document.querySelector('#account-button'),status=document.querySelector('#account-status');
 let account=null,provider='sintet',accountError='';
 const pixFreeTitle=document.querySelector('#account-title');
 const pixFreeAccount=()=>provider==='sintet'&&typeof account?.id==='string'?account.id:'';
 let pixFreeIdentity='',pixFreeReservation=null,pixFreeRead=null,pixFreeCheckedAt=-Infinity;
 function pixFreeReceipt(value){
  if(!value||typeof value.reserved!=='boolean'||value.accessGranted!==false)return null;
  const validDate=date=>date===null||(typeof date==='string'&&Number.isFinite(Date.parse(date)));
  if(!validDate(value.startsAt)||!validDate(value.endsAt)||(value.startsAt===null)!==(value.endsAt===null)||
     (value.startsAt!==null&&Date.parse(value.endsAt)<=Date.parse(value.startsAt)))return null;
  return {reserved:value.reserved,startsAt:value.startsAt,endsAt:value.endsAt,accessGranted:false};
 }
 function renderPixFree(){
  const id=pixFreeAccount();
  window.SintetPixFreeBadge?.render(pixFreeTitle,id&&id===pixFreeIdentity?pixFreeReservation:null);
 }
 function syncPixFreeIdentity(){
  const id=pixFreeAccount();
  if(id===pixFreeIdentity)return;
  // Only cache the active account. Switching away invalidates even a pending
  // response for this account if the user switches back before it arrives.
  pixFreeIdentity=id;pixFreeReservation=null;pixFreeRead=null;pixFreeCheckedAt=-Infinity;
  renderPixFree();
  if(dialog.open&&id)void refreshPixFreeStatus();
 }
 async function refreshPixFreeStatus(){
  const id=pixFreeAccount(),api=window.go?.main?.App;
  if(!dialog.open||!id||id!==pixFreeIdentity||pixFreeRead||performance.now()-pixFreeCheckedAt<30000||
     typeof api?.PixFreeStatus!=='function')return;
  const request={id};pixFreeRead=request;
  let result=null;
  try{result=pixFreeReceipt(await api.PixFreeStatus(id));}catch{/* No unverified status badge. */}
  if(pixFreeRead!==request||pixFreeAccount()!==id||pixFreeIdentity!==id)return;
  pixFreeRead=null;
  pixFreeReservation=result?.reserved?result:null;
  pixFreeCheckedAt=result?performance.now():-Infinity;
  renderPixFree();
 }
 window.addEventListener('sintet:pix-free-reservation',event=>{
  const id=pixFreeAccount(),result=pixFreeReceipt(event.detail?.reservation);
  if(!id||id!==pixFreeIdentity||id!==event.detail?.accountID||!result?.reserved)return;
  // The successful Claim response is newer than any status GET already in
  // flight. Supersede that request rather than letting it erase the reserve.
  pixFreeRead=null;pixFreeReservation=result;pixFreeCheckedAt=performance.now();
  renderPixFree();
 });
 const defaultAvatar='assets/brand/default-avatar.webp';
 let badgeCatalog=new Map(),badgeCatalogSnapshot='',badgeCatalogRequest=0;
 const translate=value=>window.SintetText?.translate(value)??value;
 let badgeHint,badgeHintTimer,activeBadgeHint;
 function badgeHintDescription(id){
  if(id.startsWith('service-'))return 'Достижение за стаж в Sintet';
  if(id.startsWith('minecraft-hours-'))return 'Достижение за время в Minecraft';
  if(id.startsWith('launcher-hours-'))return 'Достижение за время в лаунчере';
  return 'Значок профиля Sintet';
 }
 function closeBadgeHint(image){
  clearTimeout(badgeHintTimer);badgeHintTimer=undefined;
  if(image&&activeBadgeHint!==image)return;
  activeBadgeHint?.removeAttribute('aria-describedby');
  if(badgeHint?.matches(':popover-open'))badgeHint.hidePopover();
  activeBadgeHint=undefined;
 }
 function showBadgeHint(image,item,delay=420){
  clearTimeout(badgeHintTimer);
  badgeHintTimer=setTimeout(()=>{
   if(!image.isConnected)return;
   badgeHint??=(()=>{const node=document.createElement('div');node.id='account-badge-hint';node.className='account-badge-hint';node.setAttribute('popover','manual');node.setAttribute('role','tooltip');document.body.append(node);return node})();
   const previous=activeBadgeHint;
   if(previous&&previous!==image)previous.removeAttribute('aria-describedby');
   const title=document.createElement('strong');title.textContent=translate(item.label);
   const detail=document.createElement('span');detail.textContent=translate(badgeHintDescription(item.id));
   badgeHint.replaceChildren(title,detail);
   if(!badgeHint.matches(':popover-open'))badgeHint.showPopover();
   activeBadgeHint=image;image.setAttribute('aria-describedby',badgeHint.id);
   const rect=image.getBoundingClientRect(),width=badgeHint.offsetWidth,height=badgeHint.offsetHeight;
   const left=Math.max(10,Math.min(rect.left+rect.width/2-width/2,innerWidth-width-10));
   const below=rect.bottom+8,top=below+height<=innerHeight-10?below:Math.max(10,rect.top-height-8);
   badgeHint.style.left=`${left}px`;badgeHint.style.top=`${top}px`;
   badgeHintTimer=undefined;
  },delay);
 }
 async function refreshBadges(force=false){
  const request=++badgeCatalogRequest;
  try{
   const response=await fetch('https://sintet-identity.zzoyn522.workers.dev/api/profile-badges',force?{cache:'no-store'}:undefined);
   if(!response.ok)return;
   const {items}=await response.json();
   if(request!==badgeCatalogRequest||!Array.isArray(items))return;
   const next=new Map();
   for(const item of items.slice(0,256)){
    if(!item||typeof item.id!=='string'||!/^[a-z0-9][a-z0-9-]{0,39}$/.test(item.id)||
       typeof item.label!=='string'||item.label.length>80||typeof item.png!=='string'||
       item.png.length>32000||!/^iVBORw0KGgo[A-Za-z0-9+/]*={0,2}$/.test(item.png))continue;
    next.set(item.id,{id:item.id,src:'data:image/png;base64,'+item.png,label:item.label});
   }
   const snapshot=JSON.stringify([...next]);
   if(snapshot===badgeCatalogSnapshot)return;
   badgeCatalogSnapshot=snapshot;
   badgeCatalog=next;
   window.dispatchEvent(new Event('sintet:profile-badges'));
  }catch{ /* Keep the last catalog while the network is unavailable. */ }
 }
 function renderName(target,name,person){
  let label=target.firstElementChild;
  if(!label?.classList.contains('account-display-label')){
   label=document.createElement('span');
   label.className='account-display-label';
   target.classList.add('account-display-name');
   target.replaceChildren(label);
  }
  if(label.textContent!==name)label.textContent=name;
  const badges=Array.isArray(person?.badges)?person.badges:[];
  const wanted=[...new Set(badges)].filter(id=>badgeCatalog.has(id));
  const current=[...target.querySelectorAll('.account-role-badge')];
  if(current.length===wanted.length&&current.every((image,i)=>{
   const item=badgeCatalog.get(wanted[i]);
   return image.dataset.badge===wanted[i]&&image.getAttribute('src')===item.src;
  }))return;
  if(activeBadgeHint&&current.includes(activeBadgeHint))closeBadgeHint(activeBadgeHint);
  current.forEach(image=>image.remove());
  label.after(...wanted.map(id=>{
   const item=badgeCatalog.get(id);
   const image=document.createElement('img');
   image.className='account-role-badge';
   image.dataset.badge=id;
   image.src=item.src;
   image.alt=translate(item.label);
   image.tabIndex=0;
   image.setAttribute('aria-description',translate(badgeHintDescription(id)));
   image.addEventListener('mouseenter',()=>showBadgeHint(image,item));
   image.addEventListener('mouseleave',()=>{if(document.activeElement!==image)closeBadgeHint(image)});
   image.addEventListener('focus',()=>showBadgeHint(image,item,0));
   image.addEventListener('blur',()=>{if(!image.matches(':hover'))closeBadgeHint(image)});
   image.draggable=false;
   return image;
  }));
 }
 function showAvatar(target,name,url){
  if(!target)return;
  const initial=name[0]?.toUpperCase()||'P';
  url=url||defaultAvatar;
  if(target.querySelector('img')?.getAttribute('src')===url)return;
  const image=document.createElement('img');image.src=url;image.alt='';image.draggable=false;
  image.onerror=()=>{
   if(image.parentNode!==target)return;
   if(image.getAttribute('src')!==defaultAvatar) image.src=defaultAvatar;
   else target.textContent=initial;
  };
  target.replaceChildren(image);
 }
 const avatarRequests = new WeakMap();
 const avatarSources = new Map();
 function renderAvatar(target,name,url){
  if(!target)return;
  const resolver=window.go?.main?.App?.ResolveAvatar;
  if(!url||!resolver){
   avatarRequests.delete(target);
   showAvatar(target,name,url);
   return;
  }
  if(avatarRequests.get(target)?.url===url)return;
  const request={url,attempts:0};
  avatarRequests.set(target,request);
  showAvatar(target,name,'');
  async function resolve(){
   if(avatarRequests.get(target)!==request)return;
   request.attempts++;
   let task=avatarSources.get(url);
   if(!task){
    task=resolver(url);
    avatarSources.set(url,task);
    task.catch(()=>{if(avatarSources.get(url)===task)avatarSources.delete(url)});
   }
   try{
    const local=await task;
    if(avatarRequests.get(target)===request)showAvatar(target,name,local);
   }catch{
    if(avatarRequests.get(target)===request&&request.attempts<3)setTimeout(resolve,15000);
   }
  }
  void resolve();
 }
 const defaultGlow=['#a167b5','#9c5fb3','#78378c'];
 const avatarPalettes=new Map();
 let requestedAvatar;
 let avatarHighlight='#ffffff';
 const activity=document.querySelector('#account-activity');
 const settingsLink=document.querySelector('#account-web-settings');
 const content=document.querySelector('#account-dialog-content');
 const detailsToggle=document.createElement('button');
 detailsToggle.type='button';
 detailsToggle.id='account-details-toggle';
 detailsToggle.className='account-close';
 detailsToggle.hidden=true;
 detailsToggle.setAttribute('aria-label','О профиле');
 detailsToggle.setAttribute('aria-expanded','false');
 detailsToggle.setAttribute('aria-controls','account-details');
 detailsToggle.title='О профиле';
 detailsToggle.innerHTML='<span>О профиле</span><svg viewBox="0 0 24 24" aria-hidden="true"><rect x="3.5" y="5" width="17" height="14" rx="2.5"/><path d="M14 5v14M17 9h1m-1 4h1"/></svg>';
 const details=document.createElement('div');
 details.id='account-details';
 details.inert=true;
 details.setAttribute('aria-hidden','true');
 details.innerHTML=`<div class="account-details-inner">
  <section id="account-details-card" aria-labelledby="account-details-title">
   <header class="account-details-heading">
    <span class="account-details-mark"><img src="assets/brand/sintet-id-icon-light.svg" alt=""></span>
    <div><h2 id="account-details-title">О профиле</h2><p data-account-details-handle data-no-translate>Sintet ID</p></div>
    <dl class="account-details-facts" data-account-date-row hidden>
     <dt class="account-details-age-label">Возраст аккаунта</dt><dd data-account-age data-no-translate></dd>
     <dd class="account-details-registration"><span>В Sintet с</span> <time data-account-date data-no-translate></time></dd>
    </dl>
   </header>
   <div class="account-details-music" hidden></div>
   <div class="account-shortcuts">
    <button type="button" data-profile-target="wardrobe-toggle">Скин и плащ</button>
    <button type="button" data-profile-target="friends-toggle">Друзья</button>
   </div>
   <div class="account-details-average" hidden><span>В среднем за день в Minecraft</span><strong data-account-average data-no-translate></strong></div>
   <section class="account-details-section" aria-labelledby="account-milestones-title" hidden>
    <h3 id="account-milestones-title">Следующие значки</h3>
    <div class="account-milestones">
     <div data-time-milestone="minecraft" data-series="minecraft"><div class="account-details-stat"><span>Minecraft</span><strong data-no-translate></strong></div><progress max="1" aria-label="Прогресс значка Minecraft"></progress></div>
     <div data-time-milestone="launcher" data-series="launcher"><div class="account-details-stat"><span>Лаунчер</span><strong data-no-translate></strong></div><progress max="1" aria-label="Прогресс значка лаунчера"></progress></div>
    </div>
   </section>
   <div class="account-details-badges" hidden><h3>Значки профиля</h3><div></div></div>
   <button type="button" class="account-done account-details-settings">Настройки Sintet ID</button>
  </section>
 </div>`;
 const profileCard=document.createElement('div');
 profileCard.id='account-profile-card';
 profileCard.append(document.querySelector('#account-close'),detailsToggle,content);
 dialog.append(profileCard,details);
 for(const shortcut of details.querySelectorAll('[data-profile-target]')){
  const target=document.getElementById(shortcut.dataset.profileTarget);
  const icon=target.querySelector('svg')?.cloneNode(true);
  if(icon)shortcut.prepend(icon);
  shortcut.addEventListener('click',async()=>{
   await close();
   target.click();
  });
 }
 const detailsDate=details.querySelector('[data-account-date]');
 const detailsAge=details.querySelector('[data-account-age]');
 const average=details.querySelector('.account-details-average');
 const milestoneSection=details.querySelector('[aria-labelledby="account-milestones-title"]');
 const detailsBadges=details.querySelector('.account-details-badges');
 const detailsMusic=details.querySelector('.account-details-music');
 const minecraftTime=document.querySelector('#account-time-minecraft');
 const launcherTime=document.querySelector('#account-time-launcher');
 let detailBadgeKey='';
 let registrationDate=null;
 let activityAccount='',activityPending=false,activityTimer;
 let trackTimer,trackPending=false,trackKey='',trackDigest='',trackCover='',trackColors=[];
 const dayMs=86400000,hourMs=3600000;
 const timeMilestones=[24,100,500];

 let detailsAreOpen=false,detailsMotion=[];
 const canMoveDetails=()=>dialog.open&&!window.matchMedia?.('(prefers-reduced-motion: reduce)')?.matches&&typeof details.animate==='function';

 function stopDetailsMotion(){
  for(const animation of detailsMotion)animation.cancel();
  detailsMotion=[];
  dialog.removeAttribute('data-details-moving');
 }

 function moveDetails(open,settling=false){
  if(!canMoveDetails()){
   stopDetailsMotion();
   dialog.toggleAttribute('data-details-open',open);
   return;
  }
  const visible=dialog.hasAttribute('data-details-open');
  if(!open&&!visible)return;
  const desktop=window.matchMedia?.('(min-width: 801px)')?.matches;
  const sideShift=desktop?'translateX(-36px)':'translateY(-22px)';
  if(!open&&!settling){
   const {opacity,transform}=getComputedStyle(details);
   stopDetailsMotion();
   dialog.toggleAttribute('data-details-moving',true);
   const exit=details.animate([{opacity,transform},{opacity:0,transform:sideShift}],
    {duration:115,easing:'ease-in',fill:'both'});
   detailsMotion=[exit];
   exit.onfinish=()=>{if(detailsMotion[0]===exit)moveDetails(false,true)};
   return;
  }
  const previous=profileCard.getBoundingClientRect();
  const priorSideStyle=open&&visible?getComputedStyle(details):null;
  const sideOpacity=priorSideStyle?Number(priorSideStyle.opacity):0;
  const sideTransform=priorSideStyle?.transform;
  stopDetailsMotion();
  dialog.toggleAttribute('data-details-open',open);
  const next=profileCard.getBoundingClientRect();
  const x=previous.left-next.left,y=previous.top-next.top;
  const easing='cubic-bezier(.22,.74,.24,1)';
  dialog.toggleAttribute('data-details-moving',true);

  if(!open){
   // Remove the side pane first. The compact card is then the only painted
   // surface, and moving the outer dialog cannot enlarge its scroll area.
   if(Math.abs(x)+Math.abs(y)<1){stopDetailsMotion();return;}
   const settle=dialog.animate([{translate:x+'px '+y+'px'},{translate:'0px 0px'}],
    {duration:180,easing,fill:'both'});
   detailsMotion=[settle];
   settle.onfinish=()=>{if(detailsMotion[0]===settle)stopDetailsMotion()};
   return;
  }

  const timing={duration:245,easing,fill:'both'};
  const profile=profileCard.animate([
   {transform:'translate('+x+'px,'+y+'px)'},{transform:'none'},
  ],timing);
  const side=details.animate([
   {opacity:sideOpacity,transform:sideTransform||(visible?'none':sideShift)},
   {opacity:1,transform:'none'},
  ],{...timing,delay:35});
  detailsMotion=[profile,side];
  side.onfinish=()=>{if(detailsMotion[1]===side)stopDetailsMotion()};
 }
 window.matchMedia?.('(prefers-reduced-motion: reduce)')?.addEventListener?.('change',()=>{
  if(!detailsMotion.length)return;
  stopDetailsMotion();
  dialog.toggleAttribute('data-details-open',detailsAreOpen);
 });

 function setDetailsOpen(open){
  if(open&&detailsToggle.hidden)return;
  if(open===detailsAreOpen&&dialog.open)return;
  detailsAreOpen=open;
  if(!open&&details.contains?.(document.activeElement))detailsToggle.focus?.({preventScroll:true});
  detailsToggle.setAttribute('aria-expanded',String(open));
  details.setAttribute('aria-hidden',String(!open));
  details.inert=!open;
  moveDetails(open);
  if(open){
   const lobby=window.SintetLobbyProfile;
   syncDetails(lobby?.provider===provider&&lobby.id===account?.id?lobby:null);
   void refreshActivity();
   if(detailsAreOpen&&!trackTimer){
    void refreshProfileTrack();
    trackTimer=setInterval(refreshProfileTrack,1500);
   }
  }else{
   const wasReading=Boolean(trackTimer);
   clearInterval(trackTimer);trackTimer=undefined;
   applyProfileTrack(null);
   if(wasReading&&!trackPending)void window.go?.main?.App?.ProfileCurrentTrack?.(false,'').catch(()=>{});
  }
 }
 detailsToggle.addEventListener('click',()=>setDetailsOpen(!detailsAreOpen));
 details.querySelector('.account-details-settings').addEventListener('click',()=>settingsLink.click());

 function applyProfileTrack(track){
  if(track?.digest!==trackDigest){trackCover='';trackColors=[]}
  trackDigest=track?.digest||'';
  if(track?.cover){
   trackCover=track.cover;
   const colors=track.palette?.gradient;
   trackColors=colors?.length===3&&colors.every(color=>/^#[0-9a-f]{6}$/i.test(color))?colors:[];
  }
  const key=track?.title?JSON.stringify([track.title,track.artist,trackDigest]):'';
  if(key===trackKey)return;
  trackKey=key;
  detailsMusic.hidden=!key;
  detailsMusic.replaceChildren();
  if(!key)return;
  const card=window.SintetMusicCard(track,'Сейчас играет');
  if(trackCover){
   const image=card.querySelector('.presence-vinyl-cover');
   image.src=trackCover;
   image.hidden=false;
   card.classList.add('has-music-cover');
  }
  if(trackColors.length){
   trackColors.forEach((color,index)=>card.style.setProperty('--record-color-'+index,color));
   card.classList.add('has-record-palette');
  }
  detailsMusic.append(card);
 }
 async function refreshProfileTrack(){
  const api=window.go?.main?.App;
  if(!dialog.open||!detailsAreOpen||trackPending||!api?.ProfileCurrentTrack)return;
  const id=account?.id;
  trackPending=true;
  try{
   const track=await api.ProfileCurrentTrack(true,trackDigest);
   if(dialog.open&&detailsAreOpen&&account?.id===id)applyProfileTrack(track);
  }catch{
   applyProfileTrack(null);
  }finally{
   trackPending=false;
   if(!dialog.open||!detailsAreOpen)void api.ProfileCurrentTrack(false,'').catch(()=>{});
  }
 }

 function accountAge(date,now=new Date()){
  const lang=document.documentElement.lang;
  const unit=(value,name)=>new Intl.NumberFormat(lang,{style:'unit',unit:name,unitDisplay:'long'}).format(value);
  let months=(now.getUTCFullYear()-date.getUTCFullYear())*12+now.getUTCMonth()-date.getUTCMonth();
  const monthEnd=new Date(Date.UTC(now.getUTCFullYear(),now.getUTCMonth()+1,0)).getUTCDate();
  if(now.getUTCDate()<Math.min(date.getUTCDate(),monthEnd))months--;
  const years=Math.floor(Math.max(0,months)/12);
  const remainder=Math.max(0,months)%12;
  const parts=[years&&unit(years,'year'),remainder&&unit(remainder,'month')].filter(Boolean);
  return parts.length?parts.join(' · '):unit(Math.max(0,Math.floor((now-date)/dayMs)),'day');
 }
 function syncDetails(lobby){
  details.querySelector('[data-account-details-handle]').textContent=account?.handle?'@'+account.handle:'Sintet ID';
  const created=account?.created_at?new Date(account.created_at):null;
  registrationDate=created&&Number.isFinite(created.getTime())&&created<=new Date()?created:null;
  detailsDate.closest('dl').hidden=!registrationDate;
  if(registrationDate){
   detailsAge.textContent=accountAge(registrationDate);
   detailsDate.dateTime=registrationDate.toISOString();
   detailsDate.textContent=new Intl.DateTimeFormat(document.documentElement.lang,{dateStyle:'medium'}).format(registrationDate);
  }
  const badges=[...new Set(lobby?.badges||[])].filter(id=>badgeCatalog.has(id));
  const key=JSON.stringify([badges.map(id=>badgeCatalog.get(id)),document.documentElement.lang]);
  if(key===detailBadgeKey)return;
  detailBadgeKey=key;
  detailsBadges.hidden=!badges.length;
  detailsBadges.lastElementChild.replaceChildren(...badges.map(id=>{
   const item=badgeCatalog.get(id),image=document.createElement('img');
   image.src=item.src;
   image.alt=image.title=translate(item.label);
   return image;
  }));
 }

 function formatTime(milliseconds){
  const minutes=Math.floor(milliseconds/60000);
  return window.SintetLanguage?.formatDuration(minutes,{lessThanMinute:milliseconds>0&&minutes===0})??'–';
 }

 function renderActivityDetails(totals){
  if(!totals){
   average.hidden=milestoneSection.hidden=true;
   return;
  }
  const values={minecraft:Math.max(0,Number(totals?.minecraftMs)||0),launcher:Math.max(0,Number(totals?.launcherMs)||0)};
  const elapsed=registrationDate?(Date.now()-registrationDate.getTime())/dayMs:0;
  average.hidden=elapsed<1;
  if(!average.hidden){
   const daily=formatTime(values.minecraft/elapsed);
   const value=average.querySelector('strong');
   if(value.textContent!==daily)value.textContent=daily;
  }
  milestoneSection.hidden=false;
  const percent=new Intl.NumberFormat(document.documentElement.lang,{style:'percent'});
  for(const [kind,value] of Object.entries(values)){
   const milestone=details.querySelector('[data-time-milestone="'+kind+'"]');
   const targetHours=timeMilestones.find(hours=>value<hours*hourMs);
   const label=milestone.querySelector('strong');
   const progress=targetHours?value/(targetHours*hourMs):1;
   const text=targetHours?percent.format(Math.floor(progress*100)/100)+' · '+formatTime(targetHours*hourMs):translate('Все ступени пройдены');
   if(label.textContent!==text)label.textContent=text;
   milestone.querySelector('progress').value=progress;
  }
 }

 async function refreshActivity(){
  if(activityPending||!dialog.open||!activityAccount)return;
  const id=activityAccount;
  activityPending=true;
  try{
   const totals=await window.go?.main?.App?.ProfileActivity(id);
   if(totals&&activityAccount===id){
    const minecraft=formatTime(totals.minecraftMs),launcher=formatTime(totals.launcherMs);
    if(minecraftTime.textContent!==minecraft)minecraftTime.textContent=minecraft;
    if(launcherTime.textContent!==launcher)launcherTime.textContent=launcher;
    renderActivityDetails(totals);
   }
  }catch{}finally{
   activityPending=false;
   if(activityAccount!==id)void refreshActivity();
  }
 }
 window.addEventListener('sintet:settings',()=>void refreshActivity());
 window.addEventListener('sintet:settings',()=>{
  if(provider==='sintet'&&account?.id)syncProfile();
  detailsToggle.title=translate('О профиле');
  detailsToggle.setAttribute('aria-label',detailsToggle.title);
 });
 document.querySelector('#account-handle').addEventListener('click',async()=>{
  if(provider==='sintet'){settingsLink.click();return;}
  const handle=window.SintetLobbyProfile?.handle;
  if(!handle)return;
  try{await navigator.clipboard.writeText('@'+handle);toast('Юзернейм скопирован')}catch{}
 });
 const avatarChange=document.querySelector('#account-lobby-avatar');
 avatarChange.addEventListener('click',async()=>{
  avatarChange.disabled=true;
  try{
   const address=await window.go?.main?.App?.ChangeLobbyAvatar();
   if(address){toast('Аватарка обновлена');void syncProfile();}
  }catch(error){toast(String(error))}
  finally{avatarChange.disabled=false}
 });
 settingsLink.addEventListener('click',()=>window.go?.main?.App?.OpenAccountSettings().catch(()=>toast('Не удалось открыть настройки')));
 function applyGlow(colors,highlight='#ffffff'){
  avatarHighlight=highlight;
  ['start','middle','end'].forEach((stop,index)=>{
   dialog.style.setProperty('--avatar-glow-'+stop,colors[index]);
  });
 }
 async function syncAvatarGlow(url){
  if(!dialog.open||!dialog.style||requestedAvatar===url)return;
  requestedAvatar=url;
  const cached=avatarPalettes.get(url);
  if(cached){applyGlow(cached.gradient,cached.highlight);return}
  applyGlow(defaultGlow);
  if(!url)return;
  try{
   const palette=await window.go?.main?.App?.AvatarGlow(url);
   if(palette?.gradient?.length!==3||![...palette.gradient,palette.highlight].every(color=>/^#[0-9a-f]{6}$/i.test(color)))return;
   if(avatarPalettes.size>=16)avatarPalettes.delete(avatarPalettes.keys().next().value);
   avatarPalettes.set(url,palette);
   if(dialog.open&&requestedAvatar===url)applyGlow(palette.gradient,palette.highlight);
  }catch{
   if(requestedAvatar===url)requestedAvatar=undefined;
  }
 }
 function syncNetworkStatus(){
  const offline=window.SintetNetwork.offline;
  status.textContent=offline?window.SintetNetwork.message:accountError;
  status.hidden=!offline&&!accountError;
 }
 window.addEventListener('sintet:network',syncNetworkStatus);
 function syncProfile(){
  const name=document.querySelector('#profile-name').textContent;
  const online=!!account&&provider!=='local';
  const handle=document.querySelector('#account-handle');
  const candidate=window.SintetLobbyProfile;
  const lobby=candidate?.provider===provider&&(provider!=='sintet'||candidate.id===account?.id)?candidate:null;
  renderName(pixFreeTitle,name,lobby);
  renderPixFree();
  const username=provider==='sintet'?account?.handle:lobby?.handle;
  handle.hidden=provider==='sintet'?!account?.id:!username;
  handle.textContent=username?'@'+username:'Задать юзернейм на сайте';
  handle.title=provider==='sintet'?'Настройки Sintet ID':'Скопировать юзернейм для лобби';
  avatarChange.hidden=provider!=='microsoft'&&provider!=='ely';
  const idButton=document.querySelector('#account-id');
  idButton.hidden=!account?.publicID;
  document.querySelector('#account-id-value').textContent=account?.publicID||'';
  const avatarURL=(provider==='sintet'?account?.avatarURL:lobby?.avatarUrl)||'';
  const statsID=provider==='sintet'?account?.id||'':'';
  detailsToggle.hidden=!statsID;
  if(statsID){
   if(detailsAreOpen)syncDetails(lobby);
  }
  else setDetailsOpen(false);
  document.querySelector('#account-email').hidden=!statsID;
  document.querySelector('#account-email-value').textContent=statsID?(account.email||'Не указана'):'';
  settingsLink.hidden=!statsID;
  activity.hidden=!statsID;
  if(activityAccount!==statsID){
   activityAccount=statsID;
   for(const value of [minecraftTime,launcherTime])value.textContent='–';
   renderActivityDetails(null);
   void refreshActivity();
  }
  void syncAvatarGlow(avatarURL);
  for(const selector of ['#avatar','#account-avatar'])renderAvatar(document.querySelector(selector),name,avatarURL);
  document.querySelector('#account-provider-details').hidden=!online;
  if(online){
   const ely=provider==='ely', microsoft=provider==='microsoft';
   const skinLogo=document.querySelector('#account-skin-logo');
   const skinLogoSrc=microsoft?'assets/brand/microsoft.svg':'assets/brand/'+(ely?'ely':'sintet-id')+'-icon-light.svg';
   if(skinLogo.getAttribute('src')!==skinLogoSrc)skinLogo.src=skinLogoSrc;
   document.querySelector('#account-skin-provider').textContent=microsoft?'Microsoft':ely?'Ely.by':'Sintet ID';
   document.querySelector('#account-skin-description').textContent=microsoft?'Скин из профиля Minecraft':ely?'Скин из профиля Ely.by':'Скин из профиля Sintet ID';
  }
  syncNetworkStatus();
  return avatarURL;
 }
 document.querySelector('#account-id-copy').addEventListener('click',async()=>{
  if(!account?.publicID)return;
  try{await navigator.clipboard.writeText(account.publicID);toast('ID скопирован')}
  catch{toast('Не удалось скопировать ID')}
 });
 const spectrum=document.createElement('canvas');
 spectrum.className='account-audio-wave';
 spectrum.setAttribute('aria-hidden','true');
 profileCard.prepend(spectrum);
 const wave=spectrum.getContext('2d');
 let drawProfileWave;
 import('./background-wave.js').then(module=>{drawProfileWave=module.drawProfileWave}).catch(()=>{});
 const motion=matchMedia('(prefers-reduced-motion: reduce)');
 const bands=new Float32Array(8);
 let targetBands=[],spectrumFrame=0,spectrumRead=false,spectrumActive=false,nextSample=0;
 const appearance=document.documentElement;
 function spectrumVisible(){return !!wave&&dialog.open&&!document.hidden&&!motion.matches&&!appearance.hasAttribute('data-profile-wave-off')&&!appearance.hasAttribute('data-profile-wave-transparent')}
 async function sampleSpectrum(){
  const api=window.go?.main?.App;
  if(spectrumRead||!api?.ProfileAudioSpectrum)return;
  const active=spectrumVisible();
  if(!active&&!spectrumActive)return;
  spectrumRead=true;
  spectrumActive=active;
  try{
   const values=await api.ProfileAudioSpectrum(active);
   if(active&&spectrumVisible())targetBands=values||[];
  }catch{targetBands=[]}
  finally{
   spectrumRead=false;
   if(active!==spectrumVisible())void sampleSpectrum();
  }
 }
 function drawSpectrum(now){
  spectrumFrame=0;
  if(!spectrumVisible())return;
  if(now>=nextSample){nextSample=now+25;void sampleSpectrum()}
  const ratio=Math.min(devicePixelRatio||1,2);
  const width=spectrum.clientWidth,height=spectrum.clientHeight;
  if(width&&height){
   const w=Math.round(width*ratio),h=Math.round(height*ratio);
   if(spectrum.width!==w||spectrum.height!==h){spectrum.width=w;spectrum.height=h}
   wave.setTransform(ratio,0,0,ratio,0,0);
   wave.clearRect(0,0,width,height);
   for(let i=0;i<bands.length;i++){
    const level=(targetBands[i]||0)/1000;
    bands[i]+=(level-bands[i])*(level>bands[i]?.68:.19);
   }
   const bass=Math.max(bands[0],bands[1],bands[2]);
   if(bands.some(level=>level>.005)){
    const levelAt=(x)=>{
     const position=x*(bands.length-1);
     const left=Math.floor(position);
     const fraction=position-left;
     const blend=fraction*fraction*(3-2*fraction);
     const local=bands[left]+(bands[Math.min(left+1,bands.length-1)]-bands[left])*blend;
     const ripple=.84+.16*Math.sin(x*19-now*.007);
     // Keep the original amplitude without flattening peaks at a fixed depth.
     return 54*amplitude*(local*ripple*1.18+bass*(.21+.075*Math.sin(x*13+now*.004)));
    };
    const amplitude=Number(appearance.dataset.profileWaveHeight)||1;
    const color=appearance.dataset.profileWaveColor||avatarHighlight;
    const alpha=Math.round(255*(.11+.12*bass)*(Number(appearance.dataset.profileWaveOpacity)||1));
    if(appearance.dataset.profileWaveStyle==='line'){
     const intensity=(Number(appearance.dataset.profileWaveOpacity)||1)*Math.min(1,Math.max(...bands)*10);
     drawProfileWave?.(wave,{color,amplitude,intensity:100*intensity,bands,trail:appearance.dataset.profileWaveTrail});
    }else{
    const gradient=wave.createLinearGradient(0,0,0,90*amplitude);
    gradient.addColorStop(0,color+alpha.toString(16).padStart(2,'0'));
    gradient.addColorStop(1,color+'00');
    wave.fillStyle=gradient;
    wave.beginPath();
    wave.moveTo(0,0);
    for(let i=0;i<=64;i++){
     const x=i/64;
     wave.lineTo(x*width,levelAt(x));
    }
    wave.lineTo(width,0);
    wave.closePath();
    wave.fill();
    }
   }
  }
  spectrumFrame=requestAnimationFrame(drawSpectrum);
 }
 function syncSpectrum(){
  if(spectrumVisible()){
   if(!spectrumFrame)spectrumFrame=requestAnimationFrame(drawSpectrum);
  }else{
   cancelAnimationFrame(spectrumFrame);
   spectrumFrame=0;
   targetBands=[];
   bands.fill(0);
   wave?.clearRect(0,0,spectrum.width,spectrum.height);
   void sampleSpectrum();
  }
 }
 motion.addEventListener('change',syncSpectrum);
 document.addEventListener('visibilitychange',syncSpectrum);
 new MutationObserver(syncSpectrum).observe(appearance,{attributes:true,attributeFilter:['data-profile-wave-off','data-profile-wave-transparent']});
 if(typeof ResizeObserver==='function'&&typeof dialog.animate==='function'){
  let previousHeight=0;
  let resizeAnimation;

  function stopResize(){
   resizeAnimation?.cancel();
   resizeAnimation=undefined;
   dialog.classList.remove('resizing');
  }

  new ResizeObserver(()=>{
   if(!dialog.open)return;
   const style=getComputedStyle(profileCard);
   const padding=parseFloat(style.paddingTop)+parseFloat(style.paddingBottom);
   const limit=window.innerHeight-32;
   const target=Math.min(content.offsetHeight+padding,limit);
   const start=resizeAnimation?dialog.offsetHeight:previousHeight;
   previousHeight=target;

   const opening=dialog.getAnimations().some(animation=>['account-profile-motion-in','account-profile-fade'].includes(animation.animationName)&&animation.playState==='running');
   if(!start||opening||detailsMotion.length||dialog.hasAttribute('data-details-open')||Math.abs(target-start)<2||motion.matches){
    stopResize();
    return;
   }

   stopResize();
   dialog.classList.add('resizing');
   resizeAnimation=dialog.animate(
    [{height:start+'px'},{height:target+'px'}],
    {duration:240,easing:'cubic-bezier(.2,.75,.25,1)'},
   );
   resizeAnimation.onfinish=stopResize;
  }).observe(content);
  dialog.addEventListener('close',()=>{
   previousHeight=0;
   stopResize();
  });
 }

 let closing;
 function close(){
  if(closing)return closing;
  if(!dialog.open)return Promise.resolve();
  window.SintetPixFreeBadge?.close();
  // Never freeze the overlapping surfaces during the side reveal.
  if(detailsMotion.length>1){
   stopDetailsMotion();
   dialog.close();
   return Promise.resolve();
  }
  const animation=dialog.getAnimations?.().find(item=>['account-profile-motion-in','account-profile-fade'].includes(item.animationName));
  if(!animation){
   dialog.close();
   return Promise.resolve();
  }
  for(const motion of detailsMotion)motion.pause();
  animation.reverse();
  closing=animation.finished.catch(()=>{}).then(()=>{
   if(dialog.open)dialog.close();
   animation.cancel();
   closing=undefined;
  });
  return closing;
 }
 dialog.addEventListener('cancel',event=>{
  if(event.defaultPrevented)return;
  event.preventDefault();
  if(dialog.querySelector('#account-stack')?.classList.contains('expanded'))return;
  void close();
 });
 trigger.addEventListener('click',()=>{
  const avatarURL=syncProfile();
  dialog.showModal();
  void refreshPixFreeStatus();
  void syncAvatarGlow(avatarURL);
  void refreshActivity();
  clearInterval(activityTimer);
  activityTimer=setInterval(refreshActivity,3000);
 });
 dialog.addEventListener('close',()=>{window.SintetPixFreeBadge?.close();setDetailsOpen(false);requestedAvatar=undefined;clearInterval(activityTimer)});
 if(typeof MutationObserver==='function'){
  new MutationObserver(()=>{
   syncSpectrum();
   if(!dialog.open)return;
   void refreshPixFreeStatus();
   void window.go?.main?.App?.RefreshProfiles().catch(()=>{});
  }).observe(dialog,{attributes:true,attributeFilter:['open']});
 }
 document.querySelector('#account-close').addEventListener('click',close);document.querySelector('#account-done').addEventListener('click',close);
 let backdropDown=false;function outside(e){const r=dialog.getBoundingClientRect();return e.clientX<r.left||e.clientX>r.right||e.clientY<r.top||e.clientY>r.bottom}
 dialog.addEventListener('pointerdown',e=>{backdropDown=e.target===dialog&&outside(e)});dialog.addEventListener('click',e=>{if(backdropDown&&e.target===dialog&&outside(e))close();backdropDown=false});
 document.querySelector('#sintet-id-login').addEventListener('click',()=>window.SintetIdentity?.login());document.querySelector('#ely-login').addEventListener('click',()=>window.SintetIdentity?.loginEly());
 window.addEventListener('sintet:profile',syncProfile);
 window.addEventListener('sintet:lobby-profile',syncProfile);
 window.addEventListener('sintet:profile-badges',syncProfile);
 window.addEventListener('sintet:badge-catalog',()=>void refreshBadges(true));
 refreshBadges();
 setInterval(()=>{if(!document.hidden)void refreshBadges()},5*60*1000);
 window.SintetAccount={renderAvatar,renderName,close,setAccount(value,source='sintet',error=''){account=value;provider=source;accountError=error;syncPixFreeIdentity();syncProfile()}};syncProfile();
})();
