import { expect, test } from '@playwright/test'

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
