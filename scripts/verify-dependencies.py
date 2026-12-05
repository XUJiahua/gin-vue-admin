#!/usr/bin/env python3
"""Fail closed on production high/critical advisories; retain the complete audit too."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess

ROOT=Path(__file__).resolve().parents[1]

def parse_audit(result):
    try:
        value=json.loads(result.stdout)
        raw=value['metadata']['vulnerabilities']
        levels=['info','low','moderate','high','critical']
        if 'error' in value or not isinstance(value.get('advisories'),dict) or any(type(raw.get(k)) is not int or raw[k]<0 for k in levels):
            raise ValueError('invalid audit response')
        if value.get('muted'):
            raise ValueError('muted audit findings are not allowed')
        severities=set()
        for advisory in value['advisories'].values():
            if not isinstance(advisory,dict) or advisory.get('severity') not in levels:
                raise ValueError('invalid advisory')
            severities.add(advisory['severity'])
        if any((raw[k]>0) != (k in severities) for k in levels):
            raise ValueError('inconsistent advisory counts')
        if result.returncode not in (0,1):
            raise ValueError('audit command failed')
        counts={k:raw[k] for k in levels}
        counts['total']=sum(counts.values())
    except (ValueError,KeyError,TypeError) as error:
        raise RuntimeError('pnpm audit unavailable or invalid; refusing to pass dependency gate') from error
    return value,counts

def audit(args):
    result=subprocess.run(['pnpm','audit',*args,'--json'],cwd=ROOT/'web',capture_output=True,timeout=120)
    return parse_audit(result)

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--report-dir',required=True)
    args=parser.parse_args()
    out=Path(args.report_dir).absolute()
    out.mkdir(parents=True,exist_ok=False)
    production,pcounts=audit(['--prod'])
    full,fcounts=audit([])
    (out/'production.json').write_text(json.dumps(production,indent=2)+'\n')
    (out/'full.json').write_text(json.dumps(full,indent=2)+'\n')
    blocked=pcounts['high']>0 or pcounts['critical']>0
    report={'format':'starter-dependency-gate/v2','status':'failed' if blocked else 'passed','packageManager':json.loads((ROOT/'web/package.json').read_text())['packageManager'],'productionCounts':pcounts,'fullCounts':fcounts,'lockfile':{'file':'pnpm-lock.yaml','sha256':hashlib.sha256((ROOT/'web/pnpm-lock.yaml').read_bytes()).hexdigest()},'policy':{'productionHigh':0,'productionCritical':0,'exceptions':[]},'limits':['pnpm advisory counts are not directly comparable to historical npm package vulnerability counts','moderate and development findings remain visible in full.json','registry advisory snapshot changes over time; rerun before release']}
    (out/'report.json').write_text(json.dumps(report,indent=2)+'\n')
    print(json.dumps(report,indent=2))
    if blocked:
        raise SystemExit('production high/critical dependency findings block delivery')
if __name__=='__main__':main()
