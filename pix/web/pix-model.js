import * as THREE from './vendor/three.js';

const radians = value => value * Math.PI / 180;
const channels = ['position','rotation','scale'];
const studioTarget = new THREE.Vector3(0,6,0);
const stickerCamera = new THREE.Vector3(-4.2,10.5-7.02,34).normalize();
const studioPanels = [
 {position:[-10,16,13],size:11.52,color:[1,.95,.89],intensity:8},
 {position:[10,8,9],size:11.52,color:[.88,.92,1],intensity:3.125},
 {position:[2,17,-6],size:10.63,color:[.98,.95,1],intensity:4}
];

let studioPixels;
function studioLighting(camera) {
 const width = 128, height = 64;
 if (!studioPixels) {
  const view = new THREE.Vector3(0,0,1);
  const worldUp = new THREE.Vector3(0,1,0).transformDirection(camera.matrixWorldInverse);
  const crown = new THREE.Vector3(-4,17,4.5).sub(studioTarget)
   .transformDirection(camera.matrixWorldInverse).add(view).normalize();
  const samples = studioPanels.flatMap(({position,size,color,intensity})=>{
   const center = new THREE.Vector3(...position).sub(studioTarget);
   const facing = center.clone().normalize();
   const right = new THREE.Vector3(0,1,0).cross(facing).normalize();
   const up = facing.clone().cross(right);
   const divisions = 5;
   const sampleArea = (size/divisions)**2;
   return Array.from({length:divisions**2},(_,index)=>{
    const x = ((index%divisions+.5)/divisions-.5)*size;
    const y = ((Math.floor(index/divisions)+.5)/divisions-.5)*size;
    const sample = center.clone().addScaledVector(right,x).addScaledVector(up,y);
    const distanceSquared = sample.lengthSq();
    const direction = sample.normalize();
    // Project each piece of the rect light onto the lookup and calibrate for
    // the Blockbench atlas, which already has some surface shading baked in.
    const weight = .62*intensity*sampleArea*facing.dot(direction)/(Math.PI*distanceSquared);
    direction.transformDirection(camera.matrixWorldInverse);
    return {direction,half:direction.clone().add(view).normalize(),color,weight};
   });
  });
  studioPixels = new Uint16Array(width*height*4);
  const normal = new THREE.Vector3();
  for (let row = 0; row < height; row++) {
   const latitude = ((row+.5)/height-.5)*Math.PI;
   const horizontal = Math.cos(latitude);
   for (let column = 0; column < width; column++) {
    const longitude = ((column+.5)/width-.5)*2*Math.PI;
    normal.set(horizontal*Math.cos(longitude),Math.sin(latitude),horizontal*Math.sin(longitude));
    const bounce = Math.max(0,-normal.dot(worldUp));
    const ambient = .482*(2.08+.35*bounce);
    const rgb = [.2736*ambient,.2784*ambient,.2976*ambient];
    let gloss = 0;
    for (const {direction,half,color,weight} of samples) {
     const diffuse = Math.max(0,normal.dot(direction))*weight;
     for (let channel = 0; channel < 3; channel++) rgb[channel] += color[channel]*diffuse;
     if (diffuse > 0) gloss += .18*weight*Math.max(0,normal.dot(half))**16;
    }
    const h = Math.max(0,Math.min(1,(normal.dot(worldUp)-.10)/.42));
    gloss += .10*Math.max(0,normal.dot(crown))**22*h*h*(3-2*h);
    studioPixels.set([...rgb,gloss].map(THREE.DataUtils.toHalfFloat),(row*width+column)*4);
   }
  }
 }
 const texture = new THREE.DataTexture(studioPixels,width,height,THREE.RGBAFormat,THREE.HalfFloatType);
 texture.wrapS = THREE.RepeatWrapping;
 texture.minFilter = texture.magFilter = THREE.LinearFilter;
 texture.needsUpdate = true;
 return texture;
}

