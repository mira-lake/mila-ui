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
# Component areas with dual official/enhanced build-tagged code or tests.
ENHANCED_COMPONENT_TESTS = {
    'markdown': './tests/markdown',
    'motion': './tests/motion',
    'slider': './tests/slider',
    'tableofcontents': './tests/tableofcontents',
    'toolbar': './tests/toolbar',
    'treetable': './tests/treetable',
    'working': './tests/working',
}
ENHANCED_KERNEL_MAP = {
    'internal/uikernel/mdroundtrip/': './tests/markdown',
    'internal/uikernel/workingcore/': './tests/working',
}
ENHANCED_GLOBAL_PREFIXES = (
    'enhancements/',
    'internal/uishared/',
)
ENHANCED_GLOBAL_FILES = frozenset({'go.mod', 'go.sum'})
GALLERY_RELEVANT_PREFIXES = (
    'ui/',
    'internal/',
    'cmd/',
    'enhancements/',
)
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


def run_sdk(source, commit, records, env, *, processes, clone_from=None, check_args=None, log_name=None):
    mode = log_name or source.name
    args = list(check_args) if check_args is not None else [source.name]
    log = records/(mode+'.log')
    job_env = dict(env, MILA_BUILD_ROOT=str(source.parent/(mode+'-build')))
    with log.open('w') as stream:
        try:
            if clone_from is not None:
                checkout(clone_from, commit, source, job_env, stream, run=processes.run)
            processes.run(['bash', 'scripts/check.sh', *args], cwd=source, env=job_env,
                          stdout=stream, stderr=subprocess.STDOUT, check=True)
        except subprocess.CalledProcessError as error:
            raise RuntimeError(f'{mode} check failed for {commit[:12]}. See {log}') from error
    print(f'{mode} passed for {commit[:12]}', flush=True)


def changed_paths(common, commit, base=None):
    """Return paths changed between base and commit, or None if base is unknown."""
    def rev_exists(rev):
        if not rev or not rev.strip('0'):
            return False
        probe = subprocess.run(['git', '--git-dir', str(common), 'cat-file', '-e', rev+'^{commit}'],
                               capture_output=True, text=True)
        return probe.returncode == 0

    resolved_base = None
    if rev_exists(base):
        resolved_base = base
    else:
        mb = subprocess.run(['git', '--git-dir', str(common), 'merge-base', commit, 'refs/remotes/origin/main'],
                            capture_output=True, text=True)
        if mb.returncode == 0 and mb.stdout.strip():
            candidate = mb.stdout.strip()
            if candidate != commit:
                resolved_base = candidate
        if resolved_base is None:
            parent = subprocess.run(['git', '--git-dir', str(common), 'rev-parse', '--verify', '--quiet', commit+'~1'],
                                    capture_output=True, text=True)
            if parent.returncode == 0 and parent.stdout.strip():
                resolved_base = parent.stdout.strip()
    if not resolved_base or resolved_base == commit:
        return None
    diff = subprocess.run(['git', '--git-dir', str(common), 'diff', '--name-only', f'{resolved_base}..{commit}'],
                          capture_output=True, text=True)
    if diff.returncode != 0:
        return None
    return [line for line in diff.stdout.splitlines() if line]


def classify_fast_scope(paths):
    """Map changed repo-relative paths to (affected_enhanced_pkgs, run_gallery, run_script_tests)."""
    if paths is None:
        return sorted(ENHANCED_COMPONENT_TESTS.values()), True, True
    enhanced = set()
    run_gallery = False
    run_script_tests = False
    for raw in paths:
        path = raw.strip('/')
        if path.startswith('scripts/') or path.startswith('enhancements/'):
            run_script_tests = True
        if path in ENHANCED_GLOBAL_FILES or any(path.startswith(prefix) for prefix in GALLERY_RELEVANT_PREFIXES):
            run_gallery = True
        if path in ENHANCED_GLOBAL_FILES or any(path.startswith(prefix) for prefix in ENHANCED_GLOBAL_PREFIXES):
            enhanced.update(ENHANCED_COMPONENT_TESTS.values())
            continue
        if path == 'internal/gallery/slider_range_enhanced_test.go':
            enhanced.add(ENHANCED_COMPONENT_TESTS['slider'])
        for prefix, pkg in ENHANCED_KERNEL_MAP.items():
            if path.startswith(prefix):
                enhanced.add(pkg)
        parts = path.split('/')
        if len(parts) >= 2 and parts[0] in ('ui', 'tests'):
            pkg = ENHANCED_COMPONENT_TESTS.get(parts[1])
            if pkg:
                enhanced.add(pkg)
    return sorted(enhanced), run_gallery, run_script_tests


