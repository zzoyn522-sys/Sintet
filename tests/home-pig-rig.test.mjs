import assert from 'node:assert/strict';
import {pigRig} from '../frontend/home-pig-rig.js';

function bounds([[px,py,pz],x,y,z,w,h,d,u,v,a=0]) {
  const pts=[];
  for(const i of [x,x+w])for(const j of [y,y+h])for(const k of [z,z+d]){
    pts.push([px+i,py+j*Math.cos(a)-k*Math.sin(a),pz+j*Math.sin(a)+k*Math.cos(a)]);
  }
  const clean = n => Math.round(n*1e8)/1e8;
  return [0,1,2].map(i=>{
    const c=pts.map(p=>p[i]);return [clean(Math.min(...c)),clean(Math.max(...c))];
  });
}
const pose=pigRig();
assert.equal(pose.length,7);
assert.deepEqual(bounds(pose[0]),[[-5,5],[-14,-6],[-8,8]],'horizontal torso and belly');
assert.deepEqual(bounds(pose[1]),[[-4,4],[-15,-7],[5,13]],'head at front and above belly');
assert.deepEqual(bounds(pose[2]),[[-2,2],[-11,-8],[13,14]],'centered snout protrudes past the eyes');
assert.deepEqual(pose.slice(0,3).map(p=>p.slice(7,9)),[[28,8],[0,0],[16,16]],'distinct torso, head and muzzle tiles');
for(const p of pose.slice(3))assert.deepEqual(bounds(p)[1],[-6,0],'all four neutral hooves planted');
// иззоп
for(let swing=-1;swing<=1;swing+=.025){
  const poseDuringMotion=pigRig({swing,nod:.4,twist:.7,lean:.23});
  assert.deepEqual(poseDuringMotion.slice(0,3),pose.slice(0,3),'head and snout remain joined and the proper UV stays fixed');
  const legs=poseDuringMotion.slice(3);
  const feet=legs.map(p=>bounds(p)[1][1]);
  assert(feet.every(n=>n<=1e-8),'a hoof went below the floor');
  assert(feet.filter(n=>Math.abs(n)<1e-8).length>=2,'must keep at least one diagonal planted');
  assert(legs.every(p=>Math.abs(p[9])<=.48),'a leg rotated backward beyond gait limits');
}
