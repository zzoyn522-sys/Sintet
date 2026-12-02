(() => {
 const presets={grass:'🌿',sword:'⚔️',crystal:'💎',copper:'🟠',chest:'📦',end:'🌌'};
 const isCustom=value=>/^custom:[a-f0-9]{64}$/.test(value||'');
 function render(target,value){
  if(target.dataset.icon===value)return;
  target.dataset.icon=value;
  target.replaceChildren();
  if(!value)return;
  if(value!=='minecraft'&&!isCustom(value)){target.textContent=presets[value]||presets.grass;return}
  const img=document.createElement('img');
  img.alt='';
  img.draggable=false;
  img.className=value==='minecraft'?'minecraft-game-icon':'custom-build-icon';
  img.onerror=()=>{if(target.contains(img))target.textContent=presets.grass};
  img.src=value==='minecraft'?'assets/launcher-import/minecraft.svg':'/build-icons/'+value.slice(7)+'.png';
  target.append(img);
 }
 function renderArtwork(target,value){
  if(!Object.hasOwn(presets,value)){render(target,value);return}
  if(target.dataset.icon===value)return;
  const namespace='http://www.w3.org/2000/svg';
  const icon=document.createElementNS(namespace,'svg');
  icon.setAttribute('viewBox','0 0 96 96');
  icon.setAttribute('aria-hidden','true');
  const artwork=document.createElementNS(namespace,'use');
  artwork.setAttribute('href','assets/build-icons/presets.svg#'+value);
  artwork.setAttribute('width','96');
  artwork.setAttribute('height','96');
  icon.append(artwork);
  target.dataset.icon=value;
  target.replaceChildren(icon);
 }
 window.SintetBuildIcon={render,renderArtwork,isCustom};
})();
