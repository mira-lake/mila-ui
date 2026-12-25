#!/usr/bin/env python3
"""Compile complete Go fences and standalone app examples as external consumers."""

import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

from build_job import active_job, run_owned


ROOT = Path(__file__).resolve().parents[1]


def main():
    args = sys.argv[1:]
    # Retain optional "official" positional argument for backward compatibility
    # with existing callers, docs, and verifier tests.
    if args and args != ["official"]:
        raise SystemExit(f"unsupported arguments: {' '.join(args)}\nusage: check-doc-examples.py [official]")
    if not active_job():
        return run_owned([sys.executable, str(Path(__file__).resolve()), *args])

    module = (ROOT / "go.mod").read_text()
    go_version_match = re.search(r"^go\s+(\S+)$", module, re.M)
    mygo_version_match = re.search(
        r"^[ \t]*(?:require[ \t]+)?github\.com/egoist/mygo[ \t]+(v\S+)[ \t]*(?://.*)?$", module, re.M)
    if not go_version_match:
        raise SystemExit("go.mod must declare a Go version")
    if not mygo_version_match:
        raise SystemExit("go.mod must pin the MyGo SDK")
    go_version = go_version_match.group(1)
    mygo_version = mygo_version_match.group(1)

    complete = []
    fragments = 0
    for path in [ROOT / "README.md", *sorted((ROOT / "docs").rglob("*.md"))]:
        for index, match in enumerate(re.finditer(r"^```go\s*\n(.*?)^```\s*$", path.read_text(), re.M | re.S), 1):
            source = match.group(1)
            if not re.search(r"^package\s+\w+", source, re.M):
                fragments += 1
                continue
            complete.append((path, index, {"example.go": source}))
    if not any(path == ROOT / "README.md" for path, _, _ in complete):
        raise SystemExit("README must contain a complete, compilable consumer example")
    apps_root = ROOT / "examples/apps"
    if apps_root.is_dir():
        for app_dir in sorted(p for p in apps_root.iterdir() if p.is_dir()):
            go_files = sorted(app_dir.glob("*.go"))
            if not go_files:
                continue
            files = {go_file.name: go_file.read_text() for go_file in go_files}
            complete.append((app_dir, None, files))

    with tempfile.TemporaryDirectory(prefix="mila-doc-examples-", dir=os.environ.get("TMPDIR")) as temporary:
        work = Path(temporary)
        (work / "go.mod").write_text(
            f"module example.test/mila-ui-docs\n\ngo {go_version}\n\n"
            "require (\n github.com/mira-lake/mila-ui v0.0.0\n"
            f" github.com/egoist/mygo {mygo_version}\n)\n\n"
            f'replace github.com/mira-lake/mila-ui => "{ROOT}"\n'
        )
        (work / "go.sum").write_bytes((ROOT / "go.sum").read_bytes())
        consumer = work / "consumer"
        consumer.mkdir()
        (consumer / "consumer_test.go").write_bytes((ROOT / "scripts/testdata/consumer_test.go").read_bytes())
        for number, (path, index, files) in enumerate(complete):
            target = work / f"example{number:03}"
            target.mkdir()
            for filename, source in files.items():
                (target / filename).write_text(source)
            fence = f" Go fence {index}" if index is not None else ""
            print(f"Compile {path.relative_to(ROOT)}{fence}", flush=True)
        result = subprocess.run(
            ["go", "test", "-count=1", "-timeout=5m", "-mod=mod", "./..."], cwd=work,
            env=dict(os.environ, CGO_ENABLED="0", GOWORK="off"),
        )
        if result.returncode == 0:
            print(f"{len(complete)} complete examples; {fragments} contextual fragments require their documented host state", flush=True)
            print("Public composition smoke executed in an independent consumer module", flush=True)
        return result.returncode


if __name__ == "__main__":
    sys.exit(main())
