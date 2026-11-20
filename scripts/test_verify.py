import json
import os
from pathlib import Path
import select
import shutil
import signal
import subprocess
import sys
import tempfile
import unittest

from test_worktree import Repository, SCRIPTS


class QuickCheckScratchTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.repo = r = Repository(tmp.name)
        scripts = r.primary/'scripts'
        scripts.mkdir()
        shutil.copy2(SCRIPTS/'build_cache.py', scripts/'build_cache.py')
        shutil.copy2(SCRIPTS/'build_job.py', scripts/'owned_build_job.py')
        # Observe contention at the actual scratch lock. Signal a waiter before
        # taking the same blocking path as the build wrapper.
        (scripts/'build_job.py').write_text("""import fcntl
from pathlib import Path
import runpy

flock = fcntl.flock

def observe_scratch(fd, operation):
    fcntl.flock = flock
    assert operation == fcntl.LOCK_EX
    try:
        flock(fd, operation | fcntl.LOCK_NB)
    except BlockingIOError:
        print('waiting for scratch', flush=True)
        flock(fd, operation)

fcntl.flock = observe_scratch
runpy.run_path(str(Path(__file__).with_name('owned_build_job.py')), run_name='__main__')
""")
        go = r.root/'go'
        go.write_text("""#!/usr/bin/env python3
import json
import os
import sys

print(json.dumps([os.environ['MILA_BUILD_JOB'], os.environ['GOCACHE']]), flush=True)
sys.stdin.read()
""")
        go.chmod(0o755)
        r.git(r.primary, 'add', 'scripts')
        r.commit(r.primary, 'Build fixtures')
        self.task = r.root/'linked task'
        r.git(r.primary, 'worktree', 'add', '--detach', str(self.task))
        shutil.copy2(SCRIPTS/'verify.py', r.primary/'.git/hooks/pre-push')
        r.git(r.primary, 'config', 'alias.mila-check',
              '!python3 "$(git rev-parse --path-format=absolute --git-path hooks/pre-push)" --quick')
        r.git(r.primary, 'config', 'mila.goBinary', str(go))
        self.env = dict(os.environ, HOME=str(r.root/'home'), PYTHONDONTWRITEBYTECODE='1',
                        PATH=str(r.root)+os.pathsep+os.environ['PATH'])
        for variable in ('MILA_BUILD_ROOT', 'MILA_BUILD_JOB', 'MILA_GO_CACHE_ROOT'):
            self.env.pop(variable, None)

    def start(self, *command, cwd, **env):
        process = subprocess.Popen(command, cwd=cwd, env=dict(self.env, **env),
                                   stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                   stderr=subprocess.STDOUT, text=True, start_new_session=True)
        self.addCleanup(self.reap, process)
        return process

    @staticmethod
    def reap(process):
        if process.returncode is not None:
            return
        try:
            process.communicate(timeout=5)
        except subprocess.TimeoutExpired:
            os.killpg(process.pid, signal.SIGKILL)
            process.communicate(timeout=5)

    def event(self, process):
        self.assertTrue(select.select([process.stdout], [], [], 10)[0], 'Build did not report its lock or job')
        return process.stdout.readline().rstrip('\n')

    def entered(self, process):
        event = self.event(process)
        self.assertTrue(event.startswith('['), f'Expected build entry, got {event!r}')
        return tuple(map(Path, json.loads(event)))

    def finish(self, process):
        output, _ = process.communicate(timeout=10)
        self.assertEqual(process.returncode, 0, output)

    def test_linked_worktrees_enter_while_an_unrelated_build_holds_the_default_lock(self):
        r = self.repo
        unrelated = self.start(sys.executable, str(r.primary/'scripts/build_job.py'), '--', 'go', cwd=r.peer)
        unrelated_job, shared_cache = self.entered(unrelated)
        self.assertEqual(unrelated_job.parent, Path(self.env['HOME'])/'.cache/mila-ui/build-work')
        first = self.start('git', 'mila-check', cwd=r.primary)
        second = self.start('git', 'mila-check', cwd=self.task)
        first_job, first_cache = self.entered(first)
        second_job, second_cache = self.entered(second)
        self.assertEqual(len({unrelated_job.parent, first_job.parent, second_job.parent}), 3)
        self.assertEqual(first_cache, shared_cache)
        self.assertEqual(second_cache, shared_cache)
        for process in (second, first, unrelated):
            self.finish(process)

    def test_quick_checks_serialize_on_the_same_worktree_or_explicit_root(self):
        for directory, env in ((self.task/'scripts', {}),
                               (self.repo.primary, {'MILA_BUILD_ROOT': str(self.repo.root/'explicit')})):
            with self.subTest(directory=directory):
                first = self.start('git', 'mila-check', cwd=self.task, **env)
                first_job, _ = self.entered(first)
                if env:
                    self.assertEqual(first_job.parent, Path(env['MILA_BUILD_ROOT']))
                second = self.start('git', 'mila-check', cwd=directory, **env)
                self.assertEqual(self.event(second), 'waiting for scratch')
                self.assertTrue(first_job.exists())
                self.finish(first)
                second_job, _ = self.entered(second)
                self.assertEqual(second_job.parent, first_job.parent)
                self.finish(second)
                self.assertFalse(first_job.exists())
                self.assertFalse(second_job.exists())

    def test_quick_check_recovers_scratch_after_moving_a_linked_worktree(self):
        first = self.start('git', 'mila-check', cwd=self.task)
        first_job, _ = self.entered(first)
        orphan = first_job.parent/'job-orphan'
        orphan.mkdir()
        (orphan/'owner.json').write_text('{"owner":"mila-ui-build-v1","group":null}')
        self.finish(first)
        moved = self.task.with_name('moved task')
        self.repo.git(self.repo.primary, 'worktree', 'move', str(self.task), str(moved))
        second = self.start('git', 'mila-check', cwd=moved)
        second_job, _ = self.entered(second)
        self.assertEqual(second_job.parent, first_job.parent)
        self.assertFalse(orphan.exists())
        self.finish(second)

    def test_quick_check_joins_an_active_build_job(self):
        command = ("import json, os; "
                   "print(json.dumps([os.environ['MILA_BUILD_JOB'], os.environ['GOCACHE']]), flush=True); "
                   "os.execvp('git', ['git', 'mila-check'])")
        result = subprocess.run([sys.executable, 'scripts/build_job.py', '--', sys.executable, '-c', command],
                                cwd=self.task, env=self.env, stdin=subprocess.DEVNULL,
                                text=True, capture_output=True, timeout=15, check=True)
        outer, nested = map(json.loads, result.stdout.splitlines())
        self.assertEqual(outer, nested)


class PushChecksTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.repo = r = Repository(tmp.name)
        scripts = r.primary/'scripts'
        scripts.mkdir()
        # The suites rendezvous in the test fixture to prove they run concurrently.
        (scripts/'check.sh').write_text("""set -eu
mode=$1
printf '%s %s %s\\n' "$mode" "$(git rev-parse HEAD)" "$(cat value)" >> "$TRACE"
touch "$TRACE.$mode"
other=official
if test "$mode" = official; then other=enhanced; fi
for attempt in $(seq 1 100); do
    test -f "$TRACE.$other" && break
    sleep .02
done
test -f "$TRACE.$other"
test "$(cat value)" != "reject-$mode"
""")
        (r.primary/'value').write_text('saved')
        r.git(r.primary, 'add', 'scripts', 'value')
        self.sha = r.commit(r.primary, 'Test suites')
        hook = r.primary/'.git/hooks/pre-push'
        shutil.copy2(SCRIPTS/'verify.py', hook)
        self.trace = r.root/'runs'
        go = r.root/'go'
        go.write_text('#!/bin/sh\necho fixture-toolchain\n')
        go.chmod(0o755)
        r.git(r.primary, 'config', 'mila.goBinary', str(go))
        self.env = dict(os.environ, TRACE=str(self.trace))

    def push(self, *refs, cwd=None):
        return subprocess.run(['git', 'push', 'origin', *refs], env=self.env, cwd=cwd or self.repo.primary,
                              text=True, capture_output=True)

    def test_local_merge_multiple_refs_retry_and_receipt_shared_between_worktrees(self):
        r = self.repo
        r.git(r.primary, 'switch', '-c', 'feature')
        self.sha = r.commit(r.primary, 'Finished feature')
        r.git(r.primary, 'switch', 'main')
        r.git(r.primary, 'merge', '--ff-only', 'feature')
        self.assertFalse(self.trace.exists())
        task = r.root/'task'
        r.git(r.primary, 'worktree', 'add', '-b', 'batch', str(task), self.sha)
        preflight = subprocess.run([sys.executable, str(SCRIPTS/'verify.py'), '--check-head'],
                                   env=self.env, cwd=task, capture_output=True, text=True)
        self.assertEqual(preflight.returncode, 0, preflight.stderr)
        self.assertEqual(sorted(self.trace.read_text().splitlines()),
                         [f'enhanced {self.sha} saved', f'official {self.sha} saved'])
        r.git(r.primary, '-c', 'user.name=Contributor', '-c', 'user.email=contributor@example.org',
              'tag', '-a', 'v-fixture', self.sha, '-m', 'Fixture release')
        pushed = self.push('main', 'feature', 'v-fixture')
        self.assertEqual(pushed.returncode, 0, pushed.stderr)
        self.assertIn('Reusing both', pushed.stdout+pushed.stderr)
        self.assertEqual(r.git(r.remote, 'rev-parse', 'main'), self.sha)
        self.assertEqual(self.push('--delete', 'feature').returncode, 0)
        self.assertEqual(len(self.trace.read_text().splitlines()), 2)

    def test_push_checks_the_sent_commit_rejects_failure_and_retries(self):
        r = self.repo
        r.git(r.primary, 'branch', 'good', self.sha)
        (r.primary/'value').write_text('reject-enhanced')
        r.git(r.primary, 'add', 'value')
        bad = r.commit(r.primary, 'Rejected revision')
        (r.primary/'value').write_text('uncommitted rescue')
        sent = self.push('good')
        self.assertEqual(sent.returncode, 0, sent.stderr)
        self.assertEqual(sorted(self.trace.read_text().splitlines()),
                         [f'enhanced {self.sha} saved', f'official {self.sha} saved'])
        original = r.git(r.remote, 'rev-parse', 'main')
        for attempt in range(2):
            failed = self.push('main')
            self.assertNotEqual(failed.returncode, 0)
            self.assertIn('enhanced check failed', failed.stderr)
        self.assertEqual(self.trace.read_text().count(f'enhanced {bad} reject-enhanced'), 2)
        self.assertEqual(r.git(r.remote, 'rev-parse', 'main'), original)
        self.assertEqual((r.primary/'value').read_text(), 'uncommitted rescue')

    def test_quick_default_and_targeted_regressions_do_not_start_the_full_suites(self):
        r = self.repo
        local = r.primary/'scripts'
        shutil.copy2(SCRIPTS/'verify.py', local/'verify.py')
        shutil.copy2(SCRIPTS/'check.sh', local/'check.sh')
        (local/'build_job.py').write_text(
            "import json, os, sys\nfrom pathlib import Path\n"
            "Path(os.environ['TRACE']).write_text(json.dumps(sys.argv[1:]))\n")
        for args, command in (([], ['go', 'build', '-o', os.devnull, './cmd/gallery']),
                              (['quick', './tests/button'], ['go', 'test', '-count=1', './tests/button'])):
            checked = subprocess.run([str(local/'check.sh'), *args], cwd=r.primary, env=self.env,
                                     capture_output=True, text=True)
            self.assertEqual(checked.returncode, 0, checked.stderr)
            self.assertEqual(json.loads(self.trace.read_text()), ['--', *command])
        self.assertFalse((r.primary/'.git/mila-checks').exists())
