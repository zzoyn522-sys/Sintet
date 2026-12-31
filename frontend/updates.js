(() => {
 const button=document.querySelector('#update-button');
 if(!button)return;
 const q=selector=>document.querySelector(selector),wait=ms=>new Promise(resolve=>setTimeout(resolve,ms));
 let api=null,checking=false,pollTimer=0,lastState=null;
 const testerSettings=q('#tester-update-settings'),channel=q('#tester-update-channel'),returnOfficial=q('#tester-return-official');
 const openDev=q('#tester-open-dev'),testerNote=q('#update-channel-tester-note'),confirmReturn=q('#update-channel-confirm');
 const rollbackOpen=q('#beta-rollback-open'),rollbackCancel=q('#beta-rollback-cancel');
 const rollbackConfirm=q('#beta-rollback-confirm'),rollbackTarget=q('#beta-rollback-target');
 let betaRunning=false,rollbackBusy=false,rollbackOffer=null;
 const windowsPublic=['stable','beta'],windowsTester=['test','dev'];
 const linuxPublic=['stable'],linuxTester=['test'];
 const linuxPlatform=state=>state?.channel==='alpha'||!!state?.linuxStatus||document.documentElement.dataset.platform==='linux'||/Linux/i.test(navigator.userAgent);
 const allowedChannels=state=>[...(linuxPlatform(state)?linuxPublic:windowsPublic),...(state?.tester?(linuxPlatform(state)?linuxTester:windowsTester):[])];
 const officialChannel=()=> 'stable';
 const linuxCheck=q('#linux-update-check'),linuxRollback=q('#linux-update-rollback'),linuxStatus=q('#linux-update-status');
 const channelSummary=q('#update-channel-summary'),confirmTitle=q('#update-channel-confirm-title'),confirmBody=q('#update-channel-confirm-body');
 let channelBusy=false,checkAgain=false,settingsEpoch=0;
 function selectedChannel(state) {
  const name=String(state?.channel||'');
  return allowedChannels(state).includes(name)?name:officialChannel(state);
 }
 function renderChannel(state) {
  if(!testerSettings||!channel)return;
  const linux=linuxPlatform(state),current=selectedChannel(state),tester=!!state.tester;
  const allowed=allowedChannels(state);
  const existing=Array.from(channel.options).map(option=>option.value);
  if(existing.join('|')!==allowed.join('|')){
   const labels={stable:linux?'Alpha':'Стабильный',beta:'BETA',test:'TEST',dev:'DEV'};
   channel.replaceChildren(...allowed.map(name=>new Option(labels[name],name)));
  }
  testerSettings.hidden=false;
  channel.value=current;
  channel.disabled=channelBusy||!!state.downloading||(linux&&(!!state.checking||rollbackBusy));
  if(channelSummary&&linux)channelSummary.textContent='Alpha: официальный канал Sintet для Linux.';
  returnOfficial.hidden=current!==officialChannel(state)||!state.canReturn;
  if(linux){
   returnOfficial.textContent='Установить официальную версию Alpha';
   if(confirmTitle)confirmTitle.textContent='Установить официальную версию Alpha?';
   if(confirmBody)confirmBody.textContent='Лаунчер установит официальную версию Alpha. Потребуется перезапуск.';
  }
  openDev.hidden=linux||!tester||!state.devInstalled;
  testerNote.hidden=!tester;
  openDev.disabled=channel.disabled;
  returnOfficial.disabled=channel.disabled;
  rollbackOpen.hidden=linux||!betaRunning||current!=='beta'||!!state.rollback;
  rollbackCancel.hidden=linux||!betaRunning||current!=='beta'||!state.rollback;
  rollbackOpen.disabled=channel.disabled||rollbackBusy;
  rollbackCancel.disabled=channel.disabled||rollbackBusy;
  if(linuxStatus){
   linuxStatus.hidden=!linux;
   if(linux)linuxStatus.textContent=(state.linuxStatus||'Проверка подписанных обновлений')+(state.error?' '+state.error:'');
  }
  if(linuxCheck){linuxCheck.hidden=!linux;linuxCheck.disabled=channel.disabled||checking||rollbackBusy;}
  if(linuxRollback){linuxRollback.hidden=!linux||!state.linuxRollback;linuxRollback.disabled=channel.disabled||rollbackBusy||checking;}
  if(rollbackConfirm.open&&(linux||!betaRunning||current!=='beta'||state.downloading))rollbackConfirm.close('cancel');
  if(confirmReturn.open&&(returnOfficial.hidden||state.downloading))confirmReturn.close('cancel');
  window.SintetUI?.select.refresh(channel);
 }
 const reducedMotion=matchMedia('(prefers-reduced-motion: reduce)');
 const pixelParts=['stem','tip','tray'].map(part=>q('.update-pixel-'+part));
 const pixelKeyframes=[
  [{opacity:.35,transform:'translateY(-3px)'},{offset:.22,opacity:1,transform:'translateY(-2px)'},
   {offset:.57,transform:'translateY(2px)'},{offset:.76,transform:'translateY(-1px)'},{transform:'translateY(0)'}],
  [{opacity:.4,transform:'translateY(-5px)'},{offset:.14,opacity:.4,transform:'translateY(-5px)'},
   {offset:.32,opacity:1,transform:'translateY(-2px)'},{offset:.57,transform:'translateY(2px)'},
   {offset:.76,transform:'translateY(-1px)'},{transform:'translateY(0)'}],
  [{transform:'translateY(0)'},{offset:.45,transform:'translateY(0)'},{offset:.58,transform:'translateY(1px)'},
   {offset:.75,transform:'translateY(0)'},{transform:'translateY(0)'}],
 ];
 let cueAnimations=[];
 function cancelCue(){
  for(const animation of cueAnimations)animation.cancel();
  cueAnimations=[];
 }
 function syncVisualMotion(){
  const allowed=!button.hidden&&!document.hidden&&!reducedMotion.matches;
  const phase=button.dataset.updatePhase;
  button.toggleAttribute('data-update-motion',allowed&&['prepare','download'].includes(phase));
  if(!allowed||phase!=='ready')cancelCue();
 }
 function playReadyCue(){
  if(button.hidden||button.disabled||document.hidden||reducedMotion.matches||button.dataset.updatePhase!=='ready')return;
  cancelCue();
  cueAnimations=pixelParts.flatMap((part,index)=>part?.animate
   ?[part.animate(pixelKeyframes[index],{duration:720,easing:'steps(8,end)'})]:[]);
 }
 reducedMotion.addEventListener('change',syncVisualMotion);
 document.addEventListener('visibilitychange',syncVisualMotion);
 button.addEventListener('pointerenter',playReadyCue);
 button.addEventListener('focus',playReadyCue);
 const ready=async()=>{for(let i=0;i<120&&!window.go?.main?.App;i++)await wait(100);return window.go?.main?.App};
 function render(state){
  if(!state)return;
  lastState=state;
  window.dispatchEvent(new CustomEvent('sintet:notification-update',{detail:state}));
  renderChannel(state);
  const active=!!state.available||!!state.downloading;
  const previousPhase=button.dataset.updatePhase;
  const previousHidden=button.hidden;
  const stage=state.stage||'';
  const total=Number(state.total)||0;
  const downloaded=Number(state.downloaded)||0;
  const rawPercent=Math.max(0,Math.min(100,Number(state.percent)||0));
  const phase=!state.downloading?'ready':stage==='Ждём завершения Minecraft'?'waiting'
   :stage==='Установка обновления'?'install'
   :stage==='Подготовка обновления'||(!stage&&!total&&rawPercent===0)?'prepare':'download';
  // Only promote to 100 once the reported bytes, or an explicit later
  // backend stage, confirm the transfer has finished.
  const percent=phase==='waiting'||phase==='install'?100
   :Math.floor(total>0&&downloaded<total?Math.min(99,rawPercent):rawPercent);
  button.hidden=!active;
  button.disabled=channelBusy||rollbackBusy||!!state.downloading;
  button.dataset.updatePhase=phase;
  button.classList.toggle('downloading',!!state.downloading);
  button.classList.toggle('update-error',!!state.error);
  button.style.setProperty('--update-progress',String(state.downloading&&phase!=='prepare'?percent/100:0));
  q('#update-percent').textContent=!state.downloading?'':phase==='prepare'?'—':percent+'%';
  syncVisualMotion();
  if(active&&phase==='ready'&&(previousHidden||previousPhase!=='ready'))playReadyCue();
  const {format,translate}=window.SintetText;
  const title=state.error?translate(state.error):state.downloading
   ?stage&&stage!=='Скачивание Sintet'?translate(stage):format('Загрузка Sintet %s%%',percent)
   :state.rollback?format('Откатить Sintet до %s',state.latestLabel||state.latestVersion)
   :state.latestVersion?format('Установить обновление Sintet %s',state.latestLabel||state.latestVersion):format('Доступно обновление Sintet');
  button.title=title;button.setAttribute('aria-label',title);
  if(state.downloading&&!pollTimer)pollTimer=setInterval(sync,400);
  if(!state.downloading&&pollTimer){clearInterval(pollTimer);pollTimer=0}
 }
 async function sync(){
  if(!api)return;
  const epoch=settingsEpoch;
  try{
   const state=await api.UpdateState();
   if(epoch!==settingsEpoch)return;
   if(lastState?.downloading&&state.error)window.toast?.(window.SintetText.translate(state.error));
   render(state);
  }catch{}
 }
 async function check(){
  if(!api||lastState?.downloading||channelBusy)return;
  if(checking){checkAgain=true;return}
  checking=true;
  if(lastState&&linuxPlatform(lastState))renderChannel(lastState);
  const epoch=settingsEpoch;
  try{
   const state=await api.CheckForUpdates();
   if(epoch===settingsEpoch)render(state);
  }catch(error){console.info('Sintet update check failed:',String(error))}
  finally{checking=false;if(lastState&&linuxPlatform(lastState))renderChannel(lastState);if(checkAgain){checkAgain=false;void check()}}
 }
 button.addEventListener('click',async()=>{
  if(!api||channelBusy||rollbackBusy||!lastState?.available||lastState.downloading)return;
  button.disabled=true;
  try{await api.InstallUpdate();await sync()}catch(error){button.disabled=false;const message=String(error?.message||error);button.title=message;button.setAttribute('aria-label',message);setTimeout(()=>{if(lastState)render(lastState)},2500)}
 });
 rollbackOpen.addEventListener('click',async()=>{
  if(!api?.BetaRollbackOffer||rollbackBusy||channelBusy||!betaRunning||selectedChannel(lastState)!=='beta'||lastState?.downloading||document.querySelector('dialog[open]'))return;
  const epoch=settingsEpoch;
  rollbackBusy=true;
  if(lastState)render(lastState);
  try{
   const offer=await api.BetaRollbackOffer();
   if(epoch!==settingsEpoch||selectedChannel(lastState)!=='beta'||lastState?.downloading||document.querySelector('dialog[open]'))return;
   if(!offer?.version||!offer?.sha256||!offer?.label)return;
   rollbackOffer=offer;
   rollbackTarget.textContent=offer.label;
   rollbackConfirm.returnValue='';
   rollbackConfirm.showModal();
  }catch(error){window.toast?.(window.SintetText.translate(String(error?.message||error)))}
  finally{rollbackBusy=false;if(lastState)render(lastState)}
 });
 rollbackConfirm.addEventListener('close',async()=>{
  const offer=rollbackOffer;rollbackOffer=null;
  if(rollbackConfirm.returnValue!=='install'||!offer||!api?.QueueBetaRollback||rollbackBusy||selectedChannel(lastState)!=='beta')return;
  rollbackBusy=true;
  try{await api.QueueBetaRollback(offer.version,offer.sha256);await sync();await api.InstallUpdate();await sync()}
  catch(error){await sync();window.toast?.(window.SintetText.translate(String(error?.message||error)))}
  finally{rollbackBusy=false;if(lastState)render(lastState)}
 });
 rollbackCancel.addEventListener('click',async()=>{
  if(!api?.CancelBetaRollback||rollbackBusy||lastState?.downloading)return;
  rollbackBusy=true;
  try{await api.CancelBetaRollback();await sync()}
  finally{rollbackBusy=false;if(lastState)render(lastState);void check()}
 });
 window.addEventListener('sintet:settings',()=>{if(lastState)render(lastState)});
 window.addEventListener('sintet:update-state',({detail})=>{if(detail)render(detail)});
 channel?.addEventListener('change',async()=>{
  const requested=channel.value;
  const current=selectedChannel(lastState);
  if(!api?.SetUpdateChannel||!lastState||channelBusy||lastState.downloading||(linuxPlatform(lastState)&&rollbackBusy)||requested===current||
   !allowedChannels(lastState).includes(requested)){
   if(lastState)renderChannel(lastState);
   return;
  }
  const epoch=++settingsEpoch;
  const previous=lastState;
  channelBusy=true;
  renderChannel({...previous,channel:requested});
  button.disabled=true;
  try{
   await api.SetUpdateChannel(requested);
   if(epoch===settingsEpoch){
    render({...previous,channel:requested,available:false,canReturn:false});
    await sync();
   }
  }catch(error){
   if(epoch===settingsEpoch)window.toast?.(window.SintetText.translate(String(error?.message||error)));
  }finally{
   channelBusy=false;
   if(lastState)render(lastState);
   void check();
  }
 });
 openDev?.addEventListener('click',async()=>{
  if(!lastState?.tester||!lastState?.devInstalled||channelBusy||lastState.downloading)return;
  try{await api?.OpenDevLauncher?.()}
  catch(error){window.toast?.(window.SintetText.translate(String(error?.message||error)))}
 });
 const canInstallOfficial=()=>api?.ReturnToOfficialVersion&&lastState?.canReturn&&selectedChannel(lastState)===officialChannel(lastState)&&!channelBusy&&!lastState.downloading&&(!linuxPlatform(lastState)||(!rollbackBusy&&!lastState.checking));
 returnOfficial?.addEventListener('click',()=>{
  if(!canInstallOfficial()||document.querySelector('dialog[open]'))return;
  confirmReturn.returnValue='';
  confirmReturn.showModal();
 });
 confirmReturn?.addEventListener('close',async()=>{
  if(confirmReturn.returnValue!=='install'||!canInstallOfficial())return;
  ++settingsEpoch;
  channelBusy=true;
  render(lastState);
  try{await api.ReturnToOfficialVersion();await sync()}
  catch(error){window.toast?.(window.SintetText.translate(String(error?.message||error)))}
  finally{channelBusy=false;if(lastState)render(lastState);void check()}
 });
 linuxCheck?.addEventListener('click',()=>void check());
 linuxRollback?.addEventListener('click',async()=>{
  if(!api?.RollbackLinuxUpdate||!lastState?.linuxRollback||!linuxPlatform(lastState)||lastState.downloading||lastState.checking||checking||channelBusy||rollbackBusy)return;
  if(!confirm(window.SintetText.translate('Вернуть предыдущую установленную версию Sintet Linux?')))return;
  rollbackBusy=true;if(lastState)render(lastState);
  try{await api.RollbackLinuxUpdate();await sync()}
  catch(error){window.toast?.(window.SintetText.translate(String(error?.message||error)))}
  finally{rollbackBusy=false;if(lastState)render(lastState)}
 });
 window.addEventListener('sintet:lobby-profile',()=>{
  ++settingsEpoch;
  if(lastState?.tester&&!lastState.downloading)render({...lastState,tester:false,devInstalled:false,canReturn:false,available:false});
  void check();
 });
 window.addEventListener('sintet:profile-badges',()=>void check());
 void ready().then(value=>{
  api=value;if(!api)return;
  Promise.resolve(api.LauncherBuildInfo?.()).then(info=>{betaRunning=info?.channel==='beta';if(lastState)render(lastState)}).catch(()=>{});
  void check();
  setInterval(check,5*60*1000);
  document.addEventListener('visibilitychange',()=>{if(!document.hidden)void check()});
  window.addEventListener('focus',()=>void check());
 });
})();
