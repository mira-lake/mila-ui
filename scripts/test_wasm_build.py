"""Unit tests for wasm_build.py, size_gate.py, and check-hygiene.py."""

import gzip
import importlib.util
import io
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.dont_write_bytecode = True

SCRIPTS_DIR = Path(__file__).resolve().parent
if str(SCRIPTS_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPTS_DIR))

import wasm_build
import size_gate


def load_script(module_name, filename):
    spec = importlib.util.spec_from_file_location(module_name, SCRIPTS_DIR / filename)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


hygiene = load_script("check_hygiene", "check-hygiene.py")


class WasmBuildTest(unittest.TestCase):
    def test_selective_gcflags_excludes_hot_kernels_and_orders_overrides_last(self):
        flags = wasm_build.selective_gcflags()
        self.assertIn("-gcflags=github.com/mira-lake/mila-ui/...=-l", flags)
        self.assertIn("-gcflags=github.com/egoist/mygo/ui/markdown=-l", flags)
        self.assertIn("-gcflags=github.com/egoist/mygo/ui/editor=-l", flags)
        for hot_pkg in (
            "github.com/egoist/mygo/ui",
            "github.com/egoist/mygo/internal/reactive",
            "github.com/egoist/mygo/internal/scene",
            "github.com/egoist/mygo/internal/raster",
            "github.com/egoist/mygo/style",
        ):
            self.assertNotIn(f"-gcflags={hot_pkg}=-l", flags)
        wildcard_idx = flags.index("-gcflags=github.com/mira-lake/mila-ui/...=-l")
        for override in wasm_build.SELECTIVE_INLINE_OVERRIDES:
            override_flag = f"-gcflags={override}="
            self.assertIn(override_flag, flags)
            self.assertGreater(flags.index(override_flag), wildcard_idx)

    def test_wasm_build_args_modes_and_validation(self):
        default_args = wasm_build.wasm_build_args("./cmd/gallery", "out.wasm", mode="default")
        self.assertEqual(default_args[:2], ["go", "build"])
        self.assertIn("-mod=readonly", default_args)
        self.assertIn("-trimpath", default_args)
        self.assertIn("-tags=mygo_noinspector", default_args)
        self.assertIn("-ldflags=-s -w", default_args)
        self.assertFalse(any(a.startswith("-gcflags=") for a in default_args))
        self.assertEqual(default_args[-3:], ["-o", "out.wasm", "./cmd/gallery"])

        selective_args = wasm_build.wasm_build_args("./probe", "p.wasm", mode="selective", mod_mode="mod")
        self.assertIn("-mod=mod", selective_args)
        self.assertTrue(any(a.startswith("-gcflags=") for a in selective_args))

        with self.assertRaises(ValueError):
            wasm_build.wasm_build_args("./cmd/gallery", "out.wasm", mode="unknown")

    def test_validate_goflags_rejects_overrides(self):
        wasm_build.validate_goflags({"GOFLAGS": "-trimpath -p=2"})
        for bad in ("-modfile=alt.mod", "--overlay=alt.json"):
            with self.subTest(bad=bad), self.assertRaisesRegex(RuntimeError, "modfile"):
                wasm_build.validate_goflags({"GOFLAGS": bad})

    def test_check_wasm_module_paths(self):
        wasm_build.check_wasm_module_paths(b"dep\tgithub.com/egoist/mygo\tv1.0.0\n=>\t../repo\t(devel)\n")
        for leaked in (b"/Users/alice/repo", b"/home/dev/repo", rb"C:\Users\dev\repo", rb"\\server\share"):
            with self.subTest(leaked=leaked), self.assertRaisesRegex(RuntimeError, "absolute replacement"):
                wasm_build.check_wasm_module_paths(b"dep\n=>\t" + leaked + b"\t(devel)\n")

    def test_deterministic_gzip6_and_optional_brotli(self):
        payload = b"mila-ui-wasm-payload" * 32
        first = wasm_build.compress_gzip(payload)
        second = wasm_build.compress_gzip(payload, level=6)
        self.assertEqual(first, second)
        self.assertEqual(first, gzip.compress(payload, compresslevel=6, mtime=0))

        with patch.dict(sys.modules, {"brotli": None}), patch.object(wasm_build.shutil, "which", return_value=None):
            self.assertIsNone(wasm_build.compress_brotli(payload))
            metrics = wasm_build.measure_wasm(payload, include_brotli=True)
            self.assertEqual(metrics["raw_bytes"], len(payload))
            self.assertEqual(metrics["gzip6_bytes"], len(first))
            self.assertIsNone(metrics["brotli_bytes"])
            self.assertFalse(metrics["brotli_available"])

        fake_cli_result = subprocess.CompletedProcess(["brotli"], 0, stdout=b"compressed-br", stderr=b"")
        with (
            patch.dict(sys.modules, {"brotli": None}),
            patch.object(wasm_build.shutil, "which", return_value="/usr/bin/brotli"),
            patch.object(wasm_build.subprocess, "run", return_value=fake_cli_result) as run_mock,
        ):
            br = wasm_build.compress_brotli(payload, quality=11)
            self.assertEqual(br, b"compressed-br")
            run_mock.assert_called_once()
            self.assertEqual(run_mock.call_args.args[0], ["/usr/bin/brotli", "-q", "11", "-c"])

        failed_cli = subprocess.CompletedProcess(["brotli"], 2, stdout=b"", stderr=b"broken")
        with (
            patch.dict(sys.modules, {"brotli": None}),
            patch.object(wasm_build.shutil, "which", return_value="/usr/bin/brotli"),
            patch.object(wasm_build.subprocess, "run", return_value=failed_cli),
        ):
            self.assertIsNone(wasm_build.compress_brotli(payload, quality=11))

    def test_build_wasm_invokes_runner_and_checks_paths(self):
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp) / "app.wasm"

            def fake_run(args, *, cwd, env, check):
                self.assertEqual((env["GOOS"], env["GOARCH"], env["CGO_ENABLED"], env["GOWORK"]), ("js", "wasm", "0", "off"))
                self.assertTrue(check)
                out.write_bytes(b"clean-wasm")

            data = wasm_build.build_wasm("./cmd/gallery", out, cwd=Path(tmp), env={}, runner=fake_run)
            self.assertEqual(data, b"clean-wasm")

            for bad in ("-modfile=alt.mod", "--overlay=alt.json"):
                with self.subTest(bad=bad), self.assertRaisesRegex(RuntimeError, "modfile"):
                    wasm_build.build_wasm("./cmd/gallery", out, cwd=Path(tmp), env={"GOFLAGS": bad}, runner=lambda *a, **k: self.fail("should not run"))

            def write_leaked(args, *, cwd, env, check):
                out.write_bytes(b"dep\n=>\t/tmp/host/repo\t(devel)\n")

            with self.assertRaisesRegex(RuntimeError, "absolute replacement"):
                wasm_build.build_wasm("./cmd/gallery", out, cwd=Path(tmp), env={}, runner=write_leaked)

    def test_test_wasm_and_cli_reuse_canonical_flags_and_propagate_errors(self):
        calls = []

        def fake_run(args, *, cwd, env, check, capture_output=False, text=False):
            calls.append((args, env))
            if args == ["go", "env", "GOROOT"]:
                return subprocess.CompletedProcess(args, 0, stdout="/toolchain\n", stderr="")
            return subprocess.CompletedProcess(args, 0, stdout="", stderr="")

        wasm_build.test_wasm("./cmd/gallery", cwd=Path("/tmp"), env={"GOFLAGS": "-p=2"}, runner=fake_run)
        test_args, test_env = calls[1]
        self.assertEqual(
            (test_env["GOOS"], test_env["GOARCH"], test_env["CGO_ENABLED"], test_env["GOWORK"], test_env["GOMAXPROCS"]),
            ("js", "wasm", "0", "off", "1"),
        )
        canonical_flags = wasm_build.wasm_build_args("./cmd/gallery", "out.wasm")[2:-3]
        self.assertEqual(test_args, ["go", "test", *canonical_flags, "-count=1", "-exec=/toolchain/lib/wasm/go_js_wasm_exec", "./cmd/gallery"])

        with self.assertRaisesRegex(RuntimeError, "modfile"):
            wasm_build.test_wasm("./cmd/gallery", cwd=Path("/tmp"), env={"GOFLAGS": "-overlay=x.json"}, runner=fake_run)

        with patch.object(wasm_build, "build_wasm", side_effect=subprocess.CalledProcessError(7, ["go", "build"])):
            self.assertEqual(wasm_build.main(["build", "-o", "g.wasm", "./cmd/gallery"]), 7)
        with patch.object(wasm_build, "build_wasm", side_effect=RuntimeError("leaked path")), patch("sys.stderr", new_callable=io.StringIO) as err:
            self.assertEqual(wasm_build.main(["build", "-o", "g.wasm", "./cmd/gallery"]), 1)
            self.assertIn("leaked path", err.getvalue())
        with patch.object(wasm_build, "test_wasm", side_effect=subprocess.CalledProcessError(9, ["go", "test"])):
            self.assertEqual(wasm_build.main(["test", "./cmd/gallery"]), 9)


