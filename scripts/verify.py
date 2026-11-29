#!/usr/bin/env python3
"""Fast local checks and revision-bound checks for Git's pre-push hook."""
from concurrent.futures import ThreadPoolExecutor
import fcntl
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import time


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


def quick(args):
    root = Path(git('rev-parse', '--show-toplevel'))
    base = subprocess.run(['git', 'merge-base', 'HEAD', 'refs/remotes/origin/main'],
                          cwd=root, capture_output=True, text=True)
    subprocess.run(['git', 'diff', '--check', base.stdout.strip() if base.returncode == 0 else 'HEAD'],
                   cwd=root, check=True)
    command = ['go', 'test', '-count=1', *args] if args else ['go', 'build', '-o', os.devnull, './cmd/gallery']
    env = dict(build_env(), CGO_ENABLED='0')
    if 'MILA_BUILD_ROOT' not in env:
        # The per-worktree Git directory survives branch switches and linked worktree moves.
        git_dir = Path(git('rev-parse', '--absolute-git-dir', cwd=root)).resolve()
        worktree = hashlib.sha256(os.fsencode(git_dir)).hexdigest()[:16]
        env['MILA_BUILD_ROOT'] = str(Path.home()/'.cache/mila-ui/quick-build'/worktree)
    subprocess.run([sys.executable, 'scripts/build_job.py', '--', *command], cwd=root, env=env, check=True)


def checkout(common, commit, source, env, log=None):
    subprocess.run(['git', 'clone', '--quiet', '--local', '--no-checkout', '--', str(common), str(source)],
                   env=env, stdout=log, stderr=subprocess.STDOUT, check=True)
    subprocess.run(['git', 'checkout', '--quiet', '--detach', commit], cwd=source,
                   env=env, stdout=log, stderr=subprocess.STDOUT, check=True)


def run_sdk(source, commit, records, env, *, clone_from=None):
    mode = source.name
    log = records/(mode+'.log')
    job_env = dict(env, MILA_BUILD_ROOT=str(source.parent/(mode+'-build')))
    with log.open('w') as stream:
        try:
            if clone_from is not None:
                checkout(clone_from, commit, source, job_env, stream)
            subprocess.run(['bash', 'scripts/check.sh', mode], cwd=source, env=job_env,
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
        with ThreadPoolExecutor(2) as pool:
            official = pool.submit(run_sdk, source, commit, result, env)
            enhanced = pool.submit(run_sdk, work/'enhanced', commit, result, env, clone_from=common)
            official.result()
            enhanced.result()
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
