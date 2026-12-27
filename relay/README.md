# StonyPerms SP1E Ephemeral Paste Relay

Zero-knowledge encrypted blob relay for StonyPerms' [`SP1E` protocol](../spec/SPEC.md#11-zero-knowledge-e2e-encrypted-ephemeral-paste-protocol-sp1e).
Clients gzip and encrypt JSON payloads locally with **AES-256-GCM** (with the 6-byte `SP1E` header as AAD) and keep the 256-bit key exclusively inside the browser URL `#fragment` (`#p=<id>.<key>`) or `/sp applyedits p1_<id>.<key>` command. The relay only ever receives, stores, and serves opaque ciphertext.

## Protocol Summary

- `GET /v1/health` — relay metadata (`ok`, `service`, `format: "SP1E"`, `version: 1`, `maxBytes`, `ttlSeconds`, `backend`).
- `POST /v1/pastes` — accepts raw `SP1E` bytes (`35..1,048,576` bytes), validates magic/version/purpose (`0x01..0x04`), returns `201 Created` JSON `{ "id", "expiresAt", "ttlSeconds", "bytes" }`.
- `GET /v1/pastes/{id}` — returns raw `SP1E` ciphertext with `application/octet-stream`, `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`, `X-Robots-Tag: noindex, nofollow`, `Referrer-Policy: no-referrer`, and `Content-Security-Policy: default-src 'none'; sandbox`.
- `DELETE /v1/pastes/{id}` — deletes **only** `0x02` (`editor-apply`) pastes (`204 No Content`), returning `403` for session views (`0x01`, `0x03`, `0x04`).

## Option 1: Cloudflare Worker + R2 Free Tier (Recommended)

Copy-paste 4-step deployment:

```bash
# 1. Enter the Worker directory
cd relay/cloudflare-worker

# 2. Create the R2 bucket (Free Tier: 10 GB storage, generous read/write ops)
npx wrangler r2 bucket create stonyperms-pastes

# 3. Auto-purge unaccessed ciphertext after 24 hours
npx wrangler r2 bucket lifecycle add stonyperms-pastes --expire-days 1 --prefix paste/

# 4. Deploy the Worker
npx wrangler deploy
```

> **Retention & deletion note (R2):** The Worker enforces each object's embedded `expiresAt` metadata (default `3600s` = 1 hour) logically on every `GET`/`DELETE` and deletes expired entries on access. For unaccessed objects, the R2 lifecycle rule (`--expire-days 1`) physically removes ciphertext after **24 hours** of retention.

### Recommended Cloudflare WAF Rate-Limiting Rule

The Worker includes a best-effort per-isolate sliding-window IP limiter (`60` writes/min, `240` reads/min; IPv6 normalized to `/64`). For strict global enforcement across all PoPs, add a Cloudflare WAF rate-limiting rule:

- Expression: `(http.request.uri.path eq "/v1/pastes" and http.request.method eq "POST")`
- Threshold: `60 requests / 1 minute` per IP
- Action: `Block` (or `Managed Challenge`) for `10 minutes`

### Optional: Workers KV Alternative

1. Create a namespace: `npx wrangler kv namespace create PASTE_KV`
2. In `relay/cloudflare-worker/wrangler.toml`, remove/comment `[[r2_buckets]]` and uncomment `[[kv_namespaces]]` with your namespace ID.
3. Run `npx wrangler deploy`.

> **Retention & deletion note (KV):** Workers KV enforces `expirationTtl` natively at the edge (default `3600s`). Explicit `DELETE` requests on `0x02` apply pastes are eventually consistent and may take up to **~60 seconds** to propagate across all Cloudflare PoPs.

### Worker Environment Variables (`wrangler.toml` `[vars]`)

