#!/usr/bin/env python3
"""Regenerate the Mila UI Skill index from the same source reader as the MCP server."""

import argparse
from pathlib import Path
import subprocess
import sys


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="fail if the committed index is stale")
    args = parser.parse_args()

    root = Path(__file__).resolve().parents[1]
    index = root / ".agents/skills/mila-ui/references/catalog-index.md"
    command = [
        sys.executable, "scripts/build_job.py", "--",
        "go", "run", "./cmd/mila-ui-mcp", "--generate-skill-index",
    ]
    result = subprocess.run(command, cwd=root, stdout=subprocess.PIPE, check=False)
    if result.returncode:
        return result.returncode
    if args.check:
        if not index.is_file() or index.read_bytes() != result.stdout:
            print(f"{index.relative_to(root)} is stale. Run python3 scripts/generate-skill-index.py.", file=sys.stderr)
            return 1
    else:
        index.parent.mkdir(parents=True, exist_ok=True)
        index.write_bytes(result.stdout)
    return 0


if __name__ == "__main__":
    sys.exit(main())
