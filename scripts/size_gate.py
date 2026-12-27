#!/usr/bin/env python3
"""Measure and benchmark Mila UI Wasm sizes against recorded baselines.

Growth beyond a profile's review threshold is reported as a warning so
reviewers can judge it. Forbidden dependency paths and missing budget
entries still fail.
"""

import argparse
from collections import deque
import json
import math
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

sys.dont_write_bytecode = True
import wasm_build

ROOT = wasm_build.ROOT
BUDGET_PATH = ROOT / "scripts/size_budget.json"
PROBE_ROOT = ROOT / "scripts/testdata/sizeprobe"
CEILING_BUFFER_RATIO = 1.02

PROFILES = {
    "probe_core": {
        "kind": "external_probe",
        "source": PROBE_ROOT / "probe_core/main.go",
        "default_v1_target_bytes": int(8.5 * 1024 * 1024),
    },
    "probe_workspace": {
        "kind": "external_probe",
        "source": PROBE_ROOT / "probe_workspace/main.go",
        "default_v1_target_bytes": 8053104,
    },
    "gallery": {
        "kind": "repo_target",
        "target": "./cmd/gallery",
        "default_v1_target_bytes": 20 * 1024 * 1024,
    },
}

PROFILE_GROUPS = {
    "probe": ("probe_core", "probe_workspace"),
    "gallery": ("gallery",),
    "all": ("probe_core", "probe_workspace", "gallery"),
    "probe_core": ("probe_core",),
    "probe_workspace": ("probe_workspace",),
}

ALLOC_BENCHMARKS = (
    (
        "./tests/table",
        "^(?:BenchmarkTableUnadoptedScroll|BenchmarkPaginationRepeatedRender)$",
        (
            "BenchmarkTableUnadoptedScroll",
            "BenchmarkPaginationRepeatedRender",
        ),
    ),
    (
        "./tests/picker",
        "^BenchmarkMultiSelectOpenPopupSelection$",
        (
            "BenchmarkMultiSelectOpenPopupSelection/inline/128",
            "BenchmarkMultiSelectOpenPopupSelection/inline/256",
            "BenchmarkMultiSelectOpenPopupSelection/inline/257",
            "BenchmarkMultiSelectOpenPopupSelection/popup-search/128",
            "BenchmarkMultiSelectOpenPopupSelection/popup-search/256",
            "BenchmarkMultiSelectOpenPopupSelection/popup-search/257",
        ),
    ),
)

EXPECTED_ALLOC_BENCHMARKS = tuple(
    name for _, _, names in ALLOC_BENCHMARKS for name in names
)
DEFAULT_ALLOC_BENCHTIME = "128x"

_CPU_SUFFIX_RE = re.compile(r"-[1-9][0-9]*$")
_NORMAL_GO_LINE_RE = re.compile(
    r"^(?:(?:goos|goarch|pkg|cpu|testing):(?:[ \t]|$)|PASS$|ok[ \t]|=== (?:RUN|PAUSE|CONT)[ \t]|--- (?:PASS|SKIP|BENCH):)"
)
_FAIL_GO_LINE_RE = re.compile(r"^(?:FAIL(?:[ \t]|$)|--- FAIL:)")
_INT_RE = re.compile(r"^[0-9]+$")
_NUMBER_RE = re.compile(r"^[0-9]+(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?$")
_METRIC_UNITS = {
    "ns/op": "ns_per_op",
    "B/op": "bytes_per_op",
    "allocs/op": "allocs_per_op",
}


def parse_go_mod_versions(go_mod_text):
    """Extract the Go version and pinned MyGo SDK version from go.mod."""
    go_match = re.search(r"^go\s+(\S+)$", go_mod_text, re.M)
    mygo_match = re.search(
        r"^[ \t]*(?:require[ \t]+)?github\.com/egoist/mygo[ \t]+(v\S+)[ \t]*(?://.*)?$",
        go_mod_text,
        re.M,
    )
    if not go_match:
        raise RuntimeError("go.mod must declare a Go version")
    if not mygo_match:
        raise RuntimeError("go.mod must pin github.com/egoist/mygo")
    return go_match.group(1), mygo_match.group(1)


