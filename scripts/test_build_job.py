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
    def test_success_failure_and_nested_work_are_reclaimed(self):
        for code in (0, 9):
            with self.subTest(code=code), tempfile.TemporaryDirectory() as tmp:
                with patch('build_job.shutil.disk_usage') as usage:
                    usage.return_value.free = 10*1024**3
                    with BuildJob(tmp) as job:
                        path = job.path
                        command = [sys.executable, str(SCRIPT), '--', sys.executable, '-c',
                                   'import os,pathlib,sys;pathlib.Path(os.environ["GOCACHE"],"payload").write_bytes(b"cache");sys.exit('+str(code)+')']
                        self.assertEqual(job.run(command), code)
                self.assertFalse(path.exists())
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

    def test_live_group_is_not_reclaimed(self):
        with tempfile.TemporaryDirectory() as tmp:
            old=Path(tmp)/'job-live';old.mkdir()
            (old/'owner.json').write_text(json.dumps({'owner':'mila-ui-build-v1','group':os.getpgrp()}))
            with self.assertRaisesRegex(RuntimeError,'still active'):
                with BuildJob(tmp):pass
            self.assertTrue(old.exists())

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
                # The inherited lock remains held until the real child exits.
                with BuildJob(tmp):
                    self.assertFalse(old.exists())
                self.assertEqual(list(Path(tmp).glob('job-*')),[])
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
                p.send_signal(signal.SIGTERM);self.assertEqual(p.wait(timeout=10),130)
                self.assertEqual(list(Path(tmp).glob('job-*')),[])
            finally:
                if p.poll() is None:p.kill();p.wait()
