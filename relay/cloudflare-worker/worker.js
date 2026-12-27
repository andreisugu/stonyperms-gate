/**
 * StonyPerms SP1E Zero-Knowledge Ephemeral Paste Relay (Cloudflare Worker)
 *
 * Supports both R2 (recommended free-tier scalable backend, env.PASTE_R2)
 * and KV (env.PASTE_KV). Never stores or inspects encryption keys; keys live
 * strictly inside browser URL #fragments and /sp applyedits p1_ codes.
 */

const MIN_BYTES = 35;
const MAX_BYTES = 1024 * 1024; // 1 MiB
const DEFAULT_TTL_SECONDS = 3600; // 1 hour
const SERVICE_NAME = 'stonyperms-paste-relay';
const PASTE_ID_RE = /^[A-Za-z0-9_-]{8,32}$/;

const RATE_WINDOW_MS = 60_000;
const RATE_MAX_WRITES = 60;
const RATE_MAX_READS = 240;
const RATE_MAX_KEYS = 4096;

// Per-isolate best-effort sliding-window limiter. Fails closed when saturated
// with active buckets so active abusers cannot evict their own counters.
// Pair with a Cloudflare WAF rate-limiting rule for strict edge-wide,
// cross-PoP enforcement (see relay/README.md).
const rateBuckets = new Map();

function resetRateLimiterForTests() {
  rateBuckets.clear();
}

function parsePositiveInt(raw, fallback) {
  if (raw === undefined || raw === null || raw === '') return fallback;
  const s = String(raw).trim();
  if (!/^\d+$/.test(s)) return fallback;
  const n = Number(s);
  return Number.isInteger(n) && n > 0 ? n : fallback;
}

function getTtlSeconds(env) {
  const raw = Number(env?.TTL_SECONDS);
  if (Number.isFinite(raw) && raw >= 60 && raw <= 86400) {
    return Math.floor(raw);
  }
  return DEFAULT_TTL_SECONDS;
}

function securityHeaders(extra = {}) {
  return {
    'X-Content-Type-Options': 'nosniff',
    'Cache-Control': 'no-store',
    'X-Robots-Tag': 'noindex, nofollow',
    'Referrer-Policy': 'no-referrer',
    'Content-Security-Policy': "default-src 'none'; sandbox",
    'Access-Control-Allow-Origin': '*',
    ...extra,
  };
}

function corsPreflightResponse() {
  return new Response(null, {
    status: 204,
    headers: securityHeaders({
      'Access-Control-Allow-Methods': 'GET, POST, DELETE, OPTIONS',
      'Access-Control-Allow-Headers': 'Content-Type, Accept',
      'Access-Control-Max-Age': '86400',
    }),
  });
}

function jsonResponse(body, status = 200, extraHeaders = {}) {
  return new Response(JSON.stringify(body), {
    status,
    headers: securityHeaders({
      'Content-Type': 'application/json; charset=utf-8',
      ...extraHeaders,
    }),
  });
}

function errorResponse(code, message, status, extraHeaders = {}) {
  return jsonResponse({ error: code, message }, status, extraHeaders);
}

const MAX_IP_HEADER_LEN = 64;

function parseIPv4(s) {
  const parts = s.split('.');
  if (parts.length !== 4) return null;
  const octets = [];
  for (const p of parts) {
    if (!/^(?:0|[1-9]\d{0,2})$/.test(p)) return null;
    const n = Number(p);
    if (n < 0 || n > 255) return null;
    octets.push(n);
  }
  return octets.join('.');
}

function normalizeIPv6(s) {
  if (!s.includes(':')) return null;
  if (s.includes('%')) return null;
  const dblIdx = s.indexOf('::');
  if (dblIdx !== -1 && s.indexOf('::', dblIdx + 2) !== -1) return null;

  const parseSide = (side) => {
    if (!side) return [];
    const tokens = side.split(':');
    const out = [];
    for (let i = 0; i < tokens.length; i++) {
      const tok = tokens[i];
      if (tok.includes('.')) {
        if (i !== tokens.length - 1) return null;
        const v4 = parseIPv4(tok);
        if (!v4) return null;
        const o = v4.split('.').map(Number);
        out.push((o[0] << 8) | o[1], (o[2] << 8) | o[3]);
      } else {
        if (!/^[0-9a-fA-F]{1,4}$/.test(tok)) return null;
        out.push(parseInt(tok, 16));
      }
    }
    return out;
  };

  let groups;
  if (dblIdx !== -1) {
    const left = parseSide(s.slice(0, dblIdx));
    const right = parseSide(s.slice(dblIdx + 2));
    if (!left || !right || left.length + right.length >= 8) return null;
    groups = [...left, ...new Array(8 - left.length - right.length).fill(0), ...right];
  } else {
    groups = parseSide(s);
    if (!groups || groups.length !== 8) return null;
  }

  // Normalize IPv4-mapped IPv6 (::ffff:a.b.c.d) to canonical IPv4.
  if (
    groups[0] === 0 && groups[1] === 0 && groups[2] === 0 &&
    groups[3] === 0 && groups[4] === 0 && groups[5] === 0xffff
  ) {
    return `${(groups[6] >> 8) & 0xff}.${groups[6] & 0xff}.${(groups[7] >> 8) & 0xff}.${groups[7] & 0xff}`;
  }
  return `${groups[0].toString(16)}:${groups[1].toString(16)}:${groups[2].toString(16)}:${groups[3].toString(16)}::/64`;
}

