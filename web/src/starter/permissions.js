import { application } from './context'
export function namespaceCapability(tenant = application.tenant, context = application.context) {
  const id = tenant ? `tenant:${tenant}` : 'platform'
  return context?.capabilities.namespaces.find((entry) => entry.namespace.id === id)
}
export function actionScope(module, action, tenant = application.tenant, context = application.context) {
  return namespaceCapability(tenant, context)?.actions[module]?.[action] || 'none'
}
export function canAct(module, action, row, tenant = application.tenant, context = application.context) {
  const scope = actionScope(module, action, tenant, context)
  return scope === 'tenant' || (scope === 'own' && (!row || row.ownerId === context?.principal.subject))
}
