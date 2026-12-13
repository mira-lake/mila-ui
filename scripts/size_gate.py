#!/usr/bin/env python3
"""Measure, enforce, and benchmark Mila UI Wasm size budgets."""

import argparse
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
        "default_v1_target_bytes": int(14.0 * 1024 * 1024),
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
    ("./tests/table", "^(?:BenchmarkTableUnadoptedScroll|BenchmarkPaginationRepeatedRender)$", ("BenchmarkTableUnadoptedScroll", "BenchmarkPaginationRepeatedRender")),
    ("./tests/picker", "^BenchmarkMultiSelectOpenPopupSelection$", ("BenchmarkMultiSelectOpenPopupSelection",)),
)

_BENCH_LINE_RE = re.compile(
    r"^(Benchmark\S+)\s+(\d+)\s+([0-9.]+)\s+ns/op"
    r"(?:\s+([0-9.]+)\s+B/op)?"
    r"(?:\s+([0-9.]+)\s+allocs/op)?\s*$"
)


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


def build_profile(profile_name, *, mode="selective", include_brotli=False, repo_root=ROOT, runner=subprocess.run):
    """Build one size-gate profile to Wasm, verify module paths, and measure bytes."""
    spec = PROFILES[profile_name]
    with tempfile.TemporaryDirectory(prefix=f"mila-size-{profile_name}-", dir=os.environ.get("TMPDIR")) as tmp:
        work = Path(tmp)
        output = work / f"{profile_name}.wasm"
        if spec["kind"] == "external_probe":
            target = prepare_external_probe_module(work, profile_name, spec["source"], repo_root=repo_root)
            wasm = wasm_build.build_wasm(
                target,
                output,
                cwd=work,
                mode=mode,
                mod_mode="mod",
                check_paths=True,
                runner=runner,
            )
        else:
            wasm = wasm_build.build_wasm(
                spec["target"],
                output,
                cwd=repo_root,
                mode=mode,
                mod_mode="readonly",
                check_paths=True,
                runner=runner,
            )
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
    """Compare one measured profile against its ratchet ceiling and v1 target."""
    gzip6 = metrics["gzip6_bytes"]
    entry = dict(budget_entry or {})
    ceiling = entry.get("current_ceiling_bytes")
    target = entry.get("v1_target_bytes")
    if ceiling is None:
        passed = False
        status = "missing_budget"
    elif gzip6 > ceiling:
        passed = False
        status = "exceeded_ceiling"
    else:
        passed = True
        status = "ok"
    return {
        **metrics,
        "current_ceiling_bytes": ceiling,
        "v1_target_bytes": target,
        "ceiling_headroom_bytes": (ceiling - gzip6) if ceiling is not None else None,
        "delta_to_v1_target_bytes": (gzip6 - target) if target is not None else None,
        "passed": passed,
        "status": status,
    }


def parse_benchmark_output(text):
    """Parse `go test -bench -benchmem` output lines into structured metrics."""
    parsed = {}
    for raw_line in text.splitlines():
        line = raw_line.strip()
        match = _BENCH_LINE_RE.match(line)
        if not match:
            continue
        name = match.group(1)
        parsed[name] = {
            "iterations": int(match.group(2)),
            "ns_per_op": float(match.group(3)),
            "bytes_per_op": float(match.group(4)) if match.group(4) is not None else None,
            "allocs_per_op": float(match.group(5)) if match.group(5) is not None else None,
        }
    return parsed


def compare_alloc_benchmarks(default_results, selective_results, expected=None):
    """Compare allocs/op between default and selective -l js/wasm benchmarks."""
    rows = []
    all_names = sorted(set(default_results) | set(selective_results))
    passed = bool(all_names)
    missing_expected = []
    if expected:
        for prefix in expected:
            if not any(n == prefix or n.startswith(prefix + "-") or n.startswith(prefix + "/") for n in all_names):
                missing_expected.append(prefix)
                passed = False
    for name in all_names:
        base = default_results.get(name)
        sel = selective_results.get(name)
        if (
            base is None
            or sel is None
            or base.get("allocs_per_op") is None
            or sel.get("allocs_per_op") is None
        ):
            passed = False
            rows.append({
                "name": name,
                "default": base,
                "selective": sel,
                "allocs_delta": None,
                "passed": False,
            })
            continue
        delta = sel["allocs_per_op"] - base["allocs_per_op"]
        ok = delta <= 0
        if not ok:
            passed = False
        rows.append({
            "name": name,
            "default_allocs_per_op": base["allocs_per_op"],
            "selective_allocs_per_op": sel["allocs_per_op"],
            "allocs_delta": delta,
            "default_bytes_per_op": base["bytes_per_op"],
            "selective_bytes_per_op": sel["bytes_per_op"],
            "default_ns_per_op": base["ns_per_op"],
            "selective_ns_per_op": sel["ns_per_op"],
            "passed": ok,
        })
    result = {"passed": passed, "benchmarks": rows}
    if missing_expected:
        result["missing_expected"] = missing_expected
    return result


