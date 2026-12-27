#!/usr/bin/env node
/**
 * Zero-dependency unit tests for critical pure logic in web/app.js.
 * Extracts the real function implementations from web/app.js into a VM sandbox
 * so tests stay coupled to production code without duplicating logic.
 */

import assert from "node:assert/strict";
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
  const u = new URL(locationUrl);
  const snippet = [
    staticHostsMatch[0],
    extractFunction(APP_JS, "esc"),
    extractFunction(APP_JS, "md5Bytes"),
    extractFunction(APP_JS, "offlinePlayerUuid"),
    extractFunction(APP_JS, "bytesToBase64Url"),
    extractFunction(APP_JS, "base64UrlToBytes"),
    extractFunction(APP_JS, "encodePortableSp1"),
    extractFunction(APP_JS, "decodePortableSp1"),
    extractFunction(APP_JS, "isStaticAppHost"),
    extractFunction(APP_JS, "isLoopbackHost"),
    extractFunction(APP_JS, "resolveApiOrigin"),
    "({ esc, md5Bytes, offlinePlayerUuid, bytesToBase64Url, base64UrlToBytes, encodePortableSp1, decodePortableSp1, isStaticAppHost, isLoopbackHost, resolveApiOrigin })",
  ].join("\n;\n");

  const sandbox = {
    window: {
      location: {
        origin: u.origin,
        hostname: u.hostname,
        pathname: u.pathname,
        href: u.href,
      },
    },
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
