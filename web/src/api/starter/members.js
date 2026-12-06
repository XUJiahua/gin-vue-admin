import request from '@/api/starter/client'
const path = (tenant, subject) => `/starter/tenants/${encodeURIComponent(tenant)}/members${subject ? '/' + encodeURIComponent(subject) : ''}`
export const getMemberCapabilities = () => request({ url: '/starter/capabilities', method: 'get', sessionOnly: true })
export const listMembers = (tenant, offset = 0) => request({ url: path(tenant), method: 'get', params: { limit: 20, offset } })
export const createMember = (tenant, subject, values) => request({ url: path(tenant), method: 'post', data: { subject, ...values } })
export const updateMember = (tenant, row, values) => request({ url: path(tenant, row.subject), method: 'patch', data: { ...values, version: row.version } })
export const revokeMember = (tenant, row, ackSharedPolicy) => request({ url: path(tenant, row.subject), method: 'delete', data: { version: row.version, ackSharedPolicy } })
