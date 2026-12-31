<div align="center">

<h1>
  <img src="docs/assets/golem-gem.svg" alt="StonyPerms golem gem" width="160" height="160" /><br />
  StonyPerms Gate
</h1>

**Contextual permissions engine, multi-backend storage (`JSON`, `SQLite`, `MariaDB/MySQL`, `PostgreSQL`), StonyPermsWeb suite, and scoped HTTP + SSE platform for Minekube Gate — syncing live with Paper / Folia, Fabric / Quilt, NeoForge, Velocity, and PumpkinMC backends.**

<p>
  <a href="https://github.com/andreisugu/stonyperms-gate/actions/workflows/ci.yml"><img src="https://github.com/andreisugu/stonyperms-gate/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  <a href="https://github.com/andreisugu/stonyperms-gate/releases"><img src="https://img.shields.io/github/v/release/andreisugu/stonyperms-gate?style=flat-square&label=Release" alt="Latest Release" /></a>
  <a href="https://pkg.go.dev/github.com/andreisugu/stonyperms-gate"><img src="https://pkg.go.dev/badge/github.com/andreisugu/stonyperms-gate.svg" alt="Go Reference" /></a>
  <img src="https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.26" />
  <a href="https://stonyperms.192015145.xyz/"><img src="https://img.shields.io/badge/StonyPermsWeb-Live_Demo-94df03?style=flat-square&logoColor=181a1f" alt="StonyPermsWeb" /></a>
  <a href="https://github.com/minekube/gate"><img src="https://img.shields.io/badge/Platform-Minekube_Gate-7c3aed?style=flat-square" alt="Minekube Gate" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-Apache_2.0-blue.svg?style=flat-square" alt="Apache 2.0" /></a>
  <a href="https://discord.gg/hMpK3QpXKn"><img src="https://img.shields.io/badge/Discord-Join_the_Suite-5865F2?style=flat-square&logo=discord&logoColor=white" alt="Discord" /></a>
</p>

<p>
  <a href="#-quick-start">Quick Start</a> •
  <a href="#-stonyperms-family">Family</a> •
  <a href="#-key-features">Features</a> •
  <a href="#-installation">Installation</a> •
  <a href="#-storage-backends--migration">Storage Backends</a> •
  <a href="#-stonypermsweb-suite">StonyPermsWeb</a> •
  <a href="#-http-api-v02--live-sse">HTTP API v0.2</a> •
  <a href="#-configuration">Configuration</a> •
  <a href="#-commands">Commands</a> •
  <a href="#-go-plugin-api">Go API</a> •
  <a href="#-minekube-gate-extensions-suite">Gate Suite</a>
</p>

<a href="https://stonyperms.192015145.xyz/editor?demo=1">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/stonyperms-web-editor-light.png" />
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/stonyperms-web-editor.png" />
    <img src="docs/assets/stonyperms-web-editor.png" alt="StonyPermsWeb Permissions Editor — click to try the interactive demo" width="880" />
  </picture>
</a>
<br />
<sub><em>Built-in <strong>StonyPermsWeb</strong> Editor with one-click Live Save — <a href="https://stonyperms.192015145.xyz/editor?demo=1">launch interactive demo</a></em></sub>

</div>

---

## 🚀 Quick Start

Get StonyPerms running on **Minekube Gate** in 3 steps:

