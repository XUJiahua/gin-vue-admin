#!/usr/bin/env python3
"""Disposable GitHub Actions only: real release + least privilege + restore drill."""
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

ROOT = Path(__file__).resolve().parents[1]
OUT = Path(os.environ.get('STARTER_RELEASE_DIR', str(ROOT / 'starter-release')))
if not OUT.is_absolute(): OUT = ROOT / OUT
REPORT = OUT / 'verification'
PG = os.environ.get('STARTER_DELIVERY_POSTGRES_CONTAINER', '')
PASSWORD = 'starter-delivery-ci-password'
JWT = 'ci-jwt-independent-4f7866d6ff294f50a1f5d9e4'
OBSERVE = 'ci-observe-independent-fdf13c4a1eea4438ba21343c'
OWNER = 'starter_owner'
APP = 'starter_app'
PG_PORT = int(os.environ.get('STARTER_DELIVERY_POSTGRES_PORT', '5432'))
BASE_PORT = int(os.environ.get('STARTER_DELIVERY_BASE_PORT', '18081'))
NAME_PREFIX = os.environ.get('STARTER_DELIVERY_NAME_PREFIX', 'starter-delivery')
IMAGE = NAME_PREFIX + ':ci'
BASE = f'http://127.0.0.1:{BASE_PORT}'
checks = []
containers = []

def run(args, *, data=None, env=None, check=True):
    result = subprocess.run(args, input=data, stdout=subprocess.PIPE, stderr=subprocess.PIPE, env=env, cwd=ROOT)
    if check and result.returncode:
        # All inputs here are synthetic CI fixtures. Keep SQL/user values out of reports.
        raise RuntimeError(f'{args[0]} failed: {result.stderr.decode()[-4000:]}')
    return result

def sql(query, *, db='starter_delivery', role=OWNER, password='owner-ci-only', check=True):
    return run(['docker', 'exec', '-i', '-e', f'PGPASSWORD={password}', PG, 'psql', '-h', '127.0.0.1', '-U', role, '-d', db, '-v', 'ON_ERROR_STOP=1', '-A', '-t', '-c', query], check=check)

def scalar(query, db='starter_delivery'):
    return sql(query, db=db).stdout.decode().strip()

def owner_env(db='starter_delivery'):
    return {**os.environ, 'STARTER_DATABASE_DSN': f'postgres://{OWNER}:owner-ci-only@127.0.0.1:{PG_PORT}/{db}?sslmode=disable', 'DELIVERY_CI_PASSWORD': PASSWORD}

def ctl(*args, db='starter_delivery'):
    return run([str(OUT / 'starterctl'), *args], env=owner_env(db)).stdout

def http(path, method='GET', data=None, token='', headers=None, base=BASE, expected=200):
    hdr = dict(headers or {})
    if token:
        hdr['x-token'] = token
    if isinstance(data, dict):
        data = json.dumps(data).encode()
        hdr['Content-Type'] = 'application/json'
    request = urllib.request.Request(base + path, data=data, method=method, headers=hdr)
    try:
        response = urllib.request.urlopen(request, timeout=10)
    except urllib.error.HTTPError as error:
        response = error
    raw = response.read()
    assert response.status == expected, (path, response.status, raw.decode(errors='replace')[:400])
    return raw, response.headers

def login(username='delivery.alice', base=BASE):
    raw, hdr = http('/api/base/login', 'POST', {'username': username, 'password': PASSWORD}, base=base)
    value = json.loads(raw)
    assert value['code'] == 0, value
    assert not any('x-token=' in cookie for cookie in hdr.get_all('Set-Cookie', []))
    return value['data']['token']

def data(path, method='GET', body=None, token='', base=BASE, headers=None):
    raw, hdr = http(path, method, body, token, headers, base=base)
    value = json.loads(raw)
    assert value['code'] == 0, value
    return value.get('data'), hdr

def grants(db='starter_delivery'):
    run(['docker', 'exec', '-i', '-e', 'PGPASSWORD=owner-ci-only', PG, 'psql', '-h', '127.0.0.1', '-U', OWNER, '-d', db, '-v', 'app_role=starter_app', '-v', 'ON_ERROR_STOP=1'], data=(ROOT / 'deploy/starter/runtime-grants.sql').read_bytes())

