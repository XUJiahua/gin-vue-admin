import { test, expect } from '@playwright/test'
const target = 'gva:00000000-0000-0000-0000-000000000010'
const confirmation = '我确认本次变更影响该租户所有业务模块'
async function signIn(page, username = 'alice') {
  await page.goto('/#/starter/projects')
  await expect(page).toHaveURL(/#\/login/)
  await page.getByPlaceholder('请输入用户名').fill(username)
  await page.getByPlaceholder('请输入密码', { exact: true }).fill('starter-e2e-password')
  await page.getByRole('button', { name: /登\s*录/ }).click()
  await expect(page.getByRole('heading', { name: '项目管理' })).toBeVisible()
}
const memberRow = (page) => page.getByRole('row').filter({ has: page.getByRole('cell', { name: target, exact: true }) })
async function acknowledge(page) { await page.getByRole('dialog').getByText(confirmation, { exact: true }).click() }
async function choose(page, field, value) {
  const control = page.getByRole('dialog').getByRole('combobox', { name: field })
  await control.press('Enter')
  const listboxId = await control.getAttribute('aria-controls')
  expect(listboxId).toBeTruthy()
  await page.locator(`[id="${listboxId}"]`).getByRole('option', { name: value, exact: true }).click()
  await expect(control).toHaveAttribute('aria-expanded', 'false')
}
async function save(page) {
  await page.getByRole('dialog').getByRole('button', { name: '保存', exact: true }).click()
  await expect(page.getByRole('dialog')).not.toBeVisible()
}
async function token(page) { return page.evaluate(() => localStorage.getItem('token')) }
async function assignBusinessRole(page, headers, reauthorize = false) {
  const endpoint = '/api/starter/tenants/alpha/access'
  const roles = (await (await page.request.get(endpoint + '/roles', { headers })).json()).data
  const role = roles.roles.find((r) => r.name === 'Fixture explicit data permissions')
  const set = (await (await page.request.get(endpoint + '/bindings', { headers, params: { subject: target } })).json()).data
  const items = set.bindings.filter((b) => b.roleId !== role.id).map((b) => ({ roleId: b.roleId, enabled: b.enabled }))
  items.push({ roleId: role.id, enabled: true, reauthorize })
  const data = { kind: 'bindings', expectedRevision: roles.namespace.revision, bindings: { subject: target, setHash: set.setHash, items } }
  const preview = await page.request.post(endpoint + '/bindings/preview', { headers, data }); expect(preview.status()).toBe(200)
  data.previewHash = (await preview.json()).data.previewHash
  expect((await page.request.put(endpoint + '/bindings', { headers, data })).status()).toBe(200)
}


test('manager creates and re-enables membership; only explicit current-generation roles allow business access', async ({ page, request }) => {
  await signIn(page)
  await page.getByRole('link', { name: '成员管理', exact: true }).click()
  await expect(page.getByRole('heading', { name: '成员管理' })).toBeVisible()
  await expect(page.getByRole('combobox', { name: '当前租户' })).toBeVisible()
  const headers = { 'x-token': await token(page) }
  expect((await page.request.get('/api/starter/tenants/beta/members', { headers })).status()).toBe(403)
  await page.getByRole('button', { name: '添加成员' }).click()
  await page.getByRole('dialog').getByRole('textbox', { name: '账号标识' }).fill(target)
  await expect(page.getByRole('dialog').getByRole('button', { name: '保存', exact: true })).toBeDisabled()
  await acknowledge(page)
  await save(page)
  await expect(memberRow(page)).toBeVisible()
  const login = await request.post('http://127.0.0.1:18888/base/login', { data: { username: 'newmember', password: 'starter-e2e-password' } })
  const logged = await login.json()
  expect(logged.code).toBe(0)
  const targetHeaders = { 'x-token': logged.data.token }
  expect((await request.get('http://127.0.0.1:18888/starter/tenants/alpha/projects', { headers: targetHeaders })).status()).toBe(403)
  await assignBusinessRole(page, headers)
  expect((await request.get('http://127.0.0.1:18888/starter/tenants/alpha/projects', { headers: targetHeaders })).status()).toBe(200)
  expect((await request.post('http://127.0.0.1:18888/starter/tenants/alpha/projects', { headers: targetHeaders, data: { title: 'readonly denied' } })).status()).toBe(403)
  await memberRow(page).getByRole('button', { name: '编辑', exact: true }).click()
  await choose(page, '读取范围', '本租户数据')
  await acknowledge(page)
  await save(page)
  await expect(memberRow(page).getByRole('cell', { name: '本租户数据', exact: true })).toBeVisible()
  await memberRow(page).getByRole('button', { name: '撤销', exact: true }).click()
  await acknowledge(page)
  await page.getByRole('dialog').getByRole('button', { name: '确认撤销', exact: true }).click()
  await expect(page.getByRole('dialog')).not.toBeVisible()
  await expect(memberRow(page).getByRole('cell', { name: '已撤销', exact: true })).toBeVisible()
  for (const module of ['projects', 'workorders']) {
    expect((await request.get(`http://127.0.0.1:18888/starter/tenants/alpha/${module}`, { headers: targetHeaders })).status()).toBe(403)
  }
  await memberRow(page).getByRole('button', { name: '编辑', exact: true }).click()
  await choose(page, '读取范围', '本人数据')
  await page.getByRole('dialog').getByRole('switch', { name: '启用成员' }).click()
  await choose(page, '写入范围', '本人数据')
  await acknowledge(page)
  await save(page)
  expect((await request.get('http://127.0.0.1:18888/starter/tenants/alpha/projects', { headers: targetHeaders })).status()).toBe(403)
  await assignBusinessRole(page, headers, true)
  const created = await request.post('http://127.0.0.1:18888/starter/tenants/alpha/projects', { headers: targetHeaders, data: { title: 'Restored member project' } })
  expect(created.status()).toBe(200)
  expect((await created.json()).code).toBe(0)
})
for (const username of ['reader', 'operator']) {
  test(`${username} has no implicit member-manager capability`, async ({ page }) => {
    await signIn(page, username)
    await expect(page.getByRole('link', { name: '成员管理', exact: true })).toHaveCount(0)
    await page.goto('/#/starter/members')
    await expect(page.getByText('403：没有此租户的页面访问权限')).toBeVisible()
    const headers = { 'x-token': await token(page) }
    expect((await page.request.get('/api/starter/tenants/alpha/members', { headers })).status()).toBe(403)
    await expect(page.getByRole('button', { name: '添加成员' })).toHaveCount(0)
  })
}
test('stale member editor refreshes and never overwrites a newer grant', async ({ page }) => {
  await signIn(page)
  await page.getByRole('link', { name: '成员管理', exact: true }).click()
  const headers = { 'x-token': await token(page) }
  let current = (await (await page.request.get('/api/starter/tenants/alpha/members', { headers })).json()).data.find((row) => row.subject === target)
  if (!current) {
    const prepared = await page.request.post('/api/starter/tenants/alpha/members', { headers, data: { subject: target, enabled: true, readScope: 'own', writeScope: 'none', ackSharedPolicy: true } })
    expect(prepared.status()).toBe(200)
    current = (await prepared.json()).data
  }
  await page.getByRole('button', { name: '重新检查权限' }).click()
  await expect(memberRow(page)).toBeVisible()
  await memberRow(page).getByRole('button', { name: '编辑', exact: true }).click()
  const changed = await page.request.patch('/api/starter/tenants/alpha/members/' + encodeURIComponent(target), {
    headers, data: { version: current.version, enabled: true, readScope: 'tenant', writeScope: 'none', ackSharedPolicy: true }
  })
  expect(changed.status()).toBe(200)
  await acknowledge(page)
  await page.getByRole('dialog').getByRole('button', { name: '保存', exact: true }).click()
  await expect(page.getByRole('dialog')).toBeVisible()
  await expect(page.getByRole('dialog').getByText('版本已变化。输入已保留，请刷新并重新确认后操作。')).toBeVisible()
  const latest = (await (await page.request.get('/api/starter/tenants/alpha/members', { headers })).json()).data.find((row) => row.subject === target)
  expect(latest).toMatchObject({ version: current.version + 1, readScope: 'tenant', writeScope: 'none' })
})
