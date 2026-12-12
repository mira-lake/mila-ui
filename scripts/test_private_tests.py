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
