import { test, expect } from '@playwright/test'
import { mkdir } from 'node:fs/promises'
const member = 'gva:00000000-0000-0000-0000-000000000010'
const base = '/api/starter/tenants/alpha/access'
async function signIn(page, username = 'alice') {
  await page.goto('/#/starter/projects')
  await expect(page).toHaveURL(/#\/login/)
  await page.getByPlaceholder('请输入用户名').fill(username)
  await page.getByPlaceholder('请输入密码', { exact: true }).fill('starter-e2e-password')
  await page.getByRole('button', { name: /登\s*录/ }).click()
  await expect(page.getByRole('heading', { name: '项目管理' })).toBeVisible()
}
async function accessPage(page) {
  await page.getByRole('navigation', { name: '业务导航' }).getByRole('link', { name: '角色与授权', exact: true }).click()
  await expect(page.getByRole('table').getByRole('columnheader', { name: '角色', exact: true })).toBeVisible()
}
async function applyPreview(page) {
  const preview = page.getByRole('region', { name: '授权变更预览' })
  await expect(preview).toBeVisible()
  await preview.getByRole('checkbox', { name: '我已核对完整角色与持有人影响' }).check()
  await preview.getByRole('button', { name: '确认应用授权', exact: true }).click()
  await expect(page.getByRole('status').filter({ hasText: '授权已保存' })).toBeVisible()
}
async function chooseMemberScope(page, label) {
  const control = page.getByRole('dialog').getByRole('combobox', { name: label })
  await control.press('Enter')
  const id = await control.getAttribute('aria-controls')
  await page.locator(`[id="${id}"]`).getByRole('option', { name: '本人数据', exact: true }).click()
}
async function memberBinding(page) {
  await page.getByRole('combobox', { name: '管理视图' }).selectOption('bindings')
  await page.getByRole('textbox', { name: '已有账号标识' }).fill(member)
  await page.getByRole('button', { name: '查看当前绑定' }).click()
  await expect(page.getByRole('group', { name: `${member} 的角色` })).toBeVisible()
}

test('real role matrix, first member, explicit binding and immediate revocation constrain business APIs', async ({ page, browser }) => {
  await signIn(page)
  await accessPage(page)
  await page.getByRole('button', { name: '创建业务角色', exact: true }).click()
  await page.getByRole('textbox', { name: '角色名称', exact: true }).fill('Browser project owners')
  for (const action of ['read', 'create', 'update', 'delete']) await page.getByRole('combobox', { name: `projects.${action}`, exact: true }).selectOption('own')
  await page.getByRole('button', { name: '预览角色变更' }).click()
  await applyPreview(page)
  await expect(page.getByRole('rowheader', { name: 'Browser project owners', exact: true })).toBeVisible()
  const actorHeaders = { 'x-token': await page.evaluate(() => localStorage.getItem('token')) }
  const actor = (await (await page.request.get('/api/starter/me', { headers: actorHeaders })).json()).data.principal.subject
  const roles = (await (await page.request.get(base + '/roles', { headers: actorHeaders })).json()).data
  const ownSet = (await (await page.request.get(base + '/bindings', { headers: actorHeaders, params: { subject: actor } })).json()).data
  const selfGrant = { kind: 'bindings', expectedRevision: roles.namespace.revision, bindings: { subject: actor, setHash: ownSet.setHash, items: [...ownSet.bindings.map((b) => ({ roleId: b.roleId, enabled: b.enabled })), { roleId: roles.roles.find((r) => r.name === 'Browser project owners').id, enabled: true }] } }
  expect((await page.request.post(base + '/bindings/preview', { headers: actorHeaders, data: selfGrant })).status()).toBe(403)
  await page.getByRole('navigation', { name: '业务导航' }).getByRole('link', { name: '成员管理', exact: true }).click()
  await page.getByRole('button', { name: '添加成员' }).click()
  await page.getByRole('dialog').getByRole('textbox', { name: '账号标识' }).fill(member)
  await chooseMemberScope(page, '写入范围')
  await page.getByRole('dialog').getByRole('checkbox', { name: '我确认本次变更影响该租户所有业务模块' }).check()
  await page.getByRole('dialog').getByRole('button', { name: '保存', exact: true }).click()
  await expect(page.getByRole('dialog')).toBeHidden()
  const login = await page.request.post('/api/base/login', { data: { username: 'newmember', password: 'starter-e2e-password' } })
  const logged = await login.json(); expect(logged.code).toBe(0)
  const headers = { 'x-token': logged.data.token }
  expect((await page.request.get('/api/starter/tenants/alpha/projects', { headers })).status()).toBe(403)
  await accessPage(page)
  await memberBinding(page)
  await page.getByRole('checkbox', { name: 'Browser project owners', exact: true }).check()
  await page.getByRole('button', { name: '预览绑定变更' }).click()
  await applyPreview(page)
  const peerContext = await browser.newContext(), peer = await peerContext.newPage()
  await peer.addInitScript((token) => localStorage.setItem('token', token), logged.data.token)
  await peer.goto('/#/starter/projects')
  await expect(peer.getByText('暂无可访问的项目')).toBeVisible()
  await expect(peer.getByText('Bob private')).toHaveCount(0)
  await expect(peer.getByRole('link', { name: '角色与授权', exact: true })).toHaveCount(0)
  await peer.getByRole('button', { name: '新建项目' }).click()
  await peer.getByRole('dialog').getByRole('textbox').fill('Explicit role project')
  await peer.getByRole('dialog').getByRole('button', { name: '确定', exact: true }).click()
  await expect(peer.getByRole('cell', { name: 'Explicit role project', exact: true })).toBeVisible()
  await memberBinding(page)
  await page.getByRole('checkbox', { name: 'Browser project owners', exact: true }).uncheck()
  await page.getByRole('button', { name: '预览绑定变更' }).click()
  await applyPreview(page)
  expect((await peer.request.get('/api/starter/tenants/alpha/projects', { headers })).status()).toBe(403)
  expect((await peer.request.post('/api/starter/tenants/alpha/projects', { headers, data: { title: 'revoked must not write' } })).status()).toBe(403)
  await peer.getByRole('button', { name: '刷新权限', exact: true }).click()
  await expect(peer.getByText('403：没有此租户的页面访问权限')).toBeVisible()
  await peerContext.close()
})

test('platform management works without a tenant, fixed profiles are read-only and self assignment is denied', async ({ page }) => {
  await signIn(page, 'operator')
  await expect(page.getByText('403：没有此租户的页面访问权限')).toBeVisible()
  await accessPage(page)
  await expect(page.getByRole('combobox', { name: '授权作用域' })).toHaveValue('platform')
  await expect(page.getByRole('navigation', { name: '业务导航' }).getByRole('link', { name: '项目管理', exact: true })).toHaveCount(0)
  await page.getByRole('button', { name: '查看矩阵' }).first().click()
  await expect(page.getByRole('textbox', { name: '角色名称', exact: true })).toBeDisabled()
  await expect(page.getByRole('combobox', { name: 'access.platform.roles.write', exact: true })).toBeDisabled()
  await page.getByRole('button', { name: '关闭矩阵' }).click()
  const token = await page.evaluate(() => localStorage.getItem('token'))
  const headers = { 'x-token': token }
  const me = (await (await page.request.get('/api/starter/me', { headers })).json()).data
  expect(me.memberships).toEqual([])
  const data = (await (await page.request.get('/api/starter/access/platform/roles', { headers })).json()).data
  const role = data.roles.find((r) => r.administrative)
  const bindings = (await (await page.request.get('/api/starter/access/platform/bindings', { headers, params: { subject: me.principal.subject } })).json()).data
  const existing = bindings.bindings.find((b) => b.roleId === role.id)
  expect(existing.enabled).toBe(true)
  const foreign = await page.request.get(base + '/roles', { headers }); expect(foreign.status()).toBe(403)
  // Credential policy is per group: a local cookie alone never enters access administration.
  const ambient = await page.request.get('/api/starter/access/platform/roles', { headers: { Cookie: `x-token=${token}` } })
  expect(ambient.status()).toBe(401)
})

test('stale preview retains editor; matrix remains keyboard accessible at a narrow viewport', async ({ page }) => {
  await signIn(page)
  await accessPage(page)
  const headers = { 'x-token': await page.evaluate(() => localStorage.getItem('token')) }
  await page.getByRole('button', { name: '创建业务角色' }).click()
  await page.getByRole('textbox', { name: '角色名称', exact: true }).fill('Stale retained draft')
  await page.getByRole('combobox', { name: 'projects.read', exact: true }).selectOption('own')
  await page.getByRole('button', { name: '预览角色变更' }).click()
  const list = (await (await page.request.get(base + '/roles', { headers })).json()).data
  const input = { kind: 'role', expectedRevision: list.namespace.revision, role: { name: 'Concurrent approved role', description: '', enabled: true, deleted: false, administrative: false, version: 0, permissions: { 'projects.read': 'own' } } }
  const preview = await page.request.post(base + '/roles/preview', { headers, data: input }); expect(preview.status()).toBe(200)
  input.previewHash = (await preview.json()).data.previewHash
  expect((await page.request.post(base + '/roles', { headers, data: input })).status()).toBe(200)
  const section = page.getByRole('region', { name: '授权变更预览' })
  await section.getByRole('checkbox').check()
  const failed = page.waitForResponse((response) => response.url().endsWith('/access/roles') && response.request().method() === 'POST')
  await section.getByRole('button', { name: '确认应用授权' }).click()
  expect((await failed).status()).toBe(409)
  await expect(page.getByRole('textbox', { name: '角色名称', exact: true })).toHaveValue('Stale retained draft')
  await expect(page.getByText('版本已变化。输入已保留，请刷新并重新确认后操作。')).toBeVisible()
  await page.setViewportSize({ width: 390, height: 844 })
  const matrix = page.getByRole('region', { name: '角色权限矩阵', exact: true })
  await matrix.focus(); await expect(matrix).toBeFocused()
  await expect(page.getByRole('columnheader', { name: '业务权限', exact: true })).toBeVisible()
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
  const directory = process.env.STARTER_UI_EVIDENCE_DIR
  if (directory) { await mkdir(directory, { recursive: true }); await page.screenshot({ path: `${directory}/roles-390.png`, fullPage: true, animations: 'disabled' }) }
})

test('zero-data member can administer roles and members without receiving business actions', async ({ page }) => {
  await signIn(page, 'manager')
  await expect(page.getByText('403：没有此租户的页面访问权限')).toBeVisible()
  const nav = page.getByRole('navigation', { name: '业务导航' })
  await expect(nav.getByRole('link', { name: '项目管理', exact: true })).toHaveCount(0)
  await nav.getByRole('link', { name: '成员管理', exact: true }).click()
  await expect(page.getByRole('button', { name: '添加成员' })).toBeEnabled()
  await accessPage(page)
  await expect(page.getByRole('button', { name: '创建业务角色' })).toBeEnabled()
  const headers = { 'x-token': await page.evaluate(() => localStorage.getItem('token')) }
  const caps = (await (await page.request.get('/api/starter/capabilities', { headers })).json()).data
  const scope = caps.namespaces.find((n) => n.namespace.id === 'tenant:alpha')
  expect(scope.membership).toMatchObject({ enabled: true, readScope: 'none', writeScope: 'none' })
  expect(scope.actions.projects).toBeUndefined()
  expect(scope.actions.members.manage).toBe('tenant')
  expect((await page.request.get('/api/starter/tenants/alpha/projects', { headers })).status()).toBe(403)
})
