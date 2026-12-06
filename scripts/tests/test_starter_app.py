import importlib.util
import json
from pathlib import Path
import subprocess
import tempfile
import unittest

spec = importlib.util.spec_from_file_location('starter_app', Path(__file__).parents[1] / 'starter-app.py')
app = importlib.util.module_from_spec(spec)
spec.loader.exec_module(app)

class StarterAppTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.source = self.root / 'foundation'
        self.source.mkdir()
        self.command(self.source, 'init', '-b', 'main')
        self.command(self.source, 'config', 'user.name', 'CI fixture')
        self.command(self.source, 'config', 'user.email', 'fixture@example.invalid')
        self.write(self.source, 'server/internal/starter/modulecontract/manifest.go', f'package modulecontract\nconst Version = "{app.MODULE}"\nconst Policy = "{app.POLICY}"\n')
        self.write(self.source, app.MIGRATIONS + '0001_first.sql', 'CREATE TABLE fixture(id int);\n')
        self.write(self.source, 'server/config/starter.go', 'original foundation line\n')
        self.write(self.source, 'contracts/starter.json', json.dumps({'format':'starter-foundation/v3','compatibilityMajor':3,'moduleContract':app.MODULE,'authorizationPolicy':app.POLICY,'automaticGrant':False}))
        self.write(self.source, 'LICENSE', 'Upstream fixture copyright\n')
        self.base = self.commit(self.source, 'base')
        app.create(self.source, self.base, 'app-one', self.root / 'app')
        self.repo = self.root / 'app'
        self.command(self.repo, 'config', 'user.name', 'CI fixture')
        self.command(self.repo, 'config', 'user.email', 'fixture@example.invalid')
        self.commit(self.repo, 'pin base')

    def command(self, repo, *args, check=True):
        return subprocess.run(['git', '-c', 'core.hooksPath=/dev/null', '-C', str(repo), *args], check=check, stdout=subprocess.PIPE, stderr=subprocess.PIPE).stdout.decode().strip()

    def write(self, root, name, content):
        p = root / name
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(content)

    def commit(self, repo, message):
        self.command(repo, 'add', '.')
        self.command(repo, 'commit', '-m', message)
        return self.command(repo, 'rev-parse', 'HEAD')

    def target(self, name='0002_second.sql'):
        self.write(self.source, app.MIGRATIONS + name, 'CREATE TABLE second(id int);\n')
        target = self.commit(self.source, 'next foundation')
        self.command(self.repo, 'fetch', str(self.source), target)
        return target

    def test_copy_retains_history_copyright_and_explicit_lock(self):
        self.assertEqual((self.repo / 'LICENSE').read_bytes(), (self.source / 'LICENSE').read_bytes())
        self.assertEqual(app.read_lock(self.repo)['baseCommit'], self.base)
        self.assertEqual(self.command(self.repo, 'remote', 'get-url', 'starter'), app.REPOSITORY)
        self.assertFalse((self.repo / 'node_modules').exists())

    def test_plan_is_read_only_and_record_requires_merge(self):
        target = self.target()
        before = (self.repo / app.LOCK).read_bytes()
        plan = app.check_upgrade(self.repo, target)
        self.assertEqual(plan['baseCommit'], self.base)
        self.assertEqual((self.repo / app.LOCK).read_bytes(), before)
        with self.assertRaises(app.Invalid):
            app.record(self.repo, target)
        self.command(self.repo, 'merge', '--no-edit', target)
        app.record(self.repo, target)
        self.commit(self.repo, 'record reviewed base')
        self.assertEqual(app.read_lock(self.repo)['baseCommit'], target)

    def test_dirty_untracked_and_tampered_locks_rejected(self):
        target = self.target()
        self.write(self.repo, 'unreviewed.txt', 'dirty')
        with self.assertRaises(app.Invalid):
            app.check_upgrade(self.repo, target)
        (self.repo / 'unreviewed.txt').unlink()
        value = json.loads((self.repo / app.LOCK).read_text())
        value['coreMigrations'][app.MIGRATIONS + '0001_first.sql'] = '0' * 64
        (self.repo / app.LOCK).write_text(json.dumps(value))
        self.commit(self.repo, 'wrong hash')
        with self.assertRaises(app.Invalid):
            app.check_upgrade(self.repo, target)

    def test_record_rejects_missing_or_modified_target_migration_without_writing(self):
        target = self.target()
        # Pre-merge checks must continue to accept a new foundation migration.
        app.check_upgrade(self.repo, target)
        self.command(self.repo, 'merge', '--no-edit', target)
        merged = self.command(self.repo, 'rev-parse', 'HEAD')
        path = self.repo / app.MIGRATIONS / '0002_second.sql'
        for change in ['delete', 'modify']:
            with self.subTest(change=change):
                self.command(self.repo, 'reset', '--hard', merged)
                if change == 'delete':
                    path.unlink()
                else:
                    path.write_text('CREATE TABLE changed(id int);\n')
                self.commit(self.repo, change + ' target migration')
                before_lock = (self.repo / app.LOCK).read_bytes()
                before_head = self.command(self.repo, 'rev-parse', 'HEAD')
                with self.assertRaises(app.Invalid):
                    app.record(self.repo, target)
                self.assertEqual((self.repo / app.LOCK).read_bytes(), before_lock)
                self.assertEqual(self.command(self.repo, 'rev-parse', 'HEAD'), before_head)
                self.assertEqual(self.command(self.repo, 'status', '--porcelain'), '')

    def test_record_preserves_downstream_migrations_and_allows_next_upgrade(self):
        target = self.target()
        self.write(self.repo, app.MIGRATIONS + '0100_business.sql', 'CREATE TABLE business(id int);\n')
        self.commit(self.repo, 'add downstream migration')
        app.check_upgrade(self.repo, target)
        self.command(self.repo, 'merge', '--no-edit', target)
        downstream = (self.repo / app.MIGRATIONS / '0100_business.sql').read_bytes()
        app.record(self.repo, target)
        self.commit(self.repo, 'record complete base')
        self.assertEqual(app.read_lock(self.repo)['baseCommit'], target)
        self.assertEqual((self.repo / app.MIGRATIONS / '0100_business.sql').read_bytes(), downstream)
        next_target = self.target('0003_third.sql')
        app.check_upgrade(self.repo, next_target)

    def test_existing_migration_rewrite_or_sequence_collision_rejected(self):
        target = self.target()
        self.write(self.repo, app.MIGRATIONS + '0002_app.sql', 'CREATE TABLE app(id int);\n')
        self.commit(self.repo, 'downstream same sequence')
        with self.assertRaises(app.Invalid):
            app.check_upgrade(self.repo, target)
        self.command(self.repo, 'reset', '--hard', 'HEAD^')
        self.write(self.repo, app.MIGRATIONS + '0001_first.sql', 'ALTER TABLE fixture ADD COLUMN no int;\n')
        self.commit(self.repo, 'rewrite')
        with self.assertRaises(app.Invalid):
            app.check_upgrade(self.repo, target)

    def test_foundation_cannot_rewrite_baseline_or_change_policy(self):
        self.write(self.source, app.MIGRATIONS + '0001_first.sql', 'changed immutable DDL\n')
        target = self.commit(self.source, 'invalid baseline change')
        self.command(self.repo, 'fetch', str(self.source), target)
        with self.assertRaises(app.Invalid):
            app.check_upgrade(self.repo, target)
        self.command(self.source, 'reset', '--hard', self.base)
        self.write(self.source, 'server/internal/starter/modulecontract/manifest.go', 'package modulecontract\nconst Version="unknown"\n')
        target = self.commit(self.source, 'invalid policy')
        self.command(self.repo, 'fetch', str(self.source), target)
        with self.assertRaises(app.Invalid):
            app.check_upgrade(self.repo, target)

    def test_shared_conflict_remains_explicit_and_cannot_record_base(self):
        self.write(self.source,'server/config/starter.go','target foundation line\n')
        target=self.commit(self.source,'new foundation config')
        self.command(self.repo,'fetch',str(self.source),target)
        self.write(self.repo,'server/config/starter.go','application business line\n')
        before=self.commit(self.repo,'application config customization')
        plan=app.check_upgrade(self.repo,target)
        self.assertIn('server/config/starter.go',plan['overlapCandidates'])
        merge=app.git(self.repo,'merge','--no-edit',target,check=False)
        self.assertNotEqual(merge.returncode,0)
        with self.assertRaises(app.Invalid):
            app.record(self.repo,target)
        self.command(self.repo,'merge','--abort')
        self.assertEqual(self.command(self.repo,'rev-parse','HEAD'),before)
        self.assertEqual((self.repo/'server/config/starter.go').read_text(),'application business line\n')

    def test_unsafe_destinations_and_short_sha_rejected(self):
        for out in [self.repo, self.root / 'absent' / 'child']:
            with self.assertRaises(app.Invalid):
                app.create(self.source, self.base, 'app-two', out)
        linked = self.root / 'linked'
        linked.symlink_to(self.root, target_is_directory=True)
        with self.assertRaises(app.Invalid):
            app.create(self.source, self.base, 'app-two', linked / 'new')
        with self.assertRaises(app.Invalid):
            app.create(self.source, self.base[:12], 'app-two', self.root / 'new')
        with self.assertRaises(app.Invalid):
            app.decode(b'{"format":1,"format":2}')

if __name__ == '__main__':
    unittest.main()
