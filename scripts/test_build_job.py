import json
import os
from pathlib import Path
import signal
import subprocess
import sys
import tempfile
import time
import unittest
from unittest.mock import patch

from build_job import BuildJob

SCRIPT = Path(__file__).with_name('build_job.py')

class BuildJobTest(unittest.TestCase):
    def setUp(self):
        self.cache_dir = tempfile.TemporaryDirectory()
        self.addCleanup(self.cache_dir.cleanup)
        environment = patch.dict(os.environ, MILA_GO_CACHE_ROOT=str(Path(self.cache_dir.name)/'shared'))
        environment.start()
        self.addCleanup(environment.stop)

    def test_success_failure_and_nested_work_are_reclaimed(self):
        for code in (0, 9):
            with self.subTest(code=code), tempfile.TemporaryDirectory() as tmp:
                with patch('build_job.shutil.disk_usage') as usage:
                    usage.return_value.free = 10*1024**3
                    with BuildJob(tmp) as job:
                        path = job.path
                        command = [sys.executable, str(SCRIPT), '--', sys.executable, '-c',
                                   'import os,pathlib,sys;pathlib.Path(os.environ["GOCACHE"],"payload").write_text(os.environ["MILA_BUILD_JOB"]);sys.exit('+str(code)+')']
                        self.assertEqual(job.run(command), code)
                        self.assertEqual((job.cache.path/'payload').read_text(), str(path))
                        cache = job.cache.path
                self.assertFalse(path.exists())
                self.assertTrue((cache/'payload').is_file())
                self.assertEqual(list(Path(tmp).glob('job-*')), [])

    def test_only_marked_inactive_orphans_are_recovered(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            old = root/'job-orphan';old.mkdir()
            (old/'owner.json').write_text(json.dumps({'owner':'mila-ui-build-v1','group':None}))
            protected=root/'job-unrecognized';protected.mkdir();(protected/'source.txt').write_text('keep')
            link=root/'job-link';link.symlink_to(protected, target_is_directory=True)
            with patch('build_job.shutil.disk_usage') as usage:
                usage.return_value.free=10*1024**3
                with BuildJob(root):
                    self.assertFalse(old.exists());self.assertTrue(protected.exists());self.assertTrue(link.is_symlink())

    def test_unreadable_ownership_is_preserved_without_blocking_builds(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            for i, marker in enumerate(('{', 'null', '[]',
                                        '{"owner":"mila-ui-build-v1","group":-1}')):
                directory = root/f'job-unknown-{i}'
                directory.mkdir()
                (directory/'owner.json').write_text(marker)
                with BuildJob(root):
                    self.assertTrue((directory/'owner.json').is_file())

    def test_live_group_is_not_reclaimed(self):
        with tempfile.TemporaryDirectory() as tmp:
            old=Path(tmp)/'job-live';old.mkdir()
            (old/'owner.json').write_text(json.dumps({'owner':'mila-ui-build-v1','group':os.getpgrp()}))
            with self.assertRaisesRegex(RuntimeError,'still active'):
                with BuildJob(tmp):pass
            self.assertTrue(old.exists())

    def test_unconfirmed_group_keeps_scratch_and_skips_cache_pruning(self):
        from types import SimpleNamespace
        with tempfile.TemporaryDirectory() as tmp:
            job = BuildJob(tmp).__enter__()
            entry = job.cache.path/'00'/('0'*64+'-d')
            entry.parent.mkdir()
            entry.write_text('cached artifact')
            old = time.time()-15*86400
            os.utime(entry, (old, old))
            job.process = SimpleNamespace(pid=123)
            with patch.object(job, 'stop'), patch('build_job.alive', return_value=True):
                job.__exit__(None, None, None)
            self.assertTrue(job.path.exists())
            self.assertTrue(entry.exists())

    def test_previous_boot_does_not_confuse_reused_process_group(self):
        with tempfile.TemporaryDirectory() as tmp:
            old=Path(tmp)/'job-old-boot';old.mkdir()
            (old/'owner.json').write_text(json.dumps({'owner':'mila-ui-build-v1','group':os.getpgrp(),'boot':'previous-boot'}))
            with BuildJob(tmp):self.assertFalse(old.exists())

    def test_low_space_fails_without_creating_scratch(self):
        with tempfile.TemporaryDirectory() as tmp, patch('build_job.shutil.disk_usage') as usage:
            usage.return_value.free=1024
            with self.assertRaisesRegex(RuntimeError,'3 GiB'):
                with BuildJob(tmp):pass
            self.assertEqual(list(Path(tmp).glob('job-*')),[])

    def test_interrupted_owner_write_reclaims_scratch_and_releases_lease(self):
        with tempfile.TemporaryDirectory() as tmp:
            def interrupt(path, _):
                (path/'owner.next').write_text('partial marker')
                raise KeyboardInterrupt

            with patch('build_job.write_owner', side_effect=interrupt):
                with self.assertRaises(KeyboardInterrupt), BuildJob(tmp):
                    self.fail('entered an incomplete job')
            self.assertEqual(list(Path(tmp).glob('job-*')), [])
            with BuildJob(tmp) as job:
                self.assertTrue((job.path/'owner.json').is_file())

    def test_low_cache_space_releases_lease_and_keeps_cache(self):
        with tempfile.TemporaryDirectory() as tmp:
            from types import SimpleNamespace
            with patch('build_job.shutil.disk_usage', side_effect=[
                    SimpleNamespace(free=10*1024**3), SimpleNamespace(free=1024)]):
                with self.assertRaisesRegex(RuntimeError, 'cache filesystem'):
                    with BuildJob(tmp):
                        pass
            self.assertEqual(list(Path(tmp).glob('job-*')), [])
            from build_cache import prune_cache
            self.assertEqual(prune_cache()['removed_files'], 0)

    def test_nested_job_rejects_changed_cache_environment(self):
        with tempfile.TemporaryDirectory() as tmp:
            with BuildJob(tmp) as job:
                command = [sys.executable, '-c',
                           'import os,subprocess,sys;'
                           'os.environ["GOCACHE"]="/unrelated";'
                           f'sys.exit(subprocess.call([sys.executable,{str(SCRIPT)!r},"--is-active"]))']
                self.assertEqual(job.run(command), 1)

    def test_existing_legacy_job_joins_without_reentering_its_lock(self):
        with tempfile.TemporaryDirectory() as tmp:
            with BuildJob(tmp) as job:
                command = [sys.executable, '-c',
                           'import json,os,pathlib,subprocess,sys;'
                           'p=pathlib.Path(os.environ["MILA_BUILD_JOB"]);'
                           'os.environ["MILA_BUILD_ROOT"]=str(p.parent);'
                           'info=json.loads((p/"owner.json").read_text());'
                           'info.pop("cache");(p/"owner.json").write_text(json.dumps(info));'
                           '(p/"cache").mkdir();os.environ["GOCACHE"]=str(p/"cache");'
                           f'r=subprocess.run([sys.executable,{str(SCRIPT)!r},"--",sys.executable,"-c",'
                           '\'import os,pathlib;pathlib.Path(os.environ["GOCACHE"],"joined").write_text(os.environ["MILA_BUILD_JOB"])\'],'
                           'timeout=5);sys.exit(r.returncode)']
                self.assertEqual(job.run(command), 0)
                self.assertEqual((job.path/'cache/joined').read_text(), str(job.path))
                legacy = job.path/'cache'
            self.assertFalse(legacy.exists())

    def test_hard_killed_parent_is_recovered_after_child_exits(self):
        with tempfile.TemporaryDirectory() as tmp:
            env=dict(os.environ,MILA_BUILD_ROOT=tmp)
            env.pop("MILA_BUILD_JOB",None)
            p=subprocess.Popen([sys.executable,str(SCRIPT),'--',sys.executable,'-c','import time;time.sleep(.5)'],env=env)
            try:
                deadline=time.monotonic()+5
                while time.monotonic()<deadline:
                    markers=list(Path(tmp).glob('job-*/owner.json'))
                    if markers and json.loads(markers[0].read_text()).get('group'):break
                    time.sleep(.02)
                else:self.fail('child did not start')
                old=markers[0].parent;p.kill();p.wait()
                cache = Path(json.loads(markers[0].read_text())['cache'])
                (cache/'keep').write_text('cached artifact')
                # The inherited lock remains held until the real child exits.
                with BuildJob(tmp):
                    self.assertFalse(old.exists())
                self.assertEqual(list(Path(tmp).glob('job-*')),[])
                self.assertTrue((cache/'keep').exists())
            finally:
                if p.poll() is None:p.kill();p.wait()

    def test_sigterm_stops_child_and_removes_work(self):
        with tempfile.TemporaryDirectory() as tmp:
            env=dict(os.environ,MILA_BUILD_ROOT=tmp)
            env.pop("MILA_BUILD_JOB",None)
            p=subprocess.Popen([sys.executable,str(SCRIPT),'--',sys.executable,'-c','import time;time.sleep(60)'],env=env)
            try:
                deadline=time.monotonic()+5
                while time.monotonic()<deadline:
                    markers=list(Path(tmp).glob('job-*/owner.json'))
                    if markers and json.loads(markers[0].read_text()).get('group'):break
                    time.sleep(.02)
                else:self.fail('child did not start')
                cache = Path(json.loads(markers[0].read_text())['cache'])
                (cache/'keep').write_text('cached artifact')
                p.send_signal(signal.SIGTERM);self.assertEqual(p.wait(timeout=10),130)
                self.assertEqual(list(Path(tmp).glob('job-*')),[])
                self.assertTrue((cache/'keep').exists())
            finally:
                if p.poll() is None:p.kill();p.wait()

    def test_exited_leader_gives_descendant_time_to_handle_sigterm(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            child = '''
from pathlib import Path
import signal
import sys
import time

def stop(*_):
    time.sleep(0.15)
    Path(sys.argv[1]).write_text("stopped")
    raise SystemExit(0)

signal.signal(signal.SIGTERM, stop)
print("ready", flush=True)
signal.pause()
'''
            leader = '''
import subprocess
import sys

child = subprocess.Popen([sys.executable, "-c", *sys.argv[1:]],
                         stdout=subprocess.PIPE, text=True)
assert child.stdout.readline().strip() == "ready"
'''
            with BuildJob(root/'scratch') as job:
                receipt = root/'receipt'
                self.assertEqual(job.run([sys.executable, '-c', leader, child, str(receipt)]), 0)
                self.assertEqual(receipt.read_text(), 'stopped')
                path = job.path
            self.assertFalse(path.exists())

    def test_different_roots_and_jobs_share_cache_and_preserve_flags(self):
        with tempfile.TemporaryDirectory() as tmp:
            with patch.dict(os.environ, GOFLAGS='-p=1 -tags=example', GOMAXPROCS='1'):
                with BuildJob(Path(tmp)/'one') as first:
                    cache = first.cache.path
                    (cache/'artifact').write_text('reuse')
                    self.assertEqual(first.env['GOFLAGS'], '-p=1 -tags=example -trimpath')
                    self.assertEqual(first.env['GOMAXPROCS'], '1')
            with patch.dict(os.environ, GOFLAGS='-trimpath=false'):
                with BuildJob(Path(tmp)/'two') as second:
                    self.assertEqual(cache, second.cache.path)
                    self.assertTrue((cache/'artifact').exists())
                    self.assertIn('-trimpath=false', second.env['GOFLAGS'])
                    self.assertNotIn('-trimpath ', second.env['GOFLAGS'])

    def test_cache_and_scratch_must_not_overlap(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            for scratch, cache in ((root, root), (root/'work', root), (root, root/'cache')):
                with self.subTest(scratch=scratch, cache=cache):
                    with self.assertRaisesRegex(RuntimeError, 'must not overlap'):
                        with BuildJob(scratch, cache):
                            pass
