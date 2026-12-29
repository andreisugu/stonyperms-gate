#!/usr/bin/env node
/**
 * Zero-dependency unit tests for critical pure logic in web/app.js.
 * Extracts the real function implementations from web/app.js into a VM sandbox
 * so tests stay coupled to production code without duplicating logic.
 */

import assert from "node:assert/strict";
import { webcrypto } from "node:crypto";
import fs from "node:fs";
import path from "node:path";
import test from "node:test";
import vm from "node:vm";
import zlib from "node:zlib";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(__dirname, "..");
const APP_JS = fs.readFileSync(path.join(REPO_ROOT, "web", "app.js"), "utf8");
const OFFLINE_UUID_VECTORS = JSON.parse(
  fs.readFileSync(path.join(REPO_ROOT, "spec", "conformance", "offline_uuids.json"), "utf8"),
);
const PASTE_E2E_VECTORS = JSON.parse(
  fs.readFileSync(path.join(REPO_ROOT, "spec", "conformance", "paste_e2e.json"), "utf8"),
);

function extractFunction(source, name) {
  const patterns = [
    new RegExp(`async\\s+function\\s+${name}\\s*\\(`),
    new RegExp(`function\\s+${name}\\s*\\(`),
  ];
  let match = null;
  for (const re of patterns) {
    const m = re.exec(source);
    if (m) {
      match = m;
      break;
    }
  }
  if (!match) {
    throw new Error(`Could not locate function ${name} in web/app.js`);
  }
  const openBrace = source.indexOf("{", match.index);
  if (openBrace === -1) {
    throw new Error(`Could not locate opening brace for ${name}`);
  }
  let depth = 0;
  let inSingle = false;
  let inDouble = false;
  let inTemplate = false;
  let inLineComment = false;
  let inBlockComment = false;
  for (let i = openBrace; i < source.length; i++) {
    const ch = source[i];
    const next = source[i + 1];
    if (inLineComment) {
      if (ch === "\n") inLineComment = false;
      continue;
    }
    if (inBlockComment) {
      if (ch === "*" && next === "/") {
        inBlockComment = false;
        i++;
      }
      continue;
    }
    if (inSingle) {
      if (ch === "\\") i++;
      else if (ch === "'") inSingle = false;
      continue;
    }
    if (inDouble) {
      if (ch === "\\") i++;
      else if (ch === '"') inDouble = false;
      continue;
    }
    if (inTemplate) {
      if (ch === "\\") i++;
      else if (ch === "`") inTemplate = false;
      continue;
    }
    if (ch === "/" && next === "/") {
      inLineComment = true;
      i++;
      continue;
    }
    if (ch === "/" && next === "*") {
      inBlockComment = true;
      i++;
      continue;
    }
    if (ch === "'") {
      inSingle = true;
      continue;
    }
    if (ch === '"') {
      inDouble = true;
      continue;
    }
    if (ch === "`") {
      inTemplate = true;
      continue;
    }
    if (ch === "{") depth++;
    else if (ch === "}") {
      depth--;
      if (depth === 0) {
        return source.slice(match.index, i + 1);
      }
    }
  }
  throw new Error(`Unclosed brace for function ${name}`);
}

