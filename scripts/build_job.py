"""Owned build scratch, serialized compiler work and orphan recovery (Linux)."""
import contextlib
import fcntl
import json
import os
from pathlib import Path
import re
import shutil
import signal
import shlex
import subprocess
import sys
import tempfile
import time

sys.dont_write_bytecode = True
from build_cache import BuildCache, prune_cache


def boot_id():
    try:
        return Path('/proc/sys/kernel/random/boot_id').read_text().strip()
    except OSError:
        return None


def alive(group):
    if not group:
        return False
    try:
        os.killpg(group, 0)
        # A killed parent's exited children may await the init reaper. Zombies
        # hold no compiler files and cannot spawn; do not block recovery on them.
        proc = Path('/proc')
        if not proc.is_dir():
            return True
        unknown = False
        for entry in proc.iterdir():
            if not entry.name.isdecimal():
                continue
            try:
                fields = (entry/'stat').read_text().rsplit(') ', 1)[1].split()
                if int(fields[2]) == group and fields[0] != 'Z':
                    return True
            except FileNotFoundError:
                continue
            except (OSError, ValueError, IndexError):
                unknown = True
        return unknown
    except ProcessLookupError:
        return False


def read_owner(path):
    marker = path/'owner.json'
    if marker.is_symlink() or not marker.is_file():
        return None
    try:
        info = json.loads(marker.read_text())
    except (FileNotFoundError, ValueError):
        return None
    if not isinstance(info, dict) or info.get('owner') != 'mila-ui-build-v1' or 'group' not in info:
        return None
    group = info['group']
    if group is not None and (type(group) is not int or not 0 < group <= 2**31 - 1):
        return None
    if info.get('boot') is not None and not isinstance(info['boot'], str):
        return None
    return info


def write_owner(path, info):
    pending = path/'owner.next'
    pending.write_text(json.dumps(info))
    pending.replace(path/'owner.json')


def default_build_procs(cpu_count=None):
    """Return dynamic Go build concurrency bounded to avoid OOM on large hosts."""
    cpus = os.cpu_count() if cpu_count is None else cpu_count
    if not cpus or cpus < 1:
        cpus = 2
    return max(1, min(4, cpus))


def parse_build_procs_cap(env):
    """Parse optional MILA_BUILD_PROCS positive-integer upper bound from env."""
    raw = env.get('MILA_BUILD_PROCS', '').strip()
    if not raw:
        return None
    if not re.fullmatch(r'0*[1-9][0-9]*', raw):
        raise ValueError('MILA_BUILD_PROCS must be a positive integer')
    return int(raw)


def configure_concurrency(env, cpu_count=None):
    """Configure GOFLAGS (-p, -trimpath) and GOMAXPROCS in env.

    Precedence:
    1. MILA_BUILD_PROCS (when set to a positive integer N) enforces a hard
       upper bound N on both GOFLAGS -p/--p and GOMAXPROCS, clamping default
       values, GOMAXPROCS=0 (all CPUs), and every larger caller-supplied -p/--p
       or GOMAXPROCS down to N while preserving smaller positive explicit values.
    2. When MILA_BUILD_PROCS is unset, explicit caller GOFLAGS -p/--p and
       GOMAXPROCS values are preserved (with '-p N', '--p N', and '--p=N'
       normalized to '-p=N').
    3. When unset by the caller, -p and GOMAXPROCS default to
       min(default_build_procs(cpu_count), MILA_BUILD_PROCS) if capped, or
       default_build_procs(cpu_count) otherwise.
    """
    cap = parse_build_procs_cap(env)
    default_procs = default_build_procs(cpu_count)
    if cap is not None:
        default_procs = min(default_procs, cap)

    raw_flags = shlex.split(env.get('GOFLAGS', ''))
    flags = []
    has_p = False
    i = 0
    while i < len(raw_flags):
        flag = raw_flags[i]
        if flag in ('-p', '--p'):
            if i + 1 >= len(raw_flags):
                raise ValueError('GOFLAGS -p requires a positive integer value')
            val = raw_flags[i + 1]
            step = 2
        elif flag.startswith(('-p=', '--p=')):
            val = flag.split('=', 1)[1]
            step = 1
        else:
            flags.append(flag)
            i += 1
            continue
        if not re.fullmatch(r'0*[1-9][0-9]*', val):
            raise ValueError(f'GOFLAGS -p must be a positive integer: {val!r}')
        p_val = int(val)
        if cap is not None and p_val > cap:
            p_val = cap
        flags.append(f'-p={p_val}')
        has_p = True
        i += step
    if not has_p:
        flags.append(f'-p={default_procs}')
    if not any(flag in ('-trimpath', '--trimpath') or flag.startswith(('-trimpath=', '--trimpath=')) for flag in flags):
        flags.append('-trimpath')
    env['GOFLAGS'] = shlex.join(flags)

    current_max = env.get('GOMAXPROCS', '').strip()
    if not current_max:
        env['GOMAXPROCS'] = str(default_procs)
    else:
        if not re.fullmatch(r'0*[0-9]+', current_max):
            raise ValueError(f'GOMAXPROCS must be a non-negative integer: {current_max!r}')
        max_val = int(current_max)
        if cap is not None and (max_val == 0 or max_val > cap):
            env['GOMAXPROCS'] = str(cap)
        else:
            env['GOMAXPROCS'] = str(max_val)
    return env


