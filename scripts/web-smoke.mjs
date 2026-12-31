#!/usr/bin/env node
/**
 * Headless Chromium (CDP) visual & runtime smoke test for StonyPermsWeb.
 *
 * Zero external npm dependencies (Node 22+ built-in WebSocket + http).
 * Serves `web/` locally with a mock `/v1/editor/sessions/*` API (or tests an
 * existing live Gate/Velocity URL via `--url`), drives real headless Chromium,
 * asserts zero JS runtime exceptions, zero console errors, zero failed asset
 * requests, exercises the Editor + Wiki + Demo flows, and captures desktop and
 * mobile screenshots for visual inspection.
 *
 * Usage:
 *   node scripts/web-smoke.mjs [--url http://127.0.0.1:8737] [--screenshots /tmp/sp-web-shots]
 */

import fs from "node:fs";
import http from "node:http";
import net from "node:net";
import os from "node:os";
import path from "node:path";
import { spawn } from "node:child_process";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(__dirname, "..");
const WEB_DIR = path.join(REPO_ROOT, "web");

function parseArgs(argv) {
  const out = { url: "", session: "smoke-session", addPerm: "smoke.web.e2e", screenshots: "" };
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === "--url" && argv[i + 1]) {
      out.url = argv[++i];
    } else if (argv[i] === "--session" && argv[i + 1]) {
      out.session = argv[++i];
    } else if (argv[i] === "--add-perm" && argv[i + 1]) {
      out.addPerm = argv[++i];
    } else if (argv[i] === "--screenshots" && argv[i + 1]) {
      out.screenshots = argv[++i];
    } else if (argv[i] === "-h" || argv[i] === "--help") {
      console.log("usage: node scripts/web-smoke.mjs [--url BASE_URL] [--session TOKEN] [--add-perm NODE] [--screenshots DIR]");
      process.exit(0);
    } else {
      throw new Error(`Unknown argument: ${argv[i]}`);
    }
  }
  return out;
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
  throw new Error("No Chromium/Chrome binary found (set CHROME_BIN or install Chromium)");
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

const MIME = {
  ".html": "text/html; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".js": "application/javascript; charset=utf-8",
  ".svg": "image/svg+xml",
  ".json": "application/json; charset=utf-8",
  ".png": "image/png",
};

