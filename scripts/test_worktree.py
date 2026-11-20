from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


SCRIPTS = Path(__file__).resolve().parent


class Repository:
    """Two independent clones and a local bare origin for workflow regressions."""

    def __init__(self, directory):
        self.root = Path(directory)
        self.remote = self.root/'origin.git'
        self.primary = self.root/'primary'
        self.peer = self.root/'peer'
        self.git(self.root, 'init', '-q', '--bare', '--initial-branch=main', str(self.remote))
        self.git(self.root, 'clone', '-q', str(self.remote), str(self.primary))
        (self.primary/'.gitignore').write_text('ignored.go\n')
        self.git(self.primary, 'add', '.gitignore')
        self.commit(self.primary, 'Initial tree')
        self.git(self.primary, 'push', 'origin', 'main')
        self.git(self.root, 'clone', '-q', str(self.remote), str(self.peer))

    @staticmethod
    def git(cwd, *args):
        return subprocess.run(['git', *args], cwd=cwd, check=True, capture_output=True, text=True).stdout.strip()

    def commit(self, cwd, message):
        self.git(cwd, '-c', 'user.name=Contributor', '-c', 'user.email=contributor@example.org',
                 'commit', '-q', '--allow-empty', '-m', message)
        return self.git(cwd, 'rev-parse', 'HEAD')

    def advance(self):
        head = self.commit(self.peer, 'New main revision')
        self.git(self.peer, 'push', 'origin', 'main')
        return head


class WorktreeCommandsTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.repo = Repository(temp.name)

    def workflow(self, *args, cwd=None):
        return subprocess.run([sys.executable, str(SCRIPTS/'worktree.py'), *args],
                              cwd=cwd or self.repo.primary, capture_output=True, text=True)

    def test_new_tasks_start_from_live_main_and_sync_fast_forwards_primary(self):
        r = self.repo
        latest = r.advance()
        task = r.root/'new task'
        (r.primary/'draft').write_text('unfinished')
        self.assertEqual(self.workflow('start', 'feature', str(task)).returncode, 0)
        self.assertEqual(r.git(task, 'rev-parse', 'HEAD'), latest)
        self.assertEqual(self.workflow('sync-main', cwd=task).returncode, 1)
        self.assertEqual(self.workflow('sync-main').returncode, 1)
        self.assertEqual((r.primary/'draft').read_text(), 'unfinished')
        (r.primary/'draft').unlink()
        self.assertEqual(self.workflow('sync-main').returncode, 0)
        self.assertEqual(r.git(r.primary, 'rev-parse', 'HEAD'), latest)
        hook = [str(SCRIPTS/'git-hooks/pre-commit')]
        self.assertNotEqual(subprocess.run(hook, cwd=r.primary, capture_output=True).returncode, 0)
        self.assertEqual(subprocess.run(hook, cwd=task, capture_output=True).returncode, 0)

    def test_fast_forward_preserves_a_local_ignored_file_at_a_new_tracked_path(self):
        r = self.repo
        local = r.primary/'ignored.go'
        local.write_text('local generated file')
        before = r.git(r.primary, 'rev-parse', 'HEAD')
        (r.peer/'ignored.go').write_text('tracked upstream')
        r.git(r.peer, 'add', '--force', 'ignored.go')
        r.commit(r.peer, 'Track the generated file')
        r.git(r.peer, 'push', 'origin', 'main')
        self.assertNotEqual(self.workflow('sync-main').returncode, 0)
        self.assertEqual(local.read_text(), 'local generated file')
        self.assertEqual(r.git(r.primary, 'rev-parse', 'HEAD'), before)

    def test_local_commits_and_ongoing_operations_survive_sync(self):
        r = self.repo
        local = r.commit(r.primary, 'Keep this work')
        self.assertNotEqual(self.workflow('sync-main').returncode, 0)
        r.advance()
        self.assertNotEqual(self.workflow('sync-main').returncode, 0)
        self.assertEqual(r.git(r.primary, 'rev-parse', 'HEAD'), local)
        (r.primary/'.git/CHERRY_PICK_HEAD').write_text(local+'\n')
        self.assertIn('operation already in progress', self.workflow('sync-main').stderr)
