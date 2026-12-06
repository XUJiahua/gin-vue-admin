import importlib.util
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch
spec = importlib.util.spec_from_file_location('evolution', Path(__file__).parents[1] / 'verify-evolution.py')
evolution = importlib.util.module_from_spec(spec);spec.loader.exec_module(evolution)

class FrontendEvolutionTests(unittest.TestCase):
    def test_current_lock_is_pinned_and_drift_prevents_install(self):
        with tempfile.TemporaryDirectory() as tmp:
            repo=Path(tmp);web=repo/'web';web.mkdir()
            path=web/'pnpm-lock.yaml';path.write_text("lockfileVersion: '9.0'\n")
            lock=evolution.frontend_lock(repo)
            with patch.object(evolution,'run') as run:
                evolution.install_frontend(repo,lock)
                run.assert_called_once_with(['corepack','pnpm','install','--frozen-lockfile'],cwd=web)
            path.write_text("lockfileVersion: 'changed'\n")
            with patch.object(evolution,'run') as run:
                with self.assertRaises(RuntimeError):evolution.install_frontend(repo,lock)
                run.assert_not_called()
    def test_missing_historical_or_ambiguous_locks_are_rejected(self):
        with tempfile.TemporaryDirectory() as tmp:
            repo=Path(tmp);web=repo/'web';web.mkdir()
            with self.assertRaises(RuntimeError):evolution.frontend_lock(repo)
            (web/'package-lock.json').write_text('{}')
            with self.assertRaises(RuntimeError):evolution.frontend_lock(repo)
            (web/'pnpm-lock.yaml').write_text("lockfileVersion: '9.0'\n")
            with self.assertRaises(RuntimeError):evolution.frontend_lock(repo)
