import importlib.util
import io
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


SCRIPT = Path(__file__).with_name("fuzz-smoke.py").resolve()
SPEC = importlib.util.spec_from_file_location("fuzz_smoke", SCRIPT)
fuzz_smoke = importlib.util.module_from_spec(SPEC)
sys.modules[SPEC.name] = fuzz_smoke
SPEC.loader.exec_module(fuzz_smoke)


def completed(returncode=0, stdout="", stderr=""):
    return subprocess.CompletedProcess(args=[], returncode=returncode, stdout=stdout, stderr=stderr)


class FuzzSmokeValidationTest(unittest.TestCase):
    def test_validate_fuzztime_accepts_positive_durations_and_iterations(self):
        for raw, want in [
            ("1ns", "1ns"),
            ("0.001us", "0.001us"),
            ("1.s", "1.s"),
            ("2s", "2s"),
            (" 500ms ", "500ms"),
            ("1m30s", "1m30s"),
            ("0.5s", "0.5s"),
            ("1h2m3s4ms5us6ns", "1h2m3s4ms5us6ns"),
            ("2562047h47m16.854775807s", "2562047h47m16.854775807s"),
            ("100x", "100x"),
            ("1x", "1x"),
            ("9223372036854775807x", "9223372036854775807x"),
        ]:
            with self.subTest(raw=raw):
                self.assertEqual(fuzz_smoke.validate_fuzztime(raw), want)

    def test_validate_fuzztime_rejects_invalid_values(self):
        for bad in [
            "",
            "   ",
            "0s",
            "0ms",
            "0.1ns",
            "0.999ns",
            "0.5ns0.5ns",
            "0.0009us",
            "-2s",
            "+2s",
            "2562047h47m16.854775808s",
            "3000000h",
            "0x",
            "-5x",
            "9223372036854775808x",
            "9999999999999999999999x",
            "abc",
            "2",
            "s",
            ".s",
            "1e3s",
            "2s-1s",
            "5xx",
        ]:
            with self.subTest(bad=bad), self.assertRaises(ValueError):
                fuzz_smoke.validate_fuzztime(bad)

    def test_validate_limit(self):
        self.assertIsNone(fuzz_smoke.validate_limit(None))
        self.assertEqual(fuzz_smoke.validate_limit(1), 1)
        self.assertEqual(fuzz_smoke.validate_limit(25), 25)
        for bad in (0, -1, -99):
            with self.subTest(bad=bad), self.assertRaises(ValueError):
                fuzz_smoke.validate_limit(bad)

    def test_parse_build_procs_cap(self):
        self.assertIsNone(fuzz_smoke.parse_build_procs_cap({}))
        self.assertIsNone(fuzz_smoke.parse_build_procs_cap({"MILA_BUILD_PROCS": "   "}))
        self.assertEqual(fuzz_smoke.parse_build_procs_cap({"MILA_BUILD_PROCS": "1"}), 1)
        self.assertEqual(fuzz_smoke.parse_build_procs_cap({"MILA_BUILD_PROCS": "04"}), 4)
        for bad in ("0", "-1", "2.5", "fast"):
            with self.subTest(bad=bad), self.assertRaises(ValueError):
                fuzz_smoke.parse_build_procs_cap({"MILA_BUILD_PROCS": bad})

    def test_normalize_packages_merges_dedups_and_defaults(self):
        self.assertEqual(fuzz_smoke.normalize_packages(None, None),
                         ['./...', './cmd/gallery/...', './internal/gallery/...', './internal/galleryfont/...', './tests/...'])
        self.assertEqual(
            fuzz_smoke.normalize_packages(["./a, ./b", "./c"], ["./b", "./d"]),
            ["./a", "./b", "./c", "./d"],
        )
        for flag_pkgs, pos_pkgs in [
            ([""], None),
            (["./a,"], None),
            (None, ["  "]),
            (["-f={{.ImportPath}},./internal/uikernel/chartcore"], None),
            (["./a", "-tags=evil"], None),
            (None, ["-f={{.ImportPath}}"]),
            (None, ["--export"]),
        ]:
            with self.subTest(flag_pkgs=flag_pkgs, pos_pkgs=pos_pkgs), self.assertRaises(ValueError):
                fuzz_smoke.normalize_packages(flag_pkgs, pos_pkgs)


class FuzzSmokeDiscoveryAndCommandTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)

    def _make_pkg(self, rel_dir: str, files: dict[str, str]) -> Path:
        pkg_dir = self.root / rel_dir
        pkg_dir.mkdir(parents=True, exist_ok=True)
        for name, body in files.items():
            file_path = pkg_dir / name
            file_path.parent.mkdir(parents=True, exist_ok=True)
            file_path.write_text(body, encoding="utf-8")
        return pkg_dir

    def test_parse_go_test_list_multiple_packages_and_noise(self):
        pkg_a_dir = self._make_pkg("internal/pkg_a", {})
        pkg_b_dir = self._make_pkg("internal/pkg_b", {})
        pkg_map = {
            "example.com/mod/internal/pkg_a": fuzz_smoke.PackageInfo(
                "example.com/mod/internal/pkg_a", pkg_a_dir, "internal/pkg_a", ("a_test.go",)
            ),
            "example.com/mod/internal/pkg_b": fuzz_smoke.PackageInfo(
                "example.com/mod/internal/pkg_b", pkg_b_dir, "internal/pkg_b", ("b_test.go",)
            ),
        }
        listing = "\n".join(
            [
                "warning: benign stderr noise",
                "FuzzBeta",
                "FuzzAlpha",
                "FuzzAlpha",
                "ok  \texample.com/mod/internal/pkg_b\t0.004s",
                "?   \texample.com/mod/internal/empty\t[no test files]",
                "FuzzGamma",
                "ok  \texample.com/mod/internal/pkg_a\t0.002s",
            ]
        )
        targets = fuzz_smoke.parse_go_test_list(listing, pkg_map, root=self.root)
        self.assertEqual([t.label for t in targets], [
            "./internal/pkg_a/FuzzGamma",
            "./internal/pkg_b/FuzzAlpha",
            "./internal/pkg_b/FuzzBeta",
        ])

    def test_parse_go_test_list_fallback_and_unattributed_error(self):
        targets = fuzz_smoke.parse_go_test_list(
            "FuzzSolo\n", fallback_package="example.com/mod/solo", root=self.root
        )
        self.assertEqual(len(targets), 1)
        self.assertEqual(targets[0].label, "example.com/mod/solo/FuzzSolo")

        with self.assertRaises(ValueError):
            fuzz_smoke.parse_go_test_list("FuzzOrphan\n", root=self.root)

    def test_discover_fuzz_targets_filters_candidates_and_uses_build_job(self):
        dir_a = self._make_pkg("internal/a", {"a_test.go": "package a\nfunc FuzzOne(f *testing.F) {}\n"})
        dir_b = self._make_pkg("internal/b", {"b_test.go": "package b\nfunc TestOnly(t *testing.T) {}\n"})
        dir_c = self._make_pkg("internal/c", {"c_test.go": "package c_test\nfunc FuzzTwo(f *testing.F) {}\n"})

        calls = []

        def fake_runner(cmd, **kwargs):
            calls.append(cmd)
            if "list" in cmd and "-f" in cmd:
                stdout = "\n".join([
                    f"example.com/m/internal/a\t{dir_a}\ta_test.go\t",
                    f"example.com/m/internal/b\t{dir_b}\tb_test.go\t",
                    f"example.com/m/internal/c\t{dir_c}\t\tc_test.go",
                ])
                return completed(0, stdout=stdout)
            if "-list" in cmd:
                stdout = "\n".join([
                    "FuzzOne",
                    "ok  \texample.com/m/internal/a\t0.002s",
                    "FuzzTwo",
                    "ok  \texample.com/m/internal/c\t0.002s",
                ])
                return completed(0, stdout=stdout)
            raise AssertionError(f"unexpected command: {cmd}")

        targets = fuzz_smoke.discover_fuzz_targets(
            ["./internal/..."],
            root=self.root,
            env={"MILA_BUILD_PROCS": "1"},
            runner=fake_runner,
        )
        self.assertEqual([t.label for t in targets], ["./internal/a/FuzzOne", "./internal/c/FuzzTwo"])
        self.assertEqual(len(calls), 2)
        self.assertEqual(calls[0][1:4], [str(self.root / "scripts" / "build_job.py"), "--", "go"])
        # Package patterns passed to `go list` must be isolated after `--`.
        self.assertIn("--", calls[0][4:])
        go_list_sep = calls[0].index("--", 4)
        self.assertEqual(calls[0][go_list_sep + 1 :], ["./internal/..."])
        self.assertEqual(calls[1][1:6], [str(self.root / "scripts" / "build_job.py"), "--", "go", "test", "-list"])
        # Package b (no Fuzz*) must not be passed to `go test -list`.
        self.assertNotIn("example.com/m/internal/b", calls[1])

    def test_build_fuzz_command_assembly_and_parallel_cap(self):
        target = fuzz_smoke.FuzzTarget(
            package="example.com/m/internal/a",
            display_package="./internal/a",
            name="FuzzParse",
            directory=self.root / "internal/a",
            rel_dir="internal/a",
        )
        job_script = self.root / "scripts" / "build_job.py"
        cmd_uncapped = fuzz_smoke.build_fuzz_command(
            target, "3s", parallel=None, python_exe="python3", build_job_script=job_script
        )
        self.assertEqual(
            cmd_uncapped,
            [
                "python3",
                str(job_script),
                "--",
                "go",
                "test",
                "-run=^$",
                "-fuzz=^FuzzParse$",
                "-fuzztime=3s",
                "example.com/m/internal/a",
            ],
        )

        cmd_capped = fuzz_smoke.build_fuzz_command(
            target, "2s", parallel=1, python_exe="python3", build_job_script=job_script
        )
        self.assertEqual(
            cmd_capped,
            [
                "python3",
                str(job_script),
                "--",
                "go",
                "test",
                "-run=^$",
                "-fuzz=^FuzzParse$",
                "-fuzztime=2s",
                "-parallel=1",
                "example.com/m/internal/a",
            ],
        )

    def test_extract_corpus_paths_from_output_and_disk_fallback(self):
        pkg_dir = self._make_pkg(
            "internal/core",
            {"testdata/fuzz/FuzzEdge/deadbeef01": "go test fuzz v1\nstring(\"x\")\n"},
        )
        target = fuzz_smoke.FuzzTarget(
            package="example.com/m/internal/core",
            display_package="./internal/core",
            name="FuzzEdge",
            directory=pkg_dir,
            rel_dir="internal/core",
        )
        out_with_written = (
            "--- FAIL: FuzzEdge (0.12s)\n"
            "    Failing input written to testdata/fuzz/FuzzEdge/abcd1234\n"
        )
        self.assertEqual(
            fuzz_smoke.extract_corpus_paths(out_with_written, target, root=self.root),
            ["internal/core/testdata/fuzz/FuzzEdge/abcd1234"],
        )

        out_subtest_only = "--- FAIL: FuzzEdge/deadbeef01 (0.00s)\nFAIL\n"
        self.assertEqual(
            fuzz_smoke.extract_corpus_paths(out_subtest_only, target, root=self.root),
            ["internal/core/testdata/fuzz/FuzzEdge/deadbeef01"],
        )


