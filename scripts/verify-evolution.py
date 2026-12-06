#!/usr/bin/env python3
"""Two disposable applications upgrade from exact P3 to P4 Git SHAs, no remote writes."""
import argparse
import io
import tarfile
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess
import tempfile
import uuid
import sys
sys.dont_write_bytecode = True

ROOT = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location('starter_app', ROOT / 'scripts/starter-app.py')
app = importlib.util.module_from_spec(spec)
spec.loader.exec_module(app)


def run(args, cwd=ROOT, env=None):
    result = subprocess.run(args, cwd=cwd, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    if result.returncode:
        raise RuntimeError(' '.join(map(str,args[:3])) + ' failed:\n' + result.stdout.decode()[-10000:])
    return result.stdout


def commit(repo, message):
    app.git(repo, 'add', '.')
    app.git(repo, '-c', 'user.name=Starter CI', '-c', 'user.email=starter-ci@example.invalid', 'commit', '-m', message)
    return app.text(repo, 'rev-parse', 'HEAD')


def write(path, text):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text)


def frontend_lock(repo):
    web = repo / 'web'
    locks = [p for p in [web / 'pnpm-lock.yaml', web / 'package-lock.json'] if p.is_file()]
    if len(locks) != 1:
        raise RuntimeError('application must have exactly one frontend lockfile')
    path = locks[0]
    return {'manager': 'pnpm' if path.name == 'pnpm-lock.yaml' else 'npm',
            'file': path.name, 'sha256': hashlib.sha256(path.read_bytes()).hexdigest()}


def install_frontend(repo, lock):
    # Disposable app only: never carry npm's dependency tree across a pnpm upgrade.
    modules = repo / 'web/node_modules'
    if modules.exists():
        shutil.rmtree(modules)
    args = ['pnpm', 'install', '--frozen-lockfile'] if lock['manager'] == 'pnpm' else ['npm', 'ci']
    run(args, cwd=repo / 'web')


def integrate(repo, name, label):
    registry = repo / 'server/internal/starter/modules/registry.go'
    source = registry.read_text().replace('"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules/workorders"', '"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules/workorders"\n"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules/' + name + '"')
    source = source.replace('name != "workorders" || seen[name]', '(name != "workorders" && name != "' + name + '") || seen[name]')
    source = source.replace('case "workorders":', 'case "' + name + '":\n' + name + '.Register(group,' + name + '.New(db))\ncase "workorders":')
    registry.write_text(source)
    config = repo / 'server/config/starter.go'
    config.write_text(config.read_text().replace('name != "workorders" || seen[name]', '(name != "workorders" && name != "' + name + '") || seen[name]'))
    router = repo / 'web/src/router/index.js'
    router.write_text(router.read_text().replace('const routes = [', "const routes = [\n{path:'/starter/" + name + "',name:'DownstreamBusiness',component:()=>import('@/view/starter/generated/" + name + ".vue'),meta:{title:'" + label + "',starterBusiness:true}},"))
    run(['gofmt', '-w', str(registry), str(config)])


def merge_fixture(repo, name, target, reports):
    result=app.git(repo,'-c','user.name=Starter CI','-c','user.email=starter-ci@example.invalid','merge','--no-edit',target,check=False)
    if not result.returncode:return
    conflicts=app.text(repo,'diff','--name-only','--diff-filter=U').splitlines()
    path='server/internal/starter/modules/registry.go'
    if conflicts != [path]:
        raise RuntimeError('unreviewed fixture merge conflicts: '+str(conflicts))
    old=app.git(repo,'show',':2:'+path).stdout.decode()
    foundation=app.git(repo,'show',':3:'+path).stdout.decode()
    assert name+'.Register(group' in old and 'func Routes(' in foundation
    (reports/(name+'-registry-conflict.txt')).write_text((repo/path).read_text())
    # Explicit historical-fixture resolution: preserve its seven business files
    # byte-for-byte while collecting the existing registrar's exact handlers.
    # This compatibility wiring lives only in the disposable upgrade app; new
    # production modules use v2 Routes and no product legacy adapter is added.
    foundation=foundation.replace('"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules/workorders"','"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules/workorders"\n"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules/'+name+'"')
    foundation=foundation.replace('name != "workorders" || seen[name]','(name != "workorders" && name != "'+name+'") || seen[name]')
    handler='case "'+name+'":\ncollector:=gin.New()\n'+name+'.Register(collector.Group(""),'+name+'.New(db))\nfor _,registered:=range collector.Routes(){routes=append(routes,routecontract.Route{Method:registered.Method,Path:registered.Path,Handler:registered.HandlerFunc})}\n'
    foundation=foundation.replace('case "workorders":',handler+'case "workorders":')
    (repo/path).write_text(foundation)
    run(['gofmt','-w',path.removeprefix('server/')],cwd=repo/'server')
    app.git(repo,'add',path)
    app.git(repo,'-c','user.name=Starter CI','-c','user.email=starter-ci@example.invalid','commit','--no-edit')
    (reports/(name+'-registry-resolution.json')).write_text(json.dumps({'conflicts':conflicts,'resolution':'preserve historical registrar through exact collected handlers; preserve new framework validation and registration','businessFilesModified':False},indent=2)+'\n')


