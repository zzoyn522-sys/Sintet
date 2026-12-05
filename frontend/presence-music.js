(() => {
 const element=(tag,className='',text='')=>{
  const node=document.createElement(tag);
  if(className)node.className=className;
  if(text)node.textContent=text;
  return node;
 };
 function musicCard(music,label='Слушает сейчас'){
  const player=element('div','presence-music');
  const vinyl=element('div','presence-vinyl');vinyl.setAttribute('aria-hidden','true');
  const center=element('span','presence-vinyl-label');
  center.innerHTML='<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M9 18V6l11-2v12M9 18c0 1.1-1.3 2-3 2s-3-.9-3-2 1.3-2 3-2 3 .9 3 2Zm11-2c0 1.1-1.3 2-3 2s-3-.9-3-2 1.3-2 3-2 3 .9 3 2Z"/></svg>';
  const recordArt=element('img','presence-vinyl-cover');recordArt.alt='';recordArt.hidden=true;
  vinyl.append(center,recordArt);
  const track=element('div','presence-music-track');
  track.append(element('span','',label),element('strong','',music.title));
  track.lastElementChild.setAttribute("data-no-translate","");
  if(music.artist)track.append(element('small','',music.artist));
  if(music.artist)track.lastElementChild.setAttribute("data-no-translate","");
  player.append(vinyl,track);
  return player;
 }

 window.SintetMusicCard=musicCard;
})();
