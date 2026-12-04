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

            def generate(command, *, cwd, env, check):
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
                        self.assertEqual(main(), status)
                        self.assertEqual((set(directory.iterdir()), directory.stat().st_mtime_ns), before)
                        self.assertEqual(asset.read_bytes(), b'fixture')
                        self.assertEqual(list(scratch.iterdir()), [])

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
