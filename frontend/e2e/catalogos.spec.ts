import { expect, test } from '@playwright/test'

test.beforeEach(async ({ page }) => {
  const users = await (await page.request.get('/api/users')).json()
  expect((await page.request.post('/api/session', { data: { user_id: users.items[0].id } })).ok()).toBeTruthy()
})

for (const c of [
  { path: 'bancos', api: 'banks', singular: 'banco' },
  { path: 'servicios', api: 'services', singular: 'servicio' },
]) {
  test(`${c.path}: creación, duplicado, edición y cancelación`, async ({ page }) => {
    const name = `QA ${c.singular} ${Date.now()}`
    const edited = `${name} editado`
    try {
      await page.goto(`/catalogos/${c.path}`)
      await page.getByRole('button', { name: 'Agregar' }).click()
      await page.getByRole('button', { name: 'Guardar' }).click()
      await expect(page.getByRole('dialog').getByRole('alert')).toContainText('El nombre es obligatorio')
      await page.getByLabel('Nombre').fill(`  ${name}  `)
      await page.getByRole('button', { name: 'Guardar' }).click()
      await expect(page.getByRole('cell', { name, exact: true })).toBeVisible()
      await page.getByRole('button', { name: 'Agregar' }).click()
      await page.getByLabel('Nombre').fill(name)
      await page.getByRole('button', { name: 'Guardar' }).click()
      await expect(page.getByRole('dialog').getByRole('alert')).toContainText(`Ya existe un ${c.singular} con ese nombre`)
      await page.getByRole('button', { name: 'Cancelar' }).click()
      await page.getByRole('button', { name: `Editar ${name}` }).click()
      await page.getByLabel('Nombre').fill(edited)
      await page.getByRole('button', { name: 'Guardar' }).click()
      await expect(page.getByRole('cell', { name: edited, exact: true })).toBeVisible()
      await page.reload()
      await expect(page.getByRole('cell', { name: edited, exact: true })).toBeVisible()
      await page.getByRole('button', { name: `Borrar ${edited}` }).click()
      await page.getByRole('button', { name: 'Cancelar' }).click()
      await expect(page.getByRole('cell', { name: edited, exact: true })).toBeVisible()
      await page.getByRole('button', { name: `Borrar ${edited}` }).click()
      await page.getByRole('dialog').getByRole('button', { name: 'Borrar' }).click()
      await expect(page.getByRole('cell', { name: edited, exact: true })).toHaveCount(0)
    } finally {
      const result = await (await page.request.get(`/api/${c.api}`)).json()
      for (const item of result.items.filter((entry: { name: string }) => entry.name === name || entry.name === edited)) {
        await page.request.delete(`/api/${c.api}/${item.id}`)
      }
    }
  })
}

test('tipos: pagos protegidos, filtro y creación', async ({ page }) => {
  const name = `QA tipo ${Date.now()}`
  try {
    await page.goto('/catalogos/tipos-de-movimiento')
    const payments = page.getByRole('row').filter({ hasText: 'Pago a TDC' })
    await expect(payments).toHaveCount(2)
    for (const row of await payments.all()) {
      await expect(row.getByRole('button', { name: /Borrar/ })).toHaveCount(0)
      await row.getByRole('button', { name: /Editar/ }).click()
      await expect(page.getByRole('dialog').getByLabel('Aplica a')).toBeDisabled()
      await expect(page.getByLabel('Dirección')).toBeDisabled()
      await page.getByRole('button', { name: 'Cancelar' }).click()
    }
    await page.getByLabel('Aplica a').selectOption('account')
    await expect(page.getByRole('row').filter({ hasText: 'Pago a TDC' })).toHaveCount(1)
    await page.getByRole('button', { name: 'Agregar' }).click()
    const dialog = page.getByRole('dialog')
    await dialog.getByLabel('Nombre').fill(`  ${name}  `)
    await dialog.getByRole('button', { name: 'Guardar' }).click()
    await expect(dialog.getByText('Selecciona a qué aplica')).toBeVisible()
    await expect(dialog.getByText('Selecciona la dirección')).toBeVisible()
    await dialog.getByLabel('Aplica a').selectOption('account')
    await dialog.getByLabel('Dirección').selectOption('income')
    await dialog.getByRole('button', { name: 'Guardar' }).click()
    await expect(page.getByRole('cell', { name, exact: true })).toBeVisible()
    await page.getByRole('button', { name: `Borrar ${name}` }).click()
    await page.getByRole('dialog').getByRole('button', { name: 'Borrar' }).click()
    await expect(page.getByRole('cell', { name, exact: true })).toHaveCount(0)
  } finally {
    const result = await (await page.request.get('/api/movement-types')).json()
    for (const item of result.items.filter((entry: { name: string }) => entry.name === name)) {
      await page.request.delete(`/api/movement-types/${item.id}`)
    }
  }
})

for (const c of [
  { path: 'bancos', api: 'banks' },
  { path: 'servicios', api: 'services' },
  { path: 'tipos-de-movimiento', api: 'movement-types' },
]) {
  test(`${c.path}: doble clic envía una sola solicitud`, async ({ page }) => {
    const name = `QA doble ${c.api} ${Date.now()}`
    let posts = 0
    let deletes = 0
    await page.route(`**/api/${c.api}**`, async (route) => {
      const method = route.request().method()
      if (method === 'POST' || method === 'DELETE') {
        if (method === 'POST') posts++
        else deletes++
        await new Promise((resolve) => setTimeout(resolve, 1000))
      }
      await route.continue()
    })
    try {
      await page.goto(`/catalogos/${c.path}`)
      await page.getByRole('button', { name: 'Agregar' }).click()
      const dialog = page.getByRole('dialog')
      await dialog.getByLabel('Nombre').fill(name)
      if (c.api === 'movement-types') {
        await dialog.getByLabel('Aplica a').selectOption('account')
        await dialog.getByLabel('Dirección').selectOption('income')
      }
      await dialog.getByRole('button', { name: 'Guardar' }).dblclick({ force: true })
      await expect(page.getByRole('cell', { name, exact: true })).toBeVisible()
      expect(posts).toBe(1)
      await page.getByRole('button', { name: `Borrar ${name}` }).click()
      await dialog.getByRole('button', { name: 'Borrar' }).dblclick({ force: true })
      await expect(page.getByRole('cell', { name, exact: true })).toHaveCount(0)
      expect(deletes).toBe(1)
    } finally {
      await page.unrouteAll({ behavior: 'wait' })
      const result = await (await page.request.get(`/api/${c.api}`)).json()
      for (const item of result.items.filter((entry: { name: string }) => entry.name === name)) {
        await page.request.delete(`/api/${c.api}/${item.id}`)
      }
    }
  })
}
