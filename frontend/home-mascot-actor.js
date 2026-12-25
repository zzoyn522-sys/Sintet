import {pigRig} from './home-pig-rig.js';

// Geometry and UV layout adapted from Sintet's website Minecraft character scene.
// Textures are the exact same project assets, provided by the user.
export const characters = ['steve', 'alex', 'creeper', 'enderman', 'pig'];
const motions = ['idle', 'braindance', 'spin', 'walk', 'hop', 'float', 'look', 'stretch'];
const textureCache = new Map();

const PI = Math.PI, C = Math.cos, S = Math.sin;
const faces = [
  ['front',[3,2,6,7],[0,0,1]], ['back',[1,0,4,5],[0,0,-1]],
  ['left',[0,3,7,4],[-1,0,0]], ['right',[2,1,5,6],[1,0,0]],
  ['top',[0,1,2,3],[0,-1,0]], ['bottom',[7,6,5,4],[0,1,0]]
];
function uv(u,v,w,h,d) {return {
  front:[u+d,v+d,w,h],back:[u+2*d+w,v+d,w,h],left:[u,v+d,d,h],right:[u+d+w,v+d,d,h],
  top:[u+d,v,w,d],bottom:[u+d+w,v,w,d]
};}
function spin(p,rx,ry,rz) {
  let [x,y,z]=p, a=C(rx), b=S(rx); [y,z]=[y*a-z*b,y*b+z*a];
  a=C(ry); b=S(ry); [x,z]=[x*a+z*b,-x*b+z*a];
  a=C(rz); b=S(rz); return [x*a-y*b,x*b+y*a,z];
}
function project(p,yaw,lean=0){
  const [x,y,z]=spin(spin(p,0,0,lean),0,yaw,0), a=.971, b=.238;
  return [x,y*a+z*b,z*a-y*b];
}
function piece(list, m, pivot, x,y,z,w,h,d,u,v, rx=0,ry=0,rz=0, overlay=0) {
  const map=uv(u,v,w,h,d), l=x-overlay/2,r=x+w+overlay/2,t=y-overlay/2,b=y+h+overlay/2,k=z-overlay/2,f=z+d+overlay/2;
  const model=[[l,t,k],[r,t,k],[r,t,f],[l,t,f],[l,b,k],[r,b,k],[r,b,f],[l,b,f]];
  const points=model.map(p=>project(spin(p,rx,ry,rz).map((v,j)=>v+pivot[j]),m.yaw,m.lean));
  for(const [name,idx,normal] of faces) {
    const q=project(spin(normal,rx,ry,rz),m.yaw,m.lean);
    if(q[2]<.014) continue;
    const poly=idx.map(i=>points[i]), depth=poly.reduce((a,p)=>a+p[2],0)/4;
    list.push({poly,depth,map:map[name],shade: name==='top' ? 0 : Math.min(.26,.065+(.98-q[2])*.18),overlay});
  }
}
function mapped(ctx,img,shape,ox,oy,scale,lift=0) {
  const [p0,p1,p2,p3]=shape.poly.map(([x,y])=>[ox+x*scale,oy+y*scale]);
  const [u,v,w,h]=shape.map;
  if(u+w>img.naturalWidth||v+h>img.naturalHeight)return;
  ctx.save();ctx.beginPath();ctx.moveTo(...p0);ctx.lineTo(...p1);ctx.lineTo(...p2);ctx.lineTo(...p3);ctx.closePath();ctx.clip();
  ctx.transform((p1[0]-p0[0])/w,(p1[1]-p0[1])/w,(p3[0]-p0[0])/h,(p3[1]-p0[1])/h,p0[0],p0[1]);
  ctx.imageSmoothingEnabled=false;ctx.drawImage(img,u,v,w,h,0,0,w,h);
  if(!shape.overlay&&shape.shade){ctx.fillStyle='rgba(0,0,0,'+shape.shade+')';ctx.fillRect(0,0,w,h);}
  if(lift){ctx.fillStyle='rgba(220,222,225,'+lift+')';ctx.fillRect(0,0,w,h);}ctx.restore();
}
function drawActor(ctx,img,n,ox,floor,unit,pose){
  const {swing, jump, yaw, lean, nod, twist, wave} = pose;
  const m={yaw, lean:n==='pig'?0:lean}, list=[], p=(...args)=>piece(list,m,...args);
  let modelHeight;
  if(n==='pig'){
    modelHeight=16;
    for(const part of pigRig(pose))p(...part);
  } else if(n==='creeper'){
    modelHeight=27;
    p([0,-18,0],-4,0,-2,8,12,4,16,16,0,0,swing*.11);
    p([0,-19,0],-4,-8,-4,8,8,8,0,0,nod,twist,lean*.7);
    for(const x of [-4,0])for(const z of [-4,1])p([x,-6,z],0,0,0,4,6,4,0,16,(x<0?1:-1)*(z<0?1:-1)*swing*.82);
  } else if(n==='enderman'){
    modelHeight=49;
    p([0,-41,0],-4,0,-2,8,12,4,32,16,0,0,swing*.09);
    p([0,-41,0],-4,-8,-4,8,8,8,0,0,nod,twist);
    p([-5,-40,0],-1,0,-1,2,30,2,56,0,-swing,0,.06);
    p([5,-40,0],-1,0,-1,2,30,2,56,0,swing,0,-.06);
    p([-2,-30,0],-1,0,-1,2,30,2,56,0,swing);
    p([2,-30,0],-1,0,-1,2,30,2,56,0,-swing);
  } else {
    modelHeight=32; const aw=n==='alex'?3:4;
    p([0,-24,0],-4,0,-2,8,12,4,16,16,0,0,swing*.035);
    p([0,-24,0],-4,0,-2,8,12,4,16,32,0,0,swing*.035,.35);
    p([0,-24,0],-4,-8,-4,8,8,8,0,0,nod,twist,lean*.36);
    p([0,-24,0],-4,-8,-4,8,8,8,32,0,nod,twist,lean*.36,.47);
    p([-4,-23,0],-aw,0,-2,aw,12,4,40,16,-swing-wave*.42,0,.08+wave*.24);
    p([-4,-23,0],-aw,0,-2,aw,12,4,40,32,-swing-wave*.42,0,.08+wave*.24,.35);
    p([4,-23,0],0,0,-2,aw,12,4,32,48,swing-wave,0,-.08-wave*.33);
    p([4,-23,0],0,0,-2,aw,12,4,48,48,swing-wave,0,-.08-wave*.33,.35);
    const leftLeg=swing,rightLeg=-swing;
    p([0,-12,0],-4,0,-2,4,12,4,0,16,leftLeg);
    p([0,-12,0],-4,0,-2,4,12,4,0,32,leftLeg,0,0,.3);
    p([0,-12,0],0,0,-2,4,12,4,16,48,rightLeg);
    p([0,-12,0],0,0,-2,4,12,4,0,48,rightLeg,0,0,.3);
  }
  const s=unit*(n==='enderman'?.90:n==='pig'?.91:1);
  const lift = n !== 'pig' || pose.preset === 'float' || pose.preset === 'hop'
    ? jump : pose.preset === 'braindance' ? jump * .34 : 0;
  const y = floor - lift * s;
  ctx.beginPath();ctx.ellipse(ox,floor+1,s*(modelHeight<25?11:9),s*2.15,0,0,PI*2);
  ctx.fillStyle='rgba(0,0,0,'+(.28-jump*.025)+')';ctx.fill();
  list.sort((a,b)=>a.depth-b.depth||a.overlay-b.overlay);
  for(const face of list) mapped(ctx,img,face,ox,y,s,n==='enderman'?.105:0);
}


