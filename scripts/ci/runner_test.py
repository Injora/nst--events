#!/usr/bin/env python3
"""Unit tests for the canonical CI runner and extensible suite registry."""

from __future__ import annotations

import copy
import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import runner  # noqa: E402


class RunnerTest(unittest.TestCase):
    def setUp(self) -> None:
        self.registry = runner.load_registry(runner.DEFAULT_REGISTRY)

    def test_real_registry_validates_cleanly(self) -> None:
        errors = runner.validate_registry(self.registry, runner.REPO_ROOT)
        self.assertEqual(errors, [])

    def test_extensibility_mock_future_phase_suite(self) -> None:
        data = copy.deepcopy(self.registry)
        data["suites"].append(
            {
                "id": "phase-g-worker-mock",
                "description": "Mock Phase G Go worker pgmq test",
                "targets": ["services/backend"],
                "phase": "G",
                "category": "integration",
                "toolchain": ["go"],
                "env": {},
                "services": [],
                "command": "echo mock-phase-g-ok",
                "mandatory_pr": True,
                "profile": "pr",
                "paths": ["services/backend/cmd/worker/**"],
                "timeout_seconds": 60,
                "requires_docker": False,
                "enabled": True,
            }
        )
        self.assertEqual(runner.validate_registry(data, runner.REPO_ROOT), [])
        selected, _ = runner.select_suites(data["suites"], phase="G")
        ids = [s["id"] for s in selected]
        self.assertIn("phase-g-worker-mock", ids)
        self.assertIn("ci-registry-verify", ids)

    def test_unregistered_target_directory_is_detected(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            for t in ["apps/api", "apps/worker", "apps/dashboard", "apps/mobile", "packages/database", "packages/shared", "services/backend", "tests/unit", "tests/e2e", "tests/load", "services/new-unregistered-service"]:
                (root / t).mkdir(parents=True, exist_ok=True)
            errors = runner.validate_registry(self.registry, root)
            self.assertTrue(
                any("services/new-unregistered-service" in e for e in errors),
                f"Expected unregistered target error, got: {errors}",
            )

    def test_deliberate_failing_required_suite_exits_nonzero(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            reg_path = Path(tmp) / "registry.json"
            reg_data = {
                "schema_version": 1,
                "discovery_rules": {"workspace_globs": [], "test_globs": [], "ignored_targets": []},
                "suites": [
                    {
                        "id": "deliberate-fail-suite",
                        "description": "Controlled failure test",
                        "targets": ["scripts/ci"],
                        "phase": "A",
                        "category": "unit",
                        "toolchain": ["bash"],
                        "env": {},
                        "services": [],
                        "command": "exit 42",
                        "mandatory_pr": True,
                        "profile": "fast",
                        "paths": ["scripts/ci/**"],
                        "timeout_seconds": 10,
                        "requires_docker": False,
                        "enabled": True,
                    }
                ],
            }
            reg_path.write_text(json.dumps(reg_data), encoding="utf-8")
            rc = runner.main(["--registry", str(reg_path), "--profile", "pr", "--repo-root", str(runner.REPO_ROOT)])
            self.assertEqual(rc, 1)

    def test_fast_profile_skips_non_fast_mandatory_suites(self) -> None:
        selected, skipped = runner.select_suites(self.registry["suites"], profile="fast")
        selected_ids = {s["id"] for s in selected}
        skipped_ids = {s["id"] for s, _ in skipped}
        self.assertIn("go-test-race", selected_ids)
        self.assertIn("pgtap-suite", skipped_ids)
        self.assertIn("go-pgbouncer-exec", skipped_ids)

    def test_unconfigured_future_phase_returns_exit_3_unless_allow_empty(self) -> None:
        rc = runner.main(["--phase", "G", "--repo-root", str(runner.REPO_ROOT)])
        self.assertEqual(rc, 3)

    def test_unregistered_test_file_is_detected(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            for t in [
                "apps/api", "apps/worker", "apps/dashboard", "apps/mobile",
                "packages/database", "packages/shared", "services/backend",
                "tests/unit", "tests/e2e", "tests/load",
            ]:
                (root / t).mkdir(parents=True, exist_ok=True)
            for f in [
                "tests/unit/ci-schema-drift.test.sh",
                "tests/unit/deploy-rollout.test.sh",
                "tests/unit/deploy-migration.test.sh",
                "tests/unit/ensure-dev-roles.test.js",
                "tests/e2e/auth-verification.spec.ts",
                "tests/unit/new-unregistered-check.test.sh",
            ]:
                (root / f).write_text("#!/usr/bin/env bash\n", encoding="utf-8")
            errors = runner.validate_registry(self.registry, root)
            self.assertTrue(
                any("tests/unit/new-unregistered-check.test.sh" in e for e in errors),
                f"Expected unregistered test file error, got: {errors}",
            )


if __name__ == "__main__":
    unittest.main()