1. **Add the plugin to Gate**
   - **Using [`gate-plugin-builder`](https://github.com/andreisugu/gate-plugin-builder) or a Pelican/Pterodactyl egg:** add `github.com/andreisugu/stonyperms-gate` to your `plugins.txt` or `GATE_PLUGINS`.
   - **Building Gate in Go yourself:** run `go get github.com/andreisugu/stonyperms-gate` and append `stonyperms.Plugin` to `proxy.Plugins` (see [Installation](#-installation) below).
2. **Extra step — enable Gate's built-in command checks**
   In Gate's `config.yml`, set `requireBuiltinCommandPermissions: true`. Without this, Gate's built-in commands (`/server`, `/send`, `/glist`) skip permission checks.
3. **Start Gate & manage permissions**
   First boot creates `config/stonyperms.toml` using local JSON storage — ready to use right away. Run `/spg info` to verify, `/spg user <name> parent add admin` to grant a group, or `/spg editor` to open the browser editor.

### Connecting backend servers? (Paper, Folia, Fabric, Quilt, NeoForge, Pumpkin)

Do these two extra steps on Gate so backends can sync live over HTTP + SSE:

1. Create a read token file (at least 16 characters):
   ```bash
   openssl rand -hex 32 > config/stonyperms-api.token
   chmod 600 config/stonyperms-api.token
   ```
2. In `config/stonyperms.toml`, set `enabled = true` under `[http_api]` and restart Gate. Copy that token to each backend server and follow its Quick Start:
   - **Velocity, Paper / Folia, Fabric / Quilt, NeoForge:** [`stonyperms-java` Quick Start](https://github.com/andreisugu/stonyperms-java#-quick-start)
   - **PumpkinMC:** [`stonyperms-pumpkin` Quick Start](https://github.com/andreisugu/stonyperms-pumpkin#-quick-start)

---

## 🔄 Migrating from LuckPerms

Already running LuckPerms? Migrate your entire setup in two commands — groups, weights, prefixes/suffixes, parent inheritance, regex `r=` rules, multi-value contexts, temporary expiries, tracks, and users all convert automatically:

```text
# 1. On your existing LuckPerms server:
/lp export lp-migration

# 2. Copy lp-migration.json.gz into StonyPerms' exports/ folder and run:
/spg import luckperms lp-migration.json.gz --replace
```

Staff muscle memory carries over directly: `/spg` (`/stonypermsgate`) provides broad LuckPerms-style CLI compatibility for migration and common administration (leaving `/sp` and `/stonyperms` free for backend game servers) (`creategroup`, `deletegroup`, `listgroups`, `createtrack`, `listtracks`, `user`/`group`/`track`/`log`, `settemp`, `addtemp`, `promote`/`demote`, `clone`, `clear`, `bulkupdate`, `verbose`, `tree`).

> **Supported Versions Policy:** StonyPerms targets the modern unobfuscated Minecraft era: **Minecraft 26.4.1+ / Java 25+** on Paper/Folia, Fabric/Quilt, and NeoForge, with **Minekube Gate**, **Velocity 4.4+**, and **PumpkinMC 0.3.1+** following their own host versions (their Minecraft range comes from the proxy or server). Legacy Minecraft `1.8`–`1.21` backports are not supported today and are not a committed roadmap item; a low-priority Paper/Folia compatibility investigation is tracked internally. If you need older versions today, LuckPerms remains the right choice for that line.

---

## 💎 StonyPerms Family

StonyPerms is one unified permissions suite across proxies and Minecraft server platforms — sharing a single [`spec/`](spec/SPEC.md), interoperable `JSON` / `SQLite` / `MariaDB` / `PostgreSQL` storage, live HTTP + SSE sync, and the [**StonyPermsWeb**](https://stonyperms.192015145.xyz/) editor & wiki.

| Variant | Platforms | Role | Repository | Downloads & Listing |
| :--- | :--- | :--- | :--- | :--- |
| **StonyPerms Gate** *(this repo)* | Minekube Gate (`Go 1.26`) | Proxy Hub, Reference Engine, Canonical `spec/` & `web/` | **[`andreisugu/stonyperms-gate`](https://github.com/andreisugu/stonyperms-gate)** | [Releases](https://github.com/andreisugu/stonyperms-gate/releases/latest) · [StoreFront](docs/storefront/gate.md) |
| **StonyPerms Velocity** | Velocity `4.4.x` (`Java 25`) | Proxy Hub (HTTP/SSE + Web UI) or Bridge | [`andreisugu/stonyperms-java`](https://github.com/andreisugu/stonyperms-java) (`:velocity`) | [Latest](https://github.com/andreisugu/stonyperms-java/releases/latest) · [Nightly](https://github.com/andreisugu/stonyperms-java/releases/tag/nightly) · [StoreFront](https://github.com/andreisugu/stonyperms-java/blob/main/docs/storefront/velocity.md) |
| **StonyPerms Paper** | Paper & **Folia** `26.4.1` (`Java 25`) | Bridge or Standalone (`Vault` + `PlaceholderAPI`) | [`andreisugu/stonyperms-java`](https://github.com/andreisugu/stonyperms-java) (`:paper`) | [Latest](https://github.com/andreisugu/stonyperms-java/releases/latest) · [Nightly](https://github.com/andreisugu/stonyperms-java/releases/tag/nightly) · [StoreFront](https://github.com/andreisugu/stonyperms-java/blob/main/docs/storefront/paper.md) |
| **StonyPerms Fabric** | Fabric & **Quilt** `26.4.1` (`Java 25`) | Bridge or Standalone (`fabric-permissions-api`) | [`andreisugu/stonyperms-java`](https://github.com/andreisugu/stonyperms-java) (`:fabric`) | [Latest](https://github.com/andreisugu/stonyperms-java/releases/latest) · [Nightly](https://github.com/andreisugu/stonyperms-java/releases/tag/nightly) · [StoreFront](https://github.com/andreisugu/stonyperms-java/blob/main/docs/storefront/fabric.md) |
| **StonyPerms NeoForge** | NeoForge `26.4.1` (`Java 25`) | Bridge or Standalone (`stonyperms:handler`) | [`andreisugu/stonyperms-java`](https://github.com/andreisugu/stonyperms-java) (`:neoforge`) | [Latest](https://github.com/andreisugu/stonyperms-java/releases/latest) · [Nightly](https://github.com/andreisugu/stonyperms-java/releases/tag/nightly) · [StoreFront](https://github.com/andreisugu/stonyperms-java/blob/main/docs/storefront/neoforge.md) |
| **StonyPerms Pumpkin** | PumpkinMC `0.3.1` (`26.4.1` Java / `1.26.70` Bedrock, Rust WASM) | Bridge or Standalone (`JSON` / `SQLite`) | [`andreisugu/stonyperms-pumpkin`](https://github.com/andreisugu/stonyperms-pumpkin) | [Latest](https://github.com/andreisugu/stonyperms-pumpkin/releases/latest) · [Nightly](https://github.com/andreisugu/stonyperms-pumpkin/releases/tag/nightly) · [StoreFront](https://github.com/andreisugu/stonyperms-pumpkin/blob/main/docs/storefront/pumpkin.md) |
| **StonyPermsWeb** | Browser (Embedded + GitHub Pages) | Live Permissions Editor, Verbose & Tree Viewer, Wiki | [`stonyperms-gate/web`](web) | [Open Live App](https://stonyperms.192015145.xyz/) |

---

## ✨ Key Features

- **Full Admin CLI (`/spg`):** Complete `user`, `group`, `track`, `check`, `search`, `bulkupdate`, `export`/`import`, `networksync`, `verbose`, and `log` trees with Brigadier auto-completion.
- **Exact, Wildcard, Shorthand & Regex Evaluation:** Resolves exact nodes (`gate.command.server`), sub-wildcards (`gate.command.*`, `*`), explicit `false` denials, shorthand expansion (`{a,b}`, `(a|b)`, `{1-5}`), RE2 regular expressions (`r=...`), deterministic context-specificity tie-breaking, and circular inheritance protection.
- **Primary Group Calculation & Tracks:** Supports `stored`, `parents-by-weight`, and `all-parents-by-weight` primary group resolution alongside ordered promotion tracks (`promote`, `demote`, `settrack`, `cleartrack`), cascading group rename (`/spg group <group> rename <new>`), and atomic track rename (`/spg track <track> rename <new>`).
- **Dynamic Contexts, Temp Modifiers & Affix Stacking:** Per-server contexts (`server=lobby`) and expiring nodes/parents/meta/prefixes/suffixes with `accumulate`, `replace`, and `deny` collision modifiers, plus optional priority-ordered prefix/suffix stacking with custom spacers and deduplication.
- **Multi-Backend Storage (`json`, `sqlite`, `mariadb`/`mysql`, `postgresql`):** Crash-safe atomic flat-file JSON by default or pure-Go (`CGO_ENABLED=0`) SQL databases implementing the canonical schema v1 defined in [`spec/SPEC.md`](spec/SPEC.md) — interoperable with [`stonyperms-java`](https://github.com/andreisugu/stonyperms-java) standalone mode.
- **v0.2 Scoped HTTP API & Live SSE Stream:** Opt-in cross-server synchronization (`GET /v1/events` SSE invalidation, `ETag` snapshots, batch queries, idempotent audited writes, and multi-token rotation) for Paper / Folia, Fabric / Quilt, web stores, and stats pipelines.
- **Full Backend Family Support:** Backends connect via [`stonyperms-java`](https://github.com/andreisugu/stonyperms-java) — Paper / Folia (same jar with `api-version: '26.1'`, `folia-supported: true`, and region-safe `EntityScheduler` / `GlobalRegionScheduler` / `AsyncScheduler` execution), Fabric / Quilt (standard Fabric mod jar loaded natively by Quilt Loader with Fabric API + `fabric-permissions-api`), NeoForge (`PermissionAPI`), and Velocity — plus [`stonyperms-pumpkin`](https://github.com/andreisugu/stonyperms-pumpkin) for PumpkinMC.
- **Built-In StonyPermsWeb Suite ([`stonyperms.192015145.xyz`](https://stonyperms.192015145.xyz/)):** Embedded (`//go:embed`) & GitHub-Pages-hosted Web Permissions Editor (`/spg editor`), Verbose Viewer (`/spg verbose record` + `paste`), Permission Tree Viewer (`/spg tree`), built-in Wiki, and `Ctrl+K` quick search with one-click **Live Save**, **SP1E zero-knowledge E2E-encrypted ephemeral pastes** (`#p=<id>.<key>`, `p1_` apply codes), and portable `sp1_`/`sp2_` offline fallback.
- **Cross-Language Conformance Spec (`spec/`):** Shared evaluation fixtures, mutation vectors, SQL schema v1, and SHA-256 manifest verified in CI alongside [`stonyperms-java`](https://github.com/andreisugu/stonyperms-java) and [`stonyperms-pumpkin`](https://github.com/andreisugu/stonyperms-pumpkin).

---

## 📦 Installation

### Using `gate-plugin-builder` / Pelican Egg
Add to your `plugins.txt` or `GATE_PLUGINS`:
```text
github.com/andreisugu/stonyperms-gate
```

### In Go Code
```bash
go get github.com/andreisugu/stonyperms-gate@latest
```

```go
package main

import (
	"go.minekube.com/gate/cmd/gate"
	"go.minekube.com/gate/pkg/edition/java/proxy"

	stonyperms "github.com/andreisugu/stonyperms-gate"
)

func main() {
	proxy.Plugins = append(proxy.Plugins, stonyperms.Plugin)
	gate.Execute()
}
```

> Enable `requireBuiltinCommandPermissions: true` in Gate's `config.yml` so built-in proxy commands (`/server`, `/send`, `/glist`) obey StonyPerms nodes.

---

## 🗄️ Storage Backends & Migration

StonyPerms supports flat-file JSON alongside three pure-Go (`CGO_ENABLED=0` compatible) relational SQL drivers adhering to the canonical v1 schema in [`spec/SPEC.md`](spec/SPEC.md) §9:

| Backend (`storage_type`) | Driver | Notes |
| :--- | :--- | :--- |
| **`json`** *(default)* | Built-in atomic JSON | Stores `groups.json`, `tracks.json`, `logs.json`, and `users/<uuid>.json` under `storage_dir`. Zero external services needed. |
| **`sqlite`** / `sqlite3` | `modernc.org/sqlite` `v1.62.0` | Pure-Go embedded SQLite (`<storage_dir>/stonyperms.db` by default, or `[standalone.database].file`) with `WAL` journal mode and `foreign_keys=ON`. |
| **`mariadb`** / **`mysql`** | `go-sql-driver/mysql` `v1.10.2` | Pure-Go MariaDB / MySQL wire driver using InnoDB tables and `utf8mb4_bin` collation on `meta_key` columns to preserve exact metadata key casing. |
| **`postgresql`** / `postgres` | `jackc/pgx/v5` `v5.13.0` | Pure-Go PostgreSQL driver using `BIGSERIAL` log IDs, transactional upserts, and standard TLS/SSL modes (`disable`, `prefer`, `require`, `verify-ca`, `verify-full`, `skip-verify`). |

### Credential Resolution Order
Database passwords are resolved in priority order without committing secrets to TOML:
1. `STONYPERMS_DB_PASSWORD` environment variable
2. `database.password` inline string
3. `database.password_file` file path (trailing CR/LF trimmed)

### Migrating Between Backends
1. Export your current dataset (works from JSON or SQL): `/spg export backup.json` *(or `.json.gz`)*.
2. Update `storage_type` and `[standalone.database]` in `config/stonyperms.toml` and restart Gate.
3. Restore cleanly into the new backend: `/spg import backup.json confirm`.

---

## 🌐 StonyPermsWeb Suite

| Tool | Command | What It Does |
| :--- | :--- | :--- |
| **Web Permissions Editor** | `/spg editor [filter]`<br>`/spg user <user> editor`<br>`/spg group <group> editor`<br>`/spg track <track> editor` | Edit groups, tracks, users, weights, prefixes/suffixes, meta keys, expiry & contexts with autocomplete and **Live Save** (`POST /v1/editor/sessions/{token}/save`) or portable `/spg applyedits <code>`. |
| **Verbose Viewer** | `/spg verbose record [filter]`<br>`/spg verbose paste` | Silently capture evaluated checks in Gate (`2000` bounded ring) and inspect `true` / `false` / `undefined` results & resolution sources in the browser. |
| **Permission Tree** | `/spg tree [root]` | Browse registered Gate + stored + Paper / Folia, Fabric / Quilt, and NeoForge plugin permissions as an expandable tree. |
| **Built-In Wiki & Demo** | [Live StonyPermsWeb](https://stonyperms.192015145.xyz/) | Hosted on GitHub Pages with interactive **View Demo**, full command wiki, and `Ctrl+K` global search; embedded directly on Gate's HTTP server when `[http_api] enabled = true`. |

Set `[http_api].editor_public_url` in `config/stonyperms.toml` if Gate sits behind an HTTPS reverse proxy. When `[http_api].enabled = false`, `/spg editor`, `/spg tree`, and `/spg verbose paste` use **SP1E zero-knowledge E2E-encrypted ephemeral pastes** (AES-256-GCM with the 256-bit key strictly inside the URL `#fragment`, 1-hour TTL, deleted on apply, and short `/spg applyedits p1_<id>.<key>` codes). In-game players get compact `[Open Web Editor] [Copy URL]` chat buttons. If the relay is unreachable or disabled (`web_paste_url = ""`), StonyPerms automatically falls back to inline `#data=sp1_...` links and offline `sp1_`/`sp2_` codes. See [`relay/README.md`](relay/README.md) to self-host the Cloudflare Worker or Go `stonyperms-relay` binary.

---

## 🌉 HTTP API v0.2 & Live SSE

StonyPerms exposes an optional, tailnet/TLS-ready JSON + Server-Sent Events API so backend adapters ([`andreisugu/stonyperms-java`](https://github.com/andreisugu/stonyperms-java)), web stores, and stats pipelines keep Gate as their **single source of truth**:

- **Dual-Tier Scoped Bearer Auth:** Separate read tokens (`http_api.token_file` / `STONYPERMS_API_TOKEN`) and opt-in write/admin tokens (`http_api.write_enabled = false` by default, `http_api.write_token_file` / `STONYPERMS_API_WRITE_TOKEN`). Startup refuses overlapping tokens; read tokens return `403 insufficient_scope` on write or `/v1/logs` routes.
- **Zero-Downtime Rotation & Rate Limits:** Up to 4 newline-separated tokens per tier (`#` comments ignored) and per-IP token-bucket limits (`60 req/s` burst `120` read; `15 req/s` burst `30` write).
- **Live SSE Invalidation (`GET /v1/events`):** Sub-second `ChangeEvent` push (`user_updated`, `group_updated`, `track_updated`, `reload`, `expiry_cleanup`) with `25s` keepalives alongside `ETag` snapshot caching.
- **Batch, Store & Audited Mutations (`X-StonyPerms-Actor`, `Idempotency-Key`):** `POST /v1/players/batch` (up to 100 UUIDs), `GET /v1/users/by-name/{username}`, `accumulate` donor time stacking, atomic `/v1/users/{id}/batch` transactions (up to 32 ops), Group/Track CRUD, and canonicalized query+body idempotency (`409 idempotency_conflict` on mismatch).

```toml
# Optional HTTP API & SSE (config/stonyperms.toml)
[http_api]
enabled = true
listen = "127.0.0.1:8737"
token_file = "config/stonyperms-api.token"
sse_enabled = true
# Public link origin for /spg editor when players use a hostname/reverse proxy
# editor_public_url = "https://perms.example.com"

# Opt-in write tier (keep false unless trusted store/bridge writers need remote mutations)
write_enabled = false
# write_token_file = "config/stonyperms-api-write.token"
```

Read the complete contract, endpoints, security rules, and token generation steps in [`docs/http-api.md`](docs/http-api.md). Auto-updated storefront descriptions and PNG assets live in [`docs/storefront/`](docs/storefront/README.md).

---

## ⚙️ Configuration

Generated at `config/stonyperms.toml` (override path with `STONYPERMS_CONFIG`; legacy flat v4 configs auto-migrate with a backup):

```toml
config_version = 5

[proxy]
apply_proxy_permissions = true
apply_server_contexts = true

[standalone]
storage_type = "json"                # "json" | "sqlite" | "mysql" | "mariadb" | "postgresql"
storage_dir = "config/stonyperms"
default_group = "default"
primary_group_calculation = "stored" # "stored" | "parents-by-weight" | "all-parents-by-weight"
audit_log = true
web_paste_url = "https://stonyperms-paste.192015145.xyz" # Set "" / "disabled" to use inline #data=sp1_ URLs only

[standalone.database]
file = ""                            # Optional override for sqlite; defaults to <storage_dir>/stonyperms.db
host = "127.0.0.1"
port = 0                             # 0 uses engine default (3306 for mysql/mariadb, 5432 for postgresql)
database = "stonyperms"
username = "stonyperms"
password = ""
password_file = ""
table_prefix = "stonyperms_"
ssl_mode = "prefer"                  # disable | prefer | require | verify-ca | verify-full | skip-verify
max_pool_size = 10
min_idle = 5
max_lifetime_seconds = 1800
connect_timeout_seconds = 5

[standalone.stack]
prefix_enabled = false
prefix_start_spacer = ""
prefix_mid_spacer = " "
prefix_end_spacer = ""
suffix_enabled = false
suffix_start_spacer = ""
suffix_mid_spacer = " "
suffix_end_spacer = ""
deduplicate = true

[http_api]
enabled = false
listen = "127.0.0.1:8737"
token_file = "config/stonyperms-api.token"
allow_remote = false
tls_cert = ""
tls_key = ""
snapshot_ttl_seconds = 30
editor_public_url = ""
write_enabled = false
write_token_file = ""
rate_limit_per_sec = 60
rate_limit_burst = 120
write_rate_limit_per_sec = 15
write_rate_limit_burst = 30
sse_enabled = true
sse_max_clients = 32
```

---

## ⌨️ Commands

**Aliases:** `/spg`, `/stonypermsgate` *(Gate intentionally does not claim `/sp` or `/stonyperms` so both always pass through to backend Paper, Fabric, NeoForge, and Pumpkin servers — matching LuckPerms' proxy alias separation)*

### General Commands

| Command | Description |
| :--- | :--- |
| `/spg info` | Show loaded counts, storage engine/target, and verbose state |
| `/spg sync` / `/spg reload` | Hot-reload permissions data from the active storage backend |
| `/spg networksync` | Reload storage & broadcast live SSE update across connected backends |
| `/spg search <permission\|group.<name>> [page]` | Search users and groups matching a node or parent |
| `/spg bulkupdate <all\|users\|groups> <update\|delete> ...` | Preview (60s `confirm <code>`) or `--confirm` bulk changes |
| `/spg export <file>` | Export groups, tracks & users to JSON or `.json.gz` |
| `/spg import <file> [--replace]` | Restore or merge permissions from an export snapshot |
| `/spg check <user> <permission> [context...]` | Trace an evaluated permission check |
| `/spg verbose <on \| off \| record> [filter]` | Stream live permission checks to chat/console |
| `/spg creategroup <group> [weight] [displayName]` | Create a new permission group |
| `/spg deletegroup <group>` | Delete an existing group |
| `/spg listgroups` | List all groups ordered by weight |
| `/spg createtrack <track>` | Create a new promotion track |
| `/spg deletetrack <track>` | Delete a promotion track |
| `/spg listtracks` | List all configured promotion tracks |

### Quick Examples

```text
/spg user Steve parent add admin
/spg user Alex parent addtemp vip 7d
/spg group default permission set gate.command.server true server=lobby
/spg group moderator meta setprefix 50 "&9[Mod] "
/spg user Steve promote ranks
```

<details>
<summary><strong>Full User, Group, Track & Audit Log CLI Reference</strong></summary>

#### User (`/spg user <user> ...`)
```text
/spg user <user> info
/spg user <user> permission info [page]
/spg user <user> permission set <node> [true/false] [context...]
/spg user <user> permission unset <node> [context...]
/spg user <user> permission settemp <node> [true/false] <duration> [accumulate|replace|deny] [context...]
/spg user <user> permission unsettemp <node> [context...]
/spg user <user> permission check <node> [context...]
/spg user <user> permission clear [context...]

/spg user <user> parent info
/spg user <user> parent set <group> [context...]
/spg user <user> parent add <group> [context...]
/spg user <user> parent remove <group> [context...]
/spg user <user> parent switchprimarygroup <group>
/spg user <user> parent addtemp <group> <duration> [accumulate|replace|deny] [context...]
/spg user <user> parent removetemp <group> [context...]
/spg user <user> parent settrack <track> <group> [context...]
/spg user <user> parent cleartrack <track> [context...]
/spg user <user> parent clear [context...]

/spg user <user> meta info
/spg user <user> meta set <key> <value> [context...]
/spg user <user> meta unset <key> [context...]
/spg user <user> meta settemp <key> <value> <duration> [accumulate|replace|deny] [context...]
/spg user <user> meta unsettemp <key> [context...]
/spg user <user> meta addprefix <priority> <prefix> [context...]
/spg user <user> meta setprefix [priority] <prefix> [context...]
/spg user <user> meta addtempprefix <priority> <prefix> <duration> [accumulate|replace|deny] [context...]
/spg user <user> meta settempprefix [priority] <prefix> <duration> [accumulate|replace|deny] [context...]
/spg user <user> meta removeprefix <priority> [prefix] [context...]
/spg user <user> meta removetempprefix <priority> [prefix] [context...]
/spg user <user> meta addsuffix <priority> <suffix> [context...]
/spg user <user> meta setsuffix [priority] <suffix> [context...]
/spg user <user> meta addtempsuffix <priority> <suffix> <duration> [accumulate|replace|deny] [context...]
/spg user <user> meta settempsuffix [priority] <suffix> <duration> [accumulate|replace|deny] [context...]
/spg user <user> meta removesuffix <priority> [suffix] [context...]
/spg user <user> meta removetempsuffix <priority> [suffix] [context...]
/spg user <user> meta clear [all|prefix|suffix|meta]

/spg user <user> promote <track>
/spg user <user> demote <track>
/spg user <user> showtracks
/spg user <user> clone <target_user>
/spg user <user> clear
```

#### Group (`/spg group <group> ...`)
```text
/spg group <group> info
/spg group <group> setweight <weight>
/spg group <group> setdisplayname <displayName>
/spg group <group> rename <newName>   # cascades across users, child groups & tracks
/spg group <group> clone <newName>
/spg group <group> listmembers
/spg group <group> showtracks
/spg group <group> clear

/spg group <group> permission <info|set|unset|settemp|unsettemp|check|clear> ...
/spg group <group> parent <info|add|set|remove|addtemp|removetemp|settrack|cleartrack|clear> ...
/spg group <group> meta <info|set|unset|settemp|unsettemp|addprefix|setprefix|addtempprefix|settempprefix|removeprefix|removetempprefix|addsuffix|setsuffix|addtempsuffix|settempsuffix|removesuffix|removetempsuffix|clear> ...
```

#### Tracks & Audit Log
```text
/spg track <track> <info|append|insert|remove|rename|clone|editor|clear> ...
/spg log <recent|search|userhistory|grouphistory|trackhistory> ...
```

</details>

---

## 🔌 Go Plugin API

```go
if mgr := stonyperms.GetManager(); mgr != nil {
	user := mgr.GetUser(player.ID())
	if mgr.HasPermission(user, "myplugin.special", map[string]string{"server": "lobby"}) {
		// Allowed
	}
	prefix := mgr.GetPrefix(user, nil)
}
```

---

## 🔖 Versioning

Gate, Pumpkin and Java release as one family: one release names the same version in all
three repositories, and the **tag** is that version — nothing stores it. A build derives it
from git: `0.4.0` exactly on `v0.4.0`, `0.4.0-dev.3+gabc1234` three commits later,
`0.0.0-dev+gabc1234` with no reachable tag, and `-dirty` for a working copy.

Gate cannot be stamped with `-ldflags`, because it is a library compiled into someone else's
proxy. [`Version()`](version.go) reports the version from `debug.ReadBuildInfo()` — the tag
the consumer pinned — and `(devel)` in a test binary, which is reported as such rather than
faked. [`scripts/check-release-parity.sh`](scripts/check-release-parity.sh) `v0.4.0` asks
GitHub whether all three repositories carry the tag, and names the ones that do not;
`--local` checks the sibling checkouts. See [`docs/versioning.md`](docs/versioning.md).

The shared spec schema (`spec/SPEC.md`, `schemaVersion = 1`) and the config schema
(`CurrentConfigVersion = 5`) are data-contract versions, not the product version, and are
never compared with it.

---

## 🌐 Minekube Gate Extensions Suite

| Project | Role | Stack |
| :--- | :--- | :--- |
| **[`stonyperms-gate`](https://github.com/andreisugu/stonyperms-gate)** *(this repo)* | Context-aware permissions, SQL/JSON storage, Web UI & v0.2 HTTP + SSE API | `Go 1.26` |
| [`stonyperms-java`](https://github.com/andreisugu/stonyperms-java) | Paper / Folia & Fabric / Quilt & NeoForge standalone/bridge permissions, Velocity hub, SQL/JSON, `/stonyperms` & `/sp`, Vault & PAPI | `Java 25` |
| [`stonyperms-pumpkin`](https://github.com/andreisugu/stonyperms-pumpkin) | PumpkinMC WASM bridge/standalone permissions, JSON/SQLite, `/stonyperms` & `/sp` | `Rust` |
| [`gate-bettertab`](https://github.com/andreisugu/gate-bettertab) | Animated RGB / MiniMessage TAB lists, 1.21.2+ sorting, `/nick` & StonyPerms roles | `Go 1.26` |
| [`gate-discord4gate`](https://github.com/andreisugu/gate-discord4gate) | Bidirectional Discord <> Minecraft chat, slash commands & webhook avatars | `Go 1.26` |
| [`gate-hybridforwarding`](https://github.com/andreisugu/gate-hybridforwarding) | Per-backend Velocity Modern, Legacy BungeeCord, BungeeGuard & None forwarding | `Go 1.26` |
| [`gate-simplewhitelist`](https://github.com/andreisugu/gate-simplewhitelist) | Lock-free `atomic.Pointer` whitelist by username, UUID, IP & CIDR | `Go 1.26` |
| [`gate-skinschanger`](https://github.com/andreisugu/gate-skinschanger) | Resilient multi-provider & Mineskin URL skin switcher with live backend refresh | `Go 1.26` |
| [`gate-smartlimbo`](https://github.com/andreisugu/gate-smartlimbo) | Limbo failover, protected sandbox & batched backend auto-reconnect queues | `Go 1.26` |
| [`gate-plugin-builder`](https://github.com/andreisugu/gate-plugin-builder) | Zero-config static Gate bundler (`build.sh`) + Pelican / Pterodactyl egg | `Shell` |

**Questions or setup help?** Join the shared Discord for the whole Gate extensions suite: **[discord.gg/hMpK3QpXKn](https://discord.gg/hMpK3QpXKn)**

---

## 📄 License

Licensed under the [Apache License 2.0](LICENSE) © Andrei.
