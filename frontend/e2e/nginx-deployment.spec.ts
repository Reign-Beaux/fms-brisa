import { expect, test } from '@playwright/test'

test('nginx forwards real API data and serves a deep route on reload', async ({ page }) => {
  test.skip(process.env.QA_BACKEND_DOWN === '1', 'Requires a running backend')
  const users = page.waitForResponse(response => response.url().endsWith('/api/users'))
  await page.goto('/login')
  expect((await users).status()).toBe(200)
  await page.getByLabel('Usuario').selectOption({ label: 'Brenda Lizbeth Vazquez Tolentino' })
  await page.getByRole('button', { name: 'Entrar' }).click()
  await expect(page).toHaveURL(/\/rayado$/)
  await page.goto('/cuentas')
  const account = page.getByRole('link', { name: 'Caja física' })
  await expect(account).toBeVisible()
  await account.click()
  await expect(page).toHaveURL(/\/cuentas\/[^/]+$/)
  expect((await page.reload())?.status()).toBe(200)
  await expect(page.getByRole('heading', { name: 'Caja física' })).toBeVisible()
})

test('nginx serves the SPA and returns 502 when the backend is down', async ({ page }) => {
  test.skip(process.env.QA_BACKEND_DOWN !== '1', 'Requires a stopped backend')
  expect((await page.goto('/catalogos/bancos'))?.status()).toBe(200)
  await expect(page).toHaveTitle('FMS')
  expect((await page.request.get('/api/users')).status()).toBe(502)
})
