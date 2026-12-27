#!/usr/bin/env node

import assert from 'node:assert/strict';
import test from 'node:test';
import worker, { resetRateLimiterForTests, parsePositiveInt } from './worker.js';

function makeEnvelope(purpose = 2, payloadLen = 40) {
  const bytes = new Uint8Array(6 + 12 + payloadLen);
  bytes.set([0x53, 0x50, 0x31, 0x45, 0x01, purpose], 0);
  bytes.fill(0xab, 6, 18);
  bytes.fill(0xcd, 18);
  return bytes;
}

function createR2Mock() {
  const objects = new Map();
  return {
    async put(key, value, opts = {}) {
      const data = value instanceof Uint8Array ? new Uint8Array(value) : new Uint8Array(value);
      objects.set(key, {
        data,
        customMetadata: { ...(opts.customMetadata || {}) },
        httpMetadata: { ...(opts.httpMetadata || {}) },
      });
    },
    async head(key) {
      const item = objects.get(key);
      if (!item) return null;
      return { customMetadata: item.customMetadata, httpMetadata: item.httpMetadata };
    },
    async get(key) {
      const item = objects.get(key);
      if (!item) return null;
      return {
        customMetadata: item.customMetadata,
        httpMetadata: item.httpMetadata,
        async arrayBuffer() {
          return item.data.slice().buffer;
        },
      };
    },
    async delete(key) {
      objects.delete(key);
    },
    _objects: objects,
  };
}

function createKVMock() {
  const entries = new Map();
  return {
    async put(key, value, opts = {}) {
      const data = value instanceof Uint8Array ? new Uint8Array(value) : new Uint8Array(value);
      entries.set(key, {
        data,
        expirationTtl: opts.expirationTtl,
        metadata: opts.metadata ? { ...opts.metadata } : null,
      });
    },
    async getWithMetadata(key) {
      const item = entries.get(key);
      if (!item) return { value: null, metadata: null };
      return { value: item.data.slice().buffer, metadata: item.metadata };
    },
    async delete(key) {
      entries.delete(key);
    },
    _entries: entries,
  };
}

