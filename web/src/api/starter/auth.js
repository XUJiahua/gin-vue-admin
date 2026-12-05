import request from '@/utils/request'

export const getStarterProviders = () => request({
  url: '/starter/auth/providers', method: 'get', donNotShowLoading: true
})
export const getStarterSession = () => request({
  url: '/starter/auth/session', method: 'get', donNotShowLoading: true
})
export const endStarterSession = () => request({
  url: '/starter/auth/logout', method: 'post'
})
