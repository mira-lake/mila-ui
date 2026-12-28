#!/usr/bin/env python3
"""On-demand / nightly short-run Go fuzz smoke runner.

Discovers Fuzz* tests across the repository (or specified Go package patterns)
and executes each target via scripts/build_job.py with a bounded fuzztime while
honoring MILA_BUILD_PROCS concurrency limits.
"""

from __future__ import annotations

import argparse
import contextlib
from dataclasses import dataclass
import os
from pathlib import Path
import re
import shlex
import subprocess
import sys
import time

sys.dont_write_bytecode = True

ROOT = Path(__file__).resolve().parents[1]
BUILD_JOB = ROOT / "scripts" / "build_job.py"

DEFAULT_FUZZTIME = "2s"
DEFAULT_PACKAGES = ("./...", "./cmd/gallery/...", "./internal/gallery/...", "./internal/galleryfont/...", "./tests/...")
MAX_INT64 = (1 << 63) - 1

# Go time.ParseDuration unit multipliers in nanoseconds.
_DURATION_UNIT_NS = {
    "ns": 1,
    "us": 1_000,
    "µs": 1_000,
    "μs": 1_000,
    "ms": 1_000_000,
    "s": 1_000_000_000,
    "m": 60 * 1_000_000_000,
    "h": 3600 * 1_000_000_000,
}

# Go duration syntax (without leading sign) or positive iteration count like 50x.
_DURATION_TOKEN_RE = re.compile(r"([0-9]+(?:\.[0-9]*)?|\.[0-9]+)(ns|us|µs|μs|ms|s|m|h)")
_ITER_COUNT_RE = re.compile(r"^[1-9][0-9]*x$")
_POS_INT_RE = re.compile(r"^0*[1-9][0-9]*$")

# Conservative static pre-filter so whole-repo discovery avoids compiling packages
# that declare no Fuzz* tests before confirming names with `go test -list`.
_FUNC_FUZZ_RE = re.compile(r"^\s*func\s+(Fuzz[A-Za-z0-9_]*)\s*\(", re.MULTILINE)
_FUZZ_NAME_RE = re.compile(r"^Fuzz[A-Za-z0-9_]*$")
_LIST_PKG_LINE_RE = re.compile(r"^(?:ok|\?|FAIL)\s+(\S+)(?:\s|$)")
_FAILING_CORPUS_RE = re.compile(r"Failing input written to\s+(\S+)")
_SUBTEST_CORPUS_RE = re.compile(r"--- FAIL:\s+(Fuzz[A-Za-z0-9_]*)/([^\s(]+)")


@dataclass(frozen=True)
class PackageInfo:
    import_path: str
    directory: Path
    rel_dir: str
    test_files: tuple[str, ...]


@dataclass(frozen=True)
class FuzzTarget:
    package: str
    display_package: str
    name: str
    directory: Path | None = None
    rel_dir: str = ""

    @property
    def label(self) -> str:
        return f"{self.display_package}/{self.name}"


def validate_fuzztime(value: str) -> str:
    """Validate a Go -fuzztime value (1ns..int64 max duration or 1x..int64 max count)."""
    text = value.strip()
    if not text:
        raise ValueError("--fuzztime must not be empty")
    if _ITER_COUNT_RE.fullmatch(text):
        count = int(text[:-1])
        if count < 1 or count > MAX_INT64:
            raise ValueError(
                f"invalid --fuzztime iteration count: {value!r} (must be between 1x and {MAX_INT64}x)"
            )
        return text

    pos = 0
    total_ns = 0
    for match in _DURATION_TOKEN_RE.finditer(text):
        if match.start() != pos:
            raise ValueError(f"invalid --fuzztime value: {value!r}")
        num_str, unit = match.group(1), match.group(2)
        unit_ns = _DURATION_UNIT_NS[unit]
        whole, _, frac = num_str.partition(".")
        part_ns = (int(whole) * unit_ns) if whole else 0
        if frac:
            # Match Go time.ParseDuration: fractional nanoseconds truncate toward zero.
            part_ns += (int(frac) * unit_ns) // (10 ** len(frac))
        if part_ns > MAX_INT64 or total_ns + part_ns > MAX_INT64:
            raise ValueError(
                f"invalid --fuzztime duration: {value!r} (exceeds int64 nanosecond limit)"
            )
        total_ns += part_ns
        pos = match.end()
    if pos != len(text) or total_ns < 1:
        raise ValueError(
            f"invalid --fuzztime value: {value!r} (must be 1ns..{MAX_INT64}ns duration or 1x..{MAX_INT64}x count)"
        )
    return text


