import { session } from './session'
import { ElMessageBox } from 'element-plus'
import { application, chooseTenant, commitNavigation, refreshContext } from './context'
import { pages } from './modules'
import { canEnter } from './modules/registry'
let navigationSeq = 0
const proposals = new WeakMap()
export const requestNavigation = (router, location) => router.push(location)
export function installApplicationNavigation(router) {
  router.beforeEach(async (to) => {
    if (!to.meta.starterBusiness && !application.location) return true
    const seq = ++navigationSeq
    if (application.dirty && to.fullPath !== application.location) {
      try { await ElMessageBox.confirm('尚有未保存修改，离开将丢失输入。', '离开页面', { confirmButtonText: '离开', cancelButtonText: '继续编辑', closeOnHashChange: false, type: 'warning' }) }
      catch { return false }
    }
    if (seq !== navigationSeq) return false
    if (!to.meta.starterBusiness) return true
    try { if (!application.context) await refreshContext() }
    catch { return session.state.status === 'expired' ? { name: 'Login', query: { redirect: to.fullPath } } : true } // Frame presents unavailable/retry, never half context.
    if (seq !== navigationSeq) return false
    const tenant = chooseTenant(to)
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