def _ancestor_holds_lock(lock):
    """Only diagnose recursion when Linux reports a matching exclusive flock."""
    try:
        stat = os.fstat(lock.fileno())
        key = f'{os.major(stat.st_dev):02x}:{os.minor(stat.st_dev):02x}:{stat.st_ino}'
        with open('/proc/locks') as locks:
            for line in locks:
                fields = line.split()
                if fields[1:4] != ['FLOCK', 'ADVISORY', 'WRITE'] or fields[5] != key:
                    continue
                owner = int(fields[4])
                # Use the PID namespace of this procfs mount throughout.
                pid = int(os.readlink('/proc/self'))
                while pid > 0:
                    if pid == owner:
                        return True
                    fields = Path(f'/proc/{pid}/stat').read_bytes().rsplit(b') ', 1)[1].split()
                    pid = int(fields[1])
                break
    except (OSError, ValueError, IndexError):
        # Restricted procfs or a process that exited during inspection.
        pass
    return False


class BuildJob:
    """Own temporary work while leasing an independent persistent Go cache."""
    def __init__(self, root=None, cache_root=None):
        self.root = Path(root or os.environ.get('MILA_BUILD_ROOT', Path.home()/'.cache/mila-ui/build-work')).absolute()
        self.cache = BuildCache(cache_root)
        self.process = None
        self.path = None

    def __enter__(self):
        scratch, cache = self.root.resolve(), self.cache.root.resolve()
        if scratch == cache or scratch in cache.parents or cache in scratch.parents:
            raise RuntimeError('Build scratch and persistent Go cache roots must not overlap')
        self.root.mkdir(parents=True, exist_ok=True, mode=0o700)
        if self.root.is_symlink() or self.root.stat().st_uid != os.getuid():
            raise RuntimeError('Build root must be an owned real directory')
        self.lock = (self.root/'active.lock').open('a+')
        try:
            if _ancestor_holds_lock(self.lock):
                raise RuntimeError('Build lock held by this process or an ancestor. '
                                   'Preserve the active build job environment.')
            fcntl.flock(self.lock, fcntl.LOCK_EX)
            for old in self.root.glob('job-*'):
                if old.is_symlink() or not old.is_dir():
                    continue
                info = read_owner(old)
                if info is None:
                    continue
                if (not info.get('boot') or info['boot'] == boot_id()) and alive(info.get('group')):
                    raise RuntimeError('An earlier compiler group is still active; no concurrent build started')
                shutil.rmtree(old)
            if shutil.disk_usage(self.root).free < 3*1024**3:
                raise RuntimeError('Build needs at least 3 GiB free on its scratch filesystem')
            self.cache.__enter__()
            if shutil.disk_usage(self.cache.path).free < 3*1024**3:
                raise RuntimeError('Build needs at least 3 GiB free on its cache filesystem')
            self.path = Path(tempfile.mkdtemp(prefix='job-', dir=self.root))
            write_owner(self.path, {'owner': 'mila-ui-build-v1', 'group': None, 'boot': boot_id(), 'cache': str(self.cache.path)})
            (self.path/'README.md').write_text('Owned Mila UI compiler scratch/output; removed on completion. Persistent Go cache is outside this job. Orphans recovered only when the recorded process group is gone. No source or deployment receipts here.\n')
            (self.path/'work').mkdir()
            self.env = dict(os.environ, TMPDIR=str(self.path/'work'), GOCACHE=str(self.cache.path),
                            MILA_BUILD_JOB=str(self.path), PYTHONDONTWRITEBYTECODE='1')
            configure_concurrency(self.env)
            return self
        except BaseException:
            try:
                if self.path is not None:
                    shutil.rmtree(self.path)
            finally:
                try:
                    if hasattr(self.cache, 'lock'):
                        self.cache.__exit__(maintain=False)
                finally:
                    self.lock.close()
            raise

    def run(self, command):
        child = [sys.executable, str(Path(__file__).resolve()), "--child", *command]
        self.process = subprocess.Popen(child, env=self.env, start_new_session=True,
                                        pass_fds=(self.lock.fileno(), self.cache.lock.fileno()))
        previous = signal.signal(signal.SIGTERM, lambda *_: (_ for _ in ()).throw(KeyboardInterrupt()))
        try:
            return self.process.wait()
        finally:
            signal.signal(signal.SIGTERM, previous)
            # Also stop descendants if the top-level command exited first.
            self.stop()

    def stop(self):
        if self.process is None:
            return
        group = self.process.pid
        if alive(group):
            with contextlib.suppress(ProcessLookupError):
                os.killpg(group, signal.SIGTERM)
        deadline = time.monotonic() + 5
        try:
            self.process.wait(timeout=max(0, deadline - time.monotonic()))
        except subprocess.TimeoutExpired:
            pass
        if not wait_for_group(group, deadline):
            with contextlib.suppress(ProcessLookupError):
                os.killpg(group, signal.SIGKILL)
            wait_for_group(group, time.monotonic() + 0.5)
        self.process.wait()

    def __exit__(self, *_):
        reclaimed = False
        try:
            self.stop()
            if self.process is None or not alive(self.process.pid):
                shutil.rmtree(self.path)
                reclaimed = True
        finally:
            try:
                self.cache.__exit__(maintain=reclaimed)
            finally:
                self.lock.close()


