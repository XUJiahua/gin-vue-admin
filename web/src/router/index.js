import { createRouter, createWebHashHistory } from 'vue-router'

const routes = [
  {
    path: '/starter/stock-reservations', name: 'StockReservations',
    component: () => import('@/view/starter/StockReservations.vue'),
    meta: { title: '库存预留', starterBusiness: true }
  },
  {
    path: '/starter/customers', name: 'StarterCustomers', component: () => import('@/view/starter/customers.vue'), meta: { title: '客户管理', starterBusiness: true }
  },
  {
    path: '/starter/attachments',
    name: 'StarterAttachments',
    meta: { title: '业务附件', starterBusiness: true },
    component: () => import('@/view/starter/attachments.vue')
  },
  {
    path: '/starter/members',
    name: 'StarterMembers',
    meta: { title: '成员管理', starterBusiness: true },
    component: () => import('@/view/starter/members.vue')
  },
  {
    path: '/starter/workorders',
    name: 'StarterWorkorders',
    meta: { title: '工单管理', starterBusiness: true },
    component: () => import('@/view/starter/generated/workorders.vue')
  },
  {
    path: '/starter/projects',
    name: 'StarterProjects',
    meta: { title: '项目管理', starterBusiness: true },
    component: () => import('@/view/starter/projects.vue')
  },
  {
    path: '/',
    redirect: import.meta.env.VITE_STARTER_ENTRY === '1' ? '/starter/projects' : '/login'
  },
  {
    path: '/init',
    name: 'Init',
    component: () => import('@/view/init/index.vue')
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/view/login/index.vue')
  },
  {
    path: '/scanUpload',
    name: 'ScanUpload',
    meta: {
      title: '扫码上传',
      client: true
    },
    component: () => import('@/view/example/upload/scanUpload.vue')
  },
  {
    path: '/:catchAll(.*)',
    meta: {
      closeTab: true
    },
    component: () => import('@/view/error/index.vue')
  },
]

const router = createRouter({
  history: createWebHashHistory(),
  routes
})

export default router
