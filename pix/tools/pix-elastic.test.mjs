import test from 'node:test';
import assert from 'node:assert/strict';
import {createPixElastic,pixStretch} from '../web/pix-elastic.js';

test('the model stretches along a drag and is gently squeezed across it',()=>{
 const [sx,skew,sy]=pixStretch(300,0);
 assert.ok(sx>0&&sy<0&&skew===0);
 assert.ok(pixStretch(1500,0)[0]>sx);
 assert.ok(pixStretch(0,1500)[2]>0&&pixStretch(0,1500)[0]<0);
 assert.ok(pixStretch(500,500)[1]>0&&pixStretch(500,-500)[1]<0);
 assert.ok(pixStretch(1e6,0)[0]<.09);
 assert.deepEqual(pixStretch(0,0),[0,0,0]);
});
test('it jiggles after stopping and settles back to the exact original shape',()=>{
 const jiggle=createPixElastic();
 jiggle.begin(0,0,0);jiggle.tick(0);jiggle.push(26,0,16);jiggle.push(52,0,32);
 const stretched=jiggle.tick(90);
 assert.ok(stretched.matrix[0]>.02&&stretched.matrix[2]<0);
 let overshoot=false;
 for(let now=106;now<=1000;now+=16)if(jiggle.tick(now).matrix[0]<-.0004)overshoot=true;
 assert.ok(overshoot);
 assert.deepEqual(jiggle.tick(1000),{matrix:[0,0,0],moving:false});
});
test('the expression changes with speed and cycles within its speed group',()=>{
 const jiggle=createPixElastic();
 const drag=(d,t)=>{jiggle.begin(0,0,t);jiggle.push(d,0,t+20);return jiggle.end(t+24);};
 assert.equal(drag(1,0),null);
 assert.equal(drag(4,100),'click_wink_left');
 assert.equal(drag(5,200),'click_wink_right');
 assert.equal(drag(12,300),'click_giggle');
 assert.equal(drag(13,400),'click_double');
 assert.equal(drag(27,500),'click_surprise');
 assert.equal(drag(28,600),'click_dazed');
});
