#!/usr/bin/env python3
"""Canonical CI suite runner and registry validator for NST-Events."""

from __future__ import annotations

import argparse
import fnmatch
import glob
import json
import os
import shutil
import signal
import subprocess
import sys
import time
from pathlib import Path
from typing import Any

REPO_ROOT = Path(__file__).resolve().parents[2]
DEFAULT_REGISTRY = REPO_ROOT / "scripts" / "ci" / "registry.json"

VALID_PHASES = set(list("ABCDEFGHIJKL") + ["all", "node"])
VALID_PROFILES = {"fast", "pr", "extended"}
VALID_CATEGORIES = {
    "formatting",
    "static-analysis",
    "typecheck",
    "unit",
    "integration",
    "database",
    "rls-auth",
    "contract",
    "frontend-mobile",
    "e2e",
    "security",
    "build",
    "docker-k8s",
    "performance",
}
REQUIRED_FIELDS = {
    "id",
    "description",
    "targets",
    "phase",
    "category",
    "toolchain",
    "env",
    "services",
    "command",
    "mandatory_pr",
    "profile",
    "paths",
    "timeout_seconds",
    "requires_docker",
    "enabled",
}


def load_registry(path: Path) -> dict[str, Any]:
    with path.open("r", encoding="utf-8") as fh:
        data = json.load(fh)
    if not isinstance(data, dict) or "suites" not in data:
        raise ValueError(f"Invalid registry format in {path}")
    return data


def validate_registry(data: dict[str, Any], repo_root: Path = REPO_ROOT) -> list[str]:
    errors: list[str] = []
    suites = data.get("suites", [])
    if not isinstance(suites, list) or not suites:
        return ["Registry must contain a non-empty 'suites' list."]

    seen_ids: set[str] = set()
    registered_targets: set[str] = set()

    for idx, suite in enumerate(suites):
        if not isinstance(suite, dict):
            errors.append(f"Suite at index {idx} must be an object.")
            continue
        missing = sorted(REQUIRED_FIELDS - set(suite.keys()))
        if missing:
            errors.append(f"Suite {suite.get('id', idx)} missing fields: {', '.join(missing)}")
            continue

        sid = suite["id"]
        if not isinstance(sid, str) or not sid.strip():
            errors.append(f"Suite at index {idx} has empty id.")
        elif sid in seen_ids:
            errors.append(f"Duplicate suite id: {sid}")
        seen_ids.add(sid)

        if suite["phase"] not in VALID_PHASES:
            errors.append(f"Suite {sid} has invalid phase '{suite['phase']}'.")
        if suite["profile"] not in VALID_PROFILES:
            errors.append(f"Suite {sid} has invalid profile '{suite['profile']}'.")
        if suite["category"] not in VALID_CATEGORIES:
            errors.append(f"Suite {sid} has invalid category '{suite['category']}'.")
        if not isinstance(suite["targets"], list) or not suite["targets"]:
            errors.append(f"Suite {sid} must specify non-empty 'targets' list.")
        else:
            for t in suite["targets"]:
                registered_targets.add(t)
        if not isinstance(suite["command"], str) or not suite["command"].strip():
            errors.append(f"Suite {sid} must specify a non-empty 'command'.")
        if not isinstance(suite["timeout_seconds"], int) or suite["timeout_seconds"] <= 0:
            errors.append(f"Suite {sid} must specify positive integer 'timeout_seconds'.")

    rules = data.get("discovery_rules", {})
    ignored = set(rules.get("ignored_targets", []))
    for pattern in rules.get("workspace_globs", []) + rules.get("test_globs", []):
        for match in sorted(glob.glob(str(repo_root / pattern))):
            p = Path(match)
            if not p.is_dir():
                continue
            rel = p.relative_to(repo_root).as_posix()
            if rel in ignored:
                continue
            if rel not in registered_targets:
                errors.append(
                    f"Unregistered target directory '{rel}'. Register a CI suite targeting '{rel}' "
                    f"or add it to discovery_rules.ignored_targets with justification."
                )

    ignored_files = set(rules.get("ignored_test_files", []))
    suite_commands_and_paths = [
        (s.get("command", ""), s.get("paths", []))
        for s in suites
        if isinstance(s, dict)
    ]
    for pattern in rules.get("test_file_globs", []):
        for match in sorted(glob.glob(str(repo_root / pattern))):
            p = Path(match)
            if not p.is_file():
                continue
            rel = p.relative_to(repo_root).as_posix()
            if rel in ignored_files:
                continue
            referenced = any(
                rel in cmd or any(rel == pat for pat in paths)
                for cmd, paths in suite_commands_and_paths
            )
            if not referenced:
                errors.append(
                    f"Unregistered test file '{rel}'. Reference '{rel}' in a suite's 'command' or explicit 'paths' "
                    f"in scripts/ci/registry.json (or add to discovery_rules.ignored_test_files)."
                )

    return errors