def fixture_source(name, after=False):
    tags = '//go:build !starter_upgrade\n' if not after else '//go:build starter_upgrade\n'
    extra = '' if not after else '"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/requestmeta";'
    context = '' if not after else 'ctx=requestmeta.With(ctx,requestmeta.IDs{RequestID:"01234567-89ab-4cde-8fab-0123456789ab",TraceID:"12345678901234567890123456789012",SpanID:"1234567890123456"});'
    return tags + '''package main
import("context";"encoding/json";"os";"github.com/glebarez/sqlite";"gorm.io/gorm";"gorm.io/gorm/logger";"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/identity";candidate "github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules/''' + name + '";' + extra + ''')
func main(){db,e:=gorm.Open(sqlite.Open(os.Getenv("STARTER_DATABASE_DSN")),&gorm.Config{Logger:logger.Discard});if e!=nil{panic(e)};ctx:=identity.WithPrincipal(context.Background(),identity.Principal{Subject:os.Getenv("STARTER_FIXTURE_SUBJECT")});''' + context + '''s:=candidate.New(db);if id:=os.Getenv("STARTER_FIXTURE_GET_ID");id!=""{row,e:=s.Get(ctx,"alpha",id);if e!=nil{panic(e)};if e=json.NewEncoder(os.Stdout).Encode(row);e!=nil{panic(e)};return};var input candidate.Input;if e=json.Unmarshal([]byte(os.Getenv("STARTER_FIXTURE_INPUT")),&input);e!=nil{panic(e)};row,e:=s.Create(ctx,"alpha",input);if e!=nil{panic(e)};if e=json.NewEncoder(os.Stdout).Encode(row);e!=nil{panic(e)}}
'''


def verify_candidate(binary, repo, candidate, path, historical_web):
    # The frozen v1 Go verifier invokes the web checker by a repository path.
    # Select its exact baseline checker as part of the frozen toolchain, without
    # editing either the upgraded application's v2 checker or any assertion.
    launcher=binary.parent/'historical-node';launcher.mkdir(exist_ok=True)
    node=launcher/'node';real_node=shutil.which('node')
    node.write_text('#!'+sys.executable+'\nimport os,sys\nreal='+repr(real_node)+'\nexpected='+repr(str(repo/'scripts/verify-generated-web.mjs'))+'\nhistorical='+repr(str(historical_web))+'\nargs=sys.argv[1:]\nif args and args[0]==expected:args[0]=historical\nos.execv(real,[real,*args])\n')
    node.chmod(0o700)
    env={**os.environ,'PATH':str(launcher)+os.pathsep+os.environ['PATH']}
    run([str(binary), '-repo', str(repo), '-candidate', str(candidate), '-report', str(path)],env=env)
    report = json.loads(path.read_text())
    assert report['status'] == 'passed' and report['passed'] == 28 and report['expected'] == 28
    return {'baselineCommit': report['baselineCommit'], 'status':report['status'], 'passed':28, 'expected':28, 'candidateSha256':report['candidateSha256']}


