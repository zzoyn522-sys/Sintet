import * as THREE from './vendor/three.js';

const WIDTH=110, HEIGHT=59, PERIOD=3.15;
const clamp=v=>Math.max(0,Math.min(1,v));
const ease=v=>{const t=clamp(v);return t*t*(3-2*t);};

// Rounded, extruded meshes with actual front, bevel and side surfaces.
function solid(points){
 const count=points.length;
 const center=points.reduce(([x,y],[px,py])=>[x+px/count,y+py/count],[0,0]);
 let area=0;
 for(let i=0;i<count;i++){
  const [x,y]=points[i],[a,b]=points[(i+1)%count];area+=x*b-y*a;
 }
 if(area<0)points.reverse();
 const position=[],normal=[];
 const emit=([x,y,z],[nx,ny,nz])=>{position.push(x,y,z);normal.push(nx,ny,nz);};
 const rings=[
  {z:-.79,scale:.80,side:.54,nz:-.84},{z:-.43,scale:1,side:1,nz:0},
  {z:.43,scale:1,side:1,nz:0},{z:.79,scale:.80,side:.54,nz:.84}
 ];
 const vertex=(i,r)=>{
  const [x,y]=points[i],dx=x-center[0],dy=y-center[1],length=Math.hypot(dx,dy)||1;
  return [[center[0]+dx*r.scale,center[1]+dy*r.scale,r.z],[r.side*dx/length,r.side*dy/length,r.nz]];
 };
 for(let i=0;i<count;i++){
  const j=(i+1)%count;
  for(let k=0;k<3;k++){
   const a=vertex(i,rings[k]),b=vertex(j,rings[k]),c=vertex(j,rings[k+1]),d=vertex(i,rings[k+1]);
   for(const v of [a,b,c,a,c,d])emit(...v);
  }
  for(const [index,dir] of [[3,1],[0,-1]]){
   const ring=rings[index],n=[0,0,dir];
   emit([...center,ring.z],n);
   emit(vertex(dir>0?i:j,ring)[0],n);emit(vertex(dir>0?j:i,ring)[0],n);
  }
 }
 const g=new THREE.BufferGeometry();
 g.setAttribute('position',new THREE.Float32BufferAttribute(position,3));
 g.setAttribute('noteNormal',new THREE.Float32BufferAttribute(normal,3));
 return g;
}
function noteShapes(){
 const oval=Array.from({length:28},(_,i)=>{
  const t=i/28*Math.PI*2,x=2.85*Math.cos(t),y=1.92*Math.sin(t);
  return [x*.973-y*.228,x*.228+y*.973];
 });
 return {
  head:solid(oval),
  stem:solid([[1.45,.1],[2.73,.1],[2.73,10.65],[1.45,10.65]]),
  beam:solid([[1.45,8.53],[9.73,10.45],[9.73,12.56],[1.45,10.65]]),
  flag1:solid([[1.48,10.83],[2.58,11.01],[4.55,9.30],[5.86,8.51],[5.15,7.61],[3.43,8.36],[1.48,9.09]]),
  flag2:solid([[4.92,9.07],[5.89,8.54],[6.79,7.22],[6.76,5.77],[5.4,4.45],[5.89,6.12],[5.5,7.14],[4.91,7.69]])
 };
}
function studioMaterial(color){
 const material=new THREE.MeshBasicMaterial({color,transparent:true});
 material.onBeforeCompile=shader=>{
  shader.vertexShader='attribute vec3 noteNormal; varying vec3 litNoteNormal;\n'+shader.vertexShader;
  shader.vertexShader=shader.vertexShader.replace('#include <begin_vertex>',
   '#include <begin_vertex>\nlitNoteNormal=normalize(normalMatrix*noteNormal);');
  shader.fragmentShader='varying vec3 litNoteNormal;\n'+shader.fragmentShader;
  shader.fragmentShader=shader.fragmentShader.replace('#include <color_fragment>',`
   #include <color_fragment>
   vec3 n=normalize(litNoteNormal);
   vec3 key=normalize(vec3(-.62,.63,.64));
   float keyLight=max(dot(n,key),0.0);
   float fillLight=max(dot(n,normalize(vec3(.72,.14,-.3))),0.0);
   float spec=pow(max(dot(n,normalize(key+vec3(0.,0.,1.))),0.0),19.);
   diffuseColor.rgb*=.43+.72*keyLight+.34*fillLight;
   diffuseColor.rgb+=vec3(1.,.91,.84)*(.39*spec);
  `);
 };
 return material;
}

