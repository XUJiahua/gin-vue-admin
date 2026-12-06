import { reactive } from 'vue'
import request, { clientEvents } from '@/api/starter/client'
import { session } from './session'
export const application = reactive({ context: null, tenant: '', status: 'initial', error: '', location: '', dirty: false, tabs: [] })
let pending = null
let sequence = 0
export function tenantRange(context = application.context) {
  if (!context) return []
  return [...new Set([...context.memberships.filter((m) => [m.readScope, m.writeScope].some((s) => ['own', 'tenant'].includes(s))).map((m) => m.tenantId), ...context.capabilities.managedTenants])]
}
function validate(me, capabilities) {
  const subject = me?.principal?.subject
  const validTenant = (value) => typeof value === 'string' && value.length > 0 && value.length <= 100
  if (typeof subject !== 'string' || !subject.trim() || !Array.isArray(me.memberships) ||
    !Array.isArray(capabilities?.enabledModules) || !capabilities.enabledModules.every((id) => typeof id === 'string' && /^[a-z][a-z0-9]*$/.test(id)) ||
    !Array.isArray(capabilities.managedTenants) || !capabilities.managedTenants.every(validTenant) ||
    !['memberManagement', 'attachments', 'customers'].every((key) => typeof capabilities[key] === 'boolean')) throw Error('应用上下文版本不兼容')
  if (me.memberships.some((m) => !validTenant(m.tenantId) || !['none', 'own', 'tenant'].includes(m.readScope) || !['none', 'own', 'tenant'].includes(m.writeScope))) throw Error('应用上下文版本不兼容')
  return { ...me, capabilities }
}
export function clearContext() {
  sequence++; pending = null
  Object.assign(application, { context: null, tenant: '', status: 'initial', error: '', location: '', dirty: false, tabs: [] })
}
export function refreshContext() {
  if (session.reconcile()) clearContext()
  if (pending) return pending
  const stamp = session.capture(); const seq = ++sequence
  application.status = application.context ? 'refreshing' : 'loading'
  const promise = Promise.all([
    request({ url: '/starter/me', method: 'get', sessionOnly: true }),
    request({ url: '/starter/capabilities', method: 'get', sessionOnly: true })
  ]).then(([me, caps]) => {
    if (!session.sameSession(stamp) || seq !== sequence) return
    const context = validate(me.data, caps.data)
    const previous = application.context
    if (previous && previous.principal.subject !== context.principal.subject) {
      session.invalidate(stamp); clearContext(); throw Error('账号已变化，请重新确认登录')
    }
    // Confirmed permission changes remove protected state; network errors do not.
    const rank = { none: 0, own: 1, tenant: 2 }
    const oldMember = previous?.memberships.find((m) => m.tenantId === application.tenant)
    const newMember = context.memberships.find((m) => m.tenantId === application.tenant)
    const activeModule = application.location.split('?')[0].split('/')[2]
    const reduced = previous && (
      rank[newMember?.readScope || 'none'] < rank[oldMember?.readScope || 'none'] ||
      rank[newMember?.writeScope || 'none'] < rank[oldMember?.writeScope || 'none'] ||
      (previous.capabilities.managedTenants.includes(application.tenant) && !context.capabilities.managedTenants.includes(application.tenant)) ||
      (previous.capabilities.enabledModules.includes(activeModule) && !context.capabilities.enabledModules.includes(activeModule))
    )
    if (reduced) {
      session.changeView(); application.dirty = false
    }
    application.context = context; application.status = 'ready'; application.error = ''; session.confirm()
    return context
  }).catch((err) => {
    if (session.sameSession(stamp) && seq === sequence) { application.status = 'unavailable'; application.error = err.message || '上下文暂不可用' }
    throw err
  }).finally(() => { if (pending === promise) pending = null })
  pending = promise
  return promise
}
export function chooseTenant(route) {
  const range = tenantRange(); const subject = application.context?.principal.subject
  const hint = route.query.tenant
  const saved = subject && sessionStorage.getItem(`starter.tenant.${subject}`)
  return range.includes(hint) ? hint : range.includes(application.tenant) ? application.tenant : range.includes(saved) ? saved : range[0] || ''
}
export function commitNavigation(route, tenant) {
  if (application.location !== route.fullPath || application.tenant !== tenant) {
    session.changeView(); application.dirty = false
  }
  application.location = route.fullPath; application.tenant = tenant
  if (route.name !== 'StarterHome' && !application.tabs.some((item) => item.fullPath === route.fullPath)) {
    application.tabs.push({ fullPath: route.fullPath, title: route.meta.title })
  }
  if (application.context) sessionStorage.setItem(`starter.tenant.${application.context.principal.subject}`, tenant)
}

clientEvents.addEventListener('forbidden', () => { refreshContext().catch(() => {}) })
clientEvents.addEventListener('unavailable', () => {
  application.status = 'unavailable'
  application.error = '服务暂不可用，数据可能已过期。输入已保留，请刷新权限后再提交。'
})