export function poseFor(character, preset, time) {
  const index = characters.indexOf(character);
  const base = [-.36, .36, -.3, .28, .54][index];
  const pose = {preset, yaw:base, lean:0, nod:0, twist:0, swing:0, wave:0, jump:0, offset:0};
  if (time === null) return pose;
  if (preset === 'hop') {
    // Anticipation, a short ballistic arc, then a soft landing.
    const cycle = time % 1.75;
    const flight = Math.max(0, Math.min(1, (cycle - .25) / .62));
    const air = 4 * flight * (1 - flight);
    const dip = cycle < .25 ? S(PI * cycle / .25) ** 2 :
      cycle > .87 && cycle < 1.14 ? S(PI * (cycle - .87) / .27) ** 2 : 0;
    pose.jump = 4.4 * air;
    pose.nod = .26 * dip - .16 * air;
    pose.swing = .35 * air;
    pose.wave = .92 * air;
    pose.yaw += .22 * S(PI * time / 1.75) * air;
    return pose;
  }
  if (preset === 'float') {
    const phase = time * PI / 1.65;
    pose.jump = 2.7 - 2.1 * C(phase);
    pose.yaw += .31 * S(phase / 2);
    pose.lean = .045 * S(phase);
    pose.nod = -.12 * S(phase);
    pose.swing = .13 * C(phase);
    pose.wave = .38 + .14 * S(phase);
    return pose;
  }
  if (preset === 'look') {
    const phase = time * PI / 3;
    const glance = Math.tanh(2.3 * S(phase));
    pose.twist = .65 * glance;
    pose.yaw += (character === 'pig' ? .66 : .24) * Math.tanh(2 * S(phase - .35));
    pose.nod = .17 * S(2 * phase);
    pose.swing = .06 * S(phase);
    return pose;
  }
  if (preset === 'stretch') {
    const phase = time * PI / 2.3;
    const reach = (1 - C(phase)) / 2;
    pose.lean = .14 * S(phase);
    pose.nod = -.28 * reach;
    pose.yaw += .38 * S(phase);
    pose.wave = 1.8 * reach;
    pose.swing = .22 * S(phase * 2);
    pose.offset = -.6 * S(phase);
    return pose;
  }
  if (preset === 'spin') {
    const turn = time * PI / 2.2;
    pose.yaw += turn;
    pose.jump = .36 * (1 - C(turn * 2));
    pose.nod = S(turn * 2) * .08;
    return pose;
  }
  if (preset === 'braindance') {
    const beat = time * PI * 2 * 1.8;
    const accent = Math.max(0, C(beat));
    pose.yaw += S(beat * .5) * .62;
    pose.lean = S(beat * .5) * .23;
    pose.nod = S(beat) * .27 - .07;
    pose.twist = S(beat * .5) * .29;
    pose.swing = S(beat + PI / 4) * (character === 'enderman' ? .31 : .62);
    pose.wave = .68 + S(beat * .5) * .54;
    pose.jump = Math.pow(accent, 2) * 2.25;
    pose.offset = S(beat * .5) * .9;
    return pose;
  }
  if (preset === 'walk') {
    const lane = time * PI / 3.8;
    const speed = C(lane) ** 2;
    const step = S(time * PI * 4.2);
    pose.yaw = .97 * Math.tanh(C(lane) * 3);
    pose.swing = step * speed * (character === 'enderman' ? .34 : .61);
    pose.jump = step * step * speed * .83;
    pose.nod = step * speed * .08;
    pose.offset = S(lane) * 4.15;
    return pose;
  }
  const breath = S(time * 2 + index * .28);
  pose.yaw += S(time * 1.1) * .14;
  pose.nod = breath * .055;
  pose.twist = S(time * 1.21) * .11;
  pose.swing = character === 'pig' ? 0 : S(time * 1.49) * .064;
  pose.jump = (1 + breath) * .19;
  return pose;
}