| Variable | Default | Purpose |
| :--- | :--- | :--- |
| `TTL_SECONDS` | `3600` | Paste logical TTL in seconds (clamped to `60..86400`). |
| `RATE_LIMIT_WRITES_PER_MIN` | `60` | Per-isolate `POST`/`DELETE` limit per IP (IPv6 `/64`). |
| `RATE_LIMIT_READS_PER_MIN` | `240` | Per-isolate `GET` limit per IP (IPv6 `/64`). |

---

## Option 2: Self-Hosted Go Binary (`cmd/stonyperms-relay`)

Zero external dependencies beyond the Go standard library. Stores encrypted blobs in a bounded in-memory map with automatic TTL sweeping (`1m` interval), per-IP quotas, and sliding-window rate limiting.

```bash
go build -o stonyperms-relay ./cmd/stonyperms-relay
./stonyperms-relay \
  -listen 127.0.0.1:8787 \
  -ttl-seconds 3600 \
  -max-total-bytes 67108864 \
  -max-entries 4096
```

### CLI Flags & Environment Variables

CLI flags override environment variables; values are clamped to safe bounds.

| Flag | Env Var | Default | Description |
| :--- | :--- | :--- | :--- |
| `-listen` | `RELAY_LISTEN` | `127.0.0.1:8787` | HTTP listen address (`host:port`). |
| `-ttl-seconds` | `RELAY_TTL_SECONDS` | `3600` | Paste retention lifetime in seconds (`60..86400`). |
| `-max-total-bytes` | `RELAY_MAX_TOTAL_BYTES` | `67108864` (64 MiB) | Global ciphertext memory cap (`1 MiB..2 GiB`). |
| `-max-entries` | `RELAY_MAX_ENTRIES` | `4096` | Global maximum stored pastes (`16..1000000`). |
| `-trust-cf-ip` | `RELAY_TRUST_CF_IP` | `false` | Trust `CF-Connecting-IP` header (**only** when behind Cloudflare). |
| `-trust-xff` | `RELAY_TRUST_XFF` | `false` | Trust rightmost valid `X-Forwarded-For` hop (**only** behind a trusted reverse proxy). |

### Built-In Per-IP Quotas & Rate Limits

- **Max active ciphertext per IP:** `16 MiB` (`DefaultMaxBytesPerIP`)
- **Max active entries per IP:** `32` (`DefaultMaxEntriesPerIP`)
- **Write limit (`POST`/`DELETE`):** `60` requests per minute per IP (IPv6 grouped by `/64`)
- **Read limit (`GET`):** `240` requests per minute per IP (IPv6 grouped by `/64`)

### TLS Behind a Reverse Proxy

`stonyperms-relay` speaks plain HTTP and is designed to sit behind **Caddy**, **nginx**, or **Cloudflare Tunnel** for TLS termination. StonyPerms clients require `https://` for all non-loopback relays (`http://` is permitted only on `127.0.0.1`, `localhost`, and `[::1]` for local testing).

Example Caddyfile snippet:

```caddyfile
paste.example.com {
    reverse_proxy 127.0.0.1:8787
}
```

When running behind a reverse proxy on loopback, pass `-trust-xff` (or set `RELAY_TRUST_XFF=true`) so rate limits and quotas apply per client IP instead of lumping all users under `127.0.0.1`. If traffic arrives through Cloudflare, pass `-trust-cf-ip` (or `RELAY_TRUST_CF_IP=true`).

---

## Configuring StonyPerms

Point Gate (or Paper, Folia, Fabric, Quilt, NeoForge, Velocity, or Pumpkin) to your self-hosted relay (subpath prefixes like `https://paste.example.com/sp-relay` are supported):

```toml
[standalone]
web_paste_url = "https://paste.example.com"
```

To disable external paste requests completely and always use inline `#data=sp1_...` links:

```toml
[standalone]
web_paste_url = "" # or "disabled", "none", "off"
```

## Verification Tests

```bash
node --test relay/cloudflare-worker/worker.test.mjs
go test -race -count=1 ./relay/...
```
