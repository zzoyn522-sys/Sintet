// The Free form reserves a future quota, not access to PIX. Consent stays in
// this modal, and only an authoritative reservation receipt can show success.
export function createPixFreeFlow(dialog,{reduceMotion,accountID,claim,translate=key=>key}){
 const q=id=>dialog.querySelector('#'+id);
 const stages=['initial','offer','loading','done'];
 const steps={initial:q('pix-access-initial'),offer:q('pix-free-offer'),loading:q('pix-free-loading'),done:q('pix-free-done')};
 const titles={initial:q('pix-access-title'),offer:q('pix-free-title'),loading:q('pix-free-loading-title'),done:q('pix-free-done-title')};
 const descriptions={initial:'pix-access-description',offer:'pix-free-description',loading:'pix-free-loading-description',done:'pix-free-done-description'};
 const openButton=q('pix-free-open'),form=steps.offer,age=q('pix-free-age'),terms=q('pix-free-terms');
 const submit=q('pix-free-submit'),error=q('pix-free-error');
 const failed='Не удалось подтвердить резерв. Попробуй ещё раз позднее.';
 const signIn='Войдите через Sintet ID, чтобы оформить заявку.';
 let stage='initial',shownAccount='',pending=null,inFlight=null;
 let sizeAnimation=null,contentAnimation=null;

 function syncSubmit(){submit.disabled=!!inFlight||!age.checked||!terms.checked;}
 function setError(message=''){
  error.hidden=!message;
  if(message)error.textContent=translate(message);
 }
 function cancelMotion(){
  const size=sizeAnimation,content=contentAnimation;
  sizeAnimation=contentAnimation=null;
  size?.cancel();content?.cancel();
  dialog.removeAttribute('data-free-animating');
  dialog.style.removeProperty('--pix-free-stage-width');
 }
 function setStage(next,{animate=true,focus=true}={}){
  const moving=animate&&dialog.open&&stage!==next&&!reduceMotion.matches;
  // Capture the currently displayed dimensions before canceling an interrupted
  // transition; then measure the new stage in its CSS-defined natural size.
  const from=moving?dialog.getBoundingClientRect():null;
  cancelMotion();
  if(next==='loading'&&stage==='offer'&&dialog.open){
   // Hold the complete offer height through the loading stage; even a fast
   // submit during expansion should continue growing, not shrink early.
   dialog.style.setProperty('--pix-free-loading-height',dialog.getBoundingClientRect().height+'px');
  }else if(next!=='loading')dialog.style.removeProperty('--pix-free-loading-height');
  stage=next;
  dialog.dataset.freeStage=next;
  for(const name of stages)steps[name].hidden=name!==next;
  dialog.setAttribute('aria-labelledby',titles[next].id);
  dialog.setAttribute('aria-describedby',descriptions[next]);
  dialog.scrollTop=0;
  if(moving){
   const to=dialog.getBoundingClientRect();
   if(from.width>0&&from.height>0&&to.width>0&&to.height>0&&
     (Math.abs(from.width-to.width)>.5||Math.abs(from.height-to.height)>.5)){
    // Keep the entering content at its final measured width while only the
    // outer shell morphs. Text never rewraps or scales between frames.
    const contentWidth=steps[next].getBoundingClientRect().width;
    if(contentWidth>0)dialog.style.setProperty('--pix-free-stage-width',contentWidth+'px');
    dialog.setAttribute('data-free-animating','');
    const animation=dialog.animate([
     {width:from.width+'px',height:from.height+'px'},
     {width:to.width+'px',height:to.height+'px'},
    ],{duration:320,easing:'cubic-bezier(.2,.75,.2,1)'});
    sizeAnimation=animation;
    const settle=()=>{if(sizeAnimation===animation){
     sizeAnimation=null;dialog.removeAttribute('data-free-animating');
     dialog.style.removeProperty('--pix-free-stage-width');
    }};
    animation.finished.then(settle,settle);
   }
   const enter=steps[next].animate([{opacity:0,transform:'translateY(5px)'},{opacity:1,transform:'none'}],
    {duration:230,easing:'cubic-bezier(.2,.75,.2,1)',delay:30,fill:'backwards'});
   contentAnimation=enter;
   const settle=()=>{if(contentAnimation===enter)contentAnimation=null;};
   enter.finished.then(settle,settle);
  }
  if(focus&&dialog.open)(next==='initial'?openButton:titles[next]).focus({preventScroll:true});
 }
 function cancelPending(){
  if(pending)clearTimeout(pending.timer);
  pending=null;
  // The bridge cannot abort an HTTP request already dispatched. Keep its
  // in-flight lock until it finishes, but never render a canceled receipt.
 }
 function reset(){
  cancelPending();
  age.checked=terms.checked=false;
  setError();syncSubmit();
  setStage('initial',{animate:false,focus:false});
 }
 function close(){
  if(dialog.open)dialog.close();
  reset();
 }
 function show(){
  if(dialog.open)return;
  reset();
  shownAccount=accountID();
  dialog.showModal();
 }
 function reconcileIdentity(){
  if(!dialog.open)return;
  const current=accountID();
  if(shownAccount===current)return;
  shownAccount=current;
  reset();
  openButton.focus({preventScroll:true});
 }

 openButton.addEventListener('click',()=>{
  if(!dialog.open||stage!=='initial')return;
  setError();syncSubmit();setStage('offer');
 });
 q('pix-free-back').addEventListener('click',()=>{
  if(stage!=='offer')return;
  age.checked=terms.checked=false;
  setError();syncSubmit();setStage('initial');
 });
 for(const checkbox of [age,terms])checkbox.addEventListener('change',syncSubmit);
 form.addEventListener('submit',async event=>{
  event.preventDefault();
  if(!dialog.open||stage!=='offer'||pending||inFlight||!age.checked||!terms.checked)return;
  const account=accountID();
  if(!account){setError(signIn);return;}
  if(typeof claim!=='function'){setError(failed);return;}
  setError();
  const request={account,timer:0};
  pending=inFlight=request;
  syncSubmit();setStage('loading');
  const started=performance.now();
  let receipt;
  try{receipt=await claim(account,true,true);}catch{/* Keep the form retryable. */}
  finally{
   if(inFlight===request)inFlight=null;
   syncSubmit();
  }
  if(pending!==request||!dialog.open||stage!=='loading')return;
  request.timer=setTimeout(()=>{
   if(pending!==request||!dialog.open||stage!=='loading')return;
   pending=null;
   // Account switches can race with the HTTP response. Do not display a
   // reservation for a user other than the one who submitted the form.
   if(accountID()!==request.account){
    age.checked=terms.checked=false;
    setError(accountID()?failed:signIn);syncSubmit();setStage('offer');return;
   }
   if(receipt?.reserved===true&&receipt.accessGranted===false){
    age.checked=terms.checked=false;
    setError();syncSubmit();setStage('done');
   }else{setError(failed);syncSubmit();setStage('offer');}
  },Math.max(0,(reduceMotion.matches?100:820)-(performance.now()-started)));
 });
 q('pix-free-close').addEventListener('click',close);
 dialog.addEventListener('cancel',event=>{event.preventDefault();close();});
 dialog.addEventListener('close',()=>{if(!dialog.open)reset();});
 window.addEventListener('resize',()=>{cancelMotion();dialog.style.removeProperty('--pix-free-loading-height');});
 reduceMotion.addEventListener('change',()=>{if(reduceMotion.matches)cancelMotion();});
 reset();
 return {show,close,reconcileIdentity};
}
