#!/usr/bin/env python3
"""Map invariant tests into the packages they exercise for go test and go vet."""

import json
from pathlib import Path
import re
import subprocess
import sys
import tempfile


def _collect_namespace(root, tests_root, package_root, files, *, skip_names=()):
    for directory in sorted(tests_root.glob("*/testdata/private")):
        component = directory.parents[1].name
        if component in skip_names:
            continue
        package = package_root / component
        if (not re.fullmatch("[a-z][a-z0-9_]*", component)
                or (package / "doc.go").is_symlink()
                or not (package / "doc.go").is_file()
                or not directory.is_dir()
                or directory.resolve() != directory or package.resolve() != package):
            raise ValueError(f"Invalid component test directory {directory.relative_to(root)}")
        for source in sorted(directory.iterdir()):
            if (not re.fullmatch("[a-z][a-z0-9_]*_test[.]go", source.name)
                    or source.is_symlink() or not source.is_file()):
                raise ValueError(f"Invalid invariant test {source.relative_to(root)}")
            target = package / source.name
            if target.exists() or target.is_symlink():
                raise ValueError(f"Test would shadow {target.relative_to(root)}")
            files[str(target)] = str(source)


def overlay(root):
    root = root.resolve()
    files = {}
    _collect_namespace(root, root / "tests", root / "ui", files, skip_names=("x",))
    _collect_namespace(root, root / "tests" / "x", root / "x", files)
    return {"Replace": files}


def run_tests(mapping, args):
    with tempfile.TemporaryDirectory(prefix="mila-ui-tests-") as temp:
        manifest = Path(temp) / "tests.json"
        manifest.write_text(json.dumps(mapping))
        return subprocess.call(["go", "test", "-overlay=" + str(manifest), *args])


if __name__ == "__main__":
    mapping = overlay(Path(__file__).resolve().parents[1])
    if sys.argv[1:]:
        sys.exit(run_tests(mapping, sys.argv[1:]))
    json.dump(mapping, sys.stdout)
