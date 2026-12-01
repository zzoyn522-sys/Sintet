(() => {
 const trigger=document.querySelector('#app-version');
 const dialog=document.querySelector('#about-dialog');
 const close=dialog.querySelector('[data-about-close]');
 const channel=document.querySelector('#about-channel');
 const version=document.querySelector('#about-version');
 const versionLabel=document.querySelector('#app-version-label');
 const copy=document.querySelector('#about-copy');
 const status=document.querySelector('#about-copy-status');
 const channelLabels={
  stable:'Публичный релиз',
  beta:'Публичная бета',
  test:'Для тестировщиков',
  dev:'Для разработчиков',
 };
 let details;

 trigger.addEventListener('click',()=>{
  if(!dialog.open)dialog.showModal();
 });
 close.addEventListener('click',()=>dialog.close());
 dialog.addEventListener('click',event=>{
  if(event.target!==dialog)return;
  const {left,right,top,bottom}=dialog.getBoundingClientRect();
  if(event.clientX<left||event.clientX>right||event.clientY<top||event.clientY>bottom)dialog.close();
 });
 for(const link of dialog.querySelectorAll('[data-about-link]')){
  link.addEventListener('click',async()=>{
   try {
    await window.go.main.App.OpenCommunity(link.dataset.aboutLink);
   } catch(error) {
    window.toast?.(window.SintetText.translate(String(error?.message||error)));
   }
  });
 }
 copy.addEventListener('click',async()=>{
  const translate=window.SintetText.translate;
  try {
   await navigator.clipboard.writeText('Sintet '+details.label+' · '+translate('Номер сборки')+' '+details.build);
   status.textContent=translate('Информация о сборке скопирована');
   window.toast?.(status.textContent);
  } catch {
   status.textContent=translate('Не удалось скопировать информацию о сборке');
   window.toast?.(status.textContent);
  }
 });

 void window.SintetSettings.ready.then(async()=>{
  const api=window.go?.main?.App;
  if(!api)return;
  if(!api.LauncherBuildInfo){
   const label=await api.LauncherDisplayVersion?.();
   if(label){
    versionLabel.textContent='Sintet '+label;
    version.textContent=label;
   }
   return;
  }
  details=await api.LauncherBuildInfo();
  versionLabel.textContent='Sintet '+details.label;
  version.textContent=details.label;
  const label=channelLabels[details.channel];
  if(label){
   channel.textContent=label;
   channel.hidden=false;
  }
  if(details.build){
   document.querySelector('#about-build-number').textContent=details.build;
   dialog.querySelector('.about-build').hidden=false;
   copy.hidden=false;
  }
 }).catch(()=>{});
})();
