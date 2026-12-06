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
test('retired management routes are absent for business users', async ({ page }) => {
  const token = await signIn(page, 'alice')
  await expect(page.getByText('暂无可访问的项目')).toBeVisible()
  for (const path of ['/sysParams/getSysParamsList?page=1&pageSize=10', '/info/getInfoPublic', '/api/freshCasbin']) {
    expect((await legacyRequest(page, path, token)).status).toBe(404)
  }
  await page.getByRole('button', { name: '新建项目' }).click()
  await page.getByRole('dialog').getByRole('textbox').fill('Boundary business project')
  await page.getByRole('dialog').getByRole('button', { name: /OK|确定|确认/i }).click()
  await expect(page.getByRole('cell', { name: 'Boundary business project', exact: true })).toBeVisible()
})
test('retired management routes stay absent for operator identities and ambient cookies', async ({ page }) => {
  const token = await signIn(page, 'operator')
  await expect(page.getByText('403：没有此租户的页面访问权限')).toBeVisible()
  const path = '/sysParams/getSysParamsList?page=1&pageSize=10'
  const allowed = await legacyRequest(page, path, token)
  expect(allowed.status).toBe(404)
  expect((await legacyRequest(page, path, null)).status).toBe(404)
})
test('retired public management endpoints are absent anonymously', async ({ page }) => {
  await page.goto('/#/login')
  for (const path of ['/info/getInfoPublic', '/api/freshCasbin']) {
    expect((await legacyRequest(page, path, null)).status).toBe(404)
  }
})

test('production-style management keeps legacy data tools absent even for a platform operator', async ({ page }) => {
 const token=await signIn(page,'operator')
 for (const path of ['/sysExportTemplate/exportExcelByToken?token=forged','/fileUploadAndDownload/findFile','/attachmentCategory/getCategoryList','/sysVersion/downloadVersionJson','/sysApiToken/getApiTokenList','/customer/customerList']) {
  expect((await legacyRequest(page,path,token)).status).toBe(404)
  expect((await legacyRequest(page,path,null)).status).toBe(404)
 }
})