class FuzzSmokeCLITest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.dir_a = self.root / "internal/a"
        self.dir_a.mkdir(parents=True)
        (self.dir_a / "a_test.go").write_text(
            "package a\nfunc FuzzAlpha(f *testing.F) {}\nfunc FuzzBeta(f *testing.F) {}\n",
            encoding="utf-8",
        )

    def _discovery_list_stdout(self):
        return f"example.com/m/internal/a\t{self.dir_a}\ta_test.go\t\n"

    def _discovery_test_list_stdout(self):
        return "FuzzBeta\nFuzzAlpha\nok  \texample.com/m/internal/a\t0.003s\n"

    def test_dry_run_and_limit_do_not_execute_fuzz(self):
        calls = []

        def fake_runner(cmd, **kwargs):
            calls.append(cmd)
            if "list" in cmd and "-f" in cmd:
                return completed(0, stdout=self._discovery_list_stdout())
            if "-list" in cmd:
                return completed(0, stdout=self._discovery_test_list_stdout())
            raise AssertionError(f"dry-run must not execute fuzz: {cmd}")

        out, err = io.StringIO(), io.StringIO()
        code = fuzz_smoke.main(
            ["--dry-run", "--limit", "1", "--fuzztime", "500ms", "--packages", "./internal/a"],
            root=self.root,
            env={"MILA_BUILD_PROCS": "1"},
            runner=fake_runner,
            out=out,
            err=err,
        )
        self.assertEqual(code, 0, err.getvalue())
        self.assertEqual(len(calls), 2)
        text = out.getvalue()
        self.assertIn("[dry-run] 1 Fuzz* target(s)", text)
        self.assertIn("./internal/a/FuzzAlpha", text)
        self.assertNotIn("FuzzBeta", text)
        self.assertIn("-fuzztime=500ms", text)
        self.assertIn("-parallel=1", text)

    def test_failure_reports_target_corpus_and_propagates_exit_code(self):
        calls = []

        def fake_runner(cmd, **kwargs):
            calls.append(cmd)
            if "list" in cmd and "-f" in cmd:
                return completed(0, stdout=self._discovery_list_stdout())
            if "-list" in cmd:
                return completed(0, stdout=self._discovery_test_list_stdout())
            if "-fuzz=^FuzzAlpha$" in cmd:
                return completed(
                    2,
                    stdout=(
                        "--- FAIL: FuzzAlpha (0.04s)\n"
                        "    Failing input written to testdata/fuzz/FuzzAlpha/c0ffee01\n"
                        "FAIL\n"
                    ),
                )
            if "-fuzz=^FuzzBeta$" in cmd:
                return completed(0, stdout="PASS\n")
            raise AssertionError(f"unexpected cmd: {cmd}")

        out, err = io.StringIO(), io.StringIO()
        code = fuzz_smoke.main(
            ["--fuzztime", "2s", "./internal/a"],
            root=self.root,
            env={"MILA_BUILD_PROCS": "1"},
            runner=fake_runner,
            out=out,
            err=err,
        )
        self.assertEqual(code, 2)
        self.assertEqual(len(calls), 4)
        self.assertIn("PASS ./internal/a/FuzzBeta", out.getvalue())
        err_text = err.getvalue()
        self.assertIn("FAIL ./internal/a/FuzzAlpha (exit 2", err_text)
        self.assertIn("internal/a/testdata/fuzz/FuzzAlpha/c0ffee01", err_text)

    def test_fail_fast_stops_after_first_failure(self):
        calls = []

        def fake_runner(cmd, **kwargs):
            calls.append(cmd)
            if "list" in cmd and "-f" in cmd:
                return completed(0, stdout=self._discovery_list_stdout())
            if "-list" in cmd:
                return completed(0, stdout=self._discovery_test_list_stdout())
            if "-fuzz=^FuzzAlpha$" in cmd:
                return completed(1, stderr="panic: boom\n")
            raise AssertionError(f"fail-fast should not run subsequent targets: {cmd}")

        out, err = io.StringIO(), io.StringIO()
        code = fuzz_smoke.main(
            ["--fail-fast", "./internal/a"],
            root=self.root,
            env={},
            runner=fake_runner,
            out=out,
            err=err,
        )
        self.assertEqual(code, 1)
        self.assertEqual(len(calls), 3)
        self.assertIn("FAIL ./internal/a/FuzzAlpha", err.getvalue())
        self.assertIn("(none written)", err.getvalue())

    def test_invalid_args_and_leading_dash_packages_never_invoke_runner(self):
        calls = []

        def forbid_runner(cmd, **kwargs):
            calls.append(cmd)
            raise AssertionError(f"runner must not be called on invalid args: {cmd}")

        cases = [
            (["--fuzztime", "0s"], {}, "--fuzztime"),
            (["--fuzztime", "0.1ns"], {}, "--fuzztime"),
            (["--fuzztime", "9223372036854775808x"], {}, "--fuzztime"),
            (["--fuzztime", "2562047h47m16.854775808s"], {}, "--fuzztime"),
            (["--limit", "0"], {}, "--limit"),
            ([], {"MILA_BUILD_PROCS": "bad"}, "MILA_BUILD_PROCS"),
            (["--packages=-f={{.ImportPath}},./internal/a"], {}, "must not start with '-'"),
            (["--", "-f={{.ImportPath}}"], {}, "must not start with '-'"),
            (["-f={{.ImportPath}}"], {}, "unrecognized arguments"),
        ]
        for argv, env, want_err in cases:
            with self.subTest(argv=argv, env=env):
                out, err = io.StringIO(), io.StringIO()
                code = fuzz_smoke.main(argv, root=self.root, env=env, runner=forbid_runner, out=out, err=err)
                self.assertEqual(code, 2)
                self.assertIn(want_err, err.getvalue())
                self.assertEqual(calls, [])

        # Direct discovery helper also rejects leading-dash patterns without calling runner.
        with self.assertRaises(ValueError):
            fuzz_smoke.discover_fuzz_targets(["-f={{.ImportPath}}"], root=self.root, runner=forbid_runner)
        self.assertEqual(calls, [])

        def failing_list(cmd, **kwargs):
            return completed(3, stderr="package not found")

        out, err = io.StringIO(), io.StringIO()
        self.assertEqual(
            fuzz_smoke.main(["./missing"], root=self.root, env={}, runner=failing_list, out=out, err=err),
            3,
        )
        self.assertIn("go list failed", err.getvalue())

    def test_no_targets_found_returns_zero(self):
        def empty_list(cmd, **kwargs):
            return completed(0, stdout=f"example.com/m/internal/empty\t{self.root}\t\t\n")

        out, err = io.StringIO(), io.StringIO()
        code = fuzz_smoke.main(["./internal/empty"], root=self.root, env={}, runner=empty_list, out=out, err=err)
        self.assertEqual(code, 0, err.getvalue())
        self.assertIn("No Fuzz* targets found", out.getvalue())


if __name__ == "__main__":
    unittest.main()
