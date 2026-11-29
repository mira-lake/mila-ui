import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


CHECKER = Path(__file__).with_name('check-locales.py')


class CheckLocalesTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        root = Path(temp.name)
        self.gallery = root / 'gallery'
        self.shared = root / 'shared'
        for directory in (self.gallery, self.shared):
            directory.mkdir()
            self.write_catalogs(directory, {'greeting': '你好'}, {'greeting': 'Hello'})

    def write_catalogs(self, directory, source, english):
        for language, messages in (('zh-Hans', source), ('en', english)):
            filename = directory / f'{language}.json'
            filename.write_text(json.dumps(messages), encoding='utf-8')

    def run_checker(self):
        # Keep Python and SDK diagnostics together for assertions.
        return subprocess.run(
            [
                sys.executable, '-c',
                'from pathlib import Path\n'
                'from runpy import run_path\n'
                'from sys import argv, path\n'
                'path.insert(0, str(Path(argv[1]).resolve().parent))\n'
                'raise SystemExit(run_path(argv[1])["main"](*map(Path, argv[2:])))',
                str(CHECKER), str(self.gallery), str(self.shared),
            ],
            stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True,
        )

    def test_incompatible_argument_type_fails(self):
        for directory in (self.gallery, self.shared):
            with self.subTest(directory=directory.name):
                self.write_catalogs(
                    directory,
                    {'greeting': '你好，{name}', '@greeting': {'placeholders': {'name': {'type': 'String'}}}},
                    {'greeting': '{name, plural, one {# guest} other {# guests}}'},
                )
                result = self.run_checker()
                self.write_catalogs(directory, {'greeting': '你好'}, {'greeting': 'Hello'})
                self.assertNotEqual(result.returncode, 0, result.stdout)
                self.assertIn('uses name as a plural argument, which its type String cannot be', result.stdout)

    def test_language_specific_plural_forms_pass(self):
        self.write_catalogs(
            self.gallery,
            {'guests': '{count, plural, other {# 位访客}}'},
            {'guests': '{count, plural, one {# guest} other {# guests}}'},
        )
        result = self.run_checker()
        self.assertEqual(result.returncode, 0, result.stdout)

    def test_custom_shared_catalog_rejects_space_containing_keys(self):
        for key in ('filterNew label', 'filterAdd condition'):
            with self.subTest(key=key):
                self.write_catalogs(self.shared, {key: '筛选'}, {key: 'Filter'})
                result = self.run_checker()
                self.assertNotEqual(result.returncode, 0, result.stdout)
                self.assertIn(f'"{key}" is not a key', result.stdout)

    def test_direct_check_leases_persistent_cache(self):
        root = self.gallery.parent
        fake_go = root/'go'
        fake_go.write_text('''#!/usr/bin/env python3
import json
import os
from pathlib import Path

job = Path(os.environ["MILA_BUILD_JOB"])
owner = json.loads((job/"owner.json").read_text())
assert owner["group"] == os.getpgrp()
assert Path(os.environ["GOCACHE"]) == Path(os.environ["MILA_GO_CACHE_ROOT"])/"cache"
''')
        fake_go.chmod(0o755)
        scratch, cache = root/'scratch', root/'cache'
        env = dict(os.environ, PATH=str(root)+os.pathsep+os.environ['PATH'],
                   MILA_BUILD_ROOT=str(scratch), MILA_GO_CACHE_ROOT=str(cache))
        env.pop('MILA_BUILD_JOB', None)
        result = subprocess.run([sys.executable, str(CHECKER)], env=env, capture_output=True, text=True)
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertEqual(list(scratch.glob('job-*')), [])
        self.assertTrue((cache/'cache').is_dir())

    def test_omitted_runtime_argument_fails(self):
        for directory in (self.gallery, self.shared):
            with self.subTest(directory=directory.name):
                self.write_catalogs(directory, {'greeting': '你好，{name}'}, {'greeting': 'Hello'})
                result = self.run_checker()
                self.write_catalogs(directory, {'greeting': '你好'}, {'greeting': 'Hello'})
                self.assertNotEqual(result.returncode, 0, result.stdout)
                self.assertIn(f'{directory}/en.json: greeting uses placeholders [], want [name]', result.stdout)

    def test_duplicate_keys_fail_in_both_catalogs(self):
        for directory in (self.gallery, self.shared):
            with self.subTest(directory=directory.name):
                filename = directory / 'en.json'
                original = filename.read_text(encoding='utf-8')
                filename.write_text('{"greeting": "Hello", "greeting": "Hi"}', encoding='utf-8')
                result = self.run_checker()
                filename.write_text(original, encoding='utf-8')
                self.assertNotEqual(result.returncode, 0, result.stdout)
                self.assertIn(f"{filename}: duplicate key 'greeting'", result.stdout)

    def test_missing_and_orphan_keys_fail_in_both_catalogs(self):
        for directory in (self.gallery, self.shared):
            for label, source, english in (
                ('missing', {'greeting': '你好'}, {}),
                ('orphan', {}, {'greeting': 'Hello'}),
            ):
                with self.subTest(directory=directory.name, label=label):
                    self.write_catalogs(directory, source, english)
                    result = self.run_checker()
                    self.write_catalogs(directory, {'greeting': '你好'}, {'greeting': 'Hello'})
                    self.assertNotEqual(result.returncode, 0, result.stdout)
                    self.assertIn(f'{directory}/en.json: {label} English keys (1):', result.stdout)
                    self.assertIn('  greeting', result.stdout)


if __name__ == '__main__':
    unittest.main()
