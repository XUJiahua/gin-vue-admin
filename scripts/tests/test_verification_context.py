import importlib.util
from pathlib import Path
import sys
import unittest
from unittest.mock import patch
spec=importlib.util.spec_from_file_location('verification_context',Path(__file__).resolve().parents[1]/'verification-context.py')
context=importlib.util.module_from_spec(spec);spec.loader.exec_module(context)
class ContextTests(unittest.TestCase):
    def test_foundation_and_application_keep_inventory_validation(self):
        with patch.object(context.app,'text',return_value='head'), patch.object(context.app,'tree',return_value={'0001':'original'}) as inventory, patch.object(context.app,'compatibility'), patch.object(Path,'exists',return_value=False):
            self.assertEqual(context.context()['mode'],'foundation');inventory.assert_called_once()
        with patch.object(context.app,'text',return_value='head'), patch.object(context.app,'tree',return_value={'0001':'changed'}), patch.object(context.app,'read_lock',return_value={'baseCommit':'base','coreMigrations':{'0001':'original'}}), patch.object(Path,'exists',return_value=True):
            with self.assertRaises(context.app.Invalid):context.context()
        with patch.object(context.app,'text',return_value='head'), patch.object(context.app,'tree',return_value={'0001':'original','0100':'business'}), patch.object(context.app,'read_lock',return_value={'baseCommit':'base','coreMigrations':{'0001':'original'}}), patch.object(Path,'exists',return_value=True):
            self.assertEqual(context.context()['mode'],'application')