def application(tmp, reports, generator, verifier, historical_web, setup, config):
    name, module = setup['name'], setup['module']
    repo = tmp / name
    app.create(ROOT, config['baseCommit'], name, repo)
    # Each application installs its own pinned dependencies; foundation dependency
    # upgrades must not silently replace an older application's dependency tree.
    dependency_lock=frontend_lock(repo)
    install_frontend(repo, dependency_lock)
    manifest = json.loads((ROOT / ('contracts/examples/inventory.json' if setup['shape']=='inventory' else 'contracts/modules/workorders.json')).read_text())
    manifest.update(name=module,label=name,migration=setup['migration'])
    manifest_path = tmp / (name+'-manifest.json');manifest_path.write_text(json.dumps(manifest))
    candidate = tmp / (name+'-candidate')
    run([str(generator), '-manifest', str(manifest_path), '-out', str(candidate)])
    business = {}
    for file in sorted((candidate / 'files').rglob('*')):
        if file.is_file():
            relative = file.relative_to(candidate / 'files')
            dest = repo / relative;dest.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(file,dest)
            business[str(relative)] = hashlib.sha256(file.read_bytes()).hexdigest()
    integrate(repo,module,name)
    # The same generated sources use the public audit model on both old/new foundations.
    # Two static harness build tags let one unchanged app tree test the new context API.
    for after in [False,True]:
        file=repo / ('server/cmd/downstreamfixture/main_after.go' if after else 'server/cmd/downstreamfixture/main_before.go')
        write(file,fixture_source(module,after))
    run(['gofmt','-w','cmd/downstreamfixture'],cwd=repo / 'server')
    before_commit=commit(repo,'Install reviewed downstream module and explicit integration')
    before=verify_candidate(verifier,repo,candidate,reports / (name+'-before.json'),historical_web)
    db=tmp / (name+'.sqlite')
    subject='gva:'+str(uuid.uuid4())
    env={**os.environ,'STARTER_DATABASE_DSN':str(db),'STARTER_FIXTURE_SUBJECT':subject,'STARTER_FIXTURE_INPUT':json.dumps(manifest['acceptance']['create'])}
    ctl=tmp / (name+'-ctl')
    run(['go','build','-o',str(ctl),'./cmd/starterctl'],cwd=repo / 'server')
    for command in ['legacy-schema-apply','migrate']:
        run([str(ctl),command,'-driver','sqlite'],env=env)
    plan=tmp / (name+'-account.json')
    plan.write_text(json.dumps({'format':'starter-account-provision/v1','uuid':subject[4:],'username':'fixture.'+module,'nickname':name,'mode':'external-only'}))
    digest=hashlib.sha256(plan.read_bytes()).hexdigest()
    run([str(ctl),'account-apply','-driver','sqlite','-plan',str(plan),'-plan-sha256',digest],env=env)
    run([str(ctl),'grant','-driver','sqlite','-tenant','alpha','-subject',subject,'-read','own','-write','own'],env=env)
    old_row=json.loads(run(['go','run','./cmd/downstreamfixture'],cwd=repo / 'server',env=env))
    with sqlite3.connect(db) as conn:
        old_ledger=conn.execute('SELECT version,checksum FROM starter_schema_migrations ORDER BY version').fetchall()
        old_audits=conn.execute('SELECT id,tenant_id,actor,action,resource_id,created_at FROM starter_audit_events ORDER BY id').fetchall()
    upgrade=app.check_upgrade(repo,config['targetCommit'])
    (reports / (name+'-upgrade-plan.json')).write_text(json.dumps(upgrade,indent=2)+'\n')
    # This merge is confined to the disposable application. No external branch is changed.
    merge_fixture(repo,module,config['targetCommit'],reports)
    after_commit=app.text(repo,'rev-parse','HEAD')
    upgraded_dependency_lock=frontend_lock(repo)
    if upgraded_dependency_lock!=dependency_lock:
        install_frontend(repo, upgraded_dependency_lock)
    for path,sha in business.items():
        assert hashlib.sha256((repo/path).read_bytes()).hexdigest()==sha, 'business file changed during upgrade'
    after=verify_candidate(verifier,repo,candidate,reports / (name+'-after.json'),historical_web)
    # New operator executable applies only missing 0009; existing application migration/data persist.
    run(['go','build','-o',str(ctl),'./cmd/starterctl'],cwd=repo / 'server')
    run([str(ctl),'migrate','-driver','sqlite'],env=env)
    run([str(ctl),'check','-driver','sqlite'],env=env)
    loaded=json.loads(run(['go','run','-tags=starter_upgrade','./cmd/downstreamfixture'],cwd=repo / 'server',env={**env,'STARTER_FIXTURE_GET_ID':old_row['id']}))
    assert loaded==old_row
    new_row=json.loads(run(['go','run','-tags=starter_upgrade','./cmd/downstreamfixture'],cwd=repo / 'server',env=env))
    with sqlite3.connect(db) as conn:
        assert conn.execute('SELECT request_id,trace_id FROM starter_audit_events WHERE resource_id=?',(new_row['id'],)).fetchone()==('01234567-89ab-4cde-8fab-0123456789ab','12345678901234567890123456789012')
        for old in old_ledger:
            assert conn.execute('SELECT checksum FROM starter_schema_migrations WHERE version=?',(old[0],)).fetchone()==(old[1],)
        for old in old_audits:
            assert conn.execute('SELECT id,tenant_id,actor,action,resource_id,created_at FROM starter_audit_events WHERE id=?',(old[0],)).fetchone()==old
            assert conn.execute('SELECT request_id FROM starter_audit_events WHERE id=?',(old[0],)).fetchone()==('',)
    run(['go','vet','./...'],cwd=repo / 'server')
    run(['go','test','-race','-count=1','./...'],cwd=repo / 'server')
    run(['go','build','./...'],cwd=repo / 'server')
    # Built production entry compiles; enabling new modules/DB ACL remains an explicit app diff.
    run([upgraded_dependency_lock['manager'],'run','build'],cwd=repo / 'web')
    app.git(repo,'restore','--','web/src/pathInfo.json')
    app.record(repo,config['targetCommit']);lock_commit=commit(repo,'Record reviewed and verified Starter base')
    app.clean(repo)
    return {'application':name,'module':module,'baseCommit':config['baseCommit'],'targetCommit':config['targetCommit'],'beforeCommit':before_commit,'afterMergeCommit':after_commit,'lockCommit':lock_commit,'before':before,'after':after,'dependencyLocks':{'before':dependency_lock,'after':upgraded_dependency_lock,'independentInstall':True},'historicalWebVerifierSHA256':hashlib.sha256(historical_web.read_bytes()).hexdigest(),'businessFileHashes':business,'businessFilesChanged':0,'database':'independent SQLite; old row/audits/ledger preserved; new correlated audit verified','checks':['full Go vet/race/test/build','Vue production build','starterd compile','explicit static registry/config/router integration retained'],'productionModuleActivation':'requires explicit starterd module list and PostgreSQL ACL review; not automatically enabled'}


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--target-commit',help='explicit full current foundation SHA; defaults to pinned P4 fixture')
    args=parser.parse_args()
    config=json.loads((ROOT / 'contracts/upgrade-fixture.json').read_text())
    historical_tool_commit=config['targetCommit'] # original P4 seven-file generator, before any target override
    if args.target_commit:
        config['targetCommit']=args.target_commit
    assert config['format']=='starter-upgrade-fixture/v1'
    app.clean(ROOT)
    app.exact(ROOT,config['baseCommit']);app.exact(ROOT,config['targetCommit']);app.ancestor(ROOT,config['baseCommit'],config['targetCommit'])
    reports=Path(os.environ.get('STARTER_EVOLUTION_REPORT_DIR',str(ROOT / 'starter-evolution-reports'))).absolute()
    reports.mkdir(parents=True,exist_ok=False)
    with tempfile.TemporaryDirectory(prefix='starter-two-apps-') as directory:
        tmp=Path(directory)
        generator=tmp / 'startergen';verifier=tmp / 'starterverify'
        # Historical seven-file applications keep their baseline verifier. A v1
        # receipt is not silently relabelled v2; fresh v2 installation is a
        # separate real starter-app/embedded-PG acceptance path.
        historical=tmp/'historical-tools';historical.mkdir()
        with tarfile.open(fileobj=io.BytesIO(run(['git','archive',historical_tool_commit]))) as archive:
            archive.extractall(historical,filter='data')
        for binary,package in [(generator,'startergen'),(verifier,'starterverify')]:
            run(['go','build','-o',str(binary),'./cmd/'+package],cwd=historical / 'server')
        apps=[application(tmp,reports,generator,verifier,historical/'scripts/verify-generated-web.mjs',setup,config) for setup in config['applications']]
    (reports / 'report.json').write_text(json.dumps({'format':'starter-evolution-verification/v1','status':'passed','historicalToolCommit':historical_tool_commit,'applications':apps,'acceptanceChecks':{'passed':112,'expected':112},'limits':['two synthetic independent local apps','no arbitrary upstream compatibility guarantee','no production deploy or automatic merge','module activation/role ACL explicit per app']},indent=2)+'\n')
    print(json.dumps({'status':'passed','applications':2,'acceptance':'112/112','businessFilesChanged':0}))
if __name__=='__main__':main()
