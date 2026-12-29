#!/usr/bin/env python3
"""Generate compiled Gallery examples and export MCP examples and Gallery metadata."""

import argparse
import os
from pathlib import Path
import subprocess
import sys
import tempfile


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="compare against the checked-in assets")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[1]
    env = dict(os.environ, CGO_ENABLED="0")
    env.pop("MILA_GALLERY_SNAPSHOT_OUT", None)

    gen_command = [
        sys.executable, "scripts/build_job.py", "--",
        "go", "run", "./internal/tools/genexamples",
        "--out", "internal/gallery/examples_gen.go",
    ]
    if args.check:
        gen_command.append("--check")
    gen_result = subprocess.run(gen_command, cwd=root, env=env, check=False)
    if gen_result.returncode:
        return gen_result.returncode

    asset = root / "cmd/mila-ui-mcp/gallery-examples.json"
    command = [
        sys.executable, "scripts/build_job.py", "--",
        "go", "test", "-count=1", "-run", "^TestGenerateGalleryExamples$", "./internal/gallery",
    ]
    with tempfile.TemporaryDirectory(prefix=".gallery-examples-", dir=None if args.check else asset.parent) as directory:
        output = Path(directory) / asset.name
        test_env = dict(env, MILA_GALLERY_EXAMPLES_OUT=str(output))
        result = subprocess.run(command, cwd=root, env=test_env, check=False)
        if result.returncode:
            return result.returncode
        if args.check:
            if not asset.is_file() or asset.read_bytes() != output.read_bytes():
                print("Gallery usage is stale. Run python3 scripts/generate-gallery-examples.py.", file=sys.stderr)
                return 1
        else:
            output.replace(asset)

        snapshot = asset.with_name("gallery-snapshot.json")
        command = [
            sys.executable, "scripts/build_job.py", "--",
            "go", "test", "-count=1", "-run", "^TestGallerySnapshot$", "./cmd/mila-ui-mcp",
        ]
        if not args.check:
            output = Path(directory) / snapshot.name
            env["MILA_GALLERY_SNAPSHOT_OUT"] = str(output)
        result = subprocess.run(command, cwd=root, env=env, check=False)
        if not result.returncode and not args.check:
            output.replace(snapshot)
        return result.returncode


if __name__ == "__main__":
    sys.exit(main())