def run_alloc_benchmarks(*, benchtime="300ms", repo_root=ROOT):
    """Run js/wasm allocation benchmarks under default vs selective -l using Node."""
    if not shutil.which("node"):
        raise RuntimeError("Node.js is required for --bench-allocs js/wasm benchmarks")
    env = wasm_build.wasm_build_env(os.environ)
    env["GOMAXPROCS"] = "1"
    goroot = subprocess.check_output(
        ["go", "env", "GOROOT"], cwd=repo_root, env=env, text=True
    ).strip()
    wasm_exec = str(Path(goroot) / "lib/wasm/go_js_wasm_exec")
    results_by_mode = {}
    expected = []
    for _, _, names in ALLOC_BENCHMARKS:
        expected.extend(names)
    for mode in ("default", "selective"):
        combined = {}
        for pkg, pattern, _ in ALLOC_BENCHMARKS:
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
            combined.update(parse_benchmark_output(proc.stdout))
        results_by_mode[mode] = combined
    return compare_alloc_benchmarks(results_by_mode["default"], results_by_mode["selective"], expected=expected)


def format_mib(num_bytes):
    if num_bytes is None:
        return "n/a"
    return f"{num_bytes / (1024 * 1024):.2f} MiB"


def update_budget_entries(budget, measured_results):
    """Update current baseline and 2% ceiling entries while keeping v1 targets."""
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
        default_target = PROFILES[name]["default_v1_target_bytes"]
        if name == "probe_workspace" and "v1_target_bytes" not in existing:
            # Target ~15% reduction from initial workspace probe baseline when not already set.
            default_target = int(math.floor(gzip6 * 0.85))
        profiles[name] = {
            "measured_raw_bytes": metrics["raw_bytes"],
            "measured_gzip6_bytes": gzip6,
            "current_ceiling_bytes": ceiling_for_bytes(gzip6),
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
    parser.add_argument("--json", action="store_true", help="emit structured JSON output")
    parser.add_argument("--report-brotli", action="store_true", help="also report Brotli-11 size if available")
    parser.add_argument(
        "--update-baseline",
        action="store_true",
        help="write measured bytes and 2%% ratchet ceilings into size_budget.json",
    )
    parser.add_argument(
        "--bench-allocs",
        action="store_true",
        help="run Node js/wasm allocation benchmarks comparing default vs selective -l",
    )
    parser.add_argument(
        "--benchtime",
        default="300ms",
        help="Go -benchtime value for --bench-allocs (default: 300ms)",
    )
    return parser.parse_args(argv)


def main(argv=None):
    args = parse_args(argv)
    owned = wasm_build.ensure_build_job(__file__, argv)
    if owned is not None:
        return owned

    if args.bench_allocs:
        bench_report = run_alloc_benchmarks(benchtime=args.benchtime)
        if args.json:
            print(json.dumps(bench_report, indent=2))
        else:
            for row in bench_report["benchmarks"]:
                status = "PASS" if row["passed"] else "FAIL"
                print(
                    f"[{status}] {row['name']}: "
                    f"default={row.get('default_allocs_per_op')} allocs/op, "
                    f"selective={row.get('selective_allocs_per_op')} allocs/op "
                    f"(delta={row.get('allocs_delta')})"
                )
        return 0 if bench_report["passed"] else 1

    budget = load_budget(args.budget)
    selected = PROFILE_GROUPS[args.profile]
    measured = {}
    for name in selected:
        measured[name] = build_profile(
            name,
            mode=args.mode,
            include_brotli=args.report_brotli,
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
            status = "PASS" if ev["passed"] else "FAIL"
            line = (
                f"[{status}] {name} ({ev['mode']}): "
                f"raw={format_mib(ev['raw_bytes'])} ({ev['raw_bytes']} B), "
                f"gzip6={format_mib(ev['gzip6_bytes'])} ({ev['gzip6_bytes']} B), "
                f"ceiling={format_mib(ev['current_ceiling_bytes'])}, "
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
