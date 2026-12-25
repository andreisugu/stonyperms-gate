#!/usr/bin/env python3
"""Unit tests for scripts/check-upstream.py (stonyperms-gate)."""

from __future__ import annotations

import importlib.util
import unittest
from pathlib import Path
from unittest import mock

SCRIPT_PATH = Path(__file__).resolve().parent / "check-upstream.py"
SPEC = importlib.util.spec_from_file_location("check_upstream_gate", SCRIPT_PATH)
assert SPEC and SPEC.loader
MOD = importlib.util.module_from_spec(SPEC)
import sys
sys.modules[SPEC.name] = MOD
SPEC.loader.exec_module(MOD)


class GateUpstreamWatchTests(unittest.TestCase):
    def test_is_prerelease(self) -> None:
        self.assertFalse(MOD.is_prerelease("v0.84.17"))
        self.assertFalse(MOD.is_prerelease("v1.0.0+build.123"))
        self.assertTrue(MOD.is_prerelease("v0.85.0-rc.1"))
        self.assertTrue(MOD.is_prerelease("v0.85.0-beta.2"))
        self.assertTrue(MOD.is_prerelease("v0.85.0-alpha"))
        self.assertTrue(MOD.is_prerelease("nightly"))

    def test_ignores_drafts_and_prereleases(self) -> None:
        releases = [
            {"tag_name": "v0.86.0", "draft": True, "prerelease": False, "html_url": "u", "published_at": "t"},
            {"tag_name": "v0.85.0-rc.1", "draft": False, "prerelease": False, "html_url": "u", "published_at": "t"},
            {"tag_name": "v0.85.0", "draft": False, "prerelease": True, "html_url": "u", "published_at": "t"},
            {"tag_name": "v0.84.17", "draft": False, "prerelease": False, "html_url": "u", "published_at": "t"},
        ]
        finding, latest = MOD.evaluate_gate("v0.84.17", releases)
        self.assertIsNone(finding)
        self.assertEqual(latest, "v0.84.17")

    def test_opens_finding_for_newer_full_release(self) -> None:
        releases = [
            {"tag_name": "v0.85.0-rc.2", "draft": False, "prerelease": True, "html_url": "u1", "published_at": "t1"},
            {"tag_name": "v0.85.0", "draft": False, "prerelease": False, "html_url": "https://example/v0.85.0", "published_at": "2026-12-26T00:00:00Z"},
            {"tag_name": "v0.84.17", "draft": False, "prerelease": False, "html_url": "u2", "published_at": "t2"},
        ]
        finding, latest = MOD.evaluate_gate("v0.84.17", releases)
        self.assertEqual(latest, "v0.85.0")
        assert finding is not None
        self.assertEqual(finding.dedup_key, "gate:v0.85.0")
        self.assertEqual(finding.labels, ("upstream-release", "upstream:gate"))
        self.assertIn("<!-- stonyperms-upstream-watch: gate:v0.85.0 -->", finding.body)

    def test_prerelease_graduation_on_same_version(self) -> None:
        releases = [
            {"tag_name": "v0.85.0", "draft": False, "prerelease": False, "html_url": "https://example/v0.85.0", "published_at": "t"},
        ]
        finding, latest = MOD.evaluate_gate("v0.85.0-rc.1", releases)
        self.assertEqual(latest, "v0.85.0")
        assert finding is not None
        self.assertIn("Graduation from prerelease", finding.body)

    def test_issue_exists_uses_search_marker(self) -> None:
        finding = MOD.Finding("gate:v0.85.0", "Title", "Body", ("upstream-release", "upstream:gate"))
        with mock.patch.object(MOD, "github_request", return_value=(200, {"total_count": 1})) as m_req:
            self.assertTrue(MOD.issue_exists("owner/repo", "tok", finding))
            self.assertIn("/search/issues", m_req.call_args[0][1])

    def test_issue_exists_fallback_scans_body_marker(self) -> None:
        finding = MOD.Finding("gate:v0.85.0", "Title", "Body", ("upstream-release", "upstream:gate"))
        side_effects = [
            (200, {"total_count": 0}),
            (200, [{"title": "Renamed title", "body": "text\n<!-- stonyperms-upstream-watch: gate:v0.85.0 -->"}]),
        ]
        with mock.patch.object(MOD, "github_request", side_effect=side_effects):
            self.assertTrue(MOD.issue_exists("owner/repo", "tok", finding))


if __name__ == "__main__":
    unittest.main()
