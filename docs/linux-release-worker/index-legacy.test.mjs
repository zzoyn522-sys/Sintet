import test from 'node:test';
import assert from 'node:assert/strict';
import { createHash, createPublicKey, verify } from 'node:crypto';
import worker from './index.mjs';

const oldUA = 'Sintet-Updater/2.0.1.52';
const archiveKey = '.releases/public-beta/rollback-2.0.1.52.json';
const assetKey = 'launcher/stable/Sintet-2.0.1.52.exe';
const legacyManifest = Buffer.from('ewogICJwYXlsb2FkIjogImV5SjJaWEp6YVc5dUlqb2lNaTR3TGpFdU5USWlMQ0prYVhOd2JHRjVWbVZ5YzJsdmJpSTZJakV1TVM0eU5pSXNJbUpsZEdFaU9uUnlkV1VzSW5WeWJDSTZJbWgwZEhCek9pOHZjMmx1ZEdWMExYVndaR0YwWlhNdWVucHZlVzQxTWpJdWQyOXlhMlZ5Y3k1a1pYWXZjM1JoWW14bEwxTnBiblJsZEMweUxqQXVNUzQxTWk1bGVHVWlMQ0p6YUdFeU5UWWlPaUkyWlRNeU5UWmhaR1kzT0RSaE5qazBOelJtTXpreVkyTTFOVEJrTkdVeU1tSTRNekV4T0dJek9URTFOMk16TkRRMk5EVmpNREJqTkRVeVpEWmpZMkl6SWl3aWMybDZaU0k2TXprME5UQXhNVElzSW5KbGJHVmhjMlZrUVhRaU9pSXlNREkyTFRFeUxUSXhWREl3T2pReE9qVTBXaUo5IiwKICAic2lnbmF0dXJlIjogInB5RVNGVVlqWWxJdDdkSEJySkhYRHNzdWVuR2p3SkdCZ2VkcW9zWEUyMnN2STFZUzl1amk4a2lwbm13K1Z0U2xxdGNoOHJYZ3ExV1dXTFA4YlNUSEFRPT0iCn0K', 'base64');

const create = () => {
  const reads = [];
  const values = new Map([
    ['launcher/stable/latest.json', 'stable'],
    ['launcher/stable/official.json', 'official'],
    ['launcher/beta/latest.json', 'beta-head'],
    ['launcher/stable/Sintet-2.0.1.50.exe', 'example binary'],
    ['launcher/test/folk/Sintet-Folk-Update.exe', 'folk'],
    [archiveKey, legacyManifest],
  ]);
  const assets = new Map([[assetKey, 39450112]]);
  const fetch = (path, method = 'GET', ua) => worker.fetch(new Request('https://localhost' + path, {
    method, headers: ua ? { 'User-Agent': ua } : {},
  }), {
    RELEASES: {
      get(key) {
        reads.push(['get', key]);
        const value = values.get(key);
        if (value instanceof Error) throw value;
        if (value === undefined) return null;
        const bytes = new TextEncoder().encode(String(value));
        return { body: bytes, httpEtag: '"fixture-etag"', arrayBuffer: async () => bytes.buffer, size: bytes.length };
      },
      head(key) {
        reads.push(['head', key]);
        const size = assets.get(key);
        if (size instanceof Error) throw size;
        return size === undefined ? null : { size };
      },
    },
  });
  return { values, assets, reads, fetch };
};

const nonCaching = reply => {
  assert.equal(reply.headers.get('Vary'), 'User-Agent');
  assert.equal(reply.headers.get('Cache-Control'), 'no-store');
  assert.equal(reply.headers.get('Access-Control-Allow-Origin'), '*');
};

test('rollback fixture is the original public signed Beta and identifies exact immutable asset', () => {
  const envelope = JSON.parse(legacyManifest), payload = Buffer.from(envelope.payload, 'base64');
  const pub = createPublicKey({ format:'der', type:'spki', key: Buffer.from(
    '302a300506032b65700321006465d83b4eece79f1bae8ef11c302271f9c79683c4b3cf38f5a2e5c8fa5ae99f', 'hex') });
  assert.equal(verify(null, payload, pub, Buffer.from(envelope.signature, 'base64')), true);
  assert.equal(createHash('sha256').update(legacyManifest).digest('hex'),
    'e4ed1900bbbc56494c151f7dd7bfa22d74bc641a471cc97316daaa79c80df877');
  assert.deepEqual(JSON.parse(payload), {
    version:'2.0.1.52', displayVersion:'1.1.26', beta:true,
    url:'https://sintet-updates.zzoyn522.workers.dev/stable/Sintet-2.0.1.52.exe',
    sha256:'6e3256adf784a69474f392cc550d4e22b83118b39157c344645c00c452d6ccb3',
    size:39450112, releasedAt:JSON.parse(payload).releasedAt,
  });
});

