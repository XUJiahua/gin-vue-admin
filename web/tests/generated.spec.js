import { test, expect } from '@playwright/test'
async function signIn(page, username = 'alice') {
  await page.goto('/#/starter/workorders')
  await expect(page).toHaveURL(/#\/login/)
  await page.getByPlaceholder('请输入用户名').fill(username)
  await page.getByPlaceholder('请输入密码', { exact: true }).fill('starter-e2e-password')
  await page.getByRole('button', { name: /登\s*录/ }).click()
  await expect(page.getByRole('heading', { name: '工单管理' })).toBeVisible()
}
test('generated typed form CRUD, ownership and tenant switch', async ({ page }) => {
  await signIn(page)
  await expect(page.getByText('暂无可访问的工单')).toBeVisible()
  await expect(page.getByText('Bob private order')).toHaveCount(0)
  await page.getByRole('button', { name: '新建工单' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByRole('textbox', { name: '标题' }).fill('Browser workorder')
  await dialog.getByRole('spinbutton', { name: '优先级' }).fill('3')
  await dialog.getByRole('switch', { name: '紧急' }).press('Enter')
  await expect(dialog.getByRole('switch', { name: '紧急' })).toBeChecked()
  await expect(dialog).toBeVisible()
  await expect(dialog.getByRole('button', { name: '保存' })).toBeEnabled()
  const createdResponse = page.waitForResponse((r) => r.request().method() === 'POST' && r.url().endsWith('/starter/tenants/alpha/workorders'))
  await dialog.getByRole('button', { name: '保存' }).click()
  expect((await (await createdResponse).json()).data).toMatchObject({ title: 'Browser workorder', status: 'open', priority: 3, urgent: true })
  await expect(dialog).not.toBeVisible()
  await expect(page.getByRole('cell', { name: 'Browser workorder', exact: true })).toBeVisible()
  await expect(page.getByRole('cell', { name: '待处理', exact: true })).toBeVisible()
  await page.getByRole('button', { name: '编辑', exact: true }).click()
  await dialog.getByRole('textbox', { name: '标题' }).fill('Browser revised order')
  await dialog.getByRole('combobox', { name: '状态' }).press('Enter')
  for (const label of ['待处理', '处理中', '已关闭']) await expect(page.getByRole('option', { name: label, exact: true })).toBeVisible()
  await page.getByRole('option', { name: '已关闭', exact: true }).click()
  const updatedResponse = page.waitForResponse((r) => r.request().method() === 'PATCH' && r.url().includes('/starter/tenants/alpha/workorders/'))
  await dialog.getByRole('button', { name: '保存' }).click()
  const updated = await updatedResponse
  expect(updated.request().postDataJSON().status).toBe('closed')
  expect((await updated.json()).data.status).toBe('closed')
  await expect(dialog).not.toBeVisible()
  await expect(page.getByRole('cell', { name: 'Browser revised order', exact: true })).toBeVisible()
  await expect(page.getByRole('cell', { name: '已关闭', exact: true })).toBeVisible()
  await page.getByRole('button', { name: '删除', exact: true }).click()
  await page.getByRole('dialog').getByRole('button', { name: /OK|确定|确认/i }).click()
  await expect(page.getByText('暂无可访问的工单')).toBeVisible()
  await expect(page.getByRole('dialog')).not.toBeVisible()
  await page.getByRole('combobox', { name: '当前租户' }).press('Enter')
  await page.getByRole('option', { name: 'beta', exact: true }).click()
  await expect(page.getByRole('cell', { name: 'Beta private order', exact: true })).toBeVisible()
  await expect(page.getByText('Bob private order')).toHaveCount(0)
})
test('generated read-only page and denied API writes', async ({ page, request }) => {
  await signIn(page, 'reader')
  await expect(page.getByRole('cell', { name: 'Bob private order', exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: '新建工单' })).toBeDisabled()
  for (const name of ['编辑', '删除']) {
    const buttons = page.getByRole('button', { name, exact: true })
    await expect(buttons.first()).toBeDisabled()
    for (const button of await buttons.all()) await expect(button).toBeDisabled()
  }
  const token = await page.evaluate(() => localStorage.getItem('token'))
  const denied = await request.post('http://127.0.0.1:18888/starter/tenants/alpha/workorders', {
    headers: { 'x-token': token }, data: { title: 'forbidden', status: 'open', priority: 1, urgent: false }
  })
  expect(denied.status()).toBe(403)
})
test('anonymous generated route requires login', async ({ page }) => {
  await page.goto('/#/starter/workorders')
  await expect(page).toHaveURL(/#\/login/)
})

test('workorder captions and unknown fallback preserve actual API enum values', async ({ page, request }) => {
  await signIn(page)
  const token = await page.evaluate(() => localStorage.getItem('token'))
  const created = await request.post('http://127.0.0.1:18888/starter/tenants/alpha/workorders', {
    headers: { 'x-token': token }, data: { title: '中文状态验证工单', status: 'in_progress', priority: 2, urgent: false }
  })
  expect(created.ok()).toBe(true)
  const record = (await created.json()).data
  expect(record.status).toBe('in_progress')
  await page.getByRole('button', { name: '刷新', exact: true }).click()
  const row = page.getByRole('row').filter({ hasText: '中文状态验证工单' })
  await expect(row.getByRole('cell', { name: '处理中', exact: true })).toBeVisible()
  await expect(row.locator('code')).toHaveText(record.id)
  await expect(row.getByRole('button', { name: `复制标识 ${record.id}`, exact: true })).toBeVisible()

  let inject = false; let unknown
  await page.route('**/api/starter/tenants/alpha/workorders*', async (route) => {
    if (!inject || route.request().method() !== 'GET') return route.continue()
    const response = await route.fetch()
    const body = await response.json()
    body.data = body.data.map((item) => item.id === record.id ? { ...item, status: unknown } : item)
    await route.fulfill({ response, json: body })
  })
  const mutations = []
  page.on('request', (req) => { if (req.method() === 'PATCH' && req.url().endsWith(`/workorders/${record.id}`)) mutations.push(req.postDataJSON().status) })
  for (const [value, caption, choice, expected] of [
    ['future_paused', '未知状态（future_paused）', '已关闭', 'closed'],
    [null, '未知状态（空值）', '处理中', 'in_progress']
  ]) {
    inject = true; unknown = value
    await page.getByRole('button', { name: '刷新', exact: true }).click()
    await expect(row.getByRole('cell', { name: caption, exact: true })).toBeVisible()
    await row.getByRole('button', { name: '编辑', exact: true }).click()
    const dialog = page.getByRole('dialog')
    await expect(dialog.locator('.el-form-item').filter({ hasText: '状态' })).toContainText(caption)
    await expect(dialog.locator('#workorders-status-unknown')).toHaveText(caption)
    await expect(dialog.locator('#workorders-status-unknown')).toBeVisible()
    await expect(dialog.getByRole('combobox', { name: '状态' })).toHaveAttribute('aria-describedby', 'workorders-status-unknown')
    await page.evaluate(() => document.fonts.ready)
    const screenshot = test.info().outputPath(value === null ? 'empty-status-form.png' : 'unknown-status-form.png')
    await page.screenshot({ path: screenshot, animations: 'disabled' })
    await test.info().attach('status-form', { path: screenshot, contentType: 'image/png' })
    const before = mutations.length
    await dialog.getByRole('combobox', { name: '状态' }).press('Enter')
    if (value !== null) await expect(page.getByRole('option', { name: caption, exact: true })).toBeDisabled()
    for (const label of ['待处理', '处理中', '已关闭']) await expect(page.getByRole('option', { name: label, exact: true })).toBeVisible()
    await page.getByRole('option', { name: choice, exact: true }).click()
    await expect(dialog.getByRole('combobox', { name: '状态' })).not.toHaveAttribute('aria-describedby')
    expect(mutations.length).toBe(before) // Choosing a caption never auto-submits.
    inject = false
    const updatedResponse = page.waitForResponse((res) => res.request().method() === 'PATCH' && res.url().endsWith(`/workorders/${record.id}`))
    await dialog.getByRole('button', { name: '保存', exact: true }).click()
    const updated = await updatedResponse
    expect(updated.ok()).toBe(true)
    expect(updated.request().postDataJSON().status).toBe(expected)
    expect((await updated.json()).data.status).toBe(expected)
    await expect(dialog).toBeHidden()
    await expect(row.getByRole('cell', { name: choice, exact: true })).toBeVisible()
  }
  expect(mutations).toEqual(['closed', 'in_progress'])
})
