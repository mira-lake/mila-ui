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

import shard_test_exec as shard


FAKE_BINARY = r"""
import json
import os
from pathlib import Path
import re
import sys
import time

args = sys.argv[1:]
names = json.loads(os.environ['TEST_NAMES'])
if args == ['-test.list', '.*']:
    print('\n'.join(['', *reversed(names), 'BenchmarkExample', 'fixture banner']))
    sys.exit(0)
pattern = next((arg.split('=', 1)[1] for arg in args if arg.startswith('-test.run=^(?:')), None)
if pattern is None:
    print(json.dumps(args))
    sys.exit(0)
batch = [name for name in sorted(names) if re.fullmatch(pattern, name)]
first = batch[0]
Path(first).touch()

def wait_for_second():
    deadline = time.monotonic() + 5
    while not Path('Test001').exists():
        if time.monotonic() >= deadline:
            sys.exit('second batch never started')
        time.sleep(.01)

mode = os.environ.get('BATCH_MODE')
if mode in {'fail', 'fail-both', 'interrupt', 'parallel'} and first == 'Test000':
    wait_for_second()
    if mode == 'fail':
        sys.exit('fixture batch failure')
if mode == 'fail-both':
    sys.exit(f'fixture batch failure in {first}')
if mode in {'fail', 'interrupt'}:
    time.sleep(30)
    sys.exit('batch was never cancelled')

print(json.dumps(args))
for name in batch:
    if mode == 'omit' and name == 'Test000':
        continue
    print(f'    --- PASS: {name}/child (0.00s)')
    result = 'SKIP' if name.startswith('Fuzz') else 'PASS'
    print(f'--- {result}: {name} (0.00s)')
"""


class ShardTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.binary = self.root/'fixture'
        self.binary.write_text('#!/usr/bin/env python3\n' + FAKE_BINARY)
        self.binary.chmod(0o755)
        self.names = [f'Test{i:03d}' for i in range(26)]

    def command(self, *args):
        return [sys.executable, shard.__file__, str(self.binary), *args]

    def env(self, **overrides):
        env = dict(os.environ, MILA_GALLERY_SHARDS='2', TEST_NAMES=json.dumps(self.names))
        env.pop('BATCH_MODE', None)
        return dict(env, **overrides)

    def run_fixture(self, *args, **env):
        return subprocess.run(self.command(*args), cwd=self.root, env=self.env(**env),
                              text=True, capture_output=True, timeout=10)

    def test_passthrough_flags(self):
        values = {
            'run': '^Test000$', 'skip': '^Test001$', 'bench': '.', 'fuzz': '.',
            'list': '.', 'shuffle': 'on', 'coverprofile': 'output', 'cpuprofile': 'output',
            'memprofile': 'output', 'blockprofile': 'output', 'mutexprofile': 'output',
            'trace': 'output', 'v': 'test2json', 'count': '0',
        }
        for flag, value in values.items():
            name = '-test.' + flag
            for args in ([name, value], [name+'='+value]):
                with self.subTest(args=args):
                    self.assertTrue(shard.requires_passthrough(args))
        result = self.run_fixture('-test.run', '^Test000$', '-test.timeout=3s')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(json.loads(result.stdout), ['-test.run', '^Test000$', '-test.timeout=3s'])
        result = self.run_fixture('-test.v', MILA_GALLERY_SHARDS='1')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(json.loads(result.stdout), ['-test.v'])

    def test_empty_or_invalid_shard_count(self):
        with patch.dict(os.environ, MILA_GALLERY_SHARDS=''), patch.object(shard.os, 'cpu_count', return_value=6):
            self.assertEqual(shard.shard_count(), 6)
        for value in ('0', '-1', 'abc', ' 2', '+2'):
            with self.subTest(value=value):
                result = self.run_fixture(MILA_GALLERY_SHARDS=value)
                self.assertNotEqual(result.returncode, 0)
                self.assertIn('MILA_GALLERY_SHARDS must be a positive integer', result.stderr)

    def test_double_dash_passes_through(self):
        args = ['-test.v', '--', 'positional']
        result = self.run_fixture(*args)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(json.loads(result.stdout), args)

    def test_verbose_flag_leaves_following_positional_token(self):
        args = ['-test.v', 'false']
        flags, verbose, failfast = shard.batch_flags(args)
        self.assertEqual(flags, ['false', '-test.v=true'])
        self.assertTrue(verbose)
        self.assertFalse(failfast)
        result = self.run_fixture(*args)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(json.loads(result.stdout), args)

    def test_duplicate_discovery_fails_and_single_test_passes_through(self):
        self.names = ['TestOne', 'TestOne']
        result = self.run_fixture()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('duplicate test names', result.stderr)
        self.names.pop()
        result = self.run_fixture('-test.timeout=3s')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(json.loads(result.stdout), ['-test.timeout=3s'])

    def test_disjoint_batches_and_ordered_verbose_output(self):
        self.names += ['ExampleWidget', 'FuzzWidget', 'TestÜnicode']
        flags = ['-test.timeout=3s', '-test.gocoverdir=coverage', '-test.paniconexit0',
                 '-test.count=2', '-test.short']
        result = self.run_fixture(*flags, '-test.v=false', '-test.v', BATCH_MODE='parallel')
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertCountEqual(shard.RESULT.findall(result.stdout), self.names)
        expected = sorted(self.names)
        self.assertEqual(shard.RESULT.findall(result.stdout),
                         [name for i in range(4) for name in expected[i::4]])
        commands = [json.loads(line) for line in result.stdout.splitlines() if line.startswith('[')]
        self.assertEqual(len(commands), 4)
        for command in commands:
            self.assertEqual(command[:-1], [*flags, '-test.v=true'])
            self.assertTrue(command[-1].startswith('-test.run=^(?:'))

    def test_batch_count_scales_as_twice_shards_bounded_by_tests(self):
        names = [f'Test{i:03d}' for i in range(26)]
        self.assertEqual(len(shard.make_batches(names, 1)), 2)
        self.assertEqual(len(shard.make_batches(names, 2)), 4)
        self.assertEqual(len(shard.make_batches(names, 4)), 8)
        self.assertEqual(len(shard.make_batches(names, 8)), 16)
        self.assertEqual(len(shard.make_batches(names[:3], 4)), 3)

    def test_patterns_split_before_the_argument_limit(self):
        self.names = [f'Test{i:03d}' + '漢'*4000 for i in range(72)]
        batches = shard.make_batches(self.names, 2)
        self.assertGreater(len(batches), 4)
        self.assertCountEqual([name for batch in batches for name in batch], self.names)
        for batch in batches:
            pattern = '-test.run=^(?:' + '|'.join(map(shard.re.escape, batch)) + ')$'
            self.assertLess(len(pattern.encode()), 32*1024)

    def test_quiet_success(self):
        result = self.run_fixture('-test.v=false')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, 'PASS\n')

    def test_missing_top_level_result_fails_even_after_zero_exit(self):
        result = self.run_fixture(BATCH_MODE='omit')
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('Missing test results: Test000', result.stderr)
        self.assertIn('--- PASS: Test024 (0.00s)', result.stdout)

    def test_failure_stops_queued_batches_and_failfast_terminates_active_batch(self):
        result = self.run_fixture('-test.failfast', BATCH_MODE='fail')
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('fixture batch failure', result.stdout)
        self.assertIn('exited with status 1', result.stderr)
        self.assertEqual(result.stderr.count('exited with status'), 1)
        self.assertCountEqual([p.name for p in self.root.glob('Test*')], ['Test000', 'Test001'])

    def test_reports_both_active_failures_without_failfast(self):
        result = self.run_fixture(BATCH_MODE='fail-both')
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('fixture batch failure in Test000', result.stdout)
        self.assertIn('fixture batch failure in Test001', result.stdout)
        self.assertEqual(result.stderr.count('exited with status 1'), 2)
        self.assertCountEqual([p.name for p in self.root.glob('Test*')], ['Test000', 'Test001'])

    def test_signals_terminate_and_reap_active_children(self):
        for sig in (signal.SIGINT, signal.SIGTERM):
            with self.subTest(signal=sig):
                for marker in self.root.glob('Test*'):
                    marker.unlink()
                with subprocess.Popen(self.command(), cwd=self.root, env=self.env(BATCH_MODE='interrupt'),
                                      start_new_session=True, stdout=subprocess.PIPE, stderr=subprocess.PIPE) as runner:
                    try:
                        deadline = time.monotonic() + 5
                        while len(list(self.root.glob('Test*'))) < 2 and time.monotonic() < deadline:
                            time.sleep(.01)
                        self.assertEqual(len(list(self.root.glob('Test*'))), 2)
                        runner.send_signal(sig)
                        runner.communicate(timeout=5)
                        self.assertEqual(runner.returncode, 128 + sig)
                        with self.assertRaises(ProcessLookupError):
                            os.killpg(runner.pid, 0)
                    finally:
                        if runner.poll() is None:
                            os.killpg(runner.pid, signal.SIGKILL)
