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
    source=source.replace("catalog.Modules = append(catalog.Modules, workorders.Spec)", "catalog.Modules = append(catalog.Modules, workorders.Spec, stocktasks.Spec)")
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
// Activate obtains read+command in ONE snapshot; one Decision scopes both pre-read and write.
func(s *Service) Activate(ctx context.Context,tenant,id string,version int64)(Record,error){
 var row Record
 err:=s.db.WithContext(ctx).Transaction(func(tx *gorm.DB)error{
  decision,err:=authz.NewGuard(tx,Spec).AuthorizeAll(ctx,tenant,[]string{"stocktasks.read","stocktasks.activate"});if err!=nil{return err}
  if version<1{return ErrInvalid}
  err=decision.Constrain(tx).Clauses(clause.Locking{Strength:"UPDATE"}).Where("id=?",id).Take(&row).Error
  if errors.Is(err,gorm.ErrRecordNotFound){return ErrNotFound};if err!=nil{return err};if row.Version!=version{return ErrConflict}
  now:=time.Now().UTC()
  result:=decision.Constrain(tx).Model(&Record{}).Where("id=? AND version=?",id,version).Updates(map[string]any{"enabled":true,"version":version+1,"updated_at":now})
  if result.Error!=nil{return result.Error};if result.RowsAffected!=1{return ErrConflict}
  row.Enabled=true;row.Version++;row.UpdatedAt=now
  return audit(tx,tenant,decision.Principal().Subject,"stocktasks.activate",id)
 });return row,err
}
''')
    p=repo/'server/internal/starter/modules/stocktasks/permissions.go'
    p.write_text(p.read_text().replace('var Spec = authz.CRUDSpec("stocktasks")','''var Spec = func() authz.ModuleSpec {
 spec:=authz.CRUDSpec("stocktasks")
 spec.Permissions=append(spec.Permissions,authz.Permission{Key:"stocktasks.activate",Mode:"write",Ranges:[]string{"own","tenant"}})
 spec.Actions=append(spec.Actions,authz.Action{Name:"activate",Required:[]string{"stocktasks.read","stocktasks.activate"}})
 return spec
}()'''))
    p=repo/'web/src/api/starter/generated/stocktasks.js';p.write_text(p.read_text()+"\nexport const activate = (tenant, row) => request({ url: path(tenant, row.id) + '/activate', method: 'post', data: { version: row.version } })\n")
    p=repo/'web/src/view/starter/generated/stocktasks.vue'
    button='<el-button link :disabled="!available || (loading || !canWrite(row))" @click="open(row)">'
    assert p.read_text().count(button)==1, 'generated command insertion point changed'
    command='<el-button link :disabled="!available || (loading || !canAct(\'stocktasks\', \'activate\', row))" @click="mutate(() => api.activate(tenant, row), tenant)">启用库存任务</el-button>\n            '
    p.write_text(p.read_text().replace(button,command+button))
    p=repo/'web/src/starter/modules/stocktasks/index.js';p.write_text(p.read_text().replace("entry: 'dataAccessible'", "entry: 'dataReadable'"))
    run(['gofmt','-w','internal/starter/modules','config/starter.go','cmd/starterd/config.go'],cwd=repo/'server')

def main():
    parser=argparse.ArgumentParser(description=__doc__);parser.add_argument('--out',required=True);args=parser.parse_args()
    out=Path(args.out).absolute();out.mkdir(parents=True,exist_ok=False)
    sha=run(['git','rev-parse','HEAD'])
    repo=out/'application';candidate=out/'candidate'
    run([sys.executable,'scripts/starter-app.py','create','--source',str(ROOT),'--commit',sha,'--name','starter-current-acceptance','--out',str(repo)])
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
    run(['go','test','./internal/starter/runtime','./internal/starter/localauth','./internal/starter/modules/...','./cmd/starterd','./config'],cwd=repo/'server')
    run(['make','build'],cwd=repo)
    changed=run(['git','diff','--name-only'],cwd=repo).splitlines()
    assert changed == [], changed
    (out/'report.json').write_text(json.dumps({'status':'build-passed-runtime-pending','foundationCommit':sha,'applicationCommit':install_sha,'installationPaths':paths,'application':str(repo),'release':str(repo/'starter-release'),'runtimeChecks':'pending PostgreSQL least privilege, embedded browser, command, missing configuration/grant negatives'},indent=2)+'\n')
    print(out/'report.json')
if __name__=='__main__':main()
