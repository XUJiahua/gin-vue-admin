import workorders from './workorders'
import { collectPages, defineModule } from './registry'
export const pages = collectPages([
  defineModule({ id: 'projects', pages: [{ name: 'StarterProjects', path: 'projects', title: '项目管理', icon: 'Folder', order: 10, entry: 'dataAccessible', component: () => import('@/view/starter/projects.vue') }] }),
  defineModule({ ...workorders, pages: workorders.pages.map((page) => page.path === 'workorders' ? { ...page, component: () => import('@/view/starter/workorders.vue') } : page) }),
  defineModule({ id: 'customers', pages: [{ name: 'StarterCustomers', path: 'customers', title: '客户管理', icon: 'User', order: 30, entry: 'dataAccessible', component: () => import('@/view/starter/customers.vue') }] }),
  defineModule({ id: 'attachments', pages: [{ name: 'StarterAttachments', path: 'attachments', title: '业务附件', icon: 'Paperclip', order: 40, entry: 'dataAccessible', component: () => import('@/view/starter/attachments.vue') }] }),
  defineModule({ id: 'access', pages: [{ name: 'StarterAccess', path: 'access', title: '角色与授权', icon: 'UserFilled', order: 60, entry: 'accessAdministration', component: () => import('@/view/starter/access/index.vue') }] }),
  defineModule({ id: 'members', pages: [{ name: 'StarterMembers', path: 'members', title: '成员管理', icon: 'UserFilled', order: 50, entry: 'manager', component: () => import('@/view/starter/members.vue') }] })
])
