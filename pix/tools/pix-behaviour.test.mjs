import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {gunzipSync} from 'node:zlib';
import {PIX_WAKE_STATES} from '../web/pix-wake-states.js';
import {createPixBehaviour,pixLookTarget} from '../web/pix-behaviour.js';

test('idle groove waits, runs briefly, and is interrupted by the user',()=>{
 const mood=createPixBehaviour(0);
 assert.equal(mood.step(9700).clip,'Idle');
 assert.equal(mood.step(9800).clip,'idle_groove');
 assert.equal(mood.step(10400).clip,'idle_groove');
 mood.touch(10500);
 assert.equal(mood.step(10501).clip,'Idle');
 assert.equal(mood.step(15000).clip,'Idle');
 assert.equal(mood.step(23900).clip,'idle_groove');
});
test('playing music loops through a long track and pauses back to Idle',()=>{
 const mood=createPixBehaviour(0);
 assert.equal(mood.step(1399,{music:true}).clip,'Idle');
 for(const now of [1400,4200,9800,15400,60000,179999]){
  assert.equal(mood.step(now,{music:true}).clip,'idle_groove');
 }
 assert.equal(mood.step(180125).clip,'Idle');
 assert.equal(mood.step(187000).clip,'Idle');
 assert.equal(mood.step(189925).clip,'idle_groove');
});
test('while music plays gaze reactions coexist with dance, but interaction preempts both',()=>{
 const mood=createPixBehaviour(0);
 mood.step(0,{music:true});
 assert.deepEqual(mood.step(2100,{music:true,tracking:true}),{clip:'idle_groove'});
 assert.deepEqual(mood.step(3750,{music:true,tracking:true}),{clip:'idle_groove',expression:'click_wink_left'});
 mood.touch(4100);
 assert.equal(mood.step(4200,{music:true,blocked:true}).clip,'Idle');
 assert.equal(mood.step(5499,{music:true}).clip,'Idle');
 assert.equal(mood.step(5500,{music:true}).clip,'idle_groove');
 assert.equal(mood.step(6000,{music:true,blocked:true}).clip,'Idle');
 assert.equal(mood.step(16000,{music:true}).clip,'idle_groove');
});
test('nearby tracking picks a brief expression and never steps on the chat',()=>{
 const mood=createPixBehaviour(0);
 assert.deepEqual(mood.step(500,{tracking:true}),{clip:'Idle'});
 assert.equal(mood.step(2149,{tracking:true}).expression,undefined);
 assert.equal(mood.step(2150,{tracking:true}).expression,'click_wink_left');
 assert.equal(mood.step(2400,{tracking:true,blocked:true}).expression,undefined);
 assert.equal(mood.step(8900,{tracking:true}).expression,undefined);
});
test('gaze tracks all four window corners, remembers direction, and ignores outside points',()=>{
 const bounds={left:1094,top:604,width:136,height:136};
 const viewport={width:1280,height:800};
 const target=(x,y)=>pixLookTarget(x,y,bounds,viewport);
 assert.deepEqual(target(1162,672),{x:0,y:0});
 assert.ok(target(1,1).x<-990 && target(1,1).y<-990);
 assert.ok(target(1279,1).x>700 && target(1279,1).y<-990);
 assert.ok(target(1,799).x<-990 && target(1,799).y>700);
 assert.ok(target(1279,799).x>700 && target(1279,799).y>700);
 assert.ok(target(10,672).x<target(930,672).x);
 assert.equal(target(1280,799),null);
 assert.equal(target(-1,0),null);
});

