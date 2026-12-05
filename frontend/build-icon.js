(() => {
 const presets={
  grass:['#557952','#253c36'],sword:['#557087','#263847'],crystal:['#62598a','#342e52'],
  copper:['#865c47','#453330'],chest:['#786641','#41372b'],end:['#35405d','#1d2036'],
 };
 const isCustom=value=>/^custom:[a-f0-9]{64}$/.test(value||'');
 const gradientPattern=/^preset:(grass|sword|crystal|copper|chest|end):([a-f0-9]{6}):([a-f0-9]{6})$/;
 const preset=value=>Object.hasOwn(presets,value)?value:gradientPattern.exec(value||'')?.[1];
 function colors(value){
  const match=gradientPattern.exec(value||'');
  return match?['#'+match[2],'#'+match[3]]:presets[preset(value)||'grass'];
 }
 function withGradient(name,start,end){
  if(!Object.hasOwn(presets,name)||!/^#[a-f0-9]{6}$/i.test(start)||!/^#[a-f0-9]{6}$/i.test(end))return name;
  const [a,b]=[start.toLowerCase(),end.toLowerCase()];
  return a===presets[name][0]&&b===presets[name][1]?name:`preset:${name}:${a.slice(1)}:${b.slice(1)}`;
 }
 function setArtwork(img,value){
  const [start,end]=colors(value);
  img.className='build-icon-artwork';
  img.style.backgroundImage=`linear-gradient(135deg,${start},${end})`;
  const src='assets/build-icons/'+(preset(value)||'grass')+'.png';
  if(img.getAttribute('src')!==src)img.src=src;
 }
 function render(target,value){
  if(target.dataset.icon===value)return;
  target.dataset.icon=value;
  const previous=target.firstElementChild;
  if(preset(value)&&previous?.classList.contains('build-icon-artwork')){
   setArtwork(previous,value);
   return;
  }
  target.replaceChildren();
  if(!value)return;
  const img=document.createElement('img');
  img.alt='';
  img.draggable=false;
  if(value==='minecraft'||isCustom(value)){
   img.className=value==='minecraft'?'minecraft-game-icon':'custom-build-icon';
   img.onerror=()=>{img.onerror=null;setArtwork(img,'grass')};
   img.src=value==='minecraft'?'assets/launcher-import/minecraft.svg':'/build-icons/'+value.slice(7)+'.png';
  }else{
   setArtwork(img,value);
  }
  target.append(img);
 }
 function labelOption(option,value){
  option.sintetRenderLabel=label=>{
   const row=document.createElement('span'),art=document.createElement('span'),text=document.createElement('span');
   row.className='build-select-label';
   art.className='build-select-art';
   art.setAttribute('aria-hidden','true');
   text.textContent=option.label;
   render(art,value);
   row.append(art,text);
   label.replaceChildren(row);
  };
  return option;
 }
 window.SintetBuildIcon={render,labelOption,isCustom,preset,colors,withGradient};
})();
