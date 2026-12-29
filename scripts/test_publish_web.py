from contextlib import contextmanager, nullcontext
from functools import cache
import gzip
import hashlib
import importlib.util
import io
import json
import os
from pathlib import Path
import shutil
import ssl
import tempfile
import subprocess
import sys
import unittest
import urllib.error
from test_worktree import Repository
from unittest.mock import call, patch

import web_catalog
from build_job import BuildJob

spec = importlib.util.spec_from_file_location('publisher', Path(__file__).with_name('publish-web.py'))
publisher = importlib.util.module_from_spec(spec)
spec.loader.exec_module(publisher)
_REAL_SUBPROCESS_RUN = subprocess.run
_REAL_COMPRESS_BROTLI = publisher.compress_brotli
_REAL_DECOMPRESS_BROTLI = publisher.decompress_brotli

# Minimal valid WebAssembly module exporting answer() -> i32 (42), plus a 32-byte
# pseudo-random custom section so both gzip-9 and Brotli exceed 10 bytes and split
# under PAGE_ASSET_LIMIT = 10 tests.
_MINIMAL_WASM = (
    b'\x00asm\x01\x00\x00\x00'
    b'\x01\x05\x01\x60\x00\x01\x7f'
    b'\x03\x02\x01\x00'
    b'\x07\x0a\x01\x06answer\x00\x00'
    b'\x0a\x06\x01\x04\x00\x41\x2a\x0b'
    b'\x00\x22\x01p' + bytes((i * 73 + 19) & 0xff for i in range(32))
)


def _real_compress_brotli(data, quality=publisher.BROTLI_PUBLISH_QUALITY):
    with patch.object(subprocess, 'run', _REAL_SUBPROCESS_RUN):
        return _REAL_COMPRESS_BROTLI(data, quality=quality)


def _real_decompress_brotli(data):
    with patch.object(subprocess, 'run', _REAL_SUBPROCESS_RUN):
        return _REAL_DECOMPRESS_BROTLI(data)


@cache
def _real_catalog():
    return web_catalog.load_catalog(publisher.ROOT)


@contextmanager
def _publish_job(root):
    # Join the caller's job before replacing its environment. The fixture
    # never calls BuildJob.run, so it cannot own nested compiler commands.
    catalog = _real_catalog()
    with (BuildJob(root/'scratch', root/'cache-store') as job,
          patch.dict(os.environ, job.env),
          patch.object(web_catalog, 'load_catalog', return_value=catalog)):
        yield job


class WasmModulePathTest(unittest.TestCase):
    def test_only_portable_replacements_can_be_published(self):
        publisher.check_wasm_module_paths(b"deps\n=>\texample.org/sdk\tv1.2.0\n")
        publisher.check_wasm_module_paths(b"deps\n=>\t./sdk\t(devel)\n")
        for target in (b"/tmp/job/sdk", rb"C:\\build\\sdk", rb"\\\\host\\sdk"):
            with self.subTest(target=target), self.assertRaisesRegex(RuntimeError, "absolute replacement"):
                publisher.check_wasm_module_paths(b"deps\n=>\t" + target + b"\t(devel)\n")


class BuildNumberTest(unittest.TestCase):
    def test_recovers_sparse_records_and_preserves_high_water_mark(self):
        from concurrent.futures import ThreadPoolExecutor
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            for number in (1, 40):
                (root/f'build-{number}').mkdir()
            counter = root/'build-counter.json'
            for marker, expected in (('', 41), ('{', 42), ('null', 43),
                                     ('{"last_build":90}', 91)):
                counter.write_text(marker)
                self.assertEqual(publisher.next_build_number(root), expected)
                self.assertTrue((root/f'build-{expected}').is_dir())
            with ThreadPoolExecutor(max_workers=4) as pool:
                numbers = list(pool.map(publisher.next_build_number, [root] * 8))
            self.assertEqual(sorted(numbers), list(range(92, 100)))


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


