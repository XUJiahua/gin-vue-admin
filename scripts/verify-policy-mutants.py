#!/usr/bin/env python3
"""Reject valid-receipt generated policy mutations using the independent verifier."""
import argparse
import hashlib
import json
from pathlib import Path
import shutil
import subprocess

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--candidate', required=True)
parser.add_argument('--verifier', required=True)
parser.add_argument('--repo', required=True)
parser.add_argument('--out', required=True)
args = parser.parse_args()
source = Path(args.candidate).resolve()
out = Path(args.out).resolve()
out.mkdir(parents=True, exist_ok=False)
manifest = json.loads((source / 'manifest.json').read_text())
module = manifest['name']
service_path = f'server/internal/starter/modules/{module}/service.go'
results = []
for kind in ('owner', 'read-dependency', 'role'):
    root = out / kind
    shutil.copytree(source, root)
    path = root / 'files' / service_path
    text = path.read_text()
    if kind == 'owner':
        old = 'return decision.Constrain(db)'
        assert text.count(old) == 1
        text = text.replace(old, 'return db.Where("tenant_id = ?", tenant)')
    elif kind == 'read-dependency':
        old = f'keys = []string{{"{module}.read", "{module}." + action}}'
        assert text.count(old) == 1, old
        text = text.replace(old, f'keys = []string{{"{module}." + action}}')
    else:
        # Deliberately reintroduce a local membership-only policy. It maintains
        # live account, read/write intersection, tenant and owner checks but
        # removes roles; do not edit the trusted access implementation.
        start = text.index('func access(')
        end = text.index('\nfunc scoped(', start)
        broken = '''type membershipOnlyDecision struct { subject, tenant, scope string }
func(d membershipOnlyDecision)Constrain(db *gorm.DB)*gorm.DB {
 q:=db.Where("tenant_id = ?",d.tenant);if d.scope=="own" {q=q.Where("owner_id = ?",d.subject)};return q
}
func access(ctx context.Context,db *gorm.DB,tenant,action string)(identity.Principal,membershipOnlyDecision,error){
 p,err:=identity.FromContext(ctx);if err!=nil{return p,membershipOnlyDecision{},err}
 if !ValidTenant(tenant){return p,membershipOnlyDecision{},ErrInvalid}
 var count int64
 if err=db.WithContext(ctx).Table("sys_users").Where("uuid=? AND enable=1 AND deleted_at IS NULL",strings.TrimPrefix(p.Subject,"gva:")).Count(&count).Error;err!=nil{return p,membershipOnlyDecision{},err}
 if count!=1{return p,membershipOnlyDecision{},identity.ErrUnauthenticated}
 var m struct{ReadScope,WriteScope string}
 if err=db.WithContext(ctx).Table("starter_memberships").Where("tenant_id=? AND subject=? AND enabled=TRUE",tenant,p.Subject).Take(&m).Error;err!=nil{return p,membershipOnlyDecision{},ErrForbidden}
 scope:=m.ReadScope
 if action=="create"{scope=m.WriteScope}else if action!="read"{if authz.Rank(m.WriteScope)<authz.Rank(scope){scope=m.WriteScope}}
 if scope!="own"&&scope!="tenant"{return p,membershipOnlyDecision{},ErrForbidden}
 return p,membershipOnlyDecision{p.Subject,tenant,scope},nil
}
'''
        text = text[:start] + broken + text[end:]
        text = text.replace('authz.Decision', 'membershipOnlyDecision')
    path.write_text(text)
    # The receipt is fully consistent. The verifier must reject behavior, rather
    # than merely rejecting stale transport hashes.
    receipt = json.loads((root / 'bundle.json').read_text())
    receipt['files'][service_path] = hashlib.sha256(path.read_bytes()).hexdigest()
    (root / 'bundle.json').write_text(json.dumps(receipt))
    report_file = out / f'{kind}.json'
    run = subprocess.run([args.verifier, '-repo', args.repo, '-candidate', str(root), '-report', str(report_file)], capture_output=True, text=True)
    (out / f'{kind}.log').write_text(run.stdout + run.stderr)
    report = json.loads(report_file.read_text())
    assert run.returncode != 0 and report['status'] == 'failed', (kind, report)
    assert report['expected'] == 28 and report['roleExpected'] > 0, report
    checks = report['checks'] if kind == 'owner' else report['roleChecks']
    assert any(c['status'] == 'fail' for c in checks), (kind, report)
    # A membership-only mutant should still satisfy the unchanged 28 hard-floor
    # assertions; its rejection must include the new independent role assertions.
    if kind == 'role':
        assert report['passed'] == 28 and report['rolePassed'] < report['roleExpected'], report
    results.append({'mutant': kind, 'validReceipt': True, 'rejected': True,
                    'passed': report['passed'], 'expected': report['expected'],
                    'rolePassed': report['rolePassed'], 'roleExpected': report['roleExpected']})
(out / 'report.json').write_text(json.dumps({'status': 'passed', 'results': results}, indent=2) + '\n')
print(json.dumps(results))
