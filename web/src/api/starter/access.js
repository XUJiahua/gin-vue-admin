import request from './client'
const path = (tenant) => tenant ? `/starter/tenants/${encodeURIComponent(tenant)}/access` : '/starter/access/platform'
export const listRoles = (tenant) => request({ url: `${path(tenant)}/roles` })
export const listBindings = (tenant, subject) => request({ url: `${path(tenant)}/bindings`, params: { subject } })
export const assignableSubjects = (tenant, roleId, offset = 0) => request({ url: `${path(tenant)}/assignable-subjects`, params: { roleId, limit: 20, offset } })
export const preview = (tenant, input) => request({ url: `${path(tenant)}/${input.kind === 'role' ? 'roles' : 'bindings'}/preview`, method: 'post', data: input })
export function apply(tenant, input) {
  if (input.kind === 'bindings') return request({ url: `${path(tenant)}/bindings`, method: 'put', data: input })
  const role = input.role
  return request({ url: `${path(tenant)}/roles${role.id ? '/' + encodeURIComponent(role.id) : ''}`, method: role.id ? role.deleted ? 'delete' : 'patch' : 'post', data: input })
}