test('only exact legacy updater sees archive at beta latest; ordinary requests always see head', async () => {
  const { fetch, reads } = create();
  for (const ua of [undefined, 'Sintet Launcher', oldUA + ' extra', oldUA + '0', oldUA.toLowerCase(),
    'Sintet-Updater/2.0.1.54', oldUA + ', Other']) {
    const reply = await fetch('/beta/latest.json', 'GET', ua);
    assert.equal(reply.status, 200);
    assert.equal(await reply.text(), 'beta-head');
    nonCaching(reply);
    assert.equal(reply.headers.get('ETag'), '"fixture-etag"');
  }
  assert.ok(reads.every(([, key]) => key === 'launcher/beta/latest.json'));
  const legacy = await fetch('/beta/latest.json', 'GET', oldUA);
  const rollback = await fetch('/beta/rollback.json');
  for (const reply of [legacy, rollback]) {
    assert.equal(reply.status, 200);
    assert.deepEqual(Buffer.from(await reply.arrayBuffer()), legacyManifest);
    assert.equal(reply.headers.get('Content-Type'), 'application/json; charset=utf-8');
    nonCaching(reply);
  }
  for (const [path, ua] of [['/beta/latest.json', oldUA], ['/beta/rollback.json', undefined],
    ['/beta/latest.json', undefined]]) {
    const reply = await fetch(path, 'HEAD', ua);
    assert.equal(reply.status, 200);
    assert.equal(await reply.text(), '');
    nonCaching(reply);
  }
});

test('rollback revocation, corruption or missing asset fails closed for both endpoints with ordinary head intact', async () => {
  for (const change of [
    state => state.values.delete(archiveKey),
    state => state.values.set(archiveKey, 'truncated'),
    state => state.values.set(archiveKey, legacyManifest.toString().replace('A','B')),
    state => state.assets.delete(assetKey),
    state => state.assets.set(assetKey, 39450111),
    state => state.assets.set(assetKey, new Error('transient')),
    state => state.values.set(archiveKey, new Error('transient')),
  ]) {
    const state = create();
    change(state);
    for (const [path, ua] of [['/beta/latest.json', oldUA], ['/beta/rollback.json', undefined]]) {
      const reply = await state.fetch(path, 'GET', ua);
      assert.equal(reply.status, 404);
      nonCaching(reply);
      assert.deepEqual(await reply.json(), { error: 'No beta release published' });
    }
    assert.equal(await (await state.fetch('/beta/latest.json')).text(), 'beta-head');
  }
});

test('no stored/cache fallback upon revocation or between consecutive user agents', async () => {
  const state = create();
  assert.deepEqual(Buffer.from(await (await state.fetch('/beta/latest.json','GET',oldUA)).arrayBuffer()), legacyManifest);
  assert.equal(await (await state.fetch('/beta/latest.json')).text(), 'beta-head');
  state.values.delete(archiveKey);
  assert.equal((await state.fetch('/beta/latest.json','GET',oldUA)).status, 404);
  assert.equal((await state.fetch('/beta/rollback.json')).status, 404);
  assert.equal(await (await state.fetch('/beta/latest.json','GET','Sintet-Updater/2.0.1.53')).text(), 'beta-head');
});

test('public routes and methods do not expose or write other paths; stable and TEST unchanged', async () => {
  const { values, fetch, reads } = create();
  for (const path of ['/beta/latest.json','/beta/rollback.json']) {
    for (const method of ['POST', 'DELETE', 'PUT', 'PATCH', 'OPTIONS']) {
      const reply = await fetch(path, method, oldUA);
      assert.equal(reply.status, method === 'OPTIONS' ? 200 : 405);
      nonCaching(reply);
    }
  }
  for (const path of ['/beta/official.json', '/beta/Sintet-2.0.1.52.exe', '/beta/latest.json/',
    '/beta/rollback.json/', '/stable/anything.json', '/.releases/testers/latest.json', '/' + archiveKey,
    '/beta/%72ollback.json']) assert.equal((await fetch(path, 'GET',oldUA)).status, 404);
  assert.deepEqual(reads, []);
  for (const [path, text, lookup] of [['/stable/latest.json','stable','launcher/stable/latest.json'],
       ['/stable/official.json','official','launcher/stable/official.json'],
       ['/test/folk/Sintet-Folk-Update.exe','folk','launcher/test/folk/Sintet-Folk-Update.exe'],
       ['/stable/Sintet-2.0.1.50.exe','example binary','launcher/stable/Sintet-2.0.1.50.exe']]) {
    const reply = await fetch(path, 'GET', oldUA);
    assert.equal(await reply.text(), text);
    assert.equal(reply.headers.get('Vary'), null);
    assert.deepEqual(reads.at(-1), ['get', lookup]);
  }
  values.delete('launcher/beta/latest.json');
  const missing = await fetch('/beta/latest.json');
  assert.equal(missing.status,404);
  assert.deepEqual(await missing.json(), { error: 'No beta release published' });
  nonCaching(missing);
});
