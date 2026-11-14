import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import time
import unittest
from unittest.mock import patch

from build_cache import BuildCache, prune_cache


class BuildCacheTest(unittest.TestCase):
    def entry(self, cache, number, age=0):
        key = f'{number:064x}'
        directory = cache.path/key[:2]
        directory.mkdir(exist_ok=True)
        path = directory/(key+'-d')
        path.write_bytes(b'x'*4096)
        modified = time.time() - age
        os.utime(path, (modified, modified))
        return path

    def test_prune_retains_recent_entries_unknown_files_and_symlinks(self):
        with tempfile.TemporaryDirectory() as tmp:
            cache = BuildCache(Path(tmp)/'store')
            cache.open()
            self.addCleanup(cache.lock.close)
            old = self.entry(cache, 1, age=15*86400)
            recent = self.entry(cache, 2)
            unknown = cache.path/'source.txt'
            unknown.write_text('keep')
            external = Path(tmp)/'external'
            external.write_text('keep')
            link = old.parent/('0'*63+'3-d')
            link.symlink_to(external)
            report = cache.prune()
            self.assertEqual(report['removed_files'], 1)
            self.assertFalse(old.exists())
            self.assertTrue(recent.exists())
            self.assertTrue(unknown.exists())
            self.assertTrue(link.is_symlink())
            self.assertEqual(external.read_text(), 'keep')
            self.assertEqual(cache.prune()['removed_files'], 0)

    def test_size_prunes_oldest_to_target_without_emptying_cache(self):
        with tempfile.TemporaryDirectory() as tmp:
            cache = BuildCache(tmp)
            cache.open()
            self.addCleanup(cache.lock.close)
            entries = [self.entry(cache, i, age=60*(4-i)) for i in range(4)]
            block = entries[0].stat().st_blocks*512
            with patch('build_cache.MAX_BYTES', 3*block), patch('build_cache.TARGET_BYTES', 2*block):
                result = cache.prune()
            self.assertEqual(result['after_bytes'], 2*block)
            self.assertEqual([p.exists() for p in entries], [False, False, True, True])

    def test_parallel_leases_prevent_maintenance(self):
        with tempfile.TemporaryDirectory() as tmp, patch.dict(os.environ, MILA_GO_CACHE_ROOT=tmp):
            with BuildCache() as first:
                expired = self.entry(first, 1, age=15*86400)
                with BuildCache() as second:
                    self.assertEqual(first.path, second.path)
                    with self.assertRaisesRegex(RuntimeError, 'in use'):
                        prune_cache()
                    self.assertTrue(expired.exists())
                self.assertTrue(expired.exists())
            self.assertFalse(expired.exists())
            self.assertEqual(prune_cache()['removed_files'], 0)

    def test_idle_exit_bounds_growth_from_the_current_job(self):
        with tempfile.TemporaryDirectory() as tmp:
            # Limits use allocated fixture blocks; no large test cache needed.
            with patch('build_cache.MAX_BYTES', 3*4096), patch('build_cache.TARGET_BYTES', 2*4096):
                with BuildCache(tmp) as cache:
                    entries = [self.entry(cache, i, age=60*(4-i)) for i in range(4)]
                    self.assertTrue(all(p.exists() for p in entries))
            self.assertEqual([p.exists() for p in entries], [False, False, True, True])

    def test_executable_directories_are_counted_and_pruned(self):
        with tempfile.TemporaryDirectory() as tmp:
            cache = BuildCache(tmp)
            cache.open()
            self.addCleanup(cache.lock.close)
            entry = self.entry(cache, 1)
            entry.unlink()
            entry.mkdir()
            (entry/'gallery').write_bytes(b'x'*8192)
            old = time.time()-15*86400
            os.utime(entry, (old, old))
            result = cache.prune()
            self.assertGreaterEqual(result['before_bytes'], 8192)
            self.assertFalse(entry.exists())

    def test_child_keeps_lease_after_supervisor_is_killed(self):
        script = Path(__file__).with_name('build_job.py')
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            environment = dict(os.environ, MILA_BUILD_ROOT=str(root/'scratch'),
                               MILA_GO_CACHE_ROOT=str(root/'store'))
            environment.pop('MILA_BUILD_JOB', None)
            release = root/'release'
            child = ('import pathlib,time;'
                     f'p=pathlib.Path({str(release)!r});'
                     '\nwhile not p.exists(): time.sleep(.02)')
            process = subprocess.Popen([sys.executable, str(script), '--', sys.executable, '-c', child], env=environment)
            try:
                deadline = time.monotonic()+5
                while time.monotonic() < deadline:
                    markers = list((root/'scratch').glob('job-*/owner.json'))
                    if markers and json.loads(markers[0].read_text()).get('group'):
                        break
                    time.sleep(.02)
                else:
                    self.fail('child did not start')
                process.kill()
                process.wait()
                with patch.dict(os.environ, environment):
                    with self.assertRaisesRegex(RuntimeError, 'in use'):
                        prune_cache()
            finally:
                release.touch()
                if process.poll() is None:
                    process.kill()
                    process.wait()
            # Entering the same scratch waits for the inherited scratch lock,
            # then recovers the orphan without touching the persistent cache.
            from build_job import BuildJob
            with BuildJob(root/'scratch', root/'store'):
                pass

    def test_symlink_roots_are_rejected(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            target = root/'target'
            target.mkdir()
            link = root/'link'
            link.symlink_to(target, target_is_directory=True)
            with self.assertRaisesRegex(RuntimeError, 'owned real'):
                with BuildCache(link):
                    pass
