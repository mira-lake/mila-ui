"""Persistent Go action cache with leases that exclude project-owned pruning."""

import fcntl
import os
from pathlib import Path
import re
import shutil
import time


GIB = 1024**3
MAX_BYTES = 8 * GIB
TARGET_BYTES = 6 * GIB
MAX_AGE = 14 * 86400


class BuildCache:
    """Share Go's content-addressed entries, independently of job scratch."""

    def __init__(self, root=None):
        self.root = Path(root or os.environ.get(
            'MILA_GO_CACHE_ROOT', Path.home()/'.cache/mila-ui/go-build')).absolute()
        self.path = self.root/'cache'

    def open(self):
        self.root.mkdir(parents=True, exist_ok=True, mode=0o700)
        if self.root.is_symlink() or self.root.stat().st_uid != os.getuid():
            raise RuntimeError('Go cache root must be an owned real directory')
        self.path.mkdir(exist_ok=True)
        if self.path.is_symlink() or self.path.stat().st_uid != os.getuid():
            raise RuntimeError('Go cache must be an owned real directory')
        (self.root/'README.md').write_text(
            'Rebuildable Mila UI Go action cache shared across jobs and worktrees. '
            'Not job scratch. Use scripts/build_job.py --prune-cache for idle-only '
            'age/size maintenance; never remove the lease lock during builds.\n')
        self.lock = (self.root/'lease.lock').open('a+')

    def prune(self):
        """Called only under the exclusive lease; unknown files stay untouched."""
        now = time.time()
        entries = []
        for directory in self.path.iterdir():
            if (directory.is_symlink() or not directory.is_dir()
                    or not re.fullmatch('[0-9a-f]{2}', directory.name)):
                continue
            for entry in directory.iterdir():
                if (entry.is_symlink()
                        or not re.fullmatch(directory.name + '[0-9a-f]{62}-[ad]', entry.name)):
                    continue
                stat = entry.stat()
                size = stat.st_blocks * 512
                if entry.is_dir():
                    # Go also caches executables as <hash>-d/<binary>.
                    children = list(entry.iterdir())
                    if len(children) != 1 or children[0].is_symlink() or not children[0].is_file():
                        continue
                    size += children[0].stat().st_blocks * 512
                elif not entry.is_file():
                    continue
                entries.append((stat.st_mtime, size, entry))
        total = sum(size for _, size, _ in entries)
        before = total
        oversized = total > MAX_BYTES
        removed = 0
        for modified, size, entry in sorted(entries):
            if now - modified > MAX_AGE or (oversized and total > TARGET_BYTES):
                if entry.is_dir():
                    shutil.rmtree(entry)
                else:
                    entry.unlink()
                total -= size
                removed += 1
        return dict(before_bytes=before, after_bytes=total, removed_files=removed)

    def __enter__(self):
        self.open()
        try:
            try:
                fcntl.flock(self.lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
            except BlockingIOError:
                fcntl.flock(self.lock, fcntl.LOCK_SH)
            else:
                self.prune()
                fcntl.flock(self.lock, fcntl.LOCK_SH)
            return self
        except BaseException:
            self.lock.close()
            raise

    def __exit__(self, *_, maintain=True):
        if self.lock.closed:
            return
        try:
            if maintain:
                try:
                    fcntl.flock(self.lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
                except BlockingIOError:
                    return
                # Bound growth from this job immediately when the cache is
                # idle, rather than leaving an oversized cache until tomorrow.
                self.prune()
        finally:
            self.lock.close()


def prune_cache():
    """Explicit maintenance never waits for, stops or prunes an active build."""
    cache = BuildCache()
    cache.open()
    try:
        try:
            fcntl.flock(cache.lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError:
            raise RuntimeError('Go cache is in use; pruning skipped')
        return cache.prune()
    finally:
        cache.lock.close()
