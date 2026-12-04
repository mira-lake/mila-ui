#!/usr/bin/env python3
"""Fast local checks and revision-bound checks for Git's pre-push hook."""
from concurrent.futures import CancelledError, ThreadPoolExecutor, as_completed
import fcntl
import hashlib
import json
import os
from pathlib import Path
import signal
import subprocess
import sys
import tempfile
from threading import Lock
import time

GALLERY_EXEC = 'python3 ../../scripts/shard_test_exec.py'
SDK_STOP_TIMEOUT = 7  # Allow the build-job supervisor to clean up its own group.
QUICK_VALUE_FLAGS = {
    'buildmode', 'buildvcs', 'compiler', 'count', 'covermode', 'coverpkg', 'cpu',
    'gccgoflags', 'gcflags', 'installsuffix', 'ldflags', 'mod', 'modfile', 'o',
    'outputdir', 'overlay', 'p', 'parallel', 'pgo', 'pkgdir', 'tags', 'timeout',
    'toolexec', 'vet',
}
QUICK_BOOL_FLAGS = {
    'a', 'asan', 'cover', 'failfast', 'fullpath', 'linkshared', 'modcacherw',
    'msan', 'race', 'short', 'trimpath', 'v', 'work', 'x',
}


def git(*args, **kwargs):
    return subprocess.check_output(['git', *args], text=True, **kwargs).strip()


def build_env():
    env = os.environ.copy()
    # Git's hook environment points at the invoking checkout. Child checkouts
    # and the Git fixtures exercised by the full suites must discover their own.
    for name in git('rev-parse', '--local-env-vars').splitlines():
        env.pop(name, None)
    binary = subprocess.run(['git', 'config', '--get', 'mila.goBinary'], capture_output=True, text=True)
    configured = binary.stdout.strip()
    if binary.returncode == 0 and configured:
        env['PATH'] = str(Path(configured).parent) + os.pathsep + env.get('PATH', '')
    return env


def quick_gallery_index(args):
    """Find the sole Gallery package in a test command with shard-safe options."""
    package = None
    index = 0
    while index < len(args):
        arg = args[index]
        if arg.startswith('-'):
            name, equals, _ = arg.lstrip('-').partition('=')
            name = name.removeprefix('test.')
            if name in QUICK_VALUE_FLAGS:
                if not equals:
                    index += 1
                    if index == len(args):
                        return None
            elif name not in QUICK_BOOL_FLAGS:
                return None
        elif package is None and arg in ('./internal/gallery', 'internal/gallery'):
            package = index
        else:
            return None
        index += 1
    return package


def quick(args):
    root = Path(git('rev-parse', '--show-toplevel'))
    base = subprocess.run(['git', 'merge-base', 'HEAD', 'refs/remotes/origin/main'],
                          cwd=root, capture_output=True, text=True)
    subprocess.run(['git', 'diff', '--check', base.stdout.strip() if base.returncode == 0 else 'HEAD'],
                   cwd=root, check=True)
    gallery = quick_gallery_index(args)
    if gallery is not None and (root/'scripts/shard_test_exec.py').is_file():
        # Go treats the unprefixed spelling as a standard-library import.
        args = ['-exec', GALLERY_EXEC, *args[:gallery], './internal/gallery', *args[gallery+1:]]
    command = ['go', 'test', '-count=1', *args] if args else ['go', 'build', '-o', os.devnull, './cmd/gallery']
    env = dict(build_env(), CGO_ENABLED='0')
    if 'MILA_BUILD_ROOT' not in env:
        # The per-worktree Git directory survives branch switches and linked worktree moves.
        git_dir = Path(git('rev-parse', '--absolute-git-dir', cwd=root)).resolve()
        worktree = hashlib.sha256(os.fsencode(git_dir)).hexdigest()[:16]
        env['MILA_BUILD_ROOT'] = str(Path.home()/'.cache/mila-ui/quick-build'/worktree)
    subprocess.run([sys.executable, 'scripts/build_job.py', '--', *command], cwd=root, env=env, check=True)


