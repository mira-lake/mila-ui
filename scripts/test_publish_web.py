import importlib.util
import io
import json
import os
from pathlib import Path
import tempfile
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



class PayloadLifecycleTest(unittest.TestCase):
    def test_publication_keeps_receipt_not_payload(self):
        import os
        import subprocess
        import tempfile
        from build_job import BuildJob
        for fail, branch in ((False, 'main'), (True, 'main'), (False, 'typeface-trial')):
            with self.subTest(fail=fail), tempfile.TemporaryDirectory() as temp:
                root=Path(temp);record=root/'records';goroot=root/'go'
                (goroot/'lib/wasm').mkdir(parents=True)
                (goroot/'lib/wasm/wasm_exec.js').write_text('runtime')
                credentials=root/'credentials';credentials.write_text('CLOUDFLARE_ACCOUNT_ID=fixture\nCLOUDFLARE_API_TOKEN=fixture\n')
                config=root/'config.json';config.write_text(json.dumps({'output':str(record),'credentials':str(credentials),'project':'example','branch':branch}))
                def output(args, **_):
                    if args[:2]==['git','rev-parse']:return 'sha\n'
                    if args[:2]==['git','status']:return ''
                    return str(goroot)+'\n'
                def build(args, **_):
                    if '-o' in args:
                        payload=Path(args[args.index('-o')+1]);payload.write_bytes(b'wasm')
                        if fail:raise subprocess.CalledProcessError(1,args)
                def api(path,*args,**_):
                    if path.endswith('/projects'):return [{'name':'example'}]
                    if path.endswith('upload-token'):return {'jwt':'fixture'}
                    if path.endswith('check-missing'):return []
                    if path.endswith('/deployments'):
                        self.assertIn(('\r\n\r\n'+branch+'\r\n').encode(),args[2])
                    return {'id':'deployment','url':'https://fixed.example','latest_stage':{'status':'success'}}
                with BuildJob(root/'scratch', root/'cache-store') as job, patch.dict(os.environ,job.env), patch.object(publisher.sys,'argv',['publish-web.py','--config',str(config)]), patch.object(publisher.subprocess,'run',side_effect=build), patch.object(publisher.subprocess,'check_output',side_effect=output), patch.object(publisher,'api',side_effect=api), patch.object(publisher,'confirms_version',return_value=True):
                    scratch=job.path
                    if fail:
                        with self.assertRaises(subprocess.CalledProcessError):publisher.main()
                    else:publisher.main()
                self.assertFalse(scratch.exists())
                self.assertEqual(list(record.rglob('*.wasm')),[])
                self.assertEqual(list(record.rglob('*.gz')),[])
                self.assertEqual((record/'build-1/deployment.json').exists(),not fail)


class TypefaceAssetsTest(unittest.TestCase):
    def test_full_font_payload_and_licenses_are_packaged_without_ttf(self):
        import tempfile
        with tempfile.TemporaryDirectory() as tmp:
            public = Path(tmp)
            (public/'assets').mkdir()
            script = publisher.copy_typeface_assets(public)
            faces = json.loads((public/'fonts.json').read_text())
            self.assertEqual(len(faces), 3)
            self.assertTrue((public/'assets'/script).is_file())
            self.assertTrue((public/'font-licenses/geist-OFL.txt').is_file())
            self.assertTrue((public/'font-licenses/noto-OFL.txt').is_file())
            self.assertFalse(list(public.rglob('*.ttf')))
            import hashlib
            for face in faces:
                data = (public/face['asset']).read_bytes()
                self.assertEqual(hashlib.sha256(data).hexdigest(), face['sha256'])
                self.assertEqual(len(data), face['bytes'])


class LocalPreviewTest(unittest.TestCase):
    def test_empty_home_builds_without_configuration_or_credentials(self):
        from build_job import BuildJob
        for custom_output in (False, True):
            with self.subTest(custom_output=custom_output), tempfile.TemporaryDirectory() as temp:
                root = Path(temp)
                goroot = root/'go'
                (goroot/'lib/wasm').mkdir(parents=True)
                (goroot/'lib/wasm/wasm_exec.js').write_text('runtime')
                output_root = root/'chosen' if custom_output else root/'.cache/mila-ui/web-preview'
                argv = ['publish-web.py', '--build-only']
                if custom_output:
                    argv += ['--output', str(output_root)]

                def output(args, **_):
                    if args[:2] == ['git', 'rev-parse']:
                        return 'source-sha\n'
                    if args[:2] == ['git', 'status']:
                        return ''
                    return str(goroot)+'\n'

                def build(args, **_):
                    if '-o' in args:
                        Path(args[args.index('-o')+1]).write_bytes(b'wasm')

                with BuildJob(root/'scratch', root/'cache-store') as job, patch.dict(os.environ, job.env), patch.object(publisher.Path, 'home', return_value=root), patch.object(publisher.sys, 'argv', argv), patch.object(publisher.subprocess, 'run', side_effect=build), patch.object(publisher.subprocess, 'check_output', side_effect=output), patch.object(publisher, 'api', side_effect=AssertionError('local build attempted publication')):
                    publisher.main()
                public = output_root/'build-1/public'
                self.assertTrue((public/'index.html').is_file())
                html = (public/'index.html').read_text()
                self.assertLess(html.index('await window.prepareMilaTypeface();'), html.index('new Go()'))
                self.assertNotIn('font-trial', (public/'index.html').read_text())
                self.assertTrue((public/'fonts.json').is_file())
                self.assertEqual(json.loads((public/'version.json').read_text())['interface_font'], 'geist-noto-sc')
                self.assertEqual(len(list((public/'assets').glob('*.wasm.gz'))), 1)
                self.assertEqual(json.loads((public/'version.json').read_text())['commit'], 'source-sha')
                self.assertFalse((output_root/'build-1/deployment.json').exists())

    def test_unconfigured_publication_fails_before_compilation(self):
        with tempfile.TemporaryDirectory() as temp, patch.object(publisher.Path, 'home', return_value=Path(temp)), patch.object(publisher.sys, 'argv', ['publish-web.py']), patch.object(publisher.subprocess, 'run') as build, patch.object(publisher, 'api') as api, patch('sys.stderr', new_callable=io.StringIO) as errors:
            with self.assertRaises(SystemExit) as result:
                publisher.main()
            self.assertEqual(result.exception.code, 2)
            self.assertIn('--build-only', errors.getvalue())
            build.assert_not_called()
            api.assert_not_called()


if __name__ == '__main__':
    unittest.main()
