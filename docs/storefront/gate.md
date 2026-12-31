![StonyPerms Gate](https://raw.githubusercontent.com/andreisugu/stonyperms-gate/main/docs/assets/storefront-banner-gate.png)

[![Minekube Gate](https://img.shields.io/badge/Minekube_Gate-v0.88.5-2dd4bf?style=flat-square)](https://github.com/minekube/gate)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square&logo=go&logoColor=white)](https://pkg.go.dev/github.com/andreisugu/stonyperms-gate)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue?style=flat-square)](https://github.com/andreisugu/stonyperms-gate/blob/main/LICENSE)

**StonyPerms Gate** is a context-aware permissions engine, multi-backend storage manager, embedded **StonyPermsWeb** UI host, and scoped HTTP + live SSE permissions hub for **Minekube Gate** (`v0.88.5`, Go `1.26.9`).

Keep your proxy as the single source of truth across your entire Minecraft network — Paper / Folia, Fabric / Quilt, Velocity, and PumpkinMC backends sync live over HTTP + Server-Sent Events with identical evaluation semantics verified against a shared cross-language conformance spec.

[![StonyPermsWeb Editor](https://raw.githubusercontent.com/andreisugu/stonyperms-gate/main/docs/assets/stonyperms-web-editor.png)](https://stonyperms.192015145.xyz/editor?demo=1)

---

## Migrating from LuckPerms

Export from LuckPerms (`/lp export lp-migration`), copy `lp-migration.json.gz` into StonyPerms' `exports/` folder, and run:

```text
/spg import luckperms lp-migration.json.gz --replace
```

Groups, weights, prefixes/suffixes, inheritance, regex `r=` rules, contexts, temporary expiries, tracks, and users migrate natively — and `/spg` (`/stonypermsgate`) provides broad LuckPerms-style CLI compatibility for migration and common administration while leaving `/sp` and `/stonyperms` free for backend game servers.

> **Supported Versions Policy:** StonyPerms targets the modern unobfuscated Minecraft era — **Minecraft 26.4.1+ / Java 25+** on Paper/Folia, Fabric/Quilt, and NeoForge, while **Minekube Gate**, **Velocity 4.4+**, and **PumpkinMC 0.3.1+** follow their own host versions. Legacy Minecraft `1.8`–`1.21` backports are not supported today and are not a committed roadmap item; a low-priority Paper/Folia compatibility investigation is tracked internally. If you need older versions today, LuckPerms remains the right choice for that line.

---

## Key Features

- **Complete `/spg` Admin CLI & Interactive Help:** Full `user`, `group`, `track`, `check`, `search`, `bulkupdate`, `export`/`import`, `networksync`, `verbose`, and `log` command trees with quote-aware Brigadier tab-completion, 4-page / 9-topic clickable help (`/spg help <topic>`), runnable error hints, and inline clickable pagination & `bulkupdate` confirm buttons (`/spg` and `/stonypermsgate`, leaving `/sp` and `/stonyperms` free for backend servers).
- **Powerful Permission Evaluation:** Exact nodes, sub-wildcards (`gate.command.*`, `*`), explicit `false` denials, shorthand expansion (`{a,b}`, `(a|b)`, `{1-5}`), RE2 regular expressions (`r=...`), deterministic context-specificity tie-breaking, and cycle-safe group inheritance.
- **Contexts, Temporary Modifiers & Tracks:** Per-server contexts (`server=lobby`), expiring nodes/parents/meta/prefixes/suffixes with `accumulate`, `replace`, and `deny` collision modifiers, configurable primary-group calculation, prefix/suffix stacking, and ordered promotion tracks.
- **Pure-Go Storage Backends (`CGO_ENABLED=0`):**
  - **JSON** *(default)* — crash-safe atomic flat files, zero external dependencies.
  - **SQLite** (`modernc.org/sqlite v1.62.0`) — embedded single-file WAL database.
  - **MariaDB / MySQL** (`go-sql-driver/mysql v1.10.2`) — InnoDB with case-preserving `utf8mb4_bin` meta keys.
  - **PostgreSQL** (`jackc/pgx/v5 v5.13.0`) — transactional upserts and standard TLS modes.
- **Embedded StonyPermsWeb Suite:** Built-in Web Permissions Editor (`/spg editor`), Verbose Viewer (`/spg verbose record` + `paste`), and Permission Tree (`/spg tree`) with one-click **Live Save**, **SP1E zero-knowledge E2E-encrypted ephemeral pastes**, or portable `sp1_`/`sp2_` `/spg applyedits` codes. Try the [interactive live demo](https://stonyperms.192015145.xyz/).
- **Scoped HTTP API & Live SSE (`GET /v1/events`):** Dual-tier read/write bearer auth with zero-downtime token rotation, per-IP rate limiting, `ETag` snapshot caching, idempotent audited writes (`Idempotency-Key`), and SSE-driven invalidation for connected backends.

---

## Quick Start

### Using `gate-plugin-builder` or Pelican Egg

Add to `plugins.txt` or `GATE_PLUGINS`:

```text
github.com/andreisugu/stonyperms-gate
```

### Using Go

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

> Tip: Enable `requireBuiltinCommandPermissions: true` in Gate's `config.yml` so built-in proxy commands (`/server`, `/send`, `/glist`) respect StonyPerms nodes.

---

## Minimal Hub Configuration (`config/stonyperms.toml`)

```toml
[proxy]
apply_proxy_permissions = true
apply_server_contexts = true

[standalone]
storage_type = "json"                # json | sqlite | mysql | mariadb | postgresql
default_group = "default"

# Optional HTTP + SSE hub & embedded StonyPermsWeb UI
[http_api]
enabled = true
listen = "127.0.0.1:8737"
token_file = "config/stonyperms-api.token"
sse_enabled = true
# editor_public_url = "https://perms.example.com"
```

---

## Common Commands

Aliases on Gate: `/spg`, `/stonypermsgate` (`/sp` and `/stonyperms` are intentionally left free so they always pass through to backend game servers — matching LuckPerms' proxy alias separation).

| Command | Action |
| :--- | :--- |
| `/spg editor` | Open the Web Permissions Editor (Live Save or portable apply code) |
| `/spg refresh [user]` | Reload storage and report refreshed counts or one user's refreshed state |
| `/spg user <player> parent add <group>` | Add a player to a group |
| `/spg user <player> parent addtemp <group> 7d` | Grant a temporary rank |
| `/spg group <group> permission set <node> true server=lobby` | Set a server-scoped permission |
| `/spg group <group> meta setprefix 50 "&9[Mod] "` | Set a weighted chat prefix |
| `/spg verbose record` / `/spg verbose paste` | Record checks and inspect them in StonyPermsWeb |
| `/spg networksync` | Reload storage and push live SSE updates to connected backends |

---

## Privacy, Security & Network Access

- **Open source & zero telemetry:** Licensed under Apache-2.0 with zero analytics, zero background update checks, zero obfuscation, and zero dynamic binary downloads.
- **Explicit, admin-controlled network access only:**
  - The optional HTTP + SSE hub (`[http_api]`) is **disabled by default** and binds to `127.0.0.1:8737` unless configured otherwise.
  - When `[http_api]` is disabled and an admin explicitly runs `/spg editor`, `/spg tree`, or `/spg verbose paste`, StonyPerms encrypts the session **locally** with AES-256-GCM (the 256-bit key stays strictly in the URL `#fragment`, never sent to any server; 1-hour expiry; deleted on apply) and uploads only ciphertext to the open-source relay `https://stonyperms-paste.192015145.xyz`. Set `web_paste_url = ""` to opt out completely (relay-free `#data=sp1_` URLs) or point it at your own self-hosted relay.
  - **Uploaded payloads:** Depending on the command, sessions include group/track/user records (usernames, UUIDs, parents, permission/meta/affix/expiry/context data), known or observed permission nodes and context values; tree sessions can include the selected player's username/UUID and per-node results; verbose paste sessions include check subjects, queried permissions, results, sources, and captured call stacks. No upload occurs until an administrator explicitly runs one of these commands. The public relay reports `ttlSeconds=3600` and in-memory storage at its [health endpoint](https://stonyperms-paste.192015145.xyz/v1/health); apply payloads are deleted on apply and expired session blobs are unavailable after TTL.

---

## StonyPerms Family

| Variant | Platform | Source & Docs |
| :--- | :--- | :--- |
| **StonyPerms Gate** *(this listing)* | Minekube Gate (`v0.88.5`) | [GitHub](https://github.com/andreisugu/stonyperms-gate) · [Go Docs](https://pkg.go.dev/github.com/andreisugu/stonyperms-gate) |
| **StonyPerms Velocity** | Velocity Proxy Hub & Bridge | [GitHub](https://github.com/andreisugu/stonyperms-java) |
| **StonyPerms Paper** | Paper / Folia Server (Vault + PlaceholderAPI) | [GitHub](https://github.com/andreisugu/stonyperms-java) |
| **StonyPerms Fabric** | Fabric / Quilt Server (`fabric-permissions-api`) | [GitHub](https://github.com/andreisugu/stonyperms-java) |
| **StonyPerms NeoForge** | NeoForge Server (`PermissionAPI`) | [GitHub](https://github.com/andreisugu/stonyperms-java) |
| **StonyPerms Pumpkin** | PumpkinMC WebAssembly Plugin | [GitHub](https://github.com/andreisugu/stonyperms-pumpkin) |

---

## Links & Support

- **Web Editor & Wiki:** [stonyperms.192015145.xyz](https://stonyperms.192015145.xyz/)
- **Source & Issue Tracker:** [github.com/andreisugu/stonyperms-gate](https://github.com/andreisugu/stonyperms-gate)
- **HTTP API Reference:** [docs/http-api.md](https://github.com/andreisugu/stonyperms-gate/blob/main/docs/http-api.md)
- **Community Discord:** [discord.gg/hMpK3QpXKn](https://discord.gg/hMpK3QpXKn)
