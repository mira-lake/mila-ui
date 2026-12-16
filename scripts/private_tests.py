#!/usr/bin/env python3
"""Map invariant tests into the packages they exercise for go test and go vet."""

import json
import os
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
            files[target.relative_to(root).as_posix()] = source.relative_to(root).as_posix()


def overlay(root):
    root = Path(root).resolve()
    files = {}
    _collect_namespace(root, root / "tests", root / "ui", files, skip_names=("x",))
    _collect_namespace(root, root / "tests" / "x", root / "x", files)
    return {"Replace": files}


def rebase_overlay(mapping, root, cwd):
    """Express repo-relative overlay paths relative to cwd when invoked outside root."""
    root = Path(root).resolve()
    cwd = Path(cwd).resolve()
    if cwd == root:
        return mapping
    rebased = {}
    for target, source in mapping.get("Replace", {}).items():
        abs_target = root / target
        abs_source = root / source
        try:
            rel_target = Path(os.path.relpath(abs_target, cwd)).as_posix()
            rel_source = Path(os.path.relpath(abs_source, cwd)).as_posix()
        except ValueError:
            rel_target = str(abs_target)
            rel_source = str(abs_source)
        rebased[rel_target] = rel_source
    return {"Replace": rebased}


def run_tests(mapping, args, root=None):
    effective = mapping
    if root is not None:
        effective = rebase_overlay(mapping, root, Path.cwd())
    with tempfile.TemporaryDirectory(prefix="mila-ui-tests-") as temp:
        manifest = Path(temp) / "tests.json"
        manifest.write_text(json.dumps(effective, sort_keys=True))
        return subprocess.call(["go", "test", "-overlay=" + str(manifest), *args])


if __name__ == "__main__":
    repo_root = Path(__file__).resolve().parents[1]
    mapping = overlay(repo_root)
    if sys.argv[1:]:
        sys.exit(run_tests(mapping, sys.argv[1:], root=repo_root))
    json.dump(rebase_overlay(mapping, repo_root, Path.cwd()), sys.stdout, sort_keys=True)
