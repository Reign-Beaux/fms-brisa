import { expect, test } from '@playwright/test'

test('rayado: resumen, detalle, mes vacío y presentación móvil', async ({ page }) => {
  const user = (await (await page.request.get('/api/users')).json()).items[0]
  await page.request.post('/api/session', { data: { user_id: user.id } })
  const ledger = { month: '2026-12', income_total: '100.25', expense_total: '150.50', net_total: '-50.25', days: [{ date: '2026-12-01', income_total: '100.25', expense_total: '150.50', movements: [
    { id: '1', account_id: 'a', account_type: 'bank', bank_name: 'Banco QA', account_number: '123', account_user_name: 'Dueño', amount: '100.25', movement_type_name: 'Ingreso', service_name: null, description: 'Prueba 🧪', credit_card_name: null, created_by_name: 'Usuario' },
    { id: '2', account_id: 'c', account_type: 'cash', bank_name: null, account_number: null, account_user_name: null, amount: '-150.50', movement_type_name: null, service_name: null, description: 'Caja QA', credit_card_name: null, created_by_name: 'Usuario' },
  ] }], credit_cards: [{ credit_card_id: 'card', name: 'Tarjeta QA', bank_name: 'Banco QA', user_name: 'Dueño', charges_total: '20.30' }] }
  await page.route('**/api/ledger?*', async route => {
    const month = new URL(route.request().url()).searchParams.get('month')!
    await route.fulfill({ json: month === '2026-12' ? ledger : { ...ledger, month, days: [], income_total: '0.00', expense_total: '0.00', net_total: '0.00', credit_cards: [] } })
  })
  await page.route('**/api/credit-cards/card/movements?*', route => route.fulfill({ json: { items: [{ id: 'm', amount: '-20.30', occurred_at: '2026-12-15', movement_type_name: 'Cargo', service_name: null, description: 'Cargo QA', created_by_name: 'Usuario', account_movement_id: null }], charges_total: '20.30', payments_total: '0.00' } }))
  await page.clock.setFixedTime(new Date('2026-12-10T18:00:00Z'))
  await page.setViewportSize({ width: 375, height: 812 })
  await page.goto('/')
  await expect(page).toHaveURL(/\/rayado$/)
  await expect(page.getByText('Caja QA')).toBeVisible()
  await expect(page.getByText('Prueba 🧪')).toBeVisible()
  await expect(page.getByText('$-50.25')).toBeVisible()
  await page.getByRole('button', { name: /Tarjeta QA/ }).click()
  await expect(page.getByRole('dialog').getByText('Cargo QA')).toBeVisible()
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(375)
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await page.getByRole('button', { name: 'Mes anterior' }).click()
  await expect(page.getByText('No hay movimientos en este mes')).toBeVisible()
  await expect(page.getByText('No hay tarjetas registradas')).toBeVisible()
})

test('rayado: defensas y reintento ante respuesta inválida', async ({ page }) => {
  const user = (await (await page.request.get('/api/users')).json()).items[0]
  await page.request.post('/api/session', { data: { user_id: user.id } })
  let invalid = true
  await page.route('**/api/ledger?*', route => route.fulfill({ json: invalid ? { days: null, credit_cards: [], income_total: '0.00', expense_total: '0.00', net_total: '0.00' } : {
    month: '2026-12', income_total: '0.00', expense_total: '150.50', net_total: '-150.50', credit_cards: [],
    days: [{ date: 'mal', income_total: '0.00', expense_total: '150.50', movements: [{ id: '1', account_id: 'a', account_type: 'bank', bank_name: null, account_number: null, account_user_name: null, amount: 'mal', movement_type_name: null, service_name: null, description: null, credit_card_name: null, created_by_name: 'QA' }] }],
  } }))
  await page.goto('/rayado')
  await expect(page.getByRole('alert')).toContainText('La respuesta del rayado no es válida.')
  invalid = false
  await page.getByRole('button', { name: 'Reintentar' }).click()
  await expect(page.getByText('— · —')).toBeVisible()
  await expect(page.getByText('$-150.50')).toHaveCSS('color', 'rgb(180, 35, 24)')
  await expect(page.getByText('Capturó: QA')).toBeVisible()
  await expect(page.getByRole('heading', { name: '—' })).toBeVisible()
})
