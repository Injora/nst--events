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


class SqlcDriftCheckerTest(unittest.TestCase):
    VERIFY_SCRIPT = runner.REPO_ROOT / "scripts" / "ci" / "verify-sqlc-artifacts.sh"

    def _init_temp_repo(self, tmp: str) -> tuple[Path, Path, Path]:
        import subprocess

        root = Path(tmp)
        schema_file = root / "services" / "backend" / "db" / "schema.sql"
        sqlc_dir = root / "services" / "backend" / "internal" / "database" / "sqlc"
        schema_file.parent.mkdir(parents=True, exist_ok=True)
        sqlc_dir.mkdir(parents=True, exist_ok=True)

        # Commit an older baseline so the working tree has uncommitted changes vs HEAD.
        schema_file.write_text("-- old schema\n", encoding="utf-8")
        (sqlc_dir / "querier.go").write_text("package sqlc // old\n", encoding="utf-8")
        subprocess.run(["git", "init", "-q"], cwd=root, check=True)
        subprocess.run(["git", "config", "user.email", "ci@test.local"], cwd=root, check=True)
        subprocess.run(["git", "config", "user.name", "CI"], cwd=root, check=True)
        subprocess.run(["git", "add", "."], cwd=root, check=True)
        subprocess.run(["git", "commit", "-q", "-m", "baseline"], cwd=root, check=True)
        return root, schema_file, sqlc_dir

    def _run_checker(self, root: Path, schema_cmd: str, gen_cmd: str):
        import os
        import subprocess

        env = os.environ.copy()
        env["REPO_ROOT"] = str(root)
        env["SQLC_DRIFT_SCHEMA_CMD"] = schema_cmd
        env["SQLC_DRIFT_GENERATE_CMD"] = gen_cmd
        return subprocess.run(
            ["bash", str(self.VERIFY_SCRIPT)],
            cwd=root,
            env=env,
            capture_output=True,
            text=True,
        )

    def test_uncommitted_deterministic_generated_files_pass(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root, schema_file, sqlc_dir = self._init_temp_repo(tmp)
            unrelated = root / "AGENTS.md"
            unrelated.write_text("preserve me\n", encoding="utf-8")

            # Working tree has legitimate uncommitted generated artifacts matching regeneration.
            schema_file.write_text("-- canonical schema\n", encoding="utf-8")
            (sqlc_dir / "querier.go").write_text("package sqlc // new\n", encoding="utf-8")
            (sqlc_dir / "phase_f.sql.go").write_text("package sqlc // phase f\n", encoding="utf-8")

            res = self._run_checker(
                root,
                f"printf -- '-- canonical schema\\n' > '{schema_file}'",
                f"printf 'package sqlc // new\\n' > '{sqlc_dir}/querier.go' && printf 'package sqlc // phase f\\n' > '{sqlc_dir}/phase_f.sql.go'",
            )
            self.assertEqual(res.returncode, 0, res.stderr + res.stdout)
            self.assertEqual(unrelated.read_text(encoding="utf-8"), "preserve me\n")

    def test_stale_generated_file_fails(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root, schema_file, sqlc_dir = self._init_temp_repo(tmp)
            res = self._run_checker(
                root,
                f"printf -- '-- old schema\\n' > '{schema_file}'",
                f"printf 'package sqlc // regenerated\\n' > '{sqlc_dir}/querier.go'",
            )
            self.assertNotEqual(res.returncode, 0)
            self.assertIn("sqlc artifact drifted", res.stderr)

    def test_missing_generated_file_fails(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root, schema_file, sqlc_dir = self._init_temp_repo(tmp)
            res = self._run_checker(
                root,
                f"printf -- '-- old schema\\n' > '{schema_file}'",
                f"printf 'package sqlc // old\\n' > '{sqlc_dir}/querier.go' && printf 'package sqlc // new\\n' > '{sqlc_dir}/missing.sql.go'",
            )
            self.assertNotEqual(res.returncode, 0)
            self.assertIn("missing.sql.go", res.stderr)

    def test_unexpected_extra_file_removed_by_regeneration_fails(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root, schema_file, sqlc_dir = self._init_temp_repo(tmp)
            (sqlc_dir / "obsolete.sql.go").write_text("package sqlc // obsolete\n", encoding="utf-8")
            res = self._run_checker(
                root,
                f"printf -- '-- old schema\\n' > '{schema_file}'",
                f"rm -f '{sqlc_dir}/obsolete.sql.go' && printf 'package sqlc // old\\n' > '{sqlc_dir}/querier.go'",
            )
            self.assertNotEqual(res.returncode, 0)
            self.assertIn("obsolete.sql.go", res.stderr)


if __name__ == "__main__":
    unittest.main()

