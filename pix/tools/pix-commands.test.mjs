import assert from 'node:assert/strict';
import test from 'node:test';
import {openPixLauncherPage} from '../web/pix-commands.js';

test('only resolves known navigation targets', async t => {
 const visits=[];
 t.mock.method(globalThis,'fetch',()=>{throw Error('must use the launcher integration')});
 globalThis.document={querySelector(selector){
  return {matches:()=>false,click:()=>visits.push(selector)};
 }};
 t.after(()=>{delete globalThis.document});
 assert.equal(openPixLauncherPage('#delete'),false);
 assert.equal(openPixLauncherPage('memory'),true);
 assert.deepEqual(visits,['#settings-nav','#settings-tab-launcher','[href="#launcher-settings-runtime"]']);
});