def expected_receipt(commit, env, cwd, *, mode='full', enhanced_pkgs=(), run_gallery=True, run_script_tests=True):
    toolchain = subprocess.check_output(['go', 'env', '-json', 'GOVERSION', 'GOOS', 'GOARCH',
                                         'GOEXPERIMENT', 'GOAMD64', 'GOARM64', 'GOTOOLCHAIN'], env=env, cwd=cwd)
    fingerprint = hashlib.sha256(Path(__file__).read_bytes() + toolchain)
    base_receipt = {
        'commit': commit,
        'environment': fingerprint.hexdigest(),
        'no_test_cache': (bool(env.get('CI')) or env.get('MILA_NO_TEST_CACHE') == '1'
                          or env.get('MILA_COVERAGE') == '1'),
        'coverage': env.get('MILA_COVERAGE') == '1',
        # TestSkillCatalogIndexUpToDate enforces drift in either strict mode.
        'strict_skill_index': bool(env.get('CI')) or env.get('MILA_STRICT_SKILL') == '1',
    }
    if mode == 'fast':
        base_receipt.update({
            'mode': 'fast',
            'enhanced_pkgs': list(enhanced_pkgs),
            'run_gallery': bool(run_gallery),
            'run_script_tests': bool(run_script_tests),
        })
        return base_receipt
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
    base_receipt['environment'] = fingerprint.hexdigest()
    base_receipt['node_version'] = version
    return base_receipt


def read_receipt(path):
    try:
        return json.loads(path.read_text())
    except (FileNotFoundError, ValueError):
        return None


def fast_receipt_covers(previous, expected):
    if not isinstance(previous, dict):
        return False
    for key in ('mode', 'commit', 'environment', 'no_test_cache', 'coverage', 'strict_skill_index'):
        if previous.get(key) != expected.get(key):
            return False
    if expected['run_gallery'] and not previous.get('run_gallery'):
        return False
    if expected['run_script_tests'] and not previous.get('run_script_tests'):
        return False
    prev_pkgs = previous.get('enhanced_pkgs')
    if not isinstance(prev_pkgs, list):
        return False
    return set(expected['enhanced_pkgs']).issubset(set(prev_pkgs))


