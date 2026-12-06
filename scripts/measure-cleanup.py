#!/usr/bin/env python3
"""Comparable exact-archive builds; only this task's output/cache directories are written."""
import argparse,gzip,hashlib,io,json,os,pathlib,shutil,subprocess,tarfile,time
ROOT=pathlib.Path(__file__).resolve().parents[1]
parser=argparse.ArgumentParser(description=__doc__)
parser.add_argument('--out',required=True)
args=parser.parse_args()
OUT=pathlib.Path(args.out).resolve()
if OUT.is_relative_to(ROOT):raise ValueError('measurement output must be outside source')
if subprocess.check_output(['git','status','--porcelain'],cwd=ROOT):raise ValueError('commit reviewed source before measuring')
OUT.mkdir(exist_ok=False)
HEAD=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip()
BASE='91a0feaf7b27d1903191d465f8c974183c8aa792'
common={**os.environ,'CI':'true','GOMAXPROCS':'2','GOFLAGS':'-p=2','CGO_ENABLED':'0','GOOS':'linux','GOARCH':'amd64','SOURCE_DATE_EPOCH':subprocess.check_output(['git','show','-s','--format=%ct',BASE],cwd=ROOT,text=True).strip()}
rows=[]
def run(args,cwd,env,log):
 start=time.monotonic();p=subprocess.run(args,cwd=cwd,env=env,capture_output=True)
 log.write_bytes(p.stdout+p.stderr)
 if p.returncode:raise RuntimeError(str(args)+': inspect '+str(log))
 return p.stdout.decode().strip(),time.monotonic()-start
for label,sha in [('baseline',BASE),('current',HEAD)]:
 out=OUT/label;out.mkdir();repo=out/'source';repo.mkdir();cache=out/'go-cache';cache.mkdir()
 raw=subprocess.check_output(['git','archive',sha],cwd=ROOT)
 with tarfile.open(fileobj=io.BytesIO(raw)) as source:source.extractall(repo,filter='data')
 env={**common,'GOCACHE':str(cache)}
 go,_=run(['go','version'],repo/'server',env,out/'go-version.log')
 node,_=run(['node','--version'],repo,env,out/'node-version.log')
 pnpm,_=run(['corepack','pnpm','--version'],repo/'web',env,out/'pnpm-version.log')
 _,install_time=run(['corepack','pnpm','install','--frozen-lockfile'],repo/'web',env,out/'install.log')
 _,web_time=run(['corepack','pnpm','run','build'],repo/'web',env,out/'web-build.log')
 files=[p for p in (repo/'web/dist').rglob('*') if p.is_file()]
 dist={str(p.relative_to(repo/'web/dist')):len(p.read_bytes()) for p in files}
 total=sum(dist.values());compressed=sum(len(gzip.compress(p.read_bytes(),mtime=0)) for p in files)
 # Both production entries embed THEIR actual production Vue build, using the
 # same copy and Go build flags. No placeholder/embedded mismatch is compared.
 assets=repo/'server/internal/starter/webui/assets'
 for p in assets.iterdir():
  if p.name!='README.txt':shutil.rmtree(p) if p.is_dir() else p.unlink()
 for p in (repo/'web/dist').iterdir():
  shutil.copytree(p,assets/p.name) if p.is_dir() else shutil.copyfile(p,assets/p.name)
 cold_entries=len(list(cache.iterdir()))
 binary=out/'starterd'
 _,go_time=run(['go','build','-trimpath','-buildvcs=false','-ldflags=-buildid=','-o',str(binary),'./cmd/starterd'],repo/'server',env,out/'go-build.log')
 graph,_=run(['go','list','-deps','./cmd/starterd'],repo/'server',env,out/'go-deps.log')
 external,_=run(['go','list','-deps','-f','{{if not .Standard}}{{.ImportPath}}{{end}}','./cmd/starterd'],repo/'server',env,out/'go-external-deps.log')
 modules,_=run(['go','list','-m','all'],repo/'server',env,out/'go-modules.log')
 package=json.loads((repo/'web/package.json').read_text())
 row={'label':label,'commit':sha,'go':go,'node':node,'pnpm':pnpm,'goBuildFlags':['-trimpath','-buildvcs=false','-ldflags=-buildid='],'cacheBeforeCompileEntries':cold_entries,'productionVueBuildSeconds':web_time,'frozenInstallSeconds':install_time,'coldGoBuildSeconds':go_time,'embeddedUnstrippedStarterdBytes':binary.stat().st_size,'binarySHA256':hashlib.sha256(binary.read_bytes()).hexdigest(),'goDependencyPackages':len(graph.splitlines()),'nonStandardGoPackages':len([s for s in external.splitlines() if s]),'goModules':len(modules.splitlines()),'frontendDeclaredProductionPackages':len(package['dependencies']),'frontendInstalledPackageInstances':len([p for p in (repo/'web/node_modules/.pnpm').iterdir() if p.is_dir() and '@' in p.name]),'vueDistBytes':total,'vueDistGzipBytes':compressed,'vueFiles':dist,'pnpmLockSHA256':hashlib.sha256((repo/'web/pnpm-lock.yaml').read_bytes()).hexdigest(),'goModSHA256':hashlib.sha256((repo/'server/go.mod').read_bytes()).hexdigest()}
 rows.append(row)
 (OUT/'progress.json').write_text(json.dumps(rows,indent=2)+'\n')
report={'format':'starter-comparable-build/v1','status':'passed','conditions':{k:common[k] for k in ['GOMAXPROCS','GOFLAGS','CGO_ENABLED','GOOS','GOARCH','SOURCE_DATE_EPOCH']},'builds':rows,'limits':['same toolchain, frozen per-commit locks, production mode, actual embedded Vue, unstripped flags and task-private initially empty Go compilation caches','dependency sets intentionally differ because dependency removal is being measured; no unlocked install or missing-vite failure is a baseline','single cold-build observation on a shared host, no latency/performance guarantee','pnpm package-instance count includes development dependencies; advisory gate is reported separately']}
(OUT/'report.json').write_text(json.dumps(report,indent=2)+'\n')
print(OUT/'report.json')