function loadAppHelpers(locationUrl = "https://stonyperms.github.io/editor") {
  const staticHostsMatch = APP_JS.match(/const STATIC_APP_HOSTS = \[[^\]]+\];/);
  if (!staticHostsMatch) {
    throw new Error("Could not locate STATIC_APP_HOSTS in web/app.js");
  }
  const sp1eConsts = [
    "DEFAULT_PASTE_RELAY",
    "SP1E_MIN_BYTES",
    "SP1E_MAX_BYTES",
    "SP1E_MAX_SESSION_JSON_BYTES",
    "SP1E_MAX_APPLY_JSON_BYTES",
  ].map((name) => {
    const m = APP_JS.match(new RegExp(`const ${name} = [^;]+;`));
    if (!m) throw new Error(`Could not locate ${name} in web/app.js`);
    return m[0];
  });
  const u = new URL(locationUrl);
  const snippet = [
    staticHostsMatch[0],
    ...sp1eConsts,
    extractFunction(APP_JS, "esc"),
    extractFunction(APP_JS, "md5Bytes"),
    extractFunction(APP_JS, "offlinePlayerUuid"),
    extractFunction(APP_JS, "bytesToBase64Url"),
    extractFunction(APP_JS, "base64UrlToBytes"),
    extractFunction(APP_JS, "decodeStrictPasteKey"),
    extractFunction(APP_JS, "validateRelayUrl"),
    extractFunction(APP_JS, "relayHostLabel"),
    extractFunction(APP_JS, "resolveApplyCommandSpec"),
    extractFunction(APP_JS, "recoveryCommandForRoute"),
    extractFunction(APP_JS, "buildPasteError"),
    extractFunction(APP_JS, "parsePasteFragment"),
    extractFunction(APP_JS, "sealSp1eEnvelope"),
    extractFunction(APP_JS, "openSp1eEnvelope"),
    extractFunction(APP_JS, "deleteMetaKeyCaseInsensitive"),
    extractFunction(APP_JS, "validateStandaloneImportCode"),
    extractFunction(APP_JS, "resolveNewUserEntry"),
    extractFunction(APP_JS, "applyMetaDockEntry"),
    extractFunction(APP_JS, "parseExpiryInput"),
    extractFunction(APP_JS, "gzipBytes"),
    extractFunction(APP_JS, "gunzipBytesCapped"),
    extractFunction(APP_JS, "readResponseBytesCapped"),
    extractFunction(APP_JS, "encodePortableSp1"),
    extractFunction(APP_JS, "decodePortableSp1"),
    extractFunction(APP_JS, "isStaticAppHost"),
    extractFunction(APP_JS, "isLoopbackHost"),
    extractFunction(APP_JS, "resolveApiOrigin"),
    extractFunction(APP_JS, "computeAutocomplete"),
    "({ esc, md5Bytes, offlinePlayerUuid, bytesToBase64Url, base64UrlToBytes, decodeStrictPasteKey, validateRelayUrl, relayHostLabel, resolveApplyCommandSpec, recoveryCommandForRoute, buildPasteError, parsePasteFragment, sealSp1eEnvelope, openSp1eEnvelope, deleteMetaKeyCaseInsensitive, validateStandaloneImportCode, resolveNewUserEntry, applyMetaDockEntry, parseExpiryInput, gzipBytes, gunzipBytesCapped, readResponseBytesCapped, encodePortableSp1, decodePortableSp1, isStaticAppHost, isLoopbackHost, resolveApiOrigin, computeAutocomplete })",
  ].join("\n;\n");

  const sandbox = {
    STATE: { editor: null },
    window: {
      location: {
        origin: u.origin,
        hostname: u.hostname,
        pathname: u.pathname,
        href: u.href,
      },
    },
    crypto: webcrypto,
    URL,
    TextEncoder,
    TextDecoder,
    Uint8Array,
    Uint32Array,
    DataView,
    CompressionStream,
    DecompressionStream,
    Response,
    btoa,
    atob,
  };
  return vm.runInNewContext(snippet, sandbox);
}

test("offlinePlayerUuid matches spec/conformance/offline_uuids.json exactly", () => {
  const { offlinePlayerUuid } = loadAppHelpers();
  assert.ok(Array.isArray(OFFLINE_UUID_VECTORS.vectors) && OFFLINE_UUID_VECTORS.vectors.length >= 4);
  for (const vec of OFFLINE_UUID_VECTORS.vectors) {
    assert.equal(
      offlinePlayerUuid(vec.name),
      vec.uuid,
      `offline UUID mismatch for exact-case name ${JSON.stringify(vec.name)}`,
    );
  }
  assert.notEqual(offlinePlayerUuid("Steve"), offlinePlayerUuid("steve"));
});

