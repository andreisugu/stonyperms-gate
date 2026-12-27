#!/usr/bin/env node
/**
 * Live headless Chromium + real Go `stonyperms-relay` E2E test for SP1E.
 *
 * Proves:
 *  - Real `stonyperms-relay` Go binary starts on 127.0.0.1 (including subpath proxy `/sp-relay`)
 *  - `0x01` (editor), `0x03` (tree), `0x04` (verbose) render in Chromium with inline E2E badge
 *  - Desktop (1440x900) and mobile (390x844) layouts show `#session-mode-pill` legibly
 *    with zero horizontal overflow and zero clipped navbar items
 *  - Save modal shows AES-256-GCM confirmation banner, prioritizes `commandAlias`
 *    (`/stonyperms applyedits p1_...`), keeps cumulative diffs safe across re-saves,
 *    and uploads valid `0x02` ciphertext to the real relay
 *  - Deleting `0x02` returns 204 and subsequent GET returns 404
 *  - Expired (404) and invalid-key decryption error banners render clear recovery guidance
 */

import assert from "node:assert/strict";
import { webcrypto } from "node:crypto";
import fs from "node:fs";
import http from "node:http";
import net from "node:net";
import os from "node:os";
import path from "node:path";
import vm from "node:vm";
import { execFileSync, spawn } from "node:child_process";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(__dirname, "..");
const WEB_DIR = path.join(REPO_ROOT, "web");
const APP_JS = fs.readFileSync(path.join(WEB_DIR, "app.js"), "utf8");

function extractFunction(source, name) {
  for (const re of [
    new RegExp(`async\\s+function\\s+${name}\\s*\\(`),
    new RegExp(`function\\s+${name}\\s*\\(`),
  ]) {
    const m = re.exec(source);
    if (!m) continue;
    let i = source.indexOf("{", m.index);
    let depth = 0;
    let q = "";
    for (; i < source.length; i++) {
      const ch = source[i];
      if (q) {
        if (ch === "\\") { i++; continue; }
        if (ch === q) q = "";
        continue;
      }
      if (ch === "'" || ch === '"' || ch === "`") { q = ch; continue; }
      if (ch === "/" && source[i + 1] === "/") { i = source.indexOf("\n", i); continue; }
      if (ch === "/" && source[i + 1] === "*") { i = source.indexOf("*/", i + 2) + 1; continue; }
      if (ch === "{") depth++;
      else if (ch === "}" && --depth === 0) return source.slice(m.index, i + 1);
    }
  }
  throw new Error(`Could not extract ${name} from web/app.js`);
}

function loadSp1eHelpers() {
  const consts = [
    "SP1E_MIN_BYTES",
    "SP1E_MAX_BYTES",
    "SP1E_MAX_SESSION_JSON_BYTES",
    "SP1E_MAX_APPLY_JSON_BYTES",
  ].map((n) => APP_JS.match(new RegExp(`const ${n} = [^;]+;`))[0]);
  return vm.runInNewContext(
    [
      ...consts,
      extractFunction(APP_JS, "bytesToBase64Url"),
      extractFunction(APP_JS, "base64UrlToBytes"),
      extractFunction(APP_JS, "decodeStrictPasteKey"),
      extractFunction(APP_JS, "gzipBytes"),
      extractFunction(APP_JS, "gunzipBytesCapped"),
      extractFunction(APP_JS, "sealSp1eEnvelope"),
      extractFunction(APP_JS, "openSp1eEnvelope"),
      "({ bytesToBase64Url, decodeStrictPasteKey, sealSp1eEnvelope, openSp1eEnvelope })",
    ].join("\n;\n"),
    {
      crypto: webcrypto,
      TextEncoder,
      TextDecoder,
      Uint8Array,
      Response,
      CompressionStream,
      DecompressionStream,
      btoa,
      atob,
    },
  );
}

function findChromeBinary() {
  const candidates = [];
  if (process.env.CHROME_BIN) candidates.push(process.env.CHROME_BIN);
  for (const p of ["/usr/bin/chromium", "/usr/bin/chromium-browser", "/usr/bin/google-chrome", "/usr/bin/google-chrome-stable"]) {
    candidates.push(p);
  }
  const msPlaywright = path.join(os.homedir(), ".cache", "ms-playwright");
  if (fs.existsSync(msPlaywright)) {
    const entries = fs.readdirSync(msPlaywright).filter((n) => n.startsWith("chromium-")).sort().reverse();
    for (const dir of entries) {
      candidates.push(path.join(msPlaywright, dir, "chrome-linux64", "chrome"));
      candidates.push(path.join(msPlaywright, dir, "chrome-linux", "chrome"));
    }
  }
  for (const c of candidates) {
    if (c && fs.existsSync(c)) return c;
  }
  throw new Error("No Chromium/Chrome binary found");
}

