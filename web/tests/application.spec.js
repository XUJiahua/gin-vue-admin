import { mkdir } from 'node:fs/promises'
import { test, expect } from '@playwright/test'
const me = { principal: { subject: 'gva:alice' }, memberships: ['alpha', 'beta'].map((tenantId) => ({ tenantId, readScope: 'own', writeScope: 'own' })) }
const caps = { memberManagement: true, attachments: true, customers: true, managedTenants: ['alpha'], enabledModules: ['projects', 'customers', 'attachments', 'members', 'workorders'] }
async function context(page) {
  await page.route('**/api/starter/me', (route) => route.fulfill({ json: { code: 0, data: me } }))
  await page.route('**/api/starter/capabilities', (route) => route.fulfill({ json: { code: 0, data: caps } }))
  await page.route('**/api/starter/tenants/**', (route) => route.fulfill({ json: { code: 0, data: [] } }))
}
async function customerDraft(page) {
  await context(page)
  await page.goto('/#/starter/customers')
  await page.getByRole('button', { name: '新建客户' }).click()
  await page.getByRole('textbox', { name: '客户名称' }).fill('未保存客户')
}
test('one declaration supplies navigation, home, title and deep links without admin menus', async ({ page }) => {
  const admin = []; page.on('request', (req) => { if (new URL(req.url()).pathname.startsWith('/api/') && /getMenu|getUserInfo|asyncMenu|sysError/.test(req.url())) admin.push(req.url()) })
  await context(page); await page.goto('/#/starter')
  await expect(page.getByRole('main')).toHaveCount(1)
  await expect(page.getByRole('navigation').getByRole('link', { name: '客户管理' })).toBeVisible()
  await page.getByRole('main').getByRole('link', { name: '客户管理' }).click()
  await expect(page.getByRole('heading', { name: '客户管理' })).toBeVisible()
  await expect(page).toHaveTitle(/客户管理/)
  await page.reload(); await expect(page.getByRole('heading', { name: '客户管理' })).toBeVisible()
  await page.goto('/#/starter/unknown'); await expect(page.getByText('404：页面不存在')).toBeVisible()
  expect(admin).toEqual([])
})
test('tenant and same-route query navigation cancel atomically with dirty input', async ({ page }) => {
  await customerDraft(page)
  const original = page.url()
  const storage = await page.evaluate(() => ({ ...sessionStorage }))
  await page.evaluate(() => { window.location.hash = '/starter/customers?tenant=beta' })
  await page.getByRole('button', { name: '继续编辑' }).click()
  expect(page.url()).toBe(original)
  await expect(page.getByRole('textbox', { name: '客户名称' })).toHaveValue('未保存客户')
  expect(await page.evaluate(() => ({ ...sessionStorage }))).toEqual(storage)
})
test('focus refresh retains dirty form and 503 preserves draft while locking submit', async ({ page }) => {
  await customerDraft(page)
  await page.evaluate(() => window.dispatchEvent(new Event('focus')))
  await expect(page.getByRole('textbox', { name: '客户名称' })).toHaveValue('未保存客户')
  await page.route('**/api/starter/capabilities', (route) => route.fulfill({ status: 503, json: { code: 503, msg: '身份服务暂不可用' } }))
  await page.evaluate(() => window.dispatchEvent(new Event('focus')))
  await expect(page.getByRole('textbox', { name: '客户名称' })).toHaveValue('未保存客户')
  await expect(page.getByRole('alert').filter({ hasText: '503' })).toBeVisible()
  expect(await page.getByRole('dialog').locator('form').evaluate((form) => form.inert)).toBe(true)
})
test('write-only projects create without issuing a list GET', async ({ page }) => {
  await context(page)
  await page.route('**/api/starter/me', (route) => route.fulfill({ json: { code: 0, data: { ...me, memberships: [{ tenantId: 'alpha', readScope: 'none', writeScope: 'own' }] } } }))
  let lists = 0
  await page.route('**/api/starter/tenants/**', (route) => { if (route.request().method() === 'GET') lists++; return route.fulfill({ json: { code: 0, data: { id: 'created' } } }) })
  await page.goto('/#/starter/projects'); await page.getByRole('button', { name: '新建项目' }).click()
  await page.getByRole('dialog').getByRole('textbox').fill('只写创建')
  await page.getByRole('dialog').getByRole('button', { name: /OK|确定|确认/ }).click()
  await expect(page.getByRole('dialog')).toBeHidden(); expect(lists).toBe(0)
})
for (const width of [1440, 1280, 390, 320]) test(`navigation reachable at ${width}px`, async ({ page }) => {
  await page.setViewportSize({ width, height: 900 }); await context(page); await page.goto('/#/starter')
  if (width < 800) {
    const button = page.getByRole('button', { name: '打开业务导航' })
    await button.click(); await expect(page.getByRole('dialog', { name: '业务导航' })).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(button).toBeFocused()
  }
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
  await page.evaluate(() => document.fonts.ready)
  const directory = process.env.STARTER_UI_EVIDENCE_DIR
  if (directory) { await mkdir(directory, { recursive: true }); await page.screenshot({ path: `${directory}/application-${width}.png`, fullPage: true }) }
})

