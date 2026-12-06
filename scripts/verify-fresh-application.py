#!/usr/bin/env python3
"""Create a real downstream with starter-app, install a static command module and build it.
Disposable output only. Runtime PG/browser checks use the generated reviewable fixture.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]
def run(args, cwd=ROOT, env=None):
    result = subprocess.run(args, cwd=cwd, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    if result.returncode:
        raise RuntimeError(' '.join(map(str, args[:3])) + ':\n' + result.stdout.decode()[-6000:])
    return result.stdout.decode().strip()

def install(repo, candidate):
    for source in (candidate/'files').rglob('*'):
        if source.is_file():
            target=repo/source.relative_to(candidate/'files');target.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(source,target)
    registry=repo/'server/internal/starter/modules/registry.go'
    source=registry.read_text().replace('"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules/workorders"','"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules/workorders"\n"github.com/flipped-aurora/gin-vue-admin/server/internal/starter/modules/stocktasks"')
    source=source.replace('name != "workorders" || seen[name]', '(name != "workorders" && name != "stocktasks") || seen[name]')
    source=source.replace('case "workorders":','case "stocktasks":\nroutes=append(routes,stocktasks.Routes(stocktasks.New(db))...)\ncase "workorders":')
    registry.write_text(source)
    p=repo/'server/config/starter.go';p.write_text(p.read_text().replace('name != "workorders" || seen[name]', '(name != "workorders" && name != "stocktasks") || seen[name]'))
    p=repo/'server/cmd/starterd/config.go';p.write_text(p.read_text().replace('Modules: []string{"workorders"}', 'Modules: []string{"workorders", "stocktasks"}'))
    p=repo/'web/src/starter/modules/index.js';p.write_text("import stocktasks from './stocktasks'\n"+p.read_text().replace('collectPages([','collectPages([\n stocktasks,'))
    p=repo/'deploy/starter/runtime-grants.sql';p.write_text(p.read_text()+'\nGRANT SELECT,INSERT,UPDATE,DELETE ON starter_stocktasks TO :"app_role";\n')
    # The explicitly installed domain command needs read + conditional write.
    p=repo/'server/internal/starter/modules/stocktasks/http.go'
    p.write_text(p.read_text().replace('return group.Routes()', '''resources.POST("/:id/activate",func(c *gin.Context){
 var body struct {Version int64 `json:"version"`}
 if !validID(c.Param("id")) || decode(c,&body)!=nil {send(c,nil,ErrInvalid);return}
 row,err:=service.Activate(c.Request.Context(),c.Param("tenantID"),c.Param("id"),body.Version)
 send(c,row,err)
 })
 return group.Routes()'''))
    p=repo/'server/internal/starter/modules/stocktasks/service.go'
    p.write_text(p.read_text()+'''
// Activate is a domain command: both readable target and conditional write are required.
func(s *Service) Activate(ctx context.Context,tenant,id string,version int64)(Record,error){
 row,err:=s.Get(ctx,tenant,id);if err!=nil{return Record{},err}
 enabled:=true
 return s.Update(ctx,tenant,id,Input{Stock:&row.Stock,Enabled:&enabled},version)
}
''')
    p=repo/'web/src/api/starter/generated/stocktasks.js';p.write_text(p.read_text()+"\nexport const activate = (tenant, row) => request({ url: path(tenant, row.id) + '/activate', method: 'post', data: { version: row.version } })\n")
    p=repo/'web/src/view/starter/generated/stocktasks.vue'
    button='<el-button link :disabled="!available || (loading || !canWrite(row))" @click="open(row)">'
    assert p.read_text().count(button)==1, 'generated command insertion point changed'
    command='<el-button link :disabled="!available || (loading || !canWrite(row))" @click="mutate(() => api.activate(tenant, row), tenant)">启用库存任务</el-button>\n            '
    p.write_text(p.read_text().replace(button,command+button))
    p=repo/'web/src/starter/modules/stocktasks/index.js';p.write_text(p.read_text().replace("entry: 'dataAccessible'", "entry: 'dataReadable'"))
    run(['gofmt','-w','internal/starter/modules','config/starter.go','cmd/starterd/config.go'],cwd=repo/'server')

def main():
    parser=argparse.ArgumentParser(description=__doc__);parser.add_argument('--out',required=True);args=parser.parse_args()
    out=Path(args.out).absolute();out.mkdir(parents=True,exist_ok=False)
    sha=run(['git','rev-parse','HEAD'])
    repo=out/'application';candidate=out/'candidate'
    run([sys.executable,'scripts/starter-app.py','create','--source',str(ROOT),'--commit',sha,'--name','shell-v2-acceptance','--out',str(repo)])
    manifest=json.loads((ROOT/'contracts/examples/inventory.json').read_text())
    next_seq=max(int(p.name[:4]) for p in (repo/'server/internal/starter/migrate/sql').glob('*.sql'))+1
    manifest.update(name='stocktasks',label='库存任务',migration=f'{next_seq:04d}_stocktasks')
    plan=out/'stocktasks.json';plan.write_text(json.dumps(manifest))
    run(['go','run','./cmd/startergen','-manifest',str(plan),'-out',str(candidate)],cwd=ROOT/'server')
    install(repo,candidate)
    # Reviewable, finite installation diff. No Layout/guard/boundary exceptions.
    run(['git','add','.'],cwd=repo)
    paths=run(['git','diff','--cached','--name-only'],cwd=repo).splitlines()
    allowed={'starter.base.json','server/config/starter.go','server/internal/starter/modules/registry.go','server/cmd/starterd/config.go','web/src/starter/modules/index.js','deploy/starter/runtime-grants.sql'}
    generated={str(p.relative_to(candidate/'files')) for p in (candidate/'files').rglob('*') if p.is_file()}
    assert set(paths)==allowed|generated, paths
    run(['git','-c','user.name=Starter fixture','-c','user.email=starter-fixture@example.invalid','commit','-m','Install explicit stocktasks command module'],cwd=repo)
    install_sha=run(['git','rev-parse','HEAD'],cwd=repo)
    run(['corepack','pnpm','install','--frozen-lockfile'],cwd=repo/'web')
    run(['corepack','pnpm','run','lint:starter'],cwd=repo/'web')
    run(['go','test','./initialize','./middleware','./internal/starter/modules/...','./cmd/starterd','./config'],cwd=repo/'server')
    run(['make','build'],cwd=repo)
    changed=run(['git','diff','--name-only'],cwd=repo).splitlines()
    assert set(changed)<= {'web/src/pathInfo.json'}, changed
    if changed:
        run(['git','add','web/src/pathInfo.json'],cwd=repo)
        run(['git','-c','user.name=Starter fixture','-c','user.email=starter-fixture@example.invalid','commit','-m','Record generated application component inventory'],cwd=repo)
        paths += changed
        install_sha=run(['git','rev-parse','HEAD'],cwd=repo)
    (out/'report.json').write_text(json.dumps({'status':'build-passed-runtime-pending','foundationCommit':sha,'applicationCommit':install_sha,'installationPaths':paths,'application':str(repo),'release':str(repo/'starter-release'),'runtimeChecks':'pending PostgreSQL least privilege, embedded browser, command, missing configuration/grant negatives'},indent=2)+'\n')
    print(out/'report.json')
if __name__=='__main__':main()
