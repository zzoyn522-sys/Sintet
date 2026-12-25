const MAX_STRETCH=.087, SPRING=270, DAMPING=19, HOLD=64;
const zero=()=>[0,0,0];

// Positive Y here points up, like the camera's coordinate system.
export function pixStretch(vx,vy){
 const speed=Math.hypot(vx,vy);
 if(!Number.isFinite(speed)||speed<6)return zero();
 const x=vx/speed,y=vy/speed,stretch=MAX_STRETCH*(1-Math.exp(-speed/505));
 return [stretch*(x*x-.57*y*y),stretch*1.57*x*y,stretch*(y*y-.57*x*x)];
}
export function createPixElastic(){
 let time=null, target=zero(), current=zero(), velocity=zero(), expires=0, last=null, peak=0, serial=0;
 function tick(now){
  const dt=time===null?0:Math.min(.2,Math.max(0,(now-time)*.001));
  const steps=Math.max(1,Math.ceil(dt/.008)),h=dt/steps;
  for(let i=0;i<steps;i++){
   const aim=now-(steps-i-1)*h*1000<expires?target:zero();
   for(let j=0;j<3;j++){
    velocity[j]+=(SPRING*(aim[j]-current[j])-DAMPING*velocity[j])*h;
    current[j]+=velocity[j]*h;
   }
  }
  time=now;
  const moving=now<expires||current.some(v=>Math.abs(v)>.00013)||velocity.some(v=>Math.abs(v)>.002);
  if(!moving){current=zero();velocity=zero();}
  return {matrix:current.slice(),moving};
 }
 function begin(x,y,now){
  last={x,y,t:now};peak=0;target=zero();expires=now;
 }
 function push(x,y,now){
  if(!last)return;
  const dt=Math.max(14,Math.min(100,now-last.t))*.001;
  const vx=(x-last.x)/dt,vy=(last.y-y)/dt;
  peak=Math.max(peak,Math.hypot(vx,vy));
  target=pixStretch(vx,vy);
  expires=now+HOLD;
  last={x,y,t:now};
 }
 function end(now){
  const speed=peak;
  last=null;target=zero();expires=now;
  if(speed<70)return null;
  const faces=speed>1000?['click_surprise','click_dazed']:speed>430?['click_giggle','click_double']:['click_wink_left','click_wink_right'];
  return faces[serial++%faces.length];
 }
 function reset(){
  time=null;last=null;peak=0;expires=0;target=zero();current=zero();velocity=zero();
 }
 return {begin,push,end,tick,reset};
}