def verify_commit(common, commit, result, env, *, full=False, base=None):
    result.mkdir(exist_ok=True)
    full_receipt = result/'passed.json'
    fast_receipt = result/'passed-fast.json'
    scratch_root = env.get('MILA_BUILD_ROOT')
    if scratch_root:
        Path(scratch_root).mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix='mila-push-', dir=scratch_root) as scratch:
        work = Path(scratch).resolve()
        # PATH entries and toolchain version managers can be checkout-relative.
        # Probe the outgoing tree, then use that same checkout on a cache miss.
        source = work/('official' if full else 'fast')
        try:
            checkout(common, commit, source, env)
            if full:
                expected = expected_receipt(commit, env, source, mode='full')
            else:
                paths = changed_paths(common, commit, base=base)
                enhanced_pkgs, run_gallery, run_script_tests = classify_fast_scope(paths)
                expected = expected_receipt(commit, env, source, mode='fast',
                                            enhanced_pkgs=enhanced_pkgs, run_gallery=run_gallery,
                                            run_script_tests=run_script_tests)
                expected_full = expected_receipt(commit, env, source, mode='full')
        except (OSError, subprocess.CalledProcessError):
            (full_receipt if full else fast_receipt).unlink(missing_ok=True)
            raise
        if full:
            if read_receipt(full_receipt) == expected:
                print(f'Reusing both full SDK checks for {commit[:12]}', flush=True)
                return
            full_receipt.unlink(missing_ok=True)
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
            if expected_receipt(commit, env, source, mode='full') != expected:
                raise RuntimeError('Verification environment changed during the SDK checks. Retry the check.')
            tmp = result/'passed.tmp'
            tmp.write_text(json.dumps(expected)+'\n')
            tmp.replace(full_receipt)
            print(f'Both SDKs passed in {time.monotonic()-start:.1f}s', flush=True)
            return

        if read_receipt(full_receipt) == expected_full:
            print(f'Reusing both full SDK checks for {commit[:12]}', flush=True)
            return
        if fast_receipt_covers(read_receipt(fast_receipt), expected):
            print(f'Reusing fast pre-push check for {commit[:12]}', flush=True)
            return
        fast_receipt.unlink(missing_ok=True)
        start = time.monotonic()
        scope_note = ('enhanced: ' + ', '.join(enhanced_pkgs)) if enhanced_pkgs else '0 enhanced packages affected'
        gallery_note = 'gallery' if run_gallery else 'gallery skipped'
        print(f'Fast pre-push check for {commit[:12]} ({gallery_note}; {scope_note}). Logs: {result}', flush=True)
        job_env = env.copy()
        job_env.pop('MILA_SKIP_SHARED_CHECKS', None)
        fast_procs = max(2, min(4, os.cpu_count() or 2))
        job_env['GOFLAGS'] = f'-p={fast_procs}'
        job_env['MILA_RUN_SCRIPT_TESTS'] = '1' if run_script_tests else '0'
        if not run_gallery:
            job_env['MILA_SKIP_GALLERY_TEST'] = '1'
        else:
            job_env.pop('MILA_SKIP_GALLERY_TEST', None)
        processes = SDKProcesses()
        try:
            run_sdk(source, commit, result, job_env, processes=processes,
                    check_args=['fast'], log_name='fast')
            if enhanced_pkgs:
                run_sdk(work/'enhanced', commit, result, job_env, processes=processes,
                        clone_from=common, check_args=['enhanced-affected', *enhanced_pkgs],
                        log_name='enhanced-affected')
        except BaseException:
            processes.stop()
            raise
        if expected_receipt(commit, env, source, mode='fast',
                            enhanced_pkgs=enhanced_pkgs, run_gallery=run_gallery,
                            run_script_tests=run_script_tests) != expected:
            raise RuntimeError('Verification environment changed during the fast check. Retry the check.')
        tmp = result/'passed-fast.tmp'
        tmp.write_text(json.dumps(expected)+'\n')
        tmp.replace(fast_receipt)
        print(f'Fast pre-push check passed in {time.monotonic()-start:.1f}s ({scope_note})', flush=True)


def verify(commits, *, full=False, bases=None):
    common = Path(git('rev-parse', '--path-format=absolute', '--git-common-dir'))
    records = common/'mila-checks'
    records.mkdir(exist_ok=True)
    env = dict(build_env(), GOWORK='off', CGO_ENABLED='0')
    env.setdefault('MILA_STRICT_SKILL', '1')
    use_full = full or env.get('MILA_FULL_VERIFY') == '1'
    # The suites own their options and their separate job scratch.
    env.pop('MILA_BUILD_JOB', None)
    env.pop('GOFLAGS', None)
    # A retry or a second worktree can reuse a successful check. Failed or
    # interrupted attempts leave no passing receipt.
    with (records/'check.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        for commit in dict.fromkeys(commits):
            verify_commit(common, commit, records/commit, env,
                          full=use_full, base=(bases or {}).get(commit))


def main(args):
    if args[:1] == ['--quick']:
        quick(args[1:])
    elif args == ['--check-head']:
        verify([git('rev-parse', '--verify', 'HEAD^{commit}')], full=False)
    elif args == ['--check-head', '--full']:
        verify([git('rev-parse', '--verify', 'HEAD^{commit}')], full=True)
    elif len(args) == 2:
        commits = []
        bases = {}
        for line in sys.stdin:
            _, oid, remote_ref, remote_oid = line.split()
            if not oid.strip('0'):
                continue
            target = None
            if remote_ref.startswith('refs/heads/'):
                target = git('rev-parse', '--verify', oid+'^{commit}')
            elif remote_ref.startswith('refs/tags/'):
                tag = subprocess.run(['git', 'rev-parse', '--verify', '--quiet', oid+'^{commit}'],
                                     capture_output=True, text=True)
                if tag.returncode == 0:
                    target = tag.stdout.strip()
            if target:
                commits.append(target)
                if remote_oid.strip('0') and target not in bases:
                    bases[target] = remote_oid
        if commits:
            verify(commits, full=False, bases=bases)
    else:
        raise ValueError('Use --quick [go test arguments], --check-head [--full], or install as a Git pre-push hook.')


if __name__ == '__main__':
    try:
        main(sys.argv[1:])
    except (OSError, RuntimeError, ValueError, subprocess.CalledProcessError) as error:
        sys.exit(str(error))
