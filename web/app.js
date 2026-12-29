(() => {
  'use strict';

  const STATE = {
    route: '/',
    wikiSlug: 'home',
    mode: 'none', // 'none' | 'demo' | 'live' | 'portable'
    apiBase: '',
    sessionToken: '',
    pasteRelay: '',
    pasteMode: false,
    lastPasteSavedDirtyCount: null,
    sessionError: null, // { route, title, detail, recovery }
    editor: null,
    baseline: null,
    selected: null, // { type: 'group'|'user', id: string }
    expandedSections: { tracks: true, groups: true, users: true },
    expandedTracks: {},
    sidebarQuery: '',
    nodesFilter: '',
    nodeTypeFilter: 'ALL', // 'ALL' | 'PERMISSION' | 'INHERITANCE' | 'AFFIX' | 'META'
    showInherited: false,
    sortBy: 'default', // 'default' | 'key' | 'value' | 'expiry' | 'contexts'
    sortDir: 1,
    checkedRows: new Set(),
    dirtyCount: 0,
    deletedGroups: new Set(),
    deletedTracks: new Set(),
    deletedUsers: new Set(),
    pendingTrackModal: '',
    addForm: {
      type: 'PERMISSION',
      key: '',
      metaKey: '',
      priority: '0',
      value: true,
      expiry: '',
      contexts: {}
    },
    acIndex: -1,
    acOpen: false,
    verbose: null,
    verboseFilter: '',
    verboseExclude: { true: false, false: false, undefined: false },
    verboseExpanded: new Set(),
    tree: null,
    treeFilter: '',
    treeResultFilter: 'all', // 'all' | 'true' | 'false' | 'undefined'
    treeCollapsed: new Set(),
    mobileWikiOpen: false,
    wikiFilter: '',
    wikiPlatform: (() => { try { return localStorage.getItem('stonyperms_wiki_platform') || 'paper'; } catch { return 'paper'; } })(),
    homePlatform: (() => {
      try {
        const raw = (new URLSearchParams(window.location.search).get('platform') || '').trim().toLowerCase();
        if (raw === 'pumpkin' || raw === 'pumpkinmc') return 'pumpkin';
        if (raw === 'gate') return 'gate';
        if (raw === 'velocity') return 'velocity';
        if (raw === 'paper' || raw === 'folia') return 'paper';
        if (raw === 'fabric' || raw === 'quilt') return 'fabric';
        if (raw === 'neoforge') return 'neoforge';
      } catch {}
      return 'gate';
    })(),
    wikiSection: '',
    wikiCmdFilter: '',
    lastWikiSlug: '',
    mobileSidebarOpen: false
  };

  function detectBasePath() {
    const p = window.location.pathname || '/';
    const wikiMatch = p.match(/^(.*)\/wiki(?:\/.*)?$/);
    if (wikiMatch) return (wikiMatch[1] || '/').replace(/\/?$/, '/');
    for (const suffix of ['/editor', '/verbose', '/tree', '/index.html', '/404.html']) {
      if (p.endsWith(suffix)) return (p.slice(0, -suffix.length) || '/').replace(/\/?$/, '/');
      if (p.endsWith(suffix + '/')) return (p.slice(0, -(suffix.length + 1)) || '/').replace(/\/?$/, '/');
    }
    if (window.location.hostname.endsWith('.github.io')) {
      const seg = p.split('/').filter(Boolean)[0];
      if (seg && !['editor', 'verbose', 'tree', 'wiki'].includes(seg)) {
        return '/' + seg + '/';
      }
    }
    return '/';
  }

  const BASE_PATH = detectBasePath();

  function routeHref(route, extra = '') {
    const baseNoSlash = BASE_PATH.replace(/\/$/, '');
    const clean = route.startsWith('/') ? route : '/' + route;
    return (clean === '/' ? BASE_PATH : baseNoSlash + clean) + extra;
  }

  function wikiHref(slug, section = '') {
    const resolved = resolveWikiSlug(slug);
    const path = resolved === 'home' ? '/wiki' : '/wiki/' + resolved;
    const hash = section ? '#' + encodeURIComponent(section) : '';
    return routeHref(path, hash);
  }

  function isModifiedClick(ev) {
    return ev.metaKey || ev.ctrlKey || ev.shiftKey || ev.altKey || ev.button !== 0;
  }

  function esc(str) {
    return String(str ?? '').replace(/[&<>"']/g, ch => ({
      '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
    }[ch]));
  }

  function deepClone(v) {
    return JSON.parse(JSON.stringify(v));
  }

  function md5Bytes(input) {
    const shifts = [
      7, 12, 17, 22, 7, 12, 17, 22, 7, 12, 17, 22, 7, 12, 17, 22,
      5, 9, 14, 20, 5, 9, 14, 20, 5, 9, 14, 20, 5, 9, 14, 20,
      4, 11, 16, 23, 4, 11, 16, 23, 4, 11, 16, 23, 4, 11, 16, 23,
      6, 10, 15, 21, 6, 10, 15, 21, 6, 10, 15, 21, 6, 10, 15, 21
    ];
    const K = new Uint32Array(64);
    for (let i = 0; i < 64; i++) K[i] = Math.floor(Math.abs(Math.sin(i + 1)) * 0x100000000) >>> 0;
    const msgLen = input.length;
    const paddedLen = (((msgLen + 8) >>> 6) + 1) << 6;
    const buf = new Uint8Array(paddedLen);
    buf.set(input);
    buf[msgLen] = 0x80;
    const dv = new DataView(buf.buffer);
    const bitLen = msgLen * 8;
    dv.setUint32(paddedLen - 8, bitLen >>> 0, true);
    dv.setUint32(paddedLen - 4, Math.floor(bitLen / 0x100000000), true);
    let a0 = 0x67452301;
    let b0 = 0xefcdab89;
    let c0 = 0x98badcfe;
    let d0 = 0x10325476;
    const M = new Uint32Array(16);
    for (let offset = 0; offset < paddedLen; offset += 64) {
      for (let i = 0; i < 16; i++) M[i] = dv.getUint32(offset + i * 4, true);
      let A = a0;
      let B = b0;
      let C = c0;
      let D = d0;
      for (let i = 0; i < 64; i++) {
        let F, g;
        if (i < 16) {
          F = (B & C) | (~B & D);
          g = i;
        } else if (i < 32) {
          F = (D & B) | (~D & C);
          g = (5 * i + 1) % 16;
        } else if (i < 48) {
          F = B ^ C ^ D;
          g = (3 * i + 5) % 16;
        } else {
          F = C ^ (B | ~D);
          g = (7 * i) % 16;
        }
        const tmp = D;
        D = C;
        C = B;
        const sum = (A + F + K[i] + M[g]) >>> 0;
        const rot = ((sum << shifts[i]) | (sum >>> (32 - shifts[i]))) >>> 0;
        B = (B + rot) >>> 0;
        A = tmp;
      }
      a0 = (a0 + A) >>> 0;
      b0 = (b0 + B) >>> 0;
      c0 = (c0 + C) >>> 0;
      d0 = (d0 + D) >>> 0;
    }
    const out = new Uint8Array(16);
    const odv = new DataView(out.buffer);
    odv.setUint32(0, a0, true);
    odv.setUint32(4, b0, true);
    odv.setUint32(8, c0, true);
    odv.setUint32(12, d0, true);
    return out;
  }

  function offlinePlayerUuid(name) {
    const bytes = md5Bytes(new TextEncoder().encode('OfflinePlayer:' + String(name)));
    bytes[6] = (bytes[6] & 0x0f) | 0x30;
    bytes[8] = (bytes[8] & 0x3f) | 0x80;
    const hex = Array.from(bytes, b => b.toString(16).padStart(2, '0')).join('');
    return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
  }

  function deleteMetaKeyCaseInsensitive(meta, key) {
    if (!meta) return;
    const target = String(key || '').toLowerCase();
    for (const mk of Object.keys(meta)) {
      if (mk.toLowerCase() === target) delete meta[mk];
    }
  }

  function toast(msg, isError = false) {
    const root = document.getElementById('toast-root');
    const el = document.createElement('div');
    el.className = 'toast' + (isError ? ' error' : '');
    el.textContent = msg;
    root.appendChild(el);
    setTimeout(() => el.remove(), 3800);
  }

  function fallbackHeadSvg(name) {
    const label = ((name || '?')[0] || '?').toUpperCase();
    const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><rect width="24" height="24" rx="3" fill="#2c313c"/><text x="12" y="17" text-anchor="middle" font-family="sans-serif" font-weight="800" font-size="13" fill="#94df03">${label}</text></svg>`;
    return 'data:image/svg+xml;utf8,' + encodeURIComponent(svg);
  }
  window.__spHeadFallback = function(img) {
    img.onerror = null;
    img.src = fallbackHeadSvg(img.dataset.name);
  };

  /* ==================== Minecraft Color Preview Renderer ==================== */

  const MC_COLORS = {
    '0': '#000000', '1': '#0000aa', '2': '#00aa00', '3': '#00aaaa',
    '4': '#aa0000', '5': '#aa00aa', '6': '#ffaa00', '7': '#aaaaaa',
    '8': '#555555', '9': '#5555ff', 'a': '#55ff55', 'b': '#55ffff',
    'c': '#ff5555', 'd': '#ff55ff', 'e': '#ffff55', 'f': '#ffffff'
  };

  const MC_TAG_NAMES = {
    black: '#000000', dark_blue: '#0000aa', dark_green: '#00aa00', dark_aqua: '#00aaaa',
    dark_red: '#aa0000', dark_purple: '#aa00aa', gold: '#ffaa00', gray: '#aaaaaa', grey: '#aaaaaa',
    dark_gray: '#555555', dark_grey: '#555555', blue: '#5555ff', green: '#55ff55',
    aqua: '#55ffff', red: '#ff5555', light_purple: '#ff55ff', pink: '#ff55ff',
    yellow: '#ffff55', white: '#ffffff'
  };

  function renderMcText(raw) {
    const s = String(raw || '');
    if (!s) return '';
    let color = '';
    const stack = [];
    let bold = false, italic = false, under = false, strike = false;
    let out = '';
    let buf = '';

    const activeColor = () => color || (stack.length ? stack[stack.length - 1] : '');
    const flush = () => {
      if (!buf) return;
      const styles = [];
      const col = activeColor();
      if (col) styles.push('color:' + col);
      if (bold) styles.push('font-weight:700');
      if (italic) styles.push('font-style:italic');
      if (under || strike) styles.push('text-decoration:' + [under ? 'underline' : '', strike ? 'line-through' : ''].filter(Boolean).join(' '));
      out += styles.length ? `<span style="${styles.join(';')}">${esc(buf)}</span>` : esc(buf);
      buf = '';
    };

    for (let i = 0; i < s.length; i++) {
      const ch = s[i];
      if ((ch === '&' || ch === '§') && i + 1 < s.length) {
        if (s[i + 1] === '#' && /^#[0-9a-fA-F]{6}/.test(s.slice(i + 1, i + 8))) {
          flush();
          color = s.slice(i + 1, i + 8);
          i += 7;
          continue;
        }
        const code = s[i + 1].toLowerCase();
        if (MC_COLORS[code]) {
          flush();
          color = MC_COLORS[code];
          bold = italic = under = strike = false;
          i++;
          continue;
        }
        if (code === 'l') { flush(); bold = true; i++; continue; }
        if (code === 'o') { flush(); italic = true; i++; continue; }
        if (code === 'n') { flush(); under = true; i++; continue; }
        if (code === 'm') { flush(); strike = true; i++; continue; }
        if (code === 'r') { flush(); color = ''; bold = italic = under = strike = false; i++; continue; }
      }
      if (ch === '<') {
        const end = s.indexOf('>', i + 1);
        if (end > i) {
          const tag = s.slice(i + 1, end).trim().toLowerCase();
          if (tag === 'b' || tag === 'bold') { flush(); bold = true; i = end; continue; }
          if (tag === '/b' || tag === '/bold') { flush(); bold = false; i = end; continue; }
          if (tag === 'i' || tag === 'italic') { flush(); italic = true; i = end; continue; }
          if (tag === '/i' || tag === '/italic') { flush(); italic = false; i = end; continue; }
          if (tag === 'u' || tag === 'underlined') { flush(); under = true; i = end; continue; }
          if (tag === '/u' || tag === '/underlined') { flush(); under = false; i = end; continue; }
          if (tag === 's' || tag === 'st' || tag === 'strikethrough') { flush(); strike = true; i = end; continue; }
          if (tag === '/s' || tag === '/st' || tag === '/strikethrough') { flush(); strike = false; i = end; continue; }
          if (tag === 'reset' || tag === 'r') { flush(); color = ''; stack.length = 0; bold = italic = under = strike = false; i = end; continue; }
          if (tag.startsWith('/')) {
            const inner = tag.slice(1);
            if (MC_TAG_NAMES[inner] || inner.startsWith('#') || inner === 'color') {
              flush();
              stack.pop();
              color = '';
              i = end;
              continue;
            }
          } else {
            const spec = tag.startsWith('color:') ? tag.slice(6) : tag;
            if (/^#[0-9a-f]{6}$/.test(spec)) {
              flush(); stack.push(spec); color = ''; i = end; continue;
            }
            if (MC_TAG_NAMES[spec]) {
              flush(); stack.push(MC_TAG_NAMES[spec]); color = ''; i = end; continue;
            }
          }
        }
      }
      buf += ch;
    }
    flush();
    return out;
  }

  function resolveEntityPreview(entity, kind) {
    const groupsByName = Object.fromEntries((STATE.editor?.groups || []).map(g => [g.name.toLowerCase(), g]));
    const pickBestAffix = list => {
      const active = (list || []).filter(a => !a.expiry || a.expiry > Math.floor(Date.now() / 1000));
      const globalFirst = active.slice().sort((a, b) => {
        const aCtx = a.contexts && Object.keys(a.contexts).length ? 1 : 0;
        const bCtx = b.contexts && Object.keys(b.contexts).length ? 1 : 0;
        return aCtx - bCtx || (b.priority || 0) - (a.priority || 0);
      });
      return globalFirst[0]?.value || '';
    };

    if (kind === 'group') {
      const pref = pickBestAffix(entity.prefixes);
      const suff = pickBestAffix(entity.suffixes);
      const label = entity.displayName || entity.name;
      return renderMcText(pref + label + suff);
    }

    const inherited = collectInheritedGroups(entity);
    const allGroups = [];
    if (entity.primaryGroup && groupsByName[entity.primaryGroup.toLowerCase()]) {
      allGroups.push(groupsByName[entity.primaryGroup.toLowerCase()]);
    }
    inherited.forEach(g => {
      if (!allGroups.some(x => x.name === g.name)) allGroups.push(g);
    });
    allGroups.sort((a, b) => (b.weight || 0) - (a.weight || 0));

    let pref = pickBestAffix(entity.prefixes);
    if (!pref) {
      for (const g of allGroups) {
        pref = pickBestAffix(g.prefixes);
        if (pref) break;
      }
    }
    let suff = pickBestAffix(entity.suffixes);
    if (!suff) {
      for (const g of allGroups) {
        suff = pickBestAffix(g.suffixes);
        if (suff) break;
      }
    }
    const name = (entity.meta && entity.meta.nickname) || entity.username || entity.uuid;
    return renderMcText(pref + name + suff);
  }

  /* ==================== Encoding / Routing Helpers ==================== */

  function bytesToBase64Url(bytes) {
    let bin = '';
    for (let i = 0; i < bytes.length; i++) bin += String.fromCharCode(bytes[i]);
    return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/g, '');
  }

  function base64UrlToBytes(str) {
    let b64 = str.replace(/-/g, '+').replace(/_/g, '/');
    while (b64.length % 4) b64 += '=';
    const bin = atob(b64);
    const arr = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; i++) arr[i] = bin.charCodeAt(i);
    return arr;
  }

  async function gzipBytes(rawBytes, missingMsg = 'Browser lacks CompressionStream(gzip).') {
    if (typeof CompressionStream === 'undefined') {
      throw new Error(missingMsg);
    }
    const input = rawBytes instanceof Uint8Array ? rawBytes : new Uint8Array(rawBytes);
    const cs = new CompressionStream('gzip');
    const writer = cs.writable.getWriter();
    const CHUNK_SIZE = 16 * 1024;
    const readPromise = new Response(cs.readable).arrayBuffer().catch(err => {
      writer.abort().catch(() => {});
      throw err;
    });
    const writePromise = (async () => {
      try {
        for (let off = 0; off < input.byteLength; off += CHUNK_SIZE) {
          const end = Math.min(off + CHUNK_SIZE, input.byteLength);
          await writer.write(input.subarray(off, end));
        }
        await writer.close();
      } catch (err) {
        writer.abort().catch(() => {});
        throw err;
      }
    })();
    const [buf] = await Promise.all([readPromise, writePromise]);
    return new Uint8Array(buf);
  }

  async function encodePortableSp1(payloadObj, prefix = 'sp1_') {
    const rawBytes = new TextEncoder().encode(JSON.stringify(payloadObj));
    const gzBytes = await gzipBytes(rawBytes, 'Browser lacks CompressionStream(gzip); use JSON export instead.');
    return prefix + bytesToBase64Url(gzBytes);
  }

  function validateStandaloneImportCode(code) {
    const trimmed = String(code || '').trim();
    if (trimmed.startsWith('p1_')) {
      throw new Error('Encrypted p1_ apply codes cannot be imported into the editor. Apply them in-game or console with /sp applyedits p1_...');
    }
    if (trimmed.startsWith('sp2_')) {
      throw new Error('Delta-only sp2_ codes cannot be opened standalone without a base snapshot. Apply them in-game with /sp applyedits <code>.');
    }
    return trimmed;
  }

  function resolveNewUserEntry(users, rawUsername, rawUuid, defaultGroup) {
    const username = String(rawUsername || '').trim();
    const trimmedUuid = String(rawUuid || '').trim();
    if (!username && !trimmedUuid) return { error: 'Provide username or UUID' };
    const list = Array.isArray(users) ? users : [];
    if (username && !trimmedUuid) {
      const nameLower = username.toLowerCase();
      if (list.some(u => String(u.username || '').toLowerCase() === nameLower)) {
        return { error: 'User already exists' };
      }
    }
    const id = trimmedUuid || offlinePlayerUuid(username);
    const idLower = id.toLowerCase();
    if (list.some(u => String(u.uuid || '').toLowerCase() === idLower)) {
      return { error: 'User already exists' };
    }
    return {
      user: {
        uuid: id,
        username: username || id,
        primaryGroup: defaultGroup || 'default',
        parents: [],
        nodes: [],
        meta: {},
        metaEntries: [],
        prefixes: [],
        suffixes: []
      }
    };
  }

  function applyMetaDockEntry(entity, metaKey, value, expiry, ctxs) {
    const mk = String(metaKey || '').trim();
    entity.metaEntries = entity.metaEntries || [];
    const ctxKey = JSON.stringify(Object.keys(ctxs || {}).sort().map(k => [k, ctxs[k]]));
    const isGlobal = !ctxs;
    if (isGlobal && expiry) {
      // Adding a temp global meta entry must not delete an existing permanent entity.meta[k] entry.
      entity.metaEntries = entity.metaEntries.filter(me => {
        const sameKey = String(me.key || '').toLowerCase() === mk.toLowerCase();
        const meCtxKey = JSON.stringify(Object.keys(me.contexts || {}).sort().map(k => [k, me.contexts[k]]));
        const meTemp = Boolean(me.expiry && me.expiry > 0);
        return !(sameKey && meCtxKey === ctxKey && meTemp);
      });
      entity.metaEntries.push({ key: mk, value, expiry });
      return;
    }
    entity.metaEntries = entity.metaEntries.filter(me => {
      const sameKey = String(me.key || '').toLowerCase() === mk.toLowerCase();
      const meCtxKey = JSON.stringify(Object.keys(me.contexts || {}).sort().map(k => [k, me.contexts[k]]));
      return !(sameKey && meCtxKey === ctxKey);
    });
    entity.metaEntries.push({ key: mk, value, ...(expiry ? { expiry } : {}), ...(ctxs ? { contexts: ctxs } : {}) });
    if (isGlobal && !expiry) {
      deleteMetaKeyCaseInsensitive(entity.meta, mk);
      entity.meta = entity.meta || {};
      entity.meta[mk] = value;
    }
  }

  async function gunzipBytesCapped(compressed, maxBytes, capErrorMsg) {
    const input = compressed instanceof Uint8Array ? compressed : new Uint8Array(compressed);
    const ds = new DecompressionStream('gzip');
    const writer = ds.writable.getWriter();
    const reader = ds.readable.getReader();
    const CHUNK_SIZE = 16 * 1024;
    let abortedForCap = false;
    let writeErr = null;
    const writePromise = (async () => {
      try {
        for (let off = 0; off < input.byteLength; off += CHUNK_SIZE) {
          if (abortedForCap) break;
          const end = Math.min(off + CHUNK_SIZE, input.byteLength);
          await writer.write(input.subarray(off, end));
        }
        if (!abortedForCap) {
          await writer.close();
        }
      } catch (err) {
        if (!abortedForCap) {
          writeErr = err;
        }
      }
    })();

    const chunks = [];
    let total = 0;
    try {
      for (;;) {
        const { done, value } = await reader.read();
        if (done) break;
        if (!value || value.byteLength === 0) continue;
        total += value.byteLength;
        if (total > maxBytes) {
          abortedForCap = true;
          reader.cancel().catch(() => {});
          writer.abort().catch(() => {});
          throw new Error(capErrorMsg);
        }
        chunks.push(value);
      }
    } catch (err) {
      if (!abortedForCap) {
        writer.abort().catch(() => {});
      }
      await writePromise;
      throw err;
    }
    await writePromise;
    if (writeErr && !abortedForCap) {
      throw writeErr;
    }
    const buf = new Uint8Array(total);
    let offset = 0;
    for (const chunk of chunks) {
      buf.set(chunk, offset);
      offset += chunk.byteLength;
    }
    return buf;
  }

  async function readResponseBytesCapped(resp, maxBytes) {
    const clHeader = resp && resp.headers && typeof resp.headers.get === 'function'
      ? resp.headers.get('Content-Length')
      : null;
    if (clHeader !== null && clHeader !== undefined && String(clHeader).trim() !== '') {
      const cl = Number(clHeader);
      if (Number.isFinite(cl) && cl > maxBytes) {
        if (resp.body && typeof resp.body.cancel === 'function') {
          resp.body.cancel().catch(() => {});
        }
        throw new Error(`Response exceeds ${maxBytes} bytes.`);
      }
    }
    if (!resp || !resp.body || typeof resp.body.getReader !== 'function') {
      return new Uint8Array(0);
    }
    const reader = resp.body.getReader();
    const chunks = [];
    let total = 0;
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      if (!value || value.byteLength === 0) continue;
      total += value.byteLength;
      if (total > maxBytes) {
        reader.cancel().catch(() => {});
        throw new Error(`Response exceeds ${maxBytes} bytes.`);
      }
      chunks.push(value);
    }
    const out = new Uint8Array(total);
    let offset = 0;
    for (const chunk of chunks) {
      out.set(chunk, offset);
      offset += chunk.byteLength;
    }
    return out;
  }

  async function decodePortableSp1(code) {
    const trimmed = String(code || '').trim();
    if (!trimmed.startsWith('sp1_') && !trimmed.startsWith('sp2_')) {
      throw new Error('Expected sp1_ or sp2_ portable code');
    }
    const compressed = base64UrlToBytes(trimmed.slice(4));
    if (typeof DecompressionStream === 'undefined') {
      throw new Error('Browser lacks DecompressionStream(gzip) to read sp1_ payloads.');
    }
    const buf = await gunzipBytesCapped(compressed, 64 * 1024, 'Portable payload exceeds 64 KiB cap');
    return JSON.parse(new TextDecoder().decode(buf));
  }

  // Hosts that only serve this file tree: there is no API behind them, so the editor stays
  // on portable sp1_/sp2_ codes. Gate serving web/ from its own port is not one of these.
  const STATIC_APP_HOSTS = ['github.io', 'stonyperms.192015145.xyz'];
  const DEFAULT_PASTE_RELAY = 'https://stonyperms-paste.192015145.xyz';
  const SP1E_MIN_BYTES = 35;
  const SP1E_MAX_BYTES = 1024 * 1024;
  const SP1E_MAX_SESSION_JSON_BYTES = 4 * 1024 * 1024;
  const SP1E_MAX_APPLY_JSON_BYTES = 1024 * 1024;

  function isStaticAppHost(hostname) {
    return STATIC_APP_HOSTS.some(suffix => hostname === suffix || hostname.endsWith(`.${suffix}`));
  }

  function isLoopbackHost(hostname) {
    const host = String(hostname || '').toLowerCase();
    return host === 'localhost' || host === '127.0.0.1' || host === '[::1]' || host === '::1';
  }

  function decodeStrictPasteKey(keyB64) {
    const s = String(keyB64 || '');
    if (!/^[A-Za-z0-9_-]{43}$/.test(s)) {
      throw new Error('SP1E key must be 43 unpadded base64url characters');
    }
    const bytes = base64UrlToBytes(s);
    if (bytes.byteLength !== 32 || bytesToBase64Url(bytes) !== s) {
      throw new Error('SP1E key must decode canonically to 32 bytes');
    }
    return bytes;
  }

  function validateRelayUrl(raw) {
    const rawStr = raw == null ? '' : String(raw);
    if (/[\x00-\x1f\x7f]/.test(rawStr)) return '';
    const trimmed = rawStr.trim();
    if (!trimmed) return '';
    if (/\s/.test(trimmed) || trimmed.includes('\\')) return '';
    if (trimmed.includes('?') || trimmed.includes('#')) return '';
    const schemeSep = trimmed.indexOf('://');
    if (schemeSep === -1) return '';
    const afterScheme = trimmed.slice(schemeSep + 3);
    const slashIdx = afterScheme.indexOf('/');
    const authority = slashIdx === -1 ? afterScheme : afterScheme.slice(0, slashIdx);
    if (!authority || authority.includes('@')) return '';
    const ipv6Close = authority.startsWith('[') ? authority.indexOf(']') : -1;
    if (authority.startsWith('[') && ipv6Close === -1) return '';
    const portPartIdx = authority.startsWith('[')
      ? (authority[ipv6Close + 1] === ':' ? ipv6Close + 1 : -1)
      : authority.indexOf(':');
    if (portPartIdx !== -1) {
      const portStr = authority.slice(portPartIdx + 1);
      if (!/^\d+$/.test(portStr)) return '';
      const portNum = Number(portStr);
      if (!Number.isInteger(portNum) || portNum < 1 || portNum > 65535) return '';
    }
    const rawHost = (portPartIdx !== -1 ? authority.slice(0, portPartIdx) : authority).toLowerCase();
    if (!rawHost) return '';
    let parsed;
    try {
      parsed = new URL(trimmed);
    } catch {
      return '';
    }
    if (!parsed.host || parsed.username || parsed.password || parsed.search || parsed.hash) return '';
    const proto = parsed.protocol.toLowerCase();
    if (proto !== 'https:' && !(proto === 'http:' && isLoopbackHost(parsed.hostname) && isLoopbackHost(rawHost))) return '';
    const normPath = parsed.pathname.replace(/\/+$/, '');
    return parsed.origin + normPath;
  }

  function parsePasteFragment(hash) {
    const raw = String(hash || '');
    if (!raw) return null;
    const stripped = raw.startsWith('#') ? raw.slice(1) : raw;
    if (!stripped) return null;
    const parts = stripped.split('&');
    let pair = '';
    let hasPairParam = false;
    let rawRelay = '';
    let hasRelayParam = false;
    for (const part of parts) {
      if (part.startsWith('p=')) {
        if (hasPairParam) return null;
        pair = part.slice(2);
        hasPairParam = true;
      } else if (part.startsWith('relay=')) {
        if (hasRelayParam) return null;
        rawRelay = part.slice(6);
        hasRelayParam = true;
      }
    }
    if (!pair) return null;
    const match = pair.match(/^([A-Za-z0-9_-]{8,32})\.([A-Za-z0-9_-]{43})$/);
    if (!match) return null;
    let keyBytes;
    try {
      keyBytes = decodeStrictPasteKey(match[2]);
    } catch {
      return null;
    }
    let relay = DEFAULT_PASTE_RELAY;
    if (hasRelayParam) {
      let decodedRelay = '';
      try {
        decodedRelay = decodeURIComponent(rawRelay);
      } catch {
        return null;
      }
      relay = validateRelayUrl(decodedRelay);
      if (!relay) return null;
    }
    return { id: match[1], keyBase64Url: match[2], keyBytes, relay };
  }

  async function sealSp1eEnvelope(purpose, keyBytes, plaintextJson, customNonce = null) {
    if (![1, 2, 3, 4].includes(purpose)) {
      throw new Error(`Invalid SP1E purpose: ${purpose}`);
    }
    if (!(keyBytes instanceof Uint8Array) || keyBytes.byteLength !== 32) {
      throw new Error('SP1E key must be 32 bytes');
    }
    const maxJson = purpose === 2 ? SP1E_MAX_APPLY_JSON_BYTES : SP1E_MAX_SESSION_JSON_BYTES;
    const rawBytes = typeof plaintextJson === 'string'
      ? new TextEncoder().encode(plaintextJson)
      : new TextEncoder().encode(JSON.stringify(plaintextJson));
    if (rawBytes.byteLength > maxJson) {
      throw new Error(`SP1E plaintext JSON exceeds ${maxJson} bytes`);
    }
    const gzBytes = await gzipBytes(rawBytes, 'Browser lacks CompressionStream(gzip) for E2E paste encryption.');

    const header = new Uint8Array([0x53, 0x50, 0x31, 0x45, 0x01, purpose]);
    const nonce = customNonce ? new Uint8Array(customNonce) : crypto.getRandomValues(new Uint8Array(12));
    if (nonce.byteLength !== 12) {
      throw new Error('SP1E nonce must be 12 bytes');
    }

    const cryptoKey = await crypto.subtle.importKey('raw', keyBytes, { name: 'AES-GCM' }, false, ['encrypt']);
    const ctBuf = await crypto.subtle.encrypt(
      { name: 'AES-GCM', iv: nonce, additionalData: header, tagLength: 128 },
      cryptoKey,
      gzBytes
    );
    const ct = new Uint8Array(ctBuf);
    const out = new Uint8Array(header.byteLength + nonce.byteLength + ct.byteLength);
    out.set(header, 0);
    out.set(nonce, header.byteLength);
    out.set(ct, header.byteLength + nonce.byteLength);
    if (out.byteLength < SP1E_MIN_BYTES || out.byteLength > SP1E_MAX_BYTES) {
      throw new Error(`SP1E envelope size ${out.byteLength} out of bounds`);
    }
    return out;
  }

  async function openSp1eEnvelope(envelopeBytes, keyBytes, expectedPurpose, maxJsonBytes) {
    if (![1, 2, 3, 4].includes(expectedPurpose)) {
      throw new Error(`Invalid expected SP1E purpose: ${expectedPurpose}`);
    }
    if (!(keyBytes instanceof Uint8Array) || keyBytes.byteLength !== 32) {
      throw new Error('SP1E key must be 32 bytes');
    }
    if (!maxJsonBytes || maxJsonBytes <= 0) {
      throw new Error('Invalid SP1E maxJsonBytes cap');
    }
    const env = envelopeBytes instanceof Uint8Array ? envelopeBytes : new Uint8Array(envelopeBytes);
    if (env.byteLength < SP1E_MIN_BYTES) {
      throw new Error(`SP1E envelope too short (${env.byteLength} bytes)`);
    }
    if (env.byteLength > SP1E_MAX_BYTES) {
      throw new Error(`SP1E envelope too large (${env.byteLength} bytes)`);
    }
    if (env[0] !== 0x53 || env[1] !== 0x50 || env[2] !== 0x31 || env[3] !== 0x45) {
      throw new Error('Invalid SP1E magic header');
    }
    if (env[4] !== 0x01) {
      throw new Error(`Unsupported SP1E version: ${env[4]}`);
    }
    if (env[5] !== expectedPurpose) {
      throw new Error(`SP1E purpose mismatch: got 0x0${env[5]}, want 0x0${expectedPurpose}`);
    }
    const header = env.slice(0, 6);
    const nonce = env.slice(6, 18);
    const ct = env.slice(18);
    const cryptoKey = await crypto.subtle.importKey('raw', keyBytes, { name: 'AES-GCM' }, false, ['decrypt']);
    let gzBuf;
    try {
      gzBuf = await crypto.subtle.decrypt(
        { name: 'AES-GCM', iv: nonce, additionalData: header, tagLength: 128 },
        cryptoKey,
        ct
      );
    } catch {
      throw new Error('Unable to decrypt paste — invalid key or tampered ciphertext (OperationError).');
    }
    if (typeof DecompressionStream === 'undefined') {
      throw new Error('Browser lacks DecompressionStream(gzip) to read SP1E payloads.');
    }
    const buf = await gunzipBytesCapped(
      new Uint8Array(gzBuf),
      maxJsonBytes,
      `SP1E decompressed JSON exceeds ${maxJsonBytes} byte cap`
    );
    return new TextDecoder('utf-8', { fatal: true }).decode(buf);
  }

  function relayHostLabel(relayUrl) {
    try {
      const u = new URL(relayUrl);
      const path = (u.pathname || '').replace(/\/+$/, '');
      return path && path !== '/' ? `${u.host}${path}` : u.host;
    } catch {
      return String(relayUrl || '').replace(/\/+$/, '');
    }
  }

  function renderE2eBadge() {
    if (!STATE.pasteMode || !STATE.pasteRelay) return '';
    return `<span class="mode-pill e2e e2e-inline" title="Zero-knowledge AES-256-GCM encrypted via ${esc(STATE.pasteRelay)} — key never leaves your browser">E2E Encrypted · ${esc(relayHostLabel(STATE.pasteRelay))}</span>`;
  }

  function resolveApplyCommandSpec(rawAlias) {
    const normalized = String(rawAlias || 'sp').trim().replace(/^\/+/, '').toLowerCase();
    if (normalized === 'spg' || normalized === 'stonypermsgate') {
      const primaryAlias = normalized === 'stonypermsgate' ? 'stonypermsgate' : 'spg';
      const secondaryAlias = primaryAlias === 'spg' ? 'stonypermsgate' : 'spg';
      return {
        primaryAlias,
        secondaryAlias,
        primaryLabel: `Gate Proxy Command (/${primaryAlias} applyedits)`,
        secondaryLabel: `Alternate Gate Alias (/${secondaryAlias} applyedits)`,
      };
    }
    if (normalized === 'spv' || normalized === 'stonypermsvelocity') {
      const primaryAlias = normalized === 'stonypermsvelocity' ? 'stonypermsvelocity' : 'spv';
      const secondaryAlias = primaryAlias === 'spv' ? 'stonypermsvelocity' : 'spv';
      return {
        primaryAlias,
        secondaryAlias,
        primaryLabel: `Velocity Proxy Command (/${primaryAlias} applyedits)`,
        secondaryLabel: `Alternate Velocity Alias (/${secondaryAlias} applyedits)`,
      };
    }
    const primaryAlias = normalized === 'stonyperms' ? 'stonyperms' : 'sp';
    const secondaryAlias = primaryAlias === 'stonyperms' ? 'sp' : 'stonyperms';
    return {
      primaryAlias,
      secondaryAlias,
      primaryLabel: `Game Server Command (/${primaryAlias} applyedits)`,
      secondaryLabel: primaryAlias === 'stonyperms'
        ? 'Short Alias Command (/sp applyedits)'
        : 'Full Alias Command (/stonyperms applyedits)',
    };
  }

  function recoveryCommandForRoute(route) {
    if (route === '/verbose') return '/sp verbose paste';
    if (route === '/tree') return '/sp tree';
    return '/sp editor';
  }

  function buildPasteError(err, route) {
    const raw = String((err && err.message) || err || 'Unknown error');
    const cmd = recoveryCommandForRoute(route);
    if (/\b404\b|expired or was not found/i.test(raw)) {
      return {
        route,
        title: 'Encrypted paste expired or not found',
        detail: 'This ephemeral paste has passed its 1-hour TTL or was already deleted after being applied.',
        recovery: `Run ${cmd} again in-game to generate a fresh link.`
      };
    }
    if (/OperationError|invalid key|tampered|magic header|Unsupported SP1E|purpose mismatch|too short|too large|decompressed JSON|43 unpadded|canonical/i.test(raw)) {
      return {
        route,
        title: 'Unable to decrypt encrypted paste',
        detail: 'The key in the URL fragment does not match this paste, or the ciphertext was modified or corrupted.',
        recovery: `Run ${cmd} again in-game to generate a fresh link.`
      };
    }
    if (/disallowed relay|invalid encrypted paste link/i.test(raw)) {
      return {
        route,
        title: 'Invalid encrypted paste link',
        detail: 'The paste link is malformed or points to a disallowed (non-HTTPS) relay URL.',
        recovery: `Run ${cmd} again in-game to generate a fresh link.`
      };
    }
    if (/timed out/i.test(raw)) {
      return {
        route,
        title: 'Encrypted paste relay timed out',
        detail: raw,
        recovery: `Check your connection or run ${cmd} again in-game to generate a fresh link.`
      };
    }
    return {
      route,
      title: 'Failed to load session',
      detail: raw,
      recovery: `Run ${cmd} again in-game to generate a fresh link.`
    };
  }

  function resolveApiOrigin(explicitApi) {
    if (explicitApi) {
      let parsed;
      try {
        parsed = new URL(explicitApi, window.location.origin);
      } catch {
        return '';
      }
      if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') return '';
      if (parsed.username || parsed.password) return '';
      if (parsed.pathname !== '/' && parsed.pathname !== '') return '';
      if (parsed.search || parsed.hash) return '';
      const sameOrigin = parsed.origin === window.location.origin;
      if (!sameOrigin && !isLoopbackHost(parsed.hostname)) return '';
      return parsed.origin;
    }
    if (isStaticAppHost(window.location.hostname)) return '';
    return window.location.origin;
  }

  const WIKI_SLUG_ALIASES = {
    why: 'why-stonyperms',
    luckperms: 'why-stonyperms',
    migration: 'why-stonyperms',
    install: 'quick-start',
    installation: 'quick-start',
    'getting-started': 'quick-start',
    'platform-support': 'platforms-java',
    'stonyperms-java': 'platforms-java',
    'stonyperms-pumpkin': 'platforms-pumpkin',
    context: 'contexts'
  };

  function resolveWikiSlug(raw) {
    const clean = String(raw || 'home').trim().replace(/^\/+|\/+$/g, '').toLowerCase() || 'home';
    const mapped = WIKI_SLUG_ALIASES[clean] || clean;
    const docs = window.STONYPERMS_WIKI || [];
    if (docs.some(d => d.slug === mapped)) return mapped;
    return docs[0] ? docs[0].slug : 'home';
  }

  function parseWikiTarget(raw) {
    const str = String(raw || '');
    const [slugPart, queryPart = ''] = str.split('?');
    let section = '';
    if (queryPart) {
      const sp = new URLSearchParams(queryPart);
      section = sp.get('section') || sp.get('s') || '';
    }
    const [pureSlug, hashSection = ''] = slugPart.split('#');
    return {
      slug: resolveWikiSlug(pureSlug || 'home'),
      section: section || hashSection
    };
  }

  function parseRouteFromLocation() {
    const url = new URL(window.location.href);
    const hash = url.hash || '';
    const path = url.pathname || '/';
    const params = url.searchParams;

    let route = '/';
    let subSlug = 'home';
    let subSection = '';
    let needsCanonicalize = false;

    if (hash.startsWith('#/')) {
      needsCanonicalize = true;
      const afterHash = hash.slice(1);
      const cleanHash = afterHash.split('?')[0].split('#')[0].replace(/\/+$/, '') || '/';
      if (cleanHash.startsWith('/wiki/')) {
        route = '/wiki';
        const parsed = parseWikiTarget(afterHash.slice(6));
        subSlug = parsed.slug;
        subSection = parsed.section;
      } else if (['/editor', '/verbose', '/tree', '/wiki', '/'].includes(cleanHash)) {
        route = cleanHash;
      }
    } else {
      const baseNoSlash = BASE_PATH.replace(/\/$/, '');
      const relPath = baseNoSlash && path.startsWith(baseNoSlash) ? (path.slice(baseNoSlash.length) || '/') : path;
      const strippedPath = relPath.replace(/\/+$/, '') || '/';
      const hadTrailingSlash = relPath.length > 1 && relPath.endsWith('/');

      if (strippedPath === '/wiki' || strippedPath.startsWith('/wiki/')) {
        route = '/wiki';
        const rawSlug = strippedPath === '/wiki' ? 'home' : strippedPath.slice(6);
        const querySection = params.get('section') || params.get('s') || '';
        const rawHash = hash && !hash.startsWith('#data=') && !hash.startsWith('#p=') ? hash.slice(1) : '';
        let decodedHash = rawHash;
        try { decodedHash = decodeURIComponent(rawHash); } catch {}
        const parsed = parseWikiTarget(rawSlug);
        subSlug = parsed.slug;
        subSection = querySection || parsed.section || decodedHash;
        if (hadTrailingSlash || querySection || rawSlug !== subSlug || (strippedPath === '/wiki/home')) {
          needsCanonicalize = true;
        }
      } else if (['/editor', '/verbose', '/tree'].includes(strippedPath)) {
        route = strippedPath;
        if (hadTrailingSlash) needsCanonicalize = true;
      }
    }

    const hashDataMatch = hash.match(/data=(sp1_[A-Za-z0-9_-]+)/);
    const hasPasteParam = /(^|[#&])p=/.test(hash);
    const paste = hasPasteParam ? parsePasteFragment(hash) : null;
    return {
      route,
      subSlug,
      subSection,
      needsCanonicalize: needsCanonicalize && !hashDataMatch && !hasPasteParam,
      session: params.get('session') || params.get('token') || '',
      target: params.get('target') || '',
      api: params.get('api') || '',
      dataCode: hashDataMatch ? hashDataMatch[1] : '',
      hasPasteParam,
      paste
    };
  }

  function canonicalizeLocation(loc) {
    if (!loc || !loc.needsCanonicalize) return;
    let targetUrl;
    if (loc.route === '/wiki') {
      targetUrl = wikiHref(loc.subSlug, loc.subSection);
    } else {
      const sp = new URLSearchParams(window.location.search);
      const q = sp.toString();
      targetUrl = routeHref(loc.route, q ? '?' + q : '');
    }
    try {
      window.history.replaceState({}, '', targetUrl);
    } catch {}
  }

  function navigateWiki(slug, section = '') {
    const resolved = resolveWikiSlug(slug);
    const targetUrl = wikiHref(resolved, section);
    try {
      window.history.pushState({}, '', targetUrl);
    } catch {
      window.location.hash = '#/wiki/' + resolved + (section ? '?section=' + encodeURIComponent(section) : '');
    }
    STATE.route = '/wiki';
    STATE.wikiSlug = resolved;
    STATE.wikiSection = section || '';
    STATE.mobileWikiOpen = false;
    STATE.wikiCmdFilter = '';
    const dd = document.getElementById('tools-dropdown');
    if (dd) dd.classList.remove('open');
    render();
  }

  function navigate(route, extraQuery = '') {
    let clean = route.startsWith('/') ? route : '/' + route;
    if (clean === '/wiki') {
      navigateWiki('home');
      return;
    }
    if (clean.startsWith('/wiki/')) {
      const parsed = parseWikiTarget(clean.slice(6));
      navigateWiki(parsed.slug, parsed.section);
      return;
    }
    const targetPath = routeHref(clean, extraQuery);
    try {
      window.history.pushState({}, '', targetPath);
    } catch {
      window.location.hash = '#' + clean + extraQuery;
    }
    STATE.route = clean;
    STATE.sessionError = null;
    document.getElementById('tools-dropdown').classList.remove('open');
    render();
  }

  function updateModePill() {
    const pill = document.getElementById('session-mode-pill');
    if (STATE.route !== '/editor' && STATE.route !== '/verbose' && STATE.route !== '/tree') {
      pill.classList.add('hidden');
      pill.removeAttribute('title');
      return;
    }
    if (STATE.mode === 'live') {
      pill.textContent = 'LIVE SESSION';
      pill.className = 'mode-pill';
      pill.removeAttribute('title');
    } else if (STATE.pasteMode && STATE.pasteRelay) {
      const label = relayHostLabel(STATE.pasteRelay);
      pill.innerHTML = `<span class="mode-pill-label-full">E2E Encrypted · ${esc(label)}</span><span class="mode-pill-label-short">E2E Encrypted</span>`;
      pill.className = 'mode-pill e2e';
      pill.title = `Zero-knowledge AES-256-GCM encrypted via ${STATE.pasteRelay}`;
    } else if (STATE.mode === 'portable') {
      pill.textContent = 'PORTABLE SNAPSHOT';
      pill.className = 'mode-pill portable';
      pill.removeAttribute('title');
    } else if (STATE.mode === 'demo') {
      pill.textContent = 'DEMO';
      pill.className = 'mode-pill demo';
      pill.removeAttribute('title');
    } else {
      pill.classList.add('hidden');
      pill.removeAttribute('title');
    }
  }

  function formatDuration(secDelta) {
    if (!secDelta || secDelta <= 0) return 'never';
    const d = Math.floor(secDelta / 86400);
    const h = Math.floor((secDelta % 86400) / 3600);
    const m = Math.floor((secDelta % 3600) / 60);
    const parts = [];
    if (d) parts.push(`${d}d`);
    if (h) parts.push(`${h}h`);
    if (m) parts.push(`${m}m`);
    if (!parts.length) parts.push(`${secDelta}s`);
    return parts.join(' ');
  }

  function parseExpiryInput(raw) {
    const s = String(raw || '').trim().toLowerCase();
    if (!s || s === 'never' || s === '0') return 0;
    if (/^\d+$/.test(s)) return parseInt(s, 10);
    const m = s.match(/^(\d+)([smhdwy])$/);
    if (m) {
      const n = parseInt(m[1], 10);
      const mult = { s: 1, m: 60, h: 3600, d: 86400, w: 604800, y: 31536000 }[m[2]];
      return Math.floor(Date.now() / 1000) + n * mult;
    }
    const ts = Date.parse(raw);
    if (!Number.isNaN(ts)) return Math.floor(ts / 1000);
    return null;
  }

  function formatExpiry(unixSec) {
    if (!unixSec || unixSec <= 0) return 'never';
    const rem = unixSec - Math.floor(Date.now() / 1000);
    if (rem <= 0) return 'expired';
    return 'in ' + formatDuration(rem);
  }

  function contextsToInputString(ctxs) {
    if (!ctxs || !Object.keys(ctxs).length) return '';
    return Object.entries(ctxs).map(([k, v]) => `${k}=${v}`).join(' ');
  }

  function parseContextsString(raw) {
    const s = String(raw || '').trim();
    if (!s || s === 'none') return undefined;
    const out = {};
    for (const part of s.split(/[,\s]+/)) {
      if (!part) continue;
      const idx = part.indexOf('=');
      if (idx > 0) {
        const k = part.slice(0, idx).trim().toLowerCase();
        const v = part.slice(idx + 1).trim();
        if (k && v) out[k] = v;
      }
    }
    return Object.keys(out).length ? out : undefined;
  }

  function formatContexts(ctxs) {
    if (!ctxs || !Object.keys(ctxs).length) return '<span class="mono-chip">none</span>';
    return Object.entries(ctxs).map(([k, v]) =>
      `<span class="mono-chip"><span style="color:var(--text-muted)">${esc(k)}:</span> ${esc(v)}</span>`
    ).join(' ');
  }

  function clearPasteState() {
    STATE.pasteRelay = '';
    STATE.pasteMode = false;
    STATE.lastPasteSavedDirtyCount = null;
  }

  function loadEditorSession(sessionObj, mode, apiBase, token, targetHint = '') {
    const data = deepClone(sessionObj);
    data.groups = (data.groups || []).slice().sort((a, b) => (b.weight - a.weight) || a.name.localeCompare(b.name));
    data.tracks = (data.tracks || []).slice().sort((a, b) => a.name.localeCompare(b.name));
    data.users = (data.users || []).slice().sort((a, b) => (a.username || a.uuid).localeCompare(b.username || b.uuid));
    data.knownPermissions = data.knownPermissions || [];
    data.potentialContexts = data.potentialContexts || { server: ['lobby', 'survival'], world: ['world'] };

    STATE.editor = data;
    STATE.baseline = deepClone(data);
    STATE.mode = mode;
    STATE.apiBase = apiBase;
    STATE.sessionToken = token;
    clearPasteState();
    STATE.sessionError = null;
    STATE.dirtyCount = 0;
    STATE.deletedGroups.clear();
    STATE.deletedTracks.clear();
    STATE.deletedUsers.clear();
    STATE.checkedRows.clear();
    STATE.pendingTrackModal = '';

    const effectiveTarget = targetHint || (data.metadata && data.metadata.targetType && data.metadata.target ? `${data.metadata.targetType}:${data.metadata.target}` : '');
    if (effectiveTarget.startsWith('group:')) {
      const gn = effectiveTarget.slice(6).toLowerCase();
      if (data.groups.some(g => g.name === gn)) STATE.selected = { type: 'group', id: gn };
    } else if (effectiveTarget.startsWith('user:')) {
      const uid = effectiveTarget.slice(5).toLowerCase();
      const hit = data.users.find(u => u.uuid.toLowerCase() === uid || (u.username || '').toLowerCase() === uid);
      if (hit) STATE.selected = { type: 'user', id: hit.uuid };
    } else if (effectiveTarget.startsWith('track:')) {
      const tn = effectiveTarget.slice(6).toLowerCase();
      if (data.tracks.some(t => t.name === tn)) {
        STATE.expandedTracks[tn] = true;
        STATE.pendingTrackModal = tn;
      }
      STATE.selected = null;
    } else {
      STATE.selected = null;
    }
    if (data.tracks.length && Object.keys(STATE.expandedTracks).length === 0) {
      STATE.expandedTracks[data.tracks[0].name] = true;
    }
  }

  function markDirty() {
    STATE.dirtyCount++;
  }

  function buildSavePayload() {
    const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);
    const base = STATE.baseline;
    if (!base) {
      return {
        groups: deepClone(STATE.editor.groups),
        tracks: deepClone(STATE.editor.tracks),
        users: deepClone(STATE.editor.users),
        deletedGroups: Array.from(STATE.deletedGroups),
        deletedTracks: Array.from(STATE.deletedTracks),
        deletedUsers: Array.from(STATE.deletedUsers),
        baseRevision: (STATE.editor.metadata && STATE.editor.metadata.revision) || 0,
        actor: (STATE.editor.metadata && STATE.editor.metadata.actor) || 'StonyPermsWeb'
      };
    }

    const baseGroups = new Map((base.groups || []).map(g => [g.name, g]));
    const baseTracks = new Map((base.tracks || []).map(t => [t.name, t]));
    const baseUsers = new Map((base.users || []).map(u => [u.uuid, u]));

    const groups = STATE.editor.groups.filter(g => !same(g, baseGroups.get(g.name))).map(g => deepClone(g));
    const tracks = STATE.editor.tracks.filter(t => !same(t, baseTracks.get(t.name))).map(t => deepClone(t));
    const users = STATE.editor.users.filter(u => !same(u, baseUsers.get(u.uuid))).map(u => deepClone(u));

    const deletedGroups = new Set(STATE.deletedGroups);
    const deletedTracks = new Set(STATE.deletedTracks);
    const deletedUsers = new Set(STATE.deletedUsers);
    const liveGroupNames = new Set(STATE.editor.groups.map(g => g.name));
    const liveTrackNames = new Set(STATE.editor.tracks.map(t => t.name));
    const liveUserIds = new Set(STATE.editor.users.map(u => u.uuid));
    baseGroups.forEach((_, name) => { if (!liveGroupNames.has(name)) deletedGroups.add(name); });
    baseTracks.forEach((_, name) => { if (!liveTrackNames.has(name)) deletedTracks.add(name); });
    baseUsers.forEach((_, id) => { if (!liveUserIds.has(id)) deletedUsers.add(id); });

    return {
      groups,
      tracks,
      users,
      deletedGroups: Array.from(deletedGroups),
      deletedTracks: Array.from(deletedTracks),
      deletedUsers: Array.from(deletedUsers),
      baseRevision: (STATE.editor.metadata && STATE.editor.metadata.revision) || 0,
      actor: (STATE.editor.metadata && STATE.editor.metadata.actor) || 'StonyPermsWeb'
    };
  }

  function selectedEntity() {
    if (!STATE.editor || !STATE.selected) return null;
    if (STATE.selected.type === 'group') {
      return STATE.editor.groups.find(g => g.name === STATE.selected.id) || null;
    }
    return STATE.editor.users.find(u => u.uuid === STATE.selected.id) || null;
  }

  function collectInheritedGroups(entity) {
    if (!STATE.editor || !entity) return [];
    const groupsByName = Object.fromEntries(STATE.editor.groups.map(g => [g.name.toLowerCase(), g]));
    const visited = new Set();
    if (entity.name) visited.add(entity.name.toLowerCase());
    const queue = [];
    if (entity.primaryGroup) queue.push(entity.primaryGroup.toLowerCase());
    (entity.parents || []).forEach(p => queue.push(String(p.group || '').toLowerCase()));

    const out = [];
    while (queue.length) {
      const curName = queue.shift();
      if (!curName || visited.has(curName)) continue;
      visited.add(curName);
      const grp = groupsByName[curName];
      if (!grp) continue;
      out.push(grp);
      (grp.parents || []).forEach(p => queue.push(String(p.group || '').toLowerCase()));
    }
    out.sort((a, b) => (b.weight || 0) - (a.weight || 0) || a.name.localeCompare(b.name));
    return out;
  }

  // Flatten entity properties/nodes into normalized editor rows
  function buildUnifiedRows(entity, kind) {
    const rows = [];
    if (kind === 'group') {
      if (entity.displayName) {
        rows.push({
          rowId: 'displayname:0', category: 'META', badge: 'DISPLAY NAME', cls: 'type-displayname',
          key: entity.displayName, rawKey: entity.displayName, value: true, toggleable: false, editable: true,
          expiry: 0, contexts: null,
          onDelete: () => { entity.displayName = ''; markDirty(); }
        });
      }
      if (typeof entity.weight === 'number' && entity.weight !== 0) {
        rows.push({
          rowId: 'weight:0', category: 'META', badge: 'WEIGHT', cls: 'type-weight',
          key: String(entity.weight), rawKey: String(entity.weight), value: true, toggleable: false, editable: true,
          expiry: 0, contexts: null,
          onDelete: () => { entity.weight = 0; markDirty(); }
        });
      }
    }
    (entity.parents || []).forEach((p, idx) => {
      rows.push({
        rowId: `parent:${idx}`, category: 'INHERITANCE', badge: 'INHERITANCE', cls: 'type-inheritance',
        key: p.group, value: true, toggleable: false, editable: true, ref: p,
        expiry: p.expiry || 0, contexts: p.contexts || null,
        onDelete: () => { entity.parents.splice(idx, 1); markDirty(); }
      });
    });
    (entity.prefixes || []).forEach((pm, idx) => {
      rows.push({
        rowId: `prefix:${idx}`, category: 'AFFIX', badge: 'PREFIX', cls: 'type-prefix',
        key: pm.value, extraNote: `(weight: ${pm.priority})`, value: true, toggleable: false, editable: true, ref: pm,
        expiry: pm.expiry || 0, contexts: pm.contexts || null,
        onDelete: () => { entity.prefixes.splice(idx, 1); markDirty(); }
      });
    });
    (entity.suffixes || []).forEach((sm, idx) => {
      rows.push({
        rowId: `suffix:${idx}`, category: 'AFFIX', badge: 'SUFFIX', cls: 'type-suffix',
        key: sm.value, extraNote: `(weight: ${sm.priority})`, value: true, toggleable: false, editable: true, ref: sm,
        expiry: sm.expiry || 0, contexts: sm.contexts || null,
        onDelete: () => { entity.suffixes.splice(idx, 1); markDirty(); }
      });
    });
    const coveredGlobalMeta = new Set();
    (entity.metaEntries || []).forEach((me, idx) => {
      const hasCtx = me.contexts && Object.keys(me.contexts).length > 0;
      const isExp = Boolean(me.expiry && me.expiry > 0);
      if (!isExp && !hasCtx) {
        coveredGlobalMeta.add(String(me.key || '').toLowerCase());
      }
      rows.push({
        rowId: `metaEntry:${idx}`, category: 'META', badge: 'META', cls: 'type-meta',
        key: `${me.key} = ${me.value}`, value: true, toggleable: false, editable: true, ref: me,
        expiry: me.expiry || 0, contexts: me.contexts || null,
        onDelete: () => {
          entity.metaEntries.splice(idx, 1);
          if (!isExp && !hasCtx && entity.meta) {
            deleteMetaKeyCaseInsensitive(entity.meta, me.key);
          }
          markDirty();
        }
      });
    });
    Object.entries(entity.meta || {}).forEach(([mk, mv]) => {
      if (coveredGlobalMeta.has(mk.toLowerCase())) return;
      rows.push({
        rowId: `meta:${mk}`, category: 'META', badge: 'META', cls: 'type-meta',
        key: `${mk} = ${mv}`, metaKey: mk, metaVal: mv, value: true, toggleable: false, editable: true,
        expiry: 0, contexts: null,
        onDelete: () => {
          deleteMetaKeyCaseInsensitive(entity.meta, mk);
          if (Array.isArray(entity.metaEntries)) {
            entity.metaEntries = entity.metaEntries.filter(me =>
              !(String(me.key || '').toLowerCase() === mk.toLowerCase() && !me.expiry && (!me.contexts || !Object.keys(me.contexts).length))
            );
          }
          markDirty();
        }
      });
    });
    (entity.nodes || []).forEach((n, idx) => {
      rows.push({
        rowId: `perm:${idx}`, category: 'PERMISSION', badge: 'PERMISSION', cls: 'type-permission',
        key: n.key, value: Boolean(n.value), toggleable: true, editable: true,
        expiry: n.expiry || 0, contexts: n.contexts || null, nodeRef: n, ref: n,
        onToggle: () => { n.value = !n.value; markDirty(); },
        onDelete: () => { entity.nodes.splice(idx, 1); markDirty(); }
      });
    });
    return rows;
  }

  function buildInheritedRows(entity) {
    const parents = collectInheritedGroups(entity);
    const out = [];
    parents.forEach(pg => {
      (pg.nodes || []).forEach((n, idx) => {
        out.push({
          rowId: `inh-perm:${pg.name}:${idx}`, category: 'PERMISSION', badge: 'PERMISSION', cls: 'type-permission',
          inherited: true, sourceGroup: pg.name,
          key: n.key, value: Boolean(n.value), expiry: n.expiry || 0, contexts: n.contexts || null,
          copyPayload: () => {
            entity.nodes = entity.nodes || [];
            entity.nodes.push(deepClone(n));
            markDirty();
          }
        });
      });
      (pg.prefixes || []).forEach((pm, idx) => {
        out.push({
          rowId: `inh-pref:${pg.name}:${idx}`, category: 'AFFIX', badge: 'PREFIX', cls: 'type-prefix',
          inherited: true, sourceGroup: pg.name,
          key: pm.value, extraNote: `(weight: ${pm.priority})`, value: true, expiry: pm.expiry || 0, contexts: pm.contexts || null,
          copyPayload: () => {
            entity.prefixes = entity.prefixes || [];
            entity.prefixes.push(deepClone(pm));
            markDirty();
          }
        });
      });
      (pg.suffixes || []).forEach((sm, idx) => {
        out.push({
          rowId: `inh-suff:${pg.name}:${idx}`, category: 'AFFIX', badge: 'SUFFIX', cls: 'type-suffix',
          inherited: true, sourceGroup: pg.name,
          key: sm.value, extraNote: `(weight: ${sm.priority})`, value: true, expiry: sm.expiry || 0, contexts: sm.contexts || null,
          copyPayload: () => {
            entity.suffixes = entity.suffixes || [];
            entity.suffixes.push(deepClone(sm));
            markDirty();
          }
        });
      });
    });
    return out;
  }

  /* ==================== Views ==================== */

  const HOME_PLATFORM_EXAMPLES = {
    gate: {
      id: 'gate',
      label: 'Gate',
      tint: 'gate',
      topo: 'hub',
      gem: '/assets/gem-gate.svg',
      gemAlt: 'StonyPerms Gate golem',
      title: 'stonyperms · group/admin',
      kind: 'Go Proxy Hub',
      weight: 'weight 100',
      prefix: '&c[Admin]',
      parent: 'parent: mod',
      foot: '/spg editor · Embedded Web UI',
      rows: [
        { node: 'gate.command.server', value: true, ctx: 'global' },
        { node: 'r=^server\\.connect\\.(smp|hub)$', value: true, ctx: 'global' },
        { node: 'stonyperms.admin', value: true, ctx: 'server=proxy' },
        { node: 'gate.command.glist', value: true, ctx: 'expires 30d' }
      ]
    },
    velocity: {
      id: 'velocity',
      label: 'Velocity',
      tint: 'java',
      topo: 'hub',
      gem: '/assets/gem-java.svg',
      gemAlt: 'StonyPerms Velocity golem',
      title: 'stonyperms · group/admin',
      kind: 'Java Proxy Hub',
      weight: 'weight 100',
      prefix: '&c[Admin]',
      parent: 'parent: mod',
      foot: '/spv editor · Embedded Web UI',
      rows: [
        { node: 'velocity.command.server', value: true, ctx: 'global' },
        { node: 'r=^server\\.connect\\.(lobby|smp)$', value: true, ctx: 'global' },
        { node: 'stonyperms.admin', value: true, ctx: 'server=proxy' },
        { node: 'velocity.command.glist', value: true, ctx: 'expires 30d' }
      ]
    },
    paper: {
      id: 'paper',
      label: 'Paper',
      tint: 'java',
      topo: 'java',
      gem: '/assets/gem-java.svg',
      gemAlt: 'StonyPerms Paper golem',
      title: 'stonyperms · group/vip',
      kind: 'Paper / Folia',
      weight: 'weight 100',
      prefix: '&a[VIP]',
      parent: 'parent: default',
      foot: '/sp editor · Vault + PlaceholderAPI',
      rows: [
        { node: 'minecraft.command.gamemode', value: true, ctx: 'server=creative' },
        { node: 'r=^worldedit\\.brush\\..+', value: true, ctx: 'world=plots' },
        { node: 'minecraft.command.ban', value: false, ctx: 'global' },
        { node: 'stonyperms.write', value: true, ctx: 'expires 14d' }
      ]
    },
    fabric: {
      id: 'fabric',
      label: 'Fabric',
      tint: 'java',
      topo: 'java',
      gem: '/assets/gem-java.svg',
      gemAlt: 'StonyPerms Fabric golem',
      title: 'stonyperms · group/vip',
      kind: 'Fabric / Quilt',
      weight: 'weight 100',
      prefix: '&a[VIP]',
      parent: 'parent: default',
      foot: '/sp editor · fabric-permissions-api',
      rows: [
        { node: 'minecraft.command.tp', value: true, ctx: 'server=modded' },
        { node: 'r=^voicechat\\..+', value: true, ctx: 'global' },
        { node: 'minecraft.command.op', value: false, ctx: 'global' },
        { node: 'stonyperms.write', value: true, ctx: 'expires 7d' }
      ]
    },
    neoforge: {
      id: 'neoforge',
      label: 'NeoForge',
      tint: 'java',
      topo: 'java',
      gem: '/assets/gem-java.svg',
      gemAlt: 'StonyPerms NeoForge golem',
      title: 'stonyperms · group/vip',
      kind: 'NeoForge',
      weight: 'weight 100',
      prefix: '&a[VIP]',
      parent: 'parent: default',
      foot: '/sp editor · PermissionAPI',
      rows: [
        { node: 'minecraft.command.gamemode', value: true, ctx: 'server=modded' },
        { node: 'r=^ftbchunks\\..+', value: true, ctx: 'world=overworld' },
        { node: 'minecraft.command.op', value: false, ctx: 'global' },
        { node: 'stonyperms.write', value: true, ctx: 'expires 7d' }
      ]
    },
    pumpkin: {
      id: 'pumpkin',
      label: 'PumpkinMC',
      tint: 'pumpkin',
      topo: 'pumpkin',
      gem: '/assets/gem-pumpkin.svg',
      gemAlt: 'StonyPerms Pumpkin golem',
      title: 'stonyperms · group/vip',
      kind: 'Rust WASM',
      weight: 'weight 100',
      prefix: '&a[VIP]',
      parent: 'parent: default',
      foot: '/sp editor · SP1E E2E or Bridge',
      rows: [
        { node: 'minecraft:command.gamemode', value: true, ctx: 'server=creative' },
        { node: 'r=^worldedit\\.brush\\..+', value: true, ctx: 'world=plots' },
        { node: 'minecraft:command.ban', value: false, ctx: 'global' },
        { node: 'stonyperms-pumpkin:write', value: true, ctx: 'expires 7d' }
      ]
    }
  };

  const HOME_PLATFORM_ORDER = ['pumpkin', 'gate', 'velocity', 'paper', 'fabric', 'neoforge'];

  function renderHome() {
    const verEl = document.getElementById('web-version');
    const ver = (window.STONYPERMS_VERSION ? `v${String(window.STONYPERMS_VERSION).replace(/^v/i, '')}` : '') || (verEl && verEl.textContent) || 'dev';
    const plat = HOME_PLATFORM_EXAMPLES[STATE.homePlatform] || HOME_PLATFORM_EXAMPLES.gate;
    const icoPlay = `<svg width="14" height="14" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><path d="M4.2 2.8a.75.75 0 0 1 1.13-.65l8.25 4.95a.75.75 0 0 1 0 1.29l-8.25 4.95A.75.75 0 0 1 4.2 12.7z"/></svg>`;
    const icoDl = `<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M8 2.5v7.5"/><path d="M4.75 7.25 8 10.5l3.25-3.25"/><path d="M2.5 13h11"/></svg>`;
    const icoArrow = `<svg width="13" height="13" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3.5 8h9"/><path d="m8.75 4.25 3.75 3.75-3.75 3.75"/></svg>`;

    const platTabsHtml = HOME_PLATFORM_ORDER.map(id => {
      const p = HOME_PLATFORM_EXAMPLES[id];
      const active = p.id === plat.id;
      return `<button type="button" class="hp-ptab${active ? ` active hp-ptab--${p.tint}` : ''}" data-home-platform="${p.id}" role="tab" aria-selected="${active ? 'true' : 'false'}">${esc(p.label)}</button>`;
    }).join('');

    const rowsHtml = plat.rows.map(r => `
      <div class="hp-row">
        <span class="hp-node">${esc(r.node)}</span>
        <span class="hp-val ${r.value ? 'hp-val--true' : 'hp-val--false'}">${r.value ? 'true' : 'false'}</span>
        <span class="hp-ctx">${esc(r.ctx)}</span>
      </div>
    `).join('');

    return `
      <div class="home-stage home-stage--${esc(plat.tint)}">
        <div class="home-wrap">
          <section class="hero-v2">
            <div class="hero-copy">
              <div class="hero-brand-row">
                <div class="hero-mascot hero-mascot--${esc(plat.tint)}">
                  <img src="${esc(plat.gem)}" alt="${esc(plat.gemAlt)}" width="52" height="52" decoding="async">
                </div>
                <div class="hero-brand-text">
                  <span class="hero-brand-kicker">STONYPERMS · ${esc(plat.kind.toUpperCase())}</span>
                  <a href="${esc(wikiHref('why-stonyperms'))}" class="hero-pill" data-route="/wiki/why-stonyperms">
                    <span class="hero-pill-dot"></span>
                    <span>${esc(ver)} · 6 Platforms · Apache-2.0</span>
                    ${icoArrow}
                  </a>
                </div>
              </div>
              <h1>One permission engine.<br><span class="hero-accent">Every Minecraft server.</span></h1>
              <p class="hero-sub">Run one authoritative permissions stack across Minekube Gate, Velocity, Paper / Folia, Fabric / Quilt, NeoForge, and PumpkinMC — standalone or proxy-bridged with a port-free encrypted web editor.</p>
              <div class="hero-actions">
                <button type="button" class="btn btn-primary hero-btn-lg" id="home-open-demo">${icoPlay}<span>Try Demo Editor</span></button>
                <button type="button" class="btn btn-secondary hero-btn-lg" id="home-open-download">${icoDl}<span>Download</span></button>
                <a href="${esc(routeHref('/wiki'))}" class="btn btn-ghost hero-btn-lg" data-route="/wiki"><span>Documentation</span>${icoArrow}</a>
              </div>
              <div class="hero-platforms">
                <span class="plat-chip">SP1E Zero-Knowledge Web Editor</span>
                <span class="plat-chip">BulkUpdate + Regex</span>
                <span class="plat-chip">LuckPerms Import</span>
              </div>
            </div>

            <div class="hero-preview" id="home-preview-card" role="button" tabindex="0" aria-label="Open interactive StonyPermsWeb demo">
              <div class="hp-chrome">
                <div class="hp-dots"><span></span><span></span><span></span></div>
                <div class="hp-title">
                  <img src="${esc(plat.gem)}" alt="" width="18" height="18" decoding="async">
                  <span>${esc(plat.title)}</span>
                </div>
                <span class="hp-example">EXAMPLE</span>
              </div>
              <div class="hp-ptabs" role="tablist" aria-label="Platform permission examples">
                ${platTabsHtml}
              </div>
              <div class="hp-meta-bar">
                <span class="hp-meta-pill hp-meta-pill--weight">${esc(plat.weight)}</span>
                <span class="hp-meta-pill hp-meta-pill--prefix">${esc(plat.prefix)}</span>
                <span class="hp-meta-pill hp-meta-pill--parent">${esc(plat.parent)}</span>
                <span class="hp-rev">${esc(plat.kind)}</span>
              </div>
              <div class="hp-table">
                <div class="hp-row hp-row--hdr">
                  <span>Permission Node</span>
                  <span>Value</span>
                  <span>Context / TTL</span>
                </div>
                ${rowsHtml}
              </div>
              <div class="hp-sync-bar">
                <div class="hp-sync-nodes">
                  <span class="hp-hub">${esc(plat.foot)}</span>
                </div>
                <span class="hp-sync-cta">Open demo ${icoArrow}</span>
              </div>
            </div>
          </section>

          <div class="home-topo" aria-label="Supported architecture topology">
            <button type="button" class="home-topo-node${plat.topo === 'hub' ? ' is-active home-topo-node--gate' : ''}" data-home-platform="gate">
              <img src="/assets/gem-gate.svg" alt="" width="20" height="20" decoding="async">
              <span>Gate / Velocity Hub</span>
            </button>
            <span class="home-topo-line" aria-hidden="true"></span>
            <span class="home-topo-mid">HTTP + SSE / Standalone</span>
            <span class="home-topo-line" aria-hidden="true"></span>
            <button type="button" class="home-topo-node${plat.topo === 'java' ? ' is-active home-topo-node--java' : ''}" data-home-platform="paper">
              <img src="/assets/gem-java.svg" alt="" width="20" height="20" decoding="async">
              <span>Paper · Fabric · NeoForge</span>
            </button>
            <button type="button" class="home-topo-node${plat.topo === 'pumpkin' ? ' is-active home-topo-node--pumpkin' : ''}" data-home-platform="pumpkin">
              <img src="/assets/gem-pumpkin.svg" alt="" width="20" height="20" decoding="async">
              <span>PumpkinMC WASM</span>
            </button>
          </div>

          <section class="home-section">
            <div class="home-sec-head">
              <div>
                <span class="home-kicker">The StonyPerms Family</span>
                <h2>Three repositories, one shared spec</h2>
              </div>
              <button type="button" class="home-sec-link" id="home-family-download">Compare &amp; download ${icoArrow}</button>
            </div>
            <div class="eco-grid">
              <a href="${esc(wikiHref('quick-start'))}" class="eco-card eco-card--gate" data-route="/wiki/quick-start">
                <div class="eco-top">
                  <div class="eco-gem"><img src="/assets/gem-gate.svg" alt="StonyPerms Gate gem" width="48" height="48" loading="lazy" decoding="async"></div>
                  <div>
                    <h3>StonyPerms Gate</h3>
                    <span class="eco-role">Go · Proxy Hub &amp; Web UI</span>
                  </div>
                </div>
                <p>Compiles into Minekube Gate with SQLite, PostgreSQL, MySQL, JSON storage, HTTP/SSE hub, and embedded StonyPermsWeb.</p>
                <span class="eco-foot">Quick start guide ${icoArrow}</span>
              </a>

              <a href="${esc(wikiHref('platforms-java'))}" class="eco-card eco-card--java" data-route="/wiki/platforms-java">
                <div class="eco-top">
                  <div class="eco-gem"><img src="/assets/gem-java.svg" alt="StonyPerms Java gem" width="48" height="48" loading="lazy" decoding="async"></div>
                  <div>
                    <h3>StonyPerms Java</h3>
                    <span class="eco-role">Java 25 · Proxy Hub &amp; Backends</span>
                  </div>
                </div>
                <p>Full Velocity proxy hub plus region-safe Paper/Folia (Vault &amp; PlaceholderAPI), Fabric/Quilt, and NeoForge adapters in bridge or standalone mode.</p>
                <span class="eco-foot">Java platforms guide ${icoArrow}</span>
              </a>

              <a href="${esc(wikiHref('platforms-pumpkin'))}" class="eco-card eco-card--pumpkin" data-route="/wiki/platforms-pumpkin">
                <div class="eco-top">
                  <div class="eco-gem"><img src="/assets/gem-pumpkin.svg" alt="StonyPerms Pumpkin gem" width="48" height="48" loading="lazy" decoding="async"></div>
                  <div>
                    <h3>StonyPerms Pumpkin</h3>
                    <span class="eco-role">Rust WASM · PumpkinMC 0.3.1</span>
                  </div>
                </div>
                <p>Native WebAssembly component with zero JVM overhead. Run standalone on JSON or SQLite, or connect to a Gate or Velocity hub over HTTP.</p>
                <span class="eco-foot">PumpkinMC guide ${icoArrow}</span>
              </a>
            </div>
          </section>

          <section class="home-section">
            <div class="home-sec-head">
              <div>
                <span class="home-kicker">Built-In Tooling &amp; Engine</span>
                <h2>Everything you need to run permissions at scale</h2>
              </div>
              <a href="${esc(wikiHref('why-stonyperms'))}" class="home-sec-link" data-route="/wiki/why-stonyperms">Why StonyPerms? ${icoArrow}</a>
            </div>
            <div class="bento-grid">
              <div class="bento-card">
                <div class="bento-top">
                  <span class="bento-ico bento-ico--lime"><svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M11.5 2.5a1.4 1.4 0 0 1 2 2L6 12l-3 .75L3.75 9.75z"/></svg></span>
                  <a href="${esc(routeHref('/editor'))}" class="bento-link" data-route="/editor">Open tool ${icoArrow}</a>
                </div>
                <h3>Web Permissions Editor</h3>
                <p>Visual browser editor for groups, users, tracks, contexts, and expiry — with one-click Live Save over HTTP, zero-knowledge AES-256-GCM encrypted links, or offline portable codes.</p>
                <div class="bento-cmd">/sp editor [filter]</div>
              </div>

              <div class="bento-card">
                <div class="bento-top">
                  <span class="bento-ico bento-ico--cyan"><svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M2 8h2.5l1.75-4.5 2.5 9 1.75-4.5H14"/></svg></span>
                  <a href="${esc(routeHref('/verbose'))}" class="bento-link" data-route="/verbose">Open tool ${icoArrow}</a>
                </div>
                <h3>Verbose Check Recorder</h3>
                <p>Record live permission evaluations with wildcard filters, caller plugin &amp; stack-trace attribution, and instant shareable trace inspection.</p>
                <div class="bento-cmd">/sp verbose record</div>
              </div>

              <div class="bento-card">
                <div class="bento-top">
                  <span class="bento-ico bento-ico--violet"><svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M4 2.5v11"/><path d="M4 6h5"/><path d="M4 11h7"/><circle cx="10.5" cy="6" r="1.5"/><circle cx="12.5" cy="11" r="1.5"/></svg></span>
                  <a href="${esc(routeHref('/tree'))}" class="bento-link" data-route="/tree">Open tool ${icoArrow}</a>
                </div>
                <h3>Permission Tree Inspector</h3>
                <p>Browse registered nodes and per-player color-coded permission states across Gate, Velocity, Paper/Folia, Fabric/Quilt, NeoForge, and Pumpkin.</p>
                <div class="bento-cmd">/sp tree [scope] [player]</div>
              </div>

              <div class="bento-card">
                <div class="bento-top">
                  <span class="bento-ico bento-ico--teal"><svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M2.5 8a5.5 5.5 0 0 1 9.5-3.75"/><path d="M13.5 8a5.5 5.5 0 0 1-9.5 3.75"/><path d="M12 2v2.5H9.5"/><path d="M4 14v-2.5h2.5"/></svg></span>
                  <a href="${esc(wikiHref('bridge-sync'))}" class="bento-link" data-route="/wiki/bridge-sync">How sync works ${icoArrow}</a>
                </div>
                <h3>Real-Time SSE &amp; ETag Sync</h3>
                <p>Zero external message brokers required. Backends cache evaluated snapshots with ETag revalidation and receive instant invalidations over SSE.</p>
                <div class="bento-cmd">GET /v1/events</div>
              </div>

              <div class="bento-card">
                <div class="bento-top">
                  <span class="bento-ico bento-ico--amber"><svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12.5 6.5 9l2.5 2.5L13 5.5"/><path d="M9.5 5.5H13V9"/></svg></span>
                  <a href="${esc(wikiHref('tracks'))}" class="bento-link" data-route="/wiki/tracks">Tracks &amp; contexts ${icoArrow}</a>
                </div>
                <h3>Tracks, Contexts &amp; Regex</h3>
                <p>Ordered promotion tracks, timed expiry, per-server &amp; per-world contexts, inheritance weights, Vault/PlaceholderAPI affixes, and regex nodes.</p>
                <div class="bento-cmd">/sp track &lt;name&gt; editor</div>
              </div>

              <div class="bento-card">
                <div class="bento-top">
                  <span class="bento-ico bento-ico--coral"><svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M8 2.5v7.5"/><path d="M5 7l3 3 3-3"/><path d="M2.5 11.5v1a1 1 0 0 0 1 1h9a1 1 0 0 0 1-1v-1"/></svg></span>
                  <a href="${esc(wikiHref('general-commands'))}" class="bento-link" data-route="/wiki/general-commands">Migration guide ${icoArrow}</a>
                </div>
                <h3>Native LuckPerms Importer</h3>
                <p>Drop a LuckPerms export JSON or gzip archive straight into Gate, Java, or Pumpkin — users, groups, tracks, contexts, and expiry migrate cleanly.</p>
                <div class="bento-cmd">/sp import luckperms &lt;file&gt;</div>
              </div>
            </div>
          </section>

          <section class="home-cta">
            <div class="home-cta-copy">
              <h2>Ready to unify permissions across your network?</h2>
              <p>Self-hosted, zero telemetry, cross-language spec verified across Go, Java, and Rust.</p>
            </div>
            <div class="home-cta-actions">
              <button type="button" class="btn btn-primary hero-btn-lg" id="home-cta-download">${icoDl}<span>Download StonyPerms</span></button>
              <a href="${esc(wikiHref('quick-start'))}" class="btn btn-secondary hero-btn-lg" data-route="/wiki/quick-start"><span>Quick Start</span>${icoArrow}</a>
            </div>
          </section>
        </div>
      </div>
    `;
  }

  function renderSessionPromptCard({ title, commands, onDemoId, extraButtonId, extraButtonLabel }) {
    const err = STATE.sessionError && (!STATE.sessionError.route || STATE.sessionError.route === STATE.route)
      ? STATE.sessionError
      : null;
    const errHtml = err ? `
      <div class="session-error-banner" role="alert">
        <div class="session-error-title">${esc(err.title)}</div>
        <div class="session-error-detail">${esc(err.detail)}</div>
        <div class="session-error-recovery">${esc(err.recovery)}</div>
      </div>
    ` : '';
    return `
      <div class="center-stage">
        <div class="session-card">
          ${errHtml}
          <div class="session-card-head">
            <img src="/favicon.svg" alt="StonyPerms" class="session-card-logo">
            <div class="session-card-title">
              <h1>StonyPerms</h1>
              <p>${esc(title)}</p>
              <button type="button" class="btn btn-primary" id="${esc(onDemoId)}">View Demo</button>
            </div>
          </div>
          <p style="margin:0;color:var(--text-muted)">To start a new session, run one of these commands in Gate or Minecraft:</p>
          <ul>
            ${commands.map(c => `<li><code>${esc(c)}</code></li>`).join('')}
          </ul>
          <div class="session-card-actions">
            ${extraButtonId ? `<button type="button" class="btn btn-secondary btn-sm" id="${esc(extraButtonId)}">${esc(extraButtonLabel)}</button>` : ''}
            <a href="${esc(routeHref('/wiki'))}" class="btn btn-secondary btn-sm" data-route="/wiki">Read Docs</a>
          </div>
        </div>
      </div>
    `;
  }

  function compareRows(a, b) {
    const dir = STATE.sortDir;
    switch (STATE.sortBy) {
      case 'key':
        return dir * String(a.key).localeCompare(String(b.key));
      case 'value':
        return dir * (Number(b.value) - Number(a.value) || String(a.key).localeCompare(String(b.key)));
      case 'expiry':
        return dir * ((a.expiry || 0) - (b.expiry || 0) || String(a.key).localeCompare(String(b.key)));
      case 'contexts':
        return dir * contextsToInputString(a.contexts).localeCompare(contextsToInputString(b.contexts));
      default:
        return 0;
    }
  }

  function renderEditor() {
    if (!STATE.editor) {
      return renderSessionPromptCard({
        title: 'Web Permissions Editor',
        commands: ['/sp editor', '/sp user <user> editor', '/sp group <group> editor', '/sp track <track> editor', '/stonyperms editor'],
        onDemoId: 'btn-editor-demo',
        extraButtonId: 'btn-open-import',
        extraButtonLabel: 'Import JSON / sp1_ Code'
      });
    }

    const q = STATE.sidebarQuery.trim().toLowerCase();
    const tracks = STATE.editor.tracks.filter(t => !q || t.name.toLowerCase().includes(q) || t.groups.some(g => g.includes(q)));
    const groups = STATE.editor.groups.filter(g => !q || g.name.toLowerCase().includes(q) || (g.displayName || '').toLowerCase().includes(q));
    const users = STATE.editor.users.filter(u => !q || (u.username || '').toLowerCase().includes(q) || u.uuid.toLowerCase().includes(q));

    const entity = selectedEntity();
    let mainHtml = `<div class="empty-selection">← Choose a group or user from the side bar</div>`;

    if (entity) {
      const isGroup = STATE.selected.type === 'group';
      const ownRows = buildUnifiedRows(entity, STATE.selected.type);
      const inheritedRows = buildInheritedRows(entity);
      const allRows = STATE.showInherited ? ownRows.concat(inheritedRows) : ownRows;

      const nf = STATE.nodesFilter.trim().toLowerCase();
      const filteredRows = allRows.filter(r => {
        if (STATE.nodeTypeFilter !== 'ALL' && r.category !== STATE.nodeTypeFilter) return false;
        if (!nf) return true;
        return r.key.toLowerCase().includes(nf) ||
          r.badge.toLowerCase().includes(nf) ||
          (r.sourceGroup || '').toLowerCase().includes(nf) ||
          contextsToInputString(r.contexts).toLowerCase().includes(nf);
      });

      if (STATE.sortBy !== 'default') {
        filteredRows.sort(compareRows);
      }

      const sortArrow = col => STATE.sortBy === col ? (STATE.sortDir > 0 ? ' ▴' : ' ▾') : '';
      const editableFiltered = filteredRows.filter(r => !r.inherited);

      mainHtml = `
        <div class="target-header">
          <div class="target-title-row">
            <h2>${isGroup ? 'Group:' : 'User:'}</h2>
            <span class="target-badge" title="${esc(isGroup ? (entity.displayName || entity.name) : (entity.username || entity.uuid))}">${renderMcText(isGroup ? (entity.displayName || entity.name) : (entity.username || entity.uuid))}</span>
            ${isGroup
              ? `<span class="target-sub">( ${esc(entity.name)} )</span>`
              : `<img class="user-head" style="width:28px;height:28px" src="https://mc-heads.net/avatar/${esc(entity.uuid || entity.username)}/28" data-name="${esc(entity.username)}" onerror="__spHeadFallback(this)" alt="">`
            }
            <span class="mc-preview-pill" title="Live rendered prefix + name + suffix">${resolveEntityPreview(entity, STATE.selected.type)}</span>
            <div style="margin-left:auto;display:flex;gap:6px;flex-wrap:wrap">
              ${isGroup ? `<button type="button" class="btn btn-secondary btn-xs" id="btn-clone-group">Clone Group</button>` : ''}
              ${isGroup && entity.name !== 'default' ? `<button type="button" class="btn btn-danger btn-xs" id="btn-delete-entity">Delete Group</button>` : ''}
              ${!isGroup ? `<button type="button" class="btn btn-danger btn-xs" id="btn-delete-entity">Delete User</button>` : ''}
            </div>
          </div>

          <div class="target-meta-grid">
            ${isGroup ? `
              <div class="meta-line">
                <span class="meta-line-label">Weight:</span>
                <input type="number" id="input-group-weight" class="dock-input" style="height:26px;width:90px;font-family:var(--mono)" value="${esc(entity.weight)}">
                <span class="meta-line-label" style="min-width:auto;margin-left:14px">Display Name:</span>
                <input type="text" id="input-group-display" class="dock-input" style="height:26px;width:160px" value="${esc(entity.displayName || '')}" placeholder="(none)">
              </div>
            ` : `
              <div class="meta-line">
                <span class="meta-line-label">Primary group:</span>
                <select id="select-user-primary" class="dock-select" style="height:28px;font-family:var(--mono)">
                  ${STATE.editor.groups.map(g => `<option value="${esc(g.name)}" ${entity.primaryGroup === g.name ? 'selected' : ''}>${esc(g.name)}</option>`).join('')}
                </select>
                <span class="mono-chip" id="copy-user-uuid" title="Click to copy UUID" style="cursor:pointer">${esc(entity.uuid)}</span>
              </div>
            `}
            <div class="meta-line">
              <span class="meta-line-label">Parent groups:</span>
              <button type="button" class="add-parent-btn" id="btn-add-parent" title="Add parent group">+</button>
              ${(entity.parents || []).map((p, idx) => `
                <button type="button" class="chip-btn" data-remove-parent="${idx}" title="Remove parent ${esc(p.group)}">
                  ${esc(p.group)}${p.contexts && Object.keys(p.contexts).length ? ` <span style="color:var(--accent)">[${esc(contextsToInputString(p.contexts))}]</span>` : ''} <span class="x">×</span>
                </button>
              `).join('') || '<span style="color:var(--text-dim)">none</span>'}
            </div>
          </div>
        </div>

        <div class="nodes-hdr">
          <div style="display:flex;align-items:center;gap:10px;flex-wrap:wrap">
            <h3>Nodes <span style="color:var(--text-muted);font-weight:500">(${ownRows.length}${STATE.showInherited ? ` + ${inheritedRows.length} inherited` : ''})</span></h3>
            <button type="button" class="filter-pill ${STATE.showInherited ? 'active' : ''}" id="btn-toggle-inherited">
              ${STATE.showInherited ? 'Hide' : 'Show'} Inherited (${inheritedRows.length})
            </button>
          </div>
          <div class="nodes-tools">
            <input type="text" id="input-nodes-filter" class="nodes-filter-input" value="${esc(STATE.nodesFilter)}" placeholder="Filter nodes or contexts...">
          </div>
        </div>

        <div class="node-type-tabs">
          ${[
            ['ALL', 'All'],
            ['PERMISSION', 'Permissions'],
            ['INHERITANCE', 'Inheritance'],
            ['AFFIX', 'Prefixes / Suffixes'],
            ['META', 'Meta']
          ].map(([code, label]) => `
            <button type="button" class="filter-pill ${STATE.nodeTypeFilter === code ? 'active' : ''}" data-type-filter="${code}">${label}</button>
          `).join('')}
        </div>

        ${STATE.checkedRows.size > 0 ? `
          <div class="bulk-bar">
            <span class="bulk-bar-label">${STATE.checkedRows.size} selected:</span>
            <button type="button" class="btn btn-secondary btn-xs" id="btn-bulk-flip">Flip True/False</button>
            <button type="button" class="btn btn-secondary btn-xs" id="btn-bulk-contexts">Set Contexts</button>
            <button type="button" class="btn btn-secondary btn-xs" id="btn-bulk-expiry">Set Expiry</button>
            <button type="button" class="btn btn-danger btn-xs" id="btn-bulk-delete">Delete Selected</button>
          </div>
        ` : ''}

        <table class="nodes-table">
          <thead>
            <tr>
              <th style="width:36px"><input type="checkbox" id="chk-all-rows" ${editableFiltered.length && editableFiltered.every(r => STATE.checkedRows.has(r.rowId)) ? 'checked' : ''}></th>
              <th class="sortable" data-sort-col="key">Node${sortArrow('key')}</th>
              <th class="sortable" data-sort-col="value" style="width:90px">Value${sortArrow('value')}</th>
              <th class="sortable" data-sort-col="expiry" style="width:120px">Expiry${sortArrow('expiry')}</th>
              <th class="sortable" data-sort-col="contexts">Contexts${sortArrow('contexts')}</th>
              <th style="width:68px"></th>
            </tr>
          </thead>
          <tbody>
            ${filteredRows.map(r => `
              <tr data-rowid="${esc(r.rowId)}" class="${r.inherited ? 'inherited-row' : ''}">
                <td class="col-chk">${r.inherited ? '' : `<input type="checkbox" class="row-chk" data-rowid="${esc(r.rowId)}" ${STATE.checkedRows.has(r.rowId) ? 'checked' : ''}>`}</td>
                <td class="col-node">
                  <div class="node-cell">
                    ${r.inherited ? `<span class="badge-pill type-inherited">INHERITED · ${esc(r.sourceGroup)}</span>` : ''}
                    <span class="badge-pill ${esc(r.cls)}">${esc(r.badge)}</span>
                    <span class="${(r.category === 'AFFIX' || ((r.badge === 'DISPLAY NAME') && /[&§]/.test(String(r.key || '')))) ? 'mc-preview-pill' : 'node-key'}" title="${esc(r.key)}">${(r.category === 'AFFIX' || r.badge === 'DISPLAY NAME') ? renderMcText(r.key) : esc(r.key)}</span>
                    ${r.extraNote ? `<span class="node-extra-note">${esc(r.extraNote)}</span>` : ''}
                  </div>
                </td>
                <td class="col-val">
                  ${r.toggleable && !r.inherited
                    ? `<button type="button" class="val-pill ${r.value ? 'val-true' : 'val-false'}" data-toggle-row="${esc(r.rowId)}">${r.value ? 'true' : 'false'}</button>`
                    : `<span class="val-pill ${r.value ? 'val-true' : 'val-false'}" style="opacity:0.75">${r.value ? 'true' : 'false'}</span>`
                  }
                </td>
                <td class="col-exp" data-label="Expiry"><span style="font-family:var(--mono);font-size:12px;color:${r.expiry ? 'var(--text)' : 'var(--text-dim)'}">${esc(formatExpiry(r.expiry))}</span></td>
                <td class="col-ctx" data-label="Contexts">${formatContexts(r.contexts)}</td>
                <td class="col-act">
                  <div class="row-actions">
                    ${r.inherited
                      ? `<button type="button" class="row-icon-btn" data-copy-inh="${esc(r.rowId)}" title="Copy directly onto ${esc(isGroup ? entity.name : entity.username)}">+</button>`
                      : `
                        ${r.editable ? `<button type="button" class="row-icon-btn" data-edit-row="${esc(r.rowId)}" title="Edit node">✎</button>` : ''}
                        <button type="button" class="row-del-btn" data-del-row="${esc(r.rowId)}" title="Delete node">×</button>
                      `
                    }
                  </div>
                </td>
              </tr>
            `).join('') || `<tr><td colspan="6" style="color:var(--text-dim);text-align:center;padding:24px">No matching nodes</td></tr>`}
          </tbody>
        </table>
      `;
    }

    const suggestions = computeAutocomplete(STATE.addForm.key, STATE.addForm.type, entity);

    const showSidebarMobile = STATE.mobileSidebarOpen || !entity;
    return `
      <div class="editor-shell ${showSidebarMobile ? 'sidebar-open' : ''}">
        <aside class="editor-sidebar">
          <div class="sidebar-search">
            <input type="text" id="input-sidebar-search" value="${esc(STATE.sidebarQuery)}" placeholder="Search groups, users, tracks...">
          </div>
          <div class="sidebar-scroll">
            <div class="sidebar-section-hdr">
              <button type="button" class="sidebar-section-toggle" data-toggle-sec="tracks">
                <span>${STATE.expandedSections.tracks ? '▾' : '▸'}</span>
                <span>TRACKS <span class="sidebar-count">(${tracks.length})</span></span>
              </button>
              <button type="button" class="sidebar-plus" id="btn-create-track" title="Create track">+</button>
            </div>
            ${STATE.expandedSections.tracks ? `
              <div class="sidebar-list">
                ${tracks.map(t => {
                  const open = !!STATE.expandedTracks[t.name];
                  return `
                    <div class="track-node">
                      <button type="button" class="track-hdr" data-toggle-track="${esc(t.name)}">
                        <span>${open ? '▾' : '▸'} ${esc(t.name.toUpperCase())}</span>
                        <span class="btn btn-secondary btn-xs" data-edit-track="${esc(t.name)}" style="font-size:10px;padding:1px 6px">edit</span>
                      </button>
                      ${open ? `
                        <div class="track-groups">
                          ${t.groups.map(gn => `
                            <button type="button" class="track-group-btn" data-select-group="${esc(gn)}">${esc(gn)}</button>
                          `).join('') || '<div style="font-size:11px;color:var(--text-dim);padding:4px 12px">(empty)</div>'}
                        </div>
                      ` : ''}
                    </div>
                  `;
                }).join('')}
              </div>
            ` : ''}

            <div class="sidebar-section-hdr">
              <button type="button" class="sidebar-section-toggle" data-toggle-sec="groups">
                <span>${STATE.expandedSections.groups ? '▾' : '▸'}</span>
                <span>GROUPS <span class="sidebar-count">(${groups.length})</span></span>
              </button>
              <button type="button" class="sidebar-plus" id="btn-create-group" title="Create group">+</button>
            </div>
            ${STATE.expandedSections.groups ? `
              <div class="sidebar-list">
                ${groups.map(g => {
                  const active = STATE.selected && STATE.selected.type === 'group' && STATE.selected.id === g.name;
                  return `
                    <button type="button" class="sidebar-item ${active ? 'active' : ''}" data-select-group="${esc(g.name)}">
                      <div class="sidebar-item-main">
                        <span class="sidebar-item-title" title="${esc(g.displayName || g.name)}">${renderMcText(g.displayName || g.name)}</span>
                        ${g.displayName && g.displayName !== g.name ? `<span class="sidebar-item-sub">(${esc(g.name)})</span>` : ''}
                      </div>
                      <span class="sidebar-item-weight">${esc(g.weight)}</span>
                    </button>
                  `;
                }).join('')}
              </div>
            ` : ''}

            <div class="sidebar-section-hdr">
              <button type="button" class="sidebar-section-toggle" data-toggle-sec="users">
                <span>${STATE.expandedSections.users ? '▾' : '▸'}</span>
                <span>USERS <span class="sidebar-count">(${users.length})</span></span>
              </button>
              <button type="button" class="sidebar-plus" id="btn-create-user" title="Add user">+</button>
            </div>
            ${STATE.expandedSections.users ? `
              <div class="sidebar-list">
                ${users.map(u => {
                  const active = STATE.selected && STATE.selected.type === 'user' && STATE.selected.id === u.uuid;
                  return `
                    <button type="button" class="user-row ${active ? 'active' : ''}" data-select-user="${esc(u.uuid)}">
                      <img class="user-head" src="https://mc-heads.net/avatar/${esc(u.uuid || u.username)}/24" data-name="${esc(u.username)}" onerror="__spHeadFallback(this)" alt="">
                      <span class="sidebar-item-title">${esc(u.username || u.uuid)}</span>
                    </button>
                  `;
                }).join('')}
              </div>
            ` : ''}
          </div>
        </aside>

        <section class="editor-main">
          <div class="editor-topbar">
            <div class="editor-topbar-left">
              <button type="button" class="btn btn-secondary btn-sm editor-mobile-menu-btn" id="btn-editor-sidebar-toggle">☰ ${showSidebarMobile ? 'Hide List' : 'Groups & Users'}</button>
              <span class="editor-topbar-title">Web Permissions Editor</span>
              ${renderE2eBadge()}
              ${STATE.dirtyCount > 0 ? (
                STATE.pasteMode && STATE.lastPasteSavedDirtyCount === STATE.dirtyCount
                  ? `<span class="mono-chip save-ready-chip">Saved (${STATE.dirtyCount} edit${STATE.dirtyCount === 1 ? '' : 's'}) — ready to paste in-game</span>`
                  : `<span class="mono-chip" style="color:var(--accent)">${STATE.dirtyCount} unsaved edit${STATE.dirtyCount === 1 ? '' : 's'} (Ctrl+S)</span>`
              ) : ''}
            </div>
            <div class="editor-topbar-actions">
              <button type="button" class="btn btn-secondary btn-sm" id="btn-open-import">Import / Export</button>
              <button type="button" class="icon-square-btn" id="btn-editor-quicksearch" title="Search (Ctrl+K)">⌕</button>
              <button type="button" class="btn btn-primary btn-sm" id="btn-save-editor">💾 Save</button>
            </div>
          </div>

          <div class="editor-body">${mainHtml}</div>

          ${entity ? `
            <div class="add-dock">
              <div class="dock-col dock-type-col">
                <span class="dock-label">Type</span>
                <select id="dock-type" class="dock-select">
                  ${['PERMISSION', 'INHERITANCE', 'PREFIX', 'SUFFIX', 'WEIGHT', 'DISPLAY NAME', 'META'].map(t =>
                    `<option value="${t}" ${STATE.addForm.type === t ? 'selected' : ''}>${t}</option>`
                  ).join('')}
                </select>
              </div>

              ${STATE.addForm.type === 'META' ? `
                <div class="dock-col dock-meta-col">
                  <span class="dock-label">Meta Key</span>
                  <input type="text" id="dock-meta-key" class="dock-input" value="${esc(STATE.addForm.metaKey)}" placeholder="key">
                </div>
              ` : ''}

              ${(STATE.addForm.type === 'PREFIX' || STATE.addForm.type === 'SUFFIX') ? `
                <div class="dock-col dock-prio-col">
                  <span class="dock-label">Priority</span>
                  <input type="number" id="dock-priority" class="dock-input" value="${esc(STATE.addForm.priority)}">
                </div>
              ` : ''}

              <div class="dock-col dock-col-grow">
                <span class="dock-label">
                  <span>${STATE.addForm.type === 'PERMISSION' ? 'Permissions' : STATE.addForm.type === 'INHERITANCE' ? 'Parent Group' : 'Value'}</span>
                  ${(STATE.addForm.type === 'PREFIX' || STATE.addForm.type === 'SUFFIX') ? `<span id="dock-affix-preview" class="mc-preview-pill" style="padding:1px 6px;font-size:11px;text-transform:none">${renderMcText(STATE.addForm.key) || '<span style="color:var(--text-dim)">preview</span>'}</span>` : ''}
                </span>
                <input type="text" id="dock-key" class="dock-input" autocomplete="off"
                  value="${esc(STATE.addForm.key)}"
                  placeholder="${STATE.addForm.type === 'PERMISSION' ? 'Enter permissions or paste many' : STATE.addForm.type === 'INHERITANCE' ? 'Select or type group name' : 'Enter value'}">
                ${(STATE.addForm.type === 'PERMISSION' || STATE.addForm.type === 'INHERITANCE') && STATE.acOpen && suggestions.length ? `
                  <div class="autocomplete-popover" id="ac-popover">
                    ${suggestions.map((perm, idx) => `
                      <div class="ac-item ${idx === STATE.acIndex ? 'selected' : ''}" data-ac-val="${esc(perm)}">
                        <span>${esc(perm)}</span>
                        ${idx === STATE.acIndex ? `<span class="ac-hint">Press enter to select</span>` : ''}
                      </div>
                    `).join('')}
                  </div>
                ` : ''}
              </div>

              ${STATE.addForm.type === 'PERMISSION' ? `
                <div class="dock-col dock-val-col">
                  <span class="dock-label">Value</span>
                  <button type="button" id="dock-value-btn" class="dock-value-btn ${STATE.addForm.value ? 'val-true' : 'val-false'}">${STATE.addForm.value ? 'true' : 'false'}</button>
                </div>
              ` : ''}

              <div class="dock-col dock-exp-col">
                <span class="dock-label">
                  <span>Expiry</span>
                  <span class="preset-pills">
                    ${['1h', '1d', '7d', '30d'].map(p => `<button type="button" class="preset-chip" data-dock-exp-preset="${p}">${p}</button>`).join('')}
                  </span>
                </span>
                <input type="text" id="dock-expiry" class="dock-input" value="${esc(STATE.addForm.expiry)}" placeholder="never">
              </div>

              <div class="dock-col dock-ctx-col">
                <span class="dock-label">Contexts <button type="button" class="add-parent-btn" style="width:16px;height:16px;font-size:12px" id="btn-dock-ctx">+</button></span>
                <div class="dock-ctx-chips">
                  ${Object.entries(STATE.addForm.contexts).map(([ck, cv]) =>
                    `<button type="button" class="chip-btn" data-del-dock-ctx="${esc(ck)}">${esc(ck)}: ${esc(cv)} <span class="x">×</span></button>`
                  ).join('') || '<span style="color:var(--text-dim);font-size:12px">none</span>'}
                </div>
              </div>

              <button type="button" id="btn-dock-add" class="dock-add-btn"><span>+</span><span>Add</span></button>
            </div>
          ` : ''}
        </section>
      </div>
    `;
  }

  function computeAutocomplete(input, kind = 'PERMISSION', entity = null) {
    if (!STATE.editor) return [];
    const tokens = String(input || '').trim().split(/[\s,]+/);
    const q = (tokens[tokens.length - 1] || '').toLowerCase();
    if (kind === 'INHERITANCE') {
      const selfName = entity && entity.name ? entity.name.toLowerCase() : '';
      const groups = (STATE.editor.groups || [])
        .map(g => g.name)
        .filter(n => n.toLowerCase() !== selfName);
      return (!q ? groups : groups.filter(g => g.toLowerCase().includes(q))).slice(0, 14);
    }
    const perms = STATE.editor.knownPermissions || [];
    if (!q) return perms.slice(0, 12);
    const prefix = [];
    const contains = [];
    for (const p of perms) {
      const lower = p.toLowerCase();
      if (lower.startsWith(q)) {
        prefix.push(p);
      } else if (lower.includes(q)) {
        contains.push(p);
      }
    }
    return prefix.concat(contains).slice(0, 14);
  }

  function renderVerbose() {
    if (!STATE.verbose) {
      return renderSessionPromptCard({
        title: 'Verbose Viewer',
        commands: ['/sp verbose record [filter]', '/sp verbose paste', '/stonyperms verbose record [filter]'],
        onDemoId: 'btn-verbose-demo'
      });
    }
    const meta = STATE.verbose.metadata || {};
    const fq = STATE.verboseFilter.trim().toLowerCase();
    const allEntries = STATE.verbose.entries || [];
    const entries = allEntries.filter(e => {
      const res = (e.result || 'undefined').toLowerCase();
      if (STATE.verboseExclude[res]) return false;
      if (!fq) return true;
      return (e.subject || '').toLowerCase().includes(fq)
        || (e.permission || '').toLowerCase().includes(fq)
        || (e.origin || '').toLowerCase().includes(fq)
        || (e.source || '').toLowerCase().includes(fq);
    });
    const countTrue = entries.filter(e => (e.result || '').toLowerCase() === 'true').length;
    const countFalse = entries.filter(e => (e.result || '').toLowerCase() === 'false').length;
    const countUndef = entries.length - countTrue - countFalse;
    const subjects = new Set(entries.map(e => e.subject || 'internal')).size;
    const durSec = Math.max(0, Math.round((meta.durationMs || 0) / 1000));

    return `
      <div class="viewer-layout">
        <aside class="viewer-aside">
          <div class="viewer-aside-head">
            <h2>Verbose viewer</h2>
            ${renderE2eBadge()}
          </div>
          <div class="meta-card">
            <span class="k">Uploaded by</span><span class="v">${esc(meta.uploadedBy || 'Console')}</span>
            <span class="k">Start time</span><span class="v">${esc(meta.startTime ? new Date(meta.startTime).toISOString().replace('T',' ').slice(0,19)+' UTC' : '-')}</span>
            <span class="k">End time</span><span class="v">${esc(meta.endTime ? new Date(meta.endTime).toISOString().replace('T',' ').slice(0,19)+' UTC' : '-')}</span>
            <span class="k">Duration</span><span class="v">${durSec}s</span>
            <span class="k">Count</span><span class="v">${entries.length} / ${esc(meta.totalCount ?? allEntries.length)}</span>
            <span class="k">Filter</span><span class="v"><span class="mono-chip">${esc(meta.filter || 'any')}</span></span>
            <span class="k">Truncated</span><span class="v"><span class="val-pill ${meta.truncated ? 'val-true' : 'val-false'}">${meta.truncated ? 'true' : 'false'}</span></span>
          </div>

          <div class="field-group">
            <label>Filter</label>
            <input type="text" id="input-verbose-filter" class="field-input" value="${esc(STATE.verboseFilter)}" placeholder="Enter filter here">
          </div>

          <div>
            ${['true', 'false', 'undefined'].map(kind => `
              <label class="filter-check-row">
                <input type="checkbox" data-verbose-ex="${kind}" ${STATE.verboseExclude[kind] ? 'checked' : ''}>
                <span>Exclude</span>
                <span class="val-pill val-${kind}">${kind}</span>
              </label>
            `).join('')}
          </div>

          <div style="display:flex;gap:8px;flex-wrap:wrap">
            <button type="button" class="btn btn-secondary btn-sm" id="btn-verbose-expand-all">Expand All</button>
            <button type="button" class="btn btn-secondary btn-sm" id="btn-verbose-collapse-all">Collapse All</button>
            <button type="button" class="btn btn-secondary btn-sm" id="btn-verbose-download">Download JSON</button>
          </div>
        </aside>

        <div class="viewer-main-wrap">
          <div class="verbose-stats-bar">
            <div class="stat-group">
              <span class="stat-chip">Shown: ${entries.length}</span>
              <span class="stat-chip">Subjects: ${subjects}</span>
              <span class="val-pill val-true">true: ${countTrue}</span>
              <span class="val-pill val-false">false: ${countFalse}</span>
              <span class="val-pill val-undefined">undefined: ${countUndef}</span>
            </div>
          </div>

          <section class="viewer-main">
            ${entries.map((e, idx) => {
              const res = (e.result || 'undefined').toLowerCase();
              const mark = res === 'true' ? '✔' : res === 'false' ? '✘' : '—';
              const open = STATE.verboseExpanded.has(idx);
              const traceFrames = Array.isArray(e.stackTrace) ? e.stackTrace : [];
              return `
                <div class="verbose-row" data-verbose-idx="${idx}">
                  <span class="verbose-subj">${esc(e.subject || 'internal')}</span>
                  <span class="verbose-perm">
                    <span class="verbose-perm-key">${esc(e.permission)}</span>
                    ${e.origin ? `<span class="verbose-origin" title="Calling plugin or subsystem">${esc(e.origin)}</span>` : ''}
                  </span>
                  <span class="val-pill val-${esc(res)}">${esc(res)} ${mark}</span>
                  ${open ? `
                    <div class="verbose-trace">
                      <div class="verbose-trace-meta">
                        <span>Rule: <strong>${esc(e.source || 'none')}</strong></span>
                        ${e.origin ? `<span>Origin: <strong>${esc(e.origin)}</strong></span>` : ''}
                        <span>Time: ${esc(e.timestamp ? new Date(e.timestamp).toISOString() : '-')}</span>
                      </div>
                      ${traceFrames.length ? `
                        <ol class="verbose-stack">
                          ${traceFrames.map(f => `<li>at ${esc(f)}</li>`).join('')}
                        </ol>
                      ` : ''}
                    </div>
                  ` : ''}
                </div>
              `;
            }).join('') || '<div style="padding:32px;color:var(--text-dim);text-align:center">No recorded checks match your filter.</div>'}
          </section>
        </div>
      </div>
    `;
  }

  function buildPermTree(perms) {
    const root = new Map();
    for (const full of perms) {
      const parts = full.split('.');
      let cur = root;
      let acc = '';
      parts.forEach((seg, i) => {
        acc = acc ? acc + '.' + seg : seg;
        if (!cur.has(acc)) cur.set(acc, { path: acc, isLeafPerm: false, children: new Map() });
        const node = cur.get(acc);
        if (i === parts.length - 1) node.isLeafPerm = true;
        cur = node.children;
      });
    }
    return root;
  }

  function summarizeTreeBranch(node, results) {
    let total = 0;
    let granted = 0;
    if (node.isLeafPerm) {
      total++;
      if ((results[node.path] || 'undefined').toLowerCase() === 'true') granted++;
    }
    for (const child of node.children.values()) {
      const sub = summarizeTreeBranch(child, results);
      total += sub.total;
      granted += sub.granted;
    }
    return { total, granted };
  }

  function renderTreeBranch(map, results = null) {
    let html = '';
    for (const node of map.values()) {
      const hasChildren = node.children.size > 0;
      const val = results ? (results[node.path] || 'undefined').toLowerCase() : '';
      const valClass = val ? ` tree-val-${esc(val)}` : '';
      const valPill = val
        ? `<span class="val-pill val-${esc(val)}">${val === 'true' ? 'true ✔' : val === 'false' ? 'false ✘' : 'undef —'}</span>`
        : '';
      if (hasChildren) {
        const collapsed = STATE.treeCollapsed.has(node.path);
        const wild = node.path + '.*';
        let summaryBadge = '';
        if (results) {
          const sum = summarizeTreeBranch(node, results);
          summaryBadge = `<span class="tree-branch-summary ${sum.granted > 0 ? 'has-true' : ''}">${sum.granted}/${sum.total} true</span>`;
        }
        html += `
          <div>
            <div class="tree-row tree-branch${node.isLeafPerm ? valClass : ''}" data-tree-toggle="${esc(node.path)}">
              <span>${collapsed ? '▸' : '▾'} ${esc(node.path)} <span style="color:var(--text-dim);font-size:11px">(${node.children.size})</span> ${summaryBadge}</span>
              <span class="tree-actions">
                ${node.isLeafPerm ? valPill : ''}
                <button type="button" class="preset-chip" data-copy-node="${esc(wild)}" title="Copy wildcard ${esc(wild)}">copy *</button>
                ${STATE.editor ? `<button type="button" class="preset-chip" data-use-tree-node="${esc(wild)}" title="Load wildcard into editor">use</button>` : ''}
              </span>
            </div>
            ${collapsed ? '' : `<div class="tree-children">${renderTreeBranch(node.children, results)}</div>`}
          </div>
        `;
      } else {
        html += `
          <div class="tree-row${valClass}" data-copy-node="${esc(node.path)}" title="Click to copy">
            <span>${esc(node.path)}</span>
            <span class="tree-actions">
              ${valPill}
              <span style="color:var(--text-dim);font-size:11px">copy</span>
              ${STATE.editor ? `<button type="button" class="preset-chip" data-use-tree-node="${esc(node.path)}" title="Load into editor">use</button>` : ''}
            </span>
          </div>
        `;
      }
    }
    return html;
  }

  function renderTree() {
    if (!STATE.tree) {
      return renderSessionPromptCard({
        title: 'Permission Tree Viewer',
        commands: ['/sp tree', '/sp tree essentials Alex', '/stonyperms tree . Alex'],
        onDemoId: 'btn-tree-demo'
      });
    }
    const meta = STATE.tree.metadata || {};
    const allPerms = STATE.tree.permissions || [];
    const results = (STATE.tree.results && Object.keys(STATE.tree.results).length > 0) ? STATE.tree.results : null;
    const fq = STATE.treeFilter.trim().toLowerCase();
    const rf = results ? STATE.treeResultFilter : 'all';
    const perms = allPerms.filter(p => {
      if (fq && !p.toLowerCase().includes(fq)) return false;
      if (results && rf !== 'all') {
        return (results[p] || 'undefined').toLowerCase() === rf;
      }
      return true;
    });
    const treeMap = buildPermTree(perms);
    const totalTrue = results ? allPerms.filter(p => (results[p] || '').toLowerCase() === 'true').length : 0;
    const totalFalse = results ? allPerms.filter(p => (results[p] || '').toLowerCase() === 'false').length : 0;
    const totalUndef = results ? allPerms.length - totalTrue - totalFalse : 0;

    return `
      <div class="viewer-layout">
        <aside class="viewer-aside">
          <div class="viewer-aside-head">
            <h2>Permission Tree Viewer</h2>
            ${renderE2eBadge()}
          </div>
          <div class="meta-card">
            <span class="k">Uploaded by</span><span class="v">${esc(meta.uploadedBy || 'Console')}</span>
            ${meta.targetUsername ? `
              <span class="k">Player</span>
              <span class="v">
                <span class="tree-target-pill">
                  <img class="user-head" src="https://mc-heads.net/avatar/${esc(meta.targetUuid || meta.targetUsername)}/20" data-name="${esc(meta.targetUsername)}" onerror="__spHeadFallback(this)" alt="" style="width:18px;height:18px">
                  ${esc(meta.targetUsername)}
                </span>
              </span>
            ` : ''}
            <span class="k">Time</span><span class="v">${esc(meta.time ? new Date(meta.time).toISOString().replace('T',' ').slice(0,19)+' UTC' : '-')}</span>
            <span class="k">Root</span><span class="v"><span class="mono-chip">${esc(meta.root || '.')}</span></span>
            <span class="k">Nodes</span><span class="v">${perms.length} / ${allPerms.length}</span>
            <span class="k">Top Branches</span><span class="v">${treeMap.size}</span>
          </div>

          ${results ? `
            <div class="field-group">
              <label>Player Result Filter</label>
              <div class="tree-filter-pills">
                <button type="button" class="tree-filter-btn ${rf === 'all' ? 'active' : ''}" data-tree-res-filter="all">All (${allPerms.length})</button>
                <button type="button" class="tree-filter-btn ${rf === 'true' ? 'active' : ''}" data-tree-res-filter="true">True (${totalTrue})</button>
                <button type="button" class="tree-filter-btn ${rf === 'false' ? 'active' : ''}" data-tree-res-filter="false">False (${totalFalse})</button>
                <button type="button" class="tree-filter-btn ${rf === 'undefined' ? 'active' : ''}" data-tree-res-filter="undefined">Undef (${totalUndef})</button>
              </div>
            </div>
          ` : ''}

          <div style="display:flex;gap:8px;flex-wrap:wrap">
            <button type="button" class="btn btn-secondary btn-sm" id="btn-tree-expand">+ Expand</button>
            <button type="button" class="btn btn-secondary btn-sm" id="btn-tree-collapse">- Collapse</button>
          </div>

          <div class="field-group">
            <label>Filter Nodes</label>
            <input type="text" id="input-tree-filter" class="field-input" value="${esc(STATE.treeFilter)}" placeholder="e.g. gate.command">
          </div>
        </aside>

        <section class="viewer-main">
          ${renderTreeBranch(treeMap, results) || '<div style="padding:32px;color:var(--text-dim);text-align:center">No permissions matched.</div>'}
        </section>
      </div>
    `;
  }

  function renderWiki() {
    const docs = window.STONYPERMS_WIKI || [];
    const currentIdx = Math.max(0, docs.findIndex(d => d.slug === STATE.wikiSlug));
    const current = docs[currentIdx] || docs[0];
    const prevDoc = currentIdx > 0 ? docs[currentIdx - 1] : null;
    const nextDoc = currentIdx >= 0 && currentIdx < docs.length - 1 ? docs[currentIdx + 1] : null;

    const filter = STATE.wikiFilter.trim().toLowerCase();
    const visibleDocs = filter
      ? docs.filter(d =>
          d.title.toLowerCase().includes(filter) ||
          d.category.toLowerCase().includes(filter) ||
          (d.lead && d.lead.toLowerCase().includes(filter)) ||
          (d.keywords && d.keywords.toLowerCase().includes(filter))
        )
      : docs;

    const cats = [];
    for (const d of visibleDocs) {
      if (!cats.includes(d.category)) cats.push(d.category);
    }

    const badgesHtml = current && Array.isArray(current.badges) && current.badges.length
      ? `<div class="wiki-meta-row">${current.badges.map((b, i) => `<span class="wiki-meta-badge ${i === 0 ? 'accent' : ''}">${esc(b)}</span>`).join('')}</div>`
      : '';

    return `
      <div class="wiki-layout ${STATE.mobileWikiOpen ? 'drawer-open' : ''}">
        <button type="button" class="wiki-mobile-toggle" id="btn-wiki-drawer" aria-expanded="${STATE.mobileWikiOpen ? 'true' : 'false'}">
          <span>☰ Docs · <strong>${esc(current ? current.title : 'Overview')}</strong></span>
          <span>${STATE.mobileWikiOpen ? '▴' : '▾'}</span>
        </button>

        <aside class="wiki-sidebar" aria-label="Documentation navigation">
          <div class="wiki-sidebar-search">
            <input type="text" id="wiki-sidebar-filter" value="${esc(STATE.wikiFilter)}" placeholder="Filter pages..." autocomplete="off">
            ${STATE.wikiFilter ? '<button type="button" class="wiki-sidebar-clear" id="wiki-sidebar-clear" aria-label="Clear filter">×</button>' : ''}
          </div>
          <div class="wiki-sidebar-scroll">
            ${cats.length ? cats.map(cat => `
              <div class="wiki-cat-group">
                <div class="wiki-cat">${esc(cat)}</div>
                ${visibleDocs.filter(d => d.category === cat).map(d => `
                  <a href="${esc(wikiHref(d.slug))}" class="wiki-link ${current && d.slug === current.slug ? 'active' : ''}" data-wiki-slug="${esc(d.slug)}">
                    <span>${esc(d.title)}</span>
                    ${d.tag ? `<span class="wiki-link-tag">${esc(d.tag)}</span>` : ''}
                  </a>
                `).join('')}
              </div>
            `).join('') : '<div class="wiki-sidebar-empty">No pages match your filter. Press Ctrl+K for full-text search.</div>'}
          </div>
        </aside>

        <main class="wiki-main" id="wiki-main">
          <article class="wiki-article" id="wiki-article">
            ${current ? `
              <header class="wiki-header">
                <div class="wiki-breadcrumb">
                  <span class="wiki-crumb-cat">${esc(current.category)}</span>
                  <span>/</span>
                  <span>${esc(current.title)}</span>
                </div>
                <h1>${esc(current.heading || current.title)}</h1>
                ${current.lead ? `<p class="wiki-lead">${esc(current.lead)}</p>` : ''}
                ${badgesHtml}
              </header>
              <details class="wiki-inline-toc" id="wiki-inline-toc">
                <summary>On this page</summary>
                <ul id="wiki-inline-toc-list"></ul>
              </details>
              <div class="wiki-body">${current.html}</div>
              <nav class="wiki-footer-nav" aria-label="Page pagination">
                ${prevDoc ? `
                  <a href="${esc(wikiHref(prevDoc.slug))}" class="wiki-pager-card prev" data-wiki-slug="${esc(prevDoc.slug)}">
                    <span class="wiki-pager-dir">← Previous</span>
                    <span class="wiki-pager-title">${esc(prevDoc.title)}</span>
                  </a>
                ` : '<div></div>'}
                ${nextDoc ? `
                  <a href="${esc(wikiHref(nextDoc.slug))}" class="wiki-pager-card next" data-wiki-slug="${esc(nextDoc.slug)}">
                    <span class="wiki-pager-dir">Next →</span>
                    <span class="wiki-pager-title">${esc(nextDoc.title)}</span>
                  </a>
                ` : '<div></div>'}
              </nav>
              <div class="wiki-footer-meta">
                <span>StonyPerms Suite · Gate, Velocity, Paper / Folia, Fabric / Quilt, NeoForge &amp; PumpkinMC</span>
                <a href="https://github.com/andreisugu/stonyperms-gate/blob/main/web/wiki-data.js" target="_blank" rel="noopener noreferrer">Edit this wiki on GitHub ↗</a>
              </div>
            ` : '<h1>Not Found</h1><p>Documentation page not found.</p>'}
          </article>
        </main>

        <aside class="wiki-toc" id="wiki-toc" aria-label="On this page">
          <div class="wiki-toc-title">On this page</div>
          <ul class="wiki-toc-list" id="wiki-toc-list"></ul>
        </aside>
      </div>
    `;
  }

  function slugifyHeading(text) {
    return String(text || '')
      .toLowerCase()
      .replace(/[^a-z0-9\s-]/g, '')
      .trim()
      .replace(/\s+/g, '-')
      .replace(/-+/g, '-') || 'section';
  }

  function highlightCodeText(raw, lang) {
    const l = String(lang || '').toLowerCase();
    const lines = raw.replace(/\r\n/g, '\n').split('\n');
    return lines.map(line => {
      const escaped = esc(line);
      if (l === 'commands' || l === 'command' || l === 'mc') {
        const trimmed = line.trim();
        if (trimmed.startsWith('#')) return `<span class="tok-cmt">${escaped}</span>`;
        const idx = line.indexOf(' # ');
        let head = line;
        let tail = '';
        if (idx >= 0) {
          head = line.slice(0, idx);
          tail = line.slice(idx);
        }
        const coloredHead = esc(head).replace(/^(\s*\/(?:sp|stonyperms)\b)/, '<span class="tok-cmd">$1</span>');
        return tail ? coloredHead + `<span class="tok-cmt">${esc(tail)}</span>` : coloredHead;
      }
      if (l === 'toml' || l === 'yaml' || l === 'yml' || l === 'bash' || l === 'sh') {
        if (/^\s*#/.test(line)) return `<span class="tok-cmt">${escaped}</span>`;
        if (/^\s*\[[^\]]+\]\s*$/.test(line)) return `<span class="tok-cmd">${escaped}</span>`;
        let out = escaped;
        out = out.replace(/^(\s*[A-Za-z0-9_.-]+)(\s*[:=])/, '<span class="tok-key">$1</span>$2');
        out = out.replace(/(&quot;[^&]*?&quot;)/g, '<span class="tok-str">$1</span>');
        out = out.replace(/(\s#.*)$/, '<span class="tok-cmt">$1</span>');
        return out;
      }
      if (l === 'json') {
        return escaped.replace(
          /(&quot;[^&]*?&quot;)(\s*:)|(&quot;[^&]*?&quot;)|\b(true|false|null|-?\d+(?:\.\d+)?)\b/g,
          (m, keyStr, colon, valStr, lit) => {
            if (keyStr) return `<span class="tok-key">${keyStr}</span>${colon}`;
            if (valStr) return `<span class="tok-str">${valStr}</span>`;
            return `<span class="tok-num">${lit}</span>`;
          }
        );
      }
      return escaped;
    }).join('\n');
  }

  function enhanceWikiArticle() {
    const article = document.getElementById('wiki-article');
    const mainEl = document.getElementById('wiki-main');
    if (!article) return;

    // 1. Wrap bare tables in responsive scroll container
    article.querySelectorAll('.wiki-body table').forEach(tbl => {
      if (tbl.parentElement && tbl.parentElement.classList.contains('wiki-table-wrap')) return;
      const wrap = document.createElement('div');
      wrap.className = 'wiki-table-wrap';
      tbl.parentNode.insertBefore(wrap, tbl);
      wrap.appendChild(tbl);
    });

    // 2. Frame code blocks with language/file header, syntax tinting, and Copy button
    article.querySelectorAll('.wiki-body pre').forEach(pre => {
      if (pre.parentElement && pre.parentElement.classList.contains('wiki-code')) return;
      const codeEl = pre.querySelector('code');
      const rawText = (codeEl ? codeEl.textContent : pre.textContent) || '';
      const lang = pre.getAttribute('data-lang') || (codeEl && codeEl.getAttribute('data-lang')) || '';
      const title = pre.getAttribute('data-title') || lang || 'code';

      const wrapper = document.createElement('div');
      wrapper.className = 'wiki-code';
      const hdr = document.createElement('div');
      hdr.className = 'wiki-code-hdr';
      hdr.innerHTML = `<span class="wiki-code-lang">${esc(title)}</span><button type="button" class="wiki-copy-btn">Copy</button>`;
      pre.parentNode.insertBefore(wrapper, pre);
      wrapper.appendChild(hdr);
      wrapper.appendChild(pre);

      if (codeEl && lang) {
        codeEl.innerHTML = highlightCodeText(rawText, lang);
      }

      const btn = hdr.querySelector('.wiki-copy-btn');
      btn.onclick = () => {
        const textToCopy = rawText.replace(/\n$/, '');
        const finish = () => {
          btn.textContent = '✓ Copied';
          btn.classList.add('copied');
          setTimeout(() => { btn.textContent = 'Copy'; btn.classList.remove('copied'); }, 1600);
        };
        if (navigator.clipboard && navigator.clipboard.writeText) {
          navigator.clipboard.writeText(textToCopy).then(finish).catch(() => {
            try {
              const ta = document.createElement('textarea');
              ta.value = textToCopy;
              ta.style.position = 'fixed';
              ta.style.opacity = '0';
              document.body.appendChild(ta);
              ta.select();
              document.execCommand('copy');
              document.body.removeChild(ta);
              finish();
            } catch {}
          });
        } else {
          finish();
        }
      };
    });

    // 3. Activate interactive tabs (platform tabs persist via localStorage)
    const activateTabGroup = (container, key) => {
      const btns = Array.from(container.querySelectorAll(':scope > .wiki-tab-bar > .wiki-tab-btn'));
      const panels = Array.from(container.querySelectorAll(':scope > .wiki-tab-panel'));
      if (!btns.length) return;
      const match = btns.find(b => b.dataset.tab === key) || btns[0];
      const activeKey = match.dataset.tab;
      btns.forEach(b => {
        const on = b.dataset.tab === activeKey;
        b.classList.toggle('active', on);
        b.setAttribute('aria-selected', on ? 'true' : 'false');
      });
      panels.forEach(p => p.classList.toggle('active', p.dataset.tab === activeKey));
    };

    article.querySelectorAll('.wiki-tabs').forEach(tabs => {
      const group = tabs.dataset.tabGroup || '';
      const initial = group === 'platform' ? STATE.wikiPlatform : (tabs.dataset.defaultTab || '');
      activateTabGroup(tabs, initial);
      tabs.querySelectorAll(':scope > .wiki-tab-bar > .wiki-tab-btn').forEach(btn => {
        btn.onclick = () => {
          const key = btn.dataset.tab;
          if (group === 'platform') {
            STATE.wikiPlatform = key;
            try { localStorage.setItem('stonyperms_wiki_platform', key); } catch {}
            article.querySelectorAll('.wiki-tabs[data-tab-group="platform"]').forEach(t => activateTabGroup(t, key));
          } else {
            activateTabGroup(tabs, key);
          }
        };
      });
    });

    // 4. Build heading IDs, anchor links, and right + inline TOC
    const headings = Array.from(article.querySelectorAll('.wiki-body > h2, .wiki-body > h3'));
    const usedIds = new Set();
    const tocItems = [];
    headings.forEach(h => {
      let id = h.id || slugifyHeading(h.textContent);
      let candidate = id;
      let n = 2;
      while (usedIds.has(candidate)) candidate = `${id}-${n++}`;
      h.id = candidate;
      usedIds.add(candidate);

      const label = h.textContent.trim();
      tocItems.push({ id: candidate, label, level: h.tagName.toLowerCase() });

      const anchor = document.createElement('button');
      anchor.type = 'button';
      anchor.className = 'wiki-anchor';
      anchor.title = 'Copy section link';
      anchor.textContent = '#';
      anchor.onclick = () => {
        const targetUrl = wikiHref(STATE.wikiSlug, candidate);
        try { window.history.replaceState({}, '', targetUrl); } catch {}
        if (navigator.clipboard && navigator.clipboard.writeText) {
          navigator.clipboard.writeText(window.location.href).then(() => toast('Section link copied')).catch(() => {});
        }
        h.scrollIntoView({ behavior: 'smooth', block: 'start' });
      };
      h.appendChild(anchor);
    });

    const tocRail = document.getElementById('wiki-toc');
    const tocList = document.getElementById('wiki-toc-list');
    const inlineToc = document.getElementById('wiki-inline-toc');
    const inlineList = document.getElementById('wiki-inline-toc-list');

    if (tocItems.length >= 2 && tocList) {
      tocList.innerHTML = tocItems.map((it, idx) => `
        <li>
          <button type="button" class="wiki-toc-link toc-${it.level} ${idx === 0 ? 'active' : ''}" data-toc-target="${esc(it.id)}">${esc(it.label)}</button>
        </li>
      `).join('');
      if (inlineList) {
        inlineList.innerHTML = tocItems.map(it => `
          <li class="toc-${it.level}"><a href="#${esc(it.id)}" data-toc-target="${esc(it.id)}">${esc(it.label)}</a></li>
        `).join('');
      }
      const scrollToTarget = (id) => {
        const el = document.getElementById(id);
        if (!el) return;
        try { window.history.replaceState({}, '', wikiHref(STATE.wikiSlug, id)); } catch {}
        el.scrollIntoView({ behavior: 'smooth', block: 'start' });
        tocList.querySelectorAll('.wiki-toc-link').forEach(b => b.classList.toggle('active', b.dataset.tocTarget === id));
      };
      tocList.querySelectorAll('[data-toc-target]').forEach(btn => {
        btn.onclick = () => scrollToTarget(btn.dataset.tocTarget);
      });
      if (inlineList) {
        inlineList.querySelectorAll('[data-toc-target]').forEach(a => {
          a.onclick = ev => { ev.preventDefault(); scrollToTarget(a.dataset.tocTarget); if (inlineToc) inlineToc.open = false; };
        });
      }
      if (mainEl) {
        mainEl.onscroll = () => {
          const top = mainEl.getBoundingClientRect().top + 80;
          let activeId = tocItems[0].id;
          for (const h of headings) {
            if (h.getBoundingClientRect().top <= top) activeId = h.id;
          }
          tocList.querySelectorAll('.wiki-toc-link').forEach(b => b.classList.toggle('active', b.dataset.tocTarget === activeId));
        };
      }
    } else {
      if (tocRail) tocRail.style.visibility = 'hidden';
      if (inlineToc) inlineToc.style.display = 'none';
    }

    // 5. In-page command table filters
    article.querySelectorAll('.wiki-cmd-filter').forEach(bar => {
      const input = bar.querySelector('input');
      const countEl = bar.querySelector('.wiki-cmd-count');
      const tableWrap = bar.nextElementSibling;
      if (!input || !tableWrap) return;
      const rows = Array.from(tableWrap.querySelectorAll('tbody tr'));
      const update = () => {
        const q = input.value.trim().toLowerCase();
        let shown = 0;
        rows.forEach(tr => {
          const ok = !q || tr.textContent.toLowerCase().includes(q);
          tr.style.display = ok ? '' : 'none';
          if (ok) shown++;
        });
        if (countEl) countEl.textContent = q ? `${shown} / ${rows.length} matching` : `${rows.length} commands`;
      };
      input.oninput = update;
      update();
    });

    // 6. Intercept internal /wiki/... (and legacy #/wiki/...) links inside article
    article.querySelectorAll('a[href^="/wiki"], a[href^="#/wiki"]').forEach(a => {
      a.onclick = ev => {
        if (isModifiedClick(ev)) return;
        ev.preventDefault();
        const rawHref = a.getAttribute('href') || '';
        const stripped = rawHref.startsWith('#/wiki') ? rawHref.slice(6) : rawHref.slice(5);
        const afterSlash = stripped.replace(/^\/+/, '');
        const parsed = parseWikiTarget(afterSlash || 'home');
        navigateWiki(parsed.slug, parsed.section);
      };
    });

    // 7. Scroll to pending section or reset scroll on slug change
    if (STATE.wikiSection) {
      const targetId = STATE.wikiSection;
      STATE.wikiSection = '';
      const targetEl = document.getElementById(targetId);
      if (targetEl) {
        targetEl.scrollIntoView({ block: 'start' });
      }
    } else if (STATE.lastWikiSlug !== STATE.wikiSlug) {
      if (mainEl) mainEl.scrollTop = 0;
      window.scrollTo(0, 0);
    }
    STATE.lastWikiSlug = STATE.wikiSlug;
  }

  /* ==================== Modals ==================== */

  function openModal(title, bodyHtml, footerHtml) {
    const root = document.getElementById('modal-root');
    root.innerHTML = `
      <div class="modal-box">
        <div class="modal-hdr">
          <h3>${esc(title)}</h3>
          <button type="button" class="row-del-btn" id="modal-close-x">×</button>
        </div>
        <div class="modal-body">${bodyHtml}</div>
        <div class="modal-ftr">${footerHtml || '<button type="button" class="btn btn-secondary btn-sm" id="modal-close-btn">Close</button>'}</div>
      </div>
    `;
    root.classList.remove('hidden');
    const closeBtn = document.getElementById('modal-close-btn');
    const closeX = document.getElementById('modal-close-x');
    if (closeBtn) closeBtn.onclick = closeModal;
    if (closeX) closeX.onclick = closeModal;
  }

  function closeModal() {
    const root = document.getElementById('modal-root');
    root.classList.add('hidden');
    root.innerHTML = '';
  }

  function buildContextSuggestionChips(targetInputId) {
    const pot = (STATE.editor && STATE.editor.potentialContexts) || { server: ['lobby', 'survival'], world: ['world'] };
    const pairs = [];
    Object.entries(pot).forEach(([k, vals]) => {
      (vals || []).slice(0, 5).forEach(v => pairs.push(`${k}=${v}`));
    });
    if (!pairs.length) return '';
    return `
      <div style="display:flex;flex-wrap:wrap;gap:4px">
        ${pairs.map(p => `<button type="button" class="preset-chip" data-ctx-suggest="${esc(p)}" data-target-in="${esc(targetInputId)}">+ ${esc(p)}</button>`).join('')}
      </div>
    `;
  }

  function bindContextSuggestionChips(inputEl) {
    document.querySelectorAll('[data-ctx-suggest]').forEach(btn => {
      btn.onclick = () => {
        const pair = btn.dataset.ctxSuggest;
        const parsed = parseContextsString(inputEl.value) || {};
        const idx = pair.indexOf('=');
        if (idx > 0) parsed[pair.slice(0, idx)] = pair.slice(idx + 1);
        inputEl.value = contextsToInputString(parsed);
      };
    });
  }

  function contextCatalog() {
    const pot = (STATE.editor && STATE.editor.potentialContexts) || {};
    const keys = Object.keys(pot).filter(k => Array.isArray(pot[k])).sort();
    return { pot, keys };
  }

  function contextPairDatalist() {
    const { pot } = contextCatalog();
    const options = [];
    Object.entries(pot).forEach(([k, vals]) => {
      (vals || []).slice(0, 30).forEach(v => options.push(`${k}=${v}`));
    });
    if (!options.length) return '';
    return `<datalist id="ctx-pair-list">${options.map(o => `<option value="${esc(o)}"></option>`).join('')}</datalist>`;
  }

  function openContextsModal(title, initial, onApply) {
    const { pot, keys } = contextCatalog();
    const rows = Object.entries(initial || {}).map(([k, v]) => ({ k, v }));
    if (!rows.length) rows.push({ k: 'server', v: (pot.server || [])[0] || '' });

    const valueOptions = key => (pot[key] || []).map(v => `<option value="${esc(v)}"></option>`).join('');

    openModal(title, `
      <datalist id="ctx-key-list">${keys.map(k => `<option value="${esc(k)}"></option>`).join('')}</datalist>
      <div id="ctx-row-wrap"></div>
      <button type="button" class="btn btn-secondary btn-sm" id="ctx-add-row">+ Add context</button>
      <div style="margin-top:12px;display:flex;flex-wrap:wrap;gap:4px">
        ${Object.entries(pot).slice(0, 5).flatMap(([k, vals]) =>
          (vals || []).slice(0, 4).map(v => `<button type="button" class="preset-chip" data-ctx-pair="${esc(k)}=${esc(v)}">+ ${esc(k)}=${esc(v)}</button>`)
        ).join('')}
      </div>
    `, `<button type="button" class="btn btn-primary btn-sm" id="ctx-apply">Apply Contexts</button>`);

    const draw = () => {
      const wrap = document.getElementById('ctx-row-wrap');
      if (!wrap) return;
      wrap.innerHTML = rows.map((row, idx) => `
        <div style="display:flex;gap:6px;margin-bottom:6px;align-items:center">
          <input class="field-input" style="flex:1" list="ctx-key-list" data-ctx-k="${idx}" value="${esc(row.k)}" placeholder="key (server, world, dimension-type, gamemode...)">
          <input class="field-input" style="flex:1" list="ctx-value-list-${idx}" data-ctx-v="${idx}" value="${esc(row.v)}" placeholder="value">
          <datalist id="ctx-value-list-${idx}">${valueOptions(row.k)}</datalist>
          <button type="button" class="row-del-btn" data-ctx-del="${idx}" title="Remove">×</button>
        </div>
      `).join('');
      wrap.querySelectorAll('[data-ctx-k]').forEach(inp => {
        inp.oninput = () => {
          const i = Number(inp.dataset.ctxK);
          rows[i].k = inp.value.trim();
          const dl = document.getElementById(`ctx-value-list-${i}`);
          if (dl) dl.innerHTML = valueOptions(rows[i].k);
        };
      });
      wrap.querySelectorAll('[data-ctx-v]').forEach(inp => {
        inp.oninput = () => { rows[Number(inp.dataset.ctxV)].v = inp.value; };
      });
      wrap.querySelectorAll('[data-ctx-del]').forEach(btn => {
        btn.onclick = () => { rows.splice(Number(btn.dataset.ctxDel), 1); draw(); };
      });
    };

    draw();
    document.getElementById('ctx-add-row').onclick = () => { rows.push({ k: '', v: '' }); draw(); };
    document.querySelectorAll('[data-ctx-pair]').forEach(btn => {
      btn.onclick = () => {
        const pair = btn.dataset.ctxPair;
        const idx = pair.indexOf('=');
        if (idx > 0) rows.push({ k: pair.slice(0, idx), v: pair.slice(idx + 1) });
        draw();
      };
    });
    document.getElementById('ctx-apply').onclick = () => {
      const out = {};
      rows.forEach(r => {
        const k = String(r.k || '').trim().toLowerCase();
        const v = String(r.v || '').trim();
        if (k && v) out[k] = v;
      });
      onApply(out);
      closeModal();
    };
  }

  let WIKI_SEARCH_CACHE = null;

  function buildWikiSearchIndex() {
    if (WIKI_SEARCH_CACHE) return WIKI_SEARCH_CACHE;
    const docs = window.STONYPERMS_WIKI || [];
    const entries = [];
    const parser = document.createElement('div');
    for (const d of docs) {
      parser.innerHTML = d.html || '';
      const plain = (parser.textContent || '').replace(/\s+/g, ' ').trim();
      entries.push({
        kind: 'WIKI',
        title: d.title,
        sub: `${d.category}${d.lead ? ' · ' + d.lead : ''}`,
        body: plain,
        keywords: (d.keywords || '').toLowerCase(),
        slug: d.slug,
        section: '',
        act: () => navigateWiki(d.slug)
      });
      const used = new Set();
      parser.querySelectorAll('h2, h3').forEach(h => {
        const text = h.textContent.trim();
        let id = h.id || slugifyHeading(text);
        let cand = id;
        let n = 2;
        while (used.has(cand)) cand = `${id}-${n++}`;
        used.add(cand);
        entries.push({
          kind: 'SECTION',
          title: text,
          sub: `${d.title} (${d.category})`,
          body: text,
          keywords: '',
          slug: d.slug,
          section: cand,
          act: () => navigateWiki(d.slug, cand)
        });
      });
    }
    WIKI_SEARCH_CACHE = entries;
    return entries;
  }

  function buildSnippet(text, query) {
    if (!text || !query) return '';
    const lower = text.toLowerCase();
    const idx = lower.indexOf(query);
    if (idx < 0) return '';
    const start = Math.max(0, idx - 38);
    const end = Math.min(text.length, idx + query.length + 58);
    const pre = (start > 0 ? '…' : '') + esc(text.slice(start, idx));
    const hit = `<mark>${esc(text.slice(idx, idx + query.length))}</mark>`;
    const post = esc(text.slice(idx + query.length, end)) + (end < text.length ? '…' : '');
    return pre + hit + post;
  }

  function openSearchModal() {
    const items = [];
    items.push({ kind: 'TOOL', title: 'Web Permissions Editor', sub: '/sp editor', body: 'visual permissions editor live save', act: () => navigate('/editor') });
    items.push({ kind: 'TOOL', title: 'Verbose Viewer', sub: '/sp verbose paste', body: 'trace permission checks verbose', act: () => navigate('/verbose') });
    items.push({ kind: 'TOOL', title: 'Permission Tree Viewer', sub: '/sp tree', body: 'browse registered permission nodes tree', act: () => navigate('/tree') });
    items.push({ kind: 'DEMO', title: 'Open Interactive Demo Editor', sub: 'Loads sample groups, tracks & users', body: 'interactive demo sample', act: () => { loadEditorSession(window.STONYPERMS_DEMO.editor, 'demo', '', ''); navigate('/editor'); } });
    buildWikiSearchIndex().forEach(e => items.push(e));
    if (STATE.editor) {
      STATE.editor.tracks.forEach(t => items.push({ kind: 'TRACK', title: t.name, sub: t.groups.join(' -> ') || '(empty)', body: t.groups.join(' '), act: () => { STATE.expandedTracks[t.name] = true; STATE.pendingTrackModal = t.name; navigate('/editor'); } }));
      STATE.editor.groups.forEach(g => items.push({ kind: 'GROUP', title: g.displayName || g.name, sub: `${g.name} · weight ${g.weight}`, body: g.name, act: () => { STATE.selected = { type: 'group', id: g.name }; navigate('/editor'); } }));
      STATE.editor.users.forEach(u => items.push({ kind: 'USER', title: u.username || u.uuid, sub: u.uuid, body: u.uuid, act: () => { STATE.selected = { type: 'user', id: u.uuid }; navigate('/editor'); } }));
    }

    openModal('Quick Search (Ctrl+K)', `
      <input type="text" id="global-search-input" class="field-input" placeholder="Search wiki pages, commands, config keys, platforms, groups...">
      <div id="global-search-results" style="display:flex;flex-direction:column;gap:5px;max-height:380px;overflow-y:auto"></div>
    `, '');

    const input = document.getElementById('global-search-input');
    const list = document.getElementById('global-search-results');
    const draw = () => {
      const q = input.value.trim().toLowerCase();
      let hits;
      if (!q) {
        hits = items.filter(it => it.kind !== 'SECTION').slice(0, 18);
      } else {
        const scored = [];
        for (const it of items) {
          const titleL = it.title.toLowerCase();
          const subL = it.sub.toLowerCase();
          const bodyL = (it.body || '').toLowerCase();
          const kwL = it.keywords || '';
          let score = 0;
          if (titleL === q) score = 100;
          else if (titleL.startsWith(q)) score = 80;
          else if (titleL.includes(q)) score = 60;
          else if (kwL.includes(q)) score = 50;
          else if (subL.includes(q)) score = 35;
          else if (it.kind === 'WIKI' && bodyL.includes(q)) score = 20;
          if (score > 0) scored.push({ it, score });
        }
        scored.sort((a, b) => b.score - a.score);
        hits = scored.slice(0, 22).map(s => s.it);
      }
      list.innerHTML = hits.map((it, idx) => {
        const snippet = q && it.kind === 'WIKI' ? buildSnippet(it.body, q) : '';
        return `
          <button type="button" class="dropdown-item" data-gs-idx="${idx}" style="border:1px solid var(--border);padding:8px 10px">
            <div class="gs-hit">
              <div class="gs-hit-top">
                <strong>${esc(it.title)}</strong>
                <span class="badge-pill type-permission">${esc(it.kind)}</span>
              </div>
              <span class="gs-hit-sub">${snippet || esc(it.sub)}</span>
            </div>
          </button>
        `;
      }).join('') || '<div style="color:var(--text-dim);padding:14px;text-align:center">No matches found</div>';
      list.querySelectorAll('[data-gs-idx]').forEach(btn => {
        btn.onclick = () => {
          closeModal();
          hits[Number(btn.dataset.gsIdx)].act();
        };
      });
    };
    input.oninput = draw;
    draw();
    input.focus();
  }

  // The suite, as the download panel presents it. Links point at the moving
  // "latest" ref and the nightly tag, so no release number is baked in here.
  const SUITE_DOWNLOADS = [
    {
      id: 'gate',
      name: 'StonyPerms Gate',
      gem: '/assets/gem-gate.svg',
      role: 'Go · Proxy Hub',
      tags: ['Minekube Gate', 'HTTP / SSE', 'Web UI'],
      what: 'Authoritative permission engine, SQL/file storage, HTTP/SSE API, and embedded StonyPermsWeb compiled straight into your Gate proxy.',
      artifactLabel: 'Build Method (No Standalone Binary)',
      artifacts: ['Go module — compiles into your Gate binary'],
      artifactHint: 'github.com/andreisugu/stonyperms-gate',
      ctaLabel: 'Setup Guide',
      ctaWiki: 'quick-start',
      release: 'https://github.com/andreisugu/stonyperms-gate/releases/latest',
      extra: ['Releases', 'https://github.com/andreisugu/stonyperms-gate/releases/latest']
    },
    {
      id: 'java',
      name: 'StonyPerms Java',
      gem: '/assets/gem-java.svg',
      role: 'Java 25 · Proxy & Backends',
      tags: ['Velocity 4.4', 'Paper / Folia', 'Fabric / Quilt', 'NeoForge', 'MC 26.4.1'],
      what: 'Full Velocity proxy hub with embedded Web UI, plus Paper/Folia (Vault &amp; PlaceholderAPI), Fabric/Quilt, and NeoForge adapters.',
      artifactLabel: 'Release JARs',
      artifacts: ['stonyperms-java-<platform>.jar'],
      artifactHint: 'velocity · paper · fabric · neoforge',
      release: 'https://github.com/andreisugu/stonyperms-java/releases/latest',
      extra: ['Nightly', 'https://github.com/andreisugu/stonyperms-java/releases/tag/nightly']
    },
    {
      id: 'pumpkin',
      name: 'StonyPerms Pumpkin',
      gem: '/assets/gem-pumpkin.svg',
      role: 'Rust WASM · Standalone & Bridge',
      tags: ['PumpkinMC 0.3.1', 'JSON', 'SQLite', 'Bridge'],
      what: 'Native WebAssembly component for PumpkinMC. Run standalone with JSON or SQLite, or bridge to a Gate or Velocity hub.',
      artifactLabel: 'WASM Components',
      artifacts: ['stonyperms-pumpkin-<ver>.wasm', 'stonyperms-pumpkin-<ver>-sqlite.wasm'],
      artifactHint: '',
      release: 'https://github.com/andreisugu/stonyperms-pumpkin/releases/latest',
      extra: ['Nightly', 'https://github.com/andreisugu/stonyperms-pumpkin/releases/tag/nightly']
    }
  ];

  function renderSuiteDownloadCards() {
    const dlIcon = `<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M8 2.5v7.5"/><path d="M4.75 7.25 8 10.5l3.25-3.25"/><path d="M2.5 13h11"/></svg>`;
    const arrowIcon = `<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3.5 8h9"/><path d="M8.75 4.25 12.5 8l-3.75 3.75"/></svg>`;
    return SUITE_DOWNLOADS.map(item => {
      const extra = item.extra
        ? `<a href="${item.extra[1]}" target="_blank" rel="noopener noreferrer" class="btn btn-secondary btn-sm dl-btn-sec">${item.extra[0]}</a>`
        : '';
      const primaryBtn = item.ctaWiki
        ? `<a href="${esc(wikiHref(item.ctaWiki))}" data-modal-wiki="${esc(item.ctaWiki)}" class="btn btn-primary btn-sm dl-btn-main">${arrowIcon}<span>${esc(item.ctaLabel || 'Setup Guide')}</span></a>`
        : `<a href="${item.release}" target="_blank" rel="noopener noreferrer" class="btn btn-primary btn-sm dl-btn-main">${dlIcon}<span>${esc(item.ctaLabel || 'Latest Release')}</span></a>`;
      const tags = item.tags.map(t => `<span class="dl-tag">${t}</span>`).join('');
      const files = item.artifacts.map(f => `<div class="dl-artifact-line">${esc(f)}</div>`).join('');
      const hint = item.artifactHint ? `<div class="dl-artifact-hint">${esc(item.artifactHint)}</div>` : '';
      return `
        <article class="dl-card dl-card--${item.id}">
          <div class="dl-top">
            <div class="dl-gem-wrap">
              <img class="dl-gem" src="${item.gem}" alt="${esc(item.name)} gem" width="1024" height="1024" loading="lazy" decoding="async">
            </div>
            <div class="dl-head">
              <h3>${item.name}</h3>
              <span class="dl-role">${item.role}</span>
            </div>
          </div>
          <div class="dl-tags">${tags}</div>
          <p class="dl-desc">${item.what}</p>
          <div class="dl-artifact-box">
            <span class="dl-artifact-label">${item.artifactLabel}</span>
            ${files}
            ${hint}
          </div>
          <div class="dl-links">
            ${primaryBtn}
            ${extra}
          </div>
        </article>`;
    }).join('');
  }

  function openDownloadModal() {
    openModal('Download StonyPerms', `
      <div class="dl-intro">
        <p>Three repositories, one permission system — every release is tagged in lockstep across Gate, Java, and Pumpkin.</p>
      </div>
      <div class="dl-grid">${renderSuiteDownloadCards()}</div>
      <div class="dl-callout">
        <span>Building a custom Gate binary? <a href="https://github.com/andreisugu/gate-plugin-builder" target="_blank" rel="noopener noreferrer">gate-plugin-builder</a> resolves and compiles plugins automatically. Step-by-step setup lives in the <a href="${esc(wikiHref('quick-start'))}" data-modal-wiki="quick-start">Quick Start guide</a>.</span>
      </div>
    `);
    const box = document.querySelector('#modal-root .modal-box');
    if (box) box.classList.add('modal-wide', 'modal-download');
    document.querySelectorAll('#modal-root [data-modal-wiki]').forEach(a => {
      a.onclick = ev => {
        if (isModifiedClick(ev)) return;
        ev.preventDefault();
        closeModal();
        navigateWiki(a.dataset.modalWiki);
      };
    });
  }

  async function openSaveModal() {
    const payload = buildSavePayload();
    let liveResult = null;
    let liveErr = '';

    if (STATE.mode === 'live' && STATE.apiBase && STATE.sessionToken) {
      try {
        const resp = await fetch(`${STATE.apiBase}/v1/editor/sessions/${encodeURIComponent(STATE.sessionToken)}/save`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload)
        });
        const json = await resp.json();
        if (!resp.ok) throw new Error(json.message || `HTTP ${resp.status}`);
        liveResult = json;
        STATE.dirtyCount = 0;
        STATE.deletedGroups.clear();
        STATE.deletedTracks.clear();
        STATE.deletedUsers.clear();
        if (STATE.editor.metadata) STATE.editor.metadata.revision = json.revision;
        STATE.baseline = deepClone(STATE.editor);
        render();
      } catch (e) {
        liveErr = e.message || String(e);
      }
    }

    const applyCode = (liveResult && liveResult.applyCode) || '';
    let pasteApplyCode = '';
    let pasteErr = '';
    if (!liveResult && STATE.mode !== 'demo' && STATE.pasteRelay) {
      const ctrl = new AbortController();
      const timer = setTimeout(() => ctrl.abort(), 8000);
      try {
        const keyBytes = crypto.getRandomValues(new Uint8Array(32));
        const keyB64 = bytesToBase64Url(keyBytes);
        const envelope = await sealSp1eEnvelope(0x02, keyBytes, JSON.stringify(payload));
        const resp = await fetch(`${STATE.pasteRelay}/v1/pastes`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/octet-stream', 'Accept': 'application/json' },
          credentials: 'omit',
          redirect: 'error',
          cache: 'no-store',
          referrerPolicy: 'no-referrer',
          signal: ctrl.signal,
          body: envelope
        });
        if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
        const resBytes = await readResponseBytesCapped(resp, 64 * 1024);
        const resJson = JSON.parse(new TextDecoder('utf-8', { fatal: true }).decode(resBytes));
        if (!resJson || !/^[A-Za-z0-9_-]{8,32}$/.test(String(resJson.id || ''))) {
          throw new Error('Relay returned invalid paste id');
        }
        pasteApplyCode = `p1_${resJson.id}.${keyB64}`;
        // Keep STATE.baseline intact so re-saves stay cumulative if this p1_ code is not applied yet.
        STATE.lastPasteSavedDirtyCount = STATE.dirtyCount;
        render();
      } catch (e) {
        pasteErr = e && e.name === 'AbortError' ? 'Request timed out (8s)' : (e.message || String(e));
      } finally {
        clearTimeout(timer);
      }
    }

    let portableCode = '';
    let portableErr = '';
    if (!liveResult && !pasteApplyCode) {
      const serializedBytes = new TextEncoder().encode(JSON.stringify(payload)).byteLength;
      if (serializedBytes > 64 * 1024) {
        portableErr = `Payload is ${Math.ceil(serializedBytes / 1024)} KiB (over the 64 KiB portable code limit). Check your web_paste_url relay, use the live Gate/Velocity hub, or export a JSON backup.`;
      } else {
        try {
          portableCode = await encodePortableSp1(payload, STATE.baseline ? 'sp2_' : 'sp1_');
        } catch {
          portableCode = '';
        }
      }
    }
    const preferredCode = applyCode || pasteApplyCode || portableCode;
    const cmdSpec = resolveApplyCommandSpec(STATE.editor && STATE.editor.metadata && STATE.editor.metadata.commandAlias);
    const primaryAlias = cmdSpec.primaryAlias;
    const secondaryAlias = cmdSpec.secondaryAlias;
    const primaryLabel = cmdSpec.primaryLabel;
    const secondaryLabel = cmdSpec.secondaryLabel;
    const primaryCmd = preferredCode ? `/${primaryAlias} applyedits ${preferredCode}` : '';
    const portableCodeOnly = preferredCode.startsWith('sp1_') || preferredCode.startsWith('sp2_') || preferredCode.startsWith('p1_');
    const secondaryCmd = portableCodeOnly ? `/${secondaryAlias} applyedits ${preferredCode}` : '';
    const tooLong = preferredCode.length > 256;
    const isDeltaFallback = Boolean(!liveResult && !pasteApplyCode && portableCode && portableCode.startsWith('sp2_'));

    let banner = '';
    if (liveResult) {
      banner = `<div class="val-pill val-true" style="padding:10px 12px;width:100%;justify-content:flex-start">
        ✔ Applied live to Gate (Revision #${esc(liveResult.revision)}: ${esc(liveResult.groupsUpdated)} groups updated, ${esc(liveResult.tracksUpdated)} tracks, ${esc(liveResult.usersUpdated)} users)
      </div>`;
    } else if (pasteApplyCode) {
      banner = `<div class="save-e2e-banner">
        <div class="save-e2e-banner-title">✔ Encrypted locally in your browser (AES-256-GCM)</div>
        <div class="save-e2e-banner-sub">
          Zero-knowledge relay <code>${esc(relayHostLabel(STATE.pasteRelay))}</code> never sees plaintext or the key. Auto-expires in <strong>1 hour</strong> and is deleted immediately on apply.
        </div>
      </div>`;
    } else if (STATE.mode === 'demo') {
      banner = `<div class="val-pill val-undefined" style="padding:10px 12px;width:100%;justify-content:flex-start">
        Demo Session — Copy the portable code below or export JSON to apply to a real server.
      </div>`;
    } else if (liveErr) {
      banner = `<div class="val-pill val-false" style="padding:10px 12px;width:100%;justify-content:flex-start">
        Live save failed (${esc(liveErr)}) — use the fallback code below.
      </div>`;
    } else if (pasteErr && portableErr) {
      banner = `<div class="val-pill val-false" style="padding:10px 12px;width:100%;justify-content:flex-start;white-space:normal">
        Encrypted paste upload failed (${esc(pasteErr)}). ${esc(portableErr)}
      </div>`;
    } else if (pasteErr) {
      banner = `<div class="val-pill val-false" style="padding:10px 12px;width:100%;justify-content:flex-start;white-space:normal">
        Encrypted paste upload failed (${esc(pasteErr)}) — using offline portable code / .spedit fallback below.
      </div>`;
    } else if (portableErr) {
      banner = `<div class="val-pill val-false" style="padding:10px 12px;width:100%;justify-content:flex-start;white-space:normal">
        ${esc(portableErr)}
      </div>`;
    } else {
      banner = `<div class="val-pill val-true" style="padding:10px 12px;width:100%;justify-content:flex-start">
        Run the short command below in Minecraft or Gate console to apply your changes:
      </div>`;
    }

    const deltaFallbackNote = isDeltaFallback ? `
      <div class="save-delta-note">
        Note: <code>sp2_</code> is a delta-only code — apply it in-game with <code>/${esc(primaryAlias)} applyedits</code> (it cannot be opened standalone without the original base snapshot).
      </div>
    ` : '';

    const diff = (liveResult && Array.isArray(liveResult.diff)) ? liveResult.diff : [];
    const diffLine = line => {
      const prefix = String(line).charAt(0);
      const color = prefix === '+' ? 'var(--diff-add)' : prefix === '-' ? 'var(--diff-del)' : 'var(--diff-mod)';
      return `<div style="font-family:var(--mono);font-size:12px;line-height:1.5;color:${color}">${esc(line)}</div>`;
    };
    const diffHtml = diff.length ? `
      <div class="field-group">
        <label>Changes Applied (${diff.length})</label>
        <div style="max-height:220px;overflow:auto;background:var(--bg-elevated);border:1px solid var(--border);border-radius:6px;padding:8px 10px">
          ${diff.map(diffLine).join('')}
        </div>
      </div>
    ` : '';

    const commandFieldsHtml = primaryCmd ? `
      <div class="field-group">
        <label>${esc(primaryLabel)}</label>
        <div style="display:flex;gap:8px">
          <input type="text" readonly class="field-input" style="font-family:var(--mono)" id="save-primary-cmd" value="${esc(primaryCmd)}">
          <button type="button" class="btn btn-primary btn-sm" id="btn-copy-primary">Copy</button>
        </div>
      </div>
      <div class="field-group" style="display:${secondaryCmd ? 'block' : 'none'}">
        <label>${esc(secondaryLabel)}</label>
        <div style="display:flex;gap:8px">
          <input type="text" readonly class="field-input" style="font-family:var(--mono)" id="save-secondary-cmd" value="${esc(secondaryCmd)}">
          <button type="button" class="btn btn-secondary btn-sm" id="btn-copy-secondary">Copy</button>
        </div>
      </div>
    ` : '';

    const transferHtml = preferredCode ? `
      <details style="margin-top:6px">
        <summary style="cursor:pointer;color:var(--text-muted);font-size:12px">Transfer / apply on another server</summary>
        <div style="margin-top:10px">${commandFieldsHtml}</div>
      </details>
    ` : '';

    const longWarning = (!liveResult && tooLong) ? `
      <div class="val-pill val-false" style="padding:10px 12px;width:100%;justify-content:flex-start;white-space:normal">
        This code is ${preferredCode.length} characters — Minecraft chat allows 256. Download the <code>.spedit</code> file, place it in the server's <code>imports/</code> folder (Gate: <code>config/stonyperms/imports/</code>; Java: <code>data/imports/</code>), then run <code>/${esc(primaryAlias)} applyedits file &lt;name&gt;</code>.
      </div>
    ` : '';

    openModal('Save Web Editor Changes', `
      ${banner}
      ${deltaFallbackNote}
      ${diffHtml}
      ${longWarning}
      ${liveResult ? transferHtml : commandFieldsHtml}
      <div class="field-group">
        <label>Backup / Transfer</label>
        <div style="display:flex;gap:8px;flex-wrap:wrap">
          ${preferredCode ? `<button type="button" class="btn btn-secondary btn-sm" id="btn-download-spedit">${pasteApplyCode ? 'Download .spedit Backup' : 'Download .spedit Code'}</button>` : ''}
          <button type="button" class="btn btn-secondary btn-sm" id="btn-download-json">Download Snapshot JSON</button>
        </div>
      </div>
    `);

    const copyText = (id, msg) => {
      const el = document.getElementById(id);
      if (!el) return;
      navigator.clipboard.writeText(el.value).then(() => toast(msg)).catch(() => { el.select(); toast('Selected command'); });
    };
    const btnPrimary = document.getElementById('btn-copy-primary');
    if (btnPrimary) btnPrimary.onclick = () => copyText('save-primary-cmd', `Copied /${primaryAlias} applyedits command!`);
    const btnSecondary = document.getElementById('btn-copy-secondary');
    if (btnSecondary) btnSecondary.onclick = () => copyText('save-secondary-cmd', `Copied /${secondaryAlias} applyedits command!`);
    const btnJson = document.getElementById('btn-download-json');
    if (btnJson) btnJson.onclick = () => {
      const blob = new Blob([JSON.stringify(payload, null, 2)], { type: 'application/json' });
      const a = document.createElement('a');
      a.href = URL.createObjectURL(blob);
      a.download = 'stonyperms-edits.json';
      a.click();
    };
    const btnSpEdit = document.getElementById('btn-download-spedit');
    if (btnSpEdit && preferredCode) btnSpEdit.onclick = () => {
      const blob = new Blob([preferredCode], { type: 'text/plain' });
      const a = document.createElement('a');
      a.href = URL.createObjectURL(blob);
      a.download = 'stonyperms-changes.spedit';
      a.click();
    };
  }

  function openImportExportModal() {
    openModal('Import / Export Snapshot', `
      <div class="field-group">
        <label>Paste sp1_ code or JSON Snapshot</label>
        <textarea id="import-text" class="field-textarea" placeholder="Paste sp1_... code or JSON snapshot here..."></textarea>
      </div>
    `, `
      <button type="button" class="btn btn-secondary btn-sm" id="btn-export-now">Export Current JSON</button>
      <button type="button" class="btn btn-primary btn-sm" id="btn-do-import">Load Into Editor</button>
    `);

    document.getElementById('btn-export-now').onclick = () => {
      const json = JSON.stringify(STATE.editor || buildSavePayload(), null, 2);
      document.getElementById('import-text').value = json;
      toast('Exported editor state to text box');
    };
    document.getElementById('btn-do-import').onclick = async () => {
      const raw = document.getElementById('import-text').value.trim();
      if (!raw) return;
      try {
        const checked = validateStandaloneImportCode(raw);
        const parsed = checked.startsWith('sp1_') ? await decodePortableSp1(checked) : JSON.parse(checked);
        if (!parsed.groups && !parsed.users) throw new Error('Missing groups or users arrays');
        const wrapped = parsed.metadata ? parsed : {
          token: 'imported',
          metadata: { commandAlias: 'sp', actor: 'Imported', defaultGroup: 'default', liveSave: false },
          groups: parsed.groups || [],
          tracks: parsed.tracks || [],
          users: parsed.users || [],
          knownPermissions: (window.STONYPERMS_DEMO.editor.knownPermissions || []),
          potentialContexts: (window.STONYPERMS_DEMO.editor.potentialContexts || {})
        };
        loadEditorSession(wrapped, 'portable', '', '');
        closeModal();
        render();
        toast('Snapshot loaded cleanly!');
      } catch (err) {
        toast('Import failed: ' + err.message, true);
      }
    };
  }

  function openCreateGroupModal() {
    openModal('Create New Group', `
      <div class="field-group"><label>Name (lowercase a-z0-9_+-)</label><input id="cg-name" class="field-input" placeholder="e.g. mvip"></div>
      <div class="field-group"><label>Weight</label><input id="cg-weight" type="number" class="field-input" value="20"></div>
      <div class="field-group"><label>Display Name (optional)</label><input id="cg-display" class="field-input" placeholder="e.g. MVIP"></div>
    `, `<button type="button" class="btn btn-primary btn-sm" id="cg-submit">Create Group</button>`);
    document.getElementById('cg-submit').onclick = () => {
      const name = document.getElementById('cg-name').value.trim().toLowerCase();
      if (!/^[a-z0-9_+-]{1,64}$/.test(name)) return toast('Invalid group name', true);
      if (STATE.editor.groups.some(g => g.name === name)) return toast('Group already exists', true);
      const weight = parseInt(document.getElementById('cg-weight').value || '0', 10) || 0;
      const displayName = document.getElementById('cg-display').value.trim();
      STATE.editor.groups.push({ name, displayName, weight, parents: [], nodes: [], meta: {}, metaEntries: [], prefixes: [], suffixes: [] });
      STATE.editor.groups.sort((a, b) => (b.weight - a.weight) || a.name.localeCompare(b.name));
      STATE.deletedGroups.delete(name);
      STATE.selected = { type: 'group', id: name };
      markDirty();
      closeModal();
      render();
    };
  }

  function openCloneGroupModal(sourceGroup) {
    openModal(`Clone Group: ${sourceGroup.name}`, `
      <div class="field-group"><label>New Group Name (lowercase a-z0-9_+-)</label><input id="clg-name" class="field-input" value="${esc(sourceGroup.name)}-copy"></div>
      <div class="field-group"><label>Weight</label><input id="clg-weight" type="number" class="field-input" value="${esc(sourceGroup.weight || 0)}"></div>
      <div class="field-group"><label>Display Name (optional)</label><input id="clg-display" class="field-input" value="${esc(sourceGroup.displayName || '')}"></div>
    `, `<button type="button" class="btn btn-primary btn-sm" id="clg-submit">Clone Group</button>`);
    document.getElementById('clg-submit').onclick = () => {
      const name = document.getElementById('clg-name').value.trim().toLowerCase();
      if (!/^[a-z0-9_+-]{1,64}$/.test(name)) return toast('Invalid group name', true);
      if (STATE.editor.groups.some(g => g.name === name)) return toast('Group already exists', true);
      const clone = deepClone(sourceGroup);
      clone.name = name;
      clone.weight = parseInt(document.getElementById('clg-weight').value || '0', 10) || 0;
      clone.displayName = document.getElementById('clg-display').value.trim();
      STATE.editor.groups.push(clone);
      STATE.editor.groups.sort((a, b) => (b.weight - a.weight) || a.name.localeCompare(b.name));
      STATE.deletedGroups.delete(name);
      STATE.selected = { type: 'group', id: name };
      markDirty();
      closeModal();
      toast(`Cloned '${sourceGroup.name}' to '${name}'`);
      render();
    };
  }

  function openCreateTrackModal() {
    openModal('Create Promotion Track', `
      <div class="field-group"><label>Track Name</label><input id="ct-name" class="field-input" placeholder="e.g. builders"></div>
      <div class="field-group"><label>Ordered Groups (comma-separated)</label><input id="ct-groups" class="field-input" placeholder="default, vip, vipplus"></div>
    `, `<button type="button" class="btn btn-primary btn-sm" id="ct-submit">Create Track</button>`);
    document.getElementById('ct-submit').onclick = () => {
      const name = document.getElementById('ct-name').value.trim().toLowerCase();
      if (!/^[a-z0-9_+-]{1,64}$/.test(name)) return toast('Invalid track name', true);
      if (STATE.editor.tracks.some(t => t.name === name)) return toast('Track already exists', true);
      const groups = document.getElementById('ct-groups').value.split(/[,\s]+/).map(s => s.trim().toLowerCase()).filter(Boolean);
      for (const gn of groups) {
        if (!STATE.editor.groups.some(g => g.name === gn)) return toast(`Unknown group: ${gn}`, true);
      }
      STATE.editor.tracks.push({ name, groups });
      STATE.expandedTracks[name] = true;
      STATE.deletedTracks.delete(name);
      markDirty();
      closeModal();
      render();
    };
  }

  function openEditTrackModal(trackName) {
    const tr = STATE.editor.tracks.find(t => t.name === trackName);
    if (!tr) return;
    let working = tr.groups.slice();

    const drawModal = () => {
      const available = STATE.editor.groups.map(g => g.name).filter(g => !working.includes(g));
      openModal(`Edit Track: ${tr.name}`, `
        <div class="field-group">
          <label>Ordered Promotion Ladder (lowest → highest)</label>
          <div class="track-step-list">
            ${working.map((gn, idx) => `
              <div class="track-step">
                <span class="track-step-name"><span class="track-step-idx">#${idx + 1}</span> ${esc(gn)}</span>
                <div style="display:flex;gap:4px">
                  <button type="button" class="btn btn-secondary btn-xs" data-tr-up="${idx}" ${idx === 0 ? 'disabled' : ''}>▲</button>
                  <button type="button" class="btn btn-secondary btn-xs" data-tr-dn="${idx}" ${idx === working.length - 1 ? 'disabled' : ''}>▼</button>
                  <button type="button" class="row-del-btn" data-tr-rm="${idx}">×</button>
                </div>
              </div>
            `).join('') || '<div style="color:var(--text-dim);font-size:12px">No groups on this track yet.</div>'}
          </div>
        </div>
        ${available.length ? `
          <div class="field-group">
            <label>Add Group to Track</label>
            <div style="display:flex;gap:8px">
              <select id="et-add-sel" class="field-input">
                ${available.map(gn => `<option value="${esc(gn)}">${esc(gn)}</option>`).join('')}
              </select>
              <button type="button" class="btn btn-secondary btn-sm" id="et-add-btn">+ Append</button>
            </div>
          </div>
        ` : ''}
        <div class="field-group">
          <label>Clone Track As (optional)</label>
          <div style="display:flex;gap:8px">
            <input id="et-clone-name" class="field-input" placeholder="${esc(tr.name)}_copy">
            <button type="button" class="btn btn-secondary btn-sm" id="et-clone-btn">Clone</button>
          </div>
        </div>
      `, `
        <button type="button" class="btn btn-danger btn-sm" id="et-delete">Delete Track</button>
        <button type="button" class="btn btn-primary btn-sm" id="et-save">Save Track</button>
      `);

      document.querySelectorAll('[data-tr-up]').forEach(b => {
        b.onclick = () => {
          const i = Number(b.dataset.trUp);
          if (i > 0) { [working[i - 1], working[i]] = [working[i], working[i - 1]]; drawModal(); }
        };
      });
      document.querySelectorAll('[data-tr-dn]').forEach(b => {
        b.onclick = () => {
          const i = Number(b.dataset.trDn);
          if (i < working.length - 1) { [working[i + 1], working[i]] = [working[i], working[i + 1]]; drawModal(); }
        };
      });
      document.querySelectorAll('[data-tr-rm]').forEach(b => {
        b.onclick = () => { working.splice(Number(b.dataset.trRm), 1); drawModal(); };
      });
      const addBtn = document.getElementById('et-add-btn');
      if (addBtn) {
        addBtn.onclick = () => {
          const v = document.getElementById('et-add-sel').value;
          if (v && !working.includes(v)) { working.push(v); drawModal(); }
        };
      }
      document.getElementById('et-clone-btn').onclick = () => {
        const cloneName = document.getElementById('et-clone-name').value.trim().toLowerCase();
        if (!/^[a-z0-9_+-]{1,64}$/.test(cloneName)) return toast('Invalid track name', true);
        if (STATE.editor.tracks.some(t => t.name === cloneName)) return toast('Track already exists', true);
        STATE.editor.tracks.push({ name: cloneName, groups: working.slice() });
        STATE.expandedTracks[cloneName] = true;
        STATE.deletedTracks.delete(cloneName);
        markDirty();
        closeModal();
        toast(`Cloned track '${tr.name}' to '${cloneName}'`);
        render();
      };
      document.getElementById('et-delete').onclick = () => {
        STATE.editor.tracks = STATE.editor.tracks.filter(t => t.name !== tr.name);
        STATE.deletedTracks.add(tr.name);
        markDirty();
        closeModal();
        render();
      };
      document.getElementById('et-save').onclick = () => {
        tr.groups = working.slice();
        markDirty();
        closeModal();
        render();
      };
    };

    drawModal();
  }

  function openCreateUserModal() {
    openModal('Add User', `
      <div class="field-group"><label>Username</label><input id="cu-name" class="field-input" placeholder="e.g. Notch"></div>
      <div class="field-group"><label>UUID (optional — auto-derived offline if empty)</label><input id="cu-uuid" class="field-input" placeholder="00000000-0000-0000-0000-000000000000"></div>
    `, `<button type="button" class="btn btn-primary btn-sm" id="cu-submit">Add User</button>`);
    document.getElementById('cu-submit').onclick = () => {
      const username = document.getElementById('cu-name').value.trim();
      const rawUuid = document.getElementById('cu-uuid').value.trim();
      const defaultGroup = (STATE.editor.metadata && STATE.editor.metadata.defaultGroup) || 'default';
      const result = resolveNewUserEntry(STATE.editor.users, username, rawUuid, defaultGroup);
      if (result.error) return toast(result.error, true);
      const id = result.user.uuid;
      const idLower = id.toLowerCase();
      STATE.editor.users.push(result.user);
      for (const delId of Array.from(STATE.deletedUsers)) {
        if (String(delId || '').toLowerCase() === idLower) STATE.deletedUsers.delete(delId);
      }
      STATE.selected = { type: 'user', id };
      markDirty();
      closeModal();
      render();
    };
  }

  function openEditNodeModal(entity, row) {
    const expiryPresets = `
      <div class="preset-pills" style="margin-top:4px">
        ${['never', '1h', '12h', '1d', '7d', '30d'].map(p => `<button type="button" class="preset-chip" data-en-exp="${p}">${p}</button>`).join('')}
      </div>
    `;

    if (row.rowId === 'displayname:0' || row.rowId === 'weight:0') {
      const isWeight = row.rowId === 'weight:0';
      openModal(`Edit ${isWeight ? 'Weight' : 'Display Name'}`, `
        <div class="field-group">
          <label>${isWeight ? 'Weight (integer)' : 'Display Name'}</label>
          <input id="en-val" type="${isWeight ? 'number' : 'text'}" class="field-input" value="${esc(row.rawKey)}">
        </div>
      `, `<button type="button" class="btn btn-primary btn-sm" id="en-save">Save Changes</button>`);
      document.getElementById('en-save').onclick = () => {
        const v = document.getElementById('en-val').value.trim();
        if (isWeight) entity.weight = parseInt(v || '0', 10) || 0;
        else entity.displayName = v;
        markDirty();
        closeModal();
        render();
      };
      return;
    }

    const isPerm = row.badge === 'PERMISSION';
    const isParent = row.badge === 'INHERITANCE';
    const isAffix = row.badge === 'PREFIX' || row.badge === 'SUFFIX';
    const isMeta = row.badge === 'META';

    const curKey = isMeta ? (row.ref ? row.ref.key : row.metaKey)
      : isAffix ? String(row.ref.priority || 0)
      : isParent ? row.ref.group
      : row.ref.key;
    const curVal = isMeta ? (row.ref ? row.ref.value : row.metaVal)
      : isAffix ? row.ref.value
      : '';

    openModal(`Edit ${row.badge}`, `
      ${isPerm ? `
        <div class="field-group"><label>Permission Node</label><input id="en-key" class="field-input" style="font-family:var(--mono)" value="${esc(curKey)}"></div>
        <div class="field-group">
          <label>Value</label>
          <select id="en-bool" class="field-input">
            <option value="true" ${row.value ? 'selected' : ''}>true (Allow)</option>
            <option value="false" ${!row.value ? 'selected' : ''}>false (Deny)</option>
          </select>
        </div>
      ` : ''}
      ${isParent ? `
        <div class="field-group">
          <label>Parent Group</label>
          <select id="en-key" class="field-input">
            ${STATE.editor.groups.map(g => `<option value="${esc(g.name)}" ${curKey === g.name ? 'selected' : ''}>${esc(g.name)}</option>`).join('')}
          </select>
        </div>
      ` : ''}
      ${isAffix ? `
        <div class="field-group"><label>Priority</label><input id="en-key" type="number" class="field-input" value="${esc(curKey)}"></div>
        <div class="field-group">
          <label>Affix Text <span id="en-affix-preview" class="mc-preview-pill" style="margin-left:8px">${renderMcText(curVal)}</span></label>
          <input id="en-val" class="field-input" value="${esc(curVal)}">
        </div>
      ` : ''}
      ${isMeta ? `
        <div class="field-group"><label>Meta Key</label><input id="en-key" class="field-input" value="${esc(curKey)}"></div>
        <div class="field-group"><label>Meta Value</label><input id="en-val" class="field-input" value="${esc(curVal)}"></div>
      ` : ''}
      <div class="field-group">
        <label>Expiry (duration e.g. 7d, unix epoch, or never)</label>
        <input id="en-exp" class="field-input" value="${row.expiry ? esc(formatDuration(Math.max(1, row.expiry - Math.floor(Date.now() / 1000)))) : 'never'}">
        ${expiryPresets}
      </div>
      <div class="field-group">
        <label>Contexts (autocomplete: server, world, dimension-type, gamemode)</label>
        <input id="en-ctx" class="field-input" list="ctx-pair-list" value="${esc(contextsToInputString(row.contexts))}" placeholder="none">
        ${contextPairDatalist()}
      </div>
    `, `<button type="button" class="btn btn-primary btn-sm" id="en-save">Save Changes</button>`);

    const expIn = document.getElementById('en-exp');
    document.querySelectorAll('[data-en-exp]').forEach(btn => {
      btn.onclick = () => { expIn.value = btn.dataset.enExp; };
    });
    const ctxIn = document.getElementById('en-ctx');
    bindContextSuggestionChips(ctxIn);

    const valIn = document.getElementById('en-val');
    if (isAffix && valIn) {
      valIn.oninput = () => {
        const pv = document.getElementById('en-affix-preview');
        if (pv) pv.innerHTML = renderMcText(valIn.value);
      };
    }

    document.getElementById('en-save').onclick = () => {
      const nextExp = parseExpiryInput(expIn.value);
      if (nextExp === null) return toast('Invalid expiry format (use e.g. 7d, 1h, unix epoch, or never)', true);
      const nextCtx = parseContextsString(ctxIn.value);
      const k = document.getElementById('en-key').value.trim();

      if (isPerm) {
        if (!k) return toast('Permission key cannot be empty', true);
        row.ref.key = k;
        row.ref.value = document.getElementById('en-bool').value === 'true';
        if (nextExp) row.ref.expiry = nextExp; else delete row.ref.expiry;
        if (nextCtx) row.ref.contexts = nextCtx; else delete row.ref.contexts;
      } else if (isParent) {
        row.ref.group = k.toLowerCase();
        if (nextExp) row.ref.expiry = nextExp; else delete row.ref.expiry;
        if (nextCtx) row.ref.contexts = nextCtx; else delete row.ref.contexts;
      } else if (isAffix) {
        row.ref.priority = parseInt(k || '0', 10) || 0;
        row.ref.value = valIn.value;
        if (nextExp) row.ref.expiry = nextExp; else delete row.ref.expiry;
        if (nextCtx) row.ref.contexts = nextCtx; else delete row.ref.contexts;
      } else if (isMeta) {
        if (!k) return toast('Meta key cannot be empty', true);
        const v = valIn.value;
        if (row.ref) {
          const oldKey = row.ref.key;
          const wasGlobal = !row.ref.expiry && (!row.ref.contexts || !Object.keys(row.ref.contexts).length);
          row.ref.key = k;
          row.ref.value = v;
          if (nextExp) row.ref.expiry = nextExp; else delete row.ref.expiry;
          if (nextCtx) row.ref.contexts = nextCtx; else delete row.ref.contexts;
          if (wasGlobal) {
            deleteMetaKeyCaseInsensitive(entity.meta, oldKey);
            if (String(oldKey || '').toLowerCase() !== String(k).toLowerCase()) {
              deleteMetaKeyCaseInsensitive(entity.meta, k);
            }
          }
          if (!nextExp && !nextCtx) {
            entity.meta = entity.meta || {};
            deleteMetaKeyCaseInsensitive(entity.meta, k);
            entity.meta[k] = v;
          }
        } else {
          deleteMetaKeyCaseInsensitive(entity.meta, row.metaKey);
          entity.metaEntries = entity.metaEntries || [];
          if (!nextExp && !nextCtx) {
            entity.meta = entity.meta || {};
            deleteMetaKeyCaseInsensitive(entity.meta, k);
            entity.meta[k] = v;
          }
          entity.metaEntries.push({ key: k, value: v, ...(nextExp ? { expiry: nextExp } : {}), ...(nextCtx ? { contexts: nextCtx } : {}) });
        }
      }

      markDirty();
      closeModal();
      render();
    };
  }

  /* ==================== Event Binding ==================== */

  function bindCommonActions() {
    document.querySelectorAll('[data-route]').forEach(el => {
      el.onclick = e => {
        if (isModifiedClick(e)) return;
        e.preventDefault();
        navigate(el.getAttribute('data-route'));
      };
    });
    const demoNav = document.getElementById('btn-nav-demo-editor');
    if (demoNav) {
      demoNav.onclick = () => {
        loadEditorSession(window.STONYPERMS_DEMO.editor, 'demo', '', '');
        navigate('/editor');
      };
    }

    const openDemo = () => { loadEditorSession(window.STONYPERMS_DEMO.editor, 'demo', '', ''); navigate('/editor'); };
    const homeDemo = document.getElementById('home-open-demo');
    if (homeDemo) homeDemo.onclick = openDemo;
    const homePreview = document.getElementById('home-preview-card');
    if (homePreview) {
      homePreview.onclick = e => {
        if (e.target && e.target.closest('[data-home-platform]')) return;
        openDemo();
      };
      homePreview.onkeydown = e => {
        if (e.target && e.target.closest('[data-home-platform]')) return;
        if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); openDemo(); }
      };
    }
    document.querySelectorAll('[data-home-platform]').forEach(btn => {
      btn.onclick = e => {
        e.stopPropagation();
        const next = btn.dataset.homePlatform;
        if (!HOME_PLATFORM_EXAMPLES[next]) return;
        STATE.homePlatform = next;
        try {
          const url = new URL(window.location.href);
          url.searchParams.set('platform', next);
          window.history.replaceState({}, '', url.pathname + url.search + url.hash);
        } catch {}
        render();
      };
    });
    ['home-open-download', 'home-family-download', 'home-cta-download'].forEach(id => {
      const btn = document.getElementById(id);
      if (btn) btn.onclick = openDownloadModal;
    });
    const edDemo = document.getElementById('btn-editor-demo');
    if (edDemo) edDemo.onclick = () => { clearPasteState(); loadEditorSession(window.STONYPERMS_DEMO.editor, 'demo', '', ''); render(); };
    const vbDemo = document.getElementById('btn-verbose-demo');
    if (vbDemo) vbDemo.onclick = () => { clearPasteState(); STATE.verbose = deepClone(window.STONYPERMS_DEMO.verbose); STATE.mode = 'demo'; render(); };
    const trDemo = document.getElementById('btn-tree-demo');
    if (trDemo) trDemo.onclick = () => { clearPasteState(); STATE.tree = deepClone(window.STONYPERMS_DEMO.tree); STATE.mode = 'demo'; render(); };

    const impBtn = document.getElementById('btn-open-import');
    if (impBtn) impBtn.onclick = openImportExportModal;
  }

  function bindEditorEvents() {
    const sbSearch = document.getElementById('input-sidebar-search');
    if (sbSearch) {
      sbSearch.oninput = e => { STATE.sidebarQuery = e.target.value; render(); };
    }
    document.querySelectorAll('[data-toggle-sec]').forEach(el => {
      el.onclick = () => { const k = el.dataset.toggleSec; STATE.expandedSections[k] = !STATE.expandedSections[k]; render(); };
    });
    document.querySelectorAll('[data-toggle-track]').forEach(el => {
      el.onclick = e => {
        if (e.target.dataset.editTrack) return openEditTrackModal(e.target.dataset.editTrack);
        const k = el.dataset.toggleTrack;
        STATE.expandedTracks[k] = !STATE.expandedTracks[k];
        render();
      };
    });
    const btnMobSb = document.getElementById('btn-editor-sidebar-toggle');
    if (btnMobSb) {
      btnMobSb.onclick = () => { STATE.mobileSidebarOpen = !STATE.mobileSidebarOpen; render(); };
    }
    document.querySelectorAll('[data-select-group]').forEach(el => {
      el.onclick = () => { STATE.selected = { type: 'group', id: el.dataset.selectGroup }; STATE.checkedRows.clear(); STATE.mobileSidebarOpen = false; render(); };
    });
    document.querySelectorAll('[data-select-user]').forEach(el => {
      el.onclick = () => { STATE.selected = { type: 'user', id: el.dataset.selectUser }; STATE.checkedRows.clear(); STATE.mobileSidebarOpen = false; render(); };
    });

    const btnCG = document.getElementById('btn-create-group');
    if (btnCG) btnCG.onclick = openCreateGroupModal;
    const btnCT = document.getElementById('btn-create-track');
    if (btnCT) btnCT.onclick = openCreateTrackModal;
    const btnCU = document.getElementById('btn-create-user');
    if (btnCU) btnCU.onclick = openCreateUserModal;

    const btnSave = document.getElementById('btn-save-editor');
    if (btnSave) btnSave.onclick = openSaveModal;
    const btnQS = document.getElementById('btn-editor-quicksearch');
    if (btnQS) btnQS.onclick = openSearchModal;

    const entity = selectedEntity();
    if (!entity) return;

    const isGroup = STATE.selected.type === 'group';
    const ownRows = buildUnifiedRows(entity, STATE.selected.type);
    const inheritedRows = buildInheritedRows(entity);
    const allRows = STATE.showInherited ? ownRows.concat(inheritedRows) : ownRows;
    const rowById = Object.fromEntries(allRows.map(r => [r.rowId, r]));

    const weightIn = document.getElementById('input-group-weight');
    if (weightIn) weightIn.onchange = e => { entity.weight = parseInt(e.target.value || '0', 10) || 0; markDirty(); render(); };
    const dispIn = document.getElementById('input-group-display');
    if (dispIn) dispIn.onchange = e => { entity.displayName = e.target.value; markDirty(); render(); };
    const primSel = document.getElementById('select-user-primary');
    if (primSel) primSel.onchange = e => { entity.primaryGroup = e.target.value; markDirty(); render(); };

    const copyUuid = document.getElementById('copy-user-uuid');
    if (copyUuid) {
      copyUuid.onclick = () => navigator.clipboard.writeText(entity.uuid).then(() => toast('Copied UUID'));
    }

    const btnCloneGroup = document.getElementById('btn-clone-group');
    if (btnCloneGroup && isGroup) btnCloneGroup.onclick = () => openCloneGroupModal(entity);

    const btnDelEntity = document.getElementById('btn-delete-entity');
    if (btnDelEntity) {
      btnDelEntity.onclick = () => {
        if (isGroup) {
          STATE.editor.groups = STATE.editor.groups.filter(g => g.name !== entity.name);
          STATE.deletedGroups.add(entity.name);
        } else {
          STATE.editor.users = STATE.editor.users.filter(u => u.uuid !== entity.uuid);
          STATE.deletedUsers.add(entity.uuid);
        }
        STATE.selected = null;
        markDirty();
        render();
      };
    }

    document.getElementById('btn-add-parent').onclick = () => {
      openModal('Add Parent Group', `
        <div class="field-group">
          <label>Select Parent Group</label>
          <select id="ap-group" class="field-input">
            ${STATE.editor.groups.filter(g => !isGroup || g.name !== entity.name).map(g => `<option value="${esc(g.name)}">${esc(g.name)}</option>`).join('')}
          </select>
        </div>
        <div class="field-group">
          <label>Contexts (autocomplete: server, world, dimension-type, gamemode)</label>
          <input id="ap-ctx" class="field-input" list="ctx-pair-list">
          ${contextPairDatalist()}
        </div>
      `, `<button type="button" class="btn btn-primary btn-sm" id="ap-submit">Add Parent</button>`);
      const ctxIn = document.getElementById('ap-ctx');
      bindContextSuggestionChips(ctxIn);
      document.getElementById('ap-submit').onclick = () => {
        const g = document.getElementById('ap-group').value;
        const ctxs = parseContextsString(ctxIn.value);
        entity.parents = entity.parents || [];
        entity.parents.push({ group: g, ...(ctxs ? { contexts: ctxs } : {}) });
        markDirty();
        closeModal();
        render();
      };
    };

    document.querySelectorAll('[data-remove-parent]').forEach(btn => {
      btn.onclick = () => { entity.parents.splice(Number(btn.dataset.removeParent), 1); markDirty(); render(); };
    });

    const nfInput = document.getElementById('input-nodes-filter');
    if (nfInput) nfInput.oninput = e => { STATE.nodesFilter = e.target.value; render(); };

    const inhToggle = document.getElementById('btn-toggle-inherited');
    if (inhToggle) inhToggle.onclick = () => { STATE.showInherited = !STATE.showInherited; render(); };

    document.querySelectorAll('[data-type-filter]').forEach(btn => {
      btn.onclick = () => { STATE.nodeTypeFilter = btn.dataset.typeFilter; STATE.checkedRows.clear(); render(); };
    });

    document.querySelectorAll('[data-sort-col]').forEach(th => {
      th.onclick = () => {
        const col = th.dataset.sortCol;
        if (STATE.sortBy === col) {
          if (STATE.sortDir === 1) STATE.sortDir = -1;
          else STATE.sortBy = 'default';
        } else {
          STATE.sortBy = col;
          STATE.sortDir = 1;
        }
        render();
      };
    });

    const chkAll = document.getElementById('chk-all-rows');
    if (chkAll) {
      chkAll.onchange = e => {
        document.querySelectorAll('.row-chk').forEach(c => {
          if (e.target.checked) STATE.checkedRows.add(c.dataset.rowid);
          else STATE.checkedRows.delete(c.dataset.rowid);
        });
        render();
      };
    }
    document.querySelectorAll('.row-chk').forEach(chk => {
      chk.onchange = () => {
        if (chk.checked) STATE.checkedRows.add(chk.dataset.rowid);
        else STATE.checkedRows.delete(chk.dataset.rowid);
        render();
      };
    });

    const bulkFlip = document.getElementById('btn-bulk-flip');
    if (bulkFlip) {
      bulkFlip.onclick = () => {
        let changed = 0;
        Array.from(STATE.checkedRows).forEach(id => {
          const r = rowById[id];
          if (r && r.toggleable && r.onToggle) { r.onToggle(); changed++; }
        });
        if (changed) toast(`Toggled ${changed} permission value${changed === 1 ? '' : 's'}`);
        render();
      };
    }
    const bulkCtx = document.getElementById('btn-bulk-contexts');
    if (bulkCtx) {
      bulkCtx.onclick = () => {
        openContextsModal(`Set Contexts on ${STATE.checkedRows.size} Node(s)`, {}, nextCtx => {
          Array.from(STATE.checkedRows).forEach(id => {
            const r = rowById[id];
            if (r && r.ref) {
              if (nextCtx && Object.keys(nextCtx).length) {
                r.ref.contexts = deepClone(nextCtx);
              } else {
                delete r.ref.contexts;
              }
              markDirty();
            }
          });
          render();
        });
      };
    }
    const bulkExp = document.getElementById('btn-bulk-expiry');
    if (bulkExp) {
      bulkExp.onclick = () => {
        openModal(`Set Expiry on ${STATE.checkedRows.size} Node(s)`, `
          <div class="field-group">
            <label>Expiry (duration or 'never')</label>
            <input id="be-in" class="field-input" value="7d">
            <div class="preset-pills" style="margin-top:4px">
              ${['never', '1h', '12h', '1d', '7d', '30d'].map(p => `<button type="button" class="preset-chip" data-be-exp="${p}">${p}</button>`).join('')}
            </div>
          </div>
        `, `<button type="button" class="btn btn-primary btn-sm" id="be-ok">Apply Expiry</button>`);
        const expIn = document.getElementById('be-in');
        document.querySelectorAll('[data-be-exp]').forEach(btn => { btn.onclick = () => { expIn.value = btn.dataset.beExp; }; });
        document.getElementById('be-ok').onclick = () => {
          const nextExp = parseExpiryInput(expIn.value);
          if (nextExp === null) return toast('Invalid expiry format (use e.g. 7d, 1h, unix epoch, or never)', true);
          Array.from(STATE.checkedRows).forEach(id => {
            const r = rowById[id];
            if (r && r.ref) {
              if (nextExp) r.ref.expiry = nextExp;
              else delete r.ref.expiry;
              markDirty();
            }
          });
          closeModal();
          render();
        };
      };
    }
    const bulkDel = document.getElementById('btn-bulk-delete');
    if (bulkDel) {
      bulkDel.onclick = () => {
        const dels = Array.from(STATE.checkedRows).map(id => rowById[id]).filter(Boolean).reverse();
        dels.forEach(r => r.onDelete());
        STATE.checkedRows.clear();
        render();
      };
    }

    document.querySelectorAll('[data-toggle-row]').forEach(btn => {
      btn.onclick = () => { const r = rowById[btn.dataset.toggleRow]; if (r && r.onToggle) { r.onToggle(); render(); } };
    });
    document.querySelectorAll('[data-edit-row]').forEach(btn => {
      btn.onclick = () => { const r = rowById[btn.dataset.editRow]; if (r) openEditNodeModal(entity, r); };
    });
    document.querySelectorAll('[data-copy-inh]').forEach(btn => {
      btn.onclick = () => {
        const r = rowById[btn.dataset.copyInh];
        if (r && r.copyPayload) { r.copyPayload(); toast(`Copied ${r.key} directly to target`); render(); }
      };
    });
    document.querySelectorAll('[data-del-row]').forEach(btn => {
      btn.onclick = () => { const r = rowById[btn.dataset.delRow]; if (r) { r.onDelete(); render(); } };
    });

    // Bottom Dock Events
    const dType = document.getElementById('dock-type');
    const dKey = document.getElementById('dock-key');
    const dVal = document.getElementById('dock-value-btn');
    const dExp = document.getElementById('dock-expiry');
    const dMetaKey = document.getElementById('dock-meta-key');
    const dPrio = document.getElementById('dock-priority');

    if (dType) dType.onchange = e => { STATE.addForm.type = e.target.value; STATE.acOpen = false; render(); };
    if (dMetaKey) dMetaKey.oninput = e => { STATE.addForm.metaKey = e.target.value; };
    if (dPrio) dPrio.oninput = e => { STATE.addForm.priority = e.target.value; };
    if (dExp) dExp.oninput = e => { STATE.addForm.expiry = e.target.value; };
    if (dVal) dVal.onclick = () => { STATE.addForm.value = !STATE.addForm.value; render(); };
    document.querySelectorAll('[data-dock-exp-preset]').forEach(btn => {
      btn.onclick = () => {
        STATE.addForm.expiry = btn.dataset.dockExpPreset;
        if (dExp) dExp.value = STATE.addForm.expiry;
      };
    });

    const addNodeAction = () => {
      const t = STATE.addForm.type;
      const rawKey = STATE.addForm.key.trim();
      const expiry = parseExpiryInput(STATE.addForm.expiry);
      if (expiry === null) return toast('Invalid expiry format (use e.g. 7d, 1h, unix epoch, or never)', true);
      const ctxs = Object.keys(STATE.addForm.contexts).length ? deepClone(STATE.addForm.contexts) : undefined;
      if (!rawKey && t !== 'WEIGHT') return;

      if (t === 'PERMISSION') {
        entity.nodes = entity.nodes || [];
        for (const token of rawKey.split(/[\s,]+/).filter(Boolean)) {
          entity.nodes.push({ key: token, value: STATE.addForm.value, ...(expiry ? { expiry } : {}), ...(ctxs ? { contexts: deepClone(ctxs) } : {}) });
        }
      } else if (t === 'INHERITANCE') {
        entity.parents = entity.parents || [];
        entity.parents.push({ group: rawKey.toLowerCase(), ...(expiry ? { expiry } : {}), ...(ctxs ? { contexts: ctxs } : {}) });
      } else if (t === 'PREFIX') {
        entity.prefixes = entity.prefixes || [];
        entity.prefixes.push({ priority: parseInt(STATE.addForm.priority || '0', 10) || 0, value: rawKey, ...(expiry ? { expiry } : {}), ...(ctxs ? { contexts: ctxs } : {}) });
      } else if (t === 'SUFFIX') {
        entity.suffixes = entity.suffixes || [];
        entity.suffixes.push({ priority: parseInt(STATE.addForm.priority || '0', 10) || 0, value: rawKey, ...(expiry ? { expiry } : {}), ...(ctxs ? { contexts: ctxs } : {}) });
      } else if (t === 'WEIGHT' && isGroup) {
        entity.weight = parseInt(rawKey || '0', 10) || 0;
      } else if (t === 'DISPLAY NAME' && isGroup) {
        entity.displayName = rawKey;
      } else if (t === 'META') {
        const mk = STATE.addForm.metaKey.trim();
        if (!mk) return toast('Meta key is required', true);
        applyMetaDockEntry(entity, mk, rawKey, expiry, ctxs);
      }

      STATE.addForm.key = '';
      STATE.acOpen = false;
      markDirty();
      render();
    };

    const updateAutocompleteDom = () => {
      const col = dKey && dKey.parentElement;
      if (!col) return;
      const old = document.getElementById('ac-popover');
      if (old) old.remove();
      const canAc = STATE.addForm.type === 'PERMISSION' || STATE.addForm.type === 'INHERITANCE';
      const list = computeAutocomplete(STATE.addForm.key, STATE.addForm.type, entity);
      if (!STATE.acOpen || !list.length || !canAc) return;
      const pop = document.createElement('div');
      pop.className = 'autocomplete-popover';
      pop.id = 'ac-popover';
      pop.innerHTML = list.map((perm, idx) => `
        <div class="ac-item ${idx === STATE.acIndex ? 'selected' : ''}" data-ac-val="${esc(perm)}">
          <span>${esc(perm)}</span>
          ${idx === STATE.acIndex ? `<span class="ac-hint">Press enter to select</span>` : ''}
        </div>
      `).join('');
      col.appendChild(pop);
      pop.querySelectorAll('[data-ac-val]').forEach(item => {
        item.onmousedown = ev => {
          ev.preventDefault();
          STATE.addForm.key = item.dataset.acVal;
          dKey.value = STATE.addForm.key;
          STATE.acOpen = false;
          updateAutocompleteDom();
        };
      });
    };

    if (dKey) {
      dKey.onfocus = () => {
        if (STATE.addForm.type === 'PERMISSION' || STATE.addForm.type === 'INHERITANCE') {
          STATE.acOpen = true;
          STATE.acIndex = 0;
          updateAutocompleteDom();
        }
      };
      dKey.onblur = () => {
        setTimeout(() => { STATE.acOpen = false; updateAutocompleteDom(); }, 120);
      };
      dKey.oninput = e => {
        STATE.addForm.key = e.target.value;
        STATE.acOpen = STATE.addForm.type === 'PERMISSION' || STATE.addForm.type === 'INHERITANCE';
        STATE.acIndex = 0;
        updateAutocompleteDom();
        const affixPrev = document.getElementById('dock-affix-preview');
        if (affixPrev) {
          affixPrev.innerHTML = renderMcText(e.target.value) || '<span style="color:var(--text-dim)">preview</span>';
        }
      };
      dKey.onkeydown = e => {
        const list = computeAutocomplete(STATE.addForm.key, STATE.addForm.type, entity);
        if (STATE.acOpen && list.length) {
          if (e.key === 'ArrowDown') { e.preventDefault(); STATE.acIndex = (STATE.acIndex + 1) % list.length; updateAutocompleteDom(); return; }
          if (e.key === 'ArrowUp') { e.preventDefault(); STATE.acIndex = (STATE.acIndex - 1 + list.length) % list.length; updateAutocompleteDom(); return; }
          if (e.key === 'Escape') { STATE.acOpen = false; updateAutocompleteDom(); return; }
          if (e.key === 'Enter' && STATE.acIndex >= 0 && list[STATE.acIndex] && STATE.addForm.key.trim() !== list[STATE.acIndex]) {
            e.preventDefault();
            STATE.addForm.key = list[STATE.acIndex];
            dKey.value = STATE.addForm.key;
            STATE.acOpen = false;
            updateAutocompleteDom();
            return;
          }
        }
        if (e.key === 'Enter') {
          e.preventDefault();
          addNodeAction();
        }
      };
    }

    document.getElementById('btn-dock-add').onclick = addNodeAction;
    document.getElementById('btn-dock-ctx').onclick = () => {
      openContextsModal('Add Context Constraints', STATE.addForm.contexts, ctxs => {
        STATE.addForm.contexts = ctxs;
        render();
      });
    };
    document.querySelectorAll('[data-del-dock-ctx]').forEach(btn => {
      btn.onclick = () => { delete STATE.addForm.contexts[btn.dataset.delDockCtx]; render(); };
    });
  }

  function bindViewerAndWikiEvents() {
    const vf = document.getElementById('input-verbose-filter');
    if (vf) vf.oninput = e => { STATE.verboseFilter = e.target.value; render(); };
    document.querySelectorAll('[data-verbose-ex]').forEach(chk => {
      chk.onchange = () => { STATE.verboseExclude[chk.dataset.verboseEx] = chk.checked; render(); };
    });
    const vExpAll = document.getElementById('btn-verbose-expand-all');
    if (vExpAll) {
      vExpAll.onclick = () => {
        document.querySelectorAll('[data-verbose-idx]').forEach(r => STATE.verboseExpanded.add(Number(r.dataset.verboseIdx)));
        render();
      };
    }
    const vColAll = document.getElementById('btn-verbose-collapse-all');
    if (vColAll) {
      vColAll.onclick = () => { STATE.verboseExpanded.clear(); render(); };
    }
    const vDl = document.getElementById('btn-verbose-download');
    if (vDl && STATE.verbose) {
      vDl.onclick = () => {
        const blob = new Blob([JSON.stringify(STATE.verbose, null, 2)], { type: 'application/json' });
        const a = document.createElement('a');
        a.href = URL.createObjectURL(blob);
        a.download = 'stonyperms-verbose.json';
        a.click();
      };
    }
    document.querySelectorAll('[data-verbose-idx]').forEach(row => {
      row.onclick = () => {
        const i = Number(row.dataset.verboseIdx);
        if (STATE.verboseExpanded.has(i)) STATE.verboseExpanded.delete(i);
        else STATE.verboseExpanded.add(i);
        render();
      };
    });

    const tf = document.getElementById('input-tree-filter');
    if (tf) tf.oninput = e => { STATE.treeFilter = e.target.value; render(); };
    document.querySelectorAll('[data-tree-res-filter]').forEach(btn => {
      btn.onclick = () => { STATE.treeResultFilter = btn.dataset.treeResFilter; render(); };
    });
    const bExp = document.getElementById('btn-tree-expand');
    if (bExp) bExp.onclick = () => { STATE.treeCollapsed.clear(); render(); };
    const bCol = document.getElementById('btn-tree-collapse');
    if (bCol) bCol.onclick = () => {
      document.querySelectorAll('[data-tree-toggle]').forEach(el => STATE.treeCollapsed.add(el.dataset.treeToggle));
      render();
    };
    document.querySelectorAll('[data-tree-toggle]').forEach(el => {
      el.onclick = ev => {
        if (ev.target.closest('button')) return;
        const p = el.dataset.treeToggle;
        if (STATE.treeCollapsed.has(p)) STATE.treeCollapsed.delete(p);
        else STATE.treeCollapsed.add(p);
        render();
      };
    });
    document.querySelectorAll('[data-copy-node]').forEach(el => {
      el.onclick = ev => {
        if (ev.target.closest('[data-use-tree-node]')) return;
        ev.stopPropagation();
        navigator.clipboard.writeText(el.dataset.copyNode).then(() => toast('Copied ' + el.dataset.copyNode));
      };
    });
    document.querySelectorAll('[data-use-tree-node]').forEach(btn => {
      btn.onclick = ev => {
        ev.stopPropagation();
        STATE.addForm.type = 'PERMISSION';
        STATE.addForm.key = btn.dataset.useTreeNode;
        if (!STATE.selected && STATE.editor && STATE.editor.groups.length) {
          STATE.selected = { type: 'group', id: STATE.editor.groups[0].name };
        }
        toast('Pre-filled ' + btn.dataset.useTreeNode + ' in Editor');
        navigate('/editor');
      };
    });

    const wikiDrawerBtn = document.getElementById('btn-wiki-drawer');
    if (wikiDrawerBtn) {
      wikiDrawerBtn.onclick = () => { STATE.mobileWikiOpen = !STATE.mobileWikiOpen; render(); };
    }
    const wikiFilterInput = document.getElementById('wiki-sidebar-filter');
    if (wikiFilterInput) {
      wikiFilterInput.oninput = () => { STATE.wikiFilter = wikiFilterInput.value; render(); };
    }
    const wikiFilterClear = document.getElementById('wiki-sidebar-clear');
    if (wikiFilterClear) {
      wikiFilterClear.onclick = () => { STATE.wikiFilter = ''; render(); };
    }
    document.querySelectorAll('[data-wiki-slug]').forEach(btn => {
      btn.onclick = ev => {
        if (isModifiedClick(ev)) return;
        ev.preventDefault();
        navigateWiki(btn.dataset.wikiSlug);
      };
    });
    if (STATE.route === '/wiki') {
      enhanceWikiArticle();
    }
  }

  function render() {
    // Capture focus, selection, and scroll offsets across re-render
    const active = document.activeElement;
    const activeId = active && active.id ? active.id : '';
    const selStart = active && typeof active.selectionStart === 'number' ? active.selectionStart : null;
    const selEnd = active && typeof active.selectionEnd === 'number' ? active.selectionEnd : null;

    const scrollSelectors = ['.sidebar-scroll', '.editor-body', '.viewer-main', '.wiki-sidebar-scroll', '.wiki-main'];
    const scrolls = scrollSelectors.map(sel => {
      const node = document.querySelector(sel);
      return [sel, node ? node.scrollTop : 0];
    });

    updateModePill();
    document.querySelectorAll('[data-route]').forEach(a => a.classList.toggle('active', a.getAttribute('data-route') === STATE.route));
    const app = document.getElementById('app');

    if (STATE.route === '/editor') app.innerHTML = renderEditor();
    else if (STATE.route === '/verbose') app.innerHTML = renderVerbose();
    else if (STATE.route === '/tree') app.innerHTML = renderTree();
    else if (STATE.route === '/wiki') app.innerHTML = renderWiki();
    else app.innerHTML = renderHome();

    const wikiSlugChanged = STATE.route === '/wiki' && STATE.lastWikiSlug !== STATE.wikiSlug;

    bindCommonActions();
    if (STATE.route === '/editor' && STATE.editor) bindEditorEvents();
    bindViewerAndWikiEvents();

    // Restore scroll offsets & active input focus/cursor position
    for (const [sel, top] of scrolls) {
      if (sel === '.wiki-main' && wikiSlugChanged) continue;
      const node = document.querySelector(sel);
      if (node && top) node.scrollTop = top;
    }
    if (activeId) {
      const target = document.getElementById(activeId);
      if (target) {
        target.focus({ preventScroll: true });
        if (selStart !== null && typeof target.setSelectionRange === 'function') {
          try { target.setSelectionRange(selStart, selEnd); } catch {}
        }
      }
    }

    if (STATE.route === '/editor' && STATE.pendingTrackModal) {
      const tn = STATE.pendingTrackModal;
      STATE.pendingTrackModal = '';
      openEditTrackModal(tn);
    }
  }

  function getCurrentTheme() {
    return document.documentElement.dataset.theme === 'light' ? 'light' : 'dark';
  }

  function applyTheme(theme, persist) {
    const next = theme === 'light' ? 'light' : 'dark';
    document.documentElement.dataset.theme = next;
    document.documentElement.style.colorScheme = next;
    const cs = document.querySelector('meta[name="color-scheme"]');
    if (cs) cs.setAttribute('content', next);
    const existingLock = document.querySelector('meta[name="darkreader-lock"]');
    if (next === 'dark') {
      if (!existingLock) {
        const lock = document.createElement('meta');
        lock.name = 'darkreader-lock';
        document.head.appendChild(lock);
      }
    } else if (existingLock) {
      existingLock.remove();
    }
    if (persist) {
      try { localStorage.setItem('stonyperms.theme', next); } catch {}
    }
    const btn = document.getElementById('btn-theme-toggle');
    if (btn) {
      const label = next === 'dark' ? 'Switch to light mode' : 'Switch to dark mode';
      btn.title = label;
      btn.setAttribute('aria-label', label);
      btn.setAttribute('aria-pressed', next === 'light' ? 'true' : 'false');
    }
  }

  async function init() {
    applyTheme(getCurrentTheme(), false);
    const themeBtn = document.getElementById('btn-theme-toggle');
    if (themeBtn) {
      themeBtn.onclick = () => applyTheme(getCurrentTheme() === 'dark' ? 'light' : 'dark', true);
    }
    if (window.matchMedia) {
      const mq = window.matchMedia('(prefers-color-scheme: light)');
      const onOsTheme = e => {
        let saved = null;
        try { saved = localStorage.getItem('stonyperms.theme'); } catch {}
        if (saved !== 'light' && saved !== 'dark') applyTheme(e.matches ? 'light' : 'dark', false);
      };
      if (typeof mq.addEventListener === 'function') mq.addEventListener('change', onOsTheme);
    }

    // Gate injects the version it is running; the static Pages copy keeps its literal.
    if (window.STONYPERMS_VERSION) {
      const badge = document.getElementById('web-version');
      if (badge) badge.textContent = `v${String(window.STONYPERMS_VERSION).replace(/^v/i, '')}`;
    }
    const loc = parseRouteFromLocation();
    canonicalizeLocation(loc);
    STATE.route = loc.route;
    STATE.wikiSlug = resolveWikiSlug(loc.subSlug || 'home');
    STATE.wikiSection = loc.subSection || '';
    const apiBase = resolveApiOrigin(loc.api);

    document.getElementById('nav-brand').onclick = e => { if (isModifiedClick(e)) return; e.preventDefault(); navigate('/'); };
    document.getElementById('btn-global-search').onclick = openSearchModal;
    document.getElementById('nav-download').onclick = openDownloadModal;
    const footerDownload = document.getElementById('footer-download');
    if (footerDownload) footerDownload.onclick = (event) => {
      event.preventDefault();
      openDownloadModal();
    };
    const dd = document.getElementById('tools-dropdown');
    document.getElementById('btn-tools-menu').onclick = ev => { ev.stopPropagation(); dd.classList.toggle('open'); };
    window.addEventListener('click', () => dd.classList.remove('open'));
    window.addEventListener('keydown', e => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        openSearchModal();
      } else if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's' && STATE.route === '/editor' && STATE.editor) {
        e.preventDefault();
        openSaveModal();
      } else if (e.key === 'Escape') {
        closeModal();
      }
    });
    window.addEventListener('beforeunload', e => {
      if (STATE.dirtyCount > 0 && STATE.mode === 'live') {
        e.preventDefault();
        e.returnValue = '';
      }
    });
    const pasteKeyForLoc = targetLoc => (
      targetLoc && targetLoc.hasPasteParam
        ? `${targetLoc.route}|${targetLoc.paste ? `${targetLoc.paste.relay}|${targetLoc.paste.id}|${targetLoc.paste.keyBase64Url}` : 'invalid'}`
        : ''
    );
    let loadedPasteKey = '';
    let pasteLoadSeq = 0;

    const loadPasteFromLocation = async targetLoc => {
      const seq = ++pasteLoadSeq;
      if (!targetLoc.paste) {
        clearPasteState();
        throw new Error('Invalid encrypted paste link or disallowed relay URL.');
      }
      const expectedPurpose = targetLoc.route === '/verbose' ? 4 : targetLoc.route === '/tree' ? 3 : 1;
      const ctrl = new AbortController();
      const timer = setTimeout(() => ctrl.abort(), 8000);
      let rawBytes;
      try {
        const resp = await fetch(`${targetLoc.paste.relay}/v1/pastes/${encodeURIComponent(targetLoc.paste.id)}`, {
          headers: { 'Accept': 'application/octet-stream' },
          credentials: 'omit',
          redirect: 'error',
          cache: 'no-store',
          referrerPolicy: 'no-referrer',
          signal: ctrl.signal
        });
        if (resp.status === 404) {
          throw new Error('This encrypted paste has expired or was not found (HTTP 404). Generate a new link from your server.');
        }
        if (!resp.ok) {
          throw new Error(`Failed to fetch encrypted paste (HTTP ${resp.status}).`);
        }
        rawBytes = await readResponseBytesCapped(resp, SP1E_MAX_BYTES);
      } catch (err) {
        if (seq === pasteLoadSeq) clearPasteState();
        if (err && err.name === 'AbortError') {
          throw new Error('Encrypted paste fetch timed out (8s).');
        }
        throw err;
      } finally {
        clearTimeout(timer);
      }
      if (seq !== pasteLoadSeq) return;
      try {
        const jsonText = await openSp1eEnvelope(rawBytes, targetLoc.paste.keyBytes, expectedPurpose, SP1E_MAX_SESSION_JSON_BYTES);
        if (seq !== pasteLoadSeq) return;
        const decoded = JSON.parse(jsonText);
        if (targetLoc.route === '/verbose') {
          STATE.verbose = decoded;
          STATE.mode = 'portable';
        } else if (targetLoc.route === '/tree') {
          STATE.tree = decoded;
          STATE.mode = 'portable';
        } else {
          const wrapped = decoded.metadata ? decoded : {
            token: 'portable',
            metadata: { commandAlias: 'sp', actor: decoded.actor || 'Gate', defaultGroup: 'default', liveSave: false },
            groups: decoded.groups || [],
            tracks: decoded.tracks || [],
            users: decoded.users || [],
            knownPermissions: (window.STONYPERMS_DEMO.editor.knownPermissions || []),
            potentialContexts: (window.STONYPERMS_DEMO.editor.potentialContexts || {})
          };
          loadEditorSession(wrapped, 'portable', '', '', targetLoc.target);
        }
        STATE.pasteRelay = targetLoc.paste.relay;
        STATE.pasteMode = true;
        STATE.sessionError = null;
      } catch (err) {
        if (seq === pasteLoadSeq) clearPasteState();
        throw err;
      }
    };

    const syncFromLocation = () => {
      const next = parseRouteFromLocation();
      canonicalizeLocation(next);
      STATE.route = next.route;
      STATE.wikiSlug = resolveWikiSlug(next.subSlug || 'home');
      STATE.wikiSection = next.subSection || '';
      const nextPasteKey = pasteKeyForLoc(next);
      if (next.hasPasteParam && nextPasteKey !== loadedPasteKey && (next.route === '/editor' || next.route === '/verbose' || next.route === '/tree')) {
        loadedPasteKey = nextPasteKey;
        loadPasteFromLocation(next)
          .then(() => render())
          .catch(err => {
            if (next.route === '/editor') {
              STATE.editor = null;
              STATE.baseline = null;
              STATE.selected = null;
              STATE.dirtyCount = 0;
            } else if (next.route === '/verbose') {
              STATE.verbose = null;
            } else if (next.route === '/tree') {
              STATE.tree = null;
            }
            STATE.mode = 'none';
            STATE.sessionError = buildPasteError(err, next.route);
            toast(STATE.sessionError.title, true);
            render();
          });
        return;
      }
      if (!next.hasPasteParam) {
        loadedPasteKey = '';
        clearPasteState();
        STATE.sessionError = null;
      }
      render();
    };
    window.addEventListener('popstate', syncFromLocation);
    window.addEventListener('hashchange', syncFromLocation);

    try {
      if (loc.hasPasteParam && (loc.route === '/editor' || loc.route === '/verbose' || loc.route === '/tree')) {
        loadedPasteKey = pasteKeyForLoc(loc);
        await loadPasteFromLocation(loc);
      } else if (loc.dataCode && (loc.route === '/editor' || loc.route === '/verbose' || loc.route === '/tree')) {
        const checkedCode = validateStandaloneImportCode(loc.dataCode);
        const decoded = await decodePortableSp1(checkedCode);
        if (loc.route === '/verbose') { STATE.verbose = decoded; STATE.mode = 'portable'; STATE.sessionError = null; }
        else if (loc.route === '/tree') { STATE.tree = decoded; STATE.mode = 'portable'; STATE.sessionError = null; }
        else {
          const wrapped = decoded.metadata ? decoded : {
            token: 'portable',
            metadata: { commandAlias: 'sp', actor: decoded.actor || 'Gate', defaultGroup: 'default', liveSave: false },
            groups: decoded.groups || [],
            tracks: decoded.tracks || [],
            users: decoded.users || [],
            knownPermissions: (window.STONYPERMS_DEMO.editor.knownPermissions || []),
            potentialContexts: (window.STONYPERMS_DEMO.editor.potentialContexts || {})
          };
          loadEditorSession(wrapped, 'portable', '', '', loc.target);
        }
      } else if (loc.session && apiBase) {
        const kind = loc.route === '/verbose' ? 'verbose' : loc.route === '/tree' ? 'tree' : 'editor';
        const resp = await fetch(`${apiBase}/v1/${kind}/sessions/${encodeURIComponent(loc.session)}`);
        if (!resp.ok) throw new Error(`Session expired or not found (HTTP ${resp.status})`);
        const payload = await resp.json();
        if (kind === 'verbose') { STATE.verbose = payload; STATE.mode = 'live'; STATE.sessionError = null; }
        else if (kind === 'tree') { STATE.tree = payload; STATE.mode = 'live'; STATE.sessionError = null; }
        else { loadEditorSession(payload, 'live', apiBase, loc.session, loc.target); }
      } else if (new URLSearchParams(window.location.search).get('demo') === '1' && window.STONYPERMS_DEMO) {
        if (loc.route === '/verbose') { STATE.verbose = window.STONYPERMS_DEMO.verbose; STATE.mode = 'demo'; STATE.sessionError = null; }
        else if (loc.route === '/tree') { STATE.tree = window.STONYPERMS_DEMO.tree; STATE.mode = 'demo'; STATE.sessionError = null; }
        else if (loc.route === '/editor') { loadEditorSession(window.STONYPERMS_DEMO.editor, 'demo', '', ''); }
      }
    } catch (err) {
      STATE.sessionError = buildPasteError(err, loc.route);
      toast(STATE.sessionError.title, true);
    }

    render();
  }

  init();
})();
