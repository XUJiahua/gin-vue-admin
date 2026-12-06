"""Finite reviewed plans for disposable acceptance fixtures, never production startup.

Callers supply explicit account subjects, tenants and installed module keys. This
module does not connect to a database, allocate permissions implicitly or inspect
external roles. Resulting ordinary JSON is checked/applied by the real operator CLI.
"""
import hashlib
import uuid

EMPTY_SET = hashlib.sha256(b'[]').hexdigest()
CORE_MODULES = ['projects', 'workorders', 'customers', 'attachments']

def role_id(tenant, label):
    return str(uuid.uuid5(uuid.NAMESPACE_URL, 'starter-disposable:' + tenant + ':' + label))

def business_permissions(modules, read, write):
    grants = {}
    for module in modules:
        if read != 'none': grants[module + '.read'] = read
        if write != 'none':
            grants[module + '.create'] = 'own'
            if read != 'none':
                grants[module + '.update'] = write
                grants[module + '.delete'] = write
    return grants

def bootstrap_plan(tenant, administrator, members, modules, *, manager_subjects=()):
    """members are explicit {subject,readScope,writeScope} dictionaries."""
    kind = 'tenant' if tenant else 'platform'
    admin = role_id(tenant, 'administrative')
    permissions = {f'access.{kind}.{entity}.{verb}': kind for entity in ['roles', 'bindings'] for verb in ['read', 'write']}
    if tenant: permissions.update({'members.read': 'tenant', 'members.manage': 'tenant'})
    plan = {'format': 'starter-access-plan/v1', 'tenant': tenant, 'expectedRevision': 0, 'bootstrap': True,
            'members': [], 'roles': [{'id': admin, 'name': 'Explicit fixture administrators', 'description': 'Offline reviewed administrative profile', 'administrative': True, 'enabled': True, 'version': 0, 'permissions': permissions}],
            'profiles': [{'roleId': admin, 'version': 0, 'grants': business_permissions(modules, 'tenant', 'tenant') if tenant else {}, 'administrativeRoles': [admin], 'canEditRoles': True, 'canBindRoles': True, 'membershipRead': 'tenant' if tenant else 'none', 'membershipWrite': 'tenant' if tenant else 'none'}],
            'bindings': [{'subject': administrator, 'setHash': EMPTY_SET, 'items': [{'roleId': admin, 'enabled': True}]}], 'managers': []}
    if not tenant: return plan
    plan['members'].append({'subject': administrator, 'enabled': True, 'readScope': 'none', 'writeScope': 'none', 'version': 0})
    plan['managers'].append({'subject': administrator, 'enabled': True})
    for member in members:
        subject = member['subject']
        if subject != administrator: plan['members'].append({**member, 'enabled': True, 'version': 0})
        grants = business_permissions(modules, member['readScope'], member['writeScope'])
        if grants:
            role = role_id(tenant, subject)
            plan['roles'].append({'id': role, 'name': 'Business ' + subject, 'description': 'Explicit current fixture permissions', 'administrative': False, 'enabled': True, 'version': 0, 'permissions': grants})
            plan['bindings'].append({'subject': subject, 'setHash': EMPTY_SET, 'items': [{'roleId': role, 'enabled': True}]})
    for subject in manager_subjects:
        if subject == administrator: continue
        binding = next((b for b in plan['bindings'] if b['subject'] == subject), None)
        if binding is None:
            binding = {'subject': subject, 'setHash': EMPTY_SET, 'items': []}
            plan['bindings'].append(binding)
        binding['items'].append({'roleId': admin, 'enabled': True})
        plan['managers'].append({'subject': subject, 'enabled': True})
    return plan
