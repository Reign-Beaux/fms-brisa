import { expect, test } from '@playwright/test'

test.beforeEach(async ({ page }) => {
  const response = await page.request.get('/api/users')
  const { items } = await response.json()
  const session = await page.request.post('/api/session', { data: { user_id: items[0].id } })
  expect(session.ok()).toBeTruthy()
})

test('opens the cleaned app without console errors', async ({ page }) => {
  const errors: string[] = []
  page.on('console', message => {
    if (message.type() === 'error') errors.push(message.text())
  })
  page.on('pageerror', error => errors.push(error.message))

  const response = await page.goto('/')
  expect(response?.ok()).toBe(true)
  await expect(page).toHaveURL(/\/rayado$/)
  await expect(page.getByRole('heading', { name: 'Rayado' })).toBeVisible()
  await expect(page.getByText('Vite + React')).toHaveCount(0)
  expect(errors).toEqual([])
})