function startMockWebServer() {
  const savedBodies = [];
  const server = http.createServer((req, res) => {
    const urlObj = new URL(req.url, "http://127.0.0.1");
    const p = urlObj.pathname;

    if (p === "/v1/editor/sessions/smoke-session" && req.method === "GET") {
      res.writeHead(200, { "Content-Type": "application/json" });
      res.end(
        JSON.stringify({
          type: "editor",
          sessionToken: "smoke-session",
          liveSave: true,
          revision: 7,
          serverName: "web-smoke",
          groups: [
            { name: "default", weight: 0, displayName: "Member", nodes: [], parents: [], prefixes: [], suffixes: [], meta: {} },
            {
              name: "vip",
              weight: 50,
              displayName: "VIP",
              nodes: [{ key: "stonyperms.admin", value: true }],
              parents: [{ group: "default" }],
              prefixes: [{ priority: 50, value: "&#FF55AA★ [VIP] " }],
              suffixes: [],
              meta: {},
            },
          ],
          users: [
            {
              uuid: "08a81372-2cab-35ca-8e0c-4b515078fc48",
              username: "SmokePlayer",
              primaryGroup: "vip",
              parents: [{ group: "vip" }],
              nodes: [],
              prefixes: [],
              suffixes: [],
              meta: {},
            },
          ],
          tracks: [{ name: "donors", groups: ["default", "vip"] }],
          knownPermissions: ["stonyperms.admin", "stonyperms.write", "worldedit.wand"],
        }),
      );
      return;
    }

    if (p === "/v1/editor/sessions/smoke-session/save" && req.method === "POST") {
      let raw = "";
      req.on("data", (c) => (raw += c));
      req.on("end", () => {
        savedBodies.push(raw);
        res.writeHead(200, { "Content-Type": "application/json" });
        res.end(JSON.stringify({ ok: true, revision: 8, groupsUpdated: 1, tracksUpdated: 0, usersUpdated: 0, diff: ["+ group:vip perm smoke.web.e2e=true"] }));
      });
      return;
    }

    const isSpaRoute =
      p === "/" ||
      p === "/editor" || p === "/editor/" ||
      p === "/verbose" || p === "/verbose/" ||
      p === "/tree" || p === "/tree/" ||
      p === "/wiki" || p === "/wiki/" ||
      /^\/wiki\/[^/.]+\/?$/.test(p);
    let rel = isSpaRoute ? "index.html" : p.replace(/^\/+/, "");
    const full = path.resolve(WEB_DIR, rel);
    if (!full.startsWith(WEB_DIR) || !fs.existsSync(full) || fs.statSync(full).isDirectory()) {
      res.writeHead(404);
      res.end("not found");
      return;
    }
    const ext = path.extname(full);
    res.writeHead(200, { "Content-Type": MIME[ext] || "application/octet-stream" });
    fs.createReadStream(full).pipe(res);
  });

  return new Promise((resolve) => {
    server.listen(0, "127.0.0.1", () => {
      resolve({ server, baseUrl: `http://127.0.0.1:${server.address().port}`, savedBodies });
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
    } catch {
      // retry
    }
    await new Promise((r) => setTimeout(r, 150));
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
        const list = this.handlers.get(msg.method) || [];
        for (const fn of list) fn(msg.params);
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
  const args = parseArgs(process.argv.slice(2));
  const chromeBin = findChromeBinary();
  let mock = null;
  let baseUrl = args.url.replace(/\/+$/, "");
  if (!baseUrl) {
    mock = await startMockWebServer();
    baseUrl = mock.baseUrl;
  }

  const cdpPort = await freePort();
  const userDataDir = fs.mkdtempSync(path.join(os.tmpdir(), "sp-web-chrome-"));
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
    const wsUrl = await waitForDevTools(cdpPort);
    const ws = new WebSocket(wsUrl);
    await new Promise((resolve, reject) => {
      ws.addEventListener("open", resolve, { once: true });
      ws.addEventListener("error", reject, { once: true });
    });

    const cdp = new CdpClient(ws);
    const consoleErrors = [];
    const jsExceptions = [];
    const failedRequests = [];

    cdp.on("Runtime.consoleAPICalled", (p) => {
      if (p.type === "error") {
        consoleErrors.push((p.args || []).map((a) => a.value ?? a.description ?? "").join(" "));
      }
    });
    cdp.on("Runtime.exceptionThrown", (p) => {
      jsExceptions.push(p.exceptionDetails?.exception?.description || p.exceptionDetails?.text || "unknown exception");
    });
    cdp.on("Network.responseReceived", (p) => {
      if (p.response && p.response.status >= 400 && p.response.url.startsWith(baseUrl)) {
        failedRequests.push(`${p.response.status} ${p.response.url}`);
      }
    });

    await cdp.send("Page.enable");
    await cdp.send("Runtime.enable");
    await cdp.send("Network.enable");

    async function navigateAndSettle(url, width, height) {
      await cdp.send("Emulation.setDeviceMetricsOverride", {
        width,
        height,
        deviceScaleFactor: 1,
        mobile: width < 600,
      });
      await cdp.send("Page.navigate", { url });
      await new Promise((r) => setTimeout(r, 1200));
    }

    async function evalJs(expression) {
      const res = await cdp.send("Runtime.evaluate", { expression, returnByValue: true, awaitPromise: true });
      if (res.exceptionDetails) {
        const desc = res.exceptionDetails.exception?.description || res.exceptionDetails.text;
        throw new Error(`Eval error: ${desc}`);
      }
      return res.result?.value;
    }

    // 1. Desktop landing + interactive Wiki, Verbose Demo, Permission Tree Demo
    await navigateAndSettle(`${baseUrl}/`, 1440, 900);
    const homeInfo = await evalJs(`({
      title: document.title,
      bodyLen: (document.body.innerText || '').trim().length,
      brokenImages: Array.from(document.images).filter(i => !i.complete || i.naturalWidth === 0).map(i => i.src),
      overflowX: document.documentElement.scrollWidth > window.innerWidth + 2
    })`);
    console.log("[web-smoke] Home:", JSON.stringify(homeInfo));
    if (homeInfo.bodyLen < 50) throw new Error("Home page rendered empty body");
    if (homeInfo.brokenImages.length > 0) throw new Error(`Broken images: ${homeInfo.brokenImages.join(", ")}`);

    // Interactive navigation: Wiki
    const wikiRes = await evalJs(`(async () => {
      const link = document.querySelector('a[data-route="/wiki"]');
      if (!link) throw new Error('Wiki nav link missing');
      link.click();
      await new Promise(r => setTimeout(r, 250));
      return {
        links: document.querySelectorAll('.wiki-link').length,
        articleLen: (document.querySelector('.wiki-article')?.innerText || '').trim().length
      };
    })()`);
    console.log("[web-smoke] Wiki:", JSON.stringify(wikiRes));
    if (wikiRes.links < 3 || wikiRes.articleLen < 50) throw new Error("Wiki view failed to render interactively");

    // Interactive navigation: Verbose Viewer Demo (with caller origin + expandable stack trace)
    const verboseRes = await evalJs(`(async () => {
      document.getElementById('btn-tools-menu')?.click();
      await new Promise(r => setTimeout(r, 100));
      document.querySelector('a[data-route="/verbose"]')?.click();
      await new Promise(r => setTimeout(r, 200));
      document.getElementById('btn-verbose-demo')?.click();
      await new Promise(r => setTimeout(r, 250));
      const rows = document.querySelectorAll('.verbose-row').length;
      const origins = document.querySelectorAll('.verbose-origin').length;
      document.querySelector('.verbose-row')?.click();
      await new Promise(r => setTimeout(r, 100));
      const stackFrames = document.querySelectorAll('.verbose-stack li').length;
      return { rows, origins, stackFrames };
    })()`);
    console.log("[web-smoke] Verbose Demo:", JSON.stringify(verboseRes));
    if (verboseRes.rows < 1 || verboseRes.origins < 1 || verboseRes.stackFrames < 1) {
      throw new Error(`Verbose Viewer demo missing rows/origins/stackFrames: ${JSON.stringify(verboseRes)}`);
    }

    // Interactive navigation: Permission Tree Demo (with per-player color-coded results + filter)
    const treeRes = await evalJs(`(async () => {
      document.getElementById('btn-tools-menu')?.click();
      await new Promise(r => setTimeout(r, 100));
      document.querySelector('a[data-route="/tree"]')?.click();
      await new Promise(r => setTimeout(r, 200));
      document.getElementById('btn-tree-demo')?.click();
      await new Promise(r => setTimeout(r, 250));
      const rows = document.querySelectorAll('.tree-row').length;
      const trueRows = document.querySelectorAll('.tree-val-true').length;
      const falseRows = document.querySelectorAll('.tree-val-false').length;
      const hasPlayer = (document.querySelector('.tree-target-pill')?.innerText || '').includes('DemoVIP');
      document.querySelector('[data-tree-res-filter="true"]')?.click();
      await new Promise(r => setTimeout(r, 120));
      const filteredFalseRows = document.querySelectorAll('.tree-val-false').length;
      document.querySelector('[data-tree-res-filter="all"]')?.click();
      return { rows, trueRows, falseRows, hasPlayer, filteredFalseRows };
    })()`);
    console.log("[web-smoke] Tree Demo:", JSON.stringify(treeRes));
    if (treeRes.rows < 1 || treeRes.trueRows < 1 || treeRes.falseRows < 1 || !treeRes.hasPlayer || treeRes.filteredFalseRows !== 0) {
      throw new Error(`Permission Tree demo color-coding/filter check failed: ${JSON.stringify(treeRes)}`);
    }

    // 2. Live Editor E2E: select group vip -> add permission -> click Save -> verify live apply
    await navigateAndSettle(`${baseUrl}/editor?session=${encodeURIComponent(args.session)}`, 1440, 900);
    const editorInfo = await evalJs(`({
      hasVip: Boolean(document.querySelector('button[data-select-group="vip"]')),
      hasBody: (document.body.innerText || '').trim().length,
      overflowX: document.documentElement.scrollWidth > window.innerWidth + 2
    })`);
    console.log("[web-smoke] Editor:", JSON.stringify(editorInfo));
    if (editorInfo.hasBody < 50 || !editorInfo.hasVip) throw new Error("Editor page failed to load vip group");

    const liveSaveRes = await evalJs(`(async () => {
      const vipBtn = document.querySelector('button[data-select-group="vip"]');
      if (!vipBtn) throw new Error('vip group button missing');
      vipBtn.click();
      await new Promise(r => setTimeout(r, 200));

      const dockKey = document.getElementById('dock-key');
      if (!dockKey) throw new Error('#dock-key input missing after selecting vip');
      dockKey.value = ${JSON.stringify(args.addPerm)};
      dockKey.dispatchEvent(new Event('input', { bubbles: true }));
      await new Promise(r => setTimeout(r, 100));

      const addBtn = document.getElementById('btn-dock-add');
      if (!addBtn) throw new Error('#btn-dock-add missing');
      addBtn.click();
      await new Promise(r => setTimeout(r, 250));

      const addedInDom = document.body.innerText.includes(${JSON.stringify(args.addPerm)});
      const dirtyVisible = document.body.innerText.includes('unsaved edit');

      const saveBtn = document.getElementById('btn-save-editor');
      if (!saveBtn) throw new Error('#btn-save-editor missing');
      saveBtn.click();

      // Poll up to 5s for live-save modal confirmation
      let modalText = '';
      for (let i = 0; i < 25; i++) {
        await new Promise(r => setTimeout(r, 200));
        const m = document.getElementById('modal-root');
        if (m && !m.classList.contains('hidden')) {
          modalText = (m.innerText || '').trim();
          if (modalText.includes('Applied live') || modalText.includes('Live save failed')) break;
        }
      }
      return { addedInDom, dirtyVisible, modalText };
    })()`);
    console.log("[web-smoke] Live-Save E2E:", JSON.stringify({
      addedInDom: liveSaveRes.addedInDom,
      dirtyVisible: liveSaveRes.dirtyVisible,
      applied: liveSaveRes.modalText.includes("Applied live"),
    }));
    if (!liveSaveRes.addedInDom) throw new Error(`Added permission ${args.addPerm} not shown in editor DOM`);
    if (!liveSaveRes.dirtyVisible) throw new Error("Dirty edit counter did not appear after adding node");
    if (!liveSaveRes.modalText.includes("Applied live")) {
      throw new Error(`Live save did not confirm apply; modal text: ${liveSaveRes.modalText}`);
    }
    if (mock) {
      if (mock.savedBodies.length !== 1) throw new Error(`Expected 1 POST /save to mock, got ${mock.savedBodies.length}`);
      const parsed = JSON.parse(mock.savedBodies[0]);
      const vipGroup = (parsed.groups || []).find((g) => g.name === "vip");
      if (!vipGroup || !(vipGroup.nodes || []).some((n) => n.key === args.addPerm && n.value === true)) {
        throw new Error(`Mock /save payload missing ${args.addPerm}=true on vip: ${mock.savedBodies[0]}`);
      }
    }
    if (args.screenshots) {
      fs.mkdirSync(args.screenshots, { recursive: true });
      const deskShot = await cdp.send("Page.captureScreenshot", { format: "png" });
      fs.writeFileSync(path.join(args.screenshots, "web-editor-desktop.png"), Buffer.from(deskShot.data, "base64"));
    }

    // 2b. Desktop Wiki E2E crawl + clean URL routing + legacy redirect + interactive components (1440x900)
    await navigateAndSettle(`${baseUrl}/wiki/group-commands`, 1440, 900);
    const directWiki = await evalJs(`({
      pathname: window.location.pathname,
      hash: window.location.hash,
      heading: (document.querySelector('.wiki-header h1')?.innerText || '').trim(),
      brokenImages: Array.from(document.images).filter(i => !i.complete || i.naturalWidth === 0).map(i => i.src)
    })`);
    console.log("[web-smoke] Direct /wiki/group-commands:", JSON.stringify(directWiki));
    if (directWiki.pathname !== "/wiki/group-commands" || directWiki.hash !== "") {
      throw new Error(`Direct wiki URL mutated unexpectedly: ${JSON.stringify(directWiki)}`);
    }
    if (!directWiki.heading.toLowerCase().includes("group")) {
      throw new Error(`Direct /wiki/group-commands rendered wrong heading: ${directWiki.heading}`);
    }
    if (directWiki.brokenImages.length > 0) {
      throw new Error(`Broken images on /wiki/group-commands: ${directWiki.brokenImages.join(", ")}`);
    }

    // Legacy hash bookmark must still resolve and canonicalize to clean /wiki/<slug>#<section>
    await navigateAndSettle(`${baseUrl}/wiki#/wiki/group-commands`, 1440, 900);
    const legacyWiki = await evalJs(`({
      pathname: window.location.pathname,
      hash: window.location.hash,
      heading: (document.querySelector('.wiki-header h1')?.innerText || '').trim()
    })`);
    console.log("[web-smoke] Legacy #/wiki canonicalized:", JSON.stringify(legacyWiki));
    if (legacyWiki.pathname !== "/wiki/group-commands" || legacyWiki.hash !== "") {
      throw new Error(`Legacy /wiki#/wiki/group-commands did not canonicalize: ${JSON.stringify(legacyWiki)}`);
    }

    await navigateAndSettle(`${baseUrl}/wiki`, 1440, 900);
    if (args.screenshots) {
      fs.mkdirSync(args.screenshots, { recursive: true });
      const shot = await cdp.send("Page.captureScreenshot", { format: "png" });
      fs.writeFileSync(path.join(args.screenshots, "wiki-desktop-home.png"), Buffer.from(shot.data, "base64"));
    }

    const wikiAudit = await evalJs(`(async () => {
      const docs = window.STONYPERMS_WIKI || [];
      const slugs = new Set(docs.map(d => d.slug));
      const brokenLinks = [];
      let totalLinks = 0;

      for (const d of docs) {
        const btn = document.querySelector(\`[data-wiki-slug="\${d.slug}"]\`);
        if (!btn) throw new Error('Missing sidebar link for wiki slug: ' + d.slug);
        btn.click();
        await new Promise(r => setTimeout(r, 40));
        const wantPath = d.slug === 'home' ? '/wiki' : '/wiki/' + d.slug;
        if (window.location.pathname !== wantPath || window.location.hash !== '') {
          throw new Error('URL did not update cleanly for slug ' + d.slug + ': ' + window.location.pathname + window.location.hash);
        }
        if (document.documentElement.scrollWidth > window.innerWidth + 2) {
          throw new Error('Desktop wiki page overflowX on slug: ' + d.slug);
        }
        document.querySelectorAll('.wiki-article a[href^="/wiki/"], .wiki-article a[href^="#/wiki/"]').forEach(a => {
          totalLinks++;
          const href = a.getAttribute('href');
          if (href.startsWith('#/wiki/')) {
            brokenLinks.push(d.slug + ' uses legacy hash href: ' + href);
            return;
          }
          const target = href.slice(6).split('?')[0].split('#')[0];
          if (!slugs.has(target)) brokenLinks.push(d.slug + ' -> ' + target);
        });
      }

      // Click a heading anchor button and verify clean /wiki/<slug>#<section> URL
      document.querySelector('[data-wiki-slug="group-commands"]')?.click();
      await new Promise(r => setTimeout(r, 60));
      const anchorBtn = document.querySelector('.wiki-article .wiki-anchor');
      if (!anchorBtn) throw new Error('Missing heading anchor button on group-commands');
      anchorBtn.click();
      await new Promise(r => setTimeout(r, 40));
      const anchorUrl = window.location.pathname + window.location.hash;
      if (!new RegExp('^/wiki/group-commands#[a-z0-9-]+$').test(anchorUrl)) {
        throw new Error('Section anchor URL not clean: ' + anchorUrl);
      }

      return { pageCount: docs.length, totalLinks, brokenLinks, anchorUrl };
    })()`);
    console.log("[web-smoke] Wiki Crawl:", JSON.stringify(wikiAudit));
    if (wikiAudit.pageCount < 15) throw new Error(`Expected >= 15 wiki pages, got ${wikiAudit.pageCount}`);
    if (wikiAudit.brokenLinks.length > 0) {
      throw new Error(`Broken internal wiki links: ${wikiAudit.brokenLinks.join(", ")}`);
    }

    // Quick Start platform tab persistence + screenshot (switch to NeoForge, verify persists to Configuration!)
    await evalJs(`(async () => {
      document.querySelector('[data-wiki-slug="quick-start"]')?.click();
      await new Promise(r => setTimeout(r, 120));
      document.querySelector('.wiki-tab-btn[data-tab="neoforge"]')?.click();
      await new Promise(r => setTimeout(r, 100));
    })()`);
    if (args.screenshots) {
      const shot = await cdp.send("Page.captureScreenshot", { format: "png" });
      fs.writeFileSync(path.join(args.screenshots, "wiki-desktop-quickstart.png"), Buffer.from(shot.data, "base64"));
    }

    const tabPersist = await evalJs(`(async () => {
      document.querySelector('[data-wiki-slug="configuration"]')?.click();
      await new Promise(r => setTimeout(r, 120));
      const activeTab = document.querySelector('.wiki-tabs[data-tab-group="platform"] .wiki-tab-btn.active')?.dataset.tab || '';
      const hasCopyBtn = document.querySelectorAll('.wiki-copy-btn').length;
      const tocLinks = document.querySelectorAll('#wiki-toc-list .wiki-toc-link').length;
      return { activeTab, hasCopyBtn, tocLinks };
    })()`);
    console.log("[web-smoke] Wiki Tabs/TOC:", JSON.stringify(tabPersist));
    if (tabPersist.activeTab !== "neoforge") throw new Error(`Platform tab did not persist to Configuration: ${tabPersist.activeTab}`);
    if (tabPersist.hasCopyBtn < 1 || tabPersist.tocLinks < 2) throw new Error(`Missing copy buttons or TOC links: ${JSON.stringify(tabPersist)}`);
    if (args.screenshots) {
      const shot = await cdp.send("Page.captureScreenshot", { format: "png" });
      fs.writeFileSync(path.join(args.screenshots, "wiki-desktop-config.png"), Buffer.from(shot.data, "base64"));
    }

    // Command page filter + HTTP API page + Full-Text Search (Ctrl+K)
    await evalJs(`(async () => {
      document.querySelector('[data-wiki-slug="user-commands"]')?.click();
      await new Promise(r => setTimeout(r, 120));
    })()`);
    if (args.screenshots) {
      const shot = await cdp.send("Page.captureScreenshot", { format: "png" });
      fs.writeFileSync(path.join(args.screenshots, "wiki-desktop-commands.png"), Buffer.from(shot.data, "base64"));
    }

    const searchTest = await evalJs(`(async () => {
      document.getElementById('btn-global-search')?.click();
      await new Promise(r => setTimeout(r, 120));
      const inp = document.getElementById('global-search-input');
      inp.value = 'neoforge-synced';
      inp.dispatchEvent(new Event('input', { bubbles: true }));
      await new Promise(r => setTimeout(r, 100));
      const hits = Array.from(document.querySelectorAll('#global-search-results .dropdown-item')).map(el => el.innerText.trim());
      return { hitCount: hits.length, firstHit: hits[0] || '' };
    })()`);
    console.log("[web-smoke] Full-Text Search:", JSON.stringify(searchTest));
    if (searchTest.hitCount < 1) throw new Error("Full-text search for 'neoforge-synced' returned 0 hits");
    if (args.screenshots) {
      const shot = await cdp.send("Page.captureScreenshot", { format: "png" });
      fs.writeFileSync(path.join(args.screenshots, "wiki-desktop-search.png"), Buffer.from(shot.data, "base64"));
    }
    await evalJs(`document.getElementById('modal-close-btn')?.click()`);

    // 3. Mobile viewport checks (390x844) across Home, Download Modal, Wiki, Tree Demo (with DEMO pill), & Editor
    const mobileWidth = 390;
    const checkMobileLayout = async (label, shotName) => {
      const info = await evalJs(`({
        bodyLen: (document.body.innerText || '').trim().length,
        viewportWidth: window.innerWidth,
        overflowX: document.documentElement.scrollWidth > ${mobileWidth} + 2,
        clippedNavItems: Array.from(document.querySelectorAll('.navbar a, .navbar button'))
          .filter(el => {
            const r = el.getBoundingClientRect();
            return r.width > 0 && r.height > 0 && (r.right > ${mobileWidth} + 1 || r.left < -1);
          })
          .map(el => (el.innerText || el.title || el.id || 'nav-item').trim())
      })`);
      console.log(`[web-smoke] Mobile (${label}):`, JSON.stringify(info));
      if (args.screenshots && shotName) {
        fs.mkdirSync(args.screenshots, { recursive: true });
        const shot = await cdp.send("Page.captureScreenshot", { format: "png" });
        fs.writeFileSync(path.join(args.screenshots, shotName), Buffer.from(shot.data, "base64"));
      }
      if (info.overflowX) throw new Error(`Mobile (${label}) has horizontal page overflow`);
      if (info.clippedNavItems.length > 0) {
        throw new Error(`Mobile (${label}) navbar items clipped: ${info.clippedNavItems.join(", ")}`);
      }
      return info;
    };

    await navigateAndSettle(`${baseUrl}/`, mobileWidth, 844);
    await checkMobileLayout("home", "mobile-home.png");

    // Mobile Download Modal (verify inline <code> is NOT block-stacked!)
    const dlCheck = await evalJs(`(async () => {
      document.getElementById('nav-download')?.click();
      await new Promise(r => setTimeout(r, 200));
      const inlineDisplays = Array.from(document.querySelectorAll('.dl-card p code')).map(el => getComputedStyle(el).display);
      return { open: !document.getElementById('modal-root')?.classList.contains('hidden'), inlineDisplays };
    })()`);
    if (!dlCheck.open) throw new Error("Download modal did not open on mobile");
    if (dlCheck.inlineDisplays.some((d) => d === "block")) {
      throw new Error(`Download modal inline <code> rendered as block: ${dlCheck.inlineDisplays.join(", ")}`);
    }
    await checkMobileLayout("download-modal", "mobile-download.png");
    await evalJs(`document.getElementById('modal-close-btn')?.click()`);

    // Mobile Wiki (article must be immediately visible above the fold, sidebar collapsed by default)
    await navigateAndSettle(`${baseUrl}/wiki`, mobileWidth, 844);
    const wikiMob = await evalJs(`(() => {
      const art = document.querySelector('.wiki-article');
      const r = art ? art.getBoundingClientRect() : { top: 9999, height: 0 };
      const sb = document.querySelector('.wiki-sidebar');
      return { articleTop: Math.round(r.top), articleHeight: Math.round(r.height), sidebarDisplay: sb ? getComputedStyle(sb).display : 'none' };
    })()`);
    console.log("[web-smoke] Mobile Wiki metrics:", JSON.stringify(wikiMob));
    if (wikiMob.articleTop > 200 || wikiMob.sidebarDisplay !== "none") {
      throw new Error(`Mobile Wiki article pushed down or sidebar uncollapsed: ${JSON.stringify(wikiMob)}`);
    }
    await checkMobileLayout("wiki", "mobile-wiki.png");
    await navigateAndSettle(`${baseUrl}/wiki/quick-start`, mobileWidth, 844);
    await checkMobileLayout("wiki-quickstart", "mobile-wiki-quickstart.png");

    // Mobile Permission Tree Demo (exercises visible DEMO pill in navbar!)
    await navigateAndSettle(`${baseUrl}/tree`, mobileWidth, 844);
    await evalJs(`(async () => { document.getElementById('btn-tree-demo')?.click(); await new Promise(r => setTimeout(r, 250)); })()`);
    await checkMobileLayout("tree-demo", "mobile-tree.png");

    // Mobile Editor with group selected (exercises mobile card rows + grid Add Dock + LIVE SESSION pill!)
    await navigateAndSettle(`${baseUrl}/editor?session=${encodeURIComponent(args.session)}`, mobileWidth, 844);
    await evalJs(`(async () => {
      document.querySelector('button[data-select-group="vip"]')?.click();
      await new Promise(r => setTimeout(r, 250));
    })()`);
    const edMob = await evalJs(`(() => {
      const sb = document.querySelector('.editor-sidebar');
      return { sidebarDisplay: sb ? getComputedStyle(sb).display : 'none' };
    })()`);
    if (edMob.sidebarDisplay !== "none") {
      throw new Error(`Mobile Editor sidebar stayed open after selecting vip: ${JSON.stringify(edMob)}`);
    }
    await checkMobileLayout("editor", "mobile-editor.png");
    await evalJs(`window.scrollTo(0, document.body.scrollHeight)`);
    await new Promise((r) => setTimeout(r, 150));
    await checkMobileLayout("editor-dock", "mobile-editor-dock.png");

    ws.close();

    if (jsExceptions.length > 0) throw new Error(`Uncaught JS exceptions:\n${jsExceptions.join("\n")}`);
    if (consoleErrors.length > 0) throw new Error(`Console errors:\n${consoleErrors.join("\n")}`);
    if (failedRequests.length > 0) throw new Error(`Failed HTTP asset requests:\n${failedRequests.join("\n")}`);

    console.log("[web-smoke] PASS: StonyPermsWeb rendered cleanly (0 JS exceptions, 0 console errors, 0 failed assets)");
  } finally {
    chrome.kill("SIGKILL");
    fs.rmSync(userDataDir, { recursive: true, force: true });
    if (mock) mock.server.close();
  }
}

main().catch((err) => {
  console.error("[web-smoke] FAIL:", err.message || err);
  process.exit(1);
});
