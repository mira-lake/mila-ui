#!/usr/bin/env python3
"""Sync component agent guides from the Skill references into Gallery embeds."""

import argparse
from pathlib import Path
import sys

SOURCE_DIR = Path(".agents/skills/mila-ui/references/components")
TARGET_DIR = Path("internal/gallery/agent_guides_gen")


def source_guides(root: Path) -> dict[str, bytes]:
    src = root / SOURCE_DIR
    if not src.is_dir():
        return {}
    guides: dict[str, bytes] = {}
    for path in sorted(src.glob("*.md"), key=lambda p: p.name):
        if path.is_file():
            guides[path.name] = path.read_bytes()
    return guides


def target_guides(root: Path) -> dict[str, bytes]:
    dst = root / TARGET_DIR
    if not dst.is_dir():
        return {}
    guides: dict[str, bytes] = {}
    for path in sorted(dst.glob("*.md"), key=lambda p: p.name):
        if path.is_file():
            guides[path.name] = path.read_bytes()
    return guides


def check(root: Path) -> int:
    expected = source_guides(root)
    actual = target_guides(root)
    if not expected:
        print(f"No component guides found under {SOURCE_DIR}.", file=sys.stderr)
        return 1
    expected_names = sorted(expected.keys())
    actual_names = sorted(actual.keys())
    if expected_names != actual_names:
        missing = sorted(set(expected_names) - set(actual_names))
        orphan = sorted(set(actual_names) - set(expected_names))
        if missing:
            print(f"{TARGET_DIR}: missing guides: {', '.join(missing)}", file=sys.stderr)
        if orphan:
            print(f"{TARGET_DIR}: orphan guides: {', '.join(orphan)}", file=sys.stderr)
        print("Run python3 scripts/generate-agent-guides.py.", file=sys.stderr)
        return 1
    drift = [name for name in expected_names if expected[name] != actual[name]]
    if drift:
        print(
            f"{TARGET_DIR}: stale guides ({', '.join(drift)}). "
            "Run python3 scripts/generate-agent-guides.py.",
            file=sys.stderr,
        )
        return 1
    return 0


def sync(root: Path) -> int:
    expected = source_guides(root)
    if not expected:
        print(f"No component guides found under {SOURCE_DIR}.", file=sys.stderr)
        return 1
    dst = root / TARGET_DIR
    dst.mkdir(parents=True, exist_ok=True)
    for existing in sorted(dst.glob("*.md"), key=lambda p: p.name):
        if existing.name not in expected:
            existing.unlink()
    for name, data in expected.items():
        path = dst / name
        if not path.is_file() or path.read_bytes() != data:
            path.write_bytes(data)
    return 0


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--check",
        action="store_true",
        help="verify embedded guides match the canonical Skill guides byte-for-byte",
    )
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[1]
    return check(root) if args.check else sync(root)


if __name__ == "__main__":
    sys.exit(main())
