const entries = new Set(['dataReadable', 'dataCreatable', 'dataAccessible', 'manager', 'accessAdministration'])
const validPath = (path) => typeof path === 'string' && /^[a-z][a-z0-9-]*$/.test(path.split('/')[0]) && path.split('/').every((part) => /^[a-z][a-z0-9-]*$/.test(part) || /^:[a-z][A-Za-z0-9]*$/.test(part))
const icons = new Set(['Folder', 'Tickets', 'User', 'Paperclip', 'UserFilled', 'Box'])
export function defineModule(module) {
  if (!/^[a-z][a-z0-9]*$/.test(module.id) || !Array.isArray(module.pages)) throw Error('非法模块声明')
  for (const page of module.pages) {
    if (!validPath(page.path) || (page.hidden !== undefined && typeof page.hidden !== 'boolean') || !/^Starter[A-Za-z][A-Za-z0-9]*$/.test(page.name) || !page.title || !entries.has(page.entry) || !icons.has(page.icon) || typeof page.component !== 'function') throw Error('非法页面声明')
  }
  return module
}
export function collectPages(modules) {
  const ids = new Set(); const names = new Set(); const paths = new Set()
  return modules.flatMap((m) => {
    defineModule(m)
    if (ids.has(m.id)) throw Error('重复模块 ID'); ids.add(m.id)
    return m.pages.map((p) => {
      const pathKey = p.path.replace(/:[a-z][A-Za-z0-9]*/g, ':param')
      if (names.has(p.name) || paths.has(pathKey)) throw Error('重复页面 name/path')
      names.add(p.name); paths.add(pathKey)
      return { ...p, module: m.id }
    })
  }).sort((a, b) => a.order - b.order)
}
export function canEnter(page, context, tenant) {
  if (!context?.capabilities.enabledModules.includes(page.module)) return false
  const scope = context.capabilities.namespaces.find((n) => n.namespace.id === `tenant:${tenant}`)
  const actions = scope?.actions[page.module] || {}
  if (page.entry === 'accessAdministration') return context.capabilities.namespaces.some((n) => Object.keys(n.actions[`access${n.namespace.kind}`] || {}).length > 0)
  return ({ dataReadable: !!actions.read, dataCreatable: !!actions.create, dataAccessible: !!(actions.read || actions.create), manager: !!actions.read })[page.entry] === true
}

export const navigationPages = (pages, context, tenant) => pages.filter((page) => !page.hidden && canEnter(page, context, tenant))
