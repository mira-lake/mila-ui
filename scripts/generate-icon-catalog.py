#!/usr/bin/env python3
"""Generate picker metadata from a pinned Lucide 1.66.0 source tarball.

Usage: python3 scripts/generate-icon-catalog.py /path/to/lucide-source.tar.gz
No network access or icon inventory changes are performed.
"""

import json
from pathlib import Path, PurePosixPath
import sys
import tarfile

ROOT = Path(__file__).resolve().parents[1]
REVISION = "a630cec77eac6568b989e87e4947a8bfe45caacd"


def generate(archive):
    destination = ROOT / "ui/iconpicker"
    with tarfile.open(archive) as source:
        root = PurePosixPath(source.getnames()[0]).parts[0] + "/"
        if root != f"lucide-{REVISION}/":
            raise ValueError("expected pinned Lucide 1.66.0 revision")
        metadata = {
            PurePosixPath(member.name).stem: json.load(source.extractfile(member))
            for member in source.getmembers()
            if member.isfile() and member.name.startswith(root + "icons/") and member.name.endswith(".json")
        }

        def resolve(name, field, seen=()):
            if name in seen:
                raise ValueError(f"cyclic metadata reference: {name}")
            values = []
            for value in metadata.get(name, {}).get(field, []):
                if value.startswith("$extends:"):
                    values.extend(resolve(value[9:], field, seen + (name,)))
                elif not value.startswith("$"):
                    values.append(value)
            return sorted(set(values))

        rows = []
        for asset in sorted((ROOT / "ui/icons/svg").glob("*.svg")):
            rows.append({
                "Name": asset.stem,
                "Categories": resolve(asset.stem, "categories") or ["other"],
                "Tags": resolve(asset.stem, "tags"),
            })
        (destination / "catalog.json").write_text(json.dumps(rows, separators=(",", ":")) + "\n")
        (destination / "LICENSE").write_bytes(source.extractfile(root + "LICENSE").read())
        print(f"Generated {len(rows)} canonical entries from Lucide {REVISION}")


if __name__ == "__main__":
    if len(sys.argv) != 2:
        raise SystemExit(__doc__)
    generate(sys.argv[1])
