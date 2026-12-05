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

test('Keycloak browser login, scoped CRUD, CSRF rejection and logout', async ({ page }) => {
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
