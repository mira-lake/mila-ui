#!/usr/bin/env python3
"""Fast local checks and revision-bound checks for Git's pre-push hook."""
import fcntl
import hashlib
import json
import os
from pathlib import Path
import signal
import subprocess
import sys
import tempfile
import time

GALLERY_EXEC = 'python3 ../../scripts/shard_test_exec.py'
SDK_STOP_TIMEOUT = 7  # Allow the build-job supervisor to clean up its own group.
RECEIPT_SCHEMA = 2
GALLERY_RELEVANT_PREFIXES = ('ui/', 'x/', 'internal/', 'cmd/', 'examples/')
GALLERY_RELEVANT_FILES = frozenset({
    'go.mod',
    'go.sum',
    'go.work',
    'go.work.sum',
    'tests/go.mod',
    'tests/go.sum',
    'scripts/generate-gallery-examples.py',
    'scripts/check.sh',
    'scripts/shard_test_exec.py',
})
QUICK_VALUE_FLAGS = {
    'buildmode', 'compiler', 'count', 'covermode', 'coverpkg', 'cpu',
    'gccgoflags', 'gcflags', 'installsuffix', 'ldflags', 'mod', 'modfile', 'o',
    'outputdir', 'overlay', 'p', 'parallel', 'pgo', 'pkgdir', 'tags', 'timeout',
    'toolexec', 'vet',
}
QUICK_BOOL_FLAGS = {
    'a', 'asan', 'buildvcs', 'cover', 'failfast', 'fullpath', 'linkshared',
    'modcacherw', 'msan', 'race', 'short', 'trimpath', 'v', 'work', 'x',
}
GO_TEST_VALUE_FLAGS = QUICK_VALUE_FLAGS | {
    'asmflags', 'bench', 'benchtime', 'blockprofile', 'blockprofilerate',
    'coverprofile', 'cpuprofile', 'exec', 'fuzz', 'fuzzcachedir',
    'fuzzminimizetime', 'fuzztime', 'list', 'memprofile', 'memprofilerate',
    'mutexprofile', 'mutexprofilefraction', 'run', 'shuffle', 'skip', 'trace',
}
GO_TEST_BOOL_FLAGS = QUICK_BOOL_FLAGS | {'benchmem', 'c', 'i', 'json', 'n', 'paniconexit0'}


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


def quick_package_args(args):
    """Extract the contiguous package list before trailing flags, or None if unsure."""
    packages = []
    index = 0
    while index < len(args):
        arg = args[index]
        if arg in ('--', '-args', '--args'):
            break
        if arg.startswith('-'):
            if packages:
                break
            name, equals, _ = arg.lstrip('-').partition('=')
            name = name.removeprefix('test.')
            if equals or name in GO_TEST_BOOL_FLAGS:
                index += 1
            elif name in GO_TEST_VALUE_FLAGS:
                index += 2
            else:
                return None
            continue
        packages.append(arg)
        index += 1
    return packages


def _has_overlay_flag(args):
    for arg in args:
        if arg in ('--', '-args', '--args') or not arg.startswith('-'):
            break
        if arg.lstrip('-').partition('=')[0] == 'overlay':
            return True
    return False


def quick_root_targets(root, packages, env=None):
    """Resolve root-module dependencies for packages via workspace go list."""
    if not packages:
        return ['./...']
    fmt = '{{if and .Module (not .ForTest)}}{{.Module.Dir}}\t{{.ImportPath}}{{end}}'
    out = subprocess.check_output(
        ['go', 'list', '-deps', '-test', '-f', fmt, *packages],
        cwd=root, env=env, text=True,
    )
    resolved_root = root.resolve()
    targets = []
    for line in out.splitlines():
        if not line:
            continue
        mod_dir, import_path = line.split('\t', 1)
        if Path(mod_dir).resolve() == resolved_root and not import_path.endswith('.test'):
            targets.append(import_path)
    return list(dict.fromkeys(targets))


def run_quick_isolated(args):
    sep = args.index('--')
    packages, command = args[:sep], args[sep + 1:]
    root = Path.cwd().resolve()
    targets = quick_root_targets(root, packages)
    if targets:
        isolated_env = dict(os.environ, GOWORK='off')
        subprocess.run(['go', 'build', '-o', os.devnull, *targets], cwd=root, env=isolated_env, check=True)
        subprocess.run(['go', 'vet', *targets], cwd=root, env=isolated_env, check=True)
    if command[:2] == ['go', 'build']:
        subprocess.run(['go', 'test', '-count=1', '-run', '^TestGallerySnapshot$', './cmd/mila-ui-mcp'],
                       cwd=root, check=True)
    os.execvp(command[0], command)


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
    if not args:
        command = ['go', 'build', './cmd/gallery', './examples/...']
    elif _has_overlay_flag(args):
        # A caller-supplied overlay describes its own set of sources.
        command = ['go', 'test', '-count=1', *args]
    else:
        command = [sys.executable, 'scripts/private_tests.py', '-count=1', *args]
    env = dict(build_env(), CGO_ENABLED='0')
    if (root/'go.work').is_file():
        # Check the affected root-module packages in isolation before running checkout-only packages.
        env['GOWORK'] = str(root/'go.work')
        packages = quick_package_args(args) if args else None
        isolated = [sys.executable, 'scripts/verify.py', '--quick-isolated', *(packages or ())]
        command = [*isolated, '--', *command]
    if 'MILA_BUILD_ROOT' not in env:
        # The per-worktree Git directory survives branch switches and linked worktree moves.
        git_dir = Path(git('rev-parse', '--absolute-git-dir', cwd=root)).resolve()
        worktree = hashlib.sha256(os.fsencode(git_dir)).hexdigest()[:16]
        env['MILA_BUILD_ROOT'] = str(Path.home()/'.cache/mila-ui/quick-build'/worktree)
    # Let the build supervisor receive cancellation directly and keep the
    # process group intact when joining an existing job.
    os.chdir(root)
    os.execve(sys.executable, [sys.executable, 'scripts/build_job.py', '--', *command], env)


