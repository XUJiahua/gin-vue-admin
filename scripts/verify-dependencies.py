#!/usr/bin/env python3
"""Fail closed on production high/critical advisories; retain the complete audit too."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess

ROOT=Path(__file__).resolve().parents[1]

def audit(args):
    result=subprocess.run(['npm','audit',*args,'--json'],cwd=ROOT/'web',capture_output=True,timeout=120)
    try:
        value=json.loads(result.stdout)
        counts=value['metadata']['vulnerabilities']
        if 'error' in value or not isinstance(value.get('vulnerabilities'),dict) or any(type(counts.get(k)) is not int for k in ['critical','high','moderate','low','total']):
            raise ValueError('invalid audit response')
        if result.returncode not in (0,1):
            raise ValueError('audit command failed')
    except (ValueError,KeyError,TypeError) as error:
        raise RuntimeError('npm audit unavailable or invalid; refusing to pass dependency gate') from error
    return value,counts

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--report-dir',required=True)
    args=parser.parse_args()
    out=Path(args.report_dir).absolute()
    out.mkdir(parents=True,exist_ok=False)
    production,pcounts=audit(['--omit=dev'])
    full,fcounts=audit([])
    (out/'production.json').write_text(json.dumps(production,indent=2)+'\n')
    (out/'full.json').write_text(json.dumps(full,indent=2)+'\n')
    blocked=pcounts['high']>0 or pcounts['critical']>0
    report={'format':'starter-dependency-gate/v1','status':'failed' if blocked else 'passed','productionCounts':pcounts,'fullCounts':fcounts,'packageLockSha256':hashlib.sha256((ROOT/'web/package-lock.json').read_bytes()).hexdigest(),'policy':{'productionHigh':0,'productionCritical':0,'exceptions':[]},'limits':['moderate and development findings remain visible in full.json','registry advisory snapshot changes over time; rerun before release']}
    (out/'report.json').write_text(json.dumps(report,indent=2)+'\n')
    print(json.dumps(report,indent=2))
    if blocked:
        raise SystemExit('production high/critical dependency findings block delivery')
if __name__=='__main__':main()