def start(name, port, db):
    with socket.socket() as probe:
        probe.settimeout(1)
        if probe.connect_ex(('127.0.0.1',port))==0:raise RuntimeError(f'delivery port {port} occupied; no existing process was stopped')
    public = f'http://127.0.0.1:{port}'
    env = {'STARTER_LISTEN': f'127.0.0.1:{port}', 'STARTER_PUBLIC_URL': public, 'STARTER_LOOPBACK_TEST': '1', 'STARTER_DATABASE_DSN': f'postgres://{APP}:app-ci-only@127.0.0.1:{PG_PORT}/{db}?sslmode=disable', 'STARTER_JWT_KEY': JWT, 'STARTER_OBSERVE_TOKEN': OBSERVE}
    args = ['docker', 'run', '-d', '--name', name, '--network', 'host', '--read-only', '--cap-drop=ALL', '--security-opt=no-new-privileges']
    for key, value in env.items():
        args += ['-e', key + '=' + value]
    args += [IMAGE]
    run(args)
    containers.append(name)
    for _ in range(60):
        try:
            http('/readyz', base=public)
            break
        except (OSError, AssertionError):
            if run(['docker', 'inspect', '-f', '{{.State.Running}}', name]).stdout.strip() != b'true':
                raise RuntimeError(run(['docker', 'logs', name]).stdout.decode() + run(['docker', 'logs', name]).stderr.decode())
            time.sleep(1)
    else:
        raise RuntimeError('runtime readiness timeout')
    inspected = json.loads(run(['docker', 'inspect', name]).stdout)[0]
    assert inspected['HostConfig']['ReadonlyRootfs'] and inspected['Config']['User'] == '65532:65532'
    return public

def browser(base, suffix):
    env = {**os.environ, 'STARTER_DELIVERY_URL': base}
    result = subprocess.run(['pnpm', 'exec', 'playwright', 'test', '--config=playwright.delivery.config.js'], cwd=ROOT / 'web', env=env)
    assert result.returncode == 0, 'delivery browser verification failed'
    checks.append('built frontend browser: ' + suffix + ' (3 tests)')

def snapshot(db):
    tables = ['starter_v2_schema_migrations','sys_users','jwt_blacklists','starter_account_provisions','starter_identity_bindings','starter_oidc_flows','starter_oidc_sessions','starter_memberships','starter_membership_managers','starter_projects','starter_workorders','starter_customers','starter_customer_imports','starter_attachments','starter_attachment_blobs','starter_attachment_imports','starter_audit_events','starter_access_namespaces','starter_access_roles','starter_access_role_permissions','starter_access_bindings','starter_access_profiles','starter_access_change_details']
    actual=scalar("SELECT tablename FROM pg_tables WHERE schemaname='public' ORDER BY tablename",db).splitlines()
    assert set(actual)==set(tables), ('snapshot inventory drift',actual)

    result = {}
    for table in tables:
        # Digest all rows (not just counts), deterministic row order, never publish payloads.
        raw = sql(f"SELECT coalesce(json_agg(r ORDER BY row_to_json(r)::text)::text,'[]') FROM (SELECT * FROM {table}) r", db=db).stdout
        result[table] = hashlib.sha256(raw).hexdigest()
    return result

