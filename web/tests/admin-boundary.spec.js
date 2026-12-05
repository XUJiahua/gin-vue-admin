import { test, expect } from '@playwright/test'
async function signIn(page, username) {
  await page.goto('/#/starter/projects')
  await expect(page).toHaveURL(/#\/login/)
  await page.getByPlaceholder('请输入用户名').fill(username)
  await page.getByPlaceholder('请输入密码', { exact: true }).fill('starter-e2e-password')
  await page.getByRole('button', { name: /登\s*录/ }).click()
  await expect(page.getByRole('heading', { name: '项目管理' })).toBeVisible()
  return page.evaluate(() => localStorage.getItem('token'))
}
async function legacyRequest(page, url, token) {
  return page.evaluate(async ({ url, token }) => {
    const response = await fetch('/api' + url, { headers: token ? { 'x-token': token } : {}, credentials: 'include' })
    return { status: response.status, body: await response.text() }
  }, { url, token })
}
test('business user with legacy admin role cannot enter enabled management domain', async ({ page }) => {
  const token = await signIn(page, 'alice')
  await expect(page.getByText('暂无可访问的项目')).toBeVisible()
  for (const path of ['/sysParams/getSysParamsList?page=1&pageSize=10', '/info/getInfoPublic', '/api/freshCasbin']) {
    expect((await legacyRequest(page, path, token)).status).toBe(403)
  }
  await page.getByRole('button', { name: '新建项目' }).click()
  await page.getByRole('dialog').getByRole('textbox').fill('Boundary business project')
  await page.getByRole('dialog').getByRole('button', { name: /OK|确定|确认/i }).click()
  await expect(page.getByRole('cell', { name: 'Boundary business project', exact: true })).toBeVisible()
})
test('offline platform grant enables header requests but rejects ambient login cookie', async ({ page }) => {
  const token = await signIn(page, 'operator')
  await expect(page.getByText('你还没有租户访问权限，请联系管理员。')).toBeVisible()
  const path = '/sysParams/getSysParamsList?page=1&pageSize=10'
  const allowed = await legacyRequest(page, path, token)
  expect(allowed.status).toBe(200)
  expect(JSON.parse(allowed.body).code).toBe(0)
  expect(JSON.parse(allowed.body).data.list).toEqual(expect.arrayContaining([expect.objectContaining({ value: 'operator-only' })]))
  // GVA login has set a real cookie. It must not authenticate the management API.
  expect((await legacyRequest(page, path, null)).status).toBe(401)
})
test('anonymous legacy public endpoints require explicit authentication', async ({ page }) => {
  await page.goto('/#/login')
  for (const path of ['/info/getInfoPublic', '/api/freshCasbin']) {
    expect((await legacyRequest(page, path, null)).status).toBe(401)
  }
})

test('production-style management keeps legacy data tools absent even for a platform operator', async ({ page }) => {
 const token=await signIn(page,'operator')
 for (const path of ['/sysExportTemplate/exportExcelByToken?token=forged','/fileUploadAndDownload/findFile','/attachmentCategory/getCategoryList','/sysVersion/downloadVersionJson','/sysApiToken/getApiTokenList','/customer/customerList']) {
  expect((await legacyRequest(page,path,token)).status).toBe(404)
  expect((await legacyRequest(page,path,null)).status).toBe(404)
 }
})
