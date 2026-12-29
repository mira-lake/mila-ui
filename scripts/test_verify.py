from concurrent.futures import ThreadPoolExecutor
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
import wasm_build


class SDKCancellationTest(unittest.TestCase):
    def test_interrupt_stops_and_reaps_check_before_releasing_lock(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            commit = 'fixture'
            script = root/'suite.py'
            script.write_text("""import os
from pathlib import Path
import signal
import time

marker = Path(os.environ['MARKER'])
assert os.getpid() == os.getpgrp()
if os.environ['IGNORE_TERM'] == 'yes':
    signal.signal(signal.SIGTERM, signal.SIG_IGN)
else:
    def stop(*_):
        marker.with_suffix('.term').touch()
        raise SystemExit(0)
    signal.signal(signal.SIGTERM, stop)
marker.write_text(str(os.getpid()))
os.kill(os.getppid(), signal.SIGINT)
time.sleep(15)
""")

            def checkout(common, commit, source, env):
                (source/'scripts').mkdir(parents=True)
                (source/'scripts/check.sh').write_text('exec "$FIXTURE_PYTHON" "$FIXTURE_SCRIPT" "$@"\n')

            for full, ignore in ((True, 'no'), (False, 'yes')):
                with self.subTest(full=full, ignore=ignore):
                    marker = root/f'marker-{ignore}'
                    env = dict(os.environ, MARKER=str(marker), IGNORE_TERM=ignore, MILA_FULL_VERIFY='0',
                               FIXTURE_PYTHON=sys.executable, FIXTURE_SCRIPT=str(script))
                    with (patch.object(verify, 'git', return_value=str(root)),
                          patch.object(verify, 'build_env', return_value=env),
                          patch.object(verify, 'checkout', side_effect=checkout),
                          patch.object(verify, 'changed_paths', return_value=None),
                          patch.object(verify, 'expected_receipt', return_value={'fixture': True}),
                          patch.object(verify, 'SDK_STOP_TIMEOUT', .5)):
                        start = time.monotonic()
                        with self.assertRaises(KeyboardInterrupt):
                            verify.verify([commit], full=full)
                    self.assertLess(time.monotonic()-start, 6)
                    self.assertEqual(marker.with_suffix('.term').exists(), ignore == 'no')
                    with self.assertRaises(ProcessLookupError):
                        os.kill(int(marker.read_text()), 0)
                    records = root/'mila-checks'
                    with (records/'check.lock').open('a') as lock:
                        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
                    self.assertEqual(list((records/commit).glob('passed*.json')), [])

    def test_cancelled_waiter_does_not_start_checkout_or_check(self):
        with (tempfile.TemporaryDirectory() as tmp,
              patch.object(verify, 'git', return_value=tmp),
              patch.object(verify, 'build_env', return_value={}),
              patch.object(verify.fcntl, 'flock', side_effect=KeyboardInterrupt),
              patch.object(verify.subprocess, 'Popen') as popen):
            with self.assertRaises(KeyboardInterrupt):
                verify.verify(['fixture'])
            popen.assert_not_called()


class CheckOutputTest(unittest.TestCase):
    @staticmethod
    def _stage_official_toolchain(root):
        scripts, commands = root/'scripts', root/'bin'
        scripts.mkdir(exist_ok=True)
        commands.mkdir(exist_ok=True)
        for name in ('check.sh', 'wasm_build.py', 'build_job.py', 'build_cache.py'):
            shutil.copyfile(SCRIPTS/name, scripts/name)
        (commands/'python3').write_text("""#!/bin/sh
if [ "$1" = scripts/wasm_build.py ]; then exec "$REAL_PYTHON" "$@"; fi
[ -n "${SHARED:-}" ] || exit 0
case "$1" in
    -m|scripts/check-locales.py|scripts/check-sdk.py) echo "$1" >> "$SHARED" ;;
    scripts/generate-*|scripts/check-doc-examples.py|scripts/check-hygiene.py|scripts/size_gate.py) echo "$*" >> "$SHARED" ;;
esac
""")
        (commands/'python3').chmod(0o755)
        for name in ('git', 'gofmt'):
            cmd = commands/name
            cmd.write_text('#!/bin/sh\n[ -z "${SHARED:-}" ] || [ "${0##*/}" != gofmt ] || echo gofmt >> "$SHARED"\n')
            cmd.chmod(0o755)
        (commands/'go').write_text("""#!/bin/sh
case "$1" in
    env) echo /toolchain ;;
    vet|tool) [ -z "${STEPS:-}" ] || echo "${GOOS:-native} $*" >> "$STEPS" ;;
    build)
        if test "${GOOS:-}" = js; then
            [ "${WASM_BUILD_STATUS:-0}" = 0 ] || exit "$WASM_BUILD_STATUS"
            prev=""
            for arg in "$@"; do
                if test "$prev" = -o; then
                    if test "${WASM_LEAK_PATH:-0}" = 1; then
                        printf 'dep\\n=>\\t/tmp/host/repo\\t(devel)\\n' > "$arg"
                    else
                        printf 'clean-wasm' > "$arg"
                    fi
                    break
                fi
                prev="$arg"
            done
            if [ -n "${STEPS:-}" ]; then
                printf 'wasm-build|GOOS=%s|GOARCH=%s|CGO=%s|GOWORK=%s|' "$GOOS" "$GOARCH" "$CGO_ENABLED" "$GOWORK" >> "$STEPS"
                printf '<%s>' "$@" >> "$STEPS"
                printf '\\n' >> "$STEPS"
            fi
        else
            [ "${BUILD_STATUS:-0}" = 0 ] || exit "$BUILD_STATUS"
            [ -z "${STEPS:-}" ] || echo "native $*" >> "$STEPS"
        fi
        ;;
    list) printf '%s\\n' example.org/ui/internal/gallery example.org/ui/internal/gallery/examples/demo example.org/ui/tests/markdown example.org/ui/tests/architecture example.org/ui/tests/visual example.org/ui/cmd/mila-ui-mcp example.org/ui/cmd/gallery ;;
    test)
        if test "${GOOS:-}" = js; then
            if [ -n "${STEPS:-}" ]; then
                printf 'wasm-test|GOOS=%s|GOARCH=%s|CGO=%s|GOWORK=%s|GOMAXPROCS=%s|' "$GOOS" "$GOARCH" "$CGO_ENABLED" "$GOWORK" "$GOMAXPROCS" >> "$STEPS"
                printf '<%s>' "$@" >> "$STEPS"
                printf '\\n' >> "$STEPS"
            fi
            exit "${WASM_TEST_STATUS:-0}"
        fi
        if [ -n "${TRACE:-}" ]; then
            printf 'skip_skill=%s:visual_update=%s:' "${MILA_SKIP_SKILL_INDEX_CHECK:-0}" "${MILA_VISUAL_UPDATE-unset}" >> "$TRACE"
            printf '<%s>' "$@" >> "$TRACE"
            printf '\\n' >> "$TRACE"
        fi
        ;;
esac
""")
        (commands/'go').chmod(0o755)
        return scripts/'check.sh', commands

    def test_gate_reclaims_outputs_on_success_and_failure(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            scratch = root/'scratch'
            scratch.mkdir()
            script, commands = self._stage_official_toolchain(root)
            (commands/'node').touch(mode=0o755)
            steps = root/'steps'
            cases = (
                ('ok', {'BUILD_STATUS': '0'}, 0),
                ('native_fail', {'BUILD_STATUS': '7'}, 7),
                ('wasm_build_fail', {'WASM_BUILD_STATUS': '9'}, 9),
                ('wasm_leaked_path', {'WASM_LEAK_PATH': '1'}, 1),
                ('bad_goflags_modfile', {'GOFLAGS': '-modfile=alt.mod'}, 1),
                ('bad_goflags_overlay', {'GOFLAGS': '-overlay=alt.json'}, 1),
                ('wasm_test_fail', {'WASM_TEST_STATUS': '11'}, 11),
            )
            for label, extra_env, expected_rc in cases:
                with self.subTest(label=label):
                    steps.write_text('')
                    env = dict(os.environ, TMPDIR=str(scratch), STEPS=str(steps),
                               PATH=str(commands)+os.pathsep+os.environ['PATH'],
                               REAL_PYTHON=sys.executable)
                    env.pop('GOFLAGS', None)
                    env.update(extra_env)
                    result = subprocess.run(['bash', str(script), 'official'], env=env,
                                            capture_output=True, text=True)
                    self.assertEqual(result.returncode, expected_rc, result.stdout + result.stderr)
                    self.assertEqual(list(scratch.iterdir()), [])
                    if label.startswith('bad_goflags'):
                        self.assertIn('modfile', result.stderr)
                        self.assertNotIn('wasm-build|', steps.read_text())

    def test_full_check_shards_only_gallery_and_opts_in_to_coverage(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            script, commands = self._stage_official_toolchain(root)
            workspace = root.resolve()/'go.work'
            workspace.write_text('go 1.27.3\nuse .\n')
            trace, shared, steps = root/'trace', root/'shared', root/'steps'
            # Node may share a directory with bash and the other core utilities.
            for name in ('bash', 'dirname', 'mktemp', 'rm', 'find'):
                (commands/name).symlink_to(shutil.which(name))
            matrix = [
                ('0', '', '0', True), ('1', '', '0', True), ('0', 'true', '0', True),
                ('0', '1', '0', True), ('0', '', '1', True), ('0', '', '0', False),
            ]
            for coverage, ci, disable, with_node in matrix:
                with self.subTest(coverage=coverage, ci=ci, disable=disable, with_node=with_node):
                    node_bin = commands/'node'
                    if with_node:
                        node_bin.touch(mode=0o755)
                    else:
                        node_bin.unlink(missing_ok=True)
                    trace.unlink(missing_ok=True)
                    shared.write_text('')
                    steps.write_text('')
                    env = dict(os.environ, TMPDIR=str(root), TRACE=str(trace),
                               SHARED=str(shared), STEPS=str(steps), CI=ci,
                               REAL_PYTHON=sys.executable,
                               MILA_NO_TEST_CACHE=disable, MILA_COVERAGE=coverage,
                               MILA_VISUAL_UPDATE='1',
                               MILA_SKIP_GALLERY_TEST='1', MILA_RUN_SCRIPT_TESTS='0',
                               PATH=str(commands))
                    env.pop('GOFLAGS', None)
                    result = subprocess.run(['bash', str(script), 'official'], env=env,
                                            capture_output=True, text=True)
                    self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
                    step_lines = steps.read_text().splitlines()
                    modules = ['.', './cmd/gallery', './internal/gallery', './internal/galleryfont', './tests']
                    self.assertEqual(len(step_lines), len(modules) + 3 + int(with_node), step_lines)
                    vet, *mygo, native, wasm = step_lines[:-1] if with_node else step_lines
                    patterns = ''.join(f' {module}/...' for module in modules)
                    self.assertTrue(vet.endswith(patterns), vet)
                    overlay = vet.removeprefix('native vet ').removesuffix(patterns)
                    self.assertRegex(overlay, r'^-overlay=.*/tests\.json$')
                    self.assertEqual(mygo, [f'native tool mygo vet {module}' for module in modules])
                    self.assertRegex(native, r'^native build -o .*/gallery \./cmd/gallery$')
                    check_dir = Path(native.split(' -o ', 1)[1].split(' ', 1)[0]).parent
                    self.assertEqual(shared.read_text().splitlines(), [
                        '-m', 'scripts/check-locales.py', 'scripts/check-hygiene.py --strict', 'gofmt', 'scripts/check-sdk.py',
                        'scripts/generate-agent-guides.py --check', 'scripts/generate-skill-index.py --check',
                        'scripts/generate-overview.py --check',
                        'scripts/generate-gallery-examples.py --check', 'scripts/check-doc-examples.py official',
                        'scripts/size_gate.py --profile probe',
                        f'scripts/size_gate.py --profile gallery --check-wasm {check_dir}/gallery.wasm',
                    ])
                    canonical_build = wasm_build.wasm_build_args('./cmd/gallery', check_dir/'gallery.wasm')
                    expected_wasm = ''.join(f'<{a}>' for a in canonical_build[1:])
                    self.assertEqual(wasm, f'wasm-build|GOOS=js|GOARCH=wasm|CGO=0|GOWORK={workspace}|{expected_wasm}')
                    if with_node:
                        canonical_test = ['test', *canonical_build[2:-3], '-count=1', '-exec=/toolchain/lib/wasm/go_js_wasm_exec', './cmd/gallery']
                        expected_node = ''.join(f'<{a}>' for a in canonical_test)
                        self.assertEqual(step_lines[-1], f'wasm-test|GOOS=js|GOARCH=wasm|CGO=0|GOWORK={workspace}|GOMAXPROCS=1|{expected_node}')
                    options = '<-timeout=20m>' + ('<-coverpkg=./ui/...>' if coverage == '1' else '')
                    fresh = '<test><-count=1>' + options
                    cached = fresh if ci or '1' in (disable, coverage) else '<test>' + options
                    self.assertEqual(trace.read_text().splitlines(), [
                        'skip_skill=1:visual_update=unset:' + fresh + '<example.org/ui/tests/markdown><example.org/ui/tests/architecture><example.org/ui/tests/visual><example.org/ui/cmd/mila-ui-mcp><example.org/ui/cmd/gallery>',
                        'skip_skill=0:visual_update=unset:' + cached.replace('<test>', f'<test><{overlay}>') + '<example.org/ui/internal/gallery/examples/demo>',
                        'skip_skill=0:visual_update=unset:' + fresh + '<-exec><' + verify.GALLERY_EXEC + '><./internal/gallery>',
                    ])

    def test_coverage_includes_x_namespace_only_when_go_packages_exist(self):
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
case "$1" in
    list) printf '%s\n' example.org/ui/tests/button ;;
    test)
        printf '<%s>' "$@" >> "$TRACE"
        printf '\n' >> "$TRACE"
        ;;
esac
""")
                command.chmod(0o755)
            trace = root/'trace'
            env = dict(os.environ, TMPDIR=str(root), TRACE=str(trace),
                       MILA_COVERAGE='1', MILA_SKIP_GALLERY_TEST='1', MILA_RUN_SCRIPT_TESTS='0',
                       PATH=str(commands)+os.pathsep+os.environ['PATH'])

            # No x/ directory -> cover only ./ui/...
            res = subprocess.run(['bash', str(script), 'fast'], env=env, capture_output=True, text=True)
            self.assertEqual(res.returncode, 0, res.stdout + res.stderr)
            self.assertIn('<-coverpkg=./ui/...>', trace.read_text())

            # x/ with only non-Go files or testdata -> still cover only ./ui/...
            trace.unlink()
            (root/'x/session/testdata').mkdir(parents=True)
            (root/'x/README.md').write_text('# x\n')
            (root/'x/session/testdata/fixture.go').write_text('package fixture\n')
            res = subprocess.run(['bash', str(script), 'fast'], env=env, capture_output=True, text=True)
            self.assertEqual(res.returncode, 0, res.stdout + res.stderr)
            self.assertIn('<-coverpkg=./ui/...>', trace.read_text())

            # x/ with a real Go package file -> cover both ./ui/... and ./x/...
            trace.unlink()
            (root/'x/session/doc.go').write_text('package session\n')
            res = subprocess.run(['bash', str(script), 'fast'], env=env, capture_output=True, text=True)
            self.assertEqual(res.returncode, 0, res.stdout + res.stderr)
            self.assertIn('<-coverpkg=./ui/...,./x/...>', trace.read_text())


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
        (scripts/'check.sh').write_text("""set -eu
mode=$1
printf '%s %s %s\\n' "$mode" "$(git rev-parse HEAD)" "$(cat value)" >> "$TRACE"
printf '%s\\n' "$PWD" "$MILA_BUILD_ROOT" > "$TRACE.$mode"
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
        self.assertEqual(sum('Reusing full' in p.stdout for p in preflights), 1)
        self.assertEqual(sorted(self.trace.read_text().splitlines()),
                         [f'official {self.sha} saved'])
        source, scratch = map(Path, self.trace.with_suffix('.official').read_text().splitlines())
        self.assertNotEqual(source, scratch)
        self.assertNotIn(source, (task, r.primary))
        self.assertEqual(source.parent, scratch.parent)
        self.assertFalse(source.parent.exists())
        r.git(r.primary, '-c', 'user.name=Contributor', '-c', 'user.email=contributor@example.org',
              'tag', '-a', 'v-fixture', self.sha, '-m', 'Fixture release')
        pushed = self.push('main', 'feature', 'v-fixture')
        self.assertEqual(pushed.returncode, 0, pushed.stderr)
        self.assertIn('Reusing full', pushed.stdout+pushed.stderr)
        self.assertEqual(r.git(r.remote, 'rev-parse', 'main'), self.sha)
        self.assertEqual(self.push('--delete', 'feature').returncode, 0)
        self.assertEqual(len(self.trace.read_text().splitlines()), 1)
        receipt = r.primary/'.git/mila-checks'/self.sha/'passed.json'
        current = json.loads(receipt.read_text())
        receipt.write_text(json.dumps({key: current[key] for key in ('commit', 'environment')}))
        refreshed = self.check_head(task)
        self.assertEqual(refreshed.returncode, 0, refreshed.stderr)
        self.assertEqual(len(self.trace.read_text().splitlines()), 2)

    def test_uncached_mode_requires_a_new_receipt(self):
        self.env.update(CI='', MILA_NO_TEST_CACHE='', MILA_COVERAGE='')
        for disable in ('', '1'):
            self.env['MILA_NO_TEST_CACHE'] = disable
            result = self.check_head()
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertNotIn('Reusing full', result.stdout)
            receipt = self.repo.primary/'.git/mila-checks'/self.sha/'passed.json'
            self.assertEqual(json.loads(receipt.read_text())['no_test_cache'], bool(disable))
        self.assertCountEqual(self.trace.read_text().splitlines(),
                              [f'official {self.sha} saved'] * 2)

    def test_termination_cancels_the_outgoing_check_and_keeps_its_log(self):
        self.env['FIXTURE_PYTHON'] = sys.executable
        self.extend_suite("""exec "$FIXTURE_PYTHON" -c '
import os, signal, time
print(os.getpid(), flush=True)
os.kill(os.getppid(), signal.SIGTERM)
time.sleep(15)'
""")
        result = self.check_head()
        self.assertEqual(result.returncode, 130, result.stderr)
        records = self.repo.primary/'.git/mila-checks'/self.sha
        self.assertFalse((records/'passed.json').exists())
        with self.assertRaises(ProcessLookupError):
            os.kill(int((records/'official.log').read_text()), 0)

    def test_node_checks_use_the_effective_toolchain_and_retry_a_failed_upgrade(self):
        r = self.repo
        self.extend_suite('if command -v node >/dev/null; then node "$mode"; fi\n')
        commands = r.root/'commands'
        commands.mkdir()
        for name in ('bash', 'cat', 'git', 'python3'):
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
test "$1" != official || test ! -f "$TRACE.reject"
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
        self.assertCountEqual(node_runs.read_text().splitlines(), ['official'])
        self.env['PATH'] += os.pathsep + str(r.root/'unused')
        cached = self.push('main')
        self.assertEqual(cached.returncode, 0, cached.stderr)
        self.assertIn('Reusing full', cached.stdout+cached.stderr)
        self.assertEqual(len(self.trace.read_text().splitlines()), 2)

        version.write_text('v24.0.0\n')
        reject = self.trace.with_suffix('.reject')
        reject.touch()
        failed = self.check_head()
        self.assertNotEqual(failed.returncode, 0)
        self.assertIn('official check failed', failed.stderr)
        self.assertFalse((r.primary/'.git/mila-checks'/self.sha/'passed.json').exists())
        reject.unlink()
        retry = self.check_head()
        self.assertEqual(retry.returncode, 0, retry.stderr)
        self.assertCountEqual(node_runs.read_text().splitlines(), ['official']*3)
        (r.root/'node').unlink()
        missing = self.check_head()
        self.assertEqual(missing.returncode, 0, missing.stderr)
        self.assertEqual(len(self.trace.read_text().splitlines()), 5)
        self.assertEqual(len(node_runs.read_text().splitlines()), 3)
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
        self.assertIn('Reusing full', cached.stdout)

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

    def test_runtime_change_during_the_check_does_not_earn_a_receipt(self):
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
        self.assertEqual(len(self.trace.read_text().splitlines()), 2)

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
        self.trace.with_suffix('.official').unlink()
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
        self.assertNotIn('Reusing full', uncached.stdout)
        self.assertTrue(json.loads(receipt.read_text())['no_test_cache'])
        self.env['CI'] = '1'
        cached = self.check_head()
        self.assertEqual(cached.returncode, 0, cached.stderr)
        self.assertIn('Reusing full', cached.stdout)
        self.assertEqual(len(self.trace.read_text().splitlines()), 4)

    def test_push_checks_the_sent_commit_rejects_failure_and_retries(self):
        r = self.repo
        r.git(r.primary, 'branch', 'good', self.sha)
        (r.primary/'value').write_text('reject-official')
        r.git(r.primary, 'add', 'value')
        bad = r.commit(r.primary, 'Rejected revision')
        (r.primary/'value').write_text('uncommitted rescue')
        sent = self.push('good')
        self.assertEqual(sent.returncode, 0, sent.stderr)
        self.assertEqual(sorted(self.trace.read_text().splitlines()),
                         [f'official {self.sha} saved'])
        original = r.git(r.remote, 'rev-parse', 'main')
        for attempt in range(2):
            failed = self.push('main')
            self.assertNotEqual(failed.returncode, 0)
            self.assertIn('official check failed', failed.stderr)
        self.assertEqual(self.trace.read_text().count(f'official {bad} reject-official'), 2)
        self.assertEqual(r.git(r.remote, 'rev-parse', 'main'), original)
        self.assertEqual((r.primary/'value').read_text(), 'uncommitted rescue')

    def test_quick_default_and_targeted_regressions_do_not_start_the_full_check(self):
        r = self.repo
        local = r.primary/'scripts'
        shutil.copy2(SCRIPTS/'verify.py', local/'verify.py')
        shutil.copy2(SCRIPTS/'check.sh', local/'check.sh')
        shutil.copy2(SCRIPTS/'shard_test_exec.py', local/'shard_test_exec.py')
        (local/'build_job.py').write_text(
            "import json, os, sys\nfrom pathlib import Path\n"
            "Path(os.environ['TRACE']).write_text(json.dumps(sys.argv[1:]))\n")
        (r.primary/'go.work').write_text('go 1.27.3\nuse .\n')
        for args, isolated_pkgs, command in (
            ([], [], ['go', 'build', './cmd/gallery', './examples/...']),
            (['quick', './tests/button'], ['./tests/button'],
             [sys.executable, 'scripts/private_tests.py', '-count=1', './tests/button']),
            (['quick', '-run', '^TestClick$', './tests/button'], ['./tests/button'],
             [sys.executable, 'scripts/private_tests.py', '-count=1', '-run', '^TestClick$', './tests/button']),
            (['quick', './tests/button', '--', 'fixture'], ['./tests/button'],
             [sys.executable, 'scripts/private_tests.py', '-count=1', './tests/button', '--', 'fixture']),
            (['quick', './tests/button', '-run', 'TestClick', './tests/menu'], ['./tests/button'],
             [sys.executable, 'scripts/private_tests.py', '-count=1', './tests/button', '-run', 'TestClick', './tests/menu']),
            (['quick', '-buildvcs', './tests/button', './tests/menu'], ['./tests/button', './tests/menu'],
             [sys.executable, 'scripts/private_tests.py', '-count=1', '-buildvcs', './tests/button', './tests/menu']),
            (['quick', '-unknownflag', './tests/button'], [],
             [sys.executable, 'scripts/private_tests.py', '-count=1', '-unknownflag', './tests/button']),
            (['quick', './ui/...'], ['./ui/...'],
             [sys.executable, 'scripts/private_tests.py', '-count=1', './ui/...']),
            (['quick', 'github.com/mira-lake/mila-ui/ui/dropzone'], ['github.com/mira-lake/mila-ui/ui/dropzone'],
             [sys.executable, 'scripts/private_tests.py', '-count=1', 'github.com/mira-lake/mila-ui/ui/dropzone']),
            (['quick', '-overlay=source.json', './ui/button'], ['./ui/button'],
             ['go', 'test', '-count=1', '-overlay=source.json', './ui/button']),
            (['quick', '-overlay=source.json', './x/session'], ['./x/session'],
             ['go', 'test', '-count=1', '-overlay=source.json', './x/session']),
            (['quick', './internal/gallery'], ['./internal/gallery'],
             [sys.executable, 'scripts/private_tests.py', '-count=1', '-exec', verify.GALLERY_EXEC, './internal/gallery']),
            (['quick', '-timeout', '3m', 'internal/gallery', '-v'], ['./internal/gallery'],
             [sys.executable, 'scripts/private_tests.py', '-count=1', '-exec', verify.GALLERY_EXEC,
              '-timeout', '3m', './internal/gallery', '-v']),
            (['quick', '-run', '^TestOne$', './internal/gallery'], ['./internal/gallery'],
             [sys.executable, 'scripts/private_tests.py', '-count=1', '-run', '^TestOne$', './internal/gallery']),
        ):
            with self.subTest(args=args):
                checked = subprocess.run([str(local/'check.sh'), *args], cwd=r.primary, env=self.env,
                                         capture_output=True, text=True)
                self.assertEqual(checked.returncode, 0, checked.stderr)
                expected = [
                    '--', sys.executable, 'scripts/verify.py', '--quick-isolated',
                    *isolated_pkgs, '--', *command,
                ]
                self.assertEqual(json.loads(self.trace.read_text()), expected)
        self.assertFalse((r.primary/'.git/mila-checks').exists())

    def test_quick_disallows_shards_with_selection_or_custom_execution(self):
        for args in (['-test.run=TestOne'], ['-list', '.'], ['-exec', 'other'], ['-json'],
                     ['-skip=TestOne'], ['-shuffle=on'], ['-coverprofile', 'out'],
                     ['-args', '-test.run=TestOne'], ['./tests/button']):
            with self.subTest(args=args):
                self.assertIsNone(verify.quick_gallery_index(['./internal/gallery', *args]))

    def test_full_check_limits_default_shards_and_keeps_explicit_overrides(self):
        for cpus, env, expected in ((7, {}, '3'), (1, {}, '1'), (None, {}, '1'),
                                    (8, {'MILA_GALLERY_SHARDS': '5'}, '5'),
                                    (8, {'MILA_BUILD_PROCS': '1'}, '1'),
                                    (8, {'MILA_BUILD_PROCS': '1', 'MILA_GALLERY_SHARDS': '3'}, '3')):
            with self.subTest(cpus=cpus, env=env), tempfile.TemporaryDirectory() as tmp:
                root = Path(tmp)
                with (patch.object(verify.os, 'cpu_count', return_value=cpus),
                      patch.object(verify, 'checkout'),
                      patch.object(verify, 'expected_receipt', return_value={'fixture': True}),
                      patch.object(verify, 'run_sdk') as run_sdk):
                    verify.verify_commit(root, self.sha, root/'records', env, full=True)
                run_sdk.assert_called_once()
                source, _, _, job_env = run_sdk.call_args.args
                self.assertEqual(source.name, 'official')
                self.assertEqual(job_env['MILA_GALLERY_SHARDS'], expected)

    def test_fast_check_delegates_concurrency_to_build_job(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            with (patch.object(verify, 'checkout'),
                  patch.object(verify, 'changed_paths', return_value=['docs/guide.md']),
                  patch.object(verify, 'expected_receipt', return_value={'fixture': True}),
                  patch.object(verify, 'run_sdk') as run_sdk):
                verify.verify_commit(root, self.sha, root/'records', {'MILA_BUILD_PROCS': '1'}, full=False)
            run_sdk.assert_called_once()
            source, _, _, job_env = run_sdk.call_args.args
            self.assertEqual(source.name, 'fast')
            self.assertNotIn('GOFLAGS', job_env)
            self.assertEqual(job_env['MILA_BUILD_PROCS'], '1')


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
printf '%s|%s|%s|%s|%s\\n' "$mode" "$(git rev-parse HEAD)" "${MILA_SKIP_GALLERY_TEST:-0}" "${MILA_RUN_SCRIPT_TESTS:-1}" "$*" >> "$TRACE"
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

    def test_fast_scope_keeps_gallery_and_script_selection_independent(self):
        for path in ('docs/components/button.md', 'tests/markdown/reader_test.go', 'tests/visual/visual_test.go', 'tests/x/session/session_test.go'):
            self.assertEqual(verify.classify_fast_scope([path]), (False, False))
        for path in ('ui/button/button.go', 'ui/markdown/cjk_breaks.go', 'x/session/doc.go',
                     'internal/uikernel/workingcore/core.go',
                     'internal/gallery/slider_range_test.go', 'cmd/gallery/main.go', 'examples/button/button.go',
                     'go.mod', 'go.sum', 'go.work', 'go.work.sum', 'tests/go.mod', 'tests/go.sum'):
            self.assertEqual(verify.classify_fast_scope([path]), (True, False))
        self.assertEqual(verify.classify_fast_scope(['scripts/verify.py']), (False, True))
        for path in ('scripts/generate-gallery-examples.py', 'scripts/check.sh', 'scripts/shard_test_exec.py'):
            self.assertEqual(verify.classify_fast_scope([path]), (True, True), path)
        self.assertEqual(verify.classify_fast_scope(['scripts/check.sh', 'ui/slider/slider.go']), (True, True))
        self.assertEqual(verify.classify_fast_scope(['scripts/check.sh', 'x/session/doc.go']), (True, True))
        self.assertEqual(verify.classify_fast_scope(None), (True, True))

    def test_all_source_packages_select_gallery_without_a_package_allowlist(self):
        for name in ('ui', 'x', 'internal', 'cmd', 'examples'):
            directory = SCRIPTS.parent / name
            if name == 'x' and not directory.is_dir():
                continue
            files = list(directory.rglob('*.go'))
            self.assertTrue(files)
            for path in files:
                relative = path.relative_to(SCRIPTS.parent).as_posix()
                self.assertEqual(verify.classify_fast_scope([relative]), (True, False), relative)

    def test_default_push_runs_fast_only_and_skips_gallery_on_docs_only(self):
        sha = self.commit_file('docs/guide.md', 'docs update\n', 'Docs only')
        pushed = subprocess.run(['git', 'push', 'origin', 'main'], env=self.env, cwd=self.repo.primary,
                                text=True, capture_output=True)
        self.assertEqual(pushed.returncode, 0, pushed.stderr)
        self.assertEqual(self.trace.read_text().splitlines(), [f'fast|{sha}|1|0|'])

    def test_default_push_runs_once_when_markdown_changes(self):
        sha = self.commit_file('ui/markdown/reader.go', 'package markdown\n', 'Touch markdown')
        pushed = subprocess.run(['git', 'push', 'origin', 'main'], env=self.env, cwd=self.repo.primary,
                                text=True, capture_output=True)
        self.assertEqual(pushed.returncode, 0, pushed.stderr)
        self.assertEqual(self.trace.read_text().splitlines(), [f'fast|{sha}|0|0|'])

    def test_fast_receipt_requires_current_schema_and_covers_only_checked_paths(self):
        ui = self.commit_file('ui/slider/slider.go', 'package slider\n', 'Update slider')
        scripts = self.commit_file('scripts/with\ttab.py', 'pass\n', 'Update script')
        sha = self.commit_file('docs/guide.md', 'docs update\n', 'Update guide')
        receipt = self.repo.primary/'.git/mila-checks'/sha/'passed-fast.json'

        def check_from(base):
            result = subprocess.run([sys.executable, str(SCRIPTS/'verify.py'), 'origin', 'fixture'],
                                    input=f'refs/heads/main {sha} refs/heads/main {base}\n',
                                    cwd=self.repo.primary, env=self.env, text=True, capture_output=True)
            self.assertEqual(result.returncode, 0, result.stderr)
            return result.stdout

        check_from(scripts)
        previous = json.loads(receipt.read_text())
        del previous['schema']
        receipt.write_text(json.dumps(previous))
        check_from(scripts)
        check_from(ui)
        check_from(self.base)
        self.assertIn('Reusing fast check', check_from(ui))
        self.assertIn('Reusing fast check', check_from(scripts))
        self.assertEqual(self.trace.read_text().splitlines(), [
            f'fast|{sha}|1|0|', f'fast|{sha}|1|0|', f'fast|{sha}|1|1|', f'fast|{sha}|0|1|',
        ])

    def test_fast_scope_detects_rename_out_of_checked_prefix(self):
        self.commit_file('ui/sample/sample.go', 'package sample\n\nconst Marker = "moved-payload-text"\n', 'Add sample')
        self.repo.git(self.repo.primary, 'push', '--no-verify', 'origin', 'main')
        (self.repo.primary/'docs').mkdir(parents=True, exist_ok=True)
        self.repo.git(self.repo.primary, 'mv', 'ui/sample/sample.go', 'docs/moved.txt')
        sha = self.repo.commit(self.repo.primary, 'Move out of ui/')
        pushed = subprocess.run(['git', 'push', 'origin', 'main'], env=self.env, cwd=self.repo.primary,
                                text=True, capture_output=True)
        self.assertEqual(pushed.returncode, 0, pushed.stderr)
        # --no-renames reports the deleted ui/sample/sample.go path so gallery checks run.
        self.assertEqual(self.trace.read_text().splitlines(), [f'fast|{sha}|0|0|'])

    def test_pre_push_merges_changed_paths_across_multiple_refs_to_same_commit(self):
        ui_sha = self.commit_file('ui/slider/slider.go', 'package slider\n', 'Touch slider')
        doc_sha = self.commit_file('docs/notes.md', 'notes\n', 'Touch docs')
        # First ref only advances ui_sha -> doc_sha (docs only), while second ref advances
        # self.base -> doc_sha (includes ui/slider/slider.go). Merging both bases must run gallery.
        payload = (
            f'refs/heads/branch-a {doc_sha} refs/heads/branch-a {ui_sha}\n'
            f'refs/heads/branch-b {doc_sha} refs/heads/branch-b {self.base}\n'
        )
        result = subprocess.run(
            [sys.executable, str(SCRIPTS/'verify.py'), 'origin', 'fixture'],
            input=payload,
            cwd=self.repo.primary,
            env=self.env,
            text=True,
            capture_output=True,
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(self.trace.read_text().splitlines(), [f'fast|{doc_sha}|0|0|'])

    def test_pre_push_missing_explicit_remote_base_falls_back_to_full_fast_scope(self):
        doc1_sha = self.commit_file('docs/one.md', 'one\n', 'Docs one')
        doc2_sha = self.commit_file('docs/two.md', 'two\n', 'Docs two')
        missing_oid = '1' * 40
        common = self.repo.primary/'.git'
        self.assertIsNone(verify.changed_paths(common, doc2_sha, base=missing_oid))
        self.assertIsNone(verify.changed_paths_for_bases(common, doc2_sha, [doc1_sha, missing_oid]))
        # One ref has a docs-only diff (doc1_sha -> doc2_sha), while the other references a
        # locally missing non-zero remote OID. Must not fall back to origin/main or commit~1.
        payload = (
            f'refs/heads/branch-a {doc2_sha} refs/heads/branch-a {doc1_sha}\n'
            f'refs/heads/branch-b {doc2_sha} refs/heads/branch-b {missing_oid}\n'
        )
        result = subprocess.run(
            [sys.executable, str(SCRIPTS/'verify.py'), 'origin', 'fixture'],
            input=payload,
            cwd=self.repo.primary,
            env=self.env,
            text=True,
            capture_output=True,
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(self.trace.read_text().splitlines(), [f'fast|{doc2_sha}|0|1|'])

    def test_unversioned_full_receipt_cannot_satisfy_either_check(self):
        sha = self.commit_file('scripts/helper.py', 'pass\n', 'Update script')
        receipt = self.repo.primary/'.git/mila-checks'/sha/'passed.json'

        def check(*args):
            result = subprocess.run([sys.executable, str(SCRIPTS/'verify.py'), '--check-head', *args],
                                    env=self.env, cwd=self.repo.primary, text=True, capture_output=True)
            self.assertEqual(result.returncode, 0, result.stderr)

        check('--full')
        previous = json.loads(receipt.read_text())
        del previous['schema']
        receipt.write_text(json.dumps(previous))
        check()
        check('--full')
        self.assertEqual(self.trace.read_text().splitlines(), [
            f'official|{sha}|0|1|', f'fast|{sha}|1|1|', f'official|{sha}|0|1|',
        ])

    def test_fast_receipt_does_not_satisfy_full_but_full_receipt_satisfies_fast(self):
        sha = self.commit_file('ui/button/button.go', 'package button\n', 'Touch button')
        fast = subprocess.run([sys.executable, str(SCRIPTS/'verify.py'), '--check-head'],
                              env=self.env, cwd=self.repo.primary, text=True, capture_output=True)
        self.assertEqual(fast.returncode, 0, fast.stderr)
        self.assertEqual(self.trace.read_text().splitlines(), [f'fast|{sha}|0|0|'])

        # Explicit --full cannot reuse a fast receipt.
        full = subprocess.run([sys.executable, str(SCRIPTS/'verify.py'), '--check-head', '--full'],
                              env=self.env, cwd=self.repo.primary, text=True, capture_output=True)
        self.assertEqual(full.returncode, 0, full.stderr)
        lines = self.trace.read_text().splitlines()
        self.assertEqual(lines[1:], [f'official|{sha}|0|1|'])

        # Subsequent default fast push reuses the full receipt with zero extra runs.
        pushed = subprocess.run(['git', 'push', 'origin', 'main'], env=self.env, cwd=self.repo.primary,
                                text=True, capture_output=True)
        self.assertEqual(pushed.returncode, 0, pushed.stderr)
        self.assertIn('Reusing full check', pushed.stdout + pushed.stderr)
        self.assertEqual(len(self.trace.read_text().splitlines()), 2)

    def test_check_sh_fast_scopes_gallery_and_rejects_unsupported_modes(self):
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
    -m) echo scripts >> "$TRACE" ;;
    scripts/generate-overview.py|scripts/generate-gallery-examples.py|scripts/wasm_build.py|scripts/size_gate.py) echo "$*" >> "$TRACE" ;;
    list) printf '%s\\n' example.org/ui/internal/gallery example.org/ui/tests/architecture example.org/ui/tests/markdown example.org/ui/tests/visual example.org/ui/tests/button ;;
    test)
        printf 'skip_skill=%s:' "${MILA_SKIP_SKILL_INDEX_CHECK:-0}" >> "$TRACE"
        printf '<%s>' "$@" >> "$TRACE"
        printf '\\n' >> "$TRACE"
        ;;
    build)
        printf '<%s>' "$@" >> "$TRACE"
        printf '\\n' >> "$TRACE"
        ;;
