import { expect, test } from '@playwright/test'

test('opens /login', async ({ page }) => {
  const response = await page.goto('/login')
  expect(response?.ok()).toBe(true)
  await expect(page.locator('#root')).toBeAttached()
})