function texture(character) {
  if (!textureCache.has(character)) {
    const loading = new Promise((resolve, reject) => {
      const image = new Image();
      image.onload = () => resolve(image);
      image.onerror = () => reject(new Error('Mascot texture is unavailable'));
      image.src = new URL('./assets/home-mascots/' + character + '.png', import.meta.url);
    }).catch(error => { textureCache.delete(character); throw error });
    textureCache.set(character, loading);
  }
  return textureCache.get(character);
}

export function normalizeMascotSpeed(value) {
  if ((typeof value !== 'number' && typeof value !== 'string') || String(value).trim() === '') return 100;
  const numeric = Number(value);
  return Number.isFinite(numeric) ? Math.round(Math.min(200, Math.max(50, numeric))) : 100;
}

// A shared clock feeds joints and movement. The old rate applies up to the
// speed change; only the slope changes, not the phase or the current pose.
export function createMascotClock(initialSpeed = 100) {
  let phase = 0, last = null, speed = normalizeMascotSpeed(initialSpeed);
  function advance(now) {
    if (last === null || !Number.isFinite(now) || now <= last) return;
    phase += Math.min(.08, (now - last) / 1000) * speed / 100;
    last = now;
  }
  return {
    get time() { return phase },
    get speed() { return speed },
    advance,
    pause() { last = null },
    resume(now) { last = now },
    setSpeed(next, now) {
      const normalized = normalizeMascotSpeed(next);
      if (normalized === speed) return;
      advance(now);
      speed = normalized;
    },
    reset(now) {
      phase = 0;
      if (last !== null) last = now;
    },
  };
}