function studioMaterial(atlas,lighting,kind,contacts,bowContact) {
 const material = new THREE.MeshBasicMaterial({map:atlas});
 // An orthographic camera has a constant view vector, so one lookup supplies
 // both the diffuse light and the broad reflection without per-pixel light loops.
 material.onBeforeCompile = shader => {
  shader.uniforms.pixStudio = {value:lighting};
  shader.uniforms.pixContact = {value:contacts};
  shader.uniforms.pixBowKnot={value:bowContact};
  shader.vertexShader = 'varying vec3 pixNormal;\nvarying vec3 pixPoint;\nvarying vec3 pixMeshNormal;\nvarying vec3 pixMeshPoint;\n'+shader.vertexShader.replace('#include <begin_vertex>',
   '#include <begin_vertex>\npixNormal = normalMatrix * normal;\npixMeshNormal = normal;\npixMeshPoint = transformed;\npixPoint = (modelViewMatrix * vec4(transformed, 1.0)).xyz;');
  shader.fragmentShader = 'uniform sampler2D pixStudio;\nvarying vec3 pixNormal;\nvarying vec3 pixPoint;\nvarying vec3 pixMeshNormal;\nvarying vec3 pixMeshPoint;\nuniform vec4 pixContact[10];\nuniform vec4 pixBowKnot;\n'+"float contactAO(vec3 point,vec3 normal) {\n float result=0.0;\n for (int i=0;i<10;++i) {\n  vec4 emitter=pixContact[i];\n  if (emitter.w<.015) continue;\n  vec3 delta=emitter.xyz-point;\n  float square=max(dot(delta,delta),.0001), radius2=emitter.w*emitter.w;\n  float facing=clamp((dot(normal,delta)*inversesqrt(square)+.15)/1.15,0.0,1.0);\n  float solid=radius2/(radius2+square);\n  result+=.93*facing*solid*sqrt(solid);\n }\n return clamp(1.0-result,.56,1.0);\n}\nfloat pixelBodyLight(vec3 n,vec3 point) {\n float diffuse=smoothstep(-.12,.90,dot(n,normalize(vec3(-.48,.66,.57))));\n float edge=pow(1.0-clamp(n.z,0.0,1.0),3.0);\n float up=smoothstep(-.75,.10,n.y);\n return mix(.78,1.075,diffuse)*(1.0-.18*edge*(1.0-up))*contactAO(point,n);\n}\nfloat pixelVelvet(vec3 n) {\n float edge=pow(1.0-clamp(n.z,0.0,1.0),3.0);\n return edge*smoothstep(-.20,.75,n.y)*.044;\n}\nfloat bowLight(vec3 n,vec3 point,bool knot) {\n float key=smoothstep(-.24,.90,dot(n,normalize(vec3(-.52,.75,.42))));\n float crease=0.0;\n if (!knot && pixBowKnot.w>.015) {\n  vec3 d=pixBowKnot.xyz-point;\n  float span=pixBowKnot.w*.83;\n  crease=exp2(-2.8*dot(d,d)/max(span*span,.001));\n }\n return mix(.55,1.16,key)*(1.0-.33*crease);\n}\nfloat bowSatin(vec3 n,bool knot) {\n float sheen=pow(max(0.0,dot(n,normalize(vec3(-.38,.73,.56)))),16.0);\n return (knot?.058:.085)*sheen;\n}\nfloat headphoneDepth(vec3 n,bool foam) {\n float key=smoothstep(-.46,.82,dot(n,normalize(vec3(-.42,.73,.54))));\n float contour=pow(1.0-clamp(n.z,0.0,1.0),2.0)*(1.0-smoothstep(-.6,.45,n.y));\n return mix(foam?.53:.62,foam?.99:1.13,key)*(1.0-(foam?.28:.18)*contour);\n}\nfloat cupSatin(vec3 n) {\n return .067*pow(max(0.0,dot(n,normalize(vec3(-.35,.55,.75)))),19.0);\n}\nfloat crownReflection(vec3 n,vec3 point) {\n // A broad reflection of the studio strip on the upper right porcelain lobe.\n float along=(point.x-2.30)/1.04;\n float across=(point.y-4.85-.11*(point.x-2.30))/.23;\n float shape=exp2(-1.55*(along*along+across*across));\n float surface=smoothstep(-.05,1.02,point.z)*(1.0-smoothstep(2.30,3.2,point.z));\n float specular=.64+.36*pow(max(0.0,dot(n,normalize(vec3(.22,.93,.29)))),9.0);\n return .58*shape*surface*specular*smoothstep(-.18,.16,n.z);\n}\nfloat headbandReflection(vec3 n,vec3 localNormal,vec3 localPoint,bool piping) {\n // The outer edge catches a grazing softbox; keep it off the purple front face.\n vec2 outward=normalize(localPoint.xy);\n float edge=smoothstep(.53,.93,dot(normalize(localNormal).xy,outward));\n float crest=smoothstep(1.85,4.70,localPoint.y);\n float fresnel=pow(1.0-clamp(n.z,0.0,1.0),1.55)*smoothstep(-.23,.072,n.z);\n float largeBox=pow(max(0.0,dot(n,normalize(vec3(-.20,.88,.43)))),12.0);\n return edge*crest*(.68*fresnel+.16*largeBox)*(piping?1.0:.67);\n}\nfloat eyeSoftbox(vec3 n,float luma) {\n float top=pow(max(0.0,n.y),24.0);\n float key=pow(max(0.0,dot(n,normalize(vec3(-.28,.48,.83)))),36.0);\n return (1.0-smoothstep(.065,.105,luma))*(.125*top+.105*key);\n}"+'\n'+shader.fragmentShader.replace('#include <color_fragment>',`
   #include <color_fragment>
   vec3 n = normalize(pixNormal);
   vec2 directionUV = vec2(atan(n.z, n.x) / 6.2831853 + 0.5, asin(clamp(n.y, -1.0, 1.0)) / 3.14159265 + 0.5);
   vec4 softboxes = texture2D(pixStudio, directionUV);
   vec3 surface = diffuseColor.rgb;
   float material = smoothstep(.10,.60,dot(surface,vec3(.2126,.7152,.0722)));
   float bodyLight = ${kind} == 1 ? pixelBodyLight(n,pixPoint) : ${kind} >= 3 && ${kind} <= 4 ? bowLight(n,pixPoint,${kind} == 4) : ${kind} >= 5 ? headphoneDepth(n,${kind} == 7) : 1.0;
   diffuseColor.rgb = surface * softboxes.rgb * bodyLight + vec3(softboxes.a*mix(.261,1.0,material));
  `).replace('#include <colorspace_fragment>',`
   #include <colorspace_fragment>
   vec3 mapped=gl_FragColor.rgb;
 float luma=dot(mapped,vec3(.2126,.7152,.0722));
 mapped=clamp(vec3(luma)+(mapped-luma)*mix(1.08,1.0,material),0.0,1.0);
 float violet=smoothstep(.012,.060,surface.b-surface.g)*smoothstep(-.005,.027,surface.b-surface.r)*(1.0-material);
 float warm=smoothstep(.055,.160,surface.r-surface.g)*smoothstep(.012,.052,surface.g-surface.b);
 // Glancing reflection from the upper softbox follows the surface normals.
 float strip=pow(max(0.0,n.y),4.5)*smoothstep(-.50,.12,n.z);
 float porcelain=pow(max(0.0,dot(n,normalize(vec3(.35,.78,.34)))),12.0);
 mapped=clamp(mapped+violet*(vec3(.020,.025,.004)+strip*vec3(.17,.17,.19))
   -warm*vec3(.035,.055,.055) + (${kind} == 1 ? .055*porcelain+pixelVelvet(n) :
     ${kind} == 2 ? eyeSoftbox(n,dot(surface,vec3(.2126,.7152,.0722))) :
     ${kind} >= 3 && ${kind} <= 4 ? bowSatin(n,${kind} == 4) : 0.0),0.0,1.0);
   if (${kind} == 1) mapped=mix(mapped,vec3(.965,.972,.99),crownReflection(n,pixMeshPoint));
   if (${kind} == 8) mapped=clamp(mapped+cupSatin(n)*vec3(.83,.79,.97),0.0,1.0);
   if (${kind} == 5 || ${kind} == 6) mapped=mix(mapped,vec3(.84,.80,.94),headbandReflection(n,pixMeshNormal,pixMeshPoint,${kind} == 6));
   gl_FragColor.rgb=mapped;
  `);
 };
 material.customProgramCacheKey = ()=>'pix-studio-material-'+kind;
 return material;
}