test("resolveApiOrigin enforces same-origin or loopback strict origin rules", () => {
  const staticHost = loadAppHelpers("https://stonyperms.github.io/editor");
  assert.equal(staticHost.resolveApiOrigin(""), "");
  assert.equal(staticHost.resolveApiOrigin("http://127.0.0.1:8737"), "http://127.0.0.1:8737");
  assert.equal(staticHost.resolveApiOrigin("http://localhost:8737"), "http://localhost:8737");
  assert.equal(staticHost.resolveApiOrigin("http://[::1]:8737"), "http://[::1]:8737");
  assert.equal(staticHost.resolveApiOrigin("https://stonyperms.github.io"), "https://stonyperms.github.io");

  // Disallowed external origins, schemes, credentials, paths, query strings, hashes
  assert.equal(staticHost.resolveApiOrigin("https://evil.example"), "");
  assert.equal(staticHost.resolveApiOrigin("http://127.0.0.1.evil.example:8737"), "");
  assert.equal(staticHost.resolveApiOrigin("javascript:alert(1)"), "");
  assert.equal(staticHost.resolveApiOrigin("ftp://127.0.0.1:21"), "");
  assert.equal(staticHost.resolveApiOrigin("http://user:pass@127.0.0.1:8737"), "");
  assert.equal(staticHost.resolveApiOrigin("http://127.0.0.1:8737/api"), "");
  assert.equal(staticHost.resolveApiOrigin("http://127.0.0.1:8737?token=secret"), "");
  assert.equal(staticHost.resolveApiOrigin("http://127.0.0.1:8737#frag"), "");

  const customStatic = loadAppHelpers("https://stonyperms.192015145.xyz/editor");
  assert.equal(customStatic.resolveApiOrigin(""), "");

  const selfHosted = loadAppHelpers("https://perms.example.net/editor");
  assert.equal(selfHosted.resolveApiOrigin(""), "https://perms.example.net");
  assert.equal(selfHosted.resolveApiOrigin("https://perms.example.net"), "https://perms.example.net");
  assert.equal(selfHosted.resolveApiOrigin("https://other.example.net"), "");
});

test("esc escapes HTML special characters safely", () => {
  const { esc } = loadAppHelpers();
  assert.equal(esc(`<script>alert("x" & 'y')</script>`), "&lt;script&gt;alert(&quot;x&quot; &amp; &#39;y&#39;)&lt;/script&gt;");
  assert.equal(esc(null), "");
  assert.equal(esc(undefined), "");
  assert.equal(esc(42), "42");
  assert.equal(esc("plain_text-1.2"), "plain_text-1.2");
});

test("decodePortableSp1 round-trips valid payloads and enforces 64 KiB gzip cap", async () => {
  const { encodePortableSp1, decodePortableSp1, bytesToBase64Url } = loadAppHelpers();

  const sample = { type: "editor", groups: [{ name: "vip", weight: 50 }] };
  const sp1 = await encodePortableSp1(sample, "sp1_");
  assert.ok(sp1.startsWith("sp1_"));
  assert.deepEqual(JSON.parse(JSON.stringify(await decodePortableSp1(sp1))), sample);

  const sp2 = await encodePortableSp1(sample, "sp2_");
  assert.ok(sp2.startsWith("sp2_"));
  assert.deepEqual(JSON.parse(JSON.stringify(await decodePortableSp1(sp2))), sample);

  await assert.rejects(
    () => decodePortableSp1("bad_prefix"),
    /Expected sp1_ or sp2_ portable code/,
  );

  // Build a highly compressible JSON payload > 64 KiB after decompression.
  const oversized = JSON.stringify({ pad: "A".repeat(70 * 1024) });
  const gz = zlib.gzipSync(Buffer.from(oversized, "utf8"));
  const bombCode = "sp1_" + bytesToBase64Url(new Uint8Array(gz));
  await assert.rejects(
    () => decodePortableSp1(bombCode),
    /64 KiB cap/,
  );
});