class SizeGateTest(unittest.TestCase):
    def test_prepare_external_probe_module_uses_relative_replace(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp) / "repo"
            work = Path(tmp) / "work"
            root.mkdir()
            work.mkdir()
            (root / "go.mod").write_text(
                "module github.com/mira-lake/mila-ui\n\ngo 1.27.4\n\nrequire github.com/egoist/mygo v1.0.0-beta.14\n",
                encoding="utf-8",
            )
            (root / "go.sum").write_text("sum-line\n", encoding="utf-8")
            src = root / "probe.go"
            src.write_text("package main\nfunc main() {}\n", encoding="utf-8")

            target = size_gate.prepare_external_probe_module(work, "probe_core", src, repo_root=root)
            self.assertEqual(target, "./probe_core")
            go_mod = (work / "go.mod").read_text(encoding="utf-8")
            self.assertIn("module example.test/mila-ui-sizeprobe", go_mod)
            self.assertIn('replace github.com/mira-lake/mila-ui => "../repo"', go_mod)
            self.assertTrue((work / "probe_core/main.go").is_file())
            self.assertTrue((work / "go.sum").is_file())

    def test_forbidden_chain_finds_shortest_reachable_match(self):
        dump = """# example.test/probe
long -> middle
middle -> ui.(*virtual[string,string]).layout
middle -> long
_ -> long
_ -> short
short -> ui.(*virtual[string,string]).layout
"""
        symbol = "ui.(*virtual[string,string]).layout"
        patterns = [r"missing", r"ui\.\(\*virtual\["]
        self.assertEqual(size_gate.forbidden_chain(dump, patterns), ["_", "short", symbol])

    def test_forbidden_chain_ignores_unreachable_symbols_and_shared_argument_metadata(self):
        dump = """_ -> main.main
main.main -> go:string."a -> b"
main.main -> ui.(*virtual[string,string]).make.arginfo1
unused -> ui.(*virtual[string,string]).make
 -> go:info.int
"""
        self.assertEqual(size_gate.forbidden_chain(dump, [r"ui\.\(\*virtual\["]), [])

    def test_forbidden_chain_rejects_malformed_input(self):
        for dump in ("", "# header", "a -> b", "_ -> ", "_ -> main\ninvalid", "_ -> main\n -> bad"):
            with self.subTest(dump=dump), self.assertRaisesRegex(ValueError, "-dumpdep"):
                size_gate.forbidden_chain(dump, ["bad"])
        for patterns in ("bad", [""], [123], ["["]):
            with self.subTest(patterns=patterns), self.assertRaisesRegex(ValueError, "forbidden_symbols"):
                size_gate.forbidden_chain("_ -> main", patterns)

    def test_forbidden_symbols_survive_baseline_update(self):
        patterns = [r"ui\.\(\*virtual\["]
        budget = {"profiles": {"probe_core": {"forbidden_symbols": patterns}}}
        updated = size_gate.update_budget_entries(budget, {"probe_core": {"raw_bytes": 10, "gzip6_bytes": 5}})
        self.assertEqual(updated["profiles"]["probe_core"]["forbidden_symbols"], patterns)

    def test_baseline_refresh_only_tightens_ceilings(self):
        budget = {}
        for gzip6, expected in ((1_000, 1_020), (900, 918), (950, 918)):
            with self.subTest(gzip6=gzip6):
                metrics = {"raw_bytes": 4 * gzip6, "gzip6_bytes": gzip6}
                budget = size_gate.update_budget_entries(budget, {"probe_core": metrics})
                entry = budget["profiles"]["probe_core"]
                self.assertEqual(entry["current_ceiling_bytes"], expected)
                self.assertEqual(entry["measured_raw_bytes"], metrics["raw_bytes"])
                self.assertEqual(entry["measured_gzip6_bytes"], gzip6)
                self.assertEqual(size_gate.evaluate_profile(metrics, entry)["passed"], gzip6 <= expected)

    def test_evaluate_profile_and_update_baseline(self):
        measured = {
            "probe_core": {"raw_bytes": 20_000_000, "gzip6_bytes": 5_000_000, "sha256": "aaa", "profile": "probe_core", "mode": "selective"},
            "gallery": {"raw_bytes": 80_000_000, "gzip6_bytes": 21_000_000, "sha256": "bbb", "profile": "gallery", "mode": "selective"},
        }
        budget = size_gate.update_budget_entries({}, measured)
        core_entry = budget["profiles"]["probe_core"]
        self.assertEqual(core_entry["current_ceiling_bytes"], 5_100_000)
        self.assertEqual(core_entry["v1_target_bytes"], int(8.5 * 1024 * 1024))

        ok_eval = size_gate.evaluate_profile(measured["probe_core"], core_entry)
        self.assertTrue(ok_eval["passed"])
        self.assertEqual(ok_eval["ceiling_headroom_bytes"], 100_000)

        regressed = dict(measured["probe_core"], gzip6_bytes=5_100_001)
        bad_eval = size_gate.evaluate_profile(regressed, core_entry)
        self.assertFalse(bad_eval["passed"])
        self.assertEqual(bad_eval["status"], "exceeded_ceiling")

    def _bench_lines(self, names, *, suffix=""):
        lines = ["goos: js", "goarch: wasm", "pkg: github.com/mira-lake/mila-ui/tests/table"]
        for i, name in enumerate(names):
            lines.append(f"{name}{suffix}\t128\t{1000 + i}.5 ns/op\t{128 * i} B/op\t{i} allocs/op")
        return "\n".join([*lines, "PASS", "ok  \tgithub.com/mira-lake/mila-ui/tests/picker\t0.412s"])

    def test_parse_and_compare_alloc_benchmarks(self):
        default_out = "\n".join([
            "goos: js",
            "goarch: wasm",
            "pkg: github.com/mira-lake/mila-ui/tests/table",
            "cpu: Virtual CPU",
            "testing: warning: no tests to run",
            "BenchmarkTableUnadoptedScroll-8\t128\t1.23e+05 ns/op\t4096 B/op\t12 allocs/op",
            "BenchmarkPaginationRepeatedRender\t50\t0.0012 ns/op\t0 B/op\t0 allocs/op",
            "PASS",
            "ok  \tgithub.com/mira-lake/mila-ui/tests/table\t0.512s",
        ])
        selective_ok = "\n".join([
            "BenchmarkTableUnadoptedScroll\t128\t130000 ns/op\t4200 B/op\t11 allocs/op",
            "BenchmarkPaginationRepeatedRender-4\t50\t8200 ns/op\t0 B/op\t0 allocs/op",
        ])
        selective_bad = "\n".join([
            "BenchmarkTableUnadoptedScroll\t128\t130000 ns/op\t4200 B/op\t13 allocs/op",
            "BenchmarkPaginationRepeatedRender\t50\t8200 ns/op\t128 B/op\t0 allocs/op",
        ])
        base = size_gate.parse_benchmark_output(default_out)
        self.assertEqual(base["BenchmarkTableUnadoptedScroll"]["allocs_per_op"], 12.0)
        self.assertEqual(base["BenchmarkTableUnadoptedScroll"]["ns_per_op"], 123000.0)

        ok = size_gate.compare_alloc_benchmarks(base, size_gate.parse_benchmark_output(selective_ok))
        self.assertTrue(ok["passed"])
        row0 = next(r for r in ok["benchmarks"] if r["name"] == "BenchmarkTableUnadoptedScroll")
        self.assertEqual((row0["default_iterations"], row0["selective_iterations"]), (128, 128))
        self.assertEqual((row0["allocs_delta"], row0["default_bytes_per_op"], row0["selective_bytes_per_op"]), (-1.0, 4096.0, 4200.0))

        self.assertFalse(size_gate.compare_alloc_benchmarks(base, size_gate.parse_benchmark_output(selective_bad))["passed"])
        self.assertFalse(size_gate.compare_alloc_benchmarks({}, {}, expected=["BenchmarkA"])["passed"])
        self.assertFalse(size_gate.compare_alloc_benchmarks(
            {"BenchmarkA": {"iterations": 1, "ns_per_op": 10.0}},
            {"BenchmarkA": {"iterations": 1, "ns_per_op": 10.0}},
            expected=["BenchmarkA"],
        )["passed"])

    def test_parse_benchmark_output_rejects_malformed_lines_and_duplicates(self):
        b = "BenchmarkTableUnadoptedScroll"
        bad_lines = (
            f"{b}\t0\t100 ns/op\t10 B/op\t1 allocs/op",
            f"{b}\t-5\t100 ns/op\t10 B/op\t1 allocs/op",
            f"{b}\t1.5\t100 ns/op\t10 B/op\t1 allocs/op",
            f"{b}\tabc\t100 ns/op\t10 B/op\t1 allocs/op",
            f"{b}\t20\t100 ns/op\t1 allocs/op",
            f"{b}\t20\t100 ns/op\t10 B/op",
            f"{b}\t20\t10 B/op\t1 allocs/op",
            f"{b}\t20\t100 us/op\t10 B/op\t1 allocs/op",
            f"{b}\t20\t100 ns/op\t10 KB/op\t1 allocs/op",
            f"{b}\t20\t100 ns/op\t10 B/op\t1 alloc/op",
            f"{b}\t20\t100 ns/op\t10 B/op\t1 allocs/op\t2 extra/op",
            f"{b}\t20\t100 ns/op\t200 ns/op\t10 B/op\t1 allocs/op",
            f"{b}\t20\t-1 ns/op\t10 B/op\t1 allocs/op",
            f"{b}\t20\t100 ns/op\t-10 B/op\t1 allocs/op",
            f"{b}\t20\t100 ns/op\t10 B/op\t-1 allocs/op",
            f"{b}\t20\t-0 ns/op\t10 B/op\t1 allocs/op",
            f"{b}\t20\tNaN ns/op\t10 B/op\t1 allocs/op",
            f"{b}\t20\tInf ns/op\t10 B/op\t1 allocs/op",
            f"{b}\t20\t1e400 ns/op\t10 B/op\t1 allocs/op",
            f"{b}\t20\t1_000 ns/op\t10 B/op\t1 allocs/op",
            f"{b}\t20\t1.2.3 ns/op\t10 B/op\t1 allocs/op",
            f"{b}\t20",
            f"{b}\t20\t100 ns/op\t10 B/op\t1 allocs/op\tjunk",
            "NotBench\t20\t100 ns/op\t10 B/op\t1 allocs/op",
            "FAIL\tgithub.com/mira-lake/mila-ui/tests/table\t0.1s",
            f"{b}\t20\t100 ns/op\t10 B/op\t1 allocs/op\n{b}-8\t20\t100 ns/op\t10 B/op\t1 allocs/op",
        )
        for payload in bad_lines:
            with self.subTest(payload=payload), self.assertRaises(ValueError) as ctx:
                size_gate.parse_benchmark_output(payload)
            self.assertIn("line ", str(ctx.exception))

    def test_compare_alloc_benchmarks_exact_eight_scenarios_and_single_normalization(self):
        expected = (
            "BenchmarkTableUnadoptedScroll",
            "BenchmarkPaginationRepeatedRender",
            "BenchmarkMultiSelectOpenPopupSelection/inline/128",
            "BenchmarkMultiSelectOpenPopupSelection/inline/256",
            "BenchmarkMultiSelectOpenPopupSelection/inline/257",
            "BenchmarkMultiSelectOpenPopupSelection/popup-search/128",
            "BenchmarkMultiSelectOpenPopupSelection/popup-search/256",
            "BenchmarkMultiSelectOpenPopupSelection/popup-search/257",
        )
        self.assertEqual(size_gate.EXPECTED_ALLOC_BENCHMARKS, expected)
        self.assertEqual(size_gate.DEFAULT_ALLOC_BENCHTIME, "128x")

        base = size_gate.parse_benchmark_output(self._bench_lines(expected, suffix="-8"))
        sel = size_gate.parse_benchmark_output(self._bench_lines(expected, suffix=""))
        passed = size_gate.compare_alloc_benchmarks(base, sel, expected=expected)
        self.assertTrue(passed["passed"], passed)
        self.assertEqual(len(passed["benchmarks"]), 8)

        # Single normalization boundary: fake double suffixes and -0 must fail even when present on both sides.
        for bad_target in (
            ("BenchmarkTableUnadoptedScroll", "BenchmarkTableUnadoptedScroll-2-8"),
            ("BenchmarkTableUnadoptedScroll", "BenchmarkTableUnadoptedScroll-0"),
            ("BenchmarkMultiSelectOpenPopupSelection/inline/128", "BenchmarkMultiSelectOpenPopupSelection/inline/128-2-8"),
            ("BenchmarkMultiSelectOpenPopupSelection/popup-search/257", "BenchmarkMultiSelectOpenPopupSelection/popup-search/257-4-8"),
        ):
            with self.subTest(bad_target=bad_target):
                mutated = [bad_target[1] if n == bad_target[0] else n for n in expected]
                parsed = size_gate.parse_benchmark_output(self._bench_lines(mutated))
                report = size_gate.compare_alloc_benchmarks(parsed, parsed, expected=expected)
                self.assertFalse(report["passed"])
                self.assertIn(bad_target[0], report.get("missing_expected", []))

        # Missing on both sides, missing on one side, or extra benchmark must fail.
        missing = "BenchmarkMultiSelectOpenPopupSelection/popup-search/257"
        base_drop = {k: v for k, v in base.items() if k != missing}
        sel_drop = {k: v for k, v in sel.items() if k != missing}
        self.assertFalse(size_gate.compare_alloc_benchmarks(base_drop, sel_drop, expected=expected)["passed"])
        self.assertFalse(size_gate.compare_alloc_benchmarks(base, sel_drop, expected=expected)["passed"])
        extra = {"iterations": 128, "ns_per_op": 50.0, "bytes_per_op": 0.0, "allocs_per_op": 0.0}
        self.assertFalse(size_gate.compare_alloc_benchmarks({**base, "BenchmarkExtra": extra}, {**sel, "BenchmarkExtra": extra}, expected=expected)["passed"])

        # Direct invalid metrics must fail and remain valid JSON (no NaN/Infinity tokens).
        for bad_metrics in (
            {"iterations": 0, "ns_per_op": 1.0, "bytes_per_op": 0.0, "allocs_per_op": 0.0},
            {"iterations": True, "ns_per_op": 1.0, "bytes_per_op": 0.0, "allocs_per_op": 0.0},
            {"iterations": 1, "ns_per_op": 1.0, "bytes_per_op": 0.0, "allocs_per_op": -1.0},
            {"iterations": 1, "ns_per_op": float("nan"), "bytes_per_op": 0.0, "allocs_per_op": 0.0},
            {"iterations": 1, "ns_per_op": 1.0, "bytes_per_op": float("inf"), "allocs_per_op": 0.0},
        ):
            report = size_gate.compare_alloc_benchmarks({"BenchmarkA": extra}, {"BenchmarkA": bad_metrics}, expected=["BenchmarkA"])
            self.assertFalse(report["passed"])
            self.assertTrue(report["errors"])
            json.dumps(report, allow_nan=False)

    def test_bench_allocs_cli_contract_and_cross_package_duplicates(self):
        table_ok = self._bench_lines(size_gate.EXPECTED_ALLOC_BENCHMARKS[:2], suffix="-8")
        picker_ok = self._bench_lines(size_gate.EXPECTED_ALLOC_BENCHMARKS[2:], suffix="")
        picker_dup = picker_ok + "\nBenchmarkTableUnadoptedScroll-4\t128\t1000 ns/op\t0 B/op\t0 allocs/op\n"
        picker_bad = picker_ok + "\nBenchmarkBroken\t0\t100 ns/op\t0 B/op\t0 allocs/op\n"

        def run_cli(outputs, extra_args=()):
            seq = iter(outputs)
            cmds = []

            def fake_run(cmd, **_kwargs):
                cmds.append(cmd)
                output = next(seq)
                if isinstance(output, Exception):
                    raise output
                return subprocess.CompletedProcess(cmd, 0, stdout=output, stderr="")

            out_buf = io.StringIO()
            with (
                patch.object(wasm_build, "ensure_build_job", return_value=None),
                patch.object(size_gate.shutil, "which", return_value="/usr/bin/node"),
                patch.object(size_gate.subprocess, "check_output", return_value="/toolchain\n"),
                patch.object(size_gate.subprocess, "run", side_effect=fake_run),
                patch("sys.stdout", out_buf),
            ):
                rc = size_gate.main(["--bench-allocs", "--json", *extra_args])
            return rc, json.loads(out_buf.getvalue()), cmds

        rc, payload, cmds = run_cli([table_ok, picker_ok, table_ok, picker_ok])
        self.assertEqual(rc, 0)
        self.assertTrue(payload["passed"])
        self.assertEqual(len(payload["benchmarks"]), 8)
        self.assertTrue(all("-benchtime=128x" in c for c in cmds))

        fewer = table_ok.replace("\t128\t", "\t57\t")
        rc_custom, _, custom_cmds = run_cli([table_ok, picker_ok, fewer, picker_ok], ["--benchtime=300ms"])
        self.assertEqual(rc_custom, 0)
        self.assertTrue(all("-benchtime=300ms" in c for c in custom_cmds))

        rc_dup, dup_payload, _ = run_cli([table_ok, picker_ok, table_ok, picker_dup])
        self.assertEqual(rc_dup, 1)
        self.assertFalse(dup_payload["passed"])
        self.assertTrue(any("duplicate" in e and "./tests/picker" in e and "./tests/table" in e for e in dup_payload["errors"]))

        rc_bad, bad_payload, _ = run_cli([table_ok, picker_ok, table_ok, picker_bad])
        self.assertEqual(rc_bad, 1)
        self.assertFalse(bad_payload["passed"])
        self.assertTrue(any("./tests/picker" in e and "BenchmarkBroken" in e for e in bad_payload["errors"]))

        failure = subprocess.CalledProcessError(1, ["go", "test"], output="FAIL", stderr="invalid duration")
        for outputs, reason in (
            ([failure], "invalid duration"),
            ([table_ok, picker_ok, fewer, picker_ok], "iterations"),
            ([picker_ok, table_ok, picker_ok, table_ok], "./tests/table"),
        ):
            with self.subTest(reason=reason):
                rc, report, _ = run_cli(outputs)
                self.assertEqual(rc, 1)
                self.assertIn(reason, " ".join(report["errors"]))

    def test_main_fails_when_budget_missing(self):
        with tempfile.TemporaryDirectory() as tmp:
            missing_budget = Path(tmp) / "missing.json"
            fake_metrics = {"profile": "probe_core", "mode": "selective", "raw_bytes": 100, "gzip6_bytes": 40, "sha256": "abc"}
            with (
                patch.object(wasm_build, "ensure_build_job", return_value=None),
                patch.object(size_gate, "build_profile", return_value=fake_metrics),
                patch("sys.stdout", new_callable=io.StringIO),
                patch("sys.stderr", new_callable=io.StringIO),
            ):
                rc = size_gate.main(["--profile", "probe_core", "--budget", str(missing_budget)])
            self.assertNotEqual(rc, 0)


