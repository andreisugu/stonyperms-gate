#!/usr/bin/env python3
"""Watch Minekube Gate upstream for full releases newer than pinned in go.mod.

Run daily by .github/workflows/upstream-watch.yml. Opens a labeled GitHub issue
when github.com/minekube/gate publishes a newer non-draft, non-prerelease GitHub
release than the `go.minekube.com/gate` version pinned in go.mod.

Issues carry an immutable HTML comment marker (`stonyperms-upstream-watch`) so
deduplication stays reliable even if issue titles are edited or more than 100
historical issues are closed.

Usage:
  python3 scripts/check-upstream.py [--dry-run]
"""

from __future__ import annotations

import argparse
import json
import os
import re
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from dataclasses import dataclass
from pathlib import Path
from typing import Any

UPSTREAM_REPO = "minekube/gate"
API_BASE = "https://api.github.com"
REPO_ROOT = Path(__file__).resolve().parent.parent
UA = "stonyperms-gate-upstream-watch/2.0"

MARKER_PREFIX = "stonyperms-upstream-watch:"
PRERELEASE_RE = re.compile(
    r"(?:^|[._-])(alpha|beta|rc|pre|dev|snapshot|nightly|canary)(?:$|[._\d-])",
    re.IGNORECASE,
)

LABEL_DEFS: dict[str, tuple[str, str]] = {
    "upstream-release": ("0e8a16", "Upstream full release available"),
    "upstream:gate": ("1d76db", "Minekube Gate upstream full release"),
}


@dataclass(frozen=True)
class Finding:
    dedup_key: str
    title: str
    body: str
    labels: tuple[str, ...]


def is_prerelease(ver: str) -> bool:
    """Return True if a version/tag denotes a prerelease (ignores +build metadata)."""
    core = ver.strip().split("+", 1)[0]
    if not core:
        return True
    if core.lower() in {"nightly", "canary", "latest", "edge"}:
        return True
    return bool(PRERELEASE_RE.search(core))


def semver_key(ver: str) -> tuple[int, ...]:
    """Extract numeric version tuple from the core version (before -pre / +build)."""
    core = ver.strip().lstrip("vV").split("+", 1)[0].split("-", 1)[0]
    return tuple(int(p) for p in re.findall(r"\d+", core))


def marker_comment(dedup_key: str) -> str:
    return f"<!-- {MARKER_PREFIX} {dedup_key} -->"


