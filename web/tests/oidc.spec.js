import { test, expect } from '@playwright/test'

async function oidcSignIn(page, username) {
  await page.goto('/#/starter/projects')
  await expect(page).toHaveURL(/#\/login/)
  await page.getByRole('button', { name: '使用 Keycloak 登录' }).click()
  await expect(page).toHaveURL(/\/realms\/starter-test\/protocol\/openid-connect\/auth/)
  const authURL = new URL(page.url())
  expect(authURL.searchParams.get('code_challenge_method')).toBe('S256')
  expect(Boolean(authURL.searchParams.get('state'))).toBe(true)
  expect(Boolean(authURL.searchParams.get('nonce'))).toBe(true)
  await page.getByRole('textbox', { name: /username|email/i }).fill(username)
  await page.getByLabel('Password', { exact: true }).fill('starter-oidc-password')
  await page.getByRole('button', { name: /sign in/i }).click()
}

test('external-only Keycloak browser login, scoped CRUD, CSRF rejection and logout', async ({ page }) => {
  test.setTimeout(60000)
  const local = await page.request.post('/api/base/login', { data: { username: 'alice', password: 'starter-e2e-password' } })
  const denied = await local.json()
  expect(denied.code).not.toBe(0)
  expect(denied.data?.token).toBeFalsy()
  await oidcSignIn(page, 'oidc-alice')
  await expect(page.getByRole('heading', { name: '项目管理' })).toBeVisible()
  await expect(page.getByText('暂无可访问的项目')).toBeVisible()
  await expect(page.getByText('Bob private')).toHaveCount(0)
  const session = (await page.context().cookies()).find((c) => c.name === 'starter_session')
  expect(session?.httpOnly).toBe(true)
  expect(session?.sameSite).toBe('Lax')
  expect(await page.evaluate(() => localStorage.getItem('token') || '')).toBe('')
  const csrf = await page.request.post('/api/starter/tenants/alpha/projects', {
    data: { title: 'forged' }, headers: { Origin: 'https://foreign.example' }
  })
  expect(csrf.status()).toBe(403)
  await page.getByRole('link', { name: '客户管理', exact: true }).click()
  await expect(page.getByRole('cell', { name: 'Imported customer', exact: true })).toBeVisible()
  await expect(page.getByRole('cell', { name: 'Bob customer', exact: true })).toHaveCount(0)
  const customerCsrf = await page.request.post('/api/starter/tenants/alpha/customers', { data: { name: 'forged', phone: 'no' }, headers: { Origin: 'https://foreign.example' } })
  expect(customerCsrf.status()).toBe(403)
  await page.getByRole('button', { name: '新建客户' }).click()
  await page.getByRole('dialog').getByRole('textbox', { name: '客户名称' }).fill('OIDC customer')
  await page.getByRole('dialog').getByRole('textbox', { name: '联系方式' }).fill('OIDC test contact')
  await page.getByRole('dialog').getByRole('button', { name: '保存', exact: true }).click()
  await expect(page.getByRole('dialog')).not.toBeVisible()
  await expect(page.getByRole('cell', { name: 'OIDC customer', exact: true })).toBeVisible()
  await page.getByRole('navigation', { name: '业务导航' }).getByRole('link', { name: '项目管理', exact: true }).click()
  await page.getByRole('link', { name: '成员管理', exact: true }).click()
  await expect(page.getByRole('heading', { name: '成员管理' })).toBeVisible()
  const memberCsrf = await page.request.post('/api/starter/tenants/alpha/members', {
    data: { subject: 'gva:00000000-0000-0000-0000-000000000010', readScope: 'own', writeScope: 'none', ackSharedPolicy: true },
    headers: { Origin: 'https://foreign.example' }
  })
  expect(memberCsrf.status()).toBe(403)
  await page.getByRole('button', { name: '添加成员' }).click()
  await page.getByRole('dialog').getByRole('textbox', { name: '账号标识' }).fill('gva:00000000-0000-0000-0000-000000000010')
  await page.getByRole('dialog').getByText('我确认本次变更影响该租户所有业务模块', { exact: true }).click()
  await page.getByRole('dialog').getByRole('button', { name: '保存', exact: true }).click()
  await expect(page.getByRole('dialog')).not.toBeVisible()
  await expect(page.getByRole('cell', { name: 'gva:00000000-0000-0000-0000-000000000010', exact: true })).toBeVisible()
  await page.getByRole('navigation', { name: '业务导航' }).getByRole('link', { name: '项目管理', exact: true }).click()
  await page.getByRole('button', { name: '新建项目' }).click()
  await page.getByRole('dialog').getByRole('textbox').fill('OIDC project')
  await page.getByRole('dialog').getByRole('button', { name: /OK|确定|确认/i }).click()
  await expect(page.getByRole('cell', { name: 'OIDC project', exact: true })).toBeVisible()
  await page.getByRole('button', { name: '编辑', exact: true }).click()
  await page.getByRole('dialog').getByRole('textbox').fill('OIDC revised')
  await page.getByRole('dialog').getByRole('button', { name: /OK|确定|确认/i }).click()
  await expect(page.getByRole('cell', { name: 'OIDC revised', exact: true })).toBeVisible()
  await page.getByRole('button', { name: '删除', exact: true }).click()
  await page.getByRole('dialog').getByRole('button', { name: /OK|确定|确认/i }).click()
  await expect(page.getByText('暂无可访问的项目')).toBeVisible()
  await expect(page.getByRole('dialog')).not.toBeVisible()
  await page.getByRole('button', { name: '退出登录' }).click()
  await expect(page).toHaveURL(/#\/login/)
  const old = await page.request.get('/api/starter/me', { headers: { Cookie: `starter_session=${session.value}` } })
  expect(old.status()).toBe(401)
})

test('external admin with matching email is not automatically bound', async ({ page }) => {
  await oidcSignIn(page, 'oidc-unbound')
  await expect(page.getByText(/身份未绑定/)).toBeVisible()
  const status = await page.request.get('/api/starter/auth/session')
  expect((await status.json()).data.authenticated).toBe(false)
  expect((await page.context().cookies()).some((c) => c.name === 'starter_session')).toBe(false)
})

test('disabling the Keycloak account rejects its next business request', async ({ page, request }) => {
  await oidcSignIn(page, 'oidc-alice')
  await expect(page.getByRole('heading', { name: '项目管理' })).toBeVisible()
  const root = process.env.STARTER_E2E_KEYCLOAK_ISSUER.replace('/realms/starter-test', '')
  const login = await request.post(`${root}/realms/master/protocol/openid-connect/token`, {
    form: { grant_type: 'password', client_id: 'admin-cli', username: 'starter-ci-admin', password: 'starter-ci-admin-password' }
  })
  expect(login.ok()).toBe(true)
  const credentials = await login.json()
  const headers = { Authorization: `Bearer ${credentials.access_token}` }
  const userURL = `${root}/admin/realms/starter-test/users/00000000-0000-0000-0000-000000000001`
  try {
    expect((await request.put(userURL, { headers, data: { enabled: false } })).ok()).toBe(true)
    expect((await page.request.get('/api/starter/me')).status()).toBe(401)
  } finally {
    expect((await request.put(userURL, { headers, data: { enabled: true } })).ok()).toBe(true)
  }
})

test('Keycloak cookie session uploads and downloads private attachments with Origin enforcement', async ({ page }) => {
  await oidcSignIn(page, 'oidc-alice')
  await expect(page.getByRole('heading', { name: '项目管理' })).toBeVisible()
  await page.getByRole('link', { name: '业务附件', exact: true }).click()
  await expect(page.getByRole('heading', { name: '业务附件' })).toBeVisible()
  await expect(page.getByRole('cell', { name: 'Imported private.txt', exact: true })).toBeVisible()
  const forged = await page.request.post('/api/starter/tenants/alpha/attachments', {
    headers: { Origin: 'https://foreign.example' },
    multipart: { file: { name: 'forged.txt', mimeType: 'text/plain', buffer: Buffer.from('deny') } }
  })
  expect(forged.status()).toBe(403)
  await page.getByLabel('选择附件').setInputFiles({ name: 'OIDC attachment.txt', mimeType: 'text/plain', buffer: Buffer.from('External session bytes') })
  await page.getByRole('button', { name: '上传附件', exact: true }).click()
  const row = page.getByRole('row').filter({ has: page.getByRole('cell', { name: 'OIDC attachment.txt', exact: true }) })
  await expect(row).toBeVisible()
  const pending = page.waitForEvent('download')
  await row.getByRole('button', { name: '下载', exact: true }).click()
  const download = await pending
  expect(download.suggestedFilename()).toBe('OIDC attachment.txt')
  const stream = await download.createReadStream()
  const chunks = []
  for await (const chunk of stream) chunks.push(chunk)
  expect(Buffer.concat(chunks).toString('utf8')).toBe('External session bytes')
  expect(await page.evaluate(() => localStorage.getItem('token') || '')).toBe('')
})
