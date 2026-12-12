import hashlib
import importlib.util
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest


SCRIPT = Path(__file__).with_name('check-sdk.py').resolve()
spec = importlib.util.spec_from_file_location('check_sdk', SCRIPT)
check = importlib.util.module_from_spec(spec)
spec.loader.exec_module(check)


class SDKCheckTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        (self.root/'scripts').mkdir()
        shutil.copyfile(SCRIPT, self.root/'scripts/check-sdk.py')
        for name in ('go.mod', 'go.sum'):
            shutil.copyfile(check.ROOT/name, self.root/name)

    def run_check(self, workspace='off'):
        return subprocess.run([sys.executable, 'scripts/check-sdk.py'], cwd=self.root,
                              env=dict(os.environ, GOWORK=workspace, GOPROXY='off'),
                              capture_output=True, text=True, timeout=30)

    def test_resolved_sdk_matches_repository_pin_and_checksums(self):
        result = self.run_check()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn(check.MODULE + ' v1.', result.stdout)
        for name in ('go.mod', 'go.sum'):
            self.assertEqual((self.root/name).read_bytes(), (check.ROOT/name).read_bytes())

    def test_replacement_rejected_before_module_lookup(self):
        with (self.root/'go.mod').open('a') as module:
            module.write(f'\nreplace {check.MODULE} => ./local\n')
        result = self.run_check()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('must not replace', result.stderr)

    def test_workspace_cannot_replace_the_selected_sdk(self):
        go = next(line for line in (self.root/'go.mod').read_text().splitlines() if line.startswith('go '))
        (self.root/'local').mkdir()
        (self.root/'local/go.mod').write_text(f'module {check.MODULE}\n{go}\n')
        workspace = self.root/'go.work'
        workspace.write_text(f'{go}\nuse .\nreplace {check.MODULE} => ./local\n')
        result = self.run_check(str(workspace))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('replacement', result.stderr)

    def test_both_checksum_records_are_required_and_never_repaired(self):
        path = self.root/'go.sum'
        lines = path.read_text().splitlines(keepends=True)
        for metadata in (False, True):
            with self.subTest(metadata=metadata):
                remaining = ''.join(line for line in lines if not (
                    line.startswith(check.MODULE + ' ') and ('/go.mod ' in line) == metadata))
                path.write_text(remaining)
                result = self.run_check()
                self.assertNotEqual(result.returncode, 0)
                self.assertIn('go.sum', result.stderr)
                self.assertEqual(path.read_text(), remaining)

    def test_requirement_must_be_direct_and_unique(self):
        req = dict(Path=check.MODULE, Version='v1.0.0')
        for requires in ([], [req, req], [dict(req, Indirect=True)], [dict(req, Version='v0.1.0')]):
            with self.subTest(requires=requires), self.assertRaisesRegex(ValueError, 'go.mod'):
                check.required_version(dict(Require=requires))

    def test_selection_and_downloaded_files_are_checked_independently(self):
        version = 'v1.0.0'
        source = self.root/'sdk'
        source.mkdir()
        mod = self.root/'cached.mod'
        mod.write_text(f'module {check.MODULE}\n')
        shutil.copyfile(mod, source/'go.mod')
        sdk = dict(Path=check.MODULE, Version=version, Dir=str(source), GoMod=str(mod),
                   Sum=check.checksum([(f'{check.MODULE}@{version}/go.mod', source/'go.mod')]),
                   GoModSum=check.checksum([('go.mod', mod)]))
        sums = [[check.MODULE, version, sdk['Sum']], [check.MODULE, version+'/go.mod', sdk['GoModSum']]]
        check.verify_sdk(version, sdk, sums)
        for change in (dict(Path='example.org/sdk'), dict(Version='v1.1.0'), dict(Replace={}),
                       dict(Dir=''), dict(GoMod=''), dict(Sum='invalid'), dict(GoModSum='invalid')):
            with self.subTest(change=change), self.assertRaises(ValueError):
                check.verify_sdk(version, dict(sdk, **change), sums)
        (source/'extra.go').write_text('package sdk\n')
        with self.assertRaisesRegex(ValueError, 'source checksum'):
            check.verify_sdk(version, sdk, sums)
        mod.write_text('module example.org/sdk\n')
        with self.assertRaisesRegex(ValueError, 'go.mod checksum'):
            check.verify_sdk(version, sdk, sums)


class ArchivedPatchTest(unittest.TestCase):
    def test_archived_sources_round_trip_without_an_installed_sdk(self):
        manifest_path, = (check.ROOT/'enhancements').glob('*/manifest.json')
        archive = manifest_path.parent
        manifest = json.loads(manifest_path.read_text())
        self.assertEqual(manifest['module'], check.MODULE)
        self.assertEqual(archive.name, 'mygo-' + manifest['version'])
        self.assertEqual(hashlib.sha256((archive/manifest['license']).read_bytes()).hexdigest(),
                         'f0b56f4ab53beb6e18c5e155219c2e2b6000b5475c0ae3ddb3af3894fd9349b4')
        files = manifest['files']
        paths = {Path(entry['path']) for entry in files}
        self.assertTrue(paths)
        self.assertEqual(len(paths), len(files))
        stored = archive/'testdata/sdk'
        self.assertEqual(paths, {p.relative_to(stored) for p in stored.rglob('*') if p.is_file()})
        patch, = archive.glob('*.patch')
        with tempfile.TemporaryDirectory() as tmp:
            work = Path(tmp)/'sdk'
            shutil.copytree(stored, work)
            stats = subprocess.check_output(['git', 'apply', '--numstat', '-z', patch], cwd=work, text=True)
            self.assertCountEqual(paths, [Path(row.split('\t', 2)[-1]) for row in stats.split('\0') if row])
            subprocess.run(['git', 'apply', '--reverse', patch], cwd=work, check=True)
            for entry in files:
                path = work/entry['path']
                before = hashlib.sha256(path.read_bytes()).hexdigest() if path.exists() else None
                self.assertEqual(before, entry['before'], entry['path'])
            subprocess.run(['git', 'apply', '--check', patch], cwd=work, check=True)
            subprocess.run(['git', 'apply', patch], cwd=work, check=True)
            for entry in files:
                raw = (work/entry['path']).read_bytes()
                self.assertEqual(hashlib.sha256(raw).hexdigest(), entry['after'], entry['path'])
                self.assertEqual(raw, (stored/entry['path']).read_bytes(), entry['path'])