class CheckHygieneTest(unittest.TestCase):
    def write_files(self, root, mapping):
        for rel, content in mapping.items():
            path = root / rel
            path.parent.mkdir(parents=True, exist_ok=True)
            if isinstance(content, bytes):
                path.write_bytes(content)
            else:
                path.write_text(content, encoding="utf-8")

    def test_detects_host_paths_but_skips_test_fixtures(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.write_files(root, {
                "ui/sample/view.go": 'package sample\nconst p = "/Users/alice/project"\n',
                "x/session/view.go": 'package session\nconst p = "/home/bob/project"\n',
                "tests/sample/sample_test.go": 'package sample_test\nconst fixture = "/home/dev/work"\n',
                "tests/x/session/session_test.go": 'package session_test\nconst fixture = "/home/dev/work"\n',
                "docs/guide.md": "clean documentation\n",
            })
            report = hygiene.scan_repository(root)
            rules = [(f["rule"], f["path"]) for f in report["findings"]]
            self.assertEqual(rules, [
                ("absolute_host_path", "ui/sample/view.go"),
                ("absolute_host_path", "x/session/view.go"),
            ])

    def test_detects_preset_branching_outside_ui_theme_only(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.write_files(root, {
                "ui/theme/presets.go": 'package theme\nfunc ok(p PresetID) bool { return p == PresetMoon }\n',
                "ui/button/button.go": 'package button\n// tok.Preset == "x" comment is ignored\nfunc bad(tok Tok) bool { return tok.Preset == "dark" }\n',
                "x/session/session.go": 'package session\n// tok.Preset == "x" comment is ignored\nfunc bad(tok Tok) bool { return tok.Preset == "dark" }\n',
                "x/session/session_test.go": 'package session\nfunc ignored(tok Tok) bool { return tok.Preset == "dark" }\n',
                "internal/uikernel/core/p.go": 'package core\nfunc f(preset string) { switch preset { default: } }\n',
            })
            report = hygiene.scan_repository(root)
            found = [(f["rule"], f["path"], f["line"]) for f in report["findings"]]
            self.assertEqual(found, [
                ("preset_branching", "internal/uikernel/core/p.go", 2),
                ("preset_branching", "ui/button/button.go", 3),
                ("preset_branching", "x/session/session.go", 3),
            ])

    def test_detects_duplicate_embeds_and_orphaned_large_assets(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            payload = b"duplicate-embedded-bytes" * 40
            big_orphan = b"\x00" * (70 * 1024)
            big_manifest = b"\x01" * (70 * 1024)
            self.write_files(root, {
                "ui/a/embed.go": "package a\n//go:embed a.txt\nvar a []byte\n",
                "ui/a/a.txt": payload,
                "ui/b/embed.go": "package b\n//go:embed b.txt\nvar b []byte\n",
                "ui/b/b.txt": payload,
                "x/c/embed.go": "package c\n//go:embed c.txt\nvar c []byte\n",
                "x/c/c.txt": payload,
                "assets/unused.png": big_orphan,
                "fonts/manifest.json": json.dumps([{"file": "font.woff2"}]),
                "fonts/assets/font.woff2": big_manifest,
            })
            report = hygiene.scan_repository(root)
            rules = [(f["rule"], f["path"]) for f in report["findings"]]
            self.assertEqual(rules, [
                ("duplicate_embed_payload", "ui/b/b.txt"),
                ("duplicate_embed_payload", "x/c/c.txt"),
                ("orphaned_large_asset", "assets/unused.png"),
            ])

    def test_detects_tracking_leaks_and_forbidden_build_tags(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.write_files(root, {
                "ui/demo/demo.go": (
                    "//go:build debug\n"
                    "package demo\n"
                    "// See slice S99 and Example/rescue99 for notes.\n"
                    "func Demo() {}\n"
                ),
                "x/demo/demo.go": (
                    "//go:build wip\n"
                    "package demo\n"
                    "// See Scheme Z for notes.\n"
                    "func Demo() {}\n"
                ),
                "docs/overview.md": "Notes from Wave 9z and P9 #4.\n",
                "ui/clean/clean.go": "package clean\n// Demo renders a clean widget.\nfunc Demo() {}\n",
                "x/clean/clean.go": "package clean\n// Demo renders a clean widget.\nfunc Demo() {}\n",
            })
            report = hygiene.scan_repository(root)
            rules = [(f["rule"], f["path"]) for f in report["findings"]]
            self.assertEqual(rules, [
                ("forbidden_build_tag", "ui/demo/demo.go"),
                ("forbidden_build_tag", "x/demo/demo.go"),
                ("internal_tracking_leak", "docs/overview.md"),
                ("internal_tracking_leak", "ui/demo/demo.go"),
                ("internal_tracking_leak", "x/demo/demo.go"),
            ])

    def test_cli_strict_exit_code(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.write_files(root, {"ui/bad/bad.go": 'package bad\nvar x = "/Users/alice/x"\n'})
            with patch("sys.stdout", new_callable=io.StringIO):
                self.assertEqual(hygiene.main(["--root", str(root), "--json"]), 0)
                self.assertEqual(hygiene.main(["--root", str(root), "--json", "--strict"]), 1)


if __name__ == "__main__":
    unittest.main()
