import { pages } from '@/starter/modules'
import { createRouter, createWebHashHistory } from 'vue-router'

const routes = [
  {
    path: '/starter', component: () => import('@/view/layout/application.vue'), meta: { starterBusiness: true },
    children: [
      { path: '', name: 'StarterHome', component: () => import('@/view/starter/home.vue'), meta: { title: '工作台' } },
      ...pages.map((page) => ({ path: page.path, name: page.name, component: page.component, meta: { title: page.title } })),
      { path: ':unknown(.*)', name: 'StarterNotFound', component: () => import('@/view/starter/home.vue'), meta: { title: '页面不存在' } }
    ]
  },
  {
    path: '/',
    redirect: import.meta.env.VITE_STARTER_ENTRY === '1' ? '/starter' : '/login'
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
