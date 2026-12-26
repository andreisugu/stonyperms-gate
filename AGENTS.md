# StonyPerms Family — Agent & Maintainer Guide (`stonyperms-gate`)

`stonyperms-gate` is the Go reference implementation for Minekube Gate, and the canonical home of
`spec/` and `web/` (StonyPermsWeb). It ships in lockstep with two sibling repositories expected
next to this checkout:

- `../stonyperms-gate` — Go 1.26 Gate proxy plugin, canonical `spec/`, canonical `web/` UI, HTTP/SSE API reference
- `../stonyperms-java` — Java 25 multi-module repo (`core`, `paper`, `fabric`, `neoforge`, `velocity`); `velocity` hosts a full Gate-compatible HTTP/SSE hub and bundles `web/`
- `../stonyperms-pumpkin` — Rust WASM component (`stonyperms-core`, `stonyperms-pumpkin`) for PumpkinMC

## Family Parity Invariant

All three repositories form one product family and MUST maintain **feature, behavioral, and
contract parity** — never add a capability, bug fix, or protocol change to one member and leave the
others silently behind:

- **Hub parity (`stonyperms-gate` ↔ `stonyperms-java` Velocity):** Both proxy hubs must implement
  the same `/v1/*` routes, status codes, error codes, auth tiers, rate limiting, `Idempotency-Key`
  semantics, `GET /v1/events` SSE frames, live-save web sessions, storage backends, and `/sp`
  commands.
- **Adapter & engine parity (`Gate`, `Velocity`, `Paper`, `Fabric`, `NeoForge`, `Pumpkin`):** All engines must
  agree on permission evaluation, wildcards, `r=` regex, contexts, expiry, inheritance weights,
  tracks, affixes/meta, and audit logging as specified in `spec/`. Platform-specific limitations
  (e.g. Bukkit permission materialization, WASM host constraints) must be documented explicitly
  rather than diverging silently.
- **Governance parity:** Keep `AGENTS.md`, `docs/updater-playbook.md`, and `scripts/check-family-parity.sh` aligned across all
  three repositories whenever shared rules or surfaces change.

## Autonomous Upstream Updates

Whenever handling `upstream-release` GitHub issues or bumping Minecraft, proxy, server, loader, or
dependency versions, **read and follow [`docs/updater-playbook.md`](docs/updater-playbook.md)
end-to-end** before editing code. It defines the intake triage rules, canonical pin map,
per-platform upgrade recipes, zero-human-testing verification pyramid (static, live headless
server, protocol bot, 25-bot concurrency/chaos, third-party interop), issue closure rules, and the
living pitfall registry (which you must update across all three repos whenever a new lesson is
discovered).

## Mandatory Cross-Repo Co-Change Matrix

Whenever you change any shared surface here, update the sibling repositories in the same task
rather than leaving drift behind:

| If you change in `stonyperms-gate` | You MUST also update | Verification |
| :--- | :--- | :--- |
| **`web/`** (`index.html`, `styles.css`, `app.js`, `demo-data.js`, `wiki-data.js`, `favicon.svg`, `assets/*.svg`) | Run `../stonyperms-java/scripts/sync-web-assets.sh` to mirror into `stonyperms-java/velocity/src/main/resources/stonyperms-web/` and update `SHA256SUMS`. If adding/removing a static file, also update `web/embed.go`, `api/web.go`, `../stonyperms-java/core/src/main/java/dev/stonyperms/core/server/StonyPermsHttpServer.java` (`WEB_STATIC_ASSETS`), and `../stonyperms-java/scripts/sync-web-assets.sh` (`ASSETS`). | `node --check web/app.js web/wiki-data.js web/demo-data.js` and `../stonyperms-java/scripts/sync-web-assets.sh --check-upstream` |
| **`api/`** (HTTP routes, JSON DTOs, headers, auth, SSE events, error codes, web sessions) | Mirror the server contract in `../stonyperms-java/core/src/main/java/dev/stonyperms/core/server/` (`StonyPermsHttpServer`, `WriteHandlers`, `SseHub`, `HttpCodec`) and update bridge clients in `../stonyperms-java/core/.../StonyPermsClient.java` / `StonyPermsEventStream.java` and `../stonyperms-pumpkin/crates/stonyperms-pumpkin/`. | `go test -race -count=1 ./...` here + `./gradlew :core:test :velocity:test` in `stonyperms-java` + `cargo test --workspace --locked` in `stonyperms-pumpkin` |
| **`spec/`** (data model, evaluation rules, SQL schema, export format, conformance vectors) | Regenerate `spec/SHA256SUMS` here, mirror into `../stonyperms-pumpkin/spec/` via `../stonyperms-pumpkin/scripts/sync-spec.sh`, and mirror into `../stonyperms-java/core/src/test/resources/spec/` (with matching `SHA256SUMS`). Update all three engines and tests to pass. | `sha256sum -c SHA256SUMS` in all three repos + Go/Java/Rust conformance tests |
| **Supported platform/MC versions or product lineup** | Keep `web/app.js`, `web/wiki-data.js`, `README.md`, `docs/storefront/` (`./scripts/generate-storefronts.sh`), and `../stonyperms-java` / `../stonyperms-pumpkin` docs, build pins, and storefront descriptions consistent, then re-sync `web/` into Velocity. | `./scripts/generate-storefronts.sh --check` and `../stonyperms-java/scripts/sync-web-assets.sh --check-upstream` |
| **StoreFront descriptions (`docs/storefront/`)** | **Never hand-edit generated files in `docs/storefront/`.** Edit `scripts/generate-storefronts.sh` (or build pins in `go.mod`) and run `./scripts/generate-storefronts.sh`. Each repository owns its own storefront files (`gate.md` here, `velocity/paper/fabric/neoforge.md` in `stonyperms-java`, `pumpkin.md` in `stonyperms-pumpkin`); keep all 6 variants and their PNG icons/banners in sync across the three repositories. | `./scripts/generate-storefronts.sh --check` and `./scripts/check-family-parity.sh` |
| **Versioned release (`vX.Y.Z`)** | Tag all three repositories together (`stonyperms-gate`, `stonyperms-java`, `stonyperms-pumpkin`). Versions derive from git tags (`./scripts/git-version.sh`); never hardcode version numbers. | `./scripts/check-release-parity.sh --local vX.Y.Z` before pushing, `./scripts/check-release-parity.sh vX.Y.Z` after |
| **`AGENTS.md`, `docs/updater-playbook.md`, or `scripts/check-family-parity.sh`** | Update all three repositories together (`docs/updater-playbook.md` and `scripts/check-family-parity.sh` must stay byte-for-byte identical). | `./scripts/check-family-parity.sh` |

## Hard Rules

- **Never add commit trailers** (`Co-Authored-By`, `Generated by`, `Signed-off-by`, etc.) in any repository.
- **Never commit secrets or bearer tokens** (or log them in output/tests).
- **Never hand-edit `CHANGELOG.md`** — release notes are generated by workflows.
- **Run `shellcheck scripts/*.sh`** whenever editing shell scripts.

## Local Verification (run before pushing)

```bash
./scripts/git-version.sh
(cd spec && sha256sum -c SHA256SUMS)
./scripts/generate-storefronts.sh --check
go build ./...
go vet ./...
go test -race -count=1 ./...
./scripts/check-family-parity.sh
```

If `web/` was touched, also run:

```bash
node --check web/app.js && node --check web/wiki-data.js && node --check web/demo-data.js
../stonyperms-java/scripts/sync-web-assets.sh
../stonyperms-java/scripts/sync-web-assets.sh --check-upstream
```
