from concurrent.futures import CancelledError, ThreadPoolExecutor
import fcntl
import json
import os
from pathlib import Path
import select
import shutil
import signal
import subprocess
import sys
import tempfile
import time
import unittest
from unittest.mock import patch

from test_worktree import Repository, SCRIPTS
import verify


class SDKCancellationTest(unittest.TestCase):
    def test_fast_failure_stops_and_reaps_peer_before_releasing_lock(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            commit = 'fixture'
            script = root/'suite.py'
            script.write_text("""import os
from pathlib import Path
import signal
import sys
import time

marker = Path(os.environ['MARKER'])
assert os.getpid() == os.getpgrp()
if sys.argv[1] == 'official':
    if os.environ['IGNORE_TERM'] == 'yes':
        signal.signal(signal.SIGTERM, signal.SIG_IGN)
    else:
        def stop(*_):
            marker.with_suffix('.term').touch()
            raise SystemExit(0)
        signal.signal(signal.SIGTERM, stop)
    pending = marker.with_suffix('.next')
    pending.write_text(str(os.getpid()))
    pending.replace(marker)
    time.sleep(15)
else:
    deadline = time.monotonic() + 5
    while not marker.exists():
        if time.monotonic() >= deadline:
            raise SystemExit(99)
        time.sleep(.01)
    raise SystemExit(23)
""")

            def checkout(common, commit, source, env, log=None, **options):
                (source/'scripts').mkdir(parents=True)
                (source/'scripts/check.sh').write_text('exec "$FIXTURE_PYTHON" "$FIXTURE_SCRIPT" "$@"\n')

            for ignore in ('no', 'yes'):
                with self.subTest(ignore=ignore):
                    marker = root/f'marker-{ignore}'
                    env = dict(os.environ, MARKER=str(marker), IGNORE_TERM=ignore,
                               FIXTURE_PYTHON=sys.executable, FIXTURE_SCRIPT=str(script))
                    with (patch.object(verify, 'git', return_value=str(root)),
                          patch.object(verify, 'build_env', return_value=env),
                          patch.object(verify, 'checkout', side_effect=checkout),
                          patch.object(verify, 'expected_receipt', return_value={'fixture': True}),
                          patch.object(verify, 'SDK_STOP_TIMEOUT', .5)):
                        start = time.monotonic()
                        with self.assertRaisesRegex(RuntimeError, 'enhanced check failed') as raised:
                            verify.verify([commit], full=True)
                    self.assertEqual(raised.exception.__cause__.returncode, 23)
                    self.assertLess(time.monotonic()-start, 6)
                    self.assertEqual(marker.with_suffix('.term').exists(), ignore == 'no')
                    with self.assertRaises(ProcessLookupError):
                        os.kill(int(marker.read_text()), 0)
                    records = root/'mila-checks'
                    with (records/'check.lock').open('a') as lock:
                        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
                    self.assertFalse((records/commit/'passed.json').exists())

    def test_cancelled_suite_does_not_start_checkout_or_check(self):
        with tempfile.TemporaryDirectory() as tmp, patch.object(verify.subprocess, 'Popen') as popen:
            root = Path(tmp)
            processes = verify.SDKProcesses()
            processes.stop()
            with self.assertRaises(CancelledError):
                verify.run_sdk(root/'enhanced', 'fixture', root, {}, processes=processes, clone_from=root)
            popen.assert_not_called()


class CheckOutputTest(unittest.TestCase):
    def test_gate_reclaims_outputs_on_success_and_failure(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            scripts, commands, scratch = root/'scripts', root/'bin', root/'scratch'
            for directory in (scripts, commands, scratch):
                directory.mkdir()
            script = scripts/'check.sh'
            shutil.copyfile(SCRIPTS/'check.sh', script)
            for name in ('python3', 'git', 'gofmt', 'go'):
                command = commands/name
                command.write_text('#!/bin/sh\n[ "$1" != build ] || exit "$BUILD_STATUS"\n')
                command.chmod(0o755)
            for status in (0, 7):
                with self.subTest(status=status):
                    result = subprocess.run(['bash', str(script), 'official'],
                                            env=dict(os.environ, TMPDIR=str(scratch),
                                                     PATH=str(commands)+os.pathsep+os.environ['PATH'],
                                                     BUILD_STATUS=str(status)),
                                            capture_output=True, text=True)
                    self.assertEqual(result.returncode, status, result.stdout + result.stderr)
                    self.assertEqual(list(scratch.iterdir()), [])

    def test_full_check_shards_only_gallery_and_opts_in_to_coverage(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            scripts, commands = root/'scripts', root/'bin'
            scripts.mkdir()
            commands.mkdir()
            script = scripts/'check.sh'
            shutil.copyfile(SCRIPTS/'check.sh', script)
            for name in ('python3', 'git', 'gofmt', 'go'):
                command = commands/name
                command.write_text("""#!/bin/sh
[ "${0##*/}" != gofmt ] || echo gofmt >> "$SHARED"
case "$1" in
    enhancements/*/build.py) shift ;;
esac
case "$1" in
    -m|scripts/check-locales.py|scripts/check-sdk.py) echo "$1" >> "$SHARED" ;;
    list) printf '%s\n' example.org/ui/internal/gallery example.org/ui/internal/gallery/examples/demo example.org/ui/tests/markdown example.org/ui/tests/architecture example.org/ui/cmd/mila-ui-mcp example.org/ui/cmd/gallery ;;
    test)
        test "${GOOS:-}" != js || exit 0
        printf '<%s>' "$@" >> "$TRACE"
        printf '\n' >> "$TRACE"
        ;;
esac
""")
                command.chmod(0o755)
            trace = root/'trace'
            shared = root/'shared'
            cases = [
                ('official', '1', '0', '', '0'),
                ('enhanced', '0', '0', '', '0'),
                ('enhanced', '1', '0', '', '0'),
                ('official', '0', '1', '', '0'),
                ('official', '0', '0', 'true', '0'),
                ('official', '0', '0', '1', '0'),
                ('official', '0', '0', '', '1'),
            ]
            for mode, skip, coverage, ci, disable in cases:
                with self.subTest(mode=mode, skip=skip, coverage=coverage, ci=ci, disable=disable):
                    trace.unlink(missing_ok=True)
                    shared.write_text('')
                    result = subprocess.run(['bash', str(script), mode],
                                            env=dict(os.environ, TMPDIR=str(root), TRACE=str(trace),
                                                     SHARED=str(shared), CI=ci, MILA_NO_TEST_CACHE=disable,
                                                     PATH=str(commands)+os.pathsep+os.environ['PATH'],
                                                     MILA_SKIP_SHARED_CHECKS=skip, MILA_COVERAGE=coverage),
                                            capture_output=True, text=True)
                    self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
                    checks = ['-m', 'scripts/check-locales.py', 'gofmt', 'scripts/check-sdk.py']
                    self.assertEqual(shared.read_text().splitlines(),
                                     checks if mode == 'official' or skip == '0' else [])
                    options = '<-timeout=20m>' + ('<-coverpkg=./ui/...>' if coverage == '1' else '')
                    fresh = '<test><-count=1>' + options
                    cached = fresh if ci or '1' in (disable, coverage) else '<test>' + options
                    self.assertEqual(trace.read_text().splitlines(), [
                        fresh + '<example.org/ui/tests/markdown><example.org/ui/tests/architecture><example.org/ui/cmd/mila-ui-mcp><example.org/ui/cmd/gallery>',
                        cached + '<example.org/ui/internal/gallery/examples/demo>',
                        fresh + '<-exec><' + verify.GALLERY_EXEC + '><./internal/gallery>',
                    ])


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

    def test_blank_go_binary_does_not_add_checkout_to_path(self):
        r = self.repo
        r.git(r.primary, 'config', 'mila.goBinary', '  ')
        result = subprocess.run(
            [sys.executable, '-c',
             'import runpy,sys; print(runpy.run_path(sys.argv[1])["build_env"]()["PATH"])',
             str(SCRIPTS/'verify.py')],
            cwd=r.primary, env=self.env, capture_output=True, text=True, check=True,
        )
        self.assertEqual(result.stdout.rstrip('\n'), self.env['PATH'])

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
printf '%s\\n' "$PWD" "$MILA_BUILD_ROOT" > "$TRACE.$mode"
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
        self.env = dict(os.environ, TRACE=str(self.trace), MILA_FULL_VERIFY='1')

    def push(self, *refs, cwd=None):
        return subprocess.run(['git', 'push', 'origin', *refs], env=self.env, cwd=cwd or self.repo.primary,
                              text=True, capture_output=True)

    def check_head(self, cwd=None, full=True):
        args = [sys.executable, str(SCRIPTS/'verify.py'), '--check-head']
        if full:
            args.append('--full')
        return subprocess.run(args, env=self.env, cwd=cwd or self.repo.primary, text=True, capture_output=True,
                              timeout=30)

    def extend_suite(self, checks):
        r = self.repo
        with (r.primary/'scripts/check.sh').open('a') as suite:
            suite.write(checks)
        r.git(r.primary, 'add', 'scripts/check.sh')
        self.sha = r.commit(r.primary, 'Exercise conditional checks')

    def test_local_merge_multiple_refs_retry_and_receipt_shared_between_worktrees(self):
        r = self.repo
        r.git(r.primary, 'switch', '-c', 'feature')
        self.sha = r.commit(r.primary, 'Finished feature')
        r.git(r.primary, 'switch', 'main')
        r.git(r.primary, 'merge', '--ff-only', 'feature')
        self.assertFalse(self.trace.exists())
        task = r.root/'task'
        r.git(r.primary, 'worktree', 'add', '-b', 'batch', str(task), self.sha)
        with ThreadPoolExecutor(2) as pool:
            preflights = list(pool.map(self.check_head, (task, r.primary)))
        for preflight in preflights:
            self.assertEqual(preflight.returncode, 0, preflight.stderr)
        self.assertEqual(sum('Reusing both' in p.stdout for p in preflights), 1)
        self.assertEqual(sorted(self.trace.read_text().splitlines()),
                         [f'enhanced {self.sha} saved', f'official {self.sha} saved'])
        directories = [path for mode in ('official', 'enhanced')
                       for path in self.trace.with_suffix('.'+mode).read_text().splitlines()]
        self.assertEqual(len(set(directories)), 4, directories)
        r.git(r.primary, '-c', 'user.name=Contributor', '-c', 'user.email=contributor@example.org',
              'tag', '-a', 'v-fixture', self.sha, '-m', 'Fixture release')
        pushed = self.push('main', 'feature', 'v-fixture')
        self.assertEqual(pushed.returncode, 0, pushed.stderr)
        self.assertIn('Reusing both', pushed.stdout+pushed.stderr)
        self.assertEqual(r.git(r.remote, 'rev-parse', 'main'), self.sha)
        self.assertEqual(self.push('--delete', 'feature').returncode, 0)
        self.assertEqual(len(self.trace.read_text().splitlines()), 2)
        receipt = r.primary/'.git/mila-checks'/self.sha/'passed.json'
        current = json.loads(receipt.read_text())
        receipt.write_text(json.dumps({key: current[key] for key in ('commit', 'environment')}))
        refreshed = self.check_head(task)
        self.assertEqual(refreshed.returncode, 0, refreshed.stderr)
        self.assertEqual(len(self.trace.read_text().splitlines()), 4)

    def test_uncached_mode_requires_a_new_receipt(self):
        self.env.update(CI='', MILA_NO_TEST_CACHE='', MILA_COVERAGE='')
        for disable in ('', '1'):
            self.env['MILA_NO_TEST_CACHE'] = disable
            result = self.check_head()
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertNotIn('Reusing both', result.stdout)
            receipt = self.repo.primary/'.git/mila-checks'/self.sha/'passed.json'
            self.assertEqual(json.loads(receipt.read_text())['no_test_cache'], bool(disable))
        self.assertCountEqual(self.trace.read_text().splitlines(),
                              [f'{sdk} {self.sha} saved' for sdk in ('official', 'enhanced')] * 2)

    def test_node_checks_use_the_effective_toolchain_and_retry_a_failed_upgrade(self):
        r = self.repo
        self.extend_suite('if command -v node >/dev/null; then node "$mode"; fi\n')
        commands = r.root/'commands'
        commands.mkdir()
        for name in ('bash', 'cat', 'git', 'python3', 'seq', 'sleep'):
            (commands/name).symlink_to(shutil.which(name))
        self.env['PATH'] = 'node_modules/.bin' + os.pathsep + str(commands)
        node_runs = self.trace.with_suffix('.node')
        # The caller has a local runtime and version override; neither is in Git.
        node = r.primary/'node_modules/.bin/node'
        node.parent.mkdir(parents=True)
        node.write_text("""#!/bin/sh
if test "$1" = --version; then
    if test -f .node-version; then cat .node-version; else cat "$TRACE.version"; fi
    exit
fi
echo "$1" >> "$TRACE.node"
test "$1" != enhanced || test ! -f "$TRACE.reject"
""")
        node.chmod(0o755)
        version = self.trace.with_suffix('.version')
        version.write_text('v22.0.0\n')
        (r.primary/'.node-version').write_text('v24.0.0\n')
        first = self.check_head()
        self.assertEqual(first.returncode, 0, first.stderr)
        self.assertFalse(node_runs.exists())

        # Only mila.goBinary now puts node on the clean checkouts' PATH.
        (r.root/'node').symlink_to(node)
        self.env['PATH'] = str(commands)
        available = self.check_head()
        self.assertEqual(available.returncode, 0, available.stderr)
        self.assertTrue(node_runs.is_file(), available.stdout)
        self.assertCountEqual(node_runs.read_text().splitlines(), ['official', 'enhanced'])
        self.env['PATH'] += os.pathsep + str(r.root/'unused')
        cached = self.push('main')
        self.assertEqual(cached.returncode, 0, cached.stderr)
        self.assertIn('Reusing both', cached.stdout+cached.stderr)
        self.assertEqual(len(self.trace.read_text().splitlines()), 4)

        version.write_text('v24.0.0\n')
        reject = self.trace.with_suffix('.reject')
        reject.touch()
        failed = self.check_head()
        self.assertNotEqual(failed.returncode, 0)
        self.assertIn('enhanced check failed', failed.stderr)
        self.assertFalse((r.primary/'.git/mila-checks'/self.sha/'passed.json').exists())
        reject.unlink()
        retry = self.check_head()
        self.assertEqual(retry.returncode, 0, retry.stderr)
        self.assertCountEqual(node_runs.read_text().splitlines(), ['official', 'enhanced']*3)
        (r.root/'node').unlink()
        missing = self.check_head()
        self.assertEqual(missing.returncode, 0, missing.stderr)
        self.assertEqual(len(self.trace.read_text().splitlines()), 10)
        self.assertEqual(len(node_runs.read_text().splitlines()), 6)
        (r.root/'node').touch(mode=0o644)
        broken = self.check_head()
        self.assertNotEqual(broken.returncode, 0, broken.stdout)
        self.assertFalse((r.primary/'.git/mila-checks'/self.sha/'passed.json').exists())

    def test_same_node_version_with_different_launcher_or_options_rechecks_wasm(self):
        r = self.repo
        node = r.primary/'tools/node'
        node.parent.mkdir()
        node.write_text('#!/bin/sh\nif test "$1" = --version; then echo v22; exit; fi\n'
                        'test "${NODE_OPTIONS:-}" != --jitless\n')
        node.chmod(0o755)
        r.git(r.primary, 'add', 'tools/node')
        self.extend_suite('node "$mode"\n')
        self.env['PATH'] = 'tools' + os.pathsep + self.env['PATH']
        self.env.pop('NODE_OPTIONS', None)
        passed = self.check_head()
        self.assertEqual(passed.returncode, 0, passed.stderr)
        cached = self.check_head()
        self.assertEqual(cached.returncode, 0, cached.stderr)
        self.assertIn('Reusing both', cached.stdout)

        replacement = r.root/'node'
        shutil.copy2(node, replacement)
        installed = self.check_head()
        self.assertEqual(installed.returncode, 0, installed.stderr)
        update = r.root/'next-node'
        update.write_text(node.read_text() + 'exit 23\n')
        update.chmod(0o755)
        update.replace(replacement)
        failed = self.check_head()
        self.assertNotEqual(failed.returncode, 0, failed.stdout)
        self.assertIn('check failed', failed.stderr)
        replacement.unlink()
        recovered = self.check_head()
        self.assertEqual(recovered.returncode, 0, recovered.stderr)
        self.env['NODE_OPTIONS'] = '--jitless'
        failed = self.check_head()
        self.assertNotEqual(failed.returncode, 0, failed.stdout)
        self.assertIn('check failed', failed.stderr)

    def test_runtime_change_during_the_suites_does_not_earn_a_receipt(self):
        r = self.repo
        version = self.trace.with_suffix('.version')
        version.write_text('v22.0.0\n')
        node = r.root/'node'
        node.write_text('#!/bin/sh\ncat "$TRACE.version"\n')
        node.chmod(0o755)
        self.extend_suite('if test "$mode" = official; then echo v24.0.0 > "$TRACE.version"; fi\n')
        changed = self.check_head()
        self.assertNotEqual(changed.returncode, 0, changed.stdout)
        self.assertIn('environment changed', changed.stderr)
        self.assertFalse((r.primary/'.git/mila-checks'/self.sha/'passed.json').exists())
        stable = self.check_head()
        self.assertEqual(stable.returncode, 0, stable.stderr)
        self.assertEqual(len(self.trace.read_text().splitlines()), 4)

    def test_strict_skill_check_cannot_reuse_an_advisory_pass(self):
        self.extend_suite("""
if test -n "${CI:-}" || test "${MILA_STRICT_SKILL:-}" = 1; then
    test ! -f "$TRACE.drift"
fi
""")
        drift = self.trace.with_suffix('.drift')
        drift.touch()
        self.env.update(MILA_NO_TEST_CACHE='', MILA_COVERAGE='')
        self.env.pop('CI', None)
        self.env['MILA_STRICT_SKILL'] = '0'
        advisory = self.check_head()
        self.assertEqual(advisory.returncode, 0, advisory.stderr)
        receipt = self.repo.primary/'.git/mila-checks'/self.sha/'passed.json'
        self.assertFalse(json.loads(receipt.read_text())['strict_skill_index'])
        self.env.pop('MILA_STRICT_SKILL')
        for mode in ('official', 'enhanced'):
            self.trace.with_suffix('.'+mode).unlink()
        strict = self.check_head()
        self.assertNotEqual(strict.returncode, 0, strict.stdout)
        self.assertFalse(receipt.exists())
        drift.unlink()
        retry = self.check_head()
        self.assertEqual(retry.returncode, 0, retry.stderr)
        self.assertTrue(json.loads(receipt.read_text())['strict_skill_index'])
        self.env['CI'] = 'true'
        uncached = self.check_head()
        self.assertEqual(uncached.returncode, 0, uncached.stderr)
        self.assertNotIn('Reusing both', uncached.stdout)
        self.assertTrue(json.loads(receipt.read_text())['no_test_cache'])
        self.env['CI'] = '1'
        cached = self.check_head()
        self.assertEqual(cached.returncode, 0, cached.stderr)
        self.assertIn('Reusing both', cached.stdout)
        self.assertEqual(len(self.trace.read_text().splitlines()), 8)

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
        shutil.copy2(SCRIPTS/'shard_test_exec.py', local/'shard_test_exec.py')
        (local/'build_job.py').write_text(
            "import json, os, sys\nfrom pathlib import Path\n"
            "Path(os.environ['TRACE']).write_text(json.dumps(sys.argv[1:]))\n")
        for args, command in (([], ['go', 'build', '-o', os.devnull, './cmd/gallery']),
                              (['quick', './tests/button'], ['go', 'test', '-count=1', './tests/button']),
                              (['quick', './internal/gallery'],
                               ['go', 'test', '-count=1', '-exec', verify.GALLERY_EXEC, './internal/gallery']),
                              (['quick', '-timeout', '3m', 'internal/gallery', '-v'],
                               ['go', 'test', '-count=1', '-exec', verify.GALLERY_EXEC,
                                '-timeout', '3m', './internal/gallery', '-v']),
                              (['quick', '-run', '^TestOne$', './internal/gallery'],
                               ['go', 'test', '-count=1', '-run', '^TestOne$', './internal/gallery'])):
            checked = subprocess.run([str(local/'check.sh'), *args], cwd=r.primary, env=self.env,
                                     capture_output=True, text=True)
            self.assertEqual(checked.returncode, 0, checked.stderr)
            self.assertEqual(json.loads(self.trace.read_text()), ['--', *command])
        self.assertFalse((r.primary/'.git/mila-checks').exists())

    def test_quick_disallows_shards_with_selection_or_custom_execution(self):
        for args in (['-test.run=TestOne'], ['-list', '.'], ['-exec', 'other'], ['-json'],
                     ['-skip=TestOne'], ['-shuffle=on'], ['-coverprofile', 'out'],
                     ['-args', '-test.run=TestOne'], ['./tests/button']):
            with self.subTest(args=args):
                self.assertIsNone(verify.quick_gallery_index(['./internal/gallery', *args]))

    def test_sdk_jobs_split_default_shards_and_keep_explicit_overrides(self):
        for cpus, env, expected in ((7, {}, '3'), (1, {}, '1'), (None, {}, '1'),
                                    (8, {'MILA_GALLERY_SHARDS': '5'}, '5')):
            with self.subTest(cpus=cpus, env=env), tempfile.TemporaryDirectory() as tmp:
                root = Path(tmp)
                with (patch.object(verify.os, 'cpu_count', return_value=cpus),
                      patch.object(verify, 'checkout'),
                      patch.object(verify, 'expected_receipt', return_value={'fixture': True}),
                      patch.object(verify, 'run_sdk') as run_sdk):
                    verify.verify_commit(root, self.sha, root/'records', dict(env, MILA_SKIP_SHARED_CHECKS='1'), full=True)
                self.assertCountEqual([(call.args[0].name, call.args[3]['MILA_GALLERY_SHARDS'])
                                       for call in run_sdk.call_args_list],
                                      [('official', expected), ('enhanced', expected)])
                self.assertCountEqual([(call.args[0].name, call.args[3].get('MILA_SKIP_SHARED_CHECKS'))
                                       for call in run_sdk.call_args_list],
                                      [('official', None), ('enhanced', '1')])


class FastPrePushTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.repo = r = Repository(tmp.name)
        scripts = r.primary/'scripts'
        scripts.mkdir()
        (scripts/'check.sh').write_text("""set -eu
mode=$1
shift || true
printf '%s|%s|%s|%s\\n' "$mode" "$(git rev-parse HEAD)" "${MILA_SKIP_GALLERY_TEST:-0}" "$*" >> "$TRACE"
""")
        (r.primary/'README.md').write_text('seed\n')
        r.git(r.primary, 'add', 'scripts', 'README.md')
        self.base = r.commit(r.primary, 'Initial seed')
        r.git(r.primary, 'push', 'origin', 'main')
        hook = r.primary/'.git/hooks/pre-push'
        shutil.copy2(SCRIPTS/'verify.py', hook)
        self.trace = r.root/'fast-runs'
        go = r.root/'go'
        go.write_text('#!/bin/sh\necho fixture-toolchain\n')
        go.chmod(0o755)
        r.git(r.primary, 'config', 'mila.goBinary', str(go))
        self.env = dict(os.environ, TRACE=str(self.trace))
        self.env.pop('MILA_FULL_VERIFY', None)

    def commit_file(self, relpath, content, message):
        target = self.repo.primary/relpath
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(content)
        self.repo.git(self.repo.primary, 'add', relpath)
        return self.repo.commit(self.repo.primary, message)

    def test_classify_fast_scope_routes_only_affected_dual_track_packages(self):
        self.assertEqual(verify.classify_fast_scope(['docs/components/button.md']), ([], False, False))
        self.assertEqual(verify.classify_fast_scope(['scripts/verify.py']), ([], False, True))
        self.assertEqual(verify.classify_fast_scope(['ui/button/button.go']), ([], True, False))
        self.assertEqual(verify.classify_fast_scope(['ui/markdown/cjk_breaks.go']), (['./tests/markdown'], True, False))
        self.assertEqual(verify.classify_fast_scope(['internal/uikernel/workingcore/core.go']), (['./tests/working'], True, False))
        self.assertEqual(verify.classify_fast_scope(['internal/gallery/slider_range_enhanced_test.go']),
                         (['./tests/slider'], True, False))
        self.assertEqual(verify.classify_fast_scope(['enhancements/mygo-v0.10.0/build.py']),
                         (sorted(verify.ENHANCED_COMPONENT_TESTS.values()), True, True))
        self.assertEqual(verify.classify_fast_scope(None),
                         (sorted(verify.ENHANCED_COMPONENT_TESTS.values()), True, True))

    def test_enhanced_component_map_covers_every_repo_enhanced_file(self):
        repo_root = SCRIPTS.parent
        discovered = set()
        for top in ('ui', 'tests'):
            base = repo_root/top
            if not base.is_dir():
                continue
            for path in base.rglob('*.go'):
                text = path.read_text(encoding='utf-8', errors='ignore')
                if 'mila_enhanced' in text and '//go:build' in text[:300]:
                    rel = path.relative_to(repo_root).parts
                    if len(rel) >= 2 and rel[1] != 'architecture':
                        discovered.add(rel[1])
        self.assertTrue(discovered, 'expected at least one dual-track component in repo')
        self.assertTrue(discovered.issubset(set(verify.ENHANCED_COMPONENT_TESTS.keys())),
                        f'missing dual-track packages from verify.ENHANCED_COMPONENT_TESTS: {sorted(discovered - set(verify.ENHANCED_COMPONENT_TESTS))}')

    def test_default_push_runs_fast_only_and_skips_gallery_on_docs_only(self):
        sha = self.commit_file('docs/guide.md', 'docs update\n', 'Docs only')
        pushed = subprocess.run(['git', 'push', 'origin', 'main'], env=self.env, cwd=self.repo.primary,
                                text=True, capture_output=True)
        self.assertEqual(pushed.returncode, 0, pushed.stderr)
        self.assertEqual(self.trace.read_text().splitlines(), [f'fast|{sha}|1|'])

    def test_default_push_runs_targeted_enhanced_when_dual_track_package_changes(self):
        sha = self.commit_file('ui/markdown/reader.go', 'package markdown\n', 'Touch markdown')
        pushed = subprocess.run(['git', 'push', 'origin', 'main'], env=self.env, cwd=self.repo.primary,
                                text=True, capture_output=True)
        self.assertEqual(pushed.returncode, 0, pushed.stderr)
        self.assertEqual(self.trace.read_text().splitlines(), [
            f'fast|{sha}|0|',
            f'enhanced-affected|{sha}|0|./tests/markdown',
        ])

    def test_fast_receipt_does_not_satisfy_full_but_full_receipt_satisfies_fast(self):
        sha = self.commit_file('ui/button/button.go', 'package button\n', 'Touch button')
        fast = subprocess.run([sys.executable, str(SCRIPTS/'verify.py'), '--check-head'],
                              env=self.env, cwd=self.repo.primary, text=True, capture_output=True)
        self.assertEqual(fast.returncode, 0, fast.stderr)
        self.assertEqual(self.trace.read_text().splitlines(), [f'fast|{sha}|0|'])

        # Explicit --full cannot reuse a fast receipt.
        full = subprocess.run([sys.executable, str(SCRIPTS/'verify.py'), '--check-head', '--full'],
                              env=self.env, cwd=self.repo.primary, text=True, capture_output=True)
        self.assertEqual(full.returncode, 0, full.stderr)
        lines = self.trace.read_text().splitlines()
        self.assertEqual(len(lines), 3)
        self.assertCountEqual(lines[1:], [f'official|{sha}|0|', f'enhanced|{sha}|0|'])

        # Subsequent default fast push reuses the full receipt with zero extra runs.
        pushed = subprocess.run(['git', 'push', 'origin', 'main'], env=self.env, cwd=self.repo.primary,
                                text=True, capture_output=True)
        self.assertEqual(pushed.returncode, 0, pushed.stderr)
        self.assertIn('Reusing both full SDK checks', pushed.stdout + pushed.stderr)
        self.assertEqual(len(self.trace.read_text().splitlines()), 3)

    def test_check_sh_fast_and_enhanced_affected_modes(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            scripts, commands = root/'scripts', root/'bin'
            scripts.mkdir()
            commands.mkdir()
            shutil.copyfile(SCRIPTS/'check.sh', scripts/'check.sh')
            for name in ('python3', 'git', 'gofmt', 'go'):
                cmd = commands/name
                cmd.write_text("""#!/bin/sh
case "$1" in
    enhancements/*/build.py) echo "ENHANCED" >> "$TRACE"; shift ;;
esac
case "$1" in
    list) printf '%s\\n' example.org/ui/internal/gallery example.org/ui/tests/architecture example.org/ui/tests/markdown example.org/ui/tests/button ;;
    test|build)
        printf '<%s>' "$@" >> "$TRACE"
        printf '\\n' >> "$TRACE"
        ;;
esac
""")
                cmd.chmod(0o755)
            trace = root/'trace'
            env = dict(os.environ, TMPDIR=str(root), TRACE=str(trace),
                       PATH=str(commands)+os.pathsep+os.environ['PATH'],
                       CI='', MILA_NO_TEST_CACHE='0', MILA_COVERAGE='0', MILA_SKIP_GALLERY_TEST='1')
            res = subprocess.run(['bash', str(scripts/'check.sh'), 'fast'], env=env, capture_output=True, text=True)
            self.assertEqual(res.returncode, 0, res.stdout + res.stderr)
            self.assertEqual(trace.read_text().splitlines(), [
                '<test><-count=1><-timeout=20m><example.org/ui/tests/architecture>',
                '<test><-timeout=20m><example.org/ui/tests/markdown><example.org/ui/tests/button>',
                '<build><-o><' + next(line for line in trace.read_text().splitlines() if line.startswith('<build>')).split('<')[3].rstrip('>') + '><./cmd/gallery>',
            ])
            trace.unlink()
            env_with_gallery = dict(env, MILA_SKIP_GALLERY_TEST='0')
            res_gal = subprocess.run(['bash', str(scripts/'check.sh'), 'fast'], env=env_with_gallery, capture_output=True, text=True)
            self.assertEqual(res_gal.returncode, 0, res_gal.stdout + res_gal.stderr)
            gal_lines = trace.read_text().splitlines()
            self.assertIn('<test><-timeout=20m><-run><^TestCatalog><./internal/gallery>', gal_lines)
            trace.unlink()
            res2 = subprocess.run(['bash', str(scripts/'check.sh'), 'enhanced-affected', './tests/markdown'],
                                  env=env, capture_output=True, text=True)
            self.assertEqual(res2.returncode, 0, res2.stdout + res2.stderr)
            lines2 = trace.read_text().splitlines()
            self.assertEqual(lines2[0], 'ENHANCED')
            self.assertEqual(lines2[1], '<test><-timeout=20m><./tests/markdown>')
            self.assertEqual(lines2[2], 'ENHANCED')
            self.assertTrue(lines2[3].startswith('<build><-o><') and lines2[3].endswith('><./cmd/gallery>'))