async function runBackendContractSuite(name, makeEnv, expireEntry) {
  test(`${name}: health, CORS preflight, and security headers`, async () => {
    resetRateLimiterForTests();
    const env = makeEnv();

    const optResp = await worker.fetch(new Request('https://paste.test/v1/pastes', { method: 'OPTIONS' }), env);
    assert.equal(optResp.status, 204);
    assert.equal(optResp.headers.get('Access-Control-Allow-Origin'), '*');
    assert.match(optResp.headers.get('Access-Control-Allow-Methods'), /DELETE/);
    assert.equal(optResp.headers.get('X-Content-Type-Options'), 'nosniff');
    assert.equal(optResp.headers.get('Cache-Control'), 'no-store');
    assert.equal(optResp.headers.get('X-Robots-Tag'), 'noindex, nofollow');
    assert.equal(optResp.headers.get('Referrer-Policy'), 'no-referrer');
    assert.equal(optResp.headers.get('Content-Security-Policy'), "default-src 'none'; sandbox");

    const healthResp = await worker.fetch(new Request('https://paste.test/v1/health'), env);
    assert.equal(healthResp.status, 200);
    assert.equal(healthResp.headers.get('Referrer-Policy'), 'no-referrer');
    assert.equal(healthResp.headers.get('Content-Security-Policy'), "default-src 'none'; sandbox");
    const health = await healthResp.json();
    assert.equal(health.ok, true);
    assert.equal(health.format, 'SP1E');
    assert.equal(health.version, 1);
    assert.equal(health.maxBytes, 1024 * 1024);
    assert.equal(health.ttlSeconds, 3600);
  });

  test(`${name}: upload, download, delete 0x02 allowed, delete 0x01 forbidden, TTL expiry 404`, async () => {
    resetRateLimiterForTests();
    const env = makeEnv();

    // Purpose 0x02 (editor-apply) happy path + delete.
    const applyBlob = makeEnvelope(2, 64);
    const postApply = await worker.fetch(
      new Request('https://paste.test/v1/pastes', {
        method: 'POST',
        headers: { 'Content-Type': 'application/octet-stream', 'CF-Connecting-IP': '192.0.2.1' },
        body: applyBlob,
      }),
      env,
    );
    assert.equal(postApply.status, 201);
    assert.equal(postApply.headers.get('Cache-Control'), 'no-store');
    const created = await postApply.json();
    assert.match(created.id, /^[A-Za-z0-9_-]{12,}$/);
    assert.equal(created.ttlSeconds, 3600);
    assert.equal(created.bytes, applyBlob.byteLength);

    const getResp = await worker.fetch(
      new Request(`https://paste.test/v1/pastes/${created.id}`, {
        headers: { 'CF-Connecting-IP': '192.0.2.2' },
      }),
      env,
    );
    assert.equal(getResp.status, 200);
    assert.equal(getResp.headers.get('Content-Type'), 'application/octet-stream');
    assert.equal(getResp.headers.get('X-Content-Type-Options'), 'nosniff');
    assert.equal(getResp.headers.get('Cache-Control'), 'no-store');
    assert.equal(getResp.headers.get('X-Robots-Tag'), 'noindex, nofollow');
    assert.equal(getResp.headers.get('Referrer-Policy'), 'no-referrer');
    assert.equal(getResp.headers.get('Content-Security-Policy'), "default-src 'none'; sandbox");
    assert.deepEqual(new Uint8Array(await getResp.arrayBuffer()), applyBlob);

    const delOk = await worker.fetch(
      new Request(`https://paste.test/v1/pastes/${created.id}`, {
        method: 'DELETE',
        headers: { 'CF-Connecting-IP': '192.0.2.1' },
      }),
      env,
    );
    assert.equal(delOk.status, 204);

    const getGone = await worker.fetch(
      new Request(`https://paste.test/v1/pastes/${created.id}`),
      env,
    );
    assert.equal(getGone.status, 404);

    // Purpose 0x01 (editor-session) cannot be deleted.
    const sessBlob = makeEnvelope(1, 32);
    const postSess = await worker.fetch(
      new Request('https://paste.test/v1/pastes', {
        method: 'POST',
        body: sessBlob,
      }),
      env,
    );
    assert.equal(postSess.status, 201);
    const sess = await postSess.json();

    const delForbidden = await worker.fetch(
      new Request(`https://paste.test/v1/pastes/${sess.id}`, { method: 'DELETE' }),
      env,
    );
    assert.equal(delForbidden.status, 403);

    const getStillThere = await worker.fetch(
      new Request(`https://paste.test/v1/pastes/${sess.id}`),
      env,
    );
    assert.equal(getStillThere.status, 200);

    // Expired TTL returns 404.
    expireEntry(env, `paste/${sess.id}`);
    const getExpired = await worker.fetch(
      new Request(`https://paste.test/v1/pastes/${sess.id}`),
      env,
    );
    assert.equal(getExpired.status, 404);
  });

  test(`${name}: rejects bad magic, version, purpose, truncated, oversized, and rate-limited requests`, async () => {
    resetRateLimiterForTests();
    const env = makeEnv({ RATE_LIMIT_WRITES_PER_MIN: '3' });

    const badMagic = makeEnvelope(2, 40);
    badMagic[0] = 0x58;
    const badVer = makeEnvelope(2, 40);
    badVer[4] = 0x02;
    const badPurpose = makeEnvelope(9, 40);
    const tooShort = new Uint8Array(20);
    const tooBig = makeEnvelope(2, 1024 * 1024);

    // Use distinct IPs so validation tests do not hit the 3/min write limit.
    const r1 = await worker.fetch(new Request('https://paste.test/v1/pastes', { method: 'POST', headers: { 'CF-Connecting-IP': '10.0.0.1' }, body: badMagic }), env);
    assert.equal(r1.status, 400);
    const r2 = await worker.fetch(new Request('https://paste.test/v1/pastes', { method: 'POST', headers: { 'CF-Connecting-IP': '10.0.0.2' }, body: badVer }), env);
    assert.equal(r2.status, 400);
    const r3 = await worker.fetch(new Request('https://paste.test/v1/pastes', { method: 'POST', headers: { 'CF-Connecting-IP': '10.0.0.3' }, body: badPurpose }), env);
    assert.equal(r3.status, 400);
    const r4 = await worker.fetch(new Request('https://paste.test/v1/pastes', { method: 'POST', headers: { 'CF-Connecting-IP': '10.0.0.4' }, body: tooShort }), env);
    assert.equal(r4.status, 400);
    const r5 = await worker.fetch(new Request('https://paste.test/v1/pastes', { method: 'POST', headers: { 'CF-Connecting-IP': '10.0.0.5' }, body: tooBig }), env);
    assert.equal(r5.status, 413);

    // Rate limit enforcement (3 allowed, 4th returns 429).
    const okBlob = makeEnvelope(2, 40);
    for (let i = 0; i < 3; i++) {
      const ok = await worker.fetch(
        new Request('https://paste.test/v1/pastes', { method: 'POST', headers: { 'CF-Connecting-IP': '198.51.100.7' }, body: okBlob }),
        env,
      );
      assert.equal(ok.status, 201);
    }
    const limited = await worker.fetch(
      new Request('https://paste.test/v1/pastes', { method: 'POST', headers: { 'CF-Connecting-IP': '198.51.100.7' }, body: okBlob }),
      env,
    );
    assert.equal(limited.status, 429);
  });
}

