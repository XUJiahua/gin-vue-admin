import request from '@/api/starter/client'
const path = (tenant, id) => `/starter/tenants/${encodeURIComponent(tenant)}/customers${id ? '/' + encodeURIComponent(id) : ''}`
export const listCustomers = (tenant, offset = 0) => request({ url: path(tenant), method: 'get', params: { limit: 20, offset } })
export const createCustomer = (tenant, name, phone) => request({ url: path(tenant), method: 'post', data: { name, phone } })
export const updateCustomer = (tenant, row, name, phone) => request({ url: path(tenant, row.id), method: 'patch', data: { name, phone, version: row.version } })
export const deleteCustomer = (tenant, row) => request({ url: path(tenant, row.id), method: 'delete', data: { version: row.version } })