def match_any_glob(filepath: str, patterns: list[str]) -> bool:
    for pat in patterns:
        if pat.endswith("/**"):
            prefix = pat[:-3].rstrip("/")
            if filepath == prefix or filepath.startswith(prefix + "/"):
                return True
        if fnmatch.fnmatch(filepath, pat):
            return True
    return False


def get_changed_files(repo_root: Path) -> list[str]:
    base_ref = os.environ.get("CI_BASE_REF", "").strip()
    changed: set[str] = set()
    diff_cmd = ["git", "-C", str(repo_root), "diff", "--name-only"]
    if base_ref:
        diff_cmd.append(f"{base_ref}...HEAD")
    else:
        diff_cmd.append("HEAD")
    res = subprocess.run(diff_cmd, capture_output=True, text=True, check=False)
    if res.returncode == 0:
        for line in res.stdout.splitlines():
            if line.strip():
                changed.add(line.strip())

    status_res = subprocess.run(
        ["git", "-C", str(repo_root), "status", "--porcelain"],
        capture_output=True,
        text=True,
        check=False,
    )
    if status_res.returncode == 0:
        for line in status_res.stdout.splitlines():
            if len(line) > 3:
                path_part = line[3:].strip()
                if " -> " in path_part:
                    path_part = path_part.split(" -> ", 1)[1]
                changed.add(path_part)
    return sorted(changed)


def select_suites(
    suites: list[dict[str, Any]],
    *,
    profile: str | None = None,
    phase: str | None = None,
    suite_ids: list[str] | None = None,
    changed_files: list[str] | None = None,
) -> tuple[list[dict[str, Any]], list[tuple[dict[str, Any], str]]]:
    enabled = [s for s in suites if s.get("enabled", True)]
    selected: list[dict[str, Any]] = []
    skipped: list[tuple[dict[str, Any], str]] = []

    if suite_ids:
        wanted = set(suite_ids)
        by_id = {s["id"]: s for s in enabled}
        unknown = sorted(wanted - set(by_id.keys()))
        if unknown:
            raise ValueError(f"Unknown or disabled suite id(s): {', '.join(unknown)}")
        for s in enabled:
            if s["id"] in wanted:
                selected.append(s)
            else:
                skipped.append((s, "not in --suite filter"))
        return selected, skipped

    if phase:
        if phase not in VALID_PHASES:
            raise ValueError(f"Invalid phase '{phase}'. Expected A-L, all, or node.")
        for s in enabled:
            if s["phase"] == phase or s["phase"] == "all":
                selected.append(s)
            else:
                skipped.append((s, f"phase={s['phase']} (requested {phase})"))
        return selected, skipped

    if changed_files is not None:
        for s in enabled:
            if not s["mandatory_pr"]:
                skipped.append((s, "extended/non-mandatory suite"))
                continue
            if s["phase"] == "all" or any(
                match_any_glob(f, s["paths"]) for f in changed_files
            ):
                selected.append(s)
            else:
                skipped.append((s, "no matching changed files"))
        return selected, skipped

    target_profile = profile or "pr"
    for s in enabled:
        if target_profile == "fast":
            if s["profile"] == "fast":
                selected.append(s)
            else:
                skipped.append((s, f"profile={s['profile']} skipped in fast mode"))
        elif target_profile == "pr":
            if s["mandatory_pr"]:
                selected.append(s)
            else:
                skipped.append((s, "extended suite (run make ci-extended)"))
        elif target_profile == "extended":
            if s["mandatory_pr"] or s["profile"] == "extended":
                selected.append(s)
            else:
                skipped.append((s, "not in extended profile"))
    return selected, skipped


