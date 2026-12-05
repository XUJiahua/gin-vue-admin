import importlib.util
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('evolution', Path(__file__).parents[1] / 'verify-evolution.py')
evolution = importlib.util.module_from_spec(spec)
spec.loader.exec_module(evolution)


class FrontendEvolutionTests(unittest.TestCase):
    def test_upgrade_installs_each_app_lock_with_its_own_manager(self):
        with tempfile.TemporaryDirectory() as tmp:
            repo = Path(tmp)
            web = repo / 'web'
            web.mkdir()
            old = web / 'package-lock.json'
            old.write_text('{"lockfileVersion":3}')
            before = evolution.frontend_lock(repo)
            with patch.object(evolution, 'run') as run:
                evolution.install_frontend(repo, before)
                run.assert_called_once_with(['npm', 'ci'], cwd=web)
            old.unlink()
            (web / 'pnpm-lock.yaml').write_text("lockfileVersion: '9.0'\n")
            modules = web / 'node_modules'
            modules.mkdir()
            (modules / 'stale-fixture').write_text('old application tree')
            after = evolution.frontend_lock(repo)
            with patch.object(evolution, 'run') as run:
                evolution.install_frontend(repo, after)
                run.assert_called_once_with(['pnpm', 'install', '--frozen-lockfile'], cwd=web)
            self.assertFalse(modules.exists())
            self.assertNotEqual(before, after)
            self.assertEqual(after['manager'], 'pnpm')

    def test_missing_and_ambiguous_locks_are_rejected(self):
        with tempfile.TemporaryDirectory() as tmp:
            repo = Path(tmp)
            (repo / 'web').mkdir()
            with self.assertRaises(RuntimeError):
                evolution.frontend_lock(repo)
            for name in ['package-lock.json', 'pnpm-lock.yaml']:
                (repo / 'web' / name).write_text('fixture')
            with self.assertRaises(RuntimeError):
                evolution.frontend_lock(repo)