def relative_replace_target(repo_root, work_dir):
    """Compute a portable relative replace path so BuildInfo has no absolute host path."""
    try:
        rel = os.path.relpath(str(repo_root), str(work_dir))
    except ValueError:
        return Path(repo_root).as_posix()
    posix = Path(rel).as_posix()
    if not posix.startswith((".", "/")):
        posix = "./" + posix
    return posix


def prepare_external_probe_module(work_dir, profile_name, source_path, repo_root=ROOT):
    """Stage an external consumer module importing only public Mila UI packages."""
    go_version, mygo_version = parse_go_mod_versions((repo_root / "go.mod").read_text(encoding="utf-8"))
    replace_target = relative_replace_target(repo_root, work_dir)
    (work_dir / "go.mod").write_text(
        f"module example.test/mila-ui-sizeprobe\n\n"
        f"go {go_version}\n\n"
        f"require (\n"
        f"\tgithub.com/mira-lake/mila-ui v0.0.0\n"
        f"\tgithub.com/egoist/mygo {mygo_version}\n"
        f")\n\n"
        f'replace github.com/mira-lake/mila-ui => "{replace_target}"\n',
        encoding="utf-8",
    )
    go_sum = repo_root / "go.sum"
    if go_sum.is_file():
        shutil.copyfile(go_sum, work_dir / "go.sum")
    probe_dir = work_dir / profile_name
    probe_dir.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(source_path, probe_dir / "main.go")
    return f"./{profile_name}"


def forbidden_chain(dump, patterns):
    """Find a shortest path from the Go linker's synthetic root to a forbidden symbol."""
    if not isinstance(patterns, list) or not all(isinstance(p, str) and p for p in patterns):
        raise ValueError("forbidden_symbols must be a list of nonempty regular expressions")
    try:
        forbidden = [re.compile(pattern) for pattern in patterns]
    except re.error as error:
        raise ValueError(f"invalid forbidden_symbols pattern: {error}") from error

    edges = {}
    for number, line in enumerate(dump.splitlines(), 1):
        if not line.strip() or line.startswith("# "):
            continue
        source, sep, target = line.partition(" -> ")
        # Anonymous debug records can point at type information.
        if not source and target.startswith("go:info."):
            continue
        if not sep or not source.strip() or not target.strip():
            raise ValueError(f"malformed -dumpdep line {number}: {line!r}")
        edges.setdefault(source, []).append(target)
    if "_" not in edges:
        raise ValueError("missing -dumpdep root")

    pending = deque(["_"])
    previous = {"_": None}
    while pending:
        source = pending.popleft()
        for symbol in edges.get(source, ()):
            if symbol in previous:
                continue
            previous[symbol] = source
            # The linker coalesces identical function metadata across unrelated
            # functions. Its chosen name does not imply the function is linked.
            if not symbol.endswith((".arginfo1", ".opendefer")) and any(p.search(symbol) for p in forbidden):
                chain = []
                while symbol is not None:
                    chain.append(symbol)
                    symbol = previous[symbol]
                return chain[::-1]
            pending.append(symbol)
    return []


