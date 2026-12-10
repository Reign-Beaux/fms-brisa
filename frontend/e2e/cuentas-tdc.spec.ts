import { expect, test } from '@playwright/test'

for (const resource of [
  { path: 'cuentas', api: 'accounts', label: 'Número de cuenta', field: 'account_number' },
  { path: 'tdc', api: 'credit-cards', label: 'Nombre', field: 'name' },
]) {
  test(`${resource.path}: alta, edición y borrado`, async ({ page }) => {
    const users = await (await page.request.get('/api/users')).json()
    await page.request.post('/api/session', { data: { user_id: users.items[0].id } })
    const unique = `QA regresion ${Date.now()} ${resource.path}`
    const bank = await (await page.request.post('/api/banks', { data: { name: unique } })).json()
    const name = `${unique} ñ`
    const edited = `${name} editado`
    try {
      await page.goto(`/${resource.path}`)
      await page.getByRole('button', { name: 'Agregar' }).click()
      const dialog = page.getByRole('dialog')
      await dialog.getByRole('button', { name: 'Guardar' }).click()
      await expect(dialog.getByRole('alert').filter({ hasText: 'Selecciona un banco' })).toBeVisible()
      await dialog.getByLabel('Banco').selectOption(bank.id)
      await dialog.getByLabel(resource.label).fill(`  ${name}  `)
      await dialog.getByRole('button', { name: 'Guardar' }).click()
      await expect(page.getByRole('link', { name, exact: true })).toBeVisible()
      const items = (await (await page.request.get(`/api/${resource.api}`)).json()).items
      const item = items.find((entry: Record<string, string>) => entry[resource.field] === name)
      expect(item.user_id).toBe(users.items[0].id)
      expect(item.bank_id).toBe(bank.id)
      await page.getByRole('button', { name: `Editar ${name}` }).click()
      await expect(dialog.getByLabel(resource.label)).toHaveValue(name)
      await dialog.getByLabel(resource.label).fill(` ${edited} `)
      await dialog.getByRole('button', { name: 'Guardar' }).click()
      await expect(page.getByRole('link', { name: edited, exact: true })).toHaveAttribute('href', `/${resource.path}/${item.id}`)
      await page.getByRole('button', { name: `Borrar ${edited}` }).click()
      await dialog.getByRole('button', { name: 'Cancelar' }).click()
      await expect(page.getByRole('link', { name: edited, exact: true })).toBeVisible()
      await page.getByRole('button', { name: `Borrar ${edited}` }).click()
      await dialog.getByRole('button', { name: 'Borrar', exact: true }).click()
      await expect(page.getByRole('link', { name: edited, exact: true })).toHaveCount(0)
    } finally {
      const items = (await (await page.request.get(`/api/${resource.api}`)).json()).items
      for (const item of items.filter((entry: Record<string, string>) => entry[resource.field]?.startsWith(unique))) {
        await page.request.delete(`/api/${resource.api}/${item.id}`)
      }
      await page.request.delete(`/api/banks/${bank.id}`)
    }
  })
}
