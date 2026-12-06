#!/usr/bin/env python3
"""Exercise the PostgreSQL barrier against a split-snapshot Guard mutant."""
import argparse
import io
import json
import os
from pathlib import Path
import subprocess
import tarfile
import tempfile

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--out', required=True)
args = parser.parse_args()
assert os.environ.get('STARTER_TEST_POSTGRES_DSN'), 'a disposable PostgreSQL DSN is required'
repo = Path(__file__).resolve().parents[1]
out = Path(args.out).resolve()
out.mkdir(parents=True, exist_ok=False)
head = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=repo, text=True).strip()
with tempfile.TemporaryDirectory(prefix='starter-snapshot-mutant-') as directory:
    root = Path(directory)
    raw = subprocess.check_output(['git', 'archive', head], cwd=repo)
    with tarfile.open(fileobj=io.BytesIO(raw)) as archive:
        archive.extractall(root, filter='data')
    command = ['go', 'test', '-race', '-count=1', '-run', '^TestCompoundSnapshotPostgresBarrier$', './internal/starter/access']
    baseline = subprocess.run(command, cwd=root / 'server', capture_output=True, text=True)
    (out / 'baseline.log').write_text(baseline.stdout + baseline.stderr)
    assert baseline.returncode == 0, baseline.stderr
    path = root / 'server/internal/starter/access/guard.go'
    text = path.read_text()
    old = '''if err = g.db.WithContext(ctx).Raw(query, uid, Namespace(tenant), p.Subject, p.Subject, required).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}'''
    new = '''for _,key:=range required {
 var part []permissionRow
 if err=g.db.WithContext(ctx).Raw(query,uid,Namespace(tenant),p.Subject,p.Subject,[]string{key}).Scan(&part).Error;err!=nil{return nil,fmt.Errorf("%w: %v",ErrUnavailable,err)}
 rows=append(rows,part...)
}'''
    assert text.count(old) == 1
    path.write_text(text.replace(old, new))
    mutant = subprocess.run(command, cwd=root / 'server', capture_output=True, text=True)
    log = mutant.stdout + mutant.stderr
    (out / 'mutant.log').write_text(log)
    assert mutant.returncode != 0 and 'A.update and B.read were mixed' in log, log
(out / 'report.json').write_text(json.dumps({'status': 'passed', 'baselineCommit': head,
    'baselinePassed': True, 'splitSnapshotMutantRejected': True,
    'method': 'two PostgreSQL connections and real barriers; no sleeps'}, indent=2) + '\n')