def docker_running() -> bool:
    if not shutil.which("docker"):
        return False
    res = subprocess.run(["docker", "info"], capture_output=True, check=False)
    return res.returncode == 0


def run_suite(suite: dict[str, Any], repo_root: Path) -> tuple[bool, float, int]:
    sid = suite["id"]
    print(f"\n==> [{sid}] ({suite['phase']} / {suite['category']}) {suite['description']}")
    print(f"    cmd: {suite['command']}")
    env = os.environ.copy()
    for k, v in suite.get("env", {}).items():
        env[k] = str(v)

    start = time.monotonic()
    try:
        proc = subprocess.run(
            suite["command"],
            shell=True,
            cwd=str(repo_root),
            env=env,
            timeout=suite["timeout_seconds"],
            check=False,
        )
        elapsed = time.monotonic() - start
        return proc.returncode == 0, elapsed, proc.returncode
    except subprocess.TimeoutExpired:
        elapsed = time.monotonic() - start
        print(f"ERROR: Suite '{sid}' timed out after {suite['timeout_seconds']}s.", file=sys.stderr)
        return False, elapsed, 124


def print_status(data: dict[str, Any], repo_root: Path) -> int:
    print("NST-Events Canonical CI Status")
    print(f"Repository: {repo_root}")
    tools = [
        ("go", ["go", "version"]),
        ("node", ["node", "--version"]),
        ("pnpm", ["pnpm", "--version"]),
        ("docker", ["docker", "--version"]),
        ("actionlint", ["actionlint", "-version"]),
        ("act", ["act", "--version"]),
        ("python3", ["python3", "--version"]),
    ]
    print("\nToolchains:")
    for name, cmd in tools:
        if shutil.which(cmd[0]):
            out = subprocess.run(cmd, capture_output=True, text=True, check=False)
            ver = (out.stdout or out.stderr).strip().splitlines()[0] if (out.stdout or out.stderr).strip() else "installed"
            print(f"  - {name}: {ver}")
        else:
            print(f"  - {name}: NOT INSTALLED")
    print(f"  - docker daemon: {'RUNNING' if docker_running() else 'NOT RUNNING'}")

    suites = data["suites"]
    print(f"\nRegistered CI Suites ({len(suites)} total):")
    for s in suites:
        req = "PR-mandatory" if s["mandatory_pr"] else "extended"
        dkr = "docker" if s["requires_docker"] else "host"
        print(f"  - {s['id']:<28} phase={s['phase']:<4} profile={s['profile']:<8} {req:<12} [{dkr}]")
    return 0


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="NST-Events Canonical CI Runner")
    parser.add_argument("--registry", type=Path, default=DEFAULT_REGISTRY)
    parser.add_argument("--verify-registry", action="store_true")
    parser.add_argument("--status", action="store_true")
    parser.add_argument("--profile", choices=["fast", "pr", "extended"])
    parser.add_argument("--phase", help="Run suites for migration phase A-L, all, or node")
    parser.add_argument("--allow-empty", action="store_true", help="Allow --phase with no phase-specific suites")
    parser.add_argument("--changed", action="store_true", help="Run PR suites matching changed files")
    parser.add_argument("--suite", help="Comma-separated suite IDs to run")
    parser.add_argument("--repo-root", type=Path, default=REPO_ROOT)
    args = parser.parse_args(argv)

    data = load_registry(args.registry)
    errors = validate_registry(data, args.repo_root)
    if args.verify_registry:
        if errors:
            for e in errors:
                print(f"REGISTRY ERROR: {e}", file=sys.stderr)
            return 1
        print(f"Registry verified: {len(data['suites'])} suites, all workspace/test targets covered.")
        return 0

    if args.status:
        return print_status(data, args.repo_root)

    if errors:
        for e in errors:
            print(f"REGISTRY ERROR: {e}", file=sys.stderr)
        return 1

    changed_files = get_changed_files(args.repo_root) if args.changed else None
    suite_ids = [s.strip() for s in args.suite.split(",") if s.strip()] if args.suite else None

    try:
        selected, skipped = select_suites(
            data["suites"],
            profile=args.profile,
            phase=args.phase,
            suite_ids=suite_ids,
            changed_files=changed_files,
        )
    except ValueError as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        return 2

    if args.phase:
        phase_specific = [s for s in selected if s["phase"] == args.phase]
        if not phase_specific:
            if not args.allow_empty:
                print(
                    f"ERROR: Phase {args.phase} has no configured phase-specific CI suites in {args.registry.name}.\n"
                    f"Register phase-{args.phase} suites in scripts/ci/registry.json, or pass --allow-empty "
                    f"to run only the {len(selected)} shared prerequisite suite(s).",
                    file=sys.stderr,
                )
                return 3
            print(
                f"NOTE: Phase {args.phase} has no phase-specific suites (--allow-empty). "
                f"Running {len(selected)} shared prerequisite suite(s)."
            )
        if skipped:
            print(f"Phase {args.phase} skipped suites ({len(skipped)}):")
            for s, reason in skipped:
                print(f"  - SKIP {s['id']}: {reason}")

    if args.profile == "fast" and skipped:
        print("NOTE: Fast mode is NOT equivalent to the full PR gate. Skipped suites:")
        for s, reason in skipped:
            print(f"  - SKIP {s['id']}: {reason}")

    if args.changed:
        print(f"Changed files detected ({len(changed_files or [])}): {', '.join(changed_files or ['(none)'])}")
        for s, reason in skipped:
            print(f"  - SKIP {s['id']}: {reason}")

    needs_docker = any(s["requires_docker"] for s in selected)
    started_services = False
    external_services = os.environ.get("CI_EXTERNAL_SERVICES", "0") == "1"

    def cleanup_handler(_signum: int, _frame: Any) -> None:
        if started_services and not external_services:
            subprocess.run([str(args.repo_root / "scripts" / "ci" / "services.sh"), "down"], check=False)
        sys.exit(130)

    signal.signal(signal.SIGINT, cleanup_handler)
    signal.signal(signal.SIGTERM, cleanup_handler)

    if needs_docker and not external_services and not docker_running():
        docker_suites = [s["id"] for s in selected if s["requires_docker"]]
        print(
            "ERROR: Docker daemon is not running, but selected suites require Docker services:\n"
            f"  {', '.join(docker_suites)}\n"
            "Start Docker Desktop / dockerd, or run 'make ci-local-fast' for host-only checks.",
            file=sys.stderr,
        )
        return 1

    results: list[tuple[str, bool, float, int]] = []
    try:
        if needs_docker and not external_services:
            started_services = True
        for suite in selected:
            ok, elapsed, rc = run_suite(suite, args.repo_root)
            results.append((suite["id"], ok, elapsed, rc))
    finally:
        if started_services and not external_services:
            subprocess.run([str(args.repo_root / "scripts" / "ci" / "services.sh"), "down"], check=False)

    print("\n" + "=" * 72)
    print("CI EXECUTION SUMMARY")
    print("=" * 72)
    failed = 0
    for sid, ok, elapsed, rc in results:
        status = "PASS" if ok else f"FAIL (exit={rc})"
        if not ok:
            failed += 1
        print(f"  {status:<16} {sid:<32} {elapsed:6.2f}s")
    if skipped and args.profile != "pr":
        print(f"  Skipped: {len(skipped)} suite(s)")
    print("=" * 72)

    return 1 if failed > 0 else 0


if __name__ == "__main__":
    sys.exit(main())

