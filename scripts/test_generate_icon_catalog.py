import io
import json
from pathlib import Path
import runpy
import shutil
import subprocess
import sys
import tarfile
import tempfile
import unittest


class IconCatalogTest(unittest.TestCase):
    def test_uses_its_checkout_and_reads_only_regular_metadata_files(self):
        generator = Path(__file__).with_name('generate-icon-catalog.py')
        revision = runpy.run_path(str(generator))['REVISION']
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            checkout = root/'checkout'
            script = checkout/'scripts'/generator.name
            script.parent.mkdir(parents=True)
            shutil.copyfile(generator, script)
            picker = checkout/'ui/iconpicker'
            picker.mkdir(parents=True)
            icons = checkout/'ui/icons/svg'
            icons.mkdir(parents=True)
            (icons/'sample.svg').touch()
            archive = root/'source.tar'
            archive_root = f'lucide-{revision}'
            with tarfile.open(archive, 'w') as source:
                for directory in (archive_root+'/icons/directory.json', archive_root):
                    entry = tarfile.TarInfo(directory)
                    entry.type = tarfile.DIRTYPE
                    source.addfile(entry)
                for filename, data in (
                    ('icons/sample.json', b'{"categories":["shapes"],"tags":["sample"]}'),
                    ('LICENSE', b'fixture text'),
                ):
                    entry = tarfile.TarInfo(archive_root+'/'+filename)
                    entry.size = len(data)
                    source.addfile(entry, io.BytesIO(data))
            result = subprocess.run([sys.executable, str(script), str(archive)], cwd=root,
                                    capture_output=True, text=True)
            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
            self.assertEqual(json.loads((picker/'catalog.json').read_text()),
                             [{'Name': 'sample', 'Categories': ['shapes'], 'Tags': ['sample']}])


if __name__ == '__main__':
    unittest.main()
