from concurrent.futures import ThreadPoolExecutor
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch


wrapper = Path(__file__).resolve().parents[1] / 'enhancements/mygo-v0.10.0/build.py'
spec = importlib.util.spec_from_file_location('enhanced_build', wrapper)
build = importlib.util.module_from_spec(spec)
spec.loader.exec_module(build)


class EnhancedBuildTest(unittest.TestCase):
    def test_cached_preparation_and_input_changes(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            cache = root / 'cache'
            module = root / 'go.mod'
            module.write_bytes(b'module example.org/app\n')
            upstream = root / 'v0.10.0.mod'
            upstream.write_bytes(b'module example.org/sdk')
            info = upstream.with_suffix('.info')
            info.write_bytes(b'{}')
            archive = upstream.with_suffix('.zip')
            archive.write_bytes(b'archive')
            manifest = root / 'manifest.json'
            derived = root / 'testdata/sdk/feature'
            derived.parent.mkdir(parents=True)
            derived.write_bytes(b'feature')
            entry = dict(path='feature', before=None, after=hashlib.sha256(b'feature').hexdigest())
            manifest.write_text(json.dumps(dict(module='example.org/sdk', version='v0.10.0', files=[entry])))
            sdk = json.dumps(dict(Version='v0.10.0', Dir=tmp, GoMod=str(upstream)))

            def output(*args, env):
                if args[0] == 'list':
                    return sdk
                return {'GOMOD': str(module), 'GOMODCACHE': str(root / 'upstream')}[args[-1]]

            def proxy(staging, *args):
                (staging / 'proxy').mkdir()

            with (patch.object(build, 'ROOT', root), patch.object(build, 'go_output', output),
                  patch.object(build, 'active_job', return_value=True),
                  patch.object(build.sys, 'argv', ['build.py', 'list', '.']),
                  patch.dict(os.environ, MILA_ENHANCED_SDK_CACHE=str(cache), GOFLAGS=''),
                  patch.object(build, 'prepare_sdk_proxy', side_effect=proxy) as prepare,
                  patch.object(build.subprocess, 'run') as run,
                  patch.object(build.subprocess, 'call', return_value=0) as call):
                def invoke():
                    self.assertEqual(build.main(), 0)
                    env = call.call_args.kwargs['env']
                    return env['GOMODCACHE'], env['GOFLAGS']

                initial = invoke()
                self.assertEqual(initial, invoke())
                self.assertEqual(prepare.call_count, 1)
                self.assertEqual(run.call_count, 2)
                module.write_bytes(module.read_bytes() + b'\n')
                changed = invoke()
                self.assertEqual(initial[0], changed[0])
                self.assertNotEqual(initial[1], changed[1])
                self.assertEqual(run.call_count, 4)
                manifest.write_text(manifest.read_text() + '\n')
                self.assertNotEqual(changed[0], invoke()[0])
                self.assertEqual(prepare.call_count, 2)
                for metadata in (upstream, info):
                    with self.subTest(metadata=metadata):
                        before = invoke()
                        calls = prepare.call_count
                        metadata.write_bytes(metadata.read_bytes() + b'\n')
                        after = invoke()
                        self.assertNotEqual(before[0], after[0])
                        self.assertEqual(after, invoke())
                        self.assertEqual(prepare.call_count, calls + 1)
                derived.write_bytes(b'changed')
                with self.assertRaisesRegex(SystemExit, 'derived checksum mismatch'):
                    invoke()
                derived.write_bytes(b'feature')
                (root / 'feature').write_bytes(b'unexpected upstream file')
                with self.assertRaisesRegex(SystemExit, 'preimage mismatch'):
                    invoke()

    def test_failed_initialization_retries_once_under_contention(self):
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp) / 'sdk'
            with self.assertRaisesRegex(ValueError, 'incomplete'):
                build.initialize(directory, self.fail_initialization)
            self.assertFalse((directory / '.ready').exists())
            calls = []
            with ThreadPoolExecutor(4) as pool:
                jobs = [pool.submit(build.initialize, directory, lambda: calls.append(1))
                        for _ in range(8)]
                for job in jobs:
                    job.result()
            self.assertEqual(calls, [1])

    def test_retry_removes_only_managed_temporary_entries(self):
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            staging = directory / '.proxy-staging-interrupted'
            staging.mkdir()
            (staging / 'partial').touch()
            pending = directory / '.ready-pending-interrupted'
            pending.touch()
            keep = directory / 'unrelated'
            keep.touch()

            def populate():
                self.assertFalse(staging.exists())
                self.assertFalse(pending.exists())
                self.assertTrue(keep.is_file())

            build.initialize(directory, populate)
            self.assertTrue((directory / '.ready').is_file())

    @staticmethod
    def fail_initialization():
        raise ValueError('incomplete')

    def test_unsafe_root_falls_back_without_using_target(self):
        with tempfile.TemporaryDirectory() as tmp:
            target = Path(tmp) / 'target'
            target.mkdir()
            link = Path(tmp) / 'link'
            link.symlink_to(target)
            for cache, uid in ((link, os.getuid()), (target, os.getuid() + 1)):
                with (self.subTest(cache=cache),
                      patch.dict(os.environ, MILA_ENHANCED_SDK_CACHE=str(cache)),
                      patch.object(os, 'getuid', return_value=uid),
                      build.cache_root(Path(tmp) / 'upstream') as root):
                    self.assertNotEqual(root, cache)
                    self.assertTrue(root.is_dir())
                self.assertFalse(root.exists())
                self.assertEqual(list(target.iterdir()), [])
