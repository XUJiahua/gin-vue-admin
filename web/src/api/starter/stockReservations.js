import axios from 'axios'
import { useUserStore } from '@/pinia/modules/user'

// This page owns command errors inline: the shared client's global modal would
// cover the explicit refresh control after a 409.
async function request(config) {
  const response = await axios({
    baseURL: import.meta.env.VITE_BASE_API,
    timeout: 30000,
    headers: { 'x-token': useUserStore().token },
    ...config
  })
  return response.data
}

const base = (tenant) => `/starter/tenants/${encodeURIComponent(tenant)}`
export const listStockLots = (tenant, offset = 0, limit = 20) => request({
  url: `${base(tenant)}/stocklots`, method: 'get', params: { limit, offset }
})
export const listReservations = (tenant, offset = 0) => request({
  url: `${base(tenant)}/reservations`, method: 'get', params: { limit: 20, offset }
})
export const reserveStock = (tenant, lotId, quantity) => request({
  url: `${base(tenant)}/reservations`, method: 'post', data: { lotId, quantity }
})
export const transitionReservation = (tenant, row, action) => request({
  url: `${base(tenant)}/reservations/${encodeURIComponent(row.id)}/${action}`,
  method: 'post', data: { version: row.version }
})
