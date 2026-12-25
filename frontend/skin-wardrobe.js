
(() => {
 const panel=document.querySelector('#skin-wardrobe');
 const get=id=>document.getElementById('wardrobe-'+id);
 const app=()=>window.go?.main?.App;
 const page=document.querySelector('#wardrobe-page');
 const home=document.createComment('Compact wardrobe');
 panel.before(home);
 const open=()=>expanded()?!page.classList.contains('hidden'):panel.matches(':popover-open');
 const defaultSkin='assets/brand/default-skin.png';
 const reducedMotion=matchMedia('(prefers-reduced-motion: reduce)');
 const canvas=get('model');
 const preview=canvas.parentElement;
 const expand=get('expand');
 const tabs=[...panel.querySelectorAll('[data-wardrobe-view]')];
 const tabBar=tabs[0].parentElement;
 const library=tabBar.parentElement;
 const headerActions=panel.querySelector('.wardrobe-header-actions');
 const expanded=()=>panel.hasAttribute('data-expanded');
 const t=phrase=>window.SintetText.translate(phrase);
 const animations={idle:'IdleAnimation',walk:'WalkingAnimation',run:'RunningAnimation',fly:'FlyingAnimation',wave:'WaveAnimation'};
 const blankIcons={
  skin:'<svg viewBox="0 0 24 24" aria-hidden="true"><rect x="5" y="5" width="14" height="14" rx="2"/><path d="M9 11h1m4 0h1m-5 4h4"/></svg>',
  cape:'<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m9 5-3 14h12L15 5m-8 0 12 14"/></svg>'
 };
 let id='', skins=null, capes=null, showCatalog=false, busy=false, wantsBack=false;
 let removal=null;
 let generation=0, previewJob=0, viewer, viewerPromise, loadedSkin='', loadedCape='', transitionFrame=0;
 let wardrobeView='skins', exitMotion, tabMotion, returnPage='home', motionChoice='idle';
 const catalogIDs=new Set();
 const catalogAuthors=new WeakMap();
 let catalogNext=0, catalogLoading=false, catalogRevision=0, catalogSelection=null;
 const pendingSaves=new Map();
 const images=new Map();

 function message(element,text){
  element.textContent=text;
  element.hidden=!text;
 }
 function current(g){return generation===g&&open()}
 function cancelTurn(){
  cancelAnimationFrame(transitionFrame);
  transitionFrame=0;
 }
 function turn(back,animate=true){
  wantsBack=back;
  cancelTurn();
  if(!viewer)return;
  const from=viewer.playerObject.rotation.y;
  const target=(back?Math.PI:0)-.34;
  const delta=Math.atan2(Math.sin(target-from),Math.cos(target-from));
  if(!animate||reducedMotion.matches||Math.abs(delta)<.01){
   viewer.playerObject.rotation.y=target;
   return;
  }
  const start=performance.now();
  function frame(now){
   const progress=Math.min(1,(now-start)/360);
   viewer.playerObject.rotation.y=from+delta*(1-Math.pow(1-progress,3));
   if(progress<1)transitionFrame=requestAnimationFrame(frame);
  }
  transitionFrame=requestAnimationFrame(frame);
 }
 function getViewer(){
  if(viewer)return Promise.resolve(viewer);
  if(viewerPromise)return viewerPromise;
  viewerPromise=new Promise((resolve,reject)=>{
   const script=document.createElement('script');
   script.src='vendor/skinview3d/skinview3d.bundle.js';
   script.onload=resolve;
   script.onerror=()=>{
    script.remove();
    reject(new Error('Skin viewer script failed'));
   };
   document.head.append(script);
  }).then(()=>{
   viewer=new window.skinview3d.SkinViewer({
    canvas,width:preview.clientWidth,height:preview.clientHeight,
    pixelRatio:Math.min(devicePixelRatio,2),zoom:.86,fov:42
   });
   viewer.renderPaused=!open();
   viewer.controls.enableZoom=false;
   viewer.controls.enablePan=false;
   viewer.controls.minPolarAngle=.7;
   viewer.controls.maxPolarAngle=2.35;
   viewer.playerObject.rotation.y=(wantsBack?Math.PI:0)-.34;
   new ResizeObserver(()=>{
    if(preview.clientWidth&&preview.clientHeight)viewer.setSize(preview.clientWidth,preview.clientHeight);
   }).observe(preview);
   return viewer;
  }).catch(error=>{
   viewerPromise=null;
   throw error;
  });
  return viewerPromise;
 }
 function motion(){
  if(!viewer||viewer.renderPaused)return;
  const choice=expanded()?motionChoice:'idle';
  const animation=animations[choice];
  viewer.animation=animation && (choice!=='idle'||!reducedMotion.matches) ? new window.skinview3d[animation]() : null;
  if(choice==='idle'&&viewer.animation)viewer.animation.speed=.6;
 }
 reducedMotion.addEventListener('change',()=>{
  if(reducedMotion.matches){
   tabMotion?.cancel();
   turn(wantsBack,false);
  }
  motion();
 });
 function image(account,url){
  if(images.has(url))return images.get(url);
  const source=url===defaultSkin?Promise.resolve(url):app().GetWardrobeTexture(account,url);
  const pending=source.then(address=>new Promise((resolve,reject)=>{
   const texture=new Image();
   texture.onload=()=>resolve(texture);
   texture.onerror=reject;
   texture.src=address;
  })).catch(error=>{
   if(images.get(url)===pending)images.delete(url);
   throw error;
  });
  if(images.size>=24)images.delete(images.keys().next().value);
  images.set(url,pending);
  return pending;
 }
 async function updatePreview(back){
  const job=++previewJob, account=id;
  const valid=()=>previewJob===job&&open()&&id===account;
  const catalogSkin=expanded()&&wardrobeView==='public'?catalogSelection:null;
  const skin=skins?.skin;
  const minecraftDefault=!catalogSkin && !!skins && !skin?.key && skins.defaultSkinMode==='minecraft';
  canvas.hidden=minecraftDefault;
  get('minecraft-preview').hidden=!minecraftDefault;
  if(minecraftDefault){
   cancelTurn();
   if(viewer)viewer.renderPaused=true;
   get('turn').hidden=true;
   message(get('model-status'),'');
   return;
  }
  const cape=[...(capes?.capes||[]),...(capes?.catalog||[])].find(item=>item.id===capes?.equipped);
  let create;
  try{
   create=await getViewer();
  }catch{
   if(valid())message(get('model-status'),'3D-просмотр недоступен');
   return;
  }
  if(!valid())return;
  if(create.renderPaused){
   create.renderPaused=false;
   motion();
  } else if(!create.animation&&!reducedMotion.matches)motion();
  const skinURL=catalogSkin?.image||(skin?.key?skin.url:defaultSkin);
  const skinModel=(catalogSkin?.model||skin?.model)==='slim'?'slim':'default';
  const skinKey=(skinURL||defaultSkin)+':'+skinModel;
  const capeURL=cape?.url||'';
  const updates=await Promise.allSettled([
   loadedSkin===skinKey?null:image(account,skinURL||defaultSkin),
   loadedCape===capeURL||!capeURL?null:image(account,capeURL)
  ]);
  if(!valid())return;
  const [nextSkin,nextCape]=updates;
  const usesFallback=nextSkin.status==='rejected'&&!loadedSkin;
  if(usesFallback){
   try{
    const fallback=await image(account,defaultSkin);
    if(!valid())return;
    create.loadSkin(fallback,{model:'default'});
   }catch{/* Keep the texture error visible. */}
  }
  if(nextSkin.status==='fulfilled'&&nextSkin.value){
   create.loadSkin(nextSkin.value,{model:skinModel});
   loadedSkin=skinKey;
  }
  if(loadedCape!==capeURL){
   create.resetCape();
   loadedCape='';
   if(nextCape.status==='fulfilled'&&nextCape.value){
    create.loadCape(nextCape.value);
    loadedCape=capeURL;
   }
  }
  get('turn').hidden=nextSkin.status==='rejected'&&!loadedSkin&&!usesFallback;
  turn(back);
  message(get('model-status'),updates.some(update=>update.status==='rejected')?'Не удалось загрузить текстуру.':'');
 }
 function drawSkinPortrait(canvas, texture, slim){
  const ctx=canvas.getContext('2d');
  const modern=texture.naturalHeight===64;
  const arm=modern&&slim?3:4;
  const draw=(sx,sy,w,h,x,y,mirror=false)=>{
   ctx.save();
   if(mirror){ctx.translate(x+w,y);ctx.scale(-1,1);x=y=0}
   ctx.drawImage(texture,sx,sy,w,h,x,y,w,h);
   ctx.restore();
  };
  draw(8,8,8,8,4,0);
  draw(20,20,8,12,4,8);
  draw(44,20,arm,12,4-arm,8);
  draw(modern?36:44,modern?52:20,arm,12,12,8,!modern);
  draw(4,20,4,12,4,20);
  draw(modern?20:4,modern?52:20,4,12,8,20,!modern);
  draw(40,8,8,8,4,0);
  if(!modern)return;
  draw(20,36,8,12,4,8);
  draw(44,36,arm,12,4-arm,8);
  draw(52,52,arm,12,12,8);
  draw(4,36,4,12,4,20);
  draw(4,52,4,12,8,20);
 }
 function portraitArt(button){
  button.classList.add('wardrobe-portrait-card');
  const artwork=document.createElement('span');
  artwork.className='wardrobe-portrait-art';
  button.append(artwork);
  return artwork;
 }
 function portraitLabel(button,label,note){
  const title=document.createElement('strong');
  title.textContent=label;
  button.append(title);
  if(note){
   const description=document.createElement('small');
   description.textContent=note;
   button.append(description);
  }
 }
 function card({key,label,url,selected,cape,model,action}){
  const button=document.createElement('button');
  button.type='button';
  button.className='wardrobe-card';
  button.dataset.key=key;
  button.title=label;
  button.setAttribute('aria-label',label);
  button.setAttribute('aria-pressed',String(selected));
  const artwork=expanded()?portraitArt(button):button;
  if(expanded()&&url&&!cape){
   const portrait=document.createElement('canvas');
   portrait.width=16;
   portrait.height=32;
   artwork.append(portrait);
   void image(id,url).then(texture=>drawSkinPortrait(portrait,texture,model==='slim'),()=>{
    artwork.innerHTML=blankIcons.skin;
   });
  }else if(url){
   const swatch=document.createElement('span');
   swatch.className='wardrobe-swatch'+(cape?' is-cape':'');
   const img=new Image();
   img.alt='';
   img.loading='lazy';
   img.addEventListener('error',()=>{swatch.innerHTML=blankIcons[cape?'cape':'skin']},{once:true});
   img.src=url;
   swatch.append(img);
   artwork.append(swatch);
  }else artwork.innerHTML=blankIcons[cape?'cape':'skin'];
  if(expanded())portraitLabel(button,t(label),selected?t('Надето'):'');
  button.onclick=action;
  return button;
 }
 function replaceCards(list,cards){
  const focused=list.contains(document.activeElement)?document.activeElement.dataset.key:null;
  const scroll=list.scrollLeft;
  list.replaceChildren(...cards);
  list.scrollLeft=scroll;
  if(focused!==null)cards.find(item=>item.dataset.key===focused)?.focus({preventScroll:true});
 }
 function renderSkins(){
  const active=skins.skin;
  const saved=new Map((skins.wardrobe||[]).map(item=>[item.key,item]));
  if(active.key&&!saved.has(active.key))saved.set(active.key,active);
  const minecraftDefault=skins.defaultSkinMode==='minecraft';
  get('default-mode-row').hidden=!skins.defaultSkinMode;
  get('default-mode').checked=minecraftDefault;
  const cards=[card({key:'',label:minecraftDefault?'Стандартный скин Minecraft':'Стив',
   url:minecraftDefault?'':defaultSkin,selected:!active.key,action:()=>applySkin('')})];
  [...saved.values()].forEach((item,index)=>cards.push(card({
   key:item.key,label:window.SintetText.format('Скин %s',index+1),
   url:item.url,model:item.model,selected:item.key===active.key,action:()=>applySkin(item.key)
  })));
  replaceCards(get('skins'),cards);
  get('skin-type').value=active.model==='slim'?'slim':'default';
  window.SintetUI?.select.refresh(get('skin-type'));
  updateDeleteButtons();
 }
 function renderCapes(){
  const items=(showCatalog?capes.catalog:capes.capes)||[];
  const cards=[card({key:'',label:'Без плаща',cape:true,selected:!capes.equipped,action:()=>applyCape('')})];
  items.forEach(item=>cards.push(card({
   key:item.id,label:item.name,url:item.url,cape:true,
   selected:item.id===capes.equipped,action:()=>applyCape(item.id)
  })));
  replaceCards(get('capes'),cards);
  get('catalog').querySelector('span').textContent=showCatalog?'Мои плащи':'Каталог';
  get('catalog').setAttribute('aria-pressed',String(showCatalog));
  get('catalog').hidden=!capes.catalog?.length;
  updateDeleteButtons();
 }
 function displayWardrobeView(){
  get('skins-section').hidden=!skins||(expanded()&&wardrobeView!=='skins');
  get('capes-section').hidden=!capes||(expanded()&&wardrobeView!=='capes');
  get('public-section').hidden=!expanded()||wardrobeView!=='public';
  tabs.forEach(tab=>tab.setAttribute('aria-pressed',String(tab.dataset.wardrobeView===wardrobeView)));
 }
 function updateCatalogActions(){
  const more=get('public-more');
  more.hidden=catalogNext===null;
  more.disabled=busy||catalogLoading;
  const apply=get('public-apply');
  apply.hidden=!expanded()||wardrobeView!=='public'||!catalogSelection;
  apply.disabled=busy||!catalogSelection;
 }
 function showCatalogSelection(item){
  catalogSelection=item;
  get('public-cards').querySelectorAll('button').forEach(button=>{
   button.setAttribute('aria-pressed',String(button.dataset.key===item?.id));
  });
  updateCatalogActions();
 }
 function catalogCard(item){
  const button=document.createElement('button');
  button.type='button';
  button.className='wardrobe-card';
  button.dataset.key=item.id;
  button.setAttribute('aria-pressed','false');
  const artwork=portraitArt(button);
  const image=new Image();
  image.alt='';
  image.loading='lazy';
  image.referrerPolicy='no-referrer';
  image.src=item.preview;
  image.onerror=()=>{artwork.innerHTML=blankIcons.skin};
  artwork.append(image);
  portraitLabel(button,item.title);
  if(item.authorName){
   const author=document.createElement('span');
   author.className='wardrobe-catalog-author';
   if(item.authorAvatar){
    const avatar=document.createElement('span');
    avatar.className='wardrobe-author-avatar';
    window.SintetAccount?.renderAvatar(avatar,item.authorName,item.authorAvatar);
    author.append(avatar);
   }
   const name=document.createElement('span');
   catalogAuthors.set(name,item);
   renderCatalogAuthor(name,item);
   author.append(name);
   button.append(author);
  }
  button.dataset.noTranslate='';
  button.title=item.title;
  button.disabled=busy;
  button.onclick=()=>{
   showCatalogSelection(item);
   void updatePreview(false);
  };
  return button;
 }
 function renderCatalogAuthor(node,item){
  if(!window.SintetAccount){
   node.textContent=item.authorName;
   return;
  }
  window.SintetAccount.renderName(node,item.authorName,{badges:item.authorBadges});
  for(const badge of node.querySelectorAll('.account-role-badge'))badge.tabIndex=-1;
 }
 window.addEventListener('sintet:profile-badges',()=>{
  for(const name of get('public-cards').querySelectorAll('.wardrobe-catalog-author > span:last-child')){
   const item=catalogAuthors.get(name);
   if(item)renderCatalogAuthor(name,item);
  }
 });
 async function loadPublicCatalog(){
  if(!id||catalogLoading||catalogNext===null)return;
  const revision=catalogRevision, account=id, offset=catalogNext;
  catalogLoading=true;
  updateCatalogActions();
  message(get('public-status'),t('Загрузка…'));
  try{
   const result=await app().GetWardrobeCatalog(account,offset);
   if(revision!==catalogRevision)return;
   for(const item of result.items||[]){
    if(catalogIDs.has(item.id))continue;
    catalogIDs.add(item.id);
    get('public-cards').append(catalogCard(item));
   }
   catalogNext=result.next??null;
   get('public-more').textContent=t('Показать ещё');
   message(get('public-status'),catalogIDs.size||catalogNext!==null?'':t('В каталоге пока нет скинов.'));
  }catch(error){
   if(revision===catalogRevision){
    message(get('public-status'),String(error));
    get('public-more').textContent=t('Повторить');
   }
  }finally{
   if(revision===catalogRevision){
    catalogLoading=false;
    updateCatalogActions();
   }
  }
 }
 function resetCatalog(){
  ++catalogRevision;
  catalogIDs.clear();
  catalogNext=0;
  catalogLoading=false;
  catalogSelection=null;
  get('public-cards').replaceChildren();
  get('public-more').textContent=t('Показать ещё');
  message(get('public-status'),'');
  updateCatalogActions();
 }
 function selectWardrobeView(view){
  const previous=wardrobeView;
  closeRemoval();
  const hadPreview=Boolean(catalogSelection);
  showCatalogSelection(null);
  wardrobeView=view;
  displayWardrobeView();
  updateCatalogActions();
  if(expanded()&&previous!==view){
   tabMotion?.cancel();
   const section=get(view+'-section');
   if(!reducedMotion.matches&&!section.hidden){
    const direction=tabs.findIndex(tab=>tab.dataset.wardrobeView===view)>tabs.findIndex(tab=>tab.dataset.wardrobeView===previous)?1:-1;
    tabMotion=section.animate([{translate:`${direction*12}px 0`,opacity:.35},{translate:'none',opacity:1}],
     {duration:230,easing:'cubic-bezier(.2,.7,.25,1)'});
   }
  }
  if(view==='public'&&!catalogIDs.size&&catalogNext===0)void loadPublicCatalog();
  if(hadPreview||view==='capes')void updatePreview(view==='capes'&&Boolean(capes?.equipped));
 }
 function updateExpandButton(value){
  expand.setAttribute('aria-pressed',String(value));
  expand.title=t(value?'Свернуть гардероб':'Развернуть гардероб');
  expand.setAttribute('aria-label',expand.title);
 }
 function openWardrobePage(){
  if(expanded()||!panel.matches(':popover-open'))return;
  returnPage=document.querySelector('main > .page:not(.hidden)')?.id||'home';
  panel.dataset.expanded='';
  panel.hidePopover();
  panel.removeAttribute('popover');
  panel.removeAttribute('role');
  page.append(panel);
  headerActions.before(tabBar);
  window.SintetPage('wardrobe-page');
  updateExpandButton(true);
  get('toggle').setAttribute('aria-expanded','true');
  if(skins)renderSkins();
  if(capes)renderCapes();
  selectWardrobeView(skins?'skins':'capes');
  motion();
  get('close').focus({preventScroll:true});
 }
 function closeWardrobePage(){
  if(!expanded()||exitMotion)return;
  const leave=()=>{
   if(page.classList.contains('hidden'))return;
   window.SintetPage(returnPage);
   get('toggle').focus({preventScroll:true});
  };
  if(reducedMotion.matches){leave();return}
  exitMotion=panel.animate([{translate:'none',opacity:1},{translate:'34px 0',opacity:0}],
   {duration:210,easing:'cubic-bezier(.45,0,.75,.4)'});
  exitMotion.finished.then(leave,()=>{});
 }
 function restoreCompactWardrobe(){
  tabMotion?.cancel();
  exitMotion?.cancel();
  exitMotion=null;
  closeRemoval();
  panel.removeAttribute('data-expanded');
  panel.setAttribute('role','dialog');
  panel.setAttribute('popover','auto');
  home.after(panel);
  library.prepend(tabBar);
  updateExpandButton(false);
  get('toggle').setAttribute('aria-expanded','false');
  ++generation;
  ++previewJob;
  ++catalogRevision;
  cancelTurn();
  if(viewer)viewer.renderPaused=true;
 }
 new MutationObserver(()=>{
  if(expanded()&&page.classList.contains('hidden'))restoreCompactWardrobe();
 }).observe(page,{attributes:true,attributeFilter:['class']});
 page.addEventListener('keydown',event=>{
  if(event.key!=='Escape'||event.defaultPrevented)return;
  event.preventDefault();
  closeWardrobePage();
 });
 tabs.forEach(tab=>tab.onclick=()=>selectWardrobeView(tab.dataset.wardrobeView));
 expand.onclick=()=>expanded()?closeWardrobePage():openWardrobePage();
 get('close').addEventListener('click',event=>{
  if(!expanded())return;
  event.preventDefault();
  closeWardrobePage();
 });
 get('motion').onchange=event=>{
  motionChoice=event.target.value;
  if(canvas.hidden)return;
  if(motionChoice==='fly')turn(false);
  motion();
 };
 get('public-more').onclick=()=>void loadPublicCatalog();
 get('public-apply').onclick=()=>{
  const item=catalogSelection;
  if(!item)return;
  void save((api,id)=>api.ApplyWardrobeCatalogSkin(id,item.id),result=>{
   showCatalogSelection(null);
   commitSkin(result);
   selectWardrobeView('skins');
  });
 };
 function equippedCape(){
  return capes?.capes?.find(item=>item.id===capes.equipped&&item.id!=='founder');
 }
 function updateDeleteButtons(){
  get('delete-skin').disabled=busy||!skins?.skin?.key;
  get('delete-cape').disabled=busy||!equippedCape();
 }
 function closeRemoval(restoreFocus=false){
  const button=removal&&get('delete-'+removal.kind);
  removal=null;
  get('delete-confirmation').hidden=true;
  if(restoreFocus)button?.focus({preventScroll:true});
 }
 function confirmRemoval(kind){
  const cape=kind==='cape'?equippedCape():null;
  const key=kind==='skin'?skins?.skin?.key:cape?.id;
  if(busy||!key)return;
  removal={kind,key,digest:cape?.digest};
  get(kind==='skin'?'skins-section':'capes-section').querySelector('.wardrobe-row').after(get('delete-confirmation'));
  const t=window.SintetText;
  get('delete-title').textContent=cape?t.format('Удалить плащ «%s»?',cape.name):t.translate('Удалить выбранный скин?');
  get('delete-note').textContent=t.translate(cape?'Плащ исчезнет из гардероба. Персонаж останется без плаща.':'Скин исчезнет из гардероба. Персонаж вернётся к стандартному скину.');
  get('delete-confirmation').hidden=false;
  get('delete-cancel').focus({preventScroll:true});
 }
 get('delete-skin').onclick=()=>confirmRemoval('skin');
 get('delete-cape').onclick=()=>confirmRemoval('cape');
 get('delete-cancel').onclick=()=>closeRemoval(true);
 get('delete-confirmation').addEventListener('keydown',event=>{
  if(event.key!=='Escape')return;
  event.preventDefault();
  event.stopPropagation();
  closeRemoval(true);
 });
 get('delete-apply').onclick=()=>{
  const selected=removal;
  if(!selected||busy)return;
  closeRemoval();
  if(selected.kind==='skin'&&skins?.skin.key===selected.key){
   void save((api,id)=>api.DeleteWardrobeSkin(id,selected.key),commitSkin);
  }else if(selected.kind==='cape'&&equippedCape()?.id===selected.key){
   void save((api,id)=>api.DeleteWardrobeCape(id,selected.key,selected.digest),result=>{
    capes=result;
    renderCapes();
    void updatePreview(false);
   });
  }
 };
 function setBusy(value){
  busy=value;
  panel.setAttribute('aria-busy',String(value));
  panel.querySelectorAll('.wardrobe-card,#wardrobe-upload,#wardrobe-catalog,#wardrobe-skin-type,#wardrobe-retry,#wardrobe-default-mode').forEach(control=>{
   control.disabled=value;
  });
  updateDeleteButtons();
  updateCatalogActions();
 }
 async function refresh(){
  closeRemoval();
  const g=++generation;
  setBusy(false);
  get('signin').hidden=Boolean(id);
  get('content').hidden=true;
  expand.disabled=true;
  get('retry').hidden=true;
  get('skins-section').hidden=true;
  get('capes-section').hidden=true;
  message(get('status'),'');
  if(!id)return;
  message(get('status'),'Загрузка…');
  await pendingSaves.get(id);
  if(!current(g))return;
  const api=app();
  if(!api?.GetSkinWardrobe){
   message(get('status'),'Не удалось открыть гардероб Sintet ID.');
   return;
  }
  const results=await Promise.allSettled([api.GetSkinWardrobe(id),api.GetCapeWardrobe(id)]);
  if(!current(g))return;
  const [skinResult,capeResult]=results;
  skins=skinResult.status==='fulfilled'?skinResult.value:null;
  capes=capeResult.status==='fulfilled'?capeResult.value:null;
  if(skins)renderSkins();
  if(capes)renderCapes();
  displayWardrobeView();
  get('content').hidden=!skins&&!capes;
  expand.disabled=!skins&&!capes;
  get('retry').hidden=Boolean(skins&&capes);
  message(get('status'),skins&&capes?'':String(results.find(result=>result.status==='rejected').reason));
  if(skins||capes)void updatePreview(Boolean(capes?.equipped));
 }
 async function save(action,commit){
  if(!id||!open()||busy)return;
  const g=generation, account=id;
  closeRemoval();
  setBusy(true);
  message(get('status'),'');
  const operation=Promise.resolve().then(()=>action(app(),account));
  const settled=operation.then(()=>{},()=>{});
  pendingSaves.set(account,settled);
  try{
   const result=await operation;
   if(current(g)&&result)commit(result);
  }catch(error){
   if(current(g))message(get('status'),String(error));
  }finally{
   if(pendingSaves.get(account)===settled)pendingSaves.delete(account);
   if(current(g))setBusy(false);
  }
 }
 function commitSkin(result){
  skins=result;
  renderSkins();
  void updatePreview(false);
 }
 function applySkin(key){
  if((skins.skin.key||'')!==key)void save((api,id)=>api.ApplyWardrobeSkin(id,key),commitSkin);
 }
 function applyCape(cape){
  if(capes.equipped===cape){
   turn(Boolean(cape));
   return;
  }
  void save((api,id)=>api.EquipWardrobeCape(id,cape),result=>{
   capes=result;
   renderCapes();
   void updatePreview(Boolean(cape));
  });
 }
 function account(state){
  const next=state?.provider==='sintet'?state.account?.id||'':'';
  if(id===next)return;
  id=next;
  ++generation;
  ++previewJob;
  cancelTurn();
  skins=capes=null;
  resetCatalog();
  showCatalog=false;
  loadedSkin=loadedCape='';
  images.clear();
  viewer?.resetCape();
  viewer?.resetSkin();
  canvas.hidden=false;
  get('minecraft-preview').hidden=true;
  message(get('model-status'),'');
  get('turn').hidden=true;
  get('skins').replaceChildren();
  get('capes').replaceChildren();
  if(open())void refresh();
 }
 get('toggle').addEventListener('click',event=>{
  if(expanded()){
   event.preventDefault();
   closeWardrobePage();
   return;
  }
  account(window.SintetIdentity?.current());
 });
 get('retry').onclick=()=>void refresh();
 get('default-mode').onchange=event=>{
  const checked=event.target.checked;
  event.target.checked=skins?.defaultSkinMode==='minecraft';
  void save((api,id)=>api.SetDefaultSkinMode(id,checked?'minecraft':'steve'),commitSkin);
 };
 get('upload').onclick=()=>void save((api,id)=>api.PickWardrobeSkin(id,get('skin-type').value),commitSkin);
 get('catalog').onclick=()=>{
  showCatalog=!showCatalog;
  renderCapes();
  get('capes').scrollLeft=0;
 };
 get('turn').onclick=()=>turn(!wantsBack);
 panel.addEventListener('beforetoggle',event=>{
  if(event.newState==='open'&&!expanded()){
   resetCatalog();
   wardrobeView='skins';
  }
 });
 panel.addEventListener('toggle',()=>{
  if(expanded())return;
  get('toggle').setAttribute('aria-expanded',String(open()));
  if(open())void refresh();
  else{
   closeRemoval();
   ++generation;
   ++previewJob;
   ++catalogRevision;
   cancelTurn();
   if(viewer)viewer.renderPaused=true;
  }
 });
 window.addEventListener('sintet:identity',event=>account(event.detail));
})();
