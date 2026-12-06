import request from '@/api/starter/client'
import { projectsPath } from './paths'

export const getMemberships = () => request({ url: '/starter/me', method: 'get', sessionOnly: true })
export const listProjects = (tenant, offset = 0) => request({
  url: projectsPath(tenant), method: 'get', params: { limit: 20, offset }
})
export const createProject = (tenant, title) => request({
  url: projectsPath(tenant), method: 'post', data: { title }
})
export const updateProject = (tenant, project, title) => request({
  url: projectsPath(tenant, project.id), method: 'patch', data: { title, version: project.version }
})
export const deleteProject = (tenant, project) => request({
  url: projectsPath(tenant, project.id), method: 'delete', data: { version: project.version }
})