function freePort() {
  return new Promise((resolve, reject) => {
    const srv = net.createServer();
    srv.unref();
    srv.on("error", reject);
    srv.listen(0, "127.0.0.1", () => {
      const { port } = srv.address();
      srv.close(() => resolve(port));
    });
  });
}

async function waitForHealth(url, timeoutMs = 8000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    try {
      const r = await fetch(`${url}/v1/health`);
      if (r.ok) return;
    } catch {}
    await new Promise((r) => setTimeout(r, 60));
  }
  throw new Error(`Timed out waiting for relay health at ${url}`);
}

const MIME = {
  ".html": "text/html; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".js": "application/javascript; charset=utf-8",
  ".svg": "image/svg+xml",
  ".json": "application/json; charset=utf-8",
  ".png": "image/png",
};

function startWebAndSubpathProxy(relayOrigin) {
  const server = http.createServer(async (req, res) => {
    const urlObj = new URL(req.url, "http://127.0.0.1");
    const p = urlObj.pathname;

    // Reverse-proxy /sp-relay/* -> real stonyperms-relay to test subpath relay labels!
    if (p.startsWith("/sp-relay/")) {
      const target = `${relayOrigin}${p.slice("/sp-relay".length)}${urlObj.search}`;
      if (req.method === "OPTIONS") {
        res.writeHead(204, {
          "Access-Control-Allow-Origin": "*",
          "Access-Control-Allow-Methods": "GET, POST, DELETE, OPTIONS",
          "Access-Control-Allow-Headers": "Content-Type, Accept",
        });
        res.end();
        return;
      }
      const chunks = [];
      for await (const c of req) chunks.push(c);
      const upstream = await fetch(target, {
        method: req.method,
        headers: req.headers["content-type"] ? { "Content-Type": req.headers["content-type"] } : {},
        body: req.method === "POST" ? Buffer.concat(chunks) : undefined,
      });
      const buf = Buffer.from(await upstream.arrayBuffer());
      const hdrs = { "Access-Control-Allow-Origin": "*" };
      const ct = upstream.headers.get("content-type");
      if (ct) hdrs["Content-Type"] = ct;
      res.writeHead(upstream.status, hdrs);
      res.end(buf);
      return;
    }

    const isSpa = p === "/" || /^\/(editor|verbose|tree|wiki)\/?$/.test(p) || /^\/wiki\/[^/.]+\/?$/.test(p);
    const rel = isSpa ? "index.html" : p.replace(/^\/+/, "");
    const full = path.resolve(WEB_DIR, rel);
    if (!full.startsWith(WEB_DIR) || !fs.existsSync(full) || fs.statSync(full).isDirectory()) {
      res.writeHead(404);
      res.end("not found");
      return;
    }
    res.writeHead(200, { "Content-Type": MIME[path.extname(full)] || "application/octet-stream" });
    fs.createReadStream(full).pipe(res);
  });
  return new Promise((resolve) => {
    server.listen(0, "127.0.0.1", () => {
      resolve({ server, baseUrl: `http://127.0.0.1:${server.address().port}` });
    });
  });
}

async function waitForDevTools(port, timeoutMs = 15000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    try {
      const resp = await fetch(`http://127.0.0.1:${port}/json/list`);
      if (resp.ok) {
        const list = await resp.json();
        const page = list.find((t) => t.type === "page" && t.webSocketDebuggerUrl);
        if (page) return page.webSocketDebuggerUrl;
      }
    } catch {}
    await new Promise((r) => setTimeout(r, 120));
  }
  throw new Error("Timed out waiting for Chromium CDP endpoint");
}

class CdpClient {
  constructor(ws) {
    this.ws = ws;
    this.nextId = 1;
    this.pending = new Map();
    this.handlers = new Map();
    ws.addEventListener("message", (ev) => {
      const msg = JSON.parse(ev.data.toString());
      if (msg.id && this.pending.has(msg.id)) {
        const { resolve, reject } = this.pending.get(msg.id);
        this.pending.delete(msg.id);
        if (msg.error) reject(new Error(`${msg.error.code}: ${msg.error.message}`));
        else resolve(msg.result);
      } else if (msg.method) {
        for (const fn of this.handlers.get(msg.method) || []) fn(msg.params);
      }
    });
  }
  on(method, fn) {
    if (!this.handlers.has(method)) this.handlers.set(method, []);
    this.handlers.get(method).push(fn);
  }
  send(method, params = {}) {
    const id = this.nextId++;
    return new Promise((resolve, reject) => {
      this.pending.set(id, { resolve, reject });
      this.ws.send(JSON.stringify({ id, method, params }));
    });
  }
}