class PagesDeploymentTest(unittest.TestCase):
    def test_reads_target_and_only_creates_after_a_not_found(self):
        with tempfile.TemporaryDirectory() as tmp:
            credentials = Path(tmp)/'credentials'
            credentials.write_text('CLOUDFLARE_ACCOUNT_ID=fixture\nCLOUDFLARE_API_TOKEN=token\n')
            config = dict(credentials=str(credentials), project='example', branch='trial')
            base = '/accounts/fixture/pages/projects'
            target = base+'/example'
            existing = {'production_branch': 'main'}
            for status in (None, 404, 403, 429):
                with self.subTest(status=status):
                    replies = [existing] if status is None else [publisher.PagesHTTPError(status, [])]
                    if status == 404:
                        replies.extend([None, existing])
                    with patch.object(publisher, 'api', side_effect=replies) as request:
                        if status in (None, 404):
                            self.assertEqual(publisher.pages_destination(config, False),
                                             (target, 'token', 'main', 'trial'))
                        else:
                            with self.assertRaises(publisher.PagesHTTPError) as raised:
                                publisher.pages_destination(config, False)
                            self.assertEqual(raised.exception.status, status)
                    expected = [call(target, 'token')]
                    if status == 404:
                        expected.extend([call(base, 'token', 'POST', {'name': 'example', 'production_branch': 'main'}),
                                         call(target, 'token')])
                    self.assertEqual(request.call_args_list, expected)

    def test_bounded_polling_and_latest_receipt(self):
        success = {'id': 'fixture', 'url': 'https://fixed.example', 'latest_stage': {'status': 'success'}}
        cases = (
            'recover', '404-8000009-recover', '404-8000009-exhausted', '404-other',
            '408', '429', 'permanent', 'failed', 'unconfirmed', 'replace-fails',
        )
        for case in cases:
            with self.subTest(case=case), tempfile.TemporaryDirectory() as tmp:
                output = Path(tmp)
                public, record = output/'public', output/'record'
                public.mkdir()
                record.mkdir()
                (public/'_headers').write_text('/*\n')
                latest = output/'latest.json'
                latest.write_text('previous\n')
                inode = latest.stat().st_ino
                info = dict(commit='sha', version='build-1', working_tree_dirty=False)
                target = '/projects/example'
                polls = 0
                deploy_posts = 0

                def api(path, *_args, **_options):
                    nonlocal polls, deploy_posts
                    if path == target+'/upload-token':
                        return {'jwt': 'upload'}
                    if path == '/pages/assets/check-missing':
                        return []
                    if path == '/pages/assets/upsert-hashes':
                        return None
                    if path == target:
                        return {'production_branch': 'main'}
                    if path == target+'/deployments':
                        deploy_posts += 1
                        return {'id': 'fixture'}
                    self.assertEqual(path, target+'/deployments/fixture')
                    polls += 1
                    if case == 'recover' and polls <= 3:
                        raise [ConnectionResetError(), publisher.PagesHTTPError(408, []),
                               publisher.PagesHTTPError(429, [])][polls-1]
                    if case == '404-8000009-recover' and polls <= 2:
                        raise publisher.PagesHTTPError(404, [publisher.DEPLOY_NOT_FOUND_CODE])
                    if case == '404-8000009-exhausted':
                        raise publisher.PagesHTTPError(404, [publisher.DEPLOY_NOT_FOUND_CODE])
                    if case == '404-other':
                        raise publisher.PagesHTTPError(404, [9999999])
                    if case in ('408', '429', 'permanent'):
                        raise publisher.PagesHTTPError(401 if case == 'permanent' else int(case), [])
                    if case == 'failed':
                        return {'latest_stage': {'status': 'failure'}}
                    return success

                def confirm(*_):
                    self.assertEqual(latest.read_text(), 'previous\n')
                    return case != 'unconfirmed'

                def replace(path, destination):
                    self.assertEqual(path.parent, output)
                    if case == 'replace-fails':
                        raise OSError('fixture failure')
                    return original_replace(path, destination)

                original_replace = Path.replace
                stdout_buf = io.StringIO()
                with (patch.object(publisher, 'api', side_effect=api),
                      patch.object(publisher.time, 'sleep') as sleep,
                      patch.object(publisher, 'confirms_version', side_effect=confirm),
                      patch.object(Path, 'replace', replace),
                      patch('sys.stdout', stdout_buf)):
                    args = (dict(output=output, project='example'), False,
                            (target, 'token', 'main', 'trial'), public, record, info)
                    if case in ('recover', '404-8000009-recover'):
                        publisher._upload_and_deploy(*args)
                    else:
                        with self.assertRaises(OSError if case == 'replace-fails' else RuntimeError):
                            publisher._upload_and_deploy(*args)
                self.assertEqual(deploy_posts, 1)
                self.assertIn('Deployment: fixture', stdout_buf.getvalue())
                expected_polls = {
                    'recover': 4,
                    '404-8000009-recover': 3,
                    '404-8000009-exhausted': publisher.DEPLOY_NOT_FOUND_RETRIES + 1,
                    '408': 15,
                    '429': 15,
                }.get(case, 1)
                self.assertEqual(polls, expected_polls)
                self.assertEqual(sleep.call_count, 15 if case == 'unconfirmed' else polls-1)
                self.assertEqual(list(output.glob('.latest-*')), [])
                if case in ('recover', '404-8000009-recover'):
                    self.assertNotEqual(latest.stat().st_ino, inode)
                    self.assertEqual(latest.read_bytes(), (record/'deployment.json').read_bytes())
                else:
                    self.assertEqual(latest.read_text(), 'previous\n')


