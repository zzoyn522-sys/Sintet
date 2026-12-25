import { readFileSync, writeFileSync } from 'node:fs';
import { gunzipSync } from 'node:zlib';

const source = new URL('../web/assets/model.json.gz', import.meta.url);
const { nodes, clips } = JSON.parse(gunzipSync(readFileSync(source)));
const output = [], channels = ['position', 'rotation', 'scale'];

function uint(value) {
 const bytes = Buffer.alloc(4);
 bytes.writeUInt32LE(value >>> 0);
 output.push(bytes);
}
function floats(values) {
 const bytes = Buffer.alloc(values.length * 4);
 values.forEach((value, index) => bytes.writeFloatLE(value, index * 4));
 output.push(bytes);
}

output.push(Buffer.from('PIX3'));
uint(nodes.length);
for (const { parent, position, rotation, scale=[1,1,1], mesh, material=0, contact=[0,0,0,0] } of nodes) {
 uint(parent);
 floats(position);
 floats(rotation);
 floats(scale);
 uint(mesh?.texture || 0);
 uint(material);
 floats(contact);
 uint(mesh?.positions.length / 3 || 0);
 uint(mesh?.indices.length || 0);
 if (!mesh) continue;
 floats(mesh.positions);
 floats(mesh.directions);
 floats(mesh.uvs);
 const indices = Buffer.alloc(mesh.indices.length * 4);
 mesh.indices.forEach((value, index) => indices.writeUInt32LE(value, index * 4));
 output.push(indices);
}

if (!clips.Idle) throw new Error('PIX requires Idle');
const orderedClips = [['Idle', clips.Idle], ...Object.entries(clips).filter(([name]) => name !== 'Idle')];
uint(orderedClips.length);
for (const [name,{ length, loop, tracks }] of orderedClips) {
 const utf8 = Buffer.from(name,'utf8');
 uint(utf8.length);
 output.push(utf8);
 uint(loop==='loop' ? 1 : loop==='hold' ? 2 : 0);
 floats([length]);
 uint(tracks.length);
 for (const { node, channel, frames } of tracks) {
  uint(node);
  uint(channels.indexOf(channel));
  uint(frames.length);
  for (const [time, x, y, z, interpolation] of frames) {
   floats([time, x, y, z]);
   uint(interpolation === 'step' ? 1 : interpolation === 'catmullrom' ? 2 : 0);
  }
 }
}
writeFileSync(new URL('../../native/bin/pix-model.bin', import.meta.url), Buffer.concat(output));
