#!/usr/bin/env python3
"""Run an unfiltered Go test binary in independent batches."""
from concurrent.futures import ThreadPoolExecutor, as_completed
import os
import re
import signal
import subprocess
import sys
from threading import Event, Lock
import time

sys.dont_write_bytecode = True

PASSTHROUGH_FLAGS = {
    'test.run', 'test.skip', 'test.bench', 'test.fuzz', 'test.list', 'test.shuffle',
    'test.coverprofile', 'test.cpuprofile', 'test.memprofile', 'test.blockprofile',
    'test.mutexprofile', 'test.trace',
}
BOOL_VALUES = {'1', 't', 'T', 'true', 'TRUE', 'True', '0', 'f', 'F', 'false', 'FALSE', 'False'}
TRUE_VALUES = {'1', 't', 'T', 'true', 'TRUE', 'True'}
RESULT = re.compile(r'^--- (?:PASS|SKIP): ([^\s/]+) \(', re.MULTILINE)
PATTERN_LIMIT = 32 * 1024
PATTERN_OVERHEAD = len('-test.run=^(?:)$')


def shard_count():
    value = os.environ.get('MILA_GALLERY_SHARDS')
    if not value:
        return os.cpu_count() or 1
    if not re.fullmatch(r'0*[1-9][0-9]*', value):
        raise ValueError('MILA_GALLERY_SHARDS must be a positive integer')
    return int(value)


def flag_parts(arg):
    name, equals, value = arg.partition('=')
    return name.lstrip('-') if name.startswith('-') else '', equals, value


def requires_passthrough(args):
    if '--' in args:
        return True
    for arg, following in zip(args, [*args[1:], None]):
        name, equals, value = flag_parts(arg)
        if not equals:
            value = following or ''
        # Go's bare boolean flag leaves a following positional token in place.
        # Go stops parsing there, so appended shard flags would be ignored.
        verbose_positional = name == 'test.v' and not equals and following is not None and (
            following == '-' or not following.startswith('-'))
        if (name in PASSTHROUGH_FLAGS
                or verbose_positional
                or (name == 'test.v' and value == 'test2json')
                or (name == 'test.count' and re.fullmatch(r'[+-]?0+(?:[xXbBoO]0+)?', value))):
            return True
    return False


def batch_flags(args):
    """Force verbose output for accounting and retain the caller's output preference."""
    flags = []
    verbose = failfast = False
    for arg in args:
        name, equals, value = flag_parts(arg)
        if name == 'test.v':
            if not equals:
                value = 'true'
            verbose = value in TRUE_VALUES
            if value not in BOOL_VALUES:
                raise ValueError(f'invalid -test.v value: {value!r}')
            continue
        if name == 'test.failfast':
            failfast = not equals or value in TRUE_VALUES
        flags.append(arg)
    return [*flags, '-test.v=true'], verbose, failfast


def discover(binary):
    listing = subprocess.run([binary, '-test.list', '.*'], check=True, stdout=subprocess.PIPE, text=True)
    tests = [name for line in listing.stdout.splitlines()
             if (name := line.strip()).startswith(('Test', 'Example', 'Fuzz'))]
    if len(tests) != len(set(tests)):
        raise ValueError('Go test listing contains duplicate test names')
    return tests


def make_batches(tests, shards):
    count = min(len(tests), max(shards * 8, 24))
    groups = [[] for _ in range(count)]
    for index, name in enumerate(sorted(tests)):
        groups[index % count].append(name)
    batches = []
    for group in groups:
        batch = []
        size = PATTERN_OVERHEAD
        for name in group:
            length = len(re.escape(name).encode())
            if PATTERN_OVERHEAD + length >= PATTERN_LIMIT:
                raise ValueError(f'test name exceeds the shard pattern limit: {name}')
            if size + 1 + length >= PATTERN_LIMIT and batch:
                batches.append(batch)
                batch, size = [], PATTERN_OVERHEAD
            size += bool(batch) + length
            batch.append(name)
        batches.append(batch)
    assert sum(map(len, batches)) == len(tests)
    assert {name for batch in batches for name in batch} == set(tests)
    return batches


class BatchRunner:
    def __init__(self, command, failfast):
        self.command = command
        self.failfast = failfast
        self.lock = Lock()
        self.interrupted = Event()
        self.failed = Event()
        self.children = set()

    def stop(self):
        with self.lock:
            self.interrupted.set()
            self.failed.set()
            children = set(self.children)
            for child in children:
                child.terminate()
        deadline = time.monotonic() + 1
        # Each worker owns communicate() and the associated wait.
        while children:
            children = {child for child in children if child.poll() is None}
            remaining = deadline - time.monotonic()
            if not children or remaining <= 0:
                break
            time.sleep(min(0.01, remaining))
        for child in children:
            child.kill()

    def run(self, batch):
        pattern = '^(?:' + '|'.join(map(re.escape, batch)) + ')$'
        # Checking cancellation and registering the child share a lock with
        # failure handling so a queued batch cannot start after cancellation.
        with self.lock:
            if self.failed.is_set() or self.interrupted.is_set():
                return None
            child = subprocess.Popen([*self.command, '-test.run=' + pattern],
                                     stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                                     text=True, errors='replace')
            self.children.add(child)
        output, _ = child.communicate()
        missing = set(batch).difference(RESULT.findall(output))
        with self.lock:
            self.children.remove(child)
            if ((child.returncode or missing) and not self.interrupted.is_set()
                    and not (self.failfast and self.failed.is_set())):
                self.failed.set()
                if self.failfast:
                    for active in self.children:
                        active.kill()
                if output:
                    print(output, end='' if output.endswith('\n') else '\n', flush=True)
                if child.returncode:
                    print(f'Gallery test batch exited with status {child.returncode}', file=sys.stderr)
                if missing:
                    print('Missing test results: ' + ', '.join(sorted(missing)), file=sys.stderr)
        return output


def run_sharded(binary, args, tests, shards):
    batches = make_batches(tests, shards)
    flags, verbose, failfast = batch_flags(args)
    runner = BatchRunner([binary, *flags], failfast)
    outputs = [''] * len(batches)
    with ThreadPoolExecutor(max_workers=min(shards, len(batches))) as pool:
        try:
            pending = {pool.submit(runner.run, batch): index for index, batch in enumerate(batches)}
            for future in as_completed(pending):
                output = future.result()
                if verbose:
                    outputs[pending[future]] = output
        except BaseException:
            runner.stop()
            raise
    if runner.failed.is_set():
        return 1
    if verbose:
        sys.stdout.writelines(outputs)
    else:
        print('PASS')
    return 0


def main(argv):
    if not argv:
        raise ValueError('expected a Go test binary followed by test flags')
    binary, *args = argv
    shards = shard_count()
    if shards <= 1 or requires_passthrough(args):
        return subprocess.call([binary, *args])
    tests = discover(binary)
    if len(tests) <= 1:
        return subprocess.call([binary, *args])
    return run_sharded(binary, args, tests, shards)


def interrupt(signum, _frame):
    # Let outstanding subprocesses be reaped even if another signal arrives.
    signal.signal(signal.SIGINT, signal.SIG_IGN)
    signal.signal(signal.SIGTERM, signal.SIG_IGN)
    raise SystemExit(128 + signum)


if __name__ == '__main__':
    signal.signal(signal.SIGINT, interrupt)
    signal.signal(signal.SIGTERM, interrupt)
    try:
        sys.exit(main(sys.argv[1:]))
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        sys.exit(f'Gallery test runner: {error}')