class PayloadLifecycleTest(unittest.TestCase):
    def test_retry_rechecks_again_after_gateway_error(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/'asset'
            path.write_bytes(b'asset')
            assets = {'hash': publisher.PageAsset(path, 'application/octet-stream', 5)}
            errors = [publisher.PagesHTTPError(502, []), publisher.PagesHTTPError(502, [])]
            with (patch.object(publisher, 'api', side_effect=[*errors, ['hash'], None]) as request,
                  patch.object(publisher.time, 'sleep') as backoff):
                publisher.upload_batch('fixture', ['hash'], assets)
            self.assertEqual([call.args[0] for call in request.call_args_list], [
                '/pages/assets/upload',
                '/pages/assets/check-missing',
                '/pages/assets/check-missing',
                '/pages/assets/upload',
            ])
            self.assertEqual([call.args[0] for call in backoff.call_args_list],
                             list(publisher.UPLOAD_RETRY_DELAYS[:2]))

    def test_retry_reconciles_after_tls_eof(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/'asset'
            path.write_bytes(b'asset')
            assets = {'hash': publisher.PageAsset(path, 'application/octet-stream', 5)}
            failure = ssl.SSLEOFError('connection closed during upload')
            with (patch.object(publisher, 'api', side_effect=[failure, ['hash'], None]) as request,
                  patch.object(publisher.time, 'sleep') as backoff):
                publisher.upload_batch('fixture', ['hash'], assets)
            self.assertEqual([call.args[0] for call in request.call_args_list], [
                '/pages/assets/upload', '/pages/assets/check-missing', '/pages/assets/upload',
            ])
            backoff.assert_called_once_with(publisher.UPLOAD_RETRY_DELAYS[0])

    def test_certificate_verification_error_is_not_retried(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/'asset'
            path.write_bytes(b'asset')
            assets = {'hash': publisher.PageAsset(path, 'application/octet-stream', 5)}
            failure = ssl.SSLCertVerificationError('certificate rejected')
            failure.reason = 'CERTIFICATE_VERIFY_FAILED'
            for error in (failure, urllib.error.URLError(failure)):
                with (self.subTest(error=type(error)),
                      patch.object(publisher, 'api', side_effect=error) as request,
                      patch.object(publisher.time, 'sleep') as backoff,
                      self.assertRaises(type(error))):
                    publisher.upload_batch('fixture', ['hash'], assets)
                request.assert_called_once()
                backoff.assert_not_called()

    def test_upload_retry_rechecks_failed_batch_before_encoding_remaining_assets(self):
        with tempfile.TemporaryDirectory() as tmp:
            record = Path(tmp)
            public = record/'public'
            public.mkdir()
            files = {'a.wasm.gz': b'a'*300, 'b.woff2': b'b'*12,
                     'c.woff2': b'c'*12, 'd.js': b'already uploaded'}
            for name, content in files.items():
                (public/name).write_bytes(content)
            (public/'_headers').write_text('headers')
            _, manifest = publisher.page_assets(public)
            wasm, first_font, second_font, cached = (manifest['/'+name] for name in files)
            accepted = {cached}
            sequence = []
            target = '/projects/example'
            limit = 300

            def api(path, _token, _method='GET', payload=None, *_args, **_kwargs):
                if path.endswith('/upload-token'):
                    return {'jwt': 'fixture'}
                if path.endswith('/check-missing'):
                    hashes = payload['hashes']
                    sequence.append(('check', hashes))
                    return [key for key in hashes if key not in accepted]
                if path.endswith('/upload'):
                    keys = [asset['key'] for asset in payload]
                    sequence.append(('upload', keys))
                    self.assertFalse(accepted.intersection(keys))
                    if keys == [wasm]:
                        self.assertGreater(len(json.dumps(payload).encode()), limit)
                    else:
                        self.assertLessEqual(len(json.dumps(payload).encode()), limit)
                    accepted.add(keys[0])
                    if keys == [first_font, second_font]:
                        raise TimeoutError('response lost after partial acceptance')
                elif path.endswith('/upsert-hashes'):
                    sequence.append(('register', payload['hashes']))
                    self.assertEqual(set(payload['hashes']), accepted)
                elif path == target:
                    return {'production_branch': 'main'}
                elif path.endswith('/deployments'):
                    sequence.append(('deploy',))
                return {'id': 'deployment', 'url': 'https://fixed.example',
                        'latest_stage': {'status': 'success'}}

            hashes = sorted(manifest.values())
            with (patch.object(publisher, 'api', side_effect=api),
                  patch.object(publisher, 'UPLOAD_BATCH_BYTES', limit),
                  patch.object(publisher.time, 'sleep') as backoff,
                  patch.object(publisher.base64, 'b64encode', wraps=publisher.base64.b64encode) as encode,
                  patch.object(publisher, 'confirms_version', return_value=True)):
                publisher._upload_and_deploy({'project': 'example', 'output': tmp}, False,
                                             (target, 'token', 'main', 'preview'), public, record,
                                             {'version': 'build-1', 'commit': 'sha', 'working_tree_dirty': False})
            self.assertEqual(sequence, [
                ('check', hashes), ('upload', [wasm]), ('upload', [first_font, second_font]),
                ('check', [first_font, second_font]), ('upload', [second_font]),
                ('register', hashes), ('deploy',),
            ])
            self.assertEqual([call.args[0] for call in encode.call_args_list],
                             [files[name] for name in ('a.wasm.gz', 'b.woff2', 'c.woff2', 'c.woff2')])
            backoff.assert_called_once_with(publisher.UPLOAD_RETRY_DELAYS[0])

    def test_upload_auth_error_is_not_retried(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/'asset'
            path.write_bytes(b'asset')
            assets = {'hash': publisher.PageAsset(path, 'application/octet-stream', 5)}
            with (patch.object(publisher, 'api', side_effect=publisher.PagesHTTPError(401, [])) as request,
                  self.assertRaisesRegex(RuntimeError, 'HTTP 401')):
                publisher.upload_batch('fixture', ['hash'], assets)
            self.assertEqual(request.call_count, 1)

    def test_equal_assets_share_one_upload_and_keep_both_manifest_paths(self):
        with tempfile.TemporaryDirectory() as tmp:
            record = Path(tmp)
            public = record/'public'
            public.mkdir()
            (public/'first.js').write_text('same')
            (public/'second.js').write_text('same')
            (public/'third.js').write_text('different')
            (public/'_headers').write_text('headers')
            config = {'project': 'example', 'output': tmp}
            info = {'version': 'build-1', 'commit': 'sha', 'working_tree_dirty': False}
            target = '/projects/example'
            hashes = []

            def api(path, token, method='GET', payload=None, content_type=None, **_):
                if path.endswith('upload-token'):
                    return {'jwt': 'fixture'}
                if path.endswith('check-missing'):
                    hashes.extend(payload['hashes'])
                    self.assertEqual(len(hashes), 2)
                    self.assertEqual(hashes, sorted(set(hashes)))
                    return hashes
                if path.endswith('/upload'):
                    self.assertCountEqual([asset['key'] for asset in payload], hashes)
                if path.endswith('upsert-hashes'):
                    self.assertEqual(payload['hashes'], hashes)
                if path == target:
                    return {'production_branch': 'main'}
                if path.endswith('/deployments'):
                    manifest = json.loads(payload.split(b'\r\n')[3])
                    self.assertEqual(manifest['/first.js'], manifest['/second.js'])
                    self.assertCountEqual(set(manifest.values()), hashes)
                return {'id': 'deployment', 'url': 'https://fixed.example', 'latest_stage': {'status': 'success'}}

            with (patch.object(publisher, 'api', side_effect=api) as requests,
                  patch.object(publisher, 'confirms_version', return_value=True)):
                publisher._upload_and_deploy(config, False, (target, 'token', 'main', 'preview'),
                                             public, record, info)
            self.assertEqual(sum(call.args[0].endswith('/upload') for call in requests.call_args_list), 1)

    def test_publication_and_guard_failures(self):
        cases = ('main', 'preview', 'compile-error', 'main-advanced', 'custom-production',
                 'production-changed')
        for case in cases:
            with self.subTest(case=case), tempfile.TemporaryDirectory() as temp:
                root = Path(temp)
                records = root/'records'
                goroot = root/'go'
                (goroot/'lib/wasm').mkdir(parents=True)
                (goroot/'lib/wasm/wasm_exec.js').write_text('runtime')
                credentials = root/'credentials'
                credentials.write_text('CLOUDFLARE_ACCOUNT_ID=fixture\nCLOUDFLARE_API_TOKEN=fixture\n')
                production = 'stable' if case == 'custom-production' else 'main'
                shared = case in ('main', 'main-advanced')
                branch = production if case == 'custom-production' else 'trial'
                config = root/'config.json'
                config.write_text(json.dumps(dict(output=str(records), credentials=str(credentials),
                                                  project='example', branch=branch, main_url='https://shared.example/')))
                argv = ['publish-web.py', '--config', str(config)] + (['--publish-main'] if shared else [])
                requests = []
                checks = []

                def output(args, **_):
                    if args[:2] == ['git', 'rev-parse']:
                        return 'sha\n'
                    if args[:2] == ['git', 'status']:
                        return ''
                    if args[:2] == ['go', 'list']:
                        return json.dumps({'Version': 'v1.0.0'})
                    return str(goroot)+'\n'

                def build(args, **_):
                    if '-o' in args:
                        Path(args[args.index('-o')+1]).write_bytes(_MINIMAL_WASM)
                        if case == 'compile-error':
                            raise subprocess.CalledProcessError(1, args)

                def verify(expected=None):
                    checks.append(expected)
                    if case == 'main-advanced' and expected:
                        raise RuntimeError('live origin/main advanced')
                    return 'sha'

                def api(path, *args, **_):
                    requests.append(path)
                    if path.endswith('/projects/example'):
                        current = 'trial' if case == 'production-changed' and requests.count(path) > 1 else production
                        return {'production_branch': current}
                    if path.endswith('upload-token'):
                        return {'jwt': 'fixture'}
                    if path.endswith('check-missing'):
                        return []
                    if path.endswith('/deployments'):
                        expected_branch = production if shared else branch
                        self.assertIn(('\r\n\r\n'+expected_branch+'\r\n').encode(), args[2])
                    return {'id': 'deployment', 'url': 'https://fixed.example', 'latest_stage': {'status': 'success'}}

                def source_context(project):
                    return nullcontext((publisher.ROOT, verify(), False))

                with (_publish_job(root) as job,
                      patch.object(publisher.sys, 'argv', argv),
                      patch.object(publisher.subprocess, 'run', side_effect=build),
                      patch.object(publisher.subprocess, 'check_output', side_effect=output),
                      patch.object(publisher, 'compress_brotli', side_effect=_real_compress_brotli),
                      patch.object(publisher, 'decompress_brotli', side_effect=_real_decompress_brotli),
                      patch.object(publisher, 'verify_main_source', side_effect=verify),
                      patch.object(publisher, 'main_build', side_effect=source_context),
                      patch.object(publisher, 'api', side_effect=api),
                      patch.object(publisher, 'confirms_version', return_value=True)):
                    scratch = job.path
                    if case == 'compile-error':
                        with self.assertRaises(subprocess.CalledProcessError):
                            publisher.main()
                    elif case in ('main-advanced', 'custom-production', 'production-changed'):
                        with self.assertRaises(RuntimeError):
                            publisher.main()
                    else:
                        publisher.main()
                self.assertFalse(scratch.exists())
                self.assertFalse(list(records.rglob('*.wasm')))
                self.assertFalse(list(records.rglob('*.gz')))
                self.assertFalse(list(records.rglob('*.br')))
                published = case in ('main', 'preview')
                self.assertEqual(any(p.endswith('/deployments') for p in requests), published)
                receipt = records/'build-1/deployment.json'
                self.assertEqual(receipt.exists(), published)
                if published:
                    url = 'https://shared.example/' if shared else 'https://trial.example.pages.dev/'
                    self.assertEqual(json.loads(receipt.read_text())['url'], url)
                if shared:
                    self.assertEqual(checks, [None, 'sha'])
                if case == 'custom-production':
                    self.assertFalse(records.exists())
                    self.assertFalse(any(p.endswith('upload-token') for p in requests))


class SharedSourceTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.repo = Repository(temp.name)
        root = patch.object(publisher, 'ROOT', self.repo.primary)
        root.start()
        self.addCleanup(root.stop)

    def test_clean_detached_commit_builds_only_tracked_files(self):
        r = self.repo
        expected = r.git(r.primary, 'rev-parse', 'HEAD')
        r.git(r.primary, 'switch', '--detach', expected)
        (r.primary/'ignored.go').write_text('workspace only')
        with patch.dict(os.environ, {'XDG_CACHE_HOME': str(r.root/'cache')}), publisher.main_build('test') as (source, sha, dirty):
            self.assertEqual(sha, expected)
            self.assertFalse(dirty)
            self.assertEqual(r.git(source, 'rev-parse', 'HEAD'), expected)
            self.assertFalse((source/'ignored.go').exists())
            self.assertTrue((source/'.gitignore').is_file())
        self.assertFalse(source.exists())

    def test_dirty_staged_untracked_and_unpushed_states_are_rejected(self):
        r = self.repo
        tracked = r.primary/'.gitignore'
        tracked.write_text('changed\n')
        with self.assertRaisesRegex(RuntimeError, 'clean checkout'):
            publisher.verify_main_source()
        r.git(r.primary, 'add', '.gitignore')
        with self.assertRaisesRegex(RuntimeError, 'clean checkout'):
            publisher.verify_main_source()
        r.git(r.primary, 'restore', '--staged', '--worktree', '.gitignore')
        draft = r.primary/'new'
        draft.write_text('draft')
        with self.assertRaisesRegex(RuntimeError, 'clean checkout'):
            publisher.verify_main_source()
        draft.unlink()
        self.repo.commit(r.primary, 'Local only')
        with self.assertRaisesRegex(RuntimeError, 'live origin/main'):
            publisher.verify_main_source()

    def test_remote_advance_local_switch_and_unreachable_remote_reject_promotion(self):
        r = self.repo
        expected = publisher.verify_main_source()
        newer = r.advance()
        self.assertEqual(r.git(r.primary, 'rev-parse', 'origin/main'), expected)
        with self.assertRaisesRegex(RuntimeError, 'live origin/main'):
            publisher.verify_main_source(expected)
        r.git(r.primary, 'fetch', 'origin')
        r.git(r.primary, 'switch', '--detach', newer)
        with self.assertRaisesRegex(RuntimeError, 'changed during'):
            publisher.verify_main_source(expected)
        r.git(r.primary, 'remote', 'remove', 'origin')
        with self.assertRaises(subprocess.CalledProcessError):
            publisher.verify_main_source()

    def test_shared_or_unspecified_target_needs_explicit_opt_in(self):
        r = self.repo
        for branch in ('main', None):
            config = {'output': str(r.root/'records'), 'credentials': 'unused', 'project': 'example'}
            if branch:
                config['branch'] = branch
            file = r.root/'config.json'
            file.write_text(json.dumps(config))
            with patch.object(publisher.sys, 'argv', ['publish-web.py', '--config', str(file)]), patch('sys.stderr', new_callable=io.StringIO), patch.object(publisher, 'build_and_publish') as build:
                with self.assertRaises(SystemExit):
                    publisher.main()
                build.assert_not_called()
            self.assertFalse((r.root/'records').exists())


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
            for face in faces:
                data = (public/face['asset']).read_bytes()
                self.assertEqual(hashlib.sha256(data).hexdigest(), face['sha256'])
                self.assertEqual(len(data), face['bytes'])


class PublishBuildJobTest(unittest.TestCase):
    def test_preview_inside_build_job(self):
        # Start with a cold Python catalog cache, without another Go compilation.
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            go = root/'go'
            go.write_text("""#!/bin/sh
echo '{"groups":[],"modules":[],"packages":[]}'
""")
            go.chmod(0o755)
            env = dict(os.environ, PATH=tmp+os.pathsep+os.environ['PATH'],
                       MILA_BUILD_ROOT=str(root/'scratch'), MILA_GO_CACHE_ROOT=str(root/'cache'))
            env.pop('MILA_BUILD_JOB', None)
            result = subprocess.run(
                ['timeout', '10', sys.executable, 'build_job.py', '--', sys.executable,
                 '-m', 'unittest', 'test_publish_web.LocalPreviewTest.'
                 'test_empty_home_builds_without_configuration_or_credentials'],
                cwd=Path(__file__).resolve().parent, env=env, capture_output=True, text=True)
            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)


class LocalPreviewTest(unittest.TestCase):
    def build_local_preview(self, root, custom_output=False, previous_build=0):
        goroot = root/'go'
        (goroot/'lib/wasm').mkdir(parents=True, exist_ok=True)
        (goroot/'lib/wasm/wasm_exec.js').write_text('runtime')
        output_root = root/'chosen' if custom_output else root/'.cache/mila-ui/web-preview'
        argv = ['publish-web.py', '--build-only']
        if custom_output:
            argv += ['--output', str(output_root)]
        if previous_build:
            (output_root/f'build-{previous_build}').mkdir(parents=True, exist_ok=True)

        wasm_env = {}
        checks = []

        def output(args, *, cwd, env=None, **_):
            if args[:2] == ['git', 'rev-parse']:
                return 'source-sha\n'
            if args[:2] == ['git', 'status']:
                return ''
            self.assertEqual(cwd, publisher.ROOT)
            self.assertEqual(env['GOWORK'], str(publisher.ROOT.resolve()/'go.work'))
            self.assertEqual(args, ['go', 'env', 'GOROOT'])
            for name in ('GOOS', 'GOARCH', 'CGO_ENABLED', 'PATH'):
                self.assertEqual(env[name], wasm_env[name])
            return str(goroot)+'\n'

        def build(args, *, cwd, env, check):
            self.assertEqual(cwd, publisher.ROOT)
            self.assertEqual(env['GOWORK'], str(publisher.ROOT.resolve()/'go.work'))
            self.assertTrue(check)
            if '-o' in args:
                self.assertNotIn('main.previewVersion', ' '.join(args))
                self.assertEqual(args[:2], ['go', 'build'])
                self.assertEqual(args[-1], './cmd/gallery')
                self.assertIn('-trimpath', args)
                self.assertIn('-tags=mygo_noinspector', args)
                self.assertIn('-ldflags=-s -w', args)
                self.assertIn('-gcflags=github.com/mira-lake/mila-ui/...=-l', args)
                self.assertEqual((env['GOOS'], env['GOARCH'], env['CGO_ENABLED']), ('js', 'wasm', '0'))
                wasm_env.update(env)
                Path(args[args.index('-o')+1]).write_bytes(_MINIMAL_WASM)
            else:
                self.assertEqual(args[0], 'python3')
                checks.append(Path(args[1]).relative_to(cwd).as_posix())

        with (_publish_job(root),
              patch.object(publisher.Path, 'home', return_value=root),
              patch.object(publisher.sys, 'argv', argv),
              patch.object(publisher.subprocess, 'run', side_effect=build),
              patch.object(publisher.subprocess, 'check_output', side_effect=output),
              patch.object(publisher, 'compress_brotli', side_effect=_real_compress_brotli),
              patch.object(publisher, 'decompress_brotli', side_effect=_real_decompress_brotli),
              patch.object(publisher, 'api', side_effect=AssertionError('local build attempted publication'))):
            publisher.main()
        self.assertEqual(checks, ['scripts/check-sdk.py', 'scripts/check-locales.py'])
        return output_root/f'build-{previous_build+1}'

    def test_rejected_sdk_stops_before_build_number_or_upload(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            config = {'output': str(root/'records')}
            for local in (True, False):
                with (self.subTest(local=local), patch.dict(os.environ, GOFLAGS=''),
                      patch.object(publisher, 'pages_destination', return_value={}),
                      patch.object(publisher, '_upload_and_deploy') as upload,
                      patch.object(subprocess, 'run', side_effect=subprocess.CalledProcessError(1, 'check-sdk')) as run,
                      self.assertRaises(subprocess.CalledProcessError)):
                    publisher.build_and_publish(config, local, False, root, 'sha', False)
                run.assert_called_once()
                self.assertEqual(run.call_args.args[0], ['python3', str(root/'scripts/check-sdk.py')])
                self.assertEqual(run.call_args.kwargs['cwd'], root)
                self.assertEqual(run.call_args.kwargs['env']['GOWORK'], str(root.resolve()/'go.work'))
                self.assertTrue(run.call_args.kwargs['check'])
                upload.assert_not_called()
                self.assertFalse((root/'records').exists())

    def test_source_overrides_fail_before_build(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            config = {'output': str(root/'records')}
            for flags, message in (('-modfile=other.mod', '-modfile'),
                                   ('-overlay=other.json', '-overlay')):
                with (self.subTest(flags=flags), patch.dict(os.environ, GOFLAGS=flags),
                      patch.object(subprocess, 'run') as build,
                      self.assertRaisesRegex(RuntimeError, message)):
                    publisher._stage_public_site(config, True, root, 'sha', False)
                build.assert_not_called()
                self.assertFalse((root/'records').exists())

    def test_build_number_changes_metadata_without_changing_wasm_asset(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            first = self.build_local_preview(root, previous_build=99)/'public'
            second = self.build_local_preview(root, previous_build=100)/'public'
            wasm = [next((public/'assets').glob('*.wasm.gz')) for public in (first, second)]
            self.assertEqual(wasm[0].name, wasm[1].name)
            self.assertEqual(wasm[0].read_bytes(), wasm[1].read_bytes())
            metadata = []
            for public, build in ((first, 'build-100'), (second, 'build-101')):
                info = json.loads((public/'version.json').read_text())
                metadata.append(info)
                self.assertEqual(info['version'], build)
                html = (public/'index.html').read_text()
                self.assertIn('<title>Mila UI — Interactive Component Gallery</title>', html)
                self.assertNotIn(f'<title>Mila UI · {build}</title>', html)
                self.assertIn(f'<span class="loader-ver">{build}</span>', html)
                self.assertIn(f'window.milaPreview = {{"version": "{build}", "commit": "source-sha"}};', html)
                self.assertIn('<link rel="canonical" href="https://ui.withmila.dev/">', html)
                self.assertIn('<meta name="description" content="', html)
                self.assertIn('<meta property="og:title" content="Mila UI — Interactive Component Gallery">', html)
                self.assertIn('<meta name="twitter:card" content="summary">', html)
                self.assertNotIn('og:image', html)
                self.assertNotIn('twitter:image', html)
                self.assertIn('<noscript>', html)
                self.assertIn('href="catalog.html"', html)
                self.assertIn('href="llms.txt"', html)
                self.assertTrue((public/'catalog.html').is_file())
                self.assertTrue((public/'llms.txt').is_file())
            self.assertEqual(metadata[0]['wasm_sha256'], metadata[1]['wasm_sha256'])

    def test_wasm_stream_respects_the_asset_limit_including_exact_multiples(self):
        for size, count in [(9, 1), (10, 1), (11, 2), (20, 2), (21, 3)]:
            with self.subTest(size=size), tempfile.TemporaryDirectory() as temp:
                root = Path(temp)
                assets = root/'assets'
                assets.mkdir()
                data = bytes(range(size))
                with patch.object(publisher, 'PAGE_ASSET_LIMIT', 10):
                    paths = publisher.write_wasm_assets(assets, data)
                    _, manifest = publisher.page_assets(root)
                    self.assertEqual(len(paths), count)
                    self.assertEqual({'/'+p for p in paths}, set(manifest))
                    self.assertEqual(b''.join((root/p).read_bytes() for p in paths), data)
                    (assets/'oversize').write_bytes(bytes(11))
                    with self.assertRaisesRegex(RuntimeError, 'Pages asset exceeds'):
                        publisher.page_assets(root)

    def test_split_wasm_asset_paths_identify_compressed_bytes(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            assets = root/'assets'
            assets.mkdir()
            with patch.object(publisher, 'PAGE_ASSET_LIMIT', 10):
                paths = publisher.write_wasm_assets(assets, gzip.compress(b'wasm', mtime=0))
                self.assertGreater(len(paths), 1)
                self.assertEqual(gzip.decompress(b''.join((root/p).read_bytes() for p in paths)), b'wasm')
                previous = publisher.write_wasm_assets(assets, b'abcdefabcdef')
                updated = publisher.write_wasm_assets(assets, b'abcdef234567')
                self.assertEqual(previous[0], previous[1])
                self.assertEqual(previous[0], updated[0])
                self.assertNotEqual(previous[1], updated[1])

    def test_empty_home_builds_without_configuration_or_credentials(self):
        for custom_output in (False, True):
            with self.subTest(custom_output=custom_output), tempfile.TemporaryDirectory() as temp:
                record = self.build_local_preview(Path(temp), custom_output)
                public = record/'public'
                self.assertTrue((public/'index.html').is_file())
                self.assertNotIn('font-trial', (public/'index.html').read_text())
                self.assertTrue((public/'fonts.json').is_file())
                self.assertEqual(json.loads((public/'version.json').read_text())['interface_font'], 'geist-noto-sc')
                self.assertTrue((public/'catalog.html').is_file())
                self.assertTrue((public/'llms.txt').is_file())
                headers_txt = (public/'_headers').read_text()
                self.assertIn('/catalog\n  Cache-Control: no-cache', headers_txt)
                self.assertIn('/catalog.html\n  Cache-Control: no-cache', headers_txt)
                self.assertIn('/llms.txt\n  Cache-Control: no-cache', headers_txt)
                self.assertEqual(len(list((public/'assets').glob('*.wasm.gz'))), 1)
                runtime = 'wasm_exec.' + hashlib.sha256(b'runtime').hexdigest()[:12] + '.js'
                self.assertEqual((public/'assets'/runtime).read_bytes(), b'runtime')
                self.assertIn(f'src="assets/{runtime}"', (public/'index.html').read_text())
                self.assertEqual(json.loads((public/'version.json').read_text())['commit'], 'source-sha')
                self.assertFalse((record/'deployment.json').exists())

    @unittest.skipUnless(shutil.which('node'), 'Node.js is optional for the Web startup behavior test')
    def test_web_startup_waits_for_wasm_and_the_font_decision(self):
        for limit in (publisher.PAGE_ASSET_LIMIT, 10):
            with self.subTest(limit=limit), tempfile.TemporaryDirectory() as temp:
                with patch.object(publisher, 'PAGE_ASSET_LIMIT', limit):
                    public = self.build_local_preview(Path(temp))/'public'
                result = subprocess.run(['node', '--unhandled-rejections=strict',
                                         str(Path(__file__).with_name('test_web_startup.js')), str(public)],
                                        capture_output=True, text=True, timeout=15)
                self.assertEqual(result.returncode, 0, result.stdout + result.stderr)

    def test_verify_wasm_assets_detects_corruption(self):
        with tempfile.TemporaryDirectory() as temp:
            public = Path(temp)
            assets = public/'assets'
            assets.mkdir()
            expected_sha = hashlib.sha256(_MINIMAL_WASM).hexdigest()
            gz_bytes = gzip.compress(_MINIMAL_WASM, compresslevel=9, mtime=0)
            br_bytes = _real_compress_brotli(_MINIMAL_WASM)
            self.assertIsNotNone(br_bytes)
            with patch.object(publisher, 'PAGE_ASSET_LIMIT', 10):
                gz_paths = publisher.write_wasm_assets(assets, gz_bytes)
                br_paths = publisher.write_wasm_assets(assets, br_bytes, single_suffix='br')
                self.assertGreater(len(gz_paths), 1)
                self.assertGreater(len(br_paths), 1)
            publisher.verify_wasm_assets(public, gz_paths, expected_sha, 'gzip')
            publisher.verify_wasm_assets(public, br_paths, expected_sha, 'brotli')
            with self.assertRaisesRegex(RuntimeError, 'checksum mismatch'):
                publisher.verify_wasm_assets(public, gz_paths, '0' * 64, 'gzip')
            with self.assertRaisesRegex(RuntimeError, 'checksum mismatch'):
                publisher.verify_wasm_assets(public, br_paths, '0' * 64, 'brotli')
            (public/gz_paths[0]).write_bytes(b'not-gzip!!')
            with self.assertRaises((OSError, gzip.BadGzipFile)):
                publisher.verify_wasm_assets(public, gz_paths, expected_sha, 'gzip')

    def test_brotli_metadata_and_delivery_headers(self):
        real_br = _real_compress_brotli(_MINIMAL_WASM)
        self.assertIsNotNone(real_br)
        self.assertGreater(len(real_br), 10)
        cases = (
            ('default-with-br', [], real_br, publisher.PAGE_ASSET_LIMIT, True),
            ('explicit-write-br', ['--write-brotli'], real_br, publisher.PAGE_ASSET_LIMIT, True),
            ('default-no-backend', [], None, publisher.PAGE_ASSET_LIMIT, True),
            ('no-brotli-flag', ['--no-brotli'], real_br, publisher.PAGE_ASSET_LIMIT, False),
            ('split-br-no-http-header', [], real_br, 10, True),
        )
        for label, extra_argv, br_payload, limit, expect_called in cases:
            with self.subTest(label=label), tempfile.TemporaryDirectory() as temp:
                root = Path(temp)
                goroot = root/'go'
                (goroot/'lib/wasm').mkdir(parents=True)
                (goroot/'lib/wasm/wasm_exec.js').write_text('runtime')
                argv = ['publish-web.py', '--build-only', '--output', str(root/'out'), *extra_argv]

                def output(args, **_):
                    if args[:2] == ['git', 'rev-parse']:
                        return 'source-sha\n'
                    if args[:2] == ['git', 'status']:
                        return ''
                    return str(goroot)+'\n'

                def build(args, **_):
                    if '-o' in args:
                        Path(args[args.index('-o')+1]).write_bytes(_MINIMAL_WASM)

                with (_publish_job(root),
                      patch.object(publisher, 'PAGE_ASSET_LIMIT', limit),
                      patch.object(publisher.sys, 'argv', argv),
                      patch.object(publisher.subprocess, 'run', side_effect=build),
                      patch.object(publisher.subprocess, 'check_output', side_effect=output),
                      patch.object(publisher, 'compress_brotli', return_value=br_payload) as mock_br,
                      patch.object(publisher, 'decompress_brotli', side_effect=_real_decompress_brotli)):
                    publisher.main()
                if expect_called:
                    mock_br.assert_called_once_with(_MINIMAL_WASM, quality=publisher.BROTLI_PUBLISH_QUALITY)
                else:
                    mock_br.assert_not_called()
                public = root/'out/build-1/public'
                info = json.loads((public/'version.json').read_text())
                headers_txt = (public/'_headers').read_text()
                gzip9_len = len(gzip.compress(_MINIMAL_WASM, compresslevel=9, mtime=0))
                self.assertEqual(info['wasm_build_mode'], 'selective')
                self.assertEqual(info['wasm_gzip6_bytes'], len(gzip.compress(_MINIMAL_WASM, compresslevel=6, mtime=0)))
                self.assertEqual(info['wasm_gzip9_bytes'], gzip9_len)
                has_br = expect_called and br_payload is not None
                expected_br = len(br_payload) if has_br else None
                self.assertEqual(info['wasm_brotli_bytes'], expected_br)
                if has_br:
                    br_paths = info['wasm_brotli_paths']
                    self.assertEqual(b''.join((public/p).read_bytes() for p in br_paths), br_payload)
                    single_br = len(br_paths) == 1
                    self.assertEqual(info['download_bytes'], len(br_payload) if single_br else gzip9_len)
                    if single_br:
                        self.assertIn('/assets/*.wasm.br\n', headers_txt)
                        self.assertIn('  Content-Encoding: br\n', headers_txt)
                        self.assertIn('  Content-Type: application/wasm\n', headers_txt)
                        assets, manifest = publisher.page_assets(public)
                        key = manifest['/' + br_paths[0]]
                        self.assertEqual(assets[key].mime, 'application/octet-stream')
                    else:
                        self.assertGreater(len(br_paths), 1)
                        self.assertNotIn('/assets/*.wasm.br', headers_txt)
                else:
                    self.assertEqual(list((public/'assets').glob('*.wasm.br')), [])
                    self.assertNotIn('wasm_brotli_paths', info)
                    self.assertEqual(info['download_bytes'], gzip9_len)
                    self.assertNotIn('/assets/*.wasm.br', headers_txt)

    def test_unconfigured_publication_fails_before_compilation(self):
        with tempfile.TemporaryDirectory() as temp, patch.object(publisher.Path, 'home', return_value=Path(temp)), patch.object(publisher.sys, 'argv', ['publish-web.py']), patch.object(publisher.subprocess, 'run') as build, patch.object(publisher, 'api') as api, patch('sys.stderr', new_callable=io.StringIO) as errors:
            with self.assertRaises(SystemExit) as result:
                publisher.main()
            self.assertEqual(result.exception.code, 2)
            self.assertIn('--build-only', errors.getvalue())
            build.assert_not_called()
            api.assert_not_called()

    def test_version_confirmation_retries_transient_socket_and_http_errors(self):
        import http.client
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            goroot = root/'goroot'
            (goroot/'lib/wasm').mkdir(parents=True)
            (goroot/'lib/wasm/wasm_exec.js').write_text('wasm')
            records = root/'records'
            creds = root/'creds.env'
            creds.write_text('CLOUDFLARE_ACCOUNT_ID=acct\nCLOUDFLARE_API_TOKEN=tok\n')
            config = root/'publish.json'
            config.write_text(json.dumps({
                'output': str(records),
                'credentials': str(creds),
                'project': 'example',
                'branch': 'trial',
            }))
            attempts = []

            def output(args, **_):
                if args[:2] == ['git', 'rev-parse']:
                    return 'abc1234\n'
                if args[:2] == ['git', 'status']:
                    return ''
                if args[:2] == ['go', 'list']:
                    return json.dumps({'Version': 'v1.0.0'})
                return str(goroot)+'\n'

            def build(args, **_):
                if '-o' in args:
                    Path(args[args.index('-o')+1]).write_bytes(_MINIMAL_WASM)

            def api(path, *args, **_):
                if path.endswith('/projects/example'):
                    return {'production_branch': 'main'}
                if path.endswith('upload-token'):
                    return {'jwt': 'fixture'}
                if path.endswith('check-missing'):
                    return []
                return {'id': 'deployment', 'url': 'https://fixed.example', 'latest_stage': {'status': 'success'}}

            def flaky_confirm(url, _info):
                attempts.append(url)
                if len(attempts) == 1:
                    raise TimeoutError('read timed out')
                if len(attempts) == 2:
                    raise http.client.IncompleteRead(b'partial')
                return True

            with (_publish_job(root),
                  patch.object(publisher.sys, 'argv', ['publish-web.py', '--config', str(config)]),
                  patch.object(publisher.subprocess, 'run', side_effect=build),
                  patch.object(publisher.subprocess, 'check_output', side_effect=output),
                  patch.object(publisher, 'compress_brotli', side_effect=_real_compress_brotli),
                  patch.object(publisher, 'decompress_brotli', side_effect=_real_decompress_brotli),
                  patch.object(publisher, 'api', side_effect=api),
                  patch.object(publisher, 'confirms_version', side_effect=flaky_confirm),
                  patch.object(publisher.time, 'sleep'),
                  patch('sys.stdout', new_callable=io.StringIO)):
                publisher.main()
            self.assertEqual(len(attempts), 4)
            self.assertTrue((records/'latest.json').is_file())


if __name__ == '__main__':
    unittest.main()
