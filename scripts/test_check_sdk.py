import importlib.util
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch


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
                              env=dict(os.environ, GOWORK=workspace, GOPROXY='off', GITHUB_REF=''),
                              capture_output=True, text=True, timeout=30)

    def test_gallery_version_follows_release_tags(self):
        with patch.object(check, 'ROOT', self.root):
            check.check_gallery_version('refs/heads/main')
            (self.root/'mygo.json').write_text('{"version":"0.2.0"}')
            check.check_gallery_version('refs/tags/v0.2.0')
            with self.assertRaisesRegex(ValueError, 'mygo.json'):
                check.check_gallery_version('refs/tags/v0.3.0')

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