def validate_limit(value: int | None) -> int | None:
    if value is None:
        return None
    if value < 1:
        raise ValueError(f"--limit must be a positive integer, got {value}")
    return value


def parse_build_procs_cap(env: dict[str, str] | os._Environ[str]) -> int | None:
    """Parse optional MILA_BUILD_PROCS positive-integer cap from env."""
    raw = env.get("MILA_BUILD_PROCS", "").strip()
    if not raw:
        return None
    if not _POS_INT_RE.fullmatch(raw):
        raise ValueError(f"MILA_BUILD_PROCS must be a positive integer, got {raw!r}")
    return int(raw)


def validate_package_pattern(pattern: str, source: str = "package pattern") -> str:
    stripped = pattern.strip()
    if not stripped:
        raise ValueError(f"{source} must not be empty")
    if stripped.startswith("-"):
        raise ValueError(f"{source} must not start with '-': {stripped!r}")
    return stripped


def normalize_packages(flag_packages: list[str] | None, positional: list[str] | None) -> list[str]:
    """Combine --packages values (repeatable or comma-separated) and positional patterns."""
    raw_items: list[str] = []
    for entry in flag_packages or []:
        parts = entry.split(",")
        for part in parts:
            raw_items.append(validate_package_pattern(part, source="--packages entry"))
    for entry in positional or []:
        raw_items.append(validate_package_pattern(entry, source="package pattern"))

    if not raw_items:
        return list(DEFAULT_PACKAGES)

    deduped: list[str] = []
    seen: set[str] = set()
    for item in raw_items:
        if item not in seen:
            seen.add(item)
            deduped.append(item)
    return deduped


def format_display_package(import_path: str, directory: Path | None, root: Path = ROOT) -> str:
    if directory is not None:
        try:
            rel = directory.resolve().relative_to(root.resolve()).as_posix()
            return "." if rel == "." else f"./{rel}"
        except ValueError:
            pass
    return import_path


def build_job_command(
    go_args: list[str],
    *,
    python_exe: str = sys.executable,
    build_job_script: Path = BUILD_JOB,
) -> list[str]:
    return [python_exe, str(build_job_script), "--", *go_args]


def build_list_command(
    packages: list[str],
    *,
    python_exe: str = sys.executable,
    build_job_script: Path = BUILD_JOB,
) -> list[str]:
    return build_job_command(
        ["go", "test", "-list", "^Fuzz", *packages],
        python_exe=python_exe,
        build_job_script=build_job_script,
    )


def build_fuzz_command(
    target: FuzzTarget,
    fuzztime: str,
    *,
    parallel: int | None = None,
    python_exe: str = sys.executable,
    build_job_script: Path = BUILD_JOB,
) -> list[str]:
    go_args = [
        "go",
        "test",
        "-run=^$",
        f"-fuzz=^{re.escape(target.name)}$",
        f"-fuzztime={fuzztime}",
    ]
    if parallel is not None:
        go_args.append(f"-parallel={parallel}")
    go_args.append(target.package)
    return build_job_command(
        go_args,
        python_exe=python_exe,
        build_job_script=build_job_script,
    )


