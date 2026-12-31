import {PIX_WAKE_STATES} from './pix-wake-states.js';

// Autonomous behaviour is wall-clock based. It never competes with direct input or chat.
export const PIX_MINIMIZED_NAP=30_000;
const QUIET_NAP=90_000, MUSIC_NAP=180_000, SLEEP_IN=1200;
export function createPixBehaviour(start=0) {
 let lastTouch=start,danceUntil=0,danceAfter=0,followSince=null,nextFace=0,faceIndex=0,wasMusic=false;
 let lastActivity=start,sleepAt=null,wake=null,wakeIndex=0;
 function motion(now){if(sleepAt===null&&!wake)lastActivity=now;}
 const faces=['click_wink_left','click_side','click_wink_right','click_giggle'];
 function touch(now) {
  if(sleepAt!==null||wake)return;
  motion(now);lastTouch=now; danceUntil=0; followSince=null;
 }
 function poke(now,reduced=false) {
  if(sleepAt===null||wake)return false;
  sleepAt=null;
  lastActivity=now;
  if(!reduced)wake={state:PIX_WAKE_STATES[wakeIndex++%PIX_WAKE_STATES.length],at:null};
  return true;
 }
 function step(now,{blocked=false,wakeBlocked=blocked,tracking=false,music=false,reduced=false,minimizedFor=null,restoredAfter=0,musicBaseline=false}={}) {
  if((minimizedFor??0)>=PIX_MINIMIZED_NAP||restoredAfter>=PIX_MINIMIZED_NAP){
   // The launcher is not drawing the fall-asleep sequence; restore directly in the sleeping pose.
   if(sleepAt===null||wake)sleepAt=now-SLEEP_IN;
   wake=null;danceUntil=0;followSince=null;wasMusic=music;
   return {clip:'Sleep',sleeping:true};
  }
  if(minimizedFor!==null){
   wasMusic=music;
   if(sleepAt!==null||wake)return {clip:'Sleep',sleeping:true};
   lastActivity=now;danceUntil=0;followSince=null;
   return {clip:'Idle'};
  }
  const startsMusic=music&&!wasMusic&&!musicBaseline;
  if(music)danceUntil=0;
  if(startsMusic){
   poke(now,reduced);
   lastActivity=now;
  }else if(!music&&wasMusic){
   danceAfter=now+9800;
   lastActivity=now;
  }
  wasMusic=music;
  if(wake){
   if(reduced)wake=null;
   else {
    if(wake.at===null&&!wakeBlocked)wake.at=now;
    if(wake.at===null)return {clip:'Sleep',sleeping:true,waking:true};
    if(now-wake.at<wake.state.seconds*1000)return {clip:wake.state.clip,waking:true};
    wake=null;
    lastActivity=now;
   }
  }
  if(sleepAt!==null)return {clip:now-sleepAt<SLEEP_IN?'Sleep In':'Sleep',sleeping:true};
  if(blocked) {
   motion(now);danceUntil=0;followSince=null;
   return {clip:'Idle'};
  }
  if(!reduced&&now-lastActivity>=(music?MUSIC_NAP:QUIET_NAP)){
   sleepAt=now;
   danceUntil=0;followSince=null;
   return {clip:'Sleep In',sleeping:true};
  }
  const musicClip=music&&now-lastTouch>=1400?'idle_groove':'Idle';
  if(tracking) {
   danceUntil=0;
   if(followSince===null){followSince=now;nextFace=now+1650;}
   if(now>=nextFace) {
    const expression=faces[faceIndex++%faces.length];
    nextFace=now+4900+(faceIndex%3)*510;
    return {clip:musicClip,expression};
   }
   return {clip:musicClip};
  }
  followSince=null;
  if(music)return {clip:musicClip};
  if(now<danceUntil)return {clip:'idle_groove'};
  if(now>=danceAfter && now-lastActivity>=9800) {
   danceUntil=now+3400;
   danceAfter=now+14000;
   return {clip:'idle_groove'};
  }
  return {clip:'Idle'};
 }
 return {touch,motion,poke,step};
}
export function pixLookTarget(x,y,{left,top,width,height},viewport){
 if(!Number.isFinite(x)||!Number.isFinite(y)||width<=0||height<=0||
  x<0||y<0||x>=viewport.width||y>=viewport.height)return null;
 const response=(delta,span)=>{
  const scale=Math.max(90,span*.95);
  return Math.round(Math.tanh(delta/scale)*1000);
 };
 return {x:response(x-left-width/2,width),y:response(y-top-height/2,height)};
}
