import importlib.util
import json
from pathlib import Path
import subprocess
import unittest

spec = importlib.util.spec_from_file_location('audit', Path(__file__).parents[1] / 'verify-dependencies.py')
audit = importlib.util.module_from_spec(spec)
spec.loader.exec_module(audit)


class DependencyAuditTests(unittest.TestCase):
    def result(self, value, code=0):
        return subprocess.CompletedProcess([], code, json.dumps(value).encode())

    def report(self):
        return {'advisories': {}, 'muted': [], 'metadata': {'vulnerabilities':
                {'info': 0, 'low': 0, 'moderate': 0, 'high': 0, 'critical': 0}}}

    def test_clean_and_high_findings_are_parsed_without_dropping_counts(self):
        value = self.report()
        self.assertEqual(audit.parse_audit(self.result(value))[1]['total'], 0)
        value['advisories'] = {'fixture': {'severity': 'high'}}
        value['metadata']['vulnerabilities']['high'] = 1
        counts = audit.parse_audit(self.result(value, 1))[1]
        self.assertEqual(counts['high'], 1)
        self.assertEqual(counts['total'], 1)

    def test_registry_errors_bad_counts_and_muted_reports_fail_closed(self):
        cases = [self.result({'error': {'code': 'REGISTRY'}}),
                 self.result(self.report(), 2),
                 subprocess.CompletedProcess([], 0, b'not json')]
        for bad in [True, -1, '0', None]:
            value = self.report()
            value['metadata']['vulnerabilities']['high'] = bad
            cases.append(self.result(value))
        value = self.report()
        value['muted'] = ['hidden finding']
        cases.append(self.result(value))
        value = self.report()
        value['advisories'] = {'fixture': {'severity': 'high'}}
        cases.append(self.result(value))
        for result in cases:
            with self.subTest(stdout=result.stdout), self.assertRaises(RuntimeError):
                audit.parse_audit(result)
