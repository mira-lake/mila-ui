#!/usr/bin/env python3
"""Record the Go usage shown on the default English Gallery detail pages."""

import argparse
import os
from pathlib import Path
import subprocess
import sys
import tempfile


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="compare against the checked-in asset")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[1]
    asset = root / "cmd/mila-ui-mcp/gallery-examples.json"
    command = [
        sys.executable, "scripts/build_job.py", "--",
        "go", "test", "-count=1", "-run", "^TestGenerateGalleryExamples$", "./internal/gallery",
    ]
    with tempfile.TemporaryDirectory(prefix=".gallery-examples-", dir=None if args.check else asset.parent) as directory:
        output = Path(directory) / asset.name
        env = dict(os.environ, CGO_ENABLED="0", MILA_GALLERY_EXAMPLES_OUT=str(output))
        result = subprocess.run(command, cwd=root, env=env, check=False)
        if result.returncode:
            return result.returncode
        if args.check:
            if not asset.is_file() or asset.read_bytes() != output.read_bytes():
                print("Gallery usage is stale. Run python3 scripts/generate-gallery-examples.py.", file=sys.stderr)
                return 1
        else:
            output.replace(asset)
    return 0


if __name__ == "__main__":
    sys.exit(main())
