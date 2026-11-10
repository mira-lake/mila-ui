import importlib.util
import io
import json
from pathlib import Path
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('publisher', Path(__file__).with_name('publish-web.py'))
publisher = importlib.util.module_from_spec(spec)
spec.loader.exec_module(publisher)


class DeploymentVersionTest(unittest.TestCase):
    def test_fixed_deployment_confirms_exact_artifact(self):
        expected = dict(version='build-26', commit='source-sha', working_tree_dirty=False, wasm_sha256='wasm-sha')
        for field in (None, *expected):
            served = dict(expected)
            if field:
                served[field] = 'different'
            with self.subTest(field=field), patch.object(publisher.urllib.request, 'urlopen', return_value=io.BytesIO(json.dumps(served).encode())) as fetch:
                self.assertEqual(publisher.confirms_version('https://fixed.example/', expected), field is None)
                request = fetch.call_args.args[0]
                self.assertEqual(request.full_url, 'https://fixed.example/version.json?check=build-26')


if __name__ == '__main__':
    unittest.main()