function sample(frames, time) {
 let low = 0, high = frames.length;
 while (low < high) {
  const middle = (low + high) >>> 1;
  if (frames[middle][0] <= time) low = middle + 1;
  else high = middle;
 }
 const next = low;
 if (next === 0) return frames[0].slice(1,4);
 if (next === frames.length) return frames.at(-1).slice(1,4);
 const a = frames[next-1], b = frames[next];
 if (a[4] === 'step') return a.slice(1,4);
 const f = (time-a[0])/(b[0]-a[0]);
 if (a[4] !== 'catmullrom') return a.slice(1,4).map((value,i)=>value+(b[i+1]-value)*f);
 const before = frames[next-2] || a, after = frames[next+1] || b;
 return a.slice(1,4).map((value,i)=>{
  const p = before[i+1], q = b[i+1], r = after[i+1];
  return .5*(2*value+(q-p)*f+(2*p-5*value+4*q-r)*f*f+(3*value-p-3*q+r)*f*f*f);
 });
}

export async function createPet(canvas) {
 const response = await fetch(new URL('./assets/model.json.gz',import.meta.url));
 if (!response.ok || !response.body) throw new Error('PIX model unavailable');
 const [data, texture, reactions, grass] = await Promise.all([
  new Response(response.body.pipeThrough(new DecompressionStream('gzip'))).json(),
  new THREE.TextureLoader().loadAsync(new URL('./assets/atlas.png',import.meta.url).href),
  new THREE.TextureLoader().loadAsync(new URL('./assets/reaction-atlas.png',import.meta.url).href),
  new THREE.TextureLoader().loadAsync(new URL('./assets/grass-atlas.png',import.meta.url).href)
 ]);
 let renderer;
 try { renderer = new THREE.WebGLRenderer({canvas,alpha:true,antialias:true}); }
 catch (error) { texture.dispose(); reactions.dispose(); grass.dispose(); throw error; }
 renderer.setPixelRatio(Math.min(devicePixelRatio,1.75));
 renderer.setSize(canvas.clientWidth,canvas.clientHeight,false);
 renderer.setClearAlpha(0);
 renderer.outputColorSpace = THREE.SRGBColorSpace;
 renderer.toneMapping = THREE.AgXToneMapping;
 renderer.toneMappingExposure = document.documentElement.dataset.platform === 'linux' ? 1.45 : 1.20;
 texture.colorSpace = reactions.colorSpace = grass.colorSpace = THREE.SRGBColorSpace;
 const camera = new THREE.OrthographicCamera(-1,1,1,-1,.1,200);
 camera.position.copy(stickerCamera).multiplyScalar(50);
 camera.lookAt(0,0,0);
 camera.updateMatrixWorld();
 const lighting = studioLighting(camera);
 const contacts=new Float32Array(10*4), bowContact=new Float32Array(4);
 const materials=[texture,reactions,grass].map(atlas=>[0,1,2,3,4,5,6,7,8].map(kind=>studioMaterial(atlas,lighting,kind,contacts,bowContact)));
 const scene = new THREE.Scene();
 const pivot = new THREE.Group(), model = new THREE.Group();
 const viewBasis=new THREE.Group(), elastic=new THREE.Group(), worldBasis=new THREE.Group();
 viewBasis.quaternion.copy(camera.quaternion);
 worldBasis.quaternion.copy(camera.quaternion).invert();
 elastic.matrixAutoUpdate=false;
 scene.add(viewBasis);viewBasis.add(elastic);elastic.add(worldBasis);worldBasis.add(pivot);
 pivot.add(model);
 const nodes = data.nodes.map(node=>{
  const group = new THREE.Group();
  group.position.fromArray(node.position);
  group.rotation.set(...node.rotation.map(radians),'ZYX');
  group.scale.fromArray(node.scale || [1,1,1]);
  if (node.mesh) {
   const {positions,directions,uvs,indices} = node.mesh;
   const geometry = new THREE.BufferGeometry();
   geometry.setAttribute('position',new THREE.Float32BufferAttribute(positions,3));
   geometry.setAttribute('normal',new THREE.Float32BufferAttribute(directions,3));
   geometry.setAttribute('uv',new THREE.Float32BufferAttribute(uvs,2));
   geometry.setIndex(indices);
   group.add(new THREE.Mesh(geometry,materials[node.mesh.texture || 0][node.material || 0]));
  }
  return group;
 });
 data.nodes.forEach((node,i)=>(nodes[node.parent] || model).add(nodes[i]));
 const contactNodes=data.nodes.flatMap((node,i)=>node.contact?[{node:nodes[i],data:node.contact,knot:node.material===4}]:[]).slice(0,10);
 const point=new THREE.Vector3(), scaleWorld=new THREE.Vector3();
 const bounds = new THREE.Box3().setFromObject(model);
 const {x,y,z} = bounds.getSize(new THREE.Vector3());
 model.position.sub(bounds.getCenter(new THREE.Vector3()));
 const radius = Math.max(x,y,z)*.67;
 camera.left = camera.bottom = -radius;
 camera.right = camera.top = radius;
 camera.updateProjectionMatrix();
 const reactionNames = Object.keys(data.clips).filter(name=>name.startsWith('click_'));
 const animatedBones = new Map();
 for (const clip of Object.values(data.clips)) {
  clip.tracksByBone = new Map();
  for (const {node,channel,frames} of clip.tracks) {
   if (!clip.tracksByBone.has(node)) clip.tracksByBone.set(node,{});
   clip.tracksByBone.get(node)[channel] = frames;
   const {position,rotation,scale=[1,1,1]} = data.nodes[node];
   animatedBones.set(node,{position,rotation,scale});
  }
 }
 const clock = performance.now();
 const zero = [0,0,0];
 const ease = value=>{const t=Math.max(0,Math.min(1,value)); return t*t*(3-2*t);};
 const shortest = value=>((value+180)%360+360)%360-180;
 const delta = (a,b,channel)=>channel==='rotation'?shortest(a-b):a-b;
 let reaction, active=data.clips.Idle, activeAt=clock, stateFrom, nextReaction=0;
 let yaw=0,pitch=0;
 let lookX=0,lookY=0,lookTX=0,lookTY=0,lastLookFrame=0,lookSince=0;
 const eyes=data.nodes.flatMap((node,index)=>node.material===2?[index]:[]);
 function stateValue(i,ch,base,now,reduced) {
  const duration=active.length, t=Math.max(0,(now-(active===data.clips.Idle?clock:activeAt))/1000);
  const phase=active.loop==='loop'?(reduced?0:t%duration):(reduced?duration:Math.min(duration,t));
  const keys=active.tracksByBone.get(i)?.[ch];
  const values=keys?sample(keys,phase):null;
  const current=values?(ch==='scale'?values:values.map((v,axis)=>v+base[axis])):base;
  if (!stateFrom) return current;
  const weight=ease((now-activeAt)/(reduced?120:active===data.clips.Idle?320:260));
  const before=stateFrom.get(i)[ch];
  return weight===1?current:current.map((v,axis)=>before[axis]+delta(v,before[axis],ch)*weight);
 }
 function offset(i,ch,now) {
  if (!reaction) return zero;
  const t=Math.max(0,(now-reaction.at)/1000);
  if (t>=reaction.clip.length) return zero;
  const enter=ease(t/reaction.fade), release=ease((reaction.clip.length-t)/.13);
  const keys=reaction.clip.tracksByBone.get(i)?.[ch];
  const values=keys?sample(keys,t):zero;
  const before=reaction.from.get(i)?.[ch]||zero;
  return values.map((v,axis)=>before[axis]*(1-enter)+(keys?delta(v,keys[0][axis+1],ch)*enter*release:0));
 }
 function start(clip,now) {
  if (!clip) return;
  const from=new Map(), interrupted=reaction && now<reaction.at+reaction.clip.length*1000;
  if (interrupted) for (const i of animatedBones.keys()) {
   from.set(i,Object.fromEntries(channels.map(ch=>[ch,offset(i,ch,now)])));
  }
  reaction={clip,at:now,from,fade:interrupted?.14:.09};
 }
 return {
  draw(now,reducedMotion) {
   for (const [i,base] of animatedBones) for (const ch of channels){
    const click=offset(i,ch,now);
    const values=stateValue(i,ch,base[ch],now,reducedMotion).map((v,axis)=>{
     const total=v+click[axis];
     return ch==='scale'?Math.max(.001,total):total;
    });
    if (ch==='rotation') nodes[i].rotation.set(...values.map(radians),'ZYX');
    else nodes[i][ch].fromArray(values);
   }
   const dt=lastLookFrame?Math.max(0,Math.min(.08,(now-lastLookFrame)/1000)):0;
   lastLookFrame=now;
   if(reducedMotion)lookX=lookY=0;
   else{
    const f=1-Math.exp(-dt*11.5);
    lookX+=(lookTX-lookX)*f;
    lookY+=(lookTY-lookY)*f;
   }
   const attention=Math.min(1,Math.hypot(lookX,lookY)*1.4),rhythm=Math.max(0,(now-lookSince)/1000)%3.35;
   const squash=1-.24*ease((rhythm-1.25)/.24)*ease((2.16-rhythm)/.36)*attention;
   for(const index of eyes){
    const group=nodes[index],rest=data.nodes[index];
    group.position.set(rest.position[0]+lookX*.125,rest.position[1]-lookY*.085,rest.position[2]);
    const [sx,sy,sz]=rest.scale||[1,1,1];
    group.scale.set(sx,sy*squash,sz);
   }
   pivot.rotation.set(pitch+lookY*.105,yaw+lookX*.155,0);
   scene.updateMatrixWorld(true);
   contactNodes.forEach(({node,data,knot},index)=>{
    point.fromArray(data).applyMatrix4(node.matrixWorld).applyMatrix4(camera.matrixWorldInverse);
    scaleWorld.setFromMatrixScale(node.matrixWorld);
    const slot=index*4;
    contacts[slot]=point.x; contacts[slot+1]=point.y; contacts[slot+2]=point.z;
    contacts[slot+3]=data[3]*Math.max(scaleWorld.x,scaleWorld.y,scaleWorld.z);
    if (knot) bowContact.set(contacts.subarray(slot,slot+4));
   });
   renderer.render(scene,camera);
  },
  react() {
   if (reactionNames.length) start(data.clips[reactionNames[nextReaction++%reactionNames.length]],performance.now());
  },
  play(name,reducedMotion) {
   const clip=data.clips[name], now=performance.now();
   if (!clip) return;
   if (name.startsWith('click_')) {start(clip,now);return;}
   if (clip===active) return;
   const from=new Map();
   for (const [i,base] of animatedBones) from.set(i,Object.fromEntries(channels.map(ch=>[ch,stateValue(i,ch,base[ch],now,reducedMotion)])));
   stateFrom=from;
   active=clip;
   activeAt=now;
  },
  deform(xx,xy,yy) {
   elastic.matrix.set(1+xx,xy,0,0,xy,1+yy,0,0,0,0,1,0,0,0,0,1);
   elastic.matrixWorldNeedsUpdate=true;
  },
  look(x,y) {
   if(Math.hypot(lookTX,lookTY)<.01&&Math.hypot(x,y)>.01)lookSince=performance.now();
   lookTX=x;lookTY=y;
  },
  rotate(dx,dy) {
   yaw = (yaw+dx*.013)%(2*Math.PI);
   pitch = Math.max(-1.2,Math.min(1.2,pitch+dy*.013));
  },
  dispose() {
   model.traverse(node=>node.geometry?.dispose());
   materials.flat().forEach(material=>material.dispose());
   texture.dispose();
   reactions.dispose(); grass.dispose();
   lighting.dispose();
   renderer.dispose();
  }
 };
}
