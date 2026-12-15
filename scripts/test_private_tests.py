from pathlib import Path
import tempfile
import unittest

import private_tests


class InvariantTests(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.root = Path(work.name).resolve()
        self.package = self.root / "ui" / "sample"
        self.package.mkdir(parents=True)
        (self.package / "doc.go").write_text("package sample\n")
        self.tests = self.root / "tests" / "sample"
        self.cases = self.tests / "testdata" / "private"
        self.cases.mkdir(parents=True)

    def test_maps_only_additional_test_files(self):
        (self.tests / "public_test.go").write_text("package sample_test\n")
        self.assertEqual(private_tests.overlay(self.root), {"Replace": {}})
        name = "counter_test.go"
        source = self.cases / name
        source.write_text("package sample\n")
        target = self.package / name
        self.assertEqual(private_tests.overlay(self.root), {
            "Replace": {str(target): str(source)},
        })
        self.assertFalse(target.exists())
        target.touch()
        with self.assertRaisesRegex(ValueError, "shadow"):
            private_tests.overlay(self.root)

    def test_rejects_non_test_and_ignored_names(self):
        for name in ("counter.go", "_counter_test.go", ".hidden_test.go", "test.txt"):
            with self.subTest(name=name):
                source = self.cases / name
                source.touch()
                with self.assertRaisesRegex(ValueError, "Invalid invariant test"):
                    private_tests.overlay(self.root)
                source.unlink()

    def test_rejects_indirection_and_orphans(self):
        link = self.cases / "other_test.go"
        link.symlink_to(self.package / "doc.go")
        with self.assertRaisesRegex(ValueError, "Invalid invariant test"):
            private_tests.overlay(self.root)
        link.unlink()
        (self.package / "doc.go").unlink()
        with self.assertRaisesRegex(ValueError, "Invalid component test directory"):
            private_tests.overlay(self.root)

    def test_maps_both_ui_and_x_namespaces_and_skips_tests_x_as_ui_component(self):
        foo_pkg = self.root / "ui" / "foo"
        foo_pkg.mkdir(parents=True)
        (foo_pkg / "doc.go").write_text("package foo\n")
        foo_cases = self.root / "tests" / "foo" / "testdata" / "private"
        foo_cases.mkdir(parents=True)
        foo_src = foo_cases / "foo_test.go"
        foo_src.write_text("package foo\n")

        session_pkg = self.root / "x" / "session"
        session_pkg.mkdir(parents=True)
        (session_pkg / "doc.go").write_text("package session\n")
        session_tests = self.root / "tests" / "x" / "session"
        session_cases = session_tests / "testdata" / "private"
        session_cases.mkdir(parents=True)
        (session_tests / "public_test.go").write_text("package session_test\n")
        session_src = session_cases / "session_test.go"
        session_src.write_text("package session\n")

        # tests/x itself is a namespace container and must never map to ui/x.
        x_root_cases = self.root / "tests" / "x" / "testdata" / "private"
        x_root_cases.mkdir(parents=True)
        (x_root_cases / "ignored_test.go").write_text("package x\n")

        self.assertEqual(private_tests.overlay(self.root), {
            "Replace": {
                str(foo_pkg / "foo_test.go"): str(foo_src),
                str(session_pkg / "session_test.go"): str(session_src),
            },
        })

    def test_rejects_x_missing_doc_bad_names_symlinks_and_shadowing(self):
        missing_cases = self.root / "tests" / "x" / "missing" / "testdata" / "private"
        missing_cases.mkdir(parents=True)
        (missing_cases / "missing_test.go").write_text("package missing\n")
        with self.assertRaisesRegex(ValueError, "Invalid component test directory"):
            private_tests.overlay(self.root)

        missing_pkg = self.root / "x" / "missing"
        missing_pkg.mkdir(parents=True)
        with self.assertRaisesRegex(ValueError, "Invalid component test directory"):
            private_tests.overlay(self.root)
        (missing_pkg / "doc.go").write_text("package missing\n")
        self.assertEqual(private_tests.overlay(self.root), {
            "Replace": {
                str(missing_pkg / "missing_test.go"): str(missing_cases / "missing_test.go"),
            },
        })

        # Shadowing an existing file or symlink in x/<component> is rejected.
        shadow = missing_pkg / "missing_test.go"
        shadow.touch()
        with self.assertRaisesRegex(ValueError, "shadow"):
            private_tests.overlay(self.root)
        shadow.unlink()
        shadow.symlink_to(self.root / "nonexistent.go")
        with self.assertRaisesRegex(ValueError, "shadow"):
            private_tests.overlay(self.root)
        shadow.unlink()

        # Invalid test filenames and symlinked test files under tests/x/ are rejected.
        for bad_name in ("helper.go", "_hidden_test.go", ".dot_test.go"):
            bad_file = missing_cases / bad_name
            bad_file.touch()
            with self.subTest(bad_name=bad_name), self.assertRaisesRegex(ValueError, "Invalid invariant test"):
                private_tests.overlay(self.root)
            bad_file.unlink()

        link_test = missing_cases / "link_test.go"
        link_test.symlink_to(missing_pkg / "doc.go")
        with self.assertRaisesRegex(ValueError, "Invalid invariant test"):
            private_tests.overlay(self.root)
        link_test.unlink()

        # Invalid component name under tests/x/ is rejected.
        bad_pkg = self.root / "x" / "BadName"
        bad_pkg.mkdir(parents=True)
        (bad_pkg / "doc.go").write_text("package badname\n")
        bad_cases = self.root / "tests" / "x" / "BadName" / "testdata" / "private"
        bad_cases.mkdir(parents=True)
        with self.assertRaisesRegex(ValueError, "Invalid component test directory"):
            private_tests.overlay(self.root)
        bad_cases.rmdir()
        bad_cases.parent.rmdir()
        bad_cases.parent.parent.rmdir()

        # Symlinked package directory under x/ is rejected.
        real_pkg = self.root / "real_target"
        real_pkg.mkdir()
        (real_pkg / "doc.go").write_text("package linked\n")
        linked_pkg = self.root / "x" / "linked"
        linked_pkg.symlink_to(real_pkg)
        linked_cases = self.root / "tests" / "x" / "linked" / "testdata" / "private"
        linked_cases.mkdir(parents=True)
        with self.assertRaisesRegex(ValueError, "Invalid component test directory"):
            private_tests.overlay(self.root)
        linked_cases.rmdir()
        linked_cases.parent.rmdir()
        linked_cases.parent.parent.rmdir()
        linked_pkg.unlink()

        # Symlinked private test directory under tests/x/ is rejected.
        ext_cases = self.root / "ext_private"
        ext_cases.mkdir()
        sym_pkg = self.root / "x" / "symdir"
        sym_pkg.mkdir(parents=True)
        (sym_pkg / "doc.go").write_text("package symdir\n")
        sym_testdata = self.root / "tests" / "x" / "symdir" / "testdata"
        sym_testdata.mkdir(parents=True)
        (sym_testdata / "private").symlink_to(ext_cases)
        with self.assertRaisesRegex(ValueError, "Invalid component test directory"):
            private_tests.overlay(self.root)
