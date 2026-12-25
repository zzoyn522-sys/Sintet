import assert from 'node:assert/strict';
import {createMascotClock, normalizeMascotSpeed} from '../frontend/home-mascot-actor.js';

for (const [value, expected] of [['150',150],[201,200],[32,50],[undefined,100],['bad',100],['',100],[null,100]]) {
  assert.equal(normalizeMascotSpeed(value),expected);
}
const clock = createMascotClock();
const equal = n => assert(Math.abs(clock.time - n) < 1e-9, 'Expected '+n+', got '+clock.time);
clock.resume(100);
clock.advance(140); equal(.04);
clock.setSpeed(200,160); equal(.06);
clock.advance(180); equal(.10);
clock.setSpeed(50,200); equal(.14);
clock.advance(240); equal(.16);
clock.pause();
clock.advance(4800); equal(.16);
clock.setSpeed(100,5000); equal(.16);
clock.resume(6000);
clock.advance(6040); equal(.20);
clock.advance(6200); equal(.28);
clock.reset(6200); equal(0);
clock.advance(6240); equal(.04);