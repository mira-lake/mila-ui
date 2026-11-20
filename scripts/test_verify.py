import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest

from test_worktree import Repository, SCRIPTS


class PushChecksTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.repo = r = Repository(tmp.name)
        scripts = r.primary/'scripts'
        scripts.mkdir()
        # The suites rendezvous in the test fixture to prove they run concurrently.
        (scripts/'check.sh').write_text("""set -eu
mode=$1
printf '%s %s %s\\n' "$mode" "$(git rev-parse HEAD)" "$(cat value)" >> "$TRACE"
touch "$TRACE.$mode"
other=official
if test "$mode" = official; then other=enhanced; fi
for attempt in $(seq 1 100); do
    test -f "$TRACE.$other" && break
    sleep .02
done
test -f "$TRACE.$other"
test "$(cat value)" != "reject-$mode"
""")
        (r.primary/'value').write_text('saved')
        r.git(r.primary, 'add', 'scripts', 'value')
        self.sha = r.commit(r.primary, 'Test suites')
        hook = r.primary/'.git/hooks/pre-push'
        shutil.copy2(SCRIPTS/'verify.py', hook)
        self.trace = r.root/'runs'
        go = r.root/'go'
        go.write_text('#!/bin/sh\necho fixture-toolchain\n')
        go.chmod(0o755)
        r.git(r.primary, 'config', 'mila.goBinary', str(go))
        self.env = dict(os.environ, TRACE=str(self.trace))

    def push(self, *refs, cwd=None):
        return subprocess.run(['git', 'push', 'origin', *refs], env=self.env, cwd=cwd or self.repo.primary,
                              text=True, capture_output=True)

    def test_local_merge_multiple_refs_retry_and_receipt_shared_between_worktrees(self):
        r = self.repo
        r.git(r.primary, 'switch', '-c', 'feature')
        self.sha = r.commit(r.primary, 'Finished feature')
        r.git(r.primary, 'switch', 'main')
        r.git(r.primary, 'merge', '--ff-only', 'feature')
        self.assertFalse(self.trace.exists())
        task = r.root/'task'
        r.git(r.primary, 'worktree', 'add', '-b', 'batch', str(task), self.sha)
        preflight = subprocess.run([sys.executable, str(SCRIPTS/'verify.py'), '--check-head'],
                                   env=self.env, cwd=task, capture_output=True, text=True)
        self.assertEqual(preflight.returncode, 0, preflight.stderr)
        self.assertEqual(sorted(self.trace.read_text().splitlines()),
                         [f'enhanced {self.sha} saved', f'official {self.sha} saved'])
        r.git(r.primary, '-c', 'user.name=Contributor', '-c', 'user.email=contributor@example.org',
              'tag', '-a', 'v-fixture', self.sha, '-m', 'Fixture release')
        pushed = self.push('main', 'feature', 'v-fixture')
        self.assertEqual(pushed.returncode, 0, pushed.stderr)
        self.assertIn('Reusing both', pushed.stdout+pushed.stderr)
        self.assertEqual(r.git(r.remote, 'rev-parse', 'main'), self.sha)
        self.assertEqual(self.push('--delete', 'feature').returncode, 0)
        self.assertEqual(len(self.trace.read_text().splitlines()), 2)

    def test_push_checks_the_sent_commit_rejects_failure_and_retries(self):
        r = self.repo
        r.git(r.primary, 'branch', 'good', self.sha)
        (r.primary/'value').write_text('reject-enhanced')
        r.git(r.primary, 'add', 'value')
        bad = r.commit(r.primary, 'Rejected revision')
        (r.primary/'value').write_text('uncommitted rescue')
        sent = self.push('good')
        self.assertEqual(sent.returncode, 0, sent.stderr)
        self.assertEqual(sorted(self.trace.read_text().splitlines()),
                         [f'enhanced {self.sha} saved', f'official {self.sha} saved'])
        original = r.git(r.remote, 'rev-parse', 'main')
        for attempt in range(2):
            failed = self.push('main')
            self.assertNotEqual(failed.returncode, 0)
            self.assertIn('enhanced check failed', failed.stderr)
        self.assertEqual(self.trace.read_text().count(f'enhanced {bad} reject-enhanced'), 2)
        self.assertEqual(r.git(r.remote, 'rev-parse', 'main'), original)
        self.assertEqual((r.primary/'value').read_text(), 'uncommitted rescue')

    def test_quick_default_and_targeted_regressions_do_not_start_the_full_suites(self):
        r = self.repo
        local = r.primary/'scripts'
        shutil.copy2(SCRIPTS/'verify.py', local/'verify.py')
        shutil.copy2(SCRIPTS/'check.sh', local/'check.sh')
        (local/'build_job.py').write_text(
            "import json, os, sys\nfrom pathlib import Path\n"
            "Path(os.environ['TRACE']).write_text(json.dumps(sys.argv[1:]))\n")
        for args, command in (([], ['go', 'build', '-o', os.devnull, './cmd/gallery']),
                              (['quick', './tests/button'], ['go', 'test', '-count=1', './tests/button'])):
            checked = subprocess.run([str(local/'check.sh'), *args], cwd=r.primary, env=self.env,
                                     capture_output=True, text=True)
            self.assertEqual(checked.returncode, 0, checked.stderr)
            self.assertEqual(json.loads(self.trace.read_text()), ['--', *command])
        self.assertFalse((r.primary/'.git/mila-checks').exists())
