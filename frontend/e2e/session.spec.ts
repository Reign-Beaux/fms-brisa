import { expect, test } from '@playwright/test'

test('connection error can be retried', async ({ page }) => {
  await page.route('**/api/users', route => route.fulfill({ status: 502, body: '' }), { times: 1 })
  await page.goto('/login')
  await expect(page.getByRole('alert')).toContainText('No se pudo conectar con el servidor')
  await page.getByRole('button', { name: 'Reintentar' }).click()
  await expect(page.getByRole('option', { name: 'Brenda Lizbeth Vazquez Tolentino' })).toBeAttached()
})

test('selection, persistence and changing users', async ({ page }) => {
  await page.goto('/rayado')
  await expect(page).toHaveURL(/\/login$/)
  const select = page.getByLabel('Usuario')
  await expect(page.getByRole('button', { name: 'Entrar' })).toBeDisabled()
  for (const name of ['Brenda Lizbeth Vazquez Tolentino', 'Saul Antonio Morquecho Cela']) {
    await select.selectOption({ label: name })
    await page.getByRole('button', { name: 'Entrar' }).click()
    await expect(page).toHaveURL(/\/rayado$/)
    await expect(page.locator('header')).toContainText(name)
    expect((await page.context().cookies()).find(cookie => cookie.name === 'fms_user')?.httpOnly).toBe(true)
    await page.goto('/cuentas')
    await page.reload()
    await expect(page.locator('header')).toContainText(name)
    await page.getByRole('button', { name: 'Cambiar usuario' }).click()
    await expect(page).toHaveURL(/\/login$/)
    expect((await page.context().cookies()).some(cookie => cookie.name === 'fms_user')).toBe(false)
  }
  await page.goto('/rayado')
  await expect(page).toHaveURL(/\/login$/)
})