function observeTitle(home, host, element) {
  const heading = home.querySelector('.current-game > div strong');
  const chip = heading?.querySelector('#selected-version');
  let horizontal = null;

  function alignToTitleWord() {
    const word = [...(heading?.childNodes ?? [])].find(node =>
      node.nodeType === Node.TEXT_NODE && node.textContent.trim());
    const stage = host.getBoundingClientRect();
    if (!word || !stage.width) return;
    const text = word.textContent;
    const range = document.createRange();
    range.setStart(word, text.length - text.trimStart().length);
    range.setEnd(word, text.trimEnd().length);
    const label = range.getBoundingClientRect();
    if (!label.width) return;
    // The heading's flex box includes the version chip. Match only the text
    // the user sees as the Minecraft title and move the artwork, not its hitbox.
    const offset = label.left + label.width / 2 - stage.left - stage.width / 2;
    const aligned = Math.round(offset * 16) / 16;
    if (aligned === horizontal) return;
    horizontal = aligned;
    element.style.translate = aligned + 'px 0';
  }

  const title = new MutationObserver(alignToTitleWord);
  if (heading) title.observe(heading, {subtree:true,characterData:true,childList:true,attributeFilter:['hidden','class','style']});
  const size = new ResizeObserver(alignToTitleWord);
  size.observe(host);
  if (heading) size.observe(heading);
  if (chip) size.observe(chip);
  document.fonts?.addEventListener('loadingdone', alignToTitleWord);
  alignToTitleWord();
  return {
    update: alignToTitleWord,
    dispose() {
      title.disconnect();
      size.disconnect();
      document.fonts?.removeEventListener('loadingdone', alignToTitleWord);
    }
  };
}

