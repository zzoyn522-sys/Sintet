const phases={
 thinking:'Thinking',
 work:'Working / Building',
 download:'Loading',
 waiting:'Загружаюсь / Лагаю',
};
export const pixGestures={
 dance:['dance',4000],wink:['click_wink_left',690],giggle:['click_giggle',940],
 surprise:['click_surprise',780],shy:['Застеснялся',2000],greet:['appear_soft_smile',2080],
 peek:['appear_peek_wink',2160],celebrate:['click_big',870],sad:['Error / Sad',2000],
};
export const pixAppearances=[
 ['appear_soft_smile',2080],['appear_peek_wink',2160],['appear_surprised_pop',2140],
];
export const pixDepartures=[
 ['disappear_sleepy_sink',1940],['disappear_wink_glide',2000],['disappear_smile_hop',1960],
];
const errors=new Set(['failed','unavailable','status_unavailable','launch_unavailable','exited_early','error']);
const cautions=new Set(['blocked','interrupted_unverified','approval_pending','conflicts','partial','confirmation_required']);
const successes=new Set(['created','installed','saved','undone','process_running','repaired','updated','optimized','backup_created','duplicated']);

export function createPixTaskAnimation(){
 let phase=null,shot=null,success=0,speech=0,appearance=0;
 function gesture(name,now,wait=false){
  const selected=Object.hasOwn(pixGestures,name)&&pixGestures[name];
  if(!selected)return false;
  const [clip,duration]=selected;
  shot={clip,duration,until:wait?null:now+duration};
  return true;
 }
 return {
  phase(name){phase=phases[name]||null;},
  gesture,
  appear(now){
   const [clip,duration]=pixAppearances[appearance++%pixAppearances.length];
   shot={clip,until:now+duration};
  },
  finish(status,now){
   phase=null;
   if(status==='animated')return;
   if(errors.has(status))gesture('sad',now);
   else if(cautions.has(status))gesture('shy',now);
   else if(status==='cancelled')shot={clip:'click_sleepy',until:now+1060};
   else if(successes.has(status))gesture(['celebrate','giggle','wink'][success++%3],now);
   else gesture(['wink','giggle','shy'][speech++%3],now);
  },
  clip(now,reduced=false){
   if(reduced)return null;
   if(shot?.until===null)shot.until=now+shot.duration;
   if(shot&&now>=shot.until)shot=null;
   return shot?.clip||phase;
  },
  reset(){phase=null;shot=null;},
 };
}