test('a sleeping PIX ignores motion, clicks, focus changes and other UI',()=>{
 const mood=createPixBehaviour(0);
 assert.notEqual(mood.step(89_999).clip,'Sleep In');
 assert.deepEqual(mood.step(90_000),{clip:'Sleep In',sleeping:true});
 mood.touch(90_403);
 assert.equal(mood.step(91_199).clip,'Sleep In');
 assert.equal(mood.step(91_200).clip,'Sleep');
 mood.motion(400_500); mood.touch(400_600);
 assert.deepEqual(mood.step(401_000,{tracking:true,blocked:true}),{clip:'Sleep',sleeping:true});
 assert.equal(mood.step(401_100,{tracking:true}).clip,'Sleep');
});
test('a new playback edge wakes PIX and then it returns to dancing',()=>{
 const mood=createPixBehaviour(0);
 mood.step(0,{music:true});
 assert.equal(mood.step(179_999,{music:true}).clip,'idle_groove');
 assert.equal(mood.step(180_000,{music:true}).clip,'Sleep In');
 assert.equal(mood.step(181_200,{music:true}).clip,'Sleep');
 assert.equal(mood.step(181_500,{music:true,blocked:true}).clip,'Sleep');
 assert.equal(mood.step(182_000).clip,'Sleep');
 assert.deepEqual(mood.step(183_000,{music:true}),{clip:'wake_slow_blink',waking:true});
 mood.touch(183_500);mood.motion(183_800);
 assert.equal(mood.step(185_339,{music:true,tracking:true}).clip,'wake_slow_blink');
 assert.equal(mood.step(185_340,{music:true,tracking:true}).clip,'idle_groove');
});
test('music while blocked queues the wake until visible, with all three clips rotating',()=>{
 const mood=createPixBehaviour(0);
 for(const {clip,seconds} of PIX_WAKE_STATES){
  const t=PIX_WAKE_STATES.findIndex(x=>x.clip===clip)*100_000+90_000;
  assert.equal(mood.step(t).clip,'Sleep In');
  assert.deepEqual(mood.step(t+1700,{music:true,blocked:true}),{clip:'Sleep',sleeping:true,waking:true});
  assert.deepEqual(mood.step(t+4200,{music:true}),{clip,waking:true});
  assert.equal(mood.step(t+4200+Math.round(seconds*1000),{music:true}).clip,'idle_groove');
  mood.step(t+9900);
 }
});
test('packed wake tracks start asleep and settle into neutral with distinct eye timing',()=>{
 const {clips}=JSON.parse(gunzipSync(readFileSync(new URL('../web/assets/model.json.gz',import.meta.url))));
 const starts=new Map(clips.Sleep.tracks.map(c=>[c.node+':'+c.channel,c.frames[0].slice(1,4)]));
 const ends=new Map(clips.Idle.tracks.map(c=>[c.node+':'+c.channel,c.frames[0].slice(1,4)]));
 const close=(poses,t,key)=>{const fallback=t.channel==='scale'?[1,1,1]:[0,0,0];return poses.get(key)||fallback;};
 const eyes=clips.Sleep.tracks.filter(t=>t.channel==='scale'&&t.frames[0][2]===.088).map(t=>t.node);
 assert.equal(eyes.length,2);
 const pattern=new Set();
 for(const {clip,seconds} of PIX_WAKE_STATES){
  assert.equal(clips[clip].length,seconds);
  assert.equal(clips[clip].loop,'hold');
  for(const t of clips[clip].tracks){
   const key=t.node+':'+t.channel;
   for(let j=1;j<=3;j++){
    assert.ok(Math.abs(t.frames[0][j]-close(starts,t,key)[j-1])<.00002);
    assert.ok(Math.abs(t.frames.at(-1)[j]-close(ends,t,key)[j-1])<.00002);
   }
  }
  const eyeTracks=eyes.map(node=>clips[clip].tracks.find(t=>t.channel==='scale'&&t.node===node));
  assert.ok(eyeTracks.every(t=>t.frames.some(f=>f[2]>.25&&f[2]<.85)));
  pattern.add(JSON.stringify(eyeTracks.map(t=>t.frames.find(f=>f[2]>.55)[0])));
 }
 assert.equal(pattern.size,3);
});
test('chat and accessibility block nap scheduling until they close',()=>{
 const mood=createPixBehaviour(0);
 assert.equal(mood.step(181_000,{blocked:true}).clip,'Idle');
 assert.equal(mood.step(181_125).clip,'Idle');
 assert.notEqual(mood.step(270_999).clip,'Sleep');
 assert.equal(mood.step(271_000).clip,'Sleep In');
});

test('exactly 30 seconds minimized forces Sleep even with music or mouse activity',()=>{
 const mood=createPixBehaviour(0);
 mood.step(0,{music:true});
 assert.equal(mood.step(20_000,{minimizedFor:0,music:true,blocked:true}).clip,'Idle');
 mood.motion(45_000);mood.touch(48_000);
 assert.equal(mood.step(49_999,{minimizedFor:29_999,music:true}).clip,'Idle');
 assert.deepEqual(mood.step(50_000,{minimizedFor:30_000,music:true,tracking:true}),{clip:'Sleep',sleeping:true});
 assert.equal(mood.step(51_000,{minimizedFor:31_000,music:false}).clip,'Sleep');
 assert.equal(mood.step(52_000,{minimizedFor:32_000,music:true}).clip,'Sleep');
 assert.equal(mood.step(53_000,{restoredAfter:33_000,music:true}).clip,'Sleep');
 assert.equal(mood.step(60_000,{music:true}).clip,'Sleep');
});
test('the native restore duration covers suspended timers; an already playing track cannot wake PIX',()=>{
 const mood=createPixBehaviour(0);
 assert.equal(mood.step(50_000,{restoredAfter:30_200}).clip,'Sleep');
 assert.equal(mood.step(50_200,{music:true,musicBaseline:true}).clip,'Sleep');
 mood.touch(50_300);mood.motion(50_400);
 assert.equal(mood.step(50_700,{music:true}).clip,'Sleep');
 assert.equal(mood.step(52_000).clip,'Sleep');
 assert.equal(mood.step(53_000,{music:true}).clip,'wake_slow_blink');
});
test('brief minimize and ordinary loss of focus are not a forced nap',()=>{
 const mood=createPixBehaviour(0);
 assert.notEqual(mood.step(29_999,{restoredAfter:29_999}).clip,'Sleep');
 assert.deepEqual(mood.step(200_000,{blocked:true}),{clip:'Idle'});
});

test('a click on the sleeping pet wakes it, but mouse motion and other clicks do not',()=>{
 const mood=createPixBehaviour(0);
 assert.equal(mood.step(90_000).clip,'Sleep In');
 assert.equal(mood.step(92_000).clip,'Sleep');
 mood.touch(92_100);mood.motion(92_300);
 assert.equal(mood.step(92_400).clip,'Sleep');
 assert.equal(mood.poke(92_500),true);
 assert.deepEqual(mood.step(92_500),{clip:'wake_slow_blink',waking:true});
 assert.equal(mood.poke(92_600),false);
 assert.equal(mood.step(95_000).clip,'Idle');
});

test('a click wakes PIX with the chat open after restoring the launcher',()=>{
 const mood=createPixBehaviour(0);
 assert.equal(mood.step(35_000,{restoredAfter:31_000,blocked:true,wakeBlocked:false}).clip,'Sleep');
 assert.equal(mood.poke(35_100),true);
 assert.deepEqual(mood.step(35_100,{blocked:true,wakeBlocked:false}),{clip:'wake_slow_blink',waking:true});
 assert.deepEqual(mood.step(37_440,{blocked:true,wakeBlocked:false}),{clip:'Idle'});
});
