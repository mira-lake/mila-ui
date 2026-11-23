#!/usr/bin/env python3
"""Check that the pinned SDK patch reproduces every named derived source."""
import hashlib
import json
from pathlib import Path
import subprocess
import tempfile


def main():
    root = Path(__file__).resolve().parents[1] / 'enhancements/mygo-v0.10.0'
    manifest = json.loads((root / 'manifest.json').read_text())
    sdk = json.loads(subprocess.check_output(
        ['go', 'list', '-m', '-json', manifest['module']], text=True))
    if sdk.get('Version') != manifest['version'] or sdk.get('Replace'):
        raise SystemExit('requires the unmodified pinned official SDK')
    source = Path(sdk['Dir'])
    if (source / 'LICENSE').read_bytes() != (root / manifest['license']).read_bytes():
        raise SystemExit('projected SDK license differs from upstream')
    files = manifest['files']
    paths = {Path(entry['path']) for entry in files}
    if len(paths) != len(files) or any(
        p == Path('.') or p.is_absolute() or '..' in p.parts for p in paths
    ):
        raise SystemExit('invalid or duplicate SDK manifest path')
    projected = root / 'testdata/sdk'
    stored_paths = {p.relative_to(projected) for p in projected.rglob('*') if p.is_file()}
    if paths != stored_paths:
        raise SystemExit('SDK manifest and stored source paths differ')
    patch = str(root / 'sdk-enhancement.patch')
    with tempfile.TemporaryDirectory(prefix='mila-sdk-check-') as temporary:
        work = Path(temporary)
        (work / 'README.md').write_text(
            'Temporary named SDK inputs for patch reproducibility verification. '
            'No module cache writes. Removed when this check exits.\n')
        stats = subprocess.check_output(['git', 'apply', '--numstat', '-z', patch], cwd=work, text=True)
        patched = [Path(row.split('\t', 2)[-1]) for row in stats.split('\0') if row]
        if len(patched) != len(files) or set(patched) != paths:
            raise SystemExit('SDK manifest and patch paths differ')
        for entry in files:
            relative = Path(entry['path'])
            original = source / relative
            raw = original.read_bytes() if original.is_file() else None
            before = hashlib.sha256(raw).hexdigest() if raw is not None else None
            if before != entry['before']:
                raise SystemExit('SDK preimage differs: ' + str(relative))
            if raw is not None:
                destination = work / relative
                destination.parent.mkdir(parents=True, exist_ok=True)
                destination.write_bytes(raw)
        subprocess.run(['git', 'apply', '--check', patch], cwd=work, check=True)
        subprocess.run(['git', 'apply', patch], cwd=work, check=True)
        for entry in files:
            relative = Path(entry['path'])
            generated = (work / relative).read_bytes()
            stored = (projected / relative).read_bytes()
            if generated != stored or hashlib.sha256(generated).hexdigest() != entry['after']:
                raise SystemExit('patch/derived SDK source differs: ' + str(relative))
    print(f"SDK patch reproduces all {len(manifest['files'])} named derived files")


if __name__ == '__main__':
    main()
