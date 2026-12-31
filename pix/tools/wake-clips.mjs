import {PIX_WAKE_STATES} from '../web/pix-wake-states.js';

const smooth=t=>t*t*(3-2*t);
const lerp=(a,b,t)=>a+(b-a)*t;
const round=v=>Math.round(v*100000)/100000;
const zero=[0,0,0],one=[1,1,1];

// Time (fraction), left eye, right eye, straighten, yaw offset, roll offset, brow lift.
// Slower bilateral opening and blink; one eye peeks out; a little nod and double blink.
const gestures=[
 [[0,0,0,0,0,0,0],[.16,0,0,.04,0,0,0],[.34,.49,.39,.24,0,-.7,.035],
  [.47,.25,.18,.38,0,-1.9,0],[.63,.9,.78,.69,-1,0,.06],[.69,.12,.07,.76,-1,0,.025],
  [.78,1,1,.88,-.5,0,.1],[1,1,1,1,0,0,0]],
 [[0,0,0,0,0,0,0],[.11,0,0,.03,0,0,0],[.26,.82,.04,.19,-3.4,-1.25,.13],
  [.43,.75,.14,.42,2.6,-2.4,.10],[.55,1,.62,.61,4.4,1.9,.10],
  [.64,.19,.22,.74,2.3,1.1,0],[.75,1,1,.90,.7,0,.09],[1,1,1,1,0,0,0]],
 [[0,0,0,0,0,0,0],[.13,.07,.07,.08,0,1.3,0],[.30,.57,.53,.3,1.8,2,.045],
  [.43,.16,.13,.16,0,-4.1,0],[.54,.32,.3,.34,0,-2.4,.045],[.68,1,.95,.80,-2.6,.8,.15],
  [.75,.35,.35,.9,-1.5,.25,0],[.82,1,1,.97,.5,0,.10],[1,1,1,1,0,0,0]]
];
function gestureAt(row,t){
 const i=row.findIndex(k=>k[0]>=t);
 if(i<=0)return row[i===0?0:row.length-1].slice(1);
 const a=row[i-1],b=row[i],x=smooth((t-a[0])/(b[0]-a[0]));
 return a.slice(1).map((v,j)=>lerp(v,b[j+1],x));
}
export function addWakeClips(clips,nodesByName){
 const head=nodesByName.get('PIX · Head only');
 const ids=Object.fromEntries(['Eye.L','Eye.R','Catchlight.L','Catchlight.R','Brow.L','Brow.R','Mouth','Mouth · Surprised O'].map(n=>[n,nodesByName.get(n)]));
 if(head===undefined||Object.values(ids).some(n=>n===undefined)||!clips.Sleep||!clips.Idle)throw Error('Missing PIX wake animation joints');
 const end=clips.Idle, begin=clips.Sleep;
 const byPose=c=>new Map(c.tracks.map(t=>[t.node+':'+t.channel,t.frames[0].slice(1,4)]));
 const a=byPose(begin),b=byPose(end);
 const keys=new Set([...a.keys(),...b.keys()]);
 // Normal smiles are visible at default scale in Idle.
 for(const {clip,seconds} of PIX_WAKE_STATES){
  const curve=gestures[PIX_WAKE_STATES.findIndex(s=>s.clip===clip)];
  const times=[...new Set([...Array.from({length:Math.ceil(seconds*30)+1},(_,i)=>round(i/Math.ceil(seconds*30))),...curve.map(k=>k[0])])].sort((x,y)=>x-y);
  const samples=times.map(t=>[round(t*seconds),...gestureAt(curve,t)]);
  const tracks=[...keys].map(key=>{
   const [index,channel]=key.split(':'),node=Number(index);
   const rest=channel==='scale'?one:zero,from=a.get(key)||rest,to=b.get(key)||rest;
   return {node,channel,frames:samples.map(([t,left,right,body,yaw,roll,brow],i)=>{
    const side=node===ids['Eye.L']||node===ids['Catchlight.L']||node===ids['Brow.L']?left:
     node===ids['Eye.R']||node===ids['Catchlight.R']||node===ids['Brow.R']?right:null;
    const mouthClosed=channel==='scale'&&(node===ids.Mouth||node===ids['Mouth · Surprised O']);
    let amt=side===null?body:side;
    if(channel==='scale'&&(node===ids['Catchlight.L']||node===ids['Catchlight.R']))amt=smooth(Math.max(0,Math.min(1,(amt-.32)/.68)));
    if(mouthClosed)amt=smooth(Math.min(1,body*1.72));
    const values=from.map((v,j)=>lerp(v,to[j],amt));
    if(node===head&&channel==='rotation'){values[1]+=yaw;values[2]+=roll;}
    if(node===head&&channel==='position')values[1]+=.31*Math.sin(Math.PI*body)*body;
    if(channel==='position'&&(node===ids['Brow.L']||node===ids['Brow.R']))values[1]+=brow*(.2+.8*side);
    const pose=i===0?from:i===samples.length-1?to:values;
    return [t,...pose.map(round),'linear'];
   })};
  });
  clips[clip]={length:seconds,loop:'hold',tracks};
 }
}
