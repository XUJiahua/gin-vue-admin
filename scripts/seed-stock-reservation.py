#!/usr/bin/env python3
"""Explicit operator-only offline lot creation. Never imported by the application.

Uses psql with a separately injected operator STARTER_DATABASE_DSN. Does not migrate,
grant permissions, create accounts, or change an existing lot on replay.
"""
import argparse
import os
import re
import subprocess
import uuid


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tenant', required=True)
    parser.add_argument('--owner', required=True)
    parser.add_argument('--sku', required=True)
    parser.add_argument('--available', required=True, type=int)
    parser.add_argument('--id', default=str(uuid.uuid4()))
    args = parser.parse_args()
    try:
        owner = uuid.UUID(args.owner.removeprefix('gva:'))
        lot = uuid.UUID(args.id)
    except ValueError:
        parser.error('canonical nonnil lot UUID and gva:UUID owner required')
    if (args.owner != 'gva:' + str(owner) or owner.int == 0
            or args.id != str(lot) or lot.int == 0
            or not re.fullmatch(r'[a-zA-Z0-9][a-zA-Z0-9_-]{0,99}', args.tenant)
            or not 0 <= args.available <= 9223372036854775807
            or not 1 <= len(args.sku) <= 200):
        parser.error('invalid tenant, owner, id, SKU or available quantity')
    dsn = os.environ.get('STARTER_DATABASE_DSN')
    if not dsn:
        parser.error('operator must explicitly set STARTER_DATABASE_DSN')
    # The DSN is passed through the environment, never argv or logs. psql quotes
    # variables as SQL literals; membership/account ownership is verified in SQL.
    env = dict(os.environ, PGDATABASE=dsn)
    sql = """BEGIN;
CREATE TEMP TABLE seed_stock_guard (ok INTEGER CHECK (ok = 1)) ON COMMIT DROP;
INSERT INTO seed_stock_guard SELECT CASE WHEN EXISTS (
 SELECT 1 FROM starter_memberships m JOIN sys_users u
 ON m.subject = 'gva:' || CAST(u.uuid AS TEXT)
 WHERE m.tenant_id = :'tenant' AND m.subject = :'owner'
 AND u.enable = 1 AND u.deleted_at IS NULL) THEN 1 ELSE 0 END;
INSERT INTO starter_stocklots (id,tenant_id,owner_id,sku,available,version)
VALUES (:'id', :'tenant', :'owner', :'sku', :'available', 1);
COMMIT;
"""
    command = ['psql', '-X', '-q', '-v', 'ON_ERROR_STOP=1']
    for key in ('tenant', 'owner', 'sku', 'available', 'id'):
        command += ['-v', f'{key}={getattr(args, key)}']
    result = subprocess.run(command, input=sql, text=True, env=env, capture_output=True)
    if result.returncode:
        raise SystemExit('seed failed; transaction rolled back (check schema, ownership, privileges and duplicate ID)')
    print(args.id)


if __name__ == '__main__':
    main()
