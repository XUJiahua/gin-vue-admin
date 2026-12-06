#!/usr/bin/env python3
"""Exercise an explicitly labelled disposable PG cluster and real embedded downstream binary."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time
import socket
import urllib.error
import urllib.request
import uuid
from starter_fixture import CORE_MODULES, bootstrap_plan, role_id

def run(args, *, env=None, data=None, cwd=None, check=True):
    r=subprocess.run(args,input=data,env=env,cwd=cwd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
    if check and r.returncode:raise RuntimeError(str(args[:3])+': '+r.stdout.decode()[-4000:])
    return r.stdout.decode().strip()
def main():
    parser=argparse.ArgumentParser(description=__doc__);parser.add_argument('--fixture',required=True);parser.add_argument('--pg-container',required=True);parser.add_argument('--pg-port',type=int,required=True);parser.add_argument('--web-port',type=int,default=18189);args=parser.parse_args()
    with socket.socket() as probe:
        probe.settimeout(1)
        if probe.connect_ex(('127.0.0.1',args.web_port))==0:raise RuntimeError('fresh runtime port occupied; no existing process was stopped')
    out=Path(args.fixture).absolute();report=json.loads((out/'report.json').read_text());repo=Path(report['application']);release=Path(report['release'])
    labelled=run(['docker','inspect','-f','{{index .Config.Labels "starter.disposable"}}',args.pg_container])=='frontend-application-v2'
    ci_fixture=os.environ.get('GITHUB_ACTIONS')=='true' and os.environ.get('STARTER_DELIVERY_CI')=='1' and args.pg_container==os.environ.get('STARTER_DELIVERY_POSTGRES_CONTAINER')
    assert labelled or ci_fixture, 'refusing non-fixture PostgreSQL'
    suffix=uuid.uuid4().hex[:8]
    owner='shell_v2_owner_'+suffix;app='shell_v2_app_'+suffix;db='shell_v2_fresh_'+suffix
    def sql(query,role='starter',database='starter'):
        return run(['docker','exec','-i',args.pg_container,'psql','-U',role,'-d',database,'-v','ON_ERROR_STOP=1','-A','-t','-c',query])
    sql(f"CREATE ROLE {owner} LOGIN PASSWORD 'shell-owner-fixture' NOSUPERUSER NOCREATEDB NOCREATEROLE; CREATE ROLE {app} LOGIN PASSWORD 'shell-app-fixture' NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOBYPASSRLS")
    run(['docker','exec',args.pg_container,'createdb','-U','starter','-O',owner,db])
    operator={**os.environ,'STARTER_DATABASE_DSN':f'postgres://{owner}:shell-owner-fixture@127.0.0.1:{args.pg_port}/{db}?sslmode=disable','SHELL_FIXTURE_PASSWORD':'shell-fixture-password'}
    def ctl(*flags):return run([str(release/'starterctl'),*flags],env=operator)
    ctl('install')
    subjects={}
    accounts=[('alice','own','own'),('reader','tenant','none'),('writer','none','own'),('operator','none','none')]
    for username,read,write in accounts:
        uid=str(uuid.uuid4());subjects[username]='gva:'+uid
        plan=out/f'{username}-account.json';plan.write_text(json.dumps({'format':'starter-account-provision/v1','uuid':uid,'username':'shell.'+username,'nickname':username,'mode':'local-password'}))
        ctl('account-apply','-plan',str(plan),'-plan-sha256',hashlib.sha256(plan.read_bytes()).hexdigest(),'-password-env','SHELL_FIXTURE_PASSWORD')
    access_plans={}
    def apply_plan(name,plan):
        path=out/(name+'-access.json');path.write_text(json.dumps(plan))
        ctl('access-check','-plan',str(path))
        return json.loads(ctl('access-apply','-plan',str(path),'-plan-sha256',hashlib.sha256(path.read_bytes()).hexdigest()))
    for tenant in ['alpha','beta']:
        members=[{'subject':subjects[name],'readScope':read,'writeScope':write} for name,read,write in accounts if name!='operator']
        plan=bootstrap_plan(tenant,subjects['operator'],members,CORE_MODULES+['stocktasks'])
        access_plans[tenant]=(plan,apply_plan(tenant,plan))
    run(['docker','exec','-i',args.pg_container,'psql','-U',owner,'-d',db,'-v',f'app_role={app}','-v','ON_ERROR_STOP=1'],data=(repo/'deploy/starter/runtime-grants.sql').read_bytes())
    base=f'http://127.0.0.1:{args.web_port}'
    env={**os.environ,'STARTER_DATABASE_DSN':f'postgres://{app}:shell-app-fixture@127.0.0.1:{args.pg_port}/{db}?sslmode=disable','STARTER_LISTEN':f'127.0.0.1:{args.web_port}','STARTER_PUBLIC_URL':base,'STARTER_LOOPBACK_TEST':'1','STARTER_JWT_KEY':'local-shell-v2-jwt-967bf853b23e497a8172dfb0','STARTER_OBSERVE_TOKEN':'local-shell-v2-observe-d2a76bce4e474867bbea06e1'}
    def http(path,method='GET',body=None,token='',expected=200):
        headers={'Content-Type':'application/json','x-token':token}
        request=urllib.request.Request(base+path,data=None if body is None else json.dumps(body).encode(),headers=headers,method=method)
        try:r=urllib.request.urlopen(request,timeout=10)
        except urllib.error.HTTPError as error:r=error
        raw=r.read();assert r.status==expected,(path,r.status,raw[:300])
        return json.loads(raw) if 'json' in r.headers.get('Content-Type','') else raw
    log=open(out/'runtime.log','w');process=subprocess.Popen([str(release/'starterd')],env=env,stdout=log,stderr=subprocess.STDOUT)
    try:
        for _ in range(60):
            try:http('/readyz');break
            except (OSError,AssertionError):
                if process.poll() is not None:raise RuntimeError('starterd failed; inspect runtime.log')
                time.sleep(.5)
        else:raise RuntimeError('readiness timeout')
        token=http('/api/base/login','POST',{'username':'shell.alice','password':'shell-fixture-password'})['data']['token']
        capabilities=http('/api/starter/capabilities',token=token)['data'];assert 'stocktasks' in capabilities['enabledModules']
        path='/api/starter/tenants/alpha/stocktasks'
        row=http(path,'POST',{'stock':0,'enabled':False},token)['data']
        # A newly compiled permission key grants nothing until an explicit reviewed role edit.
        http(path+'/'+row['id']+'/activate','POST',{'version':row['version']},token,403)
        assert http(path+'/'+row['id'],token=token)['data']['version']==row['version']
        plan,review=access_plans['alpha']
        role=next(r for r in plan['roles'] if r['id']==role_id('alpha',subjects['alice']))
        role={**role,'version':1,'permissions':{**role['permissions'],'stocktasks.activate':'own'}}
        apply_plan('activate-alpha',{'format':'starter-access-plan/v1','tenant':'alpha','expectedRevision':review['namespace']['revision'],'roles':[role]})
        # Reader sees the command but its write ceiling still denies it; writer has no read dependency.
        active=http(path+'/'+row['id']+'/activate','POST',{'version':row['version']},token)['data'];assert active['enabled'] is True
        http(path+'/'+row['id']+'/activate','POST',{'version':row['version']},token,409)
        assert sql("SELECT count(*) FROM starter_audit_events WHERE resource_id='"+row['id']+"' AND tenant_id='alpha'",role=owner,database=db)=='2'
        sql(f'REVOKE INSERT ON starter_audit_events FROM {app}',role=owner,database=db)
        http(path+'/'+row['id']+'/activate','POST',{'version':active['version']},token,500)
        assert http(path+'/'+row['id'],token=token)['data']['version']==active['version']
        assert sql("SELECT count(*) FROM starter_audit_events WHERE resource_id='"+row['id']+"'",role=owner,database=db)=='2'
        sql(f'GRANT INSERT ON starter_audit_events TO {app}',role=owner,database=db)

        http('/api/starter/tenants/beta/stocktasks/'+row['id'],token=token,expected=404)
        http(path+'/'+row['id']+'/undeclared','POST',{},token,404)
        http(path,'HEAD',token=token,expected=404)
        sql(f'REVOKE SELECT,INSERT,UPDATE,DELETE ON starter_stocktasks FROM {app}',role=owner,database=db)
        http(path,token=token,expected=500)
        sql(f'GRANT SELECT,INSERT,UPDATE,DELETE ON starter_stocktasks TO {app}',role=owner,database=db)
        browser={**os.environ,'STARTER_FRESH_URL':base}
        run(['corepack','pnpm','exec','playwright','test','--config=playwright.application.config.js'],env=browser,cwd=Path(__file__).resolve().parents[1]/'web')
        # Deliberate missing-installation variants are confined to this disposable
        # downstream. Restore exact sources after each build; never patch the
        # foundation, runtime policy or independent acceptance assertions.
        process.terminate();process.wait(timeout=15)
        config=repo/'server/cmd/starterd/config.go';original=config.read_text()
        try:
            disabled=original.replace('"workorders", "stocktasks"','"workorders"')
            assert disabled!=original
            config.write_text(disabled)
            run(['go','build','-buildvcs=false','-o',str(out/'starterd-disabled'),'./cmd/starterd'],cwd=repo/'server')
        finally:config.write_text(original)
        process=subprocess.Popen([str(out/'starterd-disabled')],env=env,stdout=log,stderr=subprocess.STDOUT)
        for _ in range(60):
            try:http('/readyz');break
            except OSError:time.sleep(.25)
        else:raise RuntimeError('disabled-module variant readiness timeout')
        assert 'stocktasks' not in http('/api/starter/capabilities',token=token)['data']['enabledModules']
        http(path,token=token,expected=404)
        process.terminate();process.wait(timeout=15)
        registry=repo/'server/internal/starter/modules/registry.go';original=registry.read_text()
        try:
            missing=original.replace('routes = append(routes, stocktasks.Routes(stocktasks.New(db))...)','')
            # Catalog registration remains; remove only route installation to reach the real startup check.
            assert missing!=original
            registry.write_text(missing)
            run(['go','build','-buildvcs=false','-o',str(out/'starterd-missing-registry'),'./cmd/starterd'],cwd=repo/'server')
        finally:registry.write_text(original)
        process=subprocess.Popen([str(out/'starterd-missing-registry')],env=env,stdout=log,stderr=subprocess.STDOUT)
        assert process.wait(timeout=15)!=0, 'missing registry was not rejected at startup'
        report.pop('runtimeChecks',None)
        report.update(status='runtime-passed',runtime={'readiness':{'command':str(release/'starterd'),'host':'127.0.0.1','port':args.web_port,'probeURL':base+'/readyz','status':200},'embeddedUI':True,'databaseRole':app,'ownsSchema':False,'commands':['offline install/account-apply/access-check/apply/runtime-grants','starterd embedded release','new key default-deny then reviewed local role grant; read+activate one Decision, stale409, transactional audit and rollback','foreign tenant404; undeclared404; HEAD404','missing runtime grant500; missing config404/not advertised; missing registry startup rejection','embedded browser navigation/CRUD/tenant/read-only/write-only']})
        (out/'report.json').write_text(json.dumps(report,indent=2)+'\n');print(out/'report.json')
    finally:process.terminate();process.wait(timeout=15);log.close()
if __name__=='__main__':main()
