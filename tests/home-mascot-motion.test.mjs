import assert from 'node:assert/strict';
import {characters, poseFor} from '../frontend/home-mascot-actor.js';

// кодекс делай лучше алеее
for (const character of characters) {
  for (const preset of ['hop','float','look','stretch']) {
    const rest = poseFor(character,preset,null);
    assert.equal(rest.jump,0);
    const samples = Array.from({length:240},(_,i)=>poseFor(character,preset,i/30));
    for (const pose of samples) {
      assert.ok(pose.jump >= 0 && pose.jump < 5);
      for (const key of ['yaw','nod','twist','lean','swing','jump','wave','offset']) {
        assert.ok(Number.isFinite(pose[key]));
      }
    }
    const motion = preset === 'hop' || preset === 'float' ? 'jump' : 'yaw';
    const values = samples.map(pose=>pose[motion]);
    assert.ok(Math.max(...values)-Math.min(...values) > .4, character+'/'+preset);
  }
}