def parse_go_list_packages(output: str, root: Path = ROOT) -> list[PackageInfo]:
    """Parse tab-separated `go list` output into PackageInfo entries."""
    packages: list[PackageInfo] = []
    resolved_root = root.resolve()
    for line in output.splitlines():
        if not line.strip():
            continue
        fields = line.split("\t")
        if len(fields) < 4:
            continue
        import_path = fields[0].strip()
        directory = Path(fields[1].strip())
        test_names = [
            name.strip()
            for col in (fields[2], fields[3])
            for name in col.split(",")
            if name.strip()
        ]
        try:
            rel_dir = directory.resolve().relative_to(resolved_root).as_posix()
        except ValueError:
            rel_dir = directory.as_posix()
        packages.append(
            PackageInfo(
                import_path=import_path,
                directory=directory,
                rel_dir=rel_dir,
                test_files=tuple(test_names),
            )
        )
    return packages


def package_declares_fuzz(pkg: PackageInfo) -> bool:
    """Return True if any Go test file in pkg appears to declare a Fuzz* function."""
    for filename in pkg.test_files:
        path = pkg.directory / filename
        try:
            content = path.read_text(encoding="utf-8", errors="replace")
        except OSError:
            continue
        if _FUNC_FUZZ_RE.search(content):
            return True
    return False


def parse_go_test_list(
    output: str,
    pkg_map: dict[str, PackageInfo] | None = None,
    *,
    fallback_package: str | None = None,
    root: Path = ROOT,
) -> list[FuzzTarget]:
    """Parse `go test -list '^Fuzz'` output into deterministic FuzzTarget entries."""
    discovered: list[FuzzTarget] = []
    pending_names: list[str] = []
    pkg_map = pkg_map or {}

    def flush_package(import_path: str) -> None:
        nonlocal pending_names
        if not pending_names:
            return
        info = pkg_map.get(import_path)
        directory = info.directory if info is not None else None
        rel_dir = info.rel_dir if info is not None else ""
        display = format_display_package(import_path, directory, root=root)
        for name in sorted(set(pending_names)):
            discovered.append(
                FuzzTarget(
                    package=import_path,
                    display_package=display,
                    name=name,
                    directory=directory,
                    rel_dir=rel_dir,
                )
            )
        pending_names = []

    for raw_line in output.splitlines():
        line = raw_line.strip()
        if not line:
            continue
        if _FUZZ_NAME_RE.fullmatch(line):
            pending_names.append(line)
            continue
        pkg_match = _LIST_PKG_LINE_RE.match(line)
        if pkg_match:
            flush_package(pkg_match.group(1))

    if pending_names:
        if fallback_package:
            flush_package(fallback_package)
        else:
            raise ValueError(
                f"unattributed Fuzz* output without package terminator: {', '.join(pending_names)}"
            )

    discovered.sort(key=lambda t: (t.display_package, t.name))
    return discovered


def extract_corpus_paths(output: str, target: FuzzTarget, root: Path = ROOT) -> list[str]:
    """Extract failing corpus file path(s) from Go fuzz output."""
    paths: list[str] = []
    seen: set[str] = set()

    def add_path(raw: str) -> None:
        candidate = raw.strip()
        if not candidate:
            return
        if target.rel_dir and not Path(candidate).is_absolute():
            prefix = f"{target.rel_dir.rstrip('/')}/"
            if not candidate.startswith(prefix) and target.rel_dir != ".":
                candidate = f"{prefix}{candidate}"
        if candidate not in seen:
            seen.add(candidate)
            paths.append(candidate)

    for match in _FAILING_CORPUS_RE.finditer(output):
        add_path(match.group(1))

    if not paths and target.directory is not None:
        for match in _SUBTEST_CORPUS_RE.finditer(output):
            fuzz_name, corpus_id = match.group(1), match.group(2)
            if fuzz_name != target.name:
                continue
            disk_path = target.directory / "testdata" / "fuzz" / fuzz_name / corpus_id
            if disk_path.is_file():
                try:
                    rel = disk_path.resolve().relative_to(root.resolve()).as_posix()
                except ValueError:
                    rel = disk_path.as_posix()
                if rel not in seen:
                    seen.add(rel)
                    paths.append(rel)

    return paths


class DiscoveryError(RuntimeError):
    def __init__(self, message: str, returncode: int = 1):
        super().__init__(message)
        self.returncode = returncode or 1


