import { expect, test } from '@playwright/test'

test('movimientos: pago, cambio de tipo y borrado', async ({ page }) => {
  const users = await (await page.request.get('/api/users')).json()
  await page.request.post('/api/session', { data: { user_id: users.items[0].id } })
  const label = `QA movimientos ${Date.now()}`
  const bank = await (await page.request.post('/api/banks', { data: { name: label } })).json()
  let accountId = ''
  let cardId = ''
  let typeId = ''
  try {
    const account = await (await page.request.post('/api/accounts', { data: { bank_id: bank.id, account_number: label } })).json()
    accountId = account.id
    const card = await (await page.request.post('/api/credit-cards', { data: { bank_id: bank.id, name: label } })).json()
    cardId = card.id
    const type = await (await page.request.post('/api/movement-types', { data: { name: label, applies_to: 'account', direction: 'income' } })).json()
    typeId = type.id
    const types = (await (await page.request.get('/api/movement-types?applies_to=account')).json()).items
    const payment = types.find((entry: { is_credit_card_payment: boolean }) => entry.is_credit_card_payment)
    await page.goto('/cuentas')
    await page.getByRole('link', { name: label, exact: true }).click()
    await expect(page.getByRole('heading', { name: label })).toBeVisible()
    await page.getByRole('button', { name: 'Agregar' }).click()
    const dialog = page.getByRole('dialog')
    const month = (await dialog.getByLabel('Fecha').inputValue()).slice(0, 7)
    await dialog.getByLabel('Tipo').selectOption(payment.id)
    await dialog.getByLabel('Monto').fill('40')
    await dialog.getByRole('button', { name: 'Guardar' }).click()
    await expect(dialog.getByRole('alert').filter({ hasText: 'Selecciona la TDC' })).toBeVisible()
    await dialog.getByLabel('TDC').selectOption(cardId)
    await dialog.getByLabel('Descripción').fill(label)
    await dialog.getByRole('button', { name: 'Guardar' }).click()
    await expect(page.getByText(label, { exact: true }).last()).toBeVisible()
    let data = await (await page.request.get(`/api/accounts/${accountId}/movements?month=${month}`)).json()
    expect(data.items).toHaveLength(1)
    expect(data.items[0]).toMatchObject({ amount: '-40.00', credit_card_id: cardId, created_by: users.items[0].id })
    expect(data.balance).toBe('-40.00')
    await page.getByRole('button', { name: /Editar movimiento/ }).click()
    await expect(dialog.getByLabel('Monto')).toHaveValue('40.00')
    await dialog.getByLabel('Tipo').selectOption(typeId)
    await expect(dialog.getByLabel('TDC')).toHaveCount(0)
    await dialog.getByRole('button', { name: 'Guardar' }).click()
    await expect(dialog).toHaveCount(0)
    data = await (await page.request.get(`/api/accounts/${accountId}/movements?month=${month}`)).json()
    expect(data.items[0]).toMatchObject({ amount: '40.00', credit_card_id: null })
    await page.getByRole('button', { name: /Borrar movimiento/ }).click()
    await dialog.getByRole('button', { name: 'Cancelar' }).click()
    await expect(page.getByRole('button', { name: /Borrar movimiento/ })).toBeVisible()
    await page.getByRole('button', { name: /Borrar movimiento/ }).click()
    await dialog.getByRole('button', { name: 'Borrar', exact: true }).click()
    await expect(page.getByText('No hay movimientos en este mes')).toBeVisible()
  } finally {
    if (accountId) {
      const month = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Mexico_City', year: 'numeric', month: '2-digit' }).format(new Date())
      const result = await page.request.get(`/api/accounts/${accountId}/movements?month=${month}`)
      if (result.ok()) for (const item of (await result.json()).items) await page.request.delete(`/api/account-movements/${item.id}`)
      await page.request.delete(`/api/accounts/${accountId}`)
    }
    if (cardId) await page.request.delete(`/api/credit-cards/${cardId}`)
    if (typeId) await page.request.delete(`/api/movement-types/${typeId}`)
    await page.request.delete(`/api/banks/${bank.id}`)
  }
})