def stop_group(process):
    # The supervisor may still be cleaning up a compiler group. Reap our
    # child as well as signalling any children left after its leader exits.
    deadline = time.monotonic() + SDK_STOP_TIMEOUT
    try:
        os.killpg(process.pid, signal.SIGTERM)
        while time.monotonic() < deadline:
            process.poll()
            os.killpg(process.pid, 0)
            time.sleep(0.05)
        os.killpg(process.pid, signal.SIGKILL)
    except ProcessLookupError:
        pass
    process.wait()


def run_checked(command, **options):
    process = subprocess.Popen(command, start_new_session=True, **options)
    try:
        status = process.wait()
        if status:
            raise subprocess.CalledProcessError(status, command)
    except BaseException:
        stop_group(process)
        raise


def checkout(common, commit, source, env):
    run_checked(['git', 'clone', '--quiet', '--local', '--no-checkout', '--', str(common), str(source)],
                env=env)
    run_checked(['git', 'checkout', '--quiet', '--detach', commit], cwd=source, env=env)


def run_sdk(source, commit, records, env):
    mode = source.name
    log = records/(mode+'.log')
    job_env = dict(env, MILA_BUILD_ROOT=str(source.parent/(mode+'-build')))
    with log.open('w') as stream:
        try:
            run_checked(['bash', 'scripts/check.sh', mode], cwd=source, env=job_env,
                        stdout=stream, stderr=subprocess.STDOUT)
        except subprocess.CalledProcessError as error:
            raise RuntimeError(f'{mode} check failed for {commit[:12]}. See {log}') from error


def changed_paths(common, commit, base=None):
    """Return paths changed between base and commit, or None if base is unknown."""
    def rev_exists(rev):
        if not rev or not rev.strip('0'):
            return False
        probe = subprocess.run(['git', '--git-dir', str(common), 'cat-file', '-e', rev+'^{commit}'],
                               capture_output=True, text=True)
        return probe.returncode == 0

    resolved_base = None
    if base and base.strip('0'):
        if not rev_exists(base):
            return None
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
    diff = subprocess.run(['git', '--git-dir', str(common), 'diff', '--name-only', '--no-renames', '-z',
                           f'{resolved_base}..{commit}'],
                          capture_output=True, text=True)
    if diff.returncode != 0:
        return None
    return [path for path in diff.stdout.split('\0') if path]


def changed_paths_for_bases(common, commit, bases):
    """Return the union of changed paths across all bases, or None if any base is unknown."""
    if not bases:
        return changed_paths(common, commit, base=None)
    merged = []
    seen = set()
    for base in dict.fromkeys(bases):
        paths = changed_paths(common, commit, base=base)
        if paths is None:
            return None
        for path in paths:
            if path not in seen:
                seen.add(path)
                merged.append(path)
    return merged


def classify_fast_scope(paths):
    """Return whether the fast check needs Gallery and Python tests."""
    if paths is None:
        return True, True
    gallery = any(path in GALLERY_RELEVANT_FILES or path.startswith(GALLERY_RELEVANT_PREFIXES)
                  for path in paths)
    scripts = any(path.startswith('scripts/') for path in paths)
    return gallery, scripts