def build_profile(profile_name, *, mode="selective", include_brotli=False, repo_root=ROOT,
                  runner=subprocess.run, forbidden_symbols=None):
    """Build one size-gate profile to Wasm, verify module paths, and measure bytes."""
    spec = PROFILES[profile_name]
    with tempfile.TemporaryDirectory(prefix=f"mila-size-{profile_name}-", dir=os.environ.get("TMPDIR")) as tmp:
        work = Path(tmp)
        output = work / f"{profile_name}.wasm"
        if spec["kind"] == "external_probe":
            target = prepare_external_probe_module(work, profile_name, spec["source"], repo_root=repo_root)
            cwd, mod_mode = work, "mod"
        else:
            target, cwd, mod_mode = spec["target"], repo_root, "readonly"
        wasm = wasm_build.build_wasm(
            target, output, cwd=cwd, mode=mode, mod_mode=mod_mode, runner=runner,
        )
        if forbidden_symbols is not None:
            # -dumpdep changes the build ID and gzip size even with -s -w.
            args = wasm_build.wasm_build_args(
                target, work / "deps.wasm", mode=mode, mod_mode=mod_mode,
                extra_flags=("-ldflags=-s -w -dumpdep",),
            )
            result = runner(args, cwd=cwd, env=wasm_build.wasm_build_env(), check=True,
                            stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
            chain = forbidden_chain(result.stdout, forbidden_symbols)
            if chain:
                raise RuntimeError(f"{profile_name}: forbidden symbol reached: {' -> '.join(chain)}")
    metrics = wasm_build.measure_wasm(wasm, include_brotli=include_brotli)
    metrics["profile"] = profile_name
    metrics["mode"] = mode
    return metrics


def load_budget(path=BUDGET_PATH):
    """Load scripts/size_budget.json if present, else return a clean skeleton."""
    if not path.is_file():
        return {
            "schema_version": 1,
            "budget_metric": "gzip6_bytes",
            "mode": "selective",
            "ceiling_buffer_ratio": CEILING_BUFFER_RATIO,
            "selective_noinline_packages": list(wasm_build.SELECTIVE_NOINLINE_PACKAGES),
            "selective_inline_overrides": list(wasm_build.SELECTIVE_INLINE_OVERRIDES),
            "profiles": {},
        }
    return json.loads(path.read_text(encoding="utf-8"))


def save_budget(budget, path=BUDGET_PATH):
    path.write_text(json.dumps(budget, indent=2) + "\n", encoding="utf-8")


def ceiling_for_bytes(measured_bytes, ratio=CEILING_BUFFER_RATIO):
    return int(math.ceil(measured_bytes * ratio))


def evaluate_profile(metrics, budget_entry):
    """Compare one measured profile against its baseline, review threshold and v1 target.

    Exceeding the review threshold is a warning, not a failure. Only a missing
    budget entry fails here; forbidden symbols fail while building.
    """
    gzip6 = metrics["gzip6_bytes"]
    entry = dict(budget_entry or {})
    ceiling = entry.get("current_ceiling_bytes")
    target = entry.get("v1_target_bytes")
    baseline = entry.get("measured_gzip6_bytes")
    if ceiling is None:
        status = "missing_budget"
    elif gzip6 > ceiling:
        status = "over_threshold"
    else:
        status = "ok"
    return {
        **metrics,
        "current_ceiling_bytes": ceiling,
        "v1_target_bytes": target,
        "baseline_gzip6_bytes": baseline,
        "growth_bytes": (gzip6 - baseline) if baseline is not None else None,
        "ceiling_headroom_bytes": (ceiling - gzip6) if ceiling is not None else None,
        "delta_to_v1_target_bytes": (gzip6 - target) if target is not None else None,
        "passed": status != "missing_budget",
        "status": status,
    }


def normalize_benchmark_name(name):
    """Strip one trailing Go CPU count suffix (-N, N >= 1) from a benchmark name."""
    return _CPU_SUFFIX_RE.sub("", name)


def parse_benchmark_output(text, *, source=None):
    """Parse `go test -bench -benchmem` output lines into structured metrics."""
    parsed = {}
    for lineno, raw_line in enumerate(text.splitlines(), 1):
        line = raw_line.strip()
        if not line:
            continue
        loc = f"{source} line {lineno}" if source else f"line {lineno}"
        if _FAIL_GO_LINE_RE.match(line):
            raise ValueError(f"{loc}: benchmark output reported failure: {line!r}")
        if _NORMAL_GO_LINE_RE.match(line):
            continue
        tokens = re.split(r"[ \t]+", line)
        if not (line.startswith("Benchmark") or any(t in _METRIC_UNITS or t.endswith("/op") for t in tokens)):
            continue
        raw_name = tokens[0]
        if not raw_name.startswith("Benchmark") or raw_name == "Benchmark":
            raise ValueError(f"{loc}: invalid benchmark name {raw_name!r}")
        if len(tokens) < 2 or not _INT_RE.match(tokens[1]) or int(tokens[1]) < 1:
            raise ValueError(f"{loc}: invalid iteration count for {raw_name!r}: {line!r}")
        rest = tokens[2:]
        if not rest or len(rest) % 2 != 0:
            raise ValueError(f"{loc}: malformed metrics for {raw_name!r}: {line!r}")
        metrics = {"iterations": int(tokens[1])}
        for idx in range(0, len(rest), 2):
            val_str, unit = rest[idx], rest[idx + 1]
            field = _METRIC_UNITS.get(unit)
            if field is None:
                raise ValueError(f"{loc}: unsupported metric unit {unit!r} for {raw_name!r}")
            if field in metrics:
                raise ValueError(f"{loc}: duplicate metric unit {unit!r} for {raw_name!r}")
            if not _NUMBER_RE.match(val_str):
                raise ValueError(f"{loc}: invalid {unit} value {val_str!r} for {raw_name!r}")
            val = float(val_str)
            if not math.isfinite(val) or val < 0:
                raise ValueError(f"{loc}: invalid {unit} value {val_str!r} for {raw_name!r}")
            metrics[field] = val
        missing = [u for u, f in _METRIC_UNITS.items() if f not in metrics]
        if missing:
            raise ValueError(f"{loc}: missing required metric(s) {', '.join(missing)} for {raw_name!r}")
        name = normalize_benchmark_name(raw_name)
        if name in parsed:
            raise ValueError(f"{loc}: duplicate benchmark {name!r} (raw {raw_name!r})")
        parsed[name] = metrics
    return parsed


def _metric_error(side, name, metrics):
    if not isinstance(metrics, dict):
        return f"{side} ({name}): metrics must be a dict"
    iters = metrics.get("iterations")
    if isinstance(iters, bool) or not isinstance(iters, int) or iters < 1:
        return f"{side} ({name}): invalid iterations {iters!r}"
    for unit, field in _METRIC_UNITS.items():
        val = metrics.get(field)
        if isinstance(val, bool) or not isinstance(val, (int, float)):
            return f"{side} ({name}): invalid or missing {unit} ({val!r})"
        if not math.isfinite(val) or val < 0 or math.copysign(1.0, val) < 0:
            return f"{side} ({name}): invalid {unit} value {val!r}"
    return None


def compare_alloc_benchmarks(default_results, selective_results, expected=None):
    """Compare allocs/op between default and selective -l js/wasm benchmarks."""
    errors = []
    default_names = set(default_results)
    selective_names = set(selective_results)
    expected_set = set(expected) if expected is not None else None
    missing_expected = []
    unexpected = []

    if expected_set is not None:
        if not expected_set:
            errors.append("expected benchmark list must not be empty")
        missing_default = sorted(expected_set - default_names)
        missing_selective = sorted(expected_set - selective_names)
        extra_default = sorted(default_names - expected_set)
        extra_selective = sorted(selective_names - expected_set)
        missing_expected = sorted(set(missing_default) | set(missing_selective))
        unexpected = sorted(set(extra_default) | set(extra_selective))
        errors.extend(f"default: missing expected benchmark {n!r}" for n in missing_default)
        errors.extend(f"selective: missing expected benchmark {n!r}" for n in missing_selective)
        errors.extend(f"default: unexpected benchmark {n!r}" for n in extra_default)
        errors.extend(f"selective: unexpected benchmark {n!r}" for n in extra_selective)
    else:
        if not (default_names | selective_names):
            errors.append("no benchmark results to compare")
        errors.extend(f"selective: missing benchmark {n!r}" for n in sorted(default_names - selective_names))
        errors.extend(f"default: missing benchmark {n!r}" for n in sorted(selective_names - default_names))

    rows = []
    for name in sorted(default_names | selective_names | (expected_set or set())):
        base = default_results.get(name)
        sel = selective_results.get(name)
        if base is None or sel is None:
            rows.append({
                "name": name,
                "allocs_delta": None,
                "passed": False,
                "error": f"{name}: missing benchmark result",
            })
            continue
        err = _metric_error("default", name, base) or _metric_error("selective", name, sel)
        if err is not None:
            errors.append(err)
            rows.append({
                "name": name,
                "allocs_delta": None,
                "passed": False,
                "error": err,
            })
            continue

        delta = float(sel["allocs_per_op"]) - float(base["allocs_per_op"])
        ok = delta <= 0 and (expected_set is None or name in expected_set)
        if delta > 0:
            errors.append(
                f"{name}: selective allocs/op ({sel['allocs_per_op']}) "
                f"exceeded default ({base['allocs_per_op']}), delta={delta}"
            )
        rows.append({
            "name": name,
            "default_iterations": base["iterations"],
            "selective_iterations": sel["iterations"],
            "default_allocs_per_op": float(base["allocs_per_op"]),
            "selective_allocs_per_op": float(sel["allocs_per_op"]),
            "allocs_delta": delta,
            "default_bytes_per_op": float(base["bytes_per_op"]),
            "selective_bytes_per_op": float(sel["bytes_per_op"]),
            "default_ns_per_op": float(base["ns_per_op"]),
            "selective_ns_per_op": float(sel["ns_per_op"]),
            "passed": ok,
        })

    result = {
        "passed": bool(rows) and not errors and all(r["passed"] for r in rows),
        "benchmarks": rows,
        "errors": errors,
    }
    if missing_expected:
        result["missing_expected"] = missing_expected
    if unexpected:
        result["unexpected_benchmarks"] = unexpected
    return result


def run_alloc_benchmarks(*, benchtime=DEFAULT_ALLOC_BENCHTIME, repo_root=ROOT):
    """Run js/wasm allocation benchmarks under default vs selective -l using Node."""
    if not shutil.which("node"):
        raise RuntimeError("Node.js is required for --bench-allocs js/wasm benchmarks")
    env = wasm_build.wasm_build_env(os.environ)
    env["GOMAXPROCS"] = "1"
    wasm_build.validate_goflags(env)
    fixed = int(benchtime[:-1]) if re.fullmatch(r"[0-9]+x", benchtime) else None
    goroot = subprocess.check_output(
        ["go", "env", "GOROOT"], cwd=repo_root, env=env, text=True
    ).strip()
    wasm_exec = str(Path(goroot) / "lib/wasm/go_js_wasm_exec")
    results_by_mode = {}
    for mode in ("default", "selective"):
        combined = {}
        seen_pkg = {}
        for pkg, pattern, names in ALLOC_BENCHMARKS:
            cmd = [
                "go",
                "test",
                "-run=^$",
                f"-bench={pattern}",
                f"-benchtime={benchtime}",
                "-benchmem",
                "-count=1",
                f"-exec={wasm_exec}",
            ]
            if mode == "selective":
                cmd.extend(wasm_build.selective_gcflags())
            cmd.append(pkg)
            proc = subprocess.run(
                cmd,
                cwd=repo_root,
                env=env,
                capture_output=True,
                text=True,
                check=True,
            )
            parsed = parse_benchmark_output(proc.stdout, source=f"{mode} {pkg}")
            for name, metrics in parsed.items():
                if name in combined:
                    raise ValueError(
                        f"{mode} {pkg}: duplicate benchmark {name!r} (previously seen in {seen_pkg[name]})"
                    )
                if name not in names:
                    raise ValueError(f"{mode} {pkg}: unexpected benchmark {name!r}")
                if fixed is not None and metrics["iterations"] != fixed:
                    raise ValueError(
                        f"{mode} {pkg} {name}: expected {fixed} iterations, got {metrics['iterations']}"
                    )
                seen_pkg[name] = pkg
                combined[name] = metrics
        results_by_mode[mode] = combined
    return compare_alloc_benchmarks(
        results_by_mode["default"],
        results_by_mode["selective"],
        expected=EXPECTED_ALLOC_BENCHMARKS,
    )


def format_mib(num_bytes):
    if num_bytes is None:
        return "n/a"
    return f"{num_bytes / (1024 * 1024):.2f} MiB"


def update_budget_entries(budget, measured_results):
    """Record measurements as the new baselines and reset review thresholds around them."""
    budget["schema_version"] = 1
    budget["budget_metric"] = "gzip6_bytes"
    budget["mode"] = "selective"
    budget["ceiling_buffer_ratio"] = CEILING_BUFFER_RATIO
    budget["selective_noinline_packages"] = list(wasm_build.SELECTIVE_NOINLINE_PACKAGES)
    budget["selective_inline_overrides"] = list(wasm_build.SELECTIVE_INLINE_OVERRIDES)
    profiles = budget.setdefault("profiles", {})
    for name, metrics in measured_results.items():
        existing = profiles.get(name, {})
        gzip6 = metrics["gzip6_bytes"]
        ceiling = ceiling_for_bytes(gzip6)
        default_target = PROFILES[name]["default_v1_target_bytes"]
        profiles[name] = {
            **existing,
            "measured_raw_bytes": metrics["raw_bytes"],
            "measured_gzip6_bytes": gzip6,
            "current_ceiling_bytes": ceiling,
            "v1_target_bytes": existing.get("v1_target_bytes", default_target),
        }
    return budget


def parse_args(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--profile",
        choices=tuple(PROFILE_GROUPS),
        default="all",
        help="profile or group to build and check (default: all)",
    )
    parser.add_argument(
        "--mode",
        choices=wasm_build.VALID_MODES,
        default="selective",
        help="Wasm compilation inlining mode (default: selective)",
    )
    parser.add_argument(
        "--budget",
        type=Path,
        default=BUDGET_PATH,
        help="path to size_budget.json",
    )
    parser.add_argument(
        "--check-wasm",
        type=Path,
        default=None,
        help="read-only budget check against an existing gallery .wasm binary without rebuilding (requires --profile gallery; incompatible with --bench-allocs and --update-baseline)",
    )
    parser.add_argument("--json", action="store_true", help="emit structured JSON output")
    parser.add_argument("--report-brotli", action="store_true", help="also report Brotli-11 size if available")
    parser.add_argument(
        "--update-baseline",
        action="store_true",
        help="record measurements as baselines with a 2%% review threshold in size_budget.json",
    )
    parser.add_argument(
        "--bench-allocs",
        action="store_true",
        help="run Node js/wasm allocation benchmarks comparing default vs selective -l",
    )
    parser.add_argument(
        "--benchtime",
        default=DEFAULT_ALLOC_BENCHTIME,
        help=f"Go -benchtime value for --bench-allocs (default: {DEFAULT_ALLOC_BENCHTIME})",
    )
    return parser.parse_args(argv)


def measure_existing_profile(profile_name, wasm_path, *, mode="selective", include_brotli=False):
    """Measure an already-built Wasm artifact for one concrete profile without recompiling."""
    wasm_bytes = Path(wasm_path).read_bytes()
    metrics = wasm_build.measure_wasm(wasm_bytes, include_brotli=include_brotli)
    metrics["profile"] = profile_name
    metrics["mode"] = mode
    return metrics


def main(argv=None):
    args = parse_args(argv)
    if args.check_wasm is not None:
        if args.bench_allocs:
            raise ValueError("--check-wasm cannot be combined with --bench-allocs")
        if args.update_baseline:
            raise ValueError("--check-wasm cannot be combined with --update-baseline")
        if PROFILE_GROUPS[args.profile] != ("gallery",):
            raise ValueError("--check-wasm only supports read-only measurement of --profile gallery")
    else:
        owned = wasm_build.ensure_build_job(__file__, argv)
        if owned is not None:
            return owned

    if args.bench_allocs:
        try:
            bench_report = run_alloc_benchmarks(benchtime=args.benchtime)
        except (OSError, RuntimeError, ValueError, subprocess.CalledProcessError) as error:
            message = str(error)
            if isinstance(error, subprocess.CalledProcessError):
                details = (error.stderr or error.stdout or "").strip()
                if details:
                    message += "\n" + details
            bench_report = {"passed": False, "benchmarks": [], "errors": [message]}
        if args.json:
            print(json.dumps(bench_report, indent=2, allow_nan=False))
        else:
            for row in bench_report["benchmarks"]:
                status = "PASS" if row["passed"] else "FAIL"
                print(
                    f"[{status}] {row['name']}: "
                    f"default={row.get('default_allocs_per_op')} allocs/op "
                    f"(iters={row.get('default_iterations')}), "
                    f"selective={row.get('selective_allocs_per_op')} allocs/op "
                    f"(iters={row.get('selective_iterations')}, delta={row.get('allocs_delta')})"
                )
            for err in bench_report.get("errors", []):
                print(f"[ERROR] {err}", file=sys.stderr)
        return 0 if bench_report["passed"] else 1

    budget = load_budget(args.budget)
    selected = PROFILE_GROUPS[args.profile]
    measured = {}
    if args.check_wasm is not None:
        name = selected[0]
        entry = budget.get("profiles", {}).get(name)
        if entry and entry.get("forbidden_symbols"):
            raise ValueError(f"--check-wasm cannot validate forbidden_symbols for profile {name}")
        if not args.check_wasm.is_file():
            raise RuntimeError(f"--check-wasm file not found: {args.check_wasm}")
        measured[name] = measure_existing_profile(
            name,
            args.check_wasm,
            mode=args.mode,
            include_brotli=args.report_brotli,
        )
    else:
        for name in selected:
            measured[name] = build_profile(
                name,
                mode=args.mode,
                include_brotli=args.report_brotli,
                forbidden_symbols=budget.get("profiles", {}).get(name, {}).get("forbidden_symbols"),
            )

    if args.update_baseline:
        if args.mode != "selective":
            raise RuntimeError("--update-baseline requires --mode selective")
        budget = update_budget_entries(budget, measured)
        save_budget(budget, args.budget)

    evaluations = {}
    all_passed = True
    for name in selected:
        entry = budget.get("profiles", {}).get(name)
        ev = evaluate_profile(measured[name], entry)
        evaluations[name] = ev
        if not ev["passed"]:
            all_passed = False

    payload = {
        "mode": args.mode,
        "budget_metric": "gzip6_bytes",
        "brotli_backend": wasm_build.brotli_backend() if args.report_brotli else None,
        "passed": all_passed,
        "profiles": evaluations,
    }

    if args.json:
        print(json.dumps(payload, indent=2))
    else:
        for name, ev in evaluations.items():
            status = {"ok": "PASS", "over_threshold": "WARN"}.get(ev["status"], "FAIL")
            growth = "n/a" if ev["growth_bytes"] is None else f"{ev['growth_bytes']:+d} B"
            line = (
                f"[{status}] {name} ({ev['mode']}): "
                f"raw={format_mib(ev['raw_bytes'])} ({ev['raw_bytes']} B), "
                f"gzip6={format_mib(ev['gzip6_bytes'])} ({ev['gzip6_bytes']} B), "
                f"growth={growth}, "
                f"threshold={format_mib(ev['current_ceiling_bytes'])}, "
                f"v1_target={format_mib(ev['v1_target_bytes'])}"
            )
            if args.report_brotli:
                line += f", brotli={format_mib(ev.get('brotli_bytes'))}"
            print(line)
    return 0 if all_passed else 1


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (RuntimeError, ValueError, subprocess.CalledProcessError) as error:
        sys.exit(str(error))