test('late old-view 401 invalidates the same session after tenant navigation', async ({ page }) => {
  await context(page)
  let delayed
  await page.route('**/api/starter/tenants/alpha/projects*', (route) => { delayed = route })
  await page.goto('/#/starter/projects')
  await expect.poll(() => Boolean(delayed)).toBe(true)
  await page.getByRole('combobox', { name: '当前租户' }).press('Enter')
  await page.getByRole('option', { name: 'beta', exact: true }).click()
  await expect(page).toHaveURL(/tenant=beta/)
  await delayed.fulfill({ status: 401, json: { code: 401, msg: 'expired' } })
  await expect(page).toHaveURL(/#\/login/)
})
test('old-session token and 401 cannot mutate replacement login', async ({ page }) => {
  await context(page); await page.goto('/#/starter')
  let late
  await page.route('**/api/late-response', (route) => { late = route })
  await page.evaluate(async () => {
    const { default: request } = await import('/src/api/starter/client.js')
    window.pendingResponse = request({ url: '/late-response', method: 'get' }).then(() => 'accepted', (err) => err.stale ? 'stale' : 'error')
  })
  await expect.poll(() => Boolean(late)).toBe(true)
  await page.evaluate(async () => { const { session } = await import('/src/starter/session/index.js'); await session.authenticate(async () => ({ token: 'replacement-session' })) })
  await late.fulfill({ status: 401, headers: { 'new-token': 'obsolete-token' }, json: { code: 401 } })
  expect(await page.evaluate(() => window.pendingResponse)).toBe('stale')
  expect(await page.evaluate(() => localStorage.getItem('token'))).toBe('replacement-session')
  await expect(page).toHaveURL(/#\/starter/)
})
test('A B A rejects first A payload even with identical tenant string', async ({ page }) => {
  await context(page); let first; let count = 0
  await page.route('**/api/starter/tenants/alpha/projects*', (route) => {
    if (++count === 1) { first = route; return }
    return route.fulfill({ json: { code: 0, data: [{ id: 'new', title: '最新A', ownerId: 'gva:alice' }] } })
  })
  await page.goto('/#/starter/projects'); await expect.poll(() => Boolean(first)).toBe(true)
  for (const tenant of ['beta', 'alpha']) {
    await page.getByRole('combobox', { name: '当前租户' }).press('Enter')
    await page.getByRole('option', { name: tenant, exact: true }).click()
    await expect(page).toHaveURL(new RegExp(`tenant=${tenant}`))
  }
  await expect(page.getByRole('cell', { name: '最新A', exact: true })).toBeVisible()
  await first.fulfill({ json: { code: 0, data: [{ title: '过时A', ownerId: 'gva:alice' }] } })
  await expect(page.getByRole('cell', { name: '最新A', exact: true })).toBeVisible()
  await expect(page.getByText('过时A')).toHaveCount(0)
})

test('320px with 200 percent text and dark theme retains task access', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 900 }); await context(page); await page.goto('/#/starter')
  await page.evaluate(() => { document.documentElement.style.fontSize = '200%' })
  await page.getByRole('button', { name: '切换主题' }).click()
  await expect(page.locator('html')).toHaveClass(/dark/)
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
  await page.getByRole('button', { name: '打开业务导航' }).click()
  await expect(page.getByRole('dialog', { name: '业务导航' })).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.getByRole('button', { name: '打开业务导航' })).toBeFocused()
})
