from contextlib import redirect_stdout
import io
import os
from pathlib import Path
import runpy
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

SCRIPTS = Path(__file__).resolve().parent


class ExampleScriptsTest(unittest.TestCase):
    def test_gallery_check_leaves_asset_directory_untouched(self):
        main = runpy.run_path(str(SCRIPTS/'generate-gallery-examples.py'))['main']
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            directory = root/'cmd/mila-ui-mcp'
            directory.mkdir(parents=True)
            asset = directory/'gallery-examples.json'
            asset.write_bytes(b'fixture')
            scratch = root/'scratch'
            scratch.mkdir()
            before = (set(directory.iterdir()), directory.stat().st_mtime_ns)
            calls = []
            gen_status = 0

            def generate(command, *, cwd, env, check):
                calls.append(command)
                self.assertEqual(env['CGO_ENABLED'], '0')
                self.assertEqual(cwd, root)
                if 'genexamples' in ' '.join(command):
                    self.assertIn('--check', command)
                    self.assertEqual(set(directory.iterdir()), before[0])
                    return subprocess.CompletedProcess(command, gen_status)
                if './cmd/mila-ui-mcp' in command:
                    self.assertNotIn('MILA_GALLERY_SNAPSHOT_OUT', env)
                    return subprocess.CompletedProcess(command, 0)
                output = Path(env['MILA_GALLERY_EXAMPLES_OUT'])
                self.assertEqual(output.parent.parent, scratch)
                self.assertEqual(set(directory.iterdir()), before[0])
                output.write_bytes(content)
                return subprocess.CompletedProcess(command, 0)

            with (patch.dict(main.__globals__, __file__=str(root/'scripts/generate-gallery-examples.py')),
                  patch.object(sys, 'argv', ['generate-gallery-examples.py', '--check']),
                  patch.object(tempfile, 'tempdir', str(scratch)),
                  patch.object(subprocess, 'run', side_effect=generate)):
                for content, status in ((b'fixture', 0), (b'stale', 1)):
                    with self.subTest(status=status):
                        calls.clear()
                        self.assertEqual(main(), status)
                        self.assertEqual(len(calls), 2 if status else 3)
                        self.assertIn('./internal/tools/genexamples', calls[0])
                        self.assertIn('^TestGenerateGalleryExamples$', calls[1])
                        self.assertEqual((set(directory.iterdir()), directory.stat().st_mtime_ns), before)
                        self.assertEqual(asset.read_bytes(), b'fixture')
                        self.assertEqual(list(scratch.iterdir()), [])
                # Stale compiled examples fail fast before running TestGenerateGalleryExamples.
                calls.clear()
                gen_status = 1
                self.assertEqual(main(), 1)
                self.assertEqual(len(calls), 1)
                self.assertIn('./internal/tools/genexamples', calls[0])

    def test_gallery_generate_runs_genexamples_then_updates_json(self):
        main = runpy.run_path(str(SCRIPTS/'generate-gallery-examples.py'))['main']
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            directory = root/'cmd/mila-ui-mcp'
            directory.mkdir(parents=True)
            asset = directory/'gallery-examples.json'
            asset.write_bytes(b'old')
            calls = []

            def generate(command, *, cwd, env, check):
                calls.append(command)
                if 'genexamples' in ' '.join(command):
                    self.assertNotIn('--check', command)
                    return subprocess.CompletedProcess(command, 0)
                if './cmd/mila-ui-mcp' in command:
                    self.assertEqual(asset.read_bytes(), b'fresh')
                    Path(env['MILA_GALLERY_SNAPSHOT_OUT']).write_bytes(b'metadata')
                else:
                    Path(env['MILA_GALLERY_EXAMPLES_OUT']).write_bytes(b'fresh')
                return subprocess.CompletedProcess(command, 0)

            with (patch.dict(main.__globals__, __file__=str(root/'scripts/generate-gallery-examples.py')),
                  patch.object(sys, 'argv', ['generate-gallery-examples.py']),
                  patch.object(subprocess, 'run', side_effect=generate)):
                self.assertEqual(main(), 0)
            self.assertEqual(len(calls), 3)
            self.assertIn('^TestGallerySnapshot$', calls[2])
            self.assertEqual((directory/'gallery-snapshot.json').read_bytes(), b'metadata')
            self.assertIn('./internal/tools/genexamples', calls[0])
            self.assertIn('^TestGenerateGalleryExamples$', calls[1])
            self.assertEqual(asset.read_bytes(), b'fresh')

    def test_doc_example_summary_requires_success_and_allows_missing_tmpdir(self):
        main = runpy.run_path(str(SCRIPTS/'check-doc-examples.py'))['main']
        environment = {key: value for key, value in os.environ.items() if key != 'TMPDIR'}
        for status in (0, 7):
            with self.subTest(status=status), redirect_stdout(io.StringIO()) as output:
                with (patch.dict(main.__globals__, active_job=lambda: True),
                      patch.dict(os.environ, environment, clear=True),
                      patch.object(sys, 'argv', ['check-doc-examples.py', 'official']),
                      patch.object(subprocess, 'run', return_value=subprocess.CompletedProcess([], status))):
                    self.assertEqual(main(), status)
                self.assertEqual('Public composition smoke executed' in output.getvalue(), status == 0)
                self.assertEqual('contextual fragments require' in output.getvalue(), status == 0)

    def test_doc_examples_run_the_pinned_consumer_in_both_invocations(self):
        main = runpy.run_path(str(SCRIPTS/'check-doc-examples.py'))['main']
        module_name = (SCRIPTS.parent/'go.mod').read_text().split()[1]
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            for directory in ('docs/architecture', 'docs/components', 'examples/apps/demo', 'scripts/testdata'):
                (root/directory).mkdir(parents=True)
            (root/'go.sum').write_bytes(b'checksums')
            (root/'README.md').write_text('```go\npackage readme\n```\n')
            (root/'docs/architecture/display.md').write_text('```go\npackage display\n```\n')
            (root/'docs/components/demo.md').write_text('```go\nview()\n```\n```go\npackage demo\n```\n')
            (root/'examples/apps/demo/main.go').write_text('package main\n')
            (root/'examples/apps/demo/helper.go').write_text('package main\nfunc helper() {}\n')
            (root/'examples/apps/demo/main_test.go').write_text('package main\n')
            (root/'scripts/testdata/consumer_test.go').write_bytes(b'package consumer_test\n')

            def run(command, *, cwd, env):
                self.assertEqual(command, ['go', 'test', '-count=1', '-timeout=5m', '-mod=mod', './...'])
                self.assertEqual((env['CGO_ENABLED'], env['GOWORK']), ('0', 'off'))
                self.assertNotEqual(cwd, root)
                module = (cwd/'go.mod').read_text()
                self.assertIn('go 1.27.4\n', module)
                self.assertIn(f'github.com/egoist/mygo {version}\n', module)
                self.assertIn(f'replace {module_name} => "{root}"', module)
                self.assertEqual((cwd/'go.sum').read_bytes(), b'checksums')
                self.assertEqual((cwd/'consumer/consumer_test.go').read_bytes(), b'package consumer_test\n')
                self.assertEqual([p.read_text() for p in sorted(cwd.glob('example*/example.go'))],
                                 ['package readme\n', 'package display\n', 'package demo\n'])
                app_files = {p.name: p.read_text() for p in sorted((cwd/'example003').glob('*.go'))}
                self.assertEqual(app_files, {
                    'helper.go': 'package main\nfunc helper() {}\n',
                    'main.go': 'package main\n',
                    'main_test.go': 'package main\n',
                })
                return subprocess.CompletedProcess(command, 0)

            for args, version in (([], 'v1.0.0'), (['official'], 'v1.0.1')):
                (root/'go.mod').write_text(
                    f'module {module_name}\n\ngo 1.27.4\n\nrequire github.com/egoist/mygo {version}\n')
                with (self.subTest(args=args), redirect_stdout(io.StringIO()) as output,
                      patch.dict(main.__globals__, ROOT=root, active_job=lambda: True),
                      patch.object(sys, 'argv', ['check-doc-examples.py', *args]),
                      patch.object(subprocess, 'run', side_effect=run) as execute):
                    self.assertEqual(main(), 0)
                    execute.assert_called_once()
                    self.assertIn('4 complete examples; 1 contextual fragments', output.getvalue())

    def test_doc_examples_reject_unsupported_arguments_before_starting_job(self):
        main = runpy.run_path(str(SCRIPTS/'check-doc-examples.py'))['main']
        for args in (['unknown'], ['official', 'extra']):
            with (self.subTest(args=args), patch.object(sys, 'argv', ['check-doc-examples.py', *args]),
                  patch.dict(main.__globals__, active_job=lambda: self.fail('unexpected build job')),
                  self.assertRaises(SystemExit) as error):
                main()
            self.assertIn(' '.join(args), str(error.exception))
            self.assertIn('usage: check-doc-examples.py [official]', str(error.exception))
