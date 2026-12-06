import request from '@/api/starter/client'
const path = (tenant, id) => `/starter/tenants/${encodeURIComponent(tenant)}/attachments${id ? '/' + encodeURIComponent(id) : ''}`
export const listAttachments = (tenant, offset = 0) => request({ url: path(tenant), method: 'get', params: { limit: 20, offset } })
export const uploadAttachment = (tenant, file) => {
  const data = new FormData()
  data.append('file', file)
  return request({ url: path(tenant), method: 'post', data, headers: { 'Content-Type': undefined } })
}
export const downloadAttachment = (tenant, row) => request({ url: path(tenant, row.id) + '/content', method: 'get', responseType: 'blob' })
export const renameAttachment = (tenant, row, name) => request({ url: path(tenant, row.id), method: 'patch', data: { name, version: row.version } })
export const deleteAttachment = (tenant, row) => request({ url: path(tenant, row.id), method: 'delete', data: { version: row.version } })