runBackendContractSuite(
  'R2 backend',
  (extra = {}) => ({ PASTE_R2: createR2Mock(), TTL_SECONDS: '3600', ...extra }),
  (env, key) => {
    const obj = env.PASTE_R2._objects.get(key);
    obj.customMetadata.expiresAt = String(Date.now() - 1000);
  },
);

runBackendContractSuite(
  'KV backend',
  (extra = {}) => ({ PASTE_KV: createKVMock(), TTL_SECONDS: '3600', ...extra }),
  (env, key) => {
    const obj = env.PASTE_KV._entries.get(key);
    obj.metadata.expiresAt = Date.now() - 1000;
  },
);

test('R2 and KV fail closed on missing or corrupt expiresAt for GET and DELETE', async () => {
  resetRateLimiterForTests();
  const r2 = createR2Mock();
  const kv = createKVMock();
  const id = 'Ab3xK9mQ2pLw';
  const blob = makeEnvelope(2, 40);

  for (const bad of [undefined, '', 'not-a-number', '0', '-100']) {
    await r2.put(`paste/${id}`, blob, { customMetadata: { purpose: '2', expiresAt: bad } });
    const g = await worker.fetch(new Request(`https://paste.test/v1/pastes/${id}`), { PASTE_R2: r2 });
    assert.equal(g.status, 404, `R2 GET should 404 for expiresAt=${String(bad)}`);
    await r2.put(`paste/${id}`, blob, { customMetadata: { purpose: '2', expiresAt: bad } });
    const d = await worker.fetch(new Request(`https://paste.test/v1/pastes/${id}`, { method: 'DELETE' }), { PASTE_R2: r2 });
    assert.equal(d.status, 404, `R2 DELETE should 404 for expiresAt=${String(bad)}`);

    await kv.put(`paste/${id}`, blob, { metadata: { purpose: 2, expiresAt: bad } });
    const kg = await worker.fetch(new Request(`https://paste.test/v1/pastes/${id}`), { PASTE_KV: kv });
    assert.equal(kg.status, 404, `KV GET should 404 for expiresAt=${String(bad)}`);
    await kv.put(`paste/${id}`, blob, { metadata: { purpose: 2, expiresAt: bad } });
    const kd = await worker.fetch(new Request(`https://paste.test/v1/pastes/${id}`, { method: 'DELETE' }), { PASTE_KV: kv });
    assert.equal(kd.status, 404, `KV DELETE should 404 for expiresAt=${String(bad)}`);
  }
});

test('GET rejects stored objects larger than MAX_BYTES', async () => {
  resetRateLimiterForTests();
  const r2 = createR2Mock();
  const kv = createKVMock();
  const id = 'Oversized123';
  const huge = new Uint8Array(1024 * 1024 + 16);
  const future = Date.now() + 60_000;

  await r2.put(`paste/${id}`, huge, { customMetadata: { purpose: '2', expiresAt: String(future) } });
  const gr = await worker.fetch(new Request(`https://paste.test/v1/pastes/${id}`), { PASTE_R2: r2 });
  assert.equal(gr.status, 500);

  await kv.put(`paste/${id}`, huge, { metadata: { purpose: 2, expiresAt: future } });
  const gk = await worker.fetch(new Request(`https://paste.test/v1/pastes/${id}`), { PASTE_KV: kv });
  assert.equal(gk.status, 500);
});

test('handleCreate rejects invalid 6-byte prefix early during streaming without pulling full body', async () => {
  resetRateLimiterForTests();
  let pulls = 0;
  let cancelled = false;
  const stream = new ReadableStream({
    pull(controller) {
      pulls++;
      if (pulls === 1) {
        controller.enqueue(new Uint8Array([0x00, 0x00, 0x00, 0x00, 0x01, 0x02, 0xaa, 0xbb]));
      } else {
        controller.enqueue(new Uint8Array(64 * 1024));
      }
      if (pulls >= 20) controller.close();
    },
    cancel() {
      cancelled = true;
    },
  });
  const req = new Request('https://paste.test/v1/pastes', {
    method: 'POST',
    headers: { 'CF-Connecting-IP': '198.51.100.42' },
    body: stream,
    duplex: 'half',
  });
  const resp = await worker.fetch(req, { PASTE_R2: createR2Mock() });
  assert.equal(resp.status, 400);
  const err = await resp.json();
  assert.equal(err.error, 'invalid_magic');
  assert.equal(cancelled, true);
  assert.ok(pulls <= 2, `expected early stream cancel, got ${pulls} pulls`);
});

