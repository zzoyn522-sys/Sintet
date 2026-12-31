import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
const read = name => readFileSync(new URL('../frontend/'+name, import.meta.url), 'utf8');
const data = text => [...text.matchAll(/<tspan x="([\d.-]+)" y="([\d.-]+)" fill="(#[\da-f]{6})">([#.\\+@:*%=])<\/tspan>/gi)].map(m=>m.slice(1));
const outlined = text => [...text.matchAll(/<use x="([\d.-]+)" y="([\d.-]+)" fill="(#[\da-f]{6})" stroke="(#[\da-f]{6})" stroke-width="([\d.]+)" stroke-linejoin="round" href="(#[^"]+)" xlink:href="(#[^"]+)" data-glyph="([#.\\+@:*%=])"\/>/gi)];
for (const name of ['proviazes-mascot-ascii','proviazes-mascot-blink']) {
  const base=read('assets/'+name+'.svg'), glyphs=data(base);
  assert.equal(glyphs.length,name.endsWith('ascii')?1307:34);
  for (const [suffix,stroke] of [['-linux.svg','1.05'],['-linux-hidpi.svg','0.5']]) {
    const svg=read('assets/'+name+suffix);
    assert.match(svg,/viewBox="168 176 688 656"/);
    assert.doesNotMatch(svg,/<text\b|<tspan\b/);
    const paths=new Set([...svg.matchAll(/<path id="([^"]+)" d="[^"]+"\/>/g)].map(m=>'#'+m[1]));
    assert.equal(paths.size,8);
    const entries=outlined(svg);
    assert.equal(entries.length,glyphs.length);
    for (const [i,m] of entries.entries()) {
      assert.deepEqual([m[1],m[2],m[3],m[8]],glyphs[i]);
      assert.equal(m[3],m[4]);
      assert.equal(m[5],stroke);
      assert.equal(m[6],m[7]);
      assert.ok(paths.has(m[6]));
    }
  }
}
const js=read('mascot-motion.js');
assert.match(js,/root\.dataset\.platform === 'linux' && typeof Path2D === 'function'/);
assert.match(js,/context\.fill\(glyphPath\)/);
assert.match(js,/context\.stroke\(glyphPath\)/);
assert.match(js,/context\.fillText\(art\.glyph, x \+ drift, y\)/);
assert.match(js,/const stroke = Number\(tag\.getAttribute\('stroke-width'\)\)/);
const css=read('studio.css');
assert.match(css,/data-platform="linux"\] \.mascot-sprite:not\(\[data-canonical-ascii\]\)/);
console.log('ASCII canonical outlines preserve all 1341 glyphs, colors, viewBox and Linux-only routing.');