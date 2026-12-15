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

            data = wasm_build.build_wasm("./cmd/gallery", out, cwd=Path(tmp), runner=fake_run)
            self.assertEqual(data, b"clean-wasm")


class SizeGateTest(unittest.TestCase):
    def test_prepare_external_probe_module_uses_relative_replace(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp) / "repo"
            work = Path(tmp) / "work"
            root.mkdir()
            work.mkdir()
            (root / "go.mod").write_text(
                "module github.com/mira-lake/mila-ui\n\ngo 1.27.4\n\nrequire github.com/egoist/mygo v1.0.0-beta.13\n",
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

    def test_parse_and_compare_alloc_benchmarks(self):
        default_out = "\n".join([
            "goos: js",
            "goarch: wasm",
            "BenchmarkTableUnadoptedScroll\t20\t123456 ns/op\t4096 B/op\t12 allocs/op",
            "BenchmarkPaginationRepeatedRender\t50\t8000 ns/op\t128 B/op\t2 allocs/op",
        ])
        selective_ok = "\n".join([
            "BenchmarkTableUnadoptedScroll\t20\t130000 ns/op\t4096 B/op\t12 allocs/op",
            "BenchmarkPaginationRepeatedRender\t50\t8200 ns/op\t128 B/op\t2 allocs/op",
        ])
        selective_bad = "\n".join([
            "BenchmarkTableUnadoptedScroll\t20\t130000 ns/op\t4200 B/op\t13 allocs/op",
            "BenchmarkPaginationRepeatedRender\t50\t8200 ns/op\t128 B/op\t2 allocs/op",
        ])
        base = size_gate.parse_benchmark_output(default_out)
        self.assertEqual(base["BenchmarkTableUnadoptedScroll"]["allocs_per_op"], 12.0)

        ok = size_gate.compare_alloc_benchmarks(base, size_gate.parse_benchmark_output(selective_ok))
        self.assertTrue(ok["passed"])

        bad = size_gate.compare_alloc_benchmarks(base, size_gate.parse_benchmark_output(selective_bad))
        self.assertFalse(bad["passed"])

        empty_check = size_gate.compare_alloc_benchmarks({}, {}, expected=["BenchmarkA"])
        self.assertFalse(empty_check["passed"])

        missing_allocs = size_gate.compare_alloc_benchmarks(
            {"BenchmarkA": {"ns_per_op": 10.0}},
            {"BenchmarkA": {"ns_per_op": 10.0}},
            expected=["BenchmarkA"],
        )
        self.assertFalse(missing_allocs["passed"])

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
