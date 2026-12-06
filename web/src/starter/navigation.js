import { session } from './session'
import { ElMessageBox } from 'element-plus'
import { application, chooseTenant, commitNavigation, refreshContext } from './context'
import { pages } from './modules'
import { canEnter } from './modules/registry'
let navigationSeq = 0
let confirmation = null
let cancelConfirmation = null
const proposals = new WeakMap()
export const requestNavigation = (router, location) => router.push(location)
function confirmNavigation() {
  if (confirmation) return confirmation
  const pending = Promise.race([
    ElMessageBox.confirm('尚有未保存修改，离开将丢失输入。', '离开页面', { confirmButtonText: '离开', cancelButtonText: '继续编辑', closeOnHashChange: false, type: 'warning' }),
    new Promise((_, reject) => { cancelConfirmation = () => reject(new Error('视图已失效')) })
  ]).finally(() => { if (confirmation === pending) { confirmation = null; cancelConfirmation = null } })
  confirmation = pending
  return pending
}
export function cancelNavigationConfirmation() {
  if (cancelConfirmation) { navigationSeq++; cancelConfirmation() }
  confirmation = null; cancelConfirmation = null
  ElMessageBox.close()
}
export function installApplicationNavigation(router) {
  router.beforeEach(async (to) => {
    if (!to.meta.starterBusiness && !application.location) return true
    const seq = ++navigationSeq
    if (to.meta.starterBusiness && (!application.context || session.state.status !== 'ready')) {
      try { await refreshContext() }
      catch { return session.state.status === 'expired' ? { name: 'Login', query: { redirect: to.fullPath } } : true }
    }
    const tenant = to.meta.starterBusiness ? chooseTenant(to) : ''
    if (to.meta.starterBusiness && to.query.tenant !== undefined && to.query.tenant !== tenant) {
      return { path: to.path, query: { ...to.query, tenant: tenant || undefined }, replace: true }
    }
    const page = pages.find((p) => p.name === to.name)
    if (page && application.location && tenant !== application.tenant && !canEnter(page, application.context, tenant)) {
      return { path: '/starter', query: { tenant } }
    }
    if (application.dirty && to.fullPath !== application.location) {
      try { await confirmNavigation() }
      catch { return false }
    }
    if (seq !== navigationSeq) return false
    if (!to.meta.starterBusiness) return true
    proposals.set(to, tenant)
    return true
  })
  router.afterEach((to, from, failure) => {
    if (!failure && to.meta.starterBusiness) commitNavigation(to, proposals.get(to) ?? chooseTenant(to))
  })
}
export function pageStatus(route) {
  const page = pages.find((p) => p.name === route.name)
  if (!page) return route.name === 'StarterHome' ? '' : '404：页面不存在'
  if (!application.context?.capabilities.enabledModules.includes(page.module)) return '此模块尚未启用'
  return canEnter(page, application.context, application.tenant) ? '' : '403：没有此租户的页面访问权限'
}

export async function closeApplicationTab(router, tab) {
  if (tab.fullPath === router.currentRoute.value.fullPath) {
    const next = application.tabs.find((item) => item.fullPath !== tab.fullPath)
    const location = next?.fullPath || { path: '/starter', query: { tenant: application.tenant } }
    const failure = await requestNavigation(router, location)
    if (failure) return
  }
  application.tabs = application.tabs.filter((item) => item.fullPath !== tab.fullPath)
}
