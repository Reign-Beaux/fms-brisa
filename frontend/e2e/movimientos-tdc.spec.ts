import { expect, test } from '@playwright/test'

test('TDC: cargos, pagos y pago desde cuenta', async ({ page }) => {
  const user = (await (await page.request.get('/api/users')).json()).items[0]
  await page.request.post('/api/session', { data: { user_id: user.id } })
  const label = `QA TDC ${Date.now()}`
  const bank = await (await page.request.post('/api/banks', { data: { name: label } })).json()
  let account = '', card = '', expense = '', income = '', month = ''
  try {
    account = (await (await page.request.post('/api/accounts', { data: { bank_id: bank.id, account_number: label } })).json()).id
    card = (await (await page.request.post('/api/credit-cards', { data: { bank_id: bank.id, name: label } })).json()).id
    expense = (await (await page.request.post('/api/movement-types', { data: { name: `${label} cargo`, applies_to: 'credit_card', direction: 'expense' } })).json()).id
    income = (await (await page.request.post('/api/movement-types', { data: { name: `${label} pago`, applies_to: 'credit_card', direction: 'income' } })).json()).id
    const types = (await (await page.request.get('/api/movement-types?applies_to=account')).json()).items
    const payment = types.find((item: { is_credit_card_payment: boolean }) => item.is_credit_card_payment)
    await page.goto('/cuentas')
    await page.getByRole('link', { name: label, exact: true }).click()
    await page.getByRole('button', { name: 'Agregar' }).click()
    const dialog = page.getByRole('dialog')
    month = (await dialog.getByLabel('Fecha').inputValue()).slice(0, 7)
    await dialog.getByLabel('Tipo').selectOption(payment.id)
    await dialog.getByLabel('Monto').fill('40')
    await dialog.getByLabel('TDC').selectOption(card)
    await dialog.getByLabel('Descripción').fill('Pago vinculado QA')
    await dialog.getByRole('button', { name: 'Guardar' }).click()
    await expect(page.getByText('Pago vinculado QA')).toBeVisible()
    await page.goto('/tdc')
    await page.getByRole('link', { name: label, exact: true }).click()
    const linked = page.getByRole('row').filter({ hasText: 'Pago vinculado QA' })
    await expect(linked.getByText('Pago desde cuenta', { exact: true })).toBeVisible()
    await expect(linked.getByRole('button')).toHaveCount(0)
    await page.getByRole('button', { name: 'Mes anterior' }).click()
    await expect(page.getByText('No hay movimientos en este mes')).toBeVisible()
    await page.getByRole('button', { name: 'Mes siguiente' }).click()
    await page.getByRole('button', { name: 'Agregar' }).click()
    await dialog.getByLabel('Tipo').selectOption(expense)
    await dialog.getByLabel('Monto').fill('0')
    await dialog.getByRole('button', { name: 'Guardar' }).click()
    await expect(dialog.getByText('El monto debe ser mayor que 0')).toBeVisible()
    await dialog.getByLabel('Monto').fill('150.50')
    await dialog.getByLabel('Descripción').fill('Cargo QA')
    await dialog.getByRole('button', { name: 'Guardar' }).click()
    await expect(page.getByText('Cargos del mes: $150.50')).toBeVisible()
    await page.getByRole('button', { name: 'Agregar' }).click()
    await dialog.getByLabel('Tipo').selectOption(income)
    await dialog.getByLabel('Monto').fill('30')
    await dialog.getByLabel('Descripción').fill('Pago QA')
    await dialog.getByRole('button', { name: 'Guardar' }).click()
    await expect(page.getByText('Pagos del mes: $70.00')).toBeVisible()
    const row = page.getByRole('row').filter({ hasText: 'Cargo QA' })
    await row.getByRole('button', { name: /Editar/ }).click()
    await expect(dialog.getByLabel('Monto')).toHaveValue('150.50')
    await dialog.getByLabel('Monto').fill('125.25')
    await dialog.getByRole('button', { name: 'Guardar' }).click()
    await expect(page.getByText('Cargos del mes: $125.25')).toBeVisible()
    const data = await (await page.request.get(`/api/credit-cards/${card}/movements?month=${month}`)).json()
    expect(data.items.find((item: { description: string }) => item.description === 'Cargo QA')).toMatchObject({ amount: '-125.25', created_by: user.id, account_movement_id: null })
    expect(data.items.find((item: { description: string }) => item.description === 'Pago QA')).toMatchObject({ amount: '30.00', created_by: user.id, account_movement_id: null })
    await row.getByRole('button', { name: /Borrar/ }).click()
    await dialog.getByRole('button', { name: 'Cancelar' }).click()
    await row.getByRole('button', { name: /Borrar/ }).click()
    await dialog.getByRole('button', { name: 'Borrar', exact: true }).click()
    await expect(page.getByText('Cargos del mes: $0.00')).toBeVisible()
    await page.setViewportSize({ width: 375, height: 812 })
    await expect(linked.getByText('Pago desde cuenta', { exact: true })).toBeVisible()
  } finally {
    if (account && month) {
      const result = await page.request.get(`/api/accounts/${account}/movements?month=${month}`)
      if (result.ok()) for (const item of (await result.json()).items) await page.request.delete(`/api/account-movements/${item.id}`)
    }
    if (card && month) {
      const result = await page.request.get(`/api/credit-cards/${card}/movements?month=${month}`)
      if (result.ok()) for (const item of (await result.json()).items) if (!item.account_movement_id) await page.request.delete(`/api/credit-card-movements/${item.id}`)
    }
    if (account) await page.request.delete(`/api/accounts/${account}`)
    if (card) await page.request.delete(`/api/credit-cards/${card}`)
    if (expense) await page.request.delete(`/api/movement-types/${expense}`)
    if (income) await page.request.delete(`/api/movement-types/${income}`)
    await page.request.delete(`/api/banks/${bank.id}`)
  }
})