def checkout(common, commit, source, env, log=None, *, run=subprocess.run):
    run(['git', 'clone', '--quiet', '--local', '--no-checkout', '--', str(common), str(source)],
        env=env, stdout=log, stderr=subprocess.STDOUT, check=True)
    run(['git', 'checkout', '--quiet', '--detach', commit], cwd=source,
        env=env, stdout=log, stderr=subprocess.STDOUT, check=True)


class SDKProcesses:
    """Track both suites through checkout and execution."""

    def __init__(self):
        self.lock = Lock()
        self.active = set()
        self.cancelled = False

    def run(self, command, *, check, **options):
        with self.lock:
            if self.cancelled:
                raise CancelledError()
            process = subprocess.Popen(command, start_new_session=True, **options)
            self.active.add(process)
        try:
            status = process.wait()
            if status and check:
                raise subprocess.CalledProcessError(status, command)
        finally:
            with self.lock:
                self.active.remove(process)

    def stop(self):
        with self.lock:
            self.cancelled = True
            groups = {process.pid for process in self.active}
            for group in groups:
                self.signal_group(group, signal.SIGTERM)
        deadline = time.monotonic() + SDK_STOP_TIMEOUT
        # A group may still contain children after its leader has exited.
        while groups:
            groups = {group for group in groups if self.signal_group(group, 0)}
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                for group in groups:
                    self.signal_group(group, signal.SIGKILL)
                break
            if groups:
                time.sleep(min(0.05, remaining))

    @staticmethod
    def signal_group(group, sig):
        try:
            os.killpg(group, sig)
        except ProcessLookupError:
            return False
        return True


def run_sdk(source, commit, records, env, *, processes, clone_from=None):
    mode = source.name
    log = records/(mode+'.log')
    job_env = dict(env, MILA_BUILD_ROOT=str(source.parent/(mode+'-build')))
    with log.open('w') as stream:
        try:
            if clone_from is not None:
                checkout(clone_from, commit, source, job_env, stream, run=processes.run)
            processes.run(['bash', 'scripts/check.sh', mode], cwd=source, env=job_env,
                          stdout=stream, stderr=subprocess.STDOUT, check=True)
        except subprocess.CalledProcessError as error:
            raise RuntimeError(f'{mode} check failed for {commit[:12]}. See {log}') from error
    print(f'{mode} passed for {commit[:12]}', flush=True)


def expected_receipt(commit, env, cwd):
    toolchain = subprocess.check_output(['go', 'env', '-json', 'GOVERSION', 'GOOS', 'GOARCH',
                                         'GOEXPERIMENT', 'GOAMD64', 'GOARM64', 'GOTOOLCHAIN'], env=env, cwd=cwd)
    fingerprint = hashlib.sha256(Path(__file__).read_bytes() + toolchain)
    # Use check.sh's lookup. A broken installation must not match a missing one.
    node = subprocess.check_output(['bash', '-c', 'command -v node || :'], cwd=cwd, env=env, text=True).rstrip('\n')
    version = None
    if node:
        version = subprocess.check_output(['node', '--version'], cwd=cwd, env=env, text=True).strip()
        path = (cwd/node).resolve()
        # Git fixes in-tree tools at this commit. External launchers can be
        # replaced, or disable Wasm via NODE_OPTIONS, without changing version.
        try:
            launcher = str(path.relative_to(cwd))
        except ValueError:
            info = path.stat()
            launcher = (info.st_dev, info.st_ino, info.st_ctime_ns)
        fingerprint.update(json.dumps([launcher, env.get('NODE_OPTIONS', '')]).encode())
    return {
        'commit': commit,
        'environment': fingerprint.hexdigest(),
        'node_version': version,
        'no_test_cache': (bool(env.get('CI')) or env.get('MILA_NO_TEST_CACHE') == '1'
                          or env.get('MILA_COVERAGE') == '1'),
        'coverage': env.get('MILA_COVERAGE') == '1',
        # TestSkillCatalogIndexUpToDate enforces drift in either strict mode.
        'strict_skill_index': bool(env.get('CI')) or env.get('MILA_STRICT_SKILL') == '1',
    }


