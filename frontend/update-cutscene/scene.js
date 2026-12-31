/* Silent header art for the Sintet update information dialog. */
const byDialog = new WeakMap()
const asset = name => new URL('./assets/' + name, import.meta.url).href
const clamp = t => Math.min(1, Math.max(0, t))
const smooth = t => { const u = clamp(t); return u * u * (3 - 2 * u) }
const switchGlyph = new Map([
  ['@','#'],['#','%'],['%','@'],['*','+'],['+','='],['=','-'],
  ['-',':'],[':','.'],['.','-'],
])
const W=760, H=210
const artPromises=new Map()
function loadImage(name){
  return new Promise(resolve=>{const i=new Image();i.onload=()=>resolve(i);i.onerror=()=>resolve(null);i.src=asset(name)})
}
function loadArt(variant){
  if(!artPromises.has(variant)) artPromises.set(variant,Promise.all([
    variant==='legacy'?loadImage('pix.webp'):null,
    fetch(asset('mascot.json')).then(r=>r.ok?r.json():[]).catch(()=>[]),
    ...['season-mascot.png','season-garland.png','season-tree.png'].map(name=>variant==='holiday'?loadImage(name):null),
  ]))
  return artPromises.get(variant)
}
export function startUpdateCutscene(dialog,{variant='legacy',onFinish=()=>{}}={}){
  const legacy=variant==='legacy', holiday=variant==='holiday'
  const host=dialog.querySelector('.update-cinema-visual')
  if(!host) throw new Error('Missing update cinema visual slot')
  if(byDialog.has(dialog)) return byDialog.get(dialog)
  const reduce=matchMedia('(prefers-reduced-motion: reduce)')
  const cv=document.createElement('canvas')
  const ratio=Math.max(1,Math.min(2,devicePixelRatio||1))
  cv.width=Math.round(W*ratio)
  cv.height=Math.round(H*ratio)
  cv.setAttribute('role','img')
  cv.setAttribute('aria-label',legacy?'Пикс и ASCII-маскот Sintet':'ASCII-маскот Sintet')
  host.append(cv)
  const c=cv.getContext('2d')
  // The atmosphere is drawn separately from the figures. Feather its canvas
  // boundary in both axes so neither bloom nor grid ends in a visible box.
  const edge = (length, vertical, start, finish) => {
    const gradient = c.createLinearGradient(0, 0, vertical ? 0 : length, vertical ? length : 0)
    for (let i=0;i<=8;i++) {
      const t=i/8
      gradient.addColorStop(start*t, 'rgba(0,0,0,'+smooth(t)+')')
      gradient.addColorStop(1-finish*t, 'rgba(0,0,0,'+smooth(t)+')')
    }
    return gradient
  }
  const edgeX=c&&edge(W,false,.18,.18)
  const edgeY=c&&edge(H,true,.36,.38)
  let data, closed=false, ended=false, frame=0, born=0, last=-Infinity
  const enterMs=820
  const timer=setTimeout(finish,reduce.matches?100:enterMs)
  function finish(){
    if(closed||ended) return
    ended=true
    host.dataset.artReady='true'
    onFinish()
  }
  function paint(t){
    if(!c||!data) return
    const [pix,glyphs,seasonMascot,garland,tree]=data
    c.setTransform(ratio,0,0,ratio,0,0)
    c.clearRect(0,0,W,H)
    const reveal=reduce.matches?1:smooth(t/690)
    const now=reduce.matches?0:t
    const y1=Math.sin(now/795)*2.2-9*(1-reveal)
    const y2=Math.sin(now/1009+1.5)*2.0-9*(1-reveal)
    const breath=Math.sin(now/1280)
    c.save()
    c.globalAlpha=reveal
    c.fillStyle='rgba(239,238,230,.055)'
    c.font='11px Consolas,monospace'
    c.textAlign='center'
    for(let y=22;y<H-12;y+=14)for(let x=62;x<W-50;x+=15){
      if((x*19+y*7)%7<4)c.fillText((x+y)%3?'·':'+',x,y)
    }
    const soft=(x,y,r,color)=>{
      const g=c.createRadialGradient(x,y,0,x,y,r)
      g.addColorStop(0,color);g.addColorStop(1,'rgba(255,255,255,0)')
      c.fillStyle=g;c.fillRect(x-r,y-r,r*2,r*2)
    }
    if(legacy){
      soft(253,100,126,'rgba(179,173,170,.12)')
      soft(503,107,132,'rgba(208,210,202,.105)')
      c.beginPath()
      c.moveTo(380,38);c.lineTo(380,170)
      c.strokeStyle='rgba(255,255,255,.065)'
      c.stroke()
    }else soft(380,100,146,'rgba(179,173,170,.12)')
    c.save()
    c.globalAlpha=1
    c.globalCompositeOperation='destination-in'
    c.fillStyle=edgeX
    c.fillRect(0,0,W,H)
    c.fillStyle=edgeY
    c.fillRect(0,0,W,H)
    c.restore()
    if(legacy&&pix)c.drawImage(pix,136,0+y1,231,231)
    c.save()
    if(holiday){
      if(garland){
        c.save();c.globalAlpha=reveal*.72;c.drawImage(garland,54,7,652,26);
        c.globalCompositeOperation='destination-in';c.fillStyle=edgeX;c.fillRect(0,0,W,H);c.restore();
      }
      if(tree){c.save();c.globalAlpha=reveal*.9;c.drawImage(tree,175,84,76,124);c.drawImage(tree,509,84,76,124);c.restore();}
      if(seasonMascot){c.save();c.globalAlpha=reveal*.95;c.drawImage(seasonMascot,292,20+y2,176,182);c.restore();}
    }
    c.translate(legacy?525:380,103+y2)
    c.scale(legacy ? .236 : .26,legacy ? .236 : .26)
    c.translate(-512,-477)
    c.font='17px Consolas,monospace'
    c.textAlign='center'
    c.textBaseline='alphabetic'
    const phase=Math.floor(now/260)
    const shimmer=285+(Math.sin(now/1750)*.5+.5)*480
    for(let i=0;i<glyphs.length&&(!holiday||!seasonMascot);i++){
      const [x,y,col,symbol]=glyphs[i]
      const inBand=Math.abs(x-shimmer)<103
      const cadence=((i*73+phase*11)%101)
      const alternate=!reduce.matches&&t>110&&inBand&&cadence<56
      c.fillStyle=col
      c.globalAlpha=reveal*(.78+(inBand?.11:0)+.065*Math.sin(y/122+breath))
      c.fillText(alternate?(switchGlyph.get(symbol)||symbol):symbol,x,y)
    }
    c.restore()
    c.restore()
    host.dataset.glyphPhase=String(phase)
  }
  function tick(now){
    if(closed||!data) return
    if(!born)born=now
    if(now-last>=29){paint(now-born);last=now}
    if(!reduce.matches)frame=requestAnimationFrame(tick)
  }
  function change(){
    cancelAnimationFrame(frame)
    born=0;last=-Infinity
    if(data){if(reduce.matches)paint(0);else frame=requestAnimationFrame(tick)}
  }
  reduce.addEventListener?.('change',change)
  loadArt(variant).then(value=>{
    if(closed)return
    data=value
    if(reduce.matches)paint(0)
    else frame=requestAnimationFrame(tick)
  })
  function dispose(){
    if(closed)return
    closed=true
    clearTimeout(timer)
    cancelAnimationFrame(frame)
    reduce.removeEventListener?.('change',change)
    cv.remove()
    delete host.dataset.glyphPhase
    delete host.dataset.artReady
    byDialog.delete(dialog)
  }
  byDialog.set(dialog,dispose)
  return dispose
}

