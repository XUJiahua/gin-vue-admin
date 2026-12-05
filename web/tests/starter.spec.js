import { test, expect } from '@playwright/test'

async function signIn(page, username) {
  await page.goto('/#/starter/projects')
  await expect(page).toHaveURL(/#\/login/)
  await page.getByPlaceholder('请输入用户名').fill(username)
  await page.getByPlaceholder('请输入密码', { exact: true }).fill('starter-e2e-password')
  await page.getByRole('button', { name: /登\s*录/ }).click()
  await expect(page.getByRole('heading', { name: '项目管理' })).toBeVisible()
  await expect(page.getByText('暂无可访问的项目')).toBeVisible()
}

test('authenticated owner CRUD and tenant switch', async ({ page }) => {
  await signIn(page, 'alice')
  await expect(page.getByText('Bob private')).toHaveCount(0)
  await expect(page.getByText('Beta confidential')).toHaveCount(0)
  await page.getByRole('button', { name: '新建项目' }).click()
  await page.getByRole('dialog').getByRole('textbox').fill('Browser project')
  await page.getByRole('dialog').getByRole('button', { name: /OK|确定|确认/i }).click()
  await expect(page.getByRole('cell', { name: 'Browser project', exact: true })).toBeVisible()
  await page.getByRole('button', { name: '编辑', exact: true }).click()
  await page.getByRole('dialog').getByRole('textbox').fill('Browser revised')
  await page.getByRole('dialog').getByRole('button', { name: /OK|确定|确认/i }).click()
  await expect(page.getByRole('cell', { name: 'Browser revised', exact: true })).toBeVisible()
  await page.getByRole('button', { name: '删除', exact: true }).click()
  await page.getByRole('dialog').getByRole('button', { name: /OK|确定|确认/i }).click()
  await expect(page.getByText('暂无可访问的项目')).toBeVisible()
  await expect(page.getByRole('dialog')).not.toBeVisible()
  await page.getByRole('combobox', { name: '当前租户' }).press('Enter')
  await page.getByRole('option', { name: 'beta', exact: true }).click()
  await expect(page.getByRole('cell', { name: 'Beta confidential', exact: true })).toBeVisible()
  await expect(page.getByText('Bob private')).toHaveCount(0)
})

test('read-only tenant member cannot write', async ({ page, request }) => {
  const response = await request.post('http://127.0.0.1:18888/base/login', { data: { username: 'reader', password: 'starter-e2e-password' } })
  const result = await response.json()
  expect(result.code, result.msg).toBe(0)
  await page.addInitScript((token) => localStorage.setItem('token', token), result.data.token)
  await page.goto('/#/starter/projects')
  await expect(page.getByRole('cell', { name: 'Bob private', exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: '新建项目' })).toBeDisabled()
  await expect(page.getByRole('button', { name: '编辑', exact: true })).toBeDisabled()
  await expect(page.getByRole('button', { name: '删除', exact: true })).toBeDisabled()
})

test('anonymous browser is sent to login', async ({ page }) => {
  await page.goto('/#/starter/projects')
  await expect(page).toHaveURL(/#\/login/)
})