export function createMusicNotes(layer){
 const canvas=layer.querySelector('canvas');
 const renderer=new THREE.WebGLRenderer({canvas,alpha:true,antialias:true,powerPreference:'low-power'});
 renderer.setClearColor(0,0);
 const scene=new THREE.Scene();
 const camera=new THREE.OrthographicCamera(-WIDTH/2,WIDTH/2,HEIGHT/2,-HEIGHT/2,.1,200);
 camera.position.set(0,0,90);
 const shapes=noteShapes();
 const seeds=[
  {x:-31,y:-17,drift:-11,phase:.02,tilt:-.28,scale:1.04,color:0xa78ce3,pair:true},
  {x:-1,y:-10,drift:4,phase:.45,tilt:.17,scale:1.09,color:0xf3ac62,pair:false},
  {x:31,y:-16,drift:9,phase:.75,tilt:-.18,scale:.94,color:0xb69bf2,pair:true}
 ];
 const notes=seeds.map(seed=>{
  const material=studioMaterial(seed.color);
  const group=new THREE.Group(), mesh=new THREE.Group();
  function part(geometry,x=0,y=0){
   const model=new THREE.Mesh(geometry,material);model.position.set(x,y,0);mesh.add(model);
  }
  part(shapes.head);part(shapes.stem);
  if(seed.pair){part(shapes.head,7,1.78);part(shapes.stem,7,1.78);part(shapes.beam);}
  else {part(shapes.flag1);part(shapes.flag2);}
  mesh.position.set(seed.pair?-3.65:-1.85,-5,0);
  group.add(mesh);scene.add(group);
  return {...seed,material,group};
 });
 let running=false,reduced=false,lost=false,frame=0,start=null,last=-Infinity,dpr=0;
 function draw(now){
  if(start===null)start=now;
  const ratio=Math.max(1,Math.min(2.5,window.devicePixelRatio||1));
  if(ratio!==dpr){dpr=ratio;renderer.setPixelRatio(dpr);renderer.setSize(WIDTH,HEIGHT,false);}
  const elapsed=(now-start)/1000;
  for(const [i,n] of notes.entries()){
   const u=reduced ? .42 : (elapsed/PERIOD+n.phase)%1;
   n.material.opacity=reduced?(i===1?1:0):ease(u/.21)*ease((.94-u)/.29);
   n.group.visible=n.material.opacity>.007;
   n.group.position.set(n.x+n.drift*u+2*Math.sin(u*Math.PI*2),n.y+33*u,0);
   n.group.rotation.set(-.23+.18*Math.cos(u*Math.PI*2),n.tilt+.72*Math.sin(u*Math.PI*2+.4*i),-.21+.4*u);
   n.group.scale.setScalar(n.scale*(.8+.3*ease(u/.42)));
  }
  renderer.render(scene,camera);
 }
 function loop(now){
  frame=0;
  if(!running||lost)return;
  if(reduced||now-last>=1000/31){last=now;draw(now);}
  if(!reduced)frame=requestAnimationFrame(loop);
 }
 function sync(){
  cancelAnimationFrame(frame);frame=0;last=-Infinity;
  layer.toggleAttribute('data-rendered',running&&!lost);
  if(running&&!lost)frame=requestAnimationFrame(loop);
 }
 canvas.addEventListener('webglcontextlost',event=>{event.preventDefault();lost=true;sync();});
 canvas.addEventListener('webglcontextrestored',()=>{lost=false;dpr=0;sync();});
 return {setActive(active,staticMode){
  if(running===active&&reduced===staticMode)return;
  if(running!==active)start=null;
  running=active;reduced=staticMode;sync();
 }};
}