test('IPv6 /64 normalization and XFF rightmost hop enforce rate limits properly', async () => {
  resetRateLimiterForTests();
  const env = { PASTE_R2: createR2Mock(), RATE_LIMIT_WRITES_PER_MIN: '2' };
  const blob = makeEnvelope(2, 40);

  // Different host IDs within the same /64 share a rate-limit bucket.
  const r1 = await worker.fetch(
    new Request('https://paste.test/v1/pastes', { method: 'POST', headers: { 'CF-Connecting-IP': '2001:db8:abcd:0001::1' }, body: blob }),
    env,
  );
  const r2 = await worker.fetch(
    new Request('https://paste.test/v1/pastes', { method: 'POST', headers: { 'CF-Connecting-IP': '2001:db8:abcd:1::9999' }, body: blob }),
    env,
  );
  const r3 = await worker.fetch(
    new Request('https://paste.test/v1/pastes', { method: 'POST', headers: { 'CF-Connecting-IP': '2001:0db8:abcd:0001:aaaa:bbbb:cccc:dddd' }, body: blob }),
    env,
  );
  assert.equal(r1.status, 201);
  assert.equal(r2.status, 201);
  assert.equal(r3.status, 429);

  // A different /64 is unaffected.
  const r4 = await worker.fetch(
    new Request('https://paste.test/v1/pastes', { method: 'POST', headers: { 'CF-Connecting-IP': '2001:db8:abcd:2::1' }, body: blob }),
    env,
  );
  assert.equal(r4.status, 201);

  // XFF uses rightmost hop, ignoring spoofed leftmost IPs.
  const x1 = await worker.fetch(
    new Request('https://paste.test/v1/pastes', { method: 'POST', headers: { 'X-Forwarded-For': '1.1.1.1, 203.0.113.5' }, body: blob }),
    env,
  );
  const x2 = await worker.fetch(
    new Request('https://paste.test/v1/pastes', { method: 'POST', headers: { 'X-Forwarded-For': '2.2.2.2, 203.0.113.5' }, body: blob }),
    env,
  );
  const x3 = await worker.fetch(
    new Request('https://paste.test/v1/pastes', { method: 'POST', headers: { 'X-Forwarded-For': '3.3.3.3, 203.0.113.5' }, body: blob }),
    env,
  );
  assert.equal(x1.status, 201);
  assert.equal(x2.status, 201);
  assert.equal(x3.status, 429);
});

test('parsePositiveInt rejects negative, zero, float, NaN, and Infinity', () => {
  assert.equal(parsePositiveInt('10', 60), 10);
  assert.equal(parsePositiveInt('-5', 60), 60);
  assert.equal(parsePositiveInt('0', 60), 60);
  assert.equal(parsePositiveInt('1.5', 60), 60);
  assert.equal(parsePositiveInt('NaN', 60), 60);
  assert.equal(parsePositiveInt('Infinity', 60), 60);
  assert.equal(parsePositiveInt('', 60), 60);
  assert.equal(parsePositiveInt(undefined, 60), 60);
});

test('top-level fetch error returns JSON 500 with security headers', async () => {
  resetRateLimiterForTests();
  const brokenR2 = {
    async put() { throw new Error('storage down'); },
    async get() { throw new Error('storage down'); },
    async head() { throw new Error('storage down'); },
    async delete() { throw new Error('storage down'); },
  };
  const resp = await worker.fetch(
    new Request('https://paste.test/v1/pastes/Ab3xK9mQ2pLw'),
    { PASTE_R2: brokenR2 },
  );
  assert.equal(resp.status, 500);
  assert.equal(resp.headers.get('Referrer-Policy'), 'no-referrer');
  assert.equal(resp.headers.get('Content-Security-Policy'), "default-src 'none'; sandbox");
  assert.equal(resp.headers.get('X-Content-Type-Options'), 'nosniff');
  const body = await resp.json();
  assert.equal(body.error, 'internal_error');
});

test('handleCreate returns 400 read_error when request body stream errors', async () => {
  resetRateLimiterForTests();
  const errStream = new ReadableStream({
    pull() {
      throw new Error('client reset stream');
    },
  });
  const req = new Request('https://paste.test/v1/pastes', {
    method: 'POST',
    headers: { 'CF-Connecting-IP': '198.51.100.99' },
    body: errStream,
    duplex: 'half',
  });
  const resp = await worker.fetch(req, { PASTE_R2: createR2Mock() });
  assert.equal(resp.status, 400);
  assert.equal(resp.headers.get('Referrer-Policy'), 'no-referrer');
  assert.equal(resp.headers.get('Content-Security-Policy'), "default-src 'none'; sandbox");
  assert.equal(resp.headers.get('X-Content-Type-Options'), 'nosniff');
  const body = await resp.json();
  assert.equal(body.error, 'read_error');
});
