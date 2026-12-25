#!/usr/bin/env python3
"""Watch Minekube Gate upstream for newer releases than pinned in go.mod.

Run daily by .github/workflows/upstream-watch.yml. Opens a labeled GitHub issue
when github.com/minekube/gate publishes a newer release tag than the
`go.minekube.com/gate` version pinned in go.mod.

Usage:
  python3 scripts/check-upstream.py [--dry-run]
"""

from __future__ import annotations

import json
import os
import re
import sys
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path
from typing import Any

UPSTREAM_REPO = "minekube/gate"
API_BASE = "https://api.github.com"
REPO_ROOT = Path(__file__).resolve().parent.parent
DRY_RUN = "--dry-run" in sys.argv[1:]
UA = "stonyperms-gate-upstream-watch/1.0"


def github_request(
    method: str,
    url: str,
    token: str | None = None,
    payload: dict[str, Any] | None = None,
) -> tuple[int, Any]:
    headers = {
        "Accept": "application/vnd.github+json",
        "User-Agent": UA,
        "X-GitHub-Api-Version": "2022-11-28",
    }
    if token:
        headers["Authorization"] = f"Bearer {token}"
    body = None
    if payload is not None:
        body = json.dumps(payload).encode("utf-8")
        headers["Content-Type"] = "application/json"
    req = urllib.request.Request(url, data=body, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            raw = resp.read()
            return resp.status, (json.loads(raw.decode("utf-8")) if raw else None)
    except urllib.error.HTTPError as err:
        if err.code == 404:
            return 404, None
        detail = err.read().decode("utf-8", errors="replace")
        raise RuntimeError(f"GitHub API {method} {url} failed ({err.code}): {detail}") from err


def pinned_gate_version() -> str:
    text = (REPO_ROOT / "go.mod").read_text(encoding="utf-8")
    m = re.search(r"go\.minekube\.com/gate\s+(v[^\s]+)", text)
    if not m:
        raise RuntimeError("Could not find go.minekube.com/gate in go.mod")
    return m.group(1)


def version_key(ver: str) -> tuple[int, ...]:
    return tuple(int(p) for p in re.findall(r"\d+", ver))


def ensure_label(repo: str, token: str, name: str, color: str, desc: str) -> None:
    enc = urllib.parse.quote(name, safe="")
    status, _ = github_request("GET", f"{API_BASE}/repos/{repo}/labels/{enc}", token=token)
    if status == 404:
        github_request(
            "POST",
            f"{API_BASE}/repos/{repo}/labels",
            token=token,
            payload={"name": name, "color": color, "description": desc},
        )


def issue_exists(repo: str, token: str, title: str, label: str) -> bool:
    enc_label = urllib.parse.quote(label, safe="")
    status, issues = github_request(
        "GET",
        f"{API_BASE}/repos/{repo}/issues?state=all&labels={enc_label}&per_page=100",
        token=token,
    )
    if status != 200 or not isinstance(issues, list):
        return False
    return any(i.get("title") == title for i in issues)


def main() -> int:
    token = os.environ.get("GITHUB_TOKEN") or None
    repo = os.environ.get("GITHUB_REPOSITORY", "andreisugu/stonyperms-gate")

    pinned = pinned_gate_version()
    status, rel = github_request("GET", f"{API_BASE}/repos/{UPSTREAM_REPO}/releases/latest", token=token)
    if status != 200 or not isinstance(rel, dict):
        raise RuntimeError(f"Failed to query {UPSTREAM_REPO} latest release (HTTP {status})")

    latest = str(rel.get("tag_name", ""))
    url = str(rel.get("html_url", ""))
    published_at = str(rel.get("published_at", ""))

    print(f"Pinned go.minekube.com/gate : {pinned}")
    print(f"Latest Minekube Gate release: {latest}")

    if latest and latest != pinned and version_key(latest) > version_key(pinned):
        title = f"Upstream Minekube Gate update available: {latest}"
        body = (
            f"A newer Minekube Gate release is available.\n\n"
            f"- **Pinned in `go.mod`:** `{pinned}`\n"
            f"- **Latest release:** [{latest}]({url}) (published {published_at})\n\n"
            f"### Action\n"
            f"1. Run `go get go.minekube.com/gate@{latest} && go mod tidy`.\n"
            f"2. Run `go test -race -count=1 ./...` (including `TestRealGateProxyPluginBootSmoke`).\n"
            f"3. Run `./scripts/generate-storefronts.sh` so Gate's storefront reflects the new pin.\n"
        )
        label = "upstream-release"
        if DRY_RUN:
            print(f"[dry-run] Would open issue [{label}]: {title}")
            return 0
        ensure_label(repo, token or "", label, "0e8a16", "Upstream Minekube Gate release")
        if issue_exists(repo, token or "", title, label):
            print(f"Issue already exists: {title}")
            return 0
        github_request(
            "POST",
            f"{API_BASE}/repos/{repo}/issues",
            token=token,
            payload={"title": title, "body": body, "labels": [label]},
        )
        print(f"Opened issue [{label}]: {title}")

    return 0


if __name__ == "__main__":
    sys.exit(main())