def discover_fuzz_targets(
    patterns: list[str],
    *,
    root: Path = ROOT,
    env: dict[str, str] | None = None,
    runner=subprocess.run,
    python_exe: str = sys.executable,
    build_job_script: Path | None = None,
) -> list[FuzzTarget]:
    """Discover Fuzz* tests for Go package patterns via `go list` + `go test -list`."""
    validated_patterns = [validate_package_pattern(pat) for pat in patterns]
    job_script = build_job_script if build_job_script is not None else root / "scripts" / "build_job.py"
    list_fmt = '{{.ImportPath}}\t{{.Dir}}\t{{join .TestGoFiles ","}}\t{{join .XTestGoFiles ","}}'
    go_list_cmd = build_job_command(
        ["go", "list", "-f", list_fmt, "--", *validated_patterns],
        python_exe=python_exe,
        build_job_script=job_script,
    )
    list_proc = runner(
        go_list_cmd,
        cwd=root,
        env=env,
        capture_output=True,
        text=True,
    )
    if list_proc.returncode != 0:
        detail = (list_proc.stderr or list_proc.stdout or "").strip()
        raise DiscoveryError(
            f"go list failed (exit {list_proc.returncode}): {detail}",
            returncode=list_proc.returncode,
        )

    pkg_infos = parse_go_list_packages(list_proc.stdout, root=root)
    candidates = [pkg for pkg in pkg_infos if package_declares_fuzz(pkg)]
    if not candidates:
        return []

    pkg_map = {pkg.import_path: pkg for pkg in candidates}
    candidate_paths = [pkg.import_path for pkg in candidates]
    test_list_cmd = build_list_command(
        candidate_paths,
        python_exe=python_exe,
        build_job_script=job_script,
    )
    test_list_proc = runner(
        test_list_cmd,
        cwd=root,
        env=env,
        capture_output=True,
        text=True,
    )
    if test_list_proc.returncode != 0:
        detail = (test_list_proc.stderr or test_list_proc.stdout or "").strip()
        raise DiscoveryError(
            f"go test -list '^Fuzz' failed (exit {test_list_proc.returncode}): {detail}",
            returncode=test_list_proc.returncode,
        )

    fallback = candidate_paths[0] if len(candidate_paths) == 1 else None
    return parse_go_test_list(test_list_proc.stdout, pkg_map, fallback_package=fallback, root=root)


def tail_lines(text: str, max_lines: int = 30) -> str:
    lines = [line for line in text.splitlines() if line.strip()]
    if len(lines) <= max_lines:
        return "\n".join(lines)
    return "\n".join(lines[-max_lines:])


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="fuzz-smoke.py",
        description="Discover and short-run Go Fuzz* targets through scripts/build_job.py.",
    )
    parser.add_argument(
        "--fuzztime",
        default=DEFAULT_FUZZTIME,
        help=f"Per-target Go -fuzztime duration or iteration count (default: {DEFAULT_FUZZTIME}).",
    )
    parser.add_argument(
        "--packages",
        action="append",
        default=None,
        help="Go package pattern(s) to scan (repeatable or comma-separated; defaults to all workspace modules).",
    )
    parser.add_argument(
        "--dry-run",
        action="store_true",
        help="Print discovered Fuzz* targets and planned commands without executing fuzzing.",
    )
    parser.add_argument(
        "--limit",
        type=int,
        default=None,
        help="Optional maximum number of discovered Fuzz* targets to run.",
    )
    parser.add_argument(
        "--fail-fast",
        action="store_true",
        help="Stop immediately on the first failing fuzz target.",
    )
    parser.add_argument(
        "targets",
        nargs="*",
        help="Optional positional Go package patterns (merged with --packages).",
    )
    return parser


