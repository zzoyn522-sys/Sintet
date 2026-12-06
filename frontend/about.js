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
 const partnerList = dialog.querySelector('#about-partners-list');
 const partnerEmpty = dialog.querySelector('#about-partners-empty');
 let partnersLoadedAt = 0;
 let partnersLoading = false;

 function renderPartner({name, subtitle, description, links, avatarUrl}) {
  const item = document.createElement('li');
  const details = document.createElement('details');
  const heading = document.createElement('summary');
  heading.className = 'about-partner-heading';
  const avatar = document.createElement('span');
  avatar.className = 'about-partner-avatar';
  avatar.setAttribute('aria-hidden', 'true');
  avatar.textContent = Array.from(name)[0] || '';
  if (avatarUrl) {
   const image = document.createElement('img');
   image.alt = '';
   image.addEventListener('load', () => avatar.replaceChildren(image), {once:true});
   image.src = avatarUrl;
  }
  const identity = document.createElement('span');
  identity.setAttribute('data-no-translate', '');
  const title = document.createElement('strong');
  title.textContent = name;
  identity.append(title);
  if (subtitle) {
   const tagline = document.createElement('small');
   tagline.textContent = subtitle;
   identity.append(tagline);
  }
  const chevron = document.createElement('span');
  chevron.className = 'about-partner-chevron';
  chevron.setAttribute('aria-hidden', 'true');
  heading.append(avatar, identity, chevron);

  const content = document.createElement('div');
  content.className = 'about-partner-content';
  content.setAttribute('data-no-translate', '');
  if (description) {
   const paragraph = document.createElement('p');
   paragraph.textContent = description;
   content.append(paragraph);
  }
  for (const {label, url} of links || []) {
   let address;
   try { address = new URL(url); } catch { continue; }
   if (!['http:', 'https:'].includes(address.protocol)) continue;
   const link = document.createElement('a');
   link.href = address.href;
   link.target = '_blank';
   link.rel = 'noopener noreferrer';
   link.textContent = label + ' ↗';
   link.addEventListener('click', event => {
    if (!window.runtime?.BrowserOpenURL) return;
    event.preventDefault();
    window.runtime.BrowserOpenURL(address.href);
   });
   content.append(link);
  }
  if (content.childElementCount) {
   details.append(heading, content);
   item.append(details);
  } else {
   const row = document.createElement('div');
   row.className = 'about-partner-heading';
   row.append(avatar, identity);
   item.append(row);
  }
  return item;
 }

 async function loadPartners() {
  if (partnersLoading || Date.now() - partnersLoadedAt < 5 * 60 * 1000) return;
  const api = window.go?.main?.App;
  if (!api?.LauncherPartnerships) return;
  partnersLoading = true;
  const translate = window.SintetText.translate;
  if (partnerList.hidden) partnerEmpty.textContent = translate('Загружаем партнёров…');
  try {
   const partners = await api.LauncherPartnerships();
   partnerList.replaceChildren(...(partners || []).map(renderPartner));
   partnerList.hidden = !partnerList.childElementCount;
   partnerEmpty.hidden = !partnerList.hidden;
   partnerEmpty.textContent = translate('Пока нет партнёров');
   partnersLoadedAt = Date.now();
  } catch {
   if (partnerList.hidden) partnerEmpty.textContent = translate('Не удалось загрузить партнёров.');
  } finally {
   partnersLoading = false;
  }
 }
 let details;

 trigger.addEventListener('click',()=>{
  if(!dialog.open)dialog.showModal();
  void loadPartners();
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