export async function createHomeActor({character, animation, speed, host, home, reduced, file}) {
  if (character === 'custom') {
    const image = new Image();
    image.alt = '';
    image.className = 'home-mascot-image';
    image.src = '/custom-background/' + encodeURIComponent(file);
    await image.decode();
    host.append(image);
    const align = observeTitle(home, host, image);
    return {
      setAnimation() {}, setSpeed() {}, pause() {}, resume:align.update,
      dispose() { align.dispose(); image.remove(); }
    };
  }
  if (!characters.includes(character)) throw new Error('Unsupported mascot');
  const image = await texture(character);
  const canvas = document.createElement('canvas');
  const ctx = canvas.getContext('2d');
  if (!ctx) throw new Error('Mascot canvas is unavailable');
  canvas.className = 'home-mascot-actor';
  canvas.dataset.character = character;
  canvas.setAttribute('aria-hidden', 'true');
  let preset = motions.includes(animation) ? animation : 'idle';
  let intersects = true, running = false, suspended = false, disposed = false, raf = 0;
  const clock = createMascotClock(speed);
  const root = document.documentElement;
  const workspace = home.querySelector('#play-workspace');
  const align = observeTitle(home, host, canvas);
  let inkOffset = 0, anchorW = 0, anchorH = 0;

  function anchorNeutral(width, height, backingW, backingH, unit) {
    if (anchorW === backingW && anchorH === backingH) return;
    anchorW = backingW;
    anchorH = backingH;
    inkOffset = 0;
    // Calibrate once per texture and backing size, never frame by frame.
    // Shadow pixels are translucent and not counted in the opaque silhouette.
    drawActor(ctx, image, character, width/2, height-9, unit, poseFor(character,preset,null));
    try {
      const alpha = ctx.getImageData(0, 0, backingW, backingH).data;
      let left = backingW, right = -1;
      for (let i=3; i<alpha.length; i+=4) {
        if (alpha[i] < 128) continue;
        const x = ((i-3)/4) % backingW;
        left = Math.min(left,x);
        right = Math.max(right,x);
      }
      if (right >= left) inkOffset = width/2 - ((left+right+1)/2) * width/backingW;
    } catch {
      // A browser that blocks canvas readback still aligns the model's origin.
    }
    ctx.clearRect(0, 0, width, height);
  }
  canvas.dataset.animation = preset;
  canvas.dataset.speed = String(clock.speed);
  host.append(canvas);

  function paint(animate) {
    const width = canvas.clientWidth, height = canvas.clientHeight;
    if (!width || !height) return;
    const dpr = Math.min(2, Math.max(1, devicePixelRatio || 1));
    const backingW = Math.ceil(width * dpr), backingH = Math.ceil(height * dpr);
    if (canvas.width !== backingW) canvas.width = backingW;
    if (canvas.height !== backingH) canvas.height = backingH;
    ctx.setTransform(backingW / width, 0, 0, backingH / height, 0, 0);
    ctx.clearRect(0, 0, width, height);
    const figure = {steve:32, alex:32, creeper:28, enderman:49, pig:24}[character];
    const unit = Math.min((height - 15) / (figure + 6), width / (character === 'pig' ? 37 : 44));
    const pose = poseFor(character, preset, animate ? clock.time : null);
    anchorNeutral(width, height, backingW, backingH, unit);
    drawActor(ctx, image, character, width / 2 + inkOffset + pose.offset * unit, height - 9, unit, pose);
  }

  function visible() {
    return intersects && !document.hidden && document.hasFocus() && !home.classList.contains('hidden') &&
      canvas.getClientRects().length && getComputedStyle(canvas).visibility === 'visible';
  }

  function tick(now) {
    raf = 0;
    if (!running) return;
    clock.advance(now);
    paint(true);
    raf = requestAnimationFrame(tick);
  }

  function sync() {
    if (disposed || suspended) return;
    const shown = visible();
    if (shown) align.update();
    const next = shown && !reduced.matches && !root.hasAttribute('data-studio-still');
    canvas.dataset.motion = next ? 'animated' : shown ? 'static' : 'paused';
    if (next === running) {
      if (shown) paint(next);
      return;
    }
    running = next;
    cancelAnimationFrame(raf);
    raf = 0;
    if (next) {
      clock.resume(performance.now());
      raf = requestAnimationFrame(tick);
    } else {
      clock.pause();
      if (shown) paint(false);
    }
  }

  const size = new ResizeObserver(sync);
  size.observe(host);
  const viewport = new IntersectionObserver(entries => {
    intersects = entries[0]?.isIntersecting ?? false;
    sync();
  });
  viewport.observe(host);
  const view = new MutationObserver(sync);
  view.observe(home, {attributeFilter:['class']});
  if (workspace) view.observe(workspace, {attributeFilter:['class']});
  view.observe(root, {attributeFilter:['data-studio-still']});
  reduced.addEventListener('change', sync);
  document.addEventListener('visibilitychange', sync);
  window.addEventListener('resize', sync, {passive:true});
  window.addEventListener('focus', sync);
  window.addEventListener('blur', sync);
  document.fonts?.addEventListener('loadingdone', sync);
  paint(false);
  sync();
  return {
    setAnimation(requested) {
      const next = motions.includes(requested) ? requested : 'idle';
      if (preset === next) return;
      preset = next;
      canvas.dataset.animation = preset;
      clock.reset(performance.now());
      sync();
    },
    setSpeed(requested) {
      clock.setSpeed(requested, performance.now());
      canvas.dataset.speed = String(clock.speed);
    },
    pause() {
      suspended = true;
      clock.pause();
      running = false;
      canvas.dataset.motion = 'paused';
      cancelAnimationFrame(raf);
      raf = 0;
    },
    resume() {
      suspended = false;
      sync();
    },
    dispose() {
      disposed = true;
      running = false;
      cancelAnimationFrame(raf);
      align.dispose();
      size.disconnect();
      viewport.disconnect();
      view.disconnect();
      reduced.removeEventListener('change', sync);
      document.removeEventListener('visibilitychange', sync);
      window.removeEventListener('resize', sync);
      window.removeEventListener('focus', sync);
      window.removeEventListener('blur', sync);
      document.fonts?.removeEventListener('loadingdone', sync);
      canvas.remove();
    }
  };
}