def main(
    argv: list[str] | None = None,
    *,
    root: Path = ROOT,
    env: dict[str, str] | None = None,
    runner=subprocess.run,
    out=None,
    err=None,
) -> int:
    stdout = out if out is not None else sys.stdout
    stderr = err if err is not None else sys.stderr
    run_env = dict(os.environ if env is None else env)

    parser = build_parser()
    try:
        with contextlib.redirect_stdout(stdout), contextlib.redirect_stderr(stderr):
            args = parser.parse_args(argv)
        fuzztime = validate_fuzztime(args.fuzztime)
        limit = validate_limit(args.limit)
        packages = normalize_packages(args.packages, args.targets)
        procs_cap = parse_build_procs_cap(run_env)
    except SystemExit as exc:
        return int(exc.code) if isinstance(exc.code, int) else 1
    except ValueError as exc:
        print(f"error: {exc}", file=stderr, flush=True)
        return 2

    job_script = root / "scripts" / "build_job.py"
    try:
        targets = discover_fuzz_targets(
            packages,
            root=root,
            env=run_env,
            runner=runner,
            build_job_script=job_script,
        )
    except DiscoveryError as exc:
        print(f"error: {exc}", file=stderr, flush=True)
        return exc.returncode
    except ValueError as exc:
        print(f"error: {exc}", file=stderr, flush=True)
        return 1

    if limit is not None:
        targets = targets[:limit]

    if not targets:
        print(f"No Fuzz* targets found for {', '.join(packages)}", file=stdout, flush=True)
        return 0

    if args.dry_run:
        print(
            f"[dry-run] {len(targets)} Fuzz* target(s) (fuzztime={fuzztime}, "
            f"MILA_BUILD_PROCS={procs_cap if procs_cap is not None else 'default'}):",
            file=stdout,
            flush=True,
        )
        for target in targets:
            cmd = build_fuzz_command(target, fuzztime, parallel=procs_cap, build_job_script=job_script)
            print(f"  {target.label}: {shlex.join(cmd)}", file=stdout, flush=True)
        return 0

    started = time.monotonic()
    passed = 0
    failures: list[tuple[FuzzTarget, int, list[str]]] = []

    print(
        f"Running {len(targets)} Fuzz* target(s) (fuzztime={fuzztime}, "
        f"MILA_BUILD_PROCS={procs_cap if procs_cap is not None else 'default'})",
        file=stdout,
        flush=True,
    )

    for idx, target in enumerate(targets, 1):
        cmd = build_fuzz_command(target, fuzztime, parallel=procs_cap, build_job_script=job_script)
        t0 = time.monotonic()
        proc = runner(
            cmd,
            cwd=root,
            env=run_env,
            capture_output=True,
            text=True,
        )
        elapsed = time.monotonic() - t0
        combined = "\n".join(part for part in (proc.stdout, proc.stderr) if part)
        if proc.returncode == 0:
            passed += 1
            print(f"[{idx}/{len(targets)}] PASS {target.label} ({elapsed:.2f}s)", file=stdout, flush=True)
            continue

        corpus_paths = extract_corpus_paths(combined, target, root=root)
        failures.append((target, proc.returncode, corpus_paths))
        corpus_desc = ", ".join(corpus_paths) if corpus_paths else "(none written)"
        print(
            f"[{idx}/{len(targets)}] FAIL {target.label} (exit {proc.returncode}, {elapsed:.2f}s)\n"
            f"  corpus: {corpus_desc}",
            file=stderr,
            flush=True,
        )
        snippet = tail_lines(combined)
        if snippet:
            for line in snippet.splitlines():
                print(f"  | {line}", file=stderr, flush=True)
        if args.fail_fast:
            break

    total_elapsed = time.monotonic() - started
    ran = passed + len(failures)
    if failures:
        print(
            f"Summary: {passed}/{ran} passed, {len(failures)} failed in {total_elapsed:.2f}s",
            file=stderr,
            flush=True,
        )
        for target, code, corpus_paths in failures:
            corpus_desc = ", ".join(corpus_paths) if corpus_paths else "(none written)"
            print(f"  FAILED {target.label} (exit {code}) corpus={corpus_desc}", file=stderr, flush=True)
        return failures[0][1] or 1

    print(f"Summary: {passed}/{ran} Fuzz* target(s) passed in {total_elapsed:.2f}s", file=stdout, flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
