const entries = new Set(['dataReadable', 'dataCreatable', 'dataAccessible', 'manager'])
const icons = new Set(['Folder', 'Tickets', 'User', 'Paperclip', 'UserFilled', 'Box'])
export function defineModule(module) {
  if (!/^[a-z][a-z0-9]*$/.test(module.id) || !Array.isArray(module.pages)) throw Error('非法模块声明')
  for (const page of module.pages) {
    if (!/^[a-z][a-z0-9-]*$/.test(page.path) || !/^Starter[A-Za-z][A-Za-z0-9]*$/.test(page.name) || !page.title || !entries.has(page.entry) || !icons.has(page.icon) || typeof page.component !== 'function') throw Error('非法页面声明')
  }
  return module
}
export function collectPages(modules) {
  const ids = new Set(); const names = new Set(); const paths = new Set()
  return modules.flatMap((m) => {
    defineModule(m)
    if (ids.has(m.id)) throw Error('重复模块 ID'); ids.add(m.id)
    return m.pages.map((p) => {
      if (names.has(p.name) || paths.has(p.path)) throw Error('重复页面 name/path')
      names.add(p.name); paths.add(p.path)
      return { ...p, module: m.id }
    })
  }).sort((a, b) => a.order - b.order)
}
export function canEnter(page, context, tenant) {
  if (!context?.capabilities.enabledModules.includes(page.module)) return false
  const member = context.memberships.find((m) => m.tenantId === tenant)
  const readable = ['own', 'tenant'].includes(member?.readScope)
  const creatable = ['own', 'tenant'].includes(member?.writeScope)
  return ({ dataReadable: readable, dataCreatable: creatable, dataAccessible: readable || creatable,
    manager: context.capabilities.managedTenants.includes(tenant) })[page.entry] === true
}
