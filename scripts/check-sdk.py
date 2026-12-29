#!/usr/bin/env python3
"""Verify the MyGo requirement, selected module and source against go.sum."""
import base64
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys


MODULE = 'github.com/egoist/mygo'
ROOT = Path(__file__).resolve().parents[1]


def go_json(*args):
    return json.loads(subprocess.check_output(['go', *args], cwd=ROOT))


def required_version(module):
    requirements = [r for r in module.get('Require', []) if r['Path'] == MODULE]
    if len(requirements) != 1 or requirements[0].get('Indirect'):
        raise ValueError(f'go.mod must directly require {MODULE}')
    version = requirements[0]['Version']
    if not version.startswith('v1.'):
        raise ValueError(f'go.mod must pin MyGo v1, found {version}')
    if any(r['Old']['Path'] == MODULE for r in module.get('Replace', [])):
        raise ValueError(f'go.mod must not replace {MODULE}')
    return version


def checksum(files):
    """Go h1 hashes the sorted SHA-256 inventory, including module-relative names."""
    digest = hashlib.sha256()
    for name, path in sorted(files):
        if path.is_symlink() or not path.is_file() or '\n' in name:
            raise ValueError(f'invalid SDK file: {name}')
        file_hash = hashlib.sha256()
        with path.open('rb') as stream:
            for chunk in iter(lambda: stream.read(1024 * 1024), b''):
                file_hash.update(chunk)
        digest.update(f'{file_hash.hexdigest()}  {name}\n'.encode())
    return 'h1:' + base64.b64encode(digest.digest()).decode()


def verify_sdk(version, sdk, sums):
    if 'Replace' in sdk:
        raise ValueError(f'Go selected a replacement for {MODULE}, check go.mod and go.work')
    if sdk.get('Main') or sdk.get('Indirect'):
        raise ValueError(f'{MODULE} must resolve to a direct dependency')
    if sdk.get('Path') != MODULE or sdk.get('Version') != version:
        raise ValueError(f'expected {MODULE} {version}, got {sdk.get("Path")} {sdk.get("Version")}')
    for key, suffix in [('Sum', ''), ('GoModSum', '/go.mod')]:
        target = version + suffix
        entries = [row for row in sums if row[:2] == [MODULE, target]]
        if entries != [[MODULE, target, sdk.get(key)]]:
            raise ValueError(f'missing or inconsistent go.sum checksum for {MODULE} {target}')
    if not sdk.get('Dir') or not sdk.get('GoMod'):
        raise ValueError(f'missing SDK sources, run go mod download {MODULE}')

    # go list can report cached sums even if unpacked files have changed.
    source = Path(sdk['Dir'])
    mod = Path(sdk['GoMod'])
    if checksum([('go.mod', mod)]) != sdk['GoModSum'] or mod.read_bytes() != (source/'go.mod').read_bytes():
        raise ValueError('SDK go.mod checksum mismatch')
    if (go_json('mod', 'edit', '-json', str(mod)).get('Module') or {}).get('Path') != MODULE:
        raise ValueError(f'SDK go.mod must declare {MODULE}')
    files = ((f'{MODULE}@{version}/{path.relative_to(source).as_posix()}', path)
             for path in source.rglob('*') if not path.is_dir() or path.is_symlink())
    if checksum(files) != sdk['Sum']:
        raise ValueError('SDK source checksum mismatch')


def check_gallery_version(ref):
    if ref.startswith('refs/tags/v'):
        tag = ref.removeprefix('refs/tags/')
        version = json.loads((ROOT/'mygo.json').read_text())['version']
        if tag != 'v' + version:
            raise ValueError(f'mygo.json version {version} does not match release tag {tag}')


def main():
    check_gallery_version(os.environ.get('GITHUB_REF', ''))
    version = required_version(go_json('mod', 'edit', '-json', 'go.mod'))
    sums = [line.split() for line in (ROOT/'go.sum').read_text().splitlines()]
    sdk = go_json('list', '-mod=readonly', '-m', '-json', MODULE)
    verify_sdk(version, sdk, sums)
    print(f'Verified {MODULE} {version} and both go.sum checksums')


if __name__ == '__main__':
    try:
        main()
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        sys.exit(str(error))
