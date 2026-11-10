"""Owned build scratch, serialized compiler work and orphan recovery (Linux)."""
import contextlib
import fcntl
import json
import os
from pathlib import Path
import shutil
import signal
import shlex
import subprocess
import tempfile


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


class BuildJob:
    """A job owns its work/cache only; never clean a shared Go cache."""
    def __init__(self, root=None):
        self.root = Path(root or os.environ.get('MILA_BUILD_ROOT', Path.home()/'.cache/mila-ui/build-work'))
        self.process = None

    def __enter__(self):
        self.root.mkdir(parents=True, exist_ok=True, mode=0o700)
        if self.root.is_symlink() or self.root.stat().st_uid != os.getuid():
            raise RuntimeError('Build root must be an owned real directory')
        self.lock = (self.root/'active.lock').open('a+')
        fcntl.flock(self.lock, fcntl.LOCK_EX)
        try:
            for old in self.root.glob('job-*'):
                if old.is_symlink() or not old.is_dir():
                    continue
                marker = old/'owner.json'
                if not marker.is_file() or marker.is_symlink():
                    continue
                info = json.loads(marker.read_text())
                if info.get('owner') != 'mila-ui-build-v1':
                    continue
                if (not info.get('boot') or info['boot'] == boot_id()) and alive(info.get('group')):
                    raise RuntimeError('An earlier compiler group is still active; no concurrent build started')
                shutil.rmtree(old)
            if shutil.disk_usage(self.root).free < 3*1024**3:
                raise RuntimeError('Build needs at least 3 GiB free on its scratch filesystem')
            self.path = Path(tempfile.mkdtemp(prefix='job-', dir=self.root))
            (self.path/'owner.json').write_text(json.dumps({'owner': 'mila-ui-build-v1', 'group': None, 'boot': boot_id()}))
            (self.path/'README.md').write_text('Owned Mila UI compiler scratch/cache; removed on completion. Orphans recovered only when the recorded process group is gone. No source or deployment receipts here.\n')
            (self.path/'work').mkdir()
            (self.path/'cache').mkdir()
            self.env = dict(os.environ, TMPDIR=str(self.path/'work'), GOCACHE=str(self.path/'cache'),
                            MILA_BUILD_JOB=str(self.path), PYTHONDONTWRITEBYTECODE='1')
            flags = shlex.split(self.env.get("GOFLAGS", ""))
            if not any(flag == "-p" or flag.startswith("-p=") for flag in flags):
                flags.append("-p=2")
            self.env["GOFLAGS"] = shlex.join(flags)
            self.env.setdefault("GOMAXPROCS", "2")
            return self
        except BaseException:
            self.lock.close()
            raise

    def run(self, command):
        import sys
        child = [sys.executable, str(Path(__file__).resolve()), "--child", *command]
        self.process = subprocess.Popen(child, env=self.env, start_new_session=True,
                                        pass_fds=(self.lock.fileno(),))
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
        if alive(self.process.pid):
            with contextlib.suppress(ProcessLookupError):
                os.killpg(self.process.pid, signal.SIGTERM)
        try:
            self.process.wait(timeout=5)
        except subprocess.TimeoutExpired:
            pass
        if alive(self.process.pid):
            with contextlib.suppress(ProcessLookupError):
                os.killpg(self.process.pid, signal.SIGKILL)
        self.process.wait()

    def __exit__(self, *_):
        try:
            self.stop()
            if self.process is None or not alive(self.process.pid):
                shutil.rmtree(self.path)
        finally:
            self.lock.close()


def active_job():
    """Nested commands must join actual scratch, not a bare bypass flag."""
    raw = os.environ.get('MILA_BUILD_JOB')
    if not raw:
        return False
    path = Path(raw)
    try:
        info = json.loads((path/'owner.json').read_text())
        return (not path.is_symlink() and path.stat().st_uid == os.getuid()
                and info.get('owner') == 'mila-ui-build-v1' and info.get('group') == os.getpgrp()
                and os.environ.get('GOCACHE') == str(path/'cache')
                and os.environ.get('TMPDIR') == str(path/'work'))
    except (OSError, ValueError):
        return False


def run_owned(command):
    if active_job():
        return subprocess.call(command)
    with BuildJob() as job:
        return job.run(command)


if __name__ == '__main__':
    import sys
    command = sys.argv[1:]
    if command[:1] == ['--is-active']:
        raise SystemExit(0 if active_job() else 1)
    if command[:1] == ['--child']:
        command = command[1:]
        path = Path(os.environ['MILA_BUILD_JOB'])
        pending = path/'owner.next'
        pending.write_text(json.dumps({'owner': 'mila-ui-build-v1', 'group': os.getpgrp(), 'boot': boot_id()}))
        pending.replace(path/'owner.json')
        os.execvpe(command[0], command, os.environ)
    if command[:1] == ['--']:
        command = command[1:]
    if not command:
        raise SystemExit('usage: build_job.py -- command [args]')
    try:
        raise SystemExit(run_owned(command))
    except KeyboardInterrupt:
        raise SystemExit(130)
