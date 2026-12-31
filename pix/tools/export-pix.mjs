import {readFileSync, writeFileSync} from 'node:fs';
import {gzipSync} from 'node:zlib';
import {addWakeClips} from './wake-clips.mjs';

// Export the PIX Blockbench mesh, texture atlas and supported animation tracks.
const [source, destination] = process.argv.slice(2);
if (!source || !destination) throw new Error('Usage: node pix/tools/export-pix.mjs model.bbmodel pix/web/assets');
const model = JSON.parse(readFileSync(source, 'utf8'));
const groups = new Map(model.groups.map(group => [group.uuid, group]));
const elements = new Map(model.elements.map(element => [element.uuid, element]));
const nodes = [];
const poses = new Map();
const nodesByName=new Map();
// Analytic contact emitters follow the existing animated joint transforms.
const contactRadii = new Map([
 ['Pill eye.L',.70],['Pill eye.R',.70],['Darting iris.L',.47],['Darting iris.R',.47],
 ['Memory foam cushion.L',1.40],['Memory foam cushion.R',1.40],
 ['Center knot',1.10],['Soft fold.L',.75],['Soft fold.R',.75],
 ['Headband piping',.74]
]);
function renderSurface(element) {
 const name=element.name;
 const material=name.startsWith('Cloud ') ? 1 : /^(Pill eye|Darting iris)\./.test(name) ? 2 :
  /^Memory foam cushion\./.test(name) ? 7 : /^(Lavender shell|Circular outer plate)\./.test(name) ? 8 :
  name==='Headband piping' ? 6 : name==='Soft padded headband' ? 5 :
  name==='Center knot' ? 4 : /^(Soft fold|Satin fold)\./.test(name) ? 3 : 0;
 const radius=contactRadii.get(name);
 const points=Object.values(element.vertices);
 const center=radius?[0,1,2].map(axis=>{
  const values=points.map(v=>v[axis]);
  return (Math.min(...values)+Math.max(...values))*.5;
 }):null;
 if (name.startsWith('Pill eye.') && center) center[2]+=.14;
 // Put the band emitter on the crown of the curved mesh, not in its empty center.
 if (name==='Headband piping' && center) center[1]=Math.max(...points.map(v=>v[1]))-.13;
 return {...(material ? {material} : {}),...(center ? {contact:[...center.map(rounded),radius]} : {})};
}
const stateProps = new Map();
const relative = (origin, parent) => origin.map((value, axis) => value - parent[axis]);
const cross = (a, b) => [a[1]*b[2]-a[2]*b[1], a[2]*b[0]-a[0]*b[2], a[0]*b[1]-a[1]*b[0]];
const normalize = vector => {
 const length = Math.hypot(...vector) || 1;
 return vector.map(value => value / length);
};
const rounded = value => Math.round(value * 100000) / 100000;

function mesh(element,faces) {
 const triangles = faces.flatMap(face => face.vertices.slice(2).map((id, index) => ({
  corners:[face.vertices[0],face.vertices[index+1],id], uv:face.uv
 })));
 const smooth = element.shading === 'smooth';
 const normals = new Map();
 for (const triangle of triangles) {
  const [a,b,c] = triangle.corners.map(id => element.vertices[id]);
  triangle.normal = cross(relative(b,a),relative(c,a));
  for (const id of triangle.corners) {
   const previous = normals.get(id) || [0,0,0];
   normals.set(id,previous.map((value,i)=>value+triangle.normal[i]));
  }
 }
 const positions = [], directions = [], uvs = [], indices = [], vertices = new Map();
 for (const triangle of triangles) for (const id of triangle.corners) {
  const normal = normalize(smooth ? normals.get(id) : triangle.normal).map(rounded);
  const uv = triangle.uv[id];
  const key = [id,...uv,...normal].join(',');
  if (!vertices.has(key)) {
   vertices.set(key,positions.length / 3);
   positions.push(...element.vertices[id].map(rounded));
   directions.push(...normal);
   uvs.push(rounded(uv[0]/model.resolution.width),rounded(1-uv[1]/model.resolution.height));
  }
  indices.push(vertices.get(key));
 }
 return {positions,directions,uvs,indices};
}
function visit(entry, parent = -1, parentOrigin = [0,0,0]) {
 const group = typeof entry === 'object' && groups.get(entry.uuid);
 if (group) {
  if (group.export === false || group.visibility === false) return;
  const index = nodes.length;
  poses.set(group.uuid,index);
  nodesByName.set(group.name,index);
  // Optional face/FX groups are visible only in the corresponding animation.
  const state = /^Lag /.test(group.name) ? 'Загружаюсь / Лагаю' :
   group.name==='Minecraft Grass Block' ? 'intro_grass_block' : /^Shy /.test(group.name) ? 'Застеснялся' : /^Loading dot /.test(group.name) ? 'Loading' : undefined;
  if (state) stateProps.set(index,state);
  nodes.push({parent,position:relative(group.origin,parentOrigin),rotation:group.rotation || [0,0,0],
   ...(state ? {scale:[.001,.001,.001]} : {})});
  for (const child of entry.children) visit(child,index,group.origin);
 } else {
  const element = elements.get(entry);
  if (!element || element.type !== 'mesh' || element.export === false || element.visibility === false) return;
  const byTexture = new Map();
  for (const face of Object.values(element.faces)) {
   if (face.texture == null || !model.textures[face.texture] || face.vertices.length < 3) continue;
   if (!byTexture.has(face.texture)) byTexture.set(face.texture,[]);
   byTexture.get(face.texture).push(face);
  }
  for (const [texture,faces] of byTexture) nodes.push({parent,position:relative(element.origin,parentOrigin),
   rotation:element.rotation || [0,0,0],...renderSurface(element),mesh:{...mesh(element,faces),texture}});
 }
}
for (const root of model.outliner) visit(root);