esac
""")
                cmd.chmod(0o755)
            trace = root/'trace'
            env = dict(os.environ, TMPDIR=str(root), TRACE=str(trace),
                       PATH=str(commands)+os.pathsep+os.environ['PATH'],
                       CI='', MILA_NO_TEST_CACHE='0', MILA_COVERAGE='0', MILA_SKIP_GALLERY_TEST='1',
                       MILA_RUN_SCRIPT_TESTS='0')
            res = subprocess.run(['bash', str(scripts/'check.sh'), 'fast'], env=env, capture_output=True, text=True)
            self.assertEqual(res.returncode, 0, res.stdout + res.stderr)
            lines = trace.read_text().splitlines()
            output = Path(lines[-1].split('<')[3].rstrip('>'))
            self.assertEqual(output.name, 'gallery')
            self.assertEqual(lines, [
                'scripts/generate-overview.py --check',
                'scripts/size_gate.py --profile probe',
                'skip_skill=1:<test><-count=1><-timeout=20m><example.org/ui/tests/architecture>',
                f'skip_skill=0:<test><-overlay={output.parent}/tests.json><-timeout=20m><example.org/ui/tests/markdown><example.org/ui/tests/button>',
                f'<build><-o><{output}><./cmd/gallery>',
            ])
            trace.unlink()
            env_with_gallery = dict(env, MILA_SKIP_GALLERY_TEST='0', MILA_RUN_SCRIPT_TESTS='1')
            res_gal = subprocess.run(['bash', str(scripts/'check.sh'), 'fast'], env=env_with_gallery, capture_output=True, text=True)
            self.assertEqual(res_gal.returncode, 0, res_gal.stdout + res_gal.stderr)
            gal_lines = trace.read_text().splitlines()
            self.assertIn('scripts/generate-overview.py --check', gal_lines)
            self.assertIn('scripts/generate-gallery-examples.py --check', gal_lines)
            self.assertIn('skip_skill=0:<test><-timeout=20m><-run><^TestCatalog><./internal/gallery>', gal_lines)
            self.assertNotIn('tests/visual', '\n'.join(gal_lines))
            self.assertEqual(gal_lines.count('scripts'), 1)
            self.assertEqual(gal_lines.count('scripts/size_gate.py --profile probe'), 1)
            trace.unlink()
            for args in (['unknown'], ['unknown-affected', './tests/markdown']):
                rejected = subprocess.run(['bash', str(scripts/'check.sh'), *args], env=env,
                                          capture_output=True, text=True)
                self.assertEqual(rejected.returncode, 2)
                self.assertIn('Unsupported check mode', rejected.stderr)
                self.assertFalse(trace.exists())

    def test_check_sh_fast_does_not_fallback_to_run_sole_visual_package(self):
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
    list) printf '%s\\n' example.org/ui/tests/visual ;;
    test)
        printf 'visual_update=%s:<%s>' "${MILA_VISUAL_UPDATE-unset}" "$@" >> "$TRACE"
        printf '\\n' >> "$TRACE"
        ;;
esac
""")
                cmd.chmod(0o755)
            trace = root/'trace'
            env = dict(os.environ, TMPDIR=str(root), TRACE=str(trace),
                       PATH=str(commands)+os.pathsep+os.environ['PATH'],
                       CI='', MILA_NO_TEST_CACHE='0', MILA_COVERAGE='0',
                       MILA_VISUAL_UPDATE='1', MILA_SKIP_GALLERY_TEST='1',
                       MILA_RUN_SCRIPT_TESTS='0')
            res = subprocess.run(['bash', str(scripts/'check.sh'), 'fast'], env=env, capture_output=True, text=True)
            self.assertEqual(res.returncode, 0, res.stdout + res.stderr)
            self.assertFalse(trace.exists(), f'fast mode must not invoke go test for sole visual package: {trace.read_text() if trace.exists() else ""}')
            res_nv = subprocess.run(['bash', str(scripts/'check.sh'), 'official', '--no-visual'], env=env, capture_output=True, text=True)
            self.assertEqual(res_nv.returncode, 0, res_nv.stdout + res_nv.stderr)
            self.assertFalse(trace.exists(), f'official --no-visual must not invoke go test for sole visual package: {trace.read_text() if trace.exists() else ""}')

    def test_check_sh_official_no_visual_skips_only_visual_baselines(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            script, commands = CheckOutputTest._stage_official_toolchain(root)
            workspace = root.resolve()/'go.work'
            workspace.write_text('go 1.27.3\nuse .\n')
            trace, shared, steps = root/'trace', root/'shared', root/'steps'
            for name in ('bash', 'dirname', 'mktemp', 'rm', 'find'):
                (commands/name).symlink_to(shutil.which(name))
            (commands/'node').touch(mode=0o755)
            env = dict(os.environ, TMPDIR=str(root), TRACE=str(trace),
                       SHARED=str(shared), STEPS=str(steps), CI='true',
                       REAL_PYTHON=sys.executable,
                       PATH=str(commands))
            env.pop('GOFLAGS', None)
            res = subprocess.run(['bash', str(script), 'official', '--no-visual'], env=env,
                                 capture_output=True, text=True)
            self.assertEqual(res.returncode, 0, res.stdout + res.stderr)
            trace_lines = trace.read_text().splitlines()
            self.assertNotIn('tests/visual', trace.read_text())
            self.assertIn('<example.org/ui/tests/markdown><example.org/ui/tests/architecture><example.org/ui/cmd/mila-ui-mcp><example.org/ui/cmd/gallery>', trace_lines[0])
            self.assertIn('<-exec><' + verify.GALLERY_EXEC + '><./internal/gallery>', trace_lines[-1])
            self.assertIn('scripts/check-doc-examples.py official', shared.read_text().splitlines())
            self.assertIn('wasm-test|', steps.read_text())

            for bad_args in (['official', '--unknown'], ['fast', '--no-visual']):
                with self.subTest(bad_args=bad_args):
                    rejected = subprocess.run(['bash', str(script), *bad_args], env=env,
                                              capture_output=True, text=True)
                    self.assertEqual(rejected.returncode, 2)


class QuickRealWorkspaceTest(unittest.TestCase):
    def _stage_workspace(self, root, *, shared_vet_bug=False):
        scripts = root/'scripts'
        scripts.mkdir(parents=True)
        for name in ('check.sh', 'verify.py', 'private_tests.py', 'shard_test_exec.py'):
            shutil.copy2(SCRIPTS/name, scripts/name)
        (scripts/'build_job.py').write_text(
            "import os, sys\n"
            "args = sys.argv[1:]\n"
            "if args[:1] == ['--']:\n"
            "    args = args[1:]\n"
            "os.execvp(args[0], args)\n"
        )
        (root/'go.work').write_text('go 1.27.3\n\nuse (\n\t.\n\t./tests\n)\n')
        (root/'go.mod').write_text('module example.com/lib\n\ngo 1.27.3\n')
        (root/'internal/shared').mkdir(parents=True)
        fmt_call = 'fmt.Sprintf("%d", "wrong")' if shared_vet_bug else 'fmt.Sprintf("%s", "ok")'
        (root/'internal/shared/shared.go').write_text(
            f'package shared\n\nimport "fmt"\n\nfunc Label() string {{ return {fmt_call} }}\n'
        )
        (root/'ui/button').mkdir(parents=True)
        (root/'ui/button/doc.go').write_text(
            'package button\n\nimport "example.com/lib/internal/shared"\n\nfunc Label() string { return shared.Label() }\n'
        )
        (root/'ui/menu').mkdir(parents=True)
        (root/'ui/menu/doc.go').write_text('package menu\n\nfunc Name() string { return "menu" }\n')
        (root/'ui/dropzone').mkdir(parents=True)
        (root/'ui/dropzone/doc.go').write_text('package dropzone\n\nfunc helper() string { return "dz" }\n')
        (root/'cmd/tool').mkdir(parents=True)
        (root/'cmd/tool/main.go').write_text('package main\n\nfunc main() {}\n')
        (root/'tests').mkdir(parents=True)
        (root/'tests/go.mod').write_text(
            'module example.com/lib/tests\n\ngo 1.27.3\n\nrequire example.com/lib v0.0.0\n'
        )
        (root/'tests/button').mkdir(parents=True)
        (root/'tests/button/button_test.go').write_text(
            'package button_test\n\nimport (\n\t"testing"\n\t"example.com/lib/ui/button"\n)\n\n'
            'func TestButtonClick(t *testing.T) { _ = button.Label() }\n'
        )
        (root/'tests/menu').mkdir(parents=True)
        (root/'tests/menu/menu_test.go').write_text(
            'package menu_test\n\nimport (\n\t"testing"\n\t"example.com/lib/ui/menu"\n)\n\n'
            'func TestMenuOpen(t *testing.T) { _ = menu.Name() }\n'
        )
        (root/'tests/dropzone/testdata/private').mkdir(parents=True)
        (root/'tests/dropzone/testdata/private/priv_test.go').write_text(
            'package dropzone\n\nimport "testing"\n\n'
            'func TestPrivateInvariant(t *testing.T) { if helper() != "dz" { t.Fatal("bad") } }\n'
        )
        subprocess.run(['git', 'init', '-q'], cwd=root, check=True)
        subprocess.run(['git', 'config', 'user.name', 'Test'], cwd=root, check=True)
        subprocess.run(['git', 'config', 'user.email', 'test@example.com'], cwd=root, check=True)
        subprocess.run(['git', 'add', '-A'], cwd=root, check=True)
        subprocess.run(['git', 'commit', '-q', '-m', 'seed'], cwd=root, check=True)

    def test_quick_vets_real_shared_dependencies_and_leaves_no_main_binary(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self._stage_workspace(root, shared_vet_bug=True)
            res = subprocess.run(['bash', 'scripts/check.sh', 'quick', './tests/button'],
                                 cwd=root, capture_output=True, text=True)
            self.assertNotEqual(res.returncode, 0,
                                f'quick must catch vet error in shared dependency:\n{res.stdout}\n{res.stderr}')
            self.assertIn('format %d has arg', res.stdout + res.stderr)

        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self._stage_workspace(root, shared_vet_bug=False)
            res = subprocess.run(['bash', 'scripts/check.sh', 'quick', './cmd/tool'],
                                 cwd=root, capture_output=True, text=True)
            self.assertEqual(res.returncode, 0, res.stdout + res.stderr)
            self.assertFalse((root/'tool').exists(), 'quick must not leave a compiled main binary at repo root')

    def test_quick_package_boundary_and_private_test_parity(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self._stage_workspace(root, shared_vet_bug=False)
            cases = (
                (
                    ['quick', '-v', './tests/button', '--', 'fixture'],
                    ['./tests/button'],
                    ['=== RUN   TestButtonClick'],
                    ['=== RUN   TestMenuOpen'],
                ),
                (
                    ['quick', '-v', './tests/button', '-run', 'TestButtonClick', './tests/menu'],
                    ['./tests/button'],
                    ['=== RUN   TestButtonClick'],
                    ['=== RUN   TestMenuOpen'],
                ),
                (
                    ['quick', '-v', '-buildvcs', './tests/button', './tests/menu'],
                    ['./tests/button', './tests/menu'],
                    ['=== RUN   TestButtonClick', '=== RUN   TestMenuOpen'],
                    [],
                ),
                (
                    ['quick', '-v', './ui/dropzone'],
                    ['./ui/dropzone'],
                    ['=== RUN   TestPrivateInvariant'],
                    [],
                ),
                (
                    ['quick', '-v', 'example.com/lib/ui/dropzone'],
                    ['example.com/lib/ui/dropzone'],
                    ['=== RUN   TestPrivateInvariant'],
                    [],
                ),
            )
            for argv, expected_pkgs, must_run, must_not_run in cases:
                with self.subTest(argv=argv):
                    self.assertEqual(verify.quick_package_args(argv[1:]), expected_pkgs)
                    res = subprocess.run(['bash', 'scripts/check.sh', *argv],
                                         cwd=root, capture_output=True, text=True)
                    self.assertEqual(res.returncode, 0, res.stdout + res.stderr)
                    out = res.stdout + res.stderr
                    for needle in must_run:
                        self.assertIn(needle, out)
                    for needle in must_not_run:
                        self.assertNotIn(needle, out)
            self.assertIsNone(verify.quick_package_args(['-unknownflag', './tests/button']))
