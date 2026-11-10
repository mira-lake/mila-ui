#!/usr/bin/env python3
"""Validate MyGo catalogs and require reproducible checked-in accessors."""

import json
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]
GENERATED = ROOT / 'internal/gallery/locales/catalog_gen.go'


def main():
    before = GENERATED.read_bytes() if GENERATED.exists() else None
    result = subprocess.run(['go', 'tool', 'mygo', 'generate', '.'], cwd=ROOT,
                            stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    if result.returncode:
        print(result.stdout, end='')
        return result.returncode
    if before != GENERATED.read_bytes():
        print('MyGo catalog accessors were stale and have been regenerated. '
              'Review and include internal/gallery/locales/catalog_gen.go.', file=sys.stderr)
        return 1
    catalogs = ROOT / 'internal/gallery/locales'
    source = json.loads((catalogs / 'zh-Hans.json').read_text())
    english = json.loads((catalogs / 'en.json').read_text())
    keys = {key for key in source if not key.startswith('@')}
    pending = keys - english.keys()
    print(f'MyGo catalogs valid: {len(keys)} source messages; '
          f'{len(keys) - len(pending)} English, {len(pending)} fall back to Chinese')
    return 0


if __name__ == '__main__':
    sys.exit(main())