function normalizeClientIpToken(raw) {
  if (typeof raw !== 'string') return '';
  const trimmed = raw.trim();
  if (!trimmed || trimmed.length > MAX_IP_HEADER_LEN) return '';
  const v4 = parseIPv4(trimmed);
  if (v4) return v4;
  const v6 = normalizeIPv6(trimmed);
  if (v6) return v6;
  return '';
}

function clientIp(request) {
  const cf = normalizeClientIpToken(request.headers.get('CF-Connecting-IP'));
  if (cf) return cf;
  const xff = request.headers.get('X-Forwarded-For');
  if (xff) {
    const hops = xff.split(',');
    const rightmost = hops[hops.length - 1];
    const norm = normalizeClientIpToken(rightmost);
    if (norm) return norm;
  }
  return 'unknown';
}

function allowRequest(ip, kind, nowMs, env) {
  const max = kind === 'read'
    ? parsePositiveInt(env?.RATE_LIMIT_READS_PER_MIN, RATE_MAX_READS)
    : parsePositiveInt(env?.RATE_LIMIT_WRITES_PER_MIN, RATE_MAX_WRITES);
  const cutoff = nowMs - RATE_WINDOW_MS;
  const key = `${kind}:${ip}`;
  let bucket = rateBuckets.get(key);
  if (!bucket) {
    if (rateBuckets.size >= RATE_MAX_KEYS) {
      // Sweep expired entries first before checking capacity.
      for (const [k, v] of rateBuckets) {
        if (v.length === 0 || v[v.length - 1] <= cutoff) {
          rateBuckets.delete(k);
        }
      }
      // Never evict active buckets to grant unlimited writes: fail closed.
      if (rateBuckets.size >= RATE_MAX_KEYS) {
        return false;
      }
    }
    bucket = [];
    rateBuckets.set(key, bucket);
  }
  while (bucket.length > 0 && bucket[0] <= cutoff) {
    bucket.shift();
  }
  if (bucket.length >= max) {
    return false;
  }
  bucket.push(nowMs);
  return true;
}

function generatePasteId() {
  const bytes = new Uint8Array(9); // 9 bytes -> 12 base64url chars (72 bits entropy)
  crypto.getRandomValues(bytes);
  let bin = '';
  for (let i = 0; i < bytes.length; i++) bin += String.fromCharCode(bytes[i]);
  return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/g, '');
}

function validateSp1ePrefix(bytes) {
  if (bytes[0] !== 0x53 || bytes[1] !== 0x50 || bytes[2] !== 0x31 || bytes[3] !== 0x45) {
    return { ok: false, status: 400, code: 'invalid_magic', message: 'Magic header must be SP1E' };
  }
  if (bytes[4] !== 0x01) {
    return { ok: false, status: 400, code: 'unsupported_version', message: 'Version byte must be 0x01' };
  }
  const purpose = bytes[5];
  if (purpose < 1 || purpose > 4) {
    return { ok: false, status: 400, code: 'invalid_purpose', message: 'Purpose byte must be 0x01..0x04' };
  }
  return { ok: true, purpose };
}

function validateSp1eHeader(bytes) {
  if (bytes.byteLength < MIN_BYTES) {
    return { ok: false, status: 400, code: 'invalid_envelope', message: `SP1E envelope too short (min ${MIN_BYTES} bytes)` };
  }
  if (bytes.byteLength > MAX_BYTES) {
    return { ok: false, status: 413, code: 'payload_too_large', message: `SP1E envelope exceeds ${MAX_BYTES} bytes` };
  }
  return validateSp1ePrefix(bytes);
}

function parseExpiresAtMs(raw) {
  if (raw === undefined || raw === null || raw === '') return NaN;
  return Number(raw);
}