test("save modal .spedit hint documents both Gate and Java import directories", () => {
  assert.match(APP_JS, /config\/stonyperms\/imports\//);
  assert.match(APP_JS, /data\/imports\//);
});

test("resolveApplyCommandSpec maps Gate, Velocity, and backend aliases with LuckPerms-style separation", () => {
  const { resolveApplyCommandSpec } = loadAppHelpers();
  assert.equal(resolveApplyCommandSpec("spg").primaryAlias, "spg");
  assert.equal(resolveApplyCommandSpec("spg").secondaryAlias, "stonypermsgate");
  assert.equal(resolveApplyCommandSpec("stonypermsgate").primaryAlias, "stonypermsgate");
  assert.equal(resolveApplyCommandSpec("stonypermsgate").secondaryAlias, "spg");
  assert.equal(resolveApplyCommandSpec("spv").primaryAlias, "spv");
  assert.equal(resolveApplyCommandSpec("spv").secondaryAlias, "stonypermsvelocity");
  assert.equal(resolveApplyCommandSpec("stonypermsvelocity").primaryAlias, "stonypermsvelocity");
  assert.equal(resolveApplyCommandSpec("stonypermsvelocity").secondaryAlias, "spv");
  assert.equal(resolveApplyCommandSpec("sp").primaryAlias, "sp");
  assert.equal(resolveApplyCommandSpec("sp").secondaryAlias, "stonyperms");
  assert.equal(resolveApplyCommandSpec("stonyperms").primaryAlias, "stonyperms");
  assert.equal(resolveApplyCommandSpec("stonyperms").secondaryAlias, "sp");
  assert.equal(resolveApplyCommandSpec("").primaryAlias, "sp");
});

test("resolveNewUserEntry checks username and UUID case-insensitively", () => {
  const { resolveNewUserEntry } = loadAppHelpers();
  const users = [
    { uuid: "5627DD98-E6BE-3C21-B8A8-E92344183641", username: "Steve" },
  ];

  // Different-case username matches existing user before offline UUID derivation.
  const dupName = resolveNewUserEntry(users, "steve", "", "member");
  assert.equal(dupName.error, "User already exists");

  // Case-insensitive UUID duplicate detection.
  const dupUuid = resolveNewUserEntry(users, "Other", "5627dd98-e6be-3c21-b8a8-e92344183641", "member");
  assert.equal(dupUuid.error, "User already exists");

  const fresh = resolveNewUserEntry(users, "Alex", "", "member");
  assert.equal(fresh.error, undefined);
  assert.equal(fresh.user.primaryGroup, "member");
  assert.equal(fresh.user.uuid, "36532b5e-c442-3dbb-a24c-c7e55d0f979a");
});

test("applyMetaDockEntry preserves permanent global meta when adding temp global meta", () => {
  const { applyMetaDockEntry } = loadAppHelpers();
  const entity = {
    meta: { theme: "dark" },
    metaEntries: [{ key: "theme", value: "dark" }],
  };

  // Adding a temp global entry must NOT delete entity.meta.theme or permanent metaEntry.
  applyMetaDockEntry(entity, "Theme", "event", 1900000000, undefined);
  assert.equal(entity.meta.theme, "dark");
  assert.equal(entity.metaEntries.length, 2);
  assert.equal(entity.metaEntries[0].value, "dark");
  assert.equal(entity.metaEntries[1].value, "event");
  assert.equal(entity.metaEntries[1].expiry, 1900000000);

  // Adding a permanent global entry replaces case-variant key in entity.meta.
  applyMetaDockEntry(entity, "THEME", "light", 0, undefined);
  assert.equal(entity.meta.theme, undefined);
  assert.equal(entity.meta.THEME, "light");
});

test("parseExpiryInput rejects malformed non-empty strings", () => {
  const { parseExpiryInput } = loadAppHelpers();
  assert.equal(parseExpiryInput(""), 0);
  assert.equal(parseExpiryInput("never"), 0);
  assert.equal(parseExpiryInput("0"), 0);
  assert.equal(parseExpiryInput("1700000000"), 1700000000);
  assert.ok(parseExpiryInput("2h") > Math.floor(Date.now() / 1000));
  assert.equal(parseExpiryInput("not-a-duration"), null);
  assert.equal(parseExpiryInput("12x"), null);
  assert.equal(parseExpiryInput("-5d"), null);
});

test("validateStandaloneImportCode rejects sp2_ and p1_ codes with clear errors", () => {
  const { validateStandaloneImportCode } = loadAppHelpers();
  assert.equal(validateStandaloneImportCode("  sp1_abc  "), "sp1_abc");
  assert.throws(
    () => validateStandaloneImportCode("sp2_delta"),
    /Delta-only sp2_ codes cannot be opened standalone/,
  );
  assert.throws(
    () => validateStandaloneImportCode("p1_Ab3xK9mQ2pLw.EBceJSwzOkFIT1ZdZGtyeYCHjpWco6qxuL_GzdTb4uk"),
    /\/sp applyedits p1_/,
  );
});

test("SP1E WebCrypto helpers pass all spec/conformance/paste_e2e.json positive and negative vectors", async () => {
  const {
    decodeStrictPasteKey,
    openSp1eEnvelope,
    sealSp1eEnvelope,
    parsePasteFragment,
    validateRelayUrl,
  } = loadAppHelpers();

  const hexToBytes = (hex) => new Uint8Array(Buffer.from(hex, "hex"));

  assert.ok(PASTE_E2E_VECTORS.vectors.length >= 4);
  assert.ok(PASTE_E2E_VECTORS.negative.length >= 7);

  for (const vec of PASTE_E2E_VECTORS.vectors) {
    const key = decodeStrictPasteKey(vec.keyBase64Url);
    const env = hexToBytes(vec.envelopeHex);
    const maxJson = vec.purpose === 2 ? 1024 * 1024 : 4 * 1024 * 1024;
    const opened = await openSp1eEnvelope(env, key, vec.purpose, maxJson);
    assert.equal(opened, vec.plaintextJson, `openSp1eEnvelope mismatch for ${vec.name}`);

    // Re-seal with the exact nonce and confirm roundtrip.
    const nonce = hexToBytes(vec.nonceHex);
    const sealed = await sealSp1eEnvelope(vec.purpose, key, vec.plaintextJson, nonce);
    assert.equal(sealed[0], 0x53);
    assert.equal(sealed[1], 0x50);
    assert.equal(sealed[2], 0x31);
    assert.equal(sealed[3], 0x45);
    assert.equal(sealed[4], 0x01);
    assert.equal(sealed[5], vec.purpose);
    const reopened = await openSp1eEnvelope(sealed, key, vec.purpose, maxJson);
    assert.equal(reopened, vec.plaintextJson, `roundtrip mismatch for ${vec.name}`);

    if (vec.browserFragment) {
      const parsed = parsePasteFragment(vec.browserFragment);
      assert.ok(parsed, `parsePasteFragment failed for ${vec.name}`);
      assert.equal(parsed.id, vec.pasteId);
      assert.equal(parsed.keyBase64Url, vec.keyBase64Url);
      assert.equal(parsed.relay, "https://stonyperms-paste.192015145.xyz");
    }
  }

  for (const neg of PASTE_E2E_VECTORS.negative) {
    const key = decodeStrictPasteKey(neg.keyBase64Url);
    const env = hexToBytes(neg.envelopeHex);
    const maxJson = neg.expectedPurpose === 2 ? 1024 * 1024 : 4 * 1024 * 1024;
    await assert.rejects(
      () => openSp1eEnvelope(env, key, neg.expectedPurpose, maxJson),
      `expected rejection for ${neg.name} (${neg.reason})`,
    );
  }

  // Strict key & relay URL validation.
  assert.throws(() => decodeStrictPasteKey("EBceJSwzOkFIT1ZdZGtyeYCHjpWco6qxuL_GzdTb4uk="));
  assert.throws(() => decodeStrictPasteKey("short"));
  assert.throws(() => decodeStrictPasteKey("EBceJSwzOkFIT1ZdZGtyeYCHjpWco6qxuL_GzdTb4ul"));

  assert.equal(validateRelayUrl("https://paste.example.com/"), "https://paste.example.com");
  assert.equal(validateRelayUrl("https://paste.example.com/relay///"), "https://paste.example.com/relay");
  assert.equal(validateRelayUrl("http://127.0.0.1:8787/"), "http://127.0.0.1:8787");
  assert.equal(validateRelayUrl("http://127.0.0.1."), "");
  assert.equal(validateRelayUrl("http://127.0.0.1.:8787"), "");
  assert.equal(validateRelayUrl("http://localhost:8787"), "http://localhost:8787");
  assert.equal(validateRelayUrl("http://localhost."), "");
  assert.equal(validateRelayUrl("http://localhost.:8787"), "");
  assert.equal(validateRelayUrl("http://[::1]:8787"), "http://[::1]:8787");
  assert.equal(validateRelayUrl("http://2130706433:8787"), "");
  assert.equal(validateRelayUrl("http://0x7f000001:8787"), "");
  assert.equal(validateRelayUrl("http://paste.example.com"), "");
  assert.equal(validateRelayUrl("https://user:pass@paste.example.com"), "");
  assert.equal(validateRelayUrl("https://@example.com"), "");
  assert.equal(validateRelayUrl("https://:@example.com"), "");
  assert.equal(validateRelayUrl("https://example.com:0"), "");
  assert.equal(validateRelayUrl("https://example.com:70000"), "");
  assert.equal(validateRelayUrl("http://[::1]:0"), "");
  assert.equal(validateRelayUrl("https://example.com\\evil"), "");
  assert.equal(validateRelayUrl("https://example.com/a\\b"), "");
  assert.equal(validateRelayUrl("https://example.com\t"), "");
  assert.equal(validateRelayUrl("https://example.com\n"), "");
  assert.equal(validateRelayUrl("https://exa\tmple.com"), "");
  assert.equal(validateRelayUrl("https://exa\nmple.com"), "");
  assert.equal(validateRelayUrl("https://exa mple.com"), "");
  assert.equal(validateRelayUrl("https://paste.example.com?q=1"), "");
  assert.equal(validateRelayUrl("https://paste.example.com#frag"), "");
  assert.equal(validateRelayUrl("javascript:alert(1)"), "");

  // Custom relay fragment parsing, duplicate key rejection, and fail-closed rejection.
  const custom = parsePasteFragment(
    "#p=Ab3xK9mQ2pLw.EBceJSwzOkFIT1ZdZGtyeYCHjpWco6qxuL_GzdTb4uk&relay=" +
      encodeURIComponent("https://relay.example.org"),
  );
  assert.equal(custom.relay, "https://relay.example.org");
  assert.equal(
    parsePasteFragment("#p=Ab3xK9mQ2pLw.EBceJSwzOkFIT1ZdZGtyeYCHjpWco6qxuL_GzdTb4uk&relay=" + encodeURIComponent("http://evil.example")),
    null,
  );
  assert.equal(
    parsePasteFragment("#p=Ab3xK9mQ2pLw.EBceJSwzOkFIT1ZdZGtyeYCHjpWco6qxuL_GzdTb4uk&p=Ab3xK9mQ2pLw.EBceJSwzOkFIT1ZdZGtyeYCHjpWco6qxuL_GzdTb4uk"),
    null,
  );
  assert.equal(
    parsePasteFragment(
      "#p=Ab3xK9mQ2pLw.EBceJSwzOkFIT1ZdZGtyeYCHjpWco6qxuL_GzdTb4uk&relay=" +
        encodeURIComponent("https://relay1.example.org") +
        "&relay=" +
        encodeURIComponent("https://relay2.example.org"),
    ),
    null,
  );
});

test("readResponseBytesCapped enforces Content-Length and streaming caps", async () => {
  const { readResponseBytesCapped } = loadAppHelpers();

  // Valid under-cap streamed response.
  const okChunks = [new Uint8Array([1, 2, 3]), new Uint8Array([4, 5])];
  let okIdx = 0;
  const okResp = {
    headers: { get: () => "5" },
    body: {
      getReader: () => ({
        async read() {
          if (okIdx >= okChunks.length) return { done: true, value: undefined };
          return { done: false, value: okChunks[okIdx++] };
        },
        async cancel() {},
      }),
    },
  };
  assert.deepEqual(Array.from(await readResponseBytesCapped(okResp, 10)), [1, 2, 3, 4, 5]);

  // Content-Length above cap rejects immediately and cancels body.
  let clCancelled = false;
  const clResp = {
    headers: { get: (k) => (k === "Content-Length" ? "11" : null) },
    body: {
      async cancel() {
        clCancelled = true;
      },
      getReader() {
        throw new Error("should not read body when Content-Length exceeds cap");
      },
    },
  };
  await assert.rejects(() => readResponseBytesCapped(clResp, 10), /exceeds 10 bytes/);
  assert.equal(clCancelled, true);

  // Lying Content-Length with oversized stream cancels reader immediately.
  let streamCancelled = false;
  let reads = 0;
  const bigStreamResp = {
    headers: { get: () => "4" },
    body: {
      getReader: () => ({
        async read() {
          reads++;
          return { done: false, value: new Uint8Array(6) };
        },
        async cancel() {
          streamCancelled = true;
        },
      }),
    },
  };
  await assert.rejects(() => readResponseBytesCapped(bigStreamResp, 10), /exceeds 10 bytes/);
  assert.equal(streamCancelled, true);
  assert.equal(reads, 2);
});

test("decodePortableSp1 propagates truncated gzip write errors instead of swallowing them", async () => {
  const { decodePortableSp1, bytesToBase64Url } = loadAppHelpers();
  const full = zlib.gzipSync(Buffer.from(JSON.stringify({ groups: [] }), "utf8"));
  const truncated = full.subarray(0, full.length - 6);
  const code = "sp1_" + bytesToBase64Url(new Uint8Array(truncated));
  await assert.rejects(() => decodePortableSp1(code));
});

test("sealSp1eEnvelope and encodePortableSp1 handle large high-entropy payloads without CompressionStream deadlock", async () => {
  const {
    sealSp1eEnvelope,
    openSp1eEnvelope,
    encodePortableSp1,
    decodePortableSp1,
  } = loadAppHelpers();

  const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_";
  function randomAlphabetString(length) {
    const out = new Array(length);
    const chunk = new Uint8Array(Math.min(length, 32768));
    let pos = 0;
    while (pos < length) {
      const need = Math.min(chunk.length, length - pos);
      const view = need === chunk.length ? chunk : chunk.subarray(0, need);
      webcrypto.getRandomValues(view);
      for (let i = 0; i < need; i++) {
        out[pos++] = alphabet[view[i] & 63];
      }
    }
    return out.join("");
  }

  // 256 KiB high-entropy JSON payload through sealSp1eEnvelope -> openSp1eEnvelope.
  const key = webcrypto.getRandomValues(new Uint8Array(32));
  const bigPayload = JSON.stringify({ data: randomAlphabetString(256 * 1024 - 11) });
  assert.equal(Buffer.byteLength(bigPayload, "utf8"), 256 * 1024);
  const sealed = await sealSp1eEnvelope(0x02, key, bigPayload);
  const reopened = await openSp1eEnvelope(sealed, key, 0x02, 1024 * 1024);
  assert.equal(reopened, bigPayload);

  // 64 KiB high-entropy JSON payload through encodePortableSp1 -> decodePortableSp1.
  const portablePayload = { data: randomAlphabetString(64 * 1024 - 11) };
  assert.equal(Buffer.byteLength(JSON.stringify(portablePayload), "utf8"), 64 * 1024);
  const sp1 = await encodePortableSp1(portablePayload, "sp1_");
  const decoded = await decodePortableSp1(sp1);
  assert.equal(decoded.data, portablePayload.data);
});

test("relayHostLabel preserves subpath prefixes and strips trailing slashes", () => {
  const { relayHostLabel } = loadAppHelpers();
  assert.equal(relayHostLabel("https://paste.example.com"), "paste.example.com");
  assert.equal(relayHostLabel("https://paste.example.com/"), "paste.example.com");
  assert.equal(relayHostLabel("https://paste.example.com/sp-relay/"), "paste.example.com/sp-relay");
  assert.equal(relayHostLabel("https://paste.example.com/a/b/c///"), "paste.example.com/a/b/c");
  assert.equal(relayHostLabel("http://127.0.0.1:8787/relay/"), "127.0.0.1:8787/relay");
  assert.equal(relayHostLabel("not-a-url///"), "not-a-url");
});

test("buildPasteError produces clear recovery hints for expired and invalid-key errors", () => {
  const { buildPasteError } = loadAppHelpers();
  const expired = buildPasteError(new Error("This encrypted paste has expired or was not found (HTTP 404)."), "/editor");
  assert.match(expired.title, /expired/i);
  assert.match(expired.recovery, /\/sp editor/);

  const expiredVerbose = buildPasteError(new Error("HTTP 404"), "/verbose");
  assert.match(expiredVerbose.recovery, /\/sp verbose paste/);

  const expiredTree = buildPasteError(new Error("HTTP 404"), "/tree");
  assert.match(expiredTree.recovery, /\/sp tree/);

  const tampered = buildPasteError(new Error("Unable to decrypt paste — invalid key or tampered ciphertext (OperationError)."), "/editor");
  assert.match(tampered.title, /decrypt/i);
  assert.match(tampered.recovery, /\/sp editor/);
});

test("computeAutocomplete ranks prefix matches ahead of substring matches", () => {
  const { STATE, computeAutocomplete } = (() => {
    const snippet = [
      extractFunction(APP_JS, "computeAutocomplete"),
      "({ STATE, computeAutocomplete })",
    ].join("\n;\n");
    const sb = {
      STATE: {
        editor: {
          knownPermissions: [
            "essentials.ban",
            "minecraft.command.ban",
            "minecraft.command.ban-ip",
            "minecraft.command.banlist",
            "minecraft.command.gamemode",
            "minecraft.command.weather",
            "minecraft.commands.entity_selectors",
            "weather.admin",
          ],
          groups: [{ name: "default" }, { name: "mod" }],
        },
      },
    };
    return vm.runInNewContext(snippet, sb);
  })();
  assert.ok(STATE.editor);
  assert.deepEqual(Array.from(computeAutocomplete("minecraft.command.ban", "PERMISSION")), [
    "minecraft.command.ban",
    "minecraft.command.ban-ip",
    "minecraft.command.banlist",
  ]);
  assert.deepEqual(Array.from(computeAutocomplete("weather", "PERMISSION")), [
    "weather.admin",
    "minecraft.command.weather",
  ]);
  assert.deepEqual(Array.from(computeAutocomplete("entity_selectors", "PERMISSION")), [
    "minecraft.commands.entity_selectors",
  ]);
  assert.deepEqual(
    Array.from(computeAutocomplete("ban", "PERMISSION")),
    [
      "essentials.ban",
      "minecraft.command.ban",
      "minecraft.command.ban-ip",
      "minecraft.command.banlist",
    ],
  );
});
