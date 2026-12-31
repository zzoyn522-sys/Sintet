(() => {
 const badgeID='pix-free-reservation-badge',hintID='pix-free-reservation-hint';
 const dialog=document.getElementById('account-dialog');
 const translate=key=>window.SintetText?.translate(key)??key;
 const format=(key,value)=>window.SintetText?.format?.(key,value)??translate(key).replace('%s',value);
 let badge,hint,hintStatus,reservation,hintTimer;

 function normalize(receipt){
  if(receipt?.reserved!==true)return null;
  if(receipt.startsAt==null&&receipt.endsAt==null)return {startsAt:null,endsAt:null};
  if(typeof receipt.startsAt!=='string'||typeof receipt.endsAt!=='string')return null;
  const startsAt=Date.parse(receipt.startsAt),endsAt=Date.parse(receipt.endsAt);
  if(!Number.isFinite(startsAt)||!Number.isFinite(endsAt)||endsAt<=startsAt)return null;
  return {startsAt,endsAt};
 }
 function statusText(){
  if(reservation.endsAt===null)return translate('Резерв: 12 месяцев с публичного запуска');
  const locale=document.documentElement.lang||'ru';
  const date=new Intl.DateTimeFormat(locale,{dateStyle:'medium',timeZone:'UTC'}).format(reservation.endsAt);
  const key=Date.now()>=reservation.endsAt?'Срок истёк %s':'Резерв до %s';
  return format(key,date);
 }
 function updateCopy(){
  if(!badge||!reservation)return;
  const status=statusText();
  if(badge.getAttribute('aria-description')!==status)badge.setAttribute('aria-description',status);
  if(hintStatus&&hintStatus.textContent!==status)hintStatus.textContent=status;
 }
 function hintOpen(){return !!hint?.matches(':popover-open')}
 function close(){
  clearTimeout(hintTimer);hintTimer=undefined;
  badge?.removeAttribute('aria-describedby');
  if(hintOpen())hint.hidePopover();
 }
 function placeHint(){
  if(!badge?.isConnected||!dialog?.open||!badge.getClientRects().length){close();return;}
  const rect=badge.getBoundingClientRect(),width=hint.offsetWidth,height=hint.offsetHeight;
  const left=Math.max(10,Math.min(rect.left+rect.width/2-width/2,innerWidth-width-10));
  const below=rect.bottom+8,preferred=below+height<=innerHeight-10?below:rect.top-height-8;
  const top=Math.max(10,Math.min(preferred,innerHeight-height-10));
  hint.style.left=left+'px';hint.style.top=top+'px';
 }
 function makeHint(){
  const node=document.createElement('div');
  node.id=hintID;
  node.className='pix-free-reservation-hint';
  node.setAttribute('popover','manual');
  node.setAttribute('role','tooltip');
  node.setAttribute('data-no-translate','');
  const logo=document.createElement('img');
  logo.className='pix-free-reservation-logo';
  logo.src='assets/brand/pix-icon.svg';
  logo.alt='';logo.draggable=false;
  const title=document.createElement('strong');
  title.textContent='PIX Free';
  const separator=document.createElement('span');
  separator.className='pix-free-reservation-separator';
  separator.textContent='·';separator.setAttribute('aria-hidden','true');
  hintStatus=document.createElement('span');
  hintStatus.className='pix-free-reservation-status';
  node.append(logo,title,separator,hintStatus);
  document.body.append(node);
  return node;
 }
 function show(delay=420){
  clearTimeout(hintTimer);hintTimer=undefined;
  const anchor=badge;
  const reveal=()=>{
   hintTimer=undefined;
   if(badge!==anchor||!badge?.isConnected||!dialog?.open||!reservation)return;
   hint??=makeHint();
   updateCopy();
   if(!hintOpen())hint.showPopover();
   badge.setAttribute('aria-describedby',hintID);
   placeHint();
  };
  if(hintOpen()||delay===0)reveal();
  else hintTimer=setTimeout(reveal,delay);
 }
 function makeBadge(){
  const node=document.createElement('button');
  node.id=badgeID;
  node.className='pix-free-reservation-badge';
  node.type='button';
  node.setAttribute('aria-label','PIX Free');
  node.setAttribute('data-no-translate','');
  node.innerHTML='<svg viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="13" r="8"/><path d="M12 9v4l3 2M10 2h4M12 2v3m5.65 2.35 1.85-1.85"/></svg>';
  node.addEventListener('mouseenter',()=>show());
  node.addEventListener('mouseleave',()=>{if(document.activeElement!==node)close()});
  node.addEventListener('focus',()=>show(0));
  node.addEventListener('blur',()=>{if(!node.matches(':hover'))close()});
  node.addEventListener('click',()=>show(0));
  return node;
 }
 function render(target,receipt){
  // Reservation information belongs only to the current account dialog.
  if(!target||target!==document.getElementById('account-title')||!dialog?.contains(target))return;
  const row=document.getElementById('account-handle-row');
  if(!row||!dialog.contains(row))return;
  const next=normalize(receipt);
  if(!next){
   close();badge?.remove();badge=undefined;reservation=undefined;return;
  }
  if(badge&&!badge.isConnected){close();badge=undefined;}
  reservation=next;
  badge??=makeBadge();
  if(row.lastElementChild!==badge)row.append(badge);
  updateCopy();
  if(hintOpen())placeHint();
 }
 document.addEventListener('keydown',event=>{
  if(event.key!=='Escape')return;
  const open=hintOpen();
  close();
  if(open){event.preventDefault();event.stopPropagation();}
 },true);
 dialog?.addEventListener('close',close);
 window.addEventListener('resize',()=>{if(hintOpen())placeHint()});
 document.addEventListener('scroll',()=>{if(hintOpen())placeHint()},{capture:true,passive:true});
 document.addEventListener('visibilitychange',()=>{if(document.hidden)close()});
 // The standard translator and language selector update later in this event.
 window.addEventListener('sintet:settings',()=>queueMicrotask(()=>{
  updateCopy();
  if(hintOpen())placeHint();
 }));
 window.SintetPixFreeBadge={render,close};
})();