function isExpiredOrInvalid(rawExpiresAt, nowMs) {
  const expiresAtMs = parseExpiresAtMs(rawExpiresAt);
  return !Number.isFinite(expiresAtMs) || expiresAtMs <= 0 || nowMs >= expiresAtMs;
}

async function readBodyCapped(request, maxBytes, prefixValidator = null) {
  const clHeader = request.headers.get('Content-Length');
  if (clHeader !== null && clHeader.trim() !== '') {
    const cl = Number(clHeader);
    if (Number.isFinite(cl) && cl > maxBytes) {
      return { tooLarge: true };
    }
  }
  if (!request.body) {
    return { bytes: new Uint8Array(0) };
  }
  const reader = request.body.getReader();
  const chunks = [];
  let total = 0;
  let prefixChecked = false;
  for (;;) {
    let chunk;
    try {
      chunk = await reader.read();
    } catch {
      reader.cancel().catch(() => {});
      return { readError: true };
    }
    const { done, value } = chunk;
    if (done) break;
    if (!value || value.byteLength === 0) continue;
    total += value.byteLength;
    if (total > maxBytes) {
      reader.cancel().catch(() => {});
      return { tooLarge: true };
    }
    chunks.push(value);
    if (prefixValidator && !prefixChecked && total >= 6) {
      const hdr = new Uint8Array(6);
      let hOff = 0;
      for (const c of chunks) {
        const take = Math.min(c.byteLength, 6 - hOff);
        hdr.set(c.subarray(0, take), hOff);
        hOff += take;
        if (hOff >= 6) break;
      }
      const check = prefixValidator(hdr);
      if (!check.ok) {
        reader.cancel().catch(() => {});
        return { invalid: check };
      }
      prefixChecked = true;
    }
  }
  const out = new Uint8Array(total);
  let offset = 0;
  for (const c of chunks) {
    out.set(c, offset);
    offset += c.byteLength;
  }
  return { bytes: out };
}

function selectBackend(env) {
  if (env?.PASTE_R2) return { type: 'r2', store: env.PASTE_R2 };
  if (env?.PASTE_KV) return { type: 'kv', store: env.PASTE_KV };
  return null;
}

async function handleCreate(request, env, backend, nowMs) {
  const ip = clientIp(request);
  if (!allowRequest(ip, 'write', nowMs, env)) {
    return errorResponse('rate_limited', 'Too many requests', 429, { 'Retry-After': '60' });
  }
  const body = await readBodyCapped(request, MAX_BYTES, validateSp1ePrefix);
  if (body.readError) {
    return errorResponse('read_error', 'Failed to read request body', 400);
  }
  if (body.tooLarge) {
    return errorResponse('payload_too_large', `SP1E envelope exceeds ${MAX_BYTES} bytes`, 413);
  }
  if (body.invalid) {
    return errorResponse(body.invalid.code, body.invalid.message, body.invalid.status);
  }
  const check = validateSp1eHeader(body.bytes);
  if (!check.ok) {
    return errorResponse(check.code, check.message, check.status);
  }

  const ttlSeconds = getTtlSeconds(env);
  const expiresAtMs = nowMs + ttlSeconds * 1000;
  const id = generatePasteId();
  const storageKey = `paste/${id}`;

  if (backend.type === 'r2') {
    await backend.store.put(storageKey, body.bytes, {
      httpMetadata: { contentType: 'application/octet-stream' },
      customMetadata: {
        purpose: String(check.purpose),
        expiresAt: String(expiresAtMs),
      },
    });
  } else {
    await backend.store.put(storageKey, body.bytes, {
      expirationTtl: ttlSeconds,
      metadata: {
        purpose: check.purpose,
        expiresAt: expiresAtMs,
      },
    });
  }

  return jsonResponse(
    {
      id,
      expiresAt: new Date(expiresAtMs).toISOString(),
      ttlSeconds,
      bytes: body.bytes.byteLength,
    },
    201,
  );
}