def expected_receipt(commit, env, cwd, *, mode, run_gallery=True, run_script_tests=True):
    toolchain = subprocess.check_output(['go', 'env', '-json', 'GOVERSION', 'GOOS', 'GOARCH',
                                         'GOEXPERIMENT', 'GOAMD64', 'GOARM64', 'GOTOOLCHAIN'], env=env, cwd=cwd)
    fingerprint = hashlib.sha256(Path(__file__).read_bytes() + toolchain)
    base_receipt = {
        'schema': RECEIPT_SCHEMA,
        'mode': mode,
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
        receipt = json.loads(path.read_text())
    except (FileNotFoundError, ValueError):
        return None
    if isinstance(receipt, dict) and receipt.get('schema') == RECEIPT_SCHEMA:
        return receipt
    return None


def fast_receipt_covers(previous, expected):
    if not isinstance(previous, dict) or previous.keys() != expected.keys():
        return False
    for key, value in expected.items():
        if key in ('run_gallery', 'run_script_tests') and previous[key] is True:
            continue
        if previous[key] != value:
            return False
    return True


def verify_commit(common, commit, result, env, *, full=False, base=None, bases=None):
    result.mkdir(exist_ok=True)
    mode = 'full' if full else 'fast'
    full_receipt = result/'passed.json'
    receipt = full_receipt if full else result/'passed-fast.json'
    scratch_root = env.get('MILA_BUILD_ROOT')
    if scratch_root:
        Path(scratch_root).mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix='mila-push-', dir=scratch_root) as scratch:
        # Probe checkout-relative tools in the same tree used on a cache miss.
        source = Path(scratch).resolve()/('official' if full else 'fast')
        job_env = env.copy()
        try:
            checkout(common, commit, source, env)
            if full:
                job_env.pop('MILA_RUN_SCRIPT_TESTS', None)
                job_env.pop('MILA_SKIP_GALLERY_TEST', None)
                default_shards = max(1, (os.cpu_count() or 2) // 2)
                procs_cap = job_env.get('MILA_BUILD_PROCS', '').strip()
                if procs_cap.isascii() and procs_cap.isdigit() and int(procs_cap) > 0:
                    default_shards = min(default_shards, int(procs_cap))
                job_env.setdefault('MILA_GALLERY_SHARDS', str(default_shards))
                scope = {}
            else:
                prior_full = read_receipt(full_receipt)
                if prior_full and prior_full == expected_receipt(commit, env, source, mode='full'):
                    print(f'Reusing full check for {commit[:12]}', flush=True)
                    return
                if bases is not None:
                    paths = changed_paths_for_bases(common, commit, bases)
                else:
                    paths = changed_paths(common, commit, base=base)
                gallery, scripts = classify_fast_scope(paths)
                scope = dict(run_gallery=gallery, run_script_tests=scripts)
                job_env['MILA_RUN_SCRIPT_TESTS'] = '1' if scripts else '0'
                job_env['MILA_SKIP_GALLERY_TEST'] = '0' if gallery else '1'
            expected = expected_receipt(commit, job_env, source, mode=mode, **scope)
        except (OSError, subprocess.CalledProcessError):
            receipt.unlink(missing_ok=True)
            raise
        previous = read_receipt(receipt)
        if previous == expected or (not full and fast_receipt_covers(previous, expected)):
            print(f'Reusing {mode} check for {commit[:12]}', flush=True)
            return
        receipt.unlink(missing_ok=True)
        start = time.monotonic()
        print(f'Running {mode} check for {commit[:12]}. Logs: {result}', flush=True)
        run_sdk(source, commit, result, job_env)
        if expected_receipt(commit, job_env, source, mode=mode, **scope) != expected:
            raise RuntimeError(f'Verification environment changed during the {mode} check. Retry the check.')
        tmp = receipt.with_suffix('.tmp')
        tmp.write_text(json.dumps(expected)+'\n')
        tmp.replace(receipt)
        print(f'{mode} check passed in {time.monotonic()-start:.1f}s', flush=True)


def verify(commits, *, full=False, bases=None):
    common = Path(git('rev-parse', '--path-format=absolute', '--git-common-dir'))
    records = common/'mila-checks'
    records.mkdir(exist_ok=True)
    env = dict(build_env(), GOWORK='off', CGO_ENABLED='0')
    env.setdefault('MILA_STRICT_SKILL', '1')
    use_full = full or env.get('MILA_FULL_VERIFY') == '1'
    # The check owns its options and isolated job scratch.
    env.pop('MILA_BUILD_JOB', None)
    env.pop('GOFLAGS', None)
    # A retry or a second worktree can reuse a successful check. Failed or
    # interrupted attempts leave no passing receipt.
    with (records/'check.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        for commit in dict.fromkeys(commits):
            raw_base = (bases or {}).get(commit)
            if isinstance(raw_base, (list, tuple, set)):
                verify_commit(common, commit, records/commit, env,
                              full=use_full, bases=list(raw_base))
            else:
                verify_commit(common, commit, records/commit, env,
                              full=use_full, base=raw_base)


def main(args):
    if args[:1] == ['--quick']:
        quick(args[1:])
    elif args[:1] == ['--quick-isolated']:
        run_quick_isolated(args[1:])
    elif args == ['--check-head']:
        verify([git('rev-parse', '--verify', 'HEAD^{commit}')], full=False)
    elif args == ['--check-head', '--full']:
        verify([git('rev-parse', '--verify', 'HEAD^{commit}')], full=True)
    elif len(args) == 2 and not args[0].startswith('-'):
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
                base_oid = remote_oid if remote_oid.strip('0') else None
                bases.setdefault(target, []).append(base_oid)
        if commits:
            verify(commits, full=False, bases=bases)
    else:
        raise ValueError('Use --quick [go test arguments], --check-head [--full], or install as a Git pre-push hook.')


if __name__ == '__main__':
    signal.signal(signal.SIGTERM, signal.default_int_handler)
    try:
        main(sys.argv[1:])
    except KeyboardInterrupt:
        sys.exit(130)
    except (OSError, RuntimeError, ValueError, subprocess.CalledProcessError) as error:
        sys.exit(str(error))