const clips = {};
for (const animation of model.animations.filter(clip=>!clip.name.startsWith('transition_'))) {
 const tracks = [];
 for (const [uuid, animator] of Object.entries(animation.animators)) {
  if (!poses.has(uuid)) continue;
  for (const channel of ['position','rotation','scale']) {
   const frames = animator.keyframes.filter(frame=>frame.channel===channel).sort((a,b)=>a.time-b.time).map(frame=>{
    const {x,y,z} = frame.data_points[0];
    const values = [x,y,z].map(Number);
    if (!values.every(Number.isFinite)) throw new Error('Unsupported animation expression in '+animation.name);
    return [frame.time,...values,frame.interpolation];
   });
   const node = poses.get(uuid), propState=stateProps.get(node);
   if (frames.length && !(channel==='scale' && propState && propState!==animation.name)) tracks.push({node,channel,frames});
  }
 }
 for (const [node,state] of stateProps) {
  if (state===animation.name && !tracks.some(track=>track.node===node && track.channel==='scale')) {
   tracks.push({node,channel:'scale',frames:[[0,1,1,1,'linear']]});
  }
 }
 clips[animation.name] = {length:animation.length,loop:animation.loop,tracks};
}
if (!clips.Idle || Object.keys(clips).length < 2) throw new Error('Expected an Idle clip and click reactions');
// A small groove, not the main Dance: two soft bounces and a relaxed head tilt.
// Runtime keeps it as a named loop so the normal Idle mixer owns transitions.
const head=nodesByName.get('PIX · Head only');
if (head===undefined) throw new Error('Missing PIX head animation node');
const grooveLength=2.8, grooveTracks=clips.Idle.tracks.filter(t=>t.node!==head);
const idleHead=new Map(clips.Idle.tracks.filter(t=>t.node===head).map(t=>[t.channel,t.frames[0].slice(1,4)]));
const row=(time,axis,offset)=>{
 const neutral=idleHead.get(axis) || (axis==='scale'?[1,1,1]:[0,0,0]);
 return [rounded(time),...offset.map((x,i)=>rounded(x+neutral[i])),'linear'];
};
for (const channel of ['position','rotation','scale']){
 const frames=Array.from({length:71},(_,i)=>{
  const s=i/70,x=s*2*Math.PI, sway=Math.sin(x), bounce=.5-.5*Math.cos(2*x);
  const offsets=channel==='position'?[.26*sway,.27*bounce,0]:
   channel==='rotation'?[1.2*bounce,2.5*sway,-5.1*sway]:
   [.017*bounce,-.030*bounce,.013*bounce];
  return row(s*grooveLength,channel,offsets);
 });
 grooveTracks.push({node:head,channel,frames});
}
clips.idle_groove={length:grooveLength,loop:'loop',tracks:grooveTracks.map(t=>{
 if(t.node===head)return t;
 const still=t.frames[0].slice(1,4);
 return {...t,frames:[[0,...still,'linear'],[grooveLength,...still,'linear']]};
})};

addWakeClips(clips,nodesByName);

writeFileSync(destination+'/model.json.gz',gzipSync(JSON.stringify({nodes,clips}),{level:9}));
writeFileSync(destination+'/atlas.png',Buffer.from(model.textures[0].source.split(',')[1],'base64'));
writeFileSync(destination+'/reaction-atlas.png',Buffer.from(model.textures[1].source.split(',')[1],'base64'));
writeFileSync(destination+'/grass-atlas.png',Buffer.from(model.textures[2].source.split(',')[1],'base64'));