async function main() {
  const sp1e = loadSp1eHelpers();
  const chromeBin = findChromeBinary();
  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), "sp-paste-e2e-"));
  const relayBin = path.join(tmpDir, "stonyperms-relay");
  execFileSync("go", ["build", "-o", relayBin, "./cmd/stonyperms-relay"], { cwd: REPO_ROOT, stdio: "inherit" });

  const relayPort = await freePort();
  const relayOrigin = `http://127.0.0.1:${relayPort}`;
  const relayProc = spawn(relayBin, ["-listen", `127.0.0.1:${relayPort}`, "-ttl-seconds", "300"], { stdio: "ignore" });
  const web = await startWebAndSubpathProxy(relayOrigin);
  const subpathRelay = `${web.baseUrl}/sp-relay`;

  const cdpPort = await freePort();
  const userDataDir = path.join(tmpDir, "chrome");
  fs.mkdirSync(userDataDir, { recursive: true });
  const chrome = spawn(
    chromeBin,
    [
      "--headless=new",
      "--no-sandbox",
      "--disable-gpu",
      "--disable-dev-shm-usage",
      `--remote-debugging-port=${cdpPort}`,
      `--user-data-dir=${userDataDir}`,
      "about:blank",
    ],
    { stdio: "ignore" },
  );

  try {
    await waitForHealth(relayOrigin);

    const upload = async (purpose, obj) => {
      const key = webcrypto.getRandomValues(new Uint8Array(32));
      const env = await sp1e.sealSp1eEnvelope(purpose, key, JSON.stringify(obj));
      const resp = await fetch(`${relayOrigin}/v1/pastes`, {
        method: "POST",
        headers: { "Content-Type": "application/octet-stream" },
        body: env,
      });
      assert.equal(resp.status, 201);
      const created = await resp.json();
      return { id: created.id, key, keyB64: sp1e.bytesToBase64Url(key) };
    };

    const editorPaste = await upload(0x01, {
      token: "portable",
      metadata: { commandAlias: "stonyperms", actor: "PasteE2E", defaultGroup: "default", liveSave: false },
      groups: [
        { name: "default", weight: 0, displayName: "Member", nodes: [], parents: [], prefixes: [], suffixes: [], meta: {} },
        { name: "vip", weight: 50, displayName: "VIP", nodes: [{ key: "seed.perm", value: true }], parents: [{ group: "default" }], prefixes: [], suffixes: [], meta: {} },
      ],
      tracks: [],
      users: [],
      knownPermissions: ["seed.perm", "e2e.first", "e2e.second"],
      potentialContexts: {},
    });
    const treePaste = await upload(0x03, {
      metadata: { uploadedBy: "PasteE2E", root: "." },
      permissions: ["gate.command.server", "e2e.first"],
    });
    const verbosePaste = await upload(0x04, {
      metadata: { uploadedBy: "PasteE2E", totalCount: 1 },
      entries: [{ subject: "Alex", permission: "e2e.first", result: "true", source: "group:vip", origin: "gate" }],
    });

    const wsUrl = await waitForDevTools(cdpPort);
    const ws = new WebSocket(wsUrl);
    await new Promise((resolve, reject) => {
      ws.addEventListener("open", resolve, { once: true });
      ws.addEventListener("error", reject, { once: true });
    });

    const cdp = new CdpClient(ws);
    const jsExceptions = [];
    const consoleErrors = [];
    cdp.on("Runtime.exceptionThrown", (p) => jsExceptions.push(p.exceptionDetails?.exception?.description || p.exceptionDetails?.text || "exception"));
    cdp.on("Runtime.consoleAPICalled", (p) => {
      if (p.type === "error") {
        const msg = (p.args || []).map((a) => a.value ?? a.description ?? "").join(" ");
        // Expected negative tests below trigger HTTP 404 console resource errors for the expired paste URL.
        consoleErrors.push(msg);
      }
    });
    await cdp.send("Page.enable");
    await cdp.send("Runtime.enable");

    const evalJs = async (expression) => {
      const res = await cdp.send("Runtime.evaluate", { expression, returnByValue: true, awaitPromise: true });
      if (res.exceptionDetails) {
        throw new Error(res.exceptionDetails.exception?.description || res.exceptionDetails.text);
      }
      return res.result?.value;
    };
    const nav = async (url, width, height) => {
      await cdp.send("Emulation.setDeviceMetricsOverride", { width, height, deviceScaleFactor: 1, mobile: width < 600 });
      await cdp.send("Page.navigate", { url });
      await new Promise((r) => setTimeout(r, 900));
    };

    const relayParam = encodeURIComponent(subpathRelay);
    const expectedSubpath = `${new URL(subpathRelay).host}/sp-relay`;

    // 1. Verify /tree and /verbose inline E2E badges (with subpath prefix!) on desktop & mobile 390x844
    for (const [route, paste] of [["/tree", treePaste], ["/verbose", verbosePaste]]) {
      const url = `${web.baseUrl}${route}#p=${paste.id}.${paste.keyB64}&relay=${relayParam}`;
      await nav(url, 1440, 900);
      const desk = await evalJs(`({
        badge: document.querySelector('.e2e-inline')?.innerText || '',
        pillFull: document.querySelector('#session-mode-pill .mode-pill-label-full')?.innerText || '',
        overflowX: document.documentElement.scrollWidth > window.innerWidth + 2
      })`);
      assert.ok(desk.badge.includes(expectedSubpath), `${route} desktop badge missing subpath ${expectedSubpath}: ${desk.badge}`);
      assert.ok(desk.pillFull.includes(expectedSubpath), `${route} desktop pill missing subpath ${expectedSubpath}: ${desk.pillFull}`);
      assert.equal(desk.overflowX, false, `${route} desktop overflow`);

      await nav(url, 390, 844);
      const mob = await evalJs(`({
        shortPillVisible: (() => {
          const el = document.querySelector('#session-mode-pill .mode-pill-label-short');
          return el ? getComputedStyle(el).display !== 'none' : false;
        })(),
        shortText: document.querySelector('#session-mode-pill .mode-pill-label-short')?.innerText || '',
        overflowX: document.documentElement.scrollWidth > 392,
        clipped: Array.from(document.querySelectorAll('.navbar a, .navbar button, #session-mode-pill'))
          .filter(el => { const r = el.getBoundingClientRect(); return r.width > 0 && r.height > 0 && (r.right > 391 || r.left < -1); })
          .map(el => el.id || el.innerText)
      })`);
      assert.equal(mob.shortPillVisible, true, `${route} mobile short pill should be visible`);
      assert.equal(mob.shortText, "E2E Encrypted", `${route} mobile pill text unexpected: ${mob.shortText}`);
      assert.equal(mob.overflowX, false, `${route} mobile overflow`);
      assert.deepEqual(mob.clipped, [], `${route} mobile clipped nav items: ${mob.clipped}`);
      console.log(`[paste-e2e] ${route} desktop+mobile OK (${desk.badge})`);
    }

    // 2. Verify /editor E2E flow: edit -> save -> banner + commandAlias priority -> re-save cumulative diff -> delete 0x02 -> 404
    const editorUrl = `${web.baseUrl}/editor#p=${editorPaste.id}.${editorPaste.keyB64}&relay=${relayParam}`;
    await nav(editorUrl, 1440, 900);
    const addAndSave = async (permKey) => evalJs(`(async () => {
      document.querySelector('button[data-select-group="vip"]')?.click();
      await new Promise(r => setTimeout(r, 150));
      const inp = document.getElementById('dock-key');
      inp.value = ${JSON.stringify(permKey)};
      inp.dispatchEvent(new Event('input', { bubbles: true }));
      document.getElementById('btn-dock-add')?.click();
      await new Promise(r => setTimeout(r, 150));
      document.getElementById('btn-save-editor')?.click();
      let text = '';
      let cmd = '';
      for (let i = 0; i < 30; i++) {
        await new Promise(r => setTimeout(r, 120));
        const m = document.getElementById('modal-root');
        if (m && !m.classList.contains('hidden')) {
          text = m.innerText || '';
          cmd = document.getElementById('save-primary-cmd')?.value || '';
          if (cmd.includes('p1_')) break;
        }
      }
      const readyChip = document.querySelector('.save-ready-chip')?.innerText || '';
      const speditBtn = document.getElementById('btn-download-spedit')?.innerText || '';
      document.getElementById('modal-close-btn')?.click();
      await new Promise(r => setTimeout(r, 100));
      return { text, cmd, readyChip, speditBtn };
    })()`);

    const save1 = await addAndSave("e2e.first");
    assert.match(save1.text, /AES-256-GCM/);
    assert.match(save1.text, /1 hour/);
    assert.match(save1.text, /zero-knowledge/i);
    assert.match(save1.cmd, /^\/stonyperms applyedits p1_[A-Za-z0-9_-]+\.[A-Za-z0-9_-]{43}$/);
    assert.match(save1.readyChip, /Saved \(1 edit\) — ready to paste in-game/);
    assert.match(save1.speditBtn, /\.spedit Backup/);

    const save2 = await addAndSave("e2e.second");
    assert.match(save2.readyChip, /Saved \(2 edits\) — ready to paste in-game/);
    const match = save2.cmd.match(/p1_([A-Za-z0-9_-]+)\.([A-Za-z0-9_-]{43})$/);
    assert.ok(match, `unexpected save2 cmd: ${save2.cmd}`);
    const [, applyId, applyKeyB64] = match;

    const getResp = await fetch(`${relayOrigin}/v1/pastes/${applyId}`);
    assert.equal(getResp.status, 200);
    const rawEnv = new Uint8Array(await getResp.arrayBuffer());
    const decrypted = JSON.parse(await sp1e.openSp1eEnvelope(rawEnv, sp1e.decodeStrictPasteKey(applyKeyB64), 0x02, 1024 * 1024));
    const vipNodes = decrypted.groups.find((g) => g.name === "vip").nodes.map((n) => n.key);
    assert.ok(vipNodes.includes("e2e.first"), "cumulative diff lost first edit!");
    assert.ok(vipNodes.includes("e2e.second"), "second edit missing!");

    const delResp = await fetch(`${relayOrigin}/v1/pastes/${applyId}`, { method: "DELETE" });
    assert.equal(delResp.status, 204);
    const goneResp = await fetch(`${relayOrigin}/v1/pastes/${applyId}`);
    assert.equal(goneResp.status, 404);
    console.log("[paste-e2e] /editor save + commandAlias + cumulative diff + DELETE->404 OK");

    // 3. Verify mobile /editor layout with E2E badge
    await nav(editorUrl, 390, 844);
    const edMob = await evalJs(`({
      overflowX: document.documentElement.scrollWidth > 392,
      inlineBadge: document.querySelector('.e2e-inline')?.innerText || '',
      clipped: Array.from(document.querySelectorAll('.navbar a, .navbar button, #session-mode-pill'))
        .filter(el => { const r = el.getBoundingClientRect(); return r.width > 0 && r.height > 0 && (r.right > 391 || r.left < -1); })
        .map(el => el.id || el.innerText)
    })`);
    assert.equal(edMob.overflowX, false, "editor mobile overflow");
    assert.ok(edMob.inlineBadge.includes(expectedSubpath));
    assert.deepEqual(edMob.clipped, [], `editor mobile clipped nav: ${edMob.clipped}`);

    // 4. Verify expired (404) & tampered/wrong-key decryption error banners
    const consoleBeforeNeg = consoleErrors.length;
    await nav(`${web.baseUrl}/editor#p=DeletedOrMissing.${editorPaste.keyB64}&relay=${relayParam}`, 1440, 900);
    const err404 = await evalJs(`document.querySelector('.session-error-banner')?.innerText || ''`);
    assert.match(err404, /expired/i);
    assert.match(err404, /Run \/sp editor again in-game/i);

    const wrongKey = sp1e.bytesToBase64Url(webcrypto.getRandomValues(new Uint8Array(32)));
    await nav(`${web.baseUrl}/editor#p=${editorPaste.id}.${wrongKey}&relay=${relayParam}`, 1440, 900);
    const errDecrypt = await evalJs(`document.querySelector('.session-error-banner')?.innerText || ''`);
    assert.match(errDecrypt, /decrypt/i);
    assert.match(errDecrypt, /Run \/sp editor again in-game/i);
    console.log("[paste-e2e] 404 expired + invalid-key decrypt error banners OK");

    ws.close();
    assert.deepEqual(jsExceptions, [], `Uncaught JS exceptions: ${jsExceptions.join("\n")}`);
    // Ignore the expected 404 resource log generated by the negative expired-link test.
    const unexpectedConsole = consoleErrors.slice(0, consoleBeforeNeg);
    assert.deepEqual(unexpectedConsole, [], `Unexpected console errors: ${unexpectedConsole.join("\n")}`);

    console.log("[paste-e2e] PASS: Live Go relay + headless Chromium SP1E E2E verified cleanly!");
  } finally {
    chrome.kill("SIGKILL");
    relayProc.kill("SIGTERM");
    web.server.close();
    fs.rmSync(tmpDir, { recursive: true, force: true });
  }
}

main().catch((err) => {
  console.error("[paste-e2e] FAIL:", err.stack || err.message || err);
  process.exit(1);
});