def wait_for_group(group, deadline):
    while alive(group):
        remaining = deadline - time.monotonic()
        if remaining <= 0:
            return False
        time.sleep(min(0.05, remaining))
    return True


def active_job():
    """Nested commands must join actual scratch, not a bare bypass flag."""
    raw = os.environ.get('MILA_BUILD_JOB')
    if not raw:
        return False
    path = Path(raw)
    try:
        info = read_owner(path)
        return (info is not None and not path.is_symlink() and path.stat().st_uid == os.getuid()
                and info['group'] == os.getpgrp()
                and os.environ.get('GOCACHE') == info.get('cache', str(path/'cache'))
                and os.environ.get('TMPDIR') == str(path/'work'))
    except (OSError, ValueError):
        return False


def run_owned(command):
    if active_job():
        return subprocess.call(command)
    with BuildJob() as job:
        return job.run(command)


if __name__ == '__main__':
    command = sys.argv[1:]
    if command[:1] == ['--is-active']:
        raise SystemExit(0 if active_job() else 1)
    if command == ['--prune-cache']:
        try:
            print(json.dumps(prune_cache()))
        except RuntimeError as error:
            raise SystemExit(str(error))
        raise SystemExit(0)
    if command[:1] == ['--child']:
        command = command[1:]
        path = Path(os.environ['MILA_BUILD_JOB'])
        info = json.loads((path/'owner.json').read_text())
        info.update(group=os.getpgrp(), boot=boot_id())
        write_owner(path, info)
        os.execvpe(command[0], command, os.environ)
    if command[:1] == ['--']:
        command = command[1:]
    if not command:
        raise SystemExit('usage: build_job.py -- command [args]')
    try:
        raise SystemExit(run_owned(command))
    except KeyboardInterrupt:
        raise SystemExit(130)
    except (ValueError, RuntimeError) as error:
        raise SystemExit(str(error))