def main():
    ci = os.environ.get('GITHUB_ACTIONS') == 'true' and os.environ.get('STARTER_DELIVERY_CI') == '1'
    local = os.environ.get('STARTER_DELIVERY_LOCAL_DISPOSABLE') == '1' and PG and run(['docker','inspect','-f','{{index .Config.Labels "starter.disposable"}}',PG]).stdout.strip() == b'frontend-application-v2'
    assert PG and (ci or local), 'requires explicitly disposable CI or labelled local database'
    REPORT.mkdir(parents=True, exist_ok=True)
    existing = run(['docker', 'exec', PG, 'psql', '-U', 'starter', '-d', 'starter', '-A', '-t', '-c', "SELECT count(*) FROM pg_roles WHERE rolname IN ('starter_owner','starter_app')"]).stdout.strip()
    if existing == b'0':
        run(['docker', 'exec', PG, 'psql', '-U', 'starter', '-d', 'starter', '-v', 'ON_ERROR_STOP=1', '-c', "CREATE ROLE starter_owner LOGIN PASSWORD 'owner-ci-only' NOSUPERUSER NOCREATEDB NOCREATEROLE; CREATE ROLE starter_app LOGIN PASSWORD 'app-ci-only' NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOBYPASSRLS;"])
    else:
        raise RuntimeError('CI role collision')
    run(['docker', 'exec', PG, 'createdb', '-U', 'starter', '-O', OWNER, 'starter_delivery'])
    ctl('install')
    subjects = {}
    for name in ['alice', 'reader', 'ungranted', 'operator', 'delegate']:
        user_uuid = str(uuid.uuid4())
        subjects[name] = 'gva:' + user_uuid
        path = REPORT / (name + '-plan.json')
        path.write_text(json.dumps({'format': 'starter-account-provision/v1', 'uuid': user_uuid, 'username': 'delivery.' + name, 'nickname': name, 'mode': 'local-password'}))
        digest = hashlib.sha256(path.read_bytes()).hexdigest()
        ctl('account-apply', '-plan', str(path), '-plan-sha256', digest, '-password-env', 'DELIVERY_CI_PASSWORD')
    initial=bootstrap_plan('alpha',subjects['operator'],[{'subject':subjects['alice'],'readScope':'own','writeScope':'own'},{'subject':subjects['reader'],'readScope':'tenant','writeScope':'none'},{'subject':subjects['delegate'],'readScope':'own','writeScope':'own'}],CORE_MODULES,manager_subjects=[subjects['alice']])
    delegate_role=role_id('alpha',subjects['delegate'])
    initial['roles']=[r for r in initial['roles'] if r['id']!=delegate_role]
    initial['bindings']=[b for b in initial['bindings'] if b['subject']!=subjects['delegate']]
    access_path=REPORT/'explicit-access.json';access_path.write_text(json.dumps(initial))
    ctl('access-check','-plan',str(access_path))
    ctl('access-apply','-plan',str(access_path),'-plan-sha256',hashlib.sha256(access_path.read_bytes()).hexdigest())
    ctl('bind', '-issuer', 'https://identity.example/ci', '-external-subject', 'fixed-ci-subject', '-subject', subjects['alice'])
    grants()
    denied = ["CREATE TABLE should_deny (id int)", "CREATE TEMP TABLE should_deny (id int)", "UPDATE sys_users SET enable=1 WHERE false", "UPDATE starter_v2_schema_migrations SET checksum='x' WHERE false", "UPDATE starter_account_provisions SET mode='local-password' WHERE false", "UPDATE starter_membership_managers SET enabled=true WHERE false", "TRUNCATE starter_projects", "UPDATE starter_identity_bindings SET enabled=true WHERE false", "DELETE FROM starter_customer_imports WHERE false", "DELETE FROM starter_attachment_imports WHERE false", "SELECT actor FROM starter_audit_events", "INSERT INTO starter_access_namespaces(id,kind,tenant_id,bootstrapped,version,revision) VALUES('tenant:forbidden','tenant','forbidden',false,1,1)", "UPDATE starter_access_namespaces SET bootstrapped=true WHERE false", "UPDATE starter_access_namespaces SET version=2 WHERE false", "UPDATE starter_access_profiles SET can_edit_roles=true WHERE false", "DELETE FROM starter_access_roles WHERE false", "DELETE FROM starter_access_bindings WHERE false", "SELECT before_json FROM starter_access_change_details"]
    for query in denied:
        result = sql(query, role=APP, password='app-ci-only', check=False)
        assert result.returncode != 0 and b'permission denied' in result.stderr, (query, result.stderr)
    checks.append(str(len(denied))+' least-privilege SQL denials; no DDL/account/fixed-profile/namespace-bootstrap/hard-delete/proof/global audit access')
    run(['docker', 'build', '-t', IMAGE, str(OUT)])
    start(NAME_PREFIX+'-source', BASE_PORT, 'starter_delivery')
    token = login()
    http('/api/starter/me', token='', expected=401)
    http('/api/starter/me', headers={'Cookie': 'x-token=' + token}, expected=401)
    for path in ['/api/autoCode/getDB', '/api/customer/getExaCustomerList', '/api/sysExportTemplate/exportExcel', '/api/swagger/index.html', '/not-a-build-asset', '/api/user/getUserInfo']:
        http(path, token=token, expected=404)
    checks.append('production HTTP surface and ambient cookie rejection')
    # Actual role/binding writes under the unprivileged embedded process, not owner SQL.
    delegate_token=login('delivery.delegate')
    http('/api/starter/tenants/alpha/projects',token=delegate_token,expected=403)
    access='/api/starter/tenants/alpha/access'
    def access_mutate(input, method, path, auth, base=BASE):
        preview,_=data(access+'/'+('roles' if input['kind']=='role' else 'bindings')+'/preview','POST',input,auth,base=base)
        input={**input,'previewHash':preview['previewHash']}
        return data(access+path,method,input,auth,base=base)[0]
    roles,_=data(access+'/roles',token=token)
    change={'kind':'role','expectedRevision':roles['namespace']['revision'],'role':{'name':'Runtime-created readers','description':'Low-privilege administration proof','administrative':False,'enabled':True,'version':0,'permissions':{'projects.read':'own'}}}
    created_role=access_mutate(change,'POST','/roles',token)['after']
    def binding_change(auth, enabled, base=BASE):
        bindings,_=data(access+'/bindings?subject='+subjects['delegate'],token=auth,base=base)
        items=[{'roleId':b['roleId'],'enabled':b['enabled']} for b in bindings['bindings'] if b['roleId']!=created_role['id']]
        items.append({'roleId':created_role['id'],'enabled':enabled})
        return access_mutate({'kind':'bindings','expectedRevision':bindings['namespace']['revision'],'bindings':{'subject':subjects['delegate'],'setHash':bindings['setHash'],'items':items}},'PUT','/bindings',auth,base)
    binding_change(token,True)
    http('/api/starter/tenants/alpha/projects',token=delegate_token)
    http('/api/starter/tenants/alpha/projects','POST',{'title':'missing create key'},delegate_token,expected=403)
    http('/api/starter/tenants/alpha/customers',token=delegate_token,expected=403)
    http('/api/starter/tenants/alpha/members',token=delegate_token,expected=403)
    checks.append('unprivileged embedded HTTP role CRUD/preview/binding/audit and explicit-key default-deny')

    trace = '00-12345678901234567890123456789012-1234567890123456-01'
    customer, corr = data('/api/starter/tenants/alpha/customers', 'POST', {'name': 'Restore customer', 'phone': 'private-contact-ci'}, token, headers={'traceparent': trace, 'X-Request-ID': 'forged'})
    assert corr['X-Request-ID'] != 'forged'
    assert scalar("SELECT trace_id FROM starter_audit_events WHERE resource_id='" + customer['id'] + "'") == '12345678901234567890123456789012'
    data('/api/starter/tenants/alpha/projects', 'POST', {'title': 'Delivery project'}, token)
    order, order_headers = data('/api/starter/tenants/alpha/workorders', 'POST', {'title': 'Delivery order', 'status': 'open', 'priority': 1, 'urgent': False}, token)
    assert scalar("SELECT request_id FROM starter_audit_events WHERE resource_id='" + order['id'] + "'") == order_headers['X-Request-ID']
    boundary = 'starter-ci-boundary'
    payload = b'private-attachment-ci\n'
    multipart = ('--' + boundary + '\r\nContent-Disposition: form-data; name="file"; filename="restore-ci.txt"\r\nContent-Type: application/octet-stream\r\n\r\n').encode() + payload + ('\r\n--' + boundary + '--\r\n').encode()
    attachment = json.loads(http('/api/starter/tenants/alpha/attachments', 'POST', multipart, token, {'Content-Type': 'multipart/form-data; boundary=' + boundary})[0])['data']
    assert http('/api/starter/tenants/alpha/attachments/' + attachment['id'] + '/content', token=token)[0] == payload
    checks.append('low-privilege real CRUD projects/workorders/customers/blob + request/trace audit')
    http('/metrics', token=token, expected=401)
    metrics = http('/metrics', headers={'X-Starter-Observe-Token': OBSERVE})[0].decode()
    assert 'starter_http_duration_seconds_bucket' in metrics and 'private-contact-ci' not in metrics and customer['id'] not in metrics
    sql('REVOKE INSERT ON starter_audit_events FROM starter_app')
    http('/readyz', expected=503)
    http('/api/health')
    http('/api/starter/tenants/alpha/customers', 'POST', {'name': 'Must rollback', 'phone': ''}, token, expected=500)
    assert scalar("SELECT count(*) FROM starter_customers WHERE name='Must rollback'") == '0'
    sql('GRANT INSERT ON starter_audit_events TO starter_app')
    http('/readyz')
    sql('ALTER TABLE starter_account_provisions RENAME TO hidden_account_provisions')
    http('/readyz', expected=503)
    http('/api/health')
    sql('ALTER TABLE hidden_account_provisions RENAME TO starter_account_provisions')
    http('/readyz')
    checks.append('audit permission fault rollback; physical store failure readiness503/liveness200')
    browser(BASE, 'source')
    ctl('audit-read', '-tenant', 'alpha', '-limit', '100')
    ctl('audit-read', '-global-audit', '-limit', '100')
    before = snapshot('starter_delivery')
    dump = run(['docker', 'exec', '-e', 'PGPASSWORD=owner-ci-only', PG, 'pg_dump', '-h', '127.0.0.1', '-U', OWNER, '-d', 'starter_delivery', '-Fc']).stdout
    (REPORT / 'synthetic-backup.dump').write_bytes(dump)
    run(['docker', 'exec', PG, 'createdb', '-U', 'starter', '-O', OWNER, 'starter_restored'])
    run(['docker', 'exec', '-i', '-e', 'PGPASSWORD=owner-ci-only', PG, 'pg_restore', '-h', '127.0.0.1', '-U', OWNER, '-d', 'starter_restored', '--exit-on-error'], data=dump)
    # pg_dump does not carry database-level TEMP ACL. Re-apply reviewed runtime ACL.
    grants('starter_restored')
    after = snapshot('starter_restored')
    assert before == after, 'restored data digests differ'
    ctl('check', db='starter_restored')
    restored = start(NAME_PREFIX+'-restored', BASE_PORT+1, 'starter_restored')
    restored_token = login(base=restored)
    assert http('/api/starter/tenants/alpha/attachments/' + attachment['id'] + '/content', token=restored_token, base=restored)[0] == payload
    restored_customer, _ = data('/api/starter/tenants/alpha/customers/' + customer['id'], token=restored_token, base=restored)
    assert restored_customer['phone'] == 'private-contact-ci'
    restored_delegate=login('delivery.delegate',restored)
    http('/api/starter/tenants/alpha/projects',token=restored_delegate,base=restored)
    restored_roles,_=data(access+'/roles',token=restored_token,base=restored)
    assert any(r['id']==created_role['id'] and r['permissions']==created_role['permissions'] for r in restored_roles['roles'])
    binding_change(restored_token,False,restored)
    http('/api/starter/tenants/alpha/projects',token=restored_delegate,base=restored,expected=403)
    browser(restored, 'restored')
    checks.append('pg_dump/restore full-row digests for '+str(len(before))+' stores including roles/profile/bindings/generation/audit details, offline checks, original credentials, local role revocation and exact blob download')
    # No cache-only revocation: second process over source DB must deny a blacklisted token.
    revoked_token = login()
    data('/api/starter/auth/logout', 'POST', token=revoked_token)
    http('/api/starter/me', token=revoked_token, expected=401)
    second = start(NAME_PREFIX+'-replica', BASE_PORT+2, 'starter_delivery')
    http('/api/starter/me', token=revoked_token, base=second, expected=401)
    checks.append('database logout revocation visible to fresh replica')
    logs = b''
    for name in containers:
        result = run(['docker', 'logs', name])
        logs += result.stdout + result.stderr
    for secret in [JWT, OBSERVE, PASSWORD, token, revoked_token, 'private-contact-ci', 'private-attachment-ci']:
        assert secret.encode() not in logs, 'runtime log redaction failed'
    (REPORT / 'runtime.jsonl').write_bytes(logs)
    report = {'format': 'starter-delivery-verification/v1', 'status': 'passed', 'checks': checks, 'readiness':{'command':'starterd in read-only container, user 65532:65532, host network','host':'127.0.0.1','ports':[BASE_PORT,BASE_PORT+1,BASE_PORT+2],'probeURLs':[f'http://127.0.0.1:{p}/readyz' for p in [BASE_PORT,BASE_PORT+1,BASE_PORT+2]],'expectedStatus':200},'sourceSnapshot': before, 'restoredSnapshot': after, 'backupSha256': hashlib.sha256(dump).hexdigest(), 'releaseManifestSha256': hashlib.sha256((OUT / 'manifest.json').read_bytes()).hexdigest(), 'limitations': ['synthetic isolated CI only', 'no real staging/production target', 'no capacity/availability guarantee']}
    (REPORT / 'report.json').write_text(json.dumps(report, indent=2) + '\n')
    print(json.dumps({'status': 'passed', 'checks': checks}, indent=2))

if __name__ == '__main__':
    try:
        main()
    finally:
        REPORT.mkdir(parents=True, exist_ok=True)
        for name in containers:
            result = run(['docker', 'logs', name], check=False)
            (REPORT / (name + '.log')).write_bytes(result.stdout + result.stderr)
            run(['docker', 'rm', '-f', name], check=False)
