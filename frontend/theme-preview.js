(() => {
 const preview=window.SintetThemePreview;
 if(!preview)return;
 const screen=location.pathname.split('/').at(-1);
 const account={id:'00000000-0000-4000-8000-000000000001',username:'Design',handle:'design'};
 const game={id:'1.21.1',base:'1.21.1',loader:'vanilla',type:'release'};
 const settings={interfaceLanguage:'ru',gameDirectory:'C:\\Users\\Design\\Documents\\Sintet\\Minecraft',instanceMode:'shared',width:1280,height:720,javaPath:'',memoryMB:4096,autoMemory:true,workshopLanguage:'ru'};
 const methods={
  GetSettings:()=>({interfaceLanguage:'ru',settings,defaults:settings,systemMemoryMB:16384,effectiveMemoryMB:4096}),
  DefaultAppearance:()=>preview.defaults,
  GetAppearanceLibrary:()=>({current:preview.current,slots:[{name:'Design',settings:preview.current}],activeSlot:1}),
  Installations:()=>[game],
  ListVersions:()=>({versions:[game],latest:game.id}),
  VersionVariants:()=>({variants:[]}),
  State:()=>({busy:false}),
  GetNetworkStatus:()=>({online:true}),
  InternetAvailable:()=>true,
  IdentityState:()=>({provider:'sintet',account,active:'design',profiles:[{key:'design',provider:'sintet',username:'Design',account,active:true}]}),
  LauncherImportState:()=>({seen:true}),
  ProfileActivity:()=>({minecraftMs:0,launcherMs:0}),
  LauncherVersion:()=>preview.version,
  LauncherDisplayVersion:()=>preview.version,
  WorkshopTargets:()=>[],
  FriendsState:()=>({friends:[],requests:[],invites:[]}),
  MinecraftNews:()=>[{title:'Minecraft Java Edition'}],
 };
 window.go={main:{App:new Proxy(methods,{get:(target,key)=>key==='then'?undefined:async(...args)=>target[key]?.(...args)})}};
 if(preview.native){
  // Preview state is synthetic and stays inside this ephemeral WebKit child.
  const items=new Map();
  Object.defineProperty(window,'localStorage',{configurable:true,value:{getItem:k=>items.get(String(k))??null,setItem:(k,v)=>items.set(String(k),String(v)),clear:()=>items.clear(),removeItem:k=>items.delete(String(k)),key:i=>[...items.keys()][i]??null,get length(){return items.size}}});
 }
 localStorage.setItem('sintet-social-guide-v1','accepted');
 localStorage.setItem('sintet.selectedProfile',JSON.stringify(game));
 localStorage.setItem('sintet.newsCollapsed','true');
 const root=document.documentElement;
 const selectScreen=async name=>{
  root.dataset.themePreviewReady='false';
  try{
   if(name==='profile'){
    window.SintetPage('home');
    if(!document.querySelector('#account-dialog').open)document.querySelector('#account-button').click();
   }else{
    if(document.querySelector('#account-dialog').open)await window.SintetAccount.close();
    window.SintetPage(name==='settings'?'settings':'home');
    if(name==='settings')document.querySelector('#settings-tab-appearance').click();
   }
   await document.fonts.ready;
   await new Promise(r=>setTimeout(r,600));
   if(preview.native){
    const active=document.querySelector('.page:not(.hidden)')?.id;
    if(active!==(name==='settings'?'settings':'home') || (name==='profile')!==document.querySelector('#account-dialog').open || (name==='settings' && document.querySelector('#settings-appearance').hidden))throw Error('preview view did not switch: '+name);
    if(root.dataset.launcherTheme!==preview.current.theme || root.style.getPropertyValue('--launcher-accent').trim().toLowerCase()!==String(preview.current.accent).toLowerCase())throw Error('theme was not applied: '+root.dataset.launcherTheme+' / '+root.style.getPropertyValue('--launcher-accent'));
   }
   root.dataset.themePreviewReady='true';
  }catch(e){root.dataset.themePreviewError=String(e);}
 };
 window.addEventListener(preview.native?'DOMContentLoaded':'load',async()=>{
  try{
   const css=document.createElement('style');
   css.textContent='*,*::before,*::after{animation:none!important;transition:none!important;caret-color:transparent!important}';
   document.head.append(css);
   await window.SintetSettings.ready;
   await window.SintetAppearance.ready;
   window.SintetAccount.setAccount(account);
   const background=document.querySelector('#appearance-background img');
   if(preview.native && preview.current.background){if(!background?.src)throw Error('theme background missing');await background.decode();}
   else if(background?.src&&preview.current.background)await background.decode().catch(()=>{});
   if(preview.current.fontFile){await document.fonts.load('14px SintetImported').catch(()=>[]);if(preview.native){for(let i=0;i<40&&!root.style.getPropertyValue('--imported-font');i++)await new Promise(r=>setTimeout(r,100));if(!root.style.getPropertyValue('--imported-font'))throw Error('theme font was not loaded');}}
   if(preview.native && preview.current.mascotFile){const mascot=new Image();mascot.src='/custom-background/'+encodeURIComponent(preview.current.mascotFile);await mascot.decode();}
   await document.fonts.ready;
   window.SintetThemePreviewSelect=selectScreen;
   await selectScreen(screen);
  }catch(e){root.dataset.themePreviewError=String(e);}
 });
})();