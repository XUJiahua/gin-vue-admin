#!/usr/bin/env python3
"""Execute README local setup blocks in a disposable exact-HEAD copy, then CRUD."""
import argparse
import io
import json
import os
from pathlib import Path
import re
import subprocess
import tarfile
import tempfile
import time
import socket
import urllib.request

ROOT=Path(__file__).resolve().parents[1]
def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--out',required=True)
    args=parser.parse_args()
    out=Path(args.out).absolute();out.mkdir(parents=True,exist_ok=False)
    archive=subprocess.check_output(['git','archive','HEAD'],cwd=ROOT)
    repo=out/'copy';repo.mkdir()
    with tarfile.open(fileobj=io.BytesIO(archive)) as source:source.extractall(repo,filter='data')
    blocks=re.findall(r'```bash\n(.*?)```',(repo/'README.md').read_text(),re.S)
    assert len(blocks)==3, 'review README execution block changes'
    # Keep environment exports in one shell; supervise the documented long-lived server.
    start='(cd server && go run ./cmd/starterdev)'
    assert blocks[1].count(start)==1
    setup=blocks[0]+blocks[1].replace(start,'')
    setup+='\npython3 - <<\'PY\'\nimport os,json\nfrom pathlib import Path\nPath("readme-fixture-env.json").write_text(json.dumps({k:os.environ[k] for k in ["STARTER_DATABASE_DSN","STARTER_JWT_KEY"]}))\nPY\n'
    password='readme-fixture-only-password'
    with (out/'setup.log').open('w') as log:
        subprocess.run(['bash','-euc',setup],cwd=repo,input=password+'\n',text=True,stdout=log,stderr=subprocess.STDOUT,check=True)
    env={**os.environ,**json.loads((repo/'readme-fixture-env.json').read_text())}
    # Reject occupied ports before starting; a pre-existing HTTP200 must never
    # masquerade as this fresh copy's own Vite/server readiness.
    for port in [8888,28180]:
        with socket.socket() as probe:
            probe.settimeout(1)
            if probe.connect_ex(('127.0.0.1',port))==0:raise RuntimeError(f'README fixture port {port} already occupied; no process was stopped')
    serverlog=(out/'server.log').open('w')
    server=subprocess.Popen(['go','run','./cmd/starterdev'],cwd=repo/'server',env=env,stdout=serverlog,stderr=subprocess.STDOUT,start_new_session=True)
    def call(path,method='GET',body=None,token=''):
        req=urllib.request.Request('http://127.0.0.1:8888'+path,data=None if body is None else json.dumps(body).encode(),headers={'Content-Type':'application/json','x-token':token},method=method)
        with urllib.request.urlopen(req,timeout=10) as response:return json.load(response)
    try:
        for _ in range(120):
            if server.poll() is not None:raise RuntimeError('documented development server failed; inspect server.log')
            try:call('/health');break
            except OSError:time.sleep(.5)
        else:raise RuntimeError('documented development readiness timed out')
        result=call('/base/login','POST',{'username':'firstuser','password':password});assert result['code']==0,result
        token=result['data']['token'];base='/starter/tenants/example/projects'
        created=call(base,'POST',{'title':'README project'},token)['data']
        updated=call(base+'/'+created['id'],'PATCH',{'title':'README updated','version':1},token)['data'];assert updated['version']==2
        assert len(call(base,token=token)['data'])==1
        call(base+'/'+created['id'],'DELETE',{'version':2},token);assert call(base,token=token)['data']==[]
        # The third block is the documented Vite command, validated as a live HTTP listener.
        vite=subprocess.Popen(['bash','-euc',blocks[2]],cwd=repo,env=env,stdout=(out/'vite.log').open('w'),stderr=subprocess.STDOUT,start_new_session=True)
        try:
            for _ in range(60):
                if vite.poll() is not None:raise RuntimeError('documented Vite startup failed; inspect vite.log')
                try:
                    with urllib.request.urlopen('http://127.0.0.1:28180',timeout=5) as response:assert response.status==200
                    break
                except OSError:time.sleep(.5)
            else:raise RuntimeError('Vite readiness timed out')
        finally:
            import signal
            os.killpg(vite.pid,signal.SIGTERM);vite.wait(timeout=15)
    finally:
        import signal
        os.killpg(server.pid,signal.SIGTERM);server.wait(timeout=15);serverlog.close()
    (out/'report.json').write_text(json.dumps({'status':'passed','commit':subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip(),'readiness':{'backendCommand':start,'backendHost':'127.0.0.1','backendPort':8888,'backendProbe':'http://127.0.0.1:8888/health','backendStatus':200,'frontendCommand':blocks[2].strip(),'frontendHost':'127.0.0.1','frontendPort':28180,'frontendProbe':'http://127.0.0.1:28180/','frontendStatus':200},'checks':['exact committed fresh copy','README setup blocks and explicit SHA provision','documented starterdev and Vite listeners','password login and versioned project create/read/update/delete'],'limits':['synthetic local SQLite fixture','browser interaction covered separately by cumulative Playwright and embedded delivery']},indent=2)+'\n')
    print(out/'report.json')
if __name__=='__main__':main()
