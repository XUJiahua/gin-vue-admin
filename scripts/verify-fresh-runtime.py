#!/usr/bin/env python3
"""Exercise an explicitly labelled disposable PG cluster and real embedded downstream binary."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time
import urllib.error
import urllib.request
import uuid

def run(args, *, env=None, data=None, cwd=None, check=True):
    r=subprocess.run(args,input=data,env=env,cwd=cwd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
    if check and r.returncode:raise RuntimeError(str(args[:3])+': '+r.stdout.decode()[-4000:])
    return r.stdout.decode().strip()
def main():
    parser=argparse.ArgumentParser(description=__doc__);parser.add_argument('--fixture',required=True);parser.add_argument('--pg-container',required=True);parser.add_argument('--pg-port',type=int,required=True);parser.add_argument('--web-port',type=int,default=18189);args=parser.parse_args()
    out=Path(args.fixture).absolute();report=json.loads((out/'report.json').read_text());repo=Path(report['application']);release=Path(report['release'])
    assert run(['docker','inspect','-f','{{index .Config.Labels "starter.disposable"}}',args.pg_container])=='frontend-application-v2','refusing non-fixture PostgreSQL'
    owner='shell_v2_owner';app='shell_v2_app';db='shell_v2_fresh'
    def sql(query,role='starter',database='starter'):
        return run(['docker','exec','-i',args.pg_container,'psql','-U',role,'-d',database,'-v','ON_ERROR_STOP=1','-A','-t','-c',query])
    sql(f"CREATE ROLE {owner} LOGIN PASSWORD 'shell-owner-fixture' NOSUPERUSER NOCREATEDB NOCREATEROLE; CREATE ROLE {app} LOGIN PASSWORD 'shell-app-fixture' NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOBYPASSRLS")
    run(['docker','exec',args.pg_container,'createdb','-U','starter','-O',owner,db])
    operator={**os.environ,'STARTER_DATABASE_DSN':f'postgres://{owner}:shell-owner-fixture@127.0.0.1:{args.pg_port}/{db}?sslmode=disable','SHELL_FIXTURE_PASSWORD':'shell-fixture-password'}
    def ctl(*flags):return run([str(release/'starterctl'),*flags],env=operator)
    ctl('legacy-schema-apply');ctl('migrate')
    subjects={}
    for username,read,write in [('alice','own','own'),('reader','tenant','none'),('writer','none','own')]:
        uid=str(uuid.uuid4());subjects[username]='gva:'+uid
        plan=out/f'{username}-account.json';plan.write_text(json.dumps({'format':'starter-account-provision/v1','uuid':uid,'username':'shell.'+username,'nickname':username,'mode':'local-password'}))
        ctl('account-apply','-plan',str(plan),'-plan-sha256',hashlib.sha256(plan.read_bytes()).hexdigest(),'-password-env','SHELL_FIXTURE_PASSWORD')
        for tenant in ['alpha','beta']:ctl('grant','-tenant',tenant,'-subject',subjects[username],'-read',read,'-write',write)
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
        active=http(path+'/'+row['id']+'/activate','POST',{'version':row['version']},token)['data'];assert active['enabled'] is True
        http(path+'/'+row['id']+'/activate','POST',{'version':row['version']},token,409)
        http('/api/starter/tenants/beta/stocktasks/'+row['id'],token=token,expected=404)
        http(path+'/'+row['id']+'/undeclared','POST',{},token,404)
        http(path,'HEAD',token=token,expected=404)
        sql(f'REVOKE SELECT,INSERT,UPDATE,DELETE ON starter_stocktasks FROM {app}',role=owner,database=db)
        http(path,token=token,expected=500)
        sql(f'GRANT SELECT,INSERT,UPDATE,DELETE ON starter_stocktasks TO {app}',role=owner,database=db)
        browser={**os.environ,'STARTER_FRESH_URL':base}
        run(['corepack','pnpm','exec','playwright','test','--config=playwright.application.config.js'],env=browser,cwd=Path(__file__).resolve().parents[1]/'web')
        report.pop('runtimeChecks',None)
        report.update(status='runtime-passed',runtime={'embeddedUI':True,'databaseRole':app,'ownsSchema':False,'commands':['offline legacy schema/migrate/account-apply/grant/runtime-grants','starterd embedded release','exact custom activate command and stale409','foreign tenant404; undeclared404; HEAD404','missing runtime grant500','embedded browser navigation/CRUD/tenant/read-only/write-only']})
        (out/'report.json').write_text(json.dumps(report,indent=2)+'\n');print(out/'report.json')
    finally:process.terminate();process.wait(timeout=15);log.close()
if __name__=='__main__':main()
