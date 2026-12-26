#!/usr/bin/env bash
#
# sync-repo-metadata.sh - keep GitHub repository descriptions, homepages, and topics
# aligned with docs/family-metadata.json across all three StonyPerms repositories.
#
# Usage:
#   scripts/sync-repo-metadata.sh --check   # verify live GitHub metadata matches manifest
#   scripts/sync-repo-metadata.sh --apply   # apply manifest to all three GitHub repos via gh
#
# Exit status: 0 in sync / applied; 1 drift or API error; 2 bad usage.

set -euo pipefail

REPO_ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
MANIFEST="$REPO_ROOT/docs/family-metadata.json"

MODE="check"
while [[ $# -gt 0 ]]; do
    case "$1" in
        --check)
            MODE="check"
            shift
            ;;
        --apply)
            MODE="apply"
            shift
            ;;
        -h | --help)
            sed -n '3,12p' "$0" | sed 's/^# \{0,1\}//'
            exit 0
            ;;
        *)
            printf 'sync-repo-metadata: unknown argument %s\n' "$1" >&2
            exit 2
            ;;
    esac
done

[[ -f "$MANIFEST" ]] || {
    printf 'sync-repo-metadata: missing %s\n' "$MANIFEST" >&2
    exit 1
}
command -v gh >/dev/null 2>&1 || {
    printf 'sync-repo-metadata: gh CLI is required\n' >&2
    exit 1
}

python3 - "$MANIFEST" "$MODE" <<'PY'
import json
import subprocess
import sys

manifest_path, mode = sys.argv[1], sys.argv[2]
data = json.load(open(manifest_path, encoding="utf-8"))
repos = data.get("repos") or {}
if not repos:
    sys.exit("sync-repo-metadata: manifest contains no repos")

drift = 0
for repo, want in repos.items():
    want_desc = want["description"].strip()
    want_home = want["homepage"].strip()
    want_topics = sorted({t.strip().lower() for t in want["topics"] if t.strip()})

    raw = subprocess.check_output(
        ["gh", "repo", "view", repo, "--json", "description,homepageUrl,repositoryTopics"],
        text=True,
    )
    cur = json.loads(raw)
    cur_desc = (cur.get("description") or "").strip()
    cur_home = (cur.get("homepageUrl") or "").strip()
    cur_topics = sorted({
        (t.get("name") or "").strip().lower()
        for t in (cur.get("repositoryTopics") or [])
        if t.get("name")
    })

    diffs = []
    if cur_desc != want_desc:
        diffs.append(f"description:\n    live: {cur_desc!r}\n    want: {want_desc!r}")
    if cur_home != want_home:
        diffs.append(f"homepage:\n    live: {cur_home!r}\n    want: {want_home!r}")
    if cur_topics != want_topics:
        diffs.append(f"topics:\n    live: {cur_topics}\n    want: {want_topics}")

    if not diffs:
        print(f"  {repo}: OK")
        continue

    if mode == "check":
        drift += 1
        print(f"  {repo}: DRIFT\n  " + "\n  ".join(diffs), file=sys.stderr)
        continue

    cmd = ["gh", "repo", "edit", repo, "--description", want_desc, "--homepage", want_home]
    subprocess.check_call(cmd)
    payload = json.dumps({"names": want_topics})
    subprocess.run(
        [
            "gh", "api", "-X", "PUT",
            f"repos/{repo}/topics",
            "-H", "Accept: application/vnd.github+json",
            "--input", "-",
        ],
        input=payload,
        text=True,
        check=True,
        stdout=subprocess.DEVNULL,
    )
    print(f"  {repo}: updated description, homepage, and {len(want_topics)} topics")

if drift:
    sys.exit(f"sync-repo-metadata: {drift} repository(s) out of sync (run ./scripts/sync-repo-metadata.sh --apply)")
PY
