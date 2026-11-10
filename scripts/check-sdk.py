#!/usr/bin/env python3
"""Check that the pinned SDK patch reproduces every named derived source."""
import hashlib
import json
from pathlib import Path
import subprocess
import tempfile


def main():
    root = Path(__file__).resolve().parents[1] / 'enhancements/mygo-v0.8.3'
    manifest = json.loads((root / 'manifest.json').read_text())
    sdk = json.loads(subprocess.check_output(
        ['go', 'list', '-m', '-json', manifest['module']], text=True))
    if sdk.get('Version') != manifest['version'] or sdk.get('Replace'):
        raise SystemExit('requires the unmodified pinned official SDK')
    with tempfile.TemporaryDirectory(prefix='mila-sdk-check-') as temporary:
        work = Path(temporary)
        (work / 'README.md').write_text(
            'Temporary named SDK inputs for patch reproducibility verification. '
            'No module cache writes. Removed when this check exits.\n')
        for entry in manifest['files']:
            relative = Path(entry['path'])
            if relative.is_absolute() or '..' in relative.parts:
                raise SystemExit('invalid SDK manifest path: ' + str(relative))
            if entry['before'] is not None:
                raw = (Path(sdk['Dir']) / relative).read_bytes()
                if hashlib.sha256(raw).hexdigest() != entry['before']:
                    raise SystemExit('SDK preimage differs: ' + str(relative))
                destination = work / relative
                destination.parent.mkdir(parents=True, exist_ok=True)
                destination.write_bytes(raw)
        patch = str(root / 'sdk-enhancement.patch')
        subprocess.run(['git', 'apply', '--check', patch], cwd=work, check=True)
        subprocess.run(['git', 'apply', patch], cwd=work, check=True)
        for entry in manifest['files']:
            relative = Path(entry['path'])
            generated = (work / relative).read_bytes()
            stored = (root / 'testdata/sdk' / relative).read_bytes()
            if generated != stored or hashlib.sha256(generated).hexdigest() != entry['after']:
                raise SystemExit('patch/derived SDK source differs: ' + str(relative))
    print(f"SDK patch reproduces all {len(manifest['files'])} named derived files")


if __name__ == '__main__':
    main()