def verify_commit(common, commit, result, env):
    result.mkdir(exist_ok=True)
    receipt = result/'passed.json'
    scratch_root = env.get('MILA_BUILD_ROOT')
    if scratch_root:
        Path(scratch_root).mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix='mila-push-', dir=scratch_root) as scratch:
        work = Path(scratch).resolve()
        # PATH entries and toolchain version managers can be checkout-relative.
        # Probe the outgoing tree, then use that same checkout on a cache miss.
        source = work/'official'
        try:
            checkout(common, commit, source, env)
            expected = expected_receipt(commit, env, source)
        except (OSError, subprocess.CalledProcessError):
            receipt.unlink(missing_ok=True)
            raise
        try:
            previous = json.loads(receipt.read_text())
        except (FileNotFoundError, ValueError):
            previous = None
        if previous == expected:
            print(f'Reusing both full SDK checks for {commit[:12]}', flush=True)
            return
        # These logs are about to be replaced by the new attempt.
        receipt.unlink(missing_ok=True)
        start = time.monotonic()
        print(f'Checking {commit[:12]} with both SDKs. Logs: {result}', flush=True)
        job_env = env.copy()
        job_env.pop('MILA_SKIP_SHARED_CHECKS', None)
        job_env.setdefault('MILA_GALLERY_SHARDS', str(max(1, (os.cpu_count() or 2) // 2)))
        processes = SDKProcesses()
        with ThreadPoolExecutor(2) as pool:
            official = pool.submit(run_sdk, source, commit, result, job_env, processes=processes)
            enhanced = pool.submit(run_sdk, work/'enhanced', commit, result,
                                   dict(job_env, MILA_SKIP_SHARED_CHECKS='1'),
                                   processes=processes, clone_from=common)
            try:
                for future in as_completed((official, enhanced)):
                    future.result()
            except BaseException:
                processes.stop()
                official.cancel()
                enhanced.cancel()
                raise
        if expected_receipt(commit, env, source) != expected:
            raise RuntimeError('Verification environment changed during the SDK checks. Retry the check.')
    tmp = result/'passed.tmp'
    tmp.write_text(json.dumps(expected)+'\n')
    tmp.replace(receipt)
    print(f'Both SDKs passed in {time.monotonic()-start:.1f}s', flush=True)


def verify(commits):
    common = Path(git('rev-parse', '--path-format=absolute', '--git-common-dir'))
    records = common/'mila-checks'
    records.mkdir(exist_ok=True)
    env = dict(build_env(), GOWORK='off', CGO_ENABLED='0')
    env.setdefault('MILA_STRICT_SKILL', '1')
    # The full suites own their options and their separate job scratch.
    env.pop('MILA_BUILD_JOB', None)
    env.pop('GOFLAGS', None)
    # A retry or a second worktree can reuse a successful pair. Failed or
    # interrupted attempts leave no passing receipt.
    with (records/'check.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        for commit in dict.fromkeys(commits):
            verify_commit(common, commit, records/commit, env)


def main(args):
    if args[:1] == ['--quick']:
        quick(args[1:])
    elif args == ['--check-head']:
        verify([git('rev-parse', '--verify', 'HEAD^{commit}')])
    elif len(args) == 2:
        commits = []
        for line in sys.stdin:
            _, oid, remote_ref, _ = line.split()
            if not oid.strip('0'):
                continue
            if remote_ref.startswith('refs/heads/'):
                commits.append(git('rev-parse', '--verify', oid+'^{commit}'))
            elif remote_ref.startswith('refs/tags/'):
                tag = subprocess.run(['git', 'rev-parse', '--verify', '--quiet', oid+'^{commit}'],
                                     capture_output=True, text=True)
                if tag.returncode == 0:
                    commits.append(tag.stdout.strip())
        if commits:
            verify(commits)
    else:
        raise ValueError('Use --quick [go test arguments], --check-head, or install as a Git pre-push hook.')


if __name__ == '__main__':
    try:
        main(sys.argv[1:])
    except (OSError, RuntimeError, ValueError, subprocess.CalledProcessError) as error:
        sys.exit(str(error))
