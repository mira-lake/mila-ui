#!/usr/bin/env python3
"""Start a task from the fetched main revision or fast-forward a clean main checkout."""
import argparse
from pathlib import Path
import subprocess
import sys


def git(*args):
    return subprocess.check_output(['git', *args], text=True).strip()


def check_main_checkout():
    if git('rev-parse', '--abbrev-ref', 'HEAD') != 'main':
        raise ValueError('Run sync-main in the checkout that has main checked out.')
    for state in ('MERGE_HEAD', 'CHERRY_PICK_HEAD', 'REVERT_HEAD', 'rebase-merge',
                  'rebase-apply', 'sequencer', 'BISECT_START'):
        if Path(git('rev-parse', '--git-path', state)).exists():
            raise ValueError('Finish the Git operation already in progress before syncing main.')
    if git('status', '--porcelain', '--untracked-files=all', '--ignore-submodules=none'):
        raise ValueError('The main checkout contains local changes. Preserve them on a task branch before syncing.')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest='command', required=True)
    start = commands.add_parser('start', help='create a new task worktree from origin/main')
    start.add_argument('branch')
    start.add_argument('path')
    commands.add_parser('sync-main', help='fast-forward this clean main checkout')
    args = parser.parse_args()
    if args.command == 'sync-main':
        check_main_checkout()
    else:
        git('check-ref-format', '--branch', args.branch)
        if args.branch == 'main':
            raise ValueError('Choose a new task branch name.')
    git('fetch', '--no-tags', 'origin', 'refs/heads/main:refs/remotes/origin/main')
    target = git('rev-parse', '--verify', 'refs/remotes/origin/main^{commit}')
    if args.command == 'start':
        git('worktree', 'add', '-b', args.branch, '--', args.path, target)
    else:
        check_main_checkout()
        if subprocess.run(['git', 'merge-base', '--is-ancestor', 'HEAD', target]).returncode:
            raise ValueError('Local main contains commits outside origin/main. Preserve and reconcile them before syncing.')
        git('merge', '--ff-only', '--no-overwrite-ignore', target)
        if git('rev-parse', 'HEAD') != target:
            raise ValueError('The checkout changed during synchronization. Check its current revision.')
    print(target)


if __name__ == '__main__':
    try:
        main()
    except (ValueError, subprocess.CalledProcessError) as error:
        sys.exit(str(error))
