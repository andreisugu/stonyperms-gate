window.STONYPERMS_WIKI = [
  /* ==================== START HERE ==================== */
  {
    category: "START HERE",
    slug: "home",
    title: "Overview",
    heading: "StonyPerms Documentation",
    lead: "One unified permissions engine across Minekube Gate, Velocity, Paper / Folia, Fabric / Quilt, NeoForge, and PumpkinMC — with shared storage, live HTTP + SSE sync, and the built-in StonyPermsWeb suite.",
    badges: ["6 Server Platforms", "JSON · SQLite · MySQL · PostgreSQL", "Live HTTP + SSE Sync"],
    keywords: "overview home intro family gate velocity paper folia fabric quilt neoforge pumpkin",
    html: `
      <div class="wiki-card-grid">
        <a href="/wiki/why-stonyperms" class="wiki-card">
          <div class="wiki-card-top">
            <span class="wiki-card-title">✨ Why StonyPerms?</span>
            <span class="wiki-card-arrow">→</span>
          </div>
          <p class="wiki-card-desc">What sets StonyPerms apart (Gate, PumpkinMC, SSE sync, self-hosted Live Save Web UI) and how to migrate from LuckPerms in 2 commands.</p>
        </a>
        <a href="/wiki/quick-start" class="wiki-card">
          <div class="wiki-card-top">
            <span class="wiki-card-title">🚀 Quick Start</span>
            <span class="wiki-card-arrow">→</span>
          </div>
          <p class="wiki-card-desc">Pick your platform and get StonyPerms running in under 2 minutes, with every required extra step called out clearly.</p>
        </a>
        <a href="/wiki/modes-and-architecture" class="wiki-card">
          <div class="wiki-card-top">
            <span class="wiki-card-title">🔀 Standalone vs. Bridge</span>
            <span class="wiki-card-arrow">→</span>
          </div>
          <p class="wiki-card-desc">Run self-contained on a single server out of the box, or connect a full proxy network to a Gate or Velocity hub.</p>
        </a>
        <a href="/wiki/general-commands" class="wiki-card">
          <div class="wiki-card-top">
            <span class="wiki-card-title">⌨️ Command Reference</span>
            <span class="wiki-card-arrow">→</span>
          </div>
          <p class="wiki-card-desc">Filterable tables and copy-ready examples for users, groups, tracks, contexts, temporary nodes, and audit logs.</p>
        </a>
        <a href="/wiki/web-editor" class="wiki-card">
          <div class="wiki-card-top">
            <span class="wiki-card-title">🌐 StonyPermsWeb Suite</span>
            <span class="wiki-card-arrow">→</span>
          </div>
          <p class="wiki-card-desc">Edit groups visually with Live Save or portable <code>sp1_</code> codes, trace verbose checks, and browse permission trees.</p>
        </a>
        <a href="/wiki/bridge-sync" class="wiki-card">
          <div class="wiki-card-top">
            <span class="wiki-card-title">🌉 Bridge &amp; Proxy Sync</span>
            <span class="wiki-card-arrow">→</span>
          </div>
          <p class="wiki-card-desc">Provision scoped read/write tokens, enable live SSE invalidation, and wire backends to Gate or Velocity securely.</p>
        </a>
        <a href="/wiki/troubleshooting" class="wiki-card">
          <div class="wiki-card-top">
            <span class="wiki-card-title">🛠️ Troubleshooting &amp; FAQ</span>
            <span class="wiki-card-arrow">→</span>
          </div>
          <p class="wiki-card-desc">Fast fixes for NeoForge's permissionHandler, Pumpkin headless permissions, Quilt loader setup, tokens, and SQLite.</p>
        </a>
      </div>

      <h2>The StonyPerms Family</h2>
      <p>Every platform shares the exact same evaluation specification (<code>spec/SPEC.md</code>), interchangeable storage formats, and the same web interface.</p>
      <div class="wiki-card-grid cols-3">
        <a href="/wiki/quick-start" class="wiki-card">
          <div class="wiki-card-top">
            <span class="wiki-card-title"><img class="wiki-card-gem" src="/assets/gem-gate.svg" alt="" width="22" height="22"> Gate</span>
            <span class="wiki-card-arrow">→</span>
          </div>
          <p class="wiki-card-desc">Go 1.26 proxy hub, reference engine, HTTP/SSE server, and embedded Web UI.</p>
        </a>
        <a href="/wiki/platforms-java" class="wiki-card">
          <div class="wiki-card-top">
            <span class="wiki-card-title"><img class="wiki-card-gem" src="/assets/gem-java.svg" alt="" width="22" height="22"> Java Suite</span>
            <span class="wiki-card-arrow">→</span>
          </div>
          <p class="wiki-card-desc">Velocity 4.4 hub plus Paper/Folia, Fabric/Quilt, and NeoForge adapters (Java 25).</p>
        </a>
        <a href="/wiki/platforms-pumpkin" class="wiki-card">
          <div class="wiki-card-top">
            <span class="wiki-card-title"><img class="wiki-card-gem" src="/assets/gem-pumpkin.svg" alt="" width="22" height="22"> PumpkinMC</span>
            <span class="wiki-card-arrow">→</span>
          </div>
          <p class="wiki-card-desc">Rust <code>wasm32-wasip3</code> component for Pumpkin 0.3.1+ with JSON, SQLite, and IPC.</p>
        </a>
      </div>

      <h2>30-Second Taste</h2>
      <pre data-lang="commands" data-title="Common admin commands"><code>/sp creategroup vip 30 &amp;6[VIP]
/sp group vip parent add default
/sp group vip permission set essentials.fly true server=lobby
/sp group vip meta setprefix 30 "&amp;6[VIP] "
/sp user Steve parent set vip
/sp editor                           # Open the visual Web Permissions Editor</code></pre>

      <div class="wiki-callout tip">
        <div class="wiki-callout-title">Tip · Press Ctrl+K anytime</div>
        <p>Hit <kbd>Ctrl</kbd>+<kbd>K</kbd> (or <kbd>⌘</kbd>+<kbd>K</kbd>) from anywhere in StonyPermsWeb to full-text search every wiki section, command, config key, and live editor entity.</p>
      </div>
    `
  },
  {
    category: "START HERE",
    slug: "why-stonyperms",
    title: "Why StonyPerms?",
    tag: "Guide",
    heading: "Why StonyPerms?",
    lead: "Built for modern polyglot Minecraft networks — uniting Minekube Gate, Velocity, Paper / Folia, Fabric / Quilt, NeoForge, and PumpkinMC under one fast, self-hosted permissions suite.",
    badges: ["Apache-2.0 Open Source", "Zero-Redis HTTP + SSE", "Built-in LuckPerms Importer"],
    keywords: "why stonyperms comparison luckperms migrate migration switch advantages self hosted sse gate pumpkin folia",
    html: `
      <h2>Built for Today's Server Stack</h2>
      <p>StonyPerms was engineered from the ground up so every proxy and backend in your network — whether written in <strong>Go</strong>, <strong>Java 25</strong>, or <strong>Rust WASM</strong> — evaluates permissions using one canonical specification (<code>spec/SPEC.md</code>), shares identical storage schemas, and syncs instantaneously without heavy message-broker plumbing.</p>
      <ul>
        <li><strong>Fast by Architecture:</strong> Backends evaluate locally against cached snapshots kept fresh via HTTP <code>ETag</code> + real-time <strong>Server-Sent Events (SSE)</strong> push — no Redis/RabbitMQ cluster required and no SQL polling storms. Vault writes are non-blocking and Paper runs on Folia region-safe schedulers.</li>
        <li><strong>True Polyglot Coverage:</strong> Native first-class plugins for <strong>Minekube Gate</strong> and <strong>PumpkinMC</strong> alongside <strong>Velocity</strong>, <strong>Paper / Folia</strong>, <strong>Fabric / Quilt</strong> (with bundled <code>fabric-permissions-api</code>), and <strong>NeoForge</strong> (auto-activating <code>PermissionAPI</code>).</li>
        <li><strong>Self-Hosted Web Suite with Live Save:</strong> The Web Editor, Verbose Viewer, and Permission Tree Viewer are embedded directly inside Gate and Velocity. Click <strong>Save</strong> to apply changes live with a full diff preview — no external third-party bytebin server needed, and portable <code>sp1_</code>/<code>sp2_</code> codes work offline on standalone servers.</li>
        <li><strong>Deep Debugging Out of the Box:</strong> Silent <code>/sp verbose record</code> captures the <em>calling plugin/mod and stack frame</em> (<code>Class.method(File.java:line)</code>) alongside the matched rule; <code>/sp tree [scope] [player]</code> color-codes every known node for any player.</li>
        <li><strong>Interchangeable Storage:</strong> Start with zero-config JSON or SQLite and move cleanly to MariaDB/MySQL or PostgreSQL at any time using identical schemas and portable <code>.json.gz</code> exports.</li>
        <li><strong>Free &amp; Permissively Licensed:</strong> 100% open source under <strong>Apache-2.0</strong> across all three repositories.</li>
      </ul>

      <h2>Switching from LuckPerms in 2 Commands</h2>
      <p>Already running LuckPerms? You do not need to rebuild your groups, tracks, prefixes, regex rules, contexts, or users by hand. StonyPerms reads standard <code>/lp export</code> files (<code>.json</code> and gzipped <code>.json.gz</code>) natively across Gate, Velocity, standalone Java servers, and PumpkinMC.</p>
      <pre data-lang="commands" data-title="Migrate directly from LuckPerms"><code># 1. On your existing LuckPerms server, export a backup:
/lp export lp-migration

# 2. Copy lp-migration.json.gz into StonyPerms' exports/ folder and import it:
/sp import luckperms lp-migration.json.gz --replace</code></pre>

      <div class="wiki-callout tip">
        <div class="wiki-callout-title">Auto-Detection Built In</div>
        <p>Plain <code>/sp import lp-migration.json.gz</code> also auto-detects LuckPerms exports automatically. Weights, display names, parent inheritance, priorities, escaped dots in prefixes/suffixes/meta, multi-value contexts (e.g. <code>server: ["hub", "lobby"]</code>), temporary expiries, regex <code>r=</code> permissions, tracks, and user assignments are all converted losslessly.</p>
      </div>

      <h2>Supported Versions Policy</h2>
      <p>StonyPerms targets the modern unobfuscated Minecraft era — <strong>Minecraft 26.4.1+ / Java 25+</strong> on Paper/Folia, Fabric/Quilt, and NeoForge, while <strong>Minekube Gate</strong>, <strong>Velocity 4.4+</strong>, and <strong>PumpkinMC 0.3.1+</strong> follow their own host versions (their Minecraft range comes from the proxy or server).</p>
      <div class="wiki-callout note">
        <div class="wiki-callout-title">Running Minecraft 1.21 or Older?</div>
        <p>Legacy Minecraft <code>1.8</code>–<code>1.21</code> backports are not supported today and are not a committed roadmap item; a low-priority Paper/Folia compatibility investigation is tracked internally. If your server needs an older version today, LuckPerms remains the right tool for that line; StonyPerms is built for modern <code>26.x+</code> servers and polyglot Gate / Velocity / Pumpkin networks.</p>
      </div>

      <h2>Feature Highlights</h2>
      <table>
        <thead>
          <tr><th>Capability</th><th>How StonyPerms Handles It</th></tr>
        </thead>
        <tbody>
          <tr><td><strong>Network Sync</strong></td><td>Built-in HTTP API + live SSE push from Gate or Velocity (no Redis/SQL polling required)</td></tr>
          <tr><td><strong>Web Editor</strong></td><td>Embedded self-hosted UI with Live Save + diff preview, plus portable <code>sp1_</code>/<code>sp2_</code> offline codes</td></tr>
          <tr><td><strong>Verbose Tracing</strong></td><td>Zero-overhead when off; captures matched rule, contexts, calling plugin/mod, and stack trace when recording</td></tr>
          <tr><td><strong>Permission Trees</strong></td><td>Auto-discovered plugin/mod catalogs + per-player color-coded evaluation (<code>/sp tree [scope] [player]</code>)</td></tr>
          <tr><td><strong>Action Audit Log</strong></td><td>Searchable, paginated history by actor, user, group, or track across all storage backends</td></tr>
          <tr><td><strong>Ecosystem Hooks</strong></td><td>Paper Vault (incl. VaultUnlocked 1.7 shim) + PlaceholderAPI, Fabric bundled FPA + v1 API, NeoForge <code>PermissionAPI</code></td></tr>
        </tbody>
      </table>
    `
  },
  {
    category: "START HERE",
    slug: "quick-start",
    title: "Quick Start",
    tag: "Start",
    heading: "Quick Start Guide",
    lead: "Select your platform below. Every server defaults to standalone mode so it boots cleanly on first try — switch to bridge mode only when connecting to a Gate or Velocity proxy hub.",
    badges: ["Plug-and-Play Standalone", "Optional Proxy Bridge"],
    keywords: "install setup download gate velocity paper folia fabric quilt neoforge pumpkin quickstart",
    html: `
      <div class="wiki-callout tip">
        <div class="wiki-callout-title">Tip · Your platform selection sticks</div>
        <p>Pick your platform tab below and StonyPermsWeb remembers it across the Configuration and Bridge Sync pages automatically.</p>
      </div>

      <h2>Choose Your Platform</h2>
      <div class="wiki-tabs" data-tab-group="platform" data-default-tab="paper">
        <div class="wiki-tab-bar" role="tablist">
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="paper">Paper / Folia</button>
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="fabric">Fabric / Quilt</button>
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="neoforge">NeoForge</button>
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="velocity">Velocity</button>
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="gate">Minekube Gate</button>
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="pumpkin">PumpkinMC</button>
        </div>

        <div class="wiki-tab-panel" data-tab="paper">
          <ol class="wiki-steps">
            <li>
              <span class="wiki-step-title">Download the Paper jar</span>
              Download <code>stonyperms-java-paper-&lt;version&gt;.jar</code> from <a href="https://github.com/andreisugu/stonyperms-java/releases/latest" target="_blank" rel="noopener noreferrer">StonyPerms Java Releases</a> (requires Java 25) and drop it into <code>plugins/</code>.
              <div class="wiki-callout note">
                <div class="wiki-callout-title">Note · Folia works with the exact same jar</div>
                <p>The Paper jar ships with <code>folia-supported: true</code> and automatically routes region work through Folia's <code>EntityScheduler</code>, <code>GlobalRegionScheduler</code>, and <code>AsyncScheduler</code>. No separate build needed.</p>
              </div>
            </li>
            <li>
              <span class="wiki-step-title">Start your server</span>
              First boot creates <code>plugins/StonyPerms/config.yml</code> in <code>standalone</code> mode using local JSON storage — ready immediately with writes enabled.
            </li>
            <li>
              <span class="wiki-step-title">Verify &amp; manage permissions</span>
              Run <code>/sp info</code> or <code>/sp editor</code> in console or chat. Drop in <strong>Vault</strong> or <strong>PlaceholderAPI</strong> anytime and StonyPerms hooks into both automatically.
            </li>
            <li>
              <span class="wiki-step-title">Optional · Connect to Gate or Velocity (Bridge Mode)</span>
              In <code>plugins/StonyPerms/config.yml</code>, set <code>mode: "bridge"</code>, <code>api.url</code>, and <code>server-name</code>, place your hub's read token in <code>plugins/StonyPerms/token</code>, restart, and verify with <code>/stonyperms status</code>.
            </li>
          </ol>
        </div>

        <div class="wiki-tab-panel" data-tab="fabric">
          <div class="wiki-callout note">
            <div class="wiki-callout-title">Required Dependency · Fabric API</div>
            <p>Install <strong>Fabric API</strong> into <code>mods/</code> alongside <code>stonyperms-java-fabric-&lt;version&gt;.jar</code> — <code>fabric-permissions-api</code> is already bundled inside the jar via Jar-in-Jar. On <strong>Quilt Loader</strong>, use the exact same Fabric jar + standard Fabric API (do <strong>not</strong> install discontinued QSL/QFAPI).</p>
          </div>
          <ol class="wiki-steps">
            <li>
              <span class="wiki-step-title">Drop into <code>mods/</code></span>
              Place <code>stonyperms-java-fabric-&lt;version&gt;.jar</code> and <strong>Fabric API</strong> into your server's <code>mods/</code> directory (requires Java 25).
            </li>
            <li>
              <span class="wiki-step-title">Start your server</span>
              First boot generates <code>config/stonyperms.toml</code> in <code>standalone</code> mode (auto-migrating any legacy <code>config/stonyperms.json</code>) and registers both <code>/stonyperms</code> and <code>/sp</code> immediately.
            </li>
            <li>
              <span class="wiki-step-title">Verify loader &amp; status</span>
              Run <code>/stonyperms status</code> — it reports <code>loader=Fabric</code> or <code>loader=Quilt</code> and your storage target.
            </li>
            <li>
              <span class="wiki-step-title">Optional · Connect to Gate or Velocity (Bridge Mode)</span>
              In <code>config/stonyperms.toml</code>, set <code>mode = "bridge"</code>, <code>server_name</code>, and <code>[bridge].url</code>, place your read token in <code>config/token</code> (or env var <code>STONYPERMS_TOKEN</code>), and restart.
            </li>
          </ol>
        </div>

        <div class="wiki-tab-panel" data-tab="neoforge">
          <div class="wiki-callout tip">
            <div class="wiki-callout-title">Auto-Activates Automatically</div>
            <p>StonyPerms automatically switches NeoForge's <code>permissionHandler</code> from <code>neoforge:default_handler</code> to <code>stonyperms:handler</code> on startup. You only need to edit <code>config/neoforge-synced.toml</code> if another third-party permission mod was previously configured.</p>
          </div>
          <ol class="wiki-steps">
            <li>
              <span class="wiki-step-title">Drop the mod jar into <code>mods/</code></span>
              Download <code>stonyperms-java-neoforge-&lt;version&gt;.jar</code> from <a href="https://github.com/andreisugu/stonyperms-java/releases/latest" target="_blank" rel="noopener noreferrer">StonyPerms Java Releases</a> and put it in <code>mods/</code> (Java 25).
            </li>
            <li>
              <span class="wiki-step-title">Start your server</span>
              First boot auto-activates <code>stonyperms:handler</code> and creates <code>config/stonyperms.toml</code> in <code>standalone</code> mode (auto-migrating any legacy <code>config/stonyperms.json</code>).
            </li>
            <li>
              <span class="wiki-step-title">Verify</span>
              Run <code>/stonyperms status</code> or <code>/sp info</code>.
            </li>
            <li>
              <span class="wiki-step-title">Optional · Connect to Gate or Velocity (Bridge Mode)</span>
              Set <code>mode = "bridge"</code>, <code>server_name</code>, and <code>[bridge].url</code> in <code>config/stonyperms.toml</code>, place your read token in <code>config/token</code> (or env var <code>STONYPERMS_TOKEN</code>), and restart.
            </li>
          </ol>
        </div>

        <div class="wiki-tab-panel" data-tab="velocity">
          <ol class="wiki-steps">
            <li>
              <span class="wiki-step-title">Install on Velocity 4.4.x</span>
              Download <code>stonyperms-java-velocity-&lt;version&gt;.jar</code> from <a href="https://github.com/andreisugu/stonyperms-java/releases/latest" target="_blank" rel="noopener noreferrer">StonyPerms Java Releases</a> and place it in <code>plugins/</code> (Java 25).
            </li>
            <li>
              <span class="wiki-step-title">Start Velocity</span>
              Creates <code>plugins/stonyperms/config.toml</code> in <code>standalone</code> mode with JSON storage. Run <code>/spv info</code> or <code>/spv editor</code> right away.
            </li>
            <li>
              <span class="wiki-step-title">Optional · Enable the HTTP/SSE Hub for backend servers</span>
              Generate a read token and enable <code>[http_api]</code> in <code>plugins/stonyperms/config.toml</code>:
              <pre data-lang="bash" data-title="Generate hub read token"><code>openssl rand -hex 32 &gt; plugins/stonyperms/api.token
chmod 600 plugins/stonyperms/api.token</code></pre>
              Set <code>enabled = true</code> under <code>[http_api]</code>, restart Velocity, and connect your Paper, Fabric, NeoForge, or Pumpkin backends.
            </li>
          </ol>
        </div>

        <div class="wiki-tab-panel" data-tab="gate">
          <ol class="wiki-steps">
            <li>
              <span class="wiki-step-title">Include StonyPerms in your Gate binary</span>
              With <a href="https://github.com/andreisugu/gate-plugin-builder" target="_blank" rel="noopener noreferrer">gate-plugin-builder</a> or a Pelican egg, add <code>github.com/andreisugu/stonyperms-gate</code> to <code>plugins.txt</code> / <code>GATE_PLUGINS</code>. Or in Go:
              <pre data-lang="bash" data-title="Add Go module"><code>go get github.com/andreisugu/stonyperms-gate@latest</code></pre>
              Then append <code>stonyperms.Plugin</code> to <code>proxy.Plugins</code> before <code>gate.Execute()</code>.
            </li>
            <li>
              <span class="wiki-step-title">Extra step · Enable Gate built-in command checks</span>
              In Gate's <code>config.yml</code>, set <code>requireBuiltinCommandPermissions: true</code> so <code>/server</code>, <code>/send</code>, and <code>/glist</code> check StonyPerms nodes.
            </li>
            <li>
              <span class="wiki-step-title">Start Gate &amp; edit permissions</span>
              Creates <code>config/stonyperms.toml</code> (local JSON storage). Run <code>/spg info</code>, <code>/spg user &lt;name&gt; parent add admin</code>, or <code>/spg editor</code>.
            </li>
            <li>
              <span class="wiki-step-title">Optional · Enable HTTP/SSE API for backends</span>
              Create <code>config/stonyperms-api.token</code> (<code>openssl rand -hex 32</code>, <code>chmod 600</code>), set <code>enabled = true</code> under <code>[http_api]</code> in <code>config/stonyperms.toml</code>, and restart Gate.
            </li>
          </ol>
        </div>

        <div class="wiki-tab-panel" data-tab="pumpkin">
          <div class="wiki-callout warning">
            <div class="wiki-callout-title">Required Extra Step · Pre-Approve Plugin Permissions</div>
            <p>On Pumpkin <code>0.3.1+</code> and headless servers, pre-approve the component's host capabilities in <code>pumpkin.toml</code> so startup doesn't pause on a console prompt:</p>
            <pre data-lang="toml" data-title="pumpkin.toml"><code>[plugins.overrides."stonyperms-pumpkin"]
allowed_permissions = ["http.outbound", "fs.read.data", "fs.write.data"]</code></pre>
          </div>
          <ol class="wiki-steps">
            <li>
              <span class="wiki-step-title">Download the WASM component</span>
              Grab <code>stonyperms-pumpkin-&lt;version&gt;.wasm</code> (or <code>stonyperms-pumpkin-&lt;version&gt;-sqlite.wasm</code> for local SQLite storage) from <a href="https://github.com/andreisugu/stonyperms-pumpkin/releases/latest" target="_blank" rel="noopener noreferrer">StonyPerms Pumpkin Releases</a> and place it in <code>plugins/</code>.
            </li>
            <li>
              <span class="wiki-step-title">Start Pumpkin &amp; verify</span>
              First boot creates <code>plugins/data/stonyperms-pumpkin/config.toml</code> in <code>standalone</code> mode (local JSON). Look for <code>StonyPerms Pumpkin adapter loaded</code> and run <code>/stonyperms status</code>.
            </li>
            <li>
              <span class="wiki-step-title">Optional · Connect to Gate or Velocity (Bridge Mode)</span>
              Set <code>mode = "bridge"</code>, <code>server_name</code>, <code>[bridge].url</code>, and <code>[bridge].token_file</code> (or env var <code>STONYPERMS_TOKEN</code>) in <code>config.toml</code>, then restart.
            </li>
          </ol>
        </div>
      </div>

      <h2>Your First Ranks</h2>
      <p>StonyPerms creates a <code>default</code> group automatically. Create your first rank and assign yourself admin in 4 commands (use <code>/spg</code> on Gate, <code>/spv</code> on Velocity, or <code>/sp</code> / <code>/stonyperms</code> on Paper, Fabric, NeoForge, and Pumpkin):</p>
      <pre data-lang="commands" data-title="Create VIP and Admin groups"><code>/sp creategroup vip 30 "&amp;6[VIP]"
/sp group vip parent add default
/sp group vip meta setprefix 30 "&amp;6[VIP] "
/sp user YourName parent add vip</code></pre>
      <p>Prefer clicking instead of typing commands? Run <code>/sp editor</code> to open the live visual <a href="/wiki/web-editor">Web Permissions Editor</a>.</p>
    `
  },
  {
    category: "START HERE",
    slug: "modes-and-architecture",
    title: "Standalone vs. Bridge",
    heading: "Operating Modes & Architecture",
    lead: "Every backend adapter can run completely standalone with its own local storage, or bridge live to a Gate or Velocity proxy hub as a single source of truth.",
    badges: ["Single Server", "Multi-Server Network"],
    keywords: "architecture standalone bridge mode proxy hub sse fail-closed stale grace commands sp",
    html: `
      <h2>Comparing the Two Modes</h2>
      <table>
        <thead>
          <tr><th>Aspect</th><th><code>standalone</code> (Default)</th><th><code>bridge</code></th></tr>
        </thead>
        <tbody>
          <tr><td><strong>Best for</strong></td><td>Single servers, proxy hubs (Gate/Velocity), or standalone SQL setups</td><td>Multi-server networks behind Gate or Velocity</td></tr>
          <tr><td><strong>Source of truth</strong></td><td>Local <code>json</code>, <code>sqlite</code>, <code>mariadb</code>/<code>mysql</code>, or <code>postgresql</code></td><td>Gate or Velocity HTTP/SSE hub (<code>/v1/*</code>)</td></tr>
          <tr><td><strong>Network dependency</strong></td><td>None — zero HTTP server or tokens required</td><td>Bearer-authenticated HTTP + live <code>GET /v1/events</code> SSE</td></tr>
          <tr><td><strong>Evaluation engine</strong></td><td>In-process engine verified against shared <code>spec/</code> fixtures</td><td>Proxy evaluates; backend caches &amp; applies snapshots</td></tr>
          <tr><td><strong>Commands registered</strong></td><td>Game servers: <code>/sp</code>, <code>/stonyperms</code> · Gate: <code>/spg</code>, <code>/stonypermsgate</code> · Velocity: <code>/spv</code>, <code>/stonypermsvelocity</code></td><td>Game servers keep <code>/sp</code> &amp; <code>/stonyperms</code> (proxies never claim <code>/sp</code>)</td></tr>
          <tr><td><strong>Writes by default</strong></td><td>Enabled (set <code>write.enabled: false</code> for read-only)</td><td>Disabled / fail-closed (enable explicitly with a distinct write token)</td></tr>
        </tbody>
      </table>

      <h2>Network Topology (Bridge Mode)</h2>
      <pre data-lang="text" data-title="Proxy hub to backend sync"><code>                    ┌──────────────────────────────────────────────┐
                    │   Gate (stonyperms-gate) OR Velocity (:vel)  │
                    │   Storage: JSON / SQLite / MariaDB / PG      │
                    │   Embedded Web UI + HTTP /v1/* + SSE /events │
                    └──────────────────────┬───────────────────────┘
                                           │ Scoped Bearer Token + ETag + SSE
              ┌────────────────────────────┼────────────────────────────┐
              ▼                            ▼                            ▼
  ┌───────────────────────┐   ┌────────────────────────┐   ┌────────────────────────┐
  │ Paper / Folia         │   │ Fabric / Quilt / NeoF. │   │ PumpkinMC (WASM)       │
  │ PermissionAttachment  │   │ fabric-permissions-api │   │ PlayerPermissionCheck  │
  │ Vault + PlaceholderAPI│   │ stonyperms:handler     │   │ Local cache + IPC API  │
  └───────────────────────┘   └────────────────────────┘   └────────────────────────┘</code></pre>

      <h2>Resilience &amp; Failure Policy</h2>
      <p>In <code>bridge</code> mode, backends never stall server ticks waiting on HTTP. Every online player's evaluated snapshot is cached locally with ETag conditional refresh and SSE invalidation:</p>
      <ul>
        <li><strong>Hub briefly unreachable (within <code>stale-grace-seconds</code>, default 300s):</strong> If <code>use-stale-on-error</code> is <code>true</code>, cached snapshots keep serving seamlessly while SSE reconnects with exponential backoff (1s–30s).</li>
        <li><strong>No usable snapshot after grace window:</strong> With <code>fail-closed: true</code> (default), StonyPerms-managed permissions deny safely rather than leaking elevated access; set <code>fail-closed: false</code> to fall back to platform defaults.</li>
        <li><strong><code>undefined</code> evaluation:</strong> StonyPerms never guesses — when no rule matches a node, the platform's own default (op level, Bukkit plugin default, NeoForge node default) applies.</li>
        <li><strong>Operator break-glass:</strong> <code>apply-to-ops: true</code> (default) lets StonyPerms manage operators too, while Pumpkin/Java keep admin break-glass safe when configured. Set <code>apply-to-ops: false</code> to leave ops fully vanilla.</li>
      </ul>

      <div class="wiki-callout note">
        <div class="wiki-callout-title">Note · Upgrading from legacy pre-standalone configs</div>
        <p>Fresh installs always generate <code>standalone</code> configs. If an older config file omits the <code>mode</code> field entirely, StonyPerms preserves <code>bridge</code> mode automatically so existing proxy networks never silently lose sync.</p>
      </div>
    `
  },

  /* ==================== SETUP & OPERATIONS ==================== */
  {
    category: "SETUP & OPERATIONS",
    slug: "configuration",
    title: "Configuration",
    heading: "Configuration Reference",
    lead: "Exact config paths, annotated defaults, and credential precedence rules for every platform in the StonyPerms family.",
    badges: ["TOML", "YAML", "Unified Schema", "Env Overrides"],
    keywords: "config toml yml settings http_api bridge standalone storage_type server_name apply_to_ops fail_closed",
    html: `
      <h2>Platform Config Files</h2>
      <p>Every platform in the StonyPerms family shares the exact same canonical section tree (<code>[standalone]</code>, <code>[standalone.database]</code>, <code>[standalone.stack]</code>, <code>[http_api]</code>, <code>[bridge]</code>, <code>[chat]</code>, <code>[display]</code>). Gate, Velocity, Fabric/Quilt, NeoForge, and Pumpkin all use commented <strong>TOML</strong>; Paper/Folia uses idiomatic Bukkit <strong>YAML</strong> with the same structure.</p>
      <div class="wiki-tabs" data-tab-group="platform" data-default-tab="paper">
        <div class="wiki-tab-bar" role="tablist">
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="paper">Paper / Folia</button>
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="fabric">Fabric / Quilt</button>
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="neoforge">NeoForge</button>
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="velocity">Velocity</button>
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="gate">Minekube Gate</button>
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="pumpkin">PumpkinMC</button>
        </div>

        <div class="wiki-tab-panel" data-tab="paper">
          <p><strong>File:</strong> <code>plugins/StonyPerms/config.yml</code> (idiomatic Paper YAML; legacy v1/v2 keys stay supported).</p>
          <pre data-lang="yaml" data-title="plugins/StonyPerms/config.yml"><code>config-version: 3
mode: "standalone"        # "standalone" (default) | "bridge"
server-name: "survival"   # Sent as server=&lt;name&gt; context
apply-to-ops: true
default-actor: ""

standalone:
  storage-type: "json"    # json | sqlite | mysql | mariadb | postgresql
  storage-dir: "data"
  default-group: "default"
  primary-group-calculation: "stored"
  web-base-url: "https://stonyperms.192015145.xyz"
  write-enabled: true

bridge:                   # Used when mode: "bridge"
  url: "http://127.0.0.1:8737"
  token-file: "token"     # Relative to plugins/StonyPerms/
  write-enabled: false
  write-token-file: ""
  refresh-seconds: 30
  stale-grace-seconds: 300
  fail-closed: true
  use-stale-on-error: true
  sse-enabled: true
  sse-reconnect-min-ms: 1000
  sse-reconnect-max-ms: 30000

chat:
  enabled: true
  format: "{prefix}{name}{suffix}&amp;r&amp;7: &amp;f{message}"
display:
  enabled: true

integrations:
  placeholderapi: true
  vault: true</code></pre>
        </div>

        <div class="wiki-tab-panel" data-tab="fabric">
          <p><strong>File:</strong> <code>config/stonyperms.toml</code> (auto-migrated with backup from legacy <code>config/stonyperms.json</code> or <code>config/stonyperms-bridge.json</code>).</p>
          <pre data-lang="toml" data-title="config/stonyperms.toml"><code>config_version = 3
mode = "standalone"          # "standalone" (default) | "bridge"
server_name = "fabric-1"
apply_to_ops = true
default_actor = ""

[standalone]
storage_type = "json"        # json | sqlite | mysql | mariadb | postgresql
storage_dir = "stonyperms/data"
default_group = "default"
primary_group_calculation = "stored"
web_base_url = "https://stonyperms.192015145.xyz"
write_enabled = true

[bridge]                     # Used when mode = "bridge"
url = "http://127.0.0.1:8737"
token_file = "token"
write_enabled = false
write_token_file = ""
refresh_seconds = 30
stale_grace_seconds = 300
fail_closed = true
use_stale_on_error = true
sse_enabled = true

[chat]
enabled = true
format = "{prefix}{name}{suffix}&amp;r&amp;7: &amp;f{message}"

[display]
enabled = true</code></pre>
        </div>

        <div class="wiki-tab-panel" data-tab="neoforge">
          <p><strong>File:</strong> <code>config/stonyperms.toml</code> (auto-migrated from legacy <code>config/stonyperms.json</code>; auto-activates <code>stonyperms:handler</code> in <code>config/neoforge-synced.toml</code> when still at NeoForge's default).</p>
          <pre data-lang="toml" data-title="config/stonyperms.toml"><code>config_version = 3
mode = "standalone"          # "standalone" (default) | "bridge"
server_name = "modded-1"
apply_to_ops = true
default_actor = ""

[standalone]
storage_type = "json"        # json | sqlite | mysql | mariadb | postgresql
storage_dir = "stonyperms/data"
default_group = "default"
primary_group_calculation = "stored"
write_enabled = true

[bridge]                     # Used when mode = "bridge"
url = "http://127.0.0.1:8737"
token_file = "token"
write_enabled = false
sse_enabled = true

[chat]
enabled = true
format = "{prefix}{name}{suffix}&amp;r&amp;7: &amp;f{message}"

[display]
enabled = true</code></pre>
        </div>

        <div class="wiki-tab-panel" data-tab="velocity">
          <p><strong>File:</strong> <code>plugins/stonyperms/config.toml</code>.</p>
          <pre data-lang="toml" data-title="plugins/stonyperms/config.toml"><code>config_version = 2
mode = "standalone"          # "standalone" (hub) | "bridge" (client)
default_actor = ""

[proxy]
apply_proxy_permissions = true
apply_server_contexts = true

[standalone]
storage_type = "json"        # json | sqlite | mysql | mariadb | postgresql
storage_dir = "data"
default_group = "default"
primary_group_calculation = "stored"

[http_api]
enabled = false              # Set true to serve backends + embedded Web UI
listen = "127.0.0.1:8737"
token_file = "api.token"     # Relative to plugins/stonyperms/
write_enabled = false
write_token_file = ""
sse_enabled = true
editor_public_url = ""       # Set public https:// origin behind reverse proxy</code></pre>
        </div>

        <div class="wiki-tab-panel" data-tab="gate">
          <p><strong>File:</strong> <code>config/stonyperms.toml</code> (override path with <code>STONYPERMS_CONFIG</code>; legacy flat v4 configs auto-migrate with backup).</p>
          <pre data-lang="toml" data-title="config/stonyperms.toml"><code>config_version = 5

[proxy]
apply_proxy_permissions = true
apply_server_contexts = true

[standalone]
storage_type = "json"                # json | sqlite | mysql | mariadb | postgresql
storage_dir = "config/stonyperms"
default_group = "default"
primary_group_calculation = "stored" # stored | parents-by-weight | all-parents-by-weight
audit_log = true
web_paste_url = "https://stonyperms-paste.192015145.xyz" # "" / "disabled" for offline #data=sp1_ URLs

[standalone.stack]
prefix_enabled = false
suffix_enabled = false
deduplicate = true

[http_api]
enabled = false
listen = "127.0.0.1:8737"
token_file = "config/stonyperms-api.token"
allow_remote = false
tls_cert = ""
tls_key = ""
editor_public_url = ""
write_enabled = false
write_token_file = ""
sse_enabled = true
sse_max_clients = 32</code></pre>
        </div>

        <div class="wiki-tab-panel" data-tab="pumpkin">
          <p><strong>File:</strong> <code>plugins/data/stonyperms-pumpkin/config.toml</code>.</p>
          <pre data-lang="toml" data-title="plugins/data/stonyperms-pumpkin/config.toml"><code>config_version = 2
mode = "standalone"          # "standalone" (default) | "bridge"
server_name = "pumpkin"
apply_to_ops = true
default_actor = "pumpkin"

[standalone]
storage_type = "json"        # "json" | "sqlite" (requires -sqlite.wasm build)
storage_dir = "data"
default_group = "default"
primary_group_calculation = "stored"

[standalone.database]
file = "stonyperms.db"
table_prefix = "stonyperms_"

[bridge]                     # Used when mode = "bridge"
url = "http://127.0.0.1:8737"
token_file = ""
write_enabled = false
refresh_seconds = 30
stale_grace_seconds = 300
fail_closed = true
use_stale_on_error = true
require_write_node = true
sse_enabled = false          # Bounded /v1/events poll (WASM opt-in)
sse_poll_seconds = 5

[chat]
enabled = false
format = "{prefix}{name}{suffix}&amp;r&amp;7: &amp;f{message}"

[display]
enabled = false

[ipc]
allowed_plugins = []         # Explicit allowlist of Pumpkin plugin IDs</code></pre>
        </div>
      </div>

      <h2>Credential Precedence</h2>
      <p>Keep secrets out of committed config files by using environment variables or <code>0600</code> token files. Every platform uses the same <strong>env → inline → file</strong> precedence, and multi-line token files skip blank lines and <code>#</code> comments automatically.</p>
      <table>
        <thead>
          <tr><th>Secret</th><th>Resolution Order (Highest Priority First)</th></tr>
        </thead>
        <tbody>
          <tr><td><strong>SQL Database Password</strong> (Gate &amp; Java)</td><td>1. <code>STONYPERMS_DB_PASSWORD</code> &nbsp;→&nbsp; 2. inline <code>standalone.database.password</code> &nbsp;→&nbsp; 3. <code>standalone.database.password_file</code> / <code>password-file</code></td></tr>
          <tr><td><strong>Hub Read Token</strong> (Gate &amp; Velocity)</td><td>1. <code>STONYPERMS_API_TOKEN</code> &nbsp;→&nbsp; 2. <code>http_api.token_file</code> &nbsp;→&nbsp; 3. inline <code>http_api.token</code></td></tr>
          <tr><td><strong>Hub Write Token</strong> (Gate &amp; Velocity)</td><td>1. <code>STONYPERMS_API_WRITE_TOKEN</code> &nbsp;→&nbsp; 2. <code>http_api.write_token_file</code> &nbsp;→&nbsp; 3. inline <code>http_api.write_token</code></td></tr>
          <tr><td><strong>Bridge Read Token</strong> (All Backends &amp; Velocity Client)</td><td>1. <code>STONYPERMS_TOKEN</code> <em>(Pumpkin also checks <code>STONYPERMS_PUMPKIN_TOKEN</code> / <code>STONYPERMS_BRIDGE_TOKEN</code>)</em> &nbsp;→&nbsp; 2. <code>bridge.token_file</code> / <code>token-file</code> &nbsp;→&nbsp; 3. inline <code>bridge.token</code></td></tr>
          <tr><td><strong>Bridge Write Token</strong> (All Backends &amp; Velocity Client)</td><td>1. <code>STONYPERMS_WRITE_TOKEN</code> *(Pumpkin also checks <code>STONYPERMS_PUMPKIN_WRITE_TOKEN</code> / <code>STONYPERMS_BRIDGE_WRITE_TOKEN</code>)* &nbsp;→&nbsp; 2. inline <code>bridge.write_token</code> &nbsp;→&nbsp; 3. <code>bridge.write_token_file</code> / <code>write-token-file</code></td></tr>
        </tbody>
      </table>
    `
  },
  {
    category: "SETUP & OPERATIONS",
    slug: "storage-types",
    title: "Storage & Databases",
    heading: "Storage Backends & Migration",
    lead: "Start with zero-dependency JSON flat files or switch to SQLite, MariaDB/MySQL, or PostgreSQL — all sharing the exact same schema v1 across Gate, Java, and Pumpkin.",
    badges: ["JSON", "SQLite", "MariaDB / MySQL", "PostgreSQL"],
    keywords: "storage database json sqlite mysql mariadb postgres postgresql hikari wal export import migrate",
    html: `
      <h2>Supported Backends</h2>
      <table>
        <thead>
          <tr><th><code>storage_type</code></th><th>Gate (Go)</th><th>Java (Velocity / Paper / Fabric / NeoForge)</th><th>Pumpkin (WASM)</th><th>Notes</th></tr>
        </thead>
        <tbody>
          <tr><td><code>json</code> <em>(default)</em></td><td>Atomic JSON</td><td>Atomic JSON (Gson)</td><td>Atomic JSON</td><td>Stores <code>groups.json</code>, <code>tracks.json</code>, <code>logs.json</code>, and <code>users/&lt;uuid&gt;.json</code>. Zero external services.</td></tr>
          <tr><td><code>sqlite</code> / <code>sqlite3</code></td><td>Pure-Go <code>modernc.org/sqlite</code></td><td>HikariCP + <code>sqlite-jdbc</code></td><td>Optional <code>-sqlite.wasm</code></td><td>Single-file 16-table schema. Gate/Java use WAL; Pumpkin uses <code>journal_mode=DELETE</code> (no WASI <code>mmap</code>).</td></tr>
          <tr><td><code>mariadb</code> / <code>mysql</code></td><td>Pure-Go <code>go-sql-driver/mysql</code></td><td>HikariCP + MariaDB JDBC</td><td>Use <code>bridge</code> mode</td><td>InnoDB tables with <code>utf8mb4_bin</code> collation on <code>meta_key</code> to preserve key casing.</td></tr>
          <tr><td><code>postgresql</code> / <code>postgres</code></td><td>Pure-Go <code>pgx/v5</code></td><td>HikariCP + PostgreSQL JDBC</td><td>Use <code>bridge</code> mode</td><td><code>BIGSERIAL</code> audit log IDs, transactional upserts, and full TLS <code>ssl_mode</code> options.</td></tr>
        </tbody>
      </table>

      <h2>SQL Configuration Examples</h2>
      <div class="wiki-tabs" data-tab-group="storage" data-default-tab="sqlite">
        <div class="wiki-tab-bar" role="tablist">
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="sqlite">SQLite</button>
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="mariadb">MariaDB / MySQL</button>
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="postgres">PostgreSQL</button>
        </div>
        <div class="wiki-tab-panel" data-tab="sqlite">
          <p>Zero setup — SQLite creates <code>stonyperms.db</code> inside your storage directory automatically:</p>
          <pre data-lang="toml" data-title="Gate v5 / Velocity SQLite"><code>[standalone]
storage_type = "sqlite"

[standalone.database]
file = ""                    # Optional path override; defaults to &lt;storage_dir&gt;/stonyperms.db
table_prefix = "stonyperms_"</code></pre>
          <div class="wiki-callout warning">
            <div class="wiki-callout-title">Warning · Moving a SQLite DB from Gate/Java to Pumpkin</div>
            <p>WASI components cannot use <code>mmap</code>, so Pumpkin rejects WAL-mode SQLite files. Run <code>sqlite3 stonyperms.db "PRAGMA journal_mode=DELETE;"</code> once before pointing Pumpkin at a database created by Gate or Java, and never open the same SQLite file from two running servers at once.</p>
          </div>
        </div>
        <div class="wiki-tab-panel" data-tab="mariadb">
          <pre data-lang="toml" data-title="Gate v5 / Velocity MariaDB"><code>[standalone]
storage_type = "mariadb"

[standalone.database]
host = "127.0.0.1"
port = 3306
database = "stonyperms"
username = "stonyperms"
password_file = "config/db.password"   # Or set STONYPERMS_DB_PASSWORD env var
table_prefix = "stonyperms_"
ssl_mode = "prefer"</code></pre>
        </div>
        <div class="wiki-tab-panel" data-tab="postgres">
          <pre data-lang="toml" data-title="Gate v5 / Velocity PostgreSQL"><code>[standalone]
storage_type = "postgresql"

[standalone.database]
host = "127.0.0.1"
port = 5432
database = "stonyperms"
username = "stonyperms"
password_file = "config/db.password"   # Or set STONYPERMS_DB_PASSWORD env var
table_prefix = "stonyperms_"
ssl_mode = "require"</code></pre>
        </div>
      </div>

      <h2>Migrating Between Backends</h2>
      <p>Because Gate, Java, and Pumpkin share the exact same <code>ExportBundle</code> format (<code>.json</code> or gzipped <code>.json.gz</code>), you can move data between any backend or platform cleanly:</p>
      <ol class="wiki-steps">
        <li><span class="wiki-step-title">Export your current dataset</span>Run <code>/sp export migration-backup.json.gz</code> (saves under <code>&lt;storage_dir&gt;/exports/</code>).</li>
        <li><span class="wiki-step-title">Switch storage backend</span>Change <code>storage_type</code> and <code>[standalone.database]</code> in your config, then restart the server/proxy.</li>
        <li><span class="wiki-step-title">Restore into the new backend</span>Run <code>/sp import migration-backup.json.gz --replace</code> and verify with <code>/sp info</code>.</li>
      </ol>
    `
  },
  {
    category: "SETUP & OPERATIONS",
    slug: "bridge-sync",
    title: "Bridge & Proxy Sync",
    heading: "Bridge & Multi-Server Proxy Sync",
    lead: "Run Gate or Velocity as your single source of truth and push live permission changes to Paper, Folia, Fabric, Quilt, NeoForge, and Pumpkin backends in under a second.",
    badges: ["HTTP + Live SSE", "Dual-Tier Auth", "Zero-Downtime Rotation"],
    keywords: "bridge proxy sync sse token rotation tls reverse proxy editor public url",
    html: `
      <h2>Step-by-Step Network Setup</h2>
      <ol class="wiki-steps">
        <li>
          <span class="wiki-step-title">Generate a read token (and optional write token)</span>
          Tokens must be at least 16 characters with no whitespace. Read and write tokens <strong>must be different</strong> — startup refuses overlapping tokens.
          <pre data-lang="bash" data-title="Provision 0600 tokens"><code>umask 077
openssl rand -hex 32 &gt; stonyperms-api.token
# Optional (only if backends should run mutating /stonyperms commands):
openssl rand -hex 32 &gt; stonyperms-api-write.token
chmod 600 stonyperms-api*.token</code></pre>
        </li>
        <li>
          <span class="wiki-step-title">Enable the HTTP/SSE Hub on Gate or Velocity</span>
          <div class="wiki-tabs" data-tab-group="hub" data-default-tab="gate">
            <div class="wiki-tab-bar" role="tablist">
              <button type="button" class="wiki-tab-btn" role="tab" data-tab="gate">Minekube Gate</button>
              <button type="button" class="wiki-tab-btn" role="tab" data-tab="velocity">Velocity 4.4</button>
            </div>
            <div class="wiki-tab-panel" data-tab="gate">
              <pre data-lang="toml" data-title="config/stonyperms.toml"><code>[http_api]
enabled = true
listen = "127.0.0.1:8737"
token_file = "config/stonyperms-api.token"
sse_enabled = true
# Optional write tier:
# write_enabled = true
# write_token_file = "config/stonyperms-api-write.token"</code></pre>
            </div>
            <div class="wiki-tab-panel" data-tab="velocity">
              <pre data-lang="toml" data-title="plugins/stonyperms/config.toml"><code>[http_api]
enabled = true
listen = "127.0.0.1:8737"
token_file = "api.token"
sse_enabled = true
# Optional write tier:
# write_enabled = true
# write_token_file = "api-write.token"</code></pre>
            </div>
          </div>
        </li>
        <li>
          <span class="wiki-step-title">Verify the Hub API is alive</span>
          <pre data-lang="bash" data-title="Health check"><code>curl -sf -H "Authorization: Bearer $(cat stonyperms-api.token)" \
  http://127.0.0.1:8737/v1/health</code></pre>
          You should see <code>{"status":"ok","schemaVersion":1,...,"sseEnabled":true}</code>.
        </li>
        <li>
          <span class="wiki-step-title">Point each backend at the Hub</span>
          Copy the read token to each backend, set <code>mode</code> to <code>"bridge"</code>, set <code>server-name</code> / <code>serverName</code> / <code>server_name</code> to match your proxy's backend name (so <code>server=lobby</code> contexts match!), restart, and confirm <code>sse=connected</code> via <code>/stonyperms status</code>.
        </li>
      </ol>

      <h2>Zero-Downtime Token Rotation</h2>
      <p>Gate and Velocity accept up to <strong>4 newline-separated tokens</strong> per token file (ignoring blank lines and <code>#</code> comments). To rotate without kicking backends offline:</p>
      <ol>
        <li>Append the new token as a second line in the hub's token file and restart/reload the hub.</li>
        <li>Update each backend to the new token (backends always use the first active non-comment line).</li>
        <li>Remove the old token line from the hub's token file.</li>
      </ol>

      <h2>Remote Backends, TLS &amp; Reverse Proxies</h2>
      <div class="wiki-callout warning">
        <div class="wiki-callout-title">Security · Never expose plaintext HTTP on a public interface</div>
        <p>Keep <code>[http_api] listen = "127.0.0.1:8737"</code> on a single host. Across machines, bind over a private tailnet/WireGuard interface (<code>allow_remote = true</code>) and enable TLS (<code>tls_cert</code> / <code>tls_key</code>) or terminate HTTPS with Caddy/Nginx.</p>
      </div>
      <p>If admins click <code>/sp editor</code> links from outside localhost, set <code>[http_api] editor_public_url = "https://perms.example.com"</code> so generated links use your public HTTPS origin.</p>
    `
  },
  {
    category: "SETUP & OPERATIONS",
    slug: "troubleshooting",
    title: "Troubleshooting & FAQ",
    heading: "Troubleshooting & FAQ",
    lead: "Fast answers for the most common setup gotchas across Paper/Folia, Fabric/Quilt, NeoForge, Velocity, Gate, and PumpkinMC.",
    badges: ["Diagnostics", "Common Fixes"],
    keywords: "troubleshooting faq error help neoforge permissionhandler pumpkin quilt token wal fail-closed",
    html: `
      <h2>Mod permissions aren't working on NeoForge</h2>
      <p>StonyPerms auto-activates <code>stonyperms:handler</code> when NeoForge is at its default, but if another permission mod was previously configured, explicitly set it in <code>config/neoforge-synced.toml</code> and restart:</p>
      <pre data-lang="toml" data-title="config/neoforge-synced.toml"><code>permissionHandler = "stonyperms:handler"</code></pre>

      <h2>Pumpkin pauses on startup or refuses to load the plugin</h2>
      <p>Headless Pumpkin <code>0.3.1+</code> servers block waiting for interactive permission approval unless capabilities are pre-approved in <code>pumpkin.toml</code>:</p>
      <pre data-lang="toml" data-title="pumpkin.toml"><code>[plugins.overrides."stonyperms-pumpkin"]
allowed_permissions = ["http.outbound", "fs.read.data", "fs.write.data"]</code></pre>

      <h2>Quilt Loader fails dependency resolution</h2>
      <p>Do <strong>not</strong> install QSL or Quilted Fabric API (QFAPI — discontinued in late 2025/early 2026). Place <code>stonyperms-java-fabric-&lt;version&gt;.jar</code>, standard <strong>Fabric API</strong>, and <strong><code>fabric-permissions-api</code></strong> in <code>mods/</code>, and verify your Quilt Loader release satisfies Fabric API's minimum <code>fabricloader</code> version.</p>

      <h2>Bridge mode fails with "no API token" or HTTP 401/403</h2>
      <ul>
        <li><strong>Missing token:</strong> Bridge mode requires a read token of at least 16 characters via <code>STONYPERMS_TOKEN</code>, inline <code>api.token</code>, or <code>api.token-file</code>. If you don't run a proxy, switch <code>mode</code> to <code>"standalone"</code>.</li>
        <li><strong>403 <code>insufficient_scope</code>:</strong> You sent the <em>read</em> token to a write route (or <code>GET /v1/logs</code>). Enable the write tier on the hub with a <strong>separate</strong> write token and pass it as <code>write-token</code> / <code>STONYPERMS_WRITE_TOKEN</code>.</li>
        <li><strong>Overlapping tokens error:</strong> Read and write tokens must never be identical.</li>
      </ul>

      <h2>Which command targets my proxy vs. my game server?</h2>
      <p>StonyPerms follows LuckPerms' exact platform alias separation so proxy commands never shadow backend commands: use <code>/spg</code> (or <code>/stonypermsgate</code>) for <strong>Minekube Gate</strong>, <code>/spv</code> (or <code>/stonypermsvelocity</code>) for <strong>Velocity</strong>, and <code>/sp</code> (or <code>/stonyperms</code>) for <strong>Paper / Folia, Fabric / Quilt, NeoForge, and Pumpkin</strong> in both <code>standalone</code> and <code>bridge</code> modes.</p>

      <h2>Operators still have (or lost) vanilla op permissions</h2>
      <p>By default, <code>apply-to-ops: true</code> lets StonyPerms manage operators too. Set <code>apply-to-ops: false</code> if you want vanilla ops to bypass StonyPerms evaluation. Note that <code>undefined</code> nodes never revoke OP access — only explicit <code>false</code> denials do.</p>

      <h2>Why don't <code>minecraft.command.*</code> permissions work (or show up in autocomplete) on Fabric or NeoForge?</h2>
      <p>StonyPerms only suggests permissions that are actually <strong>declared by the server/plugins/mods</strong>, <strong>observed at runtime</strong> when a check fires, <strong>already saved in your store</strong>, or <strong>reported by a connected backend</strong> (plus StonyPerms' own nodes and built-in proxy commands) — no hardcoded third-party or fake command lists.</p>
      <ul>
        <li><strong>Paper / Folia:</strong> Works out of the box — Paper registers every <code>minecraft.command.&lt;cmd&gt;</code> node natively via <code>PluginManager</code>, so they appear immediately in tab-complete and StonyPermsWeb.</li>
        <li><strong>Fabric / Quilt:</strong> Vanilla Minecraft only checks OP levels (0–4), and neither Fabric API nor <code>fabric-permissions-api</code> hooks vanilla commands. Install <strong>VanillaPermissions</strong> (<code>DrexHD/VanillaPermissions</code>, mod id <code>vanilla-permissions</code>, e.g. <code>0.4.1+26.4</code>) alongside StonyPerms — just like LuckPerms on Fabric. StonyPerms records real checks dynamically as mods evaluate them (use <code>/sp verbose record</code> to discover checks that haven't fired yet).</li>
        <li><strong>NeoForge:</strong> NeoForge's <code>PermissionAPI</code> does not wrap vanilla commands (and <code>VanillaPermissions</code> is Fabric/Quilt-only), so only mods that register NeoForge <code>PermissionNode</code>s or invoke <code>PermissionAPI</code> are intercepted and suggested.</li>
        <li><strong>Gate / Velocity hubs:</strong> Hubs suggest their own built-in commands, nodes observed at runtime, and whatever connected backends report in their catalogs.</li>
        <li><strong>PumpkinMC:</strong> PumpkinMC checks built-in commands natively as <code>minecraft:command.&lt;cmd&gt;</code> (colon, with <code>banip</code>/<code>pardonip</code> and <code>pumpkin:command.*</code>). Because Pumpkin's WIT API has no permission-registry listing method, StonyPerms records nodes as <code>PlayerPermissionCheckEvent</code> fires (use <code>/sp verbose record</code> for discovery). At evaluation time, StonyPerms still checks the exact <code>minecraft:command.&lt;cmd&gt;</code> node first and falls back to <code>minecraft.command.&lt;cmd&gt;</code> when undefined (mapping <code>banip</code>→<code>ban-ip</code> and <code>pardonip</code>→<code>pardon-ip</code>) so shared cross-network rules work everywhere.</li>
      </ul>

      <h2>Checking why a permission resolved to true/false/undefined</h2>
      <pre data-lang="commands" data-title="Trace any permission check"><code>/sp check Steve essentials.fly server=lobby
/sp verbose record Steve
# reproduce the action in game, then:
/sp verbose paste</code></pre>
      <p><code>undefined</code> means no StonyPerms node matched, so the server's built-in default applied.</p>
    `
  },

  /* ==================== COMMANDS ==================== */
  {
    category: "COMMANDS",
    slug: "general-commands",
    title: "General Commands",
    heading: "General & Utility Commands",
    lead: "Diagnostics, reload/sync, search, bulk updates, exports, and StonyPermsWeb session launchers.",
    badges: ["Game Servers: /sp, /stonyperms", "Gate: /spg", "Velocity: /spv", "Brigadier Tab-Complete"],
    keywords: "commands sp spg spv stonypermsgate stonypermsvelocity stonyperms info status reload reloadconfig refresh sync networksync check search bulkupdate export import editor verbose tree",
    html: `
      <div class="wiki-callout note">
        <div class="wiki-callout-title">Command Aliases (Exact LuckPerms-Style Platform Separation)</div>
        <p>Proxy and backend commands are strictly separated so you can always control either layer without collisions:</p>
        <table>
          <thead>
            <tr><th>Paper / Folia / Fabric / Quilt / NeoForge / Pumpkin</th><th>Minekube Gate Proxy</th><th>Velocity Proxy</th></tr>
          </thead>
          <tbody>
            <tr><td><code>/sp</code></td><td><code>/spg</code></td><td><code>/spv</code></td></tr>
            <tr><td><code>/stonyperms</code></td><td><code>/stonypermsgate</code></td><td><code>/stonypermsvelocity</code></td></tr>
          </tbody>
        </table>
        <p>Neither proxy claims <code>/sp</code> or <code>/stonyperms</code>, so those always pass through cleanly to the backend game server you are standing on (in both <code>standalone</code> and <code>bridge</code> modes). All command examples below use <code>/sp</code> — swap in <code>/spg</code> on Gate or <code>/spv</code> on Velocity.</p>
      </div>

      <h2>Command Reference</h2>
      <div class="wiki-cmd-filter">
        <input type="text" placeholder="Filter general commands (e.g. editor, sync, export)...">
        <span class="wiki-cmd-count"></span>
      </div>
      <table>
        <thead>
          <tr><th>Command</th><th>Permission</th><th>Description</th></tr>
        </thead>
        <tbody>
          <tr><td><code>/sp info</code></td><td><code>stonyperms.info</code></td><td>Show loaded user, group, track counts, storage target, and revision</td></tr>
          <tr><td><code>/stonyperms status</code></td><td><code>stonyperms.admin</code></td><td>Backend/adapter diagnostics: mode, loader, API URL, SSE state, cached players, last error</td></tr>
          <tr><td><code>/sp reload</code></td><td><code>stonyperms.sync</code></td><td>Reload permissions data from storage without reloading configuration</td></tr>
          <tr><td><code>/sp reloadconfig</code></td><td><code>stonyperms.sync</code></td><td>Re-read configuration, apply safe changes, then reload permissions data</td></tr>
          <tr><td><code>/sp sync</code></td><td><code>stonyperms.sync</code></td><td>Reload authoritative permissions data from storage</td></tr>
          <tr><td><code>/sp networksync</code></td><td><code>stonyperms.sync</code></td><td>Reload storage and broadcast a live SSE refresh across all connected backends</td></tr>
          <tr><td><code>/stonyperms refresh [player]</code></td><td><code>stonyperms.admin</code></td><td>Force-refresh cached snapshot(s) from the hub on a backend server</td></tr>
          <tr><td><code>/sp check &lt;user&gt; &lt;perm&gt; [ctx...]</code></td><td><code>stonyperms.check</code></td><td>Trace exact evaluation result (<code>true</code> / <code>false</code> / <code>undefined</code>) and winning source</td></tr>
          <tr><td><code>/sp search &lt;perm|group.&lt;g&gt;&gt; [page]</code></td><td><code>stonyperms.search</code></td><td>Find every user and group holding a matching permission node or parent</td></tr>
          <tr><td><code>/sp bulkupdate &lt;scope&gt; &lt;action&gt; ...</code></td><td><code>stonyperms.bulkupdate</code></td><td>Mass update or delete nodes/parents with 60s dry-run confirmation</td></tr>
          <tr><td><code>/sp export &lt;file&gt;</code></td><td><code>stonyperms.export</code></td><td>Export all groups, tracks &amp; users to <code>.json</code> or gzipped <code>.json.gz</code></td></tr>
          <tr><td><code>/sp import [luckperms] &lt;file&gt; [--replace]</code></td><td><code>stonyperms.import</code></td><td>Merge or replace data from a StonyPerms bundle or a LuckPerms <code>/lp export</code> file (auto-detected)</td></tr>
          <tr><td><code>/sp editor [filter]</code></td><td><code>stonyperms.editor</code></td><td>Open a live, E2E-encrypted ephemeral paste (<code>#p=</code>), or portable StonyPermsWeb editor session</td></tr>
          <tr><td><code>/sp applyedits &lt;code&gt;</code></td><td><code>stonyperms.applyedits</code></td><td>Apply an E2E-encrypted <code>p1_</code> or portable <code>sp1_</code> / <code>sp2_</code> edit code from StonyPermsWeb</td></tr>
          <tr><td><code>/sp verbose &lt;on|off|record|paste&gt;</code></td><td><code>stonyperms.verbose</code></td><td>Stream live checks to chat or upload a silent recording with caller stack traces to the Verbose Viewer</td></tr>
          <tr><td><code>/sp tree [scope] [player]</code></td><td><code>stonyperms.tree</code></td><td>Open all known proxy + backend permission nodes in the Permission Tree Viewer, optionally color-coded for a player</td></tr>
        </tbody>
      </table>
    `
  },
  {
    category: "COMMANDS",
    slug: "user-commands",
    title: "User Commands",
    heading: "User Commands",
    lead: "Inspect and modify individual players by username or UUID — permissions, group memberships, promotion tracks, prefixes, suffixes, and metadata.",
    badges: ["/sp user <player|uuid> ..."],
    keywords: "user commands permission set settemp unset parent add setprimary promote demote meta prefix suffix clone clear",
    html: `
      <h2>Command Reference</h2>
      <div class="wiki-cmd-filter">
        <input type="text" placeholder="Filter user commands (e.g. settemp, promote, prefix)...">
        <span class="wiki-cmd-count"></span>
      </div>
      <table>
        <thead>
          <tr><th>Command</th><th>Description</th></tr>
        </thead>
        <tbody>
          <tr><td><code>/sp user &lt;u&gt; info</code></td><td>Show UUID, primary group, parents, effective prefix/suffix, and node count</td></tr>
          <tr><td><code>/sp user &lt;u&gt; editor</code></td><td>Open StonyPermsWeb focused directly on this user</td></tr>
          <tr><td><code>/sp user &lt;u&gt; permission info [page]</code></td><td>List direct permission nodes with values, expiries, and contexts</td></tr>
          <tr><td><code>/sp user &lt;u&gt; permission set &lt;node&gt; [true|false] [ctx...]</code></td><td>Grant or explicitly deny a permission node</td></tr>
          <tr><td><code>/sp user &lt;u&gt; permission settemp &lt;node&gt; [true|false] &lt;dur&gt; [mod] [ctx...]</code></td><td>Set a temporary node (modifier: <code>accumulate</code>, <code>replace</code>, or <code>deny</code>)</td></tr>
          <tr><td><code>/sp user &lt;u&gt; permission unset &lt;node&gt; [ctx...]</code></td><td>Remove a permanent permission node</td></tr>
          <tr><td><code>/sp user &lt;u&gt; permission unsettemp &lt;node&gt; [ctx...]</code></td><td>Remove only a temporary node, keeping permanent ones untouched</td></tr>
          <tr><td><code>/sp user &lt;u&gt; permission check &lt;node&gt; [ctx...]</code></td><td>Evaluate a node for this user with trace output</td></tr>
          <tr><td><code>/sp user &lt;u&gt; parent info</code></td><td>List direct and inherited parent groups</td></tr>
          <tr><td><code>/sp user &lt;u&gt; parent add &lt;group&gt; [ctx...]</code></td><td>Add a parent group without removing existing groups</td></tr>
          <tr><td><code>/sp user &lt;u&gt; parent set &lt;group&gt; [ctx...]</code></td><td>Replace parents and set primary group</td></tr>
          <tr><td><code>/sp user &lt;u&gt; parent remove &lt;group&gt; [ctx...]</code></td><td>Remove a parent group</td></tr>
          <tr><td><code>/sp user &lt;u&gt; parent addtemp &lt;group&gt; &lt;dur&gt; [mod] [ctx...]</code></td><td>Grant temporary group membership (e.g. <code>30d accumulate</code> for donor renewals)</td></tr>
          <tr><td><code>/sp user &lt;u&gt; parent removetemp &lt;group&gt; [ctx...]</code></td><td>Remove temporary parent membership</td></tr>
          <tr><td><code>/sp user &lt;u&gt; parent switchprimarygroup &lt;group&gt;</code></td><td>Change stored primary group</td></tr>
          <tr><td><code>/sp user &lt;u&gt; parent settrack &lt;track&gt; &lt;group&gt; [ctx...]</code></td><td>Atomically move user to a specific group on a track</td></tr>
          <tr><td><code>/sp user &lt;u&gt; parent cleartrack &lt;track&gt; [ctx...]</code></td><td>Remove all groups belonging to a track from the user</td></tr>
          <tr><td><code>/sp user &lt;u&gt; promote &lt;track&gt;</code> / <code>demote &lt;track&gt;</code></td><td>Advance or step back one rank along a promotion track</td></tr>
          <tr><td><code>/sp user &lt;u&gt; meta set &lt;key&gt; &lt;value&gt; [ctx...]</code></td><td>Set custom metadata (e.g. <code>nickname</code>, <code>homes</code>)</td></tr>
          <tr><td><code>/sp user &lt;u&gt; meta settemp &lt;key&gt; &lt;val&gt; &lt;dur&gt; [mod] [ctx...]</code></td><td>Set expiring metadata</td></tr>
          <tr><td><code>/sp user &lt;u&gt; meta setprefix|addprefix &lt;prio&gt; "&lt;val&gt;" [ctx...]</code></td><td>Set (replacing same-context) or add a prioritized prefix</td></tr>
          <tr><td><code>/sp user &lt;u&gt; meta setsuffix|addsuffix &lt;prio&gt; "&lt;val&gt;" [ctx...]</code></td><td>Set or add a prioritized suffix</td></tr>
          <tr><td><code>/sp user &lt;u&gt; meta settempprefix|addtempprefix ...</code></td><td>Temporary prefix (also <code>settempsuffix</code> / <code>addtempsuffix</code>)</td></tr>
          <tr><td><code>/sp user &lt;u&gt; clone &lt;target&gt;</code> / <code>clear</code></td><td>Copy all data to another user or reset user back to default</td></tr>
        </tbody>
      </table>

      <h2>Common Recipes</h2>
      <pre data-lang="commands" data-title="Everyday user examples"><code># Stack 30 days onto a player's VIP rank (extends existing timer!)
/sp user Alex parent addtemp vip 30d accumulate

# Deny a single command only on the survival server
/sp user Alex permission set essentials.fly false server=survival

# Give a player a custom colored chat prefix
/sp user Alex meta setprefix 100 "&amp;d[Star] "</code></pre>
    `
  },
  {
    category: "COMMANDS",
    slug: "group-commands",
    title: "Group Commands",
    heading: "Group Commands",
    lead: "Create weighted permission groups, wire inheritance trees, rename groups with automatic cascading across users and tracks, and configure group affixes.",
    badges: ["/sp group <name> ..."],
    keywords: "group commands creategroup deletegroup listgroups setweight setdisplayname rename clone listmembers",
    html: `
      <h2>Command Reference</h2>
      <div class="wiki-cmd-filter">
        <input type="text" placeholder="Filter group commands (e.g. weight, rename, permission)...">
        <span class="wiki-cmd-count"></span>
      </div>
      <table>
        <thead>
          <tr><th>Command</th><th>Description</th></tr>
        </thead>
        <tbody>
          <tr><td><code>/sp creategroup &lt;name&gt; [weight] [displayName]</code></td><td>Create a new group with optional weight and display name</td></tr>
          <tr><td><code>/sp deletegroup &lt;name&gt;</code></td><td>Delete a group (the fallback <code>default</code> group is protected)</td></tr>
          <tr><td><code>/sp listgroups</code></td><td>List all groups ordered by weight</td></tr>
          <tr><td><code>/sp group &lt;g&gt; info</code></td><td>Show weight, display name, parents, prefix/suffix, and node count</td></tr>
          <tr><td><code>/sp group &lt;g&gt; editor</code></td><td>Open StonyPermsWeb focused on this group</td></tr>
          <tr><td><code>/sp group &lt;g&gt; setweight &lt;int&gt;</code></td><td>Set inheritance tie-breaking priority (higher weight wins)</td></tr>
          <tr><td><code>/sp group &lt;g&gt; setdisplayname &lt;name&gt;</code></td><td>Set human-readable display name (used by <code>%stonyperms_primary_group_display%</code>)</td></tr>
          <tr><td><code>/sp group &lt;g&gt; rename &lt;newName&gt;</code></td><td>Atomically rename group and cascade updates across users, child groups, and tracks</td></tr>
          <tr><td><code>/sp group &lt;g&gt; clone &lt;newName&gt;</code></td><td>Duplicate all nodes, parents, and meta into a new group</td></tr>
          <tr><td><code>/sp group &lt;g&gt; listmembers</code></td><td>List all users who belong to this group</td></tr>
          <tr><td><code>/sp group &lt;g&gt; permission &lt;info|set|settemp|unset|unsettemp|check|clear&gt; ...</code></td><td>Manage group permission nodes</td></tr>
          <tr><td><code>/sp group &lt;g&gt; parent &lt;info|add|set|remove|addtemp|removetemp|clear&gt; ...</code></td><td>Manage inherited parent groups (cycle-safe)</td></tr>
          <tr><td><code>/sp group &lt;g&gt; meta &lt;info|set|unset|settemp|setprefix|addprefix|setsuffix|...&gt; ...</code></td><td>Manage group prefixes, suffixes, and custom metadata</td></tr>
        </tbody>
      </table>

      <h2>Building a Clean Staff Ladder</h2>
      <pre data-lang="commands" data-title="Weighted inheritance hierarchy"><code>/sp creategroup helper 40 Helper
/sp creategroup mod 60 Moderator
/sp creategroup admin 100 Administrator

/sp group helper parent add default
/sp group mod parent add helper
/sp group admin parent add mod

/sp group helper meta setprefix 40 "&amp;b[Helper] "
/sp group mod meta setprefix 60 "&amp;9[Mod] "
/sp group admin meta setprefix 100 "&amp;c[Admin] "
/sp group admin permission set * true</code></pre>
    `
  },
  {
    category: "COMMANDS",
    slug: "track-commands",
    title: "Track Commands",
    heading: "Track Commands",
    lead: "Define ordered promotion ladders for staff and donor ranks so promotions and demotions are always atomic and consistent.",
    badges: ["/sp track <name> ..."],
    keywords: "track commands createtrack deletetrack listtracks append insert remove rename clone promote demote",
    html: `
      <h2>Command Reference</h2>
      <div class="wiki-cmd-filter">
        <input type="text" placeholder="Filter track commands...">
        <span class="wiki-cmd-count"></span>
      </div>
      <table>
        <thead>
          <tr><th>Command</th><th>Description</th></tr>
        </thead>
        <tbody>
          <tr><td><code>/sp createtrack &lt;track&gt;</code></td><td>Create an empty promotion track</td></tr>
          <tr><td><code>/sp deletetrack &lt;track&gt;</code></td><td>Delete a track (does not remove groups from users)</td></tr>
          <tr><td><code>/sp listtracks</code></td><td>List all configured tracks and their group order</td></tr>
          <tr><td><code>/sp track &lt;t&gt; info</code></td><td>Display the ordered list of groups on the track</td></tr>
          <tr><td><code>/sp track &lt;t&gt; editor</code></td><td>Open StonyPermsWeb directly on the track editor modal</td></tr>
          <tr><td><code>/sp track &lt;t&gt; append &lt;group&gt;</code></td><td>Add a group to the end (highest rank) of the track</td></tr>
          <tr><td><code>/sp track &lt;t&gt; insert &lt;group&gt; &lt;pos&gt;</code></td><td>Insert a group at a 1-based position</td></tr>
          <tr><td><code>/sp track &lt;t&gt; remove &lt;group&gt;</code></td><td>Remove a group from the track</td></tr>
          <tr><td><code>/sp track &lt;t&gt; rename &lt;newName&gt;</code></td><td>Atomically rename the track</td></tr>
          <tr><td><code>/sp track &lt;t&gt; clone &lt;newName&gt;</code></td><td>Duplicate the track under a new name</td></tr>
          <tr><td><code>/sp track &lt;t&gt; clear</code></td><td>Remove all groups from the track</td></tr>
        </tbody>
      </table>

      <h2>Example: Staff Track</h2>
      <pre data-lang="commands" data-title="Create and use a staff track"><code>/sp createtrack staff
/sp track staff append default
/sp track staff append helper
/sp track staff append mod
/sp track staff append admin

# Promote Steve from default -&gt; helper (automatically swaps parents &amp; primary group)
/sp user Steve promote staff
# Jump directly to a specific rung:
/sp user Steve parent settrack staff mod</code></pre>
    `
  },
  {
    category: "COMMANDS",
    slug: "log-commands",
    title: "Logs & Bulk Update",
    heading: "Audit Logs & Bulk Update",
    lead: "Inspect every administrative change with actor attribution, and safely preview mass edits across all users and groups before committing.",
    badges: ["Full Audit Trail", "Dry-Run Preview"],
    keywords: "log audit history bulkupdate mass edit delete confirm preview",
    html: `
      <h2>Audit Log Commands</h2>
      <p>Every CLI command, Web Editor live save, and HTTP API write records an immutable audit entry with timestamp, actor (<code>X-StonyPerms-Actor</code>), target, and action.</p>
      <div class="wiki-cmd-filter">
        <input type="text" placeholder="Filter log commands...">
        <span class="wiki-cmd-count"></span>
      </div>
      <table>
        <thead>
          <tr><th>Command</th><th>Description</th></tr>
        </thead>
        <tbody>
          <tr><td><code>/sp log recent [page]</code></td><td>Show the most recent audit log entries</td></tr>
          <tr><td><code>/sp log search &lt;query&gt; [page]</code></td><td>Search audit entries by action text, actor, or target</td></tr>
          <tr><td><code>/sp log userhistory &lt;user&gt; [page]</code></td><td>View all changes targeting a specific player</td></tr>
          <tr><td><code>/sp log grouphistory &lt;group&gt; [page]</code></td><td>View all changes targeting a specific group</td></tr>
          <tr><td><code>/sp log trackhistory &lt;track&gt; [page]</code></td><td>View all changes targeting a specific track</td></tr>
        </tbody>
      </table>

      <h2>Mass Edits with <code>bulkupdate</code></h2>
      <p><code>bulkupdate</code> always runs a <strong>dry-run preview first</strong> and gives you a 60-second confirmation code (or accepts <code>--confirm</code> for scripts).</p>
      <pre data-lang="commands" data-title="Safe bulk update workflow"><code># 1. Preview deleting every legacy.plugin.* permission across all groups
/sp bulkupdate groups delete "permission ~~ legacy.plugin.%"

# 2. Apply using the printed 60-second confirmation code
/sp bulkupdate confirm &lt;code&gt;

# Or update a permission node name across all users and groups directly:
/sp bulkupdate all update permission old.node new.node --confirm</code></pre>
    `
  },

  /* ==================== CORE CONCEPTS ==================== */
  {
    category: "CORE CONCEPTS",
    slug: "matching-and-specificity",
    title: "Matching & Specificity",
    heading: "Permission Matching & Specificity",
    lead: "Deterministic, cross-language evaluation rules shared identically by Gate (Go), Java, and Pumpkin (Rust) — verified against canonical conformance vectors in CI.",
    badges: ["Exact", "Wildcards", "Shorthand", "RE2 Regex"],
    keywords: "matching specificity wildcard regex shorthand priority weight deny false evaluation spec",
    html: `
      <h2>Pattern Types</h2>
      <table>
        <thead>
          <tr><th>Pattern Type</th><th>Example</th><th>Matches</th></tr>
        </thead>
        <tbody>
          <tr><td><strong>Exact node</strong></td><td><code>essentials.fly</code></td><td>Matches <code>essentials.fly</code> (case-insensitive)</td></tr>
          <tr><td><strong>Prefix wildcard</strong></td><td><code>essentials.*</code></td><td>Matches <code>essentials.fly</code>, <code>essentials.home.set</code>, etc. (keeps dot separator)</td></tr>
          <tr><td><strong>Global wildcard</strong></td><td><code>*</code></td><td>Matches every permission node</td></tr>
          <tr><td><strong>Shorthand expansion</strong></td><td><code>plugin.{home,warp}</code><br><code>homes.{1-10}</code><br><code>mod.(kick|ban)</code></td><td>Expands brace lists, numeric ranges, and alternations (capped at 128 expansions)</td></tr>
          <tr><td><strong>RE2 Regular Expression</strong></td><td><code>r=arena\\.\\d+\\.join</code></td><td>Anchored, case-insensitive RE2 regex; invalid patterns fail closed safely</td></tr>
        </tbody>
      </table>

      <h2>Evaluation Order (Exact Spec)</h2>
      <p>When checking whether a player has a permission in an active context set:</p>
      <ol class="wiki-steps">
        <li>
          <span class="wiki-step-title">Source priority (User beats Groups; Higher weight beats Lower weight)</span>
          Direct user nodes are checked first. If no user node matches, StonyPerms traverses inherited groups in <strong>descending weight order</strong> (breaking weight ties alphabetically by group name, with cycle detection).
        </li>
        <li>
          <span class="wiki-step-title">Node specificity within the winning source</span>
          Inside a single user or group: <strong>exact matches</strong> beat <strong>longer prefix wildcards</strong>, which beat shorter wildcards / <code>*</code> and regex patterns.
        </li>
        <li>
          <span class="wiki-step-title">Context specificity tie-breaker</span>
          If two nodes tie on pattern specificity, the node with <strong>more matching context pairs</strong> wins (e.g. <code>server=lobby world=spawn</code> beats <code>server=lobby</code>, which beats global).
        </li>
        <li>
          <span class="wiki-step-title">Explicit denial (<code>false</code>) wins final ties</span>
          If two nodes are still tied in the same entity, <code>false</code> overrides <code>true</code>.
        </li>
      </ol>

      <div class="wiki-callout tip">
        <div class="wiki-callout-title">Worked Example</div>
        <p>Suppose group <code>vip</code> (weight 30) has <code>essentials.* = true</code> globally, and <code>essentials.fly = false</code> with <code>server=pvp</code>:</p>
        <ul>
          <li>On <code>server=lobby</code>: <code>essentials.fly</code> → <strong><code>true</code></strong> (via <code>essentials.*</code>; the <code>server=pvp</code> rule doesn't apply).</li>
          <li>On <code>server=pvp</code>: <code>essentials.fly</code> → <strong><code>false</code></strong> (exact match + higher context specificity beats <code>essentials.*</code>).</li>
        </ul>
      </div>
    `
  },
  {
    category: "CORE CONCEPTS",
    slug: "contexts",
    title: "Contexts",
    heading: "Contextual Permissions",
    lead: "Scope any permission, group membership, prefix, suffix, or metadata key to specific servers, worlds, dimensions, or custom tags.",
    badges: ["server=", "world=", "Custom Keys"],
    keywords: "context contexts server world dimension gamemode scoping",
    html: `
      <h2>How Contexts Work</h2>
      <p>Append one or more <code>key=value</code> pairs to the end of almost any StonyPerms command. A contextual node only activates when <strong>every</strong> context pair on that node matches the player's current context set.</p>
      <pre data-lang="commands" data-title="Contextual examples"><code># Allow fly only in the lobby server
/sp group vip permission set essentials.fly true server=lobby

# Grant builder rank only in the creative world on the build server
/sp user Steve parent add builder server=build world=creative_plots

# Show a different prefix in the PvP arena
/sp group vip meta setprefix 50 "&amp;c[Gladiator] " server=pvp</code></pre>

      <h2>Built-In Context Keys</h2>
      <table>
        <thead>
          <tr><th>Key</th><th>Provided By</th><th>Description</th></tr>
        </thead>
        <tbody>
          <tr><td><code>server</code></td><td>Gate, Velocity, Paper/Folia, Fabric/Quilt, NeoForge, Pumpkin</td><td>Backend server name (from proxy connection or backend <code>server-name</code> config)</td></tr>
          <tr><td><code>world</code></td><td>Paper/Folia, Fabric/Quilt, NeoForge, Pumpkin</td><td>Current world/level name (e.g. <code>world</code>, <code>world_nether</code>)</td></tr>
          <tr><td><code>dimension-type</code></td><td>NeoForge</td><td>Active dimension type identifier</td></tr>
          <tr><td><code>gamemode</code></td><td>NeoForge</td><td>Player's current game mode (<code>survival</code>, <code>creative</code>, etc.)</td></tr>
          <tr><td>Custom keys</td><td><code>[chat.contexts]</code> (Pumpkin), HTTP API / <code>StonyPermsAPI</code></td><td>Any custom lowercase key matching <code>[a-z0-9_-]{1,32}</code></td></tr>
        </tbody>
      </table>

      <h2>Context Limits (Shared Spec)</h2>
      <p>Across the HTTP API and all adapters, a context set allows up to <strong>16 entries</strong>, keys of <strong>1–32 characters</strong> (lowercased <code>a-z</code>, <code>0-9</code>, <code>_</code>, <code>-</code>), and values up to <strong>128 bytes</strong>.</p>
    `
  },
  {
    category: "CORE CONCEPTS",
    slug: "prefixes-suffixes-meta",
    title: "Prefixes, Suffixes & Meta",
    heading: "Prefixes, Suffixes & Metadata",
    lead: "Prioritized chat/tab affixes with optional stacking, legacy & hex colors, nicknames, and custom key-value metadata.",
    badges: ["Priority Ordering", "Affix Stacking", "Hex & Legacy Colors"],
    keywords: "prefix suffix meta metadata stacking spacer color hex nickname vault placeholderapi",
    html: `
      <h2>Priority Selection vs. Stacking</h2>
      <ul>
        <li><strong>Single highest priority (default):</strong> StonyPerms picks the active prefix/suffix with the highest numeric priority (user entries beat group entries at the same priority, and more specific contexts win ties).</li>
        <li><strong>Stacking enabled:</strong> When <code>prefix_stacking = true</code> (or <code>stack.prefix.enabled</code> in Java / <code>stack.prefix_enabled</code> in Pumpkin), StonyPerms concatenates all active prefixes in descending priority order using your configured <code>start</code>, <code>middle</code>, and <code>end</code> spacers, with optional deduplication.</li>
      </ul>

      <h2><code>setprefix</code> vs. <code>addprefix</code></h2>
      <ul>
        <li><code>setprefix &lt;priority&gt; "&lt;value&gt;" [ctx...]</code> replaces any existing prefix on that entity in the exact same context set.</li>
        <li><code>addprefix &lt;priority&gt; "&lt;value&gt;" [ctx...]</code> keeps existing prefixes — ideal when using affix stacking (for example, a staff tag at priority 100 plus a donor badge at priority 50).</li>
      </ul>

      <pre data-lang="commands" data-title="Prefixes, hex colors, and nicknames"><code># Legacy color codes (&amp;a, &amp;l, etc.)
/sp group admin meta setprefix 100 "&amp;c&amp;l[Admin] &amp;r"

# RGB Hex color codes (&amp;#RRGGBB)
/sp group donor meta addprefix 50 "&amp;#FF55AA★ "

# Synced network nickname (used by Paper/Fabric/NeoForge chat &amp; tablist)
/sp user Steve meta set nickname "&amp;eStevie"</code></pre>

      <h2>Custom Metadata</h2>
      <p>Store arbitrary per-user or per-group values (home limits, chat colors, tags, cooldowns) and read them via Vault, PlaceholderAPI (<code>%stonyperms_meta_&lt;key&gt;%</code>), <code>fabric-permissions-api</code> Options, HTTP API, or IPC:</p>
      <pre data-lang="commands" data-title="Metadata examples"><code>/sp group default meta set max-homes 3
/sp group vip meta set max-homes 10
/sp user Steve meta set chat-color "&amp;b"</code></pre>
    `
  },
  {
    category: "CORE CONCEPTS",
    slug: "tracks",
    title: "Tracks & Temp Modifiers",
    heading: "Promotion Tracks & Temporary Modifiers",
    lead: "Automate rank progression, control how primary groups are chosen, and handle expiring permissions/ranks cleanly with accumulate, replace, or deny.",
    badges: ["Atomic Promote/Demote", "accumulate | replace | deny"],
    keywords: "tracks promote demote primary group calculation duration temp accumulate replace deny expiry",
    html: `
      <h2>Primary Group Calculation</h2>
      <p>Configure <code>primary_group_calculation</code> (<code>primary-group-calculation</code> on Paper) to choose how a player's primary group is resolved:</p>
      <table>
        <thead>
          <tr><th>Strategy</th><th>Behavior</th></tr>
        </thead>
        <tbody>
          <tr><td><code>stored</code> <em>(default)</em></td><td>Uses the user's explicitly stored <code>primaryGroup</code> (updated by <code>parent set</code>, <code>switchprimarygroup</code>, and <code>promote</code>/<code>demote</code>).</td></tr>
          <tr><td><code>parents-by-weight</code></td><td>Automatically picks the user's highest-weight <em>direct</em> active parent group.</td></tr>
          <tr><td><code>all-parents-by-weight</code></td><td>Automatically picks the highest-weight group across the user's entire active inheritance graph.</td></tr>
        </tbody>
      </table>

      <h2>Duration Syntax &amp; Collision Modifiers</h2>
      <p>Temporary verbs (<code>settemp</code>, <code>addtemp</code>, <code>settempprefix</code>, etc.) accept compound durations like <code>30d</code>, <code>12h30m</code>, <code>2w</code>, <code>1y</code>, or <code>permanent</code>, plus an optional collision modifier when a temporary entry already exists:</p>
      <table>
        <thead>
          <tr><th>Modifier</th><th>Behavior When a Temporary Entry Already Exists</th></tr>
        </thead>
        <tbody>
          <tr><td><code>accumulate</code></td><td>Adds the new duration onto the remaining time (ideal for web-store donor rank renewals!).</td></tr>
          <tr><td><code>replace</code></td><td>Overwrites the expiry timestamp with <code>now + duration</code>.</td></tr>
          <tr><td><code>deny</code></td><td>Refuses the write if a temporary entry already exists.</td></tr>
        </tbody>
      </table>
      <pre data-lang="commands" data-title="Temporary rank stacking"><code># First purchase: grants 30 days of VIP
/sp user Steve parent addtemp vip 30d accumulate
# Second purchase a week later: extends expiry to ~53 days remaining
/sp user Steve parent addtemp vip 30d accumulate</code></pre>
    `
  },

  /* ==================== WEB SUITE ==================== */
  {
    category: "WEB SUITE",
    slug: "web-editor",
    title: "Web Permissions Editor",
    heading: "Web Permissions Editor",
    lead: "Visual browser editor for groups, users, tracks, weights, prefixes, contexts, and expiries — with Live Save, zero-knowledge E2E-encrypted ephemeral pastes (SP1E), or portable offline codes.",
    badges: ["Live Save (Ctrl+S)", "SP1E E2E Encrypted (#p=)", "Portable sp1_ / sp2_ Codes"],
    keywords: "web editor stonypermsweb live save applyedits sp1 sp2 p1 sp1e e2e encrypted paste relay fragment aes-256-gcm web_paste_url portable code",
    html: `
      <h2>Launching the Editor</h2>
      <pre data-lang="commands" data-title="Open editor sessions"><code>/sp editor                     # Full editor (groups, tracks &amp; users)
/sp user Steve editor          # Jump directly to Steve
/sp group vip editor           # Jump directly to the vip group
/sp track staff editor         # Jump directly to the staff track
/stonyperms editor             # Launch from Paper, Fabric, NeoForge, or Pumpkin (bridge)</code></pre>
      <p>For in-game players, long URLs (including E2E paste and portable links) render as compact clickable <strong><code>[Open Web Editor]</code> <code>[Copy URL]</code></strong> chat buttons so links never flood chat. Console senders receive the full raw URL.</p>

      <h2>Three Save Workflows</h2>
      <div class="wiki-tabs" data-tab-group="save-mode" data-default-tab="live">
        <div class="wiki-tab-bar" role="tablist">
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="live">Live Save (HTTP API Enabled)</button>
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="paste">E2E Encrypted Paste (SP1E Default)</button>
          <button type="button" class="wiki-tab-btn" role="tab" data-tab="portable">Offline Portable Code (sp1_ / sp2_)</button>
        </div>
        <div class="wiki-tab-panel" data-tab="live">
          <p>When Gate or Velocity's HTTP API is enabled, clicking <strong>Save</strong> (or pressing <kbd>Ctrl</kbd>+<kbd>S</kbd>) posts your diff directly to <code>POST /v1/editor/sessions/{token}/save</code>, commits atomically, logs an audit entry, and pushes an SSE event to every connected backend immediately.</p>
          <p>Behind an HTTPS reverse proxy? Set <code>[http_api] editor_public_url</code> (Gate / Velocity) so the clicked chat link opens your public domain.</p>
        </div>
        <div class="wiki-tab-panel" data-tab="paste">
          <p>When <code>[http_api] enabled = false</code> (or on standalone Paper/Fabric/NeoForge/Pumpkin servers), StonyPerms defaults to the <strong>SP1E zero-knowledge E2E-encrypted ephemeral paste protocol</strong>:</p>
          <ul>
            <li><strong>AES-256-GCM + AAD:</strong> Payloads are gzip-compressed and encrypted with a fresh 256-bit key and authenticated header (<code>SP1E</code> magic, version, and purpose byte as AAD) before upload.</li>
            <li><strong>Zero-Knowledge Key Handling:</strong> Browser links look like <code>/editor#p=&lt;id&gt;.&lt;key&gt;</code> — the decryption key stays strictly inside the URL <code>#fragment</code> and is <strong>never sent</strong> to the web host or paste relay.</li>
            <li><strong>Short Apply Command:</strong> Clicking <strong>Save</strong> encrypts your edits locally in the browser, uploads ciphertext only, and gives you a short command (well under Minecraft's 256-character chat limit):</li>
          </ul>
          <pre data-lang="commands" data-title="Apply E2E-encrypted edit code"><code>/sp applyedits p1_&lt;id&gt;.&lt;key&gt;</code></pre>
          <p>Pastes auto-expire after <strong>1 hour</strong>, and <code>0x02</code> apply pastes are deleted immediately once applied in-game. If the relay is unreachable, StonyPerms automatically falls back to inline <code>#data=sp1_...</code> URLs and offline <code>sp1_</code>/<code>sp2_</code> codes.</p>
          <p>To self-host a relay (Cloudflare Worker + R2/KV or the standalone Go <code>stonyperms-relay</code> binary), set <code>[standalone] web_paste_url = "https://paste.example.com"</code>. To disable external paste requests completely and always use inline <code>#data=sp1_...</code> URLs, set <code>web_paste_url = ""</code> (or <code>"disabled"</code> / <code>"none"</code> / <code>"off"</code>).</p>
        </div>
        <div class="wiki-tab-panel" data-tab="portable">
          <p>With <code>web_paste_url = ""</code> (or when the paste relay cannot be reached), <code>/sp editor</code> encodes a compressed snapshot URL pointing to <code>stonyperms.192015145.xyz/#data=sp1_...</code>. When you click <strong>Save</strong>, StonyPermsWeb generates a compact delta code (<code>sp2_...</code>) or full snapshot (<code>sp1_...</code>) you paste right back into chat or console:</p>
          <pre data-lang="commands" data-title="Apply portable edit code"><code>/sp applyedits sp2_...</code></pre>
          <p>Note: <code>sp2_</code> codes are delta-only — apply them in-game and do not try to open them standalone without the original base snapshot. For codes over 256 characters, download the <code>.spedit</code> file into <code>imports/</code> and run <code>/sp applyedits file &lt;name&gt;</code>.</p>
        </div>
      </div>

      <div class="wiki-callout note">
        <div class="wiki-callout-title">Security &amp; Privacy</div>
        <p>With SP1E enabled, neither <code>stonyperms.192015145.xyz</code> nor the paste relay can read or modify your permissions data. Links expire automatically after 1 hour; if you see an expired (<code>404</code>) or decryption error banner, simply run <code>/sp editor</code> again in-game to generate a fresh link.</p>
      </div>

      <h2>Key Editor Features</h2>
      <ul>
        <li><strong>Inherited Node Inspector:</strong> Toggle inherited permissions on any user or group to see where every grant comes from and override with one click.</li>
        <li><strong>Live Prefix Preview:</strong> Renders Minecraft legacy (<code>&amp;</code>) and RGB hex (<code>&amp;#RRGGBB</code>) chat previews as you type.</li>
        <li><strong>Backend Autocomplete:</strong> Suggestions automatically include permissions reported by Paper/Folia, Fabric/Quilt, NeoForge, and Pumpkin backends.</li>
      </ul>
    `
  },
  {
    category: "WEB SUITE",
    slug: "verbose",
    title: "Verbose Viewer",
    heading: "Verbose Recording & Viewer",
    lead: "Capture real-time permission checks without spamming chat and inspect exact resolution traces, contexts, and sources in your browser.",
    badges: ["2000-Entry Ring Buffer", "Filterable Web UI"],
    keywords: "verbose record paste viewer debug trace check",
    html: `
      <h2>Recording a Session</h2>
      <pre data-lang="commands" data-title="Silent verbose workflow"><code># Start recording silently (optional player or permission substring filter)
/sp verbose record [target] [filter]

# Have the player try the command or action you're debugging...

# Upload the recording and get a clickable Verbose Viewer link
/sp verbose paste</code></pre>
      <p>For quick live console debugging, you can also stream checks straight to chat with <code>/sp verbose on [filter]</code> and turn it off with <code>/sp verbose off</code>.</p>
      <p>When <code>[http_api] enabled = false</code>, verbose recordings are encrypted client-side with <strong>SP1E</strong> (AES-256-GCM, key strictly in the URL <code>#fragment</code>) and shared via compact <code>[Open Verbose Viewer] [Copy URL]</code> chat buttons, falling back automatically to inline <code>#data=sp1_...</code> links if the relay is disabled or unreachable.</p>

      <h2>What the Viewer Shows</h2>
      <ul>
        <li>Color-coded tri-state badges for <strong><code>TRUE</code></strong>, <strong><code>FALSE</code></strong>, and <strong><code>UNDEFINED</code></strong> results.</li>
        <li><strong>Caller Origin &amp; Stack Trace Attribution:</strong> Identifies which plugin, mod, or subsystem triggered the check (e.g. <code>EssentialsX</code>, <code>gate</code>, <code>minecraft</code>) and expands to show the trimmed call stack (<code>Class.method(File.java:line)</code>) with zero overhead when verbose recording is off.</li>
        <li>The exact winning rule/source (e.g. <code>user:direct</code>, <code>group:vip</code>, or <code>none</code>) and active context map.</li>
        <li>Instant filters by subject, permission, origin, or result state — plus one-click JSON export for bug reports.</li>
      </ul>
    `
  },
  {
    category: "WEB SUITE",
    slug: "tree",
    title: "Permission Tree",
    heading: "Permission Tree Viewer",
    lead: "Browse every permission node registered across Gate, Velocity, and connected Paper, Fabric, NeoForge, and Pumpkin servers as an interactive tree.",
    badges: ["Auto-Discovered Catalogs", "One-Click Editor Fill"],
    keywords: "tree viewer permissions catalog discover autocomplete",
    html: `
      <h2>Launching the Tree Viewer</h2>
      <pre data-lang="commands" data-title="Open permission tree"><code>/sp tree                      # Show all known permission nodes
/sp tree essentials           # Filter root to essentials.*
/sp tree . Alex               # Color-code every node for player Alex (true/false/undefined)
/sp tree essentials Alex      # Color-coded essentials.* tree for Alex
/stonyperms tree . Alex       # Launch from a backend server with Alex's live contexts</code></pre>

      <h2>How Nodes Are Discovered</h2>
      <p>StonyPerms combines nodes from three sources automatically:</p>
      <ul>
        <li>Built-in proxy commands and stored permissions in your groups/users.</li>
        <li>Live backend catalogs uploaded via <code>POST /v1/backends/catalog</code> (Bukkit <code>PluginManager#getPermissions()</code> on Paper/Folia, NeoForge <code>PermissionNode</code> registries, Fabric/Pumpkin declarations).</li>
      </ul>
      <p>When a player is specified, every node is evaluated against that player's active contexts and color-coded green (<code>true</code>), red (<code>false</code>), or dim (<code>undefined</code>) with branch rollup counts and result filters. You can expand/collapse branches, copy a node or wildcard (<code>branch.*</code>), or click <strong>Use</strong> to pre-fill it directly inside the Web Editor.</p>
      <p>Without an active HTTP API, <code>/sp tree</code> uses the same <strong>SP1E</strong> zero-knowledge E2E-encrypted ephemeral paste flow (<code>#p=&lt;id&gt;.&lt;key&gt;</code>) with automatic fallback to inline <code>#data=sp1_...</code> links.</p>
    `
  },

  /* ==================== PLATFORMS & DEVELOPERS ==================== */
  {
    category: "PLATFORMS & DEVELOPERS",
    slug: "platforms-java",
    title: "Java Suite (Velocity, Paper, Fabric, NeoForge)",
    heading: "StonyPerms Java Platform Guides",
    lead: "Platform-specific behavior, Folia region thread-safety, Vault & PlaceholderAPI placeholders, Quilt compatibility, NeoForge permission types, and Java developer APIs.",
    badges: ["Java 25", "MC 26.4.1", "Velocity 4.4.x"],
    keywords: "java velocity paper folia fabric quilt neoforge vault placeholderapi papi api events",
    html: `
      <h2>Paper &amp; Folia</h2>
      <p>One jar (<code>stonyperms-java-paper-&lt;version&gt;.jar</code>) supports both Paper and Folia (<code>api-version: '26.1'</code>, <code>folia-supported: true</code>). On Folia, StonyPerms automatically uses region-safe schedulers:</p>
      <ul>
        <li><strong><code>EntityScheduler</code>:</strong> Per-player <code>PermissionAttachment</code> updates, chat/tablist refreshes, and clickable chat links.</li>
        <li><strong><code>GlobalRegionScheduler</code>:</strong> Global/world-level periodic ticks.</li>
        <li><strong><code>AsyncScheduler</code>:</strong> Bridge HTTP fetches, SSE reconnect loops, and HikariCP SQL queries.</li>
      </ul>

      <h3>Vault &amp; PlaceholderAPI</h3>
      <p>Both are zero-shade soft dependencies — drop them into <code>plugins/</code> and StonyPerms registers automatically:</p>
      <table>
        <thead>
          <tr><th>Placeholder</th><th>Returns</th></tr>
        </thead>
        <tbody>
          <tr><td><code>%stonyperms_primary_group%</code> / <code>_name%</code></td><td>Resolved primary group key</td></tr>
          <tr><td><code>%stonyperms_primary_group_display%</code></td><td>Primary group display name</td></tr>
          <tr><td><code>%stonyperms_prefix%</code> / <code>_suffix%</code></td><td>Effective prefix or suffix</td></tr>
          <tr><td><code>%stonyperms_groups%</code> / <code>_inherited_groups%</code></td><td>Comma-separated inherited group keys</td></tr>
          <tr><td><code>%stonyperms_highest_group_by_weight%</code></td><td>Highest-weighted active group key</td></tr>
          <tr><td><code>%stonyperms_weight%</code></td><td>Effective highest group weight</td></tr>
          <tr><td><code>%stonyperms_meta_&lt;key&gt;%</code></td><td>Resolved metadata string for <code>&lt;key&gt;</code></td></tr>
          <tr><td><code>%stonyperms_in_group_&lt;group&gt;%</code></td><td><code>true</code> / <code>false</code> membership check</td></tr>
          <tr><td><code>%stonyperms_has_permission_&lt;node&gt;%</code></td><td>Boolean permission check</td></tr>
          <tr><td><code>%stonyperms_check_permission_&lt;node&gt;%</code></td><td>Tri-state result (<code>true</code> / <code>false</code> / <code>undefined</code>)</td></tr>
          <tr><td><code>%stonyperms_expiry_time_&lt;perm&gt;%</code></td><td>Remaining duration for temporary node</td></tr>
          <tr><td><code>%stonyperms_context_&lt;key&gt;%</code></td><td>Active context value on this backend</td></tr>
        </tbody>
      </table>

      <h2>Fabric &amp; Quilt</h2>
      <ul>
        <li>Bundles <code>fabric-permissions-api</code> <code>0.7.2</code> via Jar-in-Jar — only <strong>Fabric API</strong> is needed alongside StonyPerms.</li>
        <li>Answers online, offline, and Fabric Permission API v1 checks (with <code>/</code> and <code>_</code> → <code>.</code> normalization plus typed <code>Codec</code> metadata decoding) and serves prefixes/suffixes/meta via <code>Options</code>.</li>
        <li>Automatically resends the Brigadier command tree to players whenever snapshots update so newly granted commands appear in tab-complete immediately.</li>
        <li>Runs natively on <strong>Quilt Loader</strong> using the exact same jar + standard <strong>Fabric API</strong> (requires <code>fabricloader &gt;=0.18.4</code>; never install discontinued QFAPI/QSL).</li>
      </ul>

      <h2>NeoForge</h2>
      <ul>
        <li>Registers <code>stonyperms:handler</code> via <code>PermissionGatherEvent.Handler</code> and auto-activates over <code>neoforge:default_handler</code> (preserving any explicit third-party handler in <code>config/neoforge-synced.toml</code>).</li>
        <li>Supports <code>BOOLEAN</code>, <code>STRING</code>, <code>INTEGER</code>, and <code>COMPONENT</code> <code>PermissionNode</code> types, offline UUID lookups, dynamic contexts (<code>world</code>, <code>dimension-type</code>, <code>gamemode</code>), and automatic Brigadier tree resend.</li>
      </ul>

      <h2>Java Developer API</h2>
      <ul>
        <li><strong>Paper / Folia:</strong> Resolve <code>StonyPermsAPI</code> via Bukkit's <code>ServicesManager</code> and listen to <code>StonyPermsUserUpdateEvent</code>.</li>
        <li><strong>Fabric / Quilt:</strong> Call <code>StonyPermsFabricMod.api()</code> and subscribe to <code>StonyPermsEvents.USER_UPDATED</code> / <code>CHANGE_RECEIVED</code>.</li>
        <li><strong>NeoForge:</strong> Call <code>StonyPermsNeoForgeMod.api()</code> and subscribe to <code>NeoForgeEvents</code> on <code>NeoForge.EVENT_BUS</code>.</li>
      </ul>
    `
  },
  {
    category: "PLATFORMS & DEVELOPERS",
    slug: "platforms-pumpkin",
    title: "PumpkinMC (WASM)",
    heading: "StonyPerms Pumpkin (PumpkinMC)",
    lead: "Native Rust wasm32-wasip3 plugin for PumpkinMC 0.3.1+ — standalone JSON or SQLite, bridge mode to Gate/Velocity, chat formatting, and allowlisted inter-plugin IPC.",
    badges: ["Rust WASM", "Pumpkin 0.3.1+", "JSON & SQLite", "IPC v1"],
    keywords: "pumpkin pumpkinmc wasm wasi sqlite ipc allowed_plugins sse_poll_seconds stonyperms-pumpkin",
    html: `
      <h2>Capabilities &amp; Artifacts</h2>
      <p>The component requests only three minimal host capabilities: <code>http.outbound</code>, <code>fs.read.data</code>, and <code>fs.write.data</code>. Pre-approve them in <code>pumpkin.toml</code>:</p>
      <pre data-lang="toml" data-title="pumpkin.toml"><code>[plugins.overrides."stonyperms-pumpkin"]
allowed_permissions = ["http.outbound", "fs.read.data", "fs.write.data"]</code></pre>
      <table>
        <thead>
          <tr><th>Artifact</th><th>Use When</th></tr>
        </thead>
        <tbody>
          <tr><td><code>stonyperms-pumpkin-&lt;version&gt;.wasm</code></td><td>Default pure-Rust build: standalone <code>json</code> storage or <code>bridge</code> mode</td></tr>
          <tr><td><code>stonyperms-pumpkin-&lt;version&gt;-sqlite.wasm</code></td><td>Versioned SQLite build (<code>--features sqlite</code> + wasi-sdk 35+) adding Gate-compatible <code>sqlite</code> storage</td></tr>
        </tbody>
      </table>

      <h2>Commands &amp; Admin Access</h2>
      <p>Pumpkin registers <strong><code>/stonyperms</code> and <code>/sp</code></strong> in both <code>standalone</code> and <code>bridge</code> modes (proxies use <code>/spg</code> on Gate and <code>/spv</code> on Velocity, so <code>/sp</code> always reaches Pumpkin cleanly). Operators at permission level 3–4 pass admin and write gates automatically; non-operators use <code>stonyperms-pumpkin:admin</code> and <code>stonyperms-pumpkin:write</code>.</p>
      <pre data-lang="commands" data-title="Pumpkin console commands"><code>/stonyperms status
/stonyperms health                    # Live hub /v1/health check (bridge mode)
/stonyperms check &lt;player&gt; &lt;node&gt;
/stonyperms group list
/stonyperms export backup.json.gz     # Interchangeable with Gate &amp; Java</code></pre>

      <h2>Bridge SSE Polling Note</h2>
      <p>Holding a long-lived <code>wasi:http</code> body open stalls Pumpkin's plugin dispatch, so <code>api.sse_enabled = true</code> uses a safe <strong>bounded read</strong> (max 250ms per <code>api.sse_poll_seconds</code>) that cuts change propagation from ~30s down to ~1–3s without blocking commands.</p>

      <h2>Inter-Plugin IPC API (<code>pumpkin:plugin/ipc@0.2.0</code>)</h2>
      <p>Other Pumpkin plugins can query StonyPerms over JSON IPC once explicitly listed in <code>[ipc] allowed_plugins</code> (empty by default refuses all callers):</p>
      <pre data-lang="toml" data-title="plugins/data/stonyperms-pumpkin/config.toml"><code>[ipc]
allowed_plugins = ["speedcontrol", "my-chat-plugin"]</code></pre>
      <pre data-lang="json" data-title="IPC request &amp; response"><code>// Request
{ "v": 1, "op": "check", "uuid": "069a79f4-44e9-4726-a5be-fca90e38aaf5", "permission": "build.use" }

// Response (supported ops: check, snapshot, primaryGroup, groups, inGroup, prefix, suffix, meta, allMeta, fetchSnapshot)
{ "v": 1, "ok": true, "result": { "value": "true", "source": "group:builder" }, "revision": 42 }</code></pre>
    `
  },
  {
    category: "PLATFORMS & DEVELOPERS",
    slug: "http-api",
    title: "HTTP API, SSE & Go SDK",
    heading: "HTTP API, Live SSE & Go SDK",
    lead: "Complete contract for the Gate & Velocity /v1/* HTTP API, dual-tier bearer authentication, idempotent store mutations, SSE invalidation frames, and the Go plugin SDK.",
    badges: ["Schema v1", "Dual-Tier Auth", "Idempotency-Key", "SSE"],
    keywords: "http api rest v1 endpoints sse events idempotency actor bearer token curl go sdk",
    html: `
      <h2>Authentication &amp; Rate Limits</h2>
      <ul>
        <li><strong>Read Tier (<span class="http-badge tier-read">READ</span>):</strong> <code>Authorization: Bearer &lt;read-token&gt;</code> — 60 req/s (burst 120) per IP.</li>
        <li><strong>Write Tier (<span class="http-badge tier-write">WRITE</span>):</strong> Requires <code>[http_api] write_enabled = true</code> and a <strong>distinct</strong> write token — 15 req/s (burst 30) per IP. Sending a read token returns <code>403 insufficient_scope</code>.</li>
        <li><strong>Audit &amp; Idempotency Headers:</strong> Pass <code>X-StonyPerms-Actor: store:tebex</code> for audit attribution and <code>Idempotency-Key: order-12345</code> on writes for safe retries (payload mismatch returns <code>409 idempotency_conflict</code>).</li>
      </ul>

      <h2>Endpoints (<code>/v1/*</code>)</h2>
      <table>
        <thead>
          <tr><th>Method</th><th>Path</th><th>Tier</th><th>Purpose</th></tr>
        </thead>
        <tbody>
          <tr><td><span class="http-badge http-get">GET</span></td><td><code>/v1/health</code></td><td><span class="http-badge tier-read">READ</span></td><td>Status, <code>schemaVersion</code>, <code>revision</code>, <code>writeEnabled</code>, <code>sseEnabled</code></td></tr>
          <tr><td><span class="http-badge http-get">GET</span></td><td><code>/v1/players/{uuid}</code></td><td><span class="http-badge tier-read">READ</span></td><td>Evaluated player snapshot (supports <code>?ctx.&lt;k&gt;=&lt;v&gt;</code> and <code>If-None-Match</code> / <code>304</code>)</td></tr>
          <tr><td><span class="http-badge http-post">POST</span></td><td><code>/v1/players/batch</code></td><td><span class="http-badge tier-read">READ</span></td><td>Fetch evaluated snapshots for up to 100 UUIDs in one request</td></tr>
          <tr><td><span class="http-badge http-post">POST</span></td><td><code>/v1/check</code></td><td><span class="http-badge tier-read">READ</span></td><td>Authoritative single permission check with resolution source</td></tr>
          <tr><td><span class="http-badge http-get">GET</span></td><td><code>/v1/events</code></td><td><span class="http-badge tier-read">READ</span></td><td>Live SSE invalidation stream (<code>user_updated</code>, <code>group_updated</code>, <code>track_updated</code>, <code>reload</code>, 25s keepalives)</td></tr>
          <tr><td><span class="http-badge http-get">GET</span></td><td><code>/v1/users</code> / <code>/v1/users/by-name/{name}</code></td><td><span class="http-badge tier-read">READ</span></td><td>List users or look up a user record by username</td></tr>
          <tr><td><span class="http-badge http-get">GET</span></td><td><code>/v1/groups</code> / <code>/v1/tracks</code> / <code>/v1/search</code></td><td><span class="http-badge tier-read">READ</span></td><td>Inspect groups, tracks, or search nodes/parents</td></tr>
          <tr><td><span class="http-badge http-post">POST</span></td><td><code>/v1/backends/catalog</code></td><td><span class="http-badge tier-read">READ</span></td><td>Register backend permission nodes and context keys for autocomplete &amp; Tree Viewer</td></tr>
          <tr><td><span class="http-badge http-get">GET</span></td><td><code>/v1/logs</code></td><td><span class="http-badge tier-write">WRITE</span></td><td>Query immutable audit log entries (write tier required!)</td></tr>
          <tr><td><span class="http-badge http-post">POST</span></td><td><code>/v1/users/{id}/parents</code> &amp; <code>/permissions</code> &amp; <code>/meta</code></td><td><span class="http-badge tier-write">WRITE</span></td><td>Mutate user parents, permissions, prefixes/suffixes, and metadata (supports expiry &amp; modifiers)</td></tr>
          <tr><td><span class="http-badge http-post">POST</span></td><td><code>/v1/users/{id}/batch</code></td><td><span class="http-badge tier-write">WRITE</span></td><td>Atomic multi-operation transaction (up to 32 ops) for web stores</td></tr>
          <tr><td><span class="http-badge http-post">POST</span></td><td><code>/v1/users/{id}/promote</code> &amp; <code>/demote</code></td><td><span class="http-badge tier-write">WRITE</span></td><td>Atomic track promotion/demotion</td></tr>
          <tr><td><span class="http-badge http-post">POST</span></td><td><code>/v1/groups</code> · <code>/v1/tracks</code> · <code>/v1/bulkupdate</code></td><td><span class="http-badge tier-write">WRITE</span></td><td>Group/track CRUD and dry-run/confirmed bulk updates</td></tr>
          <tr><td><span class="http-badge http-post">POST</span></td><td><code>/v1/editor/sessions</code> · <code>/verbose/sessions</code> · <code>/tree/sessions</code></td><td><span class="http-badge tier-write">WRITE</span></td><td>Create ephemeral StonyPermsWeb browser sessions</td></tr>
          <tr><td><span class="http-badge http-get">GET</span></td><td><code>/v1/editor/sessions/{token}</code> (+ <code>POST .../save</code>)</td><td><span class="http-badge tier-pub">SESSION</span></td><td>Ephemeral token + CORS-scoped Web UI session load/save</td></tr>
        </tbody>
      </table>

      <h2>Web Store Example (<code>curl</code>)</h2>
      <pre data-lang="bash" data-title="Grant 30d VIP idempotently"><code>curl -X POST http://127.0.0.1:8737/v1/users/550e8400-e29b-41d4-a716-446655440000/parents \
  -H "Authorization: Bearer $STONYPERMS_API_WRITE_TOKEN" \
  -H "X-StonyPerms-Actor: store:checkout" \
  -H "Idempotency-Key: order-90210" \
  -H "Content-Type: application/json" \
  -d '{"group":"vip","durationSeconds":2592000,"mode":"accumulate"}'</code></pre>

      <h2>Go Plugin API (Minekube Gate)</h2>
      <pre data-lang="go" data-title="Query permissions from another Gate plugin"><code>if mgr := stonyperms.GetManager(); mgr != nil {
    user := mgr.GetUser(player.ID())
    if mgr.HasPermission(user, "myplugin.vip", map[string]string{"server": "lobby"}) {
        // Allowed
    }
    prefix := mgr.GetPrefix(user, nil)
}</code></pre>
    `
  }
];