async function handleGet(request, env, backend, id, nowMs) {
  const ip = clientIp(request);
  if (!allowRequest(ip, 'read', nowMs, env)) {
    return errorResponse('rate_limited', 'Too many requests', 429, { 'Retry-After': '60' });
  }
  if (!PASTE_ID_RE.test(id)) {
    return errorResponse('not_found', 'Paste not found or expired', 404);
  }
  const storageKey = `paste/${id}`;

  if (backend.type === 'r2') {
    const obj = await backend.store.get(storageKey);
    if (!obj) {
      return errorResponse('not_found', 'Paste not found or expired', 404);
    }
    if (isExpiredOrInvalid(obj.customMetadata?.expiresAt, nowMs)) {
      try { await backend.store.delete(storageKey); } catch {}
      return errorResponse('not_found', 'Paste not found or expired', 404);
    }
    if (typeof obj.size === 'number' && obj.size > MAX_BYTES) {
      return errorResponse('internal_error', 'Stored paste exceeds maximum size', 500);
    }
    const data = await obj.arrayBuffer();
    if (data.byteLength > MAX_BYTES) {
      return errorResponse('internal_error', 'Stored paste exceeds maximum size', 500);
    }
    return new Response(data, {
      status: 200,
      headers: securityHeaders({ 'Content-Type': 'application/octet-stream' }),
    });
  }

  const res = await backend.store.getWithMetadata(storageKey, { type: 'arrayBuffer' });
  if (!res || !res.value) {
    return errorResponse('not_found', 'Paste not found or expired', 404);
  }
  if (isExpiredOrInvalid(res.metadata?.expiresAt, nowMs)) {
    try { await backend.store.delete(storageKey); } catch {}
    return errorResponse('not_found', 'Paste not found or expired', 404);
  }
  if (res.value.byteLength > MAX_BYTES) {
    return errorResponse('internal_error', 'Stored paste exceeds maximum size', 500);
  }
  return new Response(res.value, {
    status: 200,
    headers: securityHeaders({ 'Content-Type': 'application/octet-stream' }),
  });
}

async function handleDelete(request, env, backend, id, nowMs) {
  const ip = clientIp(request);
  if (!allowRequest(ip, 'write', nowMs, env)) {
    return errorResponse('rate_limited', 'Too many requests', 429, { 'Retry-After': '60' });
  }
  if (!PASTE_ID_RE.test(id)) {
    return errorResponse('not_found', 'Paste not found or expired', 404);
  }
  const storageKey = `paste/${id}`;

  let purpose = 0;
  let rawExpiresAt;

  if (backend.type === 'r2') {
    const head = await backend.store.head(storageKey);
    if (!head) {
      return errorResponse('not_found', 'Paste not found or expired', 404);
    }
    purpose = Number(head.customMetadata?.purpose || 0);
    rawExpiresAt = head.customMetadata?.expiresAt;
  } else {
    const res = await backend.store.getWithMetadata(storageKey, { type: 'arrayBuffer' });
    if (!res || !res.value) {
      return errorResponse('not_found', 'Paste not found or expired', 404);
    }
    const bytes = new Uint8Array(res.value);
    purpose = Number(res.metadata?.purpose ?? (bytes.byteLength >= 6 ? bytes[5] : 0));
    rawExpiresAt = res.metadata?.expiresAt;
  }

  if (isExpiredOrInvalid(rawExpiresAt, nowMs)) {
    try { await backend.store.delete(storageKey); } catch {}
    return errorResponse('not_found', 'Paste not found or expired', 404);
  }
  if (purpose !== 2) {
    return errorResponse('forbidden', 'Only editor-apply (0x02) pastes may be deleted', 403);
  }
  await backend.store.delete(storageKey);
  return new Response(null, { status: 204, headers: securityHeaders() });
}

export default {
  async fetch(request, env) {
    try {
      if (request.method === 'OPTIONS') {
        return corsPreflightResponse();
      }

      const url = new URL(request.url);
      const backend = selectBackend(env);
      const nowMs = Date.now();

      if (request.method === 'GET' && url.pathname === '/v1/health') {
        return jsonResponse({
          ok: Boolean(backend),
          service: SERVICE_NAME,
          format: 'SP1E',
          version: 1,
          maxBytes: MAX_BYTES,
          ttlSeconds: getTtlSeconds(env),
          backend: backend ? backend.type : 'unconfigured',
        });
      }

      if (!backend) {
        return errorResponse('backend_unconfigured', 'Bind PASTE_R2 or PASTE_KV in wrangler.toml', 503);
      }

      if (request.method === 'POST' && url.pathname === '/v1/pastes') {
        return await handleCreate(request, env, backend, nowMs);
      }

      if (url.pathname.startsWith('/v1/pastes/')) {
        const id = url.pathname.slice('/v1/pastes/'.length);
        if (!id || id.includes('/')) {
          return errorResponse('not_found', 'Not found', 404);
        }
        if (request.method === 'GET') {
          return await handleGet(request, env, backend, id, nowMs);
        }
        if (request.method === 'DELETE') {
          return await handleDelete(request, env, backend, id, nowMs);
        }
        return errorResponse('method_not_allowed', 'Method not allowed', 405);
      }

      return errorResponse('not_found', 'Not found', 404);
    } catch {
      return errorResponse('internal_error', 'Internal relay error', 500);
    }
  },
};

export { resetRateLimiterForTests, validateSp1eHeader, parsePositiveInt, normalizeClientIpToken };