def github_request(
    method: str,
    url: str,
    token: str | None = None,
    payload: dict[str, Any] | None = None,
    retries: int = 3,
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

    last_err: Exception | None = None
    for attempt in range(retries):
        req = urllib.request.Request(url, data=body, headers=headers, method=method)
        try:
            with urllib.request.urlopen(req, timeout=30) as resp:
                raw = resp.read()
                return resp.status, (json.loads(raw.decode("utf-8")) if raw else None)
        except urllib.error.HTTPError as err:
            if err.code == 404:
                return 404, None
            detail = err.read().decode("utf-8", errors="replace")
            if err.code in {429, 500, 502, 503, 504} and attempt + 1 < retries:
                time.sleep(1.5 * (attempt + 1))
                last_err = err
                continue
            raise RuntimeError(f"GitHub API {method} {url} failed ({err.code}): {detail}") from err
        except (urllib.error.URLError, TimeoutError) as err:
            last_err = err
            if attempt + 1 < retries:
                time.sleep(1.5 * (attempt + 1))
                continue
            raise RuntimeError(f"GitHub API {method} {url} network error: {err}") from err
    raise RuntimeError(f"GitHub API {method} {url} failed after retries: {last_err}")


def pinned_gate_version(go_mod_path: Path | None = None) -> str:
    path = go_mod_path or (REPO_ROOT / "go.mod")
    text = path.read_text(encoding="utf-8")
    m = re.search(r"go\.minekube\.com/gate\s+(v[^\s]+)", text)
    if not m:
        raise RuntimeError(f"Could not find go.minekube.com/gate in {path}")
    return m.group(1)


def select_latest_full_release(releases: list[dict[str, Any]]) -> dict[str, str] | None:
    """Return the highest-version non-draft, non-prerelease GitHub release."""
    candidates: list[dict[str, str]] = []
    for rel in releases:
        if rel.get("draft") or rel.get("prerelease"):
            continue
        tag = str(rel.get("tag_name", "")).strip()
        if not tag or is_prerelease(tag) or not semver_key(tag):
            continue
        candidates.append(
            {
                "tag": tag,
                "url": str(rel.get("html_url", "")),
                "published_at": str(rel.get("published_at", "")),
            }
        )
    if not candidates:
        return None
    return max(candidates, key=lambda r: semver_key(r["tag"]))


def evaluate_gate(pinned: str, releases: list[dict[str, Any]]) -> tuple[Finding | None, str]:
    latest = select_latest_full_release(releases)
    if not latest:
        return None, "(no full release found)"
    tag = latest["tag"]
    pinned_is_pre = is_prerelease(pinned)
    newer = semver_key(tag) > semver_key(pinned) or (
        pinned_is_pre and semver_key(tag) == semver_key(pinned)
    )
    if not newer or tag == pinned:
        return None, tag

    reason = (
        "Graduation from prerelease to full release"
        if pinned_is_pre and semver_key(tag) == semver_key(pinned)
        else "New full release"
    )
    dedup_key = f"gate:{tag}"
    title = f"Upstream Minekube Gate full release available: {tag}"
    body = (
        f"A newer full release of **Minekube Gate** is available ({reason}).\n\n"
        f"- **Pinned in `go.mod`:** `{pinned}`\n"
        f"- **Latest full release:** [{tag}]({latest['url']}) (published `{latest['published_at']}`)\n\n"
        f"### Update checklist\n"
        f"> Follow [`docs/updater-playbook.md`](docs/updater-playbook.md) end-to-end (including verification tiers, parity, and living-playbook updates).\n\n"
        f"1. Run `go get go.minekube.com/gate@{tag} && go mod tidy`.\n"
        f"2. Run `go vet ./...` and `go test -race -count=1 ./...` (including `TestRealGateProxyPluginBootSmoke`).\n"
        f"3. Run `./scripts/generate-storefronts.sh` so Gate's storefront reflects the new pin.\n"
        f"4. Verify cross-repo parity (`./scripts/check-family-parity.sh`) and update `web/` if supported versions changed.\n\n"
        f"{marker_comment(dedup_key)}\n"
    )
    return Finding(dedup_key=dedup_key, title=title, body=body, labels=("upstream-release", "upstream:gate")), tag


def ensure_label(repo: str, token: str, name: str) -> None:
    color, desc = LABEL_DEFS.get(name, ("1d76db", "Upstream release notification"))
    enc = urllib.parse.quote(name, safe="")
    status, _ = github_request("GET", f"{API_BASE}/repos/{repo}/labels/{enc}", token=token)
    if status == 404:
        github_request(
            "POST",
            f"{API_BASE}/repos/{repo}/labels",
            token=token,
            payload={"name": name, "color": color, "description": desc},
        )


def issue_exists(repo: str, token: str, finding: Finding) -> bool:
    marker_phrase = f"{MARKER_PREFIX} {finding.dedup_key}"
    query = urllib.parse.quote(f'repo:{repo} is:issue "{marker_phrase}"', safe="")
    try:
        status, data = github_request("GET", f"{API_BASE}/search/issues?q={query}&per_page=5", token=token)
        if status == 200 and isinstance(data, dict) and int(data.get("total_count", 0)) > 0:
            return True
    except RuntimeError as exc:
        print(f"WARN: GitHub search dedup fell back to repo issues scan: {exc}", file=sys.stderr)

    # Fallback / backward compatibility with pre-marker issues.
    marker_html = marker_comment(finding.dedup_key)
    enc_label = urllib.parse.quote(finding.labels[0], safe="")
    status, issues = github_request(
        "GET",
        f"{API_BASE}/repos/{repo}/issues?state=all&labels={enc_label}&per_page=100",
        token=token,
    )
    if status != 200 or not isinstance(issues, list):
        return False
    for issue in issues:
        if marker_html in str(issue.get("body") or ""):
            return True
        if str(issue.get("title") or "") == finding.title:
            return True
    return False


def report_finding(repo: str, token: str, finding: Finding, dry_run: bool) -> None:
    label_list = ", ".join(finding.labels)
    if dry_run:
        print(f"[dry-run] Would open issue [{label_list}] ({finding.dedup_key}): {finding.title}")
        return
    for label in finding.labels:
        ensure_label(repo, token, label)
    if issue_exists(repo, token, finding):
        print(f"Issue already exists ({finding.dedup_key}): {finding.title}")
        return
    github_request(
        "POST",
        f"{API_BASE}/repos/{repo}/issues",
        token=token,
        payload={"title": finding.title, "body": finding.body, "labels": list(finding.labels)},
    )
    print(f"Opened issue [{label_list}] ({finding.dedup_key}): {finding.title}")


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Watch Minekube Gate full releases.")
    parser.add_argument("--dry-run", action="store_true", help="Print findings without creating GitHub issues.")
    args = parser.parse_args(argv)

    token = os.environ.get("GITHUB_TOKEN") or None
    repo = os.environ.get("GITHUB_REPOSITORY", "andreisugu/stonyperms-gate")

    pinned = pinned_gate_version()
    status, releases = github_request(
        "GET", f"{API_BASE}/repos/{UPSTREAM_REPO}/releases?per_page=20", token=token
    )
    if status != 200 or not isinstance(releases, list):
        print(f"ERROR: Failed to query {UPSTREAM_REPO} releases (HTTP {status})", file=sys.stderr)
        return 1

    finding, latest_tag = evaluate_gate(pinned, releases)
    print(f"Minekube Gate   pinned={pinned}  latest_full={latest_tag}")

    if finding is not None:
        report_finding(repo, token or "", finding, dry_run=args.dry_run)
    else:
        print("Up to date (no new full releases).")
    return 0


if __name__ == "__main__":
    sys.exit(main())
