// Linux desktop capabilities are discovered, not inferred from the existence of JS bindings.
(() => {
 if (!/Linux/i.test(navigator.userAgent) || window.SintetThemePreview) return;
 const root=document.documentElement;
 root.dataset.platform='linux';
 const custom=document.querySelector('#java-mode option[value="custom"]');
 if(custom) custom.textContent=custom.textContent.replace('java.exe','Java');
 const path=document.getElementById('ws-build-java-path'); if(path)path.placeholder=path.placeholder.replace('javaw.exe','java');
 const startup=document.getElementById('start-with-windows')?.closest('label');
 if(startup) for(const n of startup.childNodes) if(n.nodeType===Node.TEXT_NODE)n.textContent=n.textContent.replace(/Windows/g,'Linux');
 let pending=false,last=0;
 const refresh=async()=>{
  if(pending || Date.now()-last<1200)return;
  const api=window.go?.main?.App;if(!api?.LinuxDesktopCapabilities)return;
  pending=true;try{
   const caps=await api.LinuxDesktopCapabilities();last=Date.now();
   window.sintetLinuxDesktop=caps;root.dataset.linuxTray=String(caps.tray);
   for(const n of document.querySelectorAll('#game-start-action option[value="tray"],#close-action option[value="tray"]')) {
    n.disabled=!caps.tray;window.SintetUI?.select?.refresh?.(n.closest('select'));
   }
   const tr=document.getElementById('minimize-to-tray');if(tr){tr.disabled=!caps.tray;tr.closest('label')?.classList.toggle('disabled',!caps.tray);}
   const si=document.getElementById('start-in-tray');if(si)si.disabled=!caps.tray||!document.getElementById('start-with-windows')?.checked;
   dispatchEvent(new CustomEvent('sintet:linux-desktop',{detail:caps}));
  }catch{}finally{pending=false;}
 };
 let attempts=0;const wait=setInterval(()=>{if(window.go?.main?.App?.LinuxDesktopCapabilities||++attempts>=45){clearInterval(wait);void refresh();}},180);
 addEventListener('focus',refresh);document.addEventListener('visibilitychange',()=>{if(!document.hidden)void refresh()});
 document.addEventListener('pointerdown',e=>{if(e.target.closest?.('#game-start-action,#close-action,.behavior-card,#ws-theme-portal,input[type=color]'))void refresh()},{passive:true});
 void refresh();
})();
